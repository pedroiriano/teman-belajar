# Penyempurnaan prioritas tinggi — 19 Oktober 2026

## Rencana dan acceptance criteria

1. Transkrip: course total yang terlihat, tanggal completion resmi, tanpa nilai/jam/tanggal perkiraan; status parsial ikut tercetak.
2. Pendaftaran: validasi cohort/periode server-side; reservasi atomik kuota, retry Moodle idempoten tanpa transaksi jaringan panjang; pengecualian manual beralasan dan diaudit.
3. Webinar: pisahkan read model registrasi/kehadiran; transisi aman dan completion Jalur Belajar hanya dari bukti hadir.
4. Sertifikat: matriks konfigurasi aktual empat kursus; kebijakan yang belum ada menunggu keputusan pemilik.

Baseline: `.tmp/certificate-release-20261017/`. Source IAM tertunda tidak dimasukkan ke rilis. Tidak menggunakan Git. Verifikasi per slice, integrasi PostgreSQL terisolasi, build produksi hanya aplikasi terdampak, health dan UAT representatif. Tidak mengubah pencapaian peserta nyata.

## Implementasi dan keputusan

- Transkrip: hilangkan fallback nilai/progres100, tanggal akses/sertifikat/sekarang dan rumus jam. Tambah provenance/availability dan peringatan parsial; layar, CSV, profil, dan cetakan mengikuti data yang sama. Verifikasi sertifikat privat tidak lagi mendapat URL publik buatan.
- Reader nilai Moodle core gagal pada principal integrasi walaupun data enrolment dapat dibaca. Plugin menyediakan laporan native `gradereport_user` dengan `viewasuser=true` dan capability baca `readanalytics` yang sudah ada. Tidak memberi capability atau mengubah role. Field hidden/date-hidden/needsupdate disaring berlapis.
- Kuota: migrasi038 menambah reservasi dan metadata sinkronisasi/pengecualian, bukan schema IAM. Lock berurutan program→cohort→permohonan, transaksi singkat, panggilan Moodle di luar transaksi, lease/attempt fencing dan retry idempoten. Pengajuan pending belum menjamin kursi. Tidak menambah alur unenrolment.
- Presensi: List/Get membaca attendance_state, peserta attended tetap registered; count konsisten. Validasi waktu/status, koreksi, idempotensi dan jalur audit tetap server-side. Webinar batal tidak menyelesaikan Jalur Belajar.
- Pengguna menyetujui usulan ketiga pelatihan lewat jawaban “Setujui usulan ketiga pelatihan”. Backup resmi27/29/30 dilakukan sebelum perubahan. Aturan SPBE tidak diubah.

| Kursus | Tracking/aktivitas | Kelulusan formal | Sertifikat dan pembatasan |
| --- | --- | --- | --- |
|27 Microsoft Office|3 aktivitas existing|ALL3 aktivitas|Modul210 existing; seluruh pembatasan/privasi/template/proteksi dipertahankan, tambah3 aktivitas dan guard formal; syarat item58≥80% tetap|
|28 SPBE|12 aktivitas; Post Test otomatis lulus80/100|ALL12, aturan yang sudah disetujui|Modul242 existing, ALL12 + Post Test≥80, guard formal; privat|
|29 MTCNA|6 aktivitas; Ujian MikroTIK otomatis berdasarkan ambang existing75|ALL6 termasuk ujian lulus|Modul243 baru, sertifikat internal privat, seluruh aktivitas + nilai ujian + guard formal|
|30 ITIL4 Foundation|4 aktivitas tracking existing|Kriteria nilai akhir kursus≥75 existing dipertahankan|Modul244 baru, sertifikat internal privat; grade≥75 dan guard formal|

MTCNA mengubah penanda completion ujian dari checklist manual menjadi otomatis berbasis nilai existing; tidak menulis nilai, percobaan, atau log peserta. Sertifikat bukan kriteria formal kursus. Tidak menerbitkan sertifikat resmi siapa pun, tidak mengerjakan ujian, dan tidak mengklaim email terkirim.

## Verifikasi yang selesai

