package moodle

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"teman-belajar-api/internal/domain/learning"
)

func TestClientRetryRecoversFromTransientError(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, Token: "tok", Timeout: 2 * time.Second, MaxRetries: 2})
	var out map[string]bool
	if err := client.callWS(context.Background(), "core_webservice_get_site_info", nil, &out); err != nil {
		t.Fatalf("expected retry to recover, got %v", err)
	}
	if !out["ok"] || hits.Load() != 2 {
		t.Fatalf("expected 2 attempts and ok=true, got hits=%d out=%v", hits.Load(), out)
	}
}

func TestClientCircuitBreakerOpensAfterConsecutiveFailures(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	client := NewClient(Config{
		BaseURL:          srv.URL,
		Token:            "tok",
		Timeout:          2 * time.Second,
		MaxRetries:       0,
		FailureThreshold: 2,
		ResetTimeout:     5 * time.Second,
	})

	_ = client.callWS(context.Background(), "core_webservice_get_site_info", nil, nil)
	_ = client.callWS(context.Background(), "core_webservice_get_site_info", nil, nil)
	beforeThird := hits.Load()
	err := client.callWS(context.Background(), "core_webservice_get_site_info", nil, nil)
	if !errors.Is(err, learning.ErrMoodleUnavailable) {
		t.Fatalf("expected ErrMoodleUnavailable when circuit open, got %v", err)
	}
	if hits.Load() != beforeThird {
		t.Fatalf("circuit breaker should short-circuit without calling upstream (hits before=%d after=%d)", beforeThird, hits.Load())
	}
}
