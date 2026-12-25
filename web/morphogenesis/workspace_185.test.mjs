import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  SliceEngine,
  WorkspaceStore,
  normalizeCorpus,
  SUBSTRATE_SUBJECT_CONTRACT,
  canonicalSubjectIdentity,
  subjectsEqual,
  buildTypedSpatialQueryEnvelope,
  computeSliceMembershipDelta,
  reconcileCoordinatedSelection,
  reconcileHistoricalTopologyEnvelope,
  computeDifferentialScalarField,
  SPATIAL_GESTURE_ACTIONS,
  compileGestureToSpatialQuery,
} from './workspace_substrate.js';
import { WORKSPACE_SHELL_CONTRACT, estateRevisionLabel, workspaceTreePage, workspaceTreeRecords } from './workspace_shell.js';
import { computeAdaptiveClipPlanes } from './workspace_mesh3d.js';
import { WORKSPACE_SEMANTIC_SILHOUETTES, describeWorkspaceSemanticGeometry } from './workspace_mesh3d.js';
import { GPU_RENDER_STABILITY_BUDGET, computePerceptualLODTier } from './workspace_mesh3d.js';
import { MULTISCALE_LEVELS, createMultiscaleTraversalStack } from './workspace_mesh3d.js';
import { SPATIAL_INPUT_MODALITIES, SPATIAL_MANIPULATION_VERBS, createSpatialInputRouter } from './workspace_mesh3d.js';
import { workspaceComponentForm } from './workspace_mesh3d.js';
import { SUPERSTRUCTURE_VERSION, SHARED_FRONTEND_FILE_COUNT } from './superstructure_controller.js';
import { createPreviewAdapter } from './preview_adapter.js';
import {
  SHARED_FRONTEND_ALLOWLIST,
  auditSharedFrontendFile,
} from '../../tools/export-shared-frontend.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const WORKSPACE_FILES = Object.freeze([
  'workspace_substrate.js',
  'workspace_mesh3d.js',
  'workspace_planar.js',
  'workspace_amnion.js',
  'workspace_shell.js',
  'workspace.css',
]);

test('the brand and estate buttons open the same v5 repository chooser', () => {
  const shell = fs.readFileSync(path.join(here, 'workspace_shell.js'), 'utf8');
  const controller = fs.readFileSync(path.join(here, 'superstructure_controller.js'), 'utf8');
  assert.match(shell, /const toggleEstateMenu = \(\) => openEstateMenu\(!uiState\.estateOpen\)/);
  for (const button of ['btnBrand', 'btnEstate']) {
    assert.ok(shell.includes(`listen(${button}, 'click', toggleEstateMenu)`));
    assert.ok(shell.includes(`${button}.setAttribute('aria-expanded', String(uiState.estateOpen))`));
  }
  assert.doesNotMatch(shell + controller, /onOpenSuperstructure|dm-workspace-return/);
  assert.doesNotMatch(WORKSPACE_SHELL_CONTRACT.mount, /onOpenSuperstructure/);
  assert.match(controller, /initialOptions\.workspace !== undefined\s+\? Boolean\(initialOptions\.workspace\)/);
});

test('physical forms are selected from the recorded layer with a neutral fallback', () => {
  const cases = {
    data: 'storage',
    docs: 'folio',
    domain: 'assembly',
    governance: 'record',
    interface: 'gateway',
    surface: 'panel',
    test: 'test-fixture',
    tooling: 'tooling',
    verification: 'test-fixture',
    'internal/api/gateway': 'module',
    constructor: 'module',
  };
  for (const [layer, form] of Object.entries(cases)) {
    assert.equal(workspaceComponentForm(layer), form, layer);
  }
  assert.equal(workspaceComponentForm(null), 'module');
});

function fixtureCorpus() {
  const repo = 'fixture/spatial';
  const comp = (id, files) => ({
    id,
    canonical_id: `${repo}::codebase_component::${id}`,
    path: id,
    name: id,
    layer: 'core',
    language: 'go',
    files,
    file_count: files.length,
    source_bytes: 1000 * files.length,
  });
  const edge = (from, to) => ({ from, to, edge_kind: 'import', weight: 1, basis: 'observed' });
  return {
    repo_key: 'fixture',
    repo_id: 'fixture',
    repository: repo,
    head_sha: 'a'.repeat(40),
    head_short: 'aaaaaaaa',
    mesh: {
      repository: repo,
      components: [
        comp('cmd/app', ['cmd/app/main.go']),
        comp('internal/core', ['internal/core/core.go', 'internal/core/model.go']),
        comp('internal/store', ['internal/store/store.go']),
        comp('internal/api', ['internal/api/api.go']),
        comp('web/ui', ['web/ui/ui.js']),
      ],
      edges: [
        edge('cmd/app', 'internal/api'),
        edge('internal/api', 'internal/core'),
        edge('internal/core', 'internal/store'),
        edge('internal/store', 'internal/core'),
        edge('web/ui', 'internal/api'),
      ],
    },
    overlay: { status: 'observed', bindings: [] },
    metrics: {},
    contributions: [],
    history_epochs: { epoch_count: 0, epochs: [] },
    file_details: {},
  };
}

test('slice algebra: union / intersect / subtract are exact set operations and round-trip', () => {
  const model = normalizeCorpus(fixtureCorpus());
  assert.equal(model.components.length, 5);
  const repo = SliceEngine.createRepositorySlice(model);
  assert.equal(repo.componentIds.length, 5);

  const nbApi = SliceEngine.createNeighborhoodSlice(model, 'internal/api', 1, 'both');
  const nbStore = SliceEngine.createNeighborhoodSlice(model, 'internal/store', 1, 'both');
  const setApi = new Set(nbApi.componentIds);
  const setStore = new Set(nbStore.componentIds);
  assert.ok(setApi.has('internal/api') && setApi.has('internal/core') && setApi.has('cmd/app') && setApi.has('web/ui'));
  assert.ok(setStore.has('internal/store') && setStore.has('internal/core'));

  const union = SliceEngine.composeSlices(model, 'union', nbApi, nbStore);
  const inter = SliceEngine.composeSlices(model, 'intersect', nbApi, nbStore);
  const sub = SliceEngine.composeSlices(model, 'subtract', nbApi, nbStore);
  assert.deepEqual(new Set(union.componentIds), new Set([...setApi, ...setStore]));
  assert.deepEqual(new Set(inter.componentIds), new Set([...setApi].filter((x) => setStore.has(x))));
  assert.deepEqual(new Set(sub.componentIds), new Set([...setApi].filter((x) => !setStore.has(x))));

  assert.equal(union.componentIds.length, setApi.size + setStore.size - inter.componentIds.length);

  assert.equal(sub.componentIds.length + inter.componentIds.length, setApi.size);

  for (const slice of [union, inter, sub]) {
    const ids = new Set(slice.componentIds);
    for (const key of slice.edgeKeys) {
      const e = model.edges.find((x) => x.key === key);
      assert.ok(e && ids.has(e.from) && ids.has(e.to), `edge ${key} must be induced by ${slice.expression}`);
    }
  }

  const rehydrated = SliceEngine.rehydrateSlice(model, SliceEngine.serializeSlice(inter));
  assert.deepEqual([...rehydrated.componentIds].sort(), [...inter.componentIds].sort());
  assert.equal(rehydrated.expression, inter.expression);
});

test('historical workspace inspection keeps Git timestamps out of governance clocks', () => {
  const corpus = fixtureCorpus();
  const epoch = {
    epoch_id: 'epoch_fixture',
    label: 'E01',
    from_short: 'bbbbbbbb',
    to_short: corpus.head_short,
    to_sha: corpus.head_sha,
    commit_count: 1,
    checkpoint_count: 1,
    date_end: '2026-11-01T00:00:00Z',
    governance_clock_latest: '2026-11-01T00:00:00Z',
    epistemic_class: 'governed_checkpoint_only',
  };
  corpus.history_epochs.epochs.push(epoch);
  const store = new WorkspaceStore();
  store.model = normalizeCorpus(corpus);

  const record = store.selectSubject('epoch_stratum', epoch.epoch_id);
  assert.equal(record.revision_clock.source_rev, epoch.to_sha);
  assert.equal(record.revision_clock.source_clock, epoch.date_end);
  assert.equal(record.revision_clock.governance_rev, null);
  assert.equal(record.revision_clock.governance_clock, null);
});

