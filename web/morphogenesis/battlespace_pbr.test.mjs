import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  computeTopologyLayout,
  computeGovernanceTopologyLayout,
} from './topology_layout.js';
import {
  PBR_MATERIALS,
  QUALITY_PRESETS,
  buildAmnionAuthorityChain,
  buildPropagationContourWaves,
  buildScopedGovernedIntent,
  buildSteppedPlinthGeometry,
  buildSurveyDomeGeometry,
  buildTopologicalTerrainMesh,
  buildUnifiedOperationalBattlespace,
  computeFocalBlastRadius,
  sampleTerrainElevation,
} from './webgl2_engine.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

function makeCodeScene({ mutateNonTopo = false, boostBudgetBytes = false } = {}) {
  const repo = 'decapod/dactyl';
  return {
    schema_version: 'darkmatter.scene.v1',
    source: { mode: 'git_codebase_mesh', repo_scope: repo, observed_head_sha: '957b6546aabbccdd' },
    entities: [
      {
        canonical_id: `${repo}::source_component::src/core`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/core' },
        label: 'src/core',
        stratum: 'growth',
        authority: 'artifact_ref',
        epistemic_state: mutateNonTopo ? 'modified' : 'unchanged',
        provenance: { source_location: 'src/core' },
        fields: { file_count: 8, source_bytes: 42000 },
      },
      {
        canonical_id: `${repo}::source_component::src/adapter`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/adapter' },
        label: 'src/adapter',
        stratum: 'growth',
        authority: 'authoritative_operational',
        epistemic_state: mutateNonTopo ? 'verified' : 'unchanged',
        provenance: { source_location: 'src/adapter' },
        fields: { file_count: 5, source_bytes: 18000 },
      },
      {
        canonical_id: `${repo}::source_component::src/budget`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/budget' },
        label: 'src/budget',
        stratum: 'growth',
        authority: 'artifact_ref',
        epistemic_state: 'unchanged',
        provenance: { source_location: 'src/budget' },
        fields: { file_count: 3, source_bytes: boostBudgetBytes ? 240000 : 4000 },
      },
      {
        canonical_id: `${repo}::source_component::src/cli`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/cli' },
        label: 'src/cli',
        stratum: 'living_object',
        authority: 'artifact_ref',
        epistemic_state: 'unchanged',
        provenance: { source_location: 'src/cli' },
        fields: { file_count: 2, source_bytes: 3200 },
      },
    ],
    edges: [
      { edge_id: 'c1', from_canonical_id: `${repo}::source_component::src/adapter`, to_canonical_id: `${repo}::source_component::src/core`, edge_kind: 'import', basis: 'explicit_fk' },
      { edge_id: 'c2', from_canonical_id: `${repo}::source_component::src/budget`, to_canonical_id: `${repo}::source_component::src/adapter`, edge_kind: 'import', basis: 'explicit_fk' },
      { edge_id: 'c3', from_canonical_id: `${repo}::source_component::src/cli`, to_canonical_id: `${repo}::source_component::src/budget`, edge_kind: 'import', basis: 'explicit_fk' },
    ],
  };
}

