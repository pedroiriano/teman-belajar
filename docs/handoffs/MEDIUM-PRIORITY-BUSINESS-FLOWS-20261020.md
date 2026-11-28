# Prioritas menengah — implementasi dan verifikasi selesai

Rilis dasar: `.tmp/priority-close-20261020/compose.closure.yml`. API/Admin memakai
snapshot closure; Portal memakai business-flows-20261019. Jangan menyertakan IAM.

1. Beranda: hapus statistik, identitas, rating dan konten contoh. Gunakan total
   metadata daftar publik, bedakan error/empty, pertahankan bagian yang berhasil.
2. Bukti baca: riwayat existing dipangkas50, sedangkan Jalur Belajar mengambil100.
   Tambah bukti baca terpisah, atomik dengan event baca tervalidasi existing dan
   unik per subject/artikel. Migrasi hanya menyalin bukti retained beserta waktu
   aslinya; aktivitas yang telah dipangkas tidak direkonstruksi.
3. Pemilih sumber: tambah kontrak optional kind/q/page/page_size; query PostgreSQL
   untuk Pengetahuan/Microlearning, UI pencarian debounced dengan stale-response
   guard dan pilihan yang tetap tersimpan. API options lama tetap kompatibel.

Kebijakan completion dipertahankan: view Pengetahuan yang berhasil divalidasi
server menjadi bukti baca. Bookmark/search bukan bukti. Identitas sumber tetap
article ID; tidak mengubah aturan revisi/binding jalur existing. Artikel arsip
tetap unavailable tanpa menghapus bukti; ID artikel berbeda memerlukan bukti baru.
Tidak memberi tanggal historis perkiraan. Source tidak tersedia tetap terkunci.

Verifikasi minimum: domain/handler/adapter; PostgreSQL schema terisolasi untuk
retensi >100, idempotensi/isolasi, pagination/search >100, filter publikasi;
Node perilaku data Beranda dan pilihan sumber; lint/typecheck/build affected apps;
guard template/theme, UAT browser representatif, health dan isolasi rilis.

Tidak melakukan Git, mengubah peserta/konten nyata untuk QA, atau aktivasi IAM.
Hasil, backup/migrasi, rilis dan batas verifikasi tercatat di bawah.

## Hasil implementasi dan verifikasi

Rilis dasar tetap closure20261020; delta tiga prioritas berada di `.tmp/medium-priority-20261020/release/` dengan `compose.medium.yml`, `manifest.json`, `scope.patch` dan salinan source-before. Tidak ada perintah Git. Snapshot bootstrap API, halaman profil Portal, sidebar serta pengecualian migrasi036 dipertahankan oleh assertion persiapan rilis.

| Temuan / akar masalah | Perubahan | Bukti acceptance |
|---|---|---|
| BIZ-05: statistik minimum buatan, katalog/news/galeri/FAQ cadangan, persona/testimoni demo | Hapus fallback rekaman dan metadata instruktur/rating palsu; total dari pagination API; error berbeda dari0; no-store dan timeout sumber | verify-homepage-data.cjs: sumber nyata/0/parsial; browser terang/gelap home-dark.png dan home-light.png |
| BIZ-06: recent views dipangkas50, completion membaca maksimal100 | Tabel bukti baca persisten; tulis atomik setelah validasi existing; query subject + daftar artikel yang diminta | PostgreSQL isolated:151 view baru, recent50, bukti lama/completion/prasyarat utuh,8 retry bersamaan, user lain ditolak, bookmark bukan completion, arsip/revisi/ID/binding versi |
| BIZ-06: opsi dibatasi100, tanpa pencarian/pagination server | Parameter kind/q/page/page_size additive, SQL pagination untuk Pengetahuan/Microlearning, cache pilihan dan guard respons lama | Fixture125 sumber perjenis: halaman7 dan pencarian124; filter draft/arsip/future; handler invalid/duplicate/query subject/anonymous; Node selection/race; browser pilihan tetap dapat ditambah setelah query kosong |
| UAT: respons create/update mengirim prasyarat null dan editor crash | Backend menghasilkan array kosong; normalisasi draf lama | Test domain respons array; Node pemulihan null; browser simpan ulang jalur berhasil |
| UAT cleanup: artikel archived masih terbuka lewat detail/daftar publik | Tarik archived pada detail, daftar/count category/node dan artikel terkait; pertahankan isolasi published revision dari working draft | Test domain Knowledge dan PostgreSQL TestMediumKnowledgePublicListWithdrawsArchived; smoke/browser pascarilis dicatat pada hasil akhir |

