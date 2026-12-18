import test from 'node:test';
import assert from 'node:assert/strict';
import { normalizeCorpus } from './workspace_substrate.js';
import { mountPlanarView } from './workspace_planar.js';

const head = 'a'.repeat(40);
const run = {
  run_id: 'demo-run', task_id: 'review-7',
  modified_files: ['cache.go', 'cache.go', 'graph.go'],
  inspected_files: ['cache.go', 'other.go'],
  checks: [{ name: 'parse', status: 'passed' }, { name: 'lint', status: 'failed' }, { name: 'deploy' }],
  unresolved_assumptions: ['<b>review</b>'],
  shortcut_risk_signals: ['partial sample'],
};

function fixture(trajectory) {
  return {
    repo_key: 'sample', repository: 'sample', head_sha: head,
    mesh: { components: [{ id: 'core', files: ['core/a.go'] }], edges: [] },
    governance_scene: {
      source: { repo_scope: 'sample', mode: 'local_sqlite', observed_head_sha: head, coverage: 'observed' },
      entities: [{ key: { kind: 'governance_artifact', id: 'governance.json' }, fields: { trajectory } }],
    },
  };
}

function node(tag) {
  return {
    tag, children: [], style: {}, classList: { toggle() {} },
    addEventListener() {}, setAttribute() {},
    set innerHTML(_) { throw Error('journal fields must stay text'); },
    appendChild(child) { this.children.push(child); },
    replaceChildren(...children) { this.children = children; },
    text() { return [this.textContent, ...this.children.map(c => c.text())].join(' '); },
    find(name) { return this.tag === name ? this : this.children.map(c => c.find(name)).find(Boolean); },
  };
}

function mount(t, trajectory = run) {
  const previous = globalThis.document;
  globalThis.document = { createElement: node };
  t.after(() => { if (previous) globalThis.document = previous; else delete globalThis.document; });
  const root = node('main');
  const pane = { sliceId: 'all' };
  const store = {
    adapter: { surface: 'local_desktop' }, model: normalizeCorpus(fixture(trajectory)),
    getPane: () => pane, getSlice: () => ({ id: 'all', componentIds: ['core'] }),
    getEpochDetail: () => null, isRemoteReadOnly: () => false,
    registry: { clearPane() {}, register: rec => rec, resolve: id => id, markRendered() {} },
  };
  const view = mountPlanarView(root, store, 'pane', 'governance');
  return { root, store, pane, view };
}

test('repository run compares unique paths and retains non-passing outcomes', t => {
  const { root, store } = mount(t);
  assert.equal(root.find('meter').value, 1);
  assert.equal(root.find('meter').max, 2);
  assert.match(root.text(), /No matching inspection \(1\).*graph.go.*Matching inspections \(1\).*cache.go/);
  for (const entry of ['1 failed', '1 passed', '1 other', 'no_checks_run · deploy', '<b>review</b>', 'partial sample']) {
    assert.ok(root.text().includes(entry), entry);
  }
  assert.equal(store.model.governanceTruth.isExactHead, false);
});

test('an empty run does not present a perfect score', t => {
  const { root } = mount(t, { run_id: 'empty' });
  assert.equal(root.find('meter'), undefined);
  assert.match(root.text(), /No changed files recorded.*No checks recorded/);
});

test('local journal details disappear when changing revision, identity or visibility', t => {
  const { root, store, pane, view } = mount(t);
  assert.match(root.text(), /review-7/);
  for (const mutate of [
    () => { pane.epochId = 'past'; },
    () => { store.adapter.surface = 'cloud_hosted'; },
    () => { store.isRemoteReadOnly = () => true; },
    () => { store.model.sourceFree = true; },
    () => { store.model.raw.governance_scene.source.repo_scope = 'other'; },
    () => { store.model.raw.governance_scene.source.observed_tree_sha = 'different'; },
    () => { store.model.headSha = head.slice(0, 39) + 'b'; },
    () => { store.model = normalizeCorpus(fixture(null)); },
  ]) {
    mutate();
    view.update();
    assert.doesNotMatch(root.text(), /review-7|graph\.go|partial sample/);
    pane.epochId = null;
    store.adapter.surface = 'local_desktop';
    store.isRemoteReadOnly = () => false;
    store.model = normalizeCorpus(fixture(run));
    view.update();
    assert.match(root.text(), /review-7/);
  }
});
