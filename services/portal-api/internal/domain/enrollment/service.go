package enrollment

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/training"
)

type MoodleClient interface {
	ResolveCurrentUser(ctx context.Context, identity learning.FederatedIdentity) (*learning.LearningUser, error)
	EnrolUser(ctx context.Context, userID int, courseID int, roleID int) error
}

type Service struct {
	repo           Repository
	trainingRepo   training.Repository
	moodleClient   MoodleClient
	progressReader ProgressReader
}

type SelectionRepository interface {
	CreateWaitlisted(ctx context.Context, e *Enrollment, maxWaitlist int) (*Enrollment, error)
	SubmitDocument(ctx context.Context, userSubject, programSlug, docURL, filename, notes string) (*Enrollment, error)
	VerifyDocument(ctx context.Context, id, decision, notes string) (*Enrollment, error)
	RecordSubstanceTest(ctx context.Context, id string, score float64, passed bool, notes string) (*Enrollment, error)
	PromoteWaitlist(ctx context.Context, id string) (*Enrollment, error)
	PromoteNextWaitlistForCohort(ctx context.Context, cohortID string) (*Enrollment, error)
}

type SubmitDocumentInput struct {
	DocumentURL      string `json:"document_url"`
	DocumentFilename string `json:"document_filename"`
	Notes            string `json:"notes,omitempty"`
}

type VerifyDocumentInput struct {
	Decision string `json:"decision"` // verified, revision_needed, rejected
	Notes    string `json:"notes,omitempty"`
}

type SubstanceTestInput struct {
	Score  float64 `json:"score"`
	Passed bool    `json:"passed"`
	Notes  string  `json:"notes,omitempty"`
}

type ProgressReader interface {
	GetProgress(context.Context, string, learning.FederatedIdentity) (*training.ProgramProgress, error)
}

func NewService(repo Repository, trainingRepo training.Repository, moodleClient MoodleClient, readers ...ProgressReader) *Service {
	svc := &Service{
		repo:         repo,
		trainingRepo: trainingRepo,
		moodleClient: moodleClient,
	}
	if len(readers) > 0 {
		svc.progressReader = readers[0]
	}
	return svc
}

// Progress reads the stored participant's Moodle state; callers cannot submit a learner identity.
func (s *Service) Progress(ctx context.Context, id string, roles []string) (*training.ProgramProgress, error) {
	allowed := false
	for _, role := range roles {
		switch role {
		case "Portal Administrator", "Content Editor", "Reviewer", "Super Administrator", "Administrator":
			allowed = true
		}
	}
	if !allowed {
		return nil, ErrForbidden
	}
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if s.progressReader == nil {
		return nil, ErrMoodleEnrollment
	}
	readCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	progress, err := s.progressReader.GetProgress(readCtx, item.ProgramSlug, learning.FederatedIdentity{Subject: item.UserSubject, Email: item.UserEmail})
	if errors.Is(err, training.ErrNotFound) {
		return nil, ErrProgramNotFound
	}
	return progress, err
}

func (s *Service) enrolCourses(ctx context.Context, prog *training.Program, identity learning.FederatedIdentity) error {
	if s.moodleClient == nil || len(prog.Courses) == 0 {
		return ErrMoodleEnrollment
	}
	user, err := s.moodleClient.ResolveCurrentUser(ctx, identity)
	if err != nil || user == nil || user.ID <= 0 {
		return ErrUserResolution
	}
	for _, ref := range prog.Courses {
		if err := s.moodleClient.EnrolUser(ctx, user.ID, ref.MoodleCourseID, 5); err != nil {
			return ErrMoodleEnrollment
		}
	}
	return nil
}

