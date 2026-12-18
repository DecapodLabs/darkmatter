export const SPATIAL_CONTEXT_ENVELOPE_VERSION = 'darkmatter.spatial_context.v1';

export const ANALYTICAL_FIELDS = Object.freeze([
  Object.freeze({
    id: 'committed_bytes',
    label: 'Committed Bytes',
    shortLabel: 'Bytes',
    units: 'log2(bytes)',
    formula: 'byte_mass(m) + structural_degree(m)',
    scaleLabel: 'Mass & Degree Relief',
    stratumDefault: 'code_graph',
    description: 'Default architectural mass relief from committed source volume and recorded connectivity.',
    smoothing: '2D Gaussian KDE on connected module XZ coordinates (72x72 / 56x56 / 40x40 grid)',
    bandwidth: 'adaptive sigma in [0.46, 1.06] world units (0.48 + 0.20*sqrt(weight))',
    approximation: 'exact committed tree source_bytes and recorded degree; continuous terrain interpolated by Gaussian KDE',
    clipping: 'normalized to maxRelief <= 1.82 (1.28 governance) with smooth cubic rim taper over r_norm in [0.76, 1.00]; unlinked nodes excluded from terrain',
  }),
  Object.freeze({
    id: 'brandes_bottleneck',
    label: 'Brandes Bottleneck',
    shortLabel: 'Brandes C_B',
    units: 'C_B^dir [0..1]',
    formula: 'sum_{s!=v!=t} (sigma_st(v)/sigma_st) / ((V-1)(V-2))',
    scaleLabel: 'Directed Betweenness Peaks',
    stratumDefault: 'code_graph',
    description: 'Exact directed Brandes betweenness centrality on code_graph; architectural choke points rise as sharp peaks.',
    smoothing: '2D Gaussian KDE on connected module XZ coordinates with gamma=0.72 peak emphasis',
    bandwidth: 'adaptive sigma in [0.34, 0.68] world units (sharper peaks at higher C_B^dir)',
    approximation: 'exact directed Brandes betweenness on server; terrain elevation uses peak-normalized (cb_dir / maxCbDir)^0.72 + Ca boost',
    clipping: 'peakNorm clamped to [0, 1], Ca boost capped at 0.28, normalized to maxRelief <= 2.15 with smooth cubic rim taper over r_norm in [0.76, 1.00]',
  }),
  Object.freeze({
    id: 'martin_instability',
    label: 'Martin Instability',
    shortLabel: 'Instability I',
    units: 'I = Ce/(Ca+Ce) [0..1]',
    formula: 'Ce / (Ca + Ce), null when Ca+Ce=0; SDP edge if I(u) < I(v)',
    scaleLabel: 'Instability & SDP Arcs',
    stratumDefault: 'code_graph',
    description: 'Martin instability relief with Stable Dependencies Principle violation arcs highlighted in archival vermilion.',
    smoothing: '2D Gaussian KDE on connected module XZ coordinates',
    bandwidth: 'adaptive sigma in [0.40, 0.84] world units (0.44 + 0.26*I, or 0.56 when I is null)',
    approximation: 'exact Martin I = Ce/(Ca+Ce) and SDP edge set on server; null instability (Ca+Ce=0) rendered at floor weight 0.10 without imputing zero',
    clipping: 'SDP elevation boost capped at 0.45, normalized to maxRelief <= 1.82 with smooth cubic rim taper over r_norm in [0.76, 1.00]',
  }),
  Object.freeze({
    id: 'four_reality',
    label: '4-Reality Epistemic',
    shortLabel: '4-Reality',
    units: 'set state (6-way)',
    formula: 'verified_current | observed_unproven | proven_stale | intended_unobserved | potential_untouched | unobserved_knowledge_boundary',
    scaleLabel: 'Epistemic Proof & Unknowns',
    stratumDefault: 'code_graph',
    description: 'Exact 6-state set-algebra separation of verified, unproven, stale, intended, potential, and unobserved boundaries.',
    smoothing: '2D Gaussian KDE over discrete 6-state relief weights on connected module XZ coordinates',
    bandwidth: 'adaptive sigma in [0.44, 0.90] world units (0.48 + 0.28*relief)',
    approximation: 'exact server-side 4-reality set membership projected to primary precedence state for terrain relief; discrete states remain exact in ledger',
    clipping: 'discrete relief weights in [0.36, 0.92] normalized to maxRelief <= 1.82 with smooth cubic rim taper over r_norm in [0.76, 1.00]',
  }),
]);

