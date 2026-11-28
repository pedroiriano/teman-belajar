# Kandidat keamanan — 21 Oktober 2026

**NO-GO produksi. Remediasi aplikasi lokal selesai; gerbang infrastruktur dan operasional belum ditutup.**

Kandidat `rc-security-20261021` di `.tmp/security-remediation-20261021/`
meneruskan snapshot `rc-local-20261021`, bukan seluruh working source.
Tidak menjalankan Git, protected CI, deployment produksi, perubahan IAM,
migrasi, upgrade infrastruktur/Moodle, atau mutasi nilai/riwayat peserta.

## Delta dan batas persetujuan

| Komponen | Baseline → final | Alasan / batas |
|---|---|---|
| Next.js + eslint-config-next kedua frontend |16.3.0 →16.3.8 | Patch seragam; React19.2.8, NextAuth4.24.15 dan Node22 dipertahankan |
| Sharp |0.35.3 →0.35.5 | Override seragam untuk library pemrosesan gambar |
| source-map-js |1.2.1 →1.2.2 | Fresh DB menemukan CVE-2026-93749; override seragam |
| Go toolchain dan directive |1.26.6 →1.26.9 | Patch stdlib; image compiler dipin digest resmi |
| gRPC |1.83.1 →1.83.2 | Patch advisory xDS; backend menggunakan client OTLP |
| golang.org/x/net |0.57.0 →0.60.0 | Pengecualian minor disetujui eksplisit;0.58.0 awal masih rentan |
| x/crypto, x/sys, x/text |0.55.0/0.47.0/0.41.0 →0.57.0/0.48.0/0.42.0 | Grup transitif resmi x/net, disetujui eksplisit; x/term tidak terpakai |
| OpenSSL pada worker Alpine |3.5.7 →minimal3.5.8 | Menyamakan floor fix aplikasi API; base Alpine tetap digest sebelumnya |

Sebanyak41 versi entri lockfile berubah per frontend, semuanya patch;
package URL hanya registry.npmjs.org. Graph Go berubah hanya pada lima module
di tabel. Unduhan package menggunakan registry/proxy resmi; tidak ada audit
dependency online atau unggahan inventaris/source/secret/PII.

Hanya11 file snapshot berubah: package.json/package-lock.json/Dockerfile
masing-masing frontend serta go.mod/go.sum/tiga Dockerfile backend.
1605 dari1616 file byte-identical dengan baseline. Tidak ada perubahan source
bisnis, route, policy/SSO, kontrak atau migrasi. Metadata terpilih tersebut juga
diselaraskan ke working source setelah pemeriksaan tidak ada edit bersamaan;
perubahan IAM tertunda di luar snapshot tetap dipertahankan dan tidak diaktifkan.
Baseline framework canonical AGENTS, guard governance, indeks handoff dan
TASK-003F diperbarui; catatan pengujian Agustus tetap historis.

## Temuan yang ditutup dan applicability