- PASS regresi Go domain/handler transkrip, completion, certificate, pendaftaran; adapter visibilitas nilai, identitas peserta tersimpan, dan Jalur Belajar.
- PASS PostgreSQL nyata dalam schema UAT terisolasi: dua konfirmasi serentak berebut1 kursi hanya1 berhasil; kegagalan tetap pending/reserved; attempt lama tidak dapat memfinalisasi retry; konflik penolakan ditolak.
- PASS fixture PostgreSQL presensi: hadir sebelum mulai ditolak, sesi berakhir sendiri tidak menyelesaikan langkah, hadir→List/Detail→completion Jalur Belajar, koreksi absent tidak menjadi completion. Tidak mengubah presensi nyata.
- PASS UAT application service + PostgreSQL + Moodle native: kursus contoh31/akun sendiri13 yang sudah diizinkan; simulasi kegagalan, retry native berhasil, konfirmasi ulang tidak mengulang integrasi. Kursus31 dibuka sementara selama UAT dan disembunyikan kembali dalam finally. Tidak membuat kursus atau peserta baru.
- PASS transkrip akun sendiri melalui Moodle WS:2 kursus tetap tampil, warnings0 setelah reader visibilitas peserta aktif, tidak ada jam perkiraan. Guard nyata menolak penerbitan SPBE akun sendiri yang belum lulus formal.
- PASS Node perilaku transkrip/CSV/cetakan, foundation kedua aplikasi `--no-git`, Admin theme/no-orange. PASS parsing YAML/referensi OpenAPI setelah koreksi indentasi.
- Plugin v0.4.7/build2026101901 di-upgrade resmi; Moodle tetap5.2.2. PHPUnit ditambahkan tetapi belum dijalankan karena lingkungan PHPUnit belum tersedia.

## Koreksi selama eksekusi

- Fixture migrasi lama memiliki BOM: reader test disamakan dengan runner canonical.
- Konfigurasi Office sempat berhenti setelah3 kriteria tersimpan. Auto-review menolak pengulangan sebelum inspeksi. State aktual diperiksa; preflight membuktikan instance/template/privasi/proteksi sama, lalu transaksi per-kursus dan penanda idempotensi ditambahkan. Konfigurasi akhir ketiganya berhasil, tanpa sertifikat ganda.
- UAT enrolment pertama ditolak karena kursus contoh tersembunyi. Tidak mengubah permission; helper hanya membuka sementara fixture31, lalu selalu menyembunyikannya kembali. UAT ulang berhasil.
- Build pertama berhenti karena nama variabel `module` pada skrip test; dikoreksi menjadi `testModule`, uji Node ulang PASS. Belum mengganti image aplikasi pada saat kegagalan itu.

## Bukti dan batas

Folder `.tmp/business-flows-20261019/`: delta-manifest, source release terpilih, course-matrix awal/parsial/final, backup kursus resmi di container, Portal dump+checksum, log konfigurasi/preflight/guard, tests-final dan refinement-tests, uat-visibility, dan kontrak/build/deploy. Log tests-final pertama memiliki kegagalan parsing kontrak setelah semua package Go PASS; gunakan hasil kontrak terpisah setelah koreksi, bukan menganggap log itu PASS penuh.

Belum menguji printer fisik, tidak menambah penerbitan sertifikat resmi untuk pengujian. Hasil PHPUnit dan seluruh kombinasi role/perangkat tidak diklaim. IAM/Keycloak/SSO tidak diubah oleh slice ini; endpoint/lifecycle IAM tertunda tetap harus dikerjakan terpisah. Hasil build/penerapan dan batas browser ditambahkan setelah gate akhir.

## Rilis aktif dan gate akhir

