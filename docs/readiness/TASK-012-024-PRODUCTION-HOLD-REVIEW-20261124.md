# Tinjauan Sisa Daftar Periksa `PRODUCTION HOLD` — TASK-012 & TASK-024

**Tanggal Tinjauan:** 24 November 2026 (Asia/Jakarta)  
**Status Rilis:** **PRODUCTION HOLD — HUMAN RELEASE DECISION REQUIRED (NO-GO)**  
**Rujukan Kanonis:** `tasks/TASK-012-production-readiness.md`, `docs/readiness/TASK-012-PRODUCTION-READINESS.md`, `docs/readiness/TASK-024-POST-EXPANSION-RELEASE-GATE.md`, `docs/readiness/TECHNOLOGY-UPGRADE-CLOSEOUT-20261123.md`, `docs/runbooks/PRODUCTION-RELEASE-GATE.md`

---

## 1. Status Ringkas Kedua Gerbang

| Gerbang | Status Saat Ini | Makna Operasional |
|---|---|---|
| **TASK-024** *(Post-Expansion Release Gate — TASK-013–023)* | **DONE — DELTA AUDIT PASS** | Seluruh ekspansi fitur pasca-TASK-012, UI vendor kanonis (Techwind/Cuba), persistensi operasional, dan integritas arsitektur telah lulus audit delta. Sesuai `AGENTS.md` Rule 12B, status ini **tidak menggantikan atau melonggarkan** `PRODUCTION HOLD` TASK-012. |
| **TASK-012** *(Production Readiness Gate)* | **IN PROGRESS — PRODUCTION HOLD (NO-GO)** | Verifikasi lokal sudah hijau (19 service Compose sehat, migrasi hingga `040` lulus checksum strict, scan offline 5 image aplikasi & Moodle Ubuntu 0 HIGH/CRITICAL, metrik SLA Editorial & Integrasi aktif), namun **gerbang eksternal non-lokal dan keputusan pemilik manusia masih terbuka**. |

---

## 2. Daftar Periksa Acceptance Criteria TASK-012 (Kondisi Terkini 24 Nov 2026)

| AC | Kriteria | Bukti Lokal Terpenuhi | Sisa Penghalang (`PRODUCTION HOLD`) | Pemilik Tindakan |
|---|---|---|---|---|
| **AC-01** | Critical User Journeys E2E | Browser E2E lokal (Portal, Admin, Native UI 12 rute publik, Moodle, KIP/PDP Shield) **PASS**. | **BLOCKED_STAGING:** Belum dijalankan pada lingkungan staging produksi-serupa (HTTPS, multi-origin, dua role) dengan paket bukti bertanda tangan. | QA + Release Owner |
| **AC-02** | Backup + Restore Drill | Runbook tersedia; uji `pg_dump/pg_restore` sintetis pada tmpfs + checksum ledger **PASS**. | **BLOCKED_RESTORE_TARGET:** Belum ada target restore terisolasi yang disetujui untuk data aktual Portal & Moodle beserta penetapan RPO/RTO resmi. | DB Owner + DevOps |
| **AC-03** | Security & Vulnerability Gate | Scan offline Trivy 0.76.2 atas 5 image aplikasi & kandidat Moodle Ubuntu **0 HIGH/CRITICAL**; gosec/lint/no-orange/governance **PASS**. | **BLOCKED_CI_WITHOUT_APPROVAL:** Manifest image infrastruktur final (termasuk keputusan Keycloak 22.0.5 vs 26.8.2) & protected CI pada revisi rilis beku belum ditutup. | Security Approver |
| **AC-04** | Performance Baseline & SLO | Probe lokal read-only lulus (p95 < 5 ms, error 0%); target SLA Integrasi & Editorial (48 jam) sudah terintegrasi di API & Admin. | **BLOCKED_STAGING:** Beban uji representatif pada staging & pengesahan SLO produk resmi oleh Product/SRE owner belum dilakukan (localhost bukan bukti kapasitas produksi). | Product Owner + SRE |
| **AC-05** | SSO Portal ↔ Admin ↔ Moodle | E2E lokal lintas SSO/SLO PASS; batas IAM/Keycloak dijaga utuh (Rule 2A). | **BLOCKED_STAGING:** Verifikasi HTTPS, domain cookie, reverse proxy, silent login & 3-origin logout di staging belum dieksekusi. | Identity Owner + QA |
| **AC-06** | Moodle Unavailable Degradation | Unit/integration test adapter timeout/unavailable + circuit breaker 3-failure Health Center **PASS**. | **BLOCKED_STAGING:** Simulasi outage & recovery terkontrol pada staging beserta verifikasi notifikasi/alert pengguna belum dijalankan. | DevOps + Moodle Owner |
| **AC-07** | Monitoring, Alerts & Runbook | Prometheus, Grafana, Loki, Tempo, OTel Collector & aturan alert (`API_Unavailable`, dll.) **PASS lokal**. | **BLOCKED_NO_RECEIVER:** Belum ada penerima alert eksternal (Alertmanager/on-call receiver), uji kirim/acknowledgement, dan kebijakan retensi produksi. | SRE / Ops Owner |
| **AC-08** | Rollback Procedure Tested | Runbook `ROLLBACK.md` & prosedur rollback forward-only/ingress terdokumentasi lengkap. | **BLOCKED_RESTORE_TARGET:** Latihan rollback nyata dengan image digest immutable pada staging belum dilakukan. | DevOps + Release Owner |
| **AC-09** | Access & Role Review Signed Off | Model RBAC server-side deny-by-default & Audit Center terverifikasi. | **BLOCKED_HUMAN_ACCESS_REVIEW:** Inventaris akun, peran, dan hak akses otoritatif belum ditandatangani Security Owner. | Security Owner |
| **AC-10** | Moodle Launch Compatibility | Kandidat Ubuntu 24.04 + PHP 8.3 + Zoom 5.5.1 + CustomCert 5.3.5 lulus uji sintetis lokal. | **PENDING_LAUNCH_REVIEW:** Penguncian versi final Moodle/PHP/PostgreSQL, kematangan plugin `local_temanbelajar` (saat ini alpha), dan advisory vendor sesaat sebelum peluncuran. | Moodle Owner |

