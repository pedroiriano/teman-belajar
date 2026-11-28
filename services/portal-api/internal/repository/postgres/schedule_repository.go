package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"teman-belajar-api/internal/domain/schedule"
)

type ScheduleRepository struct {
	db *sql.DB
}

func NewScheduleRepository(db *sql.DB) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

var _ schedule.Repository = (*ScheduleRepository)(nil)

func (r *ScheduleRepository) List(ctx context.Context, month string, entityType string) ([]schedule.ScheduleEvent, error) {
	includeWebinars := entityType == "" || entityType == "webinars" || entityType == "webinar"
	includeTraining := entityType == "" || entityType == "training_programs" || entityType == "training" || entityType == "pelatihan"
	includeAnnouncements := entityType == "" || entityType == "announcements" || entityType == "announcement" || entityType == "pengumuman"

	var queries []string
	var args []interface{}
	idx := 1

	var monthParam string
	if month != "" {
		monthParam = fmt.Sprintf("$%d", idx)
		args = append(args, month)
		idx++
	}

	var entityParam string
	if entityType != "" {
		entityParam = fmt.Sprintf("$%d", idx)
		args = append(args, entityType)
		idx++
	}

	// 1. Master publication_schedules
	pubQuery := `
		SELECT
			id::text, entity_type, entity_id, title,
			TO_CHAR(target_date, 'YYYY-MM-DD') AS target_date,
			target_time, publish_at, status, owner,
			cohort_label, participants_count, description,
			executed_at, failure_reason, created_at, updated_at, NULL::timestamptz AS ends_at
		FROM publication_schedules
		WHERE 1=1
	`
	if monthParam != "" {
		pubQuery += fmt.Sprintf(" AND TO_CHAR(target_date, 'YYYY-MM') = %s", monthParam)
	}
	if entityParam != "" {
		if entityType == "webinars" || entityType == "webinar" {
			pubQuery += fmt.Sprintf(" AND (entity_type = %s OR entity_type = 'webinar' OR entity_type = 'webinars')", entityParam)
		} else if entityType == "training_programs" || entityType == "training" || entityType == "pelatihan" {
			pubQuery += fmt.Sprintf(" AND (entity_type = %s OR entity_type = 'training_programs' OR entity_type = 'training')", entityParam)
		} else {
			pubQuery += fmt.Sprintf(" AND entity_type = %s", entityParam)
		}
	}
	queries = append(queries, pubQuery)

	// 2. Webinars table
	if includeWebinars {
		webinarQuery := `
			SELECT
				('webinar-' || id::text) AS id,
				'webinars'::varchar(32) AS entity_type,
				id::text AS entity_id,
				title,
				TO_CHAR(starts_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD') AS target_date,
				TO_CHAR(starts_at AT TIME ZONE 'Asia/Jakarta', 'HH24:MI') AS target_time,
				starts_at AS publish_at,
				CASE 
					WHEN status = 'upcoming' THEN 'scheduled'::varchar(16)
					WHEN status = 'live' THEN 'published'::varchar(16)
					WHEN status = 'completed' THEN 'published'::varchar(16)
					WHEN status = 'cancelled' THEN 'cancelled'::varchar(16)
					ELSE 'scheduled'::varchar(16)
				END AS status,
				COALESCE(NULLIF(speaker, ''), created_by, 'Pengelola Webinar')::text AS owner,
				('Webinar · ' || provider)::text AS cohort_label,
				capacity::int AS participants_count,
				summary::text AS description,
				CASE WHEN status IN ('live', 'completed') THEN starts_at ELSE NULL END AS executed_at,
				NULL::text AS failure_reason,
				created_at,
				updated_at, ends_at
			FROM webinars
			WHERE 1=1
		`
		if monthParam != "" {
			webinarQuery += fmt.Sprintf(" AND TO_CHAR(starts_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM') = %s", monthParam)
		}
		queries = append(queries, webinarQuery)
	}

	// 3. Training Program Cohorts table
	if includeTraining {
		trainingQuery := `
			SELECT
				('cohort-' || c.id::text) AS id,
				'training_programs'::varchar(32) AS entity_type,
				c.id::text AS entity_id,
				(p.title || ' (' || c.label || ')') AS title,
				TO_CHAR(c.starts_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD') AS target_date,
				TO_CHAR(c.starts_at AT TIME ZONE 'Asia/Jakarta', 'HH24:MI') AS target_time,
				c.starts_at AS publish_at,
				CASE 
					WHEN c.status = 'scheduled' THEN 'scheduled'::varchar(16)
					WHEN c.status = 'completed' THEN 'published'::varchar(16)
					WHEN c.status = 'cancelled' THEN 'cancelled'::varchar(16)
					ELSE 'scheduled'::varchar(16)
				END AS status,
				COALESCE(p.created_by::text, 'Pengelola Pelatihan')::text AS owner,
				c.label::text AS cohort_label,
				0::int AS participants_count,
				p.summary::text AS description,
				CASE WHEN c.status = 'completed' THEN c.starts_at ELSE NULL END AS executed_at,
				NULL::text AS failure_reason,
				p.created_at,
				p.updated_at, c.ends_at
			FROM training_program_cohorts c
			JOIN training_programs p ON p.id = c.program_id
			WHERE c.starts_at IS NOT NULL
		`
		if monthParam != "" {
			trainingQuery += fmt.Sprintf(" AND TO_CHAR(c.starts_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM') = %s", monthParam)
		}
		queries = append(queries, trainingQuery)
	}

	// 4. Scheduled Announcements table
	if includeAnnouncements {
		announcementQuery := `
			SELECT
				('announcement-' || a.id::text) AS id,
				'announcements'::varchar(32) AS entity_type,
				a.id::text AS entity_id,
				a.title AS title,
				TO_CHAR(a.start_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD') AS target_date,
				TO_CHAR(a.start_at AT TIME ZONE 'Asia/Jakarta', 'HH24:MI') AS target_time,
				a.start_at AS publish_at,
				CASE 
					WHEN a.status = 'published' THEN 'published'::varchar(16)
					WHEN a.status = 'archived' THEN 'cancelled'::varchar(16)
					ELSE 'scheduled'::varchar(16)
				END AS status,
				COALESCE(a.created_by::text, 'Tim Redaksi')::text AS owner,
				'Pengumuman Terjadwal'::text AS cohort_label,
				0::int AS participants_count,
				SUBSTRING(a.body FROM 1 FOR 200)::text AS description,
				CASE WHEN a.status = 'published' THEN a.start_at ELSE NULL END AS executed_at,
				NULL::text AS failure_reason,
				a.created_at,
				a.updated_at, a.end_at
			FROM announcements a
			WHERE a.start_at IS NOT NULL
		`
		if monthParam != "" {
			announcementQuery += fmt.Sprintf(" AND TO_CHAR(a.start_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM') = %s", monthParam)
		}
		queries = append(queries, announcementQuery)
	}

	var fullQuery string
	if len(queries) == 1 {
		fullQuery = queries[0] + " ORDER BY target_date ASC, target_time ASC, created_at ASC"
	} else {
		wrapped := make([]string, len(queries))
		for i, q := range queries {
			wrapped[i] = fmt.Sprintf("(%s)", q)
		}
		fullQuery = strings.Join(wrapped, " UNION ALL ") + " ORDER BY target_date ASC, target_time ASC, created_at ASC"
	}

	rows, err := r.db.QueryContext(ctx, fullQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("query schedules: %w", err)
	}
	defer rows.Close()

	var events []schedule.ScheduleEvent
	for rows.Next() {
		var ev schedule.ScheduleEvent
		var cohortLabel, desc, failureReason sql.NullString
		var executedAt sql.NullTime

		err := rows.Scan(
			&ev.ID, &ev.EntityType, &ev.EntityID, &ev.Title,
			&ev.TargetDate, &ev.TargetTime, &ev.PublishAt, &ev.Status, &ev.Owner,
			&cohortLabel, &ev.ParticipantsCount, &desc,
			&executedAt, &failureReason, &ev.CreatedAt, &ev.UpdatedAt, &ev.EndsAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan schedule: %w", err)
		}

		if cohortLabel.Valid {
			ev.CohortLabel = &cohortLabel.String
		}
		if desc.Valid {
			ev.Description = &desc.String
		}
		if failureReason.Valid {
			ev.FailureReason = &failureReason.String
		}
		if executedAt.Valid {
			ev.ExecutedAt = &executedAt.Time
		}

		events = append(events, ev)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate schedules: %w", err)
	}

	return events, nil
}

