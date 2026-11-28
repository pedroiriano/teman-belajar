# Label periode kegiatan dan UAT Jadwal — 17 Oktober 2026

## Perubahan

- Domain activitytime memberi proyeksi read-only berdasarkan waktu mulai/akhir dan pembatalan: Akan Datang, Sedang Berlangsung, Periode Selesai, Sudah Dimulai (tanpa akhir), Jadwal Belum Lengkap, Dibatalkan. Status tersimpan tidak ditulis ulang dan tidak menunjukkan kelulusan Moodle.
- API WebinarSession dan TrainingCohort menambahkan activity_state/activity_label. Admin dan Publik menggunakan hasil domain yang sama. Filter webinar memakai fase waktu pada query server; nilai in_progress Admin dipetakan ke live. Form pengelolaan tetap menampilkan status tersimpan; label waktu cohort diberi penjelasan terpisah. Public action tidak menawarkan pendaftaran untuk periode webinar yang berakhir.
- Kalender membaca akhir kegiatan native dan menampilkan label periode aktual. Entri publikasi tetap mengikuti workflow editorial dan dipisahkan dari kegiatan.
- Notifikasi jadwal memiliki month/date/schedule_id tanpa fragment, sesuai validasi tautan aplikasi. Halaman memilih tanggal dari record yang ditemukan, memberi sorotan dan fokus keyboard pada card terkait. Parameter tidak dapat memilih record di luar hasil akses kalender.
- Proyeksi notifikasi akun mengambil hasil failed/published yang tersimpan pada publication_schedules untuk akun Portal Administrator melalui jalur ActivityProjector yang sudah ada. Menggunakan identitas pengguna tervalidasi, preferensi dan deduplikasi inbox; tidak mengubah RBAC/SSO. Sumber ini memperbaiki pengiriman lama ke subject generik admin yang bukan UUID akun.

## UAT terarah

Satu berita contoh dibuat melalui UI dengan judul UAT Jadwal Publikasi 17 Oktober 2026 dan slug uat-jadwal-publikasi-20261017. Draf → Peninjauan → Disetujui berhasil melalui UI. Publik sebelum terbit menampilkan 404. Berita jelas menyatakan contoh lokal, bukan pengumuman resmi.

Percobaan pembatalan pertama tertahan oleh dialog JavaScript pada browser QA; tidak dihitung PASS. Worker tetap berjalan dan menerbitkan contoh pada 10.38 WIB. Pengguna diminta menutup dialog; kontrol browser otomatis tidak dapat menjawabnya.

Untuk melanjutkan tanpa mengubah data pengguna, harness UAT lokal memakai CMS/Schedule domain service dan repository PostgreSQL yang sama. Guard memeriksa ID dan slug contoh secara tepat. Tidak memanggil ExecutePending dari harness: worker API yang sedang berjalan tetap mengeksekusi jadwal. Alur: tarik kembali contoh ke Draf → review → approve; buat jadwal lalu Cancel; buat jadwal dan tarik persetujuan ke Draf untuk kegagalan terkendali; sinkronkan inbox Admin dan periksa deep link; review/approve ulang dan jadwalkan otomatis lagi; verifikasi API dan HTML Publik. Tidak memodifikasi tanggal untuk mempercepat worker.

Harness lokal berada di .tmp/activity-schedule-uat-20261017/uat_schedule_runtime_test.go dan dimount read-only pada builder test Go 1.26.6; bukan endpoint, bypass autentikasi aplikasi, perubahan konfigurasi atau fitur produk. Scope data hanya fixture UAT. Cleanup dilakukan melalui transisi Arsip normal, tanpa penghapusan permanen.

## Verifikasi dan batas

PASS awal: batas waktu tepat mulai/akhir, cancellation override, timestamp tanpa akhir, serialisasi tidak mengubah status cohort, deep link jadwal, regresi Schedule/Notification/Webinar/Training/handler terkait. Guard foundation (--no-git), tema Admin, no-orange dan kontrak Schedule PASS. OpenAPI YAML terparse. Lint/typecheck/build produksi API/Web/Admin PASS.

