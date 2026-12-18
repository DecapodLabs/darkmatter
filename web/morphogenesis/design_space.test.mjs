import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  DESIGN_SPACE_SCHEMA,
  TEMPORAL_DESIGN_SPACE_SCHEMA,
  TEMPORAL_EPISTEMIC_KIND,
  SENSITIVITY_SPECTRUM_SCHEMA,
  CLOUD_BOUNDED_SCOPE,
  PARETO_EPSILON,
  SENSITIVITY_SIGMA_DEFAULT,
  PARETO_GUARDRAIL_TEXT,
  OBJECTIVE_REGISTRY,
  DEFAULT_OBJECTIVES,
  SENSITIVITY_CLASSES,
  COMPARISON_FAMILIES,
  canonicalAlternativeId,
  computeParetoFrontier,
  compareAlternatives,
  buildDesignSpaceAmnionBrief,
  computeSensitivityOverlayFromSpectrum,
  evaluateCloudDesignSpaceFallback,
  computeTemporalDesignSpaceDrift,
} from './design_space.js';

import {
  validateReasoningProgram,
  buildDesignSpaceEvalProgram,
} from './reasoning_program.js';

import {
  WebGL2SpecimenEngine,
  SENSITIVITY_PALETTE,
  buildTopologicalTerrainMesh,
} from './webgl2_engine.js';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const repoRoot = path.resolve(__dirname, '..', '..');

function makeCandidate(id, label, metrics = {}, governedWork = {}, extra = {}) {
  return {
    id,
    label,
    perturbation: { op: 'sever_cut_set', edges: [{ from: 'src/a', to: 'src/b' }] },
    metrics: {
      after_scc_nodes: 0,
      after_beta_1: 1,
      after_sdp_violations: 0,
      after_hhi_in: 0.25,
      after_max_cb_dir: 0.12,
      delta_reachability_pairs: -2,
      ...metrics,
    },
    governed_work: {
      affected_modules: ['src/a', 'src/b'],
      affected_modules_count: 2,
      affected_unproven_count: 1,
      cut_edges_count: 1,
      ...governedWork,
    },
    ...extra,
  };
}

function makeMockWebGL2Context() {
  let seq = 0;
  const id = (tag) => ({ tag, id: ++seq });
  const uniformsSet = new Map();
  const gl = {
    RENDERER: 0x1f01,
    VENDOR: 0x1f00,
    MAX_SAMPLES: 0x8d57,
    VERTEX_SHADER: 0x8b31,
    FRAGMENT_SHADER: 0x8b30,
    COMPILE_STATUS: 0x8b81,
    LINK_STATUS: 0x8b82,
    ARRAY_BUFFER: 0x8892,
    ELEMENT_ARRAY_BUFFER: 0x8893,
    STATIC_DRAW: 0x88e4,
    DYNAMIC_DRAW: 0x88e8,
    FLOAT: 0x1406,
    TEXTURE_2D: 0x0de1,
    TEXTURE0: 0x84c0,
    DEPTH_COMPONENT24: 0x81a6,
    DEPTH_COMPONENT: 0x1902,
    UNSIGNED_INT: 0x1405,
    UNSIGNED_SHORT: 0x1403,
    RGBA8: 0x8058,
    RGBA: 0x1908,
    UNSIGNED_BYTE: 0x1401,
    TEXTURE_MIN_FILTER: 0x2801,
    TEXTURE_MAG_FILTER: 0x2800,
    TEXTURE_WRAP_S: 0x2802,
    TEXTURE_WRAP_T: 0x2803,
    TEXTURE_COMPARE_MODE: 0x884c,
    NEAREST: 0x2600,
    CLAMP_TO_EDGE: 0x812f,
    NONE: 0,
    FRAMEBUFFER: 0x8d40,
    RENDERBUFFER: 0x8d41,
    COLOR_ATTACHMENT0: 0x8ce0,
    DEPTH_ATTACHMENT: 0x8d00,
    FRAMEBUFFER_COMPLETE: 0x8cd5,
    TRIANGLES: 0x0004,
    DEPTH_TEST: 0x0b71,
    BLEND: 0x0be2,
    CULL_FACE: 0x0b44,
    SCISSOR_TEST: 0x0c11,
    LEQUAL: 0x0203,
    SRC_ALPHA: 0x0302,
    ONE_MINUS_SRC_ALPHA: 0x0303,
    COLOR_BUFFER_BIT: 0x4000,
    DEPTH_BUFFER_BIT: 0x0100,
    POLYGON_OFFSET_FILL: 0x8037,
    FRONT: 0x0404,
    BACK: 0x0405,
    _uniformsSet: uniformsSet,
    getExtension() { return null; },
    getParameter() { return 'MockWebGL2'; },
    createShader() { return id('shader'); },
    shaderSource() {},
    compileShader() {},
    getShaderParameter() { return true; },
    getShaderInfoLog() { return ''; },
    deleteShader() {},
    createProgram() { return id('program'); },
    attachShader() {},
    linkProgram() {},
    getProgramParameter() { return true; },
    getProgramInfoLog() { return ''; },
    useProgram() {},
    getUniformLocation(_prog, name) { return { name }; },
    uniform1f(loc, v) { if (loc?.name) uniformsSet.set(loc.name, v); },
    uniform1i(loc, v) { if (loc?.name) uniformsSet.set(loc.name, v); },
    uniform2f(loc, x, y) { if (loc?.name) uniformsSet.set(loc.name, [x, y]); },
    uniform3f(loc, x, y, z) { if (loc?.name) uniformsSet.set(loc.name, [x, y, z]); },
    uniform4f(loc, x, y, z, w) { if (loc?.name) uniformsSet.set(loc.name, [x, y, z, w]); },
    uniform4fv(loc, arr) { if (loc?.name) uniformsSet.set(loc.name, Array.from(arr)); },
    uniformMatrix4fv(loc, _t, arr) { if (loc?.name) uniformsSet.set(loc.name, Array.from(arr)); },
    createVertexArray() { return id('vao'); },
    bindVertexArray() {},
    deleteVertexArray() {},
    createBuffer() { return id('buf'); },
    bindBuffer() {},
    bufferData() {},
    deleteBuffer() {},
    enableVertexAttribArray() {},
    vertexAttribPointer() {},
    vertexAttribDivisor() {},
    createTexture() { return id('tex'); },
    activeTexture() {},
    bindTexture() {},
    texImage2D() {},
    texParameteri() {},
    deleteTexture() {},
    createFramebuffer() { return id('fbo'); },
    bindFramebuffer() {},
    framebufferTexture2D() {},
    framebufferRenderbuffer() {},
    drawBuffers() {},
    readBuffer() {},
    checkFramebufferStatus() { return 0x8cd5; },
    deleteFramebuffer() {},
    createRenderbuffer() { return id('rbo'); },
    bindRenderbuffer() {},
    renderbufferStorage() {},
    deleteRenderbuffer() {},
    viewport() {},
    scissor() {},
    enable() {},
    disable() {},
    depthMask() {},
    colorMask() {},
    depthFunc() {},
    blendFunc() {},
    blendFuncSeparate() {},
    polygonOffset() {},
    cullFace() {},
    clearColor() {},
    clearDepth() {},
    clear() {},
    drawArrays() {},
    drawElements() {},
    drawElementsInstanced() {},
    readPixels() {},
  };
  return gl;
}

