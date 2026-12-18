export const TOPOLOGY_LAYOUT_VERSION = 'darkmatter.topology-layout.v1';

export const EDGE_BASIS_WEIGHTS = Object.freeze({
  explicit_fk: 3.0,
  witnessed_effect: 3.0,
  validated_ref: 2.5,
  recorded_assertion: 1.4,
  inferred_ref: 0.7,
  potential_consequence: 0.4,
});

function cmpAscii(a, b) {
  const sa = String(a ?? '');
  const sb = String(b ?? '');
  return sa < sb ? -1 : (sa > sb ? 1 : 0);
}

function fnv1a32(str) {
  let h = 2166136261;
  for (let i = 0; i < str.length; i++) {
    h ^= str.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

function hashUnit(str) {
  return fnv1a32(str) / 4294967295;
}

function hashUnitSphere(key) {
  const u = hashUnit(key + ':u') * 2 - 1;
  const theta = hashUnit(key + ':t') * Math.PI * 2;
  const r = Math.sqrt(Math.max(0, 1 - u * u));
  return [r * Math.cos(theta), u, r * Math.sin(theta)];
}

function vecAdd(a, b) { return [a[0] + b[0], a[1] + b[1], a[2] + b[2]]; }
function vecSub(a, b) { return [a[0] - b[0], a[1] - b[1], a[2] - b[2]]; }
function vecScale(a, s) { return [a[0] * s, a[1] * s, a[2] * s]; }
function vecDot(a, b) { return a[0] * b[0] + a[1] * b[1] + a[2] * b[2]; }
function vecCross(a, b) {
  return [
    a[1] * b[2] - a[2] * b[1],
    a[2] * b[0] - a[0] * b[2],
    a[0] * b[1] - a[1] * b[0],
  ];
}
function vecLen(a) { return Math.hypot(a[0], a[1], a[2]); }
function vecNorm(a, fallback = [0, 1, 0]) {
  const l = Math.hypot(a[0], a[1], a[2]);
  if (l < 1e-9) return [...fallback];
  return [a[0] / l, a[1] / l, a[2] / l];
}

function edgeWeight(basis) {
  return EDGE_BASIS_WEIGHTS[basis] ?? 0.7;
}

function aggregateCoverage(entities) {
  if (!entities || entities.length === 0) return 'missing';
  let hasDenied = false;
  let hasTruncated = false;
  let hasPartial = false;
  let hasMissing = false;
  for (const e of entities) {
    const cov = String(e.coverage || 'observed').toLowerCase();
    if (cov === 'denied') hasDenied = true;
    else if (cov === 'truncated') hasTruncated = true;
    else if (cov === 'partial' || cov === 'stale') hasPartial = true;
    else if (cov === 'missing' || cov === 'excluded') hasMissing = true;
  }
  if (hasDenied) return 'partial';
  if (hasTruncated) return 'truncated';
  if (hasPartial) return 'partial';
  if (hasMissing) return 'missing';
  return 'observed';
}

function cleanLabelText(str, maxLen = 28) {
  const s = String(str || '').replace(/\s+/g, ' ').trim();
  if (!s) return 'Region';
  if (s.length <= maxLen) return s;
  return s.slice(0, maxLen - 1) + '…';
}

function extractPathPrefix(loc) {
  const s = String(loc || '').trim().replace(/^\/+|\/+$/g, '');
  if (!s || !s.includes('/')) return '';
  const parts = s.split('/').filter(Boolean);
  if (parts.length >= 2) {
    if (parts[0] === '.decapod') return 'Living Specs';
    return `${parts[0]}/${parts[1]}`;
  }
  return parts[0] || '';
}

function deriveHonestLabel(memberIds, entityById, degreeMap, groupingBasis, subComponentCount = 1) {
  if (groupingBasis === 'unlinked_observations') {
    return 'Unlinked Observations';
  }
  const members = memberIds.map((id) => entityById.get(id)).filter(Boolean);
  if (members.length === 0) return 'Empty Territory';


  if (groupingBasis === 'disconnected_component' && subComponentCount > 1) {
    const kindCounts = new Map();
    for (const m of members) {
      const k = m.key?.kind || 'record';
      kindCounts.set(k, (kindCounts.get(k) || 0) + 1);
    }
    const topKind = Array.from(kindCounts.entries()).sort((a, b) => (b[1] - a[1]) || cmpAscii(a[0], b[0]))[0]?.[0] || 'record';
    if (topKind === 'federation_node') return 'Federation Islands';
    if (topKind === 'task' || topKind === 'authoring_binding' || topKind === 'task_verification') {
      return 'Task & Custody';
    }
    return 'Detached Clusters';
  }


  const sortedByDeg = [...members].sort((a, b) => {
    const da = degreeMap.get(a.canonical_id) || 0;
    const db = degreeMap.get(b.canonical_id) || 0;
    const kindBoost = (ent) => {
      const k = ent.key?.kind || '';
      if (k === 'source_component') return 3.0;
      if (k === 'living_spec') return 2.2;
      if (k === 'agent') return 1.8;
      if (k === 'obligation' || k === 'decision') return 1.5;
      return 1.0;
    };
    const sa = (da + 0.5) * kindBoost(a);
    const sb = (db + 0.5) * kindBoost(b);
    if (Math.abs(sb - sa) > 1e-6) return sb - sa;
    return cmpAscii(a.canonical_id, b.canonical_id);
  });


  const prefixCounts = new Map();
  for (const m of members) {
    if (m.key?.kind === 'source_component') {
      const p = extractPathPrefix(m.label || m.provenance?.source_location);
      if (p) prefixCounts.set(p, (prefixCounts.get(p) || 0) + 1);
    }
  }
  const topPrefix = Array.from(prefixCounts.entries()).sort((a, b) => (b[1] - a[1]) || cmpAscii(a[0], b[0]))[0];
  const hub = sortedByDeg[0];
  if (hub && hub.key?.kind === 'source_component' && hub.label) {
    return cleanLabelText(hub.label, 26);
  }
  if (topPrefix && topPrefix[1] >= 2) {
    return cleanLabelText(topPrefix[0], 26);
  }
  if (hub && hub.key?.kind === 'agent' && hub.label) {
    return cleanLabelText(hub.label, 24);
  }
  if (hub && hub.label) {
    return cleanLabelText(hub.label, 26);
  }
  return cleanLabelText(hub?.key?.id || members[0].canonical_id, 24);
}





function computeTarjanSCCs(sortedIds, outAdj) {
  let index = 0;
  const indices = new Map();
  const lowlink = new Map();
  const onStack = new Set();
  const stack = [];
  const sccs = [];

  for (const root of sortedIds) {
    if (indices.has(root)) continue;
    const callStack = [{ v: root, edgeIdx: 0 }];
    indices.set(root, index);
    lowlink.set(root, index);
    index++;
    stack.push(root);
    onStack.add(root);

    while (callStack.length > 0) {
      const frame = callStack[callStack.length - 1];
      const v = frame.v;
      const neighbors = outAdj.get(v) || [];
      if (frame.edgeIdx < neighbors.length) {
        const w = neighbors[frame.edgeIdx++];
        if (!indices.has(w)) {
          indices.set(w, index);
          lowlink.set(w, index);
          index++;
          stack.push(w);
          onStack.add(w);
          callStack.push({ v: w, edgeIdx: 0 });
        } else if (onStack.has(w)) {
          lowlink.set(v, Math.min(lowlink.get(v), indices.get(w)));
        }
      } else {
        callStack.pop();
        if (callStack.length > 0) {
          const parent = callStack[callStack.length - 1].v;
          lowlink.set(parent, Math.min(lowlink.get(parent), lowlink.get(v)));
        }
        if (lowlink.get(v) === indices.get(v)) {
          const comp = [];
          while (true) {
            const w = stack.pop();
            onStack.delete(w);
            comp.push(w);
            if (w === v) break;
          }
          comp.sort(cmpAscii);
          const hasSelfLoop = comp.length === 1 && (outAdj.get(comp[0]) || []).includes(comp[0]);
          if (comp.length >= 2 || hasSelfLoop) {
            sccs.push({
              id: `scc:${comp[0]}`,
              members: comp,
            });
          }
        }
      }
    }
  }
  sccs.sort((a, b) => (b.members.length - a.members.length) || cmpAscii(a.id, b.id));
  return sccs;
}







export function computeCondensationDAGPotential(sortedIds, outAdj, inAdj, sccs) {
  const sccIdOf = new Map();
  const sccMembers = new Map();
  for (const scc of sccs || []) {
    sccMembers.set(scc.id, [...scc.members]);
    for (const m of scc.members) sccIdOf.set(m, scc.id);
  }
  for (const id of sortedIds) {
    if (!sccIdOf.has(id)) {
      const sid = `node:${id}`;
      sccIdOf.set(id, sid);
      sccMembers.set(sid, [id]);
    }
  }

  const dagNodes = Array.from(sccMembers.keys()).sort(cmpAscii);
  const dagOut = new Map(dagNodes.map((u) => [u, new Set()]));
  const dagIn = new Map(dagNodes.map((u) => [u, new Set()]));
  for (const u of sortedIds) {
    const su = sccIdOf.get(u);
    for (const v of outAdj.get(u) || []) {
      const sv = sccIdOf.get(v);
      if (sv && sv !== su) {
        dagOut.get(su).add(sv);
        dagIn.get(sv).add(su);
      }
    }
  }


  const inDeg = new Map();
  const queue = [];
  for (const u of dagNodes) {
    const d = dagIn.get(u).size;
    inDeg.set(u, d);
    if (d === 0) queue.push(u);
  }
  const topoOrder = [];
  let qHead = 0;
  while (qHead < queue.length) {
    const u = queue[qHead++];
    topoOrder.push(u);
    const nbrs = Array.from(dagOut.get(u)).sort(cmpAscii);
    for (const v of nbrs) {
      const nd = (inDeg.get(v) || 0) - 1;
      inDeg.set(v, nd);
      if (nd === 0) queue.push(v);
    }
  }

  if (topoOrder.length < dagNodes.length) {
    const seen = new Set(topoOrder);
    for (const u of dagNodes) if (!seen.has(u)) topoOrder.push(u);
  }

  const distFromSrc = new Map(dagNodes.map((u) => [u, 0]));
  for (const u of topoOrder) {
    const du = distFromSrc.get(u) || 0;
    for (const v of dagOut.get(u)) {
      if ((distFromSrc.get(v) || 0) < du + 1) distFromSrc.set(v, du + 1);
    }
  }

  const distToSink = new Map(dagNodes.map((u) => [u, 0]));
  for (let i = topoOrder.length - 1; i >= 0; i--) {
    const u = topoOrder[i];
    let best = 0;
    for (const v of dagOut.get(u)) {
      const cand = (distToSink.get(v) || 0) + 1;
      if (cand > best) best = cand;
    }
    distToSink.set(u, best);
  }

  let maxLayer = 0;
  const potentials = new Map();
  for (const u of dagNodes) {
    const f = distFromSrc.get(u) || 0;
    const b = distToSink.get(u) || 0;
    if (f + b > maxLayer) maxLayer = f + b;
    const phi = (f + b) > 0 ? (b - f) / (f + b) : 0;
    for (const m of sccMembers.get(u) || []) {
      potentials.set(m, Math.max(-1, Math.min(1, phi)));
    }
  }
  return { potentials, condensationLayers: maxLayer + 1 };
}








export function computeNormalizedLaplacianSpectral3D(nodeIds, weightedAdj, seedKey = 'lsym') {
  const sortedIds = Array.from(nodeIds || []).sort(cmpAscii);
  const n = sortedIds.length;
  const out = new Map();
  if (n === 0) return out;
  if (n === 1) {
    out.set(sortedIds[0], [0, 0, 0]);
    return out;
  }

  const idxOf = new Map(sortedIds.map((id, i) => [id, i]));
  const deg = new Float64Array(n);
  const edges = [];
  for (let i = 0; i < n; i++) {
    for (const nb of weightedAdj.get(sortedIds[i]) || []) {
      const j = idxOf.get(nb.to);
      if (j === undefined || j === i) continue;
      const w = Math.max(1e-6, Number(nb.w) || 1);
      deg[i] += w;
      if (j > i) edges.push([i, j, w]);
    }
  }

  const invSqrtD = new Float64Array(n);
  const sqrtD = new Float64Array(n);
  let v0NormSq = 0;
  let connectedCount = 0;
  for (let i = 0; i < n; i++) {
    if (deg[i] > 1e-9) {
      sqrtD[i] = Math.sqrt(deg[i]);
      invSqrtD[i] = 1.0 / sqrtD[i];
      v0NormSq += deg[i];
      connectedCount += 1;
    } else {
      sqrtD[i] = 0;
      invSqrtD[i] = 0;
    }
  }
  const v0 = new Float64Array(n);
  const v0Norm = Math.sqrt(v0NormSq);
  if (v0Norm > 1e-12) {
    for (let i = 0; i < n; i++) v0[i] = deg[i] > 1e-9 ? (sqrtD[i] / v0Norm) : 0;
  }

  const dot = (a, b) => {
    let s = 0;
    for (let i = 0; i < n; i++) s += a[i] * b[i];
    return s;
  };
  const normalize = (v) => {
    const nm = Math.sqrt(dot(v, v));
    if (nm < 1e-12) return false;
    for (let i = 0; i < n; i++) v[i] /= nm;
    return true;
  };
  const applyM = (x, y) => {

    for (let i = 0; i < n; i++) y[i] = deg[i] > 1e-9 ? x[i] : 0;
    for (let e = 0; e < edges.length; e++) {
      const i = edges[e][0], j = edges[e][1], w = edges[e][2];
      const nw = w * invSqrtD[i] * invSqrtD[j];
      y[i] += nw * x[j];
      y[j] += nw * x[i];
    }
  };

  const basis = v0Norm > 1e-12 ? [v0] : [];
  const dims = Math.min(3, Math.max(0, connectedCount - 1));
  const eigVecs = [];
  const tmp = new Float64Array(n);

  for (let k = 0; k < dims; k++) {
    const v = new Float64Array(n);
    for (let i = 0; i < n; i++) {
      v[i] = deg[i] > 1e-9 ? (hashUnit(`${seedKey}:ev${k}:${sortedIds[i]}`) * 2 - 1) : 0;
    }
    const orth = () => {
      for (const b of basis) {
        const proj = dot(v, b);
        for (let i = 0; i < n; i++) v[i] -= proj * b[i];
      }
      for (let i = 0; i < n; i++) {
        if (deg[i] <= 1e-9) v[i] = 0;
      }
    };
    orth();
    if (!normalize(v)) {
      let placedSeed = false;
      let seenConn = 0;
      for (let i = 0; i < n; i++) {
        if (deg[i] > 1e-9) {
          v[i] = (seenConn === k + 1 ? 1 : 0);
          if (v[i] !== 0) placedSeed = true;
          seenConn += 1;
        } else {
          v[i] = 0;
        }
      }
      if (!placedSeed) {
        for (let i = 0; i < n; i++) {
          if (deg[i] > 1e-9) { v[i] = 1; break; }
        }
      }
      orth();
      normalize(v);
    }
    for (let iter = 0; iter < 64; iter++) {
      applyM(v, tmp);
      for (let i = 0; i < n; i++) v[i] = tmp[i];
      orth();
      if (!normalize(v)) break;
    }


    for (let i = 0; i < n; i++) {
      if (Math.abs(v[i]) > 1e-5) {
        if (v[i] < 0) {
          for (let j = 0; j < n; j++) v[j] = -v[j];
        }
        break;
      }
    }
    basis.push(v);
    eigVecs.push(v);
  }

  for (let i = 0; i < n; i++) {
    const x = eigVecs[0] ? eigVecs[0][i] * invSqrtD[i] : 0;
    const y = eigVecs[1] ? eigVecs[1][i] * invSqrtD[i] : 0;
    const z = eigVecs[2] ? eigVecs[2][i] * invSqrtD[i] : 0;
    out.set(sortedIds[i], [
      Number.isFinite(x) ? x : 0,
      Number.isFinite(y) ? y : 0,
      Number.isFinite(z) ? z : 0,
    ]);
  }

  let sumSq = 0;
  for (const p of out.values()) sumSq += p[0] * p[0] + p[1] * p[1] + p[2] * p[2];
  const rms = connectedCount > 0 ? (Math.sqrt(sumSq / connectedCount) || 1) : 1;
  for (const [id, p] of out.entries()) {
    out.set(id, [p[0] / rms, p[1] / rms, p[2] / rms]);
  }
  return out;
}







function mat3Mul(A, B) {
  const C = [[0, 0, 0], [0, 0, 0], [0, 0, 0]];
  for (let i = 0; i < 3; i++) {
    for (let j = 0; j < 3; j++) {
      C[i][j] = A[i][0] * B[0][j] + A[i][1] * B[1][j] + A[i][2] * B[2][j];
    }
  }
  return C;
}

function mat3Transpose(A) {
  return [
    [A[0][0], A[1][0], A[2][0]],
    [A[0][1], A[1][1], A[2][1]],
    [A[0][2], A[1][2], A[2][2]],
  ];
}

function mat3Det(A) {
  return (
    A[0][0] * (A[1][1] * A[2][2] - A[1][2] * A[2][1])
    - A[0][1] * (A[1][0] * A[2][2] - A[1][2] * A[2][0])
    + A[0][2] * (A[1][0] * A[2][1] - A[1][1] * A[2][0])
  );
}

function mat3MulVec(A, v) {
  return [
    A[0][0] * v[0] + A[0][1] * v[1] + A[0][2] * v[2],
    A[1][0] * v[0] + A[1][1] * v[1] + A[1][2] * v[2],
    A[2][0] * v[0] + A[2][1] * v[1] + A[2][2] * v[2],
  ];
}

function isFiniteVec3(p) {
  return Array.isArray(p) && p.length >= 3
    && Number.isFinite(p[0]) && Number.isFinite(p[1]) && Number.isFinite(p[2]);
}

function isFiniteMat3(M) {
  if (!Array.isArray(M) || M.length !== 3) return false;
  for (let i = 0; i < 3; i++) {
    if (!Array.isArray(M[i]) || M[i].length !== 3) return false;
    for (let j = 0; j < 3; j++) {
      if (!Number.isFinite(M[i][j])) return false;
    }
  }
  return true;
}

function symmetric3x3Jacobi(S) {
  const I3 = [
    [1, 0, 0],
    [0, 1, 0],
    [0, 0, 1],
  ];
  if (!isFiniteMat3(S)) {
    return { values: [0, 0, 0], vectors: I3 };
  }
  const A = [
    [S[0][0], S[0][1], S[0][2]],
    [S[1][0], S[1][1], S[1][2]],
    [S[2][0], S[2][1], S[2][2]],
  ];
  const V = [
    [1, 0, 0],
    [0, 1, 0],
    [0, 0, 1],
  ];
  for (let sweep = 0; sweep < 24; sweep++) {
    let p = 0, q = 1;
    let maxOff = Math.abs(A[0][1]);
    if (Math.abs(A[0][2]) > maxOff) { maxOff = Math.abs(A[0][2]); p = 0; q = 2; }
    if (Math.abs(A[1][2]) > maxOff) { maxOff = Math.abs(A[1][2]); p = 1; q = 2; }
    if (!Number.isFinite(maxOff) || maxOff < 1e-13) break;
    const app = A[p][p], aqq = A[q][q], apq = A[p][q];
    if (!Number.isFinite(app) || !Number.isFinite(aqq) || !Number.isFinite(apq) || Math.abs(apq) < 1e-30) break;
    const tau = (aqq - app) / (2 * apq);
    if (!Number.isFinite(tau)) break;
    const t = tau >= 0 ? (1 / (tau + Math.sqrt(1 + tau * tau))) : (-1 / (-tau + Math.sqrt(1 + tau * tau)));
    if (!Number.isFinite(t)) break;
    const c = 1 / Math.sqrt(1 + t * t);
    const s = t * c;
    A[p][p] = app - t * apq;
    A[q][q] = aqq + t * apq;
    A[p][q] = 0;
    A[q][p] = 0;
    for (let r = 0; r < 3; r++) {
      if (r !== p && r !== q) {
        const arp = A[r][p], arq = A[r][q];
        A[r][p] = c * arp - s * arq;
        A[p][r] = A[r][p];
        A[r][q] = s * arp + c * arq;
        A[q][r] = A[r][q];
      }
      const vrp = V[r][p], vrq = V[r][q];
      V[r][p] = c * vrp - s * vrq;
      V[r][q] = s * vrp + c * vrq;
    }
  }
  const vals = [A[0][0], A[1][1], A[2][2]].map((v) => (Number.isFinite(v) ? v : 0));
  const order = [0, 1, 2].sort((a, b) => vals[b] - vals[a]);
  const sortedVals = order.map((k) => Math.max(0, vals[k]));
  const sortedV = [
    [V[0][order[0]], V[0][order[1]], V[0][order[2]]],
    [V[1][order[0]], V[1][order[1]], V[1][order[2]]],
    [V[2][order[0]], V[2][order[1]], V[2][order[2]]],
  ];
  if (!isFiniteMat3(sortedV)) {
    return { values: [0, 0, 0], vectors: I3 };
  }

  if (mat3Det(sortedV) < 0) {
    sortedV[0][2] = -sortedV[0][2];
    sortedV[1][2] = -sortedV[1][2];
    sortedV[2][2] = -sortedV[2][2];
  }
  return { values: sortedVals, vectors: sortedV };
}

export function alignLayoutProcrustes(prevPositions, nextPositions, sharedCanonicalIds = null) {
  const I3 = [[1, 0, 0], [0, 1, 0], [0, 0, 1]];
  const nextMap = nextPositions instanceof Map
    ? nextPositions
    : new Map(Object.entries(nextPositions || {}));
  const prevMap = prevPositions instanceof Map
    ? prevPositions
    : new Map(Object.entries(prevPositions || {}));

  const shared = (Array.isArray(sharedCanonicalIds)
    ? sharedCanonicalIds.filter((id) => prevMap.has(id) && nextMap.has(id) && isFiniteVec3(prevMap.get(id)) && isFiniteVec3(nextMap.get(id)))
    : Array.from(nextMap.keys()).filter((id) => prevMap.has(id) && isFiniteVec3(prevMap.get(id)) && isFiniteVec3(nextMap.get(id)))
  ).sort(cmpAscii);

  const cloneAll = () => {
    const m = new Map();
    for (const [id, p] of nextMap.entries()) {
      m.set(id, isFiniteVec3(p) ? [p[0], p[1], p[2]] : [0, 0, 0]);
    }
    return m;
  };

  if (shared.length === 0) {
    return {
      alignedPositions: cloneAll(),
      rotation: I3,
      translation: [0, 0, 0],
      detR: 1,
      sharedCount: 0,
      beforeRMS: 0,
      afterRMS: 0,
      residualRMS: 0,
    };
  }

  let muP = [0, 0, 0], muN = [0, 0, 0], beforeSq = 0;
  for (const id of shared) {
    const p = prevMap.get(id);
    const q = nextMap.get(id);
    muP[0] += p[0]; muP[1] += p[1]; muP[2] += p[2];
    muN[0] += q[0]; muN[1] += q[1]; muN[2] += q[2];
    const dx = p[0] - q[0], dy = p[1] - q[1], dz = p[2] - q[2];
    beforeSq += dx * dx + dy * dy + dz * dz;
  }
  muP = [muP[0] / shared.length, muP[1] / shared.length, muP[2] / shared.length];
  muN = [muN[0] / shared.length, muN[1] / shared.length, muN[2] / shared.length];
  const beforeRMS = Number.isFinite(beforeSq) ? Math.sqrt(Math.max(0, beforeSq) / shared.length) : 0;

  if (shared.length < 3) {
    const t = [muP[0] - muN[0], muP[1] - muN[1], muP[2] - muN[2]];
    const aligned = new Map();
    for (const [id, q] of nextMap.entries()) {
      aligned.set(id, isFiniteVec3(q) ? [q[0] + t[0], q[1] + t[1], q[2] + t[2]] : [t[0], t[1], t[2]]);
    }
    let afterSq = 0;
    for (const id of shared) {
      const p = prevMap.get(id), a = aligned.get(id);
      afterSq += (p[0] - a[0]) ** 2 + (p[1] - a[1]) ** 2 + (p[2] - a[2]) ** 2;
    }
    const rms = Number.isFinite(afterSq) ? Math.sqrt(Math.max(0, afterSq) / shared.length) : 0;
    return { alignedPositions: aligned, rotation: I3, translation: t, detR: 1, sharedCount: shared.length, beforeRMS, afterRMS: rms, residualRMS: rms };
  }


  const M = [[0, 0, 0], [0, 0, 0], [0, 0, 0]];
  for (const id of shared) {
    const p = prevMap.get(id);
    const q = nextMap.get(id);
    const px = p[0] - muP[0], py = p[1] - muP[1], pz = p[2] - muP[2];
    const qx = q[0] - muN[0], qy = q[1] - muN[1], qz = q[2] - muN[2];
    M[0][0] += px * qx; M[0][1] += px * qy; M[0][2] += px * qz;
    M[1][0] += py * qx; M[1][1] += py * qy; M[1][2] += py * qz;
    M[2][0] += pz * qx; M[2][1] += pz * qy; M[2][2] += pz * qz;
  }

  const MtM = mat3Mul(mat3Transpose(M), M);
  const { values: eigVals, vectors: V } = symmetric3x3Jacobi(MtM);
  const sigmas = eigVals.map((ev) => Math.sqrt(Math.max(0, ev)));

  let R;
  if (!Number.isFinite(sigmas[0]) || sigmas[0] <= 1e-8) {

    R = I3;
  } else {

    const vCol = (k) => [V[0][k], V[1][k], V[2][k]];
    const colsU = [];
    for (let k = 0; k < 3; k++) {
      if (sigmas[k] > 1e-8) {
        const mv = mat3MulVec(M, vCol(k));
        colsU.push([mv[0] / sigmas[k], mv[1] / sigmas[k], mv[2] / sigmas[k]]);
      } else {
        colsU.push(null);
      }
    }

    let u0 = colsU[0] ? vecNorm(colsU[0], [1, 0, 0]) : [1, 0, 0];
    let u1 = colsU[1];
    if (u1) {
      const d01 = vecDot(u1, u0);
      u1 = vecNorm([u1[0] - d01 * u0[0], u1[1] - d01 * u0[1], u1[2] - d01 * u0[2]], [0, 1, 0]);
    } else {
      const cand = Math.abs(u0[0]) < 0.8 ? [1, 0, 0] : [0, 1, 0];
      u1 = vecNorm(vecCross(u0, cand), [0, 1, 0]);
    }
    let u2 = colsU[2];
    if (u2) {
      const d02 = vecDot(u2, u0), d12 = vecDot(u2, u1);
      u2 = vecNorm([
        u2[0] - d02 * u0[0] - d12 * u1[0],
        u2[1] - d02 * u0[1] - d12 * u1[1],
        u2[2] - d02 * u0[2] - d12 * u1[2],
      ], vecCross(u0, u1));
    } else {
      u2 = vecNorm(vecCross(u0, u1), [0, 0, 1]);
    }

    let U = [
      [u0[0], u1[0], u2[0]],
      [u0[1], u1[1], u2[1]],
      [u0[2], u1[2], u2[2]],
    ];
    const Vt = mat3Transpose(V);
    R = mat3Mul(U, Vt);

    if (mat3Det(R) < 0) {
      U[0][2] = -U[0][2];
      U[1][2] = -U[1][2];
      U[2][2] = -U[2][2];
      R = mat3Mul(U, Vt);
    }
    if (!isFiniteMat3(R)) {
      R = I3;
    }
  }
  const detR = mat3Det(R);
  const RmuN = mat3MulVec(R, muN);
  const translation = [
    Number.isFinite(muP[0] - RmuN[0]) ? muP[0] - RmuN[0] : 0,
    Number.isFinite(muP[1] - RmuN[1]) ? muP[1] - RmuN[1] : 0,
    Number.isFinite(muP[2] - RmuN[2]) ? muP[2] - RmuN[2] : 0,
  ];

  const alignedPositions = new Map();
  for (const [id, q] of nextMap.entries()) {
    if (!isFiniteVec3(q)) {
      alignedPositions.set(id, [0, 0, 0]);
      continue;
    }
    const rq = mat3MulVec(R, q);
    alignedPositions.set(id, [
      Number.isFinite(rq[0] + translation[0]) ? rq[0] + translation[0] : 0,
      Number.isFinite(rq[1] + translation[1]) ? rq[1] + translation[1] : 0,
      Number.isFinite(rq[2] + translation[2]) ? rq[2] + translation[2] : 0,
    ]);
  }

  let afterSq = 0;
  for (const id of shared) {
    const p = prevMap.get(id);
    const a = alignedPositions.get(id);
    afterSq += (p[0] - a[0]) ** 2 + (p[1] - a[1]) ** 2 + (p[2] - a[2]) ** 2;
  }
  const afterRMS = Number.isFinite(afterSq) ? Math.sqrt(Math.max(0, afterSq) / shared.length) : 0;

  return {
    alignedPositions,
    rotation: R,
    translation,
    detR,
    sharedCount: shared.length,
    beforeRMS,
    afterRMS,
    residualRMS: afterRMS,
  };
}





function partitionWeightedCommunities(compIds, weightedAdj, targetMin = 2, targetMax = 7) {
  const n = compIds.length;
  if (n < 12) return [compIds];


  const nodeStrength = new Map();
  let twoM = 0;
  for (const id of compIds) {
    let s = 0;
    const nbrs = weightedAdj.get(id) || [];
    for (const nb of nbrs) s += nb.w;
    nodeStrength.set(id, s);
    twoM += s;
  }
  if (twoM <= 1e-9) return [compIds];


  const commOf = new Map();
  const commTot = new Map();
  for (const id of compIds) {
    commOf.set(id, id);
    commTot.set(id, nodeStrength.get(id) || 0);
  }


  const gamma = n > 60 ? 1.15 : 1.05;

  for (let pass = 0; pass < 14; pass++) {
    let moved = 0;
    for (const u of compIds) {
      const ki = nodeStrength.get(u) || 0;
      if (ki <= 0) continue;
      const curComm = commOf.get(u);
      commTot.set(curComm, (commTot.get(curComm) || 0) - ki);

      const weightToComm = new Map();
      for (const nb of weightedAdj.get(u) || []) {
        if (nb.to === u) continue;
        const c = commOf.get(nb.to);
        weightToComm.set(c, (weightToComm.get(c) || 0) + nb.w);
      }

      let bestComm = curComm;
      let bestGain = (weightToComm.get(curComm) || 0) - gamma * ((commTot.get(curComm) || 0) * ki) / twoM;

      const candidates = Array.from(weightToComm.keys()).sort(cmpAscii);
      for (const cand of candidates) {
        const kiIn = weightToComm.get(cand) || 0;
        const sigmaTot = commTot.get(cand) || 0;
        const gain = kiIn - gamma * (sigmaTot * ki) / twoM;
        if (gain > bestGain + 1e-9 || (Math.abs(gain - bestGain) <= 1e-9 && cmpAscii(cand, bestComm) < 0)) {
          bestGain = gain;
          bestComm = cand;
        }
      }

      commOf.set(u, bestComm);
      commTot.set(bestComm, (commTot.get(bestComm) || 0) + ki);
      if (bestComm !== curComm) moved++;
    }
    if (moved === 0) break;
  }


  const buckets = new Map();
  for (const id of compIds) {
    const c = commOf.get(id);
    if (!buckets.has(c)) buckets.set(c, []);
    buckets.get(c).push(id);
  }
  let groups = Array.from(buckets.values()).map((g) => g.sort(cmpAscii));


  const findGroupIdx = (id) => groups.findIndex((g) => g.includes(id));
  while (groups.length > targetMin) {
    groups.sort((a, b) => (b.length - a.length) || cmpAscii(a[0], b[0]));
    const smallestIdx = groups.length - 1;
    const smallest = groups[smallestIdx];
    if (smallest.length >= 5 && groups.length <= targetMax) break;

    let bestTarget = -1;
    let bestWeight = -1;
    const smallSet = new Set(smallest);
    for (let gi = 0; gi < groups.length - 1; gi++) {
      const targetSet = new Set(groups[gi]);
      let wSum = 0;
      for (const u of smallSet) {
        for (const nb of weightedAdj.get(u) || []) {
          if (targetSet.has(nb.to)) wSum += nb.w;
        }
      }
      if (wSum > bestWeight + 1e-9 || (Math.abs(wSum - bestWeight) <= 1e-9 && bestTarget >= 0 && groups[gi].length < groups[bestTarget].length)) {
        bestWeight = wSum;
        bestTarget = gi;
      }
    }
    if (bestTarget < 0) break;
    groups[bestTarget] = [...groups[bestTarget], ...smallest].sort(cmpAscii);
    groups.splice(smallestIdx, 1);
  }
  void findGroupIdx;


  if (groups.length === 1 && n >= 24) {
    const bisected = spectralBisectComponent(compIds, weightedAdj);
    if (bisected.length === 2 && bisected[0].length >= 5 && bisected[1].length >= 5) {
      groups = bisected;
    }
  }

  groups.sort((a, b) => (b.length - a.length) || cmpAscii(a[0], b[0]));
  return groups;
}

function spectralBisectComponent(compIds, weightedAdj) {
  const sortedIds = [...compIds].sort(cmpAscii);
  const n = sortedIds.length;
  const idxMap = new Map(sortedIds.map((id, i) => [id, i]));
  const deg = new Float64Array(n);
  for (let i = 0; i < n; i++) {
    let s = 0;
    for (const nb of weightedAdj.get(sortedIds[i]) || []) {
      if (idxMap.has(nb.to) && nb.to !== sortedIds[i]) s += nb.w;
    }
    deg[i] = Math.max(1e-6, s);
  }

  const v0 = new Float64Array(n);
  let n0 = 0;
  for (let i = 0; i < n; i++) { v0[i] = Math.sqrt(deg[i]); n0 += v0[i] * v0[i]; }
  n0 = Math.sqrt(n0) || 1;
  for (let i = 0; i < n; i++) v0[i] /= n0;

  let v = new Float64Array(n);
  for (let i = 0; i < n; i++) v[i] = hashUnit(sortedIds[i] + ':fiedler') - 0.5;
  for (let iter = 0; iter < 64; iter++) {

    let dot = 0;
    for (let i = 0; i < n; i++) dot += v[i] * v0[i];
    for (let i = 0; i < n; i++) v[i] -= dot * v0[i];

    const next = new Float64Array(n);
    for (let i = 0; i < n; i++) {
      let acc = 0.5 * v[i];
      const invSqrtDi = 1 / Math.sqrt(deg[i]);
      for (const nb of weightedAdj.get(sortedIds[i]) || []) {
        const j = idxMap.get(nb.to);
        if (j === undefined || j === i) continue;
        acc += 0.5 * nb.w * invSqrtDi / Math.sqrt(deg[j]) * v[j];
      }
      next[i] = acc;
    }
    let norm = 0;
    for (let i = 0; i < n; i++) norm += next[i] * next[i];
    norm = Math.sqrt(norm) || 1;
    for (let i = 0; i < n; i++) v[i] = next[i] / norm;
  }


  for (let i = 0; i < n; i++) {
    if (Math.abs(v[i]) > 1e-12) {
      if (v[i] < 0) {
        for (let j = 0; j < n; j++) v[j] = -v[j];
      }
      break;
    }
  }
  const order = sortedIds.map((id, i) => ({ id, val: v[i] })).sort((a, b) => (a.val - b.val) || cmpAscii(a.id, b.id));
  const split = Math.floor(n / 2);
  return [
    order.slice(0, split).map((o) => o.id).sort(cmpAscii),
    order.slice(split).map((o) => o.id).sort(cmpAscii),
  ];
}





export function compute3DCovarianceAxes(points, minRadius = 0.35) {
  if (!points || points.length === 0) {
    return {
      centroid: [0, 0, 0],
      axes: [[1, 0, 0], [0, 1, 0], [0, 0, 1]],
      radii: [minRadius, minRadius, minRadius],
    };
  }

  let cx = 0, cy = 0, cz = 0;
  for (const p of points) { cx += p[0]; cy += p[1]; cz += p[2]; }
  const n = points.length;
  cx /= n; cy /= n; cz /= n;


  let c00 = 0, c01 = 0, c02 = 0, c11 = 0, c12 = 0, c22 = 0;
  for (const p of points) {
    const dx = p[0] - cx, dy = p[1] - cy, dz = p[2] - cz;
    c00 += dx * dx; c01 += dx * dy; c02 += dx * dz;
    c11 += dy * dy; c12 += dy * dz; c22 += dz * dz;
  }
  const invN = 1 / Math.max(1, n);
  c00 *= invN; c01 *= invN; c02 *= invN;
  c11 *= invN; c12 *= invN; c22 *= invN;

  const matMul = (m, v) => [
    m[0] * v[0] + m[1] * v[1] + m[2] * v[2],
    m[1] * v[0] + m[3] * v[1] + m[4] * v[2],
    m[2] * v[0] + m[4] * v[1] + m[5] * v[2],
  ];


  const M1 = [c00 + 1e-5, c01, c02, c11 + 2e-5, c12, c22 + 3e-5];
  let e0 = vecNorm([1.0, 0.37, 0.19]);
  for (let k = 0; k < 24; k++) e0 = vecNorm(matMul(M1, e0), [1, 0, 0]);
  const lam0 = Math.max(0, vecDot(e0, matMul(M1, e0)));

  const M2 = [
    M1[0] - lam0 * e0[0] * e0[0],
    M1[1] - lam0 * e0[0] * e0[1],
    M1[2] - lam0 * e0[0] * e0[2],
    M1[3] - lam0 * e0[1] * e0[1],
    M1[4] - lam0 * e0[1] * e0[2],
    M1[5] - lam0 * e0[2] * e0[2],
  ];
  let e1 = vecNorm(Math.abs(e0[1]) < 0.8 ? vecCross(e0, [0, 1, 0]) : vecCross(e0, [1, 0, 0]));
  for (let k = 0; k < 24; k++) {
    let nxt = matMul(M2, e1);
    const d = vecDot(nxt, e0);
    nxt = vecSub(nxt, vecScale(e0, d));
    e1 = vecNorm(nxt, e1);
  }
  const e2 = vecNorm(vecCross(e0, e1), [0, 0, 1]);


  let r0 = 0, r1 = 0, r2 = 0;
  for (const p of points) {
    const d = [p[0] - cx, p[1] - cy, p[2] - cz];
    r0 = Math.max(r0, Math.abs(vecDot(d, e0)));
    r1 = Math.max(r1, Math.abs(vecDot(d, e1)));
    r2 = Math.max(r2, Math.abs(vecDot(d, e2)));
  }

  return {
    centroid: [cx, cy, cz],
    axes: [e0, e1, e2],
    radii: [
      Math.max(minRadius, r0 * 1.10 + 0.14),
      Math.max(minRadius * 0.82, r1 * 1.10 + 0.12),
      Math.max(minRadius * 0.82, r2 * 1.10 + 0.12),
    ],
  };
}





function computeShortestPathMatrix(ids, adjMap) {
  const n = ids.length;
  const idxOf = new Map(ids.map((id, i) => [id, i]));
  const dist = new Float32Array(n * n);
  dist.fill(n + 2);

  const queue = new Int32Array(n);
  for (let s = 0; s < n; s++) {
    dist[s * n + s] = 0;
    let head = 0;
    let tail = 0;
    queue[tail++] = s;
    while (head < tail) {
      const u = queue[head++];
      const du = dist[s * n + u];
      for (const nb of adjMap.get(ids[u]) || []) {
        const v = idxOf.get(nb.to);
        if (v === undefined) continue;
        if (dist[s * n + v] > du + 1) {
          dist[s * n + v] = du + 1;
          queue[tail++] = v;
        }
      }
    }
  }
  return dist;
}

function layoutSubgraphStress3D(ids, adjMap, directedFlow, sccByNode, targetRadius, regionAnchorSeed) {
  const n = ids.length;
  const pos = new Map();
  if (n === 0) return pos;
  if (n === 1) {
    pos.set(ids[0], [0, 0, 0]);
    return pos;
  }


  const sccGroups = new Map();
  for (const id of ids) {
    const scc = sccByNode.get(id);
    if (scc && scc.members.length >= 2) {
      if (!sccGroups.has(scc.id)) sccGroups.set(scc.id, []);
      sccGroups.get(scc.id).push(id);
    }
  }


  if (sccGroups.size === 1) {
    const [sccId, members] = Array.from(sccGroups.entries())[0];
    if (members.length === n) {
      const r = Math.max(0.45, targetRadius * 0.72);
      const tiltX = 0.42 + (hashUnit(sccId + ':tx') - 0.5) * 0.28;
      const tiltZ = -0.26 + (hashUnit(sccId + ':tz') - 0.5) * 0.24;
      const ctX = Math.cos(tiltX), stX = Math.sin(tiltX);
      const ctZ = Math.cos(tiltZ), stZ = Math.sin(tiltZ);
      members.forEach((id, k) => {
        const ang = (k / n) * Math.PI * 2;
        const x0 = Math.cos(ang) * r;
        const z0 = Math.sin(ang) * r;
        const y1 = -z0 * stX;
        const z1 = z0 * ctX;
        const x2 = x0 * ctZ - y1 * stZ;
        const y2 = x0 * stZ + y1 * ctZ;
        pos.set(id, [x2, y2, z1]);
      });
      return pos;
    }
  }


  const coords = new Array(n);
  const degreeLocal = new Float64Array(n);
  const idSet = new Set(ids);
  for (let i = 0; i < n; i++) {
    let d = 0;
    for (const nb of adjMap.get(ids[i]) || []) {
      if (idSet.has(nb.to) && nb.to !== ids[i]) d += nb.w;
    }
    degreeLocal[i] = d;
    const sp = hashUnitSphere(ids[i] + ':init:' + regionAnchorSeed);
    const flow = directedFlow.get(ids[i]) || 0;
    const rInit = d > 0 ? (0.45 + 0.55 / Math.sqrt(1 + d * 0.3)) : 0.85;
    coords[i] = [
      sp[0] * rInit * 0.8 + flow * 0.55,
      sp[1] * rInit * 0.65 + flow * 0.28,
      sp[2] * rInit * 0.8,
    ];
  }


  if (n <= 140) {
    const spDist = computeShortestPathMatrix(ids, adjMap);
    let maxFiniteD = 1;
    for (let i = 0; i < n * n; i++) {
      if (spDist[i] < n && spDist[i] > maxFiniteD) maxFiniteD = spDist[i];
    }
    const disconnectedDist = Math.min(maxFiniteD + 1.4, 4.5);
    const idealStep = targetRadius / Math.max(1.2, Math.min(maxFiniteD * 0.55, 3.2));

    const iterations = n <= 36 ? 44 : 26;
    for (let iter = 0; iter < iterations; iter++) {
      const next = new Array(n);
      for (let i = 0; i < n; i++) {
        let sx = 0, sy = 0, sz = 0, wSum = 0;
        const pi = coords[i];
        for (let j = 0; j < n; j++) {
          if (i === j) continue;
          const dGraph = spDist[i * n + j] < n ? spDist[i * n + j] : disconnectedDist;
          const dIdeal = dGraph * idealStep;
          const wij = 1.0 / (dIdeal * dIdeal + 0.04);
          const pj = coords[j];
          const dx = pi[0] - pj[0];
          const dy = pi[1] - pj[1];
          const dz = pi[2] - pj[2];
          const cur = Math.hypot(dx, dy, dz);
          if (cur > 1e-6) {
            const scale = dIdeal / cur;
            sx += wij * (pj[0] + dx * scale);
            sy += wij * (pj[1] + dy * scale);
            sz += wij * (pj[2] + dz * scale);
          } else {
            const eps = hashUnitSphere(ids[i] + ':' + ids[j]);
            sx += wij * (pj[0] + eps[0] * dIdeal);
            sy += wij * (pj[1] + eps[1] * dIdeal);
            sz += wij * (pj[2] + eps[2] * dIdeal);
          }
          wSum += wij;
        }

        const flow = directedFlow.get(ids[i]) || 0;
        const flowPull = 0.08 * wSum;
        sx += flowPull * (flow * targetRadius * 0.68);
        sy += flowPull * (flow * targetRadius * 0.24);
        wSum += flowPull;

        if (wSum > 0) {
          next[i] = [sx / wSum, sy / wSum, sz / wSum];
        } else {
          next[i] = pi;
        }
      }
      for (let i = 0; i < n; i++) coords[i] = next[i];
    }
  } else {

    const idxOf = new Map(ids.map((id, i) => [id, i]));
    for (let iter = 0; iter < 24; iter++) {
      const forces = Array.from({ length: n }, () => [0, 0, 0]);
      const step = 0.22 * (1 - iter / 30);
      for (let i = 0; i < n; i++) {
        for (const nb of adjMap.get(ids[i]) || []) {
          const j = idxOf.get(nb.to);
          if (j === undefined || j <= i) continue;
          const d = vecSub(coords[j], coords[i]);
          const dist = Math.max(0.05, vecLen(d));
          const ideal = 0.34;
          const f = (dist - ideal) * 0.22 * Math.min(2.5, nb.w);
          const dir = vecScale(d, f / dist);
          forces[i][0] += dir[0]; forces[i][1] += dir[1]; forces[i][2] += dir[2];
          forces[j][0] -= dir[0]; forces[j][1] -= dir[1]; forces[j][2] -= dir[2];
        }
      }
      for (let i = 0; i < n; i++) {
        coords[i][0] += forces[i][0] * step;
        coords[i][1] += forces[i][1] * step;
        coords[i][2] += forces[i][2] * step;
      }
    }
  }


  const idxOf = new Map(ids.map((id, i) => [id, i]));
  for (const [sccId, members] of sccGroups.entries()) {
    if (members.length < 3) continue;
    let mx = 0, my = 0, mz = 0;
    for (const id of members) {
      const p = coords[idxOf.get(id)];
      mx += p[0]; my += p[1]; mz += p[2];
    }
    mx /= members.length; my /= members.length; mz /= members.length;
    const ringR = Math.min(targetRadius * 0.52, Math.max(0.24, 0.14 * Math.sqrt(members.length)));
    const tilt = 0.48 + (hashUnit(sccId + ':tilt') - 0.5) * 0.3;
    const ct = Math.cos(tilt), st = Math.sin(tilt);
    members.forEach((id, k) => {
      const ang = (k / members.length) * Math.PI * 2;
      const rx = Math.cos(ang) * ringR;
      const rz = Math.sin(ang) * ringR;
      const cur = coords[idxOf.get(id)];
      const target = [mx + rx, my + rz * st, mz + rz * ct];
      coords[idxOf.get(id)] = [
        cur[0] * 0.22 + target[0] * 0.78,
        cur[1] * 0.22 + target[1] * 0.78,
        cur[2] * 0.22 + target[2] * 0.78,
      ];
    });
  }


  let cx = 0, cy = 0, cz = 0;
  for (const p of coords) { cx += p[0]; cy += p[1]; cz += p[2]; }
  cx /= n; cy /= n; cz /= n;
  let maxR = 0.001;
  for (const p of coords) {
    p[0] -= cx; p[1] -= cy; p[2] -= cz;
    const r = Math.hypot(p[0], p[1], p[2]);
    if (r > maxR) maxR = r;
  }
  const fitScale = maxR > targetRadius ? (targetRadius / maxR) : Math.min(1.35, targetRadius / Math.max(0.35, maxR));
  for (let i = 0; i < n; i++) {
    pos.set(ids[i], [
      coords[i][0] * fitScale,
      coords[i][1] * fitScale,
      coords[i][2] * fitScale,
    ]);
  }
  return pos;
}





export function computeTopologyLayout(scene) {
  const t0 = typeof performance !== 'undefined' ? performance.now() : Date.now();
  const rawEntities = Array.isArray(scene?.entities) ? scene.entities : [];
  const rawEdges = Array.isArray(scene?.edges) ? scene.edges : [];


  const entityMap = new Map();
  for (const e of rawEntities) {
    if (!e || !e.canonical_id) continue;
    if (!entityMap.has(e.canonical_id)) entityMap.set(e.canonical_id, e);
  }
  const sortedIds = Array.from(entityMap.keys()).sort(cmpAscii);
  const sortedEntities = sortedIds.map((id) => entityMap.get(id));

  const canonicalEdges = rawEdges
    .filter((ed) => ed && ed.from_canonical_id && ed.to_canonical_id)
    .map((ed) => ({
      edge_id: String(ed.edge_id || ''),
      from_canonical_id: String(ed.from_canonical_id),
      to_canonical_id: String(ed.to_canonical_id),
      edge_kind: String(ed.edge_kind || 'relation'),
      basis: String(ed.basis || 'inferred_ref'),
      in_cycle: Boolean(ed.in_cycle),
      raw: ed,
    }))
    .sort((a, b) =>
      cmpAscii(a.from_canonical_id, b.from_canonical_id)
      || cmpAscii(a.to_canonical_id, b.to_canonical_id)
      || cmpAscii(a.edge_kind, b.edge_kind)
      || cmpAscii(a.basis, b.basis)
      || cmpAscii(a.edge_id, b.edge_id)
    );

  const resolvedEdges = [];
  const unresolvedEdges = [];
  const outAdj = new Map(sortedIds.map((id) => [id, []]));
  const inAdj = new Map(sortedIds.map((id) => [id, []]));
  const weightedAdj = new Map(sortedIds.map((id) => [id, []]));
  const degreeMap = new Map(sortedIds.map((id) => [id, 0]));
  const selfLoopSet = new Set();

  for (const ed of canonicalEdges) {
    const hasFrom = entityMap.has(ed.from_canonical_id);
    const hasTo = entityMap.has(ed.to_canonical_id);
    if (!hasFrom || !hasTo) {
      unresolvedEdges.push(ed.raw);
      continue;
    }
    resolvedEdges.push(ed);
    outAdj.get(ed.from_canonical_id).push(ed.to_canonical_id);
    inAdj.get(ed.to_canonical_id).push(ed.from_canonical_id);
    if (ed.from_canonical_id === ed.to_canonical_id) {
      selfLoopSet.add(ed.from_canonical_id);
    } else {
      const w = edgeWeight(ed.basis);
      weightedAdj.get(ed.from_canonical_id).push({ to: ed.to_canonical_id, w, basis: ed.basis });
      weightedAdj.get(ed.to_canonical_id).push({ to: ed.from_canonical_id, w, basis: ed.basis });
    }
    degreeMap.set(ed.from_canonical_id, (degreeMap.get(ed.from_canonical_id) || 0) + 1);
    degreeMap.set(ed.to_canonical_id, (degreeMap.get(ed.to_canonical_id) || 0) + 1);
  }


  for (const id of sortedIds) {
    outAdj.get(id).sort(cmpAscii);
    inAdj.get(id).sort(cmpAscii);
    weightedAdj.get(id).sort((a, b) => cmpAscii(a.to, b.to) || (b.w - a.w));
  }

  if (sortedIds.length === 0) {
      return {
        version: TOPOLOGY_LAYOUT_VERSION,
        positions: new Map(),
        nodes: [],
        regions: [],
        neighborhoods: [],
        sccs: [],
        macroBundles: [],
        mesoBundles: [],
        resolvedEdges: [],
        unresolvedEdges,
        componentCount: 0,
        connectedComponentCount: 0,
        unlinkedCount: 0,
        bounds: { center: [0, 0, 0], radius: 3.0, connectedRadius: 2.5 },
        layoutMs: 0,
      };
  }


  const visited = new Set();
  const components = [];
  for (const id of sortedIds) {
    if (visited.has(id)) continue;
    const members = [];
    const queue = [id];
    visited.add(id);
    while (queue.length > 0) {
      const u = queue.shift();
      members.push(u);
      for (const nb of weightedAdj.get(u) || []) {
        if (!visited.has(nb.to)) {
          visited.add(nb.to);
          queue.push(nb.to);
        }
      }
    }
    members.sort(cmpAscii);
    const hasLink = members.length >= 2 || selfLoopSet.has(members[0]);
    components.push({
      id: `comp:${members[0]}`,
      members,
      isUnlinked: !hasLink,
    });
  }
  components.sort((a, b) => (b.members.length - a.members.length) || cmpAscii(a.id, b.id));


  const sccs = computeTarjanSCCs(sortedIds, outAdj);
  const sccByNode = new Map();
  for (const scc of sccs) {
    for (const id of scc.members) sccByNode.set(id, scc);
  }




  const { potentials: directedFlow, condensationLayers } = computeCondensationDAGPotential(sortedIds, outAdj, inAdj, sccs);


  const unlinkedIds = [];
  const connectedComps = [];
  for (const c of components) {
    if (c.isUnlinked) unlinkedIds.push(c.members[0]);
    else connectedComps.push(c);
  }

  const rawRegions = [];


  const smallComps = [];
  let directIslandCount = 0;
  for (const comp of connectedComps) {
    if (comp.members.length >= 14) {
      const comms = partitionWeightedCommunities(comp.members, weightedAdj, 2, 6);
      for (const commIds of comms) {
        rawRegions.push({
          groupingBasis: comms.length > 1 ? 'modularity_community' : 'connected_component',
          componentId: comp.id,
          memberIds: commIds,
          subComponents: [commIds],
          isPrimaryCore: comp === connectedComps[0],
        });
      }
    } else if (comp.members.length >= 5 && directIslandCount < 6) {

      directIslandCount++;
      rawRegions.push({
        groupingBasis: 'disconnected_component',
        componentId: comp.id,
        memberIds: comp.members,
        subComponents: [comp.members],
        isPrimaryCore: false,
      });
    } else {
      smallComps.push(comp);
    }
  }




  if (smallComps.length > 0 && smallComps.length <= 6) {
    for (const comp of smallComps) {
      rawRegions.push({
        groupingBasis: 'disconnected_component',
        componentId: comp.id,
        memberIds: comp.members,
        subComponents: [comp.members],
        isPrimaryCore: false,
      });
    }
  } else if (smallComps.length > 6) {
    const byDomain = new Map();
    for (const comp of smallComps) {
      const hasFed = comp.members.some((id) => entityMap.get(id)?.key?.kind === 'federation_node');
      const hasSrc = comp.members.some((id) => entityMap.get(id)?.key?.kind === 'source_component');
      const bucketKey = hasSrc ? 'source_islands' : (hasFed ? 'federation_islands' : 'task_islands');
      if (!byDomain.has(bucketKey)) byDomain.set(bucketKey, []);
      byDomain.get(bucketKey).push(comp);
    }
    const domainKeys = Array.from(byDomain.keys()).sort(cmpAscii);
    for (const dk of domainKeys) {
      const compsInDomain = byDomain.get(dk);
      const memberIds = compsInDomain.flatMap((c) => c.members).sort(cmpAscii);
      rawRegions.push({
        groupingBasis: 'disconnected_component',
        componentId: `island_group:${dk}`,
        memberIds,
        subComponents: compsInDomain.map((c) => c.members),
        isPrimaryCore: false,
      });
    }
  }

  if (unlinkedIds.length > 0) {
    unlinkedIds.sort(cmpAscii);
    rawRegions.push({
      groupingBasis: 'unlinked_observations',
      componentId: 'comp:unlinked',
      memberIds: unlinkedIds,
      subComponents: [unlinkedIds],
      isPrimaryCore: false,
      isUnlinked: true,
    });
  }


  const regions = rawRegions.map((rr) => {
    const membersSortedByHub = [...rr.memberIds].sort((a, b) => {
      const da = degreeMap.get(a) || 0;
      const db = degreeMap.get(b) || 0;
      if (db !== da) return db - da;
      return cmpAscii(a, b);
    });
    const anchorId = rr.isUnlinked ? 'unlinked_observations' : membersSortedByHub[0];
    const id = `region:${anchorId}`;
    const label = deriveHonestLabel(rr.memberIds, entityMap, degreeMap, rr.groupingBasis, rr.subComponents.length);
    const radius = rr.isUnlinked
      ? 0.72
      : Math.max(0.50, Math.min(1.48, 0.38 + 0.27 * Math.cbrt(rr.memberIds.length)));
    return {
      id,
      anchorId,
      label,
      groupingBasis: rr.groupingBasis,
      componentId: rr.componentId,
      isPrimaryCore: Boolean(rr.isPrimaryCore),
      isUnlinked: Boolean(rr.isUnlinked),
      subComponents: rr.subComponents,
      constituentIds: rr.memberIds,
      constituentCount: rr.memberIds.length,
      internalEdgeCount: 0,
      externalEdgeCount: 0,
      edgeBasisCounts: {},
      coverage: aggregateCoverage(rr.memberIds.map((mid) => entityMap.get(mid))),
      centroid: [0, 0, 0],
      radius,
      covAxes: null,
    };
  });


  regions.sort((a, b) => {
    if (a.isUnlinked !== b.isUnlinked) return a.isUnlinked ? 1 : -1;
    if (a.isPrimaryCore !== b.isPrimaryCore) return a.isPrimaryCore ? -1 : 1;
    if (b.constituentCount !== a.constituentCount) return b.constituentCount - a.constituentCount;
    return cmpAscii(a.id, b.id);
  });

  const regionOfNode = new Map();
  const regionById = new Map();
  for (const reg of regions) {
    regionById.set(reg.id, reg);
    for (const id of reg.constituentIds) regionOfNode.set(id, reg.id);
  }


  const interRegionWeights = new Map();
  for (const ed of resolvedEdges) {
    const rA = regionOfNode.get(ed.from_canonical_id);
    const rB = regionOfNode.get(ed.to_canonical_id);
    if (!rA || !rB) continue;
    const regA = regionById.get(rA);
    const regB = regionById.get(rB);
    if (rA === rB) {
      regA.internalEdgeCount++;
      regA.edgeBasisCounts[ed.basis] = (regA.edgeBasisCounts[ed.basis] || 0) + 1;
    } else {
      regA.externalEdgeCount++;
      regB.externalEdgeCount++;
      regA.edgeBasisCounts[ed.basis] = (regA.edgeBasisCounts[ed.basis] || 0) + 1;
      regB.edgeBasisCounts[ed.basis] = (regB.edgeBasisCounts[ed.basis] || 0) + 1;
      const pairKey = cmpAscii(rA, rB) < 0 ? `${rA}||${rB}` : `${rB}||${rA}`;
      interRegionWeights.set(pairKey, (interRegionWeights.get(pairKey) || 0) + edgeWeight(ed.basis));
    }
  }


  const coreRegions = regions.filter((r) => r.isPrimaryCore && !r.isUnlinked);
  const islandRegions = regions.filter((r) => !r.isPrimaryCore && !r.isUnlinked);
  const unlinkedRegion = regions.find((r) => r.isUnlinked) || null;


  let macroStressEnergy = 0;
  if (coreRegions.length === 1) {
    coreRegions[0].centroid = [0, 0.08, 0];
  } else if (coreRegions.length > 1) {
    const m = coreRegions.length;
    const coreIds = coreRegions.map((r) => r.id);
    const regAdj = new Map(coreRegions.map((r) => [r.id, []]));
    for (let i = 0; i < m; i++) {
      for (let j = i + 1; j < m; j++) {
        const a = coreRegions[i].id;
        const b = coreRegions[j].id;
        const pk = cmpAscii(a, b) < 0 ? `${a}||${b}` : `${b}||${a}`;
        const w = interRegionWeights.get(pk) || 0;
        if (w > 0) {
          regAdj.get(a).push({ to: b, w });
          regAdj.get(b).push({ to: a, w });
        }
      }
    }


    const spectralInit = computeNormalizedLaplacianSpectral3D(coreIds, regAdj, 'macro_lsym');
    const anchorPos = coreRegions.map((r) => {
      const sp = spectralInit.get(r.id) || [0, 0, 0];
      const dir = hashUnitSphere(r.anchorId + ':macro_core');
      return [
        sp[0] * 1.45 + dir[0] * 0.72,
        sp[1] * 0.92 + dir[1] * 0.45,
        sp[2] * 1.45 + dir[2] * 0.72,
      ];
    });
    const cur = anchorPos.map((p) => [...p]);


    const geoDist = computeShortestPathMatrix(coreIds, regAdj);
    const idealMat = new Float64Array(m * m);
    const weightMat = new Float64Array(m * m);
    for (let i = 0; i < m; i++) {
      for (let j = i + 1; j < m; j++) {
        const pk = cmpAscii(coreIds[i], coreIds[j]) < 0 ? `${coreIds[i]}||${coreIds[j]}` : `${coreIds[j]}||${coreIds[i]}`;
        const wEdge = interRegionWeights.get(pk) || 0;
        const hops = geoDist[i * m + j] < m ? geoDist[i * m + j] : 2.5;
        const minSep = (coreRegions[i].radius + coreRegions[j].radius) * 1.18;
        const dIdeal = wEdge > 0
          ? Math.max(minSep, minSep + 0.52 / Math.sqrt(1 + wEdge * 0.25))
          : minSep * (1.15 + 0.16 * hops);
        const wij = 1.0 / (dIdeal * dIdeal + 0.08);
        idealMat[i * m + j] = idealMat[j * m + i] = dIdeal;
        weightMat[i * m + j] = weightMat[j * m + i] = wij;
      }
    }


    for (let iter = 0; iter < 48; iter++) {
      const next = new Array(m);
      for (let i = 0; i < m; i++) {
        let sx = 0, sy = 0, sz = 0, wSum = 0;
        const pi = cur[i];
        for (let j = 0; j < m; j++) {
          if (i === j) continue;
          const pj = cur[j];
          const dIdeal = idealMat[i * m + j];
          const wij = weightMat[i * m + j];
          const dx = pi[0] - pj[0], dy = pi[1] - pj[1], dz = pi[2] - pj[2];
          let dist = Math.hypot(dx, dy, dz);
          if (dist < 1e-5) {
            const eps = hashUnitSphere(coreRegions[i].anchorId + ':' + coreRegions[j].anchorId);
            sx += wij * (pj[0] + eps[0] * dIdeal);
            sy += wij * (pj[1] + eps[1] * dIdeal);
            sz += wij * (pj[2] + eps[2] * dIdeal);
          } else {
            const minSep = (coreRegions[i].radius + coreRegions[j].radius) * 1.18;
            const targetD = dist < minSep ? Math.max(dIdeal, minSep) : dIdeal;
            const sc = targetD / dist;
            sx += wij * (pj[0] + dx * sc);
            sy += wij * (pj[1] + dy * sc);
            sz += wij * (pj[2] + dz * sc);
          }
          wSum += wij;
        }
        const anchorW = 0.08 * wSum;
        sx += anchorW * anchorPos[i][0];
        sy += anchorW * anchorPos[i][1];
        sz += anchorW * anchorPos[i][2];
        wSum += anchorW;
        next[i] = wSum > 0 ? [sx / wSum, sy / wSum, sz / wSum] : [...pi];
      }
      for (let i = 0; i < m; i++) cur[i] = next[i];
    }


    let stress = 0;
    for (let i = 0; i < m; i++) {
      for (let j = i + 1; j < m; j++) {
        const dist = vecLen(vecSub(cur[i], cur[j]));
        const diff = dist - idealMat[i * m + j];
        stress += weightMat[i * m + j] * diff * diff;
      }
    }
    macroStressEnergy = Math.round(stress * 10000) / 10000;


    let mx = 0, my = 0, mz = 0;
    for (const p of cur) { mx += p[0]; my += p[1]; mz += p[2]; }
    mx /= m; my /= m; mz /= m;
    for (let i = 0; i < m; i++) {
      coreRegions[i].centroid = [cur[i][0] - mx, cur[i][1] - my, cur[i][2] - mz];
    }
  }


  let coreExtent = 0;
  for (const r of coreRegions) {
    const ext = vecLen(r.centroid) + r.radius;
    if (ext > coreExtent) coreExtent = ext;
  }



  if (islandRegions.length > 0) {
    if (coreRegions.length === 0) {
      if (islandRegions.length === 1) {

        islandRegions[0].centroid = [0, 0.06, 0];
      } else {

        const avgR = islandRegions.reduce((s, r) => s + r.radius, 0) / islandRegions.length;
        const orbitR = islandRegions.length === 2
          ? Math.max(1.85, avgR * 1.95)
          : Math.max(2.1, avgR * (1.55 + 0.32 * islandRegions.length));
        islandRegions.forEach((reg, idx) => {
          const ang = (idx / islandRegions.length) * Math.PI * 2 + (hashUnit(reg.anchorId + ':isl') - 0.5) * 0.25;
          const elev = (hashUnit(reg.anchorId + ':el') - 0.5) * (islandRegions.length <= 2 ? 0.35 : 1.15);
          reg.centroid = [Math.cos(ang) * orbitR, elev, Math.sin(ang) * orbitR];
        });
      }
    } else {
      const baseOrbit = Math.max(2.15, coreExtent + 0.72);

      const islPos = islandRegions.map((reg, idx) => {
        const ang = hashUnit(reg.anchorId + ':az') * Math.PI * 2;
        const tierBoost = reg.subComponents.length > 1 ? 0.46 : (idx % 2 === 0 ? 0.0 : 0.28);
        const rOrbit = baseOrbit + reg.radius * 0.58 + tierBoost;
        const elev = (hashUnit(reg.anchorId + ':ey') - 0.5) * 1.45;
        return [Math.cos(ang) * rOrbit, elev, Math.sin(ang) * rOrbit];
      });
      for (let iter = 0; iter < 32; iter++) {
        for (let i = 0; i < islandRegions.length; i++) {
          for (let j = i + 1; j < islandRegions.length; j++) {
            const d = vecSub(islPos[j], islPos[i]);
            const dist = Math.max(0.05, vecLen(d));
            const minSep = (islandRegions[i].radius + islandRegions[j].radius) * 1.42;
            if (dist < minSep) {
              const push = (minSep - dist) * 0.45 / dist;
              islPos[i][0] -= d[0] * push; islPos[i][1] -= d[1] * push * 0.5; islPos[i][2] -= d[2] * push;
              islPos[j][0] += d[0] * push; islPos[j][1] += d[1] * push * 0.5; islPos[j][2] += d[2] * push;
            }
          }

          const distCore = vecLen(islPos[i]);
          const minCore = coreExtent + islandRegions[i].radius * 1.08 + 0.42;
          if (distCore < minCore && distCore > 1e-5) {
            const sc = minCore / distCore;
            islPos[i][0] *= sc; islPos[i][1] *= sc; islPos[i][2] *= sc;
          }
        }
      }
      islandRegions.forEach((reg, idx) => {
        reg.centroid = islPos[idx];
      });
    }
  }


  const positions = new Map();
  const neighborhoods = [];
  const neighborhoodOfNode = new Map();

  for (const reg of regions) {
    if (reg.isUnlinked) continue;

    if (reg.subComponents.length > 1) {

      const subs = [...reg.subComponents].sort((a, b) => (b.length - a.length) || cmpAscii(a[0], b[0]));
      const subCount = subs.length;
      const spreadR = Math.max(0.75, reg.radius * 0.92);


      const nbBucketCount = Math.min(6, Math.max(2, Math.ceil(subCount / 14)));
      const nbBuckets = Array.from({ length: nbBucketCount }, () => []);

      subs.forEach((compMembers, cIdx) => {

        const y = 1 - (2 * (cIdx + 0.5)) / Math.max(1, subCount);
        const rSlice = Math.sqrt(Math.max(0, 1 - y * y));
        const phi = cIdx * 2.3999632297 + hashUnit(reg.anchorId + ':sat') * Math.PI * 2;
        const shellR = spreadR * (0.42 + 0.58 * Math.cbrt((cIdx + 1) / subCount));
        const subCenter = [
          reg.centroid[0] + Math.cos(phi) * rSlice * shellR,
          reg.centroid[1] + y * shellR * 0.65,
          reg.centroid[2] + Math.sin(phi) * rSlice * shellR,
        ];

        const localPos = layoutSubgraphStress3D(compMembers, weightedAdj, directedFlow, sccByNode, 0.16, compMembers[0]);
        for (const id of compMembers) {
          const lp = localPos.get(id) || [0, 0, 0];
          positions.set(id, [subCenter[0] + lp[0], subCenter[1] + lp[1], subCenter[2] + lp[2]]);
        }
        nbBuckets[cIdx % nbBucketCount].push(...compMembers);
      });

      nbBuckets.forEach((bIds, bIdx) => {
        if (bIds.length === 0) return;
        bIds.sort(cmpAscii);
        const nbId = `nb:${reg.anchorId}:${bIdx}`;
        const pts = bIds.map((id) => positions.get(id));
        const cov = compute3DCovarianceAxes(pts, 0.24);
        neighborhoods.push({
          id: nbId,
          regionId: reg.id,
          label: deriveHonestLabel(bIds, entityMap, degreeMap, 'disconnected_component', 1),
          groupingBasis: 'disconnected_island',
          constituentIds: bIds,
          constituentCount: bIds.length,
          centroid: cov.centroid,
          covAxes: cov,
          coverage: aggregateCoverage(bIds.map((mid) => entityMap.get(mid))),
        });
        for (const id of bIds) neighborhoodOfNode.set(id, nbId);
      });
    } else {

      const localPos = layoutSubgraphStress3D(
        reg.constituentIds,
        weightedAdj,
        directedFlow,
        sccByNode,
        reg.radius * 0.92,
        reg.anchorId,
      );
      for (const id of reg.constituentIds) {
        const lp = localPos.get(id) || [0, 0, 0];
        positions.set(id, [
          reg.centroid[0] + lp[0],
          reg.centroid[1] + lp[1],
          reg.centroid[2] + lp[2],
        ]);
      }


      const nbGroups = buildMesoNeighborhoods(reg.constituentIds, weightedAdj, sccByNode, degreeMap);
      nbGroups.forEach((grp) => {
        const nbAnchor = [...grp.members].sort((a, b) => ((degreeMap.get(b) || 0) - (degreeMap.get(a) || 0)) || cmpAscii(a, b))[0];
        const nbId = `nb:${reg.anchorId}:${nbAnchor}`;
        const pts = grp.members.map((id) => positions.get(id));
        const cov = compute3DCovarianceAxes(pts, 0.22);
        neighborhoods.push({
          id: nbId,
          regionId: reg.id,
          label: deriveHonestLabel(grp.members, entityMap, degreeMap, grp.basis, 1),
          groupingBasis: grp.basis,
          constituentIds: grp.members,
          constituentCount: grp.members.length,
          centroid: cov.centroid,
          covAxes: cov,
          coverage: aggregateCoverage(grp.members.map((mid) => entityMap.get(mid))),
        });
        for (const id of grp.members) neighborhoodOfNode.set(id, nbId);
      });
    }
  }


  let connectedMaxR = 2.0;
  for (const [id, p] of positions.entries()) {
    void id;
    const r = Math.hypot(p[0], p[2]);
    if (r > connectedMaxR) connectedMaxR = r;
  }


  if (unlinkedRegion) {
    const uIds = unlinkedRegion.constituentIds;
    const innerR = Math.max(2.95, connectedMaxR + 0.68);
    const outerR = innerR + 0.78;

    const byKind = new Map();
    for (const id of uIds) {
      const k = entityMap.get(id)?.key?.kind || 'other';
      if (!byKind.has(k)) byKind.set(k, []);
      byKind.get(k).push(id);
    }
    const kindEntries = Array.from(byKind.entries()).sort((a, b) => (b[1].length - a[1].length) || cmpAscii(a[0], b[0]));
    let cursor = 0;
    const totalU = uIds.length;
    for (const [kind, kIds] of kindEntries) {
      const nbId = `nb:unlinked:${kind}`;
      const pts = [];
      for (let i = 0; i < kIds.length; i++) {
        const id = kIds[i];
        const frac = (cursor + 0.5) / Math.max(1, totalU);
        cursor++;
        const ang = frac * Math.PI * 2;
        const radialBand = innerR + hashUnit(id + ':ur') * (outerR - innerR);
        const yWave = Math.sin(ang * 2.0) * 0.24 + (hashUnit(id + ':uy') - 0.5) * 0.42 - 0.65;
        const pt = [Math.cos(ang) * radialBand, yWave, Math.sin(ang) * radialBand];
        positions.set(id, pt);
        pts.push(pt);
      }
      const cov = compute3DCovarianceAxes(pts, 0.28);
      neighborhoods.push({
        id: nbId,
        regionId: unlinkedRegion.id,
        label: `Unlinked ${kind.replace(/_/g, ' ')}`,
        groupingBasis: 'unlinked_observations',
        constituentIds: kIds,
        constituentCount: kIds.length,
        centroid: cov.centroid,
        covAxes: cov,
        coverage: aggregateCoverage(kIds.map((mid) => entityMap.get(mid))),
      });
      for (const id of kIds) neighborhoodOfNode.set(id, nbId);
    }

    unlinkedRegion.centroid = [innerR * 0.78, -0.65, innerR * 0.62];
    unlinkedRegion.radius = outerR;
  }


  for (const reg of regions) {
    const pts = reg.constituentIds.map((id) => positions.get(id)).filter(Boolean);
    const cov = compute3DCovarianceAxes(pts, 0.36);
    reg.covAxes = cov;
    if (!reg.isUnlinked) {
      reg.centroid = cov.centroid;
      reg.radius = Math.max(cov.radii[0], cov.radii[1], cov.radii[2]);
    }
  }


  const macroBundleMap = new Map();
  const mesoBundleMap = new Map();

  for (const ed of resolvedEdges) {
    const pA = positions.get(ed.from_canonical_id);
    const pB = positions.get(ed.to_canonical_id);
    if (!pA || !pB) continue;

    const rA = regionOfNode.get(ed.from_canonical_id);
    const rB = regionOfNode.get(ed.to_canonical_id);
    const isSccEdge = Boolean(
      sccByNode.has(ed.from_canonical_id)
      && sccByNode.get(ed.from_canonical_id) === sccByNode.get(ed.to_canonical_id)
    );

    if (rA && rB && rA !== rB) {
      const key = `${rA}||${rB}||${ed.basis}||${isSccEdge ? '1' : '0'}`;
      let b = macroBundleMap.get(key);
      if (!b) {
        b = {
          bundleId: `mb:${rA}:${rB}:${ed.basis}:${isSccEdge ? 'cyc' : 'dir'}`,
          fromRegionId: rA,
          toRegionId: rB,
          basis: ed.basis,
          inCycle: isSccEdge,
          edgeIds: [],
          edges: [],
          sumFrom: [0, 0, 0],
          sumTo: [0, 0, 0],
        };
        macroBundleMap.set(key, b);
      }
      b.edgeIds.push(ed.edge_id);
      b.edges.push(ed);
      b.sumFrom[0] += pA[0]; b.sumFrom[1] += pA[1]; b.sumFrom[2] += pA[2];
      b.sumTo[0] += pB[0]; b.sumTo[1] += pB[1]; b.sumTo[2] += pB[2];
    }

    const nA = neighborhoodOfNode.get(ed.from_canonical_id);
    const nB = neighborhoodOfNode.get(ed.to_canonical_id);
    if (nA && nB && nA !== nB) {
      const key = `${nA}||${nB}||${ed.basis}||${isSccEdge ? '1' : '0'}`;
      let b = mesoBundleMap.get(key);
      if (!b) {
        b = {
          bundleId: `nb_edge:${nA}:${nB}:${ed.basis}:${isSccEdge ? 'cyc' : 'dir'}`,
          fromNeighborhoodId: nA,
          toNeighborhoodId: nB,
          fromRegionId: rA,
          toRegionId: rB,
          basis: ed.basis,
          inCycle: isSccEdge,
          edgeIds: [],
          edges: [],
          sumFrom: [0, 0, 0],
          sumTo: [0, 0, 0],
        };
        mesoBundleMap.set(key, b);
      }
      b.edgeIds.push(ed.edge_id);
      b.edges.push(ed);
      b.sumFrom[0] += pA[0]; b.sumFrom[1] += pA[1]; b.sumFrom[2] += pA[2];
      b.sumTo[0] += pB[0]; b.sumTo[1] += pB[1]; b.sumTo[2] += pB[2];
    }
  }

  const basisOrder = ['explicit_fk', 'witnessed_effect', 'validated_ref', 'recorded_assertion', 'inferred_ref', 'potential_consequence'];
  function finalizeBundle(raw, p0, p1) {
    const diff = vecSub(p1, p0);
    const dist = Math.max(0.05, vecLen(diff));
    const mid = vecScale(vecAdd(p0, p1), 0.5);
    const dirNorm = vecScale(diff, 1 / dist);
    const upRef = Math.abs(dirNorm[1]) < 0.85 ? [0, 1, 0] : [1, 0, 0];
    const side = vecNorm(vecCross(dirNorm, upRef));
    const archDir = vecNorm(vecCross(side, dirNorm));
    const bIdx = Math.max(0, basisOrder.indexOf(raw.basis));
    const braidOffset = (bIdx - 2.2) * Math.min(0.14, dist * 0.055);
    const archAmt = Math.min(0.75, dist * 0.24) + (raw.inCycle ? 0.18 : 0);

    const c1 = [
      p0[0] + diff[0] * 0.32 + archDir[0] * archAmt + side[0] * braidOffset + mid[0] * 0.06,
      p0[1] + diff[1] * 0.32 + archDir[1] * archAmt + side[1] * braidOffset + mid[1] * 0.06,
      p0[2] + diff[2] * 0.32 + archDir[2] * archAmt + side[2] * braidOffset + mid[2] * 0.06,
    ];
    const c2 = [
      p0[0] + diff[0] * 0.68 + archDir[0] * archAmt + side[0] * braidOffset + mid[0] * 0.06,
      p0[1] + diff[1] * 0.68 + archDir[1] * archAmt + side[1] * braidOffset + mid[1] * 0.06,
      p0[2] + diff[2] * 0.68 + archDir[2] * archAmt + side[2] * braidOffset + mid[2] * 0.06,
    ];
    return {
      bundleId: raw.bundleId,
      fromRegionId: raw.fromRegionId,
      toRegionId: raw.toRegionId,
      fromNeighborhoodId: raw.fromNeighborhoodId || null,
      toNeighborhoodId: raw.toNeighborhoodId || null,
      basis: raw.basis,
      inCycle: raw.inCycle,
      edgeIds: raw.edgeIds,
      edgeCount: raw.edgeIds.length,
      representativeEdge: raw.edges[0]?.raw || null,
      controlPoints: [p0, c1, c2, p1],
    };
  }

  const macroBundles = Array.from(macroBundleMap.values())
    .sort((a, b) => (b.edgeIds.length - a.edgeIds.length) || cmpAscii(a.bundleId, b.bundleId))
    .map((b) => {
      const rA = regionById.get(b.fromRegionId);
      const rB = regionById.get(b.toRegionId);
      const cnt = Math.max(1, b.edgeIds.length);
      const avgFrom = [b.sumFrom[0] / cnt, b.sumFrom[1] / cnt, b.sumFrom[2] / cnt];
      const avgTo = [b.sumTo[0] / cnt, b.sumTo[1] / cnt, b.sumTo[2] / cnt];

      const p0 = rA ? vecAdd(vecScale(rA.centroid, 0.55), vecScale(avgFrom, 0.45)) : avgFrom;
      const p1 = rB ? vecAdd(vecScale(rB.centroid, 0.55), vecScale(avgTo, 0.45)) : avgTo;
      return finalizeBundle(b, p0, p1);
    });

  const nbById = new Map(neighborhoods.map((nb) => [nb.id, nb]));
  const mesoBundles = Array.from(mesoBundleMap.values())
    .sort((a, b) => (b.edgeIds.length - a.edgeIds.length) || cmpAscii(a.bundleId, b.bundleId))
    .map((b) => {
      const nA = nbById.get(b.fromNeighborhoodId);
      const nB = nbById.get(b.toNeighborhoodId);
      const cnt = Math.max(1, b.edgeIds.length);
      const avgFrom = [b.sumFrom[0] / cnt, b.sumFrom[1] / cnt, b.sumFrom[2] / cnt];
      const avgTo = [b.sumTo[0] / cnt, b.sumTo[1] / cnt, b.sumTo[2] / cnt];
      const p0 = nA ? vecAdd(vecScale(nA.centroid, 0.4), vecScale(avgFrom, 0.6)) : avgFrom;
      const p1 = nB ? vecAdd(vecScale(nB.centroid, 0.4), vecScale(avgTo, 0.6)) : avgTo;
      return finalizeBundle(b, p0, p1);
    });


  const nodes = sortedEntities.map((entity) => {
    const cid = entity.canonical_id;
    const pos = positions.get(cid) || [0, 0, 0];
    const regId = regionOfNode.get(cid) || null;
    const nbId = neighborhoodOfNode.get(cid) || null;
    const reg = regId ? regionById.get(regId) : null;
    const scc = sccByNode.get(cid) || null;
    const deg = degreeMap.get(cid) || 0;
    return {
      canonicalId: cid,
      entity,
      pos,
      degree: deg,
      topoFlow: directedFlow.get(cid) || 0,
      potential: directedFlow.get(cid) || 0,
      regionId: regId,
      neighborhoodId: nbId,
      componentId: reg?.componentId || null,
      isUnlinked: Boolean(reg?.isUnlinked),
      sccId: scc ? scc.id : null,
      sccSize: scc ? scc.members.length : 0,
      inTopologicalCycle: Boolean(scc),
    };
  });


  let allMaxR = connectedMaxR;
  for (const p of positions.values()) {
    const r = Math.hypot(p[0], p[1], p[2]);
    if (r > allMaxR) allMaxR = r;
  }

  const t1 = typeof performance !== 'undefined' ? performance.now() : Date.now();

  return {
    version: TOPOLOGY_LAYOUT_VERSION,
    positions,
    potentials: directedFlow,
    nodes,
    regions,
    neighborhoods,
    sccs,
    macroBundles,
    mesoBundles,
    resolvedEdges: resolvedEdges.map((e) => e.raw),
    unresolvedEdges,
    componentCount: components.length,
    connectedComponentCount: connectedComps.length,
    unlinkedCount: unlinkedIds.length,
    diagnostics: {
      macroStressEnergy,
      condensationLayers,
      sccCount: sccs.length,
    },
    bounds: {
      center: [0, 0, 0],
      radius: Math.max(2.2, allMaxR),
      connectedRadius: Math.max(1.8, connectedMaxR),
    },
    layoutMs: Math.round((t1 - t0) * 100) / 100,
  };
}

function buildMesoNeighborhoods(memberIds, weightedAdj, sccByNode, degreeMap) {
  if (memberIds.length <= 7) {
    const hasScc = memberIds.some((id) => sccByNode.has(id));
    return [{ members: [...memberIds].sort(cmpAscii), basis: hasScc ? 'scc_cycle_ring' : 'local_hub_neighborhood' }];
  }
  const memberSet = new Set(memberIds);
  const assigned = new Set();
  const groups = [];


  const localSccs = new Map();
  for (const id of memberIds) {
    const scc = sccByNode.get(id);
    if (scc && scc.members.length >= 3) {
      if (!localSccs.has(scc.id)) localSccs.set(scc.id, []);
      localSccs.get(scc.id).push(id);
    }
  }
  for (const [, sMembers] of Array.from(localSccs.entries()).sort((a, b) => cmpAscii(a[0], b[0]))) {
    if (sMembers.length >= 3) {
      sMembers.sort(cmpAscii);
      groups.push({ members: sMembers, basis: 'scc_cycle_ring' });
      for (const id of sMembers) assigned.add(id);
    }
  }


  const remaining = memberIds.filter((id) => !assigned.has(id)).sort((a, b) => {
    const da = degreeMap.get(a) || 0;
    const db = degreeMap.get(b) || 0;
    return (db - da) || cmpAscii(a, b);
  });

  const targetCount = Math.max(2, Math.min(5, Math.ceil(remaining.length / 8)));
  const seeds = [];
  for (const cand of remaining) {
    if (seeds.length >= targetCount) break;

    const adjToSeed = (weightedAdj.get(cand) || []).some((nb) => seeds.includes(nb.to));
    if (!adjToSeed || seeds.length === 0) seeds.push(cand);
  }
  for (const cand of remaining) {
    if (seeds.length >= targetCount) break;
    if (!seeds.includes(cand)) seeds.push(cand);
  }

  if (seeds.length === 0) return groups;


  const owner = new Map();
  const queue = [];
  for (const s of seeds) {
    owner.set(s, s);
    queue.push(s);
  }
  while (queue.length > 0) {
    const u = queue.shift();
    const own = owner.get(u);
    for (const nb of weightedAdj.get(u) || []) {
      if (!memberSet.has(nb.to) || assigned.has(nb.to) || owner.has(nb.to)) continue;
      owner.set(nb.to, own);
      queue.push(nb.to);
    }
  }
  for (const id of remaining) {
    if (!owner.has(id)) owner.set(id, seeds[0]);
  }

  const bySeed = new Map(seeds.map((s) => [s, []]));
  for (const id of remaining) {
    bySeed.get(owner.get(id)).push(id);
  }
  for (const s of seeds) {
    const list = bySeed.get(s);
    if (list && list.length > 0) {
      list.sort(cmpAscii);
      groups.push({ members: list, basis: 'local_hub_neighborhood' });
    }
  }
  return groups;
}









export const GOVERNANCE_EXCLUDED_KINDS = Object.freeze(new Set(['source_component']));

export function filterGovernanceOnlyScene(scene) {
  const rawEntities = Array.isArray(scene?.entities) ? scene.entities : [];
  const rawEdges = Array.isArray(scene?.edges) ? scene.edges : [];
  const keptEntities = [];
  const keptIds = new Set();
  for (const e of rawEntities) {
    if (!e || !e.canonical_id) continue;
    const kind = String(e.key?.kind || '');
    if (GOVERNANCE_EXCLUDED_KINDS.has(kind)) continue;
    keptEntities.push(e);
    keptIds.add(e.canonical_id);
  }
  const keptEdges = rawEdges.filter(
    (ed) => ed && keptIds.has(ed.from_canonical_id) && keptIds.has(ed.to_canonical_id),
  );
  return {
    ...(scene || {}),
    entities: keptEntities,
    edges: keptEdges,
  };
}

export function computeGovernanceTopologyLayout(scene, { prevPositions = null } = {}) {
  const govScene = filterGovernanceOnlyScene(scene);
  const layout = computeTopologyLayout(govScene);


  let procrustes = null;
  if (prevPositions && prevPositions.size >= 3 && layout.positions.size >= 3) {
    const aligned = alignLayoutProcrustes(prevPositions, layout.positions);
    if (aligned && aligned.sharedCount >= 3 && aligned.alignedPositions) {
      procrustes = aligned;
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
      for (const [cid, p] of aligned.alignedPositions.entries()) {
        layout.positions.set(cid, p);
      }
      for (const nd of layout.nodes) {
        const p = layout.positions.get(nd.canonicalId);
        if (p) nd.pos = p;
      }
      for (const reg of layout.regions || []) {
        const pts = (reg.constituentIds || []).map((id) => layout.positions.get(id)).filter(Boolean);
        const cov = compute3DCovarianceAxes(pts, 0.36);
        reg.covAxes = cov;
        if (!reg.isUnlinked) {
          reg.centroid = cov.centroid;
          reg.radius = Math.max(cov.radii[0], cov.radii[1], cov.radii[2]);
        } else if (Array.isArray(reg.centroid)) {
          reg.centroid = transformPt(reg.centroid);
        }
      }
      for (const nb of layout.neighborhoods || []) {
        if (Array.isArray(nb.centroid)) nb.centroid = transformPt(nb.centroid);
        if (nb.covAxes) {
          if (Array.isArray(nb.covAxes.centroid)) nb.covAxes.centroid = transformPt(nb.covAxes.centroid);
          if (Array.isArray(nb.covAxes.axes)) nb.covAxes.axes = nb.covAxes.axes.map(rotateVec);
        }
      }
      for (const bundle of [...(layout.macroBundles || []), ...(layout.mesoBundles || [])]) {
        if (Array.isArray(bundle.controlPoints)) {
          bundle.controlPoints = bundle.controlPoints.map(transformPt);
        }
      }
    }
  }



  const governancePotential = new Map(layout.potentials || []);
  let minPsi = Infinity;
  let maxPsi = -Infinity;
  for (const v of governancePotential.values()) {
    if (v < minPsi) minPsi = v;
    if (v > maxPsi) maxPsi = v;
  }
  const entityMap = new Map(govScene.entities.map((e) => [e.canonical_id, e]));
  const workstreams = (layout.regions || []).map((reg) => {
    let taskCount = 0;
    let verifiedCount = 0;
    let blockedCount = 0;
    let leaseCount = 0;
    let decisionCount = 0;
    let specCount = 0;
    for (const cid of reg.constituentIds || []) {
      const e = entityMap.get(cid);
      if (!e) continue;
      const k = String(e.key?.kind || '');
      const st = String(e.epistemic_state || '').toLowerCase();
      if (k === 'task') taskCount++;
      if (k === 'authoring_binding' && st !== 'retired') leaseCount++;
      if (k === 'decision' || k === 'decision_session' || k === 'approval') decisionCount++;
      if (k === 'spec_doc' || k === 'living_spec' || k === 'obligation') specCount++;
      if (st === 'verified') verifiedCount++;
      if (st === 'blocked' || st === 'failed' || st === 'contradictory' || st === 'mismatched_fence') blockedCount++;
    }
    return {
      ...reg,
      workstreamMeta: {
        taskCount,
        verifiedCount,
        blockedCount,
        leaseCount,
        decisionCount,
        specCount,
      },
    };
  });

  return {
    ...layout,
    manifoldDomain: 'governance',
    governancePotential,
    workstreams,
    procrustes,
    diagnostics: {
      ...(layout.diagnostics || {}),
      governancePotentialSpan: Number.isFinite(maxPsi - minPsi) ? Math.round((maxPsi - minPsi) * 1000) / 1000 : 0,
      workstreamCount: workstreams.filter((w) => !w.isUnlinked).length,
    },
  };
}