### Gate yang lulus

- Unit aplikasi Engagement/SourceAdapter, domain Jalur Belajar, handler; awal database fixture memakai label role yang salah dan sudah diperbaiki tanpa mengubah RBAC (`backend-tests.log` memuat hasil awal; `postgres-retest.log` adalah PASS penggantinya).
- PostgreSQL schema terisolasi dan cleanup: `postgres-retest.log`, `null-regression-tests.log`, `archive-regression.log`. Tidak menggunakan tabel/konten peserta nyata sebagai fixture.
- Node: `apps/portal-web/scripts/verify-homepage-data.cjs`, `apps/admin-web/scripts/verify-source-picker.cjs`.
- Kontrak Jalur Belajar dan parser YAML OpenAPI offline beserta parameter/schema pagination.
- Lint/typecheck/production build kedua frontend melalui Docker. API compile; formatter Go; go test menjalankan vet default. Theme/no-orange Admin dan vendor foundation kedua aplikasi PASS, dengan --no-git sesuai larangan pengguna.
- Tidak menjalankan audit dependency online, scan luas, atau tes ulang lintas semua halaman.

### UAT browser20 Oktober2026

Persetujuan eksplisit pengguna: satu artikel dan satu jalur berlabel UAT, baca menggunakan akun QA sendiri, kemudian arsipkan. Artikel ID `61a96151-f8bc-4607-a600-68e885fd2361`, slug `uat-bukti-baca-persisten-20261020`; jalur `uat-jalur-bukti-baca-20261020`.

1. Buat artikel → ajukan → setujui → terbit lewat UI existing.
2. Admin mencari artikel, memilihnya, mengganti query menjadi tanpa hasil, tetap berhasil menambahkan pilihan. Tambah referensi kursus ITIL yang sudah ada hanya untuk membuktikan prasyarat; tidak membuka aktivitas/ujian/Moodle atau mengubah progres kursus tersebut.
3. Simpan jalur → pulihkan editor → simpan ulang setelah fix null → ajukan/setujui/terbit.
4. Sebelum baca: artikel0%, kursus kedua terkunci (`path-before.txt`). Baca artikel contoh dan reload: artikel100%, jalur50%, kursus berikutnya terbuka (`path-after.txt`, `path-completion.png`). DB menunjukkan1 bukti untuk2 view; tidak ada completion ganda.
5. Artikel diarsipkan; editor jalur mempertahankan judul/komposisi dan memberi penjelasan sumber diarsipkan/tidak tersedia (`admin-archived-source.txt`). Jalur kemudian diarsipkan. Bukti baca contoh sengaja dipertahankan, tanpa perubahan rekam akademik nyata.

### Data dan pemulihan

- Migrasi039 additive/forward-only dijalankan sekali dengan checksum strict. Migrasi036 tidak ada pada snapshot maupun ledger; env IAM tertunda tetap tidak aktif.
- Sebelum migrasi, recent views Knowledge0/user0: backfill aktual0, tidak mengarang completion atau waktu historis. Riwayat yang dahulu dipangkas memang tidak dapat dipulihkan dari recent views.
- Backup Portal sebelum migrasi: `.tmp/medium-priority-20261020/portal-before.dump`; SHA256 `AC0F7F15133729EC7B0884F7CDA09AE7FDD7A76E1E8B3027EF80AAF319A8AD3A`. Katalog pg_restore dapat dibaca (`backup-catalog.txt`); tidak melakukan restore database penuh.
- Image lama tidak dapat ditag dari digest container sehingga image pemulihan dibangun ulang dari checkpoint baseline dengan cache Docker. Tersedia `teman-belajar-api:pre-medium-20261020`, `teman-belajar-web:pre-medium-20261020`, `teman-belajar-admin:pre-medium-20261020` dan `compose.rollback.yml`.
- Rollback aplikasi melalui wrapper canonical + override rollback, up -d --no-build --no-deps --wait api web admin. Pertahankan schema039 dan bukti; jangan drop tabel/volume atau restore seluruh database untuk rollback biasa. Migrasi036 tetap dikecualikan.
-18 container dipertahankan; hanya API/Web/Admin direcreate pada rilis. Saat dilanjutkan21 Oktober, Docker Desktop sempat mati; dinyalakan kembali tanpa rebuild atau perubahan data. Pemeriksaan runtime akhir diperbarui setelah pemanasan selesai.

