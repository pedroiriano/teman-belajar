# Kandidat lokal dan keputusan produksi — 21 Oktober 2026

**Keputusan: NO-GO produksi. Kandidat lokal tersedia untuk remediasi dan persiapan staging; belum disetujui untuk staging yang dapat diakses pihak luar.**

Kandidat `rc-local-20261021` meneruskan checkpoint
`.tmp/medium-priority-20261020/release`, bukan seluruh working source. Hanya
empat file Admin berubah: halaman Knowledge, proyeksi transisi UI, komponen
pesan kegagalan, dan regresinya. API/Portal byte-identical dengan checkpoint.
Tidak ada Git, perubahan IAM, migrasi baru, upgrade, atau deployment produksi.
Migrasi036 tidak ada pada kandidat maupun ledger aktif.

Dokumen ini memperbarui **bukti saat ini**, bukan mengubah kriteria
[TASK-012](TASK-012-PRODUCTION-READINESS.md). Catatan Agustus tetap historis.
Pengguna mengonfirmasi bahwa staging, target restore, RPO/RTO, SMTP dan tujuan
alert **belum tersedia** pada 21 Oktober 2026.

## Matriks acceptance criterion

Status berikut adalah status gerbang produksi; PASS lokal tidak menutup staging.
Pemilik adalah peran yang harus ditetapkan manusia, bukan penunjukan nama fiktif.

| Gerbang | Bukti terbaru tersedia | Kekurangan / tindakan penutupan | Pemilik keputusan | Status |
|---|---|---|---|---|
| AC-01 E2E penting | Handoff tinggi/menengah; regresi Knowledge; QA berakun draf hanya menawarkan peninjauan, dialog dibatalkan | Delapan perjalanan pada kandidat di staging HTTPS, fixture dan persetujuan UAT terpisah | QA + pemilik aplikasi | BLOCKED staging |
| AC-02 Backup/restore | Dump Portal sebelumnya mempunyai checksum dan katalog terbaca; snapshot kode Moodle baru tersedia | Backup lengkap terenkripsi termasuk DB Keycloak, DB/data Moodle, MinIO/config; target terisolasi dan drill terukur | DBA + pemilik Moodle + pemilik bisnis | BLOCKED target/RPO/RTO |
| AC-03 Keamanan | Scan offline 17 image: 16 lengkap menurut analyzer yang tersedia, Keycloak hanya OS; SBOM; scan source tanpa nilai secret | HIGH/CRITICAL belum ditutup; DB CVE 2 Oktober sudah lama; Java DB offline tidak tersedia; protected CI/final attestation belum ada | Security + engineering | FAIL |
| AC-04 Kapasitas | Tidak menjalankan beban pada layanan aktif; bukti localhost lama bukan kapasitas produksi | SLO per endpoint, workload/volume data/concurrency, batas dan window staging disetujui | Product + SRE | BLOCKED |
| AC-05 SSO HTTPS | Sesi QA dapat diperbarui melalui login resmi; tidak ada perubahan identitas | Portal/Admin/Moodle HTTPS, cookie, expiry, logout, redirect/proxy/origin pada staging | IAM + QA | BLOCKED |
| AC-06 Degradasi Moodle | Bukti adapter sebelumnya dipertahankan; tidak mematikan Moodle aktif | Fault exercise terjadwal dan pemulihan backlog/idempotensi pada staging | Moodle + SRE | BLOCKED |
| AC-07 Monitoring/alert | Tiga target Prometheus up; enam rule valid; receiver aktif kosong | Tujuan dan izin pengiriman, primary/secondary on-call, delivery + acknowledgement, retensi | SRE + on-call | BLOCKED |
| AC-08 Rollback | Digest/ekspor image; baseline Admin dan kandidat berhasil startup di container sementara network none, BFF anonim401 | Drill pemulihan aplikasi/data di staging beserta persetujuan; backup memenuhi RPO | Release owner + DBA | BLOCKED |
| AC-09 Review akses | Role/status UI diuji terhadap kebijakan Go; backend tidak dilonggarkan | Inventaris akses aktual ditinjau dan ditandatangani security owner; bukan perubahan role | IAM + security | BELUM DIVERIFIKASI |
| AC-10 Kompatibilitas | Runtime Moodle 5.2.2, PHP8.3.33, Moodle PG16.14, Portal PG15.15, plugin v0.4.8 alpha | Advisory Moodle gradebook, patch DB/komponen dan maturity plugin perlu keputusan; tidak melakukan upgrade/regrade | Moodle + DBA + security | FAIL review peluncuran |
| Protected CI kandidat | Snapshot, checksum, build dan pengujian lokal tersedia | Commit kandidat dan protected checks exact commit belum dapat dibuat karena Git dilarang | Repository/release owner | BLOCKED_CI_WITHOUT_APPROVAL |

