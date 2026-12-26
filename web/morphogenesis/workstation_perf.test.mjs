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

test('#124 local_http_adapter subscribeEvents suspends EventSource when hidden and reattaches cleanly with 0 leaked listeners', async () => {
  const { createLocalHttpAdapter } = await import('./local_http_adapter.js');
  const listeners = new Map();
  const fakeDoc = {
    hidden: false,
    addEventListener(type, fn) {
      if (!listeners.has(type)) listeners.set(type, new Set());
      listeners.get(type).add(fn);
    },
    removeEventListener(type, fn) {
      listeners.get(type)?.delete(fn);
    },
    emit(type) {
      for (const fn of [...(listeners.get(type) || [])]) fn();
    },
  };

  const createdStreams = [];
  class FakeEventSource {
    constructor(url) {
      this.url = url;
      this.closed = false;
      this.handlers = new Map();
      createdStreams.push(this);
    }
    addEventListener(type, fn) {
      this.handlers.set(type, fn);
    }
    emit(type, data) {
      if (this.closed) return;
      this.handlers.get(type)?.({ data: JSON.stringify(data) });
    }
    close() {
      this.closed = true;
    }
  }

  const adapter = createLocalHttpAdapter({ baseUrl: '' });
  const received = [];
  const visStates = [];
  const unsub = adapter.subscribeEvents({
    repoId: 'alpha',
    doc: fakeDoc,
    EventSourceImpl: FakeEventSource,
    onEvent: (ev) => received.push(ev),
    onVisibilityChange: (st) => visStates.push(st),
  });

  assert.equal(createdStreams.length, 1);
  assert.equal(createdStreams[0].closed, false);
  createdStreams[0].emit('snapshot_changed', { watermark: 'wm-1' });
  assert.equal(received.length, 1);

  // Hide document -> EventSource closed immediately; 0 events processed while hidden
  fakeDoc.hidden = true;
  fakeDoc.emit('visibilitychange');
  assert.equal(createdStreams[0].closed, true);
  assert.deepEqual(visStates.at(-1), { suspended: true, active: false });

  // Visible again -> fresh EventSource reattaches cleanly without remounting adapter
  fakeDoc.hidden = false;
  fakeDoc.emit('visibilitychange');
  assert.equal(createdStreams.length, 2);
  assert.equal(createdStreams[1].closed, false);
  assert.deepEqual(visStates.at(-1), { suspended: false, active: true });
  createdStreams[1].emit('snapshot_changed', { watermark: 'wm-2' });
  assert.equal(received.length, 2);

  // Unsubscribe closes stream and removes visibility listener cleanly (0 leaks)
  unsub();
  assert.equal(createdStreams[1].closed, true);
  assert.equal(listeners.get('visibilitychange')?.size || 0, 0);
});

