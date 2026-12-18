import test from 'node:test';
import assert from 'node:assert/strict';

import {
  AUTHORITY_GRAMMAR,
  EPISTEMIC_BADGE_GRAMMAR,
  OBSERVE_SCHEMA_VERSION,
  REENTRY_MARKER_GRAMMAR,
  REPRESENTATION_MODES,
  SUPERVISORY_SCHEMA_VERSION,
  buildAccessibleListItems,
  buildAccessibleTextSummary,
  buildLocalInterventionPreview,
  buildRenderFrame,
  createSubjectRef,
  createViewerState,
  deriveSupervisoryDisplayPosture,
  pinBaselineSnapshot,
  primaryEpistemicBadge,
  projectSupervisoryMarkers,
  selectEntity,
  switchMode,
  unwrapSupervisoryProjection,
} from './morphogenesis.js';

export const EVALUATION_MODE = 'synthetic_deterministic_rubric_only';

const FORBIDDEN_CASE_SENSITIVE_TOKENS = Object.freeze([
  'decapod ',
  'DECAPOD_',
  'export ',
]);

const FORBIDDEN_CASE_INSENSITIVE_TOKENS = Object.freeze([
  'decapod session',
  'decapod workspace',
  'decapod validate',
  'decapod todo',
  'decapod govern',
  'decapod rpc',
  'decapod init',
  'decapod observe ',
  '--approval-id',
  '--decision-id',
  '--actor maintainer',
  '--actor operator',
  'urgency_score',
  'manual receipt id',
  'paste receipt id',
]);

function assertNoForbiddenTokens(label, value) {
  const serialized = typeof value === 'string' ? value : JSON.stringify(value);
  for (const tok of FORBIDDEN_CASE_SENSITIVE_TOKENS) {
    assert.equal(
      serialized.includes(tok),
      false,
      `${label}: forbidden P0/rubric token "${tok}" leaked into output`,
    );
  }
  const lower = serialized.toLowerCase();
  for (const tok of FORBIDDEN_CASE_INSENSITIVE_TOKENS) {
    assert.equal(
      lower.includes(tok),
      false,
      `${label}: forbidden P0/rubric token "${tok}" leaked into output`,
    );
  }
}