HTML Publik terverifikasi memuat label cohort Sedang Berlangsung dan Akan Datang. Hasil akhir UAT, cleanup, health dan keterbatasan QA browser dicatat di .tmp/activity-schedule-uat-20261017/qa-runtime.json. Tidak menjalankan Git, migrasi, audit online, perubahan akun/role, atau query database Moodle. Snapshot API mempertahankan baseline rilis aktif tanpa mengaktifkan pekerjaan IAM tertunda.

## Hasil akhir

- PASS pembatalan canonical: d2c206a5-4157-4737-8a00-d433f7d6f608.
- PASS kegagalan worker asli dan inbox Admin: e7894476-06bb-4c35-9167-64707de3d67b. Tautan menyertakan month=2026-10, date=2026-10-17, dan schedule_id yang sama.
- PASS penerbitan worker asli: 163aa30b-2b83-4777-912f-e95b1c3a608b; API Publik 200. Pembuktian HTML artikel aktual berikutnya pada 3572cc59-26dd-4ba4-9b85-f6ab2a187c6f melewati asersi elemen article dan badan konten.
- Perbaikan audit: UUID event dibuat; actor sistem disimpan NULL sesuai schema, tanpa menyamar sebagai UUID pengguna. Catatan schedule.auto_publish terbukti tersimpan dengan target_id contoh. Kebijakan sanitasi metadata tetap ketat.
- Asersi awal HTML terlalu luas (ikut membaca fallback not-found yang diserialisasi Next.js). Setelah dipersempit ke article/badan konten, pemeriksaan HTML lolos. Asersi audit berikutnya sempat salah mengharapkan metadata schedule_id, padahal disaring kebijakan; diperbaiki ke target_id dan waktu. Hanya asersi audit/data yang diulang dan PASS; tidak mengulang seluruh suite/perjalanan publikasi.
- PASS cleanup: contoh diarsipkan melalui CMS, history dipertahankan, tidak ada jadwal UAT pending, API Publik contoh 404. Halaman not-found Next.js yang memakai streaming dapat tetap membawa HTTP 200; visibilitas tidak disimpulkan dari status HTML saja.
- PASS health API/Web/Admin; 16 container lain sama ID/image. Source manifest cocok dengan 24 file scoped. Tidak ada Git, migrasi, perubahan IAM, dependency baru atau mutasi Moodle.
- Lanjutan browser setelah pengguna menutup dialog: PASS klik Buka pada notifikasi Gagal Publikasi Terjadwal menuju month=2026-10/date=2026-10-17/schedule_id=e7894476-06bb-4c35-9167-64707de3d67b. Card yang sama menerima fokus keyboard dan sorotan; alasan kegagalan terlihat. Panel notifikasi ditutup melalui tombol lonceng untuk melihat card secara utuh. Bukti browser-notification-focus.png/txt tersimpan pada direktori UAT.
- PASS browser label periode: kalender Admin 20 September 2026 dan detail Publik /webinars/1 sama-sama menampilkan Periode Selesai; jam Publik 00.31–02.31 WIB. Detail program Audit Infrastruktur dan Aplikasi SPBE menampilkan Gelombang 1 Sedang Berlangsung (15 September–15 Desember 2026), Gelombang 2 Akan Datang (1 Januari–31 Desember 2027). Informasi kelulusan Moodle tetap ditampilkan terpisah.
- Batas tersisa: klik tombol pembatalan melalui dialog native tidak diulang/diklaim PASS E2E browser; pembatalan canonical sudah PASS pada runtime. Tidak mengulang build, suite, atau siklus publikasi pada lanjutan browser ini. Tidak ada perubahan source aplikasi dalam lanjutan ini.
