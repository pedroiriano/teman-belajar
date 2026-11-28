const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const ts = require('typescript');
const { renderToStaticMarkup } = require('react-dom/server');
const React = require('react');
function load(file) {
  const code = ts.transpileModule(fs.readFileSync(file, 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022, jsx: ts.JsxEmit.ReactJSX },
  }).outputText;
  const result = {};
  vm.runInNewContext(code, { exports: result, require });
  return result;
}
const { knowledgeTransitions } = load('src/lib/knowledge-transitions.ts');
// Expected pairs match the authoritative Go policy; test every role/status pair.
const expected = {
  'Content Editor': ['draft:in_review', 'draft:archived', 'approved:draft', 'published:archived', 'archived:draft'],
  Reviewer: ['draft:archived', 'in_review:approved', 'in_review:draft', 'approved:published', 'approved:draft', 'published:archived'],
};
const all = [...new Set(Object.values(expected).flat())];
for (const roles of [[], ['Learner'], ['Content Editor'], ['Reviewer'], ['Portal Administrator'], ['Content Editor', 'Reviewer']]) {
  const allowed = roles.includes('Portal Administrator') ? all : [...new Set(roles.flatMap(role => expected[role] || []))];
  for (const current of ['draft', 'in_review', 'approved', 'published', 'archived', 'rejected']) {
    const actual = Array.from(knowledgeTransitions(current, roles), action => `${current}:${action.status}`).sort();
    assert.deepEqual(actual, allowed.filter(pair => pair.startsWith(`${current}:`)).sort(), `${roles}/${current}`);
  }
}
const { KnowledgeTransitionFeedback } = load('src/components/knowledge-transition-feedback.tsx');
assert.equal(renderToStaticMarkup(React.createElement(KnowledgeTransitionFeedback, { error: '' })), '');
for (const error of ['Sesi kedaluwarsa (401)', 'Transisi ditolak (409)', '<script>untrusted</script>']) {
  const html = renderToStaticMarkup(React.createElement(KnowledgeTransitionFeedback, { error }));
  assert.match(html, /role="alert"/);
  assert.match(html, /Status belum berhasil diubah/);
  assert.doesNotMatch(html, /<script>/);
}
const page = fs.readFileSync('src/app/dashboard/knowledge/page.tsx', 'utf8');
assert.match(page, /knowledgeTransitions\(item.status, roles\)/);
assert.match(page, /knowledgeTransitions\(selected.status, roles\)/);
const modal = page.slice(page.indexOf('{/* Modal Dialog for Status Transitions */}'));
assert.match(modal, /<KnowledgeTransitionFeedback error=\{transitionError\}/);
assert.match(page, /catch \(caught: any\) \{\s+setTransitionError/);
assert.doesNotMatch(page, /\["approved", "in_review", "draft"\]\.includes/);
assert.match(page, /\{loadError && \(/);
assert.match(page, /Coba Muat Ulang/);
assert.match(page, /\}\)\.catch\(\(\) => \{/);
console.log('PASS Knowledge role/status matrix; draft cannot publish; modal errors accessible and escaped');
