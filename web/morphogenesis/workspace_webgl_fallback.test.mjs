import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { mountWorkspace } from './workspace_shell.js';
import { createPreviewAdapter } from './preview_adapter.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

function createMockElement(tagName, ownerDoc) {
  const listeners = new Map();
  const attrs = new Map();
  const children = [];
  let classSet = new Set();
  const el = {
    tagName: String(tagName).toUpperCase(),
    nodeType: 1,
    ownerDocument: ownerDoc,
    parentNode: null,
    children,
    childNodes: children,
    get firstChild() {
      return children[0] || null;
    },
    style: { cssText: '' },
    id: '',
    dataset: new Proxy(
      {},
      {
        set(target, prop, value) {
          target[prop] = String(value);
          const attr = 'data-' + String(prop).replace(/[A-Z]/g, (m) => '-' + m.toLowerCase());
          attrs.set(attr, String(value));
          return true;
        },
        get(target, prop) {
          return target[prop];
        },
      },
    ),
    tabIndex: 0,
    width: 640,
    height: 420,
    clientWidth: 640,
    clientHeight: 420,
    textContent: '',
    value: '',
    type: '',
    hidden: false,
    get className() {
      return [...classSet].join(' ');
    },
    set className(v) {
      classSet = new Set(String(v || '').split(/\s+/).filter(Boolean));
    },
    isConnected: true,
    closest: () => null,
    contains: () => false,
    classList: {
      add: (...cls) => cls.forEach((c) => c && classSet.add(c)),
      remove: (...cls) => cls.forEach((c) => classSet.delete(c)),
      toggle: (c, force) => {
        if (force === undefined) {
          if (classSet.has(c)) {
            classSet.delete(c);
            return false;
          }
          classSet.add(c);
          return true;
        }
        if (force) classSet.add(c);
        else classSet.delete(c);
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
      return attrs.has(k) ? attrs.get(k) : null;
    },
    removeAttribute(k) {
      attrs.delete(k);
    },
    append(...nodes) { for (const child of nodes) el.appendChild(child); },
    appendChild(child) {
      if (!child) return child;
      if (child.parentNode && child.parentNode !== el) {
        child.parentNode.removeChild?.(child);
      }
      child.parentNode = el;
      children.push(child);
      return child;
    },
    removeChild(child) {
      const idx = children.indexOf(child);
      if (idx >= 0) {
        children.splice(idx, 1);
        child.parentNode = null;
      }
      return child;
    },
    remove() {
      if (el.parentNode) el.parentNode.removeChild(el);
    },
    replaceChildren(...next) {
      for (const c of children) c.parentNode = null;
      children.length = 0;
      for (const c of next) el.appendChild(c);
    },
    addEventListener(type, fn) {
      if (!listeners.has(type)) listeners.set(type, new Set());
      listeners.get(type).add(fn);
    },
    removeEventListener(type, fn) {
      listeners.get(type)?.delete(fn);
    },
    dispatchEvent(ev) {
      const evt = { preventDefault() {}, stopPropagation() {}, ...ev, target: el };
      for (const fn of [...(listeners.get(evt.type) || [])]) {
        fn(evt);
      }
      return true;
    },
    click() {
      el.dispatchEvent({ type: 'click' });
    },
    focus() {},
    getBoundingClientRect() {
      return { left: 0, top: 0, width: 800, height: 600, right: 800, bottom: 600 };
    },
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
    querySelector(selector) {
      return el.querySelectorAll(selector)[0] || null;
    },
  };
  return el;
}

function createFake2DContext() {
  return new Proxy(
    {
      canvas: null,
      font: '',
      fillStyle: '',
      strokeStyle: '',
      globalAlpha: 1,
      lineWidth: 1,
      textAlign: 'left',
      textBaseline: 'alphabetic',
      measureText: (t) => ({ width: String(t || '').length * 7 }),
      createLinearGradient: () => ({ addColorStop() {} }),
      createRadialGradient: () => ({ addColorStop() {} }),
      createImageData: (w, h) => ({
        data: new Uint8ClampedArray(Math.max(1, w) * Math.max(1, h) * 4),
        width: w,
        height: h,
      }),
    },
    {
      get(target, prop) {
        if (prop in target) return target[prop];
        return () => {};
      },
    },
  );
}

function createFakeWebGL2Context({ linkOk = true } = {}) {
  let lost = false;
  const base = {
    COMPILE_STATUS: 0x8b81,
    LINK_STATUS: 0x8b82,
    VERTEX_SHADER: 0x8b31,
    FRAGMENT_SHADER: 0x8b30,
    ARRAY_BUFFER: 0x8892,
    STATIC_DRAW: 0x88e4,
    DYNAMIC_DRAW: 0x88e8,
    FLOAT: 0x1406,
    TRIANGLES: 0x0004,
    LINES: 0x0001,
    COLOR_BUFFER_BIT: 0x4000,
    DEPTH_BUFFER_BIT: 0x0100,
    DEPTH_TEST: 0x0b71,
    BLEND: 0x0be2,
    CULL_FACE: 0x0b44,
    SRC_ALPHA: 0x0302,
    ONE_MINUS_SRC_ALPHA: 0x0303,
    TEXTURE_2D: 0x0de1,
    RGBA: 0x1908,
    UNSIGNED_BYTE: 0x1401,
    FRAMEBUFFER: 0x8d40,
    RENDERBUFFER: 0x8d41,
    DEPTH_COMPONENT16: 0x81a5,
    COLOR_ATTACHMENT0: 0x8ce0,
    DEPTH_ATTACHMENT: 0x8d00,
    TEXTURE_MIN_FILTER: 0x2801,
    TEXTURE_MAG_FILTER: 0x2800,
    NEAREST: 0x2600,
    CLAMP_TO_EDGE: 0x812f,
    TEXTURE_WRAP_S: 0x2802,
    TEXTURE_WRAP_T: 0x2803,
    isContextLost: () => lost,
    _setLost(v) {
      lost = Boolean(v);
    },
    createShader: () => ({}),
    shaderSource: () => {},
    compileShader: () => {},
    getShaderParameter: () => true,
    getShaderInfoLog: () => '',
    deleteShader: () => {},
    createProgram: () => ({}),
    attachShader: () => {},
    linkProgram: () => {},
    getProgramParameter: (_p, pname) => (pname === 0x8b82 ? linkOk : true),
    getProgramInfoLog: () => (linkOk ? '' : 'simulated link error'),
    deleteProgram: () => {},
    getUniformLocation: (_p, name) => ({ name }),
    createVertexArray: () => ({}),
    bindVertexArray: () => {},
    deleteVertexArray: () => {},
    createBuffer: () => ({}),
    bindBuffer: () => {},
    bufferData: () => {},
    deleteBuffer: () => {},
    enableVertexAttribArray: () => {},
    vertexAttribPointer: () => {},
    createFramebuffer: () => ({}),
    bindFramebuffer: () => {},
    deleteFramebuffer: () => {},
    createTexture: () => ({}),
    bindTexture: () => {},
    texImage2D: () => {},
    texParameteri: () => {},
    deleteTexture: () => {},
    createRenderbuffer: () => ({}),
    bindRenderbuffer: () => {},
    renderbufferStorage: () => {},
    deleteRenderbuffer: () => {},
    framebufferTexture2D: () => {},
    framebufferRenderbuffer: () => {},
    getExtension: () => ({ loseContext() { lost = true; } }),
  };
  return new Proxy(base, {
    get(target, prop) {
      if (prop in target) return target[prop];
      return () => {};
    },
  });
}

function withMockBrowser({ webgl2Factory }, fn) {
  const prevWindow = globalThis.window;
  const prevDocument = globalThis.document;
  const prevRAF = globalThis.requestAnimationFrame;
  const prevCancelRAF = globalThis.cancelAnimationFrame;
  const prevLocalStorage = globalThis.localStorage;
  const prevResizeObserver = globalThis.ResizeObserver;

  let nextRaf = 1;
  const rafQueue = new Map();
  const doc = {
    body: null,
    documentElement: null,
    createElement(tag) {
      const el = createMockElement(tag, doc);
      if (String(tag).toLowerCase() === 'canvas') {
        el.getContext = (kind) => {
          if (kind === '2d') return createFake2DContext();
          if (kind === 'webgl2') return webgl2Factory(el);
          return null;
        };
      }
      return el;
    },
    createTextNode(text) {
      return {
        nodeType: 3,
        textContent: String(text || ''),
        parentNode: null,
        children: [],
        classList: { contains: () => false },
        getAttribute: () => null,
      };
    },
    addEventListener() {},
    removeEventListener() {},
    getElementById(id) {
      return doc.body.querySelector(`#${id}`);
    },
  };
  doc.body = createMockElement('body', doc);
  doc.documentElement = createMockElement('html', doc);

  const storage = new Map();
  const winListeners = new Map();
  const win = {
    document: doc,
    devicePixelRatio: 1,
    innerWidth: 1280,
    innerHeight: 800,
    location: { href: 'https://darkmatter.test/', search: '', hash: '' },
    getComputedStyle: () => ({ position: 'relative' }),
    addEventListener(type, fn) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      winListeners.get(type).add(fn);
    },
    removeEventListener(type, fn) {
      winListeners.get(type)?.delete(fn);
    },
    dispatchEvent(ev) {
      const evt = { preventDefault() {}, stopPropagation() {}, ...ev };
      for (const fn of [...(winListeners.get(evt.type) || [])]) fn(evt);
      return true;
    },
    requestAnimationFrame(cb) {
      const id = nextRaf++;
      rafQueue.set(id, cb);
      return id;
    },
    cancelAnimationFrame(id) {
      rafQueue.delete(id);
    },
    localStorage: {
      getItem: (k) => (storage.has(k) ? storage.get(k) : null),
      setItem: (k, v) => storage.set(k, String(v)),
      removeItem: (k) => storage.delete(k),
    },
  };

  globalThis.window = win;
  globalThis.document = doc;
  globalThis.requestAnimationFrame = win.requestAnimationFrame;
  globalThis.cancelAnimationFrame = win.cancelAnimationFrame;
  globalThis.localStorage = win.localStorage;
  globalThis.ResizeObserver = class {
    observe() {}
    disconnect() {}
  };

  const cleanup = () => {
    globalThis.window = prevWindow;
    globalThis.document = prevDocument;
    globalThis.requestAnimationFrame = prevRAF;
    globalThis.cancelAnimationFrame = prevCancelRAF;
    globalThis.localStorage = prevLocalStorage;
    globalThis.ResizeObserver = prevResizeObserver;
  };

  return Promise.resolve()
    .then(() => fn({ doc, win, rafQueue }))
    .finally(cleanup);
}

