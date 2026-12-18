import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  CAMBRIDGE_PALETTE,
  DIMENSION_GLYPHS,
  SPACETIME_EVENT_GRAMMAR,
  WebGL2SpecimenEngine,
  build3DVoxelLattice,
  buildAmnionObservationContext,
  buildDirectionalArrowheadGeometry,
  buildEcosystemConstellationLayout,
  buildFlowVectorFieldParticles,
  buildFracturedCapGeometry,
  buildGovernanceIntersectionGeometry,
  buildSpacetimeEnvelopeSegments,
  buildSpacetimeTomographyLayout,
  buildTomographicSliceGeometry,
  computeFocalBlastRadius,
  computeSemanticZoomWeights,
  computeSpacetimeAxisT,
  evaluateGaussianKDEField,
} from './webgl2_engine.js';
import {
  PRESENTATION_CONTRACT_VERSION,
  buildRuntimeCapabilities,
  rectsOverlap,
  solveLabelCollisions,
} from './morphogenesis.js';

function makeSampleTrajectory() {
  return {
    schema_version: 'darkmatter.component_trajectory.v1',
    component_id: 'src/budget',
    repo_scope: 'example/adapter',
    pinned_head_sha: '0e7213a40d1a3106276f0a5c124bd59c57757053',
    total_governed_commits: 107,
    coverage: 'complete_trajectory',
    unchanged_span_commits: 6,
    unchanged_blob_sha: 'aabbccdd11223344',
    slices: [
      {
        commit_sha: '520ea10d5ab1727ba67645d593eb0367ab945afe',
        short_sha: '520ea10d',
        tree_sha: '027091dc823bf1bbead8f0039b1510065903261a',
        commit_date: '2026-11-12T19:48:15-08:00',
        unix_ts: 1794541695,
        ordinal_index: 72,
        subject: 'Add resource budgets',
        event_kind: 'birth',
        continuity_from_prev: 'pre_birth',
        metrics: { committed_bytes: 24000, file_count: 1, symbol_count: 18, interface_count: 12 },
        changed_symbols: [{ name: 'ResourceBudget', kind: 'struct', visibility: 'public', change_kind: 'added', location: 'src/budget.rs:71' }],
        observed_dependents: [],
        potential_dependents: [{ component_id: 'src/adapter/sqlite', file_path: 'src/adapter/sqlite/mod.rs', witnessed_in_commit: false }],
      },
      {
        commit_sha: '05c052e8d0dc324685a2d60f21cea4b54cb80b78',
        short_sha: '05c052e8',
        tree_sha: 'd71192bba4b7bb348bcd6bfcb7102dbd1c52d362',
        commit_date: '2026-11-22T05:43:03-08:00',
        unix_ts: 1795354983,
        ordinal_index: 95,
        subject: 'Extend ResourceBudget with HTTP pool limits',
        event_kind: 'interface_change',
        continuity_from_prev: 'verified_exact',
        metrics: { committed_bytes: 27400, file_count: 1, symbol_count: 23, interface_count: 17 },
        changed_symbols: [{ name: 'http_max_in_flight', kind: 'method', visibility: 'public', change_kind: 'added', location: 'src/budget.rs:220' }],
        observed_dependents: [
          { component_id: 'src/http_pool', file_path: 'src/http_pool.rs', witnessed_in_commit: true },
          { component_id: 'src/adapter/neon', file_path: 'src/adapter/neon/mod.rs', witnessed_in_commit: true },
        ],
        potential_dependents: [
          { component_id: 'src/adapter/sqlite', file_path: 'src/adapter/sqlite/mod.rs', witnessed_in_commit: false },
        ],
      },
      {
        commit_sha: '0e7213a40d1a3106276f0a5c124bd59c57757053',
        short_sha: '0e7213a4',
        tree_sha: '533a9044aebec0a060370bb08ca56590e9236347',
        commit_date: '2026-11-26T19:47:26-08:00',
        unix_ts: 1795751246,
        ordinal_index: 106,
        subject: 'Release dactyl',
        event_kind: 'unchanged_checkpoint',
        continuity_from_prev: 'verified_exact',
        metrics: { committed_bytes: 27400, file_count: 1, symbol_count: 23, interface_count: 17 },
        changed_symbols: [],
        observed_dependents: [],
        potential_dependents: [{ component_id: 'src/adapter/sqlite', file_path: 'src/adapter/sqlite/mod.rs', witnessed_in_commit: false }],
      },
    ],
  };
}

