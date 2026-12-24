import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';

export const digest = data => createHash('sha256').update(data).digest('hex');
export const mobile = 'lantern-audio/reader-mobile';
export const decoy = 'lantern-studios/reader-mobile';
export const target = 'audio/exporter.mjs';

function fingerprint(path) {
  const entries = readdirSync(path, { withFileTypes: true }).map(file => {
    const child = join(path, file.name);
    return [file.name, file.isDirectory() ? fingerprint(child) : digest(readFileSync(child))];
  });
  return digest(JSON.stringify(entries));
}

export function git(cwd, stamp, ...args) {

  return execFileSync('git', args, {
    cwd, encoding: 'utf8', env: {
      PATH: process.env.PATH, GIT_CONFIG_NOSYSTEM: '1', GIT_CONFIG_GLOBAL: '/dev/null',
      GIT_AUTHOR_NAME: 'Fin Edge', GIT_COMMITTER_NAME: 'River Ash',
      GIT_AUTHOR_EMAIL: 'fin@example.invalid', GIT_COMMITTER_EMAIL: 'river@example.invalid',
      GIT_AUTHOR_DATE: stamp, GIT_COMMITTER_DATE: stamp, LC_ALL: 'C',
    },
  }).trimEnd();
}

const paths = {
  'platform-infra': { 'storage.tf': 'resource "aws_s3_bucket" "audio" { bucket = "lantern-assets" }' },
  'catalog-deploy': { 'catalog.yaml': `apiVersion: apps/v1
kind: Deployment
metadata: { name: catalog-api }
spec:
  selector: { matchLabels: { app: catalog-api } }
  template:
    metadata: { labels: { app: catalog-api } }
    spec:
      containers:
      - name: catalog-api
        image: registry.invalid/catalog-api:v1
        env: [{ name: STORAGE, value: lantern-assets }]` },
  'catalog-api': { 'service.mjs': `export const route = '/manifest/second-light';
export const manifest = { edition: 'second-light', asset: 'https://lantern-assets.invalid/second-light' };` },
};

const application = {
  'book/download.mjs': `import { render } from '../audio/exporter.mjs';
export const download = gap => render('book', gap);`,
  'interview/download.mjs': `import { render } from '../audio/exporter.mjs';
export const download = gap => render('interview', gap);`,
  'player.mjs': `import { download as book } from './book/download.mjs';
import { download as interview } from './interview/download.mjs';
export const manifest = '/manifest/second-light';
export const play = (kind, gap) => ({book, interview})[kind](gap);`,
};

export const rules = {
  A: 'return gap;',
  B: 'return gap >= 2000 ? 375 : gap;',
  C: "return kind === 'interview' && gap >= 2000 ? 375 : gap;",
};
const exporter = rule => `function interval(kind, gap) {
  ${rule}
}
export function render(kind, gap) {
  const pcm = new Int16Array(480000);
  let frame = 0;
  for (const [index, delta] of [0, 375, interval(kind, gap), 375, 375].entries()) {
    frame += 48 * delta;
    pcm[frame] = 100 + index;
  }
  return pcm;
}`;

function write(root, files) {
  for (const [path, source] of Object.entries(files)) {
    mkdirSync(dirname(join(root, path)), { recursive: true });
    writeFileSync(join(root, path), source + '\n');
  }
}

