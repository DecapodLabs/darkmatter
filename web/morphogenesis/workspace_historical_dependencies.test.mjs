import assert from 'node:assert/strict';
import test from 'node:test';
import { SliceEngine, WorkspaceStore } from './workspace_substrate.js';
import { executeAmnionDirective, followHistoricalAmnionCitation } from './workspace_amnion.js';

const old = '1'.repeat(40);
const empty = '2'.repeat(40);
const head = '3'.repeat(40);
const tree = '4'.repeat(40);
const repository = 'fixture';
const epochs = [{ epoch_id: 'old', to_sha: old }, { epoch_id: 'empty', to_sha: empty }];
const component = (id) => ({ id, canonical_id: `${repository}::codebase_component::${id}`, file_count: 1 });
const components = ['entry', 'blue', 'green'].map(component);
const row = (to) => ({
  from: 'entry', to, from_canonical_id: component('entry').canonical_id, to_canonical_id: component(to).canonical_id,
  edge_kind: 'import', basis: 'explicit_fk', weight: 1, evidence_refs: [`entry/${to}.go`],
});
const mesh = (rev, edges, scope = repository) => ({
  repository, repo_scope: scope, revision: { sha: rev, tree_sha: tree },
  components, edges, coverage: { edge_status: edges.length ? 'recorded' : 'none_recorded' },
});
function detail(epochId, absent = '') {
  return {
    epoch_id: epochId,
    architecture_transformation: {
      revision_sha: epochs.find((epoch) => epoch.epoch_id === epochId).to_sha,
      component_states: Object.fromEntries(components.map(({ id }) => [
        id, {
          canonical_id: component(id).canonical_id,
          status: id === absent ? 'absent_at_epoch' : 'existing',
          files_at_epoch: id === absent ? 0 : 1,
        },
      ])),
    },
  };
}

async function fixture(options = {}) {
  const requests = [];
  const store = new WorkspaceStore({ adapter: {
    async fetchCodebaseMesh(params) {
      requests.push(['mesh', params]);
      return options.fetchMesh ? options.fetchMesh(params) : params.rev === old ? mesh(old, [row('blue')]) : mesh(empty, []);
    },
    async fetchEpochDetail(params) {
      requests.push(['epoch', params]);
      return options.fetchDetail ? options.fetchDetail(params) : detail(params.epochId);
    },
  } });
  store._assembleCorpus = async (repoKey) => ({
    repo_key: repoKey, repository, head_sha: head, mesh: options.headMesh || mesh(head, [row('green')]),
    history_epochs: { epochs },
  });
  await store.loadRepo('fixture');
  return { store, requests };
}

function names(view) {
  return view.edges.map((e) => `${e.from}->${e.to}`);
}

test('epoch observation uses the exact historical pair and never the HEAD graph', async () => {
  const { store, requests } = await fixture();
  assert.deepEqual(names(store.model), ['entry->green']);
  await store.setPaneEpoch('pane_1', 'old');
  const observation = store.getPaneHistoricalDependencies('pane_1');
  assert.equal(observation.revision, old);
  assert.deepEqual(names(observation), ['entry->blue']);
  assert.deepEqual(requests.map(([kind, { epochId, rev, pinnedHead }]) => [kind, epochId || rev, pinnedHead]), [
    ['epoch', 'old', head], ['mesh', old, head],
  ]);
  const record = store.historicalDependencyRecord('pane_1', observation.edges[0], observation);
  assert.equal(record.revision_clock.source_rev, old);
  assert.deepEqual(store._selectionEvidenceRefs(record), ['entry/blue.go']);
  assert.equal(record.drilldown_available, undefined);
});

test('observed empty edges are distinct from wrong identity or unavailable coverage', async () => {
  const { store } = await fixture();
  await store.setPaneEpoch('pane_1', 'empty');
  assert.deepEqual(store.getPaneHistoricalDependencies('pane_1'), { status: 'observed', revision: empty, edges: [] });
  for (const response of [mesh(head, [row('green')]), mesh(old, [row('blue')], 'foreign'), {
    ...mesh(old, []), coverage: { edge_status: 'source_unavailable' },
  }]) {
    const { store: mismatch } = await fixture({ fetchMesh: () => response });
    await mismatch.setPaneEpoch('pane_1', 'old');
    assert.deepEqual(mismatch.getPaneHistoricalDependencies('pane_1'), { status: 'unavailable', revision: old, edges: [] });
  }
});

