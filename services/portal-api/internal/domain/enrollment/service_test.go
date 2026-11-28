package enrollment

import (
	"context"
	"errors"
	"testing"
	"time"

	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/training"
)

type mockRepo struct {
	items map[string]*Enrollment
}

func newMockRepo() *mockRepo {
	return &mockRepo{items: make(map[string]*Enrollment)}
}

func (m *mockRepo) RecordManualOverride(ctx context.Context, id, reason, actor string) error {
	e, err := m.GetByID(ctx, id)
	if err != nil {
		return err
	}
	e.OverrideReason, e.ConfirmedBy = reason, actor
	return nil
}

func TestManualExistingPendingOverrideAndConfirmedRepeat(t *testing.T) {
	ctx := context.Background()
	repo := newMockRepo()
	cohortID := "cohort"
	closed := time.Now().Add(-time.Hour)
	program := &training.Program{Slug: "program", Courses: []training.CourseRef{{MoodleCourseID: 31}}, Cohorts: []training.Cohort{{ID: cohortID, Status: "scheduled", Capacity: 10, EnrollmentClosesAt: &closed}}}
	repo.items["pending"] = &Enrollment{ID: "pending", UserSubject: "subject", ProgramSlug: "program", CohortID: &cohortID, Status: StatusPending}
	provider := &mockMoodleClient{}
	svc := NewService(repo, &mockTrainingRepo{program: program}, provider)
	in := ManualEnrollInput{UserSubject: "subject", UserEmail: "learner@example.invalid", ProgramSlug: "program", CohortID: &cohortID}
	if _, err := svc.ManualEnroll(ctx, in, "admin"); !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("missing exception: %v", err)
	}
	in.OverrideReason = "Penugasan resmi setelah periode"
	item, err := svc.ManualEnroll(ctx, in, "admin")
	if err != nil || item.Status != StatusConfirmed || item.OverrideReason != in.OverrideReason {
		t.Fatalf("existing pending: %#v %v", item, err)
	}
	in.OverrideReason = ""
	if _, err = svc.ManualEnroll(ctx, in, "admin"); err != nil || len(provider.enrolledCourses) != 1 {
		t.Fatalf("repeat was not idempotent: %v", err)
	}
	in.UserSubject = in.UserEmail
	if _, err = svc.ManualEnroll(ctx, in, "admin"); !errors.Is(err, ErrValidation) {
		t.Fatal("email accepted as account subject")
	}
}

func (m *mockRepo) Create(ctx context.Context, e *Enrollment) error {
	m.items[e.ID] = e
	return nil
}