## Matriks seluruh keputusan manusia TASK-012

| ID | Bukti aktual / selisih terhadap dokumen lama | Tindakan / keputusan yang diperlukan | Pemilik | Status |
|---|---|---|---|---|
| D-012-01 | Tidak memeriksa/mengubah proteksi GitHub; SHA/CI historis tidak membuktikan kandidat ini | Izinkan proses Git/CI secara terpisah, review independen dan periksa proteksi exact commit | Repository owner | BLOCKED_CI_WITHOUT_APPROVAL |
| D-012-02 | Staging belum ada; target/window produksi belum ditetapkan | Tetapkan host, domain, pemilik, akses, window dan rollback deadline; deployment produksi tetap memerlukan izin terpisah | Release owner | BLOCKED |
| D-012-03 | Tidak membaca/merotasi nilai secret; pemeriksaan lokal hanya boolean konfigurasi | Tentukan secret manager, pemilik/key custody dan rencana rotasi/revokasi melalui kanal aman | Security + IAM | BLOCKED |
| D-012-04 | Tidak ada target restore maupun RPO/RTO disetujui | Setujui proposal runbook; backup terenkripsi dan drill lengkap, persetujuan cleanup terpisah | Bisnis + DBA | BLOCKED |
| D-012-05 | 38 checksum canonical cocok;036 absen; tidak menulis ledger | Pertahankan strict pada staging/produksi; audit ledger lingkungan tujuan; tidak mengadopsi NULL/mismatch otomatis | DBA | PASS lokal; BELUM DIVERIFIKASI tujuan |
| D-012-06 | Temuan nyata pada image aplikasi dan infrastruktur; SBOM/provenance lokal belum signed CI | Remediasi patch terkontrol/izin upgrade; refresh DB CVE lewat jalur disetujui; scan final artifact dan review pengecualian | Security + engineering | FAIL |
| D-012-07 | Tidak ada active Alertmanager/receiver | Tentukan tujuan, persetujuan pengiriman, on-call dan retensi; uji firing→delivery→ack | SRE | BLOCKED |
| D-012-08 | Tidak ada SLO/load window disetujui | Setujui model beban dan batas abort; jalankan hanya di staging | Product + SRE | BLOCKED |
| D-012-09 | Hanya login lokal QA; belum ada fault window HTTPS staging | Setujui delapan perjalanan dan latihan degradasi/SSO | IAM + Moodle + QA | BLOCKED |
| D-012-10 | Plugin aktif v0.4.8: observers hanya login/logout, task purge presensi; publisher event pembelajaran belum ada | Pemilik produk menetapkan launch polling/reconciliation yang ada atau tugas publisher tersendiri; jangan mengklaim real-time event | Product + Moodle | BLOCKED keputusan scope |
| D-012-11 | Bukan lagi plugin v0.1.0; aktual v0.4.8/build2026101902, maturity alpha; core5.2.2/build2026042002 | Review compatibility/advisory dan izin upgrade tersendiri; arsip Moodle lama tetap bukan supply-chain reproducibility lengkap | Moodle + security | FAIL review peluncuran |
| D-012-12 | Ada blocker teknis dan operasional; tidak ada persetujuan go-live | Tetap PRODUCTION HOLD; human release owner menutup semua gerbang dan memberi keputusan rilis eksplisit | Release owner | BLOCKED |

## Cacat Knowledge yang diperbaiki

- Aksi cepat mengikuti workflow existing: draf→peninjauan, peninjauan→setuju,
  disetujui→terbit, terbit→arsip, arsip→draf. Alternatif kembali draf/arsip
  hanya muncul untuk kombinasi status/role yang sudah diizinkan backend.
- Editor tidak dapat menyetujui atau menerbitkan; Reviewer tidak mengajukan
  draf untuk review. Portal Administrator mengikuti seluruh transisi legal,
  bukan melewati state machine.
- Kesalahan server ditampilkan di dalam dialog `role=alert`, konten error
  di-escape React, dialog tetap dapat dibatalkan/coba lagi. Status sukses hanya
  ditampilkan setelah respons berhasil.
- Kegagalan pemuatan katalog/session tidak lagi tersembunyi dalam workspace:
  ada peringatan data belum terkini dan tombol muat ulang; rejection promise
  juga ditangani. Tidak mengubah SSO atau hak akses backend.

