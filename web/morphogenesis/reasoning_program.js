export const PROGRAM_SCHEMA_VERSION = 'darkmatter.reasoning_program.v1';
export const PROGRAM_MAX_STAGES = 8;
export const PROGRAM_MAX_AST_NODES = 32;
export const COUNTERFACTUAL_MAX_CUT_EDGES = 8;
export const COUNTERFACTUAL_EPISTEMIC_CLASS = 'hypothetical_structural_perturbation_copy';
export const COUNTERFACTUAL_BANNER_TEXT = 'HYPOTHETICAL STRUCTURAL PERTURBATION (COPY)';
export const COUNTERFACTUAL_RECESS_Y = -0.18;
export const STAGE_FILAMENT_CAP = 24;
export const WENDLAND_MAX_KERNELS = 16;
export const WENDLAND_DEFAULT_SIGMA = 1.65;

const STAGE_ID_RE = /^[a-z][a-z0-9_]{0,31}$/;
const VALID_STRATA = new Set(['code_graph', 'full_graph']);
const VALID_NARROW_FIELDS = new Set(['affected_modules', 'freed_from_scc', 'cascade_sdp_modules']);
const VALID_SURGICAL_MODES = new Set(['articulation_points', 'bridges', 'mfas', 'scc_core']);
const VALID_CF_OPS = new Set(['omit_edge', 'isolate_module', 'sever_cut_set']);

function exprChildren(expr) {
  if (!expr || typeof expr !== 'object') return [];
  if (Array.isArray(expr.children) && expr.children.length > 0) return expr.children;
  if (expr.left && expr.right) return [expr.left, expr.right];
  if (expr.child) return [expr.child];
  if (expr.left) return [expr.left];
  return [];
}

function collectExprNodesAndDeps(expr, depth, deps) {
  if (!expr || typeof expr !== 'object') {
    throw new Error('Expression node must be an object');
  }
  if (depth > 8) {
    throw new Error('Expression exceeds max depth 8');
  }
  const op = String(expr.op || '').trim().toLowerCase();
  if (!op) throw new Error('Expression node requires op');
  let count = 1;
  if (op === 'stage_ref') {
    const sid = String(expr.stage_id || '').trim();
    if (!STAGE_ID_RE.test(sid)) throw new Error(`Invalid stage_ref stage_id "${sid}"`);
    deps.add(sid);
    return count;
  }
  if (op === 'narrow') {
    const sid = String(expr.stage_id || '').trim();
    const field = String(expr.field || '').trim().toLowerCase();
    if (!STAGE_ID_RE.test(sid)) throw new Error(`Invalid narrow stage_id "${sid}"`);
    if (!VALID_NARROW_FIELDS.has(field)) throw new Error(`Invalid narrow field "${field}"`);
    deps.add(sid);
    return count;
  }
  const kids = exprChildren(expr);
  for (const k of kids) {
    count += collectExprNodesAndDeps(k, depth + 1, deps);
  }
  return count;
}