---

## 3. Matriks Keputusan Manusia yang Wajib Ditutup Sebelum `GO` (`D-012-01` s.d. `D-012-12`)

1. **Tata Kelola & Lingkungan (`D-012-01`, `D-012-02`, `D-012-03`):**
   - Aktifkan `enforce_admins` & kewajiban review pada branch protection `main`.
   - Tetapkan target infrastruktur produksi, domain, jendela rilis, serta nama pemilik peran (*Release, Security, DB, Moodle, Ops*).
   - Lakukan rotasi secret produksi melalui *secret manager* resmi (bukan lewat Git/log).
2. **Keandalan, Keamanan & SLA (`D-012-04`, `D-012-06`, `D-012-07`, `D-012-08`):**
   - Sahkan target **RPO/RTO** (rekomendasi awal: RPO 24 jam, RTO 4 jam) dan jalankan *restore drill* data aktual.
   - Sahkan target **SLO/SLA** (Editorial 2×24 jam, API p95 ≤ 750 ms, Keycloak ≥ 99,9%, Moodle Sync ≤ 15 menit) dan hubungkan receiver alert on-call.
   - Sahkan daftar pengecualian keamanan (jika ada) dan rencana upgrade/mitigasi image infrastruktur (termasuk keputusan terpisah terkait Keycloak jika memerlukan `OVERRIDE IDENTITY BOUNDARY`).
3. **Staging, Moodle & Keputusan Akhir (`D-012-05`, `D-012-09`, `D-012-10`, `D-012-11`, `D-012-12`):**
   - Pastikan migrator produksi berjalan dalam mode `strict`.
   - Putuskan cakupan *Moodle event publisher* (`D-012-10`: implementasi terpisah atau dinonaktifkan eksplisit saat peluncuran awal).
   - Jalankan UAT staging lintas SSO + uji outage Moodle + drill rollback.
   - **Keputusan Akhir (`D-012-12`):** Persetujuan eksplisit manusia **`APPROVE TASK-012 PRODUCTION RELEASE`**. Tanpa keputusan ini, status tetap **NO-GO / PRODUCTION HOLD**.