func (r *ScheduleRepository) Create(ctx context.Context, ev schedule.ScheduleEvent) (*schedule.ScheduleEvent, error) {
	var created *schedule.ScheduleEvent
	err := r.WithExecutionLock(ctx, "entity:"+ev.EntityType+":"+ev.EntityID, func() error {
		if !strings.HasPrefix(ev.EntityID, "auto-") {
			var exists bool
			if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM publication_schedules WHERE entity_type=$1 AND entity_id=$2 AND status='scheduled')`, ev.EntityType, ev.EntityID).Scan(&exists); err != nil {
				return err
			}
			if exists {
				return fmt.Errorf("%w: content already has a pending schedule", schedule.ErrInvalidInput)
			}
		}
		var err error
		created, err = r.create(ctx, ev)
		return err
	})
	return created, err
}
func (r *ScheduleRepository) create(ctx context.Context, ev schedule.ScheduleEvent) (*schedule.ScheduleEvent, error) {
	query := `
		INSERT INTO publication_schedules (
			entity_type, entity_id, title, target_date, target_time,
			publish_at, status, owner, cohort_label, participants_count, description,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11,
			$12, $13
		) RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRowContext(
		ctx, query,
		ev.EntityType, ev.EntityID, ev.Title, ev.TargetDate, ev.TargetTime,
		ev.PublishAt, ev.Status, ev.Owner, ev.CohortLabel, ev.ParticipantsCount, ev.Description,
		ev.CreatedAt, ev.UpdatedAt,
	).Scan(&ev.ID, &ev.CreatedAt, &ev.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("insert schedule: %w", err)
	}

	return &ev, nil
}

func (r *ScheduleRepository) GetByID(ctx context.Context, id string) (*schedule.ScheduleEvent, error) {
	query := `
		SELECT
			id, entity_type, entity_id, title,
			TO_CHAR(target_date, 'YYYY-MM-DD') AS target_date,
			target_time, publish_at, status, owner,
			cohort_label, participants_count, description,
			executed_at, failure_reason, created_at, updated_at
		FROM publication_schedules
		WHERE id = $1
	`
	var ev schedule.ScheduleEvent
	var cohortLabel, desc, failureReason sql.NullString
	var executedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&ev.ID, &ev.EntityType, &ev.EntityID, &ev.Title,
		&ev.TargetDate, &ev.TargetTime, &ev.PublishAt, &ev.Status, &ev.Owner,
		&cohortLabel, &ev.ParticipantsCount, &desc,
		&executedAt, &failureReason, &ev.CreatedAt, &ev.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, schedule.ErrNotFound
		}
		return nil, fmt.Errorf("get schedule: %w", err)
	}

	if cohortLabel.Valid {
		ev.CohortLabel = &cohortLabel.String
	}
	if desc.Valid {
		ev.Description = &desc.String
	}
	if failureReason.Valid {
		ev.FailureReason = &failureReason.String
	}
	if executedAt.Valid {
		ev.ExecutedAt = &executedAt.Time
	}

	return &ev, nil
}

