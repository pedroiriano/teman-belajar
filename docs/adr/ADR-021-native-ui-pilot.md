# ADR-021 Pratinjau UI native Teman Belajar

**Status** · Disempurnakan dan dilanjutkan oleh [ADR-023 Penggantian Penuh Fondasi UI ke Native UI](./ADR-023-native-ui-full-replacement.md) (2026-11-24). Fase 1 publik telah lulus paritas penuh dan berjalan di Docker Lokal (`127.0.0.1:3110`).

## Keputusan

Pratinjau Publik dan Admin memakai HTML semantik dari Go `html/template`, CSS native dan modul JavaScript lokal. Eksekusi server memakai library standar Go. Artefak frontend dapat dilayani langsung dari binary tanpa instalasi npm, bundler, font jarak jauh, CDN, React, ApexCharts, Select2 atau aset template. Logo Teman Belajar dipakai dari aset merek produk.

Definisi ini menjadi dasar pengganti ketentuan presentasi Next.js/Techwind/Cuba pada kelompok rute yang nanti dinyatakan siap. Sampai pengalihan sebuah kelompok disetujui, ADR-018 dan ADR-019 tetap berlaku pada rute yang masih dilayani renderer existing. Aset asli vendor dipertahankan sebagai referensi berlisensi.

## Batas dan cara pengalihan

- `cmd/ui-preview` mendengarkan alamat loopback. Beranda, Berita, Pengumuman, Pengetahuan, FAQ, Pencarian, Galeri serta daftar dan detail publik Microlearning, Jalur Belajar dan Pelatihan Penuh memakai GET anonim ke API Publik. Mode tanpa API menggunakan data contoh. Pilot mengirim noindex, CSP aset lokal, dan no-store. Profil, LMS dan operasi yang memerlukan akun mengarah ke aplikasi aktif.
- Admin memakai antrean dan grafik sintetis. Editor memproses validasi sisi server pada payload contoh, menyimpan satu draf teks di perangkat selama tujuh hari dan memilih berkas secara lokal. Publikasi, ekspor terotorisasi, unggah nyata dan penyimpanan draf per akun akan memakai endpoint existing sesuai hak akses.
- Pilihan Select2 diterjemahkan menjadi combobox native dengan pencarian, keyboard, pengosongan nilai dan nilai form yang tetap terikat pada pilihan sah. Grafik memakai elemen HTML dan informasinya tersedia melalui fokus, hover serta klik. [WAI-ARIA Combobox](https://www.w3.org/WAI/ARIA/apg/patterns/combobox/)
- Alur formal tetap mengacu pada Moodle. Peralihan sesi/BFF yang memerlukan perubahan IAM mengikuti izin terpisah `OVERRIDE IDENTITY BOUNDARY`. Inventaris rute berikut menjadi dasar membuktikan paritas berdasarkan role dan endpoint existing.

## Penerimaan per kelompok rute

1. Catat URL, peran, perilaku setelah login, sumber data, mutasi, kontrak dan status HTTP. Uji terhadap kandidat read-through dahulu, kemudian buktikan E2E memakai data serta akun QA yang berwenang.
2. Validasi SSR tanpa JavaScript, canonical, metadata, sitemap dan status visibilitas konten publik. Pemeriksaan WCAG 2.2 AA mencakup kontras, fokus, layar sempit dan pembaca layar. Cek ukuran transfer, Core Web Vitals dan navigasi pada browser yang didukung. [WCAG 2.2](https://www.w3.org/TR/WCAG22/)
3. Pada staging, alihkan kelompok rute dengan konfigurasi ingress terversi. Pertahankan satu writer per mutasi selama transisi. Pulihkan pemetaan sebelumnya bila akses, integritas, pengalaman, kinerja atau indeks melewati ambang penerimaan. Lepaskan renderer lama per kelompok setelah masa pengamatan dan persetujuan pemilik yang berwenang.

Rujukan [blueprint UI native](../architecture/BLUEPRINT-UI-NATIVE-KMS-LMS-LXP.md), [matriks migrasi rute](../architecture/UI-NATIVE-ROUTE-PARITY.md) dan [gerbang produksi](../runbooks/PRODUCTION-RELEASE-GATE.md).

## Membuka pratinjau

Dari direktori `services/portal-api`, jalankan `go run ./cmd/ui-preview -api http://127.0.0.1:8180`. Beranda berada di `127.0.0.1:3110/`, ruang kerja di `127.0.0.1:3110/admin`, dan editor di `127.0.0.1:3110/admin/editor`. Hilangkan opsi `-api` untuk mode data contoh. Sesuaikan `-portal` dan `-admin` bila origin lokal memakai port lain.

Dari root repository, `./infrastructure/docker/teman-belajar-docker.ps1 native-ui-image-verify` membangun image lokal `teman-belajar-native-ui:preview` lalu menguji rute publik dan Admin contoh melalui loopback di namespace kontainer. Image memakai runtime `scratch` sebagai pengguna non-root. Fixture tidak memublikasikan port atau memerlukan volume dan basis data proyek.

Tambahan komponen untuk pengalihan rute terdiri atas pusat notifikasi dengan tautan ke objek, ringkasan kegagalan bulk per baris, jejak audit, draf per akun dengan deteksi konflik versi, pemulihan aksi yang bisa dibatalkan, dan keadaan kosong/gagal dengan aksi berikutnya yang sesuai role.

Pada enam permukaan dasar dan aksen yang diperiksa, rasio minimum pasangan teks normal adalah 5,43:1 untuk mode terang dan 6,80:1 untuk mode gelap. Garis kontrol kuat mencapai minimum 3,49:1 dan 3,79:1. Perhitungan ini mencakup pasangan token, sedangkan penerimaan WCAG lengkap masih memerlukan pemeriksaan lintas komponen dan teknologi bantu.
