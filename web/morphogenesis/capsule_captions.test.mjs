import test from 'node:test';
import assert from 'node:assert/strict';

import {
  CAPSULE_CAPTION_SCHEMA,
  EPISTEMIC_TIER_GRAMMAR,
  containsDisallowedConfidentVerb,
  resolveEntityEpistemicCaption,
} from './morphogenesis.js';
import {
  SUPERSTRUCTURE_ENGINE_CONTRACT,
  SUPERSTRUCTURE_VERSION,
  mountSuperstructure,
  validateSuperstructureConformance,
} from './superstructure_controller.js';
import { exportSharedFrontend } from '../../tools/export-shared-frontend.mjs';

function createMockDOM() {
  class MockClassList {
    constructor() { this._set = new Set(); }
    _sync(str) { this._set = new Set(String(str || '').split(/\s+/).filter(Boolean)); }
    _str() { return [...this._set].join(' '); }
    add(...ns) { for (const n of ns) if (n) this._set.add(n); }
    remove(...ns) { for (const n of ns) this._set.delete(n); }
    toggle(n, force) {
      const next = force !== undefined ? Boolean(force) : !this._set.has(n);
      if (next) this._set.add(n); else this._set.delete(n);
      return next;
    }
    contains(n) { return this._set.has(n); }
  }
  class MockNode {
    constructor(tag, doc) {
      this.tagName = String(tag || 'DIV').toUpperCase();
      this.ownerDocument = doc;
      this.id = '';
      this.hidden = false;
      this.disabled = false;
      this.tabIndex = -1;
      this.value = '';
      this.type = '';
      this.title = '';
      this.style = {};
      this.dataset = {};
      this.attributes = new Map();
      this.children = [];
      this.parentNode = null;
      this.scrollTop = 0;
      this._text = '';
      this._listeners = new Map();
      this.classList = new MockClassList();
      this.width = 1280;
      this.height = 780;
    }
    get className() { return this.classList._str(); }
    set className(v) { this.classList._sync(v); }
    get firstChild() { return this.children[0] || null; }
    get textContent() {
      if (!this.children.length) return this._text;
      return this._text + this.children.map((c) => c.textContent).join('');
    }
    set textContent(v) {
      this.children = [];
      this._text = String(v ?? '');
    }
    appendChild(child) {
      if (!child) return child;
      child.parentNode = this;
      this.children.push(child);
      return child;
    }
    removeChild(child) {
      const i = this.children.indexOf(child);
      if (i >= 0) { this.children.splice(i, 1); child.parentNode = null; }
      return child;
    }
    remove() { if (this.parentNode) this.parentNode.removeChild(this); }
    contains(n) { return n === this || this.children.some((c) => c.contains(n)); }
    setAttribute(k, v) { this.attributes.set(k, String(v)); }
    getAttribute(k) { return this.attributes.has(k) ? this.attributes.get(k) : null; }
    removeAttribute(k) { this.attributes.delete(k); }
    addEventListener(type, fn, opts) {
      if (!this._listeners.has(type)) this._listeners.set(type, new Set());
      const entry = { fn };
      this._listeners.get(type).add(entry);
      if (opts?.signal) opts.signal.addEventListener('abort', () => this._listeners.get(type)?.delete(entry), { once: true });
    }
    removeEventListener(type, fn) {
      const set = this._listeners.get(type);
      if (!set) return;
      for (const e of set) if (e.fn === fn) set.delete(e);
    }
    dispatchEvent(ev) {
      for (const e of [...(this._listeners.get(ev.type) || [])]) e.fn(ev);
      return true;
    }
    click() { this.dispatchEvent({ type: 'click', target: this, stopPropagation() {}, preventDefault() {} }); }
    focus() { this.ownerDocument.activeElement = this; }
    getBoundingClientRect() { return { left: 0, top: 0, right: 1280, bottom: 780, width: 1280, height: 780 }; }
    querySelector(sel) { return this.findAll((n) => (sel.startsWith('#') ? n.id === sel.slice(1) : sel.startsWith('.') ? n.classList.contains(sel.slice(1)) : false))[0] || null; }
    findAll(pred, out = []) {
      for (const c of this.children) {
        if (pred(c)) out.push(c);
        c.findAll(pred, out);
      }
      return out;
    }
    getContext(kind) {
      if (kind === '2d') {
        return {
          save() {}, restore() {}, setTransform() {}, clearRect() {}, fillRect() {},
          beginPath() {}, arc() {}, fill() {}, stroke() {}, moveTo() {}, lineTo() {},
          closePath() {}, rect() {}, fillText() {}, measureText(s) { return { width: String(s || '').length * 7 }; },
        };
      }
      return null;
    }
  }
  const win = {
    devicePixelRatio: 1,
    location: { pathname: '/', search: '', hash: '', href: 'http://127.0.0.1/' },
    history: { replaceState() {} },
    addEventListener() {},
    removeEventListener() {},
    matchMedia() { return { matches: false, addEventListener() {} }; },
  };
  const doc = {
    defaultView: win,
    activeElement: null,
    documentElement: null,
    createElement(tag) { return new MockNode(tag, doc); },
    createTextNode(t) { const n = new MockNode('#text', doc); n._text = String(t ?? ''); return n; },
    addEventListener() {},
  };
  doc.documentElement = new MockNode('HTML', doc);
  const rootEl = new MockNode('DIV', doc);
  rootEl.id = 'dm-app';
  return { doc, win, rootEl };
}

