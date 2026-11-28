# Permintaan Perubahan Data — 14 Oktober 2026

## Hasil

Fitur pengajuan bersama tersedia untuk sembilan modul yang diminta: Program Pelatihan, Jalur Belajar, Microlearning, Webinar, Knowledge, Berita, Pengumuman, FAQ, dan Galeri Media. Pengelolaan Banner, Taksonomi, Hierarki Pengetahuan, Pustaka Media, serta Konfigurasi Platform juga memiliki pintu pengajuan. Antrean mendukung 15 jenis target; jenis dan ID dipilih dari data server, bukan input akun bebas.

Alur: pilih konten → isi kolom/usulan/alasan → pengajuan pending → Portal Administrator menyetujui/menolak, termasuk pengajuan sendiri → penerapan melalui editor/API existing → Administrator mencatat completed. Pemohon dapat membatalkan pending. Approved selalu ditampilkan sebagai belum diterapkan; tidak ada perubahan data, pembukaan kunci, atau pemberian hak akses otomatis.

Tombol Program Pelatihan yang sebelumnya hanya membuka kunci lokal diberi label penyuntingan sesuai akses. Tombol permintaan yang sebenarnya membuka halaman pengajuan terpisah agar draf editor tidak hilang. Wewenang editor/API existing tetap berlaku.

## Integritas dan keamanan

- Aktor diambil dari token terverifikasi; body tidak dapat menentukan identitas pemohon/penentu keputusan.
- Non-Administrator hanya membaca tiket sendiri. Administrator membaca antrean global dan dapat menyetujui/menolak pengajuan sendiri sesuai permintaan pengguna lanjutan.
- Target menggunakan allowlist tabel Portal, tanpa query ke database Moodle atau perubahan identity/SSO/RBAC.
- ID source mengikuti domain: Webinar SERIAL, modul lain UUID. ID UUID dinormalisasi sebelum pemeriksaan keunikan.
- Satu tiket aktif per akun/konten. Keputusan memakai expected_version dan kondisi status untuk menolak race/stale update.
- Tiket/status serta riwayat dicatat dalam transaksi; API tidak menyediakan edit/hapus riwayat.
- Payload dibatasi, unknown fields ditolak, query SQL parameterized, dan I/O handler memiliki timeout.
- Tidak ada dependency baru atau pengiriman notifikasi eksternal. Penerima menerima melalui antrean dan inbox akun persisten (lihat delta notifikasi di bawah).

## Bukti verifikasi

- Unit domain: authority, self approval, private queue, input, normalisasi UUID dan ID Webinar: PASS.
- Handler: missing identity, forged actor, trailing/oversized JSON: PASS.
- Schema integration: duplicate active request, expected version/stale decision, audit FK dan rollback keputusan: PASS. Semua fixture di-rollback; tidak ada tiket QA dipersistenkan.
- Kontrak OpenAPI valid YAML; seluruh path/schema existing dibandingkan dan tetap sama. Endpoint/skema baru additive.
- Admin theme dan no-orange: PASS. Foundation presentation/assets/font lokal: PASS memakai --no-git. Verifikasi Git tree vendor dilewati; vendor ORIGINAL tidak diedit.
- Guard vendor sempat menjalankan Git read-only sebelum teridentifikasi. Tidak ada commit/push/branch/staging; pemeriksaan setelahnya tidak memakai Git.
- Build final API/Admin, termasuk lint/typecheck/build Admin: PASS. Kedua container healthy; semua container lain tetap identik.
- Migration 034: PASS dengan checksum strict; hanya migration tersebut pending. Checksum migration lama diverifikasi tanpa adopsi/perubahan.
- Runtime API anonim: HTTP 401. Pengujian keputusan dengan akun browser nyata belum dilakukan; sesi QA sebelumnya tidak memiliki token API valid.
- Audit dependency online tetap dilewati sesuai keputusan pengguna sebelumnya.

## Operasi dan rollback

Migration 034 hanya menambah dua tabel dan indeks. Tidak ada konten belajar/editorial existing diubah. Backup Portal DB tersimpan di folder TEMP sebagai tb-before-content-change-034.dump; SHA256 0A008EDF99A980B5A8AFAD058B824B546A35C49740D1EDE96966661592B584FF.

