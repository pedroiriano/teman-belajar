# ADR-023 — Penggantian Penuh Fondasi UI Techwind & Cuba ke Native UI Teman Belajar

- **Status:** Accepted (Disetujui eksplisit oleh Pemilik Proyek — 2026-11-24)
- **Menggantikan (Supersedes):** `ADR-013`, `ADR-018`, `ADR-019`, serta cakupan lapisan presentasi `ADR-002` untuk pengembangan baru dan target akhir runtime Portal & Admin.
- **Melanjutkan:** `ADR-021` (`services/portal-api/internal/presentation/nativeui`)
- **Batas Terkait:** `AGENTS.md` (Section 2A, 3A, 4A, 5, 13), `docs/architecture/NATIVE-UI-PARITY-AUDIT-AND-CUTOVER.md`

---

## 1. Konteks & Keputusan

Pemilik Proyek telah menetapkan **Opsi 3 (Penggantian Total)** agar **Native UI Teman Belajar** (Go `html/template`, CSS native dengan Tema Suasana Pagi/Teduh/Senja, serta modul JavaScript lokal tanpa bundler/npm/CDN) menjadi **satu-satunya fondasi UI resmi** yang menggantikan **Techwind (`apps/portal-web`)** dan **Cuba (`apps/admin-web`)** secara bertahap dan terverifikasi.

### Prinsip Non-Negotiable Native UI
1. **Teknologi Inti:** Go standard library `html/template` + CSS native + ECMAScript Modules lokal yang di-embed ke binary tunggal (`scratch` non-root container).
2. **Keamanan Presentasi:** Strict `Content-Security-Policy` (`default-src 'self'; script-src 'self'; style-src 'self'; ...`) tanpa inline `<script>` maupun inline `style="..."`, validasi sisi server, serta proteksi CSRF (`Sec-Fetch-Site` + token sesi pada mutasi terautentikasi).
3. **Aksesibilitas & Degradasi Anggun:** SSR penuh yang berfungsi tanpa JavaScript untuk navigasi dan bacaan inti, kepatuhan **WCAG 2.2 AA** (rasio kontras ≥ 4,5:1 di mode Terang & Gelap serta seluruh Tema Suasana), dan nol *horizontal overflow* (320px–1440px).
4. **Zero Dead-End:** Seluruh tautan internal lintas modul, menu, footer, dan halaman pemulihan (404) harus lulus uji *BFS internal link crawl* dengan 0 broken link.
5. **Status Techwind & Cuba Selama Transisi:**
   - `apps/portal-web` (Techwind) dan `apps/admin-web` (Cuba) beralih ke status **Legacy / Maintenance-Only During Cutover**.
   - Pengembangan fitur UI baru diarahkan ke **Native UI**.
   - `vendor/ui-templates/techwind/ORIGINAL/` dan `vendor/ui-templates/cuba/ORIGINAL/` tetap disimpan sebagai arsip referensi berlisensi *read-only* (tanpa kode lisensi/invoice di repo).
6. **Batas Identitas & Keamanan (Rule 2A — Tetap Berlaku):**
   - `ADR-023` **tidak otomatis mencabut Rule 2A**.
   - Sebelum mengubah konfigurasi Keycloak, klien OIDC, atau membangun alur sesi autentikasi OIDC/BFF di Native UI (Fase 2), tetap diperlukan otorisasi eksplisit Pemilik Proyek dengan frasa **`OVERRIDE IDENTITY BOUNDARY`**.

---

## 2. Peta Jalan 4 Fase Penggantian Penuh