export const ANALYTICAL_FIELD_MAP = Object.freeze(
  Object.fromEntries(ANALYTICAL_FIELDS.map((f) => [f.id, f])),
);

export const SPATIAL_QUESTIONS = Object.freeze([
  Object.freeze({ id: 'Q1', key: 'emergence', chip: 'Q1 Emergence', title: 'Where and when did this emerge in governed history?' }),
  Object.freeze({ id: 'Q2', key: 'dependents', chip: 'Q2 Dependents', title: 'What depends directly or transitively on this module?' }),
  Object.freeze({ id: 'Q3', key: 'governing_work', chip: 'Q3 Governance', title: 'What governing intents and tasks bind here?' }),
  Object.freeze({ id: 'Q4', key: 'unresolved_obligations', chip: 'Q4 Obligations', title: 'What unresolved obligations, stale proofs, or blockers remain?' }),
  Object.freeze({ id: 'Q5', key: 'material_changes', chip: 'Q5 Material Δ', title: 'What structural invariants changed across revisions?' }),
  Object.freeze({ id: 'Q6', key: 'proof_support', chip: 'Q6 Proof', title: 'What verified proof artifacts currently support this scope?' }),
  Object.freeze({ id: 'Q7', key: 'knowledge_boundary', chip: 'Q7 Unknowns', title: 'What extraction limits or unobserved boundaries apply?' }),
  Object.freeze({ id: 'Q8', key: 'acceptance_requirements', chip: 'Q8 To Accept', title: 'What proof gaps or structural hazards must be reviewed before acceptance?' }),
]);

export const FOUR_REALITY_PALETTE = Object.freeze({
  verified_current: Object.freeze({ label: 'Verified Current', dark: [0.36, 0.72, 0.56], light: [0.22, 0.54, 0.39], relief: 0.72 }),
  observed_unproven: Object.freeze({ label: 'Observed Unproven', dark: [0.85, 0.62, 0.28], light: [0.76, 0.49, 0.14], relief: 0.92 }),
  proven_stale: Object.freeze({ label: 'Proven Stale', dark: [0.78, 0.44, 0.24], light: [0.68, 0.34, 0.14], relief: 0.84 }),
  intended_unobserved: Object.freeze({ label: 'Intended Unobserved', dark: [0.62, 0.46, 0.84], light: [0.47, 0.32, 0.69], relief: 0.66 }),
  potential_untouched: Object.freeze({ label: 'Potential Untouched', dark: [0.44, 0.62, 0.76], light: [0.28, 0.46, 0.62], relief: 0.58 }),
  unobserved_knowledge_boundary: Object.freeze({ label: 'Knowledge Boundary', dark: [0.42, 0.46, 0.52], light: [0.48, 0.51, 0.56], relief: 0.36 }),
});





export function createEpochGuard() {
  let epoch = 0;
  let discarded = 0;
  return {
    next() {
      epoch += 1;
      return epoch;
    },
    isCurrent(token) {
      const ok = token === epoch && epoch > 0;
      if (!ok) discarded += 1;
      return ok;
    },
    invalidate() {
      epoch += 1;
      return epoch;
    },
    current() {
      return epoch;
    },
    discardedCount() {
      return discarded;
    },
  };
}





export function buildSpatialContextEnvelope(state = {}) {
  const cam = state.camera || {};
  return {
    schema_version: SPATIAL_CONTEXT_ENVELOPE_VERSION,
    read_only: true,
    repo_scope: String(state.repoScope || state.repoId || 'default'),
    perspective: String(state.perspective || 'codebase'),
    rev: String(state.rev || 'HEAD'),
    compare_rev: String(state.compareRev || ''),
    stratum: state.stratum === 'full_graph' ? 'full_graph' : 'code_graph',
    analytical_field: ANALYTICAL_FIELD_MAP[state.analyticalField]?.id || 'committed_bytes',
    selected_canonical_id: state.selectedCanonicalId || null,
    selected_region_id: state.selectedRegionId || null,
    slice_plane: {
      axis: state.sliceAxis || 'off',
      offset: Number.isFinite(Number(state.slicePos)) ? Number(state.slicePos) : 0,
    },
    camera: {
      yaw: Number.isFinite(Number(cam.yaw)) ? Number(cam.yaw) : 0,
      pitch: Number.isFinite(Number(cam.pitch)) ? Number(cam.pitch) : 0,
      distance: Number.isFinite(Number(cam.distance)) ? Number(cam.distance) : 0,
      target: Array.isArray(cam.target) ? cam.target.slice(0, 3) : [0, 0, 0],
      presentation_context_only: true,
      authority: false,
    },
  };
}






