package antiskip

import (
	"context"
	"testing"
	"time"
)

type memRepo struct {
	data map[string]*WatchState
}

func (m *memRepo) key(u, t, id string) string { return u + "|" + t + "|" + id }

func (m *memRepo) Get(_ context.Context, userSubject, targetType, targetID string) (*WatchState, error) {
	if st, ok := m.data[m.key(userSubject, targetType, targetID)]; ok {
		cp := *st
		return &cp, nil
	}
	return nil, nil
}

func (m *memRepo) Upsert(_ context.Context, state *WatchState) error {
	cp := *state
	m.data[m.key(state.UserSubject, state.TargetType, state.TargetID)] = &cp
	return nil
}

func TestRecordHeartbeatAntiSkip(t *testing.T) {
	repo := &memRepo{data: map[string]*WatchState{}}
	svc := NewService(repo)
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	ctx := context.Background()

	// 1. Reject extreme speed (> 1.5x)
	st, err := svc.RecordHeartbeat(ctx, "user-1", HeartbeatInput{
		TargetType: TargetMicrolearning, TargetID: "m-1", PositionSeconds: 10, DurationSeconds: 100, PlaybackRate: 2.0,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !st.Clamped || st.MaxVerifiedSecond != 0 {
		t.Fatalf("expected >1.5x speed to be clamped at 0, got clamped=%v max=%v", st.Clamped, st.MaxVerifiedSecond)
	}

	// 2. Normal first heartbeat (10s watched)
	st, err = svc.RecordHeartbeat(ctx, "user-1", HeartbeatInput{
		TargetType: TargetMicrolearning, TargetID: "m-1", PositionSeconds: 10, DurationSeconds: 100, PlaybackRate: 1.0,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.Clamped || st.MaxVerifiedSecond != 10 {
		t.Fatalf("expected 10s verified, got clamped=%v max=%v", st.Clamped, st.MaxVerifiedSecond)
	}

	// 3. Attempt illegitimate forward jump (+80s after only 5s wall-clock elapsed) -> clamped
	now = now.Add(5 * time.Second)
	st, err = svc.RecordHeartbeat(ctx, "user-1", HeartbeatInput{
		TargetType: TargetMicrolearning, TargetID: "m-1", PositionSeconds: 95, DurationSeconds: 100, PlaybackRate: 1.0,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !st.Clamped || st.Completed || st.MaxVerifiedSecond >= 90 {
		t.Fatalf("expected forward seek to be clamped below 90s, got clamped=%v completed=%v max=%v", st.Clamped, st.Completed, st.MaxVerifiedSecond)
	}

	// 4. Legitimate full watch reaches >= 90% completion
	now = now.Add(90 * time.Second)
	st, err = svc.RecordHeartbeat(ctx, "user-1", HeartbeatInput{
		TargetType: TargetMicrolearning, TargetID: "m-1", PositionSeconds: 92, DurationSeconds: 100, PlaybackRate: 1.0,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.Clamped || !st.Completed || st.CompletedAt == nil || st.VerifiedRatio < MinCompletionRatio {
		t.Fatalf("expected completion >=90%%, got clamped=%v completed=%v ratio=%v", st.Clamped, st.Completed, st.VerifiedRatio)
	}
}
