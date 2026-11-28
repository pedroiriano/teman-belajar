# Pemulihan kandidat teknologi Teman Belajar

Status saat ini **BLOCKED_RESTORE_TARGET**. Pemilik lingkungan belum menyediakan target, sumber cadangan yang disetujui, maupun RPO/RTO. Pemeriksaan langsung Portal memakai transaksi baca saja. Dump dan restore di Docker dilakukan dengan data sintetis yang berada di tmpfs.

## Ruang lingkup persetujuan restore

Isi nama pemilik dan pengganti tiap domain, identitas target yang terisolasi, referensi cadangan, izin akses, waktu mulai/berakhir, dan jendela cutover. Pemilik produk dan infrastruktur menetapkan target RPO/RTO per domain. Siapkan kapasitas untuk data, indeks, WAL, ruang temporer, dan satu cadangan tambahan. Ukur kapasitas dan waktu pada target sebelum menetapkan komitmen. Simpan artefak terenkripsi di penyimpanan milik organisasi dengan ACL minimal, masa simpan, audit akses, dan pengelolaan kunci terpisah. Rekam SHA-256, waktu snapshot, versi, manifest jumlah aset, titik konsistensi antar layanan dan uji keterbacaan.

| Domain | Penanggung jawab yang perlu ditunjuk | Cadangan dan bukti |
|---|---|---|
| Portal PostgreSQL | Operator Portal DBA | Dump/backup konsisten serta konfigurasi dan peran yang diperlukan. Catat checksum, per versi schema, jumlah pendaftaran dan status kuota, serta kunci rekonsiliasi yang disamarkan. |
| Moodle | Operator LMS dan DBA Moodle | Snapshot konsisten DB melalui prosedur operator, kode dan checksum plugin, serta `moodledata` di titik yang sama. Validasi data lewat Site Administration, CLI resmi dan adapter/plugin. |
| Keycloak | Operator IAM | Backup konsisten DB dan konfigurasi/provider yang cocok. Ekspor realm dapat menjadi bukti pelengkap. Simpan konfigurasi sensitif dan secret melalui pemilik IAM. |
| Objek dan media | Operator storage dan Portal DBA | Arsip objek dengan bucket, key, versi, MIME, ukurannya, SHA-256 dan metadata yang relevan, serta pemetaan ke metadata Portal dari snapshot yang sama. |
| Redis dan indeks | Operator runtime | Salinan AOF/RDB setelah metode snapshot yang konsisten disetujui. Simpan konfigurasi dan bukti reindex Meilisearch dari Portal, termasuk penghapusan referensi arsip. |
| Konfigurasi dan observability | Operator infrastruktur | Digest dan konfigurasi redacted. Backup konfigurasi rahasia melalui vault. Catat provisioning dashboard, aturan alert, kebutuhan retensi, dan batas downtime data observability. |

## Drill pada target terisolasi

1. Gunakan jaringan, domain/TLS, kredensial, volume, dan database terpisah. Tutup akses keluar. Arahkan SMTP/webhook ke sink yang disetujui. Jadikan salinan cadangan sumber baca saja. Catat versi dan digest target sebelum restore.
2. Pulihkan database sesuai mayor asal terlebih dahulu. Untuk upgrade mayor, gunakan data directory lain dengan `pg_dump` / `pg_restore` atau jalur resmi `pg_upgrade --check` yang disetujui operator. Pertahankan snapshot asal. Uji open database, role, ekstensi, collation dan invariant bisnis.
3. Bandingkan ledger Portal dan daftar SQL kanonis yang sudah dibekukan. Pastikan 034 hadir, ruang lingkup 036 sesuai keputusan rilis, serta setiap versi dan SHA-256 cocok. Hentikan proses jika ada berkas hilang, checksum berbeda atau ledger di luar manifest. Jalankan migrator strict dua kali. Periksa transaksi kuota, pendaftaran ganda/idempotensi, dan bahwa percobaan kedua tidak menambah baris atau mengubah rekaman. Gunakan nilai agregat dalam laporan.
4. Pulihkan Moodle dan identitas pada cakupan yang disetujui. Bandingkan versi dan plugin, uji hak akses, progres, gradebook, cron, bahasa, serta PDF sertifikat pemilik dari sesi baru melalui alur resmi. Uji SSO dan MFA/passkey lintas Portal–Admin–Moodle setelah izin identitas diberikan.
5. Pulihkan media dan cocokkan daftar kunci, metadata, bytes dan SHA-256. Uji object kosong dan multipart, akses privat, akses dengan service account berhak minimum, dan pemetaan ke database Portal. Uji Redis restart dan format data yang dipilih. Reindex Search dari data otoritatif, lalu uji konten terbit dan penghapusan setelah arsip.
6. Catat selang snapshot yang memenuhi RPO dan durasi pemulihan sampai layanan memenuhi penerimaan yang ditandatangani. Uji rollback dengan artefak dan salinan data yang cocok. Libatkan penanggung jawab terpisah untuk memutuskan penerimaan.