function inferExprType(stageID, expr, stageStratum, typeEnv) {
  const op = String(expr.op || '').trim().toLowerCase();
  if (op === 'stage_ref') {
    const t = typeEnv.get(String(expr.stage_id || '').trim());
    if (!t) throw new Error(`Stage "${stageID}" references unknown stage "${expr.stage_id}"`);
    return t;
  }
  if (op === 'narrow') {
    const src = typeEnv.get(String(expr.stage_id || '').trim());
    if (!src) throw new Error(`Stage "${stageID}" narrow references unknown stage "${expr.stage_id}"`);
    if (src.kind !== 'CounterfactualDelta' && src.kind !== 'design_space_result') {
      throw new Error(`Stage "${stageID}" narrow requires CounterfactualDelta or design_space_result, got ${src.kind}`);
    }
    if (src.kind === 'design_space_result' && String(expr.field || '').trim().toLowerCase() !== 'affected_modules') {
      throw new Error(`Stage "${stageID}" narrow on design_space_result supports field affected_modules`);
    }
    return { kind: 'EntitySet', stratum: src.stratum, hypotheticalDerived: true };
  }
  if (op === 'union' || op === 'intersect' || op === 'difference' || op === 'compare') {
    const kids = exprChildren(expr);
    if (kids.length < 2) throw new Error(`Stage "${stageID}" operator "${op}" requires at least 2 operands`);
    let baseStratum = '';
    let hyp = false;
    for (let i = 0; i < kids.length; i++) {
      const ct = inferExprType(stageID, kids[i], stageStratum, typeEnv);
      if (ct.kind !== 'EntitySet') {
        throw new Error(`Stage "${stageID}" operator "${op}" requires EntitySet operands, got ${ct.kind}`);
      }
      if (!baseStratum) baseStratum = ct.stratum;
      else if (ct.stratum !== baseStratum) {
        throw new Error(`Stratum mismatch in stage "${stageID}": cannot mix EntitySet<${baseStratum}> with EntitySet<${ct.stratum}>`);
      }
      if (ct.hypotheticalDerived) hyp = true;
    }
    return {
      kind: op === 'compare' ? 'ComparisonDiff' : 'EntitySet',
      stratum: baseStratum,
      hypotheticalDerived: hyp,
    };
  }
  if (op === 'project') {
    const kids = exprChildren(expr);
    if (kids.length !== 1) throw new Error(`Stage "${stageID}" project requires 1 operand`);
    const ct = inferExprType(stageID, kids[0], stageStratum, typeEnv);
    if (ct.kind !== 'EntitySet' && ct.kind !== 'GovernanceSet') {
      throw new Error(`Stage "${stageID}" project requires EntitySet or GovernanceSet, got ${ct.kind}`);
    }
    const target = String(expr.target || '').trim().toLowerCase();
    return {
      kind: target === 'governance' ? 'GovernanceSet' : 'EntitySet',
      stratum: ct.stratum,
      hypotheticalDerived: ct.hypotheticalDerived,
    };
  }
  if (op === 'decompose') {
    const kids = exprChildren(expr);
    if (kids.length !== 1) throw new Error(`Stage "${stageID}" decompose requires 1 operand`);
    const ct = inferExprType(stageID, kids[0], stageStratum, typeEnv);
    if (ct.kind !== 'EntitySet') {
      throw new Error(`Stage "${stageID}" decompose requires EntitySet, got ${ct.kind}`);
    }
    return { kind: 'PartitionMap', stratum: ct.stratum, hypotheticalDerived: ct.hypotheticalDerived };
  }
  const st = String(expr.stratum || '').trim().toLowerCase() || stageStratum;
  return { kind: 'EntitySet', stratum: st, hypotheticalDerived: false };
}





