"use client";

import { useState } from "react";
import Link from "next/link";
import { PagedCards } from "@/components/techwind/paged-cards";
import { collectionSummary, learningDate } from "@/lib/learning/collection";
import type { EnrolledCourse, UserCertificate } from "@/lib/learning/types";

export function LearnerAnalyticsCard({ courses, certificates = [], certificatesAvailable = true }: { courses: EnrolledCourse[]; certificates?: UserCertificate[]; certificatesAvailable?: boolean }) {
  const [activeTab, setActiveTab] = useState<"progress" | "activity" | "certificates">("progress");
  const summary = collectionSummary(courses);
  const recent = [...courses].filter(course => course.last_access && course.last_access > 0).sort((a, b) => (b.last_access ?? 0) - (a.last_access ?? 0));
  const groups = [["completed", "Selesai menurut Moodle"], ["in_progress", "Sedang berjalan"], ["not_started", "Belum dimulai"], ["unknown", "Progres belum tersedia"]] as const;
  return <section className="portal-card mb-8 p-5 sm:p-7" aria-labelledby="learning-analytics-title">
    <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-200 pb-5 dark:border-slate-800">
      <div><p className="portal-eyebrow">Ringkasan Pembelajaran</p><h2 id="learning-analytics-title" className="mt-1 text-xl font-extrabold text-slate-900 dark:text-white">Pencapaian & Progres Belajar</h2></div>
      <div className="flex flex-wrap gap-2" role="group" aria-label="Tampilan ringkasan pembelajaran">{([["progress", "Distribusi"], ["activity", "Aktivitas Terakhir"], ["certificates", "Sertifikat"]] as const).map(([key, label]) => <button key={key} type="button" aria-pressed={activeTab === key} className={activeTab === key ? "portal-filter-active !px-3 !py-2 !text-xs" : "portal-filter !px-3 !py-2 !text-xs"} onClick={() => setActiveTab(key)}>{label}</button>)}</div>
    </div>
    <div className="mt-5">
      {activeTab === "progress" && <><p className="portal-copy text-sm">Rerata progres aktivitas: <strong>{summary.average === null ? "Belum tersedia" : `${summary.average}%`}</strong>. Kelulusan mengikuti status penyelesaian resmi Moodle.</p><dl className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">{groups.map(([key, label]) => <div key={key} className="rounded-xl border border-slate-200 p-4 dark:border-slate-800"><dt className="portal-copy text-sm">{label}</dt><dd className="mt-1 text-2xl font-extrabold text-slate-900 dark:text-white">{summary[key]}</dd></div>)}</dl></>}
      {activeTab === "activity" && <><p className="portal-copy mb-4 text-sm">Akses terakhir tiap kursus yang dicatat Moodle. Data ini tidak menunjukkan total waktu belajar atau riwayat aktivitas lengkap.</p>{recent.length ? <PagedCards label="Akses terakhir kursus" className="grid gap-3 sm:grid-cols-2">{recent.map(course => <article key={course.id} className="rounded-xl border border-slate-200 p-4 dark:border-slate-800"><h3 className="break-words font-bold text-slate-900 dark:text-white">{course.full_name || course.short_name}</h3><p className="portal-copy mt-2 text-sm">{learningDate(course.last_access)}</p></article>)}</PagedCards> : <p className="portal-copy" role="status">Belum ada akses kursus yang tercatat.</p>}</>}
      {activeTab === "certificates" && <><p className="portal-copy">{certificatesAvailable ? `Tercatat ${certificates.length} sertifikat resmi pada akun Anda.` : "Data sertifikat sementara belum dapat dimuat."}</p><p className="portal-copy mt-2 text-sm">Kursus selesai tidak selalu menerbitkan sertifikat. Ketentuannya mengikuti pelatihan terkait.</p><Link href="/profile/transcript" className="portal-button-secondary mt-4">Lihat Transkrip Lengkap →</Link></>}
    </div>
  </section>;
}
