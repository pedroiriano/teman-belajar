# Audit lanjutan alur bisnis — 19 Oktober 2026

## Ruang lingkup dan bukti

Audit terarah atas pendaftaran/cohort, progres dan transkrip, sertifikat, Jalur Belajar, kehadiran webinar, penyajian konten Publik, serta status pekerjaan keamanan akun. Ini bukan klaim UAT seluruh halaman/seluruh role.

- API/Web/Admin/Moodle saat diperiksa healthy. Tidak menjalankan Git, build, migrasi, perubahan akun/role, atau mutasi konten/peserta.
- Empat berkas utama temuan (learning service, enrollment service, learningpath adapter dan homepage) sama dengan checkpoint source rilis aktif `.tmp/certificate-release-20261017/`.
- HTTP Beranda200 masih memuat angka1.250+,98.5% dan Thomas Israel. Endpoint fitur keamanan akun khusus `/api/v1/account/security-features` mengembalikan404.
- Dua reproduksi menggunakan Go1.26.6 di container test sementara, network none, repository/provider mock. Hasil reproduksi berarti cacat terkonfirmasi, bukan fitur sudah diperbaiki. Tidak membuat aplikasi pendaftaran atau nilai sungguhan.
- Metadata empat kursus dibaca melalui API Moodle dalam CLI, tanpa query database langsung atau enumerasi peserta. Tidak membaca nilai pribadi pada audit ini.
- Bukti: `.tmp/business-audit-20261019/reproductions.log` dan `course-metadata.json`. Tidak melakukan QA visual atau unduh browser ulang.

## Temuan prioritas

### BIZ-01 — P1 — Integritas transkrip belum mengikuti bukti akademik

`services/portal-api/internal/domain/learning/service.go:175` mengambil grade item pertama yang bernilai, tanpa memilih course total secara eksplisit atau mengecualikan hidden item. Pada baris183–189, nilai kosong diganti100 bila course complete atau diambil dari progress aktivitas bila belum complete. Reproduksi: progress100, formal false dan gradebook kosong menghasilkan final_grade100.0.

Baris205–211 mengisi completed_at dari tanggal sertifikat, akses terakhir, atau sekarang; ketiganya bukan bukti tanggal completion. Baris234 mengarang jam belajar dari4×jumlah kursus+12×kursus selesai. Error pembacaan sertifikat/katalog diabaikan sehingga outage bisa tampak sebagai data kosong.

Perbaikan berikutnya: pakai nilai akhir/tanggal completion/durasi yang otoritatif; tampilkan belum tersedia bila sumber tidak ada. Pisahkan persentase aktivitas dari nilai dan tandai provenance/error. Jangan mencetak inferensi sebagai pencapaian resmi.

### BIZ-02 — P1 — Validasi pendaftaran dan konfirmasi cohort belum utuh

`services/portal-api/internal/domain/enrollment/service.go:89` memeriksa cohort dan kapasitas tetapi tidak memeriksa enrollment_opens_at, enrollment_closes_at, atau status cohort. Reproduksi mock membuktikan pengajuan masih diterima setelah deadline berlalu. Menonaktifkan tombol Publik tidak menggantikan validasi server.

Pada Confirm/ManualEnroll (baris203/271), kegagalan menghitung kapasitas dilewati (`err == nil && ...`), dan pemeriksaan count terpisah dari penetapan confirmed. Repository tidak melakukan reservasi kapasitas atomik. Ini risiko overbooking dalam permintaan bersamaan; tidak dilakukan stress test database nyata. ManualEnroll juga tidak menolak cohort yang tidak cocok sebelum menjalankan enrolment Moodle.

Perbaikan berikutnya: kebijakan window/status server-side, validasi cohort terhadap program, fail closed ketika kuota tidak dapat diperiksa, reservasi kapasitas atomik dan retry integrasi yang jelas. Pendaftaran manual di luar periode harus menjadi pengecualian eksplisit dengan alasan/audit, bukan efek samping implementasi.

### BIZ-03 — P1 — Kehadiran webinar belum sampai ke progres Jalur Belajar

`services/portal-api/internal/repository/postgres/webinar_repository.go:611` menyimpan kehadiran ke status registrasi. Namun List/GetByID pada baris91/185 hanya memetakan boolean status=registered dan tidak mengisi Session.AttendanceState. Konsumen `internal/application/learningpath/source_adapter.go:253` justru menunggu AttendanceState attended/completed untuk menuntaskan langkah.

Dampak berdasarkan pemetaan kode: pembaruan kehadiran Admin tidak menjadi penyelesaian langkah webinar; peserta berstatus attended juga bisa terbaca bukan registered. Perbaiki DTO read model, status registrasi vs attendance, validasi transisi dan agregat. Temuan ini belum diuji dengan mengubah kehadiran peserta nyata.

### BIZ-04 — P1 konfigurasi — Alur kelulusan/sertifikat belum seragam antar pelatihan

Metadata Moodle aktual:

