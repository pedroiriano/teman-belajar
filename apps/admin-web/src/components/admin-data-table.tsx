"use client";

import { Children, cloneElement, isValidElement, useId, useState, type ReactNode } from "react";
import Link from "next/link";
import { AdminIcon } from "@/components/admin-icon";
import { AdminClientPagination } from "@/components/admin-pagination";
import { CubaSelect2 } from "@/components/cuba-select2";
import { tableGroups, tableCells, tableText, tableValue, rowCheckbox, tableCsv, updatePageSelection, type TableCellProps } from "@/lib/admin-table-model";
import { compareTableValues } from "@/lib/table-presentation";

export interface ColumnHeader {
  key?: string;
  label: string;
  sortable?: boolean;
  className?: string;
  width?: string;
  align?: "left" | "center" | "right";
}

export interface AdminDataTableProps {
  title: string;
  description?: string;
  titleAlign?: "left" | "center";
  itemCount: number;
  headers: (string | ColumnHeader)[];
  children?: ReactNode;
  emptyState?: string;
  loading?: boolean;
  error?: string | null;
  compact?: boolean;
  retryHref?: string;
  // Cuba DataTables enhancements
  actions?: ReactNode;
  searchQuery?: string;
  onSearchChange?: (query: string) => void;
  searchPlaceholder?: string;
  searchable?: boolean;
  statusFilter?: string;
  statusOptions?: (string | { value: string; label: string })[];
  onStatusFilterChange?: (status: string) => void;
  sortKey?: string;
  sortDirection?: "asc" | "desc";
  onSortChange?: (key: string) => void;
  freshnessText?: string;
  responsiveCards?: boolean;
  // Cuba Bulk Selection
  selectable?: boolean;
  isAllSelected?: boolean;
  isSomeSelected?: boolean;
  onToggleSelectAll?: (checked: boolean, visibleIds?: string[]) => void;
  bulkActionBar?: ReactNode;
  // Cuba Pagination & Count Utilities
  page?: number;
  pageSize?: number;
  total?: number;
  onPageChange?: (page: number) => void;
  onPageSizeChange?: (pageSize: number) => void;
  pageSizeOptions?: number[];
  paginationSlot?: ReactNode;
  sortScope?: "dataset" | "page";
  searchScope?: "dataset" | "page";
}

type CellProps = TableCellProps;

/**
 * CubaSortIcon renders dual stacked chevrons matching Cuba DataTables design:
 * - When not sorted: both carets are muted/faint slate
 * - When sorted ascending: top caret is highlighted in Sky Blue accent, bottom is faint
 * - When sorted descending: bottom caret is highlighted in Sky Blue accent, top is faint
 */
export function CubaSortIcon({
  isSorted,
  sortDirection = "asc",
}: {
  isSorted: boolean;
  sortDirection?: "asc" | "desc";
}) {
  const isAsc = isSorted && sortDirection === "asc";
  const isDesc = isSorted && sortDirection === "desc";

  return (
    <span
      className="inline-flex flex-col items-center justify-center -space-y-0.5 ml-1.5 shrink-0"
      aria-hidden="true"
    >
      <svg
        className={`h-2.5 w-2.5 transition-all duration-150 ${
          isAsc
            ? "text-sky-600 dark:text-sky-400 opacity-100 scale-110"
            : "text-slate-500 dark:text-slate-400 opacity-100"
        }`}
        viewBox="0 0 10 6"
        fill="currentColor"
      >
        <path d="M5 0.5L9.5 5.5H0.5L5 0.5Z" />
      </svg>
      <svg
        className={`h-2.5 w-2.5 transition-all duration-150 ${
          isDesc
            ? "text-sky-600 dark:text-sky-400 opacity-100 scale-110"
            : "text-slate-500 dark:text-slate-400 opacity-100"
        }`}
        viewBox="0 0 10 6"
        fill="currentColor"
      >
        <path d="M5 5.5L0.5 0.5H9.5L5 5.5Z" />
      </svg>
    </span>
  );
}