| Fase | Ruang Lingkup | Status | Prasyarat / Gerbang |
|---|---|---|---|
| **Fase 0 — Pembaruan Tata Kelola** | Penerbitan `ADR-023`, pembaruan `AGENTS.md` (Section 4A & 5), `AI-AGENT-ALIGNMENT.md`, `00-INDEX.md`, dan `ADR-021`. | **SELESAI** | `scripts/verify-agent-governance.ps1` **PASS**. |
| **Fase 1 — Paritas Publik Penuh** | Seluruh rute publik read-only (`/`, `/catalog`, `/training-programs/*`, `/microlearning/*`, `/learning-paths/*`, `/webinars`, `/knowledge/*`, `/categories/*`, `/tags/*`, `/media-gallery/*`, `/news/*`, `/announcements/*`, `/certificates/verify`, `/help`, `/about`, `/privacy`, `/terms`, `/search`, `/sitemap.xml`, `/robots.txt`). | **SELESAI** | 53/53 live crawl zero dead-end, 12/12 audit WCAG/SSR, container Docker Lokal `127.0.0.1:3110` aktif. |
| **Fase 2 — BFF Sesi OIDC & Fitur Berakun Pembelajar** | Autentikasi OIDC (Keycloak) sisi server (PKCE S256, cookie `HttpOnly`/`SameSite=Lax`, CSRF, federated logout), `/my-learning`, `/dashboard`, `/profile`, `/profile/transcript`, `/notifications`, `/webinars`, bookmark, rating, enroll pelatihan, ulasan peserta, dan progres microlearning. | **SELESAI** | Otorisasi `OVERRIDE IDENTITY BOUNDARY` diterima; 5/5 Go tests + E2E live Chrome SSO (login, 8 halaman berakun, bookmark CSRF, federated logout) + 53/53 crawl **PASS**. |
| **Fase 3 — Paritas Penuh Modul Operasional Admin** | Penggantian seluruh modul aktif Cuba (`apps/admin-web`): mode binary `-mode admin` (isolasi cookie `tb_native_admin_*` & alias `/dashboard/*`), Dasbor Eksekutif & Statistik SLA 48 jam, Antrean Peninjauan (Work Inbox & SLA 48 jam + catatan & transisi), Pusat Pengetahuan (Wizard 3-Langkah + Paspor PerBRIN 2/2024 + Pemindai KIP/PDP Pra-Terbit), Berita, Pengumuman, FAQ, Banner, Kategori/Tag (Taksonomi), Galeri Media, Pustaka Media, Pelatihan Penuh, Pendaftaran Peserta (Konfirmasi/Tolak), Moderasi Ulasan, Pembelajaran Singkat, Jalur Belajar, Webinar, Kesehatan Integrasi & SLA (Moodle/Keycloak/DB/Redis/MinIO/Search), Jejak Audit, Pengaturan Platform, dan Peran RBAC. | **SELESAI** | 6/6 Go test suite (termasuk RBAC `403`, CSRF, SLA, Shield & BFS crawl nol dead-end) + 7/7 Chrome CDP E2E langsung (22/22 modul Admin `200 OK`, 0 pelanggaran CSP inline style, Wizard + Shield langsung, logout terfederasi) **PASS**. |
| **Fase 4 — Cutover Final Docker & Pengarsipan Legacy** | Mengalihkan service Compose `admin` (`:3101`) dari Cuba ke binary Native UI (`-mode admin`, `scratch`, `--read-only`, `cap_drop: ALL`, melengkapi `web` `:3100` yang sudah aktif di Native UI sambil menjaga 19 kunci service Compose sesuai Rule 3A), menambahkan dukungan **PWA penuh** (`/manifest.webmanifest` dinamis Portal/Admin, ikon `192×192` & `512×512`, Service Worker aman `/sw.js`), dan memensiunkan runtime legacy Next.js/Techwind/Cuba dari stack Docker aktif. | **SELESAI** | 7/7 Go test suite + `teman-belajar-docker.ps1 verify` (8/8 HTTP 200) + Dual-Origin Chrome CDP E2E (`:3100` & `:3101`, PWA SW aktif, SSO `teman-belajar-admin` login/logout, 0 runtime error) + `verify-agent-governance.ps1` **PASS**. |

---

## 3. Konsekuensi

### Positif
- Eliminasi total beban dependensi npm/Node/Next.js/Tailwind/template pihak ketiga pada runtime produksi Portal dan Admin.
- Waktu respons (TTFB) belasan milidetik, ukuran kontainer `scratch` jauh lebih kecil dan permukaan serangan (*attack surface*) jauh lebih sempit.
- Konsistensi visual penuh antara Portal Publik dan Ruang Kerja Admin (Tema Suasana Pagi/Teduh/Senja, tipografi, ikon SVG, dan aksesibilitas WCAG 2.2 AA).

### Risiko & Mitigasi
- **Risiko regresi sesi/RBAC saat memindahkan autentikasi:** Dimoderasi oleh gerbang eksplisit **`OVERRIDE IDENTITY BOUNDARY`** pada Fase 2 dan mempertahankan satu *writer* per mutasi serta *rollback* instan selama transisi.
- **Risiko hilangnya fitur Admin kompleks (Wizard 3-Langkah, KIP/PDP Shield, SLA, Bulk Action):** Dimoderasi dengan memigrasikan modul Admin per domain (Fase 3) sambil mempertahankan `apps/admin-web` tetap aktif hingga setiap modul terbukti paritas E2E.