test('an observed edge needs both exact endpoints present in the selected epoch and slice', async () => {
  const { store } = await fixture({ fetchDetail: () => detail('old', 'blue') });
  await store.setPaneEpoch('pane_1', 'old');
  assert.deepEqual(names(store.getPaneHistoricalDependencies('pane_1')), []);
  const { store: subset } = await fixture();
  await subset.setPaneEpoch('pane_1', 'old');
  subset.addSlice(SliceEngine.createNeighborhoodSlice(subset.model, 'green', 1, 'both'));
  assert.deepEqual(names(subset.getPaneHistoricalDependencies('pane_1')), []);
});

test('a late response cannot replace a newer epoch or reappear after returning to HEAD', async () => {
  let release;
  let started;
  const pending = new Promise((resolve) => { release = resolve; });
  const fetching = new Promise((resolve) => { started = resolve; });
  const { store } = await fixture({ fetchMesh(params) {
    if (params.rev === old) {
      started(params.signal);
      return pending;
    }
    return mesh(empty, []);
  } });
  const first = store.setPaneEpoch('pane_1', 'old');
  const signal = await fetching;
  assert.equal(store.getPaneHistoricalDependencies('pane_1').status, 'loading');
  await store.setPaneEpoch('pane_1', 'empty');
  assert.equal(signal.aborted, true);
  assert.equal(store.getPane('pane_1').epochId, 'empty');
  await store.setPaneEpoch('pane_1', null);
  release(mesh(old, [row('blue')]));
  assert.equal(await first, null);
  assert.equal(store.getEpochDetail('old'), null);
  assert.equal(store.getPaneHistoricalDependencies('pane_1'), null);
});

test('saved replay re-observes the graph and keeps the historical edge and its source references', async () => {
  const { store, requests } = await fixture();
  await store.setPaneEpoch('pane_1', 'old');
  const observed = store.selectSubject('dependency_edge', 'entry->blue:import', 'pane_1');
  assert.equal(observed.revision_clock.source_rev, old);
  const saved = await store.saveInvestigation('Scoped history');
  await store.restoreInvestigation(saved.id);
  assert.equal(store.selectedRecord.revision_clock.source_rev, old);
  assert.deepEqual(store._selectionEvidenceRefs(store.selectedRecord), ['entry/blue.go']);
  assert.equal(requests.filter(([kind, params]) => kind === 'mesh' && params.rev === old).length, 2);
});

test('historical matrix draws and replays the recorded cells with exact evidence', async () => {
  const linked = row('blue');
  const second = { ...linked, edge_kind: 'spec_ref', weight: 2, evidence_refs: ['spec/blue.md'] };
  const { store } = await fixture({ fetchMesh: () => mesh(old, [linked, second]) });
  await store.setPaneEpoch('pane_1', 'old');
  store.setPaneRepresentation('pane_1', 'matrix');
  const matrix = store.getPaneHistoricalMatrix('pane_1');
  assert.equal(matrix.revision, old);
  assert.equal(matrix.order.cells.length, 1);
  const [cell] = matrix.order.cells;
  assert.deepEqual([cell.from, cell.to, cell.weight, cell.isSdp], ['entry', 'blue', 3, false]);
  assert.ok(matrix.order.indexById.get('blue') < matrix.order.indexById.get('entry'));
  const record = store.selectSubject('matrix_cell', cell.historicalId, 'pane_1');
  assert.equal(record.revision_clock.source_rev, old);
  assert.equal(record.revision_clock.governance_rev, null);
  assert.deepEqual(record.subject_refs.filter((ref) => ref.startsWith('edge:')), [
    'edge:entry->blue:import', 'edge:entry->blue:spec_ref',
  ]);
  assert.deepEqual(store._selectionEvidenceRefs(record), ['entry/blue.go', 'spec/blue.md']);
  const saved = await store.saveInvestigation('Historical matrix cell');
  await store.restoreInvestigation(saved.id);
  assert.equal(store.selectedRecord.primitive_id, record.primitive_id);
  assert.deepEqual(store._selectionEvidenceRefs(store.selectedRecord), ['entry/blue.go', 'spec/blue.md']);
});

