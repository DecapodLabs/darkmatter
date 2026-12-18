import test from 'node:test';
import assert from 'node:assert/strict';
import { decoy, generate, mobile, target } from './estate.mjs';
import { transport } from './transport.mjs';
import { reconcileObservationIntegrityState as observe, WorkspaceStore } from '../../web/morphogenesis/workspace_substrate.js';
import { computeGalaxyConstellationLayout } from '../../web/morphogenesis/workspace_mesh3d.js';

test('named barriers keep HEAD, structural coverage, history and task absence separate', t => {
  const estate = generate();
  t.after(estate.dispose);
  const { A, B, C } = estate.manifest.revisions;
  const page = { loaded_count: 1, total_count: 2, next_cursor: 'p2' };
  const schedule = [
    ['matching', A, A, {}, 'current'],
    ['ahead', B, A, { pagination: page }, 'stale_behind_head'],
    ['interrupted', B, A, { transportStatus: 'offline' }, 'unavailable_transport'],
    ['partial', B, B, { pagination: page }, 'partial_history'],
    ['missing', B, null, {}, 'missing_publication'],
    ['denied', B, null, { transportStatus: 'denied' }, 'denied_transport'],
    ['published', B, B, { taskCount: 0 }, 'current'],
    ['repair', C, C, { selectedRevisionSha: B.sha }, 'historical_selection'],
    ['recovered', C, C, {}, 'current'],
  ];
  function replay() {
    return schedule.map(([name, head, projected, fields, expected]) => {
      const result = observe({ observedHeadSha: head.sha, lastProjectedRevisionSha: projected?.sha, ...fields });
      assert.equal(result.status, expected, name);
      assert.equal(result.is_current, expected === 'current', name);
      assert.equal(result.task_count, fields.taskCount ?? null, name);
      assert.equal(result.pagination.loaded_count, fields.pagination?.loaded_count ?? null, name);
      return [name, result];
    });
  }
  assert.deepEqual(replay(), replay());
  estate.verify();
});

test('source-free host cannot call a raw diff reader', async () => {
  let reads = 0;
  const store = new WorkspaceStore({ initialRepo: mobile, adapter: {
    sourceFree: true, fetchCommitDiff() { reads++; },
  } });
  const answer = await store.fetchDiff('a'.repeat(40));
  assert.ok(answer.error);
  assert.equal(reads, 0);
  assert.equal(store.diffCache.size, 0);
});

for (const [profile, orgs, repos] of [['medium', 10, 16], ['large', 28, 550]]) {
  test('estate scale and bounded activity ' + profile, t => {
    const estate = generate(2, profile);
    t.after(estate.dispose);
    const read = transport(estate);
    const url = path => new URL('https://fixture.invalid/' + path + '?repo=' + mobile);
    const {repositories} = read(url('repositories'));
    assert.ok(repositories.findIndex(r => r.repo_key === mobile) >= repos - 4);
    const durations = [];
    for (let i = 0; i < 21; i++) {
      const start = performance.now();
      const layout = computeGalaxyConstellationLayout(repositories, { activeRepoKey: mobile });
      durations.push(performance.now() - start);
      assert.equal(layout.galaxies.length, orgs);
      assert.equal(layout.stars.length, repos);
    }
    const activity = read(url('activity'));
    assert.equal(activity.total_count, profile === 'large' ? 25000 : 32);
    assert.equal(activity.events.length, 32);
    if (profile === 'large') assert.equal(read(url('api/scene/v1')).entities.length, 1200);
    const cold = durations.shift();
    durations.sort((a,b) => a-b);
    console.log({profile, cold, warmSamples:durations.length, p50:durations[9], p95:durations[18]});
    estate.verify();
  });
}

test('the similarly named repository opens with its own tree and no borrowed facts', t => {
  const estate = generate();
  t.after(estate.dispose);
  const read = transport(estate);
  const url = path => new URL('https://fixture.invalid/' + path + '?repo=' + decoy);
  const mesh = read(url('mesh'));
  assert.equal(mesh.repository, decoy);
  const expected = estate.manifest.repositories.find(r => r.repo_key === decoy);
  assert.equal(mesh.revision.tree_sha, expected.revision.tree_sha);
  assert.deepEqual(mesh.components.map(c => c.files), [[target]]);
  assert.equal(mesh.components[0].canonical_id, decoy + '::audio');
  assert.equal(read(url('trajectory')), null);
  const foreign = url('mesh');
  foreign.searchParams.set('rev', estate.manifest.revisions.B.sha);
  assert.equal(read(foreign), null);
  estate.verify();
});
