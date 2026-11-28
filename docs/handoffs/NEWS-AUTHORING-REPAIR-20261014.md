# Perbaikan alur berita — 14 Oktober 2026

## Penyebab dan perubahan

1. Renderer Markdown publik memasang `onError` pada gambar dari Server Component.
   Log runtime menunjukkan `Event handlers cannot be passed to Client Component props`.
   Event gambar sekarang berada pada komponen client kecil; artikel tetap dirender
   server. Gambar gagal dimuat menampilkan pesan tanpa menjatuhkan seluruh berita.
2. Pratinjau Admin memakai URL media publik. Pratinjau sekarang memetakan URL
   media terkelola ke BFF Admin berautentikasi yang sudah tersedia, untuk gambar
   dan PDF. Markdown tersimpan tetap menggunakan URL publik; akses media draf
   tidak dibuka untuk publik dan policy upload/authorization tidak berubah.
3. Renderer publik mengikuti kemampuan editor existing: heading, tebal/miring,
   link/PDF, gambar, daftar, kutipan, dan blok kode. Label gambar dengan kurung
   ter-escape tetap terbaca; URL berbahaya ditolak. Heading di dalam blok kode
   tidak masuk daftar isi, dan ID heading sesuai target navigasi.

## Alur form

- Berita membuka mode Tulis + Pratinjau; layout bertumpuk pada layar kecil.
- Media disisipkan di posisi/seleksi kursor, bukan selalu di akhir naskah.
- Slug otomatis existing dipertahankan; prefix diperbaiki menjadi `/news/`.
- Isi berita wajib terisi. Label input utama terhubung ke input terkait.
- SEO menggunakan `SeoDiscoverySection` canonical: kategori, tag, metadata
  pencarian, sosial/media, indeks, dan canonical. Profile existing dimuat sebelum
  edit agar metadata yang sebelumnya tersembunyi tidak terhapus saat simpan.
- Detail yang gagal dimuat tidak diganti dengan form kosong untuk penyuntingan.
- Setelah simpan, editor tetap terbuka untuk melanjutkan alur editorial.
  ID berita, versi terbaru, dan URL editor dipertahankan, termasuk setelah
  penyimpanan inti berhasil tetapi media/SEO gagal. Percobaan ulang memperbarui
  berita yang sama. Pesan kegagalan parsial tetap ditampilkan.
- Perubahan naskah/SEO yang belum disimpan atau penyimpanan parsial menahan
  tombol transisi. Pemeriksaan hak akses dan aturan transisi backend existing
  tetap berlaku; guard UI tidak menggantikan authorization backend.
- Detail/list berita publik membaca status terbaru tanpa cache 60 detik.

## Verifikasi

- Regresi terarah `node scripts/test-news-rendering.mjs`: PASS.
- Build Docker final Web Publik/Admin (lint, typecheck, production build): PASS.
- Dua container frontend healthy; identitas semua container lain tetap sama.
- Berita tes-berita-001: HTTP 200, tiga gambar terkelola dirender; gambar publik yang diperiksa HTTP 200.
- Browser publik: judul Tes Berita 001 dan ketiga gambar selesai dimuat; tidak ada halaman error.
- BFF preview tanpa sesi: HTTP 401, akses privat tetap ditolak.
- Pratinjau Admin dengan sesi QA belum diverifikasi secara visual: cookie menampilkan akun, tetapi request data ditolak Unauthorized. Tidak ada perubahan pada identity/SSO untuk melewati kondisi tersebut.
- Tidak ada commit/push Git, dependency baru, migrasi, atau perubahan identity/SSO.
- Pengujian dibatasi pada rendering/rute preview, build affected frontend,
  dan pemeriksaan berita contoh. Tidak ada berita dibuat, diedit, atau diubah
  statusnya untuk keperluan QA.
- Audit dependency online tetap dilewati sesuai keputusan pengguna sebelumnya.

Backend/API/database/Moodle bukan target perubahan. Penyimpanan berita dan
relasi media/SEO existing tetap beberapa operasi; penanganan kegagalan parsial
tidak mengklaim transaksi atomik baru.
