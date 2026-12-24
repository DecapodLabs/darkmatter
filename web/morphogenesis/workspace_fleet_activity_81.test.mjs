import test from 'node:test';
import assert from 'node:assert/strict';

import {
  FLEET_ACTIVITY_INSPECTION_SCHEMA,
  FLEET_ACTIVITY_CATEGORIES,
  FLEET_TELEMETRY_QUALITIES,
  projectFleetActivityInspection,
  drillDownFleetOutcome,
  buildSyntheticHighVolumeFleetFixture,
} from './workspace_substrate.js';
import { executeAmnionDirective } from './workspace_amnion.js';
import { renderFleetActivityInspectionPanel } from './workspace_shell.js';

function makeMiniDOM() {
  class MiniElement {
    constructor(tagName) {
      this.tagName = String(tagName).toUpperCase();
      this.className = '';
      this.attributes = new Map();
      this.children = [];
      this.listeners = new Map();
      this._text = '';
      this.type = '';
      this.ownerDocument = doc;
    }
    set innerHTML(val) {
      this.children = [];
      this._text = String(val || '');
    }
    get innerHTML() {
      return this._text;
    }
    replaceChildren() {
      this.children = [];
      this._text = '';
    }
    set textContent(val) {
      this.children = [];
      this._text = String(val ?? '');
    }
    get textContent() {
      return this._text + this.children.map((c) => c.textContent).join(' ');
    }
    setAttribute(k, v) {
      this.attributes.set(k, String(v));
    }
    getAttribute(k) {
      return this.attributes.get(k) ?? null;
    }
    appendChild(child) {
      this.children.push(child);
      return child;
    }
    addEventListener(type, fn) {
      if (!this.listeners.has(type)) this.listeners.set(type, []);
      this.listeners.get(type).push(fn);
    }
    dispatchEvent(evt) {
      for (const fn of (this.listeners.get(evt.type) || [])) fn(evt);
    }
    findAll(pred, acc = []) {
      if (pred(this)) acc.push(this);
      for (const c of this.children) c.findAll(pred, acc);
      return acc;
    }
  }
  const doc = { createElement: (tag) => new MiniElement(tag) };
  return { doc, root: new MiniElement('div') };
}

