# Konsistensi tabel Publik dan Admin — 16 Oktober 2026

## Cakupan dan perubahan

Audit AST mencakup seluruh source TSX kedua frontend: 37 pemakaian AdminDataTable dan 5 renderer tabel native. Seluruh daftar data Admin memakai fondasi Cuba bersama; transkrip Publik memakai komponen Techwind terpisah. Tidak menambahkan dependensi, endpoint, migrasi, perubahan izin, atau operasi Git.

- Pencarian otomatis, sorting dengan key kolom yang stabil, pagination, jumlah data/per halaman, serta filter status berdasarkan kolom status untuk tabel yang belum menyediakan callback sendiri. Callback/pagination server yang sudah ada tetap dipakai; tidak mengambil seluruh dataset hanya untuk memaginasi.
- Seleksi baris per halaman. Tabel tanpa aksi massal bisnis mendapat ekspor CSV terpilih dan batal pilih. Aksi workflow yang sudah ada tetap melewati mekanisme/otorisasi semula. CSV mengutip sel, mempertahankan nol, dan menetralkan formula spreadsheet.
- Sebanyak 15 handler pilih-semua existing menerima ID baris yang benar-benar terlihat; seleksi di luar halaman tidak otomatis ikut dipilih/dihapus. Checkbox header mengikuti checked/indeterminate baris terlihat. Identitas numerik tetap numerik.
- Rincian pada tabel berkelompok ikut baris induknya saat diurutkan, dicari, atau dipaginasi. Colspan disesuaikan ketika kolom seleksi ditambahkan.
- Matriks izin memakai renderer bersama; pemilihan baris dan ekspor tidak mengubah checkbox izin. Pembacaan/pemberian izin, role mapping, token, dan SSO tidak diubah.
- Daftar akun tidak lagi hanya mengambil max=100: first/max, pencarian, enabled dan total /users/count dikirim melalui adapter Keycloak yang sama. Pemeriksaan administrator tetap sama dan diuji tetap menolak role tidak berwenang. Sorting akun tetap pada halaman karena API daftar IAM yang dipakai tidak menawarkan parameter sort.
- Transkrip Publik mendapat search/status/sort/select/CSV/pagination dan jumlah per halaman pada dataset personal yang sudah diterima. Hasil cetak tetap mencakup seluruh data; filter/seleksi layar tidak menghilangkan baris cetak.

## Batas semantik dan cakupan data

Dua tabel perbandingan revisi adalah tampilan dokumen dengan urutan baris bermakna, bukan daftar record. Keduanya diberi penanda revision-comparison dan mempertahankan urutan sumber; tidak diberi sorting atau aksi massal yang merusak konteks revisi. Tabel transkrip khusus cetak ditandai transcript-print; kontrol interaktif hanya pada komponen layar. Tabel di dalam konten artikel/Markdown tetap merupakan isi dokumen.

Untuk modul dengan pagination API tetapi tanpa dukungan sorting/filter terkait, kontrol lokal bekerja pada halaman yang dimuat dan keterbatasannya ditulis di UI. Total API tidak diganti jumlah subset lokal; tidak mengklaim pencarian/sorting seluruh database untuk kontrol tersebut.

## Inventaris pemakai Admin