export function validateReasoningProgram(program) {
  if (!program || typeof program !== 'object') {
    return { ok: false, error: 'Program must be an object' };
  }
  const defaultStratum = String(program.stratum || 'code_graph').trim().toLowerCase();
  if (!VALID_STRATA.has(defaultStratum)) {
    return { ok: false, error: `Invalid program stratum "${program.stratum}"` };
  }
  const stages = Array.isArray(program.stages) ? program.stages : [];
  if (stages.length < 1 || stages.length > PROGRAM_MAX_STAGES) {
    return { ok: false, error: `Stage count ${stages.length} out of bounds [1..${PROGRAM_MAX_STAGES}]` };
  }

  const stageByID = new Map();
  const stageIdx = new Map();
  const depsByStage = new Map();
  let totalNodes = 0;

  try {
    for (let i = 0; i < stages.length; i++) {
      const st = stages[i];
      const id = String(st?.id || '').trim();
      if (!STAGE_ID_RE.test(id)) {
        throw new Error(`Invalid stage id "${st?.id}" (must match ^[a-z][a-z0-9_]{0,31}$)`);
      }
      if (stageByID.has(id)) {
        throw new Error(`Duplicate stage id "${id}"`);
      }
      const kind = String(st.kind || (st.perturbation ? 'counterfactual' : st.narrow ? 'narrow' : st.surgical ? 'surgical' : st.design_space_eval ? 'design_space_eval' : 'expr')).trim().toLowerCase();
      const stratum = String(st.stratum || defaultStratum).trim().toLowerCase();
      if (!VALID_STRATA.has(stratum)) {
        throw new Error(`Stage "${id}" has invalid stratum "${st.stratum}"`);
      }

      const deps = new Set();
      if (kind === 'expr') {
        totalNodes += collectExprNodesAndDeps(st.expr, 1, deps);
      } else if (kind === 'counterfactual') {
        const op = String(st.perturbation?.op || '').trim().toLowerCase();
        if (!VALID_CF_OPS.has(op)) {
          throw new Error(`Stage "${id}" unsupported counterfactual op "${op}"`);
        }
        if (op === 'sever_cut_set') {
          const edges = Array.isArray(st.perturbation?.edges) ? st.perturbation.edges : [];
          if (edges.length < 1 || edges.length > COUNTERFACTUAL_MAX_CUT_EDGES) {
            throw new Error(`Stage "${id}" sever_cut_set requires 1..${COUNTERFACTUAL_MAX_CUT_EDGES} edges`);
          }
        }
        totalNodes += 1;
      } else if (kind === 'narrow') {
        const refID = String(st.narrow?.stage_id || '').trim();
        const field = String(st.narrow?.field || '').trim().toLowerCase();
        if (!STAGE_ID_RE.test(refID)) throw new Error(`Stage "${id}" invalid narrow stage_id "${refID}"`);
        if (!VALID_NARROW_FIELDS.has(field)) throw new Error(`Stage "${id}" invalid narrow field "${field}"`);
        deps.add(refID);
        totalNodes += 1;
      } else if (kind === 'surgical') {
        const mode = String(st.surgical?.mode || '').trim().toLowerCase();
        if (!VALID_SURGICAL_MODES.has(mode)) throw new Error(`Stage "${id}" invalid surgical mode "${mode}"`);
        totalNodes += 1;
      } else if (kind === 'design_space_eval') {
        const spec = st.design_space_eval;
        const refID = String(spec?.stage_id || spec?.input_stage_id || '').trim();
        if (!STAGE_ID_RE.test(refID)) throw new Error(`Stage "${id}" invalid design_space_eval stage_id "${refID}"`);
        const maxC = Number(spec?.max_candidates ?? 16);
        if (!Number.isInteger(maxC) || maxC < 1 || maxC > 24) {
          throw new Error(`Stage "${id}" design_space_eval max_candidates must be in [1..24]`);
        }
        deps.add(refID);
        totalNodes += 1;
      } else {
        throw new Error(`Stage "${id}" unsupported kind "${kind}"`);
      }

      if (totalNodes > PROGRAM_MAX_AST_NODES) {
        throw new Error(`Total AST nodes ${totalNodes} exceeds budget ${PROGRAM_MAX_AST_NODES}`);
      }
      stageByID.set(id, { ...st, id, kind, stratum });
      stageIdx.set(id, i);
      depsByStage.set(id, Array.from(deps).sort());
    }


    const inDeg = new Map();
    const dependents = new Map();
    for (const id of stageByID.keys()) {
      inDeg.set(id, 0);
      dependents.set(id, []);
    }
    for (const [id, deps] of depsByStage.entries()) {
      for (const dep of deps) {
        if (!stageByID.has(dep)) {
          throw new Error(`Stage "${id}" references undefined stage "${dep}"`);
        }
        if (dep === id) {
          throw new Error(`Stage "${id}" cannot reference itself`);
        }
        dependents.get(dep).push(id);
        inDeg.set(id, inDeg.get(id) + 1);
      }
    }
    const ready = [];
    for (const [id, d] of inDeg.entries()) {
      if (d === 0) ready.push(id);
    }
    ready.sort((a, b) => stageIdx.get(a) - stageIdx.get(b));
    const order = [];
    while (ready.length > 0) {
      const cur = ready.shift();
      order.push(cur);
      for (const nxt of dependents.get(cur)) {
        const nextDeg = inDeg.get(nxt) - 1;
        inDeg.set(nxt, nextDeg);
        if (nextDeg === 0) {
          ready.push(nxt);
          ready.sort((a, b) => stageIdx.get(a) - stageIdx.get(b));
        }
      }
    }
    if (order.length !== stageByID.size) {
      throw new Error('Program contains a cyclic stage dependency');
    }


    const typeEnv = new Map();
    for (const id of order) {
      const st = stageByID.get(id);
      if (st.kind === 'counterfactual') {
        typeEnv.set(id, { kind: 'CounterfactualDelta', stratum: st.stratum, hypotheticalDerived: true });
      } else if (st.kind === 'surgical') {
        typeEnv.set(id, { kind: 'EntitySet', stratum: st.stratum, hypotheticalDerived: false });
      } else if (st.kind === 'narrow') {
        const src = typeEnv.get(st.narrow.stage_id);
        if (!src || (src.kind !== 'CounterfactualDelta' && src.kind !== 'design_space_result')) {
          throw new Error(`Stage "${id}" narrow requires CounterfactualDelta or design_space_result source`);
        }
        if (src.kind === 'design_space_result' && String(st.narrow.field || '').trim().toLowerCase() !== 'affected_modules') {
          throw new Error(`Stage "${id}" narrow on design_space_result supports field affected_modules`);
        }
        typeEnv.set(id, { kind: 'EntitySet', stratum: src.stratum, hypotheticalDerived: true });
      } else if (st.kind === 'design_space_eval') {
        const refID = String(st.design_space_eval?.stage_id || st.design_space_eval?.input_stage_id || '').trim();
        const src = typeEnv.get(refID);
        if (!src || src.kind !== 'EntitySet') {
          throw new Error(`Stage "${id}" design_space_eval requires EntitySet upstream stage`);
        }
        if (st.stratum && src.stratum && st.stratum !== src.stratum) {
          throw new Error(`Stratum mismatch in stage "${id}": ${st.stratum} vs ${src.stratum}`);
        }
        typeEnv.set(id, { kind: 'design_space_result', stratum: src.stratum, hypotheticalDerived: true });
      } else {
        typeEnv.set(id, inferExprType(id, st.expr, st.stratum, typeEnv));
      }
    }

    return {
      ok: true,
      executionOrder: order,
      totalAstNodes: totalNodes,
      typesByStage: Object.fromEntries(typeEnv.entries()),
      depsByStage: Object.fromEntries(depsByStage.entries()),
    };
  } catch (err) {
    return { ok: false, error: err?.message || String(err) };
  }
}





