package learningjourney

import (
	"context"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"teman-belajar-api/internal/domain/audit"
	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/learningpath"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type PathProgressProvider interface {
	Progress(ctx context.Context, slug, subject string, learner ...learningpath.LearnerIdentity) (*learningpath.Progress, error)
}

type Service struct {
	repo         Repository
	pathProgress PathProgressProvider
	auditRepo    audit.Repository
	now          func() time.Time
}

func NewService(repo Repository, pathProgress PathProgressProvider, auditRepo audit.Repository) *Service {
	return &Service{
		repo:         repo,
		pathProgress: pathProgress,
		auditRepo:    auditRepo,
		now:          func() time.Time { return time.Now().UTC() },
	}
}

func cleanSingleLine(v string) string { return strings.Join(strings.Fields(v), " ") }

func validText(value string, min, max int, singleLine bool) bool {
	value = strings.TrimSpace(value)
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) < min || utf8.RuneCountInString(value) > max {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) && (singleLine || (r != '\n' && r != '\r' && r != '\t')) {
			return false
		}
	}
	return !singleLine || !strings.ContainsAny(value, "\r\n")
}

func hasRole(roles []string, role string) bool {
	for _, r := range roles {
		if r == role || r == "Portal Administrator" || r == "Super Administrator" {
			return true
		}
	}
	return false
}

func canWrite(roles []string) bool { return hasRole(roles, "Content Editor") }

func canTransition(current, next Status, roles []string) bool {
	editor, reviewer := canWrite(roles), hasRole(roles, "Reviewer")
	switch current {
	case StatusDraft:
		return (next == StatusInReview && editor) || (next == StatusPublished && reviewer) || (next == StatusArchived && editor)
	case StatusInReview:
		return reviewer && (next == StatusApproved || next == StatusPublished || next == StatusDraft)
	case StatusApproved:
		return reviewer && (next == StatusPublished || next == StatusDraft)
	case StatusPublished:
		return next == StatusArchived && (editor || reviewer)
	case StatusArchived:
		return next == StatusDraft && editor
	}
	return false
}

func normalizeInput(in *Input) error {
	in.Slug = strings.TrimSpace(strings.ToLower(in.Slug))
	in.Title = cleanSingleLine(in.Title)
	in.Summary = strings.TrimSpace(in.Summary)
	in.Description = strings.TrimSpace(in.Description)
	in.AcademyName = cleanSingleLine(in.AcademyName)
	if !slugPattern.MatchString(in.Slug) || !validText(in.Slug, 2, 160, true) ||
		!validText(in.Title, 3, 200, true) || !validText(in.Summary, 10, 500, false) ||
		!validText(in.Description, 10, 20000, false) || !validText(in.AcademyName, 0, 160, true) {
		return ErrValidation
	}
	if len(in.Paths) < 1 || len(in.Paths) > 30 {
		return ErrValidation
	}
	seen := make(map[string]int, len(in.Paths))
	for i := range in.Paths {
		pid := strings.TrimSpace(in.Paths[i].LearningPathID)
		parsed, err := uuid.Parse(pid)
		if err != nil {
			return ErrValidation
		}
		pid = parsed.String()
		if _, dup := seen[pid]; dup {
			return ErrValidation
		}
		seen[pid] = i
		in.Paths[i].LearningPathID = pid
	}
	// Ensure prerequisites refer strictly to earlier stages (acyclic DAG)
	for i := range in.Paths {
		cleanedPrereqs := make([]string, 0, len(in.Paths[i].PrerequisitePathIDs))
		seenPre := make(map[string]struct{})
		for _, pre := range in.Paths[i].PrerequisitePathIDs {
			parsed, err := uuid.Parse(strings.TrimSpace(pre))
			if err != nil {
				return ErrValidation
			}
			preID := parsed.String()
			idx, exists := seen[preID]
			if !exists || idx >= i {
				return ErrValidation
			}
			if _, dup := seenPre[preID]; !dup {
				seenPre[preID] = struct{}{}
				cleanedPrereqs = append(cleanedPrereqs, preID)
			}
		}
		in.Paths[i].PrerequisitePathIDs = cleanedPrereqs
	}
	return nil
}