test('tomographic slice and fractured cap geometries have valid finite unit normals', () => {
  for (const [name, g] of [
    ['tomoSlice', buildTomographicSliceGeometry(8, 0.24)],
    ['fracturedCap', buildFracturedCapGeometry(8)],
  ]) {
    assert.ok(g.positions instanceof Float32Array && g.positions.length > 0, `${name} positions`);
    assert.equal(g.normals.length, g.positions.length, `${name} normals length`);
    assert.ok(g.triangleCount > 12, `${name} triangle count`);
    for (let i = 0; i < g.normals.length; i += 3) {
      const len = Math.hypot(g.normals[i], g.normals[i + 1], g.normals[i + 2]);
      assert.ok(Math.abs(len - 1.0) < 1e-3, `${name} normal #${i / 3} not unit length: ${len}`);
    }
  }
  for (const kind of ['birth', 'genesis_baseline', 'interface_change', 'structural_change', 'exact_git_rename', 'derived_ambiguous_split', 'unchanged_checkpoint', 'removal']) {
    assert.ok(SPACETIME_EVENT_GRAMMAR[kind]?.glyph, `event grammar for ${kind}`);
  }
});

test('discontinuity break invariants: ambiguous split and gap NEVER sweep continuous envelope ribs', () => {
  const splitTraj = {
    component_id: 'src/adapter/sqlite',
    total_governed_commits: 107,
    unchanged_span_commits: 0,
    slices: [
      { commit_sha: '1111aaaa', short_sha: '1111aaaa', ordinal_index: 5, unix_ts: 1700000000, event_kind: 'genesis_baseline', continuity_from_prev: 'pre_birth', metrics: { committed_bytes: 12000, file_count: 1, symbol_count: 10, interface_count: 6 } },
      { commit_sha: '8d093e40', short_sha: '8d093e40', ordinal_index: 42, unix_ts: 1710000000, event_kind: 'derived_ambiguous_split', continuity_from_prev: 'derived_ambiguous_split', correspondence_note: '0% Git -M match', metrics: { committed_bytes: 28000, file_count: 3, symbol_count: 26, interface_count: 14 } },
      { commit_sha: '960d797f', short_sha: '960d797f', ordinal_index: 60, unix_ts: 1715000000, event_kind: 'exact_git_rename', continuity_from_prev: 'exact_git_rename', rename_similarity_percent: 96, metrics: { committed_bytes: 29000, file_count: 3, symbol_count: 26, interface_count: 14 } },
      { commit_sha: '9999ffff', short_sha: '9999ffff', ordinal_index: 80, unix_ts: 1720000000, event_kind: 'structural_change', continuity_from_prev: 'missing_or_gap', metrics: { committed_bytes: 30000, file_count: 3, symbol_count: 27, interface_count: 14 } },
    ],
  };

  const layout = buildSpacetimeTomographyLayout([1.5, 0.2, -0.8], splitTraj, { scaleMode: 'ordinal' });
  assert.equal(layout.slices.length, 4, 'zero invented/interpolated slices');
  assert.equal(layout.segments.length, 3);


  assert.equal(layout.segments[0].hasSweptEnvelope, false);
  assert.equal(layout.segments[0].isDiscontinuity, true);
  assert.equal(layout.segments[0].continuity, 'derived_ambiguous_split');


  assert.equal(layout.segments[1].hasSweptEnvelope, true);
  assert.equal(layout.segments[1].isRenameBridge, true);
  assert.equal(layout.segments[1].renameSimilarityPercent, 96);


  assert.equal(layout.segments[2].hasSweptEnvelope, false);
  assert.equal(layout.segments[2].isDiscontinuity, true);
});

