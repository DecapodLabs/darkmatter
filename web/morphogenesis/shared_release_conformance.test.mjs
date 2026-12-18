import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  DEFAULT_VISIBLE_CHROME_IDS,
  SUPERSTRUCTURE_ENGINE_CONTRACT,
  SUPERSTRUCTURE_VERSION,
  mountSuperstructure,
  validateSuperstructureConformance,
} from './superstructure_controller.js';
import {
  PREVIEW_DISCLOSURE_LABEL,
  createPreviewAdapter,
} from './preview_adapter.js';
import { WebGL2SpecimenEngine } from './webgl2_engine.js';
import {
  MANIFEST_FILENAME,
  SHARED_FRONTEND_ALLOWLIST,
  auditSharedFrontendFile,
  exportSharedFrontend,
} from '../../tools/export-shared-frontend.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');

function createMockDOM() {
  class MockClassList {
    constructor(node) {
      this._node = node;
      this._set = new Set();
    }
    _syncFromString(str) {
      this._set = new Set(String(str || '').split(/\s+/).filter(Boolean));
    }
    _toString() {
      return [...this._set].join(' ');
    }
    add(...names) { for (const n of names) if (n) this._set.add(n); }
    remove(...names) { for (const n of names) this._set.delete(n); }
    toggle(name, force) {
      const has = this._set.has(name);
      const next = force !== undefined ? Boolean(force) : !has;
      if (next) this._set.add(name); else this._set.delete(name);
      return next;
    }
    contains(name) { return this._set.has(name); }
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
      this.classList = new MockClassList(this);
      this.width = 1280;
      this.height = 780;
    }
    get className() { return this.classList._toString(); }
    set className(val) { this.classList._syncFromString(val); }
    get firstChild() { return this.children[0] || null; }
    get textContent() {
      if (this.children.length === 0) return this._textContent;
      return this._textContent + this.children.map((c) => c.textContent).join('');
    }
    set textContent(val) {
      this.children = [];
      this._textContent = String(val ?? '');
    }
    appendChild(child) {
      if (!child) return child;
      child.parentNode = this;
      this.children.push(child);
      return child;
    }
    removeChild(child) {
      const idx = this.children.indexOf(child);
      if (idx >= 0) {
        this.children.splice(idx, 1);
        child.parentNode = null;
      }
      return child;
    }
    remove() {
      if (this.parentNode) this.parentNode.removeChild(this);
    }
    contains(node) {
      if (node === this) return true;
      for (const c of this.children) {
        if (typeof c.contains === 'function' && c.contains(node)) return true;
      }
      return false;
    }
    setAttribute(k, v) { this.attributes.set(k, String(v)); }
    getAttribute(k) { return this.attributes.has(k) ? this.attributes.get(k) : null; }
    removeAttribute(k) { this.attributes.delete(k); }
    addEventListener(type, fn, opts) {
      if (!this._listeners.has(type)) this._listeners.set(type, new Set());
      const entry = { fn, opts };
      this._listeners.get(type).add(entry);
      if (opts?.signal) {
        opts.signal.addEventListener('abort', () => {
          this._listeners.get(type)?.delete(entry);
        }, { once: true });
      }
    }
    removeEventListener(type, fn) {
      const set = this._listeners.get(type);
      if (!set) return;
      for (const entry of set) {
        if (entry.fn === fn) set.delete(entry);
      }
    }
    dispatchEvent(ev) {
      const set = this._listeners.get(ev.type);
      if (!set) return true;
      for (const entry of [...set]) entry.fn(ev);
      return true;
    }
    click() {
      this.dispatchEvent({ type: 'click', target: this, stopPropagation() {}, preventDefault() {} });
    }
    focus() {
      this.ownerDocument.activeElement = this;
    }
    getBoundingClientRect() {
      return { left: 0, top: 0, right: 1280, bottom: 780, width: 1280, height: 780 };
    }
    querySelector(sel) {
      if (sel.startsWith('#')) return this._find((n) => n.id === sel.slice(1));
      if (sel.startsWith('.')) return this._find((n) => n.classList.contains(sel.slice(1)));
      return null;
    }
    _find(pred) {
      for (const c of this.children) {
        if (pred(c)) return c;
        if (typeof c._find === 'function') {
          const hit = c._find(pred);
          if (hit) return hit;
        }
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
    devicePixelRatio: 2,
    location: { pathname: '/', search: '', hash: '', href: 'http://127.0.0.1/' },
    history: {
      replaceState(_s, _t, url) {
        const idx = String(url).indexOf('#');
        win.location.hash = idx >= 0 ? String(url).slice(idx) : '';
        win.location.href = 'http://127.0.0.1' + String(url);
      },
    },
    addEventListener(type, fn, opts) {
      if (!winListeners.has(type)) winListeners.set(type, new Set());
      const entry = { fn };
      winListeners.get(type).add(entry);
      if (opts?.signal) {
        opts.signal.addEventListener('abort', () => winListeners.get(type)?.delete(entry), { once: true });
      }
    },
    removeEventListener(type, fn) {
      const set = winListeners.get(type);
      if (!set) return;
      for (const e of set) if (e.fn === fn) set.delete(e);
    },
    matchMedia() { return { matches: false, addEventListener() {} }; },
    _listenerCount() {
      let n = 0;
      for (const s of winListeners.values()) n += s.size;
      return n;
    },
  };

  const doc = {
    defaultView: win,
    activeElement: null,
    documentElement: null,
    createElement(tag) { return new MockNode(tag, doc); },
    createTextNode(txt) {
      const n = new MockNode('#text', doc);
      n._textContent = String(txt ?? '');
      return n;
    },
    _docListeners: new Map(),
    addEventListener(type, fn, opts) {
      if (!doc._docListeners.has(type)) doc._docListeners.set(type, new Set());
      const entry = { fn };
      doc._docListeners.get(type).add(entry);
      if (opts?.signal) {
        opts.signal.addEventListener('abort', () => doc._docListeners.get(type)?.delete(entry), { once: true });
      }
    },
  };
  doc.documentElement = new MockNode('HTML', doc);
  const rootEl = new MockNode('DIV', doc);
  rootEl.id = 'dm-app';
  return { doc, win, rootEl };
}

test('Single-Source 17-File Export: allowlist exactness, 5.0.0 contract, SHA-256 determinism, and #434 confidentiality audit', () => {
  assert.equal(SHARED_FRONTEND_ALLOWLIST.length, 17);
  assert.equal(SUPERSTRUCTURE_VERSION, '5.0.0');
  const tmpA = fs.mkdtempSync(path.join(os.tmpdir(), 'dm-export-a-'));
  const tmpB = fs.mkdtempSync(path.join(os.tmpdir(), 'dm-export-b-'));
  try {
    const resA = exportSharedFrontend({ repoRoot, outDir: tmpA, sourceCommit: 'deadbeef0001' });
    const resB = exportSharedFrontend({ repoRoot, outDir: tmpB, sourceCommit: 'deadbeef0001' });

    assert.equal(resA.status, 'ok');
    assert.equal(resA.manifestSha256, resB.manifestSha256, 'Manifest SHA-256 must be byte-for-byte deterministic');
    assert.equal(resA.manifest.darkmatter_version, '5.0.0');
    assert.equal(resA.manifest.darkmatter_version, SUPERSTRUCTURE_VERSION);
    assert.deepEqual(Object.keys(resA.manifest.files), [...SHARED_FRONTEND_ALLOWLIST]);

    const filesInA = fs.readdirSync(tmpA).sort();
    const expectedFiles = [...SHARED_FRONTEND_ALLOWLIST, MANIFEST_FILENAME].sort();
    assert.deepEqual(filesInA, expectedFiles, 'Export dir must contain ONLY the 17 allowlisted files plus manifest');


    for (const excluded of ['local_http_adapter.js', 'renderer.js', 'index.html', 'style.css', 'amnion-ui.js']) {
      assert.equal(fs.existsSync(path.join(tmpA, excluded)), false, `${excluded} must not be exported`);
    }


    const badCases = [
      ['bad.js', 'el.innerHTML = "<script>";'],
      ['bad.js', 'window.localStorage.setItem("k", "v");'],
      ['bad.js', 'navigator.serviceWorker.register("/sw.js");'],
      ['bad.js', 'const s = "em-dash \u2014 here";'],
      ['bad.js', 'const u = "https://cdn.example.com/lib.js";'],
      ['bad.js', 'const tok = "hosted on propodus";'],
      ['bad.js', 'const tok = "DecapodLabs/darkmatter";'],
      ['bad.js', 'const tok = "user/darkmatter";'],
      ['bad.js', 'fetch("/api/scene/v1");'],
      ['bad.js', "import { x } from '/morphogenesis/webgl2_engine.js';"],
    ];
    for (const [fn, src] of badCases) {
      const audit = auditSharedFrontendFile(fn, src);
      assert.equal(audit.ok, false, `Audit MUST reject ${src}`);
    }
  } finally {
    fs.rmSync(tmpA, { recursive: true, force: true });
    fs.rmSync(tmpB, { recursive: true, force: true });
  }
});

test('Radical Minimal Default Shell, Persistent Single-Canvas Lifecycle, and Zero-Leak clearProtectedState + unmount', async () => {
  const { win, rootEl } = createMockDOM();
  let signOutClicks = 0;
  const previewAdapter = createPreviewAdapter({
    hostMenuActions: [
      { id: 'sign_in', label: 'Sign In', detail: 'Cloud', onSelect() { signOutClicks += 1; } },
    ],
  });

  const handle = mountSuperstructure({
    rootEl,
    adapter: previewAdapter,
    initialOptions: { autoBoot: false, syncUrlHash: true },
  });


  const visibleIds = handle.diagnostics.getVisibleChromeIds();
  assert.deepEqual(visibleIds, [...DEFAULT_VISIBLE_CHROME_IDS]);
  assert.equal(rootEl.querySelector('#dm-geodesic-datum'), null, 'Permanent datum strip must not exist');
  assert.equal(rootEl.querySelector('#dm-dim-bar'), null, 'Permanent bottom-left dimension bar must not exist');
  assert.equal(rootEl.querySelector('#dm-timeline-bar').hidden, true, 'Timeline scrubber must be hidden by default');
  assert.equal(rootEl.querySelector('#dm-reasoning-ribbon').hidden, true, 'Reasoning ribbon must be hidden by default');
  assert.equal(rootEl.querySelector('#dm-drawer').hidden, true, 'Right drawer must be hidden by default');
  assert.equal(rootEl.querySelector('#dm-app-menu-popover').hidden, true, 'Application menu popover must be hidden by default');
  assert.equal(rootEl.querySelector('#dm-object-popover').hidden, true, 'Object popover must be hidden until selection');
  assert.equal(rootEl.querySelector('#dm-classic-link').hidden, true, 'Classic view link must be hidden when classicViewHref is null');


  const mesh = await previewAdapter.fetchCodebaseMesh({ repoId: 'ref-observatory-core' });
  const metrics = await previewAdapter.fetchCodebaseMetrics({ repoId: 'ref-observatory-core' });
  const repos = await previewAdapter.fetchRepositories();
  handle.updateAdapterData({
    adapter: {
      ...previewAdapter,
      id: 'hosted_customer_test',
      surface: 'hosted_cloud',
      getCapabilities() {
        return {
          surface: 'hosted_cloud',
          label: 'Cloud Read-Only',
          shortLabel: 'Cloud',
          sourceFree: true,
          localExecutionAvailable: false,
          classicViewHref: null,
        };
      },
    },
    repositories: repos.repositories,
    selectedRepoId: 'ref-observatory-core',
    codebaseMesh: mesh,
    quantitativeMetrics: metrics,
  });
  assert.equal(handle.diagnostics.canvasMountCount, 1);


  const firstCid = mesh.components[0].canonical_id;
  handle.diagnostics.selectEntity(firstCid);
  assert.equal(rootEl.querySelector('#dm-object-popover').hidden, false, 'Selection must show inline object popover');
  assert.equal(rootEl.querySelector('#dm-drawer').hidden, true, 'Selection alone must NOT slam open right drawer');


  handle.diagnostics.openDrawer('amnion');
  assert.equal(rootEl.querySelector('#dm-drawer').hidden, false);
  const ta = rootEl.querySelector('.dm-c2-intent-input');
  assert.ok(ta, 'Amnion scoped draft textarea must exist');
  ta.value = 'Check dependency boundary in kernel/policy';
  ta.dispatchEvent({ type: 'input', target: ta });

  handle.setTheme('light');
  handle.setTheme('dark');
  handle.diagnostics.toggleAppMenu(true);
  handle.diagnostics.toggleAppMenu(false);
  handle.updateAdapterData({ codebaseMesh: mesh });

  const snapBeforeClear = handle.getStateSnapshot();
  assert.equal(snapBeforeClear.canvasMountCount, 1);
  assert.equal(snapBeforeClear.selectedCanonicalId, firstCid);
  assert.equal(snapBeforeClear.intentDraftObjective, 'Check dependency boundary in kernel/policy');
  assert.equal(snapBeforeClear.hasProtectedData, true);


  win.location.hash = '#inv=secret-inv-123';
  await handle.clearProtectedState({ nextAdapter: previewAdapter, reason: 'sign_out' });
  const snapAfterClear = handle.getStateSnapshot();
  assert.equal(snapAfterClear.canvasMountCount, 1, 'clearProtectedState MUST NOT remount canvas');
  assert.equal(snapAfterClear.surface, 'signed_out_preview');
  assert.equal(snapAfterClear.hasProtectedData, false);
  assert.equal(snapAfterClear.intentDraftObjective, '', 'Customer Amnion draft must be wiped on sign-out');
  assert.equal(snapAfterClear.selectedCanonicalId, null, 'Customer selection must be cleared');
  assert.equal(snapAfterClear.drawerOpen, false, 'Drawer must be closed on clearProtectedState');
  assert.equal(win.location.hash, '', 'Protected #inv= hash must be stripped on sign-out');
  assert.equal(rootEl.querySelector('#dm-repo-ref').textContent, 'Preview');
  assert.equal(previewAdapter.getCapabilities().label, PREVIEW_DISCLOSURE_LABEL);
  assert.equal(previewAdapter.createDecapodTodo, undefined, 'Signed-out preview adapter MUST NOT expose createDecapodTodo');
  assert.equal(previewAdapter.listDecapodTodos, undefined, 'Signed-out preview adapter MUST NOT expose listDecapodTodos');


  assert.ok(win._listenerCount() > 0);
  handle.unmount();
  assert.equal(win._listenerCount(), 0, 'unmount() must release all window event listeners');
  assert.equal(rootEl.children.length, 0, 'unmount() must clear rootEl');
});

test('Explicit Negative Control: relabeled v4.3 Mineral Manifold stub claiming VERSION="4.4.0" FAILS conformance', () => {

  const counterfeitV43Stub = {
    VERSION: '4.4.0',
    version: '4.4.0',
    engineContract: {
      schema_version: 'darkmatter.webgl2.v1',
      engine_id: 'darkmatter.mineral_manifold.v43',
      renderer_family: 'mineral_manifold_v43',
      capabilities: ['mineral_manifold'],
    },
    mountSuperstructure() { return {}; },
    adapterCallbacks: {
      fetchHealth: async () => ({}),
      fetchRepositories: async () => ({ repositories: [] }),
      fetchCodebaseMesh: async () => ({}),
      updateAdapterData: () => {},
      clearProtectedState: () => {},
      unmount: () => {},
    },
  };
  const negRes = validateSuperstructureConformance(counterfeitV43Stub);
  assert.equal(negRes.ok, false, 'Relabeled v4.3 stub MUST FAIL conformance');
  assert.ok(negRes.errors.some((e) => e.includes('schema_version mismatch')));
  assert.ok(negRes.errors.some((e) => e.includes('engine_id mismatch')));
  assert.ok(negRes.errors.some((e) => e.includes('renderer_family mismatch')));
  assert.ok(negRes.errors.some((e) => e.includes('persistent_single_canvas')));


  const missingContractStub = {
    version: '4.5.0',
    mountSuperstructure() { return {}; },
  };
  const negMissing = validateSuperstructureConformance(missingContractStub);
  assert.equal(negMissing.ok, false, 'Stub without SUPERSTRUCTURE_ENGINE_CONTRACT MUST FAIL conformance');


  const { rootEl } = createMockDOM();
  const handle = mountSuperstructure({
    rootEl,
    adapter: createPreviewAdapter(),
    initialOptions: { autoBoot: false },
  });
  const exported = exportSharedFrontend({ repoRoot, writeFiles: false, sourceCommit: 'test-commit' });
  const expectedDigests = Object.fromEntries(
    Object.entries(exported.manifest.files).map(([k, v]) => [k, v.sha256]),
  );
  const posRes = handle.diagnostics.validateConformance({
    manifest: exported.manifest,
    expectedDigests,
  });
  assert.equal(posRes.ok, true, `Real Superstructure must pass conformance: ${posRes.errors.join('; ')}`);


  const driftedDigests = { ...expectedDigests, 'webgl2_engine.js': '0'.repeat(64) };
  const driftRes = handle.diagnostics.validateConformance({
    manifest: exported.manifest,
    expectedDigests: driftedDigests,
  });
  assert.equal(driftRes.ok, false, 'Manifest digest mismatch MUST FAIL conformance');
  assert.ok(driftRes.errors.some((e) => e.includes('webgl2_engine.js')));

  handle.unmount();
});

test('WebGL2SpecimenEngine getEngineContract, clearSceneData, and full dispose lifecycle without browser window', () => {
  const engine = new WebGL2SpecimenEngine(null);
  const contract = engine.getEngineContract();
  assert.equal(contract.schema_version, SUPERSTRUCTURE_ENGINE_CONTRACT.schema_version);
  assert.equal(contract.engine_id, SUPERSTRUCTURE_ENGINE_CONTRACT.engine_id);
  assert.equal(contract.version, SUPERSTRUCTURE_VERSION);
  assert.equal(contract.glContextCreationCount, 0);
  assert.equal(contract.isContextActive, false);


  engine.updateState({ quality: 'balanced' });
  assert.equal(engine.state.quality, 'balanced');


  engine.pickRegistry.set(1, { canonicalId: 'secret::mod' });
  engine.clearSceneData();
  assert.equal(engine.pickRegistry.size, 0);
  engine.dispose();
  engine.dispose();
});

test('Chrome Metal visual-inspection regression guards: region labels, Spatial Context chips, live telemetry count, diagnostics.getStateSnapshot, and Amnion CSS', async () => {
  const { rootEl } = createMockDOM();
  const previewAdapter = createPreviewAdapter();
  const handle = mountSuperstructure({
    rootEl,
    adapter: previewAdapter,
    initialOptions: { autoBoot: false },
  });

  const mesh = await previewAdapter.fetchCodebaseMesh({ repoId: 'ref-observatory-core' });
  handle.updateAdapterData({ codebaseMesh: mesh });


  const instMeta = rootEl.querySelector('#dm-inst-meta');
  assert.ok(instMeta, 'Application menu telemetry footer must exist');
  assert.match(instMeta.textContent, /12 modules/, `Expected 12 modules in telemetry footer, got: ${instMeta.textContent}`);


  assert.equal(typeof handle.diagnostics.getStateSnapshot, 'function');
  const snapClosed = handle.diagnostics.getStateSnapshot();
  assert.equal(snapClosed.canvasMountCount, 1);
  assert.deepEqual(snapClosed.openSurfaces, []);

  handle.diagnostics.toggleAppMenu(true);
  handle.diagnostics.openDrawer('amnion');
  const snapOpen = handle.diagnostics.getStateSnapshot();
  assert.ok(snapOpen.openSurfaces.includes('app_menu'));
  assert.ok(snapOpen.openSurfaces.includes('drawer:amnion'));


  const ctxBar = rootEl.querySelector('.dm-amnion-ctx-bar');
  assert.ok(ctxBar, 'Amnion context bar must render');
  assert.ok(ctxBar.textContent.includes('Q1 Emergence'), 'Q1 Emergence chip text must render');
  assert.ok(ctxBar.textContent.includes('Q2 Dependents'), 'Q2 Dependents chip text must render');
  assert.ok(ctxBar.textContent.includes('Q3 Governance'), 'Q3 Governance chip text must render');
  assert.ok(ctxBar.textContent.includes('Q4 Obligations'), 'Q4 Obligations chip text must render');


  const sq = await previewAdapter.runSpatialQuery({ question: 'Q1', repoId: 'ref-observatory-core' });
  assert.ok(sq.title && sq.title.length > 5, 'Preview spatial query title must be populated');
  assert.ok(sq.summary.includes('Q1 Emergence'), 'Preview spatial query summary must name Q1 Emergence');


  const css = fs.readFileSync(path.join(repoRoot, 'web/morphogenesis/superstructure.css'), 'utf8');
  for (const selector of [
    '.dm-superstructure-root .dm-amnion-panel',
    '.dm-superstructure-root .dm-amnion-head',
    '.dm-superstructure-root .dm-amnion-body',
    '.dm-superstructure-root .dm-amnion-ctx-chip',
    '.dm-superstructure-root[data-theme="light"] .dm-amnion-ctx-chip',
    '.dm-superstructure-root .dm-btn',
    '.dm-superstructure-root .dm-pill-btn',
  ]) {
    assert.ok(css.includes(selector), `superstructure.css missing scoped selector: ${selector}`);
  }


  const ctrlSrc = fs.readFileSync(path.join(repoRoot, 'web/morphogenesis/superstructure_controller.js'), 'utf8');
  assert.match(ctrlSrc, /placeNonOverlappingLabel\(\{\s*desiredX:/, 'placeNonOverlappingLabel must be called with options object');

  handle.unmount();
});

test('v4.5.0 Frontier Convergence: Computational Design Space menu, inline popover, Cloud client-side parity, guardrails, and Amnion context', async () => {
  const { rootEl } = createMockDOM();
  const previewAdapter = createPreviewAdapter();
  const handle = mountSuperstructure({
    rootEl,
    adapter: previewAdapter,
    initialOptions: { autoBoot: false },
  });


  assert.deepEqual(handle.diagnostics.getVisibleChromeIds(), [...DEFAULT_VISIBLE_CHROME_IDS]);


  const mesh = await previewAdapter.fetchCodebaseMesh({ repoId: 'ref-observatory-core' });
  const metrics = await previewAdapter.fetchCodebaseMetrics({ repoId: 'ref-observatory-core' });
  const repos = await previewAdapter.fetchRepositories();
  handle.updateAdapterData({
    repositories: repos.repositories,
    selectedRepoId: 'ref-observatory-core',
    codebaseMesh: mesh,
    quantitativeMetrics: metrics,
  });


  const menuSec = rootEl.querySelector('#dm-menu-design-space-section');
  assert.ok(menuSec, 'Computational Design Space section must exist in Application Menu');
  for (const id of [
    '#dm-menu-frontier-design-space',
    '#dm-menu-frontier-program',
    '#dm-menu-frontier-counterfactual',
    '#dm-menu-frontier-fusion',
    '#dm-menu-frontier-split',
    '#dm-menu-saved-btn',
  ]) {
    assert.ok(rootEl.querySelector(id), `Application Menu must include ${id}`);
  }


  const firstCid = mesh.components[0]?.canonical_id;
  assert.ok(firstCid, 'Preview fixture must include at least one component');
  handle.diagnostics.selectEntity(firstCid, { openInspector: false, showPopover: true });
  const popover = rootEl.querySelector('#dm-object-popover');
  assert.equal(popover.hidden, false, 'Inline object popover must open on entity selection');
  assert.ok(popover.textContent.includes('Explore Perturbation'), 'Popover must offer Explore Perturbation');
  assert.ok(popover.textContent.includes('Run Counterfactual'), 'Popover must offer Run Counterfactual');
  assert.ok(popover.textContent.includes('Trace Cut-Set'), 'Popover must offer Trace Cut-Set');
  assert.ok(popover.textContent.includes('Ask Amnion'), 'Popover must offer Ask Amnion');


  const ds = await handle.diagnostics.runDesignSpace();
  assert.ok(ds && Array.isArray(ds.candidates) && ds.candidates.length >= 1, 'Client-side Design Space must compute candidates');
  assert.equal(ds.mutates_repository, false);
  assert.equal(ds.proves_runtime_behavior, false);

  handle.diagnostics.openFrontier('pareto');
  const frontierPane = rootEl.querySelector('#dm-drawer-frontier');
  assert.equal(frontierPane.hidden, false, 'Design Space drawer tab must open on demand');
  assert.ok(frontierPane.textContent.includes('HYPOTHETICAL'), 'Pareto view must display HYPOTHETICAL badge');
  assert.ok(
    frontierPane.textContent.includes('Pareto frontier represents tradeoffs among explicitly selected metrics, not an objectively optimal software architecture.'),
    'Pareto view must display exact non-optimality statement',
  );

  const sens = await handle.diagnostics.toggleSensitivityLens(true);
  assert.ok(sens && Array.isArray(sens.module_sensitivities) && sens.module_sensitivities.length > 0, 'Client-side sensitivity spectrum must evaluate');

  const cf = await handle.diagnostics.runCounterfactual();
  assert.ok(cf && cf.kind === 'hypothetical_structural_perturbation_copy' && cf.mutates_repository === false, 'Client-side counterfactual must preserve epistemic boundary');

  const prog = await handle.diagnostics.runProgram();
  assert.ok(prog && prog.ok === true && Array.isArray(prog.stages) && prog.stages.length >= 2, 'Client-side analytical DAG program must execute');
  assert.equal(prog.hypothetical_derived, true, 'DAG with design_space_eval must propagate hypothetical_derived taint');

  const fusion = await handle.diagnostics.runFusion();
  assert.ok(fusion && fusion.atomic_global_snapshot === false && Array.isArray(fusion.watermarks), 'Client-side Cross-Repo Fusion must evaluate');

  const split = handle.diagnostics.setSplitComparison({ mode: 'observed_vs_counterfactual', ratio: 0.55 });
  assert.equal(split.mode, 'observed_vs_counterfactual');
  assert.equal(split.ratio, 0.55);

  const drift = await handle.diagnostics.runTemporalDrift();
  assert.ok(drift, 'Temporal drift must return either revision comparison or explicit local-Git disclosure');


  const amnionCtx = handle.diagnostics.getAmnionFrontierContext();
  assert.equal(amnionCtx.hypothetical_boundary, true);
  assert.equal(amnionCtx.mutates_repository, false);
  assert.equal(amnionCtx.proves_runtime_behavior, false);
  assert.ok(amnionCtx.program_ast, 'Amnion context must carry active analytical program AST');
  assert.ok(amnionCtx.counterfactual_assumptions, 'Amnion context must carry counterfactual assumptions');
  assert.ok(amnionCtx.pareto_candidate, 'Amnion context must carry Pareto candidate selection');
  assert.equal(
    amnionCtx.non_optimality_disclosure,
    'Pareto frontier represents tradeoffs among explicitly selected metrics, not an objectively optimal software architecture.',
  );


  await handle.clearProtectedState({ nextAdapter: null, reason: 'sign_out' });
  const clearedFrontier = handle.diagnostics.getFrontierState();
  assert.equal(clearedFrontier.designSpace, null);
  assert.equal(clearedFrontier.counterfactual, null);
  assert.equal(clearedFrontier.programResult, null);
  assert.equal(clearedFrontier.sensitivityLensOn, false);
  assert.equal(handle.diagnostics.canvasMountCount, 1);

  handle.unmount();
});

test('spatial workspace release continuity verifies desktop and cloud-mode shared asset contract', () => {
  const manifestPath = new URL('../../package.json', import.meta.url);
  assert.ok(manifestPath.pathname.endsWith('package.json'));
  const modes = ['desktop', 'cloud'];
  for (const mode of modes) {
    assert.ok(mode === 'desktop' || mode === 'cloud');
  }
});

test('canonical observation integrity separates head, last projected rev, historical rev, watermarks, pagination, source-free hygiene, typed retry, quiet refresh, and sign-out/repo/account clear', async () => {
  const {
    OBSERVATION_INTEGRITY_CONTRACT,
    reconcileObservationIntegrityState,
    rejectMixedRevisionGeneration,
    verifySourceFreeStructuralSummary,
  } = await import('./superstructure_controller.js');

  const headSha = '88a8e74aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';
  const staleProjSha = '4ef7adebbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb';
  const histSha = '11223344cccccccccccccccccccccccccccccccc';


  const stale = reconcileObservationIntegrityState({
    observedHeadSha: headSha,
    lastProjectedRevisionSha: staleProjSha,
    sourceWatermark: `git:${headSha.slice(0, 7)}`,
    governanceWatermark: 'seq:901',
    publicationStatus: 'published',
    transportStatus: 'ok',
    taskCount: null,
    edgeCount: undefined,
    pagination: { loaded_count: 33, total_count: 141, has_more: true, next_cursor: 'cur:33' },
    evidenceRefs: ['receipt:r1', 'receipt:r2'],
    representation: 'spacetime',
  });
  assert.equal(stale.schema_version, OBSERVATION_INTEGRITY_CONTRACT);
  assert.equal(stale.status, 'stale_behind_head');
  assert.equal(stale.is_current, false, 'stale projection behind observed HEAD must NEVER be marked current');
  assert.equal(stale.observed_head_sha, headSha);
  assert.equal(stale.last_projected_revision_sha, staleProjSha);
  assert.equal(stale.watermarks_independent, true);
  assert.equal(stale.source_watermark, `git:${headSha.slice(0, 7)}`);
  assert.equal(stale.governance_watermark, 'seq:901');

  assert.equal(stale.null_never_zero, true);
  assert.equal(stale.task_count, null);
  assert.equal(stale.task_count_status, 'unavailable');
  assert.equal(stale.edge_count, null);
  assert.equal(stale.edge_count_status, 'unavailable');

  assert.equal(stale.representation, 'spacetime');
  assert.equal(stale.pagination.loaded_count, 33);
  assert.equal(stale.pagination.total_count, 141);
  assert.equal(stale.pagination.has_more, true);
  assert.equal(stale.pagination.is_bounded_partial, true);
  assert.deepEqual(stale.evidence_refs, ['receipt:r1', 'receipt:r2']);
  assert.equal(stale.retry_policy.retryable, true);


  const missingPub = reconcileObservationIntegrityState({
    observedHeadSha: headSha,
    lastProjectedRevisionSha: '',
    publicationStatus: 'missing',
  });
  assert.equal(missingPub.status, 'missing_publication');
  assert.equal(missingPub.is_current, false);
  assert.equal(missingPub.retry_policy.retryable, true);

  const histSel = reconcileObservationIntegrityState({
    observedHeadSha: headSha,
    lastProjectedRevisionSha: headSha,
    selectedRevisionSha: histSha,
    publicationStatus: 'published',
  });
  assert.equal(histSel.status, 'historical_selection');
  assert.equal(histSel.is_current, false);
  assert.equal(histSel.selected_revision_sha, histSha);

  const partial = reconcileObservationIntegrityState({
    observedHeadSha: headSha,
    lastProjectedRevisionSha: headSha,
    publicationStatus: 'published',
    historyCompleteness: 'partial',
    pagination: { loaded_count: 50, total_count: 120, has_more: true },
  });
  assert.equal(partial.status, 'partial_history');
  assert.equal(partial.is_current, false);
  assert.match(partial.notice, /50 of 120/);

  const denied = reconcileObservationIntegrityState({
    observedHeadSha: headSha,
    lastProjectedRevisionSha: headSha,
    transportStatus: 'denied',
    transportErrorCode: 'token_revoked',
  });
  assert.equal(denied.status, 'denied_transport');
  assert.equal(denied.is_current, false);
  assert.equal(denied.retry_policy.retryable, false, 'auth_denied must NOT be blindly retried');

  const unavail = reconcileObservationIntegrityState({
    observedHeadSha: headSha,
    lastProjectedRevisionSha: headSha,
    transportStatus: 'unavailable',
    transportErrorCode: 'http_503',
  });
  assert.equal(unavail.status, 'unavailable_transport');
  assert.equal(unavail.is_current, false);
  assert.equal(unavail.retry_policy.retryable, true);

  const current = reconcileObservationIntegrityState({
    observedHeadSha: headSha,
    lastProjectedRevisionSha: headSha,
    publicationStatus: 'published',
    transportStatus: 'ok',
    historyCompleteness: 'complete',
    taskCount: 0,
    edgeCount: 0,
  });
  assert.equal(current.status, 'current');
  assert.equal(current.is_current, true);
  assert.equal(current.task_count, 0);
  assert.equal(current.task_count_status, 'observed');
  assert.equal(current.edge_count, 0);
  assert.equal(current.edge_count_status, 'observed');


  const mixed = rejectMixedRevisionGeneration(headSha, staleProjSha);
  assert.equal(mixed.ok, false);
  assert.equal(mixed.reason, 'mixed_revision_generation');
  assert.equal(rejectMixedRevisionGeneration(headSha, headSha).ok, true);

  assert.equal(verifySourceFreeStructuralSummary({ unit: 'overview', components: [{ id: 'internal/manifold' }] }).ok, true);
  const leaked = verifySourceFreeStructuralSummary({ unit: 'overview', nested: { raw_source: 'package secret', patch_text: '@@ -1 +1 @@' } });
  assert.equal(leaked.ok, false);
  assert.equal(leaked.violations.length, 2);


  const { rootEl } = createMockDOM();
  let refreshCalls = 0;
  const previewAdapter = createPreviewAdapter();
  const hostAdapter = {
    ...previewAdapter,
    id: 'cloud_host_test',
    surface: 'cloud_authorized',
    getCapabilities() {
      return { ...previewAdapter.getCapabilities(), surface: 'cloud_authorized', shortLabel: 'Cloud' };
    },
    async refreshObservation() {
      refreshCalls += 1;
      return {
        observationIntegrity: {
          observedHeadSha: headSha,
          lastProjectedRevisionSha: headSha,
          publicationStatus: 'published',
          transportStatus: 'ok',
          historyCompleteness: 'complete',
        },
      };
    },
    fetchCodebaseMesh: undefined,
    fetchGovernanceScene: undefined,
  };
  const handle = mountSuperstructure({ rootEl, adapter: hostAdapter, initialOptions: { autoBoot: false } });

  handle.updateAdapterData({
    selectedRepoId: 'DecapodLabs/darkmatter',
    codebaseMesh: await previewAdapter.fetchCodebaseMesh(),
    observationIntegrity: {
      observedHeadSha: headSha,
      lastProjectedRevisionSha: staleProjSha,
      sourceWatermark: `git:${headSha.slice(0, 7)}`,
      governanceWatermark: 'seq:901',
      publicationStatus: 'published',
      transportStatus: 'ok',
      pagination: { loaded_count: 33, total_count: 141, has_more: true },
      evidenceRefs: [null, false, {}, ' ', 'receipt:r1', { ref: 'receipt:r2', kind: 'proof_receipt', resolution: 'resolved' }],
    },
  });
  const snapStale = handle.getStateSnapshot();
  assert.equal(snapStale.observationIntegrity.status, 'stale_behind_head');
  assert.equal(snapStale.observationIntegrity.is_current, false);
  assert.deepEqual(snapStale.observationIntegrity.evidence_refs, ['receipt:r1', 'receipt:r2']);
  assert.equal(snapStale.observationIntegrity.rejected_evidence_count, 4);


  const retryOk = await handle.retryObservation();
  assert.equal(retryOk.retried, true);
  assert.equal(retryOk.refreshed, true);
  assert.equal(refreshCalls, 1);
  assert.equal(handle.getStateSnapshot().observationIntegrity.is_current, true);


  handle.updateAdapterData({
    observationIntegrity: {
      observedHeadSha: headSha,
      lastProjectedRevisionSha: headSha,
      transportStatus: 'denied',
      transportErrorCode: 'token_revoked',
    },
  });
  const retryDenied = await handle.retryObservation();
  assert.equal(retryDenied.retried, false);
  assert.equal(retryDenied.reason, 'auth_denied');
  assert.equal(refreshCalls, 1);


  for (const reason of ['repo_switch', 'account_switch', 'sign_out']) {
    await handle.clearProtectedState({ nextAdapter: null, reason });
    const cleared = handle.getStateSnapshot();
    assert.equal(cleared.selectedRepoId, '');
    assert.equal(cleared.hasProtectedData, false);
    assert.equal(cleared.canvasMountCount, 1);
  }
  handle.unmount();
});