test('OBJECTIVE_REGISTRY and schema constants expose all 9 minimization objectives cleanly', () => {
  assert.equal(DESIGN_SPACE_SCHEMA, 'darkmatter.design_space.v1');
  assert.equal(SENSITIVITY_SPECTRUM_SCHEMA, 'darkmatter.sensitivity_spectrum.v1');
  assert.equal(CLOUD_BOUNDED_SCOPE, 'cloud_bounded_projection_scope');
  assert.equal(PARETO_EPSILON, 1e-9);
  assert.equal(SENSITIVITY_SIGMA_DEFAULT, 1.45);
  assert.equal(
    PARETO_GUARDRAIL_TEXT,
    'Pareto frontier reflects strict non-dominance solely across the explicitly selected structural metrics; it does NOT represent an objectively optimal software architecture, runtime reliability, or implementation cost.',
  );

  assert.equal(OBJECTIVE_REGISTRY.length, 9);
  assert.deepEqual(DEFAULT_OBJECTIVES, [
    'after_scc_nodes',
    'after_sdp_violations',
    'after_hhi_in',
    'affected_modules_count',
  ]);

  const expectedSpec = [
    ['after_scc_nodes', 'Cycles', 'nodes'],
    ['after_beta_1', 'Cycles', 'rank'],
    ['after_sdp_violations', 'Stability', 'inversions'],
    ['after_hhi_in', 'Concentration', 'HHI'],
    ['after_max_cb_dir', 'Concentration', 'C_B'],
    ['delta_reachability_pairs', 'Coupling', 'pairs'],
    ['affected_modules_count', 'Governed Work', 'modules'],
    ['affected_unproven_count', 'Governed Work', 'unproven'],
    ['cut_edges_count', 'Governed Work', 'edges'],
  ];

  const sample = makeCandidate('s1', 'Sample', {
    after_scc_nodes: 3,
    after_beta_1: 4,
    after_sdp_violations: 2,
    after_hhi_in: 0.31,
    after_max_cb_dir: 0.44,
    delta_reachability_pairs: -6,
  }, {
    affected_modules_count: 5,
    affected_unproven_count: 2,
    cut_edges_count: 3,
  });

  for (let i = 0; i < expectedSpec.length; i++) {
    const [id, family, unit] = expectedSpec[i];
    const obj = OBJECTIVE_REGISTRY[i];
    assert.equal(obj.id, id);
    assert.equal(obj.family, family);
    assert.equal(obj.unit, unit);
    assert.equal(obj.direction, 'minimize');
    assert.equal(typeof obj.label, 'string');
    assert.equal(typeof obj.shortLabel, 'string');
    assert.equal(typeof obj.extract, 'function');
    assert.equal(typeof obj.extract(sample), 'number');
  }
});

test('Pareto dominance axioms: irreflexivity, asymmetry, transitivity, 1e-9 float tolerance, multi-rank peeling, witnesses', () => {






  const inputs = [
    makeCandidate('c_front_a', 'Deep Cycle Cut', { after_scc_nodes: 0, after_sdp_violations: 1, after_hhi_in: 0.20 }, { affected_modules_count: 4 }),
    makeCandidate('c_front_b', 'Minimal Scope Cut', { after_scc_nodes: 2, after_sdp_violations: 0, after_hhi_in: 0.18 }, { affected_modules_count: 2 }),
    makeCandidate('c_eps_tie', 'Epsilon Tie Cut', { after_scc_nodes: 0, after_sdp_violations: 1, after_hhi_in: 0.20 + 5e-10 }, { affected_modules_count: 4 }),
    makeCandidate('c_mid', 'Middle Cut', { after_scc_nodes: 2, after_sdp_violations: 2, after_hhi_in: 0.25 }, { affected_modules_count: 5 }),
    makeCandidate('c_bottom', 'Dominated Broad Cut', { after_scc_nodes: 5, after_sdp_violations: 4, after_hhi_in: 0.40 }, { affected_modules_count: 9 }),
  ];


  const beforeJson = JSON.stringify(inputs);
  const res = computeParetoFrontier(inputs, DEFAULT_OBJECTIVES);
  assert.equal(JSON.stringify(inputs), beforeJson, 'computeParetoFrontier must not mutate inputs');

  assert.equal(res.guardrail, PARETO_GUARDRAIL_TEXT);
  assert.deepEqual(res.selectedObjectives, DEFAULT_OBJECTIVES);
  assert.equal(res.omittedObjectives.length, 5);
  assert.deepEqual(res.paretoFrontierIds, ['c_front_a', 'c_front_b', 'c_eps_tie']);
  assert.deepEqual(res.rankCounts, { 1: 3, 2: 1, 3: 1 });

  const byId = new Map(res.candidates.map((c) => [c.id, c]));


  for (const c of res.candidates) {
    assert.equal(c.dominated_by.includes(c.id), false, `${c.id} must never dominate itself`);
    for (const domId of c.dominated_by) {
      const dom = byId.get(domId);
      assert.equal(dom.dominated_by.includes(c.id), false, `asymmetry violated between ${domId} and ${c.id}`);
    }
  }


  assert.equal(byId.get('c_eps_tie').is_pareto_optimal, true);
  assert.equal(byId.get('c_eps_tie').pareto_rank, 1);
  assert.deepEqual(byId.get('c_eps_tie').dominated_by, []);


  const epsBreak = computeParetoFrontier([
    makeCandidate('e1', 'E1', { after_scc_nodes: 0, after_sdp_violations: 1, after_hhi_in: 0.20 }, { affected_modules_count: 4 }),
    makeCandidate('e2', 'E2', { after_scc_nodes: 0, after_sdp_violations: 1, after_hhi_in: 0.20 + 5e-9 }, { affected_modules_count: 4 }),
  ], DEFAULT_OBJECTIVES);
  assert.deepEqual(epsBreak.paretoFrontierIds, ['e1']);
  assert.equal(epsBreak.candidates[1].pareto_rank, 2);
  assert.deepEqual(epsBreak.candidates[1].dominance_witnesses, [
    { by_id: 'e1', by_label: 'E1', strictly_better_on: ['after_hhi_in'] },
  ]);


  const mid = byId.get('c_mid');
  assert.equal(mid.is_pareto_optimal, false);
  assert.equal(mid.pareto_rank, 2);
  assert.deepEqual(mid.dominated_by, ['c_eps_tie', 'c_front_a', 'c_front_b']);
  assert.equal(mid.dominance_witnesses.length, 3);
  const wA = mid.dominance_witnesses.find((w) => w.by_id === 'c_front_a');
  assert.equal(wA.by_label, 'Deep Cycle Cut');
  assert.deepEqual(wA.strictly_better_on, [
    'after_scc_nodes',
    'after_sdp_violations',
    'after_hhi_in',
    'affected_modules_count',
  ]);
  const wB = mid.dominance_witnesses.find((w) => w.by_id === 'c_front_b');
  assert.deepEqual(wB.strictly_better_on, [
    'after_sdp_violations',
    'after_hhi_in',
    'affected_modules_count',
  ]);


  const bot = byId.get('c_bottom');
  assert.equal(bot.is_pareto_optimal, false);
  assert.equal(bot.pareto_rank, 3);
  assert.deepEqual(bot.dominated_by, ['c_eps_tie', 'c_front_a', 'c_front_b', 'c_mid']);
});

