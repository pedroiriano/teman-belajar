import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import vm from "node:vm";
const require = createRequire(import.meta.url);
const ts = require("typescript");
const id = "11111111-1111-4111-8111-111111111111";
let session, enabled, liveRoles, permissions, requests;
function reset(role = "Portal Administrator") {
  session = { actorId: id, roles: [role] }; enabled = true; liveRoles = [role]; permissions = ["read", "edit", "create"]; requests = [];
}
function load(relative, dependencies) {
  const source = readFileSync(new URL(relative, import.meta.url), "utf8");
  const output = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022, jsx: ts.JsxEmit.ReactJSX } }).outputText;
  const compiledModule = { exports: {} };
  const mocks = {
    "server-only": {}, "next-auth/next": { getServerSession: async () => session }, "@/lib/auth": { authOptions: {} },
    "@/lib/server-auth": { getServerAccessToken: async () => "test-token" },
    "next/server": { NextResponse: { json: (body, init) => Response.json(body, init) } },
    "@/lib/keycloak-admin": { kcAdminFetch: async path => { requests.push(path); return Response.json(path.endsWith("composite") ? liveRoles.map(name => ({ name })) : { enabled }); } },
    ...dependencies,
  };
  vm.runInNewContext(output, { module: compiledModule, exports: compiledModule.exports, require: key => { if (!(key in mocks)) throw Error(`Unexpected import ${key}`); return mocks[key]; }, process: { env: { NEXTAUTH_URL: "http://localhost:3101" } }, URL, Response, AbortSignal, TextDecoder, console, fetch: async () => Response.json([{ name: "Portal Administrator", is_system: true, permissions: { users: permissions } }]) });
  return compiledModule.exports;
}
const account = load("../src/lib/account-management.ts");
reset(); session = null; await assert.rejects(account.requireAccountAdministrator(), error => error.status === 401); assert.equal(requests.length, 0);
reset("Content Editor"); await assert.rejects(account.requireAccountAdministrator(), error => error.status === 403); assert.equal(requests.length, 0);
reset(); enabled = false; await assert.rejects(account.requireAccountAdministrator(), error => error.status === 403);
reset(); liveRoles = ["Learner"]; await assert.rejects(account.requireAccountAdministrator(), error => error.status === 403);
reset(); permissions = ["read"]; await account.requireAccountAdministrator("read"); await assert.rejects(account.requireAccountAdministrator("edit"), error => error.status === 403);
reset("Super Administrator"); permissions = []; await account.requireAccountAdministrator("edit");
assert.throws(() => account.accountUserId("../users"), error => error.status === 422);
assert.throws(() => account.assertAccountRequestOrigin(new Request("http://localhost:3101/api/bff/users", { headers: { origin: "https://attacker.example" } })), error => error.status === 403);
account.assertAccountRequestOrigin(new Request("http://admin:3000/api/bff/users", { headers: { origin: "http://localhost:3101" } }));
const validBody = await account.readAccountJSON(new Request("http://localhost:3101/", {method:"POST",body:'{"enabled":true}'})); assert.equal(validBody.enabled,true);
await assert.rejects(account.readAccountJSON(new Request("http://localhost:3101/",{method:"POST",body:"bad-json"})), error => error.name === "SyntaxError");
await assert.rejects(account.readAccountJSON(new Request("http://localhost:3101/",{method:"POST",body:"x".repeat(32769)})), error => error.status === 413);
const bff = load("../src/app/api/bff/users/route.ts", { "@/lib/account-management": account });
reset(); session = null; assert.equal((await bff.GET(new Request("http://localhost:3101/api/bff/users"))).status, 401);
reset("Reviewer"); assert.equal((await bff.GET(new Request("http://localhost:3101/api/bff/users"))).status, 403);
for (const app of ["admin-web", "portal-web"]) {
  let props, call;
  const ui = load(`../../${app}/src/components/account-security-actions.tsx`, {
    react: { useState: initial => [initial, () => {}] },
    "react/jsx-runtime": { jsx: (type, input) => ({ type, props: input }), jsxs: (type, input) => ({ type, props: input }) },
    "next-auth/react": { signIn: async (...args) => { call = args; } },
  });
  props = ui.AccountSecurityActions({ consoleUrl: "https://sso.example/account" });
  function buttons(node) { if (!node || typeof node !== "object") return []; return [...(node.type === "button" ? [node] : []), ...[].concat(node.props?.children || []).flatMap(buttons)]; }
  const actions = buttons(props); assert.equal(actions.length, 2);
  for (const [i, action] of ["UPDATE_PROFILE", "UPDATE_PASSWORD"].entries()) {
    actions[i].props.onClick(); await new Promise(resolve => setImmediate(resolve));
    assert.equal(call[0], "keycloak"); assert.equal(call[2].kc_action, action); assert.equal(call[2].max_age, "0");
    assert.ok(call[1].callbackUrl.startsWith("/") && !call[1].callbackUrl.startsWith("//"));
  }
}
console.log("PASS: live authorization, revoked/disabled/anonymous denial, policy restrictions, origin guard, BFF responses and both SSO actions.");
