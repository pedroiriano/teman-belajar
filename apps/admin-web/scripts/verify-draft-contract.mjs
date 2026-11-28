import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

const read = (path) => readFile(new URL(`../${path}`, import.meta.url), "utf8");
const [hook, indexedDb, bff, status, newsWorkspace, announcementWorkspace, knowledgeWorkspace] = await Promise.all([
  read("src/components/drafts/use-auto-save-draft.ts"),
  read("src/components/drafts/indexed-db.ts"),
  read("src/lib/draft-bff.ts"),
  read("src/components/drafts/DraftStatus.tsx"),
  read("src/app/dashboard/news/page.tsx"),
  read("src/app/dashboard/announcements/page.tsx"),
  read("src/app/dashboard/knowledge/page.tsx"),
]);
assert.match(hook, /window\.setTimeout\([^]*3000/);
assert.match(hook, /handledImmediateRequest\.current = immediateRequest/);
assert.match(hook, /saveImmediately \? 0 : 3000/);
assert.match(hook, /expected_revision: serverRevision\.current/);
assert.match(hook, /\/api\/auth\/session/);
assert.match(hook, /DRAFT|current_draft|response\.status === 409/);
assert.match(hook, /initialDraftKey = useRef/);
assert.match(hook, /new URLSearchParams\(window\.location\.search\)/);
assert.match(hook, /Object\.entries\(value as Record<string, unknown>\)[^]*\.sort/);
assert.doesNotMatch(hook, /\[pathname, router, searchParams\]/);
assert.match(indexedDb, /actor_subject/);
assert.match(indexedDb, /actor_form/);
assert.doesNotMatch(indexedDb, /accessToken|refreshToken|Authorization/);
assert.match(bff, /getServerAccessToken/);
assert.match(bff, /allowedTopLevelFields/);
assert.match(bff, /maximumDraftRequestBytes/);
assert.match(status, /aria-live="polite"/);
assert.match(status, /tidak ada versi yang ditimpa otomatis/i);

for (const form of [newsWorkspace, announcementWorkspace, knowledgeWorkspace]) {
  assert.match(form, /STORAGE_KEY/);
  assert.match(form, /sessionStorage/);
  assert.match(form, /useUnsavedChangesGuard/);
}

console.log("Admin authoring draft contract verified.");