export function executeSpatialQuery(state = {}, req = {}) {
  const kind = String(req.kind || 'pick');
  const envelope = buildSpatialContextEnvelope(state);
  const entities = Array.isArray(state.entities) ? state.entities : [];
  const edges = Array.isArray(state.edges) ? state.edges : [];
  const stratum = req.stratum || envelope.stratum;
  const includeSpec = stratum === 'full_graph';
  const filteredEdges = edges.filter((e) => {
    if (!e) return false;
    const ek = String(e.edge_kind || e.kind || '');
    if (!includeSpec && ek.toLowerCase() === 'spec_ref') return false;
    return true;
  });
  const activeEdges = filteredEdges.filter((e) => String(e.change_kind || '').toLowerCase() !== 'removed');

  const entityById = new Map();
  const entityByShortId = new Map();
  for (const ent of entities) {
    if (!ent) continue;
    if (ent.canonical_id) entityById.set(ent.canonical_id, ent);
    if (ent.key?.id) entityByShortId.set(ent.key.id, ent);
  }
  const resolveEntity = (ref) => entityById.get(ref) || entityByShortId.get(ref) || null;
  const resolveCanonicalId = (ref) => {
    const ent = resolveEntity(ref);
    return ent ? ent.canonical_id : String(ref || '');
  };

  const subjectIds = new Set();
  const matchedEdges = [];
  const notes = [];

  if (kind === 'pick') {
    const ref = req.canonicalId || state.selectedCanonicalId || '';
    const ent = resolveEntity(ref);
    if (ent) {
      subjectIds.add(ent.canonical_id);
      notes.push(`Exact pick resolved to ${ent.canonical_id}`);
    } else {
      notes.push('No canonical entity matched pick target.');
    }
  } else if (kind === 'region') {
    const regId = req.regionId || state.selectedRegionId || '';
    const regions = Array.isArray(state.regions) ? state.regions : [];
    const found = regions.find((r) => r.id === regId);
    const members = found ? (found.constituentIds || found.constituents || []) : [];
    if (found && Array.isArray(members)) {
      for (const cid of members) subjectIds.add(resolveCanonicalId(cid));
      notes.push(`Region ${regId} spans ${subjectIds.size} canonical constituents.`);
    }
  } else if (kind === 'neighborhood' || kind === 'dissect') {
    const ref = req.canonicalId || state.selectedCanonicalId || '';
    const hops = kind === 'dissect' ? Math.max(1, Number(req.hops || 2)) : Math.max(1, Number(req.hops || 1));
    const seed = resolveEntity(ref);
    if (seed) {
      subjectIds.add(seed.canonical_id);
      let frontier = new Set([seed.canonical_id]);
      for (let h = 0; h < hops; h++) {
        const next = new Set();
        for (const e of activeEdges) {
          const from = resolveCanonicalId(e.from_canonical_id || e.from);
          const to = resolveCanonicalId(e.to_canonical_id || e.to);
          if (!from || !to) continue;
          if (frontier.has(from) || frontier.has(to)) {
            matchedEdges.push(e);
            if (!subjectIds.has(from)) { subjectIds.add(from); next.add(from); }
            if (!subjectIds.has(to)) { subjectIds.add(to); next.add(to); }
          }
        }
        frontier = next;
        if (frontier.size === 0) break;
      }
      notes.push(`${kind} over ${stratum} (${hops} hop${hops === 1 ? '' : 's'}) yielded ${subjectIds.size} subjects and ${matchedEdges.length} edges.`);
    }
  } else if (kind === 'slice') {
    const axis = req.axis || state.sliceAxis || 'y';
    const offset = Number.isFinite(Number(req.offset)) ? Number(req.offset) : Number(state.slicePos || 0);
    const axisIdx = axis === 'x' ? 0 : (axis === 'z' ? 2 : 1);
    const positions = state.positions instanceof Map ? state.positions : new Map();
    for (const ent of entities) {
      const p = positions.get(ent.canonical_id);
      if (p && Number(p[axisIdx]) >= offset) {
        subjectIds.add(ent.canonical_id);
      }
    }
    notes.push(`Cross-section ${axis} >= ${offset.toFixed(2)} retained ${subjectIds.size} entities.`);
  } else if (kind === 'compare_ab') {
    for (const ent of entities) {
      const ck = String(ent.fields?.change_kind || '');
      if (ck && ck !== 'unchanged' && ck !== 'baseline') {
        subjectIds.add(ent.canonical_id);
      }
    }
    for (const e of filteredEdges) {
      const ck = String(e.change_kind || '');
      if (ck && ck !== 'unchanged' && ck !== 'baseline') {
        matchedEdges.push(e);
      }
    }
    notes.push(`A/B structural diff (${envelope.compare_rev || 'none'} -> ${envelope.rev}) identified ${subjectIds.size} changed modules.`);
  } else if (kind === 'four_reality') {
    const fr = state.metrics?.four_reality;
    const bucketKey = req.bucket || 'observed_unproven';
    const bucket = fr && fr[bucketKey];
    if (bucket && Array.isArray(bucket.entity_ids)) {
      for (const id of bucket.entity_ids) subjectIds.add(id);
      notes.push(`4-Reality state ${bucketKey}: ${bucket.count} canonical records.`);
    }
  }

  const sortedSubjects = [...subjectIds].sort();
  const dedupEdges = [];
  const seenEdge = new Set();
  for (const e of matchedEdges) {
    const eid = e.edge_id || `${e.from_canonical_id || e.from}->${e.to_canonical_id || e.to}:${e.edge_kind || e.kind || ''}`;
    if (!seenEdge.has(eid)) {
      seenEdge.add(eid);
      dedupEdges.push(eid);
    }
  }
  dedupEdges.sort();

  return {
    schema_version: SPATIAL_CONTEXT_ENVELOPE_VERSION,
    query_kind: kind,
    stratum,
    context: envelope,
    subject_ids: sortedSubjects,
    edge_ids: dedupEdges,
    coverage: {
      total_entities: entities.length,
      total_edges_in_stratum: (kind === 'compare_ab' ? filteredEdges : activeEdges).length,
      camera_is_non_authoritative: true,
    },
    notes,
  };
}





