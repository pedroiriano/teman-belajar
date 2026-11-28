import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';
import ts from 'typescript';
const source = fs.readFileSync(new URL('../src/lib/navigation.ts', import.meta.url), 'utf8');
const testModule = { exports: {} };
vm.runInNewContext(ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS } }).outputText,
  { exports: testModule.exports, module: testModule });
const { activeNavigationGroup, isItemActive } = testModule.exports;
for (const [route, group] of [
  ['/dashboard', 'workspace'], ['/dashboard/workflow', 'workspace'],
  ['/dashboard/training-programs', 'learning'], ['/dashboard/microlearning/example', 'learning'],
  ['/dashboard/news/create', 'content'], ['/dashboard/media-gallery', 'assets'],
  ['/dashboard/users', 'platform'],
]) assert.equal(activeNavigationGroup(route, ['Portal Administrator']), group, route);
assert.equal(activeNavigationGroup('/dashboard/users', ['Content Editor']), undefined);
assert.equal(isItemActive('/dashboard', '/dashboard/news'), false);
assert.equal(isItemActive('/dashboard/news', '/dashboard/newsroom'), false);
assert.equal(activeNavigationGroup('/unknown'), undefined);
const shell = fs.readFileSync(new URL('../src/components/admin-shell.tsx', import.meta.url), 'utf8');
assert.equal((shell.match(/<Sidebar\s+key=\{pathname\}/g) || []).length, 2);
assert.ok(!shell.includes('readNavigationGroupsState'));
console.log('PASS sidebar route, nested routes, visibility and desktop/mobile reset');
