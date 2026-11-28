# ADR-022: Knowledge Passport (PerBRIN 2/2024 & UU KIP) dan KIP/PDP Pre-Publish Shield (Gelombang 1)

**Status:** Accepted  
**Tanggal:** 2026-11-24  
**Rujukan:** `docs/architecture/BLUEPRINT-KMS-LMS-LXP-PEMERINTAH-DIGITAL.md` (Gelombang 1)

## Konteks

Untuk mendukung transformasi **Teman Belajar** sebagai ekosistem KMS/LMS/LXP Pemerintah Digital yang selaras dengan:
- **Peraturan BRIN No. 2 Tahun 2024** tentang Pedoman Penerapan Manajemen Pengetahuan SPBE (klasifikasi pengetahuan *tacit* vs *eksplisit*, domain SPBE, pemilik unit/walidata, dan siklus pemeliharaan berkala),
- **UU No. 14 Tahun 2008** tentang Keterbukaan Informasi Publik (klasifikasi Informasi Publik, Internal Instansi, dan Dikecualikan/Terbatas), serta
- **UU No. 27 Tahun 2022** tentang Pelindungan Data Pribadi (pencegahan kebocoran data pribadi pada publikasi terbuka),

diperlukan mekanisme terstruktur pada layanan modular monolith `teman-belajar-api` tanpa menambah microservice baru, tanpa mengubah batas identitas Keycloak (Rule 2A), dan tanpa ketergantungan AI eksternal.

## Keputusan

1. **Tabel `knowledge_passports` (Migrasi Forward-Only `040`):**
   - Berelasi `1:1` dengan `knowledge_articles` (`article_id` sebagai PK + FK `ON DELETE CASCADE`).
   - Menyimpan `knowledge_kind` (`explicit` | `tacit`), `spbe_domain`, `owner_opd_code`, `owner_opd_name`, `kip_classification` (`public` | `internal` | `restricted`), `validity_status` (`active` | `review_due` | `superseded`), `review_cycle_months` (`6` | `12` | `24`), `review_due_at`, `tldr_summary`, `tldr_points` (`JSONB`), `last_verified_at`, dan metadata audit.
   - Artikel lama yang belum memiliki baris paspor tetap berfungsi penuh dengan nilai bawaan aman (`explicit`, `public`, `active`, siklus 12 bulan).
   - Artikel dengan `kip_classification` bernilai `internal` atau `restricted` dilarang tampil pada endpoint anonim publik `GET /api/v1/knowledge` dan `GET /api/v1/knowledge/{slug}`.

2. **KIP & PDP Pre-Publish Shield (`internal/domain/knowledge/passport.go`):**
   - Pemindai deterministik sisi server (Go stdlib regex + heuristik validasi) untuk mendeteksi:
     - **NIK (16 digit)** dan **NIP (18 digit)**,
     - **Nomor Rekening Bank** dalam konteks perbankan,
     - **Nomor HP/WhatsApp pribadi** dan **alamat email personal** (domain `*.go.id` diizinkan sebagai kontak resmi),
     - **Kata kunci dokumen rahasia/dikecualikan** (*Rahasia*, *Sangat Rahasia*, *Dikecualikan*, *Internal Only*, *Confidential*, *Tidak Untuk Publik*).
   - Tersedia endpoint pratinjau `POST /api/v1/admin/knowledge/compliance-scan` dan penegakan otomatis sisi server saat transisi ke `published`: jika `kip_classification == 'public'` dan terdapat temuan berlevel `block`, transisi ditolak dengan **HTTP 422** (`KIP_PDP_SHIELD_BLOCKED`) beserta rincian temuan tersamarkan.
   - **Privacy-by-Design:** Tabel log `prepublish_compliance_checks` hanya mencatat kategori temuan, jumlah, cuplikan tersamarkan (*masked*), keputusan, dan aktor — **tidak pernah menyimpan data pribadi mentah**.

3. **Alur Penulisan & Peninjauan Nyaman (*Wizard 3-Langkah* & *Work Inbox*):**
   - Workspace penulisan KMS di Admin Web menyediakan panduan 3 langkah (*Identitas & Template* → *Naskah & Ringkasan 30 Detik* → *Paspor, KIP/PDP Shield & SEO*) beserta template siap pakai (*SOP*, *Praktik Baik Tacit*, *Ringkasan Regulasi*, *FAQ Layanan*).
   - Antrean Peninjauan Admin menyediakan tab *Work Inbox* berorientasi aksi cepat (*Menunggu Tindakan*, *Siap Terbit*, *Perlu Revisi*).
   - Portal Web (`apps/portal-web`) dan Native UI Preview (`ADR-021`) menampilkan data **Kartu Ringkas 30 Detik** dan **Paspor Pengetahuan** nyata dari API Publik.

## Konsekuensi

- **Positif:** Kepatuhan dasar PerBRIN 2/2024, UU KIP, dan UU PDP ditegakkan langsung di level domain Go secara deterministik, cepat (< 1 ms per pemindaian), dan terekam pada jejak audit tanpa risiko kebocoran PII ke log maupun layanan eksternal.
- **Risiko & Mitigasi:** Deteksi pola angka dapat memicu *false positive* bila terlalu longgar; dimitigasi dengan validasi struktur tanggal/kode wilayah pada NIK/NIP dan penanda konteks pada nomor rekening, serta opsi mengubah klasifikasi ke `internal` bagi konten kedinasan non-publik.
