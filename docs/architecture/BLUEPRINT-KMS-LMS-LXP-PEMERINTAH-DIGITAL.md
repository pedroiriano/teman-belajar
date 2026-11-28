# Blueprint Masterpiece: Alur Proses Bisnis KMS / LMS / LXP & Manajemen Pengetahuan Pemerintah Digital — Teman Belajar

**Status:** Usulan Arsitektur Strategis, Proses Bisnis & Fitur Inovasi untuk Ditinjau  
**Target Sistem:** **Teman Belajar** (`teman-belajar-web`, `teman-belajar-admin`, `teman-belajar-api`, `local_temanbelajar`)  
**Keselarasan Arsitektur:** Patuh pada `AGENTS.md`, `ADR-021` (Native UI Zero-Dependency), Modular Monolith Go, Moodle LMS sebagai otoritas pembelajaran formal, dan Keycloak sebagai otoritas identitas.

> [!IMPORTANT]
> Blueprint ini dirancang dengan dua prinsip utama yang berjalan seimbang:
> 1. **Sangat Mudah & Nyaman bagi Pengguna (*Human-First, Zero-Friction*):** ASN, peserta umum, editor, dan pimpinan menyelesaikan tugas dalam 1–3 langkah tanpa kebingungan birokrasi antarmuka.
> 2. **Patuh Regulasi Sejak Desain (*Compliance-by-Design*):** Setiap alur dan struktur data secara otomatis memenuhi standar **Manajemen Pengetahuan Pemerintah Digital / SPBE (Perpres 95/2018 & PerBRIN 2/2024)**, **ASN Corporate University (UU 20/2023 & PerLAN 6/2023)**, **Satu Data Indonesia**, **UU KIP**, dan **UU PDP**.

---

## 1. Landasan Regulasi & Matriks Kepatuhan Pemerintah Digital

Agar **Teman Belajar** tidak sekadar menjadi portal artikel dan pelatihan biasa, melainkan **Aset Strategis Pemerintah Digital** yang siap menghadapi Evaluasi SPBE / Indeks Pemerintah Digital (Pemdi) hingga **Tingkat Kematangan Level 5 (Optimisasi)**, seluruh rancangan mengacu pada kerangka regulasi resmi berikut:

| Regulasi | Mandat Inti | Penerjemahan Nyata di Teman Belajar |
|---|---|---|
| **Perpres No. 95/2018** (SPBE) & **Perpres No. 132/2022** (Arsitektur SPBE) | Manajemen Pengetahuan wajib menjamin keberlangsungan layanan, mencegah *knowledge loss*, dan mendukung pengambilan keputusan lintas instansi. | Taksonomi pengetahuan terpetakan ke 6 Domain Arsitektur SPBE & Perangkat Daerah (OPD), disertai alur bagi-pakai. |
| **Peraturan BRIN No. 2/2024** (Pedoman Manajemen Pengetahuan SPBE, Pasal 11) | 5 siklus elektronik wajib: **Pengumpulan → Pengolahan → Penyimpanan → Penggunaan → Alih Pengetahuan & Teknologi**; pengelolaan **Tacit & Eksplisit**; serta **Metadata Pengetahuan**. | Siklus 5 tahap terotomasi di alur editorial, *Knowledge Passport* (metadata standar), dan modul *Tacit Handover* untuk mutasi/pensiun. |
| **Evaluasi SPBE / Indeks Pemerintah Digital (KemenPANRB)** | Kematangan Level 1–5: terencana (L2), berpedoman & beraplikasi (L3), terpadu seluruh unit & tereviu (L4), tindak lanjut perbaikan berkesinambungan (L5). | **Pemdi Level 5 Evidence Vault**: rekam jejak adopsi per OPD, reviu berkala, dan log perbaikan berkelanjutan siap ekspor. |
| **UU No. 20/2023 (Pasal 49)** & **Peraturan LAN No. 6/2023** (ASN Corpu) | Pengembangan kompetensi terintegrasi dengan pekerjaan (*workplace learning*), kinerja strategis organisasi, dan manajemen talenta. | *Closed-Loop Knowledge-to-Learning*: pencarian masalah kerja di KMS langsung terhubung ke Microlearning, Jalur Belajar, Pelatihan Moodle, dan catatan Jam Pelajaran (JP). |
| **Perpres No. 39/2019** (Satu Data) & **Permen PPN/Bappenas No. 16/2020** (Manajemen Data SPBE) | Standar data, metadata baku, kode referensi, dan interoperabilitas bagi-pakai. | Metadata pengetahuan berstandar, pemilik data (*Walidata/OPD*), dan feed pertukaran pengetahuan terbuka (JSON-LD/DCAT). |
| **UU No. 14/2008** (KIP), **UU No. 27/2022** (PDP), **PerBSSN No. 4/2021** | Pemisahan informasi publik vs dikecualikan, perlindungan data pribadi, dan keamanan informasi. | **KIP & PDP Pre-Publish Shield**: klasifikasi visibilitas 3 tingkat + deteksi otomatis pola PII (NIK/NIP/kontak pribadi) sebelum terbit. |

---

## 2. Arsitektur Pengalaman Terpadu: *The Closed-Loop Knowledge–Learning Flywheel*

Kelemahan umum sistem pemerintahan adalah **KMS, LXP, dan LMS hidup terpisah**: pegawai bingung harus mencari di mana, pelatihan tidak nyambung dengan masalah kerja harian, dan pengetahuan pegawai senior hilang saat mutasi/pensiun.

**Teman Belajar** menyatukan ketiganya dalam **satu putaran hidup yang mulus (*flywheel*)** dengan prinsip **"Satu Pintu, Satu Aksi Berikutnya"**:

```mermaid
flowchart LR
    A["1. Butuh Jawaban di Pekerjaan\n(KMS · Cari Cepat 30 Detik)"] --> B["2. Praktik Terarah\n(LXP · Microlearning & Jalur Belajar)"]
    B --> C["3. Pendalaman & Sertifikasi\n(LMS Moodle · Gelombang, Nilai, Sertifikat)"]
    C --> D["4. Berbagi Praktik Baik\n(Alih Pengetahuan Tacit → Eksplisit)"]
    D --> E["5. Kurasi, Validasi KIP/PDP & Pembaruan\n(Governance Engine & Freshness Guard)"]
    E --> A
    A -. "Pencarian kosong / topik tinggi" .-> F["Radar Kesenjangan Pengetahuan\n→ Usulan Kurikulum Corpu"]
    F -. "Memicu materi baru" .-> B
```

