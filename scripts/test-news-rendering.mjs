import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
import ts from "../apps/admin-web/node_modules/typescript/lib/typescript.js";

const root = path.resolve(import.meta.dirname, "..");
function application(name) {
  const base = path.join(root, "apps", name);
  const require = createRequire(path.join(base, "package.json"));
  const cache = new Map();
  function load(file) {
    if (cache.has(file)) return cache.get(file).exports;
    const module = { exports: {} }; cache.set(file, module);
    const source = ts.transpileModule(fs.readFileSync(file, "utf8"), { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022, jsx: ts.JsxEmit.ReactJSX, esModuleInterop: true } }).outputText;
    const resolve = name => {
      if (name.startsWith("@/")) {
        const target = path.join(base, "src", name.slice(2));
        const file = [target, `${target}.ts`, `${target}.tsx`].find(file => fs.existsSync(file));
        return load(file);
      }
      return require(name);
    };
    new Function("require", "exports", "module", source)(resolve, module.exports, module);
    return module.exports;
  }
  const React = require("react");
  const { renderToStaticMarkup } = require("react-dom/server");
  return { load: file => load(path.join(base, "src", file)), render: (Component, content) => renderToStaticMarkup(React.createElement(Component, { content })) };
}

const id = "4813a236-694b-43a6-8798-3de3ac897ec7";
const publicUrl = `/api/v1/media/${id}/content`;
const markdown = `## Berita\n\n**Tebal** dan *miring*\n\n![Alt \\[teks\\] dengan_garis](${publicUrl})\n\n[Dokumen PDF](${publicUrl})\n\n\x60\x60\x60\n## Bukan heading\n\x60\x60\x60\n\n### Penutup`;
const admin = application("admin-web");
const { mediaPreviewURL, mediaUsagesFromMarkdown } = admin.load("components/media/insertion.ts");
assert.equal(mediaPreviewURL(publicUrl), `/api/bff/media/${id}/content`);
assert.equal(mediaPreviewURL("javascript:alert(1)"), "#");
assert.equal(mediaPreviewURL("//example.com/image.png"), "#");
assert.equal(mediaPreviewURL("https://example.com/image.png"), "https://example.com/image.png");
assert.equal(mediaUsagesFromMarkdown(markdown).length, 2, "image and attachment retain distinct usage roles");
const adminHTML = admin.render(admin.load("components/editor/admin-markdown-renderer.tsx").AdminMarkdownRenderer, markdown);
assert(adminHTML.includes(`/api/bff/media/${id}/content`), "draft preview uses authenticated media delivery");
assert(adminHTML.includes('alt="Alt [teks] dengan_garis"'), "escaped alt labels remain readable");
assert.equal((adminHTML.match(/<img /g) || []).length, 1, "PDF remains a link");
const portal = application("portal-web");
const { MarkdownRenderer, extractMarkdownHeadings } = portal.load("components/markdown-renderer.tsx");
const html = portal.render(MarkdownRenderer, markdown);
assert(html.includes(`src="${publicUrl}"`), "published content keeps the public media URL");
assert(!html.includes("/api/bff/media/"));
assert(html.includes("<strong>") && html.includes("<em>") && html.includes("<pre "), "editor formatting survives public rendering");
assert(html.includes("Dokumen PDF</a>"));
const headings = extractMarkdownHeadings(markdown);
assert.deepEqual(headings.map(item => item.text), ["Berita", "Penutup"], "code fence headings stay out of the contents list");
for (const heading of headings) assert(html.includes(`id="${heading.id}"`), "heading navigation targets the rendered ID");
console.log("PASS: news Markdown, media preview routing, URL safety, PDF and heading regression checks.");
