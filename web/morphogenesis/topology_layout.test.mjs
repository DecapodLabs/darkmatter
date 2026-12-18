import test from 'node:test';
import assert from 'node:assert/strict';

import {
  TOPOLOGY_LAYOUT_VERSION,
  alignLayoutProcrustes,
  compute3DCovarianceAxes,
  computeCondensationDAGPotential,
  computeGovernanceTopologyLayout,
  computeNormalizedLaplacianSpectral3D,
  computeTopologyLayout,
} from './topology_layout.js';
import {
  VISUAL_DESIGNS,
  buildSmoothGeodesicSphereGeometry,
  buildSpecimen3DLayout,
  buildTopologyCrystallineVoxels,
} from './webgl2_engine.js';

function makeIdenticalStratumEntities(n, prefix = 'repo:test') {


  return Array.from({ length: n }, (_, i) => ({
    canonical_id: `${prefix}::source_component::N${String(i).padStart(3, '0')}`,
    key: { kind: 'source_component', id: `N${String(i).padStart(3, '0')}` },
    label: `mod/n${i}`,
    stratum: 'growth',
    authority: 'artifact_ref',
    coverage: 'observed',
    epistemic_state: 'unchanged',
    provenance: { carrier: 'git_committed_tree', source_location: `src/mod${i}` },
  }));
}

function normalizedPairwiseDistVector(layout, ids) {
  const dists = [];
  let sumSq = 0;
  for (let i = 0; i < ids.length; i++) {
    const a = layout.positions.get(ids[i]);
    for (let j = i + 1; j < ids.length; j++) {
      const b = layout.positions.get(ids[j]);
      const d = Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
      dists.push(d);
      sumSq += d * d;
    }
  }
  const norm = Math.sqrt(sumSq) || 1;
  return dists.map((d) => d / norm);
}

function l2Distance(v1, v2) {
  let acc = 0;
  for (let i = 0; i < v1.length; i++) {
    const d = v1[i] - v2[i];
    acc += d * d;
  }
  return Math.sqrt(acc);
}

function seededShuffle(arr, seed) {
  const out = [...arr];
  let s = seed >>> 0;
  for (let i = out.length - 1; i > 0; i--) {
    s = (Math.imul(s, 1664525) + 1013904223) >>> 0;
    const j = s % (i + 1);
    const tmp = out[i];
    out[i] = out[j];
    out[j] = tmp;
  }
  return out;
}