QA browser akhir melihat artikel UAT lama dalam **draf**, tombol **Ajukan
Peninjauan**, dialog menuju **Peninjauan**, kemudian **Batal**. Tidak menekan
konfirmasi perubahan data. Artikel tersebut sebelumnya teramati arsip; perubahan
status di luar konfirmasi otomatis tidak dibalik. Bukti baca dan nilai peserta
tidak diubah. Error modal diuji sebagai komponen React dan wiring; tidak membuat
mutasi UAT persisten baru atau mengklaim pengujian error server langsung di browser.

## Verifikasi lokal dan batasnya

PASS build API/Portal/Admin dari snapshot; lint/typecheck/build Admin final
tercantum di `build-admin-final-corrected.log`. Satu refinement sempat gagal
lint `setState-in-effect`; diperbaiki tanpa menonaktifkan rule, lalu gate Admin
lulus. Hasil gagal itu bukan bukti kelulusan final.

PASS matriks UI enam kombinasi role × enam status, render error/escaping,
kebijakan otoritatif Knowledge/withdrawal, upload domain, canonical checksum,
Admin theme/no-orange dan vendor foundation (`--no-git`). Guard vendor tidak
memeriksa immutable Git tree karena larangan Git. Test awal filter Knowledge
tidak memilih test; `knowledge-policy.log` adalah bukti penggantinya.

PASS bootstrap artefak Admin baseline rollback dan kandidat dalam container
sementara tanpa jaringan/port/database: BFF workflow menolak anonim401. Probe
awal mengharapkan redirect pada shell HTML, padahal200 shell bukan keputusan
otorisasi; probe diselaraskan dengan kontrak BFF. Ini membuktikan startup dan
deny dasar, bukan drill rollback staging atau restore. Probe health awal
`/healthz` bukan route API; bukti final memakai `/api/v1/health`200.

Tidak mengulang full suite tinggi/menengah: source preservasi dibuktikan
checksum; riwayat regresi dan UAT di handoff masing-masing tetap berlaku pada
scope sebelumnya. Tidak menganggap bukti ini menggantikan delapan UAT staging.

## Artefak dan keterlacakan

Semua path berikut relatif terhadap `.tmp/production-readiness-20261021/`:

| Artefak | Isi / batas |
|---|---|
| `release/`, `candidate-source.zip` | Snapshot tiga aplikasi, tanpa node_modules/.next/secret env; bukan seluruh working tree |
| `files.sha256.json`, `baseline-files.sha256.json`, `scope.patch` | Seluruh file kandidat, pembanding baseline dan empat delta terpilih |
| `candidate-images.json`, `compose.pinned.yml` | Manifest digest image; API/Web/Admin lokal dijalankan berdasarkan digest, pull never |
| `candidate-app-images.tar` | Ekspor offline tiga image aplikasi final; checksum pada `artifact-checksums.json` |
| `runtime-before.json`, `runtime-final.json`, `runtime-verification.json` | Identitas container, config digest vs manifest, preservasi layanan/data |
| `migration-ledger.json`, `migration-integrity.json` | 38 checksum canonical cocok secara read-only,036 absen, tanpa migrasi baru |
| `runtime-plugin/`, `runtime-plugin.sha256.json` | Plugin yang benar-benar terpasang; tidak dimutasi |
| `moodle-app-code.tar`, `moodle-code-artifact.json`, `moodle-code-files.sha256.json` | Snapshot kode volume Moodle; root config/secret dikecualikan; bukan backup DB/data |
| `security/`, `security-summary.json` | Scan/SBOM offline, batas cache Java/freshness dan temuan; report Admin lama ditandai superseded |
| `provenance.local.json` | Material hash, digest, tool/build/evidence lokal; bukan signed provenance dari protected CI |
| `config-nonsecret.json`, `staging-proposal.json` | Boolean konfigurasi lokal dan input proposal yang belum disetujui; bukan env produksi siap pakai |
| `compose.rollback.yml` | Admin saja kembali baseline menengah; API/Web tetap menjaga perbaikan withdrawal/cache |
| `rollback-medium-artifact-startup.log`, `candidate-final-artifact-startup.log` | Bootstrap image terisolasi dan deny BFF anonim; bukan signed staging rollback drill |
| `knowledge-ui-regression.log`, `knowledge-policy.log`, `knowledge-modal.txt/png` | Regresi dan QA browser representatif |
| `artifact-checksums.json`, `evidence-index.json` | Checksum artefak utama dan indeks bukti final |

