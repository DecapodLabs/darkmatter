import test from 'node:test';
import assert from 'node:assert/strict';
import { WorkspaceStore } from './workspace_substrate.js';
import { mountWorkspace } from './workspace_shell.js';

function createMiniDom() {
  const byId = new Map();
  class Elem {
    constructor(tag) {
      this.tagName = String(tag || 'div').toUpperCase();
      this.id = '';
      this.className = '';
      this.dataset = {};
      this.style = {};
      this.attributes = {};
      this.children = [];
      this.childNodes = this.children;
      this.parentNode = null;
      this.listeners = new Map();
      this._text = '';
      this.hidden = false;
      this.disabled = false;
      this.value = '';
      this.title = '';
      this.tabIndex = 0;
      this.classList = {
        add: (...cls) => {
          const set = new Set(this.className.split(/\s+/).filter(Boolean));
          cls.forEach((c) => set.add(c));
          this.className = [...set].join(' ');
        },
        remove: (...cls) => {
          const set = new Set(this.className.split(/\s+/).filter(Boolean));
          cls.forEach((c) => set.delete(c));
          this.className = [...set].join(' ');
        },
        toggle: (c, force) => {
          const set = new Set(this.className.split(/\s+/).filter(Boolean));
          const shouldAdd = force === undefined ? !set.has(c) : Boolean(force);
          if (shouldAdd) set.add(c); else set.delete(c);
          this.className = [...set].join(' ');
          return shouldAdd;
        },
        contains: (c) => this.className.split(/\s+/).includes(c),
      };
    }
    set textContent(v) {
      this._text = String(v ?? '');
      this.children.length = 0;
    }
    get textContent() {
      if (this.children.length === 0) return this._text;
      return this._text + this.children.map((c) => c.textContent).join(' ');
    }
    appendChild(child) {
      if (!child) return child;
      child.parentNode = this;
      this.children.push(child);
      if (child.id) byId.set(child.id, child);
      return child;
    }
    removeChild(child) {
      const idx = this.children.indexOf(child);
      if (idx >= 0) this.children.splice(idx, 1);
      return child;
    }
    replaceChildren(...nodes) {
      this.children.length = 0;
      this._text = '';
      for (const n of nodes) this.appendChild(n);
    }
    setAttribute(k, v) {
      this.attributes[k] = String(v);
      if (k === 'id') {
        this.id = String(v);
        byId.set(this.id, this);
      }
      if (k === 'class') this.className = String(v);
    }
    getAttribute(k) { return this.attributes[k] ?? null; }
    removeAttribute(k) { delete this.attributes[k]; }
    addEventListener(type, fn) {
      if (!this.listeners.has(type)) this.listeners.set(type, []);
      this.listeners.get(type).push(fn);
    }
    removeEventListener(type, fn) {
      const list = this.listeners.get(type);
      if (!list) return;
      const idx = list.indexOf(fn);
      if (idx >= 0) list.splice(idx, 1);
    }
    dispatchEvent(ev) {
      const list = this.listeners.get(ev.type) || [];
      for (const fn of [...list]) fn(ev);
      return true;
    }
    click() { this.dispatchEvent({ type: 'click', target: this, currentTarget: this, preventDefault() {}, stopPropagation() {} }); }
    focus() {}
    blur() {}
    getBoundingClientRect() { return { left: 0, top: 0, width: 1200, height: 800, right: 1200, bottom: 800 }; }
    querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
    querySelectorAll(sel) {
      const out = [];
      const walk = (n) => {
        for (const c of n.children || []) {
          if (matches(c, sel)) out.push(c);
          walk(c);
        }
      };
      walk(this);
      return out;
    }
    closest() { return null; }
  }
  function matches(node, sel) {
    if (sel.startsWith('#')) return node.id === sel.slice(1);
    if (sel.startsWith('.')) return node.classList.contains(sel.slice(1));
    const attrMatch = sel.match(/^\[([^=\]]+)="([^"]+)"\]$/);
    if (attrMatch) {
      const [, k, v] = attrMatch;
      if (k.startsWith('data-')) {
        const camel = k.slice(5).replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
        return String(node.dataset[camel] ?? '') === v || node.getAttribute(k) === v;
      }
      return node.getAttribute(k) === v;
    }
    return false;
  }
  const body = new Elem('body');
  const root = new Elem('div');
  body.appendChild(root);
  const doc = {
    body,
    documentElement: new Elem('html'),
    activeElement: body,
    createElement: (tag) => { const e = new Elem(tag); e.ownerDocument = doc; return e; },
    createElementNS: (_ns, tag) => { const e = new Elem(tag); e.ownerDocument = doc; return e; },
    createTextNode: (t) => ({ textContent: String(t), children: [] }),
    getElementById: (id) => {
      if (byId.has(id)) return byId.get(id);
      const found = body.querySelector(`#${id}`);
      if (found) byId.set(id, found);
      return found;
    },
    addEventListener() {},
    removeEventListener() {},
    querySelector: (s) => body.querySelector(s),
    querySelectorAll: (s) => body.querySelectorAll(s),
  };
  root.ownerDocument = doc;
  body.ownerDocument = doc;
  let chooseFolderCalls = 0;
  const win = {
    document: doc,
    location: { href: 'http://127.0.0.1:3000/', origin: 'http://127.0.0.1:3000', pathname: '/', search: '', hash: '' },
    history: { replaceState() {}, pushState() {} },
    innerWidth: 1440,
    innerHeight: 900,
    devicePixelRatio: 1,
    addEventListener() {},
    removeEventListener() {},
    requestAnimationFrame: (cb) => { const id = setTimeout(() => cb(Date.now()), 0); return id; },
    cancelAnimationFrame: (id) => clearTimeout(id),
    matchMedia: () => ({ matches: false, addEventListener() {}, removeEventListener() {} }),
    webkit: {
      messageHandlers: {
        chooseProjectFolder: {
          postMessage() { chooseFolderCalls++; },
        },
      },
    },
    console: { log() {}, warn() {}, error() {} },
  };
  doc.defaultView = win;
  return { root, doc, win, getChooseFolderCalls: () => chooseFolderCalls };
}

