"use client";

import { useState } from "react";
import { AdminIcon } from "@/components/admin-icon";
import {
  scanKnowledgeComplianceAction,
  type ComplianceScanResult,
  type KnowledgePassportInput,
} from "@/app/actions/knowledge";

export interface KnowledgeTemplatePreset {
  id: string;
  label: string;
  subtitle: string;
  kind: "explicit" | "tacit";
  spbeDomain: string;
  cycleMonths: 6 | 12 | 24;
  body: string;
  tldrSummary: string;
  tldrPoints: string[];
}

export const KNOWLEDGE_TEMPLATES: KnowledgeTemplatePreset[] = [
  {
    id: "sop",
    label: "Panduan SOP Layanan",
    subtitle: "Eksplisit · Prosedur operasional terstandar",
    kind: "explicit",
    spbeDomain: "Layanan Pemerintahan Digital",
    cycleMonths: 12,
    tldrSummary: "Langkah terstandar pelaksanaan layanan beserta syarat, SLA, dan titik eskalasi resmi.",
    tldrPoints: [
      "Pastikan kelengkapan berkas dan hak akses pemohon diverifikasi di awal.",
      "Ikuti urutan proses layanan sesuai SLA yang ditetapkan unit pemilik.",
      "Dokumentasikan hasil penyelesaian pada sistem pencatatan resmi.",
    ],
    body: "## Tujuan & Ruang Lingkup\nJelaskan layanan atau proses kerja yang diatur dalam panduan ini.\n\n## Prasyarat & Kelengkapan\n- Peran/pejabat pelaksana yang berwenang\n- Dokumen atau data masukan yang dibutuhkan\n\n## Langkah Pelaksanaan\n1. Lakukan verifikasi awal atas permohonan.\n2. Proses tindak lanjut sesuai ketentuan baku.\n3. Catat status penyelesaian dan informasikan kepada pemohon.\n\n## Eskalasi & Kontak Resmi\nCantumkan kanal layanan resmi instansi (*.go.id), bukan kontak pribadi.",
  },
  {
    id: "tacit",
    label: "Praktik Baik & Alih Tugas (Tacit)",
    subtitle: "Tacit · Pengalaman kerja & solusi kendala nyata",
    kind: "tacit",
    spbeDomain: "Alih Pengetahuan Jabatan (PerBRIN 2/2024)",
    cycleMonths: 12,
    tldrSummary: "Pelajaran praktis dari pengalaman lapangan untuk mempercepat orientasi dan mencegah kendala berulang.",
    tldrPoints: [
      "Kenali titik rawan dan tenggat kritis pada proses kerja ini.",
      "Terapkan langkah mitigasi yang terbukti efektif di lapangan.",
      "Koordinasikan lintas unit sejak awal sebelum tenggat utama.",
    ],
    body: "## Konteks & Tantangan Nyata\nCeritakan situasi kerja atau kendala utama yang pernah dihadapi.\n\n## Solusi & Langkah yang Terbukti Berhasil\nUraikan langkah konkret yang berhasil menyelesaikan masalah secara efisien.\n\n## Pelajaran Penting untuk Rekan Penerus\n- Hal yang wajib diperhatikan pada minggu pertama\n- Daftar referensi sistem dan unit koordinasi terkait",
  },
  {
    id: "regulasi",
    label: "Ringkasan Regulasi & Kebijakan",
    subtitle: "Eksplisit · Terjemahan praktis aturan untuk ASN",
    kind: "explicit",
    spbeDomain: "Kebijakan & Tata Kelola SPBE",
    cycleMonths: 6,
    tldrSummary: "Intisari ketentuan utama peraturan dan perubahan praktis yang perlu diterapkan oleh unit kerja.",
    tldrPoints: [
      "Catat nomor regulasi, tanggal berlaku, dan aturan yang dicabut/diubah.",
      "Pahami kewajiban operasional utama bagi perangkat daerah.",
      "Tinjau ulang setiap 6 bulan apabila terdapat peraturan turunan baru.",
    ],
    body: "## Dasar Hukum & Status Berlaku\nSebutkan nomor peraturan, tahun penetapan, dan instansi penerbit.\n\n## Poin Perubahan Utama\nRingkas pasal-pasal paling berdampak dalam bahasa yang mudah dipahami.\n\n## Dampak pada Alur Kerja Harian\nJelaskan tindakan penyesuaian yang perlu segera dilakukan tim.",
  },
  {
    id: "faq",
    label: "Panduan Cepat & FAQ Layanan",
    subtitle: "Eksplisit · Jawaban langsung kendala yang sering muncul",
    kind: "explicit",
    spbeDomain: "Dukungan Pengguna & Layanan Publik",
    cycleMonths: 12,
    tldrSummary: "Jawaban singkat dan langsung praktik atas pertanyaan yang paling sering diajukan pengguna.",
    tldrPoints: [
      "Identifikasi gejala kendala dan penyebab yang paling umum.",
      "Jalankan langkah pemulihan mandiri dalam kurang dari 5 menit.",
      "Gunakan saluran bantuan resmi bila kendala masih berlanjut.",
    ],
    body: "## Ringkasan Kendala\nJelaskan gejala masalah yang sering ditemui pengguna.\n\n## Langkah Penyelesaian Cepat\n1. Periksa pengaturan akun dan koneksi layanan.\n2. Lakukan langkah pemulihan sesuai panduan.\n\n## Kapan Harus Menghubungi Meja Layanan\nSertakan informasi yang perlu disiapkan saat melapor ke layanan resmi.",
  },
];

