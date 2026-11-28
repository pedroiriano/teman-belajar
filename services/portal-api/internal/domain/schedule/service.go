package schedule

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"teman-belajar-api/internal/domain/activitytime"
	"time"

	"github.com/google/uuid"

	"teman-belajar-api/internal/domain/audit"
	"teman-belajar-api/internal/domain/notification"
)

var (
	ErrInvalidInput = errors.New("invalid schedule input")
	ErrForbidden    = errors.New("publication permission denied")
	ErrNotFound     = errors.New("schedule not found")
)

// EntityPublisher defines the interface to publish an underlying entity when schedule triggers.
type EntityPublisher interface {
	PublishEntity(ctx context.Context, entityType string, entityID string) error
}

type PublicationValidator interface {
	ValidatePublication(context.Context, string, string) error
}

// EntityStatusUpdater defines the interface to set an underlying entity status to scheduled.
type EntityStatusUpdater interface {
	SetEntityScheduled(ctx context.Context, entityType string, entityID string) error
}

type Service struct {
	repo             Repository
	publisher        EntityPublisher
	auditRepo        audit.Repository
	notifRepo        notification.Repository
	loc              *time.Location
	authorizePublish func(context.Context, string) error
}

func NewService(repo Repository, publisher EntityPublisher) *Service {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	return &Service{
		repo:      repo,
		publisher: publisher,
		loc:       loc,
	}
}

func (s *Service) SetPublicationAuthorization(check func(context.Context, string) error) {
	s.authorizePublish = check
}

func (s *Service) SetAuditRepo(a audit.Repository) {
	s.auditRepo = a
}

func (s *Service) SetNotificationRepo(n notification.Repository) {
	s.notifRepo = n
}

// Module mapping helpers
func normalizeEntityType(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	switch lower {
	case "pelatihan", "training", "training_programs", "training-programs":
		return "training_programs"
	case "pengetahuan", "knowledge", "knowledge_articles":
		return "knowledge"
	case "berita", "news":
		return "news"
	case "pengumuman", "announcement", "announcements":
		return "announcements"
	case "microlearning":
		return "microlearning"
	case "jalur belajar", "learning_paths", "learning-paths":
		return "learning_paths"
	case "faq", "faqs":
		return "faqs"
	case "webinar", "webinars":
		return "webinars"
	default:
		return lower
	}
}

func entityTypeToModuleLabel(entityType string) string {
	switch entityType {
	case "training_programs":
		return "Pelatihan"
	case "knowledge":
		return "Pengetahuan"
	case "news":
		return "Berita"
	case "announcements":
		return "Pengumuman"
	case "microlearning":
		return "Microlearning"
	case "learning_paths":
		return "Jalur Belajar"
	case "faqs":
		return "FAQ"
	case "webinars", "webinar":
		return "Webinar"
	default:
		return strings.Title(entityType)
	}
}

func statusToLabel(status string) string {
	switch status {
	case "scheduled":
		return "Terjadwal"
	case "published":
		return "Terbit"
	case "cancelled":
		return "Dibatalkan"
	case "failed":
		return "Gagal"
	default:
		return status
	}
}

