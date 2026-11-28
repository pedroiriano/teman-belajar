# Runbook Operasional — Asisten Belajar AI (CPU-Only Ollama + `ai-db` pgvector)

- **Rujukan Arsitektur:** `docs/adr/ADR-024-native-rag-ai-assistant-cpu-only.md`
- **Komponen Runtime:** `teman-belajar-api-1`, `teman-belajar-search-worker-1`, `teman-belajar-ai-db-1` (`pgvector/pgvector:0.8.7-pg19-trixie`), `teman-belajar-ollama-1` (`ollama/ollama:0.40.19`)

---

## 1. Mode Operasi & *Graceful Fallback*

Layanan Asisten Belajar AI dirancang dengan **zero-downtime fallback**:
1. **`structured_fallback` (Aktif Instan Sejak Boot Pertama):**
   - Berjalan otomatis bahkan **sebelum** model LLM ditarik ke kontainer `ollama`, atau saat CPU sedang sibuk / `TB_AI_ENABLED=false`.
   - Menjawab pertanyaan pengguna secara deterministik dari fakta *real-time* `portal-db` (syarat, prasyarat *Learning Path/Journey*, jadwal gelombang buka/tutup, kuota kursi, bobot JP, mentor), potongan teks `ai-db`, serta indeks Meilisearch lengkap dengan kartu sitasi tautan resmi.
2. **`llm_rag` (Aktif Otomatis Begitu Model Tersedia di `ollama`):**
   - Begitu model `TB_AI_CHAT_MODEL` dan `TB_AI_EMBED_MODEL` selesai ditarik ke volume `teman-belajar-ollama-data`, endpoint `/api/v1/assistant/status` otomatis berpindah ke `"active_mode": "llm_rag"` **tanpa perlu me-restart `api` maupun `web`**.
   - `search-worker` juga otomatis mulai mengisi kolom `embedding vector(1024)` pada tabel `ai_document_chunks` di `ai-db` secara bertahap (maks. 16 potongan per sumber per siklus 60 detik agar CPU tetap ringan).

---

## 2. Mengunduh Model AI ke Kontainer `ollama` (CPU-Only)

Jalankan perintah berikut satu kali setelah stack Docker aktif:

```powershell
# 1. Tarik model embedding wajib (bge-m3 ~1,2 GB, akurat untuk Bahasa Indonesia)
docker exec teman-belajar-ollama-1 ollama pull bge-m3

# 2. Tarik model chat default ringan CPU-only (~2 GB RAM, 8-15 token/detik)
docker exec teman-belajar-ollama-1 ollama pull qwen2.5:3b-instruct
```

### Mengganti Model Chat (Hot-Switch via `.env`)
Untuk beralih ke model lain berlisensi terbuka (misalnya `qwen3:4b`, `olmo-3:7b-instruct`, atau `qwen3:8b` pada server ber-RAM ≥ 24 GB):
1. Tarik model terlebih dahulu:
   ```powershell
   docker exec teman-belajar-ollama-1 ollama pull olmo-3:7b-instruct
   ```
2. Ubah `TB_AI_CHAT_MODEL=olmo-3:7b-instruct` pada `infrastructure/docker/.env`.
3. Terapkan pembaruan konfigurasi tanpa menghapus volume:
   ```powershell
   powershell -NoProfile -ExecutionPolicy Bypass -File infrastructure/docker/teman-belajar-docker.ps1 up
   ```

---

## 3. Pemeriksaan Kesehatan & Diagnostik Indeks `pgvector`

```powershell
# Cek status kesiapan asisten & jumlah potongan terindeks
Invoke-RestMethod http://127.0.0.1:8180/api/v1/assistant/status

# Cek daftar model yang sudah terpasang di Ollama
docker exec teman-belajar-ollama-1 ollama list

# Cek ringkasan potongan dokumen & vektor di ai-db (pgvector 0.8.7)
docker exec teman-belajar-ai-db-1 psql -U teman_belajar_ai -d teman_belajar_ai -c "SELECT source_type, COUNT(*) AS chunks, COUNT(*) FILTER (WHERE embedding IS NOT NULL) AS embedded FROM ai_document_chunks GROUP BY source_type ORDER BY source_type;"
```

---

## 4. Keamanan, Kepatuhan UU KIP & UU PDP

- **Isolasi Jaringan:** `teman-belajar-ollama-1` hanya terhubung ke jaringan internal `teman-belajar-network` (`http://ollama:11434`) dan **tidak membuka port host**.
- **Filter Publikasi & KIP:** Hanya konten berstatus `published` dan berklasifikasi `public` yang disinkronkan ke `ai-db`. Ketika artikel atau pelatihan diarsipkan, `search-worker` otomatis menghapus potongannya dari `ai-db`.
- **PII Scrubber:** Pola NIP (18 digit), NIK (16 digit), nomor telepon seluler, dan email pribadi disamarkan di sisi server (`internal/domain/assistant/pii.go`) sebelum masuk ke prompt inferensi maupun kunci cache Redis.