test('topology sensitivity: identical entity counts/kinds/strata produce quantitatively distinct 3D forms', () => {
  const N = 10;
  const entities = makeIdenticalStratumEntities(N);
  const ids = entities.map((e) => e.canonical_id);


  const starEdges = [];
  for (let i = 1; i < N; i++) {
    starEdges.push({ edge_id: `s${i}`, from_canonical_id: ids[0], to_canonical_id: ids[i], edge_kind: 'import', basis: 'explicit_fk' });
  }
  const layStar = computeTopologyLayout({ entities, edges: starEdges });


  const chainEdges = [];
  for (let i = 0; i < N - 1; i++) {
    chainEdges.push({ edge_id: `c${i}`, from_canonical_id: ids[i], to_canonical_id: ids[i + 1], edge_kind: 'import', basis: 'explicit_fk' });
  }
  const layChain = computeTopologyLayout({ entities, edges: chainEdges });


  const cliqueEdges = [];
  for (let i = 0; i < 5; i++) {
    for (let j = i + 1; j < 5; j++) {
      cliqueEdges.push({ edge_id: `q1_${i}_${j}`, from_canonical_id: ids[i], to_canonical_id: ids[j], edge_kind: 'import', basis: 'explicit_fk' });
      cliqueEdges.push({ edge_id: `q2_${i}_${j}`, from_canonical_id: ids[i + 5], to_canonical_id: ids[j + 5], edge_kind: 'import', basis: 'explicit_fk' });
    }
  }
  const layCliques = computeTopologyLayout({ entities, edges: cliqueEdges });


  const cycleEdges = [
    ...chainEdges,
    { edge_id: 'cyc_close', from_canonical_id: ids[N - 1], to_canonical_id: ids[0], edge_kind: 'import', basis: 'explicit_fk' },
  ];
  const layCycle = computeTopologyLayout({ entities, edges: cycleEdges });

  assert.equal(layStar.version, TOPOLOGY_LAYOUT_VERSION);
  assert.equal(layCliques.connectedComponentCount, 2, 'Two disconnected cliques stay 2 distinct components');
  assert.equal(layCliques.regions.length, 2, 'Two disconnected cliques form 2 distinct Macro Regions');
  assert.equal(layCycle.sccs.length, 1, 'Directed cycle detects exact 10-node Tarjan SCC');
  assert.equal(layCycle.sccs[0].members.length, N);
  assert.equal(layStar.sccs.length, 0);
  assert.equal(layChain.sccs.length, 0);


  const vStar = normalizedPairwiseDistVector(layStar, ids);
  const vChain = normalizedPairwiseDistVector(layChain, ids);
  const vCliques = normalizedPairwiseDistVector(layCliques, ids);
  const vCycle = normalizedPairwiseDistVector(layCycle, ids);

  const dStarChain = l2Distance(vStar, vChain);
  const dStarCliques = l2Distance(vStar, vCliques);
  const dChainCliques = l2Distance(vChain, vCliques);
  const dChainCycle = l2Distance(vChain, vCycle);

  assert.ok(dStarChain > 0.18, `Star vs Chain L2 divergence must be substantial, got ${dStarChain}`);
  assert.ok(dStarCliques > 0.25, `Star vs Disconnected Cliques L2 divergence must be substantial, got ${dStarCliques}`);
  assert.ok(dChainCliques > 0.22, `Chain vs Disconnected Cliques L2 divergence must be substantial, got ${dChainCliques}`);
  assert.ok(dChainCycle > 0.12, `Chain vs Cycle L2 divergence must be substantial, got ${dChainCycle}`);


  const r0 = layCliques.regions[0];
  const r1 = layCliques.regions[1];
  const sep = Math.hypot(
    r0.centroid[0] - r1.centroid[0],
    r0.centroid[1] - r1.centroid[1],
    r0.centroid[2] - r1.centroid[2],
  );
  const avgR = (r0.radius + r1.radius) * 0.5;
  assert.ok(sep >= avgR * 1.6, `Disconnected cliques separation (${sep.toFixed(2)}) >= 1.6x avg radius (${(avgR * 1.6).toFixed(2)})`);
});

test('permutation determinism: 5 random shuffles of entities and edges produce exact 0.0 delta', () => {
  const entities = makeIdenticalStratumEntities(24);
  const ids = entities.map((e) => e.canonical_id);
  const edges = [];
  for (let i = 0; i < 18; i++) {
    edges.push({ edge_id: `e${i}`, from_canonical_id: ids[i], to_canonical_id: ids[(i + 1) % 18], edge_kind: 'import', basis: i % 2 === 0 ? 'explicit_fk' : 'validated_ref' });
  }
  edges.push({ edge_id: 'e_cross', from_canonical_id: ids[2], to_canonical_id: ids[9], edge_kind: 'contract', basis: 'witnessed_effect' });


  const ref = computeTopologyLayout({ entities, edges });
  for (const seed of [17, 42, 999, 314159, 271828]) {
    const perm = computeTopologyLayout({
      entities: seededShuffle(entities, seed),
      edges: seededShuffle(edges, seed ^ 0x55aa55aa),
    });
    let maxDelta = 0;
    for (const id of ids) {
      const a = ref.positions.get(id);
      const b = perm.positions.get(id);
      const d = Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
      if (d > maxDelta) maxDelta = d;
    }
    assert.equal(maxDelta, 0, `Permutation seed ${seed} must yield exact 0.0 coordinate delta, got ${maxDelta}`);
  }
});

test('zero non-topological drift: selection, hover, markers, epistemic_state, and proof_applicability produce exact 0.0 delta', () => {
  const entities = makeIdenticalStratumEntities(16);
  const ids = entities.map((e) => e.canonical_id);
  const edges = [];
  for (let i = 0; i < 12; i++) {
    edges.push({ edge_id: `e${i}`, from_canonical_id: ids[i], to_canonical_id: ids[(i + 3) % 12], edge_kind: 'import', basis: 'explicit_fk' });
  }
  const sceneA = { entities, edges };
  const layoutA = buildSpecimen3DLayout(sceneA, new Map(), new Map(), null);


  const mutatedEntities = entities.map((e, i) => ({
    ...e,
    epistemic_state: i % 2 === 0 ? 'verified' : 'stale',
    fields: { proof_applicability: i % 2 === 0 ? 'currently_applicable' : 'historical_only' },
  }));
  const markers = new Map([[ids[3], { color: '#f43f5e' }], [ids[7], { color: '#f59e0b' }]]);
  const layoutB = buildSpecimen3DLayout({ entities: mutatedEntities, edges }, new Map([[ids[0], 999]]), markers, ids[5]);

  let maxDelta = 0;
  for (const id of ids) {
    const a = layoutA.placed.get(id).pos;
    const b = layoutB.placed.get(id).pos;
    const d = Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
    if (d > maxDelta) maxDelta = d;
  }
  assert.equal(maxDelta, 0, `Selection/markers/epistemic mutations must yield exact 0.0 coordinate delta, got ${maxDelta}`);
});