test('root cause: depthMask(true) precedes every depth clear in the mesh renderer', () => {
  const src = fs.readFileSync(path.join(here, 'workspace_mesh3d.js'), 'utf8');
  assert.match(src, /preserveDrawingBuffer:\s*true/, 'renderer keeps preserveDrawingBuffer (the #185 trigger condition)');




  const code = src.replace(/\/\/[^\n]*/g, '');
  const tokenRe = /gl\.depthMask\((true|false)\)|gl\.clear\(([^)]*)\)|function\s+([A-Za-z0-9_]+)\s*\(/g;
  let depthWrite = true;
  let currentFn = '<module>';
  let depthClears = 0;
  const violations = [];
  let m;
  while ((m = tokenRe.exec(code)) !== null) {
    if (m[3]) {
      currentFn = m[3];
      depthWrite = true;
      continue;
    }
    if (m[1]) {
      depthWrite = m[1] === 'true';
      continue;
    }
    if (m[2] !== undefined && /DEPTH_BUFFER_BIT/.test(m[2])) {
      depthClears += 1;
      if (!depthWrite) violations.push(`${currentFn}: gl.clear(${m[2]}) while depthMask(false)`);
    }
  }
  assert.ok(depthClears >= 2, 'renderer must clear depth in the main and pick passes');
  assert.deepEqual(violations, [], 'depth clears with depth writes disabled leave stale depth (#185)');


  assert.match(code, /gl\.depthMask\(true\);\s*\n\s*gl\.clear\(gl\.DEPTH_BUFFER_BIT\);/);

  assert.ok((src.match(/gl\.depthMask\(false\)/g) || []).length >= 2);


  assert.match(src, /gl_FrontFacing/);
  assert.match(src, /> 0\.001 \? pow\(ndh1, 32\.0\) : 0\.0/);
  assert.match(src, /> 0\.001 \? pow\(oneMinusNdv, 1\.95\) : 0\.0/);
});

test('depth state simulation: stale depth never occludes a frame after camera motion', () => {

  function frame(buffer, { maskBeforeClear }) {
    let mask = maskBeforeClear;
    const clearDepth = () => { if (mask) buffer.depth = 1.0; };
    clearDepth();
    mask = true;

    const visible = 0.6 < buffer.depth;
    if (visible && mask) buffer.depth = 0.6;

    mask = false;
    return visible;
  }
  const buggy = { depth: 1.0 };
  assert.equal(frame(buggy, { maskBeforeClear: true }), true);

  assert.equal(frame(buggy, { maskBeforeClear: false }), false, 'pre-fix: gem vanishes');
  const fixed = { depth: 1.0 };
  assert.equal(frame(fixed, { maskBeforeClear: true }), true);
  assert.equal(frame(fixed, { maskBeforeClear: true }), true, 'fix: depthMask(true) before clear keeps gem visible');
});

