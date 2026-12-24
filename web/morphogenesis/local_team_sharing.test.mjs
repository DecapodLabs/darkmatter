import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { createLocalTeamSharing, createDesktopSuperstructureLifecycle } from './renderer.js';
import { createLocalHttpAdapter } from './local_http_adapter.js';
import {
  createSharedAccessControllerState,
  evaluateLocalTeamSharingBanner,
  evaluateObserverBanner,
  mountWorkspace,
} from './workspace_shell.js';
import { createPreviewAdapter } from './preview_adapter.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

class Node extends EventTarget {
  constructor(tag) {
    super();
    this.tag = tag;
    this.textContent = '';
    this.children = [];
    this.open = false;
    this.hidden = false;
    this.attributes = new Map();
  }
  setAttribute(name, value) { this.attributes.set(name, String(value)); }
  getAttribute(name) { return this.attributes.has(name) ? this.attributes.get(name) : null; }
  removeAttribute(name) { this.attributes.delete(name); delete this[name]; }
  append(...children) { this.children.push(...children); }
  appendChild(child) { this.append(child); return child; }
  focus(options) { this.focusOptions = options; }
  showModal() { this.open = true; }
  close() {
    this.open = false;
    this.dispatchEvent(new Event('close'));
  }
  remove() { this.removed = true; }
  find(predicate) {
    if (predicate(this)) return this;
    return this.children.map(child => child.find(predicate)).find(Boolean);
  }
}

const expectedURL = 'https://decapodlabs.ai/darkmatter/#feature=team-sharing';
const onlineHealth = { status: 'ok', air_gap_enforced: false };
const finishPolicyCheck = () => new Promise(setImmediate);

test('local team sharing is initially closed, labels local source accurately, and restores focus on dismiss and Escape', () => {
  const body = new Node('body');
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) });
  const dialog = body.find(node => node.id === 'dm-local-team-sharing');
  const title = body.find(node => node.id === 'dm-team-sharing-title');
  const sourceBadge = body.find(node => node.id === 'dm-team-sharing-source');
  const learn = body.find(node => node.id === 'dm-team-sharing-learn');
  const sample = body.find(node => node.attributes.has('data-team-sharing-sample'));
  assert.equal(dialog.open, false);
  assert.equal(dialog.attributes.get('aria-labelledby'), title.id);
  assert.equal(sourceBadge.textContent, 'Local workspace · Not shared');
  assert.equal(learn.tag, 'summary');
  assert.ok(sample);
  const sampleText = sample.children.map(c => c.textContent).join(' ');
  assert.match(sampleText, /Two engineers and their agents review the same repository/i);
  assert.match(sampleText, /UTC for imported timestamps/i);
  assert.match(sampleText, /Revision B/i);

  const trigger = new Node('button');
  disclosure.open(trigger, { context: 'proof', sourceLabel: 'Local checkout · Not shared' });
  assert.equal(dialog.open, true);
  assert.equal(dialog.attributes.get('data-team-sharing-context'), 'proof');
  assert.deepEqual(title.focusOptions, { preventScroll: true });
  body.find(node => node.id === 'dm-team-sharing-dismiss').dispatchEvent(new Event('click'));
  assert.equal(dialog.open, false);
  assert.deepEqual(trigger.focusOptions, { preventScroll: true });

  // Escape key also closes cleanly and restores focus without letting keys leak
  const escTrigger = new Node('button');
  disclosure.open(escTrigger, { context: 'decision' });
  assert.equal(dialog.open, true);
  let propagated = true;
  let prevented = false;
  const escEv = new Event('keydown');
  escEv.key = 'Escape';
  escEv.stopPropagation = () => { propagated = false; };
  escEv.preventDefault = () => { prevented = true; };
  dialog.dispatchEvent(escEv);
  assert.equal(propagated, false);
  assert.equal(prevented, true);
  assert.equal(dialog.open, false);
  assert.deepEqual(escTrigger.focusOptions, { preventScroll: true });

  disclosure.destroy();
  assert.equal(dialog.removed, true);
});

