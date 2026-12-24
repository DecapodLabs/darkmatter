import test from 'node:test';
import assert from 'node:assert/strict';

import { createLocalHttpAdapter } from './local_http_adapter.js';
import { createAmnionAdapter } from '../amnion-ui.js';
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
            setLineDash() {}, measureText(s) { return { width: String(s || '').length * 7 }; },
          };
        }
        return null;
      },
    };
    return el;
  }

  const winListeners = new Map();
  const win = {
    devicePixelRatio: 1,
    innerWidth: 1200,
    innerHeight: 760,
    location: { pathname: '/', search: '', hash: '', href: 'http://127.0.0.1/' },
    history: { replaceState() {} },
    addEventListener(type, fn, opts) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      winListeners.get(type).add(fn);
      if (opts?.signal) opts.signal.addEventListener('abort', () => winListeners.get(type)?.delete(fn), { once: true });
    },
    removeEventListener(type, fn) { winListeners.get(type)?.delete(fn); },
    dispatchEvent(ev) {
      const evt = { preventDefault() {}, stopPropagation() {}, ...ev };
      for (const fn of [...(winListeners.get(evt.type) || [])]) fn(evt);
      return true;
    },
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

test('local_http_adapter returns structured actionable errors distinguishing session_expired, provider_rejected, service_unavailable, and unknown_dispatch_outcome without ever returning null', async () => {
  let mode = 'missing_session';
  let dispatchPosts = 0;

  const adapter = createLocalHttpAdapter({
    baseUrl: 'http://127.0.0.1:4199',
    fetchImpl: async (url, init = {}) => {
      const u = String(url);
      if (u.endsWith('/api/amnion/v1/session')) {
        if (mode === 'missing_session') return makeRawResponse(JSON.stringify({ error: 'unauthorized' }), { status: 401 });
        if (mode === 'session_service_down') return makeRawResponse('Service Unavailable', { status: 503, contentType: 'text/plain' });
        return makeRawResponse(JSON.stringify({ token: 'sess-tok-live-99' }));
      }
      if (u.includes('/api/amnion/v1/routing')) {
        if (mode === 'routing_401') return makeRawResponse(JSON.stringify({ error: 'unauthorized', message: 'Missing or invalid X-Amnion-Token.' }), { status: 401 });
        if (mode === 'routing_503') return makeRawResponse(JSON.stringify({ error: 'runtime_unavailable', message: 'Local runtime down' }), { status: 503 });
        return makeRawResponse(JSON.stringify({ repo_id: 'demo', effective: { harness: 'antigravity', model: 'latest' } }));
      }
      if (u.includes('/api/amnion/v1/provider')) {
        if (mode === 'provider_rejected') {
          return makeRawResponse(JSON.stringify({
            error: 'auth_required',
            message: 'Upstream rejected key nvapi-SECRETKEY1234567890 with Bearer tok_leak_99999',
            provider: 'nvidia_nim',
          }), { status: 401 });
        }
        if (mode === 'provider_502') {
          return makeRawResponse(JSON.stringify({ error: 'provider_unavailable', message: 'Bad Gateway' }), { status: 502 });
        }
        return makeRawResponse(JSON.stringify({ configured: true, provider: 'nvidia_nim' }));
      }
      if (u.includes('/api/amnion/v1/dispatch')) {
        dispatchPosts += 1;
        if (mode === 'dispatch_provider_403') {
          return makeRawResponse(JSON.stringify({
            error: 'auth_required',
            provider: 'openai',
            message: 'Invalid API key sk-proj-LEAKEDSECRET99999 for prompt "TOP_SECRET_USER_PROMPT_ALPHA"',
          }), { status: 403 });
        }
        if (mode === 'dispatch_503') {
          return makeRawResponse(JSON.stringify({ error: 'runtime_unavailable', message: 'Bridge not running' }), { status: 503 });
        }
        if (mode === 'dispatch_timeout') {
          const err = new Error('Request timed out after 15000ms for prompt "TOP_SECRET_USER_PROMPT_BETA" with Bearer secret_bearer_777');
          err.name = 'TimeoutError';
          throw err;
        }
        if (mode === 'dispatch_drop') {
          throw new TypeError('fetch failed: ECONNRESET');
        }
        if (mode === 'dispatch_malformed_202') {
          return makeRawResponse('{"status":"submitted","intent":', { status: 202, contentType: 'application/json' });
        }
        return makeRawResponse(JSON.stringify({ status: 'submitted', intent: { id: 'int_ok', state: 'submitted', summary: 'Submitted' } }), { status: 202 });
      }
      return makeRawResponse(JSON.stringify({ ok: true }));
    },
  });

  // 1. Missing/expired session -> session_expired (NOT null)
  mode = 'missing_session';
  const r1 = await adapter.fetchAmnionRouting('demo');
  assert.notEqual(r1, null, 'fetchAmnionRouting must not return null on missing session');
  assert.equal(r1.ok, false);
  assert.equal(r1.category, 'session_expired');
  assert.equal(r1.action, 'refresh_session');

  // 2. Session endpoint 503 before dispatch -> service_unavailable (NOT unknown_dispatch_outcome!)
  mode = 'session_service_down';
  const d0 = await adapter.dispatchAmnionIntent({ repo: 'demo', prompt: 'Hello' });
  assert.equal(dispatchPosts, 0, 'dispatch POST never sent when session fetch failed');
  assert.equal(d0.ok, false);
  assert.equal(d0.category, 'service_unavailable');
  assert.equal(d0.may_have_been_accepted, false);

  // 3. Bridge 401 unauthorized on routing -> session_expired + clears cached token
  mode = 'routing_401';
  const r2 = await adapter.saveAmnionRouting({ repo: 'demo', harness: 'claude', model: 'latest' });
  assert.equal(r2.ok, false);
  assert.equal(r2.category, 'session_expired');

  // 4. Bridge 503 on routing -> service_unavailable
  mode = 'routing_503';
  const r3 = await adapter.fetchAmnionRouting('demo');
  assert.equal(r3.ok, false);
  assert.equal(r3.category, 'service_unavailable');

  // 5. Provider key rejection -> provider_rejected WITH credential redaction!
  mode = 'provider_rejected';
  const p1 = await adapter.saveAmnionProviderKey({
    provider: 'nvidia_nim',
    api_key: 'nvapi-SECRETKEY1234567890',
  });
  assert.equal(p1.ok, false);
  assert.equal(p1.category, 'provider_rejected');
  assert.equal(p1.action, 'configure_provider_key');
  const p1Json = JSON.stringify(p1);
  assert.equal(p1Json.includes('nvapi-SECRETKEY1234567890'), false, 'API key must be redacted from provider error');
  assert.equal(p1Json.includes('tok_leak_99999'), false, 'Bearer token must be redacted from provider error');

  // 6. Provider 502 -> service_unavailable
  mode = 'provider_502';
  const p2 = await adapter.saveAmnionProviderKey({ provider: 'nvidia_nim', api_key: 'nvapi-1234567890' });
  assert.equal(p2.ok, false);
  assert.equal(p2.category, 'service_unavailable');

  // 7. Dispatch provider rejection -> provider_rejected WITH API key AND raw prompt redaction!
  mode = 'dispatch_provider_403';
  const d1 = await adapter.dispatchAmnionIntent({
    repo: 'demo',
    prompt: 'TOP_SECRET_USER_PROMPT_ALPHA',
  });
  assert.equal(d1.ok, false);
  assert.equal(d1.category, 'provider_rejected');
  assert.equal(d1.action, 'configure_provider_key');
  const d1Json = JSON.stringify(d1);
  assert.equal(d1Json.includes('sk-proj-LEAKEDSECRET99999'), false, 'provider API key redacted');
  assert.equal(d1Json.includes('TOP_SECRET_USER_PROMPT_ALPHA'), false, 'raw user prompt redacted');

  // 8. Dispatch explicit 503 -> service_unavailable
  mode = 'dispatch_503';
  const d2 = await adapter.dispatchAmnionIntent({ repo: 'demo', prompt: 'Check build' });
  assert.equal(d2.ok, false);
  assert.equal(d2.category, 'service_unavailable');

  // 9. Dispatch timeout AFTER POST sent -> unknown_dispatch_outcome, NO auto-retry, redacts prompt & bearer!
  mode = 'dispatch_timeout';
  const postsBeforeTimeout = dispatchPosts;
  const d3 = await adapter.dispatchAmnionIntent({
    repo: 'demo',
    prompt: 'TOP_SECRET_USER_PROMPT_BETA',
  });
  assert.equal(dispatchPosts, postsBeforeTimeout + 1, 'MUST NOT automatically repeat dispatch on timeout');
  assert.equal(d3.ok, false);
  assert.equal(d3.category, 'unknown_dispatch_outcome');
  assert.equal(d3.auto_retry_safe, false);
  assert.equal(d3.may_have_been_accepted, true);
  assert.equal(d3.action, 'check_status');
  const d3Json = JSON.stringify(d3);
  assert.equal(d3Json.includes('TOP_SECRET_USER_PROMPT_BETA'), false, 'raw prompt redacted on timeout error');
  assert.equal(d3Json.includes('secret_bearer_777'), false, 'bearer token redacted on timeout error');

  // 10. Dispatch network drop AFTER POST sent -> unknown_dispatch_outcome, NO auto-retry!
  mode = 'dispatch_drop';
  const postsBeforeDrop = dispatchPosts;
  const d4 = await adapter.dispatchAmnionIntent({ repo: 'demo', prompt: 'Deploy check' });
  assert.equal(dispatchPosts, postsBeforeDrop + 1, 'MUST NOT automatically repeat dispatch on network drop');
  assert.equal(d4.ok, false);
  assert.equal(d4.category, 'unknown_dispatch_outcome');
  assert.equal(d4.auto_retry_safe, false);
  assert.equal(d4.action, 'check_status');

  // 11. Dispatch malformed 202 JSON AFTER POST sent -> unknown_dispatch_outcome!
  mode = 'dispatch_malformed_202';
  const postsBeforeMal = dispatchPosts;
  const d5 = await adapter.dispatchAmnionIntent({ repo: 'demo', prompt: 'Audit deps' });
  assert.equal(dispatchPosts, postsBeforeMal + 1, 'MUST NOT automatically repeat dispatch on malformed 202');
  assert.equal(d5.ok, false);
  assert.equal(d5.category, 'unknown_dispatch_outcome');
  assert.equal(d5.auto_retry_safe, false);
  assert.equal(d5.action, 'check_status');
});

