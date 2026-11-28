import { DashboardInventory } from "@/components/dashboard/dashboard-inventory";
import { getDashboardSummaryAction } from "@/app/actions/dashboard";
import { getReviewQueueItemsAction } from "@/app/actions/review-queue";
import { summarizeEditorialSLA } from "@/lib/editorial-sla";
import Link from "next/link";
import { Suspense, type ReactNode } from "react";
import { getServerAccessToken } from "@/lib/server-auth";
import { StatisticsFilter } from "@/components/statistics-filter";
import { CubaStatisticsCharts } from "@/components/statistics/cuba-statistics-charts";
import { CubaEngagementMetrics } from "@/components/statistics/cuba-engagement-metrics";
import { CubaStatisticsExport } from "@/components/statistics/cuba-statistics-export";
import type { PromValue, SourceState, StatisticsResponse } from "@/types/analytics";
import { AdminDataTable } from "@/components/admin-data-table";
import {
  CubaTrafficGroupedTable,
  CubaContentGroupedTable,
  CubaLearningCoursesTable,
  CubaSearchStatsTable,
  CubaSsoStatsTable,
} from "@/components/statistics/cuba-statistics-grouped-table";

const API_BASE = process.env.PORTAL_API_INTERNAL_URL || "http://api:8080";

async function fetchStats(token: string, days: string) {
  const res = await fetch(`${API_BASE}/api/v1/admin/analytics/statistics?days=${days}`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store", signal: AbortSignal.timeout(20000),
  });
  if (!res.ok) return null;
  return (await res.json()) as StatisticsResponse;
}

function number(value: number) {
  return new Intl.NumberFormat("id-ID").format(value);
}

function percent(value: number) {
  return `${value.toLocaleString("id-ID", { maximumFractionDigits: 2 })}%`;
}

function renderPromValue(value: PromValue, format: "number" | "ms" | "percent" = "number") {
  if (!value.available || value.value === null) return value.reason === "no_data" ? "Belum ada seri" : "Tidak tersedia";
  if (format === "ms") return `${(value.value * 1000).toFixed(0)} ms`;
  if (format === "percent") return percent(value.value);
  return value.value.toLocaleString("id-ID", { maximumFractionDigits: 2 });
}

function SourceBadge({ label, source }: { label: string; source: SourceState }) {
  const badgeClass = source.status === "fresh"
    ? "cuba-badge-success"
    : source.status === "stale"
      ? "cuba-badge-warning"
      : "cuba-badge-danger";
  const detail = source.observed_at ? new Date(source.observed_at).toLocaleString("id-ID") : source.reason || "Belum ada bukti keberhasilan";
  return (
    <div className="flex items-center justify-between gap-3 rounded-xl border border-slate-200 px-3 py-2 dark:border-slate-700">
      <div><p className="text-xs font-bold text-slate-700 dark:text-slate-200">{label}</p><p className="mt-0.5 text-[11px] text-slate-500" title={detail}>{detail}</p></div>
      <span className={`cuba-badge ${badgeClass}`}>{source.status}</span>
    </div>
  );
}

function StatCard({ label, value, note }: { label: string; value: string; note: string }) {
  return <article className="admin-card p-5"><p className="text-xs font-bold uppercase tracking-[0.14em] text-slate-500">{label}</p><p className="mt-3 text-3xl font-black text-slate-900 dark:text-white">{value}</p><p className="mt-2 text-xs leading-5 text-slate-500">{note}</p></article>;
}

function Section({ id, title, description, children }: { id: string; title: string; description: string; children: ReactNode }) {
  return <section id={id} className="scroll-mt-24 space-y-4"><div><h2 className="text-xl font-black text-slate-900 dark:text-white">{title}</h2><p className="mt-1 text-sm text-slate-500">{description}</p></div>{children}</section>;
}

function DataTable({ headers, children, empty }: { headers: string[]; children: ReactNode; empty?: boolean }) {
  return <AdminDataTable compact title={`Statistik ${headers.join(" ")}`} itemCount={empty ? 0 : 1} headers={headers} emptyState="Belum ada data untuk rentang ini.">{empty ? null : children}</AdminDataTable>;
}

