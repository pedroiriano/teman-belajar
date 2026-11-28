import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
const root = path.resolve(import.meta.dirname, "..");
const require = createRequire(path.join(root, "apps/portal-web/package.json"));
const ts = require("typescript");
function load(file) {
  const source = fs.readFileSync(path.join(root, file), "utf8");
  const result = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 } });
  const module = { exports: {} };
  new Function("exports", "module", result.outputText)(module.exports, module);
  return module.exports;
}
const { microlearningVideoSource: video } = load("apps/portal-web/src/lib/microlearning-video.ts");
assert.equal(video("javascript:alert(1)"), null);
assert.equal(video("https://user:secret@example.test/a.mp4"), null);
assert.equal(video("https://www.youtube.com/watch?v=dQw4w9WgXcQ", 13).url, "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?start=13");
assert.equal(video("https://youtu.be/dQw4w9WgXcQ").kind, "embed");
assert.equal(video("https://vimeo.com/123456").kind, "embed");
assert.equal(video("https://www.youtube.com/watch?v=invalid"), null);
assert.equal(video("https://example.test/video.mp4").kind, "file");
const { allowedLearningPathUrl: allowed } = load("apps/portal-web/src/lib/learning-path-url.ts");
assert.equal(allowed("//evil.test/path"), false);
assert.equal(allowed("/microlearning/react?from_path=jalur"), true);
assert.equal(allowed("https://moodle.test/course/view.php?id=7", "https://moodle.test"), true);
assert.equal(allowed("https://evil.test/course/view.php", "https://moodle.test"), false);
assert.equal(allowed("https://user:pass@moodle.test/a", "https://moodle.test"), false);
const { learningPathStepsError: error, removeLearningPathStep: remove } = load("apps/admin-web/src/lib/learning-path-composer.ts");
const items = [{ key: "first", required: true, prerequisite_keys: [] }, { key: "second", required: true, prerequisite_keys: ["first"] }];
assert.equal(error(items), null);
assert.equal(error([...items].reverse()), null);
assert.ok(error(items.map(item => ({ ...item, required: false }))));
assert.ok(error([{ ...items[0], prerequisite_keys: ["second"] }, items[1]]));
assert.ok(error([{ ...items[0], required: false }, items[1]]));
assert.deepEqual(remove(items, "first")[0].prerequisite_keys, []);
console.log("Learning flow behavior: PASS");