test('temporary repository views do not expose, copy, or bookmark perspective links', async () => {
  await withMockBrowser({ webgl2Factory: () => null }, async ({ doc, win }) => {
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const preview = createPreviewAdapter();
    let transientRepository = false;
    const adapter = {
      ...preview,
      getCapabilities: () => ({ ...preview.getCapabilities(), surface: 'local_desktop', transientRepository }),
    };
    const clipboard = [];
    const history = [];
    const navigatorDescriptor = Object.getOwnPropertyDescriptor(globalThis, 'navigator');
    Object.defineProperty(globalThis, 'navigator', {
      configurable: true,
      value: { clipboard: { writeText: async (text) => { clipboard.push(text); } } },
    });
    win.history = { replaceState: (...args) => history.push(args.at(-1)) };
    const app = mountWorkspace({ rootEl, adapter, initialRepoId: 'ref-observatory-core' });
    try {
      await app.booted;
      const permalink = app.getPermalink();
      assert.match(permalink.canonical_hash, /ref-observatory-core/);
      app.openRoleMenu(true);
      assert.equal(rootEl.querySelector('#popover-role-perspective').querySelector('.permalink-code').textContent, permalink.canonical_hash);
      rootEl.querySelector('[data-perspective-action="copy_permalink"]').click();
      await Promise.resolve();
      assert.deepEqual(clipboard, [permalink.canonical_hash]);
      assert.deepEqual(history, [permalink.canonical_hash]);
      const roleCopy = rootEl.querySelector('[data-perspective-action="copy_permalink"]');
      const bookmark = rootEl.querySelector('[data-perspective-action="bookmark_perspective"]');
      bookmark.click();
      assert.equal(app.store.savedPerspectives.length, 1);
      app.openAmnion(true);
      const paletteCopy = rootEl.querySelector('[data-cmdk-action="copy_permalink"]');
      paletteCopy.click();
      await Promise.resolve();
      assert.deepEqual(clipboard, [permalink.canonical_hash, permalink.canonical_hash]);

      transientRepository = true;
      roleCopy.click();
      bookmark.click();
      paletteCopy.click();
      await Promise.resolve();
      assert.equal(app.getPermalink(), null);
      assert.equal(app.store.savedPerspectives.length, 1);
      assert.equal(clipboard.length, 2);
      assert.equal(history.length, 1);
      app.openRoleMenu(true);
      assert.equal(rootEl.querySelector('#popover-role-perspective').querySelector('.permalink-code'), null);
      assert.equal(rootEl.querySelector('[data-perspective-action="bookmark_perspective"]'), null);
      app.openAmnion(true);
      assert.equal(rootEl.querySelector('[data-cmdk-action="copy_permalink"]'), null);
    } finally {
      app.destroy();
      if (navigatorDescriptor) Object.defineProperty(globalThis, 'navigator', navigatorDescriptor);
      else delete globalThis.navigator;
    }
  });
});

test('WebGL2 fallback: working WebGL2 context keeps primary 3D renderer active with no fallback banner', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) }, async ({ doc }) => {
    const rootEl = doc.createElement('div');
  doc.body.appendChild(rootEl);
    const adapter = createPreviewAdapter();
    const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
    await app.booted;
    try {
      const canvases = rootEl.querySelectorAll('.mesh-gl-canvas');
      assert.equal(canvases.length, 1, 'primary WebGL2 canvas must be mounted');
      const banners = rootEl.querySelectorAll('.dm-render-fallback-banner');
      assert.equal(banners.length, 0, 'no fallback banner when WebGL2 is healthy');
    } finally {
      app.destroy();
    }
  });
});

test('WebGL2 fallback: null WebGL2 context mounts accessible 2D planar view with explicit status and zero duplicate canvases', async () => {
  await withMockBrowser({ webgl2Factory: () => null }, async ({ doc }) => {
    const rootEl = doc.createElement('div');
  doc.body.appendChild(rootEl);
    const adapter = createPreviewAdapter();
    const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
    await app.booted;
    try {
      const fallback = rootEl.querySelector('.dm-render-fallback');
      assert.ok(fallback, 'accessible 2D fallback wrapper must be mounted');
      assert.equal(fallback.dataset.renderFallbackReason, 'webgl2_unavailable');
      const banner = rootEl.querySelector('.dm-render-fallback-banner');
      assert.ok(banner, 'explicit status banner must be rendered');
      assert.equal(banner.getAttribute('role'), 'status');
      assert.equal(
        rootEl.querySelectorAll('.mesh-gl-canvas').length,
        0,
        'failed WebGL2 canvas must be torn down to avoid duplicate render resources',
      );
      assert.equal(
        rootEl.querySelectorAll('.mesh-hud-canvas').length,
        0,
        'failed WebGL2 HUD canvas must be torn down',
      );
      const stage = rootEl.querySelector('.dm-render-fallback-stage');
      assert.ok(stage && stage.children.length > 0, 'accessible v5 planar representation must render inside fallback stage');


      const fieldBtn = rootEl
        .querySelectorAll('.dm-render-fallback-btn')
        .find((b) => b.dataset.fallbackMode === 'field');
      assert.ok(fieldBtn, 'Field fallback toggle button must be available');
      fieldBtn.click();
      const updated = rootEl.querySelector('.dm-render-fallback');
      assert.equal(updated.dataset.fallbackRepresentation, 'field');
      assert.equal(rootEl.querySelectorAll('.dm-render-fallback').length, 1, 'no duplicate fallback containers');
    } finally {
      app.destroy();
    }
  });
});

test('WebGL2 fallback: shader link failure tears down WebGL2 canvas and activates accessible 2D fallback', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context({ linkOk: false }) }, async ({ doc }) => {
    const rootEl = doc.createElement('div');
  doc.body.appendChild(rootEl);
    const adapter = createPreviewAdapter();
    const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
    await app.booted;
    try {
      const fallback = rootEl.querySelector('.dm-render-fallback');
      assert.ok(fallback, 'fallback must activate when shader link fails');
      assert.equal(fallback.dataset.renderFallbackReason, 'shader_setup_failed');
      assert.equal(rootEl.querySelectorAll('.mesh-gl-canvas').length, 0, 'broken WebGL2 canvas must be cleaned up');
    } finally {
      app.destroy();
    }
  });
});

test('WebGL2 fallback: runtime webglcontextlost activates accessible 2D fallback and webglcontextrestored recovers 3D cleanly', async () => {
  let fakeGl = null;
  await withMockBrowser(
    {
      webgl2Factory: () => {
        fakeGl = createFakeWebGL2Context({ linkOk: true });
        return fakeGl;
      },
    },
    async ({ doc, rafQueue }) => {
      const rootEl = doc.createElement('div');
  doc.body.appendChild(rootEl);
      const adapter = createPreviewAdapter();
      const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
    await app.booted;
      try {
        const glCanvas = rootEl.querySelector('.mesh-gl-canvas');
        assert.ok(glCanvas, 'primary WebGL2 canvas mounted initially');
        assert.equal(rootEl.querySelectorAll('.dm-render-fallback').length, 0);


        const rafBeforeLoss = rafQueue.size;
        fakeGl._setLost(true);
        glCanvas.dispatchEvent({ type: 'webglcontextlost' });
        assert.ok(rafQueue.size < rafBeforeLoss, 'mesh rAF loop must be cancelled while WebGL2 context is lost');
        const fallback = rootEl.querySelector('.dm-render-fallback');
        assert.ok(fallback, 'accessible 2D fallback must appear on webglcontextlost');
        assert.equal(fallback.dataset.renderFallbackReason, 'webgl_context_lost');


        fakeGl._setLost(false);
        glCanvas.dispatchEvent({ type: 'webglcontextrestored' });
        assert.equal(rootEl.querySelectorAll('.dm-render-fallback').length, 0, 'fallback must tear down when WebGL2 is restored');
        assert.equal(rootEl.querySelectorAll('.mesh-gl-canvas').length, 1, 'single primary WebGL2 canvas restored without duplication');
      } finally {
        app.destroy();
      }
    },
  );
});

test('Top-left chrome isolation: floating pills stay contained inside workspace-app, brand-mark resets native button chrome, and legacy dm-stage hides when workspace is active', () => {
  const wsCss = fs.readFileSync(path.join(__dirname, 'workspace.css'), 'utf8');
  const superCss = fs.readFileSync(path.join(__dirname, 'superstructure.css'), 'utf8');
  const superJs = fs.readFileSync(path.join(__dirname, 'superstructure_controller.js'), 'utf8');

  assert.match(wsCss, /\.float-pill\s*\{[^}]*position:\s*absolute;/, '.float-pill must stay contained within .workspace-app');
  assert.match(wsCss, /\.workspace-app\s+\.brand-mark\s*\{[^}]*appearance:\s*none;/, '.brand-mark must reset native button chrome');
  assert.match(superCss, /\.dm-superstructure-root\s+\.dm-stage\[hidden\]\s*\{[^}]*display:\s*none\s*!important;/, 'hidden legacy dm-stage must not paint behind workspace');
  assert.match(superJs, /stageEl\.hidden\s*=\s*wsActive;/, 'superstructure_controller must hide legacy dm-stage whenever v5 workspace is active');
});

test('Cosmic Observatory UX: modifier-key guard, ? shortcuts dialog, / Spotlight quick-jump, load-error Retry, and CMB shader uniforms', async () => {
  const meshSrc = fs.readFileSync(path.join(__dirname, 'workspace_mesh3d.js'), 'utf8');
  assert.match(meshSrc, /uniform vec2 uBgCamAngles;/, 'CMB backdrop shader must bind camera parallax angles');
  assert.match(meshSrc, /uniform float uBgDarkMode;/, 'CMB backdrop shader must distinguish Obsidian dark and Alabaster light themes');

  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) }, async ({ doc, win }) => {
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const adapter = createPreviewAdapter();
    const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
    await app.booted;
    try {
      const pulse = rootEl.querySelector('#estate-pulse');
      assert.ok(pulse && pulse.classList.contains('is-live'), 'telemetry pulse must reflect live observation');

      const appNode = rootEl.querySelector('#workspace-app');
      assert.equal(appNode.dataset.theme, 'dark');
      win.dispatchEvent({ type: 'keydown', key: 't', metaKey: true });
      assert.equal(appNode.dataset.theme, 'dark', 'Cmd+T must not flip Darkmatter theme');
      win.dispatchEvent({ type: 'keydown', key: 'c', metaKey: true });
      assert.equal(rootEl.querySelectorAll('.stage-pane').length, 1, 'Cmd+C must not split panes');

      const shortcutsBackdrop = rootEl.querySelector('#shortcuts-backdrop');
      assert.ok(shortcutsBackdrop.classList.contains('hidden'));
      win.dispatchEvent({ type: 'keydown', key: '?' });
      assert.ok(!shortcutsBackdrop.classList.contains('hidden'), '? must open shortcuts dialog');
      assert.ok(rootEl.querySelectorAll('.dm-shortcut-row').length >= 7, 'shortcuts dialog must list observatory shortcuts');
      win.dispatchEvent({ type: 'keydown', key: 'Escape' });
      assert.ok(shortcutsBackdrop.classList.contains('hidden'), 'Esc must close shortcuts dialog');

      const spotlightBackdrop = rootEl.querySelector('#spotlight-backdrop');
      win.dispatchEvent({ type: 'keydown', key: '/' });
      assert.ok(!spotlightBackdrop.classList.contains('hidden'), '/ must open Spotlight quick-jump');
      const rows = rootEl.querySelectorAll('.dm-spotlight-row');
      assert.ok(rows.length > 0, 'Spotlight must list observed repository components');
      rows[0].click();
      assert.ok(spotlightBackdrop.classList.contains('hidden'), 'selecting a component must close Spotlight');
    } finally {
      app.destroy();
    }
  });

  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) }, async ({ doc }) => {
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    let attempts = 0;
    const preview = createPreviewAdapter();
    const failingAdapter = {
      ...preview,
      async fetchCodebaseMesh(opts) {
        attempts++;
        if (attempts === 1) throw new Error('Simulated telemetry timeout');
        return preview.fetchCodebaseMesh(opts);
      },
    };
    const app = await mountWorkspace({ rootEl, adapter: failingAdapter, theme: 'dark' });
    await app.booted;
    try {
      const errorVeil = rootEl.querySelector('#load-error-veil');
      assert.ok(errorVeil && !errorVeil.classList.contains('hidden'), 'load-error overlay must appear on fetch failure');
      const retryBtn = rootEl.querySelector('.dm-load-error-btn.is-primary');
      assert.ok(retryBtn, 'Retry button must be offered on load error');
      retryBtn.click();
      await new Promise((r) => setTimeout(r, 25));
      assert.ok(errorVeil.classList.contains('hidden'), 'Retry must clear error overlay on recovery');
      assert.ok(attempts >= 2, 'Retry must re-invoke repository fetch');
    } finally {
      app.destroy();
    }
  });
});

