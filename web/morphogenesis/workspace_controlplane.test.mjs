import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { mountWorkspace, WORKSPACE_SHELL_CONTRACT } from './workspace_shell.js';
import { createPreviewAdapter } from './preview_adapter.js';
import { createLocalHttpAdapter } from './local_http_adapter.js';
import {
  WorkspaceStore,
  CONTROL_PLANE_DOMAINS,
  CONTROL_PLANE_ROLES,
  CONTROL_PLANE_MANIFEST_SCHEMA,
  AGENT_EFFECTIVE_CONFIG_SCHEMA,
} from './workspace_substrate.js';
import { SHARED_FRONTEND_ALLOWLIST, auditSharedFrontendFile } from '../../tools/export-shared-frontend.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const webRoot = path.resolve(__dirname, '..');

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
    placeholder: '',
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
    contains(node) {
      if (node === el) return true;
      return children.some((c) => c.contains?.(node));
    },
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
    append(...nodes) {
      for (const n of nodes) if (n && typeof n === 'object') el.appendChild(n);
    },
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
    addEventListener(type, fn) {
      if (!listeners.has(type)) listeners.set(type, new Set());
      listeners.get(type).add(fn);
    },
    removeEventListener(type, fn) { listeners.get(type)?.delete(fn); },
    dispatchEvent(ev) {
      const evt = { preventDefault() {}, stopPropagation() {}, ...ev, target: el };
      for (const fn of [...(listeners.get(evt.type) || [])]) fn(evt);
      return true;
    },
    click() { el.dispatchEvent({ type: 'click' }); },
    focus() { ownerDoc.activeElement = el; },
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
  };
  return el;
}

function createFake2DContext() {
  return new Proxy({
    canvas: null, font: '', fillStyle: '', strokeStyle: '', globalAlpha: 1, lineWidth: 1,
    textAlign: 'left', textBaseline: 'alphabetic',
    measureText: (t) => ({ width: String(t || '').length * 7 }),
    createLinearGradient: () => ({ addColorStop() {} }),
    createRadialGradient: () => ({ addColorStop() {} }),
    createImageData: (w, h) => ({ data: new Uint8ClampedArray(Math.max(1, w) * Math.max(1, h) * 4), width: w, height: h }),
  }, {
    get(target, prop) { return prop in target ? target[prop] : () => {}; },
  });
}

function createFakeWebGL2Context() {
  const base = {
    COMPILE_STATUS: 0x8b81, LINK_STATUS: 0x8b82, VERTEX_SHADER: 0x8b31, FRAGMENT_SHADER: 0x8b30,
    ARRAY_BUFFER: 0x8892, STATIC_DRAW: 0x88e4, DYNAMIC_DRAW: 0x88e8, FLOAT: 0x1406,
    TRIANGLES: 0x0004, LINES: 0x0001, COLOR_BUFFER_BIT: 0x4000, DEPTH_BUFFER_BIT: 0x0100,
    DEPTH_TEST: 0x0b71, BLEND: 0x0be2, CULL_FACE: 0x0b44, SRC_ALPHA: 0x0302, ONE_MINUS_SRC_ALPHA: 0x0303,
    TEXTURE_2D: 0x0de1, RGBA: 0x1908, UNSIGNED_BYTE: 0x1401, FRAMEBUFFER: 0x8d40, RENDERBUFFER: 0x8d41,
    DEPTH_COMPONENT16: 0x81a5, COLOR_ATTACHMENT0: 0x8ce0, DEPTH_ATTACHMENT: 0x8d00,
    TEXTURE_MIN_FILTER: 0x2801, TEXTURE_MAG_FILTER: 0x2800, NEAREST: 0x2600, CLAMP_TO_EDGE: 0x812f,
    TEXTURE_WRAP_S: 0x2802, TEXTURE_WRAP_T: 0x2803,
    isContextLost: () => false,
    createShader: () => ({}),
    shaderSource: () => {},
    compileShader: () => {},
    getShaderParameter: () => true,
    getShaderInfoLog: () => '',
    deleteShader: () => {},
    createProgram: () => ({}),
    attachShader: () => {},
    linkProgram: () => {},
    getProgramParameter: () => true,
    getProgramInfoLog: () => '',
    deleteProgram: () => {},
    getAttribLocation: () => 0,
    getUniformLocation: () => ({}),
    createBuffer: () => ({}),
    createTexture: () => ({}),
    createFramebuffer: () => ({}),
    createRenderbuffer: () => ({}),
    checkFramebufferStatus: () => 0x8cd5,
    readPixels: (_x, _y, _w, _h, _f, _t, buf) => { if (buf) buf.fill(0); },
  };
  return new Proxy(base, { get(t, p) { return p in t ? t[p] : () => {}; } });
}

