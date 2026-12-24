import test from 'node:test';
import assert from 'node:assert/strict';

import { mountSuperstructure } from './superstructure_controller.js';

function deferred() {
  let resolve;
  let reject;
  const promise = new Promise((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function createMockDOM() {
  class MockClassList {
    constructor() { this._set = new Set(); }
    _sync(s) { this._set = new Set(String(s || '').split(/\s+/).filter(Boolean)); }
    toString() { return [...this._set].join(' '); }
    add(...xs) { for (const x of xs) if (x) this._set.add(x); }
    remove(...xs) { for (const x of xs) this._set.delete(x); }
    toggle(x, force) {
      const has = this._set.has(x);
      const next = force !== undefined ? Boolean(force) : !has;
      if (next) this._set.add(x); else this._set.delete(x);
      return next;
    }
    contains(x) { return this._set.has(x); }
  }

  class MockNode {
    constructor(tagName, ownerDocument) {
      this.tagName = String(tagName || 'DIV').toUpperCase();
      this.ownerDocument = ownerDocument;
      this.id = '';
      this.hidden = false;
      this.disabled = false;
      this.tabIndex = -1;
      this.value = '';
      this.type = '';
      this.href = '';
      this.placeholder = '';
      this.title = '';
      this.style = {};
      this.dataset = {};
      this.attributes = new Map();
      this.children = [];
      this.parentNode = null;
      this.scrollTop = 0;
      this._textContent = '';
      this._listeners = new Map();
      this.classList = new MockClassList();
      this.width = 1280;
      this.height = 780;
    }
    get className() { return this.classList.toString(); }
    set className(val) { this.classList._sync(val); }
    get firstChild() { return this.children[0] || null; }
    get textContent() {
      if (this.children.length === 0) return this._textContent;
      return this._textContent + this.children.map((c) => c.textContent).join('');
    }
    set textContent(val) { this.children = []; this._textContent = String(val ?? ''); }
    appendChild(child) { if (!child) return child; child.parentNode = this; this.children.push(child); return child; }
    removeChild(child) {
      const idx = this.children.indexOf(child);
      if (idx >= 0) { this.children.splice(idx, 1); child.parentNode = null; }
      return child;
    }
    remove() { if (this.parentNode) this.parentNode.removeChild(this); }
    contains(node) { return node === this || this.children.some((c) => c.contains?.(node)); }
    setAttribute(k, v) { this.attributes.set(k, String(v)); }
    getAttribute(k) { return this.attributes.has(k) ? this.attributes.get(k) : null; }
    removeAttribute(k) { this.attributes.delete(k); }
    addEventListener(type, fn, opts) {
      if (!this._listeners.has(type)) this._listeners.set(type, new Set());
      const entry = { fn, opts };
      this._listeners.get(type).add(entry);
      if (opts?.signal) opts.signal.addEventListener('abort', () => this._listeners.get(type)?.delete(entry), { once: true });
    }
    removeEventListener(type, fn) {
      const s = this._listeners.get(type);
      if (!s) return;
      for (const e of s) if (e.fn === fn) s.delete(e);
    }
    dispatchEvent(ev) {
      const s = this._listeners.get(ev.type);
      if (!s) return true;
      for (const e of [...s]) e.fn(ev);
      return true;
    }
    click() { this.dispatchEvent({ type: 'click', target: this, stopPropagation() {}, preventDefault() {} }); }
    focus() { this.ownerDocument.activeElement = this; }
    getBoundingClientRect() { return { left: 0, top: 0, right: 1280, bottom: 780, width: 1280, height: 780 }; }
    querySelector(sel) {
      if (sel.startsWith('#')) return this._find((n) => n.id === sel.slice(1));
      if (sel.startsWith('.')) return this._find((n) => n.classList.contains(sel.slice(1)));
      return null;
    }
    _find(pred) {
      for (const c of this.children) {
        if (pred(c)) return c;
        const hit = c._find?.(pred);
        if (hit) return hit;
      }
      return null;
    }
    getContext(kind) {
      if (kind === '2d') {
        return {
          save() {}, restore() {}, setTransform() {}, clearRect() {},
          fillRect() {}, beginPath() {}, arc() {}, fill() {}, stroke() {},
          moveTo() {}, lineTo() {}, closePath() {}, rect() {}, fillText() {},
          measureText(s) { return { width: String(s || '').length * 7 }; },
        };
      }
      return null;
    }
  }

  const winListeners = new Map();
  const win = {
    devicePixelRatio: 1,
    location: { pathname: '/', search: '', hash: '', href: 'http://127.0.0.1/' },
    history: {
      replaceState(_s, _t, url) {
        const parsed = new URL(String(url), 'http://127.0.0.1/');
        win.location.pathname = parsed.pathname;
        win.location.search = parsed.search;
        win.location.hash = parsed.hash;
        win.location.href = parsed.href;
      },
    },
    addEventListener(type, fn, opts) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      const entry = { fn };
      winListeners.get(type).add(entry);
      if (opts?.signal) opts.signal.addEventListener('abort', () => winListeners.get(type)?.delete(entry), { once: true });
    },
    removeEventListener(type, fn) {
      const s = winListeners.get(type);
      if (!s) return;
      for (const e of s) if (e.fn === fn) s.delete(e);
    },
    matchMedia() { return { matches: false, addEventListener() {} }; },
  };
  const doc = {
    defaultView: win,
    activeElement: null,
    documentElement: null,
    createElement(tag) { return new MockNode(tag, doc); },
    createTextNode(txt) { const n = new MockNode('#text', doc); n._textContent = String(txt ?? ''); return n; },
    addEventListener() {},
    removeEventListener() {},
  };
  doc.documentElement = new MockNode('HTML', doc);
  const rootEl = new MockNode('DIV', doc);
  rootEl.id = 'dm-app';
  return { doc, win, rootEl };
}

function makeMesh(repoId, rev, compIds) {
  return {
    repository: repoId,
    repo_scope: repoId,
    default_branch: 'main',
    generated_at: '2026-12-21T12:00:00Z',
    revision: { sha: rev, short_sha: rev.slice(0, 7) },
    anchor: { is_shallow: false, governed_commit_count: 5 },
    components: compIds.map((cid) => ({
      id: cid,
      canonical_id: `${repoId}::codebase_component::${cid}`,
      name: cid,
      layer: 'domain',
      language: 'js',
      file_count: 2,
      source_bytes: 1000,
    })),
    edges: [],
  };
}

function createRaceAdapter({ repos = ['repo-alpha', 'repo-beta', 'repo-gamma'], reopenHandler, meshHandler } = {}) {
  const meshCalls = [];
  return {
    meshCalls,
    id: 'race_test_adapter',
    surface: 'local_desktop',
    getCapabilities: () => ({ surface: 'local_desktop', label: 'Local Desktop', shortLabel: 'Local' }),
    async fetchHealth() { return { ok: true, mode: 'local', amnion_enabled: false }; },
    async fetchRepositories() { return { repositories: repos.map((id) => ({ id, name: id, label: id })) }; },
    async fetchCodebaseHistory({ repoId }) {
      return { pinned_head_sha: `${repoId}-head`, overview_samples: [] };
    },
    async fetchCodebaseMesh({ repoId, rev, signal }) {
      meshCalls.push({ repoId, rev });
      if (meshHandler) return meshHandler({ repoId, rev, signal });
      const actualRev = rev && rev !== 'HEAD' ? rev : '0000000000000000000000000000000000000000';
      return makeMesh(repoId || 'repo-alpha', actualRev, ['src/a', 'src/b', 'src/c']);
    },
    async fetchCodebaseMetrics() { return { code_graph: { modules: [] } }; },
    async fetchGovernanceScene({ repoId }) {
      return {
        schema_version: 'darkmatter.scene.v1',
        source: { repository_name: repoId || 'repo-alpha', branch: 'main', observed_head_sha: 'f'.repeat(40), coverage: 'observed' },
        entities: [],
        edges: [],
        events: [],
        event_streams: [],
        collections: [],
        findings: [],
      };
    },
    async fetchEcosystem() {
      return { repositories: repos.map((id) => ({ id, name: id })), edges: [] };
    },
    async fetchSupervisoryReentry() { return null; },
    investigations: {
      mode: 'local_durable',
      async list() { return []; },
      async reopen(id, opts) { return reopenHandler(id, opts); },
    },
  };
}

test('investigation reopen race on SAME repository keeps B selected (revision, ribbon, focus) when A resolves late', async () => {
  const { doc, win, rootEl } = createMockDOM();
  const defA = deferred();
  const defB = deferred();
  const revA = 'aaaa1111aaaa1111aaaa1111aaaa1111aaaa1111';
  const revB = 'bbbb2222bbbb2222bbbb2222bbbb2222bbbb2222';
  const cidA = 'repo-alpha::codebase_component::src/a';
  const cidB = 'repo-alpha::codebase_component::src/b';

  const adapter = createRaceAdapter({
    reopenHandler: (id) => (id === 'inv-a' ? defA.promise : defB.promise),
  });

  const handle = mountSuperstructure({
    rootEl,
    adapter,
    initialOptions: { autoBoot: true, syncUrlHash: true, workspace: false, repo: 'repo-alpha' },
  });
  try {
    await new Promise((r) => setTimeout(r, 20));
    assert.equal(typeof handle.diagnostics.reopenInvestigation, 'function', 'diagnostics exposes reopenInvestigation');

    const pA = handle.diagnostics.reopenInvestigation('inv-a');
    const pB = handle.diagnostics.reopenInvestigation('inv-b');

    // B resolves first
    defB.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-b',
        title: 'Investigation B',
        repository: 'repo-alpha',
        rev: revB,
        selected_canonical_id: cidB,
        expr: { op: 'entity', ids: [cidB] },
      },
    });
    await pB;

    const focusTarget = rootEl.querySelector('#dm-2d-canvas');
    focusTarget.focus();

    assert.equal(handle.getStateSnapshot().selectedRepoId, 'repo-alpha');
    assert.equal(handle.getStateSnapshot().codebaseRev, revB);
    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation.investigation_id, 'inv-b');
    assert.equal(handle.getStateSnapshot().selectedCanonicalId, cidB);
    assert.equal(win.location.hash, '#inv=inv-b');

    // Now stale A resolves late!
    defA.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-a',
        title: 'Investigation A',
        repository: 'repo-alpha',
        rev: revA,
        selected_canonical_id: cidA,
        expr: { op: 'entity', ids: [cidA] },
      },
    });
    await pA;

    assert.equal(handle.getStateSnapshot().selectedRepoId, 'repo-alpha', 'B repo preserved');
    assert.equal(handle.getStateSnapshot().codebaseRev, revB, 'B revision preserved when A resolves late');
    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation.investigation_id, 'inv-b', 'B remains active investigation');
    assert.match(handle.diagnostics.getReasoningState().investigationVerification.label, /bbbb222/, 'B ribbon verification badge preserved');
    assert.deepEqual(handle.diagnostics.getReasoningState().expr, { op: 'entity', ids: [cidB] }, 'B ribbon query preserved');
    assert.equal(handle.getStateSnapshot().selectedCanonicalId, cidB, 'B selected focus entity preserved');
    assert.equal(doc.activeElement, focusTarget, 'DOM focus preserved');
    assert.equal(win.location.hash, '#inv=inv-b', 'URL hash remains pinned to B');
  } finally {
    handle.unmount();
  }
});

