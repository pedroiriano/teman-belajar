package postgres

import (
	"context"
	"database/sql"
	"errors"

	"teman-belajar-api/internal/domain/evaluation"
)

type EvaluationRepository struct{ db *sql.DB }

func NewEvaluationRepository(db *sql.DB) *EvaluationRepository { return &EvaluationRepository{db: db} }

var _ evaluation.Repository = (*EvaluationRepository)(nil)

func (r *EvaluationRepository) ListMentors(ctx context.Context, activeOnly bool) ([]evaluation.Mentor, error) {
	where := ""
	if activeOnly {
		where = "WHERE m.status = 'active'"
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.id::text, m.full_name, m.title_role, m.organization, m.expertise, m.bio, m.email, m.status, m.created_at, m.updated_at,
		       COALESCE(f.cnt, 0), COALESCE(f.avg_rating, 0)
		FROM mentors m
		LEFT JOIN (
			SELECT mentor_id, COUNT(*) AS cnt, ROUND(AVG(overall_rating)::numeric, 2)::float8 AS avg_rating
			FROM mentor_feedbacks
			GROUP BY mentor_id
		) f ON f.mentor_id = m.id
		`+where+`
		ORDER BY m.status ASC, m.full_name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]evaluation.Mentor, 0)
	for rows.Next() {
		var m evaluation.Mentor
		if err := rows.Scan(&m.ID, &m.FullName, &m.TitleRole, &m.Organization, &m.Expertise, &m.Bio, &m.Email, &m.Status, &m.CreatedAt, &m.UpdatedAt, &m.FeedbackCount, &m.AverageRating); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *EvaluationRepository) ListProgramMentors(ctx context.Context, programSlug string) ([]evaluation.Mentor, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.id::text, m.full_name, m.title_role, m.organization, m.expertise, m.bio, m.status, pm.role_label, m.created_at, m.updated_at,
		       COALESCE(f.cnt, 0), COALESCE(f.avg_rating, 0)
		FROM training_program_mentors pm
		JOIN mentors m ON m.id = pm.mentor_id
		LEFT JOIN (
			SELECT mentor_id, COUNT(*) AS cnt, ROUND(AVG(overall_rating)::numeric, 2)::float8 AS avg_rating
			FROM mentor_feedbacks
			GROUP BY mentor_id
		) f ON f.mentor_id = m.id
		WHERE pm.program_slug = $1 AND m.status = 'active'
		ORDER BY pm.assigned_at ASC, m.full_name ASC
	`, programSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]evaluation.Mentor, 0)
	for rows.Next() {
		var m evaluation.Mentor
		if err := rows.Scan(&m.ID, &m.FullName, &m.TitleRole, &m.Organization, &m.Expertise, &m.Bio, &m.Status, &m.RoleLabel, &m.CreatedAt, &m.UpdatedAt, &m.FeedbackCount, &m.AverageRating); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *EvaluationRepository) CreateMentor(ctx context.Context, m *evaluation.Mentor) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO mentors (id, full_name, title_role, organization, expertise, bio, email, status, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, m.ID, m.FullName, m.TitleRole, m.Organization, m.Expertise, m.Bio, m.Email, m.Status, m.CreatedAt, m.UpdatedAt)
	return err
}

func (r *EvaluationRepository) UpdateMentor(ctx context.Context, m *evaluation.Mentor) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE mentors SET full_name=$1, title_role=$2, organization=$3, expertise=$4, bio=$5, email=$6, status=$7, updated_at=$8
		WHERE id=$9::uuid
	`, m.FullName, m.TitleRole, m.Organization, m.Expertise, m.Bio, m.Email, m.Status, m.UpdatedAt, m.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return evaluation.ErrNotFound
	}
	return nil
}

