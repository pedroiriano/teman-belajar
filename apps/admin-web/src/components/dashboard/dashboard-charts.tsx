"use client";

import { useMemo, useState } from "react";
import type { ApexOptions } from "apexcharts";
import { CubaApexChart } from "@/components/dashboard/cuba-apex-chart";
import { CubaSelect2 } from "@/components/cuba-select2";
import type { ContentBreakdown, DashboardKPI } from "@/types/dashboard";

interface DashboardChartsProps {
  kpi: DashboardKPI;
  breakdown: ContentBreakdown;
  activityDaily: Array<{date:string;created:number;reviewed:number;published:number}>;
  learningDaily: Array<{date:string;active_learners:number;starts:number;eligible:number;completions:number}>;
  approved: number;
  archived: number;
}

export function DashboardCharts({ kpi, breakdown,activityDaily,learningDaily,approved,archived }: DashboardChartsProps) {
  const [rangeDays, setRangeDays] = useState<"7" | "14" | "30">("7");
  const [viewMode, setViewMode] = useState<"trend" | "modules" | "learning">("trend");

  const colors = {
    primary: "#0ea5e9",
    cyan: "#06b6d4",
    success: "#10b981",
    warning: "#eab308",
    slate: "#64748b",
  };

  // Activity Area Chart Configuration
  const activityOptions: ApexOptions = useMemo(() => {
    const rows=activityDaily.slice(-Number(rangeDays));
    const categories=rows.map(row=>row.date);
    const createdData=rows.map(row=>row.created);
    const reviewedData=rows.map(row=>row.reviewed);
    const publishedData=rows.map(row=>row.published);

    return {
      chart: {
        type: "area",
        height: 278,
        fontFamily: "Rubik, Inter, system-ui, sans-serif",
        toolbar: { show: false },
      },
      colors: [colors.primary, colors.cyan, colors.success],
      series: [
        { name: "Dibuat", data: createdData },
        { name: "Ditinjau", data: reviewedData },
        { name: "Terbit", data: publishedData },
      ],
      stroke: { curve: "smooth", width: 2.5 },
      fill: {
        type: "gradient",
        gradient: {
          shadeIntensity: 0.5,
          opacityFrom: 0.3,
          opacityTo: 0.04,
          stops: [0, 85, 100],
        },
      },
      markers: { size: 0, hover: { size: 5 } },
      dataLabels: { enabled: false },
      legend: { show: false },
      grid: {
        strokeDashArray: 4,
        borderColor: "rgba(148, 163, 184, 0.2)",
      },
      xaxis: {
        categories,
        labels: { style: { fontSize: "11px" } },
        axisBorder: { show: false },
        axisTicks: { show: false },
      },
      yaxis: {
        min: 0,
        tickAmount: 4,
        labels: { style: { fontSize: "11px" } },
      },
      tooltip: { shared: true },
    };
  }, [rangeDays, activityDaily, colors.primary, colors.cyan, colors.success]);

  // Module Comparison Bar Chart Configuration
  const moduleOptions: ApexOptions = useMemo(() => {
    const categories = [
      "Pengetahuan",
      "Berita",
      "Pengumuman",
      "FAQ",
      "Mikro",
      "Pelatihan",
      "Jalur Belajar",
    ];

    return {
      chart: {
        type: "bar",
        height: 278,
        stacked: true,
        fontFamily: "Rubik, Inter, system-ui, sans-serif",
        toolbar: { show: false },
      },
      colors: [colors.primary, colors.warning, colors.success],
      series: [
        {
          name: "Draf",
          data: [
            breakdown.knowledge?.draft || 0,
            breakdown.news?.draft || 0,
            breakdown.announcements?.draft || 0,
            breakdown.faqs?.draft || 0,
            breakdown.microlearning?.draft || 0,
            breakdown.training?.draft || 0,
            breakdown.learning_paths?.draft || 0,
          ],
        },
        {
          name: "Ditinjau",
          data: [
            breakdown.knowledge?.in_review || 0,
            breakdown.news?.in_review || 0,
            breakdown.announcements?.in_review || 0,
            breakdown.faqs?.in_review || 0,
            breakdown.microlearning?.in_review || 0,
            breakdown.training?.in_review || 0,
            breakdown.learning_paths?.in_review || 0,
          ],
        },
        {
          name: "Terbit",
          data: [
            breakdown.knowledge?.published || 0,
            breakdown.news?.published || 0,
            breakdown.announcements?.published || 0,
            breakdown.faqs?.published || 0,
            breakdown.microlearning?.published || 0,
            breakdown.training?.published || 0,
            breakdown.learning_paths?.published || 0,
          ],
        },
      ],
      plotOptions: {
        bar: {
          horizontal: false,
          borderRadius: 4,
          columnWidth: "42%",
        },
      },
      dataLabels: { enabled: false },
      legend: { show: false },
      grid: {
        strokeDashArray: 4,
        borderColor: "rgba(148, 163, 184, 0.2)",
      },
      xaxis: {
        categories,
        labels: { style: { fontSize: "11px" } },
        axisBorder: { show: false },
        axisTicks: { show: false },
      },
      yaxis: {
        min: 0,
        tickAmount: 4,
        labels: { style: { fontSize: "11px" } },
      },
      tooltip: { shared: true },
    };
  }, [breakdown, colors.primary, colors.warning, colors.success]);

  // Learning Analytics Grouped Bar Chart Configuration
  const learningOptions: ApexOptions = useMemo(() => {
    const rows=learningDaily.slice(-Number(rangeDays));
    const categories=rows.map(row=>row.date);
    const enrolledData=rows.map(row=>row.eligible);
    const completedData=rows.map(row=>row.completions);

    return {
      chart: {
        type: "bar",
        height: 278,
        fontFamily: "Rubik, Inter, system-ui, sans-serif",
        toolbar: { show: false },
      },
      colors: [colors.primary, colors.success],
      series: [
        {
          name: "Enrolment eligible harian",
          data: enrolledData,
        },
        {
          name: "Lulus / Selesai",
          data: completedData,
        },
      ],
      plotOptions: {
        bar: {
          horizontal: false,
          borderRadius: 4,
          columnWidth: "48%",
        },
      },
      dataLabels: { enabled: false },
      legend: { show: true, position: "top", horizontalAlign: "right", fontSize: "11px" },
      grid: {
        strokeDashArray: 4,
        borderColor: "rgba(148, 163, 184, 0.2)",
      },
      xaxis: {
        categories,
        labels: { style: { fontSize: "11px" } },
        axisBorder: { show: false },
        axisTicks: { show: false },
      },
      yaxis: {
        min: 0,
        tickAmount: 4,
        labels: { style: { fontSize: "11px" } },
      },
      tooltip: { shared: true },
    };
  }, [learningDaily, rangeDays, colors.primary, colors.success]);

  // Donut Workflow Distribution Chart Configuration
  const totalContent = kpi.total_draft + kpi.pending_review + approved + kpi.total_published + archived;
  const workflowOptions: ApexOptions = useMemo(() => {
    return {
      chart: {
        type: "donut",
        height: 220,
        fontFamily: "Rubik, Inter, system-ui, sans-serif",
      },
      series: [kpi.total_draft, kpi.pending_review, approved, kpi.total_published, archived],
      labels: ["Draf", "Ditinjau", "Disetujui", "Terbit", "Arsip"],
      colors: [colors.primary, colors.warning, "#0284c7", colors.success, colors.slate],
      stroke: { width: 2 },
      plotOptions: {
        pie: {
          donut: {
            size: "70%",
            labels: {
              show: true,
              name: { show: true, offsetY: 17, fontSize: "11px" },
              value: {
                show: true,
                offsetY: -15,
                fontSize: "24px",
                fontWeight: 800,
                formatter: (val) => `${val}`,
              },
              total: {
                show: true,
                label: "Total Konten",
                fontSize: "11px",
                formatter: () => `${totalContent}`,
              },
            },
          },
        },
      },
      legend: { show: false },
      dataLabels: { enabled: false },
      tooltip: { enabled: true },
    };
  }, [kpi, approved, archived, totalContent, colors.primary, colors.warning, colors.success, colors.slate]);

  return (
    <div className="grid gap-5 lg:grid-cols-12">
      {/* Chart 1: Tren Aktivitas Editorial & Distribusi Format */}
      <article className="admin-card p-6 lg:col-span-8" id="activity-chart-card">
        <header className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
          <div>
            <span className="text-xs font-black uppercase tracking-wider text-slate-400">
              Aktivitas editorial & pembelajaran
            </span>
            <h2 className="mt-1 text-lg font-black text-slate-900 dark:text-white">
              {viewMode === "trend"
                ? "Tren Aktivitas Konten"
                : viewMode === "modules"
                  ? "Volume per Modul Pembelajaran"
                  : "Analitik Partisipasi & Kelulusan Pembelajaran"}
            </h2>
            <p className="text-xs text-slate-500">
              {viewMode === "trend"
                ? "Aktivitas dari riwayat audit nyata; tanggal tanpa event bernilai nol."
                : viewMode === "modules"
                  ? "Perbandingan materi pembelajaran antar seluruh modul aktif."
                  : "Snapshot harian enrolment learner eligible dan completion formal Moodle."}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2 sm:gap-3">
            <div className="inline-flex rounded-lg bg-slate-100 p-0.5 dark:bg-slate-800">
              <button
                type="button"
                onClick={() => setViewMode("trend")}
                className={`rounded-md px-2.5 py-1 text-xs font-bold transition ${
                  viewMode === "trend"
                    ? "bg-white text-sky-700 shadow-sm dark:bg-slate-900 dark:text-sky-300"
                    : "text-slate-500 hover:text-slate-700 dark:text-slate-400"
                }`}
              >
                Tren Waktu
              </button>
              <button
                type="button"
                onClick={() => setViewMode("modules")}
                className={`rounded-md px-2.5 py-1 text-xs font-bold transition ${
                  viewMode === "modules"
                    ? "bg-white text-sky-700 shadow-sm dark:bg-slate-900 dark:text-sky-300"
                    : "text-slate-500 hover:text-slate-700 dark:text-slate-400"
                }`}
              >
                Format Modul
              </button>
              <button
                type="button"
                onClick={() => setViewMode("learning")}
                className={`rounded-md px-2.5 py-1 text-xs font-bold transition ${
                  viewMode === "learning"
                    ? "bg-white text-sky-700 shadow-sm dark:bg-slate-900 dark:text-sky-300"
                    : "text-slate-500 hover:text-slate-700 dark:text-slate-400"
                }`}
              >
                Analitik Belajar
              </button>
            </div>

            {viewMode === "trend" ? (
              <div className="w-28 text-xs">
                <CubaSelect2
                  id="dashboard-range-select"
                  value={rangeDays}
                  onChange={(val) => setRangeDays(val as "7" | "14" | "30")}
                  options={[
                    { value: "7", label: "7 hari" },
                    { value: "14", label: "14 hari" },
                    { value: "30", label: "30 hari" },
                  ]}
                  clearable={false}
                />
              </div>
            ) : null}
          </div>
        </header>

        <div className="mt-4">
          <CubaApexChart
            options={viewMode === "trend" ? activityOptions : viewMode === "modules" ? moduleOptions : learningOptions}
            height={278}
            ariaLabel={
              viewMode === "trend"
                ? "Grafik tren aktivitas editorial"
                : viewMode === "modules"
                  ? "Grafik volume per modul pembelajaran"
                  : "Grafik partisipasi dan kelulusan pembelajaran"
            }
          />
        </div>
      </article>

      {/* Chart 2: Distribusi Status Workflow (Donut Chart) */}
      <article className="admin-card p-6 lg:col-span-4" id="workflow-chart-card">
        <header>
          <span className="text-xs font-black uppercase tracking-wider text-slate-400">
            Status Konten
          </span>
          <h2 className="mt-1 text-lg font-black text-slate-900 dark:text-white">
            Distribusi Workflow
          </h2>
          <p className="text-xs text-slate-500">
            Sebaran status materi pembelajaran platform.
          </p>
        </header>

        <div className="mt-2 flex justify-center">
          <CubaApexChart options={workflowOptions} height={220} ariaLabel="Grafik distribusi workflow konten" />
        </div>

        <ul className="mt-4 grid grid-cols-2 gap-2 text-xs">
          <li className="flex items-center justify-between rounded-lg bg-slate-50 px-3 py-2 dark:bg-slate-800/50">
            <span className="inline-flex items-center gap-1.5 font-bold text-slate-600 dark:text-slate-300">
              <span className="h-2 w-2 rounded-full bg-sky-500" /> Draf
            </span>
            <strong className="font-extrabold text-slate-900 dark:text-white">{kpi.total_draft}</strong>
          </li>
          <li className="flex items-center justify-between rounded-lg bg-slate-50 px-3 py-2 dark:bg-slate-800/50">
            <span className="inline-flex items-center gap-1.5 font-bold text-slate-600 dark:text-slate-300">
              <span className="h-2 w-2 rounded-full bg-yellow-500" /> Ditinjau
            </span>
            <strong className="font-extrabold text-slate-900 dark:text-white">{kpi.pending_review}</strong>
          </li>
          <li className="flex items-center justify-between rounded-lg bg-slate-50 px-3 py-2 dark:bg-slate-800/50">
            <span className="inline-flex items-center gap-1.5 font-bold text-slate-600 dark:text-slate-300">
              <span className="h-2 w-2 rounded-full bg-emerald-500" /> Terbit
            </span>
            <strong className="font-extrabold text-slate-900 dark:text-white">{kpi.total_published}</strong>
          </li>
          <li className="flex items-center justify-between rounded-lg bg-slate-50 px-3 py-2 dark:bg-slate-800/50">
            <span className="inline-flex items-center gap-1.5 font-bold text-slate-600 dark:text-slate-300">
              <span className="h-2 w-2 rounded-full bg-sky-700" /> Disetujui
            </span>
            <strong className="font-extrabold text-slate-900 dark:text-white">{approved}</strong>
          </li>
          <li className="flex items-center justify-between rounded-lg bg-slate-50 px-3 py-2 dark:bg-slate-800/50"><span>Arsip</span><strong>{archived}</strong></li>
        </ul>
      </article>
    </div>
  );
}
