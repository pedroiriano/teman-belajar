# Audit dan perbaikan UI Portal/Admin — 13 Oktober 2026

## Cakupan dan batas

Inventaris sumber mencakup **37 file route Portal dan 40 file route Admin**, termasuk
detail/create, profil, transkrip, login, dan layar batas SSO. Ada **28 file konsumen
AdminDataTable**. Inventaris terperinci dengan lokasi komponen, pagination,
sorting, disclosure, dan tab disimpan dalam [UI-SURFACE-INVENTORY.json](UI-SURFACE-INVENTORY.json).
Inventaris sumber bukan bukti bahwa seluruh route telah diuji secara visual.

Working tree sudah memuat perubahan pengguna pada banyak halaman sebelum audit.
Perbaikan ini mempertahankan perubahan tersebut. Fondasi Techwind/Cuba, warna
Admin sky/light-blue, API, role, SSO, account management, media policy, dan
workflow editorial tetap menggunakan kontrak yang berlaku. Tidak ada dependency,
migration, perubahan Moodle, atau deployment produksi pada pekerjaan UI ini.

Rencana: inventaris route/primitive → identifikasi gap di sumber dan runtime →
perbaikan primitive bersama → migrasi pengecualian → pengujian kontrak/perilaku →
build → QA browser representatif dalam dua tema dan ukuran → laporan.

## Temuan dan perubahan

| Area | Akar masalah | Perbaikan |
|---|---|---|
| Berita, pengumuman, pengetahuan Admin | API sudah paginated; metadata dibuang, halaman pertama dipaginasi ulang secara lokal | page/page_size diteruskan, total API dipertahankan, slice kedua dihapus |
| Program, microlearning, jalur belajar | Workspace mengambil 50/100 record awal lalu memaginasi subset lokal | Baca satu halaman API dengan ukuran pilihan; total sebenarnya diteruskan |
| Galeri Admin | Memuat seluruh halaman secara paralel untuk pagination lokal | Satu request halaman dengan filter q/kind/status; abort request lama; metadata total dan koreksi halaman digunakan |
| Tabel statis/bounded | Header terlihat seperti tabel tetapi tidak menawarkan sorting, pagination, atau ukuran halaman | AdminDataTable menyediakan kontrol lokal untuk row native; 10/20/50, natural/numeric/date order; tidak membaca API tambahan |
| Statistik dan webinar | Sebagian tabel tidak menyediakan sorting; tabel rincian/presensi terpisah | Sorting typed sebelum pagination pada seluruh data bounded yang sudah dimuat; rincian harian dan presensi memakai AdminDataTable |
| Cakupan sorting | Pengurutan subset halaman terlihat seolah berlaku pada seluruh database | Scope halaman ditampilkan eksplisit untuk API yang belum menyediakan sorting server |
| Hitungan/ID | Badge hanya menghitung subset, beberapa kontrol memakai ID tetap | Total server digunakan; ID tabel/page-size berbasis useId; label cell mobile dilengkapi |
| Mobile tabel | Head disembunyikan sementara sebagian td tanpa label; row colspan berubah menjadi card yang membingungkan | Label diwariskan dari header; tabel dengan colspan tetap memakai horizontal scroll |
| Teks/ikon/garis | Metadata light terlalu pucat; ikon sorting pudar; border input sulit dibedakan | Muted Portal lebih gelap, adapter warna scoped, indikator sorting utuh, border input/focus yang jelas pada kedua tema |
| Ikon Portal | Tag i dengan nama Remix tanpa font runtime | Adaptasi melalui PortalIcon SVG yang sudah ada; tidak menambahkan font/dependency vendor |
| Accordion | Primitive umum/SEO/nav tidak dikelompokkan; sidebar membuka semua grup dan memaksa grup aktif tetap terbuka | Native details name per grup; grup SEO per instance; sidebar hanya satu grup terbuka dan dapat ditutup; detail statistik eksklusif |
| Tab media | Tab bisa diklik tetapi tidak menyediakan roving tabindex, panel relationship, atau tombol panah | ArrowLeft/Right, Home/End, fokus+aktivasi, aria-controls/labelledby; Tab biasa tetap native |
| Daftar kartu | Kategori/tag, kursus, sertifikat, dan profil menampilkan seluruh/subset tanpa navigasi | Pagination pada collection yang sudah dikembalikan; kategori/tag melalui URL SSR; learner melalui primitive Techwind |
| Katalog terpadu, ulasan, galeri/detail, personal discovery | Katalog hanya membaca halaman pertama setiap sumber; beberapa list memotong hasil atau menampilkan semuanya | Pager halaman sumber untuk empat format, total sumber sebenarnya; koleksi bounded lain memakai PagedCards; tidak menambah full-dataset fetch |
| Atribut hidden | Utility grid/flex mengalahkan hidden sehingga panel accordion tetap terlihat walau aria-expanded false | Aturan hidden scoped dan important pada kedua aplikasi; until-found dipertahankan |
| Transkrip | Tabel tidak memiliki sorting/page size; pagination berisiko memotong cetakan | Sorting link SSR, 10/20/50, pagination layar; seluruh row tetap tampil saat print; warna cetak netral meskipun tema gelap |
| Guard lama | Memastikan nama komponen di halaman lama, bukan integrasi aktual | Guard memeriksa forwarding query, total API, scope sorting, serta kontrol tabel bersama; ditambah uji perilaku/SSR |

