"use client";

import { updatePageSelection } from "@/lib/admin-table-model";
import { ContentChangeRequestLink } from "@/components/content-change-request-link";

import { useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import { AdminIcon } from "@/components/admin-icon";
import { CubaSelect2 } from "@/components/cuba-select2";
import { useCubaToast } from "@/components/cuba-toast";

const emptySubscribe = () => () => {};
import type {
  AdminWebinarItem,
  AdminWebinarDetailItem,
  CreateAdminWebinarInput,
  UpdateAdminWebinarInput,
} from "@/types/webinar";
import {
  createAdminWebinarAction,
  getAdminWebinarDetailAction,
  updateAdminWebinarAction,
  deleteAdminWebinarAction,
  updateAttendanceAction,
} from "@/app/actions/webinars";
import { AdminDataTable } from "@/components/admin-data-table";
import { useTableSort } from "@/hooks/use-table-sort";
import { CubaBulkAttendanceModal } from "@/components/webinars/cuba-bulk-attendance-modal";

interface CubaWebinarWorkspaceProps {
  initialWebinars: AdminWebinarItem[];
}

const isSessionExpired = (msg: string) =>
  /sesi|token|unauthorized|401|403|login|kedaluwarsa|konflik/i.test(msg);

const WEBINAR_DRAFT_KEY = "tb_admin_draft_webinar";

function timeStatus(item: AdminWebinarItem) {
  return item.activity_state === "ended" ? "completed" : item.activity_state === "live" ? "in_progress" : item.activity_state || item.status;
}

export function CubaWebinarWorkspace({ initialWebinars }: CubaWebinarWorkspaceProps) {
  const toast = useCubaToast();
  const [webinars, setWebinars] = useState<AdminWebinarItem[]>(initialWebinars);
  const [filter, setFilter] = useState<string>("all");
  const [speakerFilter, setSpeakerFilter] = useState<string>("all");
  const [searchQuery, setSearchQuery] = useState("");
  useEffect(() => {
    const frame = requestAnimationFrame(() => setWebinars(initialWebinars));
    return () => cancelAnimationFrame(frame);
  }, [initialWebinars]);
  const [selectedWebinar, setSelectedWebinar] = useState<AdminWebinarDetailItem | null>(null);
  const [isLoadingDetail, setIsLoadingDetail] = useState(false);
  const [detailTab, setDetailTab] = useState<"info" | "attendance" | "edit">("info");
  const [isBulkAttendanceModalOpen, setIsBulkAttendanceModalOpen] = useState(false);
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);

  // Create Modal State
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [createError, setCreateError] = useState<string | null>(null);
  const [createForm, setCreateForm] = useState<{
    title: string;
    description: string;
    speaker: string;
    starts_at: string;
    ends_at: string;
    capacity: number;
    join_url: string;
    provider: string;
  }>(() => {
    if (typeof window !== "undefined") {
      try {
        const saved = sessionStorage.getItem(WEBINAR_DRAFT_KEY);
        if (saved) {
          const parsed = JSON.parse(saved);
          if (parsed && typeof parsed === "object") return parsed;
        }
      } catch {}
    }
    return {
      title: "",
      description: "",
      speaker: "",
      starts_at: "",
      ends_at: "",
      capacity: 100,
      join_url: "",
      provider: "zoom",
    };
  });

  // Edit State
  const [editForm, setEditForm] = useState<{
    title: string;
    description: string;
    speaker: string;
    starts_at: string;
    ends_at: string;
    capacity: number;
    status: AdminWebinarItem["status"];
    join_url: string;
    recording_url: string;
    provider: string;
  }>({
    title: "",
    description: "",
    speaker: "",
    starts_at: "",
    ends_at: "",
    capacity: 100,
    status: "upcoming",
    join_url: "",
    recording_url: "",
    provider: "zoom",
  });
  const [editError, setEditError] = useState<string | null>(null);
  const [isUpdating, setIsUpdating] = useState(false);

  // Delete Confirm State
  const [deleteConfirmId, setDeleteConfirmId] = useState<number | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);

  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  useEffect(() => {
    if (!isCreateModalOpen && !selectedWebinar && !deleteConfirmId) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        if (deleteConfirmId && !isDeleting) {
          e.preventDefault();
          setDeleteConfirmId(null);
        } else if (isCreateModalOpen && !isSubmitting) {
          e.preventDefault();
          setIsCreateModalOpen(false);
        } else if (selectedWebinar && !isUpdating) {
          e.preventDefault();
          setSelectedWebinar(null);
        }
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [isCreateModalOpen, selectedWebinar, deleteConfirmId, isSubmitting, isUpdating, isDeleting]);

  // Autosave draft webinar to sessionStorage
  useEffect(() => {
    if (!mounted) return;
    try {
      if (createForm.title || createForm.speaker || createForm.join_url) {
        sessionStorage.setItem(WEBINAR_DRAFT_KEY, JSON.stringify(createForm));
      }
    } catch {}
  }, [mounted, createForm]);

  const handleJoinUrlChange = (url: string) => {
    let autoProvider = createForm.provider;
    if (/zoom\.us/i.test(url)) autoProvider = "zoom";
    else if (/meet\.google\.com/i.test(url)) autoProvider = "gmeet";
    else if (/teams\.microsoft\.com/i.test(url)) autoProvider = "teams";
    else if (/webex\.com/i.test(url) || /jitsi|bigbluebutton/i.test(url)) autoProvider = "bigbluebutton";
    setCreateForm((prev) => ({ ...prev, join_url: url, provider: autoProvider }));
  };

  const handleExportAttendanceCsv = () => {
    if (!selectedWebinar || !selectedWebinar.attendees || selectedWebinar.attendees.length === 0) {
      toast.warning("Presensi Kosong", "Belum ada peserta terdaftar dalam sesi ini.");
      return;
    }
    const headers = ["Nama Peserta", "Email", "Status Presensi", "Terdaftar Pada"];
    const rows = selectedWebinar.attendees.map((a) => [
      `"${(a.name || "Peserta").replace(/"/g, '""')}"`,
      `"${(a.email || "").replace(/"/g, '""')}"`,
      `"${a.attendance_state === "present" || a.attendance_state === "attended" ? "Hadir" : a.attendance_state === "absent" ? "Tidak Hadir" : "Terdaftar"}"`,
      `"${a.registered_at || ""}"`,
    ]);
    const csvContent = "\uFEFF" + [headers.join(","), ...rows.map((r) => r.join(","))].join("\r\n");
    const blob = new Blob([csvContent], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.setAttribute("download", `presensi-webinar-${selectedWebinar.id}-${new Date().toISOString().slice(0, 10)}.csv`);
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    URL.revokeObjectURL(url);
    toast.success("Presensi Berhasil Diunduh", `Daftar ${selectedWebinar.attendees.length} peserta telah diekspor.`);
  };

  const speakerOptions = useMemo(() => {
    const list = Array.from(new Set(webinars.map((w) => w.speaker).filter(Boolean)));
    return list.sort((a, b) => a.localeCompare(b, "id"));
  }, [webinars]);

  const filteredWebinars = useMemo(() => {
    return webinars.filter((w) => {
      const matchesFilter = filter === "all" || timeStatus(w) === filter;
      const matchesSpeaker = speakerFilter === "all" || w.speaker === speakerFilter;
      const q = searchQuery.toLowerCase().trim();
      const matchesSearch =
        !q ||
        w.title.toLowerCase().includes(q) ||
        w.speaker.toLowerCase().includes(q) ||
        (w.description || "").toLowerCase().includes(q);
      return matchesFilter && matchesSpeaker && matchesSearch;
    });
  }, [webinars, filter, speakerFilter, searchQuery]);

  const { sortedRows: sortedWebinars, ...sorting } = useTableSort(filteredWebinars, "starts_at", () => setPage(1));
  const safePage = Math.min(page, Math.max(1, Math.ceil(sortedWebinars.length / pageSize)));
  const filteredAndPaged = useMemo(() => {
    const startIndex = (safePage - 1) * pageSize;
    return sortedWebinars.slice(startIndex, startIndex + pageSize);
  }, [sortedWebinars, safePage, pageSize]);

  const isAllSelected = useMemo(() => {
    if (filteredAndPaged.length === 0) return false;
    return filteredAndPaged.every((w) => selectedIds.has(String(w.id)));
  }, [filteredAndPaged, selectedIds]);

  const isSomeSelected = useMemo(() => {
    if (filteredAndPaged.length === 0) return false;
    const count = filteredAndPaged.filter((w) => selectedIds.has(String(w.id))).length;
    return count > 0 && count < filteredAndPaged.length;
  }, [filteredAndPaged, selectedIds]);

  const handleToggleSelectAll = (checked: boolean, visibleIds?: string[]) => {
    const ids = visibleIds ?? filteredAndPaged.map(item => String(item.id));
    setSelectedIds(previous => updatePageSelection(previous, ids, checked));
  };

  const handleToggleRow = (id: string) => {
    const next = new Set(selectedIds);
    if (next.has(id)) {
      next.delete(id);
    } else {
      next.add(id);
    }
    setSelectedIds(next);
  };

  const handleOpenDetail = async (item: AdminWebinarItem) => {
    setSelectedWebinar({ ...item, attendees: [] });
    setDetailTab("info");
    setIsLoadingDetail(true);
    setEditError(null);
    try {
      const res = await getAdminWebinarDetailAction(item.id);
      if (res.success && res.data) {
        setSelectedWebinar(res.data);
        setEditForm({
          title: res.data.title,
          description: res.data.description || "",
          speaker: res.data.speaker,
          starts_at: res.data.starts_at ? new Date(res.data.starts_at).toISOString().slice(0, 16) : "",
          ends_at: res.data.ends_at ? new Date(res.data.ends_at).toISOString().slice(0, 16) : "",
          capacity: res.data.capacity,
          status: res.data.status,
          join_url: res.data.join_url || "",
          recording_url: res.data.recording_url || "",
          provider: res.data.provider || "zoom",
        });
      }
    } catch {
      // Graceful retain base
    } finally {
      setIsLoadingDetail(false);
    }
  };

  const handleCreateWebinar = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsSubmitting(true);
    setCreateError(null);
    try {
      const input: CreateAdminWebinarInput = {
        title: createForm.title,
        description: createForm.description,
        speaker: createForm.speaker,
        starts_at: new Date(createForm.starts_at).toISOString(),
        ends_at: new Date(createForm.ends_at).toISOString(),
        capacity: Number(createForm.capacity),
        join_url: createForm.join_url,
        provider: createForm.provider,
      };
      const res = await createAdminWebinarAction(input);
      if (!res.success || !res.data) {
        setCreateError(res.error || "Gagal menjadwalkan sesi webinar");
        toast.error("Gagal Menjadwalkan Sesi", res.error || "Terjadi kendala saat menjadwalkan webinar.");
        setTimeout(() => {
          document.getElementById("form-error-alert")?.scrollIntoView({ behavior: "smooth", block: "center" });
        }, 50);
        return;
      }
      setWebinars((prev) => [res.data!, ...prev]);
      try {
        sessionStorage.removeItem(WEBINAR_DRAFT_KEY);
      } catch {}
      setIsCreateModalOpen(false);
      setCreateForm({
        title: "",
        description: "",
        speaker: "",
        starts_at: "",
        ends_at: "",
        capacity: 100,
        join_url: "",
        provider: "zoom",
      });
      toast.success("Webinar Berhasil Dijadwalkan", `Sesi "${input.title}" telah dipublikasikan dan siap dihadiri peserta.`);
    } catch (err: any) {
      setCreateError(err.message || "Terjadi kesalahan sistem saat menjadwalkan");
      toast.error("Kesalahan Sistem", err.message || "Gagal memproses sesi webinar.");
      setTimeout(() => {
        document.getElementById("form-error-alert")?.scrollIntoView({ behavior: "smooth", block: "center" });
      }, 50);
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleUpdateWebinar = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedWebinar) return;
    setIsUpdating(true);
    setEditError(null);
    try {
      const input: UpdateAdminWebinarInput = {
        title: editForm.title,
        description: editForm.description,
        speaker: editForm.speaker,
        starts_at: new Date(editForm.starts_at).toISOString(),
        ends_at: new Date(editForm.ends_at).toISOString(),
        capacity: Number(editForm.capacity),
        status: editForm.status,
        join_url: editForm.join_url,
        recording_url: editForm.recording_url,
        provider: editForm.provider,
      };
      const res = await updateAdminWebinarAction(selectedWebinar.id, input);
      if (!res.success || !res.data) {
        setEditError(res.error || "Gagal memperbarui sesi webinar");
        toast.error("Gagal Memperbarui", res.error || "Perubahan webinar tidak dapat disimpan.");
        return;
      }
      setWebinars((prev) => prev.map((w) => (w.id === selectedWebinar.id ? res.data! : w)));
      setSelectedWebinar({ ...selectedWebinar, ...res.data! });
      setDetailTab("info");
      toast.success("Webinar Berhasil Diperbarui", `Informasi sesi "${input.title}" telah berhasil disimpan.`);
    } catch (err: any) {
      setEditError(err.message || "Terjadi kesalahan saat menyimpan perubahan");
      toast.error("Kesalahan Sistem", err.message || "Gagal menyimpan perubahan.");
    } finally {
      setIsUpdating(false);
    }
  };

  const handleDeleteWebinar = async (id: number) => {
    setIsDeleting(true);
    try {
      const res = await deleteAdminWebinarAction(id);
      if (res.success) {
        setWebinars((prev) => prev.filter((w) => w.id !== id));
        setDeleteConfirmId(null);
        if (selectedWebinar?.id === id) {
          setSelectedWebinar(null);
        }
        toast.success("Webinar Berhasil Dihapus", "Sesi webinar dan data terkait telah dihapus secara permanen.");
      } else {
        toast.error("Gagal Menghapus", res.error || "Webinar tidak dapat dihapus.");
      }
    } catch (err: any) {
      toast.error("Kesalahan Sistem", err.message || "Gagal menghapus webinar.");
    } finally {
      setIsDeleting(false);
    }
  };

  const handleToggleAttendance = async (attendeeUserId: string, currentStatus: string) => {
    if (!selectedWebinar) return;
    const newStatus = currentStatus === "present" || currentStatus === "attended" ? "registered" : "attended";
    try {
      const res = await updateAttendanceAction(selectedWebinar.id, attendeeUserId, newStatus);
      if (res.success) {
        setSelectedWebinar({
          ...selectedWebinar,
          attendees: (selectedWebinar.attendees || []).map((a) =>
            a.user_id === attendeeUserId ? { ...a, attendance_state: newStatus === "attended" ? "present" : "registered" } : a
          ),
        });
        toast.success("Presensi Diperbarui", `Status kehadiran peserta berhasil diubah menjadi ${newStatus === "attended" ? "Hadir" : "Belum Hadir"}.`);
      } else {
        toast.error("Presensi Gagal", res.error || "Tidak dapat mengubah status kehadiran.");
      }
    } catch (err: any) {
      toast.error("Kesalahan Sistem", err.message || "Gagal memperbarui presensi.");
    }
  };

  const handleBulkAttendanceSuccess = (updatedUserIds: string[]) => {
    if (!selectedWebinar) return;
    const updatedSet = new Set(updatedUserIds);
    setSelectedWebinar({
      ...selectedWebinar,
      attendees: (selectedWebinar.attendees || []).map((a) =>
        updatedSet.has(a.user_id || a.id || "")
          ? { ...a, attendance_state: "present" }
          : a
      ),
    });
  };

  const totalCapacity = webinars.reduce((sum, w) => sum + w.capacity, 0);
  const totalEnrolled = webinars.reduce((sum, w) => sum + w.enrolled_count, 0);
  const upcomingCount = webinars.filter((w) => timeStatus(w) === "upcoming").length;

  return (
    <div className="space-y-6" data-cuba-component="webinar-workspace">
      <ContentChangeRequestLink entityType="webinar" entityId={selectedWebinar?.id} />
      {/* Top Metric Cards */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div className="admin-card p-5">
          <p className="text-xs font-semibold text-slate-500 dark:text-slate-400">Total Sesi Live</p>
          <p className="mt-2 text-2xl font-black text-slate-900 dark:text-white">{webinars.length}</p>
          <p className="mt-1 text-xs text-sky-600 dark:text-sky-400 font-medium">Manajemen Mandiri (LXP Native)</p>
        </div>
        <div className="admin-card p-5">
          <p className="text-xs font-semibold text-slate-500 dark:text-slate-400">Sesi Mendatang</p>
          <p className="mt-2 text-2xl font-black text-sky-600 dark:text-sky-400">{upcomingCount}</p>
          <p className="mt-1 text-xs text-slate-500 dark:text-slate-400 font-medium">Dalam 30 hari ke depan</p>
        </div>
        <div className="admin-card p-5">
          <p className="text-xs font-semibold text-slate-500 dark:text-slate-400">Total Pendaftar</p>
          <p className="mt-2 text-2xl font-black text-emerald-600 dark:text-emerald-400">{totalEnrolled}</p>
          <p className="mt-1 text-xs text-slate-500 dark:text-slate-400 font-medium">Dari {totalCapacity} kapasitas kursi</p>
        </div>
        <div className="admin-card p-5">
          <p className="text-xs font-semibold text-slate-500 dark:text-slate-400">Basis Data Persisten</p>
          <div className="mt-2 flex items-center gap-2">
            <span className="h-2.5 w-2.5 rounded-full bg-emerald-500" />
            <span className="text-sm font-bold text-slate-800 dark:text-slate-200">PostgreSQL Riil</span>
          </div>
          <p className="mt-1 text-xs text-slate-500 dark:text-slate-400 font-medium">Tersimpan Permanen</p>
        </div>
      </div>

      {/* Filter and Action Bar */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-3">
          <div className="flex items-center gap-2">
            <label htmlFor="webinar-speaker-filter" className="text-xs font-semibold text-slate-600 dark:text-slate-400">
              Narasumber:
            </label>
            <CubaSelect2
              id="webinar-speaker-filter"
              value={speakerFilter}
              onChange={(val) => {
                setSpeakerFilter(val);
                setPage(1);
              }}
              searchable={speakerOptions.length > 5}
              searchPlaceholder="Cari narasumber..."
              className="w-56"
              triggerClassName="!py-1.5 !text-xs rounded-lg"
              options={[
                { value: "all", label: "Semua Narasumber" },
                ...speakerOptions.map((spk) => ({ value: spk, label: spk })),
              ]}
            />
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Link
            href="/dashboard/schedule?module=Webinar"
            className="admin-button-secondary text-xs inline-flex items-center gap-1.5"
            title="Lihat seluruh jadwal platform di Kalender Terpadu"
          >
            <AdminIcon name="calendar" className="h-3.5 w-3.5" />
            Lihat di Kalender Platform ↗
          </Link>
          <button
            type="button"
            onClick={() => {
              setCreateError(null);
              setIsCreateModalOpen(true);
            }}
            className="admin-button text-xs font-bold inline-flex items-center gap-2 shadow-sm"
          >
            <AdminIcon name="plus" className="h-4 w-4" />
            Jadwalkan Webinar Baru
          </button>
        </div>
      </div>

      {/* Main Admin Data Table */}
      <AdminDataTable
        title="Daftar Sesi Webinar"
        {...sorting}
        description="Kelola jadwal, kapasitas peserta, narasumber, dan status siaran webinar platform."
        itemCount={filteredAndPaged.length}
        headers={[
          { label: "Topik Webinar", key: "title", sortable: true },
          { label: "Narasumber", key: "speaker", sortable: true },
          { label: "Jadwal (WIB)", key: "starts_at", sortable: true },
          { label: "Peserta", key: "capacity", sortable: true },
          { label: "Status", key: "status", sortable: true },
          { label: "Aksi", key: "actions", align: "right" },
        ]}
        emptyState="Belum ada sesi webinar pada filter ini."
        searchQuery={searchQuery}
        onSearchChange={(q) => {
          setSearchQuery(q);
          setPage(1);
        }}
        searchPlaceholder="Cari topik atau narasumber…"
        statusFilter={filter}
        statusOptions={[
          { value: "all", label: "Semua Status" },
          { value: "upcoming", label: "Akan Datang" },
          { value: "in_progress", label: "Sedang Berlangsung" },
          { value: "completed", label: "Selesai" },
          { value: "cancelled", label: "Dibatalkan" },
        ]}
        onStatusFilterChange={(s) => {
          setFilter(s);
          setPage(1);
        }}
        selectable={true}
        isAllSelected={isAllSelected}
        isSomeSelected={isSomeSelected}
        onToggleSelectAll={handleToggleSelectAll}
        page={safePage}
        pageSize={pageSize}
        total={filteredWebinars.length}
        onPageChange={setPage}
        onPageSizeChange={(size) => {
          setPageSize(size);
          setPage(1);
        }}
        pageSizeOptions={[10, 25, 50]}
      >
        {filteredAndPaged.map((item) => {
          const isChecked = selectedIds.has(String(item.id));
          return (
            <tr
              key={item.id}
              className={`hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors ${
                isChecked ? "bg-sky-50/40 dark:bg-sky-950/20" : ""
              }`}
            >
              <td className="w-10 px-4 py-3.5 text-center">
                <input
                  type="checkbox"
                  className="cuba-checkbox h-4 w-4 rounded border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-sky-600 focus:ring-sky-500 cursor-pointer"
                  checked={isChecked}
                  onChange={() => handleToggleRow(String(item.id))}
                  aria-label={`Pilih webinar ${item.title}`}
                />
              </td>
              <td className="px-6 py-4">
                <p className="font-bold text-slate-900 dark:text-white">{item.title}</p>
                <p className="line-clamp-1 text-xs text-slate-500 dark:text-slate-400 mt-0.5">
                  {item.description}
                </p>
              </td>
              <td className="px-6 py-4 text-xs font-medium text-slate-700 dark:text-slate-300">
                {item.speaker}
              </td>
              <td className="px-6 py-4 text-xs text-slate-600 dark:text-slate-400 whitespace-nowrap">
                {new Date(item.starts_at).toLocaleDateString("id-ID", {
                  day: "numeric",
                  month: "short",
                  year: "numeric",
                  hour: "2-digit",
                  minute: "2-digit",
                })}
              </td>
              <td className="px-6 py-4 whitespace-nowrap">
                <div className="flex items-center gap-2">
                  <div className="h-1.5 w-16 overflow-hidden rounded-full bg-slate-200 dark:bg-slate-700">
                    <div
                      className="h-full bg-sky-500 rounded-full"
                      style={{
                        width: `${Math.min(
                          100,
                          Math.round((item.enrolled_count / item.capacity) * 100)
                        )}%`,
                      }}
                    />
                  </div>
                  <span className="text-xs font-bold text-slate-700 dark:text-slate-300">
                    {item.enrolled_count}/{item.capacity}
                  </span>
                </div>
              </td>
              <td className="px-6 py-4 whitespace-nowrap">
                <span
                  className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                    timeStatus(item) === "upcoming"
                      ? "bg-sky-50 text-sky-700 border border-sky-200 dark:bg-sky-950/40 dark:text-sky-300 dark:border-sky-800"
                      : timeStatus(item) === "in_progress"
                      ? "bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-800"
                      : timeStatus(item) === "cancelled"
                      ? "bg-rose-50 text-rose-700 border border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-800"
                      : "bg-slate-100 text-slate-600 border border-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:border-slate-700"
                  }`}
                >
                  {item.activity_label || (timeStatus(item) === "upcoming"
                    ? "Akan Datang"
                    : timeStatus(item) === "in_progress"
                    ? "Live"
                    : timeStatus(item) === "cancelled"
                    ? "Dibatalkan"
                    : "Periode Selesai")}
                </span>
              </td>
              <td className="px-6 py-4 text-right whitespace-nowrap space-x-2">
                <button
                  type="button"
                  onClick={() => handleOpenDetail(item)}
                  className="rounded-lg border border-sky-200 bg-sky-50 px-3 py-1 text-xs font-bold text-sky-700 hover:bg-sky-100 dark:border-sky-800 dark:bg-sky-950/50 dark:text-sky-300 dark:hover:bg-sky-900/60"
                >
                  Kelola & Detail
                </button>
                <button
                  type="button"
                  onClick={() => setDeleteConfirmId(item.id)}
                  className="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-bold text-rose-700 hover:bg-rose-100 dark:border-rose-900/60 dark:bg-rose-950/50 dark:text-rose-300"
                  title="Hapus / Batalkan Sesi"
                >
                  Hapus
                </button>
              </td>
            </tr>
          );
        })}
      </AdminDataTable>

      {/* Standard Cuba Create Modal */}
      {isCreateModalOpen && mounted && createPortal(
        <div
          role="dialog"
          aria-modal="true"
          className="fixed inset-0 z-[100] grid place-items-center bg-slate-950/70 p-4 backdrop-blur-md overflow-y-auto animate-in fade-in duration-200"
          onClick={(e) => {
            if (e.target === e.currentTarget && !isSubmitting) setIsCreateModalOpen(false);
          }}
          onMouseDown={(e) => {
            if (e.target === e.currentTarget && !isSubmitting) setIsCreateModalOpen(false);
          }}
        >
          <div
            className="cuba-card max-h-[90vh] w-full max-w-xl overflow-y-auto p-6 shadow-2xl rounded-2xl border border-slate-200 dark:border-slate-800"
            onClick={(e) => e.stopPropagation()}
            onMouseDown={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between border-b border-slate-100 pb-3 dark:border-slate-800">
              <div>
                <p className="text-xs font-bold text-sky-600 dark:text-sky-400">Manajemen Webinar</p>
                <h2 className="text-lg font-black text-slate-900 dark:text-white">Jadwalkan Sesi Webinar Baru</h2>
                <p className="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
                  Isi formulir sesi tatap muka interaktif LXP Teman Belajar.
                </p>
              </div>
              <button
                type="button"
                onClick={() => setIsCreateModalOpen(false)}
                className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800 dark:hover:text-slate-200 transition"
                disabled={isSubmitting}
                aria-label="Tutup modal"
              >
                <AdminIcon name="x" className="h-5 w-5" />
              </button>
            </div>

            {createError && (
              <div id="form-error-alert" className="mt-4 rounded-xl border border-rose-200 bg-rose-50/90 p-4 dark:border-rose-900/50 dark:bg-rose-950/40 text-xs text-rose-800 dark:text-rose-300">
                <p className="font-bold flex items-center gap-1.5">⚠️ Gagal Menyimpan:</p>
                <p className="mt-1">{createError}</p>
                {isSessionExpired(createError) && (
                  <button
                    type="button"
                    onClick={() => window.location.reload()}
                    className="mt-2 inline-flex items-center gap-1.5 rounded-lg border border-sky-300 bg-white px-2.5 py-1 text-xs font-bold text-sky-700 hover:bg-sky-50 shadow-sm dark:border-sky-700 dark:bg-slate-900 dark:text-sky-300"
                  >
                    Muat Ulang Halaman & Masuk Ulang
                  </button>
                )}
              </div>
            )}

            <form onSubmit={handleCreateWebinar} className="mt-4 space-y-4">
              <div>
                <label className="admin-label">
                  Topik / Judul Webinar <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  required
                  value={createForm.title}
                  onChange={(e) => setCreateForm({ ...createForm, title: e.target.value })}
                  placeholder="Contoh: Best Practices Keamanan Siber Cloud"
                  className="admin-input"
                />
              </div>

              <div>
                <label className="admin-label">
                  Ringkasan / Deskripsi Sesi
                </label>
                <textarea
                  rows={3}
                  value={createForm.description}
                  onChange={(e) => setCreateForm({ ...createForm, description: e.target.value })}
                  placeholder="Penjelasan ringkas materi dan tujuan sesi webinar…"
                  className="admin-input"
                />
              </div>

              <div>
                <label className="admin-label">
                  Nama Narasumber <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  required
                  value={createForm.speaker}
                  onChange={(e) => setCreateForm({ ...createForm, speaker: e.target.value })}
                  placeholder="Nama lengkap dan gelar narasumber"
                  className="admin-input"
                />
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label className="admin-label">
                    Waktu Mulai (WIB) <span className="text-rose-500">*</span>
                  </label>
                  <input
                    type="datetime-local"
                    required
                    value={createForm.starts_at}
                    onChange={(e) => setCreateForm({ ...createForm, starts_at: e.target.value })}
                    className="admin-input"
                  />
                </div>
                <div>
                  <label className="admin-label">
                    Waktu Selesai (WIB) <span className="text-rose-500">*</span>
                  </label>
                  <input
                    type="datetime-local"
                    required
                    value={createForm.ends_at}
                    onChange={(e) => setCreateForm({ ...createForm, ends_at: e.target.value })}
                    className="admin-input"
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label className="admin-label">
                    Platform Telekonferensi <span className="text-rose-500">*</span>
                  </label>
                  <CubaSelect2
                    id="create-webinar-provider"
                    value={createForm.provider}
                    onChange={(val) => setCreateForm({ ...createForm, provider: val })}
                    searchable={false}
                    options={[
                      { value: "zoom", label: "Zoom (Gratis / Berbayar)" },
                      { value: "gmeet", label: "Google Meet" },
                      { value: "teams", label: "Microsoft Teams" },
                      { value: "bigbluebutton", label: "BigBlueButton / Jitsi" },
                      { value: "other", label: "Platform Lainnya / Manual Link" },
                    ]}
                  />
                </div>
                <div>
                  <label className="admin-label">
                    Kapasitas Kursi <span className="text-rose-500">*</span>
                  </label>
                  <input
                    type="number"
                    min={1}
                    max={1000}
                    required
                    value={createForm.capacity}
                    onChange={(e) => setCreateForm({ ...createForm, capacity: Number(e.target.value) })}
                    className="admin-input"
                  />
                </div>
              </div>

              <div>
                <label className="admin-label">
                  Tautan Masuk Sesi (Join URL) <span className="text-rose-500">*</span>
                </label>
                <input
                  type="url"
                  required
                  value={createForm.join_url}
                  onChange={(e) => handleJoinUrlChange(e.target.value)}
                  placeholder={
                    createForm.provider === "zoom"
                      ? "https://zoom.us/j/... (atau link personal room)"
                      : createForm.provider === "gmeet"
                      ? "https://meet.google.com/xxx-xxxx-xxx"
                      : createForm.provider === "teams"
                      ? "https://teams.microsoft.com/l/meetup-join/..."
                      : "https://..."
                  }
                  className="admin-input font-mono"
                />
                <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  {createForm.provider === "zoom" && "💡 Panduan: Jika akun Zoom Gratis, atur durasi maks 40 menit & kuota maks 100 kursi. Akun Zoom Pro/Business mendukung 300–1000 kursi."}
                  {createForm.provider === "gmeet" && "💡 Panduan: Salin tautan rapat dari Google Calendar atau aplikasi Google Meet."}
                  {createForm.provider === "teams" && "💡 Panduan: Salin tautan undangan rapat dari Microsoft Teams."}
                  {createForm.provider === "bigbluebutton" && "💡 Panduan: Salin URL ruang konferensi BigBlueButton atau Jitsi."}
                  {createForm.provider === "other" && "💡 Panduan: Tempelkan tautan webinar, Cisco Webex, atau tautan siaran langsung YouTube Live."}
                </p>
              </div>

              <div className="flex justify-end items-center gap-3 pt-4 border-t border-slate-100 dark:border-slate-800">
                <button
                  type="button"
                  onClick={() => setIsCreateModalOpen(false)}
                  className="admin-button-secondary text-xs"
                  disabled={isSubmitting}
                >
                  Batal
                </button>
                <button
                  type="submit"
                  className="admin-button text-xs font-bold shadow-sm"
                  disabled={isSubmitting}
                >
                  {isSubmitting ? "Menyimpan…" : "Jadwalkan Webinar"}
                </button>
              </div>
            </form>
          </div>
        </div>,
        document.body
      )}

      {/* Enhanced Detail & Edit Modal */}
      {selectedWebinar && mounted && createPortal(
        <div
          role="dialog"
          aria-modal="true"
          className="fixed inset-0 z-[100] grid place-items-center bg-slate-950/70 p-4 backdrop-blur-md overflow-y-auto animate-in fade-in duration-200"
          onClick={(e) => {
            if (e.target === e.currentTarget && !isUpdating) setSelectedWebinar(null);
          }}
          onMouseDown={(e) => {
            if (e.target === e.currentTarget && !isUpdating) setSelectedWebinar(null);
          }}
        >
          <div
            className="cuba-card max-h-[90vh] w-full max-w-xl overflow-y-auto p-6 shadow-2xl rounded-2xl border border-slate-200 dark:border-slate-800"
            onClick={(e) => e.stopPropagation()}
            onMouseDown={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between border-b border-slate-100 pb-3 dark:border-slate-800">
              <div>
                <p className="text-xs font-bold text-sky-600 dark:text-sky-400">
                  Detail Sesi Webinar #{selectedWebinar.id}
                </p>
                <h2 className="text-lg font-black text-slate-900 dark:text-white mt-0.5">{selectedWebinar.title}</h2>
              </div>
              <button
                type="button"
                onClick={() => setSelectedWebinar(null)}
                className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800 dark:hover:text-slate-200 transition"
                disabled={isUpdating}
                aria-label="Tutup modal"
              >
                <AdminIcon name="x" className="h-5 w-5" />
              </button>
            </div>
            <ContentChangeRequestLink entityType="webinar" entityId={selectedWebinar.id} />

            {/* Modal Tabs */}
            <div className="flex border-b border-slate-200 dark:border-slate-800 text-xs font-bold">
              <button
                type="button"
                onClick={() => setDetailTab("info")}
                className={`py-2 px-4 border-b-2 transition-colors ${
                  detailTab === "info"
                    ? "border-sky-600 text-sky-600 dark:border-sky-400 dark:text-sky-400"
                    : "border-transparent text-slate-500 hover:text-slate-800 dark:hover:text-slate-300"
                }`}
              >
                Ringkasan Sesi
              </button>
              <button
                type="button"
                onClick={() => setDetailTab("attendance")}
                className={`py-2 px-4 border-b-2 transition-colors ${
                  detailTab === "attendance"
                    ? "border-sky-600 text-sky-600 dark:border-sky-400 dark:text-sky-400"
                    : "border-transparent text-slate-500 hover:text-slate-800 dark:hover:text-slate-300"
                }`}
              >
                Kehadiran Peserta ({selectedWebinar.attendees?.length || selectedWebinar.enrolled_count})
              </button>
              <button
                type="button"
                onClick={() => setDetailTab("edit")}
                className={`py-2 px-4 border-b-2 transition-colors ${
                  detailTab === "edit"
                    ? "border-sky-600 text-sky-600 dark:border-sky-400 dark:text-sky-400"
                    : "border-transparent text-slate-500 hover:text-slate-800 dark:hover:text-slate-300"
                }`}
              >
                Sunting Sesi
              </button>
            </div>

            {isLoadingDetail ? (
              <div className="py-8 text-center text-xs text-slate-500">Memuat rincian sesi…</div>
            ) : detailTab === "info" ? (
              <div className="space-y-4">
                <p className="text-sm text-slate-600 dark:text-slate-300">{selectedWebinar.description}</p>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
                  <div className="rounded-lg bg-slate-50 p-3 dark:bg-slate-900/50">
                    <p className="text-slate-500 dark:text-slate-400 font-semibold">Narasumber</p>
                    <p className="text-slate-900 dark:text-white font-bold mt-1">{selectedWebinar.speaker}</p>
                  </div>
                  <div className="rounded-lg bg-slate-50 p-3 dark:bg-slate-900/50">
                    <p className="text-slate-500 dark:text-slate-400 font-semibold">Waktu Pelaksanaan</p>
                    <p className="text-slate-900 dark:text-white font-bold mt-1">
                      {new Date(selectedWebinar.starts_at).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" })} •{" "}
                      {new Date(selectedWebinar.starts_at).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit" })} - {new Date(selectedWebinar.ends_at).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit" })} WIB
                    </p>
                  </div>
                  <div className="rounded-lg bg-slate-50 p-3 dark:bg-slate-900/50">
                    <p className="text-slate-500 dark:text-slate-400 font-semibold">Kapasitas Kursi</p>
                    <p className="text-slate-900 dark:text-white font-bold mt-1">
                      {selectedWebinar.enrolled_count} / {selectedWebinar.capacity} Kursi Terisi
                    </p>
                  </div>
                  <div className="rounded-lg bg-slate-50 p-3 dark:bg-slate-900/50">
                    <p className="text-slate-500 dark:text-slate-400 font-semibold">Status Sesi</p>
                    <p className="text-sky-600 dark:text-sky-400 font-bold mt-1 uppercase">
                      {selectedWebinar.status}
                    </p>
                  </div>
                </div>

                {selectedWebinar.join_url && (
                  <div className="rounded-xl border border-sky-200 bg-sky-50/80 p-3.5 dark:border-sky-900/60 dark:bg-sky-950/40 flex flex-wrap items-center justify-between gap-3 text-xs">
                    <div className="min-w-0 flex-1">
                      <p className="font-bold text-sky-950 dark:text-sky-200 flex items-center gap-1.5">
                        <span className="h-2 w-2 rounded-full bg-emerald-500 animate-pulse" />
                        Tautan Ruang Pertemuan ({selectedWebinar.provider.toUpperCase()}):
                      </p>
                      <a
                        href={selectedWebinar.join_url}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="mt-1 block font-mono text-sky-700 underline dark:text-sky-300 truncate"
                      >
                        {selectedWebinar.join_url}
                      </a>
                    </div>
                    <a
                      href={selectedWebinar.join_url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="inline-flex items-center gap-1.5 rounded-lg bg-sky-600 px-3 py-1.5 text-xs font-bold text-white shadow-sm hover:bg-sky-700 transition shrink-0"
                    >
                      Buka Ruang Sesi (Host) ↗
                    </a>
                  </div>
                )}

                {selectedWebinar.recording_url && (
                  <div className="rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-xs dark:border-emerald-900/50 dark:bg-emerald-950/30">
                    <p className="font-semibold text-emerald-800 dark:text-emerald-300">Tautan Rekaman Sesi Tersedia:</p>
                    <a
                      href={selectedWebinar.recording_url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="mt-1 block font-mono text-emerald-700 underline dark:text-emerald-400 truncate"
                    >
                      {selectedWebinar.recording_url}
                    </a>
                  </div>
                )}

                <div className="flex justify-between items-center pt-4 border-t border-slate-100 dark:border-slate-800">
                  <button
                    type="button"
                    onClick={() => setDeleteConfirmId(selectedWebinar.id)}
                    className="text-xs font-bold text-rose-600 hover:text-rose-800 dark:text-rose-400"
                  >
                    Hapus Sesi Ini
                  </button>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => setDetailTab("edit")}
                      className="admin-button text-xs font-bold"
                    >
                      Sunting Sesi
                    </button>
                    <button
                      type="button"
                      onClick={() => setSelectedWebinar(null)}
                      className="admin-button-secondary text-xs"
                    >
                      Tutup
                    </button>
                  </div>
                </div>
              </div>
            ) : detailTab === "attendance" ? (
              <div className="space-y-4">
                {(() => {
                  const atts = selectedWebinar.attendees || [];
                  const totalAtts = atts.length;
                  const presentCount = atts.filter((a) => a.attendance_state === "present" || a.attendance_state === "attended").length;
                  const absentCount = totalAtts - presentCount;
                  const rate = totalAtts > 0 ? Math.round((presentCount / totalAtts) * 100) : 0;
                  return (
                    <div className="grid grid-cols-2 sm:grid-cols-4 gap-2 text-center">
                      <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-2.5 dark:border-slate-800 dark:bg-slate-900/50">
                        <p className="text-[10px] text-slate-500 dark:text-slate-400 font-semibold">Total Pendaftar</p>
                        <p className="text-sm font-black text-slate-800 dark:text-slate-100 mt-0.5">{totalAtts}</p>
                      </div>
                      <div className="rounded-lg border border-emerald-200 bg-emerald-50/60 p-2.5 dark:border-emerald-900/40 dark:bg-emerald-950/30">
                        <p className="text-[10px] text-emerald-700 dark:text-emerald-400 font-semibold">Telah Hadir</p>
                        <p className="text-sm font-black text-emerald-700 dark:text-emerald-300 mt-0.5">{presentCount}</p>
                      </div>
                      <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-2.5 dark:border-slate-800 dark:bg-slate-900/50">
                        <p className="text-[10px] text-slate-500 dark:text-slate-400 font-semibold">Belum Hadir</p>
                        <p className="text-sm font-black text-slate-600 dark:text-slate-300 mt-0.5">{absentCount}</p>
                      </div>
                      <div className="rounded-lg border border-sky-200 bg-sky-50/60 p-2.5 dark:border-sky-900/40 dark:bg-sky-950/30">
                        <p className="text-[10px] text-sky-700 dark:text-sky-400 font-semibold">Tingkat Hadir</p>
                        <p className="text-sm font-black text-sky-700 dark:text-sky-300 mt-0.5">{rate}%</p>
                      </div>
                    </div>
                  );
                })()}

                <div className="flex flex-wrap items-center justify-between gap-2">
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    Daftar peserta yang mendaftar ke sesi ini. Anda dapat menandai presensi kehadiran secara manual atau impor massal CSV di bawah ini.
                  </p>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => setIsBulkAttendanceModalOpen(true)}
                      className="inline-flex items-center gap-1.5 rounded-lg bg-sky-600 px-3 py-1.5 text-xs font-bold text-white hover:bg-sky-500 shadow-sm transition"
                    >
                      <AdminIcon name="upload" className="h-3.5 w-3.5" />
                      <span>Impor Presensi CSV</span>
                    </button>
                    {selectedWebinar.attendees && selectedWebinar.attendees.length > 0 && (
                      <button
                        type="button"
                        onClick={handleExportAttendanceCsv}
                        className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 px-3 py-1.5 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 shadow-sm transition"
                      >
                        <AdminIcon name="download" className="h-3.5 w-3.5" />
                        <span>Unduh Presensi CSV</span>
                      </button>
                    )}
                  </div>
                </div>

                {selectedWebinar.attendees && selectedWebinar.attendees.length > 0 ? (
                  <div className="rounded-lg border border-slate-200 dark:border-slate-800 overflow-hidden">
                    <AdminDataTable title="Presensi peserta" itemCount={selectedWebinar.attendees.length} headers={[{key: "name", label: "Nama Peserta"}, {key: "status", label: "Status Presensi"}, {key: "actions", label: "Aksi", align: "right"}]}>
                        {selectedWebinar.attendees.map((att, idx) => (
                          <tr key={idx} className="hover:bg-slate-50/50 dark:hover:bg-slate-800/30">
                            <td className="px-3 py-2 font-medium text-slate-800 dark:text-slate-200">
                              {att.name || "Peserta"}
                              <span className="block text-[11px] text-slate-500">{att.email}</span>
                            </td>
                            <td className="px-3 py-2">
                              <span
                                className={`inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-bold ${
                                  att.attendance_state === "present" || att.attendance_state === "attended"
                                    ? "bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300"
                                    : att.attendance_state === "absent"
                                    ? "bg-rose-50 text-rose-700 dark:bg-rose-950/40 dark:text-rose-300"
                                    : "bg-sky-50 text-sky-700 dark:bg-sky-950/40 dark:text-sky-300"
                                }`}
                              >
                                {att.attendance_state === "present" || att.attendance_state === "attended"
                                  ? "Hadir"
                                  : att.attendance_state === "absent"
                                  ? "Tidak Hadir"
                                  : "Terdaftar"}
                              </span>
                            </td>
                            <td className="px-3 py-2 text-right">
                              <button
                                type="button"
                                onClick={() => handleToggleAttendance(att.user_id || "", att.attendance_state)}
                                className="rounded px-2 py-1 text-[11px] font-bold border border-slate-200 bg-white hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:hover:bg-slate-700"
                              >
                                {att.attendance_state === "present" || att.attendance_state === "attended" ? "Set Belum Hadir" : "Tandai Hadir"}
                              </button>
                            </td>
                          </tr>
                        ))}
                    </AdminDataTable>
                  </div>
                ) : (
                  <p className="text-xs text-slate-500 italic py-4 text-center">Belum ada peserta yang mendaftar ke sesi ini.</p>
                )}

                <div className="flex justify-end pt-2">
                  <button
                    type="button"
                    onClick={() => setSelectedWebinar(null)}
                    className="admin-button-secondary text-xs"
                  >
                    Tutup
                  </button>
                </div>
              </div>
            ) : (
              /* Edit Tab */
              <form onSubmit={handleUpdateWebinar} className="space-y-4">
                {editError && (
                  <div className="rounded-xl border border-rose-200 bg-rose-50/90 p-3 text-xs text-rose-800 dark:border-rose-900/50 dark:bg-rose-950/40">
                    <p className="font-bold">⚠️ Gagal Memperbarui:</p>
                    <p className="mt-0.5">{editError}</p>
                  </div>
                )}

                <div>
                  <label className="admin-label">
                    Topik / Judul Webinar <span className="text-rose-500">*</span>
                  </label>
                  <input
                    type="text"
                    required
                    value={editForm.title}
                    onChange={(e) => setEditForm({ ...editForm, title: e.target.value })}
                    className="admin-input"
                  />
                </div>

                <div>
                  <label className="admin-label">
                    Ringkasan / Deskripsi Sesi
                  </label>
                  <textarea
                    rows={2}
                    value={editForm.description}
                    onChange={(e) => setEditForm({ ...editForm, description: e.target.value })}
                    className="admin-input"
                  />
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <div>
                    <label className="admin-label">
                      Narasumber <span className="text-rose-500">*</span>
                    </label>
                    <input
                      type="text"
                      required
                      value={editForm.speaker}
                      onChange={(e) => setEditForm({ ...editForm, speaker: e.target.value })}
                      className="admin-input"
                    />
                  </div>
                  <div>
                    <label className="admin-label">
                      Status Sesi
                    </label>
                    <CubaSelect2
                      id="edit-webinar-status"
                      value={editForm.status}
                      onChange={(val) => setEditForm({ ...editForm, status: val as any })}
                      searchable={false}
                      options={[
                        { value: "upcoming", label: "Akan Datang (Upcoming)" },
                        { value: "in_progress", label: "Sedang Berlangsung (Live)" },
                        { value: "completed", label: "Selesai (Completed)" },
                        { value: "cancelled", label: "Dibatalkan (Cancelled)" },
                      ]}
                    />
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <div>
                    <label className="admin-label">
                      Waktu Mulai
                    </label>
                    <input
                      type="datetime-local"
                      required
                      value={editForm.starts_at}
                      onChange={(e) => setEditForm({ ...editForm, starts_at: e.target.value })}
                      className="admin-input"
                    />
                  </div>
                  <div>
                    <label className="admin-label">
                      Waktu Selesai
                    </label>
                    <input
                      type="datetime-local"
                      required
                      value={editForm.ends_at}
                      onChange={(e) => setEditForm({ ...editForm, ends_at: e.target.value })}
                      className="admin-input"
                    />
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <div>
                    <label className="admin-label">
                      Platform Telekonferensi
                    </label>
                    <CubaSelect2
                      id="edit-webinar-provider"
                      value={editForm.provider}
                      onChange={(val) => setEditForm({ ...editForm, provider: val })}
                      searchable={false}
                      options={[
                        { value: "zoom", label: "Zoom (Gratis / Berbayar)" },
                        { value: "gmeet", label: "Google Meet" },
                        { value: "teams", label: "Microsoft Teams" },
                        { value: "bigbluebutton", label: "BigBlueButton / Jitsi" },
                        { value: "other", label: "Platform Lainnya / Manual Link" },
                      ]}
                    />
                  </div>
                  <div>
                    <label className="admin-label">
                      Kapasitas Kursi
                    </label>
                    <input
                      type="number"
                      min={1}
                      max={1000}
                      required
                      value={editForm.capacity}
                      onChange={(e) => setEditForm({ ...editForm, capacity: Number(e.target.value) })}
                      className="admin-input"
                    />
                  </div>
                </div>

                <div>
                  <label className="admin-label">
                    Tautan Masuk Sesi (Join URL)
                  </label>
                  <input
                    type="url"
                    value={editForm.join_url}
                    onChange={(e) => setEditForm({ ...editForm, join_url: e.target.value })}
                    placeholder={
                      editForm.provider === "zoom"
                        ? "https://zoom.us/j/... (atau link personal room)"
                        : editForm.provider === "gmeet"
                        ? "https://meet.google.com/xxx-xxxx-xxx"
                        : editForm.provider === "teams"
                        ? "https://teams.microsoft.com/l/meetup-join/..."
                        : "https://..."
                    }
                    className="admin-input font-mono"
                  />
                  <p className="mt-1 text-[11px] text-slate-500 dark:text-slate-400">
                    {editForm.provider === "zoom" && "💡 Panduan: Jika akun Zoom Gratis, atur durasi maks 40 menit & kuota maks 100 kursi."}
                    {editForm.provider === "gmeet" && "💡 Panduan: Salin tautan rapat dari Google Calendar atau Google Meet."}
                    {editForm.provider === "teams" && "💡 Panduan: Salin tautan rapat dari Microsoft Teams."}
                    {editForm.provider === "other" && "💡 Panduan: Tempelkan tautan webinar atau YouTube Live."}
                  </p>
                </div>

                <div>
                  <label className="admin-label">
                    Tautan Rekaman Sesi (Opsional)
                  </label>
                  <input
                    type="url"
                    value={editForm.recording_url}
                    onChange={(e) => setEditForm({ ...editForm, recording_url: e.target.value })}
                    placeholder="https://storage.../rekaman.mp4"
                    className="admin-input"
                  />
                </div>

                <div className="flex justify-end gap-3 pt-2">
                  <button
                    type="button"
                    onClick={() => setDetailTab("info")}
                    className="admin-button-secondary text-xs"
                    disabled={isUpdating}
                  >
                    Batal
                  </button>
                  <button
                    type="submit"
                    className="admin-button text-xs font-bold shadow-sm"
                    disabled={isUpdating}
                  >
                    {isUpdating ? "Menyimpan Perubahan…" : "Simpan Perubahan"}
                  </button>
                </div>
              </form>
            )}
          </div>
        </div>,
        document.body
      )}

      {/* Standard Delete Confirmation Modal */}
      {deleteConfirmId && mounted && createPortal(
        <div
          role="dialog"
          aria-modal="true"
          className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/70 p-4 backdrop-blur-md animate-in fade-in duration-150"
          onClick={(e) => {
            if (e.target === e.currentTarget && !isDeleting) setDeleteConfirmId(null);
          }}
          onMouseDown={(e) => {
            if (e.target === e.currentTarget && !isDeleting) setDeleteConfirmId(null);
          }}
        >
          <div
            className="cuba-card max-w-sm w-full p-6 space-y-4 shadow-2xl rounded-2xl text-center border border-slate-200 dark:border-slate-800"
            onClick={(e) => e.stopPropagation()}
            onMouseDown={(e) => e.stopPropagation()}
          >
            <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-rose-100 text-rose-600 dark:bg-rose-950/60 dark:text-rose-400">
              ⚠️
            </div>
            <div>
              <h3 className="text-base font-bold text-slate-900 dark:text-white">Batalkan / Hapus Sesi Webinar?</h3>
              <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                Sesi webinar #{deleteConfirmId} akan dihapus secara permanen dari basis data platform. Tindakan ini tidak dapat dibatalkan.
              </p>
            </div>
            <div className="flex justify-center gap-3 pt-2">
              <button
                type="button"
                onClick={() => setDeleteConfirmId(null)}
                className="admin-button-secondary text-xs"
                disabled={isDeleting}
              >
                Batal
              </button>
              <button
                type="button"
                onClick={() => handleDeleteWebinar(deleteConfirmId)}
                className="rounded-lg bg-rose-600 px-4 py-2 text-xs font-bold text-white hover:bg-rose-700 shadow-sm disabled:opacity-50"
                disabled={isDeleting}
              >
                {isDeleting ? "Menghapus…" : "Ya, Hapus Sesi"}
              </button>
            </div>
          </div>
        </div>,
        document.body
      )}

      {selectedWebinar && (
        <CubaBulkAttendanceModal
          isOpen={isBulkAttendanceModalOpen}
          webinarId={selectedWebinar.id}
          webinarTitle={selectedWebinar.title}
          attendees={selectedWebinar.attendees || []}
          onClose={() => setIsBulkAttendanceModalOpen(false)}
          onSuccess={handleBulkAttendanceSuccess}
        />
      )}
    </div>
  );
}