test('#102 WorkspaceStore retains discovery metadata from repositories and ecosystem responses', async () => {
  const report = {
    status: 'unreadable_root',
    scanned_paths: ['/synthetic/projects'],
    issues: [{ scope: 'root', code: 'permission_denied', path: '/synthetic/projects', message: 'Permission denied reading /synthetic/projects' }],
    summary: 'Project directory could not be read: /synthetic/projects',
    recovery: {
      read_only: true,
      auto_initialize: false,
      auto_upload: false,
      explicit_repo_cmd: 'darkmatter --repo "/path/to/project"',
    },
  };
  const store = new WorkspaceStore({
    initialView: 'galaxy',
    adapter: {
      fetchRepositories: async () => ({ repositories: [], discovery: report }),
      fetchEcosystem: async () => ({ repositories: [], discovery: report }),
    },
  });
  let emitted = null;
  store.subscribe((_snap, ev) => { if (ev?.type === 'estate_loaded') emitted = ev; });
  await store.loadEstate();
  assert.equal(store.discovery.status, 'unreadable_root');
  assert.equal(emitted.discovery.status, 'unreadable_root');
  assert.deepEqual(store.discovery.scanned_paths, ['/synthetic/projects']);
});

test('#102 workspace shell distinguishes missing_root, unreadable_root, empty, and partial_error with Choose folder and --repo recovery', async () => {
  const cases = [
    {
      status: 'missing_root',
      repos: [],
      expectedBadge: 'MISSING DIRECTORY',
      summary: 'Default projects directory does not exist: /synthetic/missing',
    },
    {
      status: 'unreadable_root',
      repos: [],
      expectedBadge: 'UNREADABLE DIRECTORY',
      summary: 'Permission denied reading /synthetic/locked',
    },
    {
      status: 'empty',
      repos: [],
      expectedBadge: 'EMPTY FOLDER',
      summary: 'No repositories found in /synthetic/empty',
    },
    {
      status: 'partial_error',
      repos: [{ repo_key: 'synth/ok-repo', repository: 'synth/ok-repo', name: 'ok-repo' }],
      expectedBadge: 'PARTIAL DISCOVERY',
      summary: 'Found 1 repository; 1 entry unreadable',
    },
  ];

  for (const tc of cases) {
    const dom = createMiniDom();
    const discovery = {
      status: tc.status,
      scanned_paths: ['/synthetic/scan-root'],
      issues: tc.status === 'empty' ? [] : [{ scope: 'entry', code: 'permission_denied', path: '/synthetic/scan-root/broken', message: 'Cannot read /synthetic/scan-root/broken' }],
      summary: tc.summary,
      recovery: {
        read_only: true,
        auto_initialize: false,
        auto_upload: false,
        explicit_repo_cmd: 'darkmatter --repo "/path/to/project"',
      },
    };
    const api = mountWorkspace({
      rootEl: dom.root,
      adapter: {
        surface: 'local_desktop',
        fetchRepositories: async () => ({ repositories: tc.repos, discovery }),
        fetchEcosystem: async () => ({ repositories: tc.repos, discovery }),
      },
    });
    await api.booted;
    const banner = dom.doc.getElementById('capability-banner');
    assert.ok(banner, `capability-banner exists for ${tc.status}`);
    assert.equal(banner.classList.contains('hidden'), false, `banner visible for ${tc.status}`);
    assert.equal(banner.dataset.discoveryStatus, tc.status);
    assert.ok(banner.textContent.includes(tc.expectedBadge), `badge matches for ${tc.status}: ${banner.textContent}`);
    assert.ok(banner.textContent.includes('/synthetic/scan-root'), `scanned path shown for ${tc.status}`);
    assert.ok(banner.textContent.includes('darkmatter --repo'), `CLI --repo recovery shown for ${tc.status}`);
    const chooseBtn = banner.querySelector('[data-discovery-action="choose-folder"]');
    assert.ok(chooseBtn, `Choose folder button rendered for ${tc.status}`);
    chooseBtn.click();
    assert.equal(dom.getChooseFolderCalls(), 1, `Choose folder invokes native picker for ${tc.status}`);
    api.unmount?.();
  }
});
