import test from 'node:test';
import assert from 'node:assert/strict';

import {
  AUTHORITY_POLYHEDRON_MAP,
  POLYHEDRON_TYPES,
  QUALITY_PRESETS,
  STRATUM_LEVELS,
  VOXEL_MEASURES,
  WEBGL2_ENGINE_VERSION,
  WebGL2SpecimenEngine,
  build3DDecomposeChambers,
  build3DVoxelLattice,
  buildAllAuthorityGeometries,
  buildComponentDetail3DLayout,
  buildCrownCollarGeometry,
  buildCylinderGeometry,
  buildIntrinsicClusterMesh,
  buildLaminaPlateGeometry,
  buildSpecimen3DLayout,
  buildSweptBezierTubesMesh,
  buildTorusGeometry,
  classifyProofPosture,
  computeClipPlane,
  computeExplodedWorldPos,
  computeSemanticZoomWeights,
  computeSnapshotMorphFrame,
  edgeStyleForBasis,
  isPointClipped,
  mat4Invert,
  mat4LookAt,
  mat4Multiply,
  mat4Ortho,
  mat4Perspective,
  projectWorldToScreen,
  unprojectRay,
} from './webgl2_engine.js';

import {
  PRESENTATION_CONTRACT_VERSION,
  buildRuntimeCapabilities,
} from './morphogenesis.js';

function assertGeometryValid(name, geom, { checkOutwardConvex = false } = {}) {
  assert.ok(geom.positions instanceof Float32Array && geom.positions.length > 0, `${name}: positions non-empty`);
  assert.ok(geom.normals instanceof Float32Array && geom.normals.length === geom.positions.length, `${name}: normals match positions`);
  assert.ok(
    (geom.indices instanceof Uint16Array || geom.indices instanceof Uint32Array) && geom.indices.length > 0,
    `${name}: indices non-empty`,
  );
  assert.equal(geom.indices.length % 3, 0, `${name}: triangle indices multiple of 3`);
  const vertCount = geom.positions.length / 3;

  for (let i = 0; i < geom.positions.length; i++) {
    assert.ok(Number.isFinite(geom.positions[i]), `${name}: finite position[${i}]`);
    assert.ok(Number.isFinite(geom.normals[i]), `${name}: finite normal[${i}]`);
  }
  for (let v = 0; v < vertCount; v++) {
    const nx = geom.normals[v * 3];
    const ny = geom.normals[v * 3 + 1];
    const nz = geom.normals[v * 3 + 2];
    const len = Math.hypot(nx, ny, nz);
    assert.ok(Math.abs(len - 1.0) < 1e-3, `${name}: unit normal at vertex ${v}, got len=${len}`);
  }
  for (let i = 0; i < geom.indices.length; i++) {
    assert.ok(geom.indices[i] < vertCount, `${name}: index ${geom.indices[i]} < vertCount ${vertCount}`);
  }
  if (checkOutwardConvex) {
    for (let t = 0; t < geom.indices.length; t += 3) {
      const i0 = geom.indices[t] * 3;
      const i1 = geom.indices[t + 1] * 3;
      const i2 = geom.indices[t + 2] * 3;
      const cx = (geom.positions[i0] + geom.positions[i1] + geom.positions[i2]) / 3;
      const cy = (geom.positions[i0 + 1] + geom.positions[i1 + 1] + geom.positions[i2 + 1]) / 3;
      const cz = (geom.positions[i0 + 2] + geom.positions[i1 + 2] + geom.positions[i2 + 2]) / 3;
      const dot = cx * geom.normals[i0] + cy * geom.normals[i0 + 1] + cz * geom.normals[i0 + 2];
      assert.ok(dot > 0, `${name}: triangle ${t / 3} normal points outward (dot=${dot})`);
    }
  }
}