Digest lengkap terdapat pada manifest, bukan tag mutable. Source yang belum
memiliki commit dan image lokal yang belum mempunyai registry/signature tetap
bukan kandidat promosi produksi. Volume aplikasi Moodle/config/data serta
worker lama memerlukan provenance dan prosedur staging tersendiri; image saja
tidak mewakili seluruh isi volume aktif.

## Keamanan dan kompatibilitas aktual

Trivy0.75.0 dijalankan dengan network none. DB CVE terakhir diperbarui
2 Oktober2026: laporan berguna menemukan masalah, **tidak membuktikan tidak ada
kerentanan baru**. Enam belas image memiliki laporan + CycloneDX; Keycloak full
scan terblokir Java DB, sehingga tersedia OS-only dengan cakupan Java jelas
BELUM DIVERIFIKASI. Kode aktif Moodle juga diinventarisasi agar plugin di volume
tidak dianggap otomatis tercakup image. Jumlah temuan adalah entri scanner,
bukan jumlah eksploit unik; CVE dan GHSA dapat merupakan alias.

Next16.3.0 pada kedua frontend dilaporkan CRITICAL, termasuk
[advisory resmi AVIF/image optimizer](https://github.com/vercel/next.js/security/advisories/GHSA-2xp9-vwfh-vxw4)
dan [ImageResponse](https://github.com/vercel/next.js/security/advisories/GHSA-vcvr-r3jv-pc5j).
Tidak ditemukan pemakaian `next/og`/`ImageResponse` pada source kandidat; ini
mempersempit applicability advisory kedua, bukan menerima seluruh temuan.
API melaporkan HIGH grpc1.83.1; image infrastruktur juga memiliki HIGH/CRITICAL.
Tidak ada eksploit PoC, upgrade atau risk acceptance yang dijalankan.

Scan source tidak menemukan kandidat secret menurut detector yang tersedia.
Lima temuan LOW HEALTHCHECK Dockerfile perlu ditinjau: Compose sudah menyediakan
healthcheck API/Web/Admin, worker menggunakan indikator operasional lain.
Ini bukan pembuktian seluruh log bebas PII atau pengganti SAST/secret scan CI.

Moodle5.2.2+PHP8.3.33+PG16.14 memenuhi minimum versi mayor
[Moodle5.2](https://moodledev.io/general/releases/5.2), namun
[Moodle5.2.3](https://moodledev.io/general/releases/5.2/5.2.3) mencatat perbaikan
gradebook kritis terhadap5.2.2. Tidak melakukan regrade maupun upgrade.
Portal PG15.15 dan Moodle PG16.14 memerlukan review patch terhadap
[advisory PostgreSQL](https://www.postgresql.org/support/security/).
[PHP8.3](https://www.php.net/supported-versions.php) mempunyai lifecycle tersendiri;
minimum kompatibel bukan berarti patch terbaru. Keycloak22.0.5 adalah
[rilis Oktober2023](https://www.keycloak.org/2023/10/keycloak-2205-released.html),
bukan bukti dukungan keamanan saat peluncuran. Plugin v0.4.8 masih alpha dan
harus mendapat review Moodle owner. Tidak ada perubahan governance versi/IAM.

SMTP belum tersedia; pengiriman verifikasi email, reset kata sandi dan email
operasional belum diuji dan **tidak dinyatakan siap**. Endpoint account-security
tertunda tetap tidak diaktifkan. HTTP/loopback, insecure OAuth lokal dan cookie
lokal tidak memenuhi gerbang HTTPS produksi; jangan mempromosikan `.env` lokal.

## Langkah penutupan yang dapat ditinjau

1. Security/engineering menyetujui remediasi dependency dan baseline versi
   sebagai pekerjaan tersendiri; Next kedua aplikasi tetap sinkron, bukan
   upgrade sampingan atau penerimaan risiko diam-diam.
2. Pemilik menyediakan input [rencana staging/restore](../runbooks/STAGING-RESTORE-PLAN-20261021.md).
3. Setelah target dan izin konkret tersedia, jalankan hanya drill/UAT yang
   bersangkutan; buat kandidat baru jika source/digest berubah.
4. Izinkan Git/CI secara terpisah, hubungkan evidence ke exact commit, review
   akses/kompatibilitas dan tutup seluruh human decision sebelum go-live.

Operator bukti lokal: agen pada workspace pengguna. Human approver/go-live
owner **belum ditetapkan**; tidak ada signature atau persetujuan yang dibuat-buat.
