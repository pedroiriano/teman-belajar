# Microlearning dan Jalur Belajar — 15 Oktober 2026

## Hasil dan batas rilis

Perbaikan aktif pada Docker lokal `api`, `admin`, dan `web`. Ketiganya healthy; 16 container lain mempertahankan ID sebelumnya. Tidak menjalankan Git, migrasi, rekonsiliasi Keycloak, atau upgrade plugin Moodle. Tidak mengubah konten/akun peserta nyata. Fixture integrasi Microlearning dibersihkan kembali setelah uji.

Pekerjaan account-security 14 Oktober masih BELUM SELESAI dan dipertahankan pada source asli. Rilis pembelajaran memakai snapshot `.tmp/learning-release-20261015` dengan baseline identity dari `.tmp/account-security-backup-20261014`. Snapshot mengembalikan hanya delta keamanan yang belum aktif; source pekerjaan keamanan tidak ditimpa. Endpoint keamanan baru tetap 404 setelah rilis. Jangan menjalankan build/recreate umum dari seluruh source sebelum pekerjaan keamanan tersebut selesai diverifikasi.

## Temuan dan perubahan

| Area | Penyebab | Perbaikan |
| --- | --- | --- |
| Video Microlearning | URL halaman YouTube/Vimeo diberikan ke pemutar file | Embed provider terpilih, pemutar file, resume metadata, tautan sumber, dan penanganan error |
| Resume | Penyimpanan ulang dapat menurunkan persentase | Upsert memakai maksimum progres tersimpan; respons mengembalikan nilai aktual; timestamp tetap pada replay identik |
| Panel belajar | Posisi/progres tidak memberi alur selesai yang jelas | Simpan posisi/progres, tandai aktivitas selesai, status belum tersimpan, kegagalan tidak menghapus perubahan, dan bookmark terpisah |
| Progres belum diketahui | Nilai nol bisa dianggap state sebelumnya | Nonaktifkan mutasi terkait sampai progres/bookmark berhasil dimuat |
| Form Admin | Durasi 1–60 tidak cocok dengan API 3–15; validasi terlambat | Rentang durasi benar dan validasi awal; wajib simpan form sebelum transisi status |
| Composer jalur | Prasyarat tidak dapat dipilih; penghapusan menyisakan referensi | Pemilih prasyarat per langkah, pembersihan referensi, validasi DAG dan langkah wajib |
| Kelulusan jalur | Persentase Moodle 100 dianggap selesai; evaluasi mengikuti urutan tampilan | Wajib state formal completed; DAG independen dari urutan; agregat belum tuntas maksimal 99% |
| Resolusi learner | Adapter hanya meneruskan subject | Username/email dari klaim tervalidasi ikut diteruskan ke adapter Moodle yang sudah ada |
| Rekomendasi | Langkah opsional dapat mendahului langkah wajib | Sarankan langkah wajib yang belum tuntas, terbuka, dan tersedia |
| Sumber editorial | Progres lama membuka materi yang sudah tidak terbit | Periksa publikasi sumber sebelum menghitung completion |
| Navigasi | Tidak ada konteks kembali dari Microlearning | Parameter jalur tervalidasi dan tautan kembali; tombol perbarui progres setelah Moodle |
| Sertifikat | UI membuat serial/sertifikat di browser tanpa otoritas penerbit | Hapus penerbitan semu; arahkan ke portofolio sertifikat resmi |

## Alur bisnis

Microlearning: draf → simpan → peninjauan → persetujuan → terbit. Peserta membaca/menonton, menyimpan aktivitas mandiri, dan melanjutkan dari posisi terakhir. Aktivitas Portal ini tidak menjadi kelulusan atau sertifikat formal Moodle.

Jalur Belajar: pilih sumber terbit → susun langkah wajib/opsional dan prasyarat → simpan → tinjau → setujui → terbit. Versi peserta tetap terikat; perubahan versi terbit memakai revisi. Progres keseluruhan hanya menghitung langkah wajib. Langkah wajib tidak boleh bergantung pada opsional. Kursus memakai completion Moodle, Microlearning memakai progres Portal, Pengetahuan memakai riwayat baca Portal, dan Webinar memakai adapter yang tersedia. Jalur editorial tidak lagi memanggil Moodle yang tidak diperlukan.

## Verifikasi proporsional

- PASS: domain Microlearning/Jalur Belajar dan handler terkait; regresi formal completion, DAG terbalik, prasyarat opsional, tanpa langkah wajib, dan identity mismatch sebelum binding.
- PASS: adapter meneruskan identity tervalidasi, tidak menganggap persentase sebagai formal completion, dan tidak memanggil dependency yang tidak dipakai.
- PASS: satu integrasi PostgreSQL authoring/publication/progress, termasuk replay tidak menurun, timestamp idempoten, dan isolasi peserta. `TEST_DATABASE_URL` benar-benar disediakan pada run final, bukan skipped.
- PASS: perilaku helper URL video, allowlist tautan jalur, dan composer.
- PASS: kontrak Microlearning/Jalur Belajar, foundation kedua frontend (`--no-git`), tema/no-orange Admin.
- PASS: lint, typecheck, dan production build kedua frontend di Docker; build API.
- PASS: sembilan HTTP smoke check termasuk katalog, detail publik, health, endpoint privat tanpa login 401, dan endpoint account-security tertunda 404.
- Browser: halaman Microlearning publik dimuat; shell dan tab workspace Admin dapat dibuka. Verifikasi pengisian/penyimpanan dengan akun belum selesai karena refresh token sesi QA lama ditolak Keycloak (`invalid_grant`); perlu login ulang. Tidak mengubah SSO atau akun untuk melewati kondisi ini.
- Data aktual: tiga Microlearning terbit dan nol Jalur Belajar terbit. Tidak membuat jalur contoh atau mengubah publikasi konten nyata untuk QA.
- Tidak menjalankan audit dependency online, full security scan, atau full E2E. Tidak menambah dependency.

## Evidence dan rollback lokal

Evidence: `.tmp/learning-release-20261015/build.log`, `deploy.log`, `runtime-checks.json`, `runtime-before.txt`, `runtime-after.txt`, `source-manifest.json`, dan `identity-baseline.json`.

Image sebelum rilis dipertahankan dengan tag `teman-belajar-{api,admin,web}:learning-rollback-20261015`. Bila perlu rollback, tag image masing-masing kembali ke `:local`, lalu gunakan wrapper `teman-belajar-docker.ps1` dengan Compose override snapshot dan `up -d --no-deps --wait api admin web`. Jangan memakai `-Action up` atau menjalankan migrasi/SSO untuk rollback ini.
