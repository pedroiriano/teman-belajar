package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"teman-belajar-api/internal/domain/audit"
	"teman-belajar-api/internal/domain/enrollment"
	"teman-belajar-api/internal/transport/http/middleware"
	"testing"
)

type enrollmentAuditCapture struct{ event *audit.AuditEvent }

func (c *enrollmentAuditCapture) CreateEvent(_ context.Context, event *audit.AuditEvent) error {
	c.event = event
	return nil
}

func TestManualFailureAuditsExplicitException(t *testing.T) {
	capture := &enrollmentAuditCapture{}
	h := NewEnrollmentHandler(enrollment.NewService(nil, nil, nil), capture)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/enrollments/manual", strings.NewReader(`{"user_subject":"learner@example.invalid","user_email":"learner@example.invalid","program_slug":"uat","cohort_id":"cohort","override_reason":"Explicit late assignment"}`))
	req = req.WithContext(context.WithValue(req.Context(), middleware.ClaimsContextKey, middleware.CustomClaims{Subject: "admin", PreferredUsername: "admin"}))
	req.Header.Set("X-Correlation-ID", "uat-trace")
	response := httptest.NewRecorder()
	h.AdminManual(response, req)
	if response.Code != http.StatusUnprocessableEntity || capture.event == nil || capture.event.Result != "FAILURE" || capture.event.ActorUserID != "admin" || capture.event.TraceID != "uat-trace" || capture.event.Metadata["override_reason"] != "Explicit late assignment" {
		t.Fatalf("failed exception missing audit: %d %#v", response.Code, capture.event)
	}
}
