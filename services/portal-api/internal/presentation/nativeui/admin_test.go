package nativeui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAdminModeRoutingRBACSLAShieldAndCRUD(t *testing.T) {
	var capturedNonce string
	currentRole := "Learner"
	var apiMu sync.Mutex
	apiCalls := make(map[string]int)

	breachedAt := time.Now().Add(-60 * time.Hour).UTC().Format(time.RFC3339)
	warningAt := time.Now().Add(-40 * time.Hour).UTC().Format(time.RFC3339)
	okAt := time.Now().Add(-6 * time.Hour).UTC().Format(time.RFC3339)

	upstream := fixtureTransport(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/teman-belajar/protocol/openid-connect/token" {
			access := makeTestJWT(map[string]any{
				"sub":                "admin-sub-001",
				"preferred_username": "admin.uji",
				"name":               "Budi Pengelola",
				"email":              "budi@teman-belajar.local",
				"realm_access":       map[string]any{"roles": []string{currentRole}},
			})
			idTok := makeTestJWT(map[string]any{
				"sub":   "admin-sub-001",
				"nonce": capturedNonce,
				"name":  "Budi Pengelola",
			})
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  access,
				"refresh_token": "refresh-admin-token",
				"id_token":      idTok,
				"expires_in":    600,
			})
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/v1/admin/") && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		apiMu.Lock()
		apiCalls[r.Method+" "+r.URL.Path]++
		apiMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/dashboard/summary":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"kpi": map[string]any{
					"total_published": 18, "total_draft": 4, "pending_review": 3, "active_programs": 5,
				},
				"content_breakdown": map[string]any{
					"knowledge": map[string]any{"draft": 2, "in_review": 1, "approved": 1, "published": 9, "archived": 0},
					"news":      map[string]any{"draft": 1, "in_review": 1, "approved": 0, "published": 6, "archived": 1},
				},
				"review_queue": []map[string]any{
					{"id": "km-1", "title": "SOP SPBE Nasional", "module": "knowledge", "status": "in_review", "updated_at": breachedAt},
					{"id": "nw-1", "title": "Berita Gelombang 2", "module": "news", "status": "in_review", "updated_at": warningAt},
					{"id": "an-1", "title": "Jadwal Pemeliharaan", "module": "announcements", "status": "in_review", "updated_at": okAt},
				},
				"moodle": map[string]any{"available": true, "total_courses": 12},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/workflow":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{"id": "km-1", "title": "SOP SPBE Nasional", "module": "knowledge", "status": "in_review", "author": "Editor SPBE", "updated_at": breachedAt},
					{"id": "nw-2", "title": "Draf Berita Baru", "module": "news", "status": "draft", "author": "Humas", "updated_at": okAt},
				},
			})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/admin/review-notes/"):
			_, _ = w.Write([]byte(`{"data":[{"id":"rn-1","entity_type":"knowledge","entity_id":"km-1","action":"request_changes","notes":"Mohon lengkapi daftar rujukan PerBRIN.","reviewer_name":"Peninjau SPBE","created_at":"2026-11-25T07:00:00Z"}]}`))
		case r.Method == http.MethodPost && (r.URL.Path == "/api/v1/admin/review-notes" || r.URL.Path == "/api/v1/admin/batch-transitions"):
			_, _ = w.Write([]byte(`{"id":"rn-new-1","ok":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/knowledge/km-new-1/compliance-logs":
			_, _ = w.Write([]byte(`{"data":[{"id":"cl-1","revision_no":1,"kip_classification":"public","findings_count":1,"blocking_count":1,"decision":"blocked","checked_at":"2026-11-25T08:00:00Z","findings":[{"rule_code":"PDP-NIK-001","severity":"high"}]}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/knowledge-hierarchy/nodes":
			_, _ = w.Write([]byte(`{"max_depth":8,"data":[{"id":"node-1","type":"collection","slug":"spbe","title":"SPBE","sort_order":10,"status":"active","version":2,"depth":1},{"id":"node-2","type":"collection","slug":"kms","title":"KMS","sort_order":20,"status":"active","version":1,"depth":1}]}`))
		case r.Method == http.MethodPost && (r.URL.Path == "/api/v1/admin/knowledge-hierarchy/nodes/node-2/move" || r.URL.Path == "/api/v1/admin/knowledge-hierarchy/nodes/reorder"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/analytics/statistics":
			_, _ = w.Write([]byte(`{"page_views":{"total":940},"period_unique_visitors":{"value":215},"search":{"total_searches":120,"zero_results":6},"engagement":{"bookmarks":44,"ratings":18},"learning":{"enrollments":65,"completions":39}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/learning/courses":
			_, _ = w.Write([]byte(`{"data":[{"id":10,"short_name":"SPBE-101","full_name":"Arsitektur SPBE Dasar","category":"SPBE","visible":true}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/jp/learners":
			_, _ = w.Write([]byte(`{"data":[{"profile":{"user_subject":"sub-1","display_name":"ASN Uji","asn_category":"pns","opd_code":"DISKOMINFO","opd_name":"Diskominfo","exemption_status":"active"},"target_jp":20,"verified_jp":12,"pending_jp":4,"remaining_jp":8,"progress_percent":60,"compliance_status":"on_track","compliance_label":"Sesuai Laju","entries_count":2}],"overview":{"jp_year":2026,"policy":{"jp_year":2026,"pns_target_jp":20,"pppk_target_jp":24,"pppk_mode":"target","self_learning_cap_jp":4,"kms_contribution_cap_jp":6,"kms_article_jp":2},"total_learners":1,"obligated_count":1,"met_count":0,"at_risk_count":0,"unmet_count":0,"pending_claims":1,"average_jp":12,"compliance_rate":0,"opd_breakdown":[{"opd_code":"DISKOMINFO","opd_name":"Diskominfo","total_learners":1,"on_track_count":1,"average_jp":12,"compliance_rate":0}]}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/jp/claims":
			_, _ = w.Write([]byte(`{"data":[{"id":"claim-1","display_name":"ASN Uji","opd_name":"Diskominfo","jp_year":2026,"title":"Bimtek Siber BSSN","organizer":"BSSN","channel":"nonklasikal","requested_jp":4,"certificate_number":"BSSN-01","status":"submitted","completed_at":"2026-10-15T00:00:00Z"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/admin/jp/claims/claim-1/review":
			_, _ = w.Write([]byte(`{"data":{"id":"claim-1","status":"approved"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/admin/jp/policies/2026":
			_, _ = w.Write([]byte(`{"data":{"jp_year":2026,"pns_target_jp":20}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/public/webinars":
			_, _ = w.Write([]byte(`{"data":[{"id":1,"title":"Webinar Publik SPBE","summary":"Terbuka umum","starts_at":"2026-12-01T02:00:00Z","ends_at":"2026-12-01T04:00:00Z","speakers":["Tim SPBE"],"capacity":100,"registered_count":12,"status":"upcoming"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/moodle/events/summary":
			_, _ = w.Write([]byte(`{"pending":1,"processing":0,"processed":8,"dead_letter":1,"total":10}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/moodle/events":
			_, _ = w.Write([]byte(`{"items":[{"id":77,"event_id":"evt-moodle-77","event_type":"course_completed","source":"moodle","subject_id":"usr-9","status":"dead_letter","attempts":5,"error_category":"moodle_timeout","occurred_at":"2026-11-25T06:00:00Z"}],"total":1,"limit":25,"offset":0}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/moodle/events/77":
			_, _ = w.Write([]byte(`{"id":77,"event_id":"evt-moodle-77","event_type":"course_completed","source":"moodle","schema_version":"1","subject_id":"usr-9","status":"dead_letter","attempts":5,"error_category":"moodle_timeout","payload":{"course_id":10,"grade":95},"occurred_at":"2026-11-25T06:00:00Z"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/admin/moodle/events/77/requeue":
			_, _ = w.Write([]byte(`{"status":"requeued","event_id":77}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/knowledge":
			_, _ = w.Write([]byte(`{"data":[{"id":"km-1","slug":"sop-spbe","title":"SOP SPBE Nasional","summary":"Panduan SPBE","status":"draft","current_revision_no":1,"updated_at":"2026-11-24T01:00:00Z"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/admin/knowledge":
			_, _ = w.Write([]byte(`{"id":"km-new-1","slug":"sop-baru","title":"SOP Baru","status":"draft","current_revision_no":1}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/knowledge/km-new-1":
			_, _ = w.Write([]byte(`{"id":"km-new-1","slug":"sop-baru","title":"SOP Baru","summary":"Ringkas","body":"Kontak NIK 3201010101010001","status":"draft","current_revision_no":1,"passport":{"knowledge_kind":"explicit","spbe_domain":"SPBE","owner_opd_name":"Pusdiklat","kip_classification":"public","review_cycle_months":12,"tldr_summary":"Intisari"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/admin/knowledge/km-new-1/passport":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/admin/knowledge/compliance-scan":
			_, _ = w.Write([]byte(`{"status":"blocked","blocked":true,"high_count":1,"medium_count":0,"findings":[{"rule_code":"PDP-NIK-001","category":"pdp","severity":"high","field":"body","masked_excerpt":"3201********0001","suggestion":"Hapus atau samarkan NIK sebelum publikasi publik."}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/admin/knowledge/km-new-1/transition":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case r.Method == http.MethodGet && (r.URL.Path == "/api/v1/admin/news" ||
			r.URL.Path == "/api/v1/admin/announcements" ||
			r.URL.Path == "/api/v1/admin/faqs/items" ||
			r.URL.Path == "/api/v1/admin/faqs/categories" ||
			r.URL.Path == "/api/v1/admin/banners" ||
			r.URL.Path == "/api/v1/admin/taxonomy/categories" ||
			r.URL.Path == "/api/v1/admin/taxonomy/tags" ||
			r.URL.Path == "/api/v1/admin/media-collections" ||
			r.URL.Path == "/api/v1/admin/media"):
			_, _ = w.Write([]byte(`{"data":[{"id":"item-1","slug":"contoh-item","title":"Item Editorial","name":"Kategori A","status":"draft","is_active":true,"updated_at":"2026-11-24T01:00:00Z"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/media/policy":
			_, _ = w.Write([]byte(`{"max_file_size_bytes":10485760,"allowed_extensions":[".png",".jpg",".webp",".pdf"]}`))
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/api/v1/admin/form-drafts/"):
			_, _ = w.Write([]byte(`{"ok":true}`))
		case r.Method == http.MethodPost && (r.URL.Path == "/api/v1/admin/news" ||
			r.URL.Path == "/api/v1/admin/news/item-1/transition" ||
			r.URL.Path == "/api/v1/admin/announcements" ||
			r.URL.Path == "/api/v1/admin/banners" ||
			r.URL.Path == "/api/v1/admin/taxonomy/categories" ||
			r.URL.Path == "/api/v1/admin/enrollments/enr-1/confirm" ||
			r.URL.Path == "/api/v1/admin/enrollments/enr-1/reject"):
			_, _ = w.Write([]byte(`{"ok":true}`))
		case r.Method == http.MethodPatch && (r.URL.Path == "/api/v1/admin/banners/item-1/toggle-active" ||
			r.URL.Path == "/api/v1/admin/news/item-1" ||
			r.URL.Path == "/api/v1/admin/training-programs/reviews/rev-1/status"):
			_, _ = w.Write([]byte(`{"ok":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/learning-paths/options":
			_, _ = w.Write([]byte(`{"data":[{"kind":"course","source_ref":"10","label":"Arsitektur SPBE Dasar","summary":"Kursus Moodle formal","state":"available"},{"kind":"knowledge","source_ref":"sop-spbe","label":"SOP SPBE Nasional","state":"available"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/training-programs/course-options":
			_, _ = w.Write([]byte(`{"data":[{"id":10,"short_name":"SPBE-101","full_name":"Arsitektur SPBE Dasar","category":"SPBE"}]}`))
		case r.Method == http.MethodPost && (r.URL.Path == "/api/v1/admin/learning-paths" || r.URL.Path == "/api/v1/admin/training-programs" || r.URL.Path == "/api/v1/admin/media-collections"):
			_, _ = w.Write([]byte(`{"id":"created-1"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/audit-events/export":
			if r.URL.Query().Get("from") == "" || r.URL.Query().Get("to") == "" {
				w.WriteHeader(http.StatusUnprocessableEntity)
				_, _ = w.Write([]byte(`{"detail":"export requires a valid UTC date range of at most 31 days"}`))
				return
			}
			w.Header().Set("Content-Type", "text/csv")
			_, _ = w.Write([]byte("id,actor_user_id,event,module,target_type,target_id,occurred_at,ip_masked,result,correlation_id\naud-1,11111111-1111-1111-1111-111111111111,knowledge.publish,knowledge,article,km-1,2026-11-24T01:00:00Z,192.0.2.0/24,SUCCESS,req-1\n"))
		case r.Method == http.MethodGet && (r.URL.Path == "/api/v1/admin/training-programs" ||
			r.URL.Path == "/api/v1/admin/enrollments" ||
			r.URL.Path == "/api/v1/admin/training-programs/reviews" ||
			r.URL.Path == "/api/v1/admin/microlearning" ||
			r.URL.Path == "/api/v1/admin/learning-paths" ||
			r.URL.Path == "/api/v1/admin/webinars"):
			_, _ = w.Write([]byte(`{"data":[{"id":"enr-1","title":"Program Kompetensi","status":"pending","updated_at":"2026-11-24T01:00:00Z"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/integration-health":
			_, _ = w.Write([]byte(`{"status":"healthy","dependencies":[{"key":"moodle","name":"Moodle LMS","group":"learning","status":"ok","sla_target_label":"99.5% uptime","sla_status":"met"},{"key":"keycloak","name":"Keycloak SSO","group":"identity","status":"ok","sla_target_label":"99.9% uptime","sla_status":"met"}],"sla_summary":{"target_count":2,"met_count":2,"warning_count":0,"breached_count":0,"compliance_percent":100,"critical_met":true}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/audit-events":
			_, _ = w.Write([]byte(`{"items":[{"id":"aud-1","occurred_at":"2026-11-24T01:00:00Z","actor_user_id":"11111111-1111-1111-1111-111111111111","event":"AUDIT_CENTER_LISTED","module":"audit","target_type":"audit_center","target_id":"read_only","ip_masked":"192.0.2.0/24","correlation_id":"req-123","result":"SUCCESS"}],"next_cursor":"cursor-next-1"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/platform-configuration":
			_, _ = w.Write([]byte(`{"version":3,"source":"database","config":{"identity":{"tagline":"Teman Belajar Digital"},"footer":{"summary":"LXP + LMS + KMS"}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/rbac/roles":
			_, _ = w.Write([]byte(`{"data":[{"id":"role-1","name":"Portal Administrator","description":"Pengelola portal penuh","permissions":["content.publish","audit.read"]}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	authCfg := AuthConfig{
		PublicOrigin:      "http://127.0.0.1:3101",
		IssuerBrowserURL:  "http://keycloak.teman-belajar.localhost:8181/realms/teman-belajar",
		IssuerInternalURL: "http://keycloak.internal/realms/teman-belajar",
		ClientID:          "teman-belajar-admin",
		ClientSecret:      "fixture-secret",
		AdminMode:         true,
	}
	handler, err := newSiteWithAuth("http://api.internal", "http://127.0.0.1:3100", "http://127.0.0.1:3101", authCfg, &http.Client{
		Transport: upstream,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Admin mode renders standalone Login Landing Page at "/" when unauthenticated (no sidebar) and redirects "/dashboard/*" aliases
	rootRec := httptest.NewRecorder()
	handler.ServeHTTP(rootRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rootRec.Code != http.StatusOK || !strings.Contains(rootRec.Body.String(), "Masuk dengan SSO Teman Belajar") || strings.Contains(rootRec.Body.String(), `class="sidebar"`) {
		t.Fatalf("expected standalone Login Landing Page at / without sidebar, got %d", rootRec.Code)
	}
	dashAliasRec := httptest.NewRecorder()
	handler.ServeHTTP(dashAliasRec, httptest.NewRequest(http.MethodGet, "/dashboard/review-queue?module=knowledge", nil))
	if dashAliasRec.Code != http.StatusFound || dashAliasRec.Header().Get("Location") != "/admin/review-queue?module=knowledge" {
		t.Fatalf("expected /dashboard/review-queue redirect, got %d %q", dashAliasRec.Code, dashAliasRec.Header().Get("Location"))
	}

	// 2. Unauthenticated GET /admin also shows standalone SSO login landing page without sidebar
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if unauthRec.Code != http.StatusOK || !strings.Contains(unauthRec.Body.String(), "Masuk dengan SSO Teman Belajar") || strings.Contains(unauthRec.Body.String(), `class="sidebar"`) {
		t.Fatalf("expected standalone admin login gate, got %d", unauthRec.Code)
	}

	signInAs := func(role string) (*http.Cookie, string) {
		currentRole = role
		loginRec := httptest.NewRecorder()
		handler.ServeHTTP(loginRec, httptest.NewRequest(http.MethodGet, "/auth/login?next=/admin", nil))
		loc, _ := url.Parse(loginRec.Header().Get("Location"))
		capturedNonce = loc.Query().Get("nonce")
		state := loc.Query().Get("state")

		cbReq := httptest.NewRequest(http.MethodGet, "/auth/callback?code=ok&state="+url.QueryEscape(state), nil)
		for _, c := range loginRec.Result().Cookies() {
			cbReq.AddCookie(c)
		}
		cbRec := httptest.NewRecorder()
		handler.ServeHTTP(cbRec, cbReq)
		if cbRec.Code != http.StatusFound {
			t.Fatalf("callback failed for role %s: %d", role, cbRec.Code)
		}
		var sid *http.Cookie
		for _, c := range cbRec.Result().Cookies() {
			if c.Name == authCfg.sessionCookie() {
				sid = c
			}
		}
		if sid == nil {
			t.Fatalf("expected isolated admin cookie %q", authCfg.sessionCookie())
		}
		dashReq := httptest.NewRequest(http.MethodGet, "/admin", nil)
		dashReq.AddCookie(sid)
		dashRec := httptest.NewRecorder()
		handler.ServeHTTP(dashRec, dashReq)
		csrfMatch := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindStringSubmatch(dashRec.Body.String())
		csrf := ""
		if len(csrfMatch) > 1 {
			csrf = csrfMatch[1]
		}
		return sid, csrf
	}

	// 3. Learner role is rejected with 403 Forbidden
	learnerCookie, _ := signInAs("Learner")
	forbidReq := httptest.NewRequest(http.MethodGet, "/admin", nil)
	forbidReq.AddCookie(learnerCookie)
	forbidRec := httptest.NewRecorder()
	handler.ServeHTTP(forbidRec, forbidReq)
	if forbidRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Learner accessing /admin, got %d", forbidRec.Code)
	}

	// 4. Portal Administrator: GET / redirects to /admin, and all Admin modules render with strict CSP
	adminCookie, csrf := signInAs("Portal Administrator")
	if csrf == "" {
		t.Fatal("missing CSRF token on authenticated admin dashboard")
	}
	authedRootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	authedRootReq.AddCookie(adminCookie)
	authedRootRec := httptest.NewRecorder()
	handler.ServeHTTP(authedRootRec, authedRootReq)
	if authedRootRec.Code != http.StatusFound || authedRootRec.Header().Get("Location") != "/admin" {
		t.Fatalf("expected authenticated admin GET / redirect to /admin, got %d %q", authedRootRec.Code, authedRootRec.Header().Get("Location"))
	}
	adminRoutes := []string{
		"/admin", "/dashboard", "/admin/review-queue", "/admin/workflow", "/admin/knowledge", "/admin/news",
		"/admin/announcements", "/admin/faqs", "/admin/banners", "/admin/taxonomy",
		"/admin/media-gallery", "/admin/media", "/admin/training-programs", "/admin/enrollments",
		"/admin/course-reviews", "/admin/microlearning", "/admin/learning-paths", "/admin/webinars",
		"/admin/certificates", "/admin/jp",
		"/admin/statistics", "/admin/reports", "/admin/integration-health", "/admin/moodle-events",
		"/admin/audit", "/admin/settings", "/admin/roles", "/admin/editor",
	}
	for _, route := range adminRoutes {
		req := httptest.NewRequest(http.MethodGet, route, nil)
		req.AddCookie(adminCookie)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", route, rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, `style="`) {
			t.Fatalf("GET %s violated strict CSP with inline style attribute", route)
		}
		if route == "/admin" && !strings.Contains(body, "Lewat SLA") {
			t.Fatalf("expected SLA breached badge on /admin dashboard")
		}
		if route == "/admin/integration-health" && (!strings.Contains(body, "Moodle LMS") || !strings.Contains(body, "evt-moodle-77")) {
			t.Fatalf("expected Moodle LMS and decoded inbox event evt-moodle-77 on /admin/integration-health")
		}
		if route == "/admin/workflow" && (!strings.Contains(body, "SOP SPBE Nasional") || !strings.Contains(body, "kanban-board")) {
			t.Fatalf("expected Kanban board items on /admin/workflow")
		}
		if route == "/admin/reports" && (!strings.Contains(body, "940") || !strings.Contains(body, "Arsitektur SPBE Dasar")) {
			t.Fatalf("expected real analytics & Moodle courses on /admin/reports")
		}
		if route == "/admin/moodle-events" && (!strings.Contains(body, "evt-moodle-77") || !strings.Contains(body, "data-open-moodle-event")) {
			t.Fatalf("expected Moodle event inbox inspector on /admin/moodle-events")
		}
		if route == "/admin/jp" && (!strings.Contains(body, "Diskominfo") || !strings.Contains(body, "Bimtek Siber BSSN")) {
			t.Fatalf("expected Admin JP OPD compliance & claims queue on /admin/jp")
		}
	}

	// 5. CSRF enforcement blocks mutation without valid token
	badPost := httptest.NewRequest(http.MethodPost, "/admin/news", strings.NewReader("title=Test&body=Isi"))
	badPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badPost.AddCookie(adminCookie)
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badPost)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when CSRF token missing, got %d", badRec.Code)
	}

	// 6. Wizard 3-Langkah Knowledge Create + Passport PUT + KIP/PDP Pre-Publish Shield Live Scan
	postForm := func(path string, vals url.Values) *httptest.ResponseRecorder {
		vals.Set("csrf_token", csrf)
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(vals.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(adminCookie)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	createRec := postForm("/admin/knowledge", url.Values{
		"title": {"SOP Baru"}, "body": {"Isi panduan kerja"}, "knowledge_kind": {"explicit"}, "kip_classification": {"public"},
	})
	if createRec.Code != http.StatusSeeOther || createRec.Header().Get("Location") != "/admin/knowledge/km-new-1" {
		t.Fatalf("expected redirect to /admin/knowledge/km-new-1, got %d %q", createRec.Code, createRec.Header().Get("Location"))
	}
	if apiCalls["PUT /api/v1/admin/knowledge/km-new-1/passport"] == 0 {
		t.Fatal("expected Step-2 Passport PUT after knowledge creation")
	}

	scanRec := postForm("/admin/knowledge/km-new-1/scan", url.Values{})
	if scanRec.Code != http.StatusOK || !strings.Contains(scanRec.Body.String(), "PDP-NIK-001") {
		t.Fatalf("expected KIP/PDP shield finding PDP-NIK-001, got %d", scanRec.Code)
	}

	// 7. Review Queue Transition, News Create, Banner Toggle, Enrollment Confirm
	if r := postForm("/admin/review-queue/transition", url.Values{"module": {"knowledge"}, "id": {"km-1"}, "action": {"approve"}, "note": {"Sesuai standar"}}); r.Code != http.StatusSeeOther {
		t.Fatalf("review queue transition failed: %d", r.Code)
	}
	if apiCalls["POST /api/v1/admin/review-notes"] == 0 || apiCalls["POST /api/v1/admin/batch-transitions"] == 0 {
		t.Fatal("expected review-notes and batch-transitions API calls")
	}

	// 7a. Fase 1 & Fase 2 interactive endpoints: Review Notes proxy + JSON create, Knowledge Compliance Logs, KMS Move/Reorder, Moodle Event Detail & Requeue
	rnGetReq := httptest.NewRequest(http.MethodGet, "/admin/api/review-notes/knowledge/km-1", nil)
	rnGetReq.AddCookie(adminCookie)
	rnGetRec := httptest.NewRecorder()
	handler.ServeHTTP(rnGetRec, rnGetReq)
	if rnGetRec.Code != http.StatusOK || !strings.Contains(rnGetRec.Body.String(), "PerBRIN") {
		t.Fatalf("expected review notes proxy JSON, got %d %s", rnGetRec.Code, rnGetRec.Body.String())
	}
	rnPostReq := httptest.NewRequest(http.MethodPost, "/admin/review-notes", strings.NewReader(`{"entity_type":"knowledge","entity_id":"km-1","action":"comment","notes":"Sudah diperiksa"}`))
	rnPostReq.Header.Set("Content-Type", "application/json")
	rnPostReq.Header.Set("Accept", "application/json")
	rnPostReq.Header.Set("X-CSRF-Token", csrf)
	rnPostReq.AddCookie(adminCookie)
	rnPostRec := httptest.NewRecorder()
	handler.ServeHTTP(rnPostRec, rnPostReq)
	if rnPostRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating review note via JSON, got %d %s", rnPostRec.Code, rnPostRec.Body.String())
	}
	kmDetReq := httptest.NewRequest(http.MethodGet, "/admin/knowledge/km-new-1", nil)
	kmDetReq.AddCookie(adminCookie)
	kmDetRec := httptest.NewRecorder()
	handler.ServeHTTP(kmDetRec, kmDetReq)
	if kmDetRec.Code != http.StatusOK || !strings.Contains(kmDetRec.Body.String(), "Diblokir (Risiko Tinggi)") || !strings.Contains(kmDetRec.Body.String(), "PDP-NIK-001") {
		t.Fatalf("expected decoded KIP/PDP compliance log history on /admin/knowledge/km-new-1, got %d", kmDetRec.Code)
	}
	if r := postForm("/admin/knowledge-hierarchy/nodes/node-2/move", url.Values{"parent_id": {"node-1"}, "sort_order": {"10"}, "version": {"1"}}); r.Code != http.StatusSeeOther {
		t.Fatalf("knowledge hierarchy move failed: %d", r.Code)
	}
	if r := postForm("/admin/knowledge-hierarchy/nodes/node-2/reorder", url.Values{"direction": {"up"}}); r.Code != http.StatusSeeOther {
		t.Fatalf("knowledge hierarchy reorder failed: %d", r.Code)
	}
	if apiCalls["POST /api/v1/admin/knowledge-hierarchy/nodes/node-2/move"] == 0 || apiCalls["POST /api/v1/admin/knowledge-hierarchy/nodes/reorder"] == 0 {
		t.Fatal("expected KMS hierarchy move and reorder API calls")
	}
	mevDetReq := httptest.NewRequest(http.MethodGet, "/admin/api/moodle/events/77", nil)
	mevDetReq.AddCookie(adminCookie)
	mevDetRec := httptest.NewRecorder()
	handler.ServeHTTP(mevDetRec, mevDetReq)
	if mevDetRec.Code != http.StatusOK || !strings.Contains(mevDetRec.Body.String(), `"course_id":10`) {
		t.Fatalf("expected Moodle event detail proxy JSON, got %d %s", mevDetRec.Code, mevDetRec.Body.String())
	}
	if r := postForm("/admin/moodle/events/77/requeue", url.Values{"next": {"/admin/moodle-events"}}); r.Code != http.StatusSeeOther || r.Header().Get("Location") != "/admin/moodle-events" {
		t.Fatalf("moodle event requeue redirect failed: %d %q", r.Code, r.Header().Get("Location"))
	}
	if r := postForm("/admin/banners/item-1/toggle", url.Values{}); r.Code != http.StatusSeeOther {
		t.Fatalf("banner toggle failed: %d", r.Code)
	}
	if r := postForm("/admin/enrollments/enr-1/confirm", url.Values{}); r.Code != http.StatusSeeOther {
		t.Fatalf("enrollment confirm failed: %d", r.Code)
	}
	if r := postForm("/admin/course-reviews/rev-1/status", url.Values{"status": {"hidden"}}); r.Code != http.StatusSeeOther {
		t.Fatalf("course review moderation failed: %d", r.Code)
	}

	// 7b. Full Management Studio endpoints: Global Search, Bulk Transition, News Update, Media Policy, Audit Export
	searchReq := httptest.NewRequest(http.MethodGet, "/admin/api/search?q=SOP&tab=all", nil)
	searchReq.AddCookie(adminCookie)
	searchRec := httptest.NewRecorder()
	handler.ServeHTTP(searchRec, searchReq)
	if searchRec.Code != http.StatusOK || !strings.Contains(searchRec.Body.String(), "SOP SPBE Nasional") {
		t.Fatalf("expected global admin search hit, got %d %s", searchRec.Code, searchRec.Body.String())
	}
	if r := postForm("/admin/bulk-transition", url.Values{"action": {"approve"}, "items": {"knowledge:km-1,news:item-1"}, "next": {"/admin/review-queue"}}); r.Code != http.StatusSeeOther {
		t.Fatalf("bulk transition failed: %d", r.Code)
	}
	if r := postForm("/admin/news/item-1/update", url.Values{"title": {"Berita Diperbarui"}, "body": {"Isi berita terbaru lengkap"}}); r.Code != http.StatusSeeOther {
		t.Fatalf("news update failed: %d", r.Code)
	}
	policyReq := httptest.NewRequest(http.MethodGet, "/admin/api/media/policy", nil)
	policyReq.AddCookie(adminCookie)
	policyRec := httptest.NewRecorder()
	handler.ServeHTTP(policyRec, policyReq)
	if policyRec.Code != http.StatusOK || !strings.Contains(policyRec.Body.String(), "max_file_size_bytes") {
		t.Fatalf("expected media policy JSON, got %d", policyRec.Code)
	}
	auditExpReq := httptest.NewRequest(http.MethodGet, "/admin/audit/export", nil)
	auditExpReq.AddCookie(adminCookie)
	auditExpRec := httptest.NewRecorder()
	handler.ServeHTTP(auditExpRec, auditExpReq)
	if auditExpRec.Code != http.StatusOK || !strings.Contains(auditExpRec.Body.String(), "knowledge.publish") {
		t.Fatalf("expected audit CSV export, got %d", auditExpRec.Code)
	}

	// 7c. Relational Builders: Learning Paths options + items_json, Training courses_json + cohorts_json, Media Gallery items_json
	lpOptReq := httptest.NewRequest(http.MethodGet, "/admin/api/learning-paths/options", nil)
	lpOptReq.AddCookie(adminCookie)
	lpOptRec := httptest.NewRecorder()
	handler.ServeHTTP(lpOptRec, lpOptReq)
	if lpOptRec.Code != http.StatusOK || !strings.Contains(lpOptRec.Body.String(), "Arsitektur SPBE Dasar") {
		t.Fatalf("expected learning path options proxy, got %d %s", lpOptRec.Code, lpOptRec.Body.String())
	}
	tpOptReq := httptest.NewRequest(http.MethodGet, "/admin/api/training-programs/course-options", nil)
	tpOptReq.AddCookie(adminCookie)
	tpOptRec := httptest.NewRecorder()
	handler.ServeHTTP(tpOptRec, tpOptReq)
	if tpOptRec.Code != http.StatusOK || !strings.Contains(tpOptRec.Body.String(), "SPBE-101") {
		t.Fatalf("expected training course options proxy, got %d", tpOptRec.Code)
	}
	if r := postForm("/admin/learning-paths", url.Values{
		"title": {"Jalur SPBE Bertingkat"}, "summary": {"Jalur kompetensi"}, "description": {"Deskripsi lengkap jalur kompetensi bertingkat."},
		"items_json": {`[{"key":"s1","kind":"course","source_ref":"10","label":"Tahap 1","required":true,"milestone":false,"prerequisite_keys":[]},{"key":"s2","kind":"knowledge","source_ref":"sop-spbe","label":"Tahap 2","required":true,"milestone":true,"prerequisite_keys":["s1"]}]`},
	}); r.Code != http.StatusSeeOther {
		t.Fatalf("learning path create with items failed: %d", r.Code)
	}
	if r := postForm("/admin/training-programs", url.Values{
		"title": {"Pelatihan SPBE"}, "summary": {"Program formal"}, "description": {"Silabus pelatihan formal lengkap."},
		"courses_json": {`[{"moodle_course_id":10,"required":true}]`},
		"cohorts_json": {`[{"label":"Gelombang 1","status":"open","capacity":50,"starts_at":"2026-12-01T08:00"}]`},
	}); r.Code != http.StatusSeeOther {
		t.Fatalf("training create with courses & cohorts failed: %d", r.Code)
	}
	if r := postForm("/admin/media-gallery", url.Values{
		"title": {"Dokumentasi SPBE"}, "kind": {"image_gallery"},
		"items_json": {`[{"media_id":"m-1","sort_order":10,"featured":true,"caption":"Pembukaan","alt_text":"Foto pembukaan","transcript":"Transkrip ringkas"}]`},
	}); r.Code != http.StatusSeeOther {
		t.Fatalf("media gallery create with items failed: %d", r.Code)
	}
	for _, bizPath := range []string{"/admin/knowledge-hierarchy", "/admin/schedules", "/admin/change-requests"} {
		req := httptest.NewRequest(http.MethodGet, bizPath, nil)
		req.AddCookie(adminCookie)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 on %s, got %d", bizPath, rec.Code)
		}
		if bizPath == "/admin/schedules" {
			body := rec.Body.String()
			if !strings.Contains(body, `class="account-menu"`) || !strings.Contains(body, `account-profile-cta`) || !strings.Contains(body, `Portal Administrator`) {
				t.Fatalf("expected compact navbar account icon dropdown with name, roles & profile CTA")
			}
			if !strings.Contains(body, `data-sidebar-collapse`) || !strings.Contains(body, `data-sidebar-filter`) || !strings.Contains(body, `class="sb-group"`) || !strings.Contains(body, `id="sb-rail-tooltip"`) {
				t.Fatalf("expected collapsible grouped masterpiece sidebar with quick filter & rail tooltip")
			}
			if !strings.Contains(body, `class="notif-menu"`) || !strings.Contains(body, `data-sb-badge="review_queue"`) || !strings.Contains(body, `class="admin-breadcrumb"`) {
				t.Fatalf("expected notification bell dropdown, live sidebar badges, and admin breadcrumb")
			}
			if !strings.Contains(body, `id="shortcuts-modal"`) || !strings.Contains(body, `data-gsearch-tab="commands"`) {
				t.Fatalf("expected shortcuts modal and Command Palette quick commands tab in admin shell")
			}
		}
	}
	// Verify Admin Notification Center, Bell Preview JSON API, Read-All JSON API, and Sidebar Badges API
	anReq := httptest.NewRequest(http.MethodGet, "/admin/notifications", nil)
	anReq.AddCookie(adminCookie)
	anRec := httptest.NewRecorder()
	handler.ServeHTTP(anRec, anReq)
	if anRec.Code != http.StatusOK || !strings.Contains(anRec.Body.String(), "Pusat Notifikasi Admin") {
		t.Fatalf("expected 200 on /admin/notifications, got %d", anRec.Code)
	}
	npReq := httptest.NewRequest(http.MethodGet, "/api/notifications/preview?audience=admin", nil)
	npReq.AddCookie(adminCookie)
	npRec := httptest.NewRecorder()
	handler.ServeHTTP(npRec, npReq)
	if npRec.Code != http.StatusOK || !strings.Contains(npRec.Body.String(), `"audience":"admin"`) {
		t.Fatalf("expected admin notification preview JSON, got %d %s", npRec.Code, npRec.Body.String())
	}
	sbReq := httptest.NewRequest(http.MethodGet, "/admin/api/sidebar-badges", nil)
	sbReq.AddCookie(adminCookie)
	sbRec := httptest.NewRecorder()
	handler.ServeHTTP(sbRec, sbReq)
	if sbRec.Code != http.StatusOK || !strings.Contains(sbRec.Body.String(), `"review_queue"`) || !strings.Contains(sbRec.Body.String(), `"change_requests"`) {
		t.Fatalf("expected sidebar badges JSON, got %d %s", sbRec.Code, sbRec.Body.String())
	}
	if normalizeGalleryKind("photo") != "image_gallery" || normalizeGalleryKind("video_hub") != "video_hub" {
		t.Fatalf("unexpected gallery kind normalization")
	}
	cohorts := parseTrainingCohortsJSON(`[{"label":"Gel 1","status":"open","capacity":30}]`)
	if len(cohorts) != 1 || cohorts[0]["status"] != "scheduled" {
		t.Fatalf("expected cohort status normalized to scheduled, got %#v", cohorts)
	}

	// 8. Admin Mode PWA Manifest & Service Worker
	mRec := httptest.NewRecorder()
	handler.ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil))
	if mRec.Code != http.StatusOK || !strings.Contains(mRec.Body.String(), `"Admin Teman Belajar"`) || !strings.Contains(mRec.Body.String(), `"/admin"`) {
		t.Fatalf("expected Admin PWA manifest, got %d %s", mRec.Code, mRec.Body.String())
	}
	swRec := httptest.NewRecorder()
	handler.ServeHTTP(swRec, httptest.NewRequest(http.MethodGet, "/sw.js", nil))
	if swRec.Code != http.StatusOK || !strings.Contains(swRec.Body.String(), "teman-belajar-native-static") {
		t.Fatalf("expected /sw.js service worker, got %d", swRec.Code)
	}
	for _, iconPath := range []string{"/assets/app-icon-192.png", "/assets/app-icon.png"} {
		iRec := httptest.NewRecorder()
		handler.ServeHTTP(iRec, httptest.NewRequest(http.MethodGet, iconPath, nil))
		if iRec.Code != http.StatusOK {
			t.Fatalf("expected PWA icon %s -> 200, got %d", iconPath, iRec.Code)
		}
	}
}

func TestPortalPWAManifestAndCSP(t *testing.T) {
	handler, err := New("", "http://127.0.0.1:3100", "http://127.0.0.1:3101")
	if err != nil {
		t.Fatal(err)
	}
	mRec := httptest.NewRecorder()
	handler.ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil))
	if mRec.Code != http.StatusOK || !strings.Contains(mRec.Body.String(), `"Teman Belajar"`) || !strings.Contains(mRec.Body.String(), `"start_url":"/"`) {
		t.Fatalf("expected Portal PWA manifest, got %d %s", mRec.Code, mRec.Body.String())
	}
	homeRec := httptest.NewRecorder()
	handler.ServeHTTP(homeRec, httptest.NewRequest(http.MethodGet, "/", nil))
	csp := homeRec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "manifest-src 'self'") || !strings.Contains(csp, "worker-src 'self'") {
		t.Fatalf("expected manifest-src and worker-src in CSP, got %q", csp)
	}
	if !strings.Contains(homeRec.Body.String(), `rel="manifest" href="/manifest.webmanifest"`) {
		t.Fatal("expected manifest link tag in portal HTML")
	}
	if !strings.Contains(homeRec.Body.String(), `data-open-public-gsearch`) || !strings.Contains(homeRec.Body.String(), `id="public-global-search"`) {
		t.Fatal("expected Ctrl+K global search trigger and modal in portal HTML")
	}
	gsRec := httptest.NewRecorder()
	handler.ServeHTTP(gsRec, httptest.NewRequest(http.MethodGet, "/api/public/global-search?q=katalog&tab=all", nil))
	if gsRec.Code != http.StatusOK || !strings.Contains(gsRec.Body.String(), `"results"`) || !strings.Contains(gsRec.Body.String(), `"/catalog"`) {
		t.Fatalf("expected public global search JSON results, got %d %s", gsRec.Code, gsRec.Body.String())
	}
	adminNewsRec := httptest.NewRecorder()
	handler.ServeHTTP(adminNewsRec, httptest.NewRequest(http.MethodGet, "/admin/news", nil))
	if adminNewsRec.Code == http.StatusOK && !strings.Contains(adminNewsRec.Body.String(), `id="modal-media-studio"`) {
		t.Fatal("expected universal media studio modal in admin HTML")
	}
}
