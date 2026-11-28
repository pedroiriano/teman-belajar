const sorter = new Intl.Collator("id", {numeric: true, sensitivity: "base"});

function csvCell(value) {
  const safe = /^[\s\uFEFF]*[=+@-]|^[\t\r\n]/u.test(value) ? "'" + value : value;
  return '"' + safe.replaceAll('"', '""') + '"';
}

export function enhanceTable(container, toast) {
  const find = (selector) => container.querySelector(selector);
  const table = find("table");
  if (!table || !table.tBodies[0]) return;
  const body = table.tBodies[0];
  const hasCheckCol = Boolean(find("[data-table-all]"));
  const headerCells = [...table.tHead.rows[0].cells];
  const exportStart = hasCheckCol ? 1 : 0;
  const exportEnd = headerCells.length - (headerCells.at(-1)?.dataset.noExport !== undefined ? 1 : 0);
  const headers = headerCells.slice(exportStart, exportEnd).map((th) => th.textContent.replace(/[↕↑↓]/g, "").trim());

  const entries = [...body.rows].filter((row) => row.cells.length > 1).map((row, idx) => {
    const data = [...row.cells].slice(exportStart, exportEnd).map((cell) => cell.textContent.replace(/\s+/g, " ").trim());
    const id = row.dataset.item || String(idx + 1);
    return {
      row,
      id,
      module: row.dataset.module || container.dataset.module || "",
      status: (row.dataset.status || "").trim(),
      check: row.querySelector("[data-row-check]"),
      data,
      search: data.join(" ").toLocaleLowerCase("id"),
    };
  });

  const all = find("[data-table-all]");
  const search = find("[data-table-search]");
  const status = find("[data-table-status]");
  const size = find("[data-table-size]");
  const previous = find("[data-table-prev]");
  const next = find("[data-table-next]");
  const arrows = [...table.querySelectorAll("[data-sort]")];
  const bulkInput = find("[data-bulk-items]");
  const selected = new Set();
  let ordered = entries;
  let shown = [];
  let page = 1;
  let sortColumn = -1;
  let descending = false;

  const updateSelection = () => {
    if (!all) return;
    const checked = shown.filter((entry) => selected.has(entry.id)).length;
    all.disabled = shown.length === 0;
    all.checked = checked > 0 && checked === shown.length;
    all.indeterminate = checked > 0 && !all.checked;
    const bulk = find("[data-selection]");
    if (bulk) bulk.hidden = selected.size === 0;
    const countNode = find("[data-selected-count]");
    if (countNode) countNode.textContent = `${selected.size} baris dipilih`;
    if (bulkInput) {
      const pairs = entries
        .filter((e) => selected.has(e.id))
        .map((e) => (e.module ? `${e.module}:${e.id}` : e.id));
      bulkInput.value = pairs.join(",");
    }
  };

  const render = () => {
    const keyword = (search?.value || "").trim().toLocaleLowerCase("id");
    const statusFilter = (status?.value || "").trim().toLocaleLowerCase("id");
    const statusRe = statusFilter
      ? new RegExp(`(^|\\s)${statusFilter.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}(\\s|$)`, "i")
      : null;
    ordered = entries.filter((entry) => {
      const st = entry.status.toLocaleLowerCase("id");
      const statusOk = !statusFilter || (st ? st === statusFilter : statusRe.test(entry.search));
      return statusOk && entry.search.includes(keyword);
    });
    if (sortColumn >= 0) {
      const value = (entry) => entry.row.cells[sortColumn]?.dataset.sortValue ?? entry.row.cells[sortColumn]?.textContent.trim() ?? "";
      ordered.sort((a, b) => (descending ? -1 : 1) * sorter.compare(value(a), value(b)));
    }
    const hasPager = Boolean(previous || next || size);
    const perPage = hasPager ? Number(size?.value || 10) : Math.max(ordered.length, 1);
    const totalPages = Math.max(1, Math.ceil(ordered.length / perPage));
    page = Math.min(page, totalPages);
    const start = (page - 1) * perPage;
    shown = ordered.slice(start, start + perPage);
    const visible = new Set(shown);
    for (const entry of entries) entry.row.hidden = !visible.has(entry);
    for (const entry of shown) body.append(entry.row);
    if (previous) previous.disabled = page === 1;
    if (next) next.disabled = page === totalPages;
    const emptyEl = find("[data-table-empty]");
    if (emptyEl) emptyEl.hidden = ordered.length > 0;
    const countEl = find("[data-table-count]");
    if (countEl) {
      countEl.textContent = ordered.length
        ? `${start + 1}–${start + shown.length} dari ${ordered.length} data · Halaman ${page}/${totalPages}`
        : "0 data";
    }
    updateSelection();
  };

  for (const node of [find("[data-table-controls]"), find("[data-table-footer]"), all, ...arrows, ...entries.map(({check}) => check)]) {
    if (node) node.hidden = false;
  }
  for (const filter of [search, status, size].filter(Boolean)) {
    filter.addEventListener(filter === search ? "input" : "change", () => {
      page = 1;
      render();
    });
  }
  previous?.addEventListener("click", () => { page -= 1; render(); });
  next?.addEventListener("click", () => { page += 1; render(); });

  for (const button of arrows) {
    button.addEventListener("click", () => {
      const column = Number(button.dataset.sort);
      descending = sortColumn === column ? !descending : false;
      sortColumn = column;
      for (const arrow of arrows) {
        arrow.textContent = arrow === button ? (descending ? "↓" : "↑") : "↕";
        arrow.closest("th")?.removeAttribute("aria-sort");
      }
      button.closest("th")?.setAttribute("aria-sort", descending ? "descending" : "ascending");
      page = 1;
      render();
    });
  }

  const set = (entry, value) => {
    if (!entry.check) return;
    entry.check.checked = value;
    if (value) selected.add(entry.id);
    else selected.delete(entry.id);
  };
  for (const entry of entries) {
    entry.check?.addEventListener("change", () => {
      set(entry, entry.check.checked);
      updateSelection();
    });
  }
  all?.addEventListener("change", () => {
    for (const entry of shown) set(entry, all.checked);
    updateSelection();
  });
  find("[data-table-clear]")?.addEventListener("click", () => {
    for (const entry of entries) set(entry, false);
    updateSelection();
    search?.focus();
    toast("Pilihan baris dihapus.", "info");
  });

  const exportName = container.dataset.exportName || "teman-belajar-data";
  find("[data-table-export]")?.addEventListener("click", () => {
    const exported = selected.size ? entries.filter((entry) => selected.has(entry.id)) : ordered;
    if (exported.length === 0) return toast("Tidak ada data untuk diekspor.", "warning");
    const lines = [headers, ...exported.map((entry) => entry.data)];
    const csv = lines.map((line) => line.map(csvCell).join(",")).join("\r\n");
    const objectURL = URL.createObjectURL(new Blob(["\uFEFF", csv], {type: "text/csv;charset=utf-8"}));
    const download = document.createElement("a");
    download.href = objectURL;
    download.download = `${exportName}.csv`;
    download.click();
    setTimeout(() => URL.revokeObjectURL(objectURL), 1000);
    toast(`${exported.length} baris berhasil diekspor ke CSV.`, "success");
  });

  find("[data-table-export-json]")?.addEventListener("click", () => {
    const exported = selected.size ? entries.filter((entry) => selected.has(entry.id)) : ordered;
    if (exported.length === 0) return toast("Tidak ada data untuk diekspor.", "warning");
    const rows = exported.map((entry) => {
      const obj = {};
      headers.forEach((h, i) => { obj[h || `kolom_${i + 1}`] = entry.data[i] ?? ""; });
      return obj;
    });
    const objectURL = URL.createObjectURL(new Blob([JSON.stringify(rows, null, 2)], {type: "application/json;charset=utf-8"}));
    const download = document.createElement("a");
    download.href = objectURL;
    download.download = `${exportName}.json`;
    download.click();
    setTimeout(() => URL.revokeObjectURL(objectURL), 1000);
    toast(`${exported.length} baris berhasil diekspor ke JSON.`, "success");
  });

  for (const shortcut of document.querySelectorAll("[data-quick-status]")) {
    shortcut.addEventListener("click", () => {
      if (!status) return;
      status.value = shortcut.dataset.quickStatus;
      status.dispatchEvent(new Event("change", {bubbles: true}));
      page = 1;
      render();
      toast(`Filter status: ${shortcut.dataset.quickStatus || "Semua"}`, "info");
    });
  }
  render();
}