test('historical matrix excludes mismatched component identity and retains a genuinely empty graph', async () => {
  const oldDetail = detail('old');
  oldDetail.architecture_transformation.component_states.blue.canonical_id = 'another-observation';
  const { store } = await fixture({ fetchDetail: ({ epochId }) => epochId === 'old' ? oldDetail : detail(epochId) });
  await store.setPaneEpoch('pane_1', 'old');
  store.setPaneRepresentation('pane_1', 'matrix');
  const oldMatrix = store.getPaneHistoricalMatrix('pane_1');
  assert.equal(oldMatrix.components.has('blue'), false);
  assert.deepEqual(oldMatrix.order.cells, []);
  assert.equal(store.selectSubject('component_node', 'blue', 'pane_1'), null);
  await store.setPaneEpoch('pane_1', 'empty');
  const emptyMatrix = store.getPaneHistoricalMatrix('pane_1');
  assert.equal(emptyMatrix.status, 'observed');
  assert.equal(emptyMatrix.revision, empty);
  assert.equal(emptyMatrix.order.orderedIds.length, 3);
  assert.deepEqual(emptyMatrix.order.cells, []);
});

test('historical matrix recomputes cycle membership within the displayed slice', async () => {
  const forward = { ...row('blue'), in_cycle: true };
  const reverse = {
    ...row('entry'), from: 'blue', from_canonical_id: component('blue').canonical_id, in_cycle: true,
  };
  const fringe = { ...row('green'), in_cycle: true };
  const { store } = await fixture({ fetchMesh: () => mesh(old, [forward, reverse, fringe]) });
  await store.setPaneEpoch('pane_1', 'old');
  const matrix = store.getPaneHistoricalMatrix('pane_1');
  assert.equal(matrix.order.cells.find(({ to }) => to === 'green').isScc, false);
  assert.equal(matrix.order.cells.filter((cell) => cell.isScc).length, 2);
  assert.deepEqual(matrix.order.sccBlocks[0].members, ['blue', 'entry']);
});

test('a historical cut opens an independent pinned Matrix and recomputes the saved experiment', async () => {
  const { store } = await fixture();
  await store.setPaneEpoch('pane_1', 'old');
  store.setPaneRepresentation('pane_1', 'matrix');
  const baseline = store.getPane('pane_1');
  const peer = store.splitCompare({ representation: 'mesh', epochId: null });
  const cut = { from: 'entry', to: 'blue', edgeKey: 'entry->blue:import' };
  const { slice, result } = await store.runCounterfactual(baseline.paneId, [cut], { expectedRevision: old });

  assert.equal(store.getPane('pane_1'), baseline);
  assert.equal(store.getPane('pane_2'), peer);
  assert.equal(store.getActivePane().paneId, 'pane_3');
  assert.equal(result.rev, old);
  assert.equal(result.mutates_repository, false);
  assert.deepEqual(result.removed_edges.map(({ from, to }) => [from, to]), [['entry', 'blue']]);
  assert.equal(result.before.e_dir, 1);
  assert.equal(result.after.e_dir, 0);
  assert.deepEqual(names(store.getPaneHistoricalDependencies('pane_1')), ['entry->blue']);
  assert.deepEqual(names(store.getPaneHistoricalDependencies('pane_3')), []);
  assert.equal(store.getPaneHistoricalMatrix('pane_3').hypothetical, true);
  assert.equal(store.getPaneHistoricalMatrix('pane_1').hypothetical, false);
  assert.equal(store.selectedRecord.revision_clock.source_rev, old);

  await store.setPaneEpoch('pane_3', null);
  store.setPaneRepresentation('pane_3', 'mesh');
  assert.equal(store.getPane('pane_3').epochId, 'old');
  assert.equal(store.getPane('pane_3').representation, 'matrix');
  const saved = await store.saveInvestigation('Historical cut');
  const savedSlice = saved.state.slices.find(({ id }) => id === slice.id);
  assert.equal(savedSlice.counterfactual, null);
  savedSlice.counterfactual = { after: { e_dir: 999 } };
  const second = (await fixture()).store;
  await second.loadRepo(repository, saved.state);
  assert.equal(second.getSlice(slice.id).counterfactual.after.e_dir, 0);
  assert.equal(second.selectedRecord.revision_clock.source_rev, old);
  assert.equal(second.selectedRecord.primitive_kind, 'hypothetical_cut');
  assert.equal(second.discardCounterfactual(slice.id), true);
  assert.deepEqual(second.panes.map(({ paneId }) => paneId), ['pane_1', 'pane_2']);
  assert.deepEqual(names(second.getPaneHistoricalDependencies('pane_1')), ['entry->blue']);
});

