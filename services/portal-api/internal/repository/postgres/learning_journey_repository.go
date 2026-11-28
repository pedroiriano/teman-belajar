package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
	"teman-belajar-api/internal/domain/learningjourney"
)

type LearningJourneyRepository struct{ db *sql.DB }

func NewLearningJourneyRepository(db *sql.DB) *LearningJourneyRepository {
	return &LearningJourneyRepository{db: db}
}

var _ learningjourney.Repository = (*LearningJourneyRepository)(nil)

func mapJourneyWriteError(err error) error {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) && (pgErr.Code == "23505" || pgErr.Code == "23503" || pgErr.Code == "23514") {
		return learningjourney.ErrConflict
	}
	return err
}

func (r *LearningJourneyRepository) Create(ctx context.Context, j *learningjourney.Journey, actor string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO learning_journeys (id, slug, title, summary, description, academy_name, status, version, published_at, created_at, created_by, updated_at, updated_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$11)
	`, j.ID, j.Slug, j.Title, j.Summary, j.Description, j.AcademyName, j.Status, j.Version, j.PublishedAt, j.CreatedAt, nullableActor(actor), j.UpdatedAt)
	if err != nil {
		return mapJourneyWriteError(err)
	}
	if err := replaceJourneyPaths(ctx, tx, j); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *LearningJourneyRepository) Update(ctx context.Context, j *learningjourney.Journey, expectedVersion int64, actor string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `
		UPDATE learning_journeys
		SET slug=$1, title=$2, summary=$3, description=$4, academy_name=$5, status=$6, version=$7, published_at=$8, updated_at=$9, updated_by=$10
		WHERE id=$11 AND version=$12
	`, j.Slug, j.Title, j.Summary, j.Description, j.AcademyName, j.Status, j.Version, j.PublishedAt, j.UpdatedAt, nullableActor(actor), j.ID, expectedVersion)
	if err != nil {
		return mapJourneyWriteError(err)
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return learningjourney.ErrConflict
	}
	if err := replaceJourneyPaths(ctx, tx, j); err != nil {
		return err
	}
	return tx.Commit()
}

func replaceJourneyPaths(ctx context.Context, tx *sql.Tx, j *learningjourney.Journey) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM learning_journey_paths WHERE journey_id=$1`, j.ID); err != nil {
		return err
	}
	for _, p := range j.Paths {
		prereqs := p.PrerequisitePathIDs
		if prereqs == nil {
			prereqs = []string{}
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO learning_journey_paths (journey_id, learning_path_id, sort_order, required, prerequisite_path_ids)
			VALUES ($1, $2, $3, $4, $5::uuid[])
		`, j.ID, p.LearningPathID, p.SortOrder, p.Required, pq.Array(prereqs)); err != nil {
			return mapJourneyWriteError(err)
		}
	}
	return nil
}

func (r *LearningJourneyRepository) loadPaths(ctx context.Context, j *learningjourney.Journey) error {
	rows, err := r.db.QueryContext(ctx, `
		SELECT jp.learning_path_id::text,
		       lp.slug,
		       COALESCE(v_pub.title, v_latest.title, lp.slug) AS title,
		       COALESCE(v_pub.summary, v_latest.summary, '') AS summary,
		       COALESCE(lp.jp_credits, 4.0) AS jp_credits,
		       jp.sort_order,
		       jp.required,
		       COALESCE(ARRAY(SELECT x::text FROM unnest(jp.prerequisite_path_ids) AS x), ARRAY[]::text[])
		FROM learning_journey_paths jp
		JOIN learning_paths lp ON lp.id = jp.learning_path_id
		LEFT JOIN learning_path_versions v_pub
		       ON v_pub.path_id = lp.id AND v_pub.version_number = lp.published_version_number
		LEFT JOIN LATERAL (
			SELECT title, summary FROM learning_path_versions
			WHERE path_id = lp.id ORDER BY version_number DESC LIMIT 1
		) v_latest ON true
		WHERE jp.journey_id = $1
		ORDER BY jp.sort_order ASC
	`, j.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	j.Paths = make([]learningjourney.JourneyPath, 0)
	titleByID := make(map[string]string)
	for rows.Next() {
		var p learningjourney.JourneyPath
		if err := rows.Scan(&p.LearningPathID, &p.Slug, &p.Title, &p.Summary, &p.JPCredits, &p.SortOrder, &p.Required, pq.Array(&p.PrerequisitePathIDs)); err != nil {
			return err
		}
		if p.PrerequisitePathIDs == nil {
			p.PrerequisitePathIDs = []string{}
		}
		titleByID[p.LearningPathID] = p.Title
		j.Paths = append(j.Paths, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range j.Paths {
		for _, pid := range j.Paths[i].PrerequisitePathIDs {
			if t := titleByID[pid]; t != "" {
				j.Paths[i].PrerequisiteTitles = append(j.Paths[i].PrerequisiteTitles, t)
			}
		}
	}
	return nil
}

const journeyCols = `id::text, slug, title, COALESCE(summary,''), COALESCE(description,''), COALESCE(academy_name,''), status, version, published_at, created_at, updated_at`

func scanJourney(scanner trainingScanner) (*learningjourney.Journey, error) {
	var j learningjourney.Journey
	err := scanner.Scan(&j.ID, &j.Slug, &j.Title, &j.Summary, &j.Description, &j.AcademyName, &j.Status, &j.Version, &j.PublishedAt, &j.CreatedAt, &j.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, learningjourney.ErrNotFound
	}
	return &j, err
}

func (r *LearningJourneyRepository) GetByID(ctx context.Context, id string) (*learningjourney.Journey, error) {
	j, err := scanJourney(r.db.QueryRowContext(ctx, `SELECT `+journeyCols+` FROM learning_journeys WHERE id=$1`, id))
	if err != nil {
		return nil, err
	}
	return j, r.loadPaths(ctx, j)
}

func (r *LearningJourneyRepository) GetPublishedBySlug(ctx context.Context, slug string) (*learningjourney.Journey, error) {
	j, err := scanJourney(r.db.QueryRowContext(ctx, `SELECT `+journeyCols+` FROM learning_journeys WHERE slug=$1 AND status='published' AND published_at IS NOT NULL AND published_at<=NOW()`, slug))
	if err != nil {
		return nil, err
	}
	return j, r.loadPaths(ctx, j)
}

func (r *LearningJourneyRepository) list(ctx context.Context, f learningjourney.Filter, public bool) ([]learningjourney.Journey, int, error) {
	status := f.Status
	if status == "all" {
		status = ""
	}
	qLike := "%" + f.Query + "%"
	acLike := "%" + f.Academy + "%"
	var total int
	var rows *sql.Rows
	var err error
	if public {
		if err = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM learning_journeys WHERE ($1='' OR title ILIKE $2 OR summary ILIKE $2 OR academy_name ILIKE $2) AND ($3='' OR academy_name ILIKE $4) AND status='published' AND published_at IS NOT NULL AND published_at<=NOW()`, f.Query, qLike, f.Academy, acLike).Scan(&total); err != nil {
			return nil, 0, err
		}
		rows, err = r.db.QueryContext(ctx, `SELECT `+journeyCols+` FROM learning_journeys WHERE ($1='' OR title ILIKE $2 OR summary ILIKE $2 OR academy_name ILIKE $2) AND ($3='' OR academy_name ILIKE $4) AND status='published' AND published_at IS NOT NULL AND published_at<=NOW() ORDER BY published_at DESC, title ASC LIMIT $5 OFFSET $6`, f.Query, qLike, f.Academy, acLike, f.PageSize, (f.Page-1)*f.PageSize)
	} else {
		if err = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM learning_journeys WHERE ($1='' OR title ILIKE $2 OR summary ILIKE $2 OR academy_name ILIKE $2) AND ($3='' OR academy_name ILIKE $4) AND ($5='' OR status=$5)`, f.Query, qLike, f.Academy, acLike, status).Scan(&total); err != nil {
			return nil, 0, err
		}
		rows, err = r.db.QueryContext(ctx, `SELECT `+journeyCols+` FROM learning_journeys WHERE ($1='' OR title ILIKE $2 OR summary ILIKE $2 OR academy_name ILIKE $2) AND ($3='' OR academy_name ILIKE $4) AND ($5='' OR status=$5) ORDER BY CASE WHEN status='published' THEN 0 ELSE 1 END, updated_at DESC LIMIT $6 OFFSET $7`, f.Query, qLike, f.Academy, acLike, status, f.PageSize, (f.Page-1)*f.PageSize)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]learningjourney.Journey, 0)
	for rows.Next() {
		j, scanErr := scanJourney(rows)
		if scanErr != nil {
			return nil, 0, scanErr
		}
		items = append(items, *j)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	_ = rows.Close()
	for i := range items {
		if err := r.loadPaths(ctx, &items[i]); err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

func (r *LearningJourneyRepository) ListPublic(ctx context.Context, f learningjourney.Filter) ([]learningjourney.Journey, int, error) {
	return r.list(ctx, f, true)
}

func (r *LearningJourneyRepository) ListAdmin(ctx context.Context, f learningjourney.Filter) ([]learningjourney.Journey, int, error) {
	return r.list(ctx, f, false)
}
