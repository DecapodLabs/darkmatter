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
  WAVE4A_DRAWER_IDS,
  MATURITY_TIERS,
  MARKETPLACE_TRUST_BADGES,
  detectClientPlaintextSecret,
} from './workspace_substrate.js';
import {
  POSTMORTEM_HANDOFF_SCHEMA,
  buildPostmortemTodoDrafts,
  buildScorecardRemediationDrafts,
  queueEvidenceFindingAsTask,
} from './workspace_amnion.js';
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

test('Wave 4A Drawers: War-Room, Maturity Scorecards & Briefings, Curated Marketplace, 0 WebGL2 teardown & 0 subscriber errors', async () => {
  const env = createHarnessEnv();
  const origErr = console.error;
  const storeErrs = [];
  console.error = (...args) => {
    const msg = args.map(String).join(' ');
    if (msg.includes('WorkspaceStore subscriber error')) storeErrs.push(msg);
  };

  let ws;
  try {
    ws = mountWorkspace({
      rootEl: env.rootEl,
      adapter: createPreviewAdapter(),
      theme: 'dark',
    });
    await ws.booted;
    const glBefore = env.glContextsCreated;


    await ws.openWarRoom(true);
    const wrDrawer = env.rootEl.querySelector('#drawer-warroom');
    assert.ok(wrDrawer && !wrDrawer.classList.contains('hidden'), 'war-room drawer opens');
    assert.equal(wrDrawer.getAttribute('data-grants-readiness'), 'false');
    assert.equal(wrDrawer.getAttribute('data-zero-repo-writes'), 'true');
    assert.equal(wrDrawer.getAttribute('data-remote-guarded'), 'true');
    assert.match(wrDrawer.textContent, /CauseUnknown/);
    assert.match(wrDrawer.textContent, /antigravity-ref/);

    wrDrawer.querySelector('[data-cockpit-tab="hypotheses"]').click();
    assert.ok(wrDrawer.querySelector('[data-cause-unknown="true"]'), 'CauseUnknown abstention rendered');
    assert.match(wrDrawer.textContent, /Ruled out:/);

    wrDrawer.querySelector('[data-cockpit-tab="mitigations"]').click();
    assert.match(wrDrawer.textContent, /rcpt_preview_001/);

    wrDrawer.querySelector('[data-cockpit-tab="postmortem"]').click();
    assert.ok(wrDrawer.querySelector('[data-postmortem-schema="decapod.postmortem.v1"][data-zero-transcript="true"]'));
    assert.match(wrDrawer.textContent, /Bundle SHA-256/);


    await ws.openScorecards(true);
    const scDrawer = env.rootEl.querySelector('#drawer-scorecards');
    assert.ok(scDrawer && !scDrawer.classList.contains('hidden'), 'scorecards drawer opens');
    assert.equal(scDrawer.getAttribute('data-grants-readiness'), 'false');
    assert.equal(scDrawer.getAttribute('data-null-never-zero'), 'true');
    assert.equal(scDrawer.getAttribute('data-fleet-ceiling'), 'unobserved');
    assert.match(scDrawer.textContent, /unobserved \(0\/0\)/);
    assert.match(scDrawer.textContent, /16\/18/);

    scDrawer.querySelector('[data-cockpit-tab="groups"]').click();
    assert.ok(scDrawer.querySelector('[data-group-ceiling="unobserved"]'), 'strict min-tier group ceiling preserved');

    scDrawer.querySelector('[data-cockpit-tab="briefing"]').click();
    assert.ok(scDrawer.querySelector('[data-briefing-schema="darkmatter.executive_briefing.v1"][data-zero-source-code-clutter="true"][data-zero-employee-surveillance="true"]'));
    assert.match(scDrawer.textContent, /Briefing SHA-256/);


    await ws.openMarketplace(true);
    const mpDrawer = env.rootEl.querySelector('#drawer-marketplace');
    assert.ok(mpDrawer && !mpDrawer.classList.contains('hidden'), 'marketplace drawer opens');
    assert.equal(mpDrawer.getAttribute('data-grants-readiness'), 'false');
    assert.equal(mpDrawer.getAttribute('data-zero-static-secrets'), 'true');
    assert.equal(mpDrawer.getAttribute('data-never-mutates-decapod'), 'true');
    assert.match(mpDrawer.textContent, /HashiCorp Vault/);
    assert.match(mpDrawer.textContent, /VerifiedDigest/);
    assert.match(mpDrawer.textContent, /ZeroStaticSecret/);
    assert.match(mpDrawer.textContent, /DefaultDenyEgress/);

    mpDrawer.querySelector('[data-cockpit-tab="wizard"]').click();
    assert.ok(mpDrawer.querySelector('[data-wizard-schema="darkmatter.marketplace_wizard.v1"][data-never-writes-static-secrets="true"]'));
    assert.match(mpDrawer.textContent, /default_deny_egress = true/);
    assert.match(mpDrawer.textContent, /static_secrets_permitted=false/);


    assert.equal(env.glContextsCreated, glBefore, 'opening all 3 Wave 4A drawers must cause 0 WebGL2 teardowns');
    assert.deepEqual(storeErrs, [], '0 WorkspaceStore subscriber errors');
    assert.deepEqual(env.subscriberErrors, [], '0 harness subscriber errors');
  } finally {
    console.error = origErr;
    ws?.destroy();
    env.restore();
  }
});

