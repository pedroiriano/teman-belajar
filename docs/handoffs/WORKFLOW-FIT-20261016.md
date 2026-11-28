# Alur Kerja mengikuti lebar layar — 16 Oktober 2026

Menggantikan tata letak horizontal pada WORKFLOW-CARDS-20261016.md sesuai koreksi pengguna.

## Perubahan

Hanya `apps/admin-web/src/components/workflow/cuba-kanban-board.tsx`. Grid sekarang memakai kolom pecahan dengan batas minimum nol: satu kolom pada layar kecil, dua mulai sm (640px), tiga mulai xl (1280px), dan lima mulai 2xl (1536px). Seluruh alur masuk ke lebar halaman; ketika ruang menyempit, kolom berpindah ke baris berikutnya. Tidak memakai grid-flow-col, auto-cols dengan lebar minimum, overflow-x-auto, ataupun petunjuk geser horizontal. Region tetap berlabel, tanpa tabindex khusus scroll.

Judul utuh, metadata vertikal, tombol selebar card, warna semantik dan tautan modul dari perbaikan sebelumnya dipertahankan. Tidak mengubah data/status, filter, tabel alternatif, API, autentikasi, atau izin.

## Verifikasi dan rilis

- PASS: fondasi vendor Admin --no-git; theme dan no-orange.
- PASS: lint, typecheck, production build dalam Docker.
- PASS: hanya satu file berubah dari baseline Admin aktif; implementasi lain yang tertunda di workspace tidak ikut rilis.
- PASS: Admin healthy; 18 container lain tidak berubah.
- PASS QA browser setelah pengguna membuka ulang halaman/login secara manual: desktop 1920×1000 lima kolom (clientWidth=scrollWidth=1500px), 1440×900 tiga kolom lalu dua, 390×844 satu kolom 348px. Papan dan halaman tidak memiliki overflow horizontal; 12 card tidak meluber atau bertumpuk. Tema terang/gelap diperiksa, console error kosong; viewport dan tema awal dikembalikan. Empat alur lain berupa empty state dengan renderer yang sama; tidak membuat data uji. Evidence: `.tmp/workflow-fit-release-20261016/qa-runtime.json`.
- Tidak menjalankan Git, migrasi, mutasi data, audit online atau tes luas.

Evidence/build snapshot: `.tmp/workflow-fit-release-20261016/`. Rollback image: `teman-belajar-admin:workflow-fit-rollback-20261016`.
