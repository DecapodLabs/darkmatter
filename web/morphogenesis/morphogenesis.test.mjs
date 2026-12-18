import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { performance } from 'node:perf_hooks';

import {
  AUTHORITY_GRAMMAR,
  EDGE_BASIS_GRAMMAR,
  EPISTEMIC_BADGE_GRAMMAR,
  OBSERVE_SCHEMA_VERSION,
  REPRESENTATION_MODES,
  SUPERVISORY_SCHEMA_VERSION,
  buildAccessibleListItems,
  buildAccessibleTextSummary,
  buildDecompositionTree,
  buildLocalInterventionPreview,
  buildRenderFrame,
  computeLOD,
  createSubjectRef,
  createViewerState,
  deriveSupervisoryDisplayPosture,
  evaluateStreamHorizon,
  orbitCamera,
  panCamera,
  pickRecordAt,
  pinBaselineSnapshot,
  projectSupervisoryMarkers,
  selectEntity,
  switchMode,
  unwrapSupervisoryProjection,
  zoomToCursor,
} from './morphogenesis.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

function sampleScene(overrides = {}) {
  const repo = overrides.repoScope || 'DecapodLabs/darkmatter-test';
  const head = overrides.headSHA || 'aaaa1111bbbb2222';
  return {
    schema_version: 'darkmatter.scene.v1',
    observed_at: '2026-12-09T01:00:00Z',
    coordinate_policy: {
      layout_version: 'morphogenesis.coord.v1',
      cross_stream_seq_comparable: false,
      cross_repo_auto_link_forbidden: true,
      wall_clock_authoritative: false,
      new_graph_db_introduced: false,
    },
    source: {
      mode: 'local_sqlite',
      snapshot_id: overrides.snapshotID || 'snap_0001',
      repo_scope: repo,
      repository_name: 'darkmatter-test',
      branch: 'main',
      observed_head_sha: head,
      read_only: true,
      coverage: overrides.coverage || 'observed',
    },
    event_streams: [
      { repo_scope: repo, stream: 'todo', min_seq: 1, max_seq: 2, total_events: 2, returned_events: 2, out_of_order_clocks: true },
      { repo_scope: repo, stream: 'verification', min_seq: 1, max_seq: 2, total_events: 2, returned_events: 2, out_of_order_clocks: false },
    ],
    events: [
      { canonical_id: `${repo}::event::ev-1`, stream: 'todo', seq: 1, event_id: 'ev-1', ts: '2026-12-09T00:10:00Z', subject_id: 'T-1', event_type: 'task.created', clock_skew_warning: false },
      { canonical_id: `${repo}::event::ev-2`, stream: 'todo', seq: 2, event_id: 'ev-2', ts: '2026-12-09T00:05:00Z', subject_id: 'T-1', event_type: 'task.claimed', clock_skew_warning: true },
      { canonical_id: `${repo}::event::ev-v1`, stream: 'verification', seq: 1, event_id: 'ev-v1', ts: '2026-12-09T00:12:00Z', subject_id: 'T-1', event_type: 'verify.start', clock_skew_warning: false },
      { canonical_id: `${repo}::event::ev-v2`, stream: 'verification', seq: 2, event_id: 'ev-v2', ts: '2026-12-09T00:14:00Z', subject_id: 'T-1', event_type: 'verify.done', clock_skew_warning: false },
    ],
    entities: overrides.entities || [
      {
        key: { kind: 'living_spec', repo_scope: repo, id: 'INTENT.md' },
        canonical_id: `${repo}::living_spec::INTENT.md`,
        label: 'INTENT.md',
        stratum: 'seed',
        authority: 'authored_input',
        coverage: 'observed',
        epistemic_state: 'active',
        provenance: { carrier: 'git_tracked_markdown', source_location: '.decapod/managed/specs/INTENT.md', primary_key: 'INTENT.md' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: -50, y: -105, z: 20, radius: 7, stratum_index: 0 },
      },
      {
        key: { kind: 'decision', repo_scope: repo, id: 'DEC-1' },
        canonical_id: `${repo}::decision::DEC-1`,
        label: 'Zero-CDN specimen engine',
        stratum: 'root',
        authority: 'immutable_history',
        coverage: 'observed',
        epistemic_state: 'recorded',
        provenance: { carrier: 'sqlite_table', source_location: 'decisions', primary_key: 'DEC-1' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 35, y: -35, z: -25, radius: 8, stratum_index: 1 },
        fields: { rationale: 'Offline local-first verification requires zero remote scripts.', actor: 'architect' },
      },
      {
        key: { kind: 'task', repo_scope: repo, id: 'T-1' },
        canonical_id: `${repo}::task::T-1`,
        label: 'Implement #58 scene engine',
        stratum: 'growth',
        authority: 'authoritative_operational',
        coverage: 'observed',
        epistemic_state: 'in_progress',
        revision: 1,
        lease_generation: 1,
        task_custody: { primary_custody: 'agent-1', secondary_owners: [], resolved_dependencies: ['T-2'] },
        provenance: { carrier: 'sqlite_table', source_location: 'tasks', primary_key: 'T-1' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 60, y: 35, z: 30, radius: 9.5, stratum_index: 2 },
      },
      {
        key: { kind: 'task', repo_scope: repo, id: 'T-2' },
        canonical_id: `${repo}::task::T-2`,
        label: 'Verify re-entry overlay',
        stratum: 'growth',
        authority: 'authoritative_operational',
        coverage: 'observed',
        epistemic_state: 'open',
        revision: 1,
        lease_generation: 1,
        in_cycle: false,
        provenance: { carrier: 'sqlite_table', source_location: 'tasks', primary_key: 'T-2' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: -65, y: 38, z: -20, radius: 9.5, stratum_index: 2 },
      },
      {
        key: { kind: 'task_verification', repo_scope: repo, id: 'T-1' },
        canonical_id: `${repo}::task_verification::T-1`,
        label: 'verify:T-1 (verified)',
        stratum: 'living_object',
        authority: 'artifact_ref',
        coverage: 'observed',
        epistemic_state: 'verified',
        candidate_binding: { candidate_sha: head, binding_source: 'task_verification.verification_artifacts', matches_head_sha: true },
        provenance: { carrier: 'sqlite_table', source_location: 'task_verification', primary_key: 'T-1' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 15, y: 105, z: 45, radius: 7.5, stratum_index: 3 },
      },
    ],
    edges: overrides.edges || [
      {
        edge_id: 'fk:task_dep:1',
        from_canonical_id: `${repo}::task::T-1`,
        to_canonical_id: `${repo}::task::T-2`,
        from_key: { kind: 'task', repo_scope: repo, id: 'T-1' },
        to_key: { kind: 'task', repo_scope: repo, id: 'T-2' },
        edge_kind: 'depends_on_resolved',
        basis: 'explicit_fk',
        authority: 'authoritative_operational',
        resolved: true,
      },
      {
        edge_id: 'fk:task_verification:T-1',
        from_canonical_id: `${repo}::task_verification::T-1`,
        to_canonical_id: `${repo}::task::T-1`,
        from_key: { kind: 'task_verification', repo_scope: repo, id: 'T-1' },
        to_key: { kind: 'task', repo_scope: repo, id: 'T-1' },
        edge_kind: 'verifies_task',
        basis: 'explicit_fk',
        authority: 'artifact_ref',
        resolved: true,
      },
    ],
    cycles: overrides.cycles || [],
    findings: overrides.findings || [],
    derived_aggregates: [
      {
        aggregate_id: `agg:${repo}:kind:growth/task`,
        repo_scope: repo,
        resolution: 'kind',
        group_key: 'growth/task',
        label: 'Derived kind aggregate [growth/task] (2 records)',
        stratum: 'growth',
        authority: 'derived_cache',
        is_derived_aggregate: true,
        disclaimer: 'Derived spatial aggregate over observed entities; never independent source evidence or proof.',
        member_count: 2,
        member_canonical_ids: [`${repo}::task::T-1`, `${repo}::task::T-2`],
        anomaly_count: 0,
        bounds_min: [-80, 20, -35],
        bounds_max: [75, 55, 45],
        center: [-2.5, 37.5, 5],
      },
    ],
  };
}