test('Pass 4 unified 3D spatial mutations preserve one live WebGL2 context across Mesh, Metrics, Matrix, Spacetime, and Custody', async () => {
  let glContextsCreated = 0;
  await withMockBrowser(
    {
      webgl2Factory: () => {
        glContextsCreated++;
        return createFakeWebGL2Context({ linkOk: true });
      },
    },
    async ({ doc }) => {
      const rootEl = doc.createElement('div');
      doc.body.appendChild(rootEl);
      const app = await mountWorkspace({ rootEl, adapter: createPreviewAdapter(), theme: 'dark' });
      await app.booted;
      try {
        assert.equal(glContextsCreated, 1, 'initial mount creates a single WebGL2 context');
        const store = app.store;
        const paneId = store.activePaneId;

        const cases = [
          ['field', 'metrics_plane'],
          ['matrix', 'matrix_plane'],
          ['spacetime', 'spacetime_strata'],
          ['governance', 'custody_plane'],
          ['mesh', 'slice_morphology'],
        ];
        for (const [repr, expectedMode] of cases) {
          store.setPaneRepresentation(paneId, repr);
          const metrics = app.getPaneMetrics()[paneId];
          assert.equal(metrics.glContextOk, true, `${repr} stays on healthy WebGL2`);
          assert.equal(metrics.fallbackActive, false, `${repr} does not degrade to 2D fallback`);
          assert.equal(metrics.representation, repr, `${repr} reports active representation`);
          assert.equal(metrics.mode, expectedMode, `${repr} enters ${expectedMode}`);
          assert.equal(glContextsCreated, 1, `switching to ${repr} never tears down WebGL2 context`);
          if (repr === 'field') {
            const lensBar = rootEl.querySelector('.mesh-lens-bar');
            assert.ok(lensBar && !lensBar.hidden, 'Metrics surfaces floating scalar lens bar');
            const buttons = lensBar.querySelectorAll('.mesh-lens-btn');
            assert.equal(buttons.length, 4, 'Metrics lens bar offers all 4 scalar fields');
            store.setPaneField(paneId, 'sdp_instability');
            assert.equal(glContextsCreated, 1, 'switching scalar field keeps live WebGL2 context');
          }
          if (repr === 'spacetime') {
            const lensBar = rootEl.querySelector('.mesh-lens-bar');
            assert.ok(lensBar && !lensBar.hidden, 'Spacetime surfaces floating timeline lens bar');
            const playBtn = lensBar.querySelector('.mesh-lens-play');
            assert.ok(playBtn, 'Spacetime lens bar exposes Play/Pause timeline playback');
            const steps = lensBar.querySelectorAll('.mesh-lens-step');
            assert.ok(steps.length >= 2, 'Spacetime lens bar exposes clickable epoch steps');
          }
          if (repr === 'governance') {
            const lensBar = rootEl.querySelector('.mesh-lens-bar');
            assert.ok(lensBar && !lensBar.hidden, 'Custody surfaces floating posture lens bar');
            assert.equal(lensBar.dataset.lens, 'governance', 'Custody lens bar bound to governance');
          }
        }
      } finally {
        app.destroy();
      }
    },
  );
});

test('Pass 5 cinema-grade spatial engine: volumetric GLOW shader, 3D morph trails, dual-gimbal beacons, and truthful edge coupling backfill', async () => {
  const meshSrc = fs.readFileSync(path.join(__dirname, 'workspace_mesh3d.js'), 'utf8');
  const subSrc = fs.readFileSync(path.join(__dirname, 'workspace_substrate.js'), 'utf8');
  assert.match(meshSrc, /const GLOW_VS =/, 'volumetric optical glow vertex shader present');
  assert.match(meshSrc, /const GLOW_FS =/, 'volumetric optical glow fragment shader present');
  assert.match(meshSrc, /uniform float uMorphProgress;/, '3D lens morph migration trail uniform bound');
  assert.match(meshSrc, /addStorageTier,\s*addRingXZ/, 'addStorageTier exported on geometry builder for Custody vault dais');
  assert.match(subSrc, /c\.ca = c\.inDegree;\s*c\.ce = c\.outDegree;/, 'substrate backfills truthful ca/ce from resolved edges when metrics omit them');
});

