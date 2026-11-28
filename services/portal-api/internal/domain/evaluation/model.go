package evaluation

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"teman-belajar-api/internal/domain/audit"
)

var (
	ErrValidation = errors.New("evaluation input is invalid")
	ErrNotFound   = errors.New("mentor or evaluation record not found")
	ErrForbidden  = errors.New("operation forbidden")
)

type Mentor struct {
	ID            string    `json:"id"`
	FullName      string    `json:"full_name"`
	TitleRole     string    `json:"title_role"`
	Organization  string    `json:"organization"`
	Expertise     string    `json:"expertise"`
	Bio           string    `json:"bio"`
	Email         string    `json:"email,omitempty"`
	Status        string    `json:"status"`
	RoleLabel     string    `json:"role_label,omitempty"`
	FeedbackCount int       `json:"feedback_count"`
	AverageRating float64   `json:"average_rating"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type MentorInput struct {
	FullName     string `json:"full_name"`
	TitleRole    string `json:"title_role"`
	Organization string `json:"organization"`
	Expertise    string `json:"expertise"`
	Bio          string `json:"bio"`
	Email        string `json:"email"`
	Status       string `json:"status"`
}

type AssignMentorInput struct {
	ProgramSlug string `json:"program_slug"`
	RoleLabel   string `json:"role_label"`
}

type PostTrainingSurvey struct {
	ID            string    `json:"id"`
	ProgramSlug   string    `json:"program_slug"`
	ProgramTitle  string    `json:"program_title"`
	UserSubject   string    `json:"user_subject,omitempty"`
	UserName      string    `json:"user_name"`
	MaterialScore int       `json:"material_score"`
	DeliveryScore int       `json:"delivery_score"`
	FacilityScore int       `json:"facility_score"`
	ImpactScore   int       `json:"impact_score"`
	NPSScore      int       `json:"nps_score"`
	Comments      string    `json:"comments"`
	Suggestions   string    `json:"suggestions"`
	SubmittedAt   time.Time `json:"submitted_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type SurveyInput struct {
	ProgramTitle  string `json:"program_title,omitempty"`
	MaterialScore int    `json:"material_score"`
	DeliveryScore int    `json:"delivery_score"`
	FacilityScore int    `json:"facility_score"`
	ImpactScore   int    `json:"impact_score"`
	NPSScore      int    `json:"nps_score"`
	Comments      string `json:"comments"`
	Suggestions   string `json:"suggestions"`
}

type SurveySummary struct {
	TotalResponses int     `json:"total_responses"`
	AvgMaterial    float64 `json:"avg_material"`
	AvgDelivery    float64 `json:"avg_delivery"`
	AvgFacility    float64 `json:"avg_facility"`
	AvgImpact      float64 `json:"avg_impact"`
	AvgNPS         float64 `json:"avg_nps"`
}

