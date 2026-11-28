# Pelatihan Penuh — audit dan perbaikan progres

Tanggal: 13 Oktober 2026. Scope: lokal, TASK-013 dan alur pendaftaran terkait.

## Bukti awal

- Moodle API: course 28, learner ID 13, progres aktivitas 100%, formal completion
  false; 12 aktivitas terlacak dan belum ada kriteria completion course.
- Dengan token integrasi lokal, `core_enrol_get_users_courses(userid=13)`
  mengembalikan daftar kosong dan endpoint completion course 28 menghasilkan
  `cannotviewreport`. Core menyaring course berdasarkan akses akun pemanggil,
  bukan hanya enrolment learner.
- Agregator Portal mengubah progres null menjadi 0 dan melabelinya fresh.
- Admin pendaftaran hanya mempunyai status administrasi; tidak ada pembacaan
  progres peserta. Halaman Portal membaca no-store tetapi tidak menyegarkan
  server-rendered data ketika pengguna kembali dari tab Moodle.
- Confirm/manual enrollment menelan kegagalan Moodle dan tetap dapat menyimpan
  confirmed. Event inbox belum memiliki publisher Moodle; bukan sumber progres.
- Working tree sudah berisi perubahan pengguna, termasuk kapasitas cohort,
  review, media, dan UI. Perbaikan mempertahankan perubahan tersebut.

## Rencana implementasi

1. Kontrak plugin read-only dengan capability integrasi `readanalytics` yang
   sudah ada; baca active enrolment dan progres menggunakan Moodle APIs.
   Tidak mengubah role, Identity/SSO, core, atau aturan completion.
2. Adapter menggunakan kontrak tersebut; agregator mempertahankan unknown,
   provenance degraded, dan membedakan aktivitas 100% dari kelulusan formal.
3. Admin membaca progres per peserta sesuai permintaan melalui agregator yang
   sama, tanpa mengambil seluruh dataset atau membuat state belajar kedua.
4. Refresh Portal saat kembali ke tab dan refresh manual; Admin modal membaca
   ulang progres tanpa mengganggu form editor.
5. Kegagalan enrolment tidak lagi menghasilkan konfirmasi sukses semu.
6. Regression tests adapter/domain/HTTP/plugin, lint/typecheck dan guards UI;
   uji runtime dengan token integrasi tanpa mengubah data belajar asli.

## Verification

| Gate | Hasil |
|---|---|
| Go: Moodle adapter, training, enrollment, learning, seluruh HTTP handler tests | PASS |
| Go vet untuk modul berubah dan runtime integration test | PASS |
| Runtime read-only: peserta existing → Moodle → adapter → agregator learner dan Admin | PASS: aktivitas 100%, formal completed 0/1, kedua surface sama |
| Moodle restricted Web Service sesudah registrasi | PASS: course 28 = 100%, course 29 = 0%, status formal unavailable, last access tersedia |
| Caller tanpa capability integrasi | PASS: nopermissions; tidak ada perubahan role |
| PHP syntax untuk kontrak, test, metadata/upgrade, language string | PASS |
| Portal/Admin targeted lint dan typecheck | PASS |
| Portal/Admin Docker production lint/typecheck/build | PASS; refinements hanya membangun ulang frontend terkait |
| Training contract, vendor foundation kedua app, Admin theme/no-orange | PASS |
| OpenAPI final, Redocly 2.7.0 | PASS |
| Diff check pada file scope perbaikan | PASS; whitespace pada diff pengguna di luar scope tidak diubah |
| Health sesudah recreate API/Portal/Admin lokal | PASS |
| HTTP smoke health/detail publik/session Admin | PASS: 200 |
| HTTP progres learner/Admin tanpa login | PASS: 401 |
| Browser detail publik 1280px | PASS: metadata/course/freshness bertimestamp tampil, tanpa overflow horizontal |
| Browser autentikasi learner dan dialog Admin | Belum dijalankan: sesi login QA tidak tersedia; tidak diklaim PASS |
| PHPUnit Moodle | Test ditambahkan, belum dijalankan: PHPUnit/test environment tidak tersedia pada image Moodle produksi lokal |
| PR/protected CI/produksi | Tidak dibuat/dijalankan/dideploy; scope tetap lokal |