| Kelompok temuan | Penilaian actual code / tindakan | Bukti final |
|---|---|---|
| Next AVIF optimizer, CVE-2026-75604 / GHSA-2xp9-vwfh-vxw4 | Jalur image processing relevan; patch framework. Alias CVE/GHSA satu masalah, bukan dua eksploit | Kedua image final0 HIGH/CRITICAL |
| Next ImageResponse, GHSA-vcvr-r3jv-pc5j | Pemakaian next/og/ImageResponse tidak ditemukan; tetap dipatch, bukan pengecualian risiko | Next16.3.8 pada runtime final |
| Sharp GHSA-rgj7-g3m4-5g8c | Kehadiran library gambar terkonfirmasi; update native package | Sharp0.35.5/libvips8.18.7; valid AVIF8×8 encode/decode PASS |
| gRPC CVE-2026-84445 / GHSA-2v4p-qf9q-27wj | Backend memakai OTLP client, tidak ditemukan xDS NewGRPCServer; tetap patch | gRPC1.83.2, ketiga backend0 HIGH/CRITICAL |
| x/net CVE-2026-78669 | Fresh DB menunjukkan0.58.0 belum memperbaiki; naik0.60.0 dengan izin | Scan final API/analytics-worker bersih HIGH/CRITICAL |
| Go stdlib CVE-2026-78667, CVE-2026-78669, CVE-2026-97031 | Rebuild semua binary dengan1.26.9. CVE yang berulang pada tiga binary API tidak dihitung sebagai tiga isu unik | Scan semua binary/image backend final |
| source-map-js CVE-2026-93749 | DoS parsing indexed sourcemap; package dibawa dependency frontend, bukan bukti eksploit aplikasi | Pin1.2.2 dan scan final kedua frontend |
| OpenSSL CVE-2026-14456 pada worker | Patch package OS dalam image aplikasi, tidak memodifikasi container vendor | Scan OS ketiga backend0 HIGH/CRITICAL |

