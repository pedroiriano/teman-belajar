package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"teman-belajar-api/internal/domain/community"
)

type CommunityRepository struct {
	db *sql.DB
}

func NewCommunityRepository(db *sql.DB) *CommunityRepository {
	return &CommunityRepository{db: db}
}

func (r *CommunityRepository) ListTopics(ctx context.Context, f community.ListFilter) ([]community.Topic, int, error) {
	where := []string{"1=1"}
	args := []any{}
	idx := 1

	if !f.IncludeHidden {
		where = append(where, "status <> 'hidden'")
	}
	if f.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", idx))
		args = append(args, f.Status)
		idx++
	}
	if f.Category != "" {
		where = append(where, fmt.Sprintf("category = $%d", idx))
		args = append(args, f.Category)
		idx++
	}
	if f.Query != "" {
		where = append(where, fmt.Sprintf("(LOWER(title) LIKE LOWER($%d) OR LOWER(body) LIKE LOWER($%d) OR LOWER(author_name) LIKE LOWER($%d))", idx, idx, idx))
		args = append(args, "%"+f.Query+"%")
		idx++
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	// #nosec G202 -- whereSQL uses only static column clauses and $N placeholders
	countQuery := `SELECT COUNT(*) FROM community_topics WHERE ` + whereSQL
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderSQL := "CASE WHEN status = 'pinned' THEN 0 ELSE 1 END, last_activity_at DESC"
	switch f.Sort {
	case "popular":
		orderSQL = "CASE WHEN status = 'pinned' THEN 0 ELSE 1 END, helpful_count DESC, reply_count DESC, last_activity_at DESC"
	case "newest":
		orderSQL = "CASE WHEN status = 'pinned' THEN 0 ELSE 1 END, created_at DESC"
	}

	offset := (f.Page - 1) * f.PageSize
	args = append(args, f.PageSize, offset)
	// #nosec G202 -- whereSQL and orderSQL are strictly allowlisted/static clauses with $N placeholders
	listQuery := fmt.Sprintf(`
		SELECT id, slug, title, body, category, author_subject, author_name, author_opd,
		       status, reply_count, helpful_count, last_activity_at, moderated_by, moderation_note,
		       created_at, updated_at
		FROM community_topics
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereSQL, orderSQL, idx, idx+1)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]community.Topic, 0, f.PageSize)
	for rows.Next() {
		var t community.Topic
		if err := rows.Scan(
			&t.ID, &t.Slug, &t.Title, &t.Body, &t.Category, &t.AuthorSubject, &t.AuthorName, &t.AuthorOPD,
			&t.Status, &t.ReplyCount, &t.HelpfulCount, &t.LastActivityAt, &t.ModeratedBy, &t.ModerationNote,
			&t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *CommunityRepository) GetTopicBySlug(ctx context.Context, slug string, includeHidden bool) (*community.Topic, error) {
	query := `
		SELECT id, slug, title, body, category, author_subject, author_name, author_opd,
		       status, reply_count, helpful_count, last_activity_at, moderated_by, moderation_note,
		       created_at, updated_at
		FROM community_topics
		WHERE slug = $1`
	if !includeHidden {
		query += ` AND status <> 'hidden'`
	}
	var t community.Topic
	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&t.ID, &t.Slug, &t.Title, &t.Body, &t.Category, &t.AuthorSubject, &t.AuthorName, &t.AuthorOPD,
		&t.Status, &t.ReplyCount, &t.HelpfulCount, &t.LastActivityAt, &t.ModeratedBy, &t.ModerationNote,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, community.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *CommunityRepository) GetTopicByID(ctx context.Context, id string) (*community.Topic, error) {
	var t community.Topic
	err := r.db.QueryRowContext(ctx, `
		SELECT id, slug, title, body, category, author_subject, author_name, author_opd,
		       status, reply_count, helpful_count, last_activity_at, moderated_by, moderation_note,
		       created_at, updated_at
		FROM community_topics
		WHERE id = $1
	`, id).Scan(
		&t.ID, &t.Slug, &t.Title, &t.Body, &t.Category, &t.AuthorSubject, &t.AuthorName, &t.AuthorOPD,
		&t.Status, &t.ReplyCount, &t.HelpfulCount, &t.LastActivityAt, &t.ModeratedBy, &t.ModerationNote,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, community.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *CommunityRepository) ListReplies(ctx context.Context, topicID string, includeHidden bool) ([]community.Reply, error) {
	query := `
		SELECT id, topic_id, author_subject, author_name, author_opd, body, status,
		       is_verified_answer, helpful_count, moderated_by, created_at, updated_at
		FROM community_replies
		WHERE topic_id = $1`
	if !includeHidden {
		query += ` AND status = 'published'`
	}
	query += ` ORDER BY is_verified_answer DESC, created_at ASC`

	rows, err := r.db.QueryContext(ctx, query, topicID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []community.Reply{}
	for rows.Next() {
		var rep community.Reply
		if err := rows.Scan(
			&rep.ID, &rep.TopicID, &rep.AuthorSubject, &rep.AuthorName, &rep.AuthorOPD, &rep.Body,
			&rep.Status, &rep.IsVerifiedAnswer, &rep.HelpfulCount, &rep.ModeratedBy, &rep.CreatedAt, &rep.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, rep)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *CommunityRepository) CreateTopic(ctx context.Context, t *community.Topic) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO community_topics (
			id, slug, title, body, category, author_subject, author_name, author_opd,
			status, reply_count, helpful_count, last_activity_at, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,0,0,$10,$11,$12)
	`, t.ID, t.Slug, t.Title, t.Body, t.Category, t.AuthorSubject, t.AuthorName, t.AuthorOPD,
		t.Status, t.LastActivityAt, t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *CommunityRepository) CreateReply(ctx context.Context, rep *community.Reply) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO community_replies (
			id, topic_id, author_subject, author_name, author_opd, body, status,
			is_verified_answer, helpful_count, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,FALSE,0,$8,$9)
	`, rep.ID, rep.TopicID, rep.AuthorSubject, rep.AuthorName, rep.AuthorOPD, rep.Body, rep.Status, rep.CreatedAt, rep.UpdatedAt); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE community_topics
		SET reply_count = (SELECT COUNT(*) FROM community_replies WHERE topic_id = $1 AND status = 'published'),
		    last_activity_at = $2,
		    updated_at = $2
		WHERE id = $1
	`, rep.TopicID, rep.CreatedAt); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *CommunityRepository) ToggleVote(ctx context.Context, userSubject, targetType, targetID string) (community.VoteResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return community.VoteResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var exists bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM community_votes WHERE user_subject = $1 AND target_type = $2 AND target_id = $3)
	`, userSubject, targetType, targetID).Scan(&exists); err != nil {
		return community.VoteResult{}, err
	}

	voted := false
	delta := -1
	if exists {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM community_votes WHERE user_subject = $1 AND target_type = $2 AND target_id = $3
		`, userSubject, targetType, targetID); err != nil {
			return community.VoteResult{}, err
		}
	} else {
		voted = true
		delta = 1
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO community_votes (user_subject, target_type, target_id) VALUES ($1,$2,$3)
		`, userSubject, targetType, targetID); err != nil {
			return community.VoteResult{}, err
		}
	}

	var count int
	if targetType == "topic" {
		err = tx.QueryRowContext(ctx, `
			UPDATE community_topics SET helpful_count = GREATEST(0, helpful_count + $2) WHERE id = $1 RETURNING helpful_count
		`, targetID, delta).Scan(&count)
	} else {
		err = tx.QueryRowContext(ctx, `
			UPDATE community_replies SET helpful_count = GREATEST(0, helpful_count + $2) WHERE id = $1 RETURNING helpful_count
		`, targetID, delta).Scan(&count)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return community.VoteResult{}, community.ErrNotFound
	}
	if err != nil {
		return community.VoteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return community.VoteResult{}, err
	}
	return community.VoteResult{Voted: voted, HelpfulCount: count}, nil
}

func (r *CommunityRepository) ModerateTopic(ctx context.Context, id, status, note, moderator string) (*community.Topic, error) {
	var t community.Topic
	err := r.db.QueryRowContext(ctx, `
		UPDATE community_topics
		SET status = $2, moderation_note = $3, moderated_by = $4, updated_at = NOW()
		WHERE id = $1
		RETURNING id, slug, title, body, category, author_subject, author_name, author_opd,
		          status, reply_count, helpful_count, last_activity_at, moderated_by, moderation_note,
		          created_at, updated_at
	`, id, status, note, moderator).Scan(
		&t.ID, &t.Slug, &t.Title, &t.Body, &t.Category, &t.AuthorSubject, &t.AuthorName, &t.AuthorOPD,
		&t.Status, &t.ReplyCount, &t.HelpfulCount, &t.LastActivityAt, &t.ModeratedBy, &t.ModerationNote,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, community.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *CommunityRepository) ModerateReply(ctx context.Context, id, status string, verified *bool, moderator string) (*community.Reply, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var rep community.Reply
	err = tx.QueryRowContext(ctx, `
		UPDATE community_replies
		SET status = CASE WHEN $2 <> '' THEN $2 ELSE status END,
		    is_verified_answer = COALESCE($3, is_verified_answer),
		    moderated_by = $4,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, topic_id, author_subject, author_name, author_opd, body, status,
		          is_verified_answer, helpful_count, moderated_by, created_at, updated_at
	`, id, status, verified, moderator).Scan(
		&rep.ID, &rep.TopicID, &rep.AuthorSubject, &rep.AuthorName, &rep.AuthorOPD, &rep.Body,
		&rep.Status, &rep.IsVerifiedAnswer, &rep.HelpfulCount, &rep.ModeratedBy, &rep.CreatedAt, &rep.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, community.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE community_topics
		SET reply_count = (SELECT COUNT(*) FROM community_replies WHERE topic_id = $1 AND status = 'published'),
		    updated_at = NOW()
		WHERE id = $1
	`, rep.TopicID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &rep, nil
}

func (r *CommunityRepository) AdminSummary(ctx context.Context) (community.AdminSummary, error) {
	var s community.AdminSummary
	if err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE status = 'pinned'),
			COUNT(*) FILTER (WHERE status = 'locked'),
			COUNT(*) FILTER (WHERE status = 'hidden')
		FROM community_topics
	`).Scan(&s.TotalTopics, &s.PinnedTopics, &s.LockedTopics, &s.HiddenTopics); err != nil {
		return s, err
	}
	if err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE is_verified_answer = TRUE AND status = 'published')
		FROM community_replies
	`).Scan(&s.TotalReplies, &s.VerifiedCount); err != nil {
		return s, err
	}
	return s, nil
}
