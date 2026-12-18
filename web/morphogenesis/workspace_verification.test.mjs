import test from 'node:test';
import assert from 'node:assert/strict';

import {
  VERIFICATION_CHANNEL_KINDS,
  VERIFICATION_OBSERVATION_STATUSES,
  VERIFICATION_RESULT_KINDS,
  evaluateVerificationApplicability,
  projectFormalPropertyRecords,
} from './workspace_substrate.js';

test('verification applicability preserves provider_not_configured and enforces exact revision matching', () => {
  assert.ok(VERIFICATION_CHANNEL_KINDS.includes('formal_verification'));
  assert.ok(VERIFICATION_CHANNEL_KINDS.includes('validation'));
  assert.ok(VERIFICATION_OBSERVATION_STATUSES.includes('not_run'));
  assert.ok(VERIFICATION_RESULT_KINDS.includes('failed'));

  const unconfigured = evaluateVerificationApplicability({
    providerStatus: 'provider_not_configured',
    evidenceRevision: 'abc123',
    activeRevision: 'abc123',
    propertyId: 'formal_anneal',
  });
  assert.equal(unconfigured.applicable, false);
  assert.equal(unconfigured.status, 'provider_not_configured');
  assert.equal(unconfigured.channel, 'unknown');
  assert.equal(unconfigured.channel_known, false);
  assert.equal(unconfigured.governance_authority, 'none');

  const stale = evaluateVerificationApplicability({
    providerStatus: 'observed',
    evidenceRevision: 'oldrev',
    activeRevision: 'newrev',
    propertyId: 'inv_no_cycle',
  });
  assert.equal(stale.applicable, false);
  assert.equal(stale.status, 'stale_revision_mismatch');
  assert.equal(stale.channel, 'unknown');
  assert.equal(stale.revision_match, false);

  const projected = projectFormalPropertyRecords([
    { property_id: 'inv_no_cycle', subject_ref: 'internal/scene', provider_status: 'observed', evidence_revision: 'rev1', channel: 'formal_verification' },
  ], 'rev1');
  assert.equal(projected.length, 1);
  assert.equal(projected[0].applicability.applicable, true);
  assert.equal(projected[0].applicability.status, 'applicable_exact_revision');
  assert.equal(projected[0].applicability.result, 'unknown');
  assert.equal(projected[0].applicability.verified, false);
});

test('verification applicability rejects not_run checks and unknown/missing channels even with matching revisions', () => {

  const notRun = evaluateVerificationApplicability({
    providerStatus: 'not_run',
    channel: 'runtime_evidence',
    evidenceRevision: 'abc123',
    activeRevision: 'abc123',
    propertyId: 'prop_runtime_smoke',
    sourceId: 'runner:local',
    subjectRef: 'internal/server',
  });
  assert.equal(notRun.applicable, false);
  assert.equal(notRun.verified, false);
  assert.equal(notRun.status, 'not_run');
  assert.equal(notRun.observation_status, 'not_run');
  assert.equal(notRun.channel, 'runtime_evidence');
  assert.equal(notRun.channel_known, true);
  assert.equal(notRun.revision_match, true);
  assert.equal(notRun.source_id, 'runner:local');
  assert.equal(notRun.subject_ref, 'internal/server');
  assert.equal(notRun.governance_authority, 'none');


  const bogusNotRunPass = evaluateVerificationApplicability({
    providerStatus: 'not_run',
    channel: 'validation',
    result: 'passed',
    evidenceRevision: 'abc123',
    activeRevision: 'abc123',
  });
  assert.equal(bogusNotRunPass.applicable, false);
  assert.equal(bogusNotRunPass.verified, false);
  assert.equal(bogusNotRunPass.status, 'not_run');
  assert.equal(bogusNotRunPass.result, 'passed');


  const unknownChan = evaluateVerificationApplicability({
    providerStatus: 'observed',
    channel: 'unknown_channel',
    evidenceRevision: 'abc123',
    activeRevision: 'abc123',
    propertyId: 'prop_unknown_chan',
  });
  assert.equal(unknownChan.channel, 'unknown');
  assert.notEqual(unknownChan.channel, 'formal_verification');
  assert.equal(unknownChan.channel_known, false);
  assert.equal(unknownChan.reported_channel, 'unknown_channel');
  assert.equal(unknownChan.observation_status, 'observed');
  assert.equal(unknownChan.revision_match, true);
  assert.equal(unknownChan.applicable, false);
  assert.equal(unknownChan.verified, false);
  assert.equal(unknownChan.status, 'unknown_channel');


  for (const badChan of [undefined, '', '   ', null, false, {}]) {
    const missingChan = evaluateVerificationApplicability({
      providerStatus: 'observed',
      channel: badChan,
      evidenceRevision: 'abc123',
      activeRevision: 'abc123',
    });
    assert.equal(missingChan.channel, 'unknown');
    assert.equal(missingChan.channel_known, false);
    assert.equal(missingChan.applicable, false);
    assert.equal(missingChan.status, 'unknown_channel');
  }
});

