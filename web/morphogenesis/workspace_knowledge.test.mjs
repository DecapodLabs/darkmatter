import test from 'node:test';
import assert from 'node:assert/strict';

import {
  KNOWLEDGE_ARTIFACT_KINDS,
  RULE_CHANGE_REASSESSMENT_SCHEMA,
  normalizeCorpus,
  projectInstitutionalLearningApplicability,
  projectRuleChangeReassessment,
} from './workspace_substrate.js';

test('institutional learning projection distinguishes kinds, supersession, scope, and never infers authority from prominence', () => {
  assert.ok(KNOWLEDGE_ARTIFACT_KINDS.includes('reusable_lesson'));
  assert.ok(KNOWLEDGE_ARTIFACT_KINDS.includes('binding_policy'));

  const projected = projectInstitutionalLearningApplicability([
    {
      id: 'lesson_1',
      kind: 'reusable_lesson',
      authority: 'evidence_backed',
      origin_revision: 'rev0',
      scope_components: ['internal/scene'],
      evidence_refs: ['proof:1'],
    },
    {
      id: 'policy_old',
      kind: 'binding_policy',
      authority: 'canonical',
      superseded_by: 'policy_new',
      scope_components: ['internal/scene'],
    },
    {
      id: 'conv_other',
      kind: 'approved_convention',
      authority: 'approved',
      scope_components: ['internal/server'],
    },
  ], { componentId: 'internal/scene', activeRevision: 'rev1' });

  assert.equal(projected[0].applicability_status, 'applicable');
  assert.equal(projected[0].inferred_from_prominence, false);
  assert.equal(projected[1].applicability_status, 'superseded');
  assert.equal(projected[1].superseded_by, 'policy_new');
  assert.equal(projected[2].applicability_status, 'out_of_scope');
});

test('institutional learning projection preserves unknown kind, rejects malformed evidence refs, and flags contradictions', () => {
  const projected = projectInstitutionalLearningApplicability([
    {
      id: 'lesson_unknown_kind',
      kind: 'fabricated_kind',
      scope_components: ['internal/scene'],
      evidence_refs: [null, false, {}, ' ', 'proof:valid'],
    },
    {
      id: 'lesson_contradicted',
      kind: 'reusable_lesson',
      scope_components: ['internal/scene'],
      contradictions: [null, ' ', 'contradicts ADR-12'],
    },
  ], { componentId: 'internal/scene', activeRevision: 'rev1' });

  assert.equal(projected[0].kind, 'unknown');
  assert.deepEqual(projected[0].evidence_refs, ['proof:valid']);
  assert.equal(projected[0].rejected_evidence_count, 4);
  assert.equal(projected[1].applicability_status, 'contradicted');
  assert.deepEqual(projected[1].contradictions, ['contradicts ADR-12']);
});

test('issue #15: lesson relevance stays separate from support state and duplicate evidence order', () => {
  const rev = 'a'.repeat(40);
  const resolved = { ref: 'proof:lesson_ref', kind: 'proof_receipt', resolution: 'resolved', result: 'passed', revision_sha: rev };
  const stale = { ref: 'proof:lesson_ref', kind: 'proof_receipt', resolution: 'stale', result: 'passed', revision_sha: rev };
  const missing = { ref: 'proof:missing_ref', kind: 'proof_receipt', resolution: 'missing', result: 'passed', revision_sha: rev };

  const fwd = projectInstitutionalLearningApplicability([
    {
      id: 'lesson_disagreed',
      kind: 'reusable_lesson',
      scope_components: ['src/interview'],
      evidence_refs: [resolved, stale],
    },
    {
      id: 'lesson_missing_support',
      kind: 'reusable_lesson',
      scope_components: ['src/interview'],
      evidence_refs: [missing],
    },
  ], { componentId: 'src/interview', activeRevision: rev });

  const revOrder = projectInstitutionalLearningApplicability([
    {
      id: 'lesson_disagreed',
      kind: 'reusable_lesson',
      scope_components: ['src/interview'],
      evidence_refs: [stale, resolved],
    },
    {
      id: 'lesson_missing_support',
      kind: 'reusable_lesson',
      scope_components: ['src/interview'],
      evidence_refs: [missing],
    },
  ], { componentId: 'src/interview', activeRevision: rev });

  // Relevance stays applicable even when support is contradicted or missing.
  assert.equal(fwd[0].relevance_status, 'applicable');
  assert.equal(fwd[0].support_status, 'contradicted');
  assert.equal(fwd[0].current_verified_support, false);
  assert.equal(revOrder[0].relevance_status, 'applicable');
  assert.equal(revOrder[0].support_status, fwd[0].support_status);
  assert.equal(revOrder[0].current_verified_support, false);

  assert.equal(fwd[1].relevance_status, 'applicable');
  assert.equal(fwd[1].support_status, 'missing_evidence');
  assert.equal(fwd[1].current_verified_support, false);
});

