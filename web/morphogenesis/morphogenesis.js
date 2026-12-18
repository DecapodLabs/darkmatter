export const ENGINE_VERSION = 'darkmatter.morphogenesis.v1';
export const PRESENTATION_CONTRACT_VERSION = 'darkmatter.presentation.v1';
export const OBSERVE_SCHEMA_VERSION = 'decapod.observe.v1';
export const SUPERVISORY_SCHEMA_VERSION = 'decapod.observe-supervisory.v1';



export function buildRuntimeCapabilities({
  surface = 'local_desktop',
  amnionStatus = 'available',
  amnionReason = '',
  cloudStatus = 'local_only',
  cloudDetail = '',
  gpuBackend = 'webgl2',
  gpuRenderer = '',
} = {}) {
  const normalizedSurface = surface === 'signed_out_preview'
    ? 'signed_out_preview'
    : (surface === 'cloud_hosted' || surface === 'hosted_cloud' ? 'cloud_hosted' : 'local_desktop');
  const normalizedGpu = gpuBackend === 'webgl2' ? 'webgl2' : (gpuBackend === '2d_fallback_context_lost' ? '2d_fallback_context_lost' : '2d_fallback');
  const isLocal = normalizedSurface === 'local_desktop';
  const isPreview = normalizedSurface === 'signed_out_preview';

  let execPosture = 'unavailable';
  let execLabel = 'Unavailable';
  let execDetail = amnionReason || '';
  if (isLocal) {
    if (amnionStatus === 'available' || amnionStatus === true) {
      execPosture = 'available';
      execLabel = 'Available';
      execDetail = execDetail || 'Local loopback Pincher/Amnion execution boundary is active.';
    } else if (amnionStatus === 'read_only') {
      execPosture = 'read_only';
      execLabel = 'Read-Only Session';
      execDetail = execDetail || 'Started in read-only or fixture observation mode; execution disabled.';
    } else {
      execPosture = 'unavailable';
      execLabel = 'Unavailable';
      execDetail = execDetail || 'Local Pincher/Amnion bridge unavailable; observation remains active.';
    }
  } else if (isPreview) {
    execPosture = 'preview_only';
    execLabel = 'Preview Only';
    execDetail = execDetail || 'Signed-out non-customer architectural preview; zero customer data and zero remote execution.';
  } else {
    execPosture = 'local_required';
    execLabel = 'Local Desktop Required';
    execDetail = execDetail || 'Hosted browser surface is observation-only; no browser executor exists.';
  }

  let syncPosture = 'local_only';
  let syncLabel = 'Local-Only';
  let syncDetail = cloudDetail || '';
  if (isPreview || cloudStatus === 'preview_reference') {
    syncPosture = 'preview_reference';
    syncLabel = 'Preview (Non-Customer)';
    syncDetail = syncDetail || 'Deterministic reference architecture specimen rendered locally in browser; zero network fetches.';
  } else if (cloudStatus === 'connected' || cloudStatus === true) {
    syncPosture = 'connected';
    syncLabel = 'Connected';
    syncDetail = syncDetail || 'Decapod Cloud authenticated via local OS-Keychain DPoP.';
  } else if (cloudStatus === 'hosted_managed') {
    syncPosture = 'hosted_managed';
    syncLabel = 'Hosted Cloud';
    syncDetail = syncDetail || 'Serving authorized tenant observation snapshots from Cloud.';
  } else if (cloudStatus === 'configured_disconnected') {
    syncPosture = 'configured_disconnected';
    syncLabel = 'Local-Only (Cloud Signed Out)';
    syncDetail = syncDetail || 'Cloud connector available; currently operating strictly locally.';
  } else {
    syncPosture = 'local_only';
    syncLabel = 'Local-Only';
    syncDetail = syncDetail || 'Standalone loopback observation; zero remote source upload.';
  }

  return {
    contract_version: PRESENTATION_CONTRACT_VERSION,
    surface: normalizedSurface,
    surface_label: isPreview
      ? 'Preview · Reference Architecture (Non-Customer)'
      : (isLocal ? 'Local Desktop' : 'Hosted Cloud'),
    gpu_specimen: {
      backend: normalizedGpu,
      label: normalizedGpu === 'webgl2'
        ? 'WebGL2'
        : (normalizedGpu === '2d_fallback_context_lost' ? '2D Fallback (Context Lost)' : '2D Fallback'),
      renderer: String(gpuRenderer || ''),
      hardware_accelerated: normalizedGpu === 'webgl2',
    },
    local_execution: {
      posture: execPosture,
      label: execLabel,
      available: execPosture === 'available',
      detail: execDetail,
    },
    cloud_sync: {
      posture: syncPosture,
      label: syncLabel,
      detail: syncDetail,
    },
  };
}

export const REPRESENTATION_MODES = Object.freeze(['mesh', 'voxel', 'decompose', 'schematic']);

export const STRATA_META = Object.freeze([
  { id: 'seed', index: 0, label: '01 SEED', y: -105, desc: 'Intents, Living Specs, Config, Risk Zones, Claims' },
  { id: 'root', index: 1, label: '02 ROOT', y: -35, desc: 'Obligations, Decisions, Decision Sessions, Advisory Knowledge' },
  { id: 'growth', index: 2, label: '03 GROWTH', y: 35, desc: 'Tasks, Authoring Bindings, Agents, Witnessed Effects' },
  { id: 'living_object', index: 3, label: '04 LIVING OBJECT', y: 105, desc: 'Task Verifications, Proof Events, Approvals, Derived Cache, Receipts' },
]);


export const AUTHORITY_GRAMMAR = Object.freeze({
  authoritative_operational: {
    shape: 'hexagon', stroke: 'solid', lineWidth: 2.2, pattern: 'solid', glyph: '⬡',
    label: 'Authoritative Operational', color: '#38bdf8',
  },
  immutable_history: {
    shape: 'octagon', stroke: 'double', lineWidth: 2.0, pattern: 'ring', glyph: '◈',
    label: 'Immutable History', color: '#818cf8',
  },
  artifact_ref: {
    shape: 'square', stroke: 'solid', lineWidth: 2.2, pattern: 'corner_ticks', glyph: '▣',
    label: 'Tracked Artifact Ref', color: '#34d399',
  },
  authored_input: {
    shape: 'rounded_square', stroke: 'dashed', lineWidth: 1.8, pattern: 'diagonal', glyph: '§',
    label: 'Authored Input', color: '#c084fc',
  },
  assertion: {
    shape: 'diamond', stroke: 'dashed', lineWidth: 1.8, pattern: 'hollow', glyph: '◇',
    label: 'Assertion / Claim', color: '#f59e0b',
  },
  advisory_knowledge: {
    shape: 'circle', stroke: 'dotted', lineWidth: 1.6, pattern: 'dots', glyph: '◌',
    label: 'Advisory Knowledge', color: '#94a3b8',
  },
  derived_cache: {
    shape: 'triangle', stroke: 'dashed', lineWidth: 1.7, pattern: 'hatch', glyph: '≈',
    label: 'Derived Cache (Non-Authoritative)', color: '#fb923c',
  },
  service_metadata: {
    shape: 'circle', stroke: 'dotted', lineWidth: 1.4, pattern: 'hollow', glyph: '◦',
    label: 'Service Metadata', color: '#64748b',
  },
});

export const EPISTEMIC_BADGE_GRAMMAR = Object.freeze({
  verified: { glyph: '✓', pattern: 'solid', stroke: 'solid', label: 'Verified (Head-Bound)', color: '#10b981' },
  contradictory: { glyph: '⚡', pattern: 'crosshatch', stroke: 'double', label: 'Contradictory Evidence', color: '#f43f5e' },
  revoked: { glyph: '⊘', pattern: 'strike', stroke: 'dashed', label: 'Revoked (Historical)', color: '#fb7185' },
  expired: { glyph: '⌛', pattern: 'strike', stroke: 'dashed', label: 'Expired', color: '#f59e0b' },
  stale: { glyph: '△', pattern: 'hatch', stroke: 'dashed', label: 'Stale / Superseded', color: '#f59e0b' },
  mismatched_fence: { glyph: '≠', pattern: 'crosshatch', stroke: 'double', label: 'Fence / Revision Mismatch', color: '#ef4444' },
  unresolved: { glyph: '?', pattern: 'hollow', stroke: 'dotted', label: 'Unresolved Target', color: '#eab308' },
  orphaned: { glyph: '⊥', pattern: 'hollow', stroke: 'dotted', label: 'Orphaned Historical Ref', color: '#f97316' },
  missing_provenance: { glyph: '∅', pattern: 'hollow', stroke: 'dashed', label: 'Missing Legacy Provenance', color: '#fbbf24' },
  in_cycle: { glyph: '⟳', pattern: 'ring', stroke: 'double', label: 'In Graph Cycle', color: '#ec4899' },
  advisory: { glyph: '◌', pattern: 'dots', stroke: 'dotted', label: 'Advisory Only', color: '#94a3b8' },
  derived: { glyph: '≈', pattern: 'hatch', stroke: 'dashed', label: 'Derived Projection', color: '#fb923c' },
});

