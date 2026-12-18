export const REASONING_SCHEMA_VERSION = 'darkmatter.reasoning_result.v1';
export const REASONING_MAX_DEPTH = 8;
export const REASONING_MAX_NODES = 16;
export const REASONING_MAX_HOPS = 3;
export const REASONING_ELEVATION_LIFT = 0.32;
export const REASONING_RECEDE_ALPHA = 0.16;

export const REASONING_OPERATORS = Object.freeze([
  Object.freeze({ op: 'union', glyph: '∪', label: 'Union', arity: 2, title: 'Combine two spatial sets (A ∪ B)' }),
  Object.freeze({ op: 'intersect', glyph: '∩', label: 'Intersect', arity: 2, title: 'Keep modules in both sets (A ∩ B)' }),
  Object.freeze({ op: 'difference', glyph: '\\', label: 'Exclude', arity: 2, title: 'Subtract right set from left (A \\ B)' }),
  Object.freeze({ op: 'compare', glyph: 'Δ', label: 'Compare', arity: 2, title: '3-way spatial Venn and induced subgraph diff (A Δ B)' }),
  Object.freeze({ op: 'project', glyph: 'π', label: 'Project', arity: 1, title: 'Project across verified Code / Governance / Spacetime bindings (π)' }),
  Object.freeze({ op: 'decompose', glyph: '⊞', label: 'Decompose', arity: 1, title: 'Exact disjoint partition with 100% constituent conservation (⊞)' }),
]);

export const REASONING_VENN_COLORS = Object.freeze({
  both: Object.freeze({ dark: [0.96, 0.85, 0.48], light: [0.82, 0.65, 0.18], label: 'A ∩ B' }),
  only_left: Object.freeze({ dark: [0.52, 0.85, 0.94], light: [0.16, 0.56, 0.68], label: 'A \\ B' }),
  only_right: Object.freeze({ dark: [0.92, 0.58, 0.28], light: [0.78, 0.42, 0.12], label: 'B \\ A' }),
  matched: Object.freeze({ dark: [0.90, 0.78, 0.48], light: [0.74, 0.56, 0.18], label: 'Matched' }),
  unprojected: Object.freeze({ dark: [0.78, 0.46, 0.30], light: [0.68, 0.34, 0.18], label: 'Unprojected' }),
});

export const REASONING_PARTITION_PALETTE = Object.freeze([
  Object.freeze({ dark: [0.88, 0.74, 0.42], light: [0.72, 0.54, 0.18] }),
  Object.freeze({ dark: [0.46, 0.80, 0.86], light: [0.18, 0.54, 0.64] }),
  Object.freeze({ dark: [0.44, 0.78, 0.58], light: [0.22, 0.56, 0.38] }),
  Object.freeze({ dark: [0.86, 0.54, 0.32], light: [0.74, 0.38, 0.16] }),
  Object.freeze({ dark: [0.70, 0.58, 0.88], light: [0.48, 0.36, 0.70] }),
  Object.freeze({ dark: [0.76, 0.78, 0.84], light: [0.46, 0.50, 0.56] }),
]);

const VALID_FOUR_REALITY = new Set([
  'intended_unobserved',
  'observed_unproven',
  'proven_stale',
  'potential_untouched',
  'verified_current',
  'unobserved_knowledge_boundary',
]);

const VALID_METRICS = new Set([
  'cb_dir',
  'cb_undir',
  'instability',
  'ca',
  'ce',
  'in_scc',
  'sdp_violating',
  'bytes',
]);

const VALID_CMP = new Set(['>=', '<=', '>', '<', '==']);
const VALID_PROJECT_TARGETS = new Set(['governance', 'code', 'spacetime']);
const VALID_DECOMPOSE_AXES = new Set(['layer', 'scc_vs_acyclic', 'four_reality', 'instability_band', 'language']);
const VALID_CHANGE_KINDS = new Set(['added', 'modified', 'removed']);

function dedupSorted(arr, lower = false) {
  const seen = new Set();
  const out = [];
  for (const raw of Array.isArray(arr) ? arr : []) {
    const s = lower ? String(raw || '').trim().toLowerCase() : String(raw || '').trim();
    if (!s || seen.has(s)) continue;
    seen.add(s);
    out.push(s);
  }
  out.sort();
  return out;
}

function round6(v) {
  if (!Number.isFinite(v)) return 0;
  const r = Math.round(v * 1e6) / 1e6;
  return r === 0 ? 0 : r;
}

function shortId(cid) {
  const s = String(cid || '');
  const idx = s.lastIndexOf('::');
  return idx >= 0 && idx + 2 < s.length ? s.slice(idx + 2) : s;
}

export function formatFourRealityName(st) {
  switch (st) {
    case 'verified_current': return 'Verified Current';
    case 'observed_unproven': return 'Observed Unproven';
    case 'proven_stale': return 'Proven Stale';
    case 'intended_unobserved': return 'Intended Unobserved';
    case 'potential_untouched': return 'Potential Untouched';
    case 'unobserved_knowledge_boundary': return 'Knowledge Boundary';
    default: return String(st || 'unknown');
  }
}




export function createAtom(op, params = {}) {
  const kind = String(op || '').trim().toLowerCase();
  switch (kind) {
    case 'entity':
      return normalizeReasoningExpr({ op: 'entity', ids: Array.isArray(params.ids) ? params.ids : (params.id ? [params.id] : []) });
    case 'region':
      return normalizeReasoningExpr({
        op: 'region',
        region_id: params.region_id || params.regionId || '',
        layer: params.layer || '',
        path_prefix: params.path_prefix || params.pathPrefix || '',
      });
    case 'neighborhood':
      return normalizeReasoningExpr({
        op: 'neighborhood',
        seed_ids: Array.isArray(params.seed_ids || params.seedIds)
          ? (params.seed_ids || params.seedIds)
          : (params.seed ? [params.seed] : []),
        direction: params.direction || 'both',
        hops: Math.max(1, Math.min(REASONING_MAX_HOPS, Number(params.hops || 1) || 1)),
        stratum: params.stratum || '',
      });
    case 'governed_by':
      return normalizeReasoningExpr({
        op: 'governed_by',
        governance_ref: params.governance_ref || params.governanceRef || 'any_bound',
      });
    case 'four_reality':
      return normalizeReasoningExpr({
        op: 'four_reality',
        state: params.state || 'observed_unproven',
      });
    case 'revision_delta':
      return normalizeReasoningExpr({
        op: 'revision_delta',
        compare_rev: params.compare_rev || params.compareRev || '',
        change_kinds: Array.isArray(params.change_kinds || params.changeKinds)
          ? (params.change_kinds || params.changeKinds)
          : ['added', 'modified', 'removed'],
      });
    case 'metric_filter': {
      const metric = String(params.metric || 'cb_dir').trim().toLowerCase();
      const cmp = String(params.cmp || params.comparator || ((metric === 'in_scc' || metric === 'sdp_violating') ? '==' : '>=')).trim();
      const value = params.value !== undefined && params.value !== null
        ? Number(params.value)
        : ((metric === 'in_scc' || metric === 'sdp_violating') ? 1 : 0);
      return normalizeReasoningExpr({
        op: 'metric_filter',
        metric,
        cmp,
        value,
        stratum: params.stratum || '',
      });
    }
    default:
      throw new Error(`Unknown reasoning atom: ${op}`);
  }
}

export function normalizeReasoningExpr(expr) {
  if (!expr || typeof expr !== 'object') return null;
  let op = String(expr.op || '').trim().toLowerCase();
  let cmp = String(expr.cmp || expr.comparator || expr.metric_op || '').trim();
  if (expr.type) {
    const t = String(expr.type).trim().toLowerCase();
    if (t === 'metric_filter' && !cmp && VALID_CMP.has(op)) {
      cmp = op;
      op = 'metric_filter';
    } else if (!op) {
      op = t;
    }
  }

  const out = { op };
  if (Array.isArray(expr.ids) && expr.ids.length > 0) out.ids = dedupSorted(expr.ids);
  if (expr.region_id) out.region_id = String(expr.region_id).trim();
  if (expr.layer) out.layer = String(expr.layer).trim();
  if (expr.path_prefix) out.path_prefix = String(expr.path_prefix).trim();
  if (Array.isArray(expr.seed_ids) && expr.seed_ids.length > 0) out.seed_ids = dedupSorted(expr.seed_ids);
  if (expr.direction) out.direction = String(expr.direction).trim().toLowerCase();
  if (Number.isFinite(Number(expr.hops)) && Number(expr.hops) > 0) out.hops = Math.trunc(Number(expr.hops));
  if (expr.stratum) out.stratum = String(expr.stratum).trim().toLowerCase();
  if (expr.governance_ref) out.governance_ref = String(expr.governance_ref).trim();
  if (expr.state) out.state = String(expr.state).trim().toLowerCase();
  if (expr.compare_rev) out.compare_rev = String(expr.compare_rev).trim();
  if (Array.isArray(expr.change_kinds) && expr.change_kinds.length > 0) out.change_kinds = dedupSorted(expr.change_kinds, true);
  if (expr.metric) out.metric = String(expr.metric).trim().toLowerCase();
  if (cmp) out.cmp = cmp;
  if (expr.value !== undefined && expr.value !== null) {
    const numVal = Number(expr.value);
    out.value = Number.isFinite(numVal) ? round6(numVal) : numVal;
  }
  if (expr.target) out.target = String(expr.target).trim().toLowerCase();
  if (expr.axis) out.axis = String(expr.axis).trim().toLowerCase();

  let rawKids = null;
  if (Array.isArray(expr.children) && expr.children.length > 0) {
    rawKids = expr.children;
  } else if (expr.left && expr.right) {
    rawKids = [expr.left, expr.right];
  } else if (expr.child) {
    rawKids = [expr.child];
  } else if (expr.left) {
    rawKids = [expr.left];
  }
  if (rawKids) {
    out.children = rawKids.map((k) => normalizeReasoningExpr(k));
  }
  return out;
}

