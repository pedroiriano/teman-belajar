# Permintaan Perubahan Data Konten

Pengajuan merupakan tiket kerja persisten, bukan pembukaan hak akses atau
perubahan data otomatis. Pengguna memilih konten tersimpan, menyebutkan kolom,
usulan nilai, dan alasan. Identitas pemohon diambil dari token terverifikasi.

## Wewenang dan status

- Portal Administrator, Content Editor, dan Reviewer dapat mengajukan.
- Selain Administrator, akun hanya dapat melihat tiketnya sendiri.
- Portal Administrator melihat antrean seluruh modul dan memutuskan tiket
  termasuk pengajuannya sendiri, sesuai otorisasi pengguna 14 Oktober 2026.
  Identitas pengambil keputusan, catatan, status, dan versi tetap diaudit.
- `pending` → `approved` atau `rejected` oleh Portal Administrator.
- Pemohon dapat membatalkan tiket `pending` menjadi `cancelled`.
- `approved` berarti **belum diterapkan**. Administrator berwenang menerapkan
  perubahan melalui editor/API existing, lalu mencatat hasil sebagai `completed`.
- Catatan keputusan/penerapan wajib. Versi tiket mencegah keputusan bersamaan
  saling menimpa. Perubahan status dan penambahan riwayat berada dalam transaksi.
- Satu akun tidak dapat membuat tiket aktif kedua untuk konten yang sama selama
  tiketnya `pending` atau `approved`; penolakan/pembatalan/selesai memungkinkan
  pengajuan berikutnya.

## Batas integritas

UUID konten, referensi sertifikat/enrollment, Moodle core, metadata storage yang
immutable, dan aturan domain tetap berlaku. Persetujuan tidak memberi akun hak
baru, tidak membuka field secara otomatis, dan tidak mengubah Keycloak/SSO/RBAC.
Editor resmi tetap menolak perubahan yang tidak diizinkan. Tiket selesai adalah
catatan penerapan oleh Administrator; sistem ini tidak mengklaim penerapan otomatis.

Tombol lama Program Pelatihan yang membuka kunci lokal dilabeli ulang sebagai
penyuntingan sesuai akses existing. Tombol **Minta Ubah Informasi Utama** sekarang
membuka pengajuan tersendiri; penyuntingan existing tidak disamarkan sebagai
permintaan persetujuan. Halaman pengajuan dibuka terpisah agar draf editor tidak
hilang saat berpindah ke antrean.

## Cakupan dan operasi

Program Pelatihan, Jalur Belajar, Microlearning, Webinar, Knowledge, Berita,
Pengumuman, FAQ, Galeri Media, Banner, Kategori, Tag, Hierarki Pengetahuan, Media,
dan versi Konfigurasi Platform. Pencarian pilihan dan antrean menggunakan halaman
server. Akun yang berwenang menerima pengajuan melalui inbox akun dan antrean persisten
`/dashboard/content-change-requests`; tidak ada email/Slack atau broadcast publik.

API baru `/api/v1/admin/content-change-requests` didefinisikan pada OpenAPI.
Migration 034 hanya menambahkan tabel tiket, riwayat, dan indeks; tidak mengubah
tabel konten/akun. Riwayat tiket bersifat append-only melalui API. Database Portal
tetap pemilik data, tanpa query ke database Moodle.

## Inbox aktivitas akun

Saat inbox/summary Admin dibaca, application projector mengirim riwayat permintaan
90 hari terakhir melalui delivery canonical. Pemohon dan pelaku menerima kegiatan
terkait; Portal Administrator menerima riwayat antrean yang berwenang ditinjaunya.
Audit kegiatan akun sendiri juga diproyeksikan tanpa metadata mentah; kegiatan
baca/list dan event notifikasi dikecualikan untuk mencegah spam dan rekursi.
Penerima berasal dari subject dan role terverifikasi, bukan input browser atau
pencarian akun Keycloak. Maksimal 100 event per sinkronisasi; idempotensi inbox,
preferensi, retensi, dan status dibaca tetap berlaku. Riwayat pengajuan lama
diambil kembali tanpa mengubah tiket. Bell menyegarkan setiap 15 detik saat tab
aktif, setelah aksi lokal, dan saat menerima sinyal SSE. SSE hanya invalidasi,
tidak membroadcast detail konten antar-akun. Notifikasi bukan pengganti audit:
aktivitas tanpa event domain/audit belum dapat ditampilkan otomatis.