func (r *EvaluationRepository) AssignMentorToProgram(ctx context.Context, mentorID, programSlug, roleLabel string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO training_program_mentors (program_slug, mentor_id, role_label)
		VALUES ($1, $2::uuid, $3)
		ON CONFLICT (program_slug, mentor_id) DO UPDATE SET role_label = EXCLUDED.role_label
	`, programSlug, mentorID, roleLabel)
	return err
}

func (r *EvaluationRepository) UpsertSurvey(ctx context.Context, s *evaluation.PostTrainingSurvey) error {
	if s.ProgramTitle == "" {
		_ = r.db.QueryRowContext(ctx, `SELECT title FROM training_programs WHERE slug=$1 LIMIT 1`, s.ProgramSlug).Scan(&s.ProgramTitle)
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO post_training_surveys (id, program_slug, program_title, user_subject, user_name, material_score, delivery_score, facility_score, impact_score, nps_score, comments, suggestions, submitted_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (program_slug, user_subject) DO UPDATE SET
			user_name = EXCLUDED.user_name,
			material_score = EXCLUDED.material_score,
			delivery_score = EXCLUDED.delivery_score,
			facility_score = EXCLUDED.facility_score,
			impact_score = EXCLUDED.impact_score,
			nps_score = EXCLUDED.nps_score,
			comments = EXCLUDED.comments,
			suggestions = EXCLUDED.suggestions,
			updated_at = NOW()
	`, s.ID, s.ProgramSlug, s.ProgramTitle, s.UserSubject, s.UserName, s.MaterialScore, s.DeliveryScore, s.FacilityScore, s.ImpactScore, s.NPSScore, s.Comments, s.Suggestions, s.SubmittedAt, s.UpdatedAt)
	return err
}

func (r *EvaluationRepository) GetMySurvey(ctx context.Context, userSubject, programSlug string) (*evaluation.PostTrainingSurvey, error) {
	var sv evaluation.PostTrainingSurvey
	err := r.db.QueryRowContext(ctx, `
		SELECT id::text, program_slug, program_title, user_subject, user_name, material_score, delivery_score, facility_score, impact_score, nps_score, comments, suggestions, submitted_at, updated_at
		FROM post_training_surveys
		WHERE user_subject=$1 AND program_slug=$2
	`, userSubject, programSlug).Scan(
		&sv.ID, &sv.ProgramSlug, &sv.ProgramTitle, &sv.UserSubject, &sv.UserName,
		&sv.MaterialScore, &sv.DeliveryScore, &sv.FacilityScore, &sv.ImpactScore, &sv.NPSScore,
		&sv.Comments, &sv.Suggestions, &sv.SubmittedAt, &sv.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &sv, err
}

func (r *EvaluationRepository) ListSurveys(ctx context.Context, programSlug string, limit int) ([]evaluation.PostTrainingSurvey, evaluation.SurveySummary, error) {
	var sum evaluation.SurveySummary
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       COALESCE(ROUND(AVG(material_score)::numeric, 2)::float8, 0),
		       COALESCE(ROUND(AVG(delivery_score)::numeric, 2)::float8, 0),
		       COALESCE(ROUND(AVG(facility_score)::numeric, 2)::float8, 0),
		       COALESCE(ROUND(AVG(impact_score)::numeric, 2)::float8, 0),
		       COALESCE(ROUND(AVG(nps_score)::numeric, 1)::float8, 0)
		FROM post_training_surveys
		WHERE ($1='' OR program_slug=$1)
	`, programSlug).Scan(&sum.TotalResponses, &sum.AvgMaterial, &sum.AvgDelivery, &sum.AvgFacility, &sum.AvgImpact, &sum.AvgNPS); err != nil {
		return nil, sum, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, program_slug, program_title, user_name, material_score, delivery_score, facility_score, impact_score, nps_score, comments, suggestions, submitted_at, updated_at
		FROM post_training_surveys
		WHERE ($1='' OR program_slug=$1)
		ORDER BY updated_at DESC
		LIMIT $2
	`, programSlug, limit)
	if err != nil {
		return nil, sum, err
	}
	defer rows.Close()
	items := make([]evaluation.PostTrainingSurvey, 0)
	for rows.Next() {
		var sv evaluation.PostTrainingSurvey
		if err := rows.Scan(&sv.ID, &sv.ProgramSlug, &sv.ProgramTitle, &sv.UserName, &sv.MaterialScore, &sv.DeliveryScore, &sv.FacilityScore, &sv.ImpactScore, &sv.NPSScore, &sv.Comments, &sv.Suggestions, &sv.SubmittedAt, &sv.UpdatedAt); err != nil {
			return nil, sum, err
		}
		items = append(items, sv)
	}
	return items, sum, rows.Err()
}