### Batas verifikasi

- >100 sumber dan retensi151 aktivitas dibuktikan dengan PostgreSQL nyata pada schema terisolasi, bukan membuat ratusan konten/progres persisten pada akun pengguna. UAT browser memakai satu contoh berizin.
- Skenario 0/gagal parsial Beranda memakai fixture terhadap komponen server asli; runtime tidak sengaja dimatikan per sumber untuk membuat QA lulus.
- Katalog kursus Moodle existing tidak memiliki port pagination native: adapter memfilter/memaginasi katalog di backend. Pengetahuan dan Microlearning dipaginasi SQL; browser tidak mengambil semua sumber.
- Tampilan representatif desktop terang/gelap diperiksa. Tidak melakukan matriks browser/device lengkap atau restore database penuh.
- Tidak ada keputusan baru yang diperlukan dalam tiga prioritas ini. SMTP/security akun dan pekerjaan produksi tetap di luar cakupan.

### Refinement verifikasi lanjutan21 Oktober2026

Smoke pascastart Docker menemukan detail API Knowledge archived masih200 meski bukti progres sudah unavailable. Regresi domain dan PostgreSQL membuktikan perbaikannya (`archive-regression.log`), termasuk related-public filtering dan pemeliharaan working-draft published revision existing. Hanya API dibangun ulang/direcreate.

UAT browser selanjutnya menemukan cache Portal60 detik masih menampilkan artikel walaupun API sudah404. Detail/list/tree/topic Knowledge sekarang no-store + timeout8 detik; metadata mengikuti hasil404 dan notFound. `verify-knowledge-withdrawal.cjs` menguji route server/metadata terhadap404 dan kebijakan list-cache, tanpa mematikan data nyata. Hanya Portal dibangun ulang untuk delta ini (`build-knowledge-cache.log`, `deploy-knowledge-cache.log`). Beranda memakai no-store untuk sumber konten; perubahan tercermin pada permintaan/refresh berikutnya. Tidak menambah polling agresif. Header banner tetap mengikuti polling bounded existing30 detik.

### Penutupan21 Oktober2026 — PASS

`qa-result.json` merangkum bukti akhir.18 container running, API/Web/Admin healthy;15 container lain mempertahankan ID baseline. File prioritas tinggi15 dari manifest closure tetap byte-identical pada snapshot final; bootstrap API, sidebar Admin, profil Portal dan pengecualian036 dipertahankan. Hanya delta menengah dan refinement yang dijelaskan di atas disertakan.

Smoke akhir: options tanpa identitas401; endpoint IAM tertunda404; artikel UAT archived404; jalur UAT archived404. Browser setelah perbaikan cache menampilkan “Artikel tidak ditemukan” (`withdrawn-public.txt/png`). Beranda akhir menampilkan4 program,3 materi singkat,0 jalur,1 koleksi media sesuai API, berita existing tetap tampil, pengumuman kosong tidak diganti demo, dan tidak ada konten UAT (`home-final.txt`).

Tidak diperlukan keputusan tambahan untuk ketiga prioritas. Tidak membuat PR/commit/push atau menjalankan CI karena pekerjaan diminta lokal tanpa Git. Tidak mengklaim uji ulang menyeluruh sertifikat/SSO/Moodle; area tersebut dipertahankan dan container Moodle tidak direcreate. Tidak mengubah nilai, ujian, kehadiran, kelulusan maupun sertifikat peserta nyata.

Catatan pemulihan: image baseline memang mengembalikan perilaku lama termasuk celah publikasi artikel arsip yang ditemukan pada UAT. Untuk insiden area Knowledge, utamakan forward fix; rollback baseline tidak boleh dianggap tetap mengandung perbaikan withdrawal/cache ini. Backup/image rollback disiapkan tetapi tidak dijalankan terhadap data pengguna.

Catatan UI existing di luar tiga target: tombol cepat publikasi Knowledge pada draf menawarkan transisi langsung Terbit yang ditolak server, sementara pesan kesalahannya tidak terlihat pada modal. UAT berhasil menggunakan urutan resmi Ajukan Peninjauan → Setujui → Terbit. Tidak mengubah workflow/otorisasi untuk melewati aturan tersebut; ini dicatat sebagai follow-up UI terpisah.