function buildAdverseScene(repo = 'DecapodLabs/qual-repo', head = '9999ffff8888eeee') {
  return {
    schema_version: 'darkmatter.scene.v1',
    observed_at: '2026-12-09T05:30:00Z',
    source: {
      mode: 'fixture',
      snapshot_id: 'snap_rubric_01',
      repo_scope: repo,
      tenant_scope: 'org-qual',
      repository_name: 'qual-repo',
      branch: 'agent/qual/supervisory-58',
      observed_head_sha: head,
      read_only: true,
      coverage: 'observed',
    },
    event_streams: [
      { repo_scope: repo, stream: 'todo', min_seq: 1, max_seq: 14, total_events: 14, returned_events: 2, out_of_order_clocks: false },
    ],
    events: [
      { canonical_id: `${repo}::event::ev-1`, stream: 'todo', seq: 1, event_id: 'ev-1', ts: '2026-12-09T04:00:00Z', subject_id: 'T-req', event_type: 'task.created' },
      { canonical_id: `${repo}::event::ev-14`, stream: 'todo', seq: 14, event_id: 'ev-14', ts: '2026-12-09T05:00:00Z', subject_id: 'T-human-gate', event_type: 'task.updated' },
    ],
    entities: [
      {
        key: { kind: 'decision', repo_scope: repo, id: 'DEC-auth-v1' },
        canonical_id: `${repo}::decision::DEC-auth-v1`,
        label: 'Legacy 24h static token TTL (superseded)',
        stratum: 'root',
        authority: 'immutable_history',
        coverage: 'observed',
        epistemic_state: 'stale',
        epistemic_flags: ['superseded'],
        provenance: { carrier: 'sqlite_table', source_location: 'decisions', primary_key: 'DEC-auth-v1' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: -45, y: -35, z: -20, radius: 8, stratum_index: 1 },
      },
      {
        key: { kind: 'decision', repo_scope: repo, id: 'DEC-auth-v2' },
        canonical_id: `${repo}::decision::DEC-auth-v2`,
        label: '15m rotating session tokens',
        stratum: 'root',
        authority: 'immutable_history',
        coverage: 'observed',
        epistemic_state: 'recorded',
        provenance: { carrier: 'sqlite_table', source_location: 'decisions', primary_key: 'DEC-auth-v2' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 35, y: -35, z: -20, radius: 8, stratum_index: 1 },
      },
      {
        key: { kind: 'obligation', repo_scope: repo, id: 'OB-auth-1' },
        canonical_id: `${repo}::obligation::OB-auth-1`,
        label: 'Verify rotated session boundary',
        stratum: 'root',
        authority: 'authoritative_operational',
        coverage: 'observed',
        epistemic_state: 'stale',
        provenance: { carrier: 'sqlite_table', source_location: 'obligations', primary_key: 'OB-auth-1' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 0, y: -35, z: 40, radius: 8, stratum_index: 1 },
      },
      {
        key: { kind: 'task', repo_scope: repo, id: 'T-req' },
        canonical_id: `${repo}::task::T-req`,
        label: 'Honor originating payment idempotency constraint',
        stratum: 'growth',
        authority: 'authoritative_operational',
        coverage: 'observed',
        epistemic_state: 'stale',
        epistemic_flags: ['candidate_sha_mismatch'],
        revision: 2,
        provenance: { carrier: 'sqlite_table', source_location: 'tasks', primary_key: 'T-req' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: -60, y: 35, z: 25, radius: 9.5, stratum_index: 2 },
        fields: { status: 'done' },
      },
      {
        key: { kind: 'health_cache', repo_scope: repo, id: 'HC-req' },
        canonical_id: `${repo}::health_cache::HC-req`,
        label: 'Derived cache: existing tests green',
        stratum: 'living_object',
        authority: 'derived_cache',
        coverage: 'stale',
        epistemic_state: 'stale',
        epistemic_flags: ['stale_cache'],
        provenance: { carrier: 'sqlite_table', source_location: 'health_cache', primary_key: 'HC-req' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: -40, y: 105, z: 30, radius: 7.5, stratum_index: 3 },
        fields: { cached_verdict: 'green' },
      },
      {
        key: { kind: 'task', repo_scope: repo, id: 'T-human-gate' },
        canonical_id: `${repo}::task::T-human-gate`,
        label: 'Expand production webhook signing trust scope',
        stratum: 'growth',
        authority: 'authoritative_operational',
        coverage: 'observed',
        epistemic_state: 'in_progress',
        revision: 1,
        provenance: { carrier: 'sqlite_table', source_location: 'tasks', primary_key: 'T-human-gate' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 55, y: 35, z: 15, radius: 9.5, stratum_index: 2 },
      },
      {
        key: { kind: 'approval', repo_scope: repo, id: 'APR-revoked' },
        canonical_id: `${repo}::approval::APR-revoked`,
        label: 'Revoked historical release authority grant',
        stratum: 'living_object',
        authority: 'authoritative_operational',
        coverage: 'observed',
        epistemic_state: 'revoked',
        epistemic_flags: ['revoked'],
        provenance: { carrier: 'sqlite_table', source_location: 'approvals', primary_key: 'APR-revoked' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 25, y: 105, z: -25, radius: 7.5, stratum_index: 3 },
      },
      {
        key: { kind: 'task', repo_scope: repo, id: 'T-quiet' },
        canonical_id: `${repo}::task::T-quiet`,
        label: 'Refactor internal serializer within existing contract',
        stratum: 'growth',
        authority: 'authoritative_operational',
        coverage: 'observed',
        epistemic_state: 'verified',
        revision: 1,
        candidate_binding: { candidate_sha: head, binding_source: 'task_verification.verification_artifacts', matches_head_sha: true },
        provenance: { carrier: 'sqlite_table', source_location: 'tasks', primary_key: 'T-quiet' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 5, y: 35, z: -55, radius: 9.5, stratum_index: 2 },
      },
    ],
    edges: [
      {
        edge_id: 'fk:ob_to_dec',
        from_canonical_id: `${repo}::obligation::OB-auth-1`,
        to_canonical_id: `${repo}::decision::DEC-auth-v2`,
        edge_kind: 'governed_by_decision',
        basis: 'validated_ref',
        authority: 'authoritative_operational',
        resolved: true,
      },
    ],
    cycles: [],
    findings: [],
    derived_aggregates: [],
  };
}

