import test from 'node:test';
import assert from 'node:assert/strict';

import { createLocalHttpAdapter } from './local_http_adapter.js';
import { WorkspaceStore } from './workspace_substrate.js';
import { mountWorkspace } from './workspace_shell.js';
import { createPreviewAdapter } from './preview_adapter.js';

function makeRawResponse(bodyText, { status = 200, contentType = 'application/json' } = {}) {
  return {
    ok: status >= 200 && status < 300,
    status,
    headers: {
      get(name) {
        return String(name || '').toLowerCase() === 'content-type' ? contentType : null;
      },
    },
    async text() { return bodyText; },
    async json() { return JSON.parse(bodyText); },
  };
}

function makeValidObservation({
  repoId = 'demo-repo',
  observedAt = '2026-12-21T10:00:00Z',
  iacPaths = ['infra/main.tf'],
} = {}) {
  return {
    schema_version: 'darkmatter.sdlc_observation.v1',
    read_only: true,
    grants_readiness: false,
    authority_boundary: 'Darkmatter SDLC observations are strictly read-only metadata projections.',
    observed_at: observedAt,
    anchor: { repo_id: repoId, commit_sha: 'a'.repeat(40), hash_alg: 'sha1', branch: 'main' },
    health: 'active_fresh',
    extensions: [
      {
        id: 'builtin.local_iac',
        name: 'Local IaC Scanner',
        runtime: 'builtin_local',
        enabled: true,
        read_only: true,
        grants_readiness: false,
        health: 'active_fresh',
      },
    ],
    iac_locations: iacPaths.map((p, idx) => ({
      id: `iac-${idx}`,
      kind: 'terraform',
      path: p,
      component_id: 'infra',
      anchor: { repo_id: repoId },
    })),
    ci_runs: [],
    runtime_deployments: [],
    telemetry_signals: [],
    correlations: [],
    summary: {
      iac_count: iacPaths.length,
      ci_run_count: 0,
      runtime_count: 0,
      telemetry_count: 0,
      correlation_count: 0,
    },
  };
}

