package enrollment

import (
	"context"
	"errors"
	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/training"
	"testing"
)

type progressStub struct {
	identity learning.FederatedIdentity
	slug     string
	calls    int
}

func (p *progressStub) GetProgress(_ context.Context, slug string, identity learning.FederatedIdentity) (*training.ProgramProgress, error) {
	p.identity, p.slug = identity, slug
	p.calls++
	value := 50.0
	return &training.ProgramProgress{ProgressPercent: &value}, nil
}

func TestAdminProgressUsesStoredParticipantAndDeniesLearner(t *testing.T) {
	repo := newMockRepo()
	repo.items["registration"] = &Enrollment{UserSubject: "participant-sub", UserEmail: "participant@example.test", ProgramSlug: "program", Status: StatusConfirmed}
	reader := &progressStub{}
	svc := NewService(repo, &mockTrainingRepo{}, nil, reader)
	if _, err := svc.Progress(context.Background(), "registration", []string{"Learner"}); !errors.Is(err, ErrForbidden) || reader.calls != 0 {
		t.Fatalf("learner must not read another participant: %v", err)
	}
	result, err := svc.Progress(context.Background(), "registration", []string{"Portal Administrator"})
	if err != nil || result.ProgressPercent == nil || reader.identity.Subject != "participant-sub" || reader.slug != "program" {
		t.Fatalf("must use stored identity: %v %#v", err, reader)
	}
	if _, err := svc.Progress(context.Background(), "missing", []string{"Portal Administrator"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing enrollment: %v", err)
	}
}

func TestMoodleFailureRetainsPendingForRetry(t *testing.T) {
	for _, test := range []struct {
		name   string
		client *mockMoodleClient
		want   error
	}{
		{"mapping", &mockMoodleClient{resolveErr: learning.ErrLearningUserNotMapped}, ErrUserResolution},
		{"enrolment", &mockMoodleClient{enrolErr: learning.ErrMoodleUnavailable}, ErrMoodleEnrollment},
	} {
		t.Run(test.name, func(t *testing.T) {
			cohort := "scheduled-cohort"
			repo := newMockRepo()
			repo.items["pending"] = &Enrollment{ID: "pending", UserSubject: "learner", ProgramSlug: "program", CohortID: &cohort, Status: StatusPending}
			svc := NewService(repo, &mockTrainingRepo{program: &training.Program{Slug: "program", Cohorts: []training.Cohort{{ID: cohort, Status: "scheduled", Capacity: 10}}, Courses: []training.CourseRef{{MoodleCourseID: 10}}}}, test.client)
			if _, err := svc.Confirm(context.Background(), "pending", "admin"); !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
			if repo.items["pending"].Status != StatusPending {
				t.Fatal("failed Moodle enrolment must remain pending")
			}
			if _, err := svc.ManualEnroll(context.Background(), ManualEnrollInput{UserSubject: "other", ProgramSlug: "program", CohortID: &cohort}, "admin"); !errors.Is(err, test.want) {
				t.Fatalf("manual error: %v", err)
			}
			if len(repo.items) != 2 {
				t.Fatal("failed manual attempt must remain available for retry")
			}
			for _, item := range repo.items {
				if item.Status != StatusPending || item.SyncState != "retry_required" {
					t.Fatal("failed integration claimed confirmation or lost retry state")
				}
			}
		})
	}
}
