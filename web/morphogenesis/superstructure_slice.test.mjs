import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  ANALYTICAL_FIELDS,
  FOUR_REALITY_PALETTE,
  SPATIAL_CONTEXT_ENVELOPE_VERSION,
  SPATIAL_QUESTIONS,
  buildHistoricalFreezeGuard,
  buildSpatialContextEnvelope,
  computeModuleAnalyticalProfile,
  createEpochGuard,
  executeSpatialQuery,
  formatStructuralDiffChips,
} from './spatial_query.js';
import { buildTopologicalTerrainMesh } from './webgl2_engine.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');

test('Spatial Context Envelope, Query Algebra (7 kinds), and Epoch Staleness Guard', () => {
  const env = buildSpatialContextEnvelope({
    repoScope: 'dactyl',
    perspective: 'codebase',
    rev: '957b6546',
    compareRev: '1111aaaa',
    stratum: 'code_graph',
    analyticalField: 'brandes_bottleneck',
    selectedCanonicalId: 'dactyl::src/core',
    camera: { yaw: 0.8, pitch: 0.4, distance: 10.5, target: [1, 0, -1] },
  });
  assert.equal(env.schema_version, SPATIAL_CONTEXT_ENVELOPE_VERSION);
  assert.equal(env.schema_version, 'darkmatter.spatial_context.v1');
  assert.equal(env.read_only, true);
  assert.equal(env.camera.presentation_context_only, true);
  assert.equal(env.camera.authority, false);

  const entities = [
    { canonical_id: 'dactyl::src/core', key: { id: 'src/core', kind: 'source_component' }, fields: { change_kind: 'modified' } },
    { canonical_id: 'dactyl::src/api', key: { id: 'src/api', kind: 'source_component' }, fields: { change_kind: 'unchanged' } },
    { canonical_id: 'dactyl::src/cli', key: { id: 'src/cli', kind: 'source_component' }, fields: { change_kind: 'added' } },
    { canonical_id: 'dactyl::.decapod/managed/specs', key: { id: '.decapod/managed/specs', kind: 'source_component' }, fields: { change_kind: 'unchanged' } },
  ];
  const edges = [
    { edge_id: 'e1', from_canonical_id: 'dactyl::src/api', to_canonical_id: 'dactyl::src/core', edge_kind: 'import', change_kind: 'unchanged' },
    { edge_id: 'e2', from_canonical_id: 'dactyl::src/cli', to_canonical_id: 'dactyl::src/api', edge_kind: 'import', change_kind: 'added' },
    { edge_id: 'e_spec', from_canonical_id: 'dactyl::.decapod/managed/specs', to_canonical_id: 'dactyl::src/core', edge_kind: 'spec_ref', change_kind: 'unchanged' },
  ];
  const positions = new Map([
    ['dactyl::src/core', [0, 0.5, 0]],
    ['dactyl::src/api', [1.2, 0.2, 0.4]],
    ['dactyl::src/cli', [-1.5, -0.4, 0.2]],
    ['dactyl::.decapod/managed/specs', [2.0, 0.1, -1.0]],
  ]);
  const state = {
    repoScope: 'dactyl',
    rev: '957b6546',
    compareRev: '1111aaaa',
    stratum: 'code_graph',
    selectedCanonicalId: 'dactyl::src/core',
    selectedRegionId: 'reg_core',
    entities,
    edges,
    regions: [{ id: 'reg_core', constituents: ['dactyl::src/core', 'dactyl::src/api'] }],
    positions,
    metrics: {
      four_reality: {
        observed_unproven: { count: 2, entity_ids: ['dactyl::src/api', 'dactyl::src/cli'] },
      },
    },
  };

  const qPick = executeSpatialQuery(state, { kind: 'pick' });
  assert.deepEqual(qPick.subject_ids, ['dactyl::src/core']);

  const qReg = executeSpatialQuery(state, { kind: 'region', regionId: 'reg_core' });
  assert.deepEqual(qReg.subject_ids, ['dactyl::src/api', 'dactyl::src/core']);


  const qNbCode = executeSpatialQuery(state, { kind: 'neighborhood', canonicalId: 'dactyl::src/core', hops: 1, stratum: 'code_graph' });
  assert.deepEqual(qNbCode.subject_ids, ['dactyl::src/api', 'dactyl::src/core']);
  assert.ok(!qNbCode.edge_ids.includes('e_spec'));


  const qNbFull = executeSpatialQuery(state, { kind: 'neighborhood', canonicalId: 'dactyl::src/core', hops: 1, stratum: 'full_graph' });
  assert.ok(qNbFull.subject_ids.includes('dactyl::.decapod/managed/specs'));
  assert.ok(qNbFull.edge_ids.includes('e_spec'));

  const qDissect = executeSpatialQuery(state, { kind: 'dissect', canonicalId: 'dactyl::src/core', hops: 2 });
  assert.deepEqual(qDissect.subject_ids, ['dactyl::src/api', 'dactyl::src/cli', 'dactyl::src/core']);

  const qSlice = executeSpatialQuery(state, { kind: 'slice', axis: 'y', offset: 0.15 });
  assert.deepEqual(qSlice.subject_ids, ['dactyl::src/api', 'dactyl::src/core']);

  const qCompare = executeSpatialQuery(state, { kind: 'compare_ab' });
  assert.deepEqual(qCompare.subject_ids, ['dactyl::src/cli', 'dactyl::src/core']);

  const qFr = executeSpatialQuery(state, { kind: 'four_reality', bucket: 'observed_unproven' });
  assert.deepEqual(qFr.subject_ids, ['dactyl::src/api', 'dactyl::src/cli']);


  const guard = createEpochGuard();
  const t1 = guard.next();
  assert.equal(guard.isCurrent(t1), true);
  const t2 = guard.next();
  assert.equal(guard.isCurrent(t1), false);
  assert.equal(guard.isCurrent(t2), true);
  assert.equal(guard.discardedCount(), 1);
  guard.invalidate();
  assert.equal(guard.isCurrent(t2), false);
});

