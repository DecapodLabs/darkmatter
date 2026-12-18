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
  WAVE3B_COCKPIT_IDS,
  COMPLIANCE_VERDICT_STATES,
  stripForbiddenSecretFields,
} from './workspace_substrate.js';
import {
  FLEET_INITIATIVE_DRAFT_SCHEMA,
  buildEvidenceAnchoredTodoDraft,
  buildFleetInitiativeDraft,
  queueEvidenceFindingAsTask,
} from './workspace_amnion.js';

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

test('Wave 3B Spatial Cockpits: all 4 drawers, tabs, zero WebGL2 teardown, zero subscriber errors & remote guards', async () => {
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


    await ws.openSecurityLens(true);
    const secDrawer = env.rootEl.querySelector('#drawer-security-lens');
    assert.ok(secDrawer && !secDrawer.classList.contains('hidden'), 'security lens drawer opens');
    assert.equal(secDrawer.getAttribute('data-zero-secret-values'), 'true');
    assert.equal(secDrawer.getAttribute('data-grants-readiness'), 'false');
    assert.match(secDrawer.textContent, /SIGNING_KEY_SLOT/);
    assert.match(secDrawer.textContent, /zero_plaintext_held=true/);

    secDrawer.querySelector('[data-cockpit-tab="cbom"]').click();
    assert.match(secDrawer.textContent, /FIPS-203/);
    assert.match(secDrawer.textContent, /FIPS-204/);
    assert.match(secDrawer.textContent, /X25519MLKEM768/);

    secDrawer.querySelector('[data-cockpit-tab="supply_chain"]').click();
    assert.ok(secDrawer.querySelector('[data-hop-stage="slsa_cosign"][data-hop-status="unobserved"]'), 'unobserved hop explicitly disclosed');
    assert.match(secDrawer.textContent, /CVE-2026-0001/);

    secDrawer.querySelector('[data-cockpit-tab="data_lineage"]').click();
    assert.match(secDrawer.textContent, /zero_row_data_sampled=true/);
    assert.match(secDrawer.textContent, /rls_enforced/);


    await ws.openInquisitionCockpit(true);
    const inqDrawer = env.rootEl.querySelector('#drawer-inquisition-cockpit');
    assert.ok(inqDrawer && !inqDrawer.classList.contains('hidden'), 'inquisition cockpit opens');
    assert.equal(inqDrawer.getAttribute('data-grants-readiness'), 'false');
    assert.match(inqDrawer.textContent, /antigravity-ref/);
    assert.match(inqDrawer.textContent, /FleetDispute/);

    inqDrawer.querySelector('[data-cockpit-tab="backtrace"]').click();
    assert.ok(inqDrawer.querySelector('[data-cause-unknown="true"]'), 'CauseUnknown abstention rendered');
    assert.match(inqDrawer.textContent, /CauseUnknown/);

    inqDrawer.querySelector('[data-cockpit-tab="worldlines"]').click();
    assert.match(inqDrawer.textContent, /null_never_zero=true/);
    assert.match(inqDrawer.textContent, /zero_employee_surveillance=true/);
    assert.match(inqDrawer.textContent, /verified_fresh/);

    inqDrawer.querySelector('[data-cockpit-tab="aiml"]').click();
    assert.ok(inqDrawer.querySelector('[data-silent-model-routing="false"][data-auto-promotion-enabled="false"]'));
    assert.match(inqDrawer.textContent, /pareto_optimal/);


    await ws.openSteeringCockpit(true);
    const steerDrawer = env.rootEl.querySelector('#drawer-steering-cockpit');
    assert.ok(steerDrawer && !steerDrawer.classList.contains('hidden'), 'steering cockpit opens');
    assert.equal(steerDrawer.getAttribute('data-grants-readiness'), 'false');
    assert.equal(steerDrawer.getAttribute('data-bypasses-decapod-validate'), 'false');
    assert.equal(steerDrawer.getAttribute('data-selection-is-context-only'), 'true');
    assert.equal(steerDrawer.getAttribute('data-mutating-action-executed'), 'false');
    assert.match(steerDrawer.textContent, /Continue Observing/);

    steerDrawer.querySelector('[data-cockpit-tab="amnion"]').click();
    assert.match(steerDrawer.textContent, /darkmatter\.fleet_initiative_draft\.v1/);
    assert.ok(steerDrawer.querySelector('[data-remote-guarded="true"]'), 'remote/preview read-only guard active on Amnion loop');

    steerDrawer.querySelector('[data-cockpit-tab="compliance"]').click();
    assert.ok(steerDrawer.querySelector('[data-compliance-pack-schema="decapod.compliance_pack.v1"][data-offline-verifiable="true"]'));
    assert.match(steerDrawer.textContent, /Merkle Root SHA-256/);
    assert.ok(steerDrawer.querySelector('[data-compliance-verdict="Satisfied"]'));
    assert.ok(steerDrawer.querySelector('[data-compliance-verdict="Unobserved"]'));

    steerDrawer.querySelector('[data-cockpit-tab="executive"]').click();
    assert.ok(steerDrawer.querySelector('[data-zero-source-code-clutter="true"][data-zero-employee-surveillance="true"]'));


    await ws.openIdentityCockpit(true);
    const idDrawer = env.rootEl.querySelector('#drawer-identity-cockpit');
    assert.ok(idDrawer && !idDrawer.classList.contains('hidden'), 'identity cockpit opens');
    assert.equal(idDrawer.getAttribute('data-zero-plaintext-credentials'), 'true');
    assert.equal(idDrawer.getAttribute('data-per-viewer-scoped'), 'true');
    assert.match(idDrawer.textContent, /token_values_omitted=true/);

    idDrawer.querySelector('[data-cockpit-tab="directory"]').click();
    assert.ok(idDrawer.querySelector('[data-permission-model="ReBAC"]'));
    assert.ok(idDrawer.querySelector('[data-over-privileged="true"]'));

    idDrawer.querySelector('[data-cockpit-tab="nhi"]').click();
    assert.match(idDrawer.textContent, /zero_static_keys=true/);

    idDrawer.querySelector('[data-cockpit-tab="jit"]').click();
    assert.ok(idDrawer.querySelector('[data-remote-guarded="true"]'), 'remote/preview guard active on JIT ledger');
    assert.ok(idDrawer.querySelector('[data-can-approve-in-darkmatter="false"]'));


    assert.equal(env.glContextsCreated, glBefore, 'opening all 4 Wave 3B cockpits must cause 0 WebGL2 teardowns');
    assert.deepEqual(storeErrs, [], '0 WorkspaceStore subscriber errors');
    assert.deepEqual(env.subscriberErrors, [], '0 harness subscriber errors');
  } finally {
    console.error = origErr;
    ws?.destroy();
    env.restore();
  }
});

