import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  computeTopologyLayout,
  computeGovernanceTopologyLayout,
  filterGovernanceOnlyScene,
} from './topology_layout.js';
import {
  GOVERNANCE_STAGE_GRAMMAR,
  buildAmnionObservationContext,
  buildAstrolabeSpindleGeometry,
  buildDualManifoldComposition,
  buildGimbalRingGeometry,
  buildGovernanceSpacetimeLayout,
  buildGovernanceTaskDetailLayout,
  computeDualManifoldFocalBlast,
} from './webgl2_engine.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

function makeGovernanceScene({ includeExtraCode = false, mutateNonTopo = false } = {}) {
  const repo = 'decapod/dactyl';
  const entities = [
    {
      canonical_id: `${repo}::spec_doc::INTENT.md`,
      key: { kind: 'spec_doc', repo_scope: repo, id: 'INTENT.md' },
      label: 'INTENT.md',
      stratum: 'seed',
      authority: 'authored_input',
      epistemic_state: mutateNonTopo ? 'stale' : 'observed',
      provenance: { carrier: 'git_tracked_markdown', source_location: '.decapod/managed/specs/INTENT.md' },
    },
    {
      canonical_id: `${repo}::decision::dec_1`,
      key: { kind: 'decision', repo_scope: repo, id: 'dec_1' },
      label: 'Adapter isolation decision',
      stratum: 'root',
      authority: 'immutable_history',
      epistemic_state: 'recorded',
    },
    {
      canonical_id: `${repo}::task::todo_1`,
      key: { kind: 'task', repo_scope: repo, id: 'todo_1' },
      label: 'Harden adapter contract',
      stratum: 'growth',
      authority: 'authoritative_operational',
      epistemic_state: mutateNonTopo ? 'verified' : 'open',
      task_custody: { primary_custody: 'agent-1', lease_lifecycle: 'active' },
      candidate_binding: { candidate_sha: 'aaaa1111bbbb2222' },
    },
    {
      canonical_id: `${repo}::task::todo_2`,
      key: { kind: 'task', repo_scope: repo, id: 'todo_2' },
      label: 'Release packaging gate',
      stratum: 'growth',
      authority: 'authoritative_operational',
      epistemic_state: 'blocked',
    },
    {
      canonical_id: `${repo}::authoring_binding::wt_1`,
      key: { kind: 'authoring_binding', repo_scope: repo, id: 'wt_1' },
      label: 'agent/agent-1/todo_1',
      stratum: 'growth',
      authority: 'authoritative_operational',
      epistemic_state: 'active',
      fields: { task_id: 'todo_1', agent_id: 'agent-1', branch: 'agent/agent-1/todo_1' },
    },
    {
      canonical_id: `${repo}::task_verification::todo_1`,
      key: { kind: 'task_verification', repo_scope: repo, id: 'todo_1' },
      label: 'verify:todo_1 (verified)',
      stratum: 'living_object',
      authority: 'artifact_ref',
      epistemic_state: 'verified',
      candidate_binding: { candidate_sha: 'aaaa1111bbbb2222', matches_head_sha: true },
    },
  ];

  const edges = [
    {
      edge_id: 'e1',
      from_canonical_id: `${repo}::spec_doc::INTENT.md`,
      to_canonical_id: `${repo}::decision::dec_1`,
      edge_kind: 'governs',
      basis: 'validated_ref',
    },
    {
      edge_id: 'e2',
      from_canonical_id: `${repo}::decision::dec_1`,
      to_canonical_id: `${repo}::task::todo_1`,
      edge_kind: 'gates',
      basis: 'validated_ref',
    },
    {
      edge_id: 'e3',
      from_canonical_id: `${repo}::task::todo_2`,
      to_canonical_id: `${repo}::task::todo_1`,
      edge_kind: 'depends_on',
      basis: 'explicit_fk',
    },
    {
      edge_id: 'e4',
      from_canonical_id: `${repo}::authoring_binding::wt_1`,
      to_canonical_id: `${repo}::task::todo_1`,
      edge_kind: 'binds_task_custody',
      basis: 'validated_ref',
    },
    {
      edge_id: 'e5',
      from_canonical_id: `${repo}::task_verification::todo_1`,
      to_canonical_id: `${repo}::task::todo_1`,
      edge_kind: 'verifies_task',
      basis: 'explicit_fk',
    },
  ];

  if (includeExtraCode) {
    entities.push(
      {
        canonical_id: `${repo}::source_component::src/adapter`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/adapter' },
        label: 'src/adapter',
        stratum: 'living_object',
        authority: 'artifact_ref',
        epistemic_state: 'observed_git_tree',
        fields: { selected_rev: 'aaaa1111bbbb2222' },
      },
      {
        canonical_id: `${repo}::source_component::src/budget`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/budget' },
        label: 'src/budget',
        stratum: 'living_object',
        authority: 'artifact_ref',
        epistemic_state: 'observed_git_tree',
        fields: { selected_rev: 'aaaa1111bbbb2222' },
      },
    );
    edges.push(
      {
        edge_id: 'e_spec_code',
        from_canonical_id: `${repo}::spec_doc::INTENT.md`,
        to_canonical_id: `${repo}::source_component::src/adapter`,
        edge_kind: 'spec_governs_component',
        basis: 'validated_ref',
        evidence_refs: ['.decapod/managed/specs/INTENT.md'],
      },

      {
        edge_id: 'e_weak_guess',
        from_canonical_id: `${repo}::task::todo_2`,
        to_canonical_id: `${repo}::source_component::src/budget`,
        edge_kind: 'task_touches_component',
        basis: 'inferred_ref',
        evidence_refs: [],
      },
    );
  }

  return {
    schema_version: 'darkmatter.scene.v1',
    source: { mode: 'local_sqlite', repo_scope: repo, observed_head_sha: 'aaaa1111bbbb2222' },
    entities,
    edges,
  };
}