## Matriks keluarga halaman

| Keluarga | Fondasi dan pemeriksaan |
|---|---|
| Portal Beranda/About/Privacy/Terms | Chrome, logo, hero, spacing, copy, ikon, link, dua tema; section unggulan adalah teaser bounded dengan link katalog |
| Catalog/Training/Microlearning/Learning Paths/Webinars | Hero/filter/card; pagination SSR yang sudah tersedia dipertahankan; count ditampilkan walau hanya satu halaman |
| Knowledge/News/Announcements dan detail | Filter/list SSR, breadcrumb, reading pane, metadata, disclosure, pagination, empty/error |
| Categories/Tags dan detail | Index SSR dipaginasi; detail memakai taxonomy landing dengan kontrak discovery yang sudah ada |
| Media Gallery dan detail | List SSR; lightbox/media player/presentation; ikon, caption, transcript, state; byte/object storage tidak diubah |
| Help | Accordion native help-faq eksklusif yang sudah ada dipertahankan; metadata/sidebar/field/focus |
| My Learning/Profile/Transcript | Filter status, daftar course/sertifikat/cards, print, pagination; logic akun/token tetap |
| Search/Notifications | Pagination/filter/preference, count/error/loading; routing deep-link/authz tetap |
| Portal SSO dan Admin login | Audit presentasi/boundary saja; alur autentikasi tidak diubah |
| Admin Dashboard/Workflow/Review Queue/Schedule | Shell/sidebar, welcome/widgets, bounded list/table, popup, state, existing workflow |
| Admin Statistics/Reports | Tabel utama/detail, numeric/date order, count, page size, expanded row, print, chart contrast |
| Admin CMS/Training/Microlearning/Learning Paths | Catalogue pagination, page scope search/sort, workspace tab, forms, SEO disclosure, MediaPicker, state |
| Admin Enrollments/Course Reviews/Webinars | Pagination existing server, bounded webinar sorting/presensi, action state dan modal; progres Moodle dipertahankan |
| Admin Media/Gallery | Server page, filters, local page sorting, preview/modal/media policy; tidak mengambil seluruh dataset untuk pagination |
| Admin FAQs/Taxonomy/Knowledge Hierarchy | Tabel/pagination/sorting, disclosure/tree, search/filter, focus, form states |
| Admin Banners/Recommendations/Moodle Events/Audit/Integration Health | Primitive tabel, count, filter, paging, state/provenance; baca ulang API sesuai kontrak existing |
| Admin Users/Roles/Platform Configuration | Perbaikan shared presentation saja. Fetch pengguna existing dibatasi 100 oleh implementasi IAM; tidak mengubah account management |

## Makna pagination dan sorting

1. API paginated tidak boleh ditarik seluruhnya hanya untuk pagination browser.
2. Pagination CMS/training/microlearning/learning paths/gallery/media/enrollments
   menggunakan metadata/halaman server bila kontraknya tersedia.