test('Wave 3B contracts: secret stripping, Amnion evidence drafts, local HTTP routes & zero U+2014 em-dashes in web/', async () => {
  assert.deepEqual(WAVE3B_COCKPIT_IDS, ['security_lens', 'inquisition_cockpit', 'steering_cockpit', 'identity_cockpit']);
  assert.deepEqual(COMPLIANCE_VERDICT_STATES, ['Satisfied', 'Partial', 'Unsatisfied', 'Unobserved', 'NotApplicable']);
  assert.equal(FLEET_INITIATIVE_DRAFT_SCHEMA, 'darkmatter.fleet_initiative_draft.v1');

  for (const m of ['fetchSecurityLens', 'fetchInquisitionCockpit', 'fetchSteeringOverview', 'fetchIdentityCockpit']) {
    assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes(m), `contract includes ${m}`);
  }


  const sanitized = stripForbiddenSecretFields({
    slot_name: 'SIGNING_KEY_SLOT',
    secret_value: 'must_never_reach_browser',
    nested: { raw_token: 'must_strip', private_key: 'must_strip', safe: 'kept' },
  });
  assert.equal(sanitized.slot_name, 'SIGNING_KEY_SLOT');
  assert.equal('secret_value' in sanitized, false);
  assert.equal('raw_token' in sanitized.nested, false);
  assert.equal('private_key' in sanitized.nested, false);
  assert.equal(sanitized.nested.safe, 'kept');


  const remoteStore = new WorkspaceStore({ adapter: createPreviewAdapter() });
  await remoteStore.loadEstate();
  await remoteStore.loadRepo(remoteStore.repoKey || 'default');
  const blocked = await queueEvidenceFindingAsTask(remoteStore, { finding_kind: 'cbom_weak', title: 'Migrate RSA', ref: 'cbom:1' });
  assert.equal(blocked.ok, false);
  assert.equal(blocked.error, 'remote_read_only');

  const createdPayloads = [];
  const basePreview = createPreviewAdapter();
  const localStore = new WorkspaceStore({
    adapter: {
      ...basePreview,
      surface: 'local_desktop',
      getCapabilities: () => ({ surface: 'local_desktop', remote_view: false }),
      getCapabilityDisclosure: () => ({ surface: 'local_desktop', read_only_remote: false }),
      fetchDiscoveryIllumination: async (args) => ({ ...(await basePreview.fetchDiscoveryIllumination(args)), remote_view_read_only: false }),
      createDecapodTodo: async (payload) => {
        createdPayloads.push(payload);
        return { ok: true, id: 'todo_wave3b_01' };
      },
    },
  });
  await localStore.loadEstate();
  await localStore.loadRepo(localStore.repoKey || 'default');
  const draft = buildEvidenceAnchoredTodoDraft({ finding_kind: 'compliance_gap', title: 'Close DORA gap', ref: 'compliance:DORA-ART.11', scope: 'api/gateway' }, localStore);
  assert.equal(draft.zero_transcript, true);
  assert.equal(draft.can_queue_local, true);
  const initDraft = buildFleetInitiativeDraft([draft], localStore, 'Compliance Remediation');
  assert.equal(initDraft.schema_version, FLEET_INITIATIVE_DRAFT_SCHEMA);
  assert.equal(initDraft.mutating_action_executed, false);
  const queued = await queueEvidenceFindingAsTask(localStore, draft);
  assert.equal(queued.ok, true);
  assert.equal(queued.id, 'todo_wave3b_01');
  assert.equal(createdPayloads.length, 1);
  assert.equal(createdPayloads[0].selection_context.finding_kind, 'compliance_gap');


  const urls = [];
  const httpAd = createLocalHttpAdapter({
    fetchImpl: async (u) => {
      urls.push(String(u));
      return { ok: true, status: 200, async json() { return { ok: true }; } };
    },
  });
  await httpAd.fetchSecurityLens({ repoId: 'alpha', purl: 'tls-edge', cve: 'CVE-2026-0001' });
  await httpAd.fetchInquisitionCockpit({ repoId: 'alpha', alert: 'slo_burn' });
  await httpAd.fetchSteeringOverview({ repoId: 'alpha', env: 'prod', framework: 'SOC2' });
  await httpAd.fetchIdentityCockpit({ repoId: 'alpha', env: 'prod', principal: 'alice' });
  assert.ok(urls.some((u) => u.includes('/api/v1/lenses/security?repo=alpha&purl=tls-edge&cve=CVE-2026-0001')));
  assert.ok(urls.some((u) => u.includes('/api/v1/lenses/inquisition?repo=alpha&alert=slo_burn')));
  assert.ok(urls.some((u) => u.includes('/api/v1/steering/overview?repo=alpha&env=prod&framework=SOC2')));
  assert.ok(urls.some((u) => u.includes('/api/v1/identity/cockpit?repo=alpha&env=prod&principal=alice')));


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
