export const DESIGN_SPACE_SCHEMA = 'darkmatter.design_space.v1';
export const TEMPORAL_DESIGN_SPACE_SCHEMA = 'darkmatter.temporal_design_space.v1';
export const TEMPORAL_EPISTEMIC_KIND = 'hypothetical_structural_perturbation_copy';
export const SENSITIVITY_SPECTRUM_SCHEMA = 'darkmatter.sensitivity_spectrum.v1';
export const CLOUD_BOUNDED_SCOPE = 'cloud_bounded_projection_scope';
export const PARETO_EPSILON = 1e-9;
export const SENSITIVITY_SIGMA_DEFAULT = 1.45;
export const WENDLAND_MAX_SENSITIVITY_KERNELS = 16;

export const PARETO_GUARDRAIL_TEXT =
  'Pareto frontier reflects strict non-dominance solely across the explicitly selected structural metrics; it does NOT represent an objectively optimal software architecture, runtime reliability, or implementation cost.';

export const PARETO_NON_OPTIMALITY_STATEMENT =
  'Pareto frontier represents tradeoffs among explicitly selected metrics, not an objectively optimal software architecture.';

export const SENSITIVITY_CLASSES = Object.freeze([
  'fragility_cliff',
  'rebound_trap',
  'super_linear_leverage',
  'improvement',
  'neutral_or_local',
]);

const SENSITIVITY_CLASS_SET = new Set(SENSITIVITY_CLASSES);

export const SENSITIVITY_CLASS_PRIORITY = Object.freeze({
  fragility_cliff: 4,
  rebound_trap: 3,
  super_linear_leverage: 2,
  improvement: 1,
  neutral_or_local: 0,
});


export const SENSITIVITY_CLASS_CODE = Object.freeze({
  fragility_cliff: 4.0,
  rebound_trap: 3.0,
  super_linear_leverage: 2.0,
  improvement: 1.0,
  neutral_or_local: 0.0,
});

function toFiniteOrNull(v) {
  if (v === null || v === undefined || typeof v === 'boolean') return null;
  if (typeof v === 'string' && v.trim() === '') return null;
  if (typeof v === 'object') return null;
  const n = Number(v);
  return Number.isFinite(n) ? n : null;
}

function cmpAscii(a, b) {
  const sa = String(a ?? '');
  const sb = String(b ?? '');
  if (sa < sb) return -1;
  if (sa > sb) return 1;
  return 0;
}

function roundMetric(val) {
  if (!Number.isFinite(val)) return null;
  return Math.round(val * 1e6) / 1e6;
}

function formatNumberCompact(v, unit) {
  if (v === null || !Number.isFinite(v)) return 'unavailable';
  const isFloatUnit = unit === 'HHI' || unit === 'C_B';
  if (isFloatUnit || Math.abs(v - Math.round(v)) > 1e-6) {
    return v.toFixed(4).replace(/\.?0+$/, '');
  }
  return String(Math.round(v));
}

function extractObjectiveValue(cand, primarySection, goFamilyKey, fieldName) {
  if (!cand || typeof cand !== 'object') return null;
  const primary = cand[primarySection];
  if (primary && typeof primary === 'object' && Object.prototype.hasOwnProperty.call(primary, fieldName)) {
    return toFiniteOrNull(primary[fieldName]);
  }
  const vec = cand.objective_vector;
  if (vec && typeof vec === 'object' && Object.prototype.hasOwnProperty.call(vec, fieldName)) {
    return toFiniteOrNull(vec[fieldName]);
  }
  const fam = cand.objectives?.[goFamilyKey];
  if (fam && typeof fam === 'object' && Object.prototype.hasOwnProperty.call(fam, fieldName)) {
    return toFiniteOrNull(fam[fieldName]);
  }
  return null;
}

export const OBJECTIVE_REGISTRY = Object.freeze([
  Object.freeze({
    id: 'after_scc_nodes',
    label: 'Residual SCC Nodes',
    shortLabel: 'SCC Nodes',
    family: 'Cycles',
    unit: 'nodes',
    direction: 'minimize',
    extract(cand) {
      return extractObjectiveValue(cand, 'metrics', 'dependency_cycles', 'after_scc_nodes');
    },
  }),
  Object.freeze({
    id: 'after_beta_1',
    label: 'First Betti Number (Beta-1)',
    shortLabel: 'Beta-1',
    family: 'Cycles',
    unit: 'rank',
    direction: 'minimize',
    extract(cand) {
      return extractObjectiveValue(cand, 'metrics', 'dependency_cycles', 'after_beta_1');
    },
  }),
  Object.freeze({
    id: 'after_sdp_violations',
    label: 'SDP Violations After Cut',
    shortLabel: 'SDP Inversions',
    family: 'Stability',
    unit: 'inversions',
    direction: 'minimize',
    extract(cand) {
      return extractObjectiveValue(cand, 'metrics', 'interface_stability', 'after_sdp_violations');
    },
  }),
  Object.freeze({
    id: 'after_hhi_in',
    label: 'In-Degree Concentration (HHI)',
    shortLabel: 'HHI (in)',
    family: 'Concentration',
    unit: 'HHI',
    direction: 'minimize',
    extract(cand) {
      return extractObjectiveValue(cand, 'metrics', 'structural_concentration', 'after_hhi_in');
    },
  }),
  Object.freeze({
    id: 'after_max_cb_dir',
    label: 'Peak Directed Betweenness (C_B)',
    shortLabel: 'Max C_B',
    family: 'Concentration',
    unit: 'C_B',
    direction: 'minimize',
    extract(cand) {
      return extractObjectiveValue(cand, 'metrics', 'structural_concentration', 'after_max_cb_dir');
    },
  }),
  Object.freeze({
    id: 'delta_reachability_pairs',
    label: 'Reachability Pair Delta',
    shortLabel: 'Delta Reach',
    family: 'Coupling',
    unit: 'pairs',
    direction: 'minimize',
    extract(cand) {
      return extractObjectiveValue(cand, 'metrics', 'coupling', 'delta_reachability_pairs');
    },
  }),
  Object.freeze({
    id: 'affected_modules_count',
    label: 'Affected Modules Scope',
    shortLabel: 'Affected Mods',
    family: 'Governed Work',
    unit: 'modules',
    direction: 'minimize',
    extract(cand) {
      return extractObjectiveValue(cand, 'governed_work', 'governed_work_scope', 'affected_modules_count');
    },
  }),
  Object.freeze({
    id: 'affected_unproven_count',
    label: 'Affected Unproven Modules',
    shortLabel: 'Unproven Mods',
    family: 'Governed Work',
    unit: 'unproven',
    direction: 'minimize',
    extract(cand) {
      return extractObjectiveValue(cand, 'governed_work', 'governed_work_scope', 'affected_unproven_count');
    },
  }),
  Object.freeze({
    id: 'cut_edges_count',
    label: 'Severed Cut Edges',
    shortLabel: 'Cut Edges',
    family: 'Governed Work',
    unit: 'edges',
    direction: 'minimize',
    extract(cand) {
      return extractObjectiveValue(cand, 'governed_work', 'governed_work_scope', 'cut_edges_count');
    },
  }),
]);

export const OBJECTIVE_BY_ID = Object.freeze(
  new Map(OBJECTIVE_REGISTRY.map((obj) => [obj.id, obj])),
);

export const DEFAULT_OBJECTIVES = Object.freeze([
  'after_scc_nodes',
  'after_sdp_violations',
  'after_hhi_in',
  'affected_modules_count',
]);

export const CLOUD_BOUNDED_OBJECTIVES = Object.freeze([
  'after_scc_nodes',
  'affected_modules_count',
  'affected_unproven_count',
  'cut_edges_count',
]);

export const COMPARISON_FAMILIES = Object.freeze([
  Object.freeze({
    id: 'coupling',
    label: 'Coupling',
    objectiveIds: Object.freeze(['delta_reachability_pairs']),
  }),
  Object.freeze({
    id: 'cycles',
    label: 'Cycles',
    objectiveIds: Object.freeze(['after_scc_nodes', 'after_beta_1']),
  }),
  Object.freeze({
    id: 'concentration',
    label: 'Concentration',
    objectiveIds: Object.freeze(['after_hhi_in', 'after_max_cb_dir']),
  }),
  Object.freeze({
    id: 'interface_stability',
    label: 'Interface Stability',
    objectiveIds: Object.freeze(['after_sdp_violations']),
  }),
  Object.freeze({
    id: 'governed_work_scope',
    label: 'Governed Work Scope',
    objectiveIds: Object.freeze(['affected_modules_count', 'affected_unproven_count', 'cut_edges_count']),
  }),
]);

function resolveSelectedObjectives(selectedObjectiveIds, fallbackIds = DEFAULT_OBJECTIVES) {
  const seen = new Set();
  const resolved = [];
  if (Array.isArray(selectedObjectiveIds) && selectedObjectiveIds.length > 0) {
    for (const rawId of selectedObjectiveIds) {
      const id = String(rawId || '').trim();
      if (!OBJECTIVE_BY_ID.has(id) || seen.has(id)) continue;
      seen.add(id);
      resolved.push(id);
    }
  }
  if (resolved.length === 0) {
    for (const id of fallbackIds) {
      if (OBJECTIVE_BY_ID.has(id) && !seen.has(id)) {
        seen.add(id);
        resolved.push(id);
      }
    }
  }
  const omitted = OBJECTIVE_REGISTRY.map((o) => o.id).filter((id) => !seen.has(id));
  return { selectedObjectives: resolved, omittedObjectives: omitted };
}

function candidateIdOf(cand, idx) {
  const raw = cand?.id ?? cand?.candidate_id ?? '';
  const trimmed = String(raw).trim();
  return trimmed || `candidate_${idx}`;
}

function candidateLabelOf(cand, id) {
  const raw = cand?.label ?? cand?.title ?? '';
  const trimmed = String(raw).trim();
  return trimmed || id;
}






function checkDominance(vecA, vecB, objectiveIds) {
  if (!Array.isArray(objectiveIds) || objectiveIds.length === 0) {
    return { dominates: false, strictlyBetterOn: [] };
  }
  const strictlyBetterOn = [];
  for (let i = 0; i < objectiveIds.length; i++) {
    const va = vecA[i];
    const vb = vecB[i];
    if (va === null || vb === null || !Number.isFinite(va) || !Number.isFinite(vb)) {
      return { dominates: false, strictlyBetterOn: [] };
    }
    if (va > vb + PARETO_EPSILON) {
      return { dominates: false, strictlyBetterOn: [] };
    }
    if (va < vb - PARETO_EPSILON) {
      strictlyBetterOn.push(objectiveIds[i]);
    }
  }
  if (strictlyBetterOn.length === 0) {
    return { dominates: false, strictlyBetterOn: [] };
  }
  return { dominates: true, strictlyBetterOn };
}





export function computeParetoFrontier(candidates, selectedObjectiveIds) {
  const { selectedObjectives, omittedObjectives } = resolveSelectedObjectives(selectedObjectiveIds);
  const objs = selectedObjectives.map((id) => OBJECTIVE_BY_ID.get(id));
  const list = Array.isArray(candidates) ? candidates : [];
  const n = list.length;

  const ids = new Array(n);
  const labels = new Array(n);
  const vectors = new Array(n);
  const missingByIdx = new Array(n);

  for (let i = 0; i < n; i++) {
    const cand = list[i] || {};
    ids[i] = candidateIdOf(cand, i);
    labels[i] = candidateLabelOf(cand, ids[i]);
    const vec = new Array(objs.length);
    const missing = [];
    for (let k = 0; k < objs.length; k++) {
      const val = objs[k].extract(cand);
      vec[k] = val;
      if (val === null) missing.push(objs[k].id);
    }
    vectors[i] = vec;
    missingByIdx[i] = missing;
  }


  const dominatedByIdx = Array.from({ length: n }, () => []);
  const witnessesByIdx = Array.from({ length: n }, () => []);
  const dominatesSet = Array.from({ length: n }, () => new Set());

  for (let i = 0; i < n; i++) {
    if (missingByIdx[i].length > 0) continue;
    for (let j = 0; j < n; j++) {
      if (i === j || missingByIdx[j].length > 0) continue;
      const res = checkDominance(vectors[i], vectors[j], selectedObjectives);
      if (res.dominates) {
        dominatesSet[i].add(j);
        dominatedByIdx[j].push(i);
        witnessesByIdx[j].push({
          by_id: ids[i],
          by_label: labels[i],
          strictly_better_on: res.strictlyBetterOn,
        });
      }
    }
  }


  for (let j = 0; j < n; j++) {
    witnessesByIdx[j].sort((a, b) => cmpAscii(a.by_id, b.by_id));
  }


  const ranks = new Array(n).fill(0);
  const remaining = new Set();
  for (let i = 0; i < n; i++) remaining.add(i);

  let currentRank = 1;
  while (remaining.size > 0) {
    const front = [];
    for (const idx of remaining) {
      let dominatedInRemaining = false;
      for (const domIdx of dominatedByIdx[idx]) {
        if (remaining.has(domIdx)) {
          dominatedInRemaining = true;
          break;
        }
      }
      if (!dominatedInRemaining) {
        front.push(idx);
      }
    }
    if (front.length === 0) {

      for (const idx of remaining) {
        ranks[idx] = currentRank;
      }
      remaining.clear();
      break;
    }
    for (const idx of front) {
      ranks[idx] = currentRank;
      remaining.delete(idx);
    }
    currentRank += 1;
  }

  const rankCounts = {};
  const paretoFrontierIds = [];
  const enriched = new Array(n);

  for (let i = 0; i < n; i++) {
    const rank = ranks[i];
    rankCounts[rank] = (rankCounts[rank] || 0) + 1;
    const isOptimal = rank === 1;
    if (isOptimal) {
      paretoFrontierIds.push(ids[i]);
    }
    const domIds = witnessesByIdx[i].map((w) => w.by_id);
    const orig = list[i] && typeof list[i] === 'object' ? list[i] : {};
    enriched[i] = {
      ...orig,
      id: ids[i],
      label: labels[i],
      is_pareto_optimal: isOptimal,
      pareto_rank: rank,
      dominated_by: domIds,
      dominance_witnesses: witnessesByIdx[i],
      missing_objectives: missingByIdx[i],
    };
  }

  return {
    candidates: enriched,
    paretoFrontierIds,
    rankCounts,
    selectedObjectives,
    omittedObjectives,
    guardrail: PARETO_GUARDRAIL_TEXT,
  };
}