func (r *EvaluationRepository) UpsertMentorFeedback(ctx context.Context, f *evaluation.MentorFeedback) error {
	if f.ProgramTitle == "" {
		_ = r.db.QueryRowContext(ctx, `SELECT title FROM training_programs WHERE slug=$1 LIMIT 1`, f.ProgramSlug).Scan(&f.ProgramTitle)
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO mentor_feedbacks (id, mentor_id, program_slug, program_title, user_subject, user_name, mastery_score, communication_score, responsiveness_score, overall_rating, feedback_text, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (mentor_id, program_slug, user_subject) DO UPDATE SET
			user_name = EXCLUDED.user_name,
			mastery_score = EXCLUDED.mastery_score,
			communication_score = EXCLUDED.communication_score,
			responsiveness_score = EXCLUDED.responsiveness_score,
			overall_rating = EXCLUDED.overall_rating,
			feedback_text = EXCLUDED.feedback_text,
			updated_at = NOW()
	`, f.ID, f.MentorID, f.ProgramSlug, f.ProgramTitle, f.UserSubject, f.UserName, f.MasteryScore, f.CommunicationScore, f.ResponsivenessScore, f.OverallRating, f.FeedbackText, f.CreatedAt, f.UpdatedAt)
	return err
}

func (r *EvaluationRepository) ListMyMentorFeedbacks(ctx context.Context, userSubject, programSlug string) ([]evaluation.MentorFeedback, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT f.id::text, f.mentor_id::text, m.full_name, f.program_slug, f.program_title, f.user_name,
		       f.mastery_score, f.communication_score, f.responsiveness_score, f.overall_rating, f.feedback_text, f.created_at, f.updated_at
		FROM mentor_feedbacks f
		JOIN mentors m ON m.id = f.mentor_id
		WHERE f.user_subject=$1 AND ($2='' OR f.program_slug=$2)
		ORDER BY f.updated_at DESC
	`, userSubject, programSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]evaluation.MentorFeedback, 0)
	for rows.Next() {
		var fb evaluation.MentorFeedback
		if err := rows.Scan(&fb.ID, &fb.MentorID, &fb.MentorName, &fb.ProgramSlug, &fb.ProgramTitle, &fb.UserName, &fb.MasteryScore, &fb.CommunicationScore, &fb.ResponsivenessScore, &fb.OverallRating, &fb.FeedbackText, &fb.CreatedAt, &fb.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, fb)
	}
	return out, rows.Err()
}

func (r *EvaluationRepository) ListAllMentorFeedbacks(ctx context.Context, filter evaluation.FeedbackFilter) ([]evaluation.MentorFeedback, error) {
	qLike := "%" + filter.Query + "%"
	rows, err := r.db.QueryContext(ctx, `
		SELECT f.id::text, f.mentor_id::text, m.full_name, f.program_slug, f.program_title, f.user_name,
		       f.mastery_score, f.communication_score, f.responsiveness_score, f.overall_rating, f.feedback_text, f.created_at, f.updated_at
		FROM mentor_feedbacks f
		JOIN mentors m ON m.id = f.mentor_id
		WHERE ($1='' OR f.mentor_id::text=$1)
		  AND ($2='' OR f.program_slug=$2)
		  AND ($3='' OR m.full_name ILIKE $4 OR f.program_title ILIKE $4 OR f.user_name ILIKE $4 OR f.feedback_text ILIKE $4)
		ORDER BY f.updated_at DESC
		LIMIT $5
	`, filter.MentorID, filter.ProgramSlug, filter.Query, qLike, filter.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]evaluation.MentorFeedback, 0)
	for rows.Next() {
		var fb evaluation.MentorFeedback
		if err := rows.Scan(&fb.ID, &fb.MentorID, &fb.MentorName, &fb.ProgramSlug, &fb.ProgramTitle, &fb.UserName, &fb.MasteryScore, &fb.CommunicationScore, &fb.ResponsivenessScore, &fb.OverallRating, &fb.FeedbackText, &fb.CreatedAt, &fb.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, fb)
	}
	return out, rows.Err()
}
