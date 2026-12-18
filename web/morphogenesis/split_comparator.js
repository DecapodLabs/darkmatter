import { COUNTERFACTUAL_BANNER_TEXT, COUNTERFACTUAL_EPISTEMIC_CLASS } from './reasoning_program.js';

export const SPLIT_MODES = Object.freeze({
  OFF: 'off',
  REVISION_AB: 'revision_ab',
  OBSERVED_VS_COUNTERFACTUAL: 'observed_vs_counterfactual',
});

export const SPLIT_MIN_RATIO = 0.25;
export const SPLIT_MAX_RATIO = 0.75;
export const SPLIT_DEFAULT_RATIO = 0.50;

export function clampSplitRatio(ratio) {
  const r = Number(ratio);
  if (!Number.isFinite(r)) return SPLIT_DEFAULT_RATIO;
  return Math.max(SPLIT_MIN_RATIO, Math.min(SPLIT_MAX_RATIO, r));
}





export function computeDualScissorRects(fbWidth, fbHeight, splitRatio = SPLIT_DEFAULT_RATIO) {
  const w = Math.max(2, Math.floor(Number(fbWidth) || 2));
  const h = Math.max(2, Math.floor(Number(fbHeight) || 2));
  const ratio = clampSplitRatio(splitRatio);
  const seamPx = Math.max(1, Math.round(w >= 1600 ? 2 : 1));
  const leftW = Math.max(1, Math.floor(w * ratio) - Math.floor(seamPx / 2));
  const rightX = Math.min(w - 1, leftW + seamPx);
  const rightW = Math.max(1, w - rightX);

  return {
    ratio,
    seamPx,
    left: {
      x: 0,
      y: 0,
      w: leftW,
      h,
      aspect: leftW / Math.max(1, h),
    },
    right: {
      x: rightX,
      y: 0,
      w: rightW,
      h,
      aspect: rightW / Math.max(1, h),
    },
  };
}





export function mapSplitPointerHit(cssX, cssY, cssW, cssH, splitRatio = SPLIT_DEFAULT_RATIO) {
  const w = Math.max(2, Number(cssW) || 2);
  const h = Math.max(2, Number(cssH) || 2);
  const ratio = clampSplitRatio(splitRatio);
  const splitX = w * ratio;
  if (cssX < splitX) {
    return {
      pane: 'left',
      localX: Math.max(0, cssX),
      localY: Math.max(0, cssY),
      paneW: Math.max(1, splitX),
      paneH: h,
      ndcX: (cssX / Math.max(1, splitX)) * 2 - 1,
      ndcY: 1 - (cssY / Math.max(1, h)) * 2,
    };
  }
  const paneW = Math.max(1, w - splitX);
  const localX = Math.max(0, cssX - splitX);
  return {
    pane: 'right',
    localX,
    localY: Math.max(0, cssY),
    paneW,
    paneH: h,
    ndcX: (localX / paneW) * 2 - 1,
    ndcY: 1 - (cssY / Math.max(1, h)) * 2,
  };
}




export function getSplitPaneContracts(mode, meta = {}) {
  const m = String(mode || SPLIT_MODES.OFF).trim().toLowerCase();
  if (m === SPLIT_MODES.OBSERVED_VS_COUNTERFACTUAL) {
    const revShort = String(meta.rev || '').slice(0, 10) || 'pinned';
    return {
      active: true,
      mode: SPLIT_MODES.OBSERVED_VS_COUNTERFACTUAL,
      singleWebGLContext: true,
      cameraSynchronized: true,
      left: {
        id: 'left',
        badge: 'OBSERVED',
        title: `Observed Committed Graph (${revShort})`,
        epistemicClass: 'observed_committed',
        isHypothetical: false,
      },
      right: {
        id: 'right',
        badge: 'HYPOTHETICAL COPY',
        title: COUNTERFACTUAL_BANNER_TEXT,
        epistemicClass: COUNTERFACTUAL_EPISTEMIC_CLASS,
        isHypothetical: true,
        mutatesRepository: false,
        governanceAuthority: 'none',
      },
    };
  }
  if (m === SPLIT_MODES.REVISION_AB) {
    const revA = String(meta.revA || 'base').slice(0, 10);
    const revB = String(meta.revB || 'target').slice(0, 10);
    return {
      active: true,
      mode: SPLIT_MODES.REVISION_AB,
      singleWebGLContext: true,
      cameraSynchronized: true,
      left: {
        id: 'left',
        badge: 'REV A',
        title: `Revision A (${revA})`,
        epistemicClass: 'observed_committed',
        isHypothetical: false,
      },
      right: {
        id: 'right',
        badge: 'REV B',
        title: `Revision B (${revB})`,
        epistemicClass: 'observed_committed',
        isHypothetical: false,
      },
    };
  }
  return {
    active: false,
    mode: SPLIT_MODES.OFF,
    singleWebGLContext: true,
    cameraSynchronized: false,
    left: null,
    right: null,
  };
}





export class SplitLensController {
  constructor() {
    this.mode = SPLIT_MODES.OFF;
    this.ratio = SPLIT_DEFAULT_RATIO;
    this.meta = {};
    this.lastSelectedId = null;
    this.lastSelectedPane = null;
  }

  activate(mode, meta = {}) {
    if (mode !== SPLIT_MODES.REVISION_AB && mode !== SPLIT_MODES.OBSERVED_VS_COUNTERFACTUAL) {
      return this.deactivate();
    }
    this.mode = mode;
    this.meta = { ...meta };
    return this.getState();
  }

  deactivate() {
    this.mode = SPLIT_MODES.OFF;
    this.meta = {};
    this.lastSelectedPane = null;
    return this.getState();
  }

  setRatio(ratio) {
    this.ratio = clampSplitRatio(ratio);
    return this.ratio;
  }

  propagateSelection(canonicalId, sourcePane = 'left') {
    this.lastSelectedId = canonicalId || null;
    this.lastSelectedPane = canonicalId ? sourcePane : null;
    return {
      selectedId: this.lastSelectedId,
      sourcePane: this.lastSelectedPane,
      mirroredPane: sourcePane === 'left' ? 'right' : 'left',
    };
  }

  getState() {
    return {
      mode: this.mode,
      active: this.mode !== SPLIT_MODES.OFF,
      ratio: this.ratio,
      selectedId: this.lastSelectedId,
      selectedPane: this.lastSelectedPane,
      contracts: getSplitPaneContracts(this.mode, this.meta),
    };
  }
}