test('historical cuts report a surviving route and transitive losses from the exact pinned slice', async () => {
  const edge = (from, to, edge_kind = 'import') => ({
    ...row(to), from, from_canonical_id: component(from).canonical_id, edge_kind,
    evidence_refs: [`${from}/${to}.go`],
  });
  const before = [
    edge('entry', 'blue'), edge('entry', 'green'), edge('green', 'blue'),
    edge('blue', 'green'), edge('green', 'entry'),
  ];
  const options = { fetchMesh: ({ rev }) => mesh(rev, rev === old ? before : []) };
  const entryCut = { from: 'entry', to: 'blue' };
  const greenCut = { from: 'green', to: 'blue' };
  const { store } = await fixture(options);
  await store.setPaneEpoch('pane_1', 'old');

  const remaining = await store.runCounterfactual('pane_1', [entryCut]);
  assert.deepEqual(remaining.result.modeled_routes, [{
    ...entryCut, lost: [], alternate: [
      { from: 'entry', to: 'green', edgeKind: 'import', evidenceRefs: ['entry/green.go'] },
      { ...greenCut, edgeKind: 'import', evidenceRefs: ['green/blue.go'] },
    ],
  }]);
  assert.equal(store.discardCounterfactual(remaining.slice.id), true);

  const withSpec = (await fixture({ fetchMesh: ({ rev }) => mesh(rev, [
    edge('entry', 'blue'), edge('entry', 'green'), edge('green', 'entry'), edge('green', 'blue', 'spec_ref'),
  ]) })).store;
  await withSpec.setPaneEpoch('pane_1', 'old');
  const specResult = await withSpec.runCounterfactual('pane_1', [entryCut]);
  assert.deepEqual(specResult.result.modeled_routes, [{ ...entryCut, alternate: [], lost: ['entry', 'green'] }]);

  const lost = await store.runCounterfactual('pane_1', [entryCut, greenCut]);
  assert.deepEqual(lost.result.modeled_routes, [entryCut, greenCut].map((cut) => ({
    ...cut, alternate: [], lost: ['entry', 'green'],
  })));
  assert.deepEqual(names(store.getPaneHistoricalDependencies('pane_1')), names({ edges: before }));

  const saved = await store.saveInvestigation('Modeled dependency routes');
  assert.equal(saved.state.slices.find(({ id }) => id === lost.slice.id).counterfactual, null);
  const reopened = (await fixture(options)).store;
  await reopened.loadRepo(repository, saved.state);
  assert.deepEqual(reopened.getSlice(lost.slice.id).counterfactual.modeled_routes, lost.result.modeled_routes);
});