export function wendlandC2(r, sigma = WENDLAND_DEFAULT_SIGMA) {
  const s = Math.max(1e-4, Number(sigma) || WENDLAND_DEFAULT_SIGMA);
  const q = Math.abs(Number(r) || 0) / s;
  if (q >= 1.0) return 0.0;
  const u = 1.0 - q;
  const u2 = u * u;
  return u2 * u2 * (4.0 * q + 1.0);
}





export function buildWendlandKernelField(entries = [], sigma = WENDLAND_DEFAULT_SIGMA) {
  const s = Math.max(0.35, Math.min(4.0, Number(sigma) || WENDLAND_DEFAULT_SIGMA));
  const valid = [];
  for (const item of Array.isArray(entries) ? entries : []) {
    const x = Number(item?.x);
    const z = Number(item?.z);
    const w = Number(item?.weight);
    if (!Number.isFinite(x) || !Number.isFinite(z) || !Number.isFinite(w) || w <= 0) continue;
    valid.push({ id: String(item.id || ''), x, z, weight: w });
  }
  valid.sort((a, b) => (b.weight - a.weight) || a.id.localeCompare(b.id));
  const top = valid.slice(0, WENDLAND_MAX_KERNELS);
  const maxW = top.length > 0 ? top[0].weight : 1.0;

  const packed = new Float32Array(WENDLAND_MAX_KERNELS * 4);
  for (let i = 0; i < top.length; i++) {
    packed[i * 4 + 0] = top[i].x;
    packed[i * 4 + 1] = top[i].z;
    packed[i * 4 + 2] = Math.min(1.0, top[i].weight / Math.max(1e-6, maxW));
    packed[i * 4 + 3] = 1.0;
  }
  return {
    sigma: Math.round(s * 100) / 100,
    count: top.length,
    packed,
    formula: 'phi(r) = (1 - r/sigma)^4 * (4r/sigma + 1), r < sigma',
  };
}