func (r *ScheduleRepository) GetCandidates(ctx context.Context, entityType string) ([]schedule.ScheduleCandidate, error) {
	var candidates []schedule.ScheduleCandidate

	queryItems := func(query string, entType string, moduleLabel string) error {
		rows, err := r.db.QueryContext(ctx, query)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var c schedule.ScheduleCandidate
			c.EntityType = entType
			c.Module = moduleLabel
			err := rows.Scan(&c.ID, &c.Title, &c.Status, &c.UpdatedAt)
			if err != nil {
				return err
			}
			c.AuthorName = "Editor Redaksi"
			candidates = append(candidates, c)
		}
		return rows.Err()
	}

	if entityType == "" || entityType == "news" {
		q := "SELECT id::text, title, status, updated_at FROM news WHERE status = 'approved' AND NOT EXISTS (SELECT 1 FROM publication_schedules ps WHERE ps.entity_id=news.id::text AND ps.status='scheduled') ORDER BY updated_at DESC LIMIT 20"
		if err := queryItems(q, "news", "Berita"); err != nil {
			return nil, fmt.Errorf("query news candidates: %w", err)
		}
	}

	if entityType == "" || entityType == "announcements" {
		q := "SELECT id::text, title, status, updated_at FROM announcements WHERE status = 'approved' AND NOT EXISTS (SELECT 1 FROM publication_schedules ps WHERE ps.entity_id=announcements.id::text AND ps.status='scheduled') ORDER BY updated_at DESC LIMIT 20"
		if err := queryItems(q, "announcements", "Pengumuman"); err != nil {
			return nil, fmt.Errorf("query announcement candidates: %w", err)
		}
	}

	if entityType == "" || entityType == "knowledge" {
		q := "SELECT id::text, title, status, updated_at FROM knowledge_articles WHERE status = 'approved' AND NOT EXISTS (SELECT 1 FROM publication_schedules ps WHERE ps.entity_id=knowledge_articles.id::text AND ps.status='scheduled') ORDER BY updated_at DESC LIMIT 20"
		if err := queryItems(q, "knowledge", "Pengetahuan"); err != nil {
			return nil, fmt.Errorf("query knowledge candidates: %w", err)
		}
	}

	if entityType == "" || entityType == "training_programs" {
		q := "SELECT id::text, title, status, updated_at FROM training_programs WHERE status = 'approved' AND NOT EXISTS (SELECT 1 FROM publication_schedules ps WHERE ps.entity_id=training_programs.id::text AND ps.status='scheduled') ORDER BY updated_at DESC LIMIT 20"
		if err := queryItems(q, "training_programs", "Pelatihan"); err != nil {
			return nil, fmt.Errorf("query training candidates: %w", err)
		}
	}

	if entityType == "" || entityType == "microlearning" {
		q := "SELECT id::text, title, status, updated_at FROM microlearning_items WHERE status = 'approved' AND NOT EXISTS (SELECT 1 FROM publication_schedules ps WHERE ps.entity_id=microlearning_items.id::text AND ps.status='scheduled') ORDER BY updated_at DESC LIMIT 20"
		if err := queryItems(q, "microlearning", "Microlearning"); err != nil {
			return nil, fmt.Errorf("query microlearning candidates: %w", err)
		}
	}

	if entityType == "" || entityType == "faqs" {
		q := `SELECT id::text,question,status,updated_at FROM faq_items WHERE status='approved' AND NOT EXISTS(SELECT 1 FROM publication_schedules ps WHERE ps.entity_id=faq_items.id::text AND ps.status='scheduled') ORDER BY updated_at DESC LIMIT 20`
		if err := queryItems(q, "faqs", "FAQ"); err != nil {
			return nil, err
		}
	}
	if entityType == "" || entityType == "learning_paths" {
		q := `SELECT p.id::text,v.title,v.status,v.updated_at FROM learning_paths p JOIN learning_path_versions v ON v.path_id=p.id AND v.version_number=p.latest_version_number WHERE p.archived_at IS NULL AND v.status='approved' AND NOT EXISTS(SELECT 1 FROM publication_schedules ps WHERE ps.entity_id=p.id::text AND ps.status='scheduled') ORDER BY v.updated_at DESC LIMIT 20`
		if err := queryItems(q, "learning_paths", "Jalur Belajar"); err != nil {
			return nil, err
		}
	}

	return candidates, nil
}