test('investigation reopen race across DIFFERENT repositories (including mid-switchRepository overtake) keeps B repository, revision, ribbon, and focus', async () => {
  const { win, rootEl } = createMockDOM();
  const defA = deferred();
  const defB = deferred();
  const slowMeshA = deferred();
  const revA = '1111aaaa1111aaaa1111aaaa1111aaaa1111aaaa';
  const revB = '2222bbbb2222bbbb2222bbbb2222bbbb2222bbbb';
  const cidA = 'repo-alpha::codebase_component::src/a';
  const cidB = 'repo-beta::codebase_component::src/b';

  let blockAlphaMesh = false;
  const adapter = createRaceAdapter({
    reopenHandler: (id) => (id === 'inv-a' ? defA.promise : defB.promise),
    meshHandler: async ({ repoId, rev }) => {
      if (blockAlphaMesh && repoId === 'repo-alpha' && rev === revA) {
        return slowMeshA.promise;
      }
      const actualRev = rev && rev !== 'HEAD' ? rev : '0000000000000000000000000000000000000000';
      return makeMesh(repoId || 'repo-gamma', actualRev, ['src/a', 'src/b']);
    },
  });

  const handle = mountSuperstructure({
    rootEl,
    adapter,
    initialOptions: { autoBoot: true, syncUrlHash: true, workspace: false, repo: 'repo-gamma' },
  });
  try {
    await new Promise((r) => setTimeout(r, 20));
    blockAlphaMesh = true;

    // A starts first and resolves its reopen RPC BEFORE B, entering switchRepository('repo-alpha')
    const pA = handle.diagnostics.reopenInvestigation('inv-a');
    defA.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-a',
        title: 'Alpha Inv',
        repository: 'repo-alpha',
        rev: revA,
        selected_canonical_id: cidA,
        expr: { op: 'entity', ids: [cidA] },
      },
    });
    await new Promise((r) => setTimeout(r, 10));

    // While A is mid-switchRepository('repo-alpha'), user reopens B ('repo-beta')
    const pB = handle.diagnostics.reopenInvestigation('inv-b');
    defB.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-b',
        title: 'Beta Inv',
        repository: 'repo-beta',
        rev: revB,
        selected_canonical_id: cidB,
        expr: { op: 'entity', ids: [cidB] },
      },
    });
    await pB;

    // Now A's slow repo-alpha mesh resolves AFTER B finished!
    slowMeshA.resolve(makeMesh('repo-alpha', revA, ['src/a']));
    await pA;

    assert.equal(handle.getStateSnapshot().selectedRepoId, 'repo-beta', 'B repository retained after mid-switch race');
    assert.equal(handle.getStateSnapshot().codebaseRev, revB, 'B revision retained after mid-switch race');
    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation.investigation_id, 'inv-b', 'B investigation retained');
    assert.match(handle.diagnostics.getReasoningState().investigationVerification.label, /2222bbb/, 'B verification badge retained');
    assert.equal(handle.getStateSnapshot().selectedCanonicalId, cidB, 'B focus selection retained');
    // Also verify case where A's reopen RPC itself resolves AFTER B finishes on a different repo
    const defA2 = deferred();
    const defB2 = deferred();
    let secondPair = false;
    const origReopen = adapter.investigations.reopen;
    adapter.investigations.reopen = (id) => {
      if (!secondPair) return origReopen(id);
      return id === 'inv-a2' ? defA2.promise : defB2.promise;
    };
    secondPair = true;
    const meshCallsBeforePair2 = adapter.meshCalls.length;
    const pA2 = handle.diagnostics.reopenInvestigation('inv-a2');
    const pB2 = handle.diagnostics.reopenInvestigation('inv-b2');

    defB2.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-b2',
        title: 'Gamma Inv',
        repository: 'repo-gamma',
        rev: revB,
        selected_canonical_id: 'repo-gamma::codebase_component::src/b',
        expr: { op: 'entity', ids: ['repo-gamma::codebase_component::src/b'] },
      },
    });
    await pB2;
    const meshCallsAfterB2 = adapter.meshCalls.length;

    defA2.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-a2',
        title: 'Late Alpha Inv',
        repository: 'repo-alpha',
        rev: revA,
        expr: { op: 'entity', ids: [cidA] },
      },
    });
    await pA2;

    assert.equal(handle.getStateSnapshot().selectedRepoId, 'repo-gamma', 'B2 repository retained when A2 reopen resolves late');
    assert.equal(adapter.meshCalls.slice(meshCallsAfterB2).some((c) => c.repoId === 'repo-alpha'), false, 'late A2 never triggers repo-alpha mesh fetch');
    assert.ok(adapter.meshCalls.length > meshCallsBeforePair2);
    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation.investigation_id, 'inv-b2');
  } finally {
    handle.unmount();
  }
});

