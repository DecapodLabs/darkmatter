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
  WAVE4B_DRAWER_IDS,
  FORMAL_PROOF_VERDICTS,
  FORMAL_PROVER_FAMILIES,
  PARTNER_ALLOWED_SLICES,
  isFormalProofDischarged,
} from './workspace_substrate.js';
import {
  SANDBOX_REPORT_SCHEMA,
  FORMAL_PROOF_SCHEMA,
  buildSandboxRemediationDrafts,
  buildFormalCounterexampleTodoDrafts,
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

test('Wave 4B Drawers: Sandbox, M&A/Air-Gap Diligence & Formal/PQ Strata with 0 WebGL2 teardowns and 0 subscriber errors', async () => {
  const env = createHarnessEnv();
  const origErr = console.error;
  const storeErrs = [];
  console.error = (...args) => {
    const msg = args.map(String).join(' ');
    if (msg.includes('WorkspaceStore subscriber error')) storeErrs.push(msg);
  };
  try {
    const handle = mountWorkspace({
      rootEl: env.rootEl,
      adapter: createPreviewAdapter(),
      initialRepoId: 'default',
      theme: 'dark',
    });
    await handle.booted;
    const glBefore = env.glContextsCreated;
    assert.ok(glBefore >= 1, 'initial WebGL2 context must be mounted');


    await handle.openSandbox(true, { tab: 'blast' });
    const sbEl = env.rootEl.querySelector('#drawer-sandbox');
    assert.ok(sbEl && !sbEl.classList.contains('hidden'));
    assert.equal(sbEl.getAttribute('data-authoritative'), 'false');
    assert.equal(sbEl.getAttribute('data-grants-readiness'), 'false');
    assert.equal(sbEl.getAttribute('data-bypasses-decapod-validate'), 'false');
    assert.equal(sbEl.getAttribute('data-zero-repo-writes'), 'true');
    assert.equal(sbEl.getAttribute('data-epistemic-label'), 'CounterfactualEstimate');
    assert.ok(sbEl.textContent.includes('CounterfactualEstimate'));
    await handle.openSandbox(true, { tab: 'deltas' });
    assert.ok(sbEl.textContent.includes('SQL Migration Lock Impact'));
    await handle.openSandbox(true, { tab: 'presets' });
    assert.ok(sbEl.textContent.includes('Post-Quantum Hybrid'));


    await handle.openDiligence(true, { tab: 'room' });
    const dilEl = env.rootEl.querySelector('#drawer-diligence');
    assert.ok(dilEl && !dilEl.classList.contains('hidden'));
    assert.equal(dilEl.getAttribute('data-zero-source-code-exposed'), 'true');
    assert.equal(dilEl.getAttribute('data-zero-secret-values'), 'true');
    assert.equal(dilEl.getAttribute('data-grants-readiness'), 'false');
    assert.ok(dilEl.textContent.includes('zero_source=true'));
    await handle.openDiligence(true, { tab: 'airgap' });
    assert.ok(dilEl.textContent.includes('air_gap_enforced=true'));
    assert.ok(dilEl.textContent.includes('unsupported_in_air_gap'));
    await handle.openDiligence(true, { tab: 'partner' });
    assert.ok(dilEl.textContent.includes('zero_cross_tenant=true'));


    await handle.openFormal(true, { tab: 'strata' });
    const fmEl = env.rootEl.querySelector('#drawer-formal');
    assert.ok(fmEl && !fmEl.classList.contains('hidden'));
    assert.equal(fmEl.getAttribute('data-grants-readiness'), 'false');
    assert.equal(fmEl.getAttribute('data-zero-employee-surveillance'), 'true');
    assert.ok(fmEl.textContent.includes('ProofObligationDischarged'));
    assert.ok(fmEl.textContent.includes('CounterexampleFound'));
    assert.ok(fmEl.textContent.includes('SolverTimeout'));
    assert.ok(fmEl.textContent.includes('SolverUnavailable'));
    await handle.openFormal(true, { tab: 'pq' });
    assert.ok(fmEl.textContent.includes('FIPS-203'));
    assert.ok(fmEl.textContent.includes('sealed_slh_dsa'));
    assert.ok(fmEl.textContent.includes('classical_only_at_risk'));
    await handle.openFormal(true, { tab: 'outcomes' });
    assert.ok(fmEl.textContent.includes('zero_employee_surveillance=true'));
    assert.ok(fmEl.textContent.includes('Autonomous PQ/CBOM Migration Wave'));


    assert.equal(env.glContextsCreated, glBefore, 'Wave 4B drawer transitions must cause 0 WebGL2 teardowns');
    assert.equal(env.subscriberErrors.length, 0);
    assert.equal(storeErrs.length, 0);

    handle.destroy();
  } finally {
    console.error = origErr;
    env.restore();
  }
});

test('Wave 4B Store Contracts, Honesty Helpers, HTTP Adapter, 17-File #151/#434 Audit & Zero U+2014 Em-Dashes in web/', async () => {
  assert.deepEqual(WAVE4B_DRAWER_IDS, ['sandbox', 'diligence', 'formal']);
  assert.deepEqual(FORMAL_PROOF_VERDICTS, ['Unproven', 'CounterexampleFound', 'ProofObligationDischarged', 'SolverTimeout', 'SolverUnavailable']);
  assert.deepEqual(FORMAL_PROVER_FAMILIES, ['Kani', 'TLA+', 'Verus', 'Lean', 'PropertySymbolic']);
  assert.equal(PARTNER_ALLOWED_SLICES.length, 5);
  assert.equal(SANDBOX_REPORT_SCHEMA, 'decapod.simulation-report.v1');
  assert.equal(FORMAL_PROOF_SCHEMA, 'decapod.formal-proof.v1');

  for (const m of [
    'fetchSandboxOverview', 'runSandboxSimulation',
    'fetchDiligenceRoom', 'fetchDiligenceAirGap', 'fetchDiligencePartnerView',
    'fetchFormalStrata', 'fetchFormalPQGraph', 'fetchFormalOutcomes',
  ]) {
    assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes(m), `missing optional_adapter_methods entry ${m}`);
  }


  assert.equal(isFormalProofDischarged({ effective_verdict: 'ProofObligationDischarged', invalidated_by_digest_drift: false, guarded_files: [{ digest_matched: true }] }), true);
  assert.equal(isFormalProofDischarged({ effective_verdict: 'ProofObligationDischarged', invalidated_by_digest_drift: true }), false);
  assert.equal(isFormalProofDischarged({ effective_verdict: 'ProofObligationDischarged', guarded_files: [{ digest_matched: false }] }), false);
  assert.equal(isFormalProofDischarged({ effective_verdict: 'SolverTimeout' }), false);
  assert.equal(isFormalProofDischarged({ effective_verdict: 'SolverUnavailable' }), false);
  assert.equal(isFormalProofDischarged({ effective_verdict: 'CounterexampleFound' }), false);

  const store = new WorkspaceStore({ adapter: createPreviewAdapter() });
  await store.loadEstate();
  await store.loadRepo(store.repoKey || 'default');


  const syntheticKey = ['AKIA', 'IOSFODNN7', 'EXAMPLE'].join('');
  const badSim = await store.runSandboxSimulation({
    title: 'Bad',
    mutations: [{ kind: 'file_edit', summary: 'leaked ' + syntheticKey }],
  });
  assert.equal(badSim.ok, false);
  assert.equal(badSim.error, 'secret_input_rejected');


  const badPartner = await store.loadDiligencePartnerView({ slices: ['source_code'] });
  assert.equal(badPartner.ok, false);
  assert.equal(badPartner.error, 'forbidden_partner_slice');


  const ov = await store.loadSandboxOverview();
  assert.ok(buildSandboxRemediationDrafts(ov.default_preview_report, store).length > 0);
  const strata = await store.loadFormalStrata();
  assert.ok(buildFormalCounterexampleTodoDrafts(strata, store).length > 0);


  const urls = [];
  const httpAd = createLocalHttpAdapter({
    fetchImpl: async (u) => {
      urls.push(String(u));
      return { ok: true, status: 200, async json() { return { ok: true }; } };
    },
  });
  await httpAd.fetchSandboxOverview({ repoId: 'alpha' });
  await httpAd.runSandboxSimulation({ repoId: 'alpha', title: 'What-If', mutations: [{ kind: 'file_edit', path: 'a.go' }] });
  await httpAd.fetchDiligenceRoom({ repoId: 'alpha' });
  await httpAd.fetchDiligenceAirGap({ verifyDigest: 'a'.repeat(64) });
  await httpAd.fetchDiligencePartnerView({ repoId: 'alpha', partnerId: 'p1', slices: ['maturity_tier'] });
  await httpAd.fetchFormalStrata({ repoId: 'alpha', prover: 'Kani' });
  await httpAd.fetchFormalPQGraph({ repoId: 'alpha', fips: 'FIPS-203' });
  await httpAd.fetchFormalOutcomes({ repoId: 'alpha', horizon: '24m-36m' });

  assert.ok(urls.some((u) => u.includes('/api/v1/sandbox/overview?repo=alpha')));
  assert.ok(urls.some((u) => u.includes('/api/v1/sandbox/simulate')));
  assert.ok(urls.some((u) => u.includes('/api/v1/diligence/room?repo=alpha')));
  assert.ok(urls.some((u) => u.includes('/api/v1/diligence/airgap?verify_digest=')));
  assert.ok(urls.some((u) => u.includes('/api/v1/diligence/partner?repo=alpha&partner_id=p1&slices=maturity_tier')));
  assert.ok(urls.some((u) => u.includes('/api/v1/formal/strata?repo=alpha&prover=Kani')));
  assert.ok(urls.some((u) => u.includes('/api/v1/formal/pq-graph?repo=alpha&fips=FIPS-203')));
  assert.ok(urls.some((u) => u.includes('/api/v1/formal/outcomes?repo=alpha&horizon=24m-36m')));


  assert.equal(SHARED_FRONTEND_ALLOWLIST.length, 17);
  for (const filename of SHARED_FRONTEND_ALLOWLIST) {
    const fullPath = path.join(__dirname, filename);
    const content = fs.readFileSync(fullPath, 'utf8');
    const audit = auditSharedFrontendFile(filename, content);
    assert.equal(audit.ok, true, `shared frontend audit failed for ${filename}: ${audit.findings.join('; ')}`);
  }


  const walkWeb = (dir) => {
    for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
      const p = path.join(dir, ent.name);
      if (ent.isDirectory()) walkWeb(p);
      else {
        const raw = fs.readFileSync(p, 'utf8');
        assert.equal(raw.includes('\u2014'), false, `Found forbidden U+2014 em-dash in ${p}`);
      }
    }
  };
  walkWeb(webRoot);
});
