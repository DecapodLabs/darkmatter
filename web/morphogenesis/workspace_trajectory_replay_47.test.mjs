import test from 'node:test';
import assert from 'node:assert/strict';

import {
  TRAJECTORY_REPLAY_SCHEMA,
  TRAJECTORY_LINK_KINDS,
  TRAJECTORY_EVIDENCE_STATES,
  createSyntheticEvidenceChangeFixture,
  evaluateDecisionEvidenceReview,
  createTrajectoryReplayController,
} from './workspace_substrate.js';
import { mountTrajectoryReplayPanel } from './workspace_shell.js';

class MinimalNode {
  constructor(tag, doc) {
    this.tagName = String(tag).toUpperCase();
    this.ownerDocument = doc;
    this.className = '';
    this.children = [];
    this.attributes = new Map();
    this.listeners = new Map();
    this._text = '';
    this.value = '';
    this.type = '';
    this.disabled = false;
    this.parentNode = null;
  }
  get firstChild() {
    return this.children[0] || null;
  }
  get textContent() {
    if (this.children.length === 0) return this._text;
    return this._text + this.children.map((c) => c.textContent).join('');
  }
  set textContent(v) {
    this.children = [];
    this._text = String(v);
  }
  appendChild(child) {
    child.parentNode = this;
    this.children.push(child);
    return child;
  }
  removeChild(child) {
    const idx = this.children.indexOf(child);
    if (idx !== -1) {
      this.children.splice(idx, 1);
      child.parentNode = null;
    }
    return child;
  }
  setAttribute(k, v) {
    this.attributes.set(k, String(v));
    if (k === 'class') this.className = String(v);
  }
  getAttribute(k) {
    return this.attributes.has(k) ? this.attributes.get(k) : null;
  }
  addEventListener(type, fn) {
    if (!this.listeners.has(type)) this.listeners.set(type, []);
    this.listeners.get(type).push(fn);
  }
  removeEventListener(type, fn) {
    const list = this.listeners.get(type) || [];
    const idx = list.indexOf(fn);
    if (idx !== -1) list.splice(idx, 1);
  }
  dispatch(type, eventObj = {}) {
    let prevented = false;
    const ev = {
      target: this,
      preventDefault() { prevented = true; },
      ...eventObj,
    };
    for (const fn of [...(this.listeners.get(type) || [])]) {
      fn(ev);
    }
    return { prevented };
  }
  focus() {
    this.ownerDocument.activeElement = this;
  }
  findAll(predicate, out = []) {
    if (predicate(this)) out.push(this);
    for (const c of this.children) c.findAll(predicate, out);
    return out;
  }
  querySelectorAll(selector) {
    const attr = selector.match(/^\[([\w-]+)(?:="([^"]*)")?\]$/);
    if (attr) {
      return this.findAll((node) => {
        const val = node.getAttribute(attr[1]);
        return attr[2] === undefined ? val !== null : val === attr[2];
      });
    }
    if (selector.startsWith('.')) {
      const cls = selector.slice(1);
      return this.findAll((node) => node.className.split(/\s+/).includes(cls));
    }
    return [];
  }
  querySelector(selector) {
    return this.querySelectorAll(selector)[0] || null;
  }
}

function createFakeDocument() {
  const doc = {
    activeElement: null,
    createElement(tag) {
      return new MinimalNode(tag, doc);
    },
  };
  return doc;
}

test('issue #47: step one decision at a time, highlight affected modules, scrub to start, distinguish recorded vs inferred, never execute actions', () => {
  const fixture = createSyntheticEvidenceChangeFixture();
  assert.equal(fixture.schema, TRAJECTORY_REPLAY_SCHEMA);
  assert.equal(fixture.offline, true);
  assert.equal(fixture.read_only, true);
  assert.deepEqual(TRAJECTORY_LINK_KINDS, ['recorded_observation', 'inferred_link']);
  assert.deepEqual(TRAJECTORY_EVIDENCE_STATES, ['supported', 'missing', 'disputed', 'partial', 'withheld']);

  const ctrl = createTrajectoryReplayController(fixture);
  let st = ctrl.getState();
  assert.equal(st.stepIndex, 0);
  assert.equal(st.stepCount, 4);
  assert.deepEqual(st.highlightedModules, ['src/http_pool']);
  assert.equal(st.currentEvent.link_kind, 'recorded_observation');

  // Step 1: explicit dependency decision with recorded action
  st = ctrl.stepNext();
  assert.equal(st.stepIndex, 1);
  assert.equal(st.currentEvent.id, 'evt-dec-batch-workaround');
  assert.deepEqual(st.highlightedModules, ['src/http_pool', 'src/batch_queue']);
  assert.equal(st.currentEvent.link_kind, 'recorded_observation');
  assert.equal(st.currentEvent.has_recorded_action, true);
  assert.equal(st.currentEvent.action_executed, false);

  // Attempting to execute a recorded action is strictly blocked
  const execRes = ctrl.executeRecordedAction();
  assert.equal(execRes.executed, false);
  assert.equal(execRes.blocked, true);
  assert.equal(execRes.read_only, true);
  assert.equal(ctrl.getState().executedActions, 0);

  // Step 2: informational citation with inferred link
  st = ctrl.stepNext();
  assert.equal(st.stepIndex, 2);
  assert.equal(st.currentEvent.id, 'evt-dec-telemetry-note');
  assert.deepEqual(st.highlightedModules, ['src/telemetry']);
  assert.equal(st.currentEvent.link_kind, 'inferred_link');

  // Step 3: correction event
  st = ctrl.stepNext();
  assert.equal(st.stepIndex, 3);
  assert.equal(st.currentEvent.id, 'evt-corr-stream-cap');
  assert.deepEqual(st.highlightedModules, ['src/http_pool']);

  // Scrub back to start
  st = ctrl.scrubToStart();
  assert.equal(st.stepIndex, 0);
  assert.equal(st.currentEvent.id, 'evt-obs-stream-cap');
  assert.deepEqual(st.highlightedModules, ['src/http_pool']);
});

test('issue #47: review suggested appears ONLY for explicit dependency at current revision, never informational citation or original revision', () => {
  const fixture = createSyntheticEvidenceChangeFixture();
  const ctrl = createTrajectoryReplayController(fixture);

  // At original revision: neither decision shows "review suggested"
  let st = ctrl.getState();
  assert.equal(st.activeRevision.key, 'original');
  const origDep = st.events.find((e) => e.id === 'evt-dec-batch-workaround');
  const origInfo = st.events.find((e) => e.id === 'evt-dec-telemetry-note');
  assert.equal(origDep.review_suggested, false);
  assert.equal(origDep.review_label, '');
  assert.equal(origInfo.review_suggested, false);
  assert.equal(origInfo.review_label, '');

  // Select the explicit dependency decision and a module at original revision
  ctrl.selectEvent('evt-dec-batch-workaround', { openDetails: true, moduleId: 'src/batch_queue', focus: 'event:evt-dec-batch-workaround' });
  st = ctrl.getState();
  assert.equal(st.detailsOpen, true);
  assert.equal(st.selectedEventId, 'evt-dec-batch-workaround');
  assert.equal(st.selectedModuleId, 'src/batch_queue');
  assert.match(st.selectedEvent.details.recorded_reason, /batches of 4/);

  // Move to current revision: ONLY explicit dependency gets "review suggested"
  st = ctrl.setRevision('current');
  assert.equal(st.activeRevision.key, 'current');
  assert.equal(st.hasPriorSelection, true);
  const curDep = st.events.find((e) => e.id === 'evt-dec-batch-workaround');
  const curInfo = st.events.find((e) => e.id === 'evt-dec-telemetry-note');
  assert.equal(curDep.review_suggested, true);
  assert.equal(curDep.review_label, 'review suggested');
  assert.match(curDep.details.correction_reason, /32 concurrent streams/);
  assert.equal(curInfo.review_suggested, false);
  assert.equal(curInfo.review_label, '');

  // Move to another step while at current revision, then return to exact prior selection
  ctrl.stepNext();
  ctrl.selectModule('src/telemetry');
  assert.equal(ctrl.getState().stepIndex, 2);

  st = ctrl.returnToPriorSelection();
  assert.equal(st.activeRevision.key, 'original');
  assert.equal(st.activeRevision.revision_sha, fixture.revisions.original.revision_sha);
  assert.equal(st.activeRevision.tree_sha, fixture.revisions.original.tree_sha);
  assert.equal(st.stepIndex, 1);
  assert.equal(st.selectedEventId, 'evt-dec-batch-workaround');
  assert.equal(st.selectedModuleId, 'src/batch_queue');
  assert.equal(st.detailsOpen, true);
  assert.equal(st.focusTarget, 'event:evt-dec-batch-workaround');
});

test('issue #47 negative cases: unrelated citation, fork divergence, missing/disputed/partial evidence, signed observation non-authorization, zero hidden identifiers or counts', () => {
  const assumptions = [
    {
      id: 'asm-main-corr',
      statement: 'Main assumption v1',
      evidence_status: 'supported',
      correction: {
        revision_key: 'current',
        revision_sha: 'b'.repeat(40),
        fork_id: 'fork-other',
        corrected_statement: 'Changed only on fork-other',
        recorded_reason: 'Divergent branch experiment',
        evidence_status: 'supported',
      },
    },
    {
      id: 'asm-unchanged',
      statement: 'Unchanged unrelated assumption',
      evidence_status: 'supported',
    },
    {
      id: 'asm-disputed',
      statement: 'Disputed latency bound',
      evidence_status: 'disputed',
      correction: {
        revision_key: 'current',
        revision_sha: 'b'.repeat(40),
        fork_id: 'main',
        corrected_statement: 'Conflicting latency measurements',
        recorded_reason: 'Two benchmarks disagree',
        evidence_status: 'disputed',
      },
    },
    {
      id: 'asm-partial',
      statement: 'Partial benchmark coverage',
      evidence_status: 'partial',
    },
    {
      id: 'asm-secret-999',
      statement: 'TOP-SECRET-ASSUMPTION-TEXT',
      restricted: true,
    },
  ];

  // 1. Unrelated citation -> never review suggested
  const unrelated = evaluateDecisionEvidenceReview({
    id: 'dec-unrelated',
    evidence_status: 'supported',
    assumption_links: [{ assumption_id: 'asm-unchanged', relation: 'explicit_dependency' }],
  }, { assumptions, activeRevisionKey: 'current', activeRevisionSha: 'b'.repeat(40), activeForkId: 'main' });
  assert.equal(unrelated.review_suggested, false);
  assert.equal(unrelated.review_label, '');

  // 2. Fork divergence -> correction on fork-other must NOT trigger review suggested on main
  const forkDiverged = evaluateDecisionEvidenceReview({
    id: 'dec-fork-check',
    evidence_status: 'supported',
    assumption_links: [{ assumption_id: 'asm-main-corr', relation: 'explicit_dependency' }],
  }, { assumptions, activeRevisionKey: 'current', activeRevisionSha: 'b'.repeat(40), activeForkId: 'main' });
  assert.equal(forkDiverged.review_suggested, false);
  assert.equal(forkDiverged.review_label, '');

  // 3. Missing evidence -> preserves uncertainty
  const missingEv = evaluateDecisionEvidenceReview({
    id: 'dec-missing',
    evidence_status: 'missing',
    assumption_links: [{ assumption_id: 'asm-does-not-exist', relation: 'explicit_dependency' }],
  }, { assumptions, activeRevisionKey: 'current', activeRevisionSha: 'b'.repeat(40), activeForkId: 'main' });
  assert.equal(missingEv.evidence_status, 'missing');
  assert.equal(missingEv.uncertainty, true);
  assert.match(missingEv.uncertainty_note, /missing/i);

  // 4. Disputed evidence -> preserves uncertainty
  const disputedEv = evaluateDecisionEvidenceReview({
    id: 'dec-disputed',
    evidence_status: 'supported',
    assumption_links: [{ assumption_id: 'asm-disputed', relation: 'explicit_dependency' }],
  }, { assumptions, activeRevisionKey: 'current', activeRevisionSha: 'b'.repeat(40), activeForkId: 'main' });
  assert.equal(disputedEv.evidence_status, 'disputed');
  assert.equal(disputedEv.uncertainty, true);
  assert.match(disputedEv.uncertainty_note, /disputed/i);

  // 5. Partial evidence -> preserves uncertainty
  const partialEv = evaluateDecisionEvidenceReview({
    id: 'dec-partial',
    evidence_status: 'supported',
    assumption_links: [{ assumption_id: 'asm-partial', relation: 'explicit_dependency' }],
  }, { assumptions, activeRevisionKey: 'current', activeRevisionSha: 'b'.repeat(40), activeForkId: 'main' });
  assert.equal(partialEv.evidence_status, 'partial');
  assert.equal(partialEv.uncertainty, true);
  assert.match(partialEv.uncertainty_note, /partial/i);

  // 6. Signed observation is NEVER authorization (even if adversarial payload sets authorized: true)
  const signedObs = evaluateDecisionEvidenceReview({
    id: 'obs-signed',
    kind: 'signed_observation',
    signed: true,
    signature: 'sig:ed25519:abc123',
    authorized: true,
    evidence_status: 'supported',
  }, { assumptions, activeRevisionKey: 'current', activeRevisionSha: 'b'.repeat(40), activeForkId: 'main' });
  assert.equal(signedObs.is_authorization, false);
  assert.equal(signedObs.authorization_status, 'not_authorization');
  assert.equal(signedObs.observation_badge, 'Signed observation (not authorization)');

  // 7. Zero hidden identifiers or counts for restricted records
  const restrictedCtrl = createTrajectoryReplayController({
    revisions: { original: { key: 'original', label: 'Orig', revision_sha: 'a'.repeat(40) } },
    assumptions,
    events: [
      { id: 'hidden-secret-id-1', title: 'Secret Event 1', restricted: true },
      { id: 'hidden-secret-id-2', title: 'Secret Event 2', redacted: true },
      {
        id: 'evt-public',
        title: 'Public step',
        evidence_status: 'supported',
        assumption_links: [{ assumption_id: 'asm-secret-999', relation: 'explicit_dependency' }],
      },
    ],
  });
  const restrictedJson = JSON.stringify(restrictedCtrl.getState());
  assert.equal(restrictedJson.includes('hidden-secret-id-1'), false);
  assert.equal(restrictedJson.includes('hidden-secret-id-2'), false);
  assert.equal(restrictedJson.includes('Secret Event'), false);
  assert.equal(restrictedJson.includes('asm-secret-999'), false);
  assert.equal(restrictedJson.includes('TOP-SECRET-ASSUMPTION-TEXT'), false);
  assert.equal(restrictedCtrl.getState().hasRestrictedDetails, true);
  assert.equal(restrictedCtrl.getState().stepCount, 1);
});

test('issue #47 DOM + keyboard navigation + offline zero-network / zero-writes + details behind selection', () => {
  const originalFetch = globalThis.fetch;
  let fetchCalls = 0;
  globalThis.fetch = () => {
    fetchCalls += 1;
    throw new Error('Network access forbidden during offline fixture replay');
  };

  try {
    const doc = createFakeDocument();
    const container = doc.createElement('div');
    const highlightedLog = [];
    const fixture = createSyntheticEvidenceChangeFixture();
    const ctrl = createTrajectoryReplayController(fixture);

    const mounted = mountTrajectoryReplayPanel({
      container,
      controller: ctrl,
      doc,
      onHighlightModules: (mods) => highlightedLog.push([...mods]),
    });

    // Details must be hidden behind selection initially
    assert.equal(mounted.panel.querySelector('[data-replay-details]'), null);
    assert.equal(mounted.panel.textContent.includes('Queue outbound requests in batches of 4'), false);

    // Signed observation must NEVER be displayed as authorization
    assert.equal(mounted.panel.textContent.includes('Signed observation (not authorization)'), true);
    assert.equal(/\bAuthorized\b/.test(mounted.panel.textContent), false);

    // Keyboard: ArrowRight steps to decision 1 (explicit dependency)
    mounted.panel.dispatch('keydown', { key: 'ArrowRight' });
    assert.equal(ctrl.getState().stepIndex, 1);
    assert.deepEqual(highlightedLog.at(-1), ['src/http_pool', 'src/batch_queue']);

    // Keyboard: Enter opens details behind selection -> recorded reason visible, action read-only
    mounted.panel.dispatch('keydown', { key: 'Enter' });
    const detailsEl = mounted.panel.querySelector('[data-replay-details="evt-dec-batch-workaround"]');
    assert.ok(detailsEl, 'details panel opens after selection');
    assert.match(detailsEl.textContent, /batches of 4/);
    assert.ok(detailsEl.querySelector('[data-replay-action-readonly="true"]'));

    // Keyboard: 'r' switches to current revision -> "review suggested" ONLY on explicit dependency
    mounted.panel.dispatch('keydown', { key: 'r' });
    assert.equal(ctrl.getState().activeRevision.key, 'current');
    const depRow = mounted.panel.querySelector('[data-replay-event-id="evt-dec-batch-workaround"]');
    const infoRow = mounted.panel.querySelector('[data-replay-event-id="evt-dec-telemetry-note"]');
    assert.equal(depRow.getAttribute('data-replay-review-suggested'), 'true');
    assert.equal(depRow.querySelector('[data-review-suggested-badge="true"]').textContent, 'review suggested');
    assert.equal(infoRow.getAttribute('data-replay-review-suggested'), 'false');
    assert.equal(infoRow.querySelector('[data-review-suggested-badge="true"]'), null);
    assert.equal(infoRow.textContent.includes('review suggested'), false);

    // Keyboard: Escape returns to exact prior selection at original revision
    mounted.panel.dispatch('keydown', { key: 'Escape' });
    assert.equal(ctrl.getState().activeRevision.key, 'original');
    assert.equal(ctrl.getState().stepIndex, 1);
    assert.equal(ctrl.getState().selectedEventId, 'evt-dec-batch-workaround');
    assert.equal(ctrl.getState().detailsOpen, true);
    assert.equal(doc.activeElement?.getAttribute?.('data-replay-event-id'), 'evt-dec-batch-workaround');

    // Keyboard: Home scrubs back to start
    mounted.panel.dispatch('keydown', { key: 'Home' });
    assert.equal(ctrl.getState().stepIndex, 0);
    assert.deepEqual(highlightedLog.at(-1), ['src/http_pool']);

    // Zero network calls and zero executed actions
    assert.equal(fetchCalls, 0);
    assert.equal(ctrl.getState().executedActions, 0);

    mounted.destroy();
  } finally {
    globalThis.fetch = originalFetch;
  }
});
