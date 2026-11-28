-- 033_add_cohort_capacity.sql
-- Add capacity to training_program_cohorts and index confirmed enrollments

ALTER TABLE training_program_cohorts
ADD COLUMN IF NOT EXISTS capacity INTEGER NOT NULL DEFAULT 50;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'training_program_cohorts_capacity_check'
    ) THEN
        ALTER TABLE training_program_cohorts
        ADD CONSTRAINT training_program_cohorts_capacity_check CHECK (capacity > 0);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_tp_enrollments_cohort_confirmed
    ON training_program_enrollments (cohort_id, status)
    WHERE status = 'confirmed';
