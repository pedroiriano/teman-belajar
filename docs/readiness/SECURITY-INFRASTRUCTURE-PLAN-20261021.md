# Rencana remediasi infrastruktur dan Moodle — 21 Oktober 2026

**PROPOSAL; tidak ada upgrade infrastruktur/Moodle atau perubahan nilai yang dijalankan.**

Bukti input adalah digest runtime dan scan sebelumnya pada checkpoint produksi. Sebelas image infrastruktur yang tidak berubah mempertahankan laporan dengan DB CVE2 Oktober; freshness terbatas. Keycloak telah dipindai ulang secara offline menggunakan DB CVE dan Java21 Oktober setelah izin unduhan publik diberikan. Temuan merupakan package presence, bukan bukti eksploit. Tidak menerima risiko atau menyebut versi tua otomatis EOL.

| Komponen aktual | Temuan contoh / patch package tersedia pada scanner | Exposure dan applicability yang harus ditinjau | Pemilik / persetujuan |
|---|---|---|---|
| `getmeili/meilisearch:v1.6.2` | HIGH CVE-2025-26519: `musl` 1.2.3-r3 → 1.2.3-r4 | Port host loopback atau internal Compose; tetap tinjau akses antarservice, endpoint yang aktif dan dependency yang benar-benar digunakan. Private exposure bukan penutupan CVE. | Search owner + SRE; perubahan versi/backup/rollback disetujui terpisah |
| `grafana/grafana:11.1.0` | CRITICAL GHSA-r277-6w6q-xmqw: `github.com/getkin/kin-openapi` v0.122.0 → 0.144.0 | Port host loopback atau internal Compose; tetap tinjau akses antarservice, endpoint yang aktif dan dependency yang benar-benar digunakan. Private exposure bukan penutupan CVE. | SRE/Grafana owner; perubahan versi/backup/rollback disetujui terpisah |
| `grafana/loki:3.1.0` | CRITICAL CVE-2026-33186: `google.golang.org/grpc` v1.62.1 → 1.79.3 | Port host loopback atau internal Compose; tetap tinjau akses antarservice, endpoint yang aktif dan dependency yang benar-benar digunakan. Private exposure bukan penutupan CVE. | SRE; perubahan versi/backup/rollback disetujui terpisah |
| `grafana/tempo:2.5.0` | CRITICAL CVE-2026-31789: `libcrypto3` 3.3.0-r2 → 3.3.7-r0 | Port host loopback atau internal Compose; tetap tinjau akses antarservice, endpoint yang aktif dan dependency yang benar-benar digunakan. Private exposure bukan penutupan CVE. | SRE; perubahan versi/backup/rollback disetujui terpisah |
| `minio/minio:RELEASE.2023-08-09T23-30-22Z` | CRITICAL CVE-2026-33186: `google.golang.org/grpc` v1.57.0 → 1.79.3 | Port host loopback atau internal Compose; tetap tinjau akses antarservice, endpoint yang aktif dan dependency yang benar-benar digunakan. Private exposure bukan penutupan CVE. | Storage owner + SRE; perubahan versi/backup/rollback disetujui terpisah |
| `otel/opentelemetry-collector-contrib:0.106.1` | CRITICAL CVE-2024-41110: `github.com/docker/docker` v26.1.4+incompatible → 23.0.15, 26.1.5, 27.1.1, 25.0.6 | Port host loopback atau internal Compose; tetap tinjau akses antarservice, endpoint yang aktif dan dependency yang benar-benar digunakan. Private exposure bukan penutupan CVE. | SRE; perubahan versi/backup/rollback disetujui terpisah |
| `postgres:15.15-alpine` | CRITICAL CVE-2026-31789: `libcrypto3` 3.5.4-r0 → 3.5.6-r0 | Server DB berbeda kepemilikan; contoh CVE dapat berada di OS/helper binary, bukan PostgreSQL engine. Review advisory engine dan base image secara terpisah. | Portal DBA + IAM DB owner; perubahan versi/backup/rollback disetujui terpisah |
| `postgres:16.14-alpine` | CRITICAL CVE-2025-68121: `stdlib` v1.24.6 → 1.24.13, 1.25.7, 1.26.0-rc.3 | Server DB berbeda kepemilikan; contoh CVE dapat berada di OS/helper binary, bukan PostgreSQL engine. Review advisory engine dan base image secara terpisah. | Moodle DBA; perubahan versi/backup/rollback disetujui terpisah |
| `prom/prometheus:v2.53.1` | CRITICAL CVE-2024-41110: `github.com/docker/docker` v26.1.3+incompatible → 23.0.15, 26.1.5, 27.1.1, 25.0.6 | Port host loopback atau internal Compose; tetap tinjau akses antarservice, endpoint yang aktif dan dependency yang benar-benar digunakan. Private exposure bukan penutupan CVE. | SRE; perubahan versi/backup/rollback disetujui terpisah |
| `quay.io/keycloak/keycloak:22.0.5` | Scan21 Oktober:115 HIGH/8 CRITICAL entri, termasuk CRITICAL CVE-2026-75595 `io.netty:netty-handler`4.1.100.Final →4.1.137.Final atau4.2.17.Final menurut scanner |42 package OS dan450 package Java terinventarisasi; entri dapat berulang antarJAR/advisory alias. SSO aktif; tidak mengubah realm/client/binary/library vendor. Target harus dipilih sebagai rilis Keycloak yang didukung, bukan mengganti JAR langsung. | IAM + security; perubahan versi/backup/rollback dan OVERRIDE IDENTITY BOUNDARY khusus |
| `redis:7.4.9-alpine` | HIGH CVE-2026-45447: `libcrypto3` 3.3.7-r0 → 3.3.7-r1 | Port host loopback atau internal Compose; tetap tinjau akses antarservice, endpoint yang aktif dan dependency yang benar-benar digunakan. Private exposure bukan penutupan CVE. | SRE; perubahan versi/backup/rollback disetujui terpisah |