function createHarnessEnv() {
  let glContextsCreated = 0;
  const winListeners = new Map();
  const subscriberErrors = [];
  const doc = {
    activeElement: null,
    createElement(tag) {
      const node = createMockElement(tag, doc);
      if (String(tag).toLowerCase() === 'canvas') {
        node.getContext = (type) => {
          if (type === 'webgl2') {
            glContextsCreated++;
            return createFakeWebGL2Context();
          }
          if (type === '2d') return createFake2DContext();
          return null;
        };
      }
      return node;
    },
    createElementNS(_ns, tag) { return createMockElement(tag, doc); },
    createDocumentFragment() { return createMockElement('#fragment', doc); },
    querySelectorAll: () => [],
  };
  const win = {
    devicePixelRatio: 1,
    innerWidth: 1280,
    innerHeight: 800,
    location: { hash: '' },
    history: { replaceState(_s, _t, url) { win.location.hash = String(url || ''); } },
    addEventListener(type, fn) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      winListeners.get(type).add(fn);
    },
    removeEventListener(type, fn) { winListeners.get(type)?.delete(fn); },
    requestAnimationFrame: () => 1,
    cancelAnimationFrame: () => {},
    console: {
      error: (...args) => {
        const msg = args.map(String).join(' ');
        if (msg.includes('WorkspaceStore subscriber error')) subscriberErrors.push(msg);
      },
      warn: () => {},
      log: () => {},
    },
  };
  const prevRAF = globalThis.requestAnimationFrame;
  const prevCAF = globalThis.cancelAnimationFrame;
  const prevRO = globalThis.ResizeObserver;
  const prevWin = globalThis.window;
  const prevDoc = globalThis.document;
  win.ResizeObserver = class { observe() {} disconnect() {} };
  doc.defaultView = win;
  globalThis.window = win;
  globalThis.document = doc;
  globalThis.requestAnimationFrame = win.requestAnimationFrame;
  globalThis.cancelAnimationFrame = win.cancelAnimationFrame;
  globalThis.ResizeObserver = win.ResizeObserver;
  const rootEl = createMockElement('div', doc);
  return {
    doc,
    win,
    rootEl,
    get glContextsCreated() { return glContextsCreated; },
    get subscriberErrors() { return subscriberErrors; },
    restore() {
      globalThis.window = prevWin;
      globalThis.document = prevDoc;
      globalThis.requestAnimationFrame = prevRAF;
      globalThis.cancelAnimationFrame = prevCAF;
      globalThis.ResizeObserver = prevRO;
    },
  };
}