function formatAdvantageClause(winnerLabel, obj, winnerVal, loserVal) {
  const diff = loserVal - winnerVal;
  const absFormatted = formatNumberCompact(diff, obj.unit);
  if (obj.id === 'affected_unproven_count') {
    const noun = Math.abs(diff - 1) <= 1e-6 ? 'unproven module' : 'unproven modules';
    return `${winnerLabel} touches ${absFormatted} fewer ${noun}`;
  }
  if (obj.id === 'affected_modules_count') {
    const noun = Math.abs(diff - 1) <= 1e-6 ? 'module' : 'modules';
    return `${winnerLabel} touches ${absFormatted} fewer ${noun}`;
  }
  if (obj.id === 'cut_edges_count') {
    const noun = Math.abs(diff - 1) <= 1e-6 ? 'cut edge' : 'cut edges';
    return `${winnerLabel} requires ${absFormatted} fewer ${noun}`;
  }
  return `${winnerLabel} improves ${obj.shortLabel} by -${absFormatted} ${obj.unit}`;
}






export function compareAlternatives(candidates, candidateIds, selectedObjectiveIds) {
  const frontier = computeParetoFrontier(candidates, selectedObjectiveIds);
  const selectedSet = new Set(frontier.selectedObjectives);
  const byId = new Map(frontier.candidates.map((c) => [c.id, c]));

  let compared = [];
  if (Array.isArray(candidateIds) && candidateIds.length > 0) {
    const seen = new Set();
    for (const rawId of candidateIds) {
      const id = String(rawId || '').trim();
      if (!byId.has(id) || seen.has(id)) continue;
      seen.add(id);
      compared.push(byId.get(id));
    }
  } else {
    compared = frontier.candidates.slice(0, Math.min(4, frontier.candidates.length));
  }

  const families = COMPARISON_FAMILIES.map((fam) => {
    const rows = fam.objectiveIds.map((objId) => {
      const obj = OBJECTIVE_BY_ID.get(objId);
      const values = compared.map((cand) => {
        const value = obj.extract(cand);
        return {
          candidate_id: cand.id,
          label: cand.label,
          value,
          formatted: formatNumberCompact(value, obj.unit),
        };
      });
      const finite = values.filter((v) => v.value !== null);
      const minVal = finite.length > 0 ? Math.min(...finite.map((v) => v.value)) : null;
      const maxVal = finite.length > 0 ? Math.max(...finite.map((v) => v.value)) : null;
      const bestCandidateIds = minVal === null
        ? []
        : finite
            .filter((v) => Math.abs(v.value - minVal) <= PARETO_EPSILON)
            .map((v) => v.candidate_id);
      return {
        objective_id: obj.id,
        label: obj.label,
        shortLabel: obj.shortLabel,
        family: fam.label,
        registryFamily: obj.family,
        unit: obj.unit,
        direction: obj.direction,
        selected: selectedSet.has(obj.id),
        values,
        bestCandidateIds,
        minValue: minVal,
        maxValue: maxVal,
        spread: finite.length >= 2 ? roundMetric(maxVal - minVal) : null,
      };
    });
    return {
      id: fam.id,
      label: fam.label,
      rows,
    };
  });

  const pairwise = [];
  for (let i = 0; i < compared.length; i++) {
    for (let j = i + 1; j < compared.length; j++) {
      const a = compared[i];
      const b = compared[j];
      const vecA = frontier.selectedObjectives.map((id) => OBJECTIVE_BY_ID.get(id).extract(a));
      const vecB = frontier.selectedObjectives.map((id) => OBJECTIVE_BY_ID.get(id).extract(b));
      const domAB = checkDominance(vecA, vecB, frontier.selectedObjectives);
      const domBA = checkDominance(vecB, vecA, frontier.selectedObjectives);

      const aBetterOn = [];
      const bBetterOn = [];
      const tiedOn = [];
      const missingOn = [];

      for (const obj of OBJECTIVE_REGISTRY) {
        const va = obj.extract(a);
        const vb = obj.extract(b);
        const isSel = selectedSet.has(obj.id);
        if (va === null || vb === null) {
          missingOn.push({
            objective_id: obj.id,
            shortLabel: obj.shortLabel,
            selected: isSel,
            a_value: va,
            b_value: vb,
          });
          continue;
        }
        if (va < vb - PARETO_EPSILON) {
          aBetterOn.push({
            objective_id: obj.id,
            label: obj.label,
            shortLabel: obj.shortLabel,
            unit: obj.unit,
            selected: isSel,
            a_value: va,
            b_value: vb,
            delta: roundMetric(va - vb),
            clause: formatAdvantageClause(a.label, obj, va, vb),
          });
        } else if (vb < va - PARETO_EPSILON) {
          bBetterOn.push({
            objective_id: obj.id,
            label: obj.label,
            shortLabel: obj.shortLabel,
            unit: obj.unit,
            selected: isSel,
            a_value: va,
            b_value: vb,
            delta: roundMetric(vb - va),
            clause: formatAdvantageClause(b.label, obj, vb, va),
          });
        } else {
          tiedOn.push({
            objective_id: obj.id,
            shortLabel: obj.shortLabel,
            selected: isSel,
            value: va,
          });
        }
      }

      const selectedMissing = missingOn.filter((m) => m.selected);
      let relation = 'incomparable_tradeoff';
      if (domAB.dominates) {
        relation = 'a_dominates_b';
      } else if (domBA.dominates) {
        relation = 'b_dominates_a';
      } else if (selectedMissing.length > 0) {
        relation = 'incomplete_metrics';
      } else if (
        aBetterOn.filter((x) => x.selected).length === 0
        && bBetterOn.filter((x) => x.selected).length === 0
      ) {
        relation = 'equivalent_on_selected';
      }

      const pickHighlights = (arr) => {
        const sel = arr.filter((x) => x.selected);
        const nonsel = arr.filter((x) => !x.selected);
        return [...sel, ...nonsel].slice(0, 2);
      };
      const aHighlights = pickHighlights(aBetterOn);
      const bHighlights = pickHighlights(bBetterOn);

      let explanation = '';
      if (relation === 'a_dominates_b') {
        const clauses = aHighlights.map((x) => x.clause).join(', ');
        explanation = `${a.label} strictly dominates ${b.label} on selected objectives (${clauses}).`;
      } else if (relation === 'b_dominates_a') {
        const clauses = bHighlights.map((x) => x.clause).join(', ');
        explanation = `${b.label} strictly dominates ${a.label} on selected objectives (${clauses}).`;
      } else if (relation === 'incomplete_metrics') {
        const parts = [];
        if (aHighlights.length > 0) parts.push(aHighlights[0].clause);
        if (bHighlights.length > 0) parts.push(bHighlights[0].clause);
        const missList = selectedMissing.map((m) => m.shortLabel).join(', ');
        const prefix = parts.length > 0 ? `${parts.join('; ')}; ` : '';
        explanation = `${prefix}dominance check failed closed due to missing selected metrics (${missList}).`;
      } else if (relation === 'equivalent_on_selected') {
        const parts = [];
        if (aHighlights.length > 0) parts.push(aHighlights[0].clause);
        if (bHighlights.length > 0) parts.push(bHighlights[0].clause);
        explanation = parts.length > 0
          ? `${a.label} and ${b.label} tie on selected objectives; outside selected metrics, ${parts.join('; ')}.`
          : `${a.label} and ${b.label} are equivalent across all measured objectives.`;
      } else {
        const parts = [];
        if (aHighlights.length > 0) parts.push(aHighlights.map((x) => x.clause).join(', '));
        if (bHighlights.length > 0) parts.push(bHighlights.map((x) => x.clause).join(', '));
        explanation = parts.length > 0
          ? `${parts.join('; ')}.`
          : `${a.label} and ${b.label} represent non-dominated alternatives.`;
      }

      pairwise.push({
        a_id: a.id,
        a_label: a.label,
        b_id: b.id,
        b_label: b.label,
        relation,
        a_dominates_b: domAB.dominates,
        b_dominates_a: domBA.dominates,
        strictly_better_on: domAB.dominates
          ? domAB.strictlyBetterOn
          : (domBA.dominates ? domBA.strictlyBetterOn : []),
        a_better_on: aBetterOn,
        b_better_on: bBetterOn,
        tied_on: tiedOn,
        missing_on: missingOn,
        explanation,
      });
    }
  }

  return {
    schema_version: DESIGN_SPACE_SCHEMA,
    comparedCandidates: compared,
    selectedObjectives: frontier.selectedObjectives,
    omittedObjectives: frontier.omittedObjectives,
    families,
    rows: families.flatMap((f) => f.rows),
    pairwise,
    summary: pairwise.map((p) => p.explanation).join(' '),
    guardrail: PARETO_GUARDRAIL_TEXT,
  };
}