test('Wave 4A contracts: plaintext secret refusal, Amnion handoffs, local HTTP URLs, 17-file #151/#434 audit & 0 U+2014 em-dashes in web/', async () => {
  assert.deepEqual(WAVE4A_DRAWER_IDS, ['warroom', 'scorecards', 'marketplace']);
  assert.deepEqual(MATURITY_TIERS, ['failing', 'unobserved', 'bronze', 'silver', 'gold', 'platinum']);
  assert.deepEqual(MARKETPLACE_TRUST_BADGES, ['VerifiedDigest', 'ZeroStaticSecret', 'ReadOnlyObserved', 'SandboxedWasmOrStdio', 'DefaultDenyEgress', 'Unverified']);
  assert.equal(POSTMORTEM_HANDOFF_SCHEMA, 'decapod.postmortem.v1');
  assert.equal(SHARED_FRONTEND_ALLOWLIST.length, 17, '#151 17-file shared frontend allowlist preserved');

  for (const m of [
    'fetchWarRoomSessions', 'fetchWarRoomSession', 'createWarRoomSession', 'postWarRoomEvent',
    'fetchScorecardsOverview', 'fetchScorecardsBriefing',
    'fetchMarketplaceCatalog', 'fetchMarketplaceWizard',
  ]) {
    assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes(m), `contract includes ${m}`);
  }


  const syntheticKey = ['AKIA', 'IOSFODNN7', 'EXAMPLE'].join('');
  assert.equal(detectClientPlaintextSecret(syntheticKey), true);
  assert.equal(detectClientPlaintextSecret('ghp_' + 'A'.repeat(32)), true);
  assert.equal(detectClientPlaintextSecret('DARKMATTER_SECRET_CANARY_UI_CHECK'), true);
  assert.equal(detectClientPlaintextSecret('acme-org'), false);

  const previewStore = new WorkspaceStore({ adapter: createPreviewAdapter() });
  await previewStore.loadEstate();
  await previewStore.loadRepo(previewStore.repoKey || 'default');


  const wizRejected = await previewStore.loadMarketplaceWizard({ extensionId: 'aws', org: syntheticKey });
  assert.equal(wizRejected.ok, false);
  assert.equal(wizRejected.error, 'plaintext_secret_rejected');


  const wrBlocked = await previewStore.appendWarRoomEvent({ kind: 'annotation_added', summary: 'Blocked' });
  assert.equal(wrBlocked.ok, false);
  assert.equal(wrBlocked.error, 'remote_read_only');


  const ses = await previewStore.loadWarRoomSession();
  const pmDrafts = buildPostmortemTodoDrafts(ses.postmortem, previewStore);
  assert.ok(pmDrafts.length > 0 && pmDrafts[0].zero_transcript === true && pmDrafts[0].can_queue_local === false);
  const blockedQueue = await queueEvidenceFindingAsTask(previewStore, pmDrafts[0]);
  assert.equal(blockedQueue.ok, false);
  assert.equal(blockedQueue.error, 'remote_read_only');

  const ov = await previewStore.loadScorecardsOverview();
  const scDrafts = buildScorecardRemediationDrafts(ov, previewStore);
  assert.ok(scDrafts.length > 0 && scDrafts[0].can_queue_local === false);


  const urls = [];
  const httpAd = createLocalHttpAdapter({
    fetchImpl: async (u) => {
      urls.push(String(u));
      return { ok: true, status: 200, async json() { return { ok: true }; } };
    },
  });
  await httpAd.fetchWarRoomSessions({ repoId: 'alpha' });
  await httpAd.fetchWarRoomSession({ sessionId: 'wr_1', repoId: 'alpha', sinceSeq: 2 });
  await httpAd.fetchScorecardsOverview({ repoId: 'alpha', group: 'core' });
  await httpAd.fetchScorecardsBriefing({ repoId: 'alpha', group: 'core', audience: 'boardroom' });
  await httpAd.fetchMarketplaceCatalog({ repoId: 'alpha', category: 'hashicorp' });
  await httpAd.fetchMarketplaceWizard({ extensionId: 'hashicorp-vault', org: 'acme', repoId: 'alpha' });
  assert.ok(urls.some((u) => u.includes('/api/v1/warroom/sessions?repo=alpha')));
  assert.ok(urls.some((u) => u.includes('/api/v1/warroom/sessions/wr_1?repo=alpha&since_seq=2')));
  assert.ok(urls.some((u) => u.includes('/api/v1/scorecards/overview?repo=alpha&group=core')));
  assert.ok(urls.some((u) => u.includes('/api/v1/scorecards/briefing?repo=alpha&group=core&audience=boardroom&format=json')));
  assert.ok(urls.some((u) => u.includes('/api/v1/marketplace/catalog?repo=alpha&category=hashicorp')));
  assert.ok(urls.some((u) => u.includes('/api/v1/marketplace/wizard/hashicorp-vault?org=acme&repo=alpha')));


  for (const filename of SHARED_FRONTEND_ALLOWLIST) {
    const content = fs.readFileSync(path.join(__dirname, filename), 'utf8');
    const audit = auditSharedFrontendFile(filename, content);
    assert.equal(audit.ok, true, `#434 audit failed for ${filename}: ${audit.findings.join('; ')}`);
  }


  const offenders = [];
  const scan = (dir) => {
    for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, ent.name);
      if (ent.isDirectory()) scan(full);
      else if (/\.(html|css|js|mjs|json|md|svg)$/i.test(ent.name)) {
        const txt = fs.readFileSync(full, 'utf8');
        if (txt.includes('\u2014')) offenders.push(path.relative(webRoot, full));
      }
    }
  };
  scan(webRoot);
  assert.deepEqual(offenders, [], `Found forbidden U+2014 em-dash in web/: ${offenders.join(', ')}`);
});