export function computeModuleAnalyticalProfile(metricsPayload, stratum = 'code_graph') {
  const byId = new Map();
  const byCanonical = new Map();
  const sdpEdgeKeys = new Set();
  const sdpViolations = [];
  let maxCbDir = 0;
  let maxCbUndir = 0;

  if (!metricsPayload) {
    return {
      stratum,
      byId,
      byCanonical,
      sdpEdgeKeys,
      sdpViolations,
      maxCbDir: 0,
      maxCbUndir: 0,
      fourRealityCounts: {},
    };
  }

  const stratumData = stratum === 'full_graph'
    ? (metricsPayload.full_graph || metricsPayload.code_graph)
    : (metricsPayload.code_graph || metricsPayload.full_graph);

  const fourRealityByEntity = new Map();
  const fr = metricsPayload.four_reality || {};


  const priorityOrder = [
    'observed_unproven',
    'potential_untouched',
    'unobserved_knowledge_boundary',
    'intended_unobserved',
    'proven_stale',
    'verified_current',
  ];
  const fourRealityCounts = {};
  for (const stateKey of priorityOrder) {
    const bucket = fr[stateKey];
    fourRealityCounts[stateKey] = Number(bucket?.count || 0);
    for (const eid of bucket?.entity_ids || []) {
      fourRealityByEntity.set(eid, stateKey);
    }
  }

  const sdpOutCount = new Map();
  const sdpInCount = new Map();
  for (const sdp of stratumData?.sdp_violations || []) {
    sdpViolations.push(sdp);
    sdpEdgeKeys.add(`${sdp.from}->${sdp.to}`);
    sdpOutCount.set(sdp.from, (sdpOutCount.get(sdp.from) || 0) + 1);
    sdpInCount.set(sdp.to, (sdpInCount.get(sdp.to) || 0) + 1);
  }

  for (const m of stratumData?.modules || []) {
    const cbDir = Number(m.cb_dir || 0);
    const cbUndir = Number(m.cb_undir || 0);
    if (cbDir > maxCbDir) maxCbDir = cbDir;
    if (cbUndir > maxCbUndir) maxCbUndir = cbUndir;
    const frState = fourRealityByEntity.get(m.canonical_id)
      || fourRealityByEntity.get(m.id)
      || 'observed_unproven';
    const rec = {
      id: m.id,
      canonicalId: m.canonical_id || m.id,
      layer: m.layer || '',
      ca: Number(m.ca || 0),
      ce: Number(m.ce || 0),
      instability: m.instability === null || m.instability === undefined ? null : Number(m.instability),
      cbDir,
      cbUndir,
      inScc: Boolean(m.in_scc),
      fourRealityState: frState,
      sdpViolationsOut: sdpOutCount.get(m.id) || 0,
      sdpViolationsIn: sdpInCount.get(m.id) || 0,
    };
    byId.set(rec.id, rec);
    byCanonical.set(rec.canonicalId, rec);
  }

  return {
    stratum,
    byId,
    byCanonical,
    sdpEdgeKeys,
    sdpViolations,
    maxCbDir,
    maxCbUndir,
    fourRealityCounts,
  };
}





