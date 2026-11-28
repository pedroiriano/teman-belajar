# Penuntasan empat prioritas tinggi

Empat prioritas tetap: transkrip, pendaftaran/cohort/kuota, presensi webinar ke
Jalur Belajar, dan kelulusan/sertifikat empat kursus. Tidak mencakup IAM tertunda,
SMTP, Beranda P2 atau persistensi riwayat Pengetahuan P2.

## Delta penuntasan

- Pendaftaran manual mengirim subject akun existing dari pembacaan direktori
  existing, bukan email sebagai subject. Tidak membuat/mengubah akun atau role.
- Pengecualian periode pada permohonan pending disimpan sebelum konfirmasi;
  permohonan yang telah terkonfirmasi tetap idempoten setelah deadline.
- Hilangkan program/cohort contoh, bedakan kegagalan API dengan data kosong,
  dan laporkan kegagalan parsial bulk serta sinkronisasi Moodle secara jujur.
- Verifikasi akhir terarah untuk transkrip, konkurensi/retry PostgreSQL, presensi,
  matriks kebijakan kursus, kepemilikan/kelanjutan PDF yang baru diperbaiki.

## Rilis

Baseline API dari business-flows-20261019; Admin dari sidebar-certificate-20261019.
Portal dan plugin v0.4.8 dipertahankan kecuali hasil verifikasi membuktikan perlu
koreksi. Tidak menyalin bootstrap IAM, tidak menjalankan migrasi umum atau Git.

## Hasil dan batas

Dilanjutkan 20 Oktober 2026. Delta implementasi selesai:

- Subject manual dibaca dengan query email exact/max2 menggunakan reader
  direktori Admin existing; akun nonaktif, ambigu, dan lookup gagal ditolak sebelum
  API pendaftaran. API menolak substitusi email sebagai subject. Tidak ada row
  enrollment legacy email-as-subject pada runtime saat diperiksa (count0).
- Alasan pengecualian pending disimpan dengan actor sebelum reservasi/sinkronisasi;
  alasan pada reservasi tidak dapat ditimpa. Kegagalan manual ikut masuk audit.
  Repeat confirmed tidak membuat enrolment ulang setelah deadline.
- Sumber pilihan program hanya program publik terbit; gelombang scheduled yang
  belum berakhir. Tidak fallback ke draft/program/cohort contoh. Empty dan error
  dibedakan. Bulk mengolah setiap ID hanya sekali, membatasi 100 per operasi dan
  mengembalikan jumlah berhasil serta ID gagal. Form memperbarui daftar saat
  sinkronisasi gagal dan mengarahkan retry pada permohonan yang sama.
- QA menemukan form manual terlalu tinggi: tinggi maksimum mengikuti viewport,
  dengan scroll di dalam form serta label nama/email yang terhubung ke input.
- Regresi pembatalan menemukan shortcut idempotensi presensi mendahului validasi
  webinar batal. Urutan diperbaiki: penandaan hadir/absen pada sesi atau registrasi
  batal ditolak; pembatalan berulang tetap boleh sebagai no-op. Jalur Belajar
  sudah menolak completion dari webinar batal dan kini dibuktikan dengan fixture.

| Prioritas | Bukti acceptance criteria |
| --- | --- |
| 1 Transkrip | PASS domain, adapter visibilitas, Node layar/CSV/cetak; browser berakun menampilkan Belum tersedia untuk bukti akademik kosong, 2 kursus/0 selesai formal, 1 sertifikat terbit terpisah. Portal tidak dibangun ulang. |
| 2 Pendaftaran | PASS regresi domain/manual/action/handler audit; PostgreSQL terisolasi: perebutan satu kursi, reservasi/retry/fencing, pending override dan sync gagal; reader direktori nyata read-only; browser menolak akun UAT yang tidak ada tanpa mengirim enrollment. |
| 3 Presensi | PASS PostgreSQL: sebelum mulai ditolak, akhir waktu bukan bukti hadir, List/Detail/Path mengikuti hadir dan koreksi absent, sesi batal tidak menyelesaikan langkah dan menolak hadir ulang. Tidak mengubah presensi nyata. |
| 4 Sertifikat | PASS pembacaan native kursus27/28/29/30: tracking dan kriteria3/12/6/1, modul210/242/243/244, guard formal, tidak sirkular, privasi terjaga, PDF preview native valid masing-masing68KB. SPBE80 dan MTCNA75 tetap; tidak membuat issue atau nilai. Bukti PDF UAT dan kelanjutan SSO v0.4.8 dari handoff sidebar dipertahankan. |