export default async function StatisticsPage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const params = await searchParams;
  const token = await getServerAccessToken();
  if (!token) return <div className="admin-page">Sesi tidak memiliki akses statistik.</div>;

  const days = typeof params.days === "string" && ["1", "7", "30", "90", "180", "365"].includes(params.days) ? params.days : "30";
  const [data, inventory, reviewQueueRes] = await Promise.all([
    fetchStats(token, days).catch(() => null),
    getDashboardSummaryAction(),
    getReviewQueueItemsAction().catch(() => ({ success: false as const, data: [] })),
  ]);
  if (!data) return <div className="admin-page"><div className="admin-card p-8 text-center text-rose-600">Statistik tidak dapat dimuat. Periksa API dan status sumber data.</div></div>;

  const editorialSLA = summarizeEditorialSLA(
    reviewQueueRes.success && reviewQueueRes.data ? reviewQueueRes.data : []
  );

  const totalPageViews = data.page_views?.reduce((sum, row) => sum + row.views, 0) || 0;
  const totalSearches = data.search?.reduce((sum, row) => sum + row.total_searches, 0) || 0;
  const zeroResults = data.search?.reduce((sum, row) => sum + row.zero_results, 0) || 0;
  const searchClicks = data.search?.reduce((sum, row) => sum + row.result_clicks, 0) || 0;
  const searchSuccessRate = totalSearches > 0 ? ((totalSearches - zeroResults) / totalSearches) * 100 : 0;
  const searchClickRate = totalSearches > 0 ? (searchClicks / totalSearches) * 100 : 0;
  const periodLearner = data.learning_period;
  const visitors = data.period_unique_visitors.available && data.period_unique_visitors.value !== null
    ? number(data.period_unique_visitors.value)
    : data.period_unique_visitors.reason === "retention_limit" ? "Tidak tersedia >30 hari" : "Tidak tersedia";
  const content = [...(data.content || [])].sort((a, b) => b.views - a.views);
  const nav = [
    ["ringkasan", "Ringkasan"],
    ["sla-editorial", "SLA Editorial (48j)"],
    ["tren", "Grafik Tren & Heatmap"],
    ["engagement", "Engagement Publik"],
    ["traffic", "Pengunjung & Halaman"],
    ["content", "Konten"],
    ["learning", "Pembelajaran"],
    ["api", "API"],
    ["search", "Pencarian"],
    ["auth", "Autentikasi"],
  ];

  return (
    <div className="admin-page space-y-10">
      {inventory.success ? <DashboardInventory summary={inventory.data} /> : <p role="alert" className="admin-card p-4">Inventaris konten belum dapat dimuat: {inventory.error}</p>}
      {/* Official Executive Print Header (Only visible on @media print) */}
      <div className="cuba-print-header hidden border-b border-slate-300 pb-4 print:block">
        <p className="text-[10px] font-black uppercase tracking-[0.2em] text-sky-700">
          SISTEM MANAJEMEN PEMBELAJARAN TEMAN BELAJAR
        </p>
        <h1 className="mt-1 text-2xl font-black tracking-tight text-slate-900">
          Laporan Eksekutif Statistik & Observabilitas Platform
        </h1>
        <div className="mt-2 flex items-center justify-between text-xs text-slate-600">
          <span>Periode Analisis: {days} Hari Terakhir</span>
          <span>Dicetak Pada: {new Date().toLocaleDateString("id-ID", { dateStyle: "full" })}</span>
        </div>
      </div>

      {/* Screen Header */}
      <header className="admin-page-header print:hidden">
        <div>
          <p className="admin-kicker">ANALITIK & OBSERVABILITAS</p>
          <h1 className="admin-page-title">Statistik Platform</h1>
          <p className="admin-page-copy">
            Statistik produk yang terkurasi; dasbor observabilitas modular dengan visualisasi interaktif dan ekspor multi-format.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <Suspense fallback={<div className="h-10 w-44 animate-pulse rounded-xl bg-slate-200 dark:bg-slate-800" />}>
            <StatisticsFilter />
          </Suspense>
          <CubaStatisticsExport data={data} days={days} />
        </div>
      </header>

      {/* Section Quick Jump Nav */}
      <nav aria-label="Bagian statistik" className="admin-card flex flex-wrap gap-2 p-3 print:hidden">
        {nav.map(([href, label]) => (
          <a
            key={href}
            href={`#${href}`}
            className="whitespace-nowrap rounded-xl px-3.5 py-2 text-xs font-bold text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800 transition-colors"
          >
            {label}
          </a>
        ))}
      </nav>

      {/* 1. Ringkasan Eksekutif */}
      <Section id="ringkasan" title="Ringkasan" description={`Snapshot terpilih untuk ${days} hari terakhir.`}>
        <div className="grid gap-3 lg:grid-cols-3">
          <SourceBadge label="Analytics Worker" source={data.sources.analytics} />
          <SourceBadge label="Moodle" source={data.sources.moodle} />
          <SourceBadge label="Prometheus" source={data.sources.prometheus} />
        </div>
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <StatCard label="Tayangan Halaman Portal" value={number(totalPageViews)} note="Hanya portal.page_view; konten dan Admin tidak digandakan." />
          <StatCard label="Pengunjung Unik" value={visitors} note="Distinct visitor Portal; presisi dibatasi retensi 30 hari." />
          <StatCard label="Pembelajar Aktif" value={periodLearner ? number(periodLearner.active_learners) : "Tidak tersedia"} note="Distinct genuine learner dari Moodle untuk seluruh periode." />
          <StatCard label="Tingkat Penyelesaian" value={periodLearner ? percent(periodLearner.completion_rate) : "Tidak tersedia"} note="Completed eligible enrolments dibagi cohort eligible yang sama." />
        </div>
      </Section>

      {/* 1B. Kepatuhan SLA Editorial (Target 2x24 Jam) */}
      <Section
        id="sla-editorial"
        title="SLA Peninjauan Editorial (Target 2×24 Jam)"
        description="Pemantauan batas waktu peninjauan 48 jam pada seluruh antrean konten yang berstatus Menunggu Peninjauan."
      >
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <StatCard
            label="Kepatuhan SLA 48 Jam"
            value={percent(editorialSLA.compliancePercent)}
            note={`${editorialSLA.activeCount} item aktif ditinjau · rata-rata tunggu ${editorialSLA.avgWaitHours} jam.`}
          />
          <StatCard
            label="Tepat Waktu (≤36 Jam)"
            value={number(editorialSLA.onTrackCount)}
            note="Berada dalam batas aman standar layanan editorial."
          />
          <StatCard
            label="Mendekati Batas (36–48 Jam)"
            value={number(editorialSLA.atRiskCount)}
            note="Perlu prioritas peninjauan sebelum melewati tenggat 48 jam."
          />
          <StatCard
            label="Melewati SLA (>48 Jam)"
            value={number(editorialSLA.breachedCount)}
            note="Membutuhkan eskalasi peninjau atau Portal Administrator."
          />
        </div>
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-sky-200/80 bg-sky-50/40 px-4 py-3 text-xs dark:border-sky-900/50 dark:bg-sky-950/20">
          <span className="font-semibold text-slate-700 dark:text-slate-200">
            Ingin menindaklanjuti antrean peninjauan atau memeriksa SLA integrasi Moodle &amp; Keycloak?
          </span>
          <div className="flex flex-wrap gap-2">
            <Link href="/dashboard/review-queue" className="admin-button-secondary !py-1.5 !px-3 text-xs font-bold">
              Buka Antrean Peninjauan →
            </Link>
            <Link href="/dashboard/integration-health" className="admin-button-secondary !py-1.5 !px-3 text-xs font-bold">
              SLA Kesehatan Integrasi →
            </Link>
          </div>
        </div>
      </Section>

      {/* 2. Visualisasi Grafik Tren & Heatmap Kontributor (Fase 2.1) */}
      <Section id="tren" title="Grafik Tren & Heatmap Aktivitas" description="Analisis deret waktu interaktif volume modul dan matriks kepadatan aktivitas kontributor.">
        <CubaStatisticsCharts
          pageViews={data.page_views || []}
          content={data.content || []}
          search={data.search || []}
          sso={data.sso || []}
        />
      </Section>

      {/* 3. Metrik Engagement Konten Publik (Fase 2.1) */}
      <Section id="engagement" title="Engagement Konten Publik" description="Ulasan kepuasan pengguna, markah tersimpan, efektivitas temuan pencarian, dan peringkat konten teratas.">
        <CubaEngagementMetrics
          engagement={data.engagement}
          search={data.search || []}
          content={data.content || []}
        />
      </Section>

      {/* 4. Pengunjung & Halaman */}
      <Section id="traffic" title="Pengunjung & Halaman" description="Lalu lintas Portal publik tanpa event Admin atau event konten sekunder.">
        <CubaTrafficGroupedTable data={data.page_views || []} />
      </Section>

      {/* 5. Konten */}
      <Section id="content" title="Konten" description="content.viewed dikelompokkan ketat menurut jenis dan target; pengunjung unik ditampilkan per hari.">
        <CubaContentGroupedTable data={content} />
      </Section>

      {/* 6. Pembelajaran */}
      <Section id="learning" title="Pembelajaran" description="Cohort formal Moodle; staf, guest, site admin, akun nonaktif, dan pengguna tanpa role learner tidak dihitung.">
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <StatCard label="Pembelajar Aktif" value={periodLearner ? number(periodLearner.active_learners) : "Tidak tersedia"} note="Distinct learner dalam rentang terpilih." />
          <StatCard label="Mulai Belajar" value={periodLearner ? number(periodLearner.learning_starts) : "Tidak tersedia"} note="Aktivitas mulai pada cohort terpilih." />
          <StatCard label="Pendaftaran Terkualifikasi" value={periodLearner ? number(periodLearner.eligible_enrolments) : "Tidak tersedia"} note="Denominator completion rate." />
          <StatCard label="Selesai" value={periodLearner ? number(periodLearner.completions) : "Tidak tersedia"} note="Enrolment eligible selesai sampai akhir periode." />
        </div>
        <CubaLearningCoursesTable courses={periodLearner?.top_courses || []} />
      </Section>

      {/* 7. API Observabilitas */}
      <Section id="api" title="API" description="Sinyal Prometheus; nol, no-series, invalid, dan unavailable memiliki state berbeda.">
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
          <StatCard label="Tingkat Permintaan" value={`${renderPromValue(data.api.request_rate)} /s`} note="Rata-rata 5 menit." />
          <StatCard label="Ketersediaan" value={renderPromValue(data.api.availability, "percent")} note="up API selama 5 menit." />
          <StatCard label="Tingkat Kesalahan" value={renderPromValue(data.api.error_rate, "percent")} note="Proporsi respons 5xx." />
          <StatCard label="Latensi p95" value={renderPromValue(data.api.p95_latency, "ms")} note="Persentil ke-95." />
          <StatCard label="Latensi p99" value={renderPromValue(data.api.p99_latency, "ms")} note="Persentil ke-99." />
        </div>
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
          <StatCard label="2xx Sukses" value={renderPromValue(data.api.status_2xx)} note="Respons sukses per detik." />
          <StatCard label="3xx Redireksi" value={renderPromValue(data.api.status_3xx)} note="Redirect per detik." />
          <StatCard label="4xx Kesalahan Klien" value={renderPromValue(data.api.status_4xx)} note="Client error per detik." />
          <StatCard label="5xx Kesalahan Server" value={renderPromValue(data.api.status_5xx)} note="Server error per detik." />
          <StatCard label="Latensi p50" value={renderPromValue(data.api.p50_latency, "ms")} note="Median latency." />
        </div>
      </Section>

      {/* 8. Rincian Harian Pencarian */}
      <Section id="search" title="Pencarian & Temuan Harian" description="Log pencarian harian tanpa raw query untuk menjaga privasi pengguna.">
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <StatCard label="Total Pencarian" value={number(totalSearches)} note="search.executed dalam periode." />
          <StatCard label="Hasil Kosong" value={number(zeroResults)} note="search.zero_result dalam periode." />
          <StatCard label="Sukses Pencarian" value={percent(searchSuccessRate)} note="(Search - zero result) / search." />
          <StatCard label="Rasio Klik Hasil" value={percent(searchClickRate)} note="Result clicks / total searches." />
        </div>
        <CubaSearchStatsTable data={data.search || []} />
      </Section>

      {/* 9. Autentikasi SSO */}
      <Section id="auth" title="Autentikasi" description="Hanya auth.login dengan result success atau failure yang valid.">
        <CubaSsoStatsTable data={data.sso || []} />
      </Section>
    </div>
  );
}