### Tiga Prinsip Kenyamanan Utama (*Masterpiece UX Standard*)
1. **Aturan 3 Klik & 1 Aksi Berikutnya (*Next-Best-Action*):** Di setiap halaman (artikel, microlearning, jalur belajar, kelas, notifikasi, antrean admin), sistem hanya menonjolkan **satu tombol aksi primer** yang paling masuk akal saat itu — beserta prasyaratnya dalam bahasa manusia biasa.
2. **Tanpa Istilah Teknis Birokratis di Layar Utama:** Kode status kanonis tetap dipertahankan di API/audit, tetapi pengguna melihat kalimat ramah dan jujur.
   - *Bukan:* `ENROLLMENT_APPROVED_MOODLE_SYNC_PENDING`
   - *Melainkan:* **Diterima · Akses kelas Moodle sedang disiapkan** *(dengan tombol: Cek Status)*.
3. **Kejujuran Progres & Sumber Data:** Sistem membedakan dengan tegas antara *Markah Tersimpan*, *Bukti Baca KMS*, *Progres Mandiri LXP*, dan *Kelulusan Formal Moodle* agar tidak pernah menyesatkan pegawai maupun auditor.

---

## 3. Alur Proses Bisnis KMS / LMS / LXP yang Lebih Mudah & Nyaman

### 3.1 Alur KMS Masterpiece (5 Siklus PerBRIN 2/2024 Tanpa Friksi)

```mermaid
flowchart TD
    S1["Tahap 1: Pengumpulan Kilat\nWizard 3 Langkah (Tacit / Eksplisit)\nTemplate SOP · Praktik Baik · Lessons Learned"] --> S2["Tahap 2: Pengolahan & Kurasi\nPre-Publish Shield (Cek KIP & PDP)\nDiff Sebelum/Sesudah · 1-Klik Tinjau"]
    S2 -->|Perlu Revisi| S1
    S2 -->|Disetujui| S3["Tahap 3: Penyimpanan Berdaulat\nTaksonomi SPBE + Knowledge Passport\nVersi Otomatis + Jadwal Review Berkala"]
    S3 --> S4["Tahap 4: Penggunaan & Penemuan\nCari Lintas Format · Kartu Ringkas 30 Detik\nFilter OPD · Status Berlaku · Bukti Baca"]
    S4 --> S5["Tahap 5: Alih Pengetahuan & Optimisasi\nTacit Handover Mutasi/Pensiun\nRadar Dampak Regulasi → Pembaruan"]
    S5 -->|Siklus Perbaikan L5| S1
```

#### Perbandingan: Alur Lama vs Alur Masterpiece
| Tahap | Pola Konvensional (Melelahkan) | Alur Masterpiece Teman Belajar (Nyaman & Cepat) |
|---|---|---|
| **Menulis / Menangkap Pengetahuan** | Satu formulir panjang berisi 18–25 kolom; kontributor bingung mulai dari mana. | **Wizard 3 Langkah + Template Pintar**: (1) Pilih niat (*Panduan/SOP*, *Praktik Baik*, *Catatan Masalah & Solusi*, *Kajian*), (2) Tulis dengan kerangka otomatis + *auto-save* server, (3) Konfirmasi *Knowledge Passport* (unit pemilik & kategori otomatis terisi dari profil). |
| **Peninjauan Editorial** | Reviewer membaca ulang seluruh dokumen panjang tanpa tahu apa yang berubah. | **Review Panel Berdampingan**: Menampilkan ringkasan perubahan (*diff*), hasil cek otomatis **KIP & PDP Shield**, serta tombol keputusan kontekstual (*Setujui & Terbitkan Sekarang*, *Jadwalkan*, atau *Kembalikan dengan Catatan Bagian*). |
| **Menemukan Jawaban** | Daftar tautan panjang; pegawai harus membuka 5 artikel untuk menemukan 1 langkah kerja. | **Kartu Ringkas 30 Detik (*TL;DR Action Box*)** di bagian atas artikel: menampilkan *Berlaku untuk siapa*, *Dasar Hukum*, *Langkah Inti*, dan status **Terverifikasi / Berlaku** sebelum teks panjang. |
| **Menjaga Relevansi** | Artikel bertahun-tahun lalu tetap tampil seolah masih berlaku padahal peraturan sudah dicabut. | **Siklus Tinjau Otomatis (`review_due_at`)**: Artikel mendekati batas tinjau otomatis masuk antrean *Perlu Tinjau Ulang* dan memberi lencana transparan ke pembaca. |

---

### 3.2 Alur LXP Masterpiece (*Learning in the Flow of Work*)

1. **Pintu Masuk Berbasis Kebutuhan Kerja (Bukan Hanya Daftar Kursus):**
   - Pada Beranda & Katalog, pengguna dapat memilih berdasarkan **Waktu yang Dimiliki** (*5–10 menit*, *30 menit*, *Program Penuh*), **Topik Tugas**, atau **Peran Jabatan**.
2. **Jalur Belajar Interaktif (*Guided Milestone Path*):**
   - Menampilkan peta langkah vertikal yang jelas: langkah mana yang *Selesai*, *Sedang Berjalan*, atau *Terkunci (beserta prasyarat spesifiknya)*.
   - Setiap langkah yang berasal dari KMS mencatat **Bukti Baca Persisten** tanpa memaksa pengguna keluar dari alur.
   - Bila ada sumber langkah yang diarsipkan admin, bukti historis peserta tetap utuh sambil menampilkan penjelasan transparan.
3. **Dari Bacaan Langsung ke Aksi:**
   - Di akhir setiap artikel KMS populer, muncul 1 kartu rekomendasi **"Lanjut Praktik (6 menit)"** menuju Microlearning atau Jalur Belajar yang relevan.
4. **Webinar Terintegrasi Siklus Penuh:**
   - Pendaftaran 1 klik → Pengingat otomatis (WIB konsisten) → Presensi → Otomatis beralih menjadi **Rekaman & Materi Rujukan** beserta notifikasi siaran ke pendaftar saat rekaman tersedia.

---

### 3.3 Alur LMS Masterpiece (Integrasi Moodle Tanpa Terasa Pindah Sistem)

```mermaid
sequenceDiagram
    actor ASN as Pegawai / Peserta
    participant Portal as Teman Belajar (Portal & API)
    participant Moodle as Moodle LMS (Otoritas Formal)

    ASN->>Portal: 1. Pilih Program & Cek Gelombang (Kuota & Jadwal WIB)
    Portal->>Portal: 2. Reservasi Kursi Atomik (Anti-Overbooking & Anti-Duplikat)
    Portal-->>ASN: Status: Menunggu Persetujuan / Diterima
    Portal->>Moodle: 3. Sinkronisasi Enrol Idempoten (Adapter + Retry)
    Moodle-->>Portal: Konfirmasi Akses Kelas Aktif
    Portal-->>ASN: Notifikasi 1-Klik: "Masuk Kelas Sekarang"
    ASN->>Moodle: 4. Masuk via Keycloak SSO (Konteks Balik Terjaga)
    Moodle->>Moodle: 5. Aktivitas, Kuis, Presensi, Penilaian & Kelulusan Resmi
    Moodle-->>Portal: 6. Event Progres, Nilai & Sertifikat Terbit
    Portal-->>ASN: 7. Koleksi Saya: Transkrip, JP Corpu, Unduh PDF & QR Verifikasi
```