export function buildCounterfactualVisualOverlay(cfResult, renderPosMap) {
  if (!cfResult || typeof cfResult !== 'object') {
    return null;
  }
  const posFor = (id) => {
    if (!renderPosMap) return null;
    if (renderPosMap instanceof Map) {
      if (renderPosMap.has(id)) return renderPosMap.get(id);
      if (renderPosMap.has('mod::' + id)) return renderPosMap.get('mod::' + id);
      for (const [k, v] of renderPosMap.entries()) {
        if (k === id || k.endsWith('::' + id)) return v;
      }
      return null;
    }
    return renderPosMap[id] || renderPosMap['mod::' + id] || null;
  };

  const severedEdges = [];
  const shearMap = new Map();
  for (const edge of Array.isArray(cfResult.removed_edges) ? cfResult.removed_edges : []) {
    const pFrom = posFor(edge.from);
    const pTo = posFor(edge.to);
    if (pFrom && pTo) {
      severedEdges.push({
        from: edge.from,
        to: edge.to,
        p0: [pFrom[0], pFrom[1], pFrom[2]],
        p1: [pTo[0], pTo[1], pTo[2]],
      });
    }
    if (pFrom && !shearMap.has(edge.from)) {
      shearMap.set(edge.from, { id: edge.from, pos: [pFrom[0], pFrom[1], pFrom[2]], role: 'cut_endpoint' });
    }
    if (pTo && !shearMap.has(edge.to)) {
      shearMap.set(edge.to, { id: edge.to, pos: [pTo[0], pTo[1], pTo[2]], role: 'cut_endpoint' });
    }
  }
  if (cfResult.isolated_module) {
    const pIso = posFor(cfResult.isolated_module);
    if (pIso) {
      shearMap.set(cfResult.isolated_module, {
        id: cfResult.isolated_module,
        pos: [pIso[0], pIso[1], pIso[2]],
        role: 'isolated_module',
      });
    }
  }

  const recessedPlinths = [];
  const affected = Array.isArray(cfResult.affected_modules) ? cfResult.affected_modules : [];
  for (const id of affected) {
    const p = posFor(id);
    if (p) {
      recessedPlinths.push({
        id,
        pos: [p[0], p[1] + COUNTERFACTUAL_RECESS_Y, p[2]],
        recessY: COUNTERFACTUAL_RECESS_Y,
      });
    }
  }

  return {
    active: true,
    bannerText: COUNTERFACTUAL_BANNER_TEXT,
    epistemicClass: cfResult.epistemic_class || COUNTERFACTUAL_EPISTEMIC_CLASS,
    mutatesRepository: false,
    governanceAuthority: 'none',
    severedEdges,
    shearCollars: Array.from(shearMap.values()),
    recessedPlinths,
    delta: cfResult.delta || null,
  };
}





export function buildStageLineageFilaments(programResult, renderPosMap) {
  const stages = Array.isArray(programResult?.stages) ? programResult.stages : [];
  if (stages.length < 2 || !renderPosMap) return [];

  const centroidOf = (ids) => {
    let sx = 0, sy = 0, sz = 0, n = 0;
    for (const id of Array.isArray(ids) ? ids : []) {
      const p = renderPosMap instanceof Map ? renderPosMap.get(id) : renderPosMap[id];
      if (!p) continue;
      sx += p[0]; sy += p[1]; sz += p[2]; n++;
    }
    if (n === 0) return null;
    return [sx / n, sy / n + 0.14, sz / n];
  };

  const centroids = new Map();
  for (const st of stages) {
    const c = centroidOf(st.result_ids);
    if (c) centroids.set(st.id, c);
  }

  const filaments = [];
  for (const st of stages) {
    const target = centroids.get(st.id);
    if (!target) continue;
    for (const dep of Array.isArray(st.depends_on) ? st.depends_on : []) {
      const src = centroids.get(dep);
      if (!src) continue;
      filaments.push({
        fromStage: dep,
        toStage: st.id,
        p0: src,
        p1: target,
        hypotheticalDerived: Boolean(st.hypothetical_derived),
      });
      if (filaments.length >= STAGE_FILAMENT_CAP) return filaments;
    }
  }
  return filaments;
}




export function buildMFASCounterfactualProgram(surgicalResult, stratum = 'code_graph') {
  const sccs = Array.isArray(surgicalResult?.mfas?.sccs) ? surgicalResult.mfas.sccs : [];
  if (sccs.length === 0 || !Array.isArray(sccs[0].cut_edges) || sccs[0].cut_edges.length === 0) {
    return null;
  }
  const cutEdges = sccs[0].cut_edges.slice(0, COUNTERFACTUAL_MAX_CUT_EDGES).map((e) => ({
    from: e.from,
    to: e.to,
  }));
  const perturbation = cutEdges.length === 1
    ? { op: 'omit_edge', from: cutEdges[0].from, to: cutEdges[0].to, stratum }
    : { op: 'sever_cut_set', edges: cutEdges, stratum };

  return {
    schema_version: PROGRAM_SCHEMA_VERSION,
    title: `Exact MFAS Counterfactual Cut (k=${cutEdges.length})`,
    stratum,
    stages: [
      { id: 'step_1', label: 'Exact MFAS Cut Endpoints', kind: 'surgical', surgical: { mode: 'mfas', max_k: 4 } },
      { id: 'step_2', label: `Hypothetical Cut (${cutEdges.length} edge${cutEdges.length === 1 ? '' : 's'})`, kind: 'counterfactual', perturbation },
      { id: 'step_3', label: 'Narrow Freed SCC Modules', kind: 'narrow', narrow: { stage_id: 'step_2', field: 'freed_from_scc' } },
      {
        id: 'step_4',
        label: 'Unproven Freed Modules',
        kind: 'expr',
        expr: {
          op: 'intersect',
          children: [
            { op: 'stage_ref', stage_id: 'step_3' },
            { op: 'four_reality', state: 'observed_unproven' },
          ],
        },
      },
    ],
  };
}




