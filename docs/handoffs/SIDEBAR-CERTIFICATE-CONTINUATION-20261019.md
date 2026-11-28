# Sidebar dan kelanjutan unduh sertifikat

## Cakupan dan rencana

1. Sidebar menggunakan grup rute aktif saat login/muat ulang dan setiap navigasi,
   termasuk halaman detail. Pilihan accordion manual berlaku pada halaman saat ini.
   Abaikan localStorage grup lama; tetap satu grup terbuka dan filter akses existing.
2. URL unduh sertifikat menggunakan issue yang sudah terbit, melalui endpoint plugin
   dengan tujuan lokal tetap. Ketika sesi Moodle belum ada, gunakan login bridge
   existing, lalu lanjutkan ke PDF native setelah pemeriksaan kepemilikan.
3. Regresi route/ownership/continuation, build Admin lint/typecheck, QA browser terarah.
   Tidak menjalankan Git, mengubah nilai/kelulusan, menerbitkan sertifikat nyata,
   mengubah konfigurasi Keycloak atau login bridge.

## Isolasi rilis

Snapshot Admin berasal dari rilis aktif `.tmp/business-flows-20261019/release`;
hanya shell, navigasi dan regresinya yang ditambahkan. API/Web mempertahankan
checkpoint aktif, termasuk pengecualian IAM tertunda. Plugin bind mount lokal
menambah endpoint konten sertifikat; build 2026101902/v0.4.8 tanpa migrasi schema.

## Verifikasi

PASS regresi Node rute Dashboard, modul, detail, prefix serupa, visibilitas menu,
serta reset desktop/mobile. PASS guard vendor foundation Admin (`--no-git`),
theme dan no-orange. PASS Docker Admin lint, typecheck dan production build.
Penerapan hanya Admin, healthy; 17 container berjalan lainnya mempertahankan ID.
API/Web tidak dibangun ulang, dan snapshot aktif sebelumnya dipertahankan.

QA browser berakun mereproduksi Dashboard dengan grup Learning terbuka sebelum
koreksi. Setelah koreksi: reload membuka Workspace/Ringkasan; accordion CMS
menutup grup lain; navigasi Berita membuka CMS; kembali melalui logo membuka
Workspace/Ringkasan. Sumber desktop/mobile sama dan kedua instance keyed pathname.

PASS syntax PHP dan upgrade CLI plugin ke 2026101902/v0.4.8 tanpa perubahan
versi Moodle. UAT read-only issue1 milik akun13/course31: target native customcert2
benar, empat kasus foreign/missing/invalid ditolak dengan error yang sama, PDF
native valid 68.429 byte, jumlah sertifikat akun tetap. Tidak mengubah nilai,
percobaan, kelulusan, hak akses, konfigurasi Keycloak atau bridge login existing.

HTTP dengan cookie jar baru membuktikan certificate.php → login bridge existing →
native OAuth2 → provider Keycloak yang terkonfigurasi, dengan wantsurl tepat kembali
ke issue1. Parameter wantsurl eksternal diabaikan. Portal berakun sesudah reload
menampilkan URL entrypoint baru. Native customcert sudah memakai require_login
untuk menyimpan URL; modul native tidak diubah. Perbaikan mengarahkan tautan unduh
melalui bridge SSO dan continuation konten yang eksplisit, bukan halaman login
native yang memerlukan pemilihan provider secara manual.

Batas: browser QA menampilkan halaman PDF kosong sehingga rendering/unduh PDF
melalui browser tersebut dan printer fisik belum dibuktikan; generasi native PDF,
target unduh, kepemilikan dan fresh-session continuation sudah terbukti terpisah.
PHPUnit test ditambahkan; suite belum dijalankan karena environment belum tersedia.
Sesi SSO yang benar-benar kedaluwarsa tetap membutuhkan login normal.

Bukti: `.tmp/sidebar-certificate-20261019/{qa-result.json,delivery-result.json,
continuation-result.json,build-admin.log,deploy-admin.log,sidebar-route-final.png}`.
Manifest snapshot Admin dan plugin tersimpan di direktori yang sama. Snapshot Admin
lama tetap tersedia pada `.tmp/business-flows-20261019/release/apps/admin-web`.
Tag rollback image lama gagal karena digest container tidak tersedia pada image
store; tidak mengklaim tag tersebut ada. Rollback Admin memakai rebuild snapshot
lama bila diperlukan; rollback plugin harus forward-only, tidak menurunkan versi.
Tidak melakukan rollback, Git, audit online, migrasi Portal atau penerapan produksi.
