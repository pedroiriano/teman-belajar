const collator = new Intl.Collator("id", { numeric: true, sensitivity: "base" });

export function compareTableValues(left: string | number, right: string | number): number {
  const number = (value: string | number) => {
    if (typeof value === "number") return Number.isFinite(value) ? value : null;
    const text = value.trim().replace(/%$/, "");
    if (/^-?\d{1,3}(?:\.\d{3})+(?:,\d+)?$/.test(text)) return Number(text.replaceAll(".", "").replace(",", "."));
    if (/^-?\d+(?:,\d+)?$/.test(text)) return Number(text.replace(",", "."));
    return /^-?\d+(?:\.\d+)?$/.test(text) ? Number(text) : null;
  };
  const a = number(left); const b = number(right);
  if (a !== null && b !== null) return a - b;
  const date = (value: string) => {
    const match = value.trim().match(/^(\d{1,2})\/(\d{1,2})\/(\d{4})$/);
    return match ? `${match[3]}-${match[2].padStart(2, "0")}-${match[1].padStart(2, "0")}` : value;
  };
  return collator.compare(date(String(left)), date(String(right)));
}

export function paginationRange(page: number, pages: number, total: number, size: number) {
  const safeSize = Number.isFinite(size) && size > 0 ? Math.floor(size) : 10;
  const safeTotal = Number.isFinite(total) ? Math.max(0, Math.floor(total)) : 0;
  const safePages = Math.max(1, Number.isFinite(pages) ? Math.floor(pages) : Math.ceil(safeTotal / safeSize));
  const current = Math.min(Math.max(1, Number.isFinite(page) ? Math.floor(page) : 1), safePages);
  return { current, pages: safePages, start: safeTotal ? (current - 1) * safeSize + 1 : 0, end: Math.min(current * safeSize, safeTotal), size: safeSize };
}