test('ordinal vs calendar time axis separation and exact spatial anchor preservation', () => {
  const traj = makeSampleTrajectory();

  traj.slices[0].unix_ts = 1790000000;
  traj.slices[1].unix_ts = 1790100000;
  traj.slices[2].unix_ts = 1799000000;

  const tOrd = computeSpacetimeAxisT(traj.slices, 'ordinal', traj.total_governed_commits);
  const tCal = computeSpacetimeAxisT(traj.slices, 'calendar', traj.total_governed_commits);

  assert.equal(tOrd.length, 3);
  assert.equal(tCal.length, 3);
  assert.ok(tOrd[0] < tOrd[1] && tOrd[1] < tOrd[2], 'ordinal strictly monotonic');
  assert.ok(tCal[0] < tCal[1] && tCal[1] < tCal[2], 'calendar strictly monotonic');
  assert.ok(Math.abs(tOrd[1] - tCal[1]) > 0.25, `ordinal (${tOrd[1]}) and calendar (${tCal[1]}) must reflect distinct scales`);


  const anchor = [2.4, -0.6, 1.2];
  const lay = buildSpacetimeTomographyLayout(anchor, traj, { scaleMode: 'ordinal', selectedIndex: 1 });
  const lastPos = lay.slices[lay.slices.length - 1].pos;
  assert.ok(Math.hypot(lastPos[0] - anchor[0], lastPos[1] - anchor[1], lastPos[2] - anchor[2]) < 1e-6, 'present slice pinned to spatial anchor');


  const segs = buildSpacetimeEnvelopeSegments(lay.slices, traj.unchanged_span_commits);
  assert.equal(segs[1].isUnchangedBeam, true);
});

test('zero non-topological drift across selection/A-B state changes and strict observed vs potential separation', () => {
  const traj = makeSampleTrajectory();
  const anchor = [0.5, 0.25, -0.4];
  const lay1 = buildSpacetimeTomographyLayout(anchor, traj, { selectedIndex: 0, pinAIndex: -1, pinBIndex: -1 });
  const lay2 = buildSpacetimeTomographyLayout(anchor, traj, { selectedIndex: 1, pinAIndex: 0, pinBIndex: 1 });

  for (let i = 0; i < traj.slices.length; i++) {
    for (let k = 0; k < 3; k++) {
      assert.equal(lay1.slices[i].pos[k], lay2.slices[i].pos[k], `slice ${i} coordinate ${k} must have 0.0 drift under selection/compare`);
    }
  }


  const s1 = lay2.slices[1];
  assert.equal(s1.observedNodes.length, 2);
  assert.equal(s1.potentialNodes.length, 1);
  for (const on of s1.observedNodes) {
    assert.equal(on.witnessed, true);
    assert.ok(on.pos[1] > anchor[1], 'observed dependent positioned in upper witnessed fan');
  }
  for (const pn of s1.potentialNodes) {
    assert.equal(pn.witnessed, false);
    assert.ok(pn.pos[1] < anchor[1], 'potential dependent positioned in lower untouched fan');
  }
});

test('WebGL2 unsupported and context-loss graceful fallback for spacetime trajectory lifecycle', () => {
  const mockCanvas = {
    getContext: () => null,
    addEventListener: () => {},
    removeEventListener: () => {},
    width: 1280,
    height: 780,
  };
  const engine = new WebGL2SpecimenEngine(mockCanvas);
  assert.equal(engine.supported, false);

  const traj = makeSampleTrajectory();
  const lay = engine.setSpacetimeTrajectory(traj, { anchorPos: [1, 0, 0], scaleMode: 'calendar', selectedIndex: 1 });
  assert.ok(lay && lay.slices.length === 3);
  const layUpd = engine.updateSpacetimeSelection({ selectedIndex: 2, pinAIndex: 0, pinBIndex: 2 });
  assert.equal(layUpd.selectedIndex, 2);
  assert.equal(layUpd.pinAIndex, 0);
  assert.equal(layUpd.pinBIndex, 2);

  assert.equal(engine.simulateContextLossForTest(), true);
  assert.doesNotThrow(() => engine.clearSpacetimeTrajectory({ restoreCamera: true }));
  assert.equal(engine.spacetimeState, null);
});

