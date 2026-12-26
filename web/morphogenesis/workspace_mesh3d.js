import {
  contributionActivity,
  SliceEngine,
  matrixCellRecord,
  SCALAR_FIELD_BY_ID,
  DEFAULT_VIEW_FILTERS,
  normalizeLabelMode,
  isTestModuleId,
  stripCanonicalPrefix,
  createKineticPulseController,
} from './workspace_substrate.js';

export const SPATIAL_MESH_REPRESENTATIONS = Object.freeze([
  'mesh',
  'matrix',
  'spacetime',
  'field',
  'governance',
]);

export const VIEW_CAMERA_PRESETS = Object.freeze({
  mesh: Object.freeze([
    Object.freeze({ id: 'overview', label: 'Overview', desc: 'Balanced 3/4 architectural vista', yaw: 0.62, pitch: 0.46, distScale: 1.0 }),
    Object.freeze({ id: 'top_down', label: 'Top-Down', desc: 'Zero-skew zenith blueprint plan', yaw: 0.0, pitch: 1.545, distScale: 0.90 }),
    Object.freeze({ id: 'isometric', label: 'Isometric', desc: 'Precision 45-degree CAD angle', yaw: Math.PI / 4, pitch: 0.615, distScale: 0.96 }),
    Object.freeze({ id: 'horizon', label: 'Low Horizon', desc: 'Skyline elevation of monoliths and arcs', yaw: 0.36, pitch: 0.14, distScale: 0.92, yOffset: 0.35 }),
    Object.freeze({ id: 'reverse', label: 'Reverse', desc: 'Opposite 180-degree rear perspective', yaw: 0.62 + Math.PI, pitch: 0.48, distScale: 1.0 }),
  ]),
  matrix: Object.freeze([
    Object.freeze({ id: 'top_down', label: 'Top-Down', desc: 'Perfectly rotated zenith grid: consumers left, providers top', yaw: 0.0, pitch: 1.545, distScale: 1.04 }),
    Object.freeze({ id: 'isometric', label: 'Isometric', desc: '3D plinth showing link towers and cycle lasers', yaw: 0.46, pitch: 0.74, distScale: 0.96 }),
    Object.freeze({ id: 'cycle_zone', label: 'Cycle Triangle', desc: 'Focused angle on upper-right feedback loops', yaw: -0.34, pitch: 0.72, distScale: 0.76, offsetFrac: [0.16, 0, -0.16] }),
    Object.freeze({ id: 'diagonal', label: 'Diagonal Spine', desc: 'Sightline down the topological order axis', yaw: -Math.PI * 0.25, pitch: 0.54, distScale: 0.94 }),
    Object.freeze({ id: 'low_skyline', label: 'Low Elevation', desc: 'Edge-on silhouette of heaviest coupling spires', yaw: 0.0, pitch: 0.20, distScale: 0.92 }),
  ]),
  spacetime: Object.freeze([
    Object.freeze({ id: 'chronicle', label: 'Chronicle', desc: '3/4 view across epoch strata and worldlines', yaw: 0.54, pitch: 0.30, distScale: 1.0 }),
    Object.freeze({ id: 'elevation', label: 'Side Elevation', desc: 'Horizontal cross-section of every epoch plate', yaw: 0.0, pitch: 0.06, distScale: 1.02 }),
    Object.freeze({ id: 'top_down', label: 'Top-Down', desc: 'Zenith alignment of module worldlines', yaw: 0.0, pitch: 1.545, distScale: 0.92 }),
    Object.freeze({ id: 'quarter', label: 'Quarter Orbit', desc: '90-degree sweep separating depth lanes', yaw: Math.PI * 0.5, pitch: 0.34, distScale: 1.0 }),
    Object.freeze({ id: 'ascent', label: 'Genesis Ascent', desc: 'Low vantage rising from early strata to HEAD', yaw: 0.76, pitch: 0.10, distScale: 0.90, yOffset: 0.25 }),
  ]),
  field: Object.freeze([
    Object.freeze({ id: 'terrain', label: 'Terrain', desc: '3/4 sculptural topography and spires', yaw: 0.68, pitch: 0.48, distScale: 1.0 }),
    Object.freeze({ id: 'top_down', label: 'Top-Down', desc: 'Flat topographic heat-map plan', yaw: 0.0, pitch: 1.545, distScale: 0.90 }),
    Object.freeze({ id: 'ridge', label: 'Ridge Profile', desc: 'Low skyline dramatizing elevation peaks', yaw: 0.22, pitch: 0.14, distScale: 0.94, yOffset: 0.3 }),
    Object.freeze({ id: 'isometric', label: 'Isometric', desc: 'Precision 45-degree CAD terrain angle', yaw: Math.PI / 4, pitch: 0.615, distScale: 0.96 }),
    Object.freeze({ id: 'reverse', label: 'Reverse Ridge', desc: 'Opposite vantage revealing back-slope peaks', yaw: 0.68 + Math.PI, pitch: 0.44, distScale: 1.0 }),
  ]),
  governance: Object.freeze([
    Object.freeze({ id: 'vault', label: 'Vault', desc: '3/4 Decapod custody rings and binding arcs', yaw: 0.58, pitch: 0.50, distScale: 1.0 }),
    Object.freeze({ id: 'top_down', label: 'Top-Down', desc: 'Zenith concentric astrolabe blueprint', yaw: 0.0, pitch: 1.545, distScale: 0.90 }),
    Object.freeze({ id: 'ring_level', label: 'Ring Level', desc: 'Low elevation comparing proof posture spires', yaw: 0.18, pitch: 0.16, distScale: 0.92, yOffset: 0.25 }),
    Object.freeze({ id: 'isometric', label: 'Isometric', desc: '45-degree precision custody vault view', yaw: Math.PI / 4, pitch: 0.615, distScale: 0.96 }),
    Object.freeze({ id: 'reverse', label: 'Opposite', desc: '180-degree rear custody vantage', yaw: 0.58 + Math.PI, pitch: 0.48, distScale: 1.0 }),
  ]),
  galaxy: Object.freeze([
    Object.freeze({ id: 'constellation', label: 'Constellation', desc: 'Sweeping 3/4 view across all orgs and repos', yaw: 0.44, pitch: 0.52, distScale: 1.0 }),
    Object.freeze({ id: 'zenith', label: 'Zenith Chart', desc: 'Level top-down star chart of every org', yaw: 0.0, pitch: 1.545, distScale: 0.92 }),
    Object.freeze({ id: 'ecliptic', label: 'Ecliptic', desc: 'Low orbital plane highlighting live pulses', yaw: 0.28, pitch: 0.14, distScale: 0.96 }),
    Object.freeze({ id: 'deep_field', label: 'Deep Field', desc: 'Closer sweeping inspection pass', yaw: -0.62, pitch: 0.40, distScale: 0.72 }),
    Object.freeze({ id: 'horizon', label: 'Far Horizon', desc: 'Wide panoramic pull-back across the fleet', yaw: 0.44 + Math.PI, pitch: 0.64, distScale: 1.24 }),
  ]),
});

export function getCameraPresetsForView(viewKey) {
  const k = String(viewKey || '').trim().toLowerCase();
  if (k === 'metrics') return VIEW_CAMERA_PRESETS.field;
  if (k === 'custody') return VIEW_CAMERA_PRESETS.governance;
  return VIEW_CAMERA_PRESETS[k] || VIEW_CAMERA_PRESETS.mesh;
}





const THEMES = Object.freeze({
  dark: Object.freeze({
    bgCenter: [0.036, 0.041, 0.056],
    bgEdge: [0.020, 0.022, 0.030],
    bgZenith: [0.049, 0.056, 0.078],
    fogColor: [0.026, 0.029, 0.040],
    datumRing: [0.50, 0.62, 0.76],
    datumAlpha: 0.12,
    ghostWire: [0.60, 0.65, 0.74],
    baselineSlate: [0.36, 0.40, 0.48],
    sccColor: [0.92, 0.36, 0.28],
    sdpColor: [0.92, 0.71, 0.35],
    govBrass: [0.85, 0.72, 0.44],
    hypoViolet: [0.78, 0.56, 0.96],
    hypoAura: [0.66, 0.46, 0.94],
    bornJade: [0.29, 0.87, 0.55],
    transformedCyan: [0.43, 0.76, 0.91],
    genesisGold: [0.88, 0.77, 0.52],
    bundleBase: [0.49, 0.74, 0.91],
    edgeBase: [0.54, 0.77, 0.93],
    edgeSpec: [0.78, 0.68, 0.49],
    socketRing: [0.52, 0.76, 0.92],
    highlightGlow: [0.96, 0.95, 0.92],

    hudPillBg: 'rgba(13, 15, 21, 0.84)',
    hudPillBgHover: 'rgba(21, 24, 33, 0.94)',
    hudPillBorder: 'rgba(244, 241, 234, 0.13)',
    hudPillBorderActive: 'rgba(110, 193, 232, 0.60)',
    hudTextPrimary: '#f4f1ea',
    hudTextSecondary: '#a6abb9',
    hudTextMuted: '#7f8496',
    hudStem: 'rgba(244, 241, 234, 0.22)',
    hudCalloutBg: 'rgba(11, 13, 19, 0.93)',
    hudCalloutBorder: 'rgba(244, 241, 234, 0.18)',
    hudScc: '#f47284',
    hudSdp: '#eab559',
    hudGov: '#d9b974',
    hudHypo: '#c49bf7',
    hudJade: '#4ade80',
    hudCyan: '#6ec1e8',

    posture: {
      verified_current: [0.22, 0.84, 0.61],
      proven_stale: [0.90, 0.66, 0.30],
      intended_unobserved: [0.55, 0.50, 0.96],
      observed_unproven: [0.37, 0.64, 0.85],
    },

    formations: [
      [0.36, 0.66, 0.94],
      [0.28, 0.78, 0.74],
      [0.54, 0.56, 0.92],
      [0.82, 0.67, 0.38],
      [0.38, 0.80, 0.92],
      [0.72, 0.52, 0.88],
      [0.44, 0.78, 0.58],
      [0.84, 0.56, 0.52],
    ],
  }),
  light: Object.freeze({
    bgCenter: [0.980, 0.972, 0.949],
    bgEdge: [0.925, 0.906, 0.862],
    bgZenith: [0.992, 0.988, 0.975],
    fogColor: [0.948, 0.935, 0.902],
    datumRing: [0.42, 0.48, 0.56],
    datumAlpha: 0.16,
    ghostWire: [0.54, 0.58, 0.65],
    baselineSlate: [0.56, 0.60, 0.66],
    sccColor: [0.80, 0.20, 0.17],
    sdpColor: [0.76, 0.45, 0.08],
    govBrass: [0.64, 0.47, 0.16],
    hypoViolet: [0.63, 0.16, 0.78],
    hypoAura: [0.54, 0.24, 0.76],
    bornJade: [0.08, 0.58, 0.40],
    transformedCyan: [0.10, 0.52, 0.66],
    genesisGold: [0.64, 0.48, 0.18],
    bundleBase: [0.24, 0.45, 0.68],
    edgeBase: [0.24, 0.46, 0.70],
    edgeSpec: [0.58, 0.46, 0.24],
    socketRing: [0.26, 0.48, 0.72],
    highlightGlow: [0.10, 0.22, 0.38],
    hudPillBg: 'rgba(253, 252, 249, 0.90)',
    hudPillBgHover: 'rgba(255, 254, 252, 0.98)',
    hudPillBorder: 'rgba(18, 20, 26, 0.14)',
    hudPillBorderActive: 'rgba(21, 100, 133, 0.54)',
    hudTextPrimary: '#12151c',
    hudTextSecondary: '#454c5c',
    hudTextMuted: '#555d6e',
    hudStem: 'rgba(18, 20, 26, 0.24)',
    hudCalloutBg: 'rgba(254, 253, 251, 0.96)',
    hudCalloutBorder: 'rgba(21, 100, 133, 0.30)',
    hudScc: '#b42336',
    hudSdp: '#8f4f06',
    hudGov: '#8a641d',
    hudHypo: '#6d28d9',
    hudJade: '#146c43',
    hudCyan: '#156485',
    posture: {
      verified_current: [0.08, 0.56, 0.39],
      proven_stale: [0.74, 0.46, 0.10],
      intended_unobserved: [0.36, 0.30, 0.78],
      observed_unproven: [0.18, 0.43, 0.64],
    },
    formations: [
      [0.20, 0.45, 0.72],
      [0.14, 0.54, 0.52],
      [0.36, 0.38, 0.72],
      [0.64, 0.47, 0.18],
      [0.16, 0.54, 0.66],
      [0.52, 0.32, 0.68],
      [0.22, 0.56, 0.36],
      [0.68, 0.36, 0.32],
    ],
  }),
});

function lerp(a, b, t) {
  return a + (b - a) * t;
}

function clamp(v, lo, hi) {
  return v < lo ? lo : (v > hi ? hi : v);
}

function mixRgb(a, b, t) {
  const k = clamp(t, 0, 1);
  return [lerp(a[0], b[0], k), lerp(a[1], b[1], k), lerp(a[2], b[2], k)];
}

function rgbToCss(rgb, alpha = 1) {
  const r = Math.round(clamp(rgb[0], 0, 1) * 255);
  const g = Math.round(clamp(rgb[1], 0, 1) * 255);
  const b = Math.round(clamp(rgb[2], 0, 1) * 255);
  return alpha >= 0.999 ? `rgb(${r}, ${g}, ${b})` : `rgba(${r}, ${g}, ${b}, ${alpha.toFixed(3)})`;
}

function ramp3(c0, c1, c2, t) {
  const k = clamp(t, 0, 1);
  return k < 0.5 ? mixRgb(c0, c1, k * 2) : mixRgb(c1, c2, (k - 0.5) * 2);
}

function ramp4(c0, c1, c2, c3, t) {
  const k = clamp(t, 0, 1) * 3;
  if (k <= 1) return mixRgb(c0, c1, k);
  if (k <= 2) return mixRgb(c1, c2, k - 1);
  return mixRgb(c2, c3, k - 2);
}

function scalarColorForComponent(comp, fieldId, model, palette, isLight) {
  if (fieldId === 'betweenness_cb') {
    const maxCb = Math.max(1e-6, model?.scalarRanges?.betweenness_cb?.max || 1e-6);
    const t = Math.pow(clamp((comp.cb_dir || 0) / maxCb, 0, 1), 0.58);
    return isLight
      ? ramp4([0.56, 0.63, 0.71], [0.20, 0.46, 0.72], [0.11, 0.56, 0.62], [0.72, 0.48, 0.08], t)
      : ramp4([0.29, 0.39, 0.50], [0.24, 0.56, 0.84], [0.37, 0.83, 0.91], [0.95, 0.82, 0.54], t);
  }
  if (fieldId === 'sdp_instability') {
    if (comp.instability === null || comp.instability === undefined) {
      return isLight ? [0.56, 0.59, 0.63] : [0.46, 0.51, 0.59];
    }
    const t = clamp(comp.instability, 0, 1);
    return isLight
      ? ramp3([0.14, 0.35, 0.66], [0.11, 0.53, 0.49], [0.76, 0.39, 0.12], t)
      : ramp3([0.24, 0.49, 0.85], [0.31, 0.76, 0.72], [0.91, 0.59, 0.31], t);
  }
  if (fieldId === 'observed_churn') {
    if (comp.isBaseline || !comp.churnCount) {
      return palette.baselineSlate;
    }
    const maxCh = Math.max(1, model?.scalarRanges?.observed_churn?.max || 1);
    const t = Math.pow(clamp(comp.churnCount / maxCh, 0, 1), 0.65);
    return isLight
      ? ramp3([0.16, 0.50, 0.62], [0.12, 0.57, 0.45], [0.74, 0.44, 0.08], t)
      : ramp3([0.29, 0.72, 0.84], [0.46, 0.87, 0.76], [0.94, 0.72, 0.36], t);
  }

  return palette.posture[comp.fourRealityPosture] || palette.posture.observed_unproven;
}

function sampleFieldColorRgb(t, isLight) {
  const v = clamp(t, 0, 1);
  const stops = isLight
    ? [
        [0.0, [0.91, 0.90, 0.87]],
        [0.24, [0.74, 0.84, 0.90]],
        [0.52, [0.16, 0.54, 0.64]],
        [0.78, [0.80, 0.49, 0.16]],
        [1.0, [0.76, 0.19, 0.25]],
      ]
    : [
        [0.0, [0.055, 0.086, 0.145]],
        [0.24, [0.075, 0.245, 0.340]],
        [0.52, [0.145, 0.635, 0.610]],
        [0.78, [0.895, 0.665, 0.295]],
        [1.0, [0.945, 0.345, 0.385]],
      ];
  for (let i = 0; i < stops.length - 1; i++) {
    const [t0, c0] = stops[i];
    const [t1, c1] = stops[i + 1];
    if (v <= t1) {
      const u = (v - t0) / Math.max(1e-6, t1 - t0);
      return mixRgb(c0, c1, u);
    }
  }
  return stops[stops.length - 1][1];
}

function humanPostureLabel(posture) {
  if (posture === 'verified_current') return 'Verified';
  if (posture === 'proven_stale') return 'Outdated';
  if (posture === 'intended_unobserved') return 'Planned';
  if (posture === 'observed_unproven') return 'Unverified';
  return String(posture || 'Unverified');
}

function evalFieldMetric(comp, fieldId, model) {
  if (fieldId === 'betweenness_cb') {
    const maxV = Math.max(1e-6, model?.scalarRanges?.betweenness_cb?.max || 0.25);
    const raw = comp.cb_dir || 0;
    return { val: clamp(raw / maxV, 0, 1), raw, isNull: false, display: raw.toFixed(4) };
  }
  if (fieldId === 'sdp_instability') {
    if (comp.instability === null || comp.instability === undefined) {
      return { val: 0.0, raw: null, isNull: true, display: 'n/a' };
    }
    return { val: clamp(comp.instability, 0, 1), raw: comp.instability, isNull: false, display: comp.instability.toFixed(2) };
  }
  if (fieldId === 'observed_churn') {
    const maxC = Math.max(1, model?.scalarRanges?.observed_churn?.max || 1);
    const raw = comp.churnCount || 0;
    return { val: clamp(raw / maxC, 0, 1), raw, isNull: false, display: `${raw} units` };
  }
  const map = {
    verified_current: 0.92,
    proven_stale: 0.62,
    intended_unobserved: 0.45,
    observed_unproven: 0.24,
  };
  const posture = comp.fourRealityPosture || 'observed_unproven';
  return {
    val: map[posture] ?? 0.24,
    raw: posture,
    isNull: false,
    display: humanPostureLabel(posture),
  };
}

function encodePickRgb(pickId) {
  const id = pickId & 0xffffff;
  return [(id & 255) / 255, ((id >> 8) & 255) / 255, ((id >> 16) & 255) / 255];
}








export function computeAdaptiveClipPlanes(distance, sceneRadius = 24) {
  const safeDist = Number.isFinite(distance) && distance > 0 ? distance : 16;
  const safeRadius = Number.isFinite(sceneRadius) && sceneRadius > 0 ? sceneRadius : 24;
  const near = Math.max(0.04, Math.min(0.2, safeDist * 0.015));
  const far = Math.max(320.0, safeDist + safeRadius * 6.0);
  return { near, far };
}

function mat4Perspective(fovRad, aspect, near, far) {
  const f = 1 / Math.tan(fovRad * 0.5);
  const nf = 1 / (near - far);
  const out = new Float32Array(16);
  out[0] = f / Math.max(0.01, aspect);
  out[5] = f;
  out[10] = (far + near) * nf;
  out[11] = -1;
  out[14] = 2 * far * near * nf;
  return out;
}

function mat4LookAt(eye, target, up) {
  let zx = eye[0] - target[0];
  let zy = eye[1] - target[1];
  let zz = eye[2] - target[2];
  let len = Math.hypot(zx, zy, zz) || 1;
  zx /= len;
  zy /= len;
  zz /= len;

  let xx = up[1] * zz - up[2] * zy;
  let xy = up[2] * zx - up[0] * zz;
  let xz = up[0] * zy - up[1] * zx;
  len = Math.hypot(xx, xy, xz);
  if (len < 1e-6) {
    xx = 1;
    xy = 0;
    xz = 0;
  } else {
    xx /= len;
    xy /= len;
    xz /= len;
  }

  const yx = zy * xz - zz * xy;
  const yy = zz * xx - zx * xz;
  const yz = zx * xy - zy * xx;

  const out = new Float32Array(16);
  out[0] = xx;
  out[1] = yx;
  out[2] = zx;
  out[3] = 0;
  out[4] = xy;
  out[5] = yy;
  out[6] = zy;
  out[7] = 0;
  out[8] = xz;
  out[9] = yz;
  out[10] = zz;
  out[11] = 0;
  out[12] = -(xx * eye[0] + xy * eye[1] + xz * eye[2]);
  out[13] = -(yx * eye[0] + yy * eye[1] + yz * eye[2]);
  out[14] = -(zx * eye[0] + zy * eye[1] + zz * eye[2]);
  out[15] = 1;
  return out;
}

function mat4Mul(a, b) {
  const out = new Float32Array(16);
  for (let c = 0; c < 4; c++) {
    const b0 = b[c * 4];
    const b1 = b[c * 4 + 1];
    const b2 = b[c * 4 + 2];
    const b3 = b[c * 4 + 3];
    out[c * 4] = a[0] * b0 + a[4] * b1 + a[8] * b2 + a[12] * b3;
    out[c * 4 + 1] = a[1] * b0 + a[5] * b1 + a[9] * b2 + a[13] * b3;
    out[c * 4 + 2] = a[2] * b0 + a[6] * b1 + a[10] * b2 + a[14] * b3;
    out[c * 4 + 3] = a[3] * b0 + a[7] * b1 + a[11] * b2 + a[15] * b3;
  }
  return out;
}

function projectPoint(pos, vp, cssW, cssH) {
  const x = pos[0];
  const y = pos[1];
  const z = pos[2];
  const cx = vp[0] * x + vp[4] * y + vp[8] * z + vp[12];
  const cy = vp[1] * x + vp[5] * y + vp[9] * z + vp[13];
  const cz = vp[2] * x + vp[6] * y + vp[10] * z + vp[14];
  const cw = vp[3] * x + vp[7] * y + vp[11] * z + vp[15];
  if (cw <= 1e-4) return { x: 0, y: 0, z: 2, visible: false };
  const nx = cx / cw;
  const ny = cy / cw;
  const nz = cz / cw;
  return {
    x: (nx * 0.5 + 0.5) * cssW,
    y: (0.5 - ny * 0.5) * cssH,
    z: nz,
    visible: nz >= -1 && nz <= 1 && nx >= -1.18 && nx <= 1.18 && ny >= -1.18 && ny <= 1.18,
  };
}

function evalCubicBezier(p0, p1, p2, p3, t) {
  const u = 1 - t;
  const uu = u * u;
  const tt = t * t;
  const uuu = uu * u;
  const ttt = tt * t;
  return [
    uuu * p0[0] + 3 * uu * t * p1[0] + 3 * u * tt * p2[0] + ttt * p3[0],
    uuu * p0[1] + 3 * uu * t * p1[1] + 3 * u * tt * p2[1] + ttt * p3[1],
    uuu * p0[2] + 3 * uu * t * p1[2] + 3 * u * tt * p2[2] + ttt * p3[2],
  ];
}

function evalCubicBezierTangent(p0, p1, p2, p3, t) {
  const u = 1 - t;
  const dx =
    3 * u * u * (p1[0] - p0[0]) +
    6 * u * t * (p2[0] - p1[0]) +
    3 * t * t * (p3[0] - p2[0]);
  const dy =
    3 * u * u * (p1[1] - p0[1]) +
    6 * u * t * (p2[1] - p1[1]) +
    3 * t * t * (p3[1] - p2[1]);
  const dz =
    3 * u * u * (p1[2] - p0[2]) +
    6 * u * t * (p2[2] - p1[2]) +
    3 * t * t * (p3[2] - p2[2]);
  const len = Math.hypot(dx, dy, dz) || 1;
  return [dx / len, dy / len, dz / len];
}

function smoothClosedPolygonChaikin(points, iterations = 2) {
  if (!points || points.length < 3) return points || [];
  let cur = points;
  for (let it = 0; it < iterations; it++) {
    const next = [];
    const n = cur.length;
    for (let i = 0; i < n; i++) {
      const a = cur[i];
      const b = cur[(i + 1) % n];
      next.push([a[0] * 0.75 + b[0] * 0.25, a[1] * 0.75 + b[1] * 0.25]);
      next.push([a[0] * 0.25 + b[0] * 0.75, a[1] * 0.25 + b[1] * 0.75]);
    }
    cur = next;
  }
  return cur;
}





const BG_VS = `#version 300 es
precision highp float;
const vec2 POS[3] = vec2[3](vec2(-1.0, -1.0), vec2(3.0, -1.0), vec2(-1.0, 3.0));
out vec2 vUv;
void main() {
  vec2 p = POS[gl_VertexID];
  vUv = p * 0.5 + 0.5;
  gl_Position = vec4(p, 0.9999, 1.0);
}
`;

const BG_FS = `#version 300 es
precision highp float;
in vec2 vUv;
uniform vec3 uBgCenter;
uniform vec3 uBgEdge;
uniform vec3 uBgZenith;
uniform vec2 uBgCamAngles;
uniform float uBgTime;
uniform float uBgDarkMode;
uniform vec3 uBgLensTint;
uniform float uBgGalaxyBoost;
out vec4 fragColor;

float hash21(vec2 p) {
  p = fract(p * vec2(123.34, 456.21));
  p += dot(p, p + 45.32);
  return fract(p.x * p.y);
}

float vnoise(vec2 p) {
  vec2 i = floor(p);
  vec2 f = fract(p);
  vec2 u = f * f * (3.0 - 2.0 * f);
  float a = hash21(i);
  float b = hash21(i + vec2(1.0, 0.0));
  float c = hash21(i + vec2(0.0, 1.0));
  float d = hash21(i + vec2(1.0, 1.0));
  return mix(mix(a, b, u.x), mix(c, d, u.x), u.y);
}

float fbm(vec2 p) {
  float v = 0.0;
  float amp = 0.5;
  for (int i = 0; i < 4; i++) {
    v += amp * vnoise(p);
    p = p * 2.07 + vec2(13.7, 7.3);
    amp *= 0.5;
  }
  return v;
}

float starLayer(vec2 uv, float scale, float density, float timePhase) {
  vec2 g = uv * scale;
  vec2 id = floor(g);
  vec2 lv = fract(g) - 0.5;
  float h = hash21(id);
  if (h < density) return 0.0;
  vec2 offset = vec2(hash21(id + 17.1), hash21(id + 31.7)) - 0.5;
  float dist = length(lv - offset * 0.55);
  float spark = smoothstep(0.095, 0.0, dist);
  float twinkle = 0.68 + 0.32 * sin(uBgTime * 0.85 + h * 62.83 + timePhase);
  return spark * twinkle * smoothstep(density, 1.0, h);
}

void main() {
  vec2 d = (vUv - vec2(0.5, 0.48)) * vec2(1.22, 1.0);
  float r = clamp(length(d) * 1.15, 0.0, 1.0);
  vec3 col = mix(uBgCenter, uBgEdge, smoothstep(0.0, 1.0, r));
  float zenith = smoothstep(0.30, 1.0, vUv.y) * (1.0 - smoothstep(0.0, 0.88, abs(vUv.x - 0.5)));
  col = mix(col, uBgZenith, zenith * 0.44);

  if (uBgDarkMode > 0.5) {
    vec2 parallax = vec2(uBgCamAngles.x * 0.16, -uBgCamAngles.y * 0.14);
    vec2 skyUv = vUv * vec2(1.45, 1.0) + parallax;
    float cmbA = fbm(skyUv * 2.4 + vec2(uBgTime * 0.005, -uBgTime * 0.003));
    float cmbB = fbm(skyUv * 5.0 - parallax * 0.4 + vec2(4.2, 9.1));
    float anisotropy = (cmbA * 0.65 + cmbB * 0.35) - 0.5;
    vec3 coldTint = mix(vec3(0.06, 0.24, 0.38), uBgLensTint, 0.52);
    vec3 warmTint = mix(vec3(0.20, 0.12, 0.34), uBgLensTint * vec3(1.15, 0.88, 1.25), 0.35);
    float nebGain = mix(0.16, 0.28, uBgGalaxyBoost);
    col += mix(coldTint, warmTint, smoothstep(-0.22, 0.22, anisotropy)) * (abs(anisotropy) * nebGain);


    float bandAxis = (vUv.y - 0.46) * 0.92 + (vUv.x - 0.5) * 0.34;
    float band = exp(-pow(bandAxis * 3.8, 2.0)) * (0.45 + cmbA * 0.55);
    col += uBgLensTint * band * mix(0.075, 0.14, uBgGalaxyBoost);

    float stageGlow = exp(-pow(length((vUv - vec2(0.5, 0.48)) * vec2(1.15, 1.35)) * 1.9, 2.0));
    col += uBgLensTint * stageGlow * 0.095;

    float farDensity = mix(0.988, 0.976, uBgGalaxyBoost);
    float midDensity = mix(0.993, 0.986, uBgGalaxyBoost);
    float farStars = starLayer(vUv + parallax * 0.28, 46.0, farDensity, 0.0);
    float midStars = starLayer(vUv + parallax * 0.52 + vec2(5.7, 2.3), 29.0, midDensity, 1.4);
    float nearStars = starLayer(vUv + parallax * 0.78 + vec2(3.1, 7.4), 19.0, 0.994, 2.7);
    vec3 starTint = mix(vec3(0.72, 0.86, 1.0), vec3(0.92, 0.95, 1.0), 0.4);
    col += starTint * (farStars * 0.28 + midStars * 0.38 + nearStars * 0.52) * (1.0 - r * 0.28);
  } else {
    float stagePool = exp(-pow(length((vUv - vec2(0.5, 0.48)) * vec2(1.1, 1.3)) * 1.8, 2.0));
    col = mix(col, col * 0.985 + uBgLensTint * 0.022, stagePool);
    float grain = (hash21(gl_FragCoord.xy * 0.5) - 0.5) * 0.007;
    col += vec3(grain);
  }


  col += (hash21(gl_FragCoord.xy + fract(uBgTime)) - 0.5) * (1.0 / 255.0);
  fragColor = vec4(col, 1.0);
}
`;

const SOLID_VS = `#version 300 es
precision highp float;
layout(location = 0) in vec3 aPos;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in vec3 aColor;
layout(location = 3) in vec4 aMeta;
uniform mat4 uViewProj;
out vec3 vWorldPos;
out vec3 vNormal;
out vec3 vColor;
out vec4 vMeta;
void main() {
  vWorldPos = aPos;
  vNormal = normalize(aNormal);
  vColor = aColor;
  vMeta = aMeta;
  gl_Position = uViewProj * vec4(aPos, 1.0);
}
`;

const SOLID_FS = `#version 300 es
precision highp float;
in vec3 vWorldPos;
in vec3 vNormal;
in vec3 vColor;
in vec4 vMeta;
uniform vec3 uEyePos;
uniform vec3 uFogColor;
uniform vec2 uFogRange;
uniform float uIsLight;
uniform float uTime;
out vec4 fragColor;
void main() {
  vec3 N = gl_FrontFacing ? normalize(vNormal) : -normalize(vNormal);
  vec3 V = normalize(uEyePos - vWorldPos);

  vec3 L1 = normalize(vec3(0.54, 0.84, 0.42));
  vec3 L2 = normalize(vec3(-0.72, 0.38, -0.58));
  vec3 Lcam = normalize(V + vec3(0.16, 0.34, 0.10));

  float ndl1 = max(dot(N, L1), 0.0);
  float ndl2 = max(dot(N, L2), 0.0);
  float ndlCam = max(dot(N, Lcam), 0.0);
  float hemi = N.y * 0.5 + 0.5;

  vec3 ambient = mix(vec3(0.34, 0.42, 0.56), vec3(0.76, 0.84, 0.96), hemi);
  if (uIsLight > 0.5) {
    ambient = mix(vec3(0.54, 0.57, 0.62), vec3(0.88, 0.90, 0.94), hemi);
  }
  vec3 keyTint = uIsLight > 0.5 ? vec3(1.0, 0.98, 0.95) : vec3(0.96, 0.98, 1.0);
  vec3 fillTint = uIsLight > 0.5 ? vec3(0.88, 0.93, 1.0) : vec3(0.46, 0.74, 0.98);
  vec3 diffuse = vColor * (ambient * 0.56 + keyTint * ndl1 * 0.66 + fillTint * ndl2 * 0.28 + ndlCam * 0.20);


  vec3 H1 = normalize(L1 + V);
  vec3 Hcam = normalize(Lcam + V);
  float ndh1 = max(dot(N, H1), 0.0);
  float ndhCam = max(dot(N, Hcam), 0.0);
  float spec1 = ndh1 > 0.001 ? pow(ndh1, 32.0) : 0.0;
  float specSharp = ndh1 > 0.001 ? pow(ndh1, 96.0) : 0.0;
  float specCam = ndhCam > 0.001 ? pow(ndhCam, 24.0) : 0.0;
  float specGain = uIsLight > 0.5 ? 0.26 : 0.42;
  vec3 specCol = mix(vColor, vec3(1.0), 0.86) * ((specSharp * 0.62 + spec1 * 0.34 + specCam * 0.28) * specGain);


  vec3 R = reflect(-V, N);
  float envBand = smoothstep(-0.25, 0.85, R.y);
  vec3 envRefl = uIsLight > 0.5
    ? mix(vec3(0.76, 0.78, 0.82), vec3(1.0, 0.99, 0.96), envBand)
    : mix(vec3(0.05, 0.11, 0.22), vec3(0.42, 0.76, 0.96), envBand);
  float oneMinusNdv = clamp(1.0 - max(dot(N, V), 0.0), 0.0, 1.0);
  float fresnel = oneMinusNdv > 0.001 ? pow(oneMinusNdv, 1.95) : 0.0;
  vec3 rimTint = uIsLight > 0.5 ? mix(vColor, vec3(0.10, 0.28, 0.46), 0.40) : mix(vColor, envRefl, 0.72);
  vec3 rim = rimTint * fresnel * (0.16 + vMeta.y * 0.26);

  float pulse = vMeta.w > 0.01 ? (0.84 + 0.16 * sin(uTime * 3.6)) * vMeta.w : 0.0;
  vec3 emissive = vColor * (vMeta.x * 1.18 + pulse * 0.24);

  vec3 col = diffuse + specCol + rim + emissive;

  col = (col * (2.51 * col + 0.03)) / (col * (2.43 * col + 0.59) + 0.14);
  float dist = length(uEyePos - vWorldPos);
  float fog = smoothstep(uFogRange.x, uFogRange.y, dist) * 0.22;
  col = mix(col, uFogColor, fog);

  fragColor = vec4(col, 1.0);
}
`;

const SHELL_VS = `#version 300 es
precision highp float;
layout(location = 0) in vec3 aPos;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in vec3 aColor;
layout(location = 3) in vec4 aParams;
uniform mat4 uViewProj;
out vec3 vWorldPos;
out vec3 vNormal;
out vec3 vColor;
out vec4 vParams;
void main() {
  vWorldPos = aPos;
  vNormal = normalize(aNormal);
  vColor = aColor;
  vParams = aParams;
  gl_Position = uViewProj * vec4(aPos, 1.0);
}
`;

const SHELL_FS = `#version 300 es
precision highp float;
in vec3 vWorldPos;
in vec3 vNormal;
in vec3 vColor;
in vec4 vParams;
uniform vec3 uEyePos;
uniform vec3 uFogColor;
uniform vec2 uFogRange;
uniform float uIsLight;
uniform float uTime;
uniform float uVeilClear;
out vec4 fragColor;
void main() {
  vec3 N = gl_FrontFacing ? normalize(vNormal) : -normalize(vNormal);
  vec3 V = normalize(uEyePos - vWorldPos);
  float ndv = clamp(abs(dot(N, V)), 0.0, 1.0);
  float fresnelBase = clamp(1.0 - ndv, 0.0, 1.0);
  float veilClear = clamp(vParams.w, 0.0, 1.0);
  veilClear = max(veilClear, clamp(uVeilClear, 0.0, 1.0));
  float fresnel = fresnelBase > 0.001 ? pow(fresnelBase, mix(2.35, 3.55, veilClear)) : 0.0;


  float poleFade = smoothstep(0.08, 0.26, vParams.x) * smoothstep(0.08, 0.26, 1.0 - vParams.x);
  float isoPhase = fract(vParams.x * 5.0);
  float isoLine = (1.0 - smoothstep(0.0, 0.042, min(isoPhase, 1.0 - isoPhase))) * poleFade;
  float merPhase = fract(vParams.y * 12.0);
  float merLine = (1.0 - smoothstep(0.0, 0.020, min(merPhase, 1.0 - merPhase))) * 0.12 * poleFade;


  float poleSheen = (smoothstep(0.84, 1.0, vParams.x) + smoothstep(0.84, 1.0, 1.0 - vParams.x)) * 0.12;
  float pulse = veilClear > 0.01 ? (0.92 + 0.08 * sin(uTime * 2.2)) * veilClear : 0.0;

  vec3 rimColor = uIsLight > 0.5
    ? mix(vColor, vec3(0.08, 0.46, 0.50), 0.30)
    : mix(vColor, vec3(0.84, 0.96, 1.0), 0.52);

  vec3 col = mix(vColor, rimColor, clamp(fresnel * 0.88 + isoLine * 0.36 + pulse * 0.28, 0.0, 1.0));
  float contourBoost = (isoLine * 0.14 + merLine * 0.06 + poleSheen) * mix(1.0, 0.10, veilClear);


  float bodyFill = mix(uIsLight > 0.5 ? 0.14 : 0.19, 0.012, veilClear);
  float fresnelWeight = mix(1.05, 0.90, veilClear);
  float alphaScale = mix(1.0, 0.32, veilClear);
  float alpha = vParams.z * alphaScale * (bodyFill + fresnel * fresnelWeight + contourBoost) + pulse * fresnel * 0.13;
  alpha = clamp(alpha, 0.008, mix(uIsLight > 0.5 ? 0.36 : 0.50, 0.24, veilClear));

  float dist = length(uEyePos - vWorldPos);
  float fog = smoothstep(uFogRange.x, uFogRange.y, dist) * 0.45;
  col = mix(col, uFogColor, fog);

  fragColor = vec4(col, alpha);
}
`;

const RIBBON_VS = `#version 300 es
precision highp float;
layout(location = 0) in vec3 aPos;
layout(location = 1) in vec3 aTangent;
layout(location = 2) in vec3 aColor;
layout(location = 3) in vec4 aUVSideWidth;
layout(location = 4) in vec4 aStyle;
uniform mat4 uViewProj;
uniform vec3 uEyePos;
out vec3 vWorldPos;
out vec3 vColor;
out vec2 vUV;
out vec4 vStyle;
out float vAlpha;
void main() {
  vec3 viewDir = normalize(uEyePos - aPos);
  vec3 tang = normalize(aTangent);
  vec3 sideDir = cross(tang, viewDir);
  if (length(sideDir) < 1e-4) {
    sideDir = cross(tang, vec3(0.0, 1.0, 0.0));
    if (length(sideDir) < 1e-4) sideDir = vec3(1.0, 0.0, 0.0);
  }
  sideDir = normalize(sideDir);
  vec3 worldPos = aPos + sideDir * aUVSideWidth.y * aUVSideWidth.z;
  vWorldPos = worldPos;
  vColor = aColor;
  vUV = aUVSideWidth.xy;
  vStyle = aStyle;
  vAlpha = aUVSideWidth.w;
  gl_Position = uViewProj * vec4(worldPos, 1.0);
}
`;

const RIBBON_FS = `#version 300 es
precision highp float;
in vec3 vWorldPos;
in vec3 vColor;
in vec2 vUV;
in vec4 vStyle;
in float vAlpha;
uniform vec3 uEyePos;
uniform vec3 uFogColor;
uniform vec2 uFogRange;
uniform float uTime;
uniform float uIsLight;
uniform float uMorphProgress;
out vec4 fragColor;
void main() {
  float across = abs(vUV.y);
  float edgeFade = 1.0 - smoothstep(0.38, 1.0, across);
  float core = 1.0 - smoothstep(0.0, 0.36, across);
  float endFade = smoothstep(0.0, 0.035, vUV.x) * (1.0 - smoothstep(0.965, 1.0, vUV.x));

  float flowSpeed = vStyle.x;
  float dashMode = vStyle.y;
  float hi = vStyle.z;

  float pattern = 1.0;
  float pulse = 0.0;

  if (dashMode >= 3.5) {

    if (uMorphProgress >= 0.995) discard;
    float head = uMorphProgress;
    float behind = head - vUV.x;
    float trail = (behind >= -0.04 && behind <= 0.42)
      ? exp(-pow(max(0.0, behind) * 5.8, 1.6)) * smoothstep(-0.04, 0.01, behind)
      : 0.0;
    float envFade = (1.0 - smoothstep(0.68, 1.0, uMorphProgress));
    pattern = trail * envFade;
    pulse = trail * 1.45;
  } else if (dashMode > 0.5 && dashMode < 1.5) {

    float d = fract(vUV.x * 14.0 - uTime * 0.22);
    pattern = smoothstep(0.14, 0.26, d) * (1.0 - smoothstep(0.74, 0.86, d));
    pulse = 0.35 * (0.5 + 0.5 * sin(uTime * 2.6 + vUV.x * 6.283));
  } else if (dashMode >= 1.5 && dashMode < 2.5) {

    float gap = smoothstep(0.055, 0.095, abs(vUV.x - 0.5));
    float d = fract(vUV.x * 16.0);
    float dash = smoothstep(0.14, 0.22, d) * (1.0 - smoothstep(0.70, 0.78, d));
    pattern = gap * dash;
    float severSpark = exp(-pow((abs(vUV.x - 0.5) - 0.095) * 26.0, 2.0));
    pulse = (0.45 + 0.55 * sin(uTime * 4.4)) * (0.45 + severSpark * 1.4);
  } else if (dashMode >= 2.5) {

    float cw = max(0.0, cos((vUV.x * 3.0 - uTime * (flowSpeed * 1.35)) * 6.283185));
    float wave = cw > 0.001 ? pow(cw, 5.0) : 0.0;
    pulse = 0.45 + wave * 1.15;
  } else {

    float phaseA = fract(vUV.x * 2.0 - uTime * max(0.24, flowSpeed * 1.25));
    float cometA = smoothstep(0.72, 0.98, phaseA) * (1.0 - smoothstep(0.98, 1.0, phaseA));
    float cp = max(0.0, cos((vUV.x * 2.5 - uTime * max(0.24, flowSpeed * 1.15)) * 6.283185));
    float pearl = cp > 0.001 ? pow(cp, 8.0) : 0.0;
    pulse = clamp(pearl * 0.92 + cometA * 0.75, 0.0, 1.45);
  }

  if (pattern < 0.015) discard;

  vec3 coreTint = uIsLight > 0.5 ? mix(vColor, vec3(0.06, 0.16, 0.30), 0.22) : mix(vColor, vec3(0.96, 0.995, 1.0), 0.68);
  vec3 col = mix(vColor, coreTint, clamp(core * 0.58 + pulse * 0.62 + hi * 0.38, 0.0, 1.0));
  float alpha = vAlpha * edgeFade * endFade * pattern * (0.82 + pulse * 0.56 + hi * 0.38);

  float dist = length(uEyePos - vWorldPos);
  float fog = smoothstep(uFogRange.x, uFogRange.y, dist) * 0.36;
  col = mix(col, uFogColor, fog);

  fragColor = vec4(col, clamp(alpha, 0.0, 0.98));
}
`;


const GLOW_VS = `#version 300 es
precision highp float;
layout(location = 0) in vec3 aCenter;
layout(location = 1) in vec3 aCornerSize;
layout(location = 2) in vec3 aColor;
layout(location = 3) in vec3 aParams;
uniform mat4 uViewProj;
uniform vec3 uCamRight;
uniform vec3 uCamUp;
out vec3 vWorldPos;
out vec2 vLocal;
out vec3 vColor;
out vec3 vParams;
void main() {
  vec3 worldPos = aCenter + (uCamRight * aCornerSize.x + uCamUp * aCornerSize.y) * aCornerSize.z;
  vWorldPos = worldPos;
  vLocal = aCornerSize.xy;
  vColor = aColor;
  vParams = aParams;
  gl_Position = uViewProj * vec4(worldPos, 1.0);
}
`;

const GLOW_FS = `#version 300 es
precision highp float;
in vec3 vWorldPos;
in vec2 vLocal;
in vec3 vColor;
in vec3 vParams;
uniform vec3 uEyePos;
uniform vec2 uFogRange;
uniform float uTime;
uniform float uIsLight;
out vec4 fragColor;
void main() {
  float r2 = dot(vLocal, vLocal);
  if (r2 >= 1.0) discard;
  float r = sqrt(r2);
  float edgeMask = 1.0 - smoothstep(0.68, 1.0, r);
  float mode = vParams.x;
  float baseAlpha = vParams.y;
  float phase = vParams.z;
  float intensity = 0.0;
  vec3 col = vColor;

  if (mode < 0.5) {

    float g = exp(-r2 * 3.2) * 0.44 + exp(-r2 * 12.5) * 0.56 + exp(-r2 * 38.0) * 0.42;
    float shimmer = 0.90 + 0.10 * sin(uTime * 1.85 + phase * 6.28318);
    intensity = g * shimmer * edgeMask;
    col = mix(vColor, uIsLight > 0.5 ? vColor : vec3(0.95, 0.99, 1.0), exp(-r2 * 24.0) * 0.52);
  } else if (mode < 1.5) {

    float w = fract(uTime * 0.42 + phase);
    float targetR = 0.16 + w * 0.78;
    float waveRing = exp(-pow((r - targetR) * 19.0, 2.0)) * (1.0 - w) * 1.15;
    float innerRing = exp(-pow((r - 0.24) * 26.0, 2.0)) * 0.55;
    intensity = (waveRing + innerRing) * edgeMask;
    col = mix(vColor, uIsLight > 0.5 ? vColor : vec3(0.92, 1.0, 0.98), 0.35);
  } else if (mode < 2.5) {

    float spikeH = exp(-abs(vLocal.y) * 26.0) * exp(-abs(vLocal.x) * 3.0);
    float spikeV = exp(-abs(vLocal.x) * 26.0) * exp(-abs(vLocal.y) * 3.0);
    float core = exp(-r2 * 22.0) * 0.95;
    float twinkle = 0.84 + 0.16 * sin(uTime * 2.4 + phase * 6.28318);
    intensity = (core + (spikeH + spikeV) * 0.65) * twinkle * edgeMask;
    col = mix(vColor, uIsLight > 0.5 ? vColor : vec3(1.0), clamp(core * 0.8, 0.0, 1.0));
  } else {

    float dotGlow = exp(-r2 * 13.0);
    float twinkle = 0.66 + 0.34 * sin(uTime * 1.55 + phase * 62.8318);
    intensity = dotGlow * twinkle * edgeMask;
    col = mix(vColor, uIsLight > 0.5 ? vColor : vec3(0.94, 0.98, 1.0), dotGlow * 0.45);
  }

  float dist = length(uEyePos - vWorldPos);
  float fog = smoothstep(uFogRange.x, uFogRange.y, dist) * 0.45;
  float alpha = baseAlpha * intensity * (1.0 - fog * 0.65) * (uIsLight > 0.5 ? 0.58 : 1.0);
  if (alpha < 0.004) discard;
  fragColor = vec4(col, clamp(alpha, 0.0, 0.95));
}
`;

const LINE_VS = `#version 300 es
precision highp float;
layout(location = 0) in vec3 aPos;
layout(location = 1) in vec4 aColor;
uniform mat4 uViewProj;
out vec3 vWorldPos;
out vec4 vColor;
void main() {
  vWorldPos = aPos;
  vColor = aColor;
  gl_Position = uViewProj * vec4(aPos, 1.0);
}
`;

const LINE_FS = `#version 300 es
precision highp float;
in vec3 vWorldPos;
in vec4 vColor;
uniform vec3 uEyePos;
uniform vec3 uFogColor;
uniform vec2 uFogRange;
out vec4 fragColor;
void main() {
  float dist = length(uEyePos - vWorldPos);
  float fog = smoothstep(uFogRange.x, uFogRange.y, dist) * 0.55;
  vec3 col = mix(vColor.rgb, uFogColor, fog);
  fragColor = vec4(col, vColor.a * (1.0 - fog * 0.55));
}
`;

const PICK_SOLID_VS = `#version 300 es
precision highp float;
layout(location = 0) in vec3 aPos;
layout(location = 1) in vec3 aPickColor;
uniform mat4 uViewProj;
out vec3 vPickColor;
void main() {
  vPickColor = aPickColor;
  gl_Position = uViewProj * vec4(aPos, 1.0);
}
`;

const PICK_RIBBON_VS = `#version 300 es
precision highp float;
layout(location = 0) in vec3 aPos;
layout(location = 1) in vec3 aTangent;
layout(location = 2) in vec3 aPickColor;
layout(location = 3) in vec2 aSideWidth;
uniform mat4 uViewProj;
uniform vec3 uEyePos;
uniform float uWidthMul;
out vec3 vPickColor;
void main() {
  vec3 viewDir = normalize(uEyePos - aPos);
  vec3 tang = normalize(aTangent);
  vec3 sideDir = cross(tang, viewDir);
  if (length(sideDir) < 1e-4) {
    sideDir = cross(tang, vec3(0.0, 1.0, 0.0));
    if (length(sideDir) < 1e-4) sideDir = vec3(1.0, 0.0, 0.0);
  }
  sideDir = normalize(sideDir);
  vec3 worldPos = aPos + sideDir * aSideWidth.x * (aSideWidth.y * uWidthMul);
  vPickColor = aPickColor;
  gl_Position = uViewProj * vec4(worldPos, 1.0);
}
`;

const PICK_FS = `#version 300 es
precision highp float;
in vec3 vPickColor;
out vec4 fragColor;
void main() {
  fragColor = vec4(vPickColor, 1.0);
}
`;

function compileShader(gl, type, src) {
  const s = gl.createShader(type);
  if (!s) return null;
  gl.shaderSource(s, src);
  gl.compileShader(s);
  if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) {
    console.error('[view_mesh3d shader compile]', gl.getShaderInfoLog(s));
    gl.deleteShader(s);
    return null;
  }
  return s;
}

function linkProgram(gl, vsSrc, fsSrc) {
  const vs = compileShader(gl, gl.VERTEX_SHADER, vsSrc);
  const fs = compileShader(gl, gl.FRAGMENT_SHADER, fsSrc);
  if (!vs || !fs) return null;
  const prog = gl.createProgram();
  gl.attachShader(prog, vs);
  gl.attachShader(prog, fs);
  gl.linkProgram(prog);
  gl.deleteShader(vs);
  gl.deleteShader(fs);
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
    console.error('[view_mesh3d program link]', gl.getProgramInfoLog(prog));
    gl.deleteProgram(prog);
    return null;
  }
  return prog;
}





class DynamicFloatList {
  constructor(initialCap = 4096) {
    this.data = new Float32Array(initialCap);
    this.len = 0;
  }

  _ensure(extra) {
    if (this.len + extra <= this.data.length) return;
    let next = this.data.length * 2;
    while (next < this.len + extra) next *= 2;
    const grown = new Float32Array(next);
    grown.set(this.data.subarray(0, this.len), 0);
    this.data = grown;
  }

  push3(a, b, c) {
    this._ensure(3);
    this.data[this.len++] = a;
    this.data[this.len++] = b;
    this.data[this.len++] = c;
  }

  push6(a, b, c, d, e, f) {
    this._ensure(6);
    this.data[this.len++] = a;
    this.data[this.len++] = b;
    this.data[this.len++] = c;
    this.data[this.len++] = d;
    this.data[this.len++] = e;
    this.data[this.len++] = f;
  }

  push7(a, b, c, d, e, f, g) {
    this._ensure(7);
    this.data[this.len++] = a;
    this.data[this.len++] = b;
    this.data[this.len++] = c;
    this.data[this.len++] = d;
    this.data[this.len++] = e;
    this.data[this.len++] = f;
    this.data[this.len++] = g;
  }

  push11(a, b, c, d, e, f, g, h, i, j, k) {
    this._ensure(11);
    this.data[this.len++] = a;
    this.data[this.len++] = b;
    this.data[this.len++] = c;
    this.data[this.len++] = d;
    this.data[this.len++] = e;
    this.data[this.len++] = f;
    this.data[this.len++] = g;
    this.data[this.len++] = h;
    this.data[this.len++] = i;
    this.data[this.len++] = j;
    this.data[this.len++] = k;
  }

  push12(a, b, c, d, e, f, g, h, i, j, k, l) {
    this._ensure(12);
    const arr = this.data;
    let o = this.len;
    arr[o++] = a; arr[o++] = b; arr[o++] = c;
    arr[o++] = d; arr[o++] = e; arr[o++] = f;
    arr[o++] = g; arr[o++] = h; arr[o++] = i;
    arr[o++] = j; arr[o++] = k; arr[o++] = l;
    this.len = o;
  }

  push13(a, b, c, d, e, f, g, h, i, j, k, l, m) {
    this._ensure(13);
    this.data[this.len++] = a;
    this.data[this.len++] = b;
    this.data[this.len++] = c;
    this.data[this.len++] = d;
    this.data[this.len++] = e;
    this.data[this.len++] = f;
    this.data[this.len++] = g;
    this.data[this.len++] = h;
    this.data[this.len++] = i;
    this.data[this.len++] = j;
    this.data[this.len++] = k;
    this.data[this.len++] = l;
    this.data[this.len++] = m;
  }

  push17(v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, v10, v11, v12, v13, v14, v15, v16) {
    this._ensure(17);
    const d = this.data;
    let o = this.len;
    d[o++] = v0; d[o++] = v1; d[o++] = v2;
    d[o++] = v3; d[o++] = v4; d[o++] = v5;
    d[o++] = v6; d[o++] = v7; d[o++] = v8;
    d[o++] = v9; d[o++] = v10; d[o++] = v11; d[o++] = v12;
    d[o++] = v13; d[o++] = v14; d[o++] = v15; d[o++] = v16;
    this.len = o;
  }

  view() {
    return this.data.subarray(0, this.len);
  }
}

function computeTriNormal(a, b, c) {
  const ux = b[0] - a[0];
  const uy = b[1] - a[1];
  const uz = b[2] - a[2];
  const vx = c[0] - a[0];
  const vy = c[1] - a[1];
  const vz = c[2] - a[2];
  const nx = uy * vz - uz * vy;
  const ny = uz * vx - ux * vz;
  const nz = ux * vy - uy * vx;
  const len = Math.hypot(nx, ny, nz) || 1;
  return [nx / len, ny / len, nz / len];
}

const COMPONENT_FORMS = Object.freeze({
  data: 'storage',
  docs: 'folio',
  domain: 'assembly',
  governance: 'record',
  interface: 'gateway',
  surface: 'panel',
  test: 'test-fixture',
  tooling: 'tooling',
  verification: 'test-fixture',
});

export function workspaceComponentForm(layer) {
  return Object.hasOwn(COMPONENT_FORMS, layer) ? COMPONENT_FORMS[layer] : 'module';
}




export const WORKSPACE_SEMANTIC_SILHOUETTES = Object.freeze({
  formation: Object.freeze({
    kind: 'formation',
    silhouette: 'faceted-containment-shell',
    channel: 'shell',
    pickChannel: 'pickShell',
    colorIndependent: true,
  }),
  dependency: Object.freeze({
    kind: 'dependency',
    silhouette: 'directed-tapered-ribbon',
    channel: 'ribbon',
    pickChannel: 'pickRibbon',
    colorIndependent: true,
  }),
  cyclic_group: Object.freeze({
    kind: 'cyclic_group',
    silhouette: 'closed-toroidal-loop',
    channel: 'ribbon',
    pickChannel: 'pickRibbon',
    colorIndependent: true,
  }),
  governance_binding: Object.freeze({
    kind: 'governance_binding',
    silhouette: 'anchored-keystone-arch',
    channel: 'ribbon',
    pickChannel: 'pickRibbon',
    colorIndependent: true,
  }),
  historical_delta: Object.freeze({
    kind: 'historical_delta',
    silhouette: 'paired-revision-monolith',
    channel: 'solid',
    pickChannel: 'pickSolid',
    colorIndependent: true,
  }),
});

export function describeWorkspaceSemanticGeometry(entity) {
  const raw = entity && typeof entity === 'object' ? entity : {};
  const kind = String(raw.kind || 'component').trim().toLowerCase();
  if (Object.hasOwn(WORKSPACE_SEMANTIC_SILHOUETTES, kind)) {
    return WORKSPACE_SEMANTIC_SILHOUETTES[kind];
  }
  const form = workspaceComponentForm(typeof raw.layer === 'string' ? raw.layer.trim().toLowerCase() : '');
  return Object.freeze({
    kind: 'component',
    form,
    silhouette: form === 'module' ? 'neutral-chamfered-module' : `component-${form}`,
    channel: 'solid',
    pickChannel: 'pickSolid',
    colorIndependent: true,
  });
}


export const GPU_RENDER_STABILITY_BUDGET = Object.freeze({
  maxSolidVertices: 262144,
  maxRibbonSegments: 32768,
  maxVisibleLabels: 48,
  targetFrameBudgetMs: 16.6,
});

export function computePerceptualLODTier({ distance = 18, componentCount = 0, reducedMotion = false } = {}) {
  const d = Number.isFinite(distance) && distance > 0 ? distance : 18;
  const n = Math.max(0, Number(componentCount) || 0);
  const tier = d <= 10 ? 'detail' : (d <= 28 ? 'structural' : 'overview');
  const maxLabels = tier === 'detail' ? 48 : (tier === 'structural' ? 24 : 12);
  const ribbonOpacityScale = tier === 'overview' && n > 120 ? 0.55 : 1.0;
  return Object.freeze({
    tier,
    max_labels: Math.min(maxLabels, GPU_RENDER_STABILITY_BUDGET.maxVisibleLabels),
    ribbon_opacity_scale: ribbonOpacityScale,
    instant_camera_settle: Boolean(reducedMotion),
    preserves_picking: true,
  });
}



export const MULTISCALE_LEVELS = Object.freeze(['estate', 'formation', 'component', 'dependency']);

export function createMultiscaleTraversalStack({ repoKey = '', revision = '' } = {}) {
  let scopeRepo = String(repoKey || '');
  let scopeRev = String(revision || '');
  let frames = [];

  function clonePose(pose) {
    const p = pose && typeof pose === 'object' ? pose : {};
    return Object.freeze({
      theta: Number(p.theta) || 0,
      phi: Number(p.phi) || 0,
      distance: Number(p.distance) || 18,
      target: Object.freeze(Array.isArray(p.target) && p.target.length === 3 ? p.target.map(Number) : [0, 0, 0]),
    });
  }

  return {
    push({ level, subjectId, returnPose }) {
      const lvl = MULTISCALE_LEVELS.includes(level) ? level : 'component';
      const entry = Object.freeze({
        level: lvl,
        subject_id: String(subjectId || ''),
        repo: scopeRepo,
        revision: scopeRev,
        return_pose: clonePose(returnPose),
      });
      frames.push(entry);
      return entry;
    },
    stepBack() {
      return frames.length > 0 ? frames.pop() : null;
    },
    returnToRoot() {
      const root = frames.length > 0 ? frames[0] : null;
      frames = [];
      return root;
    },
    resetScope({ repoKey: nextRepo = '', revision: nextRev = '' } = {}) {
      if (String(nextRepo) !== scopeRepo || String(nextRev) !== scopeRev) {
        scopeRepo = String(nextRepo);
        scopeRev = String(nextRev);
        frames = [];
      }
    },
    depth() { return frames.length; },
    breadcrumbs() { return frames.map((f) => ({ level: f.level, subject_id: f.subject_id })); },
  };
}



export const SPATIAL_INPUT_MODALITIES = Object.freeze(['pointer', 'keyboard', 'tracked_hand', 'six_axis']);
export const SPATIAL_MANIPULATION_VERBS = Object.freeze([
  'focus', 'acquire', 'translate', 'rotate', 'scale', 'section', 'pin', 'release', 'cancel', 'undo',
]);

export function createSpatialInputRouter() {
  let activeSubject = '';
  let activeDevice = 'pointer';
  const history = [];

  return {
    dispatch({ device = 'pointer', verb = 'focus', subjectId = '', vector = [0, 0, 0] } = {}) {
      const mod = SPATIAL_INPUT_MODALITIES.includes(device) ? device : null;
      const act = SPATIAL_MANIPULATION_VERBS.includes(verb) ? verb : null;
      if (!mod || !act) {
        return Object.freeze({ accepted: false, reason: !mod ? 'unsupported_device' : 'unsupported_verb', governance_authority: 'none' });
      }
      if (subjectId) activeSubject = String(subjectId);
      activeDevice = mod;
      if (act === 'cancel') {
        return Object.freeze({ accepted: true, device: mod, verb: act, subject_id: activeSubject, cancelled: true, governance_authority: 'none' });
      }
      if (act === 'undo') {
        const reverted = history.pop() || null;
        return Object.freeze({ accepted: true, device: mod, verb: act, subject_id: activeSubject, reverted, governance_authority: 'none' });
      }
      const frame = Object.freeze({
        accepted: true,
        device: mod,
        verb: act,
        subject_id: activeSubject,
        vector: Object.freeze(Array.isArray(vector) && vector.length === 3 ? vector.map(Number) : [0, 0, 0]),
        governance_authority: 'none',
      });
      if (act === 'translate' || act === 'rotate' || act === 'scale' || act === 'section' || act === 'pin') {
        history.push(frame);
      }
      return frame;
    },
    getState() {
      return Object.freeze({ active_subject: activeSubject, active_device: activeDevice, undo_depth: history.length });
    },
  };
}




export const BCI_ALLOWED_DISCRETE_COMMANDS = Object.freeze(['toggle_revision_compare']);

export function createDiscreteBCIComparisonGate({ enabled = false, minConfidence = 0.85, cooldownMs = 1500 } = {}) {
  let isEnabled = Boolean(enabled);
  let lastTriggerMs = -Infinity;
  let comparisonActive = false;

  return {
    setEnabled(flag) { isEnabled = Boolean(flag); },
    evaluate({ command = '', confidence = 0, timestampMs = 0 } = {}) {
      if (!isEnabled) return Object.freeze({ admitted: false, reason: 'opt_in_disabled', reversible: true, governance_authority: 'none' });
      const cmd = String(command || '').trim().toLowerCase();
      if (!BCI_ALLOWED_DISCRETE_COMMANDS.includes(cmd)) {
        return Object.freeze({ admitted: false, reason: 'command_not_reversible_comparison', reversible: false, governance_authority: 'none' });
      }
      if (!(typeof confidence === 'number' && Number.isFinite(confidence) && confidence >= minConfidence)) {
        return Object.freeze({ admitted: false, reason: 'below_confidence_threshold', reversible: true, governance_authority: 'none' });
      }
      if (timestampMs - lastTriggerMs < cooldownMs) {
        return Object.freeze({ admitted: false, reason: 'refractory_cooldown', reversible: true, governance_authority: 'none' });
      }
      lastTriggerMs = timestampMs;
      comparisonActive = !comparisonActive;
      return Object.freeze({
        admitted: true,
        command: cmd,
        comparison_active: comparisonActive,
        reversible: true,
        telemetry_stored: false,
        governance_authority: 'none',
      });
    },
  };
}

function createSceneGeometryBuilder(isLight = false) {
  const solid = new DynamicFloatList(16384);
  const shell = new DynamicFloatList(16384);
  const ribbon = new DynamicFloatList(16384);
  const lines = new DynamicFloatList(16384);
  const glow = new DynamicFloatList(8192);
  const pickShell = new DynamicFloatList(8192);
  const pickSolid = new DynamicFloatList(16384);
  const pickRibbon = new DynamicFloatList(16384);

  function addGlowSprite(pos, worldRadius, color, mode = 0, alpha = 0.62, phase = 0) {
    const [x, y, z] = pos;
    const [r, g, b] = color;
    const sz = Math.max(0.04, worldRadius);

    glow.push12(x, y, z, -1, -1, sz, r, g, b, mode, alpha, phase);
    glow.push12(x, y, z, 1, -1, sz, r, g, b, mode, alpha, phase);
    glow.push12(x, y, z, 1, 1, sz, r, g, b, mode, alpha, phase);
    glow.push12(x, y, z, -1, -1, sz, r, g, b, mode, alpha, phase);
    glow.push12(x, y, z, 1, 1, sz, r, g, b, mode, alpha, phase);
    glow.push12(x, y, z, -1, 1, sz, r, g, b, mode, alpha, phase);
  }

  function addTiltedRing(cx, cy, cz, radius, tiltX, tiltZ, segments, rgb, alpha) {
    const cX = Math.cos(tiltX), sX = Math.sin(tiltX);
    const cZ = Math.cos(tiltZ), sZ = Math.sin(tiltZ);
    const pt = (ang) => {
      const lx = Math.cos(ang) * radius;
      const lz = Math.sin(ang) * radius;

      const y1 = -lz * sX;
      const z1 = lz * cX;
      const x2 = lx * cZ - y1 * sZ;
      const y2 = lx * sZ + y1 * cZ;
      return [cx + x2, cy + y2, cz + z1];
    };
    for (let i = 0; i < segments; i++) {
      addLine(pt((i / segments) * Math.PI * 2), pt(((i + 1) / segments) * Math.PI * 2), rgb, alpha);
    }
  }

  function pushSolidTri(a, b, c, color, meta, pickRgb = null, pickTarget = pickSolid) {
    const n = computeTriNormal(a, b, c);
    solid.push13(a[0], a[1], a[2], n[0], n[1], n[2], color[0], color[1], color[2], meta[0], meta[1], meta[2], meta[3]);
    solid.push13(b[0], b[1], b[2], n[0], n[1], n[2], color[0], color[1], color[2], meta[0], meta[1], meta[2], meta[3]);
    solid.push13(c[0], c[1], c[2], n[0], n[1], n[2], color[0], color[1], color[2], meta[0], meta[1], meta[2], meta[3]);
    if (pickRgb) {
      pickTarget.push6(a[0], a[1], a[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      pickTarget.push6(b[0], b[1], b[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      pickTarget.push6(c[0], c[1], c[2], pickRgb[0], pickRgb[1], pickRgb[2]);
    }
  }

  function pushSmoothSolidTri(a, b, c, na, nb, nc, ca, cb, cc, metaA, metaB, metaC, pickRgb = null, pickTarget = pickSolid) {
    solid.push13(a[0], a[1], a[2], na[0], na[1], na[2], ca[0], ca[1], ca[2], metaA[0], metaA[1], metaA[2], metaA[3]);
    solid.push13(b[0], b[1], b[2], nb[0], nb[1], nb[2], cb[0], cb[1], cb[2], metaB[0], metaB[1], metaB[2], metaB[3]);
    solid.push13(c[0], c[1], c[2], nc[0], nc[1], nc[2], cc[0], cc[1], cc[2], metaC[0], metaC[1], metaC[2], metaC[3]);
    if (pickRgb) {
      pickTarget.push6(a[0], a[1], a[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      pickTarget.push6(b[0], b[1], b[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      pickTarget.push6(c[0], c[1], c[2], pickRgb[0], pickRgb[1], pickRgb[2]);
    }
  }

  function addGlassPlaneXZ(minX, maxX, minZ, maxZ, y, color, alpha, highlight = 0, pickId = 0) {
    const p00 = [minX, y, minZ];
    const p10 = [maxX, y, minZ];
    const p11 = [maxX, y, maxZ];
    const p01 = [minX, y, maxZ];
    const pushV = (p) => {
      shell.push13(p[0], p[1], p[2], 0, 1, 0, color[0], color[1], color[2], 0.02, 0.0, alpha, highlight);
    };
    pushV(p00); pushV(p01); pushV(p11);
    pushV(p00); pushV(p11); pushV(p10);
    if (pickId) {
      const pickRgb = encodePickRgb(pickId);
      pickShell.push6(p00[0], p00[1], p00[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      pickShell.push6(p01[0], p01[1], p01[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      pickShell.push6(p11[0], p11[1], p11[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      pickShell.push6(p00[0], p00[1], p00[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      pickShell.push6(p11[0], p11[1], p11[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      pickShell.push6(p10[0], p10[1], p10[2], pickRgb[0], pickRgb[1], pickRgb[2]);
    }
  }

  function addGlassDiscXZ(cx, cy, cz, radius, segments, color, alpha, highlight = 0, pickId = 0) {
    const pickRgb = pickId ? encodePickRgb(pickId) : null;
    const center = [cx, cy, cz];
    for (let i = 0; i < segments; i++) {
      const a0 = (i / segments) * Math.PI * 2;
      const a1 = ((i + 1) / segments) * Math.PI * 2;
      const p0 = [cx + Math.cos(a0) * radius, cy, cz + Math.sin(a0) * radius];
      const p1 = [cx + Math.cos(a1) * radius, cy, cz + Math.sin(a1) * radius];
      shell.push13(center[0], center[1], center[2], 0, 1, 0, color[0], color[1], color[2], 0.02, 0.0, alpha, highlight);
      shell.push13(p1[0], p1[1], p1[2], 0, 1, 0, color[0], color[1], color[2], 0.02, 0.0, alpha, highlight);
      shell.push13(p0[0], p0[1], p0[2], 0, 1, 0, color[0], color[1], color[2], 0.02, 0.0, alpha, highlight);
      if (pickRgb) {
        pickShell.push6(center[0], center[1], center[2], pickRgb[0], pickRgb[1], pickRgb[2]);
        pickShell.push6(p1[0], p1[1], p1[2], pickRgb[0], pickRgb[1], pickRgb[2]);
        pickShell.push6(p0[0], p0[1], p0[2], pickRgb[0], pickRgb[1], pickRgb[2]);
      }
    }
  }

  function addCylinderSpire(pos, rBot, rTop, height, color, meta, pickId = 0) {
    const [x, y, z] = pos;
    const sides = 12;
    const pickRgb = pickId ? encodePickRgb(pickId) : null;
    const topCenter = [x, y + height, z];
    const crownCol = mixRgb(color, [0.95, 0.98, 1.0], 0.16);
    for (let i = 0; i < sides; i++) {
      const a0 = (i / sides) * Math.PI * 2;
      const a1 = ((i + 1) / sides) * Math.PI * 2;
      const c0 = Math.cos(a0), s0 = Math.sin(a0);
      const c1 = Math.cos(a1), s1 = Math.sin(a1);
      const b0 = [x + rBot * c0, y, z + rBot * s0];
      const b1 = [x + rBot * c1, y, z + rBot * s1];
      const t0 = [x + rTop * c0, y + height, z + rTop * s0];
      const t1 = [x + rTop * c1, y + height, z + rTop * s1];
      pushSolidTri(b0, b1, t1, color, meta, pickRgb);
      pushSolidTri(b0, t1, t0, color, meta, pickRgb);
      pushSolidTri(topCenter, t0, t1, crownCol, meta, pickRgb);
    }
  }

  function pushPickOnlyTri(a, b, c, pickRgb, pickTarget = pickSolid) {
    if (!pickRgb) return;
    pickTarget.push6(a[0], a[1], a[2], pickRgb[0], pickRgb[1], pickRgb[2]);
    pickTarget.push6(b[0], b[1], b[2], pickRgb[0], pickRgb[1], pickRgb[2]);
    pickTarget.push6(c[0], c[1], c[2], pickRgb[0], pickRgb[1], pickRgb[2]);
  }

  function addLine(a, b, rgb, alpha) {
    lines.push7(a[0], a[1], a[2], rgb[0], rgb[1], rgb[2], alpha);
    lines.push7(b[0], b[1], b[2], rgb[0], rgb[1], rgb[2], alpha);
  }

  function addRingXZ(cx, cy, cz, radius, segments, rgb, alpha) {
    for (let i = 0; i < segments; i++) {
      const a0 = (i / segments) * Math.PI * 2;
      const a1 = ((i + 1) / segments) * Math.PI * 2;
      addLine(
        [cx + Math.cos(a0) * radius, cy, cz + Math.sin(a0) * radius],
        [cx + Math.cos(a1) * radius, cy, cz + Math.sin(a1) * radius],
        rgb,
        alpha,
      );
    }
  }

  function addPolyRingXZ(ring2D, y, rgb, alpha) {
    const n = ring2D.length;
    if (n < 3) return;
    for (let i = 0; i < n; i++) {
      const a = ring2D[i];
      const b = ring2D[(i + 1) % n];
      addLine([a[0], y, a[1]], [b[0], y, b[1]], rgb, alpha);
    }
  }

  function addBox(pos, size, color, meta, pickId, wireAlpha = null) {
    const [x, y, z] = pos;
    const [w, h, d] = size;
    const points = [
      [x - w, y, z - d], [x + w, y, z - d], [x + w, y, z + d], [x - w, y, z + d],
      [x - w, y + h, z - d], [x + w, y + h, z - d],
      [x + w, y + h, z + d], [x - w, y + h, z + d],
    ];
    const faces = [[0, 1, 2, 3], [4, 7, 6, 5], [0, 4, 5, 1], [3, 2, 6, 7], [0, 3, 7, 4], [1, 5, 6, 2]];
    const pickRgb = pickId ? encodePickRgb(pickId) : null;
    if (wireAlpha !== null) {
      for (let i = 0; i < 4; i++) {
        const next = (i + 1) % 4;
        addLine(points[i], points[next], color, wireAlpha);
        addLine(points[i + 4], points[next + 4], color, wireAlpha);
        addLine(points[i], points[i + 4], color, wireAlpha);
      }
      for (const [a, b, c, d] of faces) {
        pushPickOnlyTri(points[a], points[b], points[c], pickRgb);
        pushPickOnlyTri(points[a], points[c], points[d], pickRgb);
      }
      return;
    }

    const bev = Math.min(w, d, h * 0.45) * 0.14;
    if (bev > 0.004 && h > bev * 2.2) {
      const bw = Math.max(w * 0.5, w - bev);
      const bd = Math.max(d * 0.5, d - bev);
      const by = y + h - bev;
      const b0 = [x - w, y, z - d];
      const b1 = [x + w, y, z - d];
      const b2 = [x + w, y, z + d];
      const b3 = [x - w, y, z + d];
      const m0 = [x - w, by, z - d];
      const m1 = [x + w, by, z - d];
      const m2 = [x + w, by, z + d];
      const m3 = [x - w, by, z + d];
      const t0 = [x - bw, y + h, z - bd];
      const t1 = [x + bw, y + h, z - bd];
      const t2 = [x + bw, y + h, z + bd];
      const t3 = [x - bw, y + h, z + bd];
      const pushQuad = (q0, q1, q2, q3, qCol = color) => {
        pushSolidTri(q0, q1, q2, qCol, meta, pickRgb);
        pushSolidTri(q0, q2, q3, qCol, meta, pickRgb);
      };
      const bevelCol = mixRgb(color, [0.92, 0.96, 1.0], 0.14);

      pushQuad(b0, b1, b2, b3, color);
      pushQuad(t0, t3, t2, t1, color);

      pushQuad(b0, m0, m1, b1, color);
      pushQuad(b3, b2, m2, m3, color);
      pushQuad(b0, b3, m3, m0, color);
      pushQuad(b1, m1, m2, b2, color);

      pushQuad(m0, t0, t1, m1, bevelCol);
      pushQuad(m3, m2, t2, t3, bevelCol);
      pushQuad(m0, m3, t3, t0, bevelCol);
      pushQuad(m1, t1, t2, m2, bevelCol);
      return;
    }
    for (const [a, b, c, d] of faces) {
      pushSolidTri(points[a], points[b], points[c], color, meta, pickRgb);
      pushSolidTri(points[a], points[c], points[d], color, meta, pickRgb);
    }
  }

  function addStorageTier(pos, radius, height, color, meta, pickId, wireAlpha) {
    const [x, y, z] = pos;
    const sides = 20;
    const pickRgb = pickId ? encodePickRgb(pickId) : null;
    const bev = Math.min(radius * 0.12, height * 0.22);
    const rTop = wireAlpha === null && bev > 0.003 ? Math.max(radius * 0.65, radius - bev) : radius;
    const yShoulder = wireAlpha === null && bev > 0.003 ? y + height - bev : y + height;
    const ring = Array.from({ length: sides }, (_, index) => {
      const angle = 2 * Math.PI * index / sides;
      const ca = Math.cos(angle);
      const sa = Math.sin(angle);
      return {
        b: [x + radius * ca, y, z + radius * sa],
        m: [x + radius * ca, yShoulder, z + radius * sa],
        t: [x + rTop * ca, y + height, z + rTop * sa],
        n: [ca, 0, sa],
      };
    });
    const topCenter = [x, y + height, z];
    const bottomCenter = [x, y, z];
    const bevelCol = mixRgb(color, [0.92, 0.96, 1.0], 0.14);
    for (let i = 0; i < sides; i++) {
      const a = ring[i];
      const b = ring[(i + 1) % sides];
      if (wireAlpha !== null) {
        addLine(a.b, b.b, color, wireAlpha);
        addLine(a.t, b.t, color, wireAlpha);
        addLine(a.b, a.t, color, wireAlpha);
        pushPickOnlyTri(a.b, a.t, b.t, pickRgb);
        pushPickOnlyTri(a.b, b.t, b.b, pickRgb);
        pushPickOnlyTri(a.t, topCenter, b.t, pickRgb);
        pushPickOnlyTri(a.b, b.b, bottomCenter, pickRgb);
      } else {

        const pushVert = (p, n, col) => {
          solid.push13(p[0], p[1], p[2], n[0], n[1], n[2], col[0], col[1], col[2], meta[0], meta[1], meta[2], meta[3]);
          if (pickRgb) pickSolid.push6(p[0], p[1], p[2], pickRgb[0], pickRgb[1], pickRgb[2]);
        };
        pushVert(a.b, a.n, color); pushVert(a.m, a.n, color); pushVert(b.m, b.n, color);
        pushVert(a.b, a.n, color); pushVert(b.m, b.n, color); pushVert(b.b, b.n, color);
        if (yShoulder < y + height - 1e-4) {
          const na = [a.n[0] * 0.707, 0.707, a.n[2] * 0.707];
          const nb = [b.n[0] * 0.707, 0.707, b.n[2] * 0.707];
          pushVert(a.m, na, bevelCol); pushVert(a.t, na, bevelCol); pushVert(b.t, nb, bevelCol);
          pushVert(a.m, na, bevelCol); pushVert(b.t, nb, bevelCol); pushVert(b.m, nb, bevelCol);
        }
        pushSolidTri(a.t, topCenter, b.t, color, meta, pickRgb);
        pushSolidTri(a.b, b.b, bottomCenter, color, meta, pickRgb);
      }
    }
  }

  function addComponentForm(form, pos, radius, height, color, meta, pickId, wireAlpha = null) {
    const [x, y, z] = pos;
    const crown = wireAlpha === null
      ? (isLight ? mixRgb(color, [0.98, 0.99, 1.0], 0.24) : mixRgb(color, [0.94, 0.98, 1.0], 0.34))
      : color;
    const plinth = wireAlpha === null
      ? (isLight ? mixRgb(color, [0.76, 0.79, 0.84], 0.48) : mixRgb(color, [0.05, 0.08, 0.14], 0.56))
      : color;
    const body = wireAlpha === null
      ? (isLight ? mixRgb(color, [0.90, 0.91, 0.93], 0.12) : mixRgb(color, [0.14, 0.22, 0.34], 0.16))
      : color;
    const collarMeta = [Math.min(0.68, (meta[0] || 0) + 0.28), Math.min(1.0, (meta[1] || 0) + 0.25), meta[2] ?? 1.0, meta[3] ?? 0];

    if (wireAlpha === null) {
      const aoCol = isLight ? [0.68, 0.69, 0.72] : [0.015, 0.025, 0.055];
      addStorageTier([x, y - 0.012, z], radius * 1.12, 0.016, aoCol, [0.0, 0.08, 0.85, 0.0], 0);
    }
    const p = (dx, dy, dz) => [x + radius * dx, y + height * dy, z + radius * dz];
    const block = (dx, dy, dz, w, h, d, tint = body, m = meta) => {
      addBox(p(dx, dy, dz), [radius * w, height * h, radius * d], tint, m, pickId, wireAlpha);
    };
    switch (form) {
      case 'gateway':

        block(0, 0, 0, 0.96, 0.14, 0.78, plinth);
        block(0, 0.14, 0, 0.88, 0.05, 0.70, crown, collarMeta);
        block(-0.56, 0.19, 0, 0.22, 0.58, 0.42, body);
        block(0.56, 0.19, 0, 0.22, 0.58, 0.42, body);
        block(0, 0.77, 0, 0.86, 0.18, 0.50, crown, collarMeta);
        break;
      case 'storage':

        addStorageTier(p(0, 0, 0), radius * 0.90, height * 0.18, plinth, meta, pickId, wireAlpha);
        addStorageTier(p(0, 0.18, 0), radius * 0.62, height * 0.07, crown, collarMeta, pickId, wireAlpha);
        addStorageTier(p(0, 0.25, 0), radius * 0.84, height * 0.26, body, meta, pickId, wireAlpha);
        addStorageTier(p(0, 0.51, 0), radius * 0.56, height * 0.07, crown, collarMeta, pickId, wireAlpha);
        addStorageTier(p(0, 0.58, 0), radius * 0.78, height * 0.24, crown, meta, pickId, wireAlpha);
        break;
      case 'panel':

        block(0, 0, 0, 0.86, 0.13, 0.60, plinth);
        block(0, 0.13, 0, 0.42, 0.07, 0.36, crown, collarMeta);
        block(0, 0.20, 0, 0.88, 0.64, 0.26, body);
        block(0, 0.84, 0, 0.82, 0.08, 0.22, crown, collarMeta);
        break;
      case 'record':

        block(0, 0, 0, 0.88, 0.16, 0.72, plinth);
        block(0, 0.16, 0, 0.76, 0.05, 0.62, crown, collarMeta);
        block(0.10, 0.21, 0, 0.62, 0.62, 0.52, body);
        block(-0.52, 0.21, 0, 0.16, 0.72, 0.54, crown, collarMeta);
        break;
      case 'folio':

        block(-0.10, 0, 0.10, 0.84, 0.18, 0.62, plinth);
        block(0, 0.24, 0, 0.80, 0.18, 0.58, body);
        block(0.10, 0.48, -0.10, 0.76, 0.19, 0.54, crown, collarMeta);
        break;
      case 'test-fixture':

        block(0, 0, 0, 0.90, 0.15, 0.76, plinth);
        block(0, 0.15, 0, 0.78, 0.05, 0.66, crown, collarMeta);
        block(-0.24, 0.20, 0, 0.36, 0.64, 0.44, body);
        block(0.36, 0.20, 0, 0.24, 0.42, 0.36, body);
        block(-0.24, 0.84, 0, 0.32, 0.10, 0.38, crown, collarMeta);
        break;
      case 'tooling':

        block(0, 0, 0, 0.90, 0.20, 0.70, plinth);
        block(0, 0.20, 0, 0.74, 0.40, 0.56, body);
        block(-0.28, 0.60, 0, 0.20, 0.22, 0.28, crown, collarMeta);
        block(0.28, 0.60, 0, 0.20, 0.22, 0.28, crown, collarMeta);
        break;
      case 'assembly':

        block(0, 0, 0, 0.90, 0.15, 0.74, plinth);
        block(-0.20, 0.15, 0, 0.50, 0.56, 0.58, body);
        block(0.42, 0.15, 0, 0.28, 0.36, 0.44, body);
        block(-0.20, 0.71, 0, 0.44, 0.14, 0.50, crown, collarMeta);
        break;
      default:

        block(0, 0, 0, 0.88, 0.16, 0.74, plinth);
        block(0, 0.16, 0, 0.78, 0.06, 0.66, crown, collarMeta);
        block(0, 0.22, 0, 0.72, 0.54, 0.60, body);
        block(0, 0.76, 0, 0.64, 0.12, 0.52, crown, collarMeta);
    }
  }

  function addRevisionPair(pos, radius, height, color, meta, pickId) {
    const [x, y, z] = pos;
    addBox([x - radius * 0.37, y - height * 0.32, z + radius * 0.2],
      [radius, height * 0.22, radius * 0.65], mixRgb(color, [0.18, 0.23, 0.30], 0.45), meta, pickId);
    addBox([x + radius * 0.32, y + height * 0.05, z - radius * 0.2],
      [radius, height * 0.22, radius * 0.65], color, meta, pickId);
  }




  function addFormationShell(centroid, hull2D, baseY, crownY, color, baseAlpha, highlight, pickId) {
    const [cx, , cz] = centroid;
    const rawHull = hull2D && hull2D.length >= 3
      ? hull2D
      : Array.from({ length: 12 }, (_, i) => {
          const a = (i / 12) * Math.PI * 2;
          return [cx + Math.cos(a) * 2.1, cz + Math.sin(a) * 2.1];
        });

    const paddedHull = rawHull.map(([x, z]) => {
      const dx = x - cx;
      const dz = z - cz;
      const d = Math.hypot(dx, dz) || 1;
      const pad = 0.42;
      return [cx + dx * ((d + pad) / d), cz + dz * ((d + pad) / d)];
    });
    const smoothed = smoothClosedPolygonChaikin(paddedHull, 2);
    const nSeg = smoothed.length;
    if (nSeg < 3) return;

    let signedArea = 0;
    for (let i = 0; i < nSeg; i++) {
      const a = smoothed[i];
      const c = smoothed[(i + 1) % nSeg];
      signedArea += a[0] * c[1] - c[0] * a[1];
    }
    if (signedArea < 0) smoothed.reverse();
    const pickRgb = pickId ? encodePickRgb(pickId) : null;


    const polyMeta = smoothed.map((pt, i) => {
      const prev = smoothed[(i - 1 + nSeg) % nSeg];
      const next = smoothed[(i + 1) % nSeg];
      const tx = next[0] - prev[0];
      const tz = next[1] - prev[1];
      const tLen = Math.hypot(tx, tz) || 1;

      const nx = tz / tLen;
      const nz = -tx / tLen;
      const dx = pt[0] - cx;
      const dz = pt[1] - cz;
      const rad = Math.hypot(dx, dz) || 1;
      return { dx, dz, nx, nz, rad };
    });

    const midY = 0.5 * (baseY + crownY);
    const halfH = Math.max(0.95, 0.5 * (crownY - baseY));


    const layers = [
      { scale: 1.0, yScale: 1.0, alphaMul: 1.0, emitPick: true },
    ];
    const profileRings = 14;
    const phiMax = Math.PI * 0.465;
    const superExp = 0.80;

    for (const layer of layers) {
      const layerHalfH = halfH * layer.yScale;
      const rings = [];
      for (let r = 0; r <= profileRings; r++) {
        const v = r / profileRings;
        const phi = (v - 0.5) * 2 * phiMax;
        const c = Math.max(1e-4, Math.cos(phi));
        const s = Math.sin(phi);
        const absS = Math.max(1e-4, Math.abs(s));
        const radProfile = Math.pow(c, superExp);
        const yProfile = Math.sign(s) * Math.pow(absS, superExp);
        const radialScale = layer.scale * 1.04 * radProfile;
        const y = midY + layerHalfH * yProfile;

        const dRadDPhi = -superExp * Math.pow(c, superExp - 1) * s * layer.scale * 1.04;
        const dYDPhi = superExp * Math.pow(absS, superExp - 1) * c * layerHalfH;
        const pts = [];
        const norms = [];
        for (let i = 0; i < nSeg; i++) {
          const m = polyMeta[i];
          pts.push([cx + m.dx * radialScale, y, cz + m.dz * radialScale]);
          const radialSlope = dRadDPhi * m.rad;
          const nRawX = dYDPhi * m.nx;
          const nRawY = -radialSlope;
          const nRawZ = dYDPhi * m.nz;
          const nLen = Math.hypot(nRawX, nRawY, nRawZ) || 1;
          norms.push([nRawX / nLen, nRawY / nLen, nRawZ / nLen]);
        }
        rings.push({ t: 0.05 + v * 0.90, y, pts, norms });
      }

      const nadirCenter = [cx, midY - layerHalfH, cz];
      const crownCenter = [cx, midY + layerHalfH, cz];
      const aVal = baseAlpha * layer.alphaMul;


      const botRing = rings[0];
      for (let i = 0; i < nSeg; i++) {
        const j = (i + 1) % nSeg;
        const p0 = botRing.pts[i];
        const p1 = botRing.pts[j];
        const n0 = botRing.norms[i];
        const n1 = botRing.norms[j];
        const u0 = i / nSeg;
        const u1 = (i + 1) / nSeg;
        shell.push13(p0[0], p0[1], p0[2], n0[0], n0[1], n0[2], color[0], color[1], color[2], botRing.t, u0, aVal * 0.84, highlight);
        shell.push13(p1[0], p1[1], p1[2], n1[0], n1[1], n1[2], color[0], color[1], color[2], botRing.t, u1, aVal * 0.84, highlight);
        shell.push13(nadirCenter[0], nadirCenter[1], nadirCenter[2], 0, -1, 0, color[0], color[1], color[2], 0.0, u0, aVal * 0.68, highlight);
        if (layer.emitPick && pickRgb) {
          pickShell.push6(p0[0], p0[1], p0[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          pickShell.push6(p1[0], p1[1], p1[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          pickShell.push6(nadirCenter[0], nadirCenter[1], nadirCenter[2], pickRgb[0], pickRgb[1], pickRgb[2]);
        }
      }


      for (let r = 0; r < profileRings; r++) {
        const r0 = rings[r];
        const r1 = rings[r + 1];
        for (let i = 0; i < nSeg; i++) {
          const j = (i + 1) % nSeg;
          const p00 = r0.pts[i];
          const p01 = r0.pts[j];
          const p10 = r1.pts[i];
          const p11 = r1.pts[j];
          const n00 = r0.norms[i];
          const n01 = r0.norms[j];
          const n10 = r1.norms[i];
          const n11 = r1.norms[j];
          const u0 = i / nSeg;
          const u1 = (i + 1) / nSeg;

          shell.push13(p00[0], p00[1], p00[2], n00[0], n00[1], n00[2], color[0], color[1], color[2], r0.t, u0, aVal, highlight);
          shell.push13(p10[0], p10[1], p10[2], n10[0], n10[1], n10[2], color[0], color[1], color[2], r1.t, u0, aVal, highlight);
          shell.push13(p11[0], p11[1], p11[2], n11[0], n11[1], n11[2], color[0], color[1], color[2], r1.t, u1, aVal, highlight);

          shell.push13(p00[0], p00[1], p00[2], n00[0], n00[1], n00[2], color[0], color[1], color[2], r0.t, u0, aVal, highlight);
          shell.push13(p11[0], p11[1], p11[2], n11[0], n11[1], n11[2], color[0], color[1], color[2], r1.t, u1, aVal, highlight);
          shell.push13(p01[0], p01[1], p01[2], n01[0], n01[1], n01[2], color[0], color[1], color[2], r0.t, u1, aVal, highlight);

          if (layer.emitPick && pickRgb) {
            pickShell.push6(p00[0], p00[1], p00[2], pickRgb[0], pickRgb[1], pickRgb[2]);
            pickShell.push6(p10[0], p10[1], p10[2], pickRgb[0], pickRgb[1], pickRgb[2]);
            pickShell.push6(p11[0], p11[1], p11[2], pickRgb[0], pickRgb[1], pickRgb[2]);
            pickShell.push6(p00[0], p00[1], p00[2], pickRgb[0], pickRgb[1], pickRgb[2]);
            pickShell.push6(p11[0], p11[1], p11[2], pickRgb[0], pickRgb[1], pickRgb[2]);
            pickShell.push6(p01[0], p01[1], p01[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          }
        }
      }


      const topRing = rings[profileRings];
      for (let i = 0; i < nSeg; i++) {
        const j = (i + 1) % nSeg;
        const p0 = topRing.pts[i];
        const p1 = topRing.pts[j];
        const n0 = topRing.norms[i];
        const n1 = topRing.norms[j];
        const u0 = i / nSeg;
        const u1 = (i + 1) / nSeg;
        shell.push13(p0[0], p0[1], p0[2], n0[0], n0[1], n0[2], color[0], color[1], color[2], topRing.t, u0, aVal * 0.84, highlight);
        shell.push13(crownCenter[0], crownCenter[1], crownCenter[2], 0, 1, 0, color[0], color[1], color[2], 1.0, u0, aVal * 0.68, highlight);
        shell.push13(p1[0], p1[1], p1[2], n1[0], n1[1], n1[2], color[0], color[1], color[2], topRing.t, u1, aVal * 0.84, highlight);
        if (layer.emitPick && pickRgb) {
          pickShell.push6(p0[0], p0[1], p0[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          pickShell.push6(crownCenter[0], crownCenter[1], crownCenter[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          pickShell.push6(p1[0], p1[1], p1[2], pickRgb[0], pickRgb[1], pickRgb[2]);
        }
      }
    }


    const eqOutline = smoothed.map(([x, z]) => [cx + (x - cx) * 1.045, cz + (z - cz) * 1.045]);
    const ringAlpha = highlight > 0.5 ? 0.34 : 0.24;
    addPolyRingXZ(eqOutline, midY, color, ringAlpha);
  }


  function addBezierRibbon({
    p0,
    p1,
    p2,
    p3,
    segments = 22,
    width = 0.06,
    colorStart,
    colorEnd = null,
    alpha = 0.85,
    flowSpeed = 0.45,
    dashMode = 0,
    highlight = 0,
    pickId = 0,
  }) {
    const cEnd = colorEnd || colorStart;
    const pickRgb = pickId ? encodePickRgb(pickId) : null;
    const pts = [];
    const tans = [];
    for (let i = 0; i <= segments; i++) {
      const t = i / segments;
      pts.push(evalCubicBezier(p0, p1, p2, p3, t));
      tans.push(evalCubicBezierTangent(p0, p1, p2, p3, t));
    }

    const pushVert = (p, tan, col, u, side) => {
      ribbon.push17(
        p[0], p[1], p[2],
        tan[0], tan[1], tan[2],
        col[0], col[1], col[2],
        u, side, width, alpha,
        flowSpeed, dashMode, highlight, 0,
      );
      if (pickRgb) {
        pickRibbon.push11(
          p[0], p[1], p[2],
          tan[0], tan[1], tan[2],
          pickRgb[0], pickRgb[1], pickRgb[2],
          side, width,
        );
      }
    };

    for (let i = 0; i < segments; i++) {
      const u0 = i / segments;
      const u1 = (i + 1) / segments;
      const c0 = mixRgb(colorStart, cEnd, u0);
      const c1 = mixRgb(colorStart, cEnd, u1);
      const a = pts[i];
      const b = pts[i + 1];
      const ta = tans[i];
      const tb = tans[i + 1];


      pushVert(a, ta, c0, u0, -1);
      pushVert(a, ta, c0, u0, 1);
      pushVert(b, tb, c1, u1, 1);

      pushVert(a, ta, c0, u0, -1);
      pushVert(b, tb, c1, u1, 1);
      pushVert(b, tb, c1, u1, -1);
    }
  }


  function addOrbitalBeacon(pos, radius, color, meta, pickId, ringAlpha = 0.52, opts = {}) {
    const [x, y, z] = pos;
    const r = radius * 0.96;
    const segs = opts.lowPoly ? 14 : 24;
    const rings = opts.lowPoly ? 6 : 12;
    const pickRgb = pickId ? encodePickRgb(pickId) : null;

    const topCol = mixRgb(color, [0.97, 0.995, 1.0], 0.36);
    const midCol = mixRgb(color, [0.90, 0.96, 1.0], 0.10);
    const botCol = mixRgb(color, [0.05, 0.10, 0.18], 0.42);

    const grid = [];
    for (let j = 0; j <= rings; j++) {
      const v = j / rings;
      const phi = (0.5 - v) * Math.PI;
      const cp = Math.cos(phi);
      const sp = Math.sin(phi);
      const rowCol = v < 0.5 ? mixRgb(topCol, midCol, v * 2) : mixRgb(midCol, botCol, (v - 0.5) * 2);
      const row = [];
      for (let i = 0; i < segs; i++) {
        const theta = (i / segs) * Math.PI * 2;
        const nx = cp * Math.cos(theta);
        const ny = sp;
        const nz = cp * Math.sin(theta);
        row.push({
          p: [x + nx * r, y + ny * r, z + nz * r],
          n: [nx, ny, nz],
          c: rowCol,
        });
      }
      grid.push(row);
    }

    for (let j = 0; j < rings; j++) {
      const r0 = grid[j];
      const r1 = grid[j + 1];
      for (let i = 0; i < segs; i++) {
        const ni = (i + 1) % segs;
        const a = r0[i], bV = r0[ni], c = r1[ni], d = r1[i];
        if (j > 0) {
          pushSmoothSolidTri(a.p, d.p, bV.p, a.n, d.n, bV.n, a.c, d.c, bV.c, meta, meta, meta, pickRgb);
        }
        if (j < rings - 1) {
          pushSmoothSolidTri(bV.p, d.p, c.p, bV.n, d.n, c.n, bV.c, d.c, c.c, meta, meta, meta, pickRgb);
        }
      }
    }


    const reticleR = radius * 1.66;
    const reticleCol = mixRgb(color, [0.92, 0.98, 1.0], 0.42);
    addRingXZ(x, y, z, reticleR, 28, reticleCol, ringAlpha);
    if (!opts.noTiltGimbal) {
      const tiltPhase = opts.phase || 0;
      addTiltedRing(x, y, z, radius * 1.38, 0.54, tiltPhase * 1.4, 24, mixRgb(color, [0.96, 0.99, 1.0], 0.52), ringAlpha * 0.85);
    }
    const tickIn = reticleR * 0.84;
    const tickOut = reticleR * 1.18;
    for (let k = 0; k < 4; k++) {
      const a = k * Math.PI * 0.5;
      const ca = Math.cos(a), sa = Math.sin(a);
      addLine([x + ca * tickIn, y, z + sa * tickIn], [x + ca * tickOut, y, z + sa * tickOut], reticleCol, Math.min(0.95, ringAlpha * 1.35));
    }


    if (!opts.noGlow) {
      addGlowSprite(pos, radius * (opts.glowScale || 3.4), mixRgb(color, [0.92, 0.98, 1.0], 0.22), 0, opts.glowAlpha ?? 0.62, opts.phase || 0);
      if (opts.starburst) {
        addGlowSprite(pos, radius * 4.6, mixRgb(color, [1.0, 1.0, 1.0], 0.45), 2, 0.56, opts.phase || 0);
      }
      if (opts.sonar) {
        addGlowSprite(pos, radius * 5.2, color, 1, 0.72, opts.phase || 0);
      }
    }
  }


  function addGalaxyHalo(center, radius, color, baseAlpha, highlight, pickId) {
    const [cx, cy, cz] = center;
    const segs = 48;
    const rings = 6;
    const halfH = Math.max(1.1, radius * 0.26);
    const pickRgb = pickId ? encodePickRgb(pickId) : null;
    const latRings = [];
    for (let r = 0; r <= rings; r++) {
      const v = r / rings;
      const phi = (v - 0.5) * Math.PI * 0.88;
      const cp = Math.cos(phi);
      const sp = Math.sin(phi);
      const rad = radius * 1.08 * cp;
      const y = cy + halfH * sp;
      const pts = [];
      const norms = [];
      for (let i = 0; i < segs; i++) {
        const a = (i / segs) * Math.PI * 2;
        const ca = Math.cos(a);
        const sa = Math.sin(a);
        pts.push([cx + ca * rad, y, cz + sa * rad]);
        const nx = ca * cp;
        const ny = sp * (radius / halfH);
        const nz = sa * cp;
        const nl = Math.hypot(nx, ny, nz) || 1;
        norms.push([nx / nl, ny / nl, nz / nl]);
      }
      latRings.push({ t: 0.08 + v * 0.84, pts, norms });
    }
    for (let r = 0; r < rings; r++) {
      const r0 = latRings[r];
      const r1 = latRings[r + 1];
      for (let i = 0; i < segs; i++) {
        const j = (i + 1) % segs;
        const u0 = i / segs;
        const u1 = (i + 1) / segs;
        const p00 = r0.pts[i], p01 = r0.pts[j], p10 = r1.pts[i], p11 = r1.pts[j];
        const n00 = r0.norms[i], n01 = r0.norms[j], n10 = r1.norms[i], n11 = r1.norms[j];
        shell.push13(p00[0], p00[1], p00[2], n00[0], n00[1], n00[2], color[0], color[1], color[2], r0.t, u0, baseAlpha, highlight);
        shell.push13(p10[0], p10[1], p10[2], n10[0], n10[1], n10[2], color[0], color[1], color[2], r1.t, u0, baseAlpha, highlight);
        shell.push13(p11[0], p11[1], p11[2], n11[0], n11[1], n11[2], color[0], color[1], color[2], r1.t, u1, baseAlpha, highlight);
        shell.push13(p00[0], p00[1], p00[2], n00[0], n00[1], n00[2], color[0], color[1], color[2], r0.t, u0, baseAlpha, highlight);
        shell.push13(p11[0], p11[1], p11[2], n11[0], n11[1], n11[2], color[0], color[1], color[2], r1.t, u1, baseAlpha, highlight);
        shell.push13(p01[0], p01[1], p01[2], n01[0], n01[1], n01[2], color[0], color[1], color[2], r0.t, u1, baseAlpha, highlight);
        if (pickRgb) {
          pickShell.push6(p00[0], p00[1], p00[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          pickShell.push6(p10[0], p10[1], p10[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          pickShell.push6(p11[0], p11[1], p11[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          pickShell.push6(p00[0], p00[1], p00[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          pickShell.push6(p11[0], p11[1], p11[2], pickRgb[0], pickRgb[1], pickRgb[2]);
          pickShell.push6(p01[0], p01[1], p01[2], pickRgb[0], pickRgb[1], pickRgb[2]);
        }
      }
    }
  }

  return {
    solid,
    shell,
    ribbon,
    lines,
    glow,
    pickShell,
    pickSolid,
    pickRibbon,
    pushSolidTri,
    pushSmoothSolidTri,
    addLine,
    addGlowSprite,
    addTiltedRing,
    addBox,
    addStorageTier,
    addRingXZ,
    addPolyRingXZ,
    addGlassPlaneXZ,
    addGlassDiscXZ,
    addCylinderSpire,
    addComponentForm,
    addRevisionPair,
    addFormationShell,
    addBezierRibbon,
    addOrbitalBeacon,
    addGalaxyHalo,
  };
}





function fnv1a32(str) {
  let h = 2166136261 >>> 0;
  const s = String(str || '');
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619) >>> 0;
  }
  return h >>> 0;
}

function hashUnit(seed) {
  return (fnv1a32(seed) % 100000) / 100000;
}

export function galaxyPulsePhase(timeSec, repoKey) {

  return ((Math.max(0, timeSec) * 0.65) + hashUnit(repoKey)) % 1.0;
}

export function computeGalaxyConstellationLayout(repositories = [], options = {}) {
  const list = Array.isArray(repositories) ? repositories : [];
  const livePulses = options.livePulses instanceof Map ? options.livePulses : null;
  const nowMs = Number.isFinite(options.nowMs) ? options.nowMs : Date.now();
  const activeRepoKey = String(options.activeRepoKey || '');

  const orgMap = new Map();
  for (const raw of list) {
    if (!raw || typeof raw !== 'object') continue;
    const repoName = String(raw.repository || raw.name || raw.full_name || raw.repo_key || raw.id || 'repository').trim();
    const slash = repoName.indexOf('/');
    const inferredOrg = slash > 0 ? repoName.slice(0, slash).trim() : '';
    const shortName = slash > 0 ? repoName.slice(slash + 1).trim() : repoName;
    const orgSlug = String(raw.organization_slug || raw.org_slug || raw.scm_owner_slug || inferredOrg || 'workspace').trim();
    const orgLabel = String(raw.organization_name || raw.org_name || orgSlug || 'Workspace').trim();
    const orgId = String(raw.organization_id || raw.org_id || orgSlug).trim();
    const repoKey = String(raw.repo_key || raw.id || raw.repo_id || repoName).trim();
    if (!orgMap.has(orgId)) {
      orgMap.set(orgId, {
        id: orgId,
        slug: orgSlug,
        label: orgLabel,
        repos: [],
      });
    }
    const pulseInfo = livePulses ? livePulses.get(repoKey) : null;
    const updatedMs = raw.updated_at ? Date.parse(raw.updated_at) : NaN;
    const recentByClock = Number.isFinite(updatedMs) && nowMs - updatedMs >= 0 && nowMs - updatedMs <= 15 * 60 * 1000;
    const recentlyUpdated = Boolean(pulseInfo || recentByClock || Number(raw.active_agent_count || 0) > 0);
    orgMap.get(orgId).repos.push({
      repoKey,
      repoId: String(raw.repo_id || raw.id || repoKey),
      repository: repoName,
      shortName: shortName || repoName,
      orgId,
      orgSlug,
      orgLabel,
      posture: String(raw.posture || 'observed'),
      freshness: String(raw.freshness || 'live'),
      headShort: String(raw.head_short || ''),
      branch: String(raw.branch || 'main'),
      moduleCount: Number.isFinite(Number(raw.module_count)) ? Number(raw.module_count) : null,
      gravityMass: Number.isFinite(Number(raw.gravity_mass)) ? Number(raw.gravity_mass) : null,
      tasksOpen: raw.tasks_open ?? null,
      tasksDone: raw.tasks_done ?? null,
      updatedAt: String(raw.updated_at || ''),
      activeAgentCount: Number.isFinite(Number(raw.active_agent_count)) ? Number(raw.active_agent_count) : 0,
      hasProjection: raw.has_projection !== false,
      recentlyUpdated,
      pulseAt: pulseInfo?.at || (recentByClock ? updatedMs : 0),
      isActive: Boolean(activeRepoKey && repoKey === activeRepoKey),
    });
  }

  const orgList = [...orgMap.values()].sort(
    (a, b) => b.repos.length - a.repos.length || a.slug.localeCompare(b.slug),
  );

  const GOLDEN_ANGLE = 2.399963229728653;
  const galaxies = [];
  const stars = [];
  const starByKey = new Map();

  let minX = Infinity, minY = Infinity, minZ = Infinity;
  let maxX = -Infinity, maxY = -Infinity, maxZ = -Infinity;
  const absorbBound = (x, y, z, pad = 0) => {
    if (x - pad < minX) minX = x - pad;
    if (y - pad < minY) minY = y - pad;
    if (z - pad < minZ) minZ = z - pad;
    if (x + pad > maxX) maxX = x + pad;
    if (y + pad > maxY) maxY = y + pad;
    if (z + pad > maxZ) maxZ = z + pad;
  };

  for (let gi = 0; gi < orgList.length; gi++) {
    const org = orgList[gi];
    const n = org.repos.length;
    const galaxyRadius = clamp(2.8 + Math.sqrt(n) * 1.48, 3.0, 17.5);
    const colorIndex = gi % 8;

    let gx = 0;
    let gy = 0;
    let gz = 0;
    if (orgList.length === 2) {
      const sep = Math.max(8.5, galaxyRadius * 1.55 + 4.0);
      gx = gi === 0 ? -sep * 0.55 : sep * 0.55;
      gz = gi === 0 ? -1.2 : 1.2;
      gy = gi === 0 ? 0.5 : -0.5;
    } else if (gi > 0) {
      const baseAngle = gi * GOLDEN_ANGLE;
      let radial = (galaxies[0]?.radius || 4.0) + galaxyRadius + 5.8 + Math.sqrt(gi) * 4.4;
      const yWave = Math.sin(gi * 1.618) * clamp(1.4 + Math.sqrt(gi) * 0.65, 1.4, 5.8);
      for (let attempt = 0; attempt < 28; attempt++) {
        gx = Math.cos(baseAngle) * radial;
        gz = Math.sin(baseAngle) * radial;
        gy = yWave;
        let collides = false;
        for (const prev of galaxies) {
          const dx = gx - prev.center[0];
          const dz = gz - prev.center[2];
          const minSep = galaxyRadius + prev.radius + 5.2;
          if (dx * dx + dz * dz < minSep * minSep) {
            collides = true;
            break;
          }
        }
        if (!collides) break;
        radial += 3.2;
      }
    }


    org.repos.sort((a, b) => {
      if (a.isActive !== b.isActive) return a.isActive ? -1 : 1;
      if (a.recentlyUpdated !== b.recentlyUpdated) return a.recentlyUpdated ? -1 : 1;
      const massA = (a.moduleCount || a.gravityMass || 0) + (a.tasksOpen || 0) * 3;
      const massB = (b.moduleCount || b.gravityMass || 0) + (b.tasksOpen || 0) * 3;
      if (massB !== massA) return massB - massA;
      return a.shortName.localeCompare(b.shortName);
    });

    const armCount = n <= 4 ? 1 : (n <= 18 ? 2 : (n <= 64 ? 3 : 4));
    const spiralTwist = 2.0 + Math.min(2.8, Math.log1p(n) * 0.52);
    const armStars = Array.from({ length: armCount }, () => []);
    let activeCount = 0;
    let totalOpenTasks = 0;
    let totalDoneTasks = 0;
    let latestUpdatedAt = '';
    const repoKeys = [];

    for (let k = 0; k < n; k++) {
      const r = org.repos[k];
      const arm = k % armCount;
      const t = n === 1 ? 0 : (k + 0.65) / (n + 0.65);
      const jitterR = (hashUnit(`${org.id}:${r.repoKey}:r`) - 0.5) * Math.min(0.68, galaxyRadius * 0.08);
      const jitterA = (hashUnit(`${org.id}:${r.repoKey}:a`) - 0.5) * 0.28;
      const jitterY = (hashUnit(`${org.id}:${r.repoKey}:y`) - 0.5) * Math.min(1.8, 0.45 + (1 - t) * 1.15);
      const dist = n === 1 ? 0 : clamp(0.95 + Math.pow(t, 0.64) * (galaxyRadius - 0.75) + jitterR, 0.65, galaxyRadius + 0.5);
      const theta = (arm / armCount) * Math.PI * 2 + t * spiralTwist + jitterA + gi * 0.7;

      const sx = gx + Math.cos(theta) * dist;
      const sy = gy + jitterY;
      const sz = gz + Math.sin(theta) * dist;
      const starMass = Math.max(1, r.moduleCount || r.gravityMass || 6);
      const starRadius = clamp(0.19 + Math.log1p(starMass) * 0.052, 0.19, 0.48);

      const star = {
        ...r,
        pos: [sx, sy, sz],
        radius: starRadius,
        armIndex: arm,
        colorIndex,
        galaxyId: org.id,
        galaxyCenter: [gx, gy, gz],
        galaxyRadius,
      };
      stars.push(star);
      starByKey.set(star.repoKey, star);
      armStars[arm].push(star);
      repoKeys.push(star.repoKey);
      if (star.recentlyUpdated) activeCount++;
      if (Number.isFinite(star.tasksOpen)) totalOpenTasks += star.tasksOpen;
      if (Number.isFinite(star.tasksDone)) totalDoneTasks += star.tasksDone;
      if (star.updatedAt && star.updatedAt > latestUpdatedAt) latestUpdatedAt = star.updatedAt;
      absorbBound(sx, sy, sz, starRadius + 0.5);
    }

    absorbBound(gx, gy, gz, galaxyRadius + 0.6);
    galaxies.push({
      id: org.id,
      slug: org.slug,
      label: org.label,
      center: [gx, gy, gz],
      radius: galaxyRadius,
      colorIndex,
      repoCount: n,
      activeCount,
      totalOpenTasks,
      totalDoneTasks,
      latestUpdatedAt,
      repoKeys,
      armStars,
    });
  }

  if (!Number.isFinite(minX)) {
    minX = -8; minY = -2; minZ = -8;
    maxX = 8; maxY = 2; maxZ = 8;
  }
  const cx = 0.5 * (minX + maxX);
  const cy = 0.5 * (minY + maxY);
  const cz = 0.5 * (minZ + maxZ);
  const rad = Math.max(6, Math.hypot(maxX - cx, maxY - cy, maxZ - cz));

  return {
    galaxies,
    stars,
    starByKey,
    bounds: {
      min: [minX, minY, minZ],
      max: [maxX, maxY, maxZ],
      center: [cx, cy, cz],
      radius: rad,
    },
  };
}





function sanitizeRecord(rec) {
  let refs = Array.isArray(rec.subject_refs) ? rec.subject_refs.map((s) => String(s).trim()).filter(Boolean) : [];
  const meta = { ...(rec.metadata || {}) };

  if (rec.epistemic_class === 'unlinked_observed') {
    refs = refs.filter((r) => !/^task:/i.test(r));
    delete meta.attributed_task;
  }
  if (rec.epistemic_class === 'pre_window_baseline') {
    refs = refs.filter((r) => !/^agent:/i.test(r));
    delete meta.attributed_agent;
  }
  if (rec.primitive_kind === 'hypothetical_cut') {
    meta.mutates_repository = false;
  }
  if (refs.length === 0) {
    refs = [`primitive:${rec.primitive_id}`];
  }
  return { ...rec, subject_refs: refs, metadata: meta };
}

function subjectIdForRecord(rec) {
  if (!rec) return '';
  const m = rec.metadata || {};
  return (
    m.shortId ||
    m.componentId ||
    m.edgeKey ||
    m.bundleKey ||
    m.communityId ||
    m.epochId ||
    rec.primitive_id
  );
}





export function mountMesh3DView(containerEl, store, paneId, options = {}) {
  if (!containerEl || !store) {
    throw new Error('mountMesh3DView requires containerEl and store');
  }
  const onRenderStateChange =
    typeof options?.onRenderStateChange === 'function' ? options.onRenderStateChange : null;
  const onSelectConstellationRepo =
    typeof options?.onSelectConstellationRepo === 'function' ? options.onSelectConstellationRepo : null;


  const computedPos = typeof window !== 'undefined' && typeof window.getComputedStyle === 'function'
    ? window.getComputedStyle(containerEl).position
    : '';
  if (!computedPos || computedPos === 'static') {
    containerEl.style.position = 'relative';
  }

  const glCanvas = document.createElement('canvas');
  glCanvas.className = 'mesh-gl-canvas';
  glCanvas.tabIndex = 0;
  glCanvas.setAttribute('aria-label', 'Spatial mesh');
  glCanvas.setAttribute('aria-description', 'Use brackets to browse targets and Enter to select. With a component selected, use Option and arrow keys to move it for inspection. Add Shift to rotate. Option and Page Up or Page Down adjusts depth. Option and Backspace returns it to its place.');
  glCanvas.style.cssText =
    'position:absolute;inset:0;width:100%;height:100%;display:block;cursor:grab;touch-action:none;';

  const hudCanvas = document.createElement('canvas');
  hudCanvas.className = 'mesh-hud-canvas';
  hudCanvas.style.cssText =
    'position:absolute;inset:0;width:100%;height:100%;display:block;pointer-events:none;';

  containerEl.appendChild(glCanvas);
  containerEl.appendChild(hudCanvas);

  const hudCtx = hudCanvas.getContext('2d');
  const gl = glCanvas.getContext('webgl2', {
    antialias: true,
    alpha: false,
    depth: true,
    stencil: false,
    preserveDrawingBuffer: true,
    powerPreference: 'high-performance',
  });


  let programs = null;
  let glContextOk = false;
  let glFailureReason = null;
  let glFailureDetail = null;
  let gpuBuffers = null;
  let pickFbo = null;
  let pickTex = null;
  let pickDepth = null;
  let pickW = 1;
  let pickH = 1;
  let pickDirty = true;
  let cameraSettling = false;
  const pickPixelBuf = new Uint8Array(36);
  const hudOffsetCache = new Map();
  let lastHoverRebuildKey = '';
  const activeTouchPointers = new Map();
  let lastPinchDist = 0;
  let lastPinchMidX = 0;
  let lastPinchMidY = 0;
  let hudHitBoxes = [];
  let hoveredHudTag = null;

  const HUD_TAG_HELP = {
    Cycle: {
      title: 'Dependency Cycle',
      body: 'Mutual circular import loop between modules; changes ripple in both directions.',
    },
    Tracked: {
      title: 'Tracked by Decapod',
      body: 'Linked to living specs, Decapod todos, or recorded verification checkpoints.',
    },
    Sim: {
      title: 'Simulated Impact',
      body: 'Affected by the active read-only counterfactual dependency removal experiment.',
    },
    Active: {
      title: 'Active Revision',
      body: 'The commit stratum currently pinned for inspection on the stage.',
    },
    Live: {
      title: 'Live Activity',
      body: 'Recent commit or active agent update detected in this workspace.',
    },
    Open: {
      title: 'Current Workspace',
      body: 'The repository currently loaded in your active view.',
    },
  };

  function describeHudTag(tagText) {
    const t = String(tagText || '').trim();
    if (HUD_TAG_HELP[t]) return HUD_TAG_HELP[t];
    if (/live/i.test(t)) return HUD_TAG_HELP.Live;
    return { title: t, body: 'Architectural status indicator for this item.' };
  }

  function hitTestHud(x, y) {
    for (let i = hudHitBoxes.length - 1; i >= 0; i--) {
      const box = hudHitBoxes[i];
      if (x >= box.x && x <= box.x + box.w && y >= box.y && y <= box.y + box.h) {
        let hitTag = null;
        for (const tg of box.tags || []) {
          if (x >= tg.x - 2 && x <= tg.x + tg.w + 2 && y >= tg.y - 2 && y <= tg.y + tg.h + 2) {
            hitTag = tg;
            break;
          }
        }
        return { box, tag: hitTag };
      }
    }
    return null;
  }

  function drawHudTagTooltip(palette) {
    if (!hoveredHudTag || !pointerInside) return;
    const { tag } = hoveredHudTag;
    const info = describeHudTag(tag.text);
    const padX = 12;
    const padY = 9;
    const maxW = Math.min(286, cssW - 24);
    const titleFont = '600 11px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
    const bodyFont = '400 10.5px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';


    hudCtx.font = bodyFont;
    const words = info.body.split(/\s+/);
    const bodyLines = [];
    let cur = '';
    const innerMax = maxW - padX * 2;
    for (const w of words) {
      const next = cur ? `${cur} ${w}` : w;
      if (hudCtx.measureText(next).width > innerMax && cur) {
        bodyLines.push(cur);
        cur = w;
      } else {
        cur = next;
      }
    }
    if (cur) bodyLines.push(cur);

    hudCtx.font = titleFont;
    const titleW = hudCtx.measureText(info.title).width + 14;
    hudCtx.font = bodyFont;
    const maxLineW = bodyLines.reduce((acc, ln) => Math.max(acc, hudCtx.measureText(ln).width), 0);
    const cardW = clamp(Math.max(titleW, maxLineW) + padX * 2, 168, maxW);
    const cardH = padY * 2 + 16 + bodyLines.length * 14.5;

    const anchorCx = tag.x + tag.w * 0.5;
    const tx = clamp(anchorCx - cardW * 0.5, 10, cssW - cardW - 10);
    const preferAbove = tag.y - cardH - 10 >= 58;
    const ty = preferAbove ? (tag.y - cardH - 10) : clamp(tag.y + tag.h + 10, 58, cssH - cardH - 12);

    hudCtx.save();
    hudCtx.shadowColor = currentTheme === 'light' ? 'rgba(20, 27, 41, 0.16)' : 'rgba(0, 0, 0, 0.55)';
    hudCtx.shadowBlur = 22;
    hudCtx.shadowOffsetY = 8;
    drawRoundedRect(hudCtx, tx, ty, cardW, cardH, 9);
    hudCtx.fillStyle = currentTheme === 'light' ? 'rgba(252, 250, 245, 0.97)' : 'rgba(11, 18, 32, 0.96)';
    hudCtx.fill();
    hudCtx.shadowBlur = 0;
    hudCtx.shadowOffsetY = 0;
    hudCtx.strokeStyle = tag.color || palette.hudPillBorderActive;
    hudCtx.lineWidth = 1.05;
    hudCtx.stroke();


    hudCtx.beginPath();
    hudCtx.moveTo(tx + 9, ty + 0.9);
    hudCtx.lineTo(tx + cardW - 9, ty + 0.9);
    hudCtx.strokeStyle = currentTheme === 'light' ? 'rgba(255,255,255,0.88)' : 'rgba(220,242,255,0.24)';
    hudCtx.lineWidth = 0.9;
    hudCtx.stroke();


    hudCtx.beginPath();
    hudCtx.arc(tx + padX + 3.5, ty + padY + 6, 3.2, 0, Math.PI * 2);
    hudCtx.fillStyle = tag.color || palette.hudCyan;
    hudCtx.fill();

    hudCtx.font = titleFont;
    hudCtx.fillStyle = palette.hudTextPrimary;
    hudCtx.textAlign = 'left';
    hudCtx.textBaseline = 'middle';
    hudCtx.fillText(info.title, tx + padX + 12, ty + padY + 6);

    hudCtx.font = bodyFont;
    hudCtx.fillStyle = palette.hudTextSecondary;
    for (let li = 0; li < bodyLines.length; li++) {
      hudCtx.fillText(bodyLines[li], tx + padX, ty + padY + 23 + li * 14.5);
    }
    hudCtx.restore();
  }

  function initWebGL() {
    if (!gl) {
      glContextOk = false;
      glFailureReason = 'webgl2_unavailable';
      glFailureDetail = 'WebGL2 graphics context is unavailable in this browser session.';
      return;
    }
    if (gl.isContextLost()) {
      glContextOk = false;
      glFailureReason = 'webgl_context_lost';
      glFailureDetail = 'WebGL2 graphics context was lost.';
      return;
    }
    const bg = linkProgram(gl, BG_VS, BG_FS);
    const solid = linkProgram(gl, SOLID_VS, SOLID_FS);
    const shell = linkProgram(gl, SHELL_VS, SHELL_FS);
    const ribbon = linkProgram(gl, RIBBON_VS, RIBBON_FS);
    const line = linkProgram(gl, LINE_VS, LINE_FS);
    const glow = linkProgram(gl, GLOW_VS, GLOW_FS);
    const pickSolid = linkProgram(gl, PICK_SOLID_VS, PICK_FS);
    const pickRibbon = linkProgram(gl, PICK_RIBBON_VS, PICK_FS);

    if (!bg || !solid || !shell || !ribbon || !line || !glow || !pickSolid || !pickRibbon) {
      glContextOk = false;
      glFailureReason = 'shader_setup_failed';
      glFailureDetail = 'WebGL2 shader program setup failed.';
      return;
    }

    programs = {
      bg: {
        prog: bg,
        uBgCenter: gl.getUniformLocation(bg, 'uBgCenter'),
        uBgEdge: gl.getUniformLocation(bg, 'uBgEdge'),
        uBgZenith: gl.getUniformLocation(bg, 'uBgZenith'),
        uBgCamAngles: gl.getUniformLocation(bg, 'uBgCamAngles'),
        uBgTime: gl.getUniformLocation(bg, 'uBgTime'),
        uBgDarkMode: gl.getUniformLocation(bg, 'uBgDarkMode'),
        uBgLensTint: gl.getUniformLocation(bg, 'uBgLensTint'),
        uBgGalaxyBoost: gl.getUniformLocation(bg, 'uBgGalaxyBoost'),
      },
      solid: {
        prog: solid,
        uViewProj: gl.getUniformLocation(solid, 'uViewProj'),
        uEyePos: gl.getUniformLocation(solid, 'uEyePos'),
        uFogColor: gl.getUniformLocation(solid, 'uFogColor'),
        uFogRange: gl.getUniformLocation(solid, 'uFogRange'),
        uIsLight: gl.getUniformLocation(solid, 'uIsLight'),
        uTime: gl.getUniformLocation(solid, 'uTime'),
      },
      shell: {
        prog: shell,
        uViewProj: gl.getUniformLocation(shell, 'uViewProj'),
        uEyePos: gl.getUniformLocation(shell, 'uEyePos'),
        uFogColor: gl.getUniformLocation(shell, 'uFogColor'),
        uFogRange: gl.getUniformLocation(shell, 'uFogRange'),
        uIsLight: gl.getUniformLocation(shell, 'uIsLight'),
        uTime: gl.getUniformLocation(shell, 'uTime'),
        uVeilClear: gl.getUniformLocation(shell, 'uVeilClear'),
      },
      ribbon: {
        prog: ribbon,
        uViewProj: gl.getUniformLocation(ribbon, 'uViewProj'),
        uEyePos: gl.getUniformLocation(ribbon, 'uEyePos'),
        uFogColor: gl.getUniformLocation(ribbon, 'uFogColor'),
        uFogRange: gl.getUniformLocation(ribbon, 'uFogRange'),
        uTime: gl.getUniformLocation(ribbon, 'uTime'),
        uIsLight: gl.getUniformLocation(ribbon, 'uIsLight'),
        uMorphProgress: gl.getUniformLocation(ribbon, 'uMorphProgress'),
      },
      line: {
        prog: line,
        uViewProj: gl.getUniformLocation(line, 'uViewProj'),
        uEyePos: gl.getUniformLocation(line, 'uEyePos'),
        uFogColor: gl.getUniformLocation(line, 'uFogColor'),
        uFogRange: gl.getUniformLocation(line, 'uFogRange'),
      },
      glow: {
        prog: glow,
        uViewProj: gl.getUniformLocation(glow, 'uViewProj'),
        uEyePos: gl.getUniformLocation(glow, 'uEyePos'),
        uCamRight: gl.getUniformLocation(glow, 'uCamRight'),
        uCamUp: gl.getUniformLocation(glow, 'uCamUp'),
        uTime: gl.getUniformLocation(glow, 'uTime'),
        uIsLight: gl.getUniformLocation(glow, 'uIsLight'),
        uFogRange: gl.getUniformLocation(glow, 'uFogRange'),
      },
      pickSolid: {
        prog: pickSolid,
        uViewProj: gl.getUniformLocation(pickSolid, 'uViewProj'),
      },
      pickRibbon: {
        prog: pickRibbon,
        uViewProj: gl.getUniformLocation(pickRibbon, 'uViewProj'),
        uEyePos: gl.getUniformLocation(pickRibbon, 'uEyePos'),
        uWidthMul: gl.getUniformLocation(pickRibbon, 'uWidthMul'),
      },
    };

    const makeMeshSlot = (attribs, strideFloats) => {
      const vao = gl.createVertexArray();
      const vbo = gl.createBuffer();
      gl.bindVertexArray(vao);
      gl.bindBuffer(gl.ARRAY_BUFFER, vbo);
      const stride = strideFloats * 4;
      for (const a of attribs) {
        gl.enableVertexAttribArray(a.loc);
        gl.vertexAttribPointer(a.loc, a.size, gl.FLOAT, false, stride, a.offset * 4);
      }
      gl.bindVertexArray(null);
      return { vao, vbo, count: 0, strideFloats };
    };

    gpuBuffers = {
      bgVao: gl.createVertexArray(),
      solid: makeMeshSlot(
        [
          { loc: 0, size: 3, offset: 0 },
          { loc: 1, size: 3, offset: 3 },
          { loc: 2, size: 3, offset: 6 },
          { loc: 3, size: 4, offset: 9 },
        ],
        13,
      ),
      shell: makeMeshSlot(
        [
          { loc: 0, size: 3, offset: 0 },
          { loc: 1, size: 3, offset: 3 },
          { loc: 2, size: 3, offset: 6 },
          { loc: 3, size: 4, offset: 9 },
        ],
        13,
      ),
      ribbon: makeMeshSlot(
        [
          { loc: 0, size: 3, offset: 0 },
          { loc: 1, size: 3, offset: 3 },
          { loc: 2, size: 3, offset: 6 },
          { loc: 3, size: 4, offset: 9 },
          { loc: 4, size: 4, offset: 13 },
        ],
        17,
      ),
      lines: makeMeshSlot(
        [
          { loc: 0, size: 3, offset: 0 },
          { loc: 1, size: 4, offset: 3 },
        ],
        7,
      ),
      glow: makeMeshSlot(
        [
          { loc: 0, size: 3, offset: 0 },
          { loc: 1, size: 3, offset: 3 },
          { loc: 2, size: 3, offset: 6 },
          { loc: 3, size: 3, offset: 9 },
        ],
        12,
      ),
      pickShell: makeMeshSlot(
        [
          { loc: 0, size: 3, offset: 0 },
          { loc: 1, size: 3, offset: 3 },
        ],
        6,
      ),
      pickSolid: makeMeshSlot(
        [
          { loc: 0, size: 3, offset: 0 },
          { loc: 1, size: 3, offset: 3 },
        ],
        6,
      ),
      pickRibbon: makeMeshSlot(
        [
          { loc: 0, size: 3, offset: 0 },
          { loc: 1, size: 3, offset: 3 },
          { loc: 2, size: 3, offset: 6 },
          { loc: 3, size: 2, offset: 9 },
        ],
        11,
      ),
    };

    glContextOk = true;
    glFailureReason = null;
    glFailureDetail = null;
  }

  function allocatePickFbo(w, h) {
    if (!gl || !glContextOk) return;
    const nw = Math.max(1, Math.min(1024, Math.round(w)));
    const nh = Math.max(1, Math.min(1024, Math.round(h)));
    if (pickFbo && pickW === nw && pickH === nh) return;
    if (pickFbo) gl.deleteFramebuffer(pickFbo);
    if (pickTex) gl.deleteTexture(pickTex);
    if (pickDepth) gl.deleteRenderbuffer(pickDepth);

    pickW = nw;
    pickH = nh;
    pickFbo = gl.createFramebuffer();
    gl.bindFramebuffer(gl.FRAMEBUFFER, pickFbo);

    pickTex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, pickTex);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, pickW, pickH, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, pickTex, 0);

    pickDepth = gl.createRenderbuffer();
    gl.bindRenderbuffer(gl.RENDERBUFFER, pickDepth);
    gl.renderbufferStorage(gl.RENDERBUFFER, gl.DEPTH_COMPONENT16, pickW, pickH);
    gl.framebufferRenderbuffer(gl.FRAMEBUFFER, gl.DEPTH_ATTACHMENT, gl.RENDERBUFFER, pickDepth);

    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    pickDirty = true;
  }

  function uploadSlot(slot, floatList) {
    if (!gl || !slot) return;
    const arr = floatList.view();
    gl.bindBuffer(gl.ARRAY_BUFFER, slot.vbo);
    gl.bufferData(gl.ARRAY_BUFFER, arr, gl.DYNAMIC_DRAW);
    slot.count = Math.floor(arr.length / slot.strideFloats);
  }

  initWebGL();





  let destroyed = false;
  let cssW = 640;
  let cssH = 420;
  let dpr = 1;


  const cam = {
    yaw: 0.62,
    pitch: 0.46,
    dist: 24,
    target: [0, 0, 0],
    vYaw: 0,
    vPitch: 0,
    vDist: 0,
    vTarget: [0, 0, 0],
    tYaw: 0.62,
    tPitch: 0.46,
    tDist: 24,
    tTarget: [0, 0, 0],
    fov: (38 * Math.PI) / 180,
    eye: [0, 10, 22],
    viewProj: new Float32Array(16),
  };

  let lastFrameKey = '';
  let hasInitialFrame = false;
  let cameraFocusOrigin = null;
  let activeCameraPresetId = null;
  const onCameraPresetChange = typeof options?.onCameraPresetChange === 'function' ? options.onCameraPresetChange : null;
  let currentMode = 'macro_formations';
  let currentEpochId = null;
  let currentTheme = 'dark';
  let currentBounds = { min: [-5, -2, -5], max: [5, 2, 5], center: [0, 0, 0], radius: 7 };

  const renderedPickIdSet = new Set();
  const inspectionGeometry = new Map();
  const appliedInspectionPoses = new Map();
  let inspectionSources = null;
  let inspectionDrag = null;
  let labelAnchors = [];
  let macroComponentAnchors = [];
  let shellSlices = [];
  const shellVeilByComm = new Map();
  let pickWorldPos = new Map();
  let galaxyLayout = null;
  let galaxyStarByPickId = new Map();
  let galaxyOrgByPickId = new Map();
  let galaxyHoverPickId = 0;
  let galaxyDiving = false;
  let activeFieldMeta = null;
  let matrixPlaneMeta = null;
  let mutationNotice = null;
  let lastRenderedRepr = null;
  let prevCompPosById = new Map();
  let lastMorphRepoKey = null;
  let morphStartSec = -10;
  const morphDurationSec = 0.85;
  let visibleLabelsCount = 0;
  let labelOverlapCount = 0;
  let localHoverPickId = 0;
  let pointerCssX = 0;
  let pointerCssY = 0;
  let pointerInside = false;
  let lastPickMs = 0;


  let fpsSmoothed = 60;
  let lastRafTs = 0;
  let startTs = performance.now();
  let lastActivityMs = startTs;
  let rafId = 0;
  let resizeRafId = 0;
  let pendingResizeOnResume = false;
  let explicitlySuspended = false;
  let renderedFrameCount = 0;

  function isRenderBlocked() {
    return destroyed || explicitlySuspended || (typeof document !== 'undefined' && document.hidden === true);
  }

  function isSceneSettled(timeSec) {
    if (dragMode !== null || inspectionDrag !== null) return false;
    const keys = options.flightInput?.(paneId);
    if (keys && keys.size > 0) return false;
    if (Math.abs(cam.tYaw - cam.yaw) > 1e-4 || Math.abs(cam.tPitch - cam.pitch) > 1e-4 || Math.abs(cam.tDist - cam.dist) > 1e-3) {
      return false;
    }
    for (let i = 0; i < 3; i += 1) {
      if (Math.abs(cam.tTarget[i] - cam.target[i]) > 1e-3) return false;
    }
    if ((timeSec - morphStartSec) < (morphDurationSec + 0.08)) return false;
    for (const sl of shellSlices) {
      if (Math.abs((sl.targetVeil || 0) - (sl.veil || 0)) > 0.01) return false;
    }
    return (performance.now() - lastActivityMs) >= 650;
  }

  function cancelPendingFrame() {
    if (rafId && typeof window !== 'undefined' && typeof window.cancelAnimationFrame === 'function') {
      window.cancelAnimationFrame(rafId);
      rafId = 0;
    }
    if (resizeRafId && typeof window !== 'undefined' && typeof window.cancelAnimationFrame === 'function') {
      window.cancelAnimationFrame(resizeRafId);
      resizeRafId = 0;
    }
  }

  function wakeRender() {
    if (destroyed) return;
    lastActivityMs = performance.now();
    if (isRenderBlocked()) return;
    if (!rafId && glContextOk && typeof window !== 'undefined' && typeof window.requestAnimationFrame === 'function') {
      lastRafTs = 0;
      rafId = window.requestAnimationFrame(renderFrame);
    }
  }

  function setSuspended(next) {
    const flag = Boolean(next);
    if (explicitlySuspended === flag) return;
    explicitlySuspended = flag;
    if (flag) {
      cancelPendingFrame();
    } else if (!destroyed) {
      if (pendingResizeOnResume && !isRenderBlocked()) {
        pendingResizeOnResume = false;
        resize();
      }
      wakeRender();
    }
  }

  function onVisibilityChange() {
    if (destroyed) return;
    if (typeof document !== 'undefined' && document.hidden) {
      cancelPendingFrame();
      return;
    }
    if (!explicitlySuspended) {
      if (pendingResizeOnResume) {
        pendingResizeOnResume = false;
        resize();
      }
      wakeRender();
    }
  }
  if (typeof document !== 'undefined' && typeof document.addEventListener === 'function') {
    document.addEventListener('visibilitychange', onVisibilityChange);
  }


  let sceneCtx = {
    model: null,
    pane: null,
    slice: null,
    epochDetail: null,
    fieldId: 'four_reality',
    isMacroMode: true,
    isHypothetical: false,
    cutEdges: [],
  };

  function activeCameraViewKey() {
    if (currentMode === 'galaxy_constellation') return 'galaxy';
    if (currentMode === 'matrix_plane') return 'matrix';
    if (currentMode === 'metrics_plane') return 'field';
    if (currentMode === 'spacetime_strata') return 'spacetime';
    if (currentMode === 'custody_plane') return 'governance';
    return 'mesh';
  }

  function shortestAngleTarget(current, target) {
    const twoPi = Math.PI * 2;
    const delta = ((((target - current + Math.PI) % twoPi) + twoPi) % twoPi) - Math.PI;
    return current + delta;
  }

  function notifyCameraPreset(presetId) {
    const next = presetId || null;
    if (activeCameraPresetId === next) return;
    activeCameraPresetId = next;
    if (onCameraPresetChange) {
      try {
        onCameraPresetChange({ paneId, viewKey: activeCameraViewKey(), presetId: activeCameraPresetId });
      } catch {}
    }
  }

  function computeCameraForPreset(bounds, isMacro, preset) {
    const rad = Math.max(2.6, bounds?.radius || 6);
    const center = bounds?.center || [0, 0, 0];
    const aspect = Math.max(0.42, cssW / Math.max(1, cssH));
    const aspectBoost = aspect < 1.0 ? 1.0 / Math.max(0.44, aspect) : 1.0;
    const isGalaxy = currentMode === 'galaxy_constellation';
    const isMetrics = currentMode === 'metrics_plane';
    const isMatrix = currentMode === 'matrix_plane';
    const isSpacetime = currentMode === 'spacetime_strata';
    const isCustody = currentMode === 'custody_plane';
    const fillFactor = isGalaxy ? 1.24
      : isMatrix ? 0.94
      : isMetrics ? 1.04
      : isSpacetime ? 1.08
      : isCustody ? 1.06
      : (isMacro ? 1.28 : 1.32);
    const maxDist = isGalaxy ? Math.max(180, rad * 3.8) : 92;
    const minDist = isGalaxy ? 9.5 : 5.8;
    const baseDist = clamp((rad * fillFactor * aspectBoost) / Math.tan(cam.fov * 0.5), minDist, maxDist);
    const presets = getCameraPresetsForView(activeCameraViewKey());
    const p = preset || presets[0];
    const distScale = Number.isFinite(p?.distScale) ? p.distScale : 1.0;
    const targetDist = clamp(baseDist * distScale, minDist * 0.65, maxDist * 1.35);
    const off = Array.isArray(p?.offsetFrac) ? p.offsetFrac : [0, 0, 0];
    const yOff = Number.isFinite(p?.yOffset) ? p.yOffset : 0;
    const target = [
      center[0] + (off[0] || 0) * rad,
      center[1] + (off[1] || 0) * rad + yOff,
      center[2] + (off[2] || 0) * rad,
    ];
    const defaultPitch = (currentMode === 'slice_morphology' && p?.id === 'overview') ? 0.42 : (p?.pitch ?? 0.46);
    return {
      id: p?.id || presets[0].id,
      yaw: Number.isFinite(p?.yaw) ? p.yaw : 0.62,
      pitch: clamp(defaultPitch, -0.10, 1.555),
      dist: targetDist,
      target,
    };
  }

  function computeIdealCamera(bounds, isMacro) {
    return computeCameraForPreset(bounds, isMacro, getCameraPresetsForView(activeCameraViewKey())[0]);
  }

  function applyCameraPreset(presetIdOrIndex, { immediate = false } = {}) {
    if (destroyed) return null;
    const presets = getCameraPresetsForView(activeCameraViewKey());
    let chosen = null;
    if (typeof presetIdOrIndex === 'number' && Number.isInteger(presetIdOrIndex)) {
      chosen = presets[presetIdOrIndex] || null;
    } else if (typeof presetIdOrIndex === 'string') {
      chosen = presets.find((p) => p.id === presetIdOrIndex) || null;
    }
    if (!chosen) chosen = presets[0];
    cameraFocusOrigin = null;
    const pose = computeCameraForPreset(currentBounds, currentMode === 'macro_formations', chosen);
    cam.tYaw = immediate ? pose.yaw : shortestAngleTarget(cam.yaw, pose.yaw);
    cam.tPitch = pose.pitch;
    cam.tDist = pose.dist;
    cam.tTarget = [...pose.target];
    notifyCameraPreset(chosen.id);
    wakeRender();
    if (immediate || window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
      cam.yaw = pose.yaw;
      cam.tYaw = pose.yaw;
      cam.pitch = cam.tPitch;
      cam.dist = cam.tDist;
      cam.target = [...cam.tTarget];
      cam.vYaw = 0;
      cam.vPitch = 0;
      cam.vDist = 0;
      cam.vTarget = [0, 0, 0];
      pickDirty = true;
    }
    return chosen;
  }

  function applyAutoFrame(immediate = false) {
    applyCameraPreset(0, { immediate });
  }

  function focusScope() {
    const { model, pane, slice, epochDetail, isHypothetical } = sceneCtx;
    const revision = pane?.epochId
      ? epochDetail?.architecture_transformation?.revision_sha
      : model?.headSha;
    if (store.loading || !model || !pane || !slice || isHypothetical ||
        !/^(?:[0-9a-f]{40}|[0-9a-f]{64})$/i.test(revision ?? '')) return null;
    return { revision, key: JSON.stringify([model.repoKey, model.headSha, slice.id, pane.epochId, revision]) };
  }

  function componentFocusAnchor(record, scope = focusScope()) {
    if (!scope || record?.primitive_kind !== 'component_node' || record.pane_id !== paneId ||
        record.revision_clock?.source_rev !== scope.revision || record.metadata?.epochStatus === 'absent_at_epoch') return null;
    const rendered = store.registry.resolveById(record.primitive_id);
    if (rendered?.revision_clock?.source_rev !== scope.revision || !renderedPickIdSet.has(rendered.pickId)) return null;
    return pickWorldPos.get(rendered.pickId);
  }

  function focusComponent(record) {
    const scope = focusScope();
    const anchor = componentFocusAnchor(record, scope);
    if (!anchor) return false;
    if (!cameraFocusOrigin) {
      cameraFocusOrigin = {
        scope: scope.key,
        pose: { yaw: cam.yaw, pitch: cam.pitch, dist: cam.dist, target: [...cam.target] },
      };
    }
    cam.tYaw = cam.yaw;
    cam.tPitch = cam.pitch;
    cam.vYaw = 0;
    cam.vPitch = 0;
    cam.vDist = 0;
    cam.vTarget = [0, 0, 0];
    cam.tDist = Math.min(cam.dist, clamp(cam.dist * 0.52, 2.6, 11.5));
    cam.tTarget = [...anchor];
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) snapCamera();
    return true;
  }

  function returnFromComponentFocus() {
    if (!cameraFocusOrigin) return false;
    const { pose } = cameraFocusOrigin;
    cameraFocusOrigin = null;
    cam.tYaw = pose.yaw;
    cam.tPitch = pose.pitch;
    cam.tDist = pose.dist;
    cam.tTarget = pose.target;
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) snapCamera();
    return true;
  }





  function registerRendered(rec) {
    const clean = sanitizeRecord(rec);
    const pickId = store.registry.register(clean);
    store.registry.markRendered(pickId);
    renderedPickIdSet.add(pickId);
    return pickId;
  }

  function computeHighlightState(state, model, slice) {
    const hover = state.hoveredSubject;
    const sel = state.selectedSubject;
    const selRec = state.selectedRecord;

    const activeCompIds = new Set();
    const neighborCompIds = new Set();
    const activeEdgeKeys = new Set();
    const activeCommIds = new Set();
    const hoveredCommIds = new Set();
    const activeBundleKeys = new Set();
    let activeGenesis = false;
    let activeHypo = false;

    const absorbSubject = (subj, rec = null, isHover = false) => {
      if (!subj && !rec) return;
      const kind = subj?.kind || rec?.primitive_kind || '';
      const id = String(subj?.id || '');
      const cleanId = stripCanonicalPrefix(id);
      const meta = rec?.metadata || {};

      if (kind === 'genesis_anchor' || id.includes('genesis_anchor')) {
        activeGenesis = true;
      }
      if (kind === 'hypothetical_cut' || id.includes('hypothetical_cut')) {
        activeHypo = true;
      }
      if (kind === 'formation_domain' || model.communityById.has(id) || meta.communityId) {
        const cid = meta.communityId || (model.communityById.has(id) ? id : '');
        if (cid && model.communityById.has(cid)) {
          activeCommIds.add(cid);
          if (isHover) hoveredCommIds.add(cid);
          if (kind === 'formation_domain') {
            for (const mId of model.communityById.get(cid).componentIds) {
              activeCompIds.add(mId);
            }
          }
        }
      }
      if (
        kind === 'component_node' ||
        kind === 'architectural_delta' ||
        kind === 'governance_binding' ||
        model.compById.has(cleanId)
      ) {
        const cId = meta.shortId || meta.componentId || cleanId;
        if (model.compById.has(cId)) {
          activeCompIds.add(cId);
          const comp = model.compById.get(cId);
          if (comp.communityId) {
            activeCommIds.add(comp.communityId);
            if (isHover) hoveredCommIds.add(comp.communityId);
          }
          for (const nb of comp.inNeighbors) neighborCompIds.add(nb);
          for (const nb of comp.outNeighbors) neighborCompIds.add(nb);
        }
      }
      if (
        kind === 'dependency_edge' ||
        kind === 'scc_cycle' ||
        kind === 'sdp_violation' ||
        kind === 'matrix_cell' ||
        meta.edgeKey
      ) {
        const eKey = meta.edgeKey || id;
        const found =
          model.edgeByKey.get(eKey) ||
          model.edges.find((e) => `${e.from}->${e.to}` === eKey || eKey.startsWith(`${e.from}->${e.to}:`));
        if (found) {
          activeEdgeKeys.add(found.key);
          activeCompIds.add(found.from);
          activeCompIds.add(found.to);
        } else if (meta.from && meta.to) {
          activeCompIds.add(meta.from);
          activeCompIds.add(meta.to);
        }
      }
      if (kind === 'dependency_bundle' || meta.bundleKey) {

        if ((slice?.componentIds?.length || 0) <= 16) return;
        const bk = meta.bundleKey || id;
        activeBundleKeys.add(bk);
        const [fComm, tComm] = bk.split('->');
        const fromC = meta.fromCommunity || fComm;
        const toC = meta.toCommunity || tComm;
        if (fromC && model.communityById.has(fromC)) {
          activeCommIds.add(fromC);
          for (const mId of model.communityById.get(fromC).componentIds) neighborCompIds.add(mId);
        }
        if (toC && model.communityById.has(toC)) {
          activeCommIds.add(toC);
          for (const mId of model.communityById.get(toC).componentIds) neighborCompIds.add(mId);
        }
      }
    };

    const sliceCompSet = new Set(slice?.componentIds || []);
    const sliceCommSet = new Set(slice?.communityIds || []);
    const isSelMode = Boolean(sel || selRec);
    absorbSubject(hover, hover?.primitiveId ? store.registry.resolveById(hover.primitiveId) : null, true);
    absorbSubject(sel, selRec, false);


    const matchesCurrentSlice =
      [...activeCompIds].some((id) => sliceCompSet.has(id)) ||
      [...activeCommIds].some((id) => sliceCommSet.has(id)) ||
      activeEdgeKeys.size > 0 ||
      activeGenesis ||
      activeHypo;

    const hasFocus = matchesCurrentSlice;

    const backgroundDimFloor = !hasFocus ? 1.0 : (isSelMode ? 0.38 : 0.78);

    return {
      hasFocus,
      isSelMode,
      backgroundDimFloor,
      activeCompIds,
      neighborCompIds,
      activeEdgeKeys,
      activeCommIds,
      hoveredCommIds,
      activeBundleKeys,
      activeGenesis,
      activeHypo,
    };
  }

  function setDisplayedInspectionPose(componentId, pose) {
    const geometry = inspectionGeometry.get(componentId);
    if (!geometry || !inspectionSources || !glContextOk) return;
    const { origin, pickId, ranges } = geometry;
    const offset = pose?.offset ?? [0, 0, 0];
    const sin = Math.sin(pose?.yaw ?? 0);
    const cos = Math.cos(pose?.yaw ?? 0);
    for (const [key, first, last] of ranges) {
      if (first === last) continue;
      const slot = gpuBuffers[key];
      const source = inspectionSources[key].subarray(first, last);
      const vertices = pose ? new Float32Array(source) : source;
      if (pose) {
        for (let i = 0; i < vertices.length; i += slot.strideFloats) {
          const x = source[i] - origin[0];
          const z = source[i + 2] - origin[2];
          vertices[i] = origin[0] + x * cos + z * sin + offset[0];
          vertices[i + 1] = source[i + 1] + offset[1];
          vertices[i + 2] = origin[2] - x * sin + z * cos + offset[2];
          if (key === 'solid') {
            vertices[i + 3] = source[i + 3] * cos + source[i + 5] * sin;
            vertices[i + 5] = -source[i + 3] * sin + source[i + 5] * cos;
          }
        }
      }
      gl.bindBuffer(gl.ARRAY_BUFFER, slot.vbo);
      gl.bufferSubData(gl.ARRAY_BUFFER, first * Float32Array.BYTES_PER_ELEMENT, vertices);
    }
    const position = origin.map((value, axis) => value + offset[axis]);
    pickWorldPos.set(pickId, position);
    if (pose) appliedInspectionPoses.set(componentId, { origin, position });
    else appliedInspectionPoses.delete(componentId);
    pickDirty = true;
  }

  function syncInspectionPoses() {
    const frames = store.getInspectionFrames(paneId);
    const next = new Set(frames.map((frame) => frame.componentId));
    for (const componentId of appliedInspectionPoses.keys()) {
      if (!next.has(componentId)) setDisplayedInspectionPose(componentId, null);
    }
    for (const frame of frames) setDisplayedInspectionPose(frame.componentId, frame);
  }

  function formatRelativeAge(iso) {
    if (!iso) return '';
    const ms = Date.parse(iso);
    if (!Number.isFinite(ms)) return '';
    const sec = Math.max(0, Math.floor((Date.now() - ms) / 1000));
    if (sec < 60) return 'just now';
    if (sec < 3600) return `${Math.floor(sec / 60)}m ago`;
    if (sec < 86400) return `${Math.floor(sec / 3600)}h ago`;
    return `${Math.floor(sec / 86400)}d ago`;
  }

  function buildPointedComponentDetails(comp, model, epState, epStatus) {
    const kb = ((comp.sourceBytes || 0) / 1024).toFixed(1);
    const ca = comp.ca ?? comp.inDegree ?? 0;
    const ce = comp.ce ?? comp.outDegree ?? 0;
    const inst = comp.instability === null || comp.instability === undefined ? 'n/a' : comp.instability.toFixed(2);
    let subtitle = ca === 0 && ce === 0
      ? `${comp.fileCount}f · ${kb}KB · isolated`
      : `in ${ca} · out ${ce} · I ${inst} · ${kb}KB`;
    if (epState) {
      const df = epState.files_delta_from_prev;
      const sign = df > 0 ? '+' : '';
      subtitle = `${epStatus === 'born_in_epoch' ? 'BORN' : epStatus === 'transformed_in_epoch' ? 'DELTA' : 'BASE'} · ${sign}${df}f · ${(epState.bytes_at_epoch / 1024).toFixed(1)}KB`;
    }
    let detailLine = '';
    if (!epState) {
      if (comp.inScc && Array.isArray(comp.sccMembers) && comp.sccMembers.length > 1) {
        const peers = comp.sccMembers.filter((m) => m !== comp.shortId);
        detailLine = `Cycle: ${peers.slice(0, 2).join(', ')}${peers.length > 2 ? ` +${peers.length - 2}` : ''}`;
      } else {
        const sdpOut = (model?.edges || []).filter((e) => e.from === comp.shortId && e.isSdpViolation);
        if (sdpOut.length > 0) {
          detailLine = `Fragile -> ${sdpOut.slice(0, 2).map((e) => e.to).join(', ')}`;
        } else if (comp.isGoverned && (comp.linkedTasks?.length || comp.linkedSpecs?.length)) {
          const parts = [];
          if (comp.linkedTasks?.length) parts.push(`${comp.linkedTasks.length} task${comp.linkedTasks.length === 1 ? '' : 's'}`);
          if (comp.linkedSpecs?.length) parts.push(`${comp.linkedSpecs.length} spec${comp.linkedSpecs.length === 1 ? '' : 's'}`);
          detailLine = `Custody: ${parts.join(' · ')}`;
        } else {
          const topSym = comp.topSymbols?.[0]?.name || '';
          const firstFile = Array.isArray(comp.files) && comp.files.length > 0
            ? String(comp.files[0]).split('/').pop()
            : '';
          if (firstFile && topSym) detailLine = `${firstFile} · ${topSym.slice(0, 20)}`;
          else if (firstFile) detailLine = `${firstFile}${comp.fileCount > 1 ? ` +${comp.fileCount - 1}` : ''}`;
          else if (topSym) detailLine = `${comp.layer || 'module'} · ${topSym.slice(0, 22)}`;
          else if (comp.layer) detailLine = `${comp.layer}${comp.language ? ` · ${comp.language}` : ''}`;
        }
      }
    }
    return { subtitle, detailLine };
  }

  function diveIntoStar(star) {
    if (!star || galaxyDiving) return;
    galaxyDiving = true;
    cam.tTarget = [...star.pos];
    cam.tDist = 2.6;
    const finish = () => { galaxyDiving = false; };
    if (onSelectConstellationRepo) {
      Promise.resolve(onSelectConstellationRepo(star.repoKey, star)).finally(finish);
    } else {
      Promise.resolve(store.loadRepo(star.repoKey)).finally(finish);
    }
  }

  function emitMorphMigrationTrails(b, nextPosMap, repoKey, isLensSwitch, palette) {
    const reduceMotion = Boolean(window.matchMedia?.('(prefers-reduced-motion: reduce)').matches);
    if (isLensSwitch && !reduceMotion && lastMorphRepoKey === repoKey && prevCompPosById.size > 0 && nextPosMap.size > 0) {
      let emitted = 0;
      for (const [cid, nextPos] of nextPosMap.entries()) {
        if (emitted >= 48) break;
        const oldPos = prevCompPosById.get(cid);
        if (!oldPos) continue;
        const dist = Math.hypot(nextPos[0] - oldPos[0], nextPos[1] - oldPos[1], nextPos[2] - oldPos[2]);
        if (dist < 0.25) continue;
        const lift = clamp(dist * 0.22, 0.45, 2.6);
        const midY = Math.max(oldPos[1], nextPos[1]) + lift;
        b.addBezierRibbon({
          p0: oldPos,
          p1: [lerp(oldPos[0], nextPos[0], 0.32), midY, lerp(oldPos[2], nextPos[2], 0.32)],
          p2: [lerp(oldPos[0], nextPos[0], 0.68), midY, lerp(oldPos[2], nextPos[2], 0.68)],
          p3: nextPos,
          segments: 18,
          width: 0.056,
          colorStart: palette.transformedCyan,
          colorEnd: palette.highlightGlow,
          alpha: 0.88,
          flowSpeed: 0.8,
          dashMode: 4.0,
          highlight: 1.0,
        });
        emitted++;
      }
      if (emitted > 0) {
        morphStartSec = (performance.now() - startTs) * 0.001;
      }
    }
    prevCompPosById = nextPosMap;
    lastMorphRepoKey = repoKey;
  }

  function rebuildGalaxyScene(state, palette, isLight) {
    const repos = typeof store.getFilteredConstellationRepos === 'function'
      ? store.getFilteredConstellationRepos()
      : store.getConstellationRepos();
    const filterSig = typeof store.getConstellationFilterSignature === 'function'
      ? store.getConstellationFilterSignature()
      : '';
    const layout = computeGalaxyConstellationLayout(repos, {
      activeRepoKey: state.repoKey,
      livePulses: state.constellation?.livePulses || null,
    });
    galaxyLayout = layout;
    galaxyStarByPickId.clear();
    galaxyOrgByPickId.clear();
    shellSlices = [];
    macroComponentAnchors = [];
    currentMode = 'galaxy_constellation';
    currentBounds = layout.bounds;
    cameraFocusOrigin = null;

    sceneCtx = {
      model: state.model,
      pane: store.getPane(paneId) || state.activePane,
      slice: null,
      epochDetail: null,
      historicalDependencies: null,
      fieldId: 'four_reality',
      isMacroMode: true,
      isHypothetical: false,
      cutEdges: [],
    };

    const frameKey = `galaxy:constellation:${filterSig}:${layout.galaxies.length}`;
    const prevSameFilter = lastFrameKey === frameKey && layout.galaxies.length > 0;
    if (!prevSameFilter) {
      const prevWasGalaxy = lastFrameKey.startsWith('galaxy:constellation:');
      lastFrameKey = frameKey;

      const activeStar = state.repoKey ? layout.starByKey.get(state.repoKey) : null;
      if (hasInitialFrame && !prevWasGalaxy && activeStar) {
        cam.target = [...activeStar.pos];
        cam.dist = Math.max(12, activeStar.galaxyRadius * 2.2);
        applyAutoFrame(false);
      } else {

        applyAutoFrame(!hasInitialFrame);
      }
      if (layout.galaxies.length > 0) hasInitialFrame = true;
    }

    const b = createSceneGeometryBuilder();
    const [bcx, bcy, bcz] = layout.bounds.center;
    const constRad = Math.max(12, layout.bounds.radius * 1.06);
    const datumY = (layout.bounds.min?.[1] ?? -4) - 2.6;

    const vf = store.getViewFilters?.('galaxy') || DEFAULT_VIEW_FILTERS.galaxy;

    if (vf.showOrbitalRings) {
      b.addRingXZ(bcx, datumY, bcz, constRad * 0.45, 72, palette.datumRing, palette.datumAlpha * 0.55);
      b.addRingXZ(bcx, datumY, bcz, constRad * 0.92, 96, palette.datumRing, palette.datumAlpha * 0.85);
      b.addRingXZ(bcx, datumY, bcz, constRad * 1.18, 108, palette.datumRing, palette.datumAlpha * 0.45);
    }

    let nextPickId = 1;


    for (let gi = 0; gi < layout.galaxies.length; gi++) {
      const gal = layout.galaxies[gi];
      const orgPickId = nextPickId++;
      galaxyOrgByPickId.set(orgPickId, gal);
      pickWorldPos.set(orgPickId, gal.center);

      const tint = palette.formations[gal.colorIndex % palette.formations.length];
      const brightTint = mixRgb(tint, [0.95, 0.99, 1.0], 0.48);
      const warmCore = mixRgb(tint, [0.98, 0.95, 0.88], 0.55);


      if (vf.showSpiralDust) {
        const haloStartVert = Math.floor(b.shell.len / 13);
        const haloAlpha = (isLight ? 0.032 : 0.038) + (gal.activeCount > 0 ? 0.014 : 0);
        b.addGalaxyHalo(gal.center, gal.radius, tint, haloAlpha, 0.0, orgPickId);
        const haloVertCount = Math.floor(b.shell.len / 13) - haloStartVert;
        if (haloVertCount > 0) {
          shellSlices.push({
            commId: `galaxy:${gal.id}`,
            centroid: [...gal.center],
            radius: gal.radius,
            startVert: haloStartVert,
            vertCount: haloVertCount,
            currentVeil: shellVeilByComm.get(`galaxy:${gal.id}`) ?? 0.0,
            targetVeil: 0.0,
          });
        }
      }


      const coreR = clamp(gal.radius * 0.072, 0.20, 0.36);
      b.addOrbitalBeacon(
        gal.center,
        coreR,
        warmCore,
        [0.52, 0.94, 1.0, gal.activeCount > 0 ? 0.85 : 0.38],
        orgPickId,
        vf.showOrbitalRings ? (isLight ? 0.34 : 0.48) : 0.0,
        { lowPoly: false, noTiltGimbal: true, glowScale: 5.4, glowAlpha: isLight ? 0.34 : 0.68, starburst: true, phase: gi * 0.37 },
      );
      if (vf.showSpiralDust) {
        b.addGlowSprite(gal.center, gal.radius * 1.15, tint, 0, isLight ? 0.22 : 0.34, gi * 0.51);


        const dustPerGal = layout.galaxies.length > 16 ? 64 : (layout.galaxies.length > 8 ? 105 : 156);
        const galSeed = fnv1a32(gal.id || gal.label || `gal_${gi}`);
        const arms = 3;
        for (let d = 0; d < dustPerGal; d++) {
          const armIdx = d % arms;
          const u = Math.pow((d + 0.5) / dustPerGal, 0.78);
          const rDust = gal.radius * (0.12 + u * 0.94);
          const spiralAngle = (armIdx * Math.PI * 2) / arms + u * 2.55 + gi * 0.7;
          const spread = (hashUnit(galSeed + d * 17) - 0.5) * (0.58 + u * 0.72);
          const radJitter = (hashUnit(galSeed + d * 31) - 0.5) * gal.radius * 0.14;
          const ang = spiralAngle + spread;
          const rr = Math.max(0.25, rDust + radJitter);
          const dy = (hashUnit(galSeed + d * 43) - 0.5) * Math.max(0.24, gal.radius * 0.12) * (1 - u * 0.45);
          const motePos = [gal.center[0] + Math.cos(ang) * rr, gal.center[1] + dy, gal.center[2] + Math.sin(ang) * rr];
          const moteCol = mixRgb(warmCore, brightTint, clamp(u * 1.15, 0, 1));
          const moteSize = (0.14 + hashUnit(galSeed + d * 59) * 0.24) * (1.15 - u * 0.45);
          const moteAlpha = (0.34 + hashUnit(galSeed + d * 71) * 0.46) * (1.0 - u * 0.42);
          b.addGlowSprite(motePos, moteSize, moteCol, 3, moteAlpha, hashUnit(galSeed + d * 89));
        }
      }


      if (vf.showOrbitalRings) {
        const outerR = gal.radius * 1.06;
        const ringY = gal.center[1] - 0.12;
        b.addRingXZ(gal.center[0], ringY, gal.center[2], gal.radius * 0.52, 40, tint, isLight ? 0.22 : 0.26);
        b.addRingXZ(gal.center[0], ringY, gal.center[2], outerR, 64, brightTint, isLight ? 0.34 : 0.42);
        b.addTiltedRing(gal.center[0], gal.center[1], gal.center[2], gal.radius * 0.76, 0.22, gi * 0.9, 48, tint, isLight ? 0.14 : 0.18);
        for (let t = 0; t < 24; t++) {
          const ta = (t / 24) * Math.PI * 2;
          const isCardinal = t % 6 === 0;
          const rIn = outerR * (isCardinal ? 0.93 : 0.965);
          const rOut = outerR * (isCardinal ? 1.07 : 1.03);
          b.addLine(
            [gal.center[0] + Math.cos(ta) * rIn, ringY, gal.center[2] + Math.sin(ta) * rIn],
            [gal.center[0] + Math.cos(ta) * rOut, ringY, gal.center[2] + Math.sin(ta) * rOut],
            brightTint,
            isCardinal ? (isLight ? 0.52 : 0.65) : (isLight ? 0.24 : 0.30),
          );
        }


        for (const arm of gal.armStars) {
          const filteredArm = vf.onlyLive ? arm.filter((st) => st.recentlyUpdated || st.isActive) : arm;
          if (filteredArm.length === 0) continue;
          const chain = [gal.center, ...filteredArm.map((st) => st.pos)];
          for (let i = 0; i < chain.length - 1; i++) {
            const a = chain[i];
            const c = chain[i + 1];
            const midY = (a[1] + c[1]) * 0.5 + 0.18;
            b.addBezierRibbon({
              p0: a,
              p1: [lerp(a[0], c[0], 0.35), midY, lerp(a[2], c[2], 0.35)],
              p2: [lerp(a[0], c[0], 0.65), midY, lerp(a[2], c[2], 0.65)],
              p3: c,
              segments: 12,
              width: 0.036,
              colorStart: tint,
              colorEnd: brightTint,
              alpha: isLight ? 0.34 : 0.44,
              flowSpeed: 0.26,
            });
          }
        }
      }
    }


    const denseEstate = layout.stars.length > 140;
    for (let si = 0; si < layout.stars.length; si++) {
      const star = layout.stars[si];
      if (vf.onlyLive && !star.recentlyUpdated && !star.isActive) continue;
      const starPickId = nextPickId++;
      galaxyStarByPickId.set(starPickId, star);
      pickWorldPos.set(starPickId, star.pos);

      const galTint = palette.formations[star.colorIndex % palette.formations.length];
      let col = mixRgb(galTint, palette.posture.observed_unproven, 0.25);
      if (star.recentlyUpdated) {
        col = palette.bornJade;
      } else if (star.posture === 'blocked' || star.posture === 'failed') {
        col = palette.sccColor;
      } else if (star.posture === 'attention_needed' || (Number(star.tasksOpen || 0) > 0 && star.freshness === 'stale')) {
        col = palette.sdpColor;
      } else if (star.posture === 'verified_current' || star.posture === 'quiet_verified') {
        col = mixRgb(palette.posture.verified_current, galTint, 0.28);
      } else if (!star.hasProjection) {
        col = mixRgb(palette.baselineSlate, galTint, 0.25);
      }

      const hiBoost = star.isActive ? 1.0 : (star.recentlyUpdated ? 0.65 : 0.0);
      const emissive = star.isActive ? 0.46 : (star.recentlyUpdated ? 0.36 : 0.16);
      const baseRingAlpha = vf.showOrbitalRings
        ? (star.isActive ? 0.92 : (star.recentlyUpdated ? 0.78 : (isLight ? 0.42 : 0.50)))
        : 0.0;
      const beaconR = star.radius * (star.isActive ? 1.24 : 1.14);
      b.addOrbitalBeacon(
        star.pos,
        beaconR,
        col,
        [emissive, 0.85 + hiBoost * 0.35, 1.0, hiBoost],
        starPickId,
        baseRingAlpha,
        {
          lowPoly: denseEstate && !star.isActive && !star.recentlyUpdated,
          noTiltGimbal: !vf.showOrbitalRings || (denseEstate && !star.isActive && !star.recentlyUpdated),
          phase: (si * 0.19) % 1.0,
          glowScale: star.isActive ? 4.4 : (star.recentlyUpdated ? 3.8 : 3.0),
          glowAlpha: star.isActive ? 0.84 : (star.recentlyUpdated ? 0.72 : 0.48),
          starburst: star.isActive || star.recentlyUpdated,
          sonar: vf.showLivePulses && (star.recentlyUpdated || star.isActive),
        },
      );

      if (star.isActive && vf.showOrbitalRings) {
        b.addRingXZ(star.pos[0], star.pos[1], star.pos[2], beaconR * 2.35, 32, palette.highlightGlow, 0.84);
      }
    }

    uploadSlot(gpuBuffers.solid, b.solid);
    uploadSlot(gpuBuffers.shell, b.shell);
    uploadSlot(gpuBuffers.ribbon, b.ribbon);
    uploadSlot(gpuBuffers.lines, b.lines);
    uploadSlot(gpuBuffers.glow, b.glow);
    uploadSlot(gpuBuffers.pickShell, b.pickShell);
    uploadSlot(gpuBuffers.pickSolid, b.pickSolid);
    uploadSlot(gpuBuffers.pickRibbon, b.pickRibbon);
    pickDirty = true;
  }





  function buildFieldPlaneMutation(b, model, pane, slice, layout, bounds, hi, palette, isLight, fieldId, epochId) {
    const vf = store.getViewFilters?.('field') || DEFAULT_VIEW_FILTERS.field;
    const fMeta = SCALAR_FIELD_BY_ID[fieldId] || SCALAR_FIELD_BY_ID.four_reality;
    activeFieldMeta = {
      fieldId,
      shortLabel: fMeta?.shortLabel || 'Metrics',
      title: fMeta?.title || 'Architectural Metric Field',
    };

    const posOf = (id) => layout?.positions?.get(id) || model.compById.get(id)?.pos || [0, 0, 0];
    const [bcx, , bcz] = bounds.center || [0, 0, 0];
    const planeY = -1.1;

    if (epochId) {
      mutationNotice = 'Historical metric field unavailable at this epoch · Return to HEAD for live scalar relief';
      const r = Math.max(5.5, bounds.radius || 7);
      b.addGlassPlaneXZ(bcx - r, bcx + r, bcz - r, bcz + r, planeY, palette.datumRing, isLight ? 0.14 : 0.16, 0, 0);
      b.addRingXZ(bcx, planeY + 0.02, bcz, r * 0.85, 64, palette.datumRing, palette.datumAlpha * 1.4);
      return { min: [bcx - r, planeY - 1, bcz - r], max: [bcx + r, planeY + 2, bcz + r], center: [bcx, planeY + 0.4, bcz], radius: r };
    }

    const pts = [];
    let minX = Infinity, maxX = -Infinity, minZ = Infinity, maxZ = -Infinity;
    for (const cid of slice?.componentIds || []) {
      if (vf.hideTests && isTestModuleId(cid)) continue;
      const comp = model.compById.get(cid);
      if (!comp) continue;
      const pos = posOf(cid);
      const m = evalFieldMetric(comp, fieldId, model);
      pts.push({ id: cid, comp, x: pos[0], z: pos[2], m });
      if (pos[0] < minX) minX = pos[0];
      if (pos[0] > maxX) maxX = pos[0];
      if (pos[2] < minZ) minZ = pos[2];
      if (pos[2] > maxZ) maxZ = pos[2];
    }

    if (pts.length === 0) {
      if ((slice?.componentIds?.length || 0) > 0) {
        mutationNotice = 'Filtered · 0 matching modules (adjust View Layers)';
      }
      return bounds;
    }

    const rawSpanX = Math.max(4.4, maxX - minX);
    const rawSpanZ = Math.max(4.4, maxZ - minZ);
    const padX = rawSpanX * 0.28 + 2.2;
    const padZ = rawSpanZ * 0.28 + 2.2;
    minX -= padX;
    maxX += padX;
    minZ -= padZ;
    maxZ += padZ;
    const spanX = maxX - minX;
    const spanZ = maxZ - minZ;
    const cx = (minX + maxX) * 0.5;
    const cz = (minZ + maxZ) * 0.5;
    const maxRelief = clamp(Math.hypot(spanX, spanZ) * 0.26, 2.4, 5.4);
    const slabBottomY = planeY - 0.62;


    const gx = 56;
    const gz = 44;
    const vals = new Float32Array(gx * gz);
    const heights = new Float32Array(gx * gz);
    const support = new Float32Array(gx * gz);
    const sigma = Math.max(1.35, Math.hypot(spanX, spanZ) * 0.125);
    const twoSigma2 = 2 * sigma * sigma;
    const r02 = (sigma * 0.26) * (sigma * 0.26);
    const dxStep = spanX / (gx - 1);
    const dzStep = spanZ / (gz - 1);
    const activePts = pts.filter((p) => !p.m.isNull);


    let peakEntry = null;
    for (const pt of activePts) {
      if (!peakEntry || pt.m.val > peakEntry.m.val) peakEntry = pt;
    }
    if (peakEntry) {
      activeFieldMeta.peakId = peakEntry.id;
      activeFieldMeta.peakDisplay = peakEntry.m.display;
    }

    for (let j = 0; j < gz; j++) {
      const z = minZ + j * dzStep;
      const edgeZ = Math.min(j / 3, (gz - 1 - j) / 3, 1);
      for (let i = 0; i < gx; i++) {
        const x = minX + i * dxStep;
        const edgeX = Math.min(i / 3, (gx - 1 - i) / 3, 1);
        const bezelFade = Math.min(edgeX, edgeZ);
        let num = 0, den = 0, supSum = 0;
        for (let k = 0; k < activePts.length; k++) {
          const p = activePts[k];
          const dx = x - p.x;
          const dz = z - p.z;
          const d2 = dx * dx + dz * dz;
          const g = Math.exp(-d2 / twoSigma2);
          const w = g / (d2 + r02);
          num += w * p.m.val;
          den += w;
          supSum += g;
        }
        const env = (1 - Math.exp(-supSum * 1.48)) * bezelFade;
        const idx = j * gx + i;
        const v = den > 1e-9 ? clamp((num / den) * env, 0, 1) : 0;
        vals[idx] = v;
        support[idx] = env;
        heights[idx] = planeY + v * maxRelief;
      }
    }


    const normals = new Array(gx * gz);
    const vColors = new Array(gx * gz);
    const vMetas = new Array(gx * gz);
    const basePlaneCol = isLight ? [0.91, 0.90, 0.86] : [0.055, 0.082, 0.132];
    for (let j = 0; j < gz; j++) {
      const j0 = Math.max(0, j - 1);
      const j1 = Math.min(gz - 1, j + 1);
      const dzSpan = Math.max(1e-4, (j1 - j0) * dzStep);
      for (let i = 0; i < gx; i++) {
        const i0 = Math.max(0, i - 1);
        const i1 = Math.min(gx - 1, i + 1);
        const dxSpan = Math.max(1e-4, (i1 - i0) * dxStep);
        const idx = j * gx + i;
        const dhx = (heights[j * gx + i1] - heights[j * gx + i0]) / dxSpan;
        const dhz = (heights[j1 * gx + i] - heights[j0 * gx + i]) / dzSpan;
        const nl = Math.hypot(-dhx, 1, -dhz) || 1;
        normals[idx] = [-dhx / nl, 1 / nl, -dhz / nl];
        const v = vals[idx];
        const sup = support[idx];
        const ramp = sampleFieldColorRgb(v, isLight);
        vColors[idx] = mixRgb(basePlaneCol, ramp, clamp(sup * 1.18, 0.14, 1.0));
        vMetas[idx] = [v > 0.55 ? (v - 0.55) * 0.28 : 0.02, 0.36 + v * 0.45, 1.0, 0.0];
      }
    }

    if (vf.showSurface) {
      for (let j = 0; j < gz - 1; j++) {
        const z0 = minZ + j * dzStep;
        const z1 = minZ + (j + 1) * dzStep;
        for (let i = 0; i < gx - 1; i++) {
          const x0 = minX + i * dxStep;
          const x1 = minX + (i + 1) * dxStep;
          const i00 = j * gx + i;
          const i10 = i00 + 1;
          const i01 = i00 + gx;
          const i11 = i01 + 1;
          const p00 = [x0, heights[i00], z0];
          const p10 = [x1, heights[i10], z0];
          const p01 = [x0, heights[i01], z1];
          const p11 = [x1, heights[i11], z1];
          b.pushSmoothSolidTri(p00, p01, p11, normals[i00], normals[i01], normals[i11], vColors[i00], vColors[i01], vColors[i11], vMetas[i00], vMetas[i01], vMetas[i11]);
          b.pushSmoothSolidTri(p00, p11, p10, normals[i00], normals[i11], normals[i10], vColors[i00], vColors[i11], vColors[i10], vMetas[i00], vMetas[i11], vMetas[i10]);
        }
      }


      const wallTopCol = isLight ? [0.80, 0.79, 0.75] : [0.09, 0.14, 0.22];
      const wallBotCol = isLight ? [0.72, 0.71, 0.67] : [0.04, 0.065, 0.115];
      const wallMeta = [0.02, 0.35, 1.0, 0.0];
      const pushSkirtSeg = (pTopA, pTopB, nOut) => {
        const pBotA = [pTopA[0], slabBottomY, pTopA[2]];
        const pBotB = [pTopB[0], slabBottomY, pTopB[2]];
        b.pushSmoothSolidTri(pTopA, pBotA, pBotB, nOut, nOut, nOut, wallTopCol, wallBotCol, wallBotCol, wallMeta, wallMeta, wallMeta);
        b.pushSmoothSolidTri(pTopA, pBotB, pTopB, nOut, nOut, nOut, wallTopCol, wallBotCol, wallTopCol, wallMeta, wallMeta, wallMeta);
      };
      for (let i = 0; i < gx - 1; i++) {
        const x0 = minX + i * dxStep;
        const x1 = minX + (i + 1) * dxStep;
        pushSkirtSeg([x0, heights[i], minZ], [x1, heights[i + 1], minZ], [0, 0, -1]);
        const jLast = (gz - 1) * gx;
        pushSkirtSeg([x1, heights[jLast + i + 1], maxZ], [x0, heights[jLast + i], maxZ], [0, 0, 1]);
      }
      for (let j = 0; j < gz - 1; j++) {
        const z0 = minZ + j * dzStep;
        const z1 = minZ + (j + 1) * dzStep;
        pushSkirtSeg([minX, heights[(j + 1) * gx], z1], [minX, heights[j * gx], z0], [-1, 0, 0]);
        pushSkirtSeg([maxX, heights[j * gx + gx - 1], z0], [maxX, heights[(j + 1) * gx + gx - 1], z1], [1, 0, 0]);
      }

      b.addGlassPlaneXZ(minX - 0.24, maxX + 0.24, minZ - 0.24, maxZ + 0.24, slabBottomY - 0.01, palette.datumRing, isLight ? 0.14 : 0.20, 0, 0);
    }


    const frameY = planeY + 0.015;
    const frameAlpha = isLight ? 0.44 : 0.56;
    const baseFrameAlpha = isLight ? 0.34 : 0.42;
    const bezelCol = mixRgb(palette.transformedCyan, palette.datumRing, 0.45);
    for (const [yLine, aLine] of [[frameY, frameAlpha], [slabBottomY, baseFrameAlpha]]) {
      b.addLine([minX, yLine, minZ], [maxX, yLine, minZ], bezelCol, aLine);
      b.addLine([maxX, yLine, minZ], [maxX, yLine, maxZ], bezelCol, aLine);
      b.addLine([maxX, yLine, maxZ], [minX, yLine, maxZ], bezelCol, aLine);
      b.addLine([minX, yLine, maxZ], [minX, yLine, minZ], bezelCol, aLine);
    }
    if (vf.showSurface) {

      for (const frac of [0.33, 0.66]) {
        const gy = lerp(slabBottomY, planeY, frac);
        b.addLine([minX - 0.01, gy, minZ - 0.01], [maxX + 0.01, gy, minZ - 0.01], palette.datumRing, 0.20);
        b.addLine([maxX + 0.01, gy, minZ - 0.01], [maxX + 0.01, gy, maxZ + 0.01], palette.datumRing, 0.20);
        b.addLine([maxX + 0.01, gy, maxZ + 0.01], [minX - 0.01, gy, maxZ + 0.01], palette.datumRing, 0.20);
        b.addLine([minX - 0.01, gy, maxZ + 0.01], [minX - 0.01, gy, minZ - 0.01], palette.datumRing, 0.20);
      }
      for (const [cxC, czC] of [[minX, minZ], [maxX, minZ], [maxX, maxZ], [minX, maxZ]]) {
        b.addCylinderSpire([cxC, slabBottomY, czC], 0.065, 0.045, planeY - slabBottomY + 0.14, bezelCol, [0.22, 0.7, 1.0, 0.2], 0);
      }


      const gridAlpha = isLight ? 0.12 : 0.14;
      for (let j = 4; j < gz - 2; j += 4) {
        const z = minZ + j * dzStep;
        for (let i = 0; i < gx - 1; i++) {
          b.addLine(
            [minX + i * dxStep, heights[j * gx + i] + 0.014, z],
            [minX + (i + 1) * dxStep, heights[j * gx + i + 1] + 0.014, z],
            palette.datumRing,
            gridAlpha,
          );
        }
      }
      for (let i = 4; i < gx - 2; i += 4) {
        const x = minX + i * dxStep;
        for (let j = 0; j < gz - 1; j++) {
          b.addLine(
            [x, heights[j * gx + i] + 0.014, minZ + j * dzStep],
            [x, heights[(j + 1) * gx + i] + 0.014, minZ + (j + 1) * dzStep],
            palette.datumRing,
            gridAlpha,
          );
        }
      }
    }


    const levels = [0.16, 0.30, 0.44, 0.58, 0.72, 0.86];
    const MS_TABLE = {
      1: [[3, 2]], 2: [[2, 1]], 3: [[3, 1]], 4: [[0, 1]],
      5: [[0, 3], [1, 2]], 6: [[0, 2]], 7: [[0, 3]], 8: [[0, 3]],
      9: [[0, 2]], 10: [[0, 1], [2, 3]], 11: [[0, 1]], 12: [[3, 1]],
      13: [[2, 1]], 14: [[3, 2]],
    };
    const contourEdgePt = (eIdx, i, j, v00, v10, v11, v01, thr, yLevel) => {
      const interp = (a, bVal) => {
        const d = bVal - a;
        if (Math.abs(d) < 1e-6) return 0.5;
        return clamp((thr - a) / d, 0, 1);
      };
      if (eIdx === 0) return [minX + (i + interp(v00, v10)) * dxStep, yLevel, minZ + j * dzStep];
      if (eIdx === 1) return [minX + (i + 1) * dxStep, yLevel, minZ + (j + interp(v10, v11)) * dzStep];
      if (eIdx === 2) return [minX + (i + interp(v01, v11)) * dxStep, yLevel, minZ + (j + 1) * dzStep];
      return [minX + i * dxStep, yLevel, minZ + (j + interp(v00, v01)) * dzStep];
    };

    if (vf.showContours) {
      for (let li = 0; li < levels.length; li++) {
        const thr = levels[li];
        const isMajor = li % 2 === 1;
        const yLevel = planeY + thr * maxRelief + 0.032;
        const cRgb = isMajor
          ? mixRgb(sampleFieldColorRgb(thr, isLight), isLight ? [0.12, 0.16, 0.24] : [0.94, 0.98, 1.0], isLight ? 0.52 : 0.65)
          : mixRgb(sampleFieldColorRgb(thr, isLight), palette.datumRing, 0.35);
        const cAlpha = isMajor ? (isLight ? 0.64 : 0.72) : (isLight ? 0.30 : 0.34);
        for (let j = 0; j < gz - 1; j++) {
          for (let i = 0; i < gx - 1; i++) {
            const i00 = j * gx + i;
            const v00 = vals[i00], v10 = vals[i00 + 1], v11 = vals[i00 + gx + 1], v01 = vals[i00 + gx];
            const mask = (v00 >= thr ? 8 : 0) | (v10 >= thr ? 4 : 0) | (v11 >= thr ? 2 : 0) | (v01 >= thr ? 1 : 0);
            const segs = MS_TABLE[mask];
            if (!segs) continue;
            for (const [eA, eB] of segs) {
              b.addLine(
                contourEdgePt(eA, i, j, v00, v10, v11, v01, thr, yLevel),
                contourEdgePt(eB, i, j, v00, v10, v11, v01, thr, yLevel),
                cRgb,
                cAlpha,
              );
            }
          }
        }
      }
    }


    const sortedActiveVals = activePts.map((p) => p.m.val).sort((a, bVal) => a - bVal);
    const hotspotCut = sortedActiveVals.length > 0
      ? Math.min(peakEntry?.m.val ?? 0.45, Math.max(0.40, sortedActiveVals[Math.floor(sortedActiveVals.length * 0.65)] ?? 0.45))
      : 0.45;
    const peakPosById = new Map();
    for (const p of pts) {
      const comp = p.comp;
      const m = p.m;
      const isHotspot = !m.isNull && (m.val >= hotspotCut || p.id === peakEntry?.id);
      if (vf.onlyHotspots && !isHotspot && !hi.activeCompIds.has(p.id)) continue;
      const isActive = hi.activeCompIds.has(p.id);
      const isNeighbor = hi.neighborCompIds.has(p.id);
      const dim = hi.hasFocus && !isActive && !isNeighbor ? 0.55 : 1.0;

      const gxF = clamp((p.x - minX) / dxStep, 0, gx - 1);
      const gzF = clamp((p.z - minZ) / dzStep, 0, gz - 1);
      const surfaceY = heights[Math.round(gzF) * gx + Math.round(gxF)];
      const measuredY = planeY + (m.isNull ? 0.04 : m.val * maxRelief);
      const peakY = Math.max(surfaceY, measuredY);
      const spireH = m.isNull ? 0.16 : clamp(0.24 + m.val * 0.42, 0.22, 0.68);
      const basePos = [p.x, peakY + 0.02, p.z];
      const topPos = [p.x, peakY + spireH + 0.12, p.z];
      peakPosById.set(p.id, vf.showSpires ? topPos : [p.x, peakY + 0.08, p.z]);

      if (!vf.showSpires) continue;

      const pickId = registerRendered({
        primitive_id: `scalar_field_locus:${paneId}:${fieldId}:${p.id}`,
        primitive_kind: 'scalar_field_locus',
        title: `${p.id} · ${fMeta?.shortLabel || fieldId}`,
        subtitle: `${fMeta?.title || fieldId}: ${m.display}`,
        subject_refs: [`component:${p.id}`, `repo:${model.repository}`, `rev:${model.headShort}`],
        revision_clock: {
          source_rev: model.headSha,
          governance_rev: comp.binding?.revision_sha || null,
          source_clock: comp.lastTouchedClock || model.extractedAt,
          governance_clock: comp.binding ? model.extractedAt : null,
        },
        derivation: {
          formula_or_method: `3D harmonic topographic relief & iso-contour surface over architectural (X,Z) for ${fMeta?.title || fieldId}`,
          parameters: {
            field_id: fieldId,
            normalized_potential: m.isNull ? null : Number(m.val.toFixed(4)),
            raw_value: m.raw,
            laplacian_xz: [Number(p.x.toFixed(3)), Number(p.z.toFixed(3))],
          },
          is_computed_representation: true,
        },
        epistemic_class: 'computed_structural_representation',
        coverage_and_limits:
          `COMPUTED 3D METRIC SURFACE: Interpolated terrain between discrete module loci does NOT represent unobserved files. ${fMeta?.limits || ''}`,
        summary_facts: [
          `Module: ${p.id} (${comp.fileCount} files, layer=${comp.layer})`,
          `Measured ${fMeta?.label || fieldId}: ${m.display}${m.isNull ? ' (isolated, null_never_zero)' : ` (norm=${m.val.toFixed(3)})`}`,
          `Coupling: Ca=${comp.ca}, Ce=${comp.ce}, I=${comp.instability === null ? 'n/a' : comp.instability.toFixed(2)}, C_B=${(comp.cb_dir || 0).toFixed(4)}`,
        ],
        representation: 'field',
        pane_id: paneId,
        drilldown_available: { isolate_neighborhood: true, open_source: true, amnion: true },
        metadata: { shortId: p.id, componentId: p.id, fieldId, value: m.isNull ? null : m.val, display: m.display },
      });
      pickWorldPos.set(pickId, topPos);

      const peakCol = m.isNull
        ? palette.baselineSlate
        : (comp.inScc && fieldId === 'sdp_instability' ? palette.sccColor : sampleFieldColorRgb(m.val, isLight));
      const beaconCol = mixRgb(peakCol, isActive ? palette.highlightGlow : [0.92, 0.97, 1.0], isActive ? 0.42 : 0.16);
      const hiVal = isActive ? 1.0 : (isNeighbor ? 0.35 : 0.0);


      const spireStemH = m.isNull ? 0.18 : clamp(0.36 + m.val * 0.52, 0.34, 0.88);
      const orbPos = [p.x, peakY + spireStemH + 0.16, p.z];
      peakPosById.set(p.id, orbPos);
      pickWorldPos.set(pickId, orbPos);

      b.addLine([p.x, slabBottomY + 0.02, p.z], [p.x, peakY + 0.02, p.z], beaconCol, (isActive ? 0.85 : 0.32) * dim);
      b.addRingXZ(p.x, peakY + 0.03, p.z, 0.26 + (isActive ? 0.14 : 0), 24, beaconCol, (isActive ? 0.92 : 0.56) * dim);
      if (m.val >= 0.65 || isActive) {
        b.addRingXZ(p.x, peakY + 0.03, p.z, 0.44 + (isActive ? 0.16 : 0), 28, beaconCol, (isActive ? 0.65 : 0.34) * dim);
      }

      if (m.isNull) {
        b.addBox(basePos, [0.18, 0.14, 0.18], palette.baselineSlate, [0.05, 0.4, 0.7, hiVal], pickId, 0.65);
      } else {
        b.addCylinderSpire(
          [p.x, peakY + 0.02, p.z],
          0.072,
          0.028,
          spireStemH,
          mixRgb(beaconCol, [0.85, 0.92, 1.0], 0.25),
          [0.18 + hiVal * 0.25, 0.7, 1.0, hiVal],
          pickId,
        );
        const orbR = clamp(0.13 + m.val * 0.10, 0.13, 0.24);
        b.addOrbitalBeacon(
          orbPos,
          orbR,
          beaconCol,
          [0.28 + m.val * 0.24 + hiVal * 0.32, 0.82 + hiVal * 0.3, 1.0, hiVal],
          pickId,
          (isActive ? 0.92 : 0.52) * dim,
          {
            noTiltGimbal: !isActive && m.val < 0.75,
            glowScale: isActive ? 4.8 : (m.val >= 0.7 ? 4.2 : 3.2),
            glowAlpha: (isActive ? 0.88 : (0.38 + m.val * 0.42)) * dim,
            starburst: isActive || m.val >= 0.85,
            sonar: isActive,
          },
        );
      }

      const tags = [];
      if (comp.inScc) tags.push({ text: 'Cycle', color: palette.hudScc });
      if (m.isNull) tags.push({ text: 'N/A', color: palette.hudTextMuted });
      labelAnchors.push({
        kind: 'component',
        pickId,
        worldPos: [p.x, orbPos[1] + 0.30, p.z],
        title: p.id,
        subtitle: `${fMeta?.shortLabel || fieldId}: ${m.display} · in ${comp.ca} · out ${comp.ce}`,
        detailLine: buildPointedComponentDetails(comp, model, null, null).detailLine,
        dotColor: rgbToCss(beaconCol),
        tags,
        priority: (isActive ? 950 : isNeighbor ? 520 : 120) + m.val * 220 + (comp.inScc ? 45 : 0),
        isActive,
        isMuted: Boolean(hi.hasFocus && !isActive && !isNeighbor),
      });
    }


    if (vf.showEdges) {
      for (const ek of slice?.edgeKeys || []) {
        const e = model.edgeByKey.get(ek);
        if (!e) continue;
        const a = peakPosById.get(e.from);
        const bPos = peakPosById.get(e.to);
        if (!a || !bPos) continue;
        const hot = hi.activeCompIds.has(e.from) || hi.activeCompIds.has(e.to) || hi.activeEdgeKeys.has(e.key);
        const lift = clamp(Math.hypot(bPos[0] - a[0], bPos[2] - a[2]) * 0.16, 0.35, 1.8);
        const midY = Math.max(a[1], bPos[1]) + lift;
        const p1 = [a[0] + (bPos[0] - a[0]) * 0.32, midY, a[2] + (bPos[2] - a[2]) * 0.32];
        const p2 = [a[0] + (bPos[0] - a[0]) * 0.68, midY, a[2] + (bPos[2] - a[2]) * 0.68];
        const eCol = e.isSccEdge ? palette.sccColor : e.isSdpViolation ? palette.sdpColor : palette.edgeBase;
        if (hot) {
          b.addBezierRibbon({
            p0: a, p1, p2, p3: bPos,
            segments: 18,
            width: 0.052,
            colorStart: eCol,
            colorEnd: mixRgb(eCol, palette.highlightGlow, 0.35),
            alpha: 0.88,
            flowSpeed: 0.55,
            dashMode: e.isSccEdge ? 2.5 : 0,
            highlight: 0.85,
          });
        } else {
          for (let s = 0; s < 10; s++) {
            b.addLine(
              evalCubicBezier(a, p1, p2, bPos, s / 10),
              evalCubicBezier(a, p1, p2, bPos, (s + 1) / 10),
              eCol,
              hi.hasFocus ? 0.08 : (isLight ? 0.18 : 0.22),
            );
          }
        }
      }
    }

    const r = Math.hypot(spanX * 0.5, spanZ * 0.5);
    return {
      min: [minX, planeY, minZ],
      max: [maxX, planeY + maxRelief + 1.0, maxZ],
      center: [cx, planeY + maxRelief * 0.36, cz],
      radius: Math.max(4.5, r),
    };
  }

  function buildMatrixPlaneMutation(b, model, pane, slice, hi, palette, isLight) {
    const vf = store.getViewFilters?.('matrix') || DEFAULT_VIEW_FILTERS.matrix;
    const historical = pane.epochId ? store.getPaneHistoricalMatrix(paneId) : null;
    if (pane.epochId && historical?.status !== 'observed') {
      mutationNotice = historical?.status === 'loading'
        ? 'Loading historical dependency matrix…'
        : 'Historical dependency matrix unavailable at this epoch';
      b.addGlassPlaneXZ(-5, 5, -5, 5, -0.6, palette.datumRing, isLight ? 0.14 : 0.16, 0, 0);
      return { min: [-5, -1, -5], max: [5, 1, 5], center: [0, 0, 0], radius: 7.2 };
    }
    const rawOrder = historical?.order || (slice ? store.getTarjanOrder(slice.id) : null);
    if (!rawOrder || rawOrder.orderedIds.length === 0) {
      return { min: [-5, -1, -5], max: [5, 1, 5], center: [0, 0, 0], radius: 7.0 };
    }
    let order = rawOrder;
    if (vf.hideTests) {
      const keptIds = rawOrder.orderedIds.filter((id) => !isTestModuleId(id));
      if (keptIds.length === 0) {
        mutationNotice = 'Filtered · 0 matching modules (adjust View Layers)';
        b.addGlassPlaneXZ(-5, 5, -5, 5, -0.6, palette.datumRing, isLight ? 0.14 : 0.16, 0, 0);
        return { min: [-5, -1, -5], max: [5, 1, 5], center: [0, 0, 0], radius: 7.0 };
      }
      const idxMap = new Map(keptIds.map((id, idx) => [id, idx]));
      const filteredCells = [];
      for (const c of rawOrder.cells || []) {
        if (!idxMap.has(c.from) || !idxMap.has(c.to)) continue;
        const row = idxMap.get(c.from);
        const col = idxMap.get(c.to);
        filteredCells.push({ ...c, row, col, isAboveDiagonal: col > row });
      }
      const filteredBlocks = [];
      for (const blk of rawOrder.sccBlocks || []) {
        const blockMembers = rawOrder.orderedIds.slice(blk.start, blk.end + 1).filter((id) => idxMap.has(id));
        if (blockMembers.length < 2) continue;
        const indices = blockMembers.map((id) => idxMap.get(id));
        filteredBlocks.push({ ...blk, start: Math.min(...indices), end: Math.max(...indices) });
      }
      order = { ...rawOrder, orderedIds: keptIds, cells: filteredCells, sccBlocks: filteredBlocks };
    }

    const n = order.orderedIds.length;
    const planeY = -0.6;
    const side = clamp(n * 1.04, 9.6, 19.5);
    const half = side * 0.5;
    const cell = side / n;
    const x0 = -half;
    const z0 = -half;


    const deckPad = 0.52;
    const deckH = 0.32;
    const deckCol = isLight ? [0.87, 0.86, 0.82] : [0.065, 0.095, 0.155];
    b.addBox([0, planeY - deckH, 0], [half + deckPad, deckH, half + deckPad], deckCol, [0.02, 0.42, 1.0, 0.0], 0);
    b.addGlassPlaneXZ(x0 - deckPad, x0 + side + deckPad, z0 - deckPad, z0 + side + deckPad, planeY + 0.008, palette.transformedCyan, isLight ? 0.08 : 0.11, 0, 0);


    const fy = planeY + 0.02;
    const bezelCol = mixRgb(palette.transformedCyan, palette.datumRing, 0.42);
    b.addLine([x0, fy, z0], [x0 + side, fy, z0], bezelCol, isLight ? 0.50 : 0.62);
    b.addLine([x0 + side, fy, z0], [x0 + side, fy, z0 + side], bezelCol, isLight ? 0.50 : 0.62);
    b.addLine([x0 + side, fy, z0 + side], [x0, fy, z0 + side], bezelCol, isLight ? 0.50 : 0.62);
    b.addLine([x0, fy, z0 + side], [x0, fy, z0], bezelCol, isLight ? 0.50 : 0.62);
    for (const [bxC, bzC] of [[x0 - deckPad, z0 - deckPad], [x0 + side + deckPad, z0 - deckPad], [x0 + side + deckPad, z0 + side + deckPad], [x0 - deckPad, z0 + side + deckPad]]) {
      b.addCylinderSpire([bxC, planeY - deckH, bzC], 0.075, 0.05, deckH + 0.16, bezelCol, [0.24, 0.72, 1.0, 0.25], 0);
    }


    for (let i = 1; i < n; i++) {
      const isMaj = i % 4 === 0;
      const ga = isMaj ? (isLight ? 0.28 : 0.30) : (isLight ? 0.12 : 0.14);
      const gxPos = x0 + i * cell;
      const gzPos = z0 + i * cell;
      b.addLine([gxPos, fy, z0], [gxPos, fy, z0 + side], palette.datumRing, ga);
      b.addLine([x0, fy, gzPos], [x0 + side, fy, gzPos], palette.datumRing, ga);
    }


    if (vf.showDiagonal) {
      b.addBezierRibbon({
        p0: [x0, fy + 0.02, z0],
        p1: [x0 + side * 0.33, fy + 0.02, z0 + side * 0.33],
        p2: [x0 + side * 0.66, fy + 0.02, z0 + side * 0.66],
        p3: [x0 + side, fy + 0.02, z0 + side],
        segments: 16,
        width: 0.042,
        colorStart: palette.transformedCyan,
        colorEnd: mixRgb(palette.transformedCyan, palette.highlightGlow, 0.45),
        alpha: isLight ? 0.55 : 0.68,
        flowSpeed: 0.22,
      });
      for (let i = 0; i < n; i++) {
        const cxCell = x0 + (i + 0.5) * cell;
        const czCell = z0 + (i + 0.5) * cell;
        const dHalf = cell * 0.28;
        b.addBox(
          [cxCell, planeY + 0.01, czCell],
          [dHalf, 0.06, dHalf],
          isLight ? [0.76, 0.80, 0.86] : [0.14, 0.24, 0.36],
          [0.14, 0.55, 1.0, 0.0],
          0,
        );
      }
    }


    if (vf.showCycleCells && Array.isArray(order.sccBlocks)) {
      for (const blk of order.sccBlocks) {
        const bx0 = x0 + blk.start * cell;
        const bx1 = x0 + (blk.end + 1) * cell;
        const bz0 = z0 + blk.start * cell;
        const bz1 = z0 + (blk.end + 1) * cell;
        const by = fy + 0.03;
        b.addLine([bx0, by, bz0], [bx1, by, bz0], palette.sccColor, 0.92);
        b.addLine([bx1, by, bz0], [bx1, by, bz1], palette.sccColor, 0.92);
        b.addLine([bx1, by, bz1], [bx0, by, bz1], palette.sccColor, 0.92);
        b.addLine([bx0, by, bz1], [bx0, by, bz0], palette.sccColor, 0.92);
        for (const [pxC, pzC] of [[bx0, bz0], [bx1, bz0], [bx1, bz1], [bx0, bz1]]) {
          b.addCylinderSpire([pxC, planeY + 0.01, pzC], 0.055, 0.03, 0.48, palette.sccColor, [0.46, 0.85, 1.0, 0.7], 0);
        }
        b.addGlowSprite([(bx0 + bx1) * 0.5, planeY + 0.35, (bz0 + bz1) * 0.5], Math.max(0.85, (bx1 - bx0) * 0.95), palette.sccColor, 0, 0.34, blk.start * 0.2);
      }
    }


    const maxLabels = n <= 16 ? n : 14;
    const labelStride = Math.max(1, Math.ceil(n / maxLabels));
    const selRec = store.selectedRecord;
    const selMeta = selRec?.metadata || null;

    for (let i = 0; i < n; i++) {
      const cid = order.orderedIds[i];
      const comp = model.compById.get(cid);
      const isHot = hi.activeCompIds.has(cid);
      const record = historical
        ? store.historicalMatrixRecord(paneId, 'component_node', cid, historical)
        : comp && {
            primitive_id: `component_node:${paneId}:${cid}`,
            primitive_kind: 'component_node',
            title: cid,
            subtitle: `Matrix Row/Col ${i + 1} · Layer ${order.layerOfId?.get(cid) ?? comp.dagLayer} · ${comp.fileCount} files`,
            subject_refs: [`component:${cid}`, `repo:${model.repository}`, `rev:${model.headShort}`],
            revision_clock: {
              source_rev: model.headSha,
              governance_rev: comp.binding?.revision_sha || null,
              source_clock: comp.lastTouchedClock || model.extractedAt,
              governance_clock: comp.binding ? model.extractedAt : null,
            },
            derivation: {
              formula_or_method: 'Tarjan Condensation-DAG topological ordering on 3D Dependency Matrix Plane',
              parameters: { dsm_index: i, dag_layer: order.layerOfId?.get(cid) ?? comp.dagLayer, in_scc: comp.inScc },
              is_computed_representation: false,
            },
            epistemic_class: comp.fourRealityPosture,
            coverage_and_limits: 'Static committed module boundary at HEAD; static dependency metrics do not imply runtime call frequencies.',
            summary_facts: [
              `Module: ${cid} (${comp.fileCount} files, ${(comp.sourceBytes / 1024).toFixed(1)} KB)`,
              `Coupling: Ca=${comp.ca}, Ce=${comp.ce}, I=${comp.instability === null ? 'n/a' : comp.instability.toFixed(2)}`,
            ],
            representation: 'matrix',
            pane_id: paneId,
            drilldown_available: { isolate_neighborhood: true, open_source: true, amnion: true },
            metadata: { shortId: cid, componentId: cid, dsmIndex: i },
          };
      const rowPickId = record ? registerRendered(record) : 0;
      const rowPos = [x0 - 0.34, planeY, z0 + (i + 0.5) * cell];
      const colPos = [x0 + (i + 0.5) * cell, planeY, z0 - 0.34];
      if (rowPickId) pickWorldPos.set(rowPickId, [rowPos[0], planeY + 0.2, rowPos[2]]);
      const axisCol = comp?.inScc ? palette.sccColor : (isHot ? palette.highlightGlow : palette.edgeBase);
      const markerHalf = Math.min(0.20, cell * 0.30);
      b.addBox(rowPos, [markerHalf, isHot ? 0.26 : 0.12, markerHalf], axisCol, [isHot ? 0.35 : 0.08, 0.5, 1.0, isHot ? 0.9 : 0], rowPickId);
      b.addBox(colPos, [markerHalf, isHot ? 0.26 : 0.12, markerHalf], axisCol, [isHot ? 0.35 : 0.08, 0.5, 1.0, isHot ? 0.9 : 0], rowPickId);

      if (i % labelStride === 0 || isHot) {
        labelAnchors.push({
          kind: 'component',
          pickId: rowPickId,
          worldPos: [x0 - 0.56, planeY + 0.22, z0 + (i + 0.5) * cell],
          title: cid,
          subtitle: isHot ? `Row ${i + 1} · in ${comp?.ca ?? 0} · out ${comp?.ce ?? 0}` : '',
          dotColor: rgbToCss(axisCol),
          tags: comp?.inScc ? [{ text: 'Cycle', color: palette.hudScc }] : [],
          priority: (isHot ? 900 : 180) - i,
          isActive: isHot,
          isMuted: Boolean(hi.hasFocus && !isHot && !hi.neighborCompIds.has(cid)),
        });

        if (n <= 12 || isHot) {
          labelAnchors.push({
            kind: 'matrix_col',
            pickId: rowPickId,
            worldPos: [x0 + (i + 0.5) * cell, planeY + 0.22, z0 - 0.56],
            title: cid.length > 16 ? `${cid.slice(0, 14)}…` : cid,
            subtitle: '',
            dotColor: rgbToCss(axisCol),
            tags: [],
            priority: (isHot ? 640 : 110) - i,
            isActive: isHot,
            isMuted: Boolean(hi.hasFocus && !isHot && !hi.neighborCompIds.has(cid)),
          });
        }
      }
    }


    let maxH = 0.6;
    for (const c of order.cells) {
      const isFeedback = c.isScc;
      const isCycleCell = Boolean(isFeedback);
      const isFragileCell = Boolean(!isCycleCell && c.isSdp);
      const isHealthyCell = !isCycleCell && !isFragileCell;
      if (isCycleCell && !vf.showCycleCells) continue;
      if (isFragileCell && !vf.showFragileCells) continue;
      if (isHealthyCell && !vf.showHealthyCells) continue;
      const cellRecord = historical
        ? store.historicalMatrixRecord(paneId, 'matrix_cell', c.historicalId, historical)
        : matrixCellRecord(c, model, paneId);
      const cellPickId = cellRecord ? registerRendered(cellRecord) : 0;
      const cxCell = x0 + (c.col + 0.5) * cell;
      const czCell = z0 + (c.row + 0.5) * cell;
      const prismH = clamp(0.34 + Math.log2(1 + (c.weight || 1)) * 0.48 + (isFeedback ? 0.44 : 0), 0.34, 2.85);
      if (prismH > maxH) maxH = prismH;
      const prismHalf = cell * 0.35;

      const isCellHot = c.edgeKeys.some(key => hi.activeEdgeKeys.has(key)) ||
        (selRec?.primitive_kind === 'matrix_cell' && selMeta?.row === c.row && selMeta?.col === c.col) ||
        (hi.activeCompIds.has(c.from) && hi.activeCompIds.has(c.to));
      const baseCol = isFeedback
        ? palette.sccColor
        : c.isSdp
          ? palette.sdpColor
          : palette.transformedCyan;
      const cellCol = isCellHot ? mixRgb(baseCol, palette.highlightGlow, 0.36) : baseCol;
      const dim = hi.hasFocus && !isCellHot && !hi.activeCompIds.has(c.from) && !hi.activeCompIds.has(c.to) ? 0.45 : 1.0;
      const bodyCol = mixRgb(cellCol, isLight ? [0.86, 0.86, 0.86] : [0.07, 0.12, 0.22], 1 - dim * 0.85);
      const capCol = mixRgb(cellCol, [0.95, 0.99, 1.0], 0.38);


      b.addBox(
        [cxCell, planeY + 0.015, czCell],
        [prismHalf * 1.08, 0.07, prismHalf * 1.08],
        mixRgb(cellCol, isLight ? [0.72, 0.75, 0.80] : [0.06, 0.10, 0.18], 0.52),
        [0.12, 0.55, 1.0, 0.0],
        cellPickId,
      );
      b.addBox(
        [cxCell, planeY + 0.085, czCell],
        [prismHalf * 0.88, Math.max(0.18, prismH - 0.16), prismHalf * 0.88],
        bodyCol,
        [(isCellHot ? 0.44 : (isFeedback ? 0.28 : 0.14)), 0.72, 1.0, isCellHot ? 1.0 : 0.0],
        cellPickId,
      );
      b.addBox(
        [cxCell, planeY + prismH - 0.075, czCell],
        [prismHalf * 0.76, 0.09, prismHalf * 0.76],
        capCol,
        [(isCellHot ? 0.62 : (isFeedback ? 0.48 : 0.28)), 0.9, 1.0, isCellHot ? 1.0 : (isFeedback ? 0.6 : 0.0)],
        cellPickId,
      );
      if (isCellHot || isFeedback || c.isSdp || (c.weight || 1) >= 2) {
        b.addGlowSprite(
          [cxCell, planeY + prismH + 0.06, czCell],
          Math.max(0.45, cell * (isFeedback || isCellHot ? 1.35 : 0.95)),
          cellCol,
          0,
          (isCellHot ? 0.82 : isFeedback ? 0.64 : 0.36) * dim,
          (c.row * 7 + c.col * 13) * 0.07,
        );
        if (isFeedback) {
          b.addGlowSprite([cxCell, planeY + prismH + 0.08, czCell], Math.max(0.65, cell * 1.6), palette.sccColor, 1, 0.52 * dim, (c.row + c.col) * 0.19);
        }
      }
      if (cellPickId) pickWorldPos.set(cellPickId, [cxCell, planeY + prismH + 0.12, czCell]);


      if (vf.showHoverArcs && selRec?.primitive_kind === 'matrix_cell' && selMeta?.row === c.row && selMeta?.col === c.col) {
        const pRow = [x0 - 0.34, planeY + 0.24, czCell];
        const pCol = [cxCell, planeY + 0.24, z0 - 0.34];
        const arcY = planeY + prismH + 1.85;
        b.addBezierRibbon({
          p0: pRow,
          p1: [x0 + (cxCell - x0) * 0.35, arcY, czCell],
          p2: [cxCell, arcY, z0 + (czCell - z0) * 0.35],
          p3: pCol,
          segments: 24,
          width: 0.072,
          colorStart: cellCol,
          colorEnd: palette.highlightGlow,
          alpha: 0.94,
          flowSpeed: 0.65,
          dashMode: isFeedback ? 2.5 : 0,
          highlight: 1.0,
        });
      }
    }

    matrixPlaneMeta = { x0, z0, side, cell, n, planeY, order };
    return {
      min: [x0 - 0.8, planeY, z0 - 0.8],
      max: [x0 + side + 0.8, planeY + maxH + 1.2, z0 + side + 0.8],
      center: [0, planeY + maxH * 0.25, 0],
      radius: Math.max(5.2, half * 1.48),
    };
  }

  function buildSpacetimeStrataMutation(b, model, pane, slice, layout, bounds, hi, palette, isLight) {
    const vf = store.getViewFilters?.('spacetime') || DEFAULT_VIEW_FILTERS.spacetime;
    const posOf = (id) => layout?.positions?.get(id) || model.compById.get(id)?.pos || [0, 0, 0];
    const [bcx, , bcz] = bounds.center || [0, 0, 0];
    const rawEpochs = Array.isArray(model.epochs) ? model.epochs : [];
    const epochs = rawEpochs.length > 0
      ? rawEpochs.slice(-14)
      : [{
          epoch_id: 'head',
          index: 0,
          label: `HEAD (${model.headShort || 'current'})`,
          from_short: model.headShort || 'HEAD',
          to_short: model.headShort || 'HEAD',
          to_sha: model.headSha || '',
          date_end: model.extractedAt || '',
          commit_count: model.contributions?.length || 0,
          checkpoint_count: 0,
          pr_linked_count: 0,
          unlinked_count: 0,
          headline: 'Current architectural snapshot',
          epistemic_class: 'historical_epoch_stratum',
        }];

    if (model.sourceFree && rawEpochs.length <= 1) {
      mutationNotice = 'Published structural snapshot · Connect local Git history for multi-epoch strata';
    }

    const strataR = clamp((bounds.radius || 7) * 0.94, 4.8, 11.8);
    const scaleXZ = bounds.radius > 0.1 ? (strataR * 0.78) / bounds.radius : 1.0;
    const epCount = epochs.length;
    const totalH = epCount <= 1 ? 0.8 : clamp((epCount - 1) * 1.62, 3.6, 12.0);
    const stepY = epCount > 1 ? totalH / (epCount - 1) : 0;
    const baseY = -totalH * 0.48;


    if (model.anchor) {
      const gPos = [bcx - strataR * 1.12, baseY - 0.12, bcz + strataR * 0.26];
      const gPickId = registerRendered({
        primitive_id: `genesis_anchor:${paneId}:${model.repoKey}`,
        primitive_kind: 'genesis_anchor',
        title: `Genesis Anchor (${model.anchor.anchor_short_sha || 'init'})`,
        subtitle: model.anchor.anchor_date ? model.anchor.anchor_date.slice(0, 10) : 'Historical origin',
        subject_refs: [`repo:${model.repository}`, `commit:${model.anchor.anchor_short_sha || model.headShort}`],
        revision_clock: {
          source_rev: model.anchor.anchor_sha || model.headSha,
          governance_rev: null,
          source_clock: model.anchor.anchor_date || null,
          governance_clock: null,
        },
        derivation: {
          formula_or_method: `Earliest verifiable Decapod commit via ${model.anchor.basis || 'decapod_config_toml'}`,
          parameters: { pre_decapod_commit_count: model.anchor.pre_decapod_commit_count ?? 0 },
          is_computed_representation: false,
        },
        epistemic_class: 'historical_anchor_boundary',
        coverage_and_limits: model.anchor.disclosure || 'Marks earliest verifiable Decapod commit.',
        summary_facts: [
          `Anchor: ${model.anchor.anchor_short_sha || 'unknown'} (${model.anchor.anchor_subject || 'init'})`,
          `Governed commits: ${model.anchor.governed_commit_count ?? model.historyEpochs?.total_governed_commits_exact ?? 'unknown'}`,
        ],
        representation: 'spacetime',
        pane_id: paneId,
        metadata: { anchor: model.anchor },
      });
      pickWorldPos.set(gPickId, gPos);
      b.addComponentForm('folio', gPos, 0.34, 0.84, palette.genesisGold, [0.22, 0.7, 1.0, 0.2], gPickId);
      b.addRingXZ(gPos[0], gPos[1], gPos[2], 0.56, 24, palette.genesisGold, 0.62);
    }


    const sliceIds = slice?.componentIds || [];
    const tracks = [];
    if (sliceIds.length <= 18) {
      for (const cid of sliceIds) {
        const comp = model.compById.get(cid);
        if (!comp) continue;
        const p = posOf(cid);
        tracks.push({
          id: cid,
          label: cid,
          x: bcx + (p[0] - bcx) * scaleXZ,
          z: bcz + (p[2] - bcz) * scaleXZ,
          memberIds: [cid],
          comp,
          color: palette.formations[(comp.communityIndex || 0) % palette.formations.length],
        });
      }
    } else {
      const compSet = new Set(sliceIds);
      for (const cm of model.communities || []) {
        const members = cm.componentIds.filter((id) => compSet.has(id));
        if (members.length === 0) continue;
        const g = layout?.communities?.get(cm.id) || { centroid: cm.centroid };
        const cent = g.centroid || [bcx, 0, bcz];
        tracks.push({
          id: cm.id,
          label: `${cm.label} (${members.length})`,
          x: bcx + (cent[0] - bcx) * scaleXZ,
          z: bcz + (cent[2] - bcz) * scaleXZ,
          memberIds: members,
          comp: null,
          color: palette.formations[cm.colorIndex % palette.formations.length],
        });
      }
    }


    const spineX = bcx - strataR - 0.55;
    if (epCount > 1) {
      b.addLine([spineX, baseY, bcz], [spineX, baseY + totalH, bcz], palette.transformedCyan, isLight ? 0.38 : 0.45);
    }


    const labelStride = Math.max(1, Math.ceil(epCount / 8));
    for (let ei = 0; ei < epCount; ei++) {
      const ep = epochs[ei];
      const ey = baseY + ei * stepY;
      const isHead = ei === epCount - 1;
      const isFocused = pane.epochId === ep.epoch_id || (!pane.epochId && isHead);
      const detail = ep.epoch_id !== 'head' ? store.getEpochDetail(ep.epoch_id) : null;
      const arch = detail?.architecture_transformation || null;
      const sum = arch?.summary || null;

      const facts = model.sourceFree
        ? ['Published structural projection', `Revision: ${ep.to_sha || model.headSha || ''}`]
        : [
            `Span: ${ep.source_clock_span || ep.date_end?.slice(0, 10) || 'HEAD'} (${ep.from_short}..${ep.to_short})`,
            `Commits: ${ep.commit_count || 0} (checkpoints=${ep.checkpoint_count || 0}, pr=${ep.pr_linked_count || 0})`,
            ...(sum ? [`git ls-tree: +${sum.born_in_epoch} born · ${sum.transformed_in_epoch} changed · ${sum.absent_at_epoch} absent`] : [ep.headline || 'Click to resolve git ls-tree']),
          ];

      const epPickId = registerRendered({
        primitive_id: `epoch_stratum:${paneId}:${ep.epoch_id}`,
        primitive_kind: 'epoch_stratum',
        title: ep.label || `Epoch ${ei}`,
        subtitle: model.sourceFree ? `Published revision · ${ep.to_short}` : `${ep.from_short}..${ep.to_short} · ${ep.commit_count} commits`,
        subject_refs: [`epoch:${ep.epoch_id}`, `commit:${ep.to_short || model.headShort}`],
        revision_clock: {
          source_rev: ep.to_sha || model.headSha,
          governance_rev: null,
          source_clock: ep.date_end || model.extractedAt,
          governance_clock: null,
        },
        derivation: {
          formula_or_method: detail
            ? '3D stacked git ls-tree epoch stratum with architectural delta resolution'
            : '3D chronological architectural stratum from Genesis Anchor to HEAD',
          parameters: { index: ep.index ?? ei, commit_count: ep.commit_count || 0, resolved: Boolean(detail) },
          is_computed_representation: false,
        },
        epistemic_class: ep.epistemic_class === 'unlinked_observed' ? 'unlinked_observed' : 'historical_epoch_stratum',
        coverage_and_limits: arch?.epistemic_disclosure || 'Click epoch stratum to resolve exact git ls-tree transformation on demand.',
        summary_facts: facts,
        representation: 'spacetime',
        pane_id: paneId,
        drilldown_available: { resolve_epoch: true, morph_mesh: true, amnion: true },
        metadata: { epochId: ep.epoch_id, index: ep.index ?? ei },
      });

      const discCol = isFocused ? palette.transformedCyan : (ep.checkpoint_count > 0 ? palette.govBrass : palette.datumRing);
      const discAlpha = isFocused ? (isLight ? 0.18 : 0.22) : (isLight ? 0.065 : 0.085);
      if (vf.showStrataDiscs) {
        b.addGlassDiscXZ(bcx, ey, bcz, strataR, 56, discCol, discAlpha, isFocused ? 0.42 : 0.0, 0);
        b.addRingXZ(bcx, ey + 0.015, bcz, strataR, 72, discCol, isFocused ? 0.88 : (isLight ? 0.28 : 0.34));
        if (isFocused) {
          b.addRingXZ(bcx, ey + 0.015, bcz, strataR * 1.045, 72, mixRgb(discCol, [0.95, 0.99, 1.0], 0.45), 0.56);
          b.addRingXZ(bcx, ey + 0.015, bcz, strataR * 0.52, 48, discCol, 0.32);
          b.addGlowSprite([bcx, ey + 0.12, bcz], strataR * 0.65, discCol, 0, isLight ? 0.18 : 0.28, ei * 0.3);
        }

        for (let t = 0; t < 12; t++) {
          const ta = (t / 12) * Math.PI * 2;
          const rIn = strataR * (isFocused ? 0.91 : 0.95);
          const rOut = strataR * (isFocused ? 1.045 : 1.015);
          b.addLine(
            [bcx + Math.cos(ta) * rIn, ey + 0.016, bcz + Math.sin(ta) * rIn],
            [bcx + Math.cos(ta) * rOut, ey + 0.016, bcz + Math.sin(ta) * rOut],
            discCol,
            isFocused ? 0.72 : 0.24,
          );
        }
      }


      const tabPos = [spineX, ey - 0.09, bcz];
      b.addBox(tabPos, [0.36, 0.20, 0.30], discCol, [isFocused ? 0.48 : 0.14, 0.72, 1.0, isFocused ? 0.95 : 0], epPickId);
      b.addLine([spineX + 0.36, ey, bcz], [bcx - strataR, ey, bcz], discCol, isFocused ? 0.88 : 0.38);
      if (isFocused) {
        b.addGlowSprite([spineX, ey + 0.06, bcz], 0.95, discCol, 0, 0.68, ei * 0.2);
      }
      pickWorldPos.set(epPickId, [spineX, ey + 0.12, bcz]);

      if (isFocused || isHead || ei === 0 || ei % labelStride === 0) {
        const epShort = String(ep.label || `E${ei}`).split(' ')[0];
        labelAnchors.push({
          kind: 'formation',
          pickId: epPickId,
          worldPos: [spineX - 0.32, ey + 0.12, bcz],
          title: isHead ? `HEAD · ${ep.to_short || model.headShort}` : epShort,
          countText: `${ep.commit_count || 0}c`,
          subtitle: ep.date_end ? ep.date_end.slice(0, 10) : '',
          dotColor: rgbToCss(discCol),
          tags: isFocused ? [{ text: 'Active', color: palette.hudCyan }] : (ep.checkpoint_count > 0 ? [{ text: 'Tracked', color: palette.hudGov }] : []),
          priority: (isFocused ? 920 : isHead ? 780 : 280) + ei,
          isActive: isFocused,
          isMuted: false,
        });
      }


      for (const tr of tracks) {
        const states = arch?.component_states
          ? tr.memberIds.map((mid) => arch.component_states[mid]).filter(Boolean)
          : [];
        const hasBorn = states.some((s) => s.status === 'born_in_epoch');
        const hasChanged = states.some((s) => s.status === 'transformed_in_epoch');
        const allAbsent = states.length > 0 && states.every((s) => s.status === 'absent_at_epoch');
        if (allAbsent) continue;
        if (vf.onlyChanged && !hasBorn && !hasChanged && !(isHead && (tr.comp?.churnCount || 0) > 0)) continue;

        let nodeCol = tr.color;
        let nodeH = 0.16;
        let nodePickId = epPickId;
        if (hasBorn) {
          nodeCol = palette.bornJade;
          nodeH = 0.42;
        } else if (hasChanged) {
          nodeCol = palette.transformedCyan;
          nodeH = 0.34;
        } else if (isHead) {
          nodeH = 0.30;
        }

        if (hasBorn || hasChanged) {
          const dominant = hasBorn ? 'born_in_epoch' : 'transformed_in_epoch';
          const filesDelta = states.reduce((acc, s) => acc + (s.files_delta_from_prev || 0), 0);
          nodePickId = registerRendered({
            primitive_id: `architectural_delta:${paneId}:${ep.epoch_id}:${tr.id}`,
            primitive_kind: 'architectural_delta',
            title: `${tr.label} @ ${String(ep.label || ep.epoch_id).split(' ')[0]}`,
            subtitle: `${dominant.replace(/_/g, ' ')} · ${filesDelta >= 0 ? '+' : ''}${filesDelta} files`,
            subject_refs: [`epoch:${ep.epoch_id}`, `commit:${ep.to_short}`, ...tr.memberIds.slice(0, 4).map((m) => `component:${m}`)],
            revision_clock: { source_rev: ep.to_sha, governance_rev: null, source_clock: ep.date_end, governance_clock: null },
            derivation: { formula_or_method: 'Exact git ls-tree diff between epoch boundaries', parameters: { status: dominant }, is_computed_representation: false },
            epistemic_class: 'historical_epoch_stratum',
            coverage_and_limits: 'Observed Git tree delta across epoch boundary.',
            summary_facts: [
              `Track: ${tr.label} (${dominant.replace(/_/g, ' ')})`,
              `Files delta: ${filesDelta >= 0 ? '+' : ''}${filesDelta}`,
            ],
            representation: 'spacetime',
            pane_id: paneId,
            metadata: { epochId: ep.epoch_id, shortId: tr.memberIds[0] },
          });
          pickWorldPos.set(nodePickId, [tr.x, ey + nodeH, tr.z]);
        } else if (isHead && tr.comp) {
          nodePickId = registerRendered({
            primitive_id: `component_node:${paneId}:${tr.id}`,
            primitive_kind: 'component_node',
            title: tr.label,
            subtitle: `HEAD · ${tr.comp.fileCount} files · churn ${tr.comp.churnCount || 0}`,
            subject_refs: [`component:${tr.id}`, `repo:${model.repository}`, `rev:${model.headShort}`],
            revision_clock: { source_rev: model.headSha, governance_rev: null, source_clock: model.extractedAt, governance_clock: null },
            derivation: { formula_or_method: 'HEAD component worldline anchor on 3D Spacetime top stratum', parameters: {}, is_computed_representation: false },
            epistemic_class: tr.comp.fourRealityPosture,
            coverage_and_limits: 'Observed committed HEAD module boundary.',
            summary_facts: [
              `Module: ${tr.id} (${tr.comp.fileCount} files)`,
              `Observed churn: ${tr.comp.churnCount || 0} units`,
            ],
            representation: 'spacetime',
            pane_id: paneId,
            drilldown_available: { isolate_neighborhood: true, open_source: true, amnion: true },
            metadata: { shortId: tr.id, componentId: tr.id },
          });
          pickWorldPos.set(nodePickId, [tr.x, ey + nodeH + 0.1, tr.z]);
          labelAnchors.push({
            kind: 'component',
            pickId: nodePickId,
            worldPos: [tr.x, ey + nodeH + 0.24, tr.z],
            title: tr.label,
            subtitle: tr.comp.churnCount ? `${tr.comp.churnCount} changes` : '',
            dotColor: rgbToCss(nodeCol),
            tags: [],
            priority: 220 + (tr.comp.churnCount || 0) * 15,
            isActive: hi.activeCompIds.has(tr.id),
            isMuted: false,
          });
        }

        const rNode = hasBorn || hasChanged ? 0.22 : (isHead ? 0.20 : 0.11);
        b.addCylinderSpire(
          [tr.x, ey + 0.01, tr.z],
          rNode,
          rNode * 0.68,
          nodeH,
          nodeCol,
          [hasBorn || hasChanged ? 0.42 : (isHead ? 0.24 : 0.08), 0.72, 1.0, hasBorn ? 0.80 : 0],
          nodePickId,
        );
        if (hasBorn || hasChanged) {
          if (vf.showChangeBursts) {
            b.addRingXZ(tr.x, ey + 0.03, tr.z, rNode * 2.1, 24, nodeCol, 0.85);
            b.addGlowSprite([tr.x, ey + nodeH + 0.06, tr.z], 0.82, nodeCol, hasBorn ? 1 : 0, 0.68, ei * 0.31);
          }
        } else if (isHead) {
          b.addOrbitalBeacon(
            [tr.x, ey + nodeH + 0.10, tr.z],
            0.13,
            nodeCol,
            [0.32, 0.82, 1.0, hi.activeCompIds.has(tr.id) ? 0.9 : 0.15],
            nodePickId,
            0.48,
            { lowPoly: true, noTiltGimbal: true, glowScale: 3.4, glowAlpha: hi.activeCompIds.has(tr.id) ? 0.78 : 0.44 },
          );
        }
      }
    }


    const topY = baseY + totalH;
    if (vf.showWorldlines && epCount > 1) {
      for (const tr of tracks) {
        if (vf.onlyChanged && (tr.comp?.churnCount || 0) <= 0 && !tr.memberIds.some((mid) => hi.activeCompIds.has(mid))) {
          const anyDelta = epochs.some((ep) => {
            const det = ep.epoch_id !== 'head' ? store.getEpochDetail(ep.epoch_id) : null;
            const cs = det?.architecture_transformation?.component_states;
            if (!cs) return false;
            return tr.memberIds.some((mid) => cs[mid]?.status === 'born_in_epoch' || cs[mid]?.status === 'transformed_in_epoch');
          });
          if (!anyDelta) continue;
        }
        const isHot = tr.memberIds.some((mid) => hi.activeCompIds.has(mid));
        b.addBezierRibbon({
          p0: [tr.x, baseY, tr.z],
          p1: [tr.x, lerp(baseY, topY, 0.33), tr.z],
          p2: [tr.x, lerp(baseY, topY, 0.66), tr.z],
          p3: [tr.x, topY, tr.z],
          segments: 12,
          width: isHot ? 0.052 : 0.026,
          colorStart: mixRgb(tr.color, palette.datumRing, 0.35),
          colorEnd: isHot ? palette.highlightGlow : tr.color,
          alpha: isHot ? 0.90 : (isLight ? 0.36 : 0.46),
          flowSpeed: isHot ? 0.55 : 0.24,
          highlight: isHot ? 0.9 : 0.0,
        });
      }
    }


    if (vf.showHeadArcs && sliceIds.length <= 18) {
      const trackById = new Map(tracks.map((t) => [t.id, t]));
      for (const ek of slice?.edgeKeys || []) {
        const e = model.edgeByKey.get(ek);
        if (!e) continue;
        const ta = trackById.get(e.from);
        const tb = trackById.get(e.to);
        if (!ta || !tb) continue;
        const p0 = [ta.x, topY + 0.22, ta.z];
        const p3 = [tb.x, topY + 0.22, tb.z];
        const lift = clamp(Math.hypot(tb.x - ta.x, tb.z - ta.z) * 0.20, 0.35, 1.5);
        const p1 = [ta.x + (tb.x - ta.x) * 0.32, topY + 0.22 + lift, ta.z + (tb.z - ta.z) * 0.32];
        const p2 = [ta.x + (tb.x - ta.x) * 0.68, topY + 0.22 + lift, ta.z + (tb.z - ta.z) * 0.68];
        const eCol = e.isSccEdge ? palette.sccColor : e.isSdpViolation ? palette.sdpColor : palette.edgeBase;
        b.addBezierRibbon({
          p0, p1, p2, p3,
          segments: 16,
          width: 0.044,
          colorStart: eCol,
          colorEnd: mixRgb(eCol, palette.transformedCyan, 0.3),
          alpha: 0.56,
          flowSpeed: 0.38,
          dashMode: e.isSccEdge ? 2.5 : 0,
        });
      }
    }


    const driftRings = Array.isArray(model.sdlc?.driftRings) ? model.sdlc.driftRings : [];
    const driftOutR = strataR * 1.12;
    let oobIndex = 0;
    for (let di = 0; di < driftRings.length; di++) {
      const dr = driftRings[di];
      const isShaUnavailable = dr.alignment === 'sha_unavailable';
      const isAligned = dr.alignment === 'aligned_head';
      const ringCol = isShaUnavailable
        ? palette.baselineSlate
        : isAligned
          ? palette.posture.verified_current
          : palette.sdpColor;

      if (isShaUnavailable) {

        const oobAngle = -Math.PI * 0.25 + oobIndex * 0.36;
        oobIndex += 1;
        const ox = bcx + Math.cos(oobAngle) * (strataR * 1.38);
        const oz = bcz + Math.sin(oobAngle) * (strataR * 1.38);
        const oy = baseY + totalH * 0.52;
        const pid = registerRendered({
          primitive_id: `sdlc_drift_ring:${paneId}:${dr.id}`,
          primitive_kind: 'sdlc_drift_ring',
          title: `${dr.environment} · Out-of-Band Runtime`,
          subtitle: `${dr.name} · sha_unavailable (zero fake alignment)`,
          subject_refs: [
            `repo:${model.repository}`,
            ...(dr.component_id ? [`component:${dr.component_id}`] : []),
          ],
          revision_clock: { source_rev: model.headSha, governance_rev: null, source_clock: model.extractedAt, governance_clock: null },
          derivation: { formula_or_method: 'External runtime observation with missing deployed commit SHA', parameters: { alignment: 'sha_unavailable' }, is_computed_representation: false },
          epistemic_class: 'unlinked_observed',
          coverage_and_limits: 'External observation · Does not establish Decapod proof. Deployed commit SHA was unavailable; rendered off-axis to prevent false revision alignment.',
          summary_facts: [
            `Environment: ${dr.environment} (${dr.runtime} · ${dr.state})`,
            'Deployed SHA: sha_unavailable (rendered off-axis)',
            'External observation · Does not establish Decapod proof',
          ],
          representation: 'spacetime',
          pane_id: paneId,
          metadata: { driftRing: dr, componentId: dr.component_id || null, shortId: dr.component_id || null },
        });
        pickWorldPos.set(pid, [ox, oy, oz]);
        b.addOrbitalBeacon([ox, oy, oz], 0.22, ringCol, [0.16, 0.5, 0.9, 0.2], pid, 0.5, { lowPoly: true, noTiltGimbal: true, glowScale: 2.8, glowAlpha: 0.42 });
        b.addRingXZ(ox, oy, oz, 0.46, 20, ringCol, 0.56);
        labelAnchors.push({
          kind: 'formation',
          pickId: pid,
          worldPos: [ox, oy + 0.36, oz],
          title: `${dr.environment.toUpperCase()}`,
          countText: 'NO SHA',
          subtitle: 'sha_unavailable',
          dotColor: rgbToCss(ringCol),
          tags: [{ text: 'Out-of-Band', color: palette.hudGov }],
          priority: 620,
          isActive: false,
          isMuted: false,
        });
        continue;
      }

      const snappedIdx = dr.epoch_index >= 0 && dr.epoch_index < epCount
        ? dr.epoch_index
        : (isAligned ? epCount - 1 : 0);
      const depY = baseY + snappedIdx * stepY;
      const datumRadius = driftOutR + di * 0.24;
      const badgeAngle = Math.PI * 0.14 + di * 0.42;
      const bx = bcx + Math.cos(badgeAngle) * datumRadius;
      const bz = bcz + Math.sin(badgeAngle) * datumRadius;
      const pid = registerRendered({
        primitive_id: `sdlc_drift_ring:${paneId}:${dr.id}`,
        primitive_kind: 'sdlc_drift_ring',
        title: dr.label,
        subtitle: `${dr.name} · ${dr.short_sha}${dr.hash_alg ? ` (${dr.hash_alg})` : ''}${dr.branch ? ` · ${dr.branch}` : ''}${dr.tag ? ` @ ${dr.tag}` : ''}`,
        subject_refs: [
          `repo:${model.repository}`,
          `commit:${dr.short_sha || model.headShort}`,
          ...(dr.component_id ? [`component:${dr.component_id}`] : []),
        ],
        revision_clock: { source_rev: dr.commit_sha || model.headSha, governance_rev: null, source_clock: model.extractedAt, governance_clock: null },
        derivation: { formula_or_method: 'Spacetime Deployment Datum Ring snapped to observed deployed_sha stratum', parameters: { alignment: dr.alignment, commits_behind: dr.commits_behind }, is_computed_representation: false },
        epistemic_class: isAligned ? 'observed_unproven' : 'proven_stale',
        coverage_and_limits: 'External observation · Does not establish Decapod proof.',
        summary_facts: [
          `Environment: ${dr.environment} (${dr.runtime} · ${dr.state})`,
          `Anchor: repo=${dr.repo_id || model.repoId} sha=${dr.short_sha} (${dr.hash_alg || 'sha'}) branch=${dr.branch || 'n/a'} tag=${dr.tag || 'none'}`,
          isAligned ? 'Aligned with observed HEAD stratum' : `Drift: ${dr.commits_behind ?? 'unknown'} commits behind observed HEAD`,
          'External observation · Does not establish Decapod proof',
        ],
        representation: 'spacetime',
        pane_id: paneId,
        metadata: { driftRing: dr, epochId: dr.epoch_id || null, componentId: dr.component_id || null, shortId: dr.component_id || null },
      });
      pickWorldPos.set(pid, [bx, depY + 0.12, bz]);
      b.addRingXZ(bcx, depY + 0.03, bcz, datumRadius, 72, ringCol, isAligned ? 0.78 : 0.88);
      b.addOrbitalBeacon([bx, depY + 0.14, bz], 0.18, ringCol, [0.34, 0.8, 1.0, 0.4], pid, 0.56, { lowPoly: true, noTiltGimbal: true, glowScale: 3.4, glowAlpha: 0.62 });

      if (!isAligned && topY > depY + 0.08) {

        b.addBezierRibbon({
          p0: [bx, depY + 0.14, bz],
          p1: [bx * 1.04, lerp(depY, topY, 0.35), bz * 1.04],
          p2: [bx * 1.04, lerp(depY, topY, 0.70), bz * 1.04],
          p3: [bcx + Math.cos(badgeAngle) * strataR, topY + 0.08, bcz + Math.sin(badgeAngle) * strataR],
          segments: 16,
          width: 0.068,
          colorStart: palette.sdpColor,
          colorEnd: palette.transformedCyan,
          alpha: 0.86,
          flowSpeed: 0.55,
          dashMode: 2.0,
          pickId: pid,
        });
      }
      labelAnchors.push({
        kind: 'formation',
        pickId: pid,
        worldPos: [bx, depY + 0.34, bz],
        title: dr.label,
        countText: dr.short_sha,
        subtitle: dr.tag || dr.branch || '',
        dotColor: rgbToCss(ringCol),
        tags: isAligned ? [{ text: 'HEAD', color: palette.hudJade }] : [{ text: 'DRIFT', color: palette.hudSdp }],
        priority: isAligned ? 640 : 860,
        isActive: !isAligned,
        isMuted: false,
      });
    }

    const r = Math.hypot(strataR + 1.6, totalH * 0.55);
    return {
      min: [bcx - strataR - 1.6, baseY - 0.5, bcz - strataR - 1.6],
      max: [bcx + strataR + 1.8, topY + 1.4, bcz + strataR + 1.8],
      center: [bcx, baseY + totalH * 0.5, bcz],
      radius: Math.max(5.5, r),
    };
  }

  function buildCustodyPlaneMutation(b, model, pane, slice, layout, bounds, hi, palette, isLight, epochDetail) {
    const vf = store.getViewFilters?.('governance') || DEFAULT_VIEW_FILTERS.governance;
    const posOf = (id) => layout?.positions?.get(id) || model.compById.get(id)?.pos || [0, 0, 0];
    const [bcx, , bcz] = bounds.center || [0, 0, 0];
    const compIds = slice?.componentIds || [];
    const compSet = new Set(compIds);
    const planeY = -1.0;
    const planeR = Math.max(5.6, (bounds.radius || 7) * 1.18);


    if (vf.showVaultRings) {
      const vaultBaseCol = isLight ? [0.87, 0.86, 0.82] : [0.055, 0.082, 0.135];
      b.addStorageTier([bcx, planeY - 0.18, bcz], planeR * 0.34, 0.14, vaultBaseCol, [0.04, 0.45, 1.0, 0.0], 0, null);
      b.addGlassDiscXZ(bcx, planeY - 0.02, bcz, planeR * 1.18, 72, palette.datumRing, isLight ? 0.09 : 0.12, 0, 0);
      b.addGlassDiscXZ(bcx, planeY + 0.005, bcz, planeR * 0.84, 64, palette.transformedCyan, isLight ? 0.07 : 0.09, 0, 0);
      b.addRingXZ(bcx, planeY + 0.02, bcz, planeR * 0.34, 56, palette.posture.verified_current, isLight ? 0.46 : 0.58);
      b.addRingXZ(bcx, planeY + 0.02, bcz, planeR * 0.84, 72, palette.transformedCyan, isLight ? 0.36 : 0.44);
      b.addRingXZ(bcx, planeY + 0.02, bcz, planeR * 1.06, 84, palette.datumRing, isLight ? 0.32 : 0.38);
      b.addRingXZ(bcx, planeY + 0.02, bcz, planeR * 1.22, 96, palette.govBrass, isLight ? 0.42 : 0.52);

      for (let s = 0; s < 12; s++) {
        const a = (s / 12) * Math.PI * 2;
        const ca = Math.cos(a), sa = Math.sin(a);
        b.addLine(
          [bcx + ca * planeR * 0.34, planeY + 0.018, bcz + sa * planeR * 0.34],
          [bcx + ca * planeR * 1.22, planeY + 0.018, bcz + sa * planeR * 1.22],
          s % 3 === 0 ? palette.govBrass : palette.datumRing,
          s % 3 === 0 ? 0.34 : 0.16,
        );
      }
      b.addGlowSprite([bcx, planeY + 0.25, bcz], planeR * 0.58, palette.posture.verified_current, 0, isLight ? 0.16 : 0.26, 0.2);
    }


    const compAnchor = new Map();
    const frCounts = { verified_current: 0, proven_stale: 0, observed_unproven: 0, intended_unobserved: 0 };

    for (const cid of compIds) {
      const comp = model.compById.get(cid);
      if (!comp) continue;
      const posture = comp.fourRealityPosture || 'observed_unproven';
      if (frCounts[posture] !== undefined) frCounts[posture]++;
      if (posture === 'verified_current' && !vf.showVerified) continue;
      if (posture === 'observed_unproven' && !vf.showObserved) continue;
      if ((posture === 'proven_stale' || posture === 'intended_unobserved') && !vf.showAttention) continue;
      const p = posOf(cid);
      const isHot = hi.activeCompIds.has(cid);
      const isNeighbor = hi.neighborCompIds.has(cid);
      const dim = hi.hasFocus && !isHot && !isNeighbor ? 0.56 : 1.0;

      const lift = posture === 'verified_current' ? 1.18
        : posture === 'proven_stale' ? 0.62
        : posture === 'intended_unobserved' ? 0.38
        : 0.04;
      const basePos = [p[0], planeY + lift, p[2]];
      const h = posture === 'verified_current' ? 0.72 : (posture === 'proven_stale' ? 0.54 : 0.40);
      const col = palette.posture[posture] || palette.posture.observed_unproven;
      const renderCol = isHot ? mixRgb(col, palette.highlightGlow, 0.35) : col;
      const hiVal = isHot ? 1.0 : 0.0;

      const pickId = registerRendered({
        primitive_id: `component_node:${paneId}:${cid}`,
        primitive_kind: 'component_node',
        title: cid,
        subtitle: `${humanPostureLabel(posture)} · ${comp.fileCount} files`,
        subject_refs: [`component:${cid}`, `repo:${model.repository}`, `rev:${model.headShort}`],
        revision_clock: {
          source_rev: model.headSha,
          governance_rev: comp.binding?.revision_sha || null,
          source_clock: comp.lastTouchedClock || model.extractedAt,
          governance_clock: comp.binding ? model.extractedAt : null,
        },
        derivation: {
          formula_or_method: 'Direct Four-Reality epistemic posture stratification on 3D Custody Plane',
          parameters: { posture, has_binding: Boolean(comp.binding) },
          is_computed_representation: false,
        },
        epistemic_class: posture,
        coverage_and_limits: 'Observed repository module posture; absence of verified receipts is never rendered as proven.',
        summary_facts: [
          `Posture: ${humanPostureLabel(posture)} (${posture})`,
          `Files: ${comp.fileCount} · Governance binding: ${comp.binding ? 'recorded' : 'none'}`,
        ],
        representation: 'governance',
        pane_id: paneId,
        drilldown_available: { isolate_neighborhood: true, open_source: true, amnion: true },
        metadata: { shortId: cid, componentId: cid, posture },
      });

      const topPos = [p[0], planeY + lift + h + 0.1, p[2]];
      compAnchor.set(cid, topPos);
      pickWorldPos.set(pickId, topPos);


      if (lift > 0.1) {
        b.addLine([p[0], planeY + 0.02, p[2]], [p[0], planeY + lift, p[2]], renderCol, 0.52 * dim);
      }
      b.addRingXZ(p[0], planeY + 0.02, p[2], 0.34, 20, renderCol, (posture === 'verified_current' ? 0.72 : 0.34) * dim);
      if (posture === 'verified_current') {
        b.addRingXZ(p[0], planeY + 0.02, p[2], 0.50, 24, palette.posture.verified_current, 0.44 * dim);
      }

      b.addComponentForm(
        workspaceComponentForm(comp.layer),
        basePos,
        0.30,
        h,
        renderCol,
        [(posture === 'verified_current' ? 0.34 : 0.10) + hiVal * 0.30, 0.74, 1.0, hiVal],
        pickId,
        posture === 'intended_unobserved' ? 0.72 : null,
      );
      if (posture === 'verified_current' || posture === 'proven_stale' || isHot) {
        b.addGlowSprite(
          [p[0], planeY + lift + h + 0.10, p[2]],
          posture === 'verified_current' || isHot ? 1.15 : 0.85,
          renderCol,
          0,
          (isHot ? 0.80 : posture === 'verified_current' ? 0.62 : 0.44) * dim,
          compIds.indexOf(cid) * 0.17,
        );
      }

      if (compIds.length <= 20 || isHot || posture === 'verified_current' || posture === 'proven_stale') {
        labelAnchors.push({
          kind: 'component',
          pickId,
          worldPos: [p[0], planeY + lift + h + 0.26, p[2]],
          title: cid,
          subtitle: isHot ? `${humanPostureLabel(posture)} · ${comp.fileCount}f` : '',
          dotColor: rgbToCss(renderCol),
          tags: posture === 'verified_current'
            ? [{ text: 'VERIFIED', color: palette.hudJade }]
            : posture === 'proven_stale'
              ? [{ text: 'STALE', color: palette.hudSdp }]
              : [],
          priority: (isHot ? 940 : posture === 'verified_current' ? 420 : posture === 'proven_stale' ? 360 : 140),
          isActive: isHot,
          isMuted: Boolean(hi.hasFocus && !isHot && !isNeighbor),
        });
      }
    }


    const overlayAvailable = vf.showGovMarkers && model.overlay?.status !== 'unavailable' &&
      (!model.sourceFree || (!pane.epochId && model.overlay?.coverage?.binding_status === 'observed'));
    const bindings = overlayAvailable
      ? (model.overlay?.bindings || []).filter((bind) => compSet.has(stripCanonicalPrefix(bind.component_id)))
      : [];
    const ringR = planeR * 1.18;

    for (let i = 0; i < bindings.length; i++) {
      const bind = bindings[i];
      const cid = stripCanonicalPrefix(bind.component_id);
      const tasks = Array.isArray(bind.linked_tasks) ? bind.linked_tasks : [];
      const specs = Array.isArray(bind.linked_specs) ? bind.linked_specs : [];
      const ang = Math.PI * 0.78 + ((i + 0.5) / Math.max(1, bindings.length)) * (Math.PI * 0.44);
      const bx = bcx + Math.cos(ang) * ringR;
      const bz = bcz + Math.sin(ang) * ringR;
      const bPos = [bx, planeY + 0.02, bz];

      const pid = registerRendered({
        primitive_id: `governance_binding:${paneId}:${cid}`,
        primitive_kind: 'governance_binding',
        title: `Binding: ${cid}`,
        subtitle: `${tasks.length} tasks · ${specs.length} specs`,
        subject_refs: [`component:${cid}`, `repo:${model.repository}`, `rev:${model.headShort}`, ...tasks.slice(0, 6).map((t) => `task:${t}`)],
        revision_clock: {
          source_rev: model.headSha,
          governance_rev: bind.revision_sha || model.headShort,
          source_clock: model.extractedAt,
          governance_clock: model.extractedAt,
        },
        derivation: {
          formula_or_method: 'Direct co-located Decapod overlay binding on 3D Custody Ring',
          parameters: { task_count: tasks.length, spec_count: specs.length, status: bind.status || 'observed' },
          is_computed_representation: false,
        },
        epistemic_class: 'governance_binding_overlay',
        coverage_and_limits: 'Reflects recorded Decapod overlay links only; binding does not imply formal verification.',
        summary_facts: [
          `Bound component: ${cid}`,
          `Linked tasks: ${tasks.length > 0 ? tasks.join(', ') : 'none'} · Specs: ${specs.length}`,
        ],
        representation: 'governance',
        pane_id: paneId,
        metadata: { shortId: cid, componentId: cid, tasks, specs },
      });
      pickWorldPos.set(pid, [bx, planeY + 0.9, bz]);
      b.addComponentForm('folio', bPos, 0.36, 0.92, palette.govBrass, [0.30, 0.80, 1.0, 0.30], pid);
      b.addRingXZ(bx, planeY + 0.02, bz, 0.56, 24, palette.govBrass, 0.72);
      b.addGlowSprite([bx, planeY + 0.95, bz], 1.15, palette.govBrass, 0, 0.58, i * 0.23);

      const targetPos = compAnchor.get(cid);
      if (vf.showBindings && targetPos) {
        const p0 = [bx, planeY + 0.82, bz];
        const midY = Math.max(p0[1], targetPos[1]) + 1.85;
        b.addBezierRibbon({
          p0,
          p1: [bx + (targetPos[0] - bx) * 0.32, midY, bz + (targetPos[2] - bz) * 0.32],
          p2: [bx + (targetPos[0] - bx) * 0.68, midY, bz + (targetPos[2] - bz) * 0.68],
          p3: targetPos,
          segments: 20,
          width: 0.062,
          colorStart: palette.govBrass,
          colorEnd: palette.posture.verified_current,
          alpha: 0.84,
          flowSpeed: 0.42,
          pickId: pid,
        });
      }
    }


    const contributionCoverage = pane.epochId ? epochDetail?.coverage : model.historyEpochs?.coverage;
    const sourceContribs = pane.epochId ? epochDetail?.contributions : model.contributions;
    const attributionAvailable = vf.showGovMarkers && Array.isArray(sourceContribs) && (model.sourceFree
      ? contributionCoverage?.contribution_status === 'observed'
      : contributionCoverage?.contribution_status !== 'unavailable');
    const sliceContribs = attributionAvailable
      ? sourceContribs.filter((u) => (u.component_ids || []).some((cid) => compSet.has(stripCanonicalPrefix(cid)))).slice(0, 10)
      : [];

    for (let i = 0; i < sliceContribs.length; i++) {
      const u = sliceContribs[i];
      const activity = contributionActivity(u);
      const touched = (u.component_ids || []).map((id) => stripCanonicalPrefix(id)).filter((id) => compAnchor.has(id));
      const ang = -Math.PI * 0.42 + ((i + 0.5) / Math.max(1, sliceContribs.length)) * (Math.PI * 0.48);
      const cxPos = bcx + Math.cos(ang) * ringR;
      const czPos = bcz + Math.sin(ang) * ringR;
      const isCkpt = (u.checkpoint_count || 0) > 0;
      const col = isCkpt ? palette.sdpColor : palette.transformedCyan;

      const pid = registerRendered({
        primitive_id: `contribution_record:${paneId}:${u.id}`,
        primitive_kind: 'contribution_record',
        title: `${u.source_short || 'commit'} · ${u.title}`,
        subtitle: `${u.author || 'author'} · ${activity.delta}`,
        subject_refs: [`commit:${u.source_short || u.source_rev}`, `repo:${model.repository}`, ...touched.slice(0, 5).map((c) => `component:${c}`)],
        revision_clock: { source_rev: u.source_rev, governance_rev: null, source_clock: u.source_clock || null, governance_clock: null },
        derivation: { formula_or_method: 'Direct Git commit log + Decapod-Checkpoint extraction on 3D Custody Ring', parameters: { checkpoint_count: u.checkpoint_count || 0 }, is_computed_representation: false },
        epistemic_class: isCkpt ? 'checkpoint_trailer_observed' : 'unlinked_observed',
        coverage_and_limits: 'Commit-message observation of Git history; custody and verification require separate evidence.',
        summary_facts: [
          `Commit: ${u.source_short || 'n/a'} @ ${(u.source_clock || '').slice(0, 10) || 'unknown'}`,
          `${touched.length} visible module links (${activity.delta})`,
        ],
        representation: 'governance',
        pane_id: paneId,
        drilldown_available: { open_diff: true, amnion: true },
        metadata: { sha: u.source_rev, shortSha: u.source_short, contributionId: u.id, shortId: touched[0] || null },
      });
      pickWorldPos.set(pid, [cxPos, planeY + 0.72, czPos]);
      b.addCylinderSpire([cxPos, planeY + 0.02, czPos], 0.22, 0.14, 0.64, col, [0.18, 0.6, 1.0, 0.1], pid);

      if (vf.showBindings && touched[0]) {
        const tp = compAnchor.get(touched[0]);
        const p0 = [cxPos, planeY + 0.60, czPos];
        const midY = Math.max(p0[1], tp[1]) + 1.25;
        b.addLine(p0, [cxPos + (tp[0] - cxPos) * 0.5, midY, czPos + (tp[2] - czPos) * 0.5], col, 0.34);
        b.addLine([cxPos + (tp[0] - cxPos) * 0.5, midY, czPos + (tp[2] - czPos) * 0.5], tp, col, 0.34);
      }
    }


    const allChannels = vf.showGovMarkers ? [
      { key: 'validation', title: 'Validation', subtitle: 'Tests · CI · validation gate', data: model.verificationStatus?.validation || { status: 'observed', note: 'Validation telemetry channel.' } },
      { key: 'formal_anneal', title: 'Formal Verification', subtitle: 'Formal Theorem Proofs', data: model.verificationStatus?.formal_anneal || { status: 'provider_not_configured', note: '' } },
      { key: 'bounded_anomaly_tear', title: 'Bounded Simulation', subtitle: 'Bounded State Exploration', data: model.verificationStatus?.bounded_anomaly_tear || { status: 'provider_not_configured', note: '' } },
    ].filter((ch) => (ch.data?.status || 'provider_not_configured') !== 'provider_not_configured') : [];

    for (let i = 0; i < allChannels.length; i++) {
      const ch = allChannels[i];
      const status = ch.data?.status || 'observed';
      const ang = Math.PI * 0.18 + ((i + 0.5) / Math.max(1, allChannels.length)) * (Math.PI * 0.34);
      const vx = bcx + Math.cos(ang) * ringR;
      const vz = bcz + Math.sin(ang) * ringR;
      const vCol = status === 'verified' || status === 'passed' ? palette.posture.verified_current : palette.transformedCyan;
      const pid = registerRendered({
        primitive_id: `verification_channel:${paneId}:${ch.key}`,
        primitive_kind: 'verification_channel',
        title: ch.title,
        subtitle: `${ch.subtitle} · ${status}`,
        subject_refs: [`repo:${model.repository}`, `rev:${model.headShort}`, `channel:${ch.key}`],
        revision_clock: { source_rev: model.headSha, governance_rev: model.headShort, source_clock: model.extractedAt, governance_clock: model.extractedAt },
        derivation: { formula_or_method: 'Direct verification channel monolith on 3D Custody Ring', parameters: { channel: ch.key, status }, is_computed_representation: false },
        epistemic_class: 'governance_binding_overlay',
        coverage_and_limits: ch.data?.note || 'Independent verification channel; never conflated with checkpoint custody.',
        summary_facts: [`Channel: ${ch.title} (${status})`, `Verified modules: ${frCounts.verified_current}/${compIds.length}`],
        representation: 'governance',
        pane_id: paneId,
        metadata: { channel: ch.key, status },
      });
      pickWorldPos.set(pid, [vx, planeY + 1.12, vz]);
      b.addBox([vx, planeY + 0.02, vz], [0.32, 1.08, 0.32], vCol, [0.30, 0.80, 1.0, 0.28], pid);
      b.addOrbitalBeacon([vx, planeY + 1.24, vz], 0.16, vCol, [0.42, 0.88, 1.0, 0.45], pid, 0.72, { lowPoly: true, noTiltGimbal: true, glowScale: 4.0, glowAlpha: 0.68, starburst: true });
      b.addRingXZ(vx, planeY + 0.02, vz, 0.56, 28, vCol, 0.72);
      labelAnchors.push({
        kind: 'formation',
        pickId: pid,
        worldPos: [vx, planeY + 1.18, vz],
        title: ch.title,
        countText: status.toUpperCase(),
        subtitle: '',
        dotColor: rgbToCss(vCol),
        tags: [],
        priority: 480,
        isActive: false,
        isMuted: false,
      });
    }


    const govTruth = model.governanceTruth || null;
    if (vf.showGovMarkers && govTruth?.available) {
      const govArtifacts = [];
      for (const pl of (govTruth.plans || []).slice(0, 2)) {
        govArtifacts.push({
          kind: 'governance_plan',
          id: pl.id,
          title: `Plan · ${pl.state}`,
          subtitle: pl.title || pl.intent || 'Governed execution plan',
          col: palette.govBrass,
          facts: [
            `State: ${pl.state}`,
            `Intent: ${pl.intent || pl.title}`,
            `Todos: ${(pl.todo_ids || []).length} · Proof hooks: ${(pl.proof_hooks || []).length}`,
          ],
          meta: { plan: pl },
        });
      }
      const contradictedClaims = (govTruth.claims || []).filter((c) => c.contradicted);
      if ((govTruth.claims || []).length > 0) {
        govArtifacts.push({
          kind: 'governance_claim',
          id: 'claims_rollup',
          title: `Claims (${govTruth.claims.length})`,
          subtitle: contradictedClaims.length > 0 ? `${contradictedClaims.length} contradicted` : 'Falsifiable repository claims',
          col: contradictedClaims.length > 0 ? palette.sccColor : palette.transformedCyan,
          facts: [
            `Total claims: ${govTruth.claims.length}`,
            `Contradicted: ${contradictedClaims.length}`,
            ...govTruth.claims.slice(0, 3).map((c) => `${c.id}: ${c.status}`),
          ],
          meta: { claims: govTruth.claims },
        });
      }
      if ((govTruth.decisions || []).length > 0) {
        govArtifacts.push({
          kind: 'governance_decision',
          id: 'decisions_rollup',
          title: `Decisions (${govTruth.decisions.length})`,
          subtitle: govTruth.decisions[0].chosen || govTruth.decisions[0].question,
          col: palette.bornJade,
          facts: govTruth.decisions.slice(0, 4).map((d) => `${d.question} -> ${d.chosen || d.state}`),
          meta: { decisions: govTruth.decisions },
        });
      }
      if ((govTruth.leases || []).length > 0) {
        const activeLeases = govTruth.leases.filter((l) => l.active).length;
        const expiredLeases = govTruth.leases.filter((l) => l.expired).length;
        govArtifacts.push({
          kind: 'governance_lease',
          id: 'leases_rollup',
          title: `Leases (${activeLeases} active / ${expiredLeases} expired)`,
          subtitle: 'Agent & worktree custody leases',
          col: govTruth.leases.some((l) => l.mismatched_fence) ? palette.sccColor : palette.govBrass,
          facts: govTruth.leases.slice(0, 4).map((l) => `${l.agent_id || 'agent'} · ${l.task_id || l.branch} (${l.status})`),
          meta: { leases: govTruth.leases },
        });
      }

      for (let gi = 0; gi < govArtifacts.length; gi++) {
        const ga = govArtifacts[gi];
        const ang = Math.PI * 0.54 + ((gi + 0.5) / Math.max(1, govArtifacts.length)) * (Math.PI * 0.22);
        const gx = bcx + Math.cos(ang) * ringR;
        const gz = bcz + Math.sin(ang) * ringR;
        const pid = registerRendered({
          primitive_id: `${ga.kind}:${paneId}:${ga.id}`,
          primitive_kind: ga.kind,
          title: ga.title,
          subtitle: ga.subtitle,
          subject_refs: [`repo:${model.repository}`, `rev:${model.headShort}`],
          revision_clock: { source_rev: model.headSha, governance_rev: govTruth.proofSummary?.candidate_sha || model.headShort, source_clock: model.extractedAt, governance_clock: model.extractedAt },
          derivation: { formula_or_method: 'Direct Decapod governance scene projection on Custody Vault ring', parameters: { kind: ga.kind }, is_computed_representation: false },
          epistemic_class: 'governance_binding_overlay',
          coverage_and_limits: 'Observed Decapod governance records; candidate proof requires matching validation receipts.',
          summary_facts: ga.facts,
          representation: 'governance',
          pane_id: paneId,
          metadata: ga.meta,
        });
        pickWorldPos.set(pid, [gx, planeY + 0.9, gz]);
        b.addComponentForm('folio', [gx, planeY + 0.02, gz], 0.30, 0.82, ga.col, [0.24, 0.72, 1.0, 0.25], pid);
        b.addRingXZ(gx, planeY + 0.02, gz, 0.48, 22, ga.col, 0.65);
        labelAnchors.push({
          kind: 'formation',
          pickId: pid,
          worldPos: [gx, planeY + 1.02, gz],
          title: ga.title,
          countText: '',
          subtitle: '',
          dotColor: rgbToCss(ga.col),
          tags: [],
          priority: 440,
          isActive: false,
          isMuted: false,
        });
      }
    }


    const deliveryArc = Array.isArray(model.sdlc?.delivery?.custody_arc) ? model.sdlc.delivery.custody_arc : [];
    const deliveryMode = model.sdlc?.delivery?.effective_mode || 'observe_only';
    const hasCustodyDeliveryData = Boolean(model.sdlc?.available || govTruth?.available);
    const outerDeliveryR = ringR * 1.28;
    if (vf.showGovMarkers && hasCustodyDeliveryData && deliveryArc.length > 0) {
      b.addRingXZ(bcx, planeY + 0.015, bcz, outerDeliveryR, 96, palette.transformedCyan, isLight ? 0.24 : 0.30);
      let prevArcPos = null;
      for (let si = 0; si < deliveryArc.length; si++) {
        const st = deliveryArc[si];
        const ang = -Math.PI * 0.46 + (si / Math.max(1, deliveryArc.length - 1)) * (Math.PI * 0.56);
        const ax = bcx + Math.cos(ang) * outerDeliveryR;
        const az = bcz + Math.sin(ang) * outerDeliveryR;
        const isBroken = st.status === 'missing';
        const isStale = st.status === 'stale';
        const col = isBroken
          ? palette.sccColor
          : isStale
            ? palette.sdpColor
            : st.external
              ? palette.transformedCyan
              : palette.posture.verified_current;
        const pid = registerRendered({
          primitive_id: `delivery_arc_node:${paneId}:${st.stage}`,
          primitive_kind: 'delivery_arc_node',
          title: `Custody Arc · ${st.label}`,
          subtitle: `${st.detail} · mode: ${deliveryMode}`,
          subject_refs: [`repo:${model.repository}`, `rev:${model.headShort}`],
          revision_clock: { source_rev: model.headSha, governance_rev: govTruth?.proofSummary?.candidate_sha || null, source_clock: model.extractedAt, governance_clock: model.extractedAt },
          derivation: { formula_or_method: '7-stage Custody Delivery Arc separating external SDLC observations from Decapod vault', parameters: { stage: st.stage, status: st.status, delivery_mode: deliveryMode }, is_computed_representation: false },
          epistemic_class: isBroken ? 'intended_unobserved' : isStale ? 'proven_stale' : 'observed_unproven',
          coverage_and_limits: st.external
            ? 'External observation · Does not establish Decapod proof.'
            : 'Observed Decapod custody link; broken or missing links are pinned explicitly.',
          summary_facts: [
            `Stage ${si + 1}/7: ${st.label} (${st.status})`,
            `Detail: ${st.detail}`,
            `Delivery policy mode: ${deliveryMode}`,
            ...(st.external ? ['External observation · Does not establish Decapod proof'] : []),
          ],
          representation: 'governance',
          pane_id: paneId,
          metadata: { stage: st, deliveryMode },
        });
        const nodePos = [ax, planeY + 0.02, az];
        const topArcPos = [ax, planeY + (st.external ? 0.86 : 0.72), az];
        pickWorldPos.set(pid, topArcPos);
        if (st.stage === 'artifact') {
          b.addBox(nodePos, [0.30, 0.88, 0.30], col, [0.24, 0.72, 1.0, isBroken ? 0.6 : 0.2], pid);
        } else if (st.stage === 'target_env') {
          b.addCylinderSpire(nodePos, 0.24, 0.14, 0.96, col, [0.28, 0.78, 1.0, isBroken ? 0.6 : 0.25], pid);
        } else {
          b.addComponentForm('folio', nodePos, 0.24, 0.64, col, [0.22, 0.68, 1.0, isBroken ? 0.55 : 0.18], pid);
        }
        b.addRingXZ(ax, planeY + 0.02, az, 0.42, 20, col, isBroken ? 0.85 : 0.55);
        if (prevArcPos) {
          b.addBezierRibbon({
            p0: prevArcPos,
            p1: [lerp(prevArcPos[0], topArcPos[0], 0.35), planeY + 1.15, lerp(prevArcPos[2], topArcPos[2], 0.35)],
            p2: [lerp(prevArcPos[0], topArcPos[0], 0.65), planeY + 1.15, lerp(prevArcPos[2], topArcPos[2], 0.65)],
            p3: topArcPos,
            segments: 12,
            width: isBroken ? 0.045 : 0.036,
            colorStart: col,
            colorEnd: col,
            alpha: isBroken ? 0.82 : 0.62,
            flowSpeed: isBroken ? 0.0 : 0.36,
            dashMode: isBroken ? 3.5 : (st.external ? 1.5 : 0.0),
            pickId: pid,
          });
        }
        prevArcPos = topArcPos;
        labelAnchors.push({
          kind: 'formation',
          pickId: pid,
          worldPos: [ax, planeY + 1.08, az],
          title: st.label,
          countText: isBroken ? 'MISSING' : st.status.toUpperCase(),
          subtitle: st.stage === 'target_env' ? deliveryMode : '',
          dotColor: rgbToCss(col),
          tags: st.external ? [{ text: 'External', color: palette.hudCyan }] : (isBroken ? [{ text: 'Gap', color: palette.hudScc }] : []),
          priority: isBroken ? 520 : 410,
          isActive: false,
          isMuted: false,
        });
      }
    }

    const finalR = deliveryArc.length > 0 ? outerDeliveryR : ringR;
    return {
      min: [bcx - finalR - 0.9, planeY - 0.2, bcz - finalR - 0.9],
      max: [bcx + finalR + 0.9, planeY + 2.4, bcz + finalR + 0.9],
      center: [bcx, planeY + 0.6, bcz],
      radius: Math.max(6.2, finalR * 1.1),
    };
  }

  function rebuildScene() {
    if (destroyed || !gl || !glContextOk) return;

    const state = store.getState();
    let model = state.model;
    const pane = store.getPane(paneId) || state.activePane;
    currentTheme = state.theme === 'light' ? 'light' : 'dark';
    const isLight = currentTheme === 'light';
    const palette = THEMES[currentTheme];

    renderedPickIdSet.clear();
    labelAnchors = [];
    macroComponentAnchors = [];
    pickWorldPos.clear();
    inspectionGeometry.clear();
    appliedInspectionPoses.clear();
    inspectionSources = null;

    if (state.scaleMode === 'galaxy') {
      rebuildGalaxyScene(state, palette, isLight);
      return;
    }

    galaxyLayout = null;
    galaxyStarByPickId.clear();
    galaxyOrgByPickId.clear();
    galaxyHoverPickId = 0;
    activeFieldMeta = null;
    matrixPlaneMeta = null;
    mutationNotice = null;

    if (!model || !pane) {
      cameraFocusOrigin = null;
      sceneCtx = {
        model: null,
        pane: null,
        slice: null,
        epochDetail: null,
        fieldId: 'four_reality',
        isMacroMode: true,
        isHypothetical: false,
        cutEdges: [],
      };
      const empty = createSceneGeometryBuilder();
      uploadSlot(gpuBuffers.solid, empty.solid);
      uploadSlot(gpuBuffers.shell, empty.shell);
      uploadSlot(gpuBuffers.ribbon, empty.ribbon);
      uploadSlot(gpuBuffers.lines, empty.lines);
      uploadSlot(gpuBuffers.glow, empty.glow);
      uploadSlot(gpuBuffers.pickShell, empty.pickShell);
      uploadSlot(gpuBuffers.pickSolid, empty.pickSolid);
      uploadSlot(gpuBuffers.pickRibbon, empty.pickRibbon);
      pickDirty = true;
      return;
    }

    const activeRepr = pane.representation || 'mesh';
    const isReprSwitch = lastRenderedRepr !== null && lastRenderedRepr !== activeRepr;
    if (isReprSwitch) {
      store.registry.clearPane(paneId);
      localHoverPickId = 0;
      cameraFocusOrigin = null;
    }
    lastRenderedRepr = activeRepr;

    let slice = store.getSlice(pane.sliceId) || state.activeSlice;
    const fieldId = pane.fieldId || 'four_reality';
    const epochId = pane.epochId || null;
    const epochDetail = epochId ? store.getEpochDetail(epochId) : null;
    const epochArch = epochDetail?.architecture_transformation || null;
    const historicalDependencies = store.getPaneHistoricalDependencies(paneId);
    const snapshot = activeRepr === 'mesh' && historicalDependencies?.status === 'observed' &&
      epochDetail?.historicalDependencies?.snapshot;
    if (snapshot && !slice.is_hypothetical) {
      model = snapshot;
      slice = {...slice, componentIds:store.getPaneSourceBasis(paneId)?.slice.componentIds || [],
        edgeKeys:historicalDependencies.edges.map(e=>e.key)};
    }
    const epochStates = epochArch?.component_states || null;
    const epochTag = epochId || 'head';

    const meshFilters = store.getViewFilters?.('mesh') || DEFAULT_VIEW_FILTERS.mesh;
    const rawCompIds = slice ? [...slice.componentIds] : [];
    const rawSliceEdgeSet = new Set(slice?.edgeKeys || []);
    const allSliceEdges = historicalDependencies?.edges ?? model.edges.filter(
      (e) => rawSliceEdgeSet.has(e.key),
    );
    let connectedCompSet = null;
    if (meshFilters.hideIsolated) {
      connectedCompSet = new Set();
      for (const e of allSliceEdges) {
        if (e.from !== e.to) {
          connectedCompSet.add(e.from);
          connectedCompSet.add(e.to);
        }
      }
    }
    const compIds = activeRepr === 'mesh'
      ? rawCompIds.filter((shortId) => {
          const comp = model.compById.get(shortId);
          if (!comp) return false;
          if (meshFilters.hideTests && isTestModuleId(shortId)) return false;
          if (meshFilters.onlyCycles && !comp.inScc) return false;
          if (meshFilters.onlyTracked && !comp.isGoverned) return false;
          if (meshFilters.hideIsolated && connectedCompSet && !connectedCompSet.has(shortId)) return false;
          return true;
        })
      : rawCompIds;
    const compSet = new Set(compIds);
    const isMacroMode = compIds.length > 16;
    if (activeRepr === 'mesh' && rawCompIds.length > 0 && compIds.length === 0) {
      mutationNotice = 'Filtered · 0 matching modules (adjust View Layers)';
    }
    const isHypothetical = Boolean(slice?.is_hypothetical);
    const cutEdges = Array.isArray(slice?.cutEdges)
      ? slice.cutEdges
      : Array.isArray(slice?.expression?.counterfactual_cuts)
        ? slice.expression.counterfactual_cuts
        : [];
    const affectedSet = new Set(
      (slice?.counterfactual?.affected_modules || []).map((id) => stripCanonicalPrefix(id)),
    );

    const layout = snapshot && !slice.is_hypothetical ? store.getHistoricalLayout(snapshot,slice) : slice ? store.getSliceLayout(slice.id) : null;
    const bounds = layout?.bounds || model.bounds || { min: [-6, -2, -6], max: [6, 2, 6], center: [0, 0, 0], radius: 8 };
    currentEpochId = epochId;





    if (activeRepr === 'field' || activeRepr === 'matrix' || activeRepr === 'spacetime' || activeRepr === 'governance') {
      const hiMut = computeHighlightState(state, model, slice);
      const bMut = createSceneGeometryBuilder(isLight);
      shellSlices = [];
      let mutBounds = bounds;
      if (activeRepr === 'field') {
        currentMode = 'metrics_plane';
        mutBounds = buildFieldPlaneMutation(bMut, model, pane, slice, layout, bounds, hiMut, palette, isLight, fieldId, epochId);
      } else if (activeRepr === 'matrix') {
        currentMode = 'matrix_plane';
        mutBounds = buildMatrixPlaneMutation(bMut, model, pane, slice, hiMut, palette, isLight);
      } else if (activeRepr === 'spacetime') {
        currentMode = 'spacetime_strata';
        mutBounds = buildSpacetimeStrataMutation(bMut, model, pane, slice, layout, bounds, hiMut, palette, isLight);
      } else {
        currentMode = 'custody_plane';
        mutBounds = buildCustodyPlaneMutation(bMut, model, pane, slice, layout, bounds, hiMut, palette, isLight, epochDetail);
      }
      currentBounds = mutBounds || bounds;
      sceneCtx = {
        model,
        pane,
        slice,
        epochDetail,
        historicalDependencies,
        fieldId,
        isMacroMode: false,
        isHypothetical,
        cutEdges,
      };
      const mutFrameKey = `${model.repoKey}:${model.headShort}:${slice?.id || 'none'}:${currentMode}`;
      if (mutFrameKey !== lastFrameKey) {
        lastFrameKey = mutFrameKey;
        const reduceMotion = Boolean(window.matchMedia?.('(prefers-reduced-motion: reduce)').matches);
        applyAutoFrame(!hasInitialFrame || reduceMotion);
        hasInitialFrame = true;
      }
      const nextMutPos = new Map();
      for (const anchor of labelAnchors) {
        if (anchor.kind === 'component' && anchor.title && anchor.worldPos) {
          nextMutPos.set(anchor.title, [...anchor.worldPos]);
        }
      }
      emitMorphMigrationTrails(bMut, nextMutPos, model.repoKey, isReprSwitch, palette);
      uploadSlot(gpuBuffers.solid, bMut.solid);
      uploadSlot(gpuBuffers.shell, bMut.shell);
      uploadSlot(gpuBuffers.ribbon, bMut.ribbon);
      uploadSlot(gpuBuffers.lines, bMut.lines);
      uploadSlot(gpuBuffers.glow, bMut.glow);
      uploadSlot(gpuBuffers.pickShell, bMut.pickShell);
      uploadSlot(gpuBuffers.pickSolid, bMut.pickSolid);
      uploadSlot(gpuBuffers.pickRibbon, bMut.pickRibbon);
      pickDirty = true;
      return;
    }

    currentMode = isMacroMode ? 'macro_formations' : 'slice_morphology';
    currentBounds = bounds;

    sceneCtx = {
      model,
      pane,
      slice,
      epochDetail,
      historicalDependencies,
      fieldId,
      isMacroMode,
      isHypothetical,
      cutEdges,
    };

    const invalidFocus = cameraFocusOrigin && cameraFocusOrigin.scope !== focusScope()?.key;
    if (invalidFocus) cameraFocusOrigin = null;


    const frameKey = `${model.repoKey}:${model.headShort}:${slice?.id || 'none'}:${currentMode}`;
    if (frameKey !== lastFrameKey || invalidFocus) {
      lastFrameKey = frameKey;
      const reduceMotion = invalidFocus && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
      applyAutoFrame(!hasInitialFrame || reduceMotion);
      hasInitialFrame = true;
    }

    const hi = computeHighlightState(state, model, slice);
    const b = createSceneGeometryBuilder(isLight);

    const posOf = (id) => layout?.positions?.get(id) || model.compById.get(id)?.pos || [0, 0, 0];
    const floorY = (bounds.min?.[1] ?? -1.5) - (isMacroMode ? 1.15 : 0.92);
    const datumR = Math.max(4.5, bounds.radius * 1.16);
    const [bcx, , bcz] = bounds.center;




    b.addRingXZ(bcx, floorY, bcz, datumR * 0.56, 72, palette.datumRing, palette.datumAlpha * 0.72);
    b.addRingXZ(bcx, floorY, bcz, datumR * 0.96, 96, palette.datumRing, palette.datumAlpha * 1.0);
    b.addRingXZ(bcx, floorY, bcz, datumR * 1.24, 108, palette.datumRing, palette.datumAlpha * 0.62);


    const tickOuter = datumR * 1.24;
    for (let i = 0; i < 24; i++) {
      const a = (i / 24) * Math.PI * 2;
      const isMajor = i % 6 === 0;
      const rIn = tickOuter - (isMajor ? 0.58 : 0.24);
      b.addLine(
        [bcx + Math.cos(a) * rIn, floorY, bcz + Math.sin(a) * rIn],
        [bcx + Math.cos(a) * tickOuter, floorY, bcz + Math.sin(a) * tickOuter],
        palette.datumRing,
        palette.datumAlpha * (isMajor ? 1.4 : 0.75),
      );
      if (isMajor) {
        b.addLine(
          [bcx + Math.cos(a) * (datumR * 0.16), floorY, bcz + Math.sin(a) * (datumR * 0.16)],
          [bcx + Math.cos(a) * (datumR * 0.96), floorY, bcz + Math.sin(a) * (datumR * 0.96)],
          palette.datumRing,
          palette.datumAlpha * 0.45,
        );
      }
    }


    if (model.anchor) {
      const gAng = -2.38;
      const gx = bcx + Math.cos(gAng) * (datumR * 1.06);
      const gz = bcz + Math.sin(gAng) * (datumR * 1.06);
      const gPos = [gx, floorY + 0.03, gz];
      const gPickId = registerRendered({
        primitive_id: `mesh:${paneId}:genesis_anchor:${model.repoKey}:${epochTag}`,
        primitive_kind: 'genesis_anchor',
        title: `Genesis Anchor (${model.anchor.anchor_short_sha || 'root'})`,
        subtitle: model.anchor.anchor_date ? model.anchor.anchor_date.slice(0, 10) : 'Historical origin',
        subject_refs: [
          `repo:${model.repository}`,
          `commit:${model.anchor.anchor_short_sha || model.headShort}`,
        ],
        revision_clock: {
          source_rev: model.anchor.anchor_sha || model.headSha,
          governance_rev: null,
          source_clock: model.anchor.anchor_date || null,
          governance_clock: null,
        },
        derivation: {
          formula_or_method: `Earliest verifiable Decapod anchor via ${model.anchor.basis || 'decapod_config_toml'}`,
          parameters: { confidence: model.anchor.confidence || 'verifiable_init' },
          is_computed_representation: false,
        },
        epistemic_class: 'historical_anchor_boundary',
        coverage_and_limits:
          model.anchor.disclosure ||
          'Earliest verifiable Decapod commit; pre-Decapod commits remain strictly pre_window_baseline.',
        summary_facts: [
          `Anchor: ${model.anchor.anchor_short_sha || 'unknown'} (${model.anchor.anchor_subject || 'init'})`,
          `Git commits from anchor: ${model.anchor.governed_commit_count ?? model.historyEpochs.total_governed_commits_exact ?? 'unknown'}`,
          `Pre-Decapod commits: ${model.anchor.pre_decapod_commit_count ?? 0}`,
        ],
        representation: 'mesh',
        pane_id: paneId,
        metadata: { anchor: model.anchor, shortId: `genesis_anchor:${model.repoKey}` },
      });
      pickWorldPos.set(gPickId, gPos);
      const gHi = hi.activeGenesis ? 1.0 : 0.0;
      b.addComponentForm('folio', gPos, 0.34, 0.86, palette.genesisGold, [0.12 + gHi * 0.28, 0.75, 0.96, gHi], gPickId);
      b.addRingXZ(gx, floorY + 0.02, gz, 0.52, 24, palette.genesisGold, 0.48 + gHi * 0.42);
      b.addRingXZ(gx, floorY + 0.02, gz, 0.72, 24, palette.bornJade, 0.26 + gHi * 0.3);
    }




    const activeCommunities = [];
    const commRenderGeom = new Map();
    shellSlices = [];
    if (isMacroMode) {
      for (const cm of model.communities) {
        const members = cm.componentIds.filter((id) => compSet.has(id));
        if (members.length === 0) continue;
        const g = layout?.communities?.get(cm.id) || {
          centroid: cm.centroid,
          radius: cm.radius,
          hull2D: cm.hull2D,
        };
        let minY = Infinity;
        let maxTopY = -Infinity;
        let existingCount = 0;
        let bornCount = 0;
        let transCount = 0;
        for (const mid of members) {
          const p = posOf(mid);
          const mComp = model.compById.get(mid);
          const estLog = Math.log10(Math.max(120, mComp?.sourceBytes || 120));
          const estR = 0.26 + Math.min(0.24, (estLog - 2.0) * 0.068);
          const estH = estR * 2.55;
          if (p[1] < minY) minY = p[1];
          if (p[1] + estH > maxTopY) maxTopY = p[1] + estH;
          const st = epochStates?.[mid]?.status;
          if (!st || st !== 'absent_at_epoch') existingCount++;
          if (st === 'born_in_epoch') bornCount++;
          if (st === 'transformed_in_epoch') transCount++;
        }
        const baseY = Math.max(floorY + 0.08, minY - 0.58);
        const crownY = Math.max(maxTopY + 0.62, baseY + 2.15);
        const tint = palette.formations[cm.colorIndex % palette.formations.length];
        const isCommHovered = hi.hoveredCommIds.has(cm.id);
        const isCommActive = hi.activeCommIds.has(cm.id);
        const dimFactor = hi.hasFocus && !isCommActive ? Math.max(0.68, hi.backgroundDimFloor) : 1.0;


        const allAbsent = Boolean(epochStates && existingCount === 0);
        const shellAlpha = allAbsent ? 0.055 : (isLight ? 0.20 : 0.23) * dimFactor;
        const shellTint = allAbsent ? palette.ghostWire : tint;
        const shellVeilClear = isCommHovered ? 1.0 : (isCommActive ? 0.68 : 0.0);

        if (!meshFilters.showShells) {
          commRenderGeom.set(cm.id, {
            cm,
            centroid: g.centroid,
            baseY,
            crownY,
            tint: shellTint,
            allAbsent,
            pickId: 0,
          });
          activeCommunities.push(cm);
          continue;
        }

        const formPickId = registerRendered({
          primitive_id: `mesh:${paneId}:${slice.id}:${epochTag}:formation_domain:${cm.id}`,
          primitive_kind: 'formation_domain',
          title: `Subsystem: ${cm.label}`,
          subtitle: `${members.length} modules | ${cm.totalFiles} files`,
          subject_refs: [
            `formation:${cm.id}`,
            `repo:${model.repository}`,
            ...members.slice(0, 8).map((cid) => `component:${cid}`),
          ],
          revision_clock: {
            source_rev: epochArch?.revision_sha || model.headSha,
            governance_rev: null,
            source_clock: epochDetail?.date_end || model.extractedAt,
            governance_clock: null,
          },
          derivation: {
            formula_or_method:
              'Architectural subsystem envelope enclosing grouped repository modules.',
            parameters: {
              member_count: members.length,
              layer: cm.layer,
              epoch: epochId || 'HEAD',
            },
            is_computed_representation: true,
          },
          epistemic_class: 'computed_structural_representation',
          coverage_and_limits:
            'Computed subsystem envelope enclosing recorded modules.',
          summary_facts: [
            `Members: ${members.length} modules (${cm.totalFiles} files, ${(cm.totalBytes / 1024).toFixed(1)} KB)`,
            `Governed: ${cm.governedCount} | Cyclic modules: ${cm.sccMemberCount} | Fragile links: ${cm.sdpCount}`,
            epochStates
              ? `At ${epochDetail?.label || epochId}: ${existingCount}/${members.length} present (${bornCount} added, ${transCount} changed)`
              : `Includes: ${members.slice(0, 4).join(', ')}`,
          ],
          representation: 'mesh',
          pane_id: paneId,
          drilldown_available: { isolate_community: true, amnion: true },
          metadata: {
            communityId: cm.id,
            shortId: cm.id,
            label: cm.label,
            memberCount: members.length,
          },
        });

        const crownAnchor = [g.centroid[0], crownY + 0.14, g.centroid[2]];
        pickWorldPos.set(formPickId, crownAnchor);

        const shellStartVert = Math.floor(b.shell.len / 13);
        b.addFormationShell(
          g.centroid,
          g.hull2D,
          baseY,
          crownY,
          shellTint,
          shellAlpha,
          0.0,
          formPickId,
        );
        const shellVertCount = Math.floor(b.shell.len / 13) - shellStartVert;
        if (shellVertCount > 0) {
          shellSlices.push({
            commId: cm.id,
            centroid: [g.centroid[0], 0.5 * (baseY + crownY), g.centroid[2]],
            radius: Math.max(2.2, g.radius || 3.2),
            startVert: shellStartVert,
            vertCount: shellVertCount,
            currentVeil: shellVeilByComm.has(cm.id) ? shellVeilByComm.get(cm.id) : shellVeilClear,
            targetVeil: shellVeilClear,
          });
        }

        commRenderGeom.set(cm.id, {
          cm,
          centroid: g.centroid,
          baseY,
          crownY,
          tint: shellTint,
          allAbsent,
          pickId: formPickId,
        });
        activeCommunities.push(cm);


        const tags = [];
        if (cm.sccMemberCount > 0 && !allAbsent) tags.push({ text: 'Cycle', color: palette.hudScc });
        if (cm.governedCount > 0 && !allAbsent) tags.push({ text: 'Tracked', color: palette.hudGov });
        if (bornCount > 0) tags.push({ text: `+${bornCount} BORN`, color: palette.hudJade });

        labelAnchors.push({
          kind: 'formation',
          pickId: formPickId,
          worldPos: crownAnchor,
          title: cm.label.toUpperCase(),
          countText: `${members.length}`,
          subtitle: allAbsent ? 'ABSENT AT EPOCH' : '',
          dotColor: rgbToCss(shellTint),
          tags,
          priority: (isCommActive ? 1000 : 0) + members.length * 10 + (cm.sccMemberCount > 0 ? 15 : 0),
          isActive: isCommActive,
          isMuted: allAbsent || (hi.hasFocus && !isCommActive),
        });
      }
    }





    const presentCompSet = new Set();

    for (const shortId of compIds) {
      const comp = model.compById.get(shortId);
      if (!comp) continue;
      const pos = posOf(shortId);
      const candidateState = epochStates?.[shortId];
      const epState = candidateState?.canonical_id === comp.canonicalId ? candidateState : null;
      const epStatus = epochId ? epState?.status || 'unavailable' : 'head';
      const isAbsent = epStatus === 'absent_at_epoch';
      const historicalUnknown = Boolean(epochId && !epState);
      const isBorn = epStatus === 'born_in_epoch';
      const isTransformed = epStatus === 'transformed_in_epoch';
      const isUnchanged = epStatus === 'preexisting_unchanged';
      if (!isAbsent && !historicalUnknown) presentCompSet.add(shortId);

      const isActive = hi.activeCompIds.has(shortId);
      const isNbr = hi.neighborCompIds.has(shortId);
      const isAffected = isHypothetical && affectedSet.has(shortId);
      const dim = hi.hasFocus && !isActive && !isNbr ? hi.backgroundDimFloor : 1.0;



      const revision = epochArch?.revision_sha || model.headSha;
      const compRefs = [`component:${comp.shortId}`, `repo:${model.repository}`, `rev:${epochId ? revision : model.headShort}`];
      const epistemicClass = epochId
        ? isAbsent ? 'absent_at_epoch' : isUnchanged ? 'pre_window_baseline' : 'observed_unproven'
        : comp.fourRealityPosture;
      if (!epochId && epistemicClass !== 'unlinked_observed') {
        for (const task of comp.linkedTasks.slice(0, 4)) compRefs.push(`task:${task}`);
      }
      const compFacts = epState ? [
        `Epoch status: ${epStatus} · ${epState.files_at_epoch} files · ${(epState.bytes_at_epoch / 1024).toFixed(1)} KB`,
      ] : [
        `Files: ${comp.fileCount} | Size: ${(comp.sourceBytes / 1024).toFixed(1)} KB | Layer: ${comp.layer}`,
        `Coupling: Ca=${comp.ca}, Ce=${comp.ce}, I=${comp.instability === null ? 'n/a' : comp.instability.toFixed(2)}, C_B=${comp.cb_dir.toFixed(4)}`,
        `Posture: ${comp.fourRealityPosture} | SCC: ${comp.inScc ? `${comp.sccMembers.length} nodes` : 'acyclic'}`,
      ];

      const compPickId = historicalUnknown ? 0 : registerRendered({
        primitive_id: `mesh:${paneId}:${slice.id}:${epochTag}:component_node:${comp.shortId}`,
        primitive_kind: 'component_node',
        title: comp.shortId,
        subtitle: epState ? `${epStatus} | ${epState.files_at_epoch}f` : `${comp.layer} | ${comp.fileCount} files`,
        subject_refs: compRefs,
        revision_clock: {
          source_rev: revision,
          governance_rev: epochId ? null : comp.binding?.revision_sha || null,
          source_clock: epochId ? epochDetail?.date_end || null : comp.lastTouchedClock || model.extractedAt,
          governance_clock: !epochId && comp.binding ? model.extractedAt : null,
        },
        derivation: {
          formula_or_method: epochId
            ? 'Committed-tree observation shown in the shared spatial reference frame'
            : isMacroMode
              ? 'Component form from recorded layer, positioned via the Laplacian and condensation DAG'
              : 'Component form from recorded layer, positioned using the slice layout and DAG potential',
          parameters: epochId ? { epoch_status: epStatus } : {
            ca: comp.ca,
            ce: comp.ce,
            instability: comp.instability,
            cb_dir: comp.cb_dir,
            field: fieldId,
          },
          is_computed_representation: false,
        },
        epistemic_class: epistemicClass,
        coverage_and_limits: epochId
          ? 'Committed-tree observation. Current metrics and governance evidence are unavailable for this component at the selected revision.'
          : 'Static module boundary from committed Git tree; static metrics do not prove runtime execution.',
        summary_facts: compFacts,
        representation: 'mesh',
        pane_id: paneId,
        drilldown_available: { isolate_neighborhood: !epochId, open_source: !isAbsent, amnion: true },
        metadata: {
          shortId: comp.shortId,
          componentId: comp.shortId,
          communityId: comp.communityId,
          epochStatus: epStatus,
        },
      });
      if (compPickId) pickWorldPos.set(compPickId, pos);


      const logSize = Math.log10(Math.max(120, comp.sourceBytes || 120));
      const baseRadius = isMacroMode
        ? 0.26 + Math.min(0.24, (logSize - 2.0) * 0.068)
        : 0.36 + Math.min(0.28, (logSize - 2.0) * 0.082);
      const scaleMult = isTransformed
        ? clamp(epState.scale_ratio_vs_head || 0.8, 0.48, 1.35)
        : isBorn
          ? 1.06
          : 1.0;
      const rNode = baseRadius * Math.pow(scaleMult, 0.45);
      const hNode = (isMacroMode ? rNode * 2.55 : rNode * 2.15) * Math.pow(scaleMult, 0.55);

      let col = epochId ? palette.baselineSlate : scalarColorForComponent(comp, fieldId, model, palette, isLight);
      if (isUnchanged) col = palette.baselineSlate;
      else if (isBorn) col = mixRgb(col, palette.bornJade, 0.62);
      else if (isTransformed) col = mixRgb(col, palette.transformedCyan, 0.48);
      if (isAffected) col = mixRgb(col, palette.hypoAura, 0.38);

      const finalCol = dim < 0.99 ? mixRgb(palette.fogColor, col, dim) : col;
      const hiBoost = isActive ? 1.0 : isNbr ? 0.35 : 0.0;
      const form = workspaceComponentForm(comp.layer);
      const emissive = (isBorn ? 0.14 : isTransformed ? 0.10 : 0.04) * dim + hiBoost * 0.19;

      const solidStart = b.solid.len;
      const pickStart = b.pickSolid.len;
      if (isAbsent || historicalUnknown) {

        b.addComponentForm(form, pos, rNode, hNode, palette.ghostWire, [0, 0, 0, 0], compPickId, 0.24 * dim + hiBoost * 0.35);
        if (!isMacroMode) {
          labelAnchors.push({
            kind: 'component',
            pickId: compPickId,
            worldPos: [pos[0], pos[1] + hNode * 0.65 + 0.22, pos[2]],
            title: comp.shortId,
            subtitle: isAbsent ? 'ABSENT AT EPOCH' : 'OBSERVATION UNAVAILABLE',
            dotColor: rgbToCss(palette.ghostWire),
            tags: [],
            priority: (isActive ? 1000 : 0) + 1,
            isActive,
            isMuted: true,
          });
        }
      } else if (isMacroMode) {
        b.addComponentForm(form, pos, rNode, hNode, finalCol, [emissive, 0.65 + hiBoost * 0.5, 0.96, hiBoost], compPickId);
        if (!epochId && comp.inScc && meshFilters.showCycleHalos) {
          b.addRingXZ(pos[0], pos[1] - hNode * 0.22, pos[2], rNode * 1.35, 24, palette.sccColor, 0.52 * dim + hiBoost * 0.38);
        }
        if (!epochId && comp.isGoverned && meshFilters.showGovArches) {
          b.addRingXZ(pos[0], pos[1] + hNode * 0.08, pos[2], rNode * 1.28, 24, palette.govBrass, 0.54 * dim + hiBoost * 0.35);
        }

        const macroDetails = buildPointedComponentDetails(comp, model, epState, epStatus);
        const macroTags = [];
        if (!epochId && comp.inScc) macroTags.push({ text: 'Cycle', color: palette.hudScc });
        if (!epochId && comp.isGoverned) macroTags.push({ text: 'Tracked', color: palette.hudGov });
        if (isAffected) macroTags.push({ text: 'Sim', color: palette.hudHypo });
        const macroAnchor = {
          kind: 'component',
          pickId: compPickId,
          worldPos: [pos[0], pos[1] + hNode + 0.24, pos[2]],
          title: comp.shortId,
          subtitle: macroDetails.subtitle,
          detailLine: macroDetails.detailLine,
          dotColor: rgbToCss(finalCol),
          tags: macroTags,
          priority: (isActive ? 1000 : 0) + (isNbr ? 250 : 0) + comp.totalDegree * 6 + comp.fileCount,
          isActive,
          isMuted: hi.hasFocus && !isActive && !isNbr,
        };
        macroComponentAnchors.push(macroAnchor);
        if (!meshFilters.showShells) {
          labelAnchors.push(macroAnchor);
        }
      } else {
        b.addComponentForm(form, pos, rNode, hNode, finalCol,
          [emissive, 0.76 + hiBoost * 0.55, 0.98, hiBoost], compPickId);
        const showSccAccent = !epochId && comp.inScc && meshFilters.showCycleHalos;
        const showGovAccent = !epochId && comp.isGoverned && meshFilters.showGovArches;
        const sockCol = showSccAccent ? palette.sccColor : showGovAccent ? palette.govBrass : finalCol;
        b.addRingXZ(pos[0], pos[1] - 0.02, pos[2], rNode * 1.52, 32, sockCol, 0.62 * dim + hiBoost * 0.36);
        b.addRingXZ(pos[0], pos[1] - 0.02, pos[2], rNode * 1.92, 36, sockCol, 0.22 * dim + hiBoost * 0.28);

        const crownPos = [pos[0], pos[1] + hNode * 0.85, pos[2]];
        b.addGlowSprite(
          crownPos,
          rNode * (isActive ? 4.4 : (showSccAccent ? 3.8 : showGovAccent ? 3.2 : 2.8)),
          sockCol,
          0,
          (isActive ? 0.78 : showSccAccent ? 0.56 : showGovAccent ? 0.42 : 0.28) * dim,
          (comp.totalDegree || 0) * 0.19,
        );
        if (isActive || showSccAccent) {
          b.addGlowSprite(crownPos, rNode * (isActive ? 5.0 : 3.6), sockCol, isActive ? 2 : 1, (isActive ? 0.62 : 0.42) * dim, 0.1);
        }

        b.addLine([pos[0], pos[1] - 0.03, pos[2]], [pos[0], floorY, pos[2]], sockCol, 0.22 * dim);
        b.addRingXZ(pos[0], floorY + 0.01, pos[2], rNode * 0.64, 20, sockCol, 0.28 * dim);


        const details = buildPointedComponentDetails(comp, model, epState, epStatus);
        const tags = [];
        if (!epochId && comp.inScc) tags.push({ text: 'Cycle', color: palette.hudScc });
        if (!epochId && comp.isGoverned) tags.push({ text: 'Tracked', color: palette.hudGov });
        if (isAffected) tags.push({ text: 'Sim', color: palette.hudHypo });

        labelAnchors.push({
          kind: 'component',
          pickId: compPickId,
          worldPos: [pos[0], pos[1] + hNode + (isBorn || isTransformed ? 0.85 : 0.28), pos[2]],
          title: comp.shortId,
          subtitle: details.subtitle,
          detailLine: details.detailLine,
          dotColor: rgbToCss(finalCol),
          tags,
          priority: (isActive ? 1000 : 0) + (isNbr ? 250 : 0) + comp.totalDegree * 6 + comp.fileCount,
          isActive,
          isMuted: hi.hasFocus && !isActive && !isNbr,
        });
      }

      if (compPickId && !isAbsent) {
        inspectionGeometry.set(comp.shortId, {
          origin: pos,
          pickId: compPickId,
          ranges: [['solid', solidStart, b.solid.len], ['pickSolid', pickStart, b.pickSolid.len]],
        });
      }


      if (isActive) {
        b.addRingXZ(pos[0], pos[1], pos[2], rNode * 2.05, 36, palette.highlightGlow, 0.78);
      }


      if (isAffected && !isAbsent) {
        b.addRingXZ(pos[0], pos[1] + 0.04, pos[2], rNode * 1.92, 32, palette.hypoViolet, 0.62);
      }




      if ((isBorn || isTransformed) && epState) {
        const deltaPos = [pos[0], pos[1] + hNode * (isMacroMode ? 0.92 : 1.18) + 0.34, pos[2]];
        const deltaEpistemic =
          epState.attribution_class === 'unlinked_observed'
            ? 'unlinked_observed'
            : 'historical_architectural_delta';
        const deltaRefs = [
          `component:${comp.shortId}`,
          `epoch:${epochId}`,
          `commit:${epochArch?.revision_short || model.headShort}`,
        ];
        const df = epState.files_delta_from_prev;
        const dbKb = (epState.bytes_delta_from_prev / 1024).toFixed(1);
        const deltaPickId = registerRendered({
          primitive_id: `mesh:${paneId}:${slice.id}:${epochTag}:architectural_delta:${comp.shortId}`,
          primitive_kind: 'architectural_delta',
          title: `${isBorn ? 'Born' : 'Transformed'}: ${comp.shortId}`,
          subtitle: `${epochDetail?.label || epochId} | ${df >= 0 ? '+' : ''}${df}f (${epState.bytes_delta_from_prev >= 0 ? '+' : ''}${dbKb} KB)`,
          subject_refs: deltaRefs,
          revision_clock: {
            source_rev: epochArch?.revision_sha || model.headSha,
            governance_rev: null,
            source_clock: epochDetail?.date_end || model.extractedAt,
            governance_clock: null,
          },
          derivation: {
            formula_or_method:
              'Exact git ls-tree structural delta comparing epoch end tree against previous epoch boundary, preserving first-parent vs full Git DAG commit counts',
            parameters: {
              status: epStatus,
              scale_ratio_vs_head: epState.scale_ratio_vs_head,
              first_parent_commits: epochArch?.first_parent_commits_in_epoch ?? 0,
              full_dag_commits: epochArch?.full_dag_commits_in_epoch ?? 0,
            },
            is_computed_representation: false,
          },
          epistemic_class: deltaEpistemic,
          coverage_and_limits:
            epochArch?.epistemic_disclosure ||
            'Exact git ls-tree snapshot delta; unlinked commits remain unattributed.',
          summary_facts: [
            `Status: ${epStatus} | Scale vs HEAD: ${epState.scale_ratio_vs_head}x`,
            `Delta: ${df >= 0 ? '+' : ''}${df} files, ${epState.bytes_delta_from_prev >= 0 ? '+' : ''}${dbKb} KB (${epState.files_at_epoch}f at ${epochArch?.revision_short || epochId})`,
            `Commits in epoch: first_parent=${epochArch?.first_parent_commits_in_epoch ?? 0}, full_dag=${epochArch?.full_dag_commits_in_epoch ?? 0} | checkpoint trailers touching=${epState.checkpoints_touching}`,
          ],
          representation: 'mesh',
          pane_id: paneId,
          drilldown_available: { open_source: true, amnion: true },
          metadata: {
            shortId: comp.shortId,
            componentId: comp.shortId,
            epochId,
            status: epStatus,
            filesDelta: df,
            bytesDelta: epState.bytes_delta_from_prev,
            scaleRatio: epState.scale_ratio_vs_head,
            firstParentCommits: epochArch?.first_parent_commits_in_epoch ?? 0,
            fullDagCommits: epochArch?.full_dag_commits_in_epoch ?? 0,
          },
        });
        pickWorldPos.set(deltaPickId, deltaPos);

        const deltaColor = isBorn ? palette.bornJade : mixRgb(palette.transformedCyan, palette.govBrass, 0.35);
        b.addRevisionPair(deltaPos, 0.20, 0.46, deltaColor, [0.16, 0.9, 0.98, isActive ? 1.0 : 0.25], deltaPickId);

        b.addRingXZ(pos[0], pos[1] - 0.14, pos[2], rNode * (isBorn ? 1.85 : 1.62), 28, deltaColor, (isBorn ? 0.78 : 0.62) * dim);
        b.addLine([pos[0], pos[1] + hNode * 0.65, pos[2]], [deltaPos[0], deltaPos[1] - 0.18, deltaPos[2]], deltaColor, 0.42 * dim);
      }




      if (meshFilters.showGovArches && comp.isGoverned && !isAbsent) {
        const govPickId = registerRendered({
          primitive_id: `mesh:${paneId}:${slice.id}:${epochTag}:governance_binding:${comp.shortId}`,
          primitive_kind: 'governance_binding',
          title: `Governance Binding: ${comp.shortId}`,
          subtitle: `${epochId ? 'Current overlay · ' : ''}${comp.linkedTasks.length} tasks | ${comp.linkedSpecs.length} specs`,
          subject_refs: [
            `component:${comp.shortId}`,
            `repo:${model.repository}`,
            ...comp.linkedTasks.slice(0, 6).map((t) => `task:${t}`),
            ...comp.linkedSpecs.slice(0, 4).map((s) => `spec:${s}`),
          ],
          revision_clock: {
            source_rev: model.headSha,
            governance_rev: comp.binding?.revision_sha || model.headShort,
            source_clock: model.extractedAt,
            governance_clock: model.extractedAt,
          },
          derivation: {
            formula_or_method: 'Independent governance overlay binding from live corpus.overlay.bindings anchored to component socket',
            parameters: {
              linked_tasks: comp.linkedTasks.length,
              linked_specs: comp.linkedSpecs.length,
            },
            is_computed_representation: false,
          },
          epistemic_class: 'governance_binding_overlay',
          coverage_and_limits:
            'Independent governance overlay distinct from static code_graph; binding records custody linkage and does not establish runtime proof.',
          summary_facts: [
            `Component: ${comp.shortId} (${comp.fourRealityPosture})`,
            `Linked tasks: ${comp.linkedTasks.length > 0 ? comp.linkedTasks.slice(0, 4).join(', ') : 'none'}`,
            `Linked specs: ${comp.linkedSpecs.length > 0 ? comp.linkedSpecs.slice(0, 3).join(', ') : 'none'}`,
          ],
          representation: 'mesh',
          pane_id: paneId,
          metadata: {
            shortId: comp.shortId,
            componentId: comp.shortId,
            linkedTasks: comp.linkedTasks,
            linkedSpecs: comp.linkedSpecs,
          },
        });

        const spanR = rNode * (isMacroMode ? 1.25 : 1.58);
        const archH = hNode * (isMacroMode ? 1.15 : 1.48) + (isMacroMode ? 0.32 : 0.72);
        const angle = (comp.communityIndex * 0.9 + comp.fileCount * 0.37) % Math.PI;
        const dx = Math.cos(angle) * spanR;
        const dz = Math.sin(angle) * spanR;
        const baseArchY = isMacroMode ? pos[1] - 0.12 : pos[1] - 0.22;
        const gp0 = [pos[0] - dx, baseArchY, pos[2] - dz];
        const gp3 = [pos[0] + dx, baseArchY, pos[2] + dz];
        const gp1 = [pos[0] - dx * 0.72, pos[1] + archH, pos[2] - dz * 0.72];
        const gp2 = [pos[0] + dx * 0.72, pos[1] + archH, pos[2] + dz * 0.72];
        pickWorldPos.set(govPickId, [pos[0], pos[1] + archH * 0.8, pos[2]]);

        b.addBezierRibbon({
          p0: gp0,
          p1: gp1,
          p2: gp2,
          p3: gp3,
          segments: 20,
          width: isMacroMode ? 0.032 : 0.055,
          colorStart: palette.govBrass,
          colorEnd: palette.govBrass,
          alpha: (isMacroMode ? 0.52 : 0.84) * dim + (isActive ? 0.28 : 0),
          flowSpeed: 0.2,
          dashMode: 1.0,
          highlight: isActive ? 0.8 : 0,
          pickId: govPickId,
        });
      }
    }




    const sliceEdgeSet = new Set(slice?.edgeKeys || []);
    const sliceEdges = meshFilters.showEdges
      ? (historicalDependencies?.edges ?? model.edges.filter(
          (e) => sliceEdgeSet.has(e.key) && compSet.has(e.from) && compSet.has(e.to),
        )).filter((e) => {
          if (e.from === e.to) return false;
          if (!compSet.has(e.from) || !compSet.has(e.to)) return false;
          const compFrom = model.compById.get(e.from);
          const compTo = model.compById.get(e.to);
          const sameGroup = Boolean(compFrom?.communityId && compFrom.communityId === compTo?.communityId);
          if (sameGroup && !meshFilters.showIntraGroupEdges) return false;
          if (!sameGroup && !meshFilters.showCrossGroupEdges) return false;
          const isRisk = Boolean(e.isSccEdge || e.isSdpViolation);
          if (isRisk && !meshFilters.showRiskEdges) return false;
          if (!isRisk && !meshFilters.showHealthyEdges) return false;
          if (meshFilters.edgesHoverOnly) {
            const selectedMatch = hi.activeEdgeKeys.has(e.key) || hi.activeCompIds.has(e.from) || hi.activeCompIds.has(e.to);
            if (!selectedMatch) return false;
          }
          return true;
        })
      : [];


    const buildEdgeBezier = (pFrom, pTo, liftBoost = 0, lateralOffset = 0, spanLiftScale = 0.20, minLift = 0.42, maxLift = 3.4) => {
      const dx = pTo[0] - pFrom[0];
      const dy = pTo[1] - pFrom[1];
      const dz = pTo[2] - pFrom[2];
      const horiz = Math.hypot(dx, dz) || 1;
      const span = Math.hypot(dx, dy, dz);
      const lift = clamp(span * spanLiftScale, minLift, maxLift) + liftBoost;
      const px = (-dz / horiz) * lateralOffset;
      const pz = (dx / horiz) * lateralOffset;
      const p1 = [lerp(pFrom[0], pTo[0], 0.30) + px, Math.max(pFrom[1], pTo[1]) + lift * 0.85, lerp(pFrom[2], pTo[2], 0.30) + pz];
      const p2 = [lerp(pFrom[0], pTo[0], 0.70) + px, Math.max(pFrom[1], pTo[1]) + lift * 0.85, lerp(pFrom[2], pTo[2], 0.70) + pz];
      return { p0: pFrom, p1, p2, p3: pTo, mid: evalCubicBezier(pFrom, p1, p2, pTo, 0.5) };
    };



    {
      const pairSet = new Set(sliceEdges.map((e) => `${e.from}->${e.to}`));
      const orderedEdges = sliceEdges.length > 420
        ? [...sliceEdges].sort((a, bEdge) => {
            const sa = (a.isSccEdge ? 1000 : 0) + (a.isSdpViolation ? 500 : 0) +
              (hi.activeEdgeKeys.has(a.key) || hi.activeCompIds.has(a.from) || hi.activeCompIds.has(a.to) ? 800 : 0) +
              (a.weight || 1);
            const sb = (bEdge.isSccEdge ? 1000 : 0) + (bEdge.isSdpViolation ? 500 : 0) +
              (hi.activeEdgeKeys.has(bEdge.key) || hi.activeCompIds.has(bEdge.from) || hi.activeCompIds.has(bEdge.to) ? 800 : 0) +
              (bEdge.weight || 1);
            return sb - sa;
          })
        : sliceEdges;
      const edgeDensity = orderedEdges.length;
      const macroScale = isMacroMode
        ? clamp(1.0 - Math.max(0, edgeDensity - 28) / 260, 0.58, 0.90)
        : 1.0;

      let ribbonCount = 0;
      for (const e of orderedEdges) {
        if (e.from === e.to) continue;
        const absentTouch = Boolean(epochStates && (!presentCompSet.has(e.from) || !presentCompSet.has(e.to)));
        const compFrom = model.compById.get(e.from);
        const compTo = model.compById.get(e.to);
        const sameGroup = Boolean(compFrom?.communityId && compFrom.communityId === compTo?.communityId);
        const rawFrom = posOf(e.from);
        const rawTo = posOf(e.to);
        const pFrom = [rawFrom[0], rawFrom[1] + 0.14, rawFrom[2]];
        const pTo = [rawTo[0], rawTo[1] + 0.14, rawTo[2]];
        const isBidirectional = pairSet.has(`${e.to}->${e.from}`);
        const lateral = isBidirectional ? (sameGroup ? 0.22 : 0.34) : 0.0;
        const lift = sameGroup
          ? (e.isSccEdge ? 0.34 : e.isSdpViolation ? 0.42 : 0.16)
          : (e.isSccEdge ? 0.64 : e.isSdpViolation ? 0.84 : (isMacroMode ? 0.48 : 0.28));
        const bz = sameGroup
          ? buildEdgeBezier(pFrom, pTo, lift, lateral, 0.16, 0.26, 1.55)
          : buildEdgeBezier(pFrom, pTo, lift, lateral, 0.20, 0.55, 3.4);

        const isEdgeHi =
          hi.activeEdgeKeys.has(e.key) ||
          hi.activeCompIds.has(e.from) ||
          hi.activeCompIds.has(e.to);
        const isCommTouch = Boolean(
          (compFrom?.communityId && hi.activeCommIds.has(compFrom.communityId)) ||
          (compTo?.communityId && hi.activeCommIds.has(compTo.communityId)),
        );
        const dim = hi.hasFocus ? (isEdgeHi ? 1.0 : isCommTouch ? 0.42 : 0.14) : 1.0;

        const pKind = e.isSccEdge ? 'scc_cycle' : e.isSdpViolation ? 'sdp_violation' : 'dependency_edge';
        const ePickId = registerRendered(historicalDependencies
          ? store.historicalDependencyRecord(paneId, e, historicalDependencies)
          : {
          primitive_id: `mesh:${paneId}:${slice.id}:${epochTag}:${pKind}:${e.key}`,
          primitive_kind: pKind,
          title: `${e.from} -> ${e.to}`,
          subtitle: e.isSccEdge
            ? `Circular dependency (${sameGroup ? 'within group' : 'cross-group'}, w=${e.weight})`
            : e.isSdpViolation
              ? `Fragile dependency (+${(e.deltaI || 0).toFixed(3)})`
              : `${sameGroup ? 'Intra-group' : 'Cross-group'} ${e.edgeKind} (w=${e.weight})`,
          subject_refs: [`edge:${e.key}`, `component:${e.from}`, `component:${e.to}`, `rev:${model.headShort}`],
          revision_clock: {
            source_rev: model.headSha,
            governance_rev: null,
            source_clock: model.extractedAt,
            governance_clock: null,
          },
          derivation: {
            formula_or_method: e.isSccEdge
              ? 'Mutual dependency cycle edge between modules'
              : e.isSdpViolation
                ? 'Dependency from a more stable module to a less stable module'
                : `Static ${e.edgeKind} dependency between modules`,
            parameters: { weight: e.weight, delta_i: e.deltaI, is_scc: e.isSccEdge, same_group: sameGroup },
            is_computed_representation: false,
          },
          epistemic_class: 'observed_unproven',
          coverage_and_limits:
            'Static module dependency edge; does not measure runtime invocation rate. Counterfactual severing is strictly read-only.',
          summary_facts: [
            `Direction: ${e.from} -> ${e.to} (${e.edgeKind}, ${sameGroup ? 'same group' : 'cross-group'}, weight ${e.weight})`,
            `Cycle: ${e.isSccEdge ? 'Yes' : 'No'} | Stability drift: ${e.isSdpViolation ? `+${(e.deltaI || 0).toFixed(3)}` : 'None'}`,
            `Evidence: ${e.evidenceRefs.length > 0 ? e.evidenceRefs.slice(0, 2).join('; ') : 'static code graph'}`,
          ],
          representation: 'mesh',
          pane_id: paneId,
          drilldown_available: { simulate_sever: true, isolate_scc: e.isSccEdge, amnion: true },
          metadata: { edgeKey: e.key, from: e.from, to: e.to, isScc: e.isSccEdge, isSdp: e.isSdpViolation, sameGroup },
        });
        pickWorldPos.set(ePickId, bz.mid);

        if (absentTouch) {
          for (let s = 0; s < 10; s++) {
            b.addLine(
              evalCubicBezier(bz.p0, bz.p1, bz.p2, bz.p3, s / 10),
              evalCubicBezier(bz.p0, bz.p1, bz.p2, bz.p3, (s + 1) / 10),
              palette.ghostWire,
              0.04,
            );
          }
          continue;
        }

        const gFrom = compFrom?.communityId ? commRenderGeom.get(compFrom.communityId) : null;
        const gTo = compTo?.communityId ? commRenderGeom.get(compTo.communityId) : null;
        const colA = e.isSccEdge
          ? palette.sccColor
          : e.isSdpViolation
            ? palette.sdpColor
            : e.edgeKind === 'spec_ref'
              ? palette.edgeSpec
              : (sameGroup && gFrom?.tint ? mixRgb(gFrom.tint, palette.transformedCyan, 0.36) : (gFrom?.tint ? mixRgb(gFrom.tint, palette.edgeBase, 0.52) : palette.edgeBase));
        const colB = e.isSccEdge
          ? mixRgb(palette.sccColor, palette.sdpColor, 0.25)
          : e.isSdpViolation
            ? mixRgb(palette.sdpColor, palette.highlightGlow, 0.25)
            : (sameGroup && gTo?.tint ? mixRgb(gTo.tint, palette.highlightGlow, 0.34) : mixRgb(gTo?.tint || colA, palette.transformedCyan, 0.42));

        const allowRibbon = ribbonCount < 420 || e.isSccEdge || e.isSdpViolation || isEdgeHi;
        if (!allowRibbon) {
          const steps = 10;
          for (let s = 0; s < steps; s++) {
            b.addLine(
              evalCubicBezier(bz.p0, bz.p1, bz.p2, bz.p3, s / steps),
              evalCubicBezier(bz.p0, bz.p1, bz.p2, bz.p3, (s + 1) / steps),
              colA,
              (sameGroup ? 0.32 : 0.26) * dim,
            );
          }
          continue;
        }
        ribbonCount++;

        const baseW = sameGroup
          ? clamp((0.028 + Math.log1p(e.weight) * 0.012) * macroScale, 0.022, 0.058)
          : clamp((0.040 + Math.log1p(e.weight) * 0.016) * macroScale, 0.026, 0.084);
        const width = isEdgeHi && hi.hasFocus ? baseW * 1.24 : baseW;
        const baseAlpha = e.isSccEdge || e.isSdpViolation
          ? 0.90
          : sameGroup
            ? (isMacroMode ? 0.62 : 0.72)
            : (isMacroMode ? clamp(0.64 * macroScale + 0.14, 0.44, 0.72) : 0.72);

        b.addBezierRibbon({
          p0: bz.p0,
          p1: bz.p1,
          p2: bz.p2,
          p3: bz.p3,
          segments: sameGroup ? 16 : 20,
          width,
          colorStart: colA,
          colorEnd: colB,
          alpha: baseAlpha * dim,
          flowSpeed: e.isSccEdge ? 0.62 : (sameGroup ? 0.38 : 0.46),
          dashMode: e.isSccEdge ? 3.0 : 0.0,
          highlight: isEdgeHi && hi.hasFocus ? 0.92 : (e.isSccEdge ? 0.24 : 0.0),
          pickId: ePickId,
        });
      }
    }





    const sdlcOverlays = store.getSDLCOverlays ? store.getSDLCOverlays() : {};
    const sdlcObs = model.sdlc?.observation || null;
    const sdlcByComp = model.sdlc?.byComponent || new Map();


    if (!epochId && Array.isArray(model.governanceTruth?.uncommittedWorktrees)) {
      for (const wt of model.governanceTruth.uncommittedWorktrees) {
        for (const cid of wt.overlapping_components || []) {
          if (!compSet.has(cid)) continue;
          const p = posOf(cid);
          const wtPickId = registerRendered({
            primitive_id: `mesh:${paneId}:governance_worktree:${wt.worktree_id}:${cid}`,
            primitive_kind: 'governance_worktree',
            title: `Uncommitted Overlap · ${cid}`,
            subtitle: `${wt.branch || wt.worktree_id} · working_tree_uncommitted`,
            subject_refs: [`component:${cid}`, `repo:${model.repository}`],
            revision_clock: { source_rev: model.headSha, governance_rev: null, source_clock: model.extractedAt, governance_clock: null },
            derivation: { formula_or_method: 'Live local Git worktree overlap observation (strictly separate from committed HEAD)', parameters: { epistemic_label: 'working_tree_uncommitted' }, is_computed_representation: false },
            epistemic_class: 'working_tree_uncommitted',
            coverage_and_limits: 'Live uncommitted working tree modification. Never conflated with accepted HEAD architecture.',
            summary_facts: [
              'Status: working_tree_uncommitted (separate from committed HEAD)',
              `Worktree: ${wt.branch || wt.worktree_id} (${wt.dirty_count} modified files)`,
            ],
            representation: 'mesh',
            pane_id: paneId,
            metadata: { worktree: wt, shortId: cid, componentId: cid },
          });
          pickWorldPos.set(wtPickId, [p[0], p[1] + 0.05, p[2]]);
          b.addRingXZ(p[0], p[1] - 0.06, p[2], 0.96, 28, palette.sdpColor, 0.72);
        }
      }
    }

    if (!epochId && sdlcObs) {

      if (sdlcOverlays.iac) {
        for (const loc of (sdlcObs.iac_locations || []).slice(0, 64)) {
          const cid = stripCanonicalPrefix(loc.component_id || '');
          if (!cid || !compSet.has(cid)) continue;
          const p = posOf(cid);
          const iacPick = registerRendered({
            primitive_id: `mesh:${paneId}:sdlc_iac:${loc.id}`,
            primitive_kind: 'sdlc_iac',
            title: `${loc.kind} · ${loc.resource_name || loc.path}`,
            subtitle: `${loc.path}${loc.line ? `:${loc.line}` : ''} (${loc.provider || loc.kind})`,
            subject_refs: [`component:${cid}`, `repo:${model.repository}`, `rev:${model.headShort}`],
            revision_clock: { source_rev: model.headSha, governance_rev: null, source_clock: model.extractedAt, governance_clock: null },
            derivation: { formula_or_method: 'Committed-tree IaC overlay collar anchored by ComponentIDForPath', parameters: { kind: loc.kind, path: loc.path, line: loc.line || 1 }, is_computed_representation: false },
            epistemic_class: 'observed_unproven',
            coverage_and_limits: 'External observation · Does not establish Decapod proof.',
            summary_facts: [
              `IaC resource: ${loc.resource_type || loc.kind} (${loc.resource_name || 'resource'})`,
              `Location: ${loc.path}${loc.line ? `:${loc.line}` : ''}`,
              'External observation · Does not establish Decapod proof',
            ],
            representation: 'mesh',
            pane_id: paneId,
            metadata: { iac: loc, filePath: loc.path, line: loc.line || 1, shortId: cid, componentId: cid },
          });
          pickWorldPos.set(iacPick, [p[0], p[1] + 0.35, p[2]]);
          b.addRingXZ(p[0], p[1] + 0.24, p[2], 0.84, 28, palette.govBrass, 0.88);
          b.addRingXZ(p[0], p[1] + 0.32, p[2], 0.90, 28, palette.govBrass, 0.56);
          for (const rawTarget of loc.target_components || []) {
            const tid = stripCanonicalPrefix(rawTarget);
            if (!tid || tid === cid || !compSet.has(tid)) continue;
            const tp = posOf(tid);
            const bz = buildEdgeBezier([p[0], p[1] + 0.35, p[2]], [tp[0], tp[1] + 0.35, tp[2]], 0.72, 0.14);
            b.addBezierRibbon({
              p0: bz.p0, p1: bz.p1, p2: bz.p2, p3: bz.p3,
              segments: 16, width: 0.046,
              colorStart: palette.govBrass, colorEnd: palette.bornJade,
              alpha: 0.82, flowSpeed: 0.44, pickId: iacPick,
            });
          }
        }
      }


      if (sdlcOverlays.ci) {
        for (const run of (sdlcObs.ci_runs || []).slice(0, 48)) {
          const cid = stripCanonicalPrefix(run.component_id || '');
          if (!cid || !compSet.has(cid)) continue;
          const p = posOf(cid);
          const isExactPass = run.status === 'passed' && run.binding_status === 'exact_head';
          const isFail = run.status === 'failed';
          const ciCol = isExactPass ? palette.posture.verified_current : isFail ? palette.sccColor : palette.sdpColor;
          const ciPick = registerRendered({
            primitive_id: `mesh:${paneId}:sdlc_ci:${run.id}`,
            primitive_kind: 'sdlc_ci',
            title: `CI · ${run.pipeline}${run.job ? ` / ${run.job}` : ''}`,
            subtitle: `${run.status} (${run.binding_status || 'unbound'}) · ${run.provider}`,
            subject_refs: [`component:${cid}`, `repo:${model.repository}`, `rev:${(run.candidate_sha || model.headSha).slice(0, 8)}`],
            revision_clock: { source_rev: run.candidate_sha || model.headSha, governance_rev: null, source_clock: run.completed_at || model.extractedAt, governance_clock: null },
            derivation: { formula_or_method: 'Commit-anchored CI run observation overlay', parameters: { status: run.status, binding_status: run.binding_status }, is_computed_representation: false },
            epistemic_class: isExactPass ? 'observed_unproven' : 'proven_stale',
            coverage_and_limits: 'External observation · Does not establish Decapod proof.',
            summary_facts: [
              `Pipeline: ${run.pipeline} (${run.provider})`,
              `Status: ${run.status} · Binding: ${run.binding_status}`,
              'External observation · Does not establish Decapod proof',
            ],
            representation: 'mesh',
            pane_id: paneId,
            metadata: { ciRun: run, shortId: cid, componentId: cid },
          });
          pickWorldPos.set(ciPick, [p[0], p[1] + 0.95, p[2]]);
          b.addRingXZ(p[0], p[1] + 0.56, p[2], 0.78, 24, ciCol, 0.86);
          b.addGlowSprite([p[0], p[1] + 0.95, p[2]], 1.25, ciCol, 0, 0.52, 0.3);
        }
      }


      if (sdlcOverlays.runtime) {
        const deps = (sdlcObs.runtime_deployments || []).slice(0, 12);
        const orbitR = datumR * 1.18;
        for (let ri = 0; ri < deps.length; ri++) {
          const dep = deps[ri];
          const cid = stripCanonicalPrefix(dep.component_id || '');
          const ang = -Math.PI * 0.42 + ((ri + 0.5) / Math.max(1, deps.length)) * (Math.PI * 0.46);
          const bx = bcx + Math.cos(ang) * orbitR;
          const bz = bcz + Math.sin(ang) * orbitR;
          const by = floorY + 2.4 + (ri % 3) * 0.75;
          const rtCol = dep.state === 'running' ? palette.transformedCyan : dep.state === 'degraded' ? palette.sdpColor : palette.baselineSlate;
          const envLabel = String(dep.namespace || dep.context || dep.name || 'runtime');
          const rtPick = registerRendered({
            primitive_id: `mesh:${paneId}:sdlc_runtime:${dep.id}`,
            primitive_kind: 'sdlc_runtime',
            title: `${envLabel} · ${dep.name}`,
            subtitle: `${dep.runtime} (${dep.state}) · ${dep.commit_sha ? dep.commit_sha.slice(0, 8) : 'sha_unavailable'}`,
            subject_refs: [`repo:${model.repository}`, ...(cid ? [`component:${cid}`] : [])],
            revision_clock: { source_rev: dep.commit_sha || model.headSha, governance_rev: null, source_clock: dep.observed_at || model.extractedAt, governance_clock: null },
            derivation: { formula_or_method: 'North-East Orbital Runtime Environment Beacon overlay', parameters: { runtime: dep.runtime, state: dep.state, namespace: envLabel }, is_computed_representation: false },
            epistemic_class: 'observed_unproven',
            coverage_and_limits: 'External observation · Does not establish Decapod proof.',
            summary_facts: [
              `Environment: ${envLabel} (${dep.runtime} · ${dep.state})`,
              `Deployed commit: ${dep.commit_sha ? dep.commit_sha.slice(0, 12) : 'sha_unavailable'}`,
              'External observation · Does not establish Decapod proof',
            ],
            representation: 'mesh',
            pane_id: paneId,
            metadata: { runtime: dep, shortId: cid || null, componentId: cid || null },
          });
          pickWorldPos.set(rtPick, [bx, by, bz]);
          b.addOrbitalBeacon([bx, by, bz], 0.24, rtCol, [0.36, 0.84, 1.0, 0.42], rtPick, 0.65, { lowPoly: true, noTiltGimbal: true, glowScale: 3.6, glowAlpha: 0.66, starburst: true });
          labelAnchors.push({
            kind: 'formation',
            pickId: rtPick,
            worldPos: [bx, by + 0.42, bz],
            title: envLabel.toUpperCase(),
            countText: dep.state,
            subtitle: dep.commit_sha ? dep.commit_sha.slice(0, 7) : 'no sha',
            dotColor: rgbToCss(rtCol),
            tags: [{ text: 'Runtime', color: palette.hudCyan }],
            priority: 720,
            isActive: false,
            isMuted: false,
          });
          if (cid && compSet.has(cid)) {
            const tp = posOf(cid);
            const rtArc = buildEdgeBezier([bx, by, bz], [tp[0], tp[1] + 0.45, tp[2]], 0.9, 0.0);
            b.addBezierRibbon({
              p0: rtArc.p0, p1: rtArc.p1, p2: rtArc.p2, p3: rtArc.p3,
              segments: 18, width: 0.048,
              colorStart: rtCol, colorEnd: palette.bornJade,
              alpha: 0.78, flowSpeed: 0.48, pickId: rtPick,
            });
          }
        }

        for (const link of sdlcObs.correlations || []) {
          if (link.kind !== 'telemetry_observes' && link.kind !== 'runtime_executes') continue;
          const fa = stripCanonicalPrefix(link.from_component || '');
          const fb = stripCanonicalPrefix(link.to_component || '');
          if (!fa || !fb || fa === fb || !compSet.has(fa) || !compSet.has(fb)) continue;
          const bz = buildEdgeBezier(posOf(fa), posOf(fb), 1.05, 0.18);
          b.addBezierRibbon({
            p0: bz.p0, p1: bz.p1, p2: bz.p2, p3: bz.p3,
            segments: 18, width: 0.044,
            colorStart: palette.transformedCyan, colorEnd: palette.transformedCyan,
            alpha: 0.84, flowSpeed: 0.56, dashMode: 2.8,
          });
        }
      }


      if (sdlcOverlays.alerts) {
        for (const sig of (sdlcObs.alert_signals || []).slice(0, 32)) {
          const cid = stripCanonicalPrefix(sig.component_id || '');
          if (!cid || !compSet.has(cid)) continue;
          const p = posOf(cid);
          const isCrit = sig.severity === 'critical' || sig.severity === 'high' || sig.kind === 'crypto_weakness';
          const aCol = isCrit ? palette.sccColor : palette.sdpColor;
          const aPick = registerRendered({
            primitive_id: `mesh:${paneId}:sdlc_alert:${sig.id}`,
            primitive_kind: 'sdlc_alert',
            title: sig.title || 'Telemetry Alert',
            subtitle: `${sig.severity || 'info'} · ${sig.kind}`,
            subject_refs: [`component:${cid}`, `repo:${model.repository}`],
            revision_clock: { source_rev: model.headSha, governance_rev: null, source_clock: sig.observed_at || model.extractedAt, governance_clock: null },
            derivation: { formula_or_method: 'Calibrated volumetric alert corona overlay', parameters: { severity: sig.severity, kind: sig.kind }, is_computed_representation: false },
            epistemic_class: 'observed_unproven',
            coverage_and_limits: 'External observation · Does not establish Decapod proof.',
            summary_facts: [
              `Signal: ${sig.title}`,
              `Severity: ${sig.severity} · Kind: ${sig.kind}`,
              ...(sig.summary ? [sig.summary] : []),
              'External observation · Does not establish Decapod proof',
            ],
            representation: 'mesh',
            pane_id: paneId,
            metadata: { alert: sig, shortId: cid, componentId: cid },
          });
          pickWorldPos.set(aPick, [p[0], p[1] + 1.15, p[2]]);
          b.addGlowSprite([p[0], p[1] + 1.15, p[2]], 2.1, aCol, 1, 0.72, 0.25);
          b.addRingXZ(p[0], p[1] + 0.14, p[2], 1.12, 32, aCol, 0.84);
        }
      }


      if (sdlcOverlays.secrets) {
        for (const [cid, bucket] of sdlcByComp.entries()) {
          if (!compSet.has(cid) || (bucket.cbom.length === 0 && bucket.iac.length === 0)) continue;
          const p = posOf(cid);
          const hasWeak = bucket.cbom.some((s) => s.kind === 'crypto_weakness' || s.quantum_safe === false);
          const sCol = hasWeak ? palette.sccColor : palette.posture.verified_current;
          b.addRingXZ(p[0], p[1] + 0.44, p[2], 0.72, 24, sCol, 0.76);
        }
      }
    }




    if (!historicalDependencies && isHypothetical && cutEdges.length > 0) {
      const cf = slice.counterfactual || {};
      for (const ce of cutEdges) {
        const fromId = stripCanonicalPrefix(ce.from);
        const toId = stripCanonicalPrefix(ce.to);
        if (!compSet.has(fromId) || !compSet.has(toId)) continue;
        const pFrom = posOf(fromId);
        const pTo = posOf(toId);
        const bz = buildEdgeBezier(pFrom, pTo, 1.35, 0.22);

        const cutPickId = registerRendered({
          primitive_id: `mesh:${paneId}:${slice.id}:hypothetical_cut:${fromId}->${toId}`,
          primitive_kind: 'hypothetical_cut',
          title: `Hypothetical Sever: ${fromId} -/-> ${toId}`,
          subtitle: `HYPOTHETICAL · DOES NOT MUTATE REPO (${cf.evaluator || 'read_only'})`,
          subject_refs: [
            `repo:${model.repository}`,
            `rev:${model.headShort}`,
            `hypothetical_cut:${fromId}->${toId}`,
            `component:${fromId}`,
            `component:${toId}`,
          ],
          revision_clock: {
            source_rev: model.headSha,
            governance_rev: null,
            source_clock: model.extractedAt,
            governance_clock: null,
          },
          derivation: {
            formula_or_method: `Strictly subtractive counterfactual edge omission via ${cf.evaluator || 'local_graph_evaluator'}`,
            parameters: {
              delta_beta1: cf.delta_beta1 ?? 0,
              delta_scc_count: cf.delta_scc_count ?? 0,
              delta_sdp_count: cf.delta_sdp_count ?? 0,
            },
            is_computed_representation: true,
          },
          epistemic_class: 'hypothetical_structural_perturbation_copy',
          coverage_and_limits:
            'HYPOTHETICAL · DOES NOT MUTATE REPO. Evaluates static structural graph delta only; implies no runtime causality or governance approval.',
          summary_facts: [
            `Severed edge: ${fromId} -> ${toId} (mutates_repository=false)`,
            `Delta: dBeta1=${cf.delta_beta1 ?? 0}, dSCC=${cf.delta_scc_count ?? 0}, dSDP=${cf.delta_sdp_count ?? 0}`,
            `Affected modules: ${affectedSet.size} | Evaluator: ${cf.evaluator || 'read_only'}`,
          ],
          representation: 'mesh',
          pane_id: paneId,
          metadata: {
            sliceId: slice.id,
            from: fromId,
            to: toId,
            mutates_repository: false,
            counterfactual: cf,
          },
        });
        pickWorldPos.set(cutPickId, bz.mid);

        b.addBezierRibbon({
          p0: bz.p0,
          p1: bz.p1,
          p2: bz.p2,
          p3: bz.p3,
          segments: 26,
          width: 0.088,
          colorStart: palette.hypoViolet,
          colorEnd: palette.hypoAura,
          alpha: 0.94,
          flowSpeed: 0.5,
          dashMode: 2.0,
          highlight: hi.activeHypo ? 1.0 : 0.45,
          pickId: cutPickId,
        });
      }
    }


    const nextMeshPos = new Map();
    for (const cid of compIds) {
      const p = posOf(cid);
      if (p) nextMeshPos.set(cid, [p[0], p[1] + 0.4, p[2]]);
    }
    emitMorphMigrationTrails(b, nextMeshPos, model.repoKey, isReprSwitch, palette);


    uploadSlot(gpuBuffers.solid, b.solid);
    uploadSlot(gpuBuffers.shell, b.shell);
    uploadSlot(gpuBuffers.ribbon, b.ribbon);
    uploadSlot(gpuBuffers.lines, b.lines);
    uploadSlot(gpuBuffers.glow, b.glow);
    uploadSlot(gpuBuffers.pickShell, b.pickShell);
    uploadSlot(gpuBuffers.pickSolid, b.pickSolid);
    uploadSlot(gpuBuffers.pickRibbon, b.pickRibbon);
    inspectionSources = { solid: b.solid.view(), pickSolid: b.pickSolid.view() };
    syncInspectionPoses();
    if (inspectionDrag) setDisplayedInspectionPose(inspectionDrag.componentId, inspectionDrag.pose);
    pickDirty = true;
  }





  function stepSpring(val, vel, target, omega, dt) {
    if (val === target && vel === 0) return [val, 0];
    const f = 1 + 2 * dt * omega;
    const oo = omega * omega;
    const hoo = dt * oo;
    const hhoo = dt * hoo;
    const detInv = 1 / (f + hhoo);
    const detX = f * val + dt * vel + hhoo * target;
    const detV = vel + hoo * (target - val);
    return [detX * detInv, detV * detInv];
  }

  function updateCameraMatrices(dt) {
    const omega = 10.5;
    let moved = false;
    const prevY = cam.yaw;
    const prevP = cam.pitch;
    const prevD = cam.dist;

    [cam.yaw, cam.vYaw] = stepSpring(cam.yaw, cam.vYaw, cam.tYaw, omega, dt);
    [cam.pitch, cam.vPitch] = stepSpring(cam.pitch, cam.vPitch, cam.tPitch, omega, dt);
    [cam.dist, cam.vDist] = stepSpring(cam.dist, cam.vDist, cam.tDist, omega, dt);
    let rapidMove = false;
    for (let k = 0; k < 3; k++) {
      const prevT = cam.target[k];
      [cam.target[k], cam.vTarget[k]] = stepSpring(cam.target[k], cam.vTarget[k], cam.tTarget[k], omega, dt);
      const dT = Math.abs(cam.target[k] - prevT);
      if (dT > 1e-4) moved = true;
      if (dT > 0.015) rapidMove = true;
    }
    const dY = Math.abs(cam.yaw - prevY);
    const dP = Math.abs(cam.pitch - prevP);
    const dD = Math.abs(cam.dist - prevD);
    if (dY > 1e-4 || dP > 1e-4 || dD > 1e-4) {
      moved = true;
    }
    if (dY > 0.008 || dP > 0.008 || dD > 0.08) {
      rapidMove = true;
    }
    cameraSettling = rapidMove;

    const cp = Math.cos(cam.pitch);
    const sp = Math.sin(cam.pitch);
    const cy = Math.cos(cam.yaw);
    const sy = Math.sin(cam.yaw);

    cam.eye[0] = cam.target[0] + cam.dist * cp * sy;
    cam.eye[1] = cam.target[1] + cam.dist * sp;
    cam.eye[2] = cam.target[2] + cam.dist * cp * cy;

    const aspect = cssW / Math.max(1, cssH);
    const clip = computeAdaptiveClipPlanes(cam.dist, Math.max(24, (currentBounds?.radius || 12) * 2));
    const proj = mat4Perspective(cam.fov, aspect, clip.near, clip.far);
    const view = mat4LookAt(cam.eye, cam.target, [0, 1, 0]);
    cam.viewProj = mat4Mul(proj, view);
    if (moved) pickDirty = true;
  }

  function renderPickPass() {
    if (!gl || !glContextOk || !pickFbo || !gpuBuffers) return;
    gl.bindFramebuffer(gl.FRAMEBUFFER, pickFbo);
    gl.viewport(0, 0, pickW, pickH);
    gl.disable(gl.BLEND);
    gl.enable(gl.DEPTH_TEST);
    gl.depthMask(true);
    gl.disable(gl.CULL_FACE);
    gl.clearColor(0, 0, 0, 1);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);


    if (gpuBuffers.pickShell.count > 0) {
      gl.useProgram(programs.pickSolid.prog);
      gl.uniformMatrix4fv(programs.pickSolid.uViewProj, false, cam.viewProj);
      gl.bindVertexArray(gpuBuffers.pickShell.vao);
      gl.drawArrays(gl.TRIANGLES, 0, gpuBuffers.pickShell.count);
      gl.clear(gl.DEPTH_BUFFER_BIT);
    }


    if (gpuBuffers.pickSolid.count > 0) {
      gl.useProgram(programs.pickSolid.prog);
      gl.uniformMatrix4fv(programs.pickSolid.uViewProj, false, cam.viewProj);
      gl.bindVertexArray(gpuBuffers.pickSolid.vao);
      gl.drawArrays(gl.TRIANGLES, 0, gpuBuffers.pickSolid.count);
    }


    if (gpuBuffers.pickRibbon.count > 0) {
      gl.useProgram(programs.pickRibbon.prog);
      gl.uniformMatrix4fv(programs.pickRibbon.uViewProj, false, cam.viewProj);
      gl.uniform3fv(programs.pickRibbon.uEyePos, cam.eye);
      gl.uniform1f(programs.pickRibbon.uWidthMul, 1.55);
      gl.bindVertexArray(gpuBuffers.pickRibbon.vao);
      gl.drawArrays(gl.TRIANGLES, 0, gpuBuffers.pickRibbon.count);
    }

    gl.bindVertexArray(null);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    pickDirty = false;
  }

  function readPickIdAtCss(xCss, yCss) {
    if (!gl || !glContextOk || !pickFbo || cssW <= 0 || cssH <= 0) return 0;
    if (pickDirty) renderPickPass();

    const px = clamp(Math.floor((xCss / cssW) * pickW), 0, pickW - 1);
    const py = clamp(Math.floor((1 - yCss / cssH) * pickH), 0, pickH - 1);


    const x0 = Math.max(0, px - 1);
    const y0 = Math.max(0, py - 1);
    const x1 = Math.min(pickW - 1, px + 1);
    const y1 = Math.min(pickH - 1, py + 1);
    const rw = x1 - x0 + 1;
    const rh = y1 - y0 + 1;
    const buf = rw * rh * 4 <= pickPixelBuf.length ? pickPixelBuf : new Uint8Array(rw * rh * 4);

    gl.bindFramebuffer(gl.FRAMEBUFFER, pickFbo);
    gl.readPixels(x0, y0, rw, rh, gl.RGBA, gl.UNSIGNED_BYTE, buf);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);

    const decode = (ix, iy) => {
      const o = ((iy - y0) * rw + (ix - x0)) * 4;
      return buf[o] | (buf[o + 1] << 8) | (buf[o + 2] << 16);
    };

    const centerId = decode(px, py);
    if (centerId > 0) return centerId;

    const offsets = [
      [1, 0], [-1, 0], [0, 1], [0, -1],
      [1, 1], [-1, 1], [1, -1], [-1, -1],
    ];
    for (const [ox, oy] of offsets) {
      const nx = px + ox;
      const ny = py + oy;
      if (nx >= x0 && nx <= x1 && ny >= y0 && ny <= y1) {
        const id = decode(nx, ny);
        if (id > 0) return id;
      }
    }
    return 0;
  }

  function renderWebGL(timeSec, dt = 0.016) {
    if (!gl || !glContextOk || !programs || !gpuBuffers) return;
    const palette = THEMES[currentTheme];
    const isLight = currentTheme === 'light' ? 1.0 : 0.0;
    const fogNear = Math.max(14, cam.dist * 1.12);
    const fogFar = Math.max(48, cam.dist * 2.95);

    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    gl.viewport(0, 0, glCanvas.width, glCanvas.height);


    const lensTint = currentMode === 'galaxy_constellation' ? [0.16, 0.36, 0.62]
      : currentMode === 'metrics_plane' ? [0.12, 0.44, 0.42]
      : currentMode === 'matrix_plane' ? [0.16, 0.28, 0.56]
      : currentMode === 'spacetime_strata' ? [0.14, 0.40, 0.54]
      : currentMode === 'custody_plane' ? [0.42, 0.34, 0.18]
      : [0.10, 0.32, 0.46];
    const galaxyBoost = currentMode === 'galaxy_constellation' ? 1.0 : 0.0;
    const rawMorphT = clamp((timeSec - morphStartSec) / morphDurationSec, 0, 1);
    const morphProgress = 1 - Math.pow(1 - rawMorphT, 3);

    gl.disable(gl.DEPTH_TEST);
    gl.depthMask(false);
    gl.disable(gl.BLEND);
    gl.useProgram(programs.bg.prog);
    gl.uniform3fv(programs.bg.uBgCenter, palette.bgCenter);
    gl.uniform3fv(programs.bg.uBgEdge, palette.bgEdge);
    gl.uniform3fv(programs.bg.uBgZenith, palette.bgZenith);
    if (programs.bg.uBgCamAngles) gl.uniform2f(programs.bg.uBgCamAngles, cam.yaw, cam.pitch);
    if (programs.bg.uBgTime) gl.uniform1f(programs.bg.uBgTime, timeSec || 0);
    if (programs.bg.uBgDarkMode) gl.uniform1f(programs.bg.uBgDarkMode, currentTheme === 'light' ? 0.0 : 1.0);
    if (programs.bg.uBgLensTint) gl.uniform3fv(programs.bg.uBgLensTint, lensTint);
    if (programs.bg.uBgGalaxyBoost) gl.uniform1f(programs.bg.uBgGalaxyBoost, galaxyBoost);
    gl.bindVertexArray(gpuBuffers.bgVao);
    gl.drawArrays(gl.TRIANGLES, 0, 3);



    gl.depthMask(true);
    gl.clear(gl.DEPTH_BUFFER_BIT);
    gl.enable(gl.DEPTH_TEST);


    if (gpuBuffers.solid.count > 0) {
      gl.disable(gl.BLEND);
      gl.depthMask(true);
      gl.disable(gl.CULL_FACE);
      gl.useProgram(programs.solid.prog);
      gl.uniformMatrix4fv(programs.solid.uViewProj, false, cam.viewProj);
      gl.uniform3fv(programs.solid.uEyePos, cam.eye);
      gl.uniform3fv(programs.solid.uFogColor, palette.fogColor);
      gl.uniform2f(programs.solid.uFogRange, fogNear, fogFar);
      gl.uniform1f(programs.solid.uIsLight, isLight);
      gl.uniform1f(programs.solid.uTime, timeSec);
      gl.bindVertexArray(gpuBuffers.solid.vao);
      gl.drawArrays(gl.TRIANGLES, 0, gpuBuffers.solid.count);
    }


    if (gpuBuffers.lines.count > 0) {
      gl.enable(gl.BLEND);
      gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);
      gl.depthMask(false);
      gl.useProgram(programs.line.prog);
      gl.uniformMatrix4fv(programs.line.uViewProj, false, cam.viewProj);
      gl.uniform3fv(programs.line.uEyePos, cam.eye);
      gl.uniform3fv(programs.line.uFogColor, palette.fogColor);
      gl.uniform2f(programs.line.uFogRange, fogNear, fogFar);
      gl.bindVertexArray(gpuBuffers.lines.vao);
      gl.drawArrays(gl.LINES, 0, gpuBuffers.lines.count);
    }


    if (gpuBuffers.ribbon.count > 0) {
      gl.enable(gl.BLEND);
      gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);
      gl.depthMask(false);
      gl.disable(gl.CULL_FACE);
      gl.useProgram(programs.ribbon.prog);
      gl.uniformMatrix4fv(programs.ribbon.uViewProj, false, cam.viewProj);
      gl.uniform3fv(programs.ribbon.uEyePos, cam.eye);
      gl.uniform3fv(programs.ribbon.uFogColor, palette.fogColor);
      gl.uniform2f(programs.ribbon.uFogRange, fogNear, fogFar);
      gl.uniform1f(programs.ribbon.uTime, timeSec);
      gl.uniform1f(programs.ribbon.uIsLight, isLight);
      if (programs.ribbon.uMorphProgress) gl.uniform1f(programs.ribbon.uMorphProgress, morphProgress);
      gl.bindVertexArray(gpuBuffers.ribbon.vao);
      gl.drawArrays(gl.TRIANGLES, 0, gpuBuffers.ribbon.count);
    }


    if (gpuBuffers.glow && gpuBuffers.glow.count > 0 && programs.glow) {
      let fx = cam.target[0] - cam.eye[0];
      let fy = cam.target[1] - cam.eye[1];
      let fz = cam.target[2] - cam.eye[2];
      const fl = Math.hypot(fx, fy, fz) || 1;
      fx /= fl; fy /= fl; fz /= fl;

      let rx = -fz, ry = 0, rz = fx;
      let rl = Math.hypot(rx, ry, rz);
      if (rl < 1e-4) { rx = 1; ry = 0; rz = 0; } else { rx /= rl; rz /= rl; }

      const ux = ry * fz - rz * fy;
      const uy = rz * fx - rx * fz;
      const uz = rx * fy - ry * fx;

      gl.enable(gl.BLEND);
      gl.blendFunc(gl.SRC_ALPHA, isLight > 0.5 ? gl.ONE_MINUS_SRC_ALPHA : (gl.ONE || 1));
      gl.depthMask(false);
      gl.disable(gl.CULL_FACE);
      gl.useProgram(programs.glow.prog);
      gl.uniformMatrix4fv(programs.glow.uViewProj, false, cam.viewProj);
      gl.uniform3fv(programs.glow.uEyePos, cam.eye);
      gl.uniform3f(programs.glow.uCamRight, rx, ry, rz);
      gl.uniform3f(programs.glow.uCamUp, ux, uy, uz);
      gl.uniform1f(programs.glow.uTime, timeSec || 0);
      gl.uniform1f(programs.glow.uIsLight, isLight);
      gl.uniform2f(programs.glow.uFogRange, fogNear, fogFar);
      gl.bindVertexArray(gpuBuffers.glow.vao);
      gl.drawArrays(gl.TRIANGLES, 0, gpuBuffers.glow.count);
    }


    if (gpuBuffers.shell.count > 0) {
      gl.enable(gl.BLEND);
      gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);
      gl.depthMask(false);
      gl.enable(gl.CULL_FACE);
      gl.useProgram(programs.shell.prog);
      gl.uniformMatrix4fv(programs.shell.uViewProj, false, cam.viewProj);
      gl.uniform3fv(programs.shell.uEyePos, cam.eye);
      gl.uniform3fv(programs.shell.uFogColor, palette.fogColor);
      gl.uniform2f(programs.shell.uFogRange, fogNear, fogFar);
      gl.uniform1f(programs.shell.uIsLight, isLight);
      gl.uniform1f(programs.shell.uTime, timeSec);
      gl.bindVertexArray(gpuBuffers.shell.vao);

      if (shellSlices.length > 0) {
        const reduceMotion = Boolean(window.matchMedia?.('(prefers-reduced-motion: reduce)').matches);
        const veilEase = reduceMotion ? 1.0 : (1 - Math.exp(-13 * Math.max(0.001, dt)));
        const ex = cam.eye[0];
        const ey = cam.eye[1];
        const ez = cam.eye[2];
        const ordered = shellSlices.slice().sort((a, b) => {
          const da = (a.centroid[0] - ex) ** 2 + (a.centroid[1] - ey) ** 2 + (a.centroid[2] - ez) ** 2;
          const db = (b.centroid[0] - ex) ** 2 + (b.centroid[1] - ey) ** 2 + (b.centroid[2] - ez) ** 2;
          return db - da;
        });
        for (const sl of ordered) {

          const distEye = Math.hypot(sl.centroid[0] - ex, sl.centroid[1] - ey, sl.centroid[2] - ez);
          const distTgt = Math.hypot(sl.centroid[0] - cam.target[0], sl.centroid[1] - cam.target[1], sl.centroid[2] - cam.target[2]);
          const rad = sl.radius || 3.2;
          const proximityClear = currentMode === 'galaxy_constellation'
            ? clamp(1.0 - (distEye - rad * 1.1) / Math.max(1.5, rad * 1.6), 0, 0.88)
            : clamp(1.0 - (Math.min(distEye, distTgt + cam.dist * 0.45) - rad * 1.1) / Math.max(1.5, rad * 1.9), 0, 0.92);
          const effectiveTarget = Math.max(sl.targetVeil, proximityClear);
          sl.currentVeil += (effectiveTarget - sl.currentVeil) * veilEase;
          if (Math.abs(effectiveTarget - sl.currentVeil) < 0.003) sl.currentVeil = effectiveTarget;
          shellVeilByComm.set(sl.commId, sl.currentVeil);
          if (programs.shell.uVeilClear) gl.uniform1f(programs.shell.uVeilClear, sl.currentVeil);
          gl.cullFace(gl.FRONT);
          gl.drawArrays(gl.TRIANGLES, sl.startVert, sl.vertCount);
          gl.cullFace(gl.BACK);
          gl.drawArrays(gl.TRIANGLES, sl.startVert, sl.vertCount);
        }
      } else {
        if (programs.shell.uVeilClear) gl.uniform1f(programs.shell.uVeilClear, 0.0);
        gl.cullFace(gl.FRONT);
        gl.drawArrays(gl.TRIANGLES, 0, gpuBuffers.shell.count);
        gl.cullFace(gl.BACK);
        gl.drawArrays(gl.TRIANGLES, 0, gpuBuffers.shell.count);
      }
    }

    gl.depthMask(true);
    gl.disable(gl.CULL_FACE);
    gl.bindVertexArray(null);
  }





  function drawRoundedRect(ctx, x, y, w, h, r) {
    const rad = Math.min(r, w * 0.5, h * 0.5);
    ctx.beginPath();
    ctx.moveTo(x + rad, y);
    ctx.arcTo(x + w, y, x + w, y + h, rad);
    ctx.arcTo(x + w, y + h, x, y + h, rad);
    ctx.arcTo(x, y + h, x, y, rad);
    ctx.arcTo(x, y, x + w, y, rad);
    ctx.closePath();
  }

  function boxesOverlap(a, b, pad = 6) {
    return !(
      a.x + a.w + pad <= b.x ||
      b.x + b.w + pad <= a.x ||
      a.y + a.h + pad <= b.y ||
      b.y + b.h + pad <= a.y
    );
  }

  function renderGalaxyHud(palette, timeSec) {
    if (!galaxyLayout) return;
    if (galaxyLayout.stars.length === 0) {
      const isFiltered = Boolean(store.isConstellationFiltered?.());
      const msg = isFiltered
        ? 'No repositories match current filter · Clear Isolate to view all'
        : 'No repositories connected yet';
      hudCtx.font = '600 12px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
      const tw = hudCtx.measureText(msg).width;
      const bw = tw + 28;
      const bh = 32;
      drawRoundedRect(hudCtx, (cssW - bw) * 0.5, (cssH - bh) * 0.5, bw, bh, 9);
      hudCtx.fillStyle = palette.hudPillBg;
      hudCtx.fill();
      hudCtx.strokeStyle = palette.hudPillBorder;
      hudCtx.lineWidth = 1;
      hudCtx.stroke();
      hudCtx.fillStyle = palette.hudTextSecondary;
      hudCtx.textAlign = 'center';
      hudCtx.textBaseline = 'middle';
      hudCtx.fillText(msg, cssW * 0.5, cssH * 0.5);
      return;
    }
    const vf = store.getViewFilters?.('galaxy') || DEFAULT_VIEW_FILTERS.galaxy;
    const isSinglePane = store.panes.length <= 1;
    const placedBoxes = [];

    placedBoxes.push({ x: 8, y: 8, w: Math.min(440, cssW * 0.52), h: isSinglePane ? 58 : 24 });
    if (isSinglePane) {
      placedBoxes.push({ x: Math.max(8, cssW - 440), y: 8, w: Math.min(432, cssW * 0.48), h: 52 });
      placedBoxes.push({ x: Math.max(8, (cssW - 540) * 0.5), y: Math.max(8, cssH - 116), w: Math.min(540, cssW - 16), h: 112 });
      placedBoxes.push({ x: Math.max(8, cssW - 280), y: Math.max(8, cssH - 64), w: 272, h: 56 });
    }

    const hoveredStar = galaxyHoverPickId > 0 ? galaxyStarByPickId.get(galaxyHoverPickId) || null : null;
    const hoveredOrg = galaxyHoverPickId > 0 ? galaxyOrgByPickId.get(galaxyHoverPickId) || null : null;
    const livePulses = store.constellation?.livePulses || null;


    if (vf.showLivePulses) {
      for (const star of galaxyLayout.stars) {
        if (vf.onlyLive && !star.recentlyUpdated && !star.isActive) continue;
        if (!star.recentlyUpdated && !(livePulses && livePulses.has(star.repoKey))) continue;
        const p = projectPoint(star.pos, cam.viewProj, cssW, cssH);
        if (!p.visible || p.x < 10 || p.x > cssW - 10 || p.y < 10 || p.y > cssH - 10) continue;
        const phase = galaxyPulsePhase(timeSec,star.repoKey);
        const ringR = 5 + phase * 16;
        const alpha = (1.0 - phase) * 0.65;
        hudCtx.save();
        hudCtx.beginPath();
        hudCtx.arc(p.x, p.y, ringR, 0, Math.PI * 2);
        hudCtx.strokeStyle = palette.hudJade;
        hudCtx.globalAlpha = alpha;
        hudCtx.lineWidth = 1.4;
        hudCtx.stroke();
        hudCtx.restore();
      }
    }


    hudHitBoxes = [];
    const galaxyLabelMode = normalizeLabelMode(vf.labelMode, vf.showLabels === false ? 'hidden' : 'full');
    const isGalaxyCompact = galaxyLabelMode === 'compact';
    const candidates = [];
    if (galaxyLabelMode !== 'hidden') {
      for (const gal of galaxyLayout.galaxies) {
        const isFocusedOrg = hoveredOrg?.id === gal.id || hoveredStar?.galaxyId === gal.id;
        if (galaxyLabelMode === 'hover' && !isFocusedOrg) continue;
        const p = projectPoint([gal.center[0], gal.center[1] + Math.max(1.2, gal.radius * 0.28), gal.center[2]], cam.viewProj, cssW, cssH);
        if (!p.visible || p.x < 16 || p.x > cssW - 16 || p.y < 44 || p.y > cssH - 28) continue;
        const distToEye = Math.hypot(gal.center[0] - cam.eye[0], gal.center[1] - cam.eye[1], gal.center[2] - cam.eye[2]);
        const tint = palette.formations[gal.colorIndex % palette.formations.length];
        const tags = [];
        if (!isGalaxyCompact && gal.activeCount > 0) tags.push({ text: `${gal.activeCount} Live`, color: palette.hudJade });
        candidates.push({
          kind: 'galaxy',
          pickId: gal.pickId || 0,
          gal,
          sx: p.x,
          sy: p.y,
          ndcZ: p.z,
          title: isGalaxyCompact ? gal.label.toUpperCase() : `${gal.label.toUpperCase()} · ${gal.repoCount}`,
          subtitle: isGalaxyCompact ? '' : (gal.totalOpenTasks > 0 ? `${gal.totalOpenTasks} open tasks` : ''),
          dotColor: rgbToCss(tint),
          tags,
          priority: (isFocusedOrg ? 1200 : 500) + gal.repoCount * 4 + gal.activeCount * 40 - distToEye * 1.2,
          isActive: isFocusedOrg,
          isMuted: false,
        });
      }


      const showStarsByProximity = galaxyLabelMode === 'hover' || galaxyLayout.galaxies.length <= 2 || cam.dist < Math.max(36, galaxyLayout.bounds.radius * 1.35);
      if (showStarsByProximity) {
        const starScored = [];
        for (const star of galaxyLayout.stars) {
          if (vf.onlyLive && !star.recentlyUpdated && !star.isActive) continue;
          const isHoveredStar = hoveredStar?.repoKey === star.repoKey;
          if (galaxyLabelMode === 'hover' && !isHoveredStar && !star.isActive) continue;
          const dTarget = Math.hypot(
            star.pos[0] - cam.target[0],
            star.pos[1] - cam.target[1],
            star.pos[2] - cam.target[2],
          );
          const isHot = star.isActive || star.recentlyUpdated || isHoveredStar;
          if (!isHot && dTarget > Math.max(14, star.galaxyRadius * 1.65)) continue;
          const p = projectPoint([star.pos[0], star.pos[1] + star.radius * 1.35, star.pos[2]], cam.viewProj, cssW, cssH);
          if (!p.visible || p.x < 16 || p.x > cssW - 16 || p.y < 44 || p.y > cssH - 28) continue;
          starScored.push({ star, p, dTarget, isHot });
        }
        starScored.sort((a, b) => (b.isHot ? 1 : 0) - (a.isHot ? 1 : 0) || a.dTarget - b.dTarget);
        for (const entry of starScored.slice(0, isGalaxyCompact ? 40 : 28)) {
          const { star, p } = entry;
          const tint = star.recentlyUpdated
            ? palette.bornJade
            : palette.formations[star.colorIndex % palette.formations.length];
          const subParts = [];
          if (!isGalaxyCompact) {
            if (star.moduleCount) subParts.push(`${star.moduleCount}m`);
            if (star.headShort) subParts.push(star.headShort);
            const age = formatRelativeAge(star.updatedAt);
            if (age) subParts.push(age);
          }
          const tags = [];
          if (!isGalaxyCompact) {
            if (star.recentlyUpdated) tags.push({ text: 'Live', color: palette.hudJade });
            else if (star.isActive) tags.push({ text: 'Open', color: palette.hudCyan });
          }
          candidates.push({
            kind: 'star',
            pickId: star.pickId || 0,
            star,
            sx: p.x,
            sy: p.y,
            ndcZ: p.z,
            title: star.shortName,
            subtitle: subParts.join(' · '),
            dotColor: rgbToCss(tint),
            tags,
            priority: (hoveredStar?.repoKey === star.repoKey ? 1500 : 0) + (star.isActive ? 900 : 0) + (star.recentlyUpdated ? 420 : 120) - entry.dTarget * 6,
            isActive: hoveredStar?.repoKey === star.repoKey || star.isActive,
            isMuted: false,
          });
        }
      }
    }

    candidates.sort((a, b) => b.priority - a.priority || a.ndcZ - b.ndcZ);
    const fontTitle = isGalaxyCompact
      ? '600 10px "Inter", -apple-system, BlinkMacSystemFont, sans-serif'
      : '600 10.5px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
    const fontMono = '500 9.5px "JetBrains Mono", "SF Mono", ui-monospace, monospace';
    const maxConstellationLabels = isGalaxyCompact ? 34 : 22;

    const clusterScreenCenter = projectPoint(galaxyLayout.bounds?.center || [0, 0, 0], cam.viewProj, cssW, cssH);
    const centerSx = clusterScreenCenter.visible ? clusterScreenCenter.x : cssW * 0.5;
    const centerSy = clusterScreenCenter.visible ? clusterScreenCenter.y : cssH * 0.5;

    for (const item of candidates) {
      if (visibleLabelsCount >= maxConstellationLabels) break;
      hudCtx.font = fontTitle;
      const titleW = hudCtx.measureText(item.title).width;
      hudCtx.font = fontMono;
      const subW = item.subtitle ? hudCtx.measureText(item.subtitle).width : 0;
      let tagsW = 0;
      for (const tg of item.tags || []) tagsW += hudCtx.measureText(tg.text).width + 14;

      const padX = 10;
      const dotSpace = 12;
      const topRowW = dotSpace + titleW + (tagsW > 0 ? 6 + tagsW : 0) + 4;
      const boxW = Math.min(272, Math.max(topRowW, subW + dotSpace + 4) + padX * 2);
      const boxH = item.subtitle ? 35 : 23;

      const dxCenter = item.sx - centerSx;
      const dyCenter = item.sy - centerSy;
      const radialLen = Math.hypot(dxCenter, dyCenter);
      const rx = radialLen > 8 ? dxCenter / radialLen : 0;
      const ry = radialLen > 8 ? dyCenter / radialLen : -1;
      const radX = Math.round(rx * (boxW * 0.32 + 22));
      const radY = Math.round(ry * 26) - (item.kind === 'galaxy' ? 24 : 18);
      const offsets = item.kind === 'galaxy'
        ? [
            [0, -28],
            [0, -46],
            [radX, Math.min(-24, radY)],
            [-radX, Math.min(-24, radY)],
            [44, -28],
            [-44, -28],
            [0, 26],
            [56, 18],
            [-56, 18],
          ]
        : [
            [radX, radY],
            [radX * 1.45, radY - 12],
            [0, -30],
            [0, 28],
            [Math.round(boxW * 0.45 + 16), -12],
            [-Math.round(boxW * 0.45 + 16), -12],
            [Math.round(boxW * 0.42 + 14), 24],
            [-Math.round(boxW * 0.42 + 14), 24],
            [0, -50],
            [0, 48],
          ];
      let chosen = null;
      const bottomSafe = cssW <= 680 ? 124 : 112;
      for (const [ox, oy] of offsets) {
        const bx = clamp(item.sx - boxW * 0.5 + ox, 10, cssW - boxW - 10);
        const by = clamp(item.sy - boxH * 0.5 + oy, 64, Math.max(68, cssH - boxH - bottomSafe));
        const cand = { x: bx, y: by, w: boxW, h: boxH };
        if (!placedBoxes.some((ex) => boxesOverlap(cand, ex, 9))) {
          chosen = cand;
          break;
        }
      }
      if (!chosen) continue;
      placedBoxes.push(chosen);
      visibleLabelsCount++;

      const stemX = clamp(item.sx, chosen.x + 10, chosen.x + chosen.w - 10);
      const stemY = chosen.y + chosen.h < item.sy ? chosen.y + chosen.h : chosen.y;
      hudCtx.save();
      hudCtx.beginPath();
      hudCtx.moveTo(item.sx, item.sy);
      hudCtx.lineTo(stemX, stemY);
      hudCtx.strokeStyle = item.isActive ? palette.hudPillBorderActive : palette.hudStem;
      hudCtx.lineWidth = item.isActive ? 1.2 : 0.9;
      hudCtx.stroke();

      drawRoundedRect(hudCtx, chosen.x, chosen.y, chosen.w, chosen.h, item.kind === 'galaxy' ? 8 : 6);
      hudCtx.fillStyle = item.isActive ? palette.hudPillBgHover : palette.hudPillBg;
      hudCtx.fill();
      hudCtx.strokeStyle = item.isActive ? palette.hudPillBorderActive : palette.hudPillBorder;
      hudCtx.lineWidth = item.isActive ? 1.2 : 0.85;
      hudCtx.stroke();

      const cyTop = chosen.y + (item.subtitle ? 12 : chosen.h * 0.5);
      hudCtx.beginPath();
      hudCtx.arc(chosen.x + padX + 3, cyTop, item.kind === 'galaxy' ? 3.4 : 2.6, 0, Math.PI * 2);
      hudCtx.fillStyle = item.dotColor;
      hudCtx.fill();

      hudCtx.font = fontTitle;
      hudCtx.fillStyle = palette.hudTextPrimary;
      hudCtx.textAlign = 'left';
      hudCtx.textBaseline = 'middle';
      const maxTitleW = chosen.w - padX * 2 - dotSpace - (tagsW > 0 ? tagsW + 6 : 0) + 1;
      let displayTitle = item.title;
      while (displayTitle.length > 6 && hudCtx.measureText(displayTitle).width > maxTitleW) {
        displayTitle = displayTitle.slice(0, -2) + '…';
      }
      hudCtx.fillText(displayTitle, chosen.x + padX + dotSpace, cyTop);

      let tx = chosen.x + chosen.w - padX;
      const tagRects = [];
      hudCtx.font = fontMono;
      for (let k = (item.tags || []).length - 1; k >= 0; k--) {
        const tg = item.tags[k];
        const tw = hudCtx.measureText(tg.text).width + 8;
        tx -= tw;
        const tRect = { x: tx, y: cyTop - 7, w: tw, h: 14, text: tg.text, color: tg.color };
        tagRects.push(tRect);
        drawRoundedRect(hudCtx, tRect.x, tRect.y, tRect.w, tRect.h, 4);
        hudCtx.fillStyle = tg.color;
        hudCtx.globalAlpha = 0.16;
        hudCtx.fill();
        hudCtx.globalAlpha = 1.0;
        hudCtx.strokeStyle = tg.color;
        hudCtx.lineWidth = 0.8;
        hudCtx.stroke();
        hudCtx.fillStyle = tg.color;
        hudCtx.textAlign = 'center';
        hudCtx.fillText(tg.text, tRect.x + tw * 0.5, cyTop + 0.5);
        tx -= 4;
      }
      hudHitBoxes.push({
        x: chosen.x,
        y: chosen.y,
        w: chosen.w,
        h: chosen.h,
        pickId: item.pickId || 0,
        kind: item.kind,
        star: item.star || null,
        gal: item.gal || null,
        tags: tagRects,
      });

      if (item.subtitle) {
        hudCtx.font = fontMono;
        hudCtx.fillStyle = palette.hudTextSecondary;
        hudCtx.textAlign = 'left';
        hudCtx.textBaseline = 'middle';
        hudCtx.fillText(item.subtitle, chosen.x + padX + dotSpace, chosen.y + 25.5, chosen.w - padX * 2 - dotSpace);
      }
      hudCtx.restore();
    }
    drawHudTagTooltip(palette);


    if (pointerInside && (hoveredStar || hoveredOrg)) {
      const kindLabel = hoveredStar ? `${hoveredStar.orgLabel.toUpperCase()} · REPOSITORY` : 'ORGANIZATION GALAXY';
      const title = hoveredStar ? hoveredStar.repository : hoveredOrg.label;
      const lines = hoveredStar
        ? [
            [
              hoveredStar.headShort ? `HEAD ${hoveredStar.headShort}` : hoveredStar.branch,
              hoveredStar.moduleCount ? `${hoveredStar.moduleCount} modules` : (hoveredStar.hasProjection ? 'projected' : 'awaiting projection'),
              formatRelativeAge(hoveredStar.updatedAt) ? `updated ${formatRelativeAge(hoveredStar.updatedAt)}` : '',
            ].filter(Boolean).join(' · '),
            [
              Number.isFinite(hoveredStar.tasksOpen) ? `${hoveredStar.tasksOpen} open` : '',
              Number.isFinite(hoveredStar.tasksDone) ? `${hoveredStar.tasksDone} done` : '',
              hoveredStar.recentlyUpdated ? 'live Decapod update' : '',
            ].filter(Boolean).join(' · '),
          ].filter(Boolean)
        : [
            `${hoveredOrg.repoCount} repositories · ${hoveredOrg.activeCount} recently active`,
            hoveredOrg.totalOpenTasks || hoveredOrg.totalDoneTasks
              ? `${hoveredOrg.totalOpenTasks} open · ${hoveredOrg.totalDoneTasks} done tasks`
              : 'All accessible repositories in this organization',
          ];
      const hint = hoveredStar
        ? 'Click to open · Shift+click to isolate'
        : 'Click to focus · Shift+click to isolate org';

      hudCtx.font = '600 11.5px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
      const titleW = hudCtx.measureText(title).width;
      hudCtx.font = '500 10px "JetBrains Mono", "SF Mono", ui-monospace, monospace';
      let maxW = Math.max(titleW, hudCtx.measureText(hint).width);
      for (const ln of lines) maxW = Math.max(maxW, hudCtx.measureText(ln).width);

      const cw = Math.min(350, Math.max(210, maxW + 24));
      const ch = 46 + lines.length * 15 + 16;
      const cx = clamp(pointerCssX + 16, 12, cssW - cw - 12);
      const cy = clamp(pointerCssY - 14, 62, cssH - ch - 14);

      drawRoundedRect(hudCtx, cx, cy, cw, ch, 8);
      hudCtx.fillStyle = palette.hudCalloutBg;
      hudCtx.fill();
      hudCtx.strokeStyle = palette.hudCalloutBorder;
      hudCtx.lineWidth = 1.1;
      hudCtx.stroke();

      hudCtx.font = '600 9px "JetBrains Mono", "SF Mono", ui-monospace, monospace';
      hudCtx.fillStyle = hoveredStar?.recentlyUpdated ? palette.hudJade : palette.hudCyan;
      hudCtx.textAlign = 'left';
      hudCtx.textBaseline = 'top';
      hudCtx.fillText(kindLabel, cx + 12, cy + 9, cw - 24);

      hudCtx.font = '600 11.5px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
      hudCtx.fillStyle = palette.hudTextPrimary;
      hudCtx.fillText(title, cx + 12, cy + 23, cw - 24);

      hudCtx.font = '500 9.8px "JetBrains Mono", "SF Mono", ui-monospace, monospace';
      hudCtx.fillStyle = palette.hudTextSecondary;
      let ly = cy + 42;
      for (const ln of lines) {
        hudCtx.fillText(ln, cx + 12, ly, cw - 24);
        ly += 15;
      }

      hudCtx.font = '500 9px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
      hudCtx.fillStyle = palette.hudTextMuted;
      hudCtx.fillText(hint, cx + 12, ly + 2, cw - 24);
    }
  }

  function renderHud(timeSec = 0) {
    if (!hudCtx) return;
    hudCtx.save();
    hudCtx.setTransform(dpr, 0, 0, dpr, 0, 0);
    hudCtx.clearRect(0, 0, cssW, cssH);

    const palette = THEMES[currentTheme];
    const { model, slice, epochDetail, historicalDependencies, isMacroMode, isHypothetical } = sceneCtx;

    visibleLabelsCount = 0;
    labelOverlapCount = 0;

    if (currentMode === 'galaxy_constellation') {
      renderGalaxyHud(palette, timeSec);
      hudCtx.restore();
      return;
    }

    if (!model || !slice) {
      hudCtx.restore();
      return;
    }


    if (slice.componentIds.length === 0) {
      const msg = `${slice.name} · 0 Components`;
      hudCtx.font = '600 12px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
      const tw = hudCtx.measureText(msg).width;
      const bw = tw + 28;
      const bh = 30;
      const bx = (cssW - bw) * 0.5;
      const by = (cssH - bh) * 0.5;
      drawRoundedRect(hudCtx, bx, by, bw, bh, 8);
      hudCtx.fillStyle = palette.hudPillBg;
      hudCtx.fill();
      hudCtx.strokeStyle = palette.hudPillBorder;
      hudCtx.lineWidth = 1;
      hudCtx.stroke();
      hudCtx.fillStyle = palette.hudTextSecondary;
      hudCtx.textAlign = 'center';
      hudCtx.textBaseline = 'middle';
      hudCtx.fillText(msg, cssW * 0.5, cssH * 0.5);
      hudCtx.restore();
      return;
    }


    hudCtx.save();
    hudCtx.setLineDash([3, 5]);
    hudCtx.lineWidth = 1.25;
    hudCtx.strokeStyle = rgbToCss(palette.highlightGlow);
    for (const { origin, position } of appliedInspectionPoses.values()) {
      const from = projectPoint(origin, cam.viewProj, cssW, cssH);
      const to = projectPoint(position, cam.viewProj, cssW, cssH);
      if (!from.visible || !to.visible) continue;
      hudCtx.beginPath();
      hudCtx.moveTo(from.x, from.y);
      hudCtx.lineTo(to.x, to.y);
      hudCtx.stroke();
    }
    hudCtx.restore();

    const activeReprKey = sceneCtx.pane?.representation || 'mesh';
    const activeVf = store.getViewFilters?.(activeReprKey) || DEFAULT_VIEW_FILTERS[activeReprKey] || DEFAULT_VIEW_FILTERS.mesh;
    const labelMode = normalizeLabelMode(activeVf.labelMode, activeVf.showLabels === false ? 'hidden' : 'full');
    const isCompactLabels = labelMode === 'compact';

    const closeDetailZoom = cam.dist <= 10.5;
    const macroRevealComponents = isMacroMode && cam.dist <= 14.5 && macroComponentAnchors.length > 0;
    const rawAnchors = labelMode === 'hidden'
      ? []
      : (macroRevealComponents
        ? [
            ...macroComponentAnchors.map((item) => {
              const dTgt = Math.hypot(
                item.worldPos[0] - cam.target[0],
                item.worldPos[1] - cam.target[1],
                item.worldPos[2] - cam.target[2],
              );
              return { ...item, priority: item.priority + Math.max(0, 650 - dTgt * 48) };
            }),
            ...labelAnchors.map((item) => ({ ...item, priority: item.priority - 180 })),
          ]
        : labelAnchors);
    const activeAnchors = labelMode === 'hover'
      ? rawAnchors.filter((item) => Boolean(item.isActive || (localHoverPickId > 0 && item.pickId === localHoverPickId)))
      : rawAnchors;

    const projected = [];
    for (const item of activeAnchors) {
      const current = item.pickId && pickWorldPos.get(item.pickId);
      const original = current && store.registry.resolve(item.pickId)?.metadata?.componentId;
      const pose = original ? appliedInspectionPoses.get(original) : null;
      const worldPos = pose
        ? item.worldPos.map((value, axis) => value + pose.position[axis] - pose.origin[axis])
        : item.worldPos;
      const p = projectPoint(worldPos, cam.viewProj, cssW, cssH);
      if (!p.visible) continue;
      if (p.x < 16 || p.x > cssW - 16 || p.y < 38 || p.y > cssH - 20) continue;
      projected.push({ ...item, sx: p.x, sy: p.y, ndcZ: p.z });
    }
    projected.sort((a, b) => b.priority - a.priority || a.ndcZ - b.ndcZ);

    const placedBoxes = [];
    hudHitBoxes = [];
    const isSinglePane = store.panes.length <= 1;
    const safeTop = isSinglePane ? 62 : 18;
    const inspectorIsOpen = Boolean(store.selectedRecord && store.model && cssW > 760);
    const rightGuard = inspectorIsOpen ? 404 : 12;


    placedBoxes.push({ x: 8, y: 8, w: Math.min(460, cssW * 0.52), h: safeTop });
    if (isSinglePane) {
      const hasLensBar = currentMode === 'macro_formations' || currentMode === 'slice_morphology' || currentMode === 'metrics_plane' || currentMode === 'matrix_plane' || currentMode === 'spacetime_strata' || currentMode === 'custody_plane';
      const bottomReserve = hasLensBar ? 116 : 68;
      placedBoxes.push({ x: Math.max(8, cssW - 440), y: 8, w: Math.min(432, cssW * 0.48), h: 54 });
      placedBoxes.push({ x: Math.max(8, (cssW - 560) * 0.5), y: Math.max(8, cssH - bottomReserve - 4), w: Math.min(560, cssW - 16), h: bottomReserve });

      placedBoxes.push({ x: Math.max(8, cssW - rightGuard - 272), y: Math.max(8, cssH - 64), w: 272, h: 56 });
    }
    if (inspectorIsOpen) {
      placedBoxes.push({ x: Math.max(8, cssW - 396), y: 58, w: 392, h: Math.max(200, cssH - 72) });
    }
    const firstLabelIdx = placedBoxes.length;


    let anchorPosBySidCache = null;
    const getAnchorPosBySid = () => {
      if (anchorPosBySidCache) return anchorPosBySidCache;
      const map = new Map();
      for (const a of macroComponentAnchors) {
        if (a.kind === 'component' && a.title && a.worldPos) map.set(a.title, a.worldPos);
      }
      for (const a of labelAnchors) {
        if (a.kind === 'component' && a.title && a.worldPos) map.set(a.title, a.worldPos);
      }
      anchorPosBySidCache = map;
      return map;
    };

    const hoverArcsAllowed =
      (activeReprKey === 'mesh' && activeVf.showEdges !== false) ||
      (activeReprKey === 'field' && activeVf.showEdges !== false) ||
      (activeReprKey === 'governance' && activeVf.showBindings !== false);
    if (
      hoverArcsAllowed &&
      pointerInside &&
      localHoverPickId > 0 &&
      (currentMode === 'slice_morphology' || currentMode === 'macro_formations' || currentMode === 'metrics_plane' || currentMode === 'custody_plane') &&
      sceneCtx.model
    ) {
      const hRec = store.registry.resolve(localHoverPickId);
      const hSid = hRec?.primitive_kind === 'component_node' || hRec?.primitive_kind === 'scalar_field_locus'
        ? (hRec.metadata?.shortId || hRec.metadata?.componentId)
        : null;
      const hComp = hSid ? sceneCtx.model.compById.get(hSid) : null;
      const anchorPosBySid = getAnchorPosBySid();
      const originWorld = hSid ? anchorPosBySid.get(hSid) : null;
      if (hComp && originWorld) {
        const origin2d = projectPoint(originWorld, cam.viewProj, cssW, cssH);
        if (origin2d) {
          const pulseT = ((performance.now() - startTs) * 0.00085) % 1.0;
          const drawHoverFlowArc = (otherSid, isIncoming) => {
            const otherW = anchorPosBySid.get(otherSid);
            if (!otherW) return;
            const otherComp = sceneCtx.model.compById.get(otherSid);
            if (activeReprKey === 'mesh') {
              const sameGroup = Boolean(hComp.communityId && hComp.communityId === otherComp?.communityId);
              if (sameGroup && activeVf.showIntraGroupEdges === false) return;
              if (!sameGroup && activeVf.showCrossGroupEdges === false) return;
            }
            const other2d = projectPoint(otherW, cam.viewProj, cssW, cssH);
            if (!other2d) return;
            const sxA = isIncoming ? other2d.x : origin2d.x;
            const syA = isIncoming ? other2d.y : origin2d.y;
            const sxB = isIncoming ? origin2d.x : other2d.x;
            const syB = isIncoming ? origin2d.y : other2d.y;
            const mx = (sxA + sxB) * 0.5;
            const dist2d = Math.hypot(sxB - sxA, syB - syA);
            const my = Math.min(syA, syB) - clamp(dist2d * 0.24, 24, 96);
            const isCycle = Boolean(hComp.inScc && otherComp?.inScc && hComp.sccId === otherComp?.sccId);
            if (activeReprKey === 'mesh') {
              if (isCycle && activeVf.showRiskEdges === false) return;
              if (!isCycle && activeVf.showHealthyEdges === false) return;
            }
            const strokeCol = isCycle
              ? palette.hudScc
              : (isIncoming ? palette.hudCyan : (currentTheme === 'light' ? '#b4690e' : '#f4b860'));
            hudCtx.save();
            hudCtx.beginPath();
            hudCtx.moveTo(sxA, syA);
            hudCtx.quadraticCurveTo(mx, my, sxB, syB);
            hudCtx.strokeStyle = strokeCol;
            hudCtx.lineWidth = isCycle ? 2.4 : 1.9;
            hudCtx.globalAlpha = 0.86;
            hudCtx.shadowColor = strokeCol;
            hudCtx.shadowBlur = currentTheme === 'light' ? 4 : 10;
            hudCtx.stroke();

            const t = pulseT;
            const mt = 1 - t;
            const px = mt * mt * sxA + 2 * mt * t * mx + t * t * sxB;
            const py = mt * mt * syA + 2 * mt * t * my + t * t * syB;
            hudCtx.beginPath();
            hudCtx.arc(px, py, 3.2, 0, Math.PI * 2);
            hudCtx.fillStyle = currentTheme === 'light' ? '#ffffff' : '#f0fdff';
            hudCtx.fill();
            hudCtx.restore();
          };
          for (const caller of hComp.inNeighbors || []) drawHoverFlowArc(caller, true);
          for (const callee of hComp.outNeighbors || []) drawHoverFlowArc(callee, false);
        }
      }
    }

    const selRec = store.selectedRecord;
    const selSid = selRec?.metadata?.shortId || selRec?.metadata?.componentId || '';
    const nextKineticKey = selRec ? `${selRec.primitive_id || ''}:${selSid}` : '';
    if (nextKineticKey !== lastKineticSelKey) {
      lastKineticSelKey = nextKineticKey;
      if (nextKineticKey && selSid) selectionPulse.trigger({ sid: selSid, kind: selRec.primitive_kind });
      else selectionPulse.stop();
    }
    const kp = selectionPulse.getState();
    const selAnchorPosBySid = (kp.active && selSid && sceneCtx.model) ? getAnchorPosBySid() : null;
    if (selAnchorPosBySid && selAnchorPosBySid.has(selSid)) {
      const sComp = sceneCtx.model.compById.get(selSid);
      const sWorld = selAnchorPosBySid.get(selSid);
      const s2d = sWorld ? projectPoint(sWorld, cam.viewProj, cssW, cssH) : null;
      if (sComp && s2d && s2d.visible) {
        const vermilion = currentTheme === 'light' ? '#c23620' : '#f05b37';
        const emerald = currentTheme === 'light' ? '#15803d' : '#4ade80';
        const ringColor = sComp.fourRealityPosture === 'verified_current' ? emerald : vermilion;
        hudCtx.save();
        if (kp.ringAlpha > 0.01) {
          hudCtx.beginPath();
          hudCtx.arc(s2d.x, s2d.y, 16 * kp.ringScale, 0, Math.PI * 2);
          hudCtx.strokeStyle = ringColor;
          hudCtx.lineWidth = 2;
          hudCtx.globalAlpha = 0.78 * kp.ringAlpha;
          hudCtx.stroke();
        }
        const drawPulseArc = (otherSid, isIncoming) => {
          const otherW = selAnchorPosBySid.get(otherSid);
          if (!otherW) return;
          const other2d = projectPoint(otherW, cam.viewProj, cssW, cssH);
          if (!other2d || !other2d.visible) return;
          const sxA = isIncoming ? other2d.x : s2d.x;
          const syA = isIncoming ? other2d.y : s2d.y;
          const sxB = isIncoming ? s2d.x : other2d.x;
          const syB = isIncoming ? s2d.y : other2d.y;
          const mx = (sxA + sxB) * 0.5;
          const dist2d = Math.hypot(sxB - sxA, syB - syA);
          const my = Math.min(syA, syB) - clamp(dist2d * 0.22, 20, 88);
          const otherComp = sceneCtx.model.compById.get(otherSid);
          const isCycle = Boolean(sComp.inScc && otherComp?.inScc && sComp.sccId === otherComp?.sccId);
          const col = isCycle ? palette.hudScc : (isIncoming ? emerald : vermilion);
          hudCtx.beginPath();
          hudCtx.moveTo(sxA, syA);
          hudCtx.quadraticCurveTo(mx, my, sxB, syB);
          hudCtx.strokeStyle = col;
          hudCtx.lineWidth = 1.6;
          hudCtx.globalAlpha = 0.42 * kp.ringAlpha;
          hudCtx.stroke();
          for (const pkt of kp.packets) {
            const mt = 1 - pkt.t;
            const px = mt * mt * sxA + 2 * mt * pkt.t * mx + pkt.t * pkt.t * sxB;
            const py = mt * mt * syA + 2 * mt * pkt.t * my + pkt.t * pkt.t * syB;
            hudCtx.beginPath();
            hudCtx.arc(px, py, 3.2, 0, Math.PI * 2);
            hudCtx.fillStyle = col;
            hudCtx.globalAlpha = 0.92 * pkt.alpha;
            hudCtx.fill();
          }
        };
        for (const caller of (sComp.inNeighbors || []).slice(0, 10)) drawPulseArc(caller, true);
        for (const callee of (sComp.outNeighbors || []).slice(0, 10)) drawPulseArc(callee, false);
        hudCtx.restore();
      }
    }

    const fontTitle = isCompactLabels
      ? '600 10px "Inter", -apple-system, BlinkMacSystemFont, sans-serif'
      : (isMacroMode && !macroRevealComponents
        ? '600 10.5px "Inter", -apple-system, BlinkMacSystemFont, sans-serif'
        : '600 11px "Inter", -apple-system, BlinkMacSystemFont, sans-serif');
    const fontMono = '500 9.5px "JetBrains Mono", "SF Mono", ui-monospace, monospace';

    for (const item of projected) {
      const renderSubtitle = isCompactLabels ? '' : (item.subtitle || '');
      const renderTags = isCompactLabels ? [] : (item.tags || []);
      const showDetailLine = Boolean(!isCompactLabels && item.detailLine && item.kind === 'component' && (closeDetailZoom || item.isActive));
      hudCtx.font = fontTitle;
      const titleText = (!isCompactLabels && item.kind === 'formation' && item.countText)
        ? `${item.title} · ${item.countText}`
        : item.title;
      const titleW = hudCtx.measureText(titleText).width;
      hudCtx.font = fontMono;
      const subW = renderSubtitle ? hudCtx.measureText(renderSubtitle).width : 0;
      const detW = showDetailLine ? hudCtx.measureText(item.detailLine).width : 0;

      let tagsW = 0;
      for (const tg of renderTags) {
        tagsW += hudCtx.measureText(tg.text).width + 14;
      }

      const padX = isCompactLabels ? 8 : 10;
      const dotSpace = isCompactLabels ? 10 : 12;
      const topRowW = dotSpace + titleW + (tagsW > 0 ? 6 + tagsW : 0) + 4;
      const boxW = Math.min(isCompactLabels ? 186 : 296, Math.max(topRowW, subW + dotSpace + 4, detW + dotSpace + 4) + padX * 2);
      const boxH = isCompactLabels ? 21 : (showDetailLine ? 50 : (renderSubtitle ? 36 : 24));


      const offsets = [
        [0, -28],
        [0, -48],
        [56, -28],
        [-56, -28],
        [0, 20],
        [84, -46],
        [-84, -46],
        [106, -14],
        [-106, -14],
        [64, 22],
        [-64, 22],
        [0, -72],
        [124, -36],
        [-124, -36],
        [114, 18],
        [-114, 18],
        [0, 44],
        [146, -12],
        [-146, -12],
        [72, -74],
        [-72, -74],
      ];

      const cacheKey = `${item.kind}:${item.title}`;
      const prevIdx = hudOffsetCache.get(cacheKey);
      const tryOrder = [];
      if (Number.isInteger(prevIdx) && prevIdx >= 0 && prevIdx < offsets.length) tryOrder.push(prevIdx);
      for (let oi = 0; oi < offsets.length; oi++) {
        if (oi !== prevIdx) tryOrder.push(oi);
      }

      let chosen = null;
      let chosenIdx = -1;
      const maxRight = Math.max(boxW + 14, cssW - rightGuard);
      for (const oi of tryOrder) {
        const [ox, oy] = offsets[oi];
        const bx = clamp(item.sx - boxW * 0.5 + ox, 10, maxRight - boxW);
        const by = clamp(item.sy - boxH + oy, safeTop + 6, cssH - boxH - 12);
        const cand = { x: bx, y: by, w: boxW, h: boxH };
        let hits = false;
        for (const existing of placedBoxes) {
          if (boxesOverlap(cand, existing, 10)) {
            hits = true;
            break;
          }
        }
        if (!hits) {
          chosen = cand;
          chosenIdx = oi;
          break;
        }
      }

      if (!chosen) continue;
      hudOffsetCache.set(cacheKey, chosenIdx);
      placedBoxes.push(chosen);
      visibleLabelsCount++;


      const stemX = clamp(item.sx, chosen.x + 10, chosen.x + chosen.w - 10);
      const stemY = chosen.y + chosen.h < item.sy ? chosen.y + chosen.h : chosen.y;
      hudCtx.save();
      hudCtx.globalAlpha = item.isMuted ? 0.28 : 1.0;

      hudCtx.beginPath();
      hudCtx.moveTo(item.sx, item.sy);
      hudCtx.lineTo(stemX, stemY);
      hudCtx.strokeStyle = item.isActive ? palette.hudPillBorderActive : palette.hudStem;
      hudCtx.lineWidth = item.isActive ? 1.25 : 1.0;
      hudCtx.stroke();


      hudCtx.beginPath();
      hudCtx.arc(item.sx, item.sy, item.isActive ? 2.6 : 1.9, 0, Math.PI * 2);
      hudCtx.fillStyle = item.dotColor;
      hudCtx.fill();


      drawRoundedRect(hudCtx, chosen.x, chosen.y, chosen.w, chosen.h, isMacroMode ? 7 : 6);
      hudCtx.fillStyle = item.isActive ? palette.hudPillBgHover : palette.hudPillBg;
      hudCtx.fill();
      hudCtx.strokeStyle = item.isActive ? palette.hudPillBorderActive : palette.hudPillBorder;
      hudCtx.lineWidth = item.isActive ? 1.25 : 0.9;
      hudCtx.stroke();

      hudCtx.beginPath();
      hudCtx.moveTo(chosen.x + 7, chosen.y + 0.8);
      hudCtx.lineTo(chosen.x + chosen.w - 7, chosen.y + 0.8);
      hudCtx.strokeStyle = currentTheme === 'light'
        ? 'rgba(255, 255, 255, 0.72)'
        : (item.isActive ? 'rgba(176, 232, 255, 0.36)' : 'rgba(220, 240, 255, 0.14)');
      hudCtx.lineWidth = 0.9;
      hudCtx.stroke();


      const cyTop = chosen.y + (renderSubtitle ? 12.5 : chosen.h * 0.5);
      hudCtx.beginPath();
      hudCtx.arc(chosen.x + padX + 3, cyTop, isCompactLabels ? 2.5 : 3.0, 0, Math.PI * 2);
      hudCtx.fillStyle = item.dotColor;
      hudCtx.fill();


      hudCtx.font = fontTitle;
      hudCtx.fillStyle = palette.hudTextPrimary;
      hudCtx.textAlign = 'left';
      hudCtx.textBaseline = 'middle';
      const maxTitleW = chosen.w - padX * 2 - dotSpace - (tagsW > 0 ? tagsW + 6 : 0) + 1;
      let displayTitle = titleText;
      while (displayTitle.length > 6 && hudCtx.measureText(displayTitle).width > maxTitleW) {
        displayTitle = displayTitle.slice(0, -2) + '…';
      }
      hudCtx.fillText(displayTitle, chosen.x + padX + dotSpace, cyTop);


      let tx = chosen.x + chosen.w - padX;
      const tagRects = [];
      hudCtx.font = fontMono;
      for (let k = renderTags.length - 1; k >= 0; k--) {
        const tg = renderTags[k];
        const tw = hudCtx.measureText(tg.text).width + 10;
        tx -= tw;
        const tRect = { x: tx, y: cyTop - 7, w: tw, h: 14, text: tg.text, color: tg.color };
        tagRects.push(tRect);
        const isTagHovered = Boolean(hoveredHudTag && hoveredHudTag.tag.text === tg.text && Math.abs(hoveredHudTag.tag.x - tRect.x) < 6 && Math.abs(hoveredHudTag.tag.y - tRect.y) < 6);
        drawRoundedRect(hudCtx, tRect.x, tRect.y, tRect.w, tRect.h, 4);
        hudCtx.fillStyle = tg.color;
        hudCtx.globalAlpha = (item.isMuted ? 0.28 : 1.0) * (isTagHovered ? 0.30 : 0.16);
        hudCtx.fill();
        hudCtx.globalAlpha = item.isMuted ? 0.28 : 1.0;
        hudCtx.strokeStyle = tg.color;
        hudCtx.lineWidth = isTagHovered ? 1.15 : 0.8;
        hudCtx.stroke();
        hudCtx.fillStyle = tg.color;
        hudCtx.textAlign = 'center';
        hudCtx.fillText(tg.text, tRect.x + tw * 0.5, cyTop + 0.5);
        tx -= 4;
      }
      if (item.pickId) {
        hudHitBoxes.push({
          x: chosen.x,
          y: chosen.y,
          w: chosen.w,
          h: chosen.h,
          pickId: item.pickId,
          kind: item.kind,
          tags: tagRects,
        });
      }


      if (renderSubtitle) {
        hudCtx.font = fontMono;
        hudCtx.fillStyle = palette.hudTextSecondary;
        hudCtx.textAlign = 'left';
        hudCtx.textBaseline = 'middle';
        hudCtx.fillText(renderSubtitle, chosen.x + padX + dotSpace, chosen.y + 26.5, chosen.w - padX * 2 - dotSpace);
      }


      if (showDetailLine) {
        hudCtx.font = fontMono;
        hudCtx.fillStyle = palette.hudCyan;
        hudCtx.textAlign = 'left';
        hudCtx.textBaseline = 'middle';
        hudCtx.fillText(item.detailLine, chosen.x + padX + dotSpace, chosen.y + 40.5, chosen.w - padX * 2 - dotSpace);
      }
      hudCtx.restore();
    }


    for (let i = firstLabelIdx; i < placedBoxes.length; i++) {
      for (let j = i + 1; j < placedBoxes.length; j++) {
        if (boxesOverlap(placedBoxes[i], placedBoxes[j], 0)) {
          labelOverlapCount++;
        }
      }
    }


    drawHudTagTooltip(palette);



    const hasContextualChips = Boolean(historicalDependencies || epochDetail?.architecture_transformation || isHypothetical || mutationNotice);
    if (hasContextualChips) {
      let badgeX = 16;
      const badgeY = isSinglePane ? Math.max(68, cssH - 36) : 12;
      const maxBadgeRight = isSinglePane ? Math.max(180, (cssW - 560) * 0.5 - 12) : cssW - 12;
      const drawChip = (text, accentColor = null) => {
        hudCtx.font = '600 9.5px "JetBrains Mono", "SF Mono", ui-monospace, monospace';
        const w = hudCtx.measureText(text).width + 18;
        const h = 21;
        if (badgeX + w > maxBadgeRight) return;
        drawRoundedRect(hudCtx, badgeX, badgeY, w, h, 5);
        hudCtx.fillStyle = palette.hudPillBg;
        hudCtx.fill();
        hudCtx.strokeStyle = accentColor || palette.hudPillBorder;
        hudCtx.lineWidth = accentColor ? 1.15 : 0.85;
        hudCtx.stroke();
        hudCtx.fillStyle = accentColor || palette.hudTextSecondary;
        hudCtx.textAlign = 'left';
        hudCtx.textBaseline = 'middle';
        hudCtx.fillText(text, badgeX + 9, badgeY + h * 0.5 + 0.5);
        badgeX += w + 6;
      };

      if (mutationNotice) {
        drawChip(mutationNotice, palette.hudCyan);
      }
      if (historicalDependencies) {
        const { status, edges } = historicalDependencies;
        drawChip(status === 'observed' ? `${edges.length} historical links observed`
          : status === 'loading' ? 'Loading historical links' : 'Historical links unavailable');
      }
      if (epochDetail?.architecture_transformation) {
        const s = epochDetail.architecture_transformation.summary || {};
        const epShort = String(epochDetail.label || epochDetail.epoch_id).split(' ')[0];
        drawChip(
          `${epShort} · +${s.born_in_epoch || 0} new · ${s.transformed_in_epoch || 0} changed · ${s.absent_at_epoch || 0} absent`,
          palette.hudJade,
        );
      }
      if (isHypothetical) {
        drawChip('Simulation · read-only', palette.hudHypo);
      }
    }





    if (currentMode === 'matrix_plane' && activeVf.showHoverArcs !== false && matrixPlaneMeta && pointerInside && localHoverPickId > 0) {
      const hRec = store.registry.resolve(localHoverPickId);
      if (hRec?.primitive_kind === 'matrix_cell' && Number.isInteger(hRec.metadata?.row) && Number.isInteger(hRec.metadata?.col)) {
        const { x0, z0, side, cell, planeY } = matrixPlaneMeta;
        const rz = z0 + (hRec.metadata.row + 0.5) * cell;
        const cxM = x0 + (hRec.metadata.col + 0.5) * cell;
        const rA = projectPoint([x0 - 0.36, planeY + 0.06, rz], cam.viewProj, cssW, cssH);
        const rB = projectPoint([x0 + side, planeY + 0.06, rz], cam.viewProj, cssW, cssH);
        const cA = projectPoint([cxM, planeY + 0.06, z0 - 0.36], cam.viewProj, cssW, cssH);
        const cB = projectPoint([cxM, planeY + 0.06, z0 + side], cam.viewProj, cssW, cssH);
        const accent = hRec.metadata.isScc
          ? palette.hudScc
          : hRec.metadata.isSdp
            ? palette.hudSdp
            : palette.hudCyan;
        hudCtx.save();
        hudCtx.strokeStyle = accent;
        hudCtx.globalAlpha = 0.72;
        hudCtx.lineWidth = 1.6;
        if (rA.visible && rB.visible) {
          hudCtx.beginPath();
          hudCtx.moveTo(rA.x, rA.y);
          hudCtx.lineTo(rB.x, rB.y);
          hudCtx.stroke();
        }
        if (cA.visible && cB.visible) {
          hudCtx.beginPath();
          hudCtx.moveTo(cA.x, cA.y);
          hudCtx.lineTo(cB.x, cB.y);
          hudCtx.stroke();
        }

        const pStart = [x0 - 0.36, planeY + 0.24, rz];
        const pEnd = [cxM, planeY + 0.24, z0 - 0.36];
        const pCtrl1 = [lerp(pStart[0], pEnd[0], 0.35), planeY + 2.4, rz];
        const pCtrl2 = [cxM, planeY + 2.4, lerp(pStart[2], pEnd[2], 0.65)];
        hudCtx.beginPath();
        let started = false;
        for (let s = 0; s <= 20; s++) {
          const pt3 = evalCubicBezier(pStart, pCtrl1, pCtrl2, pEnd, s / 20);
          const pr = projectPoint(pt3, cam.viewProj, cssW, cssH);
          if (!pr.visible) continue;
          if (!started) { hudCtx.moveTo(pr.x, pr.y); started = true; }
          else hudCtx.lineTo(pr.x, pr.y);
        }
        hudCtx.globalAlpha = 0.88;
        hudCtx.lineWidth = 2.0;
        hudCtx.stroke();
        hudCtx.restore();
      }
    }


    const state = store.getState();
    let calloutRec = null;
    let calloutX = pointerCssX + 16;
    let calloutY = pointerCssY - 14;
    let fromSibling = false;

    if (pointerInside && localHoverPickId > 0) {
      calloutRec = store.registry.resolve(localHoverPickId);
    } else if (state.hoveredSubject && state.hoveredSubject.fromPaneId !== paneId) {
      calloutRec = store.registry.resolveBySubject(
        state.hoveredSubject.kind,
        state.hoveredSubject.id,
        paneId,
      );
      if (calloutRec && pickWorldPos.has(calloutRec.pickId)) {
        const p = projectPoint(pickWorldPos.get(calloutRec.pickId), cam.viewProj, cssW, cssH);
        if (p.visible) {
          calloutX = p.x + 16;
          calloutY = p.y - 24;
          fromSibling = true;
        } else {
          calloutRec = null;
        }
      } else {
        calloutRec = null;
      }
    }

    if (calloutRec) {
      const kindMap = {
        formation_domain: 'SUBSYSTEM',
        component_node: 'MODULE',
        dependency_edge: 'DEPENDENCY',
        dependency_bundle: 'DEPENDENCY GROUP',
        scc_cycle: 'CYCLE',
        sdp_violation: 'FRAGILE LINK',
        governance_binding: 'CUSTODY',
        hypothetical_cut: 'SIMULATION',
        architectural_delta: 'CHANGE',
        genesis_anchor: 'ORIGIN',
        scalar_field_locus: 'METRIC PEAK',
        matrix_cell: 'MATRIX CELL',
        epoch_stratum: 'EPOCH STRATUM',
        contribution_record: 'CONTRIBUTION',
        verification_channel: 'VERIFICATION',
      };
      const kindLabel = kindMap[calloutRec.primitive_kind] || calloutRec.primitive_kind.replace(/_/g, ' ').toUpperCase();
      const lines = [calloutRec.summary_facts[0] || '', calloutRec.summary_facts[1] || ''].filter(Boolean);
      const hint =
        calloutRec.primitive_kind === 'formation_domain'
          ? 'Click to inspect · Double-click to focus subsystem'
          : calloutRec.primitive_kind === 'epoch_stratum'
            ? 'Click to resolve · Double-click to pin epoch'
            : calloutRec.primitive_kind === 'component_node' && isMacroMode
              ? 'Click to inspect · Double-click to focus neighbors'
              : fromSibling
                ? 'Linked hover from sibling pane'
                : 'Click to inspect';

      hudCtx.font = '600 11.5px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
      const titleW = hudCtx.measureText(calloutRec.title).width;
      hudCtx.font = '500 10px "JetBrains Mono", "SF Mono", ui-monospace, monospace';
      let maxLineW = Math.max(titleW, hudCtx.measureText(hint).width);
      for (const ln of lines) maxLineW = Math.max(maxLineW, hudCtx.measureText(ln).width);

      const cw = Math.min(340, Math.max(190, maxLineW + 24));
      const ch = 46 + lines.length * 15 + 16;
      const cx = clamp(calloutX, 12, cssW - cw - 12);
      const cy = clamp(calloutY, 40, cssH - ch - 12);

      drawRoundedRect(hudCtx, cx, cy, cw, ch, 8);
      hudCtx.fillStyle = palette.hudCalloutBg;
      hudCtx.fill();
      hudCtx.strokeStyle = palette.hudCalloutBorder;
      hudCtx.lineWidth = 1.1;
      hudCtx.stroke();

      hudCtx.font = '600 9px "JetBrains Mono", "SF Mono", ui-monospace, monospace';
      hudCtx.fillStyle =
        calloutRec.primitive_kind === 'scc_cycle'
          ? palette.hudScc
          : calloutRec.primitive_kind === 'sdp_violation'
            ? palette.hudSdp
            : calloutRec.primitive_kind === 'governance_binding'
              ? palette.hudGov
              : calloutRec.primitive_kind === 'hypothetical_cut'
                ? palette.hudHypo
                : calloutRec.primitive_kind === 'architectural_delta'
                  ? palette.hudJade
                  : palette.hudCyan;
      hudCtx.textAlign = 'left';
      hudCtx.textBaseline = 'top';
      hudCtx.fillText(kindLabel, cx + 12, cy + 9);

      hudCtx.font = '600 11.5px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
      hudCtx.fillStyle = palette.hudTextPrimary;
      hudCtx.fillText(calloutRec.title, cx + 12, cy + 23, cw - 24);

      hudCtx.font = '500 9.8px "JetBrains Mono", "SF Mono", ui-monospace, monospace';
      hudCtx.fillStyle = palette.hudTextSecondary;
      let ly = cy + 42;
      for (const ln of lines) {
        hudCtx.fillText(ln, cx + 12, ly, cw - 24);
        ly += 15;
      }

      hudCtx.font = '500 9px "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
      hudCtx.fillStyle = palette.hudTextMuted;
      hudCtx.fillText(hint, cx + 12, ly + 2, cw - 24);
    }

    hudCtx.restore();
  }

  let flightOrigin = null;
  let lastKineticSelKey = '';
  const selectionPulse = createKineticPulseController({ durationMs: 1400 });
  // Keep preview separate from pointer picking and committed inspector selection.
  const marker = document.createElement('div');
  marker.className = 'mesh-key-target';
  marker.setAttribute('role', 'status');
  marker.setAttribute('aria-atomic', 'true');
  containerEl.appendChild(marker);
  let target = null;

  function clearTarget() {
    if (!target) return false;
    target = null;
    marker.textContent = '';
    return true;
  }

  function targetPoint(item) {
    const pos = item.star ? item.star.pos : pickWorldPos.get(item.geometry.pickId) || item.geometry.origin;
    const p = projectPoint(pos, cam.viewProj, cssW, cssH);
    return p.visible && p.x >= 0 && p.x <= cssW && p.y >= 0 && p.y <= cssH ? p : null;
  }

  function paintTarget() {
    if (!target) return;
    const valid = target.star ? galaxyStarByPickId.get(target.id) === target.star :
      inspectionGeometry.get(target.id) === target.geometry;
    const p = valid && store.activePaneId === paneId && target.scope === flightScope() && targetPoint(target);
    if (!p) return clearTarget();
    marker.style.left = p.x + 'px';
    marker.style.top = p.y + 'px';
    marker.style.setProperty('--label-offset', (Math.max(0, Math.min(cssW - 240, p.x - 120)) - p.x) + 'px');
    marker.style.setProperty('--label-top', p.y > cssH - 85 ? '-52px' : '26px');
  }

  function browseTarget(direction) {
    if (destroyed || inspectionDrag || !cssW || !cssH) return;
    const galaxy = currentMode === 'galaxy_constellation';
    const items = [];
    for (const [id, value] of galaxy ? galaxyStarByPickId : inspectionGeometry) {
      const item = galaxy ? { id, star: value } : { id, geometry: value };
      const p = targetPoint(item);
      if (p) items.push({ ...item, distance: Math.hypot(p.x - cssW / 2, p.y - cssH / 2) });
    }
    if (!items.length) return clearTarget();
    items.sort((a, b) => a.distance - b.distance || String(a.id).localeCompare(String(b.id)));
    const prev = items.findIndex(item => item.id === target?.id);
    const index = prev < 0 ? 0 : (prev + direction + items.length) % items.length;
    target = { ...items[index], scope: flightScope() };
    marker.textContent = (index + 1) + ' / ' + items.length + ' · ' +
      (target.star?.shortName || target.id) + ' · Enter';
    paintTarget();
  }

  function activateTarget() {
    paintTarget();
    if (!target) return browseTarget(1);
    const item = target;
    clearTarget();
    if (item.star) return diveIntoStar(item.star);
    const record = store.registry.resolve(item.geometry.pickId);
    if (record?.metadata?.componentId === item.id) store.selectRecord(record);
  }

  function flightScope() {
    const pane = store.getPane(paneId);
    return JSON.stringify([store.model?.repoKey, store.model?.headSha, pane?.sliceId, pane?.epochId, currentMode]);
  }
  function returnFromFlight() {
    if (!flightOrigin || flightOrigin.scope !== flightScope()) return;
    restoreCameraPose(flightOrigin.pose);
    notifyCameraPreset(flightOrigin.preset);
    flightOrigin = null;
  }
  function flyCamera(keys, dt) {
    if (!keys || destroyed || inspectionDrag) return;
    const held = key => Number(keys.has(key));
    const x = held('right') - held('left'), y = held('up') - held('down');
    const turn = held('cw') - held('ccw'), zoom = held('out') - held('in');
    if (!(x || y || turn || zoom)) return;
    const scope = flightScope();
    if (flightOrigin?.scope !== scope) flightOrigin = { scope, pose: getCameraPose(), preset: activeCameraPresetId };
    notifyCameraPreset(null);
    const step = dt * (options.flightSpeed?.() ?? 1) * (held('z') ? 0.22 : held('shift') ? 2.4 : 1);
    const speed = cam.dist * 0.56 * step / Math.max(1, Math.hypot(x, y));
    const c = Math.cos(cam.yaw), s = Math.sin(cam.yaw), q = Math.sin(cam.pitch);
    cam.tTarget[0] += speed * (x * c - y * s * q);
    cam.tTarget[1] += speed * y * Math.cos(cam.pitch);
    cam.tTarget[2] -= speed * (x * s + y * c * q);
    cam.tYaw += step * turn * 1.3;
    if (zoom) {
      const galaxy = currentMode === 'galaxy_constellation';
      const far = galaxy ? Math.max(190, (galaxyLayout?.bounds?.radius || 40) * 4.4) : 135;
      cam.tDist = clamp(cam.tDist * Math.exp(step * zoom * 1.35), galaxy ? 2 : 1.5, Math.max(far, cam.tDist));
    }
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) snapCamera();
    wakeRender();
  }

  function renderFrame(ts) {
    rafId = 0;
    if (isRenderBlocked()) return;
    renderedFrameCount += 1;
    const dtRaw = lastRafTs > 0 ? (ts - lastRafTs) * 0.001 : 0.016;
    const dt = clamp(dtRaw, 0.001, 0.05);
    lastRafTs = ts;
    if (dtRaw > 0.001 && dtRaw < 0.5) {
      fpsSmoothed = fpsSmoothed * 0.9 + (1 / dtRaw) * 0.1;
    }

    flyCamera(options.flightInput?.(paneId), dt);
    updateCameraMatrices(dt);
    const timeSec = (ts - startTs) * 0.001;
    renderWebGL(timeSec, dt);
    renderHud(timeSec);
    paintTarget();

    if (!isSceneSettled(timeSec)) {
      rafId = window.requestAnimationFrame(renderFrame);
    }
  }





  let dragMode = null;
  let dragStartX = 0;
  let dragStartY = 0;
  let lastDragX = 0;
  let lastDragY = 0;
  let dragMoved = false;

  function inspectionPose(componentId) {
    return store.getInspectionFrames(paneId).find((frame) => frame.componentId === componentId)
      || { offset: [0, 0, 0], yaw: 0 };
  }

  function moveInspectionPose(pose, dx, dy) {
    const speed = 2 * cam.dist * Math.tan(cam.fov * 0.5) / cssH;
    const sinYaw = Math.sin(cam.yaw);
    const cosYaw = Math.cos(cam.yaw);
    const sinPitch = Math.sin(cam.pitch);
    const offset = [
      pose.offset[0] + speed * (dx * cosYaw + dy * sinYaw * sinPitch),
      pose.offset[1] - speed * dy * Math.cos(cam.pitch),
      pose.offset[2] + speed * (-dx * sinYaw + dy * cosYaw * sinPitch),
    ];
    return boundedInspectionPose(pose.yaw, offset);
  }

  function boundedInspectionPose(yaw, offset) {
    const length = Math.hypot(...offset);
    return { yaw, offset: length > 95 ? offset.map((value) => value * 95 / length) : offset };
  }

  function moveInspectionDepth(componentId, pose, distance) {
    const origin = inspectionGeometry.get(componentId).origin;
    const towardCamera = origin.map((value, axis) => cam.eye[axis] - value - pose.offset[axis]);
    const length = Math.hypot(...towardCamera);
    if (length < 0.001) return pose;
    const step = Math.min(distance, Math.max(0, length - 1.5));
    const offset = pose.offset.map((value, axis) => value + towardCamera[axis] * step / length);
    return boundedInspectionPose(pose.yaw, offset);
  }

  function onInspectionKey(ev) {
    if (inspectionDrag && ev.key === 'Escape') {
      onPointerCancel();
      ev.stopPropagation();
      return;
    }
    const record = store.selectedRecord;
    const componentId = record?.metadata?.componentId;
    if (!ev.altKey || ev.ctrlKey || ev.metaKey || record?.primitive_kind !== 'component_node' ||
        !inspectionGeometry.has(componentId)) return;
    const basis = store.getInspectionBasis(paneId);
    if (!basis) return;
    const delta = { ArrowLeft: [-12, 0], ArrowRight: [12, 0], ArrowUp: [0, -12], ArrowDown: [0, 12] }[ev.key];
    const depth = { PageUp: 0.8, PageDown: -0.8 }[ev.key];
    if (!delta && !depth && ev.key !== 'Backspace') return;
    ev.preventDefault();
    ev.stopPropagation();
    const pose = inspectionPose(componentId);
    let next = null;
    if (depth) next = moveInspectionDepth(componentId, pose, depth);
    else if (delta) {
      next = ev.shiftKey
        ? { ...pose, yaw: pose.yaw + (delta[0] || delta[1]) * 0.016 }
        : moveInspectionPose(pose, ...delta);
    }
    store.setInspectionFrame(paneId, componentId, next, basis);
  }

  function onPointerDown(ev) {
    wakeRender();
    clearTarget();
    if (destroyed || inspectionDrag) return;
    store.setActivePane(paneId);
    const rect = glCanvas.getBoundingClientRect();
    const px = ev.clientX - rect.left;
    const py = ev.clientY - rect.top;
    if (ev.pointerType === 'touch') {
      activeTouchPointers.set(ev.pointerId, { x: px, y: py });
      if (activeTouchPointers.size === 2) {
        const pts = [...activeTouchPointers.values()];
        lastPinchDist = Math.hypot(pts[1].x - pts[0].x, pts[1].y - pts[0].y);
        lastPinchMidX = (pts[0].x + pts[1].x) * 0.5;
        lastPinchMidY = (pts[0].y + pts[1].y) * 0.5;
        dragMode = 'pinch';
        dragMoved = true;
        return;
      }
    }
    dragStartX = px;
    dragStartY = py;
    lastDragX = dragStartX;
    lastDragY = dragStartY;
    dragMoved = false;

    if (ev.button === 0 && ev.altKey) {
      const record = store.registry.resolve(readPickIdAtCss(dragStartX, dragStartY));
      const componentId = record?.metadata?.componentId;
      const basis = store.getInspectionBasis(paneId);
      if (!basis || record?.primitive_kind !== 'component_node' || !inspectionGeometry.has(componentId)) return;
      glCanvas.focus({ preventScroll: true });
      store.selectRecord(record);
      inspectionDrag = { pointerId: ev.pointerId, componentId, basis, pose: inspectionPose(componentId) };
      dragMode = ev.shiftKey ? 'inspection-rotate' : 'inspection-move';
    } else if (ev.button === 2 || ev.button === 1 || (ev.button === 0 && ev.shiftKey)) {
      dragMode = 'pan';
    } else if (ev.button === 0) {
      dragMode = 'orbit';
    }
    if (ev.pointerType === 'touch' && activeTouchPointers.has(ev.pointerId)) {
      activeTouchPointers.set(ev.pointerId, { x, y });
      if (activeTouchPointers.size === 2) {
        const pts = [...activeTouchPointers.values()];
        const dist = Math.hypot(pts[1].x - pts[0].x, pts[1].y - pts[0].y);
        const midX = (pts[0].x + pts[1].x) * 0.5;
        const midY = (pts[0].y + pts[1].y) * 0.5;
        if (lastPinchDist > 4 && dist > 4) {
          const zoomRatio = lastPinchDist / dist;
          const maxD = currentMode === 'galaxy_constellation' ? Math.max(190, (galaxyLayout?.bounds?.radius || 40) * 4.4) : 135.0;
          cam.tDist = clamp(cam.tDist * zoomRatio, 1.5, maxD);
        }
        const mdx = midX - lastPinchMidX;
        const mdy = midY - lastPinchMidY;
        const panSpeed = cam.dist * 0.0014;
        cam.tTarget[0] -= (Math.cos(cam.yaw) * mdx + Math.sin(cam.yaw) * Math.sin(cam.pitch) * mdy) * panSpeed;
        cam.tTarget[1] += Math.cos(cam.pitch) * mdy * panSpeed;
        cam.tTarget[2] -= (-Math.sin(cam.yaw) * mdx + Math.cos(cam.yaw) * Math.sin(cam.pitch) * mdy) * panSpeed;
        lastPinchDist = dist;
        lastPinchMidX = midX;
        lastPinchMidY = midY;
        dragMoved = true;
        return;
      }
    }

    if (dragMode) {

      localHoverPickId = 0;
      if (store.hoveredSubject?.fromPaneId === paneId) {
        store.setHover(null);
      }
      glCanvas.style.cursor = 'grabbing';
      try {
        glCanvas.setPointerCapture(ev.pointerId);
      } catch {}
    }
  }

  function onPointerMove(ev) {
    if (destroyed || (inspectionDrag && inspectionDrag.pointerId !== ev.pointerId)) return;
    wakeRender();
    const rect = glCanvas.getBoundingClientRect();
    const x = ev.clientX - rect.left;
    const y = ev.clientY - rect.top;
    pointerCssX = x;
    pointerCssY = y;
    pointerInside = true;

    if (ev.pointerType === 'touch' && activeTouchPointers.has(ev.pointerId)) {
      activeTouchPointers.set(ev.pointerId, { x, y });
      if (activeTouchPointers.size === 2) {
        const pts = [...activeTouchPointers.values()];
        const dist = Math.hypot(pts[1].x - pts[0].x, pts[1].y - pts[0].y);
        const midX = (pts[0].x + pts[1].x) * 0.5;
        const midY = (pts[0].y + pts[1].y) * 0.5;
        if (lastPinchDist > 4 && dist > 4) {
          const zoomRatio = lastPinchDist / dist;
          const maxD = currentMode === 'galaxy_constellation' ? Math.max(190, (galaxyLayout?.bounds?.radius || 40) * 4.4) : 135.0;
          cam.tDist = clamp(cam.tDist * zoomRatio, 1.5, maxD);
        }
        const mdx = midX - lastPinchMidX;
        const mdy = midY - lastPinchMidY;
        const panSpeed = cam.dist * 0.0014;
        cam.tTarget[0] -= (Math.cos(cam.yaw) * mdx + Math.sin(cam.yaw) * Math.sin(cam.pitch) * mdy) * panSpeed;
        cam.tTarget[1] += Math.cos(cam.pitch) * mdy * panSpeed;
        cam.tTarget[2] -= (-Math.sin(cam.yaw) * mdx + Math.cos(cam.yaw) * Math.sin(cam.pitch) * mdy) * panSpeed;
        lastPinchDist = dist;
        lastPinchMidX = midX;
        lastPinchMidY = midY;
        dragMoved = true;
        return;
      }
    }

    if (dragMode) {
      const dx = x - lastDragX;
      const dy = y - lastDragY;
      lastDragX = x;
      lastDragY = y;
      if (Math.hypot(x - dragStartX, y - dragStartY) > 4) {
        dragMoved = true;
      }

      if (inspectionDrag && dragMoved) {
        const { pose } = inspectionDrag;
        inspectionDrag.pose = dragMode === 'inspection-rotate'
          ? { ...pose, yaw: pose.yaw + dx * 0.016 }
          : moveInspectionPose(pose, dx, dy);
        setDisplayedInspectionPose(inspectionDrag.componentId, inspectionDrag.pose);
      } else if (dragMode === 'orbit' || dragMode === 'pan') {
        const liveMode = (dragMode === 'orbit' && ev.shiftKey)
          ? 'pan'
          : (dragMode === 'pan' && (ev.buttons & 1) && !(ev.buttons & 6) && !ev.shiftKey)
            ? 'orbit'
            : dragMode;
        if (dragMoved) notifyCameraPreset(null);
        glCanvas.style.cursor = liveMode === 'pan' ? 'move' : 'grabbing';
        if (liveMode === 'orbit') {
          cam.tYaw -= dx * 0.0068;
          cam.tPitch = clamp(cam.tPitch + dy * 0.0058, -0.10, 1.555);
        } else {
          const panSpeed = cam.dist * 0.0014;
          const rightX = Math.cos(cam.yaw);
          const rightZ = -Math.sin(cam.yaw);
          const fwdX = -Math.sin(cam.yaw) * Math.sin(cam.pitch);
          const fwdY = Math.cos(cam.pitch);
          const fwdZ = -Math.cos(cam.yaw) * Math.sin(cam.pitch);
          cam.tTarget[0] -= (rightX * dx - fwdX * dy) * panSpeed;
          cam.tTarget[1] += fwdY * dy * panSpeed;
          cam.tTarget[2] -= (rightZ * dx - fwdZ * dy) * panSpeed;
        }
      }
      return;
    }


    const hudHit = hitTestHud(x, y);
    if (hudHit) {
      hoveredHudTag = hudHit.tag ? { tag: hudHit.tag, box: hudHit.box } : null;
      glCanvas.style.cursor = hudHit.tag ? 'help' : 'pointer';
      if (currentMode === 'galaxy_constellation') {
        const nextGalaxyId = hudHit.box.pickId || 0;
        if (nextGalaxyId !== galaxyHoverPickId) {
          galaxyHoverPickId = nextGalaxyId;
          const hoveredOrg = hudHit.box.gal || galaxyOrgByPickId.get(nextGalaxyId) || null;
          const hoveredStar = hudHit.box.star || galaxyStarByPickId.get(nextGalaxyId) || null;
          for (const sl of shellSlices) {
            const isHit = Boolean(
              (hoveredOrg && sl.commId === `galaxy:${hoveredOrg.id}`) ||
              (hoveredStar && sl.commId === `galaxy:${hoveredStar.galaxyId}`),
            );
            sl.targetVeil = isHit ? 0.92 : 0.0;
          }
        }
        return;
      }
      const lblPickId = hudHit.box.pickId || 0;
      if (lblPickId > 0 && lblPickId !== localHoverPickId) {
        localHoverPickId = lblPickId;
        const rec = store.registry.resolve(lblPickId);
        if (rec) {
          store.setHover({
            kind: rec.primitive_kind,
            id: subjectIdForRecord(rec),
            label: rec.title,
            fromPaneId: paneId,
            primitiveId: rec.primitive_id,
          });
        }
      }
      return;
    }
    hoveredHudTag = null;


    if (cameraSettling) return;
    const now = performance.now();
    if (now - lastPickMs < 36) return;
    lastPickMs = now;

    const pickId = readPickIdAtCss(x, y);
    if (currentMode === 'galaxy_constellation') {
      if (pickId === galaxyHoverPickId) return;
      galaxyHoverPickId = pickId;
      const hoveredOrg = galaxyOrgByPickId.get(pickId) || null;
      const hoveredStar = galaxyStarByPickId.get(pickId) || null;
      glCanvas.style.cursor = (hoveredStar || hoveredOrg) ? 'pointer' : 'grab';
      for (const sl of shellSlices) {
        const isHit = Boolean(
          (hoveredOrg && sl.commId === `galaxy:${hoveredOrg.id}`) ||
          (hoveredStar && sl.commId === `galaxy:${hoveredStar.galaxyId}`),
        );
        sl.targetVeil = isHit ? 0.92 : 0.0;
      }
      return;
    }

    if (pickId === localHoverPickId) return;
    localHoverPickId = pickId;

    if (pickId > 0) {
      glCanvas.style.cursor = 'pointer';
      const rec = store.registry.resolve(pickId);
      if (rec) {
        store.setHover({
          kind: rec.primitive_kind,
          id: subjectIdForRecord(rec),
          label: rec.title,
          fromPaneId: paneId,
          primitiveId: rec.primitive_id,
        });
      }
    } else {
      glCanvas.style.cursor = 'grab';
      if (store.hoveredSubject?.fromPaneId === paneId) {
        store.setHover(null);
      }
    }
  }

  function onPointerUp(ev) {
    if (destroyed || (inspectionDrag && inspectionDrag.pointerId !== ev.pointerId)) return;
    if (ev.pointerType === 'touch') {
      activeTouchPointers.delete(ev.pointerId);
      if (dragMode === 'pinch') {
        if (activeTouchPointers.size < 2) {
          lastPinchDist = 0;
          dragMode = null;
        }
        return;
      }
    }
    const inspection = inspectionDrag;
    const wasOrbitOrPan = Boolean(dragMode) && !inspection;
    inspectionDrag = null;
    dragMode = null;
    glCanvas.style.cursor = (localHoverPickId > 0 || galaxyHoverPickId > 0) ? 'pointer' : 'grab';
    try {
      glCanvas.releasePointerCapture(ev.pointerId);
    } catch {}

    if (inspection && dragMoved &&
        !store.setInspectionFrame(paneId, inspection.componentId, inspection.pose, inspection.basis)) {
      syncInspectionPoses();
    }
    if (wasOrbitOrPan && !dragMoved && ev.button === 0) {
      const rect = glCanvas.getBoundingClientRect();
      const x = ev.clientX - rect.left;
      const y = ev.clientY - rect.top;
      const hudHit = hitTestHud(x, y);
      if (currentMode === 'galaxy_constellation') {
        const star = hudHit?.box?.star || galaxyStarByPickId.get(hudHit?.box?.pickId || 0) || null;
        const org = hudHit?.box?.gal || galaxyOrgByPickId.get(hudHit?.box?.pickId || 0) || null;
        if (star) {
          if (ev.shiftKey && typeof store.toggleConstellationRepoFilter === 'function') {
            store.toggleConstellationRepoFilter(star.repoKey);
            return;
          }
          diveIntoStar(star);
          return;
        }
        if (org) {
          if (ev.shiftKey && typeof store.toggleConstellationOrgFilter === 'function') {
            store.toggleConstellationOrgFilter(org.id);
            return;
          }
          cam.tTarget = [...org.center];
          cam.tDist = clamp(org.radius * 2.85, 8.5, 36.0);
          return;
        }
      }
      const freshHover = !pickDirty && (performance.now() - lastPickMs < 120) && Math.hypot(x - pointerCssX, y - pointerCssY) < 4;
      const cachedId = currentMode === 'galaxy_constellation' ? galaxyHoverPickId : localHoverPickId;
      const pickId = hudHit?.box?.pickId || (freshHover && cachedId > 0 ? cachedId : readPickIdAtCss(x, y));
      if (currentMode === 'galaxy_constellation') {
        const star = galaxyStarByPickId.get(pickId);
        if (star) {
          if (ev.shiftKey && typeof store.toggleConstellationRepoFilter === 'function') {
            store.toggleConstellationRepoFilter(star.repoKey);
            return;
          }
          diveIntoStar(star);
          return;
        }
        const org = galaxyOrgByPickId.get(pickId);
        if (org) {
          if (ev.shiftKey && typeof store.toggleConstellationOrgFilter === 'function') {
            store.toggleConstellationOrgFilter(org.id);
            return;
          }
          cam.tTarget = [...org.center];
          cam.tDist = clamp(org.radius * 2.85, 8.5, 36.0);
        }
        return;
      }
      if (pickId > 0) {
        const rec = store.registry.resolve(pickId);
        if (rec) {
          store.selectRecord(rec);
          if (rec.primitive_kind === 'epoch_stratum' && rec.metadata?.epochId && rec.metadata.epochId !== 'head') {
            store.resolveEpoch?.(rec.metadata.epochId);
          }
        }
      }
    }
  }

  function onPointerCancel(ev) {
    if (ev && ev.pointerType === 'touch') activeTouchPointers.delete(ev.pointerId);
    if (inspectionDrag && ev && inspectionDrag.pointerId !== ev.pointerId) return;
    if (inspectionDrag) {
      try { glCanvas.releasePointerCapture(inspectionDrag.pointerId); } catch {}
      inspectionDrag = null;
      syncInspectionPoses();
    }
    dragMode = null;
    glCanvas.style.cursor = 'grab';
  }

  function onPointerLeave() {
    pointerInside = false;
    localHoverPickId = 0;
    galaxyHoverPickId = 0;
    hoveredHudTag = null;
    if (store.hoveredSubject?.fromPaneId === paneId) {
      store.setHover(null);
    }
  }

  function onDoubleClick(ev) {
    if (destroyed) return;
    const rectDbl = glCanvas.getBoundingClientRect();
    const dx = ev.clientX - rectDbl.left;
    const dy = ev.clientY - rectDbl.top;
    const hudHitDbl = hitTestHud(dx, dy);
    if (currentMode === 'galaxy_constellation') {
      const star = hudHitDbl?.box?.star || galaxyStarByPickId.get(hudHitDbl?.box?.pickId || readPickIdAtCss(dx, dy));
      if (star) {
        diveIntoStar(star);
      } else {
        applyAutoFrame(false);
      }
      return;
    }
    if (!sceneCtx.model) return;
    store.setActivePane(paneId);
    const pickId = hudHitDbl?.box?.pickId || readPickIdAtCss(dx, dy);

    if (pickId <= 0) {
      applyAutoFrame(false);
      return;
    }

    const rec = store.registry.resolve(pickId);
    if (!rec) return;

    if (rec.primitive_kind === 'formation_domain' && rec.metadata?.communityId) {
      const slice = SliceEngine.createCommunitySlice(sceneCtx.model, rec.metadata.communityId);
      store.addSlice(slice, { openInActivePane: true });
      return;
    }

    if (rec.primitive_kind === 'epoch_stratum' && rec.metadata?.epochId && rec.metadata.epochId !== 'head') {
      const nextEpoch = store.getPane(paneId)?.epochId === rec.metadata.epochId ? null : rec.metadata.epochId;
      store.setPaneEpoch(paneId, nextEpoch);
      if (nextEpoch) store.resolveEpoch?.(nextEpoch);
      return;
    }

    if ((rec.primitive_kind === 'scalar_field_locus' || rec.primitive_kind === 'matrix_cell') && pickWorldPos.has(pickId)) {
      const pos = pickWorldPos.get(pickId);
      cam.tTarget = [pos[0], pos[1], pos[2]];
      cam.tDist = clamp(cam.tDist * 0.56, 2.8, 12.5);
      store.selectRecord(rec);
      return;
    }

    if (rec.primitive_kind === 'component_node' && rec.metadata?.shortId) {
      if (sceneCtx.isMacroMode) {
        const nbSlice = SliceEngine.createNeighborhoodSlice(sceneCtx.model, rec.metadata.shortId, 1, 'both');
        store.addSlice(nbSlice, { openInActivePane: true });
      } else {
        const pos = pickWorldPos.get(pickId);
        if (pos) {
          cam.tTarget = [pos[0], pos[1], pos[2]];
          cam.tDist = clamp(cam.tDist * 0.56, 2.4, 11.5);
        }
        store.selectRecord(rec);
      }
    }
  }

  function onWheel(ev) {
    if (destroyed) return;
    ev.preventDefault();
    wakeRender();
    if (currentMode !== 'galaxy_constellation' && ev.altKey && !ev.ctrlKey && !ev.metaKey) {
      const record = store.selectedRecord;
      const componentId = record?.metadata?.componentId;
      const basis = store.getInspectionBasis(paneId);
      if (record?.primitive_kind === 'component_node' && inspectionGeometry.has(componentId) && basis) {
        const step = clamp(-ev.deltaY, -120, 120) * cam.dist * 0.001;
        const pose = moveInspectionDepth(componentId, inspectionPose(componentId), step);
        store.setInspectionFrame(paneId, componentId, pose, basis);
        return;
      }
    }
    // Route the dominant axis only. Pinch events and modifier gestures retain zoom.
    if (!ev.ctrlKey && !ev.metaKey && !ev.altKey && !ev.shiftKey &&
        Math.abs(ev.deltaX) > Math.abs(ev.deltaY)) {
      const pixels = Math.abs(ev.deltaX) * (ev.deltaMode === 1 ? 16 : ev.deltaMode === 2 ? cssW : 1);
      flyCamera(new Set([ev.deltaX < 0 ? 'ccw' : 'cw']), Math.min(pixels, 120) / 320);
      return;
    }
    const zoomSens = ev.shiftKey ? 0.00044 : 0.00125;
    const factor = Math.exp(ev.deltaY * zoomSens);
    notifyCameraPreset(null);
    if (currentMode === 'galaxy_constellation') {
      const maxGalaxyDist = Math.max(190, (galaxyLayout?.bounds?.radius || 40) * 4.4);
      cam.tDist = clamp(cam.tDist * factor, 2.0, maxGalaxyDist);

      if (ev.deltaY < 0 && cam.tDist < 3.6 && !galaxyDiving && galaxyLayout) {
        const hoveredStar = galaxyHoverPickId > 0 ? galaxyStarByPickId.get(galaxyHoverPickId) : null;
        if (hoveredStar) {
          diveIntoStar(hoveredStar);
          return;
        }
        let nearest = null;
        let bestD = 3.2;
        for (const s of galaxyLayout.stars) {
          const d = Math.hypot(s.pos[0] - cam.tTarget[0], s.pos[1] - cam.tTarget[1], s.pos[2] - cam.tTarget[2]);
          if (d < bestD) { bestD = d; nearest = s; }
        }
        if (nearest) diveIntoStar(nearest);
      }
      return;
    }

    const isMeshTopologyMode = currentMode === 'macro_formations' || currentMode === 'slice_morphology';
    const canZoomOutToGalaxy = Boolean(
      isMeshTopologyMode &&
      store.canEnterGalaxyView?.() &&
      store.panes.length <= 1 &&
      !sceneCtx.isHypothetical &&
      !currentEpochId,
    );
    const galaxyEnterDist = clamp((currentBounds?.radius || 8) * 5.2, 46, 86);
    const nextDist = cam.tDist * factor;
    if (canZoomOutToGalaxy && ev.deltaY > 0 && nextDist > galaxyEnterDist) {
      store.setScaleMode('galaxy');
      return;
    }
    cam.tDist = clamp(nextDist, 1.5, 135.0);
  }

  function onContextMenu(ev) {
    ev.preventDefault();
  }

  function onContextLost(ev) {
    ev.preventDefault();
    glContextOk = false;
    glFailureReason = 'webgl_context_lost';
    glFailureDetail = 'WebGL2 graphics context was lost.';
    if (rafId) {
      window.cancelAnimationFrame(rafId);
      rafId = 0;
    }
    if (onRenderStateChange) {
      onRenderStateChange({
        ok: false,
        reason: glFailureReason,
        detail: glFailureDetail,
        paneId,
      });
    }
  }

  function onContextRestored() {
    initWebGL();
    if (glContextOk) {
      resize();
      rebuildScene();
      if (!rafId && !isRenderBlocked()) {
        rafId = window.requestAnimationFrame(renderFrame);
      }
      if (onRenderStateChange) {
        onRenderStateChange({ ok: true, reason: null, detail: null, paneId });
      }
    } else if (onRenderStateChange) {
      onRenderStateChange({
        ok: false,
        reason: glFailureReason || 'shader_setup_failed',
        detail: glFailureDetail || 'WebGL2 context restoration failed.',
        paneId,
      });
    }
  }

  function onWindowInspectionKey(ev) {
    if (destroyed || store.activePaneId !== paneId) return;
    const tag = (document.activeElement?.tagName || '').toLowerCase();
    if (tag === 'input' || tag === 'textarea' || tag === 'select') return;
    if (ev.target === glCanvas) return;
    onInspectionKey(ev);
  }

  glCanvas.addEventListener('pointerdown', onPointerDown);
  glCanvas.addEventListener('pointermove', onPointerMove);
  glCanvas.addEventListener('pointerup', onPointerUp);
  glCanvas.addEventListener('pointercancel', onPointerCancel);
  glCanvas.addEventListener('keydown', onInspectionKey);
  window.addEventListener('keydown', onWindowInspectionKey);
  glCanvas.addEventListener('pointerleave', onPointerLeave);
  glCanvas.addEventListener('dblclick', onDoubleClick);
  glCanvas.addEventListener('wheel', onWheel, { passive: false });
  glCanvas.addEventListener('contextmenu', onContextMenu);
  glCanvas.addEventListener('webglcontextlost', onContextLost);
  glCanvas.addEventListener('webglcontextrestored', onContextRestored);





  function resize() {
    if (destroyed) return;
    if (isRenderBlocked()) {
      pendingResizeOnResume = true;
      return;
    }
    wakeRender();
    const rect = containerEl.getBoundingClientRect();
    cssW = Math.max(1, Math.round(rect.width || containerEl.clientWidth || 640));
    cssH = Math.max(1, Math.round(rect.height || containerEl.clientHeight || 420));
    dpr = Math.min(window.devicePixelRatio || 1, 2);

    const backingW = Math.max(1, Math.round(cssW * dpr));
    const backingH = Math.max(1, Math.round(cssH * dpr));
    const glResized = glCanvas.width !== backingW || glCanvas.height !== backingH;
    if (glResized) {
      glCanvas.width = backingW;
      glCanvas.height = backingH;
    }
    const hudResized = hudCanvas.width !== backingW || hudCanvas.height !== backingH;
    if (hudResized) {
      hudCanvas.width = backingW;
      hudCanvas.height = backingH;
    }
    if (glResized || !pickFbo) {
      allocatePickFbo(cssW, cssH);
    }
    pickDirty = true;

    if ((glResized || hudResized) && glContextOk && gl && !gl.isContextLost() && (sceneCtx.model || currentMode === 'galaxy_constellation')) {
      updateCameraMatrices(0.001);
      const timeSec = (performance.now() - startTs) * 0.001;
      renderWebGL(timeSec);
      renderHud();
    }
  }

  function scheduleResize() {
    if (destroyed) return;
    if (isRenderBlocked()) {
      pendingResizeOnResume = true;
      return;
    }
    if (typeof window !== 'undefined' && typeof window.requestAnimationFrame === 'function') {
      if (resizeRafId) return;
      resizeRafId = window.requestAnimationFrame(() => {
        resizeRafId = 0;
        resize();
      });
    } else {
      resize();
    }
  }

  let resizeObserver = null;
  if (typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => scheduleResize());
    resizeObserver.observe(containerEl);
  }

  function updateHover() {
    if (destroyed || !sceneCtx.model || !sceneCtx.slice) return;
    wakeRender();
    const hi = computeHighlightState(store.getState(), sceneCtx.model, sceneCtx.slice);
    for (const sl of shellSlices) {
      sl.targetVeil = hi.hoveredCommIds.has(sl.commId)
        ? 1.0
        : (hi.activeCommIds.has(sl.commId) ? 0.68 : 0.0);
    }
    for (const item of labelAnchors) {
      if (item.kind === 'formation') {
        const rec = store.registry.resolve(item.pickId);
        const cid = rec?.metadata?.communityId;
        if (cid) {
          item.isActive = hi.activeCommIds.has(cid);
          item.isMuted = Boolean(hi.hasFocus && !item.isActive);
        }
      } else if (item.kind === 'component') {
        const rec = store.registry.resolve(item.pickId);
        const sid = rec?.metadata?.shortId;
        if (sid) {
          item.isActive = hi.activeCompIds.has(sid);
          item.isMuted = Boolean(hi.hasFocus && !item.isActive && !hi.neighborCompIds.has(sid));
        }
      }
    }
  }

  let lastRebuildEpochToken = '';
  function rebuildSceneSignature() {
    const p = store.getPane(paneId);
    const activeViewKey = store.scaleMode === 'galaxy' ? 'galaxy' : (p?.representation || 'mesh');
    return [
      store.scaleMode,
      store.repoKey,
      store.model?.headSha || '',
      store.theme,
      p?.representation || '',
      p?.sliceId || '',
      p?.epochId || '',
      p?.fieldId || '',
      store.selectedRecord?.primitive_id || '',
      store.panes.length,
      store.constellation?.updatedAt || '',
      store.constellationFilter?.orgIds?.size || 0,
      store.constellationFilter?.repoKeys?.size || 0,
      store.constellationFilter?.query || '',
      store.constellationFilter?.onlyLive ? 1 : 0,
      store.constellationFilter?.onlyOpenTasks ? 1 : 0,
      store.getViewFilterSignature?.(activeViewKey) || '',
    ].join('|');
  }

  function update() {
    if (destroyed) return;
    wakeRender();
    const sig = rebuildSceneSignature();
    if (sig === lastRebuildEpochToken && gpuBuffers) return;
    lastRebuildEpochToken = sig;
    rebuildScene();
  }

  const unsubscribe = store.subscribe((_snap, meta) => {
    if (destroyed) return;
    const t = meta?.type || '';
    if (t === 'inspection_frames_changed' && meta.paneId === paneId) {
      syncInspectionPoses();
      return;
    }
    if (t === 'hover') {
      updateHover();
      return;
    }
    if (inspectionDrag && ['repo_loading', 'pane_updated', 'epoch_loaded'].includes(t)) {
      onPointerCancel();
    }
    if (
      t === 'repo_loaded' ||
      t === 'repo_hydrated' ||
      t === 'scale_mode_changed' ||
      t === 'constellation_updated' ||
      t === 'constellation_filter_changed' ||
      t === 'slice_added' ||
      t === 'slice_removed' ||
      t === 'reintegrated' ||
      t === 'pane_updated' ||
      t === 'pane_split' ||
      t === 'pane_closed' ||
      t === 'epoch_loading' ||
      t === 'epoch_unavailable' ||
      t === 'epoch_loaded' ||
      t === 'theme_changed' ||
      t === 'select' ||
      t === 'counterfactual_evaluated' ||
      t === 'view_filters_changed' ||
      t === 'sdlc_overlays_changed' ||
      t === 'sdlc_refreshed'
    ) {
      if ((t === 'constellation_updated' || t === 'constellation_filter_changed') && store.scaleMode !== 'galaxy') return;
      if (t === 'repo_hydrated' && store.scaleMode !== 'repo') return;
      if (t === 'view_filters_changed') {
        const activeViewKey = store.scaleMode === 'galaxy' ? 'galaxy' : (store.getPane(paneId)?.representation || 'mesh');
        if (meta?.viewKey && meta.viewKey !== activeViewKey) return;
      }
      lastRebuildEpochToken = rebuildSceneSignature();
      rebuildScene();
    }
  });


  if (glContextOk) {
    resize();
    rebuildScene();
    updateCameraMatrices(0.016);
    renderWebGL(0);
    renderHud();
    if (!isRenderBlocked()) {
      rafId = window.requestAnimationFrame(renderFrame);
    }
  }





  function snapCamera() {
    if (destroyed) return;
    cam.yaw = cam.tYaw;
    cam.pitch = cam.tPitch;
    cam.dist = cam.tDist;
    cam.target = [...cam.tTarget];
    cam.vYaw = 0;
    cam.vPitch = 0;
    cam.vDist = 0;
    cam.vTarget = [0, 0, 0];
    pickDirty = true;
    updateCameraMatrices(0.001);
    const timeSec = (performance.now() - startTs) * 0.001;
    renderWebGL(timeSec);
    renderHud();
  }

  function resetCamera() {
    flightOrigin = null;
    if (destroyed) return;
    applyAutoFrame(false);
  }

  function setCameraAngles(yaw, pitch, dist) {
    if (destroyed) return;
    if (Number.isFinite(yaw)) cam.tYaw = yaw;
    if (Number.isFinite(pitch)) cam.tPitch = clamp(pitch, -0.10, 1.555);
    if (Number.isFinite(dist)) cam.tDist = clamp(dist, 1.5, 260.0);
    notifyCameraPreset(null);
    pickDirty = true;
  }

  function focusGalaxyOrg(orgId) {
    if (destroyed || currentMode !== 'galaxy_constellation' || !galaxyLayout) return false;
    const gal = galaxyLayout.galaxies.find((g) => g.id === orgId || g.slug === orgId);
    if (!gal) return false;
    cam.tTarget = [...gal.center];
    cam.tDist = clamp(gal.radius * 2.85, 8.5, 36.0);
    notifyCameraPreset(null);
    return true;
  }

  function focusGalaxyStar(repoKey) {
    if (destroyed || currentMode !== 'galaxy_constellation' || !galaxyLayout) return false;
    const star = galaxyLayout.stars.find((s) => s.repoKey === repoKey || s.repository === repoKey);
    if (!star) return false;
    cam.tTarget = [...star.pos];
    cam.tDist = clamp(star.radius * 6.5, 5.2, 16.0);
    notifyCameraPreset(null);
    return true;
  }

  function focusPrimitiveById(primitiveId, { distFactor = 0.56 } = {}) {
    if (destroyed || !primitiveId) return false;
    const rec = store.registry.resolveById(primitiveId);
    if (!rec || !pickWorldPos.has(rec.pickId)) return false;
    const pos = pickWorldPos.get(rec.pickId);
    cam.tTarget = [pos[0], pos[1], pos[2]];
    cam.tDist = clamp(Math.min(cam.tDist, currentBounds.radius * 1.65) * distFactor, 3.0, 18.0);
    notifyCameraPreset(null);
    return true;
  }

  function getCameraPresets() {
    return getCameraPresetsForView(activeCameraViewKey());
  }

  function getActiveCameraPresetId() {
    return activeCameraPresetId;
  }

  function getCameraPose() {
    const [tx, ty, tz] = cam.target;
    return { yaw: cam.yaw, pitch: cam.pitch, dist: cam.dist, tx, ty, tz };
  }

  function restoreCameraPose(pose) {
    if (destroyed || !pose) return;
    const { yaw, pitch, dist, tx, ty, tz } = pose;
    if (![yaw, pitch, dist, tx, ty, tz].every(Number.isFinite) || dist <= 0) return;
    cam.tYaw = yaw;
    cam.tPitch = pitch;
    cam.tDist = dist;
    cam.tTarget = [tx, ty, tz];
    snapCamera();
  }


  function getGalaxyTarget(kind, id) {
    if (destroyed || currentMode !== 'galaxy_constellation' || !glContextOk || !galaxyLayout || !id) return null;
    const rect = glCanvas.getBoundingClientRect();
    const settled = Math.abs(cam.dist - cam.tDist) < 0.01 &&
      cam.target.every((x, i) => Math.abs(x - cam.tTarget[i]) < 0.01);
    if (kind === 'organization') {
      const box = hudHitBoxes.find(b => b.gal?.id === id);
      if (!box) return null;
      const x = box.x + box.w / 2;
      const y = box.y + box.h / 2;
      return { x: rect.left + x, y: rect.top + y, settled, org: box.gal.id,
        focused: box.gal.center.every((x, i) => x === cam.tTarget[i]),
        obscured: hitTestHud(x, y)?.box !== box };
    }
    if (kind !== 'repository') return null;
    const star = galaxyLayout.stars.find(s => s.repoKey === id);
    if (!star) return null;
    const point = projectPoint(star.pos, cam.viewProj, cssW, cssH);
    if (!point.visible) return null;
    return { x: rect.left + point.x, y: rect.top + point.y, settled, org: star.galaxyId,
      distance: cam.dist, hovered: galaxyStarByPickId.get(galaxyHoverPickId)?.repoKey === id,
      obscured: Boolean(hitTestHud(point.x, point.y)) };
  }

  function getMetrics() {
    return {
      fps: Number(fpsSmoothed.toFixed(1)),
      cameraPose: { yaw: cam.yaw, pitch: cam.pitch, dist: cam.dist, target: [...cam.target] },
      cameraPresetId: activeCameraPresetId,
      cameraFocusActive: Boolean(cameraFocusOrigin),
      mode: currentMode,
      representation: currentMode === 'galaxy_constellation' ? 'mesh' : sceneCtx.pane?.representation || 'mesh',
      visibleLabels: visibleLabelsCount,
      labelOverlapCount,
      glContextOk: Boolean(glContextOk && gl && !gl.isContextLost()),
      fallbackReason: glFailureReason,
      fallbackDetail: glFailureDetail,
      renderedPickIds: renderedPickIdSet.size,
      activeEpochId: currentEpochId,
    };
  }

  function destroy() {
    if (destroyed) return;
    destroyed = true;
    cancelPendingFrame();
    if (typeof document !== 'undefined' && typeof document.removeEventListener === 'function') {
      document.removeEventListener('visibilitychange', onVisibilityChange);
    }
    unsubscribe();
    if (resizeObserver) resizeObserver.disconnect();

    glCanvas.removeEventListener('pointerdown', onPointerDown);
    glCanvas.removeEventListener('pointermove', onPointerMove);
    glCanvas.removeEventListener('pointerup', onPointerUp);
    glCanvas.removeEventListener('pointercancel', onPointerCancel);
    glCanvas.removeEventListener('keydown', onInspectionKey);
    window.removeEventListener('keydown', onWindowInspectionKey);
    glCanvas.removeEventListener('pointerleave', onPointerLeave);
    glCanvas.removeEventListener('dblclick', onDoubleClick);
    glCanvas.removeEventListener('wheel', onWheel);
    glCanvas.removeEventListener('contextmenu', onContextMenu);
    glCanvas.removeEventListener('webglcontextlost', onContextLost);
    glCanvas.removeEventListener('webglcontextrestored', onContextRestored);

    if (store.hoveredSubject?.fromPaneId === paneId) {
      store.setHover(null);
    }

    if (gl && !gl.isContextLost()) {
      if (pickFbo) gl.deleteFramebuffer(pickFbo);
      if (pickTex) gl.deleteTexture(pickTex);
      if (pickDepth) gl.deleteRenderbuffer(pickDepth);
      if (gpuBuffers) {
        if (gpuBuffers.bgVao) gl.deleteVertexArray(gpuBuffers.bgVao);
        for (const key of ['solid', 'shell', 'ribbon', 'lines', 'pickShell', 'pickSolid', 'pickRibbon']) {
          const slot = gpuBuffers[key];
          if (slot) {
            if (slot.vao) gl.deleteVertexArray(slot.vao);
            if (slot.vbo) gl.deleteBuffer(slot.vbo);
          }
        }
      }
      if (programs) {
        for (const entry of Object.values(programs)) {
          if (entry?.prog) gl.deleteProgram(entry.prog);
        }
      }
      const loseExt = gl.getExtension('WEBGL_lose_context');
      if (loseExt) loseExt.loseContext();
    }

    selectionPulse.destroy();
    if (glCanvas.parentNode === containerEl) containerEl.removeChild(glCanvas);
    if (marker.parentNode === containerEl) containerEl.removeChild(marker);
    if (hudCanvas.parentNode === containerEl) containerEl.removeChild(hudCanvas);
  }

  function getResourceState() {
    const docHidden = Boolean(typeof document !== 'undefined' && document.hidden === true);
    return {
      paneId,
      running: rafId !== 0,
      suspended: Boolean(explicitlySuspended || docHidden),
      explicitlySuspended,
      documentHidden: docHidden,
      frameCount: renderedFrameCount,
      glContextOk: Boolean(glContextOk && gl && !gl.isContextLost()),
    };
  }

  return {
    update,
    updateHover,
    resize,
    setSuspended,
    getResourceState,
    snapCamera,
    resetCamera,
    setCameraAngles,
    applyCameraPreset,
    getCameraPresets,
    getActiveCameraPresetId,
    focusGalaxyOrg,
    focusGalaxyStar,
    focusPrimitiveById,
    flyCamera,
    browseTarget, activateTarget, clearTarget,
    returnFromFlight,
    getCameraPose,
    restoreCameraPose,
    canFocusComponent: (record) => Boolean(componentFocusAnchor(record)),
    focusComponent,
    hasComponentFocus: () => Boolean(cameraFocusOrigin),
    returnFromComponentFocus,
    getMetrics,
    getGalaxyTarget,
    destroy,
  };
}
