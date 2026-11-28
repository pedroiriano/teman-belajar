"use client";
import { allowedLearningPathUrl } from "@/lib/learning-path-url";

import { useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { PortalIcon } from "@/components/portal-icon";
import { LearningPathStepCard } from "@/components/techwind";

export type LearningPathKind = "course" | "knowledge" | "microlearning" | "webinar";

export type LearningPathItem = {
  id: string;
  key: string;
  kind: LearningPathKind;
  source_ref: string;
  label: string;
  summary?: string;
  url?: string;
  source_state: "available" | "degraded" | "unavailable";
  source_checked_at: string;
  sort_order: number;
  required: boolean;
  milestone: boolean;
  prerequisite_keys: string[];
};

export type LearningPath = {
  id: string;
  slug: string;
  published_version_number?: number;
  version: {
    number: number;
    title: string;
    summary: string;
    description: string;
    status: string;
    published_at?: string;
    items: LearningPathItem[];
  };
};

export type LearningPathProgress = {
  path: LearningPath;
  bound_version: number;
  items: Array<{
    item_id: string;
    key: string;
    state: string;
    progress: number;
    locked: boolean;
    detail?: string;
  }>;
  progress_percent: number;
  completed_items: number;
  total_items: number;
  next_step?: LearningPathItem;
  provenance: Record<string, string>;
};

const kindLabel = {
  course: "Course Moodle",
  knowledge: "Pengetahuan",
  microlearning: "Pembelajaran Singkat",
  webinar: "Webinar",
} as const;

function ActionButton({
  item,
  label = "Buka materi",
  fromPath, moodleBaseURL,
}: {
  item: LearningPathItem;
  label?: string;
  fromPath?:string; moodleBaseURL?:string;
}) {
  let url = item.url;
  if(url&&fromPath&&url.startsWith("/microlearning/"))url+=`${url.includes("?")?"&":"?"}from_path=${encodeURIComponent(fromPath)}`;
  if (!url || !allowedLearningPathUrl(url,moodleBaseURL) || item.source_state !== "available") {
    return (
      <span
        className="portal-button-secondary cursor-not-allowed opacity-60 text-xs sm:text-sm py-2 px-4"
        aria-disabled="true"
      >
        Belum tersedia
      </span>
    );
  }
  return url.startsWith("/") ? (
    <Link href={url} className="portal-button-primary text-xs sm:text-sm py-2 px-4">
      {label}
    </Link>
  ) : (
    <a
      href={url}
      className="portal-button-primary text-xs sm:text-sm py-2 px-4"
      target="_blank"
      rel="noopener noreferrer"
    >
      {label}
    </a>
  );
}

interface LearningPathRoadmapViewProps {
  path: LearningPath;
  learnerData: LearningPathProgress | null;
  isAuthenticated: boolean;
  moodleBaseURL?: string;
}

export function LearningPathRoadmapView({
  path,
  learnerData,
  isAuthenticated,
  moodleBaseURL,
}: LearningPathRoadmapViewProps) {
  const router = useRouter();
  const [filterTab, setFilterTab] = useState<"all" | "pending" | "completed" | "milestones">("all");

  const shown = learnerData?.path || path;
  const items = shown.version.items;
  const progressByKey = useMemo(
    () => new Map((learnerData?.items || []).map((item) => [item.key, item])),
    [learnerData?.items]
  );

  const milestones = useMemo(() => items.filter((i) => i.milestone), [items]);
  const completedMilestonesCount = useMemo(
    () =>
      milestones.filter((m) => progressByKey.get(m.key)?.state === "completed")
        .length,
    [milestones, progressByKey]
  );

  const isCompleted = Boolean(
    learnerData &&
      learnerData.completed_items > 0 &&
      learnerData.completed_items === learnerData.total_items
  );

  const filteredItems = useMemo(() => {
    return items.filter((item) => {
      const p = progressByKey.get(item.key);
      const isDone = p?.state === "completed";
      if (filterTab === "completed") return isDone;
      if (filterTab === "pending") return !isDone;
      if (filterTab === "milestones") return item.milestone;
      return true;
    });
  }, [items, progressByKey, filterTab]);



  return (
    <div className="space-y-8">
      {isAuthenticated && <div className="flex flex-wrap items-center justify-between gap-3"><p className="portal-copy text-sm">Setelah belajar di Moodle atau menyimpan progres materi, perbarui progres jalur.</p><button type="button" onClick={() => router.refresh()} className="portal-button-secondary text-sm">Perbarui Progres</button></div>}
      {/* 1. Milestone Tracking Panel */}
      {milestones.length > 0 && (
        <div className="rounded-2xl border border-teal-200 dark:border-teal-800/70 bg-gradient-to-br from-teal-50/70 via-emerald-50/40 to-white dark:from-teal-950/30 dark:via-slate-900/40 dark:to-slate-900 p-6 shadow-sm">
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-teal-100 dark:border-teal-900/40 pb-4">
            <div className="flex items-center gap-2.5">
              <div className="grid h-8 w-8 place-items-center rounded-xl bg-teal-600 text-white shadow-sm">
                <PortalIcon name="star" className="h-4 w-4" />
              </div>
              <div>
                <h3 className="text-base font-bold text-slate-900 dark:text-white">
                  Capaian Milestone Kunci
                </h3>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Tahapan kompetensi utama penentu spesialisasi jalur belajar
                </p>
              </div>
            </div>
            {isAuthenticated && learnerData ? (
              <div className="flex items-center gap-2">
                <span className="text-xs font-semibold text-slate-600 dark:text-slate-300">
                  Progres Milestone:
                </span>
                <span className="rounded-full bg-teal-100 dark:bg-teal-900/60 px-3 py-1 text-xs font-black text-teal-800 dark:text-teal-200">
                  {completedMilestonesCount} / {milestones.length} Tercapai
                </span>
              </div>
            ) : null}
          </div>

          <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {milestones.map((m, idx) => {
              const p = progressByKey.get(m.key);
              const isDone = p?.state === "completed";
              const isLocked = Boolean(p?.locked);

              return (
                <div
                  key={m.id}
                  className={`flex items-start gap-3 rounded-xl border p-3.5 transition ${
                    isDone
                      ? "border-emerald-200 dark:border-emerald-800/80 bg-emerald-50/60 dark:bg-emerald-950/30"
                      : isLocked
                      ? "border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/30 opacity-75"
                      : "border-teal-100 dark:border-teal-900/50 bg-white/80 dark:bg-slate-900/80"
                  }`}
                >
                  <span
                    className={`mt-0.5 grid h-6 w-6 shrink-0 place-items-center rounded-full text-xs font-bold ${
                      isDone
                        ? "bg-emerald-600 text-white"
                        : isLocked
                        ? "bg-slate-200 text-slate-500 dark:bg-slate-800 dark:text-slate-400"
                        : "bg-teal-100 text-teal-700 dark:bg-teal-900/60 dark:text-teal-300"
                    }`}
                  >
                    {isDone ? "✓" : idx + 1}
                  </span>
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-xs font-bold text-slate-900 dark:text-white">
                      {m.label}
                    </p>
                    <div className="mt-1 flex items-center gap-2 text-[10px]">
                      <span className="text-slate-500">{kindLabel[m.kind]}</span>
                      {isDone ? (
                        <span className="font-bold text-emerald-600 dark:text-emerald-400">
                          • Tuntas
                        </span>
                      ) : isLocked ? (
                        <span className="text-slate-400">• Terkunci</span>
                      ) : (
                        <span className="text-teal-600 dark:text-teal-400">• Siap Ditempuh</span>
                      )}
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {/* 2. Next Step Recommendation Card */}
      {learnerData?.next_step && (
        <div className="rounded-2xl border border-teal-200 dark:border-teal-800 bg-gradient-to-r from-teal-500/10 via-emerald-500/5 to-transparent p-6 shadow-sm flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-2">
              <span className="h-2.5 w-2.5 rounded-full bg-teal-500 animate-pulse" />
              <span className="text-xs font-bold uppercase tracking-wider text-teal-700 dark:text-teal-300">
                Langkah Anda Berikutnya
              </span>
            </div>
            <h3 className="mt-1.5 text-base sm:text-lg font-bold text-slate-900 dark:text-white">
              {learnerData.next_step.label}
            </h3>
            {learnerData.next_step.summary && (
              <p className="mt-1 text-xs text-slate-600 dark:text-slate-400 line-clamp-2">
                {learnerData.next_step.summary}
              </p>
            )}
          </div>
          <div className="shrink-0">
            <ActionButton fromPath={shown.slug} moodleBaseURL={moodleBaseURL} item={learnerData.next_step} label="Lanjut ke Materi Ini →" />
          </div>
        </div>
      )}

      {/* 3. Filter Tabs */}
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 dark:border-slate-800 pb-3">
        <div className="flex flex-wrap items-center gap-1 sm:gap-2">
          <button
            type="button"
            onClick={() => setFilterTab("all")}
            aria-pressed={filterTab === "all"}
            className={`rounded-lg px-3 py-1.5 text-xs font-bold transition ${
              filterTab === "all"
                ? "bg-primary text-white shadow-sm"
                : "text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
            }`}
          >
            Semua Langkah ({items.length})
          </button>
          {isAuthenticated && (
            <>
              <button
                type="button"
                onClick={() => setFilterTab("pending")}
            aria-pressed={filterTab === "pending"}
                className={`rounded-lg px-3 py-1.5 text-xs font-bold transition ${
                  filterTab === "pending"
                    ? "bg-primary text-white shadow-sm"
                    : "text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
                }`}
              >
                Belum Selesai ({items.filter((i) => progressByKey.get(i.key)?.state !== "completed").length})
              </button>
              <button
                type="button"
                onClick={() => setFilterTab("completed")}
            aria-pressed={filterTab === "completed"}
                className={`rounded-lg px-3 py-1.5 text-xs font-bold transition ${
                  filterTab === "completed"
                    ? "bg-primary text-white shadow-sm"
                    : "text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
                }`}
              >
                Tuntas ({items.filter((i) => progressByKey.get(i.key)?.state === "completed").length})
              </button>
            </>
          )}
          {milestones.length > 0 && (
            <button
              type="button"
              onClick={() => setFilterTab("milestones")}
            aria-pressed={filterTab === "milestones"}
              className={`rounded-lg px-3 py-1.5 text-xs font-bold transition ${
                filterTab === "milestones"
                  ? "bg-primary text-white shadow-sm"
                  : "text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
              }`}
            >
              Milestone ({milestones.length})
            </button>
          )}
        </div>
        <p className="text-xs text-slate-500 dark:text-slate-400">
          Menampilkan {filteredItems.length} tahapan
        </p>
      </div>

      {/* 4. Steps List */}
      <div className="relative pl-1 sm:pl-2">
        <ol className="flex flex-col">
          {filteredItems.map((item, index) => {
            const progress = progressByKey.get(item.key);
            const unavailable =
              item.source_state !== "available" || progress?.state === "unavailable";
            const isItemDone = progress?.state === "completed";
            const isNext = learnerData?.next_step?.key === item.key;
            const isLast = index === filteredItems.length - 1;

            return (
              <li key={item.id} id={`step-${item.id}`}>
                <LearningPathStepCard
                  index={item.sort_order || index + 1}
                  kindLabel={kindLabel[item.kind]}
                  title={item.label}
                  summary={item.summary}
                  required={item.required}
                  milestone={item.milestone}
                  unavailable={unavailable}
                  locked={Boolean(progress?.locked)}
                  completed={isItemDone}
                  isNext={isNext}
                  isLast={isLast}
                  prerequisites={item.prerequisite_keys.map(key=>items.find(step=>step.key===key)?.label||key)}
                  progress={
                    progress
                      ? {
                          value: progress.progress,
                          label: `${(({completed:"Tuntas",locked:"Terkunci",unavailable:"Belum tersedia",in_progress:"Sedang dipelajari",not_started:"Belum dimulai",available:"Siap dimulai"} as Record<string,string>)[progress.state]||"Belum dimulai")} · ${Math.round(
                            progress.progress
                          )}%`,
                        }
                      : undefined
                  }
                  action={
                    progress?.locked || unavailable || (isAuthenticated&&!learnerData&&item.prerequisite_keys.length>0) ? (
                      <span
                        className="portal-button-secondary cursor-not-allowed opacity-60 text-xs sm:text-sm py-2 px-4"
                        aria-disabled="true"
                      >
                        {unavailable?"Sumber belum tersedia":progress?.locked?"Selesaikan prasyarat":"Progres belum dapat diverifikasi"}
                      </span>
                    ) : (
                      <ActionButton
                        item={item}
                        fromPath={shown.slug} moodleBaseURL={moodleBaseURL}
                        label={
                          isItemDone
                            ? "Pelajari lagi"
                            : isNext
                            ? "Mulai langkah ini"
                            : "Buka materi"
                        }
                      />
                    )
                  }
                />
              </li>
            );
          })}
        </ol>
      </div>

      {isCompleted&&<section className="portal-card p-6 text-center"><PortalIcon name="check" className="mx-auto h-8 w-8 text-emerald-600"/><h3 className="mt-3 text-xl font-bold">Seluruh langkah wajib telah tuntas</h3><p className="portal-copy mt-2">Progres jalur merangkum aktivitas Portal dan penyelesaian formal dari Moodle. Sertifikat resmi, jika tersedia pada pelatihan, diterbitkan oleh Moodle.</p><div className="mt-4 flex flex-wrap justify-center gap-3"><Link className="portal-button-secondary" href="/profile?tab=portfolio">Lihat Sertifikat Pelatihan</Link><Link className="portal-button-primary" href="/learning-paths">Jelajahi Jalur Lainnya</Link></div></section>}
      {!filteredItems.length&&<p role="status" className="portal-copy">Tidak ada langkah pada filter ini.</p>}
    </div>
  );
}