export function AdminDataTable({
  title,
  description,
  titleAlign = "left",
  itemCount,
  headers,
  children,
  emptyState = "Belum ada data.",
  loading = false,
  error,
  compact = false,
  retryHref,
  actions,
  searchQuery,
  onSearchChange,
  searchPlaceholder = "Cari di tabel…",
  searchable = true,
  statusFilter,
  statusOptions,
  onStatusFilterChange,
  sortKey,
  sortDirection = "asc",
  onSortChange,
  freshnessText,
  responsiveCards = true,
  selectable: suppliedSelectable,
  isAllSelected = false,
  isSomeSelected = false,
  onToggleSelectAll,
  bulkActionBar,
  page,
  pageSize = 10,
  total,
  onPageChange,
  onPageSizeChange,
  pageSizeOptions = [10, 20, 50],
  paginationSlot,
  sortScope = "dataset",
  searchScope = "dataset",
}: AdminDataTableProps) {
  const tableId = useId();
  const [localPage, setLocalPage] = useState(1);
  const [localSize, setLocalSize] = useState(10);
  const [localQuery, setLocalQuery] = useState("");
  const [localStatus, setLocalStatus] = useState("all");
  const [selection, setSelection] = useState<{scope: string; ids: Set<string>}>({scope: "", ids: new Set()});
  const [localSort, setLocalSort] = useState({ key: "", direction: "asc" as "asc" | "desc" });
  const groups = tableGroups(children);
  const hasSpanningRows = groups.some(group => group.details.length > 0);
  const selectable = (suppliedSelectable ?? true) && (groups.length > 0 || itemCount === 0);
  const automaticSelection = selectable && !onToggleSelectAll;
  const offset = suppliedSelectable ? 1 : 0;
  const localControls = !onSortChange;
  const localPagination = !paginationSlot && !onPageChange;
  const normalizedHeaders: ColumnHeader[] = headers.map((header, index) => {
    const col = typeof header === "string" ? {label: header} : header;
    return {...col, key: col.key ?? String(index), sortable: col.sortable ?? !(/aksi|tindakan|preview/i.test(col.label) || ["actions", "preview"].includes(col.key ?? ""))};
  });
  const statusIndex = normalizedHeaders.findIndex(col => col.key === "status" || /status|presensi/i.test(col.label));
  const automaticStatus = !onStatusFilterChange && statusOptions === undefined && statusIndex >= 0;
  const statusValues = [...new Set(groups.map(group => String(tableValue(group.row, statusIndex + offset)).trim()).filter(Boolean))];
  const effectiveStatusOptions = onStatusFilterChange ? statusOptions : automaticStatus ? ["all", ...new Set([...statusValues, ...(localStatus !== "all" ? [localStatus] : [])])].map(value => ({value,label:value === "all" ? "Semua status" : value})) : [];
  const changeStatus = onStatusFilterChange ?? ((value: string) => {setLocalStatus(value);setLocalPage(1);});
  const changeSearch = onSearchChange ?? ((value: string) => {setLocalQuery(value);setLocalPage(1);});
  const activeSortKey = onSortChange ? sortKey : localSort.key;
  const activeDirection = onSortChange ? sortDirection : localSort.direction;
  const changeSort = onSortChange ?? ((key: string) => { setLocalSort(prev => ({ key, direction: prev.key === key && prev.direction === "asc" ? "desc" : "asc" })); setLocalPage(1); });
  const dataColumns = normalizedHeaders.map((col,index) => ({col,index})).filter(({col}) => !/aksi|tindakan|preview/i.test(col.label) && !["actions","preview"].includes(col.key ?? ""));
  const filteredGroups = groups.filter(group => {
    const matchesSearch = onSearchChange || !localQuery.trim() || dataColumns.some(({index}) => tableText(tableCells(group.row)[index + offset]).toLocaleLowerCase("id").includes(localQuery.trim().toLocaleLowerCase("id")));
    const matchesStatus = !automaticStatus || localStatus === "all" || String(tableValue(group.row, statusIndex + offset)).trim() === localStatus;
    return matchesSearch && matchesStatus;
  });
  const sortIndex = normalizedHeaders.findIndex(col => col.key === activeSortKey) + offset;
  const orderedGroups = localControls && localSort.key ? [...filteredGroups].sort((a,b) => compareTableValues(tableValue(a.row,sortIndex),tableValue(b.row,sortIndex)) * (activeDirection === "asc" ? 1 : -1)) : filteredGroups;
  const currentPage = Math.min(localPage, Math.max(1, Math.ceil(orderedGroups.length / localSize)));
  const displayedGroups = localPagination ? orderedGroups.slice((currentPage - 1) * localSize, currentPage * localSize) : orderedGroups;
  const selectableGroups = displayedGroups.filter(group => !suppliedSelectable || !rowCheckbox(tableCells(group.row)[0])?.props.disabled);
  const visibleIds = selectableGroups.map(group => group.id);
  const selectionScope = JSON.stringify([page ?? currentPage, localSize, pageSize, localQuery, localStatus, searchQuery, statusFilter, activeSortKey, activeDirection, visibleIds]);
  const selected = selection.scope === selectionScope ? selection.ids : new Set<string>();
  const checks = selectableGroups.map(group => automaticSelection ? selected.has(group.id) : rowCheckbox(tableCells(group.row)[0])?.props.checked ?? false);
  const allChecked = checks.length ? checks.every(Boolean) : isAllSelected;
  const someChecked = checks.length ? checks.some(Boolean) && !allChecked : isSomeSelected;
  const togglePage = (checked: boolean) => {
    if (automaticSelection) setSelection({scope:selectionScope,ids:updatePageSelection(selected,visibleIds,checked)});
    else onToggleSelectAll?.(checked, visibleIds);
  };
  const labeledRows = displayedGroups.flatMap(group => {
    const cells = tableCells(group.row);
    if (automaticSelection) cells.unshift(<td key="selection" className="w-10 px-4 py-3 text-center" onClick={event => event.stopPropagation()}><input type="checkbox" className="cuba-checkbox h-4 w-4" checked={selected.has(group.id)} disabled={loading || Boolean(error)} aria-label={`Pilih baris ${tableText(cells[0]).slice(0,100) || group.id}`} onChange={event => setSelection({scope:selectionScope,ids:updatePageSelection(selected,[group.id],event.target.checked)})} /></td>);
    const primary = cloneElement(group.row, {key:group.id}, cells.map((cell,index) => isValidElement<CellProps>(cell) && cell.type === "td" && !cell.props.colSpan ? cloneElement(cell,{"data-label":cell.props["data-label"] ?? (selectable && index === 0 ? "Pilih" : normalizedHeaders[index - (selectable ? 1 : 0)]?.label)}) : cell));
    const details = group.details.map((row,index) => cloneElement(row,{key:`${group.id}-detail-${index}`},Children.map(row.props.children,cell => automaticSelection && isValidElement<CellProps>(cell) && cell.props.colSpan ? cloneElement(cell,{colSpan:cell.props.colSpan + 1}) : cell)));
    return [primary,...details];
  });
  function exportSelection() {
    const csv = tableCsv(dataColumns.map(({col})=>col.label),displayedGroups.filter(group=>selected.has(group.id)).map(group=>dataColumns.map(({index})=>tableValue(group.row,index + offset))));
    const url = URL.createObjectURL(new Blob([csv],{type:"text/csv;charset=utf-8"}));
    const anchor = document.createElement("a"); anchor.href=url; anchor.download="teman-belajar-data-terpilih.csv"; anchor.click(); window.setTimeout(()=>URL.revokeObjectURL(url),0);
  }
  const hasToolbarControls = searchable || Boolean(effectiveStatusOptions?.length) || Boolean(freshnessText);
  const scopeIsPage = Boolean(onPageChange || paginationSlot) && ((total ?? itemCount) > groups.length || searchScope === "page" || sortScope === "page");
  const tableControls = <div className="flex flex-wrap items-center gap-3">
    {searchable && <div className="relative min-w-0 w-full sm:max-w-sm sm:flex-1"><AdminIcon name="search" className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" /><input type="search" value={onSearchChange ? searchQuery ?? "" : localQuery} onChange={event=>changeSearch(event.target.value)} placeholder={searchPlaceholder} className="admin-input !h-9 !py-1 !pl-9 text-xs" aria-label={`Cari data di tabel ${title}`} /></div>}
    {effectiveStatusOptions && effectiveStatusOptions.length > 0 && <div className="w-full sm:w-48"><CubaSelect2 id={`${tableId}-status-filter`} value={onStatusFilterChange ? statusFilter ?? "all" : localStatus} onChange={changeStatus} options={[
      ...(effectiveStatusOptions.some(opt=>(typeof opt === "string" ? opt : opt.value)==="all") ? [] : [{value:"all",label:"Semua status"}]),
      ...effectiveStatusOptions.map(opt=>({value:typeof opt === "string" ? opt : opt.value,label:typeof opt === "string" ? opt : opt.label})),
    ]} placeholder="Filter status" clearable={false} /></div>}
    {freshnessText && <span className="text-xs text-slate-500 dark:text-slate-400">{freshnessText}</span>}
  </div>;

  return (
    <section
      className="cuba-data-table admin-table-shell rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-sm overflow-hidden"
      aria-labelledby={tableId}
    >
      {compact ? (
        <h2 id={tableId} className="sr-only">
          {title}
        </h2>
      ) : (
        <div className="admin-table-toolbar border-b border-slate-200 dark:border-slate-800 p-4 sm:p-5 flex flex-col gap-4">
          <div
            className={`flex flex-col ${
              titleAlign === "center"
                ? "items-center text-center justify-center"
                : "sm:flex-row sm:items-center sm:justify-between"
            } gap-3`}
          >
            <div className={titleAlign === "center" ? "flex flex-col items-center text-center" : ""}>
              <div className={`flex items-center gap-3 ${titleAlign === "center" ? "justify-center" : ""}`}>
                <h2
                  id={tableId}
                  className="text-base font-extrabold text-slate-900 dark:text-white tracking-tight"
                >
                  {title}
                </h2>
                <span className="rounded-full bg-slate-100 dark:bg-slate-800 border border-slate-200/80 dark:border-slate-700/80 px-2.5 py-0.5 text-xs font-bold text-slate-700 dark:text-slate-300 shadow-sm">
                  {total ?? (localPagination ? orderedGroups.length : itemCount)} data
                </span>
              </div>
              {description && (
                <p className={`mt-1 text-xs text-slate-500 dark:text-slate-400 ${titleAlign === "center" ? "text-center" : ""}`}>
                  {description}
                </p>
              )}
            </div>
            {actions && <div className="flex items-center gap-2">{actions}</div>}
          </div>

          {hasToolbarControls && tableControls}
        </div>
      )}

      {compact && hasToolbarControls && <div className="border-b border-slate-200 dark:border-slate-800 p-4">{tableControls}</div>}
      {automaticSelection && selected.size > 0 && <div className="flex flex-wrap items-center gap-3 border-b border-slate-200 dark:border-slate-800 p-4" role="region" aria-label="Pilihan baris tabel"><span className="text-sm font-bold">{selected.size} baris dipilih pada halaman ini</span><button type="button" className="admin-button-secondary" onClick={exportSelection}>Ekspor CSV terpilih</button><button type="button" className="admin-button-secondary" onClick={()=>setSelection({scope:selectionScope,ids:new Set()})}>Batal pilih</button></div>}
      <div className="overflow-x-auto">
        {scopeIsPage && ((!onSearchChange || automaticStatus || localControls || searchScope === "page" || sortScope === "page")) && <p className="px-4 py-2 text-xs text-slate-500">Kontrol lokal berlaku pada halaman yang dimuat; pencarian atau pengurutan server mengikuti filter modul.</p>}

        <table
          className={`cuba-table admin-table w-full border-collapse text-left ${
            responsiveCards && !hasSpanningRows ? "cuba-table-responsive-cards" : ""
          }`}
        >
          <thead className="bg-slate-50 dark:bg-slate-800/60 border-b border-slate-200 dark:border-slate-800">
            <tr>
              {selectable && (
                <th
                  scope="col"
                  className="w-10 px-4 py-3 text-center"
                >
                  <input
                    type="checkbox"
                    className="cuba-checkbox h-4 w-4 rounded border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-sky-600 focus:ring-sky-500 cursor-pointer"
                    checked={Boolean(allChecked)}
                    disabled={loading || Boolean(error) || visibleIds.length === 0}
                    ref={(el) => {
                      if (el) {
                        el.indeterminate = Boolean(someChecked && !allChecked);
                      }
                    }}
                    onChange={(e) => togglePage(e.target.checked)}
                    aria-label="Pilih semua baris di halaman ini"
                  />
                </th>
              )}
              {normalizedHeaders.map((col, idx) => {
                const isSortable = Boolean(col.sortable && col.key && (onSortChange || localControls));
                const isSorted = isSortable && activeSortKey === col.key;
                const widthClass = col.width ? col.width : "";
                const alignClass =
                  col.align === "center"
                    ? "text-center"
                    : col.align === "right"
                    ? "text-right"
                    : "";
                const baseClass = "whitespace-nowrap px-4 py-3 text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400";
                const thClass = `${baseClass} ${widthClass} ${alignClass} ${col.className || ""}`.trim();
                return (
                  <th
                    key={col.key || `${col.label}-${idx}`}
                    scope="col"
                    className={thClass}
                    aria-sort={
                      isSortable
                        ? isSorted
                          ? activeDirection === "asc"
                            ? "ascending"
                            : "descending"
                          : "none"
                        : undefined
                    }
                  >
                    {isSortable ? (
                      <button
                        type="button"
                        onClick={() => changeSort(isSorted && activeDirection === "desc" ? "" : col.key!)}
                        className={`group inline-flex items-center gap-1 font-bold uppercase tracking-wider transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 rounded px-1 -mx-1 py-0.5 ${
                          isSorted
                            ? "text-sky-700 dark:text-sky-300"
                            : "text-slate-700 dark:text-slate-300 hover:text-sky-600 dark:hover:text-sky-400"
                        } ${
                          col.align === "right"
                            ? "justify-end ml-auto"
                            : col.align === "center"
                            ? "justify-center mx-auto"
                            : "justify-start"
                        }`}
                        aria-label={`Urutkan berdasarkan ${col.label}${
                          isSorted
                            ? activeDirection === "asc"
                              ? " (saat ini urut menaik)"
                              : " (saat ini urut menurun)"
                            : ""
                        }`}
                        title={isSorted && activeDirection === "desc" ? "Pulihkan urutan bawaan" : `Klik untuk mengurutkan berdasarkan ${col.label}`}
                      >
                        <span className={isSorted ? "text-sky-700 dark:text-sky-300 font-extrabold" : ""}>
                          {col.label}
                        </span>
                        <CubaSortIcon isSorted={isSorted} sortDirection={activeDirection} />
                      </button>
                    ) : col.label ? (
                      col.label
                    ) : (
                      <span className="sr-only">{col.key || "Kolom Kontrol"}</span>
                    )}
                  </th>
                );
              })}
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100 dark:divide-slate-800/60">
            {loading ? (
              <tr>
                <td colSpan={normalizedHeaders.length + (selectable ? 1 : 0)} className="p-8 text-center">
                  <div className="mx-auto max-w-sm space-y-3" role="status">
                    <div className="h-4 w-3/4 mx-auto animate-pulse rounded bg-slate-200 dark:bg-slate-700" />
                    <div className="h-4 w-1/2 mx-auto animate-pulse rounded bg-slate-200 dark:bg-slate-700" />
                    <div className="h-4 w-5/6 mx-auto animate-pulse rounded bg-slate-200 dark:bg-slate-700" />
                    <p className="mt-3 text-xs text-slate-500 dark:text-slate-400 font-medium">
                      Memuat data…
                    </p>
                  </div>
                </td>
              </tr>
            ) : error ? (
              <tr>
                <td
                  colSpan={normalizedHeaders.length + (selectable ? 1 : 0)}
                  className="p-8 text-center text-rose-700 dark:text-rose-400"
                  role="alert"
                >
                  <p className="font-semibold text-sm">{error}</p>
                  {retryHref && (
                    <Link
                      className="mt-3 inline-flex text-xs font-bold underline hover:no-underline"
                      href={retryHref}
                    >
                      Coba lagi
                    </Link>
                  )}
                </td>
              </tr>
            ) : filteredGroups.length === 0 ? (
              <tr>
                <td
                  colSpan={normalizedHeaders.length + (selectable ? 1 : 0)}
                  className="p-10 text-center"
                >
                  <div className="mx-auto max-w-sm flex flex-col items-center justify-center text-slate-400 dark:text-slate-500">
                    <AdminIcon name="file" className="h-8 w-8 mb-2 stroke-[1.5] text-slate-300 dark:text-slate-600" />
                    <p className="text-sm font-medium text-slate-600 dark:text-slate-400">{emptyState}</p>
                  </div>
                </td>
              </tr>
            ) : (
              groups.length ? labeledRows : children
            )}
          </tbody>
        </table>
      </div>
      {bulkActionBar}
      {paginationSlot ? (
        <div className="border-t border-slate-200 dark:border-slate-800 p-4 bg-slate-50/50 dark:bg-slate-800/40">
          {paginationSlot}
        </div>
      ) : page && onPageChange ? (
        <div className="border-t border-slate-200 dark:border-slate-800 p-4 bg-slate-50/50 dark:bg-slate-800/40">
          <AdminClientPagination
            page={page}
            pages={Math.max(1, Math.ceil((total ?? itemCount) / pageSize))}
            total={total ?? itemCount}
            pageSize={pageSize}
            onPageChange={onPageChange}
            onPageSizeChange={onPageSizeChange}
            pageSizeOptions={pageSizeOptions}
          />
        </div>
      ) : localPagination ? (
        <div className="border-t border-slate-200 dark:border-slate-800 p-4">
          <AdminClientPagination page={currentPage} pages={Math.max(1, Math.ceil(orderedGroups.length / localSize))} total={orderedGroups.length} pageSize={localSize} onPageChange={setLocalPage} onPageSizeChange={size => { setLocalSize(size); setLocalPage(1); }} pageSizeOptions={pageSizeOptions} />
        </div>
      ) : null}
    </section>
  );
}
