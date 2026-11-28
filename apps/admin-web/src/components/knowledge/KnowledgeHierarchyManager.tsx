"use client";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import {
  archiveKnowledgeNodeAction,
  createKnowledgeNodeAction,
  getKnowledgeHierarchyAction,
  moveKnowledgeNodeAction,
  reorderKnowledgeNodesAction,
  updateKnowledgeNodeAction,
} from "@/app/actions/knowledge";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import { AdminIcon } from "@/components/admin-icon";
import { CubaSelect2 } from "@/components/cuba-select2";
import { useCubaToast } from "@/components/cuba-toast";
import { DraftStatus } from "@/components/drafts/DraftStatus";
import type { DraftPayload } from "@/components/drafts/types";
import { useAutoSaveDraft } from "@/components/drafts/use-auto-save-draft";
import {
  flattenKnowledgeNodes,
  knowledgeNodeTypeLabels,
  type KnowledgeNode,
  type KnowledgeNodeInput,
  type KnowledgeNodeType,
} from "@/types/knowledge-hierarchy";

const emptySubscribe = () => () => {};

const nodeTypes = Object.keys(knowledgeNodeTypeLabels) as KnowledgeNodeType[];

type NodeDraft = DraftPayload & {
  parent_id: string | null;
  type: KnowledgeNodeType;
  slug: string;
  title: string;
  description: string;
  sort_order: string;
};

const emptyNode: NodeDraft = {
  parent_id: null,
  type: "topic",
  slug: "",
  title: "",
  description: "",
  sort_order: "1",
};

const tableHeaders: ColumnHeader[] = [
  { key: "title", label: "Nama Cabang & Jalur Struktur", sortable: true },
  { key: "type", label: "Tipe Node", width: "w-36" },
  { key: "depth", label: "Tingkat", align: "center", width: "w-24", sortable: true },
  { key: "articles", label: "Artikel", align: "center", width: "w-24", sortable: true },
  { key: "status", label: "Status", align: "center", width: "w-28" },
  { key: "version", label: "Versi", align: "center", width: "w-20" },
  { key: "actions", label: "Aksi", align: "right", width: "w-28" },
];

function HierarchyTreeComponent({
  nodes,
  selectedId,
  onSelect,
  onReorder,
  readOnly,
  nested = false,
}: {
  nodes: KnowledgeNode[];
  selectedId?: string;
  onSelect: (node: KnowledgeNode) => void;
  onReorder: (parentId: string | null, ordered: string[]) => Promise<void>;
  readOnly: boolean;
  nested?: boolean;
}) {
  return (
    <ul
      role={nested ? "group" : "tree"}
      aria-label={nested ? undefined : "Struktur pengetahuan"}
      className="space-y-2"
    >
      {nodes.map((node, index) => {
        const isSelected = selectedId === node.id;
        return (
          <li
            key={node.id}
            role="treeitem"
            aria-expanded={node.children?.length ? true : undefined}
            aria-selected={isSelected}
          >
            <div
              className={`flex items-center justify-between rounded-xl border p-3.5 transition-all ${
                isSelected
                  ? "border-sky-500 bg-sky-50/70 shadow-sm dark:border-sky-800 dark:bg-sky-950/40"
                  : "border-slate-200 bg-white hover:border-slate-300 dark:border-slate-800 dark:bg-slate-900/60"
              }`}
            >
              <button
                type="button"
                onClick={() => onSelect(node)}
                className="min-w-0 flex-1 text-left"
              >
                <div className="flex items-center gap-2">
                  <span className="truncate text-sm font-extrabold text-slate-900 dark:text-white">
                    {node.title}
                  </span>
                  <span className="rounded-md bg-slate-100 px-2 py-0.5 text-[10px] font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                    {knowledgeNodeTypeLabels[node.type] || node.type}
                  </span>
                  {node.status === "archived" && (
                    <span className="rounded bg-rose-50 px-1.5 py-0.5 text-[10px] font-bold text-rose-700 dark:bg-rose-950/40 dark:text-rose-300">
                      Arsip
                    </span>
                  )}
                </div>
                <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-2">
                  <span>{node.article_count} artikel terhubung</span>
                  <span>·</span>
                  <span className="font-mono">v{node.version}</span>
                  <span>·</span>
                  <span className="font-mono text-[10px]">/{node.slug}</span>
                </p>
              </button>

              <div className="flex items-center gap-1.5 ml-3 shrink-0">
                {!readOnly && (
                  <div className="flex items-center gap-1 border-r border-slate-200 dark:border-slate-800 pr-2">
                    <button
                      type="button"
                      className="admin-icon-button !h-7 !w-7"
                      disabled={index === 0}
                      title={`Naikkan urutan ${node.title}`}
                      onClick={() => {
                        const ids = nodes.map((item) => item.id);
                        [ids[index - 1], ids[index]] = [ids[index], ids[index - 1]];
                        void onReorder(node.parent_id ?? null, ids);
                      }}
                    >
                      ↑
                    </button>
                    <button
                      type="button"
                      className="admin-icon-button !h-7 !w-7"
                      disabled={index === nodes.length - 1}
                      title={`Turunkan urutan ${node.title}`}
                      onClick={() => {
                        const ids = nodes.map((item) => item.id);
                        [ids[index + 1], ids[index]] = [ids[index], ids[index + 1]];
                        void onReorder(node.parent_id ?? null, ids);
                      }}
                    >
                      ↓
                    </button>
                  </div>
                )}
                <button
                  type="button"
                  onClick={() => onSelect(node)}
                  className="admin-button-secondary !py-1 !px-2.5 text-xs font-bold"
                >
                  Kelola
                </button>
              </div>
            </div>

            {node.children?.length ? (
              <div className="ml-5 mt-2 border-l-2 border-slate-200 pl-4 dark:border-slate-800">
                <HierarchyTreeComponent
                  nodes={node.children}
                  selectedId={selectedId}
                  onSelect={onSelect}
                  onReorder={onReorder}
                  readOnly={readOnly}
                  nested
                />
              </div>
            ) : null}
          </li>
        );
      })}
    </ul>
  );
}