test('3D matrix math: perspective, ortho, lookAt, invert, project, unproject, clip plane', () => {
  assert.equal(WEBGL2_ENGINE_VERSION, 'darkmatter.webgl2.v1');
  const view = mat4LookAt([0, 2, 10], [0, 0, 0], [0, 1, 0]);
  const persp = mat4Perspective((45 * Math.PI) / 180, 16 / 9, 0.1, 100);
  const ortho = mat4Ortho(-5, 5, -3, 3, 0.1, 100);
  const vp = mat4Multiply(persp, view);
  const inv = mat4Invert(vp);
  assert.ok(inv instanceof Float32Array && inv.length === 16);


  const prod = mat4Multiply(vp, inv);
  for (let r = 0; r < 4; r++) {
    for (let c = 0; c < 4; c++) {
      const expected = r === c ? 1 : 0;
      assert.ok(Math.abs(prod[c * 4 + r] - expected) < 1e-4, `identity[${r},${c}] got ${prod[c * 4 + r]}`);
    }
  }


  const center = projectWorldToScreen([0, 0, 0], vp, 1200, 800);
  assert.equal(center.visible, true);
  assert.ok(Math.abs(center.x - 600) < 1e-2);
  assert.ok(Math.abs(center.y - 400) < 1e-2);


  const vpOrtho = mat4Multiply(ortho, view);
  const centerOrtho = projectWorldToScreen([0, 0, 0], vpOrtho, 1200, 800);
  assert.equal(centerOrtho.visible, true);
  assert.ok(Math.abs(centerOrtho.x - 600) < 1e-2);
  assert.ok(Math.abs(centerOrtho.y - 400) < 1e-2);


  const ray = unprojectRay(600, 400, 1200, 800, inv);
  assert.ok(ray && ray.direction.length === 3);
  assert.ok(ray.direction[2] < -0.9);


  assert.deepEqual(computeClipPlane('x', 1.25), [-1, 0, 0, 1.25]);
  assert.equal(isPointClipped([2.0, 0, 0], 'x', 1.25), true);
  assert.equal(isPointClipped([0.5, 0, 0], 'x', 1.25), false);
  assert.equal(isPointClipped([99, 99, 99], 'off', 0), false);


  const base = [1.0, 0.55, 0.5];
  const rest = computeExplodedWorldPos(base, 2, 0);
  assert.deepEqual(rest, base);
  const exp = computeExplodedWorldPos(base, 2, 1.0);
  assert.ok(exp[1] > base[1] && exp[0] > base[0]);
});

test('all 7 authority polyhedra + torus + cylinder have valid outward unit geometry', () => {
  const geoms = buildAllAuthorityGeometries();
  assert.equal(Object.keys(geoms).length, 7);
  for (const type of POLYHEDRON_TYPES) {
    assert.ok(geoms[type], `geometry present for ${type}`);
    assertGeometryValid(type, geoms[type], { checkOutwardConvex: true });
  }
  assertGeometryValid('torus', buildTorusGeometry(1.0, 0.05, 32, 8));
  assertGeometryValid('cylinder', buildCylinderGeometry(0.02, 0.02, 12));


  for (const [auth, poly] of Object.entries(AUTHORITY_POLYHEDRON_MAP)) {
    assert.ok(POLYHEDRON_TYPES.includes(poly), `${auth} -> ${poly}`);
  }
});

test('swept 3D Bezier relational tubes + cones encode all canonical edge bases cleanly', () => {
  const bases = ['explicit_fk', 'validated_ref', 'witnessed_effect', 'recorded_assertion', 'inferred_ref', 'potential_consequence'];
  const defs = bases.map((basis, idx) => {
    const st = edgeStyleForBasis(basis, idx === 0);
    return {
      from: [-1.5 + idx * 0.2, -2.0, 0.5],
      to: [1.2, 1.85, -0.6 + idx * 0.15],
      radius: st.radius,
      color: st.color,
      emissive: st.emissive,
      pickId: idx + 10,
      fromStratum: 0,
      toStratum: 3,
      style: st.style,
      bowSign: idx % 2 === 0 ? 1 : -1,
    };
  });

  const mesh = buildSweptBezierTubesMesh(defs, { tubeSegs: 10, radialSegs: 6 });
  assertGeometryValid('swept_tubes', mesh);
  assert.ok(mesh.triangleCount > 200, `expected rich swept tube geometry, got ${mesh.triangleCount} tris`);
  assert.equal(mesh.pickIds.length, mesh.positions.length / 3);
  assert.equal(mesh.strataInfo.length, mesh.positions.length);


  const emptyMesh = buildSweptBezierTubesMesh([]);
  assert.equal(emptyMesh.triangleCount, 0);
  assert.equal(emptyMesh.indices.length, 0);
});