function createHarnessEnv() {
  const prevWin = globalThis.window;
  const prevDoc = globalThis.document;
  const prevRAF = globalThis.requestAnimationFrame;
  const prevCAF = globalThis.cancelAnimationFrame;
  const prevRO = globalThis.ResizeObserver;

  function createMockElement(tagName, ownerDoc) {
    const listeners = new Map();
    const attrs = new Map();
    const children = [];
    let classSet = new Set();
    let ownText = '';
    const el = {
      tagName: String(tagName).toUpperCase(),
      nodeType: 1,
      ownerDocument: ownerDoc,
      parentNode: null,
      children,
      get firstChild() { return children[0] || null; },
      style: { cssText: '' },
      id: '',
      dataset: new Proxy({}, {
        set(target, prop, value) {
          target[prop] = String(value);
          const attr = 'data-' + String(prop).replace(/[A-Z]/g, (m) => '-' + m.toLowerCase());
          attrs.set(attr, String(value));
          return true;
        },
        get(target, prop) { return target[prop]; },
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
      open: false,
      isConnected: true,
      get textContent() {
        if (children.length === 0) return ownText;
        return ownText + children.map((c) => c.textContent).join(' ');
      },
      set textContent(v) {
        for (const c of children) c.parentNode = null;
        children.length = 0;
        ownText = String(v ?? '');
      },
      get className() { return [...classSet].join(' '); },
      set className(v) { classSet = new Set(String(v || '').split(/\s+/).filter(Boolean)); },
      closest: () => null,
      contains(node) { return node === el || children.some((c) => c.contains?.(node)); },
      classList: {
        add: (...cls) => cls.forEach((c) => c && classSet.add(c)),
        remove: (...cls) => cls.forEach((c) => classSet.delete(c)),
        toggle: (c, force) => {
          if (force === undefined) {
            if (classSet.has(c)) { classSet.delete(c); return false; }
            classSet.add(c); return true;
          }
          if (force) classSet.add(c); else classSet.delete(c);
          return Boolean(force);
        },
        contains: (c) => classSet.has(c),
      },
      setAttribute(k, v) {
        attrs.set(k, String(v));
        if (k === 'class') el.className = String(v);
        if (k === 'id') el.id = String(v);
      },
      getAttribute(k) {
        if (k === 'class') return el.className;
        if (k === 'id') return el.id;
        return attrs.has(k) ? attrs.get(k) : null;
      },
      removeAttribute(k) { attrs.delete(k); },
      appendChild(child) {
        if (!child) return child;
        if (child.parentNode && child.parentNode !== el) child.parentNode.removeChild?.(child);
        child.parentNode = el;
        children.push(child);
        return child;
      },
      append(...nodes) { for (const n of nodes) if (n && typeof n === 'object') el.appendChild(n); },
      removeChild(child) {
        const idx = children.indexOf(child);
        if (idx >= 0) { children.splice(idx, 1); child.parentNode = null; }
        return child;
      },
      remove() { if (el.parentNode) el.parentNode.removeChild(el); },
      replaceChildren(...next) {
        for (const c of children) c.parentNode = null;
        children.length = 0;
        ownText = '';
        for (const c of next) el.appendChild(c);
      },
      addEventListener(type, fn, opts) {
        if (!listeners.has(type)) listeners.set(type, new Set());
        listeners.get(type).add(fn);
        if (opts?.signal) opts.signal.addEventListener('abort', () => listeners.get(type)?.delete(fn), { once: true });
      },
      removeEventListener(type, fn) { listeners.get(type)?.delete(fn); },
      dispatchEvent(ev) {
        const evt = { preventDefault() {}, stopPropagation() {}, ...ev, target: el };
        for (const fn of [...(listeners.get(evt.type) || [])]) fn(evt);
        return true;
      },
      click() { el.dispatchEvent({ type: 'click' }); },
      focus() {},
      getBoundingClientRect() { return { left: 0, top: 0, width: 800, height: 600, right: 800, bottom: 600 }; },
      querySelectorAll(selector) {
        const out = [];
        const matchSingle = (node, part) => {
          const p = part.trim();
          if (!p) return true;
          if (p.startsWith('#')) return node.id === p.slice(1);
          if (p.startsWith('.')) return node.classList.contains(p.slice(1));
          if (p.startsWith('[') && p.endsWith(']')) {
            const inner = p.slice(1, -1);
            const eq = inner.indexOf('=');
            if (eq < 0) return node.getAttribute(inner) !== null;
            const k = inner.slice(0, eq).trim();
            const v = inner.slice(eq + 1).trim().replace(/^["']|["']$/g, '');
            return node.getAttribute(k) === v;
          }
          return node.tagName.toLowerCase() === p.toLowerCase();
        };
        const match = (node) => {
          const tokens = selector.match(/(#[^\s.\[]+|\.[^\s.\[]+|\[[^\]]+\]|^[a-zA-Z0-9_-]+)/g) || [selector];
          return tokens.every((tok) => matchSingle(node, tok));
        };
        const walk = (node) => {
          for (const c of node.children) {
            if (match(c)) out.push(c);
            walk(c);
          }
        };
        walk(el);
        return out;
      },
      querySelector(selector) { return el.querySelectorAll(selector)[0] || null; },
      getContext(kind) {
        if (kind === '2d') {
          return {
            save() {}, restore() {}, setTransform() {}, clearRect() {},
            fillRect() {}, strokeRect() {}, beginPath() {}, arc() {}, fill() {}, stroke() {},
            moveTo() {}, lineTo() {}, closePath() {}, rect() {}, fillText() {}, translate() {}, rotate() {},
            measureText(s) { return { width: String(s || '').length * 7 }; },
          };
        }
        return null;
      },
    };
    return el;
  }

  const win = {
    devicePixelRatio: 1,
    innerWidth: 1200,
    innerHeight: 760,
    location: { pathname: '/', search: '', hash: '', href: 'http://127.0.0.1/' },
    history: { replaceState() {} },
    addEventListener() {},
    removeEventListener() {},
    matchMedia() { return { matches: false, addEventListener() {}, removeEventListener() {} }; },
    setTimeout,
    clearTimeout,
    requestAnimationFrame: () => 0,
    cancelAnimationFrame: () => {},
  };
  const doc = {
    defaultView: win,
    activeElement: null,
    documentElement: null,
    body: null,
    createElement(tag) { return createMockElement(tag, doc); },
    createTextNode(t) { const n = createMockElement('#text', doc); n.textContent = String(t ?? ''); return n; },
    addEventListener() {},
    removeEventListener() {},
  };
  doc.documentElement = createMockElement('HTML', doc);
  doc.body = createMockElement('BODY', doc);
  const rootEl = createMockElement('DIV', doc);
  doc.body.appendChild(rootEl);

  globalThis.window = win;
  globalThis.document = doc;
  globalThis.requestAnimationFrame = () => 0;
  globalThis.cancelAnimationFrame = () => {};
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} };

  return {
    win,
    doc,
    rootEl,
    restore() {
      globalThis.window = prevWin;
      globalThis.document = prevDoc;
      globalThis.requestAnimationFrame = prevRAF;
      globalThis.cancelAnimationFrame = prevCAF;
      globalThis.ResizeObserver = prevRO;
    },
  };
}

test('local_http_adapter.refreshSDLCExtension rejects 200 HTML, truncated JSON, non-object JSON, missing required fields, and 204 no-content while retaining stale last-known observation', async () => {
  let nextRefreshResponse = null;
  const initialObs = makeValidObservation({
    repoId: 'demo-repo',
    observedAt: '2026-12-21T10:00:00Z',
    iacPaths: ['infra/main.tf'],
  });

  const fetchImpl = async (url) => {
    const u = String(url);
    if (u.endsWith('/api/amnion/v1/session')) {
      return makeRawResponse(JSON.stringify({ token: 'tok-refresh-1' }));
    }
    if (u.includes('/api/sdlc/v1/observation')) {
      return makeRawResponse(JSON.stringify(initialObs));
    }
    if (u.includes('/api/sdlc/v1/refresh')) {
      return nextRefreshResponse();
    }
    return makeRawResponse(JSON.stringify({ ok: true }));
  };

  const adapter = createLocalHttpAdapter({ baseUrl: 'http://127.0.0.1:4199', fetchImpl });

  // Seed last-known observation via valid refresh
  nextRefreshResponse = () => makeRawResponse(JSON.stringify(initialObs));
  const seed = await adapter.refreshSDLCExtension({ repoId: 'demo-repo', extension: 'builtin.local_iac' });
  assert.equal(seed.ok, true);
  assert.equal(seed.stale, false);
  assert.equal(seed.observed_at, '2026-12-21T10:00:00Z');
  assert.equal(seed.observation.iac_locations.length, 1);

  // 1. 200 HTML response
  nextRefreshResponse = () => makeRawResponse('<!doctype html><html><body>Gateway Login</body></html>', {
    status: 200,
    contentType: 'text/html; charset=utf-8',
  });
  const htmlRes = await adapter.refreshSDLCExtension({ repoId: 'demo-repo', extension: 'builtin.local_iac' });
  assert.equal(htmlRes.ok, false, '200 HTML must be rejected');
  assert.equal(htmlRes.code, 'invalid_content_type');
  assert.equal(htmlRes.stale, true);
  assert.equal(htmlRes.retryable, true);
  assert.equal(htmlRes.last_observed_at, '2026-12-21T10:00:00Z', 'freshness timestamp must NOT advance');
  assert.equal(htmlRes.observation.iac_locations[0].path, 'infra/main.tf', 'retains last-known observation');

  // 2. 200 truncated JSON
  nextRefreshResponse = () => makeRawResponse('{"schema_version":"darkmatter.sdlc_observation.v1","iac_locations":[', {
    status: 200,
    contentType: 'application/json',
  });
  const truncRes = await adapter.refreshSDLCExtension({ repoId: 'demo-repo', extension: 'builtin.local_iac' });
  assert.equal(truncRes.ok, false, 'truncated JSON must be rejected');
  assert.equal(truncRes.code, 'malformed_json');
  assert.equal(truncRes.stale, true);
  assert.equal(truncRes.retryable, true);
  assert.equal(truncRes.last_observed_at, '2026-12-21T10:00:00Z');

  // 3. 200 JSON array (non-object)
  nextRefreshResponse = () => makeRawResponse('[{"id":"x"}]', { status: 200, contentType: 'application/json' });
  const arrRes = await adapter.refreshSDLCExtension({ repoId: 'demo-repo', extension: 'builtin.local_iac' });
  assert.equal(arrRes.ok, false, 'JSON array payload must be rejected');
  assert.equal(arrRes.code, 'invalid_payload_type');
  assert.equal(arrRes.stale, true);
  assert.equal(arrRes.last_observed_at, '2026-12-21T10:00:00Z');

  // 4. 200 JSON empty object / missing required fields
  nextRefreshResponse = () => makeRawResponse('{}', { status: 200, contentType: 'application/json' });
  const emptyObjRes = await adapter.refreshSDLCExtension({ repoId: 'demo-repo', extension: 'builtin.local_iac' });
  assert.equal(emptyObjRes.ok, false, 'empty object missing required fields must be rejected');
  assert.equal(emptyObjRes.code, 'invalid_observation_contract');
  assert.ok(Array.isArray(emptyObjRes.missing_fields) && emptyObjRes.missing_fields.length > 0);
  assert.equal(emptyObjRes.stale, true);
  assert.equal(emptyObjRes.last_observed_at, '2026-12-21T10:00:00Z');

  // 4b. 200 JSON violating read_only / grants_readiness boundary
  nextRefreshResponse = () => makeRawResponse(JSON.stringify({
    ...initialObs,
    observed_at: '2026-12-21T11:00:00Z',
    grants_readiness: true,
  }));
  const badBoundary = await adapter.refreshSDLCExtension({ repoId: 'demo-repo', extension: 'builtin.local_iac' });
  assert.equal(badBoundary.ok, false, 'grants_readiness=true must fail closed');
  assert.equal(badBoundary.code, 'invalid_observation_contract');
  assert.equal(badBoundary.last_observed_at, '2026-12-21T10:00:00Z');

  // 5. 204 No Content (undocumented for /api/sdlc/v1/refresh)
  nextRefreshResponse = () => makeRawResponse('', { status: 204, contentType: '' });
  const noContentRes = await adapter.refreshSDLCExtension({ repoId: 'demo-repo', extension: 'builtin.local_iac' });
  assert.equal(noContentRes.ok, false, '204 No Content must be rejected on observation refresh');
  assert.equal(noContentRes.code, 'unexpected_no_content');
  assert.equal(noContentRes.stale, true);
  assert.equal(noContentRes.retryable, true);
  assert.equal(noContentRes.last_observed_at, '2026-12-21T10:00:00Z');

  // 6. Valid retry succeeds and advances freshness timestamp
  const updatedObs = makeValidObservation({
    repoId: 'demo-repo',
    observedAt: '2026-12-21T10:05:00Z',
    iacPaths: ['infra/main.tf', 'infra/vpc.tf'],
  });
  nextRefreshResponse = () => makeRawResponse(JSON.stringify(updatedObs));
  const okRes = await adapter.refreshSDLCExtension({ repoId: 'demo-repo', extension: 'builtin.local_iac' });
  assert.equal(okRes.ok, true);
  assert.equal(okRes.stale, false);
  assert.equal(okRes.observed_at, '2026-12-21T10:05:00Z');
  assert.equal(okRes.observation.iac_locations.length, 2);
});

test('WorkspaceStore and Extensions Drawer retain stale last-known data without advancing observed_at on malformed refresh and allow Retry recovery', async () => {
  const initialObs = makeValidObservation({
    repoId: 'demo-repo',
    observedAt: '2026-12-21T10:00:00Z',
    iacPaths: ['infra/main.tf'],
  });
  const recoveredObs = makeValidObservation({
    repoId: 'demo-repo',
    observedAt: '2026-12-21T10:09:00Z',
    iacPaths: ['infra/main.tf', 'infra/db.tf'],
  });

  let refreshMode = 'html';
  const httpAdapter = createLocalHttpAdapter({
    baseUrl: 'http://127.0.0.1:4199',
    fetchImpl: async (url) => {
      const u = String(url);
      if (u.endsWith('/api/amnion/v1/session')) return makeRawResponse(JSON.stringify({ token: 'tok-ws-1' }));
      if (u.includes('/api/sdlc/v1/refresh')) {
        if (refreshMode === 'html') {
          return makeRawResponse('<html>502 bad proxy</html>', { status: 200, contentType: 'text/html' });
        }
        return makeRawResponse(JSON.stringify(recoveredObs));
      }
      return makeRawResponse(JSON.stringify({ ok: true }));
    },
  });

  const env = createHarnessEnv();
  const basePreview = createPreviewAdapter();
  const adapter = {
    ...basePreview,
    surface: 'local_desktop',
    getCapabilities: () => ({ surface: 'local_desktop', localExecutionAvailable: true, remoteReadOnly: false }),
    getCapabilityDisclosure: () => ({ mode: 'desktop_live', read_only_remote: false, live_governance: true }),
    fetchSDLCStatus: async () => ({
      schema_version: 'darkmatter.sdlc_status.v1',
      read_only: true,
      grants_readiness: false,
      extensions: initialObs.extensions,
    }),
    fetchSDLCObservation: async () => initialObs,
    fetchDiscoveryIllumination: async (opts) => ({ ...(await basePreview.fetchDiscoveryIllumination(opts)), remote_view_read_only: false }),
    refreshSDLCExtension: (args) => httpAdapter.refreshSDLCExtension(args),
  };

  const handle = mountWorkspace({ rootEl: env.rootEl, adapter, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    await handle.store.loadRepo(handle.store.estate[0].repo_key);
    assert.equal(handle.store.model.sdlc.observation.observed_at, '2026-12-21T10:00:00Z');
    assert.equal(handle.store.model.sdlc.observation.iac_locations.length, 1);
    assert.equal(handle.store.model.sdlc.observation.stale, false);

    handle.openExtensionsDrawer(true);
    const drawer = env.rootEl.querySelector('#drawer-extensions');
    const refreshBtn = drawer.querySelector('[data-ext-action="refresh"]');
    assert.ok(refreshBtn, 'Refresh button renders');
    refreshBtn.click();
    await new Promise((r) => setTimeout(r, 20));

    // Malformed 200 HTML must mark data stale, retain prior IaC locations, keep observed_at unchanged, and offer Retry
    assert.equal(handle.store.model.sdlc.observation.stale, true, 'last-known observation marked stale');
    assert.equal(handle.store.model.sdlc.observation.observed_at, '2026-12-21T10:00:00Z', 'freshness timestamp must NOT advance');
    assert.equal(handle.store.model.sdlc.observation.iac_locations.length, 1, 'last-known IaC locations retained');
    assert.equal(handle.store.model.sdlc.observation.iac_locations[0].path, 'infra/main.tf');

    const retryBtn = drawer.querySelector('[data-ext-action="retry-refresh"]');
    assert.ok(retryBtn, 'Extensions drawer offers explicit Retry action after malformed refresh');
    assert.match(drawer.textContent, /stale/i, 'Extensions drawer labels retained data as stale');

    // Retry when valid observation returns
    refreshMode = 'valid';
    retryBtn.click();
    await new Promise((r) => setTimeout(r, 20));

    assert.equal(handle.store.model.sdlc.observation.stale, false, 'stale flag clears after valid retry');
    assert.equal(handle.store.model.sdlc.observation.observed_at, '2026-12-21T10:09:00Z', 'freshness timestamp advances on valid response');
    assert.equal(handle.store.model.sdlc.observation.iac_locations.length, 2, 'updated IaC locations applied');
    assert.equal(drawer.querySelector('[data-ext-action="retry-refresh"]'), null, 'retry banner clears after recovery');
  } finally {
    handle.destroy();
    env.restore();
  }
});