export function buildArticulationFulcrumProgram(surgicalResult, stratum = 'code_graph') {
  const aps = Array.isArray(surgicalResult?.articulation_and_bridges?.articulation_points)
    ? surgicalResult.articulation_and_bridges.articulation_points
    : [];
  if (aps.length === 0) return null;
  const primary = aps.find((a) => a.cb_dir === 0) || aps[0];
  return {
    schema_version: PROGRAM_SCHEMA_VERSION,
    title: `Articulation Fulcrum Investigation (${primary.module_id})`,
    stratum,
    stages: [
      { id: 'step_1', label: 'Tarjan Articulation Points', kind: 'surgical', surgical: { mode: 'articulation_points' } },
      { id: 'step_2', label: `Isolate ${primary.module_id} (Copy)`, kind: 'counterfactual', perturbation: { op: 'isolate_module', module_id: primary.module_id, stratum } },
      { id: 'step_3', label: 'Narrow Affected Modules', kind: 'narrow', narrow: { stage_id: 'step_2', field: 'affected_modules' } },
      {
        id: 'step_4',
        label: '4-Reality Partition',
        kind: 'expr',
        expr: {
          op: 'decompose',
          axis: 'four_reality',
          children: [{ op: 'stage_ref', stage_id: 'step_3' }],
        },
      },
    ],
  };
}





export function buildDesignSpaceEvalProgram({
  scopeMode = 'scc_core',
  selectedObjectives = ['after_scc_nodes', 'after_sdp_violations', 'after_hhi_in', 'affected_modules_count'],
  maxCandidates = 16,
  stratum = 'code_graph',
  title = '',
} = {}) {
  const safeStratum = stratum === 'full_graph' ? 'full_graph' : 'code_graph';
  const mode = scopeMode === 'articulation_points' ? 'articulation_points' : 'scc_core';
  const step1 = mode === 'articulation_points'
    ? {
        id: 'step_1',
        label: 'Observed Articulation Fulcrums',
        kind: 'surgical',
        surgical: { mode: 'articulation_points' },
      }
    : {
        id: 'step_1',
        label: 'Observed SCC Core Modules',
        kind: 'expr',
        expr: { op: 'filter_metric', metric: 'in_scc', cmp: '==' },
      };

  return {
    schema_version: PROGRAM_SCHEMA_VERSION,
    title: title || (mode === 'articulation_points'
      ? 'Articulation-Scoped Pareto Design Space'
      : 'SCC-Core Scoped Pareto Design Space'),
    stratum: safeStratum,
    stages: [
      step1,
      {
        id: 'step_2',
        label: 'Scoped Multi-Objective Pareto Evaluation',
        kind: 'design_space_eval',
        design_space_eval: {
          stage_id: 'step_1',
          selected_objectives: Array.isArray(selectedObjectives) && selectedObjectives.length >= 2
            ? [...selectedObjectives]
            : ['after_scc_nodes', 'after_sdp_violations', 'after_hhi_in', 'affected_modules_count'],
          max_candidates: Math.max(1, Math.min(24, Number(maxCandidates) || 16)),
        },
      },
    ],
  };
}






