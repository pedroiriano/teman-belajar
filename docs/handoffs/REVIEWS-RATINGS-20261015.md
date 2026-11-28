# Ulasan dan rating — 15 Oktober 2026

## Alur dan perbaikan

| Area | Temuan | Perbaikan |
| --- | --- | --- |
| Microlearning/Pusat Pengetahuan | Komponen terpisah, pemuatan rating gagal diam-diam, tidak ada hapus rating, kontrol bintang kurang aksesibel | Komponen rating bersama dengan radio native, fokus keyboard, timeout, pesan terlihat, nilai tersimpan dari API, dan hapus penilaian |
| Rating Microlearning backend | UI sudah menawarkan rating, tetapi empat operasi rating domain dan CHECK database masih hanya menerima knowledge; respons nyata 422 | Izinkan knowledge/microlearning pada rating domain dan migrasi khusus 037; batas nilai, identitas pemilik, satu rating per akun, dan materi published tetap diperiksa |
| Ulasan pelatihan Publik | Hanya halaman pertama dari API ditampilkan dan dipaginasi kembali di browser | Pagination, jumlah per halaman, filter bintang, dan urutan terbaru/tertinggi/terendah memakai API |
| Hasil operasi ulasan | Pesan berhasil hilang ketika form ditutup; kegagalan hapus bisa tersembunyi | Pesan sukses/error di luar form dan ringkasan dimuat ulang setelah perubahan |
| Admin | Hanya 20 ulasan pertama diambil; pagination/sort/total seolah mencakup seluruh dataset | Page/page_size/sort/direction dikirim ke server, total dari pagination API, pencarian bounded, refresh setelah moderasi/fokus dan setiap 30 detik pada tab terlihat |
| Metrik Admin | Statistik halaman pertama disebut statistik keseluruhan | Total sesuai filter dari server; rata-rata, status terbit/ditandai/disembunyikan diberi cakupan halaman secara eksplisit |
| Navigasi Admin | Tautan program mengarah ke origin Admin | Gunakan origin Publik dari konfigurasi server, bukan tebakan port |
| Moderasi | Mengedit ulasan hidden/flagged dapat mengembalikan status published | Domain mempertahankan status; UPSERT mempertahankan status database secara atomik dan mengembalikan identitas/status aktual |
| Validasi | Batas karakter dihitung sebagai byte dan judul dapat terpotong di tengah UTF-8 | Hitung karakter Unicode dan potong judul pada batas karakter |
| Keamanan BFF | POST/DELETE ulasan belum memakai perlindungan origin bersama dan timeout | Gunakan proxy engagement canonical, token server existing, no-store, timeout dan batas body; permintaan silang origin ditolak |
| Visibilitas | Lookup program untuk ulasan belum membatasi status publikasi | Baca publik dan kirim ulasan hanya untuk program published |

Rating numerik Microlearning/Pusat Pengetahuan terpisah dari ulasan teks pelatihan formal. Moderasi Admin tetap mengelola ulasan pelatihan. Enrolment, identitas, role dan keputusan kelulusan Moodle tidak diubah. Tidak menambahkan dependensi atau operasi Git. Hanya migrasi forward-only 037 untuk constraint rating yang diterapkan; migrasi keamanan akun 036 tetap belum diterapkan.

## Verifikasi

- PASS: test Go terarah domain, handler ulasan, dan allowlist sorting repository (`go test ... -run Test.*Review`). Termasuk hidden/flagged tetap berlaku setelah edit dan Unicode 5–2000 karakter. Pengujian ini tidak diklaim sebagai integrasi PostgreSQL nyata.
- PASS: `scripts/verify-reviews-behavior.mjs`: SSR pagination total 35, kontrol radio rating, route PUT/DELETE dengan ID impor, rating tidak valid, request tanpa token, proteksi origin POST, no-store, timeout dan query halaman diteruskan (mock upstream).
- PASS: typecheck kedua frontend; theme/no-orange Admin; vendor foundation kedua aplikasi dengan `--no-git`.
- Build awal menemukan aturan efek React; diperbaiki tanpa menonaktifkan guard. Hasil build final dan QA runtime dicatat pada evidence rilis.
- PASS: lint/typecheck/build Docker kedua frontend dan build API; rilis lokal healthy, HTTP Publik/Admin/API 200. Build API diulang hanya untuk temuan backend rating Microlearning dari QA runtime.
- PASS: regresi aplikasi engagement rating Microlearning: 1–5, update tanpa duplikasi, isolasi akun, agregat publik, delete, dan materi tidak terbit ditolak. OpenAPI YAML berhasil diparse dengan parameter rating knowledge/microlearning; target recent views tetap knowledge.
- PASS browser dan database melalui alur resmi: satu ulasan sementara pada program SPBE → tampil di Publik/Admin → disembunyikan Admin → daftar publik dan agregat menjadi 0 → diedit peserta → status tetap Disembunyikan moderator dan agregat tetap 0 → ulasan sementara dihapus. Tidak mengubah ulasan pengguna yang sudah ada.
- PASS browser rating Microlearning: GET awal average 0/count 0 → beri 4 bintang → average 4/count 1 → reload mempertahankan radio 4 → hapus penilaian sementara → kembali belum ada penilaian dan pesan berhasil. Progres belajar tidak disentuh. Visual kontrol rating terbaca dalam tema gelap pada viewport browser saat ini.
- PASS: ledger hanya menambahkan 037, constraint menerima dua jenis konten, dan 036 tidak diterapkan. Backup tabel rating dan ledger beserta SHA256 tersedia. Sebanyak 16 container di luar Web/Admin/API tidak berubah.

## Rilis lokal

Snapshot `.tmp/reviews-release-20261015/` berasal dari baseline yang sudah diterapkan: Portal dari perbaikan bookmark, Admin/API dari rilis pembelajaran. Hanya file ulasan/rating yang ditambahkan pada snapshot. Perubahan keamanan akun yang belum selesai di workspace tidak ikut diaktifkan.

Evidence: `source-manifest.json`, `runtime-before.txt`, `build-final.log`, `deploy.log`, `runtime-after.txt`, `qa-runtime.json`, `build-rating-api.log`, `migrate-rating.log`, `migration-rating-verified.txt`, `ratings-before.sql`, `ratings-backup-checksum.json`. Image rollback masing-masing service: `teman-belajar-{web,admin,api}:reviews-rollback-20261015`. Aktivasi hanya `web admin api` dengan `--no-deps`, kemudian API saja untuk perbaikan rating. Migrasi resmi dijalankan dari direktori terpilih berisi migrasi 001–035 dan 037 yang sudah diverifikasi checksum; file 036 sengaja dikecualikan. Tidak restart layanan identitas/Moodle/database. Rollback aplikasi tidak memerlukan penghapusan data rating atau pembalikan migrasi 037.