test('stale error or 403 from A after B succeeds NEVER clobbers B ribbon status, verification pill, or state', async () => {
  const { rootEl } = createMockDOM();
  const defA = deferred();
  const defB = deferred();
  const revB = '3333cccc3333cccc3333cccc3333cccc3333cccc';
  const cidB = 'repo-beta::codebase_component::src/b';

  const adapter = createRaceAdapter({
    reopenHandler: (id) => (id === 'inv-a' ? defA.promise : defB.promise),
  });
  const handle = mountSuperstructure({
    rootEl,
    adapter,
    initialOptions: { autoBoot: true, syncUrlHash: true, workspace: false, repo: 'repo-beta' },
  });
  try {
    await new Promise((r) => setTimeout(r, 20));
    const pA = handle.diagnostics.reopenInvestigation('inv-a');
    const pB = handle.diagnostics.reopenInvestigation('inv-b');

    defB.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-b',
        title: 'Good B',
        repository: 'repo-beta',
        rev: revB,
        selected_canonical_id: cidB,
        expr: { op: 'entity', ids: [cidB] },
      },
    });
    await pB;

    // A rejects AFTER B succeeded
    defA.reject(new Error('network exploded for stale A'));
    await pA;

    const rrStatus = rootEl.querySelector('#dm-rr-status');
    assert.equal(rrStatus.hidden, true, 'stale error from A must NOT show error banner over B');
    assert.equal(rrStatus.textContent, '', 'stale error text from A must NOT clobber ribbon status');
    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation.investigation_id, 'inv-b');
    assert.match(handle.diagnostics.getReasoningState().investigationVerification.label, /3333ccc/);

    // Also test stale 403 unauthorized_repo from A2 after B2 succeeds
    const defA2 = deferred();
    const defB2 = deferred();
    adapter.investigations.reopen = (id) => (id === 'inv-a2' ? defA2.promise : defB2.promise);
    const pA2 = handle.diagnostics.reopenInvestigation('inv-a2');
    const pB2 = handle.diagnostics.reopenInvestigation('inv-b2');
    defB2.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-b2',
        title: 'Good B2',
        repository: 'repo-beta',
        rev: revB,
        selected_canonical_id: cidB,
        expr: { op: 'entity', ids: [cidB] },
      },
    });
    await pB2;
    defA2.resolve({ status: 403, code: 'unauthorized_repo', reproduction_status: 'unauthorized_repo' });
    await pA2;

    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation.investigation_id, 'inv-b2');
    assert.match(handle.diagnostics.getReasoningState().investigationVerification.label, /3333ccc/, 'stale 403 from A2 must NOT overwrite B2 badge with Unauthorized Repo');
  } finally {
    handle.unmount();
  }
});

