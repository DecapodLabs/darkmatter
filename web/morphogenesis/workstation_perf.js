export const WORKSTATION_PERF_SCHEMA = 'darkmatter.workstation_perf.v1';

export const WORKSTATION_PERF_BUDGETS = Object.freeze({
  inputAckP95Ms: 50,
  warmNavigationP95Ms: 100,
  frameBudget60HzMs: 16.7,
  maxIdleRafHz: 2.0,
  maxHiddenRafHz: 0.0,
  maxSampleHistory: 256,
});

function summarize(values) {
  if (!Array.isArray(values) || values.length === 0) {
    return { count: 0, min_ms: null, p50_ms: null, p95_ms: null, p99_ms: null, max_ms: null };
  }
  const sorted = [...values].filter((v) => Number.isFinite(v) && v >= 0).sort((a, b) => a - b);
  if (sorted.length === 0) {
    return { count: 0, min_ms: null, p50_ms: null, p95_ms: null, p99_ms: null, max_ms: null };
  }
  const pct = (p) => {
    const idx = Math.min(sorted.length - 1, Math.max(0, Math.ceil(p * sorted.length) - 1));
    return Number(sorted[idx].toFixed(2));
  };
  return {
    count: sorted.length,
    min_ms: Number(sorted[0].toFixed(2)),
    p50_ms: pct(0.5),
    p95_ms: pct(0.95),
    p99_ms: pct(0.99),
    max_ms: Number(sorted[sorted.length - 1].toFixed(2)),
  };
}

function pushBounded(list, value, maxLen) {
  if (!Number.isFinite(value) || value < 0) return;
  list.push(value);
  if (list.length > maxLen) list.splice(0, list.length - maxLen);
}

/**
 * Local opt-in performance & resource instrumentation (#118 / #124).
 * Zero network upload, zero persistent browser storage, zero source/log/identifier capture.
 */
export function createWorkstationPerfMonitor({
  now = () => (typeof performance !== 'undefined' ? performance.now() : Date.now()),
  maxSamples = WORKSTATION_PERF_BUDGETS.maxSampleHistory,
} = {}) {
  const bootStartedAt = now();
  let interactiveMs = null;
  const inputAckSamples = [];
  const warmNavSamples = [];
  const frameDeltaSamples = [];
  let droppedFrames = 0;
  let idleFramesWhileHidden = 0;
  let renderWakeCount = 0;
  let exportOptIn = false;

  return Object.freeze({
    markInteractive() {
      if (interactiveMs === null) {
        interactiveMs = Number(Math.max(0, now() - bootStartedAt).toFixed(2));
      }
      return interactiveMs;
    },
    recordInputAck(durationMs) {
      pushBounded(inputAckSamples, Number(durationMs), maxSamples);
    },
    recordWarmNavigation(durationMs) {
      pushBounded(warmNavSamples, Number(durationMs), maxSamples);
    },
    recordFrame(deltaMs, { hidden = false } = {}) {
      const ms = Number(deltaMs);
      if (!Number.isFinite(ms) || ms < 0) return;
      pushBounded(frameDeltaSamples, ms, maxSamples);
      if (ms > WORKSTATION_PERF_BUDGETS.frameBudget60HzMs * 1.25) droppedFrames += 1;
      if (hidden) idleFramesWhileHidden += 1;
    },
    recordRenderWake() {
      renderWakeCount += 1;
    },
    setOptInExport(enabled) {
      exportOptIn = Boolean(enabled);
    },
    isOptInExportEnabled() {
      return exportOptIn;
    },
    snapshot() {
      const input = summarize(inputAckSamples);
      const nav = summarize(warmNavSamples);
      const frame = summarize(frameDeltaSamples);
      return Object.freeze({
        schema_version: WORKSTATION_PERF_SCHEMA,
        local_only: true,
        telemetry_upload: false,
        opt_in_export: exportOptIn,
        cold_interactive_ms: interactiveMs,
        input_ack: input,
        warm_navigation: nav,
        frame_pacing: frame,
        dropped_frames: droppedFrames,
        hidden_frames: idleFramesWhileHidden,
        render_wakes: renderWakeCount,
        budgets: {
          input_ack_p95_pass: input.p95_ms === null ? null : input.p95_ms <= WORKSTATION_PERF_BUDGETS.inputAckP95Ms,
          warm_navigation_p95_pass: nav.p95_ms === null ? null : nav.p95_ms <= WORKSTATION_PERF_BUDGETS.warmNavigationP95Ms,
          hidden_zero_frames_pass: idleFramesWhileHidden === 0,
        },
        privacy: Object.freeze({
          contains_source_code: false,
          contains_logs: false,
          contains_user_identifiers: false,
        }),
      });
    },
    exportSanitizedJSON() {
      if (!exportOptIn) {
        return { ok: false, reason: 'opt_in_required', json: null };
      }
      return { ok: true, reason: null, json: JSON.stringify(this.snapshot(), null, 2) };
    },
    reset() {
      inputAckSamples.length = 0;
      warmNavSamples.length = 0;
      frameDeltaSamples.length = 0;
      droppedFrames = 0;
      idleFramesWhileHidden = 0;
      renderWakeCount = 0;
    },
  });
}

