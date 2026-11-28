-- 041_create_asn_jp_tracking.sql
-- Target & Pelacakan JP Tahunan ASN (UU 20/2023, PP 11/2017 jo. PP 17/2020, PP 49/2018, PerLAN 10/2018 & 6/2023)
-- 100% forward-only, zero changes to Keycloak / Identity Boundary.

ALTER TABLE training_programs
    ADD COLUMN IF NOT EXISTS jp_credits NUMERIC(5,2) NOT NULL DEFAULT 8.00,
    ADD COLUMN IF NOT EXISTS jp_channel VARCHAR(24) NOT NULL DEFAULT 'klasikal';

ALTER TABLE webinars
    ADD COLUMN IF NOT EXISTS jp_credits NUMERIC(5,2) NOT NULL DEFAULT 2.00;

ALTER TABLE learning_paths
    ADD COLUMN IF NOT EXISTS jp_credits NUMERIC(5,2) NOT NULL DEFAULT 4.00,
    ADD COLUMN IF NOT EXISTS jp_mode VARCHAR(32) NOT NULL DEFAULT 'additive_non_moodle';

ALTER TABLE microlearning_items
    ADD COLUMN IF NOT EXISTS jp_credits NUMERIC(5,2) NULL;

CREATE TABLE IF NOT EXISTS jp_annual_policies (
    jp_year INT PRIMARY KEY,
    pns_target_jp NUMERIC(5,2) NOT NULL DEFAULT 20.00 CHECK (pns_target_jp >= 0),
    pppk_target_jp NUMERIC(5,2) NOT NULL DEFAULT 24.00 CHECK (pppk_target_jp >= 0),
    pppk_mode VARCHAR(16) NOT NULL DEFAULT 'target' CHECK (pppk_mode IN ('target', 'cap')),
    non_asn_target_jp NUMERIC(5,2) NOT NULL DEFAULT 0.00 CHECK (non_asn_target_jp >= 0),
    self_learning_cap_jp NUMERIC(5,2) NOT NULL DEFAULT 4.00 CHECK (self_learning_cap_jp >= 0),
    kms_contribution_cap_jp NUMERIC(5,2) NOT NULL DEFAULT 6.00 CHECK (kms_contribution_cap_jp >= 0),
    kms_article_jp NUMERIC(5,2) NOT NULL DEFAULT 2.00 CHECK (kms_article_jp >= 0),
    claim_deadline_at TIMESTAMPTZ NOT NULL DEFAULT '2027-01-15T16:59:59Z',
    is_locked BOOLEAN NOT NULL DEFAULT FALSE,
    updated_by VARCHAR(255) NOT NULL DEFAULT 'system',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO jp_annual_policies (
    jp_year, pns_target_jp, pppk_target_jp, pppk_mode, non_asn_target_jp,
    self_learning_cap_jp, kms_contribution_cap_jp, kms_article_jp, claim_deadline_at, updated_by
) VALUES (
    2026, 20.00, 24.00, 'target', 0.00,
    4.00, 6.00, 2.00, '2027-01-15T16:59:59Z', 'system'
) ON CONFLICT (jp_year) DO NOTHING;

CREATE TABLE IF NOT EXISTS learner_competency_profiles (
    user_subject VARCHAR(255) PRIMARY KEY,
    display_name VARCHAR(255) NOT NULL DEFAULT '',
    username VARCHAR(120) NOT NULL DEFAULT '',
    email VARCHAR(255) NOT NULL DEFAULT '',
    asn_category VARCHAR(24) NOT NULL DEFAULT 'pns' CHECK (asn_category IN ('pns', 'pppk', 'non_asn')),
    nip_masked VARCHAR(32) NOT NULL DEFAULT '',
    opd_code VARCHAR(64) NOT NULL DEFAULT '',
    opd_name VARCHAR(180) NOT NULL DEFAULT 'Belum Ditetapkan',
    job_title VARCHAR(180) NOT NULL DEFAULT '',
    exemption_status VARCHAR(24) NOT NULL DEFAULT 'active' CHECK (exemption_status IN ('active', 'prorated', 'exempt')),
    exemption_reason TEXT NOT NULL DEFAULT '',
    custom_target_jp NUMERIC(5,2) NULL CHECK (custom_target_jp IS NULL OR custom_target_jp >= 0),
    profile_verified_by VARCHAR(255) NOT NULL DEFAULT '',
    profile_verified_at TIMESTAMPTZ NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_learner_comp_profiles_opd
    ON learner_competency_profiles (opd_code, asn_category);

CREATE TABLE IF NOT EXISTS jp_ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_subject VARCHAR(255) NOT NULL,
    jp_year INT NOT NULL,
    source_type VARCHAR(32) NOT NULL
        CHECK (source_type IN ('moodle_course', 'training_program', 'webinar', 'learning_path', 'microlearning', 'kms_article', 'external_claim')),
    source_ref_id VARCHAR(255) NOT NULL,
    title VARCHAR(300) NOT NULL,
    organizer VARCHAR(200) NOT NULL DEFAULT 'Teman Belajar',
    channel VARCHAR(24) NOT NULL DEFAULT 'nonklasikal' CHECK (channel IN ('klasikal', 'nonklasikal')),
    raw_jp NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (raw_jp >= 0),
    credited_jp NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (credited_jp >= 0),
    cap_note TEXT NOT NULL DEFAULT '',
    status VARCHAR(24) NOT NULL DEFAULT 'verified' CHECK (status IN ('verified', 'revoked')),
    certificate_code VARCHAR(120) NOT NULL DEFAULT '',
    evidence_url TEXT NOT NULL DEFAULT '',
    completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_reason TEXT NOT NULL DEFAULT '',
    revoked_by VARCHAR(255) NOT NULL DEFAULT '',
    CONSTRAINT uq_jp_ledger_idempotency UNIQUE (user_subject, source_type, source_ref_id, jp_year)
);

CREATE INDEX IF NOT EXISTS idx_jp_ledger_user_year
    ON jp_ledger_entries (user_subject, jp_year, status, completed_at DESC);

CREATE INDEX IF NOT EXISTS idx_jp_ledger_year_status
    ON jp_ledger_entries (jp_year, status);

CREATE TABLE IF NOT EXISTS jp_external_claims (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_subject VARCHAR(255) NOT NULL,
    display_name VARCHAR(255) NOT NULL DEFAULT '',
    opd_name VARCHAR(180) NOT NULL DEFAULT '',
    jp_year INT NOT NULL,
    title VARCHAR(300) NOT NULL,
    organizer VARCHAR(200) NOT NULL,
    channel VARCHAR(24) NOT NULL DEFAULT 'nonklasikal' CHECK (channel IN ('klasikal', 'nonklasikal')),
    activity_type VARCHAR(64) NOT NULL DEFAULT 'pelatihan_eksternal',
    completed_at TIMESTAMPTZ NOT NULL,
    requested_jp NUMERIC(5,2) NOT NULL CHECK (requested_jp > 0 AND requested_jp <= 200),
    approved_jp NUMERIC(5,2) NULL CHECK (approved_jp IS NULL OR (approved_jp >= 0 AND approved_jp <= 200)),
    certificate_number VARCHAR(120) NOT NULL DEFAULT '',
    evidence_media_id UUID NULL REFERENCES media_assets(id) ON DELETE SET NULL,
    evidence_url TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    status VARCHAR(24) NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'approved', 'rejected')),
    reviewer_subject VARCHAR(255) NOT NULL DEFAULT '',
    review_note TEXT NOT NULL DEFAULT '',
    reviewed_at TIMESTAMPTZ NULL,
    ledger_entry_id UUID NULL REFERENCES jp_ledger_entries(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_jp_claims_user_year
    ON jp_external_claims (user_subject, jp_year, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_jp_claims_status
    ON jp_external_claims (status, created_at DESC);
