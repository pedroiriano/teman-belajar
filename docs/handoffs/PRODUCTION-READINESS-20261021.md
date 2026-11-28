# Handoff kesiapan produksi — 21 Oktober 2026

**NO-GO produksi.** Kandidat lokal `rc-local-20261021` tersedia; belum layak
dipromosikan ke staging publik/produksi sebelum remediasi keamanan dan
persetujuan lingkungan. Tidak ada Git atau deployment produksi.

Rujukan lengkap:

- [Matriks seluruh AC dan keputusan TASK-012](../readiness/PRODUCTION-CANDIDATE-20261021.md).
- [Proposal staging/restore/rollback](../runbooks/STAGING-RESTORE-PLAN-20261021.md).
- Checkpoint `.tmp/production-readiness-20261021/`, indeks `evidence-index.json`.

Perubahan hanya empat file Admin: transisi Knowledge mengikuti policy existing,
error di dalam modal, error pemuatan katalog terlihat dan dapat dicoba lagi.
Role/backend/IAM tidak diubah. API dan Portal identik dengan baseline menengah;
perbaikan tinggi/menengah dipertahankan. Tidak ada migrasi baru;38 checksum cocok,
036 tetap dikecualikan.

PASS affected build/lint/typecheck, regresi UI dan domain terarah, guard UI,
QA browser berakun draf→dialog Peninjauan→Batal. Dua image Admin rollback/final
berhasil bootstrap terisolasi dan menolak BFF anonim401; bukan restore/staging
drill. Tidak mengonfirmasi mutasi artikel QA atau mengubah nilai peserta.

Scan offline mengidentifikasi HIGH/CRITICAL aplikasi/infrastruktur; cache CVE
2 Oktober sudah lama. Tersedia16 laporan image lengkap dan satu OS-only
Keycloak beserta SBOM; Java belum tercakup. Temuan belum diterima sebagai risiko
atau diremediasi. Tidak menjalankan audit online atau upgrade sampingan.

Human input berikut dikonfirmasi belum tersedia: staging/domain/owner/akses,
target restore dan RPO/RTO, SMTP serta alert receiver. Protected CI kandidat
adalah `BLOCKED_CI_WITHOUT_APPROVAL`. Review akses, compatibility/security,
secret custody, publisher scope dan final release approval tetap terbuka.

Lanjutkan dari manifest/digest checkpoint ini. Jangan membangun seluruh working
source, mengaktifkan036, memakai env lokal sebagai produksi, atau rollback API/
Portal ke pre-medium yang mengembalikan bug arsip/cache. Untuk remediasi versi,
ajukan patch terkontrol tersendiri dengan kedua frontend tetap sinkron dan
izin khusus jika menyentuh Moodle/IAM.