test('localized update stability: adding a leaf node + edge in Community A keeps unrelated Communities B/C within < 0.15 world units', () => {

  const entities = makeIdenticalStratumEntities(18);
  const ids = entities.map((e) => e.canonical_id);
  const edges = [];
  const connectClique = (start, count, tag) => {
    for (let i = 0; i < count; i++) {
      for (let j = i + 1; j < count; j++) {
        edges.push({ edge_id: `${tag}_${i}_${j}`, from_canonical_id: ids[start + i], to_canonical_id: ids[start + j], edge_kind: 'import', basis: 'explicit_fk' });
      }
    }
  };
  connectClique(0, 6, 'A');
  connectClique(6, 6, 'B');
  connectClique(12, 6, 'C');

  const before = computeTopologyLayout({ entities, edges });
  const leaf = {
    canonical_id: 'repo:test::source_component::N099_leaf',
    key: { kind: 'source_component', id: 'N099_leaf' },
    label: 'mod/leaf',
    stratum: 'growth',
    authority: 'artifact_ref',
    coverage: 'observed',
  };
  const after = computeTopologyLayout({
    entities: [...entities, leaf],
    edges: [...edges, { edge_id: 'leaf_edge', from_canonical_id: leaf.canonical_id, to_canonical_id: ids[0], edge_kind: 'import', basis: 'explicit_fk' }],
  });

  const regBeforeB = before.regions.find((r) => r.constituentIds.includes(ids[6]));
  const regAfterB = after.regions.find((r) => r.constituentIds.includes(ids[6]));
  const regBeforeC = before.regions.find((r) => r.constituentIds.includes(ids[12]));
  const regAfterC = after.regions.find((r) => r.constituentIds.includes(ids[12]));

  const driftB = Math.hypot(
    regBeforeB.centroid[0] - regAfterB.centroid[0],
    regBeforeB.centroid[1] - regAfterB.centroid[1],
    regBeforeB.centroid[2] - regAfterB.centroid[2],
  );
  const driftC = Math.hypot(
    regBeforeC.centroid[0] - regAfterC.centroid[0],
    regBeforeC.centroid[1] - regAfterC.centroid[1],
    regBeforeC.centroid[2] - regAfterC.centroid[2],
  );
  assert.ok(driftB < 0.15, `Unrelated Community B drift must be < 0.15, got ${driftB.toFixed(4)}`);
  assert.ok(driftC < 0.15, `Unrelated Community C drift must be < 0.15, got ${driftC.toFixed(4)}`);
});

