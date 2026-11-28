# ADR-024 — Native RAG AI Learning Assistant (CPU-Only Ollama + Dedicated `ai-db` pgvector)

- **Status:** Accepted (Ditetapkan oleh Pemilik Proyek — 2026-11-28)
- **Rujukan:** `docs/architecture/BLUEPRINT-KMS-LMS-LXP-PEMERINTAH-DIGITAL.md` (Bagian 8 — Fase D), `Blueprint Arsitektur Chatbot AI Web Full Open Source (CPU-Only).pdf`
- **Batas Terkait:** `AGENTS.md` (Section 2, 2A, 3A, 4A, 8, 13), `ADR-003`, `ADR-014`, `ADR-022`, `ADR-023`, `docs/governance/DOCKER-LOCAL-ENVIRONMENT.md`

---

## 1. Konteks

Kebutuhan kapabilitas `#8` (Fase D) menuntut hadirnya **Asisten Belajar AI (Chatbot RAG)** yang mampu menjawab pencarian hingga pertanyaan mendalam terkait syarat pendaftaran, prasyarat berjenjang (*Learning Path* & *Learning Journey*), jadwal gelombang, sisa kuota, bobot Jam Pelajaran (JP), mentor, silabus, FAQ, hingga ringkasan materi pembelajaran dan artikel Pusat Pengetahuan.

Evaluasi terhadap dokumen referensi *Blueprint Arsitektur Chatbot AI Web Full Open Source (CPU-Only)* menunjukkan bahwa:
1. Penggunaan mesin inferensi lokal berlisensi permisif (**Ollama CPU-Only** + embedding **`bge-m3`** + LLM Apache 2.0) sangat selaras dengan kedaulatan data instansi, **UU PDP**, dan tata kelola **SPBE**.
2. Namun, penggunaan `AnythingLLM` beserta skrip *Embed Widget* eksternal bertentangan dengan **strict CSP (`ADR-023`)**, membutuhkan hak berisiko tinggi `cap_add: [SYS_ADMIN]`, membebani RAM dengan runtime Node.js/Chromium tambahan, serta mengandalkan unggah dokumen manual yang cepat usang dibanding data kuota/jadwal *real-time* Teman Belajar.
3. `portal-db` eksisting menggunakan `postgres:15.15-alpine` yang tidak boleh mengalami *major upgrade* sepihak (`AGENTS.md §3A.10`), sehingga penyimpanan vektor membutuhkan kontainer khusus yang terisolasi penuh.

---

## 2. Keputusan Arsitektur

1. **Orkestrator RAG Native di `teman-belajar-api` + Panel Native UI (Tanpa `AnythingLLM`):**
   - Orkestrasi RAG dibangun langsung pada paket domain `services/portal-api/internal/domain/assistant` (Go) tanpa `AnythingLLM` dan tanpa `cap_add: [SYS_ADMIN]`.
   - Antarmuka pengguna dibangun murni di **Teman Belajar Native UI** (`assets/assistant.mjs` + CSS Tema Suasana Pagi/Teduh/Senja + mode Terang/Gelap + WCAG 2.2 AA), mematuhi **strict CSP** (`default-src 'self'; script-src 'self'; style-src 'self'`), terhubung ke kotak pencarian Beranda serta tombol panel asisten global, dan mendukung *streaming* **Server-Sent Events (SSE)**.
   - Menggabungkan **Hybrid Retrieval Real-Time**:
     - *Fakta terstruktur langsung* dari `portal-db` (jadwal gelombang, status pendaftaran buka/tutup, sisa kuota, prasyarat *Learning Path/Journey*, bobot JP, dan daftar mentor).
     - *Pencarian leksikal BM25* via **Meilisearch** (`ADR-014`).
     - *Pencarian kemiripan semantik (HNSW cosine)* via **`ai-db` (`pgvector`)** yang disinkronkan otomatis oleh `search-worker` setiap konten berstatus `published`.

2. **Penyimpanan Vektor Terisolasi Penuh — Kontainer `ai-db` (`pgvector` Terkini):**
   - Menambahkan service Compose terisolasi **`ai-db`** pada proyek Docker `teman-belajar` dengan image resmi berversi tetap (*pinned*): **`pgvector/pgvector:0.8.7-pg19-trixie`** (PostgreSQL 19 + `pgvector` `0.8.7` HNSW, volume bernama `teman-belajar-ai-db-data` pada `/var/lib/postgresql`).
   - `ai-db` hanya berkomunikasi di jaringan internal `teman-belajar-network` (atau loopback debug bila dikonfigurasi di `.env`), memiliki kredensial tersendiri (`TB_AI_DB_*`), dan **0% menyentuh atau mengubah `portal-db` maupun `moodle-db`**.

