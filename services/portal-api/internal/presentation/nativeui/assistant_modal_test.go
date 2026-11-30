package nativeui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAssistantModalControlsAndConsecutiveMultiTurnSSE(t *testing.T) {
	handler, err := New("", "http://127.0.0.1:3100", "http://127.0.0.1:3101")
	if err != nil {
		t.Fatalf("New preview handler failed: %v", err)
	}

	// 1. Verify Portal home shell renders modal controls for multi-turn chat (Obrolan Baru & Hentikan)
	reqHome := httptest.NewRequest(http.MethodGet, "/", nil)
	recHome := httptest.NewRecorder()
	handler.ServeHTTP(recHome, reqHome)
	if recHome.Code != http.StatusOK {
		t.Fatalf("GET / returned %d", recHome.Code)
	}
	body := recHome.Body.String()
	for _, want := range []string{`id="ai-assistant-modal"`, `data-ai-reset`, `data-ai-stop`, `data-ai-form`, `data-ai-input`, `data-ai-submit`} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected portal modal HTML to contain %q", want)
		}
	}

	// 2. Verify consecutive multi-turn POST /api/public/assistant/chat SSE calls succeed without closing session
	turns := []map[string]any{
		{
			"question": "Alur pendaftaran pelatihan",
			"stream":   true,
		},
		{
			"question": "Kalau kuota penuh bagaimana?",
			"stream":   true,
			"history": []map[string]string{
				{"role": "user", "content": "Alur pendaftaran pelatihan"},
				{"role": "assistant", "content": "Pilih gelombang berstatus Buka."},
			},
		},
	}

	for idx, payload := range turns {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/public/assistant/chat", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("turn %d returned HTTP %d: %s", idx+1, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Header().Get("Content-Type"), "text/event-stream") {
			t.Fatalf("turn %d expected text/event-stream, got %q", idx+1, rec.Header().Get("Content-Type"))
		}
		sse := rec.Body.String()
		if !strings.Contains(sse, "event: delta") || !strings.Contains(sse, "event: done") {
			t.Fatalf("turn %d missing delta/done SSE events: %s", idx+1, sse)
		}
	}

	// 3. Verify Komunitas Belajar content type label is mapped cleanly
	if got := typeLabel("community"); got != "Komunitas Belajar" {
		t.Fatalf("expected typeLabel(community) = Komunitas Belajar, got %q", got)
	}
}
