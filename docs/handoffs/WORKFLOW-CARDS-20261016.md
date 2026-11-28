# Perbaikan card Alur Kerja — 16 Oktober 2026

> Tata letak horizontal pada catatan ini telah digantikan oleh [WORKFLOW-FIT-20261016.md](WORKFLOW-FIT-20261016.md) sesuai permintaan pengguna. Evidence di bawah adalah hasil versi sebelumnya.

Cakupan: hanya `apps/admin-web/src/components/workflow/cuba-kanban-board.tsx`, tampilan papan pada `/dashboard/workflow`.

## Penyebab dan perubahan

Grid lima kolom sebelumnya mengecilkan card pada layar desktop; badge dan ID serta author dan tanggal berebut ruang. Papan sekarang memakai lebar minimum kolom 18rem dengan scroll horizontal dalam region berlabel dan fokus keyboard. Header kolom punya tinggi minimum konsisten; kolom kosong tidak mengikuti tinggi kolom berisi seluruh konten.

Card memakai fondasi Cuba dan token Admin yang sama: judul utuh dengan pembungkusan kata panjang, badge modul, ID konten terpisah, metadata penanggung jawab/tanggal disusun vertikal, tanggal menyertakan tahun serta markup time, fallback tanggal invalid, tombol modul selebar card dengan nama aksesibel unik. Author UUID diberi label ID akun dan ringkasan; nilai penuh tersedia pada title. Nama author biasa tetap ditampilkan apa adanya. Semua alur memakai renderer card yang sama. Kontrak data, jumlah record, filter, tabel alternatif, tautan modul, status dan izin tidak diubah.

## Evidence

- PASS: vendor foundation (`admin --no-git`), Admin theme dan no-orange.
- PASS: lint, typecheck, production build melalui Dockerfile Admin.
- PASS: snapshot hanya berbeda satu file dari baseline `.tmp/tables-release-20261016/apps/admin-web` yang sudah diterapkan; perubahan lain pada workspace tidak diaktifkan.
- PASS: Admin Docker healthy; 18 container lain termasuk Web Publik tidak berubah.
- PASS QA browser setelah pengguna login: 12 card dengan data nyata; tema terang/gelap; viewport desktop 1920×1000 dan sempit 390×844. Tidak ada card meluber; judul, metadata, dan tombol berurutan tanpa overlap. Scroll horizontal terkurung dalam papan, bukan halaman; scroll keyboard bekerja; console error kosong. Viewport serta tema awal dikembalikan. Seluruh card nyata berada pada Terbit; empat alur lain diuji sebagai empty state dengan renderer bersama, tanpa membuat data atau mengubah status. Evidence: `.tmp/workflow-cards-release-20261016/qa-runtime.json`.
- Tidak menjalankan Git, audit dependency online, migrasi, mutasi data atau test suite luas.

Snapshot dan log: `.tmp/workflow-cards-release-20261016/` (source-manifest.json, build.log, deploy.log, runtime-before.txt, runtime-after.txt). Rollback image: `teman-belajar-admin:workflow-cards-rollback-20261016`.