3. **Mesin Inferensi CPU-Only (`ollama`) & Profil Model Fleksibel via `.env`:**
   - Menambahkan service Compose **`ollama`** dengan image berversi tetap **`ollama/ollama:0.40.19`**, **tanpa membuka port ke internet publik** (hanya internal `http://ollama:11434` di dalam `teman-belajar-network`), dilengkapi `healthcheck`, volume `teman-belajar-ollama-data`, serta pembatas CPU-Only: `OLLAMA_NUM_PARALLEL=1`, `OLLAMA_MAX_LOADED_MODELS=2`, `OLLAMA_KEEP_ALIVE=15m`, dan konteks dibatasi `4096` token.
   - **Model Default CPU-Only:**
     - Chat LLM default: **`qwen2.5:3b-instruct`** (atau `qwen3:4b`, Apache 2.0, hemat ~2,5–3 GB RAM, responsif 8–15 token/detik di CPU untuk Bahasa Indonesia).
     - Embedding default: **`bge-m3`** (MIT, 1024 dimensi, akurat lintas Bahasa Indonesia & istilah teknis).
   - **Hot-Switch via `.env`:** Pengelola dapat mengganti model kapan saja melalui `TB_AI_CHAT_MODEL` (misalnya ke `olmo-3:7b-instruct` atau `qwen3:8b` pada server ber-RAM ≥ 24 GB) dan `TB_AI_EMBED_MODEL` tanpa mengubah kode.
   - **Graceful Fallback Otomatis:** Bila kontainer `ollama` sedang mati, sibuk/timeout, dinonaktifkan lewat `TB_AI_ENABLED=false` / *Platform Configuration*, atau model belum selesai diunduh (`ollama pull`), endpoint `/api/v1/assistant/chat` **tidak gagal (no 500)** melainkan otomatis beralih ke **Mode Asisten Pencarian Terstruktur Deterministik** (menyajikan jawaban ringkas, syarat, jadwal buka, kuota, dan tautan resmi langsung dari Meilisearch + `portal-db`).

4. **Guardrail Keamanan, UU KIP, UU PDP & Anti-Halusinasi:**
   - Indeks RAG di `ai-db` hanya memuat entitas berstatus `published` dengan klasifikasi `public` (sesuai `ADR-022`).
   - Masukan pertanyaan pengguna melewati **PII Scrubber** (menyamarkan NIK, NIP, nomor telepon, dan email pribadi) sebelum dikirim ke `ollama` atau dicatat ke audit/metrik; *raw prompt* tidak pernah disimpan secara terbuka di log publik.
   - Setiap jawaban wajib menyertakan **sitasi tautan internal resmi** (`citations[]`) ke halaman pelatihan/jalur/pengetahuan terkait, diamankan dengan *rate limit* berbasis Redis dan cache respons singkat (TTL 5 menit) untuk pertanyaan populer.
   - Batas Identitas Keycloak/SSO (`AGENTS.md §2A`) dan batas Moodle (`AGENTS.md §2 & §9`) tetap **tidak disentuh**.

---

## 3. Dampak terhadap Registry Docker Lokal (`AGENTS.md §3A`)

Saat eksekusi Fase D dilakukan, `AGENTS.md §3A.3`, `docs/governance/DOCKER-LOCAL-ENVIRONMENT.md`, `infrastructure/docker/.env.example`, dan `infrastructure/docker/teman-belajar-docker.ps1` diperbarui secara sinkron untuk mendaftarkan dua service internal baru:
- `ai-db` (`pgvector/pgvector:0.8.7-pg19-trixie`, pemilik volume `teman-belajar-ai-db-data`)
- `ollama` (`ollama/ollama:0.40.19`, pemilik volume `teman-belajar-ollama-data`, tanpa published host port)

---

## 4. Konsekuensi

- **Positif:** Keamanan setara *enterprise* (bebas `SYS_ADMIN`, *strict CSP* terjaga), isolasi beban database vektor di `ai-db` (`pgvector 0.8.7`), data jadwal/kuota/syarat selalu *real-time*, hemat RAM di CPU-only, serta tetap 100% berfungsi melalui *graceful fallback* bahkan sebelum model LLM selesai diunduh.
- **Risiko & Mitigasi:** Kecepatan inferensi CPU bergantung pada jumlah core AVX2 host; dimitigasi dengan default model ringan 3B/4B, `OLLAMA_NUM_PARALLEL=1`, *streaming* SSE, *Redis semantic/query cache*, dan *deterministic fallback* saat batas waktu terlampaui.