export const EDGE_BASIS_GRAMMAR = Object.freeze({
  explicit_fk: { dash: [], width: 2.0, arrow: 'filled', label: 'Explicit FK', color: '#38bdf8' },
  validated_ref: { dash: [8, 3], width: 1.9, arrow: 'filled', label: 'Validated Ref', color: '#34d399' },
  witnessed_effect: { dash: [], width: 2.4, arrow: 'double', label: 'Witnessed Effect', color: '#22d3ee' },
  recorded_assertion: { dash: [5, 5], width: 1.6, arrow: 'open', label: 'Recorded Assertion', color: '#f59e0b' },
  inferred_ref: { dash: [2, 4], width: 1.3, arrow: 'open', label: 'Advisory / Inferred Ref', color: '#94a3b8' },
  potential_consequence: { dash: [6, 3, 2, 3], width: 1.5, arrow: 'open', label: 'Potential Consequence', color: '#c084fc' },
});

export const REENTRY_MARKER_GRAMMAR = Object.freeze({
  actionable_human_dependency: { glyph: '!', ringStyle: 'double', color: '#f43f5e', label: 'Actionable Human Dependency (Kernel)' },
  invalidated_proof: { glyph: '△', ringStyle: 'double', color: '#fb923c', label: 'Stale / Invalidated Proof (Kernel)' },
  material_decision: { glyph: '◈', ringStyle: 'dashed', color: '#818cf8', label: 'Material Decision Delta (Kernel)' },
  obligation_delta: { glyph: '⬡', ringStyle: 'dashed', color: '#f59e0b', label: 'Obligation Delta (Kernel)' },
  quiet: { glyph: '+', ringStyle: 'dashed', color: '#10b981', label: 'Quiet Verified Evolution' },
});


export function createSubjectRef(scene, entity) {
  if (!entity || !entity.canonical_id) return null;
  const src = scene?.source || {};
  let rev = src.observed_head_sha || '';
  if (entity.candidate_binding?.candidate_sha) {
    rev = entity.candidate_binding.candidate_sha;
  } else if (typeof entity.revision === 'number') {
    rev = rev ? `${rev.slice(0, 8)}@rev:${entity.revision}` : `rev:${entity.revision}`;
  }
  if (!rev) rev = src.snapshot_id || 'observed';
  const freshness = (src.coverage === 'truncated' || src.coverage === 'partial' || src.coverage === 'stale')
    && entity.coverage === 'observed'
    ? src.coverage
    : (entity.coverage || 'observed');

  return {
    repo_scope: entity.key?.repo_scope || src.repo_scope || '',
    tenant_scope: src.tenant_scope || '',
    entity_kind: entity.key?.kind || 'unknown',
    entity_id: entity.key?.id || '',
    canonical_id: entity.canonical_id,
    revision: rev,
    provenance: entity.provenance || { carrier: 'unknown', source_location: '', primary_key: '' },
    freshness,
    observed_at: scene?.observed_at || '',
    authority: entity.authority || 'service_metadata',
    selection_only: true,
  };
}

export function createViewerState(scene) {
  const streams = Array.isArray(scene?.event_streams) ? scene.event_streams : [];
  const defaultStream = streams.length > 0 ? streams[0].stream : '';
  const defaultMaxSeq = streams.length > 0 ? streams[0].max_seq : 0;

  return {
    mode: 'mesh',
    voxelResolution: 'kind',
    decompositionDepth: 1,
    camera: {
      yaw: 0.58,
      pitch: 0.34,
      zoom: 1.0,
      panX: 0,
      panY: 0,
    },
    explode: 0.0,
    sliceEnabled: false,
    sliceY: 0.0,
    sliceBand: 42.0,
    xray: false,
    reducedMotion: false,
    textViewOpen: false,
    selectedCanonicalID: null,
    selectedSubjectRef: null,
    selectedAggregateID: null,
    isolatedCanonicalID: null,
    streamSelection: defaultStream,
    streamSeqCursor: defaultMaxSeq,
    streamScrubActive: false,
    pinnedBaseline: null,
    supervisoryEnvelope: null,
    reentryOverlayEnabled: false,
    interventionPreview: null,
    previewDrawerOpen: false,
  };
}


export function selectEntity(state, scene, canonicalID) {
  if (!canonicalID) {
    state.selectedCanonicalID = null;
    state.selectedSubjectRef = null;
    state.selectedAggregateID = null;
    return state;
  }
  const ent = (scene?.entities || []).find((e) => e.canonical_id === canonicalID) || null;
  if (!ent) {
    state.selectedCanonicalID = null;
    state.selectedSubjectRef = null;
    return state;
  }
  state.selectedCanonicalID = ent.canonical_id;
  state.selectedSubjectRef = createSubjectRef(scene, ent);
  state.selectedAggregateID = null;
  return state;
}



export function switchMode(state, nextMode) {
  if (!REPRESENTATION_MODES.includes(nextMode)) {
    return state;
  }
  state.mode = nextMode;
  if (nextMode === 'schematic') {
    state.sliceEnabled = true;
  }
  return state;
}

export function orbitCamera(state, deltaYaw, deltaPitch) {
  state.camera.yaw = normalizeFinite(state.camera.yaw + deltaYaw, 0.58);
  state.camera.pitch = clamp(normalizeFinite(state.camera.pitch + deltaPitch, 0.34), -1.35, 1.35);
  return state;
}

export function panCamera(state, dx, dy) {
  state.camera.panX = clamp(normalizeFinite(state.camera.panX + dx, 0), -1200, 1200);
  state.camera.panY = clamp(normalizeFinite(state.camera.panY + dy, 0), -1200, 1200);
  return state;
}

export function zoomToCursor(state, zoomFactor, cursorX, cursorY, width, height) {
  const prevZoom = clamp(normalizeFinite(state.camera.zoom, 1.0), 0.35, 4.5);
  const nextZoom = clamp(normalizeFinite(prevZoom * zoomFactor, prevZoom), 0.35, 4.5);
  const cx = width / 2;
  const cy = height / 2;
  const relX = cursorX - cx - state.camera.panX;
  const relY = cursorY - cy - state.camera.panY;
  const ratio = nextZoom / prevZoom;
  state.camera.panX = clamp(normalizeFinite(state.camera.panX - relX * (ratio - 1), 0), -1200, 1200);
  state.camera.panY = clamp(normalizeFinite(state.camera.panY - relY * (ratio - 1), 0), -1200, 1200);
  state.camera.zoom = nextZoom;
  return state;
}

export function computeLOD(zoom) {
  if (zoom < 0.72) return 'macro';
  if (zoom < 1.55) return 'meso';
  return 'micro';
}



export function pinBaselineSnapshot(state, scene, label = '') {
  if (!scene || !scene.source) {
    state.pinnedBaseline = null;
    state.supervisoryEnvelope = null;
    state.reentryOverlayEnabled = false;
    return null;
  }
  const baselineRef = scene.source.observed_head_sha || scene.source.snapshot_id || '';
  const pin = {
    baseline_ref: baselineRef,
    snapshot_id: scene.source.snapshot_id || '',
    repo_scope: scene.source.repo_scope || '',
    head_sha: scene.source.observed_head_sha || '',
    observed_at: scene.observed_at || '',
    coverage: scene.source.coverage || 'observed',
    label: label || `Pinned ${baselineRef || 'baseline'}`,
    is_observation_baseline_only: true,
  };
  state.pinnedBaseline = pin;
  state.reentryOverlayEnabled = true;
  return pin;
}

function isCanonicalSupervisoryProjection(candidate) {
  return Boolean(
    candidate &&
    typeof candidate === 'object' &&
    candidate.schema_version === OBSERVE_SCHEMA_VERSION &&
    candidate.projection_schema_version === SUPERVISORY_SCHEMA_VERSION
  );
}