PASS kontrak OpenAPI YAML/referensi; build API/Admin dan lint/typecheck Admin;
guard vendor foundation `--no-git`, tema/no-orange, serta regresi sidebar.
Log tes pertama menemukan fixture domain lama tanpa cohort dan masih menganggap
kegagalan manual tidak boleh disimpan. Fixture diperbarui untuk kontrak pending
yang dapat di-retry, tanpa melemahkan assertion. Gunakan `retest.log`, bukan
menganggap `targeted-tests.log` lulus penuh. Regresi pembatalan awal FAIL;
hasil sesudah perbaikan ada di `attendance-cancellation-final.log`.

Seluruh fixture database memakai schema terisolasi dan cleanup. Tidak mengubah
nilai, percobaan ujian, kelulusan atau penerbitan sertifikat peserta nyata;
tidak membuat/mengubah akun, role, SMTP, Moodle core atau schema Portal.

Batas verifikasi: full PHPUnit belum tersedia; assertion native/runtime dan
integrasi terarah digunakan untuk acceptance criteria. Printer fisik, seluruh
kombinasi perangkat/role, dan pengiriman email SMTP tidak diklaim lulus.
Browser QA sebelumnya belum dapat merender PDF inline; native PDF, kepemilikan
dan continuation SSO sudah terverifikasi terpisah. Peserta tetap harus memenuhi
syarat belajar yang sah; agent tidak menyelesaikan ujian mereka.

Bukti tersimpan di `.tmp/priority-close-20261020/`: manifest, snapshot terpilih,
source-before, log build/tests/audit/attendance, course-policies.json,
directory-result.json, runtime before/after dan bukti visual. Hasil final health
dan pemeriksaan ukuran form dicatat setelah build koreksi terakhir aktif.

## Penutupan rilis — 20 Oktober 2026

PASS build terakhir API dan Admin (`build-api-final.log`,
`build-admin-final.log`), termasuk lint/typecheck Admin. PASS penerapan wrapper
`up --no-build --no-deps --wait api admin`; keduanya healthy. Hanya dua container
itu berubah; 16 container berjalan lainnya, termasuk Portal/Moodle/DB, mempertahankan
ID. Tidak menjalankan migrasi Portal atau bootstrap IAM. Endpoint lifecycle khusus
IAM tetap404. Tanpa login, endpoint transkrip dan pendaftaran Admin401.

PASS fresh policy assertions: Office mempertahankan item58≥80%, SPBE Post Test80
dan MTCNA75 memakai automatic completion yang mensyaratkan pass grade, ITIL4 tetap
course grade75. Semua sertifikat privat dan template pratinjau native valid.
Tidak menerbitkan sertifikat resmi untuk membuat pengujian lulus.

PASS browser Admin dengan session existing: pilihan program/cohort nyata; input
UAT akun yang tidak ada mendapat penolakan, tanpa row pendaftaran baru. PASS form
final: batas atas16px, bawah508px pada tinggi viewport524px, isi scrollable.
Label nama/email dapat diakses melalui nama field. Bukti visual:
`manual-form-final.png`; bukti validasi akun: `manual-account-validation.png`.
PASS browser transkrip berakun tetap membedakan nilai/progres/kelulusan/sertifikat.
Schema fixture tersisa0.

Status: empat prioritas SELESAI untuk acceptance criteria aplikasi di Docker lokal.
Batas printer fisik, penampil PDF browser QA, full PHPUnit dan SMTP tetap dinyatakan
sesuai bukti di atas; bukan klaim seluruh sistem bebas bug atau semua pengujian
telah dilakukan. Tidak ada keputusan kebijakan empat kursus yang masih menunggu.
Nilai dan tindakan belajar peserta nyata tetap milik peserta/Moodle.

Checkpoint aktif berikutnya adalah `.tmp/priority-close-20261020/` untuk API/Admin,
dengan Portal dari business-flows-20261019 dan plugin v0.4.8 yang tetap aktif.
Gunakan `compose.closure.yml` dan snapshot terpilih; jangan membangun seluruh
working source yang masih memuat IAM tertunda. Backup/checkpoint sebelumnya
dipertahankan, tidak melakukan rollback atau mengklaim image rollback lama tersedia.
