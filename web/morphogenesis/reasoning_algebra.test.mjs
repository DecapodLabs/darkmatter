import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  COMPARATIVE_EXPERIMENT_SCHEMA_VERSION,
  DEFAULT_EXPERIMENT_OBJECTIVES,
  REASONING_ELEVATION_LIFT,
  REASONING_OPERATORS,
  REASONING_RECEDE_ALPHA,
  REASONING_SCHEMA_VERSION,
  composeExpr,
  computeLocalResultDigest,
  computeReasoningVisualState,
  createAtom,
  createReasoningHistory,
  evaluateComparativeExperimentLocal,
  evaluateReasoningLocal,
  evaluateSpatialLasso,
  formatExprFormula,
  pointInPolygon,
  pushReasoningExpr,
  redoExpr,
  serializeReasoningExpr,
  undoExpr,
  validateReasoningExpr,
} from './reasoning_algebra.js';
import {
  ANALYTICAL_FIELDS,
  computeModuleAnalyticalProfile,
  createEpochGuard,
  executeSpatialQuery,
} from './spatial_query.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');

function buildFixtureState() {
  const entities = [
    { canonical_id: 'dactyl::src/core', key: { id: 'src/core', kind: 'source_component' }, fields: { layer: 'domain', language: 'rust', path: 'src/core', source_bytes: 18000, change_kind: 'modified' } },
    { canonical_id: 'dactyl::src/adapter', key: { id: 'src/adapter', kind: 'source_component' }, fields: { layer: 'interface', language: 'rust', path: 'src/adapter', source_bytes: 11000, change_kind: 'added' } },
    { canonical_id: 'dactyl::src/error', key: { id: 'src/error', kind: 'source_component' }, fields: { layer: 'domain', language: 'rust', path: 'src/error', source_bytes: 6400, change_kind: 'unchanged' } },
    { canonical_id: 'dactyl::src/cli', key: { id: 'src/cli', kind: 'source_component' }, fields: { layer: 'surface', language: 'rust', path: 'src/cli', source_bytes: 9200, change_kind: 'unchanged' } },
    { canonical_id: 'dactyl::src/cycle_a', key: { id: 'src/cycle_a', kind: 'source_component' }, fields: { layer: 'runtime', language: 'rust', path: 'src/cycle_a', source_bytes: 4200, change_kind: 'modified' } },
    { canonical_id: 'dactyl::src/cycle_b', key: { id: 'src/cycle_b', kind: 'source_component' }, fields: { layer: 'runtime', language: 'rust', path: 'src/cycle_b', source_bytes: 3800, change_kind: 'unchanged' } },
    { canonical_id: 'dactyl::src/solo', key: { id: 'src/solo', kind: 'source_component' }, fields: { layer: 'surface', language: 'go', path: 'src/solo', source_bytes: 1500, change_kind: 'unchanged' } },
    { canonical_id: 'dactyl::docs/spec', key: { id: 'docs/spec', kind: 'source_component' }, fields: { layer: 'governance', language: 'markdown', path: 'docs/spec', source_bytes: 2200, change_kind: 'unchanged' } },
  ];
  const edges = [
    { edge_id: 'e1', from_canonical_id: 'dactyl::src/adapter', to_canonical_id: 'dactyl::src/core', edge_kind: 'import', weight: 3 },
    { edge_id: 'e2', from_canonical_id: 'dactyl::src/cli', to_canonical_id: 'dactyl::src/adapter', edge_kind: 'import', weight: 2 },
    { edge_id: 'e3', from_canonical_id: 'dactyl::src/cli', to_canonical_id: 'dactyl::src/core', edge_kind: 'import', weight: 1 },
    { edge_id: 'e4', from_canonical_id: 'dactyl::src/core', to_canonical_id: 'dactyl::src/error', edge_kind: 'import', weight: 2 },
    { edge_id: 'e5', from_canonical_id: 'dactyl::src/cycle_a', to_canonical_id: 'dactyl::src/cycle_b', edge_kind: 'import', weight: 1 },
    { edge_id: 'e6', from_canonical_id: 'dactyl::src/cycle_b', to_canonical_id: 'dactyl::src/cycle_a', edge_kind: 'import', weight: 1 },
    { edge_id: 'e7', from_canonical_id: 'dactyl::src/cycle_a', to_canonical_id: 'dactyl::src/core', edge_kind: 'import', weight: 1 },
    { edge_id: 'e_spec', from_canonical_id: 'dactyl::docs/spec', to_canonical_id: 'dactyl::src/core', edge_kind: 'spec_ref', weight: 1 },
  ];
  const metrics = {
    code_graph: {
      modules: [
        { id: 'src/core', canonical_id: 'dactyl::src/core', layer: 'domain', ca: 3, ce: 1, instability: 0.25, cb_dir: 0.42, cb_undir: 0.65, in_scc: false },
        { id: 'src/adapter', canonical_id: 'dactyl::src/adapter', layer: 'interface', ca: 1, ce: 1, instability: 0.5, cb_dir: 0.14, cb_undir: 0.18, in_scc: false },
        { id: 'src/error', canonical_id: 'dactyl::src/error', layer: 'domain', ca: 1, ce: 0, instability: 0.0, cb_dir: 0.0, cb_undir: 0.0, in_scc: false },
        { id: 'src/cli', canonical_id: 'dactyl::src/cli', layer: 'surface', ca: 0, ce: 2, instability: 1.0, cb_dir: 0.0, cb_undir: 0.0, in_scc: false },
        { id: 'src/cycle_a', canonical_id: 'dactyl::src/cycle_a', layer: 'runtime', ca: 1, ce: 2, instability: 0.67, cb_dir: 0.2, cb_undir: 0.25, in_scc: true },
        { id: 'src/cycle_b', canonical_id: 'dactyl::src/cycle_b', layer: 'runtime', ca: 1, ce: 1, instability: 0.5, cb_dir: 0.05, cb_undir: 0.08, in_scc: true },
        { id: 'src/solo', canonical_id: 'dactyl::src/solo', layer: 'surface', ca: 0, ce: 0, instability: null, cb_dir: 0.0, cb_undir: 0.0, in_scc: false },
        { id: 'docs/spec', canonical_id: 'dactyl::docs/spec', layer: 'governance', ca: 0, ce: 0, instability: null, cb_dir: 0.0, cb_undir: 0.0, in_scc: false },
      ],
      sdp_violations: [
        { from: 'src/cycle_b', to: 'src/cycle_a', edge_kind: 'import', i_from: 0.5, i_to: 0.67, delta_i: 0.17 },
      ],
    },
    full_graph: {
      modules: [
        { id: 'src/core', canonical_id: 'dactyl::src/core', layer: 'domain', ca: 4, ce: 1, instability: 0.2, cb_dir: 0.5, cb_undir: 0.72, in_scc: false },
      ],
      sdp_violations: [],
    },
    four_reality: {
      verified_current: { count: 1, entity_ids: ['dactyl::src/core'] },
      proven_stale: { count: 1, entity_ids: ['dactyl::src/error'] },
      observed_unproven: { count: 6, entity_ids: ['dactyl::src/adapter', 'dactyl::src/cli', 'dactyl::src/cycle_a', 'dactyl::src/cycle_b', 'dactyl::src/solo', 'dactyl::docs/spec'] },
      intended_unobserved: { count: 0, entity_ids: [] },
      potential_untouched: { count: 2, entity_ids: ['dactyl::src/cli', 'dactyl::src/error'] },
      unobserved_knowledge_boundary: { count: 0, entity_ids: [] },
    },
  };
  const overlay = {
    bindings: [
      { component_id: 'src/core', status: 'current', proof_status: 'verified', revision_sha: 'abcdef12', linked_specs: ['.decapod/managed/specs/ARCHITECTURE.md'], linked_tasks: ['todo_core'] },
      { component_id: 'src/error', status: 'stale', proof_status: 'verified', revision_sha: '00001111', linked_tasks: ['todo_err'] },
    ],
  };
  return {
    repoScope: 'local/dactyl',
    repository: 'dactyl',
    rev: 'abcdef1234567890',
    entities,
    edges,
    regions: [
      { id: 'reg_domain', label: 'domain', constituents: ['dactyl::src/core', 'dactyl::src/error'] },
      { id: 'reg_runtime', label: 'runtime', constituents: ['dactyl::src/cycle_a', 'dactyl::src/cycle_b'] },
    ],
    metrics,
    overlay,
  };
}