test('#81: attributable categories separate productive execution, coordination, passive events, retries, verification, and unresolved states with distinct telemetry quality', () => {
  const proj = projectFleetActivityInspection({
    events: [
      { event_id: 'e1', activity_kind: 'execution', duration_ms: 4000, telemetry_quality: 'observed', harness: 'codex', session_id: 's1', worktree_id: 'wt1', revision_sha: 'a'.repeat(40), repo_id: 'darkmatter', outcome_id: 'out_1' },
      { event_id: 'e2', activity_kind: 'handoff', duration_ms: 900, telemetry_quality: 'observed', harness: 'claude', session_id: 's2', worktree_id: 'wt2', revision_sha: 'b'.repeat(40), repo_id: 'darkmatter', outcome_id: 'out_1' },
      { event_id: 'e3', activity_kind: 'heartbeat', duration_ms: 50, telemetry_quality: 'cached', cache_stale: true, cached_at: '2026-12-20T08:00:00Z', harness: 'gemini', session_id: 's3', worktree_id: 'wt3', revision_sha: 'b'.repeat(40), repo_id: 'decapod' },
      { event_id: 'e4', activity_kind: 'retry', duration_ms: 2500, telemetry_quality: 'estimated', harness: 'codex', session_id: 's1', worktree_id: 'wt1', revision_sha: 'a'.repeat(40), repo_id: 'darkmatter', outcome_id: 'out_2' },
      { event_id: 'e5', activity_kind: 'validation', duration_ms: 3100, telemetry_quality: 'observed', verified: true, proof_ref: 'proof:decapod:1', harness: 'claude', session_id: 's2', worktree_id: 'wt2', revision_sha: 'a'.repeat(40), repo_id: 'darkmatter', outcome_id: 'out_1' },
      { event_id: 'e6', activity_kind: 'blocked_transition', telemetry_quality: 'missing', harness: 'gemini', session_id: 's3', worktree_id: 'wt3', revision_sha: 'c'.repeat(40), repo_id: 'decapod', outcome_id: 'out_2' },
    ],
    coverage: {
      status: 'partial',
      missing_streams: ['harness:gemini:duration_ms'],
      estimated_fields: ['retry.duration_ms'],
    },
    auth: { mode: 'local' },
  });

  assert.equal(proj.schema, FLEET_ACTIVITY_INSPECTION_SCHEMA);
  assert.deepEqual(Object.keys(proj.categories).sort(), [...FLEET_ACTIVITY_CATEGORIES].sort());
  assert.equal(proj.categories.productive_execution, 1);
  assert.equal(proj.categories.coordination, 1);
  assert.equal(proj.categories.passive_event, 1);
  assert.equal(proj.categories.retry, 1);
  assert.equal(proj.categories.verification, 1);
  assert.equal(proj.categories.unresolved, 1);

  // Observed vs estimated vs missing durations must never be blended
  assert.equal(proj.duration_attribution.blended_estimate_omitted, true);
  assert.equal(proj.duration_attribution.observed_total_ms, 8050);
  assert.equal(proj.duration_attribution.estimated_total_ms, 2500);
  assert.equal(proj.duration_attribution.missing_duration_count, 1);

  // Telemetry quality breakdown
  assert.equal(FLEET_TELEMETRY_QUALITIES.length, 4);
  assert.equal(proj.telemetry_quality.observed_count, 3);
  assert.equal(proj.telemetry_quality.estimated_count, 1);
  assert.equal(proj.telemetry_quality.missing_count, 1);
  assert.equal(proj.telemetry_quality.cached_count, 1);
  assert.equal(proj.telemetry_quality.cache_stale, true);

  // Multiple harnesses, sessions, worktrees, and historical revisions
  assert.equal(proj.by_harness.length, 3);
  assert.equal(proj.by_session.length, 3);
  assert.equal(proj.by_worktree.length, 3);
  assert.equal(proj.by_revision.length, 3);

  // No surveillance or unsupported savings claims
  assert.equal(proj.readonly_guard.surveillance_prohibited, true);
  assert.equal(proj.readonly_guard.unsupported_savings_claims_prohibited, true);
  assert.equal(proj.anti_volume_invariants.commit_volume_is_not_productivity, true);
});

test('#81: synthetic 4,000-commit day deduplicates verified outcomes and unresolved/reverted work alongside raw activity with drill-down and unknown coverage', () => {
  const fixture = buildSyntheticHighVolumeFleetFixture({
    commitCount: 4000,
    verifiedOutcomeCount: 18,
    unresolvedOutcomeCount: 7,
    revertedOutcomeCount: 4,
    includeUnauthorizedScope: true,
  });

  const proj = projectFleetActivityInspection({
    commits: fixture.commits,
    events: fixture.events,
    coverage: fixture.coverage,
    auth: {
      mode: 'hosted',
      authorizedScopes: ['authorized_scope'],
      authorizedRepos: ['darkmatter', 'decapod'],
    },
  });

  // Raw activity is exactly 4,000 authorized commits (secret commit excluded)
  assert.equal(proj.raw_activity.total_commits, 4000);
  assert.ok(proj.raw_activity.merge_commits > 300);
  assert.ok(proj.raw_activity.retry_commits > 500);
  assert.ok(proj.raw_activity.revert_commits > 0);
  assert.ok(proj.raw_activity.multi_commit_outcomes >= 25);

  // Deduplicated outcomes are dramatically smaller than raw commit count
  assert.equal(proj.deduplicated_outcomes.verified_count, 18);
  assert.equal(proj.deduplicated_outcomes.unresolved_count, 7);
  assert.equal(proj.deduplicated_outcomes.reverted_count, 4);
  assert.ok(proj.deduplicated_outcomes.unknown_count > 0); // unattributed commits
  assert.ok(proj.deduplicated_outcomes.verified_count < proj.raw_activity.total_commits / 100);

  // Unknown coverage and stale cache preserved honestly
  assert.equal(proj.coverage.unknown_coverage, true);
  assert.equal(proj.coverage.denominator_known, false);
  assert.equal(proj.coverage.cache_stale, true);
  assert.ok(proj.coverage.missing_streams.includes('harness:gemini:duration_ms'));
  assert.ok(proj.coverage.unexamined_ranges.length > 0);

  // Drill-down preserves exact per-outcome detail
  const detail = drillDownFleetOutcome(proj, 'out_verified_01');
  assert.ok(detail);
  assert.equal(detail.state, 'verified');
  assert.ok(detail.commit_count > 100);
  assert.ok(detail.proof_refs.includes('proof:decapod:val_out_verified_01'));
  assert.equal(drillDownFleetOutcome(proj, 'secret_private_outcome_999'), null);

  // Zero leakage of unauthorized scope
  const serialized = JSON.stringify(proj);
  assert.ok(!serialized.includes('secret_private_outcome_999'));
  assert.ok(!serialized.includes('secret-repo'));
  assert.ok(!serialized.includes('secret-harness'));
  assert.ok(!serialized.includes('Confidential Unreleased Acquisition'));
});