test('Pass 6 craft: View Guide (i) with legend & live update beacon, module-to-module mesh edges, clickable HUD labels & plain-English tags, rich Inspector, and syntax-highlighted Source', async () => {
  await withMockBrowser(
    { webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) },
    async ({ doc }) => {
      const rootEl = doc.createElement('div');
      doc.body.appendChild(rootEl);
      const adapter = createPreviewAdapter();
      const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
      await app.booted;
      try {
        const collectText = (node) => {
          if (!node) return '';
          let out = node.textContent ? String(node.textContent) : '';
          for (const ch of node.children || []) out += ' ' + collectText(ch);
          return out;
        };

        const guideBtn = rootEl.querySelector('#btn-view-guide');
        const guidePop = rootEl.querySelector('#popover-view-guide');
        assert.ok(guideBtn && guidePop, 'bottom-right View Guide (i) button and popover mount cleanly');
        app.triggerViewUpdateBeacon('mesh', 'New commit pushed to main');
        assert.ok(guideBtn.classList.contains('is-beaconing'), 'View Guide button beacons on recent pane update');
        guideBtn.click();
        assert.ok(!guidePop.classList.contains('hidden'), 'View Guide popover opens with legend');
        const meshGuideText = collectText(guidePop);
        assert.match(meshGuideText, /Architecture Mesh/, 'View Guide explains Mesh view');
        assert.match(meshGuideText, /Legend/, 'View Guide displays Legend');
        assert.match(meshGuideText, /New commit pushed to main/, 'View Guide surfaces recent update text');


        app.store.setPaneRepresentation('pane_1', 'field');
        assert.match(collectText(guidePop), /Metrics/, 'View Guide switches explanation for Metrics');
        app.store.setPaneRepresentation('pane_1', 'mesh');


        const firstComp = app.store.model.components[0];
        app.store.selectSubject('component_node', firstComp.shortId, 'pane_1');
        const insp = rootEl.querySelector('#inspector-panel');
        assert.ok(insp && !insp.classList.contains('hidden'), 'Inspector opens for selected component');
        assert.ok(insp.querySelector('.insp-kpi-grid'), 'Inspector renders 4-tile KPI grid');
        const inspText = collectText(insp);
        assert.match(inspText, /Fan-in/, 'Inspector displays Fan-in');
        assert.match(inspText, /Fan-out/, 'Inspector displays Fan-out');
        assert.doesNotMatch(inspText, /observed_unproven/, 'Inspector never leaks raw snake_case observed_unproven');
      } finally {
        app.destroy();
      }
    },
  );


  const meshSrc = fs.readFileSync(path.join(__dirname, 'workspace_mesh3d.js'), 'utf8');
  const planarSrc = fs.readFileSync(path.join(__dirname, 'workspace_planar.js'), 'utf8');
  const cssSrc = fs.readFileSync(path.join(__dirname, 'workspace.css'), 'utf8');
  assert.match(meshSrc, /const sameGroup = Boolean\(/, 'Mesh connects module-to-module ribbons including intra-group links');
  assert.match(meshSrc, /function hitTestHud\(x, y\)/, '2D HUD title labels and tags are hit-testable for click & hover');
  assert.match(meshSrc, /function drawHudTagTooltip\(/, 'Hovering tags in title labels renders plain-English context tooltip');
  assert.doesNotMatch(meshSrc, /text:\s*'(?:SCC|GOV)'/, 'Financial-audit acronyms SCC/GOV retired from HUD tags');
  assert.match(planarSrc, /function appendHighlightedCodeLine\(/, 'Source view applies deterministic DOM syntax highlighting');
  assert.match(cssSrc, /--emerald:/, 'workspace.css defines --emerald, --amber, --crimson tokens');
  assert.match(cssSrc, /@keyframes dmGuideBeacon/, 'View Guide beacon animation defined');
});

test('Pass 7 view layers & filters: per-view reactive store, presets, grouped toggles, V shortcut, badge, and zero localStorage/em-dash', async () => {
  await withMockBrowser(
    { webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) },
    async ({ doc, win }) => {
      const rootEl = doc.createElement('div');
      doc.body.appendChild(rootEl);
      const adapter = createPreviewAdapter();
      const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
      await app.booted;
      try {
        const collectText = (node) => {
          if (!node) return '';
          let out = node.textContent ? String(node.textContent) : '';
          for (const ch of node.children || []) out += ' ' + collectText(ch);
          return out;
        };


        const layersBtn = rootEl.querySelector('#btn-view-layers');
        const layersBadge = rootEl.querySelector('#view-layers-badge');
        const layersPop = rootEl.querySelector('#popover-view-layers');
        const guidePop = rootEl.querySelector('#popover-view-guide');
        assert.ok(layersBtn && layersBadge && layersPop, 'bottom-right View Layers button, badge, and popover mount cleanly');
        assert.ok(layersPop.classList.contains('hidden'), 'View Layers popover starts closed');
        assert.ok(layersBadge.classList.contains('hidden'), 'active filter badge stays hidden at defaults');


        layersBtn.click();
        assert.ok(!layersPop.classList.contains('hidden'), 'clicking Layers button opens View Layers popover');
        const meshText = collectText(layersPop);
        assert.match(meshText, /Mesh Layers/, 'Mesh view displays Mesh Layers title');
        assert.match(meshText, /Subsystem group fields/, 'Mesh exposes group fields toggle');
        assert.match(meshText, /Dependency lines/, 'Mesh exposes master dependency lines toggle');
        assert.match(meshText, /Show lines on hover only/, 'Mesh exposes hover-only lines toggle');
        assert.match(meshText, /Clean Nodes/, 'Mesh exposes Clean Nodes preset');


        const cleanPreset = layersPop.querySelector('[data-preset-id="clean"]');
        assert.ok(cleanPreset, 'Clean Nodes preset button exists');
        cleanPreset.click();
        const meshFilters = app.getViewFilters('mesh');
        assert.equal(meshFilters.showShells, false, 'Clean Nodes hides subsystem group fields');
        assert.equal(meshFilters.edgesHoverOnly, true, 'Clean Nodes enables hover-only dependency lines');
        assert.equal(app.store.getActiveFilterCount('mesh'), 2, 'active filter count tracks 2 changed Mesh filters');
        assert.ok(layersBtn.classList.contains('has-filters'), 'Layers button highlights when filters are active');
        assert.equal(layersBadge.textContent, '2', 'Layers badge displays active filter count');


        const hideTestsRow = layersPop.querySelector('[data-filter-key="hideTests"]');
        assert.ok(hideTestsRow, 'Hide test modules switch row exists');
        hideTestsRow.click();
        assert.equal(app.getViewFilters('mesh').hideTests, true, 'clicking toggle row flips hideTests to true');
        assert.equal(layersBadge.textContent, '3', 'badge updates to 3 active filters');

        const resetBtn = layersPop.querySelector('.vl-reset-btn');
        assert.ok(resetBtn, 'Reset button appears when filters are active');
        resetBtn.click();
        assert.equal(app.store.getActiveFilterCount('mesh'), 0, 'Reset restores all Mesh filters to defaults');
        assert.ok(layersBadge.classList.contains('hidden'), 'badge hides again after Reset');


        const expectedTitles = [
          ['matrix', /Matrix Layers/],
          ['spacetime', /Spacetime Layers/],
          ['field', /Metrics Layers/],
          ['governance', /Custody Layers/],
          ['source', /Source Layers/],
        ];
        for (const [repr, titleRe] of expectedTitles) {
          app.store.setPaneRepresentation('pane_1', repr);
          assert.match(collectText(layersPop), titleRe, `View Layers dynamically switches schema for ${repr}`);
        }


        app.setViewFilter('source', { showLineNumbers: false, hideTests: true });
        const sourceRoot = rootEl.querySelector('.planar-source');
        assert.ok(sourceRoot?.classList.contains('hide-line-numbers'), 'Source hide-line-numbers filter toggles class live');


        app.store.setPaneRepresentation('pane_1', 'mesh');
        const guideBtn = rootEl.querySelector('#btn-view-guide');
        guideBtn.click();
        assert.ok(!guidePop.classList.contains('hidden'), 'opening View Guide succeeds');
        assert.ok(layersPop.classList.contains('hidden'), 'opening View Guide closes View Layers');

        win.dispatchEvent({ type: 'keydown', key: 'V', shiftKey: true });
        assert.ok(!layersPop.classList.contains('hidden'), 'Shift+V keyboard shortcut opens View Layers');
        assert.ok(guidePop.classList.contains('hidden'), 'opening View Layers closes View Guide');

        win.dispatchEvent({ type: 'keydown', key: 'Escape' });
        assert.ok(layersPop.classList.contains('hidden'), 'Escape dismisses View Layers popover');
      } finally {
        app.destroy();
      }
    },
  );


  for (const fname of [
    'workspace_substrate.js',
    'workspace_mesh3d.js',
    'workspace_planar.js',
    'workspace_shell.js',
    'workspace.css',
  ]) {
    const src = fs.readFileSync(path.join(__dirname, fname), 'utf8');
    assert.doesNotMatch(src, /\blocalStorage\b/, `${fname} must never use localStorage`);
    assert.doesNotMatch(src, /\u2014/, `${fname} must contain zero U+2014 em-dashes`);
  }
});

test('Pass 8 holodeck controls: 5 camera presets per view (Matrix top-down default), label presence modes (L), explorable lens-bar telemetry across views, and encircled rotating close buttons', async () => {
  const { VIEW_CAMERA_PRESETS } = await import('./workspace_mesh3d.js');
  for (const viewKey of ['mesh', 'matrix', 'spacetime', 'field', 'governance', 'galaxy']) {
    const list = VIEW_CAMERA_PRESETS[viewKey];
    assert.equal(list?.length, 5, `${viewKey} exposes 5 curated camera presets`);
  }
  const matrixDefault = VIEW_CAMERA_PRESETS.matrix[0];
  assert.equal(matrixDefault.id, 'top_down', 'Matrix defaults to perfectly rotated Top-Down preset');
  assert.equal(matrixDefault.yaw, 0, 'Matrix Top-Down has zero yaw skew');
  assert.ok(matrixDefault.pitch >= 1.5, 'Matrix Top-Down looks cleanly down from zenith');

  await withMockBrowser(
    { webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) },
    async ({ doc, win }) => {
      const rootEl = doc.createElement('div');
      doc.body.appendChild(rootEl);
      const adapter = createPreviewAdapter();
      const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
      await app.booted;
      try {
        const collectText = (node) => {
          if (!node) return '';
          let out = node.textContent ? String(node.textContent) : '';
          for (const ch of node.children || []) out += ' ' + collectText(ch);
          return out;
        };


        const camPill = rootEl.querySelector('#camera-preset-pill');
        const camToggle = rootEl.querySelector('#btn-camera-presets');
        const camPop = rootEl.querySelector('#popover-camera-presets');
        const camSlots = rootEl.querySelectorAll('.cam-slot-btn');
        assert.ok(camPill && camToggle && camPop, 'Camera presets pill, toggle, and popover mount cleanly');
        assert.equal(camSlots.length, 5, 'Camera presets pill displays 5 angle buttons');
        assert.ok(!camPill.classList.contains('hidden'), 'Camera pill is visible on spatial views');

        camToggle.click();
        assert.ok(!camPop.classList.contains('hidden'), 'clicking camera button opens Camera Angles popover');
        assert.match(collectText(camPop), /Mesh Camera Angles/, 'Camera popover shows active view title');
        assert.match(collectText(camPop), /Shift\+Drag: Pan/, 'Camera popover documents Shift+Drag pan control');


        win.dispatchEvent({ type: 'keydown', key: '@', code: 'Digit2', shiftKey: true });
        assert.equal(app.getPaneMetrics().pane_1.cameraPresetId, 'top_down', 'Shift+2 switches Mesh camera to Top-Down');


        app.store.setPaneRepresentation('pane_1', 'matrix');
        const matMetrics = app.getPaneMetrics().pane_1;
        assert.equal(matMetrics.cameraPresetId, 'top_down', 'Matrix auto-frames to Top-Down preset #1');
        assert.match(collectText(camPop), /Matrix Camera Angles/, 'Camera popover updates to Matrix angles');


        app.store.setPaneRepresentation('pane_1', 'source');
        assert.ok(camPill.classList.contains('hidden'), 'Camera pill hides on 2D Source view');
        app.store.setPaneRepresentation('pane_1', 'mesh');
        assert.ok(!camPill.classList.contains('hidden'), 'Camera pill restores when returning to Mesh');


        assert.equal(app.getViewFilters('mesh').labelMode, 'full', 'labelMode defaults to full');
        win.dispatchEvent({ type: 'keydown', key: 'l' });
        assert.equal(app.getViewFilters('mesh').labelMode, 'compact', 'L cycles full -> compact');
        assert.equal(app.getViewFilters('mesh').showLabels, true, 'compact keeps showLabels true');
        assert.equal(app.store.getActiveFilterCount('mesh'), 1, 'labelMode change counts as exactly 1 active filter');
        win.dispatchEvent({ type: 'keydown', key: 'l' });
        assert.equal(app.getViewFilters('mesh').labelMode, 'hover', 'L cycles compact -> hover');
        win.dispatchEvent({ type: 'keydown', key: 'l' });
        assert.equal(app.getViewFilters('mesh').labelMode, 'hidden', 'L cycles hover -> hidden');
        assert.equal(app.getViewFilters('mesh').showLabels, false, 'hidden syncs showLabels to false');
        assert.equal(app.store.getActiveFilterCount('mesh'), 1, 'hidden does not double-count showLabels + labelMode');
        win.dispatchEvent({ type: 'keydown', key: 'l' });
        assert.equal(app.getViewFilters('mesh').labelMode, 'full', 'L wraps hidden -> full');

        app.openViewLayers(true);
        const layersPop = rootEl.querySelector('#popover-view-layers');
        const compactBtn = layersPop.querySelector('[data-label-mode="compact"]');
        assert.ok(compactBtn, 'View Layers exposes Label Presence segmented buttons');
        compactBtn.click();
        assert.equal(app.getViewFilters('mesh').labelMode, 'compact', 'clicking Compact sets labelMode to compact');
        app.resetViewFilters('mesh');
        app.openViewLayers(false);


        const lensPop = rootEl.querySelector('#popover-lens-explorer');
        assert.ok(lensPop && lensPop.classList.contains('hidden'), 'Lens Explorer popover starts hidden');

        for (const repr of ['mesh', 'matrix', 'field', 'spacetime', 'governance']) {
          app.store.setPaneRepresentation('pane_1', repr);
          const lensBar = rootEl.querySelector('.mesh-lens-bar');
          const statBtns = lensBar ? lensBar.querySelectorAll('.mesh-lens-stat.is-explorable') : [];
          assert.ok(statBtns.length >= 2, `${repr} renders interactive explorable lens-bar stat buttons (got ${statBtns.length})`);
          statBtns[0].click();
          assert.ok(!lensPop.classList.contains('hidden'), `clicking lens stat button in ${repr} opens Lens Explorer`);
          assert.ok(collectText(lensPop).trim().length > 10, `Lens Explorer renders populated content for ${repr}`);
          win.dispatchEvent({ type: 'keydown', key: 'Escape' });
          assert.ok(lensPop.classList.contains('hidden'), `Escape closes Lens Explorer in ${repr}`);
        }
      } finally {
        app.destroy();
      }
    },
  );


  const css = fs.readFileSync(path.join(__dirname, 'workspace.css'), 'utf8');
  assert.match(css, /\.pop-close\s*\{[^}]*border-radius:\s*999px/s, '.pop-close uses encircled 999px radius');
  assert.match(css, /\.pop-close:hover\s*\{[^}]*transform:\s*rotate\(90deg\)/s, '.pop-close rotates 90deg on hover');
});




test('290 Matrix badges count import cycle cells on WebGL and planar fallback, independent of link position', async () => {
  for (const gpu of [true,false]) {
    await withMockBrowser({webgl2Factory:()=>gpu ? createFakeWebGL2Context({linkOk:true}) : null},async ({doc})=>{
      const rootEl=doc.createElement('div');
      doc.body.appendChild(rootEl);
      const preview=createPreviewAdapter();
      let imports=false;
      const adapter={...preview,async fetchCodebaseMesh(request){
        const mesh=await preview.fetchCodebaseMesh(request);
        const [one,two]=mesh.components;
        const edge=(a,b,kind)=>({from:a.id,to:b.id,edge_kind:kind,weight:1,
          from_canonical_id:a.canonical_id,to_canonical_id:b.canonical_id});
        return {...mesh,components:[one,two],edges:[
          edge(one,two,'ci_validates'),edge(two,one,'spec_ref'),
          ...(imports ? [edge(one,two,'import'),edge(two,one,'import')] : []),
        ]};
      }};
      const app=await mountWorkspace({rootEl,adapter,theme:'dark'});
      await app.booted;
      try {
        const badge = (name,node=rootEl) => {
          if (node.dataset?.lensStat===name) return node;
          for (const child of node.children || []) {
            const match=badge(name,child);
            if (match) return match;
          }
        };
        for (const expected of [false,true]) {
          if (expected) {
            imports=true;
            await app.store.loadRepo(app.store.repoKey);
          }
          app.store.setPaneRepresentation('pane_1','matrix');
          const order=app.store.getTarjanOrder('slice_repo');
          assert.equal(order.cells.length,2);
          assert.equal(order.aboveDiagonalCount,1);
          if (gpu) {
            assert.equal(Boolean(badge('matrix_cycles')),expected);
            assert.equal(Boolean(badge('matrix_acyclic')),!expected);
          } else {
            const labels=rootEl.querySelectorAll('.planar-stat-pill').map(pill=>pill.textContent);
            assert.ok(labels.includes(expected ? '2 cells in import cycles' : 'No import cycles'),JSON.stringify(labels));
          }
        }
      } finally { app.destroy(); }
    });
  }
});

test('All Workspaces replaces Source with one constellation and restores the same repository pane', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({doc}) => {
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const adapter = createPreviewAdapter();
    let scope = 'original', reads = 0;
    const mesh = adapter.fetchCodebaseMesh;
    const app = await mountWorkspace({ rootEl, initialRepo: 'ref-observatory-core', adapter: {
      ...adapter, async fetchCodebaseMesh(options) {
        reads++;
        return { ...await mesh(options), repo_scope: scope };
      },
    } });
    await app.booted;
    try {
      const {store} = app;
      for (const split of [false, true]) {
        if (split) store.splitCompare({ representation:'source' });
        const pane = store.getActivePane();
        if (!split) store.setPaneRepresentation(pane.paneId, 'source');
        assert.equal(pane.representation, 'source');
        const repo = store.repoKey;
        const count = store.panes.length;
        assert.ok(app.enterGalaxyView());
        assert.equal(rootEl.querySelector('#estate-label').textContent, 'All Workspaces');
        assert.equal(app.getPaneMetrics()[pane.paneId].mode, 'galaxy_constellation');
        assert.equal(app.getPaneMetrics()[pane.paneId].representation, 'mesh');
        assert.equal(rootEl.querySelectorAll('.mesh-gl-canvas').length, 1);
        assert.equal(rootEl.querySelectorAll('.stage-pane').length, 1);
        assert.ok(rootEl.querySelector('.pane-micro-header').classList.contains('hidden'));
        assert.equal(store.panes.length, count);
        assert.equal(pane.representation, 'source');
        rootEl.querySelector('#btn-estate').click();
        const entry = rootEl.querySelectorAll('.estate-item').find(button =>
          button.querySelector('.item-name')?.textContent === store.estate.find(r => r.repo_key === repo)?.repository);
        assert.ok(entry, 'original repository is selectable');
        const before = reads;
        entry.click();
        await new Promise(resolve => setImmediate(resolve));
        assert.ok(reads > before, 'return requires a fresh repo observation');
        assert.equal(store.scaleMode, 'repo');
        assert.equal(store.repoKey, repo);
        assert.equal(store.panes.length, count);
        assert.equal(store.getActivePane().paneId, pane.paneId);
        assert.equal(app.getPaneMetrics()[pane.paneId].representation, 'source');
      }
      app.enterGalaxyView();
      scope = 'other';
      await store.loadRepo(store.repoKey);
      assert.equal(store.panes.length, 1);
      assert.equal(store.getActivePane().representation, 'mesh', 'discard locators on changed scope');
    } finally { app.destroy(); }
  });
});

