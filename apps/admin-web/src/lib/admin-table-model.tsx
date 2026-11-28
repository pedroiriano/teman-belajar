import { Children, Fragment, isValidElement, type ReactElement, type ReactNode } from "react";

export type TableCellProps = { children?: ReactNode; colSpan?: number; "data-label"?: string; "data-sort-value"?: string | number; dateTime?: string; checked?: boolean; disabled?: boolean; type?: string; };
export type TableRowProps = TableCellProps & { "data-row-id"?: string };
export type TableGroup = { id: string; row: ReactElement<TableRowProps>; details: ReactElement<TableRowProps>[] };

export function tableText(node: ReactNode): string {
  if (typeof node === "string" || typeof node === "number") return String(node);
  if (isValidElement<TableCellProps>(node)) {
    if (node.type === "input" && node.props.type === "checkbox") return node.props.checked ? "Ya" : "Tidak";
    return String(node.props["data-sort-value"] ?? node.props.dateTime ?? tableText(node.props.children));
  }
  return Children.toArray(node).map(tableText).join(" ").trim();
}
export function tableCells(row: ReactElement<TableRowProps>) { return Children.toArray(row.props.children); }
export function tableValue(row: ReactElement<TableRowProps>, index: number): string | number {
  const cell = tableCells(row)[index];
  return isValidElement<TableCellProps>(cell) ? cell.props["data-sort-value"] ?? cell.props.dateTime ?? tableText(cell) : tableText(cell);
}
export function tableGroups(children: ReactNode): TableGroup[] {
  const groups: TableGroup[] = [];
  function visit(nodes: ReactNode, inherited = "") {
    Children.forEach(nodes, (node, index) => {
      if (!isValidElement<TableRowProps>(node)) return;
      const id = String(node.props["data-row-id"] ?? node.key ?? (inherited ? index === 0 ? inherited : `${inherited}:${index}` : index));
      if (node.type === Fragment) { visit(node.props.children, id); return; }
      if (node.type !== "tr") return;
      const spanning = tableCells(node).some(cell => isValidElement<TableCellProps>(cell) && (cell.props.colSpan ?? 1) > 1);
      if (spanning) { groups.at(-1)?.details.push(node); return; }
      groups.push({ id, row: node, details: [] });
    });
  }
  visit(children);
  return groups;
}
export function rowCheckbox(node: ReactNode): ReactElement<TableCellProps> | undefined {
  if (node == null || typeof node !== "object") return undefined;
  if (isValidElement<TableCellProps>(node)) {
    if (node.type === "input" && node.props.type === "checkbox") return node;
    return rowCheckbox(node.props.children);
  }
  for (const child of Children.toArray(node)) { const found = rowCheckbox(child); if (found) return found; }
}
export function updatePageSelection<T extends string | number>(previous: ReadonlySet<T>, ids: readonly T[], checked: boolean) {
  const next = new Set(previous);
  for (const id of ids) { if (checked) next.add(id); else next.delete(id); }
  return next;
}
export function tableCsv(headers: string[], rows: (string | number)[][]) {
  const quote = (value: string | number) => {
    const text = String(value);
    const safe = typeof value === "number" ? text : /^[\s]*[=+\-@]|^[\t\r]/.test(text) ? `'${text}` : text;
    return `"${safe.replaceAll('"', '""')}"`;
  };
  return "\uFEFF" + [headers, ...rows].map(row => row.map(quote).join(",")).join("\r\n");
}