export function unwrapSupervisoryProjection(envelopeOrProjection) {
  if (!envelopeOrProjection || typeof envelopeOrProjection !== 'object') return null;
  if (isCanonicalSupervisoryProjection(envelopeOrProjection)) {
    return envelopeOrProjection;
  }
  for (const key of ['projection', 'result', 'data']) {
    const inner = envelopeOrProjection[key];
    if (isCanonicalSupervisoryProjection(inner)) {
      return inner;
    }
  }
  return null;
}




export function deriveSupervisoryDisplayPosture(envelopeOrProjection) {
  const proj = unwrapSupervisoryProjection(envelopeOrProjection);
  const availability = envelopeOrProjection?.availability || (proj ? 'available' : 'unavailable');
  if (!proj || availability === 'unavailable' || availability === 'unsupported_decapod_release') {
    return {
      posture: 'incomplete_observation',
      availability,
      completeness: proj?.baseline?.completeness || 'unavailable',
      baseline_is_observation_baseline_only: true,
      actionable_human_count: 0,
      invalidated_proof_count: 0,
      material_decision_count: 0,
      unknown_count: proj?.epistemic_summary?.unknowns?.length || 1,
      structural_reasons: [
        envelopeOrProjection?.notice ||
          'Canonical decapod.observe-supervisory.v1 projection is unavailable; never reported as an empty delta.',
      ],
    };
  }

  const baseline = proj.baseline || {};
  const deps = Array.isArray(proj.actionable_human_dependencies) ? proj.actionable_human_dependencies : [];
  const admissibleHuman = deps.filter((d) => Boolean(d.admissible_dependency)).length;
  const proofChanges = Array.isArray(proj.assumption_proof_delta?.proof_changes)
    ? proj.assumption_proof_delta.proof_changes
    : [];
  const invalidatedProofs = proofChanges.filter(
    (pc) => Boolean(pc.invalidated_or_stale) || pc.current_applicability === 'failed'
  ).length;
  const decisions = Array.isArray(proj.material_decisions) ? proj.material_decisions : [];
  const unknowns = Array.isArray(proj.epistemic_summary?.unknowns) ? proj.epistemic_summary.unknowns : [];
  const completeness = baseline.completeness || 'unavailable';

  const result = {
    posture: 'no_material_change',
    availability,
    completeness,
    baseline_is_observation_baseline_only: Boolean(baseline.is_observation_baseline_only),
    actionable_human_count: admissibleHuman,
    invalidated_proof_count: invalidatedProofs,
    material_decision_count: decisions.length,
    unknown_count: unknowns.length,
    structural_reasons: [],
  };

  if (completeness === 'unavailable' || baseline.resolution_status === 'unavailable') {
    result.posture = 'incomplete_observation';
    result.structural_reasons.push('Decapod supervisory baseline is unavailable; failing closed without fabricating an empty delta.');
    return result;
  }

  if (admissibleHuman > 0 || invalidatedProofs > 0) {
    result.posture = 'actionable_exception';
    if (admissibleHuman > 0) {
      result.structural_reasons.push(`Decapod kernel surfaced ${admissibleHuman} admissible actionable human dependency item(s).`);
    }
    if (invalidatedProofs > 0) {
      result.structural_reasons.push(`Decapod kernel surfaced ${invalidatedProofs} stale, failed, or invalidated proof applicability change(s).`);
    }
    if (completeness === 'partial') {
      result.structural_reasons.push('Baseline history is partial; unexamined records may exist.');
    }
    return result;
  }

  if (completeness === 'partial') {
    result.posture = 'incomplete_observation';
    result.structural_reasons.push('Decapod supervisory history is partial; cannot certify quiet complete coverage.');
    return result;
  }

  const icd = proj.intent_constraint_delta || {};
  const nhw = proj.non_human_work_summary || {};
  const hasQuietChanges = decisions.length > 0 ||
    (icd.accepted_constraints_added || []).length > 0 ||
    (icd.accepted_constraints_removed || []).length > 0 ||
    (icd.obligations_delta || []).length > 0 ||
    (proj.assumption_proof_delta?.assumption_changes || []).length > 0 ||
    (proj.epistemic_summary?.observed_recorded_facts || []).length > 0 ||
    Number(nhw.eligible_completion_count || 0) > 0;

  if (hasQuietChanges) {
    result.posture = 'quiet_verified_evolution';
    result.structural_reasons.push('Zero admissible human dependencies and zero invalidated proofs across complete Decapod supervisory observation.');
    return result;
  }

  result.structural_reasons.push('No material supervisory delta reported by Decapod between baseline and current observation.');
  return result;
}



export function projectSupervisoryMarkers(scene, envelopeOrProjection) {
  const markers = new Map();
  if (!envelopeOrProjection) return markers;

  if (Array.isArray(envelopeOrProjection.specimen_markers) && envelopeOrProjection.specimen_markers.length > 0) {
    for (const m of envelopeOrProjection.specimen_markers) {
      const grammar = REENTRY_MARKER_GRAMMAR[m.marker_kind] || REENTRY_MARKER_GRAMMAR.quiet;
      if (m.canonical_id && (!markers.has(m.canonical_id) || m.requires_human)) {
        markers.set(m.canonical_id, grammar);
      }
    }
    return markers;
  }

  const proj = unwrapSupervisoryProjection(envelopeOrProjection);
  if (!proj) return markers;

  const byKindID = new Map();
  for (const e of scene?.entities || []) {
    byKindID.set(`${String(e.key?.kind || '').toLowerCase()}::${e.key?.id || ''}`, e.canonical_id);
  }
  const resolve = (kind, id) => {
    let k = String(kind || '').toLowerCase();
    if (k === 'todo') k = 'task';
    return byKindID.get(`${k}::${id}`) || '';
  };

  for (const dep of proj.actionable_human_dependencies || []) {
    const cid = resolve(dep.subject_kind, dep.subject_id);
    if (cid) markers.set(cid, REENTRY_MARKER_GRAMMAR.actionable_human_dependency);
  }
  for (const pc of proj.assumption_proof_delta?.proof_changes || []) {
    if (!pc.invalidated_or_stale && pc.current_applicability !== 'failed') continue;
    const cid = resolve(pc.subject_kind, pc.subject_id) || (pc.claim_id ? resolve('claim', pc.claim_id) : '') || resolve('task_verification', pc.subject_id);
    if (cid && !markers.has(cid)) markers.set(cid, REENTRY_MARKER_GRAMMAR.invalidated_proof);
  }
  for (const dec of proj.material_decisions || []) {
    const cid = resolve('decision', dec.decision_id);
    if (cid && !markers.has(cid)) markers.set(cid, REENTRY_MARKER_GRAMMAR.material_decision);
  }
  for (const ob of proj.intent_constraint_delta?.obligations_delta || []) {
    if (ob.change_kind === 'unchanged') continue;
    const cid = resolve('obligation', ob.obligation_id);
    if (cid && !markers.has(cid)) markers.set(cid, REENTRY_MARKER_GRAMMAR.obligation_delta);
  }
  return markers;
}