test('Role-Aware #drawer-control-plane: Org Admin, Contributor, Observer views, AAL2 step-up, CLI effective config, Cmd+K, 0 WebGL2 teardowns and 0 subscriber errors', async () => {
  const env = createHarnessEnv();
  const origErr = console.error;
  console.error = (...args) => {
    env.win.console.error(...args);
  };
  try {
    const adapter = createPreviewAdapter();
    const handle = mountWorkspace({
      rootEl: env.rootEl,
      adapter,
      initialRepoId: 'ref-observatory-core',
      theme: 'dark',
    });
    await handle.booted;

    const initialGLCount = env.glContextsCreated;
    assert.ok(initialGLCount >= 1, 'Initial WebGL2 canvas must mount');


    await handle.openControlPlane(true, { role: 'org_admin', aal: 'aal1', domain: 'delivery_policy' });
    const drawer = env.rootEl.querySelector('#drawer-control-plane');
    assert.ok(drawer, '#drawer-control-plane must exist');
    assert.equal(drawer.classList.contains('hidden'), false);
    assert.equal(drawer.getAttribute('data-cp-role'), 'org_admin');
    assert.equal(drawer.getAttribute('data-cp-aal'), 'aal1');
    assert.equal(drawer.getAttribute('data-cp-readonly'), 'false');
    assert.equal(drawer.getAttribute('data-cp-admin-controls-omitted'), 'false');

    const domainTabs = drawer.querySelectorAll('[data-cp-domain-tab]');
    assert.equal(domainTabs.length, 12, 'Org Admin view must render all 12 configuration domains');
    assert.ok(drawer.querySelector('[data-cp-aal-badge="aal1"]'), 'Org Admin AAL1 must render AAL2 step-up badge');


    const aal1Res = await handle.store.submitControlPlaneAction({
      domainId: 'delivery_policy',
      action: 'toggle_kill_switch',
      role: 'org_admin',
      aal: 'aal1',
    });
    assert.equal(aal1Res.ok, false);
    assert.equal(aal1Res.error, 'AAL2_STEP_UP_REQUIRED');


    await handle.openControlPlane(true, { role: 'org_admin', aal: 'aal2', domain: 'delivery_policy' });
    assert.ok(drawer.querySelector('[data-cp-aal-badge="aal2"]'), 'Org Admin AAL2 must render verified AAL2 badge');
    const aal2Res = await handle.store.submitControlPlaneAction({
      domainId: 'delivery_policy',
      action: 'toggle_kill_switch',
      role: 'org_admin',
      aal: 'aal2',
    });
    assert.equal(aal2Res.ok, true);
    assert.equal(aal2Res.grants_readiness, false);
    assert.equal(aal2Res.zero_repo_writes, true);
    assert.ok(aal2Res.receipt?.receipt_sha256);


    await handle.openControlPlane(true, { role: 'contributor', aal: 'aal1', domain: 'org_seats' });
    assert.equal(drawer.getAttribute('data-cp-role'), 'contributor');
    assert.equal(drawer.getAttribute('data-cp-admin-controls-omitted'), 'true');
    assert.equal(drawer.querySelector('[data-cp-run-action="manage_seat_allocation"]'), null, 'Contributor must NOT see billing/seat admin action buttons');
    assert.equal(drawer.querySelector('[data-cp-run-action="open_billing_handoff"]'), null, 'Contributor must NOT see billing handoff control');
    assert.ok(drawer.querySelector('[data-cp-admin-redacted="true"]'), 'org_seats must mark admin_fields_omitted for contributor');


    const contribAdminAttempt = await handle.store.submitControlPlaneAction({
      domainId: 'org_seats',
      action: 'manage_seat_allocation',
      role: 'contributor',
      aal: 'aal2',
    });
    assert.equal(contribAdminAttempt.ok, false);
    assert.equal(contribAdminAttempt.error, 'ORG_ADMIN_REQUIRED');


    await handle.openControlPlane(true, { role: 'contributor', aal: 'aal1', domain: 'inbound_iam' });
    assert.ok(drawer.querySelector('[data-cp-run-action="request_jit_elevation"]'), 'Contributor must see personal JIT elevation request action');
    assert.equal(drawer.querySelector('[data-cp-run-action="configure_inbound_idp"]'), null, 'Contributor must NOT see Org Admin IdP config button');


    await handle.openControlPlane(true, { role: 'overseer', aal: 'aal1', domain: 'delivery_policy' });
    assert.equal(drawer.getAttribute('data-cp-role'), 'overseer');
    assert.equal(drawer.getAttribute('data-cp-readonly'), 'true');
    assert.equal(drawer.getAttribute('data-cp-mutation-controls'), '0', 'Observer view must render ZERO mutation controls');
    assert.ok(drawer.querySelector('[data-cp-observe-only="true"]'), 'Observer view must render observe_only badge');
    assert.equal(drawer.querySelectorAll('[data-cp-run-action]').length, 0, 'Observer DOM must contain zero action buttons');
    const obsAttempt = await handle.store.submitControlPlaneAction({
      domainId: 'delivery_policy',
      action: 'toggle_kill_switch',
      role: 'overseer',
      aal: 'aal2',
    });
    assert.equal(obsAttempt.ok, false);
    assert.equal(obsAttempt.error, 'CONTROL_PLANE_READ_ONLY');


    const syntheticKey = ['AKIA', 'IOSFODNN7', 'EXAMPLE'].join('');
    const secretRes = await handle.store.submitControlPlaneAction({
      domainId: 'sdlc_connectors',
      action: 'manage_webhook_slot',
      parameters: { secret_ref_slot: syntheticKey },
      role: 'org_admin',
      aal: 'aal2',
    });
    assert.equal(secretRes.ok, false);
    assert.equal(secretRes.error, 'PLAINTEXT_SECRET_FORBIDDEN');


    await handle.openControlPlane(true, { role: 'contributor', tab: 'agent_config' });
    const cfgPreview = drawer.querySelector('[data-cp-agent-config-json="true"]');
    assert.ok(cfgPreview, 'Agent effective config JSON preview must render');
    assert.ok(cfgPreview.textContent.includes(AGENT_EFFECTIVE_CONFIG_SCHEMA));
    assert.ok(drawer.textContent.includes('decapod auth whoami --format json'));
    assert.ok(drawer.textContent.includes('decapod config effective --format json'));


    handle.openAmnion(true);
    const cmdInput = env.rootEl.querySelector('.amnion-input');
    assert.ok(cmdInput, 'Cmd+K command palette input must exist');
    cmdInput.value = 'control & access plane';
    cmdInput.dispatchEvent({ type: 'input' });
    const hits = env.rootEl.querySelectorAll('[data-cmdk-hit-kind="cockpit"]');
    assert.ok(hits.some((n) => n.textContent.includes('Control & Access Plane')), 'Cmd+K must surface Control & Access Plane');


    assert.equal(env.glContextsCreated, initialGLCount, 'Zero WebGL2 context teardowns allowed across role/tab/drawer transitions');
    assert.deepEqual(env.subscriberErrors, [], 'Zero WorkspaceStore subscriber errors allowed');

    handle.destroy?.();
  } finally {
    console.error = origErr;
    env.restore();
  }
});

