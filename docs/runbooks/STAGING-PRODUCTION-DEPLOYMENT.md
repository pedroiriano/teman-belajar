# Runbook Persiapan & Deployment Staging / Produksi — Teman Belajar

**Status Tata Kelola:** Dokumentasi operasional untuk persiapan lingkungan staging & produksi (`TASK-012`). Dokumen ini **bukan** otorisasi deployment produksi; promosi produksi tetap membutuhkan persetujuan eksplisit manusia (`APPROVE TASK-012 PRODUCTION RELEASE`) sesuai [PRODUCTION-RELEASE-GATE.md](PRODUCTION-RELEASE-GATE.md).

---

## 1. Prasyarat Server Target

- **Spesifikasi Minimum Disarankan (CPU-Only AI Aktif / ADR-024):**
  - 8 vCPU (x86_64 dengan AVX2), 16 GB RAM (24 GB disarankan bila beban Moodle + Ollama bersamaan), SSD NVMe ≥ 100 GB (terpisah untuk data DB, MinIO, dan cache model Ollama).
  - Docker Engine + Docker Compose v2.20+ (mendukung override `!reset`).
  - Reverse Proxy HTTPS di host (Caddy 2 atau NGINX) dengan port publik hanya `80/tcp` dan `443/tcp`.
- **Aturan Jaringan (`AGENTS.md §3A.6`):**
  - Seluruh port kontainer Docker **tetap terikat ke `127.0.0.1`** (`TB_BIND_ADDRESS=127.0.0.1`).
  - Database (`portal-db`, `moodle-db`, `ai-db`), `redis`, `minio`, `search`, dan `ollama` **tidak membuka port host** saat override `docker-compose.prod.yml` aktif (`ports: !reset []`).
  - Akses Grafana (`127.0.0.1:3102`) dan Admin Web (`127.0.0.1:3101`) sangat disarankan dibatasi melalui VPN / allowlist CIDR internal instansi.

---

## 2. Langkah Persiapan Environment & Rahasia (`D-012-03`)

1. Salin template produksi ke file terabaikan Git (jangan pernah di-commit):
   ```bash
   cp infrastructure/docker/.env.prod.example infrastructure/docker/.env.prod
   chmod 600 infrastructure/docker/.env.prod
   ```
2. Suntikkan seluruh rahasia unik dari secret manager instansi menggantikan setiap nilai `CHANGE_ME_*` serta sesuaikan domain HTTPS resmi (`TB_WEB_URL`, `TB_ADMIN_URL`, `TB_MOODLE_URL`, `TB_KEYCLOAK_URL`).
3. Pastikan kunci **Meilisearch** dipisah sesuai least-privilege (`docs/governance/ENVIRONMENT-SECURITY-MATRIX.md`):
   - `TB_MEILI_MASTER_KEY` hanya untuk `search` & `search-worker`.
   - `TB_MEILI_QUERY_KEY` (scoped read/search-only) untuk `api`.
4. Validasi hasil penggabungan Compose sebelum menjalankan kontainer apa pun:
   ```bash
   docker compose --env-file infrastructure/docker/.env.prod \
     -f infrastructure/docker/docker-compose.yml \
     -f infrastructure/docker/docker-compose.prod.yml config --quiet
   ```
5. Pastikan flag keamanan kritis tetap terkunci pada konfigurasi akhir:
   - `MIGRATION_CHECKSUM_POLICY=strict`
   - `MEILI_ENV=production`
   - `MOODLE_ALLOW_INSECURE_OAUTH2=false`
   - `SEARCH_CAPTURE_RAW_QUERY=false`

> **Catatan Identitas (`AGENTS.md §2A`):** Penyesuaian domain OIDC Keycloak produksi (`KC_HOSTNAME`, mode `start` non-dev, dan sertifikat truststore bila memakai PKI internal) dikelola oleh pemilik identitas pada tahap staging/produksi dengan persetujuan eksplisit.

---

## 3. Pemasangan Reverse Proxy HTTPS (`D-012-02`)