function makeGovScene() {
  const repo = 'decapod/dactyl';
  return {
    schema_version: 'darkmatter.scene.v1',
    source: { mode: 'local_sqlite', repo_scope: repo, observed_head_sha: '957b6546aabbccdd' },
    entities: [
      {
        canonical_id: `${repo}::spec_doc::ARCHITECTURE.md`,
        key: { kind: 'spec_doc', repo_scope: repo, id: 'ARCHITECTURE.md' },
        label: 'ARCHITECTURE.md',
        stratum: 'seed',
        authority: 'authored_input',
        epistemic_state: 'observed',
        provenance: { source_location: '.decapod/managed/specs/ARCHITECTURE.md' },
      },
      {
        canonical_id: `${repo}::task::todo_verified`,
        key: { kind: 'task', repo_scope: repo, id: 'todo_verified' },
        label: 'Verify adapter bounds',
        stratum: 'growth',
        authority: 'authoritative_operational',
        epistemic_state: 'verified',
        task_custody: { primary_custody: 'agent-1', lease_lifecycle: 'active' },
        candidate_binding: { candidate_sha: '957b6546aabbccdd' },
      },
      {
        canonical_id: `${repo}::task::todo_claimed`,
        key: { kind: 'task', repo_scope: repo, id: 'todo_claimed' },
        label: 'Refactor budget tracker',
        stratum: 'growth',
        authority: 'authoritative_operational',
        epistemic_state: 'open',
        task_custody: { primary_custody: 'agent-2', lease_lifecycle: 'active' },
      },
      {
        canonical_id: `${repo}::task::todo_blocked`,
        key: { kind: 'task', repo_scope: repo, id: 'todo_blocked' },
        label: 'CLI policy gate',
        stratum: 'growth',
        authority: 'authoritative_operational',
        epistemic_state: 'blocked',
      },
      {
        canonical_id: `${repo}::task::todo_backlog_unanchored`,
        key: { kind: 'task', repo_scope: repo, id: 'todo_backlog_unanchored' },
        label: 'Unanchored backlog milestone',
        stratum: 'growth',
        authority: 'authoritative_operational',
        epistemic_state: 'open',
      },
      {
        canonical_id: `${repo}::decision::dec_repo_wide`,
        key: { kind: 'decision', repo_scope: repo, id: 'dec_repo_wide' },
        label: 'Repo-wide telemetry policy',
        stratum: 'root',
        authority: 'immutable_history',
        epistemic_state: 'recorded',
      },
      {
        canonical_id: `${repo}::source_component::src/cli`,
        key: { kind: 'source_component', repo_scope: repo, id: 'src/cli' },
        label: 'src/cli',
        stratum: 'living_object',
        authority: 'artifact_ref',
        epistemic_state: 'observed_git_tree',
        fields: { selected_rev: '957b6546aabbccdd' },
      },
    ],
    edges: [
      { edge_id: 'g1', from_canonical_id: `${repo}::task::todo_blocked`, to_canonical_id: `${repo}::task::todo_verified`, edge_kind: 'blocked_by', basis: 'explicit_fk' },
      { edge_id: 'g2', from_canonical_id: `${repo}::spec_doc::ARCHITECTURE.md`, to_canonical_id: `${repo}::task::todo_verified`, edge_kind: 'governs', basis: 'validated_ref' },

      { edge_id: 'g_weak', from_canonical_id: `${repo}::task::todo_backlog_unanchored`, to_canonical_id: `${repo}::source_component::src/cli`, edge_kind: 'task_touches_component', basis: 'inferred_ref', evidence_refs: [] },
    ],
  };
}

