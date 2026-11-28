package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	cc "teman-belajar-api/internal/domain/contentchange"
	"teman-belajar-api/internal/transport/http/middleware"
	"testing"
)

func TestContentChangeRejectsMissingIdentityAndForgedActor(t *testing.T) {
	h := NewContentChangeHandler(cc.NewService(nil))
	r := httptest.NewRequest("POST", "/api/v1/admin/content-change-requests", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	h.Create(w, r)
	if w.Code != 401 {
		t.Fatalf("missing identity: %d", w.Code)
	}
	for _, body := range []string{`{"entity_type":"news","requester_subject":"forged"}`, `{} {}`, `{"reason":"` + strings.Repeat("a", 17000) + `"}`} {
		r = httptest.NewRequest("POST", "/api/v1/admin/content-change-requests", strings.NewReader(body))
		r = r.WithContext(context.WithValue(r.Context(), middleware.ClaimsContextKey, middleware.CustomClaims{Subject: "trusted", RealmAccess: middleware.RealmAccess{Roles: []string{"Content Editor"}}}))
		w = httptest.NewRecorder()
		h.Create(w, r)
		if w.Code != 422 {
			t.Fatalf("invalid body accepted: %d", w.Code)
		}
	}
}