export function buildDesignSpaceAmnionBrief(designSpace, focusedCandidateIds) {
  const ds = designSpace && typeof designSpace === 'object' ? designSpace : {};
  const rawCandidates = Array.isArray(ds.candidates) ? ds.candidates : [];
  const rawSelected = ds.selectedObjectives || ds.selected_objectives || DEFAULT_OBJECTIVES;
  const computed = computeParetoFrontier(rawCandidates, rawSelected);

  const candidates = computed.candidates;
  const selectedObjectives = computed.selectedObjectives;
  const omittedObjectives = computed.omittedObjectives;
  const frontierIds = computed.paretoFrontierIds;
  const frontierSet = new Set(frontierIds);
  const byId = new Map(candidates.map((c) => [c.id, c]));

  let focused = [];
  if (Array.isArray(focusedCandidateIds) && focusedCandidateIds.length > 0) {
    const seen = new Set();
    for (const rawId of focusedCandidateIds) {
      const id = String(rawId || '').trim();
      if (!byId.has(id) || seen.has(id)) continue;
      seen.add(id);
      focused.push(byId.get(id));
    }
  }
  if (focused.length === 0) {
    focused = candidates.filter((c) => frontierSet.has(c.id)).slice(0, 4);
  }
  if (focused.length === 0 && candidates.length > 0) {
    focused = candidates.slice(0, Math.min(2, candidates.length));
  }

  const totalCount = candidates.length;
  const frontierCount = frontierIds.length;
  const objCount = selectedObjectives.length;

  const headline = totalCount === 0
    ? 'Design-Space Tradeoff Brief: No structural perturbation candidates evaluated for the active stratum.'
    : `Design-Space Tradeoff Brief: ${frontierCount} of ${totalCount} perturbation alternatives sit on the Rank-1 Pareto frontier across ${objCount} selected structural metrics (read-only copy analysis).`;

  let tradeoffSummary = '';
  if (totalCount === 0) {
    tradeoffSummary =
      'No counterfactual perturbation candidates were supplied; run a design-space sweep or select structural candidates to inspect multi-objective tradeoffs.';
  } else if (focused.length >= 2) {
    const cmp = compareAlternatives(
      candidates,
      focused.map((c) => c.id),
      selectedObjectives,
    );
    const pairText = cmp.pairwise.slice(0, 3).map((p) => p.explanation).join(' ');
    tradeoffSummary =
      `Comparing ${focused.length} focused candidates across [${selectedObjectives.join(', ')}]: ${pairText} All values reflect isolated hypothetical graph copies and carry zero governance authority.`;
  } else {
    const sole = focused[0];
    const parts = selectedObjectives.map((id) => {
      const obj = OBJECTIVE_BY_ID.get(id);
      const val = obj.extract(sole);
      return `${obj.shortLabel}=${formatNumberCompact(val, obj.unit)}`;
    });
    tradeoffSummary =
      `Focused alternative ${sole.label} (${sole.id}, Pareto rank ${sole.pareto_rank}) measures ${parts.join(', ')} on an isolated hypothetical graph copy and carries zero governance authority.`;
  }


  const citationCandidates = [];
  const citedSet = new Set();
  for (const c of candidates) {
    if (frontierSet.has(c.id)) {
      citationCandidates.push(c);
      citedSet.add(c.id);
    }
  }
  for (const c of focused) {
    if (!citedSet.has(c.id)) {
      citationCandidates.push(c);
      citedSet.add(c.id);
    }
  }

  const frontierCitations = citationCandidates.map((cand) => {
    const metricMap = {};
    const metricPairs = [];
    for (const id of selectedObjectives) {
      const obj = OBJECTIVE_BY_ID.get(id);
      const v = obj.extract(cand);
      metricMap[id] = v;
      metricPairs.push(`${obj.shortLabel}=${formatNumberCompact(v, obj.unit)}`);
    }
    return {
      candidate_id: cand.id,
      label: cand.label,
      pareto_rank: cand.pareto_rank,
      is_pareto_optimal: Boolean(cand.is_pareto_optimal),
      perturbation_op: String(cand.perturbation?.op || cand.op || 'unknown'),
      perturbation_digest: String(cand.perturbation_digest || cand.digest || ''),
      metrics: metricMap,
      dominated_by: Array.isArray(cand.dominated_by) ? [...cand.dominated_by] : [],
      witness_count: Array.isArray(cand.dominance_witnesses) ? cand.dominance_witnesses.length : 0,
      citation_text: `${cand.label} [${cand.id}]: rank ${cand.pareto_rank} (${metricPairs.join(', ')})`,
    };
  });

  const cautionItems = [
    'Hypothetical structural perturbations are evaluated on isolated graph copies; they do NOT mutate repository files, run tests, or grant governance approval.',
  ];

  if (omittedObjectives.length > 0) {
    cautionItems.push(
      `Omitted structural objectives excluded from this Pareto frontier: ${omittedObjectives.join(', ')}. Toggling objectives can shift Rank-1 membership.`,
    );
  }

  if (ds.scope === CLOUD_BOUNDED_SCOPE || ds.cloud_bounded === true) {
    cautionItems.push(
      `Bounded scope (${CLOUD_BOUNDED_SCOPE}): server-side counterfactual cascade metrics (SDP cascade, Brandes C_B redistribution, HHI, reachability) are unavailable on source-free Cloud projections and fail closed as null.`,
    );
  }

  const missingCands = candidates.filter((c) => Array.isArray(c.missing_objectives) && c.missing_objectives.length > 0);
  if (missingCands.length > 0) {
    const desc = missingCands
      .slice(0, 4)
      .map((c) => `${c.label} (${c.missing_objectives.join(', ')})`)
      .join('; ');
    cautionItems.push(
      `Missing or non-finite selected metrics caused fail-closed dominance checks on: ${desc}.`,
    );
  }

  const cliffCands = candidates.filter(
    (c) => Number(c.extra_splits || c.metrics?.extra_component_splits || c.delta?.extra_component_splits || 0) > 0
      || Number(c.delta_beta_0 || c.metrics?.delta_beta_0 || c.delta?.delta_beta_0 || 0) > 0
      || c.sensitivity_class === 'fragility_cliff'
      || c.classification === 'fragility_cliff',
  );
  if (cliffCands.length > 0) {
    cautionItems.push(
      `Fragility cliff warning (component disconnection, delta Beta-0 > 0) on candidate(s): ${cliffCands.map((c) => c.label).join(', ')}.`,
    );
  }

  const reboundCands = candidates.filter(
    (c) => Number(c.objectives?.interface_stability?.delta_sdp_net || c.metrics?.delta_sdp_net || c.delta?.delta_sdp_net || 0) > 0
      || Number(c.objectives?.interface_stability?.sdp_created_by_cascade_count || c.metrics?.sdp_cascade_created || 0) > 0
      || Boolean(c.objectives?.dependency_cycles?.scc_split_detected)
      || (Array.isArray(c.delta?.sdp_created_by_cascade) && c.delta.sdp_created_by_cascade.length > 0)
      || c.sensitivity_class === 'rebound_trap'
      || c.classification === 'rebound_trap',
  );
  if (reboundCands.length > 0) {
    cautionItems.push(
      `Rebound SDP cascade warning (new stability inversions introduced) on candidate(s): ${reboundCands.map((c) => c.label).join(', ')}.`,
    );
  }

  const unprovenCands = candidates.filter(
    (c) => Number(
      OBJECTIVE_BY_ID.get('affected_unproven_count').extract(c) || 0,
    ) > 0,
  );
  if (unprovenCands.length > 0) {
    cautionItems.push(
      `${unprovenCands.length} candidate(s) touch observed_unproven modules without current verification proof.`,
    );
  }

  const cov = ds.coverage || {};
  if (cov.truncated || cov.incomplete || cov.missing) {
    cautionItems.push(
      'Underlying codebase extraction coverage is incomplete or truncated; unparsed dependencies are not reflected in this frontier.',
    );
  }

  const suggestedIntent = (candOrId) => {
    let target = null;
    if (typeof candOrId === 'string') {
      target = byId.get(candOrId.trim()) || null;
    } else if (candOrId && typeof candOrId === 'object') {
      const lookupId = candidateIdOf(candOrId, 0);
      target = byId.get(lookupId) || {
        ...candOrId,
        id: lookupId,
        label: candidateLabelOf(candOrId, lookupId),
      };
    } else if (focused.length > 0) {
      target = focused[0];
    }

    if (!target) {
      return {
        schema_version: DESIGN_SPACE_SCHEMA,
        candidate_id: null,
        title: 'Investigate structural design-space tradeoffs',
        scope_ids: [],
        rev: String(ds.rev || ds.revision?.sha || ''),
        stratum: String(ds.stratum || 'code_graph'),
        selected_objectives: [...selectedObjectives],
        pareto_rank: null,
        is_pareto_optimal: false,
        contains_hypothetical: true,
        executes_hypotheticals: false,
        mutates_repository: false,
        governance_authority: 'none',
        zero_cli_commands: true,
        guardrail: PARETO_GUARDRAIL_TEXT,
        summary_text: 'Read-only observation draft: select a structural candidate to inspect affected modules and proof gaps before authoring governed work.',
        adjudicator_boundary: 'Read-only analytical intent draft from Darkmatter design-space exploration; human review and governed verification are required before any code change.',
      };
    }

    const scopeSet = new Set();
    const rawAffected = target.governed_work?.affected_modules
      || target.objectives?.governed_work_scope?.affected_module_ids
      || target.affected_modules
      || target.counterfactual?.affected_modules
      || [];
    for (const m of Array.isArray(rawAffected) ? rawAffected : []) {
      const s = String(m || '').trim();
      if (s) scopeSet.add(s);
    }
    const cutEdges = target.perturbation?.edges
      || target.cut_edges
      || target.removed_edges
      || target.counterfactual?.removed_edges
      || [];
    for (const e of Array.isArray(cutEdges) ? cutEdges : []) {
      if (e?.from) scopeSet.add(String(e.from));
      if (e?.to) scopeSet.add(String(e.to));
    }
    if (target.perturbation?.from) scopeSet.add(String(target.perturbation.from));
    if (target.perturbation?.to) scopeSet.add(String(target.perturbation.to));
    if (target.perturbation?.module_id) scopeSet.add(String(target.perturbation.module_id));

    const scopeIds = Array.from(scopeSet).sort(cmpAscii);
    const unprovenCount = OBJECTIVE_BY_ID.get('affected_unproven_count').extract(target) || 0;
    const metricBits = selectedObjectives.map((id) => {
      const obj = OBJECTIVE_BY_ID.get(id);
      return `${obj.shortLabel}=${formatNumberCompact(obj.extract(target), obj.unit)}`;
    });

    const summaryText =
      `Read-only structural investigation draft for candidate "${target.label}" [${target.id}] (Pareto rank ${target.pareto_rank ?? 'unranked'} across ${selectedObjectives.join(', ')}): ${metricBits.join(', ')}. Scope covers ${scopeIds.length} module(s) (${unprovenCount} unproven). Hypothetical copy evaluation only; requires human review and governed verification.`;

    return {
      schema_version: DESIGN_SPACE_SCHEMA,
      candidate_id: target.id,
      title: `Investigate structural tradeoff: ${target.label}`,
      scope_ids: scopeIds,
      rev: String(ds.rev || ds.revision?.sha || ''),
      stratum: String(ds.stratum || 'code_graph'),
      selected_objectives: [...selectedObjectives],
      pareto_rank: target.pareto_rank ?? null,
      is_pareto_optimal: Boolean(target.is_pareto_optimal),
      perturbation_digest: String(target.perturbation_digest || target.digest || ''),
      proof_gaps_count: unprovenCount,
      contains_hypothetical: true,
      executes_hypotheticals: false,
      mutates_repository: false,
      governance_authority: 'none',
      zero_cli_commands: true,
      guardrail: PARETO_GUARDRAIL_TEXT,
      summary_text: summaryText,
      adjudicator_boundary: 'Read-only analytical intent draft from Darkmatter design-space exploration; human review and governed verification are required before any code change.',
    };
  };

  return {
    headline,
    tradeoffSummary,
    frontierCitations,
    cautionItems,
    guardrail: PARETO_GUARDRAIL_TEXT,
    suggestedIntent,
  };
}

function normalizeSensitivityClass(raw) {
  const s = String(raw || '').trim().toLowerCase();
  if (SENSITIVITY_CLASS_SET.has(s)) return s;
  return null;
}

function classifySensitivityEntry(entry) {
  const explicit = normalizeSensitivityClass(
    entry?.classification ?? entry?.sensitivity_class ?? entry?.class,
  );
  if (explicit) return explicit;

  const d = entry?.delta && typeof entry.delta === 'object' ? entry.delta : entry || {};
  const extraSplits = Number(d.extra_splits ?? d.extra_component_splits ?? entry?.extra_splits ?? entry?.extra_component_splits ?? 0) || 0;
  const deltaBeta0 = Number(d.delta_beta_0 ?? entry?.delta_beta_0 ?? 0) || 0;
  if (extraSplits > 0 || deltaBeta0 > 0) {
    return 'fragility_cliff';
  }

  const sdpCascadeCount = Array.isArray(d.sdp_created_by_cascade)
    ? d.sdp_created_by_cascade.length
    : (Number(d.sdp_created_by_cascade ?? d.sdp_cascade_created ?? entry?.sdp_created_by_cascade ?? entry?.sdp_cascade_created ?? 0) || 0);
  const sccSplitDetected = Boolean(d.scc_split_detected || entry?.scc_split_detected);
  const deltaSdpNet = Number(d.delta_sdp_net ?? entry?.delta_sdp_net ?? 0) || 0;
  const reboundFlag = Boolean(d.rebound_cascade || entry?.rebound_cascade || sccSplitDetected);
  if (reboundFlag || sdpCascadeCount > 0 || deltaSdpNet > 0) {
    return 'rebound_trap';
  }

  const deltaSccNodes = Number(d.delta_scc_nodes ?? entry?.delta_scc_nodes ?? 0) || 0;
  const deltaSccCount = Number(d.delta_scc_count ?? entry?.delta_scc_count ?? 0) || 0;
  const deltaBeta1 = Number(d.delta_beta_1 ?? entry?.delta_beta_1 ?? 0) || 0;
  const deltaReach = Number(d.delta_reachability_pairs ?? entry?.delta_reachability_pairs ?? 0) || 0;

  if (
    deltaSccNodes <= -3
    || (deltaSccCount <= -1 && deltaSccNodes <= -2)
    || deltaSdpNet <= -2
    || deltaReach <= -4
  ) {
    return 'super_linear_leverage';
  }

  if (deltaSccNodes < 0 || deltaSccCount < 0 || deltaBeta1 < 0 || deltaSdpNet < 0 || deltaReach < 0) {
    return 'improvement';
  }

  return 'neutral_or_local';
}

