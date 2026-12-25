import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { createLocalTeamSharing } from './renderer.js';
import { mountWorkspace } from './workspace_shell.js';
import { mountPlanarView } from './workspace_planar.js';
import { WorkspaceStore, SliceEngine, normalizeCorpus } from './workspace_substrate.js';
import { createPreviewAdapter } from './preview_adapter.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const workspaceCss = fs.readFileSync(path.join(__dirname, 'workspace.css'), 'utf8');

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
    childNodes: children,
    get firstChild() { return children[0] || null; },
    style: { cssText: '', setProperty() {}, removeProperty() {} },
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
      for (const n of nodes) {
        if (typeof n === 'string') {
          const tn = { nodeType: 3, textContent: n, children: [], parentNode: el };
          children.push(tn);
        } else if (n && typeof n === 'object') {
          el.appendChild(n);
        }
      }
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
    showModal() { el.open = true; },
    close() { el.open = false; el.dispatchEvent({ type: 'close' }); },
    click() { el.dispatchEvent({ type: 'click' }); },
    focus(opts) { el.focusOptions = opts; if (ownerDoc) ownerDoc.activeElement = el; },
    scrollIntoView(opts) { el.lastScrollIntoView = opts; },
    getBoundingClientRect() { return { left: 0, top: 0, width: 800, height: 600, right: 800, bottom: 600 }; },
    querySelectorAll(selector) {
      const out = [];
      const matchSingle = (node, part) => {
        if (!node || node.nodeType !== 1) return false;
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
      const matchCompound = (node, compound) => {
        const tokens = compound.match(/(#[^\s.\[]+|\.[^\s.\[]+|\[[^\]]+\]|^[a-zA-Z0-9_-]+)/g) || [compound];
        return tokens.every((tok) => matchSingle(node, tok));
      };
      const parts = String(selector || '').trim().split(/\s+/).filter(Boolean);
      const match = (node) => {
        if (!matchCompound(node, parts[parts.length - 1])) return false;
        let cur = node.parentNode;
        for (let i = parts.length - 2; i >= 0; i--) {
          let found = false;
          while (cur) {
            if (cur.nodeType === 1 && matchCompound(cur, parts[i])) {
              found = true;
              cur = cur.parentNode;
              break;
            }
            cur = cur.parentNode;
          }
          if (!found) return false;
        }
        return true;
      };
      const walk = (node) => {
        for (const c of (node.children || [])) {
          if (c.nodeType === 1) {
            if (match(c)) out.push(c);
            walk(c);
          }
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

function createHarnessEnv({ webgl2 = true, innerWidth = 1440, innerHeight = 900 } = {}) {
  const docListeners = new Map();
  const doc = {
    activeElement: null,
    body: null,
    addEventListener(type, fn) {
      if (!docListeners.has(type)) docListeners.set(type, new Set());
      docListeners.get(type).add(fn);
    },
    removeEventListener(type, fn) { docListeners.get(type)?.delete(fn); },
    dispatchEvent(ev) {
      const evt = { preventDefault() {}, stopPropagation() {}, ...ev };
      for (const fn of [...(docListeners.get(evt.type) || [])]) fn(evt);
      return true;
    },
    createElement(tag) {
      const node = createMockElement(tag, doc);
      if (String(tag).toLowerCase() === 'canvas') {
        node.getContext = (type) => {
          if (type === 'webgl2') return webgl2 ? createFakeWebGL2Context() : null;
          if (type === '2d') return createFake2DContext();
          return null;
        };
      }
      return node;
    },
    createElementNS(_ns, tag) { return createMockElement(tag, doc); },
    createDocumentFragment() { return createMockElement('#fragment', doc); },
    createTextNode(text) { return { nodeType: 3, textContent: String(text ?? ''), children: [] }; },
    querySelectorAll: () => [],
  };
  doc.body = createMockElement('body', doc);
  const win = {
    devicePixelRatio: 1,
    innerWidth,
    innerHeight,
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
  return { doc, win, rootEl: createMockElement('div', doc), restore };
}

test('Craftsman UX: Team Sharing modal closes on document-level Escape even when focus leaves dialog, and cleans up listener on destroy', () => {
  const env = createHarnessEnv();
  try {
    const disclosure = createLocalTeamSharing(env.doc);
    const dialog = env.doc.body.querySelector('#dm-local-team-sharing');
    const trigger = env.doc.createElement('button');
    disclosure.open(trigger, { context: 'workspace' });
    assert.equal(dialog.open, true);

    let prevented = false;
    env.doc.dispatchEvent({
      type: 'keydown',
      key: 'Escape',
      preventDefault() { prevented = true; },
      stopPropagation() {},
    });
    assert.equal(dialog.open, false, 'document-level Escape must dismiss #dm-local-team-sharing');
    assert.equal(prevented, true);
    assert.deepEqual(trigger.focusOptions, { preventScroll: true });

    disclosure.destroy();
    // Re-opening after destroy is not expected, and document Escape should no-op cleanly
    env.doc.dispatchEvent({ type: 'keydown', key: 'Escape' });
  } finally {
    env.restore();
  }
});

test('Craftsman UX: Architecture Outline suppresses false red zero-issue Audit pill on empty Estate state and CSS preserves absolute floating drawer geometry', async () => {
  const env = createHarnessEnv();
  const base = createPreviewAdapter();
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter: base, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    handle.store.setScaleMode('galaxy');
    handle.store.registry.clearPane(handle.store.activePaneId);
    const btnTree = env.rootEl.querySelector('#btn-tree');
    btnTree.click();

    const auditPill = env.rootEl.querySelector('#drawer-tree .audit-pill');
    assert.ok(auditPill.classList.contains('hidden'), 'zero-issue empty Estate outline must NOT render a red Audit issue pill');

    const affectiveBlock = workspaceCss.match(/\/\* Affective Spatial Cards & Drawers[\s\S]*?\}/);
    assert.ok(affectiveBlock, 'Affective spatial cards block exists');
    assert.equal(
      affectiveBlock[0].includes('.glass-drawer'),
      false,
      '.workspace-app .glass-drawer must NOT be forced to position: relative (breaks floating right-docked drawers)',
    );
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('Craftsman UX: Source reader highlights Markdown headings and code spans without misclassifying English prose as JS keywords (with Go positive control)', async () => {
  const env = createHarnessEnv();
  const rev = 'a'.repeat(40);
  const mdPath = '.decapod/OVERRIDE.md';
  const goPath = 'cmd/darkmatter/main.go';
  const filesByPath = {
    [mdPath]: [
      '# Darkmatter',
      '',
      'Separate claims from evidence and use synthetic fixtures for tests.',
      'Keep `default` return values clean.',
    ].join('\n'),
    [goPath]: 'package main\nfunc run() int { return 0 }\n',
  };
  const store = new WorkspaceStore({
    initialRepo: 'fixture/repo',
    adapter: {
      sourceFree: false,
      fetchComponentDetail: async ({ compId }) => ({
        repository: 'fixture/repo',
        revision: { sha: rev },
        component_id: compId,
        files: [{ file_path: mdPath }, { file_path: goPath }],
        file_edges: [],
        coverage: { total_component_files: 2, excluded_binary_files: 0, excluded_generated_files: 0, truncated_files: 0 },
      }),
      fetchFileSource: async ({ path: fp }) => ({
        repository: 'fixture/repo',
        revision: rev,
        path: fp,
        start_line: 1,
        total_lines: filesByPath[fp].split('\n').length,
        content: filesByPath[fp],
      }),
      fetchFileSymbols: async ({ path: fp }) => ({ repository: 'fixture/repo', revision: rev, path: fp, symbols: [] }),
    },
  });
  store.model = normalizeCorpus({
    repo_key: 'fixture/repo',
    repository: 'fixture/repo',
    head_sha: rev,
    mesh: { revision: { sha: rev }, components: [{ id: 'docs', files: [mdPath, goPath], file_count: 2 }] },
  });
  store.slices = [SliceEngine.createRepositorySlice(store.model)];
  store.panes = [{ paneId: 'pane_1', representation: 'source', sliceId: store.slices[0].id, epochId: null, fieldId: 'proof' }];
  store.activePaneId = 'pane_1';

  const container = env.doc.createElement('div');
  env.doc.body.appendChild(container);
  const view = mountPlanarView(container, store, 'pane_1', 'source');
  try {
    await new Promise((r) => setTimeout(r, 40));
    const mdScroll = container.querySelector('.source-code-scroll');
    assert.ok(mdScroll, 'Markdown source reader mounted');
    assert.equal(mdScroll.querySelectorAll('.tok-kw').length, 0, 'Markdown prose must produce zero false JS keyword (.tok-kw) spans');
    assert.ok(mdScroll.querySelectorAll('.tok-fn').some((s) => s.textContent.includes('# Darkmatter')), 'Markdown heading renders cleanly');
    assert.ok(mdScroll.querySelectorAll('.tok-str').some((s) => s.textContent === '`default`'), 'Markdown inline code renders cleanly');

    // Positive control: Go source file still highlights real language keywords
    view.openFileLine(goPath, 1);
    await new Promise((r) => setTimeout(r, 40));
    const goScroll = container.querySelector('.source-code-scroll');
    const goKws = goScroll.querySelectorAll('.tok-kw').map((s) => s.textContent);
    assert.ok(goKws.includes('package') && goKws.includes('func') && goKws.includes('return'), 'Go source retains keyword highlighting');
  } finally {
    view.destroy();
    env.restore();
  }
});

test('Craftsman UX: Settings aligns Voice mode with dm-choice, groups Pro CTAs cleanly, and Amnion separates Copy Permalink into section header', async () => {
  const env = createHarnessEnv();
  const base = createPreviewAdapter();
  const adapter = {
    ...base,
    surface: 'local_desktop',
    getCapabilities: () => ({
      surface: 'local_desktop',
      airGapEnforced: false,
      priorPurchaser: false,
      promotionalSuppressed: false,
    }),
    fetchHealth: async () => ({ status: 'ok', air_gap_enforced: false, remote_view_enabled: false }),
    fetchCloudStatus: async () => ({
      available: true,
      authenticated: false,
      repo_backend: 'local',
      repo_backend_is_cloud: false,
      detected_repo: '',
      enrolled_repos: [],
      detected_repo_enrolled: false,
    }),
  };
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    // Open Settings via Pro discovery pill or host menu
    const proPillBtn = env.rootEl.querySelector('#btn-pro-discovery-open');
    assert.ok(proPillBtn, 'Darkmatter Pro discovery pill present');
    proPillBtn.click();

    const wsTab = env.rootEl.querySelector('[data-settings-tab="workspace"]');
    assert.ok(wsTab, 'Workspace & Controls tab present');
    wsTab.click();
    const voiceSelect = env.rootEl.querySelector('#dm-settings-voice-mode');
    assert.ok(voiceSelect && voiceSelect.classList.contains('dm-setting-select'), 'Voice key select uses unified dm-setting-select class');
    assert.ok(voiceSelect.parentNode.classList.contains('dm-choice'), 'Voice key row uses unified dm-choice horizontal alignment');

    // Open Settings -> Darkmatter Pro & Billing
    const proTab = env.rootEl.querySelector('[data-settings-tab="billing"]');
    proTab.click();
    const checkoutBtn = env.rootEl.querySelector('[data-pro-action="checkout"]');
    assert.ok(checkoutBtn && checkoutBtn.parentNode.classList.contains('dm-pro-btn-row'), 'Darkmatter Pro CTAs sit in twin-button .dm-pro-btn-row');

    // Open Amnion and verify Copy Permalink is cleanly separated into .amnion-persp-head
    env.rootEl.querySelector('#btn-amnion').click();
    const perspHead = env.rootEl.querySelector('.amnion-persp-head');
    assert.ok(perspHead, 'Saved Perspectives header wrapper rendered');
    const copyLink = perspHead.querySelector('[data-cmdk-action="copy_permalink"]');
    assert.ok(copyLink, 'Copy Permalink sits in .amnion-persp-head instead of mixing into Role Preset chips');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('Craftsman UX: WebGL2 fallback renders clickable 2D Estate workspace cards instead of a blank screen on Galaxy scale', async () => {
  const env = createHarnessEnv({ webgl2: false });
  const base = createPreviewAdapter();
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter: base, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    handle.store.setScaleMode('galaxy');
    await new Promise((r) => setTimeout(r, 20));
    const estateFallback = env.rootEl.querySelector('[data-fallback-estate="true"]');
    assert.ok(estateFallback && !estateFallback.classList.contains('hidden'), '2D Estate fallback view renders visibly on Galaxy scale without WebGL2');
    const cards = estateFallback.querySelectorAll('.dm-fallback-repo-card');
    assert.ok(cards.length >= 1, 'at least one clickable 2D workspace card is rendered');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('Craftsman UX CSS contracts: unclipped top-right tooltips, non-overlapping mobile top bar, >=44px touch targets, and Amnion mobile close clamp', () => {
  assert.match(workspaceCss, /\.pill-top-right\s+\.util-btn\.util-icon-btn\s*\{[\s\S]*overflow:\s*visible;/, 'top-right icon buttons do not clip hover tooltips');
  assert.match(workspaceCss, /\.workspace-app\[data-active-repr="source"\]\s+\.local-team-sharing-banner[\s\S]*bottom:\s*70px;/, 'local sharing banner docks clear of Source toolbar');
  assert.match(workspaceCss, /@media\s*\(max-width:\s*680px\)[\s\S]*\.pill-top-left\s*\{[\s\S]*max-width:\s*calc\(100%\s*-\s*172px\);/, 'mobile top-left pill reserves full width for top-right controls with zero overlap');
  assert.match(workspaceCss, /\.dm-thread-badge\s*\{[\s\S]*display:\s*inline-block;/, 'Thread 0 badge uses inline-block so text-overflow: ellipsis renders cleanly');
  assert.match(workspaceCss, /\.dm-settings-kb-desc\s*\{[\s\S]*text-align:\s*left;/, 'Settings keyboard shortcut descriptions are left-aligned');
  assert.match(workspaceCss, /\.amnion-head-actions\s+\.pop-close\s*\{[\s\S]*flex-shrink:\s*0;/, 'Amnion header close buttons never shrink or clip off-screen');
});