export function buildLocalInterventionPreview(scene, subjectRef, kernelSupervisory = null) {
  if (!scene || !subjectRef || !subjectRef.canonical_id) {
    return {
      schema_version: 'darkmatter.intervention_preview.v1',
      read_only: true,
      selection_is_context_only: true,
      mutating_action_executed: false,
      zero_cli_commands: true,
      subject_found: false,
      revision_matched: false,
      applicable_authority: {
        selection_is_context_only: true,
        authorized_to_preview: false,
        fresh_intent_required: true,
        governed_execution_path: 'authenticated_pincher_amnion_governed_intent',
        denial_reason: 'No valid typed subject reference selected.',
      },
      known_consequences: [],
      conditional_consequences: [],
      alternatives: [],
      uncertainty: [],
      evidence_refs: [],
    };
  }

  const ent = (scene.entities || []).find((e) => e.canonical_id === subjectRef.canonical_id);
  if (!ent) {
    return {
      schema_version: 'darkmatter.intervention_preview.v1',
      read_only: true,
      selection_is_context_only: true,
      mutating_action_executed: false,
      zero_cli_commands: true,
      subject_found: false,
      revision_matched: false,
      subject: subjectRef,
      applicable_authority: {
        selection_is_context_only: true,
        authorized_to_preview: false,
        fresh_intent_required: true,
        governed_execution_path: 'authenticated_pincher_amnion_governed_intent',
        denial_reason: 'Selected typed subject is absent from the current authorized observation.',
      },
      known_consequences: [],
      conditional_consequences: [],
      alternatives: [],
      uncertainty: [],
      evidence_refs: [],
    };
  }

  const proj = unwrapSupervisoryProjection(kernelSupervisory);
  let matchedKernelDep = null;
  if (proj && Array.isArray(proj.actionable_human_dependencies)) {
    matchedKernelDep = proj.actionable_human_dependencies.find((dep) => {
      let k = String(dep.subject_kind || '').toLowerCase();
      if (k === 'todo') k = 'task';
      return k === String(ent.key?.kind || '').toLowerCase() && dep.subject_id === ent.key?.id;
    }) || null;
  }

  const freshRef = createSubjectRef(scene, ent);
  const revMatched = !subjectRef.revision || subjectRef.revision === freshRef.revision;
  const incident = (scene.edges || []).filter((ed) => ed.from_canonical_id === ent.canonical_id || ed.to_canonical_id === ent.canonical_id);
  const isQuiet = !matchedKernelDep && !ent.in_cycle && (!ent.epistemic_flags || ent.epistemic_flags.length === 0) &&
    !['contradictory', 'revoked', 'expired', 'stale', 'failed', 'mismatched_fence'].includes(ent.epistemic_state);

  const conditionalConsequences = incident.length > 0
    ? [{
        kind: 'conditional',
        basis: 'potential_consequence',
        summary: `${incident.length} connected multigraph relationship(s) may require re-evaluation if a fresh governed intent modifies this subject.`,
        affected_ids: incident.map((e) => e.edge_id),
      }]
    : [];

  if (matchedKernelDep && Array.isArray(matchedKernelDep.options_and_consequences)) {
    for (const oc of matchedKernelDep.options_and_consequences) {
      conditionalConsequences.push({
        kind: 'conditional',
        basis: oc.epistemic_class === 'observed_recorded_fact' ? 'validated_ref' : 'potential_consequence',
        summary: `Kernel option "${oc.option}": ${oc.known_consequence}`,
      });
    }
  }

  const autonomousSummary = matchedKernelDep?.permitted_continuation
    ? `Take no immediate supervisory action. Kernel-permitted continuation: ${matchedKernelDep.permitted_continuation}`
    : 'Take no supervisory intervention and allow autonomous execution and scheduled verification gates to proceed.';

  return {
    schema_version: 'darkmatter.intervention_preview.v1',
    read_only: true,
    selection_is_context_only: true,
    mutating_action_executed: false,
    zero_cli_commands: true,
    subject_found: true,
    revision_matched: revMatched,
    subject: freshRef,
    kernel_human_dependency: matchedKernelDep || undefined,
    scope: {
      repo_scope: scene.source?.repo_scope || '',
      repository_name: scene.source?.repository_name || '',
      branch: scene.source?.branch || '',
      observed_head_sha: scene.source?.observed_head_sha || '',
      freshness: scene.source?.coverage || 'observed',
      observed_at: scene.observed_at || '',
    },
    applicable_authority: {
      subject_authority: ent.authority,
      selection_is_context_only: true,
      authorized_to_preview: true,
      fresh_intent_required: true,
      governed_execution_path: 'authenticated_pincher_amnion_governed_intent',
    },
    known_consequences: [
      {
        kind: 'known',
        basis: 'validated_ref',
        summary: `Previewing ${ent.key.kind} "${ent.label}" is strictly read-only and leaves repository custody and proofs unchanged.`,
        affected_ids: [ent.canonical_id],
      },
    ],
    conditional_consequences: conditionalConsequences,
    alternatives: [
      {
        option_id: 'autonomous_continuation',
        label: 'Autonomous Continuation (No Action)',
        is_autonomous_no_action: true,
        recommended_when_quiet: isQuiet,
        requires_fresh_intent: false,
        summary: autonomousSummary,
        governance_path: 'none_required_read_only_observation',
      },
      {
        option_id: 'request_reverification',
        label: 'Request Fresh Candidate Verification',
        is_autonomous_no_action: false,
        recommended_when_quiet: false,
        requires_fresh_intent: true,
        summary: 'Initiate fresh verification bound to the current candidate revision via the authenticated Pincher/Amnion surface.',
        governance_path: 'authenticated_pincher_amnion_governed_intent',
      },
      {
        option_id: 'clarify_intent_boundary',
        label: 'Clarify Intent or Scope Boundary',
        is_autonomous_no_action: false,
        recommended_when_quiet: false,
        requires_fresh_intent: true,
        summary: 'Submit a typed intent or boundary refinement through the governed workstream surface.',
        governance_path: 'authenticated_pincher_amnion_governed_intent',
      },
    ],
    uncertainty: revMatched ? [] : [{
      unknown_id: 'unknown:revision_drift',
      kind: 'revision_drift',
      coverage: 'stale',
      description: `Selected revision ${subjectRef.revision} differs from currently observed revision ${freshRef.revision}.`,
    }],
    evidence_refs: [ent.canonical_id, ...incident.map((e) => e.edge_id), ...(matchedKernelDep?.evidence_refs || [])],
  };
}




export function buildDecompositionTree(scene, selectedCanonicalID) {
  const entities = scene?.entities || [];
  const edges = scene?.edges || [];
  const target = entities.find((e) => e.canonical_id === selectedCanonicalID) || entities[0] || null;
  if (!target) return null;

  const byCID = new Map(entities.map((e) => [e.canonical_id, e]));
  const facets = [];

  if (target.provenance) {
    facets.push({
      facetID: `${target.canonical_id}::facet::provenance`,
      parentCanonicalID: target.canonical_id,
      kind: 'provenance',
      label: `Provenance: ${target.provenance.source_location} (${target.provenance.carrier})`,
      authority: target.authority,
    });
  }
  if (target.task_custody) {
    facets.push({
      facetID: `${target.canonical_id}::facet::custody`,
      parentCanonicalID: target.canonical_id,
      kind: 'custody',
      label: `Primary Custody: ${target.task_custody.primary_custody || 'unclaimed'} (secondary=${(target.task_custody.secondary_owners || []).length})`,
      authority: 'authoritative_operational',
    });
  }
  if (target.candidate_binding) {
    facets.push({
      facetID: `${target.canonical_id}::facet::binding`,
      parentCanonicalID: target.canonical_id,
      kind: 'candidate_binding',
      label: `Binding: ${target.candidate_binding.binding_source} sha=${(target.candidate_binding.candidate_sha || 'none').slice(0, 8)}`,
      authority: 'artifact_ref',
    });
  }

  const neighbors = [];
  for (const ed of edges) {
    if (ed.from_canonical_id === target.canonical_id) {
      const n = byCID.get(ed.to_canonical_id);
      if (n) neighbors.push({ direction: 'outgoing', edge: ed, entity: n });
    } else if (ed.to_canonical_id === target.canonical_id) {
      const n = byCID.get(ed.from_canonical_id);
      if (n) neighbors.push({ direction: 'incoming', edge: ed, entity: n });
    }
  }

  return {
    rootCanonicalID: target.canonical_id,
    rootSubjectRef: createSubjectRef(scene, target),
    rootEntity: target,
    facets,
    neighbors,
  };
}


export function evaluateStreamHorizon(scene, streamName, maxSeq) {
  const allEvents = Array.isArray(scene?.events) ? scene.events : [];
  const streamMeta = (scene?.event_streams || []).find((s) => s.stream === streamName) || null;
  if (!streamName || !streamMeta) {
    return {
      stream: streamName || '',
      meta: null,
      discreteEvents: [],
      activeEvent: null,
      touchedSubjectIDs: new Set(),
      crossStreamComparable: false,
      wallClockAuthoritative: false,
    };
  }
  const streamEvents = allEvents
    .filter((ev) => ev.stream === streamName)
    .sort((a, b) => (a.seq - b.seq) || String(a.event_id).localeCompare(String(b.event_id)));

  const visible = streamEvents.filter((ev) => ev.seq <= maxSeq);
  const activeEvent = visible.length > 0 ? visible[visible.length - 1] : null;
  const touched = new Set();
  for (const ev of visible) {
    if (ev.subject_id) touched.add(ev.subject_id);
    if (ev.payload && typeof ev.payload === 'object') {
      for (const k of ['task_id', 'todo_id', 'claim_id', 'decision_id', 'approval_id', 'worktree_id']) {
        if (typeof ev.payload[k] === 'string' && ev.payload[k]) touched.add(ev.payload[k]);
      }
    }
  }
  return {
    stream: streamName,
    meta: streamMeta,
    discreteEvents: visible,
    activeEvent,
    touchedSubjectIDs: touched,
    crossStreamComparable: false,
    wallClockAuthoritative: false,
  };
}


