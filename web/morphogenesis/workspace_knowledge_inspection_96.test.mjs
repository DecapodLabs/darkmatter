import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  KNOWLEDGE_INSPECTION_SCHEMA,
  KNOWLEDGE_LINK_KINDS,
  KNOWLEDGE_COVERAGE_STATES,
  KNOWLEDGE_PATTERN_KINDS,
  KNOWLEDGE_INSPECTION_INTERACTION_LIMITS,
  isKnowledgeRecordAuthorized,
  projectKnowledgePatterns,
  projectDecisionKnowledgeInspection,
  buildAuthorizedKnowledgeSearchHints,
} from './workspace_substrate.js';
import {
  renderKnowledgeInspectionSection,
} from './workspace_shell.js';
import {
  auditSharedFrontendFile,
} from '../../tools/export-shared-frontend.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

function createMockDOM() {
  class MockClassList {
    constructor() {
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
      this.open = false;
      this.tabIndex = -1;
      this.type = '';
      this.attributes = new Map();
      this.children = [];
      this.parentNode = null;
      this._textContent = '';
      this._listeners = new Map();
      this.classList = new MockClassList();
    }
    get className() { return this.classList._toString(); }
    set className(val) { this.classList._syncFromString(val); }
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
    setAttribute(k, v) { this.attributes.set(k, String(v)); }
    getAttribute(k) { return this.attributes.has(k) ? this.attributes.get(k) : null; }
    addEventListener(type, fn) {
      if (!this._listeners.has(type)) this._listeners.set(type, new Set());
      this._listeners.get(type).add(fn);
    }
    focus() {
      this.ownerDocument.activeElement = this;
    }
    dispatchEvent(evt) {
      const event = { target: this, defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, ...evt };
      let cur = this;
      while (cur) {
        const set = cur._listeners.get(event.type);
        if (set) {
          for (const fn of set) fn(event);
        }
        cur = cur.parentNode;
      }
      return !event.defaultPrevented;
    }
    click() {
      this.dispatchEvent({ type: 'click' });
    }
    querySelectorAll(predicate) {
      const out = [];
      const walk = (node) => {
        if (predicate(node)) out.push(node);
        for (const c of node.children) walk(c);
      };
      walk(this);
      return out;
    }
    countNodes() {
      let total = 1;
      for (const c of this.children) total += c.countNodes();
      return total;
    }
  }

  const doc = {
    activeElement: null,
    createElement(tag) {
      return new MockNode(tag, doc);
    },
  };
  return { doc, root: doc.createElement('div') };
}