test('only one online activation carries the fixed feature-only URL after loopback policy allows it', async () => {
  const body = new Node('body');
  const requests = [];
  const adapter = createLocalHttpAdapter({ fetchImpl: async (path, options) => {
    requests.push({ path, method: options.method || 'GET' });
    return { ok: true, json: async () => onlineHealth };
  } });
  const parsed = new URL(adapter.getTeamSharingInformationURL());
  assert.equal(parsed.origin + parsed.pathname, 'https://decapodlabs.ai/darkmatter/');
  assert.equal(parsed.search, '', 'URL must carry zero query parameters (no repo, path, account, token, or task)');
  assert.equal(parsed.hash, '#feature=team-sharing', 'URL must carry only the fixed feature identifier');

  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) }, adapter);
  const link = body.find(node => node.id === 'dm-team-sharing-online');
  assert.equal(link.href, undefined);
  assert.equal(link.hidden, true);
  assert.equal(link.target, '_blank');
  assert.equal(link.rel, 'noopener noreferrer');
  assert.deepEqual(requests, []);
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
  disclosure.open(new Node('button'));
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
  await finishPolicyCheck();
  assert.deepEqual(requests, [{ path: '/api/v1/health', method: 'GET' }]);
  assert.equal(link.href, expectedURL);
  assert.equal(link.hidden, false);
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), true);
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
});

test('offline browser views the synthetic example with zero network calls and zero sign-in prompts', async () => {
  const body = new Node('body');
  let fetchCalls = 0;
  const adapter = createLocalHttpAdapter({
    fetchImpl: async () => {
      fetchCalls += 1;
      return { ok: true, json: async () => onlineHealth };
    },
  });
  const doc = {
    body,
    defaultView: { navigator: { onLine: false } },
    createElement: tag => new Node(tag),
  };
  const disclosure = createLocalTeamSharing(doc, adapter);
  disclosure.open(new Node('button'));
  await finishPolicyCheck();
  assert.equal(fetchCalls, 0, 'offline browser must make zero network calls');
  const link = body.find(node => node.id === 'dm-team-sharing-online');
  const offlineNote = body.find(node => node.id === 'dm-team-sharing-offline');
  assert.equal(link.hidden, true);
  assert.equal(link.href, undefined);
  assert.equal(offlineNote.hidden, false);
  assert.ok(body.find(node => node.attributes.has('data-team-sharing-sample')));
});

test('restricted and unavailable local network policy leave the example available', async () => {
  for (const response of [
    async () => ({ status: 'ok', air_gap_enforced: true }),
    async () => ({ ...onlineHealth, remote_view_enabled: true }),
    async () => ({ status: 'ok' }),
    async () => { throw new Error('Health unavailable'); },
  ]) {
    const body = new Node('body');
    const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) }, {
      getTeamSharingInformationURL: () => expectedURL,
      fetchHealth: response,
    });
    disclosure.open(new Node('button'));
    await finishPolicyCheck();
    const link = body.find(node => node.id === 'dm-team-sharing-online');
    assert.equal(link.hidden, true);
    assert.equal(link.href, undefined);
    assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
    assert.ok(body.find(node => node.attributes.has('data-team-sharing-sample')));
  }
});

test('a late policy response cannot enable a subsequently opened disclosure', async () => {
  const body = new Node('body');
  const pending = [];
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) }, {
    getTeamSharingInformationURL: () => expectedURL,
    fetchHealth: ({ signal }) => new Promise(resolve => pending.push({ signal, resolve })),
  });
  const dialog = body.find(node => node.id === 'dm-local-team-sharing');
  const link = body.find(node => node.id === 'dm-team-sharing-online');
  disclosure.open(new Node('button'));
  dialog.close();
  assert.equal(pending[0].signal.aborted, true);
  disclosure.open(new Node('button'));
  pending[0].resolve(onlineHealth);
  await finishPolicyCheck();
  assert.equal(link.hidden, true);
  assert.equal(link.href, undefined);
  pending[1].resolve(onlineHealth);
  await finishPolicyCheck();
  assert.equal(link.hidden, false);
  assert.equal(link.href, expectedURL);
});