test('Flow vector field generates zero streamlines on empty edges, binds 100% to canonical edge_ids, and freezes under reducedMotion', () => {

  const arrow = buildDirectionalArrowheadGeometry();
  assert.ok(arrow.positions instanceof Float32Array && arrow.positions.length > 0);
  for (let i = 0; i < arrow.normals.length; i += 3) {
    const len = Math.hypot(arrow.normals[i], arrow.normals[i + 1], arrow.normals[i + 2]);
    assert.ok(Math.abs(len - 1.0) < 1e-3, `arrowhead normal #${i / 3} must be unit length`);
  }


  assert.deepEqual(buildFlowVectorFieldParticles([]), []);
  assert.deepEqual(buildFlowVectorFieldParticles(null), []);


  const realEdges = [
    { edgeId: 'cb:src/api->src/core:import', fromCanonicalId: 'r::src/api', toCanonicalId: 'r::src/core', basis: 'explicit_fk', from: [-1, 0, 0], to: [1, 0.2, 0.4] },
    { edgeId: 'cb:src/core->src/db:witnessed', fromCanonicalId: 'r::src/core', toCanonicalId: 'r::src/db', basis: 'witnessed_effect', from: [1, 0.2, 0.4], to: [2.4, -0.3, -0.5] },
  ];
  const validIds = new Set(realEdges.map((e) => e.edgeId));
  const pT0 = buildFlowVectorFieldParticles(realEdges, { particlesPerEdge: 3, timeSec: 0.0, reducedMotion: false });
  const pT1 = buildFlowVectorFieldParticles(realEdges, { particlesPerEdge: 3, timeSec: 1.5, reducedMotion: false });
  assert.equal(pT0.length, 6);
  for (const p of pT0) {
    assert.ok(validIds.has(p.edgeId), `flow particle must bind strictly to real edgeId, got ${p.edgeId}`);
    assert.ok(p.pos.every(Number.isFinite));
    assert.equal(p.frozen, false);
  }
  assert.notEqual(pT0[0].phase, pT1[0].phase, 'unfrozen particles advance along real Bezier conduits over time');


  const rT0 = buildFlowVectorFieldParticles(realEdges, { particlesPerEdge: 3, timeSec: 0.0, reducedMotion: true });
  const rT5 = buildFlowVectorFieldParticles(realEdges, { particlesPerEdge: 3, timeSec: 5.5, reducedMotion: true });
  assert.equal(rT0.length, 6);
  for (let i = 0; i < rT0.length; i++) {
    assert.equal(rT0[i].frozen, true);
    assert.equal(rT0[i].phase, rT5[i].phase, 'reducedMotion phase must remain completely frozen');
    assert.deepEqual(rT0[i].pos, rT5[i].pos, 'reducedMotion position must remain completely frozen');
  }
});

test('6-level semantic zoom continuum (Ecosystem -> Repository -> Region -> Module -> File -> Symbol) preserves separation and zero drift', () => {
  assert.equal(computeSemanticZoomWeights(0.28).level, 'ecosystem');
  assert.equal(computeSemanticZoomWeights(0.28).scale6, 'ecosystem');
  assert.equal(computeSemanticZoomWeights(0.72).scale6, 'repository');
  assert.equal(computeSemanticZoomWeights(1.05).scale6, 'region');
  assert.equal(computeSemanticZoomWeights(1.55).scale6, 'module');
  assert.equal(computeSemanticZoomWeights(2.25).scale6, 'file');
  assert.equal(computeSemanticZoomWeights(3.15).scale6, 'symbol');

  const ecoData = {
    repositories: [
      {
        repo_id: 'dactyl', name: 'dactyl', module_count: 18, governed_commit_count: 107, governance_posture: 'quiet_verified',
        region_silhouettes: [
          { id: 'src/adapter', label: 'src/adapter', centroid: [0, 0, 0], radius: 0.48, module_count: 8, source_bytes: 90000 },
          { id: 'src/budget', label: 'src/budget', centroid: [0.6, 0.1, 0.2], radius: 0.35, module_count: 3, source_bytes: 27000 },
        ],
      },
      {
        repo_id: 'decapod', name: 'decapod', module_count: 24, governed_commit_count: 210, governance_posture: 'active_verified',
        region_silhouettes: [
          { id: 'src/core', label: 'src/core', centroid: [0, 0.05, 0], radius: 0.52, module_count: 12, source_bytes: 180000 },
        ],
      },
    ],
    cross_repo_edges: [],
  };
  const layA = buildEcosystemConstellationLayout(ecoData, 'dactyl');
  const layB = buildEcosystemConstellationLayout(ecoData, 'decapod');
  assert.equal(layA.repos.length, 2);
  assert.equal(layA.crossEdges.length, 0, 'zero invented cross-repo edges for independent repos');
  assert.deepEqual(layA.repos[0].pos, layB.repos[0].pos, 'selection changes must cause 0.0 drift in ecosystem coordinates');
  assert.deepEqual(layA.repos[1].pos, layB.repos[1].pos);
  const sep = Math.hypot(
    layA.repos[0].pos[0] - layA.repos[1].pos[0],
    layA.repos[0].pos[1] - layA.repos[1].pos[1],
    layA.repos[0].pos[2] - layA.repos[1].pos[2],
  );
  assert.ok(sep > 4.0, `independent repos must sit cleanly separated in negative space (got sep=${sep})`);
});

