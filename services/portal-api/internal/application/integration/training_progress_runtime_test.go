package integration_test

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"os"
	"strconv"
	"teman-belajar-api/internal/adapters/moodle"
	"teman-belajar-api/internal/domain/enrollment"
	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/training"
	"teman-belajar-api/internal/repository/postgres"
	"testing"
	"time"
)

// Opt-in, read-only check of an existing local participant; never creates fixtures.
func TestTrainingProgressRuntimeReadOnly(t *testing.T) {
	slug := os.Getenv("TB_TRAINING_PROGRESS_PROGRAM")
	if slug == "" {
		t.Skip("opt-in local runtime check")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sql.Open("postgres", os.Getenv("TB_TRAINING_PROGRESS_DATABASE_URL"))
	if err != nil {
		t.Fatal("Portal database configuration unavailable")
	}
	defer db.Close()
	repo := postgres.NewTrainingRepository(db)
	registrations := postgres.NewEnrollmentRepository(db)
	client := moodle.NewClient(moodle.Config{BaseURL: os.Getenv("TB_TRAINING_PROGRESS_MOODLE_URL"), Token: os.Getenv("TB_MOODLE_WEBSERVICE_TOKEN"), Timeout: 10 * time.Second})
	public := training.NewService(repo, client, nil, "https://moodle.example.test")
	admin := enrollment.NewService(registrations, repo, client, public)
	rows, _, _, err := registrations.List(ctx, enrollment.Filter{ProgramSlug: slug, Status: "confirmed", Page: 1, PageSize: 1})
	if err != nil || len(rows) != 1 {
		t.Fatal("local confirmed participant unavailable")
	}
	participant := rows[0]
	identity := learning.FederatedIdentity{Subject: participant.UserSubject, Email: participant.UserEmail}
	learner, err := public.GetProgress(ctx, slug, identity)
	if err != nil {
		t.Fatal("learner progress read failed")
	}
	operator, err := admin.Progress(ctx, participant.ID, []string{"Portal Administrator"})
	if err != nil {
		t.Fatal("admin participant progress read failed")
	}
	if learner.ProgressPercent == nil || operator.ProgressPercent == nil || learner.Provenance.State != "fresh" || operator.Provenance.State != "fresh" {
		t.Fatal("live progress unavailable/degraded")
	}
	if *learner.ProgressPercent != *operator.ProgressPercent || learner.CompletedCourses != operator.CompletedCourses || learner.EnrolledCourses != operator.EnrolledCourses {
		t.Fatal("Admin and Portal progress disagree")
	}
	if expected, err := strconv.ParseFloat(os.Getenv("TB_TRAINING_PROGRESS_EXPECTED_PERCENT"), 64); err == nil && *learner.ProgressPercent != expected {
		t.Fatalf("activity percent expected %.1f, got %.1f", expected, *learner.ProgressPercent)
	}
	t.Logf("PASS: Moodle → adapter → learner/Admin aggregation; activity %.1f%%, formal completed %d/%d", *learner.ProgressPercent, learner.CompletedCourses, learner.TotalCourses)
}