function makeCodebaseScene() {
  const repo = 'decapod/dactyl';
  return {
    schema_version: 'darkmatter.scene.v1',
    source: { mode: 'git_codebase_mesh', repo_scope: repo, observed_head_sha: 'aaaa1111bbbb2222' },
    entities: [
      {
        canonical_id: `${repo}::source_component::src/core`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/core' },
        label: 'src/core',
        stratum: 'growth',
        authority: 'artifact_ref',
        epistemic_state: 'unchanged',
        provenance: { source_location: 'src/core' },
        fields: { file_count: 5, source_bytes: 18000 },
      },
      {
        canonical_id: `${repo}::source_component::src/adapter`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/adapter' },
        label: 'src/adapter',
        stratum: 'growth',
        authority: 'authoritative_operational',
        epistemic_state: 'unchanged',
        provenance: { source_location: 'src/adapter' },
        fields: { file_count: 4, source_bytes: 14000 },
      },
      {
        canonical_id: `${repo}::source_component::src/budget`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/budget' },
        label: 'src/budget',
        stratum: 'growth',
        authority: 'artifact_ref',
        epistemic_state: 'unchanged',
        provenance: { source_location: 'src/budget' },
        fields: { file_count: 3, source_bytes: 9500 },
      },
    ],
    edges: [
      {
        edge_id: 'c1',
        from_canonical_id: `${repo}::source_component::src/adapter`,
        to_canonical_id: `${repo}::source_component::src/core`,
        edge_kind: 'import',
        basis: 'explicit_fk',
      },
      {
        edge_id: 'c2',
        from_canonical_id: `${repo}::source_component::src/budget`,
        to_canonical_id: `${repo}::source_component::src/adapter`,
        edge_kind: 'import',
        basis: 'explicit_fk',
      },
    ],
  };
}

function maxPosDelta(mapA, mapB) {
  let maxD = 0;
  for (const [id, pA] of mapA.entries()) {
    const pB = mapB.get(id);
    assert.ok(pB, `missing coordinate for ${id}`);
    const d = Math.hypot(pA[0] - pB[0], pA[1] - pB[1], pA[2] - pB[2]);
    if (d > maxD) maxD = d;
  }
  return maxD;
}