test('Objective-toggle frontier shift proof: toggling affected_modules_count moves candidates on and off Rank-1', () => {


  const candidates = [
    makeCandidate(
      'broad_decouple',
      'Broad Full Decouple',
      { after_scc_nodes: 0, after_sdp_violations: 0, after_hhi_in: 0.14 },
      { affected_modules_count: 14, affected_unproven_count: 8, cut_edges_count: 6 },
    ),
    makeCandidate(
      'surgical_cut',
      'Surgical 1-Edge Cut',
      { after_scc_nodes: 2, after_sdp_violations: 1, after_hhi_in: 0.22 },
      { affected_modules_count: 2, affected_unproven_count: 0, cut_edges_count: 1 },
    ),
  ];


  const structuralOnly = computeParetoFrontier(candidates, [
    'after_scc_nodes',
    'after_sdp_violations',
    'after_hhi_in',
  ]);
  assert.deepEqual(structuralOnly.paretoFrontierIds, ['broad_decouple']);
  assert.equal(structuralOnly.candidates[0].is_pareto_optimal, true);
  assert.equal(structuralOnly.candidates[0].pareto_rank, 1);
  assert.equal(structuralOnly.candidates[1].is_pareto_optimal, false);
  assert.equal(structuralOnly.candidates[1].pareto_rank, 2);
  assert.deepEqual(structuralOnly.candidates[1].dominated_by, ['broad_decouple']);
  assert.ok(structuralOnly.omittedObjectives.includes('affected_modules_count'));


  const withScope = computeParetoFrontier(candidates, [
    'after_scc_nodes',
    'after_sdp_violations',
    'after_hhi_in',
    'affected_modules_count',
  ]);
  assert.deepEqual(withScope.paretoFrontierIds, ['broad_decouple', 'surgical_cut']);
  assert.equal(withScope.candidates[0].is_pareto_optimal, true);
  assert.equal(withScope.candidates[1].is_pareto_optimal, true);
  assert.equal(withScope.candidates[1].pareto_rank, 1);
  assert.deepEqual(withScope.candidates[1].dominated_by, []);
  assert.equal(withScope.omittedObjectives.includes('affected_modules_count'), false);


  const toggledBack = computeParetoFrontier(candidates, [
    'after_scc_nodes',
    'after_sdp_violations',
    'after_hhi_in',
  ]);
  assert.deepEqual(toggledBack.paretoFrontierIds, ['broad_decouple']);
  assert.equal(toggledBack.candidates[1].pareto_rank, 2);
});

test('Missing, null, NaN, Infinity, undefined, and empty-string metrics fail closed (null-never-zero)', () => {
  const candidates = [
    makeCandidate('null_hhi', 'Missing HHI', { after_scc_nodes: 0, after_sdp_violations: 0, after_hhi_in: null }, { affected_modules_count: 1 }),
    makeCandidate('nan_hhi', 'NaN HHI', { after_scc_nodes: 0, after_sdp_violations: 0, after_hhi_in: Number.NaN }, { affected_modules_count: 1 }),
    makeCandidate('inf_hhi', 'Infinity HHI', { after_scc_nodes: 0, after_sdp_violations: 0, after_hhi_in: Number.POSITIVE_INFINITY }, { affected_modules_count: 1 }),
    makeCandidate('empty_hhi', 'Empty String HHI', { after_scc_nodes: 0, after_sdp_violations: 0, after_hhi_in: '' }, { affected_modules_count: 1 }),
    makeCandidate('complete_good', 'Complete Good', { after_scc_nodes: 1, after_sdp_violations: 1, after_hhi_in: 0.25 }, { affected_modules_count: 2 }),
    makeCandidate('complete_worse', 'Complete Worse', { after_scc_nodes: 4, after_sdp_violations: 3, after_hhi_in: 0.55 }, { affected_modules_count: 6 }),
  ];

  const res = computeParetoFrontier(candidates, DEFAULT_OBJECTIVES);
  const byId = new Map(res.candidates.map((c) => [c.id, c]));


  for (const badId of ['null_hhi', 'nan_hhi', 'inf_hhi', 'empty_hhi']) {
    assert.deepEqual(byId.get(badId).missing_objectives, ['after_hhi_in']);
    assert.equal(byId.get('complete_worse').dominated_by.includes(badId), false, `${badId} must NOT dominate complete_worse`);
    assert.equal(byId.get('complete_good').dominated_by.includes(badId), false, `${badId} must NOT dominate complete_good`);
    assert.equal(byId.get(badId).dominated_by.length, 0, `${badId} must NOT be falsely dominated across unobserved metric`);
  }


  assert.deepEqual(byId.get('complete_worse').dominated_by, ['complete_good']);
  assert.equal(byId.get('complete_worse').pareto_rank, 2);


  const withoutHhi = computeParetoFrontier(
    [candidates[0], candidates[4], candidates[5]],
    ['after_scc_nodes', 'after_sdp_violations', 'affected_modules_count'],
  );
  assert.deepEqual(withoutHhi.paretoFrontierIds, ['null_hhi']);
  assert.equal(withoutHhi.candidates[1].pareto_rank, 2);
  assert.equal(withoutHhi.candidates[2].pareto_rank, 3);
});

test('compareAlternatives builds complete 5-family matrix and concrete pairwise tradeoff explanations', () => {
  const candA = makeCandidate(
    'cand_a',
    'Option A',
    {
      after_scc_nodes: 2,
      after_beta_1: 3,
      after_sdp_violations: 1,
      after_hhi_in: 0.24,
      after_max_cb_dir: 0.18,
      delta_reachability_pairs: -10,
    },
    {
      affected_modules_count: 6,
      affected_unproven_count: 4,
      cut_edges_count: 3,
    },
  );
  const candB = makeCandidate(
    'cand_b',
    'Option B',
    {
      after_scc_nodes: 6,
      after_beta_1: 5,
      after_sdp_violations: 2,
      after_hhi_in: 0.30,
      after_max_cb_dir: 0.22,
      delta_reachability_pairs: -4,
    },
    {
      affected_modules_count: 3,
      affected_unproven_count: 1,
      cut_edges_count: 1,
    },
  );

  const cmp = compareAlternatives(
    [candA, candB],
    ['cand_a', 'cand_b'],
    ['after_scc_nodes', 'affected_unproven_count'],
  );

  assert.equal(cmp.schema_version, DESIGN_SPACE_SCHEMA);
  assert.equal(cmp.guardrail, PARETO_GUARDRAIL_TEXT);
  assert.equal(cmp.families.length, 5);
  assert.deepEqual(
    cmp.families.map((f) => f.label),
    ['Coupling', 'Cycles', 'Concentration', 'Interface Stability', 'Governed Work Scope'],
  );
  assert.equal(COMPARISON_FAMILIES.length, 5);
  assert.equal(cmp.rows.length, 9);

  const sccRow = cmp.rows.find((r) => r.objective_id === 'after_scc_nodes');
  assert.deepEqual(sccRow.bestCandidateIds, ['cand_a']);
  assert.equal(sccRow.spread, 4);
  assert.equal(sccRow.selected, true);

  const unprovenRow = cmp.rows.find((r) => r.objective_id === 'affected_unproven_count');
  assert.deepEqual(unprovenRow.bestCandidateIds, ['cand_b']);
  assert.equal(unprovenRow.spread, 3);
  assert.equal(unprovenRow.selected, true);

  assert.equal(cmp.pairwise.length, 1);
  const pair = cmp.pairwise[0];
  assert.equal(pair.relation, 'incomparable_tradeoff');
  assert.equal(pair.a_dominates_b, false);
  assert.equal(pair.b_dominates_a, false);
  assert.match(pair.explanation, /Option A improves SCC Nodes by -4 nodes/);
  assert.match(pair.explanation, /Option B touches 3 fewer unproven modules/);
});

