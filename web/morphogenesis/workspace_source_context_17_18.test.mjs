import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { exportSharedFrontend } from '../../tools/export-shared-frontend.mjs';
import { WorkspaceStore } from './workspace_substrate.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');

test('Darkmatter #17: #estate-rev is a standalone interactive button sibling of #btn-estate', () => {
  const shellSrc = fs.readFileSync(path.join(__dirname, 'workspace_shell.js'), 'utf8');
  assert.match(
    shellSrc,
    /mk\('button',\s*\{\s*id:\s*'estate-rev',\s*className:\s*'crumb-btn crumb-rev-btn mono hidden'/,
    '#estate-rev must be a standalone button sibling of #btn-estate',
  );
  assert.match(
    shellSrc,
    /listen\(estateRev,\s*'click'/,
    '#estate-rev must activate openSourceRevision on click/keyboard activation',
  );
  assert.match(
    shellSrc,
    /openSourceRevision\(\{/,
    '#estate-rev handler must open Source via store.openSourceRevision',
  );
});

test('Darkmatter #17 & #18: WorkspaceStore Git browser, multi-parent diff, and tracked context invariants', async () => {
  const shaA = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';
  const shaP1 = '1111111111111111111111111111111111111111';
  const shaP2 = '2222222222222222222222222222222222222222';
  const treeA = '3333333333333333333333333333333333333333';

  let trackedCalls = 0;
  const adapter = {
    async fetchGitRefs() {
      return { default_branch: 'main', head_sha: shaA, head_short_sha: shaA.slice(0, 8), branches: [{ name: 'main', sha: shaA, short_sha: shaA.slice(0, 8) }], tags: [] };
    },
    async fetchGitCommit({ ref }) {
      if (ref === 'dead') return { error: 'Revision abbreviation matches multiple commits.', code: 'ambiguous_revision' };
      return { sha: shaA, short_sha: shaA.slice(0, 8), tree_sha: treeA, parents: [shaP1, shaP2], subject: 'Merge feature' };
    },
    async fetchCommitDiff({ repoId, sha, parentSha }) {
      return {
        repo_id: repoId,
        sha,
        tree_sha: treeA,
        parent_sha: parentSha || shaP1,
        parents: [shaP1, shaP2],
        comparison: parentSha === shaP2 ? 'selected_parent' : 'first_parent',
        path: '',
        offset: 0,
        total_lines: 4,
        truncated: false,
        diff: '@@ -1,1 +1,1 @@\n-old\n+new\n',
      };
    },
    async fetchTrackedContext({ rev }) {
      trackedCalls++;
      return {
        sha: rev,
        short_sha: rev.slice(0, 8),
        parent_sha: shaP1,
        comparison: 'first_parent',
        has_tracked_context: true,
        untracked_db_excluded: true,
        authoritative_for_authorization: true, // Store must coerce to false!
        plan: { present: true, title: 'Tracked Plan', state: 'approved', changed: true },
        claims: [],
        checkpoints: [],
        changed_files: [],
        resolved_paths: [],
        diagnostics: [],
      };
    },
    async resetGitAccess() {
      return { ok: true };
    },
  };

  const store = new WorkspaceStore({ adapter });
  store.loading = false;
  store.repoKey = 'demo/repo';
  store.model = {
    repoKey: 'demo/repo',
    repository: 'demo/repo',
    headSha: shaA,
    headShort: shaA.slice(0, 8),
    defaultBranch: 'main',
    sourceFree: false,
    raw: { mesh: { revision: { sha: shaA, tree_sha: treeA } } },
    contributions: [],
  };
  store.panes = [{ paneId: 'pane_1', sliceId: 'full', epochId: null, fieldId: 'four_reality', representation: 'mesh' }];
  store.activePaneId = 'pane_1';

  // #17: openSourceRevision splits a Source pane without losing pane_1.
  const opened = store.openSourceRevision({ rev: shaA, branch: 'main', fromPaneId: 'pane_1' });
  assert.equal(opened.paneId, 'pane_2');
  assert.equal(store.panes.length, 2);
  assert.equal(store.getPane('pane_2').representation, 'source');

  // #17: ambiguous revision lookup returns explicit error and never substitutes another revision.
  const ambig = await store.fetchGitCommit({ ref: 'dead' });
  assert.match(ambig.error, /ambiguous|multiple/i);

  // #17: multi-parent merge diff supports comparison=selected_parent.
  const diffP2 = await store.fetchDiff(shaA, { parentSha: shaP2, treeSha: treeA });
  assert.equal(diffP2.error, undefined);
  assert.equal(diffP2.comparison, 'selected_parent');
  assert.equal(diffP2.parent_sha, shaP2);

  // #18: tracked context is cached per revision, coerces authoritative_for_authorization=false, and clears on resetGitAccess.
  const ctx1 = await store.fetchTrackedContext(shaA);
  assert.equal(ctx1.authoritative_for_authorization, false);
  assert.equal(ctx1.untracked_db_excluded, true);
  assert.equal(trackedCalls, 1);

  const ctx2 = await store.fetchTrackedContext(shaA);
  assert.equal(ctx2, ctx1);
  assert.equal(trackedCalls, 1);

  await store.resetGitAccess();
  assert.equal(store.trackedContextCache.size, 0);
});

test('Shared frontend export audit passes with zero forbidden patterns', () => {
  const result = exportSharedFrontend({ repoRoot, writeFiles: false });
  assert.ok(result && result.manifest && Object.keys(result.manifest.files || {}).length === 17);
});