test('Contracts, Local HTTP Adapter wiring, 17-file #151/#434 shared frontend conformance, and 0 U+2014 em-dashes across web/', async () => {
  assert.equal(CONTROL_PLANE_MANIFEST_SCHEMA, 'darkmatter.control_plane_manifest.v1');
  assert.equal(AGENT_EFFECTIVE_CONFIG_SCHEMA, 'decapod.effective-config.v1');
  assert.equal(CONTROL_PLANE_DOMAINS.length, 12);
  assert.deepEqual([...CONTROL_PLANE_ROLES], ['org_admin', 'contributor', 'overseer']);
  for (const m of [
    'fetchControlPlaneManifest',
    'fetchControlPlaneDomain',
    'fetchControlPlaneAgentConfig',
    'postControlPlaneDomainAction',
  ]) {
    assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes(m), `WORKSPACE_SHELL_CONTRACT missing ${m}`);
  }


  const calls = [];
  const httpAd = createLocalHttpAdapter({
    fetchImpl: async (u, init = {}) => {
      calls.push({ url: String(u), method: init.method || 'GET', headers: init.headers || {} });
      return { ok: true, status: 200, async json() { return { ok: true }; } };
    },
  });
  await httpAd.fetchControlPlaneManifest({ repoId: 'alpha', role: 'org_admin', aal: 'aal2' });
  await httpAd.fetchControlPlaneDomain({ repoId: 'alpha', domainId: 'delivery_policy', role: 'contributor' });
  await httpAd.fetchControlPlaneAgentConfig({ repoId: 'alpha', role: 'overseer' });
  await httpAd.postControlPlaneDomainAction({ repoId: 'alpha', domainId: 'delivery_policy', action: 'toggle_kill_switch', role: 'org_admin', aal: 'aal2' });
  assert.ok(calls.some((c) => c.url.includes('/api/v1/control-plane/manifest?repo=alpha&role=org_admin&aal=aal2')));
  assert.ok(calls.some((c) => c.url.includes('/api/v1/control-plane/domain/delivery_policy?repo=alpha&role=contributor')));
  assert.ok(calls.some((c) => c.url.includes('/api/v1/control-plane/agent-config?repo=alpha&role=overseer')));
  assert.ok(calls.some((c) => c.method === 'POST' && c.url.includes('/api/v1/control-plane/domain/delivery_policy') && c.headers['X-Darkmatter-AAL'] === 'aal2'));


  assert.equal(SHARED_FRONTEND_ALLOWLIST.length, 17);
  for (const fname of SHARED_FRONTEND_ALLOWLIST) {
    const content = fs.readFileSync(path.join(__dirname, fname), 'utf8');
    const res = auditSharedFrontendFile(fname, content);
    assert.equal(res.ok, true, `${fname} failed #151/#434 audit: ${res.findings.join('; ')}`);
  }


  const violations = [];
  const walk = (dir) => {
    for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, ent.name);
      if (ent.isDirectory()) walk(full);
      else {
        const text = fs.readFileSync(full, 'utf8');
        if (text.includes('\u2014')) violations.push(path.relative(webRoot, full));
      }
    }
  };
  walk(webRoot);
  assert.deepEqual(violations, [], `Found forbidden U+2014 em-dashes in web/: ${violations.join(', ')}`);
});