Sumber primer: [Next AVIF](https://github.com/vercel/next.js/security/advisories/GHSA-2xp9-vwfh-vxw4),
[Next ImageResponse](https://github.com/vercel/next.js/security/advisories/GHSA-vcvr-r3jv-pc5j),
[gRPC](https://github.com/grpc/grpc-go/security/advisories/GHSA-2v4p-qf9q-27wj),
[Go crypto/tls](https://pkg.go.dev/vuln/GO-2026-6607),
[Go HTTP/2](https://github.com/golang/go/issues/81742),
[source-map-js patch](https://github.com/7rulnik/source-map-js/commit/cf7658058ceeaa8619d5ae0ec90be6905209d016).
Advisory presence tidak sama dengan eksploit terkonfirmasi. Tidak menjalankan PoC berbahaya.

Trivy0.75.0 dipin digest, network none, skip DB/version update, offline analyzers.
DB CVE UpdatedAt2026-10-21T01:19:53Z dan Java2026-10-21T01:09:45Z;
unduhan publik terpisah telah mendapat izin. Lima final image memiliki laporan
JSON unik per service/digest dan CycloneDX; **0 HIGH/CRITICAL**, bukan jaminan
tidak ada kelemahan lain atau security clearance. Temuan severity lain tetap
tercantum dalam laporan; tidak dihapus/disembunyikan.

Keycloak22.0.5 dipindai lengkap menurut analyzer OS/Java yang tersedia:
42 package OS,450 Java;115 HIGH dan8 CRITICAL **entri scanner**, dapat berulang.
Tidak mengubah JAR/realm/config/IAM. Sebelas image infrastruktur lain tetap
memakai laporan baseline dengan DB2 Oktober karena digest tidak berubah.
Laporan lama tidak dianggap fresh21 Oktober. Temuan infrastruktur tetap terbuka,
tidak ada pengecualian risiko yang diterima. Rencana terpisah:
[infrastruktur dan Moodle](SECURITY-INFRASTRUCTURE-PLAN-20261021.md).

## Verifikasi proporsional

- PASS no-cache Docker npm ci tanpa audit online, lint, typecheck dan production build kedua frontend final.
- PASS build API/search-worker/analytics-worker memakai Go1.26.9;10 package regresi terarah termasuk Moodle adapter, learningpath, engagement, search, workerhealth, Knowledge/media, migration checksum dan authorization middleware. Tidak mengklaim integration DB yang membutuhkan fixture/env terpisah sudah dijalankan.
- PASS empat regresi frontend business source (homepage, withdrawal, Knowledge transitions, source picker). Dijalankan setelah patch Next/Sharp; source-map patch tambahan diverifikasi pada native/runtime final dan production build, tanpa mengulang seluruh UAT.
- PASS native AVIF round-trip pada runtime Node22 final; assert Next/React/Sharp/source-map-js exact versions.
- PASS vendor foundation kedua aplikasi dengan --no-git, Admin theme/no-orange dan governance. Immutable Git tree guard sengaja tidak dijalankan karena Git dilarang.
- PASS penerapan lima aplikasi lokal melalui wrapper canonical berdasarkan digest;18 container berjalan,10 Docker healthchecks sehat; delapan service baseline belum memiliki Compose healthcheck. Heartbeat kedua worker healthy;13 container lain identik ID/image sebelumnya.
- PASS delapan HTTP probe: shell Portal/Admin200, BFF workflow dan transkrip anonim401, API health200/admin401, pending account-security404, jalur UAT arsip404.
- PASS38 checksum ledger Portal cocok dengan SQL canonical (strip BOM, CRLF/CR→LF),036 absen. Query ledger read-only; tidak menjalankan migrate/adopt/restore.
- PASS target Prometheus UP. Tidak menguji pengiriman alert/SMTP, fault injection atau kapasitas.

Kegagalan uji awal Go adalah tmpfs noexec, semua binary test ditolak sebelum
berjalan; mount diperbaiki dan seluruh10 package lulus pada log corrected.
Uji native awal memakai package.json Sharp yang tidak diekspor; assertion
dipindah ke API versi resmi Sharp dan lulus. Tidak mematikan rule/test/security.

Browser Portal final benar-benar merender katalog/count aktual dan berita;
capture tersedia. Browser Admin sempat menampilkan error sesi expired, kemudian
akses QA ditolak kebijakan browser/connection refused, sedangkan HTTP runtime
dan BFF deny tetap lulus. **QA Admin berakun final BELUM DIVERIFIKASI**; tidak
mengklaim SSO/cetak sertifikat/UAT delapan perjalanan diulang pada kandidat ini.
Full UAT tinggi/menengah sebelumnya dipertahankan sebagai bukti historis dengan
source bisnis identik, bukan bukti staging baru.

## Seluruh gerbang TASK-012

| AC | Bukti saat ini / kekurangan | Status gerbang produksi |
|---|---|---|
|01 Perjalanan kritis | Regresi terarah lokal; delapan UAT HTTPS staging belum tersedia | BLOCKED staging; QA Admin final BELUM DIVERIFIKASI |
|02 Backup/restore | Artefak kode/backup lama bukan drill pemulihan lengkap; target/RPO/RTO belum ada | BLOCKED |
|03 Keamanan | Lima app0 HIGH/CRITICAL, Keycloak/full dan infra masih temuan; CI belum ada | FAIL |
|04 Kapasitas | Tidak menjalankan load pada layanan aktif; SLO/workload/window belum disetujui | BLOCKED |
|05 SSO HTTPS | Logic identik; deny anonim lulus; staging HTTPS/proxy/cookie/expiry belum terbukti | BLOCKED |
|06 Degradasi Moodle | Regresi adapter lulus; tidak mematikan Moodle aktif | BLOCKED staging fault window |
|07 Monitoring/alert | Target UP, heartbeat worker sehat; receiver/retensi/on-call belum ada | BLOCKED delivery/ack |
|08 Rollback | Snapshot/digest/source+image offline; baseline startup terdahulu tersedia; belum drill staging/data | BLOCKED |
|09 Review akses | Policy tidak berubah; middleware regresi lulus, bukan review inventaris akses | BELUM DIVERIFIKASI sign-off owner |
|10 Kompatibilitas Moodle |5.2.2/plugin0.4.8 alpha; gradebook advisory/patch review belum ditutup | FAIL review peluncuran |
| Protected CI | Tidak ada Git/commit atau signed CI attestation | BLOCKED_CI_WITHOUT_APPROVAL |

| Keputusan | Tindakan berikut / owner yang harus ditunjuk manusia | Status |
|---|---|---|
| D-012-01 Proteksi/CI | Repository owner mengizinkan Git/review/CI exact commit terpisah | BLOCKED_CI_WITHOUT_APPROVAL |
| D-012-02 Target rilis | Release owner menetapkan host/domain HTTPS/akses/window; deployment tetap perlu izin | BLOCKED |
| D-012-03 Secret custody | Security/IAM memilih secret manager, key custody dan rencana rotasi melalui kanal aman | BLOCKED |
| D-012-04 RPO/RTO | Bisnis/DBA menyetujui target restore terisolasi dan checkpoint lintas data | BLOCKED |
| D-012-05 Checksum |38 strict cocok lokal; tujuan staging/produksi belum ada | PASS lokal; BELUM DIVERIFIKASI tujuan |
| D-012-06 Risiko keamanan | Security review/remediasi infra, provenance signed; tidak menerima risiko otomatis | FAIL |
| D-012-07 Alert | SRE menetapkan receiver/on-call/retensi dan izin firing→delivery→ack | BLOCKED |
| D-012-08 SLO | Product/SRE menyetujui workload/load window dan abort limit | BLOCKED |
| D-012-09 SSO/fault | IAM/Moodle/QA menyetujui staging HTTPS dan delapan perjalanan | BLOCKED |
| D-012-10 Event publisher | Product/Moodle memutuskan polling/reconciliation existing atau tugas publisher tersendiri | BLOCKED keputusan scope |
| D-012-11 Kompatibilitas | Moodle/security review core5.2.2/plugin0.4.8/PHP8.3.33/PG16.14 dan advisory gradebook; Portal PG15.15 | FAIL review peluncuran |
| D-012-12 Go-live | Release owner menutup gerbang dan memberi approval produksi eksplisit | BLOCKED; PRODUCTION HOLD |

## Artefak, recovery dan langkah berikut

Checkpoint baru memuat release/, candidate-source.zip, candidate-app-images.tar,
files.sha256.json, scope.patch, changed-images.json, compose.pinned.yml,
security-summary.json, security-final/ beserta SBOM, migration-integrity.json,
runtime/HTTP/worker/observability checks, preservation.json dan approval-record.json.
Checksum/index/provenance lokal berada pada artifact-checksums.json,
evidence-index.json, provenance.local.json. Tidak mempunyai commit/signature
protected CI; provenance Docker/local bukan attestation release owner.
Database scanner tidak dibundel ke source ZIP/image archive.

inherited-materials.json mengikat hash artefak baseline yang masih diperlukan,
termasuk kode Moodle tanpa config, plugin, bukti migrasi dan arsip tiga aplikasi
rollback. rollback-worker-images.tar melengkapi dua worker lama. Tidak menyalin
ulang atau menimpa kandidat lama. Image Moodle tidak
mewakili seluruh volume kode/data aktif dan bukan backup recovery lengkap.

compose.rollback.yml mempertahankan bisnis baseline produksi lokal, bukan
pre-medium. Schema identik sehingga tidak membutuhkan down migration.
Namun rollback dependency memulihkan CVE lama: **hanya recovery lokal darurat
dengan keputusan operator; bukan rollback aman untuk produksi**. Tidak melakukan
drill dengan mengaktifkan kembali image rentan. Restore data selalu terpisah.

Pekerjaan aman dalam cakupan izin selesai. Langkah penutupan berikut sudah
siap ditinjau pada [proposal staging/restore](../runbooks/STAGING-RESTORE-PLAN-20261021.md)
dan rencana infrastruktur di atas. Input minimum tetap host/owner/akses staging,
target restore+RPO/RTO, SMTP/alert receiver/on-call, SLO/load/fault window;
pengguna telah menyatakan belum tersedia, sehingga tidak ditanyakan ulang.
Izinkan target upgrade/digest dan backup/rollback secara terpisah, lalu lakukan
staging terisolasi sebelum memutuskan produksi. Tidak ada deployment yang
dianggap diizinkan oleh kelulusan lokal ini.
