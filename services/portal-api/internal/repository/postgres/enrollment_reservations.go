package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"teman-belajar-api/internal/domain/enrollment"
)

// A cohort row is the serialization point for seat allocation. No transaction
// remains open while Moodle is called. A failed/uncertain sync retains its seat.
func lockEnrollmentCohort(ctx context.Context, tx *sql.Tx, cohortID, slug string, override bool) (int, error) {
	// Match training editor lock order: program, cohort, enrollment.
	var programID string
	if err := tx.QueryRowContext(ctx, `SELECT id::text FROM training_programs WHERE slug=$1 FOR SHARE`, slug).Scan(&programID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, enrollment.ErrProgramNotFound
		}
		return 0, err
	}
	var capacity int
	var status, programStatus string
	var opens, closes, ends, published sql.NullTime
	err := tx.QueryRowContext(ctx, `SELECT c.capacity,c.status,c.enrollment_opens_at,c.enrollment_closes_at,c.ends_at,p.status,p.published_at
 FROM training_program_cohorts c JOIN training_programs p ON p.id=c.program_id
 WHERE c.id=$1::uuid AND p.slug=$2 FOR UPDATE OF c FOR SHARE OF p`, cohortID, slug).Scan(&capacity, &status, &opens, &closes, &ends, &programStatus, &published)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, enrollment.ErrCohortNotFound
	}
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC()
	if programStatus != "published" || !published.Valid || published.Time.After(now) {
		return 0, enrollment.ErrProgramNotFound
	}
	if status != "scheduled" || (ends.Valid && !now.Before(ends.Time)) {
		return 0, enrollment.ErrRegistrationClosed
	}
	if !override && ((opens.Valid && now.Before(opens.Time)) || (closes.Valid && !now.Before(closes.Time))) {
		return 0, enrollment.ErrRegistrationClosed
	}
	return capacity, nil
}

const occupiedSeatsSQL = `SELECT count(*) FROM training_program_enrollments e
 WHERE e.cohort_id=$1::uuid AND (e.status='confirmed' OR EXISTS
 (SELECT 1 FROM training_enrollment_reservations r WHERE r.enrollment_id=e.id))`

func (r *EnrollmentRepository) RecordManualOverride(ctx context.Context, id, reason, actor string) error {
	result, err := r.db.ExecContext(ctx, `UPDATE training_program_enrollments e
 SET override_reason=$2,confirmed_by=$3,updated_at=NOW()
 WHERE e.id=$1 AND e.status='pending' AND e.override_reason=''
 AND NOT EXISTS(SELECT 1 FROM training_enrollment_reservations r WHERE r.enrollment_id=e.id)`, id, reason, actor)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return enrollment.ErrSyncBusy
	}
	return nil
}

func (r *EnrollmentRepository) CountOccupiedByCohort(ctx context.Context, id string) (int, error) {
	var count int
	if _, err := uuid.Parse(id); err != nil {
		return 0, enrollment.ErrCohortNotFound
	}
	err := r.db.QueryRowContext(ctx, occupiedSeatsSQL, id).Scan(&count)
	return count, err
}

func (r *EnrollmentRepository) Reserve(ctx context.Context, id, actor string) (string, error) {
	e, err := r.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	if e.CohortID == nil {
		return "", enrollment.ErrCohortNotFound
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	capacity, err := lockEnrollmentCohort(ctx, tx, *e.CohortID, e.ProgramSlug, e.OverrideReason != "" || e.SyncState == "retry_required" || e.SyncState == "in_progress")
	if err != nil {
		return "", err
	}
	var status string
	if err = tx.QueryRowContext(ctx, `SELECT status FROM training_program_enrollments WHERE id=$1 FOR UPDATE`, id).Scan(&status); err != nil {
		return "", err
	}
	if status == "confirmed" {
		return "", nil
	}
	if status != "pending" {
		return "", enrollment.ErrInvalidStatus
	}
	var lease time.Time
	err = tx.QueryRowContext(ctx, `SELECT lease_until FROM training_enrollment_reservations WHERE enrollment_id=$1`, id).Scan(&lease)
	if err == nil && lease.After(time.Now()) {
		return "", enrollment.ErrSyncBusy
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if errors.Is(err, sql.ErrNoRows) {
		var count int
		if err = tx.QueryRowContext(ctx, occupiedSeatsSQL, *e.CohortID).Scan(&count); err != nil {
			return "", err
		}
		if count >= capacity {
			return "", enrollment.ErrCohortFull
		}
	}
	attempt := uuid.NewString()
	_, err = tx.ExecContext(ctx, `INSERT INTO training_enrollment_reservations(enrollment_id,cohort_id,attempt_id,lease_until)
 VALUES($1,$2,$3,NOW()+INTERVAL '90 seconds') ON CONFLICT(enrollment_id) DO UPDATE
 SET attempt_id=EXCLUDED.attempt_id,lease_until=EXCLUDED.lease_until,updated_at=NOW()`, id, *e.CohortID, attempt)
	if err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE training_program_enrollments SET sync_state='in_progress',confirmed_by=$2,updated_at=NOW() WHERE id=$1`, id, actor); err != nil {
		return "", err
	}
	return attempt, tx.Commit()
}

func (r *EnrollmentRepository) FinishSync(ctx context.Context, id, attempt, actor string, success bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Reservation ownership prevents an expired worker from finalizing a newer retry.
	var stored string
	err = tx.QueryRowContext(ctx, `SELECT r.attempt_id::text FROM training_enrollment_reservations r
 JOIN training_program_enrollments e ON e.id=r.enrollment_id WHERE r.enrollment_id=$1 AND e.status='pending' FOR UPDATE OF e,r`, id).Scan(&stored)
	if err != nil {
		return err
	}
	if stored != attempt {
		return enrollment.ErrSyncBusy
	}
	if success {
		_, err = tx.ExecContext(ctx, `UPDATE training_program_enrollments SET status='confirmed',sync_state='synced',confirmed_at=NOW(),confirmed_by=$2,updated_at=NOW() WHERE id=$1`, id, actor)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM training_enrollment_reservations WHERE enrollment_id=$1 AND attempt_id=$2`, id, attempt)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE training_program_enrollments SET sync_state='retry_required',updated_at=NOW() WHERE id=$1`, id)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE training_enrollment_reservations SET lease_until=NOW(),updated_at=NOW() WHERE enrollment_id=$1`, id)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func prepareEnrollmentCreate(ctx context.Context, tx *sql.Tx, e *enrollment.Enrollment) error {
	if e.Status != enrollment.StatusPending || e.CohortID == nil {
		return enrollment.ErrInvalidStatus
	}
	// Serializes duplicate applications across different cohorts without a new
	// uniqueness constraint over historical rejected/cancelled applications.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, e.UserSubject+"/"+e.ProgramSlug); err != nil {
		return err
	}
	capacity, err := lockEnrollmentCohort(ctx, tx, *e.CohortID, e.ProgramSlug, strings.TrimSpace(e.OverrideReason) != "")
	if err != nil {
		return err
	}
	var exists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM training_program_enrollments WHERE user_subject=$1 AND program_slug=$2 AND status IN ('pending','confirmed'))`, e.UserSubject, e.ProgramSlug).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return enrollment.ErrAlreadyApplied
	}
	var occupied int
	if err = tx.QueryRowContext(ctx, occupiedSeatsSQL, *e.CohortID).Scan(&occupied); err != nil {
		return err
	}
	if occupied >= capacity {
		return enrollment.ErrCohortFull
	}
	return nil
}