test('Amnion answers at the pinned historical pane and follows only exact scoped citations', async () => {
  const { store } = await fixture();
  await store.setPaneEpoch('pane_1', 'old');
  store.setPaneRepresentation('pane_1', 'matrix');
  const original = store.selectSubject('component_node', 'blue', 'pane_1');
  const before = structuredClone(store.panes);
  const answer = await executeAmnionDirective(store, 'What depends on this?');
  assert.deepEqual(answer.data.dependents, ['entry']);
  assert.equal(answer.data.revision, old);
  assert.ok(answer.citations.includes('edge:entry->blue:import'));
  assert.deepEqual(store.panes, before);
  assert.equal(store.selectedRecord.primitive_id, original.primitive_id);
  assert.ok(followHistoricalAmnionCitation(store, answer.observedContext, 'edge:entry->blue:import'));
  assert.equal(store.selectedRecord.primitive_kind, 'matrix_cell');
  assert.equal(store.selectedRecord.revision_clock.source_rev, old);
  assert.equal(store.selectedRecord.metadata.historicalEvidenceRefs[0], 'entry/blue.go');
  assert.ok(followHistoricalAmnionCitation(store, answer.observedContext, answer.observedContext.subjectRef));
  assert.equal(store.selectedRecord.primitive_id, original.primitive_id);
  assert.equal(followHistoricalAmnionCitation(store, answer.observedContext, 'edge:entry->green:import'), false);
  await store.setPaneEpoch('pane_1', 'empty');
  assert.equal(followHistoricalAmnionCitation(store, answer.observedContext, 'edge:entry->blue:import'), false);
});

test('Amnion models the exact selected historical cell and refuses unobserved operands', async () => {
  const { store } = await fixture();
  await store.setPaneEpoch('pane_1', 'old');
  store.setPaneRepresentation('pane_1', 'matrix');
  const selected = store.selectSubject('matrix_cell', JSON.stringify(['entry','blue']));
  const rejected = await executeAmnionDirective(store, 'What if we removed entry -> green?');
  assert.equal(rejected.ok,false);
  assert.equal(store.panes.length,1);
  const result = await executeAmnionDirective(store, 'What if we removed this?');
  assert.equal(result.ok,true);
  assert.equal(result.data.revision,old);
  assert.equal(store.panes.length,2);
  assert.equal(store.selectedRecord.primitive_kind,'hypothetical_cut');
  assert.equal(store.selectedRecord.metadata.counterfactual.mutates_repository,false);
  assert.ok(store.discardCounterfactual(result.data.sliceId));
  assert.equal(store.selectedRecord.primitive_id,selected.primitive_id);
});

test('historical cuts reject absent operands and cannot substitute the current graph', async () => {
  const { store } = await fixture();
  await store.setPaneEpoch('pane_1', 'old');
  await assert.rejects(store.runCounterfactual('pane_1', [{ from: 'entry', to: 'green' }]), /observed code dependency/);
  await assert.rejects(store.runCounterfactual('pane_1', [{ from: 'entry', to: 'blue' }], {
    expectedRevision: head,
  }), /different revision/);
  const { slice } = await store.runCounterfactual('pane_1', [{ from: 'entry', to: 'blue' }]);
  const saved = await store.saveInvestigation('Historical cut');

  const drifted = (await fixture({ fetchMesh: ({ rev }) => mesh(rev, [row('green')]) })).store;
  await assert.rejects(drifted.loadRepo(repository, saved.state), /observed code dependency/);
  assert.equal(drifted.getPane('pane_1').sliceId, 'slice_repo');

  saved.state.slices.find(({ id }) => id === slice.id).recipe.revision = head;
  const exact = (await fixture()).store;
  await assert.rejects(exact.loadRepo(repository, saved.state), /exact dependency topology/);
});

test('the modeled cut compares pinned expected edges with observed records and restores the comparison', async () => {
  const extraHistorical = {
    ...row('blue'), from: 'green', from_canonical_id: component('green').canonical_id, evidence_refs: ['green/blue.go'],
  };
  const options = { fetchMesh: ({ rev }) => rev === old ? mesh(old, [row('blue'), extraHistorical]) : mesh(empty, []) };
  const { store } = await fixture(options);
  await store.setPaneEpoch('pane_1', 'old');
  store.splitCompare({ epochId: null });
  await store.runCounterfactual('pane_1', [{ from: 'entry', to: 'blue' }]);
  const [compared] = store.getHistoricalExperimentComparisons('pane_3');

  assert.equal(compared.status, 'observed');
  assert.equal(compared.revision, head);
  assert.deepEqual(compared.cuts, [{ from: 'entry', to: 'blue', status: 'absent', importStatus:'absent' }]);
  assert.equal(compared.matchingEdges, 0);
  assert.deepEqual(names({ edges: compared.expectedOnly }), ['green->blue']);
  assert.deepEqual(names({ edges: compared.observedOnly }), ['entry->green']);
  assert.deepEqual(compared.observedOnly[0].evidenceRefs, ['entry/green.go']);

  const saved = await store.saveInvestigation('Compare history');
  const reopened = (await fixture(options)).store;
  await reopened.loadRepo(repository, saved.state);
  assert.deepEqual(reopened.getHistoricalExperimentComparisons('pane_3'), [compared]);
});