## Paket keputusan dan rollback

| Kelompok | Perubahan yang diajukan | Syarat maju dan kriteria rollback |
|---|---|---|
| Portal/Admin/API/worker | Aktivasi digest kandidat pada staging | Gunakan manifest yang sama. Simpan manifest dan digest sebelumnya. Jika ada regresi kontrak atau kesehatan, alihkan kembali image hanya bila schema kompatibel. Jika schema sudah maju, gunakan pemulihan terisolasi dan rekonsiliasi tulis yang disetujui sebelum perubahan jalur. |
| PostgreSQL/Redis/Search | Mulai patch jalur lama atau upgrade pada data directory baru | Cadangkan format asal. Restore AOF/RDB pada versi target dan cek pada salinan. Untuk Search gunakan reindex ke target baru dan cocokkan jumlah serta hasil. Pada masalah kuota, checksum, AOF, indeks atau performa, hentikan dan arahkan kembali ke sumber asal setelah dampak write baru direkonsiliasi. |
| Moodle | Uji kandidat 5.3.1/PHP 8.3 paket Ubuntu 24.04 LTS dan PostgreSQL ≥17 | Kunci kode core/plugin, DB, `moodledata`, dan konfigurasi Apache/router pada satu recovery point. Uji pemasangan yang memuat Custom Certificate 5.3.5, Zoom 5.5.1 dan plugin internal, serta jalankan scan atas digest final. Jika gagal, pulihkan komponen dan data yang seversi lalu uji kembali gradebook/PDF. Pemakaian image lama dengan CVE untuk recovery memerlukan keputusan pemilik dan batas waktu. |
| Keycloak | Target 26.8.2 dengan digest pada indeks kandidat | Operator IAM meninjau upgrade guide dari 22.0.5, Java/providers/database yang didukung, perubahan sesi dan token, serta ekspor inventaris role. Gunakan database baru. Kegagalan login, MFA/passkey, role atau logout menghentikan cutover. Pulihkan database dan konfigurasi yang cocok dengan binary lama serta jalankan E2E. Perubahan memerlukan `OVERRIDE IDENTITY BOUNDARY` yang menyebut target dan lingkup. |
| S3 | Evaluasi RustFS 1.0.6 sebagai alternatif untuk MinIO | Setelah izin pemilik, uji adapter Go, multipart, service account least privilege, storage encryption dan recovery pada target terisolasi. Copy dengan daftar sumber, checksum dan audit. Cutover sesudah pemeriksaan semua objek dan freeze/rekonsiliasi write. Pada mismatch/403 tak terduga, arahkan kembali pembacaan/tulis setelah volume asal dan delta write aman. |
| Observability | Kandidat Collector, Loki, Tempo, Prometheus dan Grafana | Uji dashboard dan alert dengan penerima organisasi, retensi serta tiga sinyal. Jika telemetry hilang atau biaya/latensi melewati batas, pulihkan provisioning/image sebelumnya dengan volume yang kompatibel. |
| Host Windows/Docker | Docker Desktop 4.100.0, Engine 29.10.0, Compose bundel 5.7.1. Compose 5.8.0 dipertimbangkan terpisah jika disetujui operator | Verifikasi ulang checksum installer resmi dan bundel. Nyatakan jendela restart, owner WSL/Windows, dua proyek Compose serta container tanpa label proyek yang terdeteksi. Catat kondisi awal, siapkan versi installer lama dan prosedur pemulihan backup host. Setelah restart, periksa koneksi Docker, semua layanan per proyek, health dan binding. |

Gunakan [rencana staging yang berlaku](STAGING-RESTORE-PLAN-20261021.md) dan [gerbang produksi](PRODUCTION-RELEASE-GATE.md) untuk otorisasi. Jalur Keycloak mengikuti [panduan upgrade resmi](https://www.keycloak.org/docs/latest/upgrading/index.html). Jalur Moodle mengikuti [persyaratan Moodle 5.3](https://moodledev.io/general/releases/5.3).

Untuk staging Moodle, gunakan digest terpilih dan checksum `moodle-router.conf` dari manifest. Fixture memasang konfigurasi Apache sebagai mount baca saja dan memakai Moodle pada root domain. Operator menyesuaikan base path untuk staging, menjalankan cek resmi router melalui hostname nyata, lalu mengaktifkan `$CFG->routerconfigured` hanya bila rute berhasil melalui Apache dan proxy staging. Uji kembali akses rute resmi, penolakan pada rute tidak dikenal, SSO, dan unduh sertifikat. [Panduan router Moodle 5.3](https://docs.moodle.org/503/en/Configuring_the_Router)