test('shared darkmatter.presentation.v1 runtime_capabilities contract for Desktop and Cloud Hosted', () => {
  assert.equal(PRESENTATION_CONTRACT_VERSION, 'darkmatter.presentation.v1');

  const desktopOk = buildRuntimeCapabilities({
    surface: 'local_desktop',
    amnionStatus: 'available',
    cloudStatus: 'local_only',
    gpuBackend: 'webgl2',
    gpuRenderer: 'WebKit WebGL',
  });
  assert.equal(desktopOk.contract_version, 'darkmatter.presentation.v1');
  assert.equal(desktopOk.surface, 'local_desktop');
  assert.equal(desktopOk.surface_label, 'Local Desktop');
  assert.equal(desktopOk.gpu_specimen.hardware_accelerated, true);
  assert.equal(desktopOk.gpu_specimen.label, 'WebGL2');
  assert.equal(desktopOk.local_execution.available, true);
  assert.equal(desktopOk.local_execution.label, 'Available');
  assert.equal(desktopOk.cloud_sync.posture, 'local_only');

  const desktopFallback = buildRuntimeCapabilities({
    surface: 'local_desktop',
    amnionStatus: 'read_only',
    gpuBackend: '2d_fallback_context_lost',
  });
  assert.equal(desktopFallback.gpu_specimen.hardware_accelerated, false);
  assert.equal(desktopFallback.gpu_specimen.label, '2D Fallback (Context Lost)');
  assert.equal(desktopFallback.local_execution.available, false);
  assert.equal(desktopFallback.local_execution.posture, 'read_only');

  const cloudHosted = buildRuntimeCapabilities({
    surface: 'cloud_hosted',
    amnionStatus: 'available',
    cloudStatus: 'hosted_managed',
    gpuBackend: 'webgl2',
  });
  assert.equal(cloudHosted.surface, 'cloud_hosted');
  assert.equal(cloudHosted.local_execution.available, false);
  assert.equal(cloudHosted.local_execution.posture, 'local_required');
  assert.equal(cloudHosted.local_execution.label, 'Local Desktop Required');
  assert.equal(cloudHosted.cloud_sync.posture, 'hosted_managed');
});