test('comparison distinguishes a retained dependency, incomplete scope, and unverified coverage', async () => {
  const observed = mesh(head, [{ ...row('blue'), edge_kind: 'build' }]);
  const { store } = await fixture({ headMesh: observed });
  await store.setPaneEpoch('pane_1', 'old');
  store.splitCompare({ epochId: null });
  await store.runCounterfactual('pane_1', [{ from: 'entry', to: 'blue' }]);

  let [result] = store.getHistoricalExperimentComparisons('pane_3');
  assert.equal(result.cuts[0].status, 'present');
  assert.equal(result.observedOnly[0].edgeKind, 'build');
  assert.equal(result.cuts[0].importStatus,'absent');
  store.addSlice(SliceEngine.createNeighborhoodSlice(store.model, 'green', 1, 'both'), { openInActivePane: false });
  store.setPaneSlice('pane_2', 'slice_nb_green_d1_both');
  [result] = store.getHistoricalExperimentComparisons('pane_3');
  assert.equal(result.cuts[0].status, 'unresolved');
  assert.ok(result.modeledComponentsOutsideComparison.includes('blue'));

  const { store: invalid } = await fixture({
    headMesh: mesh(head, [{ ...row('blue'), to_canonical_id: 'foreign::blue' }]),
  });
  await invalid.setPaneEpoch('pane_1', 'old');
  invalid.splitCompare({ epochId: null });
  await invalid.runCounterfactual('pane_1', [{ from: 'entry', to: 'blue' }]);
  assert.deepEqual(invalid.getHistoricalExperimentComparisons('pane_3'), [
    { paneId: 'pane_2', revision: head, status: 'unavailable' },
  ]);
});

test('a different historical peer retains its own exact evidence and reports missing identities as unresolved', async () => {
  const other = detail('empty', 'blue');
  const { store } = await fixture({ fetchDetail: ({ epochId }) => epochId === 'empty' ? other : detail(epochId) });
  await store.setPaneEpoch('pane_1', 'old');
  store.splitCompare();
  await store.setPaneEpoch('pane_2', 'empty');
  await store.runCounterfactual('pane_1', [{ from: 'entry', to: 'blue' }]);

  const [result] = store.getHistoricalExperimentComparisons('pane_3');
  assert.equal(result.revision, empty);
  assert.equal(result.status, 'observed');
  assert.equal(result.cuts[0].status, 'unresolved');
  assert.deepEqual(result.modeledComponentsOutsideComparison, ['blue']);
  assert.deepEqual(result.observedOnly, []);
});

test('discarding a reopened experiment restores the exact original relationship and pane', async () => {
  const { store } = await fixture();
  store.splitCompare({ representation: 'matrix' });
  await store.setPaneEpoch('pane_2', 'old');
  const original = store.selectSubject('matrix_cell', JSON.stringify(['entry', 'blue']), 'pane_2');
  await store.runCounterfactual('pane_2', [{ from: 'entry', to: 'blue' }]);
  const model = store.getActiveSlice();
  const saved = await store.saveInvestigation('Restore experiment origin');
  assert.equal(saved.state.panes[2].experimentReturn.recordId, original.primitive_id);

  const reopened = (await fixture()).store;
  await reopened.loadRepo(repository, saved.state);
  const firstObserved = reopened.getPane('pane_1');
  const secondObserved = reopened.getPane('pane_2');
  assert.equal(reopened.discardCounterfactual(model.id), true);
  assert.equal(reopened.getActivePane(), secondObserved);
  assert.equal(reopened.getPane('pane_1'), firstObserved);
  assert.equal(reopened.selectedRecord.primitive_id, original.primitive_id);
  assert.deepEqual(reopened.selectedRecord.revision_clock, original.revision_clock);
  assert.deepEqual(reopened._selectionEvidenceRefs(reopened.selectedRecord), ['entry/blue.go']);
});

