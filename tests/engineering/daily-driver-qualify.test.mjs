import test from 'node:test';
import assert from 'node:assert/strict';
import net from 'node:net';
import {
  DAILY_DRIVER_QUAL_SCHEMA,
  isPgidAlive,
  isPidAlive,
  isPortClosed,
  sampleProcessTree,
} from './daily-driver-qualify.mjs';
import { validatePublicSyntheticReport } from './spatial-qualification.mjs';

test('issue #128: process-tree sampler, liveness helpers, and socket closure checks work deterministically', async () => {
  assert.equal(DAILY_DRIVER_QUAL_SCHEMA, 'darkmatter.daily_driver_qualification.v1');
  assert.equal(isPidAlive(process.pid), true);
  assert.equal(isPidAlive(99999999), false);
  assert.equal(isPgidAlive(99999999), false);

  const tree = sampleProcessTree(process.pid);
  assert.ok(tree.some((p) => p.pid === process.pid), 'sampleProcessTree must include current process');
  assert.ok(tree.every((p) => !String(p.comm).includes('/')), 'comm must be basename-redacted (no host paths)');

  const srv = net.createServer();
  await new Promise((resolve) => srv.listen(0, '127.0.0.1', resolve));
  const { port } = srv.address();
  assert.equal(await isPortClosed('127.0.0.1', port), false);
  await new Promise((resolve) => srv.close(resolve));
  assert.equal(await isPortClosed('127.0.0.1', port), true);
});

test('issue #128: public daily-driver qualification reports reject host paths, secrets, and non-synthetic flags', () => {
  const valid = {
    schema_version: DAILY_DRIVER_QUAL_SCHEMA,
    synthetic_only: true,
    run_class: 'quick',
    human_daily_use_evaluation: {
      automated_proof_only: true,
      founder_adoption_claimed: false,
    },
  };
  assert.equal(validatePublicSyntheticReport(valid), true);
  assert.throws(() => validatePublicSyntheticReport({ ...valid, synthetic_only: false }), /synthetic_only/);
  assert.throws(() => validatePublicSyntheticReport({ ...valid, leaked_path: '/Users/alice/src/repo' }), /forbidden/);
  const syntheticToken = ['ghp', '1234567890abcdef'].join('_');
  assert.throws(() => validatePublicSyntheticReport({ ...valid, leaked_tok: syntheticToken }), /forbidden/);
});