Image sebelum build disimpan sebagai teman-belajar-api:content-change-rollback-20261014 dan teman-belajar-admin:content-change-rollback-20261014. Bila diperlukan, rollback image kedua service melalui helper Compose dengan --no-deps; tabel additive tetap dapat dipertahankan. Jangan restore seluruh database atau menghapus tabel/data tanpa keputusan manusia.

Kontrak proses: docs/governance/CONTENT-CHANGE-REQUESTS.md. API: openapi/openapi.yaml. ERD: docs/diagrams/erd.mmd.

## Delta notifikasi dan keputusan akun sendiri

Permintaan lanjutan pengguna mengizinkan Portal Administrator untuk menyetujui
dan menolak pengajuan sendiri dalam modul ini. RBAC/Keycloak/SSO tidak diubah.
Catatan keputusan wajib, transisi status, optimistic version, dan audit tetap
berlaku. Tombol Tinjau / Putuskan membawa fokus ke rincian; deep link request_id
dari inbox membuka tiket yang relevan dengan pemeriksaan akses server.

Inbox menggunakan application projector dan canonical notification delivery:
riwayat permintaan untuk pemohon/pelaku/Administrator berwenang, serta audit
aktivitas akun sendiri, maksimum 100 event per baca dari retensi 90 hari.
Preferensi dan idempotensi tetap berlaku. Pengajuan lama dipulihkan ketika
inbox/summary dibaca; tidak memutuskan atau memodifikasi pengajuan pengguna.
Event tanpa sumber domain/audit tidak diklaim tercakup. Metadata audit mentah
tidak dimasukkan ke notifikasi. SSE hanya sinyal invalidasi; daftar dan ID
notifikasi berasal dari inbox per akun, tanpa item sintetis atau broadcast konten.
Pembaruan tab aktif setiap 15 detik dan segera setelah aksi lokal.

Bukti delta:
- Tes keputusan sendiri, larangan Editor, status/versi, projector per akun,
  idempotensi, preferensi, dan authority handler terverifikasi: PASS.
- SQL pada PostgreSQL lokal: penerima/privasi, visibilitas Administrator,
  pemulihan riwayat, preferensi: PASS; semua fixture di-rollback.
  Ditemukan schema legacy subject TEXT; query kompatibel TEXT/UUID diperbaiki.
- Formatter Go, guard tema/no-orange dan foundation --no-git: PASS.
- OpenAPI YAML parse: PASS.
- Docker API/Admin build termasuk lint/typecheck/build Admin: PASS.
- API/Admin healthy; container lain identik; API anonim HTTP 401.
- Tanpa Git, audit dependency online, perubahan identity, atau migration baru.
- Browser dengan akun pengguna belum diverifikasi pada delta ini.

Rollback image sebelum delta:
`teman-belajar-api:notification-decision-rollback-20261014` dan
`teman-belajar-admin:notification-decision-rollback-20261014`.
Log build lokal: `%LOCALAPPDATA%/Temp/tb-notification-decision-build.log`.

## Delta panel notifikasi pada zoom browser 100%

Panel sebelumnya memakai daftar max-height 26rem tanpa batas tinggi keseluruhan.
Header, daftar, dan footer dapat melewati viewport sehingga tautan pusat
notifikasi tidak terlihat. Panel kini flex-column dengan tinggi maksimum sesuai
ruang di bawah tombol lonceng sampai batas bawah viewport. Toolbar/footer tidak
menyusut; daftar min-height 0 dan overflow-y auto mengambil ruang yang tersisa.
Posisi horizontal dikoreksi agar panel tetap berada di viewport. Pengukuran
diulang saat resize/scroll dan perubahan visual viewport. Halaman pusat
notifikasi, data, API, dan alur keputusan tidak diubah.

Guard tema/no-orange dan foundation --no-git: PASS. Perbaikan hanya Admin;
rollback image: teman-belajar-admin:notification-layout-rollback-20261014.

Verifikasi layout final: lint/typecheck/build Docker Admin PASS; container
Admin healthy dan semua container lain tetap identik. Pada browser QA
1280x600, footer berada dalam viewport (bawah 285.67px), panel tidak melewati
batas horizontal, daftar overflow-y auto / min-height 0 / flex 1 1 auto: PASS.
Sesi QA kedaluwarsa, sehingga pengukuran browser menggunakan state unauthorized;
daftar 93 notifikasi pengguna tidak diverifikasi langsung. Override viewport
direset setelah pemeriksaan. Tidak ada Git atau perubahan data/notifikasi.