Plugin v0.4.4 sudah terdaftar melalui official Moodle upgrade. Guard memastikan
installed version sebelumnya 2026091503 dan tidak ada plugin lain yang menunggu
upgrade; savepoint role/Identity lama sudah terlampaui dan tidak dijalankan.
Core Moodle tetap 5.2.2 build 20260810. Source plugin sudah di-bind-mount
read-only dari repository; tidak perlu menyalin file ke mount tersebut.
Tidak ada schema migration baru, perubahan kriteria belajar, fixture, atau
penghapusan enrolment. Refresh aplikasi memakai helper `Invoke-Compose` dari
wrapper resmi dengan `--no-deps`, `--wait`, tanpa action rekonsiliasi SSO.

Kegagalan awal test HTTP dalam sandbox diselesaikan dengan izin loopback untuk
test yang sama. Satu refinemen dialog Admin menemukan lint error efek sinkron;
diperbaiki dengan penyelesaian Promise async, tanpa menonaktifkan lint. Negative
capability check awal memakai peserta yang juga privileged, sehingga bukan
kasus deny yang valid; pengujian diulang dengan caller tanpa capability dan PASS.

## Alur fitur dan tanggung jawab

| Tahap | Pemilik / jalur | Hasil audit dan perilaku akhir |
|---|---|---|
| Penyusunan program | Admin → training API → Portal DB | Metadata, urutan course, required/optional, cohort dan workflow editorial tetap milik Portal; bukan course/gradebook kedua. |
| Katalog publik | Published program → Moodle visible catalogue | Program unpublished/archived tidak boleh tersedia sebagai detail publik; outage Moodle tidak menghilangkan metadata editorial. |
| Identitas | Mapping federasi yang sudah final | Dipakai apa adanya; tidak mengubah resolver, role, akun, SSO, Keycloak maupun login observer. |
| Permohonan learner | Authenticated sub → cohort → pending | Status administratif berbeda dari akses course dan completion. Kapasitas cohort dari perubahan pengguna tetap dipertahankan. |
| Konfirmasi/manual | Portal → adapter → Moodle manual enrol API | Seluruh course harus berhasil didaftarkan sebelum confirmed disimpan; error mapping/enrolment menjadi 503. |
| Kegagalan parsial enrolment | Moodle authoritative | Portal tetap pending; enrolment upstream yang sudah sukses tidak dihapus. Retry melalui API Moodle idempotent; tidak ada transaksi lintas database atau kompensasi destruktif. |
| Membuka kegiatan belajar | CTA agregator → course Moodle | Hanya akses yang terkonfirmasi menghasilkan start/review. Confirmed Portal saja tidak lagi menjanjikan akses Moodle. |
| Aktivitas dan progres | Completion tracking Moodle → plugin v0.4.4 | Baca active enrolment dan persentase resmi Moodle tanpa mengandalkan hak melihat profil/participants pada core enrolment list. Membuka course saja bukan aktivitas complete. |
| Agregasi program | Training domain | Rata-rata seluruh course, completed formal bernilai 100, non-enrolled bernilai 0. Unknown enrolled progress tidak menjadi 0 dan menggagalkan persentase agregat dengan provenance degraded. |
| Kelulusan formal | Kriteria course + cron Moodle | completed hanya dari Moodle; 100% aktivitas bisa tetap incomplete/unavailable. Pembaruan tidak membuat kriteria kelulusan baru. |
| Pembelajaran Saya | Plugin → learning API → Portal | Course/progres/last access aktual. Statistik dan transkrip tidak lagi mengubah progres 100% menjadi completion formal. Endpoint completion memakai status plugin, menghindari cannotviewreport. |
| Pemantauan Admin | Stored enrollment ID → domain → training aggregator | Pembacaan per peserta sesuai permintaan, dilindungi role yang sudah diizinkan dan private/no-store; tidak menerima learner identity dari browser. |
| Kembali dari Moodle | Tab focus / visibility → refresh | Server data dibaca ulang tanpa polling seluruh dataset; tombol manual tersedia di Portal dan dialog Admin. |
| Nilai, sertifikat, ulasan | Adapter/API fitur masing-masing | Gradebook dan penerbitan sertifikat tetap Moodle; ulasan menggunakan governance enrolment yang ada. Tidak menerbitkan sertifikat hanya karena progres aktivitas 100%. |
| Event inbox | Signed ingestion → inbox processor | Boundary penerimaan tersedia, publisher aktivitas Moodle belum ada. Live read tidak bergantung event; perbaikan tidak menjanjikan push real-time ketika tab tidak pernah dibuka/di-refresh. |
| Statistik Admin | Moodle analytics → analytics-worker → learning_daily | Snapshot agregat, bukan persentase aktivitas peserta. Worker source berjalan setiap 5 menit; completion_rate memakai formal course completion pada cohort student yang eligible dan mengecualikan site admin/staf non-learner. |