test('#96: decision knowledge inspection separates recorded use vs inference, observations vs permissions, and partial coverage vs absence', () => {
  assert.equal(KNOWLEDGE_INSPECTION_SCHEMA, 'darkmatter.knowledge_inspection.v1');
  assert.deepEqual(KNOWLEDGE_LINK_KINDS, ['recorded_use', 'inferred']);
  assert.ok(KNOWLEDGE_COVERAGE_STATES.includes('stale_cache'));
  assert.equal(KNOWLEDGE_PATTERN_KINDS.length, 5);

  const proj = projectDecisionKnowledgeInspection({
    decision: {
      id: 'dec_retry_policy_01',
      title: 'Adopt bounded exponential backoff for snapshot sync',
      chosen: 'bounded_backoff_v2',
      rationale: 'Avoid thundering herd on reconnect.',
      revision_sha: '1111111111111111111111111111111111111111',
      recorded_at: '2026-12-20T10:00:00Z',
      signed_observation: true,
    },
    sources: [
      {
        source_id: 'src_rfc_retry',
        label: 'docs/retry-policy.md',
        path: 'docs/retry-policy.md',
        revision_sha: 'aaaa1111bbbb2222cccc3333dddd4444eeee5555',
        link_kind: 'recorded_use',
        signed_observation: true,
      },
      {
        source_id: 'src_heuristic_trace',
        label: 'internal/sync/backoff.go',
        path: 'internal/sync/backoff.go',
        revision_sha: 'bbbb2222cccc3333dddd4444eeee5555ffff6666',
        link_kind: 'inferred',
        signed_observation: false,
      },
    ],
    dependencies: [
      {
        id: 'dep_clock_assumption',
        target_id: 'src_rfc_retry',
        label: 'Clock skew bound <= 500ms',
        revision_sha: 'aaaa1111bbbb2222cccc3333dddd4444eeee5555',
        link_kind: 'recorded_use',
        changed_after_decision: true,
      },
      {
        id: 'dep_inferred_metric',
        target_id: 'src_heuristic_trace',
        label: 'Inferred latency coupling',
        revision_sha: 'bbbb2222cccc3333dddd4444eeee5555ffff6666',
        link_kind: 'inferred',
        changed_after_decision: true,
      },
    ],
    alternatives: [
      { id: 'alt_fixed_delay', label: 'Fixed 2s retry', disposition: 'rejected', rationale: 'Causes synchronized bursts.', link_kind: 'recorded_use' },
      { id: 'alt_bounded_backoff', label: 'Bounded exponential backoff', disposition: 'chosen', rationale: 'Spreads load safely.', link_kind: 'recorded_use' },
    ],
    conflicts: [
      {
        id: 'conf_timeout_claim',
        kind: 'contradictory_claims',
        claim_a: 'Max retry budget 30s (ADR-04)',
        claim_b: 'Max retry budget 10s (SLA-09)',
        resolution_status: 'unresolved',
      },
    ],
    subsequent_corrections: [
      {
        id: 'corr_clock_skew_02',
        revision_sha: 'cccc3333dddd4444eeee5555ffff666600001111',
        supersedes_id: 'src_rfc_retry',
        summary: 'Clock skew bound relaxed to 1500ms after multi-region incident.',
        recorded_at: '2026-12-20T14:00:00Z',
        affects_decision: true,
        signed_observation: true,
      },
    ],
    affected_work: [
      { id: 'work_sync_client', kind: 'module', label: 'Sync client retry loop', link_kind: 'recorded_use', revision_sha: 'cccc3333dddd4444' },
      { id: 'work_metrics_dash', kind: 'dashboard', label: 'Reconnect latency chart', link_kind: 'inferred', revision_sha: 'cccc3333dddd4444' },
    ],
    coverage: {
      status: 'partial',
      missing_streams: ['offline_archive'],
    },
    auth: { mode: 'local' },
  });

  // Exact source revisions, dependencies, alternatives, conflicts, corrections, affected work
  assert.equal(proj.decision.id, 'dec_retry_policy_01');
  assert.equal(proj.source_revisions.length, 2);
  assert.equal(proj.source_revisions[0].revision_sha, 'aaaa1111bbbb2222cccc3333dddd4444eeee5555');
  assert.equal(proj.source_revisions[0].link_kind, 'recorded_use');
  assert.equal(proj.source_revisions[1].link_kind, 'inferred');

  // Review suggested ONLY for explicit recorded dependencies that changed, NOT inferred links
  assert.equal(proj.dependencies[0].review_suggested, true);
  assert.equal(proj.dependencies[1].review_suggested, false);
  assert.equal(proj.affected_work[0].relationship, 'recorded_dependency');
  assert.equal(proj.affected_work[0].review_suggested, true);
  assert.equal(proj.affected_work[1].relationship, 'inferred_impact');
  assert.equal(proj.affected_work[1].review_suggested, false);

  // Alternatives & unresolved conflicts preserved without silent winner
  assert.equal(proj.alternatives.length, 2);
  assert.equal(proj.conflicts.length, 1);
  assert.equal(proj.conflicts[0].resolution_status, 'unresolved');
  assert.equal(proj.conflicts[0].silent_winner_picked, false);
  assert.equal(proj.subsequent_corrections.length, 1);
  assert.equal(proj.subsequent_corrections[0].supersedes_id, 'src_rfc_retry');

  // Recorded use vs inference separated (1 source + 1 dep + 2 alts + 1 conflict + 1 correction + 1 affected = 7 recorded; 1 source + 1 dep + 1 affected = 3 inferred)
  assert.equal(proj.recorded_use_vs_inference.recorded_count, 7);
  assert.equal(proj.recorded_use_vs_inference.inferred_count, 3);

  // Observations vs permissions separated (even when signed_observation=true)
  assert.equal(proj.observations_vs_permissions.observations_grant_permissions, false);
  assert.equal(proj.observations_vs_permissions.signed_observation_count, 3);
  assert.equal(proj.decision.permission_effect, 'observation_only_not_permission');
  assert.equal(proj.readonly_guard.can_execute, false);
  assert.equal(proj.readonly_guard.can_approve, false);
  assert.equal(proj.readonly_guard.can_mutate, false);

  // Partial coverage separated from observed zero absence
  assert.equal(proj.coverage.status, 'partial');
  assert.equal(proj.coverage.is_observed_zero, false);
  assert.equal(proj.coverage.partial_or_missing, true);
  assert.match(proj.coverage.disclosure, /absence is not proven/i);

  // Observed zero is true ONLY when complete coverage has 0 items and no stale cache
  const emptyComplete = projectDecisionKnowledgeInspection({
    decision: { id: 'dec_empty', title: 'Empty complete decision' },
    coverage: { status: 'complete' },
    auth: { mode: 'local' },
  });
  assert.equal(emptyComplete.coverage.is_observed_zero, true);
  assert.equal(emptyComplete.coverage.partial_or_missing, false);
});