test('issue #16: rule-change reassessment separates proposal, affected vs unaffected rules, fresh checks, incomplete deps, inaccessible details, unrelated changes, and rollback', () => {
  const exportSha = 'e'.repeat(40);
  const interviewDecision = {
    id: 'dec:interview_1',
    label: 'Interview rubric check',
    revision_sha: exportSha,
    original_result: 'passed',
    evidence_refs: [{ ref: 'proof:interview_v1', kind: 'proof_receipt', resolution: 'resolved', result: 'passed', revision_sha: exportSha }],
    rule_dependencies: [{ rule_id: 'rule:interview', rule_version: '1' }],
  };
  const bookDecision = {
    id: 'dec:book_1',
    label: 'Book citation check',
    revision_sha: exportSha,
    original_result: 'passed',
    evidence_refs: [{ ref: 'proof:book_v1', kind: 'proof_receipt', resolution: 'resolved', result: 'passed', revision_sha: exportSha }],
    rule_dependencies: [{ rule_id: 'rule:book', rule_version: '1' }],
  };

  // 1. Proposal alone leaves active decisions unchanged.
  const proposalOnly = projectRuleChangeReassessment({
    activeRevision: exportSha,
    rules: [
      { rule_id: 'rule:interview', domain: 'interview', version: '1', status: 'adopted', proposed_version: '2' },
      { rule_id: 'rule:interview', domain: 'interview', version: '2', status: 'proposed' },
      { rule_id: 'rule:book', domain: 'book', version: '1', status: 'adopted' },
    ],
    decisions: [interviewDecision, bookDecision],
  });
  assert.equal(proposalOnly.schema, RULE_CHANGE_REASSESSMENT_SCHEMA);
  assert.equal(proposalOnly.affected_count, 0);
  assert.equal(proposalOnly.unaffected_count, 2);
  assert.equal(proposalOnly.proposal_only, true);
  assert.equal(proposalOnly.items[0].reassessment_status, 'valid_under_adopted_rule');
  assert.equal(proposalOnly.items[0].needs_reassessment, false);
  assert.equal(proposalOnly.items[0].pending_proposals.length > 0, true);
  assert.equal(proposalOnly.items[0].pending_proposals[0].affects_active_decision, false);

  // 2. Adopt interview rule v2 while keeping book rule v1 fixed at unchanged export.
  const interviewChanged = projectRuleChangeReassessment({
    activeRevision: exportSha,
    rules: [
      { rule_id: 'rule:interview', domain: 'interview', version: '2', status: 'adopted' },
      { rule_id: 'rule:book', domain: 'book', version: '1', status: 'adopted' },
    ],
    decisions: [interviewDecision, bookDecision],
  });
  assert.equal(interviewChanged.affected_count, 1);
  assert.equal(interviewChanged.unaffected_count, 1);
  const interviewItem = interviewChanged.items.find((i) => i.id === 'dec:interview_1');
  const bookItem = interviewChanged.items.find((i) => i.id === 'dec:book_1');
  assert.equal(interviewItem.reassessment_status, 'needs_recheck_changed_requirement');
  assert.equal(interviewItem.needs_reassessment, true);
  assert.equal(interviewItem.original_decision.result, 'passed');
  assert.equal(interviewItem.original_decision.revision_sha, exportSha);
  assert.deepEqual(interviewItem.original_decision.evidence_refs, ['proof:interview_v1']);
  assert.equal(interviewItem.adopted_rules[0].version, '2');
  assert.equal(bookItem.reassessment_status, 'valid_under_adopted_rule');
  assert.equal(bookItem.needs_reassessment, false);

  // 3. Record a fresh check for interview v2: preserves original historical result.
  const withFreshCheck = projectRuleChangeReassessment({
    activeRevision: exportSha,
    rules: [
      { rule_id: 'rule:interview', domain: 'interview', version: '2', status: 'adopted' },
      { rule_id: 'rule:book', domain: 'book', version: '1', status: 'adopted' },
    ],
    decisions: [interviewDecision, bookDecision],
    freshChecks: [
      {
        check_id: 'recheck:1',
        decision_id: 'dec:interview_1',
        revision_sha: exportSha,
        rule_versions: { 'rule:interview': '2' },
        result: 'failed',
        recorded_at: '2026-01-02T00:00:00Z',
        evidence_refs: ['proof:interview_v2_recheck'],
      },
    ],
  });
  assert.equal(withFreshCheck.affected_count, 0);
  assert.equal(withFreshCheck.rechecked_count, 1);
  const recheckedInterview = withFreshCheck.items.find((i) => i.id === 'dec:interview_1');
  assert.equal(recheckedInterview.reassessment_status, 'rechecked_under_adopted_rule');
  assert.equal(recheckedInterview.original_result_preserved, true);
  assert.equal(recheckedInterview.original_decision.result, 'passed');
  assert.deepEqual(recheckedInterview.original_decision.evidence_refs, ['proof:interview_v1']);
  assert.equal(recheckedInterview.latest_recheck.result, 'failed');

  // 4. Incomplete relationships -> unknown (never silently unaffected); inaccessible details protected.
  const edgeCases = projectRuleChangeReassessment({
    activeRevision: exportSha,
    rules: [
      { rule_id: 'rule:book', domain: 'book', version: '1', status: 'adopted' },
      { rule_id: 'rule:secret', domain: 'restricted', version: '9', status: 'adopted', inaccessible: true, secret_token: 'DO_NOT_LEAK_RULE' },
    ],
    decisions: [
      { id: 'dec:incomplete', label: 'Missing deps', revision_sha: exportSha, original_result: 'passed', dependencies_incomplete: true, rule_dependencies: [{ rule_id: 'rule:book', rule_version: '1' }] },
      { id: 'dec:dangling', label: 'Unknown rule ref', revision_sha: exportSha, original_result: 'passed', rule_dependencies: [{ rule_id: 'rule:not_present', rule_version: '1' }] },
      { id: 'dec:restricted', label: 'PRIVATE_TITLE_DO_NOT_LEAK', revision_sha: exportSha, original_result: 'passed', restricted: true, rule_dependencies: [{ rule_id: 'rule:secret', rule_version: '9' }] },
    ],
  });
  assert.equal(edgeCases.unknown_count, 2);
  assert.equal(edgeCases.inaccessible_count, 1);
  assert.equal(edgeCases.unaffected_count, 0);
  assert.equal(edgeCases.items[0].reassessment_status, 'unknown');
  assert.equal(edgeCases.items[1].reassessment_status, 'unknown');
  assert.equal(edgeCases.items[2].reassessment_status, 'inaccessible');
  const serialized = JSON.stringify(edgeCases);
  assert.equal(serialized.includes('DO_NOT_LEAK_RULE'), false);
  assert.equal(serialized.includes('PRIVATE_TITLE_DO_NOT_LEAK'), false);

  // 5. Unrelated rule change leaves interview and book work valid.
  const unrelated = projectRuleChangeReassessment({
    activeRevision: exportSha,
    rules: [
      { rule_id: 'rule:interview', domain: 'interview', version: '1', status: 'adopted' },
      { rule_id: 'rule:book', domain: 'book', version: '1', status: 'adopted' },
      { rule_id: 'rule:unrelated', domain: 'packaging', version: '7', status: 'adopted' },
    ],
    decisions: [interviewDecision, bookDecision],
  });
  assert.equal(unrelated.affected_count, 0);
  assert.equal(unrelated.unaffected_count, 2);

  // 6. Rollback of interview rule from v2 back to v1 restores validity.
  const rolledBack = projectRuleChangeReassessment({
    activeRevision: exportSha,
    rules: [
      { rule_id: 'rule:interview', domain: 'interview', version: '1', status: 'rolled_back', rolled_back_from: '2' },
      { rule_id: 'rule:book', domain: 'book', version: '1', status: 'adopted' },
    ],
    decisions: [interviewDecision, bookDecision],
  });
  assert.equal(rolledBack.affected_count, 0);
  assert.equal(rolledBack.unaffected_count, 2);
  assert.equal(rolledBack.items[0].adopted_rules[0].rolled_back, true);

  // 7. Wired through normalizeCorpus -> governanceTruth.decisionImpact.
  const model = normalizeCorpus({
    repo_key: 'demo',
    head_sha: exportSha,
    mesh: { revision: { sha: exportSha }, components: [] },
    governance_scene: {
      source: { observed_head_sha: exportSha },
      rules: [
        { rule_id: 'rule:interview', domain: 'interview', version: '2', status: 'adopted' },
        { rule_id: 'rule:book', domain: 'book', version: '1', status: 'adopted' },
      ],
      rule_obligations: [interviewDecision, bookDecision],
      entities: [],
    },
  });
  assert.equal(model.governanceTruth.decisionImpact.affected_count, 1);
  assert.equal(model.governanceTruth.decisionImpact.unaffected_count, 1);
});