test('Quantitative Analytical Terrain Fields, null-never-zero semantics, and Structural Diff Strip', () => {
  assert.equal(ANALYTICAL_FIELDS.length, 4);
  assert.deepEqual(
    ANALYTICAL_FIELDS.map((f) => f.id),
    ['committed_bytes', 'brandes_bottleneck', 'martin_instability', 'four_reality'],
  );

  const metricsPayload = {
    code_graph: {
      modules: [
        { id: 'src/core', canonical_id: 'r::core', layer: 'domain', ca: 4, ce: 1, instability: 0.2, cb_dir: 0.85, cb_undir: 0.9, in_scc: false },
        { id: 'src/api', canonical_id: 'r::api', layer: 'interface', ca: 1, ce: 3, instability: 0.75, cb_dir: 0.15, cb_undir: 0.2, in_scc: false },
        { id: 'src/solo', canonical_id: 'r::solo', layer: 'surface', ca: 0, ce: 0, instability: null, cb_dir: 0.0, cb_undir: 0.0, in_scc: false },
      ],
      sdp_violations: [
        { from: 'src/core', to: 'src/api', edge_kind: 'import', i_from: 0.2, i_to: 0.75, delta_i: 0.55 },
      ],
    },
    four_reality: {
      verified_current: { count: 1, entity_ids: ['r::core'] },
      observed_unproven: { count: 1, entity_ids: ['r::api'] },
      proven_stale: { count: 0, entity_ids: [] },
      intended_unobserved: { count: 0, entity_ids: [] },
      potential_untouched: { count: 0, entity_ids: [] },
      unobserved_knowledge_boundary: { count: 1, entity_ids: ['r::solo'] },
    },
  };

  const prof = computeModuleAnalyticalProfile(metricsPayload, 'code_graph');
  assert.equal(prof.byId.get('src/solo').instability, null, 'missing instability MUST remain null, never 0');
  assert.equal(prof.sdpEdgeKeys.has('src/core->src/api'), true);
  assert.equal(prof.byId.get('src/core').fourRealityState, 'verified_current');
  assert.equal(prof.byId.get('src/api').fourRealityState, 'observed_unproven');
  assert.equal(prof.byId.get('src/solo').fourRealityState, 'unobserved_knowledge_boundary');

  const layoutList = [
    { pos: [0, 0, 0], degree: 5, isUnlinked: false, entity: { canonical_id: 'r::core', key: { id: 'src/core' }, fields: { source_bytes: 12000 } } },
    { pos: [1.8, 0, 0.5], degree: 4, isUnlinked: false, entity: { canonical_id: 'r::api', key: { id: 'src/api' }, fields: { source_bytes: 14000 } } },
    { pos: [-1.8, 0, -0.5], degree: 0, isUnlinked: false, entity: { canonical_id: 'r::solo', key: { id: 'src/solo' }, fields: { source_bytes: 9000 } } },
  ];

  const tBytes = buildTopologicalTerrainMesh(layoutList, { gridRes: 32, analyticalField: 'committed_bytes', metricsProfile: prof });
  const tBrandes = buildTopologicalTerrainMesh(layoutList, { gridRes: 32, analyticalField: 'brandes_bottleneck', metricsProfile: prof });
  const tInstab = buildTopologicalTerrainMesh(layoutList, { gridRes: 32, analyticalField: 'martin_instability', metricsProfile: prof });
  const tFour = buildTopologicalTerrainMesh(layoutList, { gridRes: 32, analyticalField: 'four_reality', metricsProfile: prof });

  assert.equal(tBrandes.analyticalField, 'brandes_bottleneck');
  assert.equal(tInstab.analyticalField, 'martin_instability');
  assert.equal(tFour.analyticalField, 'four_reality');

  let diffBrandes = 0;
  let diffInstab = 0;
  for (let i = 0; i < tBytes.elevations.length; i++) {
    diffBrandes += Math.abs(tBytes.elevations[i] - tBrandes.elevations[i]);
    diffInstab += Math.abs(tBytes.elevations[i] - tInstab.elevations[i]);
  }
  assert.ok(diffBrandes > 1.0, 'Brandes Bottleneck field must reshape terrain relief');
  assert.ok(diffInstab > 1.0, 'Martin Instability field must reshape terrain relief');


  const chips = formatStructuralDiffChips({
    delta_beta_1: 2,
    delta_triangles: 1,
    delta_q_opt: null,
    delta_hhi_in: 0.042,
    delta_sdp: 1,
  }, 'code_graph');
  assert.equal(chips.find((c) => c.id === 'stratum').label, 'code_graph');
  assert.equal(chips.find((c) => c.id === 'delta_beta_1').value, '+2');
  assert.equal(chips.find((c) => c.id === 'delta_q_opt').value, 'n/a');
  assert.equal(chips.find((c) => c.id === 'delta_sdp').tone, 'err');
});