**Kenyamanan Kunci bagi Peserta & Admin LMS:**
- **Transparansi Kuota & Jadwal WIB:** Pilihan gelombang langsung menampilkan sisa kursi (*misal: 6 dari 30 kursi tersisa*), status pendaftaran, dan tanggal yang 100% seragam antara Portal dan Admin.
- **Anti-Cemas saat Transisi Moodle:** Sebelum membuka Moodle, peserta melihat konteks jelas (*"Anda masuk ke kelas formal Moodle; nilai & kelulusan akan otomatis kembali ke Koleksi Saya"*), dan di tema Moodle tersedia tombol balik 1-klik ke **Koleksi Saya**.
- **Anti-Salah Paham Kelulusan:** Jika aktivitas sudah `100%` tetapi kelulusan/nilai akhir Moodle belum ditetapkan, sistem menampilkan status jujur: **"Aktivitas 100% · Menunggu penetapan kelulusan Moodle"** beserta tautan lihat syarat.

---

### 3.4 Alur Kerja Admin & Pengelola (*Action-First Command Center*)

Alih-alih memaksa Admin/Editor/Reviewer/Walidata membuka 10 menu satu per satu untuk mencari pekerjaan:
- **Dasbor Berbasis Tindakan (*Work Inbox*):** Mengelompokkan pekerjaan menjadi 3 tab tegas:
  1. **Perlu Ditangani Sekarang** *(antrean review, permintaan perubahan konten, draf regulasi terdampak, pendaftaran butuh persetujuan, sinkronisasi Moodle gagal)*.
  2. **Terjadwal & Berjalan** *(jadwal publikasi, gelombang aktif, webinar mendatang)*.
  3. **Tinjau Ulang & Evaluasi** *(artikel melewati masa `review_due_at`, topik pencarian tanpa hasil)*.
- **Aksi Massal Aman (*Safe Bulk Ops*):** Menampilkan ringkasan dampak sebelum eksekusi, laporan berhasil/gagal **per baris**, dan tombol *Coba Ulang Khusus yang Gagal*.
- **Deep-Link Presisi:** Klik notifikasi apa pun langsung membuka objek, tab, atau baris spesifik yang memerlukan tindakan.

---

## 4. Delapan Fitur Unik & Strategis Manajemen Pengetahuan Pemerintah Digital

Fitur-fitur di bawah ini dirancang khusus menjawab kebutuhan **data, informasi, tata kelola, dan kepatuhan regulasi Pemerintah Digital Indonesia**, namun dikemas dalam antarmuka yang ringan, menarik, dan mudah dipakai sehari-hari:

### Fitur 1 — *Knowledge Passport* (Metadata Baku PerBRIN 2/2024 & Satu Data)
Setiap aset pengetahuan memiliki panel paspor ringkas dan terstandar yang dapat dilihat cepat oleh pembaca maupun diekspor untuk audit:
- **Jenis Pengetahuan:** `Tacit (Pengalaman/Praktik Baik)` vs `Eksplisit (SOP/Regulasi/Manual/Kajian)`.
- **Domain Arsitektur SPBE:** *Proses Bisnis · Data & Informasi · Aplikasi · Infrastruktur · Keamanan · Layanan Digital*.
- **Walidata / OPD Pemilik:** Unit kerja penanggung jawab isi & pembaruan.
- **Klasifikasi Keterbukaan (UU KIP):**
  - 🟢 **Informasi Publik (Terbuka)** — dapat diindeks mesin pencari & dibagi-pakai eksternal.
  - 🔵 **Internal Instansi (ASN Login)** — hanya dapat diakses akun terautentikasi Keycloak.
  - 🟣 **Terbatas Unit Kerja / Peran** — dibatasi sesuai peran/OPD tertentu.
- **Status Keberlakuan & Siklus Tinjau:** `Berlaku` · `Perlu Tinjau` · `Diperbarui oleh Versi Baru` · `Dicabut/Arsip Historis`.
- **Kemudahan UX:** 70% kolom paspor terisi otomatis (*smart defaults*) dari profil OPD kontributor dan hierarki topik yang dipilih.

### Fitur 2 — *Tacit Handover Kit* (Brankas Alih Pengetahuan Mutasi & Pensiun)
Menjawab mandat langsung **Pasal 11 PerBRIN 2/2024 (Alih Pengetahuan dan Teknologi)** untuk mencegah hilangnya memori institusi (*institutional memory loss*) saat ASN senior pensiun, promosi, atau mutasi:
- **Kartu Panduan Wawancara Mandiri (*Guided Story Cards*):** 5 pertanyaan terstruktur yang santai dan mudah diisi (bahkan bisa dalam bentuk ringkasan teks atau rekaman video singkat bertranskrip):
  1. *Pekerjaan rutin kritis & tenggat tahunan pada jabatan ini*
  2. *3 kendala tersulit yang pernah terjadi & cara menyelesaikannya*
  3. *Peta pemangku kepentingan & alur koordinasi lintas OPD*
  4. *Daftar dokumen, aplikasi, dan SOP rujukan utama*
  5. *Pesan perbaikan untuk pejabat/staf penerus*
- **Output Otomatis:** Setelah dikurasi, sistem otomatis merakitnya menjadi **"Paket Onboarding Jabatan"** yang dapat langsung ditugaskan ke pegawai pengganti sebagai bagian dari Jalur Belajar awal!

### Fitur 3 — *Regulatory Freshness & Sunset Guard* (Radar Dampak Regulasi)
Di lingkungan pemerintah, satu Peraturan Menteri/Perda baru dapat membuat puluhan SOP dan artikel lama menjadi tidak berlaku.
- **Penautan Dasar Hukum:** Setiap artikel KMS, FAQ, dan program pelatihan dapat ditautkan ke entitas **Referensi Regulasi** (misal: *Perwal No. X Tahun 2025*).
- **Pemicu Dampak 1-Klik:** Ketika Admin/Bagian Hukum memperbarui status sebuah regulasi menjadi *Diubah* atau *Dicabut*, sistem secara otomatis:
  1. Menampilkan **pita peringatan informatif** di atas seluruh artikel/materi terdampak (*"Dasar hukum artikel ini telah diperbarui — sedang dalam peninjauan ulang"*).
  2. Mengirim tugas terstruktur ke **Work Inbox** Walidata/OPD pemilik artikel tersebut.
- **Siklus Tinjau Berkala (`review_due_at`):** Pengingat otomatis 30 hari sebelum batas tinjau (6/12/24 bulan) dengan tombol cepat **"Konfirmasi Masih Relevan (+12 Bulan)"** atau **"Buat Versi Pembaruan"**.

