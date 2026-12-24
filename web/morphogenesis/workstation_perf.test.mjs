import test from 'node:test';
import assert from 'node:assert/strict';
import {
  WORKSTATION_PERF_SCHEMA,
  createWorkstationPerfMonitor,
  createVisibilityRenderScheduler,
} from './workstation_perf.js';

test('#118 workstation perf monitor: percentiles, budgets, privacy, and opt-in local export', () => {
  let fakeNow = 1000;
  const mon = createWorkstationPerfMonitor({ now: () => fakeNow });
  fakeNow += 145;
  assert.equal(mon.markInteractive(), 145);

  for (const v of [8, 12, 16, 18, 22, 24]) mon.recordInputAck(v);
  for (const v of [20, 28, 35, 42, 48]) mon.recordWarmNavigation(v);
  mon.recordFrame(16.2, { hidden: false });
  mon.recordFrame(16.5, { hidden: false });

  // Export blocked until explicit opt-in
  assert.equal(mon.exportSanitizedJSON().reason, 'opt_in_required');
  mon.setOptInExport(true);
  const exp = mon.exportSanitizedJSON();
  assert.equal(exp.ok, true);

  const parsed = JSON.parse(exp.json);
  assert.equal(parsed.schema_version, WORKSTATION_PERF_SCHEMA);
  assert.equal(parsed.telemetry_upload, false);
  assert.equal(parsed.budgets.input_ack_p95_pass, true);
  assert.equal(parsed.budgets.warm_navigation_p95_pass, true);
  assert.equal(parsed.budgets.hidden_zero_frames_pass, true);
  assert.equal(parsed.privacy.contains_source_code, false);
  assert.equal(parsed.privacy.contains_logs, false);
  assert.equal(parsed.privacy.contains_user_identifiers, false);
});

test('#118 / #124 visibility-aware render scheduler drops to 0 Hz when settled or hidden', () => {
  let fakeNow = 0;
  let queuedCb = null;
  let nextId = 1;
  let canceled = 0;
  const docListeners = new Map();
  const fakeDoc = {
    hidden: false,
    addEventListener(type, fn) { docListeners.set(type, fn); },
    removeEventListener(type) { docListeners.delete(type); },
  };

  let ticks = 0;
  const sched = createVisibilityRenderScheduler({
    doc: fakeDoc,
    now: () => fakeNow,
    idleSettleMs: 100,
    requestFrame: (cb) => { queuedCb = cb; return nextId++; },
    cancelFrame: () => { canceled += 1; queuedCb = null; },
    onTick: () => { ticks += 1; return false; },
  });

  sched.wake();
  assert.equal(sched.isRunning(), true);
  fakeNow = 16;
  queuedCb(fakeNow);
  assert.equal(ticks, 1);
  assert.equal(sched.isRunning(), true, 'still within idleSettleMs');

  // After settle window expires with no activity, scheduler stops requesting frames (0 Hz idle!)
  fakeNow = 150;
  queuedCb(fakeNow);
  assert.equal(ticks, 2);
  assert.equal(sched.isRunning(), false, 'idle scheduler must drop to 0 Hz after settle window');

  // Wake then hide document -> immediate cancel, zero frames while hidden
  sched.wake();
  assert.equal(sched.isRunning(), true);
  fakeDoc.hidden = true;
  docListeners.get('visibilitychange')();
  assert.equal(sched.isRunning(), false);
  assert.ok(canceled >= 1);

  // Visible again -> wakes cleanly
  fakeDoc.hidden = false;
  docListeners.get('visibilitychange')();
  assert.equal(sched.isRunning(), true);

  sched.destroy();
  assert.equal(sched.isRunning(), false);
});
