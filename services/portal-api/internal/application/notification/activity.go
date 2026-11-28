package notification

import (
	"context"
	"time"

	domain "teman-belajar-api/internal/domain/notification"
)

// ActivitySource exposes durable account events, never identity or raw audit metadata.
type ActivitySource interface {
	PendingActivity(context.Context, string, bool, time.Time, int) ([]domain.Delivery, error)
}

type ActivityProjector struct {
	source  ActivitySource
	service *Service
}

func NewActivityProjector(source ActivitySource, service *Service) *ActivityProjector {
	return &ActivityProjector{source: source, service: service}
}

// Sync recovers missed events on inbox reads. The source remains authoritative;
// canonical delivery enforces preferences, retention and idempotence.
func (p *ActivityProjector) Sync(ctx context.Context, subject string, audience domain.Audience, reviewer bool) error {
	if !validSubject(subject) {
		return domain.ErrInvalidInput
	}
	if audience != domain.AudienceAdmin {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	events, err := p.source.PendingActivity(ctx, subject, reviewer, p.service.now().UTC().AddDate(0, 0, -p.service.retentionDays), 100)
	if err != nil {
		return err
	}
	for _, event := range events {
		event.UserSubject = subject
		event.Audience = audience
		event.Source = "account.activity"
		event.SchemaVersion = domain.EventSchemaVersion
		if _, err = p.service.Deliver(ctx, event); err != nil {
			return err
		}
	}
	return nil
}
