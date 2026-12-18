import test from 'node:test';
import assert from 'node:assert/strict';

import {
  OUTCOME_REVIEW_SCHEMA,
  projectEvidenceAddressableOutcome,
} from './workspace_substrate.js';

test('outcome projection binds intent, affected components, evidence refs, limitations, and comparative baseline', () => {
  const out = projectEvidenceAddressableOutcome({
    intentId: 'intent_194',
    revisionSha: 'rev_head',
    baselineSha: 'rev_base',
    affectedComponents: ['internal/scene', 'web/morphogenesis'],
    evidenceRefs: ['proof:go-test', 'proof:node-test'],
    unresolvedLimitations: ['optional formal provider not configured'],
    tradeoffs: ['preserved quiet default layout'],
  });
  assert.equal(out.schema, OUTCOME_REVIEW_SCHEMA);
  assert.equal(out.comparative_ready, true);
  assert.equal(out.evidence_bound, true);
  assert.equal(out.resolved_evidence_bound, false);
  assert.equal(out.current_verified_proof, false);
  assert.equal(out.evidence_status, 'unresolved_references');
  assert.deepEqual(out.affected_components, ['internal/scene', 'web/morphogenesis']);
  assert.deepEqual(out.evidence_refs, ['proof:go-test', 'proof:node-test']);
  assert.deepEqual(out.unresolved_limitations, ['optional formal provider not configured']);
  assert.equal(out.governance_authority, 'read_only_observation');

  const unproved = projectEvidenceAddressableOutcome({ intentId: 'intent_x', revisionSha: 'rev1', baselineSha: 'rev1' });
  assert.equal(unproved.comparative_ready, false);
  assert.equal(unproved.evidence_bound, false);
  assert.equal(unproved.current_verified_proof, false);
  assert.equal(unproved.evidence_status, 'no_evidence');
});

test('outcome projection rejects null, false, empty object, whitespace, and malformed references before conversion', () => {

  for (const badRefs of [[null], [false], [{}], [' ']]) {
    const out = projectEvidenceAddressableOutcome({
      intentId: 'intent_232',
      revisionSha: 'rev_head',
      baselineSha: 'rev_base',
      evidenceRefs: badRefs,
    });
    assert.equal(out.evidence_bound, false, `refs=${JSON.stringify(badRefs)} must not be evidence_bound`);
    assert.equal(out.resolved_evidence_bound, false);
    assert.equal(out.current_verified_proof, false);
    assert.equal(out.evidence_status, 'no_evidence');
    assert.deepEqual(out.evidence_refs, []);
    assert.deepEqual(out.supplied_evidence_refs, []);
    assert.equal(out.rejected_evidence_count, 1);
  }


  const malformed = projectEvidenceAddressableOutcome({
    intentId: 'intent_232_malformed',
    revisionSha: 'rev_head',
    baselineSha: 'rev_base',
    affectedComponents: [null, false, {}, '   ', 'internal/scene'],
    evidenceRefs: [undefined, true, 42, [], { ref: '   ' }, { id: null }, { ref: 'proof:bad_kind', kind: 123 }],
    unresolvedLimitations: [null, false, {}, '   '],
    tradeoffs: [null, false, {}, '   '],
  });
  assert.equal(malformed.evidence_bound, false);
  assert.equal(malformed.rejected_evidence_count, 7);
  assert.deepEqual(malformed.affected_components, ['internal/scene']);
  assert.deepEqual(malformed.unresolved_limitations, []);
  assert.deepEqual(malformed.tradeoffs, []);
});