### Fitur 4 — *KIP & PDP Pre-Publish Shield* (Perisai Privasi & Keterbukaan Sebelum Terbit)
Melindungi instansi dari risiko pelanggaran **UU No. 27/2022 (PDP)** dan **UU No. 14/2008 (KIP)** sebelum konten tayang ke publik:
- **Pemindai Pra-Publikasi Otomatis (Server-Side Go, Zero External AI Dependency):** Saat kontributor/reviewer menekan *Ajukan* atau *Terbitkan* pada konten berklasifikasi **Publik**, backend memindai pola sensitif pada teks dan metadata berkas:
  - Pola NIK 16 digit, NIP 18 digit, nomor rekening, nomor HP pribadi, alamat email personal, dan kata kunci dokumen terbatas (*"Rahasia"*, *"Dikecualikan"*, *"Internal Only"*).
- **Umpan Balik Ramah & Tegas:** Jika terdeteksi, sistem menyorot lokasi temuan dan memberi 2 pilihan mudah: **Samarkan / Hapus Data Pribadi** atau **Ubah Klasifikasi Menjadi Internal Instansi**. Setiap pengecualian dicatat di *Audit Center*.

### Fitur 5 — *Pemdi Level 5 Evidence Vault* (Dasbor Kematangan & Bukti Evaluasi SPBE/Pemdi Otomatis)
Mengubah aktivitas harian Manajemen Pengetahuan menjadi **bukti evaluasi siap audit** tanpa harus mengumpulkan tangkapan layar secara manual setiap tahun:
- **Peta Kematangan Real-Time (Level 1 → Level 5):**
  - **L2–L3 (Terkelola & Terdefinisi):** Tautan dokumen kebijakan/SOP internal + bukti aplikasi KMS aktif.
  - **L4 (Terpadu & Terukur):** **Heatmap Adopsi Lintas OPD** (berapa % perangkat daerah yang aktif berkontribusi, membaca, dan memanfaatkan KMS/LMS) + laporan evaluasi triwulanan.
  - **L5 (Optimisasi):** **Log Tindak Lanjut Perbaikan Berkesinambungan (*Continuous Improvement Register*)** — menautkan temuan evaluasi/umpan balik pengguna langsung ke perubahan artikel, pembaruan fitur, atau pelatihan baru yang telah diselesaikan!
- **Ekspor Paket Bukti 1-Klik:** Menghasilkan ringkasan terstruktur (CSV/PDF) beserta jejak audit tersanitasi untuk tim penilai internal maupun eksternal.

### Fitur 6 — *Knowledge Gap → Corpu Learning Loop* (Radar Kesenjangan Pengetahuan ke Kurikulum ASN)
Menghubungkan data pencarian nyata pengguna dengan **ASN Corporate University (PerLAN No. 6/2023)**:
- Sistem menganalisis sinyal agregat non-PII secara otomatis:
  1. Topik pencarian dengan hasil kosong (`search.zero_result`) yang berulang.
  2. Artikel KMS dengan rating rendah atau banyak permintaan klarifikasi/perubahan.
  3. Pertanyaan FAQ yang paling sering dibuka.
- Di Admin, sinyal ini tampil sebagai kartu **"Peluang Pengetahuan & Pelatihan Baru"** dengan tombol 1-klik: **"Buat Tugas Artikel KMS"** atau **"Usulkan Microlearning / Program Pelatihan Corpu"**.

### Fitur 7 — *Expert Finder & Komunitas Praktik (CoP) Lintas OPD*
Pengetahuan *tacit* sering kali paling efektif ditransfer lewat interaksi langsung dengan praktisi yang tepat:
- **Direktori Pakar Berbasis Kontribusi (Opt-In & Patuh PDP):** Pegawai yang aktif menulis praktik baik terverifikasi, menjadi narasumber webinar, atau fasilitator kelas dapat tampil (atas persetujuan pribadi) sebagai **Rujukan Topik / Pakar Internal** per bidang keahlian dan OPD.
- **Ruang Klinik / CoP Tematik:** Terhubung langsung ke jadwal Webinar/Klinik Konsultasi dan kumpulan artikel terbaik pada topik tersebut — tanpa menjadi media sosial yang bising atau sulit dimoderasi.

### Fitur 8 — *Open Knowledge Exchange* (Interoperabilitas Bagi-Pakai Antar-Instansi)
Memenuhi prinsip **Satu Data Indonesia** dan **bagi-pakai pengetahuan antar-IPPD (PerBRIN 2/2024)**:
- Untuk aset berklasifikasi **Informasi Publik (Terbuka)** dan berstatus **Terbit**, Portal API menyediakan endpoint katalog metadata terstandar (format **JSON-LD / DCAT-AP & Dublin Core** read-only, rate-limited, tanpa data privat/PII).
- Memungkinkan integrasi bersih dengan **Portal Satu Data Daerah**, **SIMP@N BRIN**, atau portal pengetahuan instansi mitra melalui kontrak API resmi OpenAPI.

---

## 5. Arsitektur Data & Informasi (Modular Monolith Go + PostgreSQL)

Seluruh penambahan tetap menjaga batas arsitektur `AGENTS.md`:
- **Portal DB (`teman-belajar`)** menyimpan metadata pengetahuan, paspor, regulasi rujukan, paket *tacit handover*, log evaluasi L5, dan peta kesenjangan — ditambahkan melalui **migrasi forward-only** (`040+`).
- **Moodle DB** tetap eksklusif untuk formal LMS (kursus, kuis, presensi, nilai, kelulusan, sertifikat) melalui adapter `integration/moodle`.
- **Keycloak** tetap otoritas tunggal identitas & peran (tidak diubah tanpa `OVERRIDE IDENTITY BOUNDARY`).

```mermaid
erDiagram
    KNOWLEDGE_ARTICLE ||--|| KNOWLEDGE_PASSPORT : "memiliki metadata BRIN"
    KNOWLEDGE_PASSPORT }o--|| SPBE_DOMAIN : "diklasifikasikan pada"
    KNOWLEDGE_PASSPORT }o--|| WORK_UNIT_OPD : "dimiliki Walidata"
    KNOWLEDGE_ARTICLE }o--o{ REGULATION_REF : "merujuk dasar hukum"
    KNOWLEDGE_ARTICLE ||--o{ PRIVACY_SCAN_LOG : "lolos KIP/PDP shield"
    TACIT_HANDOVER_KIT }o--|| WORK_UNIT_OPD : "alih tugas jabatan"
    TACIT_HANDOVER_KIT ||--o{ KNOWLEDGE_ARTICLE : "menghasilkan panduan"
    KNOWLEDGE_GAP_SIGNAL ||--o| TRAINING_PROGRAM : "memicu kurikulum Corpu"
    PEMDI_IMPROVEMENT_LOG }o--|| WORK_UNIT_OPD : "bukti kematangan L5"
```