export function evaluateLocalReasoningProgram(scene, metricsPayload, program, evaluators = {}) {
  const validation = validateReasoningProgram(program);
  if (!validation.ok) {
    return {
      ok: false,
      error: validation.error || 'Invalid analytical DAG program.',
    };
  }

  const entities = Array.isArray(scene?.entities) ? scene.entities : [];
  const allIds = entities
    .filter((e) => !e?.key?.kind || e.key.kind === 'source_component' || program.stratum === 'full_graph')
    .map((e) => String(e?.key?.id || e?.id || e?.label || e?.canonical_id || ''))
    .filter(Boolean);

  const stageResults = [];
  const stageById = new Map();
  let anyHypothetical = false;

  for (const st of program.stages) {
    const kind = String(st.kind || '');
    let matched = [];
    let hypotheticalDerived = false;
    let payload = null;

    if (kind === 'expr') {
      const expr = st.expr || {};
      if (expr.op === 'filter_metric' && expr.metric === 'in_scc') {
        const surgical = typeof evaluators.evaluateSurgical === 'function'
          ? evaluators.evaluateSurgical(scene, metricsPayload, program.stratum)
          : null;
        const cutSet = new Set();
        for (const e of (surgical?.mfas?.cut_edges || [])) {
          cutSet.add(e.from);
          cutSet.add(e.to);
        }
        matched = Array.from(cutSet).sort();
      } else if (Array.isArray(expr.ids)) {
        matched = expr.ids.map(String);
      } else {
        matched = allIds.slice(0, 12);
      }
    } else if (kind === 'surgical') {
      const surgical = typeof evaluators.evaluateSurgical === 'function'
        ? evaluators.evaluateSurgical(scene, metricsPayload, program.stratum)
        : null;
      payload = surgical;
      const aps = (surgical?.articulation_and_bridges?.articulation_points || []).map((a) => a.module_id);
      const cuts = (surgical?.mfas?.cut_edges || []).flatMap((e) => [e.from, e.to]);
      matched = Array.from(new Set(st.surgical?.mode === 'articulation_points' ? aps : [...aps, ...cuts])).sort();
    } else if (kind === 'set_op') {
      const left = stageById.get(st.set_op?.left_stage_id);
      const right = stageById.get(st.set_op?.right_stage_id);
      hypotheticalDerived = Boolean(left?.hypothetical_derived || right?.hypothetical_derived);
      const lSet = new Set(left?.matched_modules || []);
      const rSet = new Set(right?.matched_modules || []);
      const op = String(st.set_op?.op || 'union');
      if (op === 'intersect') {
        matched = Array.from(lSet).filter((x) => rSet.has(x)).sort();
      } else if (op === 'diff') {
        matched = Array.from(lSet).filter((x) => !rSet.has(x)).sort();
      } else {
        matched = Array.from(new Set([...lSet, ...rSet])).sort();
      }
    } else if (kind === 'counterfactual') {
      hypotheticalDerived = true;
      const cf = typeof evaluators.evaluateCounterfactual === 'function'
        ? evaluators.evaluateCounterfactual(scene, metricsPayload, st.counterfactual || {}, program.stratum)
        : null;
      payload = cf;
      matched = Array.isArray(cf?.affected_modules) ? cf.affected_modules : [];
    } else if (kind === 'design_space_eval') {
      hypotheticalDerived = true;
      const src = stageById.get(st.design_space_eval?.stage_id);
      const focusMod = src?.matched_modules?.[0] || '';
      const ds = typeof evaluators.evaluateDesignSpace === 'function'
        ? evaluators.evaluateDesignSpace(scene, metricsPayload, {
            selectedObjectives: st.design_space_eval?.selected_objectives,
            focusModule: focusMod,
            maxCandidates: st.design_space_eval?.max_candidates || 16,
            stratum: program.stratum,
          })
        : null;
      payload = ds;
      matched = src?.matched_modules ? [...src.matched_modules] : allIds.slice(0, 8);
    }

    if (hypotheticalDerived) anyHypothetical = true;
    const rec = {
      id: st.id,
      label: st.label || st.id,
      kind,
      matched_modules: matched,
      matched_count: matched.length,
      hypothetical_derived: hypotheticalDerived,
      epistemic_class: hypotheticalDerived ? COUNTERFACTUAL_EPISTEMIC_CLASS : 'observed_projection',
      payload,
    };
    stageResults.push(rec);
    stageById.set(st.id, rec);
  }

  return {
    ok: true,
    schema_version: 'darkmatter.program_result.v1',
    read_only: true,
    mutates_repository: false,
    proves_runtime_behavior: false,
    title: program.title || 'Analytical DAG Program',
    stratum: program.stratum || 'code_graph',
    hypothetical_derived: anyHypothetical,
    stages: stageResults,
    final_stage: stageResults[stageResults.length - 1] || null,
  };
}
