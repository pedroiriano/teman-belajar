# Paket Kesiapan & Sign-Off Gate Produksi — TASK-012 (`PRODUCTION HOLD`)

**Status Gate Saat Ini:** `PRODUCTION HOLD` *(sesuai `AGENTS.md` §12B & §13, hanya dapat dicabut oleh keputusan eksplisit manusia: `APPROVE TASK-012 PRODUCTION RELEASE`)*.

Dokumen ini merangkum seluruh kesiapan teknis yang telah diselesaikan (Gelombang 1–4) serta daftar keputusan & verifikasi lingkungan produksi yang memerlukan persetujuan Pemilik Proyek / Tim Infrastruktur.

---

## 1. Kesiapan Teknis yang Sudah Lulus Verifikasi (Engineering Complete)

- **Keamanan & Autentikasi:**
  - Batas Identitas Keycloak/SSO/RBAC terjaga utuh (`AGENTS.md` §2A).
  - Strict CSP (0 inline JS/CSS), proteksi CSRF pada seluruh mutasi Native UI, rate limiting publik (`/analytics/events`, `/search`, `/certificates/verify`), magic-byte upload validation, `ca-certificates` terpasang di seluruh 5 image Go, flag cookie `Secure` dinamis untuk HTTPS.
  - CI DevSecOps (`.github/workflows/security.yml`) memindai `portal-api`, `Dockerfile.native-ui`, `Dockerfile.search-worker`, dan `Dockerfile.analytics-worker` via Trivy + Gosec + Govulncheck + Gitleaks + SBOM.
- **Performa, Caching & Reliabilitas:**
  - PostgreSQL connection pooling terkonfigurasi (`api`: 25 max open / 10 idle; `search-worker` & `analytics-worker`: 5 max open / 2 idle).
  - HTTP server timeouts (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`) & *graceful shutdown* (`SIGINT`/`SIGTERM`) aktif pada `api` dan `web`/`admin` Native UI.
  - **Redis Read-Through Cache** aktif untuk endpoint katalog/discovery publik dengan invalidasi epoch otomatis saat mutasi Admin (`X-Cache: HIT/MISS`) dan *graceful degradation*.
  - **Moodle Client Circuit Breaker + Exponential Backoff Retry** (5 kegagalan beruntun → open 30 detik; maksimal 2 retry untuk panggilan baca idempoten).
  - **Media Streaming `Range` (`206 Partial Content`) & `ETag` (`304 Not Modified`)** aktif pada `/api/v1/media/{id}/content`.
  - **Paralelisasi SSR Beranda** (`sync.WaitGroup`) + Service Worker precache v2 dengan fallback offline sadar mode Admin.
- **Observabilitas & Healthchecks:**
  - OpenTelemetry tracing span HTTP aktif pada `MetricsMiddleware` + PromQL Statistik Admin selaras dengan label `status_class` dan job `portal-api`.
  - Endpoint `GET /readyz` memisahkan *readiness* (cek koneksi DB + status Redis) dari *liveness* (`GET /api/v1/health`).
  - Seluruh layanan Docker Compose terpantau `healthcheck` dan skrip otomasi backup/restore terverifikasi SHA-256 tersedia di `scripts/backup-restore-drill.ps1`.

---

## 2. Daftar Keputusan & Aksi Manusia Sebelum Mencabut `PRODUCTION HOLD`

| No | Kategori | Keputusan / Aksi yang Diperlukan Manusia | Status |
|---|---|---|---|
| 1 | **Pemilik Rilis & Git** | Tetapkan Release Manager, aktifkan *branch protection* pada `main` & wajib lulus CI `DevSecOps Checks`. | Menunggu Manusia |
| 2 | **Infrastruktur & TLS** | Sediakan server target staging/produksi, domain resmi (`portal`, `admin`, `api`, `auth`, `lms`), dan reverse proxy TLS/HTTPS (Nginx/Caddy/Traefik) dengan header `X-Forwarded-Proto: https` & penutupan akses publik ke `/metrics`. | Menunggu Manusia |
| 3 | **Rahasia Produksi** | Terbitkan secret produksi unik (DB, Keycloak client secrets, Redis, MinIO, Meilisearch, `PORTAL_INTERNAL_SECRET`, `TB_MOODLE_EVENT_INGEST_SECRET`, `TB_MOODLE_WEBSERVICE_TOKEN`) di secret manager (bukan `.env` lokal). | Menunggu Manusia |
| 4 | **Kebijakan Migrasi** | Pastikan `MIGRATION_CHECKSUM_POLICY=strict` pada lingkungan staging & produksi (tidak memakai `adopt`). | Menunggu Manusia |
| 5 | **Drill Backup/Restore & SLO** | Jalankan `scripts/backup-restore-drill.ps1 -Action backup` dan `-Action verify-restore` pada staging, serta uji beban konkurensi (`p95 ≤ 750ms`). | Menunggu Staging |
| 6 | **Integrasi Opsional** | Keputusan aktivasi kredensial **Zoom S2S OAuth** (`TASK-015`/`016`), kanal **Email/SMTP/WhatsApp**, dan pembukaan **Komunitas Belajar (`Segera`)**. | Opsional / Menunggu Keputusan |
| 7 | **Otorisasi Akhir** | Pemberian persetujuan tertulis: **`APPROVE TASK-012 PRODUCTION RELEASE`**. | **HOLD** |