test('buildDesignSpaceAmnionBrief enforces non-authority, guardrail, citations, cautions, and zero-CLI suggestedIntent', () => {
  const candidates = [
    makeCandidate(
      'alt_1',
      'MFAS Edge Cut',
      { after_scc_nodes: 0, after_sdp_violations: 1, after_hhi_in: 0.21, delta_sdp_net: 0 },
      { affected_modules: ['src/core', 'src/error'], affected_modules_count: 2, affected_unproven_count: 1, cut_edges_count: 1 },
    ),
    makeCandidate(
      'alt_2',
      'Risky Bridge Cut',
      { after_scc_nodes: 1, after_sdp_violations: 3, after_hhi_in: 0.16, extra_component_splits: 1, delta_sdp_net: 2 },
      { affected_modules: ['src/bridge'], affected_modules_count: 1, affected_unproven_count: 1, cut_edges_count: 1 },
      { sensitivity_class: 'fragility_cliff' },
    ),
    makeCandidate(
      'alt_3',
      'Dominated Cut',
      { after_scc_nodes: 4, after_sdp_violations: 4, after_hhi_in: 0.45 },
      { affected_modules: ['src/x', 'src/y', 'src/z'], affected_modules_count: 3, affected_unproven_count: 2, cut_edges_count: 2 },
    ),
  ];

  const frontier = computeParetoFrontier(candidates, DEFAULT_OBJECTIVES);
  const brief = buildDesignSpaceAmnionBrief(
    { ...frontier, rev: 'deadbeef12', stratum: 'code_graph', coverage: { truncated: true } },
    ['alt_1', 'alt_2'],
  );

  assert.equal(brief.guardrail, PARETO_GUARDRAIL_TEXT);
  assert.match(brief.headline, /2 of 3/);
  assert.match(brief.tradeoffSummary, /zero governance authority/i);
  assert.equal(brief.frontierCitations.length, 2);
  assert.deepEqual(brief.frontierCitations.map((c) => c.candidate_id), ['alt_1', 'alt_2']);


  const cautionBlob = brief.cautionItems.join('\n');
  assert.match(cautionBlob, /do NOT mutate repository/i);
  assert.match(cautionBlob, /Omitted structural objectives/i);
  assert.match(cautionBlob, /Fragility cliff warning/i);
  assert.match(cautionBlob, /Rebound SDP cascade warning/i);
  assert.match(cautionBlob, /observed_unproven/i);
  assert.match(cautionBlob, /incomplete or truncated/i);


  const intent = brief.suggestedIntent('alt_1');
  assert.equal(intent.candidate_id, 'alt_1');
  assert.equal(intent.rev, 'deadbeef12');
  assert.equal(intent.contains_hypothetical, true);
  assert.equal(intent.executes_hypotheticals, false);
  assert.equal(intent.mutates_repository, false);
  assert.equal(intent.governance_authority, 'none');
  assert.equal(intent.zero_cli_commands, true);
  assert.equal(intent.guardrail, PARETO_GUARDRAIL_TEXT);
  assert.deepEqual(intent.scope_ids, ['src/a', 'src/b', 'src/core', 'src/error']);
  assert.equal(intent.summary_text.includes('\u2014'), false);
  assert.equal(/\bdecapod\s+(todo|validate|govern|workspace|session)\b/.test(intent.summary_text), false);


  const emptyBrief = buildDesignSpaceAmnionBrief({ candidates: [] });
  assert.equal(emptyBrief.guardrail, PARETO_GUARDRAIL_TEXT);
  assert.equal(emptyBrief.frontierCitations.length, 0);
  assert.equal(emptyBrief.suggestedIntent(null).governance_authority, 'none');
});

test('computeSensitivityOverlayFromSpectrum classifies all 5 classes, normalizes [0, 1], and packs <= 16 Wendland seeds', () => {
  const spectrum = {
    schema_version: SENSITIVITY_SPECTRUM_SCHEMA,
    stratum: 'code_graph',
    edges: [
      { from: 'src/core', to: 'src/leaf', delta: { extra_component_splits: 1, delta_beta_0: 1 } },
      { from: 'src/api', to: 'src/state', delta: { delta_sdp_net: 2, sdp_cascade_created: 2 } },
      { from: 'src/cyc_a', to: 'src/cyc_b', delta: { delta_scc_nodes: -5, delta_scc_count: -1, delta_reachability_pairs: -8 } },
      { from: 'src/util', to: 'src/fmt', delta: { delta_beta_1: -1 } },
      { from: 'src/doc', to: 'src/readme', delta: { delta_scc_nodes: 0, delta_sdp_net: 0, delta_beta_1: 0 } },
    ],
    modules: [
      { module_id: 'src/core', x: 1.2, z: -0.6, delta: { extra_component_splits: 1 } },
      { module_id: 'src/api', x: -1.4, z: 0.8, classification: 'rebound_trap', score: 0.88 },
      { module_id: 'src/cyc_a', x: 0.4, z: 1.5, classification: 'super_linear_leverage', score: 0.92 },
      { module_id: 'src/util', x: -0.5, z: -1.3, classification: 'improvement', score: 0.41 },
      { module_id: 'src/doc', x: 2.1, z: 0.2, classification: 'neutral_or_local', score: 0.0 },
    ],
  };

  const overlay = computeSensitivityOverlayFromSpectrum(spectrum);
  assert.equal(overlay.schema_version, SENSITIVITY_SPECTRUM_SCHEMA);
  assert.equal(overlay.active, true);
  assert.equal(overlay.sigma, 1.45);
  assert.equal(overlay.guardrail, PARETO_GUARDRAIL_TEXT);


  assert.deepEqual(
    overlay.edges.map((e) => e.classification),
    ['fragility_cliff', 'rebound_trap', 'super_linear_leverage', 'improvement', 'neutral_or_local'],
  );


  for (const e of overlay.edges) {
    assert.ok(SENSITIVITY_CLASSES.includes(e.classification));
    assert.ok(Number.isFinite(e.scalar) && e.scalar >= 0 && e.scalar <= 1);
  }
  for (const m of overlay.modules) {
    assert.ok(SENSITIVITY_CLASSES.includes(m.classification));
    assert.ok(Number.isFinite(m.scalar) && m.scalar >= 0 && m.scalar <= 1);
  }

  assert.equal(overlay.moduleById['src/core'].classification, 'fragility_cliff');
  assert.equal(overlay.moduleById['src/api'].classification, 'rebound_trap');
  assert.equal(overlay.moduleById['src/cyc_a'].classification, 'super_linear_leverage');
  assert.equal(overlay.moduleById['src/util'].classification, 'improvement');
  assert.equal(overlay.moduleById['src/doc'].classification, 'neutral_or_local');

  assert.ok(overlay.counts.fragility_cliff >= 1);
  assert.ok(overlay.counts.rebound_trap >= 1);
  assert.ok(overlay.counts.super_linear_leverage >= 1);
  assert.ok(overlay.kernelSeeds.length > 0 && overlay.kernelSeeds.length <= 16);


  const manyModules = Array.from({ length: 30 }, (_, i) => ({
    module_id: `mod_${i}`,
    classification: i % 3 === 0 ? 'fragility_cliff' : (i % 3 === 1 ? 'rebound_trap' : 'super_linear_leverage'),
    score: 0.5 + (i % 10) * 0.05,
    x: i * 0.1,
    z: -i * 0.1,
  }));
  const capped = computeSensitivityOverlayFromSpectrum({ modules: manyModules });
  assert.equal(capped.kernelSeeds.length, 16);


  const inactive = computeSensitivityOverlayFromSpectrum(null);
  assert.equal(inactive.active, false);
  assert.equal(inactive.kernelSeeds.length, 0);
  assert.equal(inactive.counts.fragility_cliff, 0);
});