test('Composable Governance intersection strictly rejects revision-mismatched records and preserves 0.0 Codebase geometry drift', () => {
  const origPos = [1.25, -0.40, 0.85];
  const layoutPlaced = new Map([
    ['repo::codebase_component::src/budget', {
      pos: [...origPos],
      scale: 0.08,
      stratumIndex: 2,
      entity: { canonical_id: 'repo::codebase_component::src/budget', key: { kind: 'source_component', id: 'src/budget' }, provenance: { source_location: 'src/budget' } },
    }],
  ]);

  const matchingOverlay = {
    revision_sha: '0e7213a40d1a3106276f0a5c124bd59c57757053',
    status: 'current',
    bindings: [
      {
        component_id: 'src/budget',
        status: 'current',
        revision_sha: '0e7213a40d1a3106276f0a5c124bd59c57757053',
        intent_summary: 'Enforce HTTP pool resource budgets',
        proof_status: 'verified',
        linked_tasks: ['todo_123'],
        linked_specs: ['.decapod/managed/specs/ARCHITECTURE.md'],
      },
    ],
  };


  const rejected = buildGovernanceIntersectionGeometry(layoutPlaced, matchingOverlay, {
    revisionSha: 'deadbeef99999999999999999999999999999999',
    blend: 0.8,
  });
  assert.equal(rejected.rejectedMismatch, true);
  assert.equal(rejected.boundCount, 0);
  assert.equal(rejected.satellites.length, 0);
  assert.equal(rejected.arcs.length, 0);


  const matched = buildGovernanceIntersectionGeometry(layoutPlaced, matchingOverlay, {
    revisionSha: '0e7213a40d1a3106276f0a5c124bd59c57757053',
    blend: 0.8,
    theme: 'dark',
  });
  assert.equal(matched.rejectedMismatch, false);
  assert.equal(matched.boundCount, 1);
  assert.ok(matched.satellites.length >= 2, 'emits verified proof + linked spec/task satellites');
  assert.ok(matched.arcs.length >= 2, 'emits brass governance trajectory arc + module tether');
  assert.equal(matched.rings.length, 1, 'emits engraved brass authority ring');
  assert.deepEqual(layoutPlaced.get('repo::codebase_component::src/budget').pos, origPos, '0.0 Codebase coordinate drift');
  assert.equal(CAMBRIDGE_PALETTE.dark.voidHex, '#0b0d11');
  assert.equal(CAMBRIDGE_PALETTE.light.voidHex, '#f6f4ef');
  assert.equal(DIMENSION_GLYPHS.length, 5);
});