### Ringkasan Entitas Data Baru (Forward-Only Migrations)
| Entitas | Kolom Kunci | Kegunaan Regulasi & UX |
|---|---|---|
| `knowledge_passports` | `article_id`, `knowledge_kind` (`tacit`/`explicit`), `spbe_domain`, `owner_opd_code`, `kip_classification` (`public`/`internal`/`restricted`), `validity_status`, `review_cycle_months`, `review_due_at`, `tldr_summary`, `last_verified_at` | Metadata wajib PerBRIN 2/2024, kartu ringkas 30 detik, klasifikasi UU KIP, dan jadwal tinjau berkala. |
| `regulation_references` & `content_regulations` | `reg_number`, `title`, `year`, `issuer`, `status` (`active`/`amended`/`repealed`), `superseded_by_id` | *Regulatory Freshness & Sunset Guard* — otomatis menandai artikel/kursus terdampak saat aturan berubah. |
| `tacit_handover_kits` | `id`, `role_title`, `opd_code`, `contributor_user_id`, `handover_reason` (`retirement`/`mutation`/`promotion`), `structured_cards_json`, `status`, `published_path_id` | *Tacit Handover Kit* — mencegah *knowledge loss* dan membentuk paket onboarding pengganti. |
| `prepublish_compliance_checks` | `entity_type`, `entity_id`, `version`, `pii_findings_count`, `kip_level`, `decision`, `actor_user_id`, `checked_at` | Bukti audit kepatuhan **KIP & PDP Pre-Publish Shield** (tanpa menyimpan potongan data pribadi mentah di log!). |
| `pemdi_improvement_logs` | `id`, `period`, `source_finding`, `action_taken`, `linked_entity_type`, `linked_entity_id`, `impact_metric`, `verified_by`, `verified_at` | Bukti formal **Tingkat Kematangan Level 5 (Optimisasi)** untuk Evaluasi SPBE / Indeks Pemdi. |
| `knowledge_gap_proposals` | `id`, `topic_cluster`, `zero_search_count`, `target_action` (`kms_article`/`microlearning`/`training`), `status`, `assigned_opd_code` | *Knowledge Gap → Corpu Learning Loop* (PerLAN 6/2023). |

---

## 6. Peta Jalan Implementasi Bertahap (3 Gelombang Pragmatis)

Agar implementasi tetap terukur, aman, dan tidak mengganggu operasional berjalan, penerapan dibagi ke dalam **3 gelombang terkelola** (masing-masing diawali ADR & pembaruan `openapi/openapi.yaml`):

| Gelombang | Fokus Utama | Paket Fitur | Dampak Langsung |
|---|---|---|---|
| **Gelombang 1** *(Fondasi Nyaman & Patuh)* | Kemudahan KMS + Kepatuhan Dasar BRIN, KIP, PDP | 1. **Wizard 3-Langkah & Template KMS** + Kartu Ringkas 30 Detik<br>2. **Knowledge Passport** (Tacit/Eksplisit, Domain SPBE, OPD, KIP, `review_due_at`)<br>3. **KIP & PDP Pre-Publish Shield** (deteksi PII otomatis sebelum terbit)<br>4. **Work Inbox Admin** (*Action-First*) | Pengalaman editor & pembaca naik drastis; instansi langsung aman secara hukum (KIP/PDP) & memenuhi kriteria **SPBE/Pemdi Level 3–4**. |
| **Gelombang 2** *(Sirkulasi Pengetahuan & Corpu)* | Anti-*Knowledge Loss* & Integrasi LXP/LMS Corpu | 1. **Tacit Handover Kit** (Alih Pengetahuan Mutasi/Pensiun → Onboarding Kit)<br>2. **Regulatory Freshness & Sunset Guard** (penautan dasar hukum & peringatan otomatis)<br>3. **Knowledge Gap → Corpu Learning Loop** (`zero_result` → usulan materi/pelatihan)<br>4. **Jembatan Artikel → Microlearning & Rekap JP Corpu** | Memutus silo KMS–LXP–LMS; pengetahuan pegawai senior terselamatkan; pelatihan benar-benar berbasis kebutuhan nyata. |
| **Gelombang 3** *(Optimisasi L5 & Ekosistem Terbuka)* | Kematangan Level 5 & Interoperabilitas | 1. **Pemdi Level 5 Evidence Vault** (Heatmap OPD + *Continuous Improvement Register* + Ekspor Paket Audit)<br>2. **Expert Finder & CoP Hub** (Direktori pakar opt-in per topik & OPD)<br>3. **Open Knowledge Exchange** (Endpoint katalog publik JSON-LD/DCAT-AP untuk Satu Data & SIMP@N BRIN) | Instansi siap meraih **Tingkat Kematangan Level 5 (Optimisasi)** dan menjadi percontohan ekosistem Pemerintah Digital lintas instansi. |

---

## 7. Indikator Keberhasilan (KPI) & Target Penerimaan

| Dimensi | Indikator Kunci | Target |
|---|---|---|
| **Kemudahan Pengguna (UX)** | Waktu rata-rata menemukan jawaban di KMS (*Time-to-Answer*) | **≤ 30 detik** (didukung Pencarian Terpadu + Kartu Ringkas) |
| **Kemudahan Kontributor** | Waktu pembuatan draf artikel terstruktur hingga ajukan review | **≤ 8 menit** dengan Wizard 3-Langkah & Smart Defaults |
| **Kepatuhan & Kesegaran Data** | Artikel publik lolos *KIP & PDP Shield* tanpa kebocoran PII | **100%** (wajib *gate* server-side) |
| **Kesegaran Pengetahuan** | Persentase artikel aktif yang masih dalam masa tinjau (`review_due_at`) | **≥ 90%** terverifikasi berkala |
| **Adopsi Lintas Unit (L4)** | Persentase Perangkat Daerah (OPD) aktif berkontribusi/memanfaatkan KMS | **100% OPD** tercatat di Heatmap Adopsi |
| **Kematangan Evaluasi (L5)** | Siklus reviu → tindak lanjut perbaikan terdokumentasi di *Evidence Vault* | **≥ 1 siklus perbaikan terverifikasi per triwulan** |
| **Integrasi Corpu (LMS/LXP)** | Rasio peserta menyelesaikan jalur/pelatihan & menerima sertifikat tanpa tiket kendala akses | **≥ 95% *zero-friction* SSO & sinkronisasi** |

---

## 8. Blueprint Ekspansi Kapabilitas Pengalaman Pelatihan, Seleksi & Kecerdasan (Pembaruan 2026-11-27)