function rawSensitivityMagnitude(entry, classification) {
  const explicitScore = toFiniteOrNull(
    entry?.sensitivity_magnitude
      ?? entry?.sensitivity_score
      ?? entry?.score
      ?? entry?.magnitude
      ?? entry?.raw_sensitivity_l1
      ?? entry?.leverage
      ?? entry?.weight,
  );
  if (explicitScore !== null && explicitScore >= 0) {
    return explicitScore;
  }

  const d = entry?.delta && typeof entry.delta === 'object' ? entry.delta : entry || {};
  const extraSplits = Math.max(0, Number(d.extra_splits ?? d.extra_component_splits ?? entry?.extra_splits ?? entry?.extra_component_splits ?? 0) || 0);
  const deltaBeta0 = Math.max(0, Number(d.delta_beta_0 ?? entry?.delta_beta_0 ?? 0) || 0);
  const sdpCascade = Array.isArray(d.sdp_created_by_cascade)
    ? d.sdp_created_by_cascade.length
    : Math.max(0, Number(d.sdp_created_by_cascade ?? d.sdp_cascade_created ?? entry?.sdp_created_by_cascade ?? entry?.sdp_cascade_created ?? 0) || 0);
  const deltaSdpAbs = Math.abs(Number(d.delta_sdp_net ?? entry?.delta_sdp_net ?? 0) || 0);
  const deltaSccNodesAbs = Math.abs(Number(d.delta_scc_nodes ?? entry?.delta_scc_nodes ?? 0) || 0);
  const deltaBeta1Abs = Math.abs(Number(d.delta_beta_1 ?? entry?.delta_beta_1 ?? 0) || 0);
  const deltaReachAbs = Math.abs(Number(d.delta_reachability_pairs ?? entry?.delta_reachability_pairs ?? 0) || 0);

  if (classification === 'fragility_cliff') {
    return 0.85 + Math.max(extraSplits, deltaBeta0) * 0.25 + Math.min(0.4, deltaReachAbs * 0.03);
  }
  if (classification === 'rebound_trap') {
    return 0.72 + Math.max(sdpCascade, deltaSdpAbs) * 0.18 + Math.min(0.25, deltaSccNodesAbs * 0.04);
  }
  if (classification === 'super_linear_leverage') {
    return 0.68 + deltaSccNodesAbs * 0.08 + deltaSdpAbs * 0.08 + Math.min(0.3, deltaReachAbs * 0.02);
  }
  if (classification === 'improvement') {
    return 0.34 + deltaSccNodesAbs * 0.05 + deltaBeta1Abs * 0.06 + deltaSdpAbs * 0.06 + Math.min(0.2, deltaReachAbs * 0.015);
  }
  const residual = deltaSccNodesAbs + deltaBeta1Abs + deltaSdpAbs + deltaReachAbs;
  return residual > 0 ? Math.min(0.18, residual * 0.03) : 0.0;
}







export function computeSensitivityOverlayFromSpectrum(spectrum) {
  const emptyCounts = {
    fragility_cliff: 0,
    rebound_trap: 0,
    super_linear_leverage: 0,
    improvement: 0,
    neutral_or_local: 0,
    total_modules: 0,
    total_edges: 0,
  };
  if (!spectrum || typeof spectrum !== 'object') {
    return {
      schema_version: SENSITIVITY_SPECTRUM_SCHEMA,
      active: false,
      stratum: 'code_graph',
      sigma: SENSITIVITY_SIGMA_DEFAULT,
      edges: [],
      modules: [],
      moduleById: {},
      kernelSeeds: [],
      counts: emptyCounts,
      guardrail: PARETO_GUARDRAIL_TEXT,
    };
  }

  const rawEdges = Array.isArray(spectrum.edges)
    ? spectrum.edges
    : (Array.isArray(spectrum.edge_sensitivities) ? spectrum.edge_sensitivities : []);
  const rawModules = Array.isArray(spectrum.modules)
    ? spectrum.modules
    : (Array.isArray(spectrum.module_sensitivities) ? spectrum.module_sensitivities : []);

  const parsedEdges = [];
  let maxEdgeRaw = 0;

  for (const e of rawEdges) {
    if (!e || typeof e !== 'object') continue;
    const from = String(e.from ?? e.edge?.from ?? '').trim();
    const to = String(e.to ?? e.edge?.to ?? '').trim();
    if (!from && !to) continue;
    const classification = classifySensitivityEntry(e);
    const rawScore = rawSensitivityMagnitude(e, classification);
    if (rawScore > maxEdgeRaw) maxEdgeRaw = rawScore;
    parsedEdges.push({
      from,
      to,
      classification,
      raw_score: roundMetric(rawScore),
      delta: e.delta && typeof e.delta === 'object' ? { ...e.delta } : null,
    });
  }

  const edgeDenom = maxEdgeRaw > 1e-9 ? Math.max(1.0, maxEdgeRaw) : 1.0;
  const edges = parsedEdges.map((e) => ({
    ...e,
    scalar: roundMetric(Math.max(0, Math.min(1, e.raw_score / edgeDenom))),
  }));


  const modAcc = new Map();

  const ensureMod = (modId) => {
    if (!modAcc.has(modId)) {
      modAcc.set(modId, {
        module_id: modId,
        canonical_id: null,
        explicitClass: null,
        inferredClass: 'neutral_or_local',
        rawScore: 0,
        incidentEdges: 0,
        edgeClasses: new Set(),
        x: null,
        z: null,
        delta: null,
      });
    }
    return modAcc.get(modId);
  };

  for (const m of rawModules) {
    if (!m || typeof m !== 'object') continue;
    const modId = String(m.module_id ?? m.id ?? m.canonical_id ?? '').trim();
    if (!modId) continue;
    const rec = ensureMod(modId);
    if (m.canonical_id) rec.canonical_id = String(m.canonical_id);
    const cls = classifySensitivityEntry(m);
    rec.explicitClass = normalizeSensitivityClass(m.classification ?? m.sensitivity_class ?? m.class) || cls;
    if (SENSITIVITY_CLASS_PRIORITY[cls] > SENSITIVITY_CLASS_PRIORITY[rec.inferredClass]) {
      rec.inferredClass = cls;
    }
    const rawScore = rawSensitivityMagnitude(m, cls);
    if (rawScore > rec.rawScore) rec.rawScore = rawScore;
    const px = toFiniteOrNull(m.x ?? (Array.isArray(m.pos) ? m.pos[0] : null));
    const pz = toFiniteOrNull(m.z ?? (Array.isArray(m.pos) ? m.pos[2] : null));
    if (px !== null) rec.x = px;
    if (pz !== null) rec.z = pz;
    if (m.delta && typeof m.delta === 'object') rec.delta = { ...m.delta };
  }

  for (const e of edges) {
    const endpoints = [e.from, e.to].filter(Boolean);
    for (const ep of endpoints) {
      const rec = ensureMod(ep);
      rec.incidentEdges += 1;
      rec.edgeClasses.add(e.classification);
      if (SENSITIVITY_CLASS_PRIORITY[e.classification] > SENSITIVITY_CLASS_PRIORITY[rec.inferredClass]) {
        rec.inferredClass = e.classification;
      }
      if (e.raw_score > rec.rawScore) {
        rec.rawScore = e.raw_score;
      }
    }
  }

  let maxModRaw = 0;
  for (const rec of modAcc.values()) {
    if (rec.rawScore > maxModRaw) maxModRaw = rec.rawScore;
  }
  const modDenom = maxModRaw > 1e-9 ? Math.max(1.0, maxModRaw) : 1.0;

  const modules = [];
  for (const rec of modAcc.values()) {
    const classification = rec.explicitClass || rec.inferredClass;
    const scalar = roundMetric(Math.max(0, Math.min(1, rec.rawScore / modDenom)));
    modules.push({
      module_id: rec.module_id,
      canonical_id: rec.canonical_id,
      classification,
      class_code: SENSITIVITY_CLASS_CODE[classification],
      scalar,
      raw_score: roundMetric(rec.rawScore),
      incident_edges: rec.incidentEdges,
      edge_classes: Array.from(rec.edgeClasses).sort(cmpAscii),
      x: rec.x,
      z: rec.z,
      delta: rec.delta,
    });
  }

  modules.sort((a, b) => {
    const pDiff = SENSITIVITY_CLASS_PRIORITY[b.classification] - SENSITIVITY_CLASS_PRIORITY[a.classification];
    if (pDiff !== 0) return pDiff;
    if (Math.abs(b.scalar - a.scalar) > PARETO_EPSILON) return b.scalar - a.scalar;
    return cmpAscii(a.module_id, b.module_id);
  });

  const counts = {
    fragility_cliff: 0,
    rebound_trap: 0,
    super_linear_leverage: 0,
    improvement: 0,
    neutral_or_local: 0,
    total_modules: modules.length,
    total_edges: edges.length,
  };
  const moduleById = {};
  for (const m of modules) {
    counts[m.classification] = (counts[m.classification] || 0) + 1;
    moduleById[m.module_id] = m;
    if (m.canonical_id && !moduleById[m.canonical_id]) {
      moduleById[m.canonical_id] = m;
    }
  }


  const seedCandidates = modules.filter(
    (m) => m.scalar > 0 || SENSITIVITY_CLASS_PRIORITY[m.classification] > 0,
  );
  const kernelSeeds = seedCandidates
    .slice(0, WENDLAND_MAX_SENSITIVITY_KERNELS)
    .map((m) => ({
      id: m.module_id,
      module_id: m.module_id,
      canonical_id: m.canonical_id,
      classification: m.classification,
      classCode: SENSITIVITY_CLASS_CODE[m.classification],
      scalar: m.scalar,
      weight: m.scalar > 0 ? m.scalar : 0.25,
      x: m.x,
      z: m.z,
    }));

  const sigmaRaw = toFiniteOrNull(spectrum.sigma);
  const sigma = sigmaRaw !== null
    ? Math.max(0.35, Math.min(4.0, sigmaRaw))
    : SENSITIVITY_SIGMA_DEFAULT;

  return {
    schema_version: SENSITIVITY_SPECTRUM_SCHEMA,
    active: modules.length > 0 || edges.length > 0,
    stratum: String(spectrum.stratum || 'code_graph'),
    sigma,
    edges,
    modules,
    moduleById,
    kernelSeeds,
    counts,
    guardrail: PARETO_GUARDRAIL_TEXT,
  };
}