test('#96: patterns emit only where data supports them with denominators, missing data, and uncertainty; sparse and estimated claims withheld', () => {
  // Supported case
  const supported = projectKnowledgePatterns({
    patternRecords: {
      mistakes: [
        { id: 'm1', pattern_key: 'unbounded_retry', label: 'Unbounded retry loop', link_kind: 'recorded_use' },
        { id: 'm2', pattern_key: 'unbounded_retry', label: 'Unbounded retry loop', link_kind: 'recorded_use' },
        { id: 'm3', pattern_key: 'single_typo', label: 'One-off typo', link_kind: 'recorded_use' },
      ],
      solutions: [
        { id: 's1', problem_key: 'cache_stampede', label: 'Singleflight coalescing' },
        { id: 's2', problem_key: 'cache_stampede', label: 'Request deduplication barrier' },
      ],
      evidence_refs: [
        { source_id: 'src_core_spec', ref: 'ev_1' },
        { source_id: 'src_core_spec', ref: 'ev_2' },
        { source_id: 'src_other', ref: 'ev_3' },
      ],
      lessons: [
        {
          id: 'les_1',
          title: 'Bound reconnect jitter before rollout',
          evidence_refs: ['proof:run_12'],
          scope_components: ['internal/sync', 'internal/server'],
        },
        {
          id: 'les_no_evidence',
          title: 'Unsupported hearsay lesson',
          evidence_refs: [],
          scope_components: ['internal/sync'],
        },
      ],
      outcomes: [
        {
          id: 'out_measured',
          metric: 'reconnect_p95_ms',
          unit: 'ms',
          before: 420,
          after: 180,
          measured: true,
          estimated: false,
          evidence_ref: 'bench:2026-12-20',
          sample_size: 40,
          population_size: 40,
        },
        {
          id: 'out_estimated_rejected',
          metric: 'estimated_hours_saved',
          unit: 'hours',
          value: 99,
          measured: false,
          estimated: true,
          evidence_ref: 'guess:1',
        },
      ],
    },
    coverage: { status: 'complete' },
    auth: { mode: 'local' },
  });

  assert.equal(supported.recurring_mistakes.supported, true);
  assert.equal(supported.recurring_mistakes.items.length, 1);
  assert.equal(supported.recurring_mistakes.items[0].pattern_key, 'unbounded_retry');
  assert.equal(supported.recurring_mistakes.items[0].denominator.numerator, 2);
  assert.equal(supported.recurring_mistakes.items[0].denominator.denominator, 3);
  assert.equal(supported.recurring_mistakes.disclosure_default, 'collapsed');

  assert.equal(supported.rediscovered_solutions.supported, true);
  assert.equal(supported.rediscovered_solutions.items[0].independent_count, 2);

  assert.equal(supported.evidence_concentration.supported, true);
  assert.equal(supported.evidence_concentration.items[0].source_id, 'src_core_spec');
  assert.equal(supported.evidence_concentration.items[0].denominator.denominator, 3);

  assert.equal(supported.transferable_lessons.supported, true);
  assert.equal(supported.transferable_lessons.items.length, 1);
  assert.equal(supported.transferable_lessons.items[0].id, 'les_1');
  assert.equal(supported.transferable_lessons.items[0].inferred_from_prominence, false);

  assert.equal(supported.measured_outcomes.supported, true);
  assert.equal(supported.measured_outcomes.items.length, 1);
  assert.equal(supported.measured_outcomes.items[0].id, 'out_measured');
  assert.equal(supported.measured_outcomes.items[0].value, -240);
  assert.ok(supported.measured_outcomes.missing_data.some((m) => /estimated/i.test(m)));

  // Sparse history case: zero fabricated patterns, denominators & missing data explained
  const sparse = projectDecisionKnowledgeInspection({
    decision: { id: 'dec_sparse', title: 'Initial prototype decision' },
    sources: [{ source_id: 'src_only_one', label: 'README.md', link_kind: 'recorded_use' }],
    pattern_records: {
      mistakes: [{ id: 'm_only', pattern_key: 'once', label: 'Single event' }],
      solutions: [{ id: 's_only', problem_key: 'once', label: 'Single solution' }],
      outcomes: [{ id: 'o_est', metric: 'fake_savings', unit: 'usd', value: 1000, estimated: true, measured: false, evidence_ref: 'est:1' }],
    },
    coverage: { status: 'sparse', missing_streams: ['historical_runs'] },
    auth: { mode: 'local' },
  });
  for (const kind of KNOWLEDGE_PATTERN_KINDS) {
    assert.equal(sparse.patterns[kind].supported, false, `${kind} must not be supported on sparse history`);
    assert.equal(sparse.patterns[kind].status, 'insufficient_data');
    assert.equal(sparse.patterns[kind].items.length, 0);
    assert.ok(sparse.patterns[kind].denominator.label.length > 0);
    assert.ok(sparse.patterns[kind].missing_data.length > 0);
    assert.ok(sparse.patterns[kind].uncertainty.length > 0);
  }
});

