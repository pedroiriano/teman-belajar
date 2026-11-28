# Proposal staging, restore dan rollback kandidat 21 Oktober 2026

Status **BELUM DISETUJUI / BELUM DIJALANKAN**. Pengguna mengonfirmasi semua
target eksternal dan RPO/RTO belum tersedia. Dokumen ini siap ditinjau; tidak
merupakan persetujuan provisioning, perubahan IAM, fault injection atau produksi.
Rujukan: [kandidat dan gate](../readiness/PRODUCTION-CANDIDATE-20261021.md),
[restore canonical](BACKUP-RESTORE-DRILL.md), [rollback](ROLLBACK.md).

## Input wajib sebelum eksekusi

`staging-proposal.json` di checkpoint kandidat memuat slot yang sengaja null:
host/owner, akses aman, domain Portal/Admin/Moodle/IdP, HTTPS/proxy, akun QA
editor/reviewer/learner, secret store, storage terenkripsi/key owner, host restore
terpisah, RPO/RTO, on-call/alert/SMTP, SLO/workload/window/abort thresholds.
Tidak mengisi nilai tersebut dengan localhost, credential lokal atau target
produksi. Tidak meminta password melalui chat.

## Rencana konfigurasi dan penerapan

1. Reviewer memvalidasi host terisolasi, resource, DNS/TLS, firewall dan akses
   operator. Compose project tetap `teman-belajar` pada host staging tersendiri;
   service keys canonical tetap. Tidak menambah layanan/port publik terselubung.
2. Promosikan image berdasarkan digest yang lolos remediasi keamanan, bukan
   membangun dari working tree/tag mutable. Verifikasi checksum ekspor serta
   material source. Snapshot kode/plugin Moodle diperlakukan sebagai artefak
   terpisah dari volume data dan rahasia runtime.
3. Buat config lingkungan tersendiri di secret manager: URL HTTPS aktual,
   allowlist origin/redirect/trusted proxy, cookie Secure/HttpOnly/SameSite,
   secret Portal/Admin berbeda; DB/Redis/MinIO/search/management tetap private,
   query capture false, insecure OAuth false, checksum strict. `.env` lokal
   tidak disalin. Perubahan client/realm/SSO yang diperlukan harus melalui izin
   identitas khusus; jangan menerapkannya atas nama proposal ini.
4. Operator menyiapkan override untuk host tersebut, memeriksa output config
   secara redacted, tanpa menampilkan env/token. Validasi tidak ada036, tidak
   ada volume produksi, seed/demo yang aktif, atau worker dengan target salah.
5. Human menyetujui manifest, host, scope layanan, window, backup, abort dan
   rollback. Baru operator menjalankan wrapper canonical, no-build, berdasarkan
   digest. Health failure menghentikan promosi; tidak mengganti image secara
   diam-diam atau mengubah checksum/adopt untuk melewati kegagalan.

## UAT staging terarah

Setiap baris merekam timestamp UTC, candidate/source hash, image digest,
fixture ID, actor role QA, hasil dan bukti redacted. Data sintetis berlabel UAT
dan scope mutasinya disetujui terlebih dahulu. Tidak mengubah nilai peserta
nyata, menerbitkan sertifikat resmi, atau mengirim email ke penerima nyata.

| Urutan | Skenario dan bukti penerimaan |
|---|---|
| 1 | Portal→Admin→Moodle SSO melalui HTTPS; sesi kedaluwarsa, logout dan deny lintas role; tidak tersangkut login/PDF redirect |
| 2 | Draf→review→setuju→jadwal→terbit otomatis; batal jadwal tidak terbit; arsip tidak muncul pada list/detail/related/katalog; error transition tampil di dialog |
| 3 | Pendaftaran kursi terakhir, pending reservation, sinkronisasi gagal dan retry; tidak menggandakan enrollment/kapasitas; partial bulk dilaporkan |
| 4 | Bookmark tersimpan lintas reload; Microlearning dan artikel QA memberi bukti baca tepat satu; Jalur Belajar membuka langkah berikutnya sesuai dependency/version |
| 5 | Aktivitas100% belum tentu lulus; nilai/kelulusan Moodle konsisten dengan transkrip dan issue sertifikat QA; tidak menyimpulkan lulus dari jam selesai |
| 6 | Unduh PDF milik QA setelah sesi Moodle belum aktif, SSO kembali langsung ke sertifikat; pengguna lain ditolak; PDF dapat dibuka/cetak |
| 7 | Kegagalan jadwal/enrollment/notifikasi mengarah ke objek yang benar; event/retry tidak memberi hasil ganda |
| 8 | Perubahan Admin tercermin di Publik tanpa cache arsip, banner nonaktif atau fallback demo; UI terang/gelap representatif |