test('zero-CDN, strict-CSP safe-DOM, zero U+2014 em-dash, and P0 zero-CLI audit across web/morphogenesis/*', () => {
  const files = ['index.html', 'style.css', 'morphogenesis.js', 'topology_layout.js', 'webgl2_engine.js', 'renderer.js'];
  for (const name of files) {
    const src = fs.readFileSync(path.join(__dirname, name), 'utf8');
    assert.equal(/https?:\/\//i.test(src), false, `Remote URL found in ${name}`);
    assert.equal(/cdn\./i.test(src), false, `CDN reference found in ${name}`);
    assert.equal(src.includes('\u2014'), false, `U+2014 em-dash found in ${name}`);
    if (name.endsWith('.js')) {
      assert.equal(/\binnerHTML\b|\bouterHTML\b|\beval\s*\(|document\.write\b/.test(src), false, `Unsafe DOM/eval API found in ${name}`);
    }
    for (const forbidden of ['decapod ', 'DECAPOD_', '--approval-id', '--decision-id', 'urgency_score']) {
      assert.equal(src.includes(forbidden), false, `P0 violation: forbidden token ${forbidden} found in ${name}`);
    }
  }
});

test('100% deterministic finite coordinates across all 4 representation modes and continuous semantic zoom', () => {
  const scene = sampleScene();
  for (const mode of REPRESENTATION_MODES) {
    const stA = createViewerState(scene);
    const stB = createViewerState(scene);
    selectEntity(stA, scene, scene.entities[2].canonical_id);
    selectEntity(stB, scene, scene.entities[2].canonical_id);
    switchMode(stA, mode);
    switchMode(stB, mode);
    stA.explode = 0.4;
    stB.explode = 0.4;

    const frameA = buildRenderFrame(scene, stA, 1280, 760);
    const frameB = buildRenderFrame(scene, stB, 1280, 760);

    assert.equal(frameA.entities.length, scene.entities.length);
    for (let i = 0; i < frameA.entities.length; i++) {
      const a = frameA.entities[i];
      const b = frameB.entities[i];
      assert.equal(a.canonicalID, b.canonicalID);
      assert.equal(a.sx, b.sx);
      assert.equal(a.sy, b.sy);
      assert.equal(a.depth, b.depth);
      assert.ok(Number.isFinite(a.sx) && Number.isFinite(a.sy) && Number.isFinite(a.depth));
    }
    if (mode === 'decompose') {
      assert.ok(frameA.decompositionFacets.length >= 2, 'Expected recursive decomposition facets around selected task');
    }
  }

  assert.equal(computeLOD(0.55), 'macro');
  assert.equal(computeLOD(1.0), 'meso');
  assert.equal(computeLOD(2.1), 'micro');
});

test('universal typed SubjectRef selection preserved across all 5 modes, temporal scrub, and accessible structured list parity', () => {
  const scene = sampleScene();
  const state = createViewerState(scene);
  const target = scene.entities[2];
  selectEntity(state, scene, target.canonical_id);

  assert.equal(state.selectedSubjectRef.canonical_id, target.canonical_id);
  assert.equal(state.selectedSubjectRef.entity_kind, 'task');
  assert.equal(state.selectedSubjectRef.entity_id, 'T-1');
  assert.equal(state.selectedSubjectRef.selection_only, true);

  state.isolatedCanonicalID = target.canonical_id;
  state.streamSelection = 'todo';
  state.streamSeqCursor = 2;
  state.streamScrubActive = true;
  orbitCamera(state, 0.2, -0.1);
  panCamera(state, 30, -12);
  zoomToCursor(state, 1.8, 600, 350, 1280, 760);

  const snapRef = structuredClone(state.selectedSubjectRef);
  for (const mode of ['voxel', 'decompose', 'schematic', 'mesh']) {
    switchMode(state, mode);
    assert.deepEqual(state.selectedSubjectRef, snapRef);
    assert.equal(state.selectedCanonicalID, target.canonical_id);
    assert.equal(state.streamSelection, 'todo');
    assert.equal(state.streamSeqCursor, 2);
  }


  const listItems = buildAccessibleListItems(scene, state);
  assert.equal(listItems.length, scene.entities.length);
  const selectedListItem = listItems.find((it) => it.selected);
  assert.ok(selectedListItem);
  assert.equal(selectedListItem.canonicalID, target.canonical_id);
  assert.equal(selectedListItem.subjectRef.selection_only, true);

  const summary = buildAccessibleTextSummary(scene, state);
  assert.ok(summary.includes('*SELECTED*'));
  assert.ok(summary.includes('Selected SubjectRef (context-only)'));


  const hTodo = evaluateStreamHorizon(scene, 'todo', 2);
  const hVer = evaluateStreamHorizon(scene, 'verification', 2);
  assert.equal(hTodo.crossStreamComparable, false);
  assert.equal(hTodo.wallClockAuthoritative, false);
  assert.equal(hTodo.activeEvent.clock_skew_warning, true);
  assert.notEqual(hTodo.activeEvent.event_id, hVer.activeEvent.event_id);


  const tree = buildDecompositionTree(scene, target.canonical_id);
  assert.equal(tree.rootCanonicalID, target.canonical_id);
  assert.equal(tree.rootSubjectRef.selection_only, true);
  assert.ok(tree.neighbors.length >= 2);
});

test('canonical decapod.observe-supervisory.v1 overlay: observation-only baseline pin, quiet-vs-exception posture, unsupported-release degradation, zero urgency scores', () => {
  const scene = sampleScene({ snapshotID: 'snap_base', headSHA: 'aaaa1111' });
  const state = createViewerState(scene);


  const pin = pinBaselineSnapshot(state, scene);
  assert.equal(pin.is_observation_baseline_only, true);


  const quietEnv = {
    contract_version: SUPERVISORY_SCHEMA_VERSION,
    availability: 'available',
    read_only: true,
    projection: {
      schema_version: OBSERVE_SCHEMA_VERSION,
      projection_schema_version: SUPERVISORY_SCHEMA_VERSION,
      read_only: true,
      authoritative: false,
      baseline: {
        baseline_ref: 'HEAD~1',
        is_observation_baseline_only: true,
        resolution_status: 'resolved',
        completeness: 'complete',
      },
      intent_constraint_delta: {
        originating_request_preserved: true,
        intent_changed: false,
        obligations_delta: [],
      },
      material_decisions: [
        {
          decision_id: 'DEC-1',
          decision_class: 'material_delegated',
          disposition: 'accepted_decision',
          accepted_decision: 'Zero-CDN specimen engine',
          epistemic_class: 'observed_recorded_fact',
        },
      ],
      assumption_proof_delta: { assumption_changes: [], proof_changes: [] },
      actionable_human_dependencies: [],
      non_human_work_summary: {
        autonomous_in_progress_count: 1,
        eligible_completion_count: 1,
        suppressed_routine_admin_count: 3,
      },
      epistemic_summary: {
        observed_recorded_facts: [{ code: 'f1', summary: 'All proofs passed', epistemic_class: 'observed_recorded_fact' }],
        agent_declared_rationales: [],
        supported_potential_consequences: [],
        unknowns: [],
      },
    },
  };
  const quietPosture = deriveSupervisoryDisplayPosture(quietEnv);
  assert.equal(quietPosture.baseline_is_observation_baseline_only, true);
  assert.equal(quietPosture.completeness, 'complete');
  assert.equal(quietPosture.posture, 'quiet_verified_evolution');
  assert.equal(quietPosture.actionable_human_count, 0);


  const rpcEnvelope = { success: true, result: quietEnv.projection };
  assert.equal(unwrapSupervisoryProjection(rpcEnvelope)?.projection_schema_version, SUPERVISORY_SCHEMA_VERSION);
  assert.equal(deriveSupervisoryDisplayPosture(rpcEnvelope).posture, 'quiet_verified_evolution');
  assert.equal(unwrapSupervisoryProjection({ schema_version: OBSERVE_SCHEMA_VERSION, projection_schema_version: 'decapod.observe-other.v1' }), null);


  const excEnv = structuredClone(quietEnv);
  excEnv.projection.actionable_human_dependencies.push({
    dependency_id: 'dep:kernel:1',
    class: 'required_human_decision',
    subject_kind: 'task',
    subject_id: 'T-1',
    subject_revision: 'aaaa1111',
    scope: 'release_boundary',
    decision_question: 'Approve boundary change?',
    why_agent_cannot_settle: 'Requires reserved human authority.',
    options_and_consequences: [
      { option: 'Hold', known_consequence: 'Keeps existing scope.', epistemic_class: 'observed_recorded_fact' },
    ],
    required_authority: 'maintainer',
    freshness: 'current',
    permitted_continuation: 'Autonomous verification on other tasks may continue.',
    admissible_dependency: true,
    epistemic_class: 'observed_recorded_fact',
  });
  excEnv.projection.assumption_proof_delta.proof_changes.push({
    subject_kind: 'task',
    subject_id: 'T-1',
    current_applicability: 'stale',
    invalidated_or_stale: true,
    reason: 'Bound commit differs from HEAD',
    evidence_ref: 'sqlite:task_verification/T-1',
  });

  const excPosture = deriveSupervisoryDisplayPosture(excEnv);
  assert.equal(excPosture.posture, 'actionable_exception');
  assert.equal(excPosture.actionable_human_count, 1);
  assert.equal(excPosture.invalidated_proof_count, 1);
  assert.equal(JSON.stringify(excPosture).toLowerCase().includes('urgency_score'), false);


  const markerMap = projectSupervisoryMarkers(scene, excEnv);
  assert.equal(markerMap.get(`${scene.source.repo_scope}::task::T-1`)?.glyph, '!');

  state.supervisoryEnvelope = excEnv;
  state.reentryOverlayEnabled = true;
  const frame = buildRenderFrame(scene, state, 1280, 760);
  const markedTask = frame.entities.find((e) => e.entity.key.id === 'T-1' && e.entity.key.kind === 'task');
  assert.ok(markedTask?.reentryMarker, 'Expected kernel supervisory marker on task T-1');
  assert.equal(markedTask.reentryMarker.glyph, '!');


  const unsupPosture = deriveSupervisoryDisplayPosture({
    contract_version: SUPERVISORY_SCHEMA_VERSION,
    availability: 'unsupported_decapod_release',
    notice: 'Installed Decapod lacks observe.supervisory',
    projection: {
      schema_version: OBSERVE_SCHEMA_VERSION,
      projection_schema_version: SUPERVISORY_SCHEMA_VERSION,
      baseline: { is_observation_baseline_only: true, completeness: 'unavailable', resolution_status: 'unavailable' },
      epistemic_summary: { unknowns: [{ code: 'unsupported_decapod_release', summary: 'Upgrade Decapod' }] },
    },
  });
  assert.equal(unsupPosture.posture, 'incomplete_observation');
  assert.equal(unsupPosture.availability, 'unsupported_decapod_release');

  const partialEnv = structuredClone(quietEnv);
  partialEnv.projection.baseline.completeness = 'partial';
  assert.equal(deriveSupervisoryDisplayPosture(partialEnv).posture, 'incomplete_observation');
});

test('contextual intervention preview (#22): context-only, kernel ActionableHumanDependency binding, autonomous continuation present, zero CLI leakage', () => {
  const scene = sampleScene();
  const ref = createSubjectRef(scene, scene.entities[2]);
  const kernelSup = {
    schema_version: OBSERVE_SCHEMA_VERSION,
    projection_schema_version: SUPERVISORY_SCHEMA_VERSION,
    actionable_human_dependencies: [
      {
        dependency_id: 'dep:kernel:t1',
        class: 'required_human_decision',
        subject_kind: 'task',
        subject_id: 'T-1',
        decision_question: 'Approve scope?',
        why_agent_cannot_settle: 'Reserved human authority.',
        options_and_consequences: [{ option: 'Keep', known_consequence: 'No change', epistemic_class: 'observed_recorded_fact' }],
        permitted_continuation: 'Autonomous verification continues.',
        admissible_dependency: true,
        evidence_refs: ['sqlite:tasks/T-1'],
      },
    ],
  };
  const preview = buildLocalInterventionPreview(scene, ref, kernelSup);

  assert.equal(preview.read_only, true);
  assert.equal(preview.selection_is_context_only, true);
  assert.equal(preview.mutating_action_executed, false);
  assert.equal(preview.zero_cli_commands, true);
  assert.equal(preview.subject_found, true);
  assert.equal(preview.applicable_authority.fresh_intent_required, true);
  assert.equal(preview.kernel_human_dependency?.dependency_id, 'dep:kernel:t1');

  const autonomous = preview.alternatives.find((a) => a.option_id === 'autonomous_continuation');
  assert.ok(autonomous && autonomous.is_autonomous_no_action === true && autonomous.requires_fresh_intent === false);
  assert.ok(autonomous.summary.includes('Autonomous verification continues.'));

  const raw = JSON.stringify(preview);
  for (const forbidden of ['decapod ', 'DECAPOD_', '--approval-id', '--decision-id', 'urgency_score']) {
    assert.equal(raw.includes(forbidden), false, `Forbidden token ${forbidden} leaked into preview`);
  }


  const state = createViewerState(scene);
  const frame = buildRenderFrame(scene, state, 1280, 760);
  const hit = pickRecordAt(frame, frame.entities[0].sx, frame.entities[0].sy, 2);
  assert.ok(hit && hit.kind === 'entity' && hit.subjectRef.selection_only === true);

  const t0 = performance.now();
  for (let i = 0; i < 120; i++) {
    switchMode(state, REPRESENTATION_MODES[i % REPRESENTATION_MODES.length]);
    orbitCamera(state, 0.02, 0.005);
    buildRenderFrame(scene, state, 1280, 760);
  }
  const meanMs = (performance.now() - t0) / 120;
  assert.ok(meanMs < 5.0, `Frame budget exceeded: ${meanMs.toFixed(3)}ms`);
  assert.ok(Object.keys(AUTHORITY_GRAMMAR).length >= 8);
  assert.ok(Object.keys(EPISTEMIC_BADGE_GRAMMAR).length >= 10);
  assert.ok(Object.keys(EDGE_BASIS_GRAMMAR).length >= 6);
});
