# Handoff remediasi keamanan — 21 Oktober 2026

**Remediasi aplikasi lokal selesai. Produksi tetap NO-GO.**

Kandidat `.tmp/security-remediation-20261021/` (`rc-security-20261021`) berasal
dari kandidat produksi lokal sebelumnya. Next/eslint16.3.8, Sharp0.35.5,
source-map-js1.2.2, Go1.26.9, gRPC1.83.2 serta grup transitif Go yang disetujui
telah diterapkan. Kelima image aplikasi final0 HIGH/CRITICAL pada scan offline
DB21 Oktober. Keycloak memiliki115 HIGH/8 CRITICAL entri; infrastruktur lain
tetap memakai laporan baseline dengan batas freshness. Tidak menerima risiko.

PASS build/lint/typecheck/no-cache npm ci frontend,10 package Go terarah,
regresi frontend terpilih, native AVIF, UI/governance guards, smoke/deny anonim,
38 checksum migrasi.036 tidak ikut;1605 dari1616 file snapshot identik.
Lima aplikasi lokal sudah berjalan dengan digest yang sama dengan scan;
13 container lain dipertahankan. Data/nilai/Moodle/IAM tidak diubah.

Browser Portal final dirender; QA Admin berakun belum terverifikasi karena sesi
expired/koneksi browser diblokir. Tidak menyamakan HTTP200 shell dengan login
atau kelulusan UAT. Batas dan seluruh AC/D-012 ada pada
[matriks final](../readiness/SECURITY-REMEDIATION-20261021.md).

Arsip source/image, manifest/checksum/SBOM/provenance lokal, pinned Compose dan
rollback tersedia melalui evidence-index.json. Provenance unsigned, tanpa Git
atau protected CI (`BLOCKED_CI_WITHOUT_APPROVAL`). Rollback lama kompatibel bisnis
tetapi memulihkan CVE lama; bukan opsi produksi yang aman.

Tindak lanjut: security/owner meninjau
[proposal infra/Moodle](../readiness/SECURITY-INFRASTRUCTURE-PLAN-20261021.md),
menyediakan target staging/restore dan menerima rencana operasional melalui
approval terpisah. Staging/RPO/RTO/SMTP/alert belum tersedia. Tidak ada upgrade
infra, regrade, perubahan IAM, restore-over-live, Git atau deployment produksi.