Pilih salah satu templat di `infrastructure/proxy/`:
- **Caddy 2:** `infrastructure/proxy/Caddyfile.production` (TLS Let's Encrypt otomatis, HTTP/2 & HTTP/3, HSTS, `flush_interval -1` untuk SSE AI).
- **NGINX:** `infrastructure/proxy/nginx-production.conf` (TLS 1.2/1.3, rate-limit `tb_ai_chat`, `proxy_buffering off` + `X-Accel-Buffering: no`, `proxy_read_timeout 120s`).

Pastikan pada konfigurasi proxy aktif:
1. Seluruh traffic HTTP (`:80`) diarahkan `301` ke HTTPS (`:443`).
2. Header `X-Forwarded-Proto: https` diteruskan ke `web`, `admin`, `moodle`, dan `keycloak`.
3. Route `/metrics`, `/internal/*`, dan `/api/v1/internal/*` mengembalikan `403` dari internet publik.

---

## 4. Pengaktifan Alertmanager & Retensi Observabilitas (`D-012-07`)

1. Pasang `infrastructure/observability/alertmanager/alertmanager.yml` pada instance Alertmanager internal organisasi dan lengkapi secret file di `/run/secrets/alertmanager_*`.
2. Sesuaikan alamat `alertmanager.internal:9093` pada `infrastructure/observability/prometheus/prometheus.prod.yml`.
3. Validasi aturan dan jalankan drill pengiriman alert sintetis mengikuti [infrastructure/observability/alertmanager/README.md](../../infrastructure/observability/alertmanager/README.md).

---

## 5. Penarikan Model AI Lokal & Verifikasi Staging (`D-012-09`)

1. Setelah stack staging berjalan (`migrate` berstatus `Exited (0)` dan seluruh layanan sehat), tarik model embedding dan chat ke volume `teman-belajar-ollama-data`:
   ```bash
   docker exec teman-belajar-ollama-1 ollama pull bge-m3
   docker exec teman-belajar-ollama-1 ollama pull qwen2.5:3b-instruct
   ```
   *(Atau melalui halaman Admin `/admin/ai-assistant`.)*
2. Jalankan skrip verifikasi otomatis HTTPS staging (read-only):
   ```powershell
   powershell -ExecutionPolicy Bypass -File scripts/verify-staging-https.ps1 `
     -PortalOrigin "https://belajar.instansi.go.id" `
     -AdminOrigin "https://admin.belajar.instansi.go.id" `
     -KeycloakOrigin "https://sso.belajar.instansi.go.id" `
     -MoodleOrigin "https://lms.belajar.instansi.go.id"
   ```
3. Jalankan uji beban read-only dengan izin target staging (`-AllowRemoteTarget`):
   ```powershell
   powershell -ExecutionPolicy Bypass -File scripts/measure-production-readiness-baseline.ps1 `
     -AllowRemoteTarget `
     -Target @(
       "https://belajar.instansi.go.id/healthz",
       "https://belajar.instansi.go.id/api/public/assistant/status"
     ) -Requests 40 -Warmup 5
   ```
4. Lakukan uji manual E2E SSO tiga-origin (`Portal` → `Admin` → `Moodle` → single logout) serta uji degradasi aman ketika layanan `moodle` dihentikan sementara di staging.
5. Jalankan drill backup & restore non-destruktif (`scripts/backup-restore-drill.ps1 -Action backup` dan `-Action verify-restore`) serta catat durasi terhadap target RTO/RPO.

---

## 6. Prosedur Rollback & Sign-Off

- Jika salah satu kriteria abort pada [PRODUCTION-RELEASE-GATE.md](PRODUCTION-RELEASE-GATE.md) terpenuhi, ikuti prosedur forward-only rollback pada [ROLLBACK.md](ROLLBACK.md).
- Rekam seluruh bukti verifikasi staging pada [TASK-012-SIGNOFF-CHECKLIST.md](TASK-012-SIGNOFF-CHECKLIST.md) sebelum meminta keputusan rilis manusia (`APPROVE TASK-012 PRODUCTION RELEASE`).
