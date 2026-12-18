import {
  computeTopologyLayout,
  computeGovernanceTopologyLayout,
  alignLayoutProcrustes,
} from './topology_layout.js';
import {
  computeModuleAnalyticalProfile,
  FOUR_REALITY_PALETTE,
} from './spatial_query.js';
import {
  computeReasoningVisualState,
  REASONING_PARTITION_PALETTE,
} from './reasoning_algebra.js';
import {
  buildWendlandKernelField,
  buildCounterfactualVisualOverlay,
  buildStageLineageFilaments,
  WENDLAND_DEFAULT_SIGMA,
} from './reasoning_program.js';
import {
  SPLIT_MODES,
  computeDualScissorRects,
} from './split_comparator.js';
import {
  computeSensitivityOverlayFromSpectrum,
  SENSITIVITY_SIGMA_DEFAULT,
  SENSITIVITY_CLASS_CODE,
} from './design_space.js';

export const WEBGL2_ENGINE_VERSION = 'darkmatter.webgl2.v1';
export { SENSITIVITY_SIGMA_DEFAULT };

export const SUPERSTRUCTURE_VERSION = '5.0.0';

export const SUPERSTRUCTURE_ENGINE_CONTRACT = Object.freeze({
  schema_version: 'darkmatter.superstructure.engine.v1',
  engine_id: 'darkmatter.superstructure.webgl2.pbr.v1',
  renderer_family: 'cook_torrance_ggx_pbr_superstructure',
  min_version: '4.4.0',
  capabilities: Object.freeze([
    'cook_torrance_ggx_pbr',
    'wendland_c2_topography',
    'focal_aperture',
    'colocated_governance',
    'spatial_reasoning_algebra',
    'architectural_spacetime',
    'durable_investigations',
    'persistent_single_canvas',
    'design_space_pareto_prism',
    'structural_sensitivity_lens',
    'counterfactual_sandbox',
    'analytical_program_dag',
    'dual_scissor_split_comparator',
  ]),
});


export const SENSITIVITY_PALETTE = Object.freeze({
  fragility_cliff: Object.freeze({
    label: 'Fragility Cliff',
    dark: Object.freeze([0.84, 0.39, 0.31, 0.96]),
    light: Object.freeze([0.71, 0.27, 0.21, 0.96]),
  }),
  rebound_trap: Object.freeze({
    label: 'Rebound Trap',
    dark: Object.freeze([0.89, 0.60, 0.22, 0.96]),
    light: Object.freeze([0.76, 0.45, 0.12, 0.96]),
  }),
  super_linear_leverage: Object.freeze({
    label: 'Super-Linear Leverage',
    dark: Object.freeze([0.27, 0.72, 0.58, 0.96]),
    light: Object.freeze([0.16, 0.52, 0.41, 0.96]),
  }),
  improvement: Object.freeze({
    label: 'Improvement',
    dark: Object.freeze([0.36, 0.64, 0.54, 0.88]),
    light: Object.freeze([0.22, 0.48, 0.38, 0.88]),
  }),
  neutral_or_local: Object.freeze({
    label: 'Neutral / Local',
    dark: Object.freeze([0.42, 0.46, 0.52, 0.72]),
    light: Object.freeze([0.48, 0.51, 0.56, 0.72]),
  }),
});


export const CAMBRIDGE_PALETTE = Object.freeze({
  dark: {
    voidHex: '#0b0d11',
    battlespaceVoidHex: '#07090d',
    bgCenter: [0.044, 0.052, 0.072],
    bgEdge: [0.024, 0.030, 0.044],
    bgGlow: [0.34, 0.31, 0.25],
    fog: [0.028, 0.035, 0.050],
    terrainLow: [0.056, 0.065, 0.084],
    terrainHigh: [0.228, 0.244, 0.278],
    limestone: [0.768, 0.752, 0.718],
    alabasterSlate: [0.608, 0.642, 0.688],
    brushedMineral: [0.425, 0.455, 0.502],
    titanium: [0.765, 0.804, 0.848],
    brass: [0.808, 0.658, 0.365],
    sage: [0.306, 0.659, 0.522],
    vermilion: [0.785, 0.345, 0.345],
    focus: [0.745, 0.816, 0.882],
  },
  light: {
    voidHex: '#f6f4ef',
    battlespaceVoidHex: '#f5f3ee',
    bgCenter: [0.968, 0.960, 0.942],
    bgEdge: [0.914, 0.898, 0.866],
    bgGlow: [0.89, 0.86, 0.79],
    fog: [0.950, 0.940, 0.918],
    terrainLow: [0.842, 0.824, 0.784],
    terrainHigh: [0.938, 0.926, 0.898],
    limestone: [0.34, 0.36, 0.39],
    alabasterSlate: [0.26, 0.30, 0.35],
    brushedMineral: [0.40, 0.43, 0.47],
    titanium: [0.48, 0.53, 0.59],
    brass: [0.625, 0.472, 0.205],
    sage: [0.184, 0.490, 0.365],
    vermilion: [0.675, 0.235, 0.235],
    focus: [0.220, 0.376, 0.529],
  },
});


export const PBR_MATERIALS = Object.freeze({
  basalt_monolith: Object.freeze({ metallic: 0.08, roughness: 0.74 }),
  titanium_crown: Object.freeze({ metallic: 0.84, roughness: 0.26 }),
  machined_brass: Object.freeze({ metallic: 0.90, roughness: 0.22 }),
  proof_seal: Object.freeze({ metallic: 0.35, roughness: 0.34 }),
  blocker_strut: Object.freeze({ metallic: 0.35, roughness: 0.34 }),
  conduit_metal: Object.freeze({ metallic: 0.62, roughness: 0.32 }),
});

export const DIMENSION_GLYPHS = Object.freeze([
  { id: 'structure', key: '1', glyph: '◈', label: 'Structure', anchored: true, desc: 'Sculpted mineral form, byte-height monoliths, interface collars, and structural spines' },
  { id: 'flow', key: '2', glyph: '↝', label: 'Flow', anchored: false, desc: 'Evidence-grounded 3D directional vector field along observed conduits' },
  { id: 'volume', key: '3', glyph: '⬡', label: 'Volume', anchored: false, desc: 'Composable 3D volumetric scalar field and tomographic slicing' },
  { id: 'governance', key: '4', glyph: '⟡', label: 'Governance', anchored: false, desc: 'Revision-bound Decapod intent, tasks, proofs, and authority boundaries' },
  { id: 'time', key: '5', glyph: '◷', label: 'Time', anchored: false, desc: 'Directly manipulable Architectural Spacetime tomographic corridor' },
]);

export const VISUAL_DESIGNS = Object.freeze({
  mineral_manifold: {
    id: 'mineral_manifold',
    label: 'Mineral Manifold',
    shortLabel: 'Mineral',
    description: 'Organic translucent mineral membranes, braided silk conduits, and finely proportioned jewel polyhedra.',
  },
  crystalline_volume: {
    id: 'crystalline_volume',
    label: 'Crystalline Volume',
    shortLabel: 'Crystalline',
    description: 'Topology-conforming frosted-glass micro-voxel architecture, nested chambers, and architectural bridge conduits.',
  },
});

export const QUALITY_PRESETS = Object.freeze({
  high: { id: 'high', label: 'High', maxDpr: 2.0, shadowSize: 2048, terrainRes: 72, maxEdges: 320, tubeSegs: 14, radialSegs: 8, maxBgCrystals: 640 },
  balanced: { id: 'balanced', label: 'Balanced', maxDpr: 1.5, shadowSize: 1024, terrainRes: 56, maxEdges: 200, tubeSegs: 10, radialSegs: 6, maxBgCrystals: 360 },
  low: { id: 'low', label: 'Low', maxDpr: 1.0, shadowSize: 0, terrainRes: 40, maxEdges: 110, tubeSegs: 8, radialSegs: 5, maxBgCrystals: 180 },
  '2d': { id: '2d', label: '2D Fallback', maxDpr: 1.5, shadowSize: 0, terrainRes: 0, maxEdges: 0, tubeSegs: 0, radialSegs: 0, maxBgCrystals: 0 },
});

export const VOXEL_MEASURES = Object.freeze([
  { id: 'entity_density', label: 'Entity Density', desc: 'Derived spatial count of observed entities per topology cell (not proof assurance).' },
  { id: 'event_activity', label: 'Event Activity', desc: 'Derived recorded event intensity linked to entities in each cell (not proof assurance).' },
  { id: 'proof_coverage', label: 'Proof Coverage', desc: 'Derived ratio of currently head-verified records per cell (summary only; inspect records for proof).' },
  { id: 'epistemic_risk', label: 'Epistemic Risk', desc: 'Derived density of stale, contradictory, cyclic, or flagged records per cell.' },
]);


export const STRATUM_LEVELS = Object.freeze([
  { id: 'seed', index: 0, code: '01', title: 'SEED', y: -2.0, ringR: 2.55, color: [0.655, 0.565, 0.910], hex: '#a790e8' },
  { id: 'root', index: 1, code: '02', title: 'ROOT', y: -0.75, ringR: 3.15, color: [0.545, 0.620, 0.890], hex: '#8b9ee3' },
  { id: 'growth', index: 2, code: '03', title: 'GROWTH', y: 0.55, ringR: 3.45, color: [0.460, 0.745, 0.895], hex: '#75bee4' },
  { id: 'living_object', index: 3, code: '04', title: 'CANOPY', y: 1.85, ringR: 3.25, color: [0.295, 0.780, 0.615], hex: '#4bc79d' },
]);

export const AUTHORITY_POLYHEDRON_MAP = Object.freeze({
  canonical_record: 'hex_prism',
  authoritative_operational: 'hex_prism',
  immutable_history: 'hex_prism',
  artifact_ref: 'beveled_cube',
  authored_input: 'chamfered_slate',
  assertion: 'octahedron',
  advisory_knowledge: 'geodesic_icosphere',
  derived_cache: 'tetrahedron',
  service_metadata: 'precision_sphere',
});

export const POLYHEDRON_TYPES = Object.freeze([
  'hex_prism',
  'beveled_cube',
  'chamfered_slate',
  'octahedron',
  'geodesic_icosphere',
  'tetrahedron',
  'precision_sphere',
]);





export function vec3(x = 0, y = 0, z = 0) { return [x, y, z]; }
export function vec3Add(a, b) { return [a[0] + b[0], a[1] + b[1], a[2] + b[2]]; }
export function vec3Sub(a, b) { return [a[0] - b[0], a[1] - b[1], a[2] - b[2]]; }
export function vec3Scale(a, s) { return [a[0] * s, a[1] * s, a[2] * s]; }
export function vec3Dot(a, b) { return a[0] * b[0] + a[1] * b[1] + a[2] * b[2]; }
export function vec3Cross(a, b) {
  return [
    a[1] * b[2] - a[2] * b[1],
    a[2] * b[0] - a[0] * b[2],
    a[0] * b[1] - a[1] * b[0],
  ];
}
export function vec3Len(a) { return Math.hypot(a[0], a[1], a[2]); }
export function vec3Norm(a) {
  const l = Math.hypot(a[0], a[1], a[2]);
  if (l < 1e-8) return [0, 1, 0];
  return [a[0] / l, a[1] / l, a[2] / l];
}

export function mat4Identity() {
  const m = new Float32Array(16);
  m[0] = 1; m[5] = 1; m[10] = 1; m[15] = 1;
  return m;
}

export function mat4Perspective(fovRad, aspect, near, far) {
  const f = 1.0 / Math.tan(Math.max(0.05, fovRad) * 0.5);
  const nf = 1.0 / (near - far);
  const out = new Float32Array(16);
  out[0] = f / Math.max(1e-4, aspect);
  out[5] = f;
  out[10] = (far + near) * nf;
  out[11] = -1;
  out[14] = 2 * far * near * nf;
  return out;
}

export function mat4Ortho(left, right, bottom, top, near, far) {
  const lr = 1.0 / (left - right);
  const bt = 1.0 / (bottom - top);
  const nf = 1.0 / (near - far);
  const out = new Float32Array(16);
  out[0] = -2 * lr;
  out[5] = -2 * bt;
  out[10] = 2 * nf;
  out[12] = (left + right) * lr;
  out[13] = (top + bottom) * bt;
  out[14] = (far + near) * nf;
  out[15] = 1;
  return out;
}

export function mat4LookAt(eye, target, up = [0, 1, 0]) {
  const zAxis = vec3Norm(vec3Sub(eye, target));
  let xAxis = vec3Cross(up, zAxis);
  if (vec3Len(xAxis) < 1e-6) {
    xAxis = vec3Cross([0, 0, 1], zAxis);
  }
  xAxis = vec3Norm(xAxis);
  const yAxis = vec3Cross(zAxis, xAxis);

  const out = new Float32Array(16);
  out[0] = xAxis[0]; out[1] = yAxis[0]; out[2] = zAxis[0]; out[3] = 0;
  out[4] = xAxis[1]; out[5] = yAxis[1]; out[6] = zAxis[1]; out[7] = 0;
  out[8] = xAxis[2]; out[9] = yAxis[2]; out[10] = zAxis[2]; out[11] = 0;
  out[12] = -vec3Dot(xAxis, eye);
  out[13] = -vec3Dot(yAxis, eye);
  out[14] = -vec3Dot(zAxis, eye);
  out[15] = 1;
  return out;
}

export function mat4Multiply(a, b) {
  const out = new Float32Array(16);
  for (let col = 0; col < 4; col++) {
    const b0 = b[col * 4 + 0];
    const b1 = b[col * 4 + 1];
    const b2 = b[col * 4 + 2];
    const b3 = b[col * 4 + 3];
    out[col * 4 + 0] = a[0] * b0 + a[4] * b1 + a[8] * b2 + a[12] * b3;
    out[col * 4 + 1] = a[1] * b0 + a[5] * b1 + a[9] * b2 + a[13] * b3;
    out[col * 4 + 2] = a[2] * b0 + a[6] * b1 + a[10] * b2 + a[14] * b3;
    out[col * 4 + 3] = a[3] * b0 + a[7] * b1 + a[11] * b2 + a[15] * b3;
  }
  return out;
}

export function mat4Invert(m) {
  const a00 = m[0], a01 = m[1], a02 = m[2], a03 = m[3];
  const a10 = m[4], a11 = m[5], a12 = m[6], a13 = m[7];
  const a20 = m[8], a21 = m[9], a22 = m[10], a23 = m[11];
  const a30 = m[12], a31 = m[13], a32 = m[14], a33 = m[15];

  const b00 = a00 * a11 - a01 * a10;
  const b01 = a00 * a12 - a02 * a10;
  const b02 = a00 * a13 - a03 * a10;
  const b03 = a01 * a12 - a02 * a11;
  const b04 = a01 * a13 - a03 * a11;
  const b05 = a02 * a13 - a03 * a12;
  const b06 = a20 * a31 - a21 * a30;
  const b07 = a20 * a32 - a22 * a30;
  const b08 = a20 * a33 - a23 * a30;
  const b09 = a21 * a32 - a22 * a31;
  const b10 = a21 * a33 - a23 * a31;
  const b11 = a22 * a33 - a23 * a32;

  let det = b00 * b11 - b01 * b10 + b02 * b09 + b03 * b08 - b04 * b07 + b05 * b06;
  if (Math.abs(det) < 1e-10) return null;
  det = 1.0 / det;

  const out = new Float32Array(16);
  out[0] = (a11 * b11 - a12 * b10 + a13 * b09) * det;
  out[1] = (a02 * b10 - a01 * b11 - a03 * b09) * det;
  out[2] = (a31 * b05 - a32 * b04 + a33 * b03) * det;
  out[3] = (a22 * b04 - a21 * b05 - a23 * b03) * det;
  out[4] = (a12 * b08 - a10 * b11 - a13 * b07) * det;
  out[5] = (a00 * b11 - a02 * b08 + a03 * b07) * det;
  out[6] = (a32 * b02 - a30 * b05 - a33 * b01) * det;
  out[7] = (a20 * b05 - a22 * b02 + a23 * b01) * det;
  out[8] = (a10 * b10 - a11 * b08 + a13 * b06) * det;
  out[9] = (a01 * b08 - a00 * b10 - a03 * b06) * det;
  out[10] = (a30 * b04 - a31 * b02 + a33 * b00) * det;
  out[11] = (a21 * b02 - a20 * b04 - a23 * b00) * det;
  out[12] = (a11 * b07 - a10 * b09 - a12 * b06) * det;
  out[13] = (a00 * b09 - a01 * b07 + a02 * b06) * det;
  out[14] = (a31 * b01 - a30 * b03 - a32 * b00) * det;
  out[15] = (a20 * b03 - a21 * b01 + a22 * b00) * det;
  return out;
}

export function projectWorldToScreen(worldPos, viewProj, width, height) {
  const x = worldPos[0], y = worldPos[1], z = worldPos[2];
  const cx = viewProj[0] * x + viewProj[4] * y + viewProj[8] * z + viewProj[12];
  const cy = viewProj[1] * x + viewProj[5] * y + viewProj[9] * z + viewProj[13];
  const cz = viewProj[2] * x + viewProj[6] * y + viewProj[10] * z + viewProj[14];
  const cw = viewProj[3] * x + viewProj[7] * y + viewProj[11] * z + viewProj[15];
  if (Math.abs(cw) < 1e-6 || cw <= 0) {
    return { x: -9999, y: -9999, ndcZ: 2, visible: false, w: cw };
  }
  const ndcX = cx / cw;
  const ndcY = cy / cw;
  const ndcZ = cz / cw;
  return {
    x: (ndcX * 0.5 + 0.5) * width,
    y: (0.5 - ndcY * 0.5) * height,
    ndcZ,
    visible: ndcZ >= -1 && ndcZ <= 1 && ndcX >= -1.2 && ndcX <= 1.2 && ndcY >= -1.2 && ndcY <= 1.2,
    w: cw,
  };
}

export function unprojectRay(cssX, cssY, width, height, invViewProj) {
  if (!invViewProj) return null;
  const ndcX = (cssX / Math.max(1, width)) * 2 - 1;
  const ndcY = 1 - (cssY / Math.max(1, height)) * 2;
  function mulPoint(nx, ny, nz) {
    const x = invViewProj[0] * nx + invViewProj[4] * ny + invViewProj[8] * nz + invViewProj[12];
    const y = invViewProj[1] * nx + invViewProj[5] * ny + invViewProj[9] * nz + invViewProj[13];
    const z = invViewProj[2] * nx + invViewProj[6] * ny + invViewProj[10] * nz + invViewProj[14];
    const w = invViewProj[3] * nx + invViewProj[7] * ny + invViewProj[11] * nz + invViewProj[15];
    const invW = Math.abs(w) > 1e-7 ? 1 / w : 1;
    return [x * invW, y * invW, z * invW];
  }
  const nearPt = mulPoint(ndcX, ndcY, -1);
  const farPt = mulPoint(ndcX, ndcY, 1);
  return { origin: nearPt, direction: vec3Norm(vec3Sub(farPt, nearPt)) };
}

export function computeClipPlane(sliceAxis, slicePos) {
  const pos = Number.isFinite(slicePos) ? slicePos : 0;
  if (sliceAxis === 'x') return [-1, 0, 0, pos];
  if (sliceAxis === 'y') return [0, -1, 0, pos];
  if (sliceAxis === 'z') return [0, 0, -1, pos];
  return [0, 0, 0, 1000];
}

export function isPointClipped(worldPos, sliceAxis, slicePos) {
  if (!sliceAxis || sliceAxis === 'off') return false;
  const p = computeClipPlane(sliceAxis, slicePos);
  return (worldPos[0] * p[0] + worldPos[1] * p[1] + worldPos[2] * p[2] + p[3]) < 0;
}

export function computeExplodedWorldPos(basePos, stratumIndex, explode) {
  const e = Math.max(0, Math.min(1, Number.isFinite(explode) ? explode : 0));
  if (e < 1e-5) return [basePos[0], basePos[1], basePos[2]];
  const dy = (stratumIndex - 1.5) * 0.56 * e;
  const radialBoost = 1.0 + 0.14 * e;
  return [basePos[0] * radialBoost, basePos[1] + dy, basePos[2] * radialBoost];
}

export function computeSemanticZoomWeights(zoomRatio) {
  const z = Number.isFinite(zoomRatio) ? zoomRatio : 1.0;
  const clamp01 = (v) => Math.max(0, Math.min(1, v));
  const ecosystem = clamp01((0.46 - z) / 0.14);
  const macro = clamp01((1.62 - z) / 0.62) * (1.0 - ecosystem);
  const mesoIn = clamp01((z - 1.14) / 0.42);
  const mesoOut = clamp01((2.65 - z) / 0.72);
  const meso = mesoIn * mesoOut;
  const micro = clamp01((z - 1.55) / 0.55);
  const symbols = clamp01((z - 2.45) / 0.60);
  const level = z < 0.38 ? 'ecosystem' : (z < 1.24 ? 'macro' : (z < 1.88 ? 'meso' : (z < 2.85 ? 'micro' : 'symbols')));
  let scale6 = 'repository';
  if (z < 0.38) scale6 = 'ecosystem';
  else if (z < 0.86) scale6 = 'repository';
  else if (z < 1.24) scale6 = 'region';
  else if (z < 1.88) scale6 = 'module';
  else if (z < 2.85) scale6 = 'file';
  else scale6 = 'symbol';
  return { level, scale6, zoomRatio: z, ecosystem, macro, meso, micro, symbols };
}





function buildFlatMesh(triangles) {
  const positions = new Float32Array(triangles.length * 9);
  const normals = new Float32Array(triangles.length * 9);
  const indices = new Uint16Array(triangles.length * 3);
  for (let i = 0; i < triangles.length; i++) {
    const [a, b, c] = triangles[i];
    const n = vec3Norm(vec3Cross(vec3Sub(b, a), vec3Sub(c, a)));
    for (let k = 0; k < 3; k++) {
      const p = triangles[i][k];
      const base = (i * 3 + k) * 3;
      positions[base + 0] = p[0];
      positions[base + 1] = p[1];
      positions[base + 2] = p[2];
      normals[base + 0] = n[0];
      normals[base + 1] = n[1];
      normals[base + 2] = n[2];
      indices[i * 3 + k] = i * 3 + k;
    }
  }
  return { positions, normals, indices, triangleCount: triangles.length };
}

function addQuad(tris, a, b, c, d) {
  tris.push([a, b, c], [a, c, d]);
}

export function buildHexPrismGeometry() {
  const tris = [];
  const sides = 6;
  const rOuter = 1.0, rCap = 0.72, yMid = 0.72, yTip = 1.12;
  const ring = (r, y) => {
    const pts = [];
    for (let i = 0; i < sides; i++) {
      const a = (i / sides) * Math.PI * 2 + Math.PI / 6;
      pts.push([Math.cos(a) * r, y, Math.sin(a) * r]);
    }
    return pts;
  };
  const botCap = ring(rCap, -yTip), botMid = ring(rOuter, -yMid);
  const topMid = ring(rOuter, yMid), topCap = ring(rCap, yTip);
  const topCenter = [0, yTip, 0], botCenter = [0, -yTip, 0];
  for (let i = 0; i < sides; i++) {
    const j = (i + 1) % sides;
    addQuad(tris, botMid[i], topMid[i], topMid[j], botMid[j]);
    addQuad(tris, topMid[i], topCap[i], topCap[j], topMid[j]);
    addQuad(tris, botCap[i], botMid[i], botMid[j], botCap[j]);
    tris.push([topCenter, topCap[j], topCap[i]]);
    tris.push([botCenter, botCap[i], botCap[j]]);
  }
  return buildFlatMesh(tris);
}

export function buildBeveledCubeGeometry(sx = 0.92, sy = 0.92, sz = 0.92, bevel = 0.22) {
  const tris = [];
  const ix = sx * (1 - bevel), iy = sy * (1 - bevel), iz = sz * (1 - bevel);
  addQuad(tris, [-ix, -iy, sz], [ix, -iy, sz], [ix, iy, sz], [-ix, iy, sz]);
  addQuad(tris, [ix, -iy, -sz], [-ix, -iy, -sz], [-ix, iy, -sz], [ix, iy, -sz]);
  addQuad(tris, [sx, -iy, iz], [sx, -iy, -iz], [sx, iy, -iz], [sx, iy, iz]);
  addQuad(tris, [-sx, -iy, -iz], [-sx, -iy, iz], [-sx, iy, iz], [-sx, iy, -iz]);
  addQuad(tris, [-ix, sy, iz], [ix, sy, iz], [ix, sy, -iz], [-ix, sy, -iz]);
  addQuad(tris, [-ix, -sy, -iz], [ix, -sy, -iz], [ix, -sy, iz], [-ix, -sy, iz]);

  addQuad(tris, [ix, -iy, sz], [sx, -iy, iz], [sx, iy, iz], [ix, iy, sz]);
  addQuad(tris, [-sx, -iy, iz], [-ix, -iy, sz], [-ix, iy, sz], [-sx, iy, iz]);
  addQuad(tris, [sx, -iy, -iz], [ix, -iy, -sz], [ix, iy, -sz], [sx, iy, -iz]);
  addQuad(tris, [-ix, -iy, -sz], [-sx, -iy, -iz], [-sx, iy, -iz], [-ix, iy, -sz]);
  addQuad(tris, [-ix, iy, sz], [ix, iy, sz], [ix, sy, iz], [-ix, sy, iz]);
  addQuad(tris, [ix, iy, -sz], [-ix, iy, -sz], [-ix, sy, -iz], [ix, sy, -iz]);
  addQuad(tris, [sx, iy, iz], [sx, iy, -iz], [ix, sy, -iz], [ix, sy, iz]);
  addQuad(tris, [-sx, iy, -iz], [-sx, iy, iz], [-ix, sy, iz], [-ix, sy, -iz]);
  addQuad(tris, [ix, -iy, sz], [-ix, -iy, sz], [-ix, -sy, iz], [ix, -sy, iz]);
  addQuad(tris, [-ix, -iy, -sz], [ix, -iy, -sz], [ix, -sy, -iz], [-ix, -sy, -iz]);
  addQuad(tris, [sx, -iy, -iz], [sx, -iy, iz], [ix, -sy, iz], [ix, -sy, -iz]);
  addQuad(tris, [-sx, -iy, iz], [-sx, -iy, -iz], [-ix, -sy, -iz], [-ix, -sy, iz]);

  tris.push([[ix, iy, sz], [sx, iy, iz], [ix, sy, iz]]);
  tris.push([[-sx, iy, iz], [-ix, iy, sz], [-ix, sy, iz]]);
  tris.push([[sx, iy, -iz], [ix, iy, -sz], [ix, sy, -iz]]);
  tris.push([[-ix, iy, -sz], [-sx, iy, -iz], [-ix, sy, -iz]]);
  tris.push([[sx, -iy, iz], [ix, -iy, sz], [ix, -sy, iz]]);
  tris.push([[-ix, -iy, sz], [-sx, -iy, iz], [-ix, -sy, iz]]);
  tris.push([[ix, -iy, -sz], [sx, -iy, -iz], [ix, -sy, -iz]]);
  tris.push([[-sx, -iy, -iz], [-ix, -iy, -sz], [-ix, -sy, -iz]]);
  return buildFlatMesh(tris);
}

export function buildChamferedSlateGeometry() {
  return buildBeveledCubeGeometry(1.12, 0.44, 0.88, 0.24);
}

export function buildOctahedronGeometry() {
  const t = [0, 1.15, 0], b = [0, -1.15, 0];
  const e0 = [1.0, 0, 0], e1 = [0, 0, -1.0], e2 = [-1.0, 0, 0], e3 = [0, 0, 1.0];
  return buildFlatMesh([
    [t, e3, e0], [t, e0, e1], [t, e1, e2], [t, e2, e3],
    [b, e0, e3], [b, e1, e0], [b, e2, e1], [b, e3, e2],
  ]);
}

export function buildTetrahedronGeometry() {
  const s = 1.05;
  const v0 = vec3Scale(vec3Norm([1, 1, 1]), s);
  const v1 = vec3Scale(vec3Norm([-1, -1, 1]), s);
  const v2 = vec3Scale(vec3Norm([-1, 1, -1]), s);
  const v3 = vec3Scale(vec3Norm([1, -1, -1]), s);
  return buildFlatMesh([
    [v0, v2, v1], [v0, v1, v3], [v0, v3, v2], [v1, v2, v3],
  ]);
}

function createSubdividedIcosahedron(subdivisions = 1) {
  const t = (1 + Math.sqrt(5)) / 2;
  let verts = [
    [-1, t, 0], [1, t, 0], [-1, -t, 0], [1, -t, 0],
    [0, -1, t], [0, 1, t], [0, -1, -t], [0, 1, -t],
    [t, 0, -1], [t, 0, 1], [-t, 0, -1], [-t, 0, 1],
  ].map((v) => vec3Norm(v));
  let faces = [
    [0, 11, 5], [0, 5, 1], [0, 1, 7], [0, 7, 10], [0, 10, 11],
    [1, 5, 9], [5, 11, 4], [11, 10, 2], [10, 7, 6], [7, 1, 8],
    [3, 9, 4], [3, 4, 2], [3, 2, 6], [3, 6, 8], [3, 8, 9],
    [4, 9, 5], [2, 4, 11], [6, 2, 10], [8, 6, 7], [9, 8, 1],
  ];
  for (let s = 0; s < subdivisions; s++) {
    const midCache = new Map();
    const getMid = (i0, i1) => {
      const k = i0 < i1 ? `${i0}:${i1}` : `${i1}:${i0}`;
      if (midCache.has(k)) return midCache.get(k);
      const v = vec3Norm(vec3Add(verts[i0], verts[i1]));
      const idx = verts.length;
      verts.push(v);
      midCache.set(k, idx);
      return idx;
    };
    const next = [];
    for (const [a, b, c] of faces) {
      const ab = getMid(a, b), bc = getMid(b, c), ca = getMid(c, a);
      next.push([a, ab, ca], [b, bc, ab], [c, ca, bc], [ab, bc, ca]);
    }
    faces = next;
  }
  return { verts, faces };
}

export function buildGeodesicIcosphereGeometry(subdivisions = 1) {
  const { verts, faces } = createSubdividedIcosahedron(subdivisions);
  return buildFlatMesh(faces.map(([a, b, c]) => [verts[a], verts[b], verts[c]]));
}


export function buildSmoothGeodesicSphereGeometry(subdivisions = 3) {
  const { verts, faces } = createSubdividedIcosahedron(subdivisions);
  const positions = new Float32Array(verts.length * 3);
  const normals = new Float32Array(verts.length * 3);
  for (let i = 0; i < verts.length; i++) {
    const v = verts[i];
    positions[i * 3 + 0] = v[0]; positions[i * 3 + 1] = v[1]; positions[i * 3 + 2] = v[2];
    normals[i * 3 + 0] = v[0]; normals[i * 3 + 1] = v[1]; normals[i * 3 + 2] = v[2];
  }
  const indices = new Uint16Array(faces.length * 3);
  for (let i = 0; i < faces.length; i++) {
    indices[i * 3 + 0] = faces[i][0];
    indices[i * 3 + 1] = faces[i][1];
    indices[i * 3 + 2] = faces[i][2];
  }
  return { positions, normals, indices, triangleCount: faces.length };
}

export function buildPrecisionSphereGeometry(latSegs = 12, lonSegs = 18) {
  const positions = [], normals = [], indices = [];
  for (let lat = 0; lat <= latSegs; lat++) {
    const theta = (lat / latSegs) * Math.PI;
    const st = Math.sin(theta), ct = Math.cos(theta);
    for (let lon = 0; lon <= lonSegs; lon++) {
      const phi = (lon / lonSegs) * Math.PI * 2;
      const nx = st * Math.cos(phi), ny = ct, nz = st * Math.sin(phi);
      positions.push(nx, ny, nz);
      normals.push(nx, ny, nz);
    }
  }
  const stride = lonSegs + 1;
  for (let lat = 0; lat < latSegs; lat++) {
    for (let lon = 0; lon < lonSegs; lon++) {
      const a = lat * stride + lon;
      const b = a + stride;
      indices.push(a, a + 1, b);
      indices.push(b, a + 1, b + 1);
    }
  }
  return {
    positions: new Float32Array(positions),
    normals: new Float32Array(normals),
    indices: new Uint16Array(indices),
    triangleCount: indices.length / 3,
  };
}

export function buildTorusGeometry(majorR = 1.0, minorR = 0.036, majorSegs = 40, minorSegs = 10) {
  const positions = [], normals = [], indices = [];
  for (let i = 0; i <= majorSegs; i++) {
    const u = (i / majorSegs) * Math.PI * 2;
    const cosU = Math.cos(u), sinU = Math.sin(u);
    for (let j = 0; j <= minorSegs; j++) {
      const v = (j / minorSegs) * Math.PI * 2;
      const cosV = Math.cos(v), sinV = Math.sin(v);
      const r = majorR + minorR * cosV;
      positions.push(r * cosU, minorR * sinV, r * sinU);
      normals.push(cosV * cosU, sinV, cosV * sinU);
    }
  }
  const stride = minorSegs + 1;
  for (let i = 0; i < majorSegs; i++) {
    for (let j = 0; j < minorSegs; j++) {
      const a = i * stride + j;
      const b = a + stride;
      indices.push(a, b, a + 1);
      indices.push(b, b + 1, a + 1);
    }
  }
  return {
    positions: new Float32Array(positions),
    normals: new Float32Array(normals),
    indices: new Uint16Array(indices),
    triangleCount: indices.length / 3,
  };
}

export function buildCylinderGeometry(radiusTop = 0.025, radiusBot = 0.025, segs = 12) {
  const positions = [], normals = [], indices = [];
  for (let i = 0; i <= segs; i++) {
    const a = (i / segs) * Math.PI * 2;
    const ca = Math.cos(a), sa = Math.sin(a);
    positions.push(ca * radiusBot, -0.5, sa * radiusBot);
    normals.push(ca, 0, sa);
    positions.push(ca * radiusTop, 0.5, sa * radiusTop);
    normals.push(ca, 0, sa);
  }
  for (let i = 0; i < segs; i++) {
    const k = i * 2;
    indices.push(k, k + 1, k + 2);
    indices.push(k + 2, k + 1, k + 3);
  }
  return {
    positions: new Float32Array(positions),
    normals: new Float32Array(normals),
    indices: new Uint16Array(indices),
    triangleCount: indices.length / 3,
  };
}


export function buildLaminaPlateGeometry() {
  const tris = [];
  const sides = 6;
  const rOuter = 1.08, rBevel = 0.94, yMid = 0.08, yTop = 0.14;
  const ring = (r, y) => {
    const pts = [];
    for (let i = 0; i < sides; i++) {
      const a = (i / sides) * Math.PI * 2 + Math.PI / 6;
      pts.push([Math.cos(a) * r, y, Math.sin(a) * r]);
    }
    return pts;
  };
  const bCap = ring(rBevel, -yTop), bMid = ring(rOuter, -yMid);
  const tMid = ring(rOuter, yMid), tCap = ring(rBevel, yTop);
  const topC = [0, yTop, 0], botC = [0, -yTop, 0];
  for (let i = 0; i < sides; i++) {
    const j = (i + 1) % sides;
    addQuad(tris, bMid[i], tMid[i], tMid[j], bMid[j]);
    addQuad(tris, tMid[i], tCap[i], tCap[j], tMid[j]);
    addQuad(tris, bCap[i], bMid[i], bMid[j], bCap[j]);
    tris.push([topC, tCap[j], tCap[i]]);
    tris.push([botC, bCap[i], bCap[j]]);
  }
  return buildFlatMesh(tris);
}


export function buildCrownCollarGeometry(innerR = 0.86, outerR = 1.12, halfH = 0.09) {
  const tris = [];
  const sides = 6;
  const ring = (r, y) => {
    const pts = [];
    for (let i = 0; i < sides; i++) {
      const a = (i / sides) * Math.PI * 2 + Math.PI / 6;
      pts.push([Math.cos(a) * r, y, Math.sin(a) * r]);
    }
    return pts;
  };
  const oBot = ring(outerR, -halfH), oTop = ring(outerR, halfH);
  const iBot = ring(innerR, -halfH), iTop = ring(innerR, halfH);
  for (let i = 0; i < sides; i++) {
    const j = (i + 1) % sides;
    addQuad(tris, oBot[i], oTop[i], oTop[j], oBot[j]);
    addQuad(tris, iTop[i], iBot[i], iBot[j], iTop[j]);
    addQuad(tris, oTop[i], iTop[i], iTop[j], oTop[j]);
    addQuad(tris, iBot[i], oBot[i], oBot[j], iBot[j]);
  }
  return buildFlatMesh(tris);
}



export function buildAstrolabeSpindleGeometry(sides = 8) {
  const tris = [];
  const ring = (r, y) => {
    const pts = [];
    for (let i = 0; i < sides; i++) {
      const a = (i / sides) * Math.PI * 2;
      pts.push([Math.cos(a) * r, y, Math.sin(a) * r]);
    }
    return pts;
  };
  const topTip = [0, 1.38, 0];
  const botTip = [0, -1.38, 0];
  const upperCrown = ring(0.46, 0.72);
  const eqTop = ring(0.96, 0.16);
  const eqMid = ring(1.12, 0.0);
  const eqBot = ring(0.96, -0.16);
  const lowerCrown = ring(0.46, -0.72);

  for (let i = 0; i < sides; i++) {
    const j = (i + 1) % sides;
    tris.push([topTip, upperCrown[j], upperCrown[i]]);
    addQuad(tris, eqTop[i], upperCrown[i], upperCrown[j], eqTop[j]);
    addQuad(tris, eqMid[i], eqTop[i], eqTop[j], eqMid[j]);
    addQuad(tris, eqBot[i], eqMid[i], eqMid[j], eqBot[j]);
    addQuad(tris, lowerCrown[i], eqBot[i], eqBot[j], lowerCrown[j]);
    tris.push([botTip, lowerCrown[i], lowerCrown[j]]);
  }
  return buildFlatMesh(tris);
}


export function buildGimbalRingGeometry(majorR = 1.0, minorR = 0.032, tiltRad = 0.56, majorSegs = 40, minorSegs = 10) {
  const base = buildTorusGeometry(majorR, minorR, majorSegs, minorSegs);
  const c = Math.cos(tiltRad);
  const s = Math.sin(tiltRad);
  const pos = base.positions;
  const norm = base.normals;
  for (let i = 0; i < pos.length; i += 3) {
    const y = pos[i + 1], z = pos[i + 2];
    pos[i + 1] = y * c - z * s;
    pos[i + 2] = y * s + z * c;
    const ny = norm[i + 1], nz = norm[i + 2];
    norm[i + 1] = ny * c - nz * s;
    norm[i + 2] = ny * s + nz * c;
  }
  return base;
}


export function buildSteppedPlinthGeometry(sides = 8) {
  const tris = [];
  const ring = (r, y) => {
    const out = [];
    for (let i = 0; i < sides; i++) {
      const a = (i / sides) * Math.PI * 2 + Math.PI / sides;
      out.push([Math.cos(a) * r, y, Math.sin(a) * r]);
    }
    return out;
  };
  const tier0Bot = ring(1.38, -0.50);
  const tier0Top = ring(1.30, -0.08);
  const tier1Bot = ring(1.12, -0.08);
  const tier1Top = ring(1.04, 0.28);
  const tier2Bot = ring(0.92, 0.28);
  const tier2Top = ring(0.86, 0.50);
  const capC = [0, 0.50, 0];
  const botC = [0, -0.50, 0];
  for (let i = 0; i < sides; i++) {
    const j = (i + 1) % sides;
    addQuad(tris, tier0Bot[i], tier0Top[i], tier0Top[j], tier0Bot[j]);
    addQuad(tris, tier0Top[i], tier1Bot[i], tier1Bot[j], tier0Top[j]);
    addQuad(tris, tier1Bot[i], tier1Top[i], tier1Top[j], tier1Bot[j]);
    addQuad(tris, tier1Top[i], tier2Bot[i], tier2Bot[j], tier1Top[j]);
    addQuad(tris, tier2Bot[i], tier2Top[i], tier2Top[j], tier2Bot[j]);
    tris.push([capC, tier2Top[j], tier2Top[i]]);
    tris.push([botC, tier0Bot[i], tier0Bot[j]]);
  }
  return buildFlatMesh(tris);
}


export function buildSurveyDomeGeometry(latSegs = 10, lonSegs = 32, heightScale = 0.42) {
  const pos = [];
  const norm = [];
  const idx = [];
  for (let la = 0; la <= latSegs; la++) {
    const v = la / latSegs;
    const phi = v * (Math.PI * 0.5);
    const cp = Math.cos(phi);
    const sp = Math.sin(phi);
    for (let lo = 0; lo <= lonSegs; lo++) {
      const th = (lo / lonSegs) * Math.PI * 2;
      const x = cp * Math.cos(th);
      const y = sp * heightScale;
      const z = cp * Math.sin(th);
      pos.push(x, y, z);
      const n = vec3Norm([x, sp / Math.max(0.15, heightScale), z]);
      norm.push(n[0], n[1], n[2]);
    }
  }
  const stride = lonSegs + 1;
  for (let la = 0; la < latSegs; la++) {
    for (let lo = 0; lo < lonSegs; lo++) {
      const a = la * stride + lo;
      const b = a + 1;
      const c = a + stride;
      const d = c + 1;
      idx.push(a, c, b, b, c, d);
    }
  }
  return {
    positions: new Float32Array(pos),
    normals: new Float32Array(norm),
    indices: new Uint16Array(idx),
    triangleCount: idx.length / 3,
  };
}




export function buildTopologicalTerrainMesh(layoutList, {
  gridRes = 72,
  radius = 0,
  baseY = -1.15,
  maxRelief = 1.38,
  coverageIncomplete = false,
  isGovernance = false,
  analyticalField = 'committed_bytes',
  metricsProfile = null,
  sensitivityOverlay = null,
} = {}) {
  const res = Math.max(16, Math.min(96, Math.round(gridRes || 72)));
  const linked = [];
  let maxDistXZ = 2.4;
  const field = String(analyticalField || 'committed_bytes');

  for (const rec of layoutList || []) {
    if (!rec || !rec.pos) continue;
    const x = Number(rec.pos[0]) || 0;
    const z = Number(rec.pos[2]) || 0;
    const r = Math.hypot(x, z);
    if (!rec.isUnlinked && r > maxDistXZ) maxDistXZ = r;
    if (rec.isUnlinked) continue;
    const flds = rec.entity?.fields || {};
    const srcBytes = Math.max(0, Number(flds.source_bytes || 0));
    const deg = Math.max(0, Number(rec.degree || 0));
    const modMetric = metricsProfile
      ? (metricsProfile.byCanonical.get(rec.entity?.canonical_id) || metricsProfile.byId.get(rec.entity?.key?.id) || null)
      : null;

    let weight = 0.65;
    let sigma = 0.65;
    if (field === 'brandes_bottleneck' && !isGovernance) {
      const cb = modMetric ? Math.max(Number(modMetric.cbDir || 0), Number(modMetric.cbUndir || 0) * 0.35) : 0;
      const peakNorm = metricsProfile && metricsProfile.maxCbDir > 1e-6
        ? (Number(modMetric?.cbDir || 0) / metricsProfile.maxCbDir)
        : cb;
      weight = 0.10 + Math.pow(Math.max(0, Math.min(1, peakNorm)), 0.72) * 2.45 + Math.min(0.28, (modMetric?.ca || 0) * 0.025);
      sigma = Math.max(0.34, Math.min(0.68, 0.36 + (1.0 - Math.min(1, peakNorm)) * 0.24));
    } else if (field === 'martin_instability' && !isGovernance) {
      const inst = modMetric && modMetric.instability !== null ? Number(modMetric.instability) : null;
      const sdpBoost = modMetric ? Math.min(0.45, (modMetric.sdpViolationsOut + modMetric.sdpViolationsIn) * 0.16) : 0;
      weight = inst === null ? 0.10 : (0.18 + inst * 1.45 + sdpBoost);
      sigma = Math.max(0.40, Math.min(0.84, 0.44 + (inst === null ? 0.12 : inst * 0.26)));
    } else if (field === 'four_reality' && !isGovernance) {
      const frState = modMetric?.fourRealityState || 'observed_unproven';
      const frSpec = FOUR_REALITY_PALETTE[frState] || FOUR_REALITY_PALETTE.observed_unproven;
      weight = 0.22 + frSpec.relief * 1.35;
      sigma = Math.max(0.44, Math.min(0.90, 0.48 + frSpec.relief * 0.28));
    } else if (field === 'structural_sensitivity' && !isGovernance) {
      const modId = rec.entity?.key?.id || rec.entity?.id || rec.entity?.label || '';
      const cid = rec.entity?.canonical_id || '';
      const sens = sensitivityOverlay?.moduleById?.[modId] || sensitivityOverlay?.moduleById?.[cid] || null;
      const scalar = sens ? Math.max(0, Math.min(1, Number(sens.scalar || 0))) : 0;
      const cls = sens?.classification || 'neutral_or_local';
      const classBoost = cls === 'fragility_cliff' ? 0.52
        : (cls === 'rebound_trap' ? 0.36
          : (cls === 'super_linear_leverage' ? 0.32 : 0.0));
      weight = 0.14 + Math.pow(scalar, 0.80) * 1.85 + classBoost;
      sigma = Math.max(0.38, Math.min(0.76, 0.40 + (1.0 - scalar) * 0.28));
    } else {
      const byteWeight = srcBytes > 0 ? (0.45 + Math.log2(1 + srcBytes / 512) * 0.24) : 0.65;
      const centralityWeight = 0.55 + Math.log2(1 + deg) * 0.34;
      weight = isGovernance
        ? (0.55 + Math.log2(1 + deg) * 0.38)
        : (byteWeight * 0.62 + centralityWeight * 0.38);
      sigma = Math.max(0.46, Math.min(1.06, 0.48 + Math.sqrt(Math.max(0.25, weight)) * 0.20));
    }
    linked.push({ x, z, weight, sigma, invTwoSig2: 1.0 / (2.0 * sigma * sigma) });
  }

  const datumRadius = radius > 0 ? radius : Math.max(4.6, maxDistXZ * 1.52 + 0.9);
  const span = datumRadius * 2.08;
  const minCoord = -span * 0.5;
  const step = span / (res - 1);

  const vertCount = res * res;
  const rawH = new Float32Array(vertCount);
  const rawDx = new Float32Array(vertCount);
  const rawDz = new Float32Array(vertCount);

  let peakRaw = 0;
  for (let iz = 0; iz < res; iz++) {
    const z = minCoord + iz * step;
    for (let ix = 0; ix < res; ix++) {
      const x = minCoord + ix * step;
      const idx = iz * res + ix;
      let h = 0;
      let dhdx = 0;
      let dhdz = 0;
      for (let s = 0; s < linked.length; s++) {
        const smp = linked[s];
        const dx = x - smp.x;
        const dz = z - smp.z;
        const d2 = dx * dx + dz * dz;
        const g = smp.weight * Math.exp(-d2 * smp.invTwoSig2);
        h += g;
        const fac = -2.0 * smp.invTwoSig2 * g;
        dhdx += fac * dx;
        dhdz += fac * dz;
      }
      rawH[idx] = h;
      rawDx[idx] = dhdx;
      rawDz[idx] = dhdz;
      if (h > peakRaw) peakRaw = h;
    }
  }

  const normScale = peakRaw > 1e-5 ? (maxRelief / peakRaw) : 0.0;
  const positions = new Float32Array(vertCount * 3);
  const normals = new Float32Array(vertCount * 3);
  const elevations = new Float32Array(vertCount);
  const radii = new Float32Array(vertCount);
  const gridHeights = new Float32Array(vertCount);

  for (let iz = 0; iz < res; iz++) {
    const z = minCoord + iz * step;
    for (let ix = 0; ix < res; ix++) {
      const x = minCoord + ix * step;
      const idx = iz * res + ix;
      const r = Math.hypot(x, z);
      const rNorm = r / datumRadius;


      let taper = 1.0;
      let dtaperDr = 0.0;
      if (rNorm > 0.76) {
        const u = Math.max(0, Math.min(1, (rNorm - 0.76) / 0.24));
        taper = 1.0 - (u * u * (3.0 - 2.0 * u));
        dtaperDr = (-(6.0 * u * (1.0 - u)) / (0.24 * datumRadius));
      }

      const rimDrop = rNorm > 0.96 ? -Math.min(0.26, (rNorm - 0.96) * 2.8) : 0.0;

      const hScaled = rawH[idx] * normScale;
      const elev = Math.max(0.0, hScaled * taper) + rimDrop;
      const y = baseY + elev;

      const rx = r > 1e-5 ? x / r : 0;
      const rz = r > 1e-5 ? z / r : 0;
      const dEdx = rawDx[idx] * normScale * taper + hScaled * dtaperDr * rx;
      const dEdz = rawDz[idx] * normScale * taper + hScaled * dtaperDr * rz;
      const nLen = Math.hypot(-dEdx, 1.0, -dEdz) || 1.0;

      positions[idx * 3 + 0] = x;
      positions[idx * 3 + 1] = y;
      positions[idx * 3 + 2] = z;

      normals[idx * 3 + 0] = -dEdx / nLen;
      normals[idx * 3 + 1] = 1.0 / nLen;
      normals[idx * 3 + 2] = -dEdz / nLen;

      elevations[idx] = Math.max(0.0, elev);
      radii[idx] = rNorm;
      gridHeights[idx] = y;
    }
  }


  const idxList = [];
  for (let iz = 0; iz < res - 1; iz++) {
    for (let ix = 0; ix < res - 1; ix++) {
      const a = iz * res + ix;
      const b = a + 1;
      const c = a + res;
      const d = c + 1;
      if (Math.max(radii[a], radii[b], radii[c], radii[d]) > 1.035) continue;
      idxList.push(a, c, b, b, c, d);
    }
  }

  return {
    gridRes: res,
    radius: datumRadius,
    baseY,
    maxRelief,
    maxElevation: peakRaw > 1e-5 ? maxRelief : 0,
    vertexCount: vertCount,
    triangleCount: idxList.length / 3,
    positions,
    normals,
    elevations,
    radii,
    indices: new Uint16Array(idxList),
    gridHeights,
    step,
    minCoord,
    coverageIncomplete: Boolean(coverageIncomplete),
    sampleCount: linked.length,
    analyticalField: field,
  };
}

export function sampleTerrainElevation(terrain, x, z) {
  if (!terrain || !terrain.gridHeights || terrain.gridRes < 2) return 0;
  const fx = (x - terrain.minCoord) / terrain.step;
  const fz = (z - terrain.minCoord) / terrain.step;
  const maxI = terrain.gridRes - 1;
  const ix = Math.max(0, Math.min(maxI - 1, Math.floor(fx)));
  const iz = Math.max(0, Math.min(maxI - 1, Math.floor(fz)));
  const tx = Math.max(0, Math.min(1, fx - ix));
  const tz = Math.max(0, Math.min(1, fz - iz));
  const res = terrain.gridRes;
  const h00 = terrain.gridHeights[iz * res + ix];
  const h10 = terrain.gridHeights[iz * res + ix + 1];
  const h01 = terrain.gridHeights[(iz + 1) * res + ix];
  const h11 = terrain.gridHeights[(iz + 1) * res + ix + 1];
  const h0 = h00 * (1 - tx) + h10 * tx;
  const h1 = h01 * (1 - tx) + h11 * tx;
  return h0 * (1 - tz) + h1 * tz;
}





export function buildIntrinsicClusterMesh(memberNodes, regionMeta = {}, subdivisions = 3) {
  const { verts, faces } = createSubdividedIcosahedron(subdivisions);
  const cov = regionMeta.covAxes || {
    centroid: regionMeta.centroid || [0, 0, 0],
    axes: [[1, 0, 0], [0, 1, 0], [0, 0, 1]],
    radii: [regionMeta.radius || 0.6, regionMeta.radius || 0.6, regionMeta.radius || 0.6],
  };
  const cx = cov.centroid[0], cy = cov.centroid[1], cz = cov.centroid[2];
  const [a0, a1, a2] = cov.axes;
  const [r0, r1, r2] = cov.radii;
  const seed = hashSeedNum(String(regionMeta.id || 'cluster'));

  const pts = [];
  let sccCount = 0;
  for (const m of memberNodes || []) {
    if (!m || !m.pos) continue;
    const rx = m.pos[0] - cx, ry = m.pos[1] - cy, rz = m.pos[2] - cz;
    const bytes = Number(m.entity?.fields?.source_bytes || 0);
    const deg = Number(m.degree || 0);
    const mass = Math.log2(1 + bytes / 1024 + deg * 0.7);
    const pad = Math.max(0.14, Math.min(0.36, 0.14 + mass * 0.032));
    if (m.inTopologicalCycle && m.sccSize >= 2) sccCount++;
    pts.push({ p: [rx, ry, rz], len: Math.hypot(rx, ry, rz), pad, mass });
  }

  const isCycle = regionMeta.groupingBasis === 'scc_cycle_ring' || (pts.length >= 3 && sccCount / pts.length >= 0.5);
  const isSmallShard = pts.length <= 4;
  const aspectRatio = r0 / Math.max(0.18, r1);
  const isElongated = aspectRatio >= 1.55;
  const spread = isSmallShard ? 0.36 : (isElongated ? 0.44 : 0.52);
  const invTwoSigma2 = 1.0 / (2.0 * spread * spread);
  const baseMinR = Math.max(0.18, Math.min(r0, r1, r2) * (isSmallShard ? 0.42 : 0.34));

  const deformed = new Array(verts.length);
  for (let i = 0; i < verts.length; i++) {
    const d = verts[i];
    let rad = baseMinR;

    if (pts.length === 0) {
      rad = Math.max(0.28, r0 * 0.72);
    } else {

      let maxLobe = baseMinR;
      const lobes = new Float32Array(pts.length);
      for (let k = 0; k < pts.length; k++) {
        const pt = pts[k];
        const proj = pt.p[0] * d[0] + pt.p[1] * d[1] + pt.p[2] * d[2];
        const perpSq = Math.max(0, pt.len * pt.len - Math.max(0, proj) * Math.max(0, proj));
        const align = pt.len > 1e-4 ? (proj / pt.len) : 1.0;
        const reach = Math.max(0, proj) * Math.exp(-perpSq * invTwoSigma2)
          + pt.pad * (0.42 + 0.58 * Math.exp(-Math.max(0, 1.0 - align) * (isSmallShard ? 3.8 : 2.3)));
        lobes[k] = reach;
        if (reach > maxLobe) maxLobe = reach;
      }
      const beta = isSmallShard ? 7.5 : (isElongated ? 5.8 : 4.6);
      let sumExp = 0;
      for (let k = 0; k < pts.length; k++) {
        sumExp += Math.exp((lobes[k] - maxLobe) * beta);
      }
      rad = Math.max(baseMinR, maxLobe + Math.log(Math.max(1e-6, sumExp / Math.max(1, pts.length * 0.38))) / beta);


      const capR = Math.max(r0, r1, r2) * 1.18 + 0.16;
      if (rad > capR) rad = capR;
    }


    const dA0 = d[0] * a0[0] + d[1] * a0[1] + d[2] * a0[2];
    const dA1 = d[0] * a1[0] + d[1] * a1[1] + d[2] * a1[2];
    const dA2 = d[0] * a2[0] + d[1] * a2[1] + d[2] * a2[2];

    if (isCycle) {

      const polarPinch = 1.0 - 0.50 * (dA2 * dA2);
      const equatorCrest = 1.0 + 0.10 * (1.0 - dA2 * dA2);
      rad *= Math.max(0.32, polarPinch * equatorCrest);
    } else if (isSmallShard) {

      const facet = 1.0 - 0.09 * Math.abs(Math.sin(dA0 * 3.0 + seed)) - 0.07 * Math.abs(Math.cos(dA1 * 3.0 - seed));
      rad *= Math.max(0.68, facet);
    } else {

      const ridge = 0.048 * Math.sin(dA0 * 4.6 + seed) * Math.cos(dA1 * 3.7 - seed * 0.65)
        + 0.032 * Math.cos(dA2 * 5.2 + dA0 * 2.4 + seed * 0.3);
      rad *= (1.0 + ridge);
    }

    if (!Number.isFinite(rad) || rad < 0.08) rad = 0.12;
    deformed[i] = [d[0] * rad, d[1] * rad, d[2] * rad];
  }


  const positions = new Float32Array(verts.length * 3);
  const normals = new Float32Array(verts.length * 3);
  for (let i = 0; i < verts.length; i++) {
    positions[i * 3 + 0] = deformed[i][0];
    positions[i * 3 + 1] = deformed[i][1];
    positions[i * 3 + 2] = deformed[i][2];
  }

  const indices = new Uint16Array(faces.length * 3);
  for (let i = 0; i < faces.length; i++) {
    const [i0, i1, i2] = faces[i];
    indices[i * 3 + 0] = i0;
    indices[i * 3 + 1] = i1;
    indices[i * 3 + 2] = i2;

    const p0 = deformed[i0], p1 = deformed[i1], p2 = deformed[i2];
    const e1 = vec3Sub(p1, p0);
    const e2 = vec3Sub(p2, p0);
    const fn = vec3Cross(e1, e2);
    normals[i0 * 3 + 0] += fn[0]; normals[i0 * 3 + 1] += fn[1]; normals[i0 * 3 + 2] += fn[2];
    normals[i1 * 3 + 0] += fn[0]; normals[i1 * 3 + 1] += fn[1]; normals[i1 * 3 + 2] += fn[2];
    normals[i2 * 3 + 0] += fn[0]; normals[i2 * 3 + 1] += fn[1]; normals[i2 * 3 + 2] += fn[2];
  }

  for (let i = 0; i < verts.length; i++) {
    const nx = normals[i * 3 + 0], ny = normals[i * 3 + 1], nz = normals[i * 3 + 2];
    const l = Math.hypot(nx, ny, nz);
    if (l > 1e-7 && Number.isFinite(l)) {
      normals[i * 3 + 0] = nx / l;
      normals[i * 3 + 1] = ny / l;
      normals[i * 3 + 2] = nz / l;
    } else {
      normals[i * 3 + 0] = verts[i][0];
      normals[i * 3 + 1] = verts[i][1];
      normals[i * 3 + 2] = verts[i][2];
    }
  }

  return {
    positions,
    normals,
    indices,
    triangleCount: faces.length,
    shapeKind: isCycle ? 'annular_ring' : (isSmallShard ? 'crystal_shard' : (isElongated ? 'mineral_blade' : 'ridged_outcrop')),
  };
}


export function buildComponentDetail3DLayout(anchorPos, detailPayload, moduleScale = 0.10) {
  const filesOut = [];
  const symbolsOut = [];
  const fileEdgesOut = [];
  const symbolEdgesOut = [];
  if (!anchorPos || !detailPayload || !Array.isArray(detailPayload.files) || detailPayload.files.length === 0) {
    return { files: filesOut, symbols: symbolsOut, fileEdges: fileEdgesOut, symbolEdges: symbolEdgesOut };
  }

  const files = detailPayload.files.slice(0, 28);
  const n = files.length;
  const goldenAngle = Math.PI * (3 - Math.sqrt(5));
  const baseOrbit = Math.max(0.36, moduleScale * 4.2 + Math.sqrt(n) * 0.11);
  const filePosByPath = new Map();

  for (let i = 0; i < n; i++) {
    const f = files[i];
    const frac = n === 1 ? 0.5 : (i + 0.5) / n;
    const r = n === 1 ? 0.24 : baseOrbit * (0.48 + 0.52 * Math.sqrt(frac));
    const theta = i * goldenAngle + 0.35;
    const elev = Math.sin(i * 1.618) * 0.22 * baseOrbit;
    const pos = [
      anchorPos[0] + Math.cos(theta) * r,
      anchorPos[1] + elev,
      anchorPos[2] + Math.sin(theta) * r,
    ];
    const byteLog = Math.log2(1 + Math.max(64, Number(f.committed_bytes || 0)) / 256);
    const sx = Math.max(0.036, Math.min(0.088, 0.034 + byteLog * 0.008));
    const sy = Math.max(0.022, Math.min(0.078, 0.020 + byteLog * 0.009));
    const sz = sx * 0.78;
    filePosByPath.set(f.file_path, pos);
    filesOut.push({
      file: f,
      pos,
      scale: [sx, sy, sz],
      rotY: -theta,
    });


    const syms = Array.isArray(f.symbols) ? f.symbols.slice(0, 14) : [];
    const sn = syms.length;
    const symOrbit = Math.max(0.11, sx * 2.15 + Math.sqrt(sn) * 0.028);
    for (let j = 0; j < sn; j++) {
      const s = syms[j];
      const ang = (j / Math.max(1, sn)) * Math.PI * 2 + theta * 0.5;
      const syOff = ((j % 3) - 1) * 0.038;
      const sPos = [
        pos[0] + Math.cos(ang) * symOrbit,
        pos[1] + syOff,
        pos[2] + Math.sin(ang) * symOrbit,
      ];
      let poly = 'octahedron';
      if (s.kind === 'struct' || s.kind === 'class' || s.kind === 'enum') poly = 'hex_prism';
      else if (s.kind === 'interface' || s.kind === 'trait') poly = 'beveled_cube';
      else if (s.kind === 'heading') poly = 'chamfered_slate';
      else if (s.kind === 'const' || s.kind === 'type' || s.kind === 'mod') poly = 'tetrahedron';
      const isExported = s.visibility === 'public' || s.visibility === 'exported';
      const sScale = isExported ? 0.024 : 0.017;
      symbolsOut.push({
        symbol: s,
        file: f,
        pos: sPos,
        scale: [sScale, sScale, sScale],
        rotY: ang,
        polyhedron: poly,
        isExported,
      });
    }
  }

  const symPosById = new Map(symbolsOut.map((s) => [s.symbol.id, s.pos]));
  for (const fe of detailPayload.file_edges || []) {
    const a = filePosByPath.get(fe.from_file);
    const b = filePosByPath.get(fe.to_file);
    if (a && b) fileEdgesOut.push({ edge: fe, from: a, to: b });
  }
  for (const se of detailPayload.symbol_edges || []) {
    const a = symPosById.get(se.from_symbol_id);
    const b = symPosById.get(se.to_symbol_id);
    if (a && b) symbolEdgesOut.push({ edge: se, from: a, to: b });
  }

  return { files: filesOut, symbols: symbolsOut, fileEdges: fileEdgesOut, symbolEdges: symbolEdgesOut };
}


export function computeSnapshotMorphFrame(prevPlaced, nextPlaced, rawProgress, reducedMotion = false) {
  const t = reducedMotion ? 1.0 : Math.max(0, Math.min(1, Number(rawProgress) || 0));

  const ease = 1 - Math.pow(1 - t, 3);
  const nodes = new Map();
  const ghosts = [];

  for (const [cid, nextRec] of nextPlaced.entries()) {
    const prevRec = prevPlaced?.get(cid);
    const ck = String(nextRec.entity?.fields?.change_kind || 'unchanged');
    if (prevRec && ease < 0.999) {
      const pos = [
        prevRec.pos[0] + (nextRec.pos[0] - prevRec.pos[0]) * ease,
        prevRec.pos[1] + (nextRec.pos[1] - prevRec.pos[1]) * ease,
        prevRec.pos[2] + (nextRec.pos[2] - prevRec.pos[2]) * ease,
      ];
      const shimmer = ck === 'modified' ? Math.sin(t * Math.PI) : 0;
      nodes.set(cid, { pos, scaleFactor: 1.0, alphaFactor: 1.0, morphState: ck === 'modified' ? 'modified' : 'steady', shimmer });
    } else if (!prevRec && prevPlaced && prevPlaced.size > 0 && ease < 0.999) {

      nodes.set(cid, {
        pos: nextRec.pos,
        scaleFactor: 0.12 + 0.88 * ease,
        alphaFactor: 0.15 + 0.85 * ease,
        morphState: 'added',
        shimmer: Math.sin(t * Math.PI),
      });
    } else {
      nodes.set(cid, { pos: nextRec.pos, scaleFactor: 1.0, alphaFactor: 1.0, morphState: 'steady', shimmer: 0 });
    }
  }

  if (prevPlaced && ease < 0.999) {
    for (const [cid, prevRec] of prevPlaced.entries()) {
      if (!nextPlaced.has(cid)) {
        ghosts.push({
          rec: prevRec,
          pos: prevRec.pos,
          scaleFactor: Math.max(0.08, 1.0 - ease * 0.90),
          alphaFactor: Math.max(0, 1.0 - ease),
        });
      }
    }
  }

  return { progress: t, ease, complete: t >= 1.0, nonAuthoritative: true, nodes, ghosts };
}

export function buildAllAuthorityGeometries() {
  return {
    hex_prism: buildHexPrismGeometry(),
    beveled_cube: buildBeveledCubeGeometry(0.88, 0.88, 0.88, 0.24),
    chamfered_slate: buildChamferedSlateGeometry(),
    octahedron: buildOctahedronGeometry(),
    geodesic_icosphere: buildGeodesicIcosphereGeometry(1),
    tetrahedron: buildTetrahedronGeometry(),
    precision_sphere: buildPrecisionSphereGeometry(12, 18),
  };
}





function evalCubicBezier(p0, c1, c2, p1, t) {
  const u = 1 - t;
  const u2 = u * u, u3 = u2 * u;
  const t2 = t * t, t3 = t2 * t;
  return [
    u3 * p0[0] + 3 * u2 * t * c1[0] + 3 * u * t2 * c2[0] + t3 * p1[0],
    u3 * p0[1] + 3 * u2 * t * c1[1] + 3 * u * t2 * c2[1] + t3 * p1[1],
    u3 * p0[2] + 3 * u2 * t * c1[2] + 3 * u * t2 * c2[2] + t3 * p1[2],
  ];
}

function evalCubicBezierTangent(p0, c1, c2, p1, t) {
  const u = 1 - t;
  const dx = 3 * u * u * (c1[0] - p0[0]) + 6 * u * t * (c2[0] - c1[0]) + 3 * t * t * (p1[0] - c2[0]);
  const dy = 3 * u * u * (c1[1] - p0[1]) + 6 * u * t * (c2[1] - c1[1]) + 3 * t * t * (p1[1] - c2[1]);
  const dz = 3 * u * u * (c1[2] - p0[2]) + 6 * u * t * (c2[2] - c1[2]) + 3 * t * t * (p1[2] - c2[2]);
  return vec3Norm([dx, dy, dz]);
}

export function buildSweptBezierTubesMesh(edgeDefs, { tubeSegs = 12, radialSegs = 7 } = {}) {
  const positions = [], normals = [], colors = [], emissives = [], pickIds = [], strataInfo = [], indices = [];
  let vertexCursor = 0;

  function pushTubeCurve(p0, c1, c2, p1, radius, col, emis, pickId, fromS, toS, tStart, tEnd, segs, addArrow, taperWaist, taperDirection) {
    const pts = [];
    const tangents = [];
    for (let i = 0; i <= segs; i++) {
      const t = tStart + (tEnd - tStart) * (i / segs);
      pts.push({ p: evalCubicBezier(p0, c1, c2, p1, t), t });
      tangents.push(evalCubicBezierTangent(p0, c1, c2, p1, t));
    }
    const t0 = tangents[0];
    let normal = Math.abs(t0[1]) < 0.9 ? vec3Norm(vec3Cross(t0, [0, 1, 0])) : vec3Norm(vec3Cross(t0, [1, 0, 0]));
    let binormal = vec3Norm(vec3Cross(t0, normal));
    const ringBase = vertexCursor;

    for (let i = 0; i <= segs; i++) {
      const ti = tangents[i];
      if (i > 0) {
        const dotTN = vec3Dot(normal, ti);
        normal = vec3Norm(vec3Sub(normal, vec3Scale(ti, dotTN)));
        binormal = vec3Norm(vec3Cross(ti, normal));
      }
      const { p, t } = pts[i];
      const uMid = Math.abs(t - 0.5) * 2.0;
      let rad = radius;
      if (taperDirection) {

        const dirScale = 1.32 * (1.0 - t) + 0.52 * t;
        const waist = taperWaist ? (0.82 + 0.22 * Math.pow(uMid, 1.5)) : 1.0;
        rad = radius * dirScale * waist;
      } else if (taperWaist) {
        rad = radius * (0.62 + 0.54 * Math.pow(uMid, 1.7));
      }
      for (let j = 0; j <= radialSegs; j++) {
        const ang = (j / radialSegs) * Math.PI * 2;
        const ca = Math.cos(ang), sa = Math.sin(ang);
        const nx = normal[0] * ca + binormal[0] * sa;
        const ny = normal[1] * ca + binormal[1] * sa;
        const nz = normal[2] * ca + binormal[2] * sa;
        positions.push(p[0] + nx * rad, p[1] + ny * rad, p[2] + nz * rad);
        normals.push(nx, ny, nz);
        colors.push(col[0], col[1], col[2], col[3]);
        emissives.push(emis);
        pickIds.push(pickId);
        strataInfo.push(fromS, toS, t);
        vertexCursor++;
      }
    }

    const stride = radialSegs + 1;
    for (let i = 0; i < segs; i++) {
      for (let j = 0; j < radialSegs; j++) {
        const a = ringBase + i * stride + j;
        const b = a + stride;
        indices.push(a, a + 1, b);
        indices.push(b, a + 1, b + 1);
      }
    }

    if (addArrow) {
      const tArrow = 0.82;
      const tipPos = evalCubicBezier(p0, c1, c2, p1, Math.min(0.94, tArrow + 0.065));
      const baseCenter = evalCubicBezier(p0, c1, c2, p1, tArrow);
      const dir = evalCubicBezierTangent(p0, c1, c2, p1, tArrow);
      const aNorm = Math.abs(dir[1]) < 0.9 ? vec3Norm(vec3Cross(dir, [0, 1, 0])) : vec3Norm(vec3Cross(dir, [1, 0, 0]));
      const aBinorm = vec3Norm(vec3Cross(dir, aNorm));
      const coneR = radius * 1.55;
      const coneBase = vertexCursor;

      positions.push(tipPos[0], tipPos[1], tipPos[2]);
      normals.push(dir[0], dir[1], dir[2]);
      colors.push(col[0], col[1], col[2], Math.min(1, col[3] * 1.15));
      emissives.push(Math.min(1.0, emis + 0.18));
      pickIds.push(pickId);
      strataInfo.push(fromS, toS, tArrow + 0.04);
      vertexCursor++;

      for (let j = 0; j <= radialSegs; j++) {
        const ang = (j / radialSegs) * Math.PI * 2;
        const ca = Math.cos(ang), sa = Math.sin(ang);
        const rx = aNorm[0] * ca + aBinorm[0] * sa;
        const ry = aNorm[1] * ca + aBinorm[1] * sa;
        const rz = aNorm[2] * ca + aBinorm[2] * sa;
        const sn = vec3Norm([rx * 0.85 + dir[0] * 0.52, ry * 0.85 + dir[1] * 0.52, rz * 0.85 + dir[2] * 0.52]);
        positions.push(baseCenter[0] + rx * coneR, baseCenter[1] + ry * coneR, baseCenter[2] + rz * coneR);
        normals.push(sn[0], sn[1], sn[2]);
        colors.push(col[0], col[1], col[2], Math.min(1, col[3] * 1.1));
        emissives.push(Math.min(1.0, emis + 0.12));
        pickIds.push(pickId);
        strataInfo.push(fromS, toS, tArrow);
        vertexCursor++;
      }
      for (let j = 0; j < radialSegs; j++) {
        indices.push(coneBase, coneBase + 1 + j + 1, coneBase + 1 + j);
      }
    }
  }

  for (const ed of edgeDefs) {
    const { from, to, c1: explicitC1, c2: explicitC2, radius, color, emissive, pickId, fromStratum, toStratum, style, bowSign, addArrow, taperWaist, taperDirection } = ed;
    const diff = vec3Sub(to, from);
    const dist = vec3Len(diff);
    if (dist < 1e-4) continue;

    let c1 = explicitC1;
    let c2 = explicitC2;
    if (!c1 || !c2) {
      const mid = vec3Scale(vec3Add(from, to), 0.5);
      const radialDir = vec3Norm([mid[0], 0.25, mid[2]]);
      const bowAmt = Math.min(0.65, dist * 0.22) * (bowSign || 1);
      c1 = [
        from[0] + diff[0] * 0.28 + radialDir[0] * bowAmt * 0.65,
        from[1] + diff[1] * 0.24 + 0.12 * (bowSign || 1),
        from[2] + diff[2] * 0.28 + radialDir[2] * bowAmt * 0.65,
      ];
      c2 = [
        from[0] + diff[0] * 0.72 + radialDir[0] * bowAmt * 0.65,
        from[1] + diff[1] * 0.76 + 0.12 * (bowSign || 1),
        from[2] + diff[2] * 0.72 + radialDir[2] * bowAmt * 0.65,
      ];
    }

    const useDirTaper = taperDirection !== undefined ? Boolean(taperDirection) : true;
    const showArrow = addArrow !== undefined ? Boolean(addArrow) : false;
    if (style === 'double_rail') {
      const perp = vec3Norm(vec3Cross(diff, [0, 1, 0]));
      const off = vec3Scale(perp, radius * 1.45);
      pushTubeCurve(vec3Add(from, off), vec3Add(c1, off), vec3Add(c2, off), vec3Add(to, off), radius * 0.68, color, emissive, pickId, fromStratum ?? 1.5, toStratum ?? 1.5, 0.03, 0.97, tubeSegs, showArrow, taperWaist, useDirTaper);
      pushTubeCurve(vec3Sub(from, off), vec3Sub(c1, off), vec3Sub(c2, off), vec3Sub(to, off), radius * 0.68, color, emissive, pickId, fromStratum ?? 1.5, toStratum ?? 1.5, 0.03, 0.97, tubeSegs, false, taperWaist, useDirTaper);
    } else if (style === 'segmented') {
      const dashes = 4;
      for (let d = 0; d < dashes; d++) {
        const ts = 0.04 + (d / dashes) * 0.90;
        const te = Math.min(0.96, ts + (0.62 / dashes) * 0.90);
        pushTubeCurve(from, c1, c2, to, radius, color, emissive, pickId, fromStratum ?? 1.5, toStratum ?? 1.5, ts, te, Math.max(3, Math.floor(tubeSegs / 3)), showArrow && d === dashes - 1, false, useDirTaper);
      }
    } else {
      pushTubeCurve(from, c1, c2, to, radius, color, emissive, pickId, fromStratum ?? 1.5, toStratum ?? 1.5, 0.03, 0.97, tubeSegs, showArrow, taperWaist, useDirTaper);
    }
  }

  return {
    positions: new Float32Array(positions),
    normals: new Float32Array(normals),
    colors: new Float32Array(colors),
    emissives: new Float32Array(emissives),
    pickIds: new Float32Array(pickIds),
    strataInfo: new Float32Array(strataInfo),
    indices: new Uint32Array(indices),
    triangleCount: indices.length / 3,
  };
}





function hexToRgb01(hex) {
  const s = String(hex || '#7dd3fc').replace('#', '');
  if (s.length !== 6) return [0.49, 0.83, 0.99];
  return [
    parseInt(s.slice(0, 2), 16) / 255,
    parseInt(s.slice(2, 4), 16) / 255,
    parseInt(s.slice(4, 6), 16) / 255,
  ];
}

export function classifyProofPosture(entity) {
  const f = entity?.fields || {};
  const app = String(f.proof_applicability || '').toLowerCase();
  const st = String(entity?.epistemic_state || '').toLowerCase();
  const flags = Array.isArray(entity?.epistemic_flags) ? entity.epistemic_flags : [];

  if (entity?.in_cycle || flags.includes('contradictory') || flags.includes('mismatched_fence') || flags.includes('revoked') || st === 'failed' || st === 'denied' || st === 'contradictory') {
    return 'error';
  }
  if (app === 'currently_applicable' || app === 'current_verified' || st === 'verified') {
    return 'verified';
  }
  if (app === 'historical_only' || app === 'stale_candidate' || app === 'unverified' || st === 'stale' || st === 'expired' || st === 'claimed_unverified' || flags.includes('stale') || flags.includes('unverified')) {
    return 'stale';
  }
  return 'neutral';
}


export function authorityColorRgb(authority) {
  switch (authority) {
    case 'canonical_record':
    case 'authoritative_operational': return [0.788, 0.773, 0.737];
    case 'immutable_history': return [0.545, 0.576, 0.624];
    case 'artifact_ref': return [0.624, 0.651, 0.690];
    case 'authored_input': return [0.788, 0.643, 0.361];
    case 'assertion': return [0.718, 0.686, 0.612];
    case 'advisory_knowledge': return [0.478, 0.510, 0.557];
    case 'derived_cache': return [0.561, 0.592, 0.635];
    default: return [0.431, 0.459, 0.502];
  }
}

export function edgeStyleForBasis(basis, inCycle) {
  if (inCycle) {

    return { color: [0.769, 0.357, 0.357, 0.84], radius: 0.014, emissive: 0.28, style: 'solid' };
  }
  switch (basis) {
    case 'explicit_fk':
    case 'source_depends_on':
      return { color: [0.565, 0.651, 0.741, 0.66], radius: 0.012, emissive: 0.14, style: 'solid' };
    case 'validated_ref':
      return { color: [0.306, 0.659, 0.522, 0.72], radius: 0.011, emissive: 0.16, style: 'solid' };
    case 'witnessed_effect':
      return { color: [0.808, 0.780, 0.686, 0.86], radius: 0.012, emissive: 0.30, style: 'double_rail' };
    case 'recorded_assertion':
      return { color: [0.788, 0.643, 0.361, 0.70], radius: 0.010, emissive: 0.16, style: 'segmented' };
    case 'potential_consequence':
      return { color: [0.604, 0.584, 0.678, 0.38], radius: 0.008, emissive: 0.08, style: 'solid' };
    case 'inferred_ref':
    default:
      return { color: [0.553, 0.588, 0.643, 0.34], radius: 0.007, emissive: 0.05, style: 'filament' };
  }
}






export function buildSpecimen3DLayout(scene, degreeMap, markerMap, selectedId, maxFocalPerStratum = 24) {
  void degreeMap;
  void markerMap;
  void selectedId;
  void maxFocalPerStratum;

  const topology = computeTopologyLayout(scene);
  const placed = new Map();
  const list = [];

  for (const node of topology.nodes) {
    const e = node.entity;
    const st = STRATUM_LEVELS.find((s) => s.id === e.stratum) || STRATUM_LEVELS[2];
    const deg = node.degree;
    const isConnected = !node.isUnlinked;

    const scale = isConnected
      ? Math.max(0.044, Math.min(0.102, 0.046 + Math.log2(1 + deg) * 0.0135 + (e.key?.kind === 'source_component' ? 0.012 : 0)))
      : 0.025;
    const rotY = Math.atan2(node.pos[2], node.pos[0]);
    const rec = {
      entity: e,
      stratum: st,
      stratumIndex: st.index,
      pos: node.pos,
      scale,
      rotY,
      isFocal: isConnected,
      isUnlinked: node.isUnlinked,
      degree: deg,
      regionId: node.regionId,
      neighborhoodId: node.neighborhoodId,
      componentId: node.componentId,
      sccId: node.sccId,
      sccSize: node.sccSize,
      inTopologicalCycle: node.inTopologicalCycle,
      polyhedron: AUTHORITY_POLYHEDRON_MAP[e.authority] || 'precision_sphere',
      proofPosture: classifyProofPosture(e),
      baseColor: authorityColorRgb(e.authority),
    };
    placed.set(e.canonical_id, rec);
    list.push(rec);
  }

  return { placed, list, topology };
}




export function evaluateGaussianKDEField(samples, queryPoint, sigma = 0.68) {
  if (!Array.isArray(samples) || samples.length === 0 || !queryPoint) return 0;
  const invTwoSigSq = 1.0 / (2.0 * Math.max(0.08, sigma) * Math.max(0.08, sigma));
  let acc = 0;
  for (let i = 0; i < samples.length; i++) {
    const s = samples[i];
    const dx = queryPoint[0] - s.pos[0];
    const dy = queryPoint[1] - s.pos[1];
    const dz = queryPoint[2] - s.pos[2];
    const d2 = dx * dx + dy * dy + dz * dz;
    if (d2 > sigma * sigma * 9.0) continue;
    acc += (s.mass || 0) * Math.exp(-d2 * invTwoSigSq);
  }
  return acc;
}







export function computeFocalBlastRadius(edges, focusCanonicalId) {
  const upstreamProviders = new Set();
  const downstream1Hop = new Set();
  const downstream2Hop = new Set();
  const upstreamEdges = [];
  const downstream1Edges = [];
  const downstream2Edges = [];
  if (!focusCanonicalId || !Array.isArray(edges)) {
    return { upstreamProviders, downstream1Hop, downstream2Hop, upstreamEdges, downstream1Edges, downstream2Edges };
  }




  const dependentsOf = new Map();
  for (const ed of edges) {
    if (!ed || !ed.from_canonical_id || !ed.to_canonical_id) continue;
    if (ed.from_canonical_id === ed.to_canonical_id) continue;
    if (!dependentsOf.has(ed.to_canonical_id)) dependentsOf.set(ed.to_canonical_id, []);
    dependentsOf.get(ed.to_canonical_id).push(ed);
    if (ed.from_canonical_id === focusCanonicalId) {
      upstreamProviders.add(ed.to_canonical_id);
      upstreamEdges.push(ed);
    } else if (ed.to_canonical_id === focusCanonicalId) {
      downstream1Hop.add(ed.from_canonical_id);
      downstream1Edges.push(ed);
    }
  }


  const seen2Edge = new Set();
  for (const hop1 of downstream1Hop) {
    for (const ed of dependentsOf.get(hop1) || []) {
      const cand = ed.from_canonical_id;
      if (cand === focusCanonicalId || upstreamProviders.has(cand) || downstream1Hop.has(cand)) continue;
      downstream2Hop.add(cand);
      const ek = `${ed.from_canonical_id}->${ed.to_canonical_id}`;
      if (!seen2Edge.has(ek)) {
        seen2Edge.add(ek);
        downstream2Edges.push({ ...ed, potentialReachHop: 2 });
      }
    }
  }

  return {
    upstreamProviders,
    downstream1Hop,
    downstream2Hop,
    upstreamEdges,
    downstream1Edges,
    downstream2Edges,
  };
}


export function build3DVoxelLattice(scene, layoutList, measureId = 'entity_density') {
  const cells = new Map();
  const eventCounts = new Map();
  for (const ev of scene?.events || []) {
    if (ev.subject_id) eventCounts.set(ev.subject_id, (eventCounts.get(ev.subject_id) || 0) + 1);
  }

  const samples = [];
  const gridSize = 0.56;
  const sigma = 0.72;

  for (const rec of layoutList) {
    const srcBytes = Number(rec.entity?.fields?.source_bytes || 0);
    const evCount = eventCounts.get(rec.entity?.key?.id) || 0;
    const isVerified = rec.proofPosture === 'verified' ? 1 : 0;
    const isRisk = ((rec.inTopologicalCycle && rec.sccSize >= 2)
      || rec.proofPosture === 'stale'
      || rec.entity?.epistemic_flags?.includes('mismatched_fence')) ? 1 : 0;

    let mass = 1.0;
    if (measureId === 'committed_bytes') mass = Math.max(0.25, Math.log2(1 + srcBytes / 256));
    else if (measureId === 'event_activity') mass = evCount + 0.25;
    else if (measureId === 'proof_coverage') mass = isVerified;
    else if (measureId === 'epistemic_risk') mass = isRisk;
    samples.push({ pos: rec.pos, mass, rec });

    const gx = Math.round(rec.pos[0] / gridSize);
    const gy = Math.round(rec.pos[1] / gridSize);
    const gz = Math.round(rec.pos[2] / gridSize);
    const key = `${gx}:${gy}:${gz}`;
    let cell = cells.get(key);
    if (!cell) {
      cell = {
        key,
        gx, gy, gz,
        stratumIndex: rec.stratumIndex,
        stratum: rec.stratum,
        regionId: rec.regionId,
        isUnlinked: Boolean(rec.isUnlinked),
        pos: [gx * gridSize, gy * gridSize, gz * gridSize],
        members: [],
        verified: 0,
        risk: 0,
        events: 0,
        kdeDensity: 0,
      };
      cells.set(key, cell);
    }
    cell.members.push(rec.entity);
    if (isVerified) cell.verified++;
    if (isRisk) cell.risk++;
    cell.events += evCount;
  }



  const haloSeeds = Array.from(cells.values()).filter((c) => !c.isUnlinked).slice(0, 140);
  const offsets = [[1, 0, 0], [-1, 0, 0], [0, 1, 0], [0, -1, 0], [0, 0, 1], [0, 0, -1]];
  for (const seed of haloSeeds) {
    for (const [ox, oy, oz] of offsets) {
      const ngx = seed.gx + ox, ngy = seed.gy + oy, ngz = seed.gz + oz;
      const nKey = `${ngx}:${ngy}:${ngz}`;
      if (cells.has(nKey) || cells.size >= 420) continue;
      const nPos = [ngx * gridSize, ngy * gridSize, ngz * gridSize];
      const rho = evaluateGaussianKDEField(samples, nPos, sigma);
      if (rho >= 0.32) {
        cells.set(nKey, {
          key: nKey,
          gx: ngx, gy: ngy, gz: ngz,
          stratumIndex: seed.stratumIndex,
          stratum: seed.stratum,
          regionId: seed.regionId,
          isUnlinked: false,
          isHalo: true,
          pos: nPos,
          members: [],
          verified: seed.verified > 0 ? 1 : 0,
          risk: seed.risk > 0 ? 1 : 0,
          events: 0,
          kdeDensity: rho,
        });
      }
    }
  }

  let maxVal = 1e-6;
  const out = [];
  for (const cell of cells.values()) {
    const rho = cell.kdeDensity > 0 ? cell.kdeDensity : evaluateGaussianKDEField(samples, cell.pos, sigma);
    cell.kdeDensity = Math.round(rho * 10000) / 10000;
    let val = rho;
    if (measureId === 'proof_coverage' && cell.members.length > 0) {
      val = (cell.verified / cell.members.length) * 0.65 + Math.min(1, rho * 0.35);
    }
    cell.rawValue = val;
    if (val > maxVal) maxVal = val;
    out.push(cell);
  }

  for (const cell of out) {
    const norm = measureId === 'proof_coverage'
      ? Math.max(0.08, Math.min(1.0, cell.rawValue))
      : Math.max(0.10, Math.min(1.0, Math.log2(1 + cell.rawValue * 2.2) / Math.log2(1 + maxVal * 2.2)));
    cell.intensity = cell.isHalo ? norm * 0.62 : norm;
    if (measureId === 'proof_coverage') {
      cell.color = cell.verified > 0 ? [0.306, 0.659, 0.522] : [0.560, 0.635, 0.725];
    } else if (measureId === 'epistemic_risk') {
      cell.color = cell.risk > 0 ? [0.769, 0.357, 0.357] : [0.460, 0.540, 0.640];
    } else if (measureId === 'event_activity' || measureId === 'committed_bytes') {
      cell.color = [0.788, 0.643, 0.361];
    } else {
      cell.color = cell.isUnlinked ? [0.45, 0.51, 0.60] : [0.624, 0.651, 0.690];
    }
  }
  return out;
}


export function buildTopologyCrystallineVoxels(topology, layoutPlaced, regionPickIds) {
  const voxels = [];
  if (!topology || !topology.regions) return voxels;

  const pitch = 0.24;
  for (const reg of topology.regions) {
    if (reg.isUnlinked) continue;
    const regPick = regionPickIds.get(reg.id) || 0;
    const cellMap = new Map();

    for (const cid of reg.constituentIds) {
      const rec = layoutPlaced.get(cid);
      if (!rec) continue;
      const gx = Math.round(rec.pos[0] / pitch);
      const gy = Math.round(rec.pos[1] / pitch);
      const gz = Math.round(rec.pos[2] / pitch);
      const key = `${gx}:${gy}:${gz}`;
      let c = cellMap.get(key);
      if (!c) {
        c = { gx, gy, gz, count: 0, degreeSum: 0, verified: 0, stale: 0, severeCycle: 0 };
        cellMap.set(key, c);
      }
      c.count++;
      c.degreeSum += rec.degree || 0;
      if (rec.proofPosture === 'verified') c.verified++;
      if (rec.proofPosture === 'stale') c.stale++;
      if ((rec.inTopologicalCycle && rec.sccSize >= 2) || rec.entity.epistemic_flags?.includes('source_dependency_cycle') || rec.entity.epistemic_flags?.includes('mismatched_fence')) {
        c.severeCycle++;
      }
    }


    const baseEntries = Array.from(cellMap.values());
    for (const cell of baseEntries) {
      const mass = Math.log2(1 + cell.count + cell.degreeSum * 0.28);
      const tierCount = reg.isPrimaryCore ? Math.min(3, Math.max(1, Math.round(mass * 0.65))) : (mass > 1.8 ? 2 : 1);
      for (let tier = 0; tier < tierCount; tier++) {
        const yOff = tier * pitch * 0.92;
        const shrink = 1.0 - tier * 0.14;
        const baseW = pitch * (0.86 + Math.min(0.28, mass * 0.08)) * shrink;
        const baseH = pitch * (0.78 + Math.min(0.65, mass * 0.18)) * shrink;

        let col = reg.isPrimaryCore
          ? [0.68, 0.76, 0.86]
          : [0.58, 0.65, 0.74];
        let emis = reg.isPrimaryCore ? 0.14 + tier * 0.06 : 0.09;
        if (cell.severeCycle > 0) {
          col = [0.85, 0.36, 0.46];
          emis = 0.28;
        } else if (cell.verified > 0) {
          col = [0.32, 0.78, 0.62];
          emis = 0.24;
        } else if (cell.stale > 0 && reg.isPrimaryCore) {
          col = [0.82, 0.67, 0.38];
          emis = 0.16;
        }

        voxels.push({
          pos: [cell.gx * pitch, cell.gy * pitch + yOff, cell.gz * pitch],
          scale: [baseW, baseH, baseW],
          rotY: 0,
          color: [col[0], col[1], col[2], reg.isPrimaryCore ? 0.46 : 0.34],
          emissive: emis,
          stratumIndex: 1.5,
          selected: false,
          pickId: regPick,
          regionId: reg.id,
        });
      }
    }
  }
  return voxels;
}


export function build3DDecomposeChambers(scene, layoutList, decomposePath = []) {
  const chambers = [];
  const entityPlacements = new Map();

  if (decomposePath.length === 0) {
    const positions = [
      [-2.15, -1.25, 1.35],
      [2.15, -0.45, 1.35],
      [-2.15, 0.45, -1.35],
      [2.15, 1.25, -1.35],
    ];
    for (const st of STRATUM_LEVELS) {
      const members = layoutList.filter((r) => r.stratum.id === st.id);
      const center = positions[st.index];
      const w = 2.65, h = 1.45, d = 2.15;
      chambers.push({
        id: `chamber:${st.id}`,
        drillPath: [st.id],
        title: `${st.code} ${st.title}`,
        subtitle: `${members.length} records`,
        stratumIndex: st.index,
        center,
        size: [w, h, d],
        color: st.color,
        members,
      });
      const shown = members.slice(0, 18);
      const cols = Math.max(2, Math.ceil(Math.sqrt(shown.length)));
      shown.forEach((rec, idx) => {
        const col = idx % cols;
        const row = Math.floor(idx / cols);
        const rows = Math.max(1, Math.ceil(shown.length / cols));
        const fx = cols <= 1 ? 0 : (col / (cols - 1) - 0.5) * (w * 0.72);
        const fz = rows <= 1 ? 0 : (row / (rows - 1) - 0.5) * (d * 0.68);
        const fy = ((idx % 3) - 1) * (h * 0.22);
        entityPlacements.set(rec.entity.canonical_id, {
          ...rec,
          pos: [center[0] + fx, center[1] + fy, center[2] + fz],
          scale: Math.min(0.11, rec.scale * 1.1),
          isFocal: true,
        });
      });
    }
  } else {
    const stratumId = decomposePath[0];
    const kindFilter = decomposePath[1] || null;
    const st = STRATUM_LEVELS.find((s) => s.id === stratumId) || STRATUM_LEVELS[0];
    const members = layoutList.filter((r) => r.stratum.id === st.id && (!kindFilter || r.entity.key?.kind === kindFilter));
    const byKind = new Map();
    for (const m of members) {
      const k = m.entity.key?.kind || 'other';
      if (!byKind.has(k)) byKind.set(k, []);
      byKind.get(k).push(m);
    }
    const groups = Array.from(byKind.entries()).sort((a, b) => b[1].length - a[1].length);
    const cols = Math.max(1, Math.ceil(Math.sqrt(groups.length)));
    const rows = Math.max(1, Math.ceil(groups.length / cols));
    groups.forEach(([kind, list], gIdx) => {
      const gx = gIdx % cols, gz = Math.floor(gIdx / cols);
      const cx = (gx - (cols - 1) / 2) * 2.8, cz = (gz - (rows - 1) / 2) * 2.4, cy = 0;
      const w = kindFilter ? 4.4 : 2.35, h = kindFilter ? 2.2 : 1.35, d = kindFilter ? 3.4 : 1.95;
      chambers.push({
        id: `chamber:${st.id}:${kind}`,
        drillPath: [st.id, kind],
        title: kind,
        subtitle: `${list.length} in ${st.title}`,
        stratumIndex: st.index,
        center: [cx, cy, cz],
        size: [w, h, d],
        color: st.color,
        members: list,
      });
      const shown = list.slice(0, kindFilter ? 48 : 14);
      const ic = Math.max(2, Math.ceil(Math.sqrt(shown.length)));
      const ir = Math.max(1, Math.ceil(shown.length / ic));
      shown.forEach((rec, idx) => {
        const c = idx % ic, r = Math.floor(idx / ic);
        const fx = ic <= 1 ? 0 : (c / (ic - 1) - 0.5) * (w * 0.72);
        const fz = ir <= 1 ? 0 : (r / (ir - 1) - 0.5) * (d * 0.68);
        const fy = ((idx % 3) - 1) * (h * 0.22);
        entityPlacements.set(rec.entity.canonical_id, {
          ...rec,
          pos: [cx + fx, cy + fy, cz + fz],
          scale: Math.min(0.12, rec.scale * 1.15),
          isFocal: true,
        });
      });
    });
  }
  return { chambers, entityPlacements };
}






const SHADOW_DEPTH_FRAG = `#version 300 es
precision highp float;
void main() {

}
`;

const SHADOW_INST_VERT = `#version 300 es
precision highp float;

layout(location = 0) in vec3 aPosition;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in vec3 aInstPos;
layout(location = 3) in vec3 aInstScale;
layout(location = 4) in float aInstRotY;
layout(location = 5) in vec4 aInstColor;
layout(location = 6) in vec4 aInstMeta;

uniform mat4 uLightVP;
uniform float uExplode;
uniform float uTime;
uniform float uReducedMotion;

void main() {
  float rot = aInstRotY + (uReducedMotion > 0.5 ? 0.0 : uTime * 0.045 * (aInstMeta.z > 0.5 ? 2.2 : 0.25));
  float c = cos(rot);
  float s = sin(rot);
  vec3 scaled = aPosition * aInstScale;
  vec3 rotated = vec3(scaled.x * c - scaled.z * s, scaled.y, scaled.x * s + scaled.z * c);
  float sIdx = aInstMeta.y;
  float dy = (sIdx - 1.5) * 0.56 * uExplode;
  float radBoost = 1.0 + 0.14 * uExplode;
  vec3 worldPos = vec3(aInstPos.x * radBoost, aInstPos.y + dy, aInstPos.z * radBoost) + rotated;
  gl_Position = uLightVP * vec4(worldPos, 1.0);
}
`;

const SHADOW_TUBE_VERT = `#version 300 es
precision highp float;

layout(location = 0) in vec3 aPosition;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in vec4 aColor;
layout(location = 3) in float aEmissive;
layout(location = 4) in float aPickId;
layout(location = 5) in vec3 aStrataInfo;

uniform mat4 uLightVP;
uniform float uExplode;

void main() {
  float sInterp = mix(aStrataInfo.x, aStrataInfo.y, aStrataInfo.z);
  float dy = (sInterp - 1.5) * 0.56 * uExplode;
  float radBoost = 1.0 + 0.14 * uExplode;
  vec3 worldPos = vec3(aPosition.x * radBoost, aPosition.y + dy, aPosition.z * radBoost);
  gl_Position = uLightVP * vec4(worldPos, 1.0);
}
`;

const SHADOW_TERRAIN_VERT = `#version 300 es
precision highp float;

layout(location = 0) in vec3 aPosition;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in float aElevation;
layout(location = 3) in float aRadiusNorm;

uniform mat4 uLightVP;

void main() {
  gl_Position = uLightVP * vec4(aPosition, 1.0);
}
`;

const TERRAIN_VERT = `#version 300 es
precision highp float;

layout(location = 0) in vec3 aPosition;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in float aElevation;
layout(location = 3) in float aRadiusNorm;

uniform mat4 uViewProj;
uniform mat4 uLightVP;
uniform vec4 uClipPlane;

out vec3 vWorldPos;
out vec3 vNormal;
out float vElevation;
out float vRadiusNorm;
out float vClipDist;
out vec4 vLightClipPos;

void main() {
  vec3 N = normalize(aNormal);
  vWorldPos = aPosition;
  vNormal = N;
  vElevation = aElevation;
  vRadiusNorm = aRadiusNorm;
  vClipDist = dot(aPosition, uClipPlane.xyz) + uClipPlane.w;
  vLightClipPos = uLightVP * vec4(aPosition + N * 0.014, 1.0);
  gl_Position = uViewProj * vec4(aPosition, 1.0);
}
`;

const TERRAIN_FRAG = `#version 300 es
precision highp float;

in vec3 vWorldPos;
in vec3 vNormal;
in float vElevation;
in float vRadiusNorm;
in float vClipDist;
in vec4 vLightClipPos;

uniform vec3 uCamPos;
uniform float uClipEnabled;
uniform float uLightTheme;
uniform vec3 uFogColor;
uniform float uFogDensity;
uniform vec3 uTerrainLow;
uniform vec3 uTerrainHigh;
uniform float uMaxElevation;
uniform float uDatumRadius;
uniform float uIncompleteCoverage;
uniform float uShadowEnabled;
uniform vec2 uShadowTexel;
uniform sampler2D uShadowMap;
uniform vec4 uFocusSpot;
uniform float uGovernanceTint;
uniform float uAnalyticalMode;
uniform float uWendlandEnabled;
uniform float uWendlandSigma;
uniform int uWendlandCount;
uniform vec4 uWendlandKernels[16];

out vec4 fragColor;

const float PI = 3.14159265359;

vec3 srgbToLinear(vec3 c) {
  return pow(max(c, vec3(0.0)), vec3(2.2));
}

vec3 linearToSrgb(vec3 c) {
  return pow(max(c, vec3(0.0)), vec3(1.0 / 2.2));
}

vec3 acesFilmic(vec3 x) {
  return clamp((x * (2.51 * x + 0.03)) / (x * (2.43 * x + 0.59) + 0.14), 0.0, 1.0);
}

float distributionGGX(float NdotH, float rough) {
  float a = rough * rough;
  float a2 = a * a;
  float denom = NdotH * NdotH * (a2 - 1.0) + 1.0;
  return a2 / max(PI * denom * denom, 1e-5);
}

float geometrySchlickGGX(float NdotX, float rough) {
  float r = rough + 1.0;
  float k = (r * r) / 8.0;
  return NdotX / max(NdotX * (1.0 - k) + k, 1e-5);
}

float geometrySmith(float NdotV, float NdotL, float rough) {
  return geometrySchlickGGX(NdotV, rough) * geometrySchlickGGX(NdotL, rough);
}

vec3 fresnelSchlick(float cosTheta, vec3 F0) {
  return F0 + (1.0 - F0) * pow(clamp(1.0 - cosTheta, 0.0, 1.0), 5.0);
}

float sampleShadowPCF(vec4 lightClip, float NdotL) {
  if (uShadowEnabled < 0.5) return 1.0;
  vec3 proj = lightClip.xyz / max(lightClip.w, 1e-5);
  proj = proj * 0.5 + 0.5;
  if (proj.x <= 0.002 || proj.x >= 0.998 || proj.y <= 0.002 || proj.y >= 0.998 || proj.z >= 1.0) {
    return 1.0;
  }
  float bias = max(0.0022 * (1.0 - NdotL), 0.0006);
  float lit = 0.0;
  for (int x = -1; x <= 1; x++) {
    for (int y = -1; y <= 1; y++) {
      vec2 uv = proj.xy + vec2(float(x), float(y)) * uShadowTexel * 1.35;
      float d = texture(uShadowMap, uv).r;
      lit += (proj.z - bias <= d) ? 1.0 : 0.0;
    }
  }
  return lit / 9.0;
}

void main() {
  if (uClipEnabled > 0.5 && vClipDist < 0.0) discard;
  if (vRadiusNorm > 1.015) discard;

  vec3 N = normalize(vNormal);
  vec3 V = normalize(uCamPos - vWorldPos);
  vec3 Lkey = normalize(vec3(0.62, 0.68, 0.42));
  vec3 Lrim = normalize(vec3(-0.70, 0.42, -0.58));
  vec3 Lfill = normalize(vec3(-0.22, 0.34, 0.78));

  float hNorm = clamp(vElevation / max(0.25, uMaxElevation), 0.0, 1.0);
  float slope = clamp(1.0 - N.y, 0.0, 1.0);


  vec3 albedoSrgb = mix(uTerrainLow, uTerrainHigh, pow(hNorm, 0.78));
  if (uAnalyticalMode > 0.5 && uAnalyticalMode < 1.5) {

    vec3 peakCol = uLightTheme > 0.5 ? vec3(0.74, 0.50, 0.14) : vec3(0.86, 0.64, 0.28);
    albedoSrgb = mix(albedoSrgb, peakCol, smoothstep(0.32, 0.96, hNorm) * 0.62);
  } else if (uAnalyticalMode >= 1.5 && uAnalyticalMode < 2.5) {

    vec3 stableCol = uLightTheme > 0.5 ? vec3(0.56, 0.68, 0.80) : vec3(0.12, 0.22, 0.36);
    vec3 unstableCol = uLightTheme > 0.5 ? vec3(0.78, 0.32, 0.24) : vec3(0.78, 0.28, 0.22);
    albedoSrgb = mix(albedoSrgb, mix(stableCol, unstableCol, smoothstep(0.24, 0.88, hNorm)), 0.44);
  } else if (uAnalyticalMode >= 2.5 && uAnalyticalMode < 3.5) {

    vec3 unprovenWash = uLightTheme > 0.5 ? vec3(0.78, 0.58, 0.26) : vec3(0.52, 0.36, 0.16);
    albedoSrgb = mix(albedoSrgb, unprovenWash, smoothstep(0.42, 0.94, hNorm) * 0.48);
    float hatchCoord = (vWorldPos.x + vWorldPos.z) * 5.0;
    float hatchLine = 1.0 - smoothstep(0.0, max(fwidth(hatchCoord) * 1.3, 0.04), abs(fract(hatchCoord - 0.5) - 0.5));
    float lowMask = (1.0 - smoothstep(0.04, 0.26, hNorm)) * smoothstep(0.95, 0.72, vRadiusNorm);
    vec3 hatchCol = uLightTheme > 0.5 ? vec3(0.42, 0.46, 0.52) : vec3(0.30, 0.35, 0.42);
    albedoSrgb = mix(albedoSrgb, hatchCol, hatchLine * lowMask * 0.36);
  } else if (uAnalyticalMode >= 3.5) {

    vec3 baseWash = uLightTheme > 0.5 ? vec3(0.87, 0.85, 0.80) : vec3(0.09, 0.11, 0.14);
    albedoSrgb = mix(albedoSrgb, baseWash, 0.22);
  }
  if (uGovernanceTint > 0.5) {
    vec3 bronzeWash = uLightTheme > 0.5 ? vec3(0.86, 0.81, 0.71) : vec3(0.14, 0.12, 0.09);
    albedoSrgb = mix(albedoSrgb, bronzeWash, 0.28 + 0.16 * hNorm);
  }

  albedoSrgb *= (1.0 - slope * (uLightTheme > 0.5 ? 0.12 : 0.22));


  float contourMask = smoothstep(0.015, 0.065, vElevation) * smoothstep(0.99, 0.88, vRadiusNorm);


  if (uWendlandEnabled > 0.5 && uWendlandCount > 0) {
    float sigma = max(0.35, uWendlandSigma);
    float wSum = 0.0;
    float cliffW = 0.0;
    float trapW = 0.0;
    float levW = 0.0;
    for (int i = 0; i < 16; i++) {
      if (i >= uWendlandCount) break;
      vec4 k = uWendlandKernels[i];
      float d = length(vWorldPos.xz - k.xy);
      float q = d / sigma;
      if (q < 1.0) {
        float u = 1.0 - q;
        float u2 = u * u;
        float contrib = k.z * (u2 * u2 * (4.0 * q + 1.0));
        wSum += contrib;
        if (k.w > 3.5) {
          cliffW += contrib;
        } else if (k.w > 2.5) {
          trapW += contrib;
        } else if (k.w > 1.5) {
          levW += contrib;
        }
      }
    }
    float wMask = smoothstep(0.015, 0.08, wSum) * smoothstep(0.985, 0.88, vRadiusNorm);
    float wCoord = wSum * 6.0;
    float wFw = max(fwidth(wCoord), 0.018);
    float wLine = (1.0 - smoothstep(0.0, wFw * 1.35, abs(fract(wCoord - 0.5) - 0.5))) * wMask;
    float wMajor = (1.0 - smoothstep(0.0, max(fwidth(wSum * 2.0), 0.014) * 1.6, abs(fract(wSum * 2.0 - 0.5) - 0.5))) * wMask;
    vec3 wMinorCol = uLightTheme > 0.5 ? vec3(0.24, 0.42, 0.56) : vec3(0.46, 0.70, 0.84);
    vec3 wMajorCol = uLightTheme > 0.5 ? vec3(0.66, 0.44, 0.14) : vec3(0.86, 0.68, 0.36);
    if (uAnalyticalMode >= 3.5) {
      float classSum = cliffW + trapW + levW;
      float hasClass = smoothstep(0.01, 0.06, classSum);
      vec3 cliffCol = uLightTheme > 0.5 ? vec3(0.71, 0.27, 0.21) : vec3(0.84, 0.39, 0.31);
      vec3 trapCol = uLightTheme > 0.5 ? vec3(0.76, 0.45, 0.12) : vec3(0.89, 0.60, 0.22);
      vec3 levCol = uLightTheme > 0.5 ? vec3(0.16, 0.52, 0.41) : vec3(0.27, 0.72, 0.58);
      vec3 sensTint = (cliffCol * cliffW + trapCol * trapW + levCol * levW) / max(classSum, 1e-4);
      wMinorCol = mix(wMinorCol, sensTint, hasClass * 0.84);
      wMajorCol = mix(wMajorCol, sensTint, hasClass * 0.92);
      albedoSrgb = mix(albedoSrgb, sensTint, clamp(wSum * 0.22 * hasClass, 0.0, 0.34));
    }
    albedoSrgb = mix(albedoSrgb, wMinorCol, clamp(wLine * 0.52 + wMask * 0.10, 0.0, 0.62));
    albedoSrgb = mix(albedoSrgb, wMajorCol, wMajor * 0.72);
  }
  float minorCoord = vElevation / 0.10;
  float minorFw = max(fwidth(minorCoord), 0.012);
  float minorDist = abs(fract(minorCoord - 0.5) - 0.5);
  float minorLine = (1.0 - smoothstep(0.0, minorFw * 1.15, minorDist)) * contourMask;

  float majorCoord = vElevation / 0.40;
  float majorFw = max(fwidth(majorCoord), 0.010);
  float majorDist = abs(fract(majorCoord - 0.5) - 0.5);
  float majorLine = (1.0 - smoothstep(0.0, majorFw * 1.40, majorDist)) * contourMask;

  vec3 minorCol = uLightTheme > 0.5 ? vec3(0.52, 0.48, 0.40) : vec3(0.32, 0.37, 0.46);
  vec3 majorCol = uLightTheme > 0.5 ? vec3(0.36, 0.26, 0.12) : vec3(0.76, 0.62, 0.36);
  albedoSrgb = mix(albedoSrgb, minorCol, minorLine * (uLightTheme > 0.5 ? 0.42 : 0.28));
  albedoSrgb = mix(albedoSrgb, majorCol, majorLine * (uLightTheme > 0.5 ? 0.72 : 0.62));


  float rFw = max(fwidth(vRadiusNorm), 0.0025);
  float ring1 = 1.0 - smoothstep(0.0, rFw * 1.5, abs(vRadiusNorm - 0.36));
  float ring2 = 1.0 - smoothstep(0.0, rFw * 1.5, abs(vRadiusNorm - 0.64));
  float ring3 = 1.0 - smoothstep(0.0, rFw * 1.7, abs(vRadiusNorm - 0.84));
  float bezel = 1.0 - smoothstep(0.0, rFw * 2.2, abs(vRadiusNorm - 0.968));

  float ang = atan(vWorldPos.z, vWorldPos.x);
  float tickPeriod = ang * (24.0 / (2.0 * PI));
  float tickLine = 1.0 - smoothstep(0.0, max(fwidth(tickPeriod) * 1.4, 0.03), abs(fract(tickPeriod - 0.5) - 0.5));
  float outerTickBand = smoothstep(0.915, 0.928, vRadiusNorm) * smoothstep(0.975, 0.962, vRadiusNorm);

  float cardinalX = 1.0 - smoothstep(0.0, max(fwidth(vWorldPos.x) * 1.6, 0.012), abs(vWorldPos.x));
  float cardinalZ = 1.0 - smoothstep(0.0, max(fwidth(vWorldPos.z) * 1.6, 0.012), abs(vWorldPos.z));
  float cardinalBand = smoothstep(0.74, 0.78, vRadiusNorm) * smoothstep(0.975, 0.955, vRadiusNorm);
  float datumEtch = clamp((ring1 + ring2) * 0.14 + ring3 * 0.20 + bezel * 0.38 + tickLine * outerTickBand * 0.26 + max(cardinalX, cardinalZ) * cardinalBand * 0.22, 0.0, 0.55);

  vec3 datumCol = uLightTheme > 0.5 ? vec3(0.38, 0.29, 0.16) : vec3(0.72, 0.59, 0.35);
  albedoSrgb = mix(albedoSrgb, datumCol, datumEtch);


  if (uIncompleteCoverage > 0.5 && vRadiusNorm > 0.78) {
    float fringe = smoothstep(0.78, 0.84, vRadiusNorm) * smoothstep(0.985, 0.95, vRadiusNorm);
    float hatchCoord = (vWorldPos.x + vWorldPos.z) * 3.2;
    float hatch = 1.0 - smoothstep(0.0, max(fwidth(hatchCoord) * 1.5, 0.04), abs(fract(hatchCoord) - 0.5) - 0.06);
    vec3 hatchCol = uLightTheme > 0.5 ? vec3(0.68, 0.44, 0.18) : vec3(0.76, 0.54, 0.24);
    albedoSrgb = mix(albedoSrgb, hatchCol, fringe * hatch * 0.34);
  }


  if (uFocusSpot.w > 0.5) {
    float fDist = length(vWorldPos.xz - uFocusSpot.xz);
    float glow = exp(-fDist * fDist * 1.35);
    vec3 warmBrass = uLightTheme > 0.5 ? vec3(0.76, 0.56, 0.24) : vec3(0.84, 0.66, 0.34);
    albedoSrgb = mix(albedoSrgb, warmBrass, glow * 0.22);
  }


  vec3 albedo = srgbToLinear(albedoSrgb);
  float metallic = 0.08 + majorLine * 0.24 + bezel * 0.32;
  float roughness = clamp(0.74 - majorLine * 0.20 - bezel * 0.25, 0.22, 0.90);
  vec3 F0 = mix(vec3(0.04), albedo, metallic);

  float NdotV = max(dot(N, V), 0.001);
  float NdotL = max(dot(N, Lkey), 0.0);
  float shadow = sampleShadowPCF(vLightClipPos, NdotL);
  float shadowFactor = mix(uLightTheme > 0.5 ? 0.32 : 0.14, 1.0, shadow);

  vec3 Lo = vec3(0.0);

  {
    vec3 H = normalize(V + Lkey);
    float NdotH = max(dot(N, H), 0.0);
    float HdotV = max(dot(H, V), 0.0);
    float D = distributionGGX(NdotH, roughness);
    float G = geometrySmith(NdotV, NdotL, roughness);
    vec3 F = fresnelSchlick(HdotV, F0);
    vec3 kD = (vec3(1.0) - F) * (1.0 - metallic);
    vec3 spec = (D * G * F) / max(4.0 * NdotV * NdotL, 1e-4);
    vec3 radiance = uLightTheme > 0.5 ? vec3(2.55, 2.48, 2.36) : vec3(2.75, 2.66, 2.52);
    Lo += (kD * albedo / PI + spec) * radiance * NdotL * shadowFactor;
  }

  {
    float NdotLr = max(dot(N, Lrim), 0.0);
    vec3 H = normalize(V + Lrim);
    float D = distributionGGX(max(dot(N, H), 0.0), roughness);
    float G = geometrySmith(NdotV, NdotLr, roughness);
    vec3 F = fresnelSchlick(max(dot(H, V), 0.0), F0);
    vec3 kD = (vec3(1.0) - F) * (1.0 - metallic);
    vec3 spec = (D * G * F) / max(4.0 * NdotV * NdotLr, 1e-4);
    vec3 radiance = uLightTheme > 0.5 ? vec3(0.62, 0.66, 0.72) : vec3(0.74, 0.84, 0.98);
    Lo += (kD * albedo / PI + spec) * radiance * NdotLr;
  }

  {
    float NdotLf = max(dot(N, Lfill), 0.0);
    vec3 radiance = uLightTheme > 0.5 ? vec3(0.42, 0.40, 0.37) : vec3(0.32, 0.30, 0.28);
    Lo += (albedo / PI) * (1.0 - metallic) * radiance * NdotLf;
  }


  vec3 skyIbl = uLightTheme > 0.5 ? vec3(0.86, 0.84, 0.79) : vec3(0.14, 0.17, 0.22);
  vec3 gndIbl = uLightTheme > 0.5 ? vec3(0.52, 0.50, 0.46) : vec3(0.04, 0.05, 0.06);
  vec3 ambient = albedo * mix(gndIbl, skyIbl, N.y * 0.5 + 0.5) * (uLightTheme > 0.5 ? 0.56 : 0.72);

  ambient *= (0.78 + 0.22 * hNorm) * mix(0.68, 1.0, shadow);

  vec3 hdr = ambient + Lo;
  vec3 mapped = linearToSrgb(acesFilmic(hdr));


  if (uClipEnabled > 0.5) {
    float cutBand = 1.0 - smoothstep(0.0, 0.065, abs(vClipDist));
    mapped = mix(mapped, uLightTheme > 0.5 ? vec3(0.62, 0.42, 0.12) : vec3(0.84, 0.70, 0.42), cutBand * 0.92);
  }


  float camDist = length(uCamPos - vWorldPos);
  float fogAmt = 1.0 - exp(-max(0.0, camDist - 11.5) * uFogDensity);
  mapped = mix(mapped, uFogColor, clamp(fogAmt, 0.0, 0.48));

  float edgeFade = smoothstep(1.015, 0.985, vRadiusNorm);
  fragColor = vec4(mapped, edgeFade);
}
`;

const BG_VERT = `#version 300 es
precision highp float;
const vec2 POS[3] = vec2[3](vec2(-1.0, -1.0), vec2(3.0, -1.0), vec2(-1.0, 3.0));
out vec2 vUv;
void main() {
  vec2 p = POS[gl_VertexID];
  vUv = p * 0.5 + 0.5;
  gl_Position = vec4(p, 0.9999, 1.0);
}
`;

const BG_FRAG = `#version 300 es
precision highp float;
in vec2 vUv;
uniform vec3 uBgCenter;
uniform vec3 uBgEdge;
uniform vec3 uBgGlow;
uniform float uLightTheme;
out vec4 fragColor;
void main() {
  vec2 d = vUv - vec2(0.50, 0.46);
  d.x *= 1.18;
  float r = length(d);
  vec3 col = mix(uBgCenter, uBgEdge, smoothstep(0.0, 0.95, r));
  vec2 topD = vUv - vec2(0.55, 0.78);
  float softbox = exp(-dot(topD, topD) * 3.8);
  col += uBgGlow * softbox * (uLightTheme > 0.5 ? 0.04 : 0.065);
  float grain = fract(sin(dot(gl_FragCoord.xy, vec2(12.9898, 78.233))) * 43758.5453) - 0.5;
  col += grain * (1.0 / 255.0);
  fragColor = vec4(col, 1.0);
}
`;


const INSTANCED_LIT_VERT = `#version 300 es
precision highp float;

layout(location = 0) in vec3 aPosition;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in vec3 aInstPos;
layout(location = 3) in vec3 aInstScale;
layout(location = 4) in float aInstRotY;
layout(location = 5) in vec4 aInstColor;
layout(location = 6) in vec4 aInstMeta;

uniform mat4 uViewProj;
uniform mat4 uLightVP;
uniform float uExplode;
uniform vec4 uClipPlane;
uniform float uTime;
uniform float uReducedMotion;

out vec3 vWorldPos;
out vec3 vNormal;
out vec4 vColor;
out float vEmissive;
out float vSelected;
out float vClipDist;
out vec4 vLightClipPos;

void main() {
  float rot = aInstRotY + (uReducedMotion > 0.5 ? 0.0 : uTime * 0.045 * (aInstMeta.z > 0.5 ? 2.2 : 0.25));
  float c = cos(rot);
  float s = sin(rot);
  vec3 scaled = aPosition * aInstScale;
  vec3 rotated = vec3(scaled.x * c - scaled.z * s, scaled.y, scaled.x * s + scaled.z * c);
  vec3 rNorm = normalize(vec3(aNormal.x * c - aNormal.z * s, aNormal.y, aNormal.x * s + aNormal.z * c));

  float sIdx = aInstMeta.y;
  float dy = (sIdx - 1.5) * 0.56 * uExplode;
  float radBoost = 1.0 + 0.14 * uExplode;
  vec3 worldCenter = vec3(aInstPos.x * radBoost, aInstPos.y + dy, aInstPos.z * radBoost);
  vec3 worldPos = worldCenter + rotated;

  vWorldPos = worldPos;
  vNormal = rNorm;
  vColor = aInstColor;
  vEmissive = aInstMeta.x;
  vSelected = aInstMeta.z;
  vClipDist = dot(worldPos, uClipPlane.xyz) + uClipPlane.w;
  vLightClipPos = uLightVP * vec4(worldPos + rNorm * 0.012, 1.0);
  gl_Position = uViewProj * vec4(worldPos, 1.0);
}
`;


const MEMBRANE_VERT = `#version 300 es
precision highp float;

layout(location = 0) in vec3 aPosition;
layout(location = 1) in vec3 aNormal;

uniform mat4 uViewProj;
uniform vec3 uCenter;
uniform float uScale;
uniform float uOrganicSeed;
uniform vec4 uClipPlane;

out vec3 vWorldPos;
out vec3 vLocalPos;
out vec3 vNormal;
out float vClipDist;
out float vStrata;

void main() {
  vec3 localPos = aPosition * uScale;
  vec3 worldPos = uCenter + localPos;

  vWorldPos = worldPos;
  vLocalPos = localPos;
  vNormal = normalize(aNormal);
  vClipDist = dot(worldPos, uClipPlane.xyz) + uClipPlane.w;
  vStrata = sin(localPos.y * 13.5 + uOrganicSeed) * 0.5 + 0.5;
  gl_Position = uViewProj * vec4(worldPos, 1.0);
}
`;

const MEMBRANE_FRAG = `#version 300 es
precision highp float;

in vec3 vWorldPos;
in vec3 vLocalPos;
in vec3 vNormal;
in float vClipDist;
in float vStrata;

uniform vec3 uCamPos;
uniform vec4 uColor;
uniform float uOpacityScale;
uniform float uClipEnabled;
uniform float uLightTheme;
uniform float uCoreMode;
uniform vec4 uFocalAperture;

out vec4 fragColor;

void main() {
  if (uClipEnabled > 0.5 && vClipDist < 0.0) discard;

  float apertureRim = 0.0;
  if (uFocalAperture.w > 0.01) {
    vec3 rayVec = uFocalAperture.xyz - uCamPos;
    float focusDist = length(rayVec);
    if (focusDist > 0.05) {
      vec3 rayDir = rayVec / focusDist;
      vec3 toFrag = vWorldPos - uCamPos;
      float projT = dot(toFrag, rayDir);

      if (projT > 0.05 && projT < focusDist + uFocalAperture.w * 0.20) {
        vec3 closest = uCamPos + rayDir * projT;
        float perpDist = length(vWorldPos - closest);
        float holeR = uFocalAperture.w * 0.86;
        if (perpDist < holeR) discard;

        float rimDist = perpDist - holeR;
        if (rimDist < 0.14) {
          float angle = atan(vWorldPos.y - uFocalAperture.y, vWorldPos.x - uFocalAperture.x);
          float vernier = 0.78 + 0.22 * smoothstep(0.4, 0.92, abs(sin(angle * 18.0)));
          apertureRim = (1.0 - smoothstep(0.0, 0.14, rimDist)) * vernier;
        }
      }
    }
  }

  vec3 N = normalize(vNormal);
  if (!gl_FrontFacing) N = -N;
  vec3 V = normalize(uCamPos - vWorldPos);
  vec3 Lkey = normalize(vec3(0.50, 0.84, 0.52));
  vec3 Lrim = normalize(vec3(-0.72, 0.38, -0.58));

  float ndv = clamp(dot(N, V), 0.0, 1.0);

  float fresnel = pow(1.0 - ndv, uCoreMode > 0.5 ? 2.1 : 2.85);
  float diff = max(dot(N, Lkey), 0.0);
  float rimDiff = max(dot(N, Lrim), 0.0);


  vec3 T = normalize(cross(N, vec3(0.0, 1.0, 0.01)));
  vec3 H = normalize(Lkey + V);
  float tDotH = dot(T, H);
  float anisoSpec = pow(max(0.0, sqrt(max(0.0, 1.0 - tDotH * tDotH))), 42.0) * max(dot(N, H), 0.0);
  float crispSpec = pow(max(dot(N, H), 0.0), 72.0);

  vec3 base = uColor.rgb;
  vec3 rimHighlight = uLightTheme > 0.5
    ? mix(base * 0.44, vec3(0.32, 0.36, 0.42), 0.48)
    : mix(base, vec3(0.86, 0.84, 0.79), 0.54);


  float bandMod = 0.93 + 0.14 * vStrata;
  vec3 col = base * bandMod * (0.28 + 0.56 * diff + 0.24 * rimDiff);
  col += rimHighlight * fresnel * (uLightTheme > 0.5 ? 0.58 : 0.88);
  col += vec3(0.95, 0.93, 0.89) * (anisoSpec * 0.20 + crispSpec * 0.28) * (uLightTheme > 0.5 ? 0.65 : 0.92);

  float alpha;
  if (uCoreMode > 0.5) {

    alpha = uColor.a * uOpacityScale * (0.34 + 0.42 * ndv);
  } else {

    alpha = uColor.a * uOpacityScale * (0.065 + fresnel * 1.42 + anisoSpec * 0.18 + crispSpec * 0.26);
  }

  if (uClipEnabled > 0.5) {
    float cutBand = 1.0 - smoothstep(0.0, 0.065, abs(vClipDist));
    col = mix(col, vec3(0.84, 0.72, 0.48), cutBand * 0.86);
    alpha = max(alpha, cutBand * 0.84);
  }
  if (apertureRim > 0.02) {
    vec3 brassRim = uLightTheme > 0.5 ? vec3(0.62, 0.46, 0.20) : vec3(0.86, 0.71, 0.42);
    col = mix(col, brassRim, apertureRim * 0.92);
    alpha = max(alpha, apertureRim * 0.88);
  }

  fragColor = vec4(col, clamp(alpha, 0.0, 0.88));
}
`;

const MEMBRANE_PICK_FRAG = `#version 300 es
precision highp float;
in float vClipDist;
uniform float uClipEnabled;
uniform float uPickId;
out vec4 fragColor;
void main() {
  if (uClipEnabled > 0.5 && vClipDist < 0.0) discard;
  uint id = uint(uPickId + 0.5);
  if (id == 0u) discard;
  fragColor = vec4(float(id & 255u) / 255.0, float((id >> 8u) & 255u) / 255.0, float((id >> 16u) & 255u) / 255.0, 1.0);
}
`;

const LIT_FRAG = `#version 300 es
precision highp float;

in vec3 vWorldPos;
in vec3 vNormal;
in vec4 vColor;
in float vEmissive;
in float vSelected;
in float vClipDist;
in vec4 vLightClipPos;

uniform vec3 uCamPos;
uniform float uClipEnabled;
uniform float uXRay;
uniform float uLightTheme;
uniform vec3 uFogColor;
uniform float uFogDensity;
uniform float uGlassMode;
uniform float uOpacityScale;
uniform vec4 uFocalAperture;
uniform vec4 uPbrMaterial;
uniform float uShadowEnabled;
uniform vec2 uShadowTexel;
uniform sampler2D uShadowMap;

out vec4 fragColor;

const float PI = 3.14159265359;

vec3 srgbToLinear(vec3 c) {
  return pow(max(c, vec3(0.0)), vec3(2.2));
}

vec3 linearToSrgb(vec3 c) {
  return pow(max(c, vec3(0.0)), vec3(1.0 / 2.2));
}

vec3 acesFilmic(vec3 x) {
  return clamp((x * (2.51 * x + 0.03)) / (x * (2.43 * x + 0.59) + 0.14), 0.0, 1.0);
}

float distributionGGX(float NdotH, float rough) {
  float a = rough * rough;
  float a2 = a * a;
  float denom = NdotH * NdotH * (a2 - 1.0) + 1.0;
  return a2 / max(PI * denom * denom, 1e-5);
}

float geometrySchlickGGX(float NdotX, float rough) {
  float r = rough + 1.0;
  float k = (r * r) / 8.0;
  return NdotX / max(NdotX * (1.0 - k) + k, 1e-5);
}

float geometrySmith(float NdotV, float NdotL, float rough) {
  return geometrySchlickGGX(NdotV, rough) * geometrySchlickGGX(NdotL, rough);
}

vec3 fresnelSchlick(float cosTheta, vec3 F0) {
  return F0 + (1.0 - F0) * pow(clamp(1.0 - cosTheta, 0.0, 1.0), 5.0);
}

vec3 fresnelSchlickRoughness(float cosTheta, vec3 F0, float rough) {
  return F0 + (max(vec3(1.0 - rough), F0) - F0) * pow(clamp(1.0 - cosTheta, 0.0, 1.0), 5.0);
}

float sampleShadowPCF(vec4 lightClip, float NdotL) {
  if (uShadowEnabled < 0.5 || uPbrMaterial.z < 0.5) return 1.0;
  vec3 proj = lightClip.xyz / max(lightClip.w, 1e-5);
  proj = proj * 0.5 + 0.5;
  if (proj.x <= 0.002 || proj.x >= 0.998 || proj.y <= 0.002 || proj.y >= 0.998 || proj.z >= 1.0) {
    return 1.0;
  }
  float bias = max(0.0020 * (1.0 - NdotL), 0.0005);
  float lit = 0.0;
  for (int x = -1; x <= 1; x++) {
    for (int y = -1; y <= 1; y++) {
      vec2 uv = proj.xy + vec2(float(x), float(y)) * uShadowTexel * 1.25;
      float d = texture(uShadowMap, uv).r;
      lit += (proj.z - bias <= d) ? 1.0 : 0.0;
    }
  }
  return lit / 9.0;
}

void main() {
  if (uClipEnabled > 0.5 && vClipDist < 0.0) discard;

  float apertureRim = 0.0;
  if (uFocalAperture.w > 0.01 && uGlassMode > 0.5) {
    vec3 rayVec = uFocalAperture.xyz - uCamPos;
    float focusDist = length(rayVec);
    if (focusDist > 0.05) {
      vec3 rayDir = rayVec / focusDist;
      vec3 toFrag = vWorldPos - uCamPos;
      float projT = dot(toFrag, rayDir);
      if (projT > 0.05 && projT < focusDist + uFocalAperture.w * 0.15) {
        vec3 closest = uCamPos + rayDir * projT;
        float perpDist = length(vWorldPos - closest);
        float holeR = uFocalAperture.w * 0.82;
        if (perpDist < holeR) discard;
        float rimDist = perpDist - holeR;
        if (rimDist < 0.12) {
          apertureRim = 1.0 - smoothstep(0.0, 0.12, rimDist);
        }
      }
    }
  }

  vec3 N = normalize(vNormal);
  if (!gl_FrontFacing) N = -N;
  vec3 V = normalize(uCamPos - vWorldPos);
  vec3 R = reflect(-V, N);

  vec3 Lkey = normalize(vec3(0.62, 0.68, 0.42));
  vec3 Lrim = normalize(vec3(-0.70, 0.42, -0.58));
  vec3 Lfill = normalize(vec3(-0.22, -0.45, 0.78));

  vec3 baseSrgb = vColor.rgb;
  if (uLightTheme > 0.5 && uGlassMode < 0.5) {
    baseSrgb = mix(baseSrgb * 0.68, baseSrgb, clamp(vEmissive * 0.85 + uPbrMaterial.x * 0.55, 0.0, 1.0));
  }
  vec3 albedo = srgbToLinear(baseSrgb);

  float metallic = clamp(uPbrMaterial.x, 0.0, 0.96);
  float roughness = clamp(uPbrMaterial.y, 0.12, 0.94);
  if (uGlassMode > 1.5) {
    metallic = 0.12;
    roughness = 0.24;
  } else if (uGlassMode > 0.5) {
    metallic = 0.06;
    roughness = 0.34;
  }
  vec3 F0 = mix(vec3(0.04), albedo, metallic);

  float NdotV = max(dot(N, V), 0.001);
  float fresnel = pow(1.0 - NdotV, 2.6);

  float NdotLKey = max(dot(N, Lkey), 0.0);
  float shadow = sampleShadowPCF(vLightClipPos, NdotLKey);
  float shadowFactor = mix(uLightTheme > 0.5 ? 0.48 : 0.30, 1.0, shadow);

  vec3 Lo = vec3(0.0);

  {
    vec3 H = normalize(V + Lkey);
    float D = distributionGGX(max(dot(N, H), 0.0), roughness);
    float G = geometrySmith(NdotV, NdotLKey, roughness);
    vec3 F = fresnelSchlick(max(dot(H, V), 0.0), F0);
    vec3 kD = (vec3(1.0) - F) * (1.0 - metallic);
    vec3 spec = (D * G * F) / max(4.0 * NdotV * NdotLKey, 1e-4);
    vec3 radiance = uLightTheme > 0.5 ? vec3(2.80, 2.74, 2.64) : vec3(3.15, 3.04, 2.86);
    Lo += (kD * albedo / PI + spec) * radiance * NdotLKey * shadowFactor;
  }

  {
    float NdotLr = max(dot(N, Lrim), 0.0);
    vec3 H = normalize(V + Lrim);
    float D = distributionGGX(max(dot(N, H), 0.0), roughness);
    float G = geometrySmith(NdotV, NdotLr, roughness);
    vec3 F = fresnelSchlick(max(dot(H, V), 0.0), F0);
    vec3 kD = (vec3(1.0) - F) * (1.0 - metallic);
    vec3 spec = (D * G * F) / max(4.0 * NdotV * NdotLr, 1e-4);
    vec3 radiance = uLightTheme > 0.5 ? vec3(0.75, 0.80, 0.88) : vec3(1.05, 1.16, 1.32);
    Lo += (kD * albedo / PI + spec) * radiance * NdotLr;
  }

  {
    float NdotLf = max(dot(N, Lfill), 0.0);
    vec3 radiance = uLightTheme > 0.5 ? vec3(0.55, 0.52, 0.48) : vec3(0.42, 0.39, 0.36);
    Lo += (albedo / PI) * (1.0 - metallic) * radiance * NdotLf;
  }


  vec3 skyCol = uLightTheme > 0.5 ? vec3(0.95, 0.93, 0.88) : vec3(0.24, 0.28, 0.36);
  vec3 gndCol = uLightTheme > 0.5 ? vec3(0.58, 0.55, 0.50) : vec3(0.05, 0.06, 0.08);
  vec3 horizBand = uLightTheme > 0.5 ? vec3(1.02, 0.96, 0.86) : vec3(0.52, 0.46, 0.36);
  vec3 F_ibl = fresnelSchlickRoughness(NdotV, F0, roughness);
  vec3 kD_ibl = (vec3(1.0) - F_ibl) * (1.0 - metallic);
  vec3 irrad = mix(gndCol, skyCol, N.y * 0.5 + 0.5);
  float horizonSpec = exp(-abs(R.y - 0.14) * (4.2 - roughness * 2.4));
  vec3 envSpecCol = mix(gndCol, skyCol, clamp(R.y * 0.5 + 0.5, 0.0, 1.0)) + horizBand * horizonSpec * (1.0 - roughness) * 1.15;
  vec3 ibl = (kD_ibl * albedo * irrad * (uLightTheme > 0.5 ? 0.62 : 0.72))
    + (F_ibl * envSpecCol * (1.0 - roughness * 0.55) * (uLightTheme > 0.5 ? 0.82 : 1.05));

  vec3 hdr = ibl + Lo;
  hdr += albedo * vEmissive * (uLightTheme > 0.5 ? 0.30 : 0.56);

  if (vSelected > 0.5) {
    hdr += vec3(0.88, 0.76, 0.50) * (0.24 + 0.42 * fresnel);
  }

  vec3 lit = linearToSrgb(acesFilmic(hdr));


  float cutBand = 0.0;
  if (uClipEnabled > 0.5) {
    cutBand = 1.0 - smoothstep(0.0, 0.065, abs(vClipDist));
    lit = mix(lit, vec3(0.84, 0.72, 0.48), cutBand * 0.90);
    if (uGlassMode > 0.5 && abs(vClipDist) < 0.42) {
      float isoWave = smoothstep(0.82, 0.98, abs(sin(length(vWorldPos) * 14.0 + vColor.a * 9.0)));
      lit = mix(lit, vec3(0.86, 0.74, 0.50), isoWave * 0.42 * (1.0 - abs(vClipDist) / 0.42));
    }
  }
  if (apertureRim > 0.02) {
    vec3 brassRim = uLightTheme > 0.5 ? vec3(0.62, 0.46, 0.20) : vec3(0.86, 0.71, 0.42);
    lit = mix(lit, brassRim, apertureRim * 0.88);
  }

  float camDist = length(uCamPos - vWorldPos);
  float fogAmt = 1.0 - exp(-max(0.0, camDist - 11.5) * uFogDensity);
  lit = mix(lit, uFogColor, clamp(fogAmt, 0.0, 0.45));

  float alpha = vColor.a * uOpacityScale;
  if (uGlassMode > 1.5) {
    float topCap = max(0.0, N.y) * 0.26;
    alpha = clamp(alpha * (0.42 + fresnel * 0.85 + topCap), 0.03, 0.88);
  } else if (uGlassMode > 0.5) {
    float topBoost = max(0.0, N.y) * 0.18;
    alpha = clamp(alpha * (0.36 + fresnel * 0.86 + topBoost), 0.04, 0.84);
  } else if (uXRay > 0.5 && vSelected < 0.5 && vEmissive < 0.45) {
    alpha = clamp(mix(0.10, 0.54, fresnel) * uOpacityScale, 0.06, 0.60);
    lit = mix(lit, vec3(0.72, 0.78, 0.86), fresnel * 0.42);
  }
  if (cutBand > 0.05) {
    alpha = max(alpha, 0.92);
  }

  fragColor = vec4(lit, alpha);
}
`;

const INSTANCED_PICK_VERT = `#version 300 es
precision highp float;

layout(location = 0) in vec3 aPosition;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in vec3 aInstPos;
layout(location = 3) in vec3 aInstScale;
layout(location = 4) in float aInstRotY;
layout(location = 5) in vec4 aInstColor;
layout(location = 6) in vec4 aInstMeta;

uniform mat4 uViewProj;
uniform float uExplode;
uniform vec4 uClipPlane;
uniform float uTime;
uniform float uReducedMotion;

out float vPickId;
out float vClipDist;

void main() {
  float rot = aInstRotY + (uReducedMotion > 0.5 ? 0.0 : uTime * 0.045 * (aInstMeta.z > 0.5 ? 2.2 : 0.25));
  float c = cos(rot);
  float s = sin(rot);
  vec3 scaled = aPosition * aInstScale;
  vec3 rotated = vec3(scaled.x * c - scaled.z * s, scaled.y, scaled.x * s + scaled.z * c);

  float sIdx = aInstMeta.y;
  float dy = (sIdx - 1.5) * 0.56 * uExplode;
  float radBoost = 1.0 + 0.14 * uExplode;
  vec3 worldCenter = vec3(aInstPos.x * radBoost, aInstPos.y + dy, aInstPos.z * radBoost);
  vec3 worldPos = worldCenter + rotated;

  vPickId = aInstMeta.w;
  vClipDist = dot(worldPos, uClipPlane.xyz) + uClipPlane.w;
  gl_Position = uViewProj * vec4(worldPos, 1.0);
}
`;

const PICK_FRAG = `#version 300 es
precision highp float;
in float vPickId;
in float vClipDist;
uniform float uClipEnabled;
out vec4 fragColor;
void main() {
  if (uClipEnabled > 0.5 && vClipDist < 0.0) discard;
  uint id = uint(vPickId + 0.5);
  if (id == 0u) discard;
  float r = float(id & 255u) / 255.0;
  float g = float((id >> 8u) & 255u) / 255.0;
  float b = float((id >> 16u) & 255u) / 255.0;
  fragColor = vec4(r, g, b, 1.0);
}
`;

const TUBE_LIT_VERT = `#version 300 es
precision highp float;

layout(location = 0) in vec3 aPosition;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in vec4 aColor;
layout(location = 3) in float aEmissive;
layout(location = 4) in float aPickId;
layout(location = 5) in vec3 aStrataInfo;

uniform mat4 uViewProj;
uniform mat4 uLightVP;
uniform float uExplode;
uniform vec4 uClipPlane;

out vec3 vWorldPos;
out vec3 vNormal;
out vec4 vColor;
out float vEmissive;
out float vSelected;
out float vClipDist;
out float vPickId;
out vec4 vLightClipPos;

void main() {
  float sInterp = mix(aStrataInfo.x, aStrataInfo.y, aStrataInfo.z);
  float dy = (sInterp - 1.5) * 0.56 * uExplode;
  float radBoost = 1.0 + 0.14 * uExplode;
  vec3 worldPos = vec3(aPosition.x * radBoost, aPosition.y + dy, aPosition.z * radBoost);
  vec3 nrm = normalize(aNormal);

  vWorldPos = worldPos;
  vNormal = nrm;
  vColor = aColor;
  vEmissive = aEmissive;
  vSelected = 0.0;
  vPickId = aPickId;
  vClipDist = dot(worldPos, uClipPlane.xyz) + uClipPlane.w;
  vLightClipPos = uLightVP * vec4(worldPos + nrm * 0.010, 1.0);
  gl_Position = uViewProj * vec4(worldPos, 1.0);
}
`;



const COUNTERFACTUAL_GHOST_FRAG = `#version 300 es
precision highp float;

in vec3 vWorldPos;
in vec3 vNormal;
in vec4 vColor;
in float vEmissive;
in float vClipDist;

uniform vec3 uCamPos;
uniform float uClipEnabled;
uniform float uLightTheme;
uniform float uOpacityScale;

out vec4 fragColor;

void main() {
  if (uClipEnabled > 0.5 && vClipDist < 0.0) discard;
  vec3 N = normalize(vNormal);
  vec3 V = normalize(uCamPos - vWorldPos);
  float rim = pow(clamp(1.0 - abs(dot(N, V)), 0.0, 1.0), 1.75);


  float diag = (vWorldPos.x + vWorldPos.y + vWorldPos.z) * 14.0;
  float fw = max(fwidth(diag), 0.04);
  float band = 1.0 - smoothstep(0.18, 0.18 + fw * 1.4, abs(fract(diag) - 0.5));
  if (band < 0.12 && rim < 0.32) discard;

  vec3 blueprintSlate = uLightTheme > 0.5 ? vec3(0.24, 0.36, 0.52) : vec3(0.48, 0.66, 0.84);
  vec3 amberWire = uLightTheme > 0.5 ? vec3(0.76, 0.46, 0.14) : vec3(0.88, 0.62, 0.28);
  vec3 col = mix(blueprintSlate, amberWire, clamp(rim * 0.65 + vEmissive * 0.25, 0.0, 0.72));
  float alpha = clamp((band * 0.62 + rim * 0.55) * uOpacityScale * vColor.a, 0.18, 0.92);
  fragColor = vec4(col, alpha);
}
`;

const SLICE_QUAD_VERT = `#version 300 es
precision highp float;
layout(location = 0) in vec2 aUv;
uniform mat4 uViewProj;
uniform int uSliceAxis;
uniform float uSlicePos;
uniform float uSliceSpan;
out vec2 vUv;
void main() {
  vUv = aUv;
  vec2 p = (aUv * 2.0 - 1.0) * uSliceSpan;
  vec3 wp = vec3(0.0);
  if (uSliceAxis == 1) wp = vec3(uSlicePos, p.y * 0.72, p.x);
  else if (uSliceAxis == 2) wp = vec3(p.x, uSlicePos, p.y);
  else wp = vec3(p.x, p.y * 0.72, uSlicePos);
  gl_Position = uViewProj * vec4(wp, 1.0);
}
`;

const SLICE_QUAD_FRAG = `#version 300 es
precision highp float;
in vec2 vUv;
out vec4 fragColor;
void main() {
  vec2 d = min(vUv, 1.0 - vUv);
  float edge = min(d.x, d.y);
  float border = 1.0 - smoothstep(0.0, 0.012, edge);
  vec2 grid = abs(fract(vUv * 12.0 - 0.5) - 0.5);
  float gLine = 1.0 - smoothstep(0.0, 0.028, min(grid.x, grid.y));
  vec3 col = mix(vec3(0.49, 0.83, 0.99), vec3(0.88, 0.97, 1.0), border);
  float alpha = 0.045 + gLine * 0.055 + border * 0.55;
  fragColor = vec4(col, alpha);
}
`;





function compileShader(gl, type, src) {
  const sh = gl.createShader(type);
  gl.shaderSource(sh, src);
  gl.compileShader(sh);
  if (!gl.getShaderParameter(sh, gl.COMPILE_STATUS)) {
    const log = gl.getShaderInfoLog(sh) || 'unknown shader error';
    gl.deleteShader(sh);
    throw new Error(`GLSL compile error: ${log}`);
  }
  return sh;
}

function linkProgram(gl, vSrc, fSrc) {
  const vs = compileShader(gl, gl.VERTEX_SHADER, vSrc);
  const fs = compileShader(gl, gl.FRAGMENT_SHADER, fSrc);
  const prog = gl.createProgram();
  gl.attachShader(prog, vs);
  gl.attachShader(prog, fs);
  gl.linkProgram(prog);
  gl.deleteShader(vs);
  gl.deleteShader(fs);
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
    const log = gl.getProgramInfoLog(prog) || 'unknown link error';
    gl.deleteProgram(prog);
    throw new Error(`GLSL link error: ${log}`);
  }
  return prog;
}

function hashSeedNum(str) {
  let h = 2166136261;
  for (let i = 0; i < str.length; i++) {
    h ^= str.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return ((h >>> 0) % 1000) / 100.0;
}







export const SPACETIME_EVENT_GRAMMAR = Object.freeze({
  birth: {
    label: 'Origin',
    glyph: '◆',
    hex: '#4ea885',
    rgb: [0.306, 0.659, 0.522],
    emissive: 0.34,
  },
  genesis_baseline: {
    label: 'Earliest Baseline',
    glyph: '◈',
    hex: '#5c9d96',
    rgb: [0.361, 0.616, 0.588],
    emissive: 0.30,
  },
  interface_change: {
    label: 'Interface Change',
    glyph: '▲',
    hex: '#c9a45c',
    rgb: [0.788, 0.643, 0.361],
    emissive: 0.40,
  },
  structural_change: {
    label: 'Structural Change',
    glyph: '●',
    hex: '#84a2be',
    rgb: [0.518, 0.635, 0.745],
    emissive: 0.28,
  },
  exact_git_rename: {
    label: 'Verified Rename',
    glyph: '⇒',
    hex: '#6ca8a4',
    rgb: [0.424, 0.659, 0.643],
    emissive: 0.36,
  },
  derived_ambiguous_split: {
    label: 'Lineage Break',
    glyph: '⫰',
    hex: '#c45b5b',
    rgb: [0.769, 0.357, 0.357],
    emissive: 0.44,
  },
  unchanged_checkpoint: {
    label: 'Stable Checkpoint',
    glyph: '═',
    hex: '#8f96a0',
    rgb: [0.561, 0.588, 0.627],
    emissive: 0.16,
  },
  removal: {
    label: 'Removal',
    glyph: '✕',
    hex: '#b84f4f',
    rgb: [0.722, 0.310, 0.310],
    emissive: 0.38,
  },
});



export function buildTomographicSliceGeometry(sides = 8, bevel = 0.24) {
  const positions = [];
  const normals = [];
  const indices = [];
  const innerR = 1.0 - bevel * 0.42;
  const xOuter = 0.5;
  const xBevel = 0.5 * (1.0 - bevel);

  const pushTri = (a, b, c) => {
    const ab = vec3Sub(b, a);
    const ac = vec3Sub(c, a);
    const n = vec3Norm(vec3Cross(ab, ac));
    const base = positions.length / 3;
    positions.push(...a, ...b, ...c);
    normals.push(...n, ...n, ...n);
    indices.push(base, base + 1, base + 2);
  };

  const ring = (x, r) => {
    const pts = [];
    for (let i = 0; i < sides; i++) {
      const ang = (i / sides) * Math.PI * 2 + Math.PI / sides;
      pts.push([x, Math.cos(ang) * r, Math.sin(ang) * r]);
    }
    return pts;
  };

  const rPosCap = ring(xOuter, innerR);
  const rPosBev = ring(xBevel, 1.0);
  const rNegBev = ring(-xBevel, 1.0);
  const rNegCap = ring(-xOuter, innerR);
  const cPos = [xOuter, 0, 0];
  const cNeg = [-xOuter, 0, 0];

  for (let i = 0; i < sides; i++) {
    const j = (i + 1) % sides;

    pushTri(cPos, rPosCap[i], rPosCap[j]);

    pushTri(rPosCap[i], rPosBev[i], rPosBev[j]);
    pushTri(rPosCap[i], rPosBev[j], rPosCap[j]);

    pushTri(rPosBev[i], rNegBev[i], rNegBev[j]);
    pushTri(rPosBev[i], rNegBev[j], rPosBev[j]);

    pushTri(rNegBev[i], rNegCap[i], rNegCap[j]);
    pushTri(rNegBev[i], rNegCap[j], rNegBev[j]);

    pushTri(cNeg, rNegCap[j], rNegCap[i]);
  }

  return {
    positions: new Float32Array(positions),
    normals: new Float32Array(normals),
    indices: new Uint16Array(indices),
    triangleCount: indices.length / 3,
  };
}


export function buildFracturedCapGeometry(segments = 8) {
  const positions = [];
  const normals = [];
  const indices = [];

  const pushTri = (a, b, c) => {
    const n = vec3Norm(vec3Cross(vec3Sub(b, a), vec3Sub(c, a)));
    const base = positions.length / 3;
    positions.push(...a, ...b, ...c);
    normals.push(...n, ...n, ...n);
    indices.push(base, base + 1, base + 2);
  };

  const innerR = 0.72;
  const outerR = 1.08;
  const halfT = 0.5;
  for (let i = 0; i < segments; i++) {

    const a0 = (i / segments) * Math.PI * 2 + 0.08;
    const a1 = ((i + 0.62) / segments) * Math.PI * 2;
    const p = (x, r, ang) => [x, Math.cos(ang) * r, Math.sin(ang) * r];
    const f0 = p(halfT, innerR, a0), f1 = p(halfT, outerR, a0), f2 = p(halfT, outerR, a1), f3 = p(halfT, innerR, a1);
    const b0 = p(-halfT, innerR, a0), b1 = p(-halfT, outerR, a0), b2 = p(-halfT, outerR, a1), b3 = p(-halfT, innerR, a1);
    pushTri(f0, f1, f2); pushTri(f0, f2, f3);
    pushTri(b0, b2, b1); pushTri(b0, b3, b2);
    pushTri(f1, b1, b2); pushTri(f1, b2, f2);
    pushTri(f3, b3, b0); pushTri(f3, b0, f0);
  }

  return {
    positions: new Float32Array(positions),
    normals: new Float32Array(normals),
    indices: new Uint16Array(indices),
    triangleCount: indices.length / 3,
  };
}



export function computeSpacetimeAxisT(slices, scaleMode = 'ordinal', totalGovernedCommits = 0) {
  const list = Array.isArray(slices) ? slices : [];
  if (list.length === 0) return [];
  if (list.length === 1) return [1.0];

  const mode = scaleMode === 'calendar' ? 'calendar' : 'ordinal';
  const rawVals = list.map((sl, idx) => {
    if (mode === 'calendar') {
      const ts = Number(sl?.unix_ts || 0);
      return Number.isFinite(ts) && ts > 0 ? ts : idx;
    }
    const ord = Number(sl?.ordinal_index);
    return Number.isFinite(ord) && ord >= 0 ? ord : idx;
  });

  const minV = rawVals[0];
  let maxV = rawVals[rawVals.length - 1];
  if (mode === 'ordinal' && totalGovernedCommits > 1) {
    maxV = Math.max(maxV, totalGovernedCommits - 1);
  }
  const span = Math.max(1, maxV - minV);
  const norm = rawVals.map((v) => Math.max(0, Math.min(1, (v - minV) / span)));



  const minGap = Math.min(0.115, 0.78 / Math.max(1, list.length - 1));
  const out = [...norm];
  out[0] = Math.min(out[0], 0.04);
  for (let i = 1; i < out.length; i++) {
    const isDisc = list[i]?.continuity_from_prev === 'derived_ambiguous_split' || list[i]?.continuity_from_prev === 'missing_or_gap';
    const gapNeeded = isDisc ? Math.max(minGap * 1.9, 0.14) : minGap;
    if (out[i] - out[i - 1] < gapNeeded) {
      out[i] = out[i - 1] + gapNeeded;
    }
  }
  const hi = out[out.length - 1];
  if (hi > 1.0 && hi > out[0]) {
    const lo = out[0];
    for (let i = 0; i < out.length; i++) {
      out[i] = (out[i] - lo) / (hi - lo);
    }
  }
  out[out.length - 1] = 1.0;
  return out;
}



export function buildSpacetimeTomographyLayout(anchorPos, trajectory, options = {}) {
  const anchor = Array.isArray(anchorPos) && anchorPos.length === 3
    ? [Number(anchorPos[0]) || 0, Number(anchorPos[1]) || 0, Number(anchorPos[2]) || 0]
    : [0, 0, 0];
  const slices = Array.isArray(trajectory?.slices) ? trajectory.slices : [];
  const scaleMode = options.scaleMode === 'calendar' ? 'calendar' : 'ordinal';
  const selectedIndex = Number.isInteger(options.selectedIndex)
    ? Math.max(0, Math.min(slices.length - 1, options.selectedIndex))
    : Math.max(0, slices.length - 1);
  const pinAIndex = Number.isInteger(options.pinAIndex) && options.pinAIndex >= 0 && options.pinAIndex < slices.length
    ? options.pinAIndex
    : -1;
  const pinBIndex = Number.isInteger(options.pinBIndex) && options.pinBIndex >= 0 && options.pinBIndex < slices.length
    ? options.pinBIndex
    : -1;


  const axisSpan = Math.max(5.6, Math.min(9.2, 4.6 + slices.length * 0.42));
  const axisStart = [anchor[0] - axisSpan, anchor[1], anchor[2]];
  const axisEnd = [anchor[0], anchor[1], anchor[2]];
  const tVals = computeSpacetimeAxisT(slices, scaleMode, Number(trajectory?.total_governed_commits || 0));

  let maxBytes = 1;
  let maxIfaces = 1;
  for (const sl of slices) {
    maxBytes = Math.max(maxBytes, Number(sl?.metrics?.committed_bytes || 0));
    maxIfaces = Math.max(maxIfaces, Number(sl?.metrics?.interface_count || 0));
  }

  const placedSlices = slices.map((sl, idx) => {
    const t = tVals[idx] ?? 1.0;
    const x = axisStart[0] + (axisEnd[0] - axisStart[0]) * t;
    const pos = [x, anchor[1], anchor[2]];
    const bytes = Math.max(0, Number(sl?.metrics?.committed_bytes || 0));
    const files = Math.max(0, Number(sl?.metrics?.file_count || 0));
    const syms = Math.max(0, Number(sl?.metrics?.symbol_count || 0));
    const ifaces = Math.max(0, Number(sl?.metrics?.interface_count || 0));



    const byteNorm = Math.sqrt(bytes / maxBytes);
    const fileBoost = Math.min(0.14, Math.log2(files + 1) * 0.045);
    const radius = sl.event_kind === 'removal'
      ? 0.24
      : Math.max(0.26, Math.min(0.68, 0.28 + byteNorm * 0.28 + fileBoost));
    const ifaceNorm = Math.min(1.0, ifaces / Math.max(4, maxIfaces));
    const thickness = sl.event_kind === 'unchanged_checkpoint'
      ? 0.055
      : Math.max(0.055, Math.min(0.15, 0.06 + ifaceNorm * 0.065 + Math.min(0.025, syms * 0.0005)));

    const grammar = SPACETIME_EVENT_GRAMMAR[sl.event_kind] || SPACETIME_EVENT_GRAMMAR.structural_change;




    const obsList = Array.isArray(sl?.observed_dependents) ? sl.observed_dependents : [];
    const potList = Array.isArray(sl?.potential_dependents) ? sl.potential_dependents : [];
    const showDeps = idx === selectedIndex || idx === pinAIndex || idx === pinBIndex || sl.event_kind === 'interface_change';

    const observedNodes = [];
    const potentialNodes = [];
    if (showDeps) {
      const obsCap = Math.min(obsList.length, idx === selectedIndex ? 8 : 4);
      for (let k = 0; k < obsCap; k++) {
        const spread = obsCap === 1 ? 0 : (k / (obsCap - 1) - 0.5);
        const angle = spread * 1.35;
        const dist = radius + 0.62 + (k % 2) * 0.16;
        observedNodes.push({
          dependent: obsList[k],
          sliceIndex: idx,
          witnessed: true,
          pos: [
            pos[0] + spread * 0.32,
            pos[1] + Math.cos(angle) * dist,
            pos[2] + Math.sin(angle) * dist * 0.85 + 0.18,
          ],
        });
      }
      const potCap = Math.min(potList.length, idx === selectedIndex ? 6 : 3);
      for (let k = 0; k < potCap; k++) {
        const spread = potCap === 1 ? 0 : (k / (potCap - 1) - 0.5);
        const angle = spread * 1.25;
        const dist = radius + 0.58 + (k % 2) * 0.14;
        potentialNodes.push({
          dependent: potList[k],
          sliceIndex: idx,
          witnessed: false,
          pos: [
            pos[0] + spread * 0.28,
            pos[1] - Math.cos(angle) * dist,
            pos[2] - Math.sin(angle) * dist * 0.85 - 0.18,
          ],
        });
      }
    }

    return {
      index: idx,
      t,
      pos,
      radius,
      thickness,
      grammar,
      slice: sl,
      selected: idx === selectedIndex,
      isPinA: idx === pinAIndex,
      isPinB: idx === pinBIndex,
      observedNodes,
      potentialNodes,
    };
  });




  const segments = buildSpacetimeEnvelopeSegments(placedSlices, Number(trajectory?.unchanged_span_commits || 0));





  const rawCoTracks = Array.isArray(trajectory?.co_evolution_tracks) ? trajectory.co_evolution_tracks.slice(0, 3) : [];
  const rawUntouchedTracks = Array.isArray(trajectory?.untouched_static_tracks) ? trajectory.untouched_static_tracks.slice(0, 3) : [];

  const coTracks = rawCoTracks.map((tr, tIdx) => {
    const zOff = -(1.25 + tIdx * 0.88);
    const yOff = 0.62 + tIdx * 0.36;
    const railStart = [axisStart[0] - 0.18, anchor[1] + yOff, anchor[2] + zOff];
    const railEnd = [axisEnd[0] + 0.18, anchor[1] + yOff, anchor[2] + zOff];
    const nodes = [];
    const chords = [];
    for (const c of tr.commits || []) {
      const pSlice = placedSlices[c.slice_index];
      if (!pSlice) continue;
      const nodePos = [pSlice.pos[0], anchor[1] + yOff, anchor[2] + zOff];
      nodes.push({
        componentId: tr.component_id,
        sliceIndex: c.slice_index,
        commitSha: c.commit_sha,
        shortSha: c.short_sha,
        relation: c.relation,
        filePaths: c.file_paths || [],
        pos: nodePos,
      });
      chords.push({
        componentId: tr.component_id,
        sliceIndex: c.slice_index,
        shortSha: c.short_sha,
        from: [pSlice.pos[0], pSlice.pos[1] + pSlice.radius * 0.82, pSlice.pos[2]],
        to: nodePos,
      });
    }
    return {
      componentId: tr.component_id,
      sampleFilePath: tr.sample_file_path || '',
      trackKind: 'co_modified',
      coChangeCount: Number(tr.co_change_count || nodes.length),
      staticSightings: Number(tr.static_sightings || 0),
      witnessed: true,
      railStart,
      railEnd,
      labelPos: [railStart[0] - 0.12, railStart[1] + 0.14, railStart[2]],
      nodes,
      chords,
    };
  });

  const untouchedTracks = rawUntouchedTracks.map((tr, tIdx) => {
    const zOff = -(1.05 + tIdx * 0.72);
    const yOff = -(0.78 + tIdx * 0.30);
    const railStart = [axisStart[0] - 0.18, anchor[1] + yOff, anchor[2] + zOff];
    const railEnd = [axisEnd[0] + 0.18, anchor[1] + yOff, anchor[2] + zOff];
    return {
      componentId: tr.component_id,
      sampleFilePath: tr.sample_file_path || '',
      trackKind: 'untouched_static',
      coChangeCount: 0,
      staticSightings: Number(tr.static_sightings || 0),
      witnessed: false,
      railStart,
      railEnd,
      labelPos: [railStart[0] - 0.12, railStart[1] - 0.12, railStart[2]],
      nodes: [],
      chords: [],
    };
  });

  return {
    componentId: trajectory?.component_id || '',
    scaleMode,
    anchorPos: anchor,
    axisStart,
    axisEnd,
    axisSpan,
    selectedIndex,
    pinAIndex,
    pinBIndex,
    unchangedSpanCommits: Number(trajectory?.unchanged_span_commits || 0),
    unchangedBlobSha: trajectory?.unchanged_blob_sha || '',
    coverage: trajectory?.coverage || 'complete_trajectory',
    slices: placedSlices,
    segments,
    coTracks,
    untouchedTracks,
  };
}

export function buildSpacetimeEnvelopeSegments(placedSlices, unchangedSpanCommits = 0) {
  const segments = [];
  if (!Array.isArray(placedSlices) || placedSlices.length < 2) return segments;
  for (let i = 1; i < placedSlices.length; i++) {
    const prev = placedSlices[i - 1];
    const curr = placedSlices[i];
    const cont = String(curr?.slice?.continuity_from_prev || 'verified_exact');
    const continuous = cont === 'verified_exact' || cont === 'exact_git_rename';
    const isUnchangedBeam = continuous
      && curr?.slice?.event_kind === 'unchanged_checkpoint'
      && unchangedSpanCommits > 0;
    const isRenameBridge = cont === 'exact_git_rename';
    const isDiscontinuity = !continuous;

    segments.push({
      fromIndex: i - 1,
      toIndex: i,
      fromPos: prev.pos,
      toPos: curr.pos,
      fromRadius: prev.radius,
      toRadius: curr.radius,
      continuity: cont,
      continuous,
      hasSweptEnvelope: continuous,
      isUnchangedBeam,
      isRenameBridge,
      isDiscontinuity,
      discontinuityMidPos: [
        (prev.pos[0] + curr.pos[0]) * 0.5,
        (prev.pos[1] + curr.pos[1]) * 0.5,
        (prev.pos[2] + curr.pos[2]) * 0.5,
      ],
      correspondenceNote: curr?.slice?.correspondence_note || '',
      renameSimilarityPercent: curr?.slice?.rename_similarity_percent ?? null,
    });
  }
  return segments;
}







export function buildDirectionalArrowheadGeometry() {
  const tip = [1.45, 0, 0];
  const tail = [-0.95, 0, 0];
  const top = [-0.20, 0.42, 0];
  const bot = [-0.20, -0.42, 0];
  const left = [-0.20, 0, 0.42];
  const right = [-0.20, 0, -0.42];
  return buildFlatMesh([
    [tip, top, left],
    [tip, left, bot],
    [tip, bot, right],
    [tip, right, top],
    [tail, left, top],
    [tail, bot, left],
    [tail, right, bot],
    [tail, top, right],
  ]);
}

function flowProfileForBasis(basis, inCycle) {
  if (inCycle) {
    return { color: [0.769, 0.357, 0.357, 0.90], speed: 0.30, size: 0.036, emissive: 0.42 };
  }
  switch (basis) {
    case 'witnessed_effect':
      return { color: [0.855, 0.882, 0.824, 0.95], speed: 0.36, size: 0.038, emissive: 0.46 };
    case 'validated_ref':
      return { color: [0.306, 0.659, 0.522, 0.90], speed: 0.28, size: 0.033, emissive: 0.36 };
    case 'explicit_fk':
    case 'source_depends_on':
      return { color: [0.588, 0.714, 0.831, 0.88], speed: 0.25, size: 0.032, emissive: 0.32 };
    case 'recorded_assertion':
      return { color: [0.788, 0.643, 0.361, 0.86], speed: 0.22, size: 0.030, emissive: 0.30 };
    case 'inferred_ref':
    default:
      return { color: [0.680, 0.710, 0.755, 0.56], speed: 0.16, size: 0.024, emissive: 0.18 };
  }
}




export function buildFlowVectorFieldParticles(edgeDefs, { particlesPerEdge = 3, timeSec = 0, reducedMotion = false, maxParticles = 720 } = {}) {
  if (!Array.isArray(edgeDefs) || edgeDefs.length === 0) return [];
  const perEdge = Math.max(1, Math.min(5, particlesPerEdge | 0));
  const particles = [];
  const tNow = reducedMotion ? 0 : (Number.isFinite(timeSec) ? timeSec : 0);

  for (let i = 0; i < edgeDefs.length; i++) {
    const ed = edgeDefs[i];
    if (!ed || !ed.edgeId || !ed.from || !ed.to) continue;
    const p0 = ed.from;
    const p1 = ed.to;
    const dx = p1[0] - p0[0], dy = p1[1] - p0[1], dz = p1[2] - p0[2];
    const dist = Math.hypot(dx, dy, dz);
    if (dist < 1e-4) continue;

    const c1 = ed.c1 || [p0[0] + dx * 0.33, p0[1] + dy * 0.33 + 0.12, p0[2] + dz * 0.33];
    const c2 = ed.c2 || [p0[0] + dx * 0.67, p0[1] + dy * 0.67 + 0.12, p0[2] + dz * 0.67];
    const prof = flowProfileForBasis(ed.basis, Boolean(ed.inCycle));
    const seed = (hashSeedNum(String(ed.edgeId)) % 1000) / 1000;
    const countHere = Math.min(perEdge, dist > 1.2 ? perEdge : Math.max(1, perEdge - 1));

    for (let k = 0; k < countHere; k++) {
      if (particles.length >= maxParticles) return particles;
      const basePhase = (k + 0.5) / countHere;
      const t = reducedMotion
        ? Math.max(0.14, Math.min(0.86, basePhase))
        : (0.08 + (((basePhase + seed * 0.37 + tNow * prof.speed) % 1 + 1) % 1) * 0.84);
      const pos = evalCubicBezier(p0, c1, c2, p1, t);
      const tan = vec3Norm(evalCubicBezierTangent(p0, c1, c2, p1, t));
      const rotY = Math.atan2(-tan[2], tan[0]);
      const envelopeFade = reducedMotion ? 1.0 : Math.sin(((t - 0.08) / 0.84) * Math.PI);
      const sz = prof.size * (reducedMotion ? 1.18 : (0.78 + 0.34 * envelopeFade));
      particles.push({
        edgeId: ed.edgeId,
        fromCanonicalId: ed.fromCanonicalId || null,
        toCanonicalId: ed.toCanonicalId || null,
        basis: ed.basis || 'explicit_fk',
        phase: t,
        frozen: Boolean(reducedMotion),
        pos,
        tangent: tan,
        scale: [sz * 1.45, sz * 0.72, sz * 0.72],
        rotY,
        color: [prof.color[0], prof.color[1], prof.color[2], prof.color[3] * (0.45 + 0.55 * envelopeFade)],
        emissive: prof.emissive,
        stratumIndex: 1.5,
        selected: false,
        pickId: 0,
      });
    }
  }
  return particles;
}




export function buildGovernanceIntersectionGeometry(layoutPlaced, overlay, { revisionSha = '', blend = 0.75, theme = 'dark' } = {}) {
  const empty = { satellites: [], rings: [], arcs: [], tensionBraces: [], boundCount: 0, rejectedMismatch: false };
  if (!layoutPlaced || layoutPlaced.size === 0 || !overlay || !Array.isArray(overlay.bindings) || overlay.bindings.length === 0) {
    return empty;
  }
  const cleanRev = String(revisionSha || '').trim().toLowerCase();
  const ovRev = String(overlay.revision_sha || '').trim().toLowerCase();
  if (cleanRev && ovRev && cleanRev !== ovRev && !cleanRev.startsWith(ovRev) && !ovRev.startsWith(cleanRev)) {
    return { ...empty, rejectedMismatch: true };
  }
  const alphaBlend = Math.max(0.05, Math.min(1.0, Number.isFinite(blend) ? blend : 0.75));
  const pal = theme === 'light' ? CAMBRIDGE_PALETTE.light : CAMBRIDGE_PALETTE.dark;


  const byCompId = new Map();
  for (const [cid, rec] of layoutPlaced.entries()) {
    const compId = rec?.entity?.key?.id || '';
    if (compId) byCompId.set(compId, { cid, rec });
    const loc = rec?.entity?.provenance?.source_location || '';
    if (loc && !byCompId.has(loc)) byCompId.set(loc, { cid, rec });
  }

  const satellites = [];
  const rings = [];
  const arcs = [];
  const tensionBraces = [];
  let boundCount = 0;

  for (let i = 0; i < overlay.bindings.length; i++) {
    const b = overlay.bindings[i];
    if (!b || !b.component_id) continue;
    const bRev = String(b.revision_sha || ovRev).trim().toLowerCase();
    if (cleanRev && bRev && cleanRev !== bRev && !cleanRev.startsWith(bRev) && !bRev.startsWith(cleanRev)) {
      continue;
    }
    const match = byCompId.get(b.component_id);
    if (!match) continue;
    boundCount++;

    const rec = match.rec;
    const anchor = [rec.pos[0], rec.pos[1], rec.pos[2]];
    const proof = String(b.proof_status || '').toLowerCase();
    const isVerified = proof === 'verified' || proof === 'passed';
    const isBlocked = proof === 'failed' || proof === 'blocked' || proof === 'conflict' || Boolean(rec.entity?.in_cycle);
    const hasSpec = Array.isArray(b.linked_specs) && b.linked_specs.length > 0;
    const hasTasks = Array.isArray(b.linked_tasks) && b.linked_tasks.length > 0;


    const satRgb = isBlocked ? pal.vermilion : (isVerified ? pal.sage : pal.brass);
    const orbitR = Math.max(0.18, rec.scale * 2.45);
    const liftY = Math.max(0.24, rec.scale * 2.95);
    const angle = (hashSeedNum(b.component_id) % 628) / 100;
    const satPos = [
      anchor[0] + Math.cos(angle) * orbitR * 0.55,
      anchor[1] + liftY,
      anchor[2] + Math.sin(angle) * orbitR * 0.55,
    ];

    satellites.push({
      componentId: b.component_id,
      canonicalId: match.cid,
      binding: b,
      role: isBlocked ? 'blocked_tension' : (isVerified ? 'verified_proof' : 'governed_intent'),
      pos: satPos,
      scale: [0.052 * (0.75 + 0.35 * alphaBlend), 0.068 * (0.75 + 0.35 * alphaBlend), 0.052 * (0.75 + 0.35 * alphaBlend)],
      rotY: angle,
      color: [satRgb[0], satRgb[1], satRgb[2], 0.94 * alphaBlend],
      emissive: (isBlocked ? 0.42 : 0.32) * alphaBlend,
      stratumIndex: rec.stratumIndex ?? 1.5,
    });


    if (hasSpec || hasTasks) {
      const specAngle = angle + Math.PI * 0.72;
      const specPos = [
        anchor[0] + Math.cos(specAngle) * orbitR * 0.72,
        anchor[1] + liftY * 0.78,
        anchor[2] + Math.sin(specAngle) * orbitR * 0.72,
      ];
      satellites.push({
        componentId: b.component_id,
        canonicalId: match.cid,
        binding: b,
        role: hasSpec ? 'living_spec_intent' : 'decapod_task_armature',
        pos: specPos,
        scale: [0.042 * (0.75 + 0.35 * alphaBlend), 0.042 * (0.75 + 0.35 * alphaBlend), 0.042 * (0.75 + 0.35 * alphaBlend)],
        rotY: specAngle,
        color: [pal.brass[0], pal.brass[1], pal.brass[2], 0.90 * alphaBlend],
        emissive: 0.28 * alphaBlend,
        stratumIndex: rec.stratumIndex ?? 1.5,
      });

      arcs.push({
        from: specPos,
        to: satPos,
        c1: [(specPos[0] + anchor[0]) * 0.5, anchor[1] + liftY * 1.28, (specPos[2] + anchor[2]) * 0.5],
        c2: [(satPos[0] + anchor[0]) * 0.5, anchor[1] + liftY * 1.28, (satPos[2] + anchor[2]) * 0.5],
        radius: 0.0085 * (0.65 + 0.45 * alphaBlend),
        color: [pal.brass[0], pal.brass[1], pal.brass[2], 0.78 * alphaBlend],
        emissive: 0.26 * alphaBlend,
        pickId: 0,
        fromStratum: rec.stratumIndex ?? 1.5,
        toStratum: rec.stratumIndex ?? 1.5,
        style: 'solid',
        addArrow: true,
        taperDirection: true,
      });
    }


    arcs.push({
      from: anchor,
      to: satPos,
      c1: [anchor[0], anchor[1] + liftY * 0.45, anchor[2]],
      c2: [satPos[0], anchor[1] + liftY * 0.85, satPos[2]],
      radius: 0.0072 * (0.65 + 0.45 * alphaBlend),
      color: [satRgb[0], satRgb[1], satRgb[2], 0.82 * alphaBlend],
      emissive: 0.24 * alphaBlend,
      pickId: 0,
      fromStratum: rec.stratumIndex ?? 1.5,
      toStratum: rec.stratumIndex ?? 1.5,
      style: isBlocked ? 'segmented' : 'solid',
      addArrow: false,
      taperDirection: true,
    });


    rings.push({
      componentId: b.component_id,
      pos: [anchor[0], anchor[1] - rec.scale * 0.25, anchor[2]],
      scale: [orbitR * 0.92, orbitR * 0.92, orbitR * 0.92],
      rotY: angle * 0.5,
      color: [isBlocked ? pal.vermilion[0] : pal.brass[0], isBlocked ? pal.vermilion[1] : pal.brass[1], isBlocked ? pal.vermilion[2] : pal.brass[2], 0.62 * alphaBlend],
      emissive: 0.26 * alphaBlend,
      stratumIndex: rec.stratumIndex ?? 1.5,
    });

    if (isBlocked) {
      tensionBraces.push({
        from: [anchor[0] - orbitR * 0.5, anchor[1] + 0.05, anchor[2]],
        to: [anchor[0] + orbitR * 0.5, anchor[1] + liftY * 0.95, anchor[2]],
        radius: 0.009,
        color: [pal.vermilion[0], pal.vermilion[1], pal.vermilion[2], 0.88 * alphaBlend],
        emissive: 0.36 * alphaBlend,
        pickId: 0,
        fromStratum: rec.stratumIndex ?? 1.5,
        toStratum: rec.stratumIndex ?? 1.5,
        style: 'double_rail',
        addArrow: false,
        taperDirection: false,
      });
    }
  }

  return { satellites, rings, arcs, tensionBraces, boundCount, rejectedMismatch: false };
}



export function buildEcosystemConstellationLayout(ecosystemData, selectedRepoId = '') {
  const repos = Array.isArray(ecosystemData?.repositories) ? ecosystemData.repositories : [];
  const crossEdges = Array.isArray(ecosystemData?.cross_repo_edges) ? ecosystemData.cross_repo_edges : [];
  const placedRepos = [];
  const byId = new Map();

  const n = repos.length;
  const ringR = n <= 1 ? 0 : (n === 2 ? 3.2 : (n === 3 ? 3.9 : Math.min(6.4, 3.4 + n * 0.42)));

  for (let i = 0; i < n; i++) {
    const r = repos[i];
    const angle = n <= 1 ? 0 : (-Math.PI * 0.5 + (i / n) * Math.PI * 2);
    const cx = Math.cos(angle) * ringR;
    const cz = Math.sin(angle) * ringR;
    const cy = Math.sin(angle * 2.0) * 0.22;
    const massScale = Math.max(0.76, Math.min(1.38, 0.72 + Math.log2(1 + Math.max(1, r.module_count || 1)) * 0.14));

    const lobes = (Array.isArray(r.region_silhouettes) && r.region_silhouettes.length > 0
      ? r.region_silhouettes
      : [{ id: 'root', label: r.name, layer: 'domain', centroid: [0, 0, 0], radius: 0.45, module_count: r.module_count || 1, source_bytes: r.total_bytes || 1000 }]
    ).map((s) => ({
      ...s,
      worldCentroid: [
        cx + (s.centroid?.[0] || 0) * massScale * 0.95,
        cy + (s.centroid?.[1] || 0) * massScale * 0.95,
        cz + (s.centroid?.[2] || 0) * massScale * 0.95,
      ],
      worldRadius: Math.max(0.24, Math.min(0.88, (s.radius || 0.36) * massScale)),
    }));

    const item = {
      repoId: r.repo_id,
      repo: r,
      pos: [cx, cy, cz],
      scale: massScale,
      selected: r.repo_id === selectedRepoId,
      lobes,
    };
    placedRepos.push(item);
    byId.set(r.repo_id, item);
  }

  const placedCrossEdges = [];
  for (const ce of crossEdges) {
    const a = byId.get(ce.from_repo_id);
    const b = byId.get(ce.to_repo_id);
    if (!a || !b) continue;
    placedCrossEdges.push({
      edge: ce,
      from: a.pos,
      to: b.pos,
    });
  }

  return { repos: placedRepos, crossEdges: placedCrossEdges, radius: Math.max(4.5, ringR + 2.4) };
}





export const GOVERNANCE_WORKSTREAM_PALETTE = Object.freeze({
  dark: [
    [0.788, 0.625, 0.345],
    [0.725, 0.545, 0.295],
    [0.655, 0.555, 0.375],
    [0.585, 0.615, 0.445],
    [0.640, 0.575, 0.485],
  ],
  light: [
    [0.585, 0.435, 0.185],
    [0.535, 0.375, 0.165],
    [0.475, 0.385, 0.225],
    [0.325, 0.465, 0.345],
    [0.465, 0.405, 0.315],
  ],
});

export const GOVERNANCE_STAGE_GRAMMAR = Object.freeze({
  intent_seeded: { label: 'Intent Seeded', rgb: [0.640, 0.585, 0.785], emissive: 0.26 },
  task_created: { label: 'Task Created', rgb: [0.788, 0.643, 0.361], emissive: 0.28 },
  claimed_custody: { label: 'Custody Claimed', rgb: [0.835, 0.695, 0.415], emissive: 0.34 },
  checkpoint_recorded: { label: 'Checkpoint', rgb: [0.765, 0.675, 0.465], emissive: 0.32 },
  decision_gate: { label: 'Decision Gate', rgb: [0.895, 0.845, 0.695], emissive: 0.40 },
  blocked: { label: 'Blocked / Contested', rgb: [0.769, 0.357, 0.357], emissive: 0.44 },
  proof_verified: { label: 'Proof Verified', rgb: [0.306, 0.659, 0.522], emissive: 0.42 },
  proof_stale_or_failed: { label: 'Proof Stale / Failed', rgb: [0.835, 0.525, 0.255], emissive: 0.40 },
  completed: { label: 'Completed', rgb: [0.385, 0.725, 0.585], emissive: 0.34 },
});





export function buildGovernanceTaskDetailLayout(anchorPos, entity, scene, trajectory = null, baseScale = 0.16) {
  const anchor = Array.isArray(anchorPos) ? [...anchorPos] : [0, 0, 0];
  const custodyItems = [];
  const proofItems = [];
  const detailEdges = [];

  if (!entity) {
    return { anchorPos: anchor, custodyItems, proofItems, detailEdges };
  }

  const seenCust = new Set();
  const seenProof = new Set();


  const rawCustody = [];
  for (const cb of trajectory?.custody_bindings || []) {
    const key = cb.binding_canonical_id || `${cb.role}:${cb.agent_id || cb.workspace_id}`;
    if (seenCust.has(key)) continue;
    seenCust.add(key);
    rawCustody.push({
      id: key,
      kind: cb.workspace_id ? 'authoring_binding' : 'agent',
      label: cb.branch || cb.workspace_id || cb.agent_id || cb.role,
      role: cb.role || 'custody',
      status: cb.status || 'active',
      agentId: cb.agent_id || '',
      workspaceId: cb.workspace_id || '',
      leaseGeneration: cb.lease_generation ?? null,
    });
  }
  if (scene && Array.isArray(scene.edges) && Array.isArray(scene.entities)) {
    const byCid = new Map(scene.entities.map((e) => [e.canonical_id, e]));
    for (const ed of scene.edges) {
      if (ed.from_canonical_id !== entity.canonical_id && ed.to_canonical_id !== entity.canonical_id) continue;
      const otherCid = ed.from_canonical_id === entity.canonical_id ? ed.to_canonical_id : ed.from_canonical_id;
      const other = byCid.get(otherCid);
      if (!other) continue;
      const ok = String(other.key?.kind || '');
      if ((ok === 'authoring_binding' || ok === 'agent' || ok === 'decision' || ok === 'approval') && !seenCust.has(other.canonical_id)) {
        seenCust.add(other.canonical_id);
        rawCustody.push({
          id: other.canonical_id,
          kind: ok,
          label: other.label || other.key?.id || ok,
          role: ed.edge_kind || ok,
          status: other.epistemic_state || 'observed',
          agentId: other.fields?.agent_id || (ok === 'agent' ? other.key?.id : ''),
          workspaceId: ok === 'authoring_binding' ? other.key?.id : '',
          leaseGeneration: other.lease_generation ?? null,
        });
      }
      if ((ok === 'task_verification' || ok === 'proof_event' || ok === 'claim') && !seenProof.has(other.canonical_id)) {
        seenProof.add(other.canonical_id);
        proofItems.push({
          id: other.canonical_id,
          kind: ok,
          label: other.label || other.key?.id || ok,
          epistemicState: other.epistemic_state || 'unverified',
          candidateSha: other.candidate_binding?.candidate_sha || '',
          proofApplicability: other.fields?.proof_applicability || (other.epistemic_state === 'verified' ? 'currently_applicable' : other.epistemic_state || 'unverified'),
        });
      }
    }
  }

  for (const m of trajectory?.milestones || []) {
    if (m.stage === 'checkpoint_recorded' || m.stage === 'proof_verified' || m.stage === 'proof_stale_or_failed') {
      const mid = `ms:${m.ordinal_index}:${m.event_id || m.stage}`;
      if (seenProof.has(mid)) continue;
      seenProof.add(mid);
      proofItems.push({
        id: mid,
        kind: m.stage === 'checkpoint_recorded' ? 'checkpoint' : 'proof_artifact',
        label: m.summary || m.event_type || m.stage,
        epistemicState: m.stage === 'proof_verified' ? 'verified' : (m.stage === 'proof_stale_or_failed' ? 'stale' : 'recorded'),
        candidateSha: m.candidate_sha || '',
        proofApplicability: m.proof_applicability || (m.stage === 'proof_verified' ? 'currently_applicable' : 'unverified'),
        streamSeq: m.stream_seq || 0,
      });
    }
  }

  const custR = Math.max(0.46, baseScale * 3.1);
  const placedCustody = rawCustody.slice(0, 12).map((item, idx, arr) => {
    const angle = (idx / Math.max(1, arr.length)) * Math.PI * 2 + 0.35;
    const elev = (idx % 2 === 0 ? 0.14 : -0.10) + (item.kind === 'decision' || item.kind === 'approval' ? 0.22 : 0);
    const pos = [
      anchor[0] + Math.cos(angle) * custR,
      anchor[1] + elev,
      anchor[2] + Math.sin(angle) * custR,
    ];
    detailEdges.push({
      level: 'custody',
      from: anchor,
      to: pos,
      kind: item.kind,
      status: item.status,
    });
    return {
      ...item,
      pos,
      scale: item.kind === 'decision' || item.kind === 'approval' ? [0.068, 0.082, 0.068] : [0.062, 0.056, 0.062],
      rotY: angle,
    };
  });

  const proofR = Math.max(0.76, baseScale * 4.8);
  const placedProofs = proofItems.slice(0, 16).map((item, idx, arr) => {
    const angle = (idx / Math.max(1, arr.length)) * Math.PI * 2 + 0.9;
    const elev = 0.28 + ((idx % 3) - 1) * 0.12;
    const pos = [
      anchor[0] + Math.cos(angle) * proofR,
      anchor[1] + elev,
      anchor[2] + Math.sin(angle) * proofR,
    ];
    detailEdges.push({
      level: 'proof',
      from: anchor,
      to: pos,
      kind: item.kind,
      status: item.epistemicState,
      proofApplicability: item.proofApplicability,
    });
    return {
      ...item,
      pos,
      scale: [0.052, 0.058, 0.052],
      rotY: angle,
    };
  });

  return {
    anchorPos: anchor,
    custodyItems: placedCustody,
    proofItems: placedProofs,
    detailEdges,
  };
}









export function buildDualManifoldComposition(codebaseLayout, governanceLayout, {
  blend = 0.55,
  overlay = null,
  governanceScene = null,
  codebaseScene = null,
  revisionSha = '',
  theme = 'dark',
} = {}) {
  const b = Math.max(0, Math.min(1, Number.isFinite(blend) ? blend : 0.55));
  const pal = theme === 'light' ? CAMBRIDGE_PALETTE.light : CAMBRIDGE_PALETTE.dark;
  const violetSlate = theme === 'light' ? [0.42, 0.37, 0.60] : [0.57, 0.53, 0.74];

  if (b <= 0.12) {
    return {
      mode: 'codebase_only',
      blend: b,
      sep: 0,
      codeYOffset: 0,
      govYOffset: 0,
      codeAlpha: 1.0,
      govAlpha: 0.0,
      govNodes: [],
      govNodeMap: new Map(),
      govEdges: [],
      govRegions: [],
      filaments: [],
      rejectedMismatch: false,
      boundCount: 0,
    };
  }
  if (b >= 0.88) {
    return {
      mode: 'governance_only',
      blend: b,
      sep: 0,
      codeYOffset: 0,
      govYOffset: 0,
      codeAlpha: 0.0,
      govAlpha: 1.0,
      govNodes: [],
      govNodeMap: new Map(),
      govEdges: [],
      govRegions: [],
      filaments: [],
      rejectedMismatch: false,
      boundCount: 0,
    };
  }


  const t = Math.max(0, Math.min(1, (b - 0.12) / 0.76));
  const sep = 0.86 + 0.14 * Math.sin(Math.PI * t);
  const codeYOffset = -1.65 * sep;
  const govYOffset = +1.85 * sep;
  const codeAlpha = Math.max(0.45, Math.min(1.0, 1.12 - t * 0.45));
  const govAlpha = Math.max(0.48, Math.min(1.0, 0.55 + t * 0.45));



  const codeR = Math.max(1.8, codebaseLayout?.bounds?.connectedRadius || 3.0);
  const govR = Math.max(1.2, governanceLayout?.bounds?.connectedRadius || 2.8);
  const xzFit = Math.max(0.55, Math.min(1.18, (codeR * 0.96) / govR));
  const yFlatten = 0.52;

  const mapGovPos = (p) => [
    p[0] * xzFit,
    p[1] * yFlatten + govYOffset,
    p[2] * xzFit,
  ];

  const govNodes = [];
  const govNodeMap = new Map();
  const govByRawId = new Map();
  const govBySourceLoc = new Map();

  for (const nd of governanceLayout?.nodes || []) {
    const pos = mapGovPos(nd.pos || [0, 0, 0]);
    const rec = {
      canonicalId: nd.canonicalId,
      entity: nd.entity,
      pos,
      degree: nd.degree || 0,
      potential: nd.potential || 0,
      regionId: nd.regionId,
      isUnlinked: Boolean(nd.isUnlinked),
      inTopologicalCycle: Boolean(nd.inTopologicalCycle),
      sccSize: nd.sccSize || 0,
    };
    govNodes.push(rec);
    govNodeMap.set(nd.canonicalId, rec);
    const rawId = String(nd.entity?.key?.id || '').trim();
    if (rawId && !govByRawId.has(rawId)) govByRawId.set(rawId, rec);
    const loc = String(nd.entity?.provenance?.source_location || '').trim().toLowerCase();
    if (loc && !govBySourceLoc.has(loc)) govBySourceLoc.set(loc, rec);
  }

  const govRegions = [];
  for (const reg of governanceLayout?.regions || []) {
    if (reg.isUnlinked || !reg.covAxes) continue;
    const c = mapGovPos(reg.covAxes.centroid || reg.centroid || [0, 0, 0]);
    const r = reg.covAxes.radii || [0.5, 0.4, 0.5];
    govRegions.push({
      ...reg,
      dualCenter: c,
      dualRadii: [r[0] * xzFit, Math.max(0.22, r[1] * yFlatten), r[2] * xzFit],
    });
  }

  const govEdges = [];
  for (const ed of governanceLayout?.resolvedEdges || []) {
    const a = govNodeMap.get(ed.from_canonical_id);
    const z = govNodeMap.get(ed.to_canonical_id);
    if (!a || !z || a === z) continue;
    govEdges.push({
      edge: ed,
      from: a.pos,
      to: z.pos,
      fromCanonicalId: ed.from_canonical_id,
      toCanonicalId: ed.to_canonical_id,
    });
  }


  const codeByCompId = new Map();
  const codeRepoScope = String(codebaseScene?.source?.repo_scope || '').trim().toLowerCase();
  const govRepoScope = String(governanceScene?.source?.repo_scope || '').trim().toLowerCase();
  const codeRepoName = String(codebaseScene?.source?.repository_name || '').trim().toLowerCase();
  const govRepoName = String(governanceScene?.source?.repository_name || '').trim().toLowerCase();
  const codeHead = String(codebaseScene?.source?.observed_head_sha || '').trim().toLowerCase();
  const govHead = String(governanceScene?.source?.observed_head_sha || '').trim().toLowerCase();
  const sameHead = Boolean(codeHead && govHead && (codeHead === govHead || codeHead.startsWith(govHead.slice(0, 8)) || govHead.startsWith(codeHead.slice(0, 8))));
  const sameRepoName = Boolean(codeRepoName && govRepoName && codeRepoName === govRepoName);
  const bothExplicitOrgRepo = codeRepoScope.includes('/') && govRepoScope.includes('/');
  const crossRepoConflict = Boolean(
    !sameHead
    && !sameRepoName
    && bothExplicitOrgRepo
    && codeRepoScope !== govRepoScope,
  );

  for (const nd of codebaseLayout?.nodes || []) {
    const cid = nd.canonicalId;
    const compId = String(nd.entity?.key?.id || '').trim();
    const loc = String(nd.entity?.provenance?.source_location || '').trim();
    const pos = [nd.pos[0], nd.pos[1] + codeYOffset, nd.pos[2]];
    const entry = { canonicalId: cid, componentId: compId, entity: nd.entity, pos };
    if (compId) codeByCompId.set(compId, entry);
    if (loc && !codeByCompId.has(loc)) codeByCompId.set(loc, entry);
  }


  const cleanRev = String(revisionSha || codebaseScene?.source?.observed_head_sha || '').trim().toLowerCase();
  const ovRev = String(overlay?.revision_sha || '').trim().toLowerCase();
  let rejectedMismatch = false;
  if (cleanRev && ovRev && cleanRev !== ovRev && !cleanRev.startsWith(ovRev) && !ovRev.startsWith(cleanRev)) {
    rejectedMismatch = true;
  }

  const filaments = [];
  const seenFilaments = new Set();

  const pushFilament = (codeMatch, govMatch, { relationKind, applicability, candidateSha, basis, evidenceRefs, category }) => {
    if (!codeMatch || !govMatch) return;
    const fKey = `${codeMatch.componentId}||${govMatch.canonicalId}||${relationKind}`;
    if (seenFilaments.has(fKey)) return;
    seenFilaments.add(fKey);

    let rgb = pal.brass;
    let filamentRole = 'active_task_custody';
    if (category === 'blocked_stale') {
      rgb = pal.vermilion;
      filamentRole = 'blocked_or_stale';
    } else if (category === 'verified_proof') {
      rgb = pal.sage;
      filamentRole = 'verified_head_proof';
    } else if (category === 'living_spec') {
      rgb = violetSlate;
      filamentRole = 'living_spec';
    }

    const from = codeMatch.pos;
    const to = govMatch.pos;
    const midY = (from[1] + to[1]) * 0.5;
    filaments.push({
      id: `dual_fil:${codeMatch.componentId}:${govMatch.canonicalId}:${relationKind}`,
      codeCanonicalId: codeMatch.canonicalId,
      componentId: codeMatch.componentId,
      govCanonicalId: govMatch.canonicalId,
      govKind: govMatch.entity?.key?.kind || 'governance',
      govLabel: govMatch.entity?.label || govMatch.entity?.key?.id || govMatch.canonicalId,
      relationKind,
      applicability,
      candidateSha: candidateSha || '',
      basis: basis || 'validated_ref',
      evidenceRefs: Array.isArray(evidenceRefs) ? evidenceRefs : [],
      role: filamentRole,
      from,
      c1: [from[0], from[1] + (midY - from[1]) * 0.65, from[2]],
      c2: [to[0], to[1] - (to[1] - midY) * 0.65, to[2]],
      to,
      color: [rgb[0], rgb[1], rgb[2], 0.88 * Math.min(1, 0.55 + 0.55 * sep)],
      emissive: filamentRole === 'blocked_or_stale' ? 0.44 : (filamentRole === 'verified_head_proof' ? 0.38 : 0.30),
      style: filamentRole === 'blocked_or_stale' ? 'double_rail' : 'solid',
    });
  };

  if (!crossRepoConflict) {

    if (!rejectedMismatch && overlay && Array.isArray(overlay.bindings)) {
      for (const bind of overlay.bindings) {
        if (!bind || !bind.component_id) continue;
        const bRev = String(bind.revision_sha || ovRev).trim().toLowerCase();
        if (cleanRev && bRev && cleanRev !== bRev && !cleanRev.startsWith(bRev) && !bRev.startsWith(cleanRev)) {
          continue;
        }
        const codeMatch = codeByCompId.get(bind.component_id);
        if (!codeMatch) continue;
        const proof = String(bind.proof_status || '').toLowerCase();
        const isVerified = proof === 'verified' || proof === 'passed';
        const isBlocked = proof === 'failed' || proof === 'blocked' || proof === 'conflict' || proof === 'stale';

        for (const tid of bind.linked_tasks || []) {
          const gm = govByRawId.get(String(tid).trim());
          if (!gm) continue;
          const gst = String(gm.entity?.epistemic_state || '').toLowerCase();
          const cat = (isBlocked || gst === 'blocked' || gst === 'failed' || gst === 'stale' || gst === 'mismatched_fence')
            ? 'blocked_stale'
            : (isVerified ? 'verified_proof' : 'active_task');
          pushFilament(codeMatch, gm, {
            relationKind: 'task_governs_component',
            applicability: isVerified ? 'current_verified' : (isBlocked ? 'blocked_or_stale' : 'current_bound'),
            candidateSha: bRev,
            basis: 'validated_ref',
            evidenceRefs: [`task:${tid}`, `rev:${bRev.slice(0, 8)}`],
            category: cat,
          });
        }

        for (const sp of bind.linked_specs || []) {
          const spLow = String(sp || '').trim().toLowerCase();
          let gm = govBySourceLoc.get(spLow) || govByRawId.get(String(sp || '').trim()) || null;
          if (!gm && spLow) {
            for (const [loc, cand] of govBySourceLoc.entries()) {
              if (loc.endsWith('/' + spLow) || spLow.endsWith('/' + loc)) {
                gm = cand;
                break;
              }
            }
          }
          if (!gm) continue;
          pushFilament(codeMatch, gm, {
            relationKind: 'spec_governs_component',
            applicability: isVerified ? 'current_verified' : 'authored_spec',
            candidateSha: bRev,
            basis: 'validated_ref',
            evidenceRefs: [String(sp)],
            category: isBlocked ? 'blocked_stale' : 'living_spec',
          });
        }
      }
    }



    const govSceneEntities = new Map((governanceScene?.entities || []).map((e) => [e.canonical_id, e]));
    for (const ed of governanceScene?.edges || []) {
      if (!ed || !ed.from_canonical_id || !ed.to_canonical_id) continue;
      if (ed.basis === 'inferred_ref' && (!Array.isArray(ed.evidence_refs) || ed.evidence_refs.length === 0)) {
        continue;
      }
      const fromEnt = govSceneEntities.get(ed.from_canonical_id);
      const toEnt = govSceneEntities.get(ed.to_canonical_id);
      if (!fromEnt || !toEnt) continue;
      let govEnt = null;
      let srcEnt = null;
      if (fromEnt.key?.kind === 'source_component' && toEnt.key?.kind !== 'source_component') {
        srcEnt = fromEnt; govEnt = toEnt;
      } else if (toEnt.key?.kind === 'source_component' && fromEnt.key?.kind !== 'source_component') {
        srcEnt = toEnt; govEnt = fromEnt;
      } else {
        continue;
      }
      if (govEnt.key?.repo_scope && srcEnt.key?.repo_scope && govEnt.key.repo_scope !== srcEnt.key.repo_scope) {
        continue;
      }
      const codeMatch = codeByCompId.get(srcEnt.key?.id);
      const govMatch = govNodeMap.get(govEnt.canonical_id);
      if (!codeMatch || !govMatch) continue;

      const gk = String(govEnt.key?.kind || '');
      const gst = String(govEnt.epistemic_state || '').toLowerCase();
      const candSha = String(govEnt.candidate_binding?.candidate_sha || srcEnt.fields?.selected_rev || cleanRev || '');
      const shaMismatch = Boolean(cleanRev && candSha && !candSha.toLowerCase().startsWith(cleanRev.slice(0, 8)) && !cleanRev.startsWith(candSha.toLowerCase().slice(0, 8)));

      let cat = 'active_task';
      let app = 'current_bound';
      if (shaMismatch || gst === 'blocked' || gst === 'failed' || gst === 'stale' || gst === 'contradictory' || gst === 'mismatched_fence') {
        cat = 'blocked_stale';
        app = shaMismatch ? 'stale_candidate' : gst;
      } else if (gst === 'verified' || (gk === 'task_verification' && gst === 'verified')) {
        cat = 'verified_proof';
        app = 'current_verified';
      } else if (gk === 'spec_doc' || gk === 'living_spec' || gk === 'governance_artifact' || ed.edge_kind === 'spec_governs_component') {
        cat = 'living_spec';
        app = 'authored_spec';
      }
      pushFilament(codeMatch, govMatch, {
        relationKind: ed.edge_kind || 'governs_component',
        applicability: app,
        candidateSha: candSha,
        basis: ed.basis || 'validated_ref',
        evidenceRefs: ed.evidence_refs || [],
        category: cat,
      });
    }
  }



  const rolePriority = { verified_head_proof: 4, blocked_or_stale: 3, active_task_custody: 2, living_spec: 1 };
  filaments.sort((a, b) =>
    ((rolePriority[b.role] || 0) - (rolePriority[a.role] || 0))
    || (a.componentId < b.componentId ? -1 : (a.componentId > b.componentId ? 1 : 0))
    || (a.govCanonicalId < b.govCanonicalId ? -1 : 1),
  );
  const boundedFilaments = filaments.slice(0, 36);

  return {
    mode: 'dual_manifold',
    blend: b,
    sep,
    codeYOffset,
    govYOffset,
    codeAlpha,
    govAlpha,
    govNodes,
    govNodeMap,
    govEdges,
    govRegions,
    filaments: boundedFilaments,
    totalEvidenceFilaments: filaments.length,
    rejectedMismatch,
    boundCount: boundedFilaments.length,
  };
}




export function computeDualManifoldFocalBlast(codeEdges, govEdges, dualComposition, focusCanonicalId) {
  const result = {
    focusCanonicalId: focusCanonicalId || null,
    focusStratum: 'codebase',
    codeUpstream: new Set(),
    codeDownstream1: new Set(),
    codeDownstream2: new Set(),
    govConnected: new Set(),
    govBlockers: new Set(),
    activeFilamentIds: new Set(),
  };
  if (!focusCanonicalId || !dualComposition || (dualComposition.mode !== 'dual_manifold' && dualComposition.mode !== 'unified_battlespace')) {
    return result;
  }
  const inGov = dualComposition.govNodeMap?.has(focusCanonicalId);
  result.focusStratum = inGov ? 'governance' : 'codebase';

  if (!inGov) {
    const codeBlast = computeFocalBlastRadius(codeEdges || [], focusCanonicalId);
    for (const id of codeBlast.upstreamProviders) result.codeUpstream.add(id);
    for (const id of codeBlast.downstream1Hop) result.codeDownstream1.add(id);
    for (const id of codeBlast.downstream2Hop) result.codeDownstream2.add(id);
    const codeScope = new Set([focusCanonicalId, ...codeBlast.upstreamProviders, ...codeBlast.downstream1Hop]);
    for (const fil of dualComposition.filaments || []) {
      if (codeScope.has(fil.codeCanonicalId)) {
        result.activeFilamentIds.add(fil.id);
        result.govConnected.add(fil.govCanonicalId);
      }
    }

    const seedGov = new Set(result.govConnected);
    for (const ed of govEdges || []) {
      if (seedGov.has(ed.from_canonical_id)) {
        result.govConnected.add(ed.to_canonical_id);
        if (ed.edge_kind === 'depends_on' || ed.edge_kind === 'blocked_by') result.govBlockers.add(ed.to_canonical_id);
      }
      if (seedGov.has(ed.to_canonical_id)) {
        result.govConnected.add(ed.from_canonical_id);
        if (ed.edge_kind === 'blocks') result.govBlockers.add(ed.from_canonical_id);
      }
    }
  } else {
    const govBlast = computeFocalBlastRadius(govEdges || [], focusCanonicalId);
    result.govConnected.add(focusCanonicalId);
    for (const id of govBlast.upstreamProviders) {
      result.govConnected.add(id);
      result.govBlockers.add(id);
    }
    for (const id of govBlast.downstream1Hop) result.govConnected.add(id);
    for (const fil of dualComposition.filaments || []) {
      if (result.govConnected.has(fil.govCanonicalId)) {
        result.activeFilamentIds.add(fil.id);
        result.codeDownstream1.add(fil.codeCanonicalId);
        const cb = computeFocalBlastRadius(codeEdges || [], fil.codeCanonicalId);
        for (const u of cb.upstreamProviders) result.codeUpstream.add(u);
        for (const d1 of cb.downstream1Hop) result.codeDownstream1.add(d1);
      }
    }
  }
  return result;
}





export function buildGovernanceSpacetimeLayout(anchorPos, trajectory, {
  scaleMode = 'stream_seq',
  selectedIndex = -1,
  axisSpan = 7.4,
} = {}) {
  const anchor = Array.isArray(anchorPos) ? [...anchorPos] : [0, 0, 0];
  const milestones = Array.isArray(trajectory?.milestones) ? trajectory.milestones : [];
  const n = milestones.length;
  const selIdx = selectedIndex >= 0 && selectedIndex < n ? selectedIndex : Math.max(0, n - 1);
  const startX = anchor[0] - axisSpan * 0.5;
  const endX = anchor[0] + axisSpan * 0.5;


  const mode = scaleMode === 'event_time' ? 'event_time' : 'stream_seq';
  const seqs = milestones.map((m) => Number(m.stream_seq || 0));
  const hasPositiveSeqs = seqs.filter((s) => s > 0).length >= 2;
  const times = milestones.map((m) => {
    const t = Date.parse(m.event_ts || '');
    return Number.isFinite(t) ? t : null;
  });
  const validTimes = times.filter((t) => t !== null);
  const hasValidTimes = validTimes.length >= 2 && Math.max(...validTimes) > Math.min(...validTimes);

  const placedMilestones = milestones.map((m, idx) => {
    let t = n <= 1 ? 0.5 : idx / (n - 1);
    if (mode === 'stream_seq' && hasPositiveSeqs && m.stream_seq > 0) {
      const posSeqs = seqs.filter((s) => s > 0);
      const minS = Math.min(...posSeqs);
      const maxS = Math.max(...posSeqs);
      if (maxS > minS) {
        t = 0.06 + 0.88 * ((m.stream_seq - minS) / (maxS - minS));
      }
    } else if (mode === 'event_time' && hasValidTimes && times[idx] !== null) {
      const minT = Math.min(...validTimes);
      const maxT = Math.max(...validTimes);
      t = 0.06 + 0.88 * ((times[idx] - minT) / (maxT - minT));
    }
    const x = startX + t * axisSpan;
    const grammar = GOVERNANCE_STAGE_GRAMMAR[m.stage] || GOVERNANCE_STAGE_GRAMMAR.checkpoint_recorded;
    const isGap = m.continuity === 'missing_event_gap';
    const radius = m.stage === 'proof_verified' || m.stage === 'decision_gate' ? 0.44 : (m.stage === 'blocked' ? 0.42 : 0.36);
    const thickness = m.stage === 'completed' || m.stage === 'proof_verified' ? 0.14 : 0.10;
    return {
      index: idx,
      t,
      pos: [x, anchor[1], anchor[2]],
      radius,
      thickness,
      selected: idx === selIdx,
      isGap,
      grammar,
      milestone: m,
    };
  });


  const continuousSegments = [];
  const gapBreaks = [];
  for (let i = 1; i < placedMilestones.length; i++) {
    const prev = placedMilestones[i - 1];
    const cur = placedMilestones[i];
    if (cur.isGap || prev.isGap) {
      gapBreaks.push({
        from: prev.pos,
        to: cur.pos,
        fromIndex: i - 1,
        toIndex: i,
        reason: 'missing_event_gap',
      });
    } else {
      continuousSegments.push({
        from: prev.pos,
        to: cur.pos,
        fromIndex: i - 1,
        toIndex: i,
        rgb: cur.grammar.rgb,
      });
    }
  }


  const intersections = Array.isArray(trajectory?.code_intersections) ? trajectory.code_intersections : [];
  const codeAnchors = intersections.map((ci, idx) => {
    const frac = intersections.length <= 1 ? 0.5 : (0.18 + 0.64 * (idx / (intersections.length - 1)));
    const cx = startX + frac * axisSpan;
    const cy = anchor[1] - 1.48;
    const cz = anchor[2] + (idx % 2 === 0 ? 0.28 : -0.28);
    return {
      index: idx,
      intersection: ci,
      pos: [cx, cy, cz],
      anchorPos: placedMilestones[selIdx]?.pos || anchor,
    };
  });

  return {
    axisDomain: 'governance_stream',
    axisLabel: mode === 'event_time' ? 'Governance Event Time' : 'Governance Stream Seq',
    scaleMode: mode,
    subjectCanonicalId: trajectory?.subject_canonical_id || '',
    subjectKind: trajectory?.subject_kind || '',
    subjectLabel: trajectory?.subject_label || '',
    anchorPos: anchor,
    axisStart: [startX, anchor[1], anchor[2]],
    axisEnd: [endX, anchor[1], anchor[2]],
    axisSpan,
    milestones: placedMilestones,
    continuousSegments,
    gapBreaks,
    codeAnchors,
    coverage: trajectory?.coverage || { total_events_observed: 0, truncated: false, unavailable_reason: '' },
  };
}






export function buildAmnionObservationContext({
  scale = 'repository',
  repository = '',
  perspective = 'codebase',
  dimensions = { structure: true, flow: false, volume: false, governance: false, time: false },
  governanceBlend = 0.75,
  subjectRef = null,
  subjectStats = null,
  symbolAnchor = null,
  spacetimeSlice = null,
  spacetimeTrajectory = null,
  governanceTrajectory = null,
  governanceSpacetimeMilestone = null,
  dualIntersection = null,
  abCompare = null,
  governanceBinding = null,
  blastRadius = null,
  ecosystemRepos = [],
  runtimeCapabilities = null,
} = {}) {
  const composedDimensions = Object.entries(dimensions || {})
    .filter(([, on]) => Boolean(on))
    .map(([k]) => k);
  if (!composedDimensions.includes('structure')) composedDimensions.unshift('structure');

  const isGovernanceEntity = Boolean(
    perspective === 'governance'
    || dualIntersection
    || governanceSpacetimeMilestone
    || (subjectRef?.kind && subjectRef.kind !== 'source_component' && subjectRef.kind !== 'file' && subjectRef.kind !== 'symbol'),
  );

  const parts = [];
  if (scale === 'ecosystem') {
    parts.push(`Ecosystem Constellation (${ecosystemRepos.length} discovered repositories)`);
  } else if (dualIntersection) {
    parts.push(repository || 'Repository');
    parts.push(`Dual-Manifold Intersection: ${dualIntersection.govLabel} <-> ${dualIntersection.componentId}`);
    parts.push(`${dualIntersection.applicability || 'bound'}${dualIntersection.candidateSha ? ` @ ${dualIntersection.candidateSha.slice(0, 8)}` : ''}`);
  } else if (governanceSpacetimeMilestone) {
    const ms = governanceSpacetimeMilestone.milestone || governanceSpacetimeMilestone;
    const gr = GOVERNANCE_STAGE_GRAMMAR[ms.stage] || { label: ms.stage || 'Milestone' };
    parts.push(repository || 'Repository');
    parts.push(`${governanceTrajectory?.subject_label || subjectRef?.label || 'Governance Subject'}`);
    parts.push(`Governance Spacetime: ${gr.label}${ms.stream_seq > 0 ? ` (seq ${ms.stream_seq})` : ''}`);
  } else {
    parts.push(repository || 'Repository');
    if (symbolAnchor?.name) {
      parts.push(`${symbolAnchor.kind || 'symbol'} ${symbolAnchor.name} (${symbolAnchor.file_path}:${symbolAnchor.line})`);
    } else if (subjectRef?.label || subjectRef?.id) {
      parts.push(subjectRef.label || subjectRef.id);
    }
  }

  if (!dualIntersection && !governanceSpacetimeMilestone) {
    if (spacetimeSlice?.slice) {
      const sl = spacetimeSlice.slice;
      const grammar = SPACETIME_EVENT_GRAMMAR[sl.event_kind] || { label: sl.event_kind || 'Slice' };
      const obsCount = (sl.observed_dependents || []).length;
      const potCount = (sl.potential_dependents || []).length;
      const symDelta = (sl.changed_symbols || []).length;
      const evDesc = symDelta > 0 ? `${grammar.label}: ${symDelta} symbol changes` : grammar.label;
      parts.push(`Spacetime Slice ${sl.short_sha || ''} (${evDesc})`);
      parts.push(`${obsCount} witnessed / ${potCount} untouched`);
      if (!sl.is_head) parts.push('Historical Read-Only');
    } else if (governanceBinding) {
      parts.push(`Governance: ${governanceBinding.proof_status || governanceBinding.status || 'bound'} @ ${String(governanceBinding.revision_sha || '').slice(0, 8)}`);
    } else if (scale !== 'ecosystem') {
      parts.push(`${String(scale || 'repository').toUpperCase()} scale`);
    }
  }


  const st = subjectStats || {};
  let briefLabels = {
    position: 'Position',
    evolution: 'Evolution',
    governance: 'Governance',
    impact: 'Impact',
  };
  let positionText = '';
  let evolutionText = '';
  let governanceText = '';
  let impactText = '';

  if (isGovernanceEntity && scale !== 'ecosystem' && !spacetimeSlice?.slice) {
    briefLabels = {
      position: 'Authority & Posture',
      evolution: 'Lifecycle Trajectory',
      governance: 'Code Intersection',
      impact: 'Proof Applicability',
    };

    if (dualIntersection) {
      positionText = `${dualIntersection.govKind} ${dualIntersection.govLabel} governing ${dualIntersection.componentId} (${dualIntersection.relationKind}, basis ${dualIntersection.basis})`;
      const evRefs = (dualIntersection.evidenceRefs || []).slice(0, 3).join(', ');
      evolutionText = `Cross-world evidence binding${evRefs ? ` (${evRefs})` : ''} · Dual-Manifold blend ${Math.round((Number(governanceBlend) || 0.55) * 100)}%`;
      governanceText = `Exact linked module: ${dualIntersection.componentId}${dualIntersection.candidateSha ? ` @ ${dualIntersection.candidateSha.slice(0, 8)}` : ''}`;
      impactText = dualIntersection.applicability === 'current_verified'
        ? `Head-bound verified proof active on ${dualIntersection.componentId}`
        : `Applicability: ${dualIntersection.applicability || 'unverified'} (never promoted to false green)`;
    } else {
      const traj = governanceTrajectory || null;
      const kind = traj?.subject_kind || subjectRef?.kind || 'governance_record';
      const auth = traj?.authority || st.authority || 'authoritative_operational';
      const epState = traj?.epistemic_state || st.epistemicState || 'observed';
      const custodyList = Array.isArray(traj?.custody_bindings) ? traj.custody_bindings : [];
      const activeCust = custodyList.find((c) => c.status === 'active') || custodyList[0] || null;
      const custText = activeCust
        ? `custody ${activeCust.agent_id || activeCust.workspace_id} (${activeCust.status})`
        : (st.primaryCustody ? `custody ${st.primaryCustody}` : 'unclaimed / no active lease');
      positionText = `${kind} · ${auth} · status ${epState} · ${custText}`;

      if (governanceSpacetimeMilestone) {
        const ms = governanceSpacetimeMilestone.milestone || governanceSpacetimeMilestone;
        const gr = GOVERNANCE_STAGE_GRAMMAR[ms.stage] || { label: ms.stage };
        const gapNote = ms.continuity === 'missing_event_gap' ? ' · missing_event_gap disclosed' : ' · verified_sequence';
        evolutionText = `${gr.label}${ms.stream_seq > 0 ? ` @ seq ${ms.stream_seq}` : ''} · ${ms.summary || ms.event_type || ''}${gapNote}`;
      } else if (traj) {
        const msCount = (traj.milestones || []).length;
        const evCount = Number(traj.coverage?.total_events_observed || 0);
        const blkCount = (traj.blocking_chain || []).filter((b) => b.direction === 'upstream_blocker').length;
        const gapNote = traj.coverage?.unavailable_reason ? ` · ${traj.coverage.unavailable_reason}` : '';
        evolutionText = `${msCount} milestones (${evCount} observed events) · ${blkCount} upstream blockers${gapNote}`;
      } else {
        evolutionText = `Observed in canonical governance manifold (deg ${Number(st.degree || 0)})${st.regionLabel ? ` · workstream ${st.regionLabel}` : ''}`;
      }

      const codeInts = Array.isArray(traj?.code_intersections) ? traj.code_intersections : [];
      if (codeInts.length > 0) {
        const rendered = codeInts.slice(0, 3).map((ci) => `${ci.component_id}${ci.candidate_sha ? ` @ ${ci.candidate_sha.slice(0, 8)}` : ''}`).join(', ');
        governanceText = `${codeInts.length} evidence-grounded module${codeInts.length === 1 ? '' : 's'}: ${rendered}`;
      } else {
        governanceText = 'No direct code intersection recorded';
      }

      const verMs = (traj?.milestones || []).find((m) => m.stage === 'proof_verified');
      const staleMs = (traj?.milestones || []).find((m) => m.stage === 'proof_stale_or_failed');
      if (verMs && !staleMs) {
        impactText = `Head-bound verified (${verMs.proof_applicability || 'currently_applicable'}${verMs.candidate_sha ? ` @ ${verMs.candidate_sha.slice(0, 8)}` : ''})`;
      } else if (staleMs || epState === 'stale' || epState === 'failed' || epState === 'blocked' || epState === 'mismatched_fence') {
        impactText = `Not currently head-verified: ${staleMs?.proof_applicability || epState} (honest non-green posture)`;
      } else {
        impactText = `Unverified / claimed-only posture (${st.proofPosture || epState}; requires head-bound validation proof)`;
      }
    }
  } else {
    if (scale === 'ecosystem') {
      const totalMods = (ecosystemRepos || []).reduce((acc, r) => acc + Number(r.module_count || 0), 0);
      const totalCommits = (ecosystemRepos || []).reduce((acc, r) => acc + Number(r.governed_commit_count || 0), 0);
      positionText = `${ecosystemRepos.length} discovered repositories · ${totalMods} observed modules · ${totalCommits} governed commits`;
    } else if (symbolAnchor?.name) {
      positionText = `${symbolAnchor.visibility || 'internal'} ${symbolAnchor.kind || 'symbol'} in ${symbolAnchor.file_path}:${symbolAnchor.line}${st.regionLabel ? ` · region ${st.regionLabel}` : ''}`;
    } else if (subjectRef?.id) {
      const role = st.centralityRole || 'observed node';
      const massParts = [];
      if (st.regionLabel) massParts.push(`region ${st.regionLabel}`);
      if (Number(st.fileCount) > 0) massParts.push(`${st.fileCount} files`);
      if (Number(st.sourceBytes) > 0) massParts.push(`${(st.sourceBytes / 1024).toFixed(1)} KB`);
      if (Number(st.interfaceCount) > 0) massParts.push(`${st.interfaceCount} interfaces`);
      positionText = `${role} (deg ${Number(st.degree || 0)})${massParts.length ? ' · ' + massParts.join(' · ') : ''}`;
    } else {
      positionText = `${repository || 'Repository'} (${perspective} perspective) · ${Number(st.moduleCount || 0)} modules across ${Number(st.regionCount || 0)} regions`;
    }

    if (spacetimeSlice?.slice) {
      const sl = spacetimeSlice.slice;
      const traj = spacetimeTrajectory || {};
      const slices = Array.isArray(traj.slices) ? traj.slices : [];
      const birthSha = slices[0]?.short_sha || sl.short_sha || '';
      const ifaceChanges = slices.filter((x) => x.event_kind === 'interface_change').length;
      const structChanges = slices.filter((x) => x.event_kind === 'structural_change').length;
      const coNames = (traj.co_evolution_tracks || []).map((t) => t.component_id);
      if (sl.continuity_from_prev === 'derived_ambiguous_split' || sl.continuity_from_prev === 'missing_or_gap') {
        evolutionText = `Lineage break (${sl.continuity_from_prev}) at ${sl.short_sha} · ${sl.correspondence_note || 'open continuity boundary'}`;
      } else if (Number(traj.unchanged_span_commits || 0) >= 5 && sl.event_kind === 'unchanged_checkpoint') {
        evolutionText = `Invariant across ${traj.unchanged_span_commits} consecutive governed commits${traj.unchanged_blob_sha ? ` (blob ${traj.unchanged_blob_sha.slice(0, 8)})` : ''}`;
      } else {
        evolutionText = `Origin ${birthSha} · ${ifaceChanges} interface / ${structChanges} structural changes${coNames.length ? ` · co-evolves with ${coNames.join(', ')}` : ''}`;
      }
    } else if (st.revisionShortSha) {
      evolutionText = `Revision ${st.revisionShortSha} (${st.isHistorical ? 'historical read-only' : 'pinned HEAD'}) · ${Number(st.governedCommitCount || 0)} governed commits from anchor ${st.anchorShortSha || 'genesis'}`;
    } else {
      evolutionText = `${Number(st.governedCommitCount || 0)} observed commits in active scope`;
    }

    const sliceGov = spacetimeSlice?.slice?.governance_binding || null;
    if (sliceGov) {
      const posture = sliceGov.proof_verdict === 'verified' && sliceGov.status === 'current'
        ? 'verified current'
        : `${sliceGov.status || 'unlinked'} / ${sliceGov.proof_verdict || 'unverified'}`;
      const checks = `${sliceGov.passed_checks || 0} passed, ${sliceGov.failed_checks || 0} failed, ${sliceGov.unavailable_checks || 0} unavailable`;
      governanceText = `Slice proof: ${posture} (${checks})${sliceGov.open_claims?.length ? ` · ${sliceGov.open_claims.length} open claims` : ''}`;
    } else if (governanceBinding) {
      const specs = (governanceBinding.linked_specs || []).length;
      const tasks = (governanceBinding.linked_tasks || []).length;
      const pStatus = governanceBinding.proof_status || governanceBinding.status || 'unverified';
      governanceText = `Revision-bound @ ${String(governanceBinding.revision_sha || '').slice(0, 8)} · ${specs} living specs · ${tasks} tasks · proof ${pStatus}`;
    } else if (st.proofPosture) {
      governanceText = `Observed posture: ${st.proofPosture}${st.cycleMember ? ' · circular dependency flagged' : ''}${st.unlinkedGovernance ? ' · no revision-bound governance proof' : ''}`;
    } else {
      governanceText = 'Read-only structural observation (no unverified claims assumed)';
    }

    if (spacetimeSlice?.slice) {
      const sl = spacetimeSlice.slice;
      const traj = spacetimeTrajectory || {};
      const obsCnt = (sl.observed_dependents || []).length;
      const potCnt = (sl.potential_dependents || []).length;
      const untouchedTrackNames = (traj.untouched_static_tracks || []).slice(0, 2).map((t) => t.component_id);
      impactText = `${obsCnt} witnessed co-modified vs ${potCnt} untouched static dependents${untouchedTrackNames.length ? ` (untouched: ${untouchedTrackNames.join(', ')})` : ''}`;
    } else if (blastRadius) {
      const up = blastRadius.upstreamCount || 0;
      const d1 = blastRadius.downstream1Count || 0;
      const d2 = blastRadius.downstream2Count || 0;
      impactText = `${up} upstream providers · ${d1} direct 1-hop dependents · ${d2} 2-hop potential reach (static, not runtime causality)`;
    } else {
      impactText = 'Select any module, file, or symbol (or press D to Dissect) to illuminate 1-hop direct vs 2-hop potential reach';
    }
  }

  const brief = {
    position: positionText,
    evolution: evolutionText,
    governance: governanceText,
    impact: impactText,
    labels: briefLabels,
  };

  const actions = [];
  const targetName = dualIntersection?.govLabel || subjectRef?.label || subjectRef?.id || spacetimeSlice?.componentId || repository || 'this subject';
  if (isGovernanceEntity && scale !== 'ecosystem' && !spacetimeSlice?.slice) {
    actions.push({
      id: 'trace_blocker_chain',
      label: 'Trace blocker chain',
      prompt: `Trace the exact upstream blockers, custody leases, and downstream blocked dependents for ${targetName} in ${repository || 'this repository'}, preserving missing-event disclosures.`,
    });
    const firstComp = dualIntersection?.componentId || governanceTrajectory?.code_intersections?.[0]?.component_id || '';
    if (firstComp) {
      actions.push({
        id: 'inspect_governed_code',
        label: `Inspect governed code (${firstComp})`,
        componentId: firstComp,
        candidateSha: dualIntersection?.candidateSha || governanceTrajectory?.code_intersections?.[0]?.candidate_sha || '',
        prompt: `Inspect the evidence-grounded code intersection between ${targetName} and module ${firstComp}, comparing candidate commit state against current HEAD.`,
      });
    } else {
      actions.push({
        id: 'inspect_governed_code',
        label: 'Inspect governed code',
        prompt: `Identify whether ${targetName} has any evidence-grounded code intersections in ${repository || 'this repository'} without fabricating unverified links.`,
      });
    }
    if (!governanceSpacetimeMilestone) {
      actions.push({
        id: 'open_governance_spacetime',
        label: 'Open Governance Spacetime',
        subjectCanonicalId: dualIntersection?.govCanonicalId || subjectRef?.canonical_id || '',
        prompt: `Review the complete Decapod governance milestone timeline and proof applicability for ${targetName}.`,
      });
    }
    actions.push({
      id: 'propose_fresh_intent',
      label: 'Propose fresh governed intent',
      prompt: `Draft a fresh governed intent proposal informed by ${targetName} in ${repository || 'this repository'} targeting current accepted HEAD.`,
    });
  } else if (spacetimeSlice?.slice) {
    const sl = spacetimeSlice.slice;
    const sha = sl.short_sha || String(sl.commit_sha || '').slice(0, 8);
    if (sl.event_kind === 'derived_ambiguous_split' || sl.continuity_from_prev === 'derived_ambiguous_split') {
      actions.push({
        id: 'inspect_discontinuity',
        label: `Inspect lineage break @ ${sha}`,
        prompt: `Explain the lineage break and correspondence evidence for ${spacetimeSlice.componentId} at commit ${sha}, without inventing rename certainty.`,
      });
    } else {
      actions.push({
        id: 'analyze_coevolution',
        label: 'Analyze co-change coupling',
        prompt: `Analyze the witnessed co-change coupling for ${spacetimeSlice.componentId} at commit ${sha}, contrasting co-modified siblings against untouched static dependents.`,
      });
    }
    actions.push({
      id: 'audit_proof_gap',
      label: 'Audit proof gap',
      prompt: `Audit the revision-bound governance and proof gap for ${spacetimeSlice.componentId} at ${sha}, distinguishing verified current evidence from historical or unverified claims.`,
    });
    if (!sl.is_head) {
      actions.push({
        id: 'propose_fresh_intent',
        label: 'Propose fresh current governed intent',
        prompt: `Using historical slice ${sha} of ${spacetimeSlice.componentId} as context, draft a fresh governed intent proposal targeting current accepted HEAD.`,
      });
    }
  } else if (symbolAnchor?.name) {
    actions.push({
      id: 'explain_symbol',
      label: `Explain ${symbolAnchor.kind || 'symbol'} ${symbolAnchor.name} & static coupling`,
      prompt: `Analyze the contract, static references, and blast radius of ${symbolAnchor.kind || 'symbol'} ${symbolAnchor.name} at ${symbolAnchor.file_path}:${symbolAnchor.line}, separating 1-hop direct dependents from 2-hop potential reach.`,
    });
    actions.push({
      id: 'audit_proof_gap',
      label: 'Audit proof gap',
      prompt: `Audit the revision-bound governance specs, tasks, and proof coverage for ${symbolAnchor.file_path}:${symbolAnchor.line} (${symbolAnchor.name}).`,
    });
    actions.push({
      id: 'propose_fresh_intent',
      label: 'Propose fresh current governed intent',
      prompt: `Draft a fresh current governed intent proposal anchored to ${symbolAnchor.kind || 'symbol'} ${symbolAnchor.name} (${symbolAnchor.file_path}:${symbolAnchor.line}) targeting current accepted HEAD.`,
    });
  } else if (scale === 'ecosystem') {
    actions.push({
      id: 'compare_ecosystem',
      label: 'Compare ecosystem posture',
      prompt: `Compare architectural scale, modularity, and observed governance posture across the ${ecosystemRepos.length} discovered repositories (${ecosystemRepos.map((r) => r.name || r.repo_id).join(', ')}).`,
    });
    actions.push({
      id: 'audit_proof_gap',
      label: 'Audit proof gap',
      prompt: `Audit cross-repository proof gaps and unverified claims across ${ecosystemRepos.map((r) => r.name || r.repo_id).join(', ')}.`,
    });
  } else {
    actions.push({
      id: 'analyze_coevolution',
      label: 'Analyze co-change coupling',
      prompt: `Analyze structural coupling, upstream providers, and direct 1-hop versus 2-hop potential dependents for ${targetName}.`,
    });
    actions.push({
      id: 'audit_proof_gap',
      label: 'Audit proof gap',
      prompt: `Audit the revision-bound living specs, active tasks, and proof gaps for ${targetName} in ${repository || 'this repository'}.`,
    });
    actions.push({
      id: 'propose_fresh_intent',
      label: 'Propose fresh current governed intent',
      prompt: `Draft a fresh current governed intent proposal for ${targetName} in ${repository || 'this repository'} targeting current accepted HEAD.`,
    });
  }

  return {
    scale,
    repository,
    perspective,
    isGovernanceContext: isGovernanceEntity,
    composedDimensions,
    governanceBlend: Number(governanceBlend) || 0,
    subjectRef: subjectRef || null,
    symbolAnchor: symbolAnchor || null,
    spacetimeSlice: spacetimeSlice || null,
    governanceSpacetimeMilestone: governanceSpacetimeMilestone || null,
    dualIntersection: dualIntersection || null,
    abCompare: abCompare || null,
    governanceBinding: governanceBinding || null,
    runtimeCapabilities: runtimeCapabilities || null,
    summaryLine: parts.filter(Boolean).join(' · '),
    brief,
    actions,
  };
}






export function buildUnifiedOperationalBattlespace(codebaseLayout, governanceLayout, {
  blend = 0.55,
  overlay = null,
  governanceScene = null,
  codebaseScene = null,
  revisionSha = '',
  theme = 'dark',
  terrainMesh = null,
  renderPosMap = null,
} = {}) {
  const b = Math.max(0, Math.min(1, Number.isFinite(blend) ? blend : 0.55));
  const pal = theme === 'light' ? CAMBRIDGE_PALETTE.light : CAMBRIDGE_PALETTE.dark;
  const violetSlate = theme === 'light' ? [0.42, 0.37, 0.60] : [0.57, 0.53, 0.74];

  if (b <= 0.12) {
    return {
      mode: 'codebase_only',
      stackedPlanes: false,
      blend: b,
      codeYOffset: 0,
      govYOffset: 0,
      codeAlpha: 1.0,
      govAlpha: 0.0,
      surveyPerimeters: [],
      commandRings: [],
      proofSeals: [],
      blockerStruts: [],
      trajectoryArcs: [],
      stagingApron: [],
      stagingSectors: [],
      compoundOperationalStates: new Map(),
      govNodes: [],
      govNodeMap: new Map(),
      govEdges: [],
      govRegions: [],
      filaments: [],
      rejectedMismatch: false,
      boundCount: 0,
    };
  }
  if (b >= 0.88) {
    return {
      mode: 'governance_only',
      stackedPlanes: false,
      blend: b,
      codeYOffset: 0,
      govYOffset: 0,
      codeAlpha: 0.0,
      govAlpha: 1.0,
      surveyPerimeters: [],
      commandRings: [],
      proofSeals: [],
      blockerStruts: [],
      trajectoryArcs: [],
      stagingApron: [],
      stagingSectors: [],
      compoundOperationalStates: new Map(),
      govNodes: [],
      govNodeMap: new Map(),
      govEdges: [],
      govRegions: [],
      filaments: [],
      rejectedMismatch: false,
      boundCount: 0,
    };
  }

  const t = Math.max(0, Math.min(1, (b - 0.12) / 0.76));
  const codeAlpha = Math.max(0.76, Math.min(1.0, 1.04 - t * 0.16));
  const govAlpha = Math.max(0.58, Math.min(1.0, 0.64 + t * 0.36));

  const groundY = (x, z, fallbackY = 0) => (
    terrainMesh ? sampleTerrainElevation(terrainMesh, x, z) : fallbackY
  );


  const codeRepoScope = String(codebaseScene?.source?.repo_scope || '').trim().toLowerCase();
  const govRepoScope = String(governanceScene?.source?.repo_scope || '').trim().toLowerCase();
  const codeRepoName = String(codebaseScene?.source?.repository_name || '').trim().toLowerCase();
  const govRepoName = String(governanceScene?.source?.repository_name || '').trim().toLowerCase();
  const codeHead = String(codebaseScene?.source?.observed_head_sha || '').trim().toLowerCase();
  const govHead = String(governanceScene?.source?.observed_head_sha || '').trim().toLowerCase();
  const sameHead = Boolean(codeHead && govHead && (codeHead === govHead || codeHead.startsWith(govHead.slice(0, 8)) || govHead.startsWith(codeHead.slice(0, 8))));
  const sameRepoName = Boolean(codeRepoName && govRepoName && codeRepoName === govRepoName);
  const bothExplicitOrgRepo = codeRepoScope.includes('/') && govRepoScope.includes('/');
  const crossRepoConflict = Boolean(!sameHead && !sameRepoName && bothExplicitOrgRepo && codeRepoScope !== govRepoScope);

  const cleanRev = String(revisionSha || codebaseScene?.source?.observed_head_sha || '').trim().toLowerCase();
  const ovRev = String(overlay?.revision_sha || '').trim().toLowerCase();
  let rejectedMismatch = false;
  if (cleanRev && ovRev && cleanRev !== ovRev && !cleanRev.startsWith(ovRev) && !ovRev.startsWith(cleanRev)) {
    rejectedMismatch = true;
  }


  const codeByCompId = new Map();
  const codeByCanonicalId = new Map();
  let maxCodeR = Math.max(2.6, codebaseLayout?.bounds?.connectedRadius || 3.2);
  for (const nd of codebaseLayout?.nodes || []) {
    const cid = nd.canonicalId;
    const compId = String(nd.entity?.key?.id || '').trim();
    const loc = String(nd.entity?.provenance?.source_location || '').trim();
    const rp = renderPosMap?.get(cid);
    const basePos = rp ? [rp[0], rp[1], rp[2]] : [nd.pos[0], groundY(nd.pos[0], nd.pos[2], nd.pos[1]) + 0.16, nd.pos[2]];
    const terrY = groundY(basePos[0], basePos[2], basePos[1] - 0.16);
    const rXZ = Math.hypot(basePos[0], basePos[2]);
    if (!nd.isUnlinked && rXZ > maxCodeR) maxCodeR = rXZ;
    const entry = {
      canonicalId: cid,
      componentId: compId,
      entity: nd.entity,
      pos: basePos,
      terrainY: terrY,
      scale: Number(nd.scale || 0.14),
      degree: Number(nd.degree || 0),
    };
    codeByCanonicalId.set(cid, entry);
    if (compId) codeByCompId.set(compId, entry);
    if (loc && !codeByCompId.has(loc)) codeByCompId.set(loc, entry);
  }


  const govByCanonicalId = new Map();
  const govByRawId = new Map();
  const govBySourceLoc = new Map();
  for (const nd of governanceLayout?.nodes || []) {
    const rec = {
      canonicalId: nd.canonicalId,
      entity: nd.entity,
      origPos: nd.pos ? [...nd.pos] : [0, 0, 0],
      degree: nd.degree || 0,
      potential: nd.potential || 0,
      regionId: nd.regionId,
      isUnlinked: Boolean(nd.isUnlinked),
      inTopologicalCycle: Boolean(nd.inTopologicalCycle),
      sccSize: nd.sccSize || 0,
    };
    govByCanonicalId.set(nd.canonicalId, rec);
    const rawId = String(nd.entity?.key?.id || '').trim();
    if (rawId && !govByRawId.has(rawId)) govByRawId.set(rawId, rec);
    const loc = String(nd.entity?.provenance?.source_location || '').trim().toLowerCase();
    if (loc && !govBySourceLoc.has(loc)) govBySourceLoc.set(loc, rec);
  }


  const bindings = [];
  const seenBind = new Set();
  const compoundOperationalStates = new Map();
  const ensureOpState = (codeEntry) => {
    let st = compoundOperationalStates.get(codeEntry.canonicalId);
    if (!st) {
      const ep = String(codeEntry.entity?.epistemic_state || '').toLowerCase();
      st = {
        canonicalId: codeEntry.canonicalId,
        componentId: codeEntry.componentId,
        intendedScope: false,
        observedModification: ep === 'modified' || ep === 'added',
        proofState: 'unlinked',
        linkedTasks: [],
        linkedSpecs: [],
        candidateSha: cleanRev,
      };
      compoundOperationalStates.set(codeEntry.canonicalId, st);
    }
    return st;
  };

  const proofRank = { unlinked: 0, claimed_only: 1, stale: 2, blocked: 3, verified: 4 };
  const promoteProofState = (opState, nextState) => {

    if (nextState === 'blocked' && opState.proofState !== 'blocked') {
      opState.proofState = 'blocked';
      return;
    }
    if (opState.proofState === 'blocked') return;
    if (nextState === 'stale' && opState.proofState !== 'verified') {
      opState.proofState = 'stale';
      return;
    }
    if ((proofRank[nextState] || 0) > (proofRank[opState.proofState] || 0)) {
      opState.proofState = nextState;
    }
  };

  const addBinding = (codeEntry, govRec, info) => {
    if (!codeEntry || !govRec) return;
    const key = `${codeEntry.componentId}||${govRec.canonicalId}||${info.relationKind}`;
    if (seenBind.has(key)) return;
    seenBind.add(key);
    bindings.push({ codeEntry, govRec, ...info });

    const op = ensureOpState(codeEntry);
    if (info.category === 'living_spec') {
      op.intendedScope = true;
      if (!op.linkedSpecs.includes(govRec.canonicalId)) op.linkedSpecs.push(govRec.canonicalId);
    } else {
      if (!op.linkedTasks.includes(govRec.canonicalId)) op.linkedTasks.push(govRec.canonicalId);
      if (info.category === 'active_task' || info.category === 'verified_proof') {
        op.observedModification = true;
      }
    }
    if (info.applicability === 'current_verified') promoteProofState(op, 'verified');
    else if (info.applicability === 'blocked' || info.applicability === 'failed' || info.applicability === 'contradictory') promoteProofState(op, 'blocked');
    else if (info.applicability === 'stale_candidate' || info.applicability === 'blocked_or_stale' || info.applicability === 'stale') promoteProofState(op, 'stale');
    else if (info.category !== 'living_spec') promoteProofState(op, 'claimed_only');
    if (info.candidateSha) op.candidateSha = info.candidateSha;
  };

  if (!crossRepoConflict) {

    if (!rejectedMismatch && overlay && Array.isArray(overlay.bindings)) {
      for (const bind of overlay.bindings) {
        if (!bind || !bind.component_id) continue;
        const bRev = String(bind.revision_sha || ovRev).trim().toLowerCase();
        if (cleanRev && bRev && cleanRev !== bRev && !cleanRev.startsWith(bRev) && !bRev.startsWith(cleanRev)) {
          continue;
        }
        const codeEntry = codeByCompId.get(bind.component_id);
        if (!codeEntry) continue;
        const proof = String(bind.proof_status || '').toLowerCase();
        const isVerified = proof === 'verified' || proof === 'passed';
        const isBlocked = proof === 'failed' || proof === 'blocked' || proof === 'conflict';
        const isStale = proof === 'stale';

        for (const tid of bind.linked_tasks || []) {
          const gm = govByRawId.get(String(tid).trim());
          if (!gm) continue;
          const gst = String(gm.entity?.epistemic_state || '').toLowerCase();
          const blockedHere = isBlocked || gst === 'blocked' || gst === 'failed' || gst === 'contradictory';
          const staleHere = isStale || gst === 'stale' || gst === 'mismatched_fence';
          const cat = (blockedHere || staleHere) ? 'blocked_stale' : (isVerified ? 'verified_proof' : 'active_task');
          addBinding(codeEntry, gm, {
            relationKind: 'task_governs_component',
            applicability: blockedHere ? 'blocked' : (staleHere ? 'stale_candidate' : (isVerified ? 'current_verified' : 'current_bound')),
            candidateSha: bRev,
            basis: 'validated_ref',
            evidenceRefs: [`task:${tid}`, `rev:${bRev.slice(0, 8)}`],
            category: cat,
          });
        }

        for (const sp of bind.linked_specs || []) {
          const spLow = String(sp || '').trim().toLowerCase();
          let gm = govBySourceLoc.get(spLow) || govByRawId.get(String(sp || '').trim()) || null;
          if (!gm && spLow) {
            for (const [loc, cand] of govBySourceLoc.entries()) {
              if (loc.endsWith('/' + spLow) || spLow.endsWith('/' + loc)) { gm = cand; break; }
            }
          }
          if (!gm) continue;
          addBinding(codeEntry, gm, {
            relationKind: 'spec_governs_component',
            applicability: isVerified ? 'current_verified' : 'authored_spec',
            candidateSha: bRev,
            basis: 'validated_ref',
            evidenceRefs: [String(sp)],
            category: 'living_spec',
          });
        }
      }
    }


    const govSceneEntities = new Map((governanceScene?.entities || []).map((e) => [e.canonical_id, e]));
    for (const ed of governanceScene?.edges || []) {
      if (!ed || !ed.from_canonical_id || !ed.to_canonical_id) continue;
      if (ed.basis === 'inferred_ref' && (!Array.isArray(ed.evidence_refs) || ed.evidence_refs.length === 0)) {
        continue;
      }
      const fromEnt = govSceneEntities.get(ed.from_canonical_id);
      const toEnt = govSceneEntities.get(ed.to_canonical_id);
      if (!fromEnt || !toEnt) continue;
      let govEnt = null;
      let srcEnt = null;
      if (fromEnt.key?.kind === 'source_component' && toEnt.key?.kind !== 'source_component') {
        srcEnt = fromEnt; govEnt = toEnt;
      } else if (toEnt.key?.kind === 'source_component' && fromEnt.key?.kind !== 'source_component') {
        srcEnt = toEnt; govEnt = fromEnt;
      } else {
        continue;
      }
      if (govEnt.key?.repo_scope && srcEnt.key?.repo_scope && govEnt.key.repo_scope !== srcEnt.key.repo_scope) {
        continue;
      }
      const codeEntry = codeByCompId.get(srcEnt.key?.id);
      const govRec = govByCanonicalId.get(govEnt.canonical_id);
      if (!codeEntry || !govRec) continue;

      const gk = String(govEnt.key?.kind || '');
      const gst = String(govEnt.epistemic_state || '').toLowerCase();
      const candSha = String(govEnt.candidate_binding?.candidate_sha || srcEnt.fields?.selected_rev || cleanRev || '');
      const shaMismatch = Boolean(cleanRev && candSha && !candSha.toLowerCase().startsWith(cleanRev.slice(0, 8)) && !cleanRev.startsWith(candSha.toLowerCase().slice(0, 8)));

      let cat = 'active_task';
      let app = 'current_bound';
      if (gst === 'blocked' || gst === 'failed' || gst === 'contradictory') {
        cat = 'blocked_stale'; app = 'blocked';
      } else if (shaMismatch || gst === 'stale' || gst === 'mismatched_fence') {
        cat = 'blocked_stale'; app = 'stale_candidate';
      } else if (gst === 'verified') {
        cat = 'verified_proof'; app = 'current_verified';
      } else if (gk === 'spec_doc' || gk === 'living_spec' || gk === 'governance_artifact' || ed.edge_kind === 'spec_governs_component') {
        cat = 'living_spec'; app = 'authored_spec';
      }
      addBinding(codeEntry, govRec, {
        relationKind: ed.edge_kind || 'governs_component',
        applicability: app,
        candidateSha: candSha,
        basis: ed.basis || 'validated_ref',
        evidenceRefs: ed.evidence_refs || [],
        category: cat,
      });
    }
  }



  const boundByGovCid = new Map();
  for (const bnd of bindings) {
    const cid = bnd.govRec.canonicalId;
    if (!boundByGovCid.has(cid)) boundByGovCid.set(cid, []);
    boundByGovCid.get(cid).push(bnd);
  }

  const govNodes = [];
  const govNodeMap = new Map();
  const surveyPerimeters = [];
  const commandRings = [];
  const proofSeals = [];
  const blockerStruts = [];
  const trajectoryArcs = [];
  const filaments = [];



  let ringSeq = 0;
  for (const [govCid, bList] of boundByGovCid.entries()) {
    const govRec = bList[0].govRec;
    const gk = String(govRec.entity?.key?.kind || '');
    const isSpec = gk === 'spec_doc' || gk === 'living_spec' || gk === 'governance_artifact' || bList.every((x) => x.category === 'living_spec');
    const uniqueComps = [];
    const seenC = new Set();
    for (const x of bList) {
      if (!seenC.has(x.codeEntry.canonicalId)) {
        seenC.add(x.codeEntry.canonicalId);
        uniqueComps.push(x.codeEntry);
      }
    }
    if (uniqueComps.length === 0) continue;

    if (isSpec) {

      let cx = 0, cz = 0;
      for (const c of uniqueComps) { cx += c.pos[0]; cz += c.pos[2]; }
      cx /= uniqueComps.length;
      cz /= uniqueComps.length;
      let maxD = 0.42;
      for (const c of uniqueComps) {
        const d = Math.hypot(c.pos[0] - cx, c.pos[2] - cz) + Math.max(0.28, c.scale * 2.1);
        if (d > maxD) maxD = d;
      }
      const radius = Math.min(maxCodeR * 0.78, Math.max(0.56, maxD + 0.16));
      const baseElev = groundY(cx, cz, uniqueComps[0].terrainY);
      const segs = 28;
      const ringPoints = [];
      for (let i = 0; i <= segs; i++) {
        const ang = (i / segs) * Math.PI * 2;
        const px = cx + Math.cos(ang) * radius;
        const pz = cz + Math.sin(ang) * radius;
        const py = groundY(px, pz, baseElev) + 0.045;
        ringPoints.push([px, py, pz]);
      }

      const bAng = (surveyPerimeters.length * 1.15) % (Math.PI * 2);
      const bx = cx + Math.cos(bAng) * radius;
      const bz = cz + Math.sin(bAng) * radius;
      const by = groundY(bx, bz, baseElev) + 0.22;
      const beaconPos = [bx, by, bz];

      surveyPerimeters.push({
        id: `survey_perim:${govCid}`,
        govCanonicalId: govCid,
        label: govRec.entity?.label || govRec.entity?.key?.id || 'Living Spec',
        center: [cx, baseElev + 0.02, cz],
        beaconPos,
        radius,
        domeHeight: Math.max(0.28, Math.min(0.82, radius * 0.36)),
        ringPoints,
        componentIds: uniqueComps.map((c) => c.componentId),
        color: violetSlate,
      });

      const nodeRec = {
        ...govRec,
        pos: beaconPos,
        placement: 'survey_perimeter',
        boundComponentIds: uniqueComps.map((c) => c.componentId),
      };
      govNodes.push(nodeRec);
      govNodeMap.set(govCid, nodeRec);
    } else {

      const primary = uniqueComps[0];
      const scopeMass = Math.min(1.6, 0.85 + Math.log2(1 + uniqueComps.length + (govRec.degree || 0)) * 0.22);
      const ringRadius = Math.max(0.28, Math.min(0.88, primary.scale * 2.25 * scopeMass));
      const ringAltY = primary.pos[1] + Math.max(0.08, primary.scale * 0.55) + (ringSeq % 3) * 0.055;
      const center = [primary.pos[0], ringAltY, primary.pos[2]];
      const orbitAng = (ringSeq * 1.72) % (Math.PI * 2);
      const spindlePos = [
        center[0] + Math.cos(orbitAng) * ringRadius,
        ringAltY + 0.06,
        center[2] + Math.sin(orbitAng) * ringRadius,
      ];
      ringSeq++;

      const gst = String(govRec.entity?.epistemic_state || '').toLowerCase();
      const anyBlocked = bList.some((x) => x.applicability === 'blocked') || gst === 'blocked' || gst === 'failed';
      const anyStale = bList.some((x) => x.applicability === 'stale_candidate') || gst === 'stale';
      const anyVerified = !anyBlocked && !anyStale && bList.some((x) => x.applicability === 'current_verified');
      const ringRole = anyBlocked ? 'blocked' : (anyStale ? 'stale' : (anyVerified ? 'verified' : 'active_custody'));
      const ringRgb = ringRole === 'blocked'
        ? pal.vermilion
        : (ringRole === 'verified' ? pal.sage : (ringRole === 'stale' ? [0.85, 0.55, 0.24] : pal.brass));

      commandRings.push({
        id: `cmd_ring:${govCid}`,
        govCanonicalId: govCid,
        componentId: primary.componentId,
        codeCanonicalId: primary.canonicalId,
        label: govRec.entity?.label || govRec.entity?.key?.id || 'Task',
        center,
        spindlePos,
        radius: ringRadius,
        tiltA: 0.36 + (ringSeq % 4) * 0.08,
        tiltB: -0.48 - (ringSeq % 3) * 0.07,
        rotY: orbitAng,
        role: ringRole,
        color: ringRgb,
        hasActiveCustody: Boolean(govRec.entity?.task_custody?.primary_custody || gst === 'in_progress' || gst === 'claimed' || gst === 'open'),
        componentIds: uniqueComps.map((c) => c.componentId),
      });

      const nodeRec = {
        ...govRec,
        pos: spindlePos,
        placement: 'command_ring',
        boundComponentIds: uniqueComps.map((c) => c.componentId),
      };
      govNodes.push(nodeRec);
      govNodeMap.set(govCid, nodeRec);


      for (let ci = 1; ci < uniqueComps.length && ci < 5; ci++) {
        const targetComp = uniqueComps[ci];
        const from = center;
        const to = [targetComp.pos[0], targetComp.pos[1] + 0.12, targetComp.pos[2]];
        const dist = Math.hypot(to[0] - from[0], to[2] - from[2]);
        const archLift = Math.max(0.28, Math.min(0.85, dist * 0.24));
        const midY = Math.max(from[1], to[1]) + archLift;
        trajectoryArcs.push({
          id: `traj_scope:${govCid}:${targetComp.componentId}`,
          from,
          c1: [from[0] * 0.68 + to[0] * 0.32, midY, from[2] * 0.68 + to[2] * 0.32],
          c2: [from[0] * 0.32 + to[0] * 0.68, midY, from[2] * 0.32 + to[2] * 0.68],
          to,
          color: [ringRgb[0], ringRgb[1], ringRgb[2], 0.78 * govAlpha],
          emissive: 0.28,
          role: 'scope_arc',
        });
      }
    }
  }


  for (const op of compoundOperationalStates.values()) {
    const comp = codeByCanonicalId.get(op.canonicalId);
    if (!comp) continue;
    if (op.proofState === 'unlinked') continue;
    const crownY = comp.pos[1] + Math.max(0.20, comp.scale * 1.45);
    proofSeals.push({
      canonicalId: op.canonicalId,
      componentId: op.componentId,
      proofState: op.proofState,
      pos: [comp.pos[0], crownY, comp.pos[2]],
      radius: Math.max(0.14, comp.scale * 1.38),
      color: op.proofState === 'verified'
        ? pal.sage
        : (op.proofState === 'blocked' ? pal.vermilion : (op.proofState === 'stale' ? [0.85, 0.56, 0.25] : pal.alabasterSlate)),
    });
  }


  const unanchored = [];
  for (const nd of governanceLayout?.nodes || []) {
    if (govNodeMap.has(nd.canonicalId)) continue;
    unanchored.push(nd);
  }
  const apronRadius = terrainMesh
    ? terrainMesh.radius * 0.87
    : Math.max(4.1, maxCodeR * 1.34);

  const sectorDefs = [
    { id: 'tasks', label: 'Staging · Backlog Tasks', startAng: -Math.PI * 0.82, endAng: -Math.PI * 0.22, color: pal.brass, items: [] },
    { id: 'decisions', label: 'Staging · Decisions & Policies', startAng: -Math.PI * 0.14, endAng: Math.PI * 0.34, color: [0.88, 0.82, 0.66], items: [] },
    { id: 'specs', label: 'Staging · Unbound Specs', startAng: Math.PI * 0.40, endAng: Math.PI * 0.72, color: violetSlate, items: [] },
    { id: 'knowledge', label: 'Staging · Federation & Proof Log', startAng: Math.PI * 0.78, endAng: Math.PI * 1.12, color: pal.alabasterSlate, items: [] },
  ];
  for (const nd of unanchored) {
    const gk = String(nd.entity?.key?.kind || '');
    if (gk === 'task' || gk === 'authoring_binding') sectorDefs[0].items.push(nd);
    else if (gk === 'decision' || gk === 'decision_session' || gk === 'approval') sectorDefs[1].items.push(nd);
    else if (gk === 'spec_doc' || gk === 'living_spec' || gk === 'governance_artifact' || gk === 'obligation') sectorDefs[2].items.push(nd);
    else sectorDefs[3].items.push(nd);
  }

  const stagingApron = [];
  const stagingSectors = [];
  const maxPerSector = 24;
  for (const sec of sectorDefs) {
    if (sec.items.length === 0) continue;

    sec.items.sort((a, b) => (b.degree || 0) - (a.degree || 0) || (a.canonicalId < b.canonicalId ? -1 : 1));
    const shown = sec.items.slice(0, maxPerSector);
    const midAng = (sec.startAng + sec.endAng) * 0.5;
    const labelX = Math.cos(midAng) * (apronRadius + 0.25);
    const labelZ = Math.sin(midAng) * (apronRadius + 0.25);
    stagingSectors.push({
      id: sec.id,
      label: `${sec.label} (${sec.items.length})`,
      totalCount: sec.items.length,
      shownCount: shown.length,
      startAng: sec.startAng,
      endAng: sec.endAng,
      radius: apronRadius,
      anchorPos: [labelX, groundY(labelX, labelZ, 0) + 0.16, labelZ],
      color: sec.color,
    });

    shown.forEach((nd, idx) => {
      const frac = shown.length <= 1 ? 0.5 : idx / (shown.length - 1);
      const ang = sec.startAng + frac * (sec.endAng - sec.startAng);
      const rowOff = (idx % 2) * 0.24;
      const r = apronRadius + rowOff;
      const px = Math.cos(ang) * r;
      const pz = Math.sin(ang) * r;
      const py = groundY(px, pz, 0) + 0.14;
      const pos = [px, py, pz];
      const rec = {
        ...govByCanonicalId.get(nd.canonicalId),
        pos,
        placement: 'staging_apron',
        sectorId: sec.id,
        boundComponentIds: [],
      };
      stagingApron.push(rec);
      govNodes.push(rec);
      govNodeMap.set(nd.canonicalId, rec);
    });
  }


  const govEdges = [];
  for (const ed of governanceLayout?.resolvedEdges || []) {
    const a = govNodeMap.get(ed.from_canonical_id);
    const z = govNodeMap.get(ed.to_canonical_id);
    if (!a || !z || a === z) continue;
    const ek = String(ed.edge_kind || '').toLowerCase();
    const stA = String(a.entity?.epistemic_state || '').toLowerCase();
    const stZ = String(z.entity?.epistemic_state || '').toLowerCase();
    const isBlocker = ek === 'blocks' || ek === 'blocked_by' || stA === 'blocked' || stZ === 'blocked' || stA === 'failed' || stZ === 'failed';
    const touchesBound = a.placement !== 'staging_apron' || z.placement !== 'staging_apron';

    govEdges.push({
      edge: ed,
      from: a.pos,
      to: z.pos,
      fromCanonicalId: ed.from_canonical_id,
      toCanonicalId: ed.to_canonical_id,
    });

    const dist = Math.hypot(z.pos[0] - a.pos[0], z.pos[2] - a.pos[2]);
    if (isBlocker && blockerStruts.length < 48) {
      const lift = Math.max(0.22, Math.min(0.68, dist * 0.18));
      const midY = Math.max(a.pos[1], z.pos[1]) + lift;
      blockerStruts.push({
        id: `blocker_strut:${ed.edge_id || `${a.canonicalId}:${z.canonicalId}`}`,
        from: a.pos,
        c1: [a.pos[0] * 0.65 + z.pos[0] * 0.35, midY, a.pos[2] * 0.65 + z.pos[2] * 0.35],
        c2: [a.pos[0] * 0.35 + z.pos[0] * 0.65, midY, a.pos[2] * 0.35 + z.pos[2] * 0.65],
        to: z.pos,
        fromCanonicalId: ed.from_canonical_id,
        toCanonicalId: ed.to_canonical_id,
        color: [pal.vermilion[0], pal.vermilion[1], pal.vermilion[2], 0.92 * govAlpha],
      });
    } else if (touchesBound && trajectoryArcs.length < 42) {
      const lift = Math.max(0.26, Math.min(0.78, dist * 0.22));
      const midY = Math.max(a.pos[1], z.pos[1]) + lift;
      trajectoryArcs.push({
        id: `gov_arc:${ed.edge_id || `${a.canonicalId}:${z.canonicalId}`}`,
        from: a.pos,
        c1: [a.pos[0] * 0.66 + z.pos[0] * 0.34, midY, a.pos[2] * 0.66 + z.pos[2] * 0.34],
        c2: [a.pos[0] * 0.34 + z.pos[0] * 0.66, midY, a.pos[2] * 0.34 + z.pos[2] * 0.66],
        to: z.pos,
        color: [pal.brass[0], pal.brass[1], pal.brass[2], 0.68 * govAlpha],
        emissive: 0.24,
        role: 'governance_trajectory',
      });
    }
  }


  for (const bnd of bindings) {
    const govNode = govNodeMap.get(bnd.govRec.canonicalId);
    if (!govNode) continue;
    let rgb = pal.brass;
    let role = 'active_task_custody';
    if (bnd.category === 'blocked_stale') { rgb = pal.vermilion; role = 'blocked_or_stale'; }
    else if (bnd.category === 'verified_proof') { rgb = pal.sage; role = 'verified_head_proof'; }
    else if (bnd.category === 'living_spec') { rgb = violetSlate; role = 'living_spec'; }
    const from = bnd.codeEntry.pos;
    const to = govNode.pos;
    const dist = Math.hypot(to[0] - from[0], to[2] - from[2]);
    const lift = Math.max(0.14, Math.min(0.46, dist * 0.26));
    const midY = Math.max(from[1], to[1]) + lift;
    filaments.push({
      id: `unified_bind:${bnd.codeEntry.componentId}:${bnd.govRec.canonicalId}:${bnd.relationKind}`,
      codeCanonicalId: bnd.codeEntry.canonicalId,
      componentId: bnd.codeEntry.componentId,
      govCanonicalId: bnd.govRec.canonicalId,
      govKind: bnd.govRec.entity?.key?.kind || 'governance',
      govLabel: bnd.govRec.entity?.label || bnd.govRec.entity?.key?.id || bnd.govRec.canonicalId,
      relationKind: bnd.relationKind,
      applicability: bnd.applicability,
      candidateSha: bnd.candidateSha || '',
      basis: bnd.basis || 'validated_ref',
      evidenceRefs: Array.isArray(bnd.evidenceRefs) ? bnd.evidenceRefs : [],
      role,
      from,
      c1: [from[0] * 0.65 + to[0] * 0.35, midY, from[2] * 0.65 + to[2] * 0.35],
      c2: [from[0] * 0.35 + to[0] * 0.65, midY, from[2] * 0.35 + to[2] * 0.65],
      to,
      color: [rgb[0], rgb[1], rgb[2], 0.86 * govAlpha],
      emissive: role === 'blocked_or_stale' ? 0.38 : (role === 'verified_head_proof' ? 0.34 : 0.26),
      style: role === 'blocked_or_stale' ? 'double_rail' : 'solid',
    });
  }

  const rolePri = { verified_head_proof: 4, blocked_or_stale: 3, active_task_custody: 2, living_spec: 1 };
  filaments.sort((a, z) =>
    ((rolePri[z.role] || 0) - (rolePri[a.role] || 0))
    || (a.componentId < z.componentId ? -1 : (a.componentId > z.componentId ? 1 : 0))
    || (a.govCanonicalId < z.govCanonicalId ? -1 : 1),
  );
  const boundedFilaments = filaments.slice(0, 42);

  return {
    mode: 'unified_battlespace',
    stackedPlanes: false,
    blend: b,
    codeYOffset: 0,
    govYOffset: 0,
    codeAlpha,
    govAlpha,
    surveyPerimeters,
    commandRings,
    proofSeals,
    blockerStruts,
    trajectoryArcs,
    stagingApron,
    stagingSectors,
    compoundOperationalStates,
    govNodes,
    govNodeMap,
    govEdges,
    govRegions: [],
    filaments: boundedFilaments,
    totalEvidenceFilaments: filaments.length,
    rejectedMismatch,
    boundCount: boundedFilaments.length,
  };
}


export function buildPropagationContourWaves(focalBlast, renderPosMap, terrainMesh = null, { theme = 'dark' } = {}) {
  const waves = [];
  if (!focalBlast || !focalBlast.focusCanonicalId || !renderPosMap) return waves;
  const focusPos = renderPosMap.get(focalBlast.focusCanonicalId);
  if (!focusPos) return waves;
  const pal = theme === 'light' ? CAMBRIDGE_PALETTE.light : CAMBRIDGE_PALETTE.dark;
  const groundY = (x, z, fallbackY = 0) => (
    terrainMesh ? sampleTerrainElevation(terrainMesh, x, z) : fallbackY
  );

  const emitWaveArc = (targetId, hop) => {
    const targetPos = renderPosMap.get(targetId);
    if (!targetPos) return;
    const fx = focusPos[0], fz = focusPos[2];
    const tx = targetPos[0], tz = targetPos[2];
    const r = Math.hypot(tx - fx, tz - fz);
    if (r < 0.08) return;
    const baseAng = Math.atan2(tz - fz, tx - fx);
    const arcHalfSpan = hop === 1 ? 0.38 : 0.28;
    const steps = 6;
    const points = [];
    for (let i = 0; i <= steps; i++) {
      const a = baseAng - arcHalfSpan + (i / steps) * (arcHalfSpan * 2);
      const px = fx + Math.cos(a) * r;
      const pz = fz + Math.sin(a) * r;
      const py = groundY(px, pz, targetPos[1] - 0.12) + 0.055;
      points.push([px, py, pz]);
    }
    const rgb = hop === 1 ? pal.brass : pal.focus;
    waves.push({
      id: `prop_wave:h${hop}:${targetId}`,
      focusCanonicalId: focalBlast.focusCanonicalId,
      targetCanonicalId: targetId,
      hop,
      radius: r,
      points,
      color: [rgb[0], rgb[1], rgb[2], hop === 1 ? 0.86 : 0.62],
      style: 'segmented',
    });
  };

  for (const id of focalBlast.downstream1Hop || []) emitWaveArc(id, 1);
  for (const id of focalBlast.downstream2Hop || []) emitWaveArc(id, 2);
  return waves;
}


export function buildAmnionAuthorityChain({
  runtimeCapabilities = null,
  governanceBinding = null,
  dualIntersection = null,
  proofPosture = '',
  perspective = 'codebase',
} = {}) {
  const localExec = Boolean(runtimeCapabilities?.local_execution_available);
  const surfaceKind = String(runtimeCapabilities?.surface_kind || 'local_desktop');

  const stage1 = {
    stage: 1,
    id: 'human_intent',
    title: 'Human Intent & Decision',
    shortTitle: '1. Human Intent',
    status: 'active',
    detail: 'Observer frames scoped architectural intent and reviews proof boundaries.',
  };

  const stage2 = {
    stage: 2,
    id: 'agent_execution',
    title: 'Agent Execution (Pincher/Amnion)',
    shortTitle: '2. Agent Execution',
    status: localExec ? 'connected' : 'read_only_bounded',
    detail: localExec
      ? 'Local Pincher/Amnion execution bridge connected for governed handoff.'
      : (surfaceKind === 'cloud_hosted'
          ? 'Read-only Cloud Hosted observation; local Pincher execution unavailable.'
          : 'Read-only observation; local Pincher runtime unavailable.'),
  };

  const appState = String(dualIntersection?.applicability || governanceBinding?.proof_status || proofPosture || '').toLowerCase();
  let stage3Status = 'unverified';
  let stage3Detail = 'No head-bound Decapod verification proof observed for active scope.';
  if (appState === 'current_verified' || appState === 'verified' || appState === 'passed') {
    stage3Status = 'verified';
    stage3Detail = 'Head-bound Decapod verification proof observed for exact current revision.';
  } else if (['blocked', 'failed', 'stale', 'stale_candidate', 'blocked_or_stale', 'mismatched_fence', 'contradictory'].includes(appState)) {
    stage3Status = 'stale_or_blocked';
    stage3Detail = `Decapod adjudication reports ${appState}; remediation and re-validation required.`;
  } else if (governanceBinding || dualIntersection || perspective === 'governance') {
    stage3Status = 'pending';
    stage3Detail = 'Claimed or bound in Decapod; awaiting head-bound validation verdict.';
  }

  const stage3 = {
    stage: 3,
    id: 'decapod_adjudication',
    title: 'Decapod Adjudication',
    shortTitle: '3. Decapod Adjudication',
    status: stage3Status,
    detail: stage3Detail,
  };

  return {
    darkmatterRole: 'observes_and_facilitates',
    adjudicator: 'decapod_only',
    boundaryNotice: 'Darkmatter observes and facilitates; Decapod alone adjudicates.',
    stages: [stage1, stage2, stage3],
  };
}


export function buildScopedGovernedIntent({
  repository = '',
  repoScope = '',
  revisionSha = '',
  subjectRef = null,
  symbolAnchor = null,
  governanceBinding = null,
  dualIntersection = null,
  blastRadius = null,
  blockers = [],
  proofGap = '',
  userObjective = '',
  runtimeCapabilities = null,
} = {}) {
  const cleanRepoScope = String(repoScope || repository || 'unknown-repository').trim();
  const cleanRev = String(revisionSha || governanceBinding?.revision_sha || dualIntersection?.candidateSha || '').trim();
  const targetAnchor = symbolAnchor?.name
    ? `${symbolAnchor.file_path}:${symbolAnchor.line} (${symbolAnchor.kind || 'symbol'} ${symbolAnchor.name})`
    : (dualIntersection?.componentId
        ? `${dualIntersection.componentId} <-> ${dualIntersection.govLabel}`
        : (subjectRef?.id || subjectRef?.label || cleanRepoScope));

  const observedBlockers = Array.isArray(blockers) && blockers.length > 0
    ? blockers.map((b) => String(b).trim()).filter(Boolean)
    : (dualIntersection && ['blocked', 'blocked_or_stale', 'stale_candidate'].includes(String(dualIntersection.applicability || '').toLowerCase())
        ? [`${dualIntersection.govLabel}: ${dualIntersection.applicability}`]
        : []);

  const derivedProofGap = String(proofGap || '').trim() || (
    governanceBinding?.proof_status === 'verified' || dualIntersection?.applicability === 'current_verified'
      ? 'Current revision verified; any new edit requires fresh Decapod head-bound validation.'
      : 'No current head-bound Decapod verification proof on target scope.'
  );

  const intendedScope = [targetAnchor];
  if (blastRadius && (blastRadius.downstream1Count > 0 || blastRadius.downstream2Count > 0)) {
    intendedScope.push(`Static reach: ${blastRadius.downstream1Count} direct 1-hop, ${blastRadius.downstream2Count} potential 2-hop dependents`);
  }

  const objective = String(userObjective || '').trim()
    || `Review and advance governed work anchored to ${targetAnchor} against current accepted revision ${cleanRev ? cleanRev.slice(0, 8) : 'HEAD'}.`;

  const localExec = Boolean(runtimeCapabilities?.local_execution_available);
  return {
    schema_version: 'darkmatter.governed_intent_proposal.v1',
    authority_boundary: 'proposal_only_adjudicated_by_decapod',
    execution_posture: localExec ? 'local_pincher_ready' : 'read_only_local_pincher_unavailable',
    repo_scope: cleanRepoScope,
    target_anchor: targetAnchor,
    revision: cleanRev || 'observed_head',
    intended_scope: intendedScope,
    observed_blockers: observedBlockers,
    proof_gap: derivedProofGap,
    objective,
    summary_text: [
      `Governed Intent Proposal (${cleanRepoScope} @ ${cleanRev ? cleanRev.slice(0, 8) : 'HEAD'})`,
      `Target: ${targetAnchor}`,
      `Objective: ${objective}`,
      `Proof Gap: ${derivedProofGap}`,
      observedBlockers.length > 0 ? `Observed Blockers: ${observedBlockers.join('; ')}` : 'Observed Blockers: none recorded',
    ].join('\n'),
  };
}

export class WebGL2SpecimenEngine {
  constructor(canvas, opts = {}) {
    this.canvas = canvas;
    this.onContextLost = opts.onContextLost || null;
    this.onContextRestored = opts.onContextRestored || null;
    this.gl = null;
    this.supported = false;
    this.contextLost = false;
    this._glContextCreationCount = 0;
    this._hasInitialCameraFrame = false;
    this.glRenderer = 'unavailable';
    this.glVendor = '';
    this.maxSamples = 0;

    this.baseDistance = 12.2;
    this.cam = {
      yaw: 0.54,
      pitch: 0.38,
      distance: 12.2,
      target: [0, 0, 0],
      targetYaw: 0.54,
      targetPitch: 0.38,
      targetDistance: 12.2,
      targetFocus: [0, 0, 0],
      projection: 'perspective',
    };

    this.state = {
      design: VISUAL_DESIGNS[opts.design] ? opts.design : 'mineral_manifold',
      mode: 'mesh',
      quality: 'high',
      theme: 'dark',
      xray: false,
      dissectActive: false,
      stratumTint: false,
      explode: 0.0,
      targetExplode: 0.0,
      sliceAxis: 'off',
      slicePos: 0.0,
      voxelMeasure: 'entity_density',
      reducedMotion: false,
      selectedCanonicalId: null,
      selectedRegionId: null,
      hoveredCanonicalId: null,
      isolatedCanonicalId: null,
      decomposePath: [],
      drawerOpenOffset: 0,
      dimensions: { structure: true, flow: false, volume: false, governance: false, time: false },
      governanceBlend: 0.72,
      analyticalField: 'committed_bytes',
      metricsStratum: 'code_graph',
    };
    this._quantitativeMetrics = null;
    this._analyticalProfile = null;
    this._gpuTimerExt = null;
    this._gpuTimerQueries = [];

    this.viewport = { w: 1280, h: 780, dpr: 1 };
    this.viewProj = mat4Identity();
    this.invViewProj = mat4Identity();
    this.eyePos = [7, 5, 9];

    this.pickRegistry = new Map();
    this.topology = null;
    this.layoutPlaced = new Map();
    this.layoutList = [];
    this.chambers = [];
    this.voxelCells = [];
    this.macroMembranes = [];
    this.mesoMembranes = [];

    this.telemetry = {
      backend: 'webgl2',
      glRenderer: 'unavailable',
      fps: 0,
      frameTimesMs: [],
      frameTimeP50Ms: 0,
      frameTimeP95Ms: 0,
      drawCalls: 0,
      triangles: 0,
      instances: 0,
      layoutMs: 0,
      lastFrameAt: 0,
      gpuTimerQueryAvailable: false,
      gpuTimerQueryDisjoint: false,
      lastGpuFrameMs: null,
      lastCpuSubmitMs: 0,
      analyticalField: 'committed_bytes',
    };

    this.programs = {};
    this.geoms = {};
    this.instancedMeshes = {};
    this.symbolInstancedMeshes = {};
    this.laminaInstanced = null;
    this.crownInstanced = null;
    this.fileInstanced = null;
    this.macroTubeMesh = null;
    this.microTubeMesh = null;
    this.structuralSpineTubeMesh = null;
    this.dissectUpstreamTubeMesh = null;
    this.dissectDownstream1TubeMesh = null;
    this.dissectDownstream2TubeMesh = null;
    this._focalBlast = null;
    this._focalAperture = [0, 0, 0, 0];
    this._lastProcrustesAlignment = null;
    this.detailFileTubeMesh = null;
    this.detailSymbolTubeMesh = null;
    this.flowBeadInstanced = null;
    this.govSatelliteInstanced = null;
    this.govRingInstanced = null;
    this.govArcTubeMesh = null;
    this.astrolabeSpindleInstanced = null;
    this.gimbalRingAInstanced = null;
    this.gimbalRingBInstanced = null;
    this.proofFracturedInstanced = null;
    this.blockerBraceTubeMesh = null;
    this.govDetailCustodyInstanced = null;
    this.govDetailProofInstanced = null;
    this.govDetailTubeMesh = null;
    this._activeGovDetail = null;
    this._dualGovScene = null;
    this._dualGovLayout = null;
    this._dualComposition = null;
    this._dualFocalBlast = null;
    this.dualGovMembranes = [];
    this._dualGovSculptedHandles = [];
    this.dualGovSpindleInstanced = null;
    this.dualGovSealInstanced = null;
    this.dualGovGimbalInstanced = null;
    this.dualGovTubeMesh = null;
    this.dualFilamentTubeMesh = null;
    this.shadowFbo = null;
    this.shadowDepthTex = null;
    this.shadowDummyTex = null;
    this.shadowSize = 0;
    this.lightVP = mat4Identity();
    this.terrainMeshData = null;
    this.terrainHandle = null;
    this.chronoTerrainData = null;
    this.chronoTerrainHandle = null;
    this.ecoTerrainData = null;
    this.ecoTerrainHandle = null;
    this._renderPosMap = new Map();
    this.plinthInstanced = null;
    this.reasoningCollarInstanced = null;
    this.reasoningBeaconInstanced = null;
    this.reasoningTubeMesh = null;
    this.cfShearCollarInstanced = null;
    this.cfGhostPlinthInstanced = null;
    this.surgicalFulcrumInstanced = null;
    this.sensitivityCollarInstanced = null;
    this.cfGhostEdgeMesh = null;
    this.stageFilamentMesh = null;
    this.frontierState = this._createDefaultFrontierState();
    this._reasoningResult = null;
    this._reasoningVisual = null;
    this._reasoningPartitionCenters = [];
    this._reasoningDiagnostics = {
      active: false,
      topOp: '',
      matchedCount: 0,
      elevatedCount: 0,
      recededCount: 0,
      maxHorizontalDrift: 0,
      collarCount: 0,
      projectionArcCount: 0,
      partitionRingCount: 0,
    };
    this.surveyDomeInstanced = null;
    this.surveyPerimeterTubeMesh = null;
    this.commandRingAInstanced = null;
    this.commandRingBInstanced = null;
    this.commandSpindleInstanced = null;
    this.proofSealInstanced = null;
    this.proofFracturedCollarInstanced = null;
    this.stagingApronInstanced = null;
    this.stagingArcTubeMesh = null;
    this.unifiedBlockerTubeMesh = null;
    this.unifiedTrajectoryTubeMesh = null;
    this.propagationWaveTubeMesh = null;
    this.ecoCoreInstanced = null;
    this.ecoRingInstanced = null;
    this.ecoEdgeTubeMesh = null;
    this._ecoSculptedHandles = [];
    this.ecoMembranes = [];
    this.ecosystemState = null;
    this._govOverlayData = null;
    this._govOverlayRevSha = '';
    this._govIntersection = null;
    this._flowEdgeDefs = [];
    this._flowStats = { edgeCount: 0, particleCount: 0, reducedMotionFrozen: false };
    this.spacetimeSliceInstanced = null;
    this.spacetimeCapInstanced = null;
    this.spacetimeDepInstanced = null;
    this.spacetimeEnvelopeTubeMesh = null;
    this.spacetimeObservedDepTubeMesh = null;
    this.spacetimePotentialDepTubeMesh = null;
    this.spacetimeState = null;
    this.haloInstanced = null;
    this.voxelInstanced = null;
    this.crystalVoxelInstanced = null;
    this.mesoChamberInstanced = null;
    this.chamberInstanced = null;
    this.membraneVao = null;
    this.membraneBuffers = [];
    this.membraneIndexCount = 0;
    this.membraneTriCount = 0;
    this._sculptedHandles = [];
    this.sliceVao = null;
    this.sliceBuffers = [];
    this.pickFbo = null;
    this.pickTex = null;
    this.pickDepth = null;
    this.pickW = 0;
    this.pickH = 0;
    this.pickDirty = true;

    this._scene = null;
    this._cachedLayout = null;
    this._prevLayoutPlaced = null;
    this._morphActive = false;
    this._morphStartMs = 0;
    this._morphDurationMs = 380;
    this._activeDetail = null;
    this._selectedFilePath = null;
    this._selectedSymbolId = null;
    this._degreeMap = new Map();
    this._markerMap = new Map();
    this._neighborsById = new Map();
    this._activeHorizonSet = null;
    this._time = 0;
    this._lastTs = 0;

    this._bindContextEvents();
    this._initGL();
  }

  _resetGpuHandles() {
    this.programs = {};
    this._gpuTimerExt = null;
    this._gpuTimerQueries = [];
    this.telemetry.gpuTimerQueryAvailable = false;
    this.telemetry.gpuTimerQueryDisjoint = false;

    this.shadowFbo = null;
    this.shadowDepthTex = null;
    this.shadowDummyTex = null;
    this.shadowSize = 0;

    this.pickFbo = null;
    this.pickTex = null;
    this.pickDepth = null;
    this.pickW = 0;
    this.pickH = 0;
    this.pickDirty = true;

    this.emptyVao = null;
    this.membraneVao = null;
    this.membraneBuffers = [];
    this.membraneIndexCount = 0;
    this.membraneTriCount = 0;
    this.sliceVao = null;
    this.sliceBuffers = [];

    this.terrainHandle = null;
    this.chronoTerrainHandle = null;
    this.ecoTerrainHandle = null;

    this.instancedMeshes = {};
    this.symbolInstancedMeshes = {};
    this.laminaInstanced = null;
    this.crownInstanced = null;
    this.plinthInstanced = null;
    this.reasoningCollarInstanced = null;
    this.reasoningBeaconInstanced = null;
    this.cfShearCollarInstanced = null;
    this.cfGhostPlinthInstanced = null;
    this.surgicalFulcrumInstanced = null;
    this.sensitivityCollarInstanced = null;
    this.surveyDomeInstanced = null;
    this.commandRingAInstanced = null;
    this.commandRingBInstanced = null;
    this.commandSpindleInstanced = null;
    this.proofSealInstanced = null;
    this.proofFracturedCollarInstanced = null;
    this.stagingApronInstanced = null;
    this.fileInstanced = null;
    this.flowBeadInstanced = null;
    this.govSatelliteInstanced = null;
    this.govRingInstanced = null;
    this.astrolabeSpindleInstanced = null;
    this.gimbalRingAInstanced = null;
    this.gimbalRingBInstanced = null;
    this.proofFracturedInstanced = null;
    this.govDetailCustodyInstanced = null;
    this.govDetailProofInstanced = null;
    this.dualGovSpindleInstanced = null;
    this.dualGovSealInstanced = null;
    this.dualGovGimbalInstanced = null;
    this.ecoCoreInstanced = null;
    this.ecoRingInstanced = null;
    this.spacetimeSliceInstanced = null;
    this.spacetimeCapInstanced = null;
    this.spacetimeDepInstanced = null;
    this.haloInstanced = null;
    this.voxelInstanced = null;
    this.crystalVoxelInstanced = null;
    this.mesoChamberInstanced = null;
    this.chamberInstanced = null;

    this.macroTubeMesh = null;
    this.microTubeMesh = null;
    this.structuralSpineTubeMesh = null;
    this.dissectUpstreamTubeMesh = null;
    this.dissectDownstream1TubeMesh = null;
    this.dissectDownstream2TubeMesh = null;
    this.detailFileTubeMesh = null;
    this.detailSymbolTubeMesh = null;
    this.govArcTubeMesh = null;
    this.blockerBraceTubeMesh = null;
    this.govDetailTubeMesh = null;
    this.dualGovTubeMesh = null;
    this.dualFilamentTubeMesh = null;
    this.reasoningTubeMesh = null;
    this.cfGhostEdgeMesh = null;
    this.stageFilamentMesh = null;
    this.surveyPerimeterTubeMesh = null;
    this.stagingArcTubeMesh = null;
    this.unifiedBlockerTubeMesh = null;
    this.unifiedTrajectoryTubeMesh = null;
    this.propagationWaveTubeMesh = null;
    this.ecoEdgeTubeMesh = null;
    this.spacetimeEnvelopeTubeMesh = null;
    this.spacetimeObservedDepTubeMesh = null;
    this.spacetimePotentialDepTubeMesh = null;

    this._sculptedHandles = [];
    this._dualGovSculptedHandles = [];
    this._ecoSculptedHandles = [];
    this.macroMembranes = [];
    this.mesoMembranes = [];
    this.dualGovMembranes = [];
    this.ecoMembranes = [];
  }

  _bindContextEvents() {
    if (!this.canvas) return;
    this._handleContextLost = (ev) => {
      ev.preventDefault();
      this.contextLost = true;
      this.supported = false;
      this._resetGpuHandles();
      this.telemetry.backend = '2d_fallback_context_lost';
      if (this.onContextLost) this.onContextLost(ev);
    };
    this._handleContextRestored = () => {
      this.contextLost = false;
      this._resetGpuHandles();
      this._initGL();
      if (this.supported) {
        this.resize(this.viewport.w, this.viewport.h, this.viewport.dpr);
        if (this._scene) this.rebuildGeometry();
        if (this.ecosystemState?.active) this._rebuildEcosystemGeometry();
      }
      if (this.onContextRestored) this.onContextRestored();
    };
    this.canvas.addEventListener('webglcontextlost', this._handleContextLost, false);
    this.canvas.addEventListener('webglcontextrestored', this._handleContextRestored, false);
  }

  _initGL() {
    if (!this.canvas) return;
    let gl = null;
    try {
      gl = this.canvas.getContext('webgl2', {
        antialias: true,
        alpha: false,
        depth: true,
        stencil: false,
        preserveDrawingBuffer: true,
        powerPreference: 'high-performance',
      });
    } catch (_) {
      gl = null;
    }
    if (!gl) {
      this.supported = false;
      this.gl = null;
      this.telemetry.backend = '2d_fallback';
      return;
    }

    this.gl = gl;
    this._glContextCreationCount += 1;
    this.supported = true;
    this.telemetry.backend = 'webgl2';
    const dbg = gl.getExtension('WEBGL_debug_renderer_info');
    this.glRenderer = dbg ? String(gl.getParameter(dbg.UNMASKED_RENDERER_WEBGL)) : String(gl.getParameter(gl.RENDERER) || 'WebGL2');
    this.glVendor = dbg ? String(gl.getParameter(dbg.UNMASKED_VENDOR_WEBGL)) : String(gl.getParameter(gl.VENDOR) || '');
    this.maxSamples = Number(gl.getParameter(gl.MAX_SAMPLES) || 0);
    this.telemetry.glRenderer = this.glRenderer;
    this.probeGpuTimerQuery();

    try {
      this.programs = {
        bg: linkProgram(gl, BG_VERT, BG_FRAG),
        instLit: linkProgram(gl, INSTANCED_LIT_VERT, LIT_FRAG),
        instPick: linkProgram(gl, INSTANCED_PICK_VERT, PICK_FRAG),
        tubeLit: linkProgram(gl, TUBE_LIT_VERT, LIT_FRAG),
        tubePick: linkProgram(gl, TUBE_LIT_VERT, PICK_FRAG),
        membraneLit: linkProgram(gl, MEMBRANE_VERT, MEMBRANE_FRAG),
        membranePick: linkProgram(gl, MEMBRANE_VERT, MEMBRANE_PICK_FRAG),
        sliceQuad: linkProgram(gl, SLICE_QUAD_VERT, SLICE_QUAD_FRAG),
        shadowInst: linkProgram(gl, SHADOW_INST_VERT, SHADOW_DEPTH_FRAG),
        shadowTube: linkProgram(gl, SHADOW_TUBE_VERT, SHADOW_DEPTH_FRAG),
        shadowTerrain: linkProgram(gl, SHADOW_TERRAIN_VERT, SHADOW_DEPTH_FRAG),
        terrainLit: linkProgram(gl, TERRAIN_VERT, TERRAIN_FRAG),
        ghostTubeLit: linkProgram(gl, TUBE_LIT_VERT, COUNTERFACTUAL_GHOST_FRAG),
      };

      const rawPoly = buildAllAuthorityGeometries();
      this.geoms = {
        ...rawPoly,
        torus: buildTorusGeometry(1.0, 0.026, 40, 10),
        laminaPlate: buildLaminaPlateGeometry(),
        crownCollar: buildCrownCollarGeometry(0.84, 1.12, 0.085),
        steppedPlinth: buildSteppedPlinthGeometry(8),
        surveyDome: buildSurveyDomeGeometry(10, 32, 0.42),
        fileTablet: buildBeveledCubeGeometry(1.05, 0.56, 0.82, 0.20),
        voxelCube: buildBeveledCubeGeometry(0.47, 0.47, 0.47, 0.18),
        chamberBox: buildBeveledCubeGeometry(0.5, 0.5, 0.5, 0.06),
        smoothSphere: buildSmoothGeodesicSphereGeometry(3),
        tomoSlice: buildTomographicSliceGeometry(8, 0.24),
        fracturedCap: buildFracturedCapGeometry(8),
        flowArrow: buildDirectionalArrowheadGeometry(),
        astrolabeSpindle: buildAstrolabeSpindleGeometry(8),
        gimbalRingA: buildGimbalRingGeometry(1.0, 0.042, 0.54, 44, 12),
        gimbalRingB: buildGimbalRingGeometry(1.0, 0.034, -0.78, 44, 12),
      };

      for (const type of POLYHEDRON_TYPES) {
        this.instancedMeshes[type] = this._createInstancedMeshHandle(this.geoms[type]);
        this.symbolInstancedMeshes[type] = this._createInstancedMeshHandle(this.geoms[type]);
      }
      this.laminaInstanced = this._createInstancedMeshHandle(this.geoms.laminaPlate);
      this.crownInstanced = this._createInstancedMeshHandle(this.geoms.crownCollar);
      this.plinthInstanced = this._createInstancedMeshHandle(this.geoms.steppedPlinth);
      this.reasoningCollarInstanced = this._createInstancedMeshHandle(this.geoms.torus);
      this.reasoningBeaconInstanced = this._createInstancedMeshHandle(this.geoms.astrolabeSpindle);
      this.cfShearCollarInstanced = this._createInstancedMeshHandle(this.geoms.torus);
      this.cfGhostPlinthInstanced = this._createInstancedMeshHandle(this.geoms.steppedPlinth);
      this.surgicalFulcrumInstanced = this._createInstancedMeshHandle(this.geoms.crownCollar);
      this.sensitivityCollarInstanced = this._createInstancedMeshHandle(this.geoms.crownCollar);
      this.surveyDomeInstanced = this._createInstancedMeshHandle(this.geoms.surveyDome);
      this.commandRingAInstanced = this._createInstancedMeshHandle(this.geoms.gimbalRingA);
      this.commandRingBInstanced = this._createInstancedMeshHandle(this.geoms.gimbalRingB);
      this.commandSpindleInstanced = this._createInstancedMeshHandle(this.geoms.astrolabeSpindle);
      this.proofSealInstanced = this._createInstancedMeshHandle(this.geoms.crownCollar);
      this.proofFracturedCollarInstanced = this._createInstancedMeshHandle(this.geoms.fracturedCap);
      this.stagingApronInstanced = this._createInstancedMeshHandle(this.geoms.octahedron);
      this.fileInstanced = this._createInstancedMeshHandle(this.geoms.fileTablet);
      this.flowBeadInstanced = this._createInstancedMeshHandle(this.geoms.flowArrow);
      this.govSatelliteInstanced = this._createInstancedMeshHandle(this.geoms.octahedron);
      this.govRingInstanced = this._createInstancedMeshHandle(this.geoms.torus);
      this.astrolabeSpindleInstanced = this._createInstancedMeshHandle(this.geoms.astrolabeSpindle);
      this.gimbalRingAInstanced = this._createInstancedMeshHandle(this.geoms.gimbalRingA);
      this.gimbalRingBInstanced = this._createInstancedMeshHandle(this.geoms.gimbalRingB);
      this.proofFracturedInstanced = this._createInstancedMeshHandle(this.geoms.fracturedCap);
      this.govDetailCustodyInstanced = this._createInstancedMeshHandle(this.geoms.octahedron);
      this.govDetailProofInstanced = this._createInstancedMeshHandle(this.geoms.hex_prism);
      this.dualGovSpindleInstanced = this._createInstancedMeshHandle(this.geoms.astrolabeSpindle);
      this.dualGovSealInstanced = this._createInstancedMeshHandle(this.geoms.octahedron);
      this.dualGovGimbalInstanced = this._createInstancedMeshHandle(this.geoms.gimbalRingA);
      this.ecoCoreInstanced = this._createInstancedMeshHandle(this.geoms.hex_prism);
      this.ecoRingInstanced = this._createInstancedMeshHandle(this.geoms.torus);
      this.spacetimeSliceInstanced = this._createInstancedMeshHandle(this.geoms.tomoSlice);
      this.spacetimeCapInstanced = this._createInstancedMeshHandle(this.geoms.fracturedCap);
      this.spacetimeDepInstanced = this._createInstancedMeshHandle(this.geoms.octahedron);
      this.haloInstanced = this._createInstancedMeshHandle(this.geoms.torus);
      this.voxelInstanced = this._createInstancedMeshHandle(this.geoms.voxelCube);
      this.crystalVoxelInstanced = this._createInstancedMeshHandle(this.geoms.voxelCube);
      this.mesoChamberInstanced = this._createInstancedMeshHandle(this.geoms.chamberBox);
      this.chamberInstanced = this._createInstancedMeshHandle(this.geoms.chamberBox);

      this._createMembraneVao(this.geoms.smoothSphere);
      this._createSliceQuadVao();
      this._createEmptyVao();
      this._createShadowDummyTex();
      const initPreset = QUALITY_PRESETS[this.state.quality] || QUALITY_PRESETS.high;
      this._ensureShadowFbo(initPreset.shadowSize || 0);
    } catch (err) {
      this.supported = false;
      this.telemetry.backend = '2d_fallback_init_error';
      this.telemetry.initError = String(err?.message || err);
    }
  }

  _createEmptyVao() { this.emptyVao = this.gl.createVertexArray(); }

  _createShadowDummyTex() {
    const gl = this.gl;
    if (!gl) return;
    if (this.shadowDummyTex) gl.deleteTexture(this.shadowDummyTex);
    const tex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, tex);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.DEPTH_COMPONENT24, 1, 1, 0, gl.DEPTH_COMPONENT, gl.UNSIGNED_INT, null);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_COMPARE_MODE, gl.NONE);
    gl.bindTexture(gl.TEXTURE_2D, null);
    this.shadowDummyTex = tex;
  }

  _ensureShadowFbo(size) {
    const gl = this.gl;
    if (!gl) return;
    const req = size > 0 ? Math.max(512, Math.min(2048, Math.round(size))) : 0;
    if (this.shadowSize === req && (req === 0 || (this.shadowFbo && this.shadowDepthTex))) return;
    if (this.shadowFbo) { gl.deleteFramebuffer(this.shadowFbo); this.shadowFbo = null; }
    if (this.shadowDepthTex) { gl.deleteTexture(this.shadowDepthTex); this.shadowDepthTex = null; }
    this.shadowSize = req;
    if (req === 0) return;

    const tex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, tex);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.DEPTH_COMPONENT24, req, req, 0, gl.DEPTH_COMPONENT, gl.UNSIGNED_INT, null);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_COMPARE_MODE, gl.NONE);

    const fbo = gl.createFramebuffer();
    gl.bindFramebuffer(gl.FRAMEBUFFER, fbo);
    gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.DEPTH_ATTACHMENT, gl.TEXTURE_2D, tex, 0);
    gl.drawBuffers([gl.NONE]);
    gl.readBuffer(gl.NONE);
    const status = gl.checkFramebufferStatus(gl.FRAMEBUFFER);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    gl.bindTexture(gl.TEXTURE_2D, null);

    if (status === gl.FRAMEBUFFER_COMPLETE) {
      this.shadowFbo = fbo;
      this.shadowDepthTex = tex;
      this.shadowSize = req;
    } else {
      gl.deleteFramebuffer(fbo);
      gl.deleteTexture(tex);
      this.shadowFbo = null;
      this.shadowDepthTex = null;
      this.shadowSize = 0;
    }
  }

  _replaceTerrainHandle(prevHandle, meshData) {
    const gl = this.gl;
    if (prevHandle && gl) {
      try {
        gl.deleteVertexArray(prevHandle.vao);
        for (const b of prevHandle.buffers) gl.deleteBuffer(b);
      } catch (_) {}
    }
    if (!gl || !meshData || !meshData.indices || meshData.indices.length === 0) return null;

    const vao = gl.createVertexArray();
    gl.bindVertexArray(vao);
    const buffers = [];

    const pb = gl.createBuffer(); buffers.push(pb);
    gl.bindBuffer(gl.ARRAY_BUFFER, pb);
    gl.bufferData(gl.ARRAY_BUFFER, meshData.positions, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);

    const nb = gl.createBuffer(); buffers.push(nb);
    gl.bindBuffer(gl.ARRAY_BUFFER, nb);
    gl.bufferData(gl.ARRAY_BUFFER, meshData.normals, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(1);
    gl.vertexAttribPointer(1, 3, gl.FLOAT, false, 0, 0);

    const eb = gl.createBuffer(); buffers.push(eb);
    gl.bindBuffer(gl.ARRAY_BUFFER, eb);
    gl.bufferData(gl.ARRAY_BUFFER, meshData.elevations, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(2);
    gl.vertexAttribPointer(2, 1, gl.FLOAT, false, 0, 0);

    const rb = gl.createBuffer(); buffers.push(rb);
    gl.bindBuffer(gl.ARRAY_BUFFER, rb);
    gl.bufferData(gl.ARRAY_BUFFER, meshData.radii, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(3);
    gl.vertexAttribPointer(3, 1, gl.FLOAT, false, 0, 0);

    const ib = gl.createBuffer(); buffers.push(ib);
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, ib);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, meshData.indices, gl.STATIC_DRAW);
    gl.bindVertexArray(null);

    return {
      vao,
      buffers,
      indexCount: meshData.indices.length,
      triangleCount: meshData.triangleCount,
      vertexCount: meshData.vertexCount,
      gridRes: meshData.gridRes,
    };
  }

  _createMembraneVao(geom) {
    const gl = this.gl;
    const vao = gl.createVertexArray();
    gl.bindVertexArray(vao);
    const pb = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, pb);
    gl.bufferData(gl.ARRAY_BUFFER, geom.positions, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);

    const nb = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, nb);
    gl.bufferData(gl.ARRAY_BUFFER, geom.normals, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(1);
    gl.vertexAttribPointer(1, 3, gl.FLOAT, false, 0, 0);

    const ib = gl.createBuffer();
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, ib);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, geom.indices, gl.STATIC_DRAW);
    gl.bindVertexArray(null);
    this.membraneVao = vao;
    this.membraneBuffers = [pb, nb, ib];
    this.membraneIndexCount = geom.indices.length;
    this.membraneTriCount = geom.triangleCount;
  }

  _createSculptedClusterHandle(geom) {
    const gl = this.gl;
    const vao = gl.createVertexArray();
    gl.bindVertexArray(vao);
    const buffers = [];

    const pb = gl.createBuffer();
    buffers.push(pb);
    gl.bindBuffer(gl.ARRAY_BUFFER, pb);
    gl.bufferData(gl.ARRAY_BUFFER, geom.positions, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);

    const nb = gl.createBuffer();
    buffers.push(nb);
    gl.bindBuffer(gl.ARRAY_BUFFER, nb);
    gl.bufferData(gl.ARRAY_BUFFER, geom.normals, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(1);
    gl.vertexAttribPointer(1, 3, gl.FLOAT, false, 0, 0);

    const ib = gl.createBuffer();
    buffers.push(ib);
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, ib);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, geom.indices, gl.STATIC_DRAW);
    gl.bindVertexArray(null);

    const handle = { vao, buffers, indexCount: geom.indices.length, triangleCount: geom.triangleCount, shapeKind: geom.shapeKind };
    this._sculptedHandles.push(handle);
    return handle;
  }

  _disposeSculptedClusters() {
    if (!this.gl) { this._sculptedHandles = []; return; }
    const gl = this.gl;
    for (const h of this._sculptedHandles) {
      try {
        gl.deleteVertexArray(h.vao);
        for (const b of h.buffers) gl.deleteBuffer(b);
      } catch (_) {}
    }
    this._sculptedHandles = [];
  }

  _createSliceQuadVao() {
    const gl = this.gl;
    const uvs = new Float32Array([0, 0, 1, 0, 1, 1, 0, 0, 1, 1, 0, 1]);
    const vao = gl.createVertexArray();
    gl.bindVertexArray(vao);
    const vbo = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, vbo);
    gl.bufferData(gl.ARRAY_BUFFER, uvs, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
    gl.bindVertexArray(null);
    this.sliceVao = vao;
    this.sliceBuffers = [vbo];
  }

  _createInstancedMeshHandle(geom) {
    const gl = this.gl;
    const vao = gl.createVertexArray();
    gl.bindVertexArray(vao);

    const posBuf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, posBuf);
    gl.bufferData(gl.ARRAY_BUFFER, geom.positions, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);

    const normBuf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, normBuf);
    gl.bufferData(gl.ARRAY_BUFFER, geom.normals, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(1);
    gl.vertexAttribPointer(1, 3, gl.FLOAT, false, 0, 0);

    const idxBuf = gl.createBuffer();
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, idxBuf);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, geom.indices, gl.STATIC_DRAW);

    const instBuf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, instBuf);
    const stride = 15 * 4;
    gl.enableVertexAttribArray(2); gl.vertexAttribPointer(2, 3, gl.FLOAT, false, stride, 0); gl.vertexAttribDivisor(2, 1);
    gl.enableVertexAttribArray(3); gl.vertexAttribPointer(3, 3, gl.FLOAT, false, stride, 3 * 4); gl.vertexAttribDivisor(3, 1);
    gl.enableVertexAttribArray(4); gl.vertexAttribPointer(4, 1, gl.FLOAT, false, stride, 6 * 4); gl.vertexAttribDivisor(4, 1);
    gl.enableVertexAttribArray(5); gl.vertexAttribPointer(5, 4, gl.FLOAT, false, stride, 7 * 4); gl.vertexAttribDivisor(5, 1);
    gl.enableVertexAttribArray(6); gl.vertexAttribPointer(6, 4, gl.FLOAT, false, stride, 11 * 4); gl.vertexAttribDivisor(6, 1);
    gl.bindVertexArray(null);
    return {
      vao,
      instBuf,
      buffers: [posBuf, normBuf, idxBuf, instBuf],
      indexCount: geom.indices.length,
      triangleCount: geom.triangleCount,
      instanceCount: 0,
    };
  }

  _uploadInstances(handle, rows) {
    if (!this.gl || !handle) return;
    const gl = this.gl;
    const count = rows.length;
    handle.instanceCount = count;
    if (count === 0) return;
    const data = new Float32Array(count * 15);
    for (let i = 0; i < count; i++) {
      const r = rows[i];
      const o = i * 15;
      data[o + 0] = r.pos[0]; data[o + 1] = r.pos[1]; data[o + 2] = r.pos[2];
      data[o + 3] = r.scale[0]; data[o + 4] = r.scale[1]; data[o + 5] = r.scale[2];
      data[o + 6] = r.rotY || 0;
      data[o + 7] = r.color[0]; data[o + 8] = r.color[1]; data[o + 9] = r.color[2]; data[o + 10] = r.color[3];
      data[o + 11] = r.emissive || 0;
      data[o + 12] = r.stratumIndex ?? 1.5;
      data[o + 13] = r.selected ? 1.0 : 0.0;
      data[o + 14] = r.pickId || 0;
    }
    gl.bindBuffer(gl.ARRAY_BUFFER, handle.instBuf);
    gl.bufferData(gl.ARRAY_BUFFER, data, gl.DYNAMIC_DRAW);
  }

  _ensurePickFbo(w, h) {
    if (!this.gl) return;
    const gl = this.gl;
    const pw = Math.max(64, Math.min(1600, Math.round(w)));
    const ph = Math.max(64, Math.min(1200, Math.round(h)));
    if (this.pickFbo && this.pickW === pw && this.pickH === ph) return;
    if (this.pickFbo) gl.deleteFramebuffer(this.pickFbo);
    if (this.pickTex) gl.deleteTexture(this.pickTex);
    if (this.pickDepth) gl.deleteRenderbuffer(this.pickDepth);

    const tex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, tex);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, pw, ph, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);

    const depth = gl.createRenderbuffer();
    gl.bindRenderbuffer(gl.RENDERBUFFER, depth);
    gl.renderbufferStorage(gl.RENDERBUFFER, gl.DEPTH_COMPONENT24, pw, ph);

    const fbo = gl.createFramebuffer();
    gl.bindFramebuffer(gl.FRAMEBUFFER, fbo);
    gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, tex, 0);
    gl.framebufferRenderbuffer(gl.FRAMEBUFFER, gl.DEPTH_ATTACHMENT, gl.RENDERBUFFER, depth);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);

    this.pickFbo = fbo; this.pickTex = tex; this.pickDepth = depth;
    this.pickW = pw; this.pickH = ph;
    this.pickDirty = true;
  }

  resize(width, height, deviceDpr = 1) {
    const preset = QUALITY_PRESETS[this.state.quality] || QUALITY_PRESETS.high;
    const dpr = Math.min(Math.max(1, deviceDpr), preset.maxDpr);
    const w = Math.max(320, Math.round(width));
    const h = Math.max(240, Math.round(height));
    this.viewport = { w, h, dpr };
    if (this.canvas) {
      this.canvas.width = Math.round(w * dpr);
      this.canvas.height = Math.round(h * dpr);
      this.canvas.style.width = `${w}px`;
      this.canvas.style.height = `${h}px`;
    }
    if (this.supported) {
      this._ensurePickFbo(w, h);
      this._ensureShadowFbo(preset.shadowSize || 0);
    }
    this.pickDirty = true;
  }

  setScene(scene, { degreeMap, markerMap, neighborsById, activeHorizonSet, refitCamera = false, animateMorph = false } = {}) {
    const prevScene = this._scene;
    const prevPlaced = this._cachedLayout?.placed || null;
    const sameRepo = Boolean(
      prevScene && scene
      && prevScene.source?.repo_scope
      && prevScene.source.repo_scope === scene.source?.repo_scope
      && prevScene.source?.mode === scene.source?.mode,
    );
    const isNewScene = this._scene !== scene || !this._cachedLayout;
    this._scene = scene;
    this._degreeMap = degreeMap || new Map();
    this._markerMap = markerMap || new Map();
    this._neighborsById = neighborsById || new Map();
    this._activeHorizonSet = activeHorizonSet || null;

    if (isNewScene) {

      this._cachedLayout = buildSpecimen3DLayout(scene);



      if (sameRepo && prevPlaced && prevPlaced.size >= 3 && this._cachedLayout.placed.size >= 3) {
        const prevPos = new Map();
        for (const [cid, rec] of prevPlaced.entries()) prevPos.set(cid, rec.pos);
        const nextPos = new Map();
        for (const [cid, rec] of this._cachedLayout.placed.entries()) nextPos.set(cid, rec.pos);
        const aligned = alignLayoutProcrustes(prevPos, nextPos);
        this._lastProcrustesAlignment = {
          sharedCount: aligned.sharedCount,
          detR: aligned.detR,
          beforeRMS: aligned.beforeRMS,
          afterRMS: aligned.afterRMS,
        };
        if (aligned.sharedCount >= 3) {
          for (const [cid, rec] of this._cachedLayout.placed.entries()) {
            const np = aligned.alignedPositions.get(cid);
            if (np) rec.pos = np;
          }
          if (this._cachedLayout.topology?.positions instanceof Map) {
            for (const [cid, np] of aligned.alignedPositions.entries()) {
              this._cachedLayout.topology.positions.set(cid, np);
            }
          }
          for (const nd of this._cachedLayout.topology?.nodes || []) {
            const np = aligned.alignedPositions.get(nd.canonicalId);
            if (np) nd.pos = np;
          }

          const R = aligned.rotation;
          const t = aligned.translation;
          const transformPt = (p) => [
            R[0][0] * p[0] + R[0][1] * p[1] + R[0][2] * p[2] + t[0],
            R[1][0] * p[0] + R[1][1] * p[1] + R[1][2] * p[2] + t[1],
            R[2][0] * p[0] + R[2][1] * p[1] + R[2][2] * p[2] + t[2],
          ];
          const rotateVec = (v) => [
            R[0][0] * v[0] + R[0][1] * v[1] + R[0][2] * v[2],
            R[1][0] * v[0] + R[1][1] * v[1] + R[1][2] * v[2],
            R[2][0] * v[0] + R[2][1] * v[1] + R[2][2] * v[2],
          ];
          const rotateCovAxes = (cov) => {
            if (!cov) return;
            if (Array.isArray(cov.centroid)) cov.centroid = transformPt(cov.centroid);
            if (Array.isArray(cov.axes)) cov.axes = cov.axes.map(rotateVec);
          };
          for (const reg of this._cachedLayout.topology?.regions || []) {
            if (Array.isArray(reg.centroid)) reg.centroid = transformPt(reg.centroid);
            rotateCovAxes(reg.covAxes);
          }
          for (const nb of this._cachedLayout.topology?.neighborhoods || []) {
            if (Array.isArray(nb.centroid)) nb.centroid = transformPt(nb.centroid);
            rotateCovAxes(nb.covAxes);
          }
          for (const bundle of [
            ...(this._cachedLayout.topology?.macroBundles || []),
            ...(this._cachedLayout.topology?.mesoBundles || []),
          ]) {
            if (Array.isArray(bundle.controlPoints)) {
              bundle.controlPoints = bundle.controlPoints.map(transformPt);
            }
          }
        }
      } else {
        this._lastProcrustesAlignment = null;
      }
      this.topology = this._cachedLayout.topology;
      this.telemetry.layoutMs = this.topology?.layoutMs || 0;
      const connR = this.topology?.bounds?.connectedRadius || 3.4;
      this.baseDistance = Math.max(8.2, Math.min(20.5, connR * 2.15 + 1.8));
      if (refitCamera || !this._hasInitialCameraFrame) {
        this.resetCamera(true);
        this._hasInitialCameraFrame = true;
      }
      if (animateMorph && sameRepo && prevPlaced && prevPlaced.size > 0 && !this.state.reducedMotion) {
        this._prevLayoutPlaced = prevPlaced;
        this._morphActive = true;
        this._morphStartMs = typeof performance !== 'undefined' ? performance.now() : Date.now();
      } else {
        this._prevLayoutPlaced = null;
        this._morphActive = false;
      }
      if (!sameRepo) {
        this._activeDetail = null;
        this._selectedFilePath = null;
        this._selectedSymbolId = null;
      }
    }
    this.rebuildGeometry();
  }

  setComponentDetail(canonicalId, detailPayload, { selectedFilePath = null, selectedSymbolId = null } = {}) {
    if (!canonicalId || !detailPayload) {
      this._activeDetail = null;
      this._selectedFilePath = null;
      this._selectedSymbolId = null;
      if (this._scene) this.rebuildGeometry();
      return null;
    }
    const rec = this.layoutPlaced.get(canonicalId) || this._cachedLayout?.placed?.get(canonicalId);
    if (!rec) return null;
    const anchorP = this._renderPosMap.get(canonicalId) || rec.pos;
    const layout = buildComponentDetail3DLayout(anchorP, detailPayload, rec.scale);
    this._activeDetail = { canonicalId, detail: detailPayload, layout, anchorPos: anchorP };
    this._selectedFilePath = selectedFilePath;
    this._selectedSymbolId = selectedSymbolId;
    if (this._scene) this.rebuildGeometry();
    return layout;
  }

  setSelectedDetailTarget(filePath, symbolId) {
    this._selectedFilePath = filePath || null;
    this._selectedSymbolId = symbolId || null;
    if (this._scene) this.rebuildGeometry();
  }

  findNearestModuleToFocus() {
    if (!this.layoutList || this.layoutList.length === 0) return null;
    if (this.state.selectedCanonicalId && this.layoutPlaced.has(this.state.selectedCanonicalId)) {
      const sel = this.layoutPlaced.get(this.state.selectedCanonicalId);
      if (sel?.entity?.key?.kind === 'source_component') return sel;
    }
    const tgt = this.cam.target;
    let best = null;
    let bestD = Infinity;
    for (const rec of this.layoutList) {
      if (rec.entity?.key?.kind !== 'source_component') continue;
      const d = Math.hypot(rec.pos[0] - tgt[0], rec.pos[1] - tgt[1], rec.pos[2] - tgt[2]);
      if (d < bestD) { bestD = d; best = rec; }
    }
    return best;
  }

  updateState(partial) {
    let needRebuild = false;
    let themeChanged = false;
    const rebuildKeys = [
      'design', 'mode', 'quality', 'stratumTint', 'theme', 'dissectActive',
      'selectedCanonicalId', 'selectedRegionId', 'hoveredCanonicalId',
      'isolatedCanonicalId', 'voxelMeasure', 'decomposePath',
    ];
    for (const [k, v] of Object.entries(partial || {})) {
      if (k === 'explode') {
        this.state.targetExplode = Math.max(0, Math.min(1, Number(v) || 0));
        if (this.state.reducedMotion) this.state.explode = this.state.targetExplode;
      } else if (k === 'projection') {
        this.cam.projection = v === 'orthographic' ? 'orthographic' : 'perspective';
      } else if (k === 'design') {
        const nextD = VISUAL_DESIGNS[v] ? v : 'mineral_manifold';
        if (this.state.design !== nextD) {
          this.state.design = nextD;
          needRebuild = true;
        }
      } else {
        if (k === 'theme' && this.state.theme !== v) themeChanged = true;
        if (rebuildKeys.includes(k) && this.state[k] !== v) needRebuild = true;
        this.state[k] = v;
      }
    }
    if (partial && 'quality' in partial) {
      const safeDpr = (this.canvas?.ownerDocument?.defaultView?.devicePixelRatio) || this.viewport.dpr || 1;
      this.resize(this.viewport.w, this.viewport.h, safeDpr);
    }
    if (needRebuild && this._scene) this.rebuildGeometry();
    if (themeChanged) {
      if (this.ecosystemState?.active) this._rebuildEcosystemGeometry();
      if (this.spacetimeState?.active) this._rebuildSpacetimeGeometry();
      if (this.frontierState?.sensitivityActive) this._rebuildSensitivityOverlay();
    }
    this.pickDirty = true;
  }

  orbitBy(dYaw, dPitch) {
    this.cam.targetYaw += dYaw;
    this.cam.targetPitch = Math.max(-1.25, Math.min(1.25, this.cam.targetPitch + dPitch));
    if (this.state.reducedMotion) {
      this.cam.yaw = this.cam.targetYaw;
      this.cam.pitch = this.cam.targetPitch;
    }
    this.pickDirty = true;
  }

  panBy(dxCss, dyCss) {
    const scale = (this.cam.targetDistance / Math.max(300, this.viewport.h)) * 1.15;
    const cy = Math.cos(this.cam.yaw);
    const sy = Math.sin(this.cam.yaw);
    const right = [cy, 0, -sy];
    const limit = Math.max(9, (this.topology?.bounds?.radius || 6) * 1.3);
    this.cam.targetFocus = [
      Math.max(-limit, Math.min(limit, this.cam.targetFocus[0] - right[0] * dxCss * scale)),
      Math.max(-limit * 0.7, Math.min(limit * 0.7, this.cam.targetFocus[1] + dyCss * scale)),
      Math.max(-limit, Math.min(limit, this.cam.targetFocus[2] - right[2] * dxCss * scale)),
    ];
    if (this.state.reducedMotion) this.cam.target = [...this.cam.targetFocus];
    this.pickDirty = true;
  }

  zoomBy(factor) {
    const minDist = 1.05;
    const maxDist = Math.max(36.0, this.baseDistance * 3.25);
    this.cam.targetDistance = Math.max(minDist, Math.min(maxDist, this.cam.targetDistance / factor));
    if (this.state.reducedMotion) this.cam.distance = this.cam.targetDistance;
    this.pickDirty = true;
  }

  setDimensions(dims = {}, governanceBlend) {
    const prev = this.state.dimensions || { structure: true, flow: false, volume: false, governance: false, time: false };
    const next = {
      structure: true,
      flow: dims.flow !== undefined ? Boolean(dims.flow) : prev.flow,
      volume: dims.volume !== undefined ? Boolean(dims.volume) : prev.volume,
      governance: dims.governance !== undefined ? Boolean(dims.governance) : prev.governance,
      time: dims.time !== undefined ? Boolean(dims.time) : prev.time,
    };
    const nextBlend = Number.isFinite(governanceBlend)
      ? Math.max(0.05, Math.min(1.0, governanceBlend))
      : this.state.governanceBlend;
    const changed = next.flow !== prev.flow
      || next.volume !== prev.volume
      || next.governance !== prev.governance
      || next.time !== prev.time
      || Math.abs(nextBlend - this.state.governanceBlend) > 1e-3;
    this.state.dimensions = next;
    this.state.governanceBlend = nextBlend;
    if (changed && this._scene) {
      this.rebuildGeometry();
    }
    this.pickDirty = true;
    return { dimensions: { ...next }, governanceBlend: nextBlend };
  }

  probeGpuTimerQuery() {
    if (!this.gl) {
      this._gpuTimerExt = null;
      this.telemetry.gpuTimerQueryAvailable = false;
      this.telemetry.gpuTimerQueryDisjoint = false;
      this.telemetry.lastGpuFrameMs = null;
      return { available: false, disjoint: false, extension: 'EXT_disjoint_timer_query_webgl2' };
    }
    let ext = null;
    try {
      ext = this.gl.getExtension('EXT_disjoint_timer_query_webgl2');
    } catch (_) {
      ext = null;
    }
    this._gpuTimerExt = ext || null;
    this.telemetry.gpuTimerQueryAvailable = Boolean(ext);
    this.telemetry.gpuTimerQueryDisjoint = false;
    if (!ext) {
      this.telemetry.lastGpuFrameMs = null;
    }
    return {
      available: Boolean(ext),
      disjoint: Boolean(this.telemetry.gpuTimerQueryDisjoint),
      extension: 'EXT_disjoint_timer_query_webgl2',
    };
  }

  _pollGpuTimerQueries() {
    const gl = this.gl;
    const ext = this._gpuTimerExt;
    if (!gl || !ext || this._gpuTimerQueries.length === 0) return;
    let disjoint = false;
    try {
      disjoint = Boolean(gl.getParameter(ext.GPU_DISJOINT_EXT));
    } catch (_) {
      disjoint = true;
    }
    if (disjoint) {
      this.telemetry.gpuTimerQueryDisjoint = true;
      this.telemetry.lastGpuFrameMs = null;
      for (const q of this._gpuTimerQueries) {
        try { gl.deleteQuery(q); } catch (_) {}
      }
      this._gpuTimerQueries.length = 0;
      return;
    }
    while (this._gpuTimerQueries.length > 0) {
      const q = this._gpuTimerQueries[0];
      const available = gl.getQueryParameter(q, gl.QUERY_RESULT_AVAILABLE);
      if (!available) break;
      const ns = gl.getQueryParameter(q, gl.QUERY_RESULT);
      this._gpuTimerQueries.shift();
      try { gl.deleteQuery(q); } catch (_) {}
      if (Number.isFinite(Number(ns)) && Number(ns) >= 0) {
        this.telemetry.lastGpuFrameMs = Math.round((Number(ns) / 1e6) * 1000) / 1000;
      }
    }
  }

  getPerfTelemetry() {
    const ft = this.telemetry.frameTimesMs || [];
    const sorted = [...ft].sort((a, b) => a - b);
    const pct = (p) => (sorted.length ? sorted[Math.min(sorted.length - 1, Math.floor(sorted.length * p))] : 0);
    return {
      backend: this.telemetry.backend,
      glRenderer: this.telemetry.glRenderer,
      fps: this.telemetry.fps,
      drawCalls: this.telemetry.drawCalls,
      triangles: this.telemetry.triangles,
      instances: this.telemetry.instances,
      lastCpuSubmitMs: this.telemetry.lastCpuSubmitMs,
      cpuSubmitP50Ms: pct(0.5),
      cpuSubmitP95Ms: pct(0.95),
      gpuTimerQueryAvailable: this.telemetry.gpuTimerQueryAvailable,
      gpuTimerQueryDisjoint: this.telemetry.gpuTimerQueryDisjoint,
      lastGpuFrameMs: this.telemetry.lastGpuFrameMs,
      analyticalField: this.state.analyticalField,
      metricsStratum: this.state.metricsStratum,
    };
  }

  setQuantitativeMetrics(metricsPayload, analyticalField = null, stratum = null) {
    if (metricsPayload !== undefined) {
      this._quantitativeMetrics = metricsPayload || null;
    }
    if (analyticalField) {
      this.state.analyticalField = String(analyticalField);
      this.telemetry.analyticalField = this.state.analyticalField;
    }
    if (stratum) {
      this.state.metricsStratum = stratum === 'full_graph' ? 'full_graph' : 'code_graph';
    }
    this._analyticalProfile = computeModuleAnalyticalProfile(this._quantitativeMetrics, this.state.metricsStratum);
    if (this._scene && this.supported) {
      this.rebuildGeometry();
    }
    return this._analyticalProfile;
  }

  setReasoningOverlay(reasoningResult) {
    this._reasoningResult = reasoningResult || null;
    if (this._scene && this.supported) {
      this.rebuildGeometry();
    }
    return this.getReasoningRenderDiagnostics();
  }

  _createDefaultFrontierState() {
    return {
      wendlandEnabled: false,
      wendlandSigma: WENDLAND_DEFAULT_SIGMA,
      wendlandField: buildWendlandKernelField([], WENDLAND_DEFAULT_SIGMA),
      counterfactualResult: null,
      counterfactualOverlay: null,
      surgicalResult: null,
      programResult: null,
      stageFilaments: [],
      splitMode: SPLIT_MODES.OFF,
      splitRatio: 0.50,
      splitMeta: {},
      sensitivityActive: false,
      sensitivityOverlay: null,
      sensitivityCollars: [],
      sensitivityKernelField: null,
      sensitivityMaxHorizontalDrift: 0,
      preSensitivityField: null,
      preSensitivityWendlandEnabled: null,
      preSensitivityWendlandSigma: null,
    };
  }

  setWendlandStrata({ enabled = false, sigma = WENDLAND_DEFAULT_SIGMA, entries = null } = {}) {
    this.frontierState.wendlandEnabled = Boolean(enabled);
    this.frontierState.wendlandSigma = Math.max(0.35, Math.min(4.0, Number(sigma) || WENDLAND_DEFAULT_SIGMA));
    if (Array.isArray(entries)) {
      this.frontierState.wendlandField = buildWendlandKernelField(entries, this.frontierState.wendlandSigma);
    } else {
      this._rebuildWendlandFieldFromLayout();
    }
    return this.getFrontierDiagnostics();
  }

  setCounterfactualOverlay(cfResult) {
    const beforeXZ = this._snapshotHorizontalXZ();
    const unwrapped = (cfResult && !Array.isArray(cfResult.removed_edges) && cfResult.counterfactual)
      ? cfResult.counterfactual
      : (cfResult || null);
    this.frontierState.counterfactualResult = unwrapped;
    this._rebuildFrontierOverlays();
    this.frontierState.sensitivityMaxHorizontalDrift = Math.max(
      this.frontierState.sensitivityMaxHorizontalDrift || 0,
      this._measureHorizontalXZDrift(beforeXZ),
    );
    return this.getFrontierDiagnostics();
  }

  _snapshotHorizontalXZ() {
    const snap = new Map();
    if (this._renderPosMap instanceof Map) {
      for (const [k, pos] of this._renderPosMap.entries()) {
        if (pos && pos.length >= 3) snap.set(k, [pos[0], pos[2]]);
      }
    }
    return snap;
  }

  _measureHorizontalXZDrift(beforeSnap) {
    if (!(beforeSnap instanceof Map) || beforeSnap.size === 0 || !(this._renderPosMap instanceof Map)) {
      return 0;
    }
    let maxDrift = 0;
    for (const [k, prev] of beforeSnap.entries()) {
      const cur = this._renderPosMap.get(k);
      if (!cur || cur.length < 3) continue;
      const d = Math.hypot(cur[0] - prev[0], cur[2] - prev[2]);
      if (d > maxDrift) maxDrift = d;
    }
    return maxDrift;
  }

  _resolveModuleRenderPos(modId, canonicalId = null) {
    const candidates = [];
    if (canonicalId) candidates.push(String(canonicalId));
    if (modId) {
      candidates.push(String(modId));
      candidates.push(`mod::${modId}`);
    }
    if (this._renderPosMap instanceof Map) {
      for (const key of candidates) {
        if (this._renderPosMap.has(key)) return this._renderPosMap.get(key);
      }
      if (modId) {
        const suffix = `::${modId}`;
        for (const [k, v] of this._renderPosMap.entries()) {
          if (k === modId || k.endsWith(suffix)) return v;
        }
      }
    }
    const list = this._cachedLayout?.list || [];
    for (const rec of list) {
      const cid = rec?.entity?.canonical_id || '';
      const short = rec?.entity?.key?.id || rec?.entity?.id || rec?.entity?.label || '';
      if ((canonicalId && cid === canonicalId) || (modId && (short === modId || cid === modId || cid.endsWith(`::${modId}`)))) {
        return rec.pos || null;
      }
    }
    return null;
  }

  _rebuildSensitivityOverlay() {
    const fs = this.frontierState;
    const ov = fs.sensitivityOverlay;
    if (!fs.sensitivityActive || !ov || !ov.active) {
      fs.sensitivityCollars = [];
      fs.sensitivityKernelField = null;
      if (this.supported && this.gl && this.sensitivityCollarInstanced) {
        this._uploadInstances(this.sensitivityCollarInstanced, []);
      }
      return;
    }

    const sigma = Number.isFinite(Number(ov.sigma))
      ? Math.max(0.35, Math.min(4.0, Number(ov.sigma)))
      : SENSITIVITY_SIGMA_DEFAULT;
    fs.wendlandSigma = sigma;

    const seeds = Array.isArray(ov.kernelSeeds) ? ov.kernelSeeds : [];
    const resolved = [];
    for (const seed of seeds) {
      const pos = this._resolveModuleRenderPos(seed.module_id || seed.id, seed.canonical_id);
      const x = pos ? Number(pos[0]) : (seed.x !== null && seed.x !== undefined ? Number(seed.x) : NaN);
      const z = pos ? Number(pos[2]) : (seed.z !== null && seed.z !== undefined ? Number(seed.z) : NaN);
      const w = Number(seed.weight ?? seed.scalar ?? 0);
      if (!Number.isFinite(x) || !Number.isFinite(z) || !Number.isFinite(w) || w <= 0) continue;
      const cls = String(seed.classification || 'neutral_or_local');
      const classCode = Number.isFinite(Number(seed.classCode))
        ? Number(seed.classCode)
        : (SENSITIVITY_CLASS_CODE[cls] ?? 1.0);
      resolved.push({
        id: String(seed.module_id || seed.id || ''),
        x,
        z,
        weight: w,
        classification: cls,
        classCode,
      });
    }
    const top = resolved.slice(0, 16);
    const maxW = top.reduce((mx, item) => Math.max(mx, item.weight), 0) || 1.0;

    const packed = new Float32Array(16 * 4);
    const centers = new Float32Array(16 * 2);
    const weights = new Float32Array(16);
    const classCodes = new Float32Array(16);
    for (let i = 0; i < top.length; i++) {
      const nw = Math.min(1.0, top[i].weight / Math.max(1e-6, maxW));
      packed[i * 4 + 0] = top[i].x;
      packed[i * 4 + 1] = top[i].z;
      packed[i * 4 + 2] = nw;
      packed[i * 4 + 3] = top[i].classCode;
      centers[i * 2 + 0] = top[i].x;
      centers[i * 2 + 1] = top[i].z;
      weights[i] = nw;
      classCodes[i] = top[i].classCode;
    }

    const field = {
      sigma: Math.round(sigma * 100) / 100,
      count: top.length,
      packed,
      centers,
      weights,
      classCodes,
      formula: 'phi(r) = (1 - r/sigma)^4 * (4r/sigma + 1), r < sigma',
    };
    fs.sensitivityKernelField = field;
    fs.wendlandField = field;
    fs.wendlandEnabled = true;

    const isLight = this.state.theme === 'light';
    const themeKey = isLight ? 'light' : 'dark';
    const collarRows = [];
    const collarMeta = [];
    const mods = Array.isArray(ov.modules) ? ov.modules : [];
    for (const mod of mods) {
      const cls = mod?.classification;
      if (cls !== 'fragility_cliff' && cls !== 'rebound_trap' && cls !== 'super_linear_leverage') {
        continue;
      }
      const pos = this._resolveModuleRenderPos(mod.module_id, mod.canonical_id)
        || (Number.isFinite(Number(mod.x)) && Number.isFinite(Number(mod.z)) ? [Number(mod.x), 0, Number(mod.z)] : null);
      const palEntry = SENSITIVITY_PALETTE[cls] || SENSITIVITY_PALETTE.neutral_or_local;
      const col = [...palEntry[themeKey]];
      const scaleMult = cls === 'fragility_cliff' ? 1.16 : (cls === 'rebound_trap' ? 1.08 : 1.04);
      const emis = cls === 'fragility_cliff' ? 0.56 : (cls === 'rebound_trap' ? 0.48 : 0.44);
      collarMeta.push({
        module_id: mod.module_id,
        classification: cls,
        theme: themeKey,
        color: col,
        pos: pos ? [pos[0], pos[1] + 0.05, pos[2]] : null,
      });
      if (!pos) continue;
      collarRows.push({
        pos: [pos[0], pos[1] + 0.05, pos[2]],
        scale: [0.36 * scaleMult, 0.34 * scaleMult, 0.36 * scaleMult],
        rotY: 0,
        color: col,
        emissive: emis,
        stratumIndex: 1.5,
        selected: cls === 'fragility_cliff',
        pickId: 0,
      });
    }
    fs.sensitivityCollars = collarMeta;
    if (this.supported && this.gl && this.sensitivityCollarInstanced) {
      this._uploadInstances(this.sensitivityCollarInstanced, collarRows);
    }
  }

  setSensitivityField(sensitivityOverlay) {
    const fs = this.frontierState;
    const beforeXZ = this._snapshotHorizontalXZ();

    if (!sensitivityOverlay) {
      fs.sensitivityOverlay = null;
      fs.sensitivityActive = false;
      fs.sensitivityCollars = [];
      fs.sensitivityKernelField = null;
      if (this.state.analyticalField === 'structural_sensitivity') {
        this.state.analyticalField = fs.preSensitivityField || 'committed_bytes';
        this.telemetry.analyticalField = this.state.analyticalField;
      }
      if (fs.preSensitivityWendlandEnabled !== null) {
        fs.wendlandEnabled = fs.preSensitivityWendlandEnabled;
      } else {
        fs.wendlandEnabled = false;
      }
      if (fs.preSensitivityWendlandSigma !== null) {
        fs.wendlandSigma = fs.preSensitivityWendlandSigma;
      } else {
        fs.wendlandSigma = WENDLAND_DEFAULT_SIGMA;
      }
      fs.preSensitivityField = null;
      fs.preSensitivityWendlandEnabled = null;
      fs.preSensitivityWendlandSigma = null;
      if (this.supported && this.gl && this.sensitivityCollarInstanced) {
        this._uploadInstances(this.sensitivityCollarInstanced, []);
      }
      if (this._scene && this.supported) {
        this.rebuildGeometry();
      } else {
        this._rebuildWendlandFieldFromLayout();
      }
      fs.sensitivityMaxHorizontalDrift = this._measureHorizontalXZDrift(beforeXZ);
      return this.getDesignSpaceStats();
    }

    const normalized = (
      Array.isArray(sensitivityOverlay.kernelSeeds)
      && sensitivityOverlay.moduleById
      && typeof sensitivityOverlay.moduleById === 'object'
    )
      ? sensitivityOverlay
      : computeSensitivityOverlayFromSpectrum(sensitivityOverlay);

    if (!normalized || !normalized.active) {
      return this.setSensitivityField(null);
    }

    if (!fs.sensitivityActive) {
      fs.preSensitivityField = this.state.analyticalField || 'committed_bytes';
      fs.preSensitivityWendlandEnabled = Boolean(fs.wendlandEnabled);
      fs.preSensitivityWendlandSigma = fs.wendlandSigma || WENDLAND_DEFAULT_SIGMA;
    }

    fs.sensitivityOverlay = normalized;
    fs.sensitivityActive = true;
    this.state.analyticalField = 'structural_sensitivity';
    this.telemetry.analyticalField = 'structural_sensitivity';
    this._rebuildSensitivityOverlay();

    if (this._scene && this.supported) {
      this.rebuildGeometry();
    }
    fs.sensitivityMaxHorizontalDrift = this._measureHorizontalXZDrift(beforeXZ);
    return this.getDesignSpaceStats();
  }

  getDesignSpaceStats() {
    const fs = this.frontierState || {};
    const ov = fs.sensitivityOverlay;
    const active = Boolean(fs.sensitivityActive && ov && ov.active);
    const counts = ov?.counts || {};
    return {
      sensitivityActive: active,
      analyticalField: this.state?.analyticalField || 'committed_bytes',
      sigma: active ? (fs.wendlandSigma || SENSITIVITY_SIGMA_DEFAULT) : null,
      kernelCount: active ? (fs.sensitivityKernelField?.count || fs.wendlandField?.count || 0) : 0,
      cliffCount: active ? Number(counts.fragility_cliff || 0) : 0,
      trapCount: active ? Number(counts.rebound_trap || 0) : 0,
      leverageCount: active ? Number(counts.super_linear_leverage || 0) : 0,
      improvementCount: active ? Number(counts.improvement || 0) : 0,
      collarCount: active ? (fs.sensitivityCollars?.length || 0) : 0,
      maxHorizontalDrift: fs.sensitivityMaxHorizontalDrift || 0,
    };
  }

  setSurgicalOverlay(surgicalResult) {
    this.frontierState.surgicalResult = surgicalResult || null;
    this._rebuildFrontierOverlays();
    return this.getFrontierDiagnostics();
  }

  setProgramFilaments(programResult) {
    this.frontierState.programResult = programResult || null;
    this._rebuildFrontierOverlays();
    return this.getFrontierDiagnostics();
  }

  setSplitComparator({ mode = SPLIT_MODES.OFF, ratio = 0.50, meta = {} } = {}) {
    const m = (mode === SPLIT_MODES.REVISION_AB || mode === SPLIT_MODES.OBSERVED_VS_COUNTERFACTUAL) ? mode : SPLIT_MODES.OFF;
    this.frontierState.splitMode = m;
    this.frontierState.splitRatio = Math.max(0.25, Math.min(0.75, Number(ratio) || 0.50));
    this.frontierState.splitMeta = { ...(meta || {}) };
    return this.getFrontierDiagnostics();
  }

  getFrontierDiagnostics() {
    const fs = this.frontierState;
    return {
      wendlandEnabled: fs.wendlandEnabled,
      wendlandSigma: fs.wendlandSigma,
      wendlandKernelCount: fs.wendlandField?.count || 0,
      counterfactualActive: Boolean(fs.counterfactualOverlay?.active),
      severedEdgeCount: fs.counterfactualOverlay?.severedEdges?.length || 0,
      shearCollarCount: fs.counterfactualOverlay?.shearCollars?.length || 0,
      recessedPlinthCount: fs.counterfactualOverlay?.recessedPlinths?.length || 0,
      articulationFulcrumCount: this.surgicalFulcrumInstanced?.instanceCount || 0,
      stageFilamentCount: fs.stageFilaments?.length || 0,
      splitMode: fs.splitMode,
      splitRatio: fs.splitRatio,
      singleWebGLContext: true,
      designSpace: this.getDesignSpaceStats(),
    };
  }

  _rebuildWendlandFieldFromLayout() {
    if (this.frontierState?.sensitivityActive && this.frontierState?.sensitivityOverlay?.active) {
      this._rebuildSensitivityOverlay();
      return;
    }
    const entries = [];
    const list = this._cachedLayout?.list || [];
    const metricsMap = new Map();
    const mods = this._analyticalProfile?.metricsById;
    if (mods instanceof Map) {
      for (const [k, v] of mods.entries()) metricsMap.set(k, v);
    }
    const apSet = new Set(
      (this.frontierState.surgicalResult?.articulation_and_bridges?.articulation_points || []).map((a) => a.module_id),
    );
    for (const rec of list) {
      const cid = rec?.entity?.canonical_id || '';
      const short = rec?.entity?.id || rec?.entity?.label || cid;
      const pos = this._renderPosMap?.get(cid) || rec.pos;
      if (!pos) continue;
      const m = metricsMap.get(short) || metricsMap.get(cid);
      let weight = Math.log2(Math.max(2, (rec?.entity?.source_bytes || rec?.entity?.approx_lines || 64)));
      if (m) {
        weight = Math.max(0.15, (m.cb_dir || 0) * 12.0 + (m.cb_undir || 0) * 6.0 + (m.in_scc ? 1.4 : 0) + (apSet.has(short) ? 2.2 : 0));
      } else if (apSet.has(short)) {
        weight += 3.0;
      }
      entries.push({ id: short, x: pos[0], z: pos[2], weight });
    }
    this.frontierState.wendlandField = buildWendlandKernelField(entries, this.frontierState.wendlandSigma);
  }

  _rebuildFrontierOverlays() {
    if (!this.supported || !this.gl) return;
    this._rebuildWendlandFieldFromLayout();

    const isLight = this.state.theme === 'light';
    const amberCol = isLight ? [0.78, 0.48, 0.14, 0.94] : [0.88, 0.62, 0.24, 0.96];
    const ghostSlateCol = isLight ? [0.28, 0.42, 0.56, 0.72] : [0.46, 0.64, 0.82, 0.76];
    const fulcrumCol = isLight ? [0.76, 0.40, 0.12, 0.96] : [0.92, 0.68, 0.26, 0.98];

    const cfOverlay = buildCounterfactualVisualOverlay(this.frontierState.counterfactualResult, this._renderPosMap);
    this.frontierState.counterfactualOverlay = cfOverlay;
    const shearRows = [];
    const plinthRows = [];
    const ghostTubeDefs = [];

    if (cfOverlay && cfOverlay.active) {
      for (const sc of cfOverlay.shearCollars) {
        shearRows.push({
          pos: [sc.pos[0], sc.pos[1] + 0.04, sc.pos[2]],
          scale: [0.34, 0.34, 0.34],
          rotY: 0,
          color: amberCol,
          emissive: 0.46,
          stratumIndex: 1.5,
          selected: true,
          pickId: 0,
        });
      }
      for (const rp of cfOverlay.recessedPlinths) {
        plinthRows.push({
          pos: rp.pos,
          scale: [0.36, 0.12, 0.36],
          rotY: 0,
          color: ghostSlateCol,
          emissive: 0.26,
          stratumIndex: 1.5,
          selected: false,
          pickId: 0,
        });
      }
      for (const se of cfOverlay.severedEdges) {
        const midY = Math.max(se.p0[1], se.p1[1]) + 0.42;
        ghostTubeDefs.push({
          from: [se.p0[0], se.p0[1] + 0.10, se.p0[2]],
          to: [se.p1[0], se.p1[1] + 0.10, se.p1[2]],
          c1: [se.p0[0] * 0.67 + se.p1[0] * 0.33, midY, se.p0[2] * 0.67 + se.p1[2] * 0.33],
          c2: [se.p0[0] * 0.33 + se.p1[0] * 0.67, midY, se.p0[2] * 0.33 + se.p1[2] * 0.67],
          radius: 0.024,
          color: [0.56, 0.74, 0.90, 0.92],
          emissive: 0.42,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'solid',
          addArrow: true,
          taperDirection: false,
        });
      }
    }
    this._uploadInstances(this.cfShearCollarInstanced, shearRows);
    this._uploadInstances(this.cfGhostPlinthInstanced, plinthRows);
    this.cfGhostEdgeMesh = this._replaceTubeMesh(
      this.cfGhostEdgeMesh,
      buildSweptBezierTubesMesh(ghostTubeDefs, { tubeSegs: 12, radialSegs: 7 }),
    );

    const fulcrumRows = [];
    const aps = this.frontierState.surgicalResult?.articulation_and_bridges?.articulation_points || [];
    for (const ap of aps) {
      let pos = this._renderPosMap?.get(ap.module_id) || this._renderPosMap?.get('mod::' + ap.module_id);
      if (!pos && this._renderPosMap) {
        for (const [k, v] of this._renderPosMap.entries()) {
          if (k === ap.module_id || k.endsWith('::' + ap.module_id)) { pos = v; break; }
        }
      }
      if (!pos) continue;
      const boost = ap.cb_dir === 0 ? 1.24 : 1.0;
      fulcrumRows.push({
        pos: [pos[0], pos[1] + 0.02, pos[2]],
        scale: [0.36 * boost, 0.32 * boost, 0.36 * boost],
        rotY: 0,
        color: fulcrumCol,
        emissive: ap.cb_dir === 0 ? 0.56 : 0.34,
        stratumIndex: 1.5,
        selected: ap.cb_dir === 0,
        pickId: 0,
      });
    }
    this._uploadInstances(this.surgicalFulcrumInstanced, fulcrumRows);

    const filaments = buildStageLineageFilaments(this.frontierState.programResult, this._renderPosMap);
    this.frontierState.stageFilaments = filaments;
    const filDefs = filaments.map((f) => {
      const midY = Math.max(f.p0[1], f.p1[1]) + 0.38;
      return {
        from: f.p0,
        to: f.p1,
        c1: [f.p0[0] * 0.65 + f.p1[0] * 0.35, midY, f.p0[2] * 0.65 + f.p1[2] * 0.35],
        c2: [f.p0[0] * 0.35 + f.p1[0] * 0.65, midY, f.p0[2] * 0.35 + f.p1[2] * 0.65],
        radius: 0.012,
        color: f.hypotheticalDerived ? [0.54, 0.72, 0.88, 0.85] : [0.84, 0.68, 0.38, 0.82],
        emissive: 0.34,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'solid',
        addArrow: true,
        taperDirection: true,
      };
    });
    this.stageFilamentMesh = this._replaceTubeMesh(
      this.stageFilamentMesh,
      buildSweptBezierTubesMesh(filDefs, { tubeSegs: 10, radialSegs: 6 }),
    );
  }

  getReasoningRenderDiagnostics() {
    return {
      ...this._reasoningDiagnostics,
      partitionCenters: (this._reasoningPartitionCenters || []).map((p) => ({
        key: p.key,
        label: p.label,
        count: p.count,
        total: p.total,
        center: [...p.center],
        radius: p.radius,
        color: [...p.color],
      })),
    };
  }

  getProjectedEntityScreenPoints(viewportW, viewportH) {
    const out = [];
    if (!this._cachedLayout || !this.viewProj) return out;
    const w = Math.max(1, Number(viewportW) || 1);
    const h = Math.max(1, Number(viewportH) || 1);
    for (const rec of this._cachedLayout.list || []) {
      const cid = rec?.entity?.canonical_id;
      if (!cid) continue;
      const wp = this._renderPosMap?.get(cid) || rec.pos;
      if (!wp) continue;
      const sp = projectWorldToScreen(wp, this.viewProj, w, h);
      if (sp && sp.visible) {
        out.push({
          canonicalId: cid,
          shortId: rec.entity?.key?.id || cid,
          label: rec.entity?.label || rec.entity?.key?.id || cid,
          x: sp.x,
          y: sp.y,
          visible: true,
        });
      }
    }
    return out;
  }

  setGovernanceOverlayData(overlay, revisionSha = '') {
    this._govOverlayData = overlay || null;
    this._govOverlayRevSha = String(revisionSha || '');
    if (this._scene && this.state.dimensions?.governance) {
      this.rebuildGeometry();
    }
    return this._govIntersection;
  }

  _disposeDualGovSculptedClusters() {
    if (!this.gl) { this._dualGovSculptedHandles = []; return; }
    const gl = this.gl;
    for (const h of this._dualGovSculptedHandles) {
      try {
        gl.deleteVertexArray(h.vao);
        for (const b of h.buffers) gl.deleteBuffer(b);
      } catch (_) {}
    }
    this._dualGovSculptedHandles = [];
  }

  setGovernanceSceneForDual(govScene, overlay = null, revisionSha = '') {
    const prevDualPositions = this._dualGovLayout?.positions || null;
    const sameGovRepo = Boolean(
      this._dualGovScene && govScene
      && this._dualGovScene.source?.repo_scope
      && this._dualGovScene.source.repo_scope === govScene.source?.repo_scope,
    );
    this._dualGovScene = govScene || null;
    if (overlay !== undefined && overlay !== null) this._govOverlayData = overlay;
    if (revisionSha) this._govOverlayRevSha = String(revisionSha);
    if (govScene && Array.isArray(govScene.entities) && govScene.entities.length > 0) {
      this._dualGovLayout = computeGovernanceTopologyLayout(govScene, {
        prevPositions: sameGovRepo ? prevDualPositions : null,
      });
    } else {
      this._dualGovLayout = null;
    }
    if (this._scene && this.state.dimensions?.governance) {
      this.rebuildGeometry();
    }
    return this.getDualManifoldStats();
  }

  setGovernanceTaskDetail(canonicalId, trajectory = null) {
    if (!canonicalId || !this._scene) {
      this._activeGovDetail = null;
      if (this._scene) this.rebuildGeometry();
      return null;
    }
    const rec = this.layoutPlaced.get(canonicalId) || this._cachedLayout?.placed?.get(canonicalId);
    if (!rec) {
      this._activeGovDetail = null;
      return null;
    }
    const layout = buildGovernanceTaskDetailLayout(rec.pos, rec.entity, this._scene, trajectory, rec.scale || 0.16);
    this._activeGovDetail = { canonicalId, entity: rec.entity, trajectory, layout, anchorPos: rec.pos };
    this.rebuildGeometry();
    return layout;
  }

  getDualManifoldStats() {
    const dc = this._dualComposition;
    return {
      active: Boolean(dc && (dc.mode === 'unified_battlespace' || dc.mode === 'dual_manifold')),
      mode: dc ? dc.mode : (this._scene?.source?.mode === 'git_codebase_mesh' ? 'codebase_only' : 'governance_only'),
      stackedPlanes: Boolean(dc && dc.stackedPlanes),
      blend: Number(this.state.governanceBlend) || 0,
      sep: dc ? (dc.sep || 0) : 0,
      codeYOffset: dc ? dc.codeYOffset : 0,
      govYOffset: dc ? dc.govYOffset : 0,
      filamentCount: dc ? (dc.filaments || []).length : 0,
      surveyPerimeters: dc ? (dc.surveyPerimeters || []).length : 0,
      commandRings: dc ? (dc.commandRings || []).length : 0,
      proofSeals: dc ? (dc.proofSeals || []).length : 0,
      blockerStruts: dc ? (dc.blockerStruts || []).length : 0,
      trajectoryArcs: dc ? (dc.trajectoryArcs || []).length : 0,
      stagingApronCount: dc ? (dc.stagingApron || []).length : 0,
      rejectedMismatch: Boolean(dc?.rejectedMismatch),
      govEntityCount: this._dualGovLayout ? (this._dualGovLayout.nodes || []).length : 0,
      codeEntityCount: this._cachedLayout ? (this._cachedLayout.list || []).length : 0,
      govPotentialSpan: this._dualGovLayout?.diagnostics?.governancePotentialSpan ?? this.topology?.diagnostics?.governancePotentialSpan ?? 0,
      workstreamCount: this._dualGovLayout?.diagnostics?.workstreamCount ?? this.topology?.diagnostics?.workstreamCount ?? 0,
      dualDissect: this._dualFocalBlast
        ? {
            focusCanonicalId: this._dualFocalBlast.focusCanonicalId,
            focusStratum: this._dualFocalBlast.focusStratum,
            codeUpstreamCount: this._dualFocalBlast.codeUpstream.size,
            codeDownstream1Count: this._dualFocalBlast.codeDownstream1.size,
            govConnectedCount: this._dualFocalBlast.govConnected.size,
            govBlockerCount: this._dualFocalBlast.govBlockers.size,
            activeFilamentCount: this._dualFocalBlast.activeFilamentIds.size,
          }
        : null,
    };
  }

  getPbrStats() {
    const preset = QUALITY_PRESETS[this.state.quality] || QUALITY_PRESETS.high;
    return {
      pbrEnabled: Boolean(this.supported),
      brdf: 'Cook-Torrance GGX',
      toneMapping: 'ACESFilmic',
      quality: this.state.quality,
      shadowMapSize: this.shadowSize || 0,
      shadowPassActive: Boolean(this.shadowSize > 0 && this.shadowFbo && this.shadowDepthTex),
      pcfTaps: this.shadowSize > 0 ? 9 : 0,
      terrainGridRes: this.terrainMeshData?.gridRes || 0,
      terrainVertices: this.terrainMeshData?.vertexCount || 0,
      terrainTriangles: this.terrainMeshData?.triangleCount || 0,
      terrainRadius: this.terrainMeshData?.radius || 0,
      terrainCoverageIncomplete: Boolean(this.terrainMeshData?.coverageIncomplete),
      presetShadowSize: preset.shadowSize || 0,
      presetTerrainRes: preset.terrainRes || 0,
    };
  }

  _disposeEcoSculptedClusters() {
    if (!this.gl) { this._ecoSculptedHandles = []; return; }
    const gl = this.gl;
    for (const h of this._ecoSculptedHandles) {
      try {
        gl.deleteVertexArray(h.vao);
        for (const b of h.buffers) gl.deleteBuffer(b);
      } catch (_) {}
    }
    this._ecoSculptedHandles = [];
  }

  setEcosystemData(ecosystemData, { active = false, selectedRepoId = '', frameCamera = true } = {}) {
    if (!ecosystemData) {
      this.ecosystemState = null;
      this.ecoMembranes = [];
      this._disposeEcoSculptedClusters();
      this.pickDirty = true;
      return null;
    }
    const layout = buildEcosystemConstellationLayout(ecosystemData, selectedRepoId);
    const savedCamera = (!this.ecosystemState?.active && active)
      ? {
        yaw: this.cam.targetYaw,
        pitch: this.cam.targetPitch,
        distance: this.cam.targetDistance,
        targetFocus: [...this.cam.targetFocus],
      }
      : (this.ecosystemState?.savedCamera || null);

    this.ecosystemState = {
      active: Boolean(active),
      data: ecosystemData,
      selectedRepoId,
      layout,
      savedCamera,
    };
    this._rebuildEcosystemGeometry();
    if (active && frameCamera) {
      this.cam.targetFocus = [0, 0, 0];
      this.cam.targetYaw = 0.42;
      this.cam.targetPitch = 0.44;
      this.cam.targetDistance = Math.max(10.8, layout.radius * 1.95);
      if (this.state.reducedMotion) {
        this.cam.target = [0, 0, 0];
        this.cam.yaw = this.cam.targetYaw;
        this.cam.pitch = this.cam.targetPitch;
        this.cam.distance = this.cam.targetDistance;
      }
    } else if (!active && savedCamera && frameCamera) {
      this.cam.targetYaw = savedCamera.yaw;
      this.cam.targetPitch = savedCamera.pitch;
      this.cam.targetDistance = savedCamera.distance;
      this.cam.targetFocus = [...savedCamera.targetFocus];
    }
    this.pickDirty = true;
    return layout;
  }

  _rebuildEcosystemGeometry() {
    if (!this.ecosystemState?.layout || !this.supported || !this.gl) return;
    const lay = this.ecosystemState.layout;
    const isLight = this.state.theme === 'light';
    const pal = isLight ? CAMBRIDGE_PALETTE.light : CAMBRIDGE_PALETTE.dark;

    this._disposeEcoSculptedClusters();
    this.ecoMembranes = [];
    for (const key of Array.from(this.pickRegistry.keys())) {
      if (key >= 500000) this.pickRegistry.delete(key);
    }
    let nextEcoPickId = 500000;

    const coreRows = [];
    const ringRows = [];
    const edgeDefs = [];

    const stoneTones = [
      [0.68, 0.70, 0.73],
      [0.73, 0.71, 0.66],
      [0.58, 0.65, 0.70],
      [0.62, 0.69, 0.65],
    ];

    lay.repos.forEach((item, idx) => {
      const pickId = nextEcoPickId++;
      const r = item.repo;
      this.pickRegistry.set(pickId, {
        kind: 'ecosystem_repo',
        repoId: item.repoId,
        repo: r,
        worldPos: item.pos,
        label: r.name || item.repoId,
        meta: `${r.module_count || 0} modules · ${r.governed_commit_count || 0} governed commits · ${r.branch || 'main'}`,
      });

      const posture = String(r.governance_posture || '').toLowerCase();
      let postureRgb = pal.brass;
      if (posture.includes('verified')) postureRgb = pal.sage;
      else if (posture.includes('attention') || posture.includes('blocked')) postureRgb = pal.vermilion;

      const baseStone = stoneTones[idx % stoneTones.length];

      for (const lobe of item.lobes) {
        const fakeMembers = [
          { pos: lobe.worldCentroid, degree: Math.max(2, lobe.module_count || 2), entity: { fields: { source_bytes: lobe.source_bytes || 4000 } } },
          { pos: [lobe.worldCentroid[0] + lobe.worldRadius * 0.42, lobe.worldCentroid[1] + lobe.worldRadius * 0.16, lobe.worldCentroid[2]], degree: 2, entity: { fields: { source_bytes: 3200 } } },
          { pos: [lobe.worldCentroid[0] - lobe.worldRadius * 0.35, lobe.worldCentroid[1] - lobe.worldRadius * 0.12, lobe.worldCentroid[2] + lobe.worldRadius * 0.34], degree: 2, entity: { fields: { source_bytes: 2800 } } },
        ];
        const lobeGeom = buildIntrinsicClusterMesh(fakeMembers, {
          id: `eco:${item.repoId}:${lobe.id}`,
          covAxes: {
            centroid: lobe.worldCentroid,
            axes: [[1, 0, 0], [0, 1, 0], [0, 0, 1]],
            radii: [lobe.worldRadius * 0.92, lobe.worldRadius * 0.72, lobe.worldRadius * 0.85],
          },
        }, 2);
        const handle = this._createSculptedClusterHandle(lobeGeom);
        this._ecoSculptedHandles.push(handle);
        const col = item.selected
          ? [pal.brass[0] * 0.45 + baseStone[0] * 0.55, pal.brass[1] * 0.45 + baseStone[1] * 0.55, pal.brass[2] * 0.45 + baseStone[2] * 0.55]
          : baseStone;
        this.ecoMembranes.push({
          repoId: item.repoId,
          center: lobe.worldCentroid,
          handle,
          seed: hashSeedNum(`${item.repoId}:${lobe.id}`),
          color: [col[0], col[1], col[2], item.selected ? 0.42 : 0.32],
          coreColor: [postureRgb[0] * 0.72, postureRgb[1] * 0.72, postureRgb[2] * 0.72, 0.16],
          pickId,
        });

        const dxL = lobe.worldCentroid[0] - item.pos[0];
        const dyL = lobe.worldCentroid[1] - item.pos[1];
        const dzL = lobe.worldCentroid[2] - item.pos[2];
        if (Math.hypot(dxL, dyL, dzL) > 0.12) {
          edgeDefs.push({
            from: item.pos,
            to: lobe.worldCentroid,
            radius: 0.008,
            color: [baseStone[0], baseStone[1], baseStone[2], 0.52],
            emissive: 0.14,
            pickId: 0,
            fromStratum: 1.5,
            toStratum: 1.5,
            style: 'solid',
            addArrow: false,
            taperDirection: true,
          });
        }
      }


      coreRows.push({
        pos: item.pos,
        scale: [0.22 * item.scale, 0.34 * item.scale, 0.22 * item.scale],
        rotY: idx * 0.7,
        color: [pal.limestone[0], pal.limestone[1], pal.limestone[2], 0.96],
        emissive: item.selected ? 0.38 : 0.22,
        stratumIndex: 1.5,
        selected: item.selected,
        pickId,
      });


      ringRows.push({
        pos: [item.pos[0], item.pos[1] - 0.18 * item.scale, item.pos[2]],
        scale: [1.18 * item.scale, 1.18 * item.scale, 1.18 * item.scale],
        rotY: idx * 0.4,
        color: [postureRgb[0], postureRgb[1], postureRgb[2], item.selected ? 0.88 : 0.58],
        emissive: item.selected ? 0.45 : 0.24,
        stratumIndex: 1.5,
        selected: item.selected,
        pickId,
      });
    });


    for (const ce of lay.crossEdges) {
      const midY = Math.max(ce.from[1], ce.to[1]) + 0.85;
      edgeDefs.push({
        from: ce.from,
        to: ce.to,
        c1: [ce.from[0] * 0.65 + ce.to[0] * 0.35, midY, ce.from[2] * 0.65 + ce.to[2] * 0.35],
        c2: [ce.from[0] * 0.35 + ce.to[0] * 0.65, midY, ce.from[2] * 0.35 + ce.to[2] * 0.65],
        radius: 0.018,
        color: [pal.brass[0], pal.brass[1], pal.brass[2], 0.82],
        emissive: 0.30,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'solid',
        addArrow: true,
        taperDirection: true,
      });
    }


    const ecoSamples = [];
    for (const item of lay.repos || []) {
      ecoSamples.push({
        pos: [item.pos[0], 0, item.pos[2]],
        degree: Math.max(4, Math.round(Math.log2(1 + (item.repo?.module_count || 10)) * 3)),
        entity: { fields: { source_bytes: (item.repo?.module_count || 10) * 6000 } },
        isUnlinked: false,
      });
      for (const lobe of item.lobes || []) {
        ecoSamples.push({
          pos: [lobe.worldCentroid[0], 0, lobe.worldCentroid[2]],
          degree: Math.max(2, lobe.module_count || 2),
          entity: { fields: { source_bytes: lobe.source_bytes || 4000 } },
          isUnlinked: false,
        });
      }
    }
    const ecoPreset = QUALITY_PRESETS[this.state.quality] || QUALITY_PRESETS.high;
    this.ecoTerrainData = buildTopologicalTerrainMesh(ecoSamples, {
      gridRes: ecoPreset.terrainRes || 64,
      radius: Math.max(6.8, (lay.radius || 4.8) * 1.48),
      baseY: -0.68,
      maxRelief: 0.72,
      coverageIncomplete: false,
      isGovernance: false,
    });
    this.ecoTerrainHandle = this._replaceTerrainHandle(this.ecoTerrainHandle, this.ecoTerrainData);

    this._uploadInstances(this.ecoCoreInstanced, coreRows);
    this._uploadInstances(this.ecoRingInstanced, ringRows);
    this.ecoEdgeTubeMesh = this._replaceTubeMesh(
      this.ecoEdgeTubeMesh,
      buildSweptBezierTubesMesh(edgeDefs, { tubeSegs: 14, radialSegs: 7 }),
    );
  }

  projectPointerToSpacetimeSlice(cssX, cssY, hitTolerancePx = 28) {
    if (!this.spacetimeState?.active || !this.spacetimeState.layout) return null;
    const lay = this.spacetimeState.layout;
    if (!lay.slices || lay.slices.length === 0) return null;
    const railY = lay.anchorPos[1] - 0.92;
    const startPt = [lay.axisStart[0] - 0.35, railY, lay.anchorPos[2]];
    const endPt = [lay.axisEnd[0] + 0.35, railY, lay.anchorPos[2]];
    const s0 = projectWorldToScreen(startPt, this.viewProj, this.viewport.w, this.viewport.h);
    const s1 = projectWorldToScreen(endPt, this.viewProj, this.viewport.w, this.viewport.h);
    if (!s0.visible || !s1.visible) return null;

    const vx = s1.x - s0.x;
    const vy = s1.y - s0.y;
    const lenSq = vx * vx + vy * vy;
    if (lenSq < 16) return null;
    const tRaw = ((cssX - s0.x) * vx + (cssY - s0.y) * vy) / lenSq;
    const tClamped = Math.max(0, Math.min(1, tRaw));
    const px = s0.x + vx * tClamped;
    const py = s0.y + vy * tClamped;
    const distPx = Math.hypot(cssX - px, cssY - py);


    let bestIdx = 0;
    let bestDist = Infinity;
    for (let i = 0; i < lay.slices.length; i++) {
      const sp = projectWorldToScreen([lay.slices[i].pos[0], railY, lay.slices[i].pos[2]], this.viewProj, this.viewport.w, this.viewport.h);
      if (!sp.visible) continue;
      const d = Math.abs(cssX - sp.x);
      if (d < bestDist) {
        bestDist = d;
        bestIdx = i;
      }
    }
    return {
      onRail: distPx <= hitTolerancePx && tRaw >= -0.06 && tRaw <= 1.06,
      distPx,
      t: tClamped,
      nearestSliceIndex: bestIdx,
    };
  }

  _updateFlowVectorField() {
    if (!this.supported || !this.gl || !this.flowBeadInstanced) return;
    if (!this.state.dimensions?.flow || this._flowEdgeDefs.length === 0 || this.spacetimeState?.active || this.ecosystemState?.active) {
      this.flowBeadInstanced.instanceCount = 0;
      this._flowStats = { edgeCount: this._flowEdgeDefs.length, particleCount: 0, reducedMotionFrozen: Boolean(this.state.reducedMotion) };
      return;
    }
    const preset = QUALITY_PRESETS[this.state.quality] || QUALITY_PRESETS.high;
    const maxP = preset.id === 'low' ? 240 : (preset.id === 'balanced' ? 440 : 680);
    const particles = buildFlowVectorFieldParticles(this._flowEdgeDefs, {
      particlesPerEdge: preset.id === 'low' ? 2 : 3,
      timeSec: this._time,
      reducedMotion: Boolean(this.state.reducedMotion),
      maxParticles: maxP,
    });
    this._uploadInstances(this.flowBeadInstanced, particles);
    this._flowStats = {
      edgeCount: this._flowEdgeDefs.length,
      particleCount: particles.length,
      reducedMotionFrozen: Boolean(this.state.reducedMotion),
    };
  }

  focusOnWorldPoint(pt, distance = 5.4) {
    this.cam.targetFocus = [pt[0], pt[1], pt[2]];
    this.cam.targetDistance = Math.max(1.1, Math.min(24.0, distance));
    if (this.state.reducedMotion) {
      this.cam.target = [...this.cam.targetFocus];
      this.cam.distance = this.cam.targetDistance;
    }
    this.pickDirty = true;
  }

  focusOnRegion(regionId) {
    const reg = (this.topology?.regions || []).find((r) => r.id === regionId);
    if (!reg) return false;
    const dist = Math.max(3.4, Math.min(9.5, reg.radius * 3.15 + 1.2));
    this.focusOnWorldPoint(reg.centroid, dist);
    return true;
  }

  focusOnCanonicalId(canonicalId, distance = 3.2) {
    const rec = this.layoutPlaced.get(canonicalId);
    if (!rec) return false;
    const baseP = this._renderPosMap.get(canonicalId) || rec.pos;
    const wp = computeExplodedWorldPos(baseP, rec.stratumIndex, this.state.explode);
    this.focusOnWorldPoint(wp, distance);
    return true;
  }

  setCameraImmediate({ yaw, pitch, distance, target, projection } = {}) {
    if (Number.isFinite(yaw)) { this.cam.yaw = yaw; this.cam.targetYaw = yaw; }
    if (Number.isFinite(pitch)) { this.cam.pitch = pitch; this.cam.targetPitch = pitch; }
    if (Number.isFinite(distance)) { this.cam.distance = distance; this.cam.targetDistance = distance; }
    if (Array.isArray(target) && target.length === 3) {
      this.cam.target = [...target];
      this.cam.targetFocus = [...target];
    }
    if (projection === 'perspective' || projection === 'orthographic') {
      this.cam.projection = projection;
    }
    this.pickDirty = true;
  }

  resetCamera(immediate = false) {
    this.cam.targetYaw = 0.54;
    this.cam.targetPitch = 0.44;
    this.cam.targetDistance = this.baseDistance;
    this.cam.targetFocus = [0, -0.38, 0];
    if (immediate || this.state.reducedMotion) {
      this.cam.yaw = this.cam.targetYaw;
      this.cam.pitch = this.cam.targetPitch;
      this.cam.distance = this.cam.targetDistance;
      this.cam.target = [...this.cam.targetFocus];
    }
    this.pickDirty = true;
  }

  getZoomRatio() {
    return this.baseDistance / Math.max(1.05, this.cam.distance);
  }

  getSemanticLOD() {
    return computeSemanticZoomWeights(this.getZoomRatio());
  }

  rebuildGeometry() {
    if (!this._scene || !this.supported || !this._cachedLayout) return;
    const preset = QUALITY_PRESETS[this.state.quality] || QUALITY_PRESETS.high;
    const baseLayout = this._cachedLayout;
    const topology = baseLayout.topology;
    this.topology = topology;

    this.pickRegistry.clear();
    let nextPickId = 1;

    let activePlaced = baseLayout.placed;
    let activeList = baseLayout.list;
    this.chambers = [];
    this.voxelCells = [];

    if (this.state.mode === 'decompose') {
      const dec = build3DDecomposeChambers(this._scene, baseLayout.list, this.state.decomposePath);
      this.chambers = dec.chambers;
      activePlaced = dec.entityPlacements;
      activeList = Array.from(dec.entityPlacements.values());
    } else if (this.state.mode === 'voxel' || this.state.dimensions?.volume) {
      this.voxelCells = build3DVoxelLattice(this._scene, baseLayout.list, this.state.voxelMeasure);
    }

    this.layoutPlaced = activePlaced;
    this.layoutList = activeList;

    const isGovernanceScene = this._scene?.source?.mode !== 'git_codebase_mesh';
    const isLight = this.state.theme === 'light';
    const pal = isLight ? CAMBRIDGE_PALETTE.light : CAMBRIDGE_PALETTE.dark;


    const covObj = this._scene?.coverage || this._scene?.source?.coverage || {};
    const covStatus = String(covObj.status || this._scene?.source?.coverage_status || '').toLowerCase();
    const coverageIncomplete = Boolean(
      covObj.truncated
      || covObj.incomplete
      || covObj.missing
      || covObj.unavailable_reason
      || ['truncated', 'partial', 'missing', 'incomplete', 'degraded'].includes(covStatus)
      || (this._scene?.epistemic_flags || []).some((f) => String(f).includes('truncat') || String(f).includes('incomplete')),
    );


    const terrainActive = this.state.mode !== 'decompose';
    this.terrainMeshData = terrainActive
      ? buildTopologicalTerrainMesh(activeList, {
          gridRes: preset.terrainRes || 72,
          baseY: -1.15,
          maxRelief: isGovernanceScene ? 1.28 : (this.state.analyticalField === 'brandes_bottleneck' ? 2.15 : 1.82),
          coverageIncomplete,
          isGovernance: isGovernanceScene,
          analyticalField: isGovernanceScene ? 'committed_bytes' : (this.state.analyticalField || 'committed_bytes'),
          metricsProfile: isGovernanceScene ? null : this._analyticalProfile,
          sensitivityOverlay: isGovernanceScene ? null : (this.frontierState?.sensitivityActive ? this.frontierState.sensitivityOverlay : null),
        })
      : null;
    this.terrainHandle = this._replaceTerrainHandle(this.terrainHandle, this.terrainMeshData);


    this._renderPosMap = new Map();
    const groundOffsetY = (x, z, fallbackY = 0) => (
      this.terrainMeshData ? sampleTerrainElevation(this.terrainMeshData, x, z) : fallbackY
    );
    const getRenderPos = (cid, fallbackPos) => this._renderPosMap.get(cid) || fallbackPos;
    const terrainRadius = this.terrainMeshData?.radius || Math.max(4.6, (topology?.bounds?.connectedRadius || 3.2) * 1.52 + 0.9);
    let unlinkedRingIdx = 0;
    const unlinkedTotal = activeList.reduce((acc, r) => acc + (r.isUnlinked ? 1 : 0), 0);

    for (const rec of activeList) {
      const e = rec.entity;
      const eKind = String(e.key?.kind || '');
      const flds = e.fields || {};
      const srcBytes = Number(flds.source_bytes || 0);
      const isCodeMod = eKind === 'source_component' && srcBytes > 0;
      const byteHeightMult = isCodeMod
        ? Math.max(0.82, Math.min(2.45, 0.72 + Math.log2(1 + srcBytes / 512) * 0.26))
        : 1.0;
      const s = rec.scale;
      const halfH = Math.max(0.10, s * byteHeightMult * 0.86);

      if (!terrainActive) {
        this._renderPosMap.set(e.canonical_id, [...rec.pos]);
      } else if (rec.isUnlinked) {

        const frac = unlinkedTotal <= 1 ? 0 : unlinkedRingIdx / Math.max(1, unlinkedTotal);
        unlinkedRingIdx++;
        const ang = frac * Math.PI * 2 + 0.35;
        const r = terrainRadius * 0.77 + (unlinkedRingIdx % 2) * 0.16;
        const ux = Math.cos(ang) * r;
        const uz = Math.sin(ang) * r;
        const uy = groundOffsetY(ux, uz, -1.15) + Math.max(0.06, s * 0.85);
        this._renderPosMap.set(e.canonical_id, [ux, uy, uz]);
      } else {
        const px = rec.pos[0];
        const pz = rec.pos[2];
        const terrY = groundOffsetY(px, pz, rec.pos[1]);
        const seatedY = isGovernanceScene
          ? (terrY + 0.28 + Math.max(0, (rec.pos[1] + 1.2) * 0.26))
          : (terrY + halfH + 0.11);
        this._renderPosMap.set(e.canonical_id, [px, seatedY, pz]);
      }
    }


    const dualActive = !isGovernanceScene
      && this.state.mode !== 'decompose'
      && Boolean(this.state.dimensions?.governance && this._dualGovLayout && this.state.governanceBlend > 0.12 && this.state.governanceBlend < 0.88);
    this._dualComposition = dualActive
      ? buildUnifiedOperationalBattlespace(topology, this._dualGovLayout, {
          blend: this.state.governanceBlend,
          overlay: this._govOverlayData,
          governanceScene: this._dualGovScene,
          codebaseScene: this._scene,
          revisionSha: this._govOverlayRevSha || this._scene?.source?.observed_head_sha || '',
          theme: this.state.theme,
          terrainMesh: this.terrainMeshData,
          renderPosMap: this._renderPosMap,
        })
      : null;
    const shiftY = (p) => (
      terrainActive
        ? [p[0], groundOffsetY(p[0], p[2], p[1]) + 0.36, p[2]]
        : p
    );


    const regionPickIds = new Map();
    for (const reg of topology.regions || []) {
      const pickId = nextPickId++;
      regionPickIds.set(reg.id, pickId);
      this.pickRegistry.set(pickId, {
        kind: 'region',
        regionId: reg.id,
        region: reg,
        label: reg.label,
        meta: `${reg.constituentCount} records · ${reg.groupingBasis === 'scc_cycle_ring' ? 'circular dependency' : reg.groupingBasis.replace(/_/g, ' ')}`,
      });
    }


    this._disposeSculptedClusters();
    this._disposeDualGovSculptedClusters();
    this.macroMembranes = [];
    this.mesoMembranes = [];
    this.dualGovMembranes = [];
    const selectedRegionId = this.state.selectedRegionId;
    const selectedId = this.state.selectedCanonicalId;
    const hoveredId = this.state.hoveredCanonicalId;
    const isolatedId = this.state.isolatedCanonicalId;
    const focusId = hoveredId || selectedId;

    const paletteCore = isGovernanceScene
      ? (isLight ? GOVERNANCE_WORKSTREAM_PALETTE.light : GOVERNANCE_WORKSTREAM_PALETTE.dark)
      : [
          [0.72, 0.70, 0.66],
          [0.58, 0.63, 0.69],
          [0.55, 0.66, 0.64],
          [0.64, 0.66, 0.70],
          [0.69, 0.64, 0.56],
        ];

    if (this.state.mode !== 'decompose') {
      let coreIdx = 0;
      for (const reg of topology.regions || []) {
        if (reg.isUnlinked || !reg.covAxes) continue;
        const memberRecs = reg.constituentIds.map((id) => activePlaced.get(id)).filter(Boolean);
        const hasSevereCycle = memberRecs.some((r) =>
          (r.inTopologicalCycle && r.sccSize >= 2) || r.entity.epistemic_flags?.includes('source_dependency_cycle'),
        );
        let tint;
        if (reg.isPrimaryCore) {
          tint = paletteCore[coreIdx % paletteCore.length];
          coreIdx++;
        } else {
          tint = isGovernanceScene
            ? (isLight ? [0.52, 0.41, 0.23] : [0.68, 0.54, 0.31])
            : [0.54, 0.57, 0.62];
        }
        if (hasSevereCycle && reg.isPrimaryCore) {

          tint = [tint[0] * 0.68 + 0.25, tint[1] * 0.72 + 0.08, tint[2] * 0.72 + 0.08];
        }
        const isSelReg = selectedRegionId === reg.id;
        if (isSelReg) {
          tint = [0.788, 0.643, 0.361];
        }
        const sculptedGeom = buildIntrinsicClusterMesh(memberRecs, reg, 3);
        const handle = this._createSculptedClusterHandle(sculptedGeom);
        this.macroMembranes.push({
          region: reg,
          center: shiftY(reg.covAxes.centroid),
          handle,
          shapeKind: sculptedGeom.shapeKind,
          seed: hashSeedNum(reg.id),
          isPrimaryCore: Boolean(reg.isPrimaryCore),
          color: [tint[0], tint[1], tint[2], (isSelReg ? 0.36 : (reg.isPrimaryCore ? (isGovernanceScene ? 0.30 : 0.28) : 0.17)) * (dualActive ? this._dualComposition.codeAlpha : 1.0)],
          coreColor: [tint[0] * 0.84, tint[1] * 0.88, tint[2] * 0.94, reg.isPrimaryCore ? 0.11 : 0.0],
          pickId: regionPickIds.get(reg.id) || 0,
        });
      }


      const mesoChamberRows = [];
      for (const nb of topology.neighborhoods || []) {
        if (nb.groupingBasis === 'unlinked_observations' || !nb.covAxes || nb.constituentCount < 3) continue;
        const nbRecs = nb.constituentIds.map((id) => activePlaced.get(id)).filter(Boolean);
        const isCyc = nb.groupingBasis === 'scc_cycle_ring';
        const tint = isCyc
          ? [0.88, 0.34, 0.44]
          : (isGovernanceScene ? [0.76, 0.62, 0.36] : [0.64, 0.78, 0.90]);
        const sculptedNb = buildIntrinsicClusterMesh(nbRecs, nb, 2);
        const nbHandle = this._createSculptedClusterHandle(sculptedNb);
        this.mesoMembranes.push({
          nb,
          center: shiftY(nb.covAxes.centroid),
          handle: nbHandle,
          seed: hashSeedNum(nb.id),
          color: [tint[0], tint[1], tint[2], 0.19],
        });
        const [a0] = nb.covAxes.axes;
        const [r0, r1, r2] = nb.covAxes.radii;
        mesoChamberRows.push({
          pos: shiftY(nb.covAxes.centroid),
          scale: [r0 * 1.55, r1 * 1.45, r2 * 1.55],
          rotY: Math.atan2(a0[2], a0[0]),
          color: [tint[0], tint[1], tint[2], 0.18],
          emissive: 0.16,
          stratumIndex: 1.5,
          selected: false,
          pickId: regionPickIds.get(nb.regionId) || 0,
        });
      }
      this._uploadInstances(this.mesoChamberInstanced, mesoChamberRows);


      if (this.state.design === 'crystalline_volume') {
        const crystalRows = buildTopologyCrystallineVoxels(topology, activePlaced, regionPickIds);
        this._uploadInstances(this.crystalVoxelInstanced, crystalRows);
      } else {
        this._uploadInstances(this.crystalVoxelInstanced, []);
      }
    } else {
      this._uploadInstances(this.mesoChamberInstanced, []);
      this._uploadInstances(this.crystalVoxelInstanced, []);
    }


    const lineageNodes = new Set();
    const lineageEdges = new Set();
    if (focusId) {
      lineageNodes.add(focusId);
      for (const n of this._neighborsById.get(focusId) || []) {
        lineageNodes.add(n.otherID);
        lineageEdges.add(n.edge.edge_id);
      }
    }
    const isolatedNodes = new Set();
    if (isolatedId) {
      isolatedNodes.add(isolatedId);
      for (const n of this._neighborsById.get(isolatedId) || []) isolatedNodes.add(n.otherID);
    }


    const dualFocusTarget = dualActive && this.state.dissectActive && selectedId && (activePlaced.has(selectedId) || this._dualComposition.govNodeMap?.has(selectedId))
      ? selectedId
      : null;
    this._dualFocalBlast = dualFocusTarget
      ? computeDualManifoldFocalBlast(topology.resolvedEdges || [], this._dualGovLayout?.resolvedEdges || [], this._dualComposition, dualFocusTarget)
      : null;

    const dissectTargetId = this.state.dissectActive && selectedId && activePlaced.has(selectedId) ? selectedId : null;
    const focalBlast = dissectTargetId ? computeFocalBlastRadius(topology.resolvedEdges || [], dissectTargetId) : null;
    this._focalBlast = focalBlast
      ? {
          focusCanonicalId: dissectTargetId,
          upstreamIds: Array.from(focalBlast.upstreamProviders),
          downstream1Ids: Array.from(focalBlast.downstream1Hop),
          downstream2Ids: Array.from(focalBlast.downstream2Hop),
          upstreamCount: focalBlast.upstreamProviders.size,
          downstream1Count: focalBlast.downstream1Hop.size,
          downstream2Count: focalBlast.downstream2Hop.size,
        }
      : (this._dualFocalBlast
          ? {
              focusCanonicalId: this._dualFocalBlast.focusCanonicalId,
              upstreamIds: Array.from(this._dualFocalBlast.codeUpstream),
              downstream1Ids: Array.from(this._dualFocalBlast.codeDownstream1),
              downstream2Ids: Array.from(this._dualFocalBlast.codeDownstream2),
              upstreamCount: this._dualFocalBlast.codeUpstream.size,
              downstream1Count: this._dualFocalBlast.codeDownstream1.size,
              downstream2Count: this._dualFocalBlast.codeDownstream2.size,
              govConnectedCount: this._dualFocalBlast.govConnected.size,
              activeFilamentCount: this._dualFocalBlast.activeFilamentIds.size,
            }
          : null);
    if (dissectTargetId) {
      const fRec = activePlaced.get(dissectTargetId);
      const fp = getRenderPos(dissectTargetId, fRec.pos);
      const apertureR = Math.max(0.76, Math.min(1.85, (fRec.scale || 0.16) * 5.2));
      this._focalAperture = [fp[0], fp[1], fp[2], apertureR];
    } else if (dualFocusTarget && this._dualComposition?.govNodeMap?.has(dualFocusTarget)) {
      const gRec = this._dualComposition.govNodeMap.get(dualFocusTarget);
      this._focalAperture = [gRec.pos[0], gRec.pos[1], gRec.pos[2], 1.35];
    } else {
      this._focalAperture = [0, 0, 0, 0];
    }


    const leasedTaskIds = new Set();
    const custodyCountByTask = new Map();
    const blockerEdges = [];
    if (isGovernanceScene) {
      for (const ed of topology.resolvedEdges || []) {
        const ek = String(ed.edge_kind || '').toLowerCase();
        if (ek === 'binds_task_custody' || ek === 'primary_custody' || ek === 'claimed_by') {
          const fromE = activePlaced.get(ed.from_canonical_id)?.entity;
          const toE = activePlaced.get(ed.to_canonical_id)?.entity;
          const taskCid = toE?.key?.kind === 'task' ? ed.to_canonical_id : (fromE?.key?.kind === 'task' ? ed.from_canonical_id : null);
          const binder = taskCid === ed.to_canonical_id ? fromE : toE;
          if (taskCid && String(binder?.epistemic_state || '').toLowerCase() !== 'retired') {
            leasedTaskIds.add(taskCid);
            custodyCountByTask.set(taskCid, (custodyCountByTask.get(taskCid) || 0) + 1);
          }
        }
        if (ek === 'blocks' || ek === 'depends_on' || ek === 'blocked_by' || ek === 'gates') {
          const a = activePlaced.get(ed.from_canonical_id);
          const b = activePlaced.get(ed.to_canonical_id);
          if (a && b) {
            const stA = String(a.entity?.epistemic_state || '').toLowerCase();
            const stB = String(b.entity?.epistemic_state || '').toLowerCase();
            if (ek === 'blocks' || stA === 'blocked' || stB === 'blocked' || stA === 'failed' || stB === 'failed' || a.inTopologicalCycle || b.inTopologicalCycle) {
              blockerEdges.push({ from: a.pos, to: b.pos, fromCid: ed.from_canonical_id, toCid: ed.to_canonical_id });
            }
          }
        }
      }
      for (const rec of activeList) {
        if (rec.entity?.key?.kind === 'task' && rec.entity?.task_custody?.primary_custody) {
          leasedTaskIds.add(rec.entity.canonical_id);
          custodyCountByTask.set(rec.entity.canonical_id, (custodyCountByTask.get(rec.entity.canonical_id) || 0) + 1);
        }
      }
    }





    const buckets = {};
    for (const type of POLYHEDRON_TYPES) buckets[type] = [];
    const laminaRows = [];
    const crownRows = [];
    const plinthRows = [];
    const reasoningCollarRows = [];
    const reasoningBeaconRows = [];
    const reasoningTubeDefs = [];
    const haloRows = [];
    const spindleRows = [];
    const gimbalARows = [];
    const gimbalBRows = [];
    const fracturedProofRows = [];
    this._baseEntityDescriptors = [];
    const opStates = this._dualComposition?.compoundOperationalStates || null;


    const basePosForReasoning = new Map();
    if (this._reasoningResult && !isGovernanceScene) {
      for (const rec of activeList) {
        if (rec?.entity?.canonical_id) {
          basePosForReasoning.set(rec.entity.canonical_id, getRenderPos(rec.entity.canonical_id, rec.pos));
        }
      }
    }
    const reasoningVis = (this._reasoningResult && !isGovernanceScene)
      ? computeReasoningVisualState(
          this._reasoningResult,
          activeList.map((r) => r.entity),
          basePosForReasoning,
          isLight,
        )
      : null;
    this._reasoningVisual = reasoningVis;
    let rMatchedCount = 0;
    let rElevatedCount = 0;
    let rRecededCount = 0;
    let rMaxHorizDrift = 0;
    const liftedRenderPos = new Map();

    let unlinkedShown = 0;
    for (const rec of activeList) {
      if (rec.isUnlinked && rec.entity.canonical_id !== selectedId && rec.entity.canonical_id !== hoveredId) {
        if (unlinkedShown >= preset.maxBgCrystals) continue;
        unlinkedShown++;
      }

      const e = rec.entity;
      const eKind = String(e.key?.kind || '');
      const basePos = getRenderPos(e.canonical_id, rec.pos);
      const rState = reasoningVis ? reasoningVis.byCanonical.get(e.canonical_id) : null;
      const liftY = rState ? rState.liftY : 0;

      const ePos = liftY !== 0 ? [basePos[0], basePos[1] + liftY, basePos[2]] : basePos;
      if (rState) {
        const hDrift = Math.hypot(ePos[0] - basePos[0], ePos[2] - basePos[2]);
        if (hDrift > rMaxHorizDrift) rMaxHorizDrift = hDrift;
        if (rState.matched) rMatchedCount++;
        else rRecededCount++;
        if (liftY > 0.05) rElevatedCount++;
      }
      liftedRenderPos.set(e.canonical_id, ePos);
      if (this._renderPosMap) this._renderPosMap.set(e.canonical_id, ePos);
      const terrY = groundOffsetY(ePos[0], ePos[2], basePos[1] - 0.15);
      const opSt = opStates ? opStates.get(e.canonical_id) : null;
      const isSelected = e.canonical_id === selectedId;
      const isHovered = e.canonical_id === hoveredId;
      const inRegionSel = !selectedRegionId || rec.regionId === selectedRegionId;
      const inLineage = !focusId || lineageNodes.has(e.canonical_id);
      const inIsolated = !isolatedId || isolatedNodes.has(e.canonical_id);
      const inHorizon = !this._activeHorizonSet || this._activeHorizonSet.size === 0 || this._activeHorizonSet.has(e.key?.id) || isSelected;

      const pickId = nextPickId++;
      this.pickRegistry.set(pickId, {
        kind: 'entity',
        canonicalId: e.canonical_id,
        entity: e,
        regionId: rec.regionId,
        label: e.label || e.key?.id,
        meta: `${eKind || 'record'} · ${rec.proofPosture}`,
      });

      let alpha = rec.isUnlinked ? 0.42 : 0.96;
      if (dualActive) alpha *= this._dualComposition.codeAlpha;

      const activeBlast = this._dualFocalBlast || focalBlast;
      const inDissectUpstream = Boolean(
        (focalBlast && focalBlast.upstreamProviders.has(e.canonical_id))
        || (this._dualFocalBlast && this._dualFocalBlast.codeUpstream.has(e.canonical_id)),
      );
      const inDissectDown1 = Boolean(
        (focalBlast && focalBlast.downstream1Hop.has(e.canonical_id))
        || (this._dualFocalBlast && this._dualFocalBlast.codeDownstream1.has(e.canonical_id)),
      );
      const inDissectDown2 = Boolean(
        (focalBlast && focalBlast.downstream2Hop.has(e.canonical_id))
        || (this._dualFocalBlast && this._dualFocalBlast.codeDownstream2.has(e.canonical_id)),
      );
      const inDissectScope = isSelected || inDissectUpstream || inDissectDown1 || inDissectDown2;

      if (activeBlast) {
        if (!inDissectScope) alpha = 0.14;
        else if (inDissectDown2 && !isSelected) alpha = 0.72;
        else alpha = 0.98;
      } else if (!inIsolated) alpha *= 0.14;
      else if (focusId && !inLineage) alpha *= 0.24;
      else if (selectedRegionId && !inRegionSel) alpha *= 0.28;
      if (!inHorizon) alpha *= 0.22;
      if (this.state.mode === 'voxel' && !isSelected && !isHovered) alpha *= 0.36;


      let col = this.state.stratumTint ? [...rec.stratum.color] : [...rec.baseColor];
      let emis = rec.isUnlinked ? 0.04 : 0.12;
      if (isGovernanceScene && !this.state.stratumTint) {
        if (eKind === 'task') {
          col = isLight ? [0.64, 0.49, 0.22] : [0.80, 0.65, 0.37];
          emis = 0.22;
        } else if (eKind === 'decision' || eKind === 'decision_session' || eKind === 'approval') {
          col = isLight ? [0.76, 0.67, 0.45] : [0.91, 0.86, 0.71];
          emis = 0.30;
        } else if (eKind === 'spec_doc' || eKind === 'living_spec' || eKind === 'obligation' || eKind === 'governance_artifact') {
          col = isLight ? [0.46, 0.40, 0.62] : [0.64, 0.59, 0.80];
          emis = 0.20;
        } else if (eKind === 'authoring_binding' || eKind === 'agent') {
          col = isLight ? [0.58, 0.46, 0.27] : [0.76, 0.62, 0.40];
          emis = 0.18;
        }
      }

      const flags = Array.isArray(e.epistemic_flags) ? e.epistemic_flags : [];
      const epLow = String(e.epistemic_state || '').toLowerCase();
      const isGenuineCycleOrFault =
        (rec.inTopologicalCycle && rec.sccSize >= 2)
        || flags.includes('source_dependency_cycle')
        || flags.includes('mismatched_fence')
        || flags.includes('contradictory')
        || flags.includes('revoked')
        || ['failed', 'denied', 'contradictory', 'blocked', 'mismatched_fence'].includes(epLow);

      if (rec.proofPosture === 'verified' || opSt?.proofState === 'verified') {
        col = [...pal.sage];
        emis = 0.24;
      } else if (isGenuineCycleOrFault || opSt?.proofState === 'blocked') {
        col = [...pal.vermilion];
        emis = 0.30;
      } else if ((rec.proofPosture === 'stale' || opSt?.proofState === 'stale') && !rec.isUnlinked && eKind !== 'agent') {
        col = isLight ? [0.72, 0.44, 0.16] : [0.85, 0.56, 0.26];
        emis = 0.24;
      } else if (opSt?.observedModification && !isGovernanceScene) {

        col = [
          col[0] * 0.52 + pal.brass[0] * 0.48,
          col[1] * 0.52 + pal.brass[1] * 0.48,
          col[2] * 0.52 + pal.brass[2] * 0.48,
        ];
        emis = 0.26;
      }


      const activeField = !isGovernanceScene ? (this.state.analyticalField || 'committed_bytes') : 'committed_bytes';
      const modProf = this._analyticalProfile
        ? (this._analyticalProfile.byCanonical.get(e.canonical_id) || this._analyticalProfile.byId.get(e.key?.id) || null)
        : null;
      if (activeField === 'brandes_bottleneck' && modProf) {
        const normCb = this._analyticalProfile.maxCbDir > 1e-6
          ? Math.min(1, modProf.cbDir / this._analyticalProfile.maxCbDir)
          : Math.min(1, modProf.cbUndir);
        col = [
          0.34 + normCb * 0.62,
          0.39 + normCb * 0.42,
          0.46 - normCb * 0.16,
        ];
        emis = 0.14 + normCb * 0.48;
      } else if (activeField === 'martin_instability' && modProf) {
        if (modProf.instability === null) {
          col = isLight ? [0.54, 0.56, 0.60] : [0.36, 0.39, 0.44];
          emis = 0.08;
        } else {
          const t = Math.max(0, Math.min(1, modProf.instability));
          col = [
            0.28 + t * 0.62,
            0.52 - t * 0.18,
            0.76 - t * 0.50,
          ];
          emis = 0.14 + (modProf.sdpViolationsOut + modProf.sdpViolationsIn > 0 ? 0.30 : t * 0.18);
        }
      } else if (activeField === 'four_reality' && modProf) {
        const frSpec = FOUR_REALITY_PALETTE[modProf.fourRealityState] || FOUR_REALITY_PALETTE.observed_unproven;
        const cArr = isLight ? frSpec.light : frSpec.dark;
        col = [cArr[0], cArr[1], cArr[2]];
        emis = modProf.fourRealityState === 'verified_current' ? 0.24 : 0.32;
      } else if (activeField === 'structural_sensitivity' && this.frontierState?.sensitivityActive && this.frontierState?.sensitivityOverlay) {
        const modKey = e.key?.id || e.id || e.label || '';
        const sensMod = this.frontierState.sensitivityOverlay.moduleById?.[modKey]
          || this.frontierState.sensitivityOverlay.moduleById?.[e.canonical_id]
          || null;
        const sCls = sensMod?.classification || 'neutral_or_local';
        const sPal = SENSITIVITY_PALETTE[sCls] || SENSITIVITY_PALETTE.neutral_or_local;
        const cArr = isLight ? sPal.light : sPal.dark;
        col = [cArr[0], cArr[1], cArr[2]];
        emis = sCls === 'fragility_cliff' ? 0.44 : (sCls === 'rebound_trap' ? 0.36 : (sCls === 'super_linear_leverage' ? 0.34 : 0.10));
      }

      if (activeBlast && !isSelected) {
        if (inDissectUpstream) {
          col = [0.56, 0.84, 0.90];
          emis = 0.34;
        } else if (inDissectDown1) {
          col = [0.84, 0.68, 0.36];
          emis = 0.36;
        } else if (inDissectDown2) {
          col = [0.68, 0.74, 0.82];
          emis = 0.18;
        }
      }

      if (isSelected || isHovered) {
        col = [0.895, 0.785, 0.542];
        emis = 0.50;
        alpha = 1.0;
      }


      if (rState) {
        if (rState.matched) {
          alpha = Math.max(alpha, rState.alpha);
          if (rState.color && !isSelected) {
            col = [rState.color[0], rState.color[1], rState.color[2]];
            emis = rState.role === 'venn_both' ? 0.52 : (rState.role === 'unprojected' ? 0.30 : 0.38);
          }
        } else {
          alpha = isSelected || isHovered ? 0.88 : rState.alpha;
          if (!isSelected && !isHovered) {
            col = isLight ? [0.56, 0.58, 0.62] : [0.22, 0.25, 0.30];
            emis = 0.03;
          }
        }
      }

      const s = rec.scale * (isSelected ? 1.28 : (isHovered ? 1.15 : 1.0));
      const flds = e.fields || {};
      const srcBytes = Number(flds.source_bytes || 0);
      const fileCount = Number(flds.file_count || 0);
      const ifaceCount = Array.isArray(flds.interfaces) ? flds.interfaces.length : 0;
      const isCodeMod = eKind === 'source_component' && srcBytes > 0;
      const byteHeightMult = isCodeMod
        ? Math.max(0.82, Math.min(2.45, 0.72 + Math.log2(1 + srcBytes / 512) * 0.26))
        : 1.0;
      const scaleVec = [s, s * byteHeightMult, s];
      const laminaCount = isCodeMod && fileCount >= 2 ? Math.max(2, Math.min(6, Math.round(Math.log2(1 + fileCount) * 1.45))) : 0;

      this._baseEntityDescriptors.push({
        canonicalId: e.canonical_id,
        polyhedron: rec.polyhedron,
        pos: ePos,
        scaleVec,
        baseRadius: s,
        rotY: rec.rotY,
        color: [col[0], col[1], col[2], alpha],
        emissive: emis,
        stratumIndex: rec.stratumIndex,
        selected: isSelected || isHovered,
        pickId,
        laminaCount,
        ifaceCount,
      });

      if (terrainActive && !rec.isUnlinked) {
        const isElevatedPedestal = Boolean(rState && rState.liftY > 0.05);
        const pedCol = isElevatedPedestal && rState.collarColor
          ? [rState.collarColor[0] * 0.55, rState.collarColor[1] * 0.55, rState.collarColor[2] * 0.55, Math.min(1.0, alpha)]
          : (isLight ? [0.58, 0.56, 0.52, alpha] : [0.24, 0.26, 0.30, alpha]);
        const pedHeight = isElevatedPedestal
          ? Math.max(0.28, (ePos[1] - terrY) * 0.92)
          : Math.max(0.08, s * 0.64);
        plinthRows.push({
          pos: [ePos[0], terrY + (isElevatedPedestal ? pedHeight * 0.45 : 0.04), ePos[2]],
          scale: [s * (isElevatedPedestal ? 1.34 : 1.24), pedHeight, s * (isElevatedPedestal ? 1.34 : 1.24)],
          rotY: rec.rotY,
          color: pedCol,
          emissive: isElevatedPedestal ? 0.24 : (opSt?.observedModification ? 0.10 : 0.02),
          stratumIndex: rec.stratumIndex,
          selected: isSelected || isHovered || isElevatedPedestal,
          pickId,
        });

        if (isElevatedPedestal) {
          const cCol = rState.collarColor || (isLight ? [0.74, 0.56, 0.18] : [0.92, 0.80, 0.46]);
          reasoningCollarRows.push({
            pos: [ePos[0], ePos[1] - s * 0.34, ePos[2]],
            scale: [s * 1.48, s * 0.22, s * 1.48],
            rotY: rec.rotY,
            color: [cCol[0], cCol[1], cCol[2], rState.role === 'venn_both' ? 0.98 : 0.90],
            emissive: rState.role === 'venn_both' ? 0.58 : 0.40,
            stratumIndex: rec.stratumIndex,
            selected: true,
            pickId,
          });
        }
      }

      if (isGovernanceScene && eKind === 'task' && !rec.isUnlinked) {

        const custMult = 1.0 + Math.min(0.65, (custodyCountByTask.get(e.canonical_id) || 0) * 0.22 + Math.log2(1 + (rec.degree || 0)) * 0.14);
        spindleRows.push({
          pos: ePos,
          scale: [s * 1.18, s * 1.45 * custMult, s * 1.18],
          rotY: rec.rotY,
          color: [col[0], col[1], col[2], alpha],
          emissive: emis,
          stratumIndex: rec.stratumIndex,
          selected: isSelected || isHovered,
          pickId,
        });

        if (leasedTaskIds.has(e.canonical_id)) {
          const gR = s * 2.15;
          gimbalARows.push({
            pos: ePos,
            scale: [gR, gR, gR],
            rotY: rec.rotY + 0.3,
            color: [pal.brass[0], pal.brass[1], pal.brass[2], alpha * 0.88],
            emissive: 0.36,
            stratumIndex: rec.stratumIndex,
            selected: isSelected,
            pickId: 0,
          });
          gimbalBRows.push({
            pos: ePos,
            scale: [gR * 1.24, gR * 1.24, gR * 1.24],
            rotY: rec.rotY - 0.6,
            color: [pal.brass[0] * 0.92, pal.brass[1] * 0.92, pal.brass[2] * 0.88, alpha * 0.64],
            emissive: 0.24,
            stratumIndex: rec.stratumIndex,
            selected: isSelected,
            pickId: 0,
          });
        }
      } else if (isGovernanceScene && (eKind === 'decision' || eKind === 'decision_session' || eKind === 'approval') && !rec.isUnlinked) {

        buckets.octahedron.push({
          pos: ePos,
          scale: [s * 1.28, s * 1.48, s * 1.28],
          rotY: rec.rotY,
          color: [col[0], col[1], col[2], alpha],
          emissive: emis,
          stratumIndex: rec.stratumIndex,
          selected: isSelected || isHovered,
          pickId,
        });
        haloRows.push({
          pos: ePos,
          scale: [s * 1.72, s * 1.72, s * 1.72],
          rotY: rec.rotY,
          color: [pal.brass[0], pal.brass[1], pal.brass[2], alpha * 0.78],
          emissive: 0.36,
          stratumIndex: rec.stratumIndex,
          selected: isSelected,
          pickId: 0,
        });
      } else if (laminaCount >= 2 && !rec.isUnlinked) {
        const stackTotalH = scaleVec[1] * 1.46;
        const plateH = (stackTotalH / laminaCount) * 0.58;
        for (let li = 0; li < laminaCount; li++) {
          const frac = (li / (laminaCount - 1)) - 0.5;
          const taper = 1.04 - Math.abs(frac) * 0.12;
          laminaRows.push({
            pos: [ePos[0], ePos[1] + frac * stackTotalH, ePos[2]],
            scale: [s * taper, Math.max(0.015, plateH), s * taper],
            rotY: rec.rotY + li * 0.08,
            color: [col[0] * (0.90 + 0.12 * (li / laminaCount)), col[1] * (0.90 + 0.12 * (li / laminaCount)), col[2] * (0.92 + 0.10 * (li / laminaCount)), alpha],
            emissive: emis + (li === laminaCount - 1 ? 0.06 : 0.0),
            stratumIndex: rec.stratumIndex,
            selected: isSelected || isHovered,
            pickId,
          });
        }
      } else {
        buckets[rec.polyhedron].push({
          pos: ePos,
          scale: scaleVec,
          rotY: rec.rotY,
          color: [col[0], col[1], col[2], alpha],
          emissive: emis,
          stratumIndex: rec.stratumIndex,
          selected: isSelected || isHovered,
          pickId,
        });
      }





      if (isGovernanceScene && !rec.isUnlinked && (eKind === 'task_verification' || eKind === 'proof_event' || eKind === 'claim')) {
        if (rec.proofPosture === 'stale') {
          fracturedProofRows.push({
            pos: [ePos[0], ePos[1] + s * 0.25, ePos[2]],
            scale: [s * 1.55, s * 1.55, s * 1.55],
            rotY: rec.rotY,
            color: [0.85, 0.55, 0.24, alpha * 0.86],
            emissive: 0.36,
            stratumIndex: rec.stratumIndex,
            selected: isSelected,
            pickId: 0,
          });
        } else if (isGenuineCycleOrFault) {
          gimbalBRows.push({
            pos: ePos,
            scale: [s * 1.85, s * 1.85, s * 1.85],
            rotY: rec.rotY,
            color: [pal.vermilion[0], pal.vermilion[1], pal.vermilion[2], alpha * 0.90],
            emissive: 0.44,
            stratumIndex: rec.stratumIndex,
            selected: isSelected,
            pickId: 0,
          });
        }
      }

      if (ifaceCount > 0 && !rec.isUnlinked) {
        const crownY = ePos[1] + scaleVec[1] * (laminaCount >= 2 ? 0.88 : 1.06);
        const crownR = s * Math.min(1.24, 0.98 + ifaceCount * 0.04);
        crownRows.push({
          pos: [ePos[0], crownY, ePos[2]],
          scale: [crownR, s * 0.34, crownR],
          rotY: rec.rotY,
          color: isSelected ? [0.68, 0.92, 1.0, 0.96] : [0.80, 0.89, 0.98, alpha * 0.88],
          emissive: isSelected ? 0.62 : 0.28,
          stratumIndex: rec.stratumIndex,
          selected: isSelected || isHovered,
          pickId,
        });
      }


      const marker = this._markerMap.get(e.canonical_id);
      if (!rec.isUnlinked && rec.proofPosture === 'verified') {
        haloRows.push({
          pos: ePos,
          scale: [s * 1.65, s * 1.65, s * 1.65],
          rotY: rec.rotY,
          color: [pal.sage[0], pal.sage[1], pal.sage[2], alpha * 0.82],
          emissive: 0.48,
          stratumIndex: rec.stratumIndex,
          selected: isSelected,
          pickId: 0,
        });
      }
      if (marker && !rec.isUnlinked) {
        const mc = hexToRgb01(marker.color);
        haloRows.push({
          pos: ePos,
          scale: [s * 1.85, s * 1.85, s * 1.85],
          rotY: rec.rotY,
          color: [mc[0], mc[1], mc[2], 0.84],
          emissive: 0.62,
          stratumIndex: rec.stratumIndex,
          selected: true,
          pickId: 0,
        });
      }
      if (isSelected) {
        haloRows.push({
          pos: ePos,
          scale: [s * 2.15, s * 2.15, s * 2.15],
          rotY: 0,
          color: [0.490, 0.827, 0.988, 0.92],
          emissive: 0.72,
          stratumIndex: rec.stratumIndex,
          selected: true,
          pickId: 0,
        });
      }
    }

    for (const type of POLYHEDRON_TYPES) {
      this._uploadInstances(this.instancedMeshes[type], buckets[type]);
    }
    this._uploadInstances(this.laminaInstanced, laminaRows);
    this._uploadInstances(this.crownInstanced, crownRows);
    this._uploadInstances(this.plinthInstanced, plinthRows);
    this._uploadInstances(this.haloInstanced, haloRows);


    let rProjArcCount = 0;
    let rPartRingCount = 0;
    this._reasoningPartitionCenters = [];
    if (this._reasoningResult && !isGovernanceScene) {
      const rr = this._reasoningResult;
      if (rr.projection && Array.isArray(rr.projection.projection_edges)) {
        const targetAnchors = new Map();
        const dc = this._dualComposition;
        const projEdges = rr.projection.projection_edges.slice(0, 96);
        projEdges.forEach((pe, idx) => {
          const srcPos = liftedRenderPos.get(pe.from);
          if (!srcPos) return;
          let dstPos = targetAnchors.get(pe.to);
          if (!dstPos) {
            if (dc && Array.isArray(dc.surveyPerimeters)) {
              const sp = dc.surveyPerimeters.find((s) => pe.to.includes(s.label) || pe.to.includes(s.govCanonicalId));
              if (sp) dstPos = sp.beaconPos;
            }
            if (!dstPos && dc && Array.isArray(dc.commandRings)) {
              const cr = dc.commandRings.find((c) => pe.to.includes(c.label) || pe.to.includes(c.govCanonicalId));
              if (cr) dstPos = cr.spindlePos;
            }
            if (!dstPos) {
              const ang = (idx * 2.399963) % (Math.PI * 2);
              const rad = 0.52 + (idx % 3) * 0.18;
              dstPos = [srcPos[0] + Math.cos(ang) * rad, srcPos[1] + 0.96 + (idx % 3) * 0.14, srcPos[2] + Math.sin(ang) * rad];
            }
            targetAnchors.set(pe.to, dstPos);
            const bCol = pe.status === 'stale'
              ? (isLight ? [0.76, 0.44, 0.14] : [0.90, 0.58, 0.24])
              : (isLight ? [0.72, 0.56, 0.18] : [0.94, 0.84, 0.50]);
            reasoningBeaconRows.push({
              pos: dstPos,
              scale: [0.075, 0.125, 0.075],
              rotY: idx * 0.7,
              color: [bCol[0], bCol[1], bCol[2], 0.96],
              emissive: 0.48,
              stratumIndex: 1.5,
              selected: true,
              pickId: 0,
            });
          }
          const midY = Math.max(srcPos[1], dstPos[1]) + 0.42;
          const arcCol = pe.status === 'stale'
            ? (isLight ? [0.74, 0.38, 0.12, 0.92] : [0.90, 0.56, 0.24, 0.92])
            : (isLight ? [0.64, 0.46, 0.14, 0.94] : [0.94, 0.84, 0.52, 0.94]);
          reasoningTubeDefs.push({
            from: [srcPos[0], srcPos[1] + 0.12, srcPos[2]],
            to: dstPos,
            c1: [srcPos[0] * 0.65 + dstPos[0] * 0.35, midY, srcPos[2] * 0.65 + dstPos[2] * 0.35],
            c2: [srcPos[0] * 0.35 + dstPos[0] * 0.65, midY, srcPos[2] * 0.35 + dstPos[2] * 0.65],
            radius: 0.013,
            color: arcCol,
            emissive: 0.44,
            pickId: 0,
            fromStratum: 1.5,
            toStratum: 1.5,
            style: 'solid',
            addArrow: true,
            taperDirection: true,
          });
          rProjArcCount++;
        });
      }

      if (Array.isArray(rr.partitions) && rr.partitions.length > 0) {
        const palKey = isLight ? 'light' : 'dark';
        const activeParts = rr.partitions.filter((part) => (part.ids || []).some((id) => liftedRenderPos.has(id)));
        const partCount = Math.max(1, activeParts.length);
        let activeIdx = 0;
        rr.partitions.forEach((part, pIdx) => {
          const pts = (part.ids || []).map((id) => liftedRenderPos.get(id)).filter(Boolean);
          if (pts.length === 0) return;
          let cx = 0;
          let cz = 0;
          for (const p of pts) { cx += p[0]; cz += p[2]; }
          cx /= pts.length;
          cz /= pts.length;
          let maxR = 0.58;
          for (const p of pts) {
            const d = Math.hypot(p[0] - cx, p[2] - cz) + 0.38;
            if (d > maxR) maxR = d;
          }
          const ringR = Math.min(maxR, 4.6) + pIdx * 0.08;
          const pCol = REASONING_PARTITION_PALETTE[pIdx % REASONING_PARTITION_PALETTE.length][palKey];
          const segs = 36;
          for (let i = 0; i < segs; i++) {
            const a0 = (i / segs) * Math.PI * 2;
            const a1 = ((i + 1) / segs) * Math.PI * 2;
            const x0 = cx + Math.cos(a0) * ringR;
            const z0 = cz + Math.sin(a0) * ringR;
            const x1 = cx + Math.cos(a1) * ringR;
            const z1 = cz + Math.sin(a1) * ringR;
            const y0 = groundOffsetY(x0, z0, 0) + 0.07;
            const y1 = groundOffsetY(x1, z1, 0) + 0.07;
            reasoningTubeDefs.push({
              from: [x0, y0, z0],
              to: [x1, y1, z1],
              c1: [x0, y0, z0],
              c2: [x1, y1, z1],
              radius: 0.014,
              color: [pCol[0], pCol[1], pCol[2], 0.90],
              emissive: 0.34,
              pickId: 0,
              fromStratum: 1.5,
              toStratum: 1.5,
              style: 'solid',
              addArrow: false,
              taperDirection: false,
            });
          }
          const frac = partCount === 1 ? 0.5 : (activeIdx / (partCount - 1));
          const bearing = (0.18 + frac * 0.64) * Math.PI;
          const bx = cx + Math.cos(bearing) * ringR;
          const bz = cz + Math.sin(bearing) * ringR;
          const by = groundOffsetY(bx, bz, 0) + 0.14;
          activeIdx++;
          this._reasoningPartitionCenters.push({
            key: part.key,
            label: part.label,
            count: part.count,
            total: rr.result_count || pts.length,
            center: [bx, by, bz],
            radius: ringR,
            color: [...pCol],
          });
          rPartRingCount++;
        });
      }
    }
    this._uploadInstances(this.reasoningCollarInstanced, reasoningCollarRows);
    this._uploadInstances(this.reasoningBeaconInstanced, reasoningBeaconRows);
    this.reasoningTubeMesh = this._replaceTubeMesh(
      this.reasoningTubeMesh,
      buildSweptBezierTubesMesh(reasoningTubeDefs, { tubeSegs: 8, radialSegs: 6 }),
    );
    this._rebuildFrontierOverlays();
    this._reasoningDiagnostics = {
      active: Boolean(reasoningVis && reasoningVis.active),
      topOp: reasoningVis ? reasoningVis.topOp : '',
      matchedCount: rMatchedCount,
      elevatedCount: rElevatedCount,
      recededCount: rRecededCount,
      maxHorizontalDrift: rMaxHorizDrift,
      collarCount: reasoningCollarRows.length,
      projectionArcCount: rProjArcCount,
      partitionRingCount: rPartRingCount,
    };
    this._uploadInstances(this.astrolabeSpindleInstanced, spindleRows);
    this._uploadInstances(this.gimbalRingAInstanced, gimbalARows);
    this._uploadInstances(this.gimbalRingBInstanced, gimbalBRows);
    this._uploadInstances(this.proofFracturedInstanced, fracturedProofRows);


    const blockerTubeDefs = blockerEdges.slice(0, 64).map((be) => ({
      from: be.from,
      to: be.to,
      radius: 0.011,
      color: [pal.vermilion[0], pal.vermilion[1], pal.vermilion[2], 0.88],
      emissive: 0.40,
      pickId: 0,
      fromStratum: 1.5,
      toStratum: 1.5,
      style: 'double_rail',
      addArrow: true,
      taperDirection: false,
    }));
    this.blockerBraceTubeMesh = this._replaceTubeMesh(
      this.blockerBraceTubeMesh,
      buildSweptBezierTubesMesh(blockerTubeDefs, { tubeSegs: 10, radialSegs: 6 }),
    );


    const govCustRows = [];
    const govProofRows = [];
    const govDetEdges = [];
    if (isGovernanceScene && this._activeGovDetail && this._activeGovDetail.layout && this.state.mode === 'mesh') {
      const gLay = this._activeGovDetail.layout;
      for (const ci of gLay.custodyItems || []) {
        const pid = nextPickId++;
        this.pickRegistry.set(pid, {
          kind: 'gov_custody_detail',
          canonicalId: ci.id,
          item: ci,
          label: ci.label,
          meta: `${ci.kind} · ${ci.role} · ${ci.status}`,
        });
        const cCol = (ci.kind === 'decision' || ci.kind === 'approval')
          ? [0.91, 0.86, 0.71, 0.96]
          : [pal.brass[0], pal.brass[1], pal.brass[2], 0.94];
        govCustRows.push({
          pos: ci.pos,
          scale: ci.scale,
          rotY: ci.rotY,
          color: cCol,
          emissive: 0.34,
          stratumIndex: 1.5,
          selected: false,
          pickId: pid,
        });
      }
      for (const pi of gLay.proofItems || []) {
        const pid = nextPickId++;
        this.pickRegistry.set(pid, {
          kind: 'gov_proof_detail',
          canonicalId: pi.id,
          item: pi,
          label: pi.label,
          meta: `${pi.proofApplicability || pi.epistemicState}${pi.candidateSha ? ` @ ${pi.candidateSha.slice(0, 8)}` : ''}`,
        });
        const isVer = pi.proofApplicability === 'currently_applicable' || pi.epistemicState === 'verified';
        const isFail = pi.epistemicState === 'failed' || pi.epistemicState === 'blocked';
        const pCol = isVer
          ? [pal.sage[0], pal.sage[1], pal.sage[2], 0.96]
          : (isFail ? [pal.vermilion[0], pal.vermilion[1], pal.vermilion[2], 0.94] : [0.84, 0.56, 0.26, 0.90]);
        govProofRows.push({
          pos: pi.pos,
          scale: pi.scale,
          rotY: pi.rotY,
          color: pCol,
          emissive: isVer ? 0.42 : 0.30,
          stratumIndex: 1.5,
          selected: false,
          pickId: pid,
        });
      }
      for (const de of gLay.detailEdges || []) {
        const isProof = de.level === 'proof';
        const isVer = de.proofApplicability === 'currently_applicable' || de.status === 'verified';
        const col = isProof
          ? (isVer ? [pal.sage[0], pal.sage[1], pal.sage[2], 0.76] : [0.84, 0.56, 0.26, 0.68])
          : [pal.brass[0], pal.brass[1], pal.brass[2], 0.72];
        govDetEdges.push({
          from: de.from,
          to: de.to,
          radius: isProof ? 0.0048 : 0.0062,
          color: col,
          emissive: 0.24,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: isProof && !isVer ? 'segmented' : 'solid',
          addArrow: false,
          taperDirection: true,
        });
      }
    }
    this._uploadInstances(this.govDetailCustodyInstanced, govCustRows);
    this._uploadInstances(this.govDetailProofInstanced, govProofRows);
    this.govDetailTubeMesh = this._replaceTubeMesh(
      this.govDetailTubeMesh,
      buildSweptBezierTubesMesh(govDetEdges, { tubeSegs: 8, radialSegs: 5 }),
    );


    const fileRows = [];
    const symBuckets = {};
    for (const type of POLYHEDRON_TYPES) symBuckets[type] = [];
    const detailFileEdgeDefs = [];
    const detailSymEdgeDefs = [];

    if (this._activeDetail && this._activeDetail.layout && this.state.mode === 'mesh') {
      const det = this._activeDetail.detail;
      const dLay = this._activeDetail.layout;
      const compCid = this._activeDetail.canonicalId;
      const anchor = this._activeDetail.anchorPos;

      for (const fItem of dLay.files) {
        const f = fItem.file;
        const isSelFile = this._selectedFilePath === f.file_path;
        const pickId = nextPickId++;
        this.pickRegistry.set(pickId, {
          kind: 'file',
          canonicalId: compCid,
          componentId: det.component_id,
          filePath: f.file_path,
          file: f,
          detail: det,
          worldPos: fItem.pos,
          label: f.base_name,
          meta: `${f.language} · ${f.committed_bytes} B · ${(f.symbols || []).length} symbols`,
        });
        const baseC = isSelFile
          ? [0.49, 0.85, 0.99, 0.98]
          : (f.supported ? [0.76, 0.84, 0.92, 0.92] : [0.56, 0.62, 0.70, 0.66]);
        fileRows.push({
          pos: fItem.pos,
          scale: isSelFile ? [fItem.scale[0] * 1.24, fItem.scale[1] * 1.24, fItem.scale[2] * 1.24] : fItem.scale,
          rotY: fItem.rotY,
          color: baseC,
          emissive: isSelFile ? 0.56 : 0.18,
          stratumIndex: 1.5,
          selected: isSelFile,
          pickId,
        });

        detailFileEdgeDefs.push({
          from: anchor,
          to: fItem.pos,
          radius: 0.0032,
          color: [0.58, 0.72, 0.86, 0.30],
          emissive: 0.10,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'filament',
          addArrow: false,
          taperDirection: true,
        });
      }

      for (const fe of dLay.fileEdges) {
        detailFileEdgeDefs.push({
          from: fe.from,
          to: fe.to,
          radius: 0.0048,
          color: [0.42, 0.80, 0.74, 0.74],
          emissive: 0.24,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'solid',
          addArrow: false,
          taperDirection: true,
        });
      }

      for (const sItem of dLay.symbols) {
        const s = sItem.symbol;
        const isSelSym = this._selectedSymbolId === s.id;
        const pickId = nextPickId++;
        this.pickRegistry.set(pickId, {
          kind: 'symbol',
          canonicalId: compCid,
          componentId: det.component_id,
          filePath: s.file_path,
          symbolId: s.id,
          symbol: s,
          file: sItem.file,
          detail: det,
          worldPos: sItem.pos,
          label: `${s.kind} ${s.name}`,
          meta: `${s.file_path}:${s.line} · ${s.visibility}`,
        });
        let sCol = [0.74, 0.82, 0.90, 0.94];
        let sEmis = 0.20;
        if (s.kind === 'trait' || s.kind === 'interface') { sCol = [0.44, 0.84, 0.80, 0.96]; sEmis = 0.32; }
        else if (s.kind === 'struct' || s.kind === 'class' || s.kind === 'enum') { sCol = [0.78, 0.85, 0.95, 0.96]; sEmis = 0.26; }
        else if (s.kind === 'heading') { sCol = [0.85, 0.78, 0.62, 0.92]; sEmis = 0.22; }
        else if (s.visibility === 'public' || s.visibility === 'exported') { sCol = [0.64, 0.80, 0.94, 0.94]; sEmis = 0.24; }
        if (isSelSym) { sCol = [0.49, 0.88, 1.0, 1.0]; sEmis = 0.64; }
        symBuckets[sItem.polyhedron].push({
          pos: sItem.pos,
          scale: isSelSym ? [sItem.scale[0] * 1.45, sItem.scale[1] * 1.45, sItem.scale[2] * 1.45] : sItem.scale,
          rotY: sItem.rotY,
          color: sCol,
          emissive: sEmis,
          stratumIndex: 1.5,
          selected: isSelSym,
          pickId,
        });
      }

      for (const se of dLay.symbolEdges) {
        const isDecl = se.edge.basis === 'static_syntax_declaration';
        detailSymEdgeDefs.push({
          from: se.from,
          to: se.to,
          radius: isDecl ? 0.0036 : 0.0028,
          color: isDecl ? [0.56, 0.88, 0.98, 0.82] : [0.38, 0.82, 0.66, 0.72],
          emissive: isDecl ? 0.36 : 0.24,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'solid',
          addArrow: false,
          taperDirection: true,
        });
      }
    }

    this._uploadInstances(this.fileInstanced, fileRows);
    for (const type of POLYHEDRON_TYPES) {
      this._uploadInstances(this.symbolInstancedMeshes[type], symBuckets[type]);
    }
    this.detailFileTubeMesh = this._replaceTubeMesh(
      this.detailFileTubeMesh,
      buildSweptBezierTubesMesh(detailFileEdgeDefs, { tubeSegs: 8, radialSegs: 5 }),
    );
    this.detailSymbolTubeMesh = this._replaceTubeMesh(
      this.detailSymbolTubeMesh,
      buildSweptBezierTubesMesh(detailSymEdgeDefs, { tubeSegs: 8, radialSegs: 5 }),
    );


    const voxelRows = [];
    if (this.state.mode === 'voxel' || this.state.dimensions?.volume) {
      const isComposedOverlay = this.state.mode !== 'voxel' && Boolean(this.state.dimensions?.volume);
      for (const cell of this.voxelCells) {
        const pickId = nextPickId++;
        const rep = cell.members[0] || null;
        this.pickRegistry.set(pickId, {
          kind: 'voxel',
          canonicalId: rep?.canonical_id || null,
          entity: rep,
          cell,
          label: `Volumetric Cell (${cell.members.length} records)`,
          meta: `${this.state.voxelMeasure} · ${cell.verified} verified · ${cell.risk} flagged`,
        });
        const hScale = (0.28 + cell.intensity * 0.78) * (isComposedOverlay ? 0.86 : 1.0);
        const wScale = (0.36 + cell.intensity * 0.34) * (isComposedOverlay ? 0.82 : 1.0);
        voxelRows.push({
          pos: [cell.pos[0], cell.pos[1] + (hScale - 0.3) * 0.14, cell.pos[2]],
          scale: [wScale, hScale, wScale],
          rotY: 0,
          color: [cell.color[0], cell.color[1], cell.color[2], (0.22 + cell.intensity * 0.36) * (isComposedOverlay ? 0.62 : 1.0)],
          emissive: 0.14 + cell.intensity * 0.24,
          stratumIndex: cell.stratumIndex,
          selected: Boolean(selectedId && cell.members.some((m) => m.canonical_id === selectedId)),
          pickId: isComposedOverlay ? 0 : pickId,
        });
      }
    }
    this._uploadInstances(this.voxelInstanced, voxelRows);


    const chamberRows = [];
    if (this.state.mode === 'decompose') {
      for (const ch of this.chambers) {
        const pickId = nextPickId++;
        this.pickRegistry.set(pickId, {
          kind: 'chamber',
          chamber: ch,
          drillPath: ch.drillPath,
          label: `Chamber: ${ch.title}`,
          meta: `${ch.subtitle} · click to fly into chamber`,
        });
        chamberRows.push({
          pos: ch.center,
          scale: ch.size,
          rotY: 0,
          color: [ch.color[0], ch.color[1], ch.color[2], 0.18],
          emissive: 0.18,
          stratumIndex: this.state.decomposePath.length === 0 ? ch.stratumIndex : 1.5,
          selected: false,
          pickId,
        });
      }
    }
    this._uploadInstances(this.chamberInstanced, chamberRows);


    const macroDefs = [];
    if (this.state.mode !== 'decompose') {
      for (const b of topology.macroBundles || []) {
        const pickId = nextPickId++;
        const rFrom = topology.regions.find((r) => r.id === b.fromRegionId);
        const rTo = topology.regions.find((r) => r.id === b.toRegionId);
        this.pickRegistry.set(pickId, {
          kind: 'bundle',
          bundleId: b.bundleId,
          bundle: b,
          fromCanonicalId: b.representativeEdge?.from_canonical_id || null,
          label: `${rFrom?.label || 'Region'} -> ${rTo?.label || 'Region'} (${b.edgeCount})`,
          meta: `${b.basis} · ${b.edgeCount} canonical relations`,
        });
        const st = edgeStyleForBasis(b.basis, b.inCycle);
        const rad = 0.011 + 0.0075 * Math.log2(1 + b.edgeCount);
        const col = isGovernanceScene && !b.inCycle
          ? [pal.brass[0], pal.brass[1], pal.brass[2], st.color[3] * 0.92]
          : [...st.color];
        if (selectedRegionId && b.fromRegionId !== selectedRegionId && b.toRegionId !== selectedRegionId) {
          col[3] *= 0.25;
        }
        if (dualActive) col[3] *= this._dualComposition.codeAlpha;
        const mFrom = shiftY(b.controlPoints[0]);
        const mTo = shiftY(b.controlPoints[3]);
        const mDist = Math.hypot(mTo[0] - mFrom[0], mTo[2] - mFrom[2]);
        const archLift = terrainActive ? Math.max(0.24, Math.min(0.72, mDist * 0.16)) : 0.0;
        const mC1 = shiftY(b.controlPoints[1]);
        const mC2 = shiftY(b.controlPoints[2]);
        macroDefs.push({
          from: mFrom,
          c1: [mC1[0], Math.max(mC1[1], Math.max(mFrom[1], mTo[1])) + archLift, mC1[2]],
          c2: [mC2[0], Math.max(mC2[1], Math.max(mFrom[1], mTo[1])) + archLift, mC2[2]],
          to: mTo,
          radius: rad,
          color: col,
          emissive: st.emissive,
          pickId,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: st.style === 'segmented' ? 'solid' : st.style,
          addArrow: false,
          taperWaist: true,
          taperDirection: true,
        });
      }
    }
    this.macroTubeMesh = this._replaceTubeMesh(
      this.macroTubeMesh,
      buildSweptBezierTubesMesh(macroDefs, { tubeSegs: preset.tubeSegs, radialSegs: preset.radialSegs }),
    );


    const microDefs = [];
    const edges = topology.resolvedEdges || [];
    let ambientCount = 0;
    const maxEdges = this.state.mode === 'voxel' ? Math.floor(preset.maxEdges * 0.4) : preset.maxEdges;

    for (let i = 0; i < edges.length; i++) {
      const ed = edges[i];
      if (ed.from_canonical_id === ed.to_canonical_id) continue;
      const a = activePlaced.get(ed.from_canonical_id);
      const b = activePlaced.get(ed.to_canonical_id);
      if (!a || !b) continue;

      const inLineage = focusId && lineageEdges.has(ed.edge_id);
      const inIso = !isolatedId || (isolatedNodes.has(ed.from_canonical_id) && isolatedNodes.has(ed.to_canonical_id));
      if (!inIso) continue;
      const sameRegion = a.regionId && a.regionId === b.regionId;
      const isGenuineSccEdge = Boolean(a.inTopologicalCycle && b.inTopologicalCycle && a.sccId === b.sccId && a.sccSize >= 2);
      const fromShortId = a.entity?.key?.id || '';
      const toShortId = b.entity?.key?.id || '';
      const isSdpViolationEdge = Boolean(
        !isGovernanceScene
        && this._analyticalProfile?.sdpEdgeKeys?.has(`${fromShortId}->${toShortId}`)
        && (this.state.analyticalField === 'martin_instability' || this.state.analyticalField === 'brandes_bottleneck'),
      );
      if (!inLineage && !isGenuineSccEdge && !isSdpViolationEdge) {
        if (!sameRegion && this.state.mode !== 'decompose') continue;
        if (ambientCount >= maxEdges) continue;
        ambientCount++;
      }

      const pickId = nextPickId++;
      this.pickRegistry.set(pickId, {
        kind: 'edge',
        edgeId: ed.edge_id,
        edge: ed,
        fromCanonicalId: ed.from_canonical_id,
        toCanonicalId: ed.to_canonical_id,
        label: isSdpViolationEdge
          ? `SDP Violation (${ed.edge_kind || 'import'})`
          : `${ed.edge_kind || 'relation'} (${ed.basis || 'ref'})`,
        meta: `${a.entity.label || ed.from_canonical_id} -> ${b.entity.label || ed.to_canonical_id}`,
      });

      const st = edgeStyleForBasis(ed.basis, isGenuineSccEdge);
      const col = isSdpViolationEdge
        ? [0.92, 0.28, 0.22, 0.94]
        : (isGovernanceScene && !isGenuineSccEdge
          ? [pal.brass[0] * 0.96, pal.brass[1] * 0.94, pal.brass[2] * 0.92, st.color[3] * 0.92]
          : [...st.color]);
      let rad = isSdpViolationEdge ? Math.max(0.011, st.radius * 1.45) : st.radius * 0.68;
      let emis = isSdpViolationEdge ? 0.56 : st.emissive;

      if (inLineage) {
        col[0] = isGovernanceScene ? pal.brass[0] : 0.54;
        col[1] = isGovernanceScene ? pal.brass[1] : 0.84;
        col[2] = isGovernanceScene ? pal.brass[2] : 0.99;
        col[3] = 0.88;
        rad = Math.max(0.0055, Math.min(0.0085, rad * 1.05));
        emis = 0.44;
      } else if (focusId) {
        col[3] *= 0.16;
      } else if (selectedRegionId && a.regionId !== selectedRegionId && b.regionId !== selectedRegionId) {
        col[3] *= 0.18;
      }
      if (dualActive) col[3] *= this._dualComposition.codeAlpha;

      const apPos = getRenderPos(ed.from_canonical_id, a.pos);
      const bpPos = getRenderPos(ed.to_canonical_id, b.pos);
      microDefs.push({
        from: apPos,
        to: bpPos,
        radius: rad,
        color: col,
        emissive: emis,
        pickId,
        fromStratum: this.state.mode === 'decompose' && this.state.decomposePath.length > 0 ? 1.5 : a.stratumIndex,
        toStratum: this.state.mode === 'decompose' && this.state.decomposePath.length > 0 ? 1.5 : b.stratumIndex,
        style: inLineage ? 'solid' : st.style,
        bowSign: (i % 2 === 0 ? 1 : -1),
        addArrow: false,
        taperWaist: false,
        taperDirection: true,
      });
    }
    this.microTubeMesh = this._replaceTubeMesh(
      this.microTubeMesh,
      buildSweptBezierTubesMesh(microDefs, { tubeSegs: Math.max(8, preset.tubeSegs - 2), radialSegs: Math.max(5, preset.radialSegs - 2) }),
    );


    const upFiberDefs = [];
    const down1FiberDefs = [];
    const down2FiberDefs = [];
    if (focalBlast && dissectTargetId) {
      for (const ed of focalBlast.upstreamEdges.slice(0, 48)) {
        const a = activePlaced.get(ed.from_canonical_id);
        const b = activePlaced.get(ed.to_canonical_id);
        if (!a || !b) continue;
        upFiberDefs.push({
          from: getRenderPos(ed.to_canonical_id, b.pos),
          to: getRenderPos(ed.from_canonical_id, a.pos),
          radius: 0.0115,
          color: [0.56, 0.86, 0.92, 0.92],
          emissive: 0.46,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'solid',
          addArrow: true,
          taperDirection: true,
        });
      }
      for (const ed of focalBlast.downstream1Edges.slice(0, 64)) {
        const a = activePlaced.get(ed.from_canonical_id);
        const b = activePlaced.get(ed.to_canonical_id);
        if (!a || !b) continue;
        down1FiberDefs.push({
          from: getRenderPos(ed.to_canonical_id, b.pos),
          to: getRenderPos(ed.from_canonical_id, a.pos),
          radius: 0.0125,
          color: [0.86, 0.69, 0.36, 0.94],
          emissive: 0.50,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'solid',
          addArrow: true,
          taperDirection: true,
        });
      }
      for (const ed of focalBlast.downstream2Edges.slice(0, 72)) {
        const a = activePlaced.get(ed.from_canonical_id);
        const b = activePlaced.get(ed.to_canonical_id);
        if (!a || !b) continue;
        down2FiberDefs.push({
          from: getRenderPos(ed.to_canonical_id, b.pos),
          to: getRenderPos(ed.from_canonical_id, a.pos),
          radius: 0.0068,
          color: [0.72, 0.78, 0.86, 0.62],
          emissive: 0.18,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'segmented',
          addArrow: false,
          taperDirection: false,
        });
      }
    }
    this.dissectUpstreamTubeMesh = this._replaceTubeMesh(
      this.dissectUpstreamTubeMesh,
      buildSweptBezierTubesMesh(upFiberDefs, { tubeSegs: 12, radialSegs: 6 }),
    );
    this.dissectDownstream1TubeMesh = this._replaceTubeMesh(
      this.dissectDownstream1TubeMesh,
      buildSweptBezierTubesMesh(down1FiberDefs, { tubeSegs: 12, radialSegs: 6 }),
    );
    this.dissectDownstream2TubeMesh = this._replaceTubeMesh(
      this.dissectDownstream2TubeMesh,
      buildSweptBezierTubesMesh(down2FiberDefs, { tubeSegs: 10, radialSegs: 5 }),
    );


    const propWaveDefs = [];
    const waveSourceBlast = focalBlast
      ? { focusCanonicalId: dissectTargetId, downstream1Hop: focalBlast.downstream1Hop, downstream2Hop: focalBlast.downstream2Hop }
      : (this._dualFocalBlast
          ? { focusCanonicalId: this._dualFocalBlast.focusCanonicalId, downstream1Hop: this._dualFocalBlast.codeDownstream1, downstream2Hop: this._dualFocalBlast.codeDownstream2 }
          : null);
    if (waveSourceBlast) {
      const propWaves = buildPropagationContourWaves(waveSourceBlast, this._renderPosMap, this.terrainMeshData, { theme: this.state.theme });
      for (const wv of propWaves) {
        for (let pi = 0; pi < wv.points.length - 1; pi++) {
          if (pi % 2 === 1 && wv.hop === 2) continue;
          propWaveDefs.push({
            from: wv.points[pi],
            to: wv.points[pi + 1],
            c1: wv.points[pi],
            c2: wv.points[pi + 1],
            radius: wv.hop === 1 ? 0.022 : 0.013,
            color: wv.color,
            emissive: wv.hop === 1 ? 0.42 : 0.24,
            pickId: 0,
            fromStratum: 1.5,
            toStratum: 1.5,
            style: 'segmented',
            addArrow: false,
            taperDirection: false,
          });
        }
      }
    }
    this.propagationWaveTubeMesh = this._replaceTubeMesh(
      this.propagationWaveTubeMesh,
      buildSweptBezierTubesMesh(propWaveDefs, { tubeSegs: 4, radialSegs: 5 }),
    );


    const spineDefs = [];
    for (const reg of topology.regions || []) {
      if (reg.isUnlinked || (reg.constituentIds || []).length < 3) continue;
      const hubs = reg.constituentIds
        .map((id) => activePlaced.get(id))
        .filter(Boolean)
        .sort((x, y) => (y.degree || 0) - (x.degree || 0))
        .slice(0, 4);
      if (hubs.length < 2) continue;
      const primary = hubs[0];
      for (let hi = 1; hi < hubs.length; hi++) {
        spineDefs.push({
          from: shiftY(primary.pos),
          to: shiftY(hubs[hi].pos),
          radius: 0.0062,
          color: isGovernanceScene
            ? [pal.brass[0], pal.brass[1], pal.brass[2], 0.42]
            : [0.788, 0.773, 0.737, 0.44 * (dualActive ? this._dualComposition.codeAlpha : 1.0)],
          emissive: 0.14,
          pickId: 0,
          fromStratum: primary.stratumIndex ?? 1.5,
          toStratum: hubs[hi].stratumIndex ?? 1.5,
          style: 'solid',
          addArrow: false,
          taperDirection: false,
        });
      }
    }
    this.structuralSpineTubeMesh = this._replaceTubeMesh(
      this.structuralSpineTubeMesh,
      buildSweptBezierTubesMesh(spineDefs, { tubeSegs: 8, radialSegs: 5 }),
    );


    const flowDefs = [];
    for (const b of topology.macroBundles || []) {
      if (!b.representativeEdge?.edge_id || !b.controlPoints || b.controlPoints.length < 4) continue;
      flowDefs.push({
        edgeId: b.representativeEdge.edge_id,
        fromCanonicalId: b.representativeEdge.from_canonical_id,
        toCanonicalId: b.representativeEdge.to_canonical_id,
        basis: b.basis || 'explicit_fk',
        inCycle: Boolean(b.inCycle),
        from: shiftY(b.controlPoints[0]),
        c1: shiftY(b.controlPoints[1]),
        c2: shiftY(b.controlPoints[2]),
        to: shiftY(b.controlPoints[3]),
      });
    }
    for (let i = 0; i < edges.length && flowDefs.length < 180; i++) {
      const ed = edges[i];
      if (!ed.edge_id || ed.from_canonical_id === ed.to_canonical_id) continue;
      const a = activePlaced.get(ed.from_canonical_id);
      const b = activePlaced.get(ed.to_canonical_id);
      if (!a || !b) continue;
      const ap = shiftY(a.pos);
      const bp = shiftY(b.pos);
      const dx = bp[0] - ap[0], dy = bp[1] - ap[1], dz = bp[2] - ap[2];
      const bow = (i % 2 === 0 ? 1 : -1) * 0.14;
      flowDefs.push({
        edgeId: ed.edge_id,
        fromCanonicalId: ed.from_canonical_id,
        toCanonicalId: ed.to_canonical_id,
        basis: ed.basis || 'explicit_fk',
        inCycle: Boolean(ed.in_cycle),
        from: ap,
        c1: [ap[0] + dx * 0.33, ap[1] + dy * 0.33 + 0.12, ap[2] + dz * 0.33 + bow],
        c2: [ap[0] + dx * 0.67, ap[1] + dy * 0.67 + 0.12, ap[2] + dz * 0.67 + bow],
        to: bp,
      });
    }
    this._flowEdgeDefs = flowDefs;
    this._updateFlowVectorField();


    for (const key of Array.from(this.pickRegistry.keys())) {
      if (key >= 300000 && key < 400000) this.pickRegistry.delete(key);
    }
    if (dualActive && this._dualComposition && this._dualComposition.mode === 'unified_battlespace') {
      const dc = this._dualComposition;
      const dualBlast = this._dualFocalBlast;
      let nextDualNodePick = 300000;


      const surveyDomeRows = [];
      const surveyPerimTubeDefs = [];
      const commandSpindleRows = [];
      const maxDisplayedPerimeters = 3;
      (dc.surveyPerimeters || []).slice(0, maxDisplayedPerimeters).forEach((sp, spIdx) => {
        const pid = nextDualNodePick++;
        const govRec = dc.govNodeMap.get(sp.govCanonicalId);
        this.pickRegistry.set(pid, {
          kind: 'dual_gov_entity',
          canonicalId: sp.govCanonicalId,
          entity: govRec?.entity || null,
          worldPos: sp.beaconPos,
          label: sp.label,
          meta: `living_spec · governs ${sp.componentIds.length} compounds`,
        });
        const inDual = !dualBlast || dualBlast.govConnected.has(sp.govCanonicalId);

        if (spIdx === 0) {
          const domeAlpha = (inDual ? 0.065 : 0.02) * dc.govAlpha;
          surveyDomeRows.push({
            pos: sp.center,
            scale: [sp.radius, sp.domeHeight, sp.radius],
            rotY: 0,
            color: [sp.color[0], sp.color[1], sp.color[2], domeAlpha],
            emissive: 0.10,
            stratumIndex: 1.5,
            selected: sp.govCanonicalId === selectedId,
            pickId: 0,
          });
        }

        const rScale = 1.0 + spIdx * 0.065;
        for (let i = 0; i < sp.ringPoints.length - 1; i++) {
          const p0 = sp.ringPoints[i];
          const p1 = sp.ringPoints[i + 1];
          const q0x = sp.center[0] + (p0[0] - sp.center[0]) * rScale;
          const q0z = sp.center[2] + (p0[2] - sp.center[2]) * rScale;
          const q1x = sp.center[0] + (p1[0] - sp.center[0]) * rScale;
          const q1z = sp.center[2] + (p1[2] - sp.center[2]) * rScale;
          const q0 = [q0x, groundOffsetY(q0x, q0z, p0[1]) + 0.04, q0z];
          const q1 = [q1x, groundOffsetY(q1x, q1z, p1[1]) + 0.04, q1z];
          surveyPerimTubeDefs.push({
            from: q0,
            to: q1,
            c1: q0,
            c2: q1,
            radius: inDual ? 0.0072 : 0.0048,
            color: [sp.color[0], sp.color[1], sp.color[2], (inDual ? 0.72 : 0.22) * dc.govAlpha],
            emissive: 0.18,
            pickId: pid,
            fromStratum: 1.5,
            toStratum: 1.5,
            style: 'solid',
            addArrow: false,
            taperDirection: false,
          });
        }

        commandSpindleRows.push({
          pos: sp.beaconPos,
          scale: [0.074, 0.115, 0.074],
          rotY: Math.atan2(sp.beaconPos[2], sp.beaconPos[0]),
          color: [sp.color[0], sp.color[1], sp.color[2], (inDual ? 0.94 : 0.28) * dc.govAlpha],
          emissive: 0.24,
          stratumIndex: 1.5,
          selected: sp.govCanonicalId === selectedId,
          pickId: pid,
        });
      });
      this._uploadInstances(this.surveyDomeInstanced, surveyDomeRows);
      this.surveyPerimeterTubeMesh = this._replaceTubeMesh(
        this.surveyPerimeterTubeMesh,
        buildSweptBezierTubesMesh(surveyPerimTubeDefs, { tubeSegs: 4, radialSegs: 5 }),
      );


      const cmdRingARows = [];
      const cmdRingBRows = [];
      for (const cr of dc.commandRings || []) {
        const pid = nextDualNodePick++;
        const govRec = dc.govNodeMap.get(cr.govCanonicalId);
        const isSel = cr.govCanonicalId === selectedId;
        const inDual = !dualBlast || isSel || dualBlast.govConnected.has(cr.govCanonicalId);
        const alpha = (inDual ? 0.94 : 0.18) * dc.govAlpha;
        this.pickRegistry.set(pid, {
          kind: 'dual_gov_entity',
          canonicalId: cr.govCanonicalId,
          entity: govRec?.entity || null,
          worldPos: cr.spindlePos,
          label: cr.label,
          meta: `task (${cr.role}) · governs ${cr.componentIds.join(', ')}`,
        });
        cmdRingARows.push({
          pos: cr.center,
          scale: [cr.radius, cr.radius, cr.radius],
          rotY: cr.rotY,
          color: [cr.color[0], cr.color[1], cr.color[2], alpha],
          emissive: cr.role === 'blocked' ? 0.34 : 0.22,
          stratumIndex: 1.5,
          selected: isSel,
          pickId: pid,
        });
        if (cr.hasActiveCustody) {
          cmdRingBRows.push({
            pos: cr.center,
            scale: [cr.radius * 1.16, cr.radius * 1.16, cr.radius * 1.16],
            rotY: cr.rotY + 1.1,
            color: [cr.color[0] * 0.94, cr.color[1] * 0.94, cr.color[2] * 0.90, alpha * 0.74],
            emissive: 0.18,
            stratumIndex: 1.5,
            selected: isSel,
            pickId: 0,
          });
        }
        commandSpindleRows.push({
          pos: cr.spindlePos,
          scale: [0.072 * (isSel ? 1.3 : 1.0), 0.115 * (isSel ? 1.3 : 1.0), 0.072 * (isSel ? 1.3 : 1.0)],
          rotY: cr.rotY,
          color: [cr.color[0], cr.color[1], cr.color[2], alpha],
          emissive: isSel ? 0.50 : 0.26,
          stratumIndex: 1.5,
          selected: isSel,
          pickId: pid,
        });
      }
      this._uploadInstances(this.commandRingAInstanced, cmdRingARows);
      this._uploadInstances(this.commandRingBInstanced, cmdRingBRows);
      this._uploadInstances(this.commandSpindleInstanced, commandSpindleRows);


      const sealRows = [];
      const fracturedRows = [];
      for (const ps of dc.proofSeals || []) {
        if (ps.proofState === 'stale') {
          fracturedRows.push({
            pos: ps.pos,
            scale: [ps.radius * 1.08, ps.radius * 0.56, ps.radius * 1.08],
            rotY: 0.25,
            color: [ps.color[0], ps.color[1], ps.color[2], 0.92 * dc.govAlpha],
            emissive: 0.28,
            stratumIndex: 1.5,
            selected: ps.canonicalId === selectedId,
            pickId: 0,
          });
        } else {
          sealRows.push({
            pos: ps.pos,
            scale: [ps.radius, ps.radius * 0.38, ps.radius],
            rotY: 0,
            color: [ps.color[0], ps.color[1], ps.color[2], (ps.proofState === 'claimed_only' ? 0.56 : 0.94) * dc.govAlpha],
            emissive: ps.proofState === 'verified' ? 0.34 : (ps.proofState === 'blocked' ? 0.36 : 0.14),
            stratumIndex: 1.5,
            selected: ps.canonicalId === selectedId,
            pickId: 0,
          });
        }
      }
      this._uploadInstances(this.proofSealInstanced, sealRows);
      this._uploadInstances(this.proofFracturedCollarInstanced, fracturedRows);


      const apronRows = [];
      for (const nd of dc.stagingApron || []) {
        const pid = nextDualNodePick++;
        const e = nd.entity;
        const gk = String(e?.key?.kind || 'governance');
        const gst = String(e?.epistemic_state || '').toLowerCase();
        const isSel = nd.canonicalId === selectedId;
        const inDual = !dualBlast || isSel || dualBlast.govConnected.has(nd.canonicalId);
        this.pickRegistry.set(pid, {
          kind: 'dual_gov_entity',
          canonicalId: nd.canonicalId,
          entity: e,
          worldPos: nd.pos,
          label: e?.label || e?.key?.id || gk,
          meta: `${gk} · ${gst || 'observed'} · Command Staging Apron`,
        });
        let col = [...pal.brass];
        if (gst === 'verified') col = [...pal.sage];
        else if (gst === 'blocked' || gst === 'failed') col = [...pal.vermilion];
        else if (gk === 'spec_doc' || gk === 'living_spec') col = isLight ? [0.44, 0.39, 0.62] : [0.60, 0.56, 0.78];
        else if (gk === 'decision' || gk === 'decision_session') col = isLight ? [0.76, 0.67, 0.45] : [0.90, 0.85, 0.70];
        else if (nd.sectorId === 'knowledge') col = [...pal.alabasterSlate];
        apronRows.push({
          pos: nd.pos,
          scale: [0.048 * (isSel ? 1.45 : 1.0), 0.068 * (isSel ? 1.45 : 1.0), 0.048 * (isSel ? 1.45 : 1.0)],
          rotY: Math.atan2(nd.pos[2], nd.pos[0]),
          color: [col[0], col[1], col[2], (inDual ? 0.84 : 0.18) * dc.govAlpha],
          emissive: isSel ? 0.48 : 0.14,
          stratumIndex: 1.5,
          selected: isSel,
          pickId: pid,
        });
      }
      this._uploadInstances(this.stagingApronInstanced, apronRows);

      const apronArcDefs = [];
      for (const sec of dc.stagingSectors || []) {
        const steps = 14;
        for (let i = 0; i < steps; i++) {
          const a0 = sec.startAng + (i / steps) * (sec.endAng - sec.startAng);
          const a1 = sec.startAng + ((i + 1) / steps) * (sec.endAng - sec.startAng);
          const p0x = Math.cos(a0) * (sec.radius - 0.14);
          const p0z = Math.sin(a0) * (sec.radius - 0.14);
          const p1x = Math.cos(a1) * (sec.radius - 0.14);
          const p1z = Math.sin(a1) * (sec.radius - 0.14);
          const p0 = [p0x, groundOffsetY(p0x, p0z, -1.15) + 0.045, p0z];
          const p1 = [p1x, groundOffsetY(p1x, p1z, -1.15) + 0.045, p1z];
          apronArcDefs.push({
            from: p0, to: p1, c1: p0, c2: p1,
            radius: 0.0085,
            color: [sec.color[0], sec.color[1], sec.color[2], 0.56 * dc.govAlpha],
            emissive: 0.14,
            pickId: 0,
            fromStratum: 1.5,
            toStratum: 1.5,
            style: 'solid',
            addArrow: false,
            taperDirection: false,
          });
        }
      }
      this.stagingArcTubeMesh = this._replaceTubeMesh(
        this.stagingArcTubeMesh,
        buildSweptBezierTubesMesh(apronArcDefs, { tubeSegs: 4, radialSegs: 5 }),
      );


      const blockerDefs = (dc.blockerStruts || []).map((bs) => ({
        from: bs.from,
        c1: bs.c1,
        c2: bs.c2,
        to: bs.to,
        radius: 0.013,
        color: bs.color,
        emissive: 0.36,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'double_rail',
        addArrow: true,
        taperDirection: false,
      }));
      this.unifiedBlockerTubeMesh = this._replaceTubeMesh(
        this.unifiedBlockerTubeMesh,
        buildSweptBezierTubesMesh(blockerDefs, { tubeSegs: 10, radialSegs: 6 }),
      );

      const trajDefs = (dc.trajectoryArcs || []).map((ta) => ({
        from: ta.from,
        c1: ta.c1,
        c2: ta.c2,
        to: ta.to,
        radius: 0.0095,
        color: ta.color,
        emissive: ta.emissive || 0.22,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'solid',
        addArrow: false,
        taperWaist: true,
        taperDirection: true,
      }));
      this.unifiedTrajectoryTubeMesh = this._replaceTubeMesh(
        this.unifiedTrajectoryTubeMesh,
        buildSweptBezierTubesMesh(trajDefs, { tubeSegs: 12, radialSegs: 6 }),
      );


      let nextFilPick = 350000;
      const filamentDefs = [];
      for (const fil of dc.filaments || []) {
        const pid = nextFilPick++;
        this.pickRegistry.set(pid, {
          kind: 'dual_intersection',
          filamentId: fil.id,
          filament: fil,
          codeCanonicalId: fil.codeCanonicalId,
          govCanonicalId: fil.govCanonicalId,
          componentId: fil.componentId,
          label: `${fil.govLabel} <-> ${fil.componentId}`,
          meta: `${fil.relationKind} · ${fil.applicability}${fil.candidateSha ? ` @ ${fil.candidateSha.slice(0, 8)}` : ''}`,
        });
        const inDual = !dualBlast || dualBlast.activeFilamentIds.has(fil.id);

        if (fil.role === 'living_spec' && (!dualBlast || !inDual)) continue;
        if (filamentDefs.length >= 16 && !inDual) continue;
        const col = [...fil.color];
        if (dualBlast && !inDual) col[3] *= 0.14;
        filamentDefs.push({
          from: fil.from,
          c1: fil.c1,
          c2: fil.c2,
          to: fil.to,
          radius: inDual && dualBlast ? 0.015 : 0.010,
          color: col,
          emissive: inDual && dualBlast ? Math.min(0.65, fil.emissive + 0.22) : fil.emissive,
          pickId: pid,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: fil.style,
          addArrow: false,
          taperWaist: true,
          taperDirection: false,
        });
      }
      this.dualFilamentTubeMesh = this._replaceTubeMesh(
        this.dualFilamentTubeMesh,
        buildSweptBezierTubesMesh(filamentDefs, { tubeSegs: 10, radialSegs: 6 }),
      );


      this._uploadInstances(this.dualGovSpindleInstanced, []);
      this._uploadInstances(this.dualGovSealInstanced, []);
      this._uploadInstances(this.dualGovGimbalInstanced, []);
      this.dualGovTubeMesh = this._replaceTubeMesh(this.dualGovTubeMesh, buildSweptBezierTubesMesh([]));

      this._govIntersection = {
        satellites: [],
        rings: [],
        arcs: [],
        tensionBraces: [],
        boundCount: dc.boundCount,
        rejectedMismatch: dc.rejectedMismatch,
      };
      this._uploadInstances(this.govSatelliteInstanced, []);
      this._uploadInstances(this.govRingInstanced, []);
      this.govArcTubeMesh = this._replaceTubeMesh(this.govArcTubeMesh, buildSweptBezierTubesMesh([]));
    } else {

      this._uploadInstances(this.surveyDomeInstanced, []);
      this._uploadInstances(this.commandRingAInstanced, []);
      this._uploadInstances(this.commandRingBInstanced, []);
      this._uploadInstances(this.commandSpindleInstanced, []);
      this._uploadInstances(this.proofSealInstanced, []);
      this._uploadInstances(this.proofFracturedCollarInstanced, []);
      this._uploadInstances(this.stagingApronInstanced, []);
      this.surveyPerimeterTubeMesh = this._replaceTubeMesh(this.surveyPerimeterTubeMesh, buildSweptBezierTubesMesh([]));
      this.stagingArcTubeMesh = this._replaceTubeMesh(this.stagingArcTubeMesh, buildSweptBezierTubesMesh([]));
      this.unifiedBlockerTubeMesh = this._replaceTubeMesh(this.unifiedBlockerTubeMesh, buildSweptBezierTubesMesh([]));
      this.unifiedTrajectoryTubeMesh = this._replaceTubeMesh(this.unifiedTrajectoryTubeMesh, buildSweptBezierTubesMesh([]));
      this._uploadInstances(this.dualGovSpindleInstanced, []);
      this._uploadInstances(this.dualGovSealInstanced, []);
      this._uploadInstances(this.dualGovGimbalInstanced, []);
      this.dualGovTubeMesh = this._replaceTubeMesh(this.dualGovTubeMesh, buildSweptBezierTubesMesh([]));
      this.dualFilamentTubeMesh = this._replaceTubeMesh(this.dualFilamentTubeMesh, buildSweptBezierTubesMesh([]));


      if (!isGovernanceScene && this.state.dimensions?.governance && this._govOverlayData) {
        const revSha = this._govOverlayRevSha || this._scene?.source?.observed_head_sha || '';
        const govGeom = buildGovernanceIntersectionGeometry(activePlaced, this._govOverlayData, {
          revisionSha: revSha,
          blend: this.state.governanceBlend,
          theme: this.state.theme,
        });
        this._govIntersection = govGeom;
        let nextGovPick = 350000;
        const satRows = govGeom.satellites.map((sat) => {
          const pid = nextGovPick++;
          this.pickRegistry.set(pid, {
            kind: 'governance_binding',
            canonicalId: sat.canonicalId,
            componentId: sat.componentId,
            binding: sat.binding,
            role: sat.role,
            label: `${sat.componentId} · ${sat.role.replace(/_/g, ' ')}`,
            meta: `${sat.binding.proof_status || sat.binding.status || 'governed'} · rev ${String(sat.binding.revision_sha || '').slice(0, 8)}`,
          });
          return { ...sat, pickId: pid };
        });
        this._uploadInstances(this.govSatelliteInstanced, satRows);
        this._uploadInstances(this.govRingInstanced, govGeom.rings.map((r) => ({ ...r, selected: false, pickId: 0 })));
        this.govArcTubeMesh = this._replaceTubeMesh(
          this.govArcTubeMesh,
          buildSweptBezierTubesMesh([...govGeom.arcs, ...govGeom.tensionBraces], { tubeSegs: 10, radialSegs: 6 }),
        );
      } else {
        this._govIntersection = null;
        this._uploadInstances(this.govSatelliteInstanced, []);
        this._uploadInstances(this.govRingInstanced, []);
        this.govArcTubeMesh = this._replaceTubeMesh(this.govArcTubeMesh, buildSweptBezierTubesMesh([]));
      }
    }

    this.pickDirty = true;
  }

  _replaceTubeMesh(oldHandle, mesh) {
    const gl = this.gl;
    if (!gl) return null;
    if (oldHandle) {
      gl.deleteVertexArray(oldHandle.vao);
      for (const b of oldHandle.buffers) gl.deleteBuffer(b);
    }
    if (!mesh || mesh.indices.length === 0) return null;

    const vao = gl.createVertexArray();
    gl.bindVertexArray(vao);
    const buffers = [];
    const bindAttr = (loc, arr, size) => {
      const buf = gl.createBuffer();
      buffers.push(buf);
      gl.bindBuffer(gl.ARRAY_BUFFER, buf);
      gl.bufferData(gl.ARRAY_BUFFER, arr, gl.STATIC_DRAW);
      gl.enableVertexAttribArray(loc);
      gl.vertexAttribPointer(loc, size, gl.FLOAT, false, 0, 0);
    };
    bindAttr(0, mesh.positions, 3);
    bindAttr(1, mesh.normals, 3);
    bindAttr(2, mesh.colors, 4);
    bindAttr(3, mesh.emissives, 1);
    bindAttr(4, mesh.pickIds, 1);
    bindAttr(5, mesh.strataInfo, 3);
    const idxBuf = gl.createBuffer();
    buffers.push(idxBuf);
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, idxBuf);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, mesh.indices, gl.STATIC_DRAW);
    gl.bindVertexArray(null);
    return { vao, buffers, indexCount: mesh.indices.length, triangleCount: mesh.triangleCount };
  }

  _updateCameraMatrices(dtSec) {
    const damp = this.state.reducedMotion ? 1.0 : (1.0 - Math.exp(-dtSec * 12.0));
    this.cam.yaw += (this.cam.targetYaw - this.cam.yaw) * damp;
    this.cam.pitch += (this.cam.targetPitch - this.cam.pitch) * damp;
    this.cam.distance += (this.cam.targetDistance - this.cam.distance) * damp;
    for (let i = 0; i < 3; i++) {
      this.cam.target[i] += (this.cam.targetFocus[i] - this.cam.target[i]) * damp;
    }
    this.state.explode += (this.state.targetExplode - this.state.explode) * damp;

    const cp = Math.cos(this.cam.pitch), sp = Math.sin(this.cam.pitch);
    const cy = Math.cos(this.cam.yaw), sy = Math.sin(this.cam.yaw);

    const drawerShiftWorld = this.state.drawerOpenOffset > 0
      ? (this.state.drawerOpenOffset / Math.max(400, this.viewport.w)) * this.cam.distance * 0.40
      : 0;
    const rightVec = [cy, 0, -sy];
    const focus = [
      this.cam.target[0] + rightVec[0] * drawerShiftWorld,
      this.cam.target[1],
      this.cam.target[2] + rightVec[2] * drawerShiftWorld,
    ];

    this.eyePos = [
      focus[0] + this.cam.distance * cp * sy,
      focus[1] + this.cam.distance * sp,
      focus[2] + this.cam.distance * cp * cy,
    ];

    const aspect = this._paneAspectOverride || (this.viewport.w / Math.max(1, this.viewport.h));
    const view = mat4LookAt(this.eyePos, focus, [0, 1, 0]);
    let proj;
    if (this.cam.projection === 'orthographic') {
      const halfH = this.cam.distance * 0.42;
      const halfW = halfH * aspect;
      proj = mat4Ortho(-halfW, halfW, -halfH, halfH, 0.1, 120.0);
    } else {
      proj = mat4Perspective((40 * Math.PI) / 180, aspect, 0.1, 120.0);
    }
    this.viewProj = mat4Multiply(proj, view);
    this.invViewProj = mat4Invert(this.viewProj) || mat4Identity();
  }

  _setLitUniforms(prog, glassMode = 0.0, opacityScale = 1.0, material = PBR_MATERIALS.basalt_monolith, shadowReceive = 1.0) {
    const gl = this.gl;
    const isLight = this.state.theme === 'light' ? 1.0 : 0.0;
    const clip = computeClipPlane(this.state.sliceAxis, this.state.slicePos);
    const clipOn = this.state.sliceAxis !== 'off' ? 1.0 : 0.0;
    const mat = material || PBR_MATERIALS.basalt_monolith;

    gl.uniformMatrix4fv(gl.getUniformLocation(prog, 'uViewProj'), false, this.viewProj);
    const lvpLoc = gl.getUniformLocation(prog, 'uLightVP');
    if (lvpLoc) gl.uniformMatrix4fv(lvpLoc, false, this.lightVP);
    gl.uniform1f(gl.getUniformLocation(prog, 'uExplode'), this.state.explode);
    gl.uniform4f(gl.getUniformLocation(prog, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
    gl.uniform1f(gl.getUniformLocation(prog, 'uClipEnabled'), clipOn);
    gl.uniform3f(gl.getUniformLocation(prog, 'uCamPos'), this.eyePos[0], this.eyePos[1], this.eyePos[2]);
    gl.uniform1f(gl.getUniformLocation(prog, 'uXRay'), this.state.xray ? 1.0 : 0.0);
    gl.uniform1f(gl.getUniformLocation(prog, 'uLightTheme'), isLight);
    if (isLight > 0.5) {
      const f = CAMBRIDGE_PALETTE.light.fog;
      gl.uniform3f(gl.getUniformLocation(prog, 'uFogColor'), f[0], f[1], f[2]);
      gl.uniform1f(gl.getUniformLocation(prog, 'uFogDensity'), 0.020);
    } else {
      const f = CAMBRIDGE_PALETTE.dark.fog;
      gl.uniform3f(gl.getUniformLocation(prog, 'uFogColor'), f[0], f[1], f[2]);
      gl.uniform1f(gl.getUniformLocation(prog, 'uFogDensity'), 0.024);
    }
    gl.uniform1f(gl.getUniformLocation(prog, 'uGlassMode'), glassMode);
    gl.uniform1f(gl.getUniformLocation(prog, 'uOpacityScale'), opacityScale);

    const pbrLoc = gl.getUniformLocation(prog, 'uPbrMaterial');
    if (pbrLoc) {
      gl.uniform4f(pbrLoc, mat.metallic ?? 0.08, mat.roughness ?? 0.74, shadowReceive, 0.0);
    }
    const shadowActive = Boolean(this.shadowSize > 0 && this.shadowFbo && this.shadowDepthTex);
    const shEnLoc = gl.getUniformLocation(prog, 'uShadowEnabled');
    if (shEnLoc) gl.uniform1f(shEnLoc, shadowActive ? 1.0 : 0.0);
    const shTexelLoc = gl.getUniformLocation(prog, 'uShadowTexel');
    if (shTexelLoc) {
      const inv = shadowActive ? (1.0 / this.shadowSize) : 0.001;
      gl.uniform2f(shTexelLoc, inv, inv);
    }
    const shMapLoc = gl.getUniformLocation(prog, 'uShadowMap');
    if (shMapLoc) {
      gl.activeTexture(gl.TEXTURE0);
      gl.bindTexture(gl.TEXTURE_2D, shadowActive ? this.shadowDepthTex : this.shadowDummyTex);
      gl.uniform1i(shMapLoc, 0);
    }

    const tLoc = gl.getUniformLocation(prog, 'uTime');
    if (tLoc) gl.uniform1f(tLoc, this._time);
    const rLoc = gl.getUniformLocation(prog, 'uReducedMotion');
    if (rLoc) gl.uniform1f(rLoc, this.state.reducedMotion ? 1.0 : 0.0);
    const apLoc = gl.getUniformLocation(prog, 'uFocalAperture');
    if (apLoc) {
      const ap = this._focalAperture || [0, 0, 0, 0];
      gl.uniform4f(apLoc, ap[0], ap[1], ap[2], this.state.dissectActive ? ap[3] : 0.0);
    }
  }

  _computeLightVP() {
    const isEco = Boolean(this.ecosystemState?.active);
    const isSt = Boolean(this.spacetimeState?.active && this.spacetimeState?.layout);
    let center = [0, -0.25, 0];
    let halfExt = Math.max(5.5, (this.terrainMeshData?.radius || 4.8) * 1.15);
    if (isSt) {
      const lay = this.spacetimeState.layout;
      center = [(lay.axisStart[0] + lay.axisEnd[0]) * 0.5, lay.anchorPos[1] - 0.25, lay.anchorPos[2]];
      halfExt = Math.max(6.2, lay.axisSpan * 0.78);
    } else if (isEco) {
      center = [0, 0, 0];
      halfExt = 7.6;
    }
    const lDir = vec3Norm([0.62, 0.68, 0.42]);
    const dist = halfExt * 2.2;
    const lightEye = [
      center[0] + lDir[0] * dist,
      center[1] + lDir[1] * dist,
      center[2] + lDir[2] * dist,
    ];
    const lightView = mat4LookAt(lightEye, center, [0, 1, 0]);
    const lightProj = mat4Ortho(-halfExt, halfExt, -halfExt, halfExt, 0.5, dist * 2.6);
    this.lightVP = mat4Multiply(lightProj, lightView);
  }

  _renderShadowPass() {
    if (!this.shadowFbo || !this.shadowDepthTex || this.shadowSize <= 0) return;
    const gl = this.gl;
    const isEco = Boolean(this.ecosystemState?.active);
    const isSt = Boolean(this.spacetimeState?.active && this.spacetimeState?.layout);

    gl.bindFramebuffer(gl.FRAMEBUFFER, this.shadowFbo);
    gl.viewport(0, 0, this.shadowSize, this.shadowSize);
    gl.disable(gl.BLEND);
    gl.enable(gl.DEPTH_TEST);
    gl.depthMask(true);
    gl.depthFunc(gl.LEQUAL);
    gl.clearDepth(1.0);
    gl.clear(gl.DEPTH_BUFFER_BIT);
    gl.enable(gl.POLYGON_OFFSET_FILL);
    gl.polygonOffset(2.2, 4.0);
    gl.disable(gl.CULL_FACE);


    const pInst = this.programs.shadowInst;
    gl.useProgram(pInst);
    gl.uniformMatrix4fv(gl.getUniformLocation(pInst, 'uLightVP'), false, this.lightVP);
    gl.uniform1f(gl.getUniformLocation(pInst, 'uExplode'), (isEco || isSt) ? 0.0 : this.state.explode);
    gl.uniform1f(gl.getUniformLocation(pInst, 'uTime'), this._time);
    gl.uniform1f(gl.getUniformLocation(pInst, 'uReducedMotion'), (isEco || isSt || this.state.reducedMotion) ? 1.0 : 0.0);

    const drawInstShadow = (h) => {
      if (!h || h.instanceCount === 0) return;
      gl.bindVertexArray(h.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, h.indexCount, gl.UNSIGNED_SHORT, 0, h.instanceCount);
    };

    if (isEco) {
      drawInstShadow(this.ecoCoreInstanced);
      drawInstShadow(this.ecoRingInstanced);
    } else if (isSt) {
      drawInstShadow(this.spacetimeSliceInstanced);
      drawInstShadow(this.spacetimeCapInstanced);
      drawInstShadow(this.spacetimeDepInstanced);
    } else {
      for (const type of POLYHEDRON_TYPES) drawInstShadow(this.instancedMeshes[type]);
      drawInstShadow(this.plinthInstanced);
      drawInstShadow(this.reasoningCollarInstanced);
      drawInstShadow(this.reasoningBeaconInstanced);
      drawInstShadow(this.laminaInstanced);
      drawInstShadow(this.crownInstanced);
      drawInstShadow(this.astrolabeSpindleInstanced);
      drawInstShadow(this.gimbalRingAInstanced);
      drawInstShadow(this.gimbalRingBInstanced);
      drawInstShadow(this.commandRingAInstanced);
      drawInstShadow(this.commandRingBInstanced);
      drawInstShadow(this.commandSpindleInstanced);
      drawInstShadow(this.proofSealInstanced);
      drawInstShadow(this.proofFracturedCollarInstanced);
      drawInstShadow(this.stagingApronInstanced);
      drawInstShadow(this.govSatelliteInstanced);
    }


    const pTube = this.programs.shadowTube;
    gl.useProgram(pTube);
    gl.uniformMatrix4fv(gl.getUniformLocation(pTube, 'uLightVP'), false, this.lightVP);
    gl.uniform1f(gl.getUniformLocation(pTube, 'uExplode'), (isEco || isSt) ? 0.0 : this.state.explode);
    const drawTubeShadow = (tm) => {
      if (!tm || tm.indexCount === 0) return;
      gl.bindVertexArray(tm.vao);
      gl.drawElements(gl.TRIANGLES, tm.indexCount, gl.UNSIGNED_INT, 0);
    };

    if (isEco) {
      drawTubeShadow(this.ecoEdgeTubeMesh);
    } else if (isSt) {
      drawTubeShadow(this.spacetimeEnvelopeTubeMesh);
      drawTubeShadow(this.spacetimeObservedDepTubeMesh);
    } else {
      drawTubeShadow(this.macroTubeMesh);
      drawTubeShadow(this.unifiedTrajectoryTubeMesh);
      drawTubeShadow(this.unifiedBlockerTubeMesh);
      drawTubeShadow(this.dualFilamentTubeMesh);
      drawTubeShadow(this.blockerBraceTubeMesh);
    }


    if (!isEco && !isSt && this.terrainHandle && this.terrainHandle.indexCount > 0) {
      gl.enable(gl.CULL_FACE);
      gl.cullFace(gl.FRONT);
      const pTerr = this.programs.shadowTerrain;
      gl.useProgram(pTerr);
      gl.uniformMatrix4fv(gl.getUniformLocation(pTerr, 'uLightVP'), false, this.lightVP);
      gl.bindVertexArray(this.terrainHandle.vao);
      gl.drawElements(gl.TRIANGLES, this.terrainHandle.indexCount, gl.UNSIGNED_SHORT, 0);
      gl.cullFace(gl.BACK);
      gl.disable(gl.CULL_FACE);
    }

    gl.disable(gl.POLYGON_OFFSET_FILL);
    gl.bindVertexArray(null);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
  }

  _drawTerrain(handle, meshData, { isGovernance = false, focusPos = null } = {}) {
    if (!handle || !meshData || handle.indexCount === 0) return { dc: 0, tris: 0 };
    const gl = this.gl;
    const prog = this.programs.terrainLit;
    const isLight = this.state.theme === 'light';
    const pal = isLight ? CAMBRIDGE_PALETTE.light : CAMBRIDGE_PALETTE.dark;
    const clip = computeClipPlane(this.state.sliceAxis, this.state.slicePos);
    const clipOn = this.state.sliceAxis !== 'off' ? 1.0 : 0.0;
    const shadowActive = Boolean(this.shadowSize > 0 && this.shadowFbo && this.shadowDepthTex);

    gl.useProgram(prog);
    gl.depthMask(true);
    gl.enable(gl.CULL_FACE);
    gl.cullFace(gl.BACK);
    gl.uniformMatrix4fv(gl.getUniformLocation(prog, 'uViewProj'), false, this.viewProj);
    gl.uniformMatrix4fv(gl.getUniformLocation(prog, 'uLightVP'), false, this.lightVP);
    gl.uniform4f(gl.getUniformLocation(prog, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
    gl.uniform1f(gl.getUniformLocation(prog, 'uClipEnabled'), clipOn);
    gl.uniform3f(gl.getUniformLocation(prog, 'uCamPos'), this.eyePos[0], this.eyePos[1], this.eyePos[2]);
    gl.uniform1f(gl.getUniformLocation(prog, 'uLightTheme'), isLight ? 1.0 : 0.0);
    gl.uniform3f(gl.getUniformLocation(prog, 'uFogColor'), pal.fog[0], pal.fog[1], pal.fog[2]);
    gl.uniform1f(gl.getUniformLocation(prog, 'uFogDensity'), isLight ? 0.018 : 0.022);
    gl.uniform3f(gl.getUniformLocation(prog, 'uTerrainLow'), pal.terrainLow[0], pal.terrainLow[1], pal.terrainLow[2]);
    gl.uniform3f(gl.getUniformLocation(prog, 'uTerrainHigh'), pal.terrainHigh[0], pal.terrainHigh[1], pal.terrainHigh[2]);
    gl.uniform1f(gl.getUniformLocation(prog, 'uMaxElevation'), Math.max(0.35, meshData.maxElevation || 1.2));
    gl.uniform1f(gl.getUniformLocation(prog, 'uDatumRadius'), meshData.radius || 5.0);
    gl.uniform1f(gl.getUniformLocation(prog, 'uIncompleteCoverage'), meshData.coverageIncomplete ? 1.0 : 0.0);
    gl.uniform1f(gl.getUniformLocation(prog, 'uShadowEnabled'), shadowActive ? 1.0 : 0.0);
    const inv = shadowActive ? (1.0 / this.shadowSize) : 0.001;
    gl.uniform2f(gl.getUniformLocation(prog, 'uShadowTexel'), inv, inv);
    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, shadowActive ? this.shadowDepthTex : this.shadowDummyTex);
    gl.uniform1i(gl.getUniformLocation(prog, 'uShadowMap'), 0);
    if (focusPos) {
      gl.uniform4f(gl.getUniformLocation(prog, 'uFocusSpot'), focusPos[0], focusPos[1], focusPos[2], 1.0);
    } else {
      gl.uniform4f(gl.getUniformLocation(prog, 'uFocusSpot'), 0, 0, 0, 0);
    }
    gl.uniform1f(gl.getUniformLocation(prog, 'uGovernanceTint'), isGovernance ? 1.0 : 0.0);
    const amIdx = isGovernance
      ? 0.0
      : (meshData.analyticalField === 'brandes_bottleneck'
        ? 1.0
        : (meshData.analyticalField === 'martin_instability'
          ? 2.0
          : (meshData.analyticalField === 'four_reality'
            ? 3.0
            : (meshData.analyticalField === 'structural_sensitivity' ? 4.0 : 0.0))));
    gl.uniform1f(gl.getUniformLocation(prog, 'uAnalyticalMode'), amIdx);
    const wOn = !isGovernance && Boolean(this.frontierState?.wendlandEnabled && this.frontierState?.wendlandField?.count > 0);
    const wEnLoc = gl.getUniformLocation(prog, 'uWendlandEnabled');
    if (wEnLoc) gl.uniform1f(wEnLoc, wOn ? 1.0 : 0.0);
    const wSigLoc = gl.getUniformLocation(prog, 'uWendlandSigma');
    if (wSigLoc) gl.uniform1f(wSigLoc, this.frontierState?.wendlandSigma || WENDLAND_DEFAULT_SIGMA);
    const wCntLoc = gl.getUniformLocation(prog, 'uWendlandCount');
    if (wCntLoc) gl.uniform1i(wCntLoc, wOn ? (this.frontierState.wendlandField.count || 0) : 0);
    const wKerLoc = gl.getUniformLocation(prog, 'uWendlandKernels[0]');
    if (wKerLoc && this.frontierState?.wendlandField?.packed) {
      gl.uniform4fv(wKerLoc, this.frontierState.wendlandField.packed);
    }

    gl.bindVertexArray(handle.vao);
    gl.drawElements(gl.TRIANGLES, handle.indexCount, gl.UNSIGNED_SHORT, 0);
    return { dc: 1, tris: handle.triangleCount };
  }

  _applyMorphInstances(morphFrame) {
    if (!morphFrame || !this._baseEntityDescriptors) return;
    const buckets = {};
    for (const type of POLYHEDRON_TYPES) buckets[type] = [];
    const laminaRows = [];
    const crownRows = [];

    for (const d of this._baseEntityDescriptors) {
      const m = morphFrame.nodes.get(d.canonicalId);
      const pos = m ? m.pos : d.pos;
      const sf = m ? m.scaleFactor : 1.0;
      const af = m ? m.alphaFactor : 1.0;
      const col = [...d.color];
      let emis = d.emissive;
      col[3] *= af;
      if (m && m.morphState === 'added' && m.shimmer > 0.01) {

        col[0] = col[0] * (1 - m.shimmer) + 0.204 * m.shimmer;
        col[1] = col[1] * (1 - m.shimmer) + 0.855 * m.shimmer;
        col[2] = col[2] * (1 - m.shimmer) + 0.620 * m.shimmer;
        emis += m.shimmer * 0.42;
      } else if (m && m.morphState === 'modified' && m.shimmer > 0.01) {

        col[0] = col[0] * (1 - m.shimmer * 0.6) + 0.905 * (m.shimmer * 0.6);
        col[1] = col[1] * (1 - m.shimmer * 0.6) + 0.690 * (m.shimmer * 0.6);
        col[2] = col[2] * (1 - m.shimmer * 0.6) + 0.280 * (m.shimmer * 0.6);
        emis += m.shimmer * 0.34;
      }

      const sx = d.scaleVec[0] * sf;
      const sy = d.scaleVec[1] * sf;
      const sz = d.scaleVec[2] * sf;

      if (d.laminaCount >= 2) {
        const stackTotalH = sy * 1.46;
        const plateH = (stackTotalH / d.laminaCount) * 0.58;
        for (let li = 0; li < d.laminaCount; li++) {
          const frac = (li / (d.laminaCount - 1)) - 0.5;
          const taper = 1.04 - Math.abs(frac) * 0.12;
          laminaRows.push({
            pos: [pos[0], pos[1] + frac * stackTotalH, pos[2]],
            scale: [sx * taper, Math.max(0.014, plateH), sz * taper],
            rotY: d.rotY + li * 0.08,
            color: col,
            emissive: emis,
            stratumIndex: d.stratumIndex,
            selected: d.selected,
            pickId: d.pickId,
          });
        }
      } else {
        buckets[d.polyhedron].push({
          pos,
          scale: [sx, sy, sz],
          rotY: d.rotY,
          color: col,
          emissive: emis,
          stratumIndex: d.stratumIndex,
          selected: d.selected,
          pickId: d.pickId,
        });
      }

      if (d.ifaceCount > 0) {
        const crownR = sx * Math.min(1.24, 0.98 + d.ifaceCount * 0.04);
        crownRows.push({
          pos: [pos[0], pos[1] + sy * (d.laminaCount >= 2 ? 0.88 : 1.06), pos[2]],
          scale: [crownR, sx * 0.34, crownR],
          rotY: d.rotY,
          color: [0.80, 0.89, 0.98, col[3] * 0.88],
          emissive: 0.28 + (m?.shimmer || 0) * 0.25,
          stratumIndex: d.stratumIndex,
          selected: d.selected,
          pickId: d.pickId,
        });
      }
    }


    for (const g of morphFrame.ghosts || []) {
      const r = g.rec;
      const gs = r.scale * g.scaleFactor;
      buckets[r.polyhedron].push({
        pos: g.pos,
        scale: [gs, gs, gs],
        rotY: r.rotY,
        color: [0.82, 0.38, 0.48, g.alphaFactor * 0.62],
        emissive: 0.16,
        stratumIndex: r.stratumIndex,
        selected: false,
        pickId: 0,
      });
    }

    for (const type of POLYHEDRON_TYPES) {
      this._uploadInstances(this.instancedMeshes[type], buckets[type]);
    }
    this._uploadInstances(this.laminaInstanced, laminaRows);
    this._uploadInstances(this.crownInstanced, crownRows);
  }

  setSpacetimeTrajectory(trajectory, opts = {}) {
    if (!trajectory || !Array.isArray(trajectory.slices)) {
      this.clearSpacetimeTrajectory({ restoreCamera: false });
      return null;
    }
    let anchorPos = opts.anchorPos || null;
    if (!anchorPos && opts.canonicalId && this.layoutPlaced.has(opts.canonicalId)) {
      const rec = this.layoutPlaced.get(opts.canonicalId);
      anchorPos = [...rec.pos];
    }
    if (!anchorPos && opts.componentId) {
      for (const rec of this.layoutList) {
        if (rec.entity?.key?.id === opts.componentId || rec.entity?.provenance?.source_location === opts.componentId) {
          anchorPos = [...rec.pos];
          break;
        }
      }
    }
    if (!anchorPos) anchorPos = [0, 0, 0];

    const savedCamera = this.spacetimeState?.savedCamera || {
      yaw: this.cam.targetYaw,
      pitch: this.cam.targetPitch,
      distance: this.cam.targetDistance,
      targetFocus: [...this.cam.targetFocus],
    };

    const selectedIndex = Number.isInteger(opts.selectedIndex)
      ? Math.max(0, Math.min(trajectory.slices.length - 1, opts.selectedIndex))
      : Math.max(0, trajectory.slices.length - 1);

    this.spacetimeState = {
      active: true,
      domain: 'codebase',
      componentId: trajectory.component_id || opts.componentId || '',
      canonicalId: opts.canonicalId || null,
      anchorPos,
      trajectory,
      scaleMode: opts.scaleMode === 'calendar' ? 'calendar' : 'ordinal',
      selectedIndex,
      pinAIndex: Number.isInteger(opts.pinAIndex) ? opts.pinAIndex : -1,
      pinBIndex: Number.isInteger(opts.pinBIndex) ? opts.pinBIndex : -1,
      savedCamera,
      layout: null,
    };
    this._rebuildSpacetimeGeometry();

    if (opts.frameCamera !== false && this.spacetimeState.layout) {
      const lay = this.spacetimeState.layout;
      const midX = (lay.axisStart[0] + lay.axisEnd[0]) * 0.5;


      this.cam.targetFocus = [midX + lay.axisSpan * 0.18, anchorPos[1] + 0.06, anchorPos[2]];
      this.cam.targetYaw = 0.20;
      this.cam.targetPitch = 0.22;
      this.cam.targetDistance = Math.max(7.2, lay.axisSpan * 1.38);
    }
    this.pickDirty = true;
    return this.spacetimeState.layout;
  }

  setGovernanceSpacetimeTrajectory(trajectory, opts = {}) {
    if (!trajectory || !Array.isArray(trajectory.milestones)) {
      this.clearSpacetimeTrajectory({ restoreCamera: false });
      return null;
    }
    let anchorPos = opts.anchorPos || null;
    if (!anchorPos && opts.canonicalId && this.layoutPlaced.has(opts.canonicalId)) {
      anchorPos = [...this.layoutPlaced.get(opts.canonicalId).pos];
    }
    if (!anchorPos && opts.canonicalId && this._dualComposition?.govNodeMap?.has(opts.canonicalId)) {
      anchorPos = [...this._dualComposition.govNodeMap.get(opts.canonicalId).pos];
    }
    if (!anchorPos) anchorPos = [0, 0.2, 0];

    const savedCamera = this.spacetimeState?.savedCamera || {
      yaw: this.cam.targetYaw,
      pitch: this.cam.targetPitch,
      distance: this.cam.targetDistance,
      targetFocus: [...this.cam.targetFocus],
    };

    const selectedIndex = Number.isInteger(opts.selectedIndex)
      ? Math.max(0, Math.min(trajectory.milestones.length - 1, opts.selectedIndex))
      : Math.max(0, trajectory.milestones.length - 1);

    this.spacetimeState = {
      active: true,
      domain: 'governance',
      componentId: trajectory.subject_label || trajectory.subject_canonical_id || '',
      canonicalId: trajectory.subject_canonical_id || opts.canonicalId || null,
      anchorPos,
      trajectory,
      scaleMode: opts.scaleMode === 'event_time' ? 'event_time' : 'stream_seq',
      selectedIndex,
      pinAIndex: -1,
      pinBIndex: -1,
      savedCamera,
      layout: null,
    };
    this._rebuildSpacetimeGeometry();

    if (opts.frameCamera !== false && this.spacetimeState.layout) {
      const lay = this.spacetimeState.layout;
      const midX = (lay.axisStart[0] + lay.axisEnd[0]) * 0.5;
      this.cam.targetFocus = [midX + lay.axisSpan * 0.16, anchorPos[1] - 0.26, anchorPos[2]];
      this.cam.targetYaw = 0.18;
      this.cam.targetPitch = 0.22;
      this.cam.targetDistance = Math.max(9.8, lay.axisSpan * 1.48);
    }
    this.pickDirty = true;
    return this.spacetimeState.layout;
  }

  updateSpacetimeSelection({ selectedIndex, pinAIndex, pinBIndex, scaleMode } = {}) {
    if (!this.spacetimeState?.active) return null;
    if (this.spacetimeState.domain === 'governance') {
      if (scaleMode === 'stream_seq' || scaleMode === 'event_time') {
        this.spacetimeState.scaleMode = scaleMode;
      }
      if (Number.isInteger(selectedIndex)) {
        const maxI = Math.max(0, (this.spacetimeState.trajectory?.milestones?.length || 1) - 1);
        this.spacetimeState.selectedIndex = Math.max(0, Math.min(maxI, selectedIndex));
      }
      this._rebuildSpacetimeGeometry();
      this.pickDirty = true;
      return this.spacetimeState.layout;
    }
    if (scaleMode === 'ordinal' || scaleMode === 'calendar') {
      this.spacetimeState.scaleMode = scaleMode;
    }
    if (Number.isInteger(selectedIndex)) {
      const maxI = Math.max(0, (this.spacetimeState.trajectory?.slices?.length || 1) - 1);
      this.spacetimeState.selectedIndex = Math.max(0, Math.min(maxI, selectedIndex));
    }
    if (pinAIndex !== undefined) {
      this.spacetimeState.pinAIndex = Number.isInteger(pinAIndex) ? pinAIndex : -1;
    }
    if (pinBIndex !== undefined) {
      this.spacetimeState.pinBIndex = Number.isInteger(pinBIndex) ? pinBIndex : -1;
    }
    this._rebuildSpacetimeGeometry();
    this.pickDirty = true;
    return this.spacetimeState.layout;
  }

  clearSpacetimeTrajectory({ restoreCamera = true } = {}) {
    const saved = this.spacetimeState?.savedCamera || null;
    this.spacetimeState = null;
    if (this.supported && this.gl) {
      this._uploadInstances(this.spacetimeSliceInstanced, []);
      this._uploadInstances(this.spacetimeCapInstanced, []);
      this._uploadInstances(this.spacetimeDepInstanced, []);
      this.spacetimeEnvelopeTubeMesh = this._replaceTubeMesh(this.spacetimeEnvelopeTubeMesh, buildSweptBezierTubesMesh([]));
      this.spacetimeObservedDepTubeMesh = this._replaceTubeMesh(this.spacetimeObservedDepTubeMesh, buildSweptBezierTubesMesh([]));
      this.spacetimePotentialDepTubeMesh = this._replaceTubeMesh(this.spacetimePotentialDepTubeMesh, buildSweptBezierTubesMesh([]));
    }
    if (restoreCamera && saved) {
      this.cam.targetYaw = saved.yaw;
      this.cam.targetPitch = saved.pitch;
      this.cam.targetDistance = saved.distance;
      this.cam.targetFocus = [...saved.targetFocus];
    }
    this.pickDirty = true;
  }

  _rebuildGovernanceSpacetimeGeometry() {
    const st = this.spacetimeState;
    const layout = buildGovernanceSpacetimeLayout(st.anchorPos, st.trajectory, {
      scaleMode: st.scaleMode,
      selectedIndex: st.selectedIndex,
    });
    st.layout = layout;
    if (!this.supported || !this.gl) return;

    const isLight = this.state.theme === 'light';
    const pal = isLight ? CAMBRIDGE_PALETTE.light : CAMBRIDGE_PALETTE.dark;
    const sliceRows = [];
    const capRows = [];
    const depRows = [];
    const envelopeEdges = [];
    const codeAnchorEdges = [];
    const gapEdges = [];

    let nextStPickId = 400000;
    for (const key of Array.from(this.pickRegistry.keys())) {
      if (key >= 400000) this.pickRegistry.delete(key);
    }


    const railY = layout.anchorPos[1] - 0.86;
    const railStart = [layout.axisStart[0] - 0.35, railY, layout.anchorPos[2]];
    const railEnd = [layout.axisEnd[0] + 0.35, railY, layout.anchorPos[2]];
    envelopeEdges.push({
      from: railStart,
      to: railEnd,
      c1: [railStart[0] + (railEnd[0] - railStart[0]) * 0.33, railY, railStart[2]],
      c2: [railStart[0] + (railEnd[0] - railStart[0]) * 0.67, railY, railStart[2]],
      radius: 0.018,
      color: [pal.brass[0], pal.brass[1], pal.brass[2], 0.84],
      emissive: 0.32,
      pickId: 0,
      fromStratum: 1.5,
      toStratum: 1.5,
      style: 'solid',
      addArrow: true,
      taperDirection: false,
    });


    for (const item of layout.milestones) {
      const pickId = nextStPickId++;
      this.pickRegistry.set(pickId, {
        kind: 'gov_spacetime_milestone',
        milestoneIndex: item.index,
        milestone: item.milestone,
        subjectCanonicalId: layout.subjectCanonicalId,
        label: item.grammar.label,
        meta: item.milestone.summary || item.milestone.stage,
      });

      const rgb = item.grammar.rgb;
      sliceRows.push({
        pos: item.pos,
        scale: [item.thickness, item.radius, item.radius],
        rotY: 0,
        color: [rgb[0], rgb[1], rgb[2], item.selected ? 0.98 : 0.88],
        emissive: item.selected ? Math.min(0.86, item.grammar.emissive + 0.28) : item.grammar.emissive,
        stratumIndex: 1.5,
        selected: item.selected,
        pickId,
      });

      if (item.selected) {
        sliceRows.push({
          pos: item.pos,
          scale: [item.thickness * 0.45, item.radius * 1.18, item.radius * 1.18],
          rotY: 0,
          color: [pal.brass[0], pal.brass[1], pal.brass[2], 0.44],
          emissive: 0.65,
          stratumIndex: 1.5,
          selected: true,
          pickId,
        });
      }

      if (item.isGap || item.milestone.stage === 'proof_stale_or_failed') {
        capRows.push({
          pos: [item.pos[0], item.pos[1] + item.radius * 0.56, item.pos[2]],
          scale: [0.06, item.radius * 0.58, item.radius * 0.58],
          rotY: 0,
          color: [pal.vermilion[0], pal.vermilion[1], pal.vermilion[2], 0.88],
          emissive: 0.44,
          stratumIndex: 1.5,
          selected: item.selected,
          pickId,
        });
      }


      const tickTop = [item.pos[0], item.pos[1] - item.radius * 0.94, item.pos[2]];
      const tickBot = [item.pos[0], railY, item.pos[2]];
      envelopeEdges.push({
        from: tickBot,
        to: tickTop,
        radius: item.selected ? 0.014 : 0.009,
        color: [rgb[0], rgb[1], rgb[2], item.selected ? 0.88 : 0.50],
        emissive: item.selected ? 0.42 : 0.16,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: item.isGap ? 'segmented' : 'solid',
        addArrow: false,
        taperDirection: false,
      });
    }


    for (const seg of layout.continuousSegments) {
      envelopeEdges.push({
        from: seg.from,
        to: seg.to,
        radius: 0.015,
        color: [pal.brass[0], pal.brass[1], pal.brass[2], 0.78],
        emissive: 0.28,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'solid',
        addArrow: true,
        taperDirection: false,
      });
    }


    for (const gb of layout.gapBreaks) {
      gapEdges.push({
        from: gb.from,
        to: gb.to,
        radius: 0.009,
        color: [pal.vermilion[0], pal.vermilion[1], pal.vermilion[2], 0.64],
        emissive: 0.22,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'segmented',
        addArrow: false,
        taperDirection: false,
      });
    }


    for (const ca of layout.codeAnchors) {
      const caPickId = nextStPickId++;
      this.pickRegistry.set(caPickId, {
        kind: 'gov_spacetime_code_anchor',
        intersection: ca.intersection,
        componentId: ca.intersection.component_id,
        candidateSha: ca.intersection.candidate_sha || '',
        label: `Inspect ${ca.intersection.component_id}`,
        meta: `${ca.intersection.relation_kind} · ${ca.intersection.applicability}`,
      });
      const isVer = ca.intersection.applicability === 'current_verified';
      const filCol = isVer ? pal.sage : pal.brass;
      depRows.push({
        pos: ca.pos,
        scale: [0.16, 0.20, 0.16],
        rotY: 0.4,
        color: [pal.limestone[0], pal.limestone[1], pal.limestone[2], 0.96],
        emissive: 0.34,
        stratumIndex: 1.5,
        selected: false,
        pickId: caPickId,
      });
      codeAnchorEdges.push({
        from: ca.pos,
        to: [ca.pos[0], railY, ca.pos[2]],
        radius: 0.014,
        color: [filCol[0], filCol[1], filCol[2], 0.88],
        emissive: 0.38,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'solid',
        addArrow: false,
        taperDirection: false,
      });
    }

    this._uploadInstances(this.spacetimeSliceInstanced, sliceRows);
    this._uploadInstances(this.spacetimeCapInstanced, capRows);
    this._uploadInstances(this.spacetimeDepInstanced, depRows);
    this.spacetimeEnvelopeTubeMesh = this._replaceTubeMesh(
      this.spacetimeEnvelopeTubeMesh,
      buildSweptBezierTubesMesh(envelopeEdges, { tubeSegs: 12, radialSegs: 6 }),
    );
    this.spacetimeObservedDepTubeMesh = this._replaceTubeMesh(
      this.spacetimeObservedDepTubeMesh,
      buildSweptBezierTubesMesh(codeAnchorEdges, { tubeSegs: 10, radialSegs: 6 }),
    );
    this.spacetimePotentialDepTubeMesh = this._replaceTubeMesh(
      this.spacetimePotentialDepTubeMesh,
      buildSweptBezierTubesMesh(gapEdges, { tubeSegs: 10, radialSegs: 5 }),
    );
  }

  _rebuildSpacetimeGeometry() {
    if (!this.spacetimeState?.active) return;
    if (this.spacetimeState.domain === 'governance') {
      this._rebuildGovernanceSpacetimeGeometry();
      return;
    }
    const st = this.spacetimeState;
    const layout = buildSpacetimeTomographyLayout(st.anchorPos, st.trajectory, {
      scaleMode: st.scaleMode,
      selectedIndex: st.selectedIndex,
      pinAIndex: st.pinAIndex,
      pinBIndex: st.pinBIndex,
    });
    st.layout = layout;
    if (!this.supported || !this.gl) return;

    const isLight = this.state.theme === 'light';
    const sliceRows = [];
    const capRows = [];
    const depRows = [];
    const envelopeEdges = [];
    const observedEdges = [];
    const potentialEdges = [];



    let nextStPickId = 400000;
    for (const key of Array.from(this.pickRegistry.keys())) {
      if (key >= 400000) this.pickRegistry.delete(key);
    }


    const railY = layout.anchorPos[1] - 0.92;
    const railStart = [layout.axisStart[0] - 0.35, railY, layout.anchorPos[2]];
    const railEnd = [layout.axisEnd[0] + 0.35, railY, layout.anchorPos[2]];
    const railCol = isLight ? [0.22, 0.34, 0.48, 0.72] : [0.46, 0.72, 0.94, 0.68];
    envelopeEdges.push({
      from: railStart,
      to: railEnd,
      c1: [railStart[0] + (railEnd[0] - railStart[0]) * 0.33, railY, railStart[2]],
      c2: [railStart[0] + (railEnd[0] - railStart[0]) * 0.67, railY, railStart[2]],
      radius: 0.016,
      color: railCol,
      emissive: 0.24,
      pickId: 0,
      fromStratum: 1.5,
      toStratum: 1.5,
      style: 'solid',
      addArrow: true,
      taperDirection: false,
    });


    for (const item of layout.slices) {
      const pickId = nextStPickId++;
      this.pickRegistry.set(pickId, {
        kind: 'spacetime_slice',
        sliceIndex: item.index,
        commitSha: item.slice.commit_sha,
        slice: item.slice,
        componentId: layout.componentId,
      });

      const rgb = item.grammar.rgb;
      const isHighlight = item.selected || item.isPinA || item.isPinB;
      const alpha = item.slice.event_kind === 'unchanged_checkpoint' ? 0.78 : (isHighlight ? 0.96 : 0.86);
      sliceRows.push({
        pos: item.pos,
        scale: [item.thickness, item.radius, item.radius],
        rotY: 0,
        color: [rgb[0], rgb[1], rgb[2], alpha],
        emissive: isHighlight ? Math.min(0.88, item.grammar.emissive + 0.28) : item.grammar.emissive,
        stratumIndex: 1.5,
        selected: isHighlight,
        pickId,
      });


      const tickTop = [item.pos[0], item.pos[1] - item.radius * 0.94, item.pos[2]];
      const tickBot = [item.pos[0], railY, item.pos[2]];
      envelopeEdges.push({
        from: tickBot,
        to: tickTop,
        c1: [tickBot[0], tickBot[1] + (tickTop[1] - tickBot[1]) * 0.33, tickBot[2]],
        c2: [tickBot[0], tickBot[1] + (tickTop[1] - tickBot[1]) * 0.67, tickBot[2]],
        radius: isHighlight ? 0.014 : 0.009,
        color: [rgb[0], rgb[1], rgb[2], isHighlight ? 0.85 : 0.44],
        emissive: isHighlight ? 0.42 : 0.14,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'solid',
        addArrow: false,
        taperDirection: false,
      });


      if (item.selected || item.isPinA || item.isPinB) {
        const ringCol = item.isPinA
          ? [0.133, 0.827, 0.933, 0.52]
          : (item.isPinB ? [0.961, 0.620, 0.043, 0.52] : [0.85, 0.95, 1.0, 0.34]);
        sliceRows.push({
          pos: item.pos,
          scale: [item.thickness * 0.42, item.radius * 1.15, item.radius * 1.15],
          rotY: 0,
          color: ringCol,
          emissive: 0.72,
          stratumIndex: 1.5,
          selected: true,
          pickId,
        });
      }


      if (item.slice.event_kind === 'exact_git_rename') {
        sliceRows.push({
          pos: [item.pos[0] - item.thickness * 0.9, item.pos[1], item.pos[2]],
          scale: [0.028, item.radius * 1.12, item.radius * 1.12],
          rotY: 0,
          color: [0.133, 0.827, 0.933, 0.78],
          emissive: 0.58,
          stratumIndex: 1.5,
          selected: false,
          pickId,
        });
      }


      for (const on of item.observedNodes) {
        const depPickId = nextStPickId++;
        this.pickRegistry.set(depPickId, {
          kind: 'spacetime_dependent',
          sliceIndex: item.index,
          witnessed: true,
          dependent: on.dependent,
        });
        depRows.push({
          pos: on.pos,
          scale: [0.095, 0.095, 0.095],
          rotY: 0.4,
          color: [0.96, 0.76, 0.24, 0.96],
          emissive: 0.64,
          stratumIndex: 1.5,
          selected: item.selected,
          pickId: depPickId,
        });
        const rimPos = [item.pos[0], item.pos[1] + item.radius * 0.78, item.pos[2] + 0.08];
        observedEdges.push({
          from: rimPos,
          to: on.pos,
          radius: item.selected ? 0.017 : 0.012,
          color: [0.98, 0.78, 0.28, item.selected ? 0.92 : 0.62],
          emissive: 0.56,
          pickId: depPickId,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'solid',
          addArrow: true,
          taperDirection: true,
        });
      }


      for (const pn of item.potentialNodes) {
        const depPickId = nextStPickId++;
        this.pickRegistry.set(depPickId, {
          kind: 'spacetime_dependent',
          sliceIndex: item.index,
          witnessed: false,
          dependent: pn.dependent,
        });
        depRows.push({
          pos: pn.pos,
          scale: [0.072, 0.072, 0.072],
          rotY: 0.1,
          color: isLight ? [0.44, 0.50, 0.60, 0.72] : [0.64, 0.72, 0.84, 0.68],
          emissive: 0.14,
          stratumIndex: 1.5,
          selected: false,
          pickId: depPickId,
        });
        const rimPos = [item.pos[0], item.pos[1] - item.radius * 0.78, item.pos[2] - 0.08];
        potentialEdges.push({
          from: rimPos,
          to: pn.pos,
          radius: 0.009,
          color: isLight ? [0.46, 0.53, 0.64, 0.52] : [0.64, 0.74, 0.86, 0.48],
          emissive: 0.10,
          pickId: depPickId,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'segmented',
          addArrow: false,
          taperDirection: false,
        });
      }
    }



    const ribCount = 6;
    for (const seg of layout.segments) {
      if (seg.hasSweptEnvelope) {
        const ribCol = seg.isUnchangedBeam
          ? (isLight ? [0.42, 0.52, 0.64, 0.34] : [0.56, 0.68, 0.82, 0.32])
          : (seg.isRenameBridge
            ? [0.18, 0.82, 0.94, 0.48]
            : (isLight ? [0.28, 0.52, 0.74, 0.36] : [0.46, 0.76, 0.94, 0.34]));
        const ribRadius = seg.isUnchangedBeam ? 0.011 : 0.013;
        const dx = seg.toPos[0] - seg.fromPos[0];
        for (let r = 0; r < ribCount; r++) {
          const ang = (r / ribCount) * Math.PI * 2 + Math.PI / ribCount;
          const cy = Math.cos(ang), cz = Math.sin(ang);
          const p0 = [seg.fromPos[0], seg.fromPos[1] + cy * seg.fromRadius * 0.92, seg.fromPos[2] + cz * seg.fromRadius * 0.92];
          const p1 = [seg.toPos[0], seg.toPos[1] + cy * seg.toRadius * 0.92, seg.toPos[2] + cz * seg.toRadius * 0.92];
          const c1 = [p0[0] + dx * 0.35, p0[1], p0[2]];
          const c2 = [p1[0] - dx * 0.35, p1[1], p1[2]];
          envelopeEdges.push({
            from: p0,
            to: p1,
            c1,
            c2,
            radius: ribRadius,
            color: ribCol,
            emissive: seg.isRenameBridge ? 0.32 : (seg.isUnchangedBeam ? 0.12 : 0.22),
            pickId: 0,
            fromStratum: 1.5,
            toStratum: 1.5,
            style: 'solid',
            addArrow: false,
            taperDirection: false,
          });
        }
      } else {


        const gapCol = [0.984, 0.443, 0.522, 0.92];
        const leftCapX = seg.fromPos[0] + Math.min(0.24, (seg.toPos[0] - seg.fromPos[0]) * 0.24);
        const rightCapX = seg.toPos[0] - Math.min(0.24, (seg.toPos[0] - seg.fromPos[0]) * 0.24);
        capRows.push({
          pos: [leftCapX, seg.fromPos[1], seg.fromPos[2]],
          scale: [0.055, seg.fromRadius * 0.98, seg.fromRadius * 0.98],
          rotY: 0,
          color: gapCol,
          emissive: 0.62,
          stratumIndex: 1.5,
          selected: true,
          pickId: 0,
        });
        capRows.push({
          pos: [rightCapX, seg.toPos[1], seg.toPos[2]],
          scale: [0.055, seg.toRadius * 0.98, seg.toRadius * 0.98],
          rotY: 0,
          color: gapCol,
          emissive: 0.62,
          stratumIndex: 1.5,
          selected: true,
          pickId: 0,
        });
      }
    }


    if (layout.pinAIndex >= 0 && layout.pinBIndex >= 0 && layout.pinAIndex !== layout.pinBIndex) {
      const a = layout.slices[layout.pinAIndex];
      const b = layout.slices[layout.pinBIndex];
      if (a && b) {
        const topA = [a.pos[0], a.pos[1] + a.radius + 0.14, a.pos[2]];
        const topB = [b.pos[0], b.pos[1] + b.radius + 0.14, b.pos[2]];
        const archH = Math.max(a.radius, b.radius) + 0.95;
        envelopeEdges.push({
          from: topA,
          to: topB,
          c1: [topA[0], layout.anchorPos[1] + archH, topA[2]],
          c2: [topB[0], layout.anchorPos[1] + archH, topB[2]],
          radius: 0.022,
          color: [0.22, 0.86, 0.98, 0.92],
          emissive: 0.66,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'double_rail',
          addArrow: true,
          taperDirection: false,
        });
      }
    }


    for (const tr of layout.coTracks || []) {
      const railCol = isLight ? [0.58, 0.44, 0.18, 0.72] : [0.82, 0.67, 0.38, 0.68];
      envelopeEdges.push({
        from: tr.railStart,
        to: tr.railEnd,
        c1: [tr.railStart[0] + (tr.railEnd[0] - tr.railStart[0]) * 0.33, tr.railStart[1], tr.railStart[2]],
        c2: [tr.railStart[0] + (tr.railEnd[0] - tr.railStart[0]) * 0.67, tr.railStart[1], tr.railStart[2]],
        radius: 0.014,
        color: railCol,
        emissive: 0.32,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'solid',
        addArrow: false,
        taperDirection: false,
      });
      for (const nd of tr.nodes || []) {
        const isSelSlice = nd.sliceIndex === layout.selectedIndex;
        depRows.push({
          pos: nd.pos,
          scale: isSelSlice ? [0.15, 0.15, 0.15] : [0.115, 0.115, 0.115],
          rotY: 0.35,
          color: [0.88, 0.72, 0.36, 0.96],
          emissive: isSelSlice ? 0.78 : 0.54,
          stratumIndex: 1.5,
          selected: isSelSlice,
          pickId: 0,
        });
      }
      for (const ch of tr.chords || []) {
        const isSelSlice = ch.sliceIndex === layout.selectedIndex;
        const midY = (ch.from[1] + ch.to[1]) * 0.5;
        observedEdges.push({
          from: ch.from,
          to: ch.to,
          c1: [ch.from[0], midY, ch.from[2] * 0.65 + ch.to[2] * 0.35],
          c2: [ch.to[0], midY, ch.from[2] * 0.35 + ch.to[2] * 0.65],
          radius: isSelSlice ? 0.019 : 0.013,
          color: [0.92, 0.74, 0.34, isSelSlice ? 0.96 : 0.74],
          emissive: isSelSlice ? 0.72 : 0.46,
          pickId: 0,
          fromStratum: 1.5,
          toStratum: 1.5,
          style: 'solid',
          addArrow: true,
          taperDirection: false,
        });
      }
    }


    for (const ut of layout.untouchedTracks || []) {
      const slateCol = isLight ? [0.44, 0.49, 0.56, 0.48] : [0.46, 0.52, 0.60, 0.44];
      potentialEdges.push({
        from: ut.railStart,
        to: ut.railEnd,
        c1: [ut.railStart[0] + (ut.railEnd[0] - ut.railStart[0]) * 0.33, ut.railStart[1], ut.railStart[2]],
        c2: [ut.railStart[0] + (ut.railEnd[0] - ut.railStart[0]) * 0.67, ut.railStart[1], ut.railStart[2]],
        radius: 0.010,
        color: slateCol,
        emissive: 0.08,
        pickId: 0,
        fromStratum: 1.5,
        toStratum: 1.5,
        style: 'segmented',
        addArrow: false,
        taperDirection: false,
      });
    }

    this._uploadInstances(this.spacetimeSliceInstanced, sliceRows);
    this._uploadInstances(this.spacetimeCapInstanced, capRows);
    this._uploadInstances(this.spacetimeDepInstanced, depRows);
    this.spacetimeEnvelopeTubeMesh = this._replaceTubeMesh(
      this.spacetimeEnvelopeTubeMesh,
      buildSweptBezierTubesMesh(envelopeEdges, { tubeSegs: 12, radialSegs: 6 }),
    );
    this.spacetimeObservedDepTubeMesh = this._replaceTubeMesh(
      this.spacetimeObservedDepTubeMesh,
      buildSweptBezierTubesMesh(observedEdges, { tubeSegs: 10, radialSegs: 6 }),
    );
    this.spacetimePotentialDepTubeMesh = this._replaceTubeMesh(
      this.spacetimePotentialDepTubeMesh,
      buildSweptBezierTubesMesh(potentialEdges, { tubeSegs: 10, radialSegs: 5 }),
    );

    const stPreset = QUALITY_PRESETS[this.state.quality] || QUALITY_PRESETS.high;
    const chronoBaseY = railY - 0.16;
    const chronoR = Math.max(5.8, layout.axisSpan * 0.86);
    this.chronoTerrainData = buildTopologicalTerrainMesh([], {
      gridRes: Math.max(32, Math.min(48, stPreset.terrainRes || 44)),
      radius: chronoR,
      baseY: chronoBaseY,
      maxRelief: 0.0,
      coverageIncomplete: Boolean(this.spacetimeState?.trajectory?.coverage?.truncated),
      isGovernance: this.spacetimeState?.domain === 'governance',
    });

    const midX = (layout.axisStart[0] + layout.axisEnd[0]) * 0.5;
    const midZ = layout.anchorPos[2];
    const cp = this.chronoTerrainData.positions;
    for (let i = 0; i < cp.length; i += 3) {
      cp[i] += midX;
      cp[i + 2] += midZ;
    }
    this.chronoTerrainHandle = this._replaceTerrainHandle(this.chronoTerrainHandle, this.chronoTerrainData);
  }

  _drawMembraneList(list, opacityScale, coreMode) {
    if (!list || list.length === 0 || opacityScale <= 0.01) return { dc: 0, tris: 0 };
    const gl = this.gl;
    const prog = this.programs.membraneLit;
    const clip = computeClipPlane(this.state.sliceAxis, this.state.slicePos);
    const clipOn = this.state.sliceAxis !== 'off' ? 1.0 : 0.0;
    const isLight = this.state.theme === 'light' ? 1.0 : 0.0;

    gl.useProgram(prog);
    gl.uniformMatrix4fv(gl.getUniformLocation(prog, 'uViewProj'), false, this.viewProj);
    gl.uniform3f(gl.getUniformLocation(prog, 'uCamPos'), this.eyePos[0], this.eyePos[1], this.eyePos[2]);
    gl.uniform4f(gl.getUniformLocation(prog, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
    gl.uniform1f(gl.getUniformLocation(prog, 'uClipEnabled'), clipOn);
    gl.uniform1f(gl.getUniformLocation(prog, 'uLightTheme'), isLight);
    gl.uniform1f(gl.getUniformLocation(prog, 'uOpacityScale'), opacityScale);
    gl.uniform1f(gl.getUniformLocation(prog, 'uCoreMode'), coreMode);
    const apLoc = gl.getUniformLocation(prog, 'uFocalAperture');
    if (apLoc) {
      const ap = this._focalAperture || [0, 0, 0, 0];
      gl.uniform4f(apLoc, ap[0], ap[1], ap[2], this.state.dissectActive ? ap[3] : 0.0);
    }

    const locCenter = gl.getUniformLocation(prog, 'uCenter');
    const locScale = gl.getUniformLocation(prog, 'uScale');
    const locSeed = gl.getUniformLocation(prog, 'uOrganicSeed');
    const locCol = gl.getUniformLocation(prog, 'uColor');

    let dc = 0, tris = 0;
    for (const m of list) {
      if (!m.handle) continue;
      const col = coreMode > 0.5 ? (m.coreColor || m.color) : m.color;
      if (coreMode > 0.5 && col[3] <= 0.005) continue;
      gl.bindVertexArray(m.handle.vao);
      gl.uniform3f(locCenter, m.center[0], m.center[1], m.center[2]);
      gl.uniform1f(locScale, coreMode > 0.5 ? 0.56 : 1.0);
      gl.uniform1f(locSeed, m.seed);
      gl.uniform4f(locCol, col[0], col[1], col[2], col[3]);

      gl.cullFace(gl.FRONT);
      gl.drawElements(gl.TRIANGLES, m.handle.indexCount, gl.UNSIGNED_SHORT, 0);
      gl.cullFace(gl.BACK);
      gl.drawElements(gl.TRIANGLES, m.handle.indexCount, gl.UNSIGNED_SHORT, 0);
      dc += 2;
      tris += m.handle.triangleCount * 2;
    }
    return { dc, tris };
  }

  renderFrame(timestampMs = performance.now()) {
    if (!this.supported || !this.gl || this.contextLost) return null;
    const t0 = performance.now();
    const dtSec = this._lastTs > 0 ? Math.min(0.05, Math.max(0.001, (timestampMs - this._lastTs) / 1000)) : 0.016;
    this._lastTs = timestampMs;
    if (!this.state.reducedMotion) this._time += dtSec;

    this._updateCameraMatrices(dtSec);
    if (this._morphActive && this._prevLayoutPlaced && this._cachedLayout?.placed) {
      const elapsedMorph = (typeof performance !== 'undefined' ? performance.now() : timestampMs) - this._morphStartMs;
      const prog = this.state.reducedMotion ? 1.0 : Math.min(1.0, Math.max(0.0, elapsedMorph / this._morphDurationMs));
      const mf = computeSnapshotMorphFrame(this._prevLayoutPlaced, this._cachedLayout.placed, prog, this.state.reducedMotion);
      this._applyMorphInstances(mf);
      if (mf.complete) {
        this._morphActive = false;
        this._prevLayoutPlaced = null;
        this.pickDirty = true;
      }
    }
    const lod = this.getSemanticLOD();
    const isLight = this.state.theme === 'light';
    const isCryst = this.state.design === 'crystalline_volume';
    const isGovScene = this._scene?.source?.mode !== 'git_codebase_mesh';


    this._computeLightVP();
    if (this.shadowSize > 0 && this.shadowFbo && this.shadowDepthTex) {
      this._renderShadowPass();
    }

    const gl = this.gl;
    this._pollGpuTimerQueries();
    let frameTimerQuery = null;
    if (this._gpuTimerExt && this._gpuTimerQueries.length < 4) {
      try {
        frameTimerQuery = gl.createQuery();
        if (frameTimerQuery) gl.beginQuery(this._gpuTimerExt.TIME_ELAPSED_EXT, frameTimerQuery);
      } catch (_) {
        frameTimerQuery = null;
      }
    }
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    const splitActive = !this.ecosystemState?.active && !this.spacetimeState?.active &&
      this.frontierState?.splitMode && this.frontierState.splitMode !== SPLIT_MODES.OFF;
    const splitRects = splitActive
      ? computeDualScissorRects(this.canvas.width, this.canvas.height, this.frontierState.splitRatio)
      : null;
    const renderPanes = splitActive
      ? [
        { rect: splitRects.left, showGhost: false, paneTag: 'left' },
        { rect: splitRects.right, showGhost: true, paneTag: 'right' },
      ]
      : [{ rect: { x: 0, y: 0, w: this.canvas.width, h: this.canvas.height, aspect: this.viewport.w / Math.max(1, this.viewport.h) }, showGhost: true, paneTag: 'single' }];

    if (splitActive) {
      gl.viewport(0, 0, this.canvas.width, this.canvas.height);
      gl.disable(gl.SCISSOR_TEST);
      gl.clearColor(isLight ? 0.80 : 0.14, isLight ? 0.78 : 0.17, isLight ? 0.74 : 0.22, 1.0);
      gl.clearDepth(1.0);
      gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
      gl.enable(gl.SCISSOR_TEST);
    } else {
      gl.disable(gl.SCISSOR_TEST);
      gl.viewport(0, 0, this.canvas.width, this.canvas.height);
      gl.clearDepth(1.0);
      gl.clear(gl.DEPTH_BUFFER_BIT);
    }

    let drawCalls = 0, triangles = 0, instances = 0;

    for (let paneIdx = 0; paneIdx < renderPanes.length; paneIdx++) {
      const pane = renderPanes[paneIdx];
      if (splitActive) {
        gl.viewport(pane.rect.x, pane.rect.y, pane.rect.w, pane.rect.h);
        gl.scissor(pane.rect.x, pane.rect.y, pane.rect.w, pane.rect.h);
        gl.clearDepth(1.0);
        gl.clear(gl.DEPTH_BUFFER_BIT);
        this._paneAspectOverride = pane.rect.aspect;
        this._updateCameraMatrices(0);
      } else {
        this._paneAspectOverride = 0;
      }


    gl.disable(gl.DEPTH_TEST);
    gl.disable(gl.BLEND);
    gl.disable(gl.CULL_FACE);
    gl.useProgram(this.programs.bg);
    const bgPal = isLight ? CAMBRIDGE_PALETTE.light : CAMBRIDGE_PALETTE.dark;
    gl.uniform3f(gl.getUniformLocation(this.programs.bg, 'uBgCenter'), bgPal.bgCenter[0], bgPal.bgCenter[1], bgPal.bgCenter[2]);
    gl.uniform3f(gl.getUniformLocation(this.programs.bg, 'uBgEdge'), bgPal.bgEdge[0], bgPal.bgEdge[1], bgPal.bgEdge[2]);
    gl.uniform3f(gl.getUniformLocation(this.programs.bg, 'uBgGlow'), bgPal.bgGlow[0], bgPal.bgGlow[1], bgPal.bgGlow[2]);
    gl.uniform1f(gl.getUniformLocation(this.programs.bg, 'uLightTheme'), isLight ? 1.0 : 0.0);
    gl.bindVertexArray(this.emptyVao);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
    drawCalls++; triangles += 1;

    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LEQUAL);
    gl.enable(gl.BLEND);
    gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);


    if (this.ecosystemState?.active && this.ecosystemState?.layout) {
      if (this.ecoTerrainHandle && this.ecoTerrainData) {
        const rEcoTerr = this._drawTerrain(this.ecoTerrainHandle, this.ecoTerrainData, {
          isGovernance: false,
          focusPos: null,
        });
        drawCalls += rEcoTerr.dc;
        triangles += rEcoTerr.tris;
      }
      gl.useProgram(this.programs.instLit);
      gl.depthMask(true);
      gl.enable(gl.CULL_FACE);
      gl.cullFace(gl.BACK);
      this._setLitUniforms(this.programs.instLit, 0.0, 1.0, PBR_MATERIALS.basalt_monolith, 1.0);
      if (this.ecoCoreInstanced && this.ecoCoreInstanced.instanceCount > 0) {
        gl.bindVertexArray(this.ecoCoreInstanced.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, this.ecoCoreInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.ecoCoreInstanced.instanceCount);
        drawCalls++;
        triangles += this.ecoCoreInstanced.triangleCount * this.ecoCoreInstanced.instanceCount;
        instances += this.ecoCoreInstanced.instanceCount;
      }
      if (this.ecoRingInstanced && this.ecoRingInstanced.instanceCount > 0) {
        gl.disable(gl.CULL_FACE);
        this._setLitUniforms(this.programs.instLit, 0.0, 1.0, PBR_MATERIALS.machined_brass, 1.0);
        gl.bindVertexArray(this.ecoRingInstanced.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, this.ecoRingInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.ecoRingInstanced.instanceCount);
        drawCalls++;
        triangles += this.ecoRingInstanced.triangleCount * this.ecoRingInstanced.instanceCount;
        instances += this.ecoRingInstanced.instanceCount;
      }
      if (this.ecoEdgeTubeMesh && this.ecoEdgeTubeMesh.indexCount > 0) {
        gl.useProgram(this.programs.tubeLit);
        gl.disable(gl.CULL_FACE);
        gl.depthMask(false);
        this._setLitUniforms(this.programs.tubeLit, 0.0, 0.94, PBR_MATERIALS.machined_brass, 1.0);
        gl.bindVertexArray(this.ecoEdgeTubeMesh.vao);
        gl.drawElements(gl.TRIANGLES, this.ecoEdgeTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
        drawCalls++;
        triangles += this.ecoEdgeTubeMesh.triangleCount;
      }
      if (this.ecoMembranes.length > 0) {
        gl.depthMask(false);
        gl.enable(gl.CULL_FACE);
        const rEcoCore = this._drawMembraneList(this.ecoMembranes, 0.72, 1.0);
        const rEcoOut = this._drawMembraneList(this.ecoMembranes, 1.0, 0.0);
        drawCalls += rEcoCore.dc + rEcoOut.dc;
        triangles += rEcoCore.tris + rEcoOut.tris;
      }
      gl.depthMask(true);
      gl.bindVertexArray(null);
      const elapsedEco = performance.now() - t0;
      const ftEco = this.telemetry.frameTimesMs;
      ftEco.push(Math.round(elapsedEco * 100) / 100);
      if (ftEco.length > 120) ftEco.shift();
      this.telemetry.fps = dtSec > 0 ? Math.round(1 / dtSec) : 60;
      this.telemetry.drawCalls = drawCalls;
      this.telemetry.triangles = Math.round(triangles);
      this.telemetry.instances = instances;
      this.telemetry.lastFrameAt = timestampMs;
      return {
        viewProj: this.viewProj,
        explode: 0,
        sliceAxis: 'off',
        slicePos: 0,
        layoutList: [],
        topology: null,
        lod: { ...lod, level: 'ecosystem', scale6: 'ecosystem' },
        activeDetail: null,
        spacetime: null,
        ecosystem: this.ecosystemState,
        renderPosMap: this._renderPosMap,
        pbr: this.getPbrStats(),
        morphActive: false,
        chambers: [],
        telemetry: this.telemetry,
      };
    }

    const spacetimeActive = Boolean(this.spacetimeState?.active && this.spacetimeState?.layout);
    const bgGhost = spacetimeActive ? 0.08 : 1.0;


    if (!spacetimeActive && this.terrainHandle && this.terrainMeshData && this.state.mode !== 'decompose') {
      const focusRp = this.state.selectedCanonicalId ? this._renderPosMap.get(this.state.selectedCanonicalId) : null;
      const rTerr = this._drawTerrain(this.terrainHandle, this.terrainMeshData, {
        isGovernance: isGovScene,
        focusPos: focusRp || null,
      });
      drawCalls += rTerr.dc;
      triangles += rTerr.tris;
    } else if (spacetimeActive && this.chronoTerrainHandle && this.chronoTerrainData) {
      const rChrono = this._drawTerrain(this.chronoTerrainHandle, this.chronoTerrainData, {
        isGovernance: this.spacetimeState?.domain === 'governance',
        focusPos: null,
      });
      drawCalls += rChrono.dc;
      triangles += rChrono.tris;
    }


    gl.depthMask(!this.state.xray && !spacetimeActive);
    if (this.state.sliceAxis === 'off' && !this.state.xray && !spacetimeActive) {
      gl.enable(gl.CULL_FACE);
      gl.cullFace(gl.BACK);
    } else {
      gl.disable(gl.CULL_FACE);
    }
    const nodeOpacity = (isCryst && this.state.mode === 'mesh'
      ? (0.58 + 0.42 * Math.max(lod.meso, lod.micro))
      : 1.0) * bgGhost;
    gl.useProgram(this.programs.instLit);
    this._setLitUniforms(this.programs.instLit, 0.0, nodeOpacity, PBR_MATERIALS.basalt_monolith, 1.0);

    if (!spacetimeActive && this.plinthInstanced && this.plinthInstanced.instanceCount > 0) {
      gl.bindVertexArray(this.plinthInstanced.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, this.plinthInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.plinthInstanced.instanceCount);
      drawCalls++;
      triangles += this.plinthInstanced.triangleCount * this.plinthInstanced.instanceCount;
      instances += this.plinthInstanced.instanceCount;
    }

    for (const type of POLYHEDRON_TYPES) {
      const h = this.instancedMeshes[type];
      if (!h || h.instanceCount === 0) continue;
      gl.bindVertexArray(h.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, h.indexCount, gl.UNSIGNED_SHORT, 0, h.instanceCount);
      drawCalls++;
      triangles += h.triangleCount * h.instanceCount;
      instances += h.instanceCount;
    }

    if (this.laminaInstanced && this.laminaInstanced.instanceCount > 0) {
      gl.bindVertexArray(this.laminaInstanced.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, this.laminaInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.laminaInstanced.instanceCount);
      drawCalls++;
      triangles += this.laminaInstanced.triangleCount * this.laminaInstanced.instanceCount;
      instances += this.laminaInstanced.instanceCount;
    }


    if (this.crownInstanced && this.crownInstanced.instanceCount > 0) {
      this._setLitUniforms(this.programs.instLit, 0.0, nodeOpacity, PBR_MATERIALS.titanium_crown, 1.0);
      gl.bindVertexArray(this.crownInstanced.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, this.crownInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.crownInstanced.instanceCount);
      drawCalls++;
      triangles += this.crownInstanced.triangleCount * this.crownInstanced.instanceCount;
      instances += this.crownInstanced.instanceCount;
    }


    if ((this.astrolabeSpindleInstanced?.instanceCount > 0) || (this.proofFracturedInstanced?.instanceCount > 0)) {
      this._setLitUniforms(this.programs.instLit, 0.0, nodeOpacity, PBR_MATERIALS.machined_brass, 1.0);
      for (const extraH of [this.astrolabeSpindleInstanced, this.proofFracturedInstanced]) {
        if (!extraH || extraH.instanceCount === 0) continue;
        gl.bindVertexArray(extraH.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, extraH.indexCount, gl.UNSIGNED_SHORT, 0, extraH.instanceCount);
        drawCalls++;
        triangles += extraH.triangleCount * extraH.instanceCount;
        instances += extraH.instanceCount;
      }
    }


    if (!spacetimeActive) {
      gl.disable(gl.CULL_FACE);
      this._setLitUniforms(this.programs.instLit, 0.0, nodeOpacity, PBR_MATERIALS.machined_brass, 1.0);
      for (const gRing of [this.gimbalRingAInstanced, this.gimbalRingBInstanced]) {
        if (!gRing || gRing.instanceCount === 0) continue;
        gl.bindVertexArray(gRing.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, gRing.indexCount, gl.UNSIGNED_SHORT, 0, gRing.instanceCount);
        drawCalls++;
        triangles += gRing.triangleCount * gRing.instanceCount;
        instances += gRing.instanceCount;
      }

      if (this.state.mode === 'mesh' && this._activeGovDetail) {
        const custVis = Math.max(lod.micro, 0.85);
        if (custVis > 0.05 && this.govDetailCustodyInstanced?.instanceCount > 0) {
          this._setLitUniforms(this.programs.instLit, 0.0, Math.min(1.0, custVis), PBR_MATERIALS.machined_brass, 1.0);
          gl.bindVertexArray(this.govDetailCustodyInstanced.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, this.govDetailCustodyInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.govDetailCustodyInstanced.instanceCount);
          drawCalls++;
          triangles += this.govDetailCustodyInstanced.triangleCount * this.govDetailCustodyInstanced.instanceCount;
          instances += this.govDetailCustodyInstanced.instanceCount;
        }
        const proofVis = Math.max(lod.symbols, 0.78);
        if (proofVis > 0.05 && this.govDetailProofInstanced?.instanceCount > 0) {
          this._setLitUniforms(this.programs.instLit, 0.0, Math.min(1.0, proofVis), PBR_MATERIALS.proof_seal, 1.0);
          gl.bindVertexArray(this.govDetailProofInstanced.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, this.govDetailProofInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.govDetailProofInstanced.instanceCount);
          drawCalls++;
          triangles += this.govDetailProofInstanced.triangleCount * this.govDetailProofInstanced.instanceCount;
          instances += this.govDetailProofInstanced.instanceCount;
        }
        this._setLitUniforms(this.programs.instLit, 0.0, nodeOpacity, PBR_MATERIALS.basalt_monolith, 1.0);
      }
    }


    if (this.state.mode === 'mesh' && this._activeDetail) {
      const fileVis = Math.max(lod.micro, this._selectedFilePath || this._selectedSymbolId ? 0.92 : 0.0);
      if (fileVis > 0.05 && this.fileInstanced && this.fileInstanced.instanceCount > 0) {
        this._setLitUniforms(this.programs.instLit, 0.0, Math.min(1.0, fileVis * 1.15));
        gl.bindVertexArray(this.fileInstanced.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, this.fileInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.fileInstanced.instanceCount);
        drawCalls++;
        triangles += this.fileInstanced.triangleCount * this.fileInstanced.instanceCount;
        instances += this.fileInstanced.instanceCount;
      }

      const symVis = Math.max(lod.symbols, this._selectedFilePath || this._selectedSymbolId ? 0.95 : 0.0);
      if (symVis > 0.05) {
        this._setLitUniforms(this.programs.instLit, 0.0, Math.min(1.0, symVis * 1.15));
        for (const type of POLYHEDRON_TYPES) {
          const sh = this.symbolInstancedMeshes[type];
          if (!sh || sh.instanceCount === 0) continue;
          gl.bindVertexArray(sh.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, sh.indexCount, gl.UNSIGNED_SHORT, 0, sh.instanceCount);
          drawCalls++;
          triangles += sh.triangleCount * sh.instanceCount;
          instances += sh.instanceCount;
        }
      }
      this._setLitUniforms(this.programs.instLit, 0.0, nodeOpacity);
    }


    if (this.haloInstanced && this.haloInstanced.instanceCount > 0) {
      gl.disable(gl.CULL_FACE);
      gl.depthMask(true);
      gl.bindVertexArray(this.haloInstanced.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, this.haloInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.haloInstanced.instanceCount);
      drawCalls++;
      triangles += this.haloInstanced.triangleCount * this.haloInstanced.instanceCount;
      instances += this.haloInstanced.instanceCount;
    }


    gl.useProgram(this.programs.tubeLit);
    gl.disable(gl.CULL_FACE);
    if (this.macroTubeMesh && this.macroTubeMesh.indexCount > 0 && this.state.mode !== 'decompose') {
      const microFade = 1.0 - Math.max(lod.micro, lod.symbols) * 0.80;
      const macroTubeAlpha = Math.max(0.03, (0.22 + 0.78 * Math.max(lod.macro, lod.meso * 0.7)) * microFade) * (spacetimeActive ? 0.06 : 1.0);
      this._setLitUniforms(this.programs.tubeLit, 0.0, macroTubeAlpha);
      gl.depthMask(false);
      gl.bindVertexArray(this.macroTubeMesh.vao);
      gl.drawElements(gl.TRIANGLES, this.macroTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
      drawCalls++;
      triangles += this.macroTubeMesh.triangleCount;
    }
    if (this.microTubeMesh && this.microTubeMesh.indexCount > 0) {
      const symFade = 1.0 - lod.symbols * 0.65;
      const microTubeAlpha = (this.state.selectedCanonicalId
        ? 0.90
        : (0.44 + 0.56 * Math.max(lod.meso, lod.micro))) * symFade * (spacetimeActive ? 0.06 : 1.0);
      this._setLitUniforms(this.programs.tubeLit, 0.0, microTubeAlpha);
      gl.depthMask(!this.state.xray && !spacetimeActive && lod.micro > 0.45);
      gl.bindVertexArray(this.microTubeMesh.vao);
      gl.drawElements(gl.TRIANGLES, this.microTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
      drawCalls++;
      triangles += this.microTubeMesh.triangleCount;
    }
    if (this.structuralSpineTubeMesh && this.structuralSpineTubeMesh.indexCount > 0 && !spacetimeActive && this.state.mode === 'mesh') {
      this._setLitUniforms(this.programs.tubeLit, 0.0, this.state.dissectActive ? 0.14 : 0.68);
      gl.depthMask(false);
      gl.bindVertexArray(this.structuralSpineTubeMesh.vao);
      gl.drawElements(gl.TRIANGLES, this.structuralSpineTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
      drawCalls++;
      triangles += this.structuralSpineTubeMesh.triangleCount;
    }


    if (this.state.dissectActive && !spacetimeActive) {
      gl.useProgram(this.programs.tubeLit);
      gl.disable(gl.CULL_FACE);
      gl.depthMask(false);
      for (const dMesh of [this.dissectDownstream2TubeMesh, this.dissectUpstreamTubeMesh, this.dissectDownstream1TubeMesh, this.propagationWaveTubeMesh]) {
        if (!dMesh || dMesh.indexCount === 0) continue;
        this._setLitUniforms(this.programs.tubeLit, 0.0, 1.0, PBR_MATERIALS.machined_brass, 0.0);
        gl.bindVertexArray(dMesh.vao);
        gl.drawElements(gl.TRIANGLES, dMesh.indexCount, gl.UNSIGNED_INT, 0);
        drawCalls++;
        triangles += dMesh.triangleCount;
      }
    }


    if (this.state.dimensions?.flow && !spacetimeActive && this._flowEdgeDefs.length > 0 && this.flowBeadInstanced) {
      this._updateFlowVectorField();
      if (this.flowBeadInstanced.instanceCount > 0) {
        gl.useProgram(this.programs.instLit);
        gl.depthMask(false);
        gl.disable(gl.CULL_FACE);
        this._setLitUniforms(this.programs.instLit, 0.0, 0.95);
        gl.bindVertexArray(this.flowBeadInstanced.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, this.flowBeadInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.flowBeadInstanced.instanceCount);
        drawCalls++;
        triangles += this.flowBeadInstanced.triangleCount * this.flowBeadInstanced.instanceCount;
        instances += this.flowBeadInstanced.instanceCount;
      }
      gl.useProgram(this.programs.tubeLit);
    }


    if (!spacetimeActive && this.blockerBraceTubeMesh && this.blockerBraceTubeMesh.indexCount > 0) {
      gl.useProgram(this.programs.tubeLit);
      gl.disable(gl.CULL_FACE);
      gl.depthMask(false);
      this._setLitUniforms(this.programs.tubeLit, 0.0, 0.94);
      gl.bindVertexArray(this.blockerBraceTubeMesh.vao);
      gl.drawElements(gl.TRIANGLES, this.blockerBraceTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
      drawCalls++;
      triangles += this.blockerBraceTubeMesh.triangleCount;
    }
    if (!spacetimeActive && this.govDetailTubeMesh && this.govDetailTubeMesh.indexCount > 0 && this._activeGovDetail) {
      gl.useProgram(this.programs.tubeLit);
      gl.disable(gl.CULL_FACE);
      gl.depthMask(false);
      this._setLitUniforms(this.programs.tubeLit, 0.0, 0.90);
      gl.bindVertexArray(this.govDetailTubeMesh.vao);
      gl.drawElements(gl.TRIANGLES, this.govDetailTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
      drawCalls++;
      triangles += this.govDetailTubeMesh.triangleCount;
    }
    if (this.state.dimensions?.governance && !spacetimeActive) {

      if (this._dualComposition && this._dualComposition.mode === 'unified_battlespace') {
        gl.useProgram(this.programs.tubeLit);
        gl.disable(gl.CULL_FACE);
        gl.depthMask(false);
        for (const [dTube, mat] of [
          [this.surveyPerimeterTubeMesh, PBR_MATERIALS.machined_brass],
          [this.stagingArcTubeMesh, PBR_MATERIALS.machined_brass],
          [this.unifiedTrajectoryTubeMesh, PBR_MATERIALS.machined_brass],
          [this.dualFilamentTubeMesh, PBR_MATERIALS.machined_brass],
          [this.unifiedBlockerTubeMesh, PBR_MATERIALS.blocker_strut],
        ]) {
          if (!dTube || dTube.indexCount === 0) continue;
          this._setLitUniforms(this.programs.tubeLit, 0.0, 0.96, mat, 1.0);
          gl.bindVertexArray(dTube.vao);
          gl.drawElements(gl.TRIANGLES, dTube.indexCount, gl.UNSIGNED_INT, 0);
          drawCalls++;
          triangles += dTube.triangleCount;
        }
        gl.useProgram(this.programs.instLit);
        gl.depthMask(true);
        gl.disable(gl.CULL_FACE);

        this._setLitUniforms(this.programs.instLit, 0.0, 1.0, PBR_MATERIALS.machined_brass, 1.0);
        for (const dInst of [this.commandRingAInstanced, this.commandRingBInstanced, this.commandSpindleInstanced, this.stagingApronInstanced]) {
          if (!dInst || dInst.instanceCount === 0) continue;
          gl.bindVertexArray(dInst.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, dInst.indexCount, gl.UNSIGNED_SHORT, 0, dInst.instanceCount);
          drawCalls++;
          triangles += dInst.triangleCount * dInst.instanceCount;
          instances += dInst.instanceCount;
        }

        this._setLitUniforms(this.programs.instLit, 0.0, 1.0, PBR_MATERIALS.proof_seal, 1.0);
        for (const sInst of [this.proofSealInstanced, this.proofFracturedCollarInstanced]) {
          if (!sInst || sInst.instanceCount === 0) continue;
          gl.bindVertexArray(sInst.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, sInst.indexCount, gl.UNSIGNED_SHORT, 0, sInst.instanceCount);
          drawCalls++;
          triangles += sInst.triangleCount * sInst.instanceCount;
          instances += sInst.instanceCount;
        }

        if (this.surveyDomeInstanced && this.surveyDomeInstanced.instanceCount > 0) {
          gl.depthMask(false);
          gl.enable(gl.CULL_FACE);
          this._setLitUniforms(this.programs.instLit, 1.0, 0.85, PBR_MATERIALS.titanium_crown, 0.0);
          gl.bindVertexArray(this.surveyDomeInstanced.vao);
          gl.cullFace(gl.BACK);
          gl.drawElementsInstanced(gl.TRIANGLES, this.surveyDomeInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.surveyDomeInstanced.instanceCount);
          drawCalls++;
          triangles += this.surveyDomeInstanced.triangleCount * this.surveyDomeInstanced.instanceCount;
          instances += this.surveyDomeInstanced.instanceCount;
        }
        gl.useProgram(this.programs.tubeLit);
      } else {
        if (this.govArcTubeMesh && this.govArcTubeMesh.indexCount > 0) {
          gl.useProgram(this.programs.tubeLit);
          gl.disable(gl.CULL_FACE);
          gl.depthMask(false);
          this._setLitUniforms(this.programs.tubeLit, 0.0, 0.96);
          gl.bindVertexArray(this.govArcTubeMesh.vao);
          gl.drawElements(gl.TRIANGLES, this.govArcTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
          drawCalls++;
          triangles += this.govArcTubeMesh.triangleCount;
        }
        gl.useProgram(this.programs.instLit);
        gl.depthMask(true);
        gl.disable(gl.CULL_FACE);
        this._setLitUniforms(this.programs.instLit, 0.0, 1.0);
        for (const gH of [this.govSatelliteInstanced, this.govRingInstanced]) {
          if (!gH || gH.instanceCount === 0) continue;
          gl.bindVertexArray(gH.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, gH.indexCount, gl.UNSIGNED_SHORT, 0, gH.instanceCount);
          drawCalls++;
          triangles += gH.triangleCount * gH.instanceCount;
          instances += gH.instanceCount;
        }
        gl.useProgram(this.programs.tubeLit);
      }
    }
    if (this.state.mode === 'mesh' && this._activeDetail) {
      const fileVis = Math.max(lod.micro, this._selectedFilePath || this._selectedSymbolId ? 0.92 : 0.0);
      if (fileVis > 0.05 && this.detailFileTubeMesh && this.detailFileTubeMesh.indexCount > 0) {
        this._setLitUniforms(this.programs.tubeLit, 0.0, Math.min(1.0, fileVis));
        gl.depthMask(false);
        gl.bindVertexArray(this.detailFileTubeMesh.vao);
        gl.drawElements(gl.TRIANGLES, this.detailFileTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
        drawCalls++;
        triangles += this.detailFileTubeMesh.triangleCount;
      }
      const symVis = Math.max(lod.symbols, this._selectedFilePath || this._selectedSymbolId ? 0.95 : 0.0);
      if (symVis > 0.05 && this.detailSymbolTubeMesh && this.detailSymbolTubeMesh.indexCount > 0) {
        this._setLitUniforms(this.programs.tubeLit, 0.0, Math.min(1.0, symVis));
        gl.depthMask(false);
        gl.bindVertexArray(this.detailSymbolTubeMesh.vao);
        gl.drawElements(gl.TRIANGLES, this.detailSymbolTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
        drawCalls++;
        triangles += this.detailSymbolTubeMesh.triangleCount;
      }
    }


    if (!spacetimeActive) {
      if (this.reasoningTubeMesh && this.reasoningTubeMesh.indexCount > 0) {
        gl.useProgram(this.programs.tubeLit);
        gl.disable(gl.CULL_FACE);
        gl.depthMask(false);
        this._setLitUniforms(this.programs.tubeLit, 0.0, 0.96, PBR_MATERIALS.machined_brass, 1.0);
        gl.bindVertexArray(this.reasoningTubeMesh.vao);
        gl.drawElements(gl.TRIANGLES, this.reasoningTubeMesh.indexCount, gl.UNSIGNED_INT, 0);
        drawCalls++;
        triangles += this.reasoningTubeMesh.triangleCount;
      }
      if ((this.reasoningCollarInstanced?.instanceCount > 0) || (this.reasoningBeaconInstanced?.instanceCount > 0)) {
        gl.useProgram(this.programs.instLit);
        gl.depthMask(true);
        gl.disable(gl.CULL_FACE);
        this._setLitUniforms(this.programs.instLit, 0.0, 1.0, PBR_MATERIALS.machined_brass, 1.0);
        for (const rInst of [this.reasoningCollarInstanced, this.reasoningBeaconInstanced]) {
          if (!rInst || rInst.instanceCount === 0) continue;
          gl.bindVertexArray(rInst.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, rInst.indexCount, gl.UNSIGNED_SHORT, 0, rInst.instanceCount);
          drawCalls++;
          triangles += rInst.triangleCount * rInst.instanceCount;
          instances += rInst.instanceCount;
        }
      }
    }


    if (this.state.mode === 'mesh') {
      gl.depthMask(false);
      gl.enable(gl.CULL_FACE);

      if (!isCryst) {


        const hasTerrain = Boolean(this.terrainHandle && this.terrainMeshData);
        const memGhost = (spacetimeActive ? 0.065 : 1.0) * (hasTerrain ? 0.14 : 1.0);
        const coreAlpha = lod.macro * 0.55 * memGhost;
        if (coreAlpha > 0.025) {
          const rCore = this._drawMembraneList(this.macroMembranes, coreAlpha, 1.0);
          drawCalls += rCore.dc; triangles += rCore.tris;
        }
        const outerAlpha = (0.04 + 0.85 * lod.macro + 0.18 * lod.meso) * memGhost;
        if (outerAlpha > 0.025) {
          const rOut = this._drawMembraneList(this.macroMembranes, outerAlpha, 0.0);
          drawCalls += rOut.dc; triangles += rOut.tris;
        }
        if (!spacetimeActive && !hasTerrain && lod.meso > 0.08 && this.mesoMembranes.length > 0) {
          const rMeso = this._drawMembraneList(this.mesoMembranes, lod.meso * 0.72, 0.0);
          drawCalls += rMeso.dc; triangles += rMeso.tris;
        }
      } else {

        if (this.crystalVoxelInstanced && this.crystalVoxelInstanced.instanceCount > 0) {

          const crystAlpha = 0.08 + 0.88 * lod.macro + 0.22 * lod.meso;
          gl.useProgram(this.programs.instLit);
          this._setLitUniforms(this.programs.instLit, 2.0, crystAlpha);
          gl.bindVertexArray(this.crystalVoxelInstanced.vao);
          gl.cullFace(gl.FRONT);
          gl.drawElementsInstanced(gl.TRIANGLES, this.crystalVoxelInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.crystalVoxelInstanced.instanceCount);
          gl.cullFace(gl.BACK);
          gl.drawElementsInstanced(gl.TRIANGLES, this.crystalVoxelInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.crystalVoxelInstanced.instanceCount);
          drawCalls += 2;
          triangles += this.crystalVoxelInstanced.triangleCount * this.crystalVoxelInstanced.instanceCount * 2;
          instances += this.crystalVoxelInstanced.instanceCount;
        }
        if (lod.meso > 0.08 && this.mesoChamberInstanced && this.mesoChamberInstanced.instanceCount > 0) {
          gl.useProgram(this.programs.instLit);
          this._setLitUniforms(this.programs.instLit, 1.0, lod.meso * 0.75);
          gl.bindVertexArray(this.mesoChamberInstanced.vao);
          gl.cullFace(gl.FRONT);
          gl.drawElementsInstanced(gl.TRIANGLES, this.mesoChamberInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.mesoChamberInstanced.instanceCount);
          gl.cullFace(gl.BACK);
          gl.drawElementsInstanced(gl.TRIANGLES, this.mesoChamberInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.mesoChamberInstanced.instanceCount);
          drawCalls += 2;
          triangles += this.mesoChamberInstanced.triangleCount * this.mesoChamberInstanced.instanceCount * 2;
          instances += this.mesoChamberInstanced.instanceCount;
        }
      }

      if (!spacetimeActive && this.state.dimensions?.volume && this.voxelInstanced && this.voxelInstanced.instanceCount > 0) {
        gl.useProgram(this.programs.instLit);
        this._setLitUniforms(this.programs.instLit, 2.0, 0.72);
        gl.depthMask(false);
        gl.enable(gl.CULL_FACE);
        gl.bindVertexArray(this.voxelInstanced.vao);
        gl.cullFace(gl.FRONT);
        gl.drawElementsInstanced(gl.TRIANGLES, this.voxelInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.voxelInstanced.instanceCount);
        gl.cullFace(gl.BACK);
        gl.drawElementsInstanced(gl.TRIANGLES, this.voxelInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.voxelInstanced.instanceCount);
        drawCalls += 2;
        triangles += this.voxelInstanced.triangleCount * this.voxelInstanced.instanceCount * 2;
        instances += this.voxelInstanced.instanceCount;
      }
    } else if (this.state.mode === 'voxel' && this.voxelInstanced && this.voxelInstanced.instanceCount > 0) {
      gl.useProgram(this.programs.instLit);
      this._setLitUniforms(this.programs.instLit, 2.0, 0.92);
      gl.depthMask(false);
      gl.enable(gl.CULL_FACE);
      gl.bindVertexArray(this.voxelInstanced.vao);
      gl.cullFace(gl.FRONT);
      gl.drawElementsInstanced(gl.TRIANGLES, this.voxelInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.voxelInstanced.instanceCount);
      gl.cullFace(gl.BACK);
      gl.drawElementsInstanced(gl.TRIANGLES, this.voxelInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.voxelInstanced.instanceCount);
      drawCalls += 2;
      triangles += this.voxelInstanced.triangleCount * this.voxelInstanced.instanceCount * 2;
      instances += this.voxelInstanced.instanceCount;
    } else if (this.state.mode === 'decompose' && this.chamberInstanced && this.chamberInstanced.instanceCount > 0) {
      gl.useProgram(this.programs.instLit);
      this._setLitUniforms(this.programs.instLit, 1.0, 0.95);
      gl.depthMask(false);
      gl.enable(gl.CULL_FACE);
      gl.bindVertexArray(this.chamberInstanced.vao);
      gl.cullFace(gl.FRONT);
      gl.drawElementsInstanced(gl.TRIANGLES, this.chamberInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.chamberInstanced.instanceCount);
      gl.cullFace(gl.BACK);
      gl.drawElementsInstanced(gl.TRIANGLES, this.chamberInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.chamberInstanced.instanceCount);
      drawCalls += 2;
      triangles += this.chamberInstanced.triangleCount * this.chamberInstanced.instanceCount * 2;
      instances += this.chamberInstanced.instanceCount;
    }


    if (spacetimeActive) {
      gl.useProgram(this.programs.tubeLit);
      gl.disable(gl.CULL_FACE);
      gl.depthMask(false);
      for (const stTube of [this.spacetimeEnvelopeTubeMesh, this.spacetimePotentialDepTubeMesh, this.spacetimeObservedDepTubeMesh]) {
        if (!stTube || stTube.indexCount === 0) continue;
        this._setLitUniforms(this.programs.tubeLit, 0.0, 1.0);
        gl.bindVertexArray(stTube.vao);
        gl.drawElements(gl.TRIANGLES, stTube.indexCount, gl.UNSIGNED_INT, 0);
        drawCalls++;
        triangles += stTube.triangleCount;
      }

      gl.useProgram(this.programs.instLit);
      gl.depthMask(true);
      gl.disable(gl.CULL_FACE);
      this._setLitUniforms(this.programs.instLit, 0.0, 1.0);
      for (const stInst of [this.spacetimeSliceInstanced, this.spacetimeCapInstanced, this.spacetimeDepInstanced]) {
        if (!stInst || stInst.instanceCount === 0) continue;
        gl.bindVertexArray(stInst.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, stInst.indexCount, gl.UNSIGNED_SHORT, 0, stInst.instanceCount);
        drawCalls++;
        triangles += stInst.triangleCount * stInst.instanceCount;
        instances += stInst.instanceCount;
      }
    }


    if (this.state.sliceAxis !== 'off') {
      gl.depthMask(false);
      gl.disable(gl.CULL_FACE);
      gl.useProgram(this.programs.sliceQuad);
      gl.uniformMatrix4fv(gl.getUniformLocation(this.programs.sliceQuad, 'uViewProj'), false, this.viewProj);
      const axisInt = this.state.sliceAxis === 'x' ? 1 : (this.state.sliceAxis === 'y' ? 2 : 3);
      gl.uniform1i(gl.getUniformLocation(this.programs.sliceQuad, 'uSliceAxis'), axisInt);
      gl.uniform1f(gl.getUniformLocation(this.programs.sliceQuad, 'uSlicePos'), this.state.slicePos);
      gl.uniform1f(gl.getUniformLocation(this.programs.sliceQuad, 'uSliceSpan'), Math.max(4.0, (this.topology?.bounds?.connectedRadius || 3.8) * 1.12));
      gl.bindVertexArray(this.sliceVao);
      gl.drawArrays(gl.TRIANGLES, 0, 6);
      drawCalls++; triangles += 2;
    }



    if (!spacetimeActive) {
      if (this.surgicalFulcrumInstanced && this.surgicalFulcrumInstanced.instanceCount > 0) {
        gl.useProgram(this.programs.instLit);
        gl.depthMask(true);
        gl.disable(gl.CULL_FACE);
        this._setLitUniforms(this.programs.instLit, 0.0, 1.0, PBR_MATERIALS.machined_brass, 1.0);
        gl.bindVertexArray(this.surgicalFulcrumInstanced.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, this.surgicalFulcrumInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.surgicalFulcrumInstanced.instanceCount);
        drawCalls++;
        triangles += this.surgicalFulcrumInstanced.triangleCount * this.surgicalFulcrumInstanced.instanceCount;
        instances += this.surgicalFulcrumInstanced.instanceCount;
      }
      if (this.sensitivityCollarInstanced && this.sensitivityCollarInstanced.instanceCount > 0 && this.frontierState?.sensitivityActive) {
        gl.useProgram(this.programs.instLit);
        gl.depthMask(true);
        gl.disable(gl.CULL_FACE);
        this._setLitUniforms(this.programs.instLit, 0.0, 1.0, PBR_MATERIALS.machined_brass, 1.0);
        gl.bindVertexArray(this.sensitivityCollarInstanced.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, this.sensitivityCollarInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.sensitivityCollarInstanced.instanceCount);
        drawCalls++;
        triangles += this.sensitivityCollarInstanced.triangleCount * this.sensitivityCollarInstanced.instanceCount;
        instances += this.sensitivityCollarInstanced.instanceCount;
      }
      if (this.stageFilamentMesh && this.stageFilamentMesh.indexCount > 0) {
        gl.useProgram(this.programs.tubeLit);
        gl.disable(gl.CULL_FACE);
        gl.depthMask(false);
        this._setLitUniforms(this.programs.tubeLit, 0.0, 0.88, PBR_MATERIALS.conduit_metal, 1.0);
        gl.bindVertexArray(this.stageFilamentMesh.vao);
        gl.drawElements(gl.TRIANGLES, this.stageFilamentMesh.indexCount, gl.UNSIGNED_INT, 0);
        drawCalls++;
        triangles += this.stageFilamentMesh.triangleCount;
      }
      if (pane.showGhost) {
        if (this.cfGhostPlinthInstanced && this.cfGhostPlinthInstanced.instanceCount > 0) {
          gl.useProgram(this.programs.instLit);
          gl.depthMask(false);
          gl.disable(gl.CULL_FACE);
          this._setLitUniforms(this.programs.instLit, 1.0, 0.72, PBR_MATERIALS.conduit_metal, 0.0);
          gl.bindVertexArray(this.cfGhostPlinthInstanced.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, this.cfGhostPlinthInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.cfGhostPlinthInstanced.instanceCount);
          drawCalls++;
          triangles += this.cfGhostPlinthInstanced.triangleCount * this.cfGhostPlinthInstanced.instanceCount;
          instances += this.cfGhostPlinthInstanced.instanceCount;
        }
        if (this.cfShearCollarInstanced && this.cfShearCollarInstanced.instanceCount > 0) {
          gl.useProgram(this.programs.instLit);
          gl.depthMask(true);
          gl.disable(gl.CULL_FACE);
          this._setLitUniforms(this.programs.instLit, 0.0, 1.0, PBR_MATERIALS.machined_brass, 1.0);
          gl.bindVertexArray(this.cfShearCollarInstanced.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, this.cfShearCollarInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.cfShearCollarInstanced.instanceCount);
          drawCalls++;
          triangles += this.cfShearCollarInstanced.triangleCount * this.cfShearCollarInstanced.instanceCount;
          instances += this.cfShearCollarInstanced.instanceCount;
        }
        if (this.cfGhostEdgeMesh && this.cfGhostEdgeMesh.indexCount > 0 && this.programs.ghostTubeLit) {
          gl.useProgram(this.programs.ghostTubeLit);
          gl.disable(gl.CULL_FACE);
          gl.depthMask(false);
          const clip = computeClipPlane(this.state.sliceAxis, this.state.slicePos);
          gl.uniformMatrix4fv(gl.getUniformLocation(this.programs.ghostTubeLit, 'uViewProj'), false, this.viewProj);
          gl.uniformMatrix4fv(gl.getUniformLocation(this.programs.ghostTubeLit, 'uLightVP'), false, this.lightVP);
          gl.uniform1f(gl.getUniformLocation(this.programs.ghostTubeLit, 'uExplode'), this.state.explode);
          gl.uniform4f(gl.getUniformLocation(this.programs.ghostTubeLit, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
          gl.uniform1f(gl.getUniformLocation(this.programs.ghostTubeLit, 'uClipEnabled'), this.state.sliceAxis !== 'off' ? 1.0 : 0.0);
          gl.uniform3f(gl.getUniformLocation(this.programs.ghostTubeLit, 'uCamPos'), this.eyePos[0], this.eyePos[1], this.eyePos[2]);
          gl.uniform1f(gl.getUniformLocation(this.programs.ghostTubeLit, 'uLightTheme'), isLight ? 1.0 : 0.0);
          gl.uniform1f(gl.getUniformLocation(this.programs.ghostTubeLit, 'uOpacityScale'), 0.94);
          gl.bindVertexArray(this.cfGhostEdgeMesh.vao);
          gl.drawElements(gl.TRIANGLES, this.cfGhostEdgeMesh.indexCount, gl.UNSIGNED_INT, 0);
          drawCalls++;
          triangles += this.cfGhostEdgeMesh.triangleCount;
        }
      }
    }
    }

    if (splitActive) {
      gl.disable(gl.SCISSOR_TEST);
      gl.viewport(0, 0, this.canvas.width, this.canvas.height);
      this._paneAspectOverride = 0;
      this._updateCameraMatrices(0);
    }

    gl.depthMask(true);
    gl.bindVertexArray(null);
    if (frameTimerQuery && this._gpuTimerExt) {
      try {
        gl.endQuery(this._gpuTimerExt.TIME_ELAPSED_EXT);
        this._gpuTimerQueries.push(frameTimerQuery);
      } catch (_) {
        try { gl.deleteQuery(frameTimerQuery); } catch (__) {}
      }
    }

    const elapsed = performance.now() - t0;
    this.telemetry.lastCpuSubmitMs = Math.round(elapsed * 100) / 100;
    const ft = this.telemetry.frameTimesMs;
    ft.push(Math.round(elapsed * 100) / 100);
    if (ft.length > 120) ft.shift();
    const sorted = [...ft].sort((a, b) => a - b);
    this.telemetry.frameTimeP50Ms = sorted[Math.floor(sorted.length * 0.5)] || 0;
    this.telemetry.frameTimeP95Ms = sorted[Math.min(sorted.length - 1, Math.floor(sorted.length * 0.95))] || 0;
    this.telemetry.fps = dtSec > 0 ? Math.round(1 / dtSec) : 60;
    this.telemetry.drawCalls = drawCalls;
    this.telemetry.triangles = Math.round(triangles);
    this.telemetry.instances = instances;
    this.telemetry.lastFrameAt = timestampMs;

    return {
      viewProj: this.viewProj,
      explode: this.state.explode,
      sliceAxis: this.state.sliceAxis,
      slicePos: this.state.slicePos,
      layoutList: this.layoutList,
      topology: this.topology,
      lod,
      activeDetail: this._activeDetail,
      spacetime: this.spacetimeState,
      dissectActive: Boolean(this.state.dissectActive),
      focalBlast: this._focalBlast,
      dualComposition: this._dualComposition,
      dualFocalBlast: this._dualFocalBlast,
      activeGovDetail: this._activeGovDetail,
      renderPosMap: this._renderPosMap,
      pbr: this.getPbrStats(),
      designSpace: this.getDesignSpaceStats(),
      morphActive: this._morphActive,
      chambers: this.chambers,
      telemetry: this.telemetry,
    };
  }

  _renderPickPass() {
    if (!this.supported || !this.gl || !this.pickFbo || this.contextLost) return;
    const gl = this.gl;
    gl.bindFramebuffer(gl.FRAMEBUFFER, this.pickFbo);
    gl.viewport(0, 0, this.pickW, this.pickH);
    gl.disable(gl.BLEND);
    gl.enable(gl.DEPTH_TEST);
    gl.depthMask(true);
    gl.depthFunc(gl.LEQUAL);
    gl.disable(gl.CULL_FACE);
    gl.clearColor(0, 0, 0, 1);
    gl.clearDepth(1.0);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);

    const clip = computeClipPlane(this.state.sliceAxis, this.state.slicePos);
    const clipOn = this.state.sliceAxis !== 'off' ? 1.0 : 0.0;
    const lod = this.getSemanticLOD();


    if (this.ecosystemState?.active) {
      gl.useProgram(this.programs.instPick);
      gl.uniformMatrix4fv(gl.getUniformLocation(this.programs.instPick, 'uViewProj'), false, this.viewProj);
      gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uExplode'), 0.0);
      gl.uniform4f(gl.getUniformLocation(this.programs.instPick, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
      gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uClipEnabled'), 0.0);
      gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uTime'), this._time);
      gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uReducedMotion'), 1.0);
      for (const ecoH of [this.ecoCoreInstanced, this.ecoRingInstanced]) {
        if (!ecoH || ecoH.instanceCount === 0) continue;
        gl.bindVertexArray(ecoH.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, ecoH.indexCount, gl.UNSIGNED_SHORT, 0, ecoH.instanceCount);
      }
      if (this.ecoMembranes.length > 0) {
        const prog = this.programs.membranePick;
        gl.useProgram(prog);
        gl.uniformMatrix4fv(gl.getUniformLocation(prog, 'uViewProj'), false, this.viewProj);
        gl.uniform4f(gl.getUniformLocation(prog, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
        gl.uniform1f(gl.getUniformLocation(prog, 'uClipEnabled'), 0.0);
        const locCenter = gl.getUniformLocation(prog, 'uCenter');
        const locScale = gl.getUniformLocation(prog, 'uScale');
        const locSeed = gl.getUniformLocation(prog, 'uOrganicSeed');
        const locPick = gl.getUniformLocation(prog, 'uPickId');
        for (const m of this.ecoMembranes) {
          if (!m.handle) continue;
          gl.bindVertexArray(m.handle.vao);
          gl.uniform3f(locCenter, m.center[0], m.center[1], m.center[2]);
          gl.uniform1f(locScale, 1.0);
          gl.uniform1f(locSeed, m.seed);
          gl.uniform1f(locPick, m.pickId);
          gl.drawElements(gl.TRIANGLES, m.handle.indexCount, gl.UNSIGNED_SHORT, 0);
        }
      }
      gl.bindVertexArray(null);
      gl.bindFramebuffer(gl.FRAMEBUFFER, null);
      this.pickDirty = false;
      return;
    }


    if (this.spacetimeState?.active) {
      gl.useProgram(this.programs.instPick);
      gl.uniformMatrix4fv(gl.getUniformLocation(this.programs.instPick, 'uViewProj'), false, this.viewProj);
      gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uExplode'), 0.0);
      gl.uniform4f(gl.getUniformLocation(this.programs.instPick, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
      gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uClipEnabled'), 0.0);
      gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uTime'), this._time);
      gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uReducedMotion'), 1.0);
      for (const stInst of [this.spacetimeSliceInstanced, this.spacetimeDepInstanced]) {
        if (!stInst || stInst.instanceCount === 0) continue;
        gl.bindVertexArray(stInst.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, stInst.indexCount, gl.UNSIGNED_SHORT, 0, stInst.instanceCount);
      }
      gl.bindVertexArray(null);
      gl.bindFramebuffer(gl.FRAMEBUFFER, null);
      this.pickDirty = false;
      return;
    }


    gl.useProgram(this.programs.instPick);
    gl.uniformMatrix4fv(gl.getUniformLocation(this.programs.instPick, 'uViewProj'), false, this.viewProj);
    gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uExplode'), this.state.explode);
    gl.uniform4f(gl.getUniformLocation(this.programs.instPick, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
    gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uClipEnabled'), clipOn);
    gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uTime'), this._time);
    gl.uniform1f(gl.getUniformLocation(this.programs.instPick, 'uReducedMotion'), this.state.reducedMotion ? 1.0 : 0.0);

    for (const type of POLYHEDRON_TYPES) {
      const h = this.instancedMeshes[type];
      if (!h || h.instanceCount === 0) continue;
      gl.bindVertexArray(h.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, h.indexCount, gl.UNSIGNED_SHORT, 0, h.instanceCount);
    }
    for (const extraH of [
      this.plinthInstanced,
      this.laminaInstanced,
      this.crownInstanced,
      this.astrolabeSpindleInstanced,
      this.commandRingAInstanced,
      this.commandSpindleInstanced,
      this.stagingApronInstanced,
      this.govDetailCustodyInstanced,
      this.govDetailProofInstanced,
      this.dualGovSpindleInstanced,
      this.dualGovSealInstanced,
      this.govSatelliteInstanced,
    ]) {
      if (!extraH || extraH.instanceCount === 0) continue;
      gl.bindVertexArray(extraH.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, extraH.indexCount, gl.UNSIGNED_SHORT, 0, extraH.instanceCount);
    }
    if (this.state.mode === 'mesh' && this._activeDetail) {
      if (Math.max(lod.micro, this._selectedFilePath || this._selectedSymbolId ? 1 : 0) > 0.08 && this.fileInstanced?.instanceCount > 0) {
        gl.bindVertexArray(this.fileInstanced.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, this.fileInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.fileInstanced.instanceCount);
      }
      if (Math.max(lod.symbols, this._selectedFilePath || this._selectedSymbolId ? 1 : 0) > 0.08) {
        for (const type of POLYHEDRON_TYPES) {
          const sh = this.symbolInstancedMeshes[type];
          if (!sh || sh.instanceCount === 0) continue;
          gl.bindVertexArray(sh.vao);
          gl.drawElementsInstanced(gl.TRIANGLES, sh.indexCount, gl.UNSIGNED_SHORT, 0, sh.instanceCount);
        }
      }
    }


    gl.useProgram(this.programs.tubePick);
    gl.uniformMatrix4fv(gl.getUniformLocation(this.programs.tubePick, 'uViewProj'), false, this.viewProj);
    gl.uniform1f(gl.getUniformLocation(this.programs.tubePick, 'uExplode'), this.state.explode);
    gl.uniform4f(gl.getUniformLocation(this.programs.tubePick, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
    gl.uniform1f(gl.getUniformLocation(this.programs.tubePick, 'uClipEnabled'), clipOn);
    for (const tm of [this.macroTubeMesh, this.microTubeMesh, this.dualFilamentTubeMesh, this.surveyPerimeterTubeMesh]) {
      if (!tm || tm.indexCount === 0) continue;
      gl.bindVertexArray(tm.vao);
      gl.drawElements(gl.TRIANGLES, tm.indexCount, gl.UNSIGNED_INT, 0);
    }


    gl.enable(gl.POLYGON_OFFSET_FILL);
    gl.polygonOffset(4.0, 4.0);
    if (this.state.mode === 'mesh' && lod.macro > 0.15) {
      if (this.state.design === 'crystalline_volume' && this.crystalVoxelInstanced?.instanceCount > 0) {
        gl.useProgram(this.programs.instPick);
        gl.bindVertexArray(this.crystalVoxelInstanced.vao);
        gl.drawElementsInstanced(gl.TRIANGLES, this.crystalVoxelInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.crystalVoxelInstanced.instanceCount);
      } else if (this.macroMembranes.length > 0) {
        const prog = this.programs.membranePick;
        gl.useProgram(prog);
        gl.uniformMatrix4fv(gl.getUniformLocation(prog, 'uViewProj'), false, this.viewProj);
        gl.uniform4f(gl.getUniformLocation(prog, 'uClipPlane'), clip[0], clip[1], clip[2], clip[3]);
        gl.uniform1f(gl.getUniformLocation(prog, 'uClipEnabled'), clipOn);
        const locCenter = gl.getUniformLocation(prog, 'uCenter');
        const locScale = gl.getUniformLocation(prog, 'uScale');
        const locSeed = gl.getUniformLocation(prog, 'uOrganicSeed');
        const locPick = gl.getUniformLocation(prog, 'uPickId');
        for (const m of this.macroMembranes) {
          if (!m.handle) continue;
          gl.bindVertexArray(m.handle.vao);
          gl.uniform3f(locCenter, m.center[0], m.center[1], m.center[2]);
          gl.uniform1f(locScale, 1.0);
          gl.uniform1f(locSeed, m.seed);
          gl.uniform1f(locPick, m.pickId);
          gl.drawElements(gl.TRIANGLES, m.handle.indexCount, gl.UNSIGNED_SHORT, 0);
        }
      }
    } else if (this.state.mode === 'voxel' && this.voxelInstanced?.instanceCount > 0) {
      gl.useProgram(this.programs.instPick);
      gl.bindVertexArray(this.voxelInstanced.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, this.voxelInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.voxelInstanced.instanceCount);
    } else if (this.state.mode === 'decompose' && this.chamberInstanced?.instanceCount > 0) {
      gl.useProgram(this.programs.instPick);
      gl.bindVertexArray(this.chamberInstanced.vao);
      gl.drawElementsInstanced(gl.TRIANGLES, this.chamberInstanced.indexCount, gl.UNSIGNED_SHORT, 0, this.chamberInstanced.instanceCount);
    }
    gl.disable(gl.POLYGON_OFFSET_FILL);

    gl.bindVertexArray(null);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    this.pickDirty = false;
  }

  pickAt(cssX, cssY) {
    if (!this.supported || !this.gl || !this.pickFbo || this.contextLost) return null;
    if (this.pickDirty) this._renderPickPass();
    const gl = this.gl;
    const px = Math.round((cssX / Math.max(1, this.viewport.w)) * this.pickW);
    const py = Math.round((1.0 - cssY / Math.max(1, this.viewport.h)) * this.pickH);
    if (px < 0 || py < 0 || px >= this.pickW || py >= this.pickH) return null;

    const pixel = new Uint8Array(4);
    gl.bindFramebuffer(gl.FRAMEBUFFER, this.pickFbo);
    gl.readPixels(px, py, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, pixel);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    const id = pixel[0] + (pixel[1] << 8) + (pixel[2] << 16);
    if (id === 0) return null;
    return this.pickRegistry.get(id) || null;
  }

  simulateContextLossForTest() {
    this.contextLost = true;
    this.supported = false;
    this.telemetry.backend = '2d_fallback_context_lost';
    if (this.onContextLost) this.onContextLost({ type: 'webglcontextlost', simulated: true });
    return true;
  }

  getEngineContract() {
    return {
      ...SUPERSTRUCTURE_ENGINE_CONTRACT,
      version: SUPERSTRUCTURE_VERSION,
      glContextCreationCount: this._glContextCreationCount,
      isContextActive: Boolean(this.supported && this.gl && !this.contextLost),
    };
  }

  _allInstancedHandles() {
    return [
      ...Object.values(this.instancedMeshes || {}),
      ...Object.values(this.symbolInstancedMeshes || {}),
      this.laminaInstanced,
      this.crownInstanced,
      this.plinthInstanced,
      this.reasoningCollarInstanced,
      this.reasoningBeaconInstanced,
      this.cfShearCollarInstanced,
      this.cfGhostPlinthInstanced,
      this.surgicalFulcrumInstanced,
      this.sensitivityCollarInstanced,
      this.surveyDomeInstanced,
      this.commandRingAInstanced,
      this.commandRingBInstanced,
      this.commandSpindleInstanced,
      this.proofSealInstanced,
      this.proofFracturedCollarInstanced,
      this.stagingApronInstanced,
      this.fileInstanced,
      this.flowBeadInstanced,
      this.govSatelliteInstanced,
      this.govRingInstanced,
      this.astrolabeSpindleInstanced,
      this.gimbalRingAInstanced,
      this.gimbalRingBInstanced,
      this.proofFracturedInstanced,
      this.govDetailCustodyInstanced,
      this.govDetailProofInstanced,
      this.dualGovSpindleInstanced,
      this.dualGovSealInstanced,
      this.dualGovGimbalInstanced,
      this.ecoCoreInstanced,
      this.ecoRingInstanced,
      this.spacetimeSliceInstanced,
      this.spacetimeCapInstanced,
      this.spacetimeDepInstanced,
      this.haloInstanced,
      this.voxelInstanced,
      this.crystalVoxelInstanced,
      this.mesoChamberInstanced,
      this.chamberInstanced,
    ].filter(Boolean);
  }

  _clearAllTubeMeshes() {
    const keys = [
      'macroTubeMesh',
      'microTubeMesh',
      'structuralSpineTubeMesh',
      'dissectUpstreamTubeMesh',
      'dissectDownstream1TubeMesh',
      'dissectDownstream2TubeMesh',
      'detailFileTubeMesh',
      'detailSymbolTubeMesh',
      'govArcTubeMesh',
      'blockerBraceTubeMesh',
      'govDetailTubeMesh',
      'dualGovTubeMesh',
      'dualFilamentTubeMesh',
      'reasoningTubeMesh',
      'cfGhostEdgeMesh',
      'stageFilamentMesh',
      'surveyPerimeterTubeMesh',
      'stagingArcTubeMesh',
      'unifiedBlockerTubeMesh',
      'unifiedTrajectoryTubeMesh',
      'propagationWaveTubeMesh',
      'ecoEdgeTubeMesh',
      'spacetimeEnvelopeTubeMesh',
      'spacetimeObservedDepTubeMesh',
      'spacetimePotentialDepTubeMesh',
    ];
    for (const k of keys) {
      if (this[k]) {
        this[k] = this._replaceTubeMesh(this[k], null);
      }
    }
  }





  clearSceneData() {
    if (this.gl) {
      const gl = this.gl;
      try {
        for (const handle of this._allInstancedHandles()) {
          handle.instanceCount = 0;
          if (handle.instBuf) {
            gl.bindBuffer(gl.ARRAY_BUFFER, handle.instBuf);
            gl.bufferData(gl.ARRAY_BUFFER, 0, gl.DYNAMIC_DRAW);
          }
        }
        gl.bindBuffer(gl.ARRAY_BUFFER, null);
        this._clearAllTubeMeshes();
        this._disposeSculptedClusters();
        this._disposeDualGovSculptedClusters();
        this._disposeEcoSculptedClusters();
        this.terrainHandle = this._replaceTerrainHandle(this.terrainHandle, null);
        this.chronoTerrainHandle = this._replaceTerrainHandle(this.chronoTerrainHandle, null);
        this.ecoTerrainHandle = this._replaceTerrainHandle(this.ecoTerrainHandle, null);
      } catch (_) {}
    } else {
      for (const handle of this._allInstancedHandles()) {
        handle.instanceCount = 0;
      }
      this._sculptedHandles = [];
      this._dualGovSculptedHandles = [];
      this._ecoSculptedHandles = [];
    }

    this.pickRegistry.clear();
    this._scene = null;
    this._cachedLayout = null;
    this._prevLayoutPlaced = null;
    this._morphActive = false;
    this.layoutPlaced.clear();
    this.layoutList = [];
    this._renderPosMap.clear();
    this._degreeMap.clear();
    this._markerMap.clear();
    this._neighborsById.clear();
    this._activeHorizonSet = null;
    this.topology = null;
    this.chambers = [];
    this.voxelCells = [];
    this.macroMembranes = [];
    this.mesoMembranes = [];
    this.dualGovMembranes = [];
    this.ecoMembranes = [];
    this.terrainMeshData = null;
    this.chronoTerrainData = null;
    this.ecoTerrainData = null;
    this._activeDetail = null;
    this._activeGovDetail = null;
    this._selectedFilePath = null;
    this._selectedSymbolId = null;
    this._dualGovScene = null;
    this._dualGovLayout = null;
    this._dualComposition = null;
    this._dualFocalBlast = null;
    this._govOverlayData = null;
    this._govOverlayRevSha = '';
    this._govIntersection = null;
    this._quantitativeMetrics = null;
    this._analyticalProfile = null;
    this._reasoningResult = null;
    this._reasoningVisual = null;
    this._reasoningPartitionCenters = [];
    this._reasoningDiagnostics = {
      active: false,
      topOp: '',
      matchedCount: 0,
      elevatedCount: 0,
      recededCount: 0,
      maxHorizontalDrift: 0,
      collarCount: 0,
      projectionArcCount: 0,
      partitionRingCount: 0,
    };
    this._focalBlast = null;
    this._focalAperture = [0, 0, 0, 0];
    this._lastProcrustesAlignment = null;
    this._flowEdgeDefs = [];
    this._flowStats = { edgeCount: 0, particleCount: 0, reducedMotionFrozen: false };
    this.ecosystemState = null;
    this.spacetimeState = null;
    this.frontierState = this._createDefaultFrontierState();
    this.state.selectedCanonicalId = null;
    this.state.selectedRegionId = null;
    this.state.hoveredCanonicalId = null;
    this.state.isolatedCanonicalId = null;
    this.state.decomposePath = [];
    this._hasInitialCameraFrame = false;
    this.pickDirty = true;
  }

  dispose() {
    if (this.canvas && this._handleContextLost) {
      this.canvas.removeEventListener('webglcontextlost', this._handleContextLost, false);
      this.canvas.removeEventListener('webglcontextrestored', this._handleContextRestored, false);
    }
    this.clearSceneData();
    if (this.gl) {
      const gl = this.gl;
      try {
        for (const handle of this._allInstancedHandles()) {
          if (handle.vao) gl.deleteVertexArray(handle.vao);
          if (Array.isArray(handle.buffers)) {
            for (const buf of handle.buffers) {
              if (buf) gl.deleteBuffer(buf);
            }
          } else if (handle.instBuf) {
            gl.deleteBuffer(handle.instBuf);
          }
        }
        if (this.membraneVao) gl.deleteVertexArray(this.membraneVao);
        for (const buf of this.membraneBuffers || []) {
          if (buf) gl.deleteBuffer(buf);
        }
        if (this.sliceVao) gl.deleteVertexArray(this.sliceVao);
        for (const buf of this.sliceBuffers || []) {
          if (buf) gl.deleteBuffer(buf);
        }
        if (this.emptyVao) gl.deleteVertexArray(this.emptyVao);
        for (const prog of Object.values(this.programs || {})) {
          if (prog) gl.deleteProgram(prog);
        }
        for (const q of this._gpuTimerQueries || []) {
          if (q && typeof gl.deleteQuery === 'function') gl.deleteQuery(q);
        }
        if (this.pickFbo) gl.deleteFramebuffer(this.pickFbo);
        if (this.pickTex) gl.deleteTexture(this.pickTex);
        if (this.pickDepth) gl.deleteRenderbuffer(this.pickDepth);
        if (this.shadowFbo) gl.deleteFramebuffer(this.shadowFbo);
        if (this.shadowDepthTex) gl.deleteTexture(this.shadowDepthTex);
        if (this.shadowDummyTex) gl.deleteTexture(this.shadowDummyTex);
      } catch (_) {}
    }
    this._resetGpuHandles();
    this.gl = null;
    this.supported = false;
  }
}
