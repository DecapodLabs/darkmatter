#!/usr/bin/env node
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { decoy, generate, measure, mobile, rules, target } from './estate.mjs';

const __dirname = dirname(fileURLToPath(import.meta.url));
const EXPECTED_MANIFEST_PATH = join(__dirname, 'lantern-audio-expected.json');

export function runLanternReplay({ seeds = [1, 2], verifyExpected = true } = {}) {
  const expected = verifyExpected ? JSON.parse(readFileSync(EXPECTED_MANIFEST_PATH, 'utf8')) : null;
  const seedResults = {};

  for (const seed of seeds) {
    const first = generate(seed, 'small');
    const second = generate(seed, 'small');
    try {
      // Deterministic reproducibility from clean disposable checkouts.
      assert.equal(first.digest, second.digest, `seed ${seed}: fixture manifest digest must be deterministic`);

      const { manifest } = first;
      assert.equal(manifest.fixture, true, 'fixture manifest must remain explicitly marked');
      assert.equal(manifest.rate, 48000, 'impulse oracle must run at 48 kHz');

      // All Workspaces estate invariants: 3 organizations, decoy, and 4 distinct Lantern Audio repos.
      const orgs = [...new Set(manifest.repositories.map(r => r.organization_slug))].sort();
      assert.deepEqual(orgs, ['lantern-audio', 'lantern-distribution', 'lantern-studios']);
      const lanternRepos = manifest.repositories
        .filter(r => r.organization_slug === 'lantern-audio')
        .map(r => r.repo_key)
        .sort();
      assert.deepEqual(lanternRepos, [
        'lantern-audio/catalog-api',
        'lantern-audio/catalog-deploy',
        'lantern-audio/platform-infra',
        'lantern-audio/reader-mobile',
      ]);
      assert.ok(manifest.repositories.some(r => r.repo_key === decoy), 'decoy repository must exist');

      // Distinct evidence classification: measured playback vs static imports vs deployment references.
      const cls = manifest.evidence_classification;
      assert.equal(cls.fixture_only, true);
      assert.equal(cls.measured_playback.sample_rate_hz, 48000);
      assert.ok(cls.static_imports.some(e => e.from === 'book/download.mjs' && e.to === target));
      assert.ok(cls.static_imports.some(e => e.from === 'interview/download.mjs' && e.to === target));
      assert.deepEqual(cls.deployment_references.map(d => d.role).sort(), ['catalog', 'deployment', 'storage']);

      // Independent 48 kHz impulse measurement (zero Darkmatter reader involvement).
      const observed = measure(first);
      const bookFrames = observed.filter(x => x.kind === 'book').map(x => x.frames);
      const interviewFrames = observed.filter(x => x.kind === 'interview').map(x => x.frames);
      assert.deepEqual(bookFrames, [288000, 18000, 288000], `seed ${seed}: book frames mismatch`);
      assert.deepEqual(interviewFrames, [288000, 18000, 18000], `seed ${seed}: interview frames mismatch`);

      // Seed 2 checks reordered repository inputs + unrelated commit between B and C.
      if (seed % 2 === 0) {
        assert.notEqual(manifest.revisions.C.parent, manifest.revisions.B.sha, 'seed 2 must include unrelated commit before C');
      } else {
        assert.equal(manifest.revisions.C.parent, manifest.revisions.B.sha, 'seed 1 has direct B->C parent');
      }

      // Observer must not mutate fixture bytes.
      first.verify();
      second.verify();

      const summary = {
        seed,
        digest: first.digest,
        reordered_repositories: seed % 2 === 0,
        unrelated_commit_before_C: manifest.revisions.C.parent !== manifest.revisions.B.sha,
        revisions: {
          A: manifest.revisions.A.sha,
          B: manifest.revisions.B.sha,
          C: manifest.revisions.C.sha,
        },
        book_interval_2_to_3_frames: bookFrames,
        interview_interval_2_to_3_frames: interviewFrames,
      };
      seedResults[String(seed)] = summary;

      if (expected) {
        const expSeed = expected.seeds[String(seed)];
        assert.ok(expSeed, `expected manifest missing seed ${seed}`);
        assert.equal(summary.digest, expSeed.digest, `seed ${seed}: digest diverged from lantern-audio-expected.json`);
        assert.deepEqual(summary.revisions, expSeed.revisions, `seed ${seed}: commit SHAs diverged`);
        assert.deepEqual(summary.book_interval_2_to_3_frames, expSeed.book_interval_2_to_3_frames);
        assert.deepEqual(summary.interview_interval_2_to_3_frames, expSeed.interview_interval_2_to_3_frames);
      }
    } finally {
      first.dispose();
      second.dispose();
    }
  }

  // Negative control: deliberately wrong pause rule MUST fail independent measurement.
  let negativeControlRejected = false;
  const wrongRuleFixture = generate(1, 'small', { C: rules.B + ' // wrong pause rule' });
  try {
    assert.throws(() => measure(wrongRuleFixture), /book 6000/);
    negativeControlRejected = true;
    wrongRuleFixture.verify();
  } finally {
    wrongRuleFixture.dispose();
  }
  assert.equal(negativeControlRejected, true, 'wrong pause rule must fail independent measurement');

  return {
    schema_version: 'darkmatter.lantern_replay.v1',
    fixture: true,
    mobile,
    decoy,
    target,
    sample_rate_hz: 48000,
    negative_control_rejected: negativeControlRejected,
    seeds: seedResults,
  };
}

const isMain = process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1];
if (isMain) {
  const verifyExpected = !process.argv.includes('--emit-expected');
  const report = runLanternReplay({ verifyExpected });
  process.stdout.write(JSON.stringify(report, null, 2) + '\n');
}
