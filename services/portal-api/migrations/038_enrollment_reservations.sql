-- Additive: seats remain reserved after uncertain Moodle failures until retry.
ALTER TABLE training_program_enrollments
    ADD COLUMN IF NOT EXISTS override_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS sync_state VARCHAR(20) NOT NULL DEFAULT 'not_started';

UPDATE training_program_enrollments SET sync_state='synced'
WHERE status='confirmed' AND sync_state='not_started';

CREATE TABLE IF NOT EXISTS training_enrollment_reservations (
    enrollment_id UUID PRIMARY KEY REFERENCES training_program_enrollments(id) ON DELETE CASCADE,
    cohort_id UUID NOT NULL REFERENCES training_program_cohorts(id),
    attempt_id UUID NOT NULL,
    lease_until TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_training_reservations_cohort ON training_enrollment_reservations(cohort_id);

-- Existing statuses are preserved; absence is explicit and never completion.
ALTER TABLE webinar_registrations DROP CONSTRAINT chk_registration_status;
ALTER TABLE webinar_registrations ADD CONSTRAINT chk_registration_status
 CHECK(status IN ('registered','attended','absent','cancelled'));