test('Increment 6: All 6 operators, set-algebra laws, constituent conservation, and Undo/Redo', () => {
  assert.equal(REASONING_OPERATORS.length, 6);
  const state = buildFixtureState();

  const exprA = createAtom('region', { layer: 'domain' });
  const exprB = createAtom('revision_delta', { change_kinds: ['added', 'modified'] });
  const exprC = createAtom('region', { layer: 'runtime' });
  const univ = createAtom('metric_filter', { metric: 'bytes', cmp: '>=', value: 0 });


  const uAB = evaluateReasoningLocal(state, composeExpr('union', exprA, exprB));
  const uBA = evaluateReasoningLocal(state, composeExpr('union', exprB, exprA));
  assert.deepEqual(uAB.result_ids, uBA.result_ids);
  assert.equal(uAB.schema_version, REASONING_SCHEMA_VERSION);
  assert.equal(uAB.read_only, true);

  const iAB = evaluateReasoningLocal(state, composeExpr('intersect', exprA, exprB));
  const iBA = evaluateReasoningLocal(state, composeExpr('intersect', exprB, exprA));
  assert.deepEqual(iAB.result_ids, iBA.result_ids);
  assert.deepEqual(iAB.result_ids, ['dactyl::src/core']);


  const assocL = evaluateReasoningLocal(state, composeExpr('union', composeExpr('union', exprA, exprB), exprC));
  const assocR = evaluateReasoningLocal(state, composeExpr('union', exprA, composeExpr('union', exprB, exprC)));
  assert.deepEqual(assocL.result_ids, assocR.result_ids);


  const dmL = evaluateReasoningLocal(state, composeExpr('difference', univ, composeExpr('union', exprA, exprB)));
  const dmR = evaluateReasoningLocal(state, composeExpr('intersect', composeExpr('difference', univ, exprA), composeExpr('difference', univ, exprB)));
  assert.deepEqual(dmL.result_ids, dmR.result_ids);


  const cmp = evaluateReasoningLocal(state, composeExpr('compare', exprA, exprB));
  assert.deepEqual(cmp.venn.only_left, ['dactyl::src/error']);
  assert.deepEqual(cmp.venn.both, ['dactyl::src/core']);
  assert.deepEqual(cmp.venn.only_right, ['dactyl::src/adapter', 'dactyl::src/cycle_a']);
  assert.ok(cmp.venn.diff && typeof cmp.venn.diff.delta_v === 'number');


  const proj = evaluateReasoningLocal(state, composeExpr('project', createAtom('entity', { ids: ['src/core', 'src/adapter', 'src/error'] }), { target: 'governance' }));
  assert.ok(proj.projection.projection_edges.length >= 3);
  assert.deepEqual(proj.projection.unprojected_ids, ['dactyl::src/adapter']);


  for (const axis of ['layer', 'scc_vs_acyclic', 'four_reality', 'instability_band', 'language']) {
    const dec = evaluateReasoningLocal(state, composeExpr('decompose', univ, { axis }));
    const seen = new Set();
    let sum = 0;
    for (const p of dec.partitions) {
      sum += p.ids.length;
      assert.equal(p.count, p.ids.length);
      for (const id of p.ids) {
        assert.equal(seen.has(id), false, `duplicate ${id} in axis ${axis}`);
        seen.add(id);
      }
    }
    assert.equal(sum, dec.result_ids.length, `axis ${axis} must conserve 100% of constituents`);
  }


  let hist = createReasoningHistory(null);
  hist = pushReasoningExpr(hist, exprA);
  hist = pushReasoningExpr(hist, composeExpr('union', exprA, exprB));
  assert.equal(hist.past.length, 1);
  hist = undoExpr(hist);
  assert.equal(serializeReasoningExpr(hist.present), serializeReasoningExpr(exprA));
  hist = redoExpr(hist);
  assert.equal(hist.present.op, 'union');


  let deep = createAtom('entity', { ids: ['src/core'] });
  for (let i = 0; i < 8; i++) deep = composeExpr('decompose', deep, { axis: 'layer' });
  assert.equal(validateReasoningExpr(deep).ok, false);
  assert.equal(validateReasoningExpr({ op: 'unknown_op' }).ok, false);
});

