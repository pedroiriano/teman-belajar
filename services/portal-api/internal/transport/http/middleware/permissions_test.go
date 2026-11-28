package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type policyCheck func(context.Context, []string, string, string) (bool, error)

func (f policyCheck) Allows(ctx context.Context, r []string, m, a string) (bool, error) {
	return f(ctx, r, m, a)
}
func TestPermissionGate(t *testing.T) {
	for _, tc := range []struct {
		name, path, body string
		role             string
		status           int
		failure          bool
	}{
		{"missing identity", "/api/v1/admin/news", "", "", 401, false},
		{"denied publish", "/api/v1/admin/news/one/status", `{"status":"published"}`, "Content Editor", 403, false},
		{"batch target denied", "/api/v1/admin/batch-transitions", `{"action":"publish","items":[{"module":"news","id":"one"}]}`, "Reviewer", 403, false},
		{"scheduled target denied", "/api/v1/admin/schedules", `{"entity_type":"news"}`, "Reviewer", 403, false},
		{"source unavailable", "/api/v1/admin/news", "", "Portal Administrator", 503, true},
		{"super recovery", "/api/v1/admin/news/one/status", `{"status":"published"}`, "Super Administrator", 204, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reached := false
			check := policyCheck(func(_ context.Context, _ []string, m, a string) (bool, error) {
				if tc.failure {
					return false, errors.New("offline")
				}
				return !(m == "news" && a == "publish"), nil
			})
			handler := PermissionMiddleware(check)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reached = true
				if tc.role == "Super Administrator" {
					c, _ := ClaimsFromContext(r.Context())
					found := false
					for _, v := range c.RealmAccess.Roles {
						found = found || v == "Portal Administrator"
					}
					if !found {
						t.Fatal("super domain authority missing")
					}
				}
				w.WriteHeader(204)
			}))
			req := httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
			if tc.role != "" {
				req = req.WithContext(context.WithValue(req.Context(), ClaimsContextKey, CustomClaims{Subject: "actor", RealmAccess: RealmAccess{Roles: []string{tc.role}}}))
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tc.status || reached != (tc.status == 204) {
				t.Fatalf("status %d reached %v", w.Code, reached)
			}
		})
	}
}
func TestPermissionInspectionPreservesBody(t *testing.T) {
	raw := `{"status":"in_review"}`
	handler := PermissionMiddleware(policyCheck(func(_ context.Context, _ []string, m, a string) (bool, error) { return m == "news" && a == "edit", nil }))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, len(raw))
		n, _ := r.Body.Read(buf)
		if string(buf[:n]) != raw {
			t.Fatal("request body was consumed")
		}
		w.WriteHeader(204)
	}))
	req := httptest.NewRequest("POST", "/api/v1/admin/news/id/status", strings.NewReader(raw))
	req = req.WithContext(context.WithValue(req.Context(), ClaimsContextKey, CustomClaims{Subject: "actor", RealmAccess: RealmAccess{Roles: []string{"Content Editor"}}}))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != 204 {
		t.Fatalf("%d", w.Code)
	}
}
