package notification

import (
	"context"
	domain "teman-belajar-api/internal/domain/notification"
	"testing"
	"time"
)

type activityStub struct {
	subject  string
	reviewer bool
	calls    int
}

func (s *activityStub) PendingActivity(_ context.Context, subject string, reviewer bool, _ time.Time, limit int) ([]domain.Delivery, error) {
	s.subject = subject
	s.reviewer = reviewer
	s.calls++
	event := validDelivery()
	event.EventID = "account-activity-test"
	event.EventType = domain.EventContentWorkflow
	event.DeepLink = "/dashboard/content-change-requests?request_id=11111111-1111-4111-8111-111111111111"
	return []domain.Delivery{event}, nil
}
func TestActivityProjectionScopesRecipientsAndReusesDelivery(t *testing.T) {
	repo := newRepositoryStub()
	source := &activityStub{}
	projector := NewActivityProjector(source, NewService(repo, nil, 90))
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if err := projector.Sync(ctx, subjectA, domain.AudienceAdmin, true); err != nil {
			t.Fatal(err)
		}
	}
	if source.subject != subjectA || !source.reviewer || len(repo.deliveries) != 1 {
		t.Fatal("recipient authority or idempotence lost")
	}
	if err := projector.Sync(ctx, subjectA, domain.AudiencePortal, false); err != nil || source.calls != 2 {
		t.Fatal("admin events projected to portal")
	}
	if err := projector.Sync(ctx, subjectB, domain.AudienceAdmin, false); err != nil || source.reviewer || len(repo.deliveries) != 2 {
		t.Fatal("subject isolation lost")
	}
	repo.preferences[domain.EventContentWorkflow] = false
	if err := projector.Sync(ctx, "33333333-3333-4333-8333-333333333333", domain.AudienceAdmin, false); err != nil || len(repo.deliveries) != 2 {
		t.Fatal("preferences bypassed")
	}
}
