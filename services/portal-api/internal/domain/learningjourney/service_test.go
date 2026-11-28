package learningjourney

import (
	"context"
	"testing"

	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/learningpath"
)

type stubRepo struct {
	journey *Journey
}

func (r *stubRepo) Create(context.Context, *Journey, string) error        { return nil }
func (r *stubRepo) Update(context.Context, *Journey, int64, string) error { return nil }
func (r *stubRepo) GetByID(context.Context, string) (*Journey, error)     { return r.journey, nil }
func (r *stubRepo) GetPublishedBySlug(context.Context, string) (*Journey, error) {
	if r.journey == nil {
		return nil, ErrNotFound
	}
	return r.journey, nil
}
func (r *stubRepo) ListPublic(context.Context, Filter) ([]Journey, int, error) {
	return []Journey{*r.journey}, 1, nil
}
func (r *stubRepo) ListAdmin(context.Context, Filter) ([]Journey, int, error) {
	return []Journey{*r.journey}, 1, nil
}

type stubPathProgress struct {
	bySlug map[string]*learningpath.Progress
}

func (s *stubPathProgress) Progress(_ context.Context, slug, _ string, _ ...learningpath.LearnerIdentity) (*learningpath.Progress, error) {
	return s.bySlug[slug], nil
}

func TestJourneyProgressMarksUnmetPrerequisitesBelumMemenuhiSyarat(t *testing.T) {
	j := &Journey{
		ID:     "5b700000-0000-4000-8000-000000000001",
		Slug:   "journey-spbe",
		Title:  "Journey SPBE",
		Status: StatusPublished,
		Paths: []JourneyPath{
			{LearningPathID: "11111111-1111-4111-8111-111111111111", Slug: "path-1", Title: "Fondasi SPBE", Required: true},
			{LearningPathID: "22222222-2222-4222-8222-222222222222", Slug: "path-2", Title: "Lanjutan SPBE", Required: true, PrerequisitePathIDs: []string{"11111111-1111-4111-8111-111111111111"}},
		},
	}
	svc := NewService(&stubRepo{journey: j}, &stubPathProgress{
		bySlug: map[string]*learningpath.Progress{
			"path-1": {CompletedItems: 1, TotalItems: 2, ProgressPercent: 50},
			"path-2": {CompletedItems: 0, TotalItems: 2, ProgressPercent: 0},
		},
	}, nil)

	prog, err := svc.GetProgress(context.Background(), "journey-spbe", learning.FederatedIdentity{Subject: "user-1"})
	if err != nil {
		t.Fatalf("GetProgress failed: %v", err)
	}
	if len(prog.Stages) != 2 {
		t.Fatalf("expected 2 stages, got %d", len(prog.Stages))
	}
	if prog.Stages[0].Locked || prog.Stages[0].State != "in_progress" {
		t.Fatalf("stage 0 should be unlocked & in_progress, got locked=%v state=%s", prog.Stages[0].Locked, prog.Stages[0].State)
	}
	if !prog.Stages[1].Locked || prog.Stages[1].WarningLabel != "Belum Memenuhi Syarat" {
		t.Fatalf("stage 1 must be locked with Belum Memenuhi Syarat, got locked=%v warning=%q", prog.Stages[1].Locked, prog.Stages[1].WarningLabel)
	}
	if len(prog.Stages[1].UnmetPrerequisites) != 1 || prog.Stages[1].UnmetPrerequisites[0] != "Fondasi SPBE" {
		t.Fatalf("expected unmet prerequisite Fondasi SPBE, got %v", prog.Stages[1].UnmetPrerequisites)
	}
}
