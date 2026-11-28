"use client";
import {removeLearningPathStep,learningPathStepsError,normalizeLearningPathSteps} from "@/lib/learning-path-composer";
import {retainSelectedSource,latestSourceRequest} from "@/lib/source-picker";

import { useAdminLiveData } from "@/hooks/use-admin-live-data";

import { ContentChangeRequestLink } from "@/components/content-change-request-link";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import { AdminIcon } from "@/components/admin-icon";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import { CubaSelect2 } from "@/components/cuba-select2";
import {
  createLearningPathAction,
  createLearningPathRevisionAction,
  getLearningPathWorkspaceAction,
  getLearningPathOptionsAction,
  getLearningPathDetailAction,
  transitionLearningPathAction,
  updateLearningPathAction,
  type LearningPath,
  type LearningPathInput,
  type LearningPathItemInput,
  type LearningPathOption,
  type LearningPathStatus,
} from "@/app/actions/learning-paths";

const emptySubscribe = () => () => {};

type Draft = Omit<LearningPathInput, "expected_row_version">;

const STORAGE_KEY = "tb_admin_draft_learning_path";

const empty: Draft = {
  slug: "",
  title: "",
  summary: "",
  description: "",
  items: [],
};

const labels: Record<LearningPathStatus, string> = {
  draft: "Draf",
  in_review: "Peninjauan",
  approved: "Disetujui",
  published: "Terbit",
  archived: "Diarsipkan",
};

const pathStatusBadgeClasses: Record<string, string> = {
  published: "cuba-badge-success",
  approved: "cuba-badge-primary",
  in_review: "cuba-badge-warning",
  draft: "cuba-badge-neutral",
  archived: "cuba-badge-neutral",
};

const kinds: Record<string, string> = {
  course: "Kursus Moodle",
  knowledge: "Basis Pengetahuan",
  microlearning: "Pembelajaran Singkat",
  webinar: "Webinar",
};

const statusOptions = [
  { value: "all", label: "Semua Status" },
  { value: "draft", label: "Draf" },
  { value: "in_review", label: "Peninjauan" },
  { value: "approved", label: "Disetujui" },
  { value: "published", label: "Terbit" },
  { value: "archived", label: "Diarsipkan" },
];

const tableHeaders: ColumnHeader[] = [
  { key: "title", label: "Jalur Belajar & Slug", sortable: true },
  { key: "summary", label: "Ringkasan Kurikulum" },
  { key: "steps", label: "Langkah", sortable: true, align: "center", width: "w-24" },
  { key: "status", label: "Status", sortable: true, align: "center", width: "w-32" },
  { key: "version", label: "Versi", align: "center", width: "w-20" },
  { key: "actions", label: "Aksi", align: "right", width: "w-32" },
];

const slugify = (value: string) =>
  value
    .toLowerCase()
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "")
    .slice(0, 160);

const draftFrom = (path: LearningPath): Draft => ({
  slug: path.slug,
  title: path.version.title,
  summary: path.version.summary,
  description: path.version.description,
  items: path.version.items.map(
    ({
      key,
      kind,
      source_ref,
      label,
      summary,
      required,
      milestone,
      prerequisite_keys,
    }) => ({
      key,
      kind,
      source_ref,
      label,
      summary: summary || "",
      required,
      milestone,
      prerequisite_keys: prerequisite_keys ?? [],
    })
  ),
});