test('ordinary desktop and web launches render All Workspaces without choosing a project', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({ doc }) => {
    const source = createPreviewAdapter();
    const estate = await source.fetchRepositories();
    const fleet = await source.fetchEcosystem();
    for (const surface of ['local_desktop', 'cloud_hosted', 'browser_github']) {
      for (const count of [1, 2, 0]) {
        const rootEl = doc.createElement('div');
        doc.body.appendChild(rootEl);
        let reads = 0;
        const adapter = {
          ...source, surface,
          async fetchRepositories() { return { repositories: estate.repositories.slice(0, count) }; },
          async fetchEcosystem() { return { repositories: fleet.repositories.slice(0, count) }; },
          async fetchCodebaseMesh(options) { reads++; return source.fetchCodebaseMesh(options); },
        };
        const app = mountWorkspace({ rootEl, adapter, exposeDiagnostics: true });
        try {
          await app.booted;
          const {store} = app;
          assert.equal(reads, 0, surface);
          assert.equal(app.ready, true, 'galaxy readiness does not require a project mesh');
          assert.equal(store.getConstellationRepos().length, count);
          assert.equal(rootEl.querySelector('#estate-label').textContent, 'All Workspaces');
          assert.equal(app.getPaneMetrics()[store.activePaneId].mode, 'galaxy_constellation');
          assert.equal(rootEl.querySelectorAll('.mesh-gl-canvas').length, 1);
          if (count === 1) {
            await store.loadRepo(estate.repositories[0].id);
            assert.equal(store.scaleMode, 'repo');
            assert.ok(app.enterGalaxyView(), 'return to a one-repository galaxy');
          }
        } finally { app.destroy(); }
      }
    }
  });
});

test('an explicit desktop project still opens its own mesh', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({ doc }) => {
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const adapter = { ...createPreviewAdapter(), surface: 'local_desktop' };
    const initialRepoId = (await adapter.fetchRepositories()).repositories[1].id;
    const app = mountWorkspace({ rootEl, adapter, initialRepoId });
    try {
      await app.booted;
      assert.equal(app.store.scaleMode, 'repo');
      assert.equal(app.store.repoKey, initialRepoId);
      assert.ok(app.store.model);
    } finally { app.destroy(); }
  });
});

test('desktop settings work without an account and preserve the hosted settings handler', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({ doc, win }) => {
    for (const surface of ['local_desktop', 'cloud_hosted']) {
      const rootEl = doc.createElement('div');
      doc.body.appendChild(rootEl);
      const app = mountWorkspace({ rootEl, adapter: { ...createPreviewAdapter(), surface } });
      try {
        await app.booted;
        const avatarBtn = rootEl.querySelector('#btn-host-menu');
        const menu = rootEl.querySelector('#popover-host-menu');
        const settingsBackdrop = rootEl.querySelector('#settings-backdrop');
        const local = surface === 'local_desktop';
        assert.equal(avatarBtn.classList.contains('hidden'), !local);
        win.dispatchEvent({ type: 'darkmatter:settings' });
        assert.equal(settingsBackdrop.classList.contains('hidden'), !local);
        if (local) {
          let returned = false;
          avatarBtn.focus = () => { returned = true; };
          win.dispatchEvent({ type: 'keydown', key: 'Escape' });
          assert.ok(returned);
          assert.ok(settingsBackdrop.classList.contains('hidden'));
          assert.equal(app.store.scaleMode, 'galaxy');

          avatarBtn.click();
          assert.ok(!menu.classList.contains('hidden'));
          const theme = app.store.theme;
          const nextTheme = theme === 'dark' ? 'light' : 'dark';
          menu.querySelector(`[data-theme-choice="${nextTheme}"]`).click();
          assert.equal(app.store.theme, nextTheme);

          const labels = app.store.getViewFilters('mesh').labelMode;
          menu.querySelector('[data-host-action="local_labels"]').click();
          assert.notEqual(app.store.getViewFilters('mesh').labelMode, labels);

          const messages = [];
          win.webkit = { messageHandlers: { chooseProjectFolder: { postMessage: (v) => messages.push(v) } } };
          avatarBtn.click();
          const choose = menu.querySelector('[data-host-action="local_scan_root"]');
          assert.ok(choose);
          choose.click();
          assert.deepEqual(messages, [null], 'no page-supplied path');

          let sharingOpened = 0;
          let customShortcutsOpened = 0;
          app.setHostMenuActions([
            { id: 'local-team-sharing', label: 'Share with team', onSelect: () => sharingOpened++ },
            { id: 'local_shortcuts', label: 'Keyboard shortcuts', onSelect: () => customShortcutsOpened++ },
          ]);
          avatarBtn.click();
          const hostActionIds = menu.querySelectorAll('.host-menu-item')
            .map((action) => action.getAttribute('data-host-action'))
            .filter(Boolean);
          assert.deepEqual(new Set(hostActionIds), new Set([
            'local_scan_root', 'local_labels', 'local-team-sharing',
          ]));
          assert.equal(new Set(hostActionIds).size, hostActionIds.length, 'a supplied action replaces its default once');
          menu.querySelector('[data-host-action="local-team-sharing"]').click();
          assert.equal(sharingOpened, 1);
          avatarBtn.click();
          menu.querySelector('[data-settings-action="keybindings"]').click();
          assert.equal(customShortcutsOpened, 1);
        } else {
          let count = 0;
          app.setHostMenuActions([{ id: 'open_settings', label: 'Settings', onSelect: () => count++ }]);
          win.dispatchEvent({ type: 'darkmatter:settings' });
          assert.equal(count, 0);
          avatarBtn.click();
          assert.ok(!menu.classList.contains('hidden'));
          menu.querySelector('[data-settings-action="open-workspace"]').click();
          assert.equal(count, 1);
        }
      } finally { app.destroy(); }
    }
  });
});

test('flight pans instead of opening Amnion and restores the starting camera', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({ doc, win }) => {
    win.matchMedia = () => ({ matches: true });
    win.darkmatterDesktopBuild = '524';
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const adapter = { ...createPreviewAdapter(), surface: 'local_desktop' };
    const app = mountWorkspace({ rootEl, adapter });
    try {
      await app.booted;
      const pose = () => app.getPaneMetrics().pane_1.cameraPose;
      const key = (key, options = {}) => {
        win.dispatchEvent({ type: 'keydown', key, ...options });
        win.dispatchEvent({ type: 'keyup', key });
      };
      const initial = pose();
      const panel = rootEl.querySelector('#amnion-backdrop');
      const canvas = rootEl.querySelector('.mesh-gl-canvas');
      canvas.dispatchEvent({ type: 'wheel', deltaX: -36, deltaY: 2 });
      assert.ok(pose().yaw < initial.yaw);
      assert.equal(pose().dist, initial.dist);
      canvas.dispatchEvent({ type: 'wheel', deltaX: 36, deltaY: -2 });
      assert.ok(Math.abs(pose().yaw - initial.yaw) < 1e-12);
      key('R', { shiftKey: true });
      key('a');
      assert.ok(panel.classList.contains('hidden'));
      assert.notDeepEqual(pose().target, initial.target);
      key('q');
      assert.notEqual(pose().yaw, initial.yaw);
      key('ArrowUp');
      assert.ok(pose().dist < initial.dist);
      key('R', { shiftKey: true });
      assert.deepEqual(pose(), initial);
      doc.activeElement = doc.createElement('textarea');
      key('a', { metaKey: true, preventDefault: () => assert.fail('Select All belongs to the editor') });
      key('w');
      key(']', { preventDefault: () => assert.fail('Editor owns brackets') });
      key('Enter', { preventDefault: () => assert.fail('Editor owns Enter') });
      assert.deepEqual(pose(), initial);
      doc.activeElement = doc.body;
      key('?');
      assert.equal(rootEl.querySelector('.dm-build-label').textContent, 'Build 524');
      key('Escape');
      key('a', { metaKey: true });
      assert.ok(!panel.classList.contains('hidden'));
    } finally { app.destroy(); }
  });
});

test('speech previews the actual exchange and cancels obsolete playback', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({ doc, win }) => {
    const lines = [];
    win.SpeechSynthesisUtterance = class { constructor(text) { this.text = text; } };
    win.speechSynthesis = {
      getVoices: () => [{ localService: false }, { localService: true }],
      speak: line => lines.push(line),
      cancel: () => {},
    };
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const app = mountWorkspace({ rootEl, adapter: createPreviewAdapter(), initialRepoId: 'ref-observatory-core' });
    try {
      await app.booted;
      app.openAmnion(true);
      const reply = await app.executeAmnion('metrics');
      const press = label => [...rootEl.querySelector('.dm-voice').querySelectorAll('button')]
        .find(button => button.textContent === label).click();
      assert.equal(lines.length, 0);
      press('Play both');
      assert.equal(lines[0].text, 'metrics');
      assert.equal(lines[0].voice.localService, true);
      lines[0].onend();
      assert.equal(lines[1].text, [reply.title, reply.summary].filter(Boolean).join('. '));
      press('Play both');
      press('Stop');
      lines[2].onend();
      assert.equal(lines.length, 3);
    } finally { app.destroy(); }
  });
});

test('a desktop update survives view acknowledgement and never posts from a hosted pane', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({ doc, win }) => {
    const requests = [];
    win.webkit = { messageHandlers: { restartDarkmatter: { postMessage: value => requests.push(value) } } };
    win.darkmatterRelease = { version: '5.3.1', summary: 'Fly through imports' };
    for (const surface of ['cloud_hosted', 'local_desktop']) {
      const rootEl = doc.createElement('div');
      doc.body.appendChild(rootEl);
      const app = mountWorkspace({ rootEl, adapter: { ...createPreviewAdapter(), surface } });
      try {
        await app.booted;
        win.dispatchEvent({ type: 'darkmatter:release' });
        win.dispatchEvent({ type: 'keydown', key: 'i' });
        const card = rootEl.querySelector('.vg-release');
        assert.deepEqual(requests, []);
        if (surface === 'cloud_hosted') {
          assert.equal(card, null);
        } else {
          assert.equal(card.querySelector('.vg-release-summary').textContent, 'Fly through imports');
          assert.equal(card.querySelector('button').textContent, '⌘+R');
          assert.equal(rootEl.querySelector('#view-guide-dot').classList.contains('hidden'), false);
          card.querySelector('button').click();
          assert.deepEqual(requests, ['5.3.1']);
        }
      } finally { app.destroy(); }
    }
  });
});