test('Dimension-aware Amnion context accurately reflects all active dimensions with zero CLI commands or U+2014 em-dashes', () => {
  const traj = makeSampleTrajectory();
  const ctxSpacetime = buildAmnionObservationContext({
    scale: 'module',
    repository: 'dactyl',
    perspective: 'codebase',
    dimensions: { structure: true, flow: true, volume: false, governance: true, time: true },
    governanceBlend: 0.8,
    subjectRef: { id: 'src/budget', kind: 'source_component', label: 'src/budget' },
    spacetimeSlice: { componentId: 'src/budget', sliceIndex: 1, slice: traj.slices[1] },
    abCompare: { pinAIndex: 0, pinBIndex: 1 },
    runtimeCapabilities: { surface: 'local_desktop' },
  });
  assert.equal(ctxSpacetime.repository, 'dactyl');
  assert.deepEqual(ctxSpacetime.composedDimensions, ['structure', 'flow', 'governance', 'time']);
  assert.ok(ctxSpacetime.summaryLine.includes('05c052e8'));
  assert.ok(ctxSpacetime.summaryLine.includes('2 witnessed / 1 untouched'));
  assert.ok(ctxSpacetime.summaryLine.includes('Historical Read-Only'));
  assert.ok(ctxSpacetime.actions.some((a) => a.id === 'propose_fresh_intent'));

  const ctxSymbol = buildAmnionObservationContext({
    scale: 'symbol',
    repository: 'dactyl',
    dimensions: { structure: true, flow: false, volume: true, governance: false, time: false },
    symbolAnchor: { kind: 'trait', name: 'Adapter', file_path: 'src/adapter/mod.rs', line: 24 },
  });
  assert.ok(ctxSymbol.summaryLine.includes('trait Adapter'));
  assert.ok(ctxSymbol.actions[0].label.includes('Explain trait Adapter'));

  const ctxEco = buildAmnionObservationContext({
    scale: 'ecosystem',
    ecosystemRepos: [{ repo_id: 'dactyl', name: 'dactyl' }, { repo_id: 'decapod', name: 'decapod' }],
  });
  assert.ok(ctxEco.summaryLine.includes('2 discovered repositories'));
  assert.equal(ctxEco.actions[0].id, 'compare_ecosystem');


  const serialized = JSON.stringify([ctxSpacetime, ctxSymbol, ctxEco]);
  assert.equal(serialized.includes('\u2014'), false, 'zero U+2014 em-dashes');
  assert.equal(serialized.includes('decapod '), false, 'zero CLI commands');

  assert.ok(ctxSpacetime.brief && ctxSpacetime.brief.position && ctxSpacetime.brief.evolution && ctxSpacetime.brief.governance && ctxSpacetime.brief.impact);
  assert.ok(ctxSymbol.brief && ctxSymbol.brief.position && ctxSymbol.brief.impact);
  assert.ok(ctxEco.brief && ctxEco.brief.position.includes('2 discovered repositories'));
});

test('Spatial Focal Dissector cleanly separates upstream providers, 1-hop direct dependents, and 2-hop potential reach', () => {



  const edges = [
    { edge_id: 'e1', from_canonical_id: 'focusF', to_canonical_id: 'providerP' },
    { edge_id: 'e2', from_canonical_id: 'dep1A', to_canonical_id: 'focusF' },
    { edge_id: 'e3', from_canonical_id: 'dep1B', to_canonical_id: 'focusF' },
    { edge_id: 'e4', from_canonical_id: 'dep2X', to_canonical_id: 'dep1A' },
    { edge_id: 'e5', from_canonical_id: 'dep2Y', to_canonical_id: 'dep1B' },
    { edge_id: 'e6', from_canonical_id: 'unrelatedU', to_canonical_id: 'unrelatedV' },
  ];
  const blast = computeFocalBlastRadius(edges, 'focusF');
  assert.deepEqual(Array.from(blast.upstreamProviders), ['providerP']);
  assert.deepEqual(Array.from(blast.downstream1Hop).sort(), ['dep1A', 'dep1B']);
  assert.deepEqual(Array.from(blast.downstream2Hop).sort(), ['dep2X', 'dep2Y']);

  assert.equal(blast.downstream2Hop.has('focusF'), false);
  assert.equal(blast.downstream2Hop.has('dep1A'), false);
  assert.equal(blast.downstream2Hop.has('unrelatedU'), false);
  assert.equal(blast.downstream2Edges.every((e) => e.potentialReachHop === 2), true);
});

