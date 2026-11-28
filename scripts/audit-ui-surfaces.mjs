import fs from "node:fs";
import path from "node:path";
import ts from "../apps/admin-web/node_modules/typescript/lib/typescript.js";

const roots = ["apps/portal-web/src", "apps/admin-web/src"];
const rows = [];
function walk(dir) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const file = path.join(dir, entry.name);
    if (entry.isDirectory()) walk(file);
    else if (entry.name.endsWith(".tsx")) {
      const source = fs.readFileSync(file, "utf8");
      const tree = ts.createSourceFile(file, source, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX);
      const surfaces = [];
      function visit(node) {
        if (ts.isJsxOpeningElement(node) || ts.isJsxSelfClosingElement(node)) {
          const name = node.tagName.getText(tree);
          const props = node.attributes.properties.filter(ts.isJsxAttribute).map(p => p.name.getText(tree));
          if (["AdminDataTable", "table", "details"].includes(name) || node.attributes.getText(tree).includes('role="tablist"')) {
            surfaces.push({ name, line: tree.getLineAndCharacterOfPosition(node.pos).line + 1, props });
          }
        }
        ts.forEachChild(node, visit);
      }
      visit(tree);
      if (entry.name === "page.tsx" || surfaces.length) rows.push({file: file.replaceAll("\\", "/"), surfaces, pagination: /Pagination|PagedCards|page_size|pageSize/.test(source), sort: /onSortChange|sortDirection|sort_order|sortKey|selectedSort|aria-sort/.test(source)});
    }
  }
}
roots.forEach(walk);
if (process.argv.includes("--json")) console.log(JSON.stringify(rows, null, 2));
else for (const row of rows.filter(r => r.surfaces.some(s => s.name === "AdminDataTable" || s.name === "table"))) {
  console.log(`${row.file.replace(/^apps\//, "")}: ${row.surfaces.filter(s => ["AdminDataTable", "table"].includes(s.name)).map(s => `${s.name}@${s.line}[sort=${s.props.includes("onSortChange")},page=${s.props.includes("onPageChange") || s.props.includes("paginationSlot")},size=${s.props.includes("onPageSizeChange")}]`).join(" ")}; pagination=${row.pagination}; sort=${row.sort}`);
}