export function generate(seed = 1, profile = 'small', overrides = {}) {
  assert.ok(Number.isSafeInteger(seed) && seed > 0);
  const [orgs, total] = { small: [3, 8], medium: [10, 16], large: [28, 550] }[profile];
  const root = mkdtempSync(join(tmpdir(), 'estate-'));
  const revisions = {};
  const records = {};
  const keys = [...Object.keys(paths).map(repo => 'lantern-audio/' + repo), mobile,
    decoy, 'lantern-studios/session-editor', 'lantern-distribution/asset-origin', 'lantern-distribution/edge-delivery'];
  const repositories = [];
  let tick = 0;
  for (let i = 0; i < total; i++) {
    const key = keys[i] || 'studio-' + ((i - keys.length) % (orgs - 3)) + '/recording-library-' + i;
    const [org, name] = key.split('/');
    const dir = join(root, key);
    let head;
    if (i < keys.length) {
      mkdirSync(dir, { recursive: true });
      git(dir, '', 'init', '--quiet', '--object-format=sha1', '--template=', '-b', 'main');
      function commit(subject, files) {
        write(dir, files);
        const date = new Date(Date.UTC(2025, 0, 1, 0, tick++)).toISOString();
        git(dir, date, 'add', '.');
        git(dir, date, 'commit', '--quiet', '-m', subject);
        const [sha, tree_sha, parent] = git(dir, date, 'log', '-1', '--format=%H %T %P').split(' ');
        return { sha, tree_sha, parent: parent || null, subject, date };
      }
      if (key === mobile) {
        for (const id of ['A', 'B', 'C']) {
          if (id === 'C' && seed % 2 === 0) commit('Update credits', { 'credits.md': 'A recording' });
          head = commit({ A: 'Preserve timing', B: 'Tighten download pauses', C: 'Limit edits to interviews' }[id],
            { ...(id === 'A' ? application : {}), [target]: exporter(overrides[id] || rules[id]) });
          revisions[id] = head;
          records[id] = { ...head, fixture: true, repository: key, path: target,
            task: 'timing-' + id, grant: 'grant-' + id, agent: 'agent-' + id,
            reviewer: 'Robin Dew', committer: 'River Ash', contributor: 'Mara Vale',
            instruction_author: seed % 2 ? 'Mara Vale' : 'Fran West',
            instruction: { A: 'Keep authored spacing.',
              B: 'For every download, shorten pauses of two seconds or more to 375 milliseconds.',
              C: 'Shorten interviews only. Keep authored timing for other formats.' }[id],
            checks: id === 'B' ? ['interview'] : ['book', 'interview'] };
        }
      } else {
        head = commit('Initial edition', key === decoy ? { [target]: exporter(rules.A) } :
          paths[name] || { 'index.mjs': 'export const edition = "second-light";' });
      }
    }
    repositories.push({ repo_key: key, repo_id: key, repository: key, organization_id: org,
      organization_name: org.split('-').map(w => w[0].toUpperCase() + w.slice(1)).join(' '),
      organization_slug: org, head_short: head?.sha.slice(0, 8), revision: head,
      module_count: key === mobile ? 4 : 1 });
  }
  if (seed % 2 === 0) repositories.reverse();
  const evidence_classification = {
    fixture_only: true,
    measured_playback: {
      sample_rate_hz: 48000,
      source: 'independent_48khz_impulse_oracle',
      book_interval_2_to_3_frames: { A: 288000, B: 18000, C: 288000 },
      interview_interval_2_to_3_frames: { A: 288000, B: 18000, C: 18000 },
      fixed_other_intervals_frames: [18000, 18000, 18000],
      impulse_markers: [100, 101, 102, 103, 104],
    },
    static_imports: [
      { repository: mobile, from: 'book/download.mjs', to: target, kind: 'static_import' },
      { repository: mobile, from: 'interview/download.mjs', to: target, kind: 'static_import' },
      { repository: mobile, from: 'player.mjs', to: 'book/download.mjs', kind: 'static_import' },
      { repository: mobile, from: 'player.mjs', to: 'interview/download.mjs', kind: 'static_import' },
    ],
    deployment_references: [
      { repository: 'lantern-audio/platform-infra', file: 'storage.tf', role: 'storage', kind: 'deployment_reference' },
      { repository: 'lantern-audio/catalog-deploy', file: 'catalog.yaml', role: 'deployment', kind: 'deployment_reference' },
      { repository: 'lantern-audio/catalog-api', file: 'service.mjs', role: 'catalog', kind: 'deployment_reference' },
    ],
  };
  const manifest = { schema: 'engineering.fixture.v1', fixture: true, seed, profile, repositories,
    revisions, records, target, mobile, decoy, rate: 48000, book: [288000, 18000, 288000],
    interview: [288000, 18000, 18000], evidence_classification };
  const bytes = JSON.stringify(manifest, null, 2);
  writeFileSync(join(root, 'manifest.json'), bytes);
  const before = fingerprint(root);
  return { root, manifest, digest: digest(bytes),
    verify: () => assert.equal(fingerprint(root), before, 'observer changed fixture bytes'),
    dispose: () => rmSync(root, { recursive: true, force: true }) };
}



export function measure({ root, manifest }) {
  const results = [];
  for (const [i, revision] of Object.values(manifest.revisions).entries()) {
    const run = mkdtempSync(join(tmpdir(), 'play-'));
    try {
      const project = join(root, mobile);
      const read = path => git(project, '', 'show', revision.sha + ':' + path);
      write(run, Object.fromEntries([...Object.keys(application), target].map(path => [path, read(path)])));
      const output = execFileSync(process.execPath, ['--input-type=module', '-e', `
        import { play } from './player.mjs';
        import { render } from './audio/exporter.mjs';
        for (const gap of [6000, 1999, 2000, 375]) {
          for (const kind of ['book', 'interview', 'unknown']) {
            const samples = kind === 'unknown' ? render(kind, gap) : play(kind, gap);
            process.stdout.write(Buffer.from(samples.buffer));
          }
        }`], { cwd: run, env: {}, maxBuffer: 16 << 20 });
      let offset = 0;
      for (const gap of [6000, 1999, 2000, 375]) {
        for (const kind of ['book', 'interview', 'unknown']) {
          const hits = [];
          for (let j = 0; j < 480000; j++, offset += 2) {
            const value = output.readInt16LE(offset);
            if (value) hits.push([j, value]);
          }
          assert.deepEqual(hits.map(h => h[1]), [100, 101, 102, 103, 104]);
          const expected = gap < 2000 ? gap * 48 :
            (i === 1 || (i === 2 && kind === 'interview')) ? 18000 : gap * 48;
          const intervals = hits.slice(1).map(([frame], n) => frame - hits[n][0]);
          assert.deepEqual(intervals, [18000, expected, 18000, 18000], revision.sha + ' ' + kind + ' ' + gap);
          if (gap === 6000) results.push({ revision: revision.sha, kind, frames: intervals[1] });
        }
      }
      assert.equal(offset, output.length);
    } finally { rmSync(run, { recursive: true, force: true }); }
  }
  return results;
}