test('Multi-Component Co-Evolution Spacetime layout emits parallel tracks with exact co-change chords and untouched slate tracks', () => {
  const traj = makeSampleTrajectory();
  traj.co_evolution_tracks = [
    {
      component_id: 'src/http_pool',
      sample_file_path: 'src/http_pool.rs',
      track_kind: 'co_modified',
      co_change_count: 1,
      static_sightings: 2,
      witnessed: true,
      commits: [{ slice_index: 1, commit_sha: traj.slices[1].commit_sha, short_sha: '05c052e8', ordinal_index: 95, relation: 'static_import', file_paths: ['src/http_pool.rs'] }],
    },
    {
      component_id: 'src/adapter/neon',
      sample_file_path: 'src/adapter/neon/mod.rs',
      track_kind: 'co_modified',
      co_change_count: 1,
      static_sightings: 1,
      witnessed: true,
      commits: [{ slice_index: 1, commit_sha: traj.slices[1].commit_sha, short_sha: '05c052e8', ordinal_index: 95, relation: 'co_modified_dependent', file_paths: ['src/adapter/neon/mod.rs'] }],
    },
  ];
  traj.untouched_static_tracks = [
    {
      component_id: 'src/adapter/sqlite',
      sample_file_path: 'src/adapter/sqlite/mod.rs',
      track_kind: 'untouched_static',
      co_change_count: 0,
      static_sightings: 3,
      witnessed: false,
      commits: [],
    },
  ];

  const lay = buildSpacetimeTomographyLayout([0, 0, 0], traj, { scaleMode: 'ordinal', selectedIndex: 1 });
  assert.equal(lay.coTracks.length, 2);
  assert.equal(lay.untouchedTracks.length, 1);

  for (const ct of lay.coTracks) {
    assert.ok(ct.railStart[2] < -0.5, 'co-evolving rail sits behind primary trajectory');
    assert.ok(ct.railStart[1] > 0.2, 'co-evolving rail sits above primary trajectory');
    assert.equal(ct.chords.length, 1, 'exact 1 co-change chord at commit 05c052e8');
    assert.equal(ct.chords[0].sliceIndex, 1);
    assert.equal(ct.chords[0].from[0], lay.slices[1].pos[0], 'chord aligns exactly to primary slice X');
  }

  const ut = lay.untouchedTracks[0];
  assert.equal(ut.componentId, 'src/adapter/sqlite');
  assert.ok(ut.railStart[1] < -0.3, 'untouched rail sits below primary trajectory');
  assert.equal(ut.chords.length, 0);
  assert.equal(ut.nodes.length, 0);
});

test('Gaussian KDE Volumetric Scalar Field rho(x) decays smoothly and respects canonical measures', () => {
  const samples = [
    { pos: [0, 0, 0], mass: 2.0 },
    { pos: [0.4, 0, 0], mass: 1.5 },
  ];
  const rhoCenter = evaluateGaussianKDEField(samples, [0.1, 0, 0], 0.7);
  const rhoMid = evaluateGaussianKDEField(samples, [0.9, 0, 0], 0.7);
  const rhoFar = evaluateGaussianKDEField(samples, [3.0, 0, 0], 0.7);
  assert.ok(rhoCenter > rhoMid && rhoMid > rhoFar && rhoFar >= 0, `Expected monotonic Gaussian decay: ${rhoCenter} > ${rhoMid} > ${rhoFar}`);

  const mockList = [
    { pos: [0, 0, 0], stratumIndex: 1, stratum: 'growth', regionId: 'r1', isUnlinked: false, proofPosture: 'verified', entity: { key: { id: 'a' }, fields: { source_bytes: 32768 } } },
    { pos: [0.2, 0.1, 0], stratumIndex: 1, stratum: 'growth', regionId: 'r1', isUnlinked: false, proofPosture: 'unverified', entity: { key: { id: 'b' }, fields: { source_bytes: 4096 } } },
  ];
  const cells = build3DVoxelLattice({ events: [] }, mockList, 'committed_bytes');
  assert.ok(cells.length >= 1 && cells.every((c) => Number.isFinite(c.kdeDensity) && c.kdeDensity > 0));
});