export function projectPoint(x, y, z, camera, width, height, mode) {
  const safeX = normalizeFinite(x, 0);
  const safeY = normalizeFinite(y, 0);
  const safeZ = normalizeFinite(z, 0);
  const zoom = clamp(normalizeFinite(camera.zoom, 1.0), 0.35, 4.5);
  const cx = width * 0.5 + normalizeFinite(camera.panX, 0);
  const cy = height * 0.5 + normalizeFinite(camera.panY, 0);

  if (mode === 'schematic') {
    const scale = 1.45 * zoom;
    const sx = cx + safeX * scale + safeZ * 0.22 * scale;
    const sy = cy - safeY * scale + safeZ * 0.16 * scale;
    return {
      sx: round3(normalizeFinite(sx, cx)),
      sy: round3(normalizeFinite(sy, cy)),
      depth: round3(normalizeFinite(safeZ, 0)),
      scale: round3(scale),
    };
  }

  const cosY = Math.cos(camera.yaw);
  const sinY = Math.sin(camera.yaw);
  const cosP = Math.cos(camera.pitch);
  const sinP = Math.sin(camera.pitch);

  const rx = safeX * cosY - safeZ * sinY;
  const rz1 = safeX * sinY + safeZ * cosY;
  const ry = safeY * cosP - rz1 * sinP;
  const rz = safeY * sinP + rz1 * cosP;

  const camDist = 640.0;
  const denom = Math.max(120.0, camDist - rz);
  const persp = (camDist / denom) * zoom * 1.18;

  return {
    sx: round3(normalizeFinite(cx + rx * persp, cx)),
    sy: round3(normalizeFinite(cy - ry * persp, cy)),
    depth: round3(normalizeFinite(rz, 0)),
    scale: round3(normalizeFinite(persp, 1.0)),
  };
}

export function getEntityExplodedPosition(entity, explodeFactor) {
  const c = entity?.coordinates || { x: 0, y: 0, z: 0, stratum_index: 0, radius: 7 };
  const sIdx = Number.isFinite(c.stratum_index) ? c.stratum_index : 0;
  const shiftY = (sIdx - 1.5) * 52.0 * clamp(normalizeFinite(explodeFactor, 0), 0, 1);
  return {
    x: normalizeFinite(c.x, 0),
    y: normalizeFinite(c.y, 0) + shiftY,
    z: normalizeFinite(c.z, 0),
    radius: clamp(normalizeFinite(c.radius, 7), 4, 24),
  };
}

export function computeNeighborhood(scene, canonicalID) {
  const set = new Set();
  if (!canonicalID) return set;
  set.add(canonicalID);
  for (const ed of scene?.edges || []) {
    if (ed.from_canonical_id === canonicalID) set.add(ed.to_canonical_id);
    if (ed.to_canonical_id === canonicalID) set.add(ed.from_canonical_id);
  }
  return set;
}

export function primaryEpistemicBadge(entity) {
  const flags = Array.isArray(entity?.epistemic_flags) ? entity.epistemic_flags : [];
  const priorityOrder = [
    'contradictory', 'mismatched_fence', 'revoked', 'expired', 'stale_cache',
    'in_cycle', 'orphaned', 'unresolved', 'missing_provenance',
  ];
  for (const flag of priorityOrder) {
    if (flags.includes(flag)) {
      if (flag === 'stale_cache') return EPISTEMIC_BADGE_GRAMMAR.stale;
      if (EPISTEMIC_BADGE_GRAMMAR[flag]) return EPISTEMIC_BADGE_GRAMMAR[flag];
    }
  }
  const st = String(entity?.epistemic_state || '').toLowerCase();
  if (EPISTEMIC_BADGE_GRAMMAR[st]) return EPISTEMIC_BADGE_GRAMMAR[st];
  if (entity?.authority === 'derived_cache') return EPISTEMIC_BADGE_GRAMMAR.derived;
  if (entity?.authority === 'advisory_knowledge') return EPISTEMIC_BADGE_GRAMMAR.advisory;
  return null;
}