export const DEFAULT_PASSPORT_INPUT: KnowledgePassportInput = {
  knowledge_kind: "explicit",
  spbe_domain: "Manajemen Pengetahuan SPBE",
  owner_opd_code: "",
  owner_opd_name: "Tim Kurasi & Walidata Pengetahuan",
  kip_classification: "public",
  validity_status: "active",
  review_cycle_months: 12,
  tldr_summary: "",
  tldr_points: ["", "", ""],
};

interface WizardStepperProps {
  currentStep: 1 | 2 | 3;
  onSelectStep: (step: 1 | 2 | 3) => void;
  editable: boolean;
  creating: boolean;
  onApplyTemplate: (preset: KnowledgeTemplatePreset) => void;
}

export function KnowledgeWizardHeader({
  currentStep,
  onSelectStep,
  editable,
  creating,
  onApplyTemplate,
}: WizardStepperProps) {
  const steps: Array<{ id: 1 | 2 | 3; label: string; desc: string }> = [
    { id: 1, label: "1. Identitas & Template", desc: "Judul, topik & format awal" },
    { id: 2, label: "2. Naskah & Ringkas 30 Detik", desc: "Isi panduan & poin inti" },
    { id: 3, label: "3. Paspor, Shield & SEO", desc: "PerBRIN, KIP/PDP & indeks" },
  ];

  return (
    <div className="admin-card p-5 space-y-4">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <p className="text-[11px] font-extrabold uppercase tracking-wider text-sky-600 dark:text-sky-400">
            Wizard 3-Langkah KMS Pemerintah Digital
          </p>
          <h2 className="text-sm font-bold text-slate-900 dark:text-white">
            Susun pengetahuan terstruktur, ringkas, dan patuh KIP/PDP
          </h2>
        </div>

        <nav aria-label="Tahapan penulisan artikel" className="grid grid-cols-1 sm:grid-cols-3 gap-2">
          {steps.map((step) => {
            const active = currentStep === step.id;
            const completed = currentStep > step.id;
            return (
              <button
                key={step.id}
                type="button"
                onClick={() => onSelectStep(step.id)}
                className={`rounded-xl border px-3 py-2 text-left transition ${
                  active
                    ? "border-sky-500 bg-sky-50 text-sky-900 shadow-sm dark:border-sky-400 dark:bg-sky-950/50 dark:text-sky-100"
                    : completed
                    ? "border-emerald-200 bg-emerald-50/70 text-emerald-900 dark:border-emerald-900/60 dark:bg-emerald-950/30 dark:text-emerald-200"
                    : "border-slate-200 bg-slate-50/70 text-slate-600 hover:border-sky-300 dark:border-slate-800 dark:bg-slate-900/60 dark:text-slate-300"
                }`}
              >
                <div className="text-xs font-extrabold">{step.label}</div>
                <div className="text-[10px] opacity-80">{step.desc}</div>
              </button>
            );
          })}
        </nav>
      </div>

      {editable && creating && (
        <div className="border-t border-slate-100 pt-3.5 dark:border-slate-800">
          <div className="mb-2 flex items-center justify-between">
            <span className="text-[11px] font-bold text-slate-600 dark:text-slate-300">
              Mulai cepat dengan template terstandar (1 klik):
            </span>
          </div>
          <div className="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-4">
            {KNOWLEDGE_TEMPLATES.map((preset) => (
              <button
                key={preset.id}
                type="button"
                onClick={() => onApplyTemplate(preset)}
                className="rounded-xl border border-slate-200 bg-white px-3 py-2.5 text-left transition hover:border-sky-400 hover:bg-sky-50/50 dark:border-slate-800 dark:bg-slate-900/80 dark:hover:border-sky-500/60 dark:hover:bg-sky-950/30"
              >
                <div className="text-xs font-bold text-slate-900 dark:text-white">{preset.label}</div>
                <div className="mt-0.5 text-[10px] text-slate-500 dark:text-slate-400">{preset.subtitle}</div>
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

interface PassportShieldProps {
  passport: KnowledgePassportInput;
  onChange: (next: KnowledgePassportInput) => void;
  title: string;
  summary: string;
  body: string;
  editable: boolean;
}

export function KnowledgePassportAndShieldPanel({
  passport,
  onChange,
  title,
  summary,
  body,
  editable,
}: PassportShieldProps) {
  const [scanning, setScanning] = useState(false);
  const [scanResult, setScanResult] = useState<ComplianceScanResult | null>(null);
  const [scanError, setScanError] = useState("");

  const update = <K extends keyof KnowledgePassportInput>(key: K, value: KnowledgePassportInput[K]) => {
    onChange({ ...passport, [key]: value });
  };

  const updatePoint = (index: number, value: string) => {
    const next = [...passport.tldr_points];
    while (next.length < 3) next.push("");
    next[index] = value;
    update("tldr_points", next);
  };

  const runShieldScan = async () => {
    setScanning(true);
    setScanError("");
    const res = await scanKnowledgeComplianceAction({
      title,
      summary,
      tldr_summary: `${passport.tldr_summary}\n${passport.tldr_points.join("\n")}`,
      body,
      kip_classification: passport.kip_classification,
    });
    setScanning(false);
    if (!res.success) {
      setScanError(res.error);
      return;
    }
    setScanResult(res.data);
  };

  return (
    <div className="space-y-6">
      {/* Kartu Ringkas 30 Detik + Paspor Pengetahuan (PerBRIN 2/2024 & UU KIP) */}
      <div className="admin-card p-6 space-y-5">
        <div className="border-b border-slate-100 pb-3 dark:border-slate-800 flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="text-sm font-bold text-slate-900 dark:text-white">
              Paspor Pengetahuan &amp; Kartu Ringkas 30 Detik
            </h2>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              Metadata tata kelola sesuai PerBRIN No. 2/2024 dan klasifikasi keterbukaan UU KIP No. 14/2008.
            </p>
          </div>
          <span className="cuba-badge-primary px-2.5 py-1 rounded-full text-[10px] font-extrabold uppercase tracking-wider">
            Standar Pemdi Gelombang 1
          </span>
        </div>

        <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
          <div className="space-y-1">
            <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
              Jenis Pengetahuan (PerBRIN 2/2024)
            </label>
            <select
              value={passport.knowledge_kind}
              disabled={!editable}
              onChange={(e) => update("knowledge_kind", e.target.value as "explicit" | "tacit")}
              className="w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
            >
              <option value="explicit">Eksplisit (SOP, Panduan, Regulasi)</option>
              <option value="tacit">Tacit (Praktik Baik, Pengalaman, Alih Tugas)</option>
            </select>
          </div>

          <div className="space-y-1">
            <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
              Klasifikasi Keterbukaan (UU KIP)
            </label>
            <select
              value={passport.kip_classification}
              disabled={!editable}
              onChange={(e) => update("kip_classification", e.target.value as "public" | "internal" | "restricted")}
              className="w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
            >
              <option value="public">Informasi Publik (Terbuka)</option>
              <option value="internal">Internal Instansi (Non-Publik)</option>
              <option value="restricted">Dikecualikan / Terbatas (UU KIP)</option>
            </select>
          </div>

          <div className="space-y-1">
            <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
              Siklus Tinjau Berkala
            </label>
            <select
              value={passport.review_cycle_months}
              disabled={!editable}
              onChange={(e) => update("review_cycle_months", Number(e.target.value) as 6 | 12 | 24)}
              className="w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
            >
              <option value={6}>Setiap 6 Bulan (Terkait Regulasi Dinamis)</option>
              <option value={12}>Setiap 12 Bulan (Standar Tahunan)</option>
              <option value={24}>Setiap 24 Bulan (Referensi Dasar)</option>
            </select>
          </div>

          <div className="space-y-1">
            <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
              Domain SPBE / Pemerintah Digital
            </label>
            <input
              type="text"
              value={passport.spbe_domain}
              disabled={!editable}
              onChange={(e) => update("spbe_domain", e.target.value)}
              placeholder="Contoh: Layanan Pemerintahan Digital"
              className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
            />
          </div>

          <div className="space-y-1">
            <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
              Kode OPD / Unit Walidata
            </label>
            <input
              type="text"
              value={passport.owner_opd_code}
              disabled={!editable}
              onChange={(e) => update("owner_opd_code", e.target.value.toUpperCase())}
              placeholder="Contoh: DISKOMINFO / BKPSDM"
              className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 font-mono text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
            />
          </div>

          <div className="space-y-1">
            <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
              Nama Perangkat Daerah / Walidata
            </label>
            <input
              type="text"
              value={passport.owner_opd_name}
              disabled={!editable}
              onChange={(e) => update("owner_opd_name", e.target.value)}
              placeholder="Contoh: Dinas Komunikasi dan Informatika"
              className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
            />
          </div>
        </div>

        <div className="rounded-xl border border-sky-200/80 bg-sky-50/40 p-4 space-y-3 dark:border-sky-900/60 dark:bg-sky-950/20">
          <div>
            <h3 className="text-xs font-extrabold text-sky-900 dark:text-sky-200">
              Kartu Ringkas 30 Detik (TL;DR untuk Pembaca)
            </h3>
            <p className="text-[11px] text-slate-600 dark:text-slate-400">
              Tampil di bagian teratas halaman artikel agar pegawai langsung menangkap inti solusi tanpa menggulir panjang.
            </p>
          </div>
          <textarea
            rows={2}
            value={passport.tldr_summary}
            disabled={!editable}
            onChange={(e) => update("tldr_summary", e.target.value)}
            placeholder="Inti panduan dalam 1–2 kalimat padat..."
            className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
          />
          <div className="grid grid-cols-1 gap-2 md:grid-cols-3">
            {[0, 1, 2].map((idx) => (
              <input
                key={idx}
                type="text"
                value={passport.tldr_points[idx] || ""}
                disabled={!editable}
                onChange={(e) => updatePoint(idx, e.target.value)}
                placeholder={`Poin inti ${idx + 1} (opsional)...`}
                className="w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
              />
            ))}
          </div>
        </div>
      </div>

      {/* KIP & PDP Pre-Publish Shield (UU 27/2022 & UU 14/2008) */}
      <div className="admin-card p-6 space-y-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between border-b border-slate-100 pb-3 dark:border-slate-800">
          <div>
            <h2 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
              <AdminIcon name="audit" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
              KIP &amp; PDP Pre-Publish Shield (UU No. 27/2022)
            </h2>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              Pindai otomatis sisi server terhadap NIK, NIP, nomor rekening, kontak pribadi, dan penanda dokumen rahasia sebelum terbit.
            </p>
          </div>
          <button
            type="button"
            disabled={scanning}
            onClick={runShieldScan}
            className="admin-button-secondary shrink-0 text-xs font-bold"
          >
            {scanning ? "Memindai..." : "Pindai KIP & PDP Sekarang"}
          </button>
        </div>

        {scanError && (
          <div role="alert" className="rounded-xl border border-rose-300 bg-rose-50 p-3 text-xs font-bold text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-200">
            {scanError}
          </div>
        )}

        {scanResult && (
          <div
            className={`rounded-xl border p-4 space-y-3 ${
              scanResult.blocked
                ? "border-rose-300 bg-rose-50/70 dark:border-rose-900/60 dark:bg-rose-950/30"
                : scanResult.findings_count > 0
                ? "border-yellow-300 bg-yellow-50/70 dark:border-yellow-900/60 dark:bg-yellow-950/20"
                : "border-emerald-300 bg-emerald-50/70 dark:border-emerald-900/60 dark:bg-emerald-950/25"
            }`}
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="text-xs font-extrabold text-slate-900 dark:text-white">
                {scanResult.blocked
                  ? `Publikasi Publik Diblokir (${scanResult.blocking_count} temuan kritis)`
                  : scanResult.decision === "non_public_exempt"
                  ? `Klasifikasi Non-Publik (${scanResult.findings_count} catatan terdeteksi, dikecualikan dari publikasi terbuka)`
                  : scanResult.findings_count > 0
                  ? `Lolos dengan ${scanResult.findings_count} peringatan kontak pribadi`
                  : "Aman — Tidak ditemukan data pribadi (UU PDP) maupun penanda dokumen rahasia (UU KIP)."}
              </div>
              {scanResult.blocked && editable && (
                <button
                  type="button"
                  onClick={() => update("kip_classification", "internal")}
                  className="rounded-lg bg-sky-600 px-3 py-1.5 text-[11px] font-bold text-white hover:bg-sky-700 transition"
                >
                  Ubah Klasifikasi ke Internal Instansi
                </button>
              )}
            </div>

            {scanResult.findings.length > 0 && (
              <ul className="space-y-2">
                {scanResult.findings.map((finding, idx) => (
                  <li
                    key={`${finding.code}-${idx}`}
                    className="rounded-lg border border-slate-200 bg-white p-3 text-xs dark:border-slate-800 dark:bg-slate-900/80"
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <span className="font-bold text-slate-900 dark:text-white">
                        {finding.category} · <code className="font-mono text-[11px]">{finding.masked_sample}</code>
                      </span>
                      <span
                        className={`rounded-full px-2 py-0.5 text-[10px] font-extrabold uppercase ${
                          finding.severity === "block"
                            ? "cuba-badge-danger"
                            : "cuba-badge-warning"
                        }`}
                      >
                        {finding.severity === "block" ? "Blokir Publikasi" : "Peringatan"}
                      </span>
                    </div>
                    <p className="mt-1 text-slate-600 dark:text-slate-300">{finding.message}</p>
                    <p className="mt-0.5 text-[11px] font-semibold text-sky-700 dark:text-sky-300">
                      Saran: {finding.recommendation}
                    </p>
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