test('#124 WorkspaceStore and workstation_shell derived caches remain strictly bounded under burst multi-repo load', async () => {
  const { WorkspaceStore } = await import('./workspace_substrate.js');
  const { createComposableWorkspaceController } = await import('./workstation_shell.js');

  const store = new WorkspaceStore({});
  store.repoKey = 'repo-active';
  store.model = { headShort: 'abc12345', headSha: 'a'.repeat(40), repository: 'repo-active' };
  store.panes = [{ paneId: 'pane_1', sliceId: 'slice_repo', representation: 'mesh', epochId: 'ep_keep', fieldId: 'four_reality' }];

  // Burst 100 entries into every derived cache -> ceilings must never be exceeded
  for (let i = 0; i < 100; i += 1) {
    store._putBoundedCache(store.epochCache, 'epochCache', `repo-${i % 10}:ep_${i}`, { id: i });
    store._putBoundedCache(store.sourceCache, 'sourceCache', `k:src:${i}`, { lines: [i] });
    store._putBoundedCache(store.symbolCache, 'symbolCache', `k:sym:${i}`, { symbols: [i] });
    store._putBoundedCache(store.diffCache, 'diffCache', `k:diff:${i}`, { diff: 'x' });
    store._putBoundedCache(store.trackedContextCache, 'trackedContextCache', `k:ctx:${i}`, { ok: true });
    store._putBoundedCache(store._layoutCache, 'layoutCache', `repo-${i % 10}:head:slice_${i}`, { pos: i });
    store._putBoundedCache(store._tarjanCache, 'tarjanCache', `repo-${i % 10}:head:slice_${i}`, { ord: i });
  }
  store._putBoundedCache(store.epochCache, 'epochCache', 'repo-active:ep_keep', { id: 'keep' });
  store._putBoundedCache(store._layoutCache, 'layoutCache', 'repo-active:abc12345:slice_repo', { pos: 'keep' });

  const before = store.getDerivedCacheStats();
  assert.ok(before.epochCache.entries <= before.epochCache.max);
  assert.ok(before.sourceCache.entries <= before.sourceCache.max);
  assert.ok(before.symbolCache.entries <= before.symbolCache.max);
  assert.ok(before.diffCache.entries <= before.diffCache.max);
  assert.ok(before.trackedContextCache.entries <= before.trackedContextCache.max);
  assert.ok(before.layoutCache.entries <= before.layoutCache.max);
  assert.ok(before.tarjanCache.entries <= before.tarjanCache.max);
  assert.ok(before.totalEvictions > 0, 'expected bounded LRU evictions under burst load');

  // Reclaim preserves active epoch & layout while freeing inactive derived entries
  const reclaimed = store.reclaimDerivedCaches({ preserveActive: true });
  assert.ok(reclaimed.reclaimedEntries > 0);
  assert.equal(store.epochCache.has('repo-active:ep_keep'), true);
  assert.equal(store._layoutCache.has('repo-active:abc12345:slice_repo'), true);
  assert.equal(store.sourceCache.size, 0);
  assert.equal(store.symbolCache.size, 0);
  assert.equal(store.diffCache.size, 0);

  // Composable shell repoContextCache stays strictly bounded across 60 repo switches
  const shell = createComposableWorkspaceController({
    initialScope: { localUserKey: 'dev', canonicalRepoId: 'repo-0', isNativeHost: true },
  });
  for (let i = 1; i <= 60; i += 1) {
    shell.switchRepository(`repo-${i}`);
  }
  const shState = shell.getState();
  assert.ok(shState.repoContextCacheSize <= shState.repoContextCacheMax, `repoContextCache exceeded cap: ${shState.repoContextCacheSize} > ${shState.repoContextCacheMax}`);
});