export function buildRenderFrame(scene, state, width, height) {
  const w = Math.max(100, normalizeFinite(width, 960));
  const h = Math.max(100, normalizeFinite(height, 640));
  const lod = computeLOD(state.camera.zoom);
  const isolatedSet = state.isolatedCanonicalID ? computeNeighborhood(scene, state.isolatedCanonicalID) : null;
  const horizon = state.streamScrubActive
    ? evaluateStreamHorizon(scene, state.streamSelection, state.streamSeqCursor)
    : null;


  const reentryMarkers = (state.reentryOverlayEnabled && state.supervisoryEnvelope)
    ? projectSupervisoryMarkers(scene, state.supervisoryEnvelope)
    : new Map();

  const decompTree = state.mode === 'decompose'
    ? buildDecompositionTree(scene, state.selectedCanonicalID)
    : null;
  const decompNeighborSet = decompTree
    ? new Set([decompTree.rootCanonicalID, ...decompTree.neighbors.map((n) => n.entity.canonical_id)])
    : null;

  const projectedEntities = [];
  const entityMap = new Map();

  for (const ent of scene?.entities || []) {
    const pos = getEntityExplodedPosition(ent, state.explode);
    const proj = projectPoint(pos.x, pos.y, pos.z, state.camera, w, h, state.mode);
    const inSlice = !state.sliceEnabled || Math.abs(pos.y - state.sliceY) <= state.sliceBand;
    const inIsolation = !isolatedSet || isolatedSet.has(ent.canonical_id);
    const inDecomp = !decompNeighborSet || decompNeighborSet.has(ent.canonical_id);
    const touchedByHorizon = !horizon || horizon.touchedSubjectIDs.has(ent.key?.id);
    const isSelected = state.selectedCanonicalID === ent.canonical_id;
    const reentryMarker = reentryMarkers.get(ent.canonical_id) || null;

    let alpha = 1.0;
    if (!inIsolation) alpha *= 0.12;
    if (!inDecomp) alpha *= 0.16;
    if (!inSlice) alpha *= state.mode === 'schematic' ? 0.1 : 0.2;
    if (state.streamScrubActive && !touchedByHorizon) alpha *= 0.26;
    if (state.xray && !isSelected && (!ent.epistemic_flags || ent.epistemic_flags.length === 0)) {
      alpha *= 0.34;
    }
    if (state.mode === 'voxel' && !isSelected) {
      alpha *= 0.42;
    }
    if (reentryMarker) alpha = Math.max(alpha, 0.96);

    const screenRadius = clamp(round3(pos.radius * proj.scale), 4.5, 34.0);
    const grammar = AUTHORITY_GRAMMAR[ent.authority] || AUTHORITY_GRAMMAR.service_metadata;
    const badge = primaryEpistemicBadge(ent);

    const item = {
      canonicalID: ent.canonical_id,
      subjectRef: createSubjectRef(scene, ent),
      entity: ent,
      world: pos,
      sx: proj.sx,
      sy: proj.sy,
      depth: proj.depth,
      scale: proj.scale,
      screenRadius,
      alpha: round3(clamp(alpha, 0.06, 1.0)),
      inSlice,
      inIsolation,
      inDecomp,
      touchedByHorizon,
      isSelected,
      grammar,
      badge,
      reentryMarker,
      pickable: inIsolation && (state.mode !== 'schematic' || inSlice || isSelected),
    };
    projectedEntities.push(item);
    entityMap.set(ent.canonical_id, item);
  }

  projectedEntities.sort((a, b) => (a.depth - b.depth) || a.canonicalID.localeCompare(b.canonicalID));


  const projectedFacets = [];
  if (decompTree) {
    const rootItem = entityMap.get(decompTree.rootCanonicalID);
    if (rootItem) {
      const fCount = decompTree.facets.length;
      decompTree.facets.forEach((f, idx) => {
        const ang = (Math.PI * 2 * idx) / Math.max(1, fCount) - Math.PI / 2;
        const r = Math.max(48, rootItem.screenRadius * 4.2);
        const fx = round3(rootItem.sx + Math.cos(ang) * r);
        const fy = round3(rootItem.sy + Math.sin(ang) * r);
        projectedFacets.push({
          ...f,
          parentSX: rootItem.sx,
          parentSY: rootItem.sy,
          sx: fx,
          sy: fy,
        });
      });
    }
  }

  const pairSeen = new Map();
  const projectedEdges = [];
  for (const ed of scene?.edges || []) {
    const from = entityMap.get(ed.from_canonical_id);
    const to = entityMap.get(ed.to_canonical_id);
    if (!from || !to) continue;

    const pairKey = [ed.from_canonical_id, ed.to_canonical_id].sort().join('||');
    const slot = pairSeen.get(pairKey) || 0;
    pairSeen.set(pairKey, slot + 1);

    const curveOffset = (slot === 0 && !ed.in_cycle)
      ? 0
      : ((slot % 2 === 0 ? 1 : -1) * (16 + Math.floor(slot / 2) * 14) + (ed.in_cycle ? 20 : 0));

    const basisGrammar = EDGE_BASIS_GRAMMAR[ed.basis] || EDGE_BASIS_GRAMMAR.inferred_ref;
    const touchesSelected = state.selectedCanonicalID &&
      (ed.from_canonical_id === state.selectedCanonicalID || ed.to_canonical_id === state.selectedCanonicalID);

    let alpha = Math.min(from.alpha, to.alpha) * (ed.in_cycle ? 0.95 : 0.72);
    if (touchesSelected) alpha = 1.0;

    projectedEdges.push({
      edgeID: ed.edge_id,
      edge: ed,
      fromSX: from.sx,
      fromSY: from.sy,
      toSX: to.sx,
      toSY: to.sy,
      curveOffset,
      alpha: round3(clamp(alpha, 0.05, 1.0)),
      basisGrammar,
      inCycle: Boolean(ed.in_cycle),
      touchesSelected: Boolean(touchesSelected),
    });
  }

  const projectedAggregates = [];
  const aggregates = (scene?.derived_aggregates || []).filter((a) => a.resolution === state.voxelResolution);
  for (const agg of aggregates) {
    const sIdx = STRATA_META.find((s) => s.id === agg.stratum)?.index ?? 0;
    const shiftY = (sIdx - 1.5) * 52.0 * clamp(normalizeFinite(state.explode, 0), 0, 1);
    const bmin = agg.bounds_min || [0, 0, 0];
    const bmax = agg.bounds_max || [0, 0, 0];
    const corners3D = [
      [bmin[0], bmin[1] + shiftY, bmin[2]],
      [bmax[0], bmin[1] + shiftY, bmin[2]],
      [bmax[0], bmax[1] + shiftY, bmin[2]],
      [bmin[0], bmax[1] + shiftY, bmin[2]],
      [bmin[0], bmin[1] + shiftY, bmax[2]],
      [bmax[0], bmin[1] + shiftY, bmax[2]],
      [bmax[0], bmax[1] + shiftY, bmax[2]],
      [bmin[0], bmax[1] + shiftY, bmax[2]],
    ];
    const corners2D = corners3D.map(([x, y, z]) => projectPoint(x, y, z, state.camera, w, h, state.mode));
    const center = projectPoint(agg.center[0], agg.center[1] + shiftY, agg.center[2], state.camera, w, h, state.mode);
    let minSX = Infinity, minSY = Infinity, maxSX = -Infinity, maxSY = -Infinity;
    for (const c2 of corners2D) {
      if (c2.sx < minSX) minSX = c2.sx;
      if (c2.sy < minSY) minSY = c2.sy;
      if (c2.sx > maxSX) maxSX = c2.sx;
      if (c2.sy > maxSY) maxSY = c2.sy;
    }
    projectedAggregates.push({
      aggregateID: agg.aggregate_id,
      aggregate: agg,
      corners2D,
      center,
      bbox: { minSX: round3(minSX), minSY: round3(minSY), maxSX: round3(maxSX), maxSY: round3(maxSY) },
      depth: center.depth,
      isSelected: state.selectedAggregateID === agg.aggregate_id,
    });
  }
  projectedAggregates.sort((a, b) => (a.depth - b.depth) || a.aggregateID.localeCompare(b.aggregateID));

  const strataPlanes = STRATA_META.map((s) => {
    const y = s.y + (s.index - 1.5) * 52.0 * clamp(normalizeFinite(state.explode, 0), 0, 1);
    const r = 195;
    const pts = [
      projectPoint(-r, y, -r, state.camera, w, h, state.mode),
      projectPoint(r, y, -r, state.camera, w, h, state.mode),
      projectPoint(r, y, r, state.camera, w, h, state.mode),
      projectPoint(-r, y, r, state.camera, w, h, state.mode),
    ];
    const labelPt = projectPoint(-r - 12, y, 0, state.camera, w, h, state.mode);
    return { ...s, worldY: round3(y), pts, labelPt };
  });

  const slicePlane = state.sliceEnabled
    ? {
        worldY: round3(state.sliceY),
        band: round3(state.sliceBand),
        pts: [
          projectPoint(-210, state.sliceY, -210, state.camera, w, h, state.mode),
          projectPoint(210, state.sliceY, -210, state.camera, w, h, state.mode),
          projectPoint(210, state.sliceY, 210, state.camera, w, h, state.mode),
          projectPoint(-210, state.sliceY, 210, state.camera, w, h, state.mode),
        ],
      }
    : null;

  return {
    engineVersion: ENGINE_VERSION,
    mode: state.mode,
    lod,
    width: w,
    height: h,
    entities: projectedEntities,
    edges: projectedEdges,
    aggregates: projectedAggregates,
    decompositionFacets: projectedFacets,
    strataPlanes,
    slicePlane,
    horizon,
  };
}

export function pickRecordAt(frame, screenX, screenY, hitPadding = 4) {
  const x = normalizeFinite(screenX, -99999);
  const y = normalizeFinite(screenY, -99999);
  const pad = Math.max(0, normalizeFinite(hitPadding, 4));

  for (let i = frame.entities.length - 1; i >= 0; i--) {
    const item = frame.entities[i];
    if (!item.pickable) continue;
    const dx = x - item.sx;
    const dy = y - item.sy;
    const r = item.screenRadius + pad;
    if (dx * dx + dy * dy <= r * r) {
      return {
        kind: 'entity',
        canonicalID: item.canonicalID,
        subjectRef: item.subjectRef,
        record: item.entity,
        projected: item,
      };
    }
  }

  if (frame.mode === 'voxel') {
    for (let i = frame.aggregates.length - 1; i >= 0; i--) {
      const agg = frame.aggregates[i];
      if (x >= agg.bbox.minSX && x <= agg.bbox.maxSX && y >= agg.bbox.minSY && y <= agg.bbox.maxSY) {
        return {
          kind: 'derived_aggregate',
          aggregateID: agg.aggregateID,
          record: agg.aggregate,
          projected: agg,
        };
      }
    }
  }

  return null;
}


export function buildAccessibleListItems(scene, state) {
  return (scene?.entities || []).map((e) => ({
    canonicalID: e.canonical_id,
    subjectRef: createSubjectRef(scene, e),
    stratum: e.stratum,
    kind: e.key?.kind || '',
    label: e.label,
    authority: e.authority,
    coverage: e.coverage,
    epistemicState: e.epistemic_state,
    flags: e.epistemic_flags || [],
    selected: state.selectedCanonicalID === e.canonical_id,
  }));
}

