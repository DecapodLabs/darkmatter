import test from 'node:test';
import assert from 'node:assert/strict';

import {
  SPATIAL_WORKSPACE_CONTRACT,
  verifyOneRealityRepresentationBinding,
} from './workspace_shell.js';

test('one-reality workspace contract verifies coherent revision binding and explicit historical clocks', () => {
  assert.equal(SPATIAL_WORKSPACE_CONTRACT.single_reality_substrate, true);
  assert.equal(SPATIAL_WORKSPACE_CONTRACT.composable_slices, true);

  const ok = verifyOneRealityRepresentationBinding({
    repository: 'DecapodLabs/darkmatter',
    revisionSha: 'rev_head',
    panes: [
      { id: 'p1', representation: 'mesh', revision_sha: 'rev_head' },
      { id: 'p2', representation: 'matrix', revision_sha: 'rev_head' },
      { id: 'p3', representation: 'history', revision_sha: 'rev_old', explicit_historical_clock: true },
    ],
  });
  assert.equal(ok.coherent, true);
  assert.deepEqual(ok.mismatched_pane_ids, []);

  const drift = verifyOneRealityRepresentationBinding({
    repository: 'DecapodLabs/darkmatter',
    revisionSha: 'rev_head',
    panes: [{ id: 'p_bad', representation: 'tree', revision_sha: 'rev_stale' }],
  });
  assert.equal(drift.coherent, false);
  assert.deepEqual(drift.mismatched_pane_ids, ['p_bad']);
});
