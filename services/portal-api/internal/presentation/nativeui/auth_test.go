package nativeui

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func makeTestJWT(claims map[string]any) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	raw, _ := json.Marshal(claims)
	payload := base64.RawURLEncoding.EncodeToString(raw)
	return header + "." + payload + ".sig"
}

func TestOIDCBFFLoginAuthenticatedPagesAndCSRF(t *testing.T) {
	var capturedNonce string
	apiCalls := make(map[string]int)

	upstream := fixtureTransport(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/teman-belajar/protocol/openid-connect/token" {
			_ = r.ParseForm()
			if r.PostFormValue("grant_type") != "authorization_code" || r.PostFormValue("code_verifier") == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			access := makeTestJWT(map[string]any{
				"sub":                "learner-sub-001",
				"preferred_username": "learner.uji",
				"name":               "Siti Pembelajar",
				"email":              "siti@teman-belajar.local",
				"realm_access":       map[string]any{"roles": []string{"Learner"}},
			})
			idTok := makeTestJWT(map[string]any{
				"sub":   "learner-sub-001",
				"nonce": capturedNonce,
				"name":  "Siti Pembelajar",
			})
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  access,
				"refresh_token": "refresh-secret-token",
				"id_token":      idTok,
				"expires_in":    600,
			})
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/v1/me") || strings.HasPrefix(r.URL.Path, "/api/v1/learning/me") || strings.HasPrefix(r.URL.Path, "/api/v1/webinars") || strings.HasPrefix(r.URL.Path, "/api/v1/account/") {
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}
		apiCalls[r.Method+" "+r.URL.Path]++
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/v1/me":
			_, _ = w.Write([]byte(`{"id":"learner-sub-001","subject":"learner-sub-001","display_name":"Siti Pembelajar","locale":"id"}`))
		case r.URL.Path == "/api/v1/learning/me":
			_, _ = w.Write([]byte(`{"id":42,"username":"learner.uji","email":"siti@teman-belajar.local"}`))
		case r.URL.Path == "/api/v1/account/security":
			_, _ = w.Write([]byte(`{"mfa_enabled":true}`))
		case r.URL.Path == "/api/v1/learning/me/courses":
			_, _ = w.Write([]byte(`{"data":[{"id":101,"short_name":"SPBE-101","full_name":"Arsitektur SPBE Dasar","progress":75,"completed":false}]}`))
		case r.URL.Path == "/api/v1/learning/me/certificates":
			_, _ = w.Write([]byte(`{"data":[{"code":"TB-2026-CERT01","course_name":"Arsitektur SPBE Dasar","certificate_name":"Sertifikat Kelulusan","timecreated":1795000000}]}`))
		case r.URL.Path == "/api/v1/learning/me/transcript":
			_, _ = w.Write([]byte(`{"document_number":"TR-2026-001","issued_at":1795000000,"institution":"Teman Belajar","summary":{"total_courses":1,"completed_courses":1,"in_progress_courses":0,"total_certificates":1},"courses":[{"course_id":101,"course_name":"Arsitektur SPBE Dasar","completed":true,"progress":100,"final_grade":"92.5","certificate_code":"TB-2026-CERT01"}]}`))
		case r.URL.Path == "/api/v1/me/bookmarks":
			_, _ = w.Write([]byte(`{"data":[{"target_type":"knowledge","target_id":"art-1","title":"Panduan SPBE","url":"/knowledge/panduan-spbe"}]}`))
		case r.URL.Path == "/api/v1/me/recent-views":
			_, _ = w.Write([]byte(`{"data":[]}`))
		case r.URL.Path == "/api/v1/me/recommendations":
			_, _ = w.Write([]byte(`{"data":[{"target_type":"knowledge","target_id":"art-1","title":"Panduan SPBE","url":"/knowledge/panduan-spbe","reason":"Sesuai topik Anda"}]}`))
		case r.URL.Path == "/api/v1/me/notifications/summary":
			_, _ = w.Write([]byte(`{"unread_count":2}`))
		case r.URL.Path == "/api/v1/me/notifications":
			_, _ = w.Write([]byte(`{"unread_count":2,"data":[{"id":"notif-1","title":"Gelombang Baru Dibuka","body":"Silakan daftar gelombang.","deep_link":"/training-programs","created_at":"2026-11-24T01:00:00Z"}]}`))
		case r.URL.Path == "/api/v1/me/notification-preferences":
			_, _ = w.Write([]byte(`{"data":[{"event_type":"learning.reminder","enabled":true}]}`))
		case r.URL.Path == "/api/v1/webinars":
			_, _ = w.Write([]byte(`{"data":[{"id":7,"title":"Webinar SPBE Live","summary":"Sesi langsung.","starts_at":"2026-12-01T02:00:00Z","speakers":["Narasumber A"],"capacity":50,"registered_count":12,"status":"scheduled","registered":false,"cancellation_allowed":true}]}`))
		case strings.HasPrefix(r.URL.Path, "/api/v1/me/bookmarks/"),
			strings.HasPrefix(r.URL.Path, "/api/v1/me/ratings/"),
			strings.HasPrefix(r.URL.Path, "/api/v1/me/notifications/"),
			strings.HasPrefix(r.URL.Path, "/api/v1/webinars/"),
			strings.HasPrefix(r.URL.Path, "/api/v1/me/microlearning/"):
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	authCfg := AuthConfig{
		PublicOrigin:      "http://127.0.0.1:3110",
		IssuerBrowserURL:  "http://keycloak.teman-belajar.localhost:8181/realms/teman-belajar",
		IssuerInternalURL: "http://keycloak.internal/realms/teman-belajar",
		ClientID:          "teman-belajar-web",
		ClientSecret:      "fixture-secret",
		MoodleURL:         "http://localhost:8182",
	}
	handler, err := newSiteWithAuth("http://api.internal", "http://localhost:3100", "http://localhost:3101", authCfg, &http.Client{
		Transport: upstream,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Login starts OIDC PKCE redirect
	loginRec := httptest.NewRecorder()
	handler.ServeHTTP(loginRec, httptest.NewRequest(http.MethodGet, "/auth/login?next=/my-learning", nil))
	if loginRec.Code != http.StatusFound {
		t.Fatalf("GET /auth/login: got %d, want 302", loginRec.Code)
	}
	loc, err := url.Parse(loginRec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	state := loc.Query().Get("state")
	capturedNonce = loc.Query().Get("nonce")
	if state == "" || capturedNonce == "" || loc.Query().Get("code_challenge_method") != "S256" {
		t.Fatalf("missing PKCE/state/nonce parameters in %s", loc.String())
	}
	var oidcCookie *http.Cookie
	for _, c := range loginRec.Result().Cookies() {
		if c.Name == oidcCookieName {
			oidcCookie = c
		}
	}
	if oidcCookie == nil || !oidcCookie.HttpOnly {
		t.Fatal("expected HttpOnly OIDC state cookie")
	}

	// 2. Callback exchanges code and issues HttpOnly session cookie
	cbReq := httptest.NewRequest(http.MethodGet, "/auth/callback?code=auth-code-1&state="+url.QueryEscape(state), nil)
	cbReq.AddCookie(oidcCookie)
	cbRec := httptest.NewRecorder()
	handler.ServeHTTP(cbRec, cbReq)
	if cbRec.Code != http.StatusFound || cbRec.Header().Get("Location") != "/my-learning" {
		t.Fatalf("GET /auth/callback: status=%d loc=%q", cbRec.Code, cbRec.Header().Get("Location"))
	}
	var sidCookie *http.Cookie
	for _, c := range cbRec.Result().Cookies() {
		if c.Name == sessionCookieName {
			sidCookie = c
		}
	}
	if sidCookie == nil || !sidCookie.HttpOnly {
		t.Fatal("expected HttpOnly session cookie")
	}

	// 3. Authenticated pages render real upstream data without leaking tokens
	csrfRe := regexp.MustCompile(`name="csrf_token" value="([a-f0-9]+)"`)
	var csrfToken string
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/my-learning", "Arsitektur SPBE Dasar"},
		{"/dashboard", "Sesuai topik Anda"},
		{"/profile", "Siti Pembelajar"},
		{"/profile/transcript", "TR-2026-001"},
		{"/notifications", "Gelombang Baru Dibuka"},
		{"/webinars", "Webinar SPBE Live"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.AddCookie(sidCookie)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, tc.want) {
			t.Errorf("GET %s (authed): status=%d, missing %q", tc.path, rec.Code, tc.want)
		}
		if strings.Contains(body, "refresh-secret-token") || strings.Contains(body, "fixture-secret") {
			t.Errorf("GET %s: secret/token leaked into HTML!", tc.path)
		}
		if csrfToken == "" {
			if m := csrfRe.FindStringSubmatch(body); len(m) == 2 {
				csrfToken = m[1]
			}
		}
	}
	if csrfToken == "" {
		t.Fatal("failed to extract CSRF token from authenticated page")
	}

	// 4. CSRF protection rejects missing/bad token with 403 and accepts valid token with 303
	badPost := httptest.NewRequest(http.MethodPost, "/actions/bookmark", strings.NewReader("target_type=knowledge&target_id=art-1"))
	badPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badPost.AddCookie(sidCookie)
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badPost)
	if badRec.Code != http.StatusForbidden {
		t.Errorf("POST /actions/bookmark without CSRF: got %d, want 403", badRec.Code)
	}

	okForm := url.Values{"csrf_token": {csrfToken}, "target_type": {"knowledge"}, "target_id": {"art-1"}, "mode": {"save"}, "next": {"/my-learning"}}
	okPost := httptest.NewRequest(http.MethodPost, "/actions/bookmark", strings.NewReader(okForm.Encode()))
	okPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	okPost.Header.Set("Sec-Fetch-Site", "same-origin")
	okPost.AddCookie(sidCookie)
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, okPost)
	if okRec.Code != http.StatusSeeOther || apiCalls["PUT /api/v1/me/bookmarks/knowledge/art-1"] != 1 {
		t.Errorf("POST /actions/bookmark valid CSRF: status=%d calls=%v", okRec.Code, apiCalls)
	}

	// 5. Federated logout clears session and redirects to Keycloak end-session endpoint
	logoutForm := url.Values{"csrf_token": {csrfToken}}
	logoutReq := httptest.NewRequest(http.MethodPost, "/auth/logout", strings.NewReader(logoutForm.Encode()))
	logoutReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	logoutReq.Header.Set("Sec-Fetch-Site", "same-origin")
	logoutReq.AddCookie(sidCookie)
	logoutRec := httptest.NewRecorder()
	handler.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusFound || !strings.Contains(logoutRec.Header().Get("Location"), "/protocol/openid-connect/logout") {
		t.Errorf("POST /auth/logout: status=%d loc=%q", logoutRec.Code, logoutRec.Header().Get("Location"))
	}
}