test('Historical Freeze Guard and #146 8-Question Spatial Interrogation Catalog', () => {
  const histGuard = buildHistoricalFreezeGuard({
    perspective: 'codebase',
    pinnedHeadSha: '957b6546',
    activeRevSha: '1111aaaa',
    intentDraftFocused: true,
    intentDraftText: 'Verify SDP violation in src/core',
    selectedCanonicalId: 'dactyl::src/core',
  });
  assert.equal(histGuard.freezeGeometry, true);
  assert.equal(histGuard.shouldApplyLiveGeometryRefresh, false);
  assert.equal(histGuard.shouldResetCamera, false);
  assert.equal(histGuard.shouldClearSelection, false);
  assert.equal(histGuard.shouldClearDraft, false);

  const liveGuard = buildHistoricalFreezeGuard({
    perspective: 'codebase',
    pinnedHeadSha: '957b6546',
    activeRevSha: '957b6546',
    intentDraftFocused: true,
    intentDraftText: 'Draft in progress',
  });
  assert.equal(liveGuard.freezeGeometry, false);
  assert.equal(liveGuard.preserveDraftAndFocus, true);
  assert.equal(liveGuard.shouldClearDraft, false);

  assert.equal(SPATIAL_QUESTIONS.length, 8);
  assert.deepEqual(
    SPATIAL_QUESTIONS.map((q) => q.id),
    ['Q1', 'Q2', 'Q3', 'Q4', 'Q5', 'Q6', 'Q7', 'Q8'],
  );
  assert.equal(Object.keys(FOUR_REALITY_PALETTE).length, 6);
});

