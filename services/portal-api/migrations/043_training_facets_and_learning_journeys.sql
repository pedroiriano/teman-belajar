-- 043_training_facets_and_learning_journeys.sql
-- Fase B:
-- 1. Atribut 7 dimensi filter pelatihan (Akademi, Penyelenggara, Tahun, Lokasi, Metode, Prasyarat)
-- 2. Entitas Learning Journey (gabungan beberapa Learning Path berjenjang)

ALTER TABLE training_programs
    ADD COLUMN IF NOT EXISTS academy_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS organizer_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS program_year INT NOT NULL DEFAULT 2026,
    ADD COLUMN IF NOT EXISTS location_name VARCHAR(160) NOT NULL DEFAULT 'Daring',
    ADD COLUMN IF NOT EXISTS delivery_mode VARCHAR(24) NOT NULL DEFAULT 'online',
    ADD COLUMN IF NOT EXISTS prerequisite_program_slugs TEXT[] NOT NULL DEFAULT ARRAY[]::text[];

ALTER TABLE training_programs
    DROP CONSTRAINT IF EXISTS training_programs_delivery_mode_check;

ALTER TABLE training_programs
    ADD CONSTRAINT training_programs_delivery_mode_check
    CHECK (delivery_mode IN ('online', 'offline', 'hybrid'));

ALTER TABLE training_programs
    DROP CONSTRAINT IF EXISTS training_programs_program_year_check;

ALTER TABLE training_programs
    ADD CONSTRAINT training_programs_program_year_check
    CHECK (program_year BETWEEN 2000 AND 2100);

-- Backfill atribut awal yang bermakna bagi data pelatihan eksisting agar filter 7 dimensi langsung hidup
UPDATE training_programs
SET
    academy_name = CASE
        WHEN academy_name <> '' THEN academy_name
        WHEN category ILIKE '%keamanan%' OR title ILIKE '%keamanan%' OR title ILIKE '%pdp%' THEN 'Akademi Keamanan Siber & Privasi'
        WHEN category ILIKE '%data%' OR title ILIKE '%data%' OR title ILIKE '%analitik%' THEN 'Akademi Data & Kecerdasan Digital'
        WHEN category ILIKE '%manajemen%' OR title ILIKE '%pengetahuan%' OR title ILIKE '%kms%' THEN 'Akademi Manajemen Pengetahuan'
        ELSE 'Akademi Pemerintahan Digital (SPBE)'
    END,
    organizer_name = CASE
        WHEN organizer_name <> '' THEN organizer_name
        WHEN level = 'Mahir' THEN 'Diskominfo Kota Depok & LAN RI'
        WHEN level = 'Pemula' THEN 'BKPSDM & Diskominfo Kota Depok'
        ELSE 'Diskominfo Kota Depok'
    END,
    program_year = CASE
        WHEN program_year IS NULL OR program_year < 2000 THEN COALESCE(EXTRACT(YEAR FROM published_at)::INT, EXTRACT(YEAR FROM created_at)::INT, 2026)
        ELSE program_year
    END,
    location_name = CASE
        WHEN location_name <> '' AND location_name <> 'Daring' THEN location_name
        WHEN level = 'Mahir' THEN 'Balai Kota Depok & Daring'
        ELSE 'Daring / Nasional'
    END,
    delivery_mode = CASE
        WHEN delivery_mode IN ('offline', 'hybrid') THEN delivery_mode
        WHEN level = 'Mahir' THEN 'hybrid'
        ELSE 'online'
    END
WHERE academy_name = '' OR organizer_name = '';

CREATE INDEX IF NOT EXISTS idx_training_programs_facets
    ON training_programs (status, academy_name, organizer_name, program_year, delivery_mode);

-- Tabel Learning Journeys (gabungan berjenjang dari beberapa Learning Path)
CREATE TABLE IF NOT EXISTS learning_journeys (
    id UUID PRIMARY KEY,
    slug VARCHAR(160) NOT NULL UNIQUE,
    title VARCHAR(200) NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    academy_name VARCHAR(160) NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'in_review', 'approved', 'published', 'archived')),
    version BIGINT NOT NULL DEFAULT 1,
    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by VARCHAR(255)
);

CREATE INDEX IF NOT EXISTS idx_learning_journeys_status_published
    ON learning_journeys (status, published_at DESC NULLS LAST);

CREATE TABLE IF NOT EXISTS learning_journey_paths (
    journey_id UUID NOT NULL REFERENCES learning_journeys(id) ON DELETE CASCADE,
    learning_path_id UUID NOT NULL REFERENCES learning_paths(id) ON DELETE CASCADE,
    sort_order INT NOT NULL DEFAULT 10,
    required BOOLEAN NOT NULL DEFAULT TRUE,
    prerequisite_path_ids UUID[] NOT NULL DEFAULT ARRAY[]::uuid[],
    PRIMARY KEY (journey_id, learning_path_id)
);

CREATE INDEX IF NOT EXISTS idx_learning_journey_paths_order
    ON learning_journey_paths (journey_id, sort_order);

-- Seed 1 Learning Journey terbit secara idempoten apabila terdapat minimal 1 Learning Path terbit
DO $$
DECLARE
    v_journey_id UUID := '5b700000-0000-4000-8000-000000000001';
    v_prev_id UUID := NULL;
    v_order INT := 10;
    v_count INT := 0;
    rec RECORD;
BEGIN
    SELECT COUNT(*) INTO v_count
    FROM learning_paths lp
    JOIN learning_path_versions v ON v.path_id = lp.id AND v.version_number = lp.published_version_number
    WHERE lp.archived_at IS NULL AND v.status = 'published';

    IF v_count > 0 THEN
        INSERT INTO learning_journeys (
            id, slug, title, summary, description, academy_name, status, version, published_at, created_at, updated_at
        ) VALUES (
            v_journey_id,
            'perjalanan-kompetensi-pemerintah-digital',
            'Perjalanan Kompetensi ASN Pemerintah Digital',
            'Rangkaian terpadu beberapa Learning Path berjenjang dari fondasi layanan digital, manajemen pengetahuan, hingga tata kelola keamanan informasi.',
            'Learning Journey ini menggabungkan beberapa Learning Path secara bertingkat. Peserta wajib menyelesaikan tahapan Learning Path sebelumnya untuk membuka tahapan lanjutan agar kompetensi terbentuk secara menyeluruh.',
            'Akademi Pemerintahan Digital (SPBE)',
            'published',
            1,
            NOW(),
            NOW(),
            NOW()
        ) ON CONFLICT (slug) DO NOTHING;

        IF NOT EXISTS (SELECT 1 FROM learning_journey_paths WHERE journey_id = v_journey_id) THEN
            FOR rec IN (
                SELECT lp.id
                FROM learning_paths lp
                JOIN learning_path_versions v ON v.path_id = lp.id AND v.version_number = lp.published_version_number
                WHERE lp.archived_at IS NULL AND v.status = 'published'
                ORDER BY lp.created_at ASC
                LIMIT 4
            ) LOOP
                INSERT INTO learning_journey_paths (journey_id, learning_path_id, sort_order, required, prerequisite_path_ids)
                VALUES (
                    v_journey_id,
                    rec.id,
                    v_order,
                    TRUE,
                    CASE WHEN v_prev_id IS NULL THEN ARRAY[]::uuid[] ELSE ARRAY[v_prev_id] END
                ) ON CONFLICT DO NOTHING;
                v_prev_id := rec.id;
                v_order := v_order + 10;
            END LOOP;
        END IF;
    END IF;
END $$;