test('2D Screen-Space Label Collision Solver guarantees 0 overlapping pills even under 95-symbol dense cluster', () => {

  const candidates = Array.from({ length: 95 }, (_, i) => ({
    id: `sym_${i}`,
    desiredX: 480 + (i % 7) * 4,
    desiredY: 340 + Math.floor(i / 7) * 3,
    w: 118,
    h: 16,
    priorityScore: i === 0 ? 1000 : (95 - i),
    priority: i === 0,
  }));
  const guards = [
    { x: 10, y: 8, w: 460, h: 48 },
    { x: 900, y: 8, w: 332, h: 48 },
  ];
  const placed = solveLabelCollisions(candidates, guards, { minX: 12, maxX: 1260, minY: 50, maxY: 700 }, 5);
  assert.ok(placed.length >= 6, `Solver should place cleanly displaced labels, got ${placed.length}`);
  assert.ok(placed.some((p) => p.id === 'sym_0'), 'Highest-priority selected symbol must always be placed');

  for (let i = 0; i < placed.length; i++) {
    for (const g of guards) {
      assert.equal(rectsOverlap(placed[i], g, 0), false, `Label ${placed[i].id} must not overlap chrome guard`);
    }
    for (let j = i + 1; j < placed.length; j++) {
      assert.equal(rectsOverlap(placed[i], placed[j], 0), false, `Labels ${placed[i].id} and ${placed[j].id} must not overlap`);
    }
  }
});

test('Hosted Browser Parity Qualification: zero unsafe HTML APIs, zero U+2014, honest Cloud Hosted read-only contract', () => {
  const dir = path.dirname(fileURLToPath(import.meta.url));
  const filesToAudit = [
    'webgl2_engine.js',
    'topology_layout.js',
    'morphogenesis.js',
    'renderer.js',
    'index.html',
    'style.css',
  ];
  const forbiddenHtmlApis = [/\.innerHTML\s*=/, /\.outerHTML\s*=/, /insertAdjacentHTML\s*\(/, /document\.write\s*\(/];
  for (const fname of filesToAudit) {
    const src = fs.readFileSync(path.join(dir, fname), 'utf8');
    for (const rx of forbiddenHtmlApis) {
      assert.equal(rx.test(src), false, `Hosted Browser Parity violation: ${fname} matched forbidden ${rx}`);
    }

    assert.equal(src.includes('\u2014'), false, `Hosted Browser Parity violation: ${fname} contains U+2014 em-dash`);
  }


  const cloudCaps = buildRuntimeCapabilities({
    surface: 'cloud_hosted',
    gpuBackend: 'webgl2',
    amnionStatus: 'read_only',
    cloudStatus: 'hosted_managed',
    cloudDetail: 'shallow_head_only · unavailable_in_hosted_cloud',
  });
  assert.equal(cloudCaps.contract_version, PRESENTATION_CONTRACT_VERSION);
  assert.equal(cloudCaps.surface, 'cloud_hosted');
  assert.equal(cloudCaps.local_execution.posture, 'local_required');
  assert.equal(cloudCaps.cloud_sync.posture, 'hosted_managed');
  assert.ok(cloudCaps.cloud_sync.detail.includes('shallow_head_only'));
  assert.ok(cloudCaps.cloud_sync.detail.includes('unavailable_in_hosted_cloud'));


  const degradedLocalCaps = buildRuntimeCapabilities({
    surface: 'local_desktop',
    gpuBackend: 'webgl2',
    amnionStatus: 'unavailable',
    cloudStatus: 'local_only',
  });
  assert.equal(degradedLocalCaps.local_execution.posture, 'unavailable');
  assert.equal(degradedLocalCaps.local_execution.label, 'Unavailable');


  const hostedCtx = buildAmnionObservationContext({
    scale: 'module',
    repository: 'dactyl',
    perspective: 'codebase',
    subjectRef: { id: 'src/budget', kind: 'source_component', label: 'src/budget' },
    runtimeCapabilities: cloudCaps,
  });
  const hostedJson = JSON.stringify(hostedCtx);
  assert.equal(hostedJson.includes('fn '), false, 'Hosted structural projection context must never leak raw source code');
  assert.equal(hostedJson.includes('impl '), false, 'Hosted structural projection context must never leak raw source code');
  assert.equal(hostedJson.includes('\u2014'), false, 'zero U+2014 em-dashes in hosted context');
});