test('paid-feature information stays inside Learn more and resets closed on every local opening', () => {
  const body = new Node('body');
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) });
  const dialog = body.find(node => node.id === 'dm-local-team-sharing');
  const details = body.find(node => node.tag === 'details');
  const paidDetail = details.find(node => node.id === 'dm-team-sharing-paid-detail');
  assert.equal(paidDetail.textContent, 'Personal work is free. With Darkmatter Pro, you pay for access to your team’s hosted workspace.');
  assert.equal(dialog.children.some(node => node.textContent.includes('Darkmatter Pro')), false);

  const trigger = new Node('button');
  disclosure.open(trigger);
  assert.equal(details.open, false);
  details.open = true;
  dialog.close();
  disclosure.open(trigger);
  assert.equal(details.open, false);
});

test('loading, shared workspace, and active #58 Observer banner prevent local disclosure opening, and theme scopes the dialog', () => {
  const body = new Node('body');
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) });
  const dialog = body.find(node => node.id === 'dm-local-team-sharing');
  const trigger = new Node('button');
  let loading = true;
  let workspaceSource = 'local';
  let observerActive = false;
  trigger.closest = () => ({
    querySelector: (sel) => {
      if (sel.includes('#loading-veil')) return loading ? {} : null;
      if (sel.includes('#observer-access-banner')) return observerActive ? {} : null;
      return null;
    },
    getAttribute: (attr) => (attr === 'data-workspace-source' ? workspaceSource : 'light'),
  });

  disclosure.open(trigger);
  assert.equal(dialog.open, false, 'loading prevents disclosure');

  loading = false;
  workspaceSource = 'shared';
  disclosure.open(trigger);
  assert.equal(dialog.open, false, 'existing shared workspace prevents local disclosure');

  workspaceSource = 'local';
  observerActive = true;
  disclosure.open(trigger);
  assert.equal(dialog.open, false, '#58 Observer banner prevents local disclosure');

  observerActive = false;
  disclosure.open(trigger);
  assert.equal(dialog.open, true);
  assert.equal(dialog.attributes.get('data-theme'), 'light');
});

test('the local sample remains available when the host does not offer outbound navigation', () => {
  for (const adapter of [undefined, { getTeamSharingInformationURL: () => null }]) {
    const body = new Node('body');
    const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) }, adapter);
    disclosure.open(new Node('button'));
    assert.ok(body.find(node => node.attributes.has('data-team-sharing-sample')));
    assert.equal(body.find(node => node.id === 'dm-team-sharing-online'), undefined);
  }
});

test('#25 & #58: evaluateLocalTeamSharingBanner labels local workspaces accurately and suppresses on shared workspaces and Observers', () => {
  // Signed-out or signed-in local workspace shows compact banner with honest source label
  const localSignedIn = evaluateLocalTeamSharingBanner({
    surface: 'local_desktop',
    repoBackend: 'local',
    verifiedEnrolled: false,
    accessState: createSharedAccessControllerState({
      repository: 'example-org/local-repo',
      account: 'alice',
      source: 'local',
      role: 'none',
      roleVerified: false,
    }),
    dismissed: false,
    loading: false,
    hasHandler: true,
  });
  assert.equal(localSignedIn.visible, true);
  assert.equal(localSignedIn.workspaceSource, 'local');
  assert.equal(localSignedIn.sourceLabel, 'Local checkout · Not shared');
  assert.match(localSignedIn.text, /stay on this machine/i);
  assert.equal(localSignedIn.actionLabel, 'Share with team');

  // Existing shared workspace (enrolled / darkmatter backend / shared source) suppresses local sharing banner
  const sharedContributor = evaluateLocalTeamSharingBanner({
    surface: 'local_desktop',
    repoBackend: 'darkmatter',
    verifiedEnrolled: true,
    accessState: createSharedAccessControllerState({
      repository: 'example-org/shared-repo',
      account: 'alice',
      source: 'shared',
      role: 'contributor',
      roleVerified: true,
    }),
    hasHandler: true,
  });
  assert.equal(sharedContributor.visible, false);
  assert.equal(sharedContributor.workspaceSource, 'shared');
  assert.equal(sharedContributor.suppressedReason, 'shared_workspace');

  // #58 read-only Observer on shared workspace suppresses local sharing banner while Observer banner stays visible
  const observerState = createSharedAccessControllerState({
    repository: 'example-org/shared-repo',
    organization: 'example-org',
    account: 'alice',
    source: 'shared',
    role: 'observer',
    roleVerified: true,
  });
  assert.equal(evaluateObserverBanner(observerState).visible, true);
  const observerView = evaluateLocalTeamSharingBanner({
    surface: 'local_desktop',
    repoBackend: 'darkmatter',
    verifiedEnrolled: true,
    accessState: observerState,
    hasHandler: true,
  });
  assert.equal(observerView.visible, false);
  assert.equal(observerView.suppressedReason, 'observer_banner_active');

  // Hosted web, loading, or dismissed also suppress local banner
  assert.equal(evaluateLocalTeamSharingBanner({ surface: 'hosted_web', hasHandler: true }).visible, false);
  assert.equal(evaluateLocalTeamSharingBanner({ surface: 'local_desktop', loading: true, hasHandler: true }).visible, false);
  assert.equal(evaluateLocalTeamSharingBanner({ surface: 'local_desktop', dismissed: true, hasHandler: true }).visible, false);
});

