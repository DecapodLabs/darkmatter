import test from 'node:test';
import assert from 'node:assert/strict';

import { mountSuperstructure } from './superstructure_controller.js';
import * as rendererMod from './renderer.js';

function createMockDOM({ search = '', hash = '' } = {}) {
  class MockClassList {
    constructor() { this._set = new Set(); }
    _syncFromString(str) { this._set = new Set(String(str || '').split(/\s+/).filter(Boolean)); }
    _toString() { return [...this._set].join(' '); }
    add(...names) { for (const n of names) if (n) this._set.add(n); }
    remove(...names) { for (const n of names) this._set.delete(n); }
    toggle(name, force) {
      const has = this._set.has(name);
      const next = force !== undefined ? Boolean(force) : !has;
      if (next) this._set.add(name); else this._set.delete(name);
      return next;
    }
    contains(name) { return this._set.has(name); }
  }

  class MockNode {
    constructor(tagName, ownerDocument) {
      this.tagName = String(tagName || 'DIV').toUpperCase();
      this.ownerDocument = ownerDocument;
      this.id = '';
      this.hidden = false;
      this.disabled = false;
      this.tabIndex = -1;
      this.value = '';
      this.type = '';
      this.href = '';
      this.placeholder = '';
      this.title = '';
      this.style = {};
      this.dataset = {};
      this.attributes = new Map();
      this.children = [];
      this.parentNode = null;
      this.scrollTop = 0;
      this._textContent = '';
      this._listeners = new Map();
      this.classList = new MockClassList();
      this.width = 1280;
      this.height = 780;
    }
    get className() { return this.classList._toString(); }
    set className(val) { this.classList._syncFromString(val); }
    get firstChild() { return this.children[0] || null; }
    get textContent() {
      if (this.children.length === 0) return this._textContent;
      return this._textContent + this.children.map((c) => c.textContent).join('');
    }
    set textContent(val) {
      this.children = [];
      this._textContent = String(val ?? '');
    }
    appendChild(child) {
      if (!child) return child;
      child.parentNode = this;
      this.children.push(child);
      return child;
    }
    removeChild(child) {
      const idx = this.children.indexOf(child);
      if (idx >= 0) {
        this.children.splice(idx, 1);
        child.parentNode = null;
      }
      return child;
    }
    remove() {
      if (this.parentNode) this.parentNode.removeChild(this);
    }
    contains(node) {
      if (node === this) return true;
      for (const c of this.children) {
        if (typeof c.contains === 'function' && c.contains(node)) return true;
      }
      return false;
    }
    setAttribute(k, v) { this.attributes.set(k, String(v)); }
    getAttribute(k) { return this.attributes.has(k) ? this.attributes.get(k) : null; }
    removeAttribute(k) { this.attributes.delete(k); }
    addEventListener(type, fn, opts) {
      if (!this._listeners.has(type)) this._listeners.set(type, new Set());
      const entry = { fn, opts };
      this._listeners.get(type).add(entry);
      if (opts?.signal) {
        opts.signal.addEventListener('abort', () => {
          this._listeners.get(type)?.delete(entry);
        }, { once: true });
      }
    }
    removeEventListener(type, fn) {
      const set = this._listeners.get(type);
      if (!set) return;
      for (const entry of set) {
        if (entry.fn === fn) set.delete(entry);
      }
    }
    dispatchEvent(ev) {
      const set = this._listeners.get(ev.type);
      if (!set) return true;
      for (const entry of [...set]) {
        if (entry.opts?.once) set.delete(entry);
        entry.fn(ev);
      }
      return true;
    }
    click() {
      this.dispatchEvent({ type: 'click', target: this, stopPropagation() {}, preventDefault() {} });
    }
    focus() {
      this.ownerDocument.activeElement = this;
    }
    getBoundingClientRect() {
      return { left: 0, top: 0, right: 1280, bottom: 780, width: 1280, height: 780 };
    }
    querySelector(sel) {
      if (sel.startsWith('#')) return this._find((n) => n.id === sel.slice(1));
      if (sel.startsWith('.')) return this._find((n) => n.classList.contains(sel.slice(1)));
      return null;
    }
    querySelectorAll(sel) {
      const out = [];
      const pred = sel.startsWith('#')
        ? (n) => n.id === sel.slice(1)
        : (sel.startsWith('.') ? (n) => n.classList.contains(sel.slice(1)) : () => false);
      const walk = (node) => {
        for (const c of node.children) {
          if (pred(c)) out.push(c);
          walk(c);
        }
      };
      walk(this);
      return out;
    }
    _find(pred) {
      for (const c of this.children) {
        if (pred(c)) return c;
        if (typeof c._find === 'function') {
          const hit = c._find(pred);
          if (hit) return hit;
        }
      }
      return null;
    }
    getContext(kind) {
      if (kind === '2d') {
        return {
          save() {}, restore() {}, setTransform() {}, clearRect() {},
          fillRect() {}, beginPath() {}, arc() {}, fill() {}, stroke() {},
          moveTo() {}, lineTo() {}, closePath() {}, rect() {}, fillText() {},
          measureText(s) { return { width: String(s || '').length * 7 }; },
        };
      }
      return null;
    }
  }

  const winListeners = new Map();
  const win = {
    devicePixelRatio: 2,
    location: {
      pathname: '/',
      search,
      hash,
      href: `http://127.0.0.1/${search}${hash}`,
    },
    history: {
      replaceState(_s, _t, url) {
        const parsed = new URL(String(url), 'http://127.0.0.1/');
        win.location.pathname = parsed.pathname;
        win.location.search = parsed.search;
        win.location.hash = parsed.hash;
        win.location.href = parsed.href;
      },
    },
    addEventListener(type, fn, opts) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      const entry = { fn, opts };
      winListeners.get(type).add(entry);
      if (opts?.signal) {
        opts.signal.addEventListener('abort', () => winListeners.get(type)?.delete(entry), { once: true });
      }
    },
    removeEventListener(type, fn) {
      const set = winListeners.get(type);
      if (!set) return;
      for (const e of set) if (e.fn === fn) set.delete(e);
    },
    dispatchEvent(ev) {
      const set = winListeners.get(ev.type);
      if (!set) return true;
      for (const entry of [...set]) {
        if (entry.opts?.once) set.delete(entry);
        entry.fn(ev);
      }
      return true;
    },
    matchMedia() { return { matches: false, addEventListener() {} }; },
    _listenerCount(type = null) {
      if (type) return winListeners.get(type)?.size || 0;
      let n = 0;
      for (const s of winListeners.values()) n += s.size;
      return n;
    },
  };

  const doc = {
    readyState: 'complete',
    defaultView: win,
    activeElement: null,
    documentElement: null,
    _docListeners: new Map(),
    createElement(tag) { return new MockNode(tag, doc); },
    createTextNode(txt) {
      const n = new MockNode('#text', doc);
      n._textContent = String(txt ?? '');
      return n;
    },
    getElementById(id) {
      return id === 'dm-app' ? rootEl : rootEl.querySelector(`#${id}`);
    },
    addEventListener(type, fn, opts) {
      if (!doc._docListeners.has(type)) doc._docListeners.set(type, new Set());
      const entry = { fn, opts };
      doc._docListeners.get(type).add(entry);
      if (opts?.signal) {
        opts.signal.addEventListener('abort', () => doc._docListeners.get(type)?.delete(entry), { once: true });
      }
    },
    removeEventListener(type, fn) {
      const set = doc._docListeners.get(type);
      if (!set) return;
      for (const e of set) if (e.fn === fn) set.delete(e);
    },
    _listenerCount(type = null) {
      if (type) return doc._docListeners.get(type)?.size || 0;
      let n = 0;
      for (const s of doc._docListeners.values()) n += s.size;
      return n;
    },
  };
  doc.documentElement = new MockNode('HTML', doc);
  const rootEl = new MockNode('DIV', doc);
  rootEl.id = 'dm-app';
  return { doc, win, rootEl };
}

