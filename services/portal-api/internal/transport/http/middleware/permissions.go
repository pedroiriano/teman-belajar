package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

type PermissionChecker interface {
	Allows(context.Context, []string, string, string) (bool, error)
}

// Policy restrictions run after JWT/role verification, in addition to domain
// authorization. A policy grant never bypasses a domain role or ownership check.
func PermissionMiddleware(checker PermissionChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok || claims.Subject == "" {
				http.Error(w, "Unauthorized", 401)
				return
			}
			for _, role := range claims.RealmAccess.Roles {
				if role == "Super Administrator" {
					claims.RealmAccess.Roles = append(append([]string{}, claims.RealmAccess.Roles...), "Portal Administrator")
					next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ClaimsContextKey, claims)))
					return
				}
			}
			module := permissionModule(r.URL.Path)
			if module == "" {
				next.ServeHTTP(w, r)
				return
			} // Unmapped modules retain their existing, deny-by-default domain guards.
			action := "edit"
			if r.Method == "GET" || r.Method == "HEAD" {
				action = "read"
			} else if r.Method == "DELETE" {
				action = "delete"
			} else if r.Method == "POST" && len(strings.Split(strings.Trim(r.URL.Path, "/"), "/")) == 4 {
				action = "create"
			}
			if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/rbac/roles") {
				action = "create"
			}
			if strings.HasSuffix(r.URL.Path, "/clone") {
				action = "create"
			}
			if strings.HasSuffix(r.URL.Path, "/archive") {
				action = "delete"
			}
			if strings.HasSuffix(r.URL.Path, "/publish") || strings.HasSuffix(r.URL.Path, "/publish-now") {
				action = "publish"
			}
			requirements := map[string]string{module: action}
			inspect := r.Method != "GET" && (strings.HasSuffix(r.URL.Path, "/transition") || strings.HasSuffix(r.URL.Path, "/status") || strings.HasSuffix(r.URL.Path, "/batch-transitions") || strings.HasSuffix(r.URL.Path, "/review-notes") || strings.HasSuffix(r.URL.Path, "/schedules"))
			if inspect {
				raw, err := io.ReadAll(io.LimitReader(r.Body, 32769))
				if err != nil || len(raw) > 32768 {
					http.Error(w, "Payload too large", 413)
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(raw))
				var body struct {
					EntityType string `json:"entity_type"`
					Module     string `json:"module"`
					Status     string `json:"status"`
					Action     string `json:"action"`
					Items      []struct {
						EntityType string `json:"entity_type"`
						Module     string `json:"module"`
					} `json:"items"`
				}
				if json.Unmarshal(raw, &body) != nil {
					http.Error(w, "Invalid JSON", 422)
					return
				}
				value := body.Status
				if value == "" {
					value = body.Action
				}
				action = permissionTransition(value)
				requirements[module] = action
				if strings.HasSuffix(r.URL.Path, "/review-notes") || strings.HasSuffix(r.URL.Path, "/schedules") {
					name := body.EntityType
					if name == "" {
						name = body.Module
					}
					name = ContentPermissionModule(name)
					if name == "" {
						http.Error(w, "Invalid content module", 422)
						return
					}
					if module == "schedule" {
						requirements[module] = "create"
						requirements[name] = "publish"
					} else {
						requirements[name] = "review"
					}
				}
				for _, item := range body.Items {
					name := item.EntityType
					if name == "" {
						name = item.Module
					}
					name = ContentPermissionModule(name)
					if name == "" {
						http.Error(w, "Invalid content module", 422)
						return
					}
					requirements[name] = action
				}
			}
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			for name, required := range requirements {
				allowed, err := checker.Allows(ctx, claims.RealmAccess.Roles, name, required)
				if err != nil {
					http.Error(w, "Permission source unavailable", 503)
					return
				}
				if !allowed {
					w.Header().Set("Content-Type", "application/problem+json")
					w.WriteHeader(403)
					_ = json.NewEncoder(w).Encode(map[string]any{"title": "Akses ditolak", "detail": "Kebijakan hak akses tidak mengizinkan tindakan pada modul ini.", "status": 403})
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
func permissionTransition(value string) string {
	switch strings.ToLower(value) {
	case "publish", "published":
		return "publish"
	case "approve", "approved", "request_changes", "reject", "rejected":
		return "review"
	case "archive", "archived", "delete":
		return "delete"
	default:
		return "edit"
	}
}
func ContentPermissionModule(value string) string {
	switch value {
	case "Program Pelatihan":
		return "training-programs"
	case "Jalur Belajar":
		return "learning-paths"
	case "Pusat Pengetahuan":
		return "knowledge"
	case "Berita":
		return "news"
	case "Pengumuman":
		return "announcements"
	case "FAQ":
		return "faqs"
	case "Pembelajaran Singkat":
		return "microlearning"
	case "training", "training_program", "training_programs", "training-programs":
		return "training-programs"
	case "learning_path", "learning_paths", "learning-paths":
		return "learning-paths"
	case "faq", "faqs":
		return "faqs"
	case "announcement", "announcements":
		return "announcements"
	case "knowledge", "news", "microlearning":
		return value
	}
	return ""
}
func permissionModule(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/api/v1/admin/"), "/")
	if len(parts) == 0 {
		return ""
	}
	switch parts[0] {
	case "discoverability", "review-notes":
		if len(parts) > 1 {
			return ContentPermissionModule(parts[1])
		}
		return "review-queue"
	case "workflow":
		return "workflow"
	case "rbac":
		return "roles"
	case "analytics":
		return "statistics"
	case "media-collections":
		return "media-gallery"
	case "schedules":
		return "schedule"
	case "audit-events":
		return "audit"
	case "batch-transitions":
		return "review-queue"
	case "dashboard":
		return "dashboard"
	case "knowledge", "news", "announcements", "faqs", "training-programs", "microlearning", "learning-paths", "media", "knowledge-hierarchy", "taxonomy", "platform-configuration", "integration-health", "webinars", "banners", "reports":
		return parts[0]
	}
	return ""
}
