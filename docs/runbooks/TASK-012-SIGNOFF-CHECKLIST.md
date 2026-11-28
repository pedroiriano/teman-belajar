# Paket Kesiapan & Sign-Off Gate Produksi — TASK-012 (`PRODUCTION HOLD`)

**Status Gate Saat Ini:** `PRODUCTION HOLD` *(sesuai `AGENTS.md` §12B & §13, hanya dapat dicabut oleh keputusan eksplisit manusia: `APPROVE TASK-012 PRODUCTION RELEASE`)*.
**Baseline Main Terbaru:** PR #62 (`f7094b9`, 2026-11-28) — 11/11 GitHub Actions CI & DevSecOps Checks **PASS**.

Dokumen ini merangkum seluruh kesiapan teknis yang telah diselesaikan (Gelombang 1–4, Fase A–F, serta Paket Staging & Produksi Jalur 2) bersama matriks keputusan & verifikasi manusia yang wajib ditutup di lingkungan staging/produksi nyata.

---

## 1. Kesiapan Teknis yang Sudah Lulus Verifikasi (Engineering Complete)

- **Keamanan, SAST & Autentikasi:**
  - Batas Identitas Keycloak/SSO/RBAC terjaga utuh (`AGENTS.md` §2A).
  - Strict CSP (0 inline JS/CSS), proteksi CSRF pada seluruh mutasi Native UI, rate limiting publik (`/analytics/events`, `/search`, `/certificates/verify`, `/api/v1/assistant/chat`), magic-byte upload validation, `ca-certificates` terpasang di seluruh image Go, flag cookie `Secure` dinamis untuk HTTPS.
  - CI DevSecOps (`.github/workflows/security.yml`) lulus penuh: **Gosec v2.30.0 (0 temuan / 245 berkas)**, **Govulncheck v1.7.0 (0 CVE, termasuk patch `brotli v1.2.7` / GO-2026-6888)**, **Gitleaks**, **Trivy FS/Config + 4 Image aktif** (`portal-api`, `native-ui`, `search-worker`, `analytics-worker`, `CRITICAL/HIGH`), dan **CycloneDX SBOM**.
  - Kontrak OpenAPI (`openapi/openapi.yaml`, 207 paths) lulus `@redocly/cli@2.7.0 lint` (0 error).
- **Arsitektur Native UI (ADR-023) & Asisten Belajar AI Native RAG (ADR-024):**
  - Portal Publik (`web:3100`) & Admin Backoffice (`admin:3101`) berjalan penuh di Go Native UI SSR (`html/template`, WCAG 2.2 AA, zero dead-end links, `navigator.sendBeacon` telemetri).
  - Asisten Belajar AI Native RAG (`internal/domain/assistant`), `ai-db` (`pgvector:0.8.7-pg19-trixie`), dan `ollama` internal CPU-only (`bge-m3` + `qwen2.5:3b-instruct`, zero host ports) terverifikasi penuh: 97/97 chunk ter-embed, streaming SSE `llm_rag`, cache Redis 5 ms, serta Admin AI Studio (`/admin/ai-assistant` + Sandbox Playground 90 detik).
- **Performa, Caching & Reliabilitas:**
  - PostgreSQL connection pooling terkonfigurasi (`api`: 25 max open / 10 idle; `search-worker` & `analytics-worker`: 5 max open / 2 idle).
  - HTTP server timeouts (`WriteTimeout: 120s` untuk SSE) & *graceful shutdown* (`SIGINT`/`SIGTERM`) aktif pada `api` dan `web`/`admin` Native UI.
  - **Redis Read-Through Cache** (`X-Cache: HIT/MISS`), **Moodle Circuit Breaker + Retry**, **Media Streaming `Range`/`ETag`**, dan baseline latensi lokal read-only (200 request, 0% error, p95 `1,02–5,82 ms`).
- **Paket Staging, Produksi, Observabilitas & Backup (Jalur 2):**
  - Override produksi: `infrastructure/docker/docker-compose.prod.yml` (`MIGRATION_CHECKSUM_POLICY=strict`, `MEILI_ENV=production`, `MOODLE_ALLOW_INSECURE_OAUTH2=false`, batas CPU/RAM termasuk `ollama` 6 GB / 4 CPU & `ai-db` 2 GB, rotasi log, penutupan port host DB/Redis/Search/MinIO) + template `infrastructure/docker/.env.prod.example`.
  - Reverse Proxy HTTPS produksi: `infrastructure/proxy/Caddyfile.production`, `nginx-production.conf`, dan `README.md` (TLS 1.2/1.3, HSTS, blokir `403` `/metrics` & `/api/v1/internal/*`, anti-buffering SSE `120s`).
  - Alerting & Observabilitas: 6 aturan `alert.rules` lulus `promtool`, konfigurasi produksi `infrastructure/observability/prometheus/prometheus.prod.yml` & `infrastructure/observability/alertmanager/alertmanager.yml` + runbook uji firing.
  - Otomasi verifikasi & backup: `scripts/verify-staging-https.ps1` (verifikasi TLS/HSTS/CSP/SSO gate/blokir internal/SSE) dan `scripts/backup-restore-drill.ps1` (backup & restore drill non-destruktif SHA-256 mencakup `portal-db`, `moodle-db`, `ai-db pgvector`, dan `ollama-models.txt`).
  - Runbook deployment terpadu: `docs/runbooks/STAGING-PRODUCTION-DEPLOYMENT.md`.

---

## 2. Daftar Keputusan & Aksi Manusia Sebelum Mencabut `PRODUCTION HOLD`

