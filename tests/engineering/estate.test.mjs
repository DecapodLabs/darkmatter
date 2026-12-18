import test from 'node:test';
import assert from 'node:assert/strict';
import { generate, measure, rules } from './estate.mjs';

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
  console.log(JSON.stringify({ seed, digest: a.digest, observed }));
  a.verify();
});

test('mutation control rejects a broad repair', t => {
  const fixture = generate(1, 'small', { C: rules.B + ' // wrong' });
  t.after(fixture.dispose);
  assert.throws(() => measure(fixture), /book 6000/);
});