test('#81: revoked access omits all counts, identifiers, harnesses, and drill-down records; historical revision filtering stays isolated', () => {
  const fixture = buildSyntheticHighVolumeFleetFixture({ commitCount: 120, includeUnauthorizedScope: true });
  const revoked = projectFleetActivityInspection({
    commits: fixture.commits,
    events: fixture.events,
    coverage: fixture.coverage,
    auth: { mode: 'hosted', accessRevoked: true, authorizedScopes: ['authorized_scope'] },
  });

  assert.equal(revoked.authorization_scope, 'revoked');
  assert.equal(revoked.access_restricted, true);
  assert.equal(revoked.raw_activity.total_commits, 0);
  assert.equal(revoked.deduplicated_outcomes.verified_count, 0);
  assert.equal(revoked.by_harness.length, 0);
  assert.equal(drillDownFleetOutcome(revoked, 'out_verified_01'), null);
  const serialized = JSON.stringify(revoked);
  assert.ok(!serialized.includes('out_verified_01'));
  assert.ok(!serialized.includes('secret_private_outcome_999'));

  // Historical revision filter isolates a single revision cleanly
  const targetRev = fixture.commits[0].sha;
  const revFiltered = projectFleetActivityInspection({
    commits: fixture.commits,
    events: fixture.events,
    filters: { revision_sha: targetRev },
    auth: { mode: 'hosted', authorizedScopes: ['authorized_scope'], authorizedRepos: ['darkmatter', 'decapod'] },
  });
  assert.equal(revFiltered.by_revision.length, 1);
  assert.equal(revFiltered.by_revision[0].revision_sha, targetRev);
});

test('#81: Amnion directive and read-only panel render fleet activity with drill-down and zero mutation controls', async () => {
  const fixture = buildSyntheticHighVolumeFleetFixture({ commitCount: 200 });
  const store = {
    model: null,
    repos: [{ id: 'darkmatter', full_name: 'DecapodLabs/darkmatter' }],
    fleetActivitySource: {
      commits: fixture.commits,
      events: fixture.events,
      coverage: fixture.coverage,
      auth: { mode: 'local' },
    },
    recordAmnionExchange() {},
  };

  const reply = await executeAmnionDirective(store, 'Inspect fleet activity and coordination overhead for the 4,000-commit day');
  assert.equal(reply.ok, true);
  assert.equal(reply.intent, 'fleet_activity_inspection');
  assert.equal(reply.readonly_guard.read_only, true);
  assert.equal(reply.readonly_guard.can_execute, false);
  assert.equal(reply.data.fleet_activity.raw_activity.total_commits, 200);

  const { root } = makeMiniDOM();
  let drilled = null;
  const panel = renderFleetActivityInspectionPanel(root, reply.data.fleet_activity, {
    onDrillDown: (d) => { drilled = d; },
  });
  assert.equal(panel.getAttribute('data-fa-readonly'), 'true');
  const inspectBtns = panel.findAll((el) => el.getAttribute('data-fa-inspect-outcome'));
  assert.ok(inspectBtns.length > 0);
  inspectBtns[0].dispatchEvent({ type: 'click' });
  assert.ok(drilled && drilled.outcome_id === inspectBtns[0].getAttribute('data-fa-inspect-outcome'));
});
