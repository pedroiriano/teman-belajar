# Sinkronisasi Ringkasan dan Pengelolaan Admin — 14 Oktober 2026

## Penyebab dan perbaikan

- Query author memakai COALESCE(UUID, UUID, teks kosong), menyebabkan invalid
  input syntax for type uuid. Kedua query gabungan dan preview antrean kini
  mengonversi identitas ke text sebelum COALESCE. Jalur Belajar memakai path ID,
  bukan version ID, agar aksi editorial mengarah ke entitas yang benar.
- Ringkasan, Workflow, Review Queue, dan Webinar tidak lagi menyamarkan kegagalan
  API/sesi sebagai data nol/kosong; tampilkan error dan panduan memuat ulang.
- Ringkasan/Statistik memiliki inventaris data seluruh status untuk tujuh modul
  editorial dan Webinar, Media, Galeri, Banner, Kategori, Tag, Hierarki Pengetahuan.
  Kursus Moodle yang terlihat dibaca langsung melalui adapter/plugin existing,
  ditampilkan terpisah dari Program Portal dan aktivitas learner. Kegagalan
  Moodle tidak menghapus inventaris Portal dan tidak dipalsukan menjadi nol.
- Pending review tidak menggabungkan approved. Distribusi workflow menghitung
  draft/in_review/approved/published/archived tanpa menghitung program aktif dua
  kali. Review Queue secara eksplisit memfilter draft/in_review/approved di server.
  Konten terbit tetap berada di Workflow, Ringkasan, dan Statistik.
- Grafik tren simulasi KPI dan rasio completion 78 persen dihapus. Tren memakai
  audit editorial tercatat; grafik belajar memakai snapshot worker Moodle asli.
  Hari tanpa audit berbeda dari snapshot belajar yang belum tersedia. Learner
  unik harian tidak dijumlahkan menjadi total periode.
- API Statistik memakai kalender Jakarta, sama dengan worker/plugin. Period
  aggregate Moodle yang berhasil dibaca mendapat observed_at aktual; daily
  snapshot tetap menunjukkan tanggal penyimpanannya. Worker tetap berjalan dengan
  interval existing 5 menit, tanpa mengubah data belajar atau menyentuh database Moodle.
- Header mengganti klaim statis data diperbarui baru saja dengan kontrol refresh.
  Refresh otomatis 30 detik pada tab aktif dan ketika kembali ke tab. Hook bersama
  menyegarkan loader Berita, Pengumuman, Pengetahuan, FAQ, Pelatihan, Microlearning,
  Jalur Belajar, Taksonomi, serta Galeri Media. Server-rendered views menggunakan
  router.refresh; Kanban/Review Queue/Webinar menerima prop terbaru.
  Refresh dijeda saat editor/form/dialog terbuka atau input sedang digunakan untuk
  menjaga draf, filter, dan pagination. Konfigurasi, auth, SSO, dan role tidak diubah.

## Bukti

- PostgreSQL read-only regression terhadap repository nyata: PASS. Published
  News=1, FAQ=4, Training=4; inventaris dan workflow sesuai sumber. ID path valid;
  konten terbit/arsip tidak masuk Review Queue. Tidak ada fixture atau mutasi DB.
- Web Service resmi Moodle read-only: 5 visible courses. Learning period
  2026-09-15 s.d. 2026-10-14 menghasilkan 0 eligible enrolments/active learners/
  completions, sehingga nol aktivitas bukan nol kursus. Kriteria eligible tetap
  mengikuti governance learner cohort; admin/staf/guest tidak dipaksakan masuk.
- Unit domain Moodle inventory: PASS, termasuk outage tetap mempertahankan
  angka Portal dan inventory Moodle unavailable/null. Kalender Jakarta di batas
  tanggal UTC: PASS. Handler Dashboard: PASS.
- Formatter Go, targeted chart/refresh lint, Admin theme/no-orange, vendor
  foundation --no-git: PASS. Build Docker API/Admin dengan lint/typecheck/build:
  PASS. Tidak ada dependency baru, migration, atau perubahan data konten.
- Kontrak OpenAPI menambahkan dokumentasi endpoint Dashboard/Workflow existing
  dan field summary additive. Batas workflow existing 200/250 pada konsumen tetap
  berlaku; pencarian/pagination pada modul pengelolaan tetap memakai server API.
- Browser dengan akun aktif belum diverifikasi; sesi QA sebelumnya kedaluwarsa.

## Operasi

Rollback image: teman-belajar-api:admin-data-sync-rollback-20261014 dan
 teman-belajar-admin:admin-data-sync-rollback-20261014. Backup sumber sebelum
perbaikan berada di .tmp/admin-data-sync-backup-20261014. Log lokal:
%LOCALAPPDATA%/Temp/tb-admin-data-go-test.log,
%LOCALAPPDATA%/Temp/tb-admin-data-final-test.log,
%LOCALAPPDATA%/Temp/tb-admin-data-build.log.

Tidak ada Git atau audit dependency online. Deploy terbatas Docker lokal.

Runtime final: API/Admin healthy; seluruh container lainnya tetap identik. Endpoint Ringkasan, Workflow, dan Statistik menolak akses anonim dengan HTTP 401. OpenAPI Dashboard/Workflow valid. Guard UI final setelah migrasi loader: PASS. Data dan schema tidak diubah.