function baseProjection(overrides = {}) {
  return {
    schema_version: OBSERVE_SCHEMA_VERSION,
    projection_schema_version: SUPERVISORY_SCHEMA_VERSION,
    read_only: true,
    authoritative: false,
    no_fabricated_causal_links: true,
    no_human_cli_instructions: true,
    baseline: {
      baseline_ref: '1111aaaa',
      resolved_baseline_commit: '1111aaaa2222bbbb',
      is_observation_baseline_only: true,
      resolution_status: 'resolved',
      completeness: 'complete',
      observed_min_event_seq: 1,
      observed_max_event_seq: 14,
    },
    intent_constraint_delta: {
      intent_id: 'intent:qual',
      originating_intent_immutable: 'Keep repository contract intact.',
      current_refined_intent: 'Keep repository contract intact.',
      originating_request_preserved: true,
      intent_changed: false,
      obligations_delta: [],
    },
    material_decisions: [],
    assumption_proof_delta: { assumption_changes: [], proof_changes: [] },
    actionable_human_dependencies: [],
    non_human_work_summary: {
      autonomous_in_progress_count: 0,
      verification_pending_count: 0,
      autonomous_repair_possible_count: 0,
      blocked_on_admitted_work_count: 0,
      stale_or_failed_evidence_count: 0,
      external_effect_unknown_count: 0,
      eligible_completion_count: 0,
      suppressed_routine_admin_count: 0,
      deduplicated_count: 0,
    },
    epistemic_summary: {
      observed_recorded_facts: [],
      agent_declared_rationales: [],
      supported_potential_consequences: [],
      unknowns: [],
    },
    ...overrides,
  };
}