| No | ID Gate | Kategori | Keputusan / Aksi yang Diperlukan Manusia | Artefak Pendukung | Status |
|---|---|---|---|---|---|
| 1 | `D-012-01` | **Pemilik Rilis & Git** | Tetapkan Release Manager, aktifkan *branch protection* pada `main` (termasuk `enforce_admins` & wajib lulus seluruh 11 check CI/DevSecOps). | `.github/workflows/ci.yml`, `security.yml` | Menunggu Manusia |
| 2 | `D-012-02` | **Infrastruktur & TLS** | Sediakan server target staging/produksi, domain resmi (`belajar`, `admin`, `lms`, `sso`), dan pasang reverse proxy TLS/HTTPS dengan header `X-Forwarded-Proto: https` & penutupan publik `/metrics` & `/api/v1/internal/*`. | `infrastructure/proxy/Caddyfile.production`, `nginx-production.conf`, `docker-compose.prod.yml` | Menunggu Manusia |
| 3 | `D-012-03` | **Rahasia Produksi** | Terbitkan secret produksi unik (DB Portal/Keycloak/Moodle/AI, Keycloak client secrets, Redis, MinIO, Meilisearch master + scoped query key, `TB_PORTAL_INTERNAL_SECRET`, `TB_MOODLE_EVENT_INGEST_SECRET`, `TB_MOODLE_WEBSERVICE_TOKEN`, `TB_SSO_LOGOUT_BRIDGE_SECRET`) melalui secret manager instansi (bukan commit Git). | `infrastructure/docker/.env.prod.example`, `docs/governance/ENVIRONMENT-SECURITY-MATRIX.md` | Menunggu Manusia |
| 4 | `D-012-04` | **Backup, RPO/RTO & Restore Drill** | Tetapkan RPO/RTO resmi (provisional: RPO 24 jam, RTO 4 jam), destinasi backup terenkripsi eksternal, dan jalankan drill `backup-restore-drill.ps1` pada target staging terisolasi (`portal-db`, `moodle-db`, `ai-db pgvector`, MinIO, Moodle data). | `scripts/backup-restore-drill.ps1`, `docs/runbooks/BACKUP-RESTORE-DRILL.md` | Menunggu Staging |
| 5 | `D-012-05` | **Kebijakan Migrasi** | Konfirmasi `MIGRATION_CHECKSUM_POLICY=strict` aktif pada seluruh lingkungan staging & produksi (tidak memakai `adopt`). | `infrastructure/docker/docker-compose.prod.yml` | Siap Diverifikasi |
| 6 | `D-012-06` | **Pindai Image Akhir & SBOM** | Rekam digest immutable seluruh image rilis (termasuk image Moodle & infrastruktur) beserta hasil Trivy & SBOM pada commit final; tandatangani exception bila ada temuan OS pihak ketiga. | `.github/workflows/security.yml`, `docs/readiness/FASE-A-F-DELTA-READINESS-20261128.md` | Menunggu Kandidat Rilis |
| 7 | `D-012-07` | **Alertmanager & On-Call** | Sambungkan `prometheus.prod.yml` ke Alertmanager internal instansi, isi secret penerima on-call primer/sekunder, dan rekam bukti uji *firing & resolved* alert sintetis. | `infrastructure/observability/alertmanager/alertmanager.yml`, `README.md` | Menunggu Staging |
| 8 | `D-012-08` | **SLO & Uji Beban Staging** | Setujui SLO endpoint (provisional `p95 ≤ 750ms`, error rate `≤ 1%`) dan jalankan uji beban representatif (termasuk kapasitas inferensi CPU Ollama). | `scripts/measure-production-readiness-baseline.ps1` | Menunggu Staging |
| 9 | `D-012-09` | **Uji Staging HTTPS, SSO & Fault Moodle** | Jalankan `scripts/verify-staging-https.ps1` pada target HTTPS staging, uji SSO/SLO tiga-origin (`Portal` ↔ `Admin` ↔ `Moodle`), dan uji degradasi saat Moodle tidak tersedia. | `scripts/verify-staging-https.ps1`, `docs/runbooks/STAGING-PRODUCTION-DEPLOYMENT.md` | Menunggu Staging |
| 10 | `D-012-10` / `D-012-11` | **Scope Integrasi & Kompatibilitas Moodle** | Konfirmasi matriks versi Moodle/PHP/PostgreSQL saat peluncuran (`local_temanbelajar v0.5.0` beta kini sudah menyertakan **Moodle Event Publisher** HMAC-SHA256 + outbox retry), serta keputusan aktivasi fitur opsional (Zoom S2S OAuth, Email/SMTP). | `integrations/moodle-plugin/local_temanbelajar/`, `docs/runbooks/MOODLE-EVENT-INBOX-OPERATIONS.md` | Publisher Selesai / Review Launch |
| 11 | `D-012-12` | **Otorisasi Akhir** | Pemberian persetujuan tertulis manusia dengan frasa eksplisit: **`APPROVE TASK-012 PRODUCTION RELEASE`**. | `docs/runbooks/PRODUCTION-RELEASE-GATE.md` | **HOLD** |

---

## 3. Lembar Rekaman Persetujuan Manusia (Diisi Operator / Pemilik Rilis)

```text
Release Candidate Commit SHA : ____________________________
Environment Target           : [ ] Staging   [ ] Production
Release Owner                : ____________________________
Security Approver            : ____________________________
Database & Moodle Owner      : ____________________________
Staging HTTPS Smoke Evidence : ____________________________ (UTC timestamp & SHA-256)
Backup/Restore Drill Evidence: ____________________________ (RPO/RTO elapsed)
Alert Delivery Drill Evidence: ____________________________ (UTC ack timestamp)
Final Decision               : [ ] NO-GO (HOLD)   [ ] APPROVE TASK-012 PRODUCTION RELEASE
Date (UTC) & Signature       : ____________________________
```
