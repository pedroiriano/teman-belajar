package nativeui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCommunityPagesAndSecurityGuards(t *testing.T) {
	handler, err := New("", "http://127.0.0.1:3100", "http://127.0.0.1:3101")
	if err != nil {
		t.Fatalf("New preview failed: %v", err)
	}

	t.Run("GET /community renders active forum with strict CSP", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/community", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Komunitas Belajar ASN") {
			t.Fatalf("expected forum title in HTML")
		}
		if !strings.Contains(body, `href="/community"`) {
			t.Fatalf("expected active /community link in navigation")
		}
		if strings.Contains(body, `Komunitas Belajar <em class="soon-badge">Segera</em>`) {
			t.Fatalf("expected Segera disabled badge to be removed for Komunitas Belajar")
		}
		if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "script-src 'self'") {
			t.Fatalf("expected strict CSP header, got %q", rec.Header().Get("Content-Security-Policy"))
		}
	})

	t.Run("GET /community/{slug} renders topic detail and verified answer", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/community/selamat-datang-pedoman-berbagi-praktik-baik-komunitas-belajar", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Jawaban Terverifikasi") {
			t.Fatalf("expected verified answer badge in detail page")
		}
	})

	t.Run("GET /community/{invalid} returns 404", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/community/INVALID_SLUG!!", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
	})

	t.Run("POST /community without CSRF returns 403", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/community", strings.NewReader("title=Test"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 without CSRF, got %d", rec.Code)
		}
	})

	t.Run("GET /admin/community renders moderation studio", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/admin/community?topic_id=00000000-0000-0000-0000-000000000101", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Moderasi Komunitas Belajar") || !strings.Contains(body, "Inspeksi &amp; Verifikasi Jawaban") {
			t.Fatalf("expected admin moderation studio and reply inspector in HTML")
		}
	})

	t.Run("POST /admin/community/topics/{id}/moderate without CSRF returns 403", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/admin/community/topics/00000000-0000-0000-0000-000000000101/moderate", strings.NewReader("status=locked"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 without admin session/CSRF, got %d", rec.Code)
		}
	})
}