test('evaluateCloudDesignSpaceFallback discloses cloud_bounded_projection_scope and fails closed on server-only metrics', () => {
  const metricsPayload = {
    repository: 'decapod/dactyl',
    revision: { sha: 'abc1234567' },
    code_graph: {
      v: 8,
      e_dir: 12,
      beta_1: 5,
      sccs: [['src/a', 'src/b', 'src/c']],
      sdp_violations: [{ from: 'src/a', to: 'src/b', i_from: 0.2, i_to: 0.8, delta_i: 0.6 }],
      hhi_in: 0.28,
      modules: [
        { id: 'src/a', cb_dir: 0.42 },
        { id: 'src/b', cb_dir: 0.15 },
      ],
    },
    four_reality: {
      observed_unproven: {
        count: 2,
        entity_ids: ['decapod/dactyl::source_component::src/b', 'decapod/dactyl::source_component::src/core'],
      },
    },
  };
  const surgicalPayload = {
    stratum: 'code_graph',
    mfas: {
      sccs: [
        {
          scc_index: 0,
          members: ['src/a', 'src/b', 'src/c'],
          node_count: 3,
          cut_size: 1,
          cut_edges: [{ from: 'src/c', to: 'src/a' }],
          solver_proof: 'exact_minimal',
          verified_acyclic: true,
        },
      ],
    },
    articulation_and_bridges: {
      articulation_points: [
        { module_id: 'src/core', extra_splits: 2, undir_degree: 4, bridge_count: 2, cb_dir: 0.0 },
      ],
      bridges: [
        { from: 'src/core', to: 'src/leaf', directed_edges: [{ from: 'src/core', to: 'src/leaf' }], component_sizes: [6, 2] },
      ],
    },
  };

  const cloud = evaluateCloudDesignSpaceFallback(metricsPayload, surgicalPayload);
  assert.equal(cloud.schema_version, DESIGN_SPACE_SCHEMA);
  assert.equal(cloud.scope, 'cloud_bounded_projection_scope');
  assert.equal(cloud.read_only, true);
  assert.equal(cloud.cloud_bounded, true);
  assert.match(cloud.disclosure, /cloud_bounded_projection_scope/);
  assert.equal(cloud.guardrail, PARETO_GUARDRAIL_TEXT);
  assert.ok(cloud.candidates.length >= 3);

  const mfasCand = cloud.candidates.find((c) => c.id === 'cloud_mfas_scc_0');
  assert.ok(mfasCand);
  assert.equal(mfasCand.metrics.after_scc_nodes, 0);
  assert.equal(mfasCand.metrics.after_sdp_violations, null, 'cascade SDP must stay null on Cloud projection');
  assert.equal(mfasCand.metrics.after_hhi_in, null, 'post-cut HHI must stay null on Cloud projection');
  assert.equal(mfasCand.governed_work.affected_modules_count, 3);
  assert.equal(mfasCand.governed_work.affected_unproven_count, 1);
  assert.equal(mfasCand.governed_work.cut_edges_count, 1);

  assert.equal(cloud.sensitivityOverlay.active, true);
  assert.ok(cloud.sensitivityOverlay.counts.fragility_cliff >= 1);
  assert.ok(cloud.brief.cautionItems.some((item) => item.includes('cloud_bounded_projection_scope')));
});

test('WebGL2 structural_sensitivity lens: Wendland C^2 sigma=1.45, +0 draw calls, Dark/Light collars, 0.0 XZ drift, and clean clear', () => {
  const gl = makeMockWebGL2Context();
  const fakeCanvas = {
    width: 1200,
    height: 800,
    style: {},
    getContext() { return gl; },
    addEventListener() {},
    removeEventListener() {},
  };

  const eng = new WebGL2SpecimenEngine(fakeCanvas);
  eng.resize(1200, 800, 1);

  const scene = {
    source: { mode: 'git_codebase_mesh' },
    entities: [
      {
        canonical_id: 'repo::source_component::src/core',
        key: { kind: 'source_component', id: 'src/core' },
        label: 'src/core',
        stratum: 'root',
        authority: 'canonical_record',
        fields: { source_bytes: 8000, layer: 'core' },
        coordinates: { x: 20, y: 0, z: -15, radius: 8 },
      },
      {
        canonical_id: 'repo::source_component::src/api',
        key: { kind: 'source_component', id: 'src/api' },
        label: 'src/api',
        stratum: 'growth',
        authority: 'canonical_record',
        fields: { source_bytes: 6000, layer: 'surface' },
        coordinates: { x: -25, y: 0, z: 18, radius: 8 },
      },
      {
        canonical_id: 'repo::source_component::src/cyc_a',
        key: { kind: 'source_component', id: 'src/cyc_a' },
        label: 'src/cyc_a',
        stratum: 'growth',
        authority: 'canonical_record',
        fields: { source_bytes: 5400, layer: 'domain' },
        coordinates: { x: 10, y: 0, z: 22, radius: 8 },
      },
      {
        canonical_id: 'repo::source_component::src/leaf',
        key: { kind: 'source_component', id: 'src/leaf' },
        label: 'src/leaf',
        stratum: 'living_object',
        authority: 'canonical_record',
        fields: { source_bytes: 2200, layer: 'leaf' },
        coordinates: { x: -10, y: 0, z: -24, radius: 7 },
      },
    ],
    edges: [
      { edge_id: 'e1', from_canonical_id: 'repo::source_component::src/core', to_canonical_id: 'repo::source_component::src/leaf', basis: 'explicit_fk' },
      { edge_id: 'e2', from_canonical_id: 'repo::source_component::src/api', to_canonical_id: 'repo::source_component::src/core', basis: 'explicit_fk' },
      { edge_id: 'e3', from_canonical_id: 'repo::source_component::src/cyc_a', to_canonical_id: 'repo::source_component::src/api', basis: 'explicit_fk' },
      { edge_id: 'e4', from_canonical_id: 'repo::source_component::src/api', to_canonical_id: 'repo::source_component::src/cyc_a', basis: 'explicit_fk' },
    ],
  };

  eng.setScene(scene);


  const baselineXZ = new Map();
  for (const [cid, pos] of eng._renderPosMap.entries()) {
    baselineXZ.set(cid, [pos[0], pos[2]]);
  }
  assert.equal(baselineXZ.size, 4);

  const initialStats = eng.getDesignSpaceStats();
  assert.equal(initialStats.sensitivityActive, false);
  assert.equal(initialStats.kernelCount, 0);
  assert.equal(initialStats.cliffCount, 0);
  assert.equal(initialStats.trapCount, 0);
  assert.equal(initialStats.leverageCount, 0);

  const overlay = computeSensitivityOverlayFromSpectrum({
    schema_version: SENSITIVITY_SPECTRUM_SCHEMA,
    stratum: 'code_graph',
    modules: [
      { module_id: 'src/core', classification: 'fragility_cliff', score: 0.96 },
      { module_id: 'src/api', classification: 'rebound_trap', score: 0.82 },
      { module_id: 'src/cyc_a', classification: 'super_linear_leverage', score: 0.78 },
      { module_id: 'src/leaf', classification: 'neutral_or_local', score: 0.0 },
    ],
  });


  const statsDark = eng.setSensitivityField(overlay);
  assert.equal(statsDark.sensitivityActive, true);
  assert.equal(statsDark.analyticalField, 'structural_sensitivity');
  assert.equal(statsDark.sigma, 1.45);
  assert.equal(statsDark.kernelCount, 3);
  assert.equal(statsDark.cliffCount, 1);
  assert.equal(statsDark.trapCount, 1);
  assert.equal(statsDark.leverageCount, 1);
  assert.equal(statsDark.collarCount, 3);
  assert.equal(statsDark.maxHorizontalDrift, 0);


  assert.equal(eng.terrainMeshData.analyticalField, 'structural_sensitivity');
  const terrainBuild = buildTopologicalTerrainMesh(eng.layoutList, {
    gridRes: 24,
    analyticalField: 'structural_sensitivity',
    sensitivityOverlay: overlay,
  });
  assert.equal(terrainBuild.analyticalField, 'structural_sensitivity');
  assert.ok(terrainBuild.triangleCount > 0);


  const darkCollarMap = new Map(eng.frontierState.sensitivityCollars.map((c) => [c.module_id, c]));
  assert.deepEqual(darkCollarMap.get('src/core').color, [...SENSITIVITY_PALETTE.fragility_cliff.dark]);
  assert.deepEqual(darkCollarMap.get('src/api').color, [...SENSITIVITY_PALETTE.rebound_trap.dark]);
  assert.deepEqual(darkCollarMap.get('src/cyc_a').color, [...SENSITIVITY_PALETTE.super_linear_leverage.dark]);


  const frameOut = eng.renderFrame(16);
  assert.equal(gl._uniformsSet.get('uAnalyticalMode'), 4.0);
  assert.equal(gl._uniformsSet.get('uWendlandEnabled'), 1.0);
  assert.equal(gl._uniformsSet.get('uWendlandSigma'), 1.45);
  assert.equal(gl._uniformsSet.get('uWendlandCount'), 3);
  const uploadedKernels = gl._uniformsSet.get('uWendlandKernels[0]');
  assert.equal(uploadedKernels.length, 64);
  assert.equal(uploadedKernels[3], 4.0, 'kernel 0 packs fragility_cliff class code in vec4.w');
  assert.equal(frameOut.designSpace.sensitivityActive, true);


  eng.updateState({ theme: 'light' });
  const lightCollarMap = new Map(eng.frontierState.sensitivityCollars.map((c) => [c.module_id, c]));
  assert.deepEqual(lightCollarMap.get('src/core').color, [...SENSITIVITY_PALETTE.fragility_cliff.light]);
  assert.deepEqual(lightCollarMap.get('src/api').color, [...SENSITIVITY_PALETTE.rebound_trap.light]);
  assert.deepEqual(lightCollarMap.get('src/cyc_a').color, [...SENSITIVITY_PALETTE.super_linear_leverage.light]);
  assert.notDeepEqual(lightCollarMap.get('src/core').color, darkCollarMap.get('src/core').color);


  eng.setCounterfactualOverlay({
    id: 'pareto_1',
    counterfactual: {
      removed_edges: [{ from: 'src/cyc_a', to: 'src/api' }],
      affected_modules: ['src/cyc_a', 'src/api'],
    },
  });
  eng.setCounterfactualOverlay({
    id: 'pareto_2',
    counterfactual: {
      removed_edges: [{ from: 'src/core', to: 'src/leaf' }],
      affected_modules: ['src/core', 'src/leaf'],
    },
  });
  assert.equal(eng.getDesignSpaceStats().sensitivityActive, true, 'sensitivity lens stays intact across Pareto switches');
  assert.equal(eng.getDesignSpaceStats().kernelCount, 3);

  for (const [cid, [bx, bz]] of baselineXZ.entries()) {
    const cur = eng._renderPosMap.get(cid);
    assert.equal(Math.hypot(cur[0] - bx, cur[2] - bz), 0, `0.0 horizontal XZ drift required for ${cid}`);
  }


  const cleared = eng.setSensitivityField(null);
  assert.equal(cleared.sensitivityActive, false);
  assert.equal(cleared.kernelCount, 0);
  assert.equal(cleared.cliffCount, 0);
  assert.equal(cleared.trapCount, 0);
  assert.equal(cleared.leverageCount, 0);
  assert.equal(cleared.analyticalField, 'committed_bytes');
  assert.equal(cleared.maxHorizontalDrift, 0);
  assert.equal(eng.sensitivityCollarInstanced.instanceCount, 0);

  for (const [cid, [bx, bz]] of baselineXZ.entries()) {
    const cur = eng._renderPosMap.get(cid);
    assert.equal(Math.hypot(cur[0] - bx, cur[2] - bz), 0, `0.0 horizontal XZ drift after clear for ${cid}`);
  }

  eng.dispose();


  const fallbackCanvas = {
    width: 800,
    height: 600,
    style: {},
    getContext() { return null; },
    addEventListener() {},
    removeEventListener() {},
  };
  const fallbackEng = new WebGL2SpecimenEngine(fallbackCanvas);
  assert.equal(fallbackEng.supported, false);
  const fbStats = fallbackEng.setSensitivityField(computeSensitivityOverlayFromSpectrum({
    modules: [
      { module_id: 'm1', classification: 'fragility_cliff', score: 0.9, x: 1.0, z: -0.5 },
      { module_id: 'm2', classification: 'super_linear_leverage', score: 0.8, x: -1.0, z: 0.5 },
    ],
  }));
  assert.equal(fbStats.sensitivityActive, true);
  assert.equal(fbStats.kernelCount, 2);
  assert.equal(fbStats.cliffCount, 1);
  assert.equal(fbStats.leverageCount, 1);
  assert.equal(fallbackEng.setSensitivityField(null).sensitivityActive, false);
  fallbackEng.dispose();
});