export function formatStructuralDiffChips(diff, stratum = 'code_graph') {
  if (!diff) return [];
  const fmtInt = (v) => (v > 0 ? `+${v}` : String(v));
  const fmtFloat = (v) => {
    if (v === null || v === undefined || !Number.isFinite(Number(v))) return 'n/a';
    const n = Number(v);
    return (n > 0 ? '+' : '') + n.toFixed(3);
  };
  return [
    { id: 'stratum', label: stratum === 'full_graph' ? 'full_graph' : 'code_graph', value: 'stratum', tone: 'neutral', isBadge: true },
    { id: 'delta_beta_1', label: 'Δβ₁', value: fmtInt(diff.delta_beta_1 || 0), tone: (diff.delta_beta_1 || 0) > 0 ? 'warn' : 'ok', title: 'Change in 1-skeleton Betti cycle rank (|E_u| - |V| + beta_0)' },
    { id: 'delta_triangles', label: 'ΔT', value: fmtInt(diff.delta_triangles || 0), tone: 'neutral', title: 'Change in undirected triangle count' },
    { id: 'delta_q_opt', label: 'ΔQ', value: fmtFloat(diff.delta_q_opt), tone: (diff.delta_q_opt ?? 0) < -0.02 ? 'warn' : 'ok', title: 'Change in deterministic CNM greedy modularity Q_opt' },
    { id: 'delta_hhi_in', label: 'ΔHHI', value: fmtFloat(diff.delta_hhi_in), tone: (diff.delta_hhi_in ?? 0) > 0.03 ? 'warn' : 'neutral', title: 'Change in in-degree dependency concentration HHI_in' },
    { id: 'delta_sdp', label: 'ΔSDP', value: fmtInt(diff.delta_sdp || 0), tone: (diff.delta_sdp || 0) > 0 ? 'err' : ((diff.delta_sdp || 0) < 0 ? 'ok' : 'neutral'), title: 'Change in Stable Dependencies Principle violations (I(u) < I(v))' },
  ];
}






export function buildHistoricalFreezeGuard(state = {}) {
  const perspective = String(state.perspective || 'codebase');
  const pinnedHead = String(state.pinnedHeadSha || '').trim();
  const activeRev = String(state.activeRevSha || state.codebaseRev || '').trim();
  const isHistoricalCodebase = perspective === 'codebase'
    && Boolean(pinnedHead)
    && Boolean(activeRev)
    && activeRev !== 'HEAD'
    && activeRev !== pinnedHead;
  const isHistoricalGovernance = perspective === 'governance' && Boolean(state.streamScrubActive);
  const isDraftActive = Boolean(state.intentDraftFocused || (state.intentDraftText && state.intentDraftText.trim().length > 0));
  const freezeGeometry = isHistoricalCodebase || isHistoricalGovernance;
  return {
    freezeGeometry,
    preserveDraftAndFocus: isDraftActive || Boolean(state.selectedCanonicalId),
    reason: isHistoricalCodebase
      ? 'historical_commit_frozen'
      : (isHistoricalGovernance ? 'governance_sequence_pinned' : (isDraftActive ? 'draft_continuity_guard' : 'live_incremental')),
    shouldApplyLiveGeometryRefresh: !freezeGeometry,
    shouldResetCamera: false,
    shouldClearSelection: false,
    shouldClearDraft: false,
  };
}