## Pemilihan target versi dan dukungan vendor

- Versi contoh fix di atas adalah versi package di dalam image, **bukan** tag image vendor yang dapat langsung dipasang. Jangan menyamakan patch gRPC di binary vendor dengan upgrade satu package pada container yang sedang berjalan.
- Pemilik memilih stable vendor image yang masih didukung dan mencakup fix, memverifikasi release notes/advisory resmi serta exact digest pada saat persetujuan. Jika tidak tersedia pada jalur saat ini, minta izin migrasi mayor/minor; jangan rebuild atau memodifikasi binary vendor diam-diam.
- PostgreSQL15/16 ditinjau terhadap [version policy](https://www.postgresql.org/support/versioning/) dan [security advisories](https://www.postgresql.org/support/security/). Major support tidak berarti minor patch yang terpasang sudah aman.
- Status dukungan komersial/kontrak organisasi untuk Grafana, MinIO, Keycloak dan komponen observability belum diserahkan; belum diverifikasi, bukan dianggap tidak didukung. Usia image dan temuan compiler/library sudah cukup menjadi blocker review.
- Review vendor: [Grafana advisories](https://grafana.com/security/security-advisories/), [Keycloak advisories](https://github.com/keycloak/keycloak/security/advisories), [MinIO advisories](https://github.com/minio/minio/security/advisories), [Redis advisories](https://github.com/redis/redis/security/advisories). Link adalah sumber penutupan yang harus diperiksa pada pilihan target, bukan klaim semua advisory sudah diperiksa.

## Dampak, backup dan rollback yang harus disetujui

| Kelompok | Persiapan dan risiko | Batas rollback |
|---|---|---|
| Portal DB + Keycloak logical DB | Dump konsisten kedua logical DB, owners/privileges, checksum ledger, target restore terpisah; secret terenkripsi | Jangan restore-over-live atau turun major; uji kompatibilitas di isolated target |
| Moodle DB/app/data/plugin | Backup satu checkpoint lintas DB dan filedir; freeze/grade implications ditinjau pemilik Moodle | App rollback saja dapat tidak kompatibel setelah upgrade schema; perlu prosedur recovery yang disetujui |
| MinIO | Backup objects/metadata, sample checksum/reference; pastikan fitur format disk dan bucket kompatibel | Tidak menghapus volume atau menganggap tag image lama dapat membaca format storage baru |
| Redis/search | Telaah persistence/queue; index boleh dibangun dari source otoritatif dengan idempotensi | Cache bukan backup pendaftaran/progres; pertahankan pending jobs dan reconciliation |
| Observability | Export config/dashboard/rules, retensi dan resource; synthetic alert sesuai penerima yang disetujui | Jangan kehilangan metrik/log saat promosi; active receiver belum tersedia |
| Keycloak | Realm/client/keys/DB backup melalui IAM owner; review session dan redirects di staging HTTPS | Perubahan memerlukan OVERRIDE IDENTITY BOUNDARY khusus; tidak ditutupi oleh izin patch aplikasi |

## Moodle5.2.2 dan gradebook

[Moodle5.2.3](https://moodledev.io/general/releases/5.2/5.2.3) mencatat MDL-89497: perbaikan freezing kalkulasi grade yang terkena perubahan5.2.2. Minimum mayor PHP8.3/PG16 yang terpenuhi tidak menutup masalah ini. Tidak menjalankan upgrade, regrade, freeze/unfreeze atau query database Moodle dari Portal.

Pilihan yang diajukan kepada Moodle owner:
1. Tinjau konfigurasi grade penalty/multiplicator/offset dan potensi dampak melalui UI/API Moodle yang berwenang. Catat hasil tanpa membagikan nilai/PII di evidence umum; applicability pada peserta nyata belum dipastikan.
2. Setelah target restore dan izin tersedia, clone backup terisolasi, uji stable patch5.2 yang dipilih pemilik (5.2.3 memuat fix ini; jangan menganggapnya otomatis patch terbaru), plugin0.4.8 dan sertifikat di staging.
3. Review release notes, freezing/recalculation semantics, backup bersama DB/app/data dan rollback sebelum meminta izin upgrade aktual. Kebutuhan regrade atau koreksi nilai adalah keputusan terpisah; tidak otomatis termasuk upgrade.
4. Verifikasi kelulusan formal, transkrip dan certificate ownership di fixture sintetis, tanpa menerbitkan sertifikat resmi atau mengubah riwayat peserta.

## Input minimum untuk eksekusi lanjutan

Urutan proposal: security owner menelaah temuan CRITICAL pada IAM/storage/observability dan advisory Moodle; tiap owner memilih target vendor dan digest; DBA menyiapkan checkpoint backup lengkap; baru ajukan persetujuan upgrade dan drill staging terisolasi. Tidak ada target upgrade yang dianggap disetujui oleh dokumen ini. Bukti exact report/SBOM/digest dan usia database berada pada checkpoint `security-remediation-20261021/security-summary.json` dan `inherited-materials.json`. Tambahkan healthcheck Compose untuk delapan service yang saat ini belum memilikinya dalam tugas operasional terpisah; kedua worker sudah menyediakan heartbeat aplikasi yang berhasil diperiksa.

Tetap gunakan proposal staging/restore sebelumnya. Yang belum tersedia: host/owner/domain HTTPS/akses, target restore/RPO/RTO/key custody, penerima SMTP/alert/on-call, SLO dan window load/fault. Tidak meminta ulang seluruh data yang sudah dijawab belum tersedia. Human menunjuk pemilik dan menyetujui exact target/manifest sebelum tindakan. Protected CI dan go-live tetap terpisah; tidak ada deployment produksi.
