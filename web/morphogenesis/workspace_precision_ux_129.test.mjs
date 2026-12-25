import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { mountWorkspace } from './workspace_shell.js';
import { createPreviewAdapter } from './preview_adapter.js';
import { ROLE_PERSPECTIVES } from './workspace_substrate.js';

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

function createHarnessEnv(innerWidth = 1280, innerHeight = 800) {
  const doc = {
    activeElement: null,
    createElement(tag) {
      const node = createMockElement(tag, doc);
      if (String(tag).toLowerCase() === 'canvas') {
        node.getContext = (type) => {
          if (type === 'webgl2') return createFakeWebGL2Context();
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

test('#129 Precision UX: native desktop host marks data-native-desktop and CSS clears macOS traffic lights without a blocking loading veil', async () => {
  const env = createHarnessEnv();
  env.win.darkmatterDesktopBuild = '5210';
  const adapter = createPreviewAdapter();
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    const app = env.rootEl.querySelector('#workspace-app');
    assert.equal(app.dataset.nativeDesktop, 'true', 'native macOS desktop host sets data-native-desktop="true"');
    assert.match(workspaceCss, /\.workspace-app\[data-native-desktop="true"\]\s+\.pill-top-left\s*\{[\s\S]*left:\s*82px;/, 'CSS insets top-left pill past macOS traffic lights');
    assert.match(workspaceCss, /#loading-veil\.loading-veil\s*\{[\s\S]*pointer-events:\s*none;/, 'ordinary repo loading pill is non-blocking with zero full-screen blur curtain');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('#129 Precision UX: Day-0 Illumination auto-hides in Source reader and formats clean repository names instead of raw 64-char checkout hashes', async () => {
  const env = createHarnessEnv(1440, 900);
  const base = createPreviewAdapter();
  const checkoutHash = 'checkout-b0b2d6c46c0dec8154b0066c48f69e3cc960b028491cc514ed430b930ad4c9f0';
  const adapter = {
    ...base,
    fetchDiscoveryIllumination: async () => ({
      schema_version: 'darkmatter.discovery.v1',
      zero_yaml: true,
      grants_readiness: false,
      repository: checkoutHash,
      anchor: { commit_sha: '5a69ca24deadbeef', branch: 'main' },
      total_committed_files: 140,
      compute_ms: 42,
      languages: [{ language: 'Rust', file_count: 69 }],
      iac_stacks: [{ kind: 'github_actions', label: 'GitHub Actions', count: 4 }],
      ci_pipelines: { workflow_count: 4, status: 'observed' },
      cbom_posture: { status: 'observed', weak_findings: 0 },
      decapod_governance: { initialized: true, spec_count: 8, explanation: 'Active' },
      recommended_connectors: [],
      delivery_policy: { effective_mode: 'observe_only', mutations_allowed: false, hooks_allowed: false },
    }),
  };
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    const panel = env.rootEl.querySelector('#day0-illumination-panel');
    assert.ok(panel && !panel.classList.contains('hidden'), 'visible on initial desktop Mesh load');
    assert.doesNotMatch(panel.textContent, new RegExp(checkoutHash), 'raw 64-char checkout hash is replaced by clean display name');

    handle.store.setPaneRepresentation(handle.store.activePaneId, 'source');
    assert.ok(panel.classList.contains('hidden'), 'Day-0 Illumination auto-hides in Source code view so it never obscures files or code');

    handle.store.setPaneRepresentation(handle.store.activePaneId, 'mesh');
    assert.ok(!panel.classList.contains('hidden'), 'Day-0 Illumination returns cleanly on Mesh');
  } finally {
    handle.destroy();
    env.restore();
  }
});

test('#129 Precision UX: Amnion 2-row composer, calm Thread 0 badge, executive role labels, and overlay z-index/dock separation', async () => {
  const env = createHarnessEnv();
  const adapter = createPreviewAdapter();
  const handle = mountWorkspace({ rootEl: env.rootEl, adapter, doc: env.doc, win: env.win, exposeDiagnostics: false });
  try {
    await handle.booted;
    assert.deepEqual(
      ROLE_PERSPECTIVES.map((r) => r.shortLabel),
      ['Eng', 'SRE', 'CISO', 'Prod', 'CTO'],
      'compact role labels cover Engineer, SRE, CISO, Product, and CTO for mobile and desktop',
    );

    const btnAmnion = env.rootEl.querySelector('#btn-amnion');
    btnAmnion.click();
    const app = env.rootEl.querySelector('#workspace-app');
    assert.ok(app.classList.contains('has-blocking-overlay'), 'opening Amnion marks has-blocking-overlay so canvas camera dock fades out');
    const threadPill = env.rootEl.querySelector('#dm-amnion-thread-pill');
    assert.ok(threadPill && threadPill.classList.contains('is-default'), 'Thread 0 uses calm restrained default styling');
    const field = env.rootEl.querySelector('.amnion-composer-field');
    assert.ok(field && field.querySelector('.amnion-input'), 'Amnion prompt input occupies its own full-width field row');
    const bar = env.rootEl.querySelector('.amnion-composer-bar');
    assert.ok(bar && bar.querySelector('.dm-voice'), 'voice controls sit cleanly inside unified composer toolbar');
    assert.match(workspaceCss, /\.company-constellation-panel\s*\{[\s\S]*z-index:\s*48;/, 'Company Constellation sheet renders above canvas camera dock (z-index 43)');
    assert.match(workspaceCss, /@media\s*\(max-width:\s*1040px\)[\s\S]*\.view-guide-dock\s*\{[\s\S]*bottom:\s*116px;/, 'tablet breakpoint separates camera dock from bottom bar');
    assert.match(workspaceCss, /@media\s*\(max-width:\s*680px\)[\s\S]*#btn-role-perspective\s*\{[\s\S]*display:\s*inline-flex;/, 'mobile preserves 1-tap Role Perspective switching');
    assert.match(workspaceCss, /\.rt-matrix-table\s*\{[\s\S]*min-width:\s*560px;/, 'Release-Train matrix table preserves readable column widths inside horizontal scroll container on mobile');
    assert.doesNotMatch(threadPill.textContent, /repo:repository/i, 'Thread 0 never displays placeholder repo:repository text');
  } finally {
    handle.destroy();
    env.restore();
  }
});