func (s *Service) Apply(ctx context.Context, userSubject, userName, userEmail, programSlug string, in ApplyInput) (*Enrollment, error) {
	if err := in.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	prog, err := s.trainingRepo.GetPublishedBySlug(ctx, programSlug)
	if err != nil {
		if errors.Is(err, training.ErrNotFound) {
			return nil, ErrProgramNotFound
		}
		return nil, err
	}

	var matchedCohort *training.Cohort
	for _, c := range prog.Cohorts {
		if c.ID == in.CohortID {
			cohortCopy := c
			matchedCohort = &cohortCopy
			break
		}
	}
	if matchedCohort == nil {
		return nil, ErrCohortNotFound
	}

	if err := validateCohort(*matchedCohort, false); err != nil {
		return nil, err
	}

	// Enforce sequential training program prerequisites server-side
	if len(prog.PrerequisiteProgramSlugs) > 0 {
		missing := s.evaluateMissingPrerequisites(ctx, userSubject, userEmail, prog)
		if len(missing) > 0 {
			titles := make([]string, 0, len(missing))
			for _, m := range missing {
				titles = append(titles, m.Title)
			}
			return nil, fmt.Errorf("%w (%s)", ErrPrerequisiteNotMet, strings.Join(titles, ", "))
		}
	}

	// Check cohort capacity — if full and waitlist is configured, automatically place in FIFO Waiting List
	placeInWaitlist := false
	if matchedCohort.Capacity > 0 {
		confirmedCount, err := s.repo.CountOccupiedByCohort(ctx, matchedCohort.ID)
		if err != nil {
			return nil, err
		}
		if confirmedCount >= matchedCohort.Capacity {
			if matchedCohort.WaitlistCapacity > 0 {
				if _, ok := s.repo.(SelectionRepository); ok {
					placeInWaitlist = true
				}
			}
			if !placeInWaitlist {
				return nil, ErrCohortFull
			}
		}
	}

	// Fail closed on storage failures.
	// Check if already applied
	existing, err := s.repo.GetByUserAndProgram(ctx, userSubject, programSlug)
	if err == nil && existing != nil {
		if existing.Status == StatusPending || existing.Status == StatusDocumentReview || existing.Status == StatusSubstanceTest || existing.Status == StatusWaitlisted || existing.Status == StatusConfirmed {
			return nil, ErrAlreadyApplied
		}
	}

	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	now := time.Now().UTC()
	cohortID := matchedCohort.ID
	docStatus := "not_required"
	if matchedCohort.RequiresDocuments {
		docStatus = "pending_upload"
	}
	enrollment := &Enrollment{
		ID:             uuid.New().String(),
		UserSubject:    userSubject,
		UserName:       userName,
		UserEmail:      userEmail,
		ProgramSlug:    prog.Slug,
		ProgramTitle:   prog.Title,
		CohortID:       &cohortID,
		CohortLabel:    matchedCohort.Label,
		Status:         StatusPending,
		DocumentStatus: docStatus,
		Notes:          strings.TrimSpace(in.Notes),
		AppliedAt:      now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if placeInWaitlist {
		selRepo := s.repo.(SelectionRepository)
		enrollment.Status = StatusWaitlisted
		return selRepo.CreateWaitlisted(ctx, enrollment, matchedCohort.WaitlistCapacity)
	}

	if err := s.repo.Create(ctx, enrollment); err != nil {
		if errors.Is(err, ErrCohortFull) && matchedCohort.WaitlistCapacity > 0 {
			if selRepo, ok := s.repo.(SelectionRepository); ok {
				enrollment.Status = StatusWaitlisted
				return selRepo.CreateWaitlisted(ctx, enrollment, matchedCohort.WaitlistCapacity)
			}
		}
		return nil, err
	}

	return enrollment, nil
}

func (s *Service) SubmitDocument(ctx context.Context, userSubject, programSlug string, in SubmitDocumentInput) (*Enrollment, error) {
	selRepo, ok := s.repo.(SelectionRepository)
	if !ok {
		return nil, ErrValidation
	}
	docURL := strings.TrimSpace(in.DocumentURL)
	filename := strings.TrimSpace(in.DocumentFilename)
	if docURL == "" || len(docURL) > 500 || filename == "" || len(filename) > 255 {
		return nil, ErrValidation
	}
	return selRepo.SubmitDocument(ctx, userSubject, programSlug, docURL, filename, strings.TrimSpace(in.Notes))
}

func (s *Service) VerifyDocument(ctx context.Context, id string, in VerifyDocumentInput) (*Enrollment, error) {
	selRepo, ok := s.repo.(SelectionRepository)
	if !ok {
		return nil, ErrValidation
	}
	dec := strings.ToLower(strings.TrimSpace(in.Decision))
	if dec != "verified" && dec != "revision_needed" && dec != "rejected" {
		return nil, ErrValidation
	}
	return selRepo.VerifyDocument(ctx, id, dec, strings.TrimSpace(in.Notes))
}

func (s *Service) RecordSubstanceTest(ctx context.Context, id string, in SubstanceTestInput) (*Enrollment, error) {
	selRepo, ok := s.repo.(SelectionRepository)
	if !ok {
		return nil, ErrValidation
	}
	if in.Score < 0 || in.Score > 100 {
		return nil, ErrValidation
	}
	return selRepo.RecordSubstanceTest(ctx, id, in.Score, in.Passed, strings.TrimSpace(in.Notes))
}

func (s *Service) PromoteWaitlist(ctx context.Context, id string) (*Enrollment, error) {
	selRepo, ok := s.repo.(SelectionRepository)
	if !ok {
		return nil, ErrValidation
	}
	return selRepo.PromoteWaitlist(ctx, id)
}

func (s *Service) evaluateMissingPrerequisites(ctx context.Context, userSubject, userEmail string, prog *training.Program) []PrerequisiteWarning {
	if prog == nil || len(prog.PrerequisiteProgramSlugs) == 0 {
		return nil
	}
	missing := make([]PrerequisiteWarning, 0)
	for _, preSlug := range prog.PrerequisiteProgramSlugs {
		preTitle := preSlug
		if preProg, err := s.trainingRepo.GetPublishedBySlug(ctx, preSlug); err == nil && preProg != nil && preProg.Title != "" {
			preTitle = preProg.Title
		}
		completed := false
		if s.progressReader != nil {
			checkCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
			tpProg, err := s.progressReader.GetProgress(checkCtx, preSlug, learning.FederatedIdentity{Subject: userSubject, Email: userEmail})
			cancel()
			if err == nil && tpProg != nil && tpProg.TotalCourses > 0 && (tpProg.CompletedCourses >= tpProg.TotalCourses || (tpProg.ProgressPercent != nil && *tpProg.ProgressPercent >= 100)) {
				completed = true
			}
		}
		if !completed {
			missing = append(missing, PrerequisiteWarning{Slug: preSlug, Title: preTitle, Completed: false})
		}
	}
	return missing
}

func (s *Service) MyStatus(ctx context.Context, userSubject, programSlug string, userEmail ...string) (*UserEnrollmentStatus, error) {
	email := ""
	if len(userEmail) > 0 {
		email = userEmail[0]
	}
	status := &UserEnrollmentStatus{PrerequisitesMet: true}
	if prog, err := s.trainingRepo.GetPublishedBySlug(ctx, programSlug); err == nil && prog != nil && len(prog.PrerequisiteProgramSlugs) > 0 {
		missing := s.evaluateMissingPrerequisites(ctx, userSubject, email, prog)
		if len(missing) > 0 {
			status.PrerequisitesMet = false
			status.PrerequisiteWarning = "Belum Memenuhi Syarat"
			status.MissingPrerequisites = missing
		}
	}
	existing, err := s.repo.GetByUserAndProgram(ctx, userSubject, programSlug)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			status.HasApplication = false
			return status, nil
		}
		return nil, err
	}

	status.HasApplication = true
	status.Enrollment = existing
	return status, nil
}

