package nativeui

var newsFixtures = []content{
	{Title: "Mulai dari satu kebiasaan belajar", Slug: "satu-kebiasaan-belajar", Type: "news", URL: "/news/satu-kebiasaan-belajar", Excerpt: "Cara sederhana menyisihkan waktu belajar di sela pekerjaan.", PublishedAt: "2026-11-19", Body: "Belajar bisa dimulai dengan memilih satu kebutuhan dari pekerjaan Anda. Apa yang ingin Anda pahami atau kerjakan lebih baik?\n\n## Pilih langkah kecil\nSimpan satu materi dan tentukan kapan Anda akan membukanya. Catat satu hal yang ingin Anda praktikkan setelah selesai.\n\n## Tinjau kembali\nGunakan Koleksi Saya untuk menemukan materi yang ditandai dan melanjutkan dari posisi sebelumnya."},
	{Title: "Menemukan panduan yang tepat", Slug: "menemukan-panduan", Type: "news", URL: "/news/menemukan-panduan", Excerpt: "Gunakan kata kunci dan kategori untuk menemukan jawaban yang relevan.", PublishedAt: "2026-11-15", Body: "Mulailah dengan kata yang paling menggambarkan kebutuhan Anda. Sempitkan hasil dengan kategori Pengetahuan.\n\n## Buka sumber\nPeriksa judul dan ringkasan, lalu baca panduan yang sesuai dengan konteks pekerjaan Anda."},
	{Title: "Siapkan langkah berikut setelah pelatihan", Slug: "langkah-setelah-pelatihan", Type: "news", URL: "/news/langkah-setelah-pelatihan", Excerpt: "Lihat riwayat belajar dan syarat kelulusan sebelum mengunduh sertifikat.", PublishedAt: "2026-11-11", Body: "Kelulusan formal mengikuti kriteria kursus di Moodle. Jika sertifikat telah terbit, bukalah dari transkrip untuk melihat pilihan unduh dan cetak."},
}

var knowledgeFixtures = []content{
	{Title: "Mengelola dokumen bersama", Slug: "mengelola-dokumen", Type: "knowledge", Meta: "SOP · Eksplisit", PublishedAt: "2026-11-18", URL: "/knowledge/mengelola-dokumen", Summary: "Panduan membagi akses, menata versi, dan menjaga keamanan dokumen kerja lintas tim.", Body: "Mulailah dengan menetapkan pemilik dokumen dan daftar peran yang benar-benar memerlukan akses baca atau sunting. Penataan yang rapi mencegah duplikasi arsip dan mempercepat kolaborasi antar-unit.\n\n## Tinjau izin secara berkala\nKetika komposisi tim berubah karena rotasi atau mutasi, perbarui hak akses berdasarkan tanggung jawab terbaru dan catat setiap perubahan pada riwayat dokumen.\n\n## Terapkan penamaan versi yang konsisten\nGunakan pola penamaan tanggal dan nomor versi yang mudah dibaca sehingga setiap rekan kerja langsung mengenali dokumen final yang berlaku.\n\n## Pastikan keamanan sebelum publikasi\nPeriksa kembali apakah dokumen memuat data pribadi atau informasi terbatas sebelum dibagikan ke ruang publik sesuai prinsip keterbukaan informasi dan perlindungan data pribadi."},
	{Title: "Standar metadata pengetahuan SPBE", Slug: "standar-metadata-spbe", Type: "knowledge", Meta: "Tata Kelola · PerBRIN 2/2024", PublishedAt: "2026-11-16", URL: "/knowledge/standar-metadata-spbe", Summary: "Cara melengkapi klasifikasi domain, pemilik unit kerja, dan masa tinjau agar pengetahuan mudah ditemukan kembali.", Body: "Setiap aset pengetahuan yang dipublikasikan perlu memuat pemilik unit, klasifikasi keterbukaan informasi, serta siklus pembaruan.\n\n## Lengkapi konteks pencarian\nGunakan judul yang menjelaskan solusi kerja nyata dan kata kunci yang akrab bagi pegawai lintas unit.\n\n## Tetapkan siklus tinjau berkala\nTentukan masa tinjau 6 hingga 12 bulan agar panduan yang terkait regulasi selalu akurat dan segera diperbarui ketika aturan berubah."},
	{Title: "Serah terima pengetahuan saat mutasi tugas", Slug: "serah-terima-pengetahuan-mutasi", Type: "knowledge", Meta: "Praktik Baik · Tacit", PublishedAt: "2026-11-14", URL: "/knowledge/serah-terima-pengetahuan-mutasi", Summary: "Langkah ringkas mendokumentasikan pengalaman kerja penting sebelum perpindahan jabatan atau masa purnabakti.", Body: "Dokumentasikan alur kerja kritis, daftar kontak koordinasi utama, serta solusi atas kendala yang sering berulang.\n\n## Susun paket orientasi penerus\nKumpulkan tautan panduan inti dalam satu rangkaian bacaan agar pejabat pengganti dapat langsung bekerja tanpa hambatan.\n\n## Simpan pelajaran dari kendala nyata\nCatat keputusan penting dan konteks di baliknya agar tim tidak mengulang kesalahan yang sama pada periode kerja berikutnya."},
}