test('#25 static audit: zero U+2014 em-dashes, narrow-viewport and reduced-motion CSS, and zero outbound URLs in renderer/shell', () => {
  const rendererSrc = fs.readFileSync(path.join(__dirname, 'renderer.js'), 'utf8');
  const shellSrc = fs.readFileSync(path.join(__dirname, 'workspace_shell.js'), 'utf8');
  const ctrlSrc = fs.readFileSync(path.join(__dirname, 'superstructure_controller.js'), 'utf8');
  const cssSrc = fs.readFileSync(path.join(__dirname, 'workspace.css'), 'utf8');
  const adapterSrc = fs.readFileSync(path.join(__dirname, 'local_http_adapter.js'), 'utf8');

  assert.equal(/https?:\/\//i.test(rendererSrc), false, 'renderer.js must never contain outbound URLs');
  assert.equal(rendererSrc.includes('\u2014'), false, 'zero U+2014 em-dashes in renderer.js');
  assert.equal(ctrlSrc.includes('\u2014'), false, 'zero U+2014 em-dashes in superstructure_controller.js');
  assert.ok(adapterSrc.includes("return 'https://decapodlabs.ai/darkmatter/#feature=team-sharing';"));

  assert.match(shellSrc, /id: 'local-team-sharing-banner'/);
  assert.match(shellSrc, /evaluateLocalTeamSharingBanner/);
  assert.match(cssSrc, /\.workspace-app \.local-team-sharing-banner/);
  assert.match(cssSrc, /min-block-size:\s*44px/);
  assert.match(cssSrc, /@media \(max-width: 680px\)[\s\S]*\.workspace-app \.local-team-sharing-banner/);
  assert.match(cssSrc, /@media \(prefers-reduced-motion: reduce\)[\s\S]*\.workspace-app \.local-team-sharing-banner/);
});

test('#25 & #58 mounted workspace: compact banner, contextual governance action, shared workspace & Observer withdrawal, and focus preservation', async () => {
  const byId = new Map();
  class Elem extends EventTarget {
    constructor(tag, ownerDocument) {
      super();
      this.tagName = String(tag || 'div').toUpperCase();
      this.tag = String(tag || 'div').toLowerCase();
      this.ownerDocument = ownerDocument;
      this._id = '';
      this.className = '';
      this.dataset = {};
      this.style = {};
      this.attributes = new Map();
      this.children = [];
      this.childNodes = this.children;
      this.parentNode = null;
      this.hidden = false;
      this.disabled = false;
      this.open = false;
      this.tabIndex = -1;
      this.value = '';
      this.title = '';
      this.type = '';
      this._text = '';
      this.classList = {
        add: (...cls) => {
          const s = new Set(this.className.split(/\s+/).filter(Boolean));
          cls.forEach(c => s.add(c));
          this.className = [...s].join(' ');
        },
        remove: (...cls) => {
          const s = new Set(this.className.split(/\s+/).filter(Boolean));
          cls.forEach(c => s.delete(c));
          this.className = [...s].join(' ');
        },
        toggle: (c, force) => {
          const s = new Set(this.className.split(/\s+/).filter(Boolean));
          const next = force === undefined ? !s.has(c) : Boolean(force);
          if (next) s.add(c); else s.delete(c);
          this.className = [...s].join(' ');
          return next;
        },
        contains: (c) => this.className.split(/\s+/).includes(c),
      };
    }
    get id() { return this._id; }
    set id(v) {
      this._id = String(v || '');
      if (this._id) byId.set(this._id, this);
    }
    get firstChild() { return this.children[0] || null; }
    get isConnected() { return Boolean(this.parentNode); }
    set textContent(v) { this._text = String(v ?? ''); this.children.length = 0; }
    get textContent() {
      if (this.children.length === 0) return this._text;
      return this._text + this.children.map(c => c.textContent).join(' ');
    }
    append(...nodes) { for (const n of nodes) this.appendChild(n); }
    appendChild(child) {
      if (!child) return child;
      child.parentNode = this;
      this.children.push(child);
      if (child.id) byId.set(child.id, child);
      return child;
    }
    removeChild(child) {
      const i = this.children.indexOf(child);
      if (i >= 0) { this.children.splice(i, 1); child.parentNode = null; }
      return child;
    }
    remove() {
      if (this.parentNode) this.parentNode.removeChild(this);
      this.removed = true;
    }
    replaceChildren(...nodes) {
      for (const c of this.children) c.parentNode = null;
      this.children.length = 0;
      this._text = '';
      for (const n of nodes) this.appendChild(n);
    }
    setAttribute(k, v) {
      const s = String(v);
      this.attributes.set(k, s);
      if (k === 'id') this.id = s;
      if (k === 'class') this.className = s;
    }
    getAttribute(k) { return this.attributes.has(k) ? this.attributes.get(k) : null; }
    removeAttribute(k) { this.attributes.delete(k); }
    showModal() { this.open = true; }
    close() { this.open = false; this.dispatchEvent(new Event('close')); }
    focus(opts) { this.focusOptions = opts; if (this.ownerDocument) this.ownerDocument.activeElement = this; }
    blur() {}
    click() {
      const ev = new Event('click', { cancelable: true });
      ev.stopPropagation = () => {};
      this.dispatchEvent(ev);
    }
    contains(target) {
      if (target === this) return true;
      return this.children.some(c => typeof c.contains === 'function' && c.contains(target));
    }
    closest(sel) {
      const parts = sel.split(',').map(s => s.trim());
      let cur = this;
      while (cur) {
        for (const p of parts) {
          if (p.startsWith('.') && cur.classList?.contains(p.slice(1))) return cur;
          if (p.startsWith('#') && cur.id === p.slice(1)) return cur;
        }
        cur = cur.parentNode;
      }
      return null;
    }
    getBoundingClientRect() { return { left: 0, top: 0, width: 1200, height: 800, right: 1200, bottom: 800 }; }
    getContext() { return null; }
    querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
    querySelectorAll(sel) {
      const out = [];
      const matches = (n) => {
        if (sel === '#loading-veil:not(.hidden)') return n.id === 'loading-veil' && !n.classList.contains('hidden');
        if (sel === '#observer-access-banner:not(.hidden)') return n.id === 'observer-access-banner' && !n.classList.contains('hidden');
        if (sel.startsWith('#')) return n.id === sel.slice(1);
        if (sel.startsWith('.')) return n.classList.contains(sel.slice(1));
        const m = sel.match(/^\[([^=\]]+)(?:="([^"]*)")?\]$/);
        if (m) {
          const val = n.getAttribute(m[1]);
          return m[2] === undefined ? val !== null : val === m[2];
        }
        return false;
      };
      const walk = (node) => {
        for (const c of node.children || []) {
          if (matches(c)) out.push(c);
          walk(c);
        }
      };
      walk(this);
      return out;
    }
  }

  const winListeners = new Map();
  const win = {
    innerWidth: 1280,
    innerHeight: 800,
    devicePixelRatio: 1,
    navigator: { onLine: false },
    location: { pathname: '/', search: '', hash: '', href: 'http://127.0.0.1/' },
    history: { replaceState() {} },
    matchMedia: () => ({ matches: false, addEventListener() {}, removeEventListener() {} }),
    requestAnimationFrame: () => 0,
    cancelAnimationFrame() {},
    addEventListener(type, fn, opts) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      const entry = { fn, opts };
      winListeners.get(type).add(entry);
      if (opts?.signal) opts.signal.addEventListener('abort', () => winListeners.get(type)?.delete(entry), { once: true });
    },
    removeEventListener(type, fn) {
      for (const e of winListeners.get(type) || []) if (e.fn === fn) winListeners.get(type).delete(e);
    },
    dispatchEvent(ev) {
      for (const e of [...(winListeners.get(ev.type) || [])]) e.fn(ev);
      return true;
    },
  };
  const doc = {
    defaultView: win,
    readyState: 'complete',
    activeElement: null,
    createElement(tag) { return new Elem(tag, doc); },
    createElementNS(_ns, tag) { return new Elem(tag, doc); },
    createTextNode(t) { return { textContent: String(t), children: [] }; },
    getElementById(id) { return byId.get(id) || null; },
    addEventListener() {},
    removeEventListener() {},
  };
  doc.documentElement = new Elem('html', doc);
  doc.body = new Elem('body', doc);
  const rootEl = new Elem('div', doc);
  doc.body.appendChild(rootEl);

  const prevDoc = globalThis.document;
  const prevWin = globalThis.window;
  globalThis.document = doc;
  globalThis.window = win;
  try {
    const baseAdapter = createPreviewAdapter();
    const adapter = {
      ...baseAdapter,
      surface: 'local_desktop',
      getTeamSharingInformationURL: () => expectedURL,
      fetchHealth: async () => assert.fail('offline mounted workspace must not fetch health when navigator.onLine is false'),
    };
    const disclosure = createLocalTeamSharing(doc, adapter);
    const initialRepoId = (await adapter.fetchRepositories()).repositories[0].id;
    const app = mountWorkspace({
      rootEl,
      adapter,
      initialRepoId,
      onLocalTeamSharing: disclosure.open,
    });
    try {
      await app.booted;
      const banner = rootEl.querySelector('#local-team-sharing-banner');
      assert.ok(banner);
      assert.equal(banner.classList.contains('hidden'), false, 'compact local banner visible on local workspace');
      assert.match(banner.textContent, /Local checkout · Not shared/);
      assert.match(banner.textContent, /stay on this machine/i);

      // Open explanation from compact banner while offline; local work stays intact and focus returns on dismiss
      const shareBtn = banner.querySelector('[data-local-team-sharing="workspace"]');
      assert.ok(shareBtn);
      const repoBefore = app.store.repoKey;
      shareBtn.click();
      const dialog = doc.getElementById('dm-local-team-sharing');
      assert.equal(dialog.open, true);
      assert.equal(doc.getElementById('dm-team-sharing-online').hidden, true, 'offline browser hides outbound link');
      assert.equal(doc.getElementById('dm-team-sharing-offline').hidden, false);
      doc.getElementById('dm-team-sharing-dismiss').click();
      assert.equal(dialog.open, false);
      assert.equal(doc.activeElement, shareBtn, 'focus returns to banner trigger on dismissal');
      assert.equal(app.store.repoKey, repoBefore, 'local repository selection preserved intact');

      // Transition to #58 read-only Observer on a shared workspace: local banner hides, Observer banner appears
      app.reconcileSharedAccess({
        repository: 'example-org/shared-repo',
        organization: 'example-org',
        account: 'alice',
        source: 'shared',
        role: 'observer',
        roleVerified: true,
      });
      assert.equal(banner.classList.contains('hidden'), true, 'local banner suppressed when #58 Observer banner is active');
      const obsBanner = rootEl.querySelector('#observer-access-banner');
      assert.equal(obsBanner.classList.contains('hidden'), false, '#58 Observer banner stays active');
      assert.equal(rootEl.querySelector('.workspace-app').getAttribute('data-workspace-source'), 'shared');

      // Transition to existing shared Contributor workspace: both Observer and local sharing banners stay hidden
      app.reconcileSharedAccess({
        repository: 'example-org/shared-repo',
        organization: 'example-org',
        account: 'alice',
        source: 'shared',
        role: 'contributor',
        roleVerified: true,
      });
      assert.equal(banner.classList.contains('hidden'), true, 'local banner suppressed on existing shared workspace');
      assert.equal(obsBanner.classList.contains('hidden'), true);

      // Return to local workspace: banner returns and dismiss button closes banner while preserving local work
      app.reconcileSharedAccess({
        repository: initialRepoId,
        organization: '',
        account: '',
        source: 'local',
        role: 'none',
        roleVerified: false,
      });
      assert.equal(banner.classList.contains('hidden'), false, 'local banner restores for local workspace');
      banner.querySelector('[data-local-sharing-dismiss="true"]').click();
      assert.equal(banner.classList.contains('hidden'), true, 'dismissing banner hides only the banner');
      assert.equal(app.store.repoKey, repoBefore, 'local work remains intact after banner dismissal');
    } finally {
      app.destroy();
      disclosure.destroy();
    }
  } finally {
    globalThis.document = prevDoc;
    globalThis.window = prevWin;
  }
});