/**
 * Visibility-aware, demand-driven render loop scheduler (#118 / #124).
 * Drops RAF to 0 Hz when document is hidden, pane is obscured, or scene reaches rest.
 */
export function createVisibilityRenderScheduler({
  doc = typeof document !== 'undefined' ? document : null,
  requestFrame = (cb) => (typeof requestAnimationFrame === 'function' ? requestAnimationFrame(cb) : 0),
  cancelFrame = (id) => { if (typeof cancelAnimationFrame === 'function') cancelAnimationFrame(id); },
  now = () => (typeof performance !== 'undefined' ? performance.now() : Date.now()),
  idleSettleMs = 650,
  onTick = () => false,
  perfMonitor = null,
} = {}) {
  let rafId = 0;
  let destroyed = false;
  let suspended = false;
  let lastActivityAt = now();
  let lastFrameAt = 0;
  let dirty = true;
  let frameCount = 0;

  function isHidden() {
    return Boolean(doc && doc.hidden === true);
  }

  function stopLoop() {
    if (rafId) {
      cancelFrame(rafId);
      rafId = 0;
    }
  }

  function step(ts) {
    rafId = 0;
    if (destroyed || suspended || isHidden()) return;
    const currentTs = Number.isFinite(ts) ? ts : now();
    if (lastFrameAt > 0 && perfMonitor) {
      perfMonitor.recordFrame(currentTs - lastFrameAt, { hidden: false });
    }
    lastFrameAt = currentTs;
    frameCount += 1;

    const stillActive = Boolean(onTick(currentTs));
    dirty = false;
    const withinSettle = (currentTs - lastActivityAt) < idleSettleMs;
    if (stillActive || withinSettle || dirty) {
      rafId = requestFrame(step);
    }
  }

  function wake() {
    if (destroyed) return;
    lastActivityAt = now();
    dirty = true;
    if (suspended || isHidden()) return;
    if (!rafId) {
      if (perfMonitor) perfMonitor.recordRenderWake();
      lastFrameAt = 0;
      rafId = requestFrame(step);
    }
  }

  function setSuspended(next) {
    const flag = Boolean(next);
    if (suspended === flag) return;
    suspended = flag;
    if (suspended) stopLoop();
    else wake();
  }

  function onVisibilityChange() {
    if (isHidden()) {
      stopLoop();
    } else if (!suspended) {
      wake();
    }
  }

  if (doc && typeof doc.addEventListener === 'function') {
    doc.addEventListener('visibilitychange', onVisibilityChange);
  }

  return Object.freeze({
    wake,
    setSuspended,
    isRunning: () => rafId !== 0,
    isSuspended: () => suspended || isHidden(),
    getFrameCount: () => frameCount,
    destroy() {
      destroyed = true;
      stopLoop();
      if (doc && typeof doc.removeEventListener === 'function') {
        doc.removeEventListener('visibilitychange', onVisibilityChange);
      }
    },
  });
}
