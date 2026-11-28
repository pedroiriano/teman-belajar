package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"teman-belajar-api/internal/domain/enrollment"
)

var _ enrollment.SelectionRepository = (*EnrollmentRepository)(nil)

const enrollmentSelectionCols = `
	id::text, user_subject, user_name, user_email,
	program_slug, program_title, cohort_id::text, cohort_label,
	status, notes, rejection_reason,
	COALESCE(document_status, 'not_required'), COALESCE(document_url, ''), COALESCE(document_filename, ''), COALESCE(document_notes, ''),
	substance_score, substance_passed, COALESCE(substance_notes, ''), waitlist_position,
	applied_at, confirmed_at, confirmed_by, created_at, updated_at, override_reason, sync_state
`

func scanEnrollmentRow(sc interface{ Scan(...any) error }) (*enrollment.Enrollment, error) {
	var e enrollment.Enrollment
	var cohortID, notes, rejectionReason, confirmedBy sql.NullString
	var confirmedAt sql.NullTime
	var substanceScore sql.NullFloat64
	var substancePassed sql.NullBool
	var waitlistPos sql.NullInt64

	err := sc.Scan(
		&e.ID, &e.UserSubject, &e.UserName, &e.UserEmail,
		&e.ProgramSlug, &e.ProgramTitle, &cohortID, &e.CohortLabel,
		&e.Status, &notes, &rejectionReason,
		&e.DocumentStatus, &e.DocumentURL, &e.DocumentFilename, &e.DocumentNotes,
		&substanceScore, &substancePassed, &e.SubstanceNotes, &waitlistPos,
		&e.AppliedAt, &confirmedAt, &confirmedBy, &e.CreatedAt, &e.UpdatedAt, &e.OverrideReason, &e.SyncState,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, enrollment.ErrNotFound
		}
		return nil, err
	}
	if cohortID.Valid {
		v := cohortID.String
		e.CohortID = &v
	}
	if notes.Valid {
		e.Notes = notes.String
	}
	if rejectionReason.Valid {
		e.RejectionReason = rejectionReason.String
	}
	if confirmedAt.Valid {
		e.ConfirmedAt = &confirmedAt.Time
	}
	if confirmedBy.Valid {
		e.ConfirmedBy = confirmedBy.String
	}
	if substanceScore.Valid {
		v := substanceScore.Float64
		e.SubstanceScore = &v
	}
	if substancePassed.Valid {
		v := substancePassed.Bool
		e.SubstancePassed = &v
	}
	if waitlistPos.Valid {
		v := int(waitlistPos.Int64)
		e.WaitlistPosition = &v
	}
	return &e, nil
}

func (r *EnrollmentRepository) CreateWaitlisted(ctx context.Context, e *enrollment.Enrollment, maxWaitlist int) (*enrollment.Enrollment, error) {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	if e.CohortID == nil || *e.CohortID == "" {
		return nil, enrollment.ErrCohortNotFound
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, e.UserSubject+"/"+e.ProgramSlug); err != nil {
		return nil, err
	}
	if _, err := lockEnrollmentCohort(ctx, tx, *e.CohortID, e.ProgramSlug, false); err != nil {
		return nil, err
	}
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM training_program_enrollments WHERE user_subject=$1 AND program_slug=$2 AND status IN ('pending','document_review','substance_test','waitlisted','confirmed'))`, e.UserSubject, e.ProgramSlug).Scan(&exists); err != nil {
		return nil, err
	}
	if exists {
		return nil, enrollment.ErrAlreadyApplied
	}
	var currentWaitlist int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM training_program_enrollments WHERE cohort_id=$1::uuid AND status='waitlisted'`, *e.CohortID).Scan(&currentWaitlist); err != nil {
		return nil, err
	}
	if maxWaitlist > 0 && currentWaitlist >= maxWaitlist {
		return nil, enrollment.ErrCohortFull
	}
	pos := currentWaitlist + 1
	e.Status = enrollment.StatusWaitlisted
	e.WaitlistPosition = &pos
	docStatus := e.DocumentStatus
	if docStatus == "" {
		docStatus = "not_required"
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO training_program_enrollments (
			id, user_subject, user_name, user_email,
			program_slug, program_title, cohort_id, cohort_label,
			status, notes, document_status, waitlist_position,
			applied_at, created_at, updated_at, override_reason
		) VALUES (
			$1::uuid, $2, $3, $4,
			$5, $6, $7::uuid, $8,
			'waitlisted', $9, $10, $11,
			$12, $13, $14, $15
		)
	`, e.ID, e.UserSubject, e.UserName, e.UserEmail, e.ProgramSlug, e.ProgramTitle, *e.CohortID, e.CohortLabel, e.Notes, docStatus, pos, e.AppliedAt, e.CreatedAt, e.UpdatedAt, e.OverrideReason)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, e.ID)
}

func (r *EnrollmentRepository) SubmitDocument(ctx context.Context, userSubject, programSlug, docURL, filename, notes string) (*enrollment.Enrollment, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE training_program_enrollments
		SET document_status = 'submitted',
		    document_url = $1,
		    document_filename = $2,
		    document_notes = $3,
		    updated_at = NOW()
		WHERE id = (
			SELECT id FROM training_program_enrollments
			WHERE user_subject = $4 AND program_slug = $5 AND status IN ('pending', 'document_review', 'waitlisted')
			ORDER BY applied_at DESC LIMIT 1
		)
		RETURNING `+enrollmentSelectionCols,
		docURL, filename, notes, userSubject, programSlug,
	)
	return scanEnrollmentRow(row)
}