test('negative fixtures: cycles, sparse/incomplete graphs, stale proof, denied access, voxels & decompose', () => {

  const emptyLayout = buildSpecimen3DLayout({ entities: [], edges: [] }, new Map(), new Map(), null);
  assert.equal(emptyLayout.list.length, 0);
  assert.equal(build3DVoxelLattice({ entities: [] }, emptyLayout.list, 'entity_density').length, 0);


  const negScene = {
    entities: [
      {
        canonical_id: 'repo:a::task::T-1',
        key: { kind: 'task', id: 'T-1' },
        label: 'Ambiguous Service',
        stratum: 'growth',
        authority: 'authoritative_operational',
        epistemic_state: 'in_progress',
        in_cycle: true,
        epistemic_flags: ['in_cycle'],
        coordinates: { x: 40, y: 35, z: 20, radius: 9 },
      },
      {
        canonical_id: 'repo:a::task::T-2',
        key: { kind: 'task', id: 'T-2' },
        label: 'Ambiguous Service',
        stratum: 'growth',
        authority: 'assertion',
        epistemic_state: 'stale',
        epistemic_flags: ['mismatched_fence'],
        fields: { proof_applicability: 'historical_only' },
        coordinates: { x: -40, y: 35, z: -20, radius: 8 },
      },
      {
        canonical_id: 'repo:a::verification::V-1',
        key: { kind: 'task_verification', id: 'V-1' },
        label: 'Denied Proof Gate',
        stratum: 'living_object',
        authority: 'artifact_ref',
        epistemic_state: 'denied',
        coverage: 'denied',
        coordinates: { x: 25, y: 105, z: -30, radius: 7 },
      },
      {
        canonical_id: 'repo:a::spec::S-1',
        key: { kind: 'living_spec', id: 'S-1' },
        label: 'INTENT.md',
        stratum: 'seed',
        authority: 'authored_input',
        epistemic_state: 'verified',
        fields: { proof_applicability: 'currently_applicable' },
        coordinates: { x: 10, y: -105, z: 10, radius: 9 },
      },
    ],
    edges: [
      { edge_id: 'e1', from_canonical_id: 'repo:a::task::T-1', to_canonical_id: 'repo:a::task::T-2', basis: 'explicit_fk', in_cycle: true },
      { edge_id: 'e2', from_canonical_id: 'repo:a::task::T-2', to_canonical_id: 'repo:a::task::T-1', basis: 'explicit_fk', in_cycle: true },
    ],
    events: [{ stream: 'todo', seq: 1, subject_id: 'T-1' }],
  };

  assert.equal(classifyProofPosture(negScene.entities[0]), 'error');
  assert.equal(classifyProofPosture(negScene.entities[1]), 'error');
  assert.equal(classifyProofPosture(negScene.entities[2]), 'error');
  assert.equal(classifyProofPosture(negScene.entities[3]), 'verified');

  const layout = buildSpecimen3DLayout(negScene, new Map([['repo:a::task::T-1', 2]]), new Map(), 'repo:a::task::T-1');
  assert.equal(layout.list.length, 4);
  assert.equal(layout.placed.size, 4);


  for (const m of VOXEL_MEASURES) {
    const voxels = build3DVoxelLattice(negScene, layout.list, m.id);
    assert.ok(voxels.length > 0, `voxel measure ${m.id} produces cells`);
    for (const v of voxels) {
      assert.ok(v.intensity >= 0 && v.intensity <= 1, `normalized intensity for ${m.id}`);
    }
  }


  const dec0 = build3DDecomposeChambers(negScene, layout.list, []);
  assert.equal(dec0.chambers.length, STRATUM_LEVELS.length);
  const dec1 = build3DDecomposeChambers(negScene, layout.list, ['growth']);
  assert.equal(dec1.chambers.length, 1);
  assert.equal(dec1.chambers[0].title, 'task');
});

test('negative fixture: WebGL2 unsupported & context-loss graceful fallback without throwing', () => {
  let lostFired = false;
  const fakeCanvas = {
    width: 0,
    height: 0,
    style: {},
    getContext() { return null; },
    addEventListener() {},
    removeEventListener() {},
  };

  const eng = new WebGL2SpecimenEngine(fakeCanvas, {
    onContextLost() { lostFired = true; },
  });
  assert.equal(eng.supported, false);
  assert.equal(eng.telemetry.backend, '2d_fallback');
  assert.equal(eng.pickAt(100, 100), null);
  assert.equal(eng.renderFrame(0), null);

  assert.equal(eng.simulateContextLossForTest(), true);
  assert.equal(lostFired, true);
  assert.equal(eng.contextLost, true);
  assert.equal(eng.telemetry.backend, '2d_fallback_context_lost');
  assert.ok(QUALITY_PRESETS['2d']);
  eng.dispose();
});