test('Morphogenesis capsule caption grammar covers all 6 epistemic tiers and refuses confident verbs when unproven', () => {
  assert.deepEqual(
    Object.keys(EPISTEMIC_TIER_GRAMMAR).sort(),
    ['claimed', 'contradicted', 'kernel_proven', 'observed', 'planned', 'unobserved'],
  );

  const head = 'a'.repeat(40);
  const baseScene = (coverage = 'observed', mode = 'local_sqlite') => ({
    schema_version: 'darkmatter.scene.v1',
    observed_at: '2026-12-11T03:00:00Z',
    source: { mode, repo_scope: 'demo', repository_name: 'demo', observed_head_sha: head, coverage },
    entities: [],
    edges: [],
    findings: [],
  });

  const cases = [
    {
      name: 'planned',
      scene: baseScene('observed'),
      entity: { canonical_id: 'demo::task::t-plan', key: { kind: 'task', id: 't-plan', repo_scope: 'demo' }, label: 'Plan work', epistemic_state: 'open', coverage: 'observed' },
      wantTier: 'planned',
    },
    {
      name: 'claimed',
      scene: baseScene('observed'),
      entity: { canonical_id: 'demo::task::t-claim', key: { kind: 'task', id: 't-claim', repo_scope: 'demo' }, label: 'Fixed and verified everything', epistemic_state: 'claimed_unverified', authority: 'assertion', coverage: 'observed' },
      wantTier: 'claimed',
    },
    {
      name: 'observed',
      scene: baseScene('observed'),
      entity: { canonical_id: 'demo::source_component::internal/net', key: { kind: 'source_component', id: 'internal/net', repo_scope: 'demo' }, label: 'internal/net', epistemic_state: 'modified', coverage: 'observed', provenance: { source_location: 'internal/net' }, fields: { change_kind: 'modified', file_count: 3 } },
      wantTier: 'observed',
    },
    {
      name: 'kernel_proven',
      scene: baseScene('observed'),
      entity: { canonical_id: 'demo::task::t-ok', key: { kind: 'task', id: 't-ok', repo_scope: 'demo' }, label: 'Harden CSP', epistemic_state: 'verified', coverage: 'observed', provenance: { source_location: 'internal/server' }, task_custody: { intent_anchor: 'intent:csp' }, candidate_binding: { candidate_sha: head, matches_head_sha: true } },
      wantTier: 'kernel_proven',
    },
    {
      name: 'contradicted',
      scene: {
        ...baseScene('observed'),
        findings: [{ finding_id: 'f1', kind: 'lease_fence_mismatch', severity: 'critical', title: 'Lease fence mismatch', affected_entities: ['demo::task::t-bad'] }],
      },
      entity: { canonical_id: 'demo::task::t-bad', key: { kind: 'task', id: 't-bad', repo_scope: 'demo' }, label: 'Update store', epistemic_state: 'verified', coverage: 'observed', candidate_binding: { candidate_sha: head, matches_head_sha: true } },
      wantTier: 'contradicted',
    },
    {
      name: 'unobserved',
      scene: baseScene('missing'),
      entity: { canonical_id: 'demo::task::t-miss', key: { kind: 'task', id: 't-miss', repo_scope: 'demo' }, label: 'Missing store task', epistemic_state: 'open', coverage: 'missing' },
      wantTier: 'unobserved',
    },
  ];

  for (const tc of cases) {
    const cap = resolveEntityEpistemicCaption(tc.scene, tc.entity);
    assert.ok(cap, `missing caption for ${tc.name}`);
    assert.equal(cap.schema_version, CAPSULE_CAPTION_SCHEMA);
    assert.equal(cap.certainty.tier, tc.wantTier, `wrong tier for ${tc.name}`);
    for (const key of ['what_is_different', 'why', 'impact', 'current_certainty', 'remaining_work']) {
      assert.ok(cap.dimensions[key].length > 0, `empty dimension ${key} for ${tc.name}`);
      assert.ok(!cap.dimensions[key].includes('\u2014'), `em-dash in ${key} for ${tc.name}`);
    }
    if (tc.wantTier !== 'kernel_proven') {
      assert.equal(cap.certainty.confident_verbs_admitted, false);
      assert.equal(containsDisallowedConfidentVerb(cap.short_text), false, `${tc.name} short_text leaked confident verb: ${cap.short_text}`);
      assert.equal(containsDisallowedConfidentVerb(cap.long_text), false, `${tc.name} long_text leaked confident verb: ${cap.long_text}`);
    } else {
      assert.equal(cap.certainty.confident_verbs_admitted, true);
      assert.match(cap.dimensions.remaining_work, /Zero remaining obligations/);
    }
  }


  const mismatch = resolveEntityEpistemicCaption(baseScene('observed'), {
    canonical_id: 'demo::task::t-stale',
    key: { kind: 'task', id: 't-stale', repo_scope: 'demo' },
    label: 'Old proof task',
    epistemic_state: 'verified',
    coverage: 'observed',
    candidate_binding: { candidate_sha: 'b'.repeat(40), matches_head_sha: false },
  });
  assert.notEqual(mismatch.certainty.tier, 'kernel_proven');
  assert.equal(containsDisallowedConfidentVerb(mismatch.long_text), false);
});

