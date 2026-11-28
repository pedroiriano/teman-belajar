package postgres

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"teman-belajar-api/internal/adapters/moodle"
	pathapp "teman-belajar-api/internal/application/learningpath"
	"teman-belajar-api/internal/domain/enrollment"
	"teman-belajar-api/internal/domain/learning"
	pathdomain "teman-belajar-api/internal/domain/learningpath"
	"teman-belajar-api/internal/domain/training"
	"teman-belajar-api/internal/domain/webinar"
)

func dsnWithSearchPath(dsn, schema string) string {
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		if parsed, err := url.Parse(dsn); err == nil {
			q := parsed.Query()
			q.Set("search_path", schema)
			parsed.RawQuery = q.Encode()
			return parsed.String()
		}
	}
	return dsn + " search_path=" + schema
}

func businessDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := "tb_business_uat_" + fmt.Sprint(time.Now().UnixNano())
	if _, err = db.Exec(`CREATE SCHEMA ` + pq.QuoteIdentifier(schema)); err != nil {
		t.Fatal(err)
	}
	isolated, err := sql.Open("postgres", dsnWithSearchPath(dsn, schema))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		isolated.Close()
		db.Exec(`DROP SCHEMA ` + pq.QuoteIdentifier(schema) + ` CASCADE`)
		db.Close()
	})
	// Only schema-owned fixture tables; no real users, programs or attendance.
	for _, name := range []string{"003_create_knowledge_tables.sql", "004_create_media_tables.sql", "005_create_engagement_tables.sql", "019_create_training_programs.sql", "020_create_microlearning.sql", "024_create_learning_paths.sql", "030_add_taxonomy_to_training_programs.sql", "031_create_training_program_enrollments.sql", "032_create_webinars_table.sql", "033_add_cohort_capacity.sql", "038_enrollment_reservations.sql", "041_create_asn_jp_tracking.sql", "043_training_facets_and_learning_journeys.sql", "044_selection_antiskip_survey_mentors.sql"} {
		content, err := os.ReadFile(filepath.Join("../../../migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = isolated.Exec(string(bytes.TrimPrefix(content, []byte{0xef, 0xbb, 0xbf}))); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	return isolated
}

type ownEnrolmentUAT struct {
	client    *moodle.Client
	fail      bool
	calls     int
	lastError error
}

func TestBusinessManualOverridePersistsBeforeFailedSync(t *testing.T) {
	db := businessDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	cohort := uuid.NewString()
	program := &training.Program{ID: uuid.NewString(), Slug: "uat-manual-override", Title: "UAT override", Status: training.StatusPublished, Version: 1, PublishedAt: &now, CreatedAt: now, UpdatedAt: now, Courses: []training.CourseRef{{MoodleCourseID: 31}}, Cohorts: []training.Cohort{{ID: cohort, Label: "UAT", Status: "scheduled", Capacity: 1}}}
	trainingRepo := NewTrainingRepository(db)
	if err := trainingRepo.Create(ctx, program, ""); err != nil {
		t.Fatal(err)
	}
	repo := NewEnrollmentRepository(db)
	svc := enrollment.NewService(repo, trainingRepo, &ownEnrolmentUAT{fail: true})
	item, err := svc.Apply(ctx, "own-subject", "UAT", "uat@example.invalid", program.Slug, enrollment.ApplyInput{CohortID: cohort})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE training_program_cohorts SET enrollment_closes_at=NOW()-INTERVAL '1 hour' WHERE id=$1`, cohort); err != nil {
		t.Fatal(err)
	}
	in := enrollment.ManualEnrollInput{UserSubject: "own-subject", ProgramSlug: program.Slug, CohortID: &cohort}
	if _, err = svc.ManualEnroll(ctx, in, "uat-admin"); err != enrollment.ErrRegistrationClosed {
		t.Fatalf("missing override: %v", err)
	}
	in.OverrideReason = "Penugasan resmi sesudah periode"
	if _, err = svc.ManualEnroll(ctx, in, "uat-admin"); err != enrollment.ErrMoodleEnrollment {
		t.Fatalf("sync outage: %v", err)
	}
	stored, err := repo.GetByID(ctx, item.ID)
	if err != nil || stored.OverrideReason != in.OverrideReason || stored.SyncState != "retry_required" || stored.ConfirmedBy != "uat-admin" {
		t.Fatalf("override lost on failure: %#v %v", stored, err)
	}
	if err = repo.RecordManualOverride(ctx, item.ID, "Do not overwrite the audit reason", "other"); err != enrollment.ErrSyncBusy {
		t.Fatalf("reserved reason overwritten: %v", err)
	}
	count, err := repo.CountOccupiedByCohort(ctx, cohort)
	if err != nil || count != 1 {
		t.Fatalf("reservation lost: %d %v", count, err)
	}
}

func (p *ownEnrolmentUAT) ResolveCurrentUser(context.Context, learning.FederatedIdentity) (*learning.LearningUser, error) {
	return &learning.LearningUser{ID: 13}, nil
}
func (p *ownEnrolmentUAT) EnrolUser(ctx context.Context, userID, courseID, roleID int) error {
	p.calls++
	if p.fail {
		return learning.ErrMoodleUnavailable
	}
	if userID != 13 || courseID != 31 {
		return enrollment.ErrForbidden
	}
	p.lastError = p.client.EnrolUser(ctx, userID, courseID, roleID)
	return p.lastError
}
func TestBusinessRuntimeEnrollmentRetry(t *testing.T) {
	token := os.Getenv("TB_BUSINESS_MOODLE_TOKEN")
	if token == "" {
		t.Skip("authorized own-account UAT token required")
	}
	client := moodle.NewClient(moodle.Config{BaseURL: "http://moodle", PublicBaseURL: "http://localhost:8182", Token: token, Timeout: 10 * time.Second})
	certificates, err := client.GetUserCertificates(context.Background(), &learning.LearningUser{ID: 13})
	if err != nil {
		t.Fatal(err)
	}
	fixtureExists := false
	for _, cert := range certificates {
		if cert.CourseID == 31 && cert.CustomCertID == 2 {
			fixtureExists = true
		}
	}
	if !fixtureExists {
		t.Fatal("previously authorized UAT fixture missing; do not enrol")
	}
	db := businessDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	cohort := uuid.NewString()
	program := &training.Program{ID: uuid.NewString(), Slug: "uat-native-retry", Title: "UAT only", Status: training.StatusPublished, Version: 1, PublishedAt: &now, CreatedAt: now, UpdatedAt: now, Courses: []training.CourseRef{{MoodleCourseID: 31, Required: true}}, Cohorts: []training.Cohort{{ID: cohort, Label: "UAT", Status: "scheduled", Capacity: 1}}}
	trainingRepo := NewTrainingRepository(db)
	if err := trainingRepo.Create(ctx, program, ""); err != nil {
		t.Fatal(err)
	}
	repo := NewEnrollmentRepository(db)
	provider := &ownEnrolmentUAT{client: client, fail: true}
	svc := enrollment.NewService(repo, trainingRepo, provider)
	applied, err := svc.Apply(ctx, "own-uat", "UAT", "uat@example.invalid", program.Slug, enrollment.ApplyInput{CohortID: cohort})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Confirm(ctx, applied.ID, "uat-admin"); err == nil {
		t.Fatal("outage claimed confirmation")
	}
	stored, err := repo.GetByID(ctx, applied.ID)
	if err != nil || stored.Status != enrollment.StatusPending || stored.SyncState != "retry_required" {
		t.Fatal("uncertain outcome not retained")
	}
	provider.fail = false
	confirmed, err := svc.Confirm(ctx, applied.ID, "uat-admin")
	if err != nil || confirmed.Status != enrollment.StatusConfirmed {
		t.Fatalf("native retry: %v; provider: %v", err, provider.lastError)
	}
	if _, err = svc.Confirm(ctx, applied.ID, "uat-admin"); err != nil || provider.calls != 2 {
		t.Fatal("repeat confirmation duplicated integration")
	}
}

func TestBusinessFlowAtomicSeatsAndRetry(t *testing.T) {
	db := businessDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	cohort := uuid.NewString()
	program := &training.Program{ID: uuid.NewString(), Slug: "uat-seats", Title: "UAT seats", Status: training.StatusPublished, Version: 1, PublishedAt: &now, CreatedAt: now, UpdatedAt: now, Cohorts: []training.Cohort{{ID: cohort, Label: "UAT", Status: "scheduled", Capacity: 1}}}
	if err := NewTrainingRepository(db).Create(ctx, program, ""); err != nil {
		t.Fatal(err)
	}
	repo := NewEnrollmentRepository(db)
	ids := []string{uuid.NewString(), uuid.NewString()}
	for i, id := range ids {
		e := &enrollment.Enrollment{ID: id, UserSubject: fmt.Sprint(i), ProgramSlug: program.Slug, CohortID: &cohort, Status: enrollment.StatusPending, AppliedAt: now, CreatedAt: now, UpdatedAt: now}
		if err := repo.Create(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	var successes atomic.Int32
	var winner, attempt string
	var mu sync.Mutex
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			token, err := repo.Reserve(ctx, id, "uat-admin")
			if err == nil {
				successes.Add(1)
				mu.Lock()
				winner, attempt = id, token
				mu.Unlock()
			} else if err != enrollment.ErrCohortFull {
				t.Errorf("unexpected reservation: %v", err)
			}
		}(id)
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatalf("overbooking: %d", successes.Load())
	}
	if _, err := repo.UpdateStatus(ctx, winner, enrollment.StatusRejected, "admin", "reject"); err == nil {
		t.Fatal("reserved application rejected during integration")
	}
	if err := repo.FinishSync(ctx, winner, attempt, "admin", false); err != nil {
		t.Fatal(err)
	}
	item, _ := repo.GetByID(ctx, winner)
	if item.Status != enrollment.StatusPending || item.SyncState != "retry_required" {
		t.Fatal("failed sync claimed access")
	}
	retry, err := repo.Reserve(ctx, winner, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.FinishSync(ctx, winner, attempt, "admin", true); err == nil {
		t.Fatal("old attempt finalized new lease")
	}
	if err := repo.FinishSync(ctx, winner, retry, "admin", true); err != nil {
		t.Fatal(err)
	}
	count, _ := repo.CountOccupiedByCohort(ctx, cohort)
	if count != 1 {
		t.Fatalf("seat count %d", count)
	}
	item, _ = repo.GetByID(ctx, winner)
	if item.Status != enrollment.StatusConfirmed || item.SyncState != "synced" {
		t.Fatal("successful sync not confirmed")
	}
	if token, err := repo.Reserve(ctx, winner, "admin"); err != nil || token != "" {
		t.Fatal("repeat confirmation not idempotent")
	}
}

type webinarReadBridge struct{ repo *WebinarRepository }

func (b webinarReadBridge) Get(ctx context.Context, identity webinar.Identity, id int) (webinar.Session, error) {
	return b.repo.GetByID(ctx, id, identity.Subject)
}
func TestBusinessFlowAttendanceToPath(t *testing.T) {
	db := businessDB(t)
	ctx := context.Background()
	repo := NewWebinarRepository(db)
	session, err := repo.Create(ctx, webinar.CreateWebinarInput{Title: "UAT attendance", StartsAt: time.Now().Add(time.Hour), EndsAt: time.Now().Add(2 * time.Hour), Capacity: 2, Timezone: "Asia/Jakarta"}, "uat")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Register(ctx, session.ID, webinar.Identity{Subject: "uat-learner"}, "UAT", "uat@example.invalid", "key"); err != nil {
		t.Fatal(err)
	}
	attendees, err := repo.ListAttendees(ctx, session.ID)
	if err != nil || len(attendees) != 1 {
		t.Fatal(err)
	}
	if err = repo.UpdateAttendance(ctx, session.ID, attendees[0].ID, "attended"); err == nil {
		t.Fatal("future webinar produced attendance")
	}
	// Change only isolated fixture schedule to exercise a completed session.
	if _, err = db.Exec(`UPDATE webinars SET starts_at=NOW()-INTERVAL '2 hours',ends_at=NOW()-INTERVAL '1 hour' WHERE id=$1`, session.ID); err != nil {
		t.Fatal(err)
	}
	adapter := pathapp.NewSourceAdapter(nil, nil, nil, webinarReadBridge{repo}, nil, "")
	items := []pathdomain.Item{{Key: "webinar", Kind: pathdomain.KindWebinar, SourceRef: fmt.Sprint(session.ID)}}
	state, _ := adapter.ProgressForLearner(ctx, items, pathdomain.LearnerIdentity{Subject: "uat-learner"})
	if state["webinar"].State == "completed" {
		t.Fatal("time proved attendance")
	}
	if err = repo.UpdateAttendance(ctx, session.ID, attendees[0].ID, "attended"); err != nil {
		t.Fatal(err)
	}
	if err = repo.UpdateAttendance(ctx, session.ID, attendees[0].ID, "attended"); err != nil {
		t.Fatal(err)
	}
	detail, err := repo.GetByID(ctx, session.ID, "uat-learner")
	if err != nil || !detail.Registered || detail.AttendanceState != "attended" {
		t.Fatalf("detail mapping: %#v %v", detail, err)
	}
	list, err := repo.List(ctx, webinar.Filter{}, "uat-learner")
	if err != nil || len(list.Items) != 1 || list.Items[0].AttendanceState != "attended" {
		t.Fatalf("list mapping: %#v %v", list, err)
	}
	state, _ = adapter.ProgressForLearner(ctx, items, pathdomain.LearnerIdentity{Subject: "uat-learner"})
	if state["webinar"].State != "completed" {
		t.Fatalf("path: %#v", state)
	}
	if err = repo.UpdateAttendance(ctx, session.ID, attendees[0].ID, "absent"); err != nil {
		t.Fatal(err)
	}
	state, _ = adapter.ProgressForLearner(ctx, items, pathdomain.LearnerIdentity{Subject: "uat-learner"})
	if state["webinar"].State == "completed" {
		t.Fatal("absence became completion")
	}
	if err = repo.UpdateAttendance(ctx, session.ID, attendees[0].ID, "attended"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE webinars SET status='cancelled' WHERE id=$1`, session.ID); err != nil {
		t.Fatal(err)
	}
	state, _ = adapter.ProgressForLearner(ctx, items, pathdomain.LearnerIdentity{Subject: "uat-learner"})
	if state["webinar"].State == "completed" {
		t.Fatal("cancelled webinar retained completion")
	}
	if err = repo.UpdateAttendance(ctx, session.ID, attendees[0].ID, "attended"); err == nil {
		t.Fatal("cancelled webinar accepted attendance")
	}
}