test('intrinsic sculpted mineral clusters, lamina plates, crown collars, 4-stage zoom, detail layout, and morph invariants', () => {

  assertGeometryValid('lamina_plate', buildLaminaPlateGeometry(), { checkOutwardConvex: true });
  assertGeometryValid('crown_collar', buildCrownCollarGeometry());


  const chainMembers = [
    { pos: [-1.4, 0, 0], degree: 2, entity: { fields: { source_bytes: 4000 } } },
    { pos: [-0.5, 0.05, 0], degree: 2, entity: { fields: { source_bytes: 8000 } } },
    { pos: [0.5, -0.05, 0], degree: 2, entity: { fields: { source_bytes: 6000 } } },
    { pos: [1.4, 0, 0], degree: 2, entity: { fields: { source_bytes: 5000 } } },
    { pos: [0.0, 0.02, 0.05], degree: 3, entity: { fields: { source_bytes: 9000 } } },
  ];
  const chainMesh = buildIntrinsicClusterMesh(chainMembers, {
    id: 'reg:chain',
    covAxes: { centroid: [0, 0, 0], axes: [[1, 0, 0], [0, 1, 0], [0, 0, 1]], radii: [1.6, 0.45, 0.42] },
  }, 2);
  assertGeometryValid('intrinsic_chain', chainMesh);
  assert.equal(chainMesh.shapeKind, 'mineral_blade');


  let maxX = 0, maxY = 0;
  for (let i = 0; i < chainMesh.positions.length; i += 3) {
    maxX = Math.max(maxX, Math.abs(chainMesh.positions[i]));
    maxY = Math.max(maxY, Math.abs(chainMesh.positions[i + 1]));
  }
  assert.ok(maxX > maxY * 1.45, `expected elongated mineral blade (maxX=${maxX.toFixed(2)} > 1.45 * maxY=${maxY.toFixed(2)})`);


  const cycMembers = [0, 1, 2, 3, 4].map((k) => ({
    pos: [Math.cos((k / 5) * Math.PI * 2), 0, Math.sin((k / 5) * Math.PI * 2)],
    degree: 2,
    inTopologicalCycle: true,
    sccSize: 5,
    entity: { fields: { source_bytes: 3200 } },
  }));
  const cycMesh = buildIntrinsicClusterMesh(cycMembers, {
    id: 'reg:scc',
    groupingBasis: 'scc_cycle_ring',
    covAxes: { centroid: [0, 0, 0], axes: [[1, 0, 0], [0, 0, 1], [0, 1, 0]], radii: [1.2, 1.2, 0.5] },
  }, 2);
  assertGeometryValid('intrinsic_cycle', cycMesh);
  assert.equal(cycMesh.shapeKind, 'annular_ring');


  const shardMesh = buildIntrinsicClusterMesh(chainMembers.slice(0, 2), {
    id: 'reg:shard',
    covAxes: { centroid: [0, 0, 0], axes: [[1, 0, 0], [0, 1, 0], [0, 0, 1]], radii: [0.8, 0.5, 0.5] },
  }, 2);
  assertGeometryValid('intrinsic_shard', shardMesh);
  assert.equal(shardMesh.shapeKind, 'crystal_shard');


  assert.equal(computeSemanticZoomWeights(1.0).level, 'macro');
  assert.equal(computeSemanticZoomWeights(1.5).level, 'meso');
  assert.equal(computeSemanticZoomWeights(2.3).level, 'micro');
  const symLod = computeSemanticZoomWeights(3.2);
  assert.equal(symLod.level, 'symbols');
  assert.ok(symLod.symbols > 0.8 && symLod.micro > 0.8);


  const detailPayload = {
    files: [
      {
        file_path: 'src/core/engine.rs', base_name: 'engine.rs', committed_bytes: 9400, language: 'rust', supported: true,
        symbols: [
          { id: 's1', name: 'KernelEngine', kind: 'struct', visibility: 'public', file_path: 'src/core/engine.rs', line: 12 },
          { id: 's2', name: 'execute', kind: 'method', visibility: 'public', file_path: 'src/core/engine.rs', line: 34 },
        ],
      },
      {
        file_path: 'src/core/traits.rs', base_name: 'traits.rs', committed_bytes: 2800, language: 'rust', supported: true,
        symbols: [{ id: 's3', name: 'Executor', kind: 'trait', visibility: 'public', file_path: 'src/core/traits.rs', line: 4 }],
      },
    ],
    file_edges: [{ edge_id: 'fe1', from_file: 'src/core/engine.rs', to_file: 'src/core/traits.rs', kind: 'static_import', evidence_ref: 'src/core/engine.rs:1' }],
    symbol_edges: [{ edge_id: 'se1', from_symbol_id: 's2', to_symbol_id: 's1', kind: 'method_of', basis: 'static_syntax_declaration', evidence_ref: 'src/core/engine.rs:34' }],
  };
  const dLay = buildComponentDetail3DLayout([1.0, 0.5, -0.5], detailPayload, 0.08);
  assert.equal(dLay.files.length, 2);
  assert.equal(dLay.symbols.length, 3);
  assert.equal(dLay.fileEdges.length, 1);
  assert.equal(dLay.symbolEdges.length, 1);
  for (const f of dLay.files) assert.ok(f.pos.every(Number.isFinite));
  for (const s of dLay.symbols) assert.ok(s.pos.every(Number.isFinite));


  const prevMap = new Map([
    ['a', { pos: [0, 0, 0], scale: 0.08, rotY: 0, polyhedron: 'hex_prism', stratumIndex: 1, entity: { fields: { change_kind: 'unchanged' } } }],
    ['removed', { pos: [1, 0, 0], scale: 0.08, rotY: 0, polyhedron: 'hex_prism', stratumIndex: 1, entity: { fields: { change_kind: 'unchanged' } } }],
  ]);
  const nextMap = new Map([
    ['a', { pos: [0, 0, 0], scale: 0.08, rotY: 0, polyhedron: 'hex_prism', stratumIndex: 1, entity: { fields: { change_kind: 'modified' } } }],
    ['added', { pos: [2, 0, 0], scale: 0.08, rotY: 0, polyhedron: 'hex_prism', stratumIndex: 1, entity: { fields: { change_kind: 'added' } } }],
  ]);
  const midMorph = computeSnapshotMorphFrame(prevMap, nextMap, 0.5, false);
  assert.equal(midMorph.nonAuthoritative, true);
  assert.equal(midMorph.complete, false);
  assert.equal(midMorph.nodes.get('a').morphState, 'modified');
  assert.ok(midMorph.nodes.get('a').shimmer > 0.5);
  assert.equal(midMorph.nodes.get('added').morphState, 'added');
  assert.ok(midMorph.nodes.get('added').scaleFactor < 1.0 && midMorph.nodes.get('added').scaleFactor > 0.1);
  assert.equal(midMorph.ghosts.length, 1);

  const reducedMorph = computeSnapshotMorphFrame(prevMap, nextMap, 0.2, true);
  assert.equal(reducedMorph.complete, true);
  assert.equal(reducedMorph.ghosts.length, 0);
  assert.equal(reducedMorph.nodes.get('added').scaleFactor, 1.0);
});