export function evaluateCloudDesignSpaceFallback(metricsPayload, surgicalPayload, selectedObjectiveIds) {
  const stratum = surgicalPayload?.stratum === 'full_graph' ? 'full_graph' : 'code_graph';
  const stratumMetrics = stratum === 'full_graph'
    ? (metricsPayload?.full_graph || metricsPayload?.code_graph || {})
    : (metricsPayload?.code_graph || {});

  const sccs = Array.isArray(stratumMetrics.sccs) ? stratumMetrics.sccs : [];
  const baseSccNodes = sccs.reduce((acc, grp) => acc + (Array.isArray(grp) ? grp.length : 0), 0);
  const baseBeta1 = toFiniteOrNull(stratumMetrics.beta_1);
  const baseSdp = Array.isArray(stratumMetrics.sdp_violations) ? stratumMetrics.sdp_violations.length : null;
  const baseHhi = toFiniteOrNull(stratumMetrics.hhi_in);
  const mods = Array.isArray(stratumMetrics.modules) ? stratumMetrics.modules : [];
  const baseMaxCb = mods.length > 0
    ? mods.reduce((mx, m) => Math.max(mx, toFiniteOrNull(m?.cb_dir) || 0), 0)
    : null;

  const unprovenRaw = metricsPayload?.four_reality?.observed_unproven?.entity_ids || [];
  const unprovenSet = new Set();
  for (const id of Array.isArray(unprovenRaw) ? unprovenRaw : []) {
    const s = String(id || '').trim();
    if (!s) continue;
    unprovenSet.add(s);
    const tailIdx = s.lastIndexOf('::');
    if (tailIdx >= 0) unprovenSet.add(s.slice(tailIdx + 2));
  }
  const countUnproven = (modList) => {
    let c = 0;
    const seen = new Set();
    for (const id of modList) {
      const s = String(id || '').trim();
      if (!s || seen.has(s)) continue;
      seen.add(s);
      if (unprovenSet.has(s)) c += 1;
    }
    return c;
  };

  const baseline = {
    scc_nodes: baseSccNodes,
    beta_1: baseBeta1,
    sdp_violations: baseSdp,
    hhi_in: baseHhi,
    max_cb_dir: baseMaxCb,
  };

  const candidates = [
    {
      id: 'baseline_observed',
      label: 'Observed Baseline (No Cut)',
      kind: 'baseline',
      scope: CLOUD_BOUNDED_SCOPE,
      perturbation: { op: 'none', stratum },
      metrics: {
        after_scc_nodes: baseSccNodes,
        after_beta_1: baseBeta1,
        after_sdp_violations: baseSdp,
        after_hhi_in: baseHhi,
        after_max_cb_dir: baseMaxCb,
        delta_reachability_pairs: 0,
      },
      governed_work: {
        affected_modules: [],
        affected_modules_count: 0,
        affected_unproven_count: 0,
        cut_edges_count: 0,
      },
    },
  ];

  const sensitivityModules = [];
  const sensitivityEdges = [];


  const mfasSccs = Array.isArray(surgicalPayload?.mfas?.sccs) ? surgicalPayload.mfas.sccs : [];
  for (let i = 0; i < Math.min(4, mfasSccs.length); i++) {
    const scc = mfasSccs[i];
    const cutEdges = Array.isArray(scc?.cut_edges) ? scc.cut_edges : [];
    if (cutEdges.length === 0) continue;
    const members = Array.isArray(scc.members) ? scc.members : [];
    const nodeCount = Number(scc.node_count || members.length || 0);
    const verifiedAcyclic = Boolean(scc.verified_acyclic);
    const afterScc = verifiedAcyclic ? Math.max(0, baseSccNodes - nodeCount) : null;
    const cutDesc = cutEdges.map((e) => `${e.from}->${e.to}`).join(', ');
    const cls = verifiedAcyclic && nodeCount >= 3 ? 'super_linear_leverage' : 'improvement';

    candidates.push({
      id: `cloud_mfas_scc_${scc.scc_index ?? i}`,
      label: `MFAS Cut SCC #${scc.scc_index ?? i} (k=${cutEdges.length})`,
      kind: 'mfas_projection',
      scope: CLOUD_BOUNDED_SCOPE,
      sensitivity_class: cls,
      perturbation: {
        op: cutEdges.length === 1 ? 'omit_edge' : 'sever_cut_set',
        edges: cutEdges.map((e) => ({ from: e.from, to: e.to })),
        stratum,
      },
      summary: `Cut ${cutDesc} (solver: ${scc.solver_proof || 'projected'})`,
      metrics: {
        after_scc_nodes: afterScc,
        after_beta_1: null,
        after_sdp_violations: null,
        after_hhi_in: null,
        after_max_cb_dir: null,
        delta_reachability_pairs: null,
      },
      governed_work: {
        affected_modules: [...members],
        affected_modules_count: members.length,
        affected_unproven_count: countUnproven(members),
        cut_edges_count: cutEdges.length,
      },
    });

    for (const ce of cutEdges) {
      sensitivityEdges.push({
        from: ce.from,
        to: ce.to,
        classification: cls,
        delta: { delta_scc_nodes: verifiedAcyclic ? -nodeCount : 0 },
      });
    }
  }


  const aps = Array.isArray(surgicalPayload?.articulation_and_bridges?.articulation_points)
    ? surgicalPayload.articulation_and_bridges.articulation_points
    : [];
  for (let i = 0; i < Math.min(4, aps.length); i++) {
    const ap = aps[i];
    if (!ap?.module_id) continue;
    const splits = Math.max(1, Number(ap.extra_splits || 1));
    const affected = [ap.module_id];
    candidates.push({
      id: `cloud_ap_${ap.module_id}`,
      label: `Isolate Articulation ${ap.module_id}`,
      kind: 'articulation_projection',
      scope: CLOUD_BOUNDED_SCOPE,
      sensitivity_class: 'fragility_cliff',
      perturbation: {
        op: 'isolate_module',
        module_id: ap.module_id,
        stratum,
      },
      metrics: {
        after_scc_nodes: null,
        after_beta_1: null,
        after_sdp_violations: null,
        after_hhi_in: null,
        after_max_cb_dir: null,
        delta_reachability_pairs: null,
        extra_component_splits: splits,
        delta_beta_0: splits,
      },
      governed_work: {
        affected_modules: affected,
        affected_modules_count: affected.length,
        affected_unproven_count: countUnproven(affected),
        cut_edges_count: Math.max(1, Number(ap.undir_degree || ap.bridge_count || 1)),
      },
    });
    sensitivityModules.push({
      module_id: ap.module_id,
      classification: 'fragility_cliff',
      delta: { extra_component_splits: splits, delta_beta_0: splits },
    });
  }


  const bridges = Array.isArray(surgicalPayload?.articulation_and_bridges?.bridges)
    ? surgicalPayload.articulation_and_bridges.bridges
    : [];
  for (let i = 0; i < Math.min(4, bridges.length); i++) {
    const br = bridges[i];
    if (!br?.from || !br?.to) continue;
    sensitivityEdges.push({
      from: br.from,
      to: br.to,
      classification: 'fragility_cliff',
      delta: { extra_component_splits: 1, delta_beta_0: 1 },
    });
  }

  const effectiveObjectiveIds = (Array.isArray(selectedObjectiveIds) && selectedObjectiveIds.length > 0)
    ? selectedObjectiveIds
    : CLOUD_BOUNDED_OBJECTIVES;

  const frontier = computeParetoFrontier(candidates, effectiveObjectiveIds);
  const sensitivityOverlay = computeSensitivityOverlayFromSpectrum({
    schema_version: SENSITIVITY_SPECTRUM_SCHEMA,
    stratum,
    modules: sensitivityModules,
    edges: sensitivityEdges,
  });

  const payload = {
    schema_version: DESIGN_SPACE_SCHEMA,
    scope: CLOUD_BOUNDED_SCOPE,
    read_only: true,
    cloud_bounded: true,
    requires_local_desktop_for_full_counterfactual: true,
    disclosure: `${CLOUD_BOUNDED_SCOPE}: Computed read-only from structural metrics and surgical projection without server-side full-graph counterfactual re-evaluation. Cascade SDP, Brandes C_B redistribution, HHI, and reachability deltas remain null (fail-closed) until evaluated on Local Desktop.`,
    stratum,
    repository: String(metricsPayload?.repository || ''),
    rev: String(metricsPayload?.revision?.sha || metricsPayload?.rev || ''),
    availableObjectives: [...CLOUD_BOUNDED_OBJECTIVES],
    unavailableObjectives: [
      'after_beta_1',
      'after_sdp_violations',
      'after_hhi_in',
      'after_max_cb_dir',
      'delta_reachability_pairs',
    ],
    baseline,
    ...frontier,
    sensitivityOverlay,
    coverage: metricsPayload?.coverage || null,
    guardrail: PARETO_GUARDRAIL_TEXT,
  };

  payload.brief = buildDesignSpaceAmnionBrief(payload);
  return payload;
}











export function canonicalAlternativeId(cand) {
  if (!cand || typeof cand !== 'object') return '';
  if (typeof cand.canonical_alternative_id === 'string' && cand.canonical_alternative_id.trim()) {
    return cand.canonical_alternative_id.trim();
  }
  const p = cand.perturbation && typeof cand.perturbation === 'object' ? cand.perturbation : null;
  if (p && typeof p.op === 'string') {
    const op = p.op.trim().toLowerCase();
    if (op === 'omit_edge') {
      const f = String(p.from || '').trim();
      const t = String(p.to || '').trim();
      if (f && t) return `omit_edge:${f}->${t}`;
      if (Array.isArray(p.edges) && p.edges.length === 1 && p.edges[0]?.from && p.edges[0]?.to) {
        return `omit_edge:${String(p.edges[0].from).trim()}->${String(p.edges[0].to).trim()}`;
      }
    } else if (op === 'isolate_module') {
      const m = String(p.module_id || '').trim();
      if (m) return `isolate_module:${m}`;
    } else if (op === 'sever_cut_set' && Array.isArray(p.edges) && p.edges.length > 0) {
      const parts = p.edges
        .map((e) => `${String(e?.from || '').trim()}->${String(e?.to || '').trim()}`)
        .filter((s) => s !== '->')
        .sort(cmpAscii);
      if (parts.length > 0) return `sever_cut_set:${parts.join(',')}`;
    }
  }
  if (typeof cand.canonical_op_key === 'string' && cand.canonical_op_key.includes('|')) {
    const segs = cand.canonical_op_key.split('|');
    if (segs.length >= 3) {
      return `${segs[0]}:${segs.slice(2).join('|')}`;
    }
  }
  return String(cand.id || cand.candidate_id || '').trim();
}

function isFragilityCliffItem(item) {
  if (!item || typeof item !== 'object') return false;
  const cls = String(item.classification || item.sensitivity_class || '').trim().toLowerCase();
  const extraSplits = Number(item.extra_splits ?? item.extra_component_splits ?? item.metrics?.extra_component_splits ?? item.delta?.extra_component_splits ?? 0) || 0;
  const deltaBeta0 = Number(item.delta_beta_0 ?? item.metrics?.delta_beta_0 ?? item.delta?.delta_beta_0 ?? 0) || 0;
  return cls === 'fragility_cliff' || extraSplits > 0 || deltaBeta0 > 0;
}

function isReboundTrapItem(item) {
  if (!item || typeof item !== 'object') return false;
  const cls = String(item.classification || item.sensitivity_class || '').trim().toLowerCase();
  const sdpCascade = Array.isArray(item.delta?.sdp_created_by_cascade)
    ? item.delta.sdp_created_by_cascade.length
    : (Number(
      item.sdp_created_by_cascade
      ?? item.sdp_cascade_created
      ?? item.metrics?.sdp_cascade_created
      ?? item.objectives?.interface_stability?.sdp_created_by_cascade_count
      ?? 0,
    ) || 0);
  const sccSplit = Boolean(
    item.scc_split_detected
    ?? item.metrics?.scc_split_detected
    ?? item.objectives?.dependency_cycles?.scc_split_detected
    ?? item.delta?.scc_split_detected,
  );
  const deltaSdpNet = Number(
    item.delta_sdp_net
    ?? item.metrics?.delta_sdp_net
    ?? item.objectives?.interface_stability?.delta_sdp_net
    ?? item.delta?.delta_sdp_net
    ?? 0,
  ) || 0;
  return cls === 'rebound_trap' || sdpCascade > 0 || sccSplit || deltaSdpNet > 0;
}

function canonicalIdForSensitivityRecord(entry) {
  if (!entry || typeof entry !== 'object') return { cid: '', pert: null, label: '', targetKind: 'edge' };
  const isMod = entry.target_kind === 'module' || entry.op === 'isolate_module' || (entry.module_id && !entry.from);
  if (isMod) {
    const mod = String(entry.module_id || entry.target_id || '').trim();
    return {
      cid: mod ? `isolate_module:${mod}` : '',
      pert: { op: 'isolate_module', module_id: mod },
      label: `Isolate ${mod}`,
      targetKind: 'module',
    };
  }
  const f = String(entry.from || entry.edge?.from || '').trim();
  const t = String(entry.to || entry.edge?.to || '').trim();
  return {
    cid: f && t ? `omit_edge:${f}->${t}` : '',
    pert: { op: 'omit_edge', from: f, to: t },
    label: `Omit ${f} -> ${t}`,
    targetKind: 'edge',
  };
}

function indexSensitivitySpectrum(spectrum) {
  const byCanon = new Map();
  if (!spectrum || typeof spectrum !== 'object') return byCanon;
  const edges = Array.isArray(spectrum.edge_sensitivities)
    ? spectrum.edge_sensitivities
    : (Array.isArray(spectrum.edges) ? spectrum.edges : []);
  const mods = Array.isArray(spectrum.module_sensitivities)
    ? spectrum.module_sensitivities
    : (Array.isArray(spectrum.modules) ? spectrum.modules : []);
  for (const e of edges) {
    const rec = canonicalIdForSensitivityRecord({ ...e, target_kind: 'edge' });
    if (rec.cid) byCanon.set(rec.cid, { entry: e, ...rec });
  }
  for (const m of mods) {
    const rec = canonicalIdForSensitivityRecord({ ...m, target_kind: 'module' });
    if (rec.cid) byCanon.set(rec.cid, { entry: m, ...rec });
  }
  return byCanon;
}

function diffOptNum(a, b) {
  const va = toFiniteOrNull(a);
  const vb = toFiniteOrNull(b);
  if (va === null || vb === null) return null;
  return roundMetric(vb - va);
}

function paretoStatusPriority(status) {
  switch (status) {
    case 'entered_pareto_frontier': return 0;
    case 'persisted_pareto_optimal': return 1;
    case 'exited_pareto_frontier': return 2;
    case 'emerged_dominated': return 3;
    case 'remained_dominated': return 4;
    default: return 5;
  }
}

function targetKindOfOp(op) {
  const s = String(op || '').trim().toLowerCase();
  if (s === 'isolate_module') return 'module';
  if (s === 'sever_cut_set') return 'cut_set';
  return 'edge';
}

function formatSignedDrift(v) {
  if (v === null || v === undefined || !Number.isFinite(Number(v))) return 'n/a';
  const n = Number(v);
  const s = Math.abs(n - Math.round(n)) <= 1e-6
    ? String(Math.round(n))
    : n.toFixed(4).replace(/\.?0+$/, '');
  return n > 0 ? `+${s}` : s;
}