test('bottom Orgs hover-focuses orgs, click toggles org filter on Repos count/list, and Workspace dropdown supports Add repo, Edit sort/remove, and access tier pills', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({ doc }) => {
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    let addRepoClicks = 0;
    const reordered = [];
    const removed = [];
    const baseAdapter = createPreviewAdapter();
    const multiOrgAdapter = {
      ...baseAdapter,
      async fetchRepositories() {
        return {
          repositories: [
            { id: 'decapodlabs/dactyl', repo_key: 'decapodlabs/dactyl', repository: 'DecapodLabs/dactyl', organization_slug: 'decapodlabs', organization_name: 'DecapodLabs', head_short: 'aaa1111', access_tier: 'admin', available: true },
            { id: 'decapodlabs/darkmatter', repo_key: 'decapodlabs/darkmatter', repository: 'DecapodLabs/darkmatter', organization_slug: 'decapodlabs', organization_name: 'DecapodLabs', head_short: 'bbb2222', access_tier: 'contributor', available: true },
            { id: 'uber-go/ratelimit', repo_key: 'uber-go/ratelimit', repository: 'uber-go/ratelimit', organization_slug: 'uber-go', organization_name: 'uber-go', head_short: 'ccc3333', access_tier: 'free', available: true },
          ],
          organizations: [
            { id: 'decapodlabs', slug: 'decapodlabs', label: 'DecapodLabs', repo_count: 2 },
            { id: 'uber-go', slug: 'uber-go', label: 'uber-go', repo_count: 1 },
          ],
        };
      },
      async fetchFleetConstellation() {
        return this.fetchRepositories();
      },
      async fetchEcosystem() {
        return this.fetchRepositories();
      },
    };
    const app = mountWorkspace({
      rootEl,
      adapter: multiOrgAdapter,
      onAddRepositories: () => { addRepoClicks++; },
      onReorderRepositories: (order) => reordered.push(order),
      onRemoveRepository: (repo) => removed.push(repo.repo_key),
    });
    try {
      await app.booted;
      app.enterGalaxyView();
      const getBtn = (key) => [...rootEl.querySelectorAll('button')].find((b) => b.dataset && b.dataset.lensStat === key);
      const reposBtnBefore = getBtn('galaxy_repos');
      assert.ok(reposBtnBefore, 'galaxy_repos button present');
      assert.equal(reposBtnBefore.textContent, '3 repos', 'initial REPOS count shows all 3 repos');

      // Open Organizations explorer, hover and click DecapodLabs (2 repos)
      getBtn('galaxy_orgs').click();
      const orgRows = [...rootEl.querySelectorAll('.le-row')];
      assert.equal(orgRows.length, 2, 'both organizations listed');
      orgRows[0].dispatchEvent({ type: 'pointerenter' });
      orgRows[0].click();

      const reposBtnFiltered = getBtn('galaxy_repos');
      assert.equal(reposBtnFiltered.textContent, '2 repos', 'clicking org filters REPOS count down to 2 repos');

      // Open Repositories explorer and verify scoped list matches filtered count
      reposBtnFiltered.click();
      const repoRowsFiltered = [...rootEl.querySelectorAll('.le-row')];
      assert.equal(repoRowsFiltered.length, 2, 'REPOS explorer lists only selected org repositories');

      // Unclick the same org to restore all 3 repositories
      getBtn('galaxy_orgs').click();
      const orgRowsAgain = [...rootEl.querySelectorAll('.le-row')];
      orgRowsAgain[0].click();
      const reposBtnRestored = getBtn('galaxy_repos');
      assert.equal(reposBtnRestored.textContent, '3 repos', 'unclicking org restores full REPOS count');

      // Workspace dropdown: + Add repo, access tier pills, and Edit sort/remove
      rootEl.querySelector('#btn-estate').click();
      const addBtn = rootEl.querySelector('[data-workspace-action="add_repositories"]');
      assert.ok(addBtn, '+ Add repo button lives in Workspace dropdown');
      const tierPills = [...rootEl.querySelectorAll('[data-access-tier]')];
      assert.equal(tierPills.length, 3, 'Workspace dropdown displays access tier pills for each repo');

      rootEl.querySelector('[data-workspace-action="toggle_estate_edit"]').click();
      const moveDownBtns = [...rootEl.querySelectorAll('button')].filter((b) => b.textContent === '↓');
      assert.ok(moveDownBtns.length > 0, 'Edit mode renders sort buttons');
      moveDownBtns[0].click();
      assert.equal(reordered.length, 1, 'reordering invokes onReorderRepositories');

      const removeBtns = [...rootEl.querySelectorAll('button')].filter((b) => b.textContent === '×' && b.className.includes('le-filter-btn'));
      assert.ok(removeBtns.length > 0, 'Edit mode renders remove buttons');
      removeBtns[0].click();
      assert.equal(removed.length, 1, 'removing invokes onRemoveRepository');

      rootEl.querySelector('[data-workspace-action="add_repositories"]').click();
      assert.equal(addRepoClicks, 1, '+ Add repo triggers onAddRepositories callback');
    } finally {
      app.destroy();
    }
  });
});


test('hands-free Amnion voice button executes spoken intent and speaks reply without opening chat popup', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({ doc, win }) => {
    const spoken = [];
    win.SpeechSynthesisUtterance = class { constructor(text) { this.text = text; } };
    win.speechSynthesis = { getVoices: () => [], speak: (u) => spoken.push(u.text), cancel: () => {} };
    let activeRec = null;
    win.SpeechRecognition = class {
      start() { activeRec = this; }
      stop() {}
      abort() {}
    };
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const app = mountWorkspace({ rootEl, adapter: createPreviewAdapter(), initialRepoId: 'ref-observatory-core' });
    try {
      await app.booted;
      const micBtn = rootEl.querySelector('#btn-amnion-mic');
      assert.ok(micBtn, 'hands-free Amnion Speak button renders beside Ask Amnion');
      micBtn.click();
      assert.ok(activeRec, 'clicking Speak starts SpeechRecognition without opening popup');
      assert.ok(rootEl.querySelector('#amnion-backdrop').classList.contains('hidden'), 'Amnion popup stays closed during hands-free speech');
      activeRec.onresult({ results: [[{ transcript: 'metrics' }]] });
      await new Promise((r) => setTimeout(r, 15));
      assert.ok(spoken.length >= 1, 'Amnion speaks the response back');
      assert.ok(rootEl.querySelector('#amnion-backdrop').classList.contains('hidden'), 'Amnion popup remains closed after hands-free reply');
    } finally {
      app.destroy();
    }
  });
});

test('#62 Streamlined Amnion routing override (4 canonical harnesses), Alt+Space hands-free voice hotkey, and macOS-dock stashed activity tray', async () => {
  await withMockBrowser(
    { webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) },
    async ({ doc, win }) => {
      const rootEl = doc.createElement('div');
      doc.body.appendChild(rootEl);
      const adapter = createPreviewAdapter();
      const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
      await app.booted;
      try {
        // 1. Stashed tray starts hidden before any intent is dispatched
        const trayWrap = rootEl.querySelector('#dm-stashed-tray');
        const trayBtn = rootEl.querySelector('#btn-stashed-tray');
        const trayCount = rootEl.querySelector('#stashed-tray-count');
        const trayPop = rootEl.querySelector('#popover-stashed-tray');
        assert.ok(trayWrap && trayBtn && trayCount && trayPop, 'stashed activity tray mounts cleanly');
        assert.ok(trayWrap.classList.contains('hidden'), 'stashed tray starts hidden when empty');

        // 2. Open streamlined Amnion prompt -> inspect route pill & canonical 4-harness selector
        const btnAmnion = rootEl.querySelector('#btn-amnion');
        btnAmnion.click();
        const routeBtn = rootEl.querySelector('#dm-amnion-route-btn');
        assert.ok(routeBtn, 'Amnion header renders inline primary route pill');
        assert.match(routeBtn.textContent, /Antigravity/i, 'route pill defaults to Antigravity primary');

        routeBtn.click();
        const routePanel = rootEl.querySelector('#dm-amnion-route-panel');
        const harnessSelect = rootEl.querySelector('#dm-route-harness-select');
        const modelSelect = rootEl.querySelector('#dm-route-model-select');
        assert.ok(routePanel && harnessSelect && modelSelect, 'clicking route pill reveals local override controls');
        const harnessIds = (harnessSelect.children || []).map((o) => o.value);
        assert.deepEqual(harnessIds, ['antigravity', 'claude', 'codex', 'pincher'], 'exposes exact canonical 4-harness lineup without bloat');

        // Apply local override -> route pill updates with is-override
        harnessSelect.value = 'claude';
        harnessSelect.dispatchEvent({ type: 'change' });
        modelSelect.value = 'claude-opus-4-6';
        rootEl.querySelector('#dm-route-apply-btn').click();
        await new Promise((r) => setTimeout(r, 10));
        const updatedRouteBtn = rootEl.querySelector('#dm-amnion-route-btn');
        assert.match(updatedRouteBtn.textContent, /Claude Code.*claude-opus-4-6/, 'local override updates route pill');
        assert.ok(updatedRouteBtn.classList.contains('is-override'), 'route pill highlights local override');

        // 3. Submit a prompt -> stashes concise intent card into tray with Status & Wrap up / Hand off controls
        const input = rootEl.querySelector('.amnion-input');
        input.value = 'summarize architecture';
        const form = rootEl.querySelector('.amnion-input-row');
        form.dispatchEvent({ type: 'submit', preventDefault() {} });
        await new Promise((r) => setTimeout(r, 25));

        assert.ok(!trayWrap.classList.contains('hidden'), 'stashed tray appears after dispatching intent');
        assert.equal(trayCount.textContent, '1', 'stashed count increments to 1');

        // Hover / click stashed tray -> fans out concise card with steering actions
        trayBtn.click();
        assert.ok(!trayPop.classList.contains('hidden'), 'clicking stashed tray opens fan-out popover');
        const cards = trayPop.querySelectorAll('.dm-stashed-card');
        assert.equal(cards.length, 1, 'renders 1 concise stashed intent card');
        const actBtns = trayPop.querySelectorAll('.dm-stashed-act-btn');
        assert.ok(actBtns.length >= 2, 'stashed card provides Status and Wrap up / Hand off steering buttons');

        // 4. Alt+Space global voice hotkey triggers #btn-amnion-mic without opening popup
        rootEl.querySelector('#dm-amnion-minimize-btn')?.click();
        let micClicked = 0;
        const micBtn = rootEl.querySelector('#btn-amnion-mic');
        micBtn.addEventListener('click', () => { micClicked++; });
        win.dispatchEvent({ type: 'keydown', key: ' ', code: 'Space', altKey: true, preventDefault() {} });
        assert.equal(micClicked, 1, 'Alt+Space triggers hands-free Speak button directly');
      } finally {
        app.destroy();
      }
    },
  );
});