test('Go wire-format parity: DesignSpaceResult and SensitivitySpectrumResult JSON ingest natively', () => {
  const goCandidates = [
    {
      candidate_id: 'cand_cut_01',
      label: 'Sever MFAS cut [src/c -> src/a]',
      classification: 'super_linear_leverage',
      extra_splits: 0,
      delta_beta_0: 0,
      perturbation: { op: 'sever_cut_set', edges: [{ from: 'src/c', to: 'src/a' }], stratum: 'code_graph' },
      perturbation_digest: 'sha256:aaa111',
      objectives: {
        coupling: { delta_reachability_pairs: -6, after_edges: 9 },
        dependency_cycles: { after_scc_nodes: 0, after_beta_1: 2, scc_split_detected: false },
        structural_concentration: { after_hhi_in: 0.21, after_max_cb_dir: 0.14 },
        interface_stability: { after_sdp_violations: 0, delta_sdp_net: -2, sdp_created_by_cascade_count: 0 },
        governed_work_scope: {
          affected_modules_count: 4,
          affected_unproven_count: 2,
          cut_edges_count: 1,
          affected_module_ids: ['src/a', 'src/b', 'src/c', 'src/d'],
        },
      },
      objective_vector: {
        after_scc_nodes: 0,
        after_beta_1: 2,
        after_sdp_violations: 0,
        after_hhi_in: 0.21,
        after_max_cb_dir: 0.14,
        delta_reachability_pairs: -6,
        affected_modules_count: 4,
        affected_unproven_count: 2,
        cut_edges_count: 1,
      },
    },
    {
      candidate_id: 'cand_omit_02',
      label: 'Omit src/core -> src/leaf',
      classification: 'fragility_cliff',
      extra_splits: 1,
      delta_beta_0: 1,
      perturbation: { op: 'omit_edge', from: 'src/core', to: 'src/leaf', stratum: 'code_graph' },
      perturbation_digest: 'sha256:bbb222',
      objectives: {
        coupling: { delta_reachability_pairs: -1, after_edges: 9 },
        dependency_cycles: { after_scc_nodes: 3, after_beta_1: 3, scc_split_detected: false },
        structural_concentration: { after_hhi_in: 0.29, after_max_cb_dir: 0.30 },
        interface_stability: { after_sdp_violations: 2, delta_sdp_net: 1, sdp_created_by_cascade_count: 1 },
        governed_work_scope: {
          affected_modules_count: 2,
          affected_unproven_count: 0,
          cut_edges_count: 1,
          affected_module_ids: ['src/core', 'src/leaf'],
        },
      },
      objective_vector: {
        after_scc_nodes: 3,
        after_beta_1: 3,
        after_sdp_violations: 2,
        after_hhi_in: 0.29,
        after_max_cb_dir: 0.30,
        delta_reachability_pairs: -1,
        affected_modules_count: 2,
        affected_unproven_count: 0,
        cut_edges_count: 1,
      },
    },
  ];

  const frontier = computeParetoFrontier(goCandidates, DEFAULT_OBJECTIVES);
  assert.deepEqual(frontier.paretoFrontierIds, ['cand_cut_01', 'cand_omit_02']);


  const shifted = computeParetoFrontier(goCandidates, ['after_scc_nodes', 'after_sdp_violations', 'after_hhi_in']);
  assert.deepEqual(shifted.paretoFrontierIds, ['cand_cut_01']);
  assert.equal(shifted.candidates[1].pareto_rank, 2);

  const brief = buildDesignSpaceAmnionBrief({ ...frontier, rev: 'cafebabe', stratum: 'code_graph' });
  const cautionBlob = brief.cautionItems.join('\n');
  assert.match(cautionBlob, /Fragility cliff warning/);
  assert.match(cautionBlob, /Rebound SDP cascade warning/);
  assert.deepEqual(brief.suggestedIntent('cand_cut_01').scope_ids, ['src/a', 'src/b', 'src/c', 'src/d']);

  const goSpectrum = {
    schema_version: SENSITIVITY_SPECTRUM_SCHEMA,
    stratum: 'code_graph',
    edge_sensitivities: [
      {
        target_kind: 'edge',
        from: 'src/core',
        to: 'src/leaf',
        classification: 'fragility_cliff',
        extra_splits: 1,
        sdp_created_by_cascade: 0,
        sensitivity_magnitude: 1.0,
        raw_sensitivity_l1: 6.0,
      },
    ],
    module_sensitivities: [
      {
        target_kind: 'module',
        module_id: 'src/core',
        classification: 'fragility_cliff',
        extra_splits: 1,
        sensitivity_magnitude: 1.0,
        raw_sensitivity_l1: 6.0,
      },
      {
        target_kind: 'module',
        module_id: 'src/api',
        classification: 'rebound_trap',
        extra_splits: 0,
        sdp_created_by_cascade: 2,
        scc_split_detected: true,
        sensitivity_magnitude: 0.75,
        raw_sensitivity_l1: 4.5,
      },
    ],
  };
  const ov = computeSensitivityOverlayFromSpectrum(goSpectrum);
  assert.equal(ov.active, true);
  assert.equal(ov.counts.fragility_cliff, 2);
  assert.equal(ov.counts.rebound_trap, 1);
  assert.equal(ov.moduleById['src/core'].scalar, 1);
  assert.equal(ov.moduleById['src/api'].scalar, 0.75);
});