## Konfigurasi Moodle yang perlu dibedakan dari bug integrasi

Data contoh lokal yang dibaca melalui Moodle APIs (tanpa query SQL Moodle):

| Course | Tracking | Aktivitas terlacak | Kriteria completion course | Progres learner contoh |
|---|---|---:|---|---|
| 28 | aktif | 12 | belum tersedia | aktivitas 100%, formal false |
| 29 | aktif | 6 | belum tersedia | aktivitas 0%, formal false |
| 30 | aktif | 4 | tersedia | tidak ada enrolment aktif dalam sampel |
| 27 | aktif | 3 | belum tersedia | tidak ada enrolment aktif dalam sampel |

Pemilik pembelajaran perlu menentukan kriteria course di Moodle bila menghendaki
kelulusan formal (aktivitas wajib, passing grade, manual completion, dan sebagainya).
Agent tidak memilih kebijakan kelulusan atau mengubah kegiatan belajar pengguna.
Waktu formal completion dapat mengikuti cron Moodle; tidak memaksa reaggregate
atau menulis completed ke database Portal. Tidak ada fixture belajar baru dibuat.
Statistik Admin tidak perlu naik ketika aktivitas mencapai 100% tetapi formal
completion masih false. Snapshot statistik memakai periode pelaporan dan
sinkronisasi worker, sedangkan dialog peserta membaca langsung saat diminta.
Freshness worker lokal terakhir yang dibaca: 13 Oktober 2026 07.40.13 WIB
(`2026-10-13T00:40:13.536912Z`). Tidak mengubah eligibility statistik agar akun
administratif dianggap learner.

## Batas audit

Fitur nilai/sertifikat memakai kontrak tersendiri; audit ini memverifikasi batas
ownership, bukan mendesain ulang gradebook, penerbitan sertifikat, transkrip,
atau event publisher. Estimasi jam belajar dan fallback tampilan nilai pada
transkrip lama bukan evidence formal dari Moodle. Tidak digunakan sebagai
sumber progres atau kelulusan dalam perbaikan ini.

## Rollback lokal

Image API/Portal/Admin sebelumnya disimpan dengan suffix
`progress-rollback-20261013-01a13291`. Rollback aplikasi memakai image tersebut
dan recreate hanya tiga service, tanpa migrasi atau rekonsiliasi SSO.
Kontrak plugin bersifat additive: pertahankan registrasi v0.4.4 saat rollback
aplikasi; function lama tetap tersedia. Jangan menurunkan version ledger,
memodifikasi role, menghapus enrolment atau menghapus volume.
