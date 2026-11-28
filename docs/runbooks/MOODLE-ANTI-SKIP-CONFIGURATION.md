# Runbook Konfigurasi Anti-Skip Materi & Video pada Moodle LMS — Teman Belajar

**Keselarasan Arsitektur:** Patuh pada `AGENTS.md §2 & §9` (tanpa modifikasi Moodle core dan tanpa kueri langsung ke tabel `mdl_*`).

## 1. Lapisan Anti-Skip Terpadu (Portal Native UI + Moodle LMS)

| Lapisan | Materi | Mekanisme Anti-Skip Aktif |
|---|---|---|
| **Portal Native UI** | Video Microlearning & Video Hub (`/microlearning/{slug}`, `/media-gallery/{slug}`) | ES Module lokal (`assets/antiskip.mjs`) mengunci *forward-seeking* melewati posisi tonton terverifikasi, membatasi kecepatan pemutaran maksimal `1,5x`, dan mengirim *heartbeat* berkala ke `POST /api/v1/me/media-progress/heartbeat` (verifikasi *wall-clock* server-side; ambang tuntas minimal **90%**). |
| **Portal Native UI** | Artikel Microlearning | Pengunci durasi baca minimum sebelum tombol *"Tandai selesai (100%)"* aktif. |
| **Moodle LMS** | Kursus Pelatihan Formal, Kuis, SCORM & Video Interaktif | Konfigurasi standar resmi Moodle: **Activity Completion**, **Restrict Access (Berurutan)**, dan **H5P Interactive Video** (`Prevent skipping forward in a video`). |

## 2. Prosedur Konfigurasi Anti-Skip di Kursus Moodle

1. **Aktifkan Pelacakan Penyelesaian (Course Level):**
   - Buka kursus di Moodle → **Settings → Completion tracking → Enable completion tracking = Yes**.
2. **Aktifkan H5P Interactive Video Anti-Skip (Bawaan Moodle Core H5P):**
   - Tambahkan aktivitas **H5P (Content Bank → Interactive Video)**.
   - Pada **Behavioural settings**, centang:
     - `Prevent skipping forward in a video` = **Enabled** (mencegah peserta menyeret *timeline* maju).
     - `Disable image zooming` sesuai kebutuhan.
   - Pada **Activity completion**, pilih `Show activity as complete when conditions are met` → centang `Require view` dan `Require grade / passing grade`.
3. **Kunci Materi Berurutan (*Restrict Access*):**
   - Pada setiap aktivitas tahap N (mis. Kuis Evaluasi atau Modul 2), buka **Restrict access → Add restriction → Activity completion**.
   - Pilih aktivitas tahap N-1 dengan syarat `must be marked complete` agar peserta tidak dapat melompati materi sebelumnya.
4. **Kaitkan dengan Sertifikat Kelulusan (`mod_customcert`):**
   - Atur *Restrict access* pada aktivitas Sertifikat agar mensyaratkan penyelesaian seluruh aktivitas wajib + kelulusan kuis evaluasi.