export default function LearningPathsAdminPage() {
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  // Tab State: "catalog" vs "workspace"
  const [activeTab, setActiveTab] = useState<"catalog" | "workspace">("catalog");

  // Data State
  const [paths, setPaths] = useState<LearningPath[]>([]);
  const [options, setOptions] = useState<LearningPathOption[]>([]);
  const [roles, setRoles] = useState<string[]>([]);
  const [provenance, setProvenance] = useState<Record<string, string>>({});
  const [selected, setSelected] = useState<LearningPath | null>(null);
  const [draft, setDraft] = useState<Draft>(() => {
    if (typeof window === "undefined") return empty;
    try {
      const saved = sessionStorage.getItem(STORAGE_KEY);
      if (saved) {
        const parsed = JSON.parse(saved);
        if (parsed && typeof parsed === "object" && parsed.title) {
          return { ...empty, ...parsed,items:normalizeLearningPathSteps(Array.isArray(parsed.items)?parsed.items:[]) };
        }
      }
    } catch {
      // ignore
    }
    return empty;
  });
  const [creating, setCreating] = useState(false);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // Step Builder Selector State
  const [selectedKind, setSelectedKind] = useState<string>("course");
  const [selectedSourceRef, setSelectedSourceRef] = useState<string>("");
  const [sourceQuery, setSourceQuery] = useState("");
  const [sourcePage, setSourcePage] = useState(1);
  const [sourceTotal, setSourceTotal] = useState(0);
  const [sourcePages, setSourcePages] = useState(1);
  const [sourceLoading, setSourceLoading] = useState(true);
  const [sourceError, setSourceError] = useState("");
  const [sourceRetry, setSourceRetry] = useState(0);
  const [selectedOption, setSelectedOption] = useState<LearningPathOption | null>(null);
  const sourceRequests = useRef(latestSourceRequest());
  useEffect(() => {
    if (selectedKind === "webinar" || activeTab !== "workspace") return;
    const request = sourceRequests.current.begin();
    const timer = window.setTimeout(async () => {
      setSourceLoading(true);
      setSourceError("");
      const result = await getLearningPathOptionsAction({kind:selectedKind,q:sourceQuery,page:sourcePage});
      if (!sourceRequests.current.accepts(request)) return;
      setSourceLoading(false);
      if (!result.success) { setOptions([]); setSourceError(result.error); return; }
      setOptions(result.data);
      setSourceTotal(result.pagination.total);
      setSourcePages(Math.max(1,result.pagination.total_pages));
      setProvenance(result.provenance);
    }, 300);
    const requests = sourceRequests.current;
    return () => { requests.invalidate(); window.clearTimeout(timer); };
  }, [selectedKind,sourceQuery,sourcePage,sourceRetry,activeTab]);
  const [customWebinarID, setCustomWebinarID] = useState("");
  const [customWebinarLabel, setCustomWebinarLabel] = useState("");

  // Filter & Pagination State
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState("all");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [serverTotal, setServerTotal] = useState(0);
  const [sortKey, setSortKey] = useState<string>("title");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("asc");

  // Modal State for Transitions
  const [transitionModalOpen, setTransitionModalOpen] = useState(false);
  const [targetTransition, setTargetTransition] = useState<LearningPathStatus | null>(null);

  // Error Alert & Auto-scroll Reference
  const errorRef = useRef<HTMLDivElement>(null);

  // Permission Checks
  const canWrite = roles.some((role) =>
    ["Super Administrator", "Portal Administrator", "Content Editor"].includes(role)
  );
  const canReview = roles.some((role) =>
    ["Super Administrator", "Portal Administrator", "Reviewer"].includes(role)
  );

  const load = useCallback(async () => {
    setLoading(true);
    const result = await getLearningPathWorkspaceAction({ q: query, status, page, pageSize });
    setLoading(false);
    setRoles(result.roles);
    if (!result.success) {
      setError(result.error);
      setPaths([]);
      return;
    }
    setPaths(result.paths);
    setServerTotal(result.pagination?.total ?? result.paths.length);
      setPage(current => Math.min(current, Math.max(1, result.pagination?.total_pages ?? 1)));
    setError("");
  }, [query, status, page, pageSize]);

  useAdminLiveData(load);

  useEffect(() => {
    const timer = window.setTimeout(() => void load(), 0);
    return () => window.clearTimeout(timer);
  }, [load]);

  // Session Storage Backup (Autosave)
  useEffect(() => {
    if (!mounted || !creating) return;
    try {
      if (draft.title || draft.description) {
        sessionStorage.setItem(STORAGE_KEY, JSON.stringify(draft));
      }
    } catch {
      // ignore
    }
  }, [mounted, creating, draft]);

  // Scroll lock for transition modal
  useEffect(() => {
    if (!transitionModalOpen) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) {
        setTransitionModalOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [transitionModalOpen, busy]);

  const handleSortChange = (key: string) => {
    if (sortKey === key) {
      setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      setSortDirection("asc");
    }
  };

  const sortedPaths = useMemo(() => {
    return [...paths].sort((a, b) => {
      let cmp = 0;
      if (sortKey === "title") {
        cmp = a.version.title.localeCompare(b.version.title, "id");
      } else if (sortKey === "steps") {
        cmp = a.version.items.length - b.version.items.length;
      } else if (sortKey === "status") {
        cmp = a.version.status.localeCompare(b.version.status);
      }
      return sortDirection === "asc" ? cmp : -cmp;
    });
  }, [paths, sortKey, sortDirection]);

  const pagedPaths = useMemo(() => {
    return sortedPaths;
  }, [sortedPaths]);

  // Metrics Calculation
  const metrics = useMemo(() => {
    const total = paths.length;
    const published = paths.filter((p) => p.version.status === "published").length;
    const inReview = paths.filter((p) => p.version.status === "in_review").length;
    const draftCount = paths.filter((p) => p.version.status === "draft").length;
    const totalSteps = paths.reduce((sum, p) => sum + (p.version.items?.length || 0), 0);
    return { total, published, inReview, draftCount, totalSteps };
  }, [paths]);

  const set = <K extends keyof Draft>(key: K, value: Draft[K]) =>
    setDraft((current) => ({ ...current, [key]: value }));

  const choose = async (path: LearningPath) => {
    setBusy(true);
    const result = await getLearningPathDetailAction(path.id);
    setBusy(false);
    if (!result.success) { setError(result.error); return; }
    path = result.data;
    setSelected(path);
    setDraft(draftFrom(path));
    setCreating(false);
    setError("");
    setNotice("");
    setActiveTab("workspace");
  };

  const startCreate = () => {
    setSelected(null);
    setDraft(empty);
    setCreating(true);
    setError("");
    setNotice("");
    setActiveTab("workspace");
  };

  const cancelWorkspace = () => {
    setError("");
    setNotice("");
    setActiveTab("catalog");
  };

  const editable = canWrite && (!selected || selected.version.status === "draft");

  const used = useMemo(
    () => new Set(draft.items.map((item) => `${item.kind}:${item.source_ref}`)),
    [draft.items]
  );

  const availableOptionsForKind = useMemo(() => {
    const choices = retainSelectedSource(options,selectedOption);
    return choices
      .filter((opt) => opt.kind === selectedKind && !used.has(`${opt.kind}:${opt.source_ref}`))
      .map((opt) => ({
        value: opt.source_ref,
        label: opt.label,
        sublabel: opt.summary ? opt.summary.slice(0, 60) + "..." : undefined,
      }));
  }, [options, selectedKind, selectedOption, used]);

  const triggerError = (msg: string) => {
    setError(msg);
    setTimeout(() => {
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
    }, 50);
  };

  const handleAddSelectedOption = () => {
    if (selectedKind === "webinar") {
      if (!customWebinarID.trim() || !customWebinarLabel.trim()) {
        triggerError("ID dan Judul sesi webinar wajib diisi.");
        return;
      }
      const option: LearningPathOption = {
        kind: "webinar",
        source_ref: customWebinarID.trim(),
        label: customWebinarLabel.trim(),
        summary: "Sesi tatap muka daring terjadwal.",
        state: "available",
      };
      add(option);
      setCustomWebinarID("");
      setCustomWebinarLabel("");
      return;
    }

    if (!selectedSourceRef) {
      triggerError("Silakan pilih materi yang ingin ditambahkan ke langkah.");
      return;
    }

    const found = selectedOption?.kind === selectedKind && selectedOption.source_ref === selectedSourceRef ? selectedOption : options.find(
      (opt) => opt.kind === selectedKind && opt.source_ref === selectedSourceRef
    );
    if (found) {
      add(found);
      setSelectedSourceRef("");
      setSelectedOption(null);
    }
  };

  const add = (option: LearningPathOption) => {
    const keyBase =
      slugify(`${option.kind}-${option.label}`).slice(0, 70) ||
      `item-${draft.items.length + 1}`;
    let key = keyBase;
    let suffix = 2;
    while (draft.items.some((item) => item.key === key)) {
      key = `${keyBase}-${suffix++}`;
    }
    set("items", [
      ...draft.items,
      {
        key,
        kind: option.kind,
        source_ref: option.source_ref,
        label: option.label,
        summary: option.summary || "",
        required: option.kind !== "webinar",
        milestone: false,
        prerequisite_keys: [],
      },
    ]);
    setError("");
  };

  const updateItem = (index: number, patch: Partial<LearningPathItemInput>) =>
    set(
      "items",
      draft.items.map((item, i) => (i === index ? { ...item, ...patch } : item))
    );

  const removeItem = (index: number) => {
    if(draft.items.some(item=>item.prerequisite_keys.includes(draft.items[index].key))&&!window.confirm("Langkah ini menjadi prasyarat. Hapus langkah beserta tautan prasyaratnya?"))return;
    set(
      "items",
      removeLearningPathStep(draft.items,draft.items[index].key)
    );
  };

  const move = (index: number, direction: -1 | 1) => {
    const target = index + direction;
    if (target < 0 || target >= draft.items.length) return;
    const next = [...draft.items];
    [next[index], next[target]] = [next[target], next[index]];
    set("items", next);
  };

  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!draft.title.trim()) {
      triggerError("Judul jalur belajar wajib diisi.");
      return;
    }
    if (!draft.summary.trim()) {
      triggerError("Ringkasan kurikulum wajib diisi.");
      return;
    }
    if (draft.items.length === 0) {
      triggerError("Jalur belajar minimal harus memiliki 1 langkah kurikulum.");
      return;
    }

    const stepsError=learningPathStepsError(draft.items);if(stepsError){triggerError(stepsError);return;}
    if(draft.title.trim().length<3||draft.summary.trim().length<10||draft.description.trim().length<20){triggerError("Isi judul minimal 3 karakter, ringkasan 10 karakter, dan deskripsi 20 karakter.");return;}
    setBusy(true);
    setError("");

    const input: LearningPathInput = {
      ...draft,
      expected_row_version: selected?.row_version,
    };

    const result = selected
      ? await updateLearningPathAction(selected.id, input)
      : await createLearningPathAction(input);

    setBusy(false);

    if (!result.success) {
      triggerError(result.error);
      return;
    }

    try {
      sessionStorage.removeItem(STORAGE_KEY);
    } catch {
      // ignore
    }

    setSelected(result.data);
    setDraft(draftFrom(result.data));
    setCreating(false);
    setNotice("Draf kurikulum Jalur Belajar berhasil disimpan.");
    await load();
  };

  const handleConfirmTransition = async () => {
    if (!selected || !targetTransition) return;
    if (JSON.stringify(draft) !== JSON.stringify(draftFrom(selected))) {
      setTransitionModalOpen(false);
      triggerError("Simpan perubahan formulir sebelum mengubah status jalur belajar.");
      return;
    }
    setBusy(true);
    const result = await transitionLearningPathAction(selected.id, targetTransition);
    setBusy(false);
    setTransitionModalOpen(false);

    if (!result.success) {
      triggerError(result.error);
      return;
    }

    setSelected(result.data);
    setDraft(draftFrom(result.data));
    setNotice(`Status jalur belajar berhasil diubah menjadi ${labels[targetTransition]}.`);
    await load();
  };

  const handleCreateRevision = async () => {
    if (!selected) return;
    setBusy(true);
    const result = await createLearningPathRevisionAction(
      selected.id,
      selected.row_version
    );
    setBusy(false);
    if (!result.success) {
      triggerError(result.error);
      return;
    }
    setSelected(result.data);
    setDraft(draftFrom(result.data));
    setNotice(
      `Draf revisi versi ${result.data.version.number} berhasil dibuat. Versi publik tetap aktif hingga revisi ini diterbitkan.`
    );
    await load();
  };

  const actions: Array<{ status: LearningPathStatus; label: string }> = [];
  if (selected?.version.status === "draft" && canWrite)
    actions.push({ status: "in_review", label: "Ajukan Peninjauan" });
  if (selected?.version.status === "in_review" && canReview)
    actions.push(
      { status: "draft", label: "Kembalikan ke Draf" },
      { status: "approved", label: "Setujui" }
    );
  if (selected?.version.status === "approved" && canReview)
    actions.push(
      { status: "draft", label: "Kembalikan ke Draf" },
      { status: "published", label: "Terbitkan" }
    );
  if (selected?.version.status === "published" && (canWrite || canReview))
    actions.push({ status: "archived", label: "Arsipkan" });

  const isSessionError =
    error.toLowerCase().includes("sesi") ||
    error.toLowerCase().includes("unauthorized") ||
    error.toLowerCase().includes("token");

  return (
    <div className="admin-page space-y-6" data-cuba-page="learning-paths">
      <ContentChangeRequestLink entityType="learning_path" entityId={selected?.id} />
      {/* Top Breadcrumb & Live Context Bar */}
      <header className="admin-page-header">
        <div>
          <p className="admin-kicker">Komposisi Kurikulum Terstruktur</p>
          <h1 className="admin-page-title">Jalur Belajar</h1>
          <p className="admin-page-copy">
            Susun kurikulum berjenjang yang memadukan Kursus Moodle, Pengetahuan, Pembelajaran Singkat, dan Webinar secara sekuensial.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <Link
            href="/dashboard/workflow"
            className="admin-button-secondary text-xs"
          >
            Alur Peninjauan
          </Link>
          {canWrite && (
            <button
              type="button"
              className="admin-button flex items-center gap-2 text-xs font-bold"
              onClick={startCreate}
            >
              <AdminIcon name="plus" className="h-4 w-4" />
              Jalur Baru
            </button>
          )}
        </div>
      </header>

      {/* Overview Statistics Cards */}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
            Total Jalur Belajar
          </p>
          <p className="mt-1 text-2xl font-black text-slate-900 dark:text-white">
            {metrics.total}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Kurikulum tersusun
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-emerald-600 dark:text-emerald-400 uppercase tracking-wider">
            Terbit (Aktif)
          </p>
          <p className="mt-1 text-2xl font-black text-emerald-600 dark:text-emerald-400">
            {metrics.published}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Dapat diikuti pembelajar
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-yellow-600 dark:text-yellow-400 uppercase tracking-wider">
            Peninjauan
          </p>
          <p className="mt-1 text-2xl font-black text-yellow-600 dark:text-yellow-400">
            {metrics.inReview}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Menunggu persetujuan
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-600 dark:text-slate-300 uppercase tracking-wider">
            Draf
          </p>
          <p className="mt-1 text-2xl font-black text-slate-700 dark:text-slate-300">
            {metrics.draftCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Dalam penyusunan
          </p>
        </div>
        <div className="admin-card p-4 col-span-2 sm:col-span-1">
          <p className="text-[11px] font-bold text-sky-600 dark:text-sky-400 uppercase tracking-wider">
            Total Langkah Modul
          </p>
          <p className="mt-1 text-2xl font-black text-sky-600 dark:text-sky-400">
            {metrics.totalSteps}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Akumulasi tahapan
          </p>
        </div>
      </div>

      {/* Notice Alert */}
      {notice && (
        <div
          role="status"
          className="rounded-xl border border-sky-300 bg-sky-50 p-4 text-sm font-bold text-sky-900 dark:border-sky-800 dark:bg-sky-950/40 dark:text-sky-300 flex items-center justify-between"
        >
          <span>{notice}</span>
          <button
            type="button"
            onClick={() => setNotice("")}
            className="text-xs text-sky-700 hover:text-sky-900 font-bold ml-4"
          >
            Tutup
          </button>
        </div>
      )}

      {/* Tab Navigation Controls */}
      <div className="flex items-center gap-2 border-b border-slate-200 dark:border-slate-800 pb-2">
        <button
          type="button"
          onClick={() => setActiveTab("catalog")}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeTab === "catalog"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="list" className="h-4 w-4" />
          Katalog Jalur Belajar
          <span
            className={`ml-1 rounded-full px-2 py-0.5 text-[10px] font-black ${
              activeTab === "catalog"
                ? "bg-white/20 text-white"
                : "bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
            }`}
          >
            {paths.length}
          </span>
        </button>

        <button
          type="button"
          onClick={() => {
            if (!selected && !creating) {
              startCreate();
            } else {
              setActiveTab("workspace");
            }
          }}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeTab === "workspace"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="file" className="h-4 w-4" />
          {selected
            ? `Penyusun: ${selected.version.title.slice(0, 24)}... (v${selected.version.number})`
            : "Workspace / Form Kurikulum"}
        </button>
      </div>

      {/* TAB 1: KATALOG JALUR BELAJAR (AdminDataTable) */}
      {activeTab === "catalog" && (
        <div className="space-y-4">
          <AdminDataTable
            title="Daftar Jalur Belajar"
            description="Katalog kurikulum berjenjang terdaftar di platform."
            itemCount={sortedPaths.length}
            headers={tableHeaders}
            searchQuery={query}
            onSearchChange={(q) => {
              setQuery(q);
              setPage(1);
            }}
            searchPlaceholder="Cari judul jalur belajar atau slug…"
            statusFilter={status}
            statusOptions={statusOptions}
            onStatusFilterChange={(s) => {
              setStatus(s);
              setPage(1);
            }}
            sortScope="page"
            sortKey={sortKey}
            sortDirection={sortDirection}
            onSortChange={handleSortChange}
            loading={loading}
            emptyState="Tidak ada jalur belajar yang sesuai dengan kriteria filter."
            page={page}
            pageSize={pageSize}
            total={serverTotal}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
          >
            {pagedPaths.map((path) => (
              <tr
                key={path.id}
                className="group border-b border-slate-100 transition hover:bg-slate-50/70 dark:border-slate-800/80 dark:hover:bg-slate-800/40"
              >
                {/* Judul & Slug */}
                <td className="py-3 px-4">
                  <button
                    type="button"
                    onClick={() => choose(path)}
                    className="text-left font-bold text-slate-900 group-hover:text-sky-600 dark:text-white dark:group-hover:text-sky-400 transition-colors"
                  >
                    {path.version.title}
                  </button>
                  <p className="text-[11px] font-mono text-slate-500 dark:text-slate-400 mt-0.5">
                    /{path.slug}
                  </p>
                </td>

                {/* Ringkasan */}
                <td className="py-3 px-4 text-xs text-slate-600 dark:text-slate-300 max-w-sm truncate">
                  {path.version.summary}
                </td>

                {/* Jumlah Langkah */}
                <td className="py-3 px-4 text-center">
                  <span className="inline-flex items-center gap-1 rounded-md bg-sky-50 px-2.5 py-0.5 text-xs font-bold text-sky-700 dark:bg-sky-950/60 dark:text-sky-300 border border-sky-200 dark:border-sky-900">
                    {path.version.items.length} Langkah
                  </span>
                </td>

                {/* Status */}
                <td className="py-3 px-4 text-center">
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      pathStatusBadgeClasses[path.version.status] || "cuba-badge-neutral"
                    }`}
                  >
                    {labels[path.version.status] || path.version.status}
                  </span>
                </td>

                {/* Versi */}
                <td className="py-3 px-4 text-center text-xs font-mono text-slate-500 dark:text-slate-400">
                  v{path.version.number}
                </td>

                {/* Aksi */}
                <td className="py-3 px-4 text-right">
                  <button
                    type="button"
                    onClick={() => choose(path)}
                    className="admin-button-secondary !py-1 !px-2.5 text-xs font-bold"
                  >
                    Buka
                  </button>
                </td>
              </tr>
            ))}
          </AdminDataTable>
        </div>
      )}

      {/* TAB 2: WORKSPACE / FORM PENYUSUN KURIKULUM */}
      {activeTab === "workspace" && (
        <form onSubmit={submit} className="space-y-6">
          {/* Section 1: Informasi Pokok Jalur Belajar */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex items-center justify-between">
              <div>
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  1. Informasi Pokok Jalur Belajar
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Nama kurikulum, deskripsi sasaran, dan tautan permanen.
                </p>
              </div>
              {selected && (
                <div className="flex items-center gap-3">
                  <span className="text-xs text-slate-500">
                    Versi: <strong className="text-slate-900 dark:text-white">v{selected.version.number}</strong>
                  </span>
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      pathStatusBadgeClasses[selected.version.status] || "cuba-badge-neutral"
                    }`}
                  >
                    {labels[selected.version.status] || selected.version.status}
                  </span>
                  {!editable && canWrite && (
                    <button
                      type="button"
                      disabled={busy}
                      onClick={handleCreateRevision}
                      className="admin-button-secondary !py-1 !px-3 text-xs font-bold"
                    >
                      + Buat Draf Revisi Baru
                    </button>
                  )}
                </div>
              )}
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Judul Jalur Belajar <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  value={draft.title}
                  disabled={!editable}
                  onChange={(e) => {
                    const title = e.target.value;
                    set("title", title);
                    if (creating) set("slug", slugify(title));
                  }}
                  placeholder="Contoh: Menjadi Backend Cloud Architect Handal"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Slug URL <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  value={draft.slug}
                  disabled={!editable}
                  onChange={(e) => set("slug", slugify(e.target.value))}
                  placeholder="backend-cloud-architect"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 font-mono text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Ringkasan Kurikulum <span className="text-rose-500">*</span>
                </label>
                <textarea
                  rows={2}
                  value={draft.summary}
                  disabled={!editable}
                  onChange={(e) => set("summary", e.target.value)}
                  placeholder="Penjelasan ringkas tujuan pembelajaran dan hasil kompetensi akhir..."
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Deskripsi Lengkap & Silabus Silang Modul
                </label>
                <textarea
                  rows={5}
                  value={draft.description}
                  disabled={!editable}
                  onChange={(e) => set("description", e.target.value)}
                  placeholder="Rincian prasyarat, target audiens, dan jalur karier yang dituju..."
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>
            </div>
          </div>

          {/* Section 2: Penyusun Langkah Kurikulum */}
          <div className="admin-card p-6 space-y-5">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex flex-col sm:flex-row sm:items-center justify-between gap-2">
              <div>
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  2. Penyusun Langkah Kurikulum (Tahapan Belajar)
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Tambahkan kursus Moodle, modul pengetahuan, microlearning, atau webinar secara berurutan.
                </p>
              </div>
              <span className="text-xs font-bold text-sky-700 dark:text-sky-400 bg-sky-50 dark:bg-sky-950/60 px-2.5 py-1 rounded-lg border border-sky-200 dark:border-sky-900 w-fit">
                {draft.items.length} Langkah Terpasang
              </span>
            </div>

            {/* Quick Add Step Widget */}
            {editable && (
              <div className="rounded-2xl border border-sky-200 bg-sky-50/40 p-4 dark:border-sky-900/60 dark:bg-sky-950/20 space-y-3 text-xs">
                <p className="font-bold text-slate-900 dark:text-white flex items-center gap-2">
                  <AdminIcon name="plus" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                  Tambah Langkah Baru ke Kurikulum:
                </p>

                <div className="grid grid-cols-1 md:grid-cols-12 gap-3">
                  {/* Select Kind */}
                  <div className="md:col-span-4">
                    <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                      Tipe Konten
                    </label>
                    <CubaSelect2
                      value={selectedKind}
                      onChange={(val) => {
                        setSelectedKind(val);
                        setSourceLoading(true);
                        setSelectedSourceRef("");
                        setSelectedOption(null);
                        setSourceQuery("");
                        setSourcePage(1);
                        setOptions([]);
                      }}
                      options={[
                        { value: "course", label: "Kursus Moodle" },
                        { value: "knowledge", label: "Artikel Pengetahuan" },
                        { value: "microlearning", label: "Pembelajaran Singkat" },
                        { value: "webinar", label: "Sesi Webinar" },
                      ]}
                      placeholder="Pilih tipe..."
                    />
                  </div>

                  {/* Select Item or Input Custom */}
                  <div className="md:col-span-6">
                    {selectedKind === "webinar" ? (
                      <div className="grid grid-cols-2 gap-2">
                        <div>
                          <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                            ID Sesi Webinar
                          </label>
                          <input
                            type="text"
                            placeholder="Contoh: 12"
                            value={customWebinarID}
                            onChange={(e) => setCustomWebinarID(e.target.value)}
                            className="w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                          />
                        </div>
                        <div>
                          <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                            Judul Sesi
                          </label>
                          <input
                            type="text"
                            placeholder="Contoh: Q&A Mentoring"
                            value={customWebinarLabel}
                            onChange={(e) => setCustomWebinarLabel(e.target.value)}
                            className="w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                          />
                        </div>
                      </div>
                    ) : (
                      <div>
                        <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                          Pilih Materi Sumber ({sourceTotal} hasil)
                        </label>
                        <input aria-label="Cari sumber di server" maxLength={100} value={sourceQuery}
                          onChange={event => {setSourceQuery(event.target.value);setSourcePage(1);setOptions([]);setSourceLoading(true);}}
                          placeholder="Cari judul atau ringkasan di semua halaman..." className="admin-input mb-2 w-full" />
                        <CubaSelect2
                          value={selectedSourceRef}
                          onChange={value => {setSelectedSourceRef(value);setSelectedOption(options.find(opt => opt.source_ref === value && opt.kind === selectedKind) || selectedOption);}}
                          options={availableOptionsForKind}
                          placeholder={`Cari ${kinds[selectedKind]}...`}
                          disabled={sourceLoading || availableOptionsForKind.length === 0}
                        />
                        <div aria-live="polite" className="mt-2 text-slate-600 dark:text-slate-300">
                          {sourceLoading ? "Memuat sumber..." : sourceError ? <span role="alert">{sourceError} <button type="button" className="admin-button-secondary" onClick={() => setSourceRetry(value => value + 1)}>Coba lagi</button></span> : sourceTotal === 0 ? "Belum ada sumber terbit yang cocok. Ubah pencarian atau terbitkan materi terlebih dahulu." : `Halaman ${sourcePage} dari ${sourcePages} · 20 data per halaman`}
                        </div>
                        <div className="mt-2 flex flex-wrap gap-2">
                          <button type="button" className="admin-button-secondary" disabled={sourceLoading || sourcePage <= 1} onClick={() => {setSourcePage(value => value-1);setOptions([]);}}>Sumber sebelumnya</button>
                          <button type="button" className="admin-button-secondary" disabled={sourceLoading || sourcePage >= sourcePages} onClick={() => {setSourcePage(value => value+1);setOptions([]);}}>Sumber berikutnya</button>
                        </div>
                      </div>
                    )}
                  </div>

                  {/* Action Button */}
                  <div className="md:col-span-2 flex items-end">
                    <button
                      type="button"
                      onClick={handleAddSelectedOption}
                      className="admin-button w-full !py-2 text-xs font-bold"
                    >
                      + Tambahkan
                    </button>
                  </div>
                </div>
              </div>
            )}

            {/* List of Configured Steps */}
            {draft.items.length === 0 ? (
              <div className="rounded-xl border border-dashed border-slate-300 p-8 text-center text-xs text-slate-500 dark:border-slate-700 dark:text-slate-400">
                Belum ada langkah kurikulum yang ditambahkan. Gunakan formulir di atas untuk menyusun tahapan belajar.
              </div>
            ) : (
              <div className="space-y-3">
                {draft.items.map((item, index) => {
                  const provText = provenance[`${item.kind}:${item.source_ref}`];
                  const savedSource = selected?.version.items.find(source => source.kind === item.kind && source.source_ref === item.source_ref);
                  return (
                    <div
                      key={item.key}
                      className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm dark:border-slate-800 dark:bg-slate-900/60 flex flex-col md:flex-row md:flex-wrap items-start md:items-center justify-between gap-4 transition hover:border-slate-300"
                    >
                      <div className="flex items-start gap-3 min-w-0">
                        <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-sky-100 text-xs font-black text-sky-800 dark:bg-sky-950/80 dark:text-sky-300">
                          {index + 1}
                        </span>

                        <div className="min-w-0 space-y-1">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="rounded bg-slate-100 px-2 py-0.5 text-[10px] font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                              {kinds[item.kind] || item.kind}
                            </span>
                            <span className="font-bold text-slate-900 dark:text-white text-xs">
                              {item.label}
                            </span>
                            {item.milestone && (
                              <span className="rounded bg-yellow-100 px-2 py-0.5 text-[10px] font-extrabold text-yellow-800 dark:bg-yellow-950/60 dark:text-yellow-300">
                                🏆 Milestone
                              </span>
                            )}
                            {item.required ? (
                              <span className="rounded bg-emerald-50 px-2 py-0.5 text-[10px] font-bold text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-800">
                                Wajib
                              </span>
                            ) : (
                              <span className="rounded bg-slate-50 px-2 py-0.5 text-[10px] text-slate-500 border border-slate-200 dark:border-slate-800">
                                Opsional
                              </span>
                            )}
                          </div>

                          {item.summary && (
                            <p className="text-[11px] text-slate-500 dark:text-slate-400 truncate max-w-xl">
                              {item.summary}
                            </p>
                          )}
                          {provText && (
                            <p className="text-[10px] font-mono text-slate-400 dark:text-slate-500">
                              Sumber: {provText}
                            </p>
                          )}
                          {savedSource && savedSource.source_state !== "available" ? <p className="text-xs text-yellow-800 dark:text-yellow-300">Sumber {savedSource.source_state === "degraded" ? "belum dapat diverifikasi" : "diarsipkan atau tidak tersedia"}. Periksa di modul asal atau hapus dan pilih penggantinya pada draf. Publikasi akan divalidasi kembali.</p> : null}
                        </div>
                      </div>

                      {/* Controls: Reorder, Toggles, Delete */}
                      {editable && (
                        <div className="flex items-center gap-2 shrink-0 self-end md:self-center">
                          {/* Reorder Up/Down */}
                          <div className="flex items-center gap-1 border-r border-slate-200 dark:border-slate-800 pr-2">
                            <button
                              type="button"
                              disabled={index === 0}
                              onClick={() => move(index, -1)}
                              className="admin-icon-button !h-7 !w-7"
                              title="Naikkan urutan"
                            >
                              ↑
                            </button>
                            <button
                              type="button"
                              disabled={index === draft.items.length - 1}
                              onClick={() => move(index, 1)}
                              className="admin-icon-button !h-7 !w-7"
                              title="Turunkan urutan"
                            >
                              ↓
                            </button>
                          </div>

                          {/* Toggle Required */}
                          <label className="flex items-center gap-1 text-[11px] font-bold text-slate-600 dark:text-slate-400 cursor-pointer">
                            <input
                              type="checkbox"
                              checked={item.required}
                              onChange={(e) => updateItem(index, { required: e.target.checked })}
                              className="rounded border-slate-300 text-sky-600 focus:ring-sky-500"
                            />
                            Wajib
                          </label>

                          {/* Toggle Milestone */}
                          <label className="flex items-center gap-1 text-[11px] font-bold text-slate-600 dark:text-slate-400 cursor-pointer ml-1">
                            <input
                              type="checkbox"
                              checked={item.milestone}
                              onChange={(e) => updateItem(index, { milestone: e.target.checked })}
                              className="rounded border-slate-300 text-sky-600 focus:ring-sky-500"
                            />
                            Milestone
                          </label>

                          {/* Delete Button */}
                          <button
                            type="button"
                            onClick={() => removeItem(index)}
                            className="ml-2 rounded-lg p-1 text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 transition"
                            title="Hapus langkah"
                          >
                            <AdminIcon name="trash" className="h-4 w-4" />
                          </button>
                        </div>
                      )}
                      <fieldset className="mt-3 w-full border-t border-slate-200 pt-3 dark:border-slate-800" disabled={!editable||busy}><legend className="text-xs font-bold">Prasyarat langkah ini</legend><p className="admin-page-copy text-xs">Pilih materi yang harus tuntas lebih dahulu.</p><div className="mt-2 flex flex-wrap gap-3">{draft.items.filter(candidate=>candidate.key!==item.key).map(candidate=><label key={candidate.key} className="inline-flex items-center gap-2 text-xs"><input type="checkbox" className="admin-checkbox" checked={item.prerequisite_keys.includes(candidate.key)} onChange={event=>updateItem(index,{prerequisite_keys:event.target.checked?[...item.prerequisite_keys,candidate.key]:item.prerequisite_keys.filter(key=>key!==candidate.key)})}/>{candidate.label}{!candidate.required?" (opsional)":""}</label>)}{draft.items.length===1&&<span className="admin-page-copy text-xs">Tambahkan langkah lain untuk memilih prasyarat.</span>}</div></fieldset>
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          {/* Form Error Banner with Auto-scroll */}
          <div ref={errorRef}>
            {error && (
              <div
                id="form-error-alert"
                role="alert"
                className="rounded-xl border border-rose-300 bg-rose-50 p-4 text-xs font-bold text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300 flex items-center justify-between"
              >
                <span>{error}</span>
                {isSessionError && (
                  <button
                    type="button"
                    onClick={() => window.location.reload()}
                    className="rounded-lg bg-rose-600 px-3 py-1 text-white hover:bg-rose-700 font-bold text-xs shadow-sm ml-4 shrink-0"
                  >
                    Muat Ulang Halaman & Masuk Ulang
                  </button>
                )}
              </div>
            )}
          </div>

          {/* Form Footer Actions Bar */}
          <div className="admin-card p-4 flex flex-col sm:flex-row items-center justify-between gap-4 sticky bottom-4 z-10 shadow-lg border-sky-100 dark:border-sky-950/60">
            <div className="flex items-center gap-3">
              <button
                type="button"
                onClick={cancelWorkspace}
                className="admin-button-secondary text-xs"
              >
                Kembali ke Katalog
              </button>

              {selected && actions.length > 0 && (
                <div className="flex items-center gap-1.5 border-l border-slate-200 dark:border-slate-800 pl-3">
                  {actions.map((act) => (
                    <button
                      key={act.status}
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        setTargetTransition(act.status);
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-bold text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700 transition"
                    >
                      {act.label}
                    </button>
                  ))}
                </div>
              )}
            </div>

            <div className="flex items-center gap-3">
              {editable && (
                <button
                  type="submit"
                  disabled={busy}
                  className="admin-button flex items-center gap-2 text-xs font-bold !py-2.5 !px-5"
                >
                  <AdminIcon name="check" className="h-4 w-4" />
                  {busy ? "Menyimpan..." : selected ? "Perbarui Jalur Belajar" : "Simpan Draf Kurikulum"}
                </button>
              )}
            </div>
          </div>
        </form>
      )}

      {/* Modal Dialog for Status Transitions */}
      {mounted && transitionModalOpen && targetTransition && (
        createPortal(
          <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 backdrop-blur-sm p-4 overflow-y-auto"
            onClick={() => {
              if (!busy) setTransitionModalOpen(false);
            }}
          >
            <div
              className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl dark:border-slate-800 dark:bg-slate-900 text-slate-900 dark:text-white"
              onClick={(e) => e.stopPropagation()}
            >
              <h3 className="text-base font-extrabold">
                Konfirmasi Perubahan Status
              </h3>
              <p className="mt-2 text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
                Apakah Anda yakin ingin memindahkan jalur belajar{" "}
                <span className="font-bold text-slate-900 dark:text-white">
                  &ldquo;{selected?.version.title}&rdquo;
                </span>{" "}
                ke status <span className="font-bold text-sky-600 dark:text-sky-400">{labels[targetTransition]}</span>?
              </p>

              <div className="mt-6 flex items-center justify-end gap-3">
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => setTransitionModalOpen(false)}
                  className="admin-button-secondary text-xs"
                >
                  Batal
                </button>
                <button
                  type="button"
                  disabled={busy}
                  onClick={handleConfirmTransition}
                  className="admin-button text-xs font-bold"
                >
                  {busy ? "Memproses..." : "Ya, Lanjutkan"}
                </button>
              </div>
            </div>
          </div>,
          document.body
        )
      )}
    </div>
  );
}
