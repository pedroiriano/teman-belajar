import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
const root = path.resolve(import.meta.dirname, "..");
const require = createRequire(path.join(root, "apps/portal-web/package.json"));
const ts = require("typescript");
const cache = new Map();
function load(file) {
  if (cache.has(file)) return cache.get(file).exports;
  const source = fs.readFileSync(path.join(root, file), "utf8");
  const result = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022, jsx: ts.JsxEmit.ReactJSX, esModuleInterop: true } });
  const module = { exports: {} }; cache.set(file, module);
  const resolve = name => {
    if (!name.startsWith("@/") && !name.startsWith(".")) return require(name);
    const base = name.startsWith("@/") ? `apps/portal-web/src/${name.slice(2)}` : path.join(path.dirname(file), name);
    const target = [base, `${base}.ts`, `${base}.tsx`, `${base}/index.tsx`].find(candidate => fs.existsSync(path.join(root, candidate)) && fs.statSync(path.join(root, candidate)).isFile());
    if (!target) throw Error(`Cannot resolve ${name}`);
    return load(target);
  };
  new Function("exports", "module", "require", result.outputText)(module.exports, module, resolve);
  return module.exports;
}
const { courseProgress, courseState, learningDate, collectionSummary, moodleCollectionUrl, certificateJourney } = load("apps/portal-web/src/lib/learning/collection.ts");
const course = { id: 1, full_name: "Audit Infrastruktur dan Aplikasi SPBE", short_name: "SPBE", completed: false, progress: 100, last_access: 1791849600 };
assert.equal(courseState(course), "in_progress");
assert.match(certificateJourney({ ...course, completion_status: "unavailable" }).title, /Kriteria kelulusan/);
assert.match(certificateJourney({ ...course, completion_status: "incomplete" }).title, /belum selesai/);
assert.match(certificateJourney({ ...course, completed: true }).title, /Lulus di Moodle/);
assert.match(certificateJourney(course).detail, /100% tidak menggantikan nilai lulus/);
assert.equal(courseState({ ...course, progress: 0 }), "not_started");
assert.equal(courseState({ ...course, progress: undefined }), "unknown");
assert.equal(courseProgress({ ...course, progress: NaN }), null);
assert.equal(courseProgress({ ...course, progress: 900 }), 100);
assert.equal(courseProgress({ ...course, completed: true, progress: 40 }), 100);
assert.match(learningDate(course.last_access), /2026/);
assert.equal(learningDate(0), "Belum tercatat");
assert.equal(collectionSummary([course, { ...course, progress: undefined }]).average, null);
assert.deepEqual(collectionSummary([course, { ...course, completed: true }, { ...course, progress: 0 }]), { completed: 1, in_progress: 1, not_started: 1, unknown: 0, average: 67 });
assert.equal(moodleCollectionUrl("javascript:alert(1)", "https://moodle.test"), null);
assert.equal(moodleCollectionUrl("https://evil.test/cert.pdf", "https://moodle.test"), null);
assert.equal(moodleCollectionUrl("https://moodle.test/cert.pdf", "https://moodle.test"), "https://moodle.test/cert.pdf");
const React = require("react");
const { renderToStaticMarkup } = require("react-dom/server");
const { CourseList } = load("apps/portal-web/src/components/learning/course-list.tsx");
const html = renderToStaticMarkup(React.createElement(CourseList, { courses: [course], continueCourse: course, moodleBaseUrl: "https://moodle.test" }));
assert.match(html, /Moodle belum menyatakan kursus selesai/);
assert.match(html, /lg:grid-cols-\[minmax\(0,1fr\)_auto\]/);
assert.doesNotMatch(html, /portal-course-card[^\"]*sm:flex-row/);
assert.match(html, /id="my-courses"/);
assert.match(html, /target="_blank" rel="noopener noreferrer"/);
const { LearnerAnalyticsCard } = load("apps/portal-web/src/components/learning/learner-analytics-card.tsx");
const summary = renderToStaticMarkup(React.createElement(LearnerAnalyticsCard, { courses: [course] }));
assert.doesNotMatch(summary, /Streak Aktif|Jam Belajar|5 Hari/);
assert.match(summary, /Aktivitas Terakhir/);
// Expired-cookie behavior: the BFF must use the canonical server token helper.
let usableToken = "fresh-test-token";
cache.set("apps/portal-web/src/lib/server-auth.ts", { exports: { getBackendAccessToken: async () => usableToken } });
const { proxyLearningRequest } = load("apps/portal-web/src/lib/learning/proxy.ts");
const { NextRequest } = require("next/server");
const originalFetch = globalThis.fetch;
const originalApi = process.env.PORTAL_API_INTERNAL_URL;
process.env.PORTAL_API_INTERNAL_URL = "http://api.test";
let calls = 0;
globalThis.fetch = async (url, init) => {
  calls++;
  assert.equal(url, "http://api.test/api/v1/learning/me/courses/28/grades");
  assert.equal(init.headers.Authorization, "Bearer fresh-test-token");
  assert.equal(init.cache, "no-store");
  assert.ok(init.signal);
  return Response.json({ data: [{ grade: 0 }] });
};
try {
  const request = new NextRequest("http://localhost:3100/api/learning/me/courses/28/grades");
  const response = await proxyLearningRequest(request, "28", "grades");
  assert.equal(response.status, 200);
  assert.equal((await response.json()).data[0].grade, 0);
  assert.equal(response.headers.get("Cache-Control"), "no-store");
  usableToken = null;
  assert.equal((await proxyLearningRequest(request, "28", "grades")).status, 401);
  assert.equal((await proxyLearningRequest(request, "28oops", "grades")).status, 400);
  assert.equal(calls, 1);
} finally {
  globalThis.fetch = originalFetch;
  if (originalApi === undefined) delete process.env.PORTAL_API_INTERNAL_URL;
  else process.env.PORTAL_API_INTERNAL_URL = originalApi;
}
const originalPublicUrl = process.env.NEXTAUTH_URL;
process.env.NEXTAUTH_URL = "http://localhost:3100";
process.env.PORTAL_API_INTERNAL_URL = "http://api.test";
usableToken = "fresh-test-token";
const { proxyEngagementRequest, engagementTargetPath } = load("apps/portal-web/src/lib/engagement/proxy.ts");
const importedId = "77770001-0000-0000-0000-000000000003";
assert.equal(engagementTargetPath("microlearning", importedId), `microlearning/${importedId}`);
assert.equal(engagementTargetPath("microlearning", "77770001-0000-0000-0000-000000000003/../other"), null);
assert.equal(engagementTargetPath("users", importedId), null);
let mutations = 0;
globalThis.fetch = async (_url, init) => {
  mutations++;
  assert.equal(init.method, "PUT");
  assert.equal(init.headers.Authorization, "Bearer fresh-test-token");
  return Response.json({ bookmarked: true });
};
try {
  const sameOrigin = new NextRequest("http://localhost:3000/api/engagement/bookmarks/knowledge/test", { method: "PUT", headers: { origin: "http://localhost:3100", host: "localhost:3000", "x-forwarded-host": "localhost:3000", "sec-fetch-site": "same-origin" } });
  assert.equal((await proxyEngagementRequest(sameOrigin, "/api/v1/me/bookmarks/knowledge/test", { method: "PUT" })).status, 200);
  const crossOrigin = new NextRequest("http://localhost:3000/api/engagement/bookmarks/knowledge/test", { method: "PUT", headers: { origin: "https://evil.test", "sec-fetch-site": "cross-site" } });
  assert.equal((await proxyEngagementRequest(crossOrigin, "/api/v1/me/bookmarks/knowledge/test", { method: "PUT" })).status, 403);
  const spoofedForwardedHost = new NextRequest("http://localhost:3000/api/engagement/bookmarks/knowledge/test", { method: "PUT", headers: { origin: "https://evil.test", "x-forwarded-host": "evil.test" } });
  assert.equal((await proxyEngagementRequest(spoofedForwardedHost, "/api/v1/me/bookmarks/knowledge/test", { method: "PUT" })).status, 403);
  assert.equal(mutations, 1);
} finally {
  globalThis.fetch = originalFetch;
  if (originalPublicUrl === undefined) delete process.env.NEXTAUTH_URL; else process.env.NEXTAUTH_URL = originalPublicUrl;
  if (originalApi === undefined) delete process.env.PORTAL_API_INTERNAL_URL; else process.env.PORTAL_API_INTERNAL_URL = originalApi;
}
console.log("My Learning + token refresh consumer + canonical-origin CSRF regressions: PASS");
const { PUT: putProgress } = load("apps/portal-web/src/app/api/microlearning/[id]/progress/route.ts");
usableToken = "fresh-test-token";
process.env.PORTAL_API_INTERNAL_URL = "http://api.test";
let progressCalls = 0;
globalThis.fetch = async (url, init) => {
  progressCalls++;
  assert.equal(url, `http://api.test/api/v1/me/microlearning/${importedId}/progress`);
  assert.deepEqual(JSON.parse(init.body), { progress_percent: 25, position_seconds: 0 });
  return Response.json({ progress_percent: 25, position_seconds: 0 });
};
try {
  const request = new NextRequest(`http://localhost:3100/api/microlearning/${importedId}/progress`, { method: "PUT", headers: { origin: "http://localhost:3100", host: "localhost:3100", "sec-fetch-site": "same-origin", "content-type": "application/json" }, body: JSON.stringify({ progress_percent: 25, position_seconds: 0 }) });
  assert.equal((await putProgress(request, { params: Promise.resolve({ id: importedId }) })).status, 200);
  assert.equal(progressCalls, 1);
} finally {
  globalThis.fetch = originalFetch;
  if (originalApi === undefined) delete process.env.PORTAL_API_INTERNAL_URL; else process.env.PORTAL_API_INTERNAL_URL = originalApi;
}
const bookmarkRoute = load("apps/portal-web/src/app/api/engagement/bookmarks/[targetType]/[targetId]/route.ts");
process.env.PORTAL_API_INTERNAL_URL = "http://api.test";
process.env.NEXTAUTH_URL = "http://localhost:3100";
const bookmarkMethods = [];
globalThis.fetch = async (url, init) => {
  assert.equal(url, `http://api.test/api/v1/me/bookmarks/microlearning/${importedId}`);
  bookmarkMethods.push(init.method);
  return init.method === "DELETE" ? new Response(null, { status: 204 }) : Response.json({ bookmarked: true });
};
try {
  const context = { params: Promise.resolve({ targetType: "microlearning", targetId: importedId }) };
  for (const method of ["PUT", "DELETE"]) {
    const request = new NextRequest(`http://localhost:3100/api/engagement/bookmarks/microlearning/${importedId}`, { method, headers: { origin: "http://localhost:3100", "sec-fetch-site": "same-origin" } });
    assert.equal((await bookmarkRoute[method](request, context)).status, method === "PUT" ? 200 : 204);
  }
  assert.deepEqual(bookmarkMethods, ["PUT", "DELETE"]);
} finally {
  globalThis.fetch = originalFetch;
  if (originalApi === undefined) delete process.env.PORTAL_API_INTERNAL_URL; else process.env.PORTAL_API_INTERNAL_URL = originalApi;
  if (originalPublicUrl === undefined) delete process.env.NEXTAUTH_URL; else process.env.NEXTAUTH_URL = originalPublicUrl;
}
console.log("Imported content ID regression for bookmarks and progress: PASS (mocked, no learner data changed)");

const { verifyCertificate: verifyIssuedCertificate } = load("apps/portal-web/src/lib/certificates.ts");
const certificateFetch = globalThis.fetch;
try {
  globalThis.fetch = async () => Response.json({ detail: "Moodle unavailable" }, { status: 503 });
  assert.equal((await verifyIssuedCertificate("ActualCode")).unavailable, true);
  globalThis.fetch = async () => Response.json({ message: "Private or unknown" }, { status: 404 });
  const invalid = await verifyIssuedCertificate("ActualCode");
  assert.equal(invalid.valid, false);
  assert.notEqual(invalid.unavailable, true);
} finally { globalThis.fetch = certificateFetch; }
console.log("Certificate outage is distinct from invalid/private: PASS");