func (r *ScheduleRepository) GetPendingExecution(ctx context.Context, cutoff time.Time, limit int) ([]schedule.ScheduleEvent, error) {
	query := `
		SELECT
			id, entity_type, entity_id, title,
			TO_CHAR(target_date, 'YYYY-MM-DD') AS target_date,
			target_time, publish_at, status, owner,
			cohort_label, participants_count, description,
			executed_at, failure_reason, created_at, updated_at
		FROM publication_schedules
		WHERE status = 'scheduled' AND publish_at <= $1
		ORDER BY publish_at ASC
		LIMIT $2
	`
	rows, err := r.db.QueryContext(ctx, query, cutoff, limit)
	if err != nil {
		return nil, fmt.Errorf("query pending schedules: %w", err)
	}
	defer rows.Close()

	var events []schedule.ScheduleEvent
	for rows.Next() {
		var ev schedule.ScheduleEvent
		var cohortLabel, desc, failureReason sql.NullString
		var executedAt sql.NullTime

		err := rows.Scan(
			&ev.ID, &ev.EntityType, &ev.EntityID, &ev.Title,
			&ev.TargetDate, &ev.TargetTime, &ev.PublishAt, &ev.Status, &ev.Owner,
			&cohortLabel, &ev.ParticipantsCount, &desc,
			&executedAt, &failureReason, &ev.CreatedAt, &ev.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan pending schedule: %w", err)
		}

		if cohortLabel.Valid {
			ev.CohortLabel = &cohortLabel.String
		}
		if desc.Valid {
			ev.Description = &desc.String
		}
		if failureReason.Valid {
			ev.FailureReason = &failureReason.String
		}
		if executedAt.Valid {
			ev.ExecutedAt = &executedAt.Time
		}

		events = append(events, ev)
	}

	return events, nil
}

func (r *ScheduleRepository) MarkExecuted(ctx context.Context, id string, executedAt time.Time) error {
	query := `
		UPDATE publication_schedules
		SET status = 'published', executed_at = $1, failure_reason = NULL, updated_at = NOW()
		WHERE id = $2
	`
	_, err := r.db.ExecContext(ctx, query, executedAt, id)
	return err
}

func (r *ScheduleRepository) MarkFailed(ctx context.Context, id string, reason string) error {
	query := `
		UPDATE publication_schedules
		SET status = 'failed', failure_reason = $1, updated_at = NOW()
		WHERE id = $2
	`
	_, err := r.db.ExecContext(ctx, query, reason, id)
	return err
}

func (r *ScheduleRepository) Cancel(ctx context.Context, id string) error {
	query := `
		UPDATE publication_schedules
		SET status = 'cancelled', updated_at = NOW()
		WHERE id = $1 AND status = 'scheduled'
	`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return schedule.ErrNotFound
	}
	return nil
}

// Serialize publication, cancellation and retries for the same schedule. The transaction
// owns only the advisory lock; each canonical content module retains its own transaction.
func (r *ScheduleRepository) WithExecutionLock(ctx context.Context, id string, run func() error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "schedule:"+id); err != nil {
		return err
	}
	if err = run(); err != nil {
		return err
	}
	return tx.Commit()
}
