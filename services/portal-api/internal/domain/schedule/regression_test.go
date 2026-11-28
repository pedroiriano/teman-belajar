package schedule

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"
)

func TestScheduleCancelledAndPublishedAreNotConflicts(t *testing.T) {
	r := &mockRepo{events: []ScheduleEvent{{ID: "one", TargetDate: "2030-01-01", TargetTime: "09:00", Status: "scheduled"}, {ID: "two", TargetDate: "2030-01-01", TargetTime: "09:00", Status: "cancelled"}, {ID: "three", TargetDate: "2030-01-01", TargetTime: "09:00", Status: "published"}}}
	result, err := NewService(r, nil).List(context.Background(), "2030-01", "all")
	if err != nil || result.ConflictCount != 0 {
		t.Fatalf("historical entries must not conflict: %v %v", result, err)
	}
	if _, err = NewService(r, nil).List(context.Background(), "bad-month", "all"); !errors.Is(err, ErrInvalidInput) {
		t.Fatal("invalid month accepted")
	}
}
func TestScheduleCancelledCannotPublish(t *testing.T) {
	r := &mockRepo{events: []ScheduleEvent{{ID: "cancelled", EntityID: "real", EntityType: "news", Status: "cancelled"}}}
	p := &mockPublisher{}
	_, err := NewService(r, p).PublishNow(context.Background(), "cancelled")
	if !errors.Is(err, ErrInvalidInput) || len(p.published) != 0 {
		t.Fatalf("cancelled schedule published: %v %v", err, p.published)
	}
}

type lockRepo struct {
	*mockRepo
	locks int
}

func (r *lockRepo) WithExecutionLock(_ context.Context, _ string, run func() error) error {
	r.locks++
	return run()
}
func TestScheduleMutationsUseExecutionLock(t *testing.T) {
	r := &lockRepo{mockRepo: &mockRepo{events: []ScheduleEvent{{ID: "one", EntityID: "real", EntityType: "news", Status: "scheduled", PublishAt: time.Now().Add(-time.Hour)}}}}
	p := &mockPublisher{}
	s := NewService(r, p)
	if _, err := s.PublishNow(context.Background(), "one"); err != nil {
		t.Fatal(err)
	}
	if r.locks != 1 {
		t.Fatal("manual publication not serialized")
	}
	if err := s.Cancel(context.Background(), "one"); err != nil {
		t.Fatal(err)
	}
	if r.locks != 2 {
		t.Fatal("cancellation not serialized")
	}
}

func TestScheduleNotificationTargetsExactRecord(t *testing.T) {
	item := ScheduleEvent{ID: "12345678-1234-4234-8234-123456789abc", TargetDate: "2026-09-20"}
	link := scheduleDeepLink(item)
	u, err := url.Parse(link)
	if err != nil || u.Fragment != "" || u.Query().Get("month") != "2026-09" || u.Query().Get("date") != item.TargetDate || u.Query().Get("schedule_id") != item.ID {
		t.Fatalf("bad notification route: %s", link)
	}
}