func (s *Service) ListAdmin(ctx context.Context, filter Filter) (*ListResponse, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 10
	}

	items, total, metrics, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := 1
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(filter.PageSize)))
	}

	return &ListResponse{
		Data: items,
		Pagination: Pagination{
			Page:       filter.Page,
			PageSize:   filter.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
		Metrics: metrics,
	}, nil
}

func (s *Service) Confirm(ctx context.Context, id string, confirmedBy string) (*Enrollment, error) {
	enrollment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if enrollment.Status == StatusConfirmed {
		return enrollment, nil
	}

	if enrollment.Status != StatusPending {
		return nil, fmt.Errorf("%w: only a pending application can be confirmed", ErrInvalidStatus)
	}

	prog, err := s.trainingRepo.GetPublishedBySlug(ctx, enrollment.ProgramSlug)
	if err != nil {
		return nil, ErrProgramNotFound
	}
	if enrollment.CohortID == nil {
		return nil, ErrCohortNotFound
	}
	cohort, err := findCohort(prog, *enrollment.CohortID)
	if err != nil {
		return nil, err
	}
	if err := validateCohort(cohort, enrollment.OverrideReason != "" || enrollment.SyncState == "retry_required" || enrollment.SyncState == "in_progress"); err != nil {
		return nil, err
	}
	if cohort.Capacity > 0 && enrollment.SyncState != "retry_required" && enrollment.SyncState != "in_progress" {
		count, err := s.repo.CountOccupiedByCohort(ctx, cohort.ID)
		if err != nil {
			return nil, err
		}
		if count >= cohort.Capacity {
			return nil, ErrCohortFull
		}
	}
	attempt, err := s.repo.Reserve(ctx, id, confirmedBy)
	if err != nil {
		return nil, err
	}
	if attempt == "" {
		return s.repo.GetByID(ctx, id)
	}
	syncCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	syncErr := s.enrolCourses(syncCtx, prog, learning.FederatedIdentity{Subject: enrollment.UserSubject, Email: enrollment.UserEmail, Username: enrollment.UserName})
	// Finalize even if the HTTP caller disconnected. Keep the seat on an
	// uncertain external outcome; retry repeats native idempotent enrolment.
	finishCtx, finishCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer finishCancel()
	if err := s.repo.FinishSync(finishCtx, id, attempt, confirmedBy, syncErr == nil); err != nil {
		return nil, err
	}
	if syncErr != nil {
		return nil, syncErr
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Reject(ctx context.Context, id string, confirmedBy string, in RejectInput) (*Enrollment, error) {
	if err := in.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	enrollment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if enrollment.Status == StatusConfirmed {
		return nil, fmt.Errorf("%w: cannot reject already confirmed enrollment", ErrInvalidStatus)
	}

	updated, err := s.repo.UpdateStatus(ctx, id, StatusRejected, confirmedBy, strings.TrimSpace(in.Reason))
	if err != nil {
		return nil, err
	}
	if enrollment.CohortID != nil && *enrollment.CohortID != "" {
		if selRepo, ok := s.repo.(SelectionRepository); ok {
			_, _ = selRepo.PromoteNextWaitlistForCohort(ctx, *enrollment.CohortID)
		}
	}

	return updated, nil
}

func (s *Service) ManualEnroll(ctx context.Context, in ManualEnrollInput, confirmedBy string) (*Enrollment, error) {
	if err := in.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	prog, err := s.trainingRepo.GetPublishedBySlug(ctx, in.ProgramSlug)
	if err != nil {
		if errors.Is(err, training.ErrNotFound) {
			return nil, ErrProgramNotFound
		}
		return nil, err
	}

	cohort, err := findCohort(prog, *in.CohortID)
	if err != nil {
		return nil, err
	}
	override := strings.TrimSpace(in.OverrideReason)
	existing, err := s.repo.GetByUserAndProgram(ctx, in.UserSubject, prog.Slug)
	if err == nil && existing != nil && (existing.Status == StatusPending || existing.Status == StatusConfirmed) {
		if existing.CohortID == nil || *existing.CohortID != cohort.ID {
			return nil, ErrAlreadyApplied
		}
		if existing.Status == StatusConfirmed {
			return existing, nil
		}
		if override != "" && existing.OverrideReason == "" && existing.SyncState != "retry_required" && existing.SyncState != "in_progress" {
			if err := validateCohort(cohort, true); err != nil {
				return nil, err
			}
			if err := s.repo.RecordManualOverride(ctx, existing.ID, override, confirmedBy); err != nil {
				return nil, err
			}
		}
		return s.Confirm(ctx, existing.ID, confirmedBy)
	}
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	if err := validateCohort(cohort, override != ""); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	enrollment := &Enrollment{ID: uuid.NewString(), UserSubject: in.UserSubject, UserName: in.UserName,
		UserEmail: in.UserEmail, ProgramSlug: prog.Slug, ProgramTitle: prog.Title, CohortID: &cohort.ID,
		CohortLabel: cohort.Label, Status: StatusPending, Notes: strings.TrimSpace(in.Notes),
		OverrideReason: override, SyncState: "not_started", AppliedAt: now, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.Create(ctx, enrollment); err != nil {
		return nil, err
	}
	return s.Confirm(ctx, enrollment.ID, confirmedBy)
}

func findCohort(prog *training.Program, id string) (training.Cohort, error) {
	for _, c := range prog.Cohorts {
		if c.ID == id {
			return c, nil
		}
	}
	return training.Cohort{}, ErrCohortNotFound
}

func validateCohort(c training.Cohort, override bool) error {
	now := time.Now().UTC()
	if c.Status != "scheduled" || (c.EndsAt != nil && !now.Before(*c.EndsAt)) {
		return ErrRegistrationClosed
	}
	if !override && ((c.EnrollmentOpensAt != nil && now.Before(*c.EnrollmentOpensAt)) ||
		(c.EnrollmentClosesAt != nil && !now.Before(*c.EnrollmentClosesAt))) {
		return ErrRegistrationClosed
	}
	return nil
}