test('explicit navigation away before A resolves cancels A and preserves the navigated destination', async () => {
  const { rootEl } = createMockDOM();
  const defA = deferred();
  const revA = '4444dddd4444dddd4444dddd4444dddd4444dddd';

  const adapter = createRaceAdapter({
    reopenHandler: () => defA.promise,
  });
  const handle = mountSuperstructure({
    rootEl,
    adapter,
    initialOptions: { autoBoot: true, syncUrlHash: true, workspace: false, repo: 'repo-alpha' },
  });
  try {
    await new Promise((r) => setTimeout(r, 20));
    const pA = handle.diagnostics.reopenInvestigation('inv-a');

    // User explicitly navigates to repo-gamma before A resolves
    await handle.setRepository('repo-gamma');
    assert.equal(handle.getStateSnapshot().selectedRepoId, 'repo-gamma');

    defA.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-a',
        title: 'Stale A',
        repository: 'repo-alpha',
        rev: revA,
        expr: { op: 'entity', ids: ['repo-alpha::codebase_component::src/a'] },
      },
    });
    await pA;

    assert.equal(handle.getStateSnapshot().selectedRepoId, 'repo-gamma', 'navigated repo-gamma must NOT be overwritten by stale A');
    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation, null, 'stale A must NOT become active investigation');

    // Also test switching perspective away before A2 resolves
    const defA2 = deferred();
    adapter.investigations.reopen = () => defA2.promise;
    const pA2 = handle.diagnostics.reopenInvestigation('inv-a2');
    await handle.diagnostics.setPerspective('governance');
    assert.equal(handle.getStateSnapshot().perspective, 'governance');
    defA2.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-a2',
        title: 'Stale A2',
        repository: 'repo-alpha',
        rev: revA,
        expr: { op: 'entity', ids: ['repo-alpha::codebase_component::src/a'] },
      },
    });
    await pA2;
    assert.equal(handle.getStateSnapshot().perspective, 'governance', 'perspective navigation preserved');
    assert.equal(handle.getStateSnapshot().selectedRepoId, 'repo-gamma', 'stale A2 must NOT switch repo after perspective navigation');
    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation, null);
  } finally {
    handle.unmount();
  }
});

