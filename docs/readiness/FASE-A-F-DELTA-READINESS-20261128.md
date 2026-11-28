# Delta Production Readiness Evidence — Fase A–F (ADR-023 Native UI & ADR-024 Native RAG AI)

- **Audit Date:** 2026-11-28 (Asia/Jakarta)
- **Base Commit:** `ff553e2` (`main`)
- **Governance Status:** **PRODUCTION HOLD — HUMAN RELEASE DECISION REQUIRED** (merujuk `docs/readiness/TASK-012-PRODUCTION-READINESS.md` dan `docs/runbooks/PRODUCTION-RELEASE-GATE.md`). Dokumen ini mencatat bukti verifikasi lokal & kode untuk delta Fase A–F dan **bukan** otorisasi deployment produksi.

---

## 1. Ringkasan Delta Fungsional & Arsitektur (Fase A–F)

| Fase | Ruang Lingkup Terverifikasi | Migrasi / Artefak Utama |
|---|---|---|
| **ADR-023 Cutover** | Transisi penuh Portal Publik (`:3100`) & Admin Backoffice (`:3101`) ke Go Native UI SSR (`html/template`, strict CSP, Tema Suasana, WCAG 2.2 AA). | `services/portal-api/internal/presentation/nativeui/`, `.github/workflows/security.yml` |
| **Fase A–C** | Wishlist pelatihan, 7 filter katalog + facets, Learning Journeys berjenjang, seleksi & kapasitas gelombang, anti-skip media heartbeat, survei evaluasi, manajemen mentor & umpan balik, rekap JP ASN. | Migrasi `041–044`, `openapi/openapi.yaml` (207 paths) |
| **Fase D (ADR-024)** | Asisten Belajar AI Native RAG di Go + `ai-db` (`pgvector:0.8.7-pg19-trixie`) + `ollama` CPU-only internal (zero host ports) + auto-sync `search-worker` + SSE streaming & SSR `/assistant` + Admin Studio `/admin/ai-assistant`. | Migrasi `045_ai_assistant_studio.sql`, `internal/domain/assistant/`, `docs/runbooks/AI-ASSISTANT-OPERATIONS.md` |
| **Fase E** | Aktivasi penuh `bge-m3:latest` & `qwen2.5:3b-instruct`, embedding 97/97 chunk `pgvector`, streaming live `llm_rag` (381 delta token SSE), hit cache Redis 5 ms, Browser E2E QA (`:3100` & `:3101`), optimasi anggaran prompt CPU & telemetri `sendBeacon`. | `assets/ui.mjs`, `assistant/service.go`, `assistant/ollama.go`, `cmd/ui-preview/main.go`, `cmd/api/main.go` |
| **Fase F** | Templat Reverse Proxy HTTPS (`Caddyfile.production` & `nginx-production.conf`), perluasan drill backup/restore (`portal-db` + `moodle-db` + `ai-db pgvector` + manifest model `ollama`), perbaikan timeout Playground Admin AI (90 dtk), suite tes penuh & guard kesiapan. | `infrastructure/proxy/`, `scripts/backup-restore-drill.ps1`, `scripts/verify-production-readiness.ps1`, `admin_assistant.go` |

---

## 2. Matriks Bukti Verifikasi Otomatis & Lokal (2026-11-28)

