-- 044_selection_antiskip_survey_mentors.sql
-- Fase C:
-- 1. Alur Seleksi Lengkap (Verifikasi Berkas, Tes Substansi, Kuota & Booking Waiting List)
-- 2. Anti-Skip Materi & Video (Server-Side Watch-Time Verification)
-- 3. Survei Digital Pascapelatihan + Master Mentor + Semua Riwayat Feedback Mentor

-- 1. Perluasan konfigurasi gelombang (batch) untuk tahap seleksi & waiting list
ALTER TABLE training_program_cohorts
    ADD COLUMN IF NOT EXISTS requires_documents BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS required_document_note TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS requires_substance_test BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS substance_test_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS substance_passing_score NUMERIC(5,2) NOT NULL DEFAULT 70.00,
    ADD COLUMN IF NOT EXISTS waitlist_capacity INT NOT NULL DEFAULT 20;

-- Perluasan status & kolom seleksi pada pendaftaran peserta
ALTER TABLE training_program_enrollments
    DROP CONSTRAINT IF EXISTS chk_enrollment_status;

ALTER TABLE training_program_enrollments
    ADD CONSTRAINT chk_enrollment_status
    CHECK (status IN ('pending', 'document_review', 'substance_test', 'waitlisted', 'confirmed', 'rejected', 'cancelled'));

ALTER TABLE training_program_enrollments
    ADD COLUMN IF NOT EXISTS document_status VARCHAR(24) NOT NULL DEFAULT 'not_required',
    ADD COLUMN IF NOT EXISTS document_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS document_filename VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS document_notes TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS substance_score NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS substance_passed BOOLEAN,
    ADD COLUMN IF NOT EXISTS substance_notes TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS waitlist_position INT,
    ADD COLUMN IF NOT EXISTS waitlist_offered_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS waitlist_expires_at TIMESTAMPTZ;

ALTER TABLE training_program_enrollments
    DROP CONSTRAINT IF EXISTS chk_enrollment_document_status;

ALTER TABLE training_program_enrollments
    ADD CONSTRAINT chk_enrollment_document_status
    CHECK (document_status IN ('not_required', 'pending_upload', 'submitted', 'verified', 'revision_needed', 'rejected'));

CREATE INDEX IF NOT EXISTS idx_tp_enrollments_waitlist
    ON training_program_enrollments (cohort_id, waitlist_position ASC)
    WHERE status = 'waitlisted';

-- 2. Anti-Skip Materi & Video (pelacakan durasi tonton terverifikasi server-side)
CREATE TABLE IF NOT EXISTS media_watch_progress (
    user_subject VARCHAR(255) NOT NULL,
    target_type VARCHAR(32) NOT NULL CHECK (target_type IN ('microlearning', 'gallery_video')),
    target_id VARCHAR(120) NOT NULL,
    max_verified_second DOUBLE PRECISION NOT NULL DEFAULT 0,
    duration_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
    verified_ratio DOUBLE PRECISION NOT NULL DEFAULT 0,
    last_heartbeat_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_subject, target_type, target_id)
);

CREATE INDEX IF NOT EXISTS idx_media_watch_user
    ON media_watch_progress (user_subject, updated_at DESC);