test('constituent partitioning, coverage integrity, negative fixtures, and Direction A/B geometry helpers', () => {

  const entities = makeIdenticalStratumEntities(100);
  entities[0].coverage = 'truncated';
  entities[50].coverage = 'partial';
  const ids = entities.map((e) => e.canonical_id);
  const edges = [];
  for (let i = 0; i < 80; i++) {
    edges.push({ edge_id: `d${i}`, from_canonical_id: ids[i], to_canonical_id: ids[(i + 1) % 80], edge_kind: 'import', basis: 'explicit_fk' });
    if (i % 4 === 0) {
      edges.push({ edge_id: `x${i}`, from_canonical_id: ids[i], to_canonical_id: ids[(i + 7) % 80], edge_kind: 'contract', basis: 'validated_ref' });
    }
  }

  edges.push({ edge_id: 'dangling', from_canonical_id: ids[0], to_canonical_id: 'repo:test::missing::GHOST', edge_kind: 'import', basis: 'inferred_ref' });

  const lay = computeTopologyLayout({ entities, edges });
  assert.equal(lay.unresolvedEdges.length, 1);


  const seenRegion = new Set();
  for (const r of lay.regions) {
    assert.ok(r.label && !/^0[1-4]\s+(SEED|ROOT|GROWTH|CANOPY)$/i.test(r.label), `Region label must be topology-derived, got ${r.label}`);
    assert.ok(r.covAxes && r.covAxes.axes.length === 3 && r.covAxes.radii.length === 3);
    assert.equal(r.constituentIds.length, r.constituentCount);
    for (const cid of r.constituentIds) {
      assert.equal(seenRegion.has(cid), false, `Duplicate entity ${cid} across regions`);
      seenRegion.add(cid);
    }
  }
  assert.equal(seenRegion.size, 100, 'Regions partition 100% of entities');

  const seenNb = new Set();
  for (const nb of lay.neighborhoods) {
    for (const cid of nb.constituentIds) {
      assert.equal(seenNb.has(cid), false, `Duplicate entity ${cid} across neighborhoods`);
      seenNb.add(cid);
    }
  }
  assert.equal(seenNb.size, 100, 'Neighborhoods partition 100% of entities');


  const reg0 = lay.regions.find((r) => r.constituentIds.includes(ids[0]));
  assert.equal(reg0.coverage, 'truncated');


  const sparse = computeTopologyLayout({
    entities: entities.slice(0, 2),
    edges: [{ edge_id: 'sp1', from_canonical_id: ids[0], to_canonical_id: ids[1], edge_kind: 'import', basis: 'explicit_fk' }],
  });
  assert.equal(sparse.nodes.length, 2);
  assert.equal(sparse.regions.length, 1);


  assert.ok(VISUAL_DESIGNS.mineral_manifold && VISUAL_DESIGNS.crystalline_volume);
  const sphere = buildSmoothGeodesicSphereGeometry(2);
  assert.ok(sphere.triangleCount === 320);
  const spec = buildSpecimen3DLayout({ entities, edges });
  const pickMap = new Map(spec.topology.regions.map((r, i) => [r.id, i + 1]));
  const crystalVoxels = buildTopologyCrystallineVoxels(spec.topology, spec.placed, pickMap);
  assert.ok(crystalVoxels.length > 0, 'Crystalline volume generates topology-conforming micro-voxels');
  const covCheck = compute3DCovarianceAxes([[1, 0, 0], [-1, 0, 0], [0, 0.2, 0]]);
  assert.ok(covCheck.radii[0] > covCheck.radii[1]);
});