export function computeTemporalDesignSpaceDrift(fromReport, toReport, options = {}) {
  const fromObj = fromReport && typeof fromReport === 'object' ? fromReport : {};
  const toObj = toReport && typeof toReport === 'object' ? toReport : {};

  const requestedObjectives = Array.isArray(options?.selectedObjectives) && options.selectedObjectives.length > 0
    ? options.selectedObjectives
    : (toObj.selected_objectives || toObj.selectedObjectives || fromObj.selected_objectives || fromObj.selectedObjectives || DEFAULT_OBJECTIVES);

  const { selectedObjectives, omittedObjectives } = resolveSelectedObjectives(requestedObjectives);

  const fromRawCands = Array.isArray(fromObj.candidates) ? fromObj.candidates : [];
  const toRawCands = Array.isArray(toObj.candidates) ? toObj.candidates : [];



  const fromRanked = computeParetoFrontier(fromRawCands, selectedObjectives);
  const toRanked = computeParetoFrontier(toRawCands, selectedObjectives);

  const fromByCanon = new Map();
  for (const c of fromRanked.candidates) {
    const cid = canonicalAlternativeId(c);
    if (cid && !fromByCanon.has(cid)) fromByCanon.set(cid, c);
  }
  const toByCanon = new Map();
  for (const c of toRanked.candidates) {
    const cid = canonicalAlternativeId(c);
    if (cid && !toByCanon.has(cid)) toByCanon.set(cid, c);
  }

  const fromSensMap = indexSensitivitySpectrum(options?.fromSensitivity || fromObj.sensitivity || fromObj.sensitivityOverlay);
  const toSensMap = indexSensitivitySpectrum(options?.toSensitivity || toObj.sensitivity || toObj.sensitivityOverlay);

  const allCanonSet = new Set([...fromByCanon.keys(), ...toByCanon.keys()]);
  const allCanonIds = Array.from(allCanonSet).sort(cmpAscii);

  const persisted = [];
  const entered = [];
  const exited = [];
  const cliffsByCanon = new Map();
  const trapsByCanon = new Map();
  const alternatives = [];

  let matchedBothCount = 0;
  let onlyAtFromCount = 0;
  let onlyAtToCount = 0;

  const stratum = String(toObj.stratum || fromObj.stratum || 'code_graph');

  for (const cid of allCanonIds) {
    const cf = fromByCanon.get(cid) || null;
    const ct = toByCanon.get(cid) || null;
    const hasFrom = Boolean(cf);
    const hasTo = Boolean(ct);

    let availability = 'matched_both';
    if (hasFrom && hasTo) {
      availability = 'matched_both';
      matchedBothCount += 1;
    } else if (hasFrom) {
      availability = 'only_at_from';
      onlyAtFromCount += 1;
    } else {
      availability = 'only_at_to';
      onlyAtToCount += 1;
    }

    const isParetoFrom = Boolean(hasFrom && (cf.is_pareto_optimal || Number(cf.pareto_rank) === 1));
    const isParetoTo = Boolean(hasTo && (ct.is_pareto_optimal || Number(ct.pareto_rank) === 1));
    const rankFrom = hasFrom && Number.isFinite(Number(cf.pareto_rank)) ? Number(cf.pareto_rank) : null;
    const rankTo = hasTo && Number.isFinite(Number(ct.pareto_rank)) ? Number(ct.pareto_rank) : null;
    const deltaRank = rankFrom !== null && rankTo !== null ? (rankTo - rankFrom) : null;

    let paretoStatus = 'remained_dominated';
    if (isParetoFrom && isParetoTo) {
      paretoStatus = 'persisted_pareto_optimal';
      persisted.push(cid);
    } else if (!isParetoFrom && isParetoTo) {
      paretoStatus = 'entered_pareto_frontier';
      entered.push(cid);
    } else if (isParetoFrom && !isParetoTo) {
      paretoStatus = 'exited_pareto_frontier';
      exited.push(cid);
    } else if (availability === 'only_at_to') {
      paretoStatus = 'emerged_dominated';
    } else if (availability === 'only_at_from') {
      paretoStatus = 'retired_dominated';
    }

    const sf = fromSensMap.get(cid)?.entry || null;
    const st = toSensMap.get(cid)?.entry || null;

    const fromIsCliff = (hasFrom && isFragilityCliffItem(cf)) || (Boolean(sf) && isFragilityCliffItem(sf));
    const toIsCliff = (hasTo && isFragilityCliffItem(ct)) || (Boolean(st) && isFragilityCliffItem(st));
    const emergedCliff = toIsCliff && !fromIsCliff;

    const fromIsTrap = (hasFrom && isReboundTrapItem(cf)) || (Boolean(sf) && isReboundTrapItem(sf));
    const toIsTrap = (hasTo && isReboundTrapItem(ct)) || (Boolean(st) && isReboundTrapItem(st));
    const emergedTrap = toIsTrap && !fromIsTrap;

    const primary = ct || cf;
    const fromObjectives = hasFrom
      ? Object.fromEntries(OBJECTIVE_REGISTRY.map((o) => [o.id, o.extract(cf)]))
      : null;
    const toObjectives = hasTo
      ? Object.fromEntries(OBJECTIVE_REGISTRY.map((o) => [o.id, o.extract(ct)]))
      : null;
    const objectiveDeltas = hasFrom && hasTo
      ? Object.fromEntries(OBJECTIVE_REGISTRY.map((o) => [o.id, diffOptNum(fromObjectives[o.id], toObjectives[o.id])]))
      : null;

    const deltaCoupling = objectiveDeltas ? objectiveDeltas.delta_reachability_pairs : null;
    const deltaCycles = objectiveDeltas ? objectiveDeltas.after_scc_nodes : null;
    const deltaConcentration = objectiveDeltas ? objectiveDeltas.after_hhi_in : null;
    const deltaInterfaceStability = objectiveDeltas ? objectiveDeltas.after_sdp_violations : null;
    const deltaGovernedWorkScope = objectiveDeltas ? objectiveDeltas.affected_modules_count : null;

    const clsFrom = hasFrom ? String(cf.classification || cf.sensitivity_class || '') : '';
    const clsTo = hasTo ? String(ct.classification || ct.sensitivity_class || '') : '';

    if (emergedCliff && hasTo) {
      const prevState = hasFrom ? (clsFrom || 'neutral_or_local') : (sf ? String(sf.classification || 'neutral_or_local') : 'absent');
      const extraFrom = Number(cf?.extra_splits ?? cf?.metrics?.extra_component_splits ?? sf?.extra_splits ?? 0) || 0;
      const extraTo = Number(ct.extra_splits ?? ct.metrics?.extra_component_splits ?? ct.delta?.extra_component_splits ?? 0) || 0;
      const deltaBeta0To = Number(ct.delta_beta_0 ?? ct.metrics?.delta_beta_0 ?? extraTo) || 0;
      cliffsByCanon.set(cid, {
        canonical_alternative_id: cid,
        label: ct.label,
        target_kind: targetKindOfOp(ct.perturbation?.op),
        hazard_kind: 'fragility_cliff',
        previous_state: prevState,
        current_state: 'fragility_cliff',
        extra_splits_from: extraFrom,
        extra_splits_to: extraTo,
        perturbation: ct.perturbation || null,
        detail: `${ct.label} transitioned from ${prevState} to fragility_cliff (extra_splits: ${extraFrom} -> ${extraTo}, delta_beta_0=${formatSignedDrift(deltaBeta0To)}).`,
      });
    }

    if (emergedTrap && hasTo) {
      const prevState = hasFrom ? (clsFrom || 'neutral_or_local') : (sf ? String(sf.classification || 'neutral_or_local') : 'absent');
      const sdpNetTo = Number(ct.metrics?.delta_sdp_net ?? ct.objectives?.interface_stability?.delta_sdp_net ?? 0) || 0;
      const sdpCascTo = Number(ct.metrics?.sdp_cascade_created ?? ct.objectives?.interface_stability?.sdp_created_by_cascade_count ?? 0) || 0;
      const sccSplitTo = Boolean(ct.metrics?.scc_split_detected ?? ct.objectives?.dependency_cycles?.scc_split_detected);
      trapsByCanon.set(cid, {
        canonical_alternative_id: cid,
        label: ct.label,
        target_kind: targetKindOfOp(ct.perturbation?.op),
        hazard_kind: 'rebound_trap',
        previous_state: prevState,
        current_state: 'rebound_trap',
        delta_sdp_net_to: sdpNetTo,
        sdp_cascade_to: sdpCascTo,
        scc_split_to: sccSplitTo,
        perturbation: ct.perturbation || null,
        detail: `${ct.label} transitioned from ${prevState} to rebound_trap (delta_sdp_net=${formatSignedDrift(sdpNetTo)}, cascade_created=${sdpCascTo}, scc_split=${sccSplitTo}).`,
      });
    }

    alternatives.push({
      canonical_alternative_id: cid,
      candidate_id_from: hasFrom ? cf.id : '',
      candidate_id_to: hasTo ? ct.id : '',
      label: primary.label,
      op: String(primary.perturbation?.op || ''),
      perturbation: primary.perturbation || null,
      availability,
      pareto_status: paretoStatus,
      rank_from: rankFrom,
      rank_to: rankTo,
      delta_rank: deltaRank,
      is_pareto_from: isParetoFrom,
      is_pareto_to: isParetoTo,
      classification_from: clsFrom,
      classification_to: clsTo,
      emerged_fragility_cliff: emergedCliff,
      emerged_rebound_trap: emergedTrap,
      delta_coupling: deltaCoupling,
      delta_cycles: deltaCycles,
      delta_concentration: deltaConcentration,
      delta_interface_stability: deltaInterfaceStability,
      delta_governed_work_scope: deltaGovernedWorkScope,
      from_objectives: fromObjectives,
      to_objectives: toObjectives,
      objective_deltas: objectiveDeltas,
    });
  }


  for (const [cid, rec] of toSensMap.entries()) {
    const te = rec.entry;
    const fe = fromSensMap.get(cid)?.entry || null;
    if (isFragilityCliffItem(te) && !(fe && isFragilityCliffItem(fe)) && !cliffsByCanon.has(cid)) {
      const prevState = fe ? String(fe.classification || 'neutral_or_local') : 'absent';
      const extraFrom = Number(fe?.extra_splits ?? fe?.extra_component_splits ?? 0) || 0;
      const extraTo = Number(te.extra_splits ?? te.extra_component_splits ?? 1) || 1;
      cliffsByCanon.set(cid, {
        canonical_alternative_id: cid,
        label: rec.label,
        target_kind: rec.targetKind,
        hazard_kind: 'fragility_cliff',
        previous_state: prevState,
        current_state: 'fragility_cliff',
        extra_splits_from: extraFrom,
        extra_splits_to: extraTo,
        perturbation: { ...rec.pert, stratum },
        detail: `${rec.label} transitioned from ${prevState} to fragility_cliff (extra_splits: ${extraFrom} -> ${extraTo}).`,
      });
    }
    if (isReboundTrapItem(te) && !(fe && isReboundTrapItem(fe)) && !trapsByCanon.has(cid)) {
      const prevState = fe ? String(fe.classification || 'neutral_or_local') : 'absent';
      const sdpNetTo = Number(te.delta_sdp_net ?? te.delta?.delta_sdp_net ?? 0) || 0;
      const sdpCascTo = Number(te.sdp_created_by_cascade ?? te.sdp_cascade_created ?? 0) || 0;
      const sccSplitTo = Boolean(te.scc_split_detected ?? te.delta?.scc_split_detected);
      trapsByCanon.set(cid, {
        canonical_alternative_id: cid,
        label: rec.label,
        target_kind: rec.targetKind,
        hazard_kind: 'rebound_trap',
        previous_state: prevState,
        current_state: 'rebound_trap',
        delta_sdp_net_to: sdpNetTo,
        sdp_cascade_to: sdpCascTo,
        scc_split_to: sccSplitTo,
        perturbation: { ...rec.pert, stratum },
        detail: `${rec.label} transitioned from ${prevState} to rebound_trap (delta_sdp_net=${formatSignedDrift(sdpNetTo)}, cascade_created=${sdpCascTo}, scc_split=${sccSplitTo}).`,
      });
    }
  }

  persisted.sort(cmpAscii);
  entered.sort(cmpAscii);
  exited.sort(cmpAscii);

  const emergedFragilityCliffs = Array.from(cliffsByCanon.values())
    .sort((a, b) => cmpAscii(a.canonical_alternative_id, b.canonical_alternative_id));
  const emergedReboundTraps = Array.from(trapsByCanon.values())
    .sort((a, b) => cmpAscii(a.canonical_alternative_id, b.canonical_alternative_id));

  alternatives.sort((a, b) => {
    const pDiff = paretoStatusPriority(a.pareto_status) - paretoStatusPriority(b.pareto_status);
    if (pDiff !== 0) return pDiff;
    if (a.emerged_fragility_cliff !== b.emerged_fragility_cliff) return a.emerged_fragility_cliff ? -1 : 1;
    if (a.emerged_rebound_trap !== b.emerged_rebound_trap) return a.emerged_rebound_trap ? -1 : 1;
    const ra = a.rank_to === null ? Number.MAX_SAFE_INTEGER : a.rank_to;
    const rb = b.rank_to === null ? Number.MAX_SAFE_INTEGER : b.rank_to;
    if (ra !== rb) return ra - rb;
    return cmpAscii(a.canonical_alternative_id, b.canonical_alternative_id);
  });

  const fromRevStr = String(fromObj.rev || fromObj.revision?.sha || '');
  const toRevStr = String(toObj.rev || toObj.revision?.sha || '');
  const fromShort = fromRevStr ? fromRevStr.slice(0, 8) : 'earlier';
  const toShort = toRevStr ? toRevStr.slice(0, 8) : 'present';

  const summary = {
    from_candidate_count: fromRanked.candidates.length,
    to_candidate_count: toRanked.candidates.length,
    from_pareto_count: fromRanked.paretoFrontierIds.length,
    to_pareto_count: toRanked.paretoFrontierIds.length,
    matched_both_count: matchedBothCount,
    only_at_from_count: onlyAtFromCount,
    only_at_to_count: onlyAtToCount,
    persisted_pareto_optimal_count: persisted.length,
    entered_pareto_frontier_count: entered.length,
    exited_pareto_frontier_count: exited.length,
    emerged_fragility_cliff_count: emergedFragilityCliffs.length,
    emerged_rebound_trap_count: emergedReboundTraps.length,
  };

  const frontierShifts = [];
  for (const alt of alternatives) {
    if (frontierShifts.length >= 6) break;
    if (alt.pareto_status === 'entered_pareto_frontier') {
      frontierShifts.push(
        alt.availability === 'matched_both' && alt.rank_from !== null
          ? `Entered Rank-1: ${alt.label} rose from Rank ${alt.rank_from} to Rank 1 (delta_cycles=${formatSignedDrift(alt.delta_cycles)}, delta_sdp=${formatSignedDrift(alt.delta_interface_stability)}).`
          : `Entered Rank-1: ${alt.label} newly appeared on the ${toShort} Pareto frontier.`,
      );
    } else if (alt.pareto_status === 'exited_pareto_frontier') {
      frontierShifts.push(
        alt.availability === 'matched_both' && alt.rank_to !== null
          ? `Exited Rank-1: ${alt.label} dropped from Rank 1 to Rank ${alt.rank_to}.`
          : `Exited Rank-1: ${alt.label} was Rank-1 at ${fromShort} and is absent or retired at ${toShort}.`,
      );
    } else if (alt.pareto_status === 'persisted_pareto_optimal') {
      frontierShifts.push(
        `Persisted Rank-1: ${alt.label} remained non-dominated across ${fromShort} -> ${toShort}.`,
      );
    }
  }

  const hazardEmergence = [
    ...emergedFragilityCliffs.slice(0, 4).map((h) => `Emerged Fragility Cliff: ${h.detail}`),
    ...emergedReboundTraps.slice(0, 4).map((h) => `Emerged Rebound Trap: ${h.detail}`),
  ];

  const brief = {
    headline: `Temporal Pareto Drift (${fromShort} -> ${toShort}, ${stratum}): ${persisted.length} persisted, ${entered.length} entered, ${exited.length} exited Rank-1; ${emergedFragilityCliffs.length} emerged fragility cliff(s), ${emergedReboundTraps.length} emerged rebound trap(s)`,
    summary: `Across selected objectives [${selectedObjectives.join(', ')}], Rank-1 Pareto membership shifted from ${summary.from_pareto_count} to ${summary.to_pareto_count} alternatives (${persisted.length} persisted, ${entered.length} entered, ${exited.length} exited). All evaluations run strictly on isolated hypothetical copies with zero repository mutation and zero runtime proof.`,
    frontier_shifts: frontierShifts,
    hazard_emergence: hazardEmergence,
    explicit_limits: [
      PARETO_GUARDRAIL_TEXT,
      'Hypothetical copy boundary: kind=hypothetical_structural_perturbation_copy, mutates_repository=false, proves_runtime_behavior=false, governance_authority=none.',
      `Omitted objectives excluded from temporal Pareto dominance: ${omittedObjectives.join(', ')}.`,
    ],
    pareto_metric_relativity_disclosure: PARETO_GUARDRAIL_TEXT,
  };

  return {
    schema_version: TEMPORAL_DESIGN_SPACE_SCHEMA,
    read_only: true,
    kind: TEMPORAL_EPISTEMIC_KIND,
    mutates_repository: false,
    proves_runtime_behavior: false,
    implies_runtime_causality: false,
    implies_failure_probability: false,
    implies_governance_approval: false,
    governance_authority: 'none',
    pareto_metric_relativity_disclosure: PARETO_GUARDRAIL_TEXT,
    stratum,
    selected_objectives: selectedObjectives,
    omitted_objectives: omittedObjectives,
    from_rev: { sha: fromRevStr, short_sha: fromShort },
    to_rev: { sha: toRevStr, short_sha: toShort },
    summary,
    persisted_pareto_optimal: persisted,
    entered_pareto_frontier: entered,
    exited_pareto_frontier: exited,
    emerged_fragility_cliffs: emergedFragilityCliffs,
    emerged_rebound_traps: emergedReboundTraps,
    alternatives,
    brief,
  };
}