func normalizeFilter(f Filter, admin bool) (Filter, error) {
	f.Query = strings.TrimSpace(f.Query)
	f.Status = strings.TrimSpace(f.Status)
	f.Academy = cleanSingleLine(f.Academy)
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 12
	}
	if f.PageSize > 100 || !validText(f.Query, 0, 100, true) || !validText(f.Academy, 0, 160, true) {
		return f, ErrValidation
	}
	if !admin && f.Status != "" {
		return f, ErrValidation
	}
	if admin && f.Status != "" && f.Status != "all" && f.Status != string(StatusDraft) && f.Status != string(StatusInReview) && f.Status != string(StatusApproved) && f.Status != string(StatusPublished) && f.Status != string(StatusArchived) {
		return f, ErrValidation
	}
	return f, nil
}

func (s *Service) ListPublic(ctx context.Context, filter Filter) (*List, error) {
	f, err := normalizeFilter(filter, false)
	if err != nil {
		return nil, err
	}
	items, total, err := s.repo.ListPublic(ctx, f)
	if err != nil {
		return nil, err
	}
	totalPages := 1
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(f.PageSize)))
	}
	return &List{
		Data:       items,
		Pagination: Pagination{Page: f.Page, PageSize: f.PageSize, Total: total, TotalPages: totalPages},
	}, nil
}

func (s *Service) GetPublic(ctx context.Context, slug string) (*Journey, error) {
	slug = strings.TrimSpace(slug)
	if !slugPattern.MatchString(slug) || len(slug) > 160 {
		return nil, ErrValidation
	}
	return s.repo.GetPublishedBySlug(ctx, slug)
}

func (s *Service) GetProgress(ctx context.Context, slug string, identity learning.FederatedIdentity) (*Progress, error) {
	journey, err := s.GetPublic(ctx, slug)
	if err != nil {
		return nil, err
	}
	titleByID := make(map[string]string, len(journey.Paths))
	for _, jp := range journey.Paths {
		titleByID[jp.LearningPathID] = jp.Title
	}
	completedByID := make(map[string]bool, len(journey.Paths))
	progressByID := make(map[string]float64, len(journey.Paths))

	for _, jp := range journey.Paths {
		if s.pathProgress != nil && jp.Slug != "" {
			if lpProg, err := s.pathProgress.Progress(ctx, jp.Slug, identity.Subject, learningpath.LearnerIdentity{Subject: identity.Subject, Email: identity.Email}); err == nil && lpProg != nil {
				progressByID[jp.LearningPathID] = lpProg.ProgressPercent
				if lpProg.TotalItems > 0 && (lpProg.CompletedItems >= lpProg.TotalItems || lpProg.ProgressPercent >= 100) {
					completedByID[jp.LearningPathID] = true
				}
			}
		}
	}

	stages := make([]StageProgress, 0, len(journey.Paths))
	var completedCount, totalRequired int
	var sumPct float64
	var nextStage *StageProgress

	for _, jp := range journey.Paths {
		var unmet []string
		for _, preID := range jp.PrerequisitePathIDs {
			if !completedByID[preID] {
				name := titleByID[preID]
				if name == "" {
					name = "Tahap prasyarat"
				}
				unmet = append(unmet, name)
			}
		}
		locked := len(unmet) > 0
		pct := progressByID[jp.LearningPathID]
		state := "available"
		warningLabel := ""
		if locked {
			state = "locked"
			warningLabel = "Belum Memenuhi Syarat"
		} else if completedByID[jp.LearningPathID] {
			state = "completed"
			pct = 100
		} else if pct > 0 {
			state = "in_progress"
		}
		stage := StageProgress{
			LearningPathID:     jp.LearningPathID,
			Slug:               jp.Slug,
			Title:              jp.Title,
			Summary:            jp.Summary,
			JPCredits:          jp.JPCredits,
			Required:           jp.Required,
			ProgressPercent:    pct,
			State:              state,
			Locked:             locked,
			WarningLabel:       warningLabel,
			UnmetPrerequisites: unmet,
		}
		stages = append(stages, stage)
		if jp.Required {
			totalRequired++
			sumPct += pct
			if state == "completed" {
				completedCount++
			}
		}
		if nextStage == nil && !locked && state != "completed" {
			copied := stage
			nextStage = &copied
		}
	}
	overallPct := 0.0
	if totalRequired > 0 {
		overallPct = math.Round((sumPct/float64(totalRequired))*10) / 10
	} else if len(stages) > 0 {
		var allSum float64
		for _, st := range stages {
			allSum += st.ProgressPercent
		}
		overallPct = math.Round((allSum/float64(len(stages)))*10) / 10
	}
	return &Progress{
		Journey:         *journey,
		ProgressPercent: overallPct,
		CompletedPaths:  completedCount,
		TotalPaths:      len(journey.Paths),
		Stages:          stages,
		NextStage:       nextStage,
	}, nil
}

