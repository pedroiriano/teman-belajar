# Pembaruan teknologi Teman Belajar

**23 November 2026 · Source aplikasi diperbarui. Kandidat tersedia di Docker lokal. PRODUCTION HOLD.**

Kandidat berasal dari snapshot rc-security-20261021 dengan manifest terverifikasi. Delta aplikasi terbatas pada dependency, adapter Meilisearch dan Dockerfile. Workflow CI menggunakan Node 26.13.1. Migrasi 036 dan source IAM yang masih tertunda berada di luar snapshot.

| Komponen | Target | Bukti lokal |
|---|---|---|
| Go API dan worker | Go 1.27.4, Alpine 3.24.4, gRPC 1.85.0, OpenTelemetry Go 1.47.0, Meilisearch SDK 0.37.0 | Tiga image berhasil dibangun. Regresi Go terarah dan integrasi indeks dengan Meilisearch 1.57.0 lulus. Adapter memakai tanda tangan context yang baru. |
| Publik dan Admin | Next.js 16.4.6, React/DOM 19.3.1, Node 26.13.1 LTS, TypeScript 6.0.3, PostCSS 8.5.33 dan source-map-js 1.2.4 | Build no-cache, lint, typecheck, startup dan HTTP 401 anonim lulus di kedua image. NextAuth 4.24.15 dan Sharp 0.35.5 sudah sesuai versi yang tersedia. |
| Guard dan tooling | ESLint 9.39.5, eslint-config-next 16.4.6, js-yaml 5.5.0 | Guard tema dan fondasi lulus. Parse YAML lulus. ESLint 10.15.0 menimbulkan konflik peer dengan eslint-plugin-react 7.37.5. Versi 9.39.5 diklasifikasikan deprecated oleh registry dan dipakai sebagai transisi. TypeScript 7.0.2 di luar rentang dukungan parser saat ini. |
| PostgreSQL | 19.0 dan opsi patch resmi 15.20 / 16.16 | Dua kali migrator strict pada PostgreSQL 19 sintetis. Seluruh 38 checksum cocok, 034 tercatat, 036 absen. |
| Redis dan Search | Redis 8.10.3-alpine, Meilisearch 1.57.0 | Redis lulus startup AOF dan set/get dalam tmpfs. Meilisearch lulus integrasi dengan SDK baru. Redis 8.12.0 belum memiliki tag Docker resmi yang terverifikasi saat audit. |
| Observability | Prometheus 3.16.0, Grafana 13.3.1, Loki 3.7.10, Tempo 3.1.1, Collector 0.165.0 | Prometheus dan Loki lulus pemeriksaan konfigurasi. Grafana dan Tempo lulus readiness sintetis. Collector lulus validasi setelah exporter log beralih ke OTLP HTTP menuju Loki. Kandidat Tempo mempertahankan retensi satu jam di skema 3.x. Tag Collector 0.165.1 belum terverifikasi di registry yang diperiksa. |
| Moodle | 5.2.5 / PHP 8.3.37 dan 5.3.1 LTS / PHP 8.4.28 | Arsip vendor lolos SHA-256. Kedua image lulus build dan pemeriksaan versi serta ekstensi pgsql, intl, gd dan sodium. QA plugin, restore, upgrade DB, penilaian dan sertifikat belum dilakukan. |

Kelima image aplikasi menunjukkan **0 HIGH/CRITICAL** pada pemindaian offline Trivy 0.76.2 dengan DB CVE 22 November 2026 pukul 19.00 UTC. Audit npm online dan protected CI tidak dijalankan. Guard template memakai opsi tanpa Git. Hasil smoke terbatas pada startup dan perlindungan endpoint anonim.

Kedua kandidat Moodle memiliki **172 HIGH dan 2 CRITICAL per image** setelah deduplikasi kombinasi CVE, package, versi dan severity. Dua entri CRITICAL merujuk CVE yang sama pada package libxml2 dan libxml2-dev. Angka ini bukan jumlah CVE yang unik. Pemindaian tidak menyediakan versi perbaikan untuk kedua entri tersebut. Tindak lanjuti dengan review advisory Debian/vendor dan kandidat runtime PHP yang lebih kecil. Moodle belum lolos gerbang keamanan rilis.

Sumber rilis [Go](https://go.dev/dl/), [Node](https://nodejs.org/dist/index.json), [Next.js](https://registry.npmjs.org/next/latest), [typescript-eslint](https://typescript-eslint.io/users/dependency-versions/), [PostgreSQL](https://www.postgresql.org/support/versioning/), [Redis official image](https://hub.docker.com/_/redis), [Moodle 5.3](https://moodledev.io/general/releases/5.3), [OTLP Loki](https://grafana.com/docs/loki/latest/send-data/otel/) dan [migrasi Tempo](https://grafana.com/docs/tempo/latest/set-up-for-tracing/setup-tempo/migrate-to-3/).

### Aktivasi dan pembaruan yang masih terbuka

- **Runtime lokal.** Semua container proyek berhenti pada pemeriksaan awal. Log migrator existing mencatat 034 ada di ledger tetapi berkas SQL hilang dari image saat itu. Image baru memuat 034 dan lulus uji sintetis. Cocokkan ledger aktual dengan checksum kandidat di salinan terisolasi sebelum menjalankan stack bersama. Pertahankan perlindungan migrasi strict.
- **PostgreSQL dan Moodle persisten.** Siapkan backup terenkripsi per domain dan restore pada target terisolasi. Moodle 5.3 membutuhkan PostgreSQL minimal 17. Validasi plugin, gradebook, progres, sertifikat dan SSO pada salinan terlebih dahulu. Major database membutuhkan prosedur migrasi ke data directory baru dan rollback yang disetujui.
- **Keycloak 26.8.2.** Digest target terverifikasi. Upgrade schema/realm dan integrasi SSO memerlukan izin identitas khusus, backup yang bisa dipulihkan serta pengujian sesi dan MFA antar sistem.
- **MinIO.** Repositori publik berstatus archived. Keputusan storage S3 yang dipelihara perlu mencakup dukungan, migrasi objek/metadata, checksum dan rollback sebelum aktivasi.
- **Host bersama.** Docker Engine 29.9.3, Compose 5.7.0 dan Desktop 4.99.0. Target resmi yang ditemukan adalah Engine 29.10.0, Compose standalone 5.8.0 dan Desktop 4.100.0. Desktop 4.100.0 membundel Compose 5.7.1. Jadwalkan restart host yang tidak mengganggu proyek lain.
- **Frontend lanjutan.** Tailwind 4 mengubah pipeline utility CSS yang dipakai tema. ApexCharts 8 memerlukan peninjauan lisensi dan regresi grafik. Keduanya belum diadopsi. Tinjau lagi TypeScript 7 dan ESLint 10 ketika toolchain mendukungnya. Vite dan Python server tidak termasuk dependency produk. ClamAV dan Nginx merupakan integrasi terpisah.
- **Produksi.** Staging, QA berakun, restore, observability end-to-end, protected CI dan keputusan rilis masih terbuka.

Checkpoint .tmp/technology-upgrade berisi manifest source, digest upstream, kandidat konfigurasi, log build, dan laporan scan. Rujukan [runbook restore dan staging](../runbooks/STAGING-RESTORE-PLAN-20261021.md) dan [blueprint UI native](../architecture/BLUEPRINT-UI-NATIVE-KMS-LMS-LXP.md).