test('Governance L_sym + SMACOF + psi(v) potential determinism: 0.0 permutation, non-topo, and code-edit drift', () => {
  const baseScene = makeGovernanceScene();
  const baseLayout = computeGovernanceTopologyLayout(baseScene);

  assert.equal(baseLayout.manifoldDomain, 'governance');
  assert.ok(baseLayout.governancePotential instanceof Map);
  assert.ok(baseLayout.diagnostics.governancePotentialSpan > 0, 'directed governance DAG must yield non-zero potential span psi(v)');
  assert.ok(baseLayout.workstreams.length >= 1);


  const shuffledScene = {
    ...baseScene,
    entities: [...baseScene.entities].reverse(),
    edges: [...baseScene.edges].reverse(),
  };
  const shufLayout = computeGovernanceTopologyLayout(shuffledScene);
  assert.equal(maxPosDelta(baseLayout.positions, shufLayout.positions), 0, 'Governance permutation drift must be exact 0.0');


  const nonTopoScene = makeGovernanceScene({ mutateNonTopo: true });
  const nonTopoLayout = computeGovernanceTopologyLayout(nonTopoScene);
  assert.equal(maxPosDelta(baseLayout.positions, nonTopoLayout.positions), 0, 'Governance non-topological drift must be exact 0.0');


  const withCodeScene = makeGovernanceScene({ includeExtraCode: true });
  const filtered = filterGovernanceOnlyScene(withCodeScene);
  assert.equal(filtered.entities.some((e) => e.key?.kind === 'source_component'), false);
  const afterCodeLayout = computeGovernanceTopologyLayout(withCodeScene);
  assert.equal(maxPosDelta(baseLayout.positions, afterCodeLayout.positions), 0, 'Code-only mutations must produce exact 0.0 drift on Governance Manifold');


  for (const geom of [buildAstrolabeSpindleGeometry(8), buildGimbalRingGeometry(1.0, 0.03, 0.58)]) {
    assert.ok(geom.positions.length > 0 && geom.indices.length > 0);
    for (let i = 0; i < geom.normals.length; i += 3) {
      const len = Math.hypot(geom.normals[i], geom.normals[i + 1], geom.normals[i + 2]);
      assert.ok(Math.abs(len - 1.0) < 1e-3, `invalid unit normal length ${len}`);
    }
  }
});

