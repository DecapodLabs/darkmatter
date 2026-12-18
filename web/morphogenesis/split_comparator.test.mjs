import test from 'node:test';
import assert from 'node:assert/strict';

import {
  SPLIT_MODES,
  computeDualScissorRects,
  mapSplitPointerHit,
  getSplitPaneContracts,
  SplitLensController,
} from './split_comparator.js';

test('computeDualScissorRects produces non-overlapping single-context pixel panes', () => {
  const rects = computeDualScissorRects(2560, 1560, 0.5);
  assert.equal(rects.left.x, 0);
  assert.equal(rects.left.y, 0);
  assert.equal(rects.left.h, 1560);
  assert.equal(rects.right.h, 1560);
  assert.ok(rects.left.w > 1200 && rects.right.w > 1200);
  assert.equal(rects.left.w + rects.seamPx + rects.right.w, 2560);
  assert.ok(rects.right.x > rects.left.w);


  const clamped = computeDualScissorRects(1000, 600, 0.99);
  assert.equal(clamped.ratio, 0.75);
});

test('mapSplitPointerHit and SplitLensController preserve epistemic banner and reversible selection', () => {
  const leftHit = mapSplitPointerHit(200, 300, 1000, 600, 0.5);
  assert.equal(leftHit.pane, 'left');
  assert.equal(leftHit.paneW, 500);
  assert.equal(leftHit.localX, 200);

  const rightHit = mapSplitPointerHit(750, 300, 1000, 600, 0.5);
  assert.equal(rightHit.pane, 'right');
  assert.equal(rightHit.paneW, 500);
  assert.equal(rightHit.localX, 250);

  const ctrl = new SplitLensController();
  const state = ctrl.activate(SPLIT_MODES.OBSERVED_VS_COUNTERFACTUAL, { rev: '0e7213a40d1234' });
  assert.equal(state.active, true);
  assert.equal(state.contracts.singleWebGLContext, true);
  assert.equal(state.contracts.cameraSynchronized, true);
  assert.equal(state.contracts.left.isHypothetical, false);
  assert.equal(state.contracts.right.isHypothetical, true);
  assert.equal(state.contracts.right.title, 'HYPOTHETICAL STRUCTURAL PERTURBATION (COPY)');
  assert.equal(state.contracts.right.mutatesRepository, false);

  const prop = ctrl.propagateSelection('mod::src/error', 'right');
  assert.equal(prop.selectedId, 'mod::src/error');
  assert.equal(prop.mirroredPane, 'left');

  const off = ctrl.deactivate();
  assert.equal(off.active, false);
  assert.equal(off.mode, SPLIT_MODES.OFF);

  const ab = getSplitPaneContracts(SPLIT_MODES.REVISION_AB, { revA: '1111111', revB: '2222222' });
  assert.equal(ab.active, true);
  assert.equal(ab.left.badge, 'REV A');
  assert.equal(ab.right.badge, 'REV B');
});