Seluruh 15 kebutuhan kapabilitas operasional pelatihan modern telah diaudit terhadap kondisi aktual **Teman Belajar** (Native UI + Modular Monolith Go + Moodle LMS + Meilisearch + Redis + PostgreSQL). Seluruh fitur yang masih *Belum Ada* maupun *Ada Sebagian* **sepenuhnya memungkinkan** untuk dibangun dan disempurnakan tanpa melanggar konstitusi `AGENTS.md`:
- **Batas Identitas (`AGENTS.md §2A`):** Tetap utuh — Keycloak/SSO/RBAC/Account Management tidak disentuh.
- **Batas Moodle (`AGENTS.md §2 & §9`):** Moodle tetap menjadi otoritas pembelajaran formal (tes substansi berbasis kuis Moodle, *Activity Completion*, H5P, nilai, dan sertifikat resmi) melalui adapter `integration/moodle`, tanpa modifikasi core atau kueri langsung ke `mdl_*`.
- **Batas UI (`ADR-023`):** Seluruh antarmuka dibangun pada **Teman Belajar Native UI** dengan *strict CSP*, *zero CDN*, aksesibilitas WCAG 2.2 AA, dan fungsionalitas SSR tanpa JS.
- **Batas Data (`AGENTS.md §6`):** Seluruh entitas baru menggunakan migrasi *forward-only* PostgreSQL (`042+`) dan perubahan kontrak di `openapi/openapi.yaml`.

### 8.1 Baseline Terpenuhi vs Cakupan Ekspansi (15 Kapabilitas)

| No | Kapabilitas | Status Baseline | Target Fase | Kepemilikan / Batas Arsitektur |
|---:|---|---|---|---|
| 10 | **Validasi Sertifikat Publik** (`/certificates/verify`) | **Sudah Ada Penuh** | Baseline Aktif | Portal Verify + Moodle Cert |
| 11 | **Pencatatan Akumulasi Jam Pelajaran (JP)** (`/profile/jp`, `/admin/jp`) | **Sudah Ada Penuh** | Baseline Aktif | Portal JP Ledger (`041`) |
| 1 | **Hover Menu Navigasi Desktop** (tetap aksesibel keyboard/touch) | Belum Ada | **Fase A** | Native UI CSS/ESM (`shell.html`) |
| 4 | **Wishlist Pelatihan** (`training_program` di Koleksi Saya) | Ada Sebagian | **Fase A** | `domain/engagement` + Native UI |
| 6 | **Pelatihan Paling Diminati / Populer** (Beranda & Katalog) | Ada Sebagian | **Fase A** | `domain/engagement` + `analytics` + Home |
| 7 | **Widget Kalender Event / Pelatihan di Beranda** | Ada Sebagian | **Fase A** | `events` service + `home.html` |
| 12 | **Integrasi Sertifikat ke LinkedIn** (*Add to Profile* & *Share*) | Belum Ada | **Fase A** | Native UI (`transcript.html`, `verify.html`) — zero OAuth |
| 2 | **Pencarian Beranda Lintas Akademi, Pelatihan & Penyelenggara** | Ada Sebagian | **Fase B** | `domain/training` + Meilisearch `search-worker` |
| 3a | **Filter Pelatihan Lengkap** *(Akademi, Nama, Penyelenggara, Tahun, Lokasi, Metode Online/Offline/Hybrid, Status Buka/Tutup)* | Ada Sebagian | **Fase B** | Migrasi `042` + `domain/training` + `/training-programs` + Admin |
| 3b | **Learning Path Berjenjang & Learning Journey (Gabungan Path) + Warning `"Belum Memenuhi Syarat"`** | Ada Sebagian | **Fase B** | Migrasi `043` + `domain/learningpath` + Guard Pendaftaran |
| 5 | **Alur Seleksi Lengkap** *(Batch, Unggah & Verifikasi Berkas, Tes Substansi, Kuota, Booking Waiting List)* | Ada Sebagian | **Fase C** | Migrasi `044` + `domain/enrollment` + Media Allowlist + Moodle Quiz Adapter |
| 9 | **Anti-Skip Materi & Video** *(Watch-Time Verification + Lock Forward-Seek + Moodle Completion/H5P)* | Belum Ada | **Fase C** | Migrasi `045` + Native UI Player Guard + Runbook/Template Moodle |
| 13 | **Survei Digital Pascapelatihan & Feedback ke Mentor** | Ada Sebagian | **Fase C** | Migrasi `046` + `domain/survey` & `domain/mentor` |
| 14 | **Riwayat & Rekap Lengkap Feedback ke Mentor (Admin & Profil Mentor)** | Ada Sebagian | **Fase C** | Migrasi `046` + `/admin/mentors` & `/admin/surveys` |
| 8 | **AI Chatbot Asisten Belajar (RAG: Pencarian, Syarat hingga Tanya Materi)** | Belum Ada | **Fase D** | **Wajib ADR-024** + AI Gateway/RAG + Guard KIP/PDP |

---

### 8.2 Rancangan Data & Entitas Baru (Forward-Only Migrations `042–046`)

```mermaid
erDiagram
    TRAINING_ACADEMY ||--o{ TRAINING_PROGRAM : "mengelompokkan"
    TRAINING_PROGRAM ||--o{ TRAINING_COHORT : "memiliki batch"
    LEARNING_JOURNEY ||--o{ LEARNING_JOURNEY_PATH : "menggabungkan"
    LEARNING_JOURNEY_PATH }o--|| LEARNING_PATH : "merujuk"
    TRAINING_COHORT ||--o{ ENROLLMENT_APPLICATION : "pendaftaran & seleksi"
    ENROLLMENT_APPLICATION ||--o{ ENROLLMENT_DOCUMENT : "verifikasi berkas"
    ENROLLMENT_APPLICATION ||--o| COHORT_WAITLIST : "antrean waiting list"
    MENTOR_PROFILE ||--o{ COHORT_MENTOR : "mengajar pada"
    TRAINING_COHORT ||--o{ COHORT_MENTOR : "diampu oleh"
    POST_TRAINING_SURVEY ||--o{ SURVEY_RESPONSE : "diisi peserta"
    MENTOR_PROFILE ||--o{ MENTOR_FEEDBACK : "menerima evaluasi"
    MICROLEARNING_ITEM ||--o{ MEDIA_WATCH_PROGRESS : "verifikasi anti-skip"
```