3. Tabel bounded yang memang sudah dikembalikan utuh (statistik, presensi,
   snapshot workspace tertentu) dapat diurutkan/paginasi lokal tanpa request tambahan.
4. Endpoint yang belum menyediakan sort/filter server tetap membatasi pengurutan
   pada halaman yang dimuat. Tabel menjelaskan scope tersebut. Search CMS existing
   juga masih berlaku pada halaman itu, bukan seluruh database. Ini belum menjadi
   fitur global search/sort server baru.
5. Role-permission matrix dan diff perbandingan versi merupakan matriks relasi,
   bukan daftar record independen. Baris/kolom pembanding tidak diacak atau
   dipotong menjadi DataTables karena akan menghilangkan konteks relasi. Styling
   tema/focus tetap diwarisi fondasi Admin.
6. Home teaser/related content/step kurikulum tidak dipaginasi sebagai catalogue.
   Katalog tujuan dan list learner menyediakan navigasi untuk daftar aktual.
7. Katalog terpadu menggabungkan satu halaman dari masing-masing empat sumber,
   dengan ukuran sumber existing yang dapat berbeda. Pager tidak mengarang range
   global; ia menjelaskan jumlah dimuat, total sumber, dan halaman sumber. Filter
   dan sorting client yang sudah ada tetap terbatas pada halaman sumber ini.

## Helper dan reproduksi

Keyboard tab netral bersumber dari `packages/ui/tab-keyboard.ts`. Jalankan
`node scripts/sync-ui-behavior.mjs` untuk menghasilkan adapter yang identik pada
kedua aplikasi. Ini menjaga Docker build context per aplikasi tetap mandiri.
`node scripts/sync-ui-behavior.mjs --check` memastikan hasil tidak drift.

Pengujian: `node scripts/test-ui-presentation.mjs` membuktikan localized numeric
order/date/natural text, pagination bounds, SSR jumlah row, server total,
label mobile, ID unik, scope sorting partial, serta keyboard wrap/disabled tab.

## Bukti verifikasi

Checkpoint final lokal, 13 Oktober 2026:

- Build image Docker Web Publik: PASS; cache build yang cocok dengan source dipakai.
- Build image Docker Admin: PASS, termasuk lint, typecheck, dan Next.js production build bawaan Dockerfile.
- Container web dan admin: healthy, masing-masing pada localhost:3100 dan localhost:3101.
- Identitas seluruh container selain web/admin dibandingkan sebelum/sesudah: tetap sama.
- Tidak ada operasi Git, migrasi, perubahan identity/SSO, ataupun penghapusan volume.
- Sesuai instruksi akhir pengguna, suite tambahan dan QA browser final tidak diulang. QA browser sebelumnya bersifat representatif; ini bukan klaim verifikasi visual setiap route pada image final.
- Audit npm online dilewati sesuai keputusan pengguna; keamanan dependency online belum diverifikasi.

Perubahan tambahan recovery Auto-Save dikeluarkan dari scope; perilaku backup draft yang sudah ada dipertahankan. Backup source sebelum penyesuaian tersimpan lokal pada .tmp/ui-scope-backup-20261013.

Dua build Admin sempat gagal karena ECONNREFUSED saat mengunduh Rubik dari Google Fonts. Build final menggunakan keenam subset Rubik, bobot 300–900, dan fallback yang sama dari asset build existing, melalui cuba-font.css. Font dilayani lokal; lisensi OFL resmi disertakan pada src/styles/fonts/OFL.txt. Tidak ada dependency baru atau perubahan tampilan jenis font.

## Operasi lokal dan rollback

Hanya image/container `web` dan `admin` yang diperbarui. Image sebelumnya
disimpan sebagai `teman-belajar-web:ui-rollback-20261013-01a13291` dan
`teman-belajar-admin:ui-rollback-20261013-01a13291`. API/database/Moodle/Keycloak
tidak direcreate. Tidak ada volume dihapus atau data belajar/editorial dimutasi.
Rollback: tag ulang image tersimpan ke nama image service sebelum recreate dua
service melalui helper Compose kanonis dengan `--no-deps --wait`. Tidak ada
rollback database karena tidak ada perubahan schema/data.