var announcementFixtures = []content{
	{Title: "Jadwal bantuan pembelajaran", Slug: "jadwal-bantuan", Type: "announcement", URL: "/announcements/jadwal-bantuan", Body: "Layanan bantuan menjawab pertanyaan terkait akun, kelas Moodle, dan pendaftaran. Siapkan judul program saat menghubungi petugas."},
}

var searchFixtures = append(append(append(append([]content{}, newsFixtures...), knowledgeFixtures...), announcementFixtures...),
	content{Title: "Dasar keamanan informasi", Type: "microlearning", Snippet: "Kenali cara menjaga data sehari-hari.", URL: "/microlearning"},
	content{Title: "Membaca status pendaftaran", Type: "faq", Snippet: "Temukan arti status peserta di Teman Belajar.", URL: "/help"},
)

var galleryFixtures = []content{
	{Title: "Panduan orientasi", Slug: "panduan-orientasi", URL: "/media-gallery/panduan-orientasi", Excerpt: "Panduan · 6 halaman", Type: "knowledge", Artwork: "pengetahuan", Body: "Panduan singkat untuk mengenali layanan dan perjalanan belajar."},
	{Title: "Diskusi praktik kerja", Slug: "diskusi-praktik-kerja", URL: "/media-gallery/diskusi-praktik-kerja", Excerpt: "Rekaman · 18 menit", Type: "course", Artwork: "webinar", Body: "Ringkasan contoh rekaman diskusi pembelajar."},
	{Title: "Catatan fasilitator", Slug: "catatan-fasilitator", URL: "/media-gallery/catatan-fasilitator", Excerpt: "Dokumen · 4 halaman", Type: "knowledge", Artwork: "artikel", Body: "Contoh catatan tentang kegiatan dan tindak lanjut."},
	{Title: "Rangkuman belajar mandiri", Slug: "rangkuman-belajar-mandiri", URL: "/media-gallery/rangkuman-belajar-mandiri", Excerpt: "Infografik · 1 halaman", Type: "microlearning", Artwork: "microlearning", Body: "Contoh media yang merangkum langkah belajar."},
	{Title: "Lembar kerja refleksi", Slug: "lembar-kerja-refleksi", URL: "/media-gallery/lembar-kerja-refleksi", Excerpt: "Dokumen · 2 halaman", Type: "knowledge", Artwork: "jalur", Body: "Contoh lembar refleksi setelah mengikuti materi."},
	{Title: "Pengenalan Moodle", Slug: "pengenalan-moodle", URL: "/media-gallery/pengenalan-moodle", Excerpt: "Video · 9 menit", Type: "course", Artwork: "pelatihan", Body: "Contoh pengantar untuk menemukan kursus dan aktivitas."},
}

var queueFixtures = []queueItem{
	{"1", "Panduan pengelolaan dokumen", "Pengetahuan", "Perlu ditinjau", "2026-11-22"},
	{"2", "Pengenalan analisis data", "Pembelajaran singkat", "Draf", "2026-11-21"},
	{"3", "Kabar pembukaan gelombang baru", "Berita", "Siap terbit", "2026-11-21"},
	{"4", "Pertanyaan tentang sertifikat", "FAQ", "Terbit", "2026-11-20"},
	{"5", "Pembaruan layanan pembelajaran", "Pengumuman", "Perlu ditinjau", "2026-11-20"},
	{"6", "Bekerja dengan tabel pivot", "Pembelajaran singkat", "Draf", "2026-11-19"},
	{"7", "Kartu refleksi pembelajaran", "Pengetahuan", "Siap terbit", "2026-11-18"},
	{"8", "Rangkuman diskusi fasilitator", "Berita", "Terbit", "2026-11-17"},
	{"9", "Checklist sebelum menerbitkan", "Pengetahuan", "Perlu ditinjau", "2026-11-16"},
	{"10", "Perubahan jadwal layanan", "Pengumuman", "Draf", "2026-11-14"},
	{"11", "Pertanyaan tentang akses kelas", "FAQ", "Terbit", "2026-11-13"},
	{"12", "Kabar kegiatan belajar bersama", "Berita", "Arsip", "2026-11-11"},
}

var editorialTrends = []trend{{"Sen", 4}, {"Sel", 6}, {"Rab", 3}, {"Kam", 9}, {"Jum", 7}, {"Sab", 2}, {"Min", 4}}