function makeFixtureMesh(repoId, rev = 'aaaa1111aaaa1111aaaa1111aaaa1111aaaa1111') {
  return {
    repository: repoId,
    repo_scope: repoId,
    default_branch: 'main',
    generated_at: '2026-12-21T12:00:00Z',
    revision: { sha: rev, short_sha: rev.slice(0, 7) },
    anchor: { is_shallow: false, governed_commit_count: 3 },
    components: [
      {
        id: 'src/core',
        canonical_id: `${repoId}::codebase_component::src/core`,
        name: `${repoId}-core`,
        layer: 'domain',
        language: 'js',
        file_count: 2,
        source_bytes: 1200,
      },
    ],
    edges: [],
  };
}

function createTrackingAdapterFactory(state) {
  return () => {
    const adapterId = ++state.adapterCreations;
    return {
      id: `test_local_${adapterId}`,
      surface: 'local_desktop',
      sourceFree: false,
      localExecutionAvailable: true,
      getCapabilities() {
        return {
          surface: 'local_desktop',
          label: 'Local Desktop',
          shortLabel: 'Local',
          sourceFree: false,
          localExecutionAvailable: true,
        };
      },
      async fetchHealth({ signal } = {}) {
        state.healthCalls += 1;
        if (signal?.aborted) throw Object.assign(new Error('aborted'), { name: 'AbortError' });
        if (state.healthGate) await state.healthGate();
        if (signal?.aborted) throw Object.assign(new Error('aborted'), { name: 'AbortError' });
        if (state.sessionRevoked) {
          const err = new Error('HTTP 401 on /api/v1/health');
          err.status = 401;
          err.code = 'session_expired';
          throw err;
        }
        return { ok: true, mode: 'local', authenticated: true, amnion_enabled: true };
      },
      async fetchRepositories({ signal } = {}) {
        state.repoListCalls += 1;
        if (signal?.aborted) throw Object.assign(new Error('aborted'), { name: 'AbortError' });
        if (state.sessionRevoked) {
          const err = new Error('HTTP 401 on /api/v1/repositories');
          err.status = 401;
          throw err;
        }
        return {
          repositories: state.authorizedRepos.map((id) => ({ id, name: id, label: id })),
        };
      },
      async fetchCodebaseHistory({ repoId } = {}) {
        return { pinned_head_sha: 'aaaa1111aaaa1111aaaa1111aaaa1111aaaa1111', overview_samples: [] };
      },
      async fetchCodebaseMesh({ repoId, rev } = {}) {
        state.meshFetches.push({ repoId, rev });
        return makeFixtureMesh(repoId || state.authorizedRepos[0] || 'default');
      },
      async fetchCodebaseMetrics() { return { code_graph: { modules: [] } }; },
      async fetchSupervisoryReentry() { return null; },
      subscribeEvents({ repoId }) {
        state.openSubscriptions += 1;
        state.totalSubscriptions += 1;
        let closed = false;
        return () => {
          if (!closed) {
            closed = true;
            state.openSubscriptions -= 1;
          }
        };
      },
    };
  };
}