test('SO(3) Orthogonal Procrustes alignment recovers exact 3D rotation+translation (det(R) === +1, RMS < 1e-4) and reduces multi-commit drift', () => {

  const yaw = 0.73, pitch = -0.41, roll = 0.58;
  const cy = Math.cos(yaw), sy = Math.sin(yaw);
  const cp = Math.cos(pitch), sp = Math.sin(pitch);
  const cr = Math.cos(roll), sr = Math.sin(roll);

  const Rtrue = [
    [cr * cy - sr * sp * sy, -sr * cp, cr * sy + sr * sp * cy],
    [sr * cy + cr * sp * sy, cr * cp, sr * sy - cr * sp * cy],
    [-cp * sy, sp, cp * cy],
  ];
  const tTrue = [1.45, -0.82, 2.13];

  const prev = new Map();
  const next = new Map();
  const pts = [
    [1.2, 0.4, -0.7], [-0.9, 1.5, 0.3], [0.2, -1.3, 1.1],
    [2.1, -0.5, 0.8], [-1.4, -0.9, -1.2], [0.6, 1.7, -0.4],
    [-0.3, 0.1, 1.9], [1.5, 1.1, 0.2],
  ];
  pts.forEach((p, idx) => {
    const id = `repo::mod::M${idx}`;
    prev.set(id, p);

    const d = [p[0] - tTrue[0], p[1] - tTrue[1], p[2] - tTrue[2]];
    const q = [
      Rtrue[0][0] * d[0] + Rtrue[1][0] * d[1] + Rtrue[2][0] * d[2],
      Rtrue[0][1] * d[0] + Rtrue[1][1] * d[1] + Rtrue[2][1] * d[2],
      Rtrue[0][2] * d[0] + Rtrue[1][2] * d[1] + Rtrue[2][2] * d[2],
    ];
    next.set(id, q);
  });

  const res = alignLayoutProcrustes(prev, next);
  assert.equal(res.sharedCount, pts.length);
  assert.ok(Math.abs(res.detR - 1.0) < 1e-6, `det(R) must be +1 (SO(3), no reflection), got ${res.detR}`);
  assert.ok(res.residualRMS < 1e-4, `Exact rigid recovery residualRMS must be < 1e-4, got ${res.residualRMS}`);
  assert.ok(res.afterRMS < res.beforeRMS * 0.001, 'Procrustes must collapse rigid displacement');


  const reflected = new Map();
  for (const [id, p] of prev.entries()) reflected.set(id, [-p[0], p[1], p[2]]);
  const resRefl = alignLayoutProcrustes(prev, reflected);
  assert.ok(resRefl.detR > 0.999999, `SO(3) must never emit a reflection flip, got det(R) = ${resRefl.detR}`);


  const entsV1 = makeIdenticalStratumEntities(16);
  const idsV1 = entsV1.map((e) => e.canonical_id);
  const edgesV1 = [];
  for (let i = 0; i < 15; i++) {
    edgesV1.push({ edge_id: `e${i}`, from_canonical_id: idsV1[i], to_canonical_id: idsV1[i + 1], edge_kind: 'import', basis: 'explicit_fk' });
  }
  const layV1 = computeTopologyLayout({ entities: entsV1, edges: edgesV1 });

  const entsV2 = makeIdenticalStratumEntities(22);
  const idsV2 = entsV2.map((e) => e.canonical_id);
  const edgesV2 = [...edgesV1];
  for (let i = 15; i < 21; i++) {
    edgesV2.push({ edge_id: `e${i}`, from_canonical_id: idsV2[i], to_canonical_id: idsV2[i + 1], edge_kind: 'import', basis: 'explicit_fk' });
    edgesV2.push({ edge_id: `x${i}`, from_canonical_id: idsV2[i], to_canonical_id: idsV2[i % 8], edge_kind: 'import', basis: 'validated_ref' });
  }
  const layV2 = computeTopologyLayout({ entities: entsV2, edges: edgesV2 });
  const evoAlign = alignLayoutProcrustes(layV1.positions, layV2.positions, idsV1);
  assert.ok(Math.abs(evoAlign.detR - 1.0) < 1e-6);
  assert.ok(evoAlign.afterRMS <= evoAlign.beforeRMS + 1e-9, `Cross-revision Procrustes must not increase anchor RMS (${evoAlign.afterRMS} vs ${evoAlign.beforeRMS})`);
});

test('L_sym spectral initialization, SMACOF stress diagnostics, and Condensation-DAG potential phi(v) invariants', () => {

  const names = ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H'];
  const entities = names.map((nm) => ({
    canonical_id: `repo::mod::${nm}`,
    key: { kind: 'source_component', id: nm },
    label: `src/${nm}`,
    stratum: 'growth',
    authority: 'artifact_ref',
    coverage: 'observed',
  }));
  const id = (nm) => `repo::mod::${nm}`;
  const edges = [
    ['A', 'B'], ['B', 'C'], ['C', 'D'], ['D', 'E'],
    ['E', 'F'], ['F', 'G'], ['G', 'E'],
    ['G', 'H'],
  ].map(([u, v], idx) => ({
    edge_id: `ed${idx}`,
    from_canonical_id: id(u),
    to_canonical_id: id(v),
    edge_kind: 'import',
    basis: 'explicit_fk',
  }));

  const lay = computeTopologyLayout({ entities, edges });
  assert.ok(lay.diagnostics && Number.isFinite(lay.diagnostics.macroStressEnergy));
  assert.ok(lay.diagnostics.condensationLayers >= 6, `Expected >=6 condensation DAG layers, got ${lay.diagnostics.condensationLayers}`);
  assert.equal(lay.diagnostics.sccCount, 1);


  const phi = (nm) => lay.potentials.get(id(nm));
  assert.ok(phi('A') > phi('B'), 'phi(A) > phi(B)');
  assert.ok(phi('B') > phi('C'), 'phi(B) > phi(C)');
  assert.ok(phi('C') > phi('D'), 'phi(C) > phi(D)');
  assert.ok(phi('D') > phi('E'), 'phi(D) > phi(E)');
  assert.ok(phi('E') > phi('H'), 'phi(E) > phi(H)');

  assert.equal(phi('E'), phi('F'), 'SCC members E and F share equipotential plane');
  assert.equal(phi('F'), phi('G'), 'SCC members F and G share equipotential plane');


  const adj = new Map(names.map((nm) => [id(nm), []]));
  for (const e of edges) {
    adj.get(e.from_canonical_id).push({ to: e.to_canonical_id, w: 3.0 });
    adj.get(e.to_canonical_id).push({ to: e.from_canonical_id, w: 3.0 });
  }
  const specA = computeNormalizedLaplacianSpectral3D(names.map(id), adj, 'test_lsym');
  const specB = computeNormalizedLaplacianSpectral3D(names.map(id), adj, 'test_lsym');
  assert.deepEqual(Array.from(specA.entries()), Array.from(specB.entries()), 'L_sym spectral coordinates must be strictly deterministic');
  assert.equal(typeof computeCondensationDAGPotential, 'function');
});

