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
  ROLE_PERSPECTIVES,
  SAVED_PERSPECTIVE_PRESETS,
  INTENT_INTAKE_PROVIDERS,
  serializePerspectivePermalink,
  deserializePerspectivePermalink,
  searchWorkspaceUniverse,
  parseInquisitionQuery,
  buildPipelineIntentRecords,
} from './workspace_substrate.js';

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

function createHarnessEnv({ initialHash = '' } = {}) {
  let glContextsCreated = 0;
  const winListeners = new Map();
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
    location: { hash: initialHash },
    history: { replaceState(_s, _t, url) { win.location.hash = String(url || ''); } },
    addEventListener(type, fn) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      winListeners.get(type).add(fn);
    },
    removeEventListener(type, fn) { winListeners.get(type)?.delete(fn); },
    dispatchEvent(ev) {
      const evt = { preventDefault() {}, stopPropagation() {}, ...ev };
      for (const fn of [...(winListeners.get(evt.type) || [])]) fn(evt);
    },
    requestAnimationFrame(fn) { return setTimeout(() => fn(Date.now()), 0); },
    cancelAnimationFrame(id) { clearTimeout(id); },
    ResizeObserver: class { observe() {} disconnect() {} },
    console,
  };
  const prevRAF = globalThis.requestAnimationFrame;
  const prevCAF = globalThis.cancelAnimationFrame;
  const prevRO = globalThis.ResizeObserver;
  const prevWin = globalThis.window;
  const prevDoc = globalThis.document;
  doc.defaultView = win;
  globalThis.window = win;
  globalThis.document = doc;
  globalThis.requestAnimationFrame = win.requestAnimationFrame;
  globalThis.cancelAnimationFrame = win.cancelAnimationFrame;
  globalThis.ResizeObserver = win.ResizeObserver;

  const rootEl = doc.createElement('div');
  return {
    doc,
    win,
    rootEl,
    getGLContextsCreated: () => glContextsCreated,
    restore() {
      globalThis.window = prevWin;
      globalThis.document = prevDoc;
      globalThis.requestAnimationFrame = prevRAF;
      globalThis.cancelAnimationFrame = prevCAF;
      globalThis.ResizeObserver = prevRO;
    },
  };
}