func (s *Service) List(ctx context.Context, month string, moduleFilter string) (*ListResult, error) {
	if month != "" {
		if _, err := time.Parse("2006-01", month); err != nil {
			return nil, fmt.Errorf("%w: invalid month", ErrInvalidInput)
		}
	}
	entityFilter := ""
	if moduleFilter != "" && moduleFilter != "all" {
		entityFilter = normalizeEntityType(moduleFilter)
	}

	events, err := s.repo.List(ctx, month, entityFilter)
	if err != nil {
		return nil, fmt.Errorf("list schedules: %w", err)
	}

	// Slot conflict tracking
	slotMap := make(map[string][]string)
	for _, ev := range events {
		slotKey := fmt.Sprintf("%s_%s", ev.TargetDate, ev.TargetTime)
		if ev.Status == "scheduled" {
			slotMap[slotKey] = append(slotMap[slotKey], ev.ID)
		}
	}

	conflictCount := 0
	enriched := make([]ScheduleEvent, len(events))
	for i, ev := range events {
		slotKey := fmt.Sprintf("%s_%s", ev.TargetDate, ev.TargetTime)
		slotIDs := slotMap[slotKey]
		hasConflict := ev.Status == "scheduled" && len(slotIDs) > 1

		if hasConflict {
			conflictCount++
			details := fmt.Sprintf("Konflik jadwal: slot %s pukul %s WIB digunakan lebih dari satu publikasi.", ev.TargetDate, ev.TargetTime)
			ev.ConflictDetails = &details
		}

		ev.HasConflict = hasConflict
		ev.Module = entityTypeToModuleLabel(ev.EntityType)
		ev.StatusLabel = statusToLabel(ev.Status)
		if strings.HasPrefix(ev.EntityID, "auto-") {
			ev.StatusLabel = "Agenda internal"
		}
		if strings.HasPrefix(ev.ID, "cohort-") || strings.HasPrefix(ev.ID, "webinar-") {
			ev.StatusLabel = activitytime.Label(activitytime.State(ev.Status, &ev.PublishAt, ev.EndsAt, time.Now()))
			if ev.Status == "cancelled" {
				ev.StatusLabel = "Kegiatan dibatalkan"
			}
		}
		enriched[i] = ev
	}

	return &ListResult{
		Events:        enriched,
		ConflictCount: conflictCount,
	}, nil
}

func (s *Service) Create(ctx context.Context, input CreateScheduleInput) (*ScheduleEvent, error) {
	title := strings.TrimSpace(input.Title)
	if len(title) < 3 {
		return nil, fmt.Errorf("%w: title must be at least 3 characters", ErrInvalidInput)
	}
	if input.TargetDate == "" {
		return nil, fmt.Errorf("%w: target_date is required", ErrInvalidInput)
	}
	if input.TargetTime == "" {
		return nil, fmt.Errorf("%w: target_time is required", ErrInvalidInput)
	}

	entityType := normalizeEntityType(input.EntityType)
	if entityType == "" {
		entityType = normalizeEntityType(input.Module)
	}
	if entityType == "" {
		entityType = "knowledge"
	}

	if s.authorizePublish != nil {
		if err := s.authorizePublish(ctx, entityType); err != nil {
			return nil, err
		}
	}
	entityID := strings.TrimSpace(input.EntityID)
	if entityID == "" {
		entityID = fmt.Sprintf("auto-%d", time.Now().UnixNano())
	}

	if !strings.HasPrefix(entityID, "auto-") {
		if validator, ok := s.publisher.(PublicationValidator); ok {
			if err := validator.ValidatePublication(ctx, entityType, entityID); err != nil {
				return nil, err
			}
		}
	}

	// Parse date and time in WIB
	dateTimeStr := fmt.Sprintf("%s %s:00", input.TargetDate, input.TargetTime)
	publishAt, err := time.ParseInLocation("2006-01-02 15:04:05", dateTimeStr, s.loc)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid target date/time format: %v", ErrInvalidInput, err)
	}

	owner := strings.TrimSpace(input.Owner)
	if owner == "" {
		owner = "Administrator"
	}

	event := ScheduleEvent{
		EntityType:        entityType,
		EntityID:          entityID,
		Title:             title,
		TargetDate:        input.TargetDate,
		TargetTime:        input.TargetTime,
		PublishAt:         publishAt,
		Status:            "scheduled",
		Owner:             owner,
		CohortLabel:       input.CohortLabel,
		ParticipantsCount: input.ParticipantsCount,
		Description:       input.Description,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	created, err := s.repo.Create(ctx, event)
	if err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}

	created.Module = entityTypeToModuleLabel(created.EntityType)
	created.StatusLabel = statusToLabel(created.Status)
	if strings.HasPrefix(created.EntityID, "auto-") {
		created.StatusLabel = "Agenda internal"
	}
	return created, nil
}