test('discard does not restore a stale original revision or take over a different active pane', async () => {
  const setup = async () => {
    const { store } = await fixture();
    store.splitCompare({ representation: 'matrix' });
    await store.setPaneEpoch('pane_2', 'old');
    store.selectSubject('matrix_cell', JSON.stringify(['entry', 'blue']), 'pane_2');
    const { slice } = await store.runCounterfactual('pane_2', [{ from: 'entry', to: 'blue' }]);
    return { store, slice };
  };
  const changed = await setup();
  await changed.store.setPaneEpoch('pane_2', 'empty');
  const saved = await changed.store.saveInvestigation('Origin changed');
  assert.equal(saved.state.panes[2].experimentReturn, undefined);
  assert.equal(changed.store.discardCounterfactual(changed.slice.id), true);
  assert.equal(changed.store.getActivePane().paneId, 'pane_1');
  assert.equal(changed.store.selectedRecord, null);

  const inactive = await setup();
  inactive.store.setActivePane('pane_1');
  const current = inactive.store.selectSubject('component_node', 'entry', 'pane_1');
  assert.equal(inactive.store.discardCounterfactual(inactive.slice.id), true);
  assert.equal(inactive.store.getActivePane().paneId, 'pane_1');
  assert.equal(inactive.store.selectedRecord, current);
});

test('290 import removal preserves coincident typed links and a retired historical endpoint on replay', async () => {
  const linked = row('blue');
  const ci = { ...linked, edge_kind:'ci_validates', evidence_refs:['ci/check.yml'] };
  const options = {
    headMesh: { ...mesh(head,[row('green')]), components: components.filter(c => c.id !== 'blue') },
    fetchMesh: () => mesh(old, [linked,ci]),
  };
  const { store } = await fixture(options);
  await store.setPaneEpoch('pane_1','old');
  const original = structuredClone(store.getPaneHistoricalDependencies('pane_1'));
  const cut = { from:'entry', to:'blue', edgeKey:'entry->blue:import' };
  await assert.rejects(store.runCounterfactual('pane_1',[{...cut,edgeKey:'entry->blue:ci_validates'}]),/observed code dependency/);
  const { slice,result } = await store.runCounterfactual('pane_1',[cut]);
  assert.deepEqual(result.removed_edges.map(e=>e.edge_kind),['import']);
  assert.deepEqual(slice.edgeKeys,['entry->blue:ci_validates']);
  const check = current => {
    const graph = current.getPaneHistoricalDependencies(current.activePaneId);
    assert.deepEqual(graph.edges.map(e=>e.edgeKind),['ci_validates']);
    assert.deepEqual(graph.edges[0].evidenceRefs,['ci/check.yml']);
    assert.deepEqual(current.getPaneHistoricalDependencies('pane_1'),original);
    assert.equal(current.model.compById.has('blue'),false);
  };
  check(store);
  const saved = await store.saveInvestigation('Retired target');
  const reopened = (await fixture(options)).store;
  await reopened.loadRepo(repository,saved.state);
  check(reopened);
});

test('290 historical unknown and omitted kinds stay visible without introducing an import cycle', async () => {
  const outward = { ...row('blue'), edge_kind: undefined };
  const inward = { ...row('blue'), from:'blue', to:'entry', edge_kind:'custom_ref',
    from_canonical_id:component('blue').canonical_id, to_canonical_id:component('entry').canonical_id };
  const { store } = await fixture({fetchMesh:()=>mesh(old,[outward,inward])});
  await store.setPaneEpoch('pane_1','old');
  const matrix = store.getPaneHistoricalMatrix('pane_1');
  assert.equal(matrix.status,'observed');
  assert.deepEqual(matrix.order.cells.flatMap(cell=>cell.edgeKinds).sort(),['custom_ref','unclassified']);
  assert.equal(matrix.cycleComponents.size,0);
});