function normalizeModuleGraph(scene, stratum = 'code_graph') {
  const entities = Array.isArray(scene?.entities) ? scene.entities : [];
  const rawEdges = Array.isArray(scene?.edges) ? scene.edges : [];
  const modSet = new Set();
  const canonicalToMod = new Map();
  const modToCanonical = new Map();
  const modMeta = new Map();

  for (const e of entities) {
    const cid = String(e?.canonical_id || '');
    const kind = String(e?.key?.kind || e?.kind || '');
    if (stratum === 'code_graph' && kind && kind !== 'source_component' && kind !== 'module' && kind !== 'component') {
      continue;
    }
    const id = String(e?.key?.id || e?.id || e?.label || cid);
    if (!id) continue;
    modSet.add(id);
    if (cid) {
      canonicalToMod.set(cid, id);
      modToCanonical.set(id, cid);
    }
    canonicalToMod.set(id, id);
    modMeta.set(id, {
      id,
      canonical_id: cid || `mod::${id}`,
      label: String(e?.label || id),
      layer: String(e?.fields?.layer || ''),
      source_bytes: Number(e?.fields?.source_bytes || 0),
    });
  }

  const edgeList = [];
  const seen = new Set();
  for (const edge of rawEdges) {
    const fRaw = String(edge?.from || edge?.source || '');
    const tRaw = String(edge?.to || edge?.target || '');
    const from = canonicalToMod.get(fRaw) || (modSet.has(fRaw) ? fRaw : '');
    const to = canonicalToMod.get(tRaw) || (modSet.has(tRaw) ? tRaw : '');
    if (!from || !to || from === to) continue;
    const key = `${from}->${to}`;
    if (seen.has(key)) continue;
    seen.add(key);
    edgeList.push({ from, to });
  }

  const modules = Array.from(modSet).sort();
  return { modules, edges: edgeList, modToCanonical, modMeta };
}

function computeGraphMetricsSnapshot(modules, edges) {
  const n = modules.length;
  const outAdj = new Map();
  const inDeg = new Map();
  const outDeg = new Map();
  const undirAdj = new Map();
  for (const m of modules) {
    outAdj.set(m, []);
    inDeg.set(m, 0);
    outDeg.set(m, 0);
    undirAdj.set(m, new Set());
  }
  for (const e of edges) {
    if (!outAdj.has(e.from) || !outAdj.has(e.to)) continue;
    outAdj.get(e.from).push(e.to);
    outDeg.set(e.from, (outDeg.get(e.from) || 0) + 1);
    inDeg.set(e.to, (inDeg.get(e.to) || 0) + 1);
    undirAdj.get(e.from).add(e.to);
    undirAdj.get(e.to).add(e.from);
  }


  let idx = 0;
  const indices = new Map();
  const lowlink = new Map();
  const onStack = new Set();
  const stack = [];
  const sccs = [];
  const sccNodeSet = new Set();

  function strongConnect(v) {
    indices.set(v, idx);
    lowlink.set(v, idx);
    idx += 1;
    stack.push(v);
    onStack.add(v);
    for (const w of outAdj.get(v) || []) {
      if (!indices.has(w)) {
        strongConnect(w);
        lowlink.set(v, Math.min(lowlink.get(v), lowlink.get(w)));
      } else if (onStack.has(w)) {
        lowlink.set(v, Math.min(lowlink.get(v), indices.get(w)));
      }
    }
    if (lowlink.get(v) === indices.get(v)) {
      const comp = [];
      let w;
      do {
        w = stack.pop();
        onStack.delete(w);
        comp.push(w);
      } while (w !== v);
      if (comp.length >= 2) {
        comp.sort();
        sccs.push(comp);
        for (const m of comp) sccNodeSet.add(m);
      }
    }
  }
  for (const m of modules) {
    if (!indices.has(m)) strongConnect(m);
  }


  const visitedWcc = new Set();
  let wccCount = 0;
  for (const m of modules) {
    if (visitedWcc.has(m)) continue;
    wccCount += 1;
    const q = [m];
    visitedWcc.add(m);
    while (q.length > 0) {
      const cur = q.shift();
      for (const nb of undirAdj.get(cur) || []) {
        if (!visitedWcc.has(nb)) {
          visitedWcc.add(nb);
          q.push(nb);
        }
      }
    }
  }


  const instability = new Map();
  let totalIn = 0;
  for (const m of modules) {
    const ca = inDeg.get(m) || 0;
    const ce = outDeg.get(m) || 0;
    totalIn += ca;
    instability.set(m, ca + ce > 0 ? ce / (ca + ce) : 0);
  }
  let sdpViolations = 0;
  for (const e of edges) {
    const iFrom = instability.get(e.from) ?? 0;
    const iTo = instability.get(e.to) ?? 0;
    if (iTo > iFrom + 0.05) sdpViolations += 1;
  }


  let hhiIn = 0;
  if (totalIn > 0) {
    for (const m of modules) {
      const share = (inDeg.get(m) || 0) / totalIn;
      hhiIn += share * share;
    }
  }


  let timer = 0;
  const disc = new Map();
  const low = new Map();
  const parent = new Map();
  const apSet = new Set();
  const bridges = [];

  function dfsAp(u) {
    disc.set(u, timer);
    low.set(u, timer);
    timer += 1;
    let children = 0;
    for (const v of undirAdj.get(u) || []) {
      if (!disc.has(v)) {
        children += 1;
        parent.set(v, u);
        dfsAp(v);
        low.set(u, Math.min(low.get(u), low.get(v)));
        if (!parent.has(u) && children > 1) apSet.add(u);
        if (parent.has(u) && low.get(v) >= disc.get(u)) apSet.add(u);
        if (low.get(v) > disc.get(u)) {
          bridges.push({ from: u, to: v });
        }
      } else if (v !== parent.get(u)) {
        low.set(u, Math.min(low.get(u), disc.get(v)));
      }
    }
  }
  for (const m of modules) {
    if (!disc.has(m)) dfsAp(m);
  }


  const cbDir = new Map();
  for (const m of modules) cbDir.set(m, 0);
  if (n <= 160 && n >= 3) {
    for (const s of modules) {
      const st = [];
      const pred = new Map();
      const sigma = new Map();
      const dist = new Map();
      for (const m of modules) {
        pred.set(m, []);
        sigma.set(m, 0);
        dist.set(m, -1);
      }
      sigma.set(s, 1);
      dist.set(s, 0);
      const q = [s];
      while (q.length > 0) {
        const v = q.shift();
        st.push(v);
        for (const w of outAdj.get(v) || []) {
          if (dist.get(w) < 0) {
            q.push(w);
            dist.set(w, dist.get(v) + 1);
          }
          if (dist.get(w) === dist.get(v) + 1) {
            sigma.set(w, sigma.get(w) + sigma.get(v));
            pred.get(w).push(v);
          }
        }
      }
      const delta = new Map();
      for (const m of modules) delta.set(m, 0);
      while (st.length > 0) {
        const w = st.pop();
        for (const v of pred.get(w)) {
          const sigW = sigma.get(w) || 1;
          delta.set(v, delta.get(v) + (sigma.get(v) / sigW) * (1 + delta.get(w)));
        }
        if (w !== s) cbDir.set(w, cbDir.get(w) + delta.get(w));
      }
    }
    const norm = (n - 1) * (n - 2);
    if (norm > 0) {
      for (const m of modules) cbDir.set(m, cbDir.get(m) / norm);
    }
  }
  let maxCbDir = 0;
  for (const v of cbDir.values()) {
    if (v > maxCbDir) maxCbDir = v;
  }

  return {
    moduleCount: n,
    edgeCount: edges.length,
    sccCount: sccs.length,
    sccNodes: sccNodeSet.size,
    sccs,
    sccNodeSet,
    wccCount,
    sdpViolations,
    hhiIn: Math.round(hhiIn * 10000) / 10000,
    maxCbDir: Math.round(maxCbDir * 10000) / 10000,
    cbDir,
    inDeg,
    outDeg,
    articulationPoints: Array.from(apSet).sort(),
    bridges,
  };
}

export function evaluateLocalSurgicalTopology(scene, metricsPayload = null, stratum = 'code_graph') {
  const safeStratum = stratum === 'full_graph' ? 'full_graph' : 'code_graph';
  const { modules, edges } = normalizeModuleGraph(scene, safeStratum);
  const snap = computeGraphMetricsSnapshot(modules, edges);


  const mfasEdges = [];
  for (const scc of snap.sccs) {
    const sccSet = new Set(scc);
    const inSccEdges = edges.filter((e) => sccSet.has(e.from) && sccSet.has(e.to));
    if (inSccEdges.length > 0) {
      const scored = inSccEdges.map((e) => ({
        from: e.from,
        to: e.to,
        score: (snap.inDeg.get(e.from) || 0) + (snap.outDeg.get(e.to) || 0),
      })).sort((a, b) => b.score - a.score || a.from.localeCompare(b.from));
      mfasEdges.push({ from: scored[0].from, to: scored[0].to, scc_size: scc.length });
    }
  }

  const metricById = new Map();
  for (const m of (metricsPayload?.modules || [])) {
    metricById.set(String(m.id || m.module_id || ''), m);
  }

  return {
    schema_version: 'darkmatter.surgical.v1',
    read_only: true,
    scope: CLOUD_BOUNDED_SCOPE,
    stratum: safeStratum,
    module_count: snap.moduleCount,
    edge_count: snap.edgeCount,
    mfas: {
      cycle_count: snap.sccCount,
      scc_node_count: snap.sccNodes,
      cut_edges: mfasEdges.slice(0, 8),
      resolved_all_cycles: mfasEdges.length > 0,
    },
    articulation_and_bridges: {
      articulation_points: snap.articulationPoints.map((id) => ({
        module_id: id,
        cb_dir: Number(metricById.get(id)?.cb_dir ?? snap.cbDir.get(id) ?? 0),
        degree: (snap.inDeg.get(id) || 0) + (snap.outDeg.get(id) || 0),
      })),
      bridges: snap.bridges.slice(0, 24),
    },
  };
}