test('bfcache repeated pagehide/pageshow cycles restore exactly one renderer, one shortcut handler, and zero leaked subscriptions', async () => {
  assert.equal(typeof rendererMod.createDesktopSuperstructureLifecycle, 'function', 'renderer must export createDesktopSuperstructureLifecycle');

  const { doc, win, rootEl } = createMockDOM({ search: '?repo=repo-alpha' });
  const state = {
    adapterCreations: 0,
    healthCalls: 0,
    repoListCalls: 0,
    meshFetches: [],
    openSubscriptions: 0,
    totalSubscriptions: 0,
    sessionRevoked: false,
    authorizedRepos: ['repo-alpha', 'repo-beta'],
  };

  let mountCount = 0;
  const lifecycle = rendererMod.createDesktopSuperstructureLifecycle({
    doc,
    win,
    createAdapter: createTrackingAdapterFactory(state),
    mount(cfg) {
      mountCount += 1;
      return mountSuperstructure({
        ...cfg,
        initialOptions: { ...cfg.initialOptions, workspace: false },
      });
    },
  });

  lifecycle.boot();
  await new Promise((r) => setTimeout(r, 25));

  assert.equal(mountCount, 1, 'initial boot mounts exactly one renderer');
  assert.equal(state.openSubscriptions, 1, 'exactly one live event subscription after boot');
  assert.equal(win._listenerCount('keydown'), 1, 'exactly one window keydown listener after boot');
  assert.equal(win._listenerCount('pagehide'), 1, 'one pagehide listener registered');
  assert.equal(win._listenerCount('pageshow'), 1, 'one pageshow listener registered');
  assert.ok(win.__DM_DIAGNOSTICS__, 'diagnostics attached while mounted');

  // Non-persisted pageshow on initial load must NOT double-mount
  win.dispatchEvent({ type: 'pageshow', persisted: false });
  await lifecycle.whenIdle();
  assert.equal(mountCount, 1, 'non-persisted pageshow does not double-mount');
  assert.equal(win._listenerCount('keydown'), 1);

  // Repeat bfcache hide/show 3 times
  for (let cycle = 1; cycle <= 3; cycle++) {
    win.dispatchEvent({ type: 'pagehide', persisted: true });
    assert.equal(lifecycle.getActiveHandle(), null, `cycle ${cycle}: unmounted on bfcache pagehide`);
    assert.equal(rootEl.children.length, 0, `cycle ${cycle}: root container cleared while frozen`);
    assert.equal(state.openSubscriptions, 0, `cycle ${cycle}: SSE subscription closed while frozen`);
    assert.equal(win._listenerCount('keydown'), 0, `cycle ${cycle}: zero keydown listeners while frozen`);
    assert.equal(win.__DM_DIAGNOSTICS__, undefined, `cycle ${cycle}: diagnostics cleared while frozen`);
    assert.equal(win._listenerCount('pageshow'), 1, `cycle ${cycle}: pageshow listener retained for restore`);

    const healthBefore = state.healthCalls;
    const reposBefore = state.repoListCalls;
    win.dispatchEvent({ type: 'pageshow', persisted: true });
    await lifecycle.whenIdle();
    await new Promise((r) => setTimeout(r, 25));

    assert.equal(mountCount, 1 + cycle, `cycle ${cycle}: restored cleanly`);
    assert.ok(state.healthCalls > healthBefore, `cycle ${cycle}: revalidated health/session before restore`);
    assert.ok(state.repoListCalls > reposBefore, `cycle ${cycle}: revalidated authorized repositories before restore`);
    assert.equal(rootEl.querySelectorAll('#dm-gl-canvas').length, 1, `cycle ${cycle}: single gl canvas`);
    assert.equal(rootEl.querySelectorAll('#dm-2d-canvas').length, 1, `cycle ${cycle}: single 2d canvas`);
    assert.equal(state.openSubscriptions, 1, `cycle ${cycle}: exactly one active event subscription`);
    assert.equal(win._listenerCount('keydown'), 1, `cycle ${cycle}: exactly one keydown shortcut listener`);
    assert.equal(win._listenerCount('pagehide'), 1, `cycle ${cycle}: no duplicate pagehide listeners`);
    assert.equal(win._listenerCount('pageshow'), 1, `cycle ${cycle}: no duplicate pageshow listeners`);

    // Keyboard shortcut 'q' must toggle reasoning ribbon ONCE (not double-toggle back off)
    const handle = lifecycle.getActiveHandle();
    assert.equal(handle.getStateSnapshot().selectedRepoId, 'repo-alpha', `cycle ${cycle}: authorized repo restored`);
    assert.equal(handle.getStateSnapshot().reasoningRibbonVisible, false);
    win.dispatchEvent({ type: 'keydown', key: 'q', target: rootEl, preventDefault() {} });
    assert.equal(handle.getStateSnapshot().reasoningRibbonVisible, true, `cycle ${cycle}: shortcut fires exactly once`);
  }

  // Ordinary unload permanently tears down and removes all listeners
  win.dispatchEvent({ type: 'pagehide', persisted: false });
  assert.equal(lifecycle.getActiveHandle(), null, 'permanent unload tears down handle');
  assert.equal(state.openSubscriptions, 0, 'permanent unload closes subscriptions');
  assert.equal(win._listenerCount(), 0, 'permanent unload removes all window listeners');
  assert.equal(doc._listenerCount(), 0, 'permanent unload removes all document listeners');

  // Subsequent pageshow after permanent unload must NOT remount
  win.dispatchEvent({ type: 'pageshow', persisted: true });
  await lifecycle.whenIdle();
  assert.equal(mountCount, 4, 'no remount after permanent unload');
  assert.equal(lifecycle.getActiveHandle(), null);
});