test('Superstructure renders compact popover caption, expanded 5-dimension inspector caption, evidence locators, and preserves 8-file conformance', async () => {
  const { doc, win, rootEl } = createMockDOM();
  const head = 'c'.repeat(40);
  const govScene = {
    schema_version: 'darkmatter.scene.v1',
    observed_at: '2026-12-11T03:00:00Z',
    source: { mode: 'local_sqlite', repo_scope: 'demo', repository_name: 'demo', observed_head_sha: head, coverage: 'observed', read_only: true },
    entities: [
      {
        canonical_id: 'demo::task::T-25',
        key: { kind: 'task', id: 'T-25', repo_scope: 'demo' },
        label: 'Deliver epistemic captions',
        stratum: 'growth',
        authority: 'authoritative_operational',
        coverage: 'observed',
        epistemic_state: 'stale',
        provenance: { carrier: 'sqlite_table', source_location: 'tasks', primary_key: 'T-25' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 0, y: 0, z: 0, radius: 1, stratum_index: 2 },
        fields: { status: 'done' },
      },
      {
        canonical_id: 'demo::task_verification::V-25',
        key: { kind: 'task_verification', id: 'V-25', repo_scope: 'demo' },
        label: 'Stale verification',
        stratum: 'living_object',
        authority: 'artifact_ref',
        coverage: 'observed',
        epistemic_state: 'stale',
        provenance: { carrier: 'sqlite_table', source_location: 'task_verification', primary_key: 'V-25' },
        coordinates: { layout_version: 'morphogenesis.coord.v1', x: 2, y: 0, z: 0, radius: 1, stratum_index: 3 },
      },
    ],
    edges: [],
    events: [],
    cycles: [],
    findings: [],
    non_db_artifacts: [],
    derived_aggregates: [],
    capsule_captions: [
      {
        schema_version: CAPSULE_CAPTION_SCHEMA,
        capsule_id: 'capsule:25',
        short_text: '[Claimed (unproven)] Recorded activity across unclassified component scope | Why: Intent intent:captions | Remaining: obtain current-candidate proof for rev cccccccccccc (rev cccccccccccc, live)',
        long_text: 'What is different: Recorded activity across unclassified component scope\nWhy: Intent intent:captions\nImpact: Unclassified impact boundary\nCurrent certainty: Claimed (unproven) at rev cccccccccccc (live observation): linked proof candidate rev dddddddddddd differs from observed HEAD cccccccccccc\nRemaining work: obtain current-candidate proof for rev cccccccccccc',
        dimensions: {
          what_is_different: 'Recorded activity across unclassified component scope',
          why: 'Intent intent:captions',
          impact: 'Unclassified impact boundary',
          current_certainty: 'Claimed (unproven) at rev cccccccccccc (live observation): linked proof candidate rev dddddddddddd differs from observed HEAD cccccccccccc',
          remaining_work: 'obtain current-candidate proof for rev cccccccccccc',
        },
        certainty: {
          tier: 'claimed',
          label: 'Claimed (unproven)',
          confident_verbs_admitted: false,
          source_revision: 'cccccccccccc',
          freshness: 'live',
          candidate_matched: false,
          stale_or_mismatched: true,
          downgrade_reasons: ['linked proof candidate rev dddddddddddd differs from observed HEAD cccccccccccc'],
          provenance_note: 'repo=demo rev=cccccccccccc freshness=live',
        },
        contradictions: [],
        risks: ['Candidate revision mismatch on 1 proof record(s): V-25'],
        unclassified_outcomes: [{ label: 'unclassified_component_scope', summary: 'No component path is recorded on linked tasks' }],
        evidence_locators: [
          { id: 'T-25', kind: 'task', label: 'Deliver epistemic captions', source_ref: 'demo::task::T-25', applicability: 'done' },
          { id: 'V-25', kind: 'proof', label: 'Stale verification', source_ref: 'demo::task_verification::V-25', applicability: 'different_candidate' },
        ],
      },
    ],
  };

  const adapter = {
    id: 'test_captions_adapter',
    surface: 'local_desktop',
    getCapabilities() { return { surface: 'local_desktop', label: 'Local', shortLabel: 'Local', localExecutionAvailable: false, amnionStatus: 'read_only', cloudStatus: 'local_only' }; },
    getHostMenuActions() { return []; },
    async fetchHealth() { return { status: 'ok', mode: 'local_sqlite', version: SUPERSTRUCTURE_VERSION, read_only: true, amnion_enabled: false }; },
    async fetchRepositories() { return { repositories: [{ id: 'demo', name: 'demo', label: 'demo' }] }; },
    async fetchGovernanceScene() { return govScene; },
    async fetchCodebaseHistory() { return { overview_samples: [] }; },
    async fetchCodebaseMesh() { return { repository: 'demo', revision: { sha: head, short_sha: head.slice(0, 12) }, components: [], edges: [] }; },
  };

  const handle = mountSuperstructure({
    rootEl,
    doc,
    win,
    adapter,
    initialOptions: { perspective: 'governance' },
  });
  await new Promise((r) => setTimeout(r, 25));


  assert.equal(handle.diagnostics.canvasMountCount, 1);


  handle.setOptions({ perspective: 'governance' });
  await new Promise((r) => setTimeout(r, 25));

  const quickJumpBtn = rootEl.querySelector('#dm-quickjump-btn');
  assert.ok(quickJumpBtn, 'expected quick jump trigger');
  quickJumpBtn.click();
  const t25Row = rootEl.findAll((n) => n.classList.contains('dm-jump-row') && n.textContent.includes('Deliver epistemic captions'))[0];
  assert.ok(t25Row, 'expected T-25 row in Quick Jump palette');
  t25Row.click();


  const popover = rootEl.querySelector('#dm-object-popover');
  assert.ok(popover && !popover.hidden, 'object popover should be visible');
  const shortWrap = popover.findAll((n) => n.getAttribute('data-caption-view') === 'short')[0];
  assert.ok(shortWrap, 'popover must render compact short epistemic caption');
  assert.equal(shortWrap.getAttribute('data-epistemic-tier'), 'claimed');
  assert.equal(containsDisallowedConfidentVerb(shortWrap.textContent), false);


  const inspectBtn = popover.findAll((n) => n.tagName === 'BUTTON' && n.textContent === 'Inspect')[0];
  assert.ok(inspectBtn, 'expected Inspect button in object popover');
  inspectBtn.click();


  const longCard = rootEl.findAll((n) => n.getAttribute('data-caption-view') === 'long' && n.getAttribute('data-caption-schema') === CAPSULE_CAPTION_SCHEMA)[0];
  assert.ok(longCard, 'inspect drawer must render expanded darkmatter.capsule_caption.v1 card');
  assert.equal(longCard.getAttribute('data-epistemic-tier'), 'claimed');
  for (const dim of ['what_is_different', 'why', 'impact', 'current_certainty', 'remaining_work']) {
    const dd = longCard.findAll((n) => n.getAttribute('data-caption-dimension') === dim)[0];
    assert.ok(dd && dd.textContent.length > 0, `missing dimension ${dim} in inspector`);
    assert.equal(containsDisallowedConfidentVerb(dd.textContent), false, `inspector dimension ${dim} leaked confident verb`);
  }
  assert.equal(longCard.findAll((n) => n.getAttribute('data-caption-section') === 'risks').length, 1);
  assert.equal(longCard.findAll((n) => n.getAttribute('data-caption-section') === 'unclassified').length, 1);


  const v25Chip = longCard.findAll((n) => n.getAttribute('data-evidence-locator-id') === 'V-25')[0];
  assert.ok(v25Chip && !v25Chip.disabled, 'V-25 evidence locator chip must be clickable');
  v25Chip.click();
  assert.equal(handle.getStateSnapshot().selectedCanonicalId, 'demo::task_verification::V-25');


  const exp = exportSharedFrontend({ writeFiles: false, sourceCommit: 'captions-25-test' });
  assert.equal(exp.status, 'ok');
  const conf = validateSuperstructureConformance({
    version: SUPERSTRUCTURE_VERSION,
    engineContract: SUPERSTRUCTURE_ENGINE_CONTRACT,
    handle,
    manifest: exp.manifest,
  });
  assert.equal(conf.ok, true, `conformance failed: ${conf.errors.join('; ')}`);

  handle.unmount();
});