export function buildAccessibleTextSummary(scene, state) {
  const lines = [];
  const src = scene?.source || {};
  lines.push(`DARKMATTER MORPHOGENESIS SCENE (${scene?.schema_version || 'unknown'})`);
  lines.push(`Repository: ${src.repository_name || 'unknown'} | Scope: ${src.repo_scope || 'unknown'} | Coverage: ${src.coverage || 'unknown'} | ReadOnly: ${Boolean(src.read_only)}`);
  lines.push(`Mode: ${state.mode} | LOD: ${computeLOD(state.camera.zoom)} | Zoom: ${state.camera.zoom.toFixed(2)}x | Slice: ${state.sliceEnabled ? `Y=${state.sliceY} +/-${state.sliceBand}` : 'off'} | XRay: ${state.xray ? 'on' : 'off'}`);
  if (state.selectedSubjectRef) {
    lines.push(`Selected SubjectRef (context-only): ${state.selectedSubjectRef.canonical_id} [rev=${state.selectedSubjectRef.revision}, freshness=${state.selectedSubjectRef.freshness}]`);
  }
  if (state.reentryOverlayEnabled && state.supervisoryEnvelope) {
    const posture = state.supervisoryEnvelope.display_posture || deriveSupervisoryDisplayPosture(state.supervisoryEnvelope);
    const proj = unwrapSupervisoryProjection(state.supervisoryEnvelope);
    const obsOnly = Boolean(proj?.baseline?.is_observation_baseline_only ?? true);
    lines.push(`Supervisory Re-entry (${SUPERVISORY_SCHEMA_VERSION}, is_observation_baseline_only=${obsOnly}): availability=${state.supervisoryEnvelope.availability || 'available'} posture=${posture.posture} completeness=${posture.completeness} human_deps=${posture.actionable_human_count} invalidated_proofs=${posture.invalidated_proof_count} unknowns=${posture.unknown_count}`);
  }
  if (state.streamScrubActive) {
    lines.push(`Temporal Stream Scrubber: stream="${state.streamSelection}" seq<=${state.streamSeqCursor} (stream-local discrete order; cross-stream seq NOT comparable; wall clocks observational)`);
  }
  if (state.mode === 'voxel') {
    lines.push(`NOTICE: Volumetric voxel aggregates (resolution=${state.voxelResolution}) are DERIVED CACHE summaries and never independent source evidence or proof.`);
  }
  lines.push('');
  lines.push(`FINDINGS (${(scene?.findings || []).length}):`);
  for (const f of scene?.findings || []) {
    lines.push(`- [${String(f.severity || 'info').toUpperCase()}] (${f.kind}) ${f.title}`);
  }
  lines.push('');
  lines.push(`PRESERVED CYCLES (${(scene?.cycles || []).length}):`);
  for (const c of scene?.cycles || []) {
    lines.push(`- ${c.cycle_id} [${c.domain}, ${c.authority}]: ${(c.member_canonical_ids || []).join(' -> ')}`);
  }
  lines.push('');
  lines.push(`ENTITIES BY STRATUM (${(scene?.entities || []).length}):`);
  for (const st of STRATA_META) {
    const members = (scene?.entities || []).filter((e) => e.stratum === st.id);
    lines.push(`  ${st.label} (${members.length}):`);
    for (const e of members) {
      const flags = (e.epistemic_flags || []).length > 0 ? ` flags=[${e.epistemic_flags.join(',')}]` : '';
      const sel = state.selectedCanonicalID === e.canonical_id ? ' *SELECTED*' : '';
      lines.push(`    - ${e.canonical_id} | "${e.label}" | auth=${e.authority} | cov=${e.coverage} | state=${e.epistemic_state}${flags}${sel}`);
    }
  }
  return lines.join('\n');
}

function normalizeFinite(v, fallback) {
  return (typeof v === 'number' && Number.isFinite(v)) ? v : fallback;
}

function clamp(v, lo, hi) {
  return v < lo ? lo : (v > hi ? hi : v);
}

function round3(v) {
  return Math.round(v * 1000) / 1000;
}








export function rectsOverlap(a, b, pad = 4) {
  return !(
    a.x + a.w + pad <= b.x
    || b.x + b.w + pad <= a.x
    || a.y + a.h + pad <= b.y
    || b.y + b.h + pad <= a.y
  );
}

export function placeNonOverlappingLabel({
  desiredX,
  desiredY,
  w,
  h,
  placedRects,
  bounds,
  pad = 6,
  anchorX = null,
  anchorY = null,
  priority = false,
}) {
  const minX = bounds?.minX ?? 12;
  const maxX = bounds?.maxX ?? 1260;
  const minY = bounds?.minY ?? 48;
  const maxY = bounds?.maxY ?? 740;
  const stepY = h + pad + 4;
  const stepX = Math.min(96, Math.max(36, w * 0.52));

  const offsets = [
    [0, 0],
    [0, -stepY],
    [0, stepY],
    [stepX, -stepY * 0.5],
    [-stepX, -stepY * 0.5],
    [stepX, stepY * 0.5],
    [-stepX, stepY * 0.5],
    [0, -stepY * 2],
    [0, stepY * 2],
    [stepX * 1.4, 0],
    [-stepX * 1.4, 0],
  ];
  if (priority) {
    offsets.push(
      [stepX, -stepY * 1.6],
      [-stepX, -stepY * 1.6],
      [stepX, stepY * 1.6],
      [-stepX, stepY * 1.6],
      [0, -stepY * 3],
      [0, stepY * 3],
    );
  }

  for (let i = 0; i < offsets.length; i++) {
    const [ox, oy] = offsets[i];
    const x = clamp(desiredX + ox, minX, Math.max(minX, maxX - w));
    const y = clamp(desiredY + oy, minY, Math.max(minY, maxY - h));
    if (x < minX || x + w > maxX + 0.5 || y < minY || y + h > maxY + 0.5) continue;
    const cand = { x, y, w, h };
    let hit = false;
    for (let j = 0; j < placedRects.length; j++) {
      if (rectsOverlap(cand, placedRects[j], pad)) {
        hit = true;
        break;
      }
    }
    if (!hit) {
      placedRects.push(cand);
      const disp = Math.hypot(x - desiredX, y - desiredY);
      return {
        ...cand,
        displaced: disp > 2,
        anchorX: anchorX ?? (desiredX + w * 0.5),
        anchorY: anchorY ?? (desiredY + h * 0.5),
      };
    }
  }
  return null;
}

export function solveLabelCollisions(candidates, guardRects = [], bounds = {}, pad = 6) {
  const placed = guardRects.map((r) => ({ x: r.x, y: r.y, w: r.w, h: r.h }));
  const sorted = [...(candidates || [])].sort((a, b) => {
    const pa = Number(a.priorityScore || 0);
    const pb = Number(b.priorityScore || 0);
    if (pb !== pa) return pb - pa;
    return String(a.id || '').localeCompare(String(b.id || ''));
  });
  const results = [];
  for (const c of sorted) {
    const box = placeNonOverlappingLabel({
      desiredX: c.desiredX,
      desiredY: c.desiredY,
      w: c.w,
      h: c.h,
      placedRects: placed,
      bounds,
      pad: c.pad ?? pad,
      anchorX: c.anchorX,
      anchorY: c.anchorY,
      priority: Boolean(c.priority),
    });
    if (box) results.push({ ...c, ...box });
  }
  return results;
}



export const CAPSULE_CAPTION_SCHEMA = 'darkmatter.capsule_caption.v1';

export const EPISTEMIC_TIER_GRAMMAR = Object.freeze({
  planned: { glyph: '○', stroke: 'dotted', label: 'Planned', tone: 'neutral' },
  claimed: { glyph: '◇', stroke: 'dashed', label: 'Claimed (unproven)', tone: 'warn' },
  observed: { glyph: '◎', stroke: 'solid', label: 'Observed', tone: 'cyan' },
  kernel_proven: { glyph: '✓', stroke: 'solid', label: 'Kernel-proven', tone: 'ok' },
  contradicted: { glyph: '⚡', stroke: 'double', label: 'Contradicted', tone: 'err' },
  unobserved: { glyph: '∅', stroke: 'dashed', label: 'Unobserved', tone: 'muted' },
});

const DISALLOWED_CONFIDENT_VERB_RE = /\b(fixed|verified|proven|complete|completed)\b/i;

export function containsDisallowedConfidentVerb(text) {
  return DISALLOWED_CONFIDENT_VERB_RE.test(String(text || ''));
}

function shortCaptionRevision(rev) {
  const s = String(rev || '').trim();
  if (!s) return 'unavailable';
  return s.length > 12 ? s.slice(0, 12) : s;
}

function sceneSourceFreshness(scene) {
  const src = scene?.source || {};
  if (src.mode === 'fixture') return 'fixture';
  switch (src.coverage) {
    case 'missing':
    case 'denied':
      return 'disconnected';
    case 'stale':
      return 'stale';
    case 'partial':
    case 'truncated':
      return 'degraded';
    case 'observed':
      return 'live';
    default:
      return src.mode === 'git_codebase_mesh' ? 'live' : 'degraded';
  }
}

