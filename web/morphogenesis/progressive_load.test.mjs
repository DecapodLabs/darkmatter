import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import { WorkspaceStore } from './workspace_substrate.js';

function deferred() {
  let resolve;
  let reject;
  const promise = new Promise((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function makeMesh(repo, sha, treeSha, compId) {
  return {
    schema_version: 'darkmatter.codebase_mesh.v1',
    repository: repo,
    repo_scope: repo,
    revision: { sha, short_sha: sha.slice(0, 8), tree_sha: treeSha, is_head: true },
    components: [
      {
        canonical_id: `${repo}::codebase_component::${compId}`,
        id: compId,
        path: compId,
        name: compId,
        layer: 'core',
        language: 'go',
        file_count: 5,
        source_bytes: 2048,
        files: [`${compId}/main.go`],
      },
    ],
    edges: [],
  };
}

test('two-phase progressive loadRepo unlocks 3D repo immediately after Phase 1 and hydrates Phase 2 asynchronously', async () => {
  const shaA = 'a'.repeat(40);
  const treeA = '1'.repeat(40);
  const epochsDef = deferred();
  const sceneDef = deferred();
  const sdlcDef = deferred();
  const discoveryDef = deferred();

  const events = [];
  const store = new WorkspaceStore({
    initialRepo: 'repo-a',
    adapter: {
      surface: 'local_desktop',
      fetchCodebaseHistory: async () => ({
        repository: 'DecapodLabs/repo-a',
        pinned_head_sha: shaA,
        commits: [],
      }),
      fetchCodebaseMesh: async () => makeMesh('DecapodLabs/repo-a', shaA, treeA, 'internal/core'),
      fetchCodebaseOverlay: async () => ({ status: 'current', revision_sha: shaA, bindings: [] }),
      fetchCodebaseMetrics: async () => ({ revision: { sha: shaA, tree_sha: treeA }, code_graph: {}, four_reality: {} }),
      fetchHealth: async () => ({ status: 'ok', mode: 'local_sqlite' }),
      fetchEpochIndex: async () => epochsDef.promise,
      fetchGovernanceScene: async () => sceneDef.promise,
      fetchDiscoveryIllumination: async () => discoveryDef.promise,
      fetchSDLCObservation: async () => sdlcDef.promise,
      fetchSDLCStatus: async () => ({ extensions: [] }),
    },
  });
  store.subscribe((_snap, meta) => {
    events.push(meta.type);
  });

  // Phase 1 MUST resolve immediately without waiting for slow Phase 2 promises.
  const model = await store.loadRepo('repo-a');
  assert.equal(store.loading, false, 'loading veil clears immediately after Phase 1');
  assert.equal(store.scaleMode, 'repo', '3D repo scaleMode active immediately after Phase 1');
  assert.equal(model.components.length, 1);
  assert.equal(model.epochs.length, 0, 'slow epochs have not resolved yet');
  assert.equal(model.tasks.length, 0, 'slow governance scene has not resolved yet');
  assert.ok(events.includes('repo_loaded'), 'repo_loaded emitted after Phase 1');

  const initialPos = [...store.model.components[0].pos];

  // Resolve Phase 2A (epochs + governance scene + discovery) while SDLC is still pending.
  epochsDef.resolve({
    head_sha: shaA,
    coverage: { status: 'observed' },
    epochs: [{ epoch_id: 'ep_1', label: 'Epoch 1', timestamp: '2026-12-20T12:00:00Z', commit_count: 3 }],
    contributions: [{ id: 'c1', component_ids: ['internal/core'], commit_count: 2, checkpoint_count: 1 }],
  });
  sceneDef.resolve({
    source: { observed_head_sha: shaA, repository_name: 'DecapodLabs/repo-a' },
    entities: [{ kind: 'task', id: 'task_prog_1', label: 'Hydrated Task', epistemic_state: 'open' }],
  });
  discoveryDef.resolve({
    schema_version: 'darkmatter.discovery_illumination.v1',
    remote_view_read_only: false,
  });

  // Wait a microtask/tick for Group 2A hydration while SDLC Group 2B is still pending.
  await new Promise((r) => setTimeout(r, 15));
  assert.equal(store.model.epochs.length, 1, 'epochs hydrated in Group 2A without waiting for SDLC');
  assert.equal(store.model.tasks.length, 1, 'governance tasks hydrated in Group 2A without waiting for SDLC');
  assert.equal(store.model.tasks[0].id, 'task_prog_1');
  assert.equal(store.model.components[0].churnCount, 1, 'component churn updated on epoch hydration');
  assert.deepEqual(store.model.components[0].pos, initialPos, '3D positions preserved cleanly during hydration');
  assert.ok(events.includes('repo_hydrated'), 'repo_hydrated emitted on Group 2A');

  // Now resolve Group 2B (SDLC observation).
  sdlcDef.resolve({
    schema_version: 'darkmatter.sdlc_observation.v1',
    read_only: true,
    grants_readiness: false,
    observed_at: '2026-12-20T12:05:00Z',
    anchor: { repo_id: 'repo-a', commit_sha: shaA },
    health: 'active_fresh',
    extensions: [],
    iac_locations: [{ id: 'iac:1', path: 'infra/main.tf', kind: 'terraform' }],
    ci_runs: [],
    runtime_deployments: [],
    telemetry_signals: [],
    correlations: [],
    summary: {},
  });
  await store._secondaryHydrationPromise;
  assert.equal(store.model.sdlc.observation.health, 'active_fresh', 'SDLC hydrated in Group 2B');
  assert.equal(store.model.sdlc.observation.iac_locations.length, 1);
});

test('rapid repo switching aborts stale Phase 2 requests and ignores late responses', async () => {
  const shaA = 'a'.repeat(40);
  const treeA = '1'.repeat(40);
  const shaB = 'b'.repeat(40);
  const treeB = '2'.repeat(40);

  const sceneA = deferred();
  const epochsA = deferred();
  const abortedSignals = [];

  const store = new WorkspaceStore({
    adapter: {
      surface: 'local_desktop',
      fetchCodebaseMesh: async ({ repoId }) =>
        repoId === 'repo-a'
          ? makeMesh('DecapodLabs/repo-a', shaA, treeA, 'pkg/alpha')
          : makeMesh('DecapodLabs/repo-b', shaB, treeB, 'pkg/beta'),
      fetchCodebaseHistory: async ({ repoId }) => ({ pinned_head_sha: repoId === 'repo-a' ? shaA : shaB, commits: [] }),
      fetchCodebaseOverlay: async ({ repoId }) => ({ status: 'current', revision_sha: repoId === 'repo-a' ? shaA : shaB, bindings: [] }),
      fetchCodebaseMetrics: async ({ repoId }) => ({ revision: { sha: repoId === 'repo-a' ? shaA : shaB }, code_graph: {}, four_reality: {} }),
      fetchHealth: async () => ({ status: 'ok' }),
      fetchEpochIndex: async ({ repoId, signal }) => {
        if (repoId === 'repo-a') {
          signal?.addEventListener('abort', () => abortedSignals.push('epochs:repo-a'));
          return epochsA.promise;
        }
        return { head_sha: shaB, coverage: { status: 'observed' }, epochs: [{ epoch_id: 'ep_b' }] };
      },
      fetchGovernanceScene: async ({ repoId, signal }) => {
        if (repoId === 'repo-a') {
          signal?.addEventListener('abort', () => abortedSignals.push('scene:repo-a'));
          return sceneA.promise;
        }
        return {
          source: { observed_head_sha: shaB, repository_name: 'DecapodLabs/repo-b' },
          entities: [{ kind: 'task', id: 'task_beta_only', label: 'Beta Task', epistemic_state: 'open' }],
        };
      },
    },
  });

  await store.loadRepo('repo-a');
  assert.equal(store.repoKey, 'repo-a');

  // Switch rapidly to repo-b before repo-a Phase 2 completes.
  await store.loadRepo('repo-b');
  await store._secondaryHydrationPromise;
  assert.equal(store.repoKey, 'repo-b');
  assert.ok(abortedSignals.includes('scene:repo-a'), 'switching repo aborts previous secondary AbortSignal');
  assert.ok(abortedSignals.includes('epochs:repo-a'), 'switching repo aborts previous epochs AbortSignal');

  // Late resolution of repo-a promises MUST be ignored and never pollute repo-b.
  epochsA.resolve({ head_sha: shaA, coverage: { status: 'observed' }, epochs: [{ epoch_id: 'stale_ep_a' }] });
  sceneA.resolve({
    source: { observed_head_sha: shaA, repository_name: 'DecapodLabs/repo-a' },
    entities: [{ kind: 'task', id: 'stale_task_a', label: 'Stale Alpha Task', epistemic_state: 'open' }],
  });
  await new Promise((r) => setTimeout(r, 20));

  assert.equal(store.repoKey, 'repo-b');
  assert.deepEqual(store.model.tasks.map((t) => t.id), ['task_beta_only']);
  assert.deepEqual(store.model.epochs.map((e) => e.epoch_id), ['ep_b']);
});

test('saved anchor still verifies epochs in Phase 1 and rejects mismatched epoch head', async () => {
  const shaSaved = 'c'.repeat(40);
  const shaDrifted = 'd'.repeat(40);
  const treeSaved = '3'.repeat(40);
  const store = new WorkspaceStore({
    adapter: {
      fetchCodebaseMesh: async () => makeMesh('DecapodLabs/anchored', shaSaved, treeSaved, 'pkg/core'),
      fetchEpochIndex: async () => ({ head_sha: shaDrifted, epochs: [] }),
    },
  });
  await assert.rejects(
    () => store.loadRepo('anchored', null, { revision: shaSaved, tree: treeSaved }),
    /exact saved commit and tree are unavailable/,
  );
});

test('Propodus cloud sync hygiene: zero browser storage token or U+2014 em-dashes in workspace_substrate.js and workspace_mesh3d.js', () => {
  const forbiddenStorage = ['local', 'Storage'].join('');
  for (const rel of ['workspace_substrate.js', 'workspace_mesh3d.js']) {
    const src = fs.readFileSync(new URL(`./${rel}`, import.meta.url), 'utf8');
    assert.equal(src.includes('\u2014'), false, `${rel} must contain zero U+2014 em-dashes`);
    assert.equal(src.includes(forbiddenStorage), false, `${rel} must contain zero browser local-storage references`);
  }
});