export function KnowledgeHierarchyManager() {
  const toast = useCubaToast();
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  // Tab State: "tree" | "catalog" | "editor"
  const [activeTab, setActiveTab] = useState<"tree" | "catalog" | "editor">("tree");

  const [tree, setTree] = useState<KnowledgeNode[]>([]);
  const [maxDepth, setMaxDepth] = useState(8);
  const [selected, setSelected] = useState<KnowledgeNode | null>(null);
  const [roles, setRoles] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState(false);

  // Archive Modal State
  const [archiveModalOpen, setArchiveModalOpen] = useState(false);
  const [nodeToArchive, setNodeToArchive] = useState<KnowledgeNode | null>(null);

  // Catalog Table Filters & Sort
  const [query, setQuery] = useState("");
  const [typeFilter, setTypeFilter] = useState("all");
  const [sortKey, setSortKey] = useState("title");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("asc");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);

  // Form State
  const initialForm = useMemo<NodeDraft>(
    () =>
      selected
        ? {
            parent_id: selected.parent_id ?? null,
            type: selected.type,
            slug: selected.slug,
            title: selected.title,
            description: selected.description ?? "",
            sort_order: String(selected.sort_order),
          }
        : emptyNode,
    [selected]
  );
  const [form, setForm] = useState<NodeDraft>(initialForm);
  const [formError, setFormError] = useState("");

  const errorRef = useRef<HTMLDivElement>(null);

  const flatNodes = useMemo(() => flattenKnowledgeNodes(tree), [tree]);

  const canWrite = roles.some((role) =>
    ["Portal Administrator", "Content Editor"].includes(role)
  );

  const readOnly = !canWrite;

  const loadTree = useCallback(async (selectId?: string) => {
    setLoading(true);
    const result = await getKnowledgeHierarchyAction();
    setLoading(false);
    if (!result.success) {
      setError(result.error || "Pohon struktur pengetahuan belum dapat dimuat");
      return;
    }
    setTree(result.data.data);
    setMaxDepth(result.data.max_depth);
    setRoles(result.roles);
    setError("");

    if (selectId) {
      const flattened = flattenKnowledgeNodes(result.data.data);
      const found = flattened.find((item) => item.node.id === selectId);
      if (found) {
        setSelected(found.node);
        setForm({
          parent_id: found.node.parent_id ?? null,
          type: found.node.type,
          slug: found.node.slug,
          title: found.node.title,
          description: found.node.description ?? "",
          sort_order: String(found.node.sort_order),
        });
      }
    }
  }, []);

  useEffect(() => {
    let active = true;
    void getKnowledgeHierarchyAction().then((result) => {
      if (!active) return;
      setLoading(false);
      if (!result.success) {
        setError(result.error || "Pohon struktur pengetahuan belum dapat dimuat");
        return;
      }
      setTree(result.data.data);
      setMaxDepth(result.data.max_depth);
      setRoles(result.roles);
      setError("");
    });
    return () => {
      active = false;
    };
  }, []);

  // Scroll lock for modal
  useEffect(() => {
    if (!archiveModalOpen) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) {
        setArchiveModalOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [archiveModalOpen, busy]);

  // Metrics
  const metrics = useMemo(() => {
    const totalNodes = flatNodes.length;
    const totalArticles = flatNodes.reduce((sum, n) => sum + (n.node.article_count || 0), 0);
    const activeNodes = flatNodes.filter((n) => n.node.status === "active").length;
    const archivedNodes = flatNodes.filter((n) => n.node.status === "archived").length;
    return { totalNodes, totalArticles, activeNodes, archivedNodes };
  }, [flatNodes]);

  const selectNode = (node: KnowledgeNode) => {
    setSelected(node);
    setForm({
      parent_id: node.parent_id ?? null,
      type: node.type,
      slug: node.slug,
      title: node.title,
      description: node.description ?? "",
      sort_order: String(node.sort_order),
    });
    setFormError("");
    setActiveTab("editor");
  };

  const startCreate = () => {
    setSelected(null);
    setForm(emptyNode);
    setFormError("");
    setActiveTab("editor");
  };

  const handleReorder = async (parentId: string | null, orderedIds: string[]) => {
    setBusy(true);
    const result = await reorderKnowledgeNodesAction(parentId, orderedIds);
    setBusy(false);
    if (!result.success) {
      setError(result.error || "Urutan node belum dapat diperbarui");
      return;
    }
    setNotice("Urutan cabang hierarki berhasil diperbarui.");
    await loadTree();
  };

  const descendants = useMemo(() => {
    if (!selected) return new Set<string>();
    const find = (items: KnowledgeNode[]): KnowledgeNode | undefined =>
      items.find((item) => item.id === selected.id) ??
      items.map((item) => find(item.children ?? [])).find(Boolean);
    const current = find(tree);
    return new Set(
      current ? flattenKnowledgeNodes(current.children ?? []).map(({ node: item }) => item.id) : []
    );
  }, [selected, tree]);

  const validParentOptions = useMemo(() => {
    return [
      { value: "", label: "— Level Teratas (Akar Hierarki) —" },
      ...flatNodes
        .filter(
          ({ node }) =>
            node.id !== selected?.id &&
            !descendants.has(node.id) &&
            node.status === "active"
        )
        .map(({ node, path }) => ({
          value: node.id,
          label: `${node.title} (${knowledgeNodeTypeLabels[node.type]})`,
          sublabel: path,
        })),
    ];
  }, [flatNodes, selected, descendants]);

  const nodeTypeSelectOptions = useMemo(
    () =>
      nodeTypes.map((type) => ({
        value: type,
        label: `${knowledgeNodeTypeLabels[type]} (${type})`,
      })),
    []
  );

  const filterTypeOptions = useMemo(
    () => [
      { value: "all", label: "Semua Tipe Node" },
      ...nodeTypes.map((t) => ({
        value: t,
        label: knowledgeNodeTypeLabels[t],
      })),
    ],
    []
  );

  const filteredAndSortedNodes = useMemo(() => {
    const q = query.toLowerCase().trim();
    const list = flatNodes.filter(({ node, path }) => {
      const matchType = typeFilter === "all" || node.type === typeFilter;
      const matchQuery =
        !q ||
        node.title.toLowerCase().includes(q) ||
        node.slug.toLowerCase().includes(q) ||
        path.toLowerCase().includes(q);
      return matchType && matchQuery;
    });

    return list.sort((a, b) => {
      let cmp = 0;
      if (sortKey === "title") {
        cmp = a.node.title.localeCompare(b.node.title, "id");
      } else if (sortKey === "depth") {
        cmp = a.node.depth - b.node.depth;
      } else if (sortKey === "articles") {
        cmp = a.node.article_count - b.node.article_count;
      }
      return sortDirection === "asc" ? cmp : -cmp;
    });
  }, [flatNodes, query, typeFilter, sortKey, sortDirection]);

  const pagedNodes = useMemo(() => {
    const start = (page - 1) * pageSize;
    return filteredAndSortedNodes.slice(start, start + pageSize);
  }, [filteredAndSortedNodes, page, pageSize]);

  const triggerFormError = (msg: string) => {
    setFormError(msg);
    setTimeout(() => {
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
    }, 50);
  };

  const handleSaveForm = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.title.trim()) {
      triggerFormError("Nama cabang struktur wajib diisi.");
      return;
    }
    if (!form.slug.trim()) {
      triggerFormError("Slug cabang struktur wajib diisi.");
      return;
    }

    setBusy(true);
    setFormError("");

    const payload: KnowledgeNodeInput = {
      parent_id: form.parent_id || null,
      type: form.type,
      slug: form.slug.trim(),
      title: form.title.trim(),
      description: form.description.trim(),
      sort_order: Number(form.sort_order) || 1,
    };

    let result;
    if (!selected) {
      result = await createKnowledgeNodeAction(payload);
    } else {
      result = await updateKnowledgeNodeAction(selected.id, {
        type: form.type,
        slug: form.slug.trim(),
        title: form.title.trim(),
        description: form.description.trim(),
        version: selected.version,
      });
      if (
        result.success &&
        (form.parent_id !== (selected.parent_id ?? null) ||
          Number(form.sort_order) !== selected.sort_order)
      ) {
        const updatedVersion = (result.data as KnowledgeNode).version;
        result = await moveKnowledgeNodeAction(selected.id, {
          parent_id: form.parent_id || null,
          sort_order: Number(form.sort_order) || 1,
          version: updatedVersion,
        });
      }
    }

    setBusy(false);

    if (!result.success) {
      triggerFormError(result.error || "Gagal menyimpan struktur cabang.");
      toast.error("Gagal Menyimpan Cabang", result.error || "Terjadi kendala saat menyimpan struktur cabang.");
      return;
    }

    const savedNode = result.data as KnowledgeNode;
    const saveNotice = `Cabang "${form.title}" berhasil disimpan.`;
    setNotice(saveNotice);
    toast.success("Cabang Berhasil Disimpan", saveNotice);
    await loadTree(savedNode.id);
  };

  const confirmArchiveNode = () => {
    if (!selected) return;
    setNodeToArchive(selected);
    setArchiveModalOpen(true);
  };

  const executeArchiveNode = async () => {
    if (!nodeToArchive) return;
    setBusy(true);
    const result = await archiveKnowledgeNodeAction(nodeToArchive.id, nodeToArchive.version);
    setBusy(false);
    setArchiveModalOpen(false);

    if (!result.success) {
      triggerFormError(result.error || "Gagal mengarsipkan cabang node.");
      toast.error("Gagal Mengarsipkan Cabang", result.error || "Terjadi kendala saat mengarsipkan cabang.");
      return;
    }

    const archiveNotice = `Cabang "${nodeToArchive.title}" berhasil diarsipkan.`;
    setNotice(archiveNotice);
    toast.success("Cabang Diarsipkan", archiveNotice);
    setSelected(null);
    setForm(emptyNode);
    setActiveTab("tree");
    await loadTree();
  };

  return (
    <div className="space-y-6" data-cuba-component="knowledge-hierarchy">
      {/* Overview Statistics Cards */}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
            Total Cabang
          </p>
          <p className="mt-1 text-2xl font-black text-slate-900 dark:text-white">
            {metrics.totalNodes}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Node topik terdaftar
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-sky-600 dark:text-sky-400 uppercase tracking-wider">
            Kedalaman Maks
          </p>
          <p className="mt-1 text-2xl font-black text-sky-600 dark:text-sky-400 font-mono">
            {maxDepth} <span className="text-xs font-bold text-slate-500">Level</span>
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Batas struktur pohon
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-emerald-600 dark:text-emerald-400 uppercase tracking-wider">
            Artikel Terhubung
          </p>
          <p className="mt-1 text-2xl font-black text-emerald-600 dark:text-emerald-400">
            {metrics.totalArticles}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Konten dalam hierarki
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-600 dark:text-slate-300 uppercase tracking-wider">
            Node Aktif
          </p>
          <p className="mt-1 text-2xl font-black text-slate-700 dark:text-slate-300">
            {metrics.activeNodes}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Tampil di navigasi
          </p>
        </div>
        <div className="admin-card p-4 col-span-2 sm:col-span-1">
          <p className="text-[11px] font-bold text-rose-600 dark:text-rose-400 uppercase tracking-wider">
            Node Diarsipkan
          </p>
          <p className="mt-1 text-2xl font-black text-rose-600 dark:text-rose-400">
            {metrics.archivedNodes}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Disembunyikan publik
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
          onClick={() => setActiveTab("tree")}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeTab === "tree"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="folder" className="h-4 w-4" />
          Penjelajah Pohon Hierarki
        </button>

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
          Direktori Node Tabel
          <span
            className={`ml-1 rounded-full px-2 py-0.5 text-[10px] font-black ${
              activeTab === "catalog"
                ? "bg-white/20 text-white"
                : "bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
            }`}
          >
            {flatNodes.length}
          </span>
        </button>

        <button
          type="button"
          onClick={() => {
            if (!selected) startCreate();
            else setActiveTab("editor");
          }}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeTab === "editor"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="plus" className="h-4 w-4" />
          {selected ? `Kelola Node: ${selected.title.slice(0, 20)}...` : "Tambah Cabang Baru"}
        </button>
      </div>

      {/* TAB 1: POHON HIERARKI VISUAL */}
      {activeTab === "tree" && (
        <div className="admin-card p-6 space-y-4">
          <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div>
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                Pohon Struktur Pengetahuan &amp; Breadcrumb
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Gunakan panah ↑↓ untuk menukar urutan cabang dalam satu induk yang sama.
              </p>
            </div>
            {canWrite && (
              <button
                type="button"
                onClick={startCreate}
                className="admin-button !py-2 !px-4 text-xs font-bold"
              >
                + Tambah Cabang Baru
              </button>
            )}
          </div>

          {loading ? (
            <div className="p-8 text-center text-xs text-slate-500">Memuat struktur pohon...</div>
          ) : tree.length === 0 ? (
            <div className="p-8 text-center text-xs text-slate-500">
              Belum ada cabang pengetahuan. Klik &ldquo;Tambah Cabang Baru&rdquo; untuk memulai struktur.
            </div>
          ) : (
            <div className="pt-2">
              <HierarchyTreeComponent
                nodes={tree}
                selectedId={selected?.id}
                onSelect={selectNode}
                onReorder={handleReorder}
                readOnly={readOnly}
              />
            </div>
          )}
        </div>
      )}

      {/* TAB 2: DIREKTORI NODE TABEL (AdminDataTable) */}
      {activeTab === "catalog" && (
        <div className="space-y-4">
          <AdminDataTable
            title="Daftar Cabang Struktur Pengetahuan"
            description="Format tabel terstruktur memudahkan pencarian dan penelusuran seluruh cabang."
            itemCount={filteredAndSortedNodes.length}
            headers={tableHeaders}
            searchQuery={query}
            onSearchChange={(q) => {
              setQuery(q);
              setPage(1);
            }}
            searchPlaceholder="Cari judul cabang atau jalur breadcrumb..."
            sortKey={sortKey}
            sortDirection={sortDirection}
            onSortChange={(key) => {
              if (sortKey === key) {
                setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
              } else {
                setSortKey(key);
                setSortDirection("asc");
              }
            }}
            emptyState="Tidak ada node cabang yang sesuai filter pencarian."
            page={page}
            pageSize={pageSize}
            total={filteredAndSortedNodes.length}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
            actions={
              <div className="flex items-center gap-2">
                <CubaSelect2
                  value={typeFilter}
                  onChange={(val) => {
                    setTypeFilter(val);
                    setPage(1);
                  }}
                  options={filterTypeOptions}
                  placeholder="Semua Tipe Node"
                  className="w-48"
                  triggerClassName="!h-9 text-xs"
                />
              </div>
            }
          >
            {pagedNodes.map(({ node, path }) => (
              <tr
                key={node.id}
                className="group border-b border-slate-100 transition hover:bg-slate-50/70 dark:border-slate-800/80 dark:hover:bg-slate-800/40"
              >
                {/* Judul & Jalur */}
                <td className="py-3 px-4">
                  <button
                    type="button"
                    onClick={() => selectNode(node)}
                    className="text-left font-bold text-slate-900 group-hover:text-sky-600 dark:text-white dark:group-hover:text-sky-400 transition-colors"
                  >
                    {node.title}
                  </button>
                  <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 truncate max-w-md">
                    {path}
                  </p>
                </td>

                {/* Tipe Node */}
                <td className="py-3 px-4 text-xs">
                  <span className="inline-flex items-center rounded-md bg-slate-100 px-2 py-0.5 text-xs font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-300 border border-slate-200 dark:border-slate-700">
                    {knowledgeNodeTypeLabels[node.type] || node.type}
                  </span>
                </td>

                {/* Tingkat Kedalaman */}
                <td className="py-3 px-4 text-center font-mono text-xs text-slate-600 dark:text-slate-300">
                  Lvl {node.depth}
                </td>

                {/* Jumlah Artikel */}
                <td className="py-3 px-4 text-center">
                  <span className="inline-flex items-center gap-1 rounded-md bg-sky-50 px-2 py-0.5 text-xs font-bold text-sky-700 dark:bg-sky-950/60 dark:text-sky-300 border border-sky-200 dark:border-sky-900">
                    {node.article_count}
                  </span>
                </td>

                {/* Status */}
                <td className="py-3 px-4 text-center">
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      node.status === "active" ? "cuba-badge-success" : "cuba-badge-neutral"
                    }`}
                  >
                    {node.status === "active" ? "Aktif" : "Arsip"}
                  </span>
                </td>

                {/* Versi */}
                <td className="py-3 px-4 text-center text-xs font-mono text-slate-500 dark:text-slate-400">
                  v{node.version}
                </td>

                {/* Aksi */}
                <td className="py-3 px-4 text-right">
                  <button
                    type="button"
                    onClick={() => selectNode(node)}
                    className="admin-button-secondary !py-1 !px-2.5 text-xs font-bold"
                  >
                    Kelola
                  </button>
                </td>
              </tr>
            ))}
          </AdminDataTable>
        </div>
      )}

      {/* TAB 3: WORKSPACE EDITOR NODE */}
      {activeTab === "editor" && (
        <form onSubmit={handleSaveForm} className="space-y-6">
          {/* Section 1: Informasi Cabang */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex items-center justify-between">
              <div>
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  1. Informasi Cabang Struktur
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Judul, slug url, klasifikasi tipe node, dan deskripsi cakupan topik.
                </p>
              </div>
              {selected && (
                <div className="flex items-center gap-2">
                  <span className="text-xs text-slate-500">Status:</span>
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      selected.status === "active" ? "cuba-badge-success" : "cuba-badge-neutral"
                    }`}
                  >
                    {selected.status === "active" ? "Aktif" : "Arsip"}
                  </span>
                </div>
              )}
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Nama Cabang Struktur <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  value={form.title}
                  disabled={readOnly}
                  onChange={(e) => {
                    const val = e.target.value;
                    setForm((curr) => ({
                      ...curr,
                      title: val,
                      slug: !selected ? val.toLowerCase().replace(/[^a-z0-9]+/g, "-") : curr.slug,
                    }));
                  }}
                  placeholder="Contoh: Tata Kelola Infrastruktur Cloud"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Slug URL <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  value={form.slug}
                  disabled={readOnly}
                  onChange={(e) => setForm((curr) => ({ ...curr, slug: e.target.value }))}
                  placeholder="tata-kelola-infrastruktur-cloud"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 font-mono text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Tipe Node Hierarki <span className="text-rose-500">*</span>
                </label>
                <CubaSelect2
                  value={form.type}
                  disabled={readOnly}
                  onChange={(val) => setForm((curr) => ({ ...curr, type: val as KnowledgeNodeType }))}
                  options={nodeTypeSelectOptions}
                  placeholder="Pilih tipe..."
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Deskripsi Cakupan Topik (Opsional)
                </label>
                <textarea
                  rows={3}
                  value={form.description}
                  disabled={readOnly}
                  onChange={(e) => setForm((curr) => ({ ...curr, description: e.target.value }))}
                  placeholder="Penjelasan ringkas tentang lingkup materi atau topik yang dihimpun dalam cabang ini..."
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>
            </div>
          </div>

          {/* Section 2: Penempatan Induk & Urutan */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                2. Penempatan Induk &amp; Urutan Tampil
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Tentukan di bawah cabang induk mana node ini bernaung dan nomor urutannya.
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Cabang Induk (Parent Node)
                </label>
                <CubaSelect2
                  value={form.parent_id || ""}
                  disabled={readOnly}
                  onChange={(val) => setForm((curr) => ({ ...curr, parent_id: val || null }))}
                  options={validParentOptions}
                  placeholder="Pilih induk..."
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Urutan Tampil (Sort Order)
                </label>
                <input
                  type="number"
                  min={1}
                  max={99}
                  value={form.sort_order}
                  disabled={readOnly}
                  onChange={(e) => setForm((curr) => ({ ...curr, sort_order: e.target.value }))}
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>
            </div>
          </div>

          {/* Form Error Banner with Auto-scroll */}
          <div ref={errorRef}>
            {formError && (
              <div
                id="form-error-alert"
                role="alert"
                className="rounded-xl border border-rose-300 bg-rose-50 p-4 text-xs font-bold text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300 flex items-center justify-between"
              >
                <span>{formError}</span>
              </div>
            )}
          </div>

          {/* Form Footer Actions Bar */}
          <div className="admin-card p-4 flex flex-col sm:flex-row items-center justify-between gap-4 sticky bottom-4 z-10 shadow-lg border-sky-100 dark:border-sky-950/60">
            <div className="flex items-center gap-3">
              <button
                type="button"
                onClick={() => setActiveTab("tree")}
                className="admin-button-secondary text-xs"
              >
                Kembali ke Pohon
              </button>

              {selected && !readOnly && selected.status === "active" && (
                <button
                  type="button"
                  disabled={busy}
                  onClick={confirmArchiveNode}
                  className="rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2 text-xs font-bold text-rose-700 hover:bg-rose-100 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300 transition"
                >
                  Arsipkan Cabang
                </button>
              )}
            </div>

            <div className="flex items-center gap-3">
              {!readOnly && (
                <button
                  type="submit"
                  disabled={busy}
                  className="admin-button flex items-center gap-2 text-xs font-bold !py-2.5 !px-5"
                >
                  <AdminIcon name="check" className="h-4 w-4" />
                  {busy ? "Menyimpan..." : selected ? "Perbarui Cabang" : "Simpan Cabang Baru"}
                </button>
              )}
            </div>
          </div>
        </form>
      )}

      {/* MODAL KONFIRMASI ARSIP CABANG (Portal z-[100]) */}
      {mounted && archiveModalOpen && nodeToArchive && (
        createPortal(
          <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 backdrop-blur-sm p-4 overflow-y-auto"
            onClick={() => {
              if (!busy) setArchiveModalOpen(false);
            }}
          >
            <div
              className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl dark:border-slate-800 dark:bg-slate-900 text-slate-900 dark:text-white"
              onClick={(e) => e.stopPropagation()}
            >
              <h3 className="text-base font-extrabold text-rose-600 dark:text-rose-400">
                Arsipkan Cabang Struktur
              </h3>
              <p className="mt-2 text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
                Apakah Anda yakin ingin mengarsipkan cabang{" "}
                <span className="font-bold text-slate-900 dark:text-white">
                  &ldquo;{nodeToArchive.title}&rdquo;
                </span>
                ? Cabang ini beserta struktur turunannya tidak akan lagi tampil pada navigasi dan breadcrumb portal publik.
              </p>

              <div className="mt-6 flex items-center justify-end gap-3">
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => setArchiveModalOpen(false)}
                  className="admin-button-secondary text-xs"
                >
                  Batal
                </button>
                <button
                  type="button"
                  disabled={busy}
                  onClick={executeArchiveNode}
                  className="rounded-xl bg-rose-600 px-4 py-2 text-xs font-bold text-white hover:bg-rose-700 transition"
                >
                  {busy ? "Memproses..." : "Ya, Arsipkan Cabang"}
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