export function validateReasoningExpr(expr) {
  const norm = normalizeReasoningExpr(expr);
  if (!norm || !norm.op) return { ok: false, nodes: 0, depth: 0, error: 'Missing reasoning expression.' };

  let totalNodes = 0;
  let maxDepth = 0;

  function walk(n, depth) {
    if (!n || typeof n !== 'object') return 'Malformed AST node.';
    totalNodes += 1;
    if (totalNodes > REASONING_MAX_NODES) {
      return `Reasoning expression exceeds node budget (${totalNodes} > ${REASONING_MAX_NODES}).`;
    }
    if (depth > REASONING_MAX_DEPTH) {
      return `Reasoning expression exceeds max depth (${depth} > ${REASONING_MAX_DEPTH}).`;
    }
    if (depth > maxDepth) maxDepth = depth;

    const kids = Array.isArray(n.children) ? n.children : [];
    switch (n.op) {
      case 'entity':
        return kids.length === 0 ? '' : 'entity atom must not have children.';
      case 'region':
        if (kids.length > 0) return 'region atom must not have children.';
        return (n.region_id || n.layer || n.path_prefix) ? '' : 'region atom requires region_id, layer, or path_prefix.';
      case 'neighborhood': {
        if (kids.length > 0) return 'neighborhood atom must not have children.';
        if (!Array.isArray(n.seed_ids) || n.seed_ids.length === 0) return 'neighborhood requires seed_ids.';
        const dir = n.direction || 'both';
        if (!['upstream', 'downstream', 'both'].includes(dir)) return `Invalid neighborhood direction: ${dir}`;
        const hops = n.hops || 1;
        if (hops < 1 || hops > REASONING_MAX_HOPS) return `neighborhood hops ${hops} out of bounds [1..${REASONING_MAX_HOPS}].`;
        if (n.stratum && n.stratum !== 'code_graph' && n.stratum !== 'full_graph') return `Invalid stratum: ${n.stratum}`;
        return '';
      }
      case 'governed_by':
        return kids.length === 0 ? '' : 'governed_by atom must not have children.';
      case 'four_reality':
        if (kids.length > 0) return 'four_reality atom must not have children.';
        return VALID_FOUR_REALITY.has(n.state) ? '' : `Invalid four_reality state: ${n.state}`;
      case 'revision_delta':
        if (kids.length > 0) return 'revision_delta atom must not have children.';
        for (const ck of n.change_kinds || []) {
          if (!VALID_CHANGE_KINDS.has(ck)) return `Invalid change_kind: ${ck}`;
        }
        return '';
      case 'metric_filter': {
        if (kids.length > 0) return 'metric_filter atom must not have children.';
        if (!VALID_METRICS.has(n.metric)) return `Invalid metric: ${n.metric}`;
        const cmp = n.cmp || ((n.metric === 'in_scc' || n.metric === 'sdp_violating') ? '==' : '');
        if (!VALID_CMP.has(cmp)) return `Invalid comparator: ${n.cmp}`;
        if (n.value !== undefined) {
          if (typeof n.value !== 'number' || !Number.isFinite(n.value)) {
            return `metric_filter ${n.metric} value must be a finite number.`;
          }
        } else if (n.metric !== 'in_scc' && n.metric !== 'sdp_violating') {
          return `metric_filter ${n.metric} requires value.`;
        }
        if (n.stratum && n.stratum !== 'code_graph' && n.stratum !== 'full_graph') return `Invalid stratum: ${n.stratum}`;
        return '';
      }
      case 'union':
      case 'intersect':
        if (kids.length < 2) return `${n.op} requires at least 2 children.`;
        for (const c of kids) {
          const err = walk(c, depth + 1);
          if (err) return err;
        }
        return '';
      case 'difference':
      case 'compare':
        if (kids.length !== 2) return `${n.op} requires exactly 2 children.`;
        for (const c of kids) {
          const err = walk(c, depth + 1);
          if (err) return err;
        }
        return '';
      case 'project':
        if (kids.length !== 1) return 'project requires exactly 1 child.';
        if (!VALID_PROJECT_TARGETS.has(n.target)) return `Invalid project target: ${n.target}`;
        return walk(kids[0], depth + 1);
      case 'decompose':
        if (kids.length !== 1) return 'decompose requires exactly 1 child.';
        if (!VALID_DECOMPOSE_AXES.has(n.axis)) return `Invalid decompose axis: ${n.axis}`;
        return walk(kids[0], depth + 1);
      default:
        return `Unsupported reasoning operator: ${n.op}`;
    }
  }

  const err = walk(norm, 1);
  if (err) return { ok: false, nodes: totalNodes, depth: maxDepth, error: err };
  return { ok: true, nodes: totalNodes, depth: maxDepth, error: '' };
}




export function composeExpr(op, leftOrChildren, rightOrOpts = null) {
  const kind = String(op || '').trim().toLowerCase();
  if (kind === 'project') {
    const child = normalizeReasoningExpr(leftOrChildren);
    const target = typeof rightOrOpts === 'string' ? rightOrOpts : (rightOrOpts?.target || 'governance');
    return normalizeReasoningExpr({ op: 'project', target, children: [child] });
  }
  if (kind === 'decompose') {
    const child = normalizeReasoningExpr(leftOrChildren);
    const axis = typeof rightOrOpts === 'string' ? rightOrOpts : (rightOrOpts?.axis || 'layer');
    return normalizeReasoningExpr({ op: 'decompose', axis, children: [child] });
  }
  if (['union', 'intersect', 'difference', 'compare'].includes(kind)) {
    const children = Array.isArray(leftOrChildren)
      ? leftOrChildren
      : [leftOrChildren, rightOrOpts].filter(Boolean);
    return normalizeReasoningExpr({ op: kind, children });
  }
  throw new Error(`Unsupported composition operator: ${op}`);
}




export function createReasoningHistory(initialExpr = null) {
  const norm = initialExpr ? normalizeReasoningExpr(initialExpr) : null;
  return {
    past: [],
    present: norm,
    future: [],
  };
}

export function pushReasoningExpr(history, nextExpr) {
  const h = history || createReasoningHistory();
  const norm = nextExpr ? normalizeReasoningExpr(nextExpr) : null;
  if (serializeReasoningExpr(h.present) === serializeReasoningExpr(norm)) {
    return h;
  }
  const nextPast = h.present ? [...h.past.slice(-24), h.present] : [...h.past];
  return {
    past: nextPast,
    present: norm,
    future: [],
  };
}

export function undoExpr(history) {
  if (!history || !Array.isArray(history.past) || history.past.length === 0) return history;
  const previous = history.past[history.past.length - 1];
  const nextFuture = history.present ? [history.present, ...history.future] : [...history.future];
  return {
    past: history.past.slice(0, -1),
    present: previous,
    future: nextFuture,
  };
}

export function redoExpr(history) {
  if (!history || !Array.isArray(history.future) || history.future.length === 0) return history;
  const next = history.future[0];
  const nextPast = history.present ? [...history.past, history.present] : [...history.past];
  return {
    past: nextPast,
    present: next,
    future: history.future.slice(1),
  };
}

export function serializeReasoningExpr(expr) {
  if (!expr) return '';
  return JSON.stringify(normalizeReasoningExpr(expr));
}

function stableHexDigest(input) {

  let h1 = 0x811c9dc5n;
  let h2 = 0x9e3779b9n;
  let h3 = 0xcbf29ce484222325n;
  let h4 = 0x517cc1b727220a95n;
  const mask64 = 0xffffffffffffffffn;
  for (let i = 0; i < input.length; i++) {
    const ch = BigInt(input.charCodeAt(i));
    h1 = ((h1 ^ ch) * 0x100000001b3n) & mask64;
    h2 = ((h2 + ch + (h1 >> 7n)) * 0xbf58476d1ce4e5b9n) & mask64;
    h3 = ((h3 ^ (ch * 31n)) * 0x94d049bb133111ebn) & mask64;
    h4 = ((h4 + (h3 >> 11n) + ch) * 0x100000001b3n) & mask64;
  }
  return [h1, h2, h3, h4].map((x) => x.toString(16).padStart(16, '0')).join('');
}

export function formatExprFormula(expr) {
  const n = normalizeReasoningExpr(expr);
  if (!n) return '';
  switch (n.op) {
    case 'entity': {
      const ids = n.ids || [];
      if (ids.length === 0) return '∅';
      if (ids.length === 1) return shortId(ids[0]);
      if (ids.length <= 2) return `{${ids.map(shortId).join(', ')}}`;
      return `lasso(${ids.length} modules)`;
    }
    case 'region': {
      const ref = n.path_prefix || n.region_id || n.layer || '';
      return `region(${ref})`;
    }
    case 'neighborhood': {
      const dir = n.direction || 'both';
      const hops = n.hops || 1;
      const seed = (n.seed_ids || []).length === 1
        ? shortId(n.seed_ids[0])
        : `${(n.seed_ids || []).length} seeds`;
      return `${dir}(${seed}, ${hops}h)`;
    }
    case 'governed_by':
      return n.governance_ref && n.governance_ref !== 'any_bound'
        ? `governed(${n.governance_ref})`
        : 'governed(any_bound)';
    case 'four_reality':
      return n.state || 'observed_unproven';
    case 'revision_delta':
      return `rev_delta(${(n.change_kinds || ['added', 'modified']).join('|')})`;
    case 'metric_filter': {
      const cmp = n.cmp || '==';
      if (n.metric === 'in_scc' && (n.value === undefined || n.value === 1)) return 'in_scc';
      if (n.metric === 'sdp_violating' && (n.value === undefined || n.value === 1)) return 'sdp_violating';
      return `${n.metric} ${cmp} ${n.value}`;
    }
    case 'union':
      return `(${(n.children || []).map(formatExprFormula).join(' ∪ ')})`;
    case 'intersect':
      return `(${(n.children || []).map(formatExprFormula).join(' ∩ ')})`;
    case 'difference':
      return `(${formatExprFormula(n.children?.[0])} \\ ${formatExprFormula(n.children?.[1])})`;
    case 'compare':
      return `(${formatExprFormula(n.children?.[0])} Δ ${formatExprFormula(n.children?.[1])})`;
    case 'project':
      return `π_${n.target}(${formatExprFormula(n.children?.[0])})`;
    case 'decompose':
      return `⊞_${n.axis}(${formatExprFormula(n.children?.[0])})`;
    default:
      return n.op;
  }
}

export function formatPlainEnglishQuestion(expr, repoLabel = 'repository', revLabel = 'HEAD', stratum = 'code_graph') {
  const formula = formatExprFormula(expr);
  return `Which committed modules in ${repoLabel} (${String(revLabel || 'HEAD').slice(0, 8)}, ${stratum}) satisfy: ${formula}?`;
}

function compareMetric(a, cmp, b) {
  const eps = 1e-9;
  switch (cmp) {
    case '>=': return a >= b - eps;
    case '<=': return a <= b + eps;
    case '>': return a > b + eps;
    case '<': return a < b - eps;
    case '==': return Math.abs(a - b) <= eps;
    default: return false;
  }
}