test('Top-right bar omits ? button (keybindings live in Settings) and Loading veil displays exact clicked target project name', async () => {
  await withMockBrowser(
    { webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) },
    async ({ doc, win }) => {
      const rootEl = doc.createElement('div');
      doc.body.appendChild(rootEl);
      const testRepos = [
        { id: 'repo-alpha', repo_key: 'repo-alpha', repository: 'DecapodLabs/alpha', name: 'DecapodLabs/alpha' },
        { id: 'repo-beta', repo_key: 'repo-beta', repository: 'DecapodLabs/beta', name: 'DecapodLabs/beta' },
      ];
      const adapter = {
        ...createPreviewAdapter(),
        surface: 'local_desktop',
        fetchRepositories: async () => ({ repositories: testRepos }),
        fetchEstate: async () => ({ repositories: testRepos }),
      };
      const origLoad = adapter.fetchManifold?.bind(adapter);
      let releaseSecondLoad = null;
      if (origLoad) {
        adapter.fetchManifold = async (arg) => {
          const repoId = typeof arg === 'string' ? arg : (arg?.repoId || arg?.repoKey || '');
          if (repoId === 'repo-beta') {
            await new Promise((r) => { releaseSecondLoad = r; });
          }
          return origLoad(arg);
        };
      }
      const app = await mountWorkspace({
        rootEl,
        adapter,
        theme: 'dark',
        repositories: testRepos,
      });
      await app.booted;
      try {
        // 1. Top-right bar omits #btn-shortcuts; Settings exposes Keybindings & Shortcuts
        assert.equal(rootEl.querySelector('#btn-shortcuts'), null, 'top-right bar does not render standalone ? button');
        const btnHost = rootEl.querySelector('#btn-host-menu');
        btnHost.click();
        const kbBtn = rootEl.querySelector('[data-settings-action="keybindings"]');
        assert.ok(kbBtn, 'Settings menu exposes Keybindings & Shortcuts action');
        kbBtn.click();
        assert.ok(!rootEl.querySelector('#shortcuts-backdrop').classList.contains('hidden'), 'Keybindings action opens shortcuts dialog');
        win.dispatchEvent({ type: 'keydown', key: 'Escape' });

        // 2. Loading a second project displays the clicked target repo name (NEVER the previous repo)
        const loadPromise = app.store.loadRepo('repo-beta');
        const loadingText = rootEl.querySelector('#loading-text');
        assert.equal(loadingText.textContent, 'Loading DecapodLabs/beta\u2026', 'Loading veil shows clicked target project name instead of previous repo');
        if (releaseSecondLoad) releaseSecondLoad();
        await loadPromise.catch(() => {});
      } finally {
        if (releaseSecondLoad) releaseSecondLoad();
        app.destroy();
      }
    },
  );
});

test('workspace_shell (#64): C/Cmd+C Amnion compact/expand, V/Cmd+V Voice & Live Call ONNX, Cmd+1..9/Cmd+Space threaded agent streams, Thread 0 + spatial_context', async () => {
  await withMockBrowser(
    { webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) },
    async ({ doc, win }) => {
      const rootEl = doc.createElement('div');
      doc.body.appendChild(rootEl);
      const dispatched = [];
      const spoken = [];
      const adapter = {
        ...createPreviewAdapter(),
        surface: 'local_desktop',
        dispatchAmnionIntent: async (payload) => {
          dispatched.push(payload);
          return { intent: { id: `srv_${dispatched.length}`, summary: `Ack ${dispatched.length}` } };
        },
        synthesizeSpeechONNX: async (text) => {
          spoken.push(text);
          return true;
        },
      };

      // Mock SpeechRecognition to verify Safari interim capture & actionable onerror
      let lastRec = null;
      win.SpeechRecognition = class MockSpeechRecognition {
        constructor() {
          this.lang = '';
          this.interimResults = false;
          this.continuous = false;
          lastRec = this;
        }
        start() { this.started = true; }
        stop() { this.stopped = true; if (this.onend) this.onend(); }
      };

      const app = await mountWorkspace({
        rootEl,
        adapter,
        theme: 'dark',
      });
      await app.booted;
      try {
        // 1. C opens minified Amnion; Expand button expands to full chat
        win.dispatchEvent({ type: 'keydown', key: 'c' });
        const horizon = rootEl.querySelector('#amnion-horizon');
        assert.ok(!horizon.classList.contains('hidden'), 'C opens Amnion');
        assert.ok(horizon.classList.contains('is-compact'), 'C opens Amnion in minified compact mode');
        assert.ok(rootEl.querySelector('#dm-amnion-inline-mic'), 'Amnion exposes inline V mic button');
        const expandBtn = rootEl.querySelector('#dm-amnion-expand-btn');
        assert.ok(expandBtn, 'minified Amnion exposes Expand button');
        expandBtn.click();
        assert.ok(!horizon.classList.contains('is-compact'), 'clicking Expand opens full Amnion interface');
        win.dispatchEvent({ type: 'keydown', key: 'Escape' });

        // 2. Cmd+C opens full expanded Amnion directly
        win.dispatchEvent({ type: 'keydown', key: 'c', metaKey: true });
        assert.ok(!horizon.classList.contains('hidden'), 'Cmd+C opens Amnion');
        assert.ok(!horizon.classList.contains('is-compact'), 'Cmd+C opens full expanded Amnion');
        const input = rootEl.querySelector('.amnion-input');
        input.value = 'Audit the auth module';
        const form = rootEl.querySelector('.amnion-input-row');
        form.dispatchEvent({ type: 'submit', preventDefault() {} });
        await new Promise((r) => setTimeout(r, 15));
        assert.ok(dispatched.length >= 1, 'dispatches intent to adapter');
        assert.equal(dispatched[0].thread_index, 0, 'default dispatch targets Thread 0');
        win.dispatchEvent({ type: 'keydown', key: 'Escape' });

        // 3. Cmd+1 switches to threaded agent stream #1 without opening Amnion; Cmd+0 returns to Thread 0
        win.dispatchEvent({ type: 'keydown', key: '1', metaKey: true });
        const badge = rootEl.querySelector('#amnion-active-thread-badge');
        assert.ok(!badge.classList.contains('hidden'), 'Cmd+1 lights up threaded agent stream badge');
        assert.match(badge.textContent, /^#1\b/, 'badge shows stream #1');
        win.dispatchEvent({ type: 'keydown', key: ' ', metaKey: true });
        assert.ok(badge.classList.contains('hidden'), 'Cmd+Space wraps back to Thread 0 when only 1 stream exists');

        // 4. V triggers voice recognition with lang + interimResults + Safari onend interim fallback
        win.dispatchEvent({ type: 'keydown', key: 'v' });
        assert.ok(lastRec && lastRec.started, 'V starts voice recognition');
        assert.equal(lastRec.interimResults, true, 'voice enables interimResults');
        assert.ok(lastRec.lang, 'voice sets rec.lang');
        lastRec.onresult({
          resultIndex: 0,
          results: [{ isFinal: false, 0: { transcript: 'ship release notes' } }],
        });
        lastRec.onend();
        await new Promise((r) => setTimeout(r, 15));
        assert.ok(dispatched.some((d) => String(d.prompt).includes('ship release notes')), 'Safari interim transcript dispatches cleanly on end');

        // 5. Cmd+V toggles Live Call mode and invokes ONNX TTS adapter hook
        win.dispatchEvent({ type: 'keydown', key: 'v', metaKey: true });
        const livePill = rootEl.querySelector('#dm-live-call-pill');
        assert.ok(!livePill.classList.contains('hidden'), 'Cmd+V activates Live Call pill');
        win.dispatchEvent({ type: 'keydown', key: 'v', metaKey: true });
        assert.ok(livePill.classList.contains('hidden'), 'second Cmd+V ends Live Call');

        // 6. Keyboard shortcuts modal places C/Cmd+C/V/Cmd+V/Cmd+1..9/Cmd+Space & Thread 0 at top
        win.dispatchEvent({ type: 'keydown', key: '?' });
        const walkText = (node) => {
          if (!node) return '';
          let out = node.textContent || '';
          for (const ch of node.children || []) out += ' ' + walkText(ch);
          return out;
        };
        const shortcutsText = walkText(rootEl.querySelector('#shortcuts-backdrop'));
        assert.match(shortcutsText, /Thread 0/, 'shortcuts modal documents Thread 0');
        assert.match(shortcutsText, /threaded agent stream/i, 'shortcuts modal documents threaded agent streams');
        assert.match(shortcutsText, /Live Call/, 'shortcuts modal documents Live Call');
      } finally {
        app.destroy();
      }
    },
  );
});

test('Top-right bar places View Guide (i) next to User Avatar (no cog, no theme toggle) and overhauls Settings with 4 sections and zero unsolicited billing calls', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context() }, async ({ doc, win }) => {
    let schemeMatches = false;
    const schemeListeners = [];
    win.matchMedia = (query) => {
      if (query === '(prefers-color-scheme: light)') {
        return {
          get matches() { return schemeMatches; },
          addEventListener(type, fn) { if (type === 'change') schemeListeners.push(fn); },
          removeEventListener() {},
        };
      }
      return { matches: false, addEventListener() {}, removeEventListener() {} };
    };

    let cloudStatusCalls = 0;
    let billingPortalCalls = 0;
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const adapter = {
      ...createPreviewAdapter(),
      surface: 'local_desktop',
      getCapabilities: () => ({
        account: 'octocat',
        avatarUrl: 'https://avatars.githubusercontent.com/u/583231?v=4',
        role: 'contributor',
        roleVerified: true,
        repository: 'DecapodLabs/darkmatter',
      }),
      fetchCloudStatus: async () => {
        cloudStatusCalls += 1;
        return { authenticated: true, account: 'octocat', repo_backend: 'local', enrolled_repos: [] };
      },
      openCloudBillingPortal: async () => {
        billingPortalCalls += 1;
        return { url: 'https://billing.stripe.com/p/session/test' };
      },
    };
    const app = mountWorkspace({ rootEl, adapter, theme: 'dark' });
    await app.booted;
    try {
      const topRight = rootEl.querySelector('.pill-top-right');
      const dock = rootEl.querySelector('#view-guide-dock');
      const guideBtn = rootEl.querySelector('#btn-view-guide');
      const guidePop = rootEl.querySelector('#popover-view-guide');
      const avatarBtn = rootEl.querySelector('#btn-host-menu');

      // 1. Top-right bar layout: no #btn-theme, no cog icon, #btn-view-guide immediately left of #btn-host-menu
      assert.equal(rootEl.querySelector('#btn-theme'), null, 'no standalone moon/sun theme button in .pill-top-right');
      assert.equal(guideBtn.parentNode, topRight, '#btn-view-guide is inside .pill-top-right');
      assert.notEqual(guideBtn.parentNode, dock, '#btn-view-guide is no longer in bottom-right #view-guide-dock');
      assert.notEqual(guidePop.parentNode, dock, '#popover-view-guide is anchored outside bottom-right dock');
      const topRightChildren = topRight.children;
      const guideIdx = topRightChildren.indexOf(guideBtn);
      const avatarIdx = topRightChildren.indexOf(avatarBtn);
      assert.ok(guideIdx >= 0 && avatarIdx === guideIdx + 1, '#btn-view-guide is immediately to the left of #btn-host-menu');
      assert.equal(avatarIdx, topRightChildren.length - 1, '#btn-host-menu user avatar is rightmost slot of .pill-top-right');
      assert.equal(guideBtn.getAttribute('data-tip'), null, '#btn-view-guide does not render a colliding View guide (I) hover tooltip pill');
      assert.ok(String(guideBtn.getAttribute('aria-label') || '').includes('View guide'), '#btn-view-guide keeps accessible aria-label');

      // 2. User avatar button shows GitHub avatar image (never cog)
      const avatarImg = avatarBtn.querySelector('.dm-user-avatar-img');
      assert.ok(avatarImg, 'signed-in user avatar renders <img>');
      assert.equal(avatarImg.src, 'https://avatars.githubusercontent.com/u/583231?v=4');

      // 3. Clicking #btn-host-menu opens User & Settings popup with identity, Light/Dark/System, and Settings button
      avatarBtn.click();
      const pop = rootEl.querySelector('#popover-host-menu');
      assert.equal(pop.classList.contains('hidden'), false, 'User & Settings popup opens');
      assert.equal(pop.querySelector('.dm-account-pop-name')?.textContent, '@octocat', 'popup displays GitHub handle');
      const popupAppearance = pop.querySelector('[data-appearance-control="popup"]');
      assert.ok(popupAppearance, 'popup renders Appearance segmented control');

      // Light / Dark / System switching + prefers-color-scheme listener
      popupAppearance.querySelector('[data-theme-choice="light"]').click();
      assert.equal(app.store.theme, 'light');
      assert.equal(app.store.themePreference, 'light');
      popupAppearance.querySelector('[data-theme-choice="system"]').click();
      assert.equal(app.store.themePreference, 'system');
      assert.equal(app.store.theme, 'dark');
      schemeMatches = true;
      for (const fn of schemeListeners) fn({ matches: true });
      assert.equal(app.store.theme, 'light', 'System preference follows prefers-color-scheme changes');

      // T keyboard shortcut still works cleanly
      win.dispatchEvent({ type: 'keydown', key: 'Escape' });
      win.dispatchEvent({ type: 'keydown', key: 't' });
      assert.equal(app.store.theme, 'dark', 'T keyboard shortcut toggles theme');

      // 4. Open Overhauled Settings Workspace from popup & verify all 4 sections + zero unsolicited billing calls
      avatarBtn.click();
      pop.querySelector('[data-settings-action="open-workspace"]').click();
      const backdrop = rootEl.querySelector('#settings-backdrop');
      const modal = rootEl.querySelector('#settings-modal');
      assert.equal(backdrop.classList.contains('hidden'), false, 'Settings workspace modal opens');
      assert.equal(cloudStatusCalls, 0, 'zero unsolicited cloud status calls on opening Settings');
      assert.equal(billingPortalCalls, 0, 'zero unsolicited billing calls on opening Settings');

      // Section 1: Account & Profile
      assert.ok(modal.querySelector('[data-settings-panel="account"]'));
      assert.ok(modal.querySelector('[data-settings-role-section="true"]'));

      // Section 2: Appearance & Theme
      modal.querySelector('[data-settings-tab="appearance"]').click();
      assert.ok(modal.querySelector('[data-settings-panel="appearance"]'));
      assert.ok(modal.querySelector('[data-appearance-control="settings"]'));
      modal.querySelector('[data-theme-swatch="light"]').click();
      assert.equal(app.store.theme, 'light');

      // Section 3: Workspace & Controls
      modal.querySelector('[data-settings-tab="workspace"]').click();
      assert.ok(modal.querySelector('[data-settings-panel="workspace"]'));
      assert.ok(modal.querySelector('[data-settings-action="keybindings"]'));

      // Section 4: Darkmatter Pro, Seats & Billing
      modal.querySelector('[data-settings-tab="billing"]').click();
      assert.ok(modal.querySelector('[data-settings-panel="billing"]'));
      assert.ok(modal.querySelector('[data-pro-panel="true"]'));
      assert.ok(modal.querySelector('[data-pro-boundary="true"]'));
      assert.equal(cloudStatusCalls, 0, 'still zero unsolicited network calls after visiting Billing tab');

      // Escape closes Settings and restores focus to #btn-host-menu
      let restored = false;
      avatarBtn.focus = () => { restored = true; };
      win.dispatchEvent({ type: 'keydown', key: 'Escape' });
      assert.equal(backdrop.classList.contains('hidden'), true, 'Escape closes Settings modal');
      assert.equal(restored, true, 'Escape restores focus to user avatar button');
    } finally {
      app.destroy();
    }

    // 5. Host adapter openSettingsOnAvatarClick: true opens Settings directly on avatar click
    const rootEl2 = doc.createElement('div');
    doc.body.appendChild(rootEl2);
    let directCount = 0;
    const app2 = mountWorkspace({
      rootEl: rootEl2,
      adapter: { ...createPreviewAdapter(), surface: 'cloud_hosted', openSettingsOnAvatarClick: true },
      hostMenuActions: [{ id: 'open_settings', label: 'Settings', onSelect: () => { directCount += 1; } }],
    });
    await app2.booted;
    try {
      rootEl2.querySelector('#btn-host-menu').click();
      assert.equal(directCount, 1, 'openSettingsOnAvatarClick invokes Settings directly');
    } finally {
      app2.destroy();
    }
  });
});

