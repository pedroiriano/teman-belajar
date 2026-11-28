# Learning Paths Operations

## Publish

1. Compose only sources returned by the Admin options endpoint. A TASK-015
   webinar may be added only as optional while capacity is 0.
2. Confirm order, prerequisite DAG, required flags and milestones; submit,
   approve and publish through Admin.
3. Publication revalidates every required source. `degraded/unavailable` required
   sources fail closed; an optional outage remains visible without dropping the path.
4. Verify public detail, learner-bound version, progress provenance and next step.

## Revision, incident and rollback

Published versions are immutable. Create a new revision; existing learners stay
bound to the prior version. For a source outage, inspect correlation logs and
the source adapter without changing Moodle/Portal ownership. Roll back the app
consumer if necessary; never edit migration 024 or published rows manually.

## Fixture cleanup

Archive a disposable path through the official Admin transition endpoint and
confirm it disappears publicly. Isolated repository tests may transactionally
remove their own rows. Never delete non-fixture learning history.

## Penyempurnaan alur 15 Oktober 2026

Composer Admin menyediakan pilihan prasyarat per langkah. Menghapus langkah juga membersihkan referensi prasyaratnya. Minimal satu langkah wajib; langkah wajib hanya boleh bergantung pada langkah wajib. Urutan tampilan dapat diubah tanpa mengubah evaluasi DAG. Simpan formulir sebelum transisi status; versi terbit tetap memakai revisi baru.

Progres jalur menghitung langkah wajib. Persentase kursus Moodle 100% belum berarti tuntas sebelum Moodle mengembalikan formal completion. Materi editorial yang tidak lagi terbit tidak membuka prasyarat dari progres lama. Pemetaan learner Moodle memakai subject serta username/email dari klaim tervalidasi. Jalur editorial tidak menunggu panggilan Moodle yang tidak diperlukan. Setelah belajar di tab Moodle, pilih “Perbarui Progres”.

Panel selesai tidak membuat sertifikat di browser. Sertifikat yang benar hanya tersedia melalui portofolio peserta dari layanan sertifikat yang berwenang. Knowledge mengikuti bukti baca persisten Portal, Microlearning mengikuti progres tersimpan, sedangkan webinar mengikuti ketersediaan adapter resmi; sumber opsional tidak menentukan kelulusan jalur.

## Bukti baca dan pemilih sumber — 20 Oktober 2026

Event RecordView Pengetahuan yang lolos validasi existing menulis engagement_knowledge_reads dalam transaksi yang sama dengan recent view. Subject berasal dari autentikasi server. Bookmark, pencarian, rekomendasi dan klaim browser bukan bukti selesai. Kunci unik (user_subject, article_id) membuat retry/concurrency idempoten; first_read_at tidak ditimpa. Recent views tetap dipangkas50, completion tidak bergantung pada riwayat tersebut.

Migrasi039 menyalin hanya recent views tersimpan yang menunjuk artikel existing beserta first_viewed_at asli. Riwayat yang sudah dipangkas tidak direkonstruksi. Tidak ada bukti berarti bukti baca belum tercatat, bukan kepastian peserta belum pernah belajar. Identitas sumber mengikuti article ID: revisi artikel sama mempertahankan bukti, ID berbeda memerlukan bukti sendiri. Enrollment tetap terikat versi jalur existing. Arsip menghalangi akses/prasyarat tanpa menghapus bukti; publikasi ulang ID sama mempertahankannya.

Pemilih Admin memakai options?kind=knowledge|microlearning|course&q=...&page=...&page_size=20. Server membatasi page size50, query100 karakter, page100000. Tanpa parameter kontrak legacy tetap tersedia. Pengetahuan/Microlearning dipaginasi SQL. Port Moodle existing tidak menyediakan pagination: katalog kursus existing difilter dan dipaginasi di backend, bukan di browser. Webinar options tetap tidak diaktifkan. Pilihan terpisah dari halaman hasil; respons kueri lama diabaikan sejak query berganti termasuk selama debounce300ms. Gagal memuat opsi tidak menghilangkan daftar jalur. Editor memeriksa ulang ketersediaan sumber editorial; simpan/publikasi tetap revalidasi server.

Rollback aplikasi mempertahankan tabel039 dan bukti baca. Jangan drop tabel atau memulihkan database penuh untuk rollback biasa. Image/compose pemulihan dan backup sebelum migrasi tercatat di handoff prioritas menengah; pemulihan database penuh memerlukan keputusan manusia.

Arsip Pengetahuan juga menarik detail publik, daftar (termasuk jumlah hasil/category/node) dan referensi artikel terkait. Revisi kerja/draf dari artikel yang sebelumnya terbit tetap memperlihatkan hanya revisi terbit sesuai kebijakan existing; status archived selalu menarik artikel. Bukti baca tetap tersimpan meskipun publikasi ditarik.