test('Dual-Manifold Spatial Composition preserves 0.0 intrinsic distortion & enforces strict evidence-only filaments', () => {
  const codeScene = makeCodebaseScene();
  const govScene = makeGovernanceScene({ includeExtraCode: true });

  const codeLayout = computeTopologyLayout(codeScene);
  const govLayout = computeGovernanceTopologyLayout(govScene);


  const codeBefore = new Map(Array.from(codeLayout.positions.entries()).map(([k, v]) => [k, [...v]]));
  const govBefore = new Map(Array.from(govLayout.positions.entries()).map(([k, v]) => [k, [...v]]));

  const matchingOverlay = {
    revision_sha: 'aaaa1111bbbb2222',
    bindings: [
      {
        component_id: 'src/adapter',
        revision_sha: 'aaaa1111bbbb2222',
        proof_status: 'verified',
        linked_tasks: ['todo_1'],
        linked_specs: ['.decapod/managed/specs/INTENT.md'],
      },
    ],
  };


  const pureCode = buildDualManifoldComposition(codeLayout, govLayout, { blend: 0.0, overlay: matchingOverlay });
  assert.equal(pureCode.mode, 'codebase_only');
  assert.equal(pureCode.filaments.length, 0);

  const pureGov = buildDualManifoldComposition(codeLayout, govLayout, { blend: 1.0, overlay: matchingOverlay });
  assert.equal(pureGov.mode, 'governance_only');


  const dual = buildDualManifoldComposition(codeLayout, govLayout, {
    blend: 0.55,
    overlay: matchingOverlay,
    governanceScene: govScene,
    codebaseScene: codeScene,
    revisionSha: 'aaaa1111bbbb2222',
    theme: 'dark',
  });
  assert.equal(dual.mode, 'dual_manifold');
  assert.ok(dual.codeYOffset < -1.0, 'Codebase stratum must sit firmly below');
  assert.ok(dual.govYOffset > 1.2, 'Governance brass stratum must float coherently above');
  assert.equal(dual.rejectedMismatch, false);


  assert.ok(dual.filaments.length >= 2, 'Expected verified task + living spec vertical intersection filaments');
  assert.equal(dual.filaments.some((f) => f.componentId === 'src/budget'), false, 'Weak inferred_ref link with zero evidence MUST be rejected');
  assert.ok(dual.filaments.some((f) => f.componentId === 'src/adapter' && f.role === 'verified_head_proof'));
  assert.ok(dual.filaments.some((f) => f.componentId === 'src/adapter' && f.role === 'living_spec'));


  assert.equal(maxPosDelta(codeBefore, codeLayout.positions), 0, 'Dual-Manifold MUST NOT mutate Codebase topology');
  assert.equal(maxPosDelta(govBefore, govLayout.positions), 0, 'Dual-Manifold MUST NOT mutate Governance topology');


  const mismatchedOverlay = {
    revision_sha: 'deadbeef99990000',
    bindings: [
      {
        component_id: 'src/adapter',
        revision_sha: 'deadbeef99990000',
        proof_status: 'verified',
        linked_tasks: ['todo_1'],
      },
    ],
  };
  const dualMismatch = buildDualManifoldComposition(codeLayout, govLayout, {
    blend: 0.55,
    overlay: mismatchedOverlay,
    governanceScene: makeGovernanceScene({ includeExtraCode: false }),
    codebaseScene: codeScene,
    revisionSha: 'aaaa1111bbbb2222',
  });
  assert.equal(dualMismatch.rejectedMismatch, true);
  assert.equal(dualMismatch.filaments.length, 0, 'Revision-mismatched overlay must emit 0 vertical filaments');


  const dualBlast = computeDualManifoldFocalBlast(
    codeLayout.resolvedEdges,
    govLayout.resolvedEdges,
    dual,
    'decapod/dactyl::source_component::src/adapter',
  );
  assert.equal(dualBlast.focusStratum, 'codebase');
  assert.ok(dualBlast.codeUpstream.has('decapod/dactyl::source_component::src/core'));
  assert.ok(dualBlast.codeDownstream1.has('decapod/dactyl::source_component::src/budget'));
  assert.ok(dualBlast.govConnected.has('decapod/dactyl::task::todo_1'), 'Dissect must illuminate governing task across vertical filament');
  assert.ok(dualBlast.activeFilamentIds.size >= 1);
});