-- 3. Master Mentor, Penugasan Program, Survei Pascapelatihan & Riwayat Feedback Mentor
CREATE TABLE IF NOT EXISTS mentors (
    id UUID PRIMARY KEY,
    full_name VARCHAR(160) NOT NULL,
    title_role VARCHAR(160) NOT NULL DEFAULT '',
    organization VARCHAR(160) NOT NULL DEFAULT '',
    expertise TEXT NOT NULL DEFAULT '',
    bio TEXT NOT NULL DEFAULT '',
    email VARCHAR(200) NOT NULL DEFAULT '',
    status VARCHAR(24) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS training_program_mentors (
    program_slug VARCHAR(160) NOT NULL,
    mentor_id UUID NOT NULL REFERENCES mentors(id) ON DELETE CASCADE,
    role_label VARCHAR(80) NOT NULL DEFAULT 'Mentor Utama',
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (program_slug, mentor_id)
);

CREATE TABLE IF NOT EXISTS post_training_surveys (
    id UUID PRIMARY KEY,
    program_slug VARCHAR(160) NOT NULL,
    program_title VARCHAR(200) NOT NULL DEFAULT '',
    user_subject VARCHAR(255) NOT NULL,
    user_name VARCHAR(200) NOT NULL DEFAULT '',
    material_score SMALLINT NOT NULL CHECK (material_score BETWEEN 1 AND 5),
    delivery_score SMALLINT NOT NULL CHECK (delivery_score BETWEEN 1 AND 5),
    facility_score SMALLINT NOT NULL CHECK (facility_score BETWEEN 1 AND 5),
    impact_score SMALLINT NOT NULL CHECK (impact_score BETWEEN 1 AND 5),
    nps_score SMALLINT NOT NULL DEFAULT 9 CHECK (nps_score BETWEEN 0 AND 10),
    comments TEXT NOT NULL DEFAULT '',
    suggestions TEXT NOT NULL DEFAULT '',
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_post_training_surveys_program_user UNIQUE (program_slug, user_subject)
);

CREATE INDEX IF NOT EXISTS idx_post_training_surveys_program
    ON post_training_surveys (program_slug, submitted_at DESC);

CREATE TABLE IF NOT EXISTS mentor_feedbacks (
    id UUID PRIMARY KEY,
    mentor_id UUID NOT NULL REFERENCES mentors(id) ON DELETE CASCADE,
    program_slug VARCHAR(160) NOT NULL,
    program_title VARCHAR(200) NOT NULL DEFAULT '',
    user_subject VARCHAR(255) NOT NULL,
    user_name VARCHAR(200) NOT NULL DEFAULT '',
    mastery_score SMALLINT NOT NULL CHECK (mastery_score BETWEEN 1 AND 5),
    communication_score SMALLINT NOT NULL CHECK (communication_score BETWEEN 1 AND 5),
    responsiveness_score SMALLINT NOT NULL CHECK (responsiveness_score BETWEEN 1 AND 5),
    overall_rating SMALLINT NOT NULL CHECK (overall_rating BETWEEN 1 AND 5),
    feedback_text TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_mentor_feedbacks_mentor_program_user UNIQUE (mentor_id, program_slug, user_subject)
);

CREATE INDEX IF NOT EXISTS idx_mentor_feedbacks_mentor_time
    ON mentor_feedbacks (mentor_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_mentor_feedbacks_program_time
    ON mentor_feedbacks (program_slug, created_at DESC);

-- Seed 2 mentor contoh secara idempoten & tautkan ke program pelatihan terbit yang ada
INSERT INTO mentors (id, full_name, title_role, organization, expertise, bio, email, status)
VALUES
    ('6c800000-0000-4000-8000-000000000001', 'Dr. Rahmat Hidayat, M.Kom.', 'Widyaiswara & Arsitek SPBE', 'Diskominfo Kota Depok', 'Arsitektur SPBE, Audit Infrastruktur, Tata Kelola Digital', 'Praktisi dan fasilitator transformasi pemerintah digital serta manajemen pengetahuan instansi.', 'rahmat.mentor@temanbelajar.local', 'active'),
    ('6c800000-0000-4000-8000-000000000002', 'Nadia Kusuma, S.T., M.T.', 'Praktisi Keamanan Siber & Jaringan', 'Tim CSIRT & Infrastruktur Digital', 'Jaringan Komputer, MikroTik, Keamanan Informasi, UU PDP', 'Mentor teknis jaringan enterprise, ketahanan siber, dan kepatuhan pelindungan data pribadi.', 'nadia.mentor@temanbelajar.local', 'active')
ON CONFLICT (id) DO NOTHING;

INSERT INTO training_program_mentors (program_slug, mentor_id, role_label)
SELECT slug,
       CASE
           WHEN slug ILIKE '%mikrotik%' OR slug ILIKE '%keamanan%' OR slug ILIKE '%jaringan%' THEN '6c800000-0000-4000-8000-000000000002'::uuid
           ELSE '6c800000-0000-4000-8000-000000000001'::uuid
       END,
       'Mentor Utama'
FROM training_programs
WHERE status = 'published'
ON CONFLICT DO NOTHING;