func (s *Service) ListAdmin(ctx context.Context, filter Filter) (*List, error) {
	f, err := normalizeFilter(filter, true)
	if err != nil {
		return nil, err
	}
	items, total, err := s.repo.ListAdmin(ctx, f)
	if err != nil {
		return nil, err
	}
	totalPages := 1
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(f.PageSize)))
	}
	return &List{
		Data:       items,
		Pagination: Pagination{Page: f.Page, PageSize: f.PageSize, Total: total, TotalPages: totalPages},
	}, nil
}

func (s *Service) GetAdmin(ctx context.Context, id string) (*Journey, error) {
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return nil, ErrValidation
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, in Input, roles []string, actor string) (*Journey, error) {
	if !canWrite(roles) {
		return nil, ErrForbidden
	}
	if err := normalizeInput(&in); err != nil {
		return nil, err
	}
	now := s.now()
	j := &Journey{
		ID:          uuid.NewString(),
		Slug:        in.Slug,
		Title:       in.Title,
		Summary:     in.Summary,
		Description: in.Description,
		AcademyName: in.AcademyName,
		Status:      StatusDraft,
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
		Paths:       make([]JourneyPath, len(in.Paths)),
	}
	for i, p := range in.Paths {
		j.Paths[i] = JourneyPath{
			LearningPathID:      p.LearningPathID,
			SortOrder:           (i + 1) * 10,
			Required:            p.Required,
			PrerequisitePathIDs: p.PrerequisitePathIDs,
		}
	}
	if err := s.repo.Create(ctx, j, actor); err != nil {
		return nil, err
	}
	s.recordAudit(ctx, actor, "LEARNING_JOURNEY_CREATED", j.ID)
	return s.repo.GetByID(ctx, j.ID)
}

func (s *Service) Update(ctx context.Context, id string, in Input, roles []string, actor string) (*Journey, error) {
	if !canWrite(roles) {
		return nil, ErrForbidden
	}
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return nil, ErrValidation
	}
	if err := normalizeInput(&in); err != nil {
		return nil, err
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	expected := in.ExpectedVersion
	if expected <= 0 {
		expected = existing.Version
	}
	if existing.Version != expected {
		return nil, ErrConflict
	}
	now := s.now()
	existing.Slug = in.Slug
	existing.Title = in.Title
	existing.Summary = in.Summary
	existing.Description = in.Description
	existing.AcademyName = in.AcademyName
	existing.Version = expected + 1
	existing.UpdatedAt = now
	existing.Paths = make([]JourneyPath, len(in.Paths))
	for i, p := range in.Paths {
		existing.Paths[i] = JourneyPath{
			LearningPathID:      p.LearningPathID,
			SortOrder:           (i + 1) * 10,
			Required:            p.Required,
			PrerequisitePathIDs: p.PrerequisitePathIDs,
		}
	}
	if err := s.repo.Update(ctx, existing, expected, actor); err != nil {
		return nil, err
	}
	s.recordAudit(ctx, actor, "LEARNING_JOURNEY_UPDATED", existing.ID)
	return s.repo.GetByID(ctx, existing.ID)
}

func (s *Service) Transition(ctx context.Context, id string, next Status, roles []string, actor string) (*Journey, error) {
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return nil, ErrValidation
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !canTransition(existing.Status, next, roles) {
		return nil, ErrInvalidTransition
	}
	now := s.now()
	expected := existing.Version
	existing.Status = next
	existing.Version = expected + 1
	existing.UpdatedAt = now
	if next == StatusPublished && existing.PublishedAt == nil {
		existing.PublishedAt = &now
	}
	if err := s.repo.Update(ctx, existing, expected, actor); err != nil {
		return nil, err
	}
	s.recordAudit(ctx, actor, "LEARNING_JOURNEY_TRANSITION_"+strings.ToUpper(string(next)), existing.ID)
	return s.repo.GetByID(ctx, existing.ID)
}

func (s *Service) recordAudit(ctx context.Context, actor, action, targetID string) {
	if s.auditRepo == nil {
		return
	}
	_ = s.auditRepo.CreateEvent(ctx, &audit.AuditEvent{
		ID:          uuid.NewString(),
		ActorUserID: actor,
		Action:      action,
		Module:      "learning_journey",
		TargetType:  "learning_journey",
		TargetID:    targetID,
		Result:      "SUCCESS",
		OccurredAt:  s.now(),
	})
}