test('BUG-1 regression: computeGovernanceTopologyLayout executes SO(3) Procrustes alignment on prevPositions and transforms neighborhoods & bundles', () => {
  const mkGovEntity = (kind, id) => ({
    canonical_id: `repo:gov::${kind}::${id}`,
    key: { kind, id },
    label: `${kind}/${id}`,
    stratum: 'growth',
    authority: 'authoritative_operational',
    coverage: 'observed',
    epistemic_state: 'verified',
  });
  const entitiesV1 = [
    mkGovEntity('task', 'T1'),
    mkGovEntity('task', 'T2'),
    mkGovEntity('task', 'T3'),
    mkGovEntity('decision', 'D1'),
    mkGovEntity('living_spec', 'S1'),
    mkGovEntity('authoring_binding', 'B1'),
    mkGovEntity('task', 'T4'),
    mkGovEntity('task', 'T5'),
    mkGovEntity('source_component', 'SRC_IGNORED'),
  ];
  const cid = (i) => entitiesV1[i].canonical_id;
  const edgesV1 = [
    { edge_id: 'g1', from_canonical_id: cid(0), to_canonical_id: cid(1), edge_kind: 'depends_on', basis: 'explicit_fk' },
    { edge_id: 'g2', from_canonical_id: cid(1), to_canonical_id: cid(2), edge_kind: 'depends_on', basis: 'explicit_fk' },
    { edge_id: 'g3', from_canonical_id: cid(3), to_canonical_id: cid(0), edge_kind: 'approves', basis: 'validated_ref' },
    { edge_id: 'g4', from_canonical_id: cid(4), to_canonical_id: cid(1), edge_kind: 'governs', basis: 'validated_ref' },
    { edge_id: 'g5', from_canonical_id: cid(5), to_canonical_id: cid(2), edge_kind: 'leases', basis: 'witnessed_effect' },
    { edge_id: 'g6', from_canonical_id: cid(6), to_canonical_id: cid(7), edge_kind: 'depends_on', basis: 'explicit_fk' },
  ];

  const layV1 = computeGovernanceTopologyLayout({ entities: entitiesV1, edges: edgesV1 });

  const ang = 0.85;
  const c = Math.cos(ang), s = Math.sin(ang);
  const rotatedPrev = new Map();
  for (const [id, p] of layV1.positions.entries()) {
    rotatedPrev.set(id, [c * p[0] - s * p[2] + 1.2, p[1] - 0.6, s * p[0] + c * p[2] + 0.9]);
  }

  const alignedLay = computeGovernanceTopologyLayout(
    { entities: entitiesV1, edges: edgesV1 },
    { prevPositions: rotatedPrev },
  );

  assert.ok(alignedLay.procrustes, 'computeGovernanceTopologyLayout must populate procrustes metadata');
  assert.ok(alignedLay.procrustes.sharedCount >= 3);
  assert.ok(Math.abs(alignedLay.procrustes.detR - 1.0) < 1e-6, `Expected detR === 1, got ${alignedLay.procrustes.detR}`);
  assert.ok(
    alignedLay.procrustes.afterRMS <= alignedLay.procrustes.beforeRMS + 1e-6,
    `Expected afterRMS (${alignedLay.procrustes.afterRMS}) <= beforeRMS (${alignedLay.procrustes.beforeRMS})`,
  );
  assert.ok(alignedLay.procrustes.afterRMS < 1e-4, `Exact rigid governance rotation should collapse RMS, got ${alignedLay.procrustes.afterRMS}`);


  for (const nb of alignedLay.neighborhoods) {
    assert.ok(nb.centroid.every(Number.isFinite));
    if (nb.covAxes) {
      assert.ok(nb.covAxes.centroid.every(Number.isFinite));
      for (const axis of nb.covAxes.axes) {
        assert.ok(axis.every(Number.isFinite));
        const len = Math.hypot(axis[0], axis[1], axis[2]);
        assert.ok(Math.abs(len - 1.0) < 1e-4, `Rotated neighborhood covAxis must stay unit length, got ${len}`);
      }
    }
  }
  for (const b of [...(alignedLay.macroBundles || []), ...(alignedLay.mesoBundles || [])]) {
    for (const pt of b.controlPoints || []) {
      assert.ok(pt.every(Number.isFinite), 'Aligned bundle controlPoints must stay finite');
    }
  }
});