test('Golden-Key Lifecycle Panel inside cloud_kms_pq: Issue -> Verify Target -> Rotate -> Revoke, AAL2 step-up, RBAC read-only isolation, and ZeroSecret client refusal', async () => {
  const env = createHarnessEnv();
  const origErr = console.error;
  console.error = (...args) => {
    env.win.console.error(...args);
  };
  try {
    const adapter = createPreviewAdapter();
    const handle = mountWorkspace({
      rootEl: env.rootEl,
      adapter,
      initialRepoId: 'ref-observatory-core',
      theme: 'dark',
    });
    await handle.booted;
    const initialGLCount = env.glContextsCreated;

    await handle.openControlPlane(true, { role: 'org_admin', aal: 'aal1', domain: 'cloud_kms_pq' });
    const drawer = env.rootEl.querySelector('#drawer-control-plane');
    assert.ok(drawer.querySelector('[data-gk-panel="true"]'), 'Golden-key panel must render inside cloud_kms_pq');
    const initBadge = drawer.querySelector('[data-gk-status-badge="not_configured"]');
    assert.ok(initBadge, 'Initial state badge must be not_configured');
    assert.equal(initBadge.textContent, 'Not configured');

    // AAL1 Issue click shows inline AAL2 step-up banner cleanly.
    const issueBtnAal1 = drawer.querySelector('[data-gk-action="issue_golden_key"]');
    assert.ok(issueBtnAal1, 'Org Admin must see Issue Golden Key button when not_configured');
    issueBtnAal1.click();
    await new Promise((r) => setTimeout(r, 0));
    assert.ok(drawer.querySelector('[data-gk-aal2-banner="true"]'), 'AAL1 golden-key mutation must surface AAL2 step-up banner');
    assert.ok(drawer.querySelector('[data-gk-status-badge="not_configured"]'), 'Failed AAL1 issue must leave state not_configured');

    // Step up to AAL2 and click Issue Golden Key (single POST with expected_epoch: 0).
    await handle.openControlPlane(true, { role: 'org_admin', aal: 'aal2', domain: 'cloud_kms_pq' });
    const issueBtn = drawer.querySelector('[data-gk-action="issue_golden_key"]');
    assert.ok(issueBtn, 'Org Admin AAL2 must see Issue Golden Key button');
    issueBtn.click();
    await new Promise((r) => setTimeout(r, 0));

    // Pending target verification NEVER claims Protected.
    const pendBadge = drawer.querySelector('[data-gk-status-badge="pending_target_verification"]');
    assert.ok(pendBadge, 'Issued golden key must enter pending_target_verification');
    assert.equal(pendBadge.textContent, 'Pending target verification');
    assert.equal(drawer.querySelector('[data-gk-status-badge="protected"]'), null, 'Must never claim Protected while pending_target_verification');
    assert.ok(drawer.querySelector('[data-gk-copy-fingerprint="true"]'), 'Fingerprint copy button must render after issuance');
    assert.equal(drawer.querySelector('[data-gk-epoch]')?.textContent, '1');
    assert.equal(drawer.querySelectorAll('[data-gk-history-epoch]').length, 1);

    // Negative-control failure leaves state pending_target_verification.
    const negFail = await handle.store.submitControlPlaneAction({
      domainId: 'cloud_kms_pq',
      action: 'verify_golden_key_target',
      parameters: {
        repository_key: 'ref-observatory-core',
        expected_epoch: 1,
        idempotency_key: 'ui-neg-fail-1',
        unauthorized_candidates_rejected: false,
      },
      role: 'org_admin',
      aal: 'aal2',
    });
    assert.equal(negFail.ok, false);
    assert.equal(negFail.error, 'TARGET_VERIFICATION_FAILED');
    assert.ok(drawer.querySelector('[data-gk-status-badge="pending_target_verification"]'));

    // Observed negative-control rejection transitions to Protected.
    const verifyOk = await handle.store.submitControlPlaneAction({
      domainId: 'cloud_kms_pq',
      action: 'verify_golden_key_target',
      parameters: {
        repository_key: 'ref-observatory-core',
        expected_epoch: 1,
        idempotency_key: 'ui-verify-ok-1',
        unauthorized_candidates_rejected: true,
        probe_ref: 'neg-ctrl-1',
      },
      role: 'org_admin',
      aal: 'aal2',
    });
    assert.equal(verifyOk.ok, true);
    const protBadge = drawer.querySelector('[data-gk-status-badge="protected"]');
    assert.ok(protBadge, 'Observed negative-control rejection must transition badge to Protected');
    assert.equal(protBadge.textContent, 'Protected');
    assert.ok(drawer.querySelector('[data-gk-last-admission]')?.textContent.includes('unauthorized_rejected=true'));

    // Rotate Key advances to epoch 2 and preserves superseded epoch 1 in history.
    const rotBtn = drawer.querySelector('[data-gk-action="rotate_golden_key"]');
    assert.ok(rotBtn, 'Active key must render Rotate Key button');
    rotBtn.click();
    await new Promise((r) => setTimeout(r, 0));
    assert.equal(drawer.querySelector('[data-gk-epoch]')?.textContent, '2');
    assert.ok(drawer.querySelector('[data-gk-history-epoch="1"][data-gk-history-status="superseded"]'), 'Epoch 1 must remain immutably superseded');
    assert.ok(drawer.querySelector('[data-gk-history-epoch="2"][data-gk-history-status="active"]'), 'Epoch 2 must be active');

    // Contributor and Observer get read-only non-secret readback and ZERO admin controls.
    for (const roRole of ['contributor', 'overseer']) {
      await handle.openControlPlane(true, { role: roRole, aal: 'aal1', domain: 'cloud_kms_pq' });
      assert.ok(drawer.querySelector('[data-gk-readback="true"]'), `${roRole} must see non-secret golden-key readback`);
      assert.ok(drawer.querySelector('[data-gk-status-badge="protected"]'), `${roRole} must see current status badge`);
      assert.equal(drawer.querySelector('[data-gk-controls="true"]'), null, `${roRole} must NOT see admin golden-key controls`);
      assert.equal(drawer.querySelectorAll('[data-gk-action]').length, 0, `${roRole} must see zero golden-key action buttons`);
    }

    // Revoke Key opens inline confirmation prompt with reason and transitions to Revoked (hiding Rotate Key).
    await handle.openControlPlane(true, { role: 'org_admin', aal: 'aal2', domain: 'cloud_kms_pq' });
    const revBtn = drawer.querySelector('[data-gk-action="revoke_golden_key"]');
    assert.ok(revBtn, 'Org Admin must see Revoke Key button');
    revBtn.click();
    const reasonInput = drawer.querySelector('[data-gk-revoke-reason="true"]');
    const confirmBtn = drawer.querySelector('[data-gk-confirm-revoke="true"]');
    assert.ok(reasonInput && confirmBtn, 'Revoke Key must open confirmation prompt with reason input');
    reasonInput.value = 'incident_rotation_drill';
    reasonInput.dispatchEvent({ type: 'input' });
    confirmBtn.click();
    await new Promise((r) => setTimeout(r, 0));

    const revBadge = drawer.querySelector('[data-gk-status-badge="revoked"]');
    assert.ok(revBadge, 'Confirmed revocation must show Revoked badge');
    assert.equal(revBadge.textContent, 'Revoked');
    assert.equal(drawer.querySelector('[data-gk-action="rotate_golden_key"]'), null, 'Revoked key must not expose Rotate Key control');
    assert.ok(drawer.querySelector('[data-gk-history-epoch="2"][data-gk-history-status="revoked"]'), 'Epoch 2 must be marked revoked in history');

    // Client ZeroSecret guard blocks kms_key_ref, kms_arn, signing_secret, and private_key before transmission.
    for (const [k, v] of [
      ['private_key', 'raw-key'],
      ['kms_key_ref', 'kms-slot-1'],
      ['kms_arn', 'arn:aws:kms:us-east-1:123456789012:key/test'],
      ['signing_secret', 'hmac-secret'],
    ]) {
      const blocked = await handle.store.submitControlPlaneAction({
        domainId: 'cloud_kms_pq',
        action: 'issue_golden_key',
        parameters: { [k]: v },
        role: 'org_admin',
        aal: 'aal2',
      });
      assert.equal(blocked.ok, false);
      assert.equal(blocked.error, 'PLAINTEXT_SECRET_FORBIDDEN', `client must block forbidden field ${k}`);
    }

    // Zero private key export buttons, zero YAML editors, zero approval queues, zero em-dashes in rendered text.
    const text = drawer.textContent;
    assert.equal(text.includes('\u2014'), false, 'Rendered drawer text must contain zero em-dashes');
    assert.equal(/export private key|download private key/i.test(text), false, 'Must not expose private key export controls');
    assert.equal(env.glContextsCreated, initialGLCount, 'Zero WebGL2 context teardowns allowed');
    assert.deepEqual(env.subscriberErrors, [], 'Zero WorkspaceStore subscriber errors allowed');

    handle.destroy?.();
  } finally {
    console.error = origErr;
    env.restore();
  }
});