function countNonTrivialSCCs(n, outAdj) {
  let index = 0;
  const indices = new Int32Array(n).fill(-1);
  const lowlink = new Int32Array(n);
  const onStack = new Uint8Array(n);
  const stack = [];
  let sccs = 0;

  function strongconnect(v) {
    indices[v] = index;
    lowlink[v] = index;
    index += 1;
    stack.push(v);
    onStack[v] = 1;
    for (const w of outAdj[v]) {
      if (indices[w] === -1) {
        strongconnect(w);
        if (lowlink[w] < lowlink[v]) lowlink[v] = lowlink[w];
      } else if (onStack[w]) {
        if (indices[w] < lowlink[v]) lowlink[v] = indices[w];
      }
    }
    if (lowlink[v] === indices[v]) {
      let sz = 0;
      while (stack.length > 0) {
        const w = stack.pop();
        onStack[w] = 0;
        sz += 1;
        if (w === v) break;
      }
      if (sz >= 2) sccs += 1;
    }
  }

  for (let i = 0; i < n; i++) {
    if (indices[i] === -1) strongconnect(i);
  }
  return sccs;
}




export function evaluateReasoningLocal(state = {}, rawExpr, defaultStratum = 'code_graph') {
  const t0 = typeof performance !== 'undefined' ? performance.now() : Date.now();
  const norm = normalizeReasoningExpr(rawExpr);
  const valid = validateReasoningExpr(norm);
  if (!valid.ok) {
    throw new Error(valid.error);
  }
  const stratum = defaultStratum === 'full_graph' ? 'full_graph' : 'code_graph';
  const entities = Array.isArray(state.entities) ? state.entities : [];
  const edges = Array.isArray(state.edges) ? state.edges : [];
  const regions = Array.isArray(state.regions) ? state.regions : [];
  const metrics = state.metrics || null;
  const overlay = state.overlay || null;
  const repoScope = String(state.repoScope || state.repoId || 'default');
  const repository = String(state.repository || repoScope);
  const rev = String(state.rev || 'HEAD');
  const loadedCompareRev = String(state.compareRev || state.compare_rev || '').trim();
  let pendingServerSync = false;
  let pendingSyncCompareRev = '';

  const compByCanon = new Map();
  const canonByAny = new Map();
  const removedByCanon = new Map();
  const allPresent = [];

  for (const ent of entities) {
    if (!ent) continue;
    const cid = String(ent.canonical_id || ent.key?.id || '').trim();
    if (!cid) continue;
    const sid = String(ent.key?.id || shortId(cid)).trim();
    const pth = String(ent.fields?.path || sid).trim();
    canonByAny.set(cid, cid);
    canonByAny.set(sid, cid);
    if (pth) canonByAny.set(pth, cid);
    const ck = String(ent.fields?.change_kind || '').toLowerCase();
    if (ck === 'removed') {
      removedByCanon.set(cid, ent);
      continue;
    }
    if (!compByCanon.has(cid)) {
      compByCanon.set(cid, ent);
      allPresent.push(cid);
    }
  }
  allPresent.sort();

  const resolveCanon = (ref) => {
    const r = String(ref || '').trim();
    if (!r) return '';
    if (canonByAny.has(r)) return canonByAny.get(r);
    const s = shortId(r);
    if (canonByAny.has(s)) return canonByAny.get(s);
    return '';
  };


  const regionMembers = new Map();
  for (const reg of regions) {
    if (!reg || !reg.id) continue;
    const rawMembers = reg.constituentIds || reg.constituents || [];
    const members = rawMembers.map(resolveCanon).filter((id) => id && compByCanon.has(id));
    regionMembers.set(String(reg.id).toLowerCase(), members);
    if (reg.label) regionMembers.set(String(reg.label).toLowerCase(), members);
  }


  const indexStratumMods = (stObj) => {
    const map = new Map();
    const sdp = new Set();
    for (const m of stObj?.modules || []) {
      const cid = resolveCanon(m.canonical_id) || resolveCanon(m.id);
      if (cid) map.set(cid, m);
    }
    for (const v of stObj?.sdp_violations || []) {
      const fc = resolveCanon(v.from);
      const tc = resolveCanon(v.to);
      if (fc) sdp.add(fc);
      if (tc) sdp.add(tc);
    }
    return { map, sdp };
  };
  const codeIdx = indexStratumMods(metrics?.code_graph);
  const fullIdx = indexStratumMods(metrics?.full_graph);


  const bindingByCanon = new Map();
  for (const b of overlay?.bindings || []) {
    const cid = resolveCanon(b.component_id) || String(b.component_id || '').trim();
    if (cid) bindingByCanon.set(cid, b);
  }


  const frSets = new Map();
  for (const stName of VALID_FOUR_REALITY) {
    const set = new Set();
    const bucket = metrics?.four_reality?.[stName];
    for (const raw of bucket?.entity_ids || []) {
      const cid = resolveCanon(raw) || String(raw);
      set.add(cid);
    }
    frSets.set(stName, set);
  }

  if (!metrics?.four_reality) {
    for (const cid of allPresent) {
      const b = bindingByCanon.get(cid);
      const st = String(b?.status || '').toLowerCase();
      const pv = String(b?.proof_status || '').toLowerCase();
      if (b && (st === 'stale' || (st === 'historical' && (pv === 'verified' || pv === 'passed')))) {
        frSets.get('proven_stale').add(cid);
      } else if (b && st === 'current' && (pv === 'verified' || pv === 'passed')) {
        frSets.get('verified_current').add(cid);
      } else {
        frSets.get('observed_unproven').add(cid);
      }
    }
  }

  const frPrimary = new Map();
  const frUniverse = new Set(allPresent);
  for (const set of frSets.values()) {
    for (const cid of set) frUniverse.add(cid);
  }
  for (const cid of frUniverse) {
    if (frSets.get('verified_current').has(cid)) frPrimary.set(cid, 'verified_current');
    else if (frSets.get('proven_stale').has(cid)) frPrimary.set(cid, 'proven_stale');
    else if (frSets.get('intended_unobserved').has(cid)) frPrimary.set(cid, 'intended_unobserved');
    else if (frSets.get('unobserved_knowledge_boundary').has(cid)) frPrimary.set(cid, 'unobserved_knowledge_boundary');
    else if (frSets.get('potential_untouched').has(cid)) frPrimary.set(cid, 'potential_untouched');
    else frPrimary.set(cid, 'observed_unproven');
  }



  const upCode = new Map();
  const downCode = new Map();
  const upFull = new Map();
  const downFull = new Map();
  const pushAdj = (m, k, v) => {
    if (!m.has(k)) m.set(k, new Set());
    m.get(k).add(v);
  };
  for (const e of edges) {
    if (!e || String(e.change_kind || '').toLowerCase() === 'removed') continue;
    const fc = resolveCanon(e.from_canonical_id || e.from);
    const tc = resolveCanon(e.to_canonical_id || e.to);
    if (!fc || !tc || fc === tc) continue;
    pushAdj(upFull, fc, tc);
    pushAdj(downFull, tc, fc);
    const ek = String(e.edge_kind || e.kind || '').toLowerCase();
    if (ek !== 'spec_ref') {
      pushAdj(upCode, fc, tc);
      pushAdj(downCode, tc, fc);
    }
  }

  function computeInduced(ids, st) {
    const present = ids.filter((id) => compByCanon.has(id));
    const idxOf = new Map(present.map((id, i) => [id, i]));
    const n = present.length;
    if (n === 0) {
      return {
        inducedEdges: [],
        inducedMetrics: {
          v: 0, e_dir: 0, e_undir: 0, beta_0: 0, beta_1: 0,
          triangles_total: 0, triangles_cyclic: 0, sccs_count: 0, sdp_violations_count: 0,
          mean_instability: null, hhi_in: null,
        },
      };
    }
    const includeSpec = st === 'full_graph';
    const dirSeen = new Set();
    const undirSeen = new Set();
    const outAdj = Array.from({ length: n }, () => []);
    const undirAdj = Array.from({ length: n }, () => []);
    const inDeg = new Int32Array(n);
    const outDeg = new Int32Array(n);
    const inducedEdges = [];

    for (const e of edges) {
      if (!e || String(e.change_kind || '').toLowerCase() === 'removed') continue;
      const ek = String(e.edge_kind || e.kind || '');
      if (!includeSpec && ek.toLowerCase() === 'spec_ref') continue;
      const fc = resolveCanon(e.from_canonical_id || e.from);
      const tc = resolveCanon(e.to_canonical_id || e.to);
      if (!idxOf.has(fc) || !idxOf.has(tc) || fc === tc) continue;
      const u = idxOf.get(fc);
      const v = idxOf.get(tc);
      const dk = `${u}->${v}`;
      if (!dirSeen.has(dk)) {
        dirSeen.add(dk);
        outAdj[u].push(v);
        outDeg[u] += 1;
        inDeg[v] += 1;
        inducedEdges.push({
          edge_id: e.edge_id || `${fc}->${tc}:${ek}`,
          from_canonical_id: fc,
          to_canonical_id: tc,
          from: shortId(fc),
          to: shortId(tc),
          edge_kind: ek,
          weight: Number(e.weight || 1) || 1,
        });
      }
      const a = Math.min(u, v);
      const b = Math.max(u, v);
      const uk = `${a}-${b}`;
      if (!undirSeen.has(uk)) {
        undirSeen.add(uk);
        undirAdj[u].push(v);
        undirAdj[v].push(u);
      }
    }
    inducedEdges.sort((x, y) => (x.from_canonical_id < y.from_canonical_id ? -1 : x.from_canonical_id > y.from_canonical_id ? 1 : (x.to_canonical_id < y.to_canonical_id ? -1 : x.to_canonical_id > y.to_canonical_id ? 1 : 0)));
    for (let i = 0; i < n; i++) {
      outAdj[i].sort((a, b) => a - b);
      undirAdj[i].sort((a, b) => a - b);
    }

    const vis = new Uint8Array(n);
    let beta0 = 0;
    for (let i = 0; i < n; i++) {
      if (vis[i]) continue;
      beta0 += 1;
      vis[i] = 1;
      const q = [i];
      for (let h = 0; h < q.length; h++) {
        for (const nb of undirAdj[q[h]]) {
          if (!vis[nb]) { vis[nb] = 1; q.push(nb); }
        }
      }
    }
    const eDir = dirSeen.size;
    const eUndir = undirSeen.size;
    const beta1 = Math.max(0, eUndir - n + beta0);

    let triTotal = 0;
    let triCyclic = 0;
    for (let u = 0; u < n; u++) {
      const nu = undirAdj[u];
      for (const v of nu) {
        if (v <= u) continue;
        const nv = undirAdj[v];
        let i = 0;
        let j = 0;
        while (i < nu.length && j < nv.length) {
          if (nu[i] < nv[j]) i++;
          else if (nv[j] < nu[i]) j++;
          else {
            const w = nu[i];
            if (w > v) {
              triTotal += 1;
              const uv = dirSeen.has(`${u}->${v}`);
              const vw = dirSeen.has(`${v}->${w}`);
              const wu = dirSeen.has(`${w}->${u}`);
              const vu = dirSeen.has(`${v}->${u}`);
              const wv = dirSeen.has(`${w}->${v}`);
              const uw = dirSeen.has(`${u}->${w}`);
              if ((uv && vw && wu) || (vu && uw && wv)) triCyclic += 1;
            }
            i++;
            j++;
          }
        }
      }
    }

    const sccsCount = countNonTrivialSCCs(n, outAdj);
    const instab = new Array(n).fill(null);
    let iSum = 0;
    let iDef = 0;
    let totalIn = 0;
    for (let i = 0; i < n; i++) {
      const tot = inDeg[i] + outDeg[i];
      if (tot > 0) {
        const iv = outDeg[i] / tot;
        instab[i] = round6(iv);
        iSum += iv;
        iDef += 1;
      }
      totalIn += inDeg[i];
    }
    let sdpCount = 0;
    for (const dk of dirSeen) {
      const [uStr, vStr] = dk.split('->');
      const iu = instab[Number(uStr)];
      const iv = instab[Number(vStr)];
      if (iu !== null && iv !== null && iu + 1e-9 < iv) sdpCount += 1;
    }
    let hhiIn = null;
    if (totalIn > 0) {
      let acc = 0;
      for (let i = 0; i < n; i++) {
        if (inDeg[i] > 0) {
          const share = inDeg[i] / totalIn;
          acc += share * share;
        }
      }
      hhiIn = round6(acc);
    }

    return {
      inducedEdges,
      inducedMetrics: {
        v: n,
        e_dir: eDir,
        e_undir: eUndir,
        beta_0: beta0,
        beta_1: beta1,
        triangles_total: triTotal,
        triangles_cyclic: triCyclic,
        sccs_count: sccsCount,
        sdp_violations_count: sdpCount,
        mean_instability: iDef > 0 ? round6(iSum / iDef) : null,
        hhi_in: hhiIn,
      },
    };
  }

  function buildVenn(left, right, includeDiff) {
    const lSet = new Set(left);
    const rSet = new Set(right);
    const onlyLeft = left.filter((x) => !rSet.has(x));
    const both = left.filter((x) => rSet.has(x));
    const onlyRight = right.filter((x) => !lSet.has(x));
    const uCount = onlyLeft.length + both.length + onlyRight.length;
    const venn = {
      left_ids: left,
      right_ids: right,
      only_left: onlyLeft,
      both,
      only_right: onlyRight,
      left_count: left.length,
      right_count: right.length,
      only_left_count: onlyLeft.length,
      both_count: both.length,
      only_right_count: onlyRight.length,
      jaccard: uCount > 0 ? round6(both.length / uCount) : null,
    };
    if (includeDiff) {
      const lm = computeInduced(left, stratum).inducedMetrics;
      const rm = computeInduced(right, stratum).inducedMetrics;
      venn.left_metrics = lm;
      venn.right_metrics = rm;
      venn.diff = {
        delta_v: rm.v - lm.v,
        delta_e: rm.e_undir - lm.e_undir,
        delta_e_dir: rm.e_dir - lm.e_dir,
        delta_beta_1: rm.beta_1 - lm.beta_1,
        delta_triangles: rm.triangles_total - lm.triangles_total,
        delta_scc: rm.sccs_count - lm.sccs_count,
        delta_sdp: rm.sdp_violations_count - lm.sdp_violations_count,
      };
    }
    return venn;
  }

  function evalNode(n) {
    switch (n.op) {
      case 'entity': {
        const set = new Set();
        for (const raw of n.ids || []) {
          const cid = resolveCanon(raw);
          if (cid && compByCanon.has(cid)) set.add(cid);
        }
        return { ids: [...set].sort() };
      }
      case 'region': {
        const regLow = String(n.region_id || '').toLowerCase();
        const layerLow = String(n.layer || '').toLowerCase();
        const pref = String(n.path_prefix || '').replace(/^\.\//, '').replace(/\/$/, '');
        const set = new Set();
        if (regLow && regionMembers.has(regLow)) {
          for (const cid of regionMembers.get(regLow)) set.add(cid);
        }
        const regClean = regLow.replace(/^(region::|region:|layer::|layer:|reg_)/, '').replace(/\/$/, '');
        for (const cid of allPresent) {
          const ent = compByCanon.get(cid);
          const cLayer = String(ent.fields?.layer || '').toLowerCase();
          const cPath = String(ent.fields?.path || ent.key?.id || shortId(cid)).replace(/^\.\//, '');
          const cId = String(ent.key?.id || shortId(cid)).replace(/^\.\//, '');
          let ok = false;
          if (layerLow && cLayer === layerLow) ok = true;
          if (pref && (cPath === pref || cPath.startsWith(pref + '/') || cId === pref || cId.startsWith(pref + '/'))) ok = true;
          if (regClean && (cid.toLowerCase() === regClean || cLayer === regClean || cPath.toLowerCase() === regClean || cPath.toLowerCase().startsWith(regClean + '/') || cId.toLowerCase() === regClean || cId.toLowerCase().startsWith(regClean + '/'))) ok = true;
          if (ok) set.add(cid);
        }
        return { ids: [...set].sort() };
      }
      case 'neighborhood': {
        const st = n.stratum || stratum;
        const dir = n.direction || 'both';
        const hops = Math.max(1, Math.min(REASONING_MAX_HOPS, n.hops || 1));
        const up = st === 'full_graph' ? upFull : upCode;
        const down = st === 'full_graph' ? downFull : downCode;
        const visited = new Set();
        let frontier = [];
        for (const raw of n.seed_ids || []) {
          const cid = resolveCanon(raw);
          if (cid && compByCanon.has(cid) && !visited.has(cid)) {
            visited.add(cid);
            frontier.push(cid);
          }
        }
        for (let step = 0; step < hops && frontier.length > 0; step++) {
          const next = [];
          for (const cur of frontier) {
            if (dir === 'upstream' || dir === 'both') {
              for (const nb of up.get(cur) || []) {
                if (!visited.has(nb)) { visited.add(nb); next.push(nb); }
              }
            }
            if (dir === 'downstream' || dir === 'both') {
              for (const nb of down.get(cur) || []) {
                if (!visited.has(nb)) { visited.add(nb); next.push(nb); }
              }
            }
          }
          frontier = next;
        }
        return { ids: [...visited].sort() };
      }
      case 'governed_by': {
        const ref = String(n.governance_ref || 'any_bound').trim();
        const refLow = ref.toLowerCase();
        const anyBound = !refLow || refLow === 'any_bound' || refLow === '*';
        const set = new Set();
        for (const [cid, b] of bindingByCanon.entries()) {
          if (!compByCanon.has(cid)) continue;
          if (anyBound) { set.add(cid); continue; }
          const matched = String(b.status || '').toLowerCase() === refLow
            || String(b.proof_status || '').toLowerCase() === refLow
            || String(b.intent_summary || '').toLowerCase().includes(refLow)
            || (b.linked_specs || []).some((s) => String(s).toLowerCase().includes(refLow))
            || (b.linked_tasks || []).some((t) => String(t).toLowerCase().includes(refLow));
          if (matched) set.add(cid);
        }
        return { ids: [...set].sort() };
      }
      case 'four_reality': {
        const bucket = frSets.get(n.state) || new Set();
        const ids = [];
        for (const cid of bucket) {
          if (compByCanon.has(cid) || n.state === 'intended_unobserved' || n.state === 'unobserved_knowledge_boundary') {
            ids.push(cid);
          }
        }
        ids.sort();
        return { ids };
      }
      case 'revision_delta': {
        const reqCompare = String(n.compare_rev || '').trim();
        if (reqCompare) {
          const sameRev = Boolean(
            loadedCompareRev
            && (reqCompare === loadedCompareRev
              || (reqCompare.length >= 7 && loadedCompareRev.startsWith(reqCompare))
              || (loadedCompareRev.length >= 7 && reqCompare.startsWith(loadedCompareRev))),
          );
          if (!sameRev) {
            pendingServerSync = true;
            pendingSyncCompareRev = reqCompare;
            return { ids: [] };
          }
        }
        const want = new Set((n.change_kinds && n.change_kinds.length > 0) ? n.change_kinds : ['added', 'modified', 'removed']);
        const set = new Set();
        for (const ent of entities) {
          const cid = resolveCanon(ent.canonical_id || ent.key?.id);
          if (!cid) continue;
          const ck = String(ent.fields?.change_kind || '').toLowerCase();
          if (ck === 'added' && want.has('added')) set.add(cid);
          else if (['modified', 'renamed_exact_git', 'renamed_derived_ambiguous', 'split', 'merged'].includes(ck) && want.has('modified')) set.add(cid);
          else if (ck === 'removed' && want.has('removed')) set.add(cid);
        }
        return { ids: [...set].sort() };
      }
      case 'metric_filter': {
        const st = n.stratum || stratum;
        const idx = st === 'full_graph' ? fullIdx : codeIdx;
        const cmp = n.cmp || ((n.metric === 'in_scc' || n.metric === 'sdp_violating') ? '==' : '>=');
        const val = n.value !== undefined ? Number(n.value) : 1;
        const set = new Set();
        for (const cid of allPresent) {
          const ent = compByCanon.get(cid);
          const m = idx.map.get(cid);
          let v = null;
          switch (n.metric) {
            case 'cb_dir': v = m ? Number(m.cb_dir) : null; break;
            case 'cb_undir': v = m ? Number(m.cb_undir) : null; break;
            case 'instability': v = (m && m.instability !== null && m.instability !== undefined) ? Number(m.instability) : null; break;
            case 'ca': v = m ? Number(m.ca) : null; break;
            case 'ce': v = m ? Number(m.ce) : null; break;
            case 'in_scc': v = m ? (m.in_scc ? 1 : 0) : null; break;
            case 'sdp_violating': v = m ? (idx.sdp.has(cid) ? 1 : 0) : null; break;
            case 'bytes': v = Number(ent.fields?.source_bytes || 0); break;
            default: v = null;
          }
          if (v !== null && Number.isFinite(v) && compareMetric(v, cmp, val)) set.add(cid);
        }
        return { ids: [...set].sort() };
      }
      case 'union': {
        const set = new Set();
        for (const c of n.children || []) {
          for (const id of evalNode(c).ids) set.add(id);
        }
        return { ids: [...set].sort() };
      }
      case 'intersect': {
        const outs = (n.children || []).map(evalNode);
        let cur = outs[0]?.ids || [];
        for (let i = 1; i < outs.length; i++) {
          const s = new Set(outs[i].ids);
          cur = cur.filter((x) => s.has(x));
        }
        const venn = outs.length === 2 ? buildVenn(outs[0].ids, outs[1].ids, false) : null;
        return { ids: cur, venn };
      }
      case 'difference': {
        const l = evalNode(n.children[0]).ids;
        const r = evalNode(n.children[1]).ids;
        const rSet = new Set(r);
        return { ids: l.filter((x) => !rSet.has(x)), venn: buildVenn(l, r, false) };
      }
      case 'compare': {
        const l = evalNode(n.children[0]).ids;
        const r = evalNode(n.children[1]).ids;
        const union = [...new Set([...l, ...r])].sort();
        return { ids: union, venn: buildVenn(l, r, true) };
      }
      case 'project': {
        const child = evalNode(n.children[0]);
        const projSet = new Set();
        const projEdges = [];
        const unproj = [];
        for (const cid of child.ids) {
          if (n.target === 'governance') {
            const b = bindingByCanon.get(cid);
            if (!b) { unproj.push(cid); continue; }
            let count = 0;
            for (const sp of b.linked_specs || []) {
              const to = `gov::spec::${String(sp).trim()}`;
              projSet.add(to);
              projEdges.push({ from: cid, to, relation: 'governed_by_spec', basis: `revision_binding(${b.status},${b.proof_status})`, status: b.status, revision_sha: b.revision_sha });
              count += 1;
            }
            for (const tk of b.linked_tasks || []) {
              const to = `gov::task::${String(tk).trim()}`;
              projSet.add(to);
              projEdges.push({ from: cid, to, relation: 'governed_by_task', basis: `revision_binding(${b.status},${b.proof_status})`, status: b.status, revision_sha: b.revision_sha });
              count += 1;
            }
            if (count === 0) {
              const to = `gov::binding::${shortId(cid)}`;
              projSet.add(to);
              projEdges.push({ from: cid, to, relation: 'revision_governance_binding', basis: `revision_binding(${b.status},${b.proof_status})`, status: b.status, revision_sha: b.revision_sha });
            }
          } else if (n.target === 'code') {
            if (compByCanon.has(cid)) {
              projSet.add(cid);
              projEdges.push({ from: cid, to: cid, relation: 'verified_code_identity', basis: 'committed_tree_node', status: 'current', revision_sha: rev });
            } else {
              unproj.push(cid);
            }
          } else if (n.target === 'spacetime') {
            if (compByCanon.has(cid)) {
              const to = `spacetime::${shortId(cid)}@${String(rev).slice(0, 8)}`;
              projSet.add(to);
              projEdges.push({ from: cid, to, relation: 'spacetime_revision_slice', basis: 'committed_snapshot', status: String(compByCanon.get(cid)?.fields?.change_kind || 'unchanged'), revision_sha: rev });
            } else {
              unproj.push(cid);
            }
          }
        }
        unproj.sort();
        return {
          ids: child.ids,
          projection: {
            target: n.target,
            source_ids: child.ids,
            projected_ids: [...projSet].sort(),
            projection_edges: projEdges,
            unprojected_ids: unproj,
          },
        };
      }
      case 'decompose': {
        const child = evalNode(n.children[0]);
        const idx = stratum === 'full_graph' ? fullIdx : codeIdx;
        const groups = new Map();
        const labels = new Map();
        for (const cid of child.ids) {
          const ent = compByCanon.get(cid);
          const m = idx.map.get(cid);
          let key = 'all';
          let label = 'All';
          if (n.axis === 'layer') {
            const ly = String(ent?.fields?.layer || '').trim();
            key = ly ? ly.toLowerCase() : 'unclassified';
            label = `Layer: ${ly || 'Unclassified'}`;
          } else if (n.axis === 'scc_vs_acyclic') {
            if (!compByCanon.has(cid)) {
              key = 'not_in_graph';
              label = 'Not In Graph';
            } else {
              const cyc = Boolean(m ? m.in_scc : (stratum === 'full_graph' && ent?.fields?.in_cycle));
              key = cyc ? 'in_scc' : 'acyclic';
              label = cyc ? 'In Directed Cycle (SCC)' : 'Acyclic (DAG)';
            }
          } else if (n.axis === 'four_reality') {
            key = frPrimary.get(cid) || 'unobserved_knowledge_boundary';
            label = formatFourRealityName(key);
          } else if (n.axis === 'instability_band') {
            if (!m || m.instability === null || m.instability === undefined) {
              key = 'isolated_null'; label = 'Isolated (I = null)';
            } else if (m.instability < 0.33) {
              key = 'stable'; label = 'Stable (I < 0.33)';
            } else if (m.instability <= 0.67) {
              key = 'balanced'; label = 'Balanced (0.33 <= I <= 0.67)';
            } else {
              key = 'volatile'; label = 'Volatile (I > 0.67)';
            }
          } else if (n.axis === 'language') {
            const lang = String(ent?.fields?.language || '').trim();
            key = lang ? lang.toLowerCase() : 'unknown';
            label = `Language: ${lang || 'Unknown'}`;
          }
          if (!groups.has(key)) groups.set(key, []);
          groups.get(key).push(cid);
          labels.set(key, label);
        }
        const partitions = [...groups.keys()].sort().map((k) => {
          const gIds = groups.get(k).sort();
          return {
            key: k,
            label: labels.get(k),
            ids: gIds,
            count: gIds.length,
            induced_metrics: computeInduced(gIds, stratum).inducedMetrics,
          };
        });
        return { ids: child.ids, partitions, decomposeAxis: n.axis };
      }
      default:
        return { ids: [] };
    }
  }

  const out = evalNode(norm);
  const { inducedEdges, inducedMetrics } = computeInduced(out.ids, stratum);
  const frBreakdown = {
    intended_unobserved: 0,
    observed_unproven: 0,
    proven_stale: 0,
    potential_untouched: 0,
    verified_current: 0,
    unobserved_knowledge_boundary: 0,
  };
  for (const cid of out.ids) {
    for (const stName of VALID_FOUR_REALITY) {
      if (frSets.get(stName).has(cid)) frBreakdown[stName] += 1;
    }
  }

  const exprDigest = stableHexDigest(`${repoScope}|${rev}|${stratum}|${serializeReasoningExpr(norm)}`);
  const plainQuestion = formatPlainEnglishQuestion(norm, repository, rev, stratum);
  const supportedSummary = `Matched ${out.ids.length} of ${allPresent.length} committed modules (${inducedMetrics.e_dir} dir / ${inducedMetrics.e_undir} undir induced edges, beta_1=${inducedMetrics.beta_1}, ${inducedMetrics.sccs_count} SCCs, ${inducedMetrics.sdp_violations_count} SDP violations). Epistemic: ${frBreakdown.verified_current} verified_current, ${frBreakdown.observed_unproven} observed_unproven, ${frBreakdown.proven_stale} proven_stale.`;

  const measuredFacts = [
    {
      id: 'result_cardinality',
      label: 'Matched Committed Modules',
      value: `${out.ids.length} / ${allPresent.length}`,
      unit: 'modules',
      basis: `Local AST evaluation (${norm.op}) on ${stratum}`,
      highlight_ids: out.ids.slice(0, 8),
    },
    {
      id: 'induced_topology',
      label: 'Induced Subgraph Invariants',
      value: `V=${inducedMetrics.v}, E_u=${inducedMetrics.e_undir}, beta_0=${inducedMetrics.beta_0}, beta_1=${inducedMetrics.beta_1}, T=${inducedMetrics.triangles_total}`,
      unit: 'topology',
      basis: 'Exact 1-skeleton Betti numbers over G[result_ids]',
      highlight_ids: out.ids.slice(0, 6),
    },
  ];
  if (out.venn) {
    measuredFacts.push({
      id: 'venn_partition',
      label: '3-Way Spatial Venn Partition',
      value: `A\\B=${out.venn.only_left_count}, A∩B=${out.venn.both_count}, B\\A=${out.venn.only_right_count}`,
      unit: 'set_partition',
      basis: 'Exact sorted Venn partition between left and right operands',
      highlight_ids: out.venn.both.slice(0, 8),
    });
  }
  if (out.projection) {
    measuredFacts.push({
      id: 'cross_world_projection',
      label: `Verified Projection to ${out.projection.target}`,
      value: `${out.projection.projected_ids.length} targets, ${out.projection.unprojected_ids.length} unprojected`,
      unit: 'projection',
      basis: 'Strictly follows verified revision-bound bindings',
      highlight_ids: out.projection.source_ids.slice(0, 8),
    });
  }
  if (out.partitions) {
    const sum = out.partitions.reduce((acc, p) => acc + p.count, 0);
    measuredFacts.push({
      id: 'decompose_conservation',
      label: `Decompose by ${out.decomposeAxis}`,
      value: `sum=${sum}/${out.ids.length} (0 dropped)`,
      unit: 'partition',
      basis: 'Exact disjoint partition conserving 100% of constituents',
      highlight_ids: out.ids.slice(0, 8),
    });
  }

  const discrepancies = [];
  if (frBreakdown.observed_unproven > 0) {
    discrepancies.push({
      kind: 'missing_governance_proof',
      scope: 'four_reality',
      detail: `${frBreakdown.observed_unproven} matched modules are observed_unproven without current verified Decapod proof.`,
      highlight_ids: out.ids.filter((id) => frSets.get('observed_unproven').has(id)).slice(0, 8),
    });
  }
  if (out.projection && out.projection.unprojected_ids.length > 0) {
    discrepancies.push({
      kind: 'unprojected_constituents',
      scope: `projection_${out.projection.target}`,
      detail: `${out.projection.unprojected_ids.length} source modules have no verified binding in ${out.projection.target} and remain explicitly unprojected.`,
      highlight_ids: out.projection.unprojected_ids.slice(0, 8),
    });
  }
  if (pendingServerSync) {
    discrepancies.push({
      kind: 'pending_server_sync',
      scope: 'revision_delta',
      detail: `Requested compare_rev (${pendingSyncCompareRev}) differs from loaded local diff (${loadedCompareRev || 'none'}); awaiting authoritative server evaluation.`,
    });
  }
  if (discrepancies.length === 0) {
    discrepancies.push({
      kind: 'static_analysis_boundary',
      scope: 'runtime_dispatch',
      detail: 'Static committed tree observation only; dynamic runtime dispatch is outside static scope.',
    });
  }

  const proofGaps = frBreakdown.observed_unproven + frBreakdown.proven_stale;
  const preview = out.ids.slice(0, 5).map(shortId).join(', ') + (out.ids.length > 5 ? ` (+${out.ids.length - 5} more)` : '');
  const elapsed = (typeof performance !== 'undefined' ? performance.now() : Date.now()) - t0;

  return {
    schema_version: REASONING_SCHEMA_VERSION,
    read_only: true,
    local_preview: true,
    pending_server_sync: pendingServerSync,
    repo_scope: repoScope,
    repository,
    rev,
    stratum,
    expr_digest: exprDigest,
    ast_nodes: valid.nodes,
    ast_depth: valid.depth,
    top_op: norm.op,
    result_ids: out.ids,
    result_count: out.ids.length,
    total_universe_count: allPresent.length,
    induced_edges: inducedEdges,
    induced_metrics: inducedMetrics,
    venn: out.venn || null,
    projection: out.projection || null,
    partitions: out.partitions || null,
    decompose_axis: out.decomposeAxis || '',
    four_reality_breakdown: frBreakdown,
    amnion_interpretation: {
      plain_english_question: plainQuestion,
      supported_summary: supportedSummary,
      measured_facts: measuredFacts,
      discrepancies_and_limits: discrepancies,
      suggested_governed_intent: {
        title: `Review & Govern ${out.ids.length} Modules (${exprDigest.slice(0, 8)})`,
        scope_ids: out.ids,
        expr_digest: exprDigest,
        rev,
        proof_gaps_count: proofGaps,
        summary_text: `Scoped Governed Intent [expr_digest=${exprDigest.slice(0, 8)}, rev=${String(rev).slice(0, 8)}, stratum=${stratum}]: Address ${out.ids.length} matched modules [${preview}] (${proofGaps} proof gaps). Query: ${formatExprFormula(norm)}`,
        adjudicator_boundary: 'Human Intent -> Agent Execution -> Decapod Adjudication (Darkmatter is strictly read-only)',
      },
      interpretation_boundary: 'deterministic_read_only_spatial_reasoning',
    },
    compute_ms: Math.round(elapsed * 100) / 100,
  };
}




export function pointInPolygon(px, py, polygon) {
  if (!Array.isArray(polygon) || polygon.length < 3) return false;
  let inside = false;
  for (let i = 0, j = polygon.length - 1; i < polygon.length; j = i++) {
    const xi = Number(polygon[i].x ?? polygon[i][0]);
    const yi = Number(polygon[i].y ?? polygon[i][1]);
    const xj = Number(polygon[j].x ?? polygon[j][0]);
    const yj = Number(polygon[j].y ?? polygon[j][1]);
    const intersect = ((yi > py) !== (yj > py))
      && (px < ((xj - xi) * (py - yi)) / ((yj - yi) || 1e-12) + xi);
    if (intersect) inside = !inside;
  }
  return inside;
}





export function evaluateSpatialLasso(polygon, projectedNodes = []) {
  if (!Array.isArray(polygon) || polygon.length < 3) {
    return { ids: [], count: 0, expr: null };
  }
  const matched = new Set();
  for (const node of projectedNodes) {
    if (!node || !node.canonicalId) continue;
    if (node.visible === false) continue;
    if (pointInPolygon(Number(node.x), Number(node.y), polygon)) {
      matched.add(String(node.canonicalId));
    }
  }
  const ids = [...matched].sort();
  return {
    ids,
    count: ids.length,
    expr: ids.length > 0 ? createAtom('entity', { ids }) : null,
  };
}





export function computeReasoningVisualState(reasoningResult, entities = [], basePositions = null, isLight = false) {
  const byCanonical = new Map();
  if (!reasoningResult || !Array.isArray(reasoningResult.result_ids)) {
    return { active: false, byCanonical, maxHorizontalDrift: 0 };
  }
  const resultSet = new Set(reasoningResult.result_ids);
  const venn = reasoningResult.venn || null;
  const bothSet = new Set(venn?.both || []);
  const onlyLeftSet = new Set(venn?.only_left || []);
  const onlyRightSet = new Set(venn?.only_right || []);
  const unprojSet = new Set(reasoningResult.projection?.unprojected_ids || []);
  const partMap = new Map();
  if (Array.isArray(reasoningResult.partitions)) {
    reasoningResult.partitions.forEach((p, idx) => {
      for (const id of p.ids || []) partMap.set(id, idx);
    });
  }
  const topOp = String(reasoningResult.top_op || '');
  const isVennMode = Boolean(venn && (topOp === 'compare' || topOp === 'intersect' || topOp === 'difference'));
  const palKey = isLight ? 'light' : 'dark';

  let maxHorizontalDrift = 0;

  for (const ent of entities) {
    const cid = String(ent?.canonical_id || ent || '');
    if (!cid) continue;
    const basePos = basePositions instanceof Map ? basePositions.get(cid) : null;
    const matched = topOp === 'difference'
      ? (resultSet.has(cid) || (isVennMode && onlyLeftSet.has(cid)))
      : (resultSet.has(cid) || (isVennMode && (onlyLeftSet.has(cid) || onlyRightSet.has(cid) || bothSet.has(cid))));

    let liftY = 0;
    let alpha = REASONING_RECEDE_ALPHA;
    let role = 'receded';
    let color = null;
    let collarColor = null;
    let partitionIndex = -1;

    if (isVennMode && topOp === 'difference') {
      if (onlyLeftSet.has(cid)) {
        liftY = REASONING_ELEVATION_LIFT;
        alpha = 1.0;
        role = 'venn_only_left';
        color = [...REASONING_VENN_COLORS.only_left[palKey]];
        collarColor = [...REASONING_VENN_COLORS.only_left[palKey]];
      } else if (bothSet.has(cid)) {
        liftY = 0;
        alpha = 0.24;
        role = 'venn_both';
        color = [...REASONING_VENN_COLORS.both[palKey]];
        collarColor = null;
      } else if (onlyRightSet.has(cid)) {
        liftY = 0;
        alpha = 0.24;
        role = 'venn_only_right';
        color = [...REASONING_VENN_COLORS.only_right[palKey]];
        collarColor = null;
      }
    } else if (isVennMode && bothSet.has(cid)) {
      liftY = REASONING_ELEVATION_LIFT;
      alpha = 1.0;
      role = 'venn_both';
      color = [...REASONING_VENN_COLORS.both[palKey]];
      collarColor = [...REASONING_VENN_COLORS.both[palKey]];
    } else if (isVennMode && onlyLeftSet.has(cid)) {
      liftY = topOp === 'intersect' ? REASONING_ELEVATION_LIFT * 0.35 : REASONING_ELEVATION_LIFT;
      alpha = topOp === 'intersect' ? 0.42 : 0.96;
      role = 'venn_only_left';
      color = [...REASONING_VENN_COLORS.only_left[palKey]];
      collarColor = [...REASONING_VENN_COLORS.only_left[palKey]];
    } else if (isVennMode && onlyRightSet.has(cid)) {
      liftY = topOp === 'intersect' ? REASONING_ELEVATION_LIFT * 0.35 : REASONING_ELEVATION_LIFT;
      alpha = topOp === 'intersect' ? 0.42 : 0.96;
      role = 'venn_only_right';
      color = [...REASONING_VENN_COLORS.only_right[palKey]];
      collarColor = [...REASONING_VENN_COLORS.only_right[palKey]];
    } else if (resultSet.has(cid)) {
      liftY = REASONING_ELEVATION_LIFT;
      alpha = 1.0;
      if (partMap.has(cid)) {
        partitionIndex = partMap.get(cid);
        role = 'partition_member';
        const pCol = REASONING_PARTITION_PALETTE[partitionIndex % REASONING_PARTITION_PALETTE.length][palKey];
        color = [...pCol];
        collarColor = [...pCol];
      } else if (unprojSet.has(cid)) {
        role = 'unprojected';
        color = [...REASONING_VENN_COLORS.unprojected[palKey]];
        collarColor = [...REASONING_VENN_COLORS.unprojected[palKey]];
      } else {
        role = 'matched';
        color = [...REASONING_VENN_COLORS.matched[palKey]];
        collarColor = isLight ? [0.74, 0.56, 0.18] : [0.89, 0.76, 0.44];
      }
    }

    const renderPos = basePos ? [basePos[0], basePos[1] + liftY, basePos[2]] : null;
    if (basePos && renderPos) {
      const horiz = Math.hypot(renderPos[0] - basePos[0], renderPos[2] - basePos[2]);
      if (horiz > maxHorizontalDrift) maxHorizontalDrift = horiz;
    }

    byCanonical.set(cid, {
      canonicalId: cid,
      matched,
      liftY,
      alpha,
      role,
      color,
      collarColor,
      partitionIndex,
      renderPos,
    });
  }

  return {
    active: true,
    topOp,
    byCanonical,
    maxHorizontalDrift,
  };
}

export const COMPARATIVE_EXPERIMENT_SCHEMA_VERSION = 'darkmatter.comparative_experiment.v1';
export const EXPERIMENT_AUTHORITY_BOUNDARY = 'Comparative computational experiment is read-only structural observation over bounded reasoning programs; metric-relative Pareto rankings and sensitivity deltas are non-authoritative and never predict runtime behavior or mutate repositories.';
export const EXPERIMENT_MIN_ARMS = 2;
export const EXPERIMENT_MAX_ARMS = 8;

export const DEFAULT_EXPERIMENT_OBJECTIVES = Object.freeze([
  Object.freeze({
    key: 'coupling_edges',
    label: 'Coupling Edges',
    direction: 'minimize',
    unit: 'edges',
    description: 'Directed induced dependency edges (e_dir) inside the matched architectural slice.',
  }),
  Object.freeze({
    key: 'cycle_complexity',
    label: 'Cycle Complexity',
    direction: 'minimize',
    unit: 'cycles',
    description: 'Sum of first Betti number (beta_1) and non-trivial strongly connected component count.',
  }),
  Object.freeze({
    key: 'sdp_violations',
    label: 'SDP Violations',
    direction: 'minimize',
    unit: 'edges',
    description: 'Stable Dependencies Principle violations within the induced subgraph.',
  }),
  Object.freeze({
    key: 'unproven_exposure',
    label: 'Unproven Governance Exposure',
    direction: 'minimize',
    unit: 'modules',
    description: 'Matched modules in observed_unproven, proven_stale, or unobserved_knowledge_boundary states.',
  }),
]);

const SAFE_EXP_ID_RE = /^[a-zA-Z0-9._-]{1,96}$/;
const SAFE_REPO_ID_RE = /^[a-zA-Z0-9._-]{1,128}$/;

export function computeLocalResultDigest(res = {}) {
  const ids = dedupSorted(Array.isArray(res.result_ids) ? res.result_ids : []);
  const m = res.induced_metrics || {};
  const payload = {
    tree_sha: String(res.tree_sha || '').trim(),
    stratum: String(res.stratum || 'code_graph').trim().toLowerCase(),
    expr_digest: String(res.expr_digest || '').trim().toLowerCase(),
    result_ids: ids,
    induced_edges_count: Array.isArray(res.induced_edges) ? res.induced_edges.length : 0,
    beta0: Number(m.beta_0 || 0),
    beta1: Number(m.beta_1 || 0),
    scc_count: Number(m.sccs_count || 0),
  };
  return stableHexDigest(JSON.stringify(payload));
}

function resolveLocalObjectives(keys) {
  const byKey = new Map(DEFAULT_EXPERIMENT_OBJECTIVES.map((o) => [o.key, o]));
  if (!Array.isArray(keys) || keys.length === 0) {
    return { ok: true, objectives: [...DEFAULT_EXPERIMENT_OBJECTIVES] };
  }
  const seen = new Set();
  const out = [];
  for (const raw of keys) {
    const k = String(raw || '').trim().toLowerCase();
    if (!k) continue;
    const spec = byKey.get(k);
    if (!spec) {
      return { ok: false, code: 'invalid_experiment', error: `unknown objective "${raw}"` };
    }
    if (!seen.has(k)) {
      seen.add(k);
      out.push(spec);
    }
  }
  if (out.length === 0) {
    return { ok: false, code: 'invalid_experiment', error: 'at least one valid objective is required' };
  }
  return { ok: true, objectives: out };
}

function computeArmObjectiveScores(res, objectives) {
  const m = res?.induced_metrics || {};
  const f = res?.four_reality_breakdown || {};
  const scores = {};
  for (const obj of objectives) {
    switch (obj.key) {
      case 'coupling_edges':
        scores[obj.key] = Number(m.e_dir || 0);
        break;
      case 'cycle_complexity':
        scores[obj.key] = Number(m.beta_1 || 0) + Number(m.sccs_count || 0);
        break;
      case 'sdp_violations':
        scores[obj.key] = Number(m.sdp_violations_count || 0);
        break;
      case 'unproven_exposure':
        scores[obj.key] = Number(f.observed_unproven || 0)
          + Number(f.proven_stale || 0)
          + Number(f.unobserved_knowledge_boundary || 0);
        break;
      default:
        scores[obj.key] = 0;
        break;
    }
  }
  return scores;
}

function armDominates(a, b, objectives) {
  let strictlyBetter = false;
  for (const obj of objectives) {
    const va = Number(a.objective_scores?.[obj.key] ?? 0);
    const vb = Number(b.objective_scores?.[obj.key] ?? 0);
    if (va > vb) return false;
    if (va < vb) strictlyBetter = true;
  }
  return strictlyBetter;
}

function peelParetoFronts(arms, objectives) {
  const n = arms.length;
  for (let i = 0; i < n; i++) {
    const domBy = [];
    for (let j = 0; j < n; j++) {
      if (i !== j && armDominates(arms[j], arms[i], objectives)) {
        domBy.push(arms[j].arm_id);
      }
    }
    domBy.sort();
    arms[i].dominated_by = domBy;
  }
  const remaining = new Array(n).fill(true);
  let assigned = 0;
  let rank = 1;
  const frontier = [];
  while (assigned < n) {
    const layer = [];
    for (let i = 0; i < n; i++) {
      if (!remaining[i]) continue;
      let dom = false;
      for (let j = 0; j < n; j++) {
        if (i !== j && remaining[j] && armDominates(arms[j], arms[i], objectives)) {
          dom = true;
          break;
        }
      }
      if (!dom) layer.push(i);
    }
    if (layer.length === 0) {
      for (let i = 0; i < n; i++) if (remaining[i]) layer.push(i);
    }
    for (const idx of layer) {
      remaining[idx] = false;
      arms[idx].pareto_rank = rank;
      arms[idx].pareto_optimal = rank === 1;
      if (rank === 1) frontier.push(arms[idx].arm_id);
      assigned += 1;
    }
    rank += 1;
  }
  frontier.sort();
  return frontier;
}







export function evaluateComparativeExperimentLocal({
  experimentId = '',
  title = 'Comparative spatial reasoning experiment',
  notes = '',
  objectives = null,
  arms = [],
  state = {},
} = {}) {
  const objCheck = resolveLocalObjectives(objectives);
  if (!objCheck.ok) return objCheck;
  const activeObjectives = objCheck.objectives;

  if (!Array.isArray(arms) || arms.length < EXPERIMENT_MIN_ARMS || arms.length > EXPERIMENT_MAX_ARMS) {
    return {
      ok: false,
      code: 'invalid_experiment',
      error: `arms count must be between ${EXPERIMENT_MIN_ARMS} and ${EXPERIMENT_MAX_ARMS}`,
    };
  }

  const seenIds = new Set();
  let commonStratum = '';
  const evaluated = [];
  const repoSet = new Set();
  const revSet = new Set();
  const staleArmIds = [];
  let unprovenTotal = 0;

  for (let i = 0; i < arms.length; i++) {
    const raw = arms[i] || {};
    const armId = String(raw.arm_id || raw.armId || (i === 0 ? 'baseline' : `variant-${i}`)).trim();
    if (!SAFE_EXP_ID_RE.test(armId) || armId.startsWith('-') || armId.startsWith('.') || armId.includes('..')) {
      return { ok: false, code: 'invalid_experiment', error: `invalid arm_id "${armId}"` };
    }
    if (seenIds.has(armId)) {
      return { ok: false, code: 'invalid_experiment', error: `duplicate arm_id "${armId}"` };
    }
    seenIds.add(armId);

    const repo = String(raw.repository || raw.repo_id || state?.repoScope || 'default').trim();
    if (!SAFE_REPO_ID_RE.test(repo) || repo.includes('..')) {
      return { ok: false, code: 'invalid_experiment', error: `arm "${armId}" has invalid repository "${repo}"` };
    }

    const stratum = String(raw.stratum || commonStratum || state?.stratum || 'code_graph').trim().toLowerCase();
    if (stratum !== 'code_graph' && stratum !== 'full_graph') {
      return { ok: false, code: 'invalid_experiment', error: `arm "${armId}" has invalid stratum "${stratum}"` };
    }
    if (!commonStratum) {
      commonStratum = stratum;
    } else if (stratum !== commonStratum) {
      return {
        ok: false,
        code: 'incompatible_comparison',
        error: `arm "${armId}" stratum "${stratum}" is incompatible with baseline stratum "${commonStratum}"`,
      };
    }

    const exprCheck = validateReasoningExpr(raw.expr);
    if (!exprCheck.ok) {
      return { ok: false, code: 'invalid_experiment', error: `arm "${armId}" invalid expr: ${exprCheck.error}` };
    }

    const armState = raw.state || state || {};
    const res = raw.result || evaluateReasoningLocal(armState, raw.expr, stratum);
    const ids = dedupSorted(Array.isArray(res.result_ids) ? res.result_ids : []);
    const rev = String(raw.rev || res.rev || armState.rev || 'HEAD').trim();
    const currentHead = String(raw.current_head_rev || raw.currentHeadRev || armState.currentHeadRev || '').trim();
    const stale = Boolean(currentHead && rev && rev !== 'HEAD' && currentHead.toLowerCase() !== rev.toLowerCase());
    const freshness = currentHead ? (stale ? 'stale_against_head' : 'current_at_head') : 'head_unknown';
    if (stale) staleArmIds.push(armId);

    const resultDigest = String(raw.result_digest || computeLocalResultDigest({ ...res, stratum, result_ids: ids }));
    const totalUniverse = Number(res.total_universe_count || 0);
    const coverageRatio = totalUniverse > 0 ? round6(ids.length / totalUniverse) : 0;
    const f = res.four_reality_breakdown || {};
    unprovenTotal += Number(f.observed_unproven || 0)
      + Number(f.proven_stale || 0)
      + Number(f.unobserved_knowledge_boundary || 0);

    repoSet.add(repo);
    revSet.add(`${repo}@${rev}`);

    evaluated.push({
      arm_id: armId,
      label: String(raw.label || armId).trim(),
      role: i === 0 ? 'baseline' : 'variant',
      investigation_id: String(raw.investigation_id || '').trim() || undefined,
      repository: repo,
      rev,
      tree_sha: String(res.tree_sha || raw.tree_sha || '').trim(),
      current_head_rev: currentHead || undefined,
      stale_against_head: stale,
      freshness_status: freshness,
      stratum,
      assumption: String(raw.assumption || '').trim() || undefined,
      expr: normalizeReasoningExpr(raw.expr),
      expr_digest: String(res.expr_digest || stableHexDigest(serializeReasoningExpr(raw.expr))),
      result_digest: resultDigest,
      result_count: ids.length,
      total_universe_count: totalUniverse,
      coverage_ratio: coverageRatio,
      result_ids: ids,
      induced_metrics: res.induced_metrics || {},
      four_reality_breakdown: f,
      objective_scores: computeArmObjectiveScores(res, activeObjectives),
      pareto_rank: 0,
      pareto_optimal: false,
      dominated_by: [],
    });
  }

  const paretoFrontier = peelParetoFronts(evaluated, activeObjectives);
  const baseline = evaluated[0];
  const comparisons = [];
  const variantDigests = [];
  const deltaDigests = [];
  const noExplanatoryIds = [];

  for (let i = 1; i < evaluated.length; i++) {
    const variant = evaluated[i];
    const baseSet = new Set(baseline.result_ids);
    const varSet = new Set(variant.result_ids);
    const onlyBaseline = baseline.result_ids.filter((id) => !varSet.has(id));
    const shared = baseline.result_ids.filter((id) => varSet.has(id));
    const onlyVariant = variant.result_ids.filter((id) => !baseSet.has(id));
    const unionCount = onlyBaseline.length + shared.length + onlyVariant.length;
    const jaccard = unionCount > 0 ? round6(shared.length / unionCount) : 1;
    const membershipSensitivity = round6(1 - jaccard);

    const bm = baseline.induced_metrics || {};
    const vm = variant.induced_metrics || {};
    const metricDelta = {
      delta_v: Number(vm.v || 0) - Number(bm.v || 0),
      delta_e_dir: Number(vm.e_dir || 0) - Number(bm.e_dir || 0),
      delta_e_undir: Number(vm.e_undir || 0) - Number(bm.e_undir || 0),
      delta_beta_0: Number(vm.beta_0 || 0) - Number(bm.beta_0 || 0),
      delta_beta_1: Number(vm.beta_1 || 0) - Number(bm.beta_1 || 0),
      delta_triangles_total: Number(vm.triangles_total || 0) - Number(bm.triangles_total || 0),
      delta_triangles_cyclic: Number(vm.triangles_cyclic || 0) - Number(bm.triangles_cyclic || 0),
      delta_sccs_count: Number(vm.sccs_count || 0) - Number(bm.sccs_count || 0),
      delta_sdp_violations_count: Number(vm.sdp_violations_count || 0) - Number(bm.sdp_violations_count || 0),
      delta_mean_instability: (vm.mean_instability != null && bm.mean_instability != null)
        ? round6(Number(vm.mean_instability) - Number(bm.mean_instability))
        : null,
      delta_hhi_in: (vm.hhi_in != null && bm.hhi_in != null)
        ? round6(Number(vm.hhi_in) - Number(bm.hhi_in))
        : null,
    };

    const bf = baseline.four_reality_breakdown || {};
    const vf = variant.four_reality_breakdown || {};
    const fourRealityDelta = {
      delta_verified_current: Number(vf.verified_current || 0) - Number(bf.verified_current || 0),
      delta_observed_unproven: Number(vf.observed_unproven || 0) - Number(bf.observed_unproven || 0),
      delta_proven_stale: Number(vf.proven_stale || 0) - Number(bf.proven_stale || 0),
      delta_intended_unobserved: Number(vf.intended_unobserved || 0) - Number(bf.intended_unobserved || 0),
      delta_potential_untouched: Number(vf.potential_untouched || 0) - Number(bf.potential_untouched || 0),
      delta_unobserved_knowledge_boundary: Number(vf.unobserved_knowledge_boundary || 0) - Number(bf.unobserved_knowledge_boundary || 0),
    };

    const num = Math.abs(metricDelta.delta_e_dir)
      + Math.abs(metricDelta.delta_beta_1)
      + Math.abs(metricDelta.delta_sccs_count)
      + Math.abs(metricDelta.delta_sdp_violations_count);
    const den = Math.max(Number(bm.e_dir || 0), Number(vm.e_dir || 0))
      + Math.max(Number(bm.beta_1 || 0), Number(vm.beta_1 || 0))
      + Math.max(Number(bm.sccs_count || 0), Number(vm.sccs_count || 0))
      + Math.max(Number(bm.sdp_violations_count || 0), Number(vm.sdp_violations_count || 0));
    const structuralSensitivity = den > 0 ? round6(Math.min(1, num / den)) : (num > 0 ? 1 : 0);

    const baseProofRatio = baseline.result_count > 0 ? Number(bf.verified_current || 0) / baseline.result_count : 0;
    const varProofRatio = variant.result_count > 0 ? Number(vf.verified_current || 0) / variant.result_count : 0;
    const proofCoverageDelta = round6(varProofRatio - baseProofRatio);

    const hasDiff = onlyBaseline.length > 0
      || onlyVariant.length > 0
      || metricDelta.delta_v !== 0
      || metricDelta.delta_e_dir !== 0
      || metricDelta.delta_beta_1 !== 0
      || metricDelta.delta_sccs_count !== 0
      || metricDelta.delta_sdp_violations_count !== 0
      || fourRealityDelta.delta_verified_current !== 0
      || fourRealityDelta.delta_observed_unproven !== 0
      || fourRealityDelta.delta_proven_stale !== 0;

    if (!hasDiff) noExplanatoryIds.push(variant.arm_id);

    const deltaDigest = stableHexDigest(JSON.stringify({
      baseline_digest: baseline.result_digest,
      variant_digest: variant.result_digest,
      only_baseline: onlyBaseline,
      shared,
      only_variant: onlyVariant,
      jaccard,
      metric_delta: metricDelta,
      four_reality_delta: fourRealityDelta,
      membership_sensitivity: membershipSensitivity,
      structural_sensitivity: structuralSensitivity,
    }));

    variantDigests.push(variant.result_digest);
    deltaDigests.push(deltaDigest);

    comparisons.push({
      baseline_arm_id: baseline.arm_id,
      variant_arm_id: variant.arm_id,
      baseline_label: baseline.label,
      variant_label: variant.label,
      baseline_digest: baseline.result_digest,
      variant_digest: variant.result_digest,
      delta_digest: deltaDigest,
      only_baseline: onlyBaseline,
      shared,
      only_variant: onlyVariant,
      only_baseline_count: onlyBaseline.length,
      shared_count: shared.length,
      only_variant_count: onlyVariant.length,
      jaccard,
      metric_delta: metricDelta,
      four_reality_delta: fourRealityDelta,
      membership_sensitivity: membershipSensitivity,
      structural_sensitivity: structuralSensitivity,
      proof_coverage_delta: proofCoverageDelta,
      explanatory_value: hasDiff,
      explanatory_reason: hasDiff
        ? 'Variant diverges from baseline in membership, induced topology, or governance proof coverage.'
        : 'Variant matches baseline identically across membership, induced topology, and governance proof buckets.',
    });
  }

  const baselineDigest = baseline.result_digest;
  const variantDigest = variantDigests.length === 1 ? variantDigests[0] : stableHexDigest(JSON.stringify(variantDigests));
  const deltaDigest = deltaDigests.length === 1 ? deltaDigests[0] : stableHexDigest(JSON.stringify(deltaDigests));
  const objKeys = activeObjectives.map((o) => o.key);
  const experimentDigest = stableHexDigest(JSON.stringify({
    schema_version: COMPARATIVE_EXPERIMENT_SCHEMA_VERSION,
    stratum: commonStratum,
    baseline_digest: baselineDigest,
    variant_digest: variantDigest,
    delta_digest: deltaDigest,
    objectives: objKeys,
    pareto_ranks: evaluated.map((a) => a.pareto_rank),
  }));

  const sensitivityRanking = comparisons
    .map((c, idx) => ({
      rank: 0,
      arm_id: evaluated[idx + 1].arm_id,
      label: evaluated[idx + 1].label,
      structural_sensitivity: c.structural_sensitivity,
      membership_sensitivity: c.membership_sensitivity,
      proof_coverage_delta: c.proof_coverage_delta,
      pareto_rank: evaluated[idx + 1].pareto_rank,
      pareto_optimal: evaluated[idx + 1].pareto_optimal,
      explanatory_value: c.explanatory_value,
    }))
    .sort((a, b) => (
      (b.structural_sensitivity - a.structural_sensitivity)
      || (b.membership_sensitivity - a.membership_sensitivity)
      || a.arm_id.localeCompare(b.arm_id)
    ))
    .map((entry, idx) => ({ ...entry, rank: idx + 1 }));

  const crossRepo = repoSet.size > 1;
  const atomicGlobal = !crossRepo && revSet.size === 1;
  const anyStale = staleArmIds.length > 0;

  const epistemicBoundaries = [
    {
      kind: 'metric_relativity',
      severity: 'info',
      detail: `Pareto dominance is strictly relative to ${objKeys.length} declared static graph objective(s) (${objKeys.join(', ')}) on stratum ${commonStratum}.`,
    },
    {
      kind: 'non_causal_boundary',
      severity: 'info',
      detail: 'Observed structural differences quantify static graph topology and governance bindings only; they do not predict runtime failures or authorize mutations.',
    },
  ];
  if (anyStale) {
    epistemicBoundaries.push({
      kind: 'stale_against_head',
      severity: 'warn',
      detail: `${staleArmIds.length} arm(s) evaluated against historical revision(s) behind current repository HEAD; historical provenance is preserved without silent HEAD substitution.`,
      arm_ids: staleArmIds,
    });
  }
  if (!atomicGlobal) {
    epistemicBoundaries.push({
      kind: 'non_atomic_snapshot',
      severity: 'info',
      detail: 'Arms span multiple repositories or Git revisions (atomic_global_snapshot: false); independent watermarks remain separate.',
    });
  }
  if (unprovenTotal > 0) {
    epistemicBoundaries.push({
      kind: 'coverage_uncertainty',
      severity: 'warn',
      detail: `${unprovenTotal} matched module observation(s) across arms fall in observed_unproven, proven_stale, or unobserved_knowledge_boundary states.`,
    });
  }
  if (noExplanatoryIds.length > 0) {
    epistemicBoundaries.push({
      kind: 'no_explanatory_delta',
      severity: 'info',
      detail: 'One or more variant arms matched baseline identically and add no explanatory value beyond baseline.',
      arm_ids: noExplanatoryIds,
    });
  }

  return {
    ok: true,
    schema_version: COMPARATIVE_EXPERIMENT_SCHEMA_VERSION,
    read_only: true,
    experiment_id: String(experimentId || `exp-${experimentDigest.slice(0, 12)}`),
    title: String(title || 'Comparative spatial reasoning experiment').trim(),
    notes: String(notes || '').trim() || undefined,
    baseline_arm_id: baseline.arm_id,
    baseline_digest: baselineDigest,
    variant_digest: variantDigest,
    delta_digest: deltaDigest,
    experiment_digest: experimentDigest,
    stratum: commonStratum,
    cross_repo: crossRepo,
    atomic_global_snapshot: atomicGlobal,
    any_stale_against_head: anyStale,
    stale_arm_ids: staleArmIds,
    objectives: activeObjectives,
    arms: evaluated,
    comparisons,
    pareto_frontier: paretoFrontier,
    sensitivity_ranking: sensitivityRanking,
    epistemic_boundaries: epistemicBoundaries,
    authority_boundary: EXPERIMENT_AUTHORITY_BOUNDARY,
  };
}