test('BUG-12 regression: spectral permutation & isolated-node invariance and Procrustes zero-covariance/NaN guards', () => {

  const ids = ['N0', 'N1', 'N2', 'N3', 'N4', 'N5'];
  const adj = new Map(ids.map((id) => [id, []]));
  const link = (a, b, w = 2.0) => {
    adj.get(a).push({ to: b, w });
    adj.get(b).push({ to: a, w });
  };
  link('N0', 'N1'); link('N1', 'N2'); link('N2', 'N3'); link('N3', 'N4'); link('N4', 'N5'); link('N0', 'N3', 1.0);

  const specOrdered = computeNormalizedLaplacianSpectral3D(ids, adj, 'perm_test');
  const specShuffled = computeNormalizedLaplacianSpectral3D(['N4', 'N1', 'N5', 'N0', 'N3', 'N2'], adj, 'perm_test');
  for (const id of ids) {
    const a = specOrdered.get(id);
    const b = specShuffled.get(id);
    const d = Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
    assert.equal(d, 0, `Shuffled input nodeIds must produce exact 0.0 delta for ${id}, got ${d}`);
  }


  const adjWithIso = new Map(adj);
  adjWithIso.set('ISO_A', []);
  adjWithIso.set('ISO_B', []);
  const specWithIso = computeNormalizedLaplacianSpectral3D([...ids, 'ISO_A', 'ISO_B'], adjWithIso, 'perm_test');
  assert.deepEqual(specWithIso.get('ISO_A'), [0, 0, 0]);
  assert.deepEqual(specWithIso.get('ISO_B'), [0, 0, 0]);
  for (const id of ids) {
    const a = specOrdered.get(id);
    const b = specWithIso.get(id);
    const d = Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
    assert.ok(d < 1e-12, `Adding isolated nodes must preserve connected spectral coordinate for ${id}, got delta ${d}`);
  }


  const prevCoinc = new Map([
    ['a', [1, 2, 3]],
    ['b', [1, 2, 3]],
    ['c', [1, 2, 3]],
    ['d', [1, 2, 3]],
  ]);
  const nextCoinc = new Map([
    ['a', [4, 5, 6]],
    ['b', [4, 5, 6]],
    ['c', [4, 5, 6]],
    ['d', [4, 5, 6]],
    ['extra', [4, 6, 6]],
  ]);
  const degenRes = alignLayoutProcrustes(prevCoinc, nextCoinc);
  assert.equal(degenRes.detR, 1);
  assert.deepEqual(degenRes.rotation, [[1, 0, 0], [0, 1, 0], [0, 0, 1]], 'Zero-covariance Procrustes must return identity I3');
  assert.deepEqual(degenRes.translation, [-3, -3, -3]);
  assert.deepEqual(degenRes.alignedPositions.get('extra'), [1, 3, 3]);


  const prevBad = new Map([
    ['a', [0, 0, 0]],
    ['b', [1, 0, 0]],
    ['c', [0, 1, 0]],
    ['bad', [NaN, Infinity, -Infinity]],
  ]);
  const nextBad = new Map([
    ['a', [0, 0, 0]],
    ['b', [1, 0, 0]],
    ['c', [0, 1, 0]],
    ['bad', [0, NaN, 1]],
  ]);
  const badRes = alignLayoutProcrustes(prevBad, nextBad);
  assert.ok(Math.abs(badRes.detR - 1) < 1e-6);
  for (const [, p] of badRes.alignedPositions.entries()) {
    assert.ok(p.every(Number.isFinite), 'Procrustes must emit only finite coordinates even with NaN/Inf inputs');
  }
});