Arsipkan contoh melalui lifecycle resmi setelah bukti; cleanup permanen perlu
izin terpisah. Jika belum ada publisher event Moodle, uji polling/reconciliation
existing dengan interval dan indikator freshness jujur; scope launch harus
diputuskan Product/Moodle owner.

## Paket backup dan restore terisolasi

| Sumber | Artefak dan pemeriksaan yang harus ada |
|---|---|
| Portal PostgreSQL | Dump konsisten + ledger checksum + counts/referential invariants; durable read evidence ikut |
| Keycloak logical DB terpisah | Dump konsisten dan konfigurasi identitas melalui operator berwenang; realm/key/secret sensitif terenkripsi; tidak masuk evidence publik |
| Moodle PostgreSQL | Backup native operator Moodle, selaras checkpoint data; tanpa query DB Moodle dari aplikasi Portal |
| Moodle app dan moodledata | Artefak versi/core/plugin + data/filedir; hashing dan pencocokan file reference; config sensitif terpisah terenkripsi |
| MinIO | Objects + metadata/version sesuai kebijakan; sampled checksum dan media reference; bukan sekadar daftar bucket |
| Konfigurasi | Secret-manager version refs, config redacted, digest image, proxy/TLS, scheduler/observability; key custody/retensi |

Dump Portal pada checkpoint menengah dan `moodle-app-code.tar` baru **belum
memenuhi** paket lengkap: yang kedua mengecualikan config dan tidak memuat
database/data. Tidak mengklaim backup lengkap atau restore berhasil.

Setelah host/database/volume/bucket tujuan dan izin menulis disetujui:

1. Catat sumber checkpoint dan hash, waktu backup, operator, target absolut,
   pemilik key. Verifikasi tidak ada target sama dengan layanan aktif/produksi.
2. Terapkan outbound deny dan isolasi DNS: IdP/Moodle/SMTP/MinIO hasil restore
   tidak boleh mengirim ke sistem nyata. Scheduler dan worker tetap berhenti
   sampai target internal diverifikasi. Jangan memulihkan client secret lalu
   membiarkan instance clone menghubungi produksi.
3. Pulihkan seluruh paket ke target kosong yang disetujui menggunakan native
   tooling tiap pemilik; tidak restore-over-live dan tidak down migration.
4. Verifikasi strict checksum, jumlah/invariant data, ownership/least privilege,
   file/object hash/reference, queue/idempotensi dan delapan perjalanan baca
   yang relevan. Cache/search dibangun dari source, bukan dianggap authoritative.
5. Ukur RPO dari waktu backup terhadap checkpoint recovery, dan RTO dari awal
   prosedur recovery sampai layanan serta integritas terbukti. Bandingkan
   hanya dengan RPO/RTO yang benar-benar disetujui, bukan nilai contoh runbook.
6. Owner menandatangani hasil beserta pengecualian; minta izin cleanup dengan
   daftar target absolut. Jangan menghapus volume aktif atau evidence.

## Rollback kandidat

Perubahan saat ini hanya Admin; API/Web tetap baseline menengah. Override
`compose.rollback.yml` memilih **Admin menengah** berdasarkan digest, mempertahankan
API/Web kandidat yang sudah berisi penutupan arsip/cache. Ini rollback terbatas
yang mengembalikan cacat UI Knowledge lama; tidak layak sebagai solusi permanen.

Jangan memakai `pre-medium-20261020` untuk insiden Knowledge: image tersebut
mengembalikan celah withdrawal/cache. Untuk bug area itu gunakan forward fix
atau baseline menengah yang telah direview. Tidak menghapus039, bukti baca,
ledger, pendaftaran atau riwayat Moodle saat rollback aplikasi.

Drill dilakukan di staging/target terisolasi setelah izin: buktikan digest
sebelum/sesudah, health/deny/read-only journey, lalu kembali ke kandidat final;
ukur downtime terhadap batas yang disetujui. Belum dilakukan terhadap layanan
aktif untuk sekadar mengklaim PASS. Rollback menyeluruh produksi tetap perlu
release owner, backup dan persetujuan perubahan tersendiri.

## Monitoring, load dan fault

Siapkan receiver organisasi, primary/secondary on-call dan retensi. Bukti
berurutan rule firing→delivery→ack diperlukan; enam rule valid dan tiga target
up belum cukup. Tujuan eksternal serta izin pengiriman harus eksplisit.

Setujui concurrency, request mix, durasi/ramp, volume data dan p95/error SLO per
endpoint. Jalankan load hanya di staging dengan stop threshold. Fault Moodle
terbatas pada window yang diizinkan; buktikan timeout/degradasi, correlation ID,
backlog recovery dan alert. Jangan menghentikan dependensi lokal aktif untuk
menutup gerbang. SMTP membutuhkan uji kirim nyata ke inbox QA yang disetujui;
verifikasi email/reset belum siap selama SMTP belum tersedia.
