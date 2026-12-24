import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import os from 'node:os';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  REQUIRED_SPATIAL_TEST_MODULES,
  enumerateSpatialTestModules,
  validatePublicSyntheticReport,
  verifyCandidateAssets,
  verifyNotReusedResult,
} from './spatial-qualification.mjs';

const REPO_ROOT = resolve(fileURLToPath(new URL('../..', import.meta.url)));

test('issue #7: portable spatial module enumeration fails closed on empty suite or omitted required file', (t) => {
  const realModules = enumerateSpatialTestModules(REPO_ROOT);
  assert.ok(realModules.length >= REQUIRED_SPATIAL_TEST_MODULES.length);
  for (const req of REQUIRED_SPATIAL_TEST_MODULES) {
    assert.ok(realModules.includes(join('web', 'morphogenesis', req)), `missing required module ${req}`);
  }

  // Empty directory MUST fail.
  const emptyRoot = mkdtempSync(join(os.tmpdir(), 'dm-empty-spatial-'));
  t.after(() => rmSync(emptyRoot, { recursive: true, force: true }));
  mkdirSync(join(emptyRoot, 'web', 'morphogenesis'), { recursive: true });
  assert.throws(() => enumerateSpatialTestModules(emptyRoot), /suite is empty/);

  // Omitted required file MUST fail.
  const partialRoot = mkdtempSync(join(os.tmpdir(), 'dm-partial-spatial-'));
  t.after(() => rmSync(partialRoot, { recursive: true, force: true }));
  mkdirSync(join(partialRoot, 'web', 'morphogenesis'), { recursive: true });
  for (const req of REQUIRED_SPATIAL_TEST_MODULES.slice(1)) {
    writeFileSync(join(partialRoot, 'web', 'morphogenesis', req), '// stub\n');
  }
  assert.throws(
    () => enumerateSpatialTestModules(partialRoot),
    new RegExp(`omitted.*${REQUIRED_SPATIAL_TEST_MODULES[0].replace('.', '\\.')}`),
  );
});

test('issue #7: candidate asset verification fails closed on mismatched asset hash or reused result from a different revision', (t) => {
  const candidate = verifyCandidateAssets(REPO_ROOT, { allowDirty: true });
  assert.match(candidate.candidate_revision, /^[0-9a-f]{40}$/);
  assert.ok(candidate.allowlist_count >= 17);
  assert.ok(candidate.renderer_files['web/morphogenesis/workspace_substrate.js']);

  // Valid report passes reuse check and public synthetic check.
  const validReport = {
    synthetic_only: true,
    run_class: 'quick',
    candidate_revision: candidate.candidate_revision,
    asset_manifest_sha256: candidate.asset_manifest_sha256,
    renderer_files: { ...candidate.renderer_files },
  };
  assert.equal(verifyNotReusedResult(validReport, candidate), true);
  assert.equal(validatePublicSyntheticReport(validReport), true);

  // Reused result from a different revision MUST fail.
  const otherRev = candidate.candidate_revision.startsWith('a') ? 'b'.repeat(40) : 'a'.repeat(40);
  assert.throws(
    () => verifyNotReusedResult({ ...validReport, candidate_revision: otherRev }, candidate),
    /Reused qualification result rejected.*revision/,
  );

  // Reused result with a different manifest hash MUST fail.
  assert.throws(
    () => verifyNotReusedResult({ ...validReport, asset_manifest_sha256: '0'.repeat(64) }, candidate),
    /Reused qualification result rejected.*manifest hash/,
  );

  // Reused result with a mismatched renderer file hash MUST fail.
  assert.throws(
    () => verifyNotReusedResult({
      ...validReport,
      renderer_files: { ...validReport.renderer_files, 'web/morphogenesis/workspace_substrate.js': 'f'.repeat(64) },
    }, candidate),
    /file hash mismatch/,
  );

  // Mismatched on-disk candidate asset vs committed HEAD MUST fail when allowDirty is false.
  const cloneRoot = mkdtempSync(join(os.tmpdir(), 'dm-asset-mismatch-'));
  t.after(() => rmSync(cloneRoot, { recursive: true, force: true }));
  execFileSync('git', ['init', '-b', 'main', cloneRoot], { stdio: 'ignore' });
  execFileSync('git', ['-C', cloneRoot, 'config', 'user.email', 'test@example.invalid'], { stdio: 'ignore' });
  execFileSync('git', ['-C', cloneRoot, 'config', 'user.name', 'Test'], { stdio: 'ignore' });
  cpSync(join(REPO_ROOT, 'web'), join(cloneRoot, 'web'), { recursive: true });
  execFileSync('git', ['-C', cloneRoot, 'add', 'web'], { stdio: 'ignore' });
  execFileSync('git', ['-C', cloneRoot, 'commit', '-m', 'commit exact candidate web assets'], { stdio: 'ignore' });
  const committedHead = execFileSync('git', ['-C', cloneRoot, 'rev-parse', 'HEAD'], { encoding: 'utf8' }).trim();

  // Clean match succeeds.
  const cleanCandidate = verifyCandidateAssets(cloneRoot, { expectedCommit: committedHead, allowDirty: false });
  assert.equal(cleanCandidate.candidate_revision, committedHead);

  // Tampering a single renderer file MUST fail closed.
  const targetFile = join(cloneRoot, 'web', 'morphogenesis', 'workspace_substrate.js');
  writeFileSync(targetFile, readFileSync(targetFile, 'utf8') + '\n// tampered byte\n');
  assert.throws(
    () => verifyCandidateAssets(cloneRoot, { expectedCommit: committedHead, allowDirty: false }),
    /asset hash mismatch/,
  );
});

test('issue #7: public reports reject host paths, secrets, non-synthetic flags, and invalid run classes', () => {
  const base = { synthetic_only: true, run_class: 'quick', note: 'synthetic ok' };
  assert.equal(validatePublicSyntheticReport(base), true);
  assert.equal(validatePublicSyntheticReport({ ...base, run_class: 'scale' }), true);
  assert.equal(validatePublicSyntheticReport({ ...base, run_class: 'device' }), true);
  assert.throws(() => validatePublicSyntheticReport({ ...base, synthetic_only: false }), /synthetic_only/);
  assert.throws(() => validatePublicSyntheticReport({ ...base, run_class: 'mixed' }), /Invalid run_class/);
  assert.throws(() => validatePublicSyntheticReport({ ...base, path: '/Users/someone/repo' }), /forbidden/);
});