test('buildTopologicalTerrainMesh: 72x72 grid bounds, unit normals, monotonic KDE elevation, adaptive presets, and 0.0 non-topo drift', () => {

  assert.equal(QUALITY_PRESETS.high.shadowSize, 2048);
  assert.equal(QUALITY_PRESETS.high.terrainRes, 72);
  assert.equal(QUALITY_PRESETS.balanced.shadowSize, 1024);
  assert.equal(QUALITY_PRESETS.balanced.terrainRes, 56);
  assert.equal(QUALITY_PRESETS.low.shadowSize, 0);
  assert.equal(QUALITY_PRESETS.low.terrainRes, 40);
  assert.equal(PBR_MATERIALS.basalt_monolith.metallic, 0.08);
  assert.equal(PBR_MATERIALS.basalt_monolith.roughness, 0.74);
  assert.equal(PBR_MATERIALS.titanium_crown.metallic, 0.84);
  assert.equal(PBR_MATERIALS.machined_brass.metallic, 0.90);

  const sceneA = makeCodeScene();
  const layA = computeTopologyLayout(sceneA);
  const terrHigh = buildTopologicalTerrainMesh(layA.nodes, { gridRes: 72, coverageIncomplete: true });

  assert.equal(terrHigh.gridRes, 72);
  assert.equal(terrHigh.vertexCount, 72 * 72);
  assert.equal(terrHigh.positions.length, 72 * 72 * 3);
  assert.equal(terrHigh.normals.length, 72 * 72 * 3);
  assert.equal(terrHigh.coverageIncomplete, true);
  assert.ok(terrHigh.triangleCount > 5000, 'Expected dense circular grid triangulation');


  for (let i = 0; i < terrHigh.positions.length; i++) {
    assert.ok(Number.isFinite(terrHigh.positions[i]), `non-finite position at ${i}`);
  }
  for (let i = 0; i < terrHigh.normals.length; i += 3) {
    const nx = terrHigh.normals[i], ny = terrHigh.normals[i + 1], nz = terrHigh.normals[i + 2];
    const len = Math.hypot(nx, ny, nz);
    assert.ok(Math.abs(len - 1.0) < 1e-3, `invalid terrain unit normal length ${len}`);
    assert.ok(ny > 0.1, 'terrain normal must point upward');
  }


  const sceneNonTopo = makeCodeScene({ mutateNonTopo: true });
  const layNonTopo = computeTopologyLayout(sceneNonTopo);
  const terrNonTopo = buildTopologicalTerrainMesh(layNonTopo.nodes, { gridRes: 72, coverageIncomplete: true });
  let maxVertDelta = 0;
  for (let i = 0; i < terrHigh.positions.length; i++) {
    const d = Math.abs(terrHigh.positions[i] - terrNonTopo.positions[i]);
    if (d > maxVertDelta) maxVertDelta = d;
  }
  assert.equal(maxVertDelta, 0, 'Terrain elevation must have exact 0.0 drift from non-topological state changes');


  const sceneBoost = makeCodeScene({ boostBudgetBytes: true });
  const layBoost = computeTopologyLayout(sceneBoost);
  const budgetNode = layA.nodes.find((n) => n.entity.key.id === 'src/budget');
  const terrBoost = buildTopologicalTerrainMesh(layBoost.nodes, { gridRes: 72 });
  const hBefore = sampleTerrainElevation(terrHigh, budgetNode.pos[0], budgetNode.pos[2]);
  const hAfter = sampleTerrainElevation(terrBoost, budgetNode.pos[0], budgetNode.pos[2]);
  assert.ok(hAfter > hBefore, `Boosting source_bytes must raise terrain peak (${hAfter} > ${hBefore})`);


  for (const geom of [buildSteppedPlinthGeometry(8), buildSurveyDomeGeometry(10, 24, 0.42)]) {
    assert.ok(geom.positions.length > 0 && geom.indices.length > 0);
    for (let i = 0; i < geom.normals.length; i += 3) {
      const len = Math.hypot(geom.normals[i], geom.normals[i + 1], geom.normals[i + 2]);
      assert.ok(Math.abs(len - 1.0) < 1e-3, `invalid unit normal length ${len}`);
    }
  }
});