test('bfcache pageshow revalidates session and refuses to restore revoked private views or unauthorized repo selection', async () => {
  const { doc, win, rootEl } = createMockDOM({ search: '?repo=private-alpha', hash: '#inv=inv-secret-1' });
  const state = {
    adapterCreations: 0,
    healthCalls: 0,
    repoListCalls: 0,
    meshFetches: [],
    openSubscriptions: 0,
    totalSubscriptions: 0,
    sessionRevoked: false,
    authorizedRepos: ['private-alpha', 'public-beta'],
  };

  const lifecycle = rendererMod.createDesktopSuperstructureLifecycle({
    doc,
    win,
    createAdapter: createTrackingAdapterFactory(state),
    mount(cfg) {
      return mountSuperstructure({
        ...cfg,
        initialOptions: { ...cfg.initialOptions, workspace: false },
      });
    },
  });

  lifecycle.boot();
  await new Promise((r) => setTimeout(r, 25));
  assert.equal(lifecycle.getActiveHandle().getStateSnapshot().selectedRepoId, 'private-alpha');
  assert.equal(lifecycle.getActiveHandle().getStateSnapshot().hasProtectedData, true);

  // Freeze into bfcache, then revoke session before returning
  win.dispatchEvent({ type: 'pagehide', persisted: true });
  state.sessionRevoked = true;
  const fetchesBeforeRestore = state.meshFetches.length;

  win.dispatchEvent({ type: 'pageshow', persisted: true });
  await lifecycle.whenIdle();
  await new Promise((r) => setTimeout(r, 25));

  assert.equal(state.meshFetches.length, fetchesBeforeRestore, 'revoked session must NOT fetch private repository mesh');
  assert.equal(win.location.hash, '', 'protected investigation hash stripped on revoked session');
  const snap = lifecycle.getActiveHandle()?.getStateSnapshot();
  assert.equal(snap?.hasProtectedData, false, 'stale/revoked private state must never be displayed');
  assert.equal(snap?.selectedRepoId, '', 'revoked repo selection cleared');
  assert.equal(snap?.entityCount, 0, 'zero private entities displayed after revocation');
  assert.equal(lifecycle.getState().revalidationStatus, 'session_revoked');

  // Separate direct repo-revocation check: active session on private-alpha, then private-alpha removed from authorized list
  const env2 = createMockDOM({ search: '?repo=private-alpha', hash: '#inv=inv-private-alpha' });
  const state2 = {
    adapterCreations: 0,
    healthCalls: 0,
    repoListCalls: 0,
    meshFetches: [],
    openSubscriptions: 0,
    totalSubscriptions: 0,
    sessionRevoked: false,
    authorizedRepos: ['private-alpha', 'public-beta'],
  };
  const lifecycle2 = rendererMod.createDesktopSuperstructureLifecycle({
    doc: env2.doc,
    win: env2.win,
    createAdapter: createTrackingAdapterFactory(state2),
    mount(cfg) {
      return mountSuperstructure({
        ...cfg,
        initialOptions: { ...cfg.initialOptions, workspace: false },
      });
    },
  });
  lifecycle2.boot();
  await new Promise((r) => setTimeout(r, 25));
  assert.equal(lifecycle2.getActiveHandle().getStateSnapshot().selectedRepoId, 'private-alpha');

  env2.win.dispatchEvent({ type: 'pagehide', persisted: true });
  state2.authorizedRepos = ['public-beta'];
  const fetchesBeforeRepoRevoke = state2.meshFetches.length;

  env2.win.dispatchEvent({ type: 'pageshow', persisted: true });
  await lifecycle2.whenIdle();
  await new Promise((r) => setTimeout(r, 25));

  const postFetches = state2.meshFetches.slice(fetchesBeforeRepoRevoke);
  assert.equal(postFetches.some((f) => f.repoId === 'private-alpha'), false, 'revoked private-alpha must never be restored');
  assert.equal(env2.win.location.hash, '', 'stale investigation hash stripped when previous repo is unauthorized');
  assert.equal(env2.win.location.search, '', 'stale repo query param stripped when previous repo is unauthorized');
  assert.equal(lifecycle2.getState().revalidationStatus, 'repo_selection_cleared');
  assert.equal(lifecycle2.getActiveHandle().getStateSnapshot().selectedRepoId, 'public-beta');

  // Ordinary unload via 'unload' event cleans up everything
  win.dispatchEvent({ type: 'unload' });
  env2.win.dispatchEvent({ type: 'unload' });
  assert.equal(lifecycle.getActiveHandle(), null);
  assert.equal(lifecycle2.getActiveHandle(), null);
  assert.equal(win._listenerCount(), 0, 'unload event removes all window listeners');
  assert.equal(env2.win._listenerCount(), 0, 'unload event removes all window listeners on second instance');
});