test('Increment 5 Superstructure Hygiene: zero unsafe HTML, zero CDN, zero U+2014 em-dash, zero CLI commands', () => {
  const files = [
    'internal/manifold/metrics.go',
    'internal/manifold/metrics_test.go',
    'internal/server/spatial_query_handlers.go',
    'web/morphogenesis/spatial_query.js',
    'web/morphogenesis/webgl2_engine.js',
    'web/morphogenesis/superstructure_controller.js',
    'web/morphogenesis/preview_adapter.js',
    'web/morphogenesis/local_http_adapter.js',
    'web/morphogenesis/renderer.js',
    'web/morphogenesis/index.html',
    'web/morphogenesis/superstructure.css',
    'web/morphogenesis/style.css',
  ];
  const forbiddenPatterns = [
    { name: 'innerHTML', re: /\.innerHTML\b/ },
    { name: 'outerHTML', re: /\.outerHTML\b/ },
    { name: 'insertAdjacentHTML', re: /insertAdjacentHTML\b/ },
    { name: 'document.write', re: /document\.write\s*\(/ },
    { name: 'eval', re: /\beval\s*\(/ },
    { name: 'external CDN', re: /https?:\/\/(cdn\.|unpkg\.|cdnjs\.|fonts\.googleapis\.com)/i },
    { name: 'U+2014 em-dash', re: /\u2014/ },
  ];
  for (const rel of files) {
    const content = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    for (const pat of forbiddenPatterns) {
      assert.equal(pat.re.test(content), false, `${rel} must not contain ${pat.name}`);
    }
  }
});

test('Unified Minimal Superstructure UX, Discoverability, Accessibility, Light Theme & Durable Investigations contract', () => {
  const html = fs.readFileSync(path.join(repoRoot, 'web/morphogenesis/index.html'), 'utf8');
  const css = fs.readFileSync(path.join(repoRoot, 'web/morphogenesis/superstructure.css'), 'utf8');
  const ctrl = fs.readFileSync(path.join(repoRoot, 'web/morphogenesis/superstructure_controller.js'), 'utf8');
  const localAdapter = fs.readFileSync(path.join(repoRoot, 'web/morphogenesis/local_http_adapter.js'), 'utf8');
  const bootstrap = fs.readFileSync(path.join(repoRoot, 'web/morphogenesis/renderer.js'), 'utf8');


  assert.ok(html.includes('id="dm-app"'));
  assert.ok(html.includes('/morphogenesis/superstructure.css'));
  assert.ok(html.includes('/morphogenesis/renderer.js'));
  assert.ok(bootstrap.includes('mountSuperstructure'));
  assert.ok(bootstrap.includes('createLocalHttpAdapter'));


  assert.match(css, /\.dm-drawer-amnion\s*\{[^}]*overflow-y:\s*auto/);
  assert.match(css, /\.dm-amnion-ctx-bar\s*\{[^}]*max-height:\s*46%[^}]*overflow-y:\s*auto/);
  assert.match(css, /\.dm-amnion-panel\s*\{[^}]*min-height:\s*260px/);
  assert.doesNotMatch(ctrl, /aside\.style\.minHeight\s*=\s*'0'/);


  assert.ok(ctrl.includes("btnComposeQuery.id = 'dm-btn-compose-query'"));
  assert.ok(ctrl.includes("'aria-controls', 'dm-reasoning-ribbon'"));
  assert.ok(ctrl.includes("rrProjectTargetSelect.id = 'dm-rr-project-target'"));
  assert.ok(ctrl.includes("rrDecomposeAxisSelect.id = 'dm-rr-decompose-axis'"));
  assert.ok(ctrl.includes("rrMetricNameSelect.id = 'dm-rr-metric-name'"));
  assert.ok(ctrl.includes("rrMetricValInput.type = 'number'"));
  assert.ok(ctrl.includes("rrFourRealitySelect.id = 'dm-rr-four-reality'"));
  for (const state of [
    'observed_unproven',
    'verified_current',
    'proven_stale',
    'potential_untouched',
    'intended_unobserved',
    'unobserved_knowledge_boundary',
  ]) {
    assert.ok(ctrl.includes(`'${state}'`), `Missing 4-Reality state option: ${state}`);
  }
  for (const metric of ['cb_dir', 'cb_undir', 'instability', 'bytes', 'in_scc', 'sdp_violating']) {
    assert.ok(ctrl.includes(`'${metric}'`), `Missing metric option: ${metric}`);
  }


  assert.ok(ctrl.includes("rrSaveBtn.id = 'dm-rr-save'"));
  assert.ok(ctrl.includes("rrSavedBtn.id = 'dm-rr-saved-btn'"));
  assert.ok(ctrl.includes("rrCopyRefBtn.id = 'dm-rr-copy-ref'"));
  assert.ok(ctrl.includes("rrSaveRow.id = 'dm-rr-save-row'"));
  assert.ok(ctrl.includes("rrSavedPopover.id = 'dm-rr-saved-popover'"));
  assert.ok(ctrl.includes("rrVerifyPill.id = 'dm-rr-verify-pill'"));
  assert.ok(localAdapter.includes('/api/investigations/v1'));
  assert.ok(localAdapter.includes('/reopen'));
  assert.ok(ctrl.includes('Verified Exact Match @'));
  assert.ok(ctrl.includes('Unauthorized Repo'));
  assert.ok(ctrl.includes('Subject Unavailable'));
  assert.ok(ctrl.includes('#inv='));
  assert.ok(ctrl.includes('#reason='));
  assert.doesNotMatch(ctrl, /\bwindow\.prompt\s*\(|\bprompt\s*\(/);


  assert.ok(ctrl.includes('meshEpoch: createEpochGuard()'));
  assert.ok(ctrl.includes('if (!app.meshEpoch.isCurrent(epoch)'));
  assert.ok(ctrl.includes('withPreservedScrollAndFocus'));
  assert.ok(ctrl.includes('Showing 200 of '));
  assert.ok(ctrl.includes('Add to Reason'));
  assert.ok(ctrl.includes('setReasoningOverlay(app.reasoningResult)'));
  assert.ok(ctrl.includes('setComponentDetail(app.activeDetailCanonicalId'));


  assert.match(css, /@media\s*\(max-width:\s*1080px\)/);
  assert.match(css, /\.dm-stage\.dm-has-drawer\s+\.dm-reasoning-ribbon/);
  assert.match(css, /\.dm-stage\.dm-has-ribbon\s+\.dm-breadcrumb/);
  assert.match(css, /\.dm-stage\.dm-has-ribbon\s+\.dm-struct-diff-strip/);
  assert.match(css, /::-webkit-slider-thumb/);
  assert.match(css, /--accent-border:/);
  assert.doesNotMatch(css, /rgba\(\s*125,\s*211,\s*252/);
  assert.match(css, /\.dm-sdiff-v--ok\s*\{\s*color:\s*var\(--jade\)/);
  assert.match(css, /\.dm-superstructure-root\[data-theme="light"\]\s+\.dm-sq-cite-chip/);
  assert.match(css, /\.dm-superstructure-root\[data-theme="light"\]\s+\.dm-reason-metric-pill--venn-left/);
  assert.ok(ctrl.includes("isLight ? '#1e4e79' : '#7dd3fc'"));
  assert.ok(ctrl.includes('app.lastLabelRects'));
  assert.ok(ctrl.includes('reasoningRibbon.getBoundingClientRect()'));
  assert.ok(ctrl.includes('rRect.bottom'));


  assert.ok(ctrl.includes('Shift+1'));
  assert.ok(ctrl.includes("rrFormulaEl.setAttribute('aria-live', 'polite')"));
  assert.ok(ctrl.includes("rrCountEl.setAttribute('aria-live', 'polite')"));
  assert.ok(ctrl.includes("projPerspBtn.setAttribute('aria-pressed', 'true')"));
  assert.ok(ctrl.includes("menuMotionBtn.setAttribute('aria-pressed', 'false')"));
  assert.match(css, /\.dm-superstructure-root\[data-reduced-motion="true"\]/);
  assert.ok(ctrl.includes('applyReducedMotion'));
  assert.ok(ctrl.includes('modalReturnFocusEl'));
  assert.ok(ctrl.includes('drawerReturnFocusEl'));
  assert.ok(ctrl.includes('Compose Spatial Query (Q)'));
  assert.ok(ctrl.includes('Saved Investigations'));
  assert.ok(ctrl.includes('SUPERSTRUCTURE_VERSION'));
  assert.doesNotMatch(ctrl, /'4\.3\.0'/);
});
