import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

const read = (path) => readFile(new URL(`../${path}`, import.meta.url), "utf8");
const [actions, manager, selector, workspace, shell] = await Promise.all([
  read("src/app/actions/knowledge.ts"),
  read("src/components/knowledge/KnowledgeHierarchyManager.tsx"),
  read("src/components/knowledge/KnowledgeNodeSelect.tsx"),
  read("src/app/dashboard/knowledge/page.tsx"),
  read("src/components/admin-shell.tsx"),
]);

for (const operation of ["createKnowledgeNodeAction", "updateKnowledgeNodeAction", "moveKnowledgeNodeAction", "reorderKnowledgeNodesAction", "archiveKnowledgeNodeAction", "assignKnowledgeArticleNodeAction"]) assert.match(actions, new RegExp(operation));
assert.match(manager, /role=\{nested \? "group" : "tree"\}/);
assert.match(manager, /readOnly=\{readOnly\}\s+nested\s+\/>/);
assert.match(manager, /data-cuba-component="knowledge-hierarchy"/);
assert.match(manager, /confirmArchiveNode/);
assert.match(manager, /const readOnly = !canWrite/);
assert.match(selector, /getKnowledgeHierarchyAction\(false\)/);
assert.match(workspace, /primary_node_id/);
assert.match(workspace, /CubaSelect2/);
assert.match(shell, /\/dashboard\/knowledge-hierarchy/);
console.log("Admin Knowledge hierarchy contract PASS");