test('bfcache pagehide during in-flight pageshow revalidation aborts restore without mounting a zombie renderer', async () => {
  const { doc, win, rootEl } = createMockDOM({ search: '?repo=repo-alpha' });
  let releaseGate = null;
  const state = {
    adapterCreations: 0,
    healthCalls: 0,
    repoListCalls: 0,
    meshFetches: [],
    openSubscriptions: 0,
    totalSubscriptions: 0,
    sessionRevoked: false,
    authorizedRepos: ['repo-alpha'],
    healthGate: null,
  };

  let mountCount = 0;
  const lifecycle = rendererMod.createDesktopSuperstructureLifecycle({
    doc,
    win,
    createAdapter: createTrackingAdapterFactory(state),
    mount(cfg) {
      mountCount += 1;
      return mountSuperstructure({
        ...cfg,
        initialOptions: { ...cfg.initialOptions, workspace: false },
      });
    },
  });

  lifecycle.boot();
  await new Promise((r) => setTimeout(r, 20));
  assert.equal(mountCount, 1);

  win.dispatchEvent({ type: 'pagehide', persisted: true });
  state.healthGate = () => new Promise((resolve) => { releaseGate = resolve; });

  win.dispatchEvent({ type: 'pageshow', persisted: true });
  // Hide again BEFORE revalidation finishes
  win.dispatchEvent({ type: 'pagehide', persisted: true });
  if (releaseGate) releaseGate();
  await lifecycle.whenIdle();

  assert.equal(mountCount, 1, 'aborted in-flight pageshow must NOT mount a zombie renderer');
  assert.equal(lifecycle.getActiveHandle(), null);
  assert.equal(rootEl.children.length, 0);

  win.dispatchEvent({ type: 'unload' });
  assert.equal(win._listenerCount(), 0);
});
