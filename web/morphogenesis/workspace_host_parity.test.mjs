import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { mountWorkspace } from './workspace_shell.js';
import { mountSuperstructure } from './superstructure_controller.js';
import { createPreviewAdapter } from './preview_adapter.js';
import { SHARED_FRONTEND_ALLOWLIST, auditSharedFrontendFile } from '../../tools/export-shared-frontend.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const workspaceCss = fs.readFileSync(path.join(__dirname, 'workspace.css'), 'utf8');
const workstationPerfSrc = fs.readFileSync(path.join(__dirname, 'workstation_perf.js'), 'utf8');

function createMockElement(tagName, ownerDoc) {
  const listeners = new Map();
  const attrs = new Map();
  const children = [];
  let classSet = new Set();
  let ownText = '';
  const styleMap = new Map();
  const el = {
    tagName: String(tagName).toUpperCase(),
    nodeType: 1,
    ownerDocument: ownerDoc,
    parentNode: null,
    children,
    childNodes: children,
    get firstChild() { return children[0] || null; },
    style: {
      cssText: '',
      setProperty(k, v) { styleMap.set(k, String(v)); },
      getPropertyValue(k) { return styleMap.get(k) || ''; },
      removeProperty(k) { styleMap.delete(k); },
    },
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
    title: '',
    src: '',
    alt: '',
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
          children.push({ nodeType: 3, textContent: n, children: [], parentNode: el });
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
    addEventListener(type, fn, opts) {
      if (!listeners.has(type)) listeners.set(type, new Set());
      listeners.get(type).add(fn);
      if (opts?.signal) {
        opts.signal.addEventListener('abort', () => { listeners.get(type)?.delete(fn); }, { once: true });
      }
    },
    removeEventListener(type, fn) { listeners.get(type)?.delete(fn); },
    dispatchEvent(ev) {
      const evt = { preventDefault() {}, stopPropagation() {}, ...ev, target: el };
      for (const fn of [...(listeners.get(evt.type) || [])]) fn(evt);
      return true;
    },
    click() { el.dispatchEvent({ type: 'click' }); },
    focus(opts) { el.focusOptions = opts; if (ownerDoc) ownerDoc.activeElement = el; },
    scrollIntoView(opts) { el.lastScrollIntoView = opts; },
    getBoundingClientRect() { return { left: 0, top: 0, width: 1280, height: 800, right: 1280, bottom: 800 }; },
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

function createHarnessEnv({ innerWidth = 1440, innerHeight = 900 } = {}) {
  const docListeners = new Map();
  const winListeners = new Map();
  const doc = {
    activeElement: null,
    body: null,
    documentElement: null,
    addEventListener(type, fn, opts) {
      if (!docListeners.has(type)) docListeners.set(type, new Set());
      docListeners.get(type).add(fn);
      if (opts?.signal) {
        opts.signal.addEventListener('abort', () => { docListeners.get(type)?.delete(fn); }, { once: true });
      }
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
          if (type === 'webgl2') return createFakeWebGL2Context();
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
  doc.documentElement = createMockElement('html', doc);
  const win = {
    devicePixelRatio: 1,
    innerWidth,
    innerHeight,
    location: { pathname: '/', search: '', hash: '', href: 'http://127.0.0.1/' },
    history: { replaceState() {} },
    WebGL2RenderingContext: function MockWebGL2() {},
    matchMedia: () => ({ matches: false, addEventListener() {}, removeEventListener() {} }),
    addEventListener(type, fn, opts) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      winListeners.get(type).add(fn);
      if (opts?.signal) {
        opts.signal.addEventListener('abort', () => { winListeners.get(type)?.delete(fn); }, { once: true });
      }
    },
    removeEventListener(type, fn) { winListeners.get(type)?.delete(fn); },
    dispatchEvent(ev) {
      const evt = { preventDefault() {}, stopPropagation() {}, ...ev };
      for (const fn of [...(winListeners.get(evt.type) || [])]) fn(evt);
      return true;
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
  const restore = () => {
    globalThis.window = prevWin;
    globalThis.document = prevDoc;
    globalThis.requestAnimationFrame = prevRAF;
    globalThis.cancelAnimationFrame = prevCAF;
    globalThis.ResizeObserver = prevRO;
  };
  const rootEl = createMockElement('div', doc);
  doc.body.appendChild(rootEl);
  return { doc, win, rootEl, restore };
}

test('Host parity: native #popover-estate switcher slot renders above Constellation, dispatches clicks/keyboard, updates live, and omits chrome when empty', async () => {
  const env = createHarnessEnv();
  const base = createPreviewAdapter();
  const selected = [];
  let activeCollection = 'public';

  const makeSwitchers = () => [
    {
      id: 'public',
      label: 'Reference',
      count: 3,
      active: activeCollection === 'public',
      detail: 'Public reference repositories',
      onSelect() {
        selected.push('public');
        activeCollection = 'public';
        ws.setEstateSwitchers(makeSwitchers());
      },
    },
    {
      id: 'personal',
      label: 'My Repos',
      count: 12,
      active: activeCollection === 'personal',
      detail: 'Connected GitHub repositories',
      onSelect() {
        selected.push('personal');
        activeCollection = 'personal';
        ws.setEstateSwitchers(makeSwitchers());
      },
    },
  ];

  const ws = mountWorkspace({
    rootEl: env.rootEl,
    adapter: { ...base, surface: 'cloud_hosted' },
    estateSwitchers: makeSwitchers(),
  });

  try {
    await ws.booted;
    ws.openEstateMenu(true);
    const pop = env.rootEl.querySelector('#popover-estate');
    const seg = pop.querySelector('.dm-estate-switcher-seg');
    assert.ok(seg, 'estate switcher tablist renders when estateSwitchers is non-empty');
    assert.equal(seg.getAttribute('role'), 'tablist');
    assert.equal(seg.getAttribute('aria-label'), 'Workspace collections');

    // Switcher section sits directly after pop-header and right above Constellation section
    const sections = pop.children;
    const switcherSecIdx = sections.findIndex((n) => n.classList.contains('dm-estate-switcher-section'));
    const constellationSecIdx = sections.findIndex((n) => n.textContent.includes('All Workspaces (Constellation)'));
    assert.equal(switcherSecIdx, 1, 'switcher section sits at top of #popover-estate directly under header');
    if (constellationSecIdx >= 0) {
      assert.ok(switcherSecIdx < constellationSecIdx, 'switcher renders above All Workspaces (Constellation)');
    }

    const tabs = seg.querySelectorAll('.dm-estate-switcher-btn');
    assert.equal(tabs.length, 2);
    assert.equal(tabs[0].getAttribute('role'), 'tab');
    assert.equal(tabs[0].getAttribute('aria-selected'), 'true');
    assert.equal(tabs[1].getAttribute('aria-selected'), 'false');
    assert.equal(tabs[0].querySelector('.dm-estate-switcher-count')?.textContent, '3');
    assert.equal(tabs[1].querySelector('.dm-estate-switcher-count')?.textContent, '12');

    // Keyboard roving focus
    tabs[0].dispatchEvent({ type: 'keydown', key: 'ArrowRight' });
    assert.equal(env.doc.activeElement, tabs[1], 'ArrowRight moves focus to next collection tab');
    tabs[1].dispatchEvent({ type: 'keydown', key: 'Home' });
    assert.equal(env.doc.activeElement, tabs[0], 'Home moves focus to first collection tab');

    // Click updates collection and refreshes popover cleanly
    tabs[1].click();
    assert.deepEqual(selected, ['personal']);
    const refreshedTabs = pop.querySelectorAll('.dm-estate-switcher-btn');
    assert.equal(refreshedTabs[0].getAttribute('aria-selected'), 'false');
    assert.equal(refreshedTabs[1].getAttribute('aria-selected'), 'true');
    assert.ok(refreshedTabs[1].classList.contains('is-active'));

    // Clearing switchers removes extra DOM cleanly
    ws.setEstateSwitchers([]);
    assert.equal(pop.querySelector('.dm-estate-switcher-seg'), null, 'empty estateSwitchers renders nothing extra');
  } finally {
    ws.destroy();
    env.restore();
  }
});

test('Host parity: signed-out hosted surface shows #btn-host-menu with triggerLabel, primary sign_in at top, no local Settings modal, and transitions cleanly on sign-in', async () => {
  const env = createHarnessEnv();
  const base = createPreviewAdapter();
  const clicks = [];

  const ws = mountWorkspace({
    rootEl: env.rootEl,
    adapter: {
      ...base,
      surface: 'signed_out_preview',
      getHostIdentity: () => ({
        displayName: 'Darkmatter Preview',
        subtitle: 'Public reference workspaces',
        tierLabel: 'Preview',
        tierTone: 'local',
        signedIn: false,
        triggerLabel: 'Sign in',
      }),
    },
    hostMenuActions: [
      { id: 'sign_in', label: 'Continue with GitHub', detail: 'Inspect your repositories', tone: 'primary', onSelect: () => clicks.push('sign_in') },
      { id: 'watch_film', label: 'Watch film', onSelect: () => clicks.push('watch_film') },
      { id: 'run_locally', label: 'Run locally', onSelect: () => clicks.push('run_locally') },
    ],
  });

  try {
    await ws.booted;
    const btnHost = env.rootEl.querySelector('#btn-host-menu');
    const pop = env.rootEl.querySelector('#popover-host-menu');

    // 1. Signed-out hosted surface with sign_in shows #btn-host-menu + triggerLabel
    assert.equal(btnHost.classList.contains('hidden'), false, '#btn-host-menu is visible when sign_in host actions are provided');
    assert.equal(btnHost.classList.contains('has-trigger-label'), true, '#btn-host-menu carries has-trigger-label when signed out with triggerLabel');
    assert.equal(btnHost.querySelector('.dm-host-trigger-label')?.textContent, 'Sign in');
    assert.equal(btnHost.querySelector('#dm-user-avatar')?.getAttribute('data-avatar-mode'), 'local', 'signed-out avatar renders clean user icon SVG');

    // 2. Open popover: custom identity, subtitle, primary sign_in at top, NO local Desktop Settings button
    btnHost.click();
    assert.equal(pop.classList.contains('hidden'), false);
    assert.equal(pop.querySelector('.dm-account-pop-name')?.textContent, 'Darkmatter Preview');
    assert.equal(pop.querySelector('.dm-account-pop-sub')?.textContent, 'Public reference workspaces');
    assert.equal(pop.querySelector('[data-account-tier-pill]')?.textContent, 'Preview');
    assert.equal(pop.querySelector('[data-settings-action="open-workspace"]'), null, 'non-local surface without open_settings omits default local Settings button');

    const signInBtn = pop.querySelector('[data-host-action="sign_in"]');
    assert.ok(signInBtn, 'sign_in action renders in host popover');
    assert.ok(signInBtn.classList.contains('is-primary'), 'tone === primary applies is-primary class');
    const firstNavBtn = pop.querySelector('.host-menu-list .host-menu-item');
    assert.equal(firstNavBtn, signInBtn, 'Continue with GitHub sits cleanly at the top of host menu');
    signInBtn.click();
    assert.deepEqual(clicks, ['sign_in']);

    // 3. Sign in via setHostIdentity + setHostMenuActions: removes triggerLabel, renders avatar, Organizations, connect_repositories, and explicit open_settings
    ws.setHostIdentity({
      displayName: 'Ada Lovelace',
      handle: '@ada',
      subtitle: 'Connected GitHub account',
      avatarUrl: 'https://avatars.githubusercontent.com/u/42?v=4',
      tierLabel: 'Cloud',
      tierTone: 'pro',
      signedIn: true,
      triggerLabel: 'Sign in',
    });
    ws.setHostMenuActions([
      { id: 'open_settings', label: 'Workspace settings', detail: 'Hosted account & billing', onSelect: () => clicks.push('open_settings') },
      { id: 'connect_repositories', label: 'Connect repositories', detail: 'Manage GitHub access', onSelect: () => clicks.push('connect_repositories') },
      { id: 'switch_org:acme', label: 'Acme Corp', detail: 'Active org', active: true, onSelect: () => clicks.push('org:acme') },
      { id: 'switch_org:labs', label: 'Labs Inc', detail: 'Switch org', onSelect: () => clicks.push('org:labs') },
      { id: 'sign_out', label: 'Sign out', onSelect: () => clicks.push('sign_out') },
    ]);

    assert.equal(btnHost.classList.contains('has-trigger-label'), false, 'signed-in identity removes has-trigger-label');
    assert.equal(btnHost.querySelector('.dm-host-trigger-label'), null, 'signed-in identity removes trigger label span');
    assert.equal(btnHost.querySelector('.dm-user-avatar-img')?.src, 'https://avatars.githubusercontent.com/u/42?v=4');

    btnHost.click();
    assert.equal(pop.querySelector('.dm-account-pop-name')?.textContent, '@ada');
    assert.equal(pop.querySelector('.dm-account-pop-sub')?.textContent, 'Connected GitHub account');
    const tierPill = pop.querySelector('[data-account-tier-pill]');
    assert.equal(tierPill?.textContent, 'Cloud');
    assert.ok(tierPill?.classList.contains('is-pro'));

    const settingsBtn = pop.querySelector('[data-settings-action="open-workspace"]');
    assert.ok(settingsBtn, 'explicit open_settings renders Settings button on non-local surface');
    settingsBtn.click();
    assert.equal(clicks[clicks.length - 1], 'open_settings');
    assert.equal(env.rootEl.querySelector('#settings-backdrop').classList.contains('hidden'), true, 'hosted open_settings does not open local Desktop modal');

    btnHost.click();
    const connectBtn = pop.querySelector('[data-host-action="connect_repositories"]');
    assert.ok(connectBtn, 'connect_repositories is NOT dropped from extraManageActions');
    connectBtn.click();
    assert.equal(clicks[clicks.length - 1], 'connect_repositories');

    btnHost.click();
    const orgSection = pop.querySelector('[data-host-orgs-section="true"]');
    assert.ok(orgSection, 'Organizations section renders when switch_org:* actions are supplied');
    assert.ok(orgSection.textContent.includes('Organizations'));
    const acmeBtn = orgSection.querySelector('[data-host-action="switch_org:acme"]');
    const labsBtn = orgSection.querySelector('[data-host-action="switch_org:labs"]');
    assert.ok(acmeBtn?.classList.contains('is-active'));
    assert.equal(acmeBtn?.getAttribute('aria-current'), 'true');
    assert.ok(labsBtn && !labsBtn.classList.contains('is-active'));
    labsBtn.click();
    assert.equal(clicks[clicks.length - 1], 'org:labs');
  } finally {
    ws.destroy();
    env.restore();
  }
});

test('Host parity negative control: local_desktop preserves exact Local User defaults, zero extra estate switcher DOM, and no triggerLabel', async () => {
  const env = createHarnessEnv();
  const base = createPreviewAdapter();
  const ws = mountWorkspace({
    rootEl: env.rootEl,
    adapter: { ...base, surface: 'local_desktop' },
    hostIdentity: {
      displayName: 'Should Be Ignored On Local',
      subtitle: 'Should not override local default',
      signedIn: false,
      triggerLabel: 'Sign in',
    },
  });

  try {
    await ws.booted;
    const btnHost = env.rootEl.querySelector('#btn-host-menu');
    assert.equal(btnHost.classList.contains('hidden'), false);
    assert.equal(btnHost.classList.contains('has-trigger-label'), false, 'local Desktop never adds has-trigger-label');
    assert.equal(btnHost.querySelector('.dm-host-trigger-label'), null);

    btnHost.click();
    const pop = env.rootEl.querySelector('#popover-host-menu');
    assert.equal(pop.querySelector('.dm-account-pop-name')?.textContent, 'Local User');
    assert.equal(pop.querySelector('[data-account-tier-pill]')?.textContent, 'Local');
    assert.equal(pop.querySelector('.dm-account-pop-sub')?.textContent, 'Local workspace · No account required');
    assert.ok(pop.querySelector('[data-settings-action="open-workspace"]'), 'local Desktop retains default Settings button');

    ws.openEstateMenu(true);
    assert.equal(env.rootEl.querySelector('#popover-estate .dm-estate-switcher-seg'), null, 'local Desktop renders zero estate switcher chrome by default');
  } finally {
    ws.destroy();
    env.restore();
  }
});

test('Host parity: superstructure_controller forwards onAddRepositories, estateSwitchers, and hostIdentity across initialOptions, adapter hooks, setOptions, updateAdapterData, and handle methods', async () => {
  const env = createHarnessEnv();
  let addRepoClicks = 0;
  let switcherClicks = 0;
  const base = createPreviewAdapter({
    hostMenuActions: [
      { id: 'sign_in', label: 'Continue with GitHub', tone: 'primary', onSelect() {} },
    ],
  });
  const adapter = {
    ...base,
    surface: 'signed_out_preview',
    getEstateSwitchers: () => [
      { id: 'adapter-col', label: 'Curated', count: 4, active: true, onSelect: () => { switcherClicks += 1; } },
    ],
    getHostIdentity: () => ({
      displayName: 'Adapter Preview',
      subtitle: 'From adapter.getHostIdentity()',
      tierLabel: 'Preview',
      signedIn: false,
      triggerLabel: 'Sign in',
    }),
  };

  const ctrl = mountSuperstructure({
    rootEl: env.rootEl,
    adapter,
    initialOptions: {
      workspace: true,
      autoBoot: false,
      onAddRepositories: () => { addRepoClicks += 1; },
    },
  });

  try {
    assert.ok(ctrl.workspace, 'workspace surface mounted');
    await ctrl.workspace.booted;

    // 1. Adapter fallback + onAddRepositories forwarded on mount
    ctrl.workspace.openEstateMenu(true);
    const popEstate = env.rootEl.querySelector('#popover-estate');
    const addBtn = popEstate.querySelector('[data-workspace-action="add_repositories"]');
    assert.ok(addBtn, 'superstructure_controller forwards onAddRepositories to mountWorkspace');
    addBtn.click();
    assert.equal(addRepoClicks, 1);

    ctrl.workspace.openEstateMenu(true);
    const adapterTab = popEstate.querySelector('[data-estate-switcher="adapter-col"]');
    assert.ok(adapterTab, 'superstructure_controller forwards adapter.getEstateSwitchers()');
    adapterTab.click();
    assert.equal(switcherClicks, 1);

    const btnHost = env.rootEl.querySelector('#btn-host-menu');
    assert.equal(btnHost.classList.contains('has-trigger-label'), true);
    assert.equal(btnHost.querySelector('.dm-host-trigger-label')?.textContent, 'Sign in');

    // 2. setOptions updates estateSwitchers and hostIdentity dynamically
    ctrl.setOptions({
      estateSwitchers: [
        { id: 'opt-col', label: 'Org Fleet', count: 9, active: true, onSelect() {} },
      ],
      hostIdentity: {
        displayName: 'Grace Hopper',
        handle: '@grace',
        subtitle: 'Updated via setOptions',
        signedIn: true,
      },
    });
    assert.ok(popEstate.querySelector('[data-estate-switcher="opt-col"]'), 'setOptions forwards estateSwitchers');
    assert.equal(btnHost.classList.contains('has-trigger-label'), false, 'setOptions forwards hostIdentity');
    btnHost.click();
    assert.equal(env.rootEl.querySelector('#popover-host-menu .dm-account-pop-sub')?.textContent, 'Updated via setOptions');

    // 3. updateAdapterData + direct controller handle methods (setEstateSwitchers, setHostIdentity)
    ctrl.updateAdapterData({
      estateSwitchers: [
        { id: 'patch-col', label: 'Patched', count: 2, active: true, onSelect() {} },
      ],
      hostIdentity: {
        displayName: 'Patched Identity',
        subtitle: 'Updated via updateAdapterData',
        signedIn: false,
        triggerLabel: 'Join',
      },
    });
    ctrl.workspace.openEstateMenu(true);
    assert.ok(popEstate.querySelector('[data-estate-switcher="patch-col"]'), 'updateAdapterData forwards estateSwitchers');
    assert.equal(btnHost.querySelector('.dm-host-trigger-label')?.textContent, 'Join');

    ctrl.setEstateSwitchers([{ id: 'handle-col', label: 'Handle Direct', count: 5, active: true, onSelect() {} }]);
    assert.ok(popEstate.querySelector('[data-estate-switcher="handle-col"]'), 'controller.setEstateSwitchers updates workspace directly');

    ctrl.setHostIdentity({ displayName: 'Direct User', handle: '@direct', subtitle: 'Via handle', signedIn: true });
    assert.equal(btnHost.classList.contains('has-trigger-label'), false);
    btnHost.click();
    assert.equal(env.rootEl.querySelector('#popover-host-menu .dm-account-pop-name')?.textContent, '@direct');
  } finally {
    ctrl.unmount();
    env.restore();
  }
});

test('Host parity CSS, workstation_perf storage hygiene, and shared-frontend export audit contracts', () => {
  // 1. workstation_perf.js contains zero occurrences of localStorage
  assert.doesNotMatch(workstationPerfSrc, /\blocalStorage\b/, 'workstation_perf.js must contain zero occurrences of localStorage');
  assert.match(workstationPerfSrc, /zero persistent browser storage/, 'workstation_perf.js uses persistent browser storage phrasing');

  // 2. workspace.css defines desktop, light-theme, and mobile cascade rules for host parity hooks
  assert.match(workspaceCss, /\.dm-estate-switcher-seg\s*\{/);
  assert.match(workspaceCss, /\.dm-estate-switcher-btn\s*\{/);
  assert.match(workspaceCss, /\.workspace-app\[data-theme="light"\]\s+\.dm-estate-switcher-btn\.is-active\s*\{/);
  assert.match(workspaceCss, /\.workspace-app\s+\.host-menu-item\.is-primary\s*\{/);
  assert.match(workspaceCss, /\.dm-account-pop-sub\s*\{/);
  const desktopTriggerIdx = workspaceCss.indexOf('.pill-top-right .util-btn.user-avatar-btn.has-trigger-label');
  const mobileOverrideIdx = workspaceCss.indexOf('.workspace-app .pill-top-right .util-btn.user-avatar-btn.has-trigger-label');
  assert.ok(desktopTriggerIdx > 0, 'desktop has-trigger-label rule exists');
  assert.ok(mobileOverrideIdx > desktopTriggerIdx, 'mobile <= 680px override for has-trigger-label comes AFTER desktop rule in cascade order');
  assert.match(workspaceCss, /\.workspace-app\s+\.dm-host-trigger-label\s*\{\s*display:\s*none;\s*\}/, 'mobile hides .dm-host-trigger-label cleanly');
  assert.match(workspaceCss, /\.workspace-app\s+\.dm-estate-switcher-btn\s*\{[\s\S]*min-height:\s*44px;/, 'mobile estate switcher buttons meet >= 44px touch target');
  assert.equal(workspaceCss.includes('\u2014'), false, 'workspace.css remains free of em-dashes');

  // 3. All 17 allowlisted shared frontend files pass fail-closed export audit
  for (const fname of SHARED_FRONTEND_ALLOWLIST) {
    const content = fs.readFileSync(path.join(__dirname, fname), 'utf8');
    const res = auditSharedFrontendFile(fname, content);
    assert.equal(res.ok, true, `${fname} failed shared frontend audit: ${res.findings.join('; ')}`);
  }
});

test('Purchase flow box parity: GitHub Sign-In sits at top and Buy Darkmatter Pro sits at bottom in both workspace_shell and darkmatter-ui', async () => {
  // 1. workspace_shell Settings -> Darkmatter Pro & Billing DOM order and CTA copy
  const env = createHarnessEnv();
  const base = createPreviewAdapter();
  const ws = mountWorkspace({
    rootEl: env.rootEl,
    adapter: { ...base, surface: 'local_desktop' },
  });
  try {
    await ws.booted;
    ws.openSettings(true, 'billing');
    const proCard = env.rootEl.querySelector('[data-pro-panel="true"]');
    assert.ok(proCard, 'Darkmatter Pro billing panel mounted');
    const signInBtn = proCard.querySelector('[data-pro-action="sign-in"]');
    const planner = proCard.querySelector('[data-pro-planner="true"]');
    const checkoutBtn = proCard.querySelector('[data-pro-action="checkout"]');
    assert.ok(signInBtn && planner && checkoutBtn);
    assert.equal(checkoutBtn.textContent, 'Buy Darkmatter Pro \u2192');

    // Verify top-to-bottom DOM order inside proCard: auth row comes before planner, checkout is at bottom of planner
    const authRow = signInBtn.parentNode;
    const authIdx = proCard.children.indexOf(authRow);
    const plannerIdx = proCard.children.indexOf(planner);
    assert.ok(authIdx >= 0 && plannerIdx > authIdx, 'GitHub Sign-In row sits above the planner inside Darkmatter Pro card');
    assert.equal(planner.children[planner.children.length - 1], checkoutBtn.parentNode, 'Buy Darkmatter Pro CTA row sits at bottom of planner');
  } finally {
    ws.destroy();
    env.restore();
  }

  // 2. darkmatter-ui .dm-pro-modal DOM order: data-cloud-action="login" at top above status/stages, Buy Darkmatter Pro at bottom
  const uiSrc = fs.readFileSync(path.join(__dirname, '..', 'darkmatter-ui.js'), 'utf8');
  const upgradeStart = uiSrc.indexOf("if (state.cloudModalTab === 'upgrade')");
  const upgradeEnd = uiSrc.indexOf("else if (state.cloudModalTab === 'repos')", upgradeStart);
  assert.ok(upgradeStart > 0 && upgradeEnd > upgradeStart, 'located .dm-pro-modal upgrade tab');
  const upgradeSrc = uiSrc.slice(upgradeStart, upgradeEnd);
  const loginIdx = upgradeSrc.indexOf("setAttribute('data-cloud-action', 'login')");
  const statusIdx = upgradeSrc.indexOf("createEl(doc, 'div', 'dm-pro-status-row')");
  const stagesIdx = upgradeSrc.indexOf("setAttribute('data-pro-activation-stages', 'true')");
  const signupIdx = upgradeSrc.indexOf("setAttribute('data-cloud-action', 'signup')");
  assert.ok(loginIdx > 0 && statusIdx > loginIdx && stagesIdx > statusIdx && signupIdx > stagesIdx, 'darkmatter-ui .dm-pro-modal places GitHub Sign-In at top above status/stages and Buy Darkmatter Pro at bottom');
  assert.ok(upgradeSrc.includes("'Buy Darkmatter Pro \\u2192'"), 'darkmatter-ui .dm-pro-modal uses Buy Darkmatter Pro -> CTA label');
  assert.equal(upgradeSrc.includes('Get Darkmatter Pro'), false, 'legacy Get Darkmatter Pro label replaced');
});

test('Settings Build Number tracking works across local health metadata and hosted buildInfo forwarding, with one-click copy and browser lockup abort hygiene', async () => {
  // 1. Local server health-derived build readout in Settings sidebar footer and Account card
  const localEnv = createHarnessEnv();
  const base = createPreviewAdapter();
  const localAdapter = {
    ...base,
    surface: 'local_desktop',
    async fetchHealth() {
      return {
        status: 'ok',
        version: '5.2.0',
        build_commit: 'e2f6cbc8',
        build_time: '2026-12-26T04:00:00Z',
        air_gap_enforced: false,
      };
    },
  };
  const ws = mountWorkspace({ rootEl: localEnv.rootEl, adapter: localAdapter });
  try {
    await ws.booted;
    await new Promise((r) => setTimeout(r, 10));
    ws.openSettings(true, 'account');
    const sidebarBuild = localEnv.rootEl.querySelector('[data-settings-action="copy-build"]');
    const cardBuild = localEnv.rootEl.querySelector('[data-build-readout="true"]');
    const cardCopyBtn = localEnv.rootEl.querySelector('[data-settings-action="copy-build-card"]');
    assert.ok(sidebarBuild, 'Settings sidebar footer renders copyable build readout');
    assert.ok(cardBuild, 'Settings Account tab renders Build & Runtime readout');
    assert.equal(sidebarBuild.textContent, 'Darkmatter 5.2.0 · build e2f6cbc8');
    assert.equal(cardBuild.textContent, 'Darkmatter 5.2.0 · build e2f6cbc8');
    cardCopyBtn.click();
    assert.equal(cardCopyBtn.textContent, 'Copied');

    // Verify switching back to Galaxy aborts any in-flight repo requests cleanly
    let aborted = false;
    ws.store._secondaryAbortController = { abort() { aborted = true; } };
    ws.store.loading = true;
    ws.store.scaleMode = 'repo';
    ws.store.setScaleMode('galaxy');
    assert.equal(aborted, true, 'entering Galaxy view aborts in-flight repo requests');
    assert.equal(ws.store.loading, false, 'entering Galaxy clears stale loading state');
  } finally {
    ws.destroy();
    localEnv.restore();
  }

  // 2. Hosted superstructure_controller forwards buildInfo via initialOptions, setOptions, updateAdapterData, and setBuildInfo
  const hostedEnv = createHarnessEnv();
  const hostedAdapter = {
    ...createPreviewAdapter(),
    surface: 'cloud_hosted',
    getCapabilities: () => ({ surface: 'cloud_hosted', read_only: true }),
    getBuildInfo: () => ({ version: '5.2.0', build: 'rel-2026.12', uiCommit: '76e6875a' }),
  };
  const ctrl = mountSuperstructure({
    rootEl: hostedEnv.rootEl,
    adapter: hostedAdapter,
    initialOptions: { workspace: true, autoBoot: false },
  });
  try {
    await ctrl.workspace.booted;
    ctrl.workspace.openSettings(true, 'account');
    assert.equal(
      hostedEnv.rootEl.querySelector('[data-build-readout="true"]')?.textContent,
      'Darkmatter 5.2.0 · build rel-2026.12 · ui 76e6875a',
      'adapter.getBuildInfo() populates Settings Build readout',
    );
    ctrl.setOptions({ buildInfo: { build: 'hosted-42', uiCommit: 'abcd1234' } });
    assert.equal(
      hostedEnv.rootEl.querySelector('[data-build-readout="true"]')?.textContent,
      'Darkmatter · build hosted-42 · ui abcd1234',
      'setOptions({ buildInfo }) updates Settings Build readout dynamically',
    );
    ctrl.setBuildInfo({ version: '5.2.1', build: 'hosted-43', uiCommit: 'ef567890' });
    assert.equal(
      hostedEnv.rootEl.querySelector('[data-build-readout="true"]')?.textContent,
      'Darkmatter 5.2.1 · build hosted-43 · ui ef567890',
      'controller.setBuildInfo updates Settings Build readout directly',
    );
  } finally {
    ctrl.unmount();
    hostedEnv.restore();
  }
});