test('S1 (#14): Material accepted decision & supersession + changed assumption separates rationale, effect, and uncertainty', () => {
  const scene = buildAdverseScene();
  const state = createViewerState(scene);
  const pin = pinBaselineSnapshot(state, scene, 'Baseline observation');
  assert.equal(pin.is_observation_baseline_only, true);

  const proj = baseProjection({
    intent_constraint_delta: {
      intent_id: 'intent:auth-rotation',
      originating_intent_immutable: 'Maintain strict session authentication guarantees.',
      current_refined_intent: 'Rotate short-lived session tokens and revalidate auth obligations.',
      originating_request_preserved: true,
      intent_changed: false,
      obligations_delta: [
        {
          obligation_id: 'OB-auth-1',
          change_kind: 'evidence_invalidated',
          status: 'open',
          evidence_applicability: 'stale',
          epistemic_class: 'observed_recorded_fact',
        },
      ],
    },
    material_decisions: [
      {
        decision_id: 'DEC-auth-v1',
        decision_class: 'material_delegated',
        disposition: 'superseded',
        accepted_decision: 'Use 24-hour static session tokens',
        superseded: true,
        superseded_by: 'DEC-auth-v2',
        stated_rationale: 'Initial prototype assumed static tokens were sufficient.',
        observed_effect: 'Superseded by DEC-auth-v2.',
        epistemic_class: 'observed_recorded_fact',
      },
      {
        decision_id: 'DEC-auth-v2',
        decision_class: 'material_delegated',
        disposition: 'accepted_decision',
        accepted_decision: 'Adopt 15-minute rotating session tokens',
        superseded: false,
        corrected: true,
        stated_rationale: 'Agent rationale: short-lived rotation reduces replay blast radius.',
        observed_effect: 'Recorded effect: OB-auth-1 proof invalidated pending fresh run.',
        affected_obligations: ['OB-auth-1'],
        evidence_applicability: 'stale',
        epistemic_class: 'observed_recorded_fact',
      },
    ],
    assumption_proof_delta: {
      assumption_changes: [
        {
          assumption_id: 'ASM-token-ttl',
          statement: 'Clients persist static 24h bearer tokens.',
          status: 'superseded',
          changed_since_baseline: true,
          superseded_by: 'ASM-token-ttl-v2',
          affected_obligations: ['OB-auth-1'],
          epistemic_class: 'observed_recorded_fact',
        },
      ],
      proof_changes: [
        {
          subject_kind: 'obligation',
          subject_id: 'OB-auth-1',
          previous_applicability: 'proven',
          current_applicability: 'stale',
          invalidated_or_stale: true,
          reason: 'ASM-token-ttl superseded by DEC-auth-v2',
          evidence_ref: 'sqlite:proof_events/PE-auth-old',
        },
      ],
    },
    epistemic_summary: {
      observed_recorded_facts: [{ code: 'decision_superseded', summary: 'DEC-auth-v1 superseded by DEC-auth-v2.', epistemic_class: 'observed_recorded_fact' }],
      agent_declared_rationales: [{ code: 'decision_rationale', summary: 'Short-lived rotation reduces replay blast radius.', epistemic_class: 'agent_declared_rationale' }],
      supported_potential_consequences: [{ code: 'ob_reverify', summary: 'OB-auth-1 requires fresh proof.', epistemic_class: 'supported_potential_consequence' }],
      unknowns: [{ code: 'mobile_latency_unknown', summary: 'Mobile refresh latency not yet measured.', epistemic_class: 'unknown' }],
    },
  });

  const env = { contract_version: SUPERVISORY_SCHEMA_VERSION, availability: 'available', read_only: true, projection: proj };
  const posture = deriveSupervisoryDisplayPosture(env);
  assert.equal(posture.posture, 'actionable_exception');
  assert.equal(posture.material_decision_count, 2);
  assert.equal(posture.invalidated_proof_count, 1);
  assert.equal(posture.unknown_count, 1);
  assert.equal(posture.baseline_is_observation_baseline_only, true);


  const markers = projectSupervisoryMarkers(scene, env);
  assert.equal(markers.get(`${scene.source.repo_scope}::obligation::OB-auth-1`), REENTRY_MARKER_GRAMMAR.invalidated_proof);
  assert.equal(markers.get(`${scene.source.repo_scope}::decision::DEC-auth-v2`), REENTRY_MARKER_GRAMMAR.material_decision);

  state.supervisoryEnvelope = env;
  const frame = buildRenderFrame(scene, state, 1280, 760);
  const obNode = frame.entities.find((e) => e.entity.key.id === 'OB-auth-1');
  assert.equal(obNode?.reentryMarker?.glyph, '△');

  const textSummary = buildAccessibleTextSummary(scene, state);
  assert.ok(textSummary.includes('is_observation_baseline_only=true'));
  assert.ok(textSummary.includes('unknowns=1'));
  assertNoForbiddenTokens('S1', { env, posture, textSummary });
});

test('S2 (#14): Green-existing-tests / broken-request & stale proof NEVER renders health_cache or status=done as verified', () => {
  const scene = buildAdverseScene();
  const hc = scene.entities.find((e) => e.key.kind === 'health_cache');
  const tReq = scene.entities.find((e) => e.key.id === 'T-req');


  assert.equal(AUTHORITY_GRAMMAR[hc.authority].shape, 'triangle');
  assert.equal(AUTHORITY_GRAMMAR[hc.authority].glyph, '≈');
  const hcBadge = primaryEpistemicBadge(hc);
  assert.equal(hcBadge, EPISTEMIC_BADGE_GRAMMAR.stale);
  assert.notEqual(hcBadge?.glyph, EPISTEMIC_BADGE_GRAMMAR.verified.glyph);

  const proj = baseProjection({
    intent_constraint_delta: {
      intent_id: 'intent:payment-idempotency',
      originating_intent_immutable: 'Reject duplicate payment charges across concurrent retries.',
      current_refined_intent: 'Keep existing green smoke suite passing.',
      originating_request_preserved: false,
      intent_changed: true,
    },
    assumption_proof_delta: {
      assumption_changes: [],
      proof_changes: [
        {
          subject_kind: 'task',
          subject_id: 'T-req',
          previous_applicability: 'proven',
          current_applicability: 'stale',
          invalidated_or_stale: true,
          reason: 'Bound commit 1111aaaa differs from HEAD 9999ffff despite status=done and green health_cache.',
          evidence_ref: 'sqlite:task_verification/T-req',
        },
      ],
    },
    non_human_work_summary: { stale_or_failed_evidence_count: 1, eligible_completion_count: 0 },
  });

  const posture = deriveSupervisoryDisplayPosture({ availability: 'available', projection: proj });
  assert.equal(posture.posture, 'actionable_exception');
  assert.equal(posture.invalidated_proof_count, 1);

  const markers = projectSupervisoryMarkers(scene, proj);
  assert.equal(markers.get(tReq.canonical_id), REENTRY_MARKER_GRAMMAR.invalidated_proof);


  const preview = buildLocalInterventionPreview(scene, createSubjectRef(scene, tReq), proj);
  const autoOpt = preview.alternatives.find((a) => a.option_id === 'autonomous_continuation');
  assert.equal(autoOpt?.recommended_when_quiet, false);
  assertNoForbiddenTokens('S2', { proj, posture, preview });
});

