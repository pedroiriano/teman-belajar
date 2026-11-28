# Matriks migrasi rute UI native Teman Belajar

**Status** · Kandidat pratinjau lokal. Renderer existing pada port 3100 dan 3101 melayani aplikasi lokal yang aktif.

Cakupan diambil dari seluruh file halaman aktif pada kedua aplikasi. Setiap entri pending memerlukan pemetaan kontrak API, peran dan mutasi, kondisi loading/kosong/gagal, serta bukti pengalihan dan rollback. Rute identitas memerlukan persetujuan yang ditentukan AGENTS.md apabila perubahan menyentuh IAM.

| Permukaan | Rute saat ini | Status kandidat dan bukti berikutnya |
|---|---|---|
| Admin | `/dashboard/account` | Pending · paritas akses dan aksi akun. Tinjau batas IAM. |
| Admin | `/dashboard/announcements/[id]` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/announcements/create` | Editor dan validasi contoh di /admin/editor. Verifikasi mutasi, autosave per akun dan unggah resmi. |
| Admin | `/dashboard/announcements` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/audit/[id]` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/audit` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/banners` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/content-change-requests` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/course-reviews` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/enrollments` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/faqs` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/integration-health` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/knowledge-hierarchy` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/knowledge/[id]` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/knowledge/create` | Editor dan validasi contoh di /admin/editor. Verifikasi mutasi, autosave per akun dan unggah resmi. |
| Admin | `/dashboard/knowledge` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/learning-paths` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/media-gallery` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/media/[id]` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/media` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/microlearning` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/moodle-events` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/news/[id]` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/news/create` | Editor dan validasi contoh di /admin/editor. Verifikasi mutasi, autosave per akun dan unggah resmi. |
| Admin | `/dashboard/news` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/notifications` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard` | Antrean, grafik dan tabel memakai data contoh di /admin. Verifikasi API dan role pada staging. |
| Admin | `/dashboard/platform-configuration` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/recommendations` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/reports` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/review-queue` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/roles` | Pending · paritas akses dan aksi akun. Tinjau batas IAM. |
| Admin | `/dashboard/schedule` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/statistics` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/taxonomy` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/training-programs` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/users/[id]` | Pending · paritas akses dan aksi akun. Tinjau batas IAM. |
| Admin | `/dashboard/users/create` | Pending · paritas akses dan aksi akun. Tinjau batas IAM. |
| Admin | `/dashboard/users` | Pending · paritas akses dan aksi akun. Tinjau batas IAM. |
| Admin | `/dashboard/webinars` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/dashboard/workflow` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Admin | `/` | Pending · verifikasi kontrak, hak peran dan mutasi pada staging. |
| Publik | `/about` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/announcements/[slug]` | SSR detail aktif, rentang berlaku dan redirect slug dari API. Rich text lengkap dan SEO menunggu paritas. |
| Publik | `/announcements` | SSR daftar pengumuman aktif dari API. Uji publikasi, penarikan dan keadaan kosong di staging. |
| Publik | `/catalog` | SSR pintu masuk format belajar ke tiga daftar native dan webinar aktif. Katalog gabungan, filter lintas format dan urutan menunggu paritas. |
| Publik | `/categories/[slug]` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/categories` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/certificates/verify` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/dashboard` | Pending · data berakun atau alur identitas. Buktikan sesi, otorisasi dan tujuan kembali. |
| Publik | `/forgot-password` | Pending · data berakun atau alur identitas. Buktikan sesi, otorisasi dan tujuan kembali. |
| Publik | `/help` | SSR FAQ API Publik dan accordion tunggal. Uji pencarian, media dan pertautan FAQ. |
| Publik | `/knowledge/[slug]` | SSR artikel terbit dan daftar isi dari judul bagian. Bookmark, rating, bukti baca dan SEO menunggu paritas. |
| Publik | `/knowledge` | SSR daftar artikel terbit, pagination, pohon topik dan pengalihan parameter node lama ke topik native. |
| Publik | `/knowledge/topics/[id]` | SSR pohon topik, breadcrumb, jumlah artikel dan daftar terfilter melalui API. Topik di luar pohon publik mendapat 404. |
| Publik | `/learning-paths/[slug]` | SSR ikhtisar dan urutan langkah, dengan penanda prasyarat dan sumber. Langkah peserta dan progres diteruskan ke Portal aktif. |
| Publik | `/learning-paths` | SSR daftar dari versi terbit, pencarian dan pagination dari API. Filter jumlah langkah menunggu dukungan. |
| Publik | `/media-gallery/[slug]` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/media-gallery` | SSR daftar koleksi terbit dengan tiga layout. Detail dan pemutaran media mengikuti aplikasi aktif. |
| Publik | `/microlearning/[slug]` | SSR format, durasi, isi dan gambar unggulan. Putar video, bookmark, rating dan progres mengikuti Portal aktif. |
| Publik | `/microlearning` | SSR daftar, durasi, filter format dan pagination dari API. Detail native memakai data terbit. |
| Publik | `/my-learning` | Pending · data berakun atau alur identitas. Buktikan sesi, otorisasi dan tujuan kembali. |
| Publik | `/news/[slug]` | SSR detail dengan renderer Markdown dasar, gambar raster dan redirect slug. Uji paritas rich text dan SEO. |
| Publik | `/news` | SSR daftar Berita API Publik. Uji visibilitas, metadata dan indeks. |
| Publik | `/notifications` | Pending · data berakun atau alur identitas. Buktikan sesi, otorisasi dan tujuan kembali. |
| Publik | `/` | SSR Beranda, banner aktif dan berita terbaru. Uji personalisasi dan tautan masuk pada staging. |
| Publik | `/privacy` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/profile` | Pending · data berakun atau alur identitas. Buktikan sesi, otorisasi dan tujuan kembali. |
| Publik | `/profile/transcript` | Pending · data berakun atau alur identitas. Buktikan sesi, otorisasi dan tujuan kembali. |
| Publik | `/search` | SSR hasil dari API pencarian. Uji tab, saran dan akses pada data staging. |
| Publik | `/sso/check` | Pending · data berakun atau alur identitas. Buktikan sesi, otorisasi dan tujuan kembali. |
| Publik | `/sso/complete` | Pending · data berakun atau alur identitas. Buktikan sesi, otorisasi dan tujuan kembali. |
| Publik | `/sso/error` | Pending · data berakun atau alur identitas. Buktikan sesi, otorisasi dan tujuan kembali. |
| Publik | `/tags/[slug]` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/tags` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/terms` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/training-programs/[slug]` | SSR persyaratan, daftar kursus, jadwal gelombang dan waktu WIB. Pendaftaran, rating dan progres mengikuti Portal aktif. |
| Publik | `/training-programs` | SSR daftar, pencarian dan pagination dari API, dengan tautan detail native. |
| Publik | `/webinars/[id]` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |
| Publik | `/webinars` | Pending · preservasi kontrak data, tindakan peran, error dan URL lama. |

## Gerbang per komponen

- Tabel dataset besar memakai pagination dan sorting server. Ekspor lintas halaman mengikuti izin dan kontrak data.
- Unggah aktual mengambil aturan MIME dan batas byte dari endpoint Portal. Backup draf akun, konflik versi dan pembersihan saat logout membutuhkan kontrak staging.
- Editor menyelaraskan format, link dan media dengan renderer Publik sebelum publikasi dialihkan.
- Tinjau token warna untuk semua mode, aksesibilitas pembaca layar, SEO, Core Web Vitals dan dokumentasi rollback sebelum cutover.

Rujukan [ADR-021](../adr/ADR-021-native-ui-pilot.md) dan [blueprint](BLUEPRINT-UI-NATIVE-KMS-LMS-LXP.md).
