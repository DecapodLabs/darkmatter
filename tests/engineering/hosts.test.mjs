import assert from 'node:assert/strict';
import test from 'node:test';
import { generate, decoy, mobile } from './estate.mjs';
import { transport } from './transport.mjs';
import { cloud, desktop, inject } from './hosts.mjs';

test('synthetic Cloud responses separate source, authority and publication identity', t => {
  const fixture = generate(2);
  t.after(fixture.dispose);
  const { B, C } = fixture.manifest.records;
  const { respond } = cloud(fixture, transport(fixture), true);
  const get = (name, options = {}) => respond(new URL('https://fixture.invalid/mock/repo-' + name),
    { project_id:mobile, ...options });
  const snapshot = get('snapshot');
  const published = get('structural-projection', { commit_sha:C.sha });
  assert.equal(published.commit_sha, C.sha);
  for (const revision of [B, C]) {
    const unit = get('structural-projection', { action:'unit', commit_sha:revision.sha });
    assert.equal(unit.completeness.status, 'complete');
    assert.equal(unit.payload.commit_sha, revision.sha);
    assert.equal(unit.payload.tree_sha, revision.tree_sha);
    const imports = unit.payload.edges.filter(e => e.kind === 'import' && e.to === 'audio');
    assert.deepEqual(imports.map(e => e.from).sort(), ['book','interview']);
  }
  assert.equal(published.predecessor_sha, C.parent);
  assert.notEqual(C.parent, B.sha, 'unrelated commit must be represented');
  assert.ok(published.available_revisions.some(r => r.commit_sha === C.parent));
  for (const options of [{ project_id:decoy }, { commit_sha:'f'.repeat(40) }]) {
    assert.equal(get('structural-projection', options).status, 'not_published');
  }
  const git = repo => respond(new URL('https://fixture.invalid/git-proxy?url=https://api.github.com/repos/' +
    repo + '/commits/' + B.sha));
  assert.equal(git(decoy), null);
  assert.equal(git(mobile).parents[0].sha, B.parent);
  for (const row of [snapshot,published]) assert.doesNotMatch(JSON.stringify(row), /@@ |diff --git|export function /);
  for (const fault of ['absent','issuer','overseer','revoked','stale']) {
    const corrupted = get('snapshot');
    assert.equal(inject(corrupted, fault, B.task), true);
    assert.notDeepEqual(corrupted, snapshot);
    assert.deepEqual(get('snapshot'), snapshot, 'corruption leaked into recovery');
  }
  fixture.verify();
});

test('a Desktop view can reopen only under its own pinned repository and tree', () => {
  const head = { sha:'a'.repeat(40), tree_sha:'b'.repeat(40) };
  const { respond } = desktop(() => null, head);
  const list = new URL('https://fixture.invalid/api/investigations/v1');
  const save = { repository:mobile, rev:head.sha, workspace_tree:head.tree_sha, workspace:{ panes:[] } };
  for (const delta of [{ repository:decoy }, { rev:head.tree_sha }, { workspace_tree:head.sha }]) {
    assert.equal(respond(list, { ...save, ...delta }), null);
  }
  assert.deepEqual(respond(list).investigations, []);
  const { investigation } = respond(list, save);
  const reopen = new URL(list + '/' + investigation.investigation_id + '/reopen');
  assert.equal(respond(reopen, {}), null);
  assert.deepEqual(respond(reopen, { mode:'pinned' }).investigation.workspace, save.workspace);
});
