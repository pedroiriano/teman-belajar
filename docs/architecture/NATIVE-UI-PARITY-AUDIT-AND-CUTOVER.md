# Audit Paritas Rute Publik & Rencana Pengalihan (Cutover) Native UI — ADR-021

**Tanggal Audit:** 2026-11-24  
**Target Runtime Teruji:** Container Docker lokal `teman-belajar-native-ui-local` (`teman-belajar-native-ui:local`, base `scratch`, user non-root `65532:65532`, `--read-only`, `--cap-drop ALL`, `--security-opt no-new-privileges`, binding loopback `127.0.0.1:3110:3110`) terhubung langsung ke `http://api:8080` pada `teman-belajar-network`.

## 1. Ringkasan Hasil Audit Live (12 Rute Publik + 3 Endpoint Teknis)

Seluruh pemeriksaan dijalankan langsung terhadap container Docker `teman-belajar-native-ui-local` yang membaca data nyata dari `teman-belajar-api-1`:

| Rute Publik | HTTP | TTFB | Ukuran HTML | Canonical & OG | SSR Tanpa JS | WCAG 2.2 AA + Reflow (320/390/1380px) |
|---|---:|---:|---:|---|---|---|
| `/` (Beranda) | 200 | 124 ms | 37.5 KB | PASS (`website`) | PASS | PASS |
| `/news` (Berita) | 200 | 8 ms | 20.0 KB | PASS (`website`) | PASS | PASS |
| `/announcements` (Pengumuman) | 200 | 5 ms | 17.9 KB | PASS (`website`) | PASS | PASS |
| `/knowledge` (Pusat Pengetahuan) | 200 | 8 ms | 20.2 KB | PASS (`website`) | PASS | PASS |
| `/knowledge/uat-bukti-baca-persisten-20261020` | 200 | 18 ms | 23.2 KB | PASS (`article` + Paspor) | PASS | PASS |
| `/help` (Bantuan & FAQ) | 200 | 5 ms | 19.2 KB | PASS (`website`) | PASS | PASS |
| `/media-gallery` (Galeri Media) | 200 | 4 ms | 22.5 KB | PASS (`website` + link no-JS) | PASS | PASS |
| `/search?q=belajar` (Pencarian) | 200 | 44 ms | 19.7 KB | PASS (`website`) | PASS | PASS |
| `/catalog` (Katalog) | 200 | 4 ms | 22.2 KB | PASS (`website`) | PASS | PASS |
| `/training-programs` (Pelatihan Penuh) | 200 | 137 ms | 25.3 KB | PASS (`website`) | PASS | PASS |
| `/learning-paths` (Jalur Belajar) | 200 | 11 ms | 19.3 KB | PASS (`website`) | PASS | PASS |
| `/microlearning` (Pembelajaran Singkat) | 200 | 9 ms | 24.2 KB | PASS (`website`) | PASS | PASS |

**Endpoint Teknis:**
- `GET /healthz` → `200 OK` (`{"status":"ok","service":"teman-belajar-native-ui"}`)
- `GET /robots.txt` → `200 OK` (`Disallow: /admin`, `Sitemap: http://localhost:3100/sitemap.xml`)
- `GET /sitemap.xml` → `200 OK` (daftar rute publik + slug terbit live dari `portal-api`)

## 2. Pemeriksaan Aksesibilitas WCAG 2.2 AA & Degradasi Tanpa JavaScript
- **SSR Tanpa JS (`Emulation.setScriptExecutionDisabled: true`):** seluruh 12 rute merender 1 `<h1>` tunggal, landmark semantik (`<header>`, `<nav aria-label>`, `<main id="main-content">`, `<footer>`), tautan lompat `.skip-link`, dropdown native `<details>/<summary>`, akordeon FAQ native, formulir pencarian native, serta tautan koleksi langsung pada Galeri Media.
- **Gambar & Kontrol:** 0 gambar tanpa atribut `alt`, 0 gambar rusak (`naturalWidth === 0`), 0 tombol/tautan tanpa nama aksesibel.
- **Reflow 320px / 390px / 1380px:** 0 *horizontal overflow* baik tanpa JS maupun dengan JS aktif.
- **Kontras Warna (ADR-021):** pasangan teks minimum 5,43:1 (Terang) dan 6,80:1 (Gelap) melampaui ambang WCAG 2.2 AA (4,5:1).

## 3. Rencana Pengalihan Bertahap (*Cutover* & *Rollback*)
Sesuai **ADR-021** dan **Rule 2A (`AGENTS.md`)**:
1. **Gelombang Cutover Publik Anonim (Siap Staging Ingress):**
   - Kelompok rute publik read-only (`/`, `/news`, `/news/*`, `/announcements`, `/announcements/*`, `/knowledge`, `/knowledge/*`, `/help`, `/media-gallery`, `/search`, `/catalog`, `/training-programs`, `/training-programs/*`, `/learning-paths`, `/learning-paths/*`, `/microlearning`, `/microlearning/*`, `/robots.txt`, `/sitemap.xml`) diarahkan ke `teman-belajar-native-ui` pada lapisan reverse proxy / ingress terversi.
   - Header `X-Robots-Tag: noindex, nofollow` dilepas hanya saat cutover resmi ke origin produksi (di lingkungan lokal/pratinjau tetap dipertahankan untuk mencegah indeksasi ganda).
2. **Rute Berakun & Identitas (Tetap di `teman-belajar-web` / `localhost:3100`):**
   - `/api/auth/*`, `/sso/*`, `/my-learning`, `/profile`, `/profile/transcript`, `/dashboard`, `/notifications`, `/webinars/*`, `/media-gallery/{slug}`, dan seluruh alur Keycloak SSO/Account Management **tetap dilayani `teman-belajar-web-1`** tanpa menyentuh batas IAM (Rule 2A).
3. **Prosedur Rollback Instan (< 30 detik):**
   - Kembalikan pemetaan rute ingress/reverse proxy ke upstream `web:3000` (`teman-belajar-web-1`). Tidak ada perubahan skema basis data maupun perubahan sesi pengguna yang perlu di-rollback.

## 4. Kepatuhan Tata Kelola Docker Lokal (Rule 3A)
- 19 service kanonis di `infrastructure/docker/docker-compose.yml` tidak ditambah atau diubah (`scripts/verify-agent-governance.ps1` **PASS**).
- Container `teman-belajar-native-ui-local` berjalan terisolasi dengan root filesystem read-only, non-root `65532:65532`, `--cap-drop ALL`, dan hanya dipublikasikan pada loopback `127.0.0.1:3110:3110`.