test('verification applicability preserves all non-observed causes, valid/failing observations, stale freshness, and contradictions', () => {

  for (const cause of ['unavailable', 'not_configured', 'provider_not_configured', 'not_run', 'unsupported', 'unknown', 'stale']) {
    const res = evaluateVerificationApplicability({
      providerStatus: cause,
      channel: 'validation',
      evidenceRevision: 'rev1',
      activeRevision: 'rev1',
    });
    assert.equal(res.applicable, false, `cause ${cause} must not be applicable`);
    assert.equal(res.verified, false);
    assert.equal(res.observation_status, cause);
    assert.equal(res.status, cause);
  }


  for (const badStatus of ['', '   ', null, false, {}, 'fabricated_green']) {
    const res = evaluateVerificationApplicability({
      providerStatus: badStatus,
      channel: 'validation',
      evidenceRevision: 'rev1',
      activeRevision: 'rev1',
    });
    assert.equal(res.applicable, false);
    assert.equal(res.observation_status, 'unknown');
    assert.equal(res.status, 'unknown');
  }


  const staleFreshness = evaluateVerificationApplicability({
    providerStatus: 'observed',
    channel: 'validation',
    result: 'passed',
    evidenceRevision: 'rev1',
    activeRevision: 'rev1',
    freshness: 'stale_behind_head',
  });
  assert.equal(staleFreshness.applicable, false);
  assert.equal(staleFreshness.verified, false);
  assert.equal(staleFreshness.status, 'stale');
  assert.equal(staleFreshness.freshness, 'stale_behind_head');


  const missingRev = evaluateVerificationApplicability({
    providerStatus: 'observed',
    channel: 'validation',
    result: 'passed',
    evidenceRevision: '',
    activeRevision: 'rev1',
  });
  assert.equal(missingRev.applicable, false);
  assert.equal(missingRev.status, 'missing_revision');
  assert.equal(missingRev.revision_status, 'missing_evidence_revision');


  const validPass = evaluateVerificationApplicability({
    providerStatus: 'observed',
    channel: 'formal_verification',
    result: 'passed',
    evidenceRevision: 'rev1',
    activeRevision: 'rev1',
    propertyId: 'inv_dag_acyclic',
    sourceId: 'checker:tla',
    subjectRef: 'internal/manifold',
  });
  assert.equal(validPass.applicable, true);
  assert.equal(validPass.verified, true);
  assert.equal(validPass.status, 'applicable_exact_revision');
  assert.equal(validPass.observation_status, 'observed');
  assert.equal(validPass.channel, 'formal_verification');
  assert.equal(validPass.result, 'passed');


  const mismatch = evaluateVerificationApplicability({
    providerStatus: 'observed',
    channel: 'formal_verification',
    result: 'passed',
    evidenceRevision: 'rev_old',
    activeRevision: 'rev_new',
    propertyId: 'inv_dag_acyclic',
  });
  assert.equal(mismatch.applicable, false);
  assert.equal(mismatch.verified, false);
  assert.equal(mismatch.status, 'stale_revision_mismatch');
  assert.equal(mismatch.revision_match, false);


  const failedCheck = evaluateVerificationApplicability({
    providerStatus: 'observed',
    channel: 'runtime_evidence',
    result: 'failed',
    evidenceRevision: 'rev1',
    activeRevision: 'rev1',
    propertyId: 'prop_latency_budget',
    subjectRef: 'internal/server',
  });
  assert.equal(failedCheck.applicable, true);
  assert.equal(failedCheck.verified, false);
  assert.equal(failedCheck.status, 'applicable_exact_revision');
  assert.equal(failedCheck.observation_status, 'observed');
  assert.equal(failedCheck.channel, 'runtime_evidence');
  assert.equal(failedCheck.result, 'failed');


  const projected = projectFormalPropertyRecords([
    { property_id: 'prop_conflict', subject_ref: 'internal/scene', provider_status: 'observed', evidence_revision: 'rev1', channel: 'validation', result: 'passed' },
    { property_id: 'prop_conflict', subject_ref: 'internal/scene', provider_status: 'observed', evidence_revision: 'rev1', channel: 'validation', result: 'failed' },
    { property_id: 'prop_no_chan', subject_ref: 'internal/scene', provider_status: 'observed', evidence_revision: 'rev1', result: 'passed' },
    { property_id: 'prop_fail', subject_ref: 'internal/server', provider_status: 'observed', evidence_revision: 'rev1', channel: 'runtime_evidence', result: 'failed' },
  ], 'rev1');
  assert.equal(projected.length, 4);
  assert.equal(projected[0].contradicted, true);
  assert.equal(projected[0].applicability.applicable, false);
  assert.equal(projected[0].applicability.verified, false);
  assert.equal(projected[0].applicability.status, 'contradicted');
  assert.equal(projected[1].contradicted, true);
  assert.equal(projected[1].applicability.applicable, false);
  assert.equal(projected[2].applicability.channel, 'unknown');
  assert.equal(projected[2].applicability.applicable, false);
  assert.equal(projected[2].applicability.status, 'unknown_channel');
  assert.equal(projected[3].contradicted, false);
  assert.equal(projected[3].applicability.applicable, true);
  assert.equal(projected[3].applicability.result, 'failed');
  assert.equal(projected[3].applicability.verified, false);
});