test('Temporal design-space drift Go/JS parity: persisted/entered/exited Rank-1, emerged cliffs/traps, 5-family deltas, and metric relativity', () => {
  assert.equal(
    canonicalAlternativeId({ perturbation: { op: 'omit_edge', from: 'pkg/a', to: 'pkg/b' } }),
    'omit_edge:pkg/a->pkg/b',
  );
  assert.equal(
    canonicalAlternativeId({ perturbation: { op: 'isolate_module', module_id: 'pkg/core' } }),
    'isolate_module:pkg/core',
  );
  assert.equal(
    canonicalAlternativeId({ perturbation: { op: 'sever_cut_set', edges: [{ from: 'pkg/z', to: 'pkg/a' }, { from: 'pkg/a', to: 'pkg/b' }] } }),
    'sever_cut_set:pkg/a->pkg/b,pkg/z->pkg/a',
  );







  const fromReport = {
    schema_version: DESIGN_SPACE_SCHEMA,
    rev: '1111111111111111111111111111111111111111',
    stratum: 'code_graph',
    selected_objectives: DEFAULT_OBJECTIVES,
    candidates: [
      makeCandidate('f1', 'Omit pkg/a -> pkg/b', {
        after_scc_nodes: 0, after_beta_1: 1, after_sdp_violations: 0, after_hhi_in: 0.20, after_max_cb_dir: 0.10, delta_reachability_pairs: -4,
      }, { affected_modules_count: 3, affected_unproven_count: 1, cut_edges_count: 1 }, {
        perturbation: { op: 'omit_edge', from: 'pkg/a', to: 'pkg/b', stratum: 'code_graph' },
        classification: 'super_linear_leverage',
      }),
      makeCandidate('f2', 'Omit pkg/old -> pkg/a', {
        after_scc_nodes: 2, after_beta_1: 2, after_sdp_violations: 1, after_hhi_in: 0.25, after_max_cb_dir: 0.12, delta_reachability_pairs: -1,
      }, { affected_modules_count: 1, affected_unproven_count: 0, cut_edges_count: 1 }, {
        perturbation: { op: 'omit_edge', from: 'pkg/old', to: 'pkg/a', stratum: 'code_graph' },
        classification: 'improvement',
      }),
      makeCandidate('f3', 'Omit pkg/b -> pkg/c', {
        after_scc_nodes: 2, after_beta_1: 2, after_sdp_violations: 1, after_hhi_in: 0.25, after_max_cb_dir: 0.15, delta_reachability_pairs: -2,
      }, { affected_modules_count: 4, affected_unproven_count: 2, cut_edges_count: 1 }, {
        perturbation: { op: 'omit_edge', from: 'pkg/b', to: 'pkg/c', stratum: 'code_graph' },
        classification: 'neutral_or_local',
      }),
      makeCandidate('f4', 'Omit pkg/u -> pkg/v', {
        after_scc_nodes: 3, after_beta_1: 2, after_sdp_violations: 2, after_hhi_in: 0.30, after_max_cb_dir: 0.18, delta_reachability_pairs: -1, delta_sdp_net: -1, sdp_cascade_created: 0,
      }, { affected_modules_count: 5, affected_unproven_count: 1, cut_edges_count: 1 }, {
        perturbation: { op: 'omit_edge', from: 'pkg/u', to: 'pkg/v', stratum: 'code_graph' },
        classification: 'improvement',
      }),
      makeCandidate('f5', 'Isolate pkg/hub', {
        after_scc_nodes: 3, after_beta_1: 2, after_sdp_violations: 2, after_hhi_in: 0.32, after_max_cb_dir: 0.20, delta_reachability_pairs: -2, extra_component_splits: 1, delta_beta_0: 1,
      }, { affected_modules_count: 5, affected_unproven_count: 1, cut_edges_count: 3 }, {
        perturbation: { op: 'isolate_module', module_id: 'pkg/hub', stratum: 'code_graph' },
        classification: 'fragility_cliff',
      }),
    ],
    sensitivity: {
      edge_sensitivities: [
        { target_kind: 'edge', from: 'pkg/core', to: 'pkg/leaf', classification: 'neutral_or_local', extra_splits: 0, delta_beta_0: 0 },
      ],
    },
  };









  const toReport = {
    schema_version: DESIGN_SPACE_SCHEMA,
    rev: '2222222222222222222222222222222222222222',
    stratum: 'code_graph',
    selected_objectives: DEFAULT_OBJECTIVES,
    candidates: [
      makeCandidate('t1', 'Omit pkg/a -> pkg/b', {
        after_scc_nodes: 0, after_beta_1: 1, after_sdp_violations: 0, after_hhi_in: 0.22, after_max_cb_dir: 0.11, delta_reachability_pairs: -6,
      }, { affected_modules_count: 3, affected_unproven_count: 1, cut_edges_count: 1 }, {
        perturbation: { op: 'omit_edge', from: 'pkg/a', to: 'pkg/b', stratum: 'code_graph' },
        classification: 'super_linear_leverage',
      }),
      makeCandidate('t2', 'Omit pkg/b -> pkg/c', {
        after_scc_nodes: 1, after_beta_1: 1, after_sdp_violations: 0, after_hhi_in: 0.24, after_max_cb_dir: 0.14, delta_reachability_pairs: -3,
      }, { affected_modules_count: 2, affected_unproven_count: 0, cut_edges_count: 1 }, {
        perturbation: { op: 'omit_edge', from: 'pkg/b', to: 'pkg/c', stratum: 'code_graph' },
        classification: 'improvement',
      }),
      makeCandidate('t3', 'Sever MFAS cut [pkg/z -> pkg/x]', {
        after_scc_nodes: 0, after_beta_1: 0, after_sdp_violations: 1, after_hhi_in: 0.15, after_max_cb_dir: 0.08, delta_reachability_pairs: -8,
      }, { affected_modules_count: 4, affected_unproven_count: 1, cut_edges_count: 1 }, {
        perturbation: { op: 'sever_cut_set', edges: [{ from: 'pkg/z', to: 'pkg/x' }], stratum: 'code_graph' },
        classification: 'super_linear_leverage',
      }),
      makeCandidate('t4', 'Omit pkg/u -> pkg/v', {
        after_scc_nodes: 3, after_beta_1: 2, after_sdp_violations: 3, after_hhi_in: 0.31, after_max_cb_dir: 0.19, delta_reachability_pairs: -1, delta_sdp_net: 1, sdp_cascade_created: 2,
      }, { affected_modules_count: 5, affected_unproven_count: 1, cut_edges_count: 1 }, {
        perturbation: { op: 'omit_edge', from: 'pkg/u', to: 'pkg/v', stratum: 'code_graph' },
        classification: 'rebound_trap',
      }),
      makeCandidate('t5', 'Isolate pkg/hub', {
        after_scc_nodes: 3, after_beta_1: 2, after_sdp_violations: 2, after_hhi_in: 0.32, after_max_cb_dir: 0.20, delta_reachability_pairs: -2, extra_component_splits: 1, delta_beta_0: 1,
      }, { affected_modules_count: 5, affected_unproven_count: 1, cut_edges_count: 3 }, {
        perturbation: { op: 'isolate_module', module_id: 'pkg/hub', stratum: 'code_graph' },
        classification: 'fragility_cliff',
      }),
    ],
    sensitivity: {
      edge_sensitivities: [
        { target_kind: 'edge', from: 'pkg/core', to: 'pkg/leaf', classification: 'fragility_cliff', extra_splits: 1, delta_beta_0: 1 },
      ],
    },
  };

  const drift = computeTemporalDesignSpaceDrift(fromReport, toReport);


  assert.equal(drift.schema_version, TEMPORAL_DESIGN_SPACE_SCHEMA);
  assert.equal(drift.kind, TEMPORAL_EPISTEMIC_KIND);
  assert.equal(drift.mutates_repository, false);
  assert.equal(drift.proves_runtime_behavior, false);
  assert.equal(drift.governance_authority, 'none');
  assert.equal(drift.pareto_metric_relativity_disclosure, PARETO_GUARDRAIL_TEXT);


  assert.deepEqual(drift.persisted_pareto_optimal, ['omit_edge:pkg/a->pkg/b']);
  assert.deepEqual(drift.entered_pareto_frontier, ['omit_edge:pkg/b->pkg/c', 'sever_cut_set:pkg/z->pkg/x']);
  assert.deepEqual(drift.exited_pareto_frontier, ['omit_edge:pkg/old->pkg/a']);


  assert.deepEqual(
    drift.emerged_fragility_cliffs.map((c) => c.canonical_alternative_id),
    ['omit_edge:pkg/core->pkg/leaf'],
  );
  assert.deepEqual(
    drift.emerged_rebound_traps.map((c) => c.canonical_alternative_id),
    ['omit_edge:pkg/u->pkg/v'],
  );


  const rising = drift.alternatives.find((a) => a.canonical_alternative_id === 'omit_edge:pkg/b->pkg/c');
  assert.equal(rising.availability, 'matched_both');
  assert.equal(rising.rank_from, 2);
  assert.equal(rising.rank_to, 1);
  assert.equal(rising.delta_rank, -1);
  assert.equal(rising.delta_coupling, -1);
  assert.equal(rising.delta_cycles, -1);
  assert.equal(rising.delta_interface_stability, -1);
  assert.equal(rising.delta_governed_work_scope, -2);
  assert.equal(Math.abs(rising.delta_concentration - (-0.01)) < 1e-9, true);

  const exited = drift.alternatives.find((a) => a.canonical_alternative_id === 'omit_edge:pkg/old->pkg/a');
  assert.equal(exited.availability, 'only_at_from');
  assert.equal(exited.rank_to, null);
  assert.equal(exited.delta_cycles, null);


  const shiftedDrift = computeTemporalDesignSpaceDrift(fromReport, toReport, {
    selectedObjectives: ['after_scc_nodes', 'after_sdp_violations', 'after_hhi_in'],
  });
  assert.deepEqual(shiftedDrift.entered_pareto_frontier, ['sever_cut_set:pkg/z->pkg/x']);
  assert.equal(shiftedDrift.entered_pareto_frontier.includes('omit_edge:pkg/b->pkg/c'), false);


  const briefText = [
    drift.brief.headline,
    drift.brief.summary,
    ...drift.brief.frontier_shifts,
    ...drift.brief.hazard_emergence,
    ...drift.brief.explicit_limits,
  ].join('\n');
  assert.equal(briefText.includes('\u2014'), false);
});

