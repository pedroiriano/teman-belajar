"use client";

import { useEffect, useId, useMemo, useState, useSyncExternalStore, useTransition } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { calendarDates, jakartaDate, isPublication, scheduleSource, publicScheduleLists } from "@/lib/schedule-presentation";
import { useCubaToast } from "@/components/cuba-toast";
import { AdminIcon } from "@/components/admin-icon";
import { CubaSelect2 } from "@/components/cuba-select2";

const emptySubscribe = () => () => {};
import type { CreateScheduleInput, ScheduleCandidate, ScheduleEvent, ScheduleModule } from "@/types/schedule";
import {
  createScheduleEventAction,
  cancelScheduleEventAction,
  publishNowScheduleAction,
  getScheduleCandidatesAction,
} from "@/app/actions/schedule";

interface CubaScheduleCalendarProps {
  initialEvents: ScheduleEvent[];
  initialConflictCount: number;
  initialDate: string;
  focusedScheduleId?: string;
  publicBaseUrl: string;
}

const moduleBadgeVariant: Record<ScheduleModule, "primary" | "warning" | "success"> = {
  Pelatihan: "primary",
  Pengetahuan: "primary",
  Microlearning: "warning",
  Pengumuman: "warning",
  Berita: "success",
  Webinar: "primary",
  FAQ: "primary",
  "Jalur Belajar": "primary",
};

const statusBadgeClasses: Record<string, string> = {
  scheduled: "bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-950/50 dark:text-sky-300 dark:border-sky-800",
  published: "bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800",
  needs_review: "bg-yellow-50 text-yellow-800 border-yellow-200 dark:bg-yellow-950/50 dark:text-yellow-300 dark:border-yellow-800",
  ready: "bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800",
  cancelled: "bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700",
  failed: "bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/50 dark:text-rose-300 dark:border-rose-800",
};

