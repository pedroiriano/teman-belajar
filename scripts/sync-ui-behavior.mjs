import fs from "node:fs";
import path from "node:path";
const root = path.resolve(import.meta.dirname, "..");
const canonical = fs.readFileSync(path.join(root, "packages/ui/tab-keyboard.ts"), "utf8");
const expected = "// Generated from packages/ui/tab-keyboard.ts by scripts/sync-ui-behavior.mjs.\n" + canonical;
for (const app of ["portal-web", "admin-web"]) {
  const output = path.join(root, "apps", app, "src/lib/tab-keyboard.ts");
  if (process.argv.includes("--check")) {
    if (fs.readFileSync(output, "utf8") !== expected) throw new Error(`${app}: tab keyboard adapter is stale`);
  } else fs.writeFileSync(output, expected);
}
console.log("PASS: shared tab behavior packaged for both isolated frontend build contexts");