test('buildUnifiedOperationalBattlespace: co-located geometry (zero stacked planes), strict canonical bindings, 4-state proof grammar, and outer staging apron', () => {
  const codeScene = makeCodeScene();
  const govScene = makeGovScene();
  const codeLay = computeTopologyLayout(codeScene);
  const govLay = computeGovernanceTopologyLayout(govScene);
  const terrain = buildTopologicalTerrainMesh(codeLay.nodes, { gridRes: 56 });

  const codeBefore = new Map(Array.from(codeLay.positions.entries()).map(([k, v]) => [k, [...v]]));
  const govBefore = new Map(Array.from(govLay.positions.entries()).map(([k, v]) => [k, [...v]]));

  const overlay = {
    revision_sha: '957b6546aabbccdd',
    bindings: [
      {
        component_id: 'src/adapter',
        revision_sha: '957b6546aabbccdd',
        proof_status: 'verified',
        linked_tasks: ['todo_verified'],
        linked_specs: ['.decapod/managed/specs/ARCHITECTURE.md'],
      },
      {
        component_id: 'src/budget',
        revision_sha: '957b6546aabbccdd',
        proof_status: 'unverified',
        linked_tasks: ['todo_claimed'],
        linked_specs: ['.decapod/managed/specs/ARCHITECTURE.md'],
      },
      {
        component_id: 'src/cli',
        revision_sha: '957b6546aabbccdd',
        proof_status: 'blocked',
        linked_tasks: ['todo_blocked'],
        linked_specs: [],
      },
    ],
  };


  assert.equal(buildUnifiedOperationalBattlespace(codeLay, govLay, { blend: 0.0, overlay }).mode, 'codebase_only');
  assert.equal(buildUnifiedOperationalBattlespace(codeLay, govLay, { blend: 1.0, overlay }).mode, 'governance_only');

  const unified = buildUnifiedOperationalBattlespace(codeLay, govLay, {
    blend: 0.55,
    overlay,
    governanceScene: govScene,
    codebaseScene: codeScene,
    revisionSha: '957b6546aabbccdd',
    terrainMesh: terrain,
  });


  assert.equal(unified.mode, 'unified_battlespace');
  assert.equal(unified.stackedPlanes, false);
  assert.equal(unified.codeYOffset, 0);
  assert.equal(unified.govYOffset, 0);
  assert.equal(unified.rejectedMismatch, false);


  assert.equal(unified.surveyPerimeters.length, 1);
  assert.deepEqual(unified.surveyPerimeters[0].componentIds.sort(), ['src/adapter', 'src/budget']);
  assert.equal(unified.commandRings.length, 3);
  assert.ok(unified.blockerStruts.length >= 1, 'Expected archival-vermilion blocker tension strut');


  const adapterState = unified.compoundOperationalStates.get('decapod/dactyl::source_component::src/adapter');
  const budgetState = unified.compoundOperationalStates.get('decapod/dactyl::source_component::src/budget');
  const cliState = unified.compoundOperationalStates.get('decapod/dactyl::source_component::src/cli');
  assert.equal(adapterState.proofState, 'verified');
  assert.equal(adapterState.intendedScope, true);
  assert.equal(budgetState.proofState, 'claimed_only', 'Claimed-only task MUST NOT promote to false verified green');
  assert.equal(cliState.proofState, 'blocked');


  const unanchoredNode = unified.stagingApron.find((n) => n.entity?.key?.id === 'todo_backlog_unanchored');
  assert.ok(unanchoredNode, 'Unanchored backlog task must reside on the calibrated outer Command Staging Apron');
  const rApron = Math.hypot(unanchoredNode.pos[0], unanchoredNode.pos[2]);
  assert.ok(rApron >= terrain.radius * 0.80, `Staging apron node must circle outer perimeter (${rApron} >= ${terrain.radius * 0.80})`);


  for (const [id, orig] of codeBefore.entries()) {
    assert.deepEqual(codeLay.positions.get(id), orig);
  }
  for (const [id, orig] of govBefore.entries()) {
    assert.deepEqual(govLay.positions.get(id), orig);
  }


  const mismatch = buildUnifiedOperationalBattlespace(codeLay, govLay, {
    blend: 0.55,
    overlay: { revision_sha: 'deadbeef00001111', bindings: overlay.bindings },
    governanceScene: govScene,
    codebaseScene: codeScene,
    revisionSha: '957b6546aabbccdd',
    terrainMesh: terrain,
  });
  assert.equal(mismatch.rejectedMismatch, true);
  assert.equal(mismatch.commandRings.length, 0);
  assert.equal(mismatch.surveyPerimeters.length, 0);
});

test('buildPropagationContourWaves binds strictly to verified 1-hop and 2-hop static reach', () => {
  const codeScene = makeCodeScene();
  const lay = computeTopologyLayout(codeScene);
  const terrain = buildTopologicalTerrainMesh(lay.nodes, { gridRes: 40 });
  const renderPosMap = new Map(lay.nodes.map((n) => [n.canonicalId, n.pos]));

  const focusCid = 'decapod/dactyl::source_component::src/adapter';
  const blast = computeFocalBlastRadius(lay.resolvedEdges, focusCid);
  const waves = buildPropagationContourWaves(
    { focusCanonicalId: focusCid, downstream1Hop: blast.downstream1Hop, downstream2Hop: blast.downstream2Hop },
    renderPosMap,
    terrain,
  );
  assert.equal(waves.length, 2, 'src/adapter has exactly 1 direct (src/budget) and 1 2-hop (src/cli) dependent');
  assert.ok(waves.some((w) => w.hop === 1 && w.targetCanonicalId.endsWith('src/budget')));
  assert.ok(waves.some((w) => w.hop === 2 && w.targetCanonicalId.endsWith('src/cli')));
  assert.equal(waves.some((w) => w.targetCanonicalId.endsWith('src/core')), false, 'Upstream provider must not appear as downstream propagation wave');

  assert.equal(buildPropagationContourWaves(null, renderPosMap, terrain).length, 0);
});