- PASS build produksi API/Web/Admin; lint dan typecheck kedua frontend termasuk Docker build. Log final: `build-release.log`.
- Gate build menangkap pemanggilan `AccountSecurityActions features=...` dari pekerjaan IAM tertunda pada working source Profil. Source pengguna dipertahankan; snapshot Profil rilis diperbaiki menjadi baseline17 Oktober + perubahan transkrip saja. Manifest source dan release terpisah mencatat pengecualian ini.
- PASS backup Portal dump dan checksum. Runner canonical menjalankan038 dengan checksum semua migrasi terdahulu terverifikasi;036 dikeluarkan dari snapshot rilis dan tetap tidak ada di ledger. Tidak menjalankan job migrasi umum dari working source.
- PASS wrapper Compose `up --no-build --no-deps --wait api web admin`. Tiga aplikasi healthy,16 container lain mempertahankan ID. Bootstrap API sama persis dengan checkpoint aktif sebelumnya. Endpoint `account/security-features` tetap404.
- PASS HTTP Beranda Publik/Admin200. Tanpa autentikasi: transkrip401, manual enrollment401, presensi Admin401. Schema `tb_business_uat_*` tersisa0. Source guard PHP syntax PASS; PHPUnit tetap belum dijalankan.
- Browser QA dapat membuka halaman transkrip, tetapi sesi lama tidak menyediakan akses backend; login normal berakhir pada form Keycloak yang membutuhkan pengguna. Tidak memasukkan password atau mengganti IAM. Verifikasi visual transkrip berisi data dan cetak browser belum dinyatakan PASS. UAT backend dengan akun sendiri dan layanan Moodle nyata sudah PASS sebagaimana di atas.
- Tag image `business-rollback-20261019` dibuat sebelum build; tidak mengklaim digest tag itu identik dengan seluruh container sebelum rilis. Checkpoint source17 Oktober dan backup tetap tersedia. Tidak melakukan rollback. Binary lama belum memahami reservasi038; jangan rollback saat integrasi berjalan tanpa menghentikan penerimaan mutasi dan menilai reservasi terlebih dahulu. Tidak menghapus/menurunkan schema untuk rollback.

Status implementasi: empat prioritas aktif di Docker lokal; keputusan tiga pelatihan telah diterapkan. Batas tersisa adalah login visual QA, PHPUnit environment, printer fisik dan tindakan peserta untuk memperoleh nilai/kelulusan nyata. Tidak melakukan Git, dependency audit online, penghapusan riwayat, atau deployment produksi.

## Lanjutan QA setelah login pengguna

Pengguna melakukan login sendiri pada tab QA. Transkrip akun13 berhasil dimuat:
dua kursus,0 kelulusan formal, nilai/jam/tanggal yang belum memiliki bukti ditandai
Belum tersedia. Tombol Cetak/Simpan PDF ada. DOM khusus cetak memuat kedua kursus,
status unknown yang sama, dan container `print:block`; belum melakukan cetak fisik.

Visual dark pada viewport QA605px menemukan progres dengan desimal panjang dan
nama kategori berisi entitas HTML `&amp;`. Koreksi dibatasi pada pembulatan progres
tampilan/CSV agar sama dengan cetakan, dan decoding entitas kategori pada adapter.
Nilai/progres sumber dan kelulusan tidak diubah. Label sertifikat pada transkrip
menjadi Sertifikat Terbit agar tidak menyebut sertifikat UAT sebagai kelulusan resmi;
footer menjelaskan batas verifikasi publik untuk sertifikat privat.

PASS regresi Node semantik layar/CSV/cetak dan regresi adapter kategori/visibility.
Build/penerapan koreksi hanya API/Web; tidak mengulang migrasi atau build Admin.
Bukti sebelum koreksi: `browser-transcript-logged-in.png`; bukti final dan hasil
health diperbarui setelah image koreksi aktif.

Hasil akhir lanjutan QA: PASS build API/Web termasuk lint/typecheck, keduanya
healthy setelah penerapan. Admin dan semua service lainnya mempertahankan ID.
Browser berakun membuktikan progres92%, kategori `Audit Tata Kelola & Infrastruktur`
tanpa `&amp;`, label Sertifikat Terbit dan footer privasi yang benar. Cetakan DOM
memuat2 kursus. Bukti: `browser-transcript-final.png` dan `qa-result.json`.
Login visual bukan lagi blocker. Ekspor PDF melalui dialog browser/printer fisik
dan PHPUnit tetap belum diuji; tidak mengulang migrasi, UAT enrolment, atau Git.

## Penutupan lanjutan 20 Oktober

Lihat `HIGH-PRIORITY-CLOSURE-20261019.md` untuk delta pendaftaran manual, hasil
bulk/empty/error, audit kegagalan, koreksi presensi sesi batal, serta gate akhir
empat prioritas. Checkpoint API/Admin aktif kini `.tmp/priority-close-20261020/`;
perbaikan sidebar dan pintu masuk PDF v0.4.8 tetap dipertahankan. Empat acceptance
criteria aplikasi lokal selesai; batas pengujian fisik/SMTP/full PHPUnit dicatat
secara terpisah dan tidak diubah menjadi klaim PASS.