| Course | Tracking | Kriteria formal | Aktivitas sertifikat |
| --- | --- | --- | --- |
|27 Microsoft Office|Aktif|Belum ada|1|
|28 Audit Infrastruktur dan Aplikasi SPBE|Aktif|Ada|1|
|29 MTCNA|Aktif|Belum ada|0|
|30 ITIL4 Foundation|Aktif|Ada|0|

Perbaikan kursus28 tidak otomatis berlaku untuk pelatihan lain. Microsoft Office masih bisa mengulangi kebingungan aktivitas vs kelulusan; MTCNA belum memiliki kedua bagian; ITIL belum memiliki penerbit sertifikat dalam course. Ini gap konfigurasi terhadap target sertifikat per pelatihan, bukan izin menyamakan nilai lulus semua pelatihan menjadi80. Pemilik pelatihan perlu menetapkan aturan, template dan kelayakan penerbitan masing-masing.

### BIZ-05 — P2 — Beranda belum menjadi representasi data editorial yang konsisten

`apps/portal-web/src/app/page.tsx:317` memaksa jumlah modul minimal35; angka pembelajar, jam, kepuasan dan beberapa jumlah kategori masih statis. `community-testimonials-section.tsx:16` menyediakan tokoh/ulasan contoh dan menampilkan Terverifikasi pada baris116. Beranda menggunakan default tersebut, bukan ulasan terverifikasi pengguna.

Pada page.tsx346/354/362, ketika API mengembalikan data kosong, berita/pengumuman/galeri diisi konten contoh beserta slug lokal. Karena kosong yang sah diperlakukan seperti demo, mengarsipkan seluruh konten tidak membuat Beranda benar-benar kosong dan tautan contoh dapat berakhir404. Kondisi nol konten ini dibuktikan dari cabang kode; tidak mengarsipkan konten pengguna untuk QA.

Perbaikan berikutnya: tampilkan data tersimpan/agregat yang terdefinisi, bedakan empty/error, hilangkan klaim metrik dan testimoni tanpa bukti; jangan mengganti daftar publik kosong dengan konten contoh.

### BIZ-06 — P2 — Progres Pengetahuan pada Jalur Belajar bergantung daftar terbaru

`internal/application/learningpath/source_adapter.go:186` hanya mengambil100 recent views, kemudian menjadikannya bukti completion Pengetahuan. Domain menghitung ulang progres dari hasil itu pada setiap pembacaan (`domain/learningpath/service.go:349`). Setelah artikel keluar dari100 tampilan terakhir, langkah lama berisiko menjadi belum selesai dan mengunci langkah berikutnya, walaupun riwayat membaca pernah ada.

Pemilih sumber juga hanya membaca100 artikel dan100 Microlearning tanpa pagination. Perbaikan berikutnya: lookup bukti selesai per source yang relevan atau simpan completion yang persisten sesuai versi jalur; recent views dipakai untuk tampilan riwayat. Pemilih sumber perlu pencarian/pagination server-side. Belum ada data101 artikel peserta nyata yang dimutasi untuk membuktikan skenario skala ini.

## Pekerjaan yang belum boleh disebut selesai

- Checkpoint account-security14 Oktober masih mencatat tahap belum deploy dan satu adapter test gagal. Endpoint security-features khusus masih404 saat diperiksa. Ini tidak membuktikan bahwa seluruh kemampuan bawaan Keycloak nonaktif; yang belum aktif adalah delta lifecycle/API aplikasi tersebut. Selesaikan sebagai pekerjaan terpisah sebelum mengklaim MFA/passkey/offboarding/akses sementara aplikasi sudah tersedia.
- SMTP belum disediakan pada pekerjaan sebelumnya. Pengiriman email verifikasi/lupa sandi belum dapat dianggap lulus runtime.
- UAT sertifikat17 Oktober berhasil pada contoh; nilai kelulusan dan penerbitan sertifikat resmi peserta nyata tidak dibuat oleh agent. Unduh browser QA/printer fisik tetap bukan bukti PASS.

## Urutan kerja berikutnya

1. Transkrip: cegah nilai/jam/tanggal yang tidak didukung sumber otoritatif.
2. Pendaftaran: tutup validasi periode/status dan amankan kuota/konfirmasi.
3. Kehadiran webinar → completion Jalur Belajar, lalu persistensi completion Pengetahuan.
4. Kelengkapan konfigurasi kelulusan/sertifikat per pelatihan, berdasarkan keputusan pemiliknya.
5. Bersihkan sumber data Beranda dan fallback konten contoh.
6. Finalisasi account-security dan SMTP sebagai paket terpisah dengan verifikasi sesuai risiko.

Belum melakukan perbaikan produk pada audit ini; source/data pengguna dipertahankan. Jangan build seluruh working source secara umum: pekerjaan identity yang belum aktif masih tercampur di workspace. Gunakan checkpoint aktif dan delta terpilih seperti rilis sebelumnya.
