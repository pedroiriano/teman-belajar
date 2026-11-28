# Alur kelulusan dan cetak sertifikat — 17 Oktober 2026

## Rencana dan batas

1. Baca konfigurasi Moodle melalui API/plugin, tanpa query database langsung.
2. Pisahkan progres aktivitas, kelulusan formal, penerbitan, dan cetak PDF.
3. Perbaiki status dan petunjuk di Koleksi Saya; cetak memakai PDF resmi Moodle.
4. Hapus kode contoh yang selalu dinyatakan valid; verifikasi harus menggunakan penerbit asli dan kebijakan privasi Moodle.
5. Kriteria kursus nyata menunggu keputusan pemilik: 12 aktivitas terlacak selesai dan Post Test minimal 80/100 (ambang yang sudah ada). Nilai/riwayat peserta tidak diubah.
6. Uji regresi terdekat, produksi build hanya aplikasi terdampak, satu UAT penerbitan/unduh PDF yang jelas berlabel UAT. Tidak mengarang kelulusan peserta nyata.

## Temuan terkonfirmasi

- Moodle 5.2.2; mod_customcert 5.2.6 aktif. Tidak perlu memasang atau mengganti plugin pihak ketiga.
- Kursus 28 belum memiliki kriteria course completion dan belum memiliki aktivitas customcert. Dua belas aktivitas yang terlacak memakai completion manual, termasuk Post Test.
- Post Test memiliki nilai lulus 80/100. Nilai akun pengguna Moodle 13 masih kosong; formal completion false. Checklist aktivitas 100% tidak membuktikan kelulusan ujian.
- Provider Portal memanggil local_temanbelajar_verify_certificate tetapi fungsi belum didaftarkan/diimplementasikan. Domain masih memiliki kode demo yang dinyatakan valid; harus dihapus.
- Diagnostik awal yang mengenumerasi peserta ditolak automatic approval review. Diganti metadata kursus tanpa peserta dan pembacaan satu akun sendiri yang ID-nya dibuktikan lewat profil browser. Tidak diteruskan dengan enumerasi peserta.

## Hasil

Pengguna menyetujui aturan kursus28, satu UAT terpisah, serta rekalkulasi penanda Post Test dari nilai. Backup resmi Moodle selesai sebelum perubahan. Core bulk-completion API hanya mengubah completion cm225; tidak menulis nilai, percobaan kuis, atau log. Sebelas checklist lain dipertahankan.

- Kursus28: ALL dari12 aktivitas; Post Test otomatis setelah nilai lulus80/100. Sertifikat cm242/customcert3 berada di bagian Sertifikat dengan pembatasan seluruh aktivitas dan nilai PostTest80. Sertifikat bukan kriteria course sehingga tidak ada lingkaran ketergantungan.
- Template A4 landscape berisi nama peserta, kursus, tanggal terbit dan kode penerbit. Tidak mengarang tanda tangan pejabat. Sertifikat nyata privat (verifyany0); Portal mengikuti flag public_verification. Pemilik tetap mengunduh melalui sesi Moodle sendiri.
- SMTP belum tersedia. Peserta yang memenuhi syarat membuka aktivitas dan memilih Lihat sertifikat untuk penerbitan PDF, kemudian memperbarui Koleksi Saya. Email tidak menjadi prasyarat unduh.
- Kode demo yang selalu valid dihapus. Verifikasi read-only memakai penerbit Moodle dan menghormati privasi. Outage dibedakan dari hasil tidak valid. Capability readanalytics yang sudah ada tetap menjadi pengaman; role/SSO/akun tidak diubah.
- Perbedaan konteks reader ditemukan: WS integrasi sempat mengembalikan100% sementara learner91,67%. Helper learner_completion memakai visibility modul peserta secara eksplisit dan API completion Moodle, tanpa mengganti identitas login global. WS dan UI akhirnya selaras:91,67%, ditampilkan92%.

## Verifikasi

- PASS regresi Go domain/handler sertifikat, My Learning, outage, foundation Portal (--no-git), OpenAPI, lint/typecheck/build produksi API/Web, PHP syntax. PHPUnit tidak dijalankan: binary/test environment belum tersedia; WS dan runtime nyata terbatas akun sendiri/UAT menjadi bukti integrasi.
- PASS UAT course31: page240 dibuka, Moodle menyatakan complete; tombol native View certificate cm241 menerbitkan customcert2. PDF contoh jelas bertuliskan Bukan Kelulusan Resmi. Satu halaman A4 landscape, tidak terenkripsi,68.429byte; render visual diperiksa.
- PASS sertifikat contoh masuk Koleksi Saya, tombol Unduh / Cetak PDF tampil. API verifikasi asli200, kode demo404; private verification dan pembacaan tanpa capability ditolak.
- Batas browser: downloadMedia tidak selesai dan alat sempat menunggu lama. Langkah unduh browser tidak diklaim PASS. PDF dari penerbit Moodle tersedia sebagai artefak siap cetak; printer fisik tidak dipanggil.
- PASS cleanup: course31 disembunyikan, data/sertifikat UAT dipertahankan sesuai izin. Tidak memaksa penerbitan sertifikat kursus nyata.
- PASS health API/Web/Moodle. Hanya API/Web direcreate;17 container lain sama ID/image (plugin Moodle berubah melalui bind mount resmi). Snapshot aplikasi memakai checkpoint rilis aktif dan mengecualikan pekerjaan IAM tertunda.

## Tindak lanjut peserta dan bukti

Akun13 masih belum memiliki nilai PostTest dan berada pada pratinjau Admin, bukan attempt peserta yang dinilai. Admin preview tidak menghasilkan nilai peserta. Peserta harus mengikuti ujian resmi minimal80/100, memenuhi aktivitas wajib, lalu membuka aktivitas sertifikat. Agent tidak mengerjakan ujian atau memberikan nilai.

Bukti: .tmp/certificate-release-20261017/qa-result.json, source-manifest.json, log scoped, backup resmi dan PDF UAT. Tag rollback dari digest container sebelumnya gagal karena digest tidak tersedia di image store; checkpoint source sebelumnya tetap utuh di .tmp/activity-schedule-uat-20261017/. Tidak melakukan rollback, Git, perubahan IAM, dependency baru atau Moodle core.
