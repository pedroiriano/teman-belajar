export type AdminListPage = { page?: number; pageSize?: number };
export type AdminListPagination = { page: number; page_size: number; total: number; total_pages: number };
export function adminListQuery(input: AdminListPage = {}) {
  const page = Number.isFinite(input.page) ? Math.max(1, Math.floor(input.page!)) : 1;
  const size = [10,20,50].includes(input.pageSize ?? 10) ? input.pageSize ?? 10 : 10;
  const params = new URLSearchParams();
  params.set("page", String(page)); params.set("page_size", String(size));
  return params.toString();
}
