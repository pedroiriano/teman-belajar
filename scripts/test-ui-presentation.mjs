import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
import ts from "../apps/admin-web/node_modules/typescript/lib/typescript.js";

const root = path.resolve(import.meta.dirname, "..");
for (const app of ["portal-web", "admin-web"]) {
  const css = fs.readFileSync(path.join(root, `apps/${app}/src/app/globals.css`), "utf8");
  assert(css.includes('[hidden]:not([hidden="until-found"]) { display: none !important; }'), `${app}: grid/flex must not override native hidden panels`);
}
const luminance = hex => {
  const channels = [1,3,5].map(index=>parseInt(hex.slice(index,index+2),16)/255).map(value=>value<=0.04045?value/12.92:((value+0.055)/1.055)**2.4);
  return channels.reduce((sum,value,index)=>sum+value*[0.2126,0.7152,0.0722][index],0);
};
const ratio = (a,b) => (Math.max(luminance(a),luminance(b))+0.05)/(Math.min(luminance(a),luminance(b))+0.05);
for(const [foreground,background] of [["#082f49","#38bdf8"],["#082f49","#0ea5e9"],["#ffffff","#0f766e"],["#0f766e","#ffffff"],["#047857","#ffffff"],["#475569","#f1f5f9"]]) assert(ratio(foreground,background)>=4.5, `normal text contrast: ${foreground}/${background}`);
const require = createRequire(path.join(root, "apps/admin-web/package.json"));
const cache = new Map();
function load(file) {
  if (cache.has(file)) return cache.get(file).exports;
  const module = { exports: {} }; cache.set(file, module);
  const compiled = ts.transpileModule(fs.readFileSync(file, "utf8"), { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022, jsx: ts.JsxEmit.ReactJSX, esModuleInterop: true } }).outputText;
  const localRequire = spec => {
    if (spec.startsWith("@/") || spec.startsWith(".")) {
      const target = spec.startsWith("@/") ? path.join(root, "apps/admin-web/src", spec.slice(2)) : path.resolve(path.dirname(file), spec);
      const resolved = [target, `${target}.ts`, `${target}.tsx`].find(candidate => fs.existsSync(candidate) && fs.statSync(candidate).isFile());
      if (resolved) return load(resolved);
    }
    return require(spec);
  };
  new Function("require", "exports", "module", compiled)(localRequire, module.exports, module);
  return module.exports;
}
const { compareTableValues, paginationRange } = load(path.join(root, "apps/admin-web/src/lib/table-presentation.ts"));
assert(compareTableValues("1.250", "900") > 0, "localized counts sort numerically");
assert(compareTableValues("9,5%", "10%") < 0, "fractional percentages sort numerically");
assert(compareTableValues("31/12/2025", "1/1/2026") < 0, "localized dates sort chronologically");
assert(compareTableValues("Materi 2", "Materi 10") < 0, "natural text order");
assert.deepEqual(paginationRange(99, 3, 25, 10), {current:3,pages:3,start:21,end:25,size:10});
assert.equal(paginationRange(NaN, 1, 0, 0).start, 0, "empty page does not say item 1");
assert.equal(paginationRange(2, 3, 25, 10).start, 11);
const { adminListQuery } = load(path.join(root, "apps/admin-web/src/lib/admin-list-query.ts"));
assert.equal(adminListQuery({page:2,pageSize:50}), "page=2&page_size=50");
assert.equal(adminListQuery({page:-1,pageSize:999}), "page=1&page_size=10");
const React = require("react");
const { renderToStaticMarkup } = require("react-dom/server");
const { AdminDataTable } = load(path.join(root, "apps/admin-web/src/components/admin-data-table.tsx"));
const rows = Array.from({length:23}, (_, i) => React.createElement("tr", {key:i}, React.createElement("td", null, `Materi ${i+1}`), React.createElement("td", null, String(i))));
const table = () => React.createElement(AdminDataTable, {title:"Data",itemCount:23,headers:["Materi","Jumlah"]}, rows);
const html = renderToStaticMarkup(table());
assert.equal((html.match(/<tr/g) ?? []).length, 11, "first page renders ten rows plus header");
assert(html.includes("Menampilkan 1–10 dari 23 data"));
assert(html.includes('data-label="Materi"'));
assert(html.includes("Urutkan berdasarkan Materi"));
const twice = renderToStaticMarkup(React.createElement(React.Fragment, null, table(), table()));
const ids = [...twice.matchAll(/\sid="([^"]+)"/g)].map(match=>match[1]);
assert.equal(new Set(ids).size, ids.length, "repeated table and page-size IDs are unique");
const external = renderToStaticMarkup(React.createElement(AdminDataTable, {title:"Server",itemCount:10,total:200,headers:["Nama","Jumlah"],page:1,pageSize:10,onPageChange:()=>{}},rows.slice(0,10)));
assert(/pengurutan berlaku pada data halaman ini/i.test(external), "partial sorting is not presented as global");
assert(external.includes("dari 200 data"), "server total is preserved");

const { handleTabKeyboard } = load(path.join(root, "packages/ui/tab-keyboard.ts"));
let focused = -1; let selected = -1; let prevented = false;
const tabs = [0,1,2].map(i=>({disabled:i===1,focus:()=>{focused=i;},click:()=>{selected=i;}}));
const event = key => ({key,currentTarget:{querySelectorAll:()=>tabs},target:tabs[0],preventDefault:()=>{prevented=true;}});
handleTabKeyboard(event("ArrowRight")); assert.equal(focused,2); assert.equal(selected,2); assert(prevented);
handleTabKeyboard(event("ArrowLeft")); assert.equal(selected,2, "keyboard wraps past disabled tabs");
prevented=false; handleTabKeyboard(event("Tab")); assert(!prevented, "normal Tab retains browser navigation");
console.log("PASS: sorting, pagination bounds/SSR/count/mobile labels/unique IDs/server totals, tab keyboard contracts");
