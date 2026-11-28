# Sinkronisasi Manajemen Banner — 16 Oktober 2026

## Penyebab

API publik sudah memakai WHERE is_active=TRUE, urutan sort_order/created_at dan limit tiga. Beranda Portal sebelumnya menyimpan hasil selama 60 detik, lalu mengganti respons kosong/error dengan tiga slide bawaan yang identik dengan seed banner. Akibatnya banner yang dinonaktifkan bisa tetap muncul. Saat media hanya berhak tampil melalui banner aktif, slide lama juga dapat kehilangan gambar. Halaman Publik yang sudah terbuka tidak membaca ulang daftar; slider dapat mengakses indeks di luar array ketika jumlah slide berubah.

## Perubahan

- Loader server memakai no-store dan timeout; model publik menyaring is_active=true, mengurutkan dan membatasi tiga item. Tidak ada fallback slide statis, baik saat kosong, respons tidak valid, maupun API gagal.
- Proxy frontend publik `/api/banners` meneruskan hasil terpetakan tanpa cache dan tanpa informasi audit/aktor. Browser tetap tidak mengakses API internal atau MinIO. Endpoint Go/OpenAPI tidak berubah.
- Komponen beranda memperbarui setiap 15 detik saat terlihat, saat fokus, serta saat kembali ke tab. Request tidak tumpang tindih; memiliki timeout, abort dan cleanup. Kegagalan verifikasi mengosongkan slide lama. Ketika tidak ada banner aktif, carousel hilang; hanya spacer gelap setinggi navigasi yang mempertahankan kontras header fixed.
- Slider membatasi indeks sesuai jumlah terbaru, memakai identitas slide, menyembunyikan panah bila hanya satu slide, dan tidak merender carousel ketika kosong. Media URL absolut kanonis dinormalisasi ke proxy lokal; URL gambar/CTA menolak skema berbahaya.
- Admin memperbarui state dari data server ketika tidak sedang mengisi dialog/menyimpan; kegagalan daftar ditampilkan sebagai error, bukan nol. Filter/page size mengulang halaman pertama; halaman dipangkas setelah data berkurang. Sorting CTA/posisi bekerja; pratinjau dan aksi tidak menawarkan sorting palsu. Switch memiliki label aksesibel; aksi dinonaktifkan saat penyimpanan. Tautan Beranda Publik memakai PORTAL_PUBLIC_BASE_URL yang sudah ada dan penjelasan interval sinkronisasi ditampilkan.

## Verifikasi dan rilis

- PASS `scripts/verify-banner-sync.mjs`: aktif/nonaktif/kosong, urutan, URL, no-store/error, slider 3→2→1→0, polling/fokus/outage/cleanup dan tidak ada fallback statis.
- PASS kontrak Banner Admin, fondasi kedua vendor --no-git, theme dan no-orange Admin.
- PASS lint/typecheck/production build kedua frontend di Docker.
- PASS Web/Admin healthy; 17 container lain tidak berubah. Tidak mengubah backend, API kontrak Go, migrasi, schema, SSO, izin atau dependency.
- PASS QA browser: tiga gambar media nyata termuat; nonaktifkan satu banner menjadi dua slide di Publik tanpa reload. Seluruh banner nonaktif menghilangkan carousel dan tidak menghidupkan slide bawaan. Status awal sebelum QA adalah tiga aktif dan dipulihkan setelah pemeriksaan; hanya status diubah sementara melalui UI resmi, tanpa penghapusan banner/media. Detail akhir `.tmp/banner-sync-release-20261016/qa-runtime.json`.
- Tidak melakukan Git atau audit online/test suite luas.

Snapshot `.tmp/banner-sync-release-20261016` memakai baseline Portal tabel dan baseline Admin workflow fit yang sudah berjalan, hanya delapan file frontend di-overlay. Source hashes sama dengan build. Rollback image: `teman-belajar-web:banner-sync-rollback-20261016` dan `teman-belajar-admin:banner-sync-rollback-20261016`. Log build/deploy dan identitas container sebelum/sesudah ada di direktori tersebut. Perubahan status QA menghasilkan audit/notifikasi normal aplikasi; tidak ada penghapusan data.