test('workspace_shell surfaces actionable Amnion routing, provider key, and unknown_dispatch_outcome errors with redaction and zero auto-repeat', async () => {
  const env = createHarnessEnv();
  let dispatchCalls = 0;
  let keyCalls = 0;
  let dispatchMode = 'unknown';
  let keyMode = 'reject';
  let routingSaveMode = 'session_expired';

  const httpAdapter = createLocalHttpAdapter({
    baseUrl: 'http://127.0.0.1:4199',
    fetchImpl: async (url, init = {}) => {
      const u = String(url);
      if (u.endsWith('/api/amnion/v1/session')) {
        return makeRawResponse(JSON.stringify({ token: 'sess-shell-1' }));
      }
      if (u.includes('/api/amnion/v1/routing')) {
        if ((init.method || 'GET') === 'PUT' && routingSaveMode === 'session_expired') {
          return makeRawResponse(JSON.stringify({ error: 'unauthorized', message: 'Missing or invalid X-Amnion-Token.' }), { status: 401 });
        }
        return makeRawResponse(JSON.stringify({
          repo_id: 'demo',
          effective: { harness: 'antigravity', model: 'latest' },
          effective_source: 'repo_config',
        }));
      }
      if (u.includes('/api/amnion/v1/dispatch')) {
        dispatchCalls += 1;
        if (dispatchMode === 'unknown') {
          throw new TypeError('connection reset after send for prompt "SECRET_DISPATCH_PROMPT_99" Bearer tok_xyz_888');
        }
        if (dispatchMode === 'provider_rejected') {
          return makeRawResponse(JSON.stringify({
            error: 'auth_required',
            provider: 'nvidia_nim',
            message: 'Rejected sk-live-ECHOEDKEY999999 for prompt "SECRET_DISPATCH_PROMPT_KEY"',
          }), { status: 401 });
        }
        return makeRawResponse(JSON.stringify({
          status: 'submitted',
          intent: { id: 'int_ok', state: 'submitted', summary: 'Submitted cleanly' },
        }), { status: 202 });
      }
      if (u.includes('/api/amnion/v1/provider')) {
        keyCalls += 1;
        if (keyMode === 'reject') {
          return makeRawResponse(JSON.stringify({
            error: 'auth_required',
            provider: 'nvidia_nim',
            message: 'Invalid credential nvapi-SUBMITTEDSECRET12345',
          }), { status: 401 });
        }
        return makeRawResponse(JSON.stringify({ configured: true, provider: 'nvidia_nim' }));
      }
      return makeRawResponse(JSON.stringify({ ok: true }));
    },
  });

  const adapter = {
    ...createPreviewAdapter(),
    surface: 'local_desktop',
    fetchAmnionRouting: (r, o) => httpAdapter.fetchAmnionRouting(r, o),
    saveAmnionRouting: (p) => httpAdapter.saveAmnionRouting(p),
    dispatchAmnionIntent: (p) => httpAdapter.dispatchAmnionIntent(p),
    saveAmnionProviderKey: (p) => httpAdapter.saveAmnionProviderKey(p),
  };

  const app = mountWorkspace({ rootEl: env.rootEl, adapter, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await app.booted;

    // 1. Routing override failure reverts optimistic choice and displays actionable session_expired error
    env.win.dispatchEvent({ type: 'keydown', key: 'c', metaKey: true });
    const routeBtn = env.rootEl.querySelector('#dm-amnion-route-btn');
    routeBtn.click();
    const hSelect = env.rootEl.querySelector('#dm-route-harness-select');
    hSelect.value = 'claude';
    hSelect.dispatchEvent({ type: 'change' });
    env.rootEl.querySelector('#dm-route-apply-btn').click();
    await new Promise((r) => setTimeout(r, 25));

    const routePanel = env.rootEl.querySelector('#dm-amnion-route-panel');
    assert.ok(routePanel, 'route panel stays open when routing save fails');
    const routeErr = routePanel.querySelector('[data-amnion-error-category="session_expired"]');
    assert.ok(routeErr, 'surfaces actionable session_expired routing error');
    assert.match(env.rootEl.querySelector('#dm-amnion-route-btn').textContent, /Antigravity/i, 'reverts optimistic route change on failure');

    // 2. Unknown dispatch outcome does NOT auto-retry, shows check-status guidance, and redacts raw prompt/bearer!
    dispatchMode = 'unknown';
    const input = env.rootEl.querySelector('.amnion-input');
    input.value = 'SECRET_DISPATCH_PROMPT_99';
    env.rootEl.querySelector('.amnion-input-row').dispatchEvent({ type: 'submit', preventDefault() {} });
    await new Promise((r) => setTimeout(r, 25));

    assert.equal(dispatchCalls, 1, 'unknown_dispatch_outcome must NEVER automatically repeat dispatch');
    env.rootEl.querySelector('#btn-stashed-tray').click();
    const tray = env.rootEl.querySelector('#popover-stashed-tray');
    const unknownCard = tray.querySelector('[data-intent-state="unknown"]');
    assert.ok(unknownCard, 'stashed card reflects unknown dispatch outcome state');
    assert.match(unknownCard.textContent, /check status|already been accepted|avoid duplicate/i, 'shows check-status guidance');
    assert.equal(unknownCard.querySelector('.dm-stashed-summary').textContent.includes('SECRET_DISPATCH_PROMPT_99'), false, 'raw prompt redacted from diagnostic summary');
    assert.equal(tray.textContent.includes('tok_xyz_888'), false, 'Bearer token redacted from stashed tray');

    // 3. Provider rejection shows key setup form; failed key save does NOT dispatch and redacts submitted API key!
    dispatchMode = 'provider_rejected';
    input.value = 'SECRET_DISPATCH_PROMPT_KEY';
    env.rootEl.querySelector('.amnion-input-row').dispatchEvent({ type: 'submit', preventDefault() {} });
    await new Promise((r) => setTimeout(r, 25));
    assert.equal(dispatchCalls, 2);

    const keyForm = tray.querySelector('.dm-stashed-auth-form');
    assert.ok(keyForm, 'provider_rejected surfaces key setup form');
    const keyInput = keyForm.querySelector('input');
    keyInput.value = 'nvapi-SUBMITTEDSECRET12345';
    keyForm.dispatchEvent({ type: 'submit', preventDefault() {} });
    await new Promise((r) => setTimeout(r, 25));

    assert.equal(keyCalls, 1, 'provider key save attempted');
    assert.equal(dispatchCalls, 2, 'MUST NOT auto-dispatch after provider key save fails');
    assert.equal(tray.textContent.includes('nvapi-SUBMITTEDSECRET12345'), false, 'submitted API key redacted from UI');
    assert.equal(tray.textContent.includes('sk-live-ECHOEDKEY999999'), false, 'echoed provider key redacted from UI');
    assert.ok(tray.querySelector('[data-amnion-error-category="provider_rejected"]'), 'surfaces actionable provider_rejected error on key form');
  } finally {
    app.destroy();
    env.restore();
  }
});

test('createAmnionAdapter redacts credentials and Bearer tokens from error messages', async () => {
  const amn = createAmnionAdapter({
    fetchImpl: async (url) => {
      if (String(url).endsWith('/session')) {
        return makeRawResponse(JSON.stringify({ token: 'sess-amn-1' }));
      }
      return makeRawResponse(JSON.stringify({
        error: 'auth_required',
        message: 'Provider rejected Bearer secret_tok_555 and api_key=sk-ant-SECRET987654321',
      }), { status: 401 });
    },
  });

  await assert.rejects(
    () => amn.setProvider({ provider: 'openai', api_key: 'sk-ant-SECRET987654321' }),
    (err) => {
      assert.equal(err.status, 401);
      assert.equal(err.message.includes('secret_tok_555'), false, 'Bearer token redacted from error message');
      assert.equal(err.message.includes('sk-ant-SECRET987654321'), false, 'API key redacted from error message');
      return true;
    },
  );
});