test('#124 mountWorkspace visibility suspension, setVisible composition, non-destructive derived cache reclaim, and 0 leaked listeners', async () => {
  const { mountWorkspace } = await import('./workspace_shell.js');
  const { createPreviewAdapter } = await import('./preview_adapter.js');

  function makeEl(tag, ownerDoc) {
    const listeners = new Map();
    const attrs = new Map();
    const children = [];
    let classSet = new Set();
    let ownText = '';
    const el = {
      tagName: String(tag).toUpperCase(),
      nodeType: 1,
      ownerDocument: ownerDoc,
      parentNode: null,
      children,
      get firstChild() { return children[0] || null; },
      style: { cssText: '', setProperty() {}, removeProperty() {} },
      id: '',
      dataset: new Proxy({}, {
        set(t, p, v) { t[p] = String(v); return true; },
        get(t, p) { return t[p]; },
      }),
      tabIndex: 0,
      width: 800,
      height: 600,
      clientWidth: 800,
      clientHeight: 600,
      value: '',
      type: '',
      hidden: false,
      disabled: false,
      isConnected: true,
      get textContent() { return children.length ? ownText + children.map((c) => c.textContent).join(' ') : ownText; },
      set textContent(v) { children.length = 0; ownText = String(v ?? ''); },
      get className() { return [...classSet].join(' '); },
      set className(v) { classSet = new Set(String(v || '').split(/\s+/).filter(Boolean)); },
      closest: () => null,
      contains: (n) => n === el || children.some((c) => c.contains?.(n)),
      classList: {
        add: (...cls) => cls.forEach((c) => c && classSet.add(c)),
        remove: (...cls) => cls.forEach((c) => classSet.delete(c)),
        toggle: (c, f) => { const n = f !== undefined ? Boolean(f) : !classSet.has(c); if (n) classSet.add(c); else classSet.delete(c); return n; },
        contains: (c) => classSet.has(c),
      },
      setAttribute(k, v) { attrs.set(k, String(v)); if (k === 'class') el.className = String(v); if (k === 'id') el.id = String(v); },
      getAttribute(k) { return k === 'class' ? el.className : k === 'id' ? el.id : (attrs.has(k) ? attrs.get(k) : null); },
      removeAttribute(k) { attrs.delete(k); },
      appendChild(c) { if (!c) return c; if (c.parentNode && c.parentNode !== el) c.parentNode.removeChild?.(c); c.parentNode = el; children.push(c); return c; },
      append(...ns) { for (const n of ns) if (n && typeof n === 'object') el.appendChild(n); },
      removeChild(c) { const i = children.indexOf(c); if (i >= 0) { children.splice(i, 1); c.parentNode = null; } return c; },
      remove() { el.parentNode?.removeChild?.(el); },
      replaceChildren(...ns) { children.length = 0; ownText = ''; for (const n of ns) el.appendChild(n); },
      addEventListener(type, fn, opts) {
        if (!listeners.has(type)) listeners.set(type, new Set());
        listeners.get(type).add(fn);
        if (opts?.signal) opts.signal.addEventListener('abort', () => listeners.get(type)?.delete(fn), { once: true });
      },
      removeEventListener(type, fn) { listeners.get(type)?.delete(fn); },
      dispatchEvent(ev) { for (const fn of [...(listeners.get(ev.type) || [])]) fn({ preventDefault() {}, stopPropagation() {}, ...ev, target: el }); return true; },
      focus() {},
      getBoundingClientRect: () => ({ left: 0, top: 0, width: 800, height: 600, right: 800, bottom: 600 }),
      querySelectorAll(sel) {
        const out = [];
        const matchOne = (node, p) => {
          if (p.startsWith('#')) return node.id === p.slice(1);
          if (p.startsWith('.')) return node.classList.contains(p.slice(1));
          if (p.startsWith('[') && p.endsWith(']')) {
            const inner = p.slice(1, -1);
            const eq = inner.indexOf('=');
            if (eq < 0) return node.getAttribute(inner) !== null;
            return node.getAttribute(inner.slice(0, eq).trim()) === inner.slice(eq + 1).trim().replace(/^["']|["']$/g, '');
          }
          return node.tagName.toLowerCase() === p.toLowerCase();
        };
        const match = (node) => (sel.match(/(#[^\s.\[]+|\.[^\s.\[]+|\[[^\]]+\]|^[a-zA-Z0-9_-]+)/g) || [sel]).every((t) => matchOne(node, t));
        const walk = (n) => { for (const c of n.children) { if (match(c)) out.push(c); walk(c); } };
        walk(el);
        return out;
      },
      querySelector(sel) { return el.querySelectorAll(sel)[0] || null; },
    };
    return el;
  }

  const docListeners = new Map();
  const winListeners = new Map();
  const fake2d = new Proxy({
    canvas: null, font: '', fillStyle: '', strokeStyle: '', globalAlpha: 1, lineWidth: 1,
    measureText: (t) => ({ width: String(t || '').length * 7 }),
    createLinearGradient: () => ({ addColorStop() {} }),
    createRadialGradient: () => ({ addColorStop() {} }),
  }, { get: (t, p) => (p in t ? t[p] : () => {}) });
  const fakeGl = new Proxy({
    COMPILE_STATUS: 0x8b81, LINK_STATUS: 0x8b82, isContextLost: () => false,
    createShader: () => ({}), getShaderParameter: () => true, getShaderInfoLog: () => '',
    createProgram: () => ({}), getProgramParameter: () => true, getProgramInfoLog: () => '',
    getAttribLocation: () => 0, getUniformLocation: () => ({}), createBuffer: () => ({}),
    createTexture: () => ({}), createFramebuffer: () => ({}), createRenderbuffer: () => ({}),
    checkFramebufferStatus: () => 0x8cd5, readPixels: (_x, _y, _w, _h, _f, _t, b) => { if (b) b.fill(0); },
  }, { get: (t, p) => (p in t ? t[p] : () => {}) });

  const doc = {
    hidden: false,
    activeElement: null,
    body: null,
    createElement(tag) {
      const n = makeEl(tag, doc);
      if (String(tag).toLowerCase() === 'canvas') {
        n.getContext = (type) => (type === 'webgl2' ? fakeGl : type === '2d' ? fake2d : null);
      }
      return n;
    },
    createElementNS(_ns, tag) { return makeEl(tag, doc); },
    createDocumentFragment() { return makeEl('#fragment', doc); },
    querySelectorAll: () => [],
    addEventListener(type, fn, opts) {
      if (!docListeners.has(type)) docListeners.set(type, new Set());
      docListeners.get(type).add(fn);
      if (opts?.signal) opts.signal.addEventListener('abort', () => docListeners.get(type)?.delete(fn), { once: true });
    },
    removeEventListener(type, fn) { docListeners.get(type)?.delete(fn); },
    dispatchVisibility(hidden) {
      doc.hidden = Boolean(hidden);
      for (const fn of [...(docListeners.get('visibilitychange') || [])]) fn({});
    },
  };
  doc.body = makeEl('body', doc);

  const pendingRafs = new Map();
  let nextRafId = 1;
  const win = {
    devicePixelRatio: 1,
    innerWidth: 1280,
    innerHeight: 800,
    addEventListener(type, fn, opts) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      winListeners.get(type).add(fn);
      if (opts?.signal) opts.signal.addEventListener('abort', () => winListeners.get(type)?.delete(fn), { once: true });
    },
    removeEventListener(type, fn) { winListeners.get(type)?.delete(fn); },
    requestAnimationFrame(fn) { const id = nextRafId++; pendingRafs.set(id, fn); return id; },
    cancelAnimationFrame(id) { pendingRafs.delete(id); },
    ResizeObserver: class { observe() {} disconnect() {} },
    console,
  };
  doc.defaultView = win;

  const prevWin = globalThis.window;
  const prevDoc = globalThis.document;
  const prevRAF = globalThis.requestAnimationFrame;
  const prevCAF = globalThis.cancelAnimationFrame;
  const prevRO = globalThis.ResizeObserver;
  globalThis.window = win;
  globalThis.document = doc;
  globalThis.requestAnimationFrame = win.requestAnimationFrame;
  globalThis.cancelAnimationFrame = win.cancelAnimationFrame;
  globalThis.ResizeObserver = win.ResizeObserver;

  const rootEl = makeEl('div', doc);
  let api = null;
  try {
    api = mountWorkspace({ rootEl, adapter: createPreviewAdapter(), initialOptions: { repo: 'darkmatter' } });
    await api.booted;
    const modelBefore = api.store.model;
    const repoBefore = api.store.repoKey;
    api.store._putBoundedCache(api.store.sourceCache, 'sourceCache', 'inactive:file.go', { lines: ['a'] });
    assert.equal(api.getResourceState().visibilitySuspended, false);
    assert.ok(api.getResourceState().derivedCaches.sourceCache.entries >= 1);

    // Hide document -> suspends panes (0 pending RAFs for suspended panes), trims derived caches, preserves core state
    doc.dispatchVisibility(true);
    const hiddenRes = api.getResourceState();
    assert.equal(hiddenRes.visibilitySuspended, true);
    assert.equal(hiddenRes.visibilitySuspendCount, 1);
    assert.equal(hiddenRes.derivedCaches.sourceCache.entries, 0, 'non-active derived sourceCache must trim on hide');
    for (const p of hiddenRes.panes) {
      assert.equal(p.suspended, true);
      assert.equal(p.running, false);
    }
    assert.equal(api.store.model, modelBefore, 'core workspace model preserved without remount');
    assert.equal(api.store.repoKey, repoBefore);

    // Show document -> resumes cleanly without remounting core state
    doc.dispatchVisibility(false);
    const resumedRes = api.getResourceState();
    assert.equal(resumedRes.visibilitySuspended, false);
    assert.equal(resumedRes.visibilityResumeCount, 1);
    assert.equal(api.store.model, modelBefore);

    // Explicit setVisible(false) stays suspended even if document.visibilitychange fires visible
    api.setVisible(false);
    assert.equal(api.getResourceState().visibilitySuspended, true);
    doc.dispatchVisibility(false);
    assert.equal(api.getResourceState().visibilitySuspended, true, 'hidden appRoot must stay suspended across visibilitychange');
    api.setVisible(true);
    assert.equal(api.getResourceState().visibilitySuspended, false);
  } finally {
    if (api) api.destroy();
    globalThis.window = prevWin;
    globalThis.document = prevDoc;
    globalThis.requestAnimationFrame = prevRAF;
    globalThis.cancelAnimationFrame = prevCAF;
    globalThis.ResizeObserver = prevRO;
  }
  assert.equal(docListeners.get('visibilitychange')?.size || 0, 0, '0 leaked visibilitychange listeners after workspace destroy');
});
