# Pengelolaan Akun dan Hak Akses — 14 Oktober 2026

## Otorisasi dan batas perubahan

Pengguna memberikan `OVERRIDE IDENTITY BOUNDARY` untuk penyempurnaan hak akses dan penambahan perubahan profil/kata sandi. Fitur lain diminta sebagai rekomendasi. Implementasi lokal; tidak ada operasi Git. Realm, credential nyata, alur callback OIDC, dan integrasi Moodle tidak diubah.

## Fitur dan cara menggunakan

- Admin: menu akun pada header → **Profil & Keamanan Akun** (`/dashboard/account`).
- Portal: **Profil → Akun** (`/profile?tab=account`).
- **Ubah Profil** / **Ubah Kata Sandi** memulai action resmi Keycloak melalui NextAuth (`UPDATE_PROFILE` / `UPDATE_PASSWORD`, `max_age=0`). Verifikasi akun, CSRF/state/PKCE, callback lokal, dan kebijakan sandi tetap mengikuti SSO. Pembatalan tidak dianggap berhasil.
- **Keamanan & Sesi SSO** membuka Account Console. Kapabilitas autentikator mengikuti konfigurasi realm yang tersedia.
- Admin **Pengguna → Detail** mempertahankan edit profil, pemetaan peran produk, aktivasi/nonaktivasi, dan menambah **Wajibkan Ubah Kata Sandi Saat Login Berikutnya**. Status permintaan tersimpan ditampilkan; required actions lain dipertahankan. Tidak membaca sandi lama atau mengirim email otomatis.
- Perubahan email oleh Admin menghapus flag terverifikasi jika alamat berubah. Akun sendiri tidak dapat dinonaktifkan atau kehilangan kedua peran Administrator melalui fitur pengelolaan akun.

## Hak akses

- Data pribadi dan mutasi IAM dibatasi ke Portal Administrator / Super Administrator pada server. Kewenangan actor diperiksa kembali pada Keycloak, termasuk akun enabled dan composite roles; cookie lama tidak cukup setelah kewenangan dicabut.
- BFF mutation memeriksa origin tepercaya, UUID, struktur payload, ukuran aktual maksimum 32 KiB, dan allowlist peran. Respons selalu no-store; error otorisasi menjadi 401/403, input 422/413, dependency unavailable 503.
- Kebijakan RBAC memakai PostgreSQL melalui API, normalisasi DTO snake_case → camelCase, dan error penyimpanan nyata. Fallback sukses berbasis memori tidak digunakan. Angka pengguna seed tidak ditampilkan sebagai statistik aktual.
- Policy restrictions ditambahkan pada router Admin yang dipetakan: editorial, pelatihan, media, hierarchy/taxonomy, workflow, batch transitions, jadwal, analytics, konfigurasi, integrasi, webinar, banner, laporan, serta kebijakan roles. Pemeriksaan domain/ownership tetap menjadi batas atas. Endpoint lain mempertahankan otorisasi domain yang ada; matriks bukan otorisasi per field atau per peserta.
- Batch memeriksa izin modul target. Penjadwalan dan publish-now memeriksa izin publish konten target sebelum mutasi. Penjadwal otomatis mengeksekusi pekerjaan yang sebelumnya diterima; perubahan kebijakan tidak membatalkan jadwal lama secara otomatis.
- Super Administrator terverifikasi tetap kewenangan pemulihan; izin tidak dapat dikurangi. Portal Administrator mempertahankan read/edit users dan roles agar tidak terkunci.
- Template kustom persisten tidak membuat realm role dan tidak memberikan hak efektif. Peran produk yang dapat ditetapkan tetap allowlist kanonis di Keycloak; tidak ada pencocokan nama template kustom untuk menaikkan izin.
- Permintaan mutasi kebijakan dicatat di audit sebelum penulisan; audit unavailable menolak mutasi. Catatan `attempt` menyatakan permintaan, bukan bukti hasil sukses. Mutasi akun/role dicatat tanpa sandi/token di log Admin, dan mutasi BFF memakai audit teredaksi yang sama.
- Migration 035 hanya melengkapi entry webinar/banner/reports yang sebelumnya belum ada pada kebijakan Administrator. Entry izin/penolakan yang sudah ada dipertahankan; migration 025 tidak diubah.

## Verifikasi

- PASS: Go regression terarah untuk RBAC, permission middleware, handler Administrator-only, dan jadwal sebelum mutasi.
- PASS: harness eksekusi TypeScript untuk anonymous/Editor/Reviewer denial, akun disabled/peran revoked, policy read/edit, trusted origin, bounded JSON, BFF 401/403, dan kedua tombol SSO pada Portal/Admin.
- PASS: typecheck Portal/Admin; lint file terdampak; user management/RBAC contract; foundation kedua aplikasi dengan --no-git; Admin theme/no-orange.
- PASS: Docker lint/typecheck/build produksi kedua frontend dan kompilasi API/migrator. Migration 035 diterapkan dengan checksum strict untuk seluruh ledger. API/Admin/Portal healthy.
- PASS: runtime BFF users/list/roles/detail anonim 401, API RBAC anonim 401, API health dan Portal 200, lintas-origin mutation 403. Layanan lain mempertahankan container ID.
- Evidence lokal: `.tmp/account-access-docker-build.log`, `.tmp/account-access-migrate.log`, `.tmp/account-access-up.log`; baseline container dan backup kebijakan disimpan sebelum perubahan.
- Tidak menjalankan perubahan profil/kata sandi/peran pada akun nyata. E2E interaktif tersebut belum diverifikasi. Tidak menjalankan npm audit online sesuai instruksi pengguna; tidak ada dependency baru.

## Rekomendasi berikutnya (belum diaktifkan otomatis)

1. MFA/OTP atau passkey untuk Administrator; enforcement dan recovery perlu keputusan konfigurasi realm.
2. Pencabutan sesi/perangkat saat offboarding atau perubahan hak akses, beserta tampilan riwayat keamanan akun.
3. Verifikasi email dan lupa sandi melalui email setelah SMTP/identitas pengirim dikonfigurasi; jangan menggunakan secret email di browser.
4. Masa berlaku akses, approval akses sementara, dan peninjauan berkala peran Administrator.
5. Filter/pagination server-side daftar akun besar serta guard Administrator terakhir lintas akun/concurrent changes.

Referensi: https://www.keycloak.org/docs/latest/server_admin/index.html (application initiated actions dan Account Console).

## Pemulihan lokal

Image lama ditandai `teman-belajar-{api,admin,web}:account-access-rollback-20261014`. Backup kebijakan sebelum migration: `.tmp/account-role-policies-before-20261014.sql`. Snapshot container: `.tmp/account-access-containers-before.jsonl`. Pemulihan data hanya bila disetujui; jangan menimpa kebijakan yang diubah pengguna setelah snapshot.