test('outcome projection preserves typed refs, separates supplied from resolved/verified, handles stale/inaccessible/contradictory/duplicate/mixed refs without leaking restricted data', () => {

  const mixed = projectEvidenceAddressableOutcome({
    intentId: 'intent_mixed',
    revisionSha: 'rev_head',
    baselineSha: 'rev_base',
    evidenceRefs: [
      null,
      false,
      {},
      ' ',
      'proof:supplied_only',
      'proof:supplied_only',
      {
        ref: 'receipt:r1',
        kind: 'proof_receipt',
        resolution: 'resolved',
        result: 'passed',
        revision_sha: 'rev_head',
      },
    ],
  });
  assert.equal(mixed.evidence_bound, true);
  assert.equal(mixed.resolved_evidence_bound, true);
  assert.equal(mixed.current_verified_proof, true);
  assert.equal(mixed.evidence_status, 'current_verified');
  assert.deepEqual(mixed.evidence_refs, ['proof:supplied_only', 'receipt:r1']);
  assert.equal(mixed.supplied_evidence_refs.length, 2);
  assert.equal(mixed.resolved_evidence_refs.length, 1);
  assert.equal(mixed.verified_evidence_refs.length, 1);
  assert.equal(mixed.unresolved_evidence_refs.length, 1);
  assert.equal(mixed.rejected_evidence_count, 4);
  assert.equal(mixed.duplicate_evidence_count, 1);


  const stale = projectEvidenceAddressableOutcome({
    intentId: 'intent_stale',
    revisionSha: 'rev_head',
    baselineSha: 'rev_base',
    evidenceRefs: [
      {
        ref: 'receipt:old',
        kind: 'proof_receipt',
        resolution: 'resolved',
        result: 'passed',
        revision_sha: 'rev_old',
      },
    ],
  });
  assert.equal(stale.evidence_bound, true);
  assert.equal(stale.resolved_evidence_bound, false);
  assert.equal(stale.current_verified_proof, false);
  assert.equal(stale.evidence_status, 'stale_evidence');
  assert.equal(stale.stale_evidence_refs.length, 1);
  assert.equal(stale.stale_evidence_refs[0].revision_match, false);
  assert.ok(stale.unresolved_limitations.includes('stale_evidence_reference'));


  const inaccessible = projectEvidenceAddressableOutcome({
    intentId: 'intent_restricted',
    revisionSha: 'rev_head',
    baselineSha: 'rev_base',
    evidenceRefs: [
      {
        ref: 'receipt:restricted_1',
        kind: 'proof_receipt',
        accessible: false,
        result: 'passed',
        revision_sha: 'rev_head',
        secret_token: 'SECRET_TOKEN_DO_NOT_LEAK',
        raw_content: 'PRIVATE_SOURCE_BODY_DO_NOT_LEAK',
        credentials: 'ADMIN_CREDS_DO_NOT_LEAK',
      },
    ],
    unresolvedLimitations: [
      'optional formal provider not configured',
      { code: 'acl_restricted', message: 'PRIVATE_ACL_DETAIL_DO_NOT_LEAK', restricted: true },
    ],
  });
  assert.equal(inaccessible.resolved_evidence_bound, false);
  assert.equal(inaccessible.current_verified_proof, false);
  assert.equal(inaccessible.evidence_status, 'inaccessible_evidence');
  assert.equal(inaccessible.inaccessible_evidence_refs.length, 1);
  assert.equal(inaccessible.inaccessible_evidence_refs[0].accessible, false);
  assert.ok(inaccessible.unresolved_limitations.includes('optional formal provider not configured'));
  assert.ok(inaccessible.unresolved_limitations.includes('acl_restricted'));
  assert.ok(inaccessible.unresolved_limitations.includes('inaccessible_evidence_reference'));
  const serialized = JSON.stringify(inaccessible);
  assert.equal(serialized.includes('SECRET_TOKEN_DO_NOT_LEAK'), false);
  assert.equal(serialized.includes('PRIVATE_SOURCE_BODY_DO_NOT_LEAK'), false);
  assert.equal(serialized.includes('ADMIN_CREDS_DO_NOT_LEAK'), false);
  assert.equal(serialized.includes('PRIVATE_ACL_DETAIL_DO_NOT_LEAK'), false);


  const contradicted = projectEvidenceAddressableOutcome({
    intentId: 'intent_conflict',
    revisionSha: 'rev_head',
    baselineSha: 'rev_base',
    evidenceRefs: [
      { ref: 'receipt:r_conflict', kind: 'proof_receipt', resolution: 'resolved', result: 'passed', revision_sha: 'rev_head' },
      { ref: 'receipt:r_conflict', kind: 'proof_receipt', resolution: 'resolved', result: 'failed', revision_sha: 'rev_head' },
    ],
  });
  assert.equal(contradicted.has_contradictions, true);
  assert.equal(contradicted.current_verified_proof, false);
  assert.equal(contradicted.evidence_status, 'contradicted');
  assert.equal(contradicted.contradicted_evidence_refs.length, 1);
  assert.equal(contradicted.verified_evidence_refs.length, 0);


  const partialFail = projectEvidenceAddressableOutcome({
    intentId: 'intent_partial_fail',
    revisionSha: 'rev_head',
    baselineSha: 'rev_base',
    evidenceRefs: [
      { ref: 'receipt:go_pass', kind: 'proof_receipt', resolution: 'resolved', result: 'passed', revision_sha: 'rev_head' },
      { ref: 'receipt:ui_fail', kind: 'proof_receipt', resolution: 'resolved', result: 'failed', revision_sha: 'rev_head' },
    ],
  });
  assert.equal(partialFail.resolved_evidence_bound, true);
  assert.equal(partialFail.current_verified_proof, false);
  assert.equal(partialFail.evidence_status, 'failed_evidence');
});
