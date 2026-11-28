-- 046_create_learning_community.sql
-- Jalur 3B: Komunitas Belajar ASN (Forum Diskusi, Praktik Baik & Moderasi Admin)
-- Forward-only migration, zero changes to Keycloak / Identity Boundary (AGENTS.md §2A).

CREATE TABLE IF NOT EXISTS community_topics (
    id UUID PRIMARY KEY,
    slug VARCHAR(180) NOT NULL UNIQUE,
    title VARCHAR(200) NOT NULL,
    body TEXT NOT NULL,
    category VARCHAR(64) NOT NULL DEFAULT 'praktik-baik'
        CHECK (category IN ('spbe', 'keamanan-informasi', 'manajemen-pengetahuan', 'pelayanan-publik', 'praktik-baik', 'tanya-jawab')),
    author_subject VARCHAR(255) NOT NULL,
    author_name VARCHAR(180) NOT NULL,
    author_opd VARCHAR(180) NOT NULL DEFAULT '',
    status VARCHAR(24) NOT NULL DEFAULT 'published'
        CHECK (status IN ('published', 'pinned', 'locked', 'hidden')),
    reply_count INT NOT NULL DEFAULT 0 CHECK (reply_count >= 0),
    helpful_count INT NOT NULL DEFAULT 0 CHECK (helpful_count >= 0),
    last_activity_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    moderated_by VARCHAR(255) NOT NULL DEFAULT '',
    moderation_note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_community_topics_public_feed
    ON community_topics (status, last_activity_at DESC);

CREATE INDEX IF NOT EXISTS idx_community_topics_category
    ON community_topics (category, status, last_activity_at DESC);

CREATE TABLE IF NOT EXISTS community_replies (
    id UUID PRIMARY KEY,
    topic_id UUID NOT NULL REFERENCES community_topics(id) ON DELETE CASCADE,
    author_subject VARCHAR(255) NOT NULL,
    author_name VARCHAR(180) NOT NULL,
    author_opd VARCHAR(180) NOT NULL DEFAULT '',
    body TEXT NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'published'
        CHECK (status IN ('published', 'hidden')),
    is_verified_answer BOOLEAN NOT NULL DEFAULT FALSE,
    helpful_count INT NOT NULL DEFAULT 0 CHECK (helpful_count >= 0),
    moderated_by VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_community_replies_topic_order
    ON community_replies (topic_id, status, is_verified_answer DESC, created_at ASC);

CREATE TABLE IF NOT EXISTS community_votes (
    user_subject VARCHAR(255) NOT NULL,
    target_type VARCHAR(16) NOT NULL CHECK (target_type IN ('topic', 'reply')),
    target_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_subject, target_type, target_id)
);

-- Seed 3 diskusi resmi awal & 3 jawaban terverifikasi secara idempoten agar Komunitas Belajar langsung bermanfaat
INSERT INTO community_topics (
    id, slug, title, body, category, author_subject, author_name, author_opd,
    status, reply_count, helpful_count, last_activity_at, created_at, updated_at
) VALUES
(
    '8c100000-0000-4000-8000-000000000001',
    'selamat-datang-pedoman-berbagi-praktik-baik-komunitas-belajar',
    'Selamat Datang di Komunitas Belajar ASN: Pedoman Berbagi Praktik Baik & Etika Diskusi',
    E'Ruang Komunitas Belajar ini hadir bagi seluruh ASN, pengelola SPBE, dan praktisi layanan publik untuk saling bertukar pengalaman nyata, mendiskusikan penerapan materi pelatihan, serta merumuskan solusi kolaboratif lintas perangkat daerah.\n\n**Prinsip Utama Diskusi:**\n- Gunakan bahasa Indonesia yang santun, lugas, dan berorientasi solusi.\n- **Pelindungan Data Pribadi (UU PDP):** dilarang membagikan NIK, NIP lengkap, nomor ponsel pribadi, kata sandi, atau dokumen rahasia instansi.\n- Sertakan konteks singkat saat bertanya agar rekan sejawat maupun mentor dapat memberi rujukan yang tepat.\n- Jawaban terbaik yang diverifikasi pengelola akan ditandai sebagai **Jawaban Terverifikasi**.',
    'praktik-baik',
    'system-community-guide',
    'Tim Pengelola Teman Belajar',
    'Diskominfo & BKPSDM',
    'pinned',
    1,
    12,
    NOW() - INTERVAL '2 hours',
    NOW() - INTERVAL '3 days',
    NOW() - INTERVAL '2 hours'
),
(
    '8c100000-0000-4000-8000-000000000002',
    'strategi-memenuhi-target-20-jp-tahunan-asn-secara-terstruktur',
    'Strategi Efektif Memenuhi Target 20 JP PNS / 24 JP PPPK Tanpa Mengganggu Layanan Harian',
    E'Bagaimana pola belajar mingguan yang paling efektif diterapkan di unit kerja Bapak/Ibu agar target 20 JP (PNS) atau 24 JP (PPPK) tercapai sebelum akhir tahun?\n\nDi unit kami, setiap Jumat pagi kami mengalokasikan 45 menit untuk menyelesaikan 1 modul microlearning dan mendiskusikan 1 artikel Pusat Pengetahuan secara tim. Apakah ada praktik baik lain dari perangkat daerah lain?',
    'manajemen-pengetahuan',
    'system-community-guide',
    'Koordinator Pembelajaran OPD',
    'Bidang Pengembangan Kompetensi',
    'published',
    1,
    9,
    NOW() - INTERVAL '4 hours',
    NOW() - INTERVAL '2 days',
    NOW() - INTERVAL '4 hours'
),
(
    '8c100000-0000-4000-8000-000000000003',
    'penerapan-klasifikasi-kip-dan-uu-pdp-pada-publikasi-dokumen-layanan',
    'Checklist Praktis Penerapan Klasifikasi KIP & Pelindungan Data Pribadi (UU PDP) Sebelum Publikasi SOP',
    E'Saat menyiapkan SOP layanan dan materi pengetahuan untuk dipublikasikan di Portal Teman Belajar, apa saja pemeriksaan cepat yang perlu dilakukan agar informasi publik tetap terbuka sesuai UU KIP namun tidak membocorkan data pribadi warga atau pegawai?',
    'keamanan-informasi',
    'system-community-guide',
    'Tim Tata Kelola Keamanan Informasi',
    'Diskominfo Bidang Persandian & Keamanan',
    'published',
    1,
    7,
    NOW() - INTERVAL '1 hour',
    NOW() - INTERVAL '1 day',
    NOW() - INTERVAL '1 hour'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO community_replies (
    id, topic_id, author_subject, author_name, author_opd, body, status, is_verified_answer, helpful_count, created_at, updated_at
) VALUES
(
    '8c200000-0000-4000-8000-000000000001',
    '8c100000-0000-4000-8000-000000000001',
    'system-community-mentor',
    'Mentor SPBE & KMS',
    'Akademi Pemerintahan Digital',
    E'Terima kasih! Peserta juga dapat memadukan diskusi di sini dengan menu **Asisten Belajar AI** (`/assistant`) untuk mengecek syarat pendaftaran pelatihan, jadwal gelombang, maupun rujukan regulasi resmi secara instan.',
    'published',
    TRUE,
    6,
    NOW() - INTERVAL '2 hours',
    NOW() - INTERVAL '2 hours'
),
(
    '8c200000-0000-4000-8000-000000000002',
    '8c100000-0000-4000-8000-000000000002',
    'system-community-mentor',
    'Pengelola Kompetensi ASN',
    'BKPSDM',
    E'Kombinasi paling seimbang untuk memenuhi 20–24 JP per tahun adalah:\n1. **1 Pelatihan Penuh / Kursus Moodle** (8–16 JP) yang relevan dengan jabatan.\n2. **2–3 Webinar Live** (4–6 JP) untuk pembaruan kebijakan terkini.\n3. **Microlearning** (maks 4 JP/tahun) & **Kontribusi Artikel KMS** (maks 6 JP/tahun).\n\nPantau progres real-time melalui menu **Profil -> Target & Rekap JP ASN** (`/profile/jp`).',
    'published',
    TRUE,
    8,
    NOW() - INTERVAL '4 hours',
    NOW() - INTERVAL '4 hours'
),
(
    '8c200000-0000-4000-8000-000000000003',
    '8c100000-0000-4000-8000-000000000003',
    'system-community-mentor',
    'Pejabat Pengelola Informasi & Keamanan',
    'PPID & CSIRT Instansi',
    E'Gunakan 4 pemeriksaan ringkas sebelum publikasi:\n1. Pastikan tidak ada NIK (16 digit), NIP lengkap (18 digit), alamat rumah, atau nomor rekening pada teks maupun tangkapan layar.\n2. Samarkan contoh formulir dengan data fiktif (`example.invalid`, `0000000000000000`).\n3. Tetapkan klasifikasi **KIP** (`Terbuka` / `Internal` / `Dikecualikan`) pada Knowledge Passport.\n4. Jalankan fitur pemindaian otomatis **KIP/PDP Shield** di Ruang Kerja Admin sebelum mengajukan publikasi.',
    'published',
    TRUE,
    5,
    NOW() - INTERVAL '1 hour',
    NOW() - INTERVAL '1 hour'
)
ON CONFLICT (id) DO NOTHING;
