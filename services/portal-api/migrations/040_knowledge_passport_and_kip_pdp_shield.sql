-- Gelombang 1 Blueprint Pemerintah Digital (ADR-022)
-- Knowledge Passport (PerBRIN 2/2024 & UU KIP) + KIP/PDP Pre-Publish Shield (UU 27/2022)

CREATE TABLE IF NOT EXISTS knowledge_passports (
    article_id UUID PRIMARY KEY REFERENCES knowledge_articles(id) ON DELETE CASCADE,
    knowledge_kind VARCHAR(32) NOT NULL DEFAULT 'explicit'
        CHECK (knowledge_kind IN ('explicit', 'tacit')),
    spbe_domain VARCHAR(120) NOT NULL DEFAULT 'Manajemen Pengetahuan SPBE',
    owner_opd_code VARCHAR(64) NOT NULL DEFAULT '',
    owner_opd_name VARCHAR(180) NOT NULL DEFAULT 'Tim Kurasi & Walidata Pengetahuan',
    kip_classification VARCHAR(32) NOT NULL DEFAULT 'public'
        CHECK (kip_classification IN ('public', 'internal', 'restricted')),
    validity_status VARCHAR(32) NOT NULL DEFAULT 'active'
        CHECK (validity_status IN ('active', 'review_due', 'superseded')),
    review_cycle_months SMALLINT NOT NULL DEFAULT 12
        CHECK (review_cycle_months IN (6, 12, 24)),
    review_due_at TIMESTAMPTZ NULL,
    tldr_summary TEXT NOT NULL DEFAULT '',
    tldr_points JSONB NOT NULL DEFAULT '[]'::jsonb,
    last_verified_at TIMESTAMPTZ NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by VARCHAR(255) NULL
);

CREATE INDEX IF NOT EXISTS idx_knowledge_passports_kip
    ON knowledge_passports (kip_classification);

CREATE INDEX IF NOT EXISTS idx_knowledge_passports_review_due
    ON knowledge_passports (review_due_at)
    WHERE review_due_at IS NOT NULL;

CREATE TABLE IF NOT EXISTS prepublish_compliance_checks (
    id UUID PRIMARY KEY,
    entity_type VARCHAR(48) NOT NULL DEFAULT 'knowledge',
    entity_id UUID NOT NULL,
    revision_no INTEGER NOT NULL DEFAULT 1,
    kip_classification VARCHAR(32) NOT NULL
        CHECK (kip_classification IN ('public', 'internal', 'restricted')),
    findings_count INTEGER NOT NULL DEFAULT 0,
    blocking_count INTEGER NOT NULL DEFAULT 0,
    -- Stores only finding categories, counts, and masked samples (never raw PII).
    findings_summary_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    decision VARCHAR(32) NOT NULL
        CHECK (decision IN ('passed', 'warned', 'blocked', 'non_public_exempt')),
    actor_user_id VARCHAR(255) NULL,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_prepublish_checks_entity
    ON prepublish_compliance_checks (entity_type, entity_id, checked_at DESC);
