import test from 'node:test';
import assert from 'node:assert/strict';
import { generate, measure, rules } from './estate.mjs';
import { runLanternReplay } from './replay-lantern.mjs';

for (const seed of [1, 2]) test('independent checkout and impulse oracle seed ' + seed, t => {
  const a = generate(seed);
  t.after(a.dispose);
  const b = generate(seed);
  t.after(b.dispose);
  assert.equal(a.digest, b.digest);
  const observed = measure(a);
  for (const kind of ['book', 'interview']) {
    assert.deepEqual(observed.filter(x => x.kind === kind).map(x => x.frames), a.manifest[kind]);
  }
  assert.equal(a.manifest.revisions.C.parent === a.manifest.revisions.B.sha, seed === 1);
  assert.equal(a.manifest.evidence_classification.fixture_only, true);
  assert.equal(a.manifest.evidence_classification.measured_playback.sample_rate_hz, 48000);
  assert.equal(a.manifest.evidence_classification.static_imports.length, 4);
  assert.equal(a.manifest.evidence_classification.deployment_references.length, 3);
  console.log(JSON.stringify({ seed, digest: a.digest, observed }));
  a.verify();
});

test('mutation control rejects a broad repair', t => {
  const fixture = generate(1, 'small', { C: rules.B + ' // wrong' });
  t.after(fixture.dispose);
  assert.throws(() => measure(fixture), /book 6000/);
});

test('single reset-and-replay command matches checked-in expected manifest across seeds and controls', () => {
  const report = runLanternReplay({ seeds: [1, 2], verifyExpected: true });
  assert.equal(report.fixture, true);
  assert.equal(report.sample_rate_hz, 48000);
  assert.equal(report.negative_control_rejected, true);
  assert.deepEqual(report.seeds['1'].book_interval_2_to_3_frames, [288000, 18000, 288000]);
  assert.deepEqual(report.seeds['1'].interview_interval_2_to_3_frames, [288000, 18000, 18000]);
  assert.equal(report.seeds['2'].reordered_repositories, true);
  assert.equal(report.seeds['2'].unrelated_commit_before_C, true);
});
