package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"teman-belajar-api/internal/adapters/moodle"
	"teman-belajar-api/internal/domain/learning"
)

// Runtime read UAT is restricted to the user's previously authorized own Moodle
// account 13. No participant enumeration, grades, attempts or completion writes.
type ownTranscriptProvider struct{ *moodle.Client }

func (p ownTranscriptProvider) ResolveCurrentUser(context.Context, learning.FederatedIdentity) (*learning.LearningUser, error) {
	return &learning.LearningUser{ID: 13}, nil
}
func TestBusinessRuntimeOwnTranscript(t *testing.T) {
	token := os.Getenv("TB_BUSINESS_MOODLE_TOKEN")
	if token == "" {
		t.Skip("explicit own-account Moodle runtime token required")
	}
	provider := ownTranscriptProvider{moodle.NewClient(moodle.Config{BaseURL: "http://moodle", PublicBaseURL: "http://localhost:8182", Token: token, Timeout: 10 * time.Second})}
	result, err := learning.NewService(provider).GetMyTranscript(context.Background(), learning.FederatedIdentity{Subject: "own-runtime-uat"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Summary.LearningHoursAvailable || result.Summary.TotalLearningHours != 0 {
		t.Fatal("invented duration")
	}
	if len(result.Courses) == 0 {
		t.Fatal("expected existing own courses")
	}
	for _, c := range result.Courses {
		if !c.Completed && c.CompletedAt != nil {
			t.Fatal("non-completed course has completion date")
		}
		if c.GradeState != "available" && c.FinalGrade != "Belum tersedia" {
			t.Fatal("unavailable grade inferred")
		}
	}
	t.Logf("PASS own transcript: %d courses retained; partial warnings=%d; no invented hours", len(result.Courses), len(result.Warnings))
}