test('#96: hosted fixture with revoked access and mixed unauthorized scopes leaks ZERO IDs, counts, labels, topology, search hints, or payloads', () => {
  const SECRET_TOKENS = [
    'secret_dec_999',
    'SECRET_LABEL_ALPHA',
    'src_restricted_42',
    'dep_forbidden_77',
    'alt_hidden_88',
    'conf_private_66',
    'corr_redacted_55',
    'work_classified_44',
    'mistake_secret_33',
    'solution_secret_22',
    'lesson_secret_11',
    'outcome_secret_00',
    'SUPER_SECRET_PAYLOAD_XYZ',
  ];

  // Case A: Fully revoked hosted decision
  const revokedProj = projectDecisionKnowledgeInspection({
    decision: {
      id: 'secret_dec_999',
      title: 'SECRET_LABEL_ALPHA',
      rationale: 'SUPER_SECRET_PAYLOAD_XYZ',
      scope_id: 'tenant_private',
    },
    sources: [{ source_id: 'src_restricted_42', label: 'SECRET_LABEL_ALPHA', scope_id: 'tenant_private' }],
    dependencies: [{ id: 'dep_forbidden_77', label: 'SECRET_LABEL_ALPHA', scope_id: 'tenant_private' }],
    alternatives: [{ id: 'alt_hidden_88', label: 'SECRET_LABEL_ALPHA', scope_id: 'tenant_private' }],
    conflicts: [{ id: 'conf_private_66', claim_a: 'SUPER_SECRET_PAYLOAD_XYZ', scope_id: 'tenant_private' }],
    subsequent_corrections: [{ id: 'corr_redacted_55', summary: 'SUPER_SECRET_PAYLOAD_XYZ', scope_id: 'tenant_private' }],
    affected_work: [{ id: 'work_classified_44', label: 'SECRET_LABEL_ALPHA', scope_id: 'tenant_private' }],
    auth: { mode: 'hosted', accessRevoked: true, authorizedScopes: ['tenant_public'] },
  });

  assert.equal(revokedProj.authorization_scope, 'revoked');
  assert.equal(revokedProj.access_restricted, true);
  assert.equal(revokedProj.decision, null);
  assert.equal(revokedProj.topology_edges.length, 0);
  assert.equal(revokedProj.search_hints.length, 0);
  assert.equal(buildAuthorizedKnowledgeSearchHints(revokedProj).length, 0);
  const revokedJson = JSON.stringify(revokedProj);
  for (const tok of SECRET_TOKENS) {
    assert.ok(!revokedJson.includes(tok), `revoked projection leaked token: ${tok}`);
  }
  // Zero hidden count fields anywhere in projection
  assert.ok(!/inaccessible_count|hidden_count|redacted_count|denied_count|dropped_count/i.test(revokedJson));

  // Case B: Authorized decision in hosted mode with mixed unauthorized records in another scope
  const mixedProj = projectDecisionKnowledgeInspection({
    decision: {
      id: 'dec_public_01',
      title: 'Public caching strategy',
      scope_id: 'tenant_public',
    },
    sources: [
      { source_id: 'src_public_01', label: 'docs/cache.md', revision_sha: '1234567890ab', link_kind: 'recorded_use', scope_id: 'tenant_public' },
      { source_id: 'src_restricted_42', label: 'SECRET_LABEL_ALPHA', scope_id: 'tenant_private', accessible: false },
    ],
    dependencies: [
      { id: 'dep_forbidden_77', label: 'SECRET_LABEL_ALPHA', scope_id: 'tenant_private', denied: true },
    ],
    alternatives: [
      { id: 'alt_hidden_88', label: 'SECRET_LABEL_ALPHA', restricted: true },
    ],
    conflicts: [
      { id: 'conf_private_66', claim_a: 'SUPER_SECRET_PAYLOAD_XYZ', redacted: true },
    ],
    subsequent_corrections: [
      { id: 'corr_redacted_55', summary: 'SUPER_SECRET_PAYLOAD_XYZ', supersedes_id: 'src_restricted_42', access_revoked: true },
    ],
    affected_work: [
      { id: 'work_classified_44', label: 'SECRET_LABEL_ALPHA', permission: 'denied' },
    ],
    pattern_records: {
      mistakes: [
        { id: 'mistake_secret_33', pattern_key: 'SECRET_LABEL_ALPHA', scope_id: 'tenant_private' },
        { id: 'mistake_secret_33b', pattern_key: 'SECRET_LABEL_ALPHA', scope_id: 'tenant_private' },
      ],
      solutions: [
        { id: 'solution_secret_22', problem_key: 'SECRET_LABEL_ALPHA', restricted: true },
      ],
      lessons: [
        { id: 'lesson_secret_11', title: 'SECRET_LABEL_ALPHA', evidence_refs: ['ev:1'], scope_components: ['c1'], denied: true },
      ],
      outcomes: [
        { id: 'outcome_secret_00', metric: 'SECRET_LABEL_ALPHA', unit: 'ms', value: 10, measured: true, evidence_ref: 'e:1', inaccessible: true },
      ],
    },
    auth: { mode: 'hosted', authorizedScopes: ['tenant_public'] },
  });

  assert.equal(mixedProj.authorization_scope, 'hosted_authorized');
  assert.equal(mixedProj.source_revisions.length, 1);
  assert.equal(mixedProj.dependencies.length, 0);
  assert.equal(mixedProj.alternatives.length, 0);
  assert.equal(mixedProj.conflicts.length, 0);
  assert.equal(mixedProj.subsequent_corrections.length, 0);
  assert.equal(mixedProj.affected_work.length, 0);
  assert.equal(mixedProj.topology_edges.length, 1);

  const mixedJson = JSON.stringify(mixedProj);
  for (const tok of SECRET_TOKENS) {
    assert.ok(!mixedJson.includes(tok), `mixed hosted projection leaked token: ${tok}`);
  }
  assert.ok(!/inaccessible_count|hidden_count|redacted_count|denied_count|dropped_count/i.test(mixedJson));

  // Verify rendered DOM for both revoked and mixed fixtures leaks zero tokens and has zero execute/approve buttons
  const { doc, root } = createMockDOM();
  renderKnowledgeInspectionSection(root, revokedProj, { doc });
  renderKnowledgeInspectionSection(root, mixedProj, { doc });
  const domText = root.textContent;
  for (const tok of SECRET_TOKENS) {
    assert.ok(!domText.includes(tok), `rendered DOM leaked token: ${tok}`);
  }
  assert.equal(isKnowledgeRecordAuthorized({ id: 'x', scope_id: 'other' }, { mode: 'hosted', authorizedScopes: ['tenant_public'] }), false);
});