| Migrasi | Entitas / Perubahan Skema | Tujuan Fungsional & Keamanan |
|---|---|---|
| **`042_training_catalog_facets.sql`** | Tabel `training_academies`; tambahan kolom pada `training_programs` (`academy_id`, `organizer_name`, `program_year`, `location_name`, `delivery_mode` CHECK `online`/`offline`/`hybrid`, `prerequisite_program_ids`) serta indeks komposit untuk filter katalog & Meilisearch. | Mendukung pencarian & filter penuh di Beranda & Katalog (`#2`, `#3a`) + prasyarat lintas program. |
| **`043_learning_journeys.sql`** | Tabel `learning_journeys`, `learning_journey_paths` (urutan berjenjang & `prerequisite_path_ids`), `learning_journey_progress`. | Menggabungkan beberapa Learning Path menjadi Learning Journey berjenjang dengan indikator & blokir `"Belum Memenuhi Syarat"` (`#3b`). |
| **`044_selection_workflow_and_waitlist.sql`** | Perluasan status pendaftaran (`draft` → `document_review` → `substance_test` → `waitlisted` → `confirmed` / `rejected`); tabel `enrollment_documents` (terhubung ke Media Asset allowlist + magic-byte sniff), `enrollment_selection_steps` (skor tes substansi dari Moodle/manual), dan `cohort_waitlist` (urutan FIFO + auto-offer/booking saat kursi kosong). | Alur seleksi terstruktur & transparan anti-*overbooking* (`#5`). |
| **`045_media_watch_anti_skip.sql`** | Tabel `media_watch_progress` (`user_id`, `target_type`, `target_id`, `max_verified_second`, `duration_seconds`, `verified_ratio`, `completed_at`, `heartbeat_nonce`) untuk verifikasi durasi tonton server-side. | Mencegah *skip* materi/video pada Microlearning & Video Hub (`#9`), berdampingan dengan *Activity Completion*/H5P Moodle. |
| **`046_post_training_survey_and_mentors.sql`** | Tabel `mentors`, `cohort_mentors`, `survey_templates` (instrumen multi-aspek: materi, penyelenggaraan, fasilitas, manfaat), `survey_responses`, dan `mentor_feedbacks` (terikat ke peserta lulus/terdaftar, anti-duplikat). | Survei pascapelatihan digital & seluruh riwayat/rekap feedback per mentor (`#13`, `#14`). |

---

### 8.3 Fase Pengembangan Terstruktur (4 Fase — Fase A s.d. Fase D)

#### Fase A — *Quick Wins* UX Beranda, Wishlist, Populer & Integrasi LinkedIn
- **Cakupan:** Poin `#1` (Hover Menu), `#4` (Wishlist Pelatihan), `#6` (Pelatihan Paling Diminati/Populer), `#7` (Widget Kalender Event/Pelatihan di Beranda), dan `#12` (Integrasi Sertifikat ke LinkedIn).
- **Rincian Implementasi:**
  1. **Hover Menu Aksesibel:** Perilaku buka-tutup saat pointer hover pada layar desktop (`@media (hover: hover)`) dengan *hover-intent delay* ringan, tetap 100% bisa dioperasikan via klik, *touch*, `Enter`/`Space`, dan `Escape` (WCAG 2.2 AA).
  2. **Wishlist Pelatihan:** Menambah target `training_program` pada `domain/engagement` (bookmark), tombol *"Simpan ke Wishlist"* pada kartu & detail pelatihan, serta tab filter *Wishlist Pelatihan* di **Koleksi Saya**.
  3. **Pelatihan Paling Diminati / Populer:** Query agregat jumlah pendaftar + rating + editorial pin (di-cache di Redis) yang tampil sebagai seksi unggulan di Beranda (`home.html`) dan opsi urutkan *"Paling Diminati"* di Katalog.
  4. **Widget Kalender Event di Beranda:** Menampilkan mini-kalender / daftar 5 agenda terdekat (gelombang pelatihan buka, webinar, pengumuman penting) dengan zona waktu WIB, tombol `.ics`, dan tautan *"Lihat Kalender Lengkap → `/events`"*.
  5. **Integrasi LinkedIn Sertifikat:** Tombol **"Tambahkan ke Profil LinkedIn"** (`https://www.linkedin.com/profile/add?startTask=CERTIFICATION_NAME&name=...&organizationName=...&issueYear=...&issueMonth=...&certUrl=...&certId=...`) dan **"Bagikan ke LinkedIn"** pada kartu sertifikat di `/profile/transcript` & `/certificates/verify` — tanpa butuh OAuth atau secret eksternal.
- **Migrasi DB:** Tidak ada (atau minimal indeks pendukung).
- **Kriteria Selesai (DoD):** `go test ./internal/presentation/nativeui/...`, CSP strict tetap 100% bersih, zero dead-end link crawl, uji aksesibilitas keyboard & responsif 320px–1440px.

#### Fase B — Katalog Pelatihan Lanjutan, Pencarian Terpadu & Learning Journey Berjenjang
- **Cakupan:** Poin `#2` (Pencarian Akademi/Pelatihan/Penyelenggara di Beranda), `#3a` (7 Dimensi Filter Pelatihan), dan `#3b` (Learning Path Berjenjang + Learning Journey + Peringatan `"Belum Memenuhi Syarat"`).
- **Rincian Implementasi:**
  1. **Taksonomi Akademi & Atribut Pelatihan (`042`):** CRUD **Akademi** di Admin, penambahan field *Akademi*, *Penyelenggara*, *Tahun*, *Lokasi*, *Metode (`Online` / `Offline` / `Online & Offline`)*, dan *Program Prasyarat* pada form Program Pelatihan Admin.
  2. **Pencarian Beranda & Filter 7 Dimensi:** Pembaruan payload indeks `search-worker` Meilisearch agar pencarian di Beranda dan `/search` langsung menemukan kecocokan **Akademi**, **Nama Pelatihan**, dan **Penyelenggara**; panel filter multi-dimensi URL-shareable di `/training-programs` termasuk filter dinamis **Status Pendaftaran (`Buka` / `Tutup`)** berdasarkan jadwal gelombang aktif & sisa kuota.
  3. **Learning Journey & Guard Prasyarat (`043`):**
     - Entitas **Learning Journey** (gabungan beberapa *Learning Path* berjenjang) di Admin & halaman publik `/learning-journeys` + `/learning-journeys/{slug}`.
     - Evaluasi prasyarat server-side terhadap riwayat kelulusan peserta. Jika peserta belum menuntaskan tahapan/pelatihan sebelumnya, antarmuka menampilkan lencana peringatan jelas **`"Belum Memenuhi Syarat"`** beserta tautan langsung ke pelatihan prasyarat yang wajib diselesaikan, dan backend menolak pendaftaran/akses loncat tahap secara tegas.
- **Kriteria Selesai (DoD):** Uji integrasi PostgreSQL + Meilisearch reindex, uji *server-side prerequisite enforcement* (anti-bypass HTTP POST), pembaruan `openapi/openapi.yaml`.