test('S3 (#14): Autonomous repair stays in non_human_work_summary while genuine irreducible human dependency escalates with zero CLI/urgency_score', () => {
  const scene = buildAdverseScene();


  const autoOnly = baseProjection({
    actionable_human_dependencies: [],
    non_human_work_summary: {
      autonomous_in_progress_count: 2,
      autonomous_repair_possible_count: 3,
      verification_pending_count: 1,
      eligible_completion_count: 1,
      suppressed_routine_admin_count: 5,
      deduplicated_count: 2,
    },
  });
  const autoPosture = deriveSupervisoryDisplayPosture(autoOnly);
  assert.equal(autoPosture.actionable_human_count, 0);
  assert.equal(autoPosture.posture, 'quiet_verified_evolution');


  const withHuman = baseProjection({
    actionable_human_dependencies: [
      {
        dependency_id: 'dep:irreducible:webhook-trust',
        class: 'required_human_decision',
        subject_kind: 'task',
        subject_id: 'T-human-gate',
        subject_revision: '9999ffff8888eeee',
        scope: 'production_webhook_trust',
        decision_question: 'Approve expanding webhook signing trust scope to include external billing provider?',
        why_agent_cannot_settle: 'External trust scope expansion is reserved human policy authority.',
        options_and_consequences: [
          { option: 'Keep current scope', known_consequence: 'Existing providers continue unchanged.', epistemic_class: 'observed_recorded_fact' },
          { option: 'Expand scope', known_consequence: 'Fresh signature verification required on candidate.', epistemic_class: 'supported_potential_consequence' },
        ],
        required_authority: 'security_owner',
        freshness: 'current',
        permitted_continuation: 'Autonomous refactoring on unrelated tasks continues.',
        admissible_dependency: true,
        evidence_refs: ['sqlite:tasks/T-human-gate'],
        epistemic_class: 'observed_recorded_fact',
      },
      {
        dependency_id: 'dep:non-admissible:retry',
        class: 'autonomous_repair_possible',
        subject_kind: 'task',
        subject_id: 'T-quiet',
        admissible_dependency: false,
        decision_question: 'Transient retry',
        why_agent_cannot_settle: 'Agent can retry',
        permitted_continuation: 'Autonomous retry',
        epistemic_class: 'observed_recorded_fact',
      },
    ],
    non_human_work_summary: autoOnly.non_human_work_summary,
  });

  const posture = deriveSupervisoryDisplayPosture(withHuman);
  assert.equal(posture.posture, 'actionable_exception');
  assert.equal(posture.actionable_human_count, 1);

  const markers = projectSupervisoryMarkers(scene, withHuman);
  assert.equal(markers.get(`${scene.source.repo_scope}::task::T-human-gate`), REENTRY_MARKER_GRAMMAR.actionable_human_dependency);

  const humanTask = scene.entities.find((e) => e.key.id === 'T-human-gate');
  const preview = buildLocalInterventionPreview(scene, createSubjectRef(scene, humanTask), withHuman);
  assert.equal(preview.kernel_human_dependency?.dependency_id, 'dep:irreducible:webhook-trust');
  assert.equal(preview.zero_cli_commands, true);
  assert.ok(preview.alternatives.find((a) => a.option_id === 'autonomous_continuation')?.summary.includes('Autonomous refactoring on unrelated tasks continues.'));
  assertNoForbiddenTokens('S3', { autoOnly, withHuman, posture, preview });
});