test('Multi-stage DAG client validator supports filter/scc -> design_space_eval with hypothetical_derived taint', () => {
  const prog = buildDesignSpaceEvalProgram({
    scopeMode: 'scc_core',
    selectedObjectives: ['after_scc_nodes', 'after_sdp_violations', 'affected_modules_count'],
    maxCandidates: 16,
  });
  const res = validateReasoningProgram(prog);
  assert.equal(res.ok, true);
  assert.deepEqual(res.executionOrder, ['step_1', 'step_2']);
  assert.equal(res.typesByStage.step_2.kind, 'design_space_result');
  assert.equal(res.typesByStage.step_2.hypotheticalDerived, true);


  const badDirect = {
    ...prog,
    stages: [
      ...prog.stages,
      {
        id: 'step_3',
        kind: 'expr',
        expr: {
          op: 'intersect',
          children: [
            { op: 'stage_ref', stage_id: 'step_2' },
            { op: 'four_reality', state: 'observed_unproven' },
          ],
        },
      },
    ],
  };
  assert.equal(validateReasoningProgram(badDirect).ok, false);
});

test('Hygiene audit: zero unsafe DOM/eval, zero external CDNs, zero U+2014 em-dashes, zero CLI commands, and embed.go registration', () => {
  const auditedFiles = [
    'web/morphogenesis/design_space.js',
    'web/morphogenesis/reasoning_program.js',
    'web/morphogenesis/webgl2_engine.js',
    'web/morphogenesis/design_space.test.mjs',
    'web/embed.go',
  ];

  const dangerousDomRe = new RegExp('\\b(inner' + 'HTML|outer' + 'HTML|insertAdjacent' + 'HTML|document\\.write)\\b');
  const dangerousEvalRe = new RegExp('(\\beval\\s*\\(|\\bnew\\s+Function\\b)');
  const cdnRe = /https?:\/\/(cdn\.|unpkg\.com|cdnjs\.|cdn\.jsdelivr\.net|fonts\.googleapis\.com|esm\.sh)/i;
  const cliRe = /\bdecapod\s+(todo|workspace|session|validate|govern|rpc\s+--op|init)\b/;

  for (const rel of auditedFiles) {
    const src = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    assert.equal(src.includes('\u2014'), false, `${rel} must contain zero U+2014 em-dashes`);
    if (rel !== 'web/morphogenesis/design_space.test.mjs') {
      assert.equal(dangerousDomRe.test(src), false, `${rel} must contain zero unsafe HTML DOM APIs`);
      assert.equal(dangerousEvalRe.test(src), false, `${rel} must contain zero eval/Function calls`);
      assert.equal(cdnRe.test(src), false, `${rel} must contain zero external CDN URLs`);
      assert.equal(cliRe.test(src), false, `${rel} must contain zero human CLI commands`);
    }
  }

  const embedSrc = fs.readFileSync(path.join(repoRoot, 'web/embed.go'), 'utf8');
  assert.equal(
    embedSrc.includes('morphogenesis/design_space.js'),
    true,
    'web/embed.go must embed morphogenesis/design_space.js',
  );
});