func (m *mockRepo) GetByID(ctx context.Context, id string) (*Enrollment, error) {
	e, ok := m.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (m *mockRepo) GetByUserAndProgram(ctx context.Context, userSubject, programSlug string) (*Enrollment, error) {
	for _, e := range m.items {
		if e.UserSubject == userSubject && e.ProgramSlug == programSlug {
			return e, nil
		}
	}
	return nil, ErrNotFound
}

func (m *mockRepo) UpdateStatus(ctx context.Context, id string, status Status, confirmedBy string, rejectionReason string) (*Enrollment, error) {
	e, ok := m.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	e.Status = status
	if status == StatusConfirmed {
		now := time.Now().UTC()
		e.ConfirmedAt = &now
		e.ConfirmedBy = confirmedBy
	}
	if status == StatusRejected {
		e.RejectionReason = rejectionReason
	}
	return e, nil
}

func (m *mockRepo) List(ctx context.Context, filter Filter) ([]Enrollment, int, Metrics, error) {
	var list []Enrollment
	metrics := Metrics{}
	for _, e := range m.items {
		metrics.TotalApplications++
		switch e.Status {
		case StatusPending:
			metrics.PendingCount++
		case StatusConfirmed:
			metrics.ConfirmedCount++
		case StatusRejected:
			metrics.RejectedCount++
		}
		list = append(list, *e)
	}
	return list, len(list), metrics, nil
}

func (m *mockRepo) CountConfirmedByCohort(ctx context.Context, cohortID string) (int, error) {
	count := 0
	for _, e := range m.items {
		if e.CohortID != nil && *e.CohortID == cohortID && e.Status == StatusConfirmed {
			count++
		}
	}
	return count, nil
}

func (m *mockRepo) IsUserEnrolledInProgram(ctx context.Context, userSubject, programSlug string) (bool, error) {
	for _, e := range m.items {
		if e.UserSubject == userSubject && e.ProgramSlug == programSlug && e.Status == StatusConfirmed {
			return true, nil
		}
	}
	return false, nil
}

type mockTrainingRepo struct {
	program *training.Program
}

func (m *mockTrainingRepo) Create(context.Context, *training.Program, string) error { return nil }
func (m *mockTrainingRepo) Update(context.Context, *training.Program, int64, string) error {
	return nil
}
func (m *mockTrainingRepo) GetByID(context.Context, string) (*training.Program, error) {
	if m.program != nil {
		return m.program, nil
	}
	return nil, training.ErrNotFound
}
func (m *mockTrainingRepo) GetPublishedBySlug(context.Context, string) (*training.Program, error) {
	if m.program != nil {
		return m.program, nil
	}
	return nil, training.ErrNotFound
}
func (m *mockTrainingRepo) ListPublic(context.Context, training.ListFilter) ([]training.Program, int, error) {
	return nil, 0, nil
}
func (m *mockTrainingRepo) ListAdmin(context.Context, training.ListFilter) ([]training.Program, int, error) {
	return nil, 0, nil
}

type mockMoodleClient struct {
	enrolledCourses []int
	resolveErr      error
	enrolErr        error
}

func (m *mockMoodleClient) ResolveCurrentUser(ctx context.Context, identity learning.FederatedIdentity) (*learning.LearningUser, error) {
	if m.resolveErr != nil {
		return nil, m.resolveErr
	}
	return &learning.LearningUser{ID: 10, Username: identity.Username, Email: identity.Email}, nil
}

func (m *mockMoodleClient) EnrolUser(ctx context.Context, userID int, courseID int, roleID int) error {
	if m.enrolErr != nil {
		return m.enrolErr
	}
	m.enrolledCourses = append(m.enrolledCourses, courseID)
	return nil
}

func TestApply_Success(t *testing.T) {
	cohortID := "cohort-1"
	prog := &training.Program{
		ID:    "prog-1",
		Slug:  "mtcna",
		Title: "MTCNA Training",
		Cohorts: []training.Cohort{
			{ID: cohortID, Status: "scheduled", Label: "Gelombang 1"},
		},
	}

	repo := newMockRepo()
	trainingRepo := &mockTrainingRepo{program: prog}
	moodleMock := &mockMoodleClient{}
	svc := NewService(repo, trainingRepo, moodleMock)

	in := ApplyInput{CohortID: cohortID, Notes: "Semangat belajar"}
	enr, err := svc.Apply(context.Background(), "user-sub-1", "Budi", "budi@example.com", "mtcna", in)
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	if enr.Status != StatusPending {
		t.Errorf("expected status pending, got %s", enr.Status)
	}
	if enr.CohortLabel != "Gelombang 1" {
		t.Errorf("expected cohort label 'Gelombang 1', got %s", enr.CohortLabel)
	}

	// Re-applying should fail with ErrAlreadyApplied
	_, err = svc.Apply(context.Background(), "user-sub-1", "Budi", "budi@example.com", "mtcna", in)
	if !errors.Is(err, ErrAlreadyApplied) {
		t.Errorf("expected ErrAlreadyApplied, got %v", err)
	}
}

func TestConfirm_AutoEnrolsMoodle(t *testing.T) {
	cohortID := "cohort-1"
	prog := &training.Program{
		ID:    "prog-1",
		Slug:  "mtcna",
		Title: "MTCNA Training",
		Cohorts: []training.Cohort{
			{ID: cohortID, Status: "scheduled", Label: "Gelombang 1"},
		},
		Courses: []training.CourseRef{
			{MoodleCourseID: 29, Required: true},
			{MoodleCourseID: 30, Required: false},
		},
	}

	repo := newMockRepo()
	trainingRepo := &mockTrainingRepo{program: prog}
	moodleMock := &mockMoodleClient{}
	svc := NewService(repo, trainingRepo, moodleMock)

	in := ApplyInput{CohortID: cohortID}
	enr, err := svc.Apply(context.Background(), "user-sub-1", "Budi", "budi@example.com", "mtcna", in)
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	confirmed, err := svc.Confirm(context.Background(), enr.ID, "admin-user")
	if err != nil {
		t.Fatalf("Confirm failed: %v", err)
	}

	if confirmed.Status != StatusConfirmed {
		t.Errorf("expected status confirmed, got %s", confirmed.Status)
	}
	if confirmed.ConfirmedBy != "admin-user" {
		t.Errorf("expected confirmed_by 'admin-user', got %s", confirmed.ConfirmedBy)
	}

	if len(moodleMock.enrolledCourses) != 2 {
		t.Fatalf("expected 2 enrolled courses in moodle, got %d", len(moodleMock.enrolledCourses))
	}
	if moodleMock.enrolledCourses[0] != 29 || moodleMock.enrolledCourses[1] != 30 {
		t.Errorf("unexpected courses enrolled: %v", moodleMock.enrolledCourses)
	}
}

func TestApply_CohortCapacityFull(t *testing.T) {
	cohortID := "cohort-limited"
	prog := &training.Program{
		ID:    "prog-1",
		Slug:  "mtcna",
		Title: "MTCNA Training",
		Cohorts: []training.Cohort{
			{ID: cohortID, Status: "scheduled", Label: "Gelombang Terbatas", Capacity: 1},
		},
	}

	repo := newMockRepo()
	trainingRepo := &mockTrainingRepo{program: prog}
	moodleMock := &mockMoodleClient{}
	svc := NewService(repo, trainingRepo, moodleMock)

	// Pre-fill 1 confirmed enrollment so capacity 1 is reached
	repo.items["enr-existing"] = &Enrollment{
		ID:          "enr-existing",
		UserSubject: "user-existing",
		ProgramSlug: "mtcna",
		CohortID:    &cohortID,
		Status:      StatusConfirmed,
	}

	in := ApplyInput{CohortID: cohortID, Notes: "Daftar gelombang penuh"}
	_, err := svc.Apply(context.Background(), "user-sub-2", "Ani", "ani@example.com", "mtcna", in)
	if !errors.Is(err, ErrCohortFull) {
		t.Fatalf("expected ErrCohortFull, got %v", err)
	}
}

func TestConfirm_CohortCapacityFull(t *testing.T) {
	cohortID := "cohort-limited"
	prog := &training.Program{
		ID:    "prog-1",
		Slug:  "mtcna",
		Title: "MTCNA Training",
		Cohorts: []training.Cohort{
			{ID: cohortID, Status: "scheduled", Label: "Gelombang Terbatas", Capacity: 1},
		},
	}

	repo := newMockRepo()
	trainingRepo := &mockTrainingRepo{program: prog}
	moodleMock := &mockMoodleClient{}
	svc := NewService(repo, trainingRepo, moodleMock)

	// User 1 is confirmed
	repo.items["enr-1"] = &Enrollment{
		ID:          "enr-1",
		UserSubject: "user-1",
		ProgramSlug: "mtcna",
		CohortID:    &cohortID,
		Status:      StatusConfirmed,
	}

	// User 2 has pending application
	repo.items["enr-2"] = &Enrollment{
		ID:          "enr-2",
		UserSubject: "user-2",
		ProgramSlug: "mtcna",
		CohortID:    &cohortID,
		Status:      StatusPending,
	}

	_, err := svc.Confirm(context.Background(), "enr-2", "admin-user")
	if !errors.Is(err, ErrCohortFull) {
		t.Fatalf("expected ErrCohortFull, got %v", err)
	}
}

func (m *mockRepo) CountOccupiedByCohort(ctx context.Context, id string) (int, error) {
	return m.CountConfirmedByCohort(ctx, id)
}
func (m *mockRepo) Reserve(ctx context.Context, id, actor string) (string, error) {
	_, err := m.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	return "attempt", nil
}
func (m *mockRepo) FinishSync(ctx context.Context, id, attempt, actor string, success bool) error {
	if success {
		_, err := m.UpdateStatus(ctx, id, StatusConfirmed, actor, "")
		return err
	}
	e, err := m.GetByID(ctx, id)
	if err != nil {
		return err
	}
	e.SyncState = "retry_required"
	return nil
}
func TestEnrollmentRejectsClosedWindowAndMismatchedManualCohort(t *testing.T) {
	closed := time.Now().Add(-time.Hour)
	repo := newMockRepo()
	moodle := &mockMoodleClient{}
	program := &training.Program{Slug: "program", Cohorts: []training.Cohort{{ID: "cohort", Status: "scheduled", EnrollmentClosesAt: &closed}}}
	svc := NewService(repo, &mockTrainingRepo{program: program}, moodle)
	if _, err := svc.Apply(context.Background(), "user", "User", "user@example.test", "program", ApplyInput{CohortID: "cohort"}); !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("closed window: %v", err)
	}
	bad := "other"
	if _, err := svc.ManualEnroll(context.Background(), ManualEnrollInput{UserSubject: "user", ProgramSlug: "program", CohortID: &bad}, "admin"); !errors.Is(err, ErrCohortNotFound) {
		t.Fatalf("mismatch: %v", err)
	}
	if len(moodle.enrolledCourses) != 0 {
		t.Fatal("invalid input reached Moodle")
	}
}