type ExecutionLocker interface {
	WithExecutionLock(context.Context, string, func() error) error
}

func (s *Service) withLock(ctx context.Context, id string, run func() error) error {
	if locker, ok := s.repo.(ExecutionLocker); ok {
		return locker.WithExecutionLock(ctx, id, run)
	}
	return run()
}
func (s *Service) Cancel(ctx context.Context, id string) error {
	return s.withLock(ctx, id, func() error { return s.repo.Cancel(ctx, id) })
}

func (s *Service) ExecutePending(ctx context.Context, cutoff time.Time) (int, error) {
	pending, err := s.repo.GetPendingExecution(ctx, cutoff, 50)
	if err != nil {
		return 0, fmt.Errorf("fetch pending schedules: %w", err)
	}

	executedCount := 0
	for _, pendingItem := range pending {
		err := s.withLock(ctx, pendingItem.ID, func() error {
			current, err := s.repo.GetByID(ctx, pendingItem.ID)
			if err != nil {
				return err
			}
			if current == nil || current.Status != "scheduled" {
				return nil
			}
			item := *current
			var pubErr error
			if !strings.HasPrefix(item.EntityID, "auto-") {
				if s.publisher == nil {
					pubErr = fmt.Errorf("publication adapter unavailable")
				} else {
					pubErr = s.publisher.PublishEntity(ctx, item.EntityType, item.EntityID)
				}
			}

			meta := map[string]string{
				"schedule_id": item.ID,
				"title":       item.Title,
				"entity_type": item.EntityType,
				"entity_id":   item.EntityID,
			}

			if pubErr != nil {
				_ = s.repo.MarkFailed(ctx, item.ID, pubErr.Error())
				s.recordAudit(ctx, "schedule.auto_publish_failed", item.EntityType, item.EntityID, "failure", meta)
				s.recordNotification(ctx, "Gagal Publikasi Otomatis: "+item.Title, fmt.Sprintf("Gagal mempublikasikan otomatis konten %s (%s): %v", item.Title, item.EntityType, pubErr), scheduleDeepLink(item))
			} else {
				if err := s.repo.MarkExecuted(ctx, item.ID, time.Now()); err != nil {
					return fmt.Errorf("mark publication executed: %w", err)
				} else {
					executedCount++
					if strings.HasPrefix(item.EntityID, "auto-") {
						return nil
					}
					s.recordAudit(ctx, "schedule.auto_publish", item.EntityType, item.EntityID, "success", meta)
					s.recordNotification(ctx, "Publikasi Otomatis Berhasil: "+item.Title, fmt.Sprintf("Konten %s (%s) telah berhasil dipublikasikan secara otomatis.", item.Title, item.EntityType), scheduleDeepLink(item))
				}
			}
			return nil
		})
		if err != nil {
			return executedCount, err
		}
	}

	return executedCount, nil
}

