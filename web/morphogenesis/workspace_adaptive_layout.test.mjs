import test from 'node:test';
import assert from 'node:assert/strict';

import {
  WORKSPACE_CHROME_PROFILE,
  composeAdaptiveWorkspaceLayout,
} from './workspace_shell.js';

test('adaptive workspace layout preserves quiet default, caps panes, and carries user selection', () => {
  assert.equal(WORKSPACE_CHROME_PROFILE.default_mode, 'quiet');
  assert.equal(WORKSPACE_CHROME_PROFILE.max_visible_panes, 4);

  const single = composeAdaptiveWorkspaceLayout({
    panes: [{ id: 'p1', representation: 'mesh' }],
    activeSliceId: 'slice_scc',
    selectedSubjectId: 'comp:internal/scene',
  });
  assert.equal(single.grid, 'single');
  assert.equal(single.chrome_mode, 'quiet');
  assert.equal(single.preserved_selection_id, 'comp:internal/scene');
  assert.equal(single.panes[0].slice_id, 'slice_scc');

  const quad = composeAdaptiveWorkspaceLayout({
    panes: [
      { id: 'p1', representation: 'mesh' },
      { id: 'p2', representation: 'matrix' },
      { id: 'p3', representation: 'tree' },
      { id: 'p4', representation: 'source' },
      { id: 'p5', representation: 'history' },
    ],
    activeSliceId: 'slice_scc',
    selectedSubjectId: 'comp:internal/scene',
  });
  assert.equal(quad.grid, 'quad_4');
  assert.equal(quad.pane_count, 4);
  assert.equal(quad.preserved_selection_id, 'comp:internal/scene');
});
