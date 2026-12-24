import test from 'node:test';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import fs from 'node:fs';
import { performance } from 'node:perf_hooks';

import {
  VERIFICATION_EVIDENCE_PROJECTION_SCHEMA,
  VERIFICATION_EVIDENCE_STATES,
  projectVerificationEvidenceRecord,
  projectVerificationEvidenceBatch,
  projectWorkInspection,
  mountDarkmatter,
} from './darkmatter-ui.js';
import {
  evaluateVerificationApplicability,
  projectFormalPropertyRecords,
} from './morphogenesis/workspace_substrate.js';

const HEAD_SHA = '1111111111111111111111111111111111111111';
const PRIOR_SHA = '2222222222222222222222222222222222222222';
const TREE_SHA = '3333333333333333333333333333333333333333';
const BASE_SHA = '4444444444444444444444444444444444444444';

function createFakeDocument() {
  class FakeNode {
    constructor(tag) {
      this.tagName = String(tag || 'DIV').toUpperCase();
      this.children = [];
      this.parentNode = null;
      this.attributes = new Map();
      this.listeners = new Map();
      this.style = {};
      this.dataset = {};
      this.className = '';
      this.id = '';
      this.value = '';
      this.type = '';
      this.disabled = false;
      this.selected = false;
      this.tabIndex = -1;
      this._textContent = '';
    }
    get firstChild() { return this.children[0] || null; }
    get textContent() {
      if (this.children.length === 0) return this._textContent;
      return this._textContent + this.children.map((c) => c.textContent).join('');
    }
    set textContent(v) {
      this.children = [];
      this._textContent = String(v ?? '');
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
    setAttribute(k, v) {
      const key = String(k);
      const val = String(v);
      this.attributes.set(key, val);
      if (key === 'class') this.className = val;
      if (key === 'id') this.id = val;
    }
    getAttribute(k) {
      const key = String(k);
      if (key === 'class') return this.className;
      if (key === 'id') return this.id || null;
      return this.attributes.has(key) ? this.attributes.get(key) : null;
    }
    removeAttribute(k) {
      this.attributes.delete(String(k));
    }
    addEventListener(type, fn) {
      if (!this.listeners.has(type)) this.listeners.set(type, new Set());
      this.listeners.get(type).add(fn);
    }
    removeEventListener(type, fn) {
      this.listeners.get(type)?.delete(fn);
    }
    dispatch(type, ev = {}) {
      const event = {
        type,
        target: ev.target || this,
        currentTarget: this,
        preventDefault() {},
        stopPropagation() {},
        ...ev,
      };
      for (const fn of [...(this.listeners.get(type) || [])]) fn(event);
    }
    focus() {
      this.ownerDocument.activeElement = this;
    }
    contains(target) {
      if (target === this) return true;
      return this.children.some((c) => c.contains(target));
    }
    findAll(pred, acc = []) {
      if (pred(this)) acc.push(this);
      for (const c of this.children) c.findAll(pred, acc);
      return acc;
    }
  }

  const doc = {
    activeElement: null,
    createElement(tag) {
      const n = new FakeNode(tag);
      n.ownerDocument = doc;
      return n;
    },
    createElementNS(_ns, tag) {
      const n = new FakeNode(tag);
      n.ownerDocument = doc;
      return n;
    },
    createTextNode(text) {
      const n = new FakeNode('#text');
      n.ownerDocument = doc;
      n._textContent = String(text ?? '');
      return n;
    },
  };
  return doc;
}

// Frozen synthetic qualification fixture corpus for #134.
// All identifiers, SHAs, receipts, and repository names are synthetic.
export const FROZEN_ASSURANCE_FIXTURE_134 = Object.freeze({
  fixture_id: 'darkmatter.assurance_presentation_134.frozen.v1',
  source: Object.freeze({
    mode: 'local_sqlite',
    repository: 'org/synth-assurance-134',
    checkout_id: 'synth-checkout-134',
    freshness: 'live',
    read_only: true,
    head_commit: HEAD_SHA,
    head_sha: HEAD_SHA.slice(0, 12),
    watermark: 'seq:1340',
  }),
  cases: Object.freeze([
    Object.freeze({
      case_id: 'case_known_good',
      expected_state: 'known_good',
      record: Object.freeze({
        id: 'prf_134_known_good',
        target_ref: 'task_known_good',
        task_id: 'task_known_good',
        kind: 'proof_event',
        status: 'verified',
        recorded_status: 'passed',
        applicability: 'current_verified',
        disposition: 'current_verified',
        canonical_bound: true,
        candidate_sha: HEAD_SHA,
        tree_sha: TREE_SHA,
        base_sha: BASE_SHA,
        policy_revision: 'pol-134-v1',
        receipt_id: 'rcpt_134_known_good',
        canonical_source: 'sqlite:proof_events/prf_134_known_good',
        assurance_class: 'canonical_validation_gate',
        producer: 'decapod-validate',
        environment: 'darwin-arm64',
        summary: 'Full verification gate passed at active HEAD',
        recorded_at: '2026-12-23T12:00:00Z',
        observed_at: '2026-12-23T12:00:01Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_known_good',
        subject_ref: 'internal/snapshot',
        provider_status: 'observed',
        channel: 'formal_verification',
        result: 'passed',
        evidence_revision: HEAD_SHA,
        assurance_class: 'canonical_validation_gate',
      }),
    }),
    Object.freeze({
      case_id: 'case_bounded_observed',
      expected_state: 'bounded_observed',
      record: Object.freeze({
        id: 'prf_134_bounded',
        target_ref: 'task_bounded',
        task_id: 'task_bounded',
        kind: 'proof_event',
        status: 'verified',
        recorded_status: 'passed',
        applicability: 'current_verified',
        disposition: 'bounded_observed',
        canonical_bound: true,
        candidate_sha: HEAD_SHA,
        receipt_id: 'rcpt_134_bounded',
        assurance_class: 'bounded_observed',
        coverage_scope: 'Bounded depth=8 over 256 synthetic state transitions',
        limitations: Object.freeze(['Does not establish universal proof beyond depth 8']),
        producer: 'bounded-explorer',
        environment: 'sandbox-deterministic',
        summary: 'Bounded state exploration observed no violation within depth 8',
        recorded_at: '2026-12-23T12:01:00Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_bounded',
        subject_ref: 'internal/manifold',
        provider_status: 'observed',
        channel: 'bounded_exploration',
        result: 'passed',
        evidence_revision: HEAD_SHA,
        assurance_class: 'bounded_observed',
        coverage_scope: 'Bounded depth=8 over 256 synthetic state transitions',
        limitations: Object.freeze(['Does not establish universal proof beyond depth 8']),
      }),
    }),
    Object.freeze({
      case_id: 'case_conditional',
      expected_state: 'conditional',
      record: Object.freeze({
        id: 'prf_134_conditional',
        target_ref: 'task_conditional',
        task_id: 'task_conditional',
        kind: 'proof_event',
        status: 'verified',
        recorded_status: 'conditional',
        applicability: 'current_verified',
        canonical_bound: true,
        candidate_sha: HEAD_SHA,
        receipt_id: 'rcpt_134_conditional',
        assurance_class: 'conditional',
        conditions: Object.freeze([
          'Assumes loopback-only binding on 127.0.0.1',
          'Requires single-writer SQLite lease lock',
        ]),
        limitations: Object.freeze(['Unverified under multi-host concurrent writes']),
        summary: 'Property holds under explicit loopback and single-writer assumptions',
        recorded_at: '2026-12-23T12:02:00Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_conditional',
        subject_ref: 'internal/server',
        provider_status: 'observed',
        channel: 'validation',
        result: 'conditional',
        evidence_revision: HEAD_SHA,
        assurance_class: 'conditional',
        conditions: Object.freeze([
          'Assumes loopback-only binding on 127.0.0.1',
          'Requires single-writer SQLite lease lock',
        ]),
      }),
    }),
    Object.freeze({
      case_id: 'case_failed',
      expected_state: 'failed',
      record: Object.freeze({
        id: 'prf_134_failed',
        target_ref: 'task_failed',
        task_id: 'task_failed',
        kind: 'proof_event',
        status: 'failed',
        recorded_status: 'failed',
        applicability: 'failed',
        disposition: 'failed',
        canonical_bound: false,
        candidate_sha: HEAD_SHA,
        receipt_id: 'rcpt_134_failed',
        assurance_class: 'canonical_validation_gate',
        summary: 'Invariant test failed with counterexample on revision HEAD',
        recorded_at: '2026-12-23T12:03:00Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_failed',
        subject_ref: 'internal/server',
        provider_status: 'observed',
        channel: 'validation',
        result: 'failed',
        evidence_revision: HEAD_SHA,
      }),
    }),
    Object.freeze({
      case_id: 'case_failed_revoked',
      expected_state: 'failed',
      record: Object.freeze({
        id: 'prf_134_revoked',
        target_ref: 'task_revoked',
        task_id: 'task_revoked',
        kind: 'proof_event',
        status: 'verified',
        recorded_status: 'passed',
        applicability: 'current_verified',
        canonical_bound: true,
        revoked: true,
        revoked_by_event_id: 'ev_revoke_134',
        candidate_sha: HEAD_SHA,
        receipt_id: 'rcpt_134_revoked',
        summary: 'Previously passing receipt revoked by superseding event',
        recorded_at: '2026-12-23T12:03:30Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_revoked',
        subject_ref: 'internal/server',
        provider_status: 'observed',
        channel: 'validation',
        result: 'passed',
        revoked: true,
        evidence_revision: HEAD_SHA,
      }),
    }),
    Object.freeze({
      case_id: 'case_missing',
      expected_state: 'missing',
      record: Object.freeze({
        id: 'prf_134_missing',
        target_ref: 'task_missing',
        task_id: 'task_missing',
        kind: 'proof_event',
        status: 'missing',
        recorded_status: 'missing',
        applicability: 'missing',
        canonical_bound: false,
        candidate_sha: '',
        summary: 'Required verification receipt is missing from the store',
        recorded_at: '2026-12-23T12:04:00Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_missing',
        subject_ref: 'internal/bundle',
        provider_status: 'missing',
        channel: 'validation',
        result: 'missing',
        evidence_revision: '',
      }),
    }),
    Object.freeze({
      case_id: 'case_missing_unbound_pass',
      expected_state: 'missing',
      record: Object.freeze({
        id: 'prf_134_unbound',
        target_ref: 'task_unbound',
        task_id: 'task_unbound',
        kind: 'proof_event',
        status: 'verified',
        recorded_status: 'passed',
        applicability: 'current_verified',
        canonical_bound: true,
        candidate_sha: '',
        summary: 'Unbound passing claim without candidate SHA',
        recorded_at: '2026-12-23T12:04:30Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_unbound',
        subject_ref: 'internal/bundle',
        provider_status: 'observed',
        channel: 'validation',
        result: 'passed',
        evidence_revision: '',
      }),
    }),
    Object.freeze({
      case_id: 'case_stale',
      expected_state: 'stale',
      record: Object.freeze({
        id: 'prf_134_stale',
        target_ref: 'task_stale',
        task_id: 'task_stale',
        kind: 'proof_event',
        status: 'verified',
        recorded_status: 'passed',
        applicability: 'current_verified',
        canonical_bound: true,
        candidate_sha: PRIOR_SHA,
        receipt_id: 'rcpt_134_prior_rev',
        assurance_class: 'canonical_validation_gate',
        summary: 'Receipt passed on prior commit and mismatches active HEAD (#10)',
        recorded_at: '2026-12-23T11:30:00Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_stale',
        subject_ref: 'internal/snapshot',
        provider_status: 'observed',
        channel: 'formal_verification',
        result: 'passed',
        evidence_revision: PRIOR_SHA,
      }),
    }),
    Object.freeze({
      case_id: 'case_not_executed',
      expected_state: 'not_executed',
      record: Object.freeze({
        id: 'prf_134_not_executed',
        target_ref: 'task_not_executed',
        task_id: 'task_not_executed',
        kind: 'proof_event',
        status: 'not_executed',
        recorded_status: 'not_executed',
        applicability: 'not_executed',
        canonical_bound: false,
        candidate_sha: HEAD_SHA,
        summary: 'Verification check was not executed in this run',
        recorded_at: '2026-12-23T12:05:00Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_not_executed',
        subject_ref: 'internal/lenses',
        provider_status: 'not_executed',
        channel: 'validation',
        result: 'not_executed',
        evidence_revision: HEAD_SHA,
      }),
    }),
    Object.freeze({
      case_id: 'case_unsupported',
      expected_state: 'unsupported',
      record: Object.freeze({
        id: 'prf_134_unsupported',
        target_ref: 'task_unsupported',
        task_id: 'task_unsupported',
        kind: 'proof_event',
        status: 'unsupported',
        recorded_status: 'unsupported',
        applicability: 'unsupported',
        canonical_bound: false,
        candidate_sha: HEAD_SHA,
        assurance_class: 'unsupported',
        summary: 'Requested formal solver is unsupported on this target',
        recorded_at: '2026-12-23T12:06:00Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_unsupported',
        subject_ref: 'internal/formal',
        provider_status: 'unsupported',
        channel: 'formal_verification',
        result: 'unsupported',
        evidence_revision: HEAD_SHA,
      }),
    }),
    Object.freeze({
      case_id: 'case_incomplete',
      expected_state: 'incomplete',
      record: Object.freeze({
        id: 'prf_134_incomplete',
        target_ref: 'task_incomplete',
        task_id: 'task_incomplete',
        kind: 'proof_event',
        status: 'verified',
        recorded_status: 'incomplete',
        applicability: 'current_verified',
        canonical_bound: true,
        incomplete: true,
        coverage_complete: false,
        candidate_sha: HEAD_SHA,
        coverage_scope: 'Partial scan stopped at byte budget (42/unknown files)',
        limitations: Object.freeze(['Remaining modules unexamined; total coverage unknown']),
        summary: 'Partial verification terminated before complete coverage',
        recorded_at: '2026-12-23T12:07:00Z',
      }),
      substrate_input: Object.freeze({
        property_id: 'prop_incomplete',
        subject_ref: 'internal/manifold',
        provider_status: 'observed',
        channel: 'validation',
        result: 'incomplete',
        incomplete: true,
        evidence_revision: HEAD_SHA,
        coverage_scope: 'Partial scan stopped at byte budget (42/unknown files)',
      }),
    }),
  ]),
});

// Independent oracle computed strictly from raw frozen fixture attributes (never calls SUT).
function computeIndependentExpectedOutcome(entry, activeHeadSha) {
  const r = entry.record;
  const cand = String(r.candidate_sha || '').toLowerCase();
  const head = String(activeHeadSha || '').toLowerCase();
  const recStatus = String(r.recorded_status || r.status || '').toLowerCase();
  const cls = String(r.assurance_class || '').toLowerCase();
  const hasConditions = Array.isArray(r.conditions) && r.conditions.length > 0;
  const isIncomplete = r.incomplete === true || r.coverage_complete === false || recStatus === 'incomplete' || recStatus === 'partial';

  let state = 'missing';
  if (r.revoked === true || recStatus === 'failed' || r.status === 'failed') {
    state = 'failed';
  } else if (cand && head && cand !== head) {
    state = 'stale';
  } else if (recStatus === 'not_executed' || recStatus === 'not_run' || recStatus === 'skipped') {
    state = 'not_executed';
  } else if (recStatus === 'unsupported' || cls === 'unsupported') {
    state = 'unsupported';
  } else if (isIncomplete) {
    state = 'incomplete';
  } else if (!cand || recStatus === 'missing') {
    state = 'missing';
  } else if (recStatus === 'conditional' || cls === 'conditional' || hasConditions) {
    state = 'conditional';
  } else if (cls === 'bounded_observed' || recStatus === 'bounded_observed') {
    state = 'bounded_observed';
  } else if ((recStatus === 'passed' || recStatus === 'verified') && r.canonical_bound === true && cand === head) {
    state = 'known_good';
  }

  return Object.freeze({
    case_id: entry.case_id,
    record_id: r.id,
    expected_state: state,
    expect_verified_current: state === 'known_good',
    expect_universal_proof: state === 'known_good',
    expect_emerald_badge: state === 'known_good',
    expect_current_verified_readback: state === 'known_good',
    expect_coverage_scope_preserved: Boolean(r.coverage_scope),
    expect_conditions_preserved: hasConditions,
    expect_limitations_preserved: Array.isArray(r.limitations) && r.limitations.length > 0,
    expect_no_fabricated_percentage: state === 'incomplete',
  });
}

function percentile(sortedValues, p) {
  if (sortedValues.length === 0) return 0;
  const idx = Math.min(sortedValues.length - 1, Math.max(0, Math.ceil((p / 100) * sortedValues.length) - 1));
  return Number(sortedValues[idx].toFixed(4));
}

function buildSnapshotForFixture() {
  const records = FROZEN_ASSURANCE_FIXTURE_134.cases.map((c) => ({ ...c.record }));
  const tasks = FROZEN_ASSURANCE_FIXTURE_134.cases.map((c) => ({
    id: c.record.task_id,
    title: `Task for ${c.case_id}`,
    status: 'done',
    verification_state: 'verified',
    candidate_sha: HEAD_SHA,
  }));
  const bindings = FROZEN_ASSURANCE_FIXTURE_134.cases.map((c) => ({
    id: `bind:${c.case_id}`,
    applicability: c.expected_state === 'failed' && c.record.revoked !== true
      ? 'contradicted'
      : (c.expected_state === 'not_executed' ? 'skipped' : 'applicable'),
    stage: 'proof_binding',
    criterion: { id: c.case_id, description: c.record.summary, required: true },
    candidate: {
      candidate_sha: c.record.candidate_sha,
      observed_head_sha: HEAD_SHA,
      historical_head: Boolean(c.record.candidate_sha && c.record.candidate_sha !== HEAD_SHA),
    },
    policy_custody: { policy_revision: 'pol-134-v1' },
    evidence: {
      evidence_id: c.record.id,
      record_kind: c.record.kind,
      recorded_status: c.record.recorded_status,
      assurance_class: c.record.assurance_class || '',
      coverage_scope: c.record.coverage_scope || '',
      conditions: c.record.conditions || [],
      limitations: c.record.limitations || [],
      incomplete: Boolean(c.record.incomplete),
      revoked: Boolean(c.record.revoked),
      canonical_bound: Boolean(c.record.canonical_bound),
      freshness: c.expected_state === 'stale' ? 'stale' : 'current',
    },
    progression: [
      { stage: 'required', status: 'done' },
      { stage: 'planned', status: 'done' },
      { stage: 'running', status: 'done' },
      { stage: 'result', status: c.record.recorded_status },
      { stage: 'proof_binding', status: c.expected_state },
    ],
  }));

  return {
    schema_version: 'darkmatter.snapshot.v1',
    generated_at: '2026-12-23T12:10:00Z',
    source: { ...FROZEN_ASSURANCE_FIXTURE_134.source },
    summary: {
      proofs_current_verified_count: 1,
      proofs_applicable_count: records.length,
    },
    tasks,
    workspaces: [],
    agents: [],
    events: [],
    knowledge: [],
    proofs: records,
    validation_constellation: {
      schema_version: 'darkmatter.validation_constellation.v1',
      read_only: true,
      repository: FROZEN_ASSURANCE_FIXTURE_134.source.repository,
      observed_head_sha: HEAD_SHA,
      source_mode: 'local_sqlite',
      source_freshness: 'live',
      summary: {
        conservative_readiness: 'blocked_contradicted',
        applicable: 1,
        stale: 1,
        missing_binding: 2,
        contradicted: 1,
        skipped: 1,
      },
      groups: [
        {
          id: 'grp_134_assurance',
          group_kind: 'obligation',
          title: 'Assurance Presentation Qualification Matrix (#134)',
          conservative_state: 'contradicted',
          required_checks_count: bindings.length,
          applicable_count: 1,
          bindings,
        },
      ],
      bindings,
      separated: {},
      contradictions: [],
    },
  };
}

export async function runAssuranceQualification134() {
  const canonicalFixtureJson = JSON.stringify(FROZEN_ASSURANCE_FIXTURE_134);
  const fixtureSha256 = crypto.createHash('sha256').update(canonicalFixtureJson).digest('hex');

  const records = FROZEN_ASSURANCE_FIXTURE_134.cases.map((c) => c.record);
  const batch = projectVerificationEvidenceBatch(records, FROZEN_ASSURANCE_FIXTURE_134.source);
  const snap = buildSnapshotForFixture();
  const workProj = projectWorkInspection(snap, {
    repoId: FROZEN_ASSURANCE_FIXTURE_134.source.repository,
    selectedRevision: HEAD_SHA,
  });
  const substrateProjected = projectFormalPropertyRecords(
    FROZEN_ASSURANCE_FIXTURE_134.cases.map((c) => c.substrate_input),
    HEAD_SHA,
  );

  // Mount actual Classic Proofs Inspection UI and inspect EVERY card + Inspector Readback Drawer.
  const doc = createFakeDocument();
  const container = doc.createElement('div');
  const handle = mountDarkmatter(container, {
    initialLens: 'proofs',
    fetchSnapshot: async () => snap,
  });

  const rows = [];
  try {
    await handle.refresh();
    const cards = container.findAll((n) => n.className.includes('dm-evidence-record'));
    const constBindings = container.findAll((n) => n.tagName === 'BUTTON' && n.getAttribute('data-binding-id'));

    for (let i = 0; i < FROZEN_ASSURANCE_FIXTURE_134.cases.length; i += 1) {
      const entry = FROZEN_ASSURANCE_FIXTURE_134.cases[i];
      const expected = computeIndependentExpectedOutcome(entry, HEAD_SHA);
      const observedProj = projectVerificationEvidenceRecord(entry.record, FROZEN_ASSURANCE_FIXTURE_134.source);
      const observedSub = substrateProjected[i].applicability;
      const observedWork = workProj.items.find((it) => it.task_id === entry.record.task_id);

      const card = cards.find((n) => n.textContent.includes(entry.record.summary));
      assert.ok(card, `Proofs lens must render card for ${entry.case_id}`);
      const cardStateAttr = card.getAttribute('data-verification-state');
      const cardHasEmerald = card.findAll((n) => n.className.includes('dm-badge--emerald')).length > 0;
      const cardScopeEl = card.findAll((n) => n.getAttribute('data-evidence-coverage-scope') !== null)[0];
      const cardCondEl = card.findAll((n) => n.getAttribute('data-evidence-conditions') !== null)[0];
      const cardUncEl = card.findAll((n) => n.getAttribute('data-evidence-uncertainty') !== null)[0];

      // Click card to open Provenance / Evidence Readback Drawer
      card.dispatch('click');
      const drawer = container.findAll((n) => n.getAttribute('data-drawer') === 'provenance')[0];
      assert.ok(drawer, `Inspector drawer must open for ${entry.case_id}`);
      const readbackFields = drawer.findAll((n) => n.className.includes('dm-evidence-fields'))[0];
      assert.ok(readbackFields, `Evidence readback fields must render for ${entry.case_id}`);
      const readbackStateAttr = readbackFields.getAttribute('data-verification-state');
      const drawerText = drawer.textContent;
      const readbackClaimsCurrentVerified = drawerText.includes('Current verified (canonical readback)');
      const hasFabricatedPct = /\b\d{1,3}%/.test(card.textContent) || /\b\d{1,3}%/.test(drawerText);

      // Check Validation Constellation binding projection
      const bindNode = constBindings.find((n) => n.getAttribute('data-binding-id') === `bind:${entry.case_id}`);
      assert.ok(bindNode, `Constellation binding must render for ${entry.case_id}`);
      const bindingStateAttr = bindNode.getAttribute('data-verification-state');
      const bindingHasEmerald = bindNode.findAll((n) => n.className.includes('dm-badge--emerald')).length > 0;

      rows.push({
        case_id: entry.case_id,
        record_id: entry.record.id,
        expected_state: expected.expected_state,
        observed_projection_state: observedProj.state,
        observed_card_state: cardStateAttr,
        observed_readback_state: readbackStateAttr,
        observed_constellation_state: bindingStateAttr,
        observed_substrate_state: observedSub.assurance_state,
        expected_verified_current: expected.expect_verified_current,
        observed_verified_current: observedProj.verified_current,
        observed_substrate_verified: observedSub.verified,
        observed_work_accepted_fact: Boolean(observedWork?.accepted_fact),
        card_has_emerald: cardHasEmerald,
        constellation_has_emerald: bindingHasEmerald,
        readback_claims_current_verified: readbackClaimsCurrentVerified,
        coverage_scope_preserved: !expected.expect_coverage_scope_preserved || (Boolean(cardScopeEl) && drawerText.includes(entry.record.coverage_scope)),
        conditions_preserved: !expected.expect_conditions_preserved || (Boolean(cardCondEl) && entry.record.conditions.every((c) => drawerText.includes(c))),
        limitations_preserved: !expected.expect_limitations_preserved || (Boolean(cardUncEl) && entry.record.limitations.every((l) => drawerText.includes(l))),
        no_fabricated_percentage: !expected.expect_no_fabricated_percentage || (!hasFabricatedPct && observedProj.coverage_percent === null),
        pass: (
          observedProj.state === expected.expected_state
          && cardStateAttr === expected.expected_state
          && readbackStateAttr === expected.expected_state
          && bindingStateAttr === expected.expected_state
          && observedSub.assurance_state === expected.expected_state
          && observedProj.verified_current === expected.expect_verified_current
          && observedProj.universal_proof === expected.expect_universal_proof
          && observedSub.verified === expected.expect_verified_current
          && Boolean(observedWork?.accepted_fact) === expected.expect_verified_current
          && cardHasEmerald === expected.expect_emerald_badge
          && bindingHasEmerald === expected.expect_emerald_badge
          && readbackClaimsCurrentVerified === expected.expect_current_verified_readback
          && (!expected.expect_coverage_scope_preserved || (Boolean(cardScopeEl) && drawerText.includes(entry.record.coverage_scope)))
          && (!expected.expect_conditions_preserved || (Boolean(cardCondEl) && entry.record.conditions.every((c) => drawerText.includes(c))))
          && (!expected.expect_limitations_preserved || (Boolean(cardUncEl) && entry.record.limitations.every((l) => drawerText.includes(l))))
          && (!expected.expect_no_fabricated_percentage || (!hasFabricatedPct && observedProj.coverage_percent === null))
        ),
      });
    }
  } finally {
    handle.unmount();
  }

  // Display-path projection latency benchmark (after bounded JIT warmup)
  for (let w = 0; w < 5; w += 1) {
    projectVerificationEvidenceBatch(records, FROZEN_ASSURANCE_FIXTURE_134.source);
  }
  const batchIterations = 200;
  const batchSamples = [];
  for (let i = 0; i < batchIterations; i += 1) {
    const t0 = performance.now();
    projectVerificationEvidenceBatch(records, FROZEN_ASSURANCE_FIXTURE_134.source);
    batchSamples.push(performance.now() - t0);
  }
  batchSamples.sort((a, b) => a - b);

  // Measure live display-path redraw + drawer open on mounted Proofs view
  const refreshDoc = createFakeDocument();
  const refreshContainer = refreshDoc.createElement('div');
  const refreshHandle = mountDarkmatter(refreshContainer, { initialLens: 'proofs', fetchSnapshot: async () => snap });
  const refreshIterations = 80;
  const refreshSamples = [];
  try {
    for (let w = 0; w < 3; w += 1) {
      await refreshHandle.refresh({ force: true });
    }
    for (let i = 0; i < refreshIterations; i += 1) {
      const t0 = performance.now();
      await refreshHandle.refresh({ force: true });
      const firstCard = refreshContainer.findAll((n) => n.className.includes('dm-evidence-record'))[0];
      if (firstCard) firstCard.dispatch('click');
      refreshSamples.push(performance.now() - t0);
    }
  } finally {
    refreshHandle.unmount();
  }
  refreshSamples.sort((a, b) => a - b);

  const domIterations = 40;
  const domSamples = [];
  for (let w = 0; w < 2; w += 1) {
    const wd = createFakeDocument();
    const wc = wd.createElement('div');
    const wh = mountDarkmatter(wc, { initialLens: 'proofs', fetchSnapshot: async () => snap });
    await wh.refresh();
    wh.unmount();
  }
  for (let i = 0; i < domIterations; i += 1) {
    const t0 = performance.now();
    const d = createFakeDocument();
    const c = d.createElement('div');
    const h = mountDarkmatter(c, { initialLens: 'proofs', fetchSnapshot: async () => snap });
    await h.refresh();
    const firstCard = c.findAll((n) => n.className.includes('dm-evidence-record'))[0];
    if (firstCard) firstCard.dispatch('click');
    h.unmount();
    domSamples.push(performance.now() - t0);
  }
  domSamples.sort((a, b) => a - b);

  const latency = {
    pure_projection_batch: {
      iterations: batchIterations,
      records_per_run: records.length,
      p50_ms: percentile(batchSamples, 50),
      p95_ms: percentile(batchSamples, 95),
      max_ms: percentile(batchSamples, 100),
      budget_p95_ms: 5.0,
      within_budget: percentile(batchSamples, 95) <= 5.0,
    },
    mounted_proofs_refresh_path: {
      iterations: refreshIterations,
      records_per_run: records.length,
      p50_ms: percentile(refreshSamples, 50),
      p95_ms: percentile(refreshSamples, 95),
      max_ms: percentile(refreshSamples, 100),
      budget_p95_ms: 25.0,
      within_budget: percentile(refreshSamples, 95) <= 25.0,
    },
    mounted_proofs_display_path: {
      iterations: domIterations,
      records_per_run: records.length,
      p50_ms: percentile(domSamples, 50),
      p95_ms: percentile(domSamples, 95),
      max_ms: percentile(domSamples, 100),
      budget_p95_ms: 100.0,
      within_budget: percentile(domSamples, 95) <= 100.0,
    },
  };

  return {
    schema_version: 'darkmatter.qualification.assurance_presentation_134.v1',
    issue: '#134',
    projection_schema: VERIFICATION_EVIDENCE_PROJECTION_SCHEMA,
    fixture_id: FROZEN_ASSURANCE_FIXTURE_134.fixture_id,
    fixture_sha256: fixtureSha256,
    required_states: [...VERIFICATION_EVIDENCE_STATES],
    covered_states: [...new Set(rows.map((r) => r.expected_state))],
    batch_counts_by_state: { ...batch.counts_by_state },
    batch_coverage_percent: batch.coverage_percent,
    total_cases: rows.length,
    passed_cases: rows.filter((r) => r.pass).length,
    failed_cases: rows.filter((r) => !r.pass).length,
    all_passed: rows.every((r) => r.pass)
      && latency.pure_projection_batch.within_budget
      && latency.mounted_proofs_refresh_path.within_budget
      && latency.mounted_proofs_display_path.within_budget,
    latency,
    results: rows,
  };
}

test('#134 qualification: all 9 verification states project truthfully across Proofs UI, Readback Drawer, Constellation, Work View, and Spatial Workspace without false elevation', async () => {
  const report = await runAssuranceQualification134();

  // Verify every required state is covered
  for (const requiredState of VERIFICATION_EVIDENCE_STATES) {
    assert.ok(
      report.covered_states.includes(requiredState),
      `frozen #134 qualification fixture must cover required state ${requiredState}`,
    );
  }

  // Verify zero failures across every single case and UI surface
  for (const row of report.results) {
    assert.equal(row.observed_projection_state, row.expected_state, `${row.case_id}: projection state mismatch`);
    assert.equal(row.observed_card_state, row.expected_state, `${row.case_id}: Proofs card data-verification-state mismatch`);
    assert.equal(row.observed_readback_state, row.expected_state, `${row.case_id}: Readback drawer data-verification-state mismatch`);
    assert.equal(row.observed_constellation_state, row.expected_state, `${row.case_id}: Constellation binding data-verification-state mismatch`);
    assert.equal(row.observed_substrate_state, row.expected_state, `${row.case_id}: workspace_substrate assurance_state mismatch`);
    assert.equal(row.observed_verified_current, row.expected_verified_current, `${row.case_id}: verified_current mismatch`);
    assert.equal(row.observed_substrate_verified, row.expected_verified_current, `${row.case_id}: substrate verified mismatch`);
    assert.equal(row.observed_work_accepted_fact, row.expected_verified_current, `${row.case_id}: work view accepted_fact mismatch`);
    assert.equal(row.card_has_emerald, row.expected_verified_current, `${row.case_id}: card emerald badge elevation violation`);
    assert.equal(row.constellation_has_emerald, row.expected_verified_current, `${row.case_id}: constellation emerald badge elevation violation`);
    assert.equal(row.readback_claims_current_verified, row.expected_verified_current, `${row.case_id}: readback Current verified elevation violation`);
    assert.equal(row.coverage_scope_preserved, true, `${row.case_id}: coverage scope dropped`);
    assert.equal(row.conditions_preserved, true, `${row.case_id}: conditions/assumptions dropped`);
    assert.equal(row.limitations_preserved, true, `${row.case_id}: uncertainty/limitations dropped`);
    assert.equal(row.no_fabricated_percentage, true, `${row.case_id}: fabricated percentage detected on incomplete observation`);
    assert.equal(row.pass, true, `${row.case_id}: aggregate qualification assertion failed`);
  }

  assert.equal(report.batch_coverage_percent, null, 'batch with incomplete/unknown records must never fabricate coverage_percent');
  assert.equal(report.latency.pure_projection_batch.within_budget, true, `pure projection p95=${report.latency.pure_projection_batch.p95_ms}ms exceeded budget`);
  assert.equal(report.latency.mounted_proofs_refresh_path.within_budget, true, `mounted refresh path p95=${report.latency.mounted_proofs_refresh_path.p95_ms}ms exceeded budget`);
  assert.equal(report.latency.mounted_proofs_display_path.within_budget, true, `mounted display path p95=${report.latency.mounted_proofs_display_path.p95_ms}ms exceeded budget`);
  assert.equal(report.all_passed, true);

  // Verify live revision move invalidates an already-open known_good drawer into stale (#10 exact-revision guarantee)
  const doc = createFakeDocument();
  const container = doc.createElement('div');
  let activeSnap = buildSnapshotForFixture();
  const handle = mountDarkmatter(container, {
    initialLens: 'proofs',
    fetchSnapshot: async () => activeSnap,
  });
  try {
    await handle.refresh();
    const goodCard = container.findAll((n) => n.className.includes('dm-evidence-record') && n.getAttribute('data-verification-state') === 'known_good')[0];
    assert.ok(goodCard);
    goodCard.dispatch('click');
    const drawerBefore = container.findAll((n) => n.getAttribute('data-drawer') === 'provenance')[0];
    assert.ok(drawerBefore.textContent.includes('Current verified (canonical readback)'));

    const movedHead = '9'.repeat(40);
    activeSnap = {
      ...activeSnap,
      source: { ...activeSnap.source, head_commit: movedHead, head_sha: movedHead.slice(0, 12), watermark: 'seq:1341' },
    };
    await handle.refresh();
    const drawerAfter = container.findAll((n) => n.getAttribute('data-drawer') === 'provenance')[0];
    assert.equal(
      drawerAfter.textContent.includes('Current verified (canonical readback)'),
      false,
      'HEAD advance must immediately strip Current verified (canonical readback) from open drawer (#10)',
    );
    assert.ok(
      drawerAfter.textContent.includes('Stale / inapplicable to selected revision'),
      'HEAD advance must render explicit stale/inapplicable applicability in open drawer',
    );
  } finally {
    handle.unmount();
  }

  // Verify workspace_substrate directly rejects non-universal elevation for bounded_exploration and preserves not_executed/incomplete/conditional
  const boundedSub = evaluateVerificationApplicability({
    providerStatus: 'observed',
    channel: 'bounded_exploration',
    result: 'passed',
    evidenceRevision: HEAD_SHA,
    activeRevision: HEAD_SHA,
    propertyId: 'prop_bounded_direct',
    coverageScope: 'depth<=8',
  });
  assert.equal(boundedSub.assurance_state, 'bounded_observed');
  assert.equal(boundedSub.verified, false);
  assert.equal(boundedSub.universal_proof, false);
  assert.equal(boundedSub.coverage_scope, 'depth<=8');

  const receiptUrl = new URL('../docs/qualification/assurance-presentation-134.json', import.meta.url);
  if (process.env.DARKMATTER_EMIT_QUAL_RECEIPT === '1') {
    fs.mkdirSync(new URL('../docs/qualification/', import.meta.url), { recursive: true });
    fs.writeFileSync(receiptUrl, JSON.stringify(report, null, 2) + '\n', 'utf8');
  } else if (fs.existsSync(receiptUrl)) {
    const committed = JSON.parse(fs.readFileSync(receiptUrl, 'utf8'));
    assert.equal(committed.fixture_sha256, report.fixture_sha256, 'committed qualification JSON fixture_sha256 must match frozen fixture');
    assert.equal(committed.all_passed, true);
    assert.equal(committed.total_cases, report.total_cases);
    assert.equal(committed.passed_cases, report.passed_cases);
    assert.deepEqual(committed.covered_states, report.covered_states);
    const rawText = fs.readFileSync(receiptUrl, 'utf8');
    assert.equal(/\/Users\/|\/home\/|C:\\Users\\/i.test(rawText), false, 'committed qualification receipt must be sanitized of workstation paths');
  }
});