export function resolveEntityEpistemicCaption(scene, entity) {
  if (!entity || !entity.canonical_id) return null;


  const precomputed = Array.isArray(scene?.capsule_captions) ? scene.capsule_captions : [];
  for (const cap of precomputed) {
    if (cap?.schema_version !== CAPSULE_CAPTION_SCHEMA) continue;
    const locs = Array.isArray(cap.evidence_locators) ? cap.evidence_locators : [];
    if (locs.some((l) => l.source_ref === entity.canonical_id || (l.id && l.id === entity.key?.id))) {
      return cap;
    }
  }


  const src = scene?.source || {};
  const freshness = sceneSourceFreshness(scene);
  const headSHA = String(src.observed_head_sha || src.snapshot_id || '').trim();
  const rev = shortCaptionRevision(headSHA);
  const f = entity.fields || {};
  const flags = Array.isArray(entity.epistemic_flags) ? entity.epistemic_flags : [];
  const findings = (Array.isArray(scene?.findings) ? scene.findings : []).filter(
    (fn) => Array.isArray(fn.affected_entities) && fn.affected_entities.includes(entity.canonical_id),
  );
  const edges = (Array.isArray(scene?.edges) ? scene.edges : []).filter(
    (ed) => ed.from_canonical_id === entity.canonical_id || ed.to_canonical_id === entity.canonical_id,
  );

  const contradictions = [];
  const risks = [];
  const unclassified = [];
  const downgrades = [];

  for (const fn of findings) {
    const kind = String(fn.kind || '');
    const title = String(fn.title || kind).replace(DISALLOWED_CONFIDENT_VERB_RE, 'recorded');
    if (['lease_fence_mismatch', 'mismatched_fence', 'revision_mismatch', 'contradictory', 'revoked', 'tenant_scope_denied'].includes(kind)) {
      contradictions.push({
        code: kind,
        severity: 'high',
        summary: title,
        evidence_ids: [entity.canonical_id],
      });
    } else {
      risks.push(title);
    }
  }
  for (const fl of flags) {
    if (['contradictory', 'mismatched_fence', 'revoked', 'lease_fence_mismatch', 'revision_mismatch'].includes(fl)) {
      if (!contradictions.some((c) => c.code === fl)) {
        contradictions.push({
          code: fl,
          severity: 'high',
          summary: `Entity flagged as ${fl}`,
          evidence_ids: [entity.canonical_id],
        });
      }
    } else if (['candidate_sha_mismatch', 'stale', 'expired', 'source_dependency_cycle'].includes(fl)) {
      risks.push(`Flagged: ${fl}`);
    }
  }

  const candBinding = entity.candidate_binding || null;
  const candMatched = Boolean(
    candBinding
    && candBinding.matches_head_sha === true
    && !candBinding.revision_mismatch
    && !candBinding.lease_mismatch,
  );
  const staleOrMismatched = freshness === 'stale'
    || freshness === 'fixture'
    || Boolean(candBinding && candBinding.matches_head_sha === false)
    || flags.includes('candidate_sha_mismatch')
    || flags.includes('stale')
    || String(entity.epistemic_state || '') === 'stale';

  const st = String(entity.epistemic_state || '').toLowerCase();
  const isCodeComponent = entity.key?.kind === 'source_component';
  const govOverlay = f.governance_overlay || null;
  const intentAnchor = entity.task_custody?.intent_anchor || f.intent_anchor || govOverlay?.intent_id || '';
  const pathLoc = entity.provenance?.source_location || f.path || '';

  if (!pathLoc) {
    unclassified.push({
      label: 'unclassified_component_scope',
      summary: 'No source path is recorded on this entity',
      record_ids: [entity.canonical_id],
    });
  }
  if (!intentAnchor) {
    unclassified.push({
      label: 'unclassified_intent_provenance',
      summary: 'No intent anchor is bound to this entity in the observed scene',
      record_ids: [entity.canonical_id],
    });
  }

  if (freshness !== 'live') {
    downgrades.push(`observation freshness is ${freshness} rather than live`);
  }
  if (candBinding && candBinding.matches_head_sha === false) {
    downgrades.push(`candidate rev ${shortCaptionRevision(candBinding.candidate_sha)} differs from observed HEAD ${rev}`);
  }
  if (!candMatched) {
    downgrades.push('no exact current-candidate kernel proof matched observed HEAD');
  }

  let tier = 'observed';
  if (freshness === 'disconnected' || entity.coverage === 'missing' || entity.coverage === 'denied') {
    tier = 'unobserved';
  } else if (contradictions.length > 0 || st === 'failed' || st === 'denied' || st === 'contradictory' || st === 'revoked') {
    tier = 'contradicted';
  } else if (freshness === 'live' && !isCodeComponent && candMatched && st === 'verified' && !staleOrMismatched) {
    tier = 'kernel_proven';
  } else if (st === 'claimed_unverified' || entity.authority === 'assertion' || st === 'done') {
    tier = 'claimed';
  } else if (st === 'open' || st === 'proposed' || st === 'planned') {
    tier = 'planned';
  } else {
    tier = 'observed';
  }

  const admitConfident = tier === 'kernel_proven';
  const meta = EPISTEMIC_TIER_GRAMMAR[tier] || EPISTEMIC_TIER_GRAMMAR.unobserved;

  const what = admitConfident
    ? `Verified state for ${entity.key?.kind || 'record'} ${entity.key?.id || entity.label} at rev ${rev} (${edges.length} recorded links)`
    : (isCodeComponent
      ? `Observed ${f.change_kind || 'unchanged'} source component ${entity.key?.id || entity.label}: ${f.file_count || 0} files, ${edges.length} links`
      : `Recorded ${entity.key?.kind || 'record'} ${entity.key?.id || entity.label} (status: ${String(f.status || st || 'observed').replace(DISALLOWED_CONFIDENT_VERB_RE, 'recorded')}; ${edges.length} links)`);

  const why = intentAnchor
    ? `Linked intent ${intentAnchor}`
    : 'Unclassified causality (no recorded intent anchor in scene)';

  const impact = pathLoc
    ? `scope: ${pathLoc}; ${edges.length} connected edge(s)${entity.in_cycle ? '; participates in graph cycle' : ''}`
    : `Unclassified impact boundary (${edges.length} connected edge(s))`;

  const certaintyText = admitConfident
    ? `${meta.label} at rev ${rev} (live observation; exact candidate match)`
    : `${meta.label} at rev ${rev} (${freshness} observation): ${contradictions[0]?.summary || downgrades[0] || 'unproven observation'}`;

  const remaining = admitConfident
    ? `Zero remaining obligations (proven at current candidate rev ${rev})`
    : (contradictions.length > 0
      ? `Reconcile ${contradictions.length} contradiction(s) and re-run current-candidate proof at rev ${rev}`
      : `Obtain current-candidate kernel proof for rev ${rev}`);

  const dims = {
    what_is_different: what,
    why,
    impact,
    current_certainty: certaintyText,
    remaining_work: remaining,
  };

  const locators = [
    {
      id: entity.key?.id || entity.canonical_id,
      kind: entity.key?.kind || 'record',
      label: entity.label || entity.key?.id || entity.canonical_id,
      source_ref: entity.canonical_id,
      revision: rev,
      applicability: admitConfident ? 'current_candidate' : (staleOrMismatched ? 'stale' : 'observed'),
    },
  ];
  for (const ed of edges.slice(0, 6)) {
    const other = ed.from_canonical_id === entity.canonical_id ? ed.to_canonical_id : ed.from_canonical_id;
    locators.push({
      id: other,
      kind: ed.edge_kind || 'edge',
      label: other,
      source_ref: other,
      revision: rev,
      applicability: ed.basis || 'observed',
    });
  }

  const shortText = `[${meta.label}] ${dims.what_is_different} | Why: ${dims.why} | Remaining: ${dims.remaining_work} (rev ${rev}, ${freshness})`;
  const longLines = [
    'What is different: ' + dims.what_is_different,
    'Why: ' + dims.why,
    'Impact: ' + dims.impact,
    'Current certainty: ' + dims.current_certainty,
    'Remaining work: ' + dims.remaining_work,
  ];
  if (contradictions.length) longLines.push('Contradictions: ' + contradictions.map((c) => c.summary).join('; '));
  if (risks.length) longLines.push('Risks: ' + risks.join('; '));
  if (unclassified.length) longLines.push('Unclassified: ' + unclassified.map((u) => u.summary).join('; '));

  return {
    schema_version: CAPSULE_CAPTION_SCHEMA,
    capsule_id: `capsule:${entity.canonical_id}`,
    short_text: shortText,
    long_text: longLines.join('\n'),
    dimensions: dims,
    certainty: {
      tier,
      label: meta.label,
      confident_verbs_admitted: admitConfident,
      source_revision: rev,
      freshness,
      observed_at: scene?.observed_at || '',
      candidate_matched: candMatched,
      stale_or_mismatched: staleOrMismatched,
      downgrade_reasons: admitConfident ? [] : downgrades,
      provenance_note: `repo=${src.repository_name || ''} rev=${rev} freshness=${freshness}`,
    },
    contradictions,
    risks,
    unclassified_outcomes: unclassified,
    evidence_locators: locators,
  };
}