test('Governance Spacetime separates Governance Stream Axis from Source Commit Time, discloses missing gaps, and builds 4-level CUST/PROOF detail', () => {
  const traj = {
    schema_version: 'darkmatter.governance_trajectory.v1',
    subject_canonical_id: 'decapod/dactyl::task::todo_1',
    subject_kind: 'task',
    subject_label: 'Harden adapter contract',
    authority: 'authoritative_operational',
    epistemic_state: 'done',
    milestones: [
      { ordinal_index: 0, stream_seq: 10, event_ts: '2026-12-09T10:00:00Z', stage: 'task_created', continuity: 'verified_sequence', summary: 'Created' },
      { ordinal_index: 1, stream_seq: 11, event_ts: '2026-12-09T10:15:00Z', stage: 'claimed_custody', continuity: 'verified_sequence', summary: 'Claimed by agent-1' },
      { ordinal_index: 2, stream_seq: 0, event_ts: '2026-12-09T11:30:00Z', stage: 'proof_stale_or_failed', proof_applicability: 'stale_candidate', continuity: 'missing_event_gap', summary: 'Stale verification detected' },
    ],
    custody_bindings: [
      { binding_canonical_id: 'decapod/dactyl::authoring_binding::wt_1', workspace_id: 'wt_1', agent_id: 'agent-1', role: 'authoring_binding', status: 'active' },
    ],
    blocking_chain: [
      { direction: 'upstream_blocker', canonical_id: 'decapod/dactyl::decision::dec_1', entity_kind: 'decision', label: 'Adapter isolation decision', epistemic_state: 'recorded' },
    ],
    code_intersections: [
      { component_id: 'src/adapter', candidate_sha: 'aaaa1111bbbb2222', relation_kind: 'task_governs_component', applicability: 'stale_candidate' },
    ],
    coverage: {
      total_events_observed: 2,
      stream_name: 'todo',
      truncated: false,
      unavailable_reason: 'Gap observed prior to verification state record.',
    },
  };

  const laySeq = buildGovernanceSpacetimeLayout([0, 0, 0], traj, { scaleMode: 'stream_seq', selectedIndex: 2 });
  assert.equal(laySeq.axisDomain, 'governance_stream');
  assert.equal(laySeq.axisLabel, 'Governance Stream Seq');
  assert.equal(laySeq.milestones.length, 3);
  assert.equal(laySeq.continuousSegments.length, 1, 'Continuous rib only between verified_sequence milestones 0->1');
  assert.equal(laySeq.gapBreaks.length, 1, 'missing_event_gap milestone MUST break continuity rib');
  assert.equal(laySeq.codeAnchors.length, 1);
  assert.equal(laySeq.codeAnchors[0].intersection.component_id, 'src/adapter');

  const layTime = buildGovernanceSpacetimeLayout([0, 0, 0], traj, { scaleMode: 'event_time', selectedIndex: 2 });
  assert.equal(layTime.axisLabel, 'Governance Event Time');


  const govScene = makeGovernanceScene();
  const taskEnt = govScene.entities.find((e) => e.key.id === 'todo_1');
  const detail = buildGovernanceTaskDetailLayout([0, 0, 0], taskEnt, govScene, traj, 0.16);
  assert.ok(detail.custodyItems.length >= 2, 'CUST level unfolds authoring bindings / decisions');
  assert.ok(detail.proofItems.length >= 1, 'PROOF level unfolds verification / checkpoint artifacts');


  const amnGov = buildAmnionObservationContext({
    scale: 'module',
    repository: 'dactyl',
    perspective: 'governance',
    subjectRef: { canonical_id: traj.subject_canonical_id, id: 'todo_1', kind: 'task', label: traj.subject_label },
    governanceTrajectory: traj,
    governanceSpacetimeMilestone: laySeq.milestones[2],
  });
  assert.equal(amnGov.isGovernanceContext, true);
  assert.equal(amnGov.brief.labels.position, 'Authority & Posture');
  assert.equal(amnGov.brief.labels.evolution, 'Lifecycle Trajectory');
  assert.equal(amnGov.brief.labels.governance, 'Code Intersection');
  assert.equal(amnGov.brief.labels.impact, 'Proof Applicability');
  assert.match(amnGov.brief.evolution, /missing_event_gap/);
  assert.match(amnGov.brief.governance, /src\/adapter/);
  assert.match(amnGov.brief.impact, /Not currently head-verified/);
  assert.ok(amnGov.actions.some((a) => a.id === 'trace_blocker_chain'));
  assert.ok(amnGov.actions.some((a) => a.id === 'inspect_governed_code'));
  assert.ok(GOVERNANCE_STAGE_GRAMMAR.proof_verified);
});

test('Zero unsafe HTML APIs, zero U+2014 em-dashes, and zero CLI commands across all frontend files', () => {
  const files = [
    path.join(__dirname, 'topology_layout.js'),
    path.join(__dirname, 'webgl2_engine.js'),
    path.join(__dirname, 'renderer.js'),
    path.join(__dirname, 'morphogenesis.js'),
    path.join(__dirname, 'index.html'),
  ];
  const forbiddenHtml = /\b(innerHTML|outerHTML|insertAdjacentHTML|document\.write)\b/;
  const forbiddenCli = /\bdecapod\s+(todo|workspace|session|validate|govern|rpc\s+--op|init)\b/;

  for (const fp of files) {
    const src = fs.readFileSync(fp, 'utf8');
    assert.equal(src.includes('\u2014'), false, `U+2014 em-dash found in ${path.basename(fp)}`);
    assert.equal(forbiddenHtml.test(src), false, `Unsafe HTML API found in ${path.basename(fp)}`);
    assert.equal(forbiddenCli.test(src), false, `CLI command string found in ${path.basename(fp)}`);
  }
});