func (r *EnrollmentRepository) VerifyDocument(ctx context.Context, id, decision, notes string) (*enrollment.Enrollment, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, enrollment.ErrNotFound
	}
	row := r.db.QueryRowContext(ctx, `
		UPDATE training_program_enrollments
		SET document_status = $1,
		    document_notes = $2,
		    updated_at = NOW()
		WHERE id = $3::uuid
		RETURNING `+enrollmentSelectionCols,
		decision, notes, id,
	)
	return scanEnrollmentRow(row)
}

func (r *EnrollmentRepository) RecordSubstanceTest(ctx context.Context, id string, score float64, passed bool, notes string) (*enrollment.Enrollment, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, enrollment.ErrNotFound
	}
	row := r.db.QueryRowContext(ctx, `
		UPDATE training_program_enrollments
		SET substance_score = $1,
		    substance_passed = $2,
		    substance_notes = $3,
		    updated_at = NOW()
		WHERE id = $4::uuid
		RETURNING `+enrollmentSelectionCols,
		score, passed, notes, id,
	)
	return scanEnrollmentRow(row)
}

func (r *EnrollmentRepository) PromoteWaitlist(ctx context.Context, id string) (*enrollment.Enrollment, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, enrollment.ErrNotFound
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var cohortID sql.NullString
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT cohort_id::text, status FROM training_program_enrollments WHERE id=$1::uuid FOR UPDATE`, id).Scan(&cohortID, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, enrollment.ErrNotFound
		}
		return nil, err
	}
	if status != string(enrollment.StatusWaitlisted) {
		return nil, enrollment.ErrInvalidStatus
	}
	if cohortID.Valid && cohortID.String != "" {
		var capVal int
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(capacity, 50) FROM training_program_cohorts WHERE id=$1::uuid FOR UPDATE`, cohortID.String).Scan(&capVal); err != nil {
			return nil, err
		}
		var occupied int
		if err := tx.QueryRowContext(ctx, occupiedSeatsSQL, cohortID.String).Scan(&occupied); err != nil {
			return nil, err
		}
		if capVal > 0 && occupied >= capVal {
			return nil, enrollment.ErrCohortFull
		}
	}
	promoted, err := scanEnrollmentRow(tx.QueryRowContext(ctx, `
		UPDATE training_program_enrollments
		SET status = 'pending',
		    waitlist_position = NULL,
		    waitlist_offered_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1::uuid
		RETURNING `+enrollmentSelectionCols, id))
	if err != nil {
		return nil, err
	}
	if cohortID.Valid && cohortID.String != "" {
		_, _ = tx.ExecContext(ctx, `
			WITH ordered AS (
				SELECT id, ROW_NUMBER() OVER (ORDER BY waitlist_position ASC NULLS LAST, applied_at ASC) AS rn
				FROM training_program_enrollments
				WHERE cohort_id = $1::uuid AND status = 'waitlisted'
			)
			UPDATE training_program_enrollments e
			SET waitlist_position = ordered.rn
			FROM ordered
			WHERE e.id = ordered.id
		`, cohortID.String)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return promoted, nil
}

func (r *EnrollmentRepository) PromoteNextWaitlistForCohort(ctx context.Context, cohortID string) (*enrollment.Enrollment, error) {
	var nextID string
	err := r.db.QueryRowContext(ctx, `
		SELECT id::text FROM training_program_enrollments
		WHERE cohort_id = $1::uuid AND status = 'waitlisted'
		ORDER BY waitlist_position ASC NULLS LAST, applied_at ASC
		LIMIT 1
	`, cohortID).Scan(&nextID)
	if err != nil {
		return nil, err
	}
	return r.PromoteWaitlist(ctx, nextID)
}