test('#25 bfcache lifecycle: createDesktopSuperstructureLifecycle tears down and restores one local sharing dialog with zero leaks', async () => {
  const body = new Node('body');
  const dmApp = new Node('div');
  dmApp.id = 'dm-app';
  body.appendChild(dmApp);
  const winListeners = new Map();
  const win = {
    location: { pathname: '/', search: '', hash: '', href: 'http://127.0.0.1/' },
    history: { replaceState() {} },
    addEventListener(t, fn) { if (!winListeners.has(t)) winListeners.set(t, new Set()); winListeners.get(t).add(fn); },
    removeEventListener(t, fn) { winListeners.get(t)?.delete(fn); },
    dispatchEvent(ev) { for (const fn of [...(winListeners.get(ev.type) || [])]) fn(ev); },
  };
  const doc = {
    body,
    documentElement: new Node('html'),
    defaultView: win,
    createElement: (tag) => new Node(tag),
    getElementById: (id) => (id === 'dm-app' ? dmApp : body.find(n => n.id === id) || null),
  };
  let seenOptions = null;
  const lifecycle = createDesktopSuperstructureLifecycle({
    doc,
    win,
    createAdapter: () => ({
      getTeamSharingInformationURL: () => expectedURL,
      getHostMenuActions: () => [],
      fetchHealth: async () => onlineHealth,
      fetchRepositories: async () => ({ repositories: [{ id: 'local-a' }] }),
    }),
    mount: ({ initialOptions }) => {
      seenOptions = initialOptions;
      return {
        diagnostics: {},
        getStateSnapshot: () => ({ selectedRepoId: 'local-a', surface: 'local_desktop' }),
        unmount() {},
      };
    },
  });
  lifecycle.boot();
  assert.equal(typeof seenOptions.onLocalTeamSharing, 'function');
  assert.ok(seenOptions.hostMenuActions.some(a => a.id === 'local-team-sharing'));
  assert.equal(body.children.filter(c => c.id === 'dm-local-team-sharing' && !c.removed).length, 1);

  // bfcache freeze removes dialog cleanly
  win.dispatchEvent({ type: 'pagehide', persisted: true });
  assert.equal(body.children.filter(c => c.id === 'dm-local-team-sharing' && !c.removed).length, 0);

  // bfcache restore recreates exactly one fresh dialog
  win.dispatchEvent({ type: 'pageshow', persisted: true });
  await lifecycle.whenIdle();
  assert.equal(body.children.filter(c => c.id === 'dm-local-team-sharing' && !c.removed).length, 1);

  lifecycle.dispose();
  assert.equal(body.children.filter(c => c.id === 'dm-local-team-sharing' && !c.removed).length, 0);
});
