# Pendaftaran dan bukti akademik

## Pendaftaran

- `pending` adalah permohonan, bukan jaminan kursi atau akses Moodle.
- Konfirmasi mengambil reservasi kursi atomik. Jumlah `confirmed` ditambah reservasi integrasi tidak boleh melampaui kapasitas. Perubahan kapasitas yang lebih kecil daripada kursi teralokasi ditolak.
- `in_progress`: tunggu proses berjalan. Batas pemanggilan Moodle45 detik; lease90 detik memungkinkan pemulihan setelah proses mati.
- `retry_required`: hasil integrasi belum terkonfirmasi; kursi ditahan karena sebagian enrolment mungkin sudah berhasil. Perbaiki sumber gangguan lalu pilih Konfirmasi pada permohonan yang sama. Jangan membuat permohonan baru atau menghapus reservasi secara manual.
- Retry mengulangi enrolment native Moodle yang idempoten. Hanya setelah semua kursus berhasil, status menjadi `confirmed`/`synced`. Tidak ada transaksi DB terbuka selama panggilan jaringan.
- Penolakan/pembatalan permohonan yang sudah memiliki reservasi integrasi ditolak agar tidak bertabrakan dengan proses berjalan. Akses sah dari program lain tidak pernah dicabut oleh alur ini.
- Window buka inklusif, tutup eksklusif. Cohort harus milik program terbit dan berstatus `scheduled`, serta belum melewati akhir cohort. Retry reservasi yang sudah ada boleh melewati deadline pendaftaran, tetapi tidak mengabaikan cohort batal/selesai.
- Pendaftaran manual memakai kewenangan Admin existing. `override_reason` minimal10 karakter merupakan pengecualian periode eksplisit, disimpan dan masuk audit; tidak melewati kuota/status cohort.
- Pendaftaran manual harus memakai ID akun existing, bukan email sebagai subject. Admin membaca kecocokan email tepat satu akun aktif melalui reader direktori existing; kegagalan/ambigu tidak mengirim pendaftaran. Tidak membuat atau mengubah akun/role.
- Pengecualian pada permohonan pending disimpan sebelum sinkronisasi sehingga alasan tetap ada bila Moodle gagal. Alasan yang sudah tersimpan/direservasi tidak ditimpa. Pengulangan untuk permohonan confirmed bersifat idempoten, termasuk setelah periode tutup.
- Form hanya menampilkan program terbit dan gelombang scheduled yang belum berakhir. API gagal tidak diganti pilihan contoh. Bulk melaporkan jumlah berhasil/gagal dan menyisakan pilihan data gagal; jangan mengulang seluruh daftar sebagai pendaftaran baru.
- Jika cohort dibatalkan ketika integrasi sebelumnya parsial, lakukan keputusan operasional bersama pemilik pelatihan. Jangan menyimpulkan bahwa akses Moodle telah dicabut hanya dari status Portal.

## Transkrip

- Nilai akhir hanya itemtype`course` dari laporan Moodle dalam visibilitas peserta; item tersembunyi, ditunda, atau perlu update tidak disajikan.
- Nilai dinormalisasi ke0–100 memakai min/max. Nilai0 sah tetap ditampilkan. Progres aktivitas dan completion formal tidak dijadikan nilai.
- `completed_at` hanya timestamp completion formal Moodle. `certificate_issued_at` merupakan tanggal penerbitan terpisah.
- `learning_hours_available=false`: angka legacy0 bukan jam aktual. Jangan menampilkan angka tersebut sebagai pencapaian.
- `average_score_available` dan `certificates_available` membedakan data kosong/tidak tersedia dari angka0 yang sah. `warnings` harus muncul pada layar dan cetakan.
- Sertifikat privat tetap memiliki kode dan tanggal terbit; tidak diberi tautan verifikasi publik buatan.

## Kehadiran webinar

- `registered`, `attended`, dan `absent` tetap berarti pernah terdaftar aktif; `cancelled` tidak aktif.
- Hanya `attended` yang membuktikan kehadiran. Waktu sesi berakhir tidak menyelesaikan langkah Jalur Belajar.
- Penandaan hadir/tidak hadir sebelum sesi dimulai atau pada registrasi/sesi yang dibatalkan ditolak. Koreksi kembali ke `registered` menghilangkan bukti hadir; seluruh aksi Admin melalui endpoint berotorisasi dan audit existing.
- Validasi pembatalan dilakukan sebelum shortcut idempotensi: pengulangan `attended` pada webinar yang sudah batal tetap ditolak. Pengulangan pembatalan yang sama boleh no-op; sesi batal tidak menjadi completion Jalur Belajar.

## Sertifikat internal

- Moodle memiliki syarat formal, nilai, penerbit, dan PDF. Portal menampilkan status dan tautan penerbit.
- Aktivitas sertifikat tidak boleh masuk kriteria completion kursusnya sendiri.
- Modul yang terdaftar pada `local_temanbelajar/formal_certificate_modules` memiliki guard completion formal sebelum penerbitan milik sendiri; pratinjau pengelola tetap tersedia. Guard ini tidak mengubah login/SSO/role.
- Nilai ujian peserta harus berasal dari attempt yang dinilai; pratinjau Admin tidak menghasilkan nilai peserta.
- Setelah memenuhi syarat, tunggu completion Moodle diproses, buka Lihat sertifikat, lalu perbarui Koleksi Saya. Gunakan Unduh/Cetak PDF. SMTP belum tersedia dan pengiriman email tidak dinyatakan berhasil.