test('C2 Amnion 3-Stage Authority Chain & Scoped Governed Intent Formulation enforce honest authority boundaries with zero CLI commands', () => {
  const chainReadOnly = buildAmnionAuthorityChain({
    runtimeCapabilities: { surface_kind: 'local_desktop', local_execution_available: false },
    governanceBinding: { proof_status: 'unverified', revision_sha: '957b6546' },
    perspective: 'codebase',
  });
  assert.equal(chainReadOnly.darkmatterRole, 'observes_and_facilitates');
  assert.equal(chainReadOnly.adjudicator, 'decapod_only');
  assert.equal(chainReadOnly.stages.length, 3);
  assert.equal(chainReadOnly.stages[1].status, 'read_only_bounded');
  assert.equal(chainReadOnly.stages[2].status, 'pending');

  const chainVerified = buildAmnionAuthorityChain({
    runtimeCapabilities: { surface_kind: 'local_desktop', local_execution_available: true },
    governanceBinding: { proof_status: 'verified', revision_sha: '957b6546' },
  });
  assert.equal(chainVerified.stages[1].status, 'connected');
  assert.equal(chainVerified.stages[2].status, 'verified');

  const intent = buildScopedGovernedIntent({
    repository: 'dactyl',
    repoScope: 'decapod/dactyl',
    revisionSha: '957b6546aabbccdd',
    subjectRef: { id: 'src/budget', label: 'src/budget' },
    blastRadius: { upstreamCount: 1, downstream1Count: 2, downstream2Count: 3 },
    blockers: ['todo_blocked: blocked'],
    runtimeCapabilities: { local_execution_available: false },
  });
  assert.equal(intent.authority_boundary, 'proposal_only_adjudicated_by_decapod');
  assert.equal(intent.execution_posture, 'read_only_local_pincher_unavailable');
  assert.equal(intent.repo_scope, 'decapod/dactyl');
  assert.match(intent.summary_text, /src\/budget/);
  assert.doesNotMatch(intent.summary_text, /\bdecapod\s+(todo|workspace|session|validate|govern|rpc|init)\b/);
  assert.equal(intent.summary_text.includes('\u2014'), false);
});

test('Zero unsafe HTML APIs, zero U+2014 em-dashes, zero external CDN URLs, and zero CLI commands across all frontend files', () => {
  const files = [
    path.join(__dirname, 'topology_layout.js'),
    path.join(__dirname, 'webgl2_engine.js'),
    path.join(__dirname, 'renderer.js'),
    path.join(__dirname, 'morphogenesis.js'),
    path.join(__dirname, 'index.html'),
    path.join(__dirname, 'style.css'),
    path.join(__dirname, 'battlespace_pbr.test.mjs'),
  ];
  const forbiddenHtml = /\b(innerHTML|outerHTML|insertAdjacentHTML|document\.write)\b/;
  const forbiddenEval = /\beval\s*\(/;
  const forbiddenCdn = /https?:\/\/(cdn\.|unpkg\.com|cdnjs\.|cdn\.jsdelivr\.net|fonts\.googleapis\.com)/i;
  const forbiddenCli = /\bdecapod\s+(todo|workspace|session|validate|govern|rpc\s+--op|init)\b/;

  for (const fp of files) {
    const raw = fs.readFileSync(fp, 'utf8');
    const name = path.basename(fp);
    assert.equal(raw.includes('\u2014'), false, `${name} must contain zero U+2014 em-dashes`);
    if (name !== 'battlespace_pbr.test.mjs') {
      assert.equal(forbiddenHtml.test(raw), false, `${name} must contain zero unsafe HTML DOM APIs`);
      assert.equal(forbiddenEval.test(raw), false, `${name} must contain zero eval() calls`);
      assert.equal(forbiddenCdn.test(raw), false, `${name} must contain zero external CDN URLs`);
      assert.equal(forbiddenCli.test(raw), false, `${name} must contain zero human CLI commands`);
    }
  }
});