test('Increment 6: 3D Volumetric Spatial Lasso hit-testing, 0.0 horizontal drift, Epoch Guard, and Amnion interpretation', () => {
  const state = buildFixtureState();


  const poly = [{ x: 100, y: 100 }, { x: 300, y: 100 }, { x: 300, y: 300 }, { x: 100, y: 300 }];
  assert.equal(pointInPolygon(200, 200, poly), true);
  assert.equal(pointInPolygon(50, 200, poly), false);

  const lasso = evaluateSpatialLasso(poly, [
    { canonicalId: 'dactyl::src/core', x: 180, y: 160, visible: true },
    { canonicalId: 'dactyl::src/adapter', x: 240, y: 210, visible: true },
    { canonicalId: 'dactyl::src/solo', x: 420, y: 210, visible: true },
    { canonicalId: 'dactyl::src/cli', x: 190, y: 190, visible: false },
  ]);
  assert.deepEqual(lasso.ids, ['dactyl::src/adapter', 'dactyl::src/core']);
  assert.equal(lasso.expr.op, 'entity');


  const expr = composeExpr(
    'intersect',
    createAtom('neighborhood', { seed_ids: ['src/core'], direction: 'downstream', hops: 2, stratum: 'code_graph' }),
    createAtom('four_reality', { state: 'observed_unproven' }),
  );
  const res = evaluateReasoningLocal(state, expr, 'code_graph');
  assert.ok(res.result_ids.includes('dactyl::src/adapter'));
  assert.ok(!res.result_ids.includes('dactyl::docs/spec'), 'code_graph MUST exclude spec_ref');
  assert.ok(res.amnion_interpretation.plain_english_question.includes('dactyl'));
  assert.ok(res.amnion_interpretation.measured_facts.length >= 2);
  assert.equal(res.amnion_interpretation.suggested_governed_intent.expr_digest, res.expr_digest);
  assert.ok(formatExprFormula(expr).includes('∩'));


  const basePositions = new Map(state.entities.map((e, i) => [e.canonical_id, [i * 1.3 - 3.0, 0.2, (i % 3) * 1.1 - 1.0]]));
  const vis = computeReasoningVisualState(res, state.entities, basePositions, false);
  assert.equal(vis.active, true);
  assert.equal(vis.maxHorizontalDrift, 0, 'Horizontal (x, z) drift MUST be strictly 0.0');
  const matchedRec = vis.byCanonical.get('dactyl::src/adapter');
  const recededRec = vis.byCanonical.get('dactyl::src/error');
  assert.equal(matchedRec.liftY, REASONING_ELEVATION_LIFT);
  assert.equal(matchedRec.renderPos[0], basePositions.get('dactyl::src/adapter')[0]);
  assert.equal(matchedRec.renderPos[2], basePositions.get('dactyl::src/adapter')[2]);
  assert.equal(recededRec.liftY, 0);
  assert.equal(recededRec.alpha, REASONING_RECEDE_ALPHA);


  const guard = createEpochGuard();
  const e1 = guard.next();
  const e2 = guard.next();
  assert.equal(guard.isCurrent(e1), false);
  assert.equal(guard.isCurrent(e2), true);
});