func (s *Service) PublishNow(ctx context.Context, id string) (*ScheduleEvent, error) {
	var result *ScheduleEvent
	err := s.withLock(ctx, id, func() error { var err error; result, err = s.publishNow(ctx, id); return err })
	return result, err
}
func (s *Service) publishNow(ctx context.Context, id string) (*ScheduleEvent, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	if s.authorizePublish != nil {
		if err := s.authorizePublish(ctx, item.EntityType); err != nil {
			return nil, err
		}
	}
	if item.Status != "scheduled" && item.Status != "failed" {
		return nil, fmt.Errorf("%w: schedule is not pending", ErrInvalidInput)
	}

	var pubErr error
	if strings.HasPrefix(item.EntityID, "auto-") {
		return nil, fmt.Errorf("%w: internal agenda cannot publish content", ErrInvalidInput)
	}
	if s.publisher == nil {
		pubErr = fmt.Errorf("publication adapter unavailable")
	} else {
		pubErr = s.publisher.PublishEntity(ctx, item.EntityType, item.EntityID)
	}

	meta := map[string]string{
		"schedule_id": item.ID,
		"title":       item.Title,
		"entity_type": item.EntityType,
		"entity_id":   item.EntityID,
		"mode":        "manual_publish_now",
	}

	if pubErr != nil {
		_ = s.repo.MarkFailed(ctx, item.ID, pubErr.Error())
		s.recordAudit(ctx, "schedule.publish_now_failed", item.EntityType, item.EntityID, "failure", meta)
		s.recordNotification(ctx, "Gagal Publikasi: "+item.Title, fmt.Sprintf("Gagal mempublikasikan langsung konten %s (%s): %v", item.Title, item.EntityType, pubErr), scheduleDeepLink(*item))
		return nil, pubErr
	}

	now := time.Now()
	if err := s.repo.MarkExecuted(ctx, item.ID, now); err != nil {
		return nil, fmt.Errorf("mark executed: %w", err)
	}

	s.recordAudit(ctx, "schedule.publish_now", item.EntityType, item.EntityID, "success", meta)
	s.recordNotification(ctx, "Publikasi Berhasil: "+item.Title, fmt.Sprintf("Konten %s (%s) telah berhasil dipublikasikan.", item.Title, item.EntityType), scheduleDeepLink(*item))

	item.Status = "published"
	item.FailureReason = nil
	item.ExecutedAt = &now
	item.Module = entityTypeToModuleLabel(item.EntityType)
	item.StatusLabel = statusToLabel(item.Status)
	return item, nil
}

func (s *Service) GetCandidates(ctx context.Context, moduleFilter string) ([]ScheduleCandidate, error) {
	entityFilter := ""
	if moduleFilter != "" && moduleFilter != "all" {
		entityFilter = normalizeEntityType(moduleFilter)
	}

	candidates, err := s.repo.GetCandidates(ctx, entityFilter)
	if err != nil {
		return nil, fmt.Errorf("get schedule candidates: %w", err)
	}

	for i := range candidates {
		candidates[i].Module = entityTypeToModuleLabel(candidates[i].EntityType)
	}

	return candidates, nil
}

func (s *Service) recordAudit(ctx context.Context, action string, targetType string, targetID string, result string, metadata map[string]string) {
	if s.auditRepo == nil {
		return
	}
	metadata["system_actor"] = "scheduler"
	event := audit.AuditEvent{
		ID:         uuid.NewString(),
		Action:     action,
		Module:     "schedule",
		TargetType: targetType,
		TargetID:   targetID,
		Result:     result,
		Metadata:   metadata,
		OccurredAt: time.Now(),
	}
	_ = s.auditRepo.CreateEvent(ctx, &event)
}

func (s *Service) recordNotification(ctx context.Context, title string, body string, deepLink string) {
	if s.notifRepo == nil {
		return
	}
	notif := notification.Notification{
		ID:          uuid.NewString(),
		Audience:    notification.AudienceAdmin,
		EventType:   notification.EventContentWorkflow,
		Title:       title,
		Body:        body,
		DeepLink:    deepLink,
		Priority:    notification.PriorityNormal,
		AvailableAt: time.Now(),
		ExpiresAt:   time.Now().Add(30 * 24 * time.Hour),
		CreatedAt:   time.Now(),
	}
	delivery := notification.Delivery{
		EventID:       uuid.NewString(),
		SchemaVersion: notification.EventSchemaVersion,
		Source:        "scheduler",
		UserSubject:   "admin",
		Audience:      notification.AudienceAdmin,
		EventType:     notification.EventContentWorkflow,
		Title:         title,
		Body:          body,
		DeepLink:      deepLink,
		Priority:      notification.PriorityNormal,
		AvailableAt:   time.Now(),
	}
	_, _ = s.notifRepo.Deliver(ctx, delivery, notif)
}

func scheduleDeepLink(item ScheduleEvent) string {
	month := ""
	if len(item.TargetDate) >= 7 {
		month = item.TargetDate[:7]
	}
	q := url.Values{"month": {month}, "date": {item.TargetDate}, "schedule_id": {item.ID}}
	return "/admin/schedules?" + q.Encode()
}