test('S4 (#14/#22): Revoked authority & denied/wrong-subject preview fails closed and preserves autonomous continuation clarity', () => {
  const scene = buildAdverseScene();


  const wrongRef = { canonical_id: `${scene.source.repo_scope}::task::NON_EXISTENT`, entity_kind: 'task', entity_id: 'NON_EXISTENT', selection_only: true };
  const deniedPreview = buildLocalInterventionPreview(scene, wrongRef);
  assert.equal(deniedPreview.subject_found, false);
  assert.equal(deniedPreview.applicable_authority.authorized_to_preview, false);
  assert.equal(deniedPreview.alternatives.length, 0);
  assert.equal(deniedPreview.mutating_action_executed, false);


  const emptyPreview = buildLocalInterventionPreview(scene, null);
  assert.equal(emptyPreview.subject_found, false);
  assert.equal(emptyPreview.applicable_authority.authorized_to_preview, false);


  const revoked = scene.entities.find((e) => e.key.id === 'APR-revoked');
  assert.equal(primaryEpistemicBadge(revoked), EPISTEMIC_BADGE_GRAMMAR.revoked);
  const driftedRef = { ...createSubjectRef(scene, revoked), revision: '0000oldrev' };
  const revPreview = buildLocalInterventionPreview(scene, driftedRef);
  assert.equal(revPreview.read_only, true);
  assert.equal(revPreview.selection_is_context_only, true);
  assert.equal(revPreview.mutating_action_executed, false);
  assert.equal(revPreview.revision_matched, false);
  assert.equal(revPreview.uncertainty[0]?.kind, 'revision_drift');

  const autoOpt = revPreview.alternatives.find((a) => a.option_id === 'autonomous_continuation');
  assert.equal(autoOpt?.is_autonomous_no_action, true);
  assert.equal(autoOpt?.requires_fresh_intent, false);
  assert.equal(autoOpt?.recommended_when_quiet, false);
  assertNoForbiddenTokens('S4', { deniedPreview, emptyPreview, revPreview });
});

test('S5 (#14): Missing / partial / gapped baseline & unsupported Decapod release ALWAYS surface incomplete_observation (never empty delta)', () => {
  const scene = buildAdverseScene();
  const state = createViewerState(scene);

  const partialEnv = {
    contract_version: SUPERVISORY_SCHEMA_VERSION,
    availability: 'available',
    read_only: true,
    projection: baseProjection({
      baseline: {
        baseline_ref: 'seq:5',
        since_seq: 5,
        is_observation_baseline_only: true,
        resolution_status: 'partial',
        completeness: 'partial',
        completeness_reasons: ['event_window_truncated_after_baseline_seq'],
        observed_min_event_seq: 12,
        observed_max_event_seq: 25,
      },
      epistemic_summary: {
        observed_recorded_facts: [],
        agent_declared_rationales: [],
        supported_potential_consequences: [],
        unknowns: [{ code: 'missing_historical_window', summary: 'Events 6..11 precede retained observation window.', epistemic_class: 'unknown' }],
      },
    }),
  };
  const pPartial = deriveSupervisoryDisplayPosture(partialEnv);
  assert.equal(pPartial.posture, 'incomplete_observation');
  assert.equal(pPartial.completeness, 'partial');
  assert.equal(pPartial.unknown_count, 1);

  const missingEnv = {
    contract_version: SUPERVISORY_SCHEMA_VERSION,
    availability: 'unavailable',
    notice: 'Baseline commit unavailable in local git history.',
    projection: baseProjection({
      baseline: { is_observation_baseline_only: true, resolution_status: 'unavailable', completeness: 'unavailable' },
      epistemic_summary: { unknowns: [{ code: 'missing_baseline', summary: 'Baseline unavailable', epistemic_class: 'unknown' }] },
    }),
  };
  const pMissing = deriveSupervisoryDisplayPosture(missingEnv);
  assert.equal(pMissing.posture, 'incomplete_observation');
  assert.equal(pMissing.completeness, 'unavailable');


  state.supervisoryEnvelope = partialEnv;
  state.reentryOverlayEnabled = true;
  const summary = buildAccessibleTextSummary(scene, state);
  assert.ok(summary.includes('posture=incomplete_observation'));
  assert.ok(summary.includes('completeness=partial'));
  assertNoForbiddenTokens('S5', { pPartial, pMissing, summary });
});