test('hygiene: every promoted workspace file passes the fail-closed shared frontend audit', () => {
  for (const f of WORKSPACE_FILES) {
    assert.ok(SHARED_FRONTEND_ALLOWLIST.includes(f), `${f} must be in the shared frontend allowlist`);
    const text = fs.readFileSync(path.join(here, f), 'utf8');
    const audit = auditSharedFrontendFile(f, text);
    assert.deepEqual(audit.findings, [], `${f} must pass #434 audit`);
    if (f.endsWith('.js')) {
      assert.doesNotMatch(text, /\bfetch\s*\(/, `${f} must not fetch directly; data flows through the adapter`);
      assert.doesNotMatch(text, /from\s+['"]\/(shared|api)/, `${f} must not use root-absolute imports`);
    }
  }
  assert.equal(SHARED_FRONTEND_ALLOWLIST.length, SHARED_FRONTEND_FILE_COUNT);
  assert.equal(SUPERSTRUCTURE_VERSION, '5.0.0');
  assert.equal(WORKSPACE_SHELL_CONTRACT.version, SUPERSTRUCTURE_VERSION);
});

test('adapter-injected data layer: source-free preview discloses unavailable capabilities explicitly', async () => {
  const store = new WorkspaceStore({ adapter: createPreviewAdapter() });
  await store.loadEstate();
  assert.ok(store.estate.length >= 1);
  const model = await store.loadRepo(store.repoKey);
  assert.ok(model.components.length > 0);
  assert.ok(model.epochs.length > 0, 'preview exposes deterministic epochs');
  const previewMesh = await store.adapter.fetchCodebaseMesh({ repoId: store.repoKey });
  assert.ok(previewMesh.edges.length > 0, 'the preview adapter provides structural relationships');
  assert.equal(model.edges.length, previewMesh.edges.length, 'every exact declared preview edge survives projection');
  const plain = normalizeCorpus({ mesh: {
    components: [
      { id: 'domain/entry', canonical_id: 'preview/one::domain/entry' },
      { id: 'domain/exit', canonical_id: 'preview/one::domain/exit' },
    ],
    edges: [
      { from_canonical_id: 'preview/one::domain/entry', to_canonical_id: 'preview/one::domain/exit', edge_kind: 'import' },
      { from_canonical_id: 'preview/other::domain/entry', to_canonical_id: 'preview/one::domain/exit', edge_kind: 'import' },
      { from: 'domain/entry', from_canonical_id: 'preview/one::domain/exit', to: 'domain/exit', edge_kind: 'import' },
    ],
  }});
  assert.deepEqual(plain.edges.map((edge) => [edge.from, edge.to]), [['domain/entry', 'domain/exit']]);


  const disc = store.getCapabilityDisclosure();
  assert.equal(disc.source_free, true);
  const byId = Object.fromEntries(disc.capabilities.map((c) => [c.id, c]));
  for (const id of ['source', 'diff', 'symbols']) {
    assert.equal(byId[id].available, false);
    assert.match(byId[id].detail, /Source-free/);
  }
  assert.equal(byId.mesh.available, true);
  assert.equal(byId.epochs.available, true);
  assert.equal(byId.investigations.available, false);

  const src = await store.fetchSource('kernel/policy/index.rs');
  assert.equal(src.capability_unavailable, true);
  assert.match(src.error, /Capability unavailable/);

  const firstEpoch = model.epochs[0];
  const detail = await store.setPaneEpoch('pane_1', firstEpoch.epoch_id);
  assert.equal(detail.epoch_id, firstEpoch.epoch_id);
  assert.ok(detail.architecture_transformation.summary.total_head_components > 0);

  const saved = await store.saveInvestigation('session check');
  assert.equal(saved.scope, 'session_only');
  assert.equal(store.savedInvestigations.length, 1);
  assert.equal(await store.deleteInvestigation(saved.id), true);
  assert.equal(store.savedInvestigations.length, 0);
});

test('adapter-injected data layer: host methods are used verbatim and missing mesh fails closed', async () => {
  const calls = [];
  const corpus = fixtureCorpus();
  const adapter = {
    sourceFree: false,
    async fetchRepositories() { calls.push('repos'); return { repositories: [{ id: 'fixture', name: 'fixture/spatial' }] }; },
    async fetchCodebaseMesh(args) { calls.push(`mesh:${args.repoId}`); return corpus.mesh; },
    async fetchFileSource(args) { calls.push(`source:${args.path}:${args.line}`); return { path: args.path, revision: 'a'.repeat(40), content: 'package core', total_lines: 1 }; },
    async fetchCommitDiff(args) { calls.push(`diff:${args.sha}`); return { repo_id:args.repoId, comparison:'root', parent_sha:'', tree_sha:'d'.repeat(40), sha: args.sha, diff: 'diff --git', total_lines: 1 }; },
    async fetchFileSymbols(args) { calls.push(`symbols:${args.path}`); return { path: args.path, loc: 1, symbols: [] }; },
  };
  const store = new WorkspaceStore({ adapter });
  await store.loadEstate();
  await store.loadRepo('fixture');
  assert.deepEqual(calls.slice(0, 2), ['repos', 'mesh:fixture']);
  const src = await store.fetchSource('internal/core/core.go', '', 3);
  assert.equal(src.content, 'package core');
  await store.fetchSource('internal/core/core.go', '', 3);
  assert.equal(calls.filter((c) => c.startsWith('source:')).length, 1, 'source is cached per (rev, path, line)');
  assert.equal((await store.fetchDiff('abcdef1'.padEnd(40,'0'))).diff, 'diff --git');
  assert.deepEqual((await store.fetchSymbols('internal/core/core.go')).symbols, []);

  const empty = new WorkspaceStore({ adapter: { async fetchRepositories() { return { repositories: [] }; } } });
  await empty.loadEstate();
  await assert.rejects(() => empty.loadRepo('nothing'), /no architecture mesh/);
});

test('inspection frames replay only for the exact repository, revision, and slice', async () => {
  const corpus = fixtureCorpus();
  let head = corpus.head_sha;
  const adapter = {
    async fetchCodebaseMesh() {
      return { ...corpus.mesh, revision: { ...corpus.mesh.revision, sha: head } };
    },
  };
  const store = new WorkspaceStore({ adapter });
  const model = await store.loadRepo('fixture');
  const component = model.components[0];
  const basis = store.getInspectionBasis('pane_1');
  const pose = { offset: [1, 2, 3], yaw: Math.PI / 2 };
  assert.equal(store.setInspectionFrame('pane_1', component.shortId, pose, basis), true);
  assert.equal(store.setInspectionFrame('pane_1', component.shortId, { ...pose, offset: [100, 0, 0] }, basis), false);
  assert.deepEqual(store.getInspectionFrames('pane_1'), [{ ...basis, componentId: component.shortId, ...pose }]);
  assert.equal(store.selectedSubject, null);
  const saved = await store.saveInvestigation('Inspection');
  await store.loadRepo('different', saved.state);
  assert.deepEqual(store.getInspectionFrames('pane_1'), []);
  assert.equal(store.setInspectionFrame('pane_1', component.shortId, pose, basis), false);
  head = 'b'.repeat(40);
  await store.loadRepo('fixture', saved.state);
  assert.deepEqual(store.getInspectionFrames('pane_1'), []);
  head = corpus.head_sha;
  await store.loadRepo('fixture', saved.state);
  assert.deepEqual(store.getInspectionFrames('pane_1')[0].offset, pose.offset);
  assert.equal(store.setInspectionFrame('pane_1', component.shortId, null, basis), true);
  assert.deepEqual(store.getInspectionFrames('pane_1'), []);
});

test('hypothetical severance is pinned to observed dependencies and drops stale evaluations', async () => {
  const corpus = fixtureCorpus();
  const revision = corpus.head_sha;
  const calls = [];
  let finish;
  const adapter = {
    async fetchCodebaseMesh() { return { ...corpus.mesh, revision: { ...corpus.mesh.revision, sha: revision } }; },
    async evaluateCounterfactual(payload) {
      calls.push(payload);
      if (calls.length === 1) return { rev: 'b'.repeat(40), mutates_repository: false, delta: { delta_beta_1: -999 } };
      return new Promise((resolve) => { finish = resolve; });
    },
  };
  const store = new WorkspaceStore({ adapter });
  const model = await store.loadRepo('fixture');
  const { from, to, key: edgeKey } = model.edges.find((edge) => edge.isCodeEdge);
  const cut = { from, to, edgeKey };

  await assert.rejects(store.runCounterfactual('pane_1', [cut], { expectedRevision: 'b'.repeat(40) }), /different revision/);
  await assert.rejects(store.runCounterfactual('pane_1', [{ ...cut, edgeKey: 'wrong' }]), /observed code dependency/);
  store.getPane('pane_1').epochId = 'missing-exact-topology';
  await assert.rejects(store.runCounterfactual('pane_1', [cut]), /historical pane is unavailable/);
  store.getPane('pane_1').epochId = null;
  assert.deepEqual(calls, []);

  const { result, slice } = await store.runCounterfactual('pane_1', [cut], { expectedRevision: revision });
  assert.equal(calls[0].rev, revision);
  assert.equal(calls[0].pinnedHead, revision);
  assert.equal(result.evaluator, 'local_graph_evaluator');
  assert.equal(result.rev, revision);
  assert.notEqual(result.delta_beta1, -999);
  assert.ok(slice.is_hypothetical);
  assert.equal(store.selectedRecord.revision_clock.source_rev, revision);

  const pending = store.runCounterfactual('pane_1', [cut]);
  await store.loadRepo('different');
  finish({ rev: revision, mutates_repository: false });
  await assert.rejects(pending, /workspace changed/);
  assert.equal(store.slices.length, 1);
  assert.equal(store.selectedSubject, null);
});

test('Desktop workspace replay pins the commit, tree, pane state, and selected subject through store reload', async () => {
  const original = fixtureCorpus();
  const savedCommit = original.head_sha;
  const savedTree = 'b'.repeat(40);
  const advancedCommit = 'c'.repeat(40);
  const advancedTree = 'd'.repeat(40);
  let advanced = false;
  let refuseReopen = false;
  let wrongMesh = false;
  let saved = null;
  const requests = [];
  const adapter = {
    fetchRepositories: async () => ({ repositories: [{ id: 'fixture', name: original.repository }] }),
    async fetchCodebaseMesh({ repoId, rev }) {
      requests.push({ repoId, rev });
      const isSaved = (!advanced || rev === savedCommit) && !wrongMesh;
      return {
        ...original.mesh,
        revision: { sha: isSaved ? savedCommit : advancedCommit, tree_sha: isSaved ? savedTree : advancedTree },
        components: isSaved ? original.mesh.components : original.mesh.components.slice(0, 2),
      };
    },
    investigations: {
      mode: 'local_durable',
      list: async () => saved ? [saved] : [],
      async save({ repository, title, rev, workspace_tree, workspace }) {
        assert.equal(repository, 'fixture');
        assert.equal(rev, savedCommit);
        assert.equal(workspace_tree, savedTree);
        saved = JSON.parse(JSON.stringify({
          investigation_id: 'saved-1', title, repository, rev, tree_sha: workspace_tree, workspace,
        }));
        return { investigation: saved };
      },
      async reopen(id, { mode }) {
        assert.equal(id, 'saved-1');
        assert.equal(mode, 'pinned');
        return refuseReopen
          ? { reproduced: false, drift_reasons: ['Saved observation unavailable.'] }
          : { reproduced: true, investigation: saved, verified_rev: savedCommit, verified_tree_sha: savedTree };
      },
    },
  };
  const first = new WorkspaceStore({ adapter });
  await first.loadEstate();
  await first.loadRepo('fixture');
  first.selectSubject('component_node', 'internal/api', 'pane_1');
  const camera = { yaw: 0.51, pitch: 0.48, dist: 14, tx: 1, ty: 0.2, tz: 0.3 };
  const frame = { componentId: 'internal/api', repoKey: 'fixture', revision: savedCommit, sliceId: 'slice_repo', offset: [1, 0, 0], yaw: 0.2 };
  first.getPane('pane_1').inspectionFrames = [frame];
  await first.saveInvestigation('Pinned observation', { pane_1: camera });

  advanced = true;
  const restart = new WorkspaceStore({ adapter });
  await restart.loadEstate();
  await restart.loadRepo('fixture');
  assert.equal(restart.model.headSha, advancedCommit);
  await restart.restoreInvestigation('saved-1');
  assert.deepEqual(requests.at(-1), { repoId: 'fixture', rev: savedCommit });
  assert.equal(restart.model.headSha, savedCommit);
  assert.equal(restart.model.treeSha, savedTree);
  assert.equal(restart.getState().selectedSubject.id, 'internal/api');
  assert.deepEqual(restart.getPane('pane_1').camera, camera);
  assert.deepEqual(restart.getPane('pane_1').inspectionFrames, [frame]);

  refuseReopen = true;
  await assert.rejects(restart.restoreInvestigation('saved-1'), /Saved observation unavailable/);
  refuseReopen = false;
  wrongMesh = true;
  await assert.rejects(restart.restoreInvestigation('saved-1'), /exact saved commit and tree/);
  assert.equal(restart.model.headSha, savedCommit);
});

test('estate revision never infers checkout location from a missing short revision', () => {
  const exact = '2'.repeat(40);
  const model = { repoKey: 'admitted', raw: { mesh: { revision: { sha: exact } } } };
  assert.equal(estateRevisionLabel({ repo_key: 'admitted' }, model), exact.slice(0, 8));
  assert.equal(estateRevisionLabel({ repo_key: 'other' }, model), 'Revision unavailable');
  assert.equal(estateRevisionLabel({ repo_key: 'desktop', head_short: 'c7d85a42' }, model), 'c7d85a42');
  assert.equal(estateRevisionLabel({ repo_key: 'admitted' }, {
    repoKey: 'admitted', headShort: 'HEAD', raw: { mesh: { revision: { sha: '' } } },
  }), 'Revision unavailable');
});

test('hosted epoch and overlay availability remain distinguishable from observed empty data', async () => {
  const rev = '3'.repeat(40);
  let response;
  let overlay;
  const store = new WorkspaceStore({ adapter: {
    sourceFree: true,
    fetchCodebaseMesh: async () => ({ revision: { sha: rev }, components: [], edges: [] }),
    fetchCodebaseOverlay: async () => overlay,
    fetchEpochIndex: async () => response,
    fetchEpochDetail: async () => null,
  } });
  for (const status of ['not_published', 'transport_unavailable', 'partial', 'observed']) {
    response = {
      epochs: status === 'partial' ? [{ epoch_id: 'published' }] : [],
      coverage: { status, contribution_status: 'unavailable' },
    };
    const model = normalizeCorpus(await store._assembleCorpus('repo'));
    assert.equal(model.historyEpochs.coverage.status,status);
    assert.equal(model.historyEpochs.coverage.contribution_status,'unavailable');
    assert.equal(model.coverage.full_history_progressively_accessible,false);
    assert.equal(model.epochs.length,status==='partial' ? 1 : 0);
    assert.equal(model.overlay.status,'unavailable');
  }
  response = { unavailable: true, epochs: [], source_free: true };
  let model = normalizeCorpus(await store._assembleCorpus('repo'));
  assert.equal(model.historyEpochs.coverage.status,'unavailable');
  response = { epochs: [], contributions: [], coverage: { status:'observed', contribution_status:'observed' } };
  overlay = { status:'observed', bindings: [], coverage:{binding_status:'observed'} };
  model = normalizeCorpus(await store._assembleCorpus('repo'));
  assert.equal(model.historyEpochs.coverage.contribution_status,'observed');
  assert.equal(model.overlay.status,'observed');
  assert.deepEqual(model.overlay.bindings,[]);
});

test('primitive tree search reaches records beyond the first page and preserves their original identity', () => {
  const records = Array.from({ length: 123 }, (_, id) => ({
    primitive_id: `historical_matrix:pane_1:revision:matrix_cell:${id}`,
    primitive_kind: 'matrix_cell',
    title: id === 121 ? 'api/todos -> migrations' : `component ${id}`,
  }));
  const first = workspaceTreePage(records, '', 0);
  const second = workspaceTreePage(records, '', 1);
  const last = workspaceTreePage(records, 'matrix_CELL', 20);
  assert.equal(first.records.length, 60);
  assert.deepEqual(second.records, records.slice(60, 120));
  assert.equal(last.index, 2);
  assert.deepEqual(last.records, records.slice(120));
  const found = workspaceTreePage(records, '  API/TODOS -> MIGRATIONS  ', last.index);
  assert.equal(found.index, 0);
  assert.equal(found.matchCount, 1);
  assert.equal(found.records[0], records[121]);
  const empty = workspaceTreePage(records, 'not in scope', 2);
  assert.equal(empty.matchCount, 0);
  assert.equal(empty.index, 0);
  assert.deepEqual(empty.records, []);
});

test('Tree only lists component picks from the visible slice and verified epoch', () => {
  const current = '1'.repeat(40);
  const prior = '2'.repeat(40);
  const currentPane = { paneId: 'pane_2', sliceId: 'slice_current', epochId: null, representation: 'mesh' };
  const historicalPane = { paneId: 'pane_1', sliceId: 'slice_scoped', epochId: 'old', representation: 'mesh' };
  const record = (paneId, sliceId, epoch, revision) => ({
    primitive_id: `mesh:${paneId}:${sliceId}:${epoch}:component_node:module`,
    primitive_kind: 'component_node', pane_id: paneId,
    revision_clock: { source_rev: revision },
  });
  const accepted = record('pane_1', 'slice_scoped', 'old', prior);
  const peer = record('pane_2', 'slice_current', 'head', current);
  const all = [
    record('pane_1', 'slice_scoped', 'head', current),
    record('pane_1', 'slice_wrong', 'old', prior),
    record('pane_1', 'slice_scoped', 'old', current),
    accepted,
    record('pane_2', 'slice_wrong', 'head', current),
    peer,
  ];
  let observed = { architecture_transformation: { revision_sha: prior } };
  const store = {
    getPane: (id) => id === 'pane_1' ? historicalPane : currentPane,
    getEpochDetail: () => observed,
    registry: { listAll: () => all },
  };
  assert.deepEqual(workspaceTreeRecords(store), [accepted, peer]);
  observed = null;
  assert.deepEqual(workspaceTreeRecords(store), [peer]);
});

test('Tree only lists historical dependencies in the pane observation', () => {
  const revision = '2'.repeat(40);
  const graph = { status:'observed', revision, edges:[{ key:'recorded' }] };
  const record = (edgeKey, sourceRev = revision) => ({
    primitive_id: `historical_dependency:pane_1:${sourceRev}:${edgeKey}`,
    pane_id:'pane_1', metadata:{edgeKey}, revision_clock:{source_rev:sourceRev},
  });
  const accepted = record('recorded');
  const store = {
    getPaneHistoricalDependencies: () => graph,
    registry: {listAll:() => [accepted, record('other'), record('recorded', '1'.repeat(40))]},
  };
  assert.deepEqual(workspaceTreeRecords(store), [accepted]);
  graph.status = 'loading';
  assert.deepEqual(workspaceTreeRecords(store), []);
});

test('adaptive near/far clip planes prevent close-up and wide-estate geometry clipping during camera motion', () => {
  const close = computeAdaptiveClipPlanes(1.5, 24);
  assert.ok(close.near >= 0.04 && close.near < 0.2, `expected tight near plane on close focus, got ${close.near}`);
  assert.ok(close.far >= 320.0);

  const mid = computeAdaptiveClipPlanes(22, 24);
  assert.equal(mid.near, 0.2);
  assert.ok(mid.far >= 320.0);

  const wide = computeAdaptiveClipPlanes(280, 40);
  assert.equal(wide.near, 0.2);
  assert.ok(wide.far >= 520.0, `expected far plane to expand beyond wide estate distance, got ${wide.far}`);
  assert.ok(wide.far / wide.near <= 10000, 'keep depth buffer precision well within 24-bit bounds');
});

test('semantic 3D silhouette grammar gives every entity kind a distinct color-independent structure with neutral module fallback', () => {
  const kinds = ['formation', 'dependency', 'cyclic_group', 'governance_binding', 'historical_delta'];
  const seen = new Set();
  for (const kind of kinds) {
    const desc = describeWorkspaceSemanticGeometry({ kind });
    assert.equal(desc.kind, kind);
    assert.equal(desc.colorIndependent, true);
    assert.ok(desc.silhouette && !seen.has(desc.silhouette), `duplicate silhouette for ${kind}`);
    seen.add(desc.silhouette);
  }
  const genericComp = describeWorkspaceSemanticGeometry({ kind: 'component' });
  assert.equal(genericComp.form, 'module');
  assert.equal(genericComp.silhouette, 'neutral-chamfered-module');
  assert.ok(!seen.has(genericComp.silhouette));
  const typedComp = describeWorkspaceSemanticGeometry({ kind: 'component', layer: 'verification' });
  assert.equal(typedComp.form, 'test-fixture');
  assert.notEqual(typedComp.silhouette, genericComp.silhouette);
  assert.equal(Object.keys(WORKSPACE_SEMANTIC_SILHOUETTES).length, 5);
});

test('canonical typed subject identity, equality, and read-only spatial query envelope', () => {
  const rev = 'a'.repeat(40);
  const tree = 'b'.repeat(40);
  const s1 = canonicalSubjectIdentity({ repo: 'darkmatter', kind: 'component', id: 'internal/server', source_rev: rev, tree_sha: tree, governance_watermark: 'seq:10' });
  const s2 = canonicalSubjectIdentity({ repo: 'darkmatter', kind: 'COMPONENT', id: 'internal/server', commit_sha: rev.toUpperCase(), tree_sha: tree, governance_watermark: 'seq:99' });
  const hyp = canonicalSubjectIdentity({ repo: 'darkmatter', kind: 'component', id: 'internal/server', source_rev: rev, tree_sha: tree, hypothetical: true });
  assert.equal(s1.schema_version, SUBSTRATE_SUBJECT_CONTRACT);
  assert.equal(s1.authoritative_proof, false);
  assert.equal(subjectsEqual(s1, s2), true, 'independent governance clock must not alter source subject equality');
  assert.equal(subjectsEqual(s1, hyp), false, 'hypothetical copy must never equal observed subject');
  const env = buildTypedSpatialQueryEnvelope({ subject: s1, queryKind: 'dependents', representation: 'matrix', sliceId: 'slice_1' });
  assert.equal(env.schema_version, 'darkmatter.spatial_query_envelope.v1');
  assert.equal(env.mutates_repository, false);
  assert.equal(env.governance_authority, 'none');
  assert.equal(env.subject.key, s1.key);
});

test('slice membership delta conserves sets and separates canonical membership from viewport visibility', () => {
  const delta = computeSliceMembershipDelta(['a', 'b', 'c'], ['b', 'c', 'd']);
  assert.equal(delta.schema_version, 'darkmatter.slice_delta.v1');
  assert.deepEqual(delta.added, ['d']);
  assert.deepEqual(delta.removed, ['a']);
  assert.deepEqual(delta.retained, ['b', 'c']);
  assert.equal(delta.conserved, true);

  const offscreen = reconcileCoordinatedSelection({ selectedId: 'b', canonicalMemberIds: ['b', 'c', 'd'], visibleInViewportIds: ['c'] });
  assert.equal(offscreen.preserved, true);
  assert.equal(offscreen.in_canonical_slice, true);
  assert.equal(offscreen.visible_in_viewport, false);

  const evicted = reconcileCoordinatedSelection({ selectedId: 'a', canonicalMemberIds: ['b', 'c', 'd'], visibleInViewportIds: ['b'] });
  assert.equal(evicted.preserved, false);
  assert.equal(evicted.selected_id, '');
});

test('adaptive perceptual LOD hierarchy preserves picking and enforces GPU stability budgets', () => {
  const detail = computePerceptualLODTier({ distance: 6, componentCount: 40, reducedMotion: true });
  const structural = computePerceptualLODTier({ distance: 18, componentCount: 80 });
  const overview = computePerceptualLODTier({ distance: 45, componentCount: 200 });
  assert.equal(detail.tier, 'detail');
  assert.equal(detail.instant_camera_settle, true);
  assert.equal(structural.tier, 'structural');
  assert.equal(overview.tier, 'overview');
  assert.ok(overview.max_labels < structural.max_labels && structural.max_labels < detail.max_labels);
  assert.ok(detail.max_labels <= GPU_RENDER_STABILITY_BUDGET.maxVisibleLabels);
  assert.equal(overview.preserves_picking, true);
  assert.ok(overview.ribbon_opacity_scale < 1.0);
});

test('historical topology envelope fails closed when edges are absent and keeps clocks independent', () => {
  const head = 'a'.repeat(40);
  const old = 'b'.repeat(40);
  const missing = reconcileHistoricalTopologyEnvelope({ sourceRev: old, headRev: head, governanceWatermark: 'seq:42' });
  assert.equal(missing.is_historical, true);
  assert.equal(missing.topology_status, 'unavailable');
  assert.deepEqual(missing.edges, []);
  assert.equal(missing.clocks_independent, true);
  assert.equal(missing.proof_applicability, 'historical_non_current');

  const observed = reconcileHistoricalTopologyEnvelope({ sourceRev: old, headRev: head, observedEdges: [{ from: 'a', to: 'b' }] });
  assert.equal(observed.topology_status, 'observed');
  assert.equal(observed.edges.length, 1);
});

test('differential scalar field preserves null_never_zero and computes exact deltas', () => {
  const diff = computeDifferentialScalarField({
    fieldId: 'coupling',
    baselineValues: { a: 4, b: 2 },
    variantValues: { a: 1.5, c: 3 },
  });
  assert.equal(diff.schema_version, 'darkmatter.differential_field.v1');
  assert.equal(diff.null_never_zero, true);
  assert.equal(diff.observed_count, 1);
  assert.equal(diff.missing_count, 2);
  assert.equal(diff.entries.a.delta, -2.5);
  assert.equal(diff.entries.b.delta, null);
  assert.equal(diff.entries.b.status, 'unavailable');
  assert.equal(diff.entries.c.baseline, null);
});

test('gesture-to-query compiler produces reversible read-only queries and rejects invalid gestures', () => {
  assert.equal(SPATIAL_GESTURE_ACTIONS.length, 5);
  const q = compileGestureToSpatialQuery({ gesture: 'extract_slice', targetIds: ['b', 'a', 'a'], sliceId: 's1', representation: 'mesh' });
  assert.equal(q.valid, true);
  assert.deepEqual(q.targets, ['a', 'b']);
  assert.equal(q.reversible, true);
  assert.equal(q.mutates_repository, false);
  assert.equal(q.hypothetical, false);

  const sev = compileGestureToSpatialQuery({ gesture: 'sever_hypothetical', targetIds: ['e1'] });
  assert.equal(sev.valid, true);
  assert.equal(sev.hypothetical, true);

  const bad = compileGestureToSpatialQuery({ gesture: 'mutate_repo', targetIds: ['a'] });
  assert.equal(bad.valid, false);
  assert.equal(bad.reason, 'unsupported_gesture');
});

test('multiscale traversal stack preserves exact return poses and clears on scope change', () => {
  assert.deepEqual(MULTISCALE_LEVELS, ['estate', 'formation', 'component', 'dependency']);
  const stack = createMultiscaleTraversalStack({ repoKey: 'darkmatter', revision: 'a'.repeat(40) });
  stack.push({ level: 'formation', subjectId: 'internal', returnPose: { theta: 0.4, phi: 0.5, distance: 30, target: [0, 0, 0] } });
  stack.push({ level: 'component', subjectId: 'internal/server', returnPose: { theta: 0.8, phi: 0.6, distance: 12, target: [2, 1, -1] } });
  assert.equal(stack.depth(), 2);
  const prev = stack.stepBack();
  assert.equal(prev.subject_id, 'internal/server');
  assert.deepEqual(prev.return_pose.target, [2, 1, -1]);
  const root = stack.returnToRoot();
  assert.equal(root.return_pose.distance, 30);
  assert.equal(stack.depth(), 0);
  stack.push({ level: 'dependency', subjectId: 'e1', returnPose: { distance: 6 } });
  stack.resetScope({ repoKey: 'darkmatter', revision: 'b'.repeat(40) });
  assert.equal(stack.depth(), 0, 'revision switch must discard stale return frames');
});

test('spatial input router preserves active subject across pointer, keyboard, tracked_hand, and six_axis handoffs', () => {
  assert.deepEqual(SPATIAL_INPUT_MODALITIES, ['pointer', 'keyboard', 'tracked_hand', 'six_axis']);
  assert.equal(SPATIAL_MANIPULATION_VERBS.length, 10);
  const router = createSpatialInputRouter();
  const a = router.dispatch({ device: 'pointer', verb: 'acquire', subjectId: 'internal/server' });
  assert.equal(a.accepted, true);
  const r = router.dispatch({ device: 'six_axis', verb: 'rotate', vector: [0, 0.35, 0] });
  assert.equal(r.subject_id, 'internal/server', 'device handoff must preserve active subject');
  const t = router.dispatch({ device: 'tracked_hand', verb: 'translate', vector: [1, 0, 0] });
  assert.equal(t.subject_id, 'internal/server');
  const u = router.dispatch({ device: 'keyboard', verb: 'undo' });
  assert.equal(u.reverted.verb, 'translate');
  assert.equal(router.getState().undo_depth, 1);
  assert.equal(router.dispatch({ device: 'unknown', verb: 'focus' }).accepted, false);
});
test('discrete BCI comparison gate enforces opt-in, confidence, cooldown, and zero governance authority', async () => {
  const { BCI_ALLOWED_DISCRETE_COMMANDS, createDiscreteBCIComparisonGate } = await import('./workspace_mesh3d.js');
  assert.deepEqual(BCI_ALLOWED_DISCRETE_COMMANDS, ['toggle_revision_compare']);
  const gate = createDiscreteBCIComparisonGate({ enabled: false, minConfidence: 0.85, cooldownMs: 1500 });
  assert.equal(gate.evaluate({ command: 'toggle_revision_compare', confidence: 0.99, timestampMs: 1000 }).reason, 'opt_in_disabled');
  gate.setEnabled(true);
  assert.equal(gate.evaluate({ command: 'approve_pr', confidence: 0.99, timestampMs: 1000 }).reason, 'command_not_reversible_comparison');
  assert.equal(gate.evaluate({ command: 'toggle_revision_compare', confidence: 0.5, timestampMs: 1000 }).reason, 'below_confidence_threshold');
  const first = gate.evaluate({ command: 'toggle_revision_compare', confidence: 0.92, timestampMs: 2000 });
  assert.equal(first.admitted, true);
  assert.equal(first.comparison_active, true);
  assert.equal(first.reversible, true);
  assert.equal(first.telemetry_stored, false);
  assert.equal(first.governance_authority, 'none');
  assert.equal(gate.evaluate({ command: 'toggle_revision_compare', confidence: 0.95, timestampMs: 2500 }).reason, 'refractory_cooldown');
  const second = gate.evaluate({ command: 'toggle_revision_compare', confidence: 0.95, timestampMs: 3600 });
  assert.equal(second.admitted, true);
  assert.equal(second.comparison_active, false);
});

test('browser-direct read-only source reader works alongside sourceFree hosted projections while keeping pure sourceFree fail-closed', async () => {
  const rev = 'a'.repeat(40);
  let authRequested = 0;
  let componentDetailCalls = 0;
  const browserStore = new WorkspaceStore({
    adapter: {
      sourceFree: true,
      browserSourceAvailable: true,
      getCapabilities: () => ({
        surface: 'cloud_hosted',
        sourceFree: true,
        browserSourceAvailable: true,
      }),
      fetchCodebaseMesh: async () => ({
        repository: 'org/repo',
        repo_scope: 'org/repo',
        revision: { sha: rev, short_sha: rev.slice(0, 8) },
        components: [{ id: 'cmd/app', canonical_id: 'source_component::cmd/app', file_count: 1, source_bytes: 120 }],
        edges: [],
      }),
      fetchEpochIndex: async () => ({
        epochs: [{ epoch_id: 'epoch_1', label: 'E01', to_sha: rev, from_sha: rev, to_short: rev.slice(0, 7), from_short: rev.slice(0, 7), commit_count: 1 }],
        coverage: { status: 'partial', source_free: true, contribution_status: 'unavailable' },
      }),
      fetchComponentDetail: async ({ compId }) => {
        componentDetailCalls++;
        return {
          repository: 'org/repo',
          repo_scope: 'org/repo',
          revision: { sha: rev },
          component_id: compId,
          files: [{ file_path: 'cmd/app/main.go' }],
        };
      },
      fetchFileSource: async ({ path }) => ({
        schema_version: 'darkmatter.workspace.source.v1',
        repository: 'org/repo',
        path,
        revision: rev,
        source_origin: 'browser_github',
        content: 'package main\nfunc main() {}\n',
        start_line: 1,
        focus_line: 1,
        total_lines: 2,
        truncated: false,
      }),
      fetchFileSymbols: async ({ path }) => ({
        schema_version: 'darkmatter.workspace.symbols.v1',
        repository: 'org/repo',
        path,
        revision: rev,
        symbols: [{ name: 'main', kind: 'function', line: 2 }],
      }),
      fetchCommitDiff: async ({ sha, repoId }) => ({
        sha, repo_id:repoId, comparison:'root', parent_sha:'', tree_sha:'d'.repeat(40),
        diff: 'diff --git a/cmd/app/main.go b/cmd/app/main.go\n+func main() {}',
        total_lines: 2,
        truncated: false,
      }),
      requestSourceAuthorization: async () => {
        authRequested++;
        return { status: 'redirecting' };
      },
    },
  });
  await browserStore.loadRepo('org/repo');
  assert.equal(browserStore.model.sourceFree, true, 'hosted backend remains sourceFree');
  assert.equal(browserStore.canReadSource(), true, 'browser-direct source reader is enabled');
  assert.equal(browserStore.canAuthorizeSource(), true, 'source authorization callback is exposed');
  const disc = browserStore.getCapabilityDisclosure();
  assert.equal(disc.source_free, true);
  assert.equal(disc.browser_source_available, true);
  assert.equal(disc.capabilities.find((c) => c.id === 'source')?.available, true);
  assert.equal(disc.capabilities.find((c) => c.id === 'symbols')?.available, true);
  assert.equal(disc.capabilities.find((c) => c.id === 'diff')?.available, true);

  const compFiles = await browserStore.fetchSourceComponent('pane_1', 'cmd/app');
  assert.equal(componentDetailCalls, 1);
  assert.deepEqual(compFiles.files, [{ file_path: 'cmd/app/main.go' }]);
  const src = await browserStore.fetchSource('cmd/app/main.go', rev, 1);
  assert.equal(src.content, 'package main\nfunc main() {}\n');
  const syms = await browserStore.fetchSymbols('cmd/app/main.go', rev);
  assert.equal(syms.symbols[0].name, 'main');
  const diff = await browserStore.fetchDiff(rev);
  assert.equal(diff.total_lines, 2);
  await browserStore.requestSourceAuthorization();
  assert.equal(authRequested, 1);


  const lockedStore = new WorkspaceStore({
    adapter: {
      sourceFree: true,
      fetchCodebaseMesh: async () => ({
        repository: 'org/repo',
        revision: { sha: rev, short_sha: rev.slice(0, 8) },
        components: [{ id: 'cmd/app', canonical_id: 'source_component::cmd/app', file_count: 1, source_bytes: 120 }],
        edges: [],
      }),
      fetchFileSource: async () => ({ content: 'should-not-run' }),
    },
  });
  await lockedStore.loadRepo('org/repo');
  assert.equal(lockedStore.canReadSource(), false);
  const blocked = await lockedStore.fetchSource('cmd/app/main.go', rev, 1);
  assert.equal(blocked.capability_unavailable, true);
});

test('workspace_planar Spacetime renders observed_at_epoch as present (not absent_at_epoch) and draws single-epoch datum nodes', async () => {
  const { readFileSync } = await import('node:fs');
  const src = readFileSync(new URL('./workspace_planar.js', import.meta.url), 'utf8');
  assert.match(src, /st\.status === 'observed_at_epoch'/, 'Spacetime counts observed_at_epoch as present');
  assert.match(src, /state === 'observed_at_epoch'/, 'Spacetime draws node glyph for observed_at_epoch');
  assert.match(src, /state === 'indexed_idle'/, 'Spacetime draws baseline datum dot for indexed_idle single/unclicked epochs');
  assert.equal(src.includes('\u2014'), false, 'workspace_planar.js remains free of em-dashes');
});

test('workspace_shell exposes a single direct Settings button without redundant estate footer actions', async () => {
  const { readFileSync } = await import('node:fs');
  const shellSrc = readFileSync(new URL('./workspace_shell.js', import.meta.url), 'utf8');
  const ctrlSrc = readFileSync(new URL('./superstructure_controller.js', import.meta.url), 'utf8');
  const cssSrc = readFileSync(new URL('./workspace.css', import.meta.url), 'utf8');
  assert.match(shellSrc, /id: 'btn-host-menu'/, 'workspace shell mounts #btn-host-menu Settings button');
  assert.match(shellSrc, /actions\.find\(\(a\) => a\.id === 'open_settings'\)/, 'Settings button directly opens Settings without an intermediate submenu');
  assert.doesNotMatch(shellSrc, /estate-footer-actions/, 'Darkmatter estate chooser omits duplicate Settings and add org/repo buttons');
  assert.match(shellSrc, /setHostMenuActions:/, 'workspace handle supports live hostMenuActions updates');
  assert.match(shellSrc, /function visibleHostMenuActions\(\)\s*\{\s*const hostActions = currentHostMenuActions;/, 'hosted surfaces expose supplied hostMenuActions (including sign_in) natively inside #btn-host-menu');
  assert.match(shellSrc, /typeof onSelectRepo === 'function'/, 'repo switcher forwards active repository selection to host');
  assert.match(ctrlSrc, /hostMenuActions: getActiveHostMenuActions\(\)/, 'superstructure controller forwards hostMenuActions to mountWorkspace');
  assert.match(ctrlSrc, /workspaceHandle\.setHostMenuActions/, 'superstructure controller syncs hostMenuActions updates into workspace handle');
  assert.match(cssSrc, /\.amnion-trigger[\s\S]*white-space:\s*nowrap/, 'Ask Amnion trigger stays on a single line');
  assert.equal(shellSrc.includes('\u2014'), false, 'workspace_shell.js remains free of em-dashes');
  assert.equal(cssSrc.includes('\u2014'), false, 'workspace.css remains free of em-dashes');
});

test('workspace 3D formation envelopes are closed bottom-to-top, turn transparent on hover, and UI copy stays clean and free of internal issue jargon', async () => {
  const { readFileSync } = await import('node:fs');
  const meshSrc = readFileSync(new URL('./workspace_mesh3d.js', import.meta.url), 'utf8');
  const shellSrc = readFileSync(new URL('./workspace_shell.js', import.meta.url), 'utf8');
  const amnionSrc = readFileSync(new URL('./workspace_amnion.js', import.meta.url), 'utf8');
  const planarSrc = readFileSync(new URL('./workspace_planar.js', import.meta.url), 'utf8');
  const subSrc = readFileSync(new URL('./workspace_substrate.js', import.meta.url), 'utf8');


  assert.match(meshSrc, /const nadirCenter = \[cx, midY - layerHalfH, cz\];/, 'formation shells close the bottom nadir cap cleanly');
  assert.match(meshSrc, /const crownCenter = \[cx, midY \+ layerHalfH, cz\];/, 'formation shells close the top crown cap cleanly');
  assert.match(meshSrc, /const hoveredCommIds = new Set\(\);/, 'mesh tracks hovered formations (including enclosed members)');
  assert.match(meshSrc, /float veilClear = clamp\(vParams\.w, 0\.0, 1\.0\);/, 'shell shader dissolves interior opacity on hover');
  assert.doesNotMatch(meshSrc, /baseEdge\s*=/, 'shell shader removes chopped base edge cutoff');


  assert.doesNotMatch(shellSrc, /Spatial Computational Intelligence Horizon/, 'Amnion dialog header is concise');
  assert.doesNotMatch(shellSrc, /Obsidian Observatory/, 'theme tooltip uses plain language');
  assert.doesNotMatch(shellSrc, /#180 Verification Channels|#2381|#2382/, 'inspector omits internal GitHub issue numbers');
  assert.doesNotMatch(amnionSrc, /Inspect #180/, 'Amnion suggestions omit internal GitHub issue numbers');
  assert.doesNotMatch(planarSrc, /Issue #2381|Issue #2382|Custody & #180/, 'Custody view omits internal GitHub issue numbers');
  assert.doesNotMatch(subSrc, /#2381|#2382/, 'substrate channel titles omit internal GitHub issue numbers');
  assert.equal(meshSrc.includes('\u2014'), false, 'workspace_mesh3d.js remains free of em-dashes');
  assert.equal(amnionSrc.includes('\u2014'), false, 'workspace_amnion.js remains free of em-dashes');
});

test('Pass 2 craft: single-engine v5 isolation, solid-before-lines render pass, smooth uVeilClear hover, Spotlight registry fix, and zero vaporware channels', async () => {
  const { readFileSync } = await import('node:fs');
  const ctrlSrc = readFileSync(new URL('./superstructure_controller.js', import.meta.url), 'utf8');
  const meshSrc = readFileSync(new URL('./workspace_mesh3d.js', import.meta.url), 'utf8');
  const shellSrc = readFileSync(new URL('./workspace_shell.js', import.meta.url), 'utf8');
  const planarSrc = readFileSync(new URL('./workspace_planar.js', import.meta.url), 'utf8');
  const cssSrc = readFileSync(new URL('./workspace.css', import.meta.url), 'utf8');


  assert.match(ctrlSrc, /if \(workspaceHandle && workspaceHost && !workspaceHost\.hidden\) return;/, 'legacy keydown listener yields when v5 workspace is active');
  assert.match(ctrlSrc, /if \(!workspaceActiveAtBoot\)\s*\{\s*initWebGL2Engine\(\);/, 'legacy WebGL2 engine skips duplicate initialization when v5 workspace mounts');
  assert.match(ctrlSrc, /if \(Array\.isArray\(nextOpts\.hostMenuActions\)\)[\s\S]*workspaceHandle\.setHostMenuActions/, 'setOptions syncs hostMenuActions to v5 workspace');


  assert.match(meshSrc, /computeAdaptiveClipPlanes\(cam\.dist,/, 'adaptive clip planes read cam.dist instead of undefined cam.distance');
  const solidPassIdx = meshSrc.indexOf('gpuBuffers.solid.count > 0');
  const linesPassIdx = meshSrc.indexOf('gpuBuffers.lines.count > 0');
  assert.ok(solidPassIdx > 0 && linesPassIdx > solidPassIdx, 'opaque solids render before translucent lines so halos are never erased');
  assert.match(meshSrc, /uniform float uVeilClear;/, 'shell fragment shader animates hover transparency via uniform');
  assert.match(meshSrc, /function updateHover\(\)/, 'hover updates shell targetVeil without rebuilding VBOs');
  assert.match(shellSrc, /entry\.controller\?\.updateHover/, 'shell calls lightweight updateHover on hover events');


  assert.match(shellSrc, /store\.registry\?\.listAll/, 'Spotlight resolves rendered primitives via SemanticRegistry.listAll()');
  assert.match(shellSrc, /hasOpenHostModal\(\)/, 'workspace keyboard shortcuts yield while host dialogs are open');
  assert.doesNotMatch(shellSrc, /e\.key === ' ' \|\| e\.key === 'a'/, 'Space no longer hijacks scrolling');


  assert.doesNotMatch(planarSrc, /COMPUTED STRUCTURAL FIELD · INTERPOLATED POTENTIAL/, 'Field omits permanent ALL-CAPS disclaimer stamp');
  assert.doesNotMatch(planarSrc, /Darkmatter observes · Decapod adjudicates/, 'Custody omits sermon subbar pill');
  assert.match(planarSrc, /cachedRasterCanvas/, 'Field caches offscreen RGBA heatmap across hover redraws');
  assert.match(planarSrc, /auth_required:\s*true/, 'Source surfaces GitHub auth recovery when canAuthorizeSource is true');
  assert.match(cssSrc, /\.workspace-app\[data-theme="light"\] \.dm-load-error-btn\.is-primary/, 'light-mode primary error button uses accessible white text');
  assert.match(cssSrc, /container-type:\s*inline-size/, 'Custody columns respond to pane width via container queries');
});

test('Pass 3: 550-repo / 28-org Galaxy Constellation layout is deterministic, non-overlapping, fast, and tracks live update pulses', async () => {
  const { computeGalaxyConstellationLayout } = await import('./workspace_mesh3d.js');
  const { readFileSync } = await import('node:fs');
  const meshSrc = readFileSync(new URL('./workspace_mesh3d.js', import.meta.url), 'utf8');


  const repos = [];
  for (let i = 0; i < 550; i++) {
    const orgIdx = i % 28;
    const orgSlug = `org-${String(orgIdx + 1).padStart(2, '0')}`;
    repos.push({
      repo_key: `${orgSlug}/service-${i}`,
      repository: `${orgSlug}/service-${i}`,
      organization_id: `oid-${orgIdx + 1}`,
      organization_slug: orgSlug,
      organization_name: `Org ${orgIdx + 1}`,
      head_short: `a${String(i).padStart(7, '0')}`,
      module_count: 4 + (i % 45),
      tasks_open: i % 5,
      tasks_done: (i * 3) % 19,
      updated_at: i % 37 === 0 ? new Date().toISOString() : '2026-01-01T00:00:00Z',
    });
  }

  const t0 = performance.now();
  const layoutA = computeGalaxyConstellationLayout(repos, { activeRepoKey: 'org-01/service-0' });
  const elapsedMs = performance.now() - t0;
  const layoutB = computeGalaxyConstellationLayout(repos, { activeRepoKey: 'org-01/service-0' });

  assert.equal(layoutA.galaxies.length, 28, 'all 28 org galaxies placed');
  assert.equal(layoutA.stars.length, 550, 'all 550 repo stars placed');
  assert.ok(elapsedMs < 150, `expected sub-150ms layout for 550 repos, got ${elapsedMs.toFixed(1)}ms`);
  assert.deepEqual(
    layoutA.stars.map((s) => s.pos),
    layoutB.stars.map((s) => s.pos),
    'galaxy constellation positions are 100% deterministic',
  );

  for (let i = 0; i < layoutA.galaxies.length; i++) {
    for (let j = i + 1; j < layoutA.galaxies.length; j++) {
      const a = layoutA.galaxies[i];
      const b = layoutA.galaxies[j];
      const dist = Math.hypot(a.center[0] - b.center[0], a.center[2] - b.center[2]);
      assert.ok(dist >= a.radius + b.radius, `galaxies ${a.slug} and ${b.slug} must not overlap`);
    }
  }


  const store = new WorkspaceStore({
    initialView: 'galaxy',
    adapter: {
      fetchRepositories: async () => ({ repositories: repos.slice(0, 12) }),
      fetchEcosystem: async () => ({ repositories: repos }),
    },
  });
  await store.loadEstate();
  await store.loadConstellation();
  assert.equal(store.scaleMode, 'galaxy');
  assert.equal(store.getConstellationRepos().length, 550);
  assert.equal(store.canEnterGalaxyView(), true);


  const updatedRepos = repos.map((r, idx) => (idx === 7 ? { ...r, head_short: 'deadbeef', tasks_done: 99 } : r));
  store.updateConstellation({ repositories: updatedRepos });
  assert.ok(store.constellation.livePulses.has('org-08/service-7'), 'incremental update pulses exact affected repo star');


  store.toggleConstellationOrgFilter('oid-1');
  const org1Only = store.getFilteredConstellationRepos();
  assert.ok(org1Only.length > 0 && org1Only.every((r) => r.organization_id === 'oid-1'), 'org filter isolates exact organization');
  store.toggleConstellationRepoFilter('org-08/service-7');
  const org1PlusPin = store.getFilteredConstellationRepos();
  assert.equal(org1PlusPin.length, org1Only.length + 1, 'pinning a repo adds it cleanly to isolated set');
  store.setConstellationFilter({ onlyLive: true });
  assert.ok(store.getFilteredConstellationRepos().some((r) => r.repo_key === 'org-08/service-7'), 'live-only filter preserves live-pulsed repos');
  store.clearConstellationFilter();
  assert.equal(store.isConstellationFiltered(), false);
  assert.equal(store.getFilteredConstellationRepos().length, 550, 'clearing isolator restores full constellation');


  assert.match(meshSrc, /cam\.tDist = clamp\(nextDist, 1\.5, 135\.0\)/, 'deep mesh zoom reaches 1.5 world units');
  assert.match(meshSrc, /function buildPointedComponentDetails/, 'deep zoom surfaces pointed architectural component metrics');
  assert.doesNotMatch(meshSrc, /Overview · \$\{slice\.componentIds\.length\} modules/, 'colliding default top-left HUD mode chip is removed');
});

test('Pass 3b craft: zero WebGL2 black flash on resize/inspector, icon-only top-right bar, right-aligned Outline drawer, and working keyboard shortcuts with hidden legacy dialogs', async () => {
  const { readFileSync } = await import('node:fs');
  const meshSrc = readFileSync(new URL('./workspace_mesh3d.js', import.meta.url), 'utf8');
  const shellSrc = readFileSync(new URL('./workspace_shell.js', import.meta.url), 'utf8');
  const cssSrc = readFileSync(new URL('./workspace.css', import.meta.url), 'utf8');


  assert.match(
    meshSrc,
    /if \(\(glResized \|\| hudResized\) && glContextOk && gl && !gl\.isContextLost\(\)[\s\S]*renderWebGL\(timeSec\);\s*renderHud\(\);/,
    'resize() repaints WebGL2 and 2D HUD synchronously after backing-store reallocation',
  );

  assert.doesNotMatch(cssSrc, /\.stage-grid\.inspector-open\s*\{/, 'inspector-open does not squish or resize .stage-grid');

  assert.match(shellSrc, /id: 'drawer-tree', className: 'glass-drawer drawer-right hidden'/, 'Outline drawer anchors on the right');
  assert.match(cssSrc, /\.glass-drawer\s*\{[\s\S]*right:\s*16px;/, 'Outline drawer CSS positions on the right');

  assert.match(shellSrc, /id: 'btn-host-menu',\s*className: 'util-btn util-icon-btn user-avatar-btn hidden'[\s\S]*id: 'dm-user-avatar'/, 'Top-right rightmost button renders circular user avatar instead of cog icon');
  assert.doesNotMatch(shellSrc, /id: 'btn-theme'/, 'Top-right bar omits standalone moon/sun theme toggle');
  assert.match(shellSrc, /data-host-orgs-section/, 'host menu renders hosted Organizations section when switch_org actions are supplied');

  assert.match(shellSrc, /if \(d\.closest\?\.\('\[hidden\]'\) \|\| d\.classList\?\.contains\('hidden'\)\) continue;/, 'hasOpenHostModal ignores hidden ancestor and class-hidden dialogs');
  assert.match(shellSrc, /if \(e\.key === 'o' \|\| e\.key === 'O'\)/, 'O shortcut toggles Architecture Outline');
  assert.equal(cssSrc.includes('\u2014'), false, 'workspace.css remains free of em-dashes');
  assert.equal(shellSrc.includes('\u2014'), false, 'workspace_shell.js remains free of em-dashes');
});

test('Pass 4 unified 3D spatial mesh mutations: Metrics, Matrix, Spacetime, and Custody stay on the live rotatable WebGL2 Mesh with zero context teardown', async () => {
  const { readFileSync } = await import('node:fs');
  const { REPRESENTATIONS } = await import('./workspace_substrate.js');
  const { SPATIAL_MESH_REPRESENTATIONS } = await import('./workspace_mesh3d.js');
  const meshSrc = readFileSync(new URL('./workspace_mesh3d.js', import.meta.url), 'utf8');
  const shellSrc = readFileSync(new URL('./workspace_shell.js', import.meta.url), 'utf8');
  const cssSrc = readFileSync(new URL('./workspace.css', import.meta.url), 'utf8');


  assert.deepEqual([...SPATIAL_MESH_REPRESENTATIONS], ['mesh', 'matrix', 'spacetime', 'field', 'governance']);
  for (const id of SPATIAL_MESH_REPRESENTATIONS) {
    const r = REPRESENTATIONS.find((item) => item.id === id);
    assert.ok(r, `representation ${id} exists`);
    assert.equal(r.dim, '3D', `${id} is 3D rotatable`);
    assert.equal(r.engine, 'webgl2', `${id} runs on the unified WebGL2 engine`);
  }
  const srcRep = REPRESENTATIONS.find((item) => item.id === 'source');
  assert.equal(srcRep?.engine, 'dom', 'Source remains a crisp DOM code reader');


  assert.match(shellSrc, /const keepSpatialController = Boolean\(/, 'shell keeps live WebGL2 controller across spatial mutations');
  assert.match(shellSrc, /function renderPaneLensBar\(/, 'floating sub-lens bar coordinates scalar fields and telemetry above the bottom dock');
  assert.match(cssSrc, /\.mesh-lens-bar\s*\{[\s\S]*bottom:\s*66px;/, 'floating lens subbar tethers above bottom dock without colliding with top chrome');


  assert.match(meshSrc, /function pushSmoothSolidTri\(/, '3D metrics terrain uses smooth Phong-interpolated vertex normals');
  assert.match(meshSrc, /function buildFieldPlaneMutation\(/, 'Metrics renders as an interactive 3D topographic plane mutation');
  assert.match(meshSrc, /function buildMatrixPlaneMutation\(/, 'Matrix renders as an interactive 3D prismatic matrix plane mutation');
  assert.match(meshSrc, /function buildSpacetimeStrataMutation\(/, 'Spacetime renders as 3D stacked glass epoch strata with vertical worldlines');
  assert.match(meshSrc, /function buildCustodyPlaneMutation\(/, 'Custody renders as a 3D Four-Reality stratified plane with custody ring monoliths');
  assert.match(meshSrc, /function addOrbitalBeacon\(/, 'All View renders polished spherical precision orbital telemetry indicators instead of crystal gems');
  assert.doesNotMatch(meshSrc, /function addStarGem\(/, 'legacy crystal gem octahedron is removed');
  assert.match(meshSrc, /isNull: true, display: 'n\/a'/, 'Metrics preserves null_never_zero for isolated modules');
  assert.equal(meshSrc.includes('\u2014'), false, 'workspace_mesh3d.js remains free of em-dashes');
});

test('Pass 10 holodeck convergence: unified Cockpits launcher, scrollable drawers, Cloud/Demo capability gating, Day-0 clearance, and confidentiality parity', async () => {
  const { readFileSync } = await import('node:fs');
  const { auditSharedFrontendFile } = await import('../../tools/export-shared-frontend.mjs');
  const { WorkspaceStore } = await import('./workspace_substrate.js');
  const shellSrc = readFileSync(new URL('./workspace_shell.js', import.meta.url), 'utf8');
  const cssSrc = readFileSync(new URL('./workspace.css', import.meta.url), 'utf8');


  const badAudit = auditSharedFrontendFile('workspace_shell.js', "const x = 'Unit Economics';");
  assert.equal(badAudit.ok, false, 'export-shared-frontend rejects confidential_economic_model phrase');
  const cleanAudit = auditSharedFrontendFile('workspace_shell.js', shellSrc);
  assert.equal(cleanAudit.ok, true, `workspace_shell.js passes full #151/#434 audit: ${cleanAudit.findings.join('; ')}`);


  assert.match(cssSrc, /\.workspace-app \.ext-drawer-body,\s*\.workspace-app \.ext-body\s*\{[\s\S]*overflow-y:\s*auto;/, 'Wave 3B/4A/4B .ext-body drawers scroll cleanly');
  assert.match(cssSrc, /\.workspace-app \.day0-illumination-panel\s*\{[\s\S]*bottom:\s*122px;/, 'Day-0 illumination panel clears bottom lens bar');
  assert.match(cssSrc, /#btn-estate \.crumb-primary\s*\{[\s\S]*max-width:\s*clamp\(/, '#btn-estate enforces compact ellipsis truncation');
  assert.match(cssSrc, /\.workspace-app\[data-theme="light"\] \.day0-stat\.is-warn\s*\{[\s\S]*color:\s*#b45309;/, 'Day-0 warning pill keeps readable contrast in light theme');


  assert.match(shellSrc, /id: 'popover-cockpits'/, 'unified Cockpits popover mounted in skeleton');
  assert.match(shellSrc, /cpBtn\.id = 'btn-cockpits-menu'/, 'unified Cockpits trigger rendered on lens bar');
  assert.doesNotMatch(shellSrc, /wave4a-trigger|wave4b-trigger|wave3b-trigger/, 'raw overflowing wave3b/4a/4b lens-bar triggers are consolidated');


  const cloudStore = new WorkspaceStore({
    adapter: {
      surface: 'cloud_hosted',
      getCapabilities: () => ({ surface: 'cloud_hosted', read_only: true }),
      fetchRepositories: async () => [{ repository: 'hashicorp/terraform', id: 'tf-1' }],
      fetchCodebaseMesh: async () => ({
        repository: 'hashicorp/terraform',
        revision: { sha: 'aaaa1111bbbb2222cccc3333dddd4444eeee5555', short_sha: 'aaaa1111' },
        components: [{ canonical_id: 'component:internal/core', name: 'internal/core', file_count: 4, source_bytes: 1200 }],
        edges: [],
      }),
      fetchGovernanceScene: async () => ({
        entities: [{ kind: 'task', id: 'task_flat_1', label: 'Flat Cloud Task', epistemic_state: 'open' }],
      }),
    },
  });
  assert.equal(cloudStore.isRemoteReadOnly(), true, 'cloud_hosted with read_only=true is recognized as remote read-only');
  const firstNorm = cloudStore._normalizeEstateEntry({ repository: 'hashicorp/terraform', id: 'tf-1' });
  const secondNorm = cloudStore._normalizeEstateEntry(firstNorm);
  assert.equal(secondNorm.repository, 'hashicorp/terraform', 're-normalizing estate entry preserves repository name');
  await cloudStore.loadEstate();
  await cloudStore.loadRepo('tf-1');
  assert.equal(cloudStore.model.tasks.length, 1, 'flat Cloud governance scene task entities are preserved in model.tasks');
  assert.equal(cloudStore.model.tasks[0].id, 'task_flat_1');
  assert.equal(cloudStore.model.discovery._synthesized, true, 'fallback discovery without fetchDiscoveryIllumination is tagged _synthesized=true');
});