test('removal of A access (repo authorization removed or clearProtectedState) prevents A from restoring unauthorized repo', async () => {
  const { rootEl } = createMockDOM();
  const defA = deferred();
  const defA2 = deferred();
  const revA = '5555eeee5555eeee5555eeee5555eeee5555eeee';

  let callNum = 0;
  const adapter = createRaceAdapter({
    repos: ['repo-alpha', 'repo-beta'],
    reopenHandler: () => (++callNum === 1 ? defA.promise : defA2.promise),
  });
  const handle = mountSuperstructure({
    rootEl,
    adapter,
    initialOptions: { autoBoot: true, syncUrlHash: true, workspace: false, repo: 'repo-beta' },
  });
  try {
    await new Promise((r) => setTimeout(r, 20));

    // Case 1: repo-alpha removed from authorized repositories while A reopen is in flight
    const pA = handle.diagnostics.reopenInvestigation('inv-a');
    handle.updateAdapterData({ repositories: [{ id: 'repo-beta', name: 'repo-beta' }] });
    const meshCallsBefore = adapter.meshCalls.length;

    defA.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-a',
        title: 'Revoked Alpha Inv',
        repository: 'repo-alpha',
        rev: revA,
        expr: { op: 'entity', ids: ['repo-alpha::codebase_component::src/a'] },
      },
    });
    await pA;

    assert.equal(handle.getStateSnapshot().selectedRepoId, 'repo-beta', 'must NOT switch to revoked repo-alpha');
    assert.equal(adapter.meshCalls.slice(meshCallsBefore).some((c) => c.repoId === 'repo-alpha'), false, 'must NOT fetch revoked repo-alpha mesh');
    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation, null, 'must NOT activate unauthorized investigation');
    assert.equal(handle.diagnostics.getReasoningState().investigationVerification?.label, 'Unauthorized Repo');

    // Case 2: clearProtectedState (sign-out/revocation) while reopen is in flight
    const pA2 = handle.diagnostics.reopenInvestigation('inv-a2');
    await handle.clearProtectedState({ reason: 'access_revoked' });

    defA2.resolve({
      reproduced: true,
      verified_exact_match: true,
      investigation: {
        investigation_id: 'inv-a2',
        title: 'After Signout',
        repository: 'repo-beta',
        rev: revA,
        expr: { op: 'entity', ids: ['repo-beta::codebase_component::src/b'] },
      },
    });
    await pA2;

    assert.equal(handle.getStateSnapshot().selectedRepoId, '', 'cleared state must NOT be repopulated by in-flight reopen');
    assert.equal(handle.diagnostics.getReasoningState().activeInvestigation, null);
  } finally {
    handle.unmount();
  }
});