test('#96: stale cache, dense graph bounded interaction cost, keyboard access, reduced motion, and zero execution/approval via replay', () => {
  // Dense graph: 250 sources, 200 dependencies, 150 affected work items, plus stale cache
  const denseSources = Array.from({ length: 250 }, (_, i) => ({
    source_id: `src_dense_${i}`,
    label: `pkg/mod_${i}/file.go`,
    revision_sha: `a00000000000000000000000000000000000${String(i).padStart(4, '0')}`,
    link_kind: i % 3 === 0 ? 'recorded_use' : 'inferred',
    cache_stale: i === 0,
  }));
  const denseDeps = Array.from({ length: 200 }, (_, i) => ({
    id: `dep_dense_${i}`,
    label: `Dependency ${i}`,
    link_kind: i % 2 === 0 ? 'recorded_use' : 'inferred',
  }));
  const denseAffected = Array.from({ length: 150 }, (_, i) => ({
    id: `work_dense_${i}`,
    label: `Downstream task ${i}`,
    link_kind: i % 4 === 0 ? 'recorded_use' : 'inferred',
  }));

  const proj = projectDecisionKnowledgeInspection({
    decision: { id: 'dec_dense', title: 'Dense architecture decision', revision_sha: 'deadbeef1234' },
    sources: denseSources,
    dependencies: denseDeps,
    affected_work: denseAffected,
    coverage: { status: 'stale_cache', cache_stale: true },
    auth: { mode: 'local' },
  }, { visibleLimit: 6 });

  assert.equal(proj.coverage.status, 'stale_cache');
  assert.equal(proj.coverage.cache_stale, true);
  assert.equal(proj.coverage.is_observed_zero, false);
  assert.equal(proj.interaction_budget.initial_visible_limit, 6);
  assert.equal(proj.interaction_budget.max_rendered_rows, 6);
  assert.equal(proj.interaction_budget.truncated_for_bound, true);
  assert.equal(proj.interaction_budget.progressive_disclosure, true);

  const { doc, root } = createMockDOM();
  const section = renderKnowledgeInspectionSection(root, proj, { doc, visibleLimit: 6, reducedMotion: true });
  assert.ok(section);
  assert.equal(section.getAttribute('data-readonly'), 'true');
  assert.equal(section.getAttribute('data-reduced-motion'), 'true');

  // All progressive disclosure <details> start collapsed by default
  const detailsEls = section.querySelectorAll((n) => n.tagName === 'DETAILS');
  assert.equal(detailsEls.length, 5);
  for (const det of detailsEls) {
    assert.equal(det.open, false, 'progressive disclosure details must start collapsed');
  }

  // Bounded DOM cost: 600 input records must render strictly bounded initial rows (<= 6 per list)
  const sourceRows = section.querySelectorAll((n) => Boolean(n.getAttribute('data-ki-source-id')));
  assert.equal(sourceRows.length, 6, 'dense source list must be bounded to visibleLimit');
  assert.ok(section.countNodes() < 260, `DOM node count must stay bounded, got ${section.countNodes()}`);

  // Bounded pagination: clicking "Show more" expands by one bounded step (6 -> 12)
  const moreBtns = section.querySelectorAll((n) => n.getAttribute('data-ki-show-more') === 'true');
  assert.ok(moreBtns.length >= 3);
  moreBtns[0].click();
  const afterMoreSourceRows = section.querySelectorAll((n) => Boolean(n.getAttribute('data-ki-source-id')));
  assert.equal(afterMoreSourceRows.length, 12);

  // Zero execution or approval buttons anywhere in the rendered section
  const allButtons = section.querySelectorAll((n) => n.tagName === 'BUTTON');
  for (const btn of allButtons) {
    assert.ok(
      !/execute|approve|apply|merge|deploy|run action|write/i.test(btn.textContent),
      `read-only knowledge inspection must never render execution/approval button: ${btn.textContent}`
    );
  }

  // Keyboard access: ArrowRight on filter tabs, ArrowDown on summaries, Escape collapses open details & restores focus
  const filterBtns = section.querySelectorAll((n) => Boolean(n.getAttribute('data-ki-filter')));
  assert.equal(filterBtns.length, 3);
  filterBtns[0].focus();
  filterBtns[0].dispatchEvent({ type: 'keydown', key: 'ArrowRight' });
  assert.equal(doc.activeElement, filterBtns[1]);

  // Filter to Recorded use only
  filterBtns[1].click();
  const filteredSourceRows = section.querySelectorAll((n) => Boolean(n.getAttribute('data-ki-source-id')));
  assert.ok(filteredSourceRows.length > 0);
  for (const r of filteredSourceRows) {
    assert.equal(r.getAttribute('data-ki-link-kind'), 'recorded_use');
  }

  // Summary ArrowDown + Escape collapse
  const freshDetails = section.querySelectorAll((n) => n.tagName === 'DETAILS');
  const summaries = freshDetails.map((d) => d.children[0]);
  summaries[0].focus();
  summaries[0].dispatchEvent({ type: 'keydown', key: 'ArrowDown' });
  assert.equal(doc.activeElement, summaries[1]);

  freshDetails[0].open = true;
  freshDetails[1].open = true;
  section.dispatchEvent({ type: 'keydown', key: 'Escape' });
  assert.equal(freshDetails[0].open, false);
  assert.equal(freshDetails[1].open, false);
  assert.equal(doc.activeElement.tagName, 'H4');

  // Verify reduced-motion CSS rule exists for .dm-knowledge-inspection
  const cssPath = path.resolve(__dirname, 'workspace.css');
  const css = fs.readFileSync(cssPath, 'utf8');
  assert.ok(css.includes('@media (prefers-reduced-motion: reduce)'));
  assert.ok(css.includes('.dm-knowledge-inspection'));
});

test('#96: shared-release conformance confidentiality audit passes on modified shared frontend files', () => {
  const files = ['workspace_substrate.js', 'workspace_shell.js', 'workspace.css'];
  for (const filename of files) {
    const content = fs.readFileSync(path.resolve(__dirname, filename), 'utf8');
    const audit = auditSharedFrontendFile(filename, content);
    assert.equal(audit.ok, true, `${filename} failed shared-release confidentiality audit: ${audit.findings.join('; ')}`);
  }
  assert.equal(KNOWLEDGE_INSPECTION_INTERACTION_LIMITS.defaultVisibleLimit, 8);
  assert.equal(KNOWLEDGE_INSPECTION_INTERACTION_LIMITS.maxVisibleLimit, 24);
});