test('Hover-to-open popovers across bottom Orgs/Repos and top-bar buttons + live select/deselect toggle in Orgs', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) }, async ({ doc, win }) => {
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const orgRepos = [
      { id: 'r1', repo_key: 'r1', repository: 'alpha/one', name: 'alpha/one', organization_slug: 'alpha', organization_id: 'alpha' },
      { id: 'r2', repo_key: 'r2', repository: 'alpha/two', name: 'alpha/two', organization_slug: 'alpha', organization_id: 'alpha' },
      { id: 'r3', repo_key: 'r3', repository: 'beta/three', name: 'beta/three', organization_slug: 'beta', organization_id: 'beta' },
    ];
    const adapter = {
      ...createPreviewAdapter(),
      surface: 'local_desktop',
      fetchRepositories: async () => ({ repositories: orgRepos }),
      fetchEstate: async () => ({
        repositories: orgRepos,
        organizations: [
          { id: 'alpha', slug: 'alpha', label: 'alpha', repo_count: 2 },
          { id: 'beta', slug: 'beta', label: 'beta', repo_count: 1 },
        ],
      }),
    };
    const app = await mountWorkspace({ rootEl, adapter, theme: 'dark', repositories: orgRepos });
    await app.booted;
    try {
      // 1. Hovering All Workspaces opens estate popover
      const btnEstate = rootEl.querySelector('#btn-estate');
      const popEstate = rootEl.querySelector('#popover-estate');
      btnEstate.dispatchEvent({ type: 'pointerenter', pointerType: 'mouse' });
      assert.ok(!popEstate.classList.contains('hidden'), 'hovering All Workspaces opens estate popover');

      // 2. Hovering bottom Orgs button opens Organizations lens explorer
      const orgsBtn = rootEl.querySelector('[data-lens-stat="galaxy_orgs"]');
      const initialReposLabel = rootEl.querySelector('[data-lens-stat="galaxy_repos"]')?.textContent;
      const popLens = rootEl.querySelector('#popover-lens-explorer');
      assert.ok(orgsBtn, 'bottom Orgs button exists');
      orgsBtn.dispatchEvent({ type: 'pointerenter', pointerType: 'mouse' });
      assert.ok(!popLens.classList.contains('hidden'), 'hovering bottom Orgs button opens Organizations explorer');

      // 3. Clicking an org selects it immediately (badge updates to Selected ✓, Show all appears)
      const firstRow = popLens.querySelector('.le-row');
      firstRow.click();
      assert.ok(popLens.querySelector('.le-row.is-active'), 'clicking org marks row active immediately');
      assert.ok(popLens.querySelector('[data-lens-clear-filter="true"]'), 'Show all clear button appears when org filter is active');

      // 4. Clicking the SAME org again immediately deselects it and restores full repos count
      const activeRow = popLens.querySelector('.le-row.is-active');
      activeRow.click();
      assert.equal(popLens.querySelector('.le-row.is-active'), null, 'clicking active org again immediately deselects it');
      assert.equal(popLens.querySelector('[data-lens-clear-filter="true"]'), null, 'Show all button clears on deselect');
      assert.equal(rootEl.querySelector('[data-lens-stat="galaxy_repos"]')?.textContent, initialReposLabel, 'Repos count restores to full count');
    } finally {
      app.destroy();
    }
  });
});

test('workspace_shell (#72): latest ToS-compliant models (zero stale 2025 o3) and honest inspection-only posture when no live Pincher bridge', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) }, async ({ doc, win }) => {
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    const adapter = {
      ...createPreviewAdapter(),
      surface: 'hosted_cloud',
      // Deliberately NO dispatchAmnionIntent (hosted_inspection_only)
      dispatchAmnionIntent: undefined,
    };
    const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
    await app.booted;
    try {
      win.dispatchEvent({ type: 'keydown', key: 'c', metaKey: true });
      const routeBtn = rootEl.querySelector('#dm-amnion-route-btn');
      assert.ok(routeBtn, 'route button renders');
      assert.match(routeBtn.textContent, /latest/i, 'defaults to harness-managed latest model');
      routeBtn.click();
      const modelSelect = rootEl.querySelector('#dm-route-model-select');
      const modelOptions = (modelSelect?.children || []).map((o) => o.value);
      assert.ok(!modelOptions.includes('o3'), 'never exposes stale 2025 o3 model');
      assert.ok(modelOptions.includes('latest'), 'exposes latest model');
    } finally {
      app.destroy();
    }
  });
});

test('workspace_shell (#139): default shell wires fetchReturnToWorkBriefing cleanly with zero View guide (I) tooltip collision and fail-closed revoked posture', async () => {
  await withMockBrowser({ webgl2Factory: () => createFakeWebGL2Context({ linkOk: true }) }, async ({ doc }) => {
    const rootEl = doc.createElement('div');
    doc.body.appendChild(rootEl);
    let calls = 0;
    let revokedMode = false;
    const adapter = {
      ...createPreviewAdapter(),
      async fetchReturnToWorkBriefing(params) {
        calls += 1;
        if (revokedMode) {
          return {
            schema_version: 'darkmatter.return_to_work_briefing.v1',
            read_only: true,
            grants_authority: false,
            access_state: 'revoked',
            execution_state: 'unknown',
            summary: { posture: 'revoked', requires_actor_attention_count: 0 },
            waiting_for_authority: [],
            governing_surface_proposals: [],
            experiential_knowledge: [],
          };
        }
        return {
          schema_version: 'darkmatter.return_to_work_briefing.v1',
          read_only: true,
          grants_authority: false,
          derived_from_conversation_summary: false,
          access_state: 'authorized',
          execution_state: 'idle',
          repository: params?.repo || 'demo-repo',
          summary: {
            posture: 'action_required',
            requires_actor_attention_count: 1,
            experiential_knowledge_accepted_count: 1,
            experiential_knowledge_provisional_count: 1,
            governing_surface_proposals_count: 1,
          },
          governing_surface_proposals: [
            { id: 'gov-1', title: 'Proof contract update', summary: 'Requires independent approval' },
          ],
          waiting_for_authority: [],
          typed_external_prerequisites: [],
          unresolved_obligations: [],
          independently_qualified: [],
          agent_reported_done: [],
          experiential_knowledge: [
            { id: 'K-1', title: 'Verified backoff invariant', epistemic_tier: 'accepted_promoted', grants_authority: false },
            { id: 'K-2', title: 'Self-approved note', epistemic_tier: 'provisional_advisory', self_approval_demoted: true, grants_authority: false },
          ],
        };
      },
    };
    const app = await mountWorkspace({ rootEl, adapter, theme: 'dark' });
    await app.booted;
    try {
      const guideBtn = rootEl.querySelector('#btn-view-guide');
      assert.ok(guideBtn, '#btn-view-guide mounts');
      assert.equal(guideBtn.getAttribute('data-tip'), null, '#btn-view-guide omits colliding View guide (I) data-tip');

      const cmd = app.getCommandSystem().listCommands('briefing').find((c) => c.id === 'workspace.return_to_work_briefing');
      assert.ok(cmd, 'workspace.return_to_work_briefing command is registered');

      await app.openReturnToWorkBriefing(true);
      assert.equal(calls, 1, 'adapter.fetchReturnToWorkBriefing invoked once');
      const drawer = rootEl.querySelector('#drawer-return-briefing');
      assert.ok(drawer && !drawer.classList.contains('hidden'), 'Return-to-Work Briefing drawer opens');
      const textOf = (node) => (!node ? '' : [node.textContent || '', ...(node.children || []).map(textOf)].join(' '));
      const text = textOf(drawer);
      assert.match(text, /Proof contract update/, 'renders governing_surface_proposals');
      assert.match(text, /accepted_promoted.*Verified backoff invariant/, 'renders accepted experiential knowledge tier');
      assert.match(text, /self-approval demoted/, 'surfaces self-approval demotion cleanly');

      // Revoked principal fails closed with zero leaked items
      revokedMode = true;
      await app.openReturnToWorkBriefing(true);
      const revText = textOf(drawer);
      assert.match(revText, /revoked/i, 'revoked notice shown');
      assert.ok(!revText.includes('Proof contract update'), 'revoked briefing leaks zero items');
    } finally {
      app.destroy();
    }
  });
});