test('Wave 3A #261: Universal Cmd+K Command Palette, Deterministic Inquisition Parser (unobserved honesty), and Secret-Free Permalinks', async () => {

  const synthGh = ['ghp', '1234567890abcdefghij1234567890'].join('_');
  const synthSk = ['sk', 'proj', 'abcdefghijklmnopqrstuvwxyz123456'].join('-');
  const built = serializePerspectivePermalink({
    role: 'security',
    scale: 'repo',
    repr: 'mesh',
    overlays: ['secrets', 'alerts', 'iac'],
    focus: 'src/gateway',
    repo: 'demo-repo',
    rev: 'HEAD',
    branch: 'main',
    tag: 'v0.5.0-ref',
    workbench: true,
    secret: 'NEVER_SERIALIZED_FIXTURE',
    token: synthGh,
  });
  assert.equal(built.ok, true);
  assert.equal(built.secret_free, true);
  assert.ok(built.canonical_hash.startsWith('#dm='));
  assert.equal(built.canonical_hash.includes('NEVER_SERIALIZED_FIXTURE'), false);
  assert.equal(built.canonical_hash.includes(synthGh.slice(0, 4)), false);

  const parsed = deserializePerspectivePermalink(built.canonical_hash);
  assert.equal(parsed.ok, true);
  assert.equal(parsed.state.role, 'security');
  assert.equal(parsed.state.repr, 'mesh');
  assert.equal(parsed.state.workbench, true);
  assert.deepEqual([...parsed.state.overlays], ['alerts', 'iac', 'secrets']);


  for (const bad of [
    '',
    `#dm=role%3Dengineer%26${['tok', 'en'].join('')}%3Dabc123456789`,
    `role=engineer&${['api', 'key'].join('_')}=${synthSk}`,
    `role=engineer&focus=${synthGh}`,
    `role=engineer&branch=${['DARKMATTER', 'SECRET', 'CANARY', '999'].join('_')}`,
    'role=engineer&evil_param=1',
    'role=engineer&focus=../etc/passwd',
    'role=engineer&focus=' + 'a'.repeat(2100),
    'role=engineer\nfocus=bad',
  ]) {
    const res = deserializePerspectivePermalink(bad);
    assert.equal(res.ok, false, `must fail closed for ${bad.slice(0, 40)}`);
  }


  const env = createHarnessEnv({ initialHash: built.canonical_hash });
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter: createPreviewAdapter(), exposeDiagnostics: false });
  try {
    await handle.booted;
    assert.equal(handle.store.activeRolePerspective, 'security', 'boot restored role from secret-free permalink');
    assert.equal(handle.store.getSDLCOverlays().secrets, true, 'boot restored secrets overlay from permalink');
    assert.equal(handle.store.getSDLCOverlays().alerts, true, 'boot restored alerts overlay from permalink');


    env.win.dispatchEvent({ type: 'keydown', key: 'k', metaKey: true });
    const backdrop = env.rootEl.querySelector('#amnion-backdrop');
    assert.ok(backdrop && !backdrop.classList.contains('hidden'), 'Cmd+K opens command palette');
    assert.ok(env.rootEl.querySelector('[data-cmdk-perspectives="true"]'), 'Saved Perspectives shelf rendered');
    assert.equal(SAVED_PERSPECTIVE_PRESETS.length, 5, 'all 5 saved perspective presets defined');


    const hits = searchWorkspaceUniverse(handle.store, 'security');
    assert.ok(hits.some((h) => h.kind === 'role_perspective'), 'search finds role perspectives');
    assert.ok(hits.some((h) => h.kind === 'saved_perspective'), 'search finds saved perspectives');


    const driftPlan = handle.runInquisition('what changed in prod since v0.5.0-ref?');
    assert.equal(driftPlan.op, 'inquisition.runtime_drift');
    assert.equal(driftPlan.grants_readiness, false);
    assert.ok(driftPlan.query_plan.includes('inquisition.runtime_drift'));

    const cvePlan = handle.runInquisition('which services use openssl 0.10?');
    assert.equal(cvePlan.op, 'inquisition.security_cbom');
    assert.equal(cvePlan.status, 'unobserved', 'missing CVE scanner reports explicit unobserved rather than hallucinating');

    const emptyPlan = handle.runInquisition('zzzz_nonexistent_symbol_9999');
    assert.equal(emptyPlan.status, 'no_match', 'unknown entity reports explicit no_match');

    const iqCard = env.rootEl.querySelector('.inquisition-plan-card');
    assert.ok(iqCard, 'Inquisition plan card rendered inside Cmd+K');
    assert.equal(iqCard.getAttribute('data-grants-readiness'), 'false');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('Wave 3A #262: All 5 Role-Adaptive Presets preserve WebGL2 context and Pipeline-Native Intent Plane enforces #13 remote-view read-only guard', async () => {
  assert.equal(ROLE_PERSPECTIVES.length, 5, 'all 5 role presets defined');
  assert.deepEqual(
    ROLE_PERSPECTIVES.map((r) => r.id),
    ['engineer', 'sre_oncall', 'security', 'release_manager', 'executive'],
  );
  assert.ok(INTENT_INTAKE_PROVIDERS.length >= 6, 'decapod.intent.intake.v1 providers defined');


  const createdTodos = [];
  const basePreview = createPreviewAdapter();
  const desktopEnv = createHarnessEnv();
  const desktopAdapter = {
    ...basePreview,
    surface: 'local_desktop',
    getCapabilities: () => ({ surface: 'local_desktop', localExecutionAvailable: true, remoteReadOnly: false }),
    getCapabilityDisclosure: () => ({ mode: 'desktop_live', read_only_remote: false }),
    fetchDiscoveryIllumination: async (opts) => ({ ...(await basePreview.fetchDiscoveryIllumination(opts)), remote_view_read_only: false }),
    createDecapodTodo: async (payload) => { createdTodos.push(payload); return { ok: true, id: 'todo_intent_42', ...payload }; },
  };
  const desktopHandle = mountWorkspace({ rootEl: desktopEnv.rootEl, adapter: desktopAdapter, exposeDiagnostics: false });
  try {
    await desktopHandle.booted;
    const glBefore = desktopEnv.getGLContextsCreated();

    await desktopHandle.applyRolePerspective('engineer');
    assert.equal(desktopHandle.store.getSDLCOverlays().ci, true);
    await desktopHandle.applyRolePerspective('sre_oncall');
    assert.equal(desktopHandle.store.getSDLCOverlays().runtime, true);
    assert.equal(desktopHandle.store.getSDLCOverlays().alerts, true);
    await desktopHandle.applyRolePerspective('security');
    assert.equal(desktopHandle.store.getSDLCOverlays().secrets, true);
    assert.equal(desktopEnv.getGLContextsCreated(), glBefore, 'switching single-repo role perspectives must NOT tear down WebGL2 context');


    desktopHandle.openIntentPlane(true);
    const drawer = desktopEnv.rootEl.querySelector('#drawer-intent-plane');
    assert.ok(drawer && !drawer.classList.contains('hidden'), 'Intent Plane drawer opens');
    assert.ok(drawer.querySelector('[data-intent-submit-form="true"]'), 'Desktop loopback exposes intent submission form');
    const subRes = await desktopHandle.store.submitIntentIntake({
      title: 'Harden checkout latency budget',
      sourceProvider: 'linear',
      externalRef: 'LIN-262',
    });
    assert.equal(subRes.ok, true);
    assert.equal(createdTodos.length, 1);
    assert.match(createdTodos[0].description, /decapod\.intent\.intake\.v1/);
    assert.match(createdTodos[0].description, /source=linear/);
    assert.match(createdTodos[0].description, /external_ref=LIN-262/);


    await desktopHandle.applyRolePerspective('release_manager');
    assert.equal(desktopHandle.store.scaleMode, 'galaxy');
    assert.equal(desktopHandle.store.activeFleetOverlay, 'iac_deploy_drift');

    await desktopHandle.applyRolePerspective('executive');
    assert.equal(desktopHandle.store.scaleMode, 'galaxy');
    assert.equal(desktopHandle.store.activeFleetOverlay, 'blind_spot_null_never_zero');
  } finally {
    desktopHandle.destroy();
    desktopEnv.restore();
  }


  const remoteEnv = createHarnessEnv();
  const remoteTodoCalls = [];
  const remoteAdapter = {
    ...basePreview,
    getCapabilityDisclosure: () => ({ mode: 'remote_view', remote_view: true, read_only_remote: true }),
    createDecapodTodo: async (p) => { remoteTodoCalls.push(p); return { ok: true }; },
  };
  const remoteHandle = mountWorkspace({ rootEl: remoteEnv.rootEl, adapter: remoteAdapter, exposeDiagnostics: false });
  try {
    await remoteHandle.booted;
    const blocked = await remoteHandle.store.submitIntentIntake({ title: 'Should fail closed', sourceProvider: 'jira' });
    assert.equal(blocked.ok, false);
    assert.equal(blocked.error, 'remote_read_only');
    assert.equal(remoteTodoCalls.length, 0, 'blocked remote intent submission must never invoke adapter');

    remoteHandle.openIntentPlane(true);
    const drawer = remoteEnv.rootEl.querySelector('#drawer-intent-plane');
    assert.equal(drawer.querySelector('[data-intent-submit-form="true"]'), null, 'remote view hides intent submission form');
    assert.ok(drawer.querySelector('[data-remote-guarded="true"]'), 'remote view displays explicit read-only guard');
  } finally {
    remoteHandle.destroy();
    remoteEnv.restore();
  }
});

test('Wave 3A #263: Agent-PR Visual Review Workbench renders blast radius, spec_material_hash, exact proof denominators, and read-only cryptographic disposition preview', async () => {
  const env = createHarnessEnv();
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter: createPreviewAdapter(), exposeDiagnostics: false });
  try {
    await handle.booted;
    const glBefore = env.getGLContextsCreated();
    await handle.openPRWorkbench(true);
    const drawer = env.rootEl.querySelector('#drawer-pr-workbench');
    assert.ok(drawer && !drawer.classList.contains('hidden'), 'PR Review Workbench opens');
    assert.ok(drawer.querySelector('[data-workbench-anchors="true"]'), 'base & candidate anchors rendered');
    assert.ok(drawer.querySelector('[data-workbench-blast-radius="true"]'), 'structural blast radius rendered');
    assert.ok(drawer.querySelector('[data-migration-class="additive_safe"]'), 'migration safety classification rendered');
    assert.match(drawer.textContent, /spec_material_hash:/, 'living spec material hash rendered');
    assert.match(drawer.textContent, /3\/4/, 'exact proof denominator rendered without synthetic %');
    assert.match(drawer.textContent, /grants_readiness=false/, 'disposition explicitly discloses grants_readiness=false');
    assert.match(drawer.textContent, /bypasses_decapod_validate=false/, 'disposition explicitly discloses bypasses_decapod_validate=false');
    assert.ok(drawer.querySelector('[data-remote-guarded="true"]'), 'remote/preview mode locks disposition to read-only preview');


    drawer.querySelector('[data-workbench-action="highlight_blast_radius"]').click();
    assert.ok(handle.store.getActiveSlice().id.startsWith('slice_pr_blast_'), 'blast radius slice activated');
    assert.equal(env.getGLContextsCreated(), glBefore, 'highlighting blast radius preserves live WebGL2 context');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('Wave 3A #253: Company Tech-Stack & Repo-Group Constellation Plane preserves atomic_global_snapshot=false, ribbons, Release-Train Matrix ceilings, and single-repo scoping honesty', async () => {
  const env = createHarnessEnv();
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter: createPreviewAdapter(), exposeDiagnostics: false });
  try {
    await handle.booted;
    await handle.enterCompanyConstellation({ openMatrix: true });
    const panel = env.rootEl.querySelector('#company-constellation-panel');
    assert.ok(panel && !panel.classList.contains('hidden'), 'Company Constellation panel visible in galaxy mode');
    assert.equal(panel.getAttribute('data-atomic-global-snapshot'), 'false');
    assert.equal(panel.getAttribute('data-grants-readiness'), 'false');
    assert.match(panel.textContent, /atomic_global_snapshot: false/);
    assert.ok(panel.querySelector('[data-release-train-matrix="true"]'), 'Release-Train Convergence Matrix rendered');
    assert.ok(panel.querySelector('[data-row-ceiling="unobserved"]'), 'unobserved repo row ceiling preserved without flattening');
    assert.ok(panel.querySelector('[data-row-ceiling="drifted_behind"]'), 'drifted_behind row ceiling preserved');
    assert.ok(panel.querySelector('[data-ribbon-state="drifted_behind"]'), 'cross-repo dependency ribbons styled by ConvergenceState');
    assert.ok(panel.querySelector('[data-agent-fleet-overlay="true"]'), 'agent fleet overlay rendered');
    assert.equal(panel.querySelectorAll('[data-fleet-overlay]').length, 5, 'all 5 fleet-scale scalar overlays rendered');


    panel.querySelector('[data-fleet-overlay="validation_readiness"]').click();
    assert.match(panel.textContent, /null \(unobserved\)/, 'unobserved repo validation overlay renders explicit null (unobserved)');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('Wave 3A local_http_adapter binds all Wave 3A endpoints and ZERO U+2014 em-dashes exist across web/', async () => {
  assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes('fetchPRWorkbench'));
  assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes('fetchFleetConstellation'));
  assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes('fetchConvergenceMatrix'));
  assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes('fetchFleetBlastRadius'));

  const seen = [];
  const adapter = createLocalHttpAdapter({
    fetchImpl: async (url) => {
      seen.push(String(url));
      return { ok: true, status: 200, async json() { return { ok: true }; } };
    },
  });
  await adapter.fetchPRWorkbench({ repoId: 'demo', base: 'main', candidate: 'HEAD', disposition: 'Approve' });
  await adapter.fetchFleetConstellation({ group: 'core-platform', repos: ['a', 'b'] });
  await adapter.fetchConvergenceMatrix({ group: 'core-platform' });
  await adapter.fetchFleetBlastRadius({ repoId: 'demo', contract: 'governance.receipt.v1' });
  await adapter.validatePerspectivePermalink({ permalink: '#dm=v%3D1%26role%3Dengineer' });

  assert.ok(seen.some((u) => u.includes('/api/v1/workbench/pr') && u.includes('repo=demo') && u.includes('disposition=Approve')));
  assert.ok(seen.some((u) => u.includes('/api/v1/constellation/fleet') && u.includes('group=core-platform')));
  assert.ok(seen.some((u) => u.includes('/api/v1/constellation/matrix') && u.includes('group=core-platform')));
  assert.ok(seen.some((u) => u.includes('/api/v1/constellation/blast-radius') && u.includes('contract=governance.receipt.v1')));
  assert.ok(seen.some((u) => u.includes('/api/v1/perspectives/validate')));

  const offenders = [];
  const walk = (dir) => {
    for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, ent.name);
      if (ent.isDirectory()) walk(full);
      else if (/\.(html|css|js|mjs|json|md|svg)$/i.test(ent.name)) {
        const src = fs.readFileSync(full, 'utf8');
        if (src.includes('\u2014')) offenders.push(path.relative(webRoot, full));
      }
    }
  };
  walk(webRoot);
  assert.deepEqual(offenders, [], `Found forbidden U+2014 em-dash in web/: ${offenders.join(', ')}`);


  assert.equal(buildPipelineIntentRecords(null).status, 'unobserved');
});
