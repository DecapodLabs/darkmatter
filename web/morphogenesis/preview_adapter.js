import { evaluateReasoningLocal, formatExprFormula, formatPlainEnglishQuestion } from './reasoning_algebra.js';
import { SPATIAL_QUESTIONS } from './spatial_query.js';

export const PREVIEW_ADAPTER_ID = 'signed_out_preview';
export const PREVIEW_DISCLOSURE_LABEL = 'Preview · Reference Architecture (Non-Customer)';

const PREVIEW_REPOS = Object.freeze([
  {
    id: 'ref-observatory-core',
    name: 'Observatory Core (Preview)',
    label: 'Observatory Core (Preview)',
    branch: 'main',
    posture: 'preview',
    freshness: 'reference',
    description: 'Non-customer reference architecture specimen.',
  },
  {
    id: 'ref-telemetry-mesh',
    name: 'Telemetry Mesh (Preview)',
    label: 'Telemetry Mesh (Preview)',
    branch: 'main',
    posture: 'preview',
    freshness: 'reference',
    description: 'Secondary non-customer ecosystem specimen.',
  },
]);

const PREVIEW_COMMITS = Object.freeze([
  {
    index: 0,
    sha: '1000000000000000000000000000000000000001',
    short_sha: '1000001',
    is_genesis: true,
    is_head: false,
    governed_count: 5,
    timestamp: '2026-01-12T09:00:00Z',
    subject: 'chore(preview): initialize reference kernel and storage boundaries',
  },
  {
    index: 1,
    sha: '2000000000000000000000000000000000000002',
    short_sha: '2000002',
    is_genesis: false,
    is_head: false,
    governed_count: 5,
    timestamp: '2026-02-04T14:20:00Z',
    subject: 'feat(preview): add domain scheduler and verification contract',
  },
  {
    index: 2,
    sha: '3000000000000000000000000000000000000003',
    short_sha: '3000003',
    is_genesis: false,
    is_head: false,
    governed_count: 5,
    timestamp: '2026-03-18T11:10:00Z',
    subject: 'feat(preview): wire HTTP interface gateway and projection cache',
  },
  {
    index: 3,
    sha: '4000000000000000000000000000000000000004',
    short_sha: '4000004',
    is_genesis: false,
    is_head: false,
    governed_count: 5,
    timestamp: '2026-04-27T16:45:00Z',
    subject: 'feat(preview): add spatial surface shell and policy auditor',
  },
  {
    index: 4,
    sha: '5000000000000000000000000000000000000005',
    short_sha: '5000005',
    is_genesis: false,
    is_head: true,
    governed_count: 5,
    timestamp: '2026-05-15T18:30:00Z',
    subject: 'feat(preview): verify reference architecture proofs across all layers',
  },
]);

function buildPreviewComponents(repoId, revIdx) {
  const isMeshRepo = repoId === 'ref-telemetry-mesh';
  const scope = isMeshRepo ? 'preview/telemetry-mesh' : 'preview/observatory-core';
  const baseDefs = isMeshRepo
    ? [
        { id: 'pkg/ingest', name: 'pkg/ingest', layer: 'interface', language: 'go', files: 6, bytes: 24200, minRev: 0, changeAt: 3, inCycle: false },
        { id: 'pkg/normalize', name: 'pkg/normalize', layer: 'domain', language: 'go', files: 8, bytes: 31800, minRev: 0, changeAt: 4, inCycle: false },
        { id: 'pkg/store', name: 'pkg/store', layer: 'data', language: 'go', files: 5, bytes: 21400, minRev: 0, changeAt: 2, inCycle: false },
        { id: 'pkg/policy', name: 'pkg/policy', layer: 'governance', language: 'go', files: 4, bytes: 15600, minRev: 1, changeAt: 4, inCycle: false },
        { id: 'pkg/relay', name: 'pkg/relay', layer: 'surface', language: 'go', files: 5, bytes: 18900, minRev: 2, changeAt: 4, inCycle: false },
        { id: 'pkg/verify', name: 'pkg/verify', layer: 'verification', language: 'go', files: 4, bytes: 14100, minRev: 1, changeAt: 4, inCycle: false },
      ]
    : [
        { id: 'kernel/policy', name: 'kernel/policy', layer: 'governance', language: 'rust', files: 6, bytes: 26400, minRev: 0, changeAt: 4, inCycle: false },
        { id: 'kernel/ledger', name: 'kernel/ledger', layer: 'data', language: 'rust', files: 9, bytes: 41200, minRev: 0, changeAt: 2, inCycle: false },
        { id: 'kernel/cache', name: 'kernel/cache', layer: 'data', language: 'rust', files: 5, bytes: 19800, minRev: 2, changeAt: 3, inCycle: false },
        { id: 'domain/planner', name: 'domain/planner', layer: 'domain', language: 'rust', files: 11, bytes: 52400, minRev: 0, changeAt: 4, inCycle: false },
        { id: 'domain/graph', name: 'domain/graph', layer: 'domain', language: 'rust', files: 10, bytes: 48600, minRev: 0, changeAt: 4, inCycle: true },
        { id: 'domain/metrics', name: 'domain/metrics', layer: 'domain', language: 'rust', files: 7, bytes: 33100, minRev: 1, changeAt: 4, inCycle: true },
        { id: 'api/gateway', name: 'api/gateway', layer: 'interface', language: 'go', files: 8, bytes: 36900, minRev: 2, changeAt: 4, inCycle: false },
        { id: 'api/contracts', name: 'api/contracts', layer: 'interface', language: 'go', files: 6, bytes: 22500, minRev: 1, changeAt: 3, inCycle: false },
        { id: 'surface/canvas', name: 'surface/canvas', layer: 'surface', language: 'javascript', files: 7, bytes: 44300, minRev: 3, changeAt: 4, inCycle: false },
        { id: 'surface/inspector', name: 'surface/inspector', layer: 'surface', language: 'javascript', files: 5, bytes: 24900, minRev: 3, changeAt: 4, inCycle: false },
        { id: 'verify/conformance', name: 'verify/conformance', layer: 'verification', language: 'go', files: 6, bytes: 28700, minRev: 1, changeAt: 4, inCycle: false },
        { id: 'specs/architecture', name: 'specs/architecture', layer: 'governance', language: 'markdown', files: 4, bytes: 16200, minRev: 0, changeAt: 4, inCycle: false },
      ];

  const growthScale = 0.72 + (revIdx / 4) * 0.28;
  return baseDefs
    .filter((d) => d.minRev <= revIdx)
    .map((d) => {
      let changeKind = 'unchanged';
      if (d.minRev === revIdx && revIdx > 0) changeKind = 'added';
      else if (d.changeAt === revIdx) changeKind = 'modified';
      const scaledBytes = Math.round(d.bytes * growthScale);
      return {
        id: d.id,
        canonical_id: `${scope}::${d.id}`,
        name: d.name,
        path: d.id,
        layer: d.layer,
        language: d.language,
        file_count: d.files,
        source_bytes: scaledBytes,
        delta_files: changeKind === 'added' ? d.files : (changeKind === 'modified' ? 1 : 0),
        delta_bytes: changeKind === 'added' ? scaledBytes : (changeKind === 'modified' ? Math.round(scaledBytes * 0.08) : 0),
        change_kind: changeKind,
        correspondence_basis: 'exact_path',
        in_cycle: Boolean(d.inCycle && revIdx >= 2),
        interfaces: [`${d.id}/contract`],
        files: [
          `${d.id}/index.${d.language === 'rust' ? 'rs' : (d.language === 'go' ? 'go' : (d.language === 'markdown' ? 'md' : 'js'))}`,
          `${d.id}/model.${d.language === 'rust' ? 'rs' : (d.language === 'go' ? 'go' : (d.language === 'markdown' ? 'md' : 'js'))}`,
        ],
      };
    });
}

function buildPreviewEdges(repoId, comps, revIdx) {
  const scope = repoId === 'ref-telemetry-mesh' ? 'preview/telemetry-mesh' : 'preview/observatory-core';
  const present = new Set(comps.map((c) => c.id));
  const rawEdges = repoId === 'ref-telemetry-mesh'
    ? [
        ['pkg/ingest', 'pkg/normalize', 'import', false],
        ['pkg/normalize', 'pkg/store', 'import', false],
        ['pkg/normalize', 'pkg/policy', 'import', false],
        ['pkg/relay', 'pkg/normalize', 'import', false],
        ['pkg/verify', 'pkg/policy', 'import', false],
        ['pkg/verify', 'pkg/store', 'import', false],
      ]
    : [
        ['domain/planner', 'kernel/policy', 'import', false],
        ['domain/planner', 'kernel/ledger', 'import', false],
        ['domain/graph', 'kernel/ledger', 'import', false],
        ['domain/graph', 'domain/metrics', 'import', revIdx >= 2],
        ['domain/metrics', 'domain/graph', 'import', revIdx >= 2],
        ['domain/metrics', 'kernel/cache', 'import', false],
        ['api/gateway', 'domain/planner', 'import', false],
        ['api/gateway', 'domain/graph', 'import', false],
        ['api/gateway', 'api/contracts', 'import', false],
        ['api/contracts', 'kernel/policy', 'import', false],
        ['surface/canvas', 'api/gateway', 'import', false],
        ['surface/canvas', 'surface/inspector', 'import', false],
        ['surface/inspector', 'api/contracts', 'import', false],
        ['verify/conformance', 'domain/planner', 'import', false],
        ['verify/conformance', 'api/gateway', 'import', false],
        ['specs/architecture', 'kernel/policy', 'spec_ref', false],
        ['specs/architecture', 'domain/planner', 'spec_ref', false],
        ['specs/architecture', 'api/gateway', 'spec_ref', false],
      ];

  return rawEdges
    .filter(([from, to]) => present.has(from) && present.has(to))
    .map(([from, to, kind, inCycle], i) => ({
      edge_id: `prev-edge-${i + 1}`,
      from_canonical_id: `${scope}::${from}`,
      to_canonical_id: `${scope}::${to}`,
      edge_kind: kind,
      basis: kind === 'spec_ref' ? 'spec_reference' : 'explicit_fk',
      in_cycle: Boolean(inCycle),
      change_kind: revIdx >= 3 && i >= rawEdges.length - 4 ? 'added' : 'unchanged',
      evidence_refs: [`${from} -> ${to}`],
    }));
}

function buildPreviewMetrics(repoId, comps, edges, compareRev) {
  const scope = repoId === 'ref-telemetry-mesh' ? 'preview/telemetry-mesh' : 'preview/observatory-core';
  const buildStratum = (includeSpecRef) => {
    const activeEdges = edges.filter((e) => includeSpecRef || e.edge_kind !== 'spec_ref');
    const inDeg = new Map();
    const outDeg = new Map();
    for (const c of comps) {
      inDeg.set(c.canonical_id, 0);
      outDeg.set(c.canonical_id, 0);
    }
    for (const e of activeEdges) {
      outDeg.set(e.from_canonical_id, (outDeg.get(e.from_canonical_id) || 0) + 1);
      inDeg.set(e.to_canonical_id, (inDeg.get(e.to_canonical_id) || 0) + 1);
    }
    const maxDeg = Math.max(1, ...comps.map((c) => (inDeg.get(c.canonical_id) || 0) + (outDeg.get(c.canonical_id) || 0)));
    const modules = comps.map((c) => {
      const ca = inDeg.get(c.canonical_id) || 0;
      const ce = outDeg.get(c.canonical_id) || 0;
      const instability = (ca + ce) > 0 ? Number((ce / (ca + ce)).toFixed(3)) : null;
      const centrality = Number((((ca * 1.4 + ce * 0.7) / (maxDeg * 1.6))).toFixed(3));
      return {
        id: c.id,
        canonical_id: c.canonical_id,
        layer: c.layer,
        ca,
        ce,
        instability,
        cb_dir: Math.min(1, centrality),
        cb_undir: Math.min(1, Number((centrality * 1.08).toFixed(3))),
        in_scc: Boolean(c.in_cycle),
        source_bytes: c.source_bytes,
      };
    });
    const byCid = new Map(modules.map((m) => [m.canonical_id, m]));
    const sdpViolations = [];
    for (const e of activeEdges) {
      const mf = byCid.get(e.from_canonical_id);
      const mt = byCid.get(e.to_canonical_id);
      if (mf && mt && mf.instability !== null && mt.instability !== null && mt.instability - mf.instability > 0.15) {
        sdpViolations.push({
          from: mf.id,
          to: mt.id,
          edge_kind: e.edge_kind,
          i_from: mf.instability,
          i_to: mt.instability,
          delta_i: Number((mt.instability - mf.instability).toFixed(3)),
        });
      }
    }
    const v = comps.length;
    const eUndir = activeEdges.length;
    return {
      v,
      e_undir: eUndir,
      beta_1: Math.max(0, eUndir - v + 1),
      triangles: activeEdges.some((e) => e.in_cycle) ? 1 : 0,
      hhi_in: 0.142,
      q_opt: 0.418,
      modules,
      sdp_violations: sdpViolations,
    };
  };

  const verifiedIds = comps.filter((c) => c.layer === 'governance' || c.layer === 'data' || c.layer === 'verification').map((c) => c.canonical_id);
  const unprovenIds = comps.filter((c) => c.layer === 'surface' || c.layer === 'interface').map((c) => c.canonical_id);
  const staleIds = comps.filter((c) => c.in_cycle).map((c) => c.canonical_id);
  const untouchedIds = comps
    .filter((c) => !verifiedIds.includes(c.canonical_id) && !unprovenIds.includes(c.canonical_id) && !staleIds.includes(c.canonical_id))
    .map((c) => c.canonical_id);

  const codeGraph = buildStratum(false);
  const fullGraph = buildStratum(true);

  return {
    schema_version: 'darkmatter.metrics.v1',
    repo_scope: scope,
    code_graph: codeGraph,
    full_graph: fullGraph,
    four_reality: {
      verified_current: { count: verifiedIds.length, entity_ids: verifiedIds },
      observed_unproven: { count: unprovenIds.length, entity_ids: unprovenIds },
      proven_stale: { count: staleIds.length, entity_ids: staleIds },
      intended_unobserved: { count: 0, entity_ids: [] },
      potential_untouched: { count: untouchedIds.length, entity_ids: untouchedIds },
      unobserved_knowledge_boundary: { count: 0, entity_ids: [] },
    },
    structural_diff: compareRev
      ? {
          delta_beta_1: 1,
          delta_triangles: 1,
          delta_q_opt: 0.042,
          delta_hhi_in: -0.018,
          delta_sdp: codeGraph.sdp_violations.length,
        }
      : null,
  };
}

function buildPreviewGovernanceScene(repoId, comps) {
  const scope = repoId === 'ref-telemetry-mesh' ? 'preview/telemetry-mesh' : 'preview/observatory-core';
  const headSha = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1].sha;
  const priorSha = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 2].sha;
  const anchorComp = comps[0]?.id || 'kernel/policy';
  const secondComp = comps[3]?.id || comps[1]?.id || 'domain/planner';
  const thirdComp = comps[6]?.id || comps[2]?.id || 'api/gateway';

  const entities = [
    {
      canonical_id: `${scope}::governance_artifact::governance.json`,
      key: { kind: 'governance_artifact', id: 'governance.json', repo_scope: scope },
      label: 'governance.json',
      subtitle: 'receipt=ref-rcpt-05 status=passed',
      stratum: 'living_object',
      authority: 'artifact_ref',
      coverage: 'observed',
      epistemic_state: 'verified',
      epistemic_flags: [],
      candidate_binding: {
        candidate_sha: headSha,
        observed_head_sha: headSha,
        receipt_id: 'ref-rcpt-05',
        binding_source: 'governance.json',
        matches_head_sha: true,
      },
      provenance: { carrier: 'preview_reference', source_location: 'specs/architecture', primary_key: 'governance.json' },
      fields: {
        candidate_sha: headSha,
        receipt_id: 'ref-rcpt-05',
        validation_status: 'passed',
        plan: {
          title: 'Reference Observatory Convergence Plan',
          state: 'APPROVED',
          intent: 'Keep kernel policy and gateway boundaries deterministically verified.',
          todo_ids: ['task_ref_planner', 'task_ref_gateway'],
          proof_hooks: ['conformance-suite', 'contract-check'],
          unknowns: ['Gateway latency ceiling under burst replay'],
          contradictions: [],
          updated_at: '2026-05-15T18:25:00Z',
        },
        claims: [
          {
            id: 'claim:ref-deterministic-layout',
            statement: 'Planner layout remains deterministic across identical graph inputs.',
            falsifier: 'Two identical graph runs produce divergent coordinates.',
            status: 'verified',
            proof_refs: ['ref-rcpt-05'],
            source: 'preview_reference',
          },
          {
            id: 'claim:ref-gateway-isolation',
            statement: 'Gateway enforces strict read-only contract boundaries.',
            falsifier: 'Any mutating verb is accepted on observation routes.',
            status: 'open',
            proof_refs: [],
            source: 'preview_reference',
          },
        ],
        trajectory: {
          run_id: 'run_preview_05',
          task_id: 'task_ref_planner',
          original_intent: 'Verify planner and gateway architectural boundaries',
          derived_intent: 'Verify planner layout determinism and check gateway contract isolation',
          proof_status: 'passed',
          current_phase: 'verified',
          inspected_files: [`${anchorComp}/index.rs`, `${secondComp}/index.rs`, `${thirdComp}/index.go`],
          modified_files: [`${secondComp}/model.rs`, 'specs/architecture/index.md'],
          checks: [
            { name: 'build', status: 'passed' },
            { name: 'unit-tests', status: 'passed' },
            { name: 'gateway-fuzz', status: 'not_run' },
          ],
          loops: [
            { loop_id: 'loop-1', loop_type: 'verification', attempt: 1, status: 'passed' },
          ],
          unresolved_assumptions: ['External telemetry connector remains unconfigured in reference preview.'],
          shortcut_risk_signals: [],
        },
      },
    },
    {
      canonical_id: `${scope}::governance_artifact::config.toml`,
      key: { kind: 'governance_artifact', id: 'config.toml', repo_scope: scope },
      label: 'config.toml',
      subtitle: 'Repository proof contract configuration',
      stratum: 'seed',
      authority: 'authored_input',
      coverage: 'observed',
      epistemic_state: 'active',
      provenance: { carrier: 'preview_reference', source_location: 'config.toml', primary_key: 'config.toml' },
      fields: {
        proof_commands: [
          { name: 'build', command: 'cargo', required: true, description: 'Static reference build' },
          { name: 'conformance', command: 'go', required: true, description: 'Contract conformance suite' },
        ],
        proof_contract: {
          required_profile_id: 'repo.pr-readiness.v1',
          source_coverage_count: 2,
          reviewed_commands_digest: 'sha256:ref000000000000000000000000000000000000000000000000000000000001',
        },
      },
    },
    {
      canonical_id: `${scope}::living_spec::ARCHITECTURE.md`,
      key: { kind: 'living_spec', id: 'ARCHITECTURE.md', repo_scope: scope },
      label: 'ARCHITECTURE.md',
      subtitle: 'specs/ARCHITECTURE.md',
      stratum: 'seed',
      authority: 'authored_input',
      coverage: 'observed',
      epistemic_state: 'active',
      epistemic_flags: [],
      provenance: { carrier: 'preview_reference', source_location: 'specs/ARCHITECTURE.md', primary_key: 'ARCHITECTURE.md' },
      fields: {
        path: 'specs/ARCHITECTURE.md',
        spec_material_hash: 'aa11bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff00112233',
        manifest_content_hash: 'aa11bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff00112233',
        stale: false,
      },
    },
    {
      canonical_id: `${scope}::living_spec::INTERFACES.md`,
      key: { kind: 'living_spec', id: 'INTERFACES.md', repo_scope: scope },
      label: 'INTERFACES.md',
      subtitle: 'specs/INTERFACES.md',
      stratum: 'seed',
      authority: 'authored_input',
      coverage: 'observed',
      epistemic_state: 'stale',
      epistemic_flags: ['spec_stale'],
      provenance: { carrier: 'preview_reference', source_location: 'specs/INTERFACES.md', primary_key: 'INTERFACES.md' },
      fields: {
        path: 'specs/INTERFACES.md',
        spec_material_hash: '11223344556677889900aabbccddeeff11223344556677889900aabbccddeeff',
        manifest_content_hash: 'ffeeddccbbaa00998877665544332211ffeeddccbbaa00998877665544332211',
        stale: true,
        staleness_reason: 'spec_material_hash_differs_from_manifest',
      },
    },
    {
      canonical_id: `${scope}::task::ref-task-1`,
      key: { kind: 'task', id: 'task_ref_planner', repo_scope: scope },
      label: 'Planner Deterministic Layout Proof',
      subtitle: 'Verified reference task',
      stratum: 'growth',
      authority: 'authoritative_operational',
      coverage: 'observed',
      epistemic_state: 'verified',
      epistemic_flags: [],
      task_custody: {
        primary_custody: 'agent-ref-planner',
        secondary_owners: [{ owner_row_id: 'own-1', agent_id: 'agent-ref-reviewer', claim_type: 'reviewer' }],
        resolved_dependencies: ['task_ref_policy'],
        unresolved_authored_dependencies: [],
        lease_lifecycle: 'active',
        lease_expires_at: '2026-05-16T18:30:00Z',
      },
      provenance: { carrier: 'preview_reference', source_location: secondComp, primary_key: 'task_ref_planner' },
      fields: { status: 'done', proof_applicability: 'currently_applicable', component_id: secondComp },
    },
    {
      canonical_id: `${scope}::task::ref-task-2`,
      key: { kind: 'task', id: 'task_ref_gateway', repo_scope: scope },
      label: 'Gateway Contract Boundary Check',
      subtitle: 'Awaiting fresh proof verification',
      stratum: 'growth',
      authority: 'authoritative_operational',
      coverage: 'observed',
      epistemic_state: 'stale',
      epistemic_flags: ['unverified'],
      task_custody: {
        primary_custody: 'agent-ref-gateway',
        secondary_owners: [],
        resolved_dependencies: ['task_ref_planner'],
        unresolved_authored_dependencies: ['task_ref_pending_dep'],
        lease_lifecycle: 'expired',
        lease_expires_at: '2026-05-10T12:00:00Z',
      },
      provenance: { carrier: 'preview_reference', source_location: thirdComp, primary_key: 'task_ref_gateway' },
      fields: { status: 'in_progress', proof_applicability: 'unverified', component_id: thirdComp },
    },
    {
      canonical_id: `${scope}::authoring_binding::wt-ref-01`,
      key: { kind: 'authoring_binding', id: 'wt-ref-01', repo_scope: scope },
      label: 'agent/ref-planner/layout-proof',
      subtitle: 'worktree=wt-ref-01 agent=agent-ref-planner lease_gen=3',
      stratum: 'growth',
      authority: 'authoritative_operational',
      coverage: 'observed',
      epistemic_state: 'active',
      lease_generation: 3,
      provenance: { carrier: 'preview_reference', source_location: 'authoring_bindings', primary_key: 'wt-ref-01' },
      fields: { task_id: 'task_ref_planner', agent_id: 'agent-ref-planner', branch: 'agent/ref-planner/layout-proof' },
    },
    {
      canonical_id: `${scope}::decision::dec-ref-01`,
      key: { kind: 'decision', id: 'dec-ref-01', repo_scope: scope },
      label: 'Keep observation plane strictly read-only',
      subtitle: 'chosen=Enforce GET/HEAD boundary actor=architect-ref',
      stratum: 'root',
      authority: 'immutable_history',
      coverage: 'observed',
      epistemic_state: 'recorded',
      created_at: '2026-03-18T11:10:00Z',
      provenance: { carrier: 'preview_reference', source_location: 'decisions', primary_key: 'dec-ref-01' },
      fields: {
        chosen_label: 'Enforce GET/HEAD boundary',
        rationale: 'Prevent observation views from mutating repository custody.',
        actor: 'architect-ref',
      },
    },
    {
      canonical_id: `${scope}::knowledge::know-ref-01`,
      key: { kind: 'knowledge', id: 'know-ref-01', repo_scope: scope },
      label: 'Separate structural metrics from runtime proof claims',
      subtitle: 'advisory_knowledge',
      stratum: 'root',
      authority: 'advisory_knowledge',
      coverage: 'observed',
      epistemic_state: 'active',
      provenance: { carrier: 'preview_reference', source_location: 'knowledge', primary_key: 'know-ref-01' },
      fields: { category: 'architectural_lesson', authority: 'advisory' },
    },
    {
      canonical_id: `${scope}::risk_zone::rz-ref-01`,
      key: { kind: 'risk_zone', id: 'rz-ref-01', repo_scope: scope },
      label: 'kernel/policy/**',
      subtitle: 'Approval required for policy boundary changes',
      stratum: 'seed',
      authority: 'authoritative_operational',
      coverage: 'observed',
      epistemic_state: 'active',
      provenance: { carrier: 'preview_reference', source_location: 'risk_zones', primary_key: 'rz-ref-01' },
      fields: { pattern: 'kernel/policy/**', approval_required: true },
    },
    {
      canonical_id: `${scope}::action_witness::aw-ref-01`,
      key: { kind: 'action_witness', id: 'aw-ref-01', repo_scope: scope },
      label: 'Reconciled write witness (domain/planner/model.rs)',
      subtitle: 'status=reconciled carrier=request_dedupe',
      stratum: 'growth',
      authority: 'immutable_history',
      coverage: 'observed',
      epistemic_state: 'verified',
      provenance: { carrier: 'preview_reference', source_location: 'request_dedupe', primary_key: 'aw-ref-01' },
      fields: { action: 'write', status: 'reconciled', receipt_id: 'wit-ref-01' },
    },
    {
      canonical_id: `${scope}::task_verification::task_ref_planner`,
      key: { kind: 'task_verification', id: 'task_ref_planner', repo_scope: scope },
      label: 'verify:task_ref_planner (verified)',
      subtitle: 'Current at preview HEAD',
      stratum: 'living_object',
      authority: 'artifact_ref',
      coverage: 'observed',
      epistemic_state: 'verified',
      epistemic_flags: [],
      candidate_binding: {
        candidate_sha: headSha,
        observed_head_sha: headSha,
        receipt_id: 'ref-rcpt-05',
        binding_source: 'task_verification.verification_artifacts',
        matches_head_sha: true,
      },
      provenance: { carrier: 'preview_reference', source_location: 'verify/conformance', primary_key: 'task_ref_planner' },
      fields: { last_verified_status: 'passed', component_id: secondComp },
    },
    {
      canonical_id: `${scope}::task_verification::task_ref_gateway`,
      key: { kind: 'task_verification', id: 'task_ref_gateway', repo_scope: scope },
      label: 'verify:task_ref_gateway (stale)',
      subtitle: 'Bound to prior revision',
      stratum: 'living_object',
      authority: 'artifact_ref',
      coverage: 'observed',
      epistemic_state: 'stale',
      epistemic_flags: ['candidate_sha_mismatch'],
      candidate_binding: {
        candidate_sha: priorSha,
        observed_head_sha: headSha,
        receipt_id: 'ref-rcpt-04',
        binding_source: 'task_verification.verification_artifacts',
        matches_head_sha: false,
      },
      provenance: { carrier: 'preview_reference', source_location: thirdComp, primary_key: 'task_ref_gateway' },
      fields: { last_verified_status: 'passed', component_id: thirdComp },
    },
  ];

  const edges = [
    {
      edge_id: 'prev-gov-e1',
      from_canonical_id: `${scope}::task_verification::task_ref_planner`,
      to_canonical_id: `${scope}::task::ref-task-1`,
      edge_kind: 'verifies_task',
      basis: 'explicit_fk',
      in_cycle: false,
      change_kind: 'unchanged',
    },
    {
      edge_id: 'prev-gov-e2',
      from_canonical_id: `${scope}::authoring_binding::wt-ref-01`,
      to_canonical_id: `${scope}::task::ref-task-1`,
      edge_kind: 'binds_task_custody',
      basis: 'validated_ref',
      in_cycle: false,
      change_kind: 'unchanged',
    },
  ];

  return {
    schema_version: 'darkmatter.scene.v1',
    observed_at: '2026-05-15T18:30:00Z',
    source: {
      mode: 'preview_reference',
      snapshot_id: headSha,
      repo_scope: scope,
      repository_name: repoId === 'ref-telemetry-mesh' ? 'Telemetry Mesh (Preview)' : 'Observatory Core (Preview)',
      branch: 'main',
      observed_head_sha: headSha,
      read_only: true,
      coverage: 'observed',
    },
    logical_contract: { abi_version: 'preview.v1', table_count: 11 },
    entities,
    edges,
    events: [
      { seq: 1, stream: 'governance', event_type: 'intent.created', subject_canonical_id: entities[0].canonical_id, timestamp: '2026-01-12T09:05:00Z' },
      { seq: 2, stream: 'governance', event_type: 'task.claimed', subject_canonical_id: `${scope}::task::ref-task-1`, timestamp: '2026-02-04T14:25:00Z' },
      { seq: 3, stream: 'governance', event_type: 'proof.verified', subject_canonical_id: `${scope}::task_verification::task_ref_planner`, timestamp: '2026-05-15T18:28:00Z' },
    ],
    event_streams: [{ stream: 'governance', min_seq: 1, max_seq: 3 }],
    collections: [
      { table: 'tasks', coverage: 'observed', returned_rows: 2, total_rows: 2 },
      { table: 'task_verification', coverage: 'observed', returned_rows: 2, total_rows: 2 },
      { table: 'decisions', coverage: 'observed', returned_rows: 1, total_rows: 1 },
      { table: 'authoring_bindings', coverage: 'observed', returned_rows: 1, total_rows: 1 },
    ],
    findings: [
      {
        finding_id: `finding:${scope}:stale_gateway`,
        repo_scope: scope,
        kind: 'candidate_sha_mismatch',
        severity: 'warning',
        title: 'Gateway verification receipt targets prior commit 4000004',
        detail: 'Observed HEAD 5000005 requires refreshed verification for task_ref_gateway.',
      },
    ],
    validation_constellation: {
      schema_version: 'darkmatter.validation_constellation.v1',
      read_only: true,
      observed_head_sha: headSha,
      summary: {
        applicable_verified: 2,
        applicable_total: 3,
        stale_count: 1,
        contradictory_count: 0,
        unbound_count: 0,
        pending_count: 1,
      },
    },
  };
}