test('Increment 6 Hygiene: zero unsafe HTML, zero CDN, zero U+2014 em-dash, zero human CLI commands', () => {
  const allFiles = [
    'internal/manifold/reasoning.go',
    'internal/manifold/reasoning_test.go',
    'internal/server/spatial_query_handlers.go',
    'internal/server/server.go',
    'web/morphogenesis/reasoning_algebra.js',
    'web/morphogenesis/webgl2_engine.js',
    'web/morphogenesis/renderer.js',
    'web/morphogenesis/index.html',
    'web/morphogenesis/style.css',
  ];
  const webFiles = allFiles.filter((f) => f.startsWith('web/'));
  const universalForbidden = [
    { name: 'external CDN', re: /https?:\/\/(cdn\.|unpkg\.|cdnjs\.|fonts\.googleapis\.com)/i },
    { name: 'U+2014 em-dash', re: /\u2014/ },
  ];
  const webForbidden = [
    { name: 'innerHTML', re: /\.innerHTML\b/ },
    { name: 'outerHTML', re: /\.outerHTML\b/ },
    { name: 'insertAdjacentHTML', re: /insertAdjacentHTML\b/ },
    { name: 'document.write', re: /document\.write\s*\(/ },
    { name: 'eval', re: /\beval\s*\(/ },
    { name: 'human CLI command', re: /\bdecapod\s+(todo|validate|govern)\b/ },
  ];
  for (const rel of allFiles) {
    const content = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    for (const pat of universalForbidden) {
      assert.equal(pat.re.test(content), false, `${rel} must not contain ${pat.name}`);
    }
  }
  for (const rel of webFiles) {
    const content = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    for (const pat of webForbidden) {
      assert.equal(pat.re.test(content), false, `${rel} must not contain ${pat.name}`);
    }
  }
});

test('RC Audit Regressions (BUG-2, BUG-3, BUG-7/8/9/10, BUG-13): spatial_query & reasoning_algebra invariants', () => {
  const state = buildFixtureState();


  for (const field of ANALYTICAL_FIELDS) {
    assert.ok(typeof field.smoothing === 'string' && field.smoothing.length > 0, `${field.id}: smoothing disclosure`);
    assert.ok(typeof field.bandwidth === 'string' && field.bandwidth.length > 0, `${field.id}: bandwidth disclosure`);
    assert.ok(typeof field.approximation === 'string' && field.approximation.length > 0, `${field.id}: approximation disclosure`);
    assert.ok(typeof field.clipping === 'string' && field.clipping.length > 0, `${field.id}: clipping disclosure`);
  }


  const profMetrics = {
    code_graph: {
      modules: [
        { id: 'm_vc', canonical_id: 'r::m_vc', ca: 1, ce: 1, instability: 0.5, cb_dir: 0.1, cb_undir: 0.1, in_scc: false },
        { id: 'm_ps', canonical_id: 'r::m_ps', ca: 1, ce: 1, instability: 0.5, cb_dir: 0.1, cb_undir: 0.1, in_scc: false },
        { id: 'm_iu', canonical_id: 'r::m_iu', ca: 1, ce: 1, instability: 0.5, cb_dir: 0.1, cb_undir: 0.1, in_scc: false },
        { id: 'm_kb', canonical_id: 'r::m_kb', ca: 1, ce: 1, instability: 0.5, cb_dir: 0.1, cb_undir: 0.1, in_scc: false },
        { id: 'm_pu', canonical_id: 'r::m_pu', ca: 1, ce: 1, instability: 0.5, cb_dir: 0.1, cb_undir: 0.1, in_scc: false },
        { id: 'm_ou', canonical_id: 'r::m_ou', ca: 1, ce: 1, instability: 0.5, cb_dir: 0.1, cb_undir: 0.1, in_scc: false },
      ],
      sdp_violations: [],
    },
    four_reality: {
      observed_unproven: { count: 6, entity_ids: ['r::m_vc', 'r::m_ps', 'r::m_iu', 'r::m_kb', 'r::m_pu', 'r::m_ou'] },
      potential_untouched: { count: 2, entity_ids: ['r::m_pu', 'r::m_kb'] },
      unobserved_knowledge_boundary: { count: 1, entity_ids: ['r::m_kb'] },
      intended_unobserved: { count: 1, entity_ids: ['r::m_iu'] },
      proven_stale: { count: 1, entity_ids: ['r::m_ps'] },
      verified_current: { count: 1, entity_ids: ['r::m_vc'] },
    },
  };
  const prof = computeModuleAnalyticalProfile(profMetrics, 'code_graph');
  assert.equal(prof.byCanonical.get('r::m_vc').fourRealityState, 'verified_current');
  assert.equal(prof.byCanonical.get('r::m_ps').fourRealityState, 'proven_stale');
  assert.equal(prof.byCanonical.get('r::m_iu').fourRealityState, 'intended_unobserved');
  assert.equal(prof.byCanonical.get('r::m_kb').fourRealityState, 'unobserved_knowledge_boundary');
  assert.equal(prof.byCanonical.get('r::m_pu').fourRealityState, 'potential_untouched');
  assert.equal(prof.byCanonical.get('r::m_ou').fourRealityState, 'observed_unproven');


  const qState = {
    entities: state.entities,
    edges: [
      { edge_id: 'short_live', from: 'src/adapter', to: 'src/core', edge_kind: 'import' },
      { edge_id: 'short_removed', from: 'src/solo', to: 'src/core', edge_kind: 'import', change_kind: 'removed' },
    ],
    regions: [
      { id: 'region:dactyl::src/core', label: 'Core Territory', constituentIds: ['dactyl::src/core', 'dactyl::src/error'] },
    ],
  };
  const nbQuery = executeSpatialQuery(qState, { kind: 'neighborhood', canonicalId: 'dactyl::src/core', hops: 1 });
  assert.ok(nbQuery.subject_ids.includes('dactyl::src/adapter'), 'Short e.from/e.to must normalize to canonical IDs');
  assert.ok(!nbQuery.subject_ids.includes('dactyl::src/solo'), 'Removed edges must be skipped in neighborhood/dissect');


  const regQuery = executeSpatialQuery(qState, { kind: 'region', regionId: 'region:dactyl::src/core' });
  assert.deepEqual(regQuery.subject_ids, ['dactyl::src/core', 'dactyl::src/error']);

  const topoRegionState = {
    ...state,
    regions: [
      { id: 'region:dactyl::src/core', label: 'Core Territory', constituentIds: ['dactyl::src/core', 'dactyl::src/error'] },
    ],
  };
  const regEval = evaluateReasoningLocal(topoRegionState, createAtom('region', { region_id: 'region:dactyl::src/core' }));
  assert.deepEqual(regEval.result_ids, ['dactyl::src/core', 'dactyl::src/error']);

  const regStripEval = evaluateReasoningLocal({ ...state, regions: [] }, createAtom('region', { region_id: 'region:domain' }));
  assert.deepEqual(regStripEval.result_ids, ['dactyl::src/core', 'dactyl::src/error']);


  assert.equal(validateReasoningExpr({ op: 'metric_filter', metric: 'cb_dir', cmp: '>=', value: NaN }).ok, false);
  assert.equal(validateReasoningExpr({ op: 'metric_filter', metric: 'cb_dir', cmp: '>=', value: Infinity }).ok, false);
  assert.equal(validateReasoningExpr({ op: 'metric_filter', metric: 'cb_dir', cmp: '<=', value: -Infinity }).ok, false);
  assert.equal(validateReasoningExpr({ op: 'metric_filter', metric: 'in_scc', cmp: '==', value: NaN }).ok, false);
  assert.equal(validateReasoningExpr({ op: 'metric_filter', metric: 'sdp_violating', cmp: '==', value: Infinity }).ok, false);


  const revMismatch = evaluateReasoningLocal(
    { ...state, compareRev: '11111111aaaa' },
    createAtom('revision_delta', { compare_rev: '99999999bbbb', change_kinds: ['modified'] }),
  );
  assert.equal(revMismatch.pending_server_sync, true);
  assert.deepEqual(revMismatch.result_ids, []);
  assert.ok(revMismatch.amnion_interpretation.discrepancies_and_limits.some((d) => d.kind === 'pending_server_sync'));

  const revMatched = evaluateReasoningLocal(
    { ...state, compareRev: '11111111aaaa' },
    createAtom('revision_delta', { compare_rev: '11111111', change_kinds: ['modified'] }),
  );
  assert.equal(revMatched.pending_server_sync, false);
  assert.ok(revMatched.result_ids.includes('dactyl::src/core'));


  const stateWithIntended = {
    ...state,
    entities: state.entities.map((e) => (
      e.canonical_id === 'dactyl::src/core'
        ? { ...e, fields: { ...e.fields, in_cycle: true } }
        : e
    )),
    metrics: {
      ...state.metrics,
      four_reality: {
        ...state.metrics.four_reality,
        intended_unobserved: { count: 1, entity_ids: ['dactyl::planned/future_mod'] },
      },
    },
  };
  const intendedExpr = createAtom('four_reality', { state: 'intended_unobserved' });
  const decFr = evaluateReasoningLocal(stateWithIntended, composeExpr('decompose', intendedExpr, { axis: 'four_reality' }));
  assert.equal(decFr.partitions.length, 1);
  assert.equal(decFr.partitions[0].key, 'intended_unobserved', 'intended_unobserved must not be corrupted to unobserved_knowledge_boundary');
  assert.deepEqual(decFr.partitions[0].ids, ['dactyl::planned/future_mod']);

  const decSccIntended = evaluateReasoningLocal(stateWithIntended, composeExpr('decompose', intendedExpr, { axis: 'scc_vs_acyclic' }));
  assert.equal(decSccIntended.partitions.length, 1);
  assert.equal(decSccIntended.partitions[0].key, 'not_in_graph', 'Non-present IDs must decompose to not_in_graph');


  const decSccCore = evaluateReasoningLocal(
    stateWithIntended,
    composeExpr('decompose', createAtom('entity', { ids: ['src/core'] }), { axis: 'scc_vs_acyclic' }),
    'code_graph',
  );
  assert.equal(decSccCore.partitions[0].key, 'acyclic', 'code_graph must not leak ent.fields.in_cycle when m.in_scc is false');


  const diffExpr = composeExpr(
    'difference',
    createAtom('region', { layer: 'domain' }),
    createAtom('revision_delta', { change_kinds: ['added', 'modified'] }),
  );
  const diffRes = evaluateReasoningLocal(state, diffExpr);
  assert.deepEqual(diffRes.result_ids, ['dactyl::src/error']);
  const basePos = new Map(state.entities.map((e, i) => [e.canonical_id, [i, 0, 0]]));
  const diffVis = computeReasoningVisualState(diffRes, state.entities, basePos, false);
  const onlyLeftVis = diffVis.byCanonical.get('dactyl::src/error');
  const bothVis = diffVis.byCanonical.get('dactyl::src/core');
  const onlyRightVis = diffVis.byCanonical.get('dactyl::src/adapter');
  assert.equal(onlyLeftVis.matched, true);
  assert.equal(onlyLeftVis.liftY, REASONING_ELEVATION_LIFT);
  assert.equal(onlyLeftVis.alpha, 1.0);
  assert.equal(bothVis.matched, false);
  assert.equal(bothVis.liftY, 0);
  assert.equal(bothVis.alpha, 0.24);
  assert.equal(onlyRightVis.matched, false);
  assert.equal(onlyRightVis.liftY, 0);
  assert.equal(onlyRightVis.alpha, 0.24);


  const noMetricsState = {
    ...state,
    metrics: null,
    overlay: {
      bindings: [
        { component_id: 'src/core', status: 'current', proof_status: 'verified' },
        { component_id: 'src/error', status: 'historical', proof_status: 'verified' },
      ],
    },
  };
  const staleRes = evaluateReasoningLocal(noMetricsState, createAtom('four_reality', { state: 'proven_stale' }));
  assert.deepEqual(staleRes.result_ids, ['dactyl::src/error']);

  const sccZeroNoMetrics = evaluateReasoningLocal(noMetricsState, createAtom('metric_filter', { metric: 'in_scc', cmp: '==', value: 0 }));
  assert.deepEqual(sccZeroNoMetrics.result_ids, [], 'Missing metrics must not coerce in_scc to 0 (null_never_zero)');
  const sdpZeroNoMetrics = evaluateReasoningLocal(noMetricsState, createAtom('metric_filter', { metric: 'sdp_violating', cmp: '==', value: 0 }));
  assert.deepEqual(sdpZeroNoMetrics.result_ids, [], 'Missing metrics must not coerce sdp_violating to 0 (null_never_zero)');
});

test('Comparative Computational Experiments: deterministic digests, Pareto peeling, stale_against_head, and fail-closed validation', () => {
  assert.equal(COMPARATIVE_EXPERIMENT_SCHEMA_VERSION, 'darkmatter.comparative_experiment.v1');
  assert.equal(DEFAULT_EXPERIMENT_OBJECTIVES.length, 4);

  const revOld = '1111111111111111111111111111111111111111';
  const revHead = '9999999999999999999999999999999999999999';

  const mkRes = (ids, eDir, beta1, scc, sdp, verified, unproven) => ({
    tree_sha: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
    stratum: 'code_graph',
    expr_digest: 'b'.repeat(64),
    result_ids: ids,
    total_universe_count: 5,
    induced_edges: Array.from({ length: eDir }, (_, i) => ({ edge_id: `e${i}` })),
    induced_metrics: {
      v: ids.length,
      e_dir: eDir,
      e_undir: eDir,
      beta_0: 1,
      beta_1: beta1,
      sccs_count: scc,
      sdp_violations_count: sdp,
    },
    four_reality_breakdown: {
      verified_current: verified,
      observed_unproven: unproven,
      proven_stale: 0,
      intended_unobserved: 0,
      potential_untouched: 0,
      unobserved_knowledge_boundary: 0,
    },
  });


  const d1 = computeLocalResultDigest(mkRes(['a', 'b'], 1, 0, 0, 0, 1, 1));
  const d2 = computeLocalResultDigest(mkRes(['b', 'a'], 1, 0, 0, 0, 1, 1));
  assert.equal(d1.length, 64);
  assert.equal(d1, d2);

  const spec = {
    title: 'Core slice comparative experiment',
    arms: [
      {
        arm_id: 'baseline',
        label: 'Baseline pinned',
        repository: 'alpha',
        rev: revOld,
        current_head_rev: revHead,
        stratum: 'code_graph',
        expr: createAtom('entity', { ids: ['src/core', 'src/api'] }),
        result: mkRes(['alpha::src/core', 'alpha::src/api'], 4, 1, 1, 1, 1, 1),
      },
      {
        arm_id: 'variant-lean',
        label: 'Lean core',
        repository: 'alpha',
        rev: revHead,
        current_head_rev: revHead,
        stratum: 'code_graph',
        expr: createAtom('entity', { ids: ['src/core'] }),
        result: mkRes(['alpha::src/core'], 1, 0, 0, 0, 1, 0),
      },
      {
        arm_id: 'variant-identical',
        label: 'Identical copy',
        repository: 'alpha',
        rev: revOld,
        current_head_rev: revHead,
        stratum: 'code_graph',
        expr: createAtom('entity', { ids: ['src/core', 'src/api'] }),
        result: mkRes(['alpha::src/core', 'alpha::src/api'], 4, 1, 1, 1, 1, 1),
      },
    ],
  };

  const runA = evaluateComparativeExperimentLocal(spec);
  const runB = evaluateComparativeExperimentLocal(spec);
  assert.equal(runA.ok, true);
  assert.equal(JSON.stringify(runA), JSON.stringify(runB), 'Comparative experiment replay must be byte-identical');
  assert.equal(runA.baseline_digest.length, 64);
  assert.equal(runA.variant_digest.length, 64);
  assert.equal(runA.delta_digest.length, 64);
  assert.equal(runA.experiment_digest.length, 64);
  assert.deepEqual(runA.pareto_frontier, ['variant-lean']);
  assert.equal(runA.any_stale_against_head, true);
  assert.deepEqual(runA.stale_arm_ids, ['baseline', 'variant-identical']);
  assert.equal(runA.arms[0].rev, revOld, 'Historical pinned rev must never be overwritten');
  assert.equal(runA.arms[0].freshness_status, 'stale_against_head');
  assert.equal(runA.arms[1].freshness_status, 'current_at_head');
  assert.equal(runA.comparisons[0].explanatory_value, true);
  assert.equal(runA.comparisons[1].explanatory_value, false);
  assert.ok(runA.epistemic_boundaries.some((b) => b.kind === 'stale_against_head'));
  assert.ok(runA.epistemic_boundaries.some((b) => b.kind === 'no_explanatory_delta'));


  const badOp = evaluateComparativeExperimentLocal({
    arms: [
      { arm_id: 'a', repository: 'alpha', stratum: 'code_graph', expr: createAtom('entity', { ids: ['src/core'] }) },
      { arm_id: 'b', repository: 'alpha', stratum: 'code_graph', expr: { op: 'exec_shell' } },
    ],
  });
  assert.equal(badOp.ok, false);

  const badStrata = evaluateComparativeExperimentLocal({
    arms: [
      { arm_id: 'a', repository: 'alpha', stratum: 'code_graph', expr: createAtom('entity', { ids: ['src/core'] }) },
      { arm_id: 'b', repository: 'alpha', stratum: 'full_graph', expr: createAtom('entity', { ids: ['src/api'] }) },
    ],
  });
  assert.equal(badStrata.ok, false);
  assert.equal(badStrata.code, 'incompatible_comparison');

  const badRepo = evaluateComparativeExperimentLocal({
    arms: [
      { arm_id: 'a', repository: 'alpha', stratum: 'code_graph', expr: createAtom('entity', { ids: ['src/core'] }) },
      { arm_id: 'b', repository: '../etc/passwd', stratum: 'code_graph', expr: createAtom('entity', { ids: ['src/core'] }) },
    ],
  });
  assert.equal(badRepo.ok, false);

  const badObj = evaluateComparativeExperimentLocal({
    objectives: ['speculative_failure_prediction'],
    arms: [
      { arm_id: 'a', repository: 'alpha', stratum: 'code_graph', expr: createAtom('entity', { ids: ['src/core'] }) },
      { arm_id: 'b', repository: 'alpha', stratum: 'code_graph', expr: createAtom('entity', { ids: ['src/api'] }) },
    ],
  });
  assert.equal(badObj.ok, false);
});