| Pemeriksaan | Perintah / Target | Hasil |
|---|---|---|
| **Static Analysis (`go vet`)** | `go vet ./...` (`services/portal-api`) | **PASS** (0 temuan) |
| **Full Go Test Suite** | `go test -count=1 ./...` (52 paket pengujian termasuk `assistant`, `nativeui`, `migrations`, `rbac`, `learningjourney`, `antiskip`, `jp`, `searchindex`, `postgres`, `handler`, `middleware`) | **PASS (100%)** |
| **OpenAPI Contract Integrity** | Parse YAML + deteksi kunci duplikat `openapi/openapi.yaml` | **PASS** (`Teman Belajar API v1.0.0`, 207 paths, 0 kunci duplikat) |
| **Prometheus Alert Rules** | `promtool check rules /etc/prometheus/alert.rules` | **PASS** (`6 rules found`) |
| **TASK-012 Static Guard** | `scripts/verify-production-readiness.ps1` (mencakup 4 image aktif Trivy CI: `portal-api`, `native-ui`, `search-worker`, `analytics-worker`) | **PASS** |
| **Agent Governance Guard** | `scripts/verify-agent-governance.ps1` | **PASS** |
| **Backup & Non-Destructive Restore Drill** | `scripts/backup-restore-drill.ps1 -Action backup` & `-Action verify-restore` | **PASS** — SHA-256 terverifikasi; `portal-db` memulihkan **68 tabel publik**, `ai-db` (`pgvector`) memulihkan **97/97 chunk ter-embed** pada scratch DB tanpa menyentuh DB aktif |
| **Local Read-Only Performance Probe** | `scripts/measure-production-readiness-baseline.ps1` (40 req + 5 warmup × 5 endpoint = 200 req) | **PASS** — 0% error; p95: `/api/v1/health` **1,71 ms**, `/api/v1/news` **1,33 ms**, `/api/v1/knowledge` **1,28 ms**, `/api/v1/assistant/status` **5,82 ms**, `web/healthz` **1,02 ms** (ambang ≤750 ms) |
| **Live Neural AI RAG + Cache** | `POST http://127.0.0.1:3100/api/public/assistant/chat` (SSE) & `POST :8180/api/v1/assistant/chat` | **PASS** — `mode: llm_rag`, `model: qwen2.5:3b-instruct`, 381 delta SSE tokens, cache hit Redis **5 ms** (`cached: true`, 6 sitasi) |
| **Docker Compose Topology** | 20 layanan berjalan + `migrate` (`Exited 0`) | **PASS** — seluruh layanan inti & AI (`web`, `admin`, `api`, `portal-db`, `moodle-db`, `ai-db`, `ollama`, `redis`, `keycloak`, `minio`, `search`, `search-worker`, `moodle`, `moodle-cron`, `analytics-worker`, `prometheus`, `grafana`, `loki`, `tempo`, `otel-collector`) aktif & sehat |
| **Browser E2E & Authenticated Admin QA** | `http://127.0.0.1:3100` & `http://127.0.0.1:3101/admin/ai-assistant` | **PASS** — 0 console error, WCAG/Tema Suasana/Mobile 375px bebas overflow, 4 kartu KPI Studio AI (`RAG Lokal`, `97/97 pgvector`), navigasi sidebar lulus; timeout Playground diperpanjang ke 90 dtk & tombol header diseragamkan |

---

## 3. Batasan Tata Kelola yang Dipertahankan

1. **Identity Boundary (`AGENTS.md §2A`):** Tidak ada perubahan pada Keycloak realm, alur SSO/OIDC, maupun logika RBAC/Account Management.
2. **Fitur `Segera` (`AGENTS.md §4A.4`):** `Komunitas Belajar` tetap non-aktif (`aria-disabled="true"`) hingga disetujui secara eksplisit pada roadmap.
3. **Loopback-Only Docker (`AGENTS.md §3A.6`):** Seluruh port kontainer tetap terikat ke `127.0.0.1`; terminasi TLS publik disediakan sebagai templat terpisah pada `infrastructure/proxy/Caddyfile.production` dan `infrastructure/proxy/nginx-production.conf`.

---

## 4. Gerbang Manusia yang Tetap Terbuka Sebelum Promosi Produksi (`TASK-012`)

Sesuai `docs/readiness/TASK-012-PRODUCTION-READINESS.md`, keputusan rilis tetap **NO-GO / PRODUCTION HOLD** sampai pemilik rilis manusia menyelesaikan dan menandatangani:
- [ ] Eksekusi CI terproteksi (SAST `gosec`, `govulncheck`, `Gitleaks`, Trivy FS/Config/4 Image, SBOM) pada commit rilis final.
- [ ] Pengadaan domain produksi, sertifikat TLS, dan rotasi seluruh rahasia melalui secret manager instansi (`D-012-02`, `D-012-03`).
- [ ] Uji E2E SSO tiga-origin (`Portal` ↔ `Admin` ↔ `Moodle`) dan uji degradasi Moodle pada lingkungan **staging** ber-HTTPS (`D-012-09`).
- [ ] Persetujuan resmi RPO/RTO, destinasi backup terenkripsi jarak jauh, dan drill restore pada target staging terisolasi (`D-012-04`).
- [ ] Konfigurasi penerima alert on-call eksternal (`Alertmanager`) dan uji pengiriman notifikasi (`D-012-07`).
- [ ] Persetujuan eksplisit manusia: `APPROVE TASK-012 PRODUCTION RELEASE` (`D-012-12`).
