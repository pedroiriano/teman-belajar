-- 045_ai_assistant_studio.sql
-- Dynamic configuration & custom knowledge base for AI Learning Assistant Studio (/admin/ai-assistant)

CREATE TABLE IF NOT EXISTS ai_assistant_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    assistant_name TEXT NOT NULL DEFAULT 'Asisten Belajar AI',
    greeting_message TEXT NOT NULL DEFAULT 'Halo! Saya Asisten Belajar AI Teman Belajar. Tanyakan syarat pendaftaran, prasyarat berjenjang, kuota gelombang, bobot JP ASN, hingga ringkasan materi pembelajaran.',
    system_instructions TEXT NOT NULL DEFAULT '',
    chat_model TEXT NOT NULL DEFAULT '',
    embed_model TEXT NOT NULL DEFAULT '',
    temperature DOUBLE PRECISION NOT NULL DEFAULT 0.2 CHECK (temperature >= 0.0 AND temperature <= 1.0),
    max_tokens INTEGER NOT NULL DEFAULT 420 CHECK (max_tokens >= 100 AND max_tokens <= 1200),
    rate_limit_per_min INTEGER NOT NULL DEFAULT 20 CHECK (rate_limit_per_min >= 5 AND rate_limit_per_min <= 120),
    updated_by TEXT NOT NULL DEFAULT 'system',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO ai_assistant_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS ai_custom_knowledge (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    topic TEXT NOT NULL,
    trigger_keywords TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL,
    reference_url TEXT NOT NULL DEFAULT '',
    priority INTEGER NOT NULL DEFAULT 10,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by TEXT NOT NULL DEFAULT 'admin',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ai_custom_knowledge_active ON ai_custom_knowledge (is_active, priority DESC, updated_at DESC);

INSERT INTO ai_custom_knowledge (id, topic, trigger_keywords, content, reference_url, priority, is_active, created_by)
VALUES
(
    '7d100000-0000-4000-8000-000000000001',
    'Aturan Target 20 Jam Pelajaran (JP) Tahunan ASN',
    'jp, jam pelajaran, 20 jp, target asn, klaim eksternal, pppk, pns, rekap jp',
    'Setiap ASN (PNS 20 JP/tahun, PPPK 24 JP/tahun) dapat memantau akumulasi Jam Pelajaran secara otomatis pada menu Profil -> Rekap JP Saya (/profile/jp). Sumber JP mencakup pelatihan formal Moodle (klasikal), webinar live yang dihadiri, modul microlearning tuntas, publikasi Pusat Pengetahuan, serta pengajuan klaim sertifikat pelatihan eksternal yang diverifikasi pengelola.',
    '/profile/jp',
    20,
    TRUE,
    'system'
),
(
    '7d100000-0000-4000-8000-000000000002',
    'Alur Pendaftaran, Verifikasi Berkas & Antrean Waiting List',
    'daftar, pendaftaran, seleksi, berkas, waiting list, antrean, kuota penuh, tes substansi',
    'Peserta memilih gelombang pendaftaran yang berstatus Buka pada halaman detail Pelatihan Penuh. Jika program mensyaratkan dokumen, peserta mengirimkan tautan berkas seleksi untuk diverifikasi Admin. Apabila kuota kursi gelombang telah penuh dan kapasitas waiting list tersedia, sistem otomatis menempatkan pendaftar pada antrean Waiting List FIFO dan mempromosikan otomatis jika terdapat kursi kosong.',
    '/training-programs?registration_status=open',
    18,
    TRUE,
    'system'
)
ON CONFLICT (id) DO NOTHING;