export function createPreviewAdapter({ hostMenuActions = [] } = {}) {
  const actionsList = Array.isArray(hostMenuActions) ? hostMenuActions : [];
  const previewGoldenKeys = new Map();
  const previewGoldenKeyIdem = new Map();
  let previewControlPlaneSeq = 0;

  const PREVIEW_GK_SIG_ALGS = new Set(['ed25519', 'ecdsa_p256_sha256', 'ed25519+ml-dsa-65']);
  const previewSigAlgRank = (alg) => (
    alg === 'ed25519+ml-dsa-65' ? 3 : (alg === 'ed25519' ? 2 : (alg === 'ecdsa_p256_sha256' ? 1 : 0))
  );
  const previewHexDigest = (input) => {
    let h1 = 0x811c9dc5;
    let h2 = 0x9e3779b1;
    const text = String(input || '');
    for (let i = 0; i < text.length; i += 1) {
      const ch = text.charCodeAt(i);
      h1 = Math.imul(h1 ^ ch, 0x01000193) >>> 0;
      h2 = Math.imul(h2 ^ (ch + i), 0x85ebca6b) >>> 0;
    }
    const base = h1.toString(16).padStart(8, '0') + h2.toString(16).padStart(8, '0');
    return (base + base + base + base).slice(0, 64);
  };
  const getPreviewGoldenKey = (repoKey) => {
    const rk = String(repoKey || PREVIEW_REPOS[0].id).trim() || PREVIEW_REPOS[0].id;
    const existing = previewGoldenKeys.get(rk);
    if (existing) {
      return {
        ...existing,
        epoch_history: existing.epoch_history.map((e) => ({ ...e })),
        last_verified_admission: existing.last_verified_admission ? { ...existing.last_verified_admission } : null,
      };
    }
    return {
      scope_id: `gk_scope_${previewHexDigest(`preview-org:${rk}`).slice(0, 16)}`,
      repository_key: rk,
      protection_state: 'not_configured',
      active_epoch: 0,
      key_id: '',
      sig_alg: '',
      public_key_fingerprint: '',
      public_key_b64: '',
      target_verified_at: '',
      epoch_history: [],
      last_verified_admission: null,
    };
  };

  function resolveCommitIndex(rev) {
    if (!rev || rev === 'HEAD') return PREVIEW_COMMITS.length - 1;
    const exact = PREVIEW_COMMITS.findIndex((c) => c.sha === rev || c.short_sha === rev);
    return exact >= 0 ? exact : PREVIEW_COMMITS.length - 1;
  }

  function resolveRepoId(repoId) {
    return PREVIEW_REPOS.some((r) => r.id === repoId) ? repoId : PREVIEW_REPOS[0].id;
  }

  return {
    id: PREVIEW_ADAPTER_ID,
    surface: 'signed_out_preview',
    sourceFree: true,
    localExecutionAvailable: false,

    getCapabilities() {
      return {
        surface: 'signed_out_preview',
        label: PREVIEW_DISCLOSURE_LABEL,
        shortLabel: 'Preview',
        detail: 'Deterministic non-customer reference architecture rendered locally in WebGL2 with zero network fetches.',
        sourceFree: true,
        localExecutionAvailable: false,
        amnionStatus: 'preview_only',
        cloudStatus: 'preview_reference',
        classicViewHref: null,
        canInitializeRepo: false,
      };
    },

    getHostMenuActions() {
      return typeof actionsList === 'function' ? actionsList() : [...actionsList];
    },

    async fetchHealth() {
      return {
        status: 'ok',
        version: '5.0.0',
        mode: 'preview',
        amnion_enabled: false,
        cloud_connect_enabled: false,
        disclosure: PREVIEW_DISCLOSURE_LABEL,
      };
    },

    async fetchRepositories() {
      return { repositories: PREVIEW_REPOS.map((r) => ({ ...r })) };
    },

    async fetchCloudStatus() {
      return {
        authenticated: false,
        connected: false,
        mode: 'signed_out_preview',
        detail: PREVIEW_DISCLOSURE_LABEL,
      };
    },

    async fetchCodebaseHistory({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      return {
        repository: rid,
        pinned_head_sha: head.sha,
        total_governed_commits: PREVIEW_COMMITS.length,
        anchor: {
          anchor_short_sha: PREVIEW_COMMITS[0].short_sha,
          basis: 'preview_reference_genesis',
          confidence: 'deterministic_fixture',
          history_completeness: 'complete_reference',
          governed_commit_count: PREVIEW_COMMITS.length,
          pre_decapod_commit_count: 0,
          is_shallow: false,
          disclosure: PREVIEW_DISCLOSURE_LABEL,
        },
        overview_samples: PREVIEW_COMMITS.map((c) => ({ ...c })),
        commits: PREVIEW_COMMITS.map((c) => ({ ...c })),
      };
    },




    async fetchEpochIndex({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      return {
        schema_version: 'darkmatter.workspace.epochs.v1',
        repository: rid,
        head_sha: head.sha,
        head_short: head.short_sha,
        anchor_sha: PREVIEW_COMMITS[0].sha,
        anchor_included: true,
        total_governed_commits_exact: PREVIEW_COMMITS.length,
        total_indexed_commits: PREVIEW_COMMITS.length,
        coverage_ratio: 1,
        epoch_count: PREVIEW_COMMITS.length,
        epochs: PREVIEW_COMMITS.map((c, idx) => {
          const comps = buildPreviewComponents(rid, idx);
          const touched = comps.filter((x) => x.change_kind !== 'unchanged' || idx === 0);
          return {
            epoch_id: `epoch_preview_${String(idx + 1).padStart(2, '0')}_${c.short_sha}`,
            index: idx,
            label: `E${String(idx + 1).padStart(2, '0')} · ${c.timestamp.slice(0, 10)}`,
            date_start: c.timestamp,
            date_end: c.timestamp,
            from_sha: c.sha,
            from_short: c.short_sha,
            to_sha: c.sha,
            to_short: c.short_sha,
            commit_count: 1,
            checkpoint_count: 1,
            pr_linked_count: 0,
            unlinked_count: 0,
            authors_count: 1,
            files_touched_count: touched.reduce((s, x) => s + (x.delta_files || x.file_count || 0), 0),
            touches_specs: idx === 0 || idx === PREVIEW_COMMITS.length - 1,
            touches_governance: true,
            epistemic_class: 'governed_checkpoint_with_specs',
            headline: c.subject,
            genesis_subject: c.subject,
            contains_anchor: idx === 0,
            top_components: touched.slice(0, 12).map((x) => ({ component_id: x.canonical_id, files_touched: x.delta_files || x.file_count })),
            component_ids: touched.slice(0, 12).map((x) => x.canonical_id),
            source_clock_span: `${c.timestamp.slice(0, 10)} .. ${c.timestamp.slice(0, 10)}`,
            governance_clock_latest: c.timestamp,
          };
        }),
        contributions: [],
        file_details: {},
        coverage: { disclosure: PREVIEW_DISCLOSURE_LABEL },
      };
    },

    async fetchEpochDetail({ repoId, epochId } = {}) {
      const rid = resolveRepoId(repoId);
      const idx = PREVIEW_COMMITS.findIndex((c, i) => `epoch_preview_${String(i + 1).padStart(2, '0')}_${c.short_sha}` === epochId);
      if (idx < 0) return { error: 'epoch_not_found' };
      const c = PREVIEW_COMMITS[idx];
      const headComps = buildPreviewComponents(rid, PREVIEW_COMMITS.length - 1);
      const cur = new Map(buildPreviewComponents(rid, idx).map((x) => [x.id, x]));
      const prev = new Map((idx > 0 ? buildPreviewComponents(rid, idx - 1) : []).map((x) => [x.id, x]));
      const summary = { absent_at_epoch: 0, born_in_epoch: 0, transformed_in_epoch: 0, preexisting_unchanged: 0, total_head_components: headComps.length };
      const componentStates = {};
      for (const h of headComps) {
        const a = cur.get(h.id);
        const p = prev.get(h.id);
        let status = 'preexisting_unchanged';
        if (!a) status = 'absent_at_epoch';
        else if (!p) status = 'born_in_epoch';
        else if (a.change_kind !== 'unchanged') status = 'transformed_in_epoch';
        summary[status] += 1;
        componentStates[h.id] = {
          canonical_id: h.canonical_id,
          component_id: h.id,
          status,
          files_at_epoch: a ? a.file_count : 0,
          bytes_at_epoch: a ? a.source_bytes : 0,
          files_at_prev: p ? p.file_count : 0,
          bytes_at_prev: p ? p.source_bytes : 0,
          files_at_head: h.file_count,
          bytes_at_head: h.source_bytes,
          files_delta_from_prev: (a ? a.file_count : 0) - (p ? p.file_count : 0),
          bytes_delta_from_prev: (a ? a.source_bytes : 0) - (p ? p.source_bytes : 0),
          scale_ratio_vs_head: a ? Math.min(1.35, Math.max(0.32, Number((a.source_bytes / Math.max(1, h.source_bytes)).toFixed(3)))) : 0,
          resolved_units_touching: 0,
          checkpoints_touching: 0,
          unlinked_touching: 0,
          attribution_class: status === 'absent_at_epoch' ? 'absent_at_epoch' : status === 'preexisting_unchanged' ? 'pre_window_baseline' : 'governed_checkpoint_with_specs',
        };
      }
      return {
        schema_version: 'darkmatter.workspace.epoch_detail.v1',
        repo_key: rid,
        epoch_id: epochId,
        index: idx,
        label: `E${String(idx + 1).padStart(2, '0')} · ${c.timestamp.slice(0, 10)}`,
        from_sha: c.sha,
        from_short: c.short_sha,
        to_sha: c.sha,
        to_short: c.short_sha,
        date_start: c.timestamp,
        date_end: c.timestamp,
        total_commits_in_epoch: 1,
        resolved_commits_count: 1,
        bounded_sampled: false,
        contributions: [],
        architecture_transformation: {
          schema_version: 'darkmatter.workspace.epoch_arch.v1',
          repo_key: rid,
          epoch_id: epochId,
          revision_sha: c.sha,
          revision_short: c.short_sha,
          prev_revision_sha: idx > 0 ? PREVIEW_COMMITS[idx - 1].sha : null,
          prev_revision_short: idx > 0 ? PREVIEW_COMMITS[idx - 1].short_sha : null,
          coverage_mode: 'full_dag_ancestry',
          first_parent_commits_in_epoch: 1,
          full_dag_commits_in_epoch: 1,
          summary,
          component_states: componentStates,
          epistemic_disclosure: `${PREVIEW_DISCLOSURE_LABEL}: deterministic reference epochs, not customer history.`,
        },
        coverage_disclosure: `${PREVIEW_DISCLOSURE_LABEL}: deterministic reference epochs, not customer history.`,
      };
    },

    async fetchCodebaseMesh({ repoId, rev = 'HEAD', compare = '' } = {}) {
      const rid = resolveRepoId(repoId);
      const revIdx = resolveCommitIndex(rev);
      const commit = PREVIEW_COMMITS[revIdx];
      const comps = buildPreviewComponents(rid, revIdx);
      const edges = buildPreviewEdges(rid, comps, revIdx);
      const repoMeta = PREVIEW_REPOS.find((r) => r.id === rid) || PREVIEW_REPOS[0];
      return {
        schema_version: 'darkmatter.codebase_mesh.v1',
        generated_at: commit.timestamp,
        repository: repoMeta.name,
        repo_scope: rid === 'ref-telemetry-mesh' ? 'preview/telemetry-mesh' : 'preview/observatory-core',
        default_branch: 'main',
        revision: { ...commit },
        compare_revision: compare ? { ...PREVIEW_COMMITS[resolveCommitIndex(compare)] } : null,
        anchor: {
          anchor_short_sha: PREVIEW_COMMITS[0].short_sha,
          basis: 'preview_reference_genesis',
          confidence: 'deterministic_fixture',
          history_completeness: 'complete_reference',
          governed_commit_count: PREVIEW_COMMITS.length,
          pre_decapod_commit_count: 0,
          is_shallow: false,
          disclosure: PREVIEW_DISCLOSURE_LABEL,
        },
        coverage: {
          analyzed_source_files: comps.reduce((acc, c) => acc + c.file_count, 0),
          total_tree_entries: comps.reduce((acc, c) => acc + c.file_count, 0) + 4,
          excluded_binary_files: 0,
          excluded_vendor_files: 0,
          excluded_generated_files: 2,
          edge_status: 'recorded',
        },
        components: comps,
        edges,
      };
    },

    async fetchCodebaseOverlay({ repoId, rev = 'HEAD' } = {}) {
      const rid = resolveRepoId(repoId);
      const revIdx = resolveCommitIndex(rev);
      const commit = PREVIEW_COMMITS[revIdx];
      const comps = buildPreviewComponents(rid, revIdx);
      return {
        status: 'observed',
        revision_sha: commit.sha,
        bindings: comps.slice(0, 4).map((c, i) => ({
          component_id: c.id,
          revision_sha: commit.sha,
          proof_status: i < 2 ? 'verified' : 'unverified',
          task_count: i === 0 ? 2 : 1,
          linked_tasks: i === 0 ? ['task_auth_policy', 'task_audit_trail'] : [`task_${c.id.replace(/[^a-z0-9]+/gi, '_')}`],
          linked_specs: [`specs/${c.layer || 'architecture'}.md`],
          blocker_count: c.in_cycle ? 1 : 0,
        })),
      };
    },

    async fetchCodebaseMetrics({ repoId, rev = 'HEAD', compare = '' } = {}) {
      const rid = resolveRepoId(repoId);
      const revIdx = resolveCommitIndex(rev);
      const comps = buildPreviewComponents(rid, revIdx);
      const edges = buildPreviewEdges(rid, comps, revIdx);
      return buildPreviewMetrics(rid, comps, edges, compare);
    },

    async fetchEcosystem() {
      return {
        generated_at: '2026-05-15T18:30:00Z',
        repositories: PREVIEW_REPOS.map((r, idx) => ({
          repo_id: r.id,
          name: r.name,
          module_count: idx === 0 ? 12 : 6,
          governed_commit_count: PREVIEW_COMMITS.length,
          governance_posture: 'quiet_verified_evolution',
          region_silhouettes: [
            { id: `${r.id}:core`, label: 'Core', count: 4 },
            { id: `${r.id}:interface`, label: 'Interface', count: 3 },
          ],
        })),
        cross_repo_edges: [
          {
            from_repo_id: PREVIEW_REPOS[1].id,
            to_repo_id: PREVIEW_REPOS[0].id,
            edge_kind: 'contract_ref',
            evidence: 'preview_reference_boundary',
          },
        ],
      };
    },

    async fetchComponentDetail({ repoId, compId, rev = 'HEAD' } = {}) {
      const rid = resolveRepoId(repoId);
      const revIdx = resolveCommitIndex(rev);
      const comps = buildPreviewComponents(rid, revIdx);
      const comp = comps.find((c) => c.id === compId) || comps[0];
      if (!comp) return null;
      const ext = comp.language === 'rust' ? 'rs' : (comp.language === 'go' ? 'go' : (comp.language === 'markdown' ? 'md' : 'js'));
      const f1 = `${comp.id}/engine.${ext}`;
      const f2 = `${comp.id}/contract.${ext}`;
      return {
        component_id: comp.id,
        revision_sha: PREVIEW_COMMITS[revIdx].sha,
        total_symbols: 4,
        files: [
          {
            path: f1,
            file_path: f1,
            bytes: Math.round(comp.source_bytes * 0.6),
            symbols: [
              { id: `${comp.id}::Engine`, name: 'Engine', kind: 'struct', visibility: 'public', line: 18 },
              { id: `${comp.id}::evaluate`, name: 'evaluate', kind: 'function', visibility: 'public', line: 64 },
            ],
          },
          {
            path: f2,
            file_path: f2,
            bytes: Math.round(comp.source_bytes * 0.4),
            symbols: [
              { id: `${comp.id}::Contract`, name: 'Contract', kind: 'interface', visibility: 'public', line: 12 },
              { id: `${comp.id}::verify`, name: 'verify', kind: 'function', visibility: 'public', line: 42 },
            ],
          },
        ],
        file_edges: [{ from: f1, to: f2, kind: 'import' }],
        symbol_edges: [{ from: `${comp.id}::Engine`, to: `${comp.id}::Contract`, kind: 'implements' }],
      };
    },

    async fetchComponentHistory({ compId } = {}) {
      return {
        component_id: compId || 'domain/planner',
        commits: PREVIEW_COMMITS.map((c) => ({
          sha: c.sha,
          short_sha: c.short_sha,
          timestamp: c.timestamp,
          subject: c.subject,
          change_kind: c.index === 0 ? 'added' : 'modified',
        })),
      };
    },

    async fetchCodebaseTrajectory({ repoId, compId } = {}) {
      const rid = resolveRepoId(repoId);
      const targetId = compId || 'domain/planner';
      return {
        component_id: targetId,
        repository: rid,
        unchanged_span_commits: 1,
        coverage: 'observed_reference',
        slices: PREVIEW_COMMITS.map((c, idx) => ({
          index: idx,
          sha: c.sha,
          short_sha: c.short_sha,
          timestamp: c.timestamp,
          subject: c.subject,
          change_kind: idx === 0 ? 'added' : (idx === 2 ? 'unchanged' : 'modified'),
          source_bytes: 28000 + idx * 5400,
          file_count: 6 + idx,
          observed_deps: idx > 0 ? ['kernel/policy', 'kernel/ledger'] : ['kernel/policy'],
          potential_deps: [],
        })),
        co_evolution_tracks: [
          { component_id: 'kernel/policy', co_change_count: 3 },
        ],
        untouched_static_tracks: [
          { component_id: 'kernel/cache', static_sightings: 2 },
        ],
      };
    },

    async fetchGovernanceScene({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const comps = buildPreviewComponents(rid, PREVIEW_COMMITS.length - 1);
      return buildPreviewGovernanceScene(rid, comps);
    },

    async fetchSupervisoryReentry() {
      return {
        schema_version: 'decapod.observe-supervisory.v1',
        display_posture: {
          posture: 'quiet_verified_evolution',
          label: 'Preview Quiet',
          summary: `${PREVIEW_DISCLOSURE_LABEL}. Sign in to observe live governed repositories and human dependencies.`,
        },
        actionable_human_dependencies: [],
        verified_deltas: [
          { id: 'prev-delta-1', label: 'Reference specimen verified across 5 preview commits', status: 'verified' },
        ],
      };
    },

    async fetchGovernanceTrajectory({ repoId, canonicalId } = {}) {
      const rid = resolveRepoId(repoId);
      const scope = rid === 'ref-telemetry-mesh' ? 'preview/telemetry-mesh' : 'preview/observatory-core';
      return {
        subject_canonical_id: canonicalId || `${scope}::task::ref-task-1`,
        subject_label: 'Planner Deterministic Layout Proof',
        milestones: [
          { seq: 1, stage: 'intent_bound', status: 'verified_sequence', timestamp: '2026-01-12T09:05:00Z', label: 'Intent anchored' },
          { seq: 2, stage: 'claimed', status: 'verified_sequence', timestamp: '2026-02-04T14:25:00Z', label: 'Task claimed' },
          { seq: 3, stage: 'proof_verified', status: 'verified_sequence', timestamp: '2026-05-15T18:28:00Z', label: 'Proof verified at preview HEAD', component_id: 'domain/planner' },
        ],
      };
    },

    async fetchInterventionPreview({ canonicalId } = {}) {
      return {
        subject_canonical_id: canonicalId || '',
        read_only: true,
        summary: 'Preview mode is read-only and non-customer. Connect a repository or use Darkmatter Desktop to evaluate live interventions.',
        affected_ids: [],
      };
    },

    async fetchLiveActivity({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      return {
        schema_version: 'darkmatter.activity.v1',
        repository: rid,
        read_only: true,
        events: [
          { seq: 1, kind: 'task.claimed', agent: 'agent-ref-planner', label: 'Claimed layout determinism check', timestamp: '2026-05-15T18:10:00Z' },
          { seq: 2, kind: 'proof.verified', agent: 'agent-ref-planner', label: 'Verified conformance receipt ref-rcpt-05', timestamp: '2026-05-15T18:28:00Z' },
        ],
      };
    },

    async fetchWorkspaceExplorer({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const isMesh = rid === 'ref-telemetry-mesh';
      return {
        schema_version: 'darkmatter.workspace_explorer.v1',
        repository: rid,
        read_only: true,
        worktrees: [
          {
            worktree_id: 'wt-ref-01',
            branch: 'agent/ref-planner/layout-proof',
            epistemic_label: 'working_tree_uncommitted',
            clean: false,
            dirty_count: 1,
            files: [
              {
                path: isMesh ? 'pkg/relay/draft.go' : 'api/gateway/draft.go',
                component_id: isMesh ? 'pkg/relay' : 'api/gateway',
                state: 'modified',
                epistemic_label: 'working_tree_uncommitted',
              },
            ],
          },
        ],
      };
    },

    async fetchSDLCStatus({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      return {
        schema_version: 'darkmatter.sdlc_status.v1',
        read_only: true,
        grants_readiness: false,
        authority_boundary: 'External observation. Does not establish Decapod proof.',
        zero_secret_gate: true,
        observed_at: head.timestamp,
        repository: rid,
        anchor: { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref' },
        local_runtime_opt_in: false,
        config_loaded: false,
        extensions: [
          {
            id: 'builtin.local_iac',
            name: 'Local IaC, CI Workflow & CBOM Scanner',
            runtime: 'builtin_local',
            enabled: true,
            read_only: true,
            grants_readiness: false,
            health: 'active_fresh',
            zero_egress: true,
            capabilities: ['iac_locations', 'ci_workflows', 'cbom_inventory'],
            supports_refresh: false,
            supports_self_test: false,
          },
          {
            id: 'builtin.local_receipts',
            name: 'Local Validation Receipt Reader',
            runtime: 'builtin_local',
            enabled: true,
            read_only: true,
            grants_readiness: false,
            health: 'active_fresh',
            zero_egress: true,
            capabilities: ['ci_runs'],
            supports_refresh: false,
            supports_self_test: false,
          },
          {
            id: 'builtin.local_runtime',
            name: 'Local Container & K8s Introspector',
            runtime: 'builtin_local',
            enabled: false,
            read_only: true,
            grants_readiness: false,
            health: 'disabled',
            reason: 'Preview mode uses deterministic reference metadata only.',
            zero_egress: true,
            capabilities: ['runtime_deployments'],
            supports_refresh: false,
            supports_self_test: false,
          },
        ],
      };
    },

    async fetchSDLCObservation({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const isMesh = rid === 'ref-telemetry-mesh';
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const prior = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 3];
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref' };
      const cCore = isMesh ? 'pkg/normalize' : 'domain/planner';
      const cApi = isMesh ? 'pkg/ingest' : 'api/gateway';
      const cData = isMesh ? 'pkg/store' : 'kernel/ledger';
      const cPolicy = isMesh ? 'pkg/policy' : 'kernel/policy';

      return {
        schema_version: 'darkmatter.sdlc_observation.v1',
        read_only: true,
        grants_readiness: false,
        authority_boundary: 'External observation. Does not establish Decapod proof.',
        observed_at: head.timestamp,
        anchor,
        health: 'active_fresh',
        extensions: [],
        iac_locations: [
          {
            id: 'iac-ref-tf-1',
            kind: 'terraform',
            path: 'infra/gateway.tf',
            component_id: cApi,
            resource_type: 'aws_ecs_service',
            resource_name: 'gateway_service',
            provider: 'aws',
            environment: 'prod',
            target_components: [cApi, cCore],
            relation_kind: 'infra_provisions',
            line: 14,
            anchor,
          },
          {
            id: 'iac-ref-k8s-1',
            kind: 'kubernetes',
            path: 'deploy/planner-deployment.yaml',
            component_id: cCore,
            resource_type: 'Deployment',
            resource_name: 'planner-worker',
            provider: 'kubernetes',
            environment: 'staging',
            target_components: [cCore],
            relation_kind: 'infra_provisions',
            line: 8,
            anchor,
          },
          {
            id: 'iac-ref-ci-1',
            kind: 'github_actions',
            path: '.github/workflows/conformance.yml',
            component_id: cPolicy,
            resource_type: 'workflow',
            resource_name: 'conformance',
            provider: 'github_actions',
            target_components: [cPolicy, cCore],
            relation_kind: 'ci_validates',
            line: 1,
            anchor,
          },
        ],
        ci_runs: [
          {
            id: 'ci-ref-head-1',
            provider: 'github_actions',
            pipeline: 'conformance',
            job: 'unit-and-contract',
            status: 'passed',
            binding_status: 'exact_head',
            candidate_sha: head.sha,
            observed_head_sha: head.sha,
            component_id: cCore,
            summary: 'Reference conformance workflow passed at preview HEAD.',
            required: true,
            anchor,
          },
          {
            id: 'ci-ref-stale-2',
            provider: 'buildkite',
            pipeline: 'gateway-canary',
            job: 'smoke-check',
            status: 'stale_behind_head',
            binding_status: 'stale_behind_head',
            candidate_sha: prior.sha,
            observed_head_sha: head.sha,
            component_id: cApi,
            summary: 'Latest observed CI run targets earlier commit 3000003.',
            required: false,
            anchor: { ...anchor, commit_sha: prior.sha },
          },
        ],
        runtime_deployments: [
          {
            id: 'rt-ref-staging',
            runtime: 'kubernetes',
            name: 'observatory-staging',
            namespace: 'staging',
            context: 'ref-staging',
            state: 'running',
            component_id: cCore,
            commit_sha: head.sha,
            observed_at: head.timestamp,
            anchor: { ...anchor, branch: 'main', tag: 'v0.5.0-ref' },
          },
          {
            id: 'rt-ref-prod',
            runtime: 'kubernetes',
            name: 'observatory-prod',
            namespace: 'prod',
            context: 'ref-prod',
            state: 'running',
            component_id: cApi,
            commit_sha: prior.sha,
            observed_at: head.timestamp,
            anchor: { repo_id: rid, commit_sha: prior.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.3.0-ref' },
          },
          {
            id: 'rt-ref-oob',
            runtime: 'docker',
            name: 'legacy-ingest-worker',
            namespace: 'out-of-band',
            state: 'degraded',
            component_id: cData,
            commit_sha: '',
            observed_at: head.timestamp,
            anchor: { repo_id: rid },
          },
        ],
        telemetry_signals: [
          {
            id: 'sig-ref-cbom-1',
            kind: 'cbom_algorithm',
            category: 'crypto',
            severity: 'info',
            algorithm: 'SHA-256',
            quantum_safe: true,
            path: `${cPolicy}/index.rs`,
            line: 22,
            component_id: cPolicy,
            title: 'SHA-256 digest algorithm detected',
            summary: 'Standard SHA-256 digest in policy verification.',
            anchor,
          },
          {
            id: 'sig-ref-alert-1',
            kind: 'slo_burn',
            category: 'observability',
            severity: 'high',
            component_id: cApi,
            title: 'Gateway p99 tail latency elevated in reference prod',
            summary: 'External runtime alert observed on api/gateway (does not grant or revoke Decapod proof).',
            anchor: { ...anchor, commit_sha: prior.sha },
          },
        ],
        correlations: [
          { from_component: cApi, to_component: cCore, kind: 'infra_provisions', evidence: ['infra/gateway.tf:14'] },
          { from_component: cApi, to_component: cData, kind: 'telemetry_observes', evidence: ['runtime_trace:gateway->ledger'] },
        ],
        summary: {
          iac_count: 3,
          ci_run_count: 2,
          runtime_count: 3,
          telemetry_count: 2,
          correlation_count: 2,
          iac_by_kind: { terraform: 1, kubernetes: 1, github_actions: 1 },
          cbom_algorithms: ['SHA-256'],
          weak_crypto_findings: 0,
          quantum_safe_findings: 1,
          exact_head_receipts: 1,
          stale_behind_head_count: 1,
        },
      };
    },

    async fetchSDLCComponentDetail({ repoId, compId } = {}) {
      const obs = await this.fetchSDLCObservation({ repoId });
      const cid = String(compId || '');
      return {
        ...obs,
        component_filter: cid,
        iac_locations: obs.iac_locations.filter((x) => x.component_id === cid),
        ci_runs: obs.ci_runs.filter((x) => x.component_id === cid),
        runtime_deployments: obs.runtime_deployments.filter((x) => x.component_id === cid),
        telemetry_signals: obs.telemetry_signals.filter((x) => x.component_id === cid),
      };
    },

    async fetchInfraSummary({ repoId } = {}) {
      const obs = await this.fetchSDLCObservation({ repoId });
      return {
        schema_version: obs.schema_version,
        read_only: true,
        grants_readiness: false,
        authority_boundary: obs.authority_boundary,
        anchor: obs.anchor,
        iac_locations: obs.iac_locations,
        runtime_deployments: obs.runtime_deployments,
        correlations: obs.correlations,
        summary: obs.summary,
      };
    },

    async fetchInfraCBOM({ repoId } = {}) {
      const obs = await this.fetchSDLCObservation({ repoId });
      return {
        schema_version: obs.schema_version,
        read_only: true,
        grants_readiness: false,
        authority_boundary: obs.authority_boundary,
        anchor: obs.anchor,
        cbom_signals: obs.telemetry_signals.filter((s) => s.kind === 'cbom_algorithm'),
        algorithms: obs.summary.cbom_algorithms,
        weak_findings: obs.summary.weak_crypto_findings,
        quantum_safe_count: obs.summary.quantum_safe_findings,
      };
    },

    async fetchSecretsStatus() {
      return {
        schema_version: 'darkmatter.vaultbridge.v1',
        enabled: false,
        read_only: true,
        in_memory_only: true,
        zero_disk_writes: true,
        unavailable_in_remote_view: true,
        providers: [
          { provider: 'aws_sso', display_name: 'AWS SSO / STS', auth_status: 'unconfigured', in_memory_only: true, secrets_hidden: true, detail: 'Preview reference metadata only.' },
          { provider: 'github', display_name: 'GitHub CLI', auth_status: 'unconfigured', in_memory_only: true, secrets_hidden: true, detail: 'Preview reference metadata only.' },
          { provider: 'kubectl', display_name: 'Kubernetes Context', auth_status: 'unconfigured', in_memory_only: true, secrets_hidden: true, detail: 'Preview reference metadata only.' },
          { provider: 'vault', display_name: 'HashiCorp Vault', auth_status: 'unconfigured', in_memory_only: true, secrets_hidden: true, detail: 'Preview reference metadata only.' },
        ],
      };
    },

    async fetchSDLCConnectors({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const mkConn = (id, name, category, slots) => ({
        id,
        display_name: name,
        category,
        credential_slots: slots,
        enabled: false,
        configured: false,
        read_only: true,
        grants_readiness: false,
        zero_secret_values: true,
        health: 'disabled',
        auth_status: 'unconfigured',
        reason: 'Opt-in read-only connector disabled in Preview mode.',
      });
      const list = [
        mkConn('aws', 'AWS Cloud Infra', 'cloud_infra', ['AWS_ACCESS_KEY_ID']),
        mkConn('gcp', 'Google Cloud', 'cloud_infra', ['GCP_TOKEN']),
        mkConn('azure', 'Azure Cloud', 'cloud_infra', ['AZURE_TOKEN']),
        mkConn('kubernetes', 'Kubernetes API', 'cloud_infra', ['KUBE_TOKEN']),
        mkConn('github_actions', 'GitHub Actions', 'ci_pipeline', ['GITHUB_TOKEN']),
        mkConn('buildkite', 'Buildkite', 'ci_pipeline', ['BUILDKITE_API_TOKEN']),
        mkConn('vault', 'Vault / OpenBao Metadata', 'secret_metadata', ['VAULT_TOKEN']),
        mkConn('datadog', 'Datadog', 'observability', ['DD_API_KEY']),
        mkConn('prometheus', 'Prometheus', 'observability', []),
      ];
      return {
        schema_version: 'darkmatter.sdlc_connector_list.v1',
        read_only: true,
        grants_readiness: false,
        zero_secret_values: true,
        authority_boundary: 'External observation. Does not establish Decapod proof.',
        observed_at: head.timestamp,
        anchor: { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main' },
        total: list.length,
        connectors: list,
      };
    },

    async fetchDeliveryPolicy({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      return {
        schema_version: 'darkmatter.delivery_policy.v1',
        effective_mode: 'observe_only',
        mutations_allowed: false,
        hooks_allowed: false,
        grants_readiness: false,
        authority_boundary: 'Read-only Preview mode always remains observe_only.',
        policy: { repo_id: rid, environment: 'default', mode: 'observe_only', kill_switch_active: false, hooks_paused: false },
      };
    },

    async fetchDeliveryAdapters() {
      return {
        schema_version: 'darkmatter.delivery_policy.v1',
        grants_readiness: false,
        total: 4,
        adapters: [
          { id: 'github_actions', display_name: 'GitHub Actions', supports_plan: true, supports_execute: true, supports_rollback: true },
          { id: 'buildkite', display_name: 'Buildkite', supports_plan: true, supports_execute: true, supports_rollback: true },
          { id: 'argocd', display_name: 'Argo CD', supports_plan: true, supports_execute: true, supports_rollback: true },
          { id: 'terraform_cli', display_name: 'Terraform / OpenTofu', supports_plan: true, supports_execute: true, supports_rollback: true },
        ],
      };
    },

    async fetchDeliveryReceipts() {
      return {
        schema_version: 'darkmatter.delivery_policy.v1',
        grants_readiness: false,
        chain_valid: true,
        total: 0,
        receipts: [],
      };
    },

    async fetchDiscoveryIllumination({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      return {
        schema_version: 'darkmatter.discovery_illumination.v1',
        read_only: true,
        grants_readiness: false,
        zero_egress: true,
        zero_yaml_required: true,
        remote_view_read_only: true,
        authority_boundary: PREVIEW_DISCLOSURE_LABEL,
        observed_at: head.timestamp,
        compute_ms: 4.2,
        repository: rid,
        anchor: { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref' },
        total_committed_files: 74,
        languages: [
          { language: 'Rust', file_count: 48, bytes: 221500 },
          { language: 'Go', file_count: 20, bytes: 88100 },
          { language: 'JavaScript', file_count: 12, bytes: 69200 },
        ],
        iac_stacks: [
          { kind: 'terraform', label: 'Terraform', category: 'iac', count: 1, sample_paths: ['infra/gateway.tf'] },
          { kind: 'kubernetes', label: 'Kubernetes', category: 'container', count: 1, sample_paths: ['deploy/planner-deployment.yaml'] },
          { kind: 'github_actions', label: 'GitHub Actions', category: 'ci', count: 1, sample_paths: ['.github/workflows/conformance.yml'] },
        ],
        ci_pipelines: {
          workflow_count: 1,
          workflows: ['.github/workflows/conformance.yml'],
          exact_head_receipts: 1,
          stale_behind_head_count: 1,
          status: 'observed',
        },
        migration_count: 0,
        migration_samples: [],
        cbom_posture: {
          status: 'observed',
          algorithms: ['SHA-256'],
          weak_findings: 0,
          quantum_safe_count: 1,
          total_signals: 1,
        },
        secret_key_references: ['iac_secret_ref:aws_kms_key@infra/gateway.tf'],
        decapod_governance: {
          initialized: true,
          has_config_toml: true,
          has_governance_json: true,
          has_living_specs: true,
          spec_count: 2,
          has_sqlite_store: false,
          readiness_status: 'initialized',
          cli_handoff: '',
          explanation: 'Deterministic non-customer reference architecture with sample governance and SDLC illumination.',
        },
        recommended_connectors: [
          {
            connector_id: 'aws',
            display_name: 'AWS Cloud Infra',
            category: 'cloud_infra',
            reason: 'AWS infrastructure resources detected in IaC.',
            detected_evidence: ['infra/gateway.tf'],
            health: 'disabled',
            configured: false,
            enabled: false,
            credential_slots: ['AWS_ACCESS_KEY_ID'],
            zero_secret_values: true,
            grants_readiness: false,
          },
          {
            connector_id: 'github_actions',
            display_name: 'GitHub Actions',
            category: 'ci_pipeline',
            reason: 'GitHub Actions workflows detected in committed tree.',
            detected_evidence: ['.github/workflows/conformance.yml'],
            health: 'disabled',
            configured: false,
            enabled: false,
            credential_slots: ['GITHUB_TOKEN'],
            zero_secret_values: true,
            grants_readiness: false,
          },
        ],
        delivery_policy: {
          effective_mode: 'observe_only',
          mutations_allowed: false,
          hooks_allowed: false,
          adapter_count: 4,
        },
      };
    },

    async fetchPRWorkbench({ repoId, base = '', candidate = '', disposition = 'Approve' } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const prev = PREVIEW_COMMITS[Math.max(0, PREVIEW_COMMITS.length - 2)] || head;
      const cleanDisp = ['Approve', 'RequestRevision', 'Escalate'].includes(String(disposition || ''))
        ? String(disposition)
        : 'Approve';
      const candSha = String(candidate || head.sha);
      const baseSha = String(base || prev.sha);
      const specHash = 'sha256:6b8e3d9f1a4c2e708b5f0a112233445566778899aabbccddeeff001122334455';
      const baseSpecHash = 'sha256:1a2b3c4d5e6f708192a3b4c5d6e7f809102132435465768798a9bacbdcedfe01';
      return {
        schema_version: 'darkmatter.pr_workbench.v1',
        generated_at: head.timestamp,
        read_only: true,
        grants_readiness: false,
        remote_view_read_only: true,
        authority_boundary: 'Read-only Preview evidence workbench (grants_readiness=false, bypasses_decapod_validate=false).',
        repository: rid,
        diff_status: 'observed',
        base_anchor: {
          repo_id: rid,
          commit_sha: baseSha,
          tree_sha: prev.tree_sha || '2222222222222222222222222222222222222222',
          hash_alg: baseSha.length === 64 ? 'sha256' : 'sha1',
          branch: 'main',
          tag: 'v0.4.9-ref',
          ref_label: 'main',
        },
        candidate_anchor: {
          repo_id: rid,
          commit_sha: candSha,
          tree_sha: head.tree_sha || '1111111111111111111111111111111111111111',
          hash_alg: candSha.length === 64 ? 'sha256' : 'sha1',
          branch: 'agent/preview/workbench-candidate',
          tag: 'v0.5.0-ref',
          ref_label: 'HEAD',
        },
        blast_radius: {
          touched_files: rid === 'ref-telemetry-mesh'
            ? [
                { path: 'pkg/ingest/router.go', component_id: 'pkg/ingest', additions: 42, deletions: 8, category: 'source' },
                { path: 'infra/telemetry.tf', component_id: 'pkg/policy', additions: 14, deletions: 2, category: 'iac' },
                { path: 'migrations/0014_add_session_idx.sql', component_id: 'pkg/store', additions: 6, deletions: 0, category: 'migration' },
                { path: '.decapod/managed/specs/INTERFACES.md', component_id: 'pkg/policy', additions: 22, deletions: 4, category: 'living_spec' },
              ]
            : [
                { path: 'api/gateway/router.go', component_id: 'api/gateway', additions: 48, deletions: 12, category: 'source' },
                { path: 'infra/gateway.tf', component_id: 'api/contracts', additions: 14, deletions: 2, category: 'iac' },
                { path: 'migrations/0014_add_session_idx.sql', component_id: 'kernel/ledger', additions: 6, deletions: 0, category: 'migration' },
                { path: '.decapod/managed/specs/INTERFACES.md', component_id: 'specs/architecture', additions: 22, deletions: 4, category: 'living_spec' },
              ],
          touched_components: rid === 'ref-telemetry-mesh'
            ? ['pkg/ingest', 'pkg/policy', 'pkg/store']
            : ['api/contracts', 'api/gateway', 'kernel/ledger', 'specs/architecture'],
          transitive_callers: rid === 'ref-telemetry-mesh'
            ? ['pkg/relay']
            : ['surface/canvas', 'surface/inspector'],
          transitive_callees: rid === 'ref-telemetry-mesh'
            ? ['pkg/normalize', 'pkg/verify']
            : ['domain/planner', 'kernel/policy'],
          affected_iac_stacks: ['infra/gateway.tf', '.github/workflows/conformance.yml'],
          affected_migrations: [
            {
              path: 'migrations/0014_add_session_idx.sql',
              component_id: rid === 'ref-telemetry-mesh' ? 'pkg/store' : 'kernel/ledger',
              classification: 'additive_safe',
              reason: 'Additive index migration without destructive DDL or table lock.',
            },
          ],
          trajectory_coverage: {
            run_id: 'preview_run_w3a',
            observed: true,
            inspected_files: rid === 'ref-telemetry-mesh'
              ? ['pkg/ingest/router.go', 'infra/telemetry.tf', '.decapod/managed/specs/INTERFACES.md']
              : ['api/gateway/router.go', 'infra/gateway.tf', '.decapod/managed/specs/INTERFACES.md'],
            modified_files: rid === 'ref-telemetry-mesh'
              ? ['pkg/ingest/router.go', 'infra/telemetry.tf', 'migrations/0014_add_session_idx.sql', '.decapod/managed/specs/INTERFACES.md']
              : ['api/gateway/router.go', 'infra/gateway.tf', 'migrations/0014_add_session_idx.sql', '.decapod/managed/specs/INTERFACES.md'],
            modified_without_inspection: ['migrations/0014_add_session_idx.sql'],
            proof_status: 'partial',
            shortcut_risk_signals: [],
            unresolved_assumptions: ['Verify production rollout stage alignment before merge'],
          },
          total_additions: 90,
          total_deletions: 18,
          graph_coverage_status: 'observed',
        },
        living_specs: {
          spec_material_hash: specHash,
          base_spec_material_hash: baseSpecHash,
          material_changed: true,
          fingerprint_only_risk: false,
          spec_files: [
            { path: '.decapod/managed/specs/INTERFACES.md', changed: true, material_prose_changed: true, additions: 22, deletions: 4 },
            { path: '.decapod/managed/specs/ARCHITECTURE.md', changed: false, material_prose_changed: false, additions: 0, deletions: 0 },
          ],
        },
        proof_checklist: {
          applicable_verified: 3,
          applicable_total: 4,
          posture: 'stale_behind_head',
          candidate_match: false,
          receipt_id: 'val_preview_stale_1',
          receipt_candidate_sha: baseSha,
          stale_count: 1,
          wrong_candidate_count: 0,
          contradicted_count: 0,
          missing_binding_count: 0,
          blockers: ['stale_receipt_behind_candidate', 'unresolved_assumptions'],
          cbom_weak_findings: 0,
          secret_key_slots_count: 1,
          grants_readiness: false,
        },
        review_disposition: {
          supported_dispositions: ['Approve', 'RequestRevision', 'Escalate'],
          selected_disposition: cleanDisp,
          binding_digest_sha256: `sha256:${cleanDisp.toLowerCase()}0123456789abcdef0123456789abcdef0123456789abcdef`,
          bound_commit_sha: candSha,
          bound_tree_sha: head.tree_sha || '1111111111111111111111111111111111111111',
          bound_branch: 'agent/preview/workbench-candidate',
          bound_spec_material_hash: specHash,
          read_only_preview: true,
          remote_view_read_only: true,
          can_submit_via_amnion: false,
          approval_blocked_reasons: ['remote_view_read_only', 'stale_receipt_behind_candidate'],
          bypasses_decapod_validate: false,
          grants_readiness: false,
        },
        compute_ms: 3.1,
      };
    },

    async fetchFleetConstellation({ group = '' } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const prev = PREVIEW_COMMITS[Math.max(0, PREVIEW_COMMITS.length - 2)] || head;
      const allRepos = [
        {
          repo_id: 'reference-kernel',
          name: 'reference-kernel',
          org_id: 'reference-org',
          group_ids: ['core-platform'],
          role: 'kernel',
          anchor: { repo_id: 'reference-kernel', commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.193.0' },
          parity_source: 'hosted_cloud',
          freshness: 'live',
          validation_tier: 'verified_current',
          applicable_verified: 8,
          applicable_total: 8,
          iac_drift_state: 'aligned',
          iac_locations_count: 3,
          runtime_alert_count: 0,
          cbom_weak_count: 0,
          blind_spot_count: 0,
          blind_spots: [],
          active_agent_count: 2,
          active_lease_count: 2,
          open_tasks_count: 3,
          blocked_tasks_count: 0,
          convergence_ceiling: 'aligned',
          grants_readiness: false,
        },
        {
          repo_id: 'reference-gateway',
          name: 'reference-gateway',
          org_id: 'reference-org',
          group_ids: ['core-platform'],
          role: 'control_plane',
          anchor: { repo_id: 'reference-gateway', commit_sha: prev.sha, hash_alg: 'sha1', branch: 'release/1.4', tag: 'v1.4.2' },
          parity_source: 'hosted_cloud',
          freshness: 'stale',
          validation_tier: 'stale_behind_head',
          applicable_verified: 5,
          applicable_total: 6,
          iac_drift_state: 'drifted_behind',
          iac_locations_count: 4,
          runtime_alert_count: 1,
          cbom_weak_count: 1,
          blind_spot_count: 0,
          blind_spots: [],
          active_agent_count: 1,
          active_lease_count: 1,
          open_tasks_count: 4,
          blocked_tasks_count: 1,
          convergence_ceiling: 'drifted_behind',
          grants_readiness: false,
        },
        {
          repo_id: 'reference-billing',
          name: 'reference-billing',
          org_id: 'reference-org',
          group_ids: ['core-platform'],
          role: 'data_plane',
          anchor: { repo_id: 'reference-billing', commit_sha: '9999999999999999999999999999999999999999', hash_alg: 'sha1', branch: 'main', tag: '' },
          parity_source: 'hosted_cloud',
          freshness: 'unobserved',
          validation_tier: 'unobserved',
          applicable_verified: null,
          applicable_total: null,
          iac_drift_state: 'unobserved',
          iac_locations_count: null,
          runtime_alert_count: null,
          cbom_weak_count: null,
          blind_spot_count: 4,
          blind_spots: ['unobserved_proof_denominator', 'unobserved_iac_surface', 'unobserved_runtime_alerts', 'unobserved_cbom_posture'],
          active_agent_count: 0,
          active_lease_count: 0,
          open_tasks_count: 2,
          blocked_tasks_count: 0,
          convergence_ceiling: 'unobserved',
          grants_readiness: false,
        },
      ];
      const ribbons = [
        {
          ribbon_id: 'rib_ref_1',
          group_id: 'core-platform',
          from_repo_id: 'reference-gateway',
          to_repo_id: 'reference-kernel',
          kind: 'contract',
          contract_name: 'governance.receipt.v1',
          convergence_state: 'drifted_behind',
          declared_constraint: '^0.193.0',
          locked_version: 'v0.191.0',
          target_head_version: 'v0.193.0',
          drift_summary: 'governance.receipt.v1 drifted behind target (locked v0.191.0 vs target v0.193.0)',
          boundary_component: 'src/gateway',
          consumer_provenance: { repo_id: 'reference-gateway', head_sha: prev.sha, file: 'Cargo.toml', line: 18 },
          provider_provenance: { repo_id: 'reference-kernel', head_sha: head.sha, file: 'Cargo.toml', line: 3 },
          provenance_source: 'federation_manifest',
        },
        {
          ribbon_id: 'rib_ref_2',
          group_id: 'core-platform',
          from_repo_id: 'reference-billing',
          to_repo_id: 'reference-gateway',
          kind: 'runtime',
          contract_name: 'settlement.rpc.v1',
          convergence_state: 'unverified',
          declared_constraint: 'v1',
          locked_version: '',
          target_head_version: 'v1.4.2',
          drift_summary: 'settlement.rpc.v1 contract edge unverified',
          boundary_component: 'src/ledger',
          provenance_source: 'federation_manifest',
        },
      ];
      const matrix = {
        schema_version: 'darkmatter.convergence_matrix.v1',
        generated_at: head.timestamp,
        read_only: true,
        grants_readiness: false,
        atomic_global_snapshot: false,
        disclosure: 'Non-atomic company constellation (atomic_global_snapshot=false). Per-repo anchors remain independent.',
        group_id: group || 'core-platform',
        overall_ceiling_state: 'drifted_behind',
        columns: [
          { column_id: 'release_anchor', label: 'Release Tag / Branch', category: 'release_tag', ceiling_state: 'aligned' },
          { column_id: 'validation_proof', label: 'Validation Proof', category: 'rollout_stage', ceiling_state: 'drifted_behind' },
          { column_id: 'iac_posture', label: 'IaC & Deploy Drift', category: 'iac_module', ceiling_state: 'drifted_behind' },
          { column_id: 'contract:governance.receipt.v1', label: 'governance.receipt.v1', category: 'contract', ceiling_state: 'drifted_behind' },
        ],
        rows: [
          {
            repo_id: 'reference-kernel',
            name: 'reference-kernel',
            anchor: allRepos[0].anchor,
            row_ceiling_state: 'aligned',
            unobserved_count: 0,
            applicable_verified: 8,
            applicable_total: 8,
            cells: [
              { column_id: 'release_anchor', convergence_state: 'aligned', version_or_tag: 'v0.193.0', detail: head.sha.slice(0, 8), unobserved: false },
              { column_id: 'validation_proof', convergence_state: 'aligned', version_or_tag: '8/8', detail: 'verified_current', unobserved: false },
              { column_id: 'iac_posture', convergence_state: 'aligned', version_or_tag: 'aligned', detail: '3 resources', unobserved: false },
              { column_id: 'contract:governance.receipt.v1', convergence_state: 'aligned', version_or_tag: 'v0.193.0', detail: 'provider', unobserved: false },
            ],
          },
          {
            repo_id: 'reference-gateway',
            name: 'reference-gateway',
            anchor: allRepos[1].anchor,
            row_ceiling_state: 'drifted_behind',
            unobserved_count: 0,
            applicable_verified: 5,
            applicable_total: 6,
            cells: [
              { column_id: 'release_anchor', convergence_state: 'aligned', version_or_tag: 'v1.4.2', detail: prev.sha.slice(0, 8), unobserved: false },
              { column_id: 'validation_proof', convergence_state: 'drifted_behind', version_or_tag: '5/6', detail: 'stale_behind_head', unobserved: false },
              { column_id: 'iac_posture', convergence_state: 'drifted_behind', version_or_tag: 'drifted_behind', detail: '4 resources (drifted)', unobserved: false },
              { column_id: 'contract:governance.receipt.v1', convergence_state: 'drifted_behind', version_or_tag: 'v0.191.0', expected_version: 'v0.193.0', provenance_file: 'Cargo.toml', provenance_line: 18, boundary_component: 'src/gateway', detail: 'drifted behind', unobserved: false },
            ],
          },
          {
            repo_id: 'reference-billing',
            name: 'reference-billing',
            anchor: allRepos[2].anchor,
            row_ceiling_state: 'unobserved',
            unobserved_count: 3,
            applicable_verified: null,
            applicable_total: null,
            cells: [
              { column_id: 'release_anchor', convergence_state: 'aligned', version_or_tag: 'main', detail: '99999999', unobserved: false },
              { column_id: 'validation_proof', convergence_state: 'unobserved', version_or_tag: 'unobserved', detail: 'unobserved', unobserved: true },
              { column_id: 'iac_posture', convergence_state: 'unobserved', version_or_tag: 'unobserved', detail: 'unobserved', unobserved: true },
              { column_id: 'contract:governance.receipt.v1', convergence_state: 'unobserved', version_or_tag: '', detail: 'not participating', unobserved: true },
            ],
          },
        ],
      };
      return {
        schema_version: 'darkmatter.fleet_constellation.v1',
        generated_at: head.timestamp,
        read_only: true,
        grants_readiness: false,
        atomic_global_snapshot: false,
        non_atomic_disclosure: 'Non-atomic company constellation: each repository is observed independently at its own (repo_id, commit_sha, hash_alg, branch, tag) watermark (atomic_global_snapshot=false).',
        parity_surface: 'hosted_cloud',
        remote_view_read_only: true,
        single_repo_scoped: false,
        active_group_id: group || 'core-platform',
        groups: [
          {
            id: 'core-platform',
            name: 'Core Platform Stack',
            kind: 'platform',
            org_id: 'reference-org',
            release_train: 'train-2026.12',
            rollout_stages: ['canary', 'staging', 'prod'],
            repo_ids: ['reference-kernel', 'reference-gateway', 'reference-billing'],
            ribbon_count: ribbons.length,
            ceiling_state: 'drifted_behind',
            source: 'manifest',
          },
        ],
        repos: allRepos,
        ribbons,
        release_train_matrix: matrix,
        fleet_overlays: [
          {
            overlay_id: 'validation_readiness',
            label: 'Validation / CI Readiness',
            null_never_zero: true,
            grants_readiness: false,
            observed_count: 2,
            unobserved_count: 1,
            values: [
              { repo_id: 'reference-kernel', value: 1, status: 'observed', label: '8/8 (verified_current)', denominator: '8/8' },
              { repo_id: 'reference-gateway', value: 0.833, status: 'stale', label: '5/6 (stale_behind_head)', denominator: '5/6' },
              { repo_id: 'reference-billing', value: null, status: 'unobserved', label: 'unobserved' },
            ],
          },
          {
            overlay_id: 'iac_deploy_drift',
            label: 'IaC & Deploy Drift',
            null_never_zero: true,
            grants_readiness: false,
            observed_count: 2,
            unobserved_count: 1,
            values: [
              { repo_id: 'reference-kernel', value: 0, status: 'observed', label: 'aligned (3 IaC)' },
              { repo_id: 'reference-gateway', value: 1, status: 'stale', label: 'drifted_behind (4 IaC)' },
              { repo_id: 'reference-billing', value: null, status: 'unobserved', label: 'unobserved' },
            ],
          },
          {
            overlay_id: 'runtime_alert_heat',
            label: 'Runtime / Alert Heat',
            null_never_zero: true,
            grants_readiness: false,
            observed_count: 2,
            unobserved_count: 1,
            values: [
              { repo_id: 'reference-kernel', value: 0, status: 'observed', label: '0 alerts' },
              { repo_id: 'reference-gateway', value: 1, status: 'degraded', label: '1 alerts' },
              { repo_id: 'reference-billing', value: null, status: 'unobserved', label: 'unobserved' },
            ],
          },
          {
            overlay_id: 'secret_cbom_hygiene',
            label: 'Secret-Rotation & CBOM Hygiene',
            null_never_zero: true,
            grants_readiness: false,
            observed_count: 2,
            unobserved_count: 1,
            values: [
              { repo_id: 'reference-kernel', value: 0, status: 'observed', label: '0 weak crypto' },
              { repo_id: 'reference-gateway', value: 1, status: 'degraded', label: '1 weak crypto' },
              { repo_id: 'reference-billing', value: null, status: 'unobserved', label: 'unobserved' },
            ],
          },
          {
            overlay_id: 'blind_spot_null_never_zero',
            label: 'Blind-Spot Overlay (null_never_zero)',
            null_never_zero: true,
            grants_readiness: false,
            observed_count: 3,
            unobserved_count: 0,
            values: [
              { repo_id: 'reference-kernel', value: 0, status: 'observed', label: '0 blind spots' },
              { repo_id: 'reference-gateway', value: 0, status: 'observed', label: '0 blind spots' },
              { repo_id: 'reference-billing', value: 4, status: 'degraded', label: '4 blind spots' },
            ],
          },
        ],
        agent_fleet_overlay: allRepos.map((r) => ({
          repo_id: r.repo_id,
          anchor: r.anchor,
          active_agent_count: r.active_agent_count,
          active_lease_count: r.active_lease_count,
          open_tasks_count: r.open_tasks_count,
          blocked_tasks: r.blocked_tasks_count,
          validation_tier: r.validation_tier,
        })),
        summary: {
          groups_total: 1,
          repos_total: 3,
          ribbons_total: 2,
          aligned_ribbons: 0,
          drifted_ribbons: 1,
          incompatible_ribbons: 0,
          unverified_ribbons: 1,
          repos_with_verified_proofs: 1,
          repos_unobserved: 1,
          active_agents_total: 3,
          overall_ceiling_state: 'drifted_behind',
        },
        compute_ms: 2.4,
      };
    },

    async fetchConvergenceMatrix(opts = {}) {
      const fleet = await this.fetchFleetConstellation(opts);
      return fleet.release_train_matrix;
    },

    async fetchFleetBlastRadius({ repoId = 'reference-kernel', contract = '' } = {}) {
      const fleet = await this.fetchFleetConstellation({});
      const seed = fleet.repos.find((r) => r.repo_id === repoId) || fleet.repos[0];
      return {
        schema_version: 'darkmatter.fleet_blast_radius.v1',
        generated_at: fleet.generated_at,
        read_only: true,
        grants_readiness: false,
        atomic_global_snapshot: false,
        disclosure: fleet.non_atomic_disclosure,
        seed_repo_id: seed.repo_id,
        seed_contract: contract,
        seed_anchor: seed.anchor,
        affected_repos: [
          {
            repo_id: 'reference-gateway',
            direction: 'downstream_consumer',
            hop_distance: 1,
            via_contract: 'governance.receipt.v1',
            via_ribbon_id: 'rib_ref_1',
            convergence_state: 'drifted_behind',
            anchor: fleet.repos[1].anchor,
            boundary_component: 'src/gateway',
          },
        ],
        total_affected_repos: 1,
        worst_convergence: 'drifted_behind',
      };
    },


    async fetchSecurityLens({ repoId = '', purl = '', cve = '' } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref' };
      let pkgs = [
        {
          purl: 'pkg:golang/example.invalid/tls-edge@v1.4.0',
          ecosystem: 'golang',
          name: 'example.invalid/tls-edge',
          version: 'v1.4.0',
          direct: true,
          manifest_path: 'go.mod',
          component_id: 'api/gateway',
          provenance_tier: 'staging_running_vulnerable',
          cve_status: 'matched_advisory',
          advisory_ids: ['CVE-2026-0001'],
        },
        {
          purl: 'pkg:golang/example.invalid/dev-harness@v0.9.1',
          ecosystem: 'golang',
          name: 'example.invalid/dev-harness',
          version: 'v0.9.1',
          direct: false,
          manifest_path: 'go.mod',
          component_id: 'domain/planner',
          provenance_tier: 'dev_only_transitive',
          cve_status: 'vex_not_reachable',
          advisory_ids: ['CVE-2026-0002'],
        },
      ];
      if (purl) {
        const lp = String(purl).toLowerCase();
        pkgs = pkgs.filter((p) => p.purl.toLowerCase().includes(lp));
      }
      if (cve) {
        const lc = String(cve).toLowerCase();
        pkgs = pkgs.filter((p) => p.advisory_ids.some((id) => id.toLowerCase().includes(lc)));
      }
      return {
        schema_version: 'darkmatter.security_lens.v1',
        generated_at: head.timestamp,
        read_only: true,
        grants_readiness: false,
        zero_secret_values: true,
        remote_view_read_only: true,
        authority_boundary: 'Darkmatter Security Lenses emit strictly read-only metadata projections (grants_readiness=false, zero_secret_values=true).',
        repository: rid,
        anchor,
        secret_topology: {
          schema_version: 'darkmatter.secret_topology.v1',
          zero_secret_values: true,
          status: 'observed',
          stores: [
            { store_id: 'store:vault', provider: 'vault', name: 'Vault Metadata Store', health: 'active_fresh', slot_count: 2, zero_values_only: true },
          ],
          bindings: [
            {
              binding_id: 'slot:vault:SIGNING_KEY_SLOT',
              slot_name: 'SIGNING_KEY_SLOT',
              store_provider: 'vault',
              component_id: 'api/gateway',
              source_path: 'infra/secrets.tf',
              line: 12,
              environments: ['staging', 'prod'],
              principals: ['spiffe://ref.internal/ns/prod/sa/gateway'],
              workloads: ['gateway-worker'],
              rotation_state: 'expiring_soon',
              scope_posture: 'over_scoped',
              blast_radius_count: 3,
              zero_plaintext_held: true,
              anchor,
            },
            {
              binding_id: 'slot:vault:AUDIT_READER_SLOT',
              slot_name: 'AUDIT_READER_SLOT',
              store_provider: 'vault',
              component_id: 'kernel/ledger',
              source_path: 'infra/secrets.tf',
              line: 26,
              environments: ['staging'],
              principals: ['spiffe://ref.internal/ns/staging/sa/audit'],
              workloads: ['audit-reader'],
              rotation_state: 'healthy',
              scope_posture: 'missing_in_target',
              blast_radius_count: 2,
              zero_plaintext_held: true,
              anchor,
            },
          ],
          edges: [
            { from_id: 'slot:vault:SIGNING_KEY_SLOT', to_id: 'store:vault', relation: 'stored_in' },
          ],
          summary: {
            stores_count: 1,
            slots_count: 2,
            principals_count: 2,
            over_scoped_count: 1,
            missing_in_target_count: 1,
            rotation_at_risk_count: 1,
            unobserved_rotation_count: 0,
          },
        },
        cbom_frontier: {
          schema_version: 'decapod.cbom.v1',
          status: 'observed',
          entries: [
            {
              id: 'cbom:ml-kem:api/gateway/tls.go:18',
              algorithm: 'X25519MLKEM768',
              category: 'pqc_kem',
              fips_standard: 'FIPS-203',
              migration_tier: 'hybrid_pq',
              quantum_safe: true,
              severity: 'info',
              component_id: 'api/gateway',
              path: 'api/gateway/tls.go',
              line: 18,
              anchor,
            },
            {
              id: 'cbom:ml-dsa:kernel/policy/sign.go:42',
              algorithm: 'ML-DSA-65',
              category: 'pqc_sig',
              fips_standard: 'FIPS-204',
              migration_tier: 'pq_migrated',
              quantum_safe: true,
              severity: 'info',
              component_id: 'kernel/policy',
              path: 'kernel/policy/sign.go',
              line: 42,
              anchor,
            },
            {
              id: 'cbom:rsa:api/gateway/legacy_jwt.go:9',
              algorithm: 'RSA',
              category: 'asymmetric',
              migration_tier: 'classical_hndl_risk',
              target_algorithm: 'ML-DSA-65 (FIPS-204)',
              hndl_exposure: true,
              quantum_safe: false,
              severity: 'medium',
              component_id: 'api/gateway',
              path: 'api/gateway/legacy_jwt.go',
              line: 9,
              anchor,
            },
          ],
          summary: {
            pq_ready_count: 2,
            hybrid_pq_count: 1,
            symmetric_safe_count: 0,
            classical_hndl_risk_count: 1,
            weak_deprecated_count: 0,
            total_crypto_assets: 3,
            hndl_sensitive_workloads: 1,
            fips_203_mlkem_detected: 1,
            fips_204_mldsa_detected: 1,
            fips_205_slhdsa_detected: 0,
          },
        },
        supply_chain: {
          status: 'partial_unobserved',
          query_purl: purl,
          query_cve: cve,
          cve_feed_status: 'fixture_advisory',
          six_hop_chain: [
            { hop_index: 1, stage: 'commit', status: 'observed', digest_or_id: head.sha, source: 'sha1', detail: 'Anchored HEAD commit' },
            { hop_index: 2, stage: 'sbom', status: 'observed', digest_or_id: 'sbom-ref-cdx', source: 'sbom.cdx.json', detail: 'CycloneDX SBOM observed' },
            { hop_index: 3, stage: 'build_witness', status: 'observed', digest_or_id: 'bw-ref-01', source: 'local_receipts', detail: 'Exact-head build witness' },
            { hop_index: 4, stage: 'slsa_cosign', status: 'unobserved', detail: 'SLSA/Cosign attestation unobserved in reference preview' },
            { hop_index: 5, stage: 'artifact', status: 'observed', digest_or_id: 'sha256:ref11112222', source: 'registry.invalid/ref', detail: 'Artifact digest observed' },
            { hop_index: 6, stage: 'running_digest', status: 'unobserved', detail: 'Live runtime digest unobserved in offline preview' },
          ],
          observed_hops_count: 4,
          total_hops_count: 6,
          unobserved_gap_reasons: ['hop_4_slsa_cosign:unobserved', 'hop_6_running_digest:unobserved'],
          packages: pkgs,
          total_packages_observed: pkgs.length,
          tier_counts: {
            prod_running_vulnerable: 0,
            staging_running_vulnerable: 1,
            built_not_deployed: 0,
            dev_only_transitive: 1,
            vex_not_reachable: 0,
            patched_verified: 0,
            stale_unobserved: 0,
          },
        },
        data_lineage: {
          status: 'observed',
          assets: [
            {
              asset_id: 'sql_migration:migrations/0010_accounts.sql',
              kind: 'sql_migration',
              path: 'migrations/0010_accounts.sql',
              component_id: 'kernel/ledger',
              entities: ['accounts'],
              compatibility: 'additive_safe',
              compat_reason: 'Additive CREATE TABLE with RLS policy.',
              rls_posture: 'rls_enforced',
              pii_field_names: ['email'],
              consumer_components: ['api/gateway'],
              egress_boundary: 'internal_only',
              anchor,
            },
          ],
          total_schemas: 1,
          breaking_migrations: 0,
          rls_missing_count: 0,
          pii_schema_count: 1,
          zero_row_data_sampled: true,
        },
        compute_ms: 2.1,
      };
    },

    async fetchInquisitionCockpit({ repoId = '' } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref' };
      return {
        schema_version: 'darkmatter.inquisition_cockpit.v1',
        generated_at: head.timestamp,
        read_only: true,
        grants_readiness: false,
        remote_view_read_only: true,
        authority_boundary: 'Darkmatter Inquisition Cockpit is strictly read-only (grants_readiness=false); causal backtraces abstain as CauseUnknown on missing or contradicted evidence.',
        repository: rid,
        anchor,
        agent_fleet: {
          status: 'observed',
          active_agents_count: 2,
          total_agents_observed: 2,
          active_leases_count: 2,
          stale_capsules_count: 1,
          zero_transcript_handoff: true,
          beacons: [
            {
              agent_id: 'antigravity-ref',
              runtime_family: 'antigravity',
              status: 'active',
              current_task_id: 'ref-task-1',
              current_task_title: 'Verify gateway PQ TLS policy',
              workspace_branch: 'agent/antigravity/tls-policy',
              component_id: 'api/gateway',
              lease_generation: 4,
              capsule_staleness: 'fresh',
              zero_transcript: true,
              handoff_summary: 'Zero-transcript handoff scoped to api/gateway.',
              anchor,
            },
            {
              agent_id: 'claude-code-ref',
              runtime_family: 'claude_code',
              status: 'active',
              current_task_id: 'ref-task-2',
              current_task_title: 'Audit ledger RLS migration',
              workspace_branch: 'agent/claude/rls-check',
              component_id: 'api/gateway',
              lease_generation: 2,
              capsule_staleness: 'stale_behind_head',
              zero_transcript: true,
              handoff_summary: 'Zero-transcript handoff with stale context capsule behind HEAD.',
              anchor,
            },
          ],
          contention_arcs: [
            { from_agent_id: 'antigravity-ref', to_agent_id: 'claude-code-ref', component_id: 'api/gateway', reason: 'Concurrent active task leases on api/gateway', severity: 'medium' },
          ],
          fleet_disputes: [
            { dispute_id: 'dispute:ref:1', kind: 'contradictory_proof', summary: 'Gateway latency check passed locally but regressed in canary.', counterexample: 'local_p99=18ms vs canary_p99=240ms', involved_agents: ['antigravity-ref', 'claude-code-ref'], component_id: 'api/gateway', resolved: false },
          ],
        },
        incident_backtrace: {
          schema_version: 'decapod.incident-attribution.v1',
          attribution_verdict: 'CauseUnknown',
          cause_unknown: true,
          abstention_reason: 'Primary hypothesis is contradicted by exact-head verified proof while canary flag telemetry is missing; abstaining honestly as CauseUnknown.',
          firing_alerts_count: 1,
          hypotheses: [
            {
              hypothesis_id: 'hyp_ref_1',
              rank: 1,
              status: 'cause_unknown',
              title: 'Gateway p99 tail latency spike in staging',
              component_id: 'api/gateway',
              candidate_sha: head.sha,
              supporting_evidence: ['alert:slo_burn_gateway', 'runtime_deploy:gateway-staging'],
              contradicting_evidence: ['verified_proof:ref-rcpt-05 passed', 'missing_canary_flag_audit'],
              counterfactual_reach: 4,
              retracted: true,
              retraction_reason: 'Contradicted by verified proof and missing flag evidence.',
              trace_chain: [
                { stage_index: 1, stage_kind: 'alert', status: 'observed', subject_id: 'alert:slo_burn_gateway', detail: 'Gateway p99 elevated' },
                { stage_index: 2, stage_kind: 'service', status: 'observed', subject_id: 'api/gateway', detail: 'Correlated component api/gateway' },
                { stage_index: 3, stage_kind: 'deploy_iac_flag', status: 'observed', subject_id: 'deploy:gateway-staging', detail: 'Staging deploy observed' },
                { stage_index: 4, stage_kind: 'commit_ref', status: 'observed', subject_id: head.sha, detail: `Commit ${head.short_sha}` },
                { stage_index: 5, stage_kind: 'decision', status: 'unobserved', detail: 'No linked decision' },
                { stage_index: 6, stage_kind: 'broken_assumption', status: 'unobserved', detail: 'No broken assumption recorded' },
              ],
            },
          ],
          retracted_branches: [`hyp:1:${head.short_sha}`],
          counterfactual_only: true,
          mutates_repository: false,
        },
        worldlines: {
          status: 'observed',
          null_never_zero: true,
          neutral_reporting: true,
          zero_employee_surveillance: true,
          verification_points: [
            {
              commit_sha: head.sha,
              hash_alg: 'sha1',
              branch: 'main',
              tag: 'v0.5.0-ref',
              verified_checks_u64: 18,
              total_checks_u64: 18,
              flaky_retries_u64: 1,
              mutation_killed_u64: 94,
              mutation_total_u64: 100,
              p99_latency_ms_u64: 42,
              binary_size_bytes_u64: 14680064,
              contradictions_u64: 0,
            },
          ],
          dr_chaos_orbitals: [
            { orbital_id: 'dr:gateway:prod', target_service: 'gateway', environment: 'prod', freshness_state: 'verified_fresh', detail: 'Region failover drill verified', anchor },
            { orbital_id: 'dr:ledger:prod', target_service: 'ledger', environment: 'prod', freshness_state: 'stale_drill', detail: 'Restore drill > 90 days old', anchor },
            { orbital_id: 'dr:billing:staging', target_service: 'billing', environment: 'staging', freshness_state: 'unobserved', detail: 'DR telemetry unobserved', anchor },
          ],
          finops_points: [
            {
              commit_sha: head.sha,
              hash_alg: 'sha1',
              agent_tokens_u64: 184200,
              ci_compute_seconds_u64: 312,
              cloud_spend_micro_usd_u64: 42500000,
              cloud_spend_delta_micro_usd_i64: 1850000,
              verified_outcomes_u64: 6,
              cost_per_verified_outcome_micro_usd: 7083333,
              status: 'observed',
            },
          ],
        },
        aiml_pareto: {
          status: 'observed',
          silent_model_routing: false,
          auto_promotion_enabled: false,
          grants_readiness: false,
          non_optimality_disclosure: 'AI/ML Pareto points represent explicit tradeoffs among measured quality, latency, and cost; zero silent model routing and zero automatic promotion.',
          nodes: [
            { node_id: 'aiml:dataset:eval', stage: 'dataset', label: 'eval-corpus-v3', component_id: 'domain/planner', freshness: 'fresh', taint_flags: [], anchor },
            { node_id: 'aiml:vector_index:idx', stage: 'vector_index', label: 'arch-index', component_id: 'domain/planner', freshness: 'stale_index', taint_flags: ['index_behind_head'], anchor },
            { node_id: 'aiml:eval_cohort:c1', stage: 'eval_cohort', label: 'cohort-v1', component_id: 'domain/planner', freshness: 'fresh', taint_flags: [], anchor },
          ],
          edges: [
            { from_node_id: 'aiml:dataset:eval', to_node_id: 'aiml:vector_index:idx', kind: 'indexes' },
            { from_node_id: 'aiml:vector_index:idx', to_node_id: 'aiml:eval_cohort:c1', kind: 'taint_flow' },
          ],
          stale_index_warnings: ['arch-index vector index predates current HEAD'],
          pareto_points: [
            { candidate_id: 'cand_fast', label: 'Compact-Tier', quality_score_bps: 8400, latency_ms_u64: 180, cost_micro_usd_u64: 900, eval_cohort: 'cohort-v1', pareto_optimal: true, dominated_by: [] },
            { candidate_id: 'cand_deep', label: 'Reasoning-Tier', quality_score_bps: 9550, latency_ms_u64: 640, cost_micro_usd_u64: 4200, eval_cohort: 'cohort-v1', pareto_optimal: true, dominated_by: [] },
          ],
        },
        compute_ms: 2.3,
      };
    },

    async fetchSteeringOverview({ repoId = '', env = 'prod' } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const prev = PREVIEW_COMMITS[Math.max(0, PREVIEW_COMMITS.length - 2)] || head;
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref' };
      return {
        schema_version: 'darkmatter.delivery_steering.v1',
        generated_at: head.timestamp,
        read_only: true,
        selection_is_context_only: true,
        mutating_action_executed: false,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        remote_view_read_only: true,
        authority_boundary: 'Darkmatter delivery steering is strictly read-only (SelectionIsContextOnly=true, MutatingActionExecuted=false, grants_readiness=false, bypasses_decapod_validate=false).',
        repository: rid,
        anchor,
        intervention_preview: {
          effective_mode: 'observe_only',
          mutations_allowed: false,
          hooks_allowed: false,
          kill_switch_active: false,
          hooks_paused: false,
          adapter_count: 8,
          receipt_chain_valid: true,
          receipts_total: 0,
          grants_readiness: false,
          bypasses_decapod_validate: false,
          selection_is_context_only: true,
          mutating_action_executed: false,
          candidates: [
            {
              intervention_id: 'intv:ref:canary_rollback',
              kind: 'rollback_canary',
              title: 'Preview rollback of staging canary to last verified commit',
              environment: env || 'prod',
              delivery_policy_mode: 'observe_only',
              kill_switch_active: false,
              hooks_paused: false,
              candidate_sha: head.sha,
              last_verified_sha: prev.sha,
              affected_repos: [rid],
              affected_components: ['api/gateway'],
              counterfactual_summary: 'Counterfactual blast radius confined to api/gateway; zero mutations executed in observe_only.',
              continue_observing_option: 'Continue Observing: keep observe_only active with zero delivery mutations.',
              routed_via: 'fresh_governed_intent -> amnion -> action.admit -> execute_confined -> reconcile',
              grants_readiness: false,
              bypasses_decapod_validate: false,
              selection_is_context_only: true,
              mutating_action_executed: false,
            },
            {
              intervention_id: 'intv:continue_observing',
              kind: 'continue_observing',
              title: 'Continue Observing (Zero Mutation)',
              environment: env || 'prod',
              delivery_policy_mode: 'observe_only',
              candidate_sha: head.sha,
              last_verified_sha: prev.sha,
              affected_repos: [rid],
              affected_components: [],
              counterfactual_summary: 'Zero-mutation baseline option.',
              continue_observing_option: 'Active baseline: zero state changes.',
              routed_via: 'fresh_governed_intent -> amnion -> action.admit -> execute_confined -> reconcile',
              grants_readiness: false,
              bypasses_decapod_validate: false,
              selection_is_context_only: true,
              mutating_action_executed: false,
            },
          ],
        },
        amnion_loop: {
          schema_version: 'darkmatter.fleet_initiative_draft.v1',
          initiative_id: 'init_ref_wave3b',
          title: 'Reference Compliance & PQ Migration Loop',
          target_repos: [rid],
          todo_drafts: [
            {
              draft_id: 'draft_ref_cbom',
              finding_kind: 'compliance_gap',
              title: 'Close ISO27001-A.8.24 PQ migration gap on api/gateway',
              priority: 'medium',
              scope: 'api/gateway',
              ref: 'compliance:ISO27001-A.8.24',
              tags: ['compliance', 'iso-27001', 'pqc'],
              repo_id: rid,
              commit_sha: head.sha,
              handoff_prompt: `Investigate ISO27001-A.8.24 in api/gateway at ${head.short_sha} with zero transcript replay.`,
              zero_transcript: true,
              can_queue_local: false,
            },
          ],
          zero_transcript: true,
          can_dispatch_local: false,
          overseer_read_only_notice: 'Strictly read-only preview for remote viewers and Overseers.',
          mutating_action_executed: false,
        },
        compliance_room: {
          pack_schema: 'decapod.compliance_pack.v1',
          merkle_root_sha256: 'a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90',
          pack_digest_sha256: 'f0e1d2c3b4a5968778695a4b3c2d1e0ff0e1d2c3b4a5968778695a4b3c2d1e0f',
          offline_verifiable: true,
          leaf_count: 5,
          frameworks: ['DORA', 'EU-AI-Act', 'HIPAA', 'ISO-27001', 'SOC2'],
          verdict_counts: { satisfied: 3, partial: 1, unsatisfied: 0, unobserved: 1, not_applicable: 0, total: 5 },
          controls: [
            { control_id: 'SOC2-CC8.1', framework: 'SOC2', title: 'Authorized Commit-Anchored Change Verification', verdict: 'Satisfied', evidence_refs: ['rcpt:ref-rcpt-05'], merkle_leaf_sha256: '1111111111111111', merkle_proof_path: [] },
            { control_id: 'ISO27001-A.8.24', framework: 'ISO-27001', title: 'Cryptographic Inventory & PQ Migration', verdict: 'Partial', evidence_refs: ['cbom:ref_v1'], gap_summary: '1 RSA endpoint pending ML-DSA migration.', gap_todo_ref: 'compliance:ISO27001-A.8.24', merkle_leaf_sha256: '2222222222222222', merkle_proof_path: [] },
            { control_id: 'HIPAA-164.312(a)', framework: 'HIPAA', title: 'Data Schema RLS & PII Boundary Isolation', verdict: 'Satisfied', evidence_refs: ['sql:rls_enforced'], merkle_leaf_sha256: '3333333333333333', merkle_proof_path: [] },
            { control_id: 'DORA-ART.11', framework: 'DORA', title: 'Operational Resilience & DR Readiness', verdict: 'Unobserved', evidence_refs: [], gap_summary: 'No recent chaos drill receipt observed.', gap_todo_ref: 'compliance:DORA-ART.11', merkle_leaf_sha256: '4444444444444444', merkle_proof_path: [] },
            { control_id: 'EU-AI-ACT-ART.14', framework: 'EU-AI-Act', title: 'Human Oversight & Zero Silent Model Routing', verdict: 'Satisfied', evidence_refs: ['silent_model_routing:false'], merkle_leaf_sha256: '5555555555555555', merkle_proof_path: [] },
          ],
          anchor,
          grants_readiness: false,
        },
        executive_perspective: {
          zero_source_code_clutter: true,
          zero_employee_surveillance: true,
          grants_readiness: false,
          verified_outcomes: 6,
          total_tracked_outcomes: 7,
          active_prod_risk_count: 1,
          drift_count: 1,
          blind_spot_count: 1,
          compliance_satisfied_count: 3,
          compliance_total_count: 5,
          pq_cbom_ready_count: 2,
          pq_cbom_total_count: 3,
          unit_economics_status: 'observed',
          headline: 'Verified outcomes 6/7; compliance 3/5 satisfied; 1 active risk; 1 unobserved blind spot.',
          anchor,
        },
        compute_ms: 2.0,
      };
    },

    async fetchIdentityCockpit({ repoId = '', env = 'prod', principal = '' } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref' };
      const allPrincipals = [
        { principal_id: 'alice@ref.invalid', display_name: 'Alice Chen (Staff Security)', kind: 'human', org_id: 'reference-org', ou_path: '/reference-org/platform/security', teams: ['security-sre'], idp_source: 'okta', scim_status: 'active', active_lease_count: 1, over_privileged: false, scoped_repos: [rid] },
        { principal_id: 'antigravity-ref', display_name: 'Antigravity Autonomous Agent (NHI)', kind: 'non_human_agent', runtime_family: 'antigravity', org_id: 'reference-org', ou_path: '/reference-org/platform/nhi-agents', teams: ['autonomous-fleet'], idp_source: 'spiffe_broker', scim_status: 'active', delegated_by: 'alice@ref.invalid', active_lease_count: 1, over_privileged: false, scoped_repos: [rid] },
        { principal_id: 'bob-former@ref.invalid', display_name: 'Bob Former Contractor', kind: 'human', org_id: 'reference-org', ou_path: '/reference-org/contractors', teams: ['legacy-ops'], idp_source: 'okta', scim_status: 'revoked', active_lease_count: 0, over_privileged: true, scoped_repos: [rid] },
      ];
      const lp = String(principal || '').toLowerCase();
      const principals = lp ? allPrincipals.filter((p) => p.principal_id.toLowerCase().includes(lp)) : allPrincipals;
      return {
        schema_version: 'darkmatter.identity_cockpit.v1',
        generated_at: head.timestamp,
        read_only: true,
        grants_readiness: false,
        zero_plaintext_credentials: true,
        remote_view_read_only: true,
        per_viewer_scoped: true,
        scope_disclosure: 'Strictly read-only preview scoped to authorized reference repository; zero plaintext credentials or cross-tenant principals exposed.',
        authority_boundary: 'Darkmatter Enterprise Identity Cockpit is strictly read-only (grants_readiness=false, zero_plaintext_credentials=true); JIT approvals route exclusively through governance custody.',
        org_id: 'reference-org',
        repository: rid,
        anchor,
        federation: {
          status: 'observed',
          inbound_idps: [
            { source_id: 'idp:okta', provider: 'okta', display_name: 'Okta Workforce SSO + SCIM 2.0', protocols: ['OIDC', 'SAML 2.0', 'SCIM 2.0'], org_id: 'reference-org', sync_state: 'synced', scim_enabled: true, instant_revocation_supported: true, revoked_principals_count: 1 },
            { source_id: 'idp:entra', provider: 'entra_id', display_name: 'Microsoft Entra ID / Active Directory', protocols: ['OIDC', 'SCIM 2.0'], org_id: 'reference-org', sync_state: 'synced', scim_enabled: true, instant_revocation_supported: true, revoked_principals_count: 0 },
          ],
          outbound_leases: [
            { lease_id: 'lease:spiffe:nhi', principal_id: 'antigravity-ref', principal_kind: 'non_human_agent', org_id: 'reference-org', protocol: 'SPIFFE/SVID', issuer: 'spiffe://ref.internal', subject_uri: 'spiffe://ref.internal/ns/eng/agent/antigravity', scoped_repos: [rid], environment: env || 'prod', ttl_seconds: 3600, status: 'active', token_values_omitted: true },
            { lease_id: 'lease:oidc:alice', principal_id: 'alice@ref.invalid', principal_kind: 'human', org_id: 'reference-org', protocol: 'OIDC', issuer: 'idp.ref.invalid', subject_uri: 'oidc:alice@ref.invalid', scoped_repos: [rid], environment: env || 'prod', ttl_seconds: 1800, status: 'active', token_values_omitted: true },
          ],
          active_outbound_count: 2,
          revoked_outbound_count: 0,
          zero_static_credentials: true,
        },
        directory: {
          status: 'observed',
          nodes: [
            { node_id: 'org:reference-org', kind: 'org', name: 'reference-org', org_id: 'reference-org', member_count: 3 },
            { node_id: 'ou:platform', parent_id: 'org:reference-org', kind: 'ou', name: 'OU / Platform Engineering', org_id: 'reference-org', member_count: 2 },
            { node_id: 'team:security-sre', parent_id: 'ou:platform', kind: 'team', name: 'Team / Security & SRE', org_id: 'reference-org', member_count: 2 },
            { node_id: `repo:${rid}`, parent_id: 'team:security-sre', kind: 'repo', name: rid, org_id: 'reference-org', repo_id: rid, member_count: 2 },
            { node_id: `env:${rid}:${env || 'prod'}`, parent_id: `repo:${rid}`, kind: 'environment', name: env || 'prod', org_id: 'reference-org', repo_id: rid, environment: env || 'prod', delivery_mode: 'observe_only', member_count: 2 },
          ],
          principals,
          effective_permissions: [
            { binding_id: 'perm:rebac:alice', principal_id: 'alice@ref.invalid', principal_kind: 'human', model: 'ReBAC', role_or_relation: 'repo_security_approver', condition_summary: 'AAL2 + peer approval required', target_repo_id: rid, target_environment: env || 'prod', target_resource: 'delivery_plane', capabilities: ['observe', 'approve'], delivery_mode: 'observe_only', over_privileged: false, anchor },
            { binding_id: 'perm:abac:nhi', principal_id: 'antigravity-ref', principal_kind: 'non_human_agent', model: 'ABAC', role_or_relation: 'worktree_scoped_engineer', condition_summary: 'SPIFFE SVID TTL<=3600s', target_repo_id: rid, target_environment: env || 'prod', target_resource: 'repo', capabilities: ['observe'], delivery_mode: 'observe_only', over_privileged: false, anchor },
            { binding_id: 'perm:rbac:bob', principal_id: 'bob-former@ref.invalid', principal_kind: 'human', model: 'RBAC', role_or_relation: 'legacy_wildcard_admin', condition_summary: 'SCIM revoked; stale binding', target_repo_id: rid, target_environment: env || 'prod', target_resource: 'secret_slot:SIGNING_KEY_SLOT', capabilities: ['observe', 'delivery_execute'], delivery_mode: 'observe_only', over_privileged: true, blast_radius_reason: 'Revoked principal still bound in legacy RBAC mapping.', anchor },
          ],
          human_count: 2,
          non_human_agent_count: 1,
          ci_workload_count: 0,
          over_privileged_count: 1,
          revoked_principal_count: 1,
        },
        nhi_agents: [
          { agent_id: 'antigravity-ref', runtime_family: 'antigravity', delegating_identity: 'alice@ref.invalid', subject_uri: 'spiffe://ref.internal/ns/eng/agent/antigravity', scoped_repos: [rid], worktree_branch: 'agent/antigravity/tls-policy', max_delivery_mode: 'observe_only', revocation_state: 'active', zero_static_keys: true },
        ],
        jit_ledger: {
          status: 'observed',
          pending_count: 1,
          active_count: 1,
          expired_count: 0,
          revoked_count: 0,
          remote_view_read_only: true,
          records: [
            { request_id: 'jit_ref_001', requester_principal: 'alice@ref.invalid', principal_kind: 'human', org_id: 'reference-org', target_repo_id: rid, target_environment: env || 'prod', requested_role: 'operator_governed_rollback', justification: 'Time-boxed rollback verification', ttl_seconds: 1800, remaining_seconds: 1420, aal_posture: 'AAL2', peer_approver: 'sec-lead@ref.invalid', status: 'active', approval_routing: 'decapod_custody_only', can_approve_in_darkmatter: false, anchor },
            { request_id: 'jit_ref_002', requester_principal: 'antigravity-ref', principal_kind: 'non_human_agent', org_id: 'reference-org', target_repo_id: rid, target_environment: 'staging', requested_role: 'staging_verify_readback', justification: 'Post-deploy readback witness check', ttl_seconds: 900, remaining_seconds: null, aal_posture: 'AAL2', status: 'pending_peer', approval_routing: 'decapod_custody_only', can_approve_in_darkmatter: false, anchor },
          ],
          kill_switch: {
            delivery_kill_switch_active: false,
            scim_instant_revoke_ready: true,
            federation_revocation_ready: true,
            revoked_remote_sessions_count: 0,
            read_only_preview: true,
            custody_route: 'hosted_governance_custody',
          },
        },
        compute_ms: 1.9,
      };
    },


    async fetchWarRoomSessions({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref', component_id: 'api/gateway' };
      return {
        schema_version: 'darkmatter.warroom_sessions.v1',
        generated_at: head.timestamp,
        read_only: true,
        remote_view_read_only: true,
        can_mutate_local: false,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_repo_writes: true,
        authority_boundary: 'Darkmatter War-Room coordinates incident and architecture reviews strictly outside observed repositories (grants_readiness=false, zero_repo_writes=true). Local mutations require loopback session authority and are forbidden in remote read-only view.',
        sessions: [
          {
            session_id: `wr_ref_${rid}`,
            title: 'P0 Checkout Latency & Rollback War-Room (Preview)',
            mode: 'incident',
            severity: 'P0',
            status: 'active',
            repo_id: rid,
            org_id: 'reference-org',
            anchor,
            participants_count: 3,
            annotations_count: 2,
            hypotheses_count: 2,
            mitigations_count: 2,
            cause_unknown: true,
            attribution_verdict: 'CauseUnknown',
            latest_seq: 4,
            updated_at: head.timestamp,
          },
        ],
      };
    },

    async fetchWarRoomSession({ sessionId, repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const sid = String(sessionId || `wr_ref_${rid}`);
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref', component_id: 'api/gateway' };
      const hypotheses = [
        {
          hypothesis_id: 'hyp_canary_pool',
          rank: 1,
          status: 'cause_unknown',
          title: 'Canary connection pool contention on api/gateway (awaiting trace corroboration)',
          component_id: 'api/gateway',
          candidate_sha: head.sha,
          supporting_evidence: ['SLO p99 latency burn alert fired on api/gateway'],
          contradicting_evidence: ['Primary database pool saturation remained unobserved'],
          counterfactual_reach: 3,
          pinned_by: 'ic-primary',
          ruled_out: false,
          trace_chain: [
            { stage_index: 1, stage_kind: 'alert', status: 'observed', subject_id: 'alert:slo_burn', detail: 'p99 latency exceeded budget' },
            { stage_index: 2, stage_kind: 'service', status: 'observed', subject_id: 'api/gateway', detail: 'Gateway canary weight 25%' },
            { stage_index: 3, stage_kind: 'commit_ref', status: 'unobserved', subject_id: head.sha, detail: 'Awaiting trace attribution' },
          ],
        },
        {
          hypothesis_id: 'hyp_dns_ttl',
          rank: 2,
          status: 'ruled_out',
          title: 'Edge DNS TTL expiry drift',
          component_id: 'edge/router',
          supporting_evidence: [],
          contradicting_evidence: ['Resolver latency flat across all zones'],
          counterfactual_reach: 1,
          ruled_out: true,
          ruled_out_reason: 'Resolver telemetry remained flat during incident window.',
          trace_chain: [],
        },
      ];
      const mitigations = [
        {
          item_id: 'mit_rollback_canary',
          title: 'Prepare policy-gated canary rollback via Delivery Execution Plane',
          kind: 'rollback_canary',
          status: 'in_progress',
          owner_id: 'ic-primary',
          delivery_receipt_id: 'rcpt_preview_001',
          evidence_ref: 'delivery:rollback_preview',
          routed_via: 'delivery.policy_gate',
          grants_readiness: false,
          updated_at: head.timestamp,
        },
        {
          item_id: 'mit_verify_proof',
          title: 'Confirm exact-SHA validation receipts before advancing rollout',
          kind: 'verify_proof',
          status: 'pending',
          owner_id: 'antigravity-ref',
          evidence_ref: 'proof:candidate_bound',
          routed_via: 'governance.validation',
          grants_readiness: false,
          updated_at: head.timestamp,
        },
      ];
      const annotations = [
        {
          annotation_id: 'ann_ref_01',
          author_id: 'ic-primary',
          author_kind: 'human',
          kind: 'risk_pin',
          summary: 'Holding root cause as CauseUnknown until trace corroborates canary shift.',
          path: 'internal/gateway/router.go',
          line: 142,
          component_id: 'api/gateway',
          anchor,
          created_at: head.timestamp,
        },
        {
          annotation_id: 'ann_ref_02',
          author_id: 'antigravity-ref',
          author_kind: 'agent',
          kind: 'assumption_broken',
          summary: 'Retry storm assumption broken under downstream timeout burst.',
          path: 'internal/gateway/pool.go',
          line: 88,
          component_id: 'api/gateway',
          anchor,
          created_at: head.timestamp,
        },
      ];
      return {
        schema_version: 'darkmatter.warroom_session.v1',
        session_id: sid,
        title: 'P0 Checkout Latency & Rollback War-Room (Preview)',
        mode: 'incident',
        severity: 'P0',
        status: 'active',
        repo_id: rid,
        org_id: 'reference-org',
        anchor,
        created_at: head.timestamp,
        updated_at: head.timestamp,
        camera: {
          representation: 'mesh',
          target_component_id: 'api/gateway',
          target_commit_sha: head.sha,
          spacetime_cursor: 0,
          camera_pos: [0, 14.5, 28.0],
          camera_target: [0, 0, 0],
          follow_mode: true,
          leader_participant_id: 'ic-primary',
          updated_at: head.timestamp,
        },
        participants: [
          { participant_id: 'ic-primary', display_name: 'Alice Chen (IC)', kind: 'human', role: 'incident_commander', status: 'active', joined_at: head.timestamp, last_seen_at: head.timestamp },
          { participant_id: 'sre-oncall', display_name: 'Devon Park (SRE)', kind: 'human', role: 'sre', status: 'following', joined_at: head.timestamp, last_seen_at: head.timestamp },
          { participant_id: 'antigravity-ref', display_name: 'antigravity-ref', kind: 'agent', runtime_family: 'antigravity', role: 'autonomous_agent', status: 'following', joined_at: head.timestamp, last_seen_at: head.timestamp },
        ],
        annotations,
        attribution_verdict: 'CauseUnknown',
        cause_unknown: true,
        abstention_reason: 'Active competing hypotheses contain contradicting or missing telemetry; abstaining as CauseUnknown.',
        hypotheses,
        mitigations,
        timeline: [
          { seq: 1, event_id: 'wre_1', schema_version: 'darkmatter.warroom_event.v1', session_id: sid, kind: 'session_created', actor_id: 'ic-primary', actor_kind: 'human', timestamp: head.timestamp, summary: 'Opened P0 War-Room anchored to gateway revision.' },
          { seq: 2, event_id: 'wre_2', schema_version: 'darkmatter.warroom_event.v1', session_id: sid, kind: 'alert_ingested', actor_id: 'system', actor_kind: 'system', timestamp: head.timestamp, summary: 'Ingested SLO burn alert; verdict=CauseUnknown.' },
          { seq: 3, event_id: 'wre_3', schema_version: 'darkmatter.warroom_event.v1', session_id: sid, kind: 'annotation_added', actor_id: 'ic-primary', actor_kind: 'human', timestamp: head.timestamp, summary: '[risk_pin] Holding root cause as CauseUnknown until trace corroboration.' },
          { seq: 4, event_id: 'wre_4', schema_version: 'darkmatter.warroom_event.v1', session_id: sid, kind: 'delivery_receipt_linked', actor_id: 'system', actor_kind: 'system', timestamp: head.timestamp, summary: 'Linked delivery rollback preview receipt rcpt_preview_001.' },
        ],
        latest_seq: 4,
        postmortem: {
          schema_version: 'decapod.postmortem.v1',
          bundle_digest_sha256: 'a1b2c3d4e5f60718293a4b5c6d7e8f901234567890abcdef1234567890abcdef',
          compiled_at: head.timestamp,
          session_id: sid,
          title: 'P0 Checkout Latency & Rollback War-Room (Preview)',
          mode: 'incident',
          severity: 'P0',
          repo_id: rid,
          anchor,
          zero_transcript: true,
          blameless: true,
          zero_employee_surveillance: true,
          grants_readiness: false,
          bypasses_decapod_validate: false,
          zero_repo_writes: true,
          attribution_verdict: 'CauseUnknown',
          cause_unknown: true,
          pinned_hypotheses: [hypotheses[0]],
          ruled_out_hypotheses: [hypotheses[1]],
          mitigations,
          annotations,
          linked_delivery_receipts: ['rcpt_preview_001'],
          regression_claims: [
            {
              claim_id: 'claim_pm_ref_01',
              statement: 'Prevent retry storm recurrence in api/gateway under downstream timeout burst.',
              falsifier: 'Fails if burst chaos replay exceeds retry cap at internal/gateway/pool.go.',
              anchor,
            },
          ],
          spec_invariants: ['[api/gateway] Preserve CauseUnknown abstention until trace corroboration lands.'],
          amnion_todo_drafts: [
            {
              draft_id: 'pm_todo_mit_rollback_canary',
              title: '[Postmortem P0] Prepare policy-gated canary rollback via Delivery Execution Plane',
              priority: 'high',
              scope: 'api/gateway',
              ref: `postmortem:${sid}:mit_rollback_canary`,
              handoff_prompt: 'Execute postmortem follow-up with fresh candidate-bound verification.',
              zero_transcript: true,
              can_queue_local: false,
              anchor,
            },
          ],
        },
        read_only: true,
        remote_view_read_only: true,
        can_mutate_local: false,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_repo_writes: true,
        zero_chat_bloat: true,
        authority_boundary: 'Darkmatter War-Room coordinates incident and architecture reviews strictly outside observed repositories (grants_readiness=false, zero_repo_writes=true).',
      };
    },

    async createWarRoomSession() {
      return {
        ok: false,
        error: 'remote_read_only',
        message: 'War-Room mutations are strictly forbidden in preview and remote read-only views.',
      };
    },

    async postWarRoomEvent() {
      return {
        ok: false,
        error: 'remote_read_only',
        message: 'War-Room event mutations are strictly forbidden in preview and remote read-only views.',
      };
    },

    async fetchScorecardsOverview({ repoId } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const anchorA = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref' };
      const anchorB = { repo_id: 'edge-billing-worker', commit_sha: 'ffee74303065813204c9de5fb5b7fc9ac7a392dc', hash_alg: 'sha1', branch: 'main', tag: 'v0.4.0-ref' };
      return {
        schema_version: 'decapod.scorecard.v1',
        generated_at: head.timestamp,
        read_only: true,
        remote_view_read_only: true,
        atomic_global_snapshot: false,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        null_never_zero: true,
        zero_source_code_clutter: true,
        zero_employee_surveillance: true,
        authority_boundary: 'Darkmatter Maturity Scorecards are strictly read-only evidence projections (grants_readiness=false); missing proofs stay unobserved (0/0) with strict min-tier ceilings.',
        fleet_ceiling_tier: 'unobserved',
        tier_distribution: { failing: 0, unobserved: 1, bronze: 0, silver: 0, gold: 1, platinum: 0 },
        dimensions_catalog: [
          { id: 'governance_custody', label: 'Governance Custody & Living Specs' },
          { id: 'proof_freshness', label: 'Proof Freshness' },
          { id: 'verification_depth', label: 'Verification Depth' },
          { id: 'security_pq_cbom', label: 'Security & PQ/CBOM Readiness' },
          { id: 'supply_chain_provenance', label: 'Supply-Chain & Schema Provenance' },
          { id: 'delivery_dr_hygiene', label: 'Delivery & DR Hygiene' },
        ],
        groups: [
          {
            group_id: 'grp-revenue-core',
            name: 'Revenue Core Platform',
            kind: 'business_unit',
            repo_ids: [rid, 'edge-billing-worker'],
            ceiling_tier: 'unobserved',
            dimension_ceilings: {
              governance_custody: 'unobserved',
              proof_freshness: 'unobserved',
              verification_depth: 'unobserved',
              security_pq_cbom: 'unobserved',
              supply_chain_provenance: 'unobserved',
              delivery_dr_hygiene: 'unobserved',
            },
            observed_repos_count: 1,
            unobserved_repos_count: 1,
            failing_repos_count: 0,
            total_repos_count: 2,
            min_tier_explanation: 'Strict min-tier ceiling across 2 repo(s): unobserved (observed=1, unobserved=1, failing=0; unobserved repos are never flattened into gold).',
          },
        ],
        repos: [
          {
            repo_id: rid,
            name: 'Reference Core Service',
            org_id: 'reference-org',
            group_ids: ['grp-revenue-core'],
            environment: 'production',
            anchor: anchorA,
            overall_tier: 'gold',
            observed_dimensions_count: 6,
            total_dimensions_count: 6,
            exact_checks_passed: 16,
            exact_checks_total: 18,
            exact_ratio_label: '16/18',
            dimensions: [
              { dimension_id: 'governance_custody', label: 'Governance Custody & Living Specs', tier: 'platinum', observed: true, passed_checks: 3, total_checks: 3, ratio_label: '3/3', summary: 'Governance custody satisfied 3/3 checks.', missing_proofs: [], citations: [{ repo_id: rid, dimension_id: 'governance_custody', kind: 'spec', path: '.decapod/governance.json', summary: 'Active custody store.', anchor: anchorA }] },
              { dimension_id: 'proof_freshness', label: 'Proof Freshness', tier: 'platinum', observed: true, passed_checks: 3, total_checks: 3, ratio_label: '3/3', summary: 'Exact-HEAD validation proofs verified.', missing_proofs: [], citations: [{ repo_id: rid, dimension_id: 'proof_freshness', kind: 'proof', summary: '3/3 current proofs.', anchor: anchorA }] },
              { dimension_id: 'verification_depth', label: 'Verification Depth', tier: 'platinum', observed: true, passed_checks: 3, total_checks: 3, ratio_label: '3/3', summary: 'Exact check denominator 3/3.', missing_proofs: [], citations: [] },
              { dimension_id: 'security_pq_cbom', label: 'Security & PQ/CBOM Readiness', tier: 'gold', observed: true, passed_checks: 2, total_checks: 3, ratio_label: '2/3', summary: 'PQC hybrid detected; 1 classical HNDL item pending.', missing_proofs: ['security_pq_cbom: 1 classical HNDL primitive awaiting FIPS 203 migration'], citations: [] },
              { dimension_id: 'supply_chain_provenance', label: 'Supply-Chain & Schema Provenance', tier: 'gold', observed: true, passed_checks: 4, total_checks: 5, ratio_label: '4/5', summary: '4/5 provenance hops verified; SLSA cosign unobserved.', missing_proofs: ['supply_chain_provenance: 1 provenance hop unobserved'], citations: [] },
              { dimension_id: 'delivery_dr_hygiene', label: 'Delivery & DR Hygiene', tier: 'platinum', observed: true, passed_checks: 1, total_checks: 1, ratio_label: '1/1', summary: 'Delivery receipt chain valid and DR drill verified_fresh.', missing_proofs: [], citations: [] },
            ],
            missing_proofs: ['security_pq_cbom: 1 classical HNDL primitive awaiting FIPS 203 migration', 'supply_chain_provenance: 1 provenance hop unobserved'],
            remediation_drafts: [
              { draft_id: 'sc_rem_cbom', repo_id: rid, dimension_id: 'security_pq_cbom', title: 'Migrate classical HNDL TLS key exchange to FIPS 203', priority: 'high', scope: rid, ref: `scorecard:${rid}:security_pq_cbom`, handoff_prompt: 'Close PQ/CBOM gap with verified proof.', zero_transcript: true, can_queue_local: false, anchor: anchorA },
            ],
            grants_readiness: false,
          },
          {
            repo_id: 'edge-billing-worker',
            name: 'Edge Billing Worker',
            org_id: 'reference-org',
            group_ids: ['grp-revenue-core'],
            environment: 'production',
            anchor: anchorB,
            overall_tier: 'unobserved',
            observed_dimensions_count: 0,
            total_dimensions_count: 6,
            exact_checks_passed: null,
            exact_checks_total: null,
            exact_ratio_label: 'unobserved (0/0)',
            dimensions: [
              { dimension_id: 'governance_custody', label: 'Governance Custody & Living Specs', tier: 'unobserved', observed: false, passed_checks: null, total_checks: null, ratio_label: 'unobserved (0/0)', summary: 'Unobserved (0/0).', missing_proofs: ['governance_custody: unobserved (0/0)'], citations: [] },
              { dimension_id: 'proof_freshness', label: 'Proof Freshness', tier: 'unobserved', observed: false, passed_checks: null, total_checks: null, ratio_label: 'unobserved (0/0)', summary: 'Unobserved (0/0).', missing_proofs: ['proof_freshness: unobserved (0/0)'], citations: [] },
              { dimension_id: 'verification_depth', label: 'Verification Depth', tier: 'unobserved', observed: false, passed_checks: null, total_checks: null, ratio_label: 'unobserved (0/0)', summary: 'Unobserved (0/0).', missing_proofs: ['verification_depth: unobserved (0/0)'], citations: [] },
              { dimension_id: 'security_pq_cbom', label: 'Security & PQ/CBOM Readiness', tier: 'unobserved', observed: false, passed_checks: null, total_checks: null, ratio_label: 'unobserved (0/0)', summary: 'Unobserved (0/0).', missing_proofs: ['security_pq_cbom: unobserved (0/0)'], citations: [] },
              { dimension_id: 'supply_chain_provenance', label: 'Supply-Chain & Schema Provenance', tier: 'unobserved', observed: false, passed_checks: null, total_checks: null, ratio_label: 'unobserved (0/0)', summary: 'Unobserved (0/0).', missing_proofs: ['supply_chain_provenance: unobserved (0/0)'], citations: [] },
              { dimension_id: 'delivery_dr_hygiene', label: 'Delivery & DR Hygiene', tier: 'unobserved', observed: false, passed_checks: null, total_checks: null, ratio_label: 'unobserved (0/0)', summary: 'Unobserved (0/0).', missing_proofs: ['delivery_dr_hygiene: unobserved (0/0)'], citations: [] },
            ],
            missing_proofs: ['edge-billing-worker: unobserved (0/0) across all 6 dimensions'],
            remediation_drafts: [
              { draft_id: 'sc_rem_edge_gov', repo_id: 'edge-billing-worker', dimension_id: 'governance_custody', title: 'Establish governance proof custody for edge-billing-worker', priority: 'medium', scope: 'edge-billing-worker', ref: 'scorecard:edge-billing-worker:governance_custody', handoff_prompt: 'Establish verifiable governance evidence.', zero_transcript: true, can_queue_local: false, anchor: anchorB },
            ],
            grants_readiness: false,
          },
        ],
        evidence_digest_sha256: 'c0ffee11223344556677889900aabbccddeeff00112233445566778899aabbcc',
      };
    },

    async fetchScorecardsBriefing({ repoId, audience = 'boardroom' } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      return {
        schema_version: 'darkmatter.executive_briefing.v1',
        generated_at: head.timestamp,
        title: 'Executive Technical & Maturity Briefing',
        audience,
        read_only: true,
        remote_view_read_only: true,
        secret_free: true,
        zero_source_code_clutter: true,
        zero_employee_surveillance: true,
        null_never_zero: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        authority_boundary: 'Strictly read-only secret-free Boardroom briefing (grants_readiness=false, zero_employee_surveillance=true).',
        permalink_hash: '#dm_p=v1&role=executive&drawer=scorecards',
        briefing_digest_sha256: 'b4d0f1e2c3a4b5c6d7e8f90123456789abcdef0123456789abcdef0123456789',
        source_overview_digest: 'c0ffee11223344556677889900aabbccddeeff00112233445566778899aabbcc',
        fleet_ceiling_tier: 'unobserved',
        repos_count: 2,
        groups_count: 1,
        verified_checks_passed: 16,
        verified_checks_total: 18,
        verified_ratio_label: '16/18',
        risk_register: [
          { severity: 'medium', repo_id: rid, dimension_id: 'security_pq_cbom', summary: '1 classical HNDL primitive awaiting FIPS 203 migration', anchor: { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main' } },
          { severity: 'medium', repo_id: 'edge-billing-worker', dimension_id: 'governance_custody', summary: 'unobserved (0/0) governance evidence; holding group ceiling at unobserved', anchor: { repo_id: 'edge-billing-worker', commit_sha: 'ffee74303065813204c9de5fb5b7fc9ac7a392dc', hash_alg: 'sha1', branch: 'main' } },
        ],
        revision_provenance: [
          { repo_id: rid, name: 'Reference Core Service', commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v0.5.0-ref', overall_tier: 'gold', exact_ratio_label: '16/18' },
          { repo_id: 'edge-billing-worker', name: 'Edge Billing Worker', commit_sha: 'ffee74303065813204c9de5fb5b7fc9ac7a392dc', hash_alg: 'sha1', branch: 'main', tag: 'v0.4.0-ref', overall_tier: 'unobserved', exact_ratio_label: 'unobserved (0/0)' },
        ],
        markdown: `# Executive Technical & Maturity Briefing\n\n- Fleet Maturity Ceiling: unobserved\n- Verified Checks Denominator: 16/18\n- Governance Disclosure: grants_readiness=false | zero_source_code_clutter=true | zero_employee_surveillance=true\n`,
        print_html: '<!doctype html><html><body><h1>Executive Technical &amp; Maturity Briefing</h1><p>Fleet Ceiling: unobserved | Checks: 16/18</p></body></html>',
      };
    },

    async fetchMarketplaceCatalog({ category = '', q = '' } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const all = [
        { id: 'hashicorp-vault', name: 'HashiCorp Vault / OpenBao', vendor: 'HashiCorp', category: 'hashicorp', tier: 'first_party', summary: 'Read-only secret slot topology and rotation metadata via JWT auth role (zero secret values).', runtime: 'wasm_jsonrpc', execution_posture: 'observe_only', auth_mechanism: 'vault_jwt', default_deny_egress: true, allowed_egress_hosts: ['vault.internal:8200'], secret_slots: ['VAULT_JWT_ROLE'], digest_sha256: '1111111111111111111111111111111111111111111111111111111111111111', wizard_template_kind: 'vault_jwt', amnion_intent_bridge: false, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'hashicorp-terraform', name: 'HashiCorp Terraform', vendor: 'HashiCorp', category: 'hashicorp', tier: 'first_party', summary: 'HCL module graph and state drift observation via OIDC workload identity.', runtime: 'builtin_local', execution_posture: 'observe_only', auth_mechanism: 'oidc', default_deny_egress: true, allowed_egress_hosts: ['app.terraform.io'], secret_slots: ['TFC_OIDC_AUDIENCE'], digest_sha256: '2222222222222222222222222222222222222222222222222222222222222222', wizard_template_kind: 'oidc_relay', amnion_intent_bridge: false, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'opentofu', name: 'OpenTofu', vendor: 'Linux Foundation', category: 'iac', tier: 'first_party', summary: 'Open-source Terraform-compatible module and drift observation with zero egress locally.', runtime: 'builtin_local', execution_posture: 'observe_only', auth_mechanism: 'local_zero_egress', default_deny_egress: true, allowed_egress_hosts: [], secret_slots: [], digest_sha256: '3333333333333333333333333333333333333333333333333333333333333333', wizard_template_kind: 'oidc_relay', amnion_intent_bridge: false, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'atlassian-jira', name: 'Atlassian Jira (Amnion Intent Bridge)', vendor: 'Atlassian', category: 'ticket_intent', tier: 'first_party', summary: 'Connect Jira issues into human-intent custody via OAuth2 short-lived tokens.', runtime: 'wasm_jsonrpc', execution_posture: 'observe_only', auth_mechanism: 'short_lived_sso', default_deny_egress: true, allowed_egress_hosts: ['api.atlassian.com'], secret_slots: ['JIRA_OAUTH2_SESSION'], digest_sha256: '4444444444444444444444444444444444444444444444444444444444444444', wizard_template_kind: 'amnion_tracker', amnion_intent_bridge: true, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'linear', name: 'Linear (Amnion Intent Bridge)', vendor: 'Linear', category: 'ticket_intent', tier: 'first_party', summary: 'Connect Linear issues and cycles into intent custody with optional verified status mirroring.', runtime: 'wasm_jsonrpc', execution_posture: 'observe_only', auth_mechanism: 'short_lived_sso', default_deny_egress: true, allowed_egress_hosts: ['api.linear.app'], secret_slots: ['LINEAR_OAUTH2_SESSION'], digest_sha256: '5555555555555555555555555555555555555555555555555555555555555555', wizard_template_kind: 'amnion_tracker', amnion_intent_bridge: true, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'github-issues', name: 'GitHub Issues (Amnion Intent Bridge)', vendor: 'GitHub', category: 'ticket_intent', tier: 'first_party', summary: 'Ingest GitHub Issues as human-intent inputs via GitHub App OIDC.', runtime: 'wasm_jsonrpc', execution_posture: 'observe_only', auth_mechanism: 'oidc', default_deny_egress: true, allowed_egress_hosts: ['api.github.com'], secret_slots: ['GITHUB_APP_INSTALLATION'], digest_sha256: '6666666666666666666666666666666666666666666666666666666666666666', wizard_template_kind: 'amnion_tracker', amnion_intent_bridge: true, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'darkmatter-amnion-native', name: 'Darkmatter / Amnion Native Mode', vendor: 'DecapodLabs', category: 'ticket_intent', tier: 'first_party', summary: 'Pure local-first intent custody with zero external tracker or network egress required.', runtime: 'builtin_local', execution_posture: 'observe_only', auth_mechanism: 'amnion_native', default_deny_egress: true, allowed_egress_hosts: [], secret_slots: [], digest_sha256: '7777777777777777777777777777777777777777777777777777777777777777', wizard_template_kind: 'amnion_native', amnion_intent_bridge: true, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'aws', name: 'Amazon Web Services (AWS)', vendor: 'AWS', category: 'cloud_paas', tier: 'first_party', summary: 'Least-privilege IAM OIDC trust policy with ExternalId for EKS, ECS, and CloudWatch.', runtime: 'wasm_jsonrpc', execution_posture: 'observe_only', auth_mechanism: 'oidc', default_deny_egress: true, allowed_egress_hosts: ['sts.amazonaws.com'], secret_slots: ['AWS_OIDC_ROLE_ARN'], digest_sha256: '8888888888888888888888888888888888888888888888888888888888888888', wizard_template_kind: 'aws_oidc', amnion_intent_bridge: false, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'argocd', name: 'ArgoCD', vendor: 'CNCF', category: 'cicd_delivery', tier: 'first_party', summary: 'GitOps application sync observation and policy-gated delivery adapter integration.', runtime: 'wasm_jsonrpc', execution_posture: 'policy_gated_execute', auth_mechanism: 'oidc', default_deny_egress: true, allowed_egress_hosts: ['argocd.internal'], secret_slots: ['ARGOCD_OIDC_SESSION'], digest_sha256: '9999999999999999999999999999999999999999999999999999999999999999', wizard_template_kind: 'oidc_relay', amnion_intent_bridge: false, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: false, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'kubernetes', name: 'Kubernetes', vendor: 'CNCF', category: 'cloud_paas', tier: 'first_party', summary: 'Read-only ClusterRole and short-lived projected ServiceAccount token observation.', runtime: 'builtin_local', execution_posture: 'observe_only', auth_mechanism: 'k8s_projected_sa', default_deny_egress: true, allowed_egress_hosts: ['kubernetes.default.svc'], secret_slots: ['K8S_PROJECTED_SA_TOKEN'], digest_sha256: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', wizard_template_kind: 'k8s_clusterrole', amnion_intent_bridge: false, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
        { id: 'okta', name: 'Okta', vendor: 'Okta', category: 'identity', tier: 'first_party', summary: 'OIDC SSO and SCIM 2.0 directory revocation posture with zero static keys.', runtime: 'wasm_jsonrpc', execution_posture: 'observe_only', auth_mechanism: 'oidc', default_deny_egress: true, allowed_egress_hosts: ['org.okta.com'], secret_slots: ['OKTA_OIDC_CLIENT'], digest_sha256: 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', wizard_template_kind: 'oidc_relay', amnion_intent_bridge: false, grants_readiness: false, trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'], rejected_claims: [], read_only_enforced: true, zero_static_secret: true, default_deny_egress_valid: true } },
      ];
      const cf = String(category || '').toLowerCase().trim();
      const qf = String(q || '').toLowerCase().trim();
      const filtered = all.filter((e) => {
        if (cf && e.category !== cf) return false;
        if (qf && !`${e.id} ${e.name} ${e.vendor} ${e.summary}`.toLowerCase().includes(qf)) return false;
        return true;
      });
      return {
        schema_version: 'darkmatter.marketplace_catalog.v1',
        generated_at: head.timestamp,
        read_only: true,
        remote_view_read_only: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_static_secrets: true,
        never_mutates_decapod: true,
        authority_boundary: 'Darkmatter Extension Marketplace is strictly read-only and zero-static-secret (grants_readiness=false, never_mutates_decapod=true).',
        total_catalog_count: all.length,
        matched_count: filtered.length,
        categories: ['cicd_delivery', 'cloud_paas', 'hashicorp', 'iac', 'identity', 'ticket_intent'],
        trust_badge_definitions: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress', 'Unverified'],
        extensions: filtered,
      };
    },

    async fetchMarketplaceWizard({ extensionId = 'hashicorp-vault', org = 'acme-org', repoId = '' } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const rid = resolveRepoId(repoId);
      const id = String(extensionId || 'hashicorp-vault');
      return {
        schema_version: 'darkmatter.marketplace_wizard.v1',
        generated_at: head.timestamp,
        read_only: true,
        remote_view_read_only: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        never_mutates_decapod: true,
        never_writes_static_secrets: true,
        authority_boundary: 'Guided zero-static-secret wizard; refuses pasted plaintext secrets and never writes static keys or mutates governance directories.',
        extension: { id, name: id, runtime: 'wasm_jsonrpc', execution_posture: 'observe_only', auth_mechanism: 'oidc', trust: { trust_status: 'verified', verified_badges: ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress'] } },
        canary_safety_check: { passed: true, static_secrets_permitted: false, writes_to_disk: false, mutates_decapod_dir: false, plaintext_refusal_active: true, summary: 'Verified free of static secrets.' },
        extensions_toml: `[[extensions]]\nid = "${id}"\nruntime = "wasm_jsonrpc"\nread_only = true\ngrants_readiness = false\ndefault_deny_egress = true\n`,
        secret_ref_manifest: { schema_version: 'decapod.secret.ref.v1', extension_id: id, slot_name: 'OIDC_WORKLOAD_SLOT', provider: id, auth_mechanism: 'oidc', oidc_audience: `urn:decapod:darkmatter:${org}`, external_id: `dm-ext-${rid}`, allowed_hosts: [], zero_static_secret: true },
        provider_policy_title: 'Zero-Static-Secret OIDC / Workload Identity Policy Template',
        provider_policy_format: 'json',
        provider_policy_template: `{\n  "audience": "urn:decapod:darkmatter:${org}",\n  "subject": "org:${org}:repo:${rid}",\n  "zero_static_secret": true\n}`,
        steps: [
          { step_number: 1, title: 'Verify Trust Badges & SHA-256 Digest', detail: 'Confirm VerifiedDigest and DefaultDenyEgress before use.', verify_hint: 'Reject Unverified candidates.' },
          { step_number: 2, title: 'Apply OIDC / Workload Identity Policy', detail: 'Provision short-lived federation instead of static keys.', verify_hint: 'Confirm strictly read-only metadata scope.' },
          { step_number: 3, title: 'Paste Into Owner-Only Host extensions.toml', detail: 'Save outside observed repositories with mode 0600.', verify_hint: 'Never commit secrets or mutate governance directories.' },
        ],
        template_digest_sha256: 'f0e1d2c3b4a5968778695a4b3c2d1e0ff0e1d2c3b4a5968778695a4b3c2d1e0f',
      };
    },


    async fetchSandboxOverview({ repoId = '' } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const rid = resolveRepoId(repoId);
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v5.2.0' };
      const presets = [
        {
          preset_id: 'preset_sql_breaking_migration',
          title: 'Breaking SQL Migration on Core Table',
          category: 'sql_migration',
          summary: 'Simulates a column drop and blocking index build before merge.',
          mutations: [{
            mutation_id: 'mut_sql_drop',
            kind: 'sql_migration',
            operation: 'migrate_drop_column',
            path: 'db/migrations/20261216_drop_legacy_ledger_col.sql',
            component_id: 'core/ledger',
            environment: 'production',
            summary: 'Drop legacy column and add blocking index',
            sql_snippet: 'ALTER TABLE ledger_events DROP COLUMN legacy_state; CREATE INDEX idx_ledger_ts ON ledger_events(created_at);',
          }],
        },
        {
          preset_id: 'preset_pq_hybrid_upgrade',
          title: 'Post-Quantum Hybrid ML-KEM + ML-DSA Upgrade',
          category: 'pq_cbom',
          summary: 'Simulates upgrading classical RSA-2048 handshakes to NIST FIPS 203/204 hybrid suites.',
          mutations: [{
            mutation_id: 'mut_pq_upgrade',
            kind: 'file_edit',
            operation: 'upgrade_pq',
            path: 'internal/crypto/tls_handshake.go',
            component_id: 'api/gateway',
            algorithm_from: 'RSA-2048',
            algorithm_to: 'X25519MLKEM768+ML-DSA-65',
            summary: 'Upgrade TLS key exchange and signatures to hybrid FIPS 203/204',
          }],
        },
      ];
      const defaultReport = {
        schema_version: 'decapod.simulation-report.v1',
        simulation_id: 'sim_preview_sql_01',
        generated_at: head.timestamp,
        repo_id: rid,
        title: presets[0].title,
        anchor,
        epistemic_label: 'CounterfactualEstimate',
        authoritative: false,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_repo_writes: true,
        mutates_repository: false,
        remote_view_read_only: true,
        confidence: 'low',
        confidence_reason: 'Evaluated against offline signed-out preview model rather than live runtime traffic.',
        overall_risk_level: 'high',
        authority_boundary: 'CounterfactualEstimate preview only (authoritative=false, grants_readiness=false, bypasses_decapod_validate=false, zero_repo_writes=true).',
        mutations: presets[0].mutations,
        blast_radius: {
          direct_components: ['core/ledger'],
          transitive_components: ['core/billing', 'api/gateway'],
          cross_repo_ripples: [],
          affected_iac_stacks: [],
          direct_count: 1,
          transitive_count: 2,
          max_observed_hops: 2,
          topology_observed: true,
          ghost_nodes: [
            { component_id: 'core/ledger', hop_distance: 0, impact_kind: 'direct_mutation', overlay_style: 'translucent_dashed', epistemic_label: 'CounterfactualEstimate', detail: 'sql_migration (migrate_drop_column)' },
            { component_id: 'core/billing', hop_distance: 1, impact_kind: 'transitive_caller', overlay_style: 'translucent_dashed', epistemic_label: 'CounterfactualEstimate', detail: 'Hop-1 upstream caller of core/ledger' },
            { component_id: 'api/gateway', hop_distance: 2, impact_kind: 'transitive_caller', overlay_style: 'translucent_dashed', epistemic_label: 'CounterfactualEstimate', detail: 'Hop-2 upstream caller of core/billing' },
          ],
          ghost_edges: [
            { from_component_id: 'core/billing', to_component_id: 'core/ledger', change_kind: 'risk_propagated', overlay_style: 'translucent_dashed', epistemic_label: 'CounterfactualEstimate' },
          ],
        },
        secret_iam_delta: {
          zero_secret_values: true,
          baseline_over_scoped: 1,
          projected_over_scoped: 1,
          baseline_slots_count: 4,
          projected_slots_count: 4,
          affected_slots: [],
          affected_principals: [],
          drift_classification: 'neutral',
          risk_flags: [],
        },
        migration_impact: {
          evaluated_count: 1,
          breaking_lock_count: 1,
          additive_safe_count: 0,
          overall_lock_risk: 'high',
          findings: [{
            path: 'db/migrations/20261216_drop_legacy_ledger_col.sql',
            compatibility_class: 'breaking_wire_or_lock',
            lock_risk: 'high',
            rollback_safe: false,
            reason: 'Destructive DROP breaks running readers and acquires ACCESS EXCLUSIVE lock.',
          }],
        },
        pq_cbom_delta: {
          baseline_weak_count: 1,
          projected_weak_count: 1,
          baseline_classical_hndl_count: 2,
          projected_classical_hndl_count: 2,
          baseline_pq_ready_count: 1,
          projected_pq_ready_count: 1,
          delta_direction: 'neutral',
          target_fips_standards: [],
          notes: [],
        },
        scorecard_shift: {
          baseline_overall_tier: 'silver',
          projected_overall_tier: 'bronze',
          impacted_controls: ['SOC2-CC8.1', 'DORA-Art9'],
          dimension_shifts: [
            { dimension_id: 'supply_chain_provenance', label: 'Supply-Chain & Schema Provenance', baseline_tier: 'silver', projected_tier: 'bronze', direction: 'regressed', reason: 'Breaking SQL migration introduces lock and compatibility risk.' },
          ],
        },
        historical_priors: {
          prior_basis: 'fixture_prior',
          estimated_latency_delta_ms: 185.0,
          estimated_cost_delta_pct: 4.2,
          disclosure: 'Illustrative preview CounterfactualEstimate prior; NOT live production telemetry.',
        },
        remediation_drafts: [{
          draft_id: 'rem_sandbox_sql_preview',
          title: 'Convert breaking SQL migration to expand-and-contract safe rollout',
          priority: 'high',
          scope: 'core/ledger',
          ref: `sandbox:sql_migration:${rid}`,
          handoff_prompt: 'Refactor candidate SQL migration to avoid destructive drops and blocking locks before merge.',
          zero_transcript: true,
          anchor,
        }],
        unobserved_disclosures: [
          'CounterfactualEstimate only: authoritative=false, grants_readiness=false, bypasses_decapod_validate=false.',
          'Preview mode is strictly read-only; live POST simulation requires a local loopback session.',
        ],
        simulation_digest_sha256: '11223344556677889900aabbccddeeff11223344556677889900aabbccddeeff',
      };
      return {
        schema_version: 'darkmatter.sandbox_overview.v1',
        generated_at: head.timestamp,
        repo_id: rid,
        anchor,
        read_only: true,
        remote_view_read_only: true,
        can_simulate_local: false,
        authoritative: false,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_repo_writes: true,
        epistemic_label: 'CounterfactualEstimate',
        authority_boundary: defaultReport.authority_boundary,
        observed_component_count: 5,
        observed_edge_count: 5,
        observed_iac_stacks_count: 2,
        baseline_overall_tier: 'silver',
        presets,
        default_preview_report: defaultReport,
        unobserved_disclosures: defaultReport.unobserved_disclosures,
      };
    },

    async runSandboxSimulation({ repoId = '', title = '', mutations = [] } = {}) {
      const ov = await this.fetchSandboxOverview({ repoId });
      const list = Array.isArray(mutations) && mutations.length > 0 ? mutations : ov.presets[0].mutations;
      const hasPQ = list.some((m) => String(m?.operation || '').includes('pq') || String(m?.algorithm_to || '').includes('ML-'));
      const rep = {
        ...ov.default_preview_report,
        title: title || (hasPQ ? 'Post-Quantum Hybrid ML-KEM + ML-DSA Upgrade' : ov.default_preview_report.title),
        mutations: list,
        overall_risk_level: hasPQ ? 'low' : 'high',
        pq_cbom_delta: hasPQ
          ? {
              baseline_weak_count: 1,
              projected_weak_count: 1,
              baseline_classical_hndl_count: 2,
              projected_classical_hndl_count: 1,
              baseline_pq_ready_count: 1,
              projected_pq_ready_count: 2,
              delta_direction: 'improved',
              target_fips_standards: ['FIPS-203', 'FIPS-204'],
              notes: ['Upgrading RSA-2048 -> X25519MLKEM768+ML-DSA-65 advances NIST PQ readiness.'],
            }
          : ov.default_preview_report.pq_cbom_delta,
        migration_impact: hasPQ
          ? { evaluated_count: 0, breaking_lock_count: 0, additive_safe_count: 0, overall_lock_risk: 'none', findings: [] }
          : ov.default_preview_report.migration_impact,
      };
      return { ok: true, report: rep, preview_only: true };
    },

    async fetchDiligenceRoom({ repoId = '' } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const rid = resolveRepoId(repoId);
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v5.2.0' };
      return {
        schema_version: 'darkmatter.diligence_room.v1',
        room_id: 'room_preview_acq01',
        generated_at: head.timestamp,
        read_only: true,
        remote_view_read_only: true,
        ephemeral_isolated_room: true,
        air_gap_enforced: true,
        zero_source_code_exposed: true,
        zero_secret_values: true,
        zero_employee_surveillance: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        authority_boundary: 'Redacted, source-free M&A diligence dossier (zero_source_code_exposed=true, zero_secret_values=true, grants_readiness=false).',
        fleet_ceiling_tier: 'unobserved',
        repos_evaluated: 1,
        aggregated_merkle_root_sha256: 'a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90',
        dossier_digest_sha256: 'b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90a1',
        repos: [{
          repo_id: rid,
          name: rid,
          anchor,
          maturity_tier: 'unobserved',
          exact_checks_ratio_label: 'unobserved (0/0)',
          architecture: {
            component_count: 12,
            edge_count: 24,
            cyclic_component_count: 1,
            iac_resource_count: 6,
            iac_providers: ['github_actions', 'kubernetes', 'terraform'],
            language_distribution: { go: 7, javascript: 3, hcl: 2 },
            topology_observed: true,
          },
          dependency_sbom: {
            observed_packages_total: 14,
            ecosystem_counts: { golang: 10, container: 4 },
            license_posture: 'observed_permissive',
            detected_licenses: ['Apache-2.0', 'MIT'],
            cve_feed_status: 'unsupported_in_air_gap',
            supply_chain_hops_ready: 3,
            supply_chain_hops_total: 6,
          },
          pq_cbom_debt: {
            status: 'observed',
            total_crypto_assets: 5,
            pq_ready_count: 1,
            hybrid_pq_count: 1,
            classical_hndl_risk_count: 2,
            weak_deprecated_count: 1,
            debt_severity: 'high',
          },
          bus_factor: {
            status: 'observed',
            zero_employee_surveillance: true,
            zero_personal_identifiers: true,
            distinct_contributor_count: 4,
            sampled_commits_count: 48,
            concentration_band: 'moderate_concentration',
            top_contributor_share_band: '35%-65%',
            disclosure: 'Anonymized structural concentration band; zero personal identifiers.',
          },
          compliance_merkle: {
            schema_version: 'decapod.compliance_pack.v1',
            merkle_root_sha256: 'a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90',
            frameworks_covered: ['DORA', 'EU-AI-Act', 'HIPAA', 'ISO-27001', 'SOC2'],
            verdict_counts: { Satisfied: 6, Partial: 2, Unsatisfied: 1, Unobserved: 3, NotApplicable: 1 },
            total_controls: 13,
            offline_verifiable: true,
          },
          missing_proofs: ['Live runtime CVE feed unobserved in offline air-gap preview.'],
        }],
        redacted_artifacts: ['source_code_files', 'raw_git_diffs_and_patches', 'plaintext_secret_values_and_private_keys', 'contributor_names_and_emails'],
        unobserved_disclosures: [
          'Redacted, source-free dossier (zero_source_code_exposed=true, zero_secret_values=true).',
          'Missing external feeds and unobserved proofs remain explicitly disclosed.',
        ],
        executive_summary_markdown: '# M&A Technical Due Diligence Dossier\n\n- Redaction: zero_source_code_exposed=true, zero_secret_values=true\n',
      };
    },

    async fetchDiligenceAirGap() {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const dg = 'c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2';
      return {
        schema_version: 'darkmatter.airgap_status.v1',
        generated_at: head.timestamp,
        read_only: true,
        remote_view_read_only: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        air_gap_enforced: true,
        external_network_egress_allowed: false,
        zero_external_cdn_deps: true,
        zero_external_fonts: true,
        zero_external_api_calls: true,
        sovereign_region_badge: 'sovereign-airgap-preview',
        customer_hosted_control_plane: 'customer_hosted_airgap_decapod',
        authority_boundary: 'Sovereign Air-Gap mode enforces zero external egress and verifies offline sync bundles by SHA-256.',
        offline_bundle: {
          schema_version: 'dactyl.bundle_sync.v1',
          status: 'fixture_verified',
          bundle_path: 'preview-dactyl-sync-bundle.json',
          bundle_size_bytes: 4096,
          computed_sha256: dg,
          expected_sha256: dg,
          digest_matched: true,
          manifest_units_count: 14,
          verification_disclosure: 'Illustrative offline bundle SHA-256 verification (zero external egress).',
        },
        connectors: [
          { connector_id: 'builtin.local_iac', category: 'builtin_local', requires_external_network: false, status: 'supported_in_air_gap', reason: 'Runs 100% locally over committed Git trees.' },
          { connector_id: 'builtin.dactyl_bundle_sync_offline', category: 'builtin_local', requires_external_network: false, status: 'supported_in_air_gap', reason: 'Verifies offline archive digests with zero egress.' },
          { connector_id: 'github_actions_api', category: 'ci_remote', requires_external_network: true, status: 'unsupported_in_air_gap', reason: 'Disabled fail-closed under Sovereign Air-Gap Mode.' },
          { connector_id: 'decapod_cloud_dpop', category: 'cloud_api', requires_external_network: true, status: 'unsupported_in_air_gap', reason: 'Disabled fail-closed under Sovereign Air-Gap Mode.' },
        ],
        supported_in_air_gap_count: 2,
        unsupported_in_air_gap_count: 2,
        unobserved_disclosures: ['Zero external CDN, font, or API calls in Sovereign Air-Gap Mode.'],
      };
    },

    async fetchDiligencePartnerView({ repoId = '', partnerId = 'partner-diligence', slices = [] } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const rid = resolveRepoId(repoId);
      const allow = ['architecture_summary', 'maturity_tier', 'compliance_merkle', 'pq_cbom_summary', 'interface_contracts'];
      const req = Array.isArray(slices) && slices.length > 0 ? slices : allow;
      for (const s of req) {
        if (!allow.includes(s)) {
          return { ok: false, error: 'forbidden_partner_slice', message: `Slice "${s}" rejected fail-closed outside partner allowlist.` };
        }
      }
      const room = await this.fetchDiligenceRoom({ repoId: rid });
      const first = room.repos[0];
      return {
        schema_version: 'darkmatter.partner_view.v1',
        generated_at: head.timestamp,
        grant_id: `grant_${partnerId || 'partner-diligence'}`,
        partner_org_id: partnerId || 'partner-diligence',
        owner_org_id: 'workspace',
        expires_at: '2026-12-31T00:00:00Z',
        revoked: false,
        read_only: true,
        remote_view_read_only: true,
        zero_cross_tenant_leakage: true,
        zero_source_code_exposed: true,
        zero_secret_values: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        authority_boundary: 'Fail-closed allowlisted cross-org partner projection (zero cross-tenant leakage, zero source code).',
        granted_slices: req,
        allowed_repos: [rid],
        repos: [{
          repo_id: rid,
          anchor: first.anchor,
          architecture_summary: req.includes('architecture_summary') ? first.architecture : undefined,
          maturity_tier: req.includes('maturity_tier') ? first.maturity_tier : undefined,
          compliance_merkle: req.includes('compliance_merkle') ? first.compliance_merkle : undefined,
          pq_cbom_summary: req.includes('pq_cbom_summary') ? first.pq_cbom_debt : undefined,
          interface_contracts: req.includes('interface_contracts') ? ['darkmatter.structural_projection.bundle.v1', 'decapod.compliance_pack.v1'] : undefined,
        }],
        redacted_fields: ['source_code', 'raw_diffs', 'secret_values', 'internal_todos_and_plans', 'unauthorized_tenant_repositories'],
        projection_digest_sha256: 'd4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3',
      };
    },

    async fetchFormalStrata({ repoId = '', prover = '', verdict = '' } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const rid = resolveRepoId(repoId);
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v5.2.0' };
      const all = [
        {
          obligation_id: 'ob_kani_zero_secret_gate',
          title: 'Browser Zero-Secret Gate fails closed on all forbidden keys',
          prover: 'Kani',
          component_id: 'internal/server',
          critical_region_kind: 'access_control',
          spec_path: 'proofs/kani/zero_secret_gate_proof.rs',
          line: 42,
          recorded_verdict: 'ProofObligationDischarged',
          effective_verdict: 'ProofObligationDischarged',
          invalidated_by_digest_drift: false,
          solver_version: 'kani-0.59.0',
          solver_duration_ms: 1420,
          anchor,
          guarded_files: [{ path: 'internal/server/zero_secret_gate.go', recorded_sha256: 'aaaa1111bbbb2222cccc3333dddd4444aaaa1111bbbb2222cccc3333dddd4444', current_sha256: 'aaaa1111bbbb2222cccc3333dddd4444aaaa1111bbbb2222cccc3333dddd4444', digest_matched: true, status: 'matched' }],
        },
        {
          obligation_id: 'ob_tlaplus_delivery_fencing',
          title: 'Delivery execution fencing prevents double-apply under concurrent leases',
          prover: 'TLA+',
          component_id: 'internal/delivery',
          critical_region_kind: 'state_machine',
          spec_path: 'proofs/tla/DeliveryLeaseFencing.tla',
          line: 118,
          recorded_verdict: 'CounterexampleFound',
          effective_verdict: 'CounterexampleFound',
          invalidated_by_digest_drift: false,
          solver_version: 'tlc-2.18',
          solver_duration_ms: 3890,
          anchor,
          guarded_files: [{ path: 'internal/delivery/policy.go', recorded_sha256: 'bbbb2222cccc3333dddd4444eeee5555bbbb2222cccc3333dddd4444eeee5555', current_sha256: 'bbbb2222cccc3333dddd4444eeee5555bbbb2222cccc3333dddd4444eeee5555', digest_matched: true, status: 'matched' }],
          counterexample: {
            invariant_violated: 'SingleActiveExecutionPerEnvironment',
            path: 'internal/delivery/policy.go',
            line: 194,
            steps: ['State 1: Lease L1 acquired (gen=4)', 'State 2: Clock skew expires L1 before ACK', 'State 3: Lease L2 acquired (gen=5) while L1 commits'],
            state_assignments: { env: 'staging', lease_gen_a: '4', lease_gen_b: '5', in_flight: '2' },
          },
          amnion_remediation_prompt: 'Resolve TLA+ counterexample for ob_tlaplus_delivery_fencing in internal/delivery/policy.go.',
        },
        {
          obligation_id: 'ob_verus_pq_hybrid_kem',
          title: 'Hybrid X25519+ML-KEM-768 combiner preserves IND-CCA2 confidentiality',
          prover: 'Verus',
          component_id: 'internal/lenses',
          critical_region_kind: 'crypto_path',
          spec_path: 'proofs/verus/hybrid_kem_combiner.rs',
          line: 84,
          recorded_verdict: 'ProofObligationDischarged',
          effective_verdict: 'ProofObligationDischarged',
          invalidated_by_digest_drift: false,
          solver_version: 'verus-0.2026.10',
          solver_duration_ms: 2640,
          anchor,
          guarded_files: [{ path: 'internal/crypto/pq_handshake.go', recorded_sha256: 'cccc3333dddd4444eeee5555ffff6666cccc3333dddd4444eeee5555ffff6666', current_sha256: 'cccc3333dddd4444eeee5555ffff6666cccc3333dddd4444eeee5555ffff6666', digest_matched: true, status: 'matched' }],
        },
        {
          obligation_id: 'ob_lean_warroom_monotonic_seq',
          title: 'War-Room event sequence log is strictly monotonic under concurrent appends',
          prover: 'Lean',
          component_id: 'internal/warroom',
          critical_region_kind: 'concurrency_boundary',
          spec_path: 'proofs/lean/WarRoomSeqMonotonic.lean',
          line: 61,
          recorded_verdict: 'SolverTimeout',
          effective_verdict: 'SolverTimeout',
          invalidated_by_digest_drift: false,
          solver_version: 'lean-4.14.0',
          solver_duration_ms: 30000,
          anchor,
          guarded_files: [{ path: 'internal/warroom/warroom.go', recorded_sha256: 'dddd4444eeee5555ffff666600001111dddd4444eeee5555ffff666600001111', current_sha256: 'dddd4444eeee5555ffff666600001111dddd4444eeee5555ffff666600001111', digest_matched: true, status: 'matched' }],
        },
        {
          obligation_id: 'ob_propsym_counterfactual_zero_write',
          title: 'Counterfactual perturbation engine preserves observed graph immutability',
          prover: 'PropertySymbolic',
          component_id: 'internal/manifold',
          critical_region_kind: 'protocol_invariant',
          spec_path: 'proofs/symbolic/counterfactual_immutability.spec',
          line: 27,
          recorded_verdict: 'SolverUnavailable',
          effective_verdict: 'SolverUnavailable',
          invalidated_by_digest_drift: false,
          solver_version: 'z3-unavailable',
          solver_duration_ms: null,
          anchor,
          guarded_files: [{ path: 'internal/manifold/counterfactual.go', recorded_sha256: 'eeee5555ffff66660000111122223333eeee5555ffff66660000111122223333', current_sha256: 'eeee5555ffff66660000111122223333eeee5555ffff66660000111122223333', digest_matched: true, status: 'matched' }],
        },
      ];
      const obligations = all.filter((o) => (!prover || o.prover.toLowerCase() === prover.toLowerCase()) && (!verdict || o.effective_verdict.toLowerCase() === verdict.toLowerCase()));
      const cnt = (v) => obligations.filter((o) => o.effective_verdict === v).length;
      return {
        schema_version: 'decapod.formal-proof.v1',
        generated_at: head.timestamp,
        repo_id: rid,
        anchor,
        read_only: true,
        remote_view_read_only: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        null_never_zero: true,
        never_conflate_timeout_or_unavailable_with_proved: true,
        auto_invalidate_on_digest_divergence: true,
        authority_boundary: 'Strict 5-way formal proof strata (grants_readiness=false); SolverTimeout and SolverUnavailable are never conflated with ProofObligationDischarged.',
        summary: {
          total_obligations: obligations.length,
          discharged_count: cnt('ProofObligationDischarged'),
          counterexample_count: cnt('CounterexampleFound'),
          unproven_count: cnt('Unproven'),
          solver_timeout_count: cnt('SolverTimeout'),
          solver_unavailable_count: cnt('SolverUnavailable'),
          invalidated_by_digest_drift_count: 0,
          formally_proved_region_count: 2,
          sampling_tested_region_count: 2,
        },
        obligations,
        assurance_regions: [
          { component_id: 'internal/server', assurance_stratum: 'formally_proved', discharged_proofs: 1, open_counterexamples: 0, non_discharged_obligations: 0, summary: '1 machine-checked obligation discharged.' },
          { component_id: 'internal/delivery', assurance_stratum: 'counterexample_open', discharged_proofs: 0, open_counterexamples: 1, non_discharged_obligations: 0, summary: '1 open TLA+ counterexample.' },
        ],
        unobserved_disclosures: ['Preview formal obligations are illustrative; SolverTimeout and SolverUnavailable remain uncounted as discharged.'],
        strata_digest_sha256: 'e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4',
      };
    },

    async fetchFormalPQGraph({ repoId = '', fips = '', weakOnly = false } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const rid = resolveRepoId(repoId);
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v5.2.0' };
      const all = [
        {
          seal_id: `seal_root_${rid}`,
          attestation_schema: 'decapod.federated-attestation.v1',
          subject_kind: 'repository',
          subject_id: rid,
          org_id: 'org-primary',
          kem_algorithm: 'X25519MLKEM768',
          signature_algorithm: 'SLH-DSA-SHA2-128s+ML-DSA-65',
          fips_standards: ['FIPS-203', 'FIPS-204', 'FIPS-205'],
          archival_custody_30yr: 'sealed_slh_dsa',
          archival_horizon_years: 30,
          quantum_safe: true,
          is_classical_weak_link: false,
          upstream_attester: 'archival-notary',
          anchor,
          disclosure: 'Hybrid FIPS 203/204/205 archival custody seal (30-year horizon).',
        },
        {
          seal_id: 'seal_dep_legacy_jwt',
          attestation_schema: 'decapod.federated-attestation.v1',
          subject_kind: 'dependency',
          subject_id: 'pkg:golang/legacy/rsa-token-verifier@v1.9.2',
          org_id: 'legacy-vendor',
          kem_algorithm: 'RSA-2048',
          signature_algorithm: 'RSA-2048-only',
          fips_standards: [],
          archival_custody_30yr: 'classical_only_at_risk',
          archival_horizon_years: 30,
          quantum_safe: false,
          is_classical_weak_link: true,
          upstream_attester: 'unattested_classical_vendor',
          anchor,
          disclosure: 'Classical-only RSA-2048 weak link exposed to HNDL over 30-year horizon.',
        },
        {
          seal_id: 'seal_vendor_billing_gw',
          attestation_schema: 'decapod.federated-attestation.v1',
          subject_kind: 'vendor_service',
          subject_id: 'vendor:payments-clearing-gw',
          org_id: 'partner-clearing',
          kem_algorithm: 'unobserved',
          signature_algorithm: 'unobserved',
          fips_standards: [],
          archival_custody_30yr: 'unsealed_unobserved',
          archival_horizon_years: 30,
          quantum_safe: false,
          is_classical_weak_link: false,
          upstream_attester: 'unobserved',
          anchor,
          disclosure: 'Upstream vendor has not published a verifiable federated attestation seal.',
        },
      ];
      const seals = all.filter((s) => (!weakOnly || s.is_classical_weak_link) && (!fips || s.fips_standards.includes(String(fips).toUpperCase())));
      const weakLinks = seals.filter((s) => s.is_classical_weak_link);
      return {
        schema_version: 'decapod.crypto-agility.v1',
        upstream_seal_schema: 'decapod.federated-attestation.v1',
        generated_at: head.timestamp,
        repo_id: rid,
        anchor,
        read_only: true,
        remote_view_read_only: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        null_never_zero: true,
        archival_horizon_years: 30,
        authority_boundary: 'Federated PQ attestation graph across FIPS 203/204/205 (grants_readiness=false).',
        summary: {
          total_subjects: seals.length,
          fips_203_mlkem_count: seals.filter((s) => s.fips_standards.includes('FIPS-203')).length,
          fips_204_mldsa_count: seals.filter((s) => s.fips_standards.includes('FIPS-204')).length,
          fips_205_slhdsa_count: seals.filter((s) => s.fips_standards.includes('FIPS-205')).length,
          archival_30yr_sealed_count: seals.filter((s) => s.archival_custody_30yr === 'sealed_slh_dsa' || s.archival_custody_30yr === 'sealed_hybrid_mldsa').length,
          classical_weak_link_count: weakLinks.length,
          unsealed_unobserved_count: seals.filter((s) => s.archival_custody_30yr === 'unsealed_unobserved').length,
        },
        seals,
        edges: [
          { from_id: rid, to_id: 'pkg:golang/legacy/rsa-token-verifier@v1.9.2', relation: 'depends_on', trust_status: 'classical_weak_link' },
          { from_id: rid, to_id: 'vendor:payments-clearing-gw', relation: 'depends_on', trust_status: 'unsealed_unobserved' },
        ],
        weak_links: weakLinks,
        unobserved_disclosures: ['External dependencies without federated PQ seals remain unsealed_unobserved.'],
        graph_digest_sha256: 'f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5',
      };
    },

    async fetchFormalOutcomes({ repoId = '' } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const rid = resolveRepoId(repoId);
      const anchor = { repo_id: rid, commit_sha: head.sha, hash_alg: 'sha1', branch: 'main', tag: 'v5.2.0' };
      return {
        schema_version: 'darkmatter.strategic_outcomes.v1',
        generated_at: head.timestamp,
        repo_id: rid,
        anchor,
        read_only: true,
        remote_view_read_only: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_employee_surveillance: true,
        zero_source_code_clutter: true,
        null_never_zero: true,
        authority_boundary: 'Strategic Outcome Steering reports exact integer denominators anchored to observed proofs (grants_readiness=false, zero_employee_surveillance=true).',
        total_verified_milestones: 3,
        total_milestones: 8,
        exact_overall_ratio_label: '3/8',
        initiatives: [
          {
            initiative_id: 'init_formal_assurance',
            title: 'Mathematical Assurance on Critical State Machines & Crypto Paths',
            horizon: '24m-36m',
            architectural_invariant: 'INV-FORMAL-PROOF-DIGEST-BINDING',
            status: 'attention_required',
            milestones_verified: 2,
            milestones_total: 5,
            exact_ratio_label: '2/5',
            economic_risk_indicator: 'Eliminates concurrency and access-control outage classes on critical paths.',
            milestones: [
              { milestone_id: 'ms_ob_kani_zero_secret_gate', title: '[Kani] Zero-Secret Gate fail-closed', status: 'verified', evidence_source: 'formal_proof', evidence_summary: 'ProofObligationDischarged (exact digest)', anchor },
              { milestone_id: 'ms_ob_tlaplus_delivery_fencing', title: '[TLA+] Delivery lease fencing', status: 'blocked', evidence_source: 'formal_proof', evidence_summary: 'CounterexampleFound', anchor },
            ],
          },
          {
            initiative_id: 'init_pq_archival_custody',
            title: 'Post-Quantum Federated Trust & 30-Year Archival Custody (FIPS 203/204/205)',
            horizon: '24m-36m',
            architectural_invariant: 'INV-PQ-ZERO-CLASSICAL-WEAK-LINKS',
            status: 'attention_required',
            milestones_verified: 1,
            milestones_total: 3,
            exact_ratio_label: '1/3',
            economic_risk_indicator: 'Neutralizes Harvest-Now-Decrypt-Later regulatory and cryptographic exposure.',
            milestones: [
              { milestone_id: 'ms_seal_root', title: 'Primary repo SLH-DSA archival custody', status: 'verified', evidence_source: 'pq_attestation', evidence_summary: 'sealed_slh_dsa (FIPS-203/204/205)', anchor },
            ],
          },
        ],
        autonomous_fleet_waves: [
          { wave_id: 'wave_pq_cbom_migration', label: 'Autonomous PQ/CBOM Migration Wave', scope: rid, status: 'active', repos_targeted: 1, verified_outcomes_count: 1, total_outcomes_count: 3, exact_ratio_label: '1/3', disclosure: 'Tracks verified FIPS 203/204/205 seals; zero employee surveillance.' },
          { wave_id: 'wave_formal_invariant_discharge', label: 'Formal Proof Discharge & Counterexample Closure Wave', scope: rid, status: 'active', repos_targeted: 1, verified_outcomes_count: 2, total_outcomes_count: 5, exact_ratio_label: '2/5', disclosure: 'Timeouts and unavailable solvers are never counted as discharged.' },
        ],
        unobserved_disclosures: ['Exact integer denominators only; zero employee surveillance or synthetic completion percentages.'],
        outcomes_digest_sha256: '0718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f6',
      };
    },


    async fetchControlPlaneManifest({ repoId = '', role = 'org_admin', aal = 'aal1' } = {}) {
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const rid = resolveRepoId(repoId);
      const normRole = ['org_admin', 'contributor', 'overseer'].includes(String(role || '').trim())
        ? String(role).trim()
        : 'org_admin';
      const normAAL = ['aal1', 'aal2', 'aal3'].includes(String(aal || '').trim())
        ? String(aal).trim()
        : 'aal1';
      const isAdmin = normRole === 'org_admin';
      const isContributor = normRole === 'contributor';
      const isObserver = normRole === 'overseer';
      const roleLabel = isAdmin ? 'Org Admin' : (isContributor ? 'Contributor' : 'Observer');
      const cliRole = isAdmin ? 'admin' : (isContributor ? 'contributor' : 'observer');
      const aal2Satisfied = normAAL === 'aal2' || normAAL === 'aal3';

      const domainDefs = [
        {
          domain_id: 'org_seats',
          title: 'Org, Seats, Billing and Renewals',
          category: 'Organization',
          description: 'Organization identity, seat allocation, tier plan, renewals, and billing portal handoff.',
          hostedOnly: true,
          adminConfig: { org_id: 'preview-org', seat_allocation_status: 'hosted_only_unavailable', billing_portal_handoff: 'hosted_only_unavailable', renewal_window: 'hosted_only_unavailable', aal2_required: true },
          nonAdminConfig: { org_id: 'preview-org', caller_seat_role: normRole, seat_state: 'hosted_only_unavailable', scope_note: 'Billing and seat management are restricted to Org Admin.' },
          adminRedacted: !isAdmin,
          actions: [
            { action_id: 'update_org_profile', label: 'Update Organization Profile', description: 'Update organization metadata.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'manage_seat_allocation', label: 'Manage Seat Allocation', description: 'Manage Org Admin, Contributor, and Observer seats.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'open_billing_handoff', label: 'Generate Billing Portal Handoff', description: 'Open hosted billing session handoff.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
          ],
        },
        {
          domain_id: 'repos_enrollment',
          title: 'Repo Enrollment and GitHub Verification',
          category: 'Repositories',
          description: 'Repository enrollment, proof contract verification, and GitHub App installation posture.',
          hostedOnly: false,
          adminConfig: { enrolled_repositories: PREVIEW_REPOS.map((r) => r.id), active_repo_id: rid, base_branch: 'main', required_profile_id: 'repo.pr-readiness.v1', github_app_verification: 'hosted_only_unavailable' },
          nonAdminConfig: { enrolled_repositories: PREVIEW_REPOS.map((r) => r.id), active_repo_id: rid, base_branch: 'main', required_profile_id: 'repo.pr-readiness.v1' },
          adminRedacted: false,
          actions: [
            { action_id: 'enroll_repository', label: 'Enroll Repository', description: 'Enroll repository in organization governance.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'configure_repo_verification', label: 'Configure Repo Verification Policy', description: 'Bind required proof profile.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: false },
          ],
        },
        {
          domain_id: 'sdlc_connectors',
          title: 'SDLC Extensions, Connectors, sdlc_relay and Webhooks',
          category: 'Integrations',
          description: 'Zero-egress scanners, SDLC connectors, sdlc_relay transport, and non-secret webhook slot bindings.',
          hostedOnly: false,
          adminConfig: { extensions_toml_loaded: true, connector_count: 6, zero_secret_gate: 'enforced', sdlc_relay_status: 'hosted_only_unavailable', webhook_slot_bindings: 'hosted_only_unavailable' },
          nonAdminConfig: { extensions_toml_loaded: true, connector_count: 6, zero_secret_gate: 'enforced', sdlc_relay_status: 'hosted_only_unavailable' },
          adminRedacted: !isAdmin,
          actions: [
            { action_id: 'configure_sdlc_connector', label: 'Configure SDLC Connector', description: 'Configure non-secret connector slot.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: false },
            { action_id: 'configure_sdlc_relay', label: 'Configure sdlc_relay Policy', description: 'Configure hosted relay ingestion policy.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'manage_webhook_slot', label: 'Manage Signed Webhook Slot', description: 'Bind decapod.secret.ref.v1 webhook slot.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
          ],
        },
        {
          domain_id: 'cloud_kms_pq',
          title: 'Cloud OIDC/WIF, Golden Keys and PQ Crypto',
          category: 'Security',
          description: 'Cloud Workload Identity Federation, repository golden-key lifecycle management, BYOK key references, and FIPS 203/204/205 PQ policy.',
          hostedOnly: false,
          adminConfig: { zero_static_credentials: true, air_gap_enforced: false, pq_standards: ['FIPS-203', 'FIPS-204', 'FIPS-205'], archival_horizon_years: 30, golden_key: getPreviewGoldenKey(rid), cloud_oidc_wif_policies: 'hosted_only_unavailable', kms_byok_rotation: 'hosted_only_unavailable' },
          nonAdminConfig: { zero_static_credentials: true, air_gap_enforced: false, pq_standards: ['FIPS-203', 'FIPS-204', 'FIPS-205'], archival_horizon_years: 30, golden_key: getPreviewGoldenKey(rid) },
          adminRedacted: !isAdmin,
          actions: [
            { action_id: 'issue_golden_key', label: 'Issue Golden Key', description: 'Issue initial repository golden-key epoch (pending_target_verification).', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'verify_golden_key_target', label: 'Verify Golden Key Target', description: 'Transition pending_target_verification to protected after observed negative-control rejection.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'rotate_golden_key', label: 'Rotate Key', description: 'Rotate active non-revoked golden key to next epoch while preserving superseded history.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'revoke_golden_key', label: 'Revoke Key', description: 'Revoke active golden key with an audit reason (blocks subsequent rotation).', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'configure_cloud_wif', label: 'Configure Cloud OIDC/WIF Trust', description: 'Bind short-lived cloud workload federation.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'update_pq_policy', label: 'Update PQ Crypto Policy', description: 'Configure FIPS 203/204/205 archival horizon.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: false },
          ],
        },
        {
          domain_id: 'repo_groups',
          title: 'Repo Groups and Assurance Indexes',
          category: 'Repositories',
          description: 'Multi-repo group boundaries, release trains, and assurance ceiling indexes.',
          hostedOnly: false,
          adminConfig: { group_count: 1, assurance_index_mode: 'min_tier_ceiling', cross_repo_atomic_snapshots: false },
          nonAdminConfig: { group_count: 1, assurance_index_mode: 'min_tier_ceiling', cross_repo_atomic_snapshots: false },
          adminRedacted: false,
          actions: [
            { action_id: 'manage_repo_group', label: 'Manage Repository Group', description: 'Update group membership.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: false },
          ],
        },
        {
          domain_id: 'delivery_policy',
          title: 'Tri-Mode Delivery Policy and Kill-Switch',
          category: 'Delivery',
          description: 'Tri-mode delivery policy (observe_only, operator_governed_execute, autonomous_hook_delivery) and emergency kill-switch.',
          hostedOnly: false,
          adminConfig: { repo_id: rid, environment: 'prod', effective_mode: 'observe_only', kill_switch_active: false, hooks_paused: false, default_fail_closed: 'observe_only', can_toggle_kill_switch: true },
          nonAdminConfig: { repo_id: rid, environment: 'prod', effective_mode: 'observe_only', kill_switch_active: false, hooks_paused: false, default_fail_closed: 'observe_only' },
          adminRedacted: false,
          actions: [
            { action_id: 'update_delivery_policy', label: 'Update Tri-Mode Delivery Policy', description: 'Configure effective delivery mode.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: false },
            { action_id: 'toggle_kill_switch', label: 'Toggle Emergency Delivery Kill-Switch', description: 'Immediately freeze execution back to observe_only.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: false },
          ],
        },
        {
          domain_id: 'notifications_bridge',
          title: 'Notifications, ChatOps and Ticket Intent Bridge',
          category: 'Integrations',
          description: 'Notification routes, ticket intake bridges, and contributor Amnion intent drafts.',
          hostedOnly: false,
          adminConfig: { supported_bridges: ['github_issues', 'jira', 'linear', 'slack', 'pagerduty'], notification_webhook_routes: 'hosted_only_unavailable' },
          nonAdminConfig: { supported_bridges: ['github_issues', 'jira', 'linear'], ticket_bridge_status: 'hosted_only_unavailable' },
          adminRedacted: !isAdmin,
          actions: [
            { action_id: 'configure_notification_route', label: 'Configure Notification Route', description: 'Configure ChatOps routing.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'create_amnion_intent_draft', label: 'Create Amnion / Ticket Intent Draft', description: 'Draft a repo-scoped intent candidate.', allowed_roles: ['org_admin', 'contributor'], requires_aal2: false, contributor_allowed: true, hosted_only: false },
          ],
        },
        {
          domain_id: 'finops_compliance',
          title: 'FinOps Ledger and Compliance Auditor Vault',
          category: 'Compliance',
          description: 'FinOps budget guardrails and SOC2/ISO-27001/HIPAA/DORA/EU-AI-Act auditor vault exports.',
          hostedOnly: true,
          adminConfig: { supported_frameworks: ['SOC2', 'ISO-27001', 'HIPAA', 'DORA', 'EU-AI-Act'], finops_budget_ledger: 'hosted_only_unavailable', auditor_vault_export: 'hosted_only_unavailable' },
          nonAdminConfig: { supported_frameworks: ['SOC2', 'ISO-27001', 'HIPAA', 'DORA', 'EU-AI-Act'], quota_posture: 'hosted_only_unavailable' },
          adminRedacted: !isAdmin,
          actions: [
            { action_id: 'update_finops_budget', label: 'Update FinOps Budget Guardrail', description: 'Set hosted metering budget cap.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'configure_auditor_vault', label: 'Configure Compliance Auditor Vault', description: 'Configure auditor retention windows.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
          ],
        },
        {
          domain_id: 'inbound_iam',
          title: 'Inbound SAML/OIDC/SCIM, Directory OUs, RBAC/ABAC/ReBAC and Peer-Approved JIT',
          category: 'Identity',
          description: 'Workforce IdPs, SCIM instant revocation, OU hierarchy, RBAC/ABAC/ReBAC policies, and JIT elevations.',
          hostedOnly: true,
          adminConfig: { caller_role: normRole, caller_aal: normAAL, inbound_idps: 'hosted_only_unavailable', scim_directory_sync: 'hosted_only_unavailable', access_policy_models: ['RBAC', 'ABAC', 'ReBAC'] },
          nonAdminConfig: { caller_role: normRole, caller_aal: normAAL, own_jit_requests: [] },
          adminRedacted: !isAdmin,
          actions: [
            { action_id: 'configure_inbound_idp', label: 'Configure Inbound Workforce IdP', description: 'Configure SAML 2.0 / OIDC / SCIM bindings.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'manage_directory_ou', label: 'Manage Directory OU and RBAC/ReBAC Policy', description: 'Manage OU paths and policy rules.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'request_jit_elevation', label: 'Request Time-Bounded JIT Elevation', description: 'Submit personal time-boxed JIT elevation request.', allowed_roles: ['org_admin', 'contributor'], requires_aal2: false, contributor_allowed: true, hosted_only: false },
          ],
        },
        {
          domain_id: 'outbound_broker',
          title: 'Outbound Identity Broker and Non-Human Agent Identities',
          category: 'Identity',
          description: 'Short-lived OIDC/SPIFFE/X.509 identity broker, DPoP device sessions, and delegated non-human agent leases.',
          hostedOnly: true,
          adminConfig: { zero_static_keys: true, protocols: ['OIDC', 'SPIFFE/SVID', 'X.509', 'DPoP'], outbound_broker_status: 'hosted_only_unavailable', revocation_epoch: 1 },
          nonAdminConfig: { zero_static_keys: true, protocols: ['OIDC', 'SPIFFE/SVID', 'X.509', 'DPoP'], own_dpop_sessions_revoked: 0, own_delegated_nhi_leases: [] },
          adminRedacted: !isAdmin,
          actions: [
            { action_id: 'configure_outbound_broker', label: 'Configure Outbound Identity Broker', description: 'Configure OIDC/SPIFFE broker TTL ceilings.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'revoke_own_session', label: 'Revoke Own DPoP / Device Session', description: 'Revoke own active DPoP device session.', allowed_roles: ['org_admin', 'contributor'], requires_aal2: false, contributor_allowed: true, hosted_only: false },
            { action_id: 'request_personal_agent_lease', label: 'Request Personal Delegated Agent Lease', description: 'Request short-lived zero-static-key agent lease.', allowed_roles: ['org_admin', 'contributor'], requires_aal2: false, contributor_allowed: true, hosted_only: false },
          ],
        },
        {
          domain_id: 'warroom_marketplace',
          title: 'War-Room, Scorecards and Marketplace Entitlements',
          category: 'Operations',
          description: 'War-Room custody, Maturity Scorecards, and Curated Marketplace zero-static-secret wizards.',
          hostedOnly: false,
          adminConfig: { warroom_active_sessions: 1, marketplace_catalog_count: 8, zero_static_secret_wizards: true, org_entitlement_policy_state: 'hosted_only_unavailable' },
          nonAdminConfig: { warroom_active_sessions: 1, marketplace_catalog_count: 8, zero_static_secret_wizards: true },
          adminRedacted: false,
          actions: [
            { action_id: 'update_marketplace_entitlements', label: 'Update Marketplace Entitlement Policy', description: 'Configure org-wide marketplace trust minimums.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'generate_marketplace_wizard_ref', label: 'Generate Zero-Static-Secret Wizard Config', description: 'Generate non-secret extension reference.', allowed_roles: ['org_admin', 'contributor'], requires_aal2: false, contributor_allowed: true, hosted_only: false },
          ],
        },
        {
          domain_id: 'topologies_residency',
          title: 'Topologies, Residency, SLAs, Maintenance, M&A/Partner and Formal/PQ',
          category: 'Governance',
          description: 'Deployment topology, data residency, SLA/maintenance windows, Partner Views, and Formal/PQ governance.',
          hostedOnly: false,
          adminConfig: { topology_mode: 'local_loopback', air_gap_enforced: false, sovereign_region: 'local', formal_verdict_honesty: 'strict_5_way_verdicts', sla_maintenance_window: 'hosted_only_unavailable' },
          nonAdminConfig: { topology_mode: 'local_loopback', air_gap_enforced: false, sovereign_region: 'local', formal_verdict_honesty: 'strict_5_way_verdicts' },
          adminRedacted: false,
          actions: [
            { action_id: 'update_topology_residency', label: 'Update Topology and Data Residency', description: 'Configure placement and residency rules.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: true },
            { action_id: 'update_formal_pq_policy', label: 'Update Formal Verification and PQ Governance', description: 'Configure strict 5-way proof and PQ gating.', allowed_roles: ['org_admin'], requires_aal2: true, contributor_allowed: false, hosted_only: false },
          ],
        },
      ];

      const domains = domainDefs.map((d) => {
        const filteredActions = isObserver
          ? []
          : d.actions.filter((a) => (isAdmin ? true : a.contributor_allowed));
        return {
          domain_id: d.domain_id,
          title: d.title,
          category: d.category,
          description: d.description,
          availability: d.hostedOnly ? 'hosted_only_unavailable' : 'local_effective',
          hosted_only_unavailable: d.hostedOnly,
          access_level: isObserver ? 'read_only' : (isAdmin ? 'full_aal2' : (filteredActions.length > 0 ? 'contributor_scoped' : 'read_only')),
          read_only: isObserver || filteredActions.length === 0,
          admin_fields_redacted: d.adminRedacted,
          source_free: isObserver,
          effective_config: isAdmin ? { ...d.adminConfig } : { ...d.nonAdminConfig },
          actions: filteredActions,
          audit_status: { receipt_count: 0, chain_valid: true },
        };
      });

      return {
        schema_version: 'darkmatter.control_plane_manifest.v1',
        generated_at: head.timestamp,
        runtime_mode: 'local_mode',
        read_only: isObserver,
        remote_view_read_only: false,
        source_free: isObserver,
        zero_plaintext_secrets: true,
        zero_static_keys: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_repo_writes: true,
        authority_boundary: 'Role-aware Control Plane preview (zero plaintext secrets, AAL2 step-up enforced on org_admin mutations, grants_readiness=false).',
        principal: {
          schema_version: 'decapod.principal.v1',
          kind: 'Human',
          subject_id: `preview-${normRole}`,
          role: normRole,
          role_label: roleLabel,
          cli_role: cliRole,
          aal: normAAL,
          aal2_satisfied: aal2Satisfied,
          org_id: 'preview-org',
          repo_scopes: [rid],
          revocation_epoch: 1,
          zero_static_keys: true,
          read_only_locked: isObserver,
        },
        aal2_step_up_required: isAdmin && !aal2Satisfied,
        aal2_step_up_command: 'decapod auth step-up',
        domain_count: domains.length,
        hosted_only_count: domains.filter((d) => d.hosted_only_unavailable).length,
        local_effective_count: domains.filter((d) => !d.hosted_only_unavailable).length,
        receipt_chain_valid: true,
        recent_receipts: [],
        capability_matrix: domains.map((d) => ({
          domain_id: d.domain_id,
          title: d.title,
          availability: d.availability,
          hosted_only_unavailable: d.hosted_only_unavailable,
          can_read: true,
          can_mutate: !d.read_only && d.actions.length > 0,
          requires_aal2: d.actions.some((a) => a.requires_aal2),
          action_count: d.actions.length,
          admin_fields_redacted: d.admin_fields_redacted,
        })),
        domains,
      };
    },

    async fetchControlPlaneDomain({ repoId = '', domainId = 'delivery_policy', role = 'org_admin', aal = 'aal1' } = {}) {
      const m = await this.fetchControlPlaneManifest({ repoId, role, aal });
      const found = m.domains.find((d) => d.domain_id === domainId) || m.domains[0];
      return {
        schema_version: 'darkmatter.control_plane_domain.v1',
        generated_at: m.generated_at,
        runtime_mode: m.runtime_mode,
        read_only: found.read_only,
        remote_view_read_only: m.remote_view_read_only,
        source_free: m.source_free,
        zero_plaintext_secrets: true,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_repo_writes: true,
        authority_boundary: m.authority_boundary,
        principal: m.principal,
        domain: found,
        recent_receipts: [],
      };
    },

    async fetchControlPlaneAgentConfig({ repoId = '', role = 'org_admin', aal = 'aal1' } = {}) {
      const m = await this.fetchControlPlaneManifest({ repoId, role, aal });
      const rid = resolveRepoId(repoId);
      return {
        schema_version: 'decapod.effective-config.v1',
        generated_at: m.generated_at,
        read_only: true,
        remote_view_read_only: m.remote_view_read_only,
        source_free: m.source_free,
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_static_keys: true,
        zero_plaintext_secrets: true,
        backend_mode: 'local',
        runtime_mode: m.runtime_mode,
        authority_boundary: m.authority_boundary,
        principal: m.principal,
        repository: {
          repo_id: rid,
          product_name: rid,
          base_branch: 'main',
          config_toml_present: true,
          required_profile_id: 'repo.pr-readiness.v1',
          proof_commands: ['build', 'go-test', 'ui-test'],
          observation_publication_enabled: true,
        },
        delivery_policy: {
          effective_mode: 'observe_only',
          environment: 'prod',
          kill_switch_active: false,
          hooks_paused: false,
          allowed_adapters: [],
        },
        data_governance: {
          egress_policy: 'default_deny',
          pii_guard: 'enforced',
          zero_secret_gate: 'enforced',
          air_gap_enforced: false,
          sovereign_region: 'local',
          secret_slot_refs: ['decapod.secret.ref.v1:local/zero-static-keys'],
          zero_static_keys: true,
          mutates_repo_disk: false,
        },
        capabilities: {
          observation_read: true,
          intake_draft: m.principal.role !== 'overseer',
          hosted_control_plane: 'unavailable',
          admin_mutations_cli: false,
        },
        cli_snippets: {
          auth_status: 'decapod auth status --format json',
          auth_whoami: 'decapod auth whoami --format json',
          auth_step_up: 'decapod auth step-up',
          config_effective: 'decapod config effective --format json',
        },
      };
    },

    async postControlPlaneDomainAction({ repoId = '', domainId = '', action = '', reason = '', parameters = {}, role = 'org_admin', aal = 'aal1' } = {}) {
      const m = await this.fetchControlPlaneManifest({ repoId, role, aal });
      if (m.principal.role === 'overseer') {
        return {
          ok: false,
          status: 403,
          error: 'CONTROL_PLANE_READ_ONLY',
          message: 'Observer role is strictly read-only.',
        };
      }
      const dom = m.domains.find((d) => d.domain_id === domainId);
      if (!dom) {
        return { ok: false, status: 404, error: 'UNKNOWN_CONTROL_PLANE_DOMAIN', message: 'Unknown control-plane domain.' };
      }
      const act = dom.actions.find((a) => a.action_id === action);
      if (!act) {
        if (m.principal.role === 'contributor') {
          return {
            ok: false,
            status: 403,
            error: 'ORG_ADMIN_REQUIRED',
            message: 'Action requires org_admin role.',
          };
        }
        return { ok: false, status: 400, error: 'UNKNOWN_CONTROL_PLANE_ACTION', message: 'Unknown action.' };
      }
      if (m.principal.role === 'org_admin' && !m.principal.aal2_satisfied) {
        return {
          ok: false,
          status: 403,
          error: 'AAL2_STEP_UP_REQUIRED',
          message: 'Org Admin mutations require AAL2 step-up.',
          step_up_required: true,
          step_up_command: 'decapod auth step-up',
        };
      }

      const isGoldenKeyAction = domainId === 'cloud_kms_pq' && [
        'issue_golden_key',
        'verify_golden_key_target',
        'rotate_golden_key',
        'revoke_golden_key',
      ].includes(action);

      if (isGoldenKeyAction) {
        const params = (parameters && typeof parameters === 'object') ? parameters : {};
        const repoKey = String(params.repository_key || '').trim();
        const idempotencyKey = String(params.idempotency_key || '').trim();
        const expectedEpoch = params.expected_epoch;
        if (!repoKey || !idempotencyKey || typeof expectedEpoch !== 'number' || !Number.isInteger(expectedEpoch) || expectedEpoch < 0) {
          return {
            ok: false,
            status: 400,
            error: 'INVALID_CONTROL_PLANE_REQUEST',
            message: 'Golden-key actions require repository_key, idempotency_key, and non-negative integer expected_epoch.',
          };
        }
        const rawAlg = String(params.sig_alg || '').trim().toLowerCase();
        const normAlg = action === 'issue_golden_key' ? (rawAlg || 'ed25519') : rawAlg;
        if ((action === 'issue_golden_key' || (action === 'rotate_golden_key' && normAlg)) && !PREVIEW_GK_SIG_ALGS.has(normAlg)) {
          return {
            ok: false,
            status: 400,
            error: 'GOLDEN_KEY_ALGORITHM_DOWNGRADE',
            message: `Unsupported or downgraded signature algorithm "${rawAlg}".`,
          };
        }
        const revReason = String(params.reason || reason || '').trim();
        if (action === 'revoke_golden_key' && !revReason) {
          return {
            ok: false,
            status: 400,
            error: 'INVALID_CONTROL_PLANE_REQUEST',
            message: 'A non-empty reason is required to revoke a golden key.',
          };
        }
        const payloadSig = JSON.stringify({
          action,
          repoKey,
          expectedEpoch,
          normAlg,
          revReason,
          rejected: params.unauthorized_candidates_rejected === true,
          probeRef: String(params.probe_ref || ''),
        });
        const idemSlot = `${repoKey}::${idempotencyKey}`;
        if (previewGoldenKeyIdem.has(idemSlot)) {
          const prev = previewGoldenKeyIdem.get(idemSlot);
          if (prev.payloadSig !== payloadSig) {
            return {
              ok: false,
              status: 409,
              error: 'idempotency_conflict',
              message: 'Idempotency key was already committed with a different golden-key request payload.',
            };
          }
          const latestM = await this.fetchControlPlaneManifest({ repoId: repoKey, role, aal });
          const latestDom = latestM.domains.find((d) => d.domain_id === 'cloud_kms_pq') || dom;
          return { ...prev.response, updated_domain: latestDom };
        }

        const cur = getPreviewGoldenKey(repoKey);
        if (action === 'issue_golden_key') {
          if (cur.protection_state === 'revoked') {
            return { ok: false, status: 409, error: 'GOLDEN_KEY_REVOKED', message: 'Golden key is revoked.' };
          }
          if (cur.protection_state === 'suspended') {
            return { ok: false, status: 409, error: 'GOLDEN_KEY_SUSPENDED', message: 'Golden key is suspended.' };
          }
          if (expectedEpoch !== 0 || cur.active_epoch !== 0 || cur.protection_state !== 'not_configured') {
            return { ok: false, status: 409, error: 'EPOCH_CONFLICT', message: 'CAS epoch mismatch for issue_golden_key.' };
          }
          const fpHex = previewHexDigest(`${cur.scope_id}:1:${normAlg}:${idempotencyKey}`);
          const keyId = `gk_${cur.scope_id.slice(9, 17)}_e1_${fpHex.slice(0, 12)}`;
          cur.active_epoch = 1;
          cur.protection_state = 'pending_target_verification';
          cur.key_id = keyId;
          cur.sig_alg = normAlg;
          cur.public_key_fingerprint = `sha256:${fpHex}`;
          cur.public_key_b64 = btoa(`preview-pk-${normAlg}-${fpHex.slice(0, 24)}`);
          cur.target_verified_at = '';
          cur.last_verified_admission = null;
          cur.epoch_history.push({
            epoch: 1,
            key_id: keyId,
            sig_alg: normAlg,
            public_key_fingerprint: cur.public_key_fingerprint,
            public_key_b64: cur.public_key_b64,
            status: 'active',
            issued_at: m.generated_at,
            issued_by: m.principal.subject_id,
          });
        } else if (action === 'verify_golden_key_target') {
          if (cur.protection_state === 'revoked') {
            return { ok: false, status: 409, error: 'GOLDEN_KEY_REVOKED', message: 'Cannot verify target for a revoked golden key.' };
          }
          if (cur.active_epoch === 0 || expectedEpoch !== cur.active_epoch) {
            return { ok: false, status: 409, error: 'EPOCH_CONFLICT', message: 'CAS epoch mismatch for verify_golden_key_target.' };
          }
          if (cur.protection_state !== 'pending_target_verification') {
            return { ok: false, status: 409, error: 'TARGET_VERIFICATION_FAILED', message: 'Target verification requires pending_target_verification state.' };
          }
          if (params.unauthorized_candidates_rejected !== true) {
            return { ok: false, status: 412, error: 'TARGET_VERIFICATION_FAILED', message: 'Negative-control verification did not report unauthorized candidates rejected.' };
          }
          cur.protection_state = 'protected';
          cur.target_verified_at = m.generated_at;
          cur.last_verified_admission = {
            epoch: cur.active_epoch,
            key_id: cur.key_id,
            sig_alg: cur.sig_alg,
            public_key_fingerprint: cur.public_key_fingerprint,
            verified_at: m.generated_at,
            verified_by: m.principal.subject_id,
            unauthorized_candidates_rejected: true,
            probe_ref: String(params.probe_ref || 'neg-ctrl-preview'),
            target_ref: String(params.target_ref || 'refs/heads/main'),
          };
          for (const rec of cur.epoch_history) {
            if (rec.epoch === cur.active_epoch) rec.target_verified_at = m.generated_at;
          }
        } else if (action === 'rotate_golden_key') {
          if (cur.protection_state === 'revoked') {
            return { ok: false, status: 409, error: 'GOLDEN_KEY_REVOKED', message: 'Cannot rotate a revoked golden key.' };
          }
          if (cur.protection_state === 'suspended') {
            return { ok: false, status: 409, error: 'GOLDEN_KEY_SUSPENDED', message: 'Cannot rotate a suspended golden key.' };
          }
          if (cur.active_epoch === 0 || expectedEpoch !== cur.active_epoch) {
            return { ok: false, status: 409, error: 'EPOCH_CONFLICT', message: 'CAS epoch mismatch for rotate_golden_key.' };
          }
          const nextAlg = normAlg || cur.sig_alg;
          if (previewSigAlgRank(nextAlg) < previewSigAlgRank(cur.sig_alg)) {
            return { ok: false, status: 400, error: 'GOLDEN_KEY_ALGORITHM_DOWNGRADE', message: 'Signature algorithm downgrade refused.' };
          }
          for (const rec of cur.epoch_history) {
            if (rec.epoch === cur.active_epoch && rec.status === 'active') {
              rec.status = 'superseded';
              rec.superseded_at = m.generated_at;
            }
          }
          const nextEpoch = cur.active_epoch + 1;
          const fpHex = previewHexDigest(`${cur.scope_id}:${nextEpoch}:${nextAlg}:${idempotencyKey}`);
          const keyId = `gk_${cur.scope_id.slice(9, 17)}_e${nextEpoch}_${fpHex.slice(0, 12)}`;
          cur.active_epoch = nextEpoch;
          cur.key_id = keyId;
          cur.sig_alg = nextAlg;
          cur.public_key_fingerprint = `sha256:${fpHex}`;
          cur.public_key_b64 = btoa(`preview-pk-${nextAlg}-${fpHex.slice(0, 24)}`);
          cur.epoch_history.push({
            epoch: nextEpoch,
            key_id: keyId,
            sig_alg: nextAlg,
            public_key_fingerprint: cur.public_key_fingerprint,
            public_key_b64: cur.public_key_b64,
            status: 'active',
            issued_at: m.generated_at,
            issued_by: m.principal.subject_id,
          });
        } else if (action === 'revoke_golden_key') {
          if (cur.protection_state === 'revoked') {
            return { ok: false, status: 409, error: 'GOLDEN_KEY_REVOKED', message: 'Golden key is already revoked.' };
          }
          if (cur.active_epoch === 0 || expectedEpoch !== cur.active_epoch) {
            return { ok: false, status: 409, error: 'EPOCH_CONFLICT', message: 'CAS epoch mismatch for revoke_golden_key.' };
          }
          cur.protection_state = 'revoked';
          for (const rec of cur.epoch_history) {
            if (rec.epoch === cur.active_epoch && rec.status === 'active') {
              rec.status = 'revoked';
              rec.revoked_at = m.generated_at;
              rec.revoked_by = m.principal.subject_id;
              rec.revoke_reason = revReason;
            }
          }
        }

        previewGoldenKeys.set(repoKey, cur);
        previewControlPlaneSeq += 1;
        const seq = previewControlPlaneSeq;
        const rcptHash = previewHexDigest(`preview-rcpt:${seq}:${action}:${repoKey}:${cur.active_epoch}`);
        const receipt = {
          schema_version: 'darkmatter.control_plane_receipt.v1',
          receipt_id: `cp-rcpt-preview-${String(seq).padStart(6, '0')}`,
          sequence: seq,
          prev_receipt_sha256: seq === 1 ? 'genesis' : previewHexDigest(`preview-rcpt:${seq - 1}`),
          receipt_sha256: rcptHash,
          domain_id: 'cloud_kms_pq',
          action_id: action,
          actor_principal: m.principal.subject_id,
          actor_role: m.principal.role,
          actor_aal: m.principal.aal,
          decision: 'allowed',
          grants_readiness: false,
          bypasses_decapod_validate: false,
          zero_repo_writes: true,
          mutates_decapod_dir: false,
          summary: `Applied ${action} for ${repoKey} (epoch ${cur.active_epoch}, state ${cur.protection_state}).`,
          recorded_at: m.generated_at,
        };
        const updatedM = await this.fetchControlPlaneManifest({ repoId: repoKey, role, aal });
        const updatedDom = updatedM.domains.find((d) => d.domain_id === 'cloud_kms_pq') || dom;
        const response = {
          ok: true,
          schema_version: 'darkmatter.control_plane_mutation.v1',
          status: 'ok',
          domain_id: 'cloud_kms_pq',
          action_id: action,
          delegation_mode: 'hosted_delegation_pending',
          hosted_only_unavailable: true,
          hosted_sync_status: 'hosted_only_unavailable',
          grants_readiness: false,
          bypasses_decapod_validate: false,
          zero_repo_writes: true,
          mutates_decapod_dir: false,
          receipt,
          updated_domain: updatedDom,
        };
        previewGoldenKeyIdem.set(idemSlot, { payloadSig, response });
        return response;
      }

      previewControlPlaneSeq += 1;
      const seq = previewControlPlaneSeq;
      return {
        ok: true,
        schema_version: 'darkmatter.control_plane_mutation.v1',
        status: 'ok',
        domain_id: domainId,
        action_id: action,
        delegation_mode: dom.hosted_only_unavailable ? 'hosted_delegation_pending' : 'local_memory_only',
        hosted_only_unavailable: dom.hosted_only_unavailable,
        hosted_sync_status: dom.hosted_only_unavailable ? 'hosted_only_unavailable' : 'local_only',
        grants_readiness: false,
        bypasses_decapod_validate: false,
        zero_repo_writes: true,
        mutates_decapod_dir: false,
        receipt: {
          schema_version: 'darkmatter.control_plane_receipt.v1',
          receipt_id: `cp-rcpt-preview-${String(seq).padStart(6, '0')}`,
          sequence: seq,
          prev_receipt_sha256: 'genesis',
          receipt_sha256: 'a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90',
          domain_id: domainId,
          action_id: action,
          actor_principal: m.principal.subject_id,
          actor_role: m.principal.role,
          actor_aal: m.principal.aal,
          decision: 'allowed',
          grants_readiness: false,
          bypasses_decapod_validate: false,
          zero_repo_writes: true,
          mutates_decapod_dir: false,
          summary: `Recorded preview control-plane receipt for ${domainId}/${action}.`,
          recorded_at: m.generated_at,
        },
        updated_domain: dom,
      };
    },

    async evaluateReasoning({ state, expr, stratum = 'code_graph' } = {}) {
      const result = evaluateReasoningLocal(state || {}, expr, stratum);
      return {
        ...result,
        verified_by: 'local_preview_evaluator',
        formula: formatExprFormula(expr),
        plain_english: formatPlainEnglishQuestion(expr, 'Preview Reference', 'HEAD', stratum),
      };
    },

    async runSpatialQuery({ question, repoId, rev = 'HEAD', stratum = 'code_graph' } = {}) {
      const rid = resolveRepoId(repoId);
      const revIdx = resolveCommitIndex(rev);
      const comps = buildPreviewComponents(rid, revIdx);
      const edges = buildPreviewEdges(rid, comps, revIdx);
      const metrics = buildPreviewMetrics(rid, comps, edges, '');
      const qDef = SPATIAL_QUESTIONS.find((q) => q.id === question) || SPATIAL_QUESTIONS[0];
      const topBottlenecks = [...metrics.code_graph.modules]
        .sort((a, b) => (b.cb_dir || 0) - (a.cb_dir || 0))
        .slice(0, 3);
      return {
        question_id: qDef.id,
        title: qDef.title || qDef.chip || qDef.id,
        stratum,
        disclosure: PREVIEW_DISCLOSURE_LABEL,
        summary: `${qDef.chip || qDef.id} evaluated deterministically on ${rid} (${comps.length} reference modules, ${metrics.code_graph.sdp_violations.length} SDP arcs, ${comps.filter((c) => c.in_cycle).length} cycle members).`,
        facts: topBottlenecks.map((m) => ({
          label: m.id,
          value: `C_B=${m.cb_dir} · I=${m.instability === null ? 'n/a' : m.instability}`,
          canonical_id: m.canonical_id,
        })),
        citations: topBottlenecks.map((m) => ({
          id: m.canonical_id,
          label: m.id,
        })),
      };
    },

    investigations: {
      mode: 'disabled',
      async list() { return []; },
      async save() {
        return { error: 'Saved investigations are disabled in signed-out Preview mode. Sign in to save investigations.' };
      },
      async reopen() {
        return { error: 'Reopening saved investigations requires a signed-in or local Desktop session.' };
      },
      async remove() { return { ok: false }; },
    },

    subscribeEvents() {
      return () => {};
    },

    async fetchReturnToWorkBriefing({
      repoId = '',
      sinceSeq = '',
      sinceRevision = '',
      baselineRef = '',
      windowId = '',
    } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      const prior = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 2];
      const parsedSeq = sinceSeq !== '' && Number.isFinite(Number(sinceSeq)) ? Number(sinceSeq) : 12;
      return {
        schema_version: 'darkmatter.return_to_work_briefing.v1',
        generated_at: '2026-05-15T18:30:00Z',
        read_only: true,
        grants_authority: false,
        derived_from_conversation_summary: false,
        mandatory_morning_ritual: false,
        small_changes_claimed_safe: false,
        green_checks_prove_completion: false,
        access_state: 'preview_reference',
        repository: rid,
        observed_head_sha: head.sha,
        execution_state: 'idle',
        cursor: {
          since_seq: parsedSeq,
          since_revision: sinceRevision || prior.sha,
          baseline_ref: baselineRef || 'preview-baseline-4000004',
          window_id: windowId || 'preview-window-01',
          is_observation_cursor_only: true,
          grants_authority: false,
        },
        window_state: {
          window_id: windowId || 'preview-window-01',
          execution_state: 'idle',
          stop_reason: 'awaiting_scoped_authority',
          host_restarted: false,
          budget_exhausted: false,
          source: 'preview_reference',
        },
        deduplication: {
          raw_notifications: 2,
          deduplicated_notifications: 1,
          duplicates_suppressed: 1,
          conversation_summaries_rejected: 0,
        },
        summary: {
          waiting_for_authority_count: 1,
          typed_external_prerequisite_count: 1,
          changed_material_scope_count: 1,
          unresolved_obligations_count: 1,
          attempted_failed_checks_count: 0,
          stale_proof_count: 1,
          agent_reported_done_count: 1,
          independently_qualified_count: 1,
          published_count: 0,
          active_work_count: 0,
          missing_coverage_count: 1,
          requires_actor_attention_count: 2,
          has_false_completion_signals: true,
          posture: 'action_required',
        },
        waiting_for_authority: [
          {
            id: 'dep:preview:policy',
            state: 'waiting_for_authority',
            title: 'Approve updated boundary scope for reference candidate',
            summary: 'Requires reserved maintainer authority; agent cannot settle.',
            repo_id: rid,
            task_id: 'task_ref_gateway',
            revision_sha: head.sha,
            requires_actor_decision: true,
            provenance: 'preview_reference',
          },
        ],
        typed_external_prerequisites: [
          {
            id: 'prereq:preview:disposable-token',
            state: 'typed_external_prerequisite',
            title: 'Scoped disposable publication token required',
            summary: 'Resolves only the exact disposable target prerequisite without granting blanket authority.',
            repo_id: rid,
            task_id: 'task_ref_gateway',
            revision_sha: head.sha,
            prerequisite_kind: 'external_credentials',
            scoped_target: 'disposable:preview-pr-target',
            requires_actor_decision: true,
            duplicate_count: 2,
            provenance: 'preview_reference',
          },
        ],
        changed_material_scope: [
          {
            id: 'scope:preview:head-advanced',
            state: 'changed_material_scope',
            title: 'Repository HEAD advanced since pinned cursor revision',
            summary: `Observed HEAD ${head.short_sha} differs from prior baseline ${prior.short_sha}.`,
            repo_id: rid,
            revision_sha: head.sha,
            baseline_revision: prior.sha,
            requires_actor_decision: false,
            provenance: 'preview_reference',
          },
        ],
        unresolved_obligations: [
          {
            id: 'OB-preview-01',
            state: 'unresolved_obligations',
            title: 'Gateway read-only contract obligation remains open',
            summary: 'Requires current-HEAD verification before completion.',
            repo_id: rid,
            revision_sha: head.sha,
            requires_actor_decision: false,
            provenance: 'preview_reference',
          },
        ],
        attempted_failed_checks: [],
        stale_proof: [
          {
            id: 'ref-rcpt-04',
            state: 'stale_proof',
            title: 'Gateway verification targets prior revision 4000004',
            summary: 'Stale proof is never promoted to verified completion.',
            repo_id: rid,
            task_id: 'task_ref_gateway',
            revision_sha: prior.sha,
            baseline_revision: head.sha,
            requires_actor_decision: false,
            provenance: 'preview_reference',
          },
        ],
        agent_reported_done: [
          {
            id: 'task_ref_gateway',
            state: 'agent_reported_done',
            title: 'Agent reported gateway check complete without current receipt',
            summary: 'Kept distinct from independently qualified completion.',
            repo_id: rid,
            task_id: 'task_ref_gateway',
            revision_sha: head.sha,
            requires_actor_decision: false,
            provenance: 'preview_reference',
          },
        ],
        independently_qualified: [
          {
            id: 'task_ref_planner',
            state: 'independently_qualified',
            title: 'Planner Deterministic Layout Proof',
            summary: 'Verified against exact HEAD with canonical receipt ref-rcpt-05.',
            repo_id: rid,
            task_id: 'task_ref_planner',
            revision_sha: head.sha,
            receipt_id: 'ref-rcpt-05',
            requires_actor_decision: false,
            provenance: 'preview_reference',
          },
        ],
        published: [],
        active_work: [],
        missing_coverage: [
          {
            code: 'preview_reference_only',
            scope: 'preview',
            severity: 'info',
            summary: PREVIEW_DISCLOSURE_LABEL,
          },
        ],
        resources: [
          {
            repo_id: rid,
            task_id: 'task_ref_planner',
            revision_sha: head.sha,
            harness: 'pincher',
            elapsed_ms: 1420,
            input_tokens: 8400,
            output_tokens: 1950,
            cost_usd: null,
            cost_class: 'unknown',
            cost_status: 'unknown',
            provenance: 'preview_reference',
          },
        ],
      };
    },

    async fetchAutomationRules({ repoId = '' } = {}) {
      const rid = resolveRepoId(repoId);
      const head = PREVIEW_COMMITS[PREVIEW_COMMITS.length - 1];
      return {
        ok: true,
        schema_version: 'darkmatter.amnion_automation_proxy.v1',
        available: true,
        status: 'preview_reference',
        grants_authority: false,
        local_scheduler_created: false,
        local_task_store_created: false,
        rules: [
          {
            schema_version: 'darkmatter.automation_rule.v1',
            rule_id: 'preview-rule-optin-issues',
            version: 1,
            effective_revision: head.sha,
            owner: 'preview-maintainer',
            enabled: false,
            lifecycle_state: 'paused',
            source: {
              kind: 'github_issue',
              repo_id: rid,
              event_type: 'issues.labeled',
              poll_cadence_seconds: 300,
              etag_or_cursor_supported: true,
              no_idle_per_repo_worker: true,
              filter: { labels: ['opt-in'], only_opt_in_label: true },
            },
            schedule: {
              timezone: 'UTC',
              cron_or_interval: 'every 5m',
              missed_run_policy: 'coalesce_latest',
            },
            execution: {
              allowed_agent_profile: 'managed_agent_oci',
              concurrency: 1,
              deadline_seconds: 900,
              retry: { max_retries: 1, no_silent_reexecution: true },
            },
          },
        ],
      };
    },

    async previewAutomationRule({ rule = {}, sampleEvent = {} } = {}) {
      const state = String(rule?.lifecycle_state || 'paused').toLowerCase();
      const enabled = Boolean(rule?.enabled) && state === 'active';
      return {
        ok: true,
        schema_version: 'darkmatter.automation_preview.v1',
        dry_run: true,
        dispatched: false,
        writes_performed: 0,
        estimated_cost_usd: 0,
        grants_authority: false,
        local_scheduler_created: false,
        local_task_store_created: false,
        rule_id: String(rule?.rule_id || 'preview-rule-optin-issues'),
        rule_version: Number(rule?.version || 1),
        event_id: String(sampleEvent?.event_id || 'preview-evt-1'),
        decision: enabled ? 'would_emit_candidate_intent' : `inert_rule_${state}`,
        would_emit_intent: enabled,
        no_silent_reexecution: true,
        reasons: [
          enabled
            ? 'Preview dry-run matched filters with zero dispatch, zero writes, and zero cost.'
            : `Rule is ${state} in signed-out preview; no execution occurs.`,
        ],
      };
    },

    async controlAutomationRule({ ruleId = '', action = 'pause' } = {}) {
      return {
        ok: false,
        status: 403,
        error: 'preview_read_only',
        message: `Automation control (${action}) for ${ruleId || 'rule'} is disabled in signed-out Preview mode.`,
        grants_authority: false,
        local_scheduler_created: false,
        local_task_store_created: false,
      };
    },

    async fetchAutomationOccurrences({ repoId = '', ruleId = '' } = {}) {
      const rid = resolveRepoId(repoId);
      return {
        ok: true,
        schema_version: 'darkmatter.automation_occurrence.v1',
        availability: 'preview_reference',
        grants_authority: false,
        local_scheduler_created: false,
        local_task_store_created: false,
        occurrences: [
          {
            rule_id: ruleId || 'preview-rule-optin-issues',
            repo_id: rid,
            availability: 'preview_reference',
            grants_authority: false,
            next_due: { status: 'paused', timezone: 'UTC' },
            last_observation: { status: 'idle', source_kind: 'github_issue' },
            actual_run: { state: 'idle', proves_verification: false },
            independent_verification: { status: 'unverified', independent_only: true },
            publication_readback: { status: 'not_requested' },
            dedup: { duplicate_events_suppressed: 0, changed_payload_events: 0, no_silent_reexecution: true },
            missed_occurrences: [],
            ui_closed_vs_host_shutdown: {
              ui_closed_intervals: 0,
              host_shutdown_intervals: 0,
              ui_closure_triggers_catch_up: false,
              catch_up_applies_only_after_host_resume: true,
            },
          },
        ],
      };
    },

    async resolveScopedPrerequisite() {
      return {
        ok: false,
        status: 403,
        error: 'preview_read_only',
        message: 'Scoped prerequisite resolution is disabled in signed-out Preview mode.',
        grants_authority: false,
      };
    },
  };
}
