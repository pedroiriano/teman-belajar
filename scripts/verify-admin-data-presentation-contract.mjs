import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");
const failures = [];
const tablePages = ["news", "announcements", "knowledge", "media"];

for (const page of tablePages) {
  const source = read(`apps/admin-web/src/app/dashboard/${page}/page.tsx`);
  if (!source.includes("AdminDataTable")) failures.push(`${page}: AdminDataTable tidak digunakan`);
  if (page === "media") {
    if (!source.includes("AdminPagination")) failures.push(`${page}: pagination server-side tidak digunakan`);
    if (!source.includes("page_size")) failures.push(`${page}: page_size tidak diteruskan`);
  } else {
    for (const marker of ["{page, pageSize}", "res.pagination", "total={serverTotal}", "onPageChange={setPage}", "onPageSizeChange", 'sortScope="page"']) {
      if (!source.includes(marker) && !(marker === "res.pagination" && source.includes("knowRes.pagination"))) failures.push(`${page}: kontrak ${marker} tidak ditemukan`);
    }
  }
}

const faq = read("apps/admin-web/src/app/dashboard/faqs/page.tsx");
if (!faq.includes("AdminDataTable") || !faq.includes("onPageChange={setPage}") || !faq.includes("pageSize={pagination.page_size}")) failures.push("FAQ: pagination server-side melalui tabel bersama tidak digunakan");
const taxonomy = read("apps/admin-web/src/app/dashboard/taxonomy/page.tsx");
if (!taxonomy.includes("AdminDataTable") || !taxonomy.includes("onPageChange={setPage}") || !taxonomy.includes("onPageSizeChange")) failures.push("Taksonomi: pagination reusable melalui tabel bersama tidak digunakan");
const cms = read("apps/admin-web/src/app/actions/cms.ts");
if (!cms.includes("admin/news?${adminListQuery(page)}") || !cms.includes("admin/announcements?${adminListQuery(page)}")) failures.push("CMS: pagination API tidak diteruskan");
const knowledgeAction = read("apps/admin-web/src/app/actions/knowledge.ts");
if (!knowledgeAction.includes("page_size") || !knowledgeAction.includes("admin/knowledge?${query}")) failures.push("Knowledge: pagination API tidak diteruskan");
for (const page of ["users", "statistics"]) {
  const source = read(`apps/admin-web/src/app/dashboard/${page}/page.tsx`);
  if (!source.includes("AdminDataTable")) failures.push(`${page}: AdminDataTable tidak digunakan`);
}
const component = read("apps/admin-web/src/components/admin-pagination.tsx");
for (const phrase of ["Sebelumnya", "Berikutnya", "Menampilkan", "Data per halaman", "aria-current"]) {
  if (!component.includes(phrase)) failures.push(`AdminPagination: ${phrase} tidak ditemukan`);
}
if (failures.length) { console.error(failures.join("\n")); process.exit(1); }
console.log("Kontrak Data Tables dan pagination Admin lulus.");