test('290 repeated import references keep independent citations and do not multiply distinct importers',async()=>{
  const linked=row('blue');
  const repeated={...linked,evidence_refs:['entry/other.go']};
  const { store }=await fixture({headMesh:mesh(head,[linked,repeated]),fetchMesh:()=>mesh(old,[linked,repeated])});
  assert.equal(store.model.compById.get('blue').ca,1);
  const inspect = edge => {
    assert.equal(edge.weight,2);
    assert.deepEqual(edge.evidenceRefs,['entry/blue.go','entry/other.go']);
  };
  inspect(store.model.edgeByKey.get('entry->blue:import'));
  await store.setPaneEpoch('pane_1','old');
  inspect(store.getPaneHistoricalMatrix('pane_1').edgeByKey.get('entry->blue:import'));
});

test('Cloud history requires a complete edge inventory at the selected commit and tree', async () => {
  for (const [complete, rows, observedTree, expected] of [
    [true, [row('blue')], tree, 'observed'],
    [true, [], tree, 'observed'],
    [undefined, [row('blue')], tree, 'unavailable'],
    ['true', [row('blue')], tree, 'unavailable'],
    [false, [], tree, 'unavailable'],
    [true, [row('blue')], head, 'unavailable'],
    [true, [row('blue')], null, 'unavailable'],
  ]) {
    const { store } = await fixture({
      fetchDetail: () => ({ ...detail('old'), tree_sha:tree }),
      fetchMesh: () => ({
        ...mesh(old, rows), revision: { sha:old, tree_sha:observedTree },
        coverage: { edge_status:'source_free_cloud_projection', edge_inventory_complete:complete },
      }),
    });
    await store.setPaneEpoch('pane_1', 'old');
    const observation = store.getPaneHistoricalDependencies('pane_1');
    assert.equal(observation.status, expected);
    assert.deepEqual(names(observation), expected === 'observed' && rows.length ? ['entry->blue'] : []);
  }
});

test('question-specific observation, follow-up and unavailable host preserve selection and revision', async () => {
  const { store } = await fixture();
  const ask = q => executeAmnionDirective(store, q);
  assert.equal((await ask('Tell me more')).ok, false);
  const repo = await ask('Repository context');
  assert.match(repo.summary, /entry depends on green/);
  assert.ok(repo.citations.includes('rev:' + head));
  assert.ok(!store.selectedRecord);
  store.selectSubject('component_node', 'green', 'pane_1');
  const observed = await ask('What am I seeing?');
  const more = await ask('Tell me more');
  assert.equal(observed.data.componentId, undefined);
  assert.deepEqual(more.data.dependents, ['entry']);
  let release;
  store.adapter.askAmnion = async ({context}) => {
    assert.equal(context.revision, head);
    return new Promise(resolve => { release = resolve; });
  };
  const reply = ask('Why was that design chosen?');
  await store.setPaneEpoch('pane_1', 'old');
  release({answer: 'stale'});
  assert.equal((await reply).ok, false);
  assert.match((await ask('Repository context')).summary, /entry depends on blue/);
  delete store.adapter.askAmnion;
  assert.equal((await ask('Why was that design chosen?')).ok, false);
});

test('Source failure retains requested coordinates without disclosure, redirects or retries', async () => {
  const {createLocalHttpAdapter} = await import('./local_http_adapter.js');
  for (const status of [400, 401, 403, 404, 422, 429, 503, 0]) {
    let reads = 0;
    const adapter = createLocalHttpAdapter({fetchImpl: async () => {
      reads++;
      if (!status) throw new DOMException('private detail', 'TimeoutError');
      return new Response('private detail', {status});
    }});
    const result = await adapter.fetchFileSource({repoId: 'fixture', path: 'entry/sample.go', rev: old, line: 42});
    assert.equal(reads, 1);
    assert.equal(result.status, status);
    assert.equal(result.localReadTransient, [429, 503, 0].includes(status));
    assert.ok(result.error.includes('entry/sample.go:42 @ ' + old));
    assert.doesNotMatch(result.error, /private detail/);
  }
});