type MentorFeedback struct {
	ID                  string    `json:"id"`
	MentorID            string    `json:"mentor_id"`
	MentorName          string    `json:"mentor_name"`
	ProgramSlug         string    `json:"program_slug"`
	ProgramTitle        string    `json:"program_title"`
	UserSubject         string    `json:"user_subject,omitempty"`
	UserName            string    `json:"user_name"`
	MasteryScore        int       `json:"mastery_score"`
	CommunicationScore  int       `json:"communication_score"`
	ResponsivenessScore int       `json:"responsiveness_score"`
	OverallRating       int       `json:"overall_rating"`
	FeedbackText        string    `json:"feedback_text"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type MentorFeedbackInput struct {
	ProgramSlug         string `json:"program_slug"`
	ProgramTitle        string `json:"program_title,omitempty"`
	MasteryScore        int    `json:"mastery_score"`
	CommunicationScore  int    `json:"communication_score"`
	ResponsivenessScore int    `json:"responsiveness_score"`
	OverallRating       int    `json:"overall_rating"`
	FeedbackText        string `json:"feedback_text"`
}

type FeedbackFilter struct {
	MentorID    string
	ProgramSlug string
	Query       string
	Limit       int
}

type Repository interface {
	ListMentors(ctx context.Context, activeOnly bool) ([]Mentor, error)
	ListProgramMentors(ctx context.Context, programSlug string) ([]Mentor, error)
	CreateMentor(ctx context.Context, m *Mentor) error
	UpdateMentor(ctx context.Context, m *Mentor) error
	AssignMentorToProgram(ctx context.Context, mentorID, programSlug, roleLabel string) error
	UpsertSurvey(ctx context.Context, s *PostTrainingSurvey) error
	GetMySurvey(ctx context.Context, userSubject, programSlug string) (*PostTrainingSurvey, error)
	ListSurveys(ctx context.Context, programSlug string, limit int) ([]PostTrainingSurvey, SurveySummary, error)
	UpsertMentorFeedback(ctx context.Context, f *MentorFeedback) error
	ListMyMentorFeedbacks(ctx context.Context, userSubject, programSlug string) ([]MentorFeedback, error)
	ListAllMentorFeedbacks(ctx context.Context, filter FeedbackFilter) ([]MentorFeedback, error)
}

type Service struct {
	repo      Repository
	auditRepo audit.Repository
	now       func() time.Time
}

func NewService(repo Repository, auditRepo audit.Repository) *Service {
	return &Service{repo: repo, auditRepo: auditRepo, now: func() time.Time { return time.Now().UTC() }}
}

func validScore(v, minV, maxV int) bool { return v >= minV && v <= maxV }

func (s *Service) ListProgramMentors(ctx context.Context, programSlug string) ([]Mentor, error) {
	return s.repo.ListProgramMentors(ctx, strings.TrimSpace(programSlug))
}

func (s *Service) ListAdminMentors(ctx context.Context) ([]Mentor, error) {
	return s.repo.ListMentors(ctx, false)
}

func (s *Service) CreateMentor(ctx context.Context, in MentorInput, actor string) (*Mentor, error) {
	name := strings.TrimSpace(in.FullName)
	if utf8.RuneCountInString(name) < 3 || utf8.RuneCountInString(name) > 160 {
		return nil, ErrValidation
	}
	status := strings.ToLower(strings.TrimSpace(in.Status))
	if status != "inactive" {
		status = "active"
	}
	now := s.now()
	m := &Mentor{
		ID:           uuid.NewString(),
		FullName:     name,
		TitleRole:    strings.TrimSpace(in.TitleRole),
		Organization: strings.TrimSpace(in.Organization),
		Expertise:    strings.TrimSpace(in.Expertise),
		Bio:          strings.TrimSpace(in.Bio),
		Email:        strings.TrimSpace(in.Email),
		Status:       status,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateMentor(ctx, m); err != nil {
		return nil, err
	}
	s.audit(ctx, actor, "MENTOR_CREATED", m.ID)
	return m, nil
}

func (s *Service) UpdateMentor(ctx context.Context, id string, in MentorInput, actor string) (*Mentor, error) {
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return nil, ErrValidation
	}
	name := strings.TrimSpace(in.FullName)
	if utf8.RuneCountInString(name) < 3 || utf8.RuneCountInString(name) > 160 {
		return nil, ErrValidation
	}
	status := strings.ToLower(strings.TrimSpace(in.Status))
	if status != "inactive" {
		status = "active"
	}
	m := &Mentor{
		ID:           id,
		FullName:     name,
		TitleRole:    strings.TrimSpace(in.TitleRole),
		Organization: strings.TrimSpace(in.Organization),
		Expertise:    strings.TrimSpace(in.Expertise),
		Bio:          strings.TrimSpace(in.Bio),
		Email:        strings.TrimSpace(in.Email),
		Status:       status,
		UpdatedAt:    s.now(),
	}
	if err := s.repo.UpdateMentor(ctx, m); err != nil {
		return nil, err
	}
	s.audit(ctx, actor, "MENTOR_UPDATED", m.ID)
	return m, nil
}

func (s *Service) AssignMentor(ctx context.Context, mentorID string, in AssignMentorInput, actor string) error {
	if _, err := uuid.Parse(strings.TrimSpace(mentorID)); err != nil {
		return ErrValidation
	}
	slug := strings.TrimSpace(in.ProgramSlug)
	if slug == "" || len(slug) > 160 {
		return ErrValidation
	}
	role := strings.TrimSpace(in.RoleLabel)
	if role == "" {
		role = "Mentor Utama"
	}
	if err := s.repo.AssignMentorToProgram(ctx, mentorID, slug, role); err != nil {
		return err
	}
	s.audit(ctx, actor, "MENTOR_ASSIGNED", mentorID)
	return nil
}

func (s *Service) SubmitSurvey(ctx context.Context, userSubject, userName, programSlug string, in SurveyInput) (*PostTrainingSurvey, error) {
	programSlug = strings.TrimSpace(programSlug)
	if strings.TrimSpace(userSubject) == "" || programSlug == "" {
		return nil, ErrValidation
	}
	if !validScore(in.MaterialScore, 1, 5) || !validScore(in.DeliveryScore, 1, 5) || !validScore(in.FacilityScore, 1, 5) || !validScore(in.ImpactScore, 1, 5) || !validScore(in.NPSScore, 0, 10) {
		return nil, ErrValidation
	}
	if utf8.RuneCountInString(in.Comments) > 2000 || utf8.RuneCountInString(in.Suggestions) > 2000 {
		return nil, ErrValidation
	}
	now := s.now()
	sv := &PostTrainingSurvey{
		ID:            uuid.NewString(),
		ProgramSlug:   programSlug,
		ProgramTitle:  strings.TrimSpace(in.ProgramTitle),
		UserSubject:   userSubject,
		UserName:      strings.TrimSpace(userName),
		MaterialScore: in.MaterialScore,
		DeliveryScore: in.DeliveryScore,
		FacilityScore: in.FacilityScore,
		ImpactScore:   in.ImpactScore,
		NPSScore:      in.NPSScore,
		Comments:      strings.TrimSpace(in.Comments),
		Suggestions:   strings.TrimSpace(in.Suggestions),
		SubmittedAt:   now,
		UpdatedAt:     now,
	}
	if err := s.repo.UpsertSurvey(ctx, sv); err != nil {
		return nil, err
	}
	return sv, nil
}

func (s *Service) GetMySurvey(ctx context.Context, userSubject, programSlug string) (*PostTrainingSurvey, error) {
	return s.repo.GetMySurvey(ctx, userSubject, strings.TrimSpace(programSlug))
}

func (s *Service) ListAdminSurveys(ctx context.Context, programSlug string, limit int) ([]PostTrainingSurvey, SurveySummary, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	return s.repo.ListSurveys(ctx, strings.TrimSpace(programSlug), limit)
}

func (s *Service) SubmitMentorFeedback(ctx context.Context, userSubject, userName, mentorID string, in MentorFeedbackInput) (*MentorFeedback, error) {
	if _, err := uuid.Parse(strings.TrimSpace(mentorID)); err != nil {
		return nil, ErrValidation
	}
	slug := strings.TrimSpace(in.ProgramSlug)
	text := strings.TrimSpace(in.FeedbackText)
	if strings.TrimSpace(userSubject) == "" || slug == "" || utf8.RuneCountInString(text) < 5 || utf8.RuneCountInString(text) > 2000 {
		return nil, ErrValidation
	}
	if !validScore(in.MasteryScore, 1, 5) || !validScore(in.CommunicationScore, 1, 5) || !validScore(in.ResponsivenessScore, 1, 5) || !validScore(in.OverallRating, 1, 5) {
		return nil, ErrValidation
	}
	now := s.now()
	fb := &MentorFeedback{
		ID:                  uuid.NewString(),
		MentorID:            mentorID,
		ProgramSlug:         slug,
		ProgramTitle:        strings.TrimSpace(in.ProgramTitle),
		UserSubject:         userSubject,
		UserName:            strings.TrimSpace(userName),
		MasteryScore:        in.MasteryScore,
		CommunicationScore:  in.CommunicationScore,
		ResponsivenessScore: in.ResponsivenessScore,
		OverallRating:       in.OverallRating,
		FeedbackText:        text,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.repo.UpsertMentorFeedback(ctx, fb); err != nil {
		return nil, err
	}
	return fb, nil
}

func (s *Service) ListMyMentorFeedbacks(ctx context.Context, userSubject, programSlug string) ([]MentorFeedback, error) {
	return s.repo.ListMyMentorFeedbacks(ctx, userSubject, strings.TrimSpace(programSlug))
}

func (s *Service) ListAllMentorFeedbacks(ctx context.Context, filter FeedbackFilter) ([]MentorFeedback, error) {
	if filter.Limit <= 0 || filter.Limit > 500 {
		filter.Limit = 200
	}
	return s.repo.ListAllMentorFeedbacks(ctx, filter)
}

func (s *Service) audit(ctx context.Context, actor, action, targetID string) {
	if s.auditRepo == nil {
		return
	}
	_ = s.auditRepo.CreateEvent(ctx, &audit.AuditEvent{
		ID:          uuid.NewString(),
		ActorUserID: actor,
		Action:      action,
		Module:      "evaluation",
		TargetType:  "mentor",
		TargetID:    targetID,
		Result:      "SUCCESS",
		OccurredAt:  s.now(),
	})
}