test('P0 WebGL2 context loss & restore: _resetGpuHandles clears stale FBO/VAO/terrain/tube handles and restores fresh GL objects', () => {
  const listeners = new Map();
  let seq = 0;
  const makeMockGL = () => {
    const id = (tag) => ({ tag, id: ++seq });
    return {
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
      DEPTH_COMPONENT24: 0x81a6,
      DEPTH_COMPONENT: 0x1902,
      UNSIGNED_INT: 0x1405,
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
    };
  };

  let activeGL = makeMockGL();
  const fakeCanvas = {
    width: 0,
    height: 0,
    style: {},
    getContext() { return activeGL; },
    addEventListener(type, fn) { listeners.set(type, fn); },
    removeEventListener(type) { listeners.delete(type); },
  };

  let restoredFired = false;
  const eng = new WebGL2SpecimenEngine(fakeCanvas, {
    onContextRestored() { restoredFired = true; },
  });
  eng.resize(800, 600, 1);

  assert.equal(eng.supported, true);
  const oldShadowFbo = eng.shadowFbo;
  const oldShadowDepth = eng.shadowDepthTex;
  const oldShadowDummy = eng.shadowDummyTex;
  const oldPickFbo = eng.pickFbo;
  const oldPickTex = eng.pickTex;
  const oldPickDepth = eng.pickDepth;
  const oldBgProg = eng.programs.bg;
  assert.ok(oldShadowFbo && oldShadowDepth && oldShadowDummy && oldPickFbo && oldPickTex && oldPickDepth && oldBgProg);


  eng.terrainHandle = { vao: { stale: true }, buffers: [] };
  eng.chronoTerrainHandle = { vao: { stale: true }, buffers: [] };
  eng.ecoTerrainHandle = { vao: { stale: true }, buffers: [] };
  eng.reasoningTubeMesh = { vao: { stale: true }, buffers: [] };
  eng._gpuTimerQueries = [{ stale: true }];
  eng.macroMembranes = [{ stale: true }];
  eng.pickDirty = false;


  let prevented = false;
  listeners.get('webglcontextlost')({ preventDefault() { prevented = true; } });
  assert.equal(prevented, true);
  assert.equal(eng.contextLost, true);
  assert.equal(eng.supported, false);
  assert.equal(eng.shadowFbo, null);
  assert.equal(eng.shadowDepthTex, null);
  assert.equal(eng.shadowDummyTex, null);
  assert.equal(eng.shadowSize, 0);
  assert.equal(eng.pickFbo, null);
  assert.equal(eng.pickTex, null);
  assert.equal(eng.pickDepth, null);
  assert.equal(eng.pickW, 0);
  assert.equal(eng.pickH, 0);
  assert.equal(eng.pickDirty, true);
  assert.equal(eng.terrainHandle, null);
  assert.equal(eng.chronoTerrainHandle, null);
  assert.equal(eng.ecoTerrainHandle, null);
  assert.equal(eng.reasoningTubeMesh, null);
  assert.deepEqual(eng._gpuTimerQueries, []);
  assert.deepEqual(eng.macroMembranes, []);


  eng.shadowFbo = oldShadowFbo;
  eng.shadowDepthTex = oldShadowDepth;
  eng.shadowSize = 1024;
  eng.pickFbo = oldPickFbo;
  eng.pickW = 800;
  eng.pickH = 600;
  activeGL = makeMockGL();

  listeners.get('webglcontextrestored')();
  assert.equal(restoredFired, true);
  assert.equal(eng.contextLost, false);
  assert.equal(eng.supported, true);
  assert.ok(eng.shadowFbo && eng.shadowFbo !== oldShadowFbo, 'Shadow FBO must be recreated on restore');
  assert.ok(eng.shadowDepthTex && eng.shadowDepthTex !== oldShadowDepth, 'Shadow depth texture must be recreated on restore');
  assert.ok(eng.shadowDummyTex && eng.shadowDummyTex !== oldShadowDummy, 'Shadow dummy texture must be recreated on restore');
  assert.ok(eng.pickFbo && eng.pickFbo !== oldPickFbo, 'Pick FBO must be recreated on restore');
  assert.ok(eng.pickTex && eng.pickTex !== oldPickTex, 'Pick color texture must be recreated on restore');
  assert.ok(eng.pickDepth && eng.pickDepth !== oldPickDepth, 'Pick depth renderbuffer must be recreated on restore');
  assert.ok(eng.programs.bg && eng.programs.bg !== oldBgProg, 'Shader programs must be recompiled on restore');
  assert.equal(eng.pickW, 800);
  assert.equal(eng.pickH, 600);
  assert.ok(eng.shadowSize >= 512);
  eng.dispose();
});
