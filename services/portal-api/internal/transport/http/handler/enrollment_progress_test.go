package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"teman-belajar-api/internal/domain/enrollment"
	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/training"
	"teman-belajar-api/internal/transport/http/handler"
	"teman-belajar-api/internal/transport/http/middleware"
	"testing"
)

type progressEnrollmentRepo struct{ enrollment.Repository }

func (*progressEnrollmentRepo) GetByID(context.Context, string) (*enrollment.Enrollment, error) {
	return &enrollment.Enrollment{UserSubject: "stored-participant", ProgramSlug: "program"}, nil
}

type enrollmentProgressReader struct{ subject string }

func (p *enrollmentProgressReader) GetProgress(_ context.Context, _ string, identity learning.FederatedIdentity) (*training.ProgramProgress, error) {
	p.subject = identity.Subject
	value := 100.0
	return &training.ProgramProgress{ProgressPercent: &value, Provenance: training.Provenance{Source: "moodle", State: "fresh"}}, nil
}

func TestEnrollmentProgressRequiresAdminAndUsesStoredIdentity(t *testing.T) {
	for _, test := range []struct {
		role string
		id   string
		want int
	}{
		{"Learner", "13000000-0000-4000-8000-000000000001", 403},
		{"Portal Administrator", "invalid", 400},
		{"Portal Administrator", "13000000-0000-4000-8000-000000000001", 200},
	} {
		reader := &enrollmentProgressReader{}
		h := handler.NewEnrollmentHandler(enrollment.NewService(&progressEnrollmentRepo{}, nil, nil, reader), nil)
		request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/enrollments/"+test.id+"/progress?user_subject=attacker", nil)
		request.SetPathValue("id", test.id)
		claims := middleware.CustomClaims{Subject: "admin"}
		claims.RealmAccess.Roles = []string{test.role}
		request = request.WithContext(context.WithValue(request.Context(), middleware.ClaimsContextKey, claims))
		response := httptest.NewRecorder()
		h.AdminProgress(response, request)
		if response.Code != test.want {
			t.Fatalf("%s: expected %d, got %d", test.role, test.want, response.Code)
		}
		if test.want == 200 && (reader.subject != "stored-participant" || response.Header().Get("Cache-Control") != "private, no-store") {
			t.Fatal("participant isolation or cache policy failed")
		}
		if test.want != 200 && reader.subject != "" {
			t.Fatal("denied request must not call Moodle")
		}
	}
	h := handler.NewEnrollmentHandler(enrollment.NewService(nil, nil, nil), nil)
	response := httptest.NewRecorder()
	h.AdminProgress(response, httptest.NewRequest(http.MethodGet, "/progress", nil))
	if response.Code != 401 {
		t.Fatalf("anonymous progress must return 401, got %d", response.Code)
	}
}