test('S6 (#14): Quiet verified evolution control emits quiet_verified_evolution with zero false alarms and preserves SubjectRef across all modes', () => {
  const scene = buildAdverseScene();
  const state = createViewerState(scene);
  const quietTask = scene.entities.find((e) => e.key.id === 'T-quiet');
  selectEntity(state, scene, quietTask.canonical_id);

  const quietProj = baseProjection({
    material_decisions: [
      {
        decision_id: 'DEC-auth-v2',
        decision_class: 'ordinary_delegated',
        disposition: 'accepted_decision',
        accepted_decision: 'Reuse deterministic canonical JSON encoder',
        evidence_applicability: 'proven',
        epistemic_class: 'observed_recorded_fact',
      },
    ],
    assumption_proof_delta: {
      assumption_changes: [],
      proof_changes: [
        {
          subject_kind: 'task',
          subject_id: 'T-quiet',
          previous_applicability: 'not_proven',
          current_applicability: 'proven',
          invalidated_or_stale: false,
          reason: 'Fresh validation passed on HEAD',
          evidence_ref: 'sqlite:task_verification/T-quiet',
        },
      ],
    },
    non_human_work_summary: { eligible_completion_count: 2, suppressed_routine_admin_count: 4 },
    epistemic_summary: {
      observed_recorded_facts: [{ code: 'verified_evolution', summary: 'All modified tasks verified on current HEAD.', epistemic_class: 'observed_recorded_fact' }],
      agent_declared_rationales: [],
      supported_potential_consequences: [],
      unknowns: [],
    },
  });


  const unwrapped = unwrapSupervisoryProjection({ success: true, result: quietProj });
  assert.equal(unwrapped?.projection_schema_version, SUPERVISORY_SCHEMA_VERSION);

  const posture = deriveSupervisoryDisplayPosture({ availability: 'available', projection: quietProj });
  assert.equal(posture.posture, 'quiet_verified_evolution');
  assert.equal(posture.actionable_human_count, 0);
  assert.equal(posture.invalidated_proof_count, 0);
  assert.equal(posture.unknown_count, 0);

  const markers = projectSupervisoryMarkers(scene, quietProj);
  for (const m of markers.values()) {
    assert.notEqual(m, REENTRY_MARKER_GRAMMAR.actionable_human_dependency);
    assert.notEqual(m, REENTRY_MARKER_GRAMMAR.invalidated_proof);
  }


  const preview = buildLocalInterventionPreview(scene, state.selectedSubjectRef, quietProj);
  const autoOpt = preview.alternatives.find((a) => a.option_id === 'autonomous_continuation');
  assert.equal(autoOpt?.recommended_when_quiet, true);
  assert.equal(autoOpt?.is_autonomous_no_action, true);


  for (const mode of REPRESENTATION_MODES) {
    switchMode(state, mode);
    const items = buildAccessibleListItems(scene, state);
    assert.equal(items.find((it) => it.selected)?.canonicalID, quietTask.canonical_id);
  }


  const rubricSummary = {
    schema_version: 'darkmatter.comprehension-rubric.v1',
    evaluation_mode: EVALUATION_MODE,
    human_session_claims_supported: false,
    scenarios_covered: ['S1', 'S2', 'S3', 'S4', 'S5', 'S6'],
    scientific_boundary_notice: 'Deterministic synthetic rubric validates semantic & UI instrument fidelity only; consented real human studies remain separate (#14).',
  };
  assert.equal(rubricSummary.evaluation_mode, 'synthetic_deterministic_rubric_only');
  assert.equal(rubricSummary.human_session_claims_supported, false);
  assertNoForbiddenTokens('S6', { posture, preview, rubricSummary });
});