#### Fase C — Alur Seleksi Lengkap, Anti-Skip Materi/Video & Survei + Riwayat Feedback Mentor
- **Cakupan:** Poin `#5` (Alur Seleksi: Batch, Berkas, Tes Substansi, Kuota, Waiting List), `#9` (Anti-Skip Materi & Video), `#13` (Survei Digital Pascapelatihan & Feedback Mentor), dan `#14` (Semua Riwayat Feedback Mentor).
- **Rincian Implementasi:**
  1. **Alur Seleksi & Waiting List (`044`):**
     - Konfigurasi per gelombang (*batch*): perlu berkas persyaratan (daftar dokumen wajib), perlu tes substansi (tautan kuis Moodle / input skor seleksi), kuota kursi, dan batas *waiting list*.
     - Peserta mengunggah berkas lewat jalur upload aman (allowlist PDF/JPG/PNG + magic-byte server-side + MinIO private bucket).
     - Reviewer/Admin memverifikasi berkas (*Terima / Minta Perbaikan / Tolak*) dan memverifikasi hasil tes substansi di `/admin/enrollments`.
     - Saat kuota penuh, peserta masuk **Antrean Waiting List** bernomor urut FIFO; jika ada peserta batal/ditolak, sistem otomatis mempromosikan atau mengirim *booking offer* berbatas waktu (*Notification Center*) ke urutan teratas secara atomik dalam transaksi DB.
  2. **Anti-Skip Materi & Video (`045`):**
     - **Sisi Portal Native UI (Microlearning & Video Hub):** Pemutar ES Module melacak *farthest verified timestamp* (mengunci *forward-seeking* melewati bagian yang belum ditonton, mendeteksi *playback rate* ekstrem) dan mengirim *heartbeat* berkala ke endpoint server-side (`POST /api/v1/media-progress/heartbeat`). Penandaan selesai `100%` ditolak server bila rasio tonton terverifikasi `< ambang batas` (mis. `90%`).
     - **Sisi Moodle LMS:** Menyediakan template/panduan konfigurasi resmi *Activity Completion* + *Restrict Access* berurutan serta dukungan modul **H5P Interactive Video** (`prevent skipping forward`) tanpa memodifikasi Moodle core.
  3. **Survei Pascapelatihan & Manajemen Feedback Mentor (`046`):**
     - Master **Mentor / Pengajar** di Admin (`/admin/mentors`) yang dapat ditautkan ke satu atau beberapa gelombang pelatihan.
     - Instrumen **Survei Digital Pascapelatihan** (skala Likert multi-dimensi: materi, fasilitator/mentor, penyelenggaraan, relevansi kerja + komentar terbuka) yang muncul otomatis saat peserta menyelesaikan pelatihan (terintegrasi dengan syarat unduh sertifikat jika diaktifkan per program).
     - **Riwayat & Rekap Feedback Mentor:** Halaman `/admin/mentors/{id}/feedback` menampilkan seluruh riwayat feedback per mentor lintas gelombang/program, rata-rata skor per indikator, tren waktu, filter periode/program, dan ekspor CSV untuk evaluasi pengajar.
- **Kriteria Selesai (DoD):** Uji transaksi konkurensi *waiting list* (anti-race condition), uji keamanan upload berkas (magic-byte & RBAC akses dokumen privat), uji bypass API anti-skip, uji anti-duplikat survei & audit trail Admin.

#### Fase D — AI Learning Assistant Chatbot (Pencarian & Tanya Detail Pelatihan hingga Materi)
- **Cakupan:** Poin `#8` (AI Chatbot).
- **Keputusan Tata Kelola (`ADR-024` — Accepted 2026-11-28):**
  1. **Orkestrator RAG Native + Panel Native UI (Tanpa `AnythingLLM`):** Orkestrasi RAG berada di `services/portal-api/internal/domain/assistant` (Go) dan disajikan melalui panel Native UI (`assets/assistant.mjs`, *strict CSP*, bebas `cap_add: [SYS_ADMIN]`, mendukung *streaming* SSE & integrasi pencarian Beranda).
  2. **Penyimpanan Vektor Terisolasi (`ai-db`):** Kontainer khusus `ai-db` pada proyek Docker `teman-belajar` menggunakan **`pgvector/pgvector:0.8.7-pg19-trixie`** (HNSW vector index, volume `teman-belajar-ai-db-data`) yang disinkronkan otomatis oleh `search-worker` tanpa menyentuh `portal-db` (`postgres:15.15-alpine`).
  3. **Inferensi CPU-Only (`ollama`) & Graceful Fallback:** Kontainer internal `ollama` (**`ollama/ollama:0.40.19`**, `OLLAMA_NUM_PARALLEL=1`, konteks `4096`) dengan model default **`qwen2.5:3b-instruct`** (atau `qwen3:4b`) + embedding **`bge-m3`**, mendukung ganti model instan via `.env` (`TB_AI_CHAT_MODEL=olmo-3:7b-instruct` / `qwen3:8b`), serta otomatis beralih ke *deterministic structured search fallback* bila Ollama/model belum ditarik atau sedang sibuk.
  4. **Kepatuhan UU KIP & UU PDP:** Hanya mengindeks konten `published` berklasifikasi `public`, menerapkan *PII scrubber* server-side (NIK/NIP/telepon/email), *Redis rate-limit & cache*, serta wajib menyertakan sitasi tautan sumber resmi (*citation grounding*).
- **Rincian Implementasi:**
  - Endpoint `POST /api/v1/assistant/chat` (mendukung JSON & SSE *streaming*, rate-limit Redis, log audit non-PII) dan `GET /api/v1/assistant/status`.
  - *Hybrid retrieval pipeline*: menggabungkan fakta *real-time* `portal-db` (syarat, prasyarat Learning Path/Journey, jadwal batch, sisa kuota, JP, mentor) + pencarian BM25 Meilisearch + pencarian vektor `bge-m3` di `ai-db`.
  - Widget panel **Asisten Teman Belajar** di Native UI (dibuka dari bilah pencarian Beranda & tombol sudut aksesibel, *strict CSP*, dapat dikendalikan juga lewat `Platform Configuration`).

---

### 8.4 Matriks Urutan Eksekusi & Kesiapan

| Fase | Estimasi Kompleksitas | Status & Keputusan Manusia | Risiko Regresi |
|---|---|---|---|
| **Fase A** *(Quick Wins UX & LinkedIn)* | Rendah | **SELESAI** (Live & Terverifikasi) | Sangat Rendah |
| **Fase B** *(Filter 7 Dimensi & Learning Journey)* | Menengah | **SELESAI** (Live & Terverifikasi) | Rendah |
| **Fase C** *(Seleksi, Waiting List, Anti-Skip, Survei & Mentor)* | Menengah–Tinggi | **SELESAI** (Live & Terverifikasi) | Terkendali (migrasi forward-only) |
| **Fase D** *(AI Chatbot Native RAG CPU-Only)* | Tinggi (`ai-db` + `ollama` + Hybrid RAG) | **`ADR-024` Disetujui — Siap Eksekusi** | Terkendali via `ai-db` terpisah & *graceful fallback* |
