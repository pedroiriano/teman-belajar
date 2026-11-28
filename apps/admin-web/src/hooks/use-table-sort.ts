"use client";
import { useMemo, useState } from "react";

export function useTableSort<T>(rows: T[], initialKey: keyof T, onReset: () => void) {
  const [sortKey, setSortKey] = useState<string>(String(initialKey));
  const [sortDirection, setDirection] = useState<"asc" | "desc">("desc");
  const sortedRows = useMemo(() => [...rows].sort((a, b) => {
    const left = a[sortKey as keyof T]; const right = b[sortKey as keyof T];
    const comparison = typeof left === "number" && typeof right === "number" ? left - right : String(left ?? "").localeCompare(String(right ?? ""), "id", { numeric: true });
    return comparison * (sortDirection === "asc" ? 1 : -1);
  }), [rows, sortKey, sortDirection]);
  return { sortedRows, sortKey, sortDirection, onSortChange: (key: string) => { setDirection(sortKey === key && sortDirection === "asc" ? "desc" : "asc"); setSortKey(key); onReset(); } };
}
