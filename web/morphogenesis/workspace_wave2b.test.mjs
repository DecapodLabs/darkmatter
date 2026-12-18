import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { mountWorkspace } from './workspace_shell.js';
import { createPreviewAdapter } from './preview_adapter.js';
import { createLocalHttpAdapter } from './local_http_adapter.js';
import { WorkspaceStore, SDLC_OVERLAY_DEFS, normalizeCorpus } from './workspace_substrate.js';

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
    addEventListener() {},
    removeEventListener() {},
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
  const restore = () => {
    globalThis.window = prevWin;
    globalThis.document = prevDoc;
    globalThis.requestAnimationFrame = prevRAF;
    globalThis.cancelAnimationFrame = prevCAF;
    globalThis.ResizeObserver = prevRO;
  };
  return { doc, win, rootEl: createMockElement('div', doc), getGLContextsCreated: () => glContextsCreated, restore };
}

test('Wave 2B #248: v5 Governance Chasm Inspector surfaces plans, claims, proofs, trajectories, decisions, leases, stale specs & uncommitted worktrees truthfully', async () => {
  const env = createHarnessEnv();
  const adapter = createPreviewAdapter();
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    const model = handle.store.model;
    assert.ok(model?.governanceTruth?.available, 'governance truth normalized');
    assert.ok(model.governanceTruth.plans.length >= 1, 'active plan populated');
    assert.ok(model.governanceTruth.claims.length >= 1, 'falsifiable claims populated');
    assert.ok(model.governanceTruth.trajectories.length >= 1, 'trajectories populated');
    assert.ok(model.governanceTruth.decisions.length >= 1, 'decisions populated');
    assert.ok(model.governanceTruth.leases.length >= 2, 'active and expired leases populated');
    assert.ok(model.governanceTruth.livingSpecs.some((s) => s.stale), 'stale living spec flagged');
    assert.ok(model.governanceTruth.uncommittedWorktrees.length >= 1, 'uncommitted worktree separated from HEAD');
    assert.equal(model.governanceTruth.uncommittedWorktrees[0].epistemic_label, 'working_tree_uncommitted');


    handle.openGovernanceSummary();
    const insp = env.rootEl.querySelector('#inspector-panel');
    assert.ok(insp && !insp.classList.contains('hidden'), 'inspector opens for governance summary');
    assert.ok(insp.querySelector('[data-governance-chasm="true"]'), 'governance chasm section rendered');
    assert.ok(insp.querySelector('[data-proof-denominator]'), 'candidate-bound proof denominator rendered');
    assert.ok(insp.querySelector('[data-gov-plan]'), 'plan card rendered');
    assert.ok(insp.querySelector('[data-gov-claim]'), 'claim card rendered');
    assert.ok(insp.querySelector('[data-gov-trajectory]'), 'trajectory card rendered');
    assert.ok(insp.querySelector('[data-gov-decision]'), 'decision card rendered');
    assert.ok(insp.querySelector('[data-gov-lease]'), 'lease card rendered');
    assert.ok(insp.querySelector('[data-epistemic-label="working_tree_uncommitted"]'), 'working_tree_uncommitted rendered');
    assert.match(insp.textContent, /Falsifier:/, 'claim falsifier displayed');
    assert.match(insp.textContent, /inspected .* modified/, 'trajectory inspected vs modified displayed');
    assert.match(insp.textContent, /stale spec/, 'stale living spec surfaced');


    const staleModel = normalizeCorpus({
      repo_key: 'stale-check',
      head_sha: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
      mesh: { components: [{ id: 'core', files: ['core/a.go'] }], edges: [] },
      governance_scene: {
        source: { coverage: 'observed', mode: 'local_sqlite', observed_head_sha: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' },
        entities: [{
          key: { kind: 'governance_artifact', id: 'governance.json' },
          epistemic_state: 'verified',
          candidate_binding: { candidate_sha: 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', receipt_id: 'rec_old' },
          fields: { validation_status: 'passed' },
        }],
      },
    });
    assert.equal(staleModel.governanceTruth.proofSummary.posture, 'stale_behind_head', 'mismatched candidate SHA MUST downgrade to stale_behind_head');
    assert.equal(staleModel.governanceTruth.isExactHead, false, 'stale receipt never marked exact head');

    const unobsModel = normalizeCorpus({
      repo_key: 'unobs-check',
      head_sha: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
      mesh: { components: [{ id: 'core', files: ['core/a.go'] }], edges: [] },
    });
    assert.equal(unobsModel.governanceTruth.proofSummary.posture, 'unobserved', 'absent governance scene remains unobserved');
    assert.equal(unobsModel.governanceTruth.proofSummary.applicable_total, null, 'unobserved denominator stays null, never synthetic 0/0 or 100%');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('Wave 2B #252: SDLC Overlays toggle with ZERO WebGL2 teardown, Spacetime drift rings keep sha_unavailable off-axis, Custody arc pins missing links, and IaC jumps to Source', async () => {
  const env = createHarnessEnv();
  const adapter = createPreviewAdapter();
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    assert.equal(env.getGLContextsCreated(), 1, 'initial single WebGL2 context');


    const lensBar = env.rootEl.querySelector('.mesh-lens-bar');
    assert.ok(lensBar && !lensBar.hidden, 'mesh lens bar visible');
    for (const def of SDLC_OVERLAY_DEFS) {
      const chip = lensBar.querySelector(`[data-sdlc-overlay="${def.id}"]`);
      assert.ok(chip, `SDLC overlay chip ${def.id} present`);
      assert.equal(chip.getAttribute('aria-pressed'), 'false', `${def.id} defaults quiet/off`);
      chip.click();
      assert.equal(handle.getSDLCOverlays()[def.id], true, `${def.id} toggled on`);
    }
    assert.equal(env.getGLContextsCreated(), 1, 'toggling all 5 SDLC overlays causes ZERO WebGL2 teardown');


    const rings = handle.store.model.sdlc.driftRings;
    assert.ok(rings.length >= 2, 'reference drift rings present');
    const shaUnavail = rings.find((r) => r.alignment === 'sha_unavailable');
    assert.ok(shaUnavail, 'sha_unavailable drift ring modeled');
    assert.equal(shaUnavail.epoch_index, -1, 'sha_unavailable MUST stay off-axis (epoch_index === -1, zero fake alignment)');
    assert.equal(shaUnavail.grants_readiness, false, 'drift rings never grant readiness');


    handle.store.setPaneRepresentation('pane_1', 'governance');
    const govBar = env.rootEl.querySelector('.mesh-lens-bar');
    assert.equal(govBar.dataset.lens, 'governance');
    assert.match(govBar.textContent, /Proof /, 'Custody lens bar displays proof denominator');
    assert.match(govBar.textContent, /observe_only/, 'Custody lens bar displays delivery policy mode');

    const arc = handle.store.model.sdlc.delivery.custody_arc;
    assert.equal(arc.length, 7, 'Custody Delivery Arc has all 7 stages');
    assert.deepEqual(arc.map((s) => s.stage), ['intent', 'todo', 'commit', 'checkpoint', 'validation', 'artifact', 'target_env']);


    handle.store.selectRecord({
      primitive_id: 'pane_1::sdlc_iac::tf-core',
      primitive_kind: 'sdlc_iac',
      pane_id: 'pane_1',
      title: 'aws_ecs_service.core',
      subtitle: 'infra/main.tf:14',
      epistemic_class: 'external_observation',
      revision_clock: { source_rev: handle.store.model.headSha, source_clock: '' },
      summary_facts: ['IaC resource provisioning core'],
      subject_refs: [],
      metadata: { filePath: 'infra/main.tf', line: 14, iacKind: 'terraform' },
    });
    const insp = env.rootEl.querySelector('#inspector-panel');
    assert.ok(insp.querySelector('[data-grants-readiness="false"]'), 'SDLC inspector discloses non-authority');
    const jumpBtn = insp.querySelector('[data-iac-jump="infra/main.tf:14"]');
    assert.ok(jumpBtn, 'clickable IaC path:line jump button rendered');
    jumpBtn.click();
    assert.equal(handle.store.getActivePane().representation, 'source', 'IaC jump transitions active pane to source view');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('Wave 2B #252 & #13: Extensions Drawer renders 19 connectors, 5-state VaultBridge, 8 BYO adapters with zero secrets, and enforces Remote-View read-only guards', async () => {
  const basePreview = createPreviewAdapter();
  const refreshCalls = [];
  const nineteenConnectors = Array.from({ length: 19 }, (_, idx) => ({
    id: `conn_${idx + 1}`,
    display_name: `Connector ${idx + 1}`,
    category: ['cloud_infra', 'ci_cd', 'observability', 'code_work', 'data_security'][idx % 5],
    credential_slots: [`SLOT_KEY_${idx + 1}`],
    enabled: idx < 2,
    configured: idx < 2,
    health: idx === 0 ? 'active_fresh' : 'unconfigured',
    auth_status: idx === 0 ? 'authenticated' : 'unconfigured',

    secret_value: 'SHOULD_NEVER_ENTER_STORE_OR_DOM_9991',
  }));
  const eightAdapters = ['argocd', 'flux', 'terraform', 'opentofu', 'helm', 'github_actions', 'buildkite', 'webhook'].map((id) => ({
    id,
    display_name: id.toUpperCase(),
    category: 'delivery',
    status: 'observe_only',
  }));
  const fiveStateProviders = [
    { provider: 'aws', display_name: 'AWS SSO', auth_status: 'authenticated', principal: 'dev@org', token: 'NEVER_LEAK_SSO_TOK_77' },
    { provider: 'gcp', display_name: 'GCP ADC', auth_status: 'expired' },
    { provider: 'azure', display_name: 'Azure CLI', auth_status: 'unconfigured' },
    { provider: 'k8s', display_name: 'Kubeconfig', auth_status: 'denied' },
    { provider: 'vault', display_name: 'Vault', auth_status: 'unavailable' },
  ];


  const desktopEnv = createHarnessEnv();
  const desktopAdapter = {
    ...basePreview,
    surface: 'local_desktop',
    getCapabilities: () => ({ surface: 'local_desktop', localExecutionAvailable: true, remoteReadOnly: false }),
    getCapabilityDisclosure: () => ({ mode: 'desktop_live', read_only_remote: false, live_governance: true }),
    fetchSDLCConnectors: async () => ({ connectors: nineteenConnectors }),
    fetchSecretsStatus: async () => ({ enabled: true, providers: fiveStateProviders }),
    fetchDeliveryAdapters: async () => ({ adapters: eightAdapters }),
    fetchDiscoveryIllumination: async (opts) => ({ ...(await basePreview.fetchDiscoveryIllumination(opts)), remote_view_read_only: false }),
    refreshSDLCExtension: async ({ extension }) => { refreshCalls.push(extension); return { ok: true }; },
  };
  const desktopHandle = mountWorkspace({ rootEl: desktopEnv.rootEl, adapter: desktopAdapter, doc: desktopEnv.doc, win: desktopEnv.win, exposeDiagnostics: false });
  try {
    await desktopHandle.booted;
    assert.equal(desktopHandle.store.scaleMode, 'galaxy');
    desktopHandle.openExtensionsDrawer(true);
    const emptyDrawer = desktopEnv.rootEl.querySelector('#drawer-extensions');
    assert.match(emptyDrawer.textContent, /Load a repository/);
    assert.equal(emptyDrawer.querySelectorAll('[data-connector-id]').length, 0);
    desktopHandle.openExtensionsDrawer(false);
    await desktopHandle.store.loadRepo(desktopHandle.store.estate[0].repo_key);
    assert.equal(desktopHandle.store.scaleMode, 'repo');
    desktopHandle.openExtensionsDrawer(true);
    const drawer = desktopEnv.rootEl.querySelector('#drawer-extensions');
    assert.ok(drawer && !drawer.classList.contains('hidden'), 'Extensions drawer opens');
    assert.equal(drawer.querySelectorAll('[data-connector-id]').length, 19, 'all 19 connectors rendered');
    assert.equal(drawer.querySelectorAll('[data-sso-provider]').length, 5, 'all 5 VaultBridge SSO states rendered');
    assert.equal(drawer.querySelectorAll('[data-delivery-adapter]').length, 8, 'all 8 BYO delivery adapters rendered');
    assert.equal(drawer.textContent.includes('SHOULD_NEVER_ENTER_STORE_OR_DOM_9991'), false, 'zero connector secret values in DOM');
    assert.equal(drawer.textContent.includes('NEVER_LEAK_SSO_TOK_77'), false, 'zero SSO token values in DOM');
    assert.equal(JSON.stringify(desktopHandle.store.model.sdlc).includes('SHOULD_NEVER_ENTER_STORE_OR_DOM_9991'), false, 'zero connector secrets in store state');
    assert.equal(JSON.stringify(desktopHandle.store.model.sdlc).includes('NEVER_LEAK_SSO_TOK_77'), false, 'zero SSO tokens in store state');
    assert.match(drawer.textContent, /SLOT_KEY_1/, 'slot names remain visible');
    const refBtn = drawer.querySelector('[data-ext-action="refresh"]');
    assert.ok(refBtn, 'Desktop mode displays Refresh button');
    refBtn.click();
    await new Promise((r) => setTimeout(r, 10));
    assert.equal(refreshCalls.length, 1, 'Desktop Refresh invokes adapter.refreshSDLCExtension');
  } finally {
    desktopHandle.destroy();
    desktopEnv.restore();
  }


  const remoteEnv = createHarnessEnv();
  const remoteRefreshCalls = [];
  const remoteAdapter = {
    ...basePreview,
    getCapabilityDisclosure: () => ({ mode: 'remote_view', remote_view: true, read_only_remote: true }),
    fetchSDLCConnectors: async () => ({ connectors: nineteenConnectors }),
    fetchSecretsStatus: async () => ({ enabled: false, unavailable_in_remote_view: true, providers: [] }),
    fetchDeliveryAdapters: async () => ({ adapters: eightAdapters }),
    refreshSDLCExtension: async (_repo, extId) => { remoteRefreshCalls.push(extId); return { ok: true }; },
  };
  const remoteHandle = mountWorkspace({ rootEl: remoteEnv.rootEl, adapter: remoteAdapter, doc: remoteEnv.doc, win: remoteEnv.win, exposeDiagnostics: false });
  try {
    await remoteHandle.booted;
    assert.equal(remoteHandle.store.isRemoteReadOnly(), true, 'remote read-only detected');
    assert.equal(remoteHandle.store.canMutateSDLC(), false, 'SDLC mutations blocked in remote view');
    const blockedRes = await remoteHandle.store.refreshSDLCExtension('builtin.local_iac');
    assert.equal(blockedRes.ok, false, 'store.refreshSDLCExtension fails closed in remote view');
    assert.equal(remoteRefreshCalls.length, 0, 'blocked remote refresh never invokes adapter');

    remoteHandle.openExtensionsDrawer(true);
    const drawer = remoteEnv.rootEl.querySelector('#drawer-extensions');
    assert.ok(drawer.querySelector('[data-remote-read-only="true"]'), 'Remote Read-Only badge displayed');
    assert.ok(drawer.querySelector('[data-remote-guarded="true"]'), 'Remote read-only guard notice displayed');
    assert.equal(drawer.querySelector('[data-ext-action="refresh"]'), null, 'loopback-only Refresh hidden in remote view');
    assert.match(drawer.textContent, /loopback-only and unavailable in remote read-only view/i, 'VaultBridge remote unavailability disclosed');
    assert.equal(drawer.querySelectorAll('[data-connector-id]').length, 19, 'full read-only connector telemetry still visible');
  } finally {
    remoteHandle.destroy();
    remoteEnv.restore();
  }
});

test('Wave 2B #260: Day-0 Auto-Illumination Panel illuminates stack, shows uninitialized CLI handoff, avoids fake green, and dismisses/reopens cleanly', async () => {
  const env = createHarnessEnv();
  const basePreview = createPreviewAdapter();
  const adapter = {
    ...basePreview,
    fetchDiscoveryIllumination: async () => ({
      schema_version: 'darkmatter.discovery_illumination.v1',
      read_only: true,
      grants_readiness: false,
      zero_egress: true,
      zero_yaml_required: true,
      remote_view_read_only: false,
      compute_ms: 14.2,
      repository: 'demo-service',
      anchor: { repo_id: 'demo-service', commit_sha: '1234567890abcdef1234567890abcdef12345678' },
      total_committed_files: 42,
      languages: [{ language: 'Go', file_count: 28, bytes: 80000 }],
      iac_stacks: [{ kind: 'terraform', label: 'Terraform', category: 'iac', count: 3, sample_paths: ['infra/main.tf'] }],
      ci_pipelines: { workflow_count: 2, workflows: ['.github/workflows/ci.yml'], status: 'observed' },
      migration_count: 4,
      cbom_posture: { status: 'observed', algorithms: ['SHA-256', 'MD5'], weak_findings: 1, quantum_safe_count: 1, total_signals: 2 },
      secret_key_references: ['DATABASE_URL', 'GITHUB_TOKEN'],
      decapod_governance: {
        initialized: false,
        readiness_status: 'uninitialized',
        cli_handoff: 'decapod_init_placeholder_from_server',
        explanation: 'Repository has no governance metadata yet. Structural illumination is read-only.',
      },
      recommended_connectors: [
        { connector_id: 'aws', display_name: 'AWS Read-Only', category: 'cloud_infra', detected_evidence: ['infra/main.tf'], health: 'unconfigured', configured: false, enabled: false, grants_readiness: false, zero_secret_values: true },
      ],
      delivery_policy: { effective_mode: 'observe_only', mutations_allowed: false, hooks_allowed: false, adapter_count: 8 },
    }),
  };
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    const panel = env.rootEl.querySelector('#day0-illumination-panel');
    assert.ok(panel && !panel.classList.contains('hidden'), 'Day-0 illumination panel visible on Day-0 load');
    assert.equal(panel.getAttribute('data-zero-yaml'), 'true');
    assert.equal(panel.getAttribute('data-grants-readiness'), 'false');
    assert.match(panel.textContent, /Go 28/, 'language fingerprint rendered');
    assert.match(panel.textContent, /Terraform \(3\)/, 'IaC stack rendered');
    assert.match(panel.textContent, /Migrations: 4/, 'migration count rendered');
    assert.match(panel.textContent, /Key slots: 2 \(names only\)/, 'secret slot count rendered without values');
    assert.match(panel.textContent, /Uninitialized/, 'uninitialized governance posture rendered');
    assert.match(panel.textContent, /decapod_init_placeholder_from_server/, 'server-supplied CLI handoff rendered');
    assert.match(panel.textContent, /unconfigured/, 'recommended connector stays honestly unconfigured');


    panel.querySelector('[data-illumination-action="dismiss"]').click();
    assert.ok(panel.classList.contains('hidden'), 'panel dismissed cleanly');
    const reopen = env.rootEl.querySelector('[data-workspace-action="open_illumination"]');
    assert.ok(reopen, 'Illuminate reopen button appears after dismiss');
    reopen.click();
    assert.ok(!panel.classList.contains('hidden'), 'panel reopens on click');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('Wave 2B local_http_adapter binds all Wave 1 + Wave 2A + Wave 2B endpoints and degrades 403 secrets status cleanly', async () => {
  const seen = [];
  const fetchImpl = async (url, opts = {}) => {
    seen.push({ url: String(url), method: opts.method || 'GET' });
    if (String(url).includes('/api/v1/secrets/status')) {
      return { ok: false, status: 403, async json() { return { error: 'remote_view_forbidden' }; } };
    }
    return { ok: true, status: 200, async json() { return { ok: true, url: String(url) }; } };
  };
  const adapter = createLocalHttpAdapter({ baseUrl: '', fetchImpl });
  await adapter.fetchGovernanceTrajectory({ repoId: 'alpha', subject: 'governance.json' });
  await adapter.fetchSDLCStatus({ repoId: 'alpha' });
  await adapter.fetchSDLCObservation({ repoId: 'alpha' });
  await adapter.fetchSDLCComponentDetail({ repoId: 'alpha', compId: 'internal/server' });
  await adapter.fetchInfraSummary({ repoId: 'alpha' });
  await adapter.fetchInfraCBOM({ repoId: 'alpha' });
  const sec = await adapter.fetchSecretsStatus({ repoId: 'alpha' });
  await adapter.fetchSDLCConnectors({ repoId: 'alpha' });
  await adapter.fetchDeliveryPolicy({ repoId: 'alpha' });
  await adapter.fetchDeliveryAdapters();
  await adapter.fetchDeliveryReceipts({ repoId: 'alpha' });
  await adapter.fetchDiscoveryIllumination({ repoId: 'alpha' });

  assert.equal(sec.unavailable_in_remote_view, true, '403 secrets status translates to unavailable_in_remote_view');
  assert.ok(seen.some((s) => s.url.includes('/api/governance/v1/trajectory') && s.url.includes('subject=governance.json')), 'trajectory sends subject query param');
  assert.ok(seen.some((s) => s.url.includes('/api/v1/discovery/illuminate?repo=alpha')), 'discovery illuminate endpoint wired');
  assert.ok(seen.some((s) => s.url.includes('/api/sdlc/v1/connectors?repo=alpha')), 'connectors endpoint wired');
  assert.ok(seen.some((s) => s.url.includes('/api/delivery/v1/policy?repo=alpha')), 'delivery policy endpoint wired');
  assert.ok(seen.some((s) => s.url.includes('/api/delivery/v1/adapters')), 'delivery adapters endpoint wired');
  assert.ok(seen.some((s) => s.url.includes('/api/delivery/v1/receipts?repo=alpha')), 'delivery receipts endpoint wired');
});

test('Wave 2B hygiene: ZERO U+2014 em-dashes anywhere across the entire web/ tree', () => {
  const offenders = [];
  const walk = (dir) => {
    for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, ent.name);
      if (ent.isDirectory()) {
        walk(full);
      } else if (/\.(html|css|js|mjs|json|md|svg)$/i.test(ent.name)) {
        const src = fs.readFileSync(full, 'utf8');
        if (src.includes('\u2014')) {
          offenders.push(path.relative(webRoot, full));
        }
      }
    }
  };
  walk(webRoot);
  assert.deepEqual(offenders, [], `Found forbidden U+2014 em-dash in web/ files: ${offenders.join(', ')}`);
});