| Source | Jumlah tabel | Pencarian | Pagination | Seleksi |
| --- | ---: | --- | --- | --- |
| `apps/admin-web/src/app/dashboard/announcements/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/course-reviews/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/enrollments/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Aksi existing per halaman |
| `apps/admin-web/src/app/dashboard/faqs/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/knowledge/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/learning-paths/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/microlearning/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/news/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/statistics/page.tsx` | 1 | Fondasi bersama / form server | Fondasi bersama + controller modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/taxonomy/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/training-programs/page.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/app/dashboard/users/page.tsx` | 1 | Fondasi bersama / form server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/audit/cuba-audit-table.tsx` | 1 | Callback modul / server | Fondasi bersama + controller modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/banners/cuba-banners-workspace.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/bulk-actions/cuba-announcements-table.tsx` | 1 | Fondasi bersama / form server | Fondasi bersama + controller modul | Aksi existing per halaman |
| `apps/admin-web/src/components/bulk-actions/cuba-knowledge-table.tsx` | 1 | Fondasi bersama / form server | Fondasi bersama + controller modul | Aksi existing per halaman |
| `apps/admin-web/src/components/bulk-actions/cuba-news-table.tsx` | 1 | Fondasi bersama / form server | Fondasi bersama + controller modul | Aksi existing per halaman |
| `apps/admin-web/src/components/content-change-workspace.tsx` | 1 | Fondasi bersama / form server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/dashboard/dashboard-review-queue.tsx` | 1 | Callback modul / server | Controller/slot modul | Aksi existing per halaman |
| `apps/admin-web/src/components/knowledge/KnowledgeHierarchyManager.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/media-gallery-editor.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/media/cuba-media-table.tsx` | 1 | Fondasi bersama / form server | Controller/slot modul | Aksi existing per halaman |
| `apps/admin-web/src/components/moodle-events/cuba-moodle-events-workspace.tsx` | 1 | Fondasi bersama / form server | Controller/slot modul | Aksi existing per halaman |
| `apps/admin-web/src/components/rbac/cuba-rbac-manager.tsx` | 1 | Fondasi bersama / form server | Fondasi bersama + controller modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/recommendations/cuba-recommendation-workspace.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/reports/cuba-reports-workspace.tsx` | 1 | Callback modul / server | Controller/slot modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/review-queue/cuba-review-queue.tsx` | 1 | Fondasi bersama / form server | Fondasi bersama + controller modul | Aksi existing per halaman |
| `apps/admin-web/src/components/statistics/cuba-statistics-grouped-table.tsx` | 7 | Fondasi bersama / form server | Fondasi bersama + controller modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/webinars/cuba-webinar-workspace.tsx` | 2 | Fondasi bersama / form server | Fondasi bersama + controller modul | Seleksi + ekspor CSV bersama |
| `apps/admin-web/src/components/workflow/cuba-kanban-board.tsx` | 1 | Callback modul / server | Controller/slot modul | Aksi existing per halaman |

## Verifikasi

- PASS: scripts/verify-table-controls.mjs — grouping, nilai nol, sorting numerik/tanggal, seleksi scoped string/number, keamanan CSV, 25 baris dipaginasi menjadi 10, toolbar/status/jumlah, empty state 0–0, kontrol transkrip, bounded query/count/filter akun dan penolakan role (mocked).
- PASS: typecheck kedua frontend; vendor foundations --no-git; theme/no-orange Admin.
- PASS: Docker lint/typecheck/build kedua frontend dan health container. Hanya Web/Admin direcreate; 17 container lain termasuk API/Keycloak/Moodle/database tidak berubah.
- PASS QA browser berautentikasi: daftar akun (3 akun; filter aktif 4 termasuk service account sesuai respons IAM), Program Pelatihan (4 program; pencarian Audit dan pilih-semua hanya 1 hasil), transkrip Publik (2 kursus; search/status/sort/seleksi/nilai 0%/ukuran halaman). Sesi lama diperbarui melalui login pengguna dan SSO standar; tidak membaca atau mengisi password. Evidence: .tmp/tables-release-20261016/qa-runtime.json.
- Dataset runtime muat dalam satu halaman; perpindahan multi-halaman dibuktikan oleh regresi 25 baris, bukan data runtime buatan. Unduhan CSV berisi data pribadi dan dialog cetak OS tidak dijalankan; serialisasi CSV dan retensi semua baris cetak diperiksa melalui regresi/source. Tidak mengklaim QA visual seluruh halaman/kombinasi tema.

## Rilis dan rollback

Snapshot .tmp/tables-release-20261016 berasal dari rilis ulasan/rating yang telah diterapkan; hanya 20 file frontend terkait tabel dioverlay. Implementasi keamanan akun yang tertunda tidak ikut diaktifkan. Evidence: source-manifest.json, build.log, deploy.log, runtime-before.txt, runtime-after.txt, table-audit-20261016.json, qa-runtime.json. Image rollback: teman-belajar-web:tables-rollback-20261016 dan teman-belajar-admin:tables-rollback-20261016. Tidak ada perubahan database atau konten peserta.
