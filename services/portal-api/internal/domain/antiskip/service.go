package antiskip

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
)

const (
	TargetMicrolearning = "microlearning"
	TargetGalleryVideo  = "gallery_video"
	MinCompletionRatio  = 0.90
	MaxPlaybackRate     = 1.5
)

var (
	ErrValidation = errors.New("media watch heartbeat input is invalid")
)

type WatchState struct {
	UserSubject       string     `json:"user_subject,omitempty"`
	TargetType        string     `json:"target_type"`
	TargetID          string     `json:"target_id"`
	MaxVerifiedSecond float64    `json:"max_verified_second"`
	DurationSeconds   float64    `json:"duration_seconds"`
	VerifiedRatio     float64    `json:"verified_ratio"`
	MinRatio          float64    `json:"min_ratio"`
	Completed         bool       `json:"completed"`
	Clamped           bool       `json:"clamped,omitempty"`
	Message           string     `json:"message,omitempty"`
	LastHeartbeatAt   time.Time  `json:"last_heartbeat_at"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
}

type HeartbeatInput struct {
	TargetType      string  `json:"target_type"`
	TargetID        string  `json:"target_id"`
	PositionSeconds float64 `json:"position_seconds"`
	DurationSeconds float64 `json:"duration_seconds"`
	PlaybackRate    float64 `json:"playback_rate"`
}

type Repository interface {
	Get(ctx context.Context, userSubject, targetType, targetID string) (*WatchState, error)
	Upsert(ctx context.Context, state *WatchState) error
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func validTarget(targetType, targetID string) bool {
	if targetType != TargetMicrolearning && targetType != TargetGalleryVideo {
		return false
	}
	targetID = strings.TrimSpace(targetID)
	return len(targetID) >= 1 && len(targetID) <= 120
}

func (s *Service) GetState(ctx context.Context, userSubject, targetType, targetID string) (*WatchState, error) {
	if strings.TrimSpace(userSubject) == "" || !validTarget(targetType, targetID) {
		return nil, ErrValidation
	}
	st, err := s.repo.Get(ctx, userSubject, targetType, targetID)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return &WatchState{
			TargetType: targetType,
			TargetID:   targetID,
			MinRatio:   MinCompletionRatio,
		}, nil
	}
	st.MinRatio = MinCompletionRatio
	st.Completed = st.CompletedAt != nil || st.VerifiedRatio >= MinCompletionRatio
	return st, nil
}

// RecordHeartbeat enforces monotonic anti-skip watch-time verification server-side.
func (s *Service) RecordHeartbeat(ctx context.Context, userSubject string, in HeartbeatInput) (*WatchState, error) {
	in.TargetType = strings.TrimSpace(in.TargetType)
	in.TargetID = strings.TrimSpace(in.TargetID)
	if strings.TrimSpace(userSubject) == "" || !validTarget(in.TargetType, in.TargetID) {
		return nil, ErrValidation
	}
	if math.IsNaN(in.PositionSeconds) || math.IsInf(in.PositionSeconds, 0) || in.PositionSeconds < 0 {
		return nil, ErrValidation
	}
	if math.IsNaN(in.DurationSeconds) || math.IsInf(in.DurationSeconds, 0) || in.DurationSeconds <= 0 || in.DurationSeconds > 86400 {
		return nil, ErrValidation
	}
	rate := in.PlaybackRate
	if rate <= 0 {
		rate = 1.0
	}
	if rate > MaxPlaybackRate {
		// Reject/clamp extreme speed-hacking (> 1.5x)
		existing, err := s.GetState(ctx, userSubject, in.TargetType, in.TargetID)
		if err != nil {
			return nil, err
		}
		existing.Clamped = true
		existing.Message = "Kecepatan pemutaran maksimal 1,5x untuk verifikasi anti-skip."
		return existing, nil
	}

	now := s.now()
	prev, err := s.repo.Get(ctx, userSubject, in.TargetType, in.TargetID)
	if err != nil {
		return nil, err
	}
	maxVerified := 0.0
	var lastAt time.Time
	var completedAt *time.Time
	if prev != nil {
		maxVerified = prev.MaxVerifiedSecond
		lastAt = prev.LastHeartbeatAt
		completedAt = prev.CompletedAt
	}

	// Calculate maximum legitimate forward progress since last server heartbeat
	allowedAdvance := 15.0 // initial startup window
	if !lastAt.IsZero() {
		elapsed := now.Sub(lastAt).Seconds()
		if elapsed < 0 {
			elapsed = 0
		}
		allowedAdvance = math.Max(elapsed*MaxPlaybackRate+5.0, 12.0)
	}

	pos := math.Min(in.PositionSeconds, in.DurationSeconds)
	clamped := false
	msg := ""
	if pos > maxVerified+allowedAdvance {
		clamped = true
		msg = "Loncat maju (skip) dinonaktifkan — lanjutkan menonton dari posisi terverifikasi."
	} else if pos > maxVerified {
		maxVerified = pos
	}

	ratio := math.Min(maxVerified/in.DurationSeconds, 1.0)
	ratio = math.Round(ratio*1000) / 1000
	if ratio >= MinCompletionRatio && completedAt == nil {
		t := now
		completedAt = &t
	}

	next := &WatchState{
		UserSubject:       userSubject,
		TargetType:        in.TargetType,
		TargetID:          in.TargetID,
		MaxVerifiedSecond: math.Round(maxVerified*10) / 10,
		DurationSeconds:   math.Round(in.DurationSeconds*10) / 10,
		VerifiedRatio:     ratio,
		MinRatio:          MinCompletionRatio,
		Completed:         completedAt != nil,
		Clamped:           clamped,
		Message:           msg,
		LastHeartbeatAt:   now,
		CompletedAt:       completedAt,
	}
	if err := s.repo.Upsert(ctx, next); err != nil {
		return nil, err
	}
	return next, nil
}
