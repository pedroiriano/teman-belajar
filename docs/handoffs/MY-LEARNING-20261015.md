# Koleksi Saya — 15 Oktober 2026

## Cakupan dan temuan

| Bagian | Temuan | Perbaikan |
| --- | --- | --- |
| Lanjutkan pembelajaran | Pseudo-element dekorasi lebar penuh menjadi anak flex horizontal dan menyempitkan judul/tombol | Kartu Techwind tetap vertikal; isi dan aksi dipisahkan dengan grid responsif |
| Ringkasan | Jam belajar, distribusi topik, dan streak berasal dari angka contoh/inferensi | Tampilkan status Moodle, akses terakhir yang tercatat, dan jumlah sertifikat aktual |
| Status kursus | Belum dimulai dan progres tidak diketahui dicampur dengan sedang berjalan | Klasifikasi bersama, filter terpisah, dan penjelasan bahwa progres 100% belum sama dengan completion |
| Tanggal | Unix detik dibaca sebagai milidetik; tanggal pendaftaran dianggap tanggal selesai | Formatter detik dengan zona Asia/Jakarta; tanggal selesai yang tidak tersedia tidak diasumsikan |
| Sertifikat | Sertifikat sebagian menyembunyikan kursus selesai lain; kegagalan fetch dianggap kosong | Pisahkan error/kosong; tampilkan kursus selesai tanpa sertifikat tercatat; hapus klaim penerbitan yang tidak diketahui |
| Detail kursus | Nilai 0 tampil sebagai kosong; drawer terikat container dan request tidak berbatas waktu | Pertahankan 0, portal ke body, fokus/tutup stabil, timeout, data parsial, pagination nilai |
| Bookmark | Bagian hilang saat kosong/gagal dan tidak ada hapus bookmark | Anchor tetap, empty/error/loading independen, coba lagi, hapus bookmark melalui BFF resmi |
| Riwayat/rekomendasi | Error diam-diam dan judul kurang kontras pada mode gelap | State jelas per bagian, warna semantic, pagination, tautan materi tervalidasi |
| Proxy detail | Menggunakan access token mentah yang sudah kedaluwarsa | Pakai helper token server canonical dan timeout; tanpa mengubah alur SSO |
| Proxy bookmark | Origin dibandingkan dengan header host internal/proxy | Bandingkan dengan origin Publik terkonfigurasi; silang domain dan spoofed forwarded host tetap ditolak |
| ID konten bookmark/progres | ID tersimpan `77770001-0000-0000-0000-000000000003` diterima API tetapi ditolak pola UUID versi/varian di BFF sebelum request mencapai API | Validator sintaks UUID konten bersama mengikuti ID tersimpan yang diterima API; format rusak dan target di luar allowlist tetap ditolak |
| Navigasi | Target anchor hilang pada kondisi kosong dan terhalang header | ID bagian konsisten dan scroll margin; tombol/kartu membungkus pada layar sempit |

## Batas kontrak

`engagement_recent_views` saat ini hanya menerima Pusat Pengetahuan pada domain dan constraint database. Riwayat ditandai sebagai “Riwayat Baca Pusat Pengetahuan”. Microlearning tetap mendukung bookmark dan progres pada halaman materi. Tidak menambahkan request yang akan ditolak backend, tidak memperluas schema atau menjalankan migrasi dalam perbaikan tampilan ini.

Tidak mengubah autentikasi, peran, Moodle, atau data kursus. Perubahan keamanan akun yang belum selesai tetap tersimpan pada source asli. Build memakai baseline terisolasi dari rilis pembelajaran sebelumnya dan hanya menyalin file fitur Koleksi Saya.

## Verifikasi

- PASS: regresi helper status/completion, unknown progress, tanggal Unix, URL sertifikat, dan render kartu lanjut belajar.
- PASS: source guard foundation Portal dengan `--no-git`.
- PASS: lint dan typecheck terarah.
- PASS: production lint/typecheck/build Docker final (`build-verified.log`) dan container Web healthy. Hanya Web direcreate; 18 container lain tidak berubah.
- PASS: regresi tambahan BFF detail memakai helper token, tidak melakukan request tanpa token, menolak ID tidak valid, mempertahankan nilai 0, dan response no-store. Regresi origin bookmark menerima origin Publik dengan host Docker internal berbeda serta menolak cross-site dan forwarded-host palsu.
- PASS browser dengan login QA pengguna: filter belum dimulai/selesai/semua, tab distribusi/aktivitas/sertifikat, anchor koleksi, empty states, drawer buka/tutup, dan URL lanjut Moodle.
- PASS visual: desktop 1440 px gelap (judul 728 px, satu baris) dan mobile 375 px terang (judul 289 px, dua baris); tidak ada overlap judul/aksi atau overflow horizontal. Tema dan viewport dipulihkan.
- Data QA aktual: 2 kursus, 1 berjalan, 1 belum dimulai, 0 completion formal, 0 sertifikat. Angka 100% aktivitas tetap tidak dianggap lulus.
- PASS tindak lanjut bookmark setelah pengguna mengonfirmasi Chrome juga gagal: akar masalah adalah validasi ID konten BFF, bukan pembatasan browser. Regresi route bookmark PUT/DELETE dan progres PUT memakai ID aktual dengan mock upstream; ID rusak, path injection, target nonkonten, dan proteksi origin tetap ditolak.
- PASS browser berautentikasi setelah rilis perbaikan: koleksi awal kosong → klik Bookmark → status Tersimpan → kartu materi tampil pada Koleksi Saya → hapus bookmark sementara → koleksi kembali kosong. Hanya bookmark yang dibuat selama verifikasi dihapus; tidak mengubah progres belajar.
- PASS Docker tindak lanjut bookmark: lint/typecheck/build, Web healthy, HTTP Publik/Admin/API 200; 18 container lain tetap sama (termasuk container migrasi yang sudah berhenti).
- Batas QA: Moodle mengembalikan completion detail unavailable; nilai ditolak Moodle dengan 403 (`Permission denied in learning system`), dikonfirmasi melalui BFF berautentikasi. Pembatasan Moodle dipertahankan; tidak menampilkan nilai buatan. Perbaikan penyimpanan progres pada ID impor dibuktikan dengan regresi mock agar progres peserta tidak diubah.

Evidence berada di `.tmp/my-learning-release-20261015/`. Image rollback sebelum perubahan: `teman-belajar-web:collection-rollback-20261015`. Tidak menjalankan Git, audit online, atau full E2E suite.

Evidence tindak lanjut bookmark berada di `.tmp/bookmark-fix-release-20261015/` (`build.log`, `deploy.log`, `source-manifest.json`, `runtime-before.txt`, `runtime-after.txt`, `qa-runtime.json`). Build memakai snapshot rilis Koleksi Saya dan hanya menambahkan validator ID konten serta dua konsumennya; perubahan akun yang belum selesai pada workspace tidak ikut diaktifkan. Image rollback: `teman-belajar-web:bookmark-rollback-20261015`.