export function CubaScheduleCalendar({
  initialEvents,
  initialDate,
  focusedScheduleId,
  publicBaseUrl,
}: CubaScheduleCalendarProps) {
  const toast = useCubaToast();
  const dialogId = useId();
  const router = useRouter();
  const [navigating, startNavigation] = useTransition();
  const [events, setEvents] = useState<ScheduleEvent[]>(initialEvents);
  const [selectedDate, setSelectedDate] = useState<string>(initialDate);
  const [currentYear, setCurrentYear] = useState<number>(Number(initialDate.slice(0, 4)));
  const [currentMonthIndex, setCurrentMonthIndex] = useState<number>(Number(initialDate.slice(5, 7)) - 1);
  const [moduleFilter, setModuleFilter] = useState<string>("all");
  const [conflictDismissed, setConflictDismissed] = useState<boolean>(false);
  const [showModal, setShowModal] = useState<boolean>(false);
  const [busy, setBusy] = useState<boolean>(false);
  const [sourceEvents, setSourceEvents] = useState(initialEvents);
  if (sourceEvents !== initialEvents && !busy && !showModal) { setSourceEvents(initialEvents); setEvents(initialEvents); }
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  useEffect(() => {
    if (!focusedScheduleId || !mounted) return;
    const card = document.getElementById(`schedule-${focusedScheduleId}`);
    card?.scrollIntoView({ block: "center", behavior: "smooth" });
    card?.focus({ preventScroll: true });
  }, [focusedScheduleId, mounted]);

  useEffect(() => {
    if (!showModal) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) {
        e.preventDefault();
        setShowModal(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [showModal, busy]);

  // Candidate selection states
  const [candidates, setCandidates] = useState<ScheduleCandidate[]>([]);
  const [loadingCandidates, setLoadingCandidates] = useState<boolean>(false);
  const [selectedCandidateId, setSelectedCandidateId] = useState<string>("");
  const [formEntityId, setFormEntityId] = useState<string>("");
  const [formEntityType, setFormEntityType] = useState<string>("");

  // Form states for creating new schedule
  const [formTitle, setFormTitle] = useState("");
  const [formModule, setFormModule] = useState<ScheduleModule>("Pelatihan");
  const [formDate, setFormDate] = useState(selectedDate);
  const [formTime, setFormTime] = useState("09:00");
  const [formCohort, setFormCohort] = useState("");
  const [formParticipants, setFormParticipants] = useState<number | undefined>(undefined);
  const [formDesc, setFormDesc] = useState("");
  const [formError, setFormError] = useState("");

  const monthNames = [
    "Januari", "Februari", "Maret", "April", "Mei", "Juni",
    "Juli", "Agustus", "September", "Oktober", "November", "Desember"
  ];

  const currentMonthString = useMemo(() => {
    const m = String(currentMonthIndex + 1).padStart(2, "0");
    return `${currentYear}-${m}`;
  }, [currentYear, currentMonthIndex]);

  if (!navigating && initialDate.slice(0, 7) !== currentMonthString) {
    setCurrentYear(Number(initialDate.slice(0, 4))); setCurrentMonthIndex(Number(initialDate.slice(5, 7)) - 1);
    setSelectedDate(initialDate);
  }

  // Filter events by module
  const filteredEvents = useMemo(() => {
    return events.filter((e) => {
      if (!e.targetDate.startsWith(currentMonthString)) return false;
      if (moduleFilter !== "all" && e.module !== moduleFilter) return false;
      return true;
    });
  }, [events, moduleFilter, currentMonthString]);

  // Conflict detection
  const conflicts = useMemo(() => {
    return filteredEvents.filter((e) => e.hasConflict);
  }, [filteredEvents]);

  const calendarCells = useMemo(() => calendarDates(currentMonthString).map(dateString => ({
    dateString, dayNumber: Number(dateString.slice(8)), outside: !dateString.startsWith(currentMonthString),
    events: filteredEvents.filter(event => event.targetDate === dateString),
  })), [currentMonthString, filteredEvents]);

  // Daily agenda for the selected date
  const selectedDateEvents = useMemo(() => {
    return filteredEvents.filter((e) => e.targetDate === selectedDate).sort((a,b) => a.targetTime.localeCompare(b.targetTime));
  }, [filteredEvents, selectedDate]);

  // Formatted date label
  const formattedSelectedDate = useMemo(() => {
    try {
      const [y, m, d] = selectedDate.split("-").map(Number);
      const dateObj = new Date(y, m - 1, d);
      return new Intl.DateTimeFormat("id-ID", {
        weekday: "long",
        day: "numeric",
        month: "long",
        year: "numeric",
      }).format(dateObj);
    } catch {
      return selectedDate;
    }
  }, [selectedDate]);

  const navigateDate = (date: string) => {
    if (Number(date.slice(0,4)) < 1900 || Number(date.slice(0,4)) > 2100) return;
    setCurrentYear(Number(date.slice(0, 4))); setCurrentMonthIndex(Number(date.slice(5, 7)) - 1);
    setSelectedDate(date); setConflictDismissed(false);
    startNavigation(() => router.replace(`/dashboard/schedule?month=${date.slice(0, 7)}`, { scroll: false }));
  };
  const shiftMonth = (difference: number) => {
    const date = new Date(Date.UTC(currentYear, currentMonthIndex + difference, 1));
    navigateDate(date.toISOString().slice(0, 10));
  };
  const handlePrevMonth = () => shiftMonth(-1);
  const handleNextMonth = () => shiftMonth(1);
  const handleToday = () => navigateDate(jakartaDate());

  const showToast = (message: string, error = false) => {
    if (error) toast.error("Jadwal publikasi", message); else toast.success("Jadwal publikasi", message);
  };

  const openCreateModal = async () => {
    setFormDate(selectedDate);
    setFormError("");
    setCandidates([]);
    setSelectedCandidateId("");
    setFormEntityId("");
    setFormEntityType("");
    setFormTitle("");
    setShowModal(true);
    setLoadingCandidates(true);
    const res = await getScheduleCandidatesAction();
    if (res.success && res.data) {
      setCandidates(res.data);
    } else { setFormError(res.error || "Kandidat belum dapat dimuat");
    }
    setLoadingCandidates(false);
  };

  const handleCreateSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError("");
    if (!formEntityId || !formEntityType) { setFormError("Pilih konten yang telah disetujui untuk dijadwalkan."); return; }
    setBusy(true);

    const input: CreateScheduleInput = {
      title: formTitle,
      module: formModule,
      targetDate: formDate,
      targetTime: formTime,
      owner: "",
      cohortLabel: formCohort || undefined,
      participantsCount: formParticipants,
      description: formDesc || undefined,
      entityId: formEntityId || undefined,
      entityType: formEntityType || undefined,
    };

    const res = await createScheduleEventAction(input);
    setBusy(false);

    if (res.success) {
      setEvents((prev) => [res.data, ...prev]);
      navigateDate(res.data.targetDate);
      setShowModal(false);
      setFormTitle("");
      setFormCohort("");
      setFormDesc("");
      setSelectedCandidateId("");
      setFormEntityId("");
      setFormEntityType("");
      showToast(`Jadwal "${res.data.title}" berhasil ditambahkan!`);
    } else {
      setFormError(res.error || "Gagal menyimpan jadwal");
    }
  };

  return (
    <div className="space-y-6" aria-busy={navigating}>
      {/* Route Intro Header Cuba */}
      <section className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <span className="text-xs font-black uppercase tracking-[.16em] text-sky-600 dark:text-sky-400">
            Kalender konten
          </span>
          <h1 className="mt-1 text-2xl font-black text-slate-900 dark:text-white sm:text-3xl">
            Rencanakan publikasi dan pantau agenda
          </h1>
          <p className="mt-1.5 text-sm text-slate-500 dark:text-slate-400">
            Jadwal menggabungkan konten, kelas, dan window publikasi dalam timezone Asia/Jakarta (WIB).
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            className="admin-button-secondary inline-flex items-center gap-2"
            onClick={handleToday}
          >
            <AdminIcon name="calendar" className="h-4 w-4" />
            Hari ini
          </button>
          <button
            type="button"
            className="admin-button inline-flex items-center gap-2"
            onClick={openCreateModal}
          >
            <AdminIcon name="plus" className="h-4 w-4" />
            Jadwalkan konten
          </button>
        </div>
      </section>

      <p className="admin-page-copy">Konten terjadwal tidak langsung tampil di Publik. Proses otomatis berjalan setiap menit; periode pengumuman dan status modul tetap menentukan ketersediaan. Waktu mulai webinar/cohort adalah agenda kegiatan, bukan bukti terbit atau kelulusan.</p>
      {navigating && <p role="status">Memuat jadwal bulan terpilih…</p>}
      {/* Conflict Warning Banner */}
      {!conflictDismissed && conflicts.length > 0 && (
        <div
          role="alert"
          className="flex flex-col justify-between gap-3 rounded-2xl border border-yellow-200 bg-yellow-50/90 p-4 text-yellow-950 dark:border-yellow-900/60 dark:bg-yellow-950/30 dark:text-yellow-200 sm:flex-row sm:items-center shadow-sm"
        >
          <div className="flex items-center gap-3">
            <span className="grid h-9 w-9 shrink-0 place-items-center rounded-xl bg-yellow-500 text-slate-950 font-bold shadow-sm">
              <AdminIcon name="alert" className="h-5 w-5" />
            </span>
            <div>
              <strong className="block text-sm font-extrabold">Konflik jadwal terdeteksi</strong>
              <p className="text-xs text-yellow-900 dark:text-yellow-300">
                Terdapat {conflicts.length} entri jadwal dengan bentrok slot jam dan tanggal yang sama. Ini peringatan jadwal bersamaan, bukan larangan publikasi.
              </p>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <button
              type="button"
              className="rounded-lg border border-yellow-300 bg-white px-3 py-1.5 text-xs font-bold text-yellow-900 transition hover:bg-yellow-100 dark:border-yellow-800 dark:bg-slate-900 dark:text-yellow-200 dark:hover:bg-slate-800"
              onClick={() => {
                if (conflicts[0]) setSelectedDate(conflicts[0].targetDate);
                showToast("Slot konflik ditampilkan di agenda harian.");
              }}
            >
              Tinjau slot
            </button>
            <button
              type="button"
              className="rounded-lg p-1.5 text-yellow-700 hover:bg-yellow-200/50 dark:text-yellow-400"
              aria-label="Tutup pemberitahuan konflik"
              onClick={() => setConflictDismissed(true)}
            >
              <AdminIcon name="x" className="h-4 w-4" />
            </button>
          </div>
        </div>
      )}

      {/* Main Schedule Layout: Calendar Grid + Side Stack */}
      <section className="schedule-layout">
        {/* Month Calendar Card */}
        <article className="cuba-card month-calendar shadow-sm">
          {/* Calendar Header with navigation */}
          <header className="calendar-head">
            <div>
              <span className="text-xs font-bold text-slate-400">
                Tahun {currentYear}
              </span>
              <h2 className="text-lg font-black text-slate-900 dark:text-white sm:text-xl">
                {monthNames[currentMonthIndex]} {currentYear}
              </h2>
            </div>
            <div className="calendar-nav">
              <button
                type="button"
                className="grid h-8 w-8 place-items-center rounded-lg border border-slate-200 text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 dark:border-white/10 dark:text-slate-300 dark:hover:bg-white/5"
                aria-label="Bulan sebelumnya"
                onClick={handlePrevMonth}
              >
                ‹
              </button>
              <button
                type="button"
                className="rounded-lg border border-slate-200 px-3 py-1 text-xs font-bold text-slate-700 hover:bg-slate-100 dark:border-white/10 dark:text-slate-200 dark:hover:bg-white/5"
                onClick={handleToday}
              >
                Bulan Aktif
              </button>
              <button
                type="button"
                className="grid h-8 w-8 place-items-center rounded-lg border border-slate-200 text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 dark:border-white/10 dark:text-slate-300 dark:hover:bg-white/5"
                aria-label="Bulan berikutnya"
                onClick={handleNextMonth}
              >
                ›
              </button>
            </div>
          </header>

          {/* Calendar Grid 7x5 */}
          <div className="calendar-grid">
            <span className="weekday">Sen</span>
            <span className="weekday">Sel</span>
            <span className="weekday">Rab</span>
            <span className="weekday">Kam</span>
            <span className="weekday">Jum</span>
            <span className="weekday">Sab</span>
            <span className="weekday">Min</span>

            {calendarCells.map((cell, idx) => {
              const isSelected = cell.dateString === selectedDate;
              return (
                <button
                  key={`${cell.dateString}-${idx}`}
                  type="button"
                  tabIndex={0}
                  onClick={() => cell.outside ? navigateDate(cell.dateString) : setSelectedDate(cell.dateString)}
                  className={`calendar-day ${cell.outside ? "outside" : ""} ${
                    isSelected ? "selected" : ""
                  }`}
                  aria-label={`${cell.dateString}${
                    cell.events.length ? `, ${cell.events.length} agenda` : ""
                  }`}
                >
                  <span className="day-number">{cell.dayNumber}</span>
                  {cell.events.slice(0, 2).map((ev) => {
                    const variant = moduleBadgeVariant[ev.module] || "primary";
                    return (
                      <span
                        key={ev.id}
                        className={`calendar-event ${variant}`}
                        title={`${ev.targetTime} WIB - ${ev.title}`}
                      >
                        {ev.title}
                      </span>
                    );
                  })}
                  {cell.events.length > 2 && (
                    <span className="mt-1 block text-[8px] font-extrabold text-sky-700 dark:text-sky-300">
                      +{cell.events.length - 2} lagi
                    </span>
                  )}
                </button>
              );
            })}
          </div>
        </article>

        {/* Side Stack: Daily Agenda + Module Filter */}
        <aside className="space-y-6">
          {/* Daily Agenda Card */}
          <article className="cuba-card p-5 shadow-sm">
            <header className="flex items-center justify-between border-b border-slate-100 pb-3 dark:border-slate-800">
              <div>
                <span className="text-[10px] font-black uppercase tracking-wider text-sky-600 dark:text-sky-400">
                  Agenda tanggal
                </span>
                <h2 className="text-base font-black text-slate-900 dark:text-white capitalize">
                  {formattedSelectedDate}
                </h2>
              </div>
              <span className="rounded-full bg-sky-100 px-2.5 py-0.5 text-[10px] font-bold text-sky-800 dark:bg-sky-950/60 dark:text-sky-300">
                {selectedDateEvents.length} agenda
              </span>
            </header>

            {selectedDateEvents.length === 0 ? (
              <div className="py-8 text-center text-xs text-slate-400 dark:text-slate-500">
                <span className="mx-auto mb-2 grid h-10 w-10 place-items-center rounded-xl bg-slate-100 text-slate-400 dark:bg-slate-800">
                  <AdminIcon name="calendar" className="h-5 w-5" />
                </span>
                Belum ada publikasi pada tanggal ini.
              </div>
            ) : (
              <ol className="agenda-compact divide-y divide-slate-100 dark:divide-slate-800">
                {selectedDateEvents.map((item) => {
                  const badgeClass =
                    statusBadgeClasses[item.status] ||
                    "bg-slate-100 text-slate-700 border-slate-200";
                  return (
                    <li key={item.id} id={`schedule-${item.id}`} tabIndex={-1} className={`py-3 ${focusedScheduleId === item.id ? "rounded-xl ring-2 ring-sky-400 p-3" : ""}`}>
                      <time className="font-extrabold text-xs text-sky-700 dark:text-sky-400">
                        {item.targetTime}
                      </time>
                      <div className="min-w-0 pr-2">
                        <strong className="block break-words text-xs font-black text-slate-900 dark:text-white">
                          {item.title}
                        </strong>
                        <small className="block text-[10px] text-slate-500 dark:text-slate-400">
                          {item.module} · {item.owner}
                          {item.cohortLabel ? ` · ${item.cohortLabel}` : ""}
                        </small>
                        {isPublication(item) && item.executedAt && (
                          <small className="block text-[9px] text-emerald-600 dark:text-emerald-400">
                            Dieksekusi: {new Date(item.executedAt).toLocaleString("id-ID", { timeZone: "Asia/Jakarta", dateStyle: "medium", timeStyle: "short" })} WIB
                          </small>
                        )}
                        {item.status === "failed" && item.failureReason && (
                          <div className="mt-1 rounded border border-rose-200 bg-rose-50 px-2 py-0.5 text-[9px] text-rose-700 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-300">
                            Gagal: {item.failureReason}
                          </div>
                        )}
                        <p className="mt-1 text-[11px] text-[var(--admin-muted)]">{scheduleSource(item)}</p>
                        {((isPublication(item) && item.status === "published") || item.id.startsWith("webinar-") || item.id.startsWith("cohort-")) && publicScheduleLists[item.entityType || ""] && <a className="mt-1 inline-block text-xs font-bold text-[var(--admin-accent-text)]" href={`${publicBaseUrl}${publicScheduleLists[item.entityType || ""]}`} target="_blank" rel="noopener noreferrer">Lihat daftar Publik ↗</a>}
                        {item.hasConflict && (
                          <span className="mt-1 inline-flex items-center gap-1 text-[9px] font-bold text-yellow-700 dark:text-yellow-400">
                            <AdminIcon name="alert" className="h-3 w-3" /> Konflik slot waktu
                          </span>
                        )}
                        {(item.module === "Webinar" || item.entityType === "webinars") && (
                          <div className="mt-1">
                            <Link
                              href="/dashboard/webinars"
                              className="inline-flex items-center gap-1 text-[10px] font-bold text-sky-600 hover:text-sky-700 dark:text-sky-400 dark:hover:text-sky-300"
                            >
                              Buka di Manajemen Webinar ↗
                            </Link>
                          </div>
                        )}
                        {(item.module === "Pelatihan" || item.entityType === "training_programs") && (
                          <div className="mt-1">
                            <Link
                              href="/dashboard/training-programs"
                              className="inline-flex items-center gap-1 text-[10px] font-bold text-sky-600 hover:text-sky-700 dark:text-sky-400 dark:hover:text-sky-300"
                            >
                              Buka di Program Pelatihan ↗
                            </Link>
                          </div>
                        )}
                        {(item.module === "Pengumuman" || item.entityType === "announcements") && (
                          <div className="mt-1">
                            <Link
                              href="/dashboard/announcements"
                              className="inline-flex items-center gap-1 text-[10px] font-bold text-sky-600 hover:text-sky-700 dark:text-sky-400 dark:hover:text-sky-300"
                            >
                              Buka di Pengumuman ↗
                            </Link>
                          </div>
                        )}
                      </div>
                      <div className="flex shrink-0 items-center gap-1.5">
                        <span
                          className={`rounded-md border px-2 py-0.5 text-[9px] font-black uppercase ${badgeClass}`}
                        >
                          {item.statusLabel}
                        </span>
                        {isPublication(item) && (item.status === "scheduled" || item.status === "failed") && (
                          <>
                            <button
                              type="button"
                              className="rounded p-1 text-slate-400 hover:bg-sky-50 hover:text-sky-600 dark:hover:bg-sky-950/40 dark:hover:text-sky-400"
                              title="Terbitkan sekarang"
                              aria-label={`Terbitkan sekarang ${item.title}`}
                              disabled={busy}
                              onClick={async (e) => {
                                e.stopPropagation();
                                if (!confirm(`Terbitkan konten "${item.title}" sekarang tanpa menunggu jadwal?`)) return;
                                setBusy(true);
                                const res = await publishNowScheduleAction(item.id);
                                setBusy(false);
                                if (res.success && res.data) {
                                  setEvents((prev) =>
                                    prev.map((ev) =>
                                      ev.id === item.id
                                        ? {
                                            ...ev,
                                            failureReason: undefined,
                                            status: "published",
                                            statusLabel: "Terbit",
                                            executedAt: res.data?.executedAt,
                                          }
                                        : ev
                                    )
                                  );
                                  showToast(`Konten "${item.title}" berhasil dipublikasikan sekarang.`);
                                } else {
                                  showToast(res.error || "Gagal mempublikasikan konten sekarang.", true);
                                }
                              }}
                            >
                              <AdminIcon name="check" className="h-3 w-3" />
                            </button>
                            <button
                              type="button"
                              className="rounded p-1 text-slate-400 hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/40 dark:hover:text-rose-400"
                              title="Batalkan jadwal"
                              aria-label={`Batalkan jadwal ${item.title}`}
                              disabled={busy || item.status !== "scheduled"}
                              onClick={async (e) => {
                                e.stopPropagation();
                                if (!confirm(`Batalkan jadwal publikasi untuk "${item.title}"?`)) return;
                                setBusy(true);
                                const res = await cancelScheduleEventAction(item.id);
                                setBusy(false);
                                if (res.success) {
                                  setEvents((prev) =>
                                    prev.map((ev) =>
                                      ev.id === item.id
                                        ? { ...ev, status: "cancelled", statusLabel: "Dibatalkan" }
                                        : ev
                                    )
                                  );
                                  showToast(`Jadwal "${item.title}" berhasil dibatalkan.`);
                                } else {
                                  showToast(res.error || "Gagal membatalkan jadwal.", true);
                                }
                              }}
                            >
                              <AdminIcon name="x" className="h-3 w-3" />
                            </button>
                          </>
                        )}
                      </div>
                    </li>
                  );
                })}
              </ol>
            )}
          </article>

          {/* Module Filter Card */}
          <article className="cuba-card p-5 shadow-sm">
            <span className="text-[10px] font-black uppercase tracking-wider text-slate-400">
              Filter kalender
            </span>
            <h2 className="mt-1 text-base font-black text-slate-900 dark:text-white">
              Tampilkan agenda
            </h2>

            <div className="mt-4 space-y-4">
              <div>
                <label htmlFor="filter-module" className="admin-label">
                  Modul konten
                </label>
                <CubaSelect2
                  id="filter-module"
                  value={moduleFilter}
                  onChange={(val) => setModuleFilter(val)}
                  searchable={false}
                  placeholder="Semua modul"
                  options={[
                    { value: "all", label: "Semua modul" },
                    { value: "Webinar", label: "Webinar" },
                      { value: "FAQ", label: "FAQ" },
                      { value: "Jalur Belajar", label: "Jalur Belajar" },
                    { value: "Pelatihan", label: "Program Pelatihan" },
                    { value: "Microlearning", label: "Microlearning" },
                    { value: "Pengetahuan", label: "Pusat Pengetahuan" },
                    { value: "Pengumuman", label: "Pengumuman" },
                    { value: "Berita", label: "Berita" },
                  ]}
                />
              </div>

              <div>
                <label htmlFor="filter-date" className="admin-label">
                  Pilih tanggal
                </label>
                <input
                  id="filter-date"
                  type="date"
                  className="admin-input"
                  value={selectedDate}
                  onChange={(e) => {
                    if (e.target.value) {
                      navigateDate(e.target.value);
                    }
                  }}
                />
              </div>
            </div>
          </article>
        </aside>
      </section>

      {/* Modal Dialog: Jadwalkan Konten Baru */}
      {showModal && mounted && createPortal(
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby={`${dialogId}-title`}
          className="fixed inset-0 z-[100] grid place-items-center bg-slate-950/70 p-4 backdrop-blur-md overflow-y-auto animate-in fade-in duration-200"
          onClick={(e) => {
            if (!busy && e.target === e.currentTarget) setShowModal(false);
          }}
          onMouseDown={(e) => {
            if (!busy && e.target === e.currentTarget) setShowModal(false);
          }}
        >
          <div
            className="cuba-card max-h-[90vh] w-full max-w-lg overflow-y-auto p-6 shadow-2xl"
            onClick={(e) => e.stopPropagation()}
            onMouseDown={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between border-b border-slate-100 pb-3 dark:border-slate-800">
              <div>
                <p className="text-xs font-bold text-sky-600 dark:text-sky-400">Manajemen Rilis</p>
                <h2 id={`${dialogId}-title`} className="text-lg font-black text-slate-900 dark:text-white">
                  Jadwalkan Publikasi Konten
                </h2>
              </div>
              <button
                type="button"
                aria-label="Tutup form penjadwalan"
                className="rounded-lg p-1 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"
                onClick={() => setShowModal(false)}
              >
                <AdminIcon name="x" className="h-5 w-5" />
              </button>
            </div>

            {formError && (
              <div role="alert" className="mt-4 admin-alert-error">
                {formError}
              </div>
            )}

            <form onSubmit={handleCreateSubmit} className="mt-5 space-y-4">
              <div>
                <label htmlFor="sched-candidate" className="admin-label">
                  Pilih Konten Siap Terbit (Disetujui)
                </label>
                <CubaSelect2
                  id="sched-candidate"
                  disabled={loadingCandidates}
                  value={selectedCandidateId}
                  onChange={(id) => {
                    setSelectedCandidateId(id);
                    if (!id) {
                      setFormEntityId("");
                      setFormEntityType("");
                      return;
                    }
                    const cand = candidates.find((c) => c.id === id);
                    if (cand) {
                      setFormTitle(cand.title);
                      setFormModule(cand.module);
                      setFormEntityId(cand.id);
                      setFormEntityType(cand.entity_type);
                    }
                  }}
                  searchable={true}
                  searchPlaceholder="Cari konten yang telah disetujui..."
                  placeholder="-- Pilih konten yang telah disetujui --"
                  options={[
                    { value: "", label: "-- Pilih konten yang telah disetujui --" },
                    ...candidates.map((cand) => ({
                      value: cand.id,
                      label: `[${cand.module}] ${cand.title}`,
                      sublabel: "Status: Disetujui",
                    })),
                  ]}
                />
                {!loadingCandidates && candidates.length === 0 && <p className="mt-2 text-xs text-[var(--admin-muted)]">Belum ada konten Disetujui yang belum dijadwalkan (maksimal 20 terbaru per modul). Selesaikan peninjauan melalui <Link href="/dashboard/workflow" className="font-bold underline">Alur Kerja</Link> terlebih dahulu. Webinar dijadwalkan melalui modul Webinar.</p>}
                {loadingCandidates && (
                  <p className="mt-1 text-[10px] text-slate-400">Memuat daftar draf materi...</p>
                )}
              </div>

              <div>
                <label htmlFor="sched-title" className="admin-label">
                  Judul materi / cohort *
                </label>
                <input
                  id="sched-title"
                  required
                  maxLength={160}
                  className="admin-input"
                  placeholder="Contoh: Orientasi ASN 2026 Batch 1"
                  value={formTitle}
                  onChange={(e) => setFormTitle(e.target.value)}
                />
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="sched-module" className="admin-label">
                    Modul
                  </label>
                  <CubaSelect2
                    id="sched-module"
                    disabled={!!formEntityId}
                    value={formModule}
                    onChange={(val) => setFormModule(val as ScheduleModule)}
                    searchable={false}
                    options={[
                      { value: "Webinar", label: "Webinar" },
                      { value: "FAQ", label: "FAQ" },
                      { value: "Jalur Belajar", label: "Jalur Belajar" },
                      { value: "Pelatihan", label: "Pelatihan" },
                      { value: "Microlearning", label: "Microlearning" },
                      { value: "Pengetahuan", label: "Pusat Pengetahuan" },
                      { value: "Pengumuman", label: "Pengumuman" },
                      { value: "Berita", label: "Berita" },
                    ]}
                  />
                  {formModule === "Webinar" && (
                    <p className="mt-1 text-[11px] text-sky-600 dark:text-sky-400 font-medium">
                      Butuh pengaturan Zoom/GMeet, kuota, dan presensi?{" "}
                      <Link href="/dashboard/webinars" className="underline font-bold hover:text-sky-700">
                        Buka Manajemen Webinar ↗
                      </Link>
                    </p>
                  )}
                </div>

                <div>
                  <label htmlFor="sched-cohort" className="admin-label">
                    Label Cohort (opsional)
                  </label>
                  <input
                    id="sched-cohort"
                    className="admin-input"
                    placeholder="Batch 1 - Gelombang A"
                    value={formCohort}
                    onChange={(e) => setFormCohort(e.target.value)}
                  />
                </div>
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="sched-date" className="admin-label">
                    Tanggal Publikasi *
                  </label>
                  <input
                    min={jakartaDate()}
                    id="sched-date"
                    required
                    type="date"
                    className="admin-input"
                    value={formDate}
                    onChange={(e) => setFormDate(e.target.value)}
                  />
                </div>

                <div>
                  <label htmlFor="sched-time" className="admin-label">
                    Waktu (WIB) *
                  </label>
                  <input
                    id="sched-time"
                    required
                    type="time"
                    className="admin-input"
                    value={formTime}
                    onChange={(e) => setFormTime(e.target.value)}
                  />
                </div>
              </div>

              <div>
                <label htmlFor="sched-desc" className="admin-label">
                  Keterangan (opsional)
                </label>
                <textarea
                  id="sched-desc"
                  rows={2}
                  className="admin-input"
                  placeholder="Catatan window publikasi dan penanggung jawab"
                  value={formDesc}
                  onChange={(e) => setFormDesc(e.target.value)}
                />
              </div>

              <div className="mt-6 flex items-center justify-end gap-3 pt-3 border-t border-slate-100 dark:border-slate-800">
                <button
                  type="button"
                  className="admin-button-secondary"
                  onClick={() => setShowModal(false)}
                >
                  Batal
                </button>
                <button
                  type="submit"
                  disabled={busy || loadingCandidates || !selectedCandidateId}
                  className="admin-button"
                >
                  {busy ? "Menyimpan…" : "Simpan Jadwal"}
                </button>
              </div>
            </form>
          </div>
        </div>,
        document.body
      )}
    </div>
  );
}
