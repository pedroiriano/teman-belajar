package postgres

import (
	"context"
	"database/sql"
	"errors"

	"teman-belajar-api/internal/domain/antiskip"
)

type AntiSkipRepository struct{ db *sql.DB }

func NewAntiSkipRepository(db *sql.DB) *AntiSkipRepository { return &AntiSkipRepository{db: db} }

var _ antiskip.Repository = (*AntiSkipRepository)(nil)

func (r *AntiSkipRepository) Get(ctx context.Context, userSubject, targetType, targetID string) (*antiskip.WatchState, error) {
	var st antiskip.WatchState
	var completedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT user_subject, target_type, target_id, max_verified_second, duration_seconds, verified_ratio, last_heartbeat_at, completed_at
		FROM media_watch_progress
		WHERE user_subject=$1 AND target_type=$2 AND target_id=$3
	`, userSubject, targetType, targetID).Scan(
		&st.UserSubject, &st.TargetType, &st.TargetID, &st.MaxVerifiedSecond, &st.DurationSeconds, &st.VerifiedRatio, &st.LastHeartbeatAt, &completedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if completedAt.Valid {
		st.CompletedAt = &completedAt.Time
		st.Completed = true
	}
	st.MinRatio = antiskip.MinCompletionRatio
	return &st, nil
}

func (r *AntiSkipRepository) Upsert(ctx context.Context, st *antiskip.WatchState) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO media_watch_progress (user_subject, target_type, target_id, max_verified_second, duration_seconds, verified_ratio, last_heartbeat_at, completed_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		ON CONFLICT (user_subject, target_type, target_id) DO UPDATE SET
			max_verified_second = GREATEST(media_watch_progress.max_verified_second, EXCLUDED.max_verified_second),
			duration_seconds = EXCLUDED.duration_seconds,
			verified_ratio = GREATEST(media_watch_progress.verified_ratio, EXCLUDED.verified_ratio),
			last_heartbeat_at = EXCLUDED.last_heartbeat_at,
			completed_at = COALESCE(media_watch_progress.completed_at, EXCLUDED.completed_at),
			updated_at = NOW()
	`, st.UserSubject, st.TargetType, st.TargetID, st.MaxVerifiedSecond, st.DurationSeconds, st.VerifiedRatio, st.LastHeartbeatAt, st.CompletedAt)
	return err
}