export function evaluateLocalCounterfactual(scene, metricsPayload = null, perturbation = {}, stratum = 'code_graph') {
  const safeStratum = stratum === 'full_graph' ? 'full_graph' : 'code_graph';
  const { modules, edges } = normalizeModuleGraph(scene, safeStratum);
  const before = computeGraphMetricsSnapshot(modules, edges);

  const removeEdges = Array.isArray(perturbation?.remove_edges) ? perturbation.remove_edges : [];
  const removeModules = new Set(Array.isArray(perturbation?.remove_modules) ? perturbation.remove_modules.map(String) : []);
  const cutKeySet = new Set(removeEdges.map((e) => `${String(e?.from || '')}->${String(e?.to || '')}`));

  const afterModules = modules.filter((m) => !removeModules.has(m));
  const afterEdges = [];
  const removedEdges = [];
  for (const e of edges) {
    const key = `${e.from}->${e.to}`;
    if (cutKeySet.has(key) || removeModules.has(e.from) || removeModules.has(e.to)) {
      removedEdges.push({ from: e.from, to: e.to });
    } else {
      afterEdges.push(e);
    }
  }

  const after = computeGraphMetricsSnapshot(afterModules, afterEdges);
  const affectedSet = new Set();
  for (const e of removedEdges) {
    affectedSet.add(e.from);
    affectedSet.add(e.to);
  }
  for (const m of removeModules) affectedSet.add(m);

  const sccDelta = after.sccNodes - before.sccNodes;
  const sdpDelta = after.sdpViolations - before.sdpViolations;
  const wccDelta = after.wccCount - before.wccCount;
  const hhiDelta = Math.round((after.hhiIn - before.hhiIn) * 10000) / 10000;
  const cbDelta = Math.round((after.maxCbDir - before.maxCbDir) * 10000) / 10000;

  return {
    schema_version: 'darkmatter.counterfactual.v1',
    read_only: true,
    kind: TEMPORAL_EPISTEMIC_KIND,
    scope: CLOUD_BOUNDED_SCOPE,
    stratum: safeStratum,
    mutates_repository: false,
    proves_runtime_behavior: false,
    governance_authority: 'none',
    pareto_metric_relativity_disclosure: PARETO_NON_OPTIMALITY_STATEMENT,
    removed_edges: removedEdges,
    removed_modules: Array.from(removeModules).sort(),
    affected_modules: Array.from(affectedSet).sort(),
    before: {
      module_count: before.moduleCount,
      edge_count: before.edgeCount,
      scc_count: before.sccCount,
      scc_nodes: before.sccNodes,
      sdp_violations: before.sdpViolations,
      wcc_count: before.wccCount,
      hhi_in: before.hhiIn,
      max_cb_dir: before.maxCbDir,
    },
    after: {
      module_count: after.moduleCount,
      edge_count: after.edgeCount,
      scc_count: after.sccCount,
      scc_nodes: after.sccNodes,
      sdp_violations: after.sdpViolations,
      wcc_count: after.wccCount,
      hhi_in: after.hhiIn,
      max_cb_dir: after.maxCbDir,
    },
    deltas: {
      scc_nodes: sccDelta,
      sdp_violations: sdpDelta,
      wcc_count: wccDelta,
      hhi_in: hhiDelta,
      max_cb_dir: cbDelta,
      affected_modules_count: affectedSet.size,
      severed_edge_count: removedEdges.length,
    },
  };
}

export function evaluateLocalSensitivitySpectrum(scene, metricsPayload = null, stratum = 'code_graph') {
  const safeStratum = stratum === 'full_graph' ? 'full_graph' : 'code_graph';
  const { modules, edges, modToCanonical } = normalizeModuleGraph(scene, safeStratum);
  const before = computeGraphMetricsSnapshot(modules, edges);
  const entries = [];

  for (const modId of modules.slice(0, 32)) {
    const cf = evaluateLocalCounterfactual(scene, metricsPayload, { remove_modules: [modId] }, safeStratum);
    const wccJump = cf.deltas.wcc_count;
    const sccDrop = -cf.deltas.scc_nodes;
    const sdpJump = cf.deltas.sdp_violations;
    const deg = (before.inDeg.get(modId) || 0) + (before.outDeg.get(modId) || 0);

    let classification = 'neutral_or_local';
    let scalar = Math.min(1, deg / Math.max(4, modules.length * 0.5));
    if (wccJump >= 1) {
      classification = 'fragility_cliff';
      scalar = Math.min(1, 0.72 + wccJump * 0.14);
    } else if (sdpJump > 0 && sccDrop >= 0) {
      classification = 'rebound_trap';
      scalar = Math.min(1, 0.58 + sdpJump * 0.12);
    } else if (sccDrop >= 2) {
      classification = 'super_linear_leverage';
      scalar = Math.min(1, 0.62 + sccDrop * 0.08);
    } else if (sccDrop > 0 || cf.deltas.sdp_violations < 0) {
      classification = 'improvement';
      scalar = Math.min(1, 0.35 + (sccDrop + Math.max(0, -cf.deltas.sdp_violations)) * 0.10);
    }

    entries.push({
      module_id: modId,
      canonical_id: modToCanonical.get(modId) || `mod::${modId}`,
      classification,
      scalar: Math.round(scalar * 1000) / 1000,
      delta_wcc: wccJump,
      delta_scc_nodes: cf.deltas.scc_nodes,
      delta_sdp_violations: cf.deltas.sdp_violations,
      affected_modules: cf.deltas.affected_modules_count,
    });
  }

  return {
    schema_version: SENSITIVITY_SPECTRUM_SCHEMA,
    read_only: true,
    kind: TEMPORAL_EPISTEMIC_KIND,
    scope: CLOUD_BOUNDED_SCOPE,
    stratum: safeStratum,
    mutates_repository: false,
    proves_runtime_behavior: false,
    pareto_metric_relativity_disclosure: PARETO_NON_OPTIMALITY_STATEMENT,
    module_sensitivities: entries,
    edge_sensitivities: [],
  };
}

export function evaluateLocalDesignSpace(scene, metricsPayload = null, {
  selectedObjectives = ['after_scc_nodes', 'after_sdp_violations', 'after_hhi_in', 'affected_modules_count'],
  focusModule = '',
  maxCandidates = 16,
  stratum = 'code_graph',
} = {}) {
  const safeStratum = stratum === 'full_graph' ? 'full_graph' : 'code_graph';
  const { modules, edges } = normalizeModuleGraph(scene, safeStratum);
  const surgical = evaluateLocalSurgicalTopology(scene, metricsPayload, safeStratum);
  const objs = Array.isArray(selectedObjectives) && selectedObjectives.length >= 2
    ? selectedObjectives
    : ['after_scc_nodes', 'after_sdp_violations', 'after_hhi_in', 'affected_modules_count'];

  const proposals = [];
  const seenKeys = new Set();
  const pushProposal = (id, label, family, perturbation) => {
    const key = JSON.stringify(perturbation);
    if (seenKeys.has(key) || proposals.length >= maxCandidates) return;
    seenKeys.add(key);
    const cf = evaluateLocalCounterfactual(scene, metricsPayload, perturbation, safeStratum);
    proposals.push({
      id,
      label,
      family,
      perturbation,
      metrics: {
        after_scc_nodes: cf.after.scc_nodes,
        after_sdp_violations: cf.after.sdp_violations,
        after_hhi_in: cf.after.hhi_in,
        after_max_cb_dir: cf.after.max_cb_dir,
        affected_modules_count: cf.deltas.affected_modules_count,
        severed_edge_count: cf.deltas.severed_edge_count,
        wcc_increase: Math.max(0, cf.deltas.wcc_count),
      },
      counterfactual: cf,
    });
  };


  pushProposal('baseline_observed', 'Observed Baseline (No Perturbation)', 'baseline', { remove_edges: [] });


  const mfasCuts = surgical.mfas?.cut_edges || [];
  if (mfasCuts.length > 0) {
    pushProposal('mfas_bundle', `MFAS Cycle-Break Bundle (${mfasCuts.length} edge${mfasCuts.length === 1 ? '' : 's'})`, 'mfas_cycle_cut', {
      remove_edges: mfasCuts.map((e) => ({ from: e.from, to: e.to })),
    });
    for (let i = 0; i < Math.min(4, mfasCuts.length); i++) {
      const e = mfasCuts[i];
      pushProposal(`mfas_edge_${i + 1}`, `Sever ${e.from} -> ${e.to}`, 'single_edge_cut', {
        remove_edges: [{ from: e.from, to: e.to }],
      });
    }
  }


  if (focusModule) {
    const incident = edges.filter((e) => e.from === focusModule || e.to === focusModule);
    for (let i = 0; i < Math.min(4, incident.length); i++) {
      const e = incident[i];
      pushProposal(`focus_cut_${i + 1}`, `Decouple ${e.from} -> ${e.to}`, 'focus_decouple', {
        remove_edges: [{ from: e.from, to: e.to }],
      });
    }
  }


  const snap = computeGraphMetricsSnapshot(modules, edges);
  const rankedEdges = [...edges].sort((a, b) => {
    const sa = (snap.inDeg.get(a.to) || 0) + (snap.outDeg.get(a.from) || 0);
    const sb = (snap.inDeg.get(b.to) || 0) + (snap.outDeg.get(b.from) || 0);
    return sb - sa || a.from.localeCompare(b.from);
  });
  for (let i = 0; i < Math.min(6, rankedEdges.length); i++) {
    const e = rankedEdges[i];
    pushProposal(`hub_cut_${i + 1}`, `Trim Hub Edge ${e.from} -> ${e.to}`, 'hub_trim', {
      remove_edges: [{ from: e.from, to: e.to }],
    });
  }

  const frontier = computeParetoFrontier(proposals, objs);
  const byId = new Map();
  for (const fc of (frontier.candidates || [])) {
    byId.set(fc.id, fc);
  }
  const ranked = proposals.map((p) => {
    const fc = byId.get(p.id) || {};
    const rank = fc.pareto_rank ?? fc.rank ?? (frontier.paretoFrontierIds?.includes(p.id) ? 1 : null);
    return {
      ...p,
      pareto_rank: rank,
      is_pareto_optimal: rank === 1,
      dominated_by: fc.dominated_by || fc.dominatedBy || [],
    };
  });

  return {
    schema_version: DESIGN_SPACE_SCHEMA,
    read_only: true,
    kind: TEMPORAL_EPISTEMIC_KIND,
    scope: CLOUD_BOUNDED_SCOPE,
    stratum: safeStratum,
    mutates_repository: false,
    proves_runtime_behavior: false,
    governance_authority: 'none',
    pareto_metric_relativity_disclosure: PARETO_NON_OPTIMALITY_STATEMENT,
    selected_objectives: objs,
    candidate_count: ranked.length,
    pareto_rank_1_count: ranked.filter((c) => c.pareto_rank === 1).length,
    candidates: ranked,
    frontier,
    surgical,
  };
}

export function evaluateLocalCrossRepoFusion(ecosystem = null, repositories = []) {
  const repos = Array.isArray(ecosystem?.repositories) && ecosystem.repositories.length > 0
    ? ecosystem.repositories
    : (Array.isArray(repositories) ? repositories : []);
  const watermarks = repos.map((r) => ({
    repo_id: String(r.id || r.repo_id || r.name || 'repo'),
    name: String(r.name || r.label || r.id || 'repository'),
    branch: String(r.branch || 'main'),
    head_short_sha: String(r.head_short_sha || r.head_sha || 'proj').slice(0, 8),
    status: 'observed_projection',
  }));
  const rawEdges = Array.isArray(ecosystem?.edges) ? ecosystem.edges : [];
  const edges = rawEdges.map((e) => ({
    from_repo: String(e.from || e.from_repo || ''),
    to_repo: String(e.to || e.to_repo || ''),
    kind: String(e.kind || 'authorized_projection_link'),
    label: String(e.label || e.kind || 'shared contract'),
  })).filter((e) => e.from_repo && e.to_repo);

  return {
    schema_version: 'darkmatter.cross_repo_fusion.v1',
    read_only: true,
    scope: CLOUD_BOUNDED_SCOPE,
    atomic_global_snapshot: false,
    watermarks,
    edges,
    drift_count: 0,
    disclosure: 'Client-side authorized projection fusion across visible repositories; non-atomic per-repository watermarks and zero raw source upload.',
  };
}
