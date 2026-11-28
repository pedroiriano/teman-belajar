# Account security — checkpoint batas 40 menit

Mulai: 14 Oktober 2026 14:49:36 WIB (07:49:36 UTC). Batas: 08:29:36 UTC = 15:29:36 WIB.
Status: BELUM SELESAI / BELUM DEPLOY. Pengguna membatasi proses maksimal 40 menit; berhenti saat batas tercapai.

## Otorisasi
- Override identity sebelumnya dilanjutkan dengan permintaan MFA/passkey, offboarding/session revocation, email recovery, akses sementara.
- SMTP belum tersedia; pengguna memilih menyiapkan fitur dengan status belum dikonfigurasi.
- Auto-review awal menolak perubahan global realm/plugin. Pengguna kemudian eksplisit mengizinkan salinan flow OTP/WebAuthn, view-realm untuk management service, dan plugin v0.4.5 dengan capability revocation.

## Source yang sudah dibuat
- Domain accountsecurity, adapter Keycloak, repository PostgreSQL, API handler dan SessionGuard JWT.
- Migration 036 untuk watermark pencabutan sesi dan lease peran sementara; BELUM DITERAPKAN.
- Admin lifecycle panel, server actions, delegasi role/status BFF ke Go, MFA/passkey/email buttons, session watcher kedua frontend, halaman forgot-password.
- Plugin Moodle revoke_user_sessions dan CLI capability khusus; registry source/version v0.4.5; BELUM UPGRADE DB Moodle.
- Konfigurasi API mendapatkan management credential melalui ignored env; tidak menaruh secret pada source.

## Runtime
- Tidak menjalankan build/recreate api/admin/web baru. Image aplikasi sebelumnya tetap digunakan.
- Backup source: .tmp/account-security-backup-20261014.
- Image rollback: teman-belajar-{api,admin,web}:account-security-rollback-20261014.
- Backup Moodle: .tmp/account-security-moodle-before.sql.
- Rekonsiliasi SSO standar berhasil. Management service kini mendapat view-realm sesuai izin. Salinan flow teman-belajar-browser-security berhasil dibuat, namun browserFlow aktif BELUM DIGANTI dari browser karena langkah konfigurasi gagal sebelum switch.
- Gagal terakhir: URI kcadm subflow dengan spasi menyebabkan Illegal character in path. Alias yang diamati: teman-belajar-browser-security Browser - Conditional OTP. Encode spasi pada URI sebelum retry.
- Tidak menjalankan perubahan peran/profil/kata sandi/offboarding atau pengiriman email pada akun nyata.

## Verifikasi
- PASS: typecheck dan lint file terdampak kedua frontend (sebelum perubahan source berikutnya, terutama skrip realm).
- PASS: Go compile paket terkait, RBAC/permission existing regression.
- PASS: domain accountsecurity regressions (offboarding-before-cleanup, retry, protected/permanent role rejection, expired leased-role-only cleanup, own-account guard, SMTP prerequisite).
- FAIL: adapter Keycloak TestSecurityFeatureContractAndCredentialSanitization: incorrect configured capability state. Investigate Features DTO/response parsing before deployment.
- Belum ada DB integration untuk watermark/lease, kontrak OpenAPI baru belum ditambahkan, perubahan governance/Docker wrapper belum diverifikasi final, lint/build Docker belum dijalankan.

## Work remaining before activation
1. Fix adapter failing test; review role/session saga and fail-closed behaviors.
2. Encode copied subflow URI, activate only approved OTP/WebAuthn delta, assert original flow untouched and no global mandatory MFA/email.
3. Document OpenAPI and canonical account-security configuration / rollback.
4. Apply migration 036 strict, upgrade only plugin + scoped capability, verify Moodle function with unmapped identity (no real session revocation).
5. Build api/admin/web/migrate, recreate only api/admin/web, confirm existing services/learning data.
6. Run targeted DB/session denial and live capability checks; do not enroll real authenticators or send emails without explicit test direction.

This is an incomplete checkpoint, not a release handoff. Do not claim new security features active.
