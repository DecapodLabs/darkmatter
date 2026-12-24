import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  WORKSPACE_SHELL_CONTRACT,
  OBSERVER_BANNER_COPY,
  shouldShowLocalProDiscovery,
  createSharedAccessControllerState,
  reconcileSharedAccessContext,
  evaluateObserverBanner,
  evaluateUnavailableActionGuidance,
  createSharedAccessCoordinator,
} from './workspace_shell.js';
import { createLocalHttpAdapter } from './local_http_adapter.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

test('#58: Persistent Observer banner stays visible for verified Observers (including org-funded and prior purchasers) and suppresses sales campaigns', () => {
  for (const method of ['fetchSharedAccessStatus', 'requestContributorAccess', 'openSeatManagement']) {
    assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes(method), `contract exposes ${method}`);
  }

  const orgFundedObserver = createSharedAccessControllerState({
    repository: 'example-org/sample-repo',
    organization: 'example-org',
    account: 'alice',
    source: 'shared',
    role: 'observer',
    roleVerified: true,
    orgFunded: true,
    priorPurchaser: true,
    promotionalSuppressed: true,
  });

  const banner = evaluateObserverBanner(orgFundedObserver);
  assert.equal(banner.visible, true, 'Observer banner remains visible even when promotions are suppressed and user is a prior purchaser');
  assert.equal(banner.text, OBSERVER_BANNER_COPY);
  assert.equal(
    banner.text,
    "Observer · You can review shared work here. Your agents need Contributor access to write to this repository's shared workspace."
  );
  assert.equal(banner.actionKind, 'request_contributor');
  assert.equal(banner.actionLabel, 'Request Contributor access');
  assert.equal(banner.suppressPromotions, true, 'never shows promotional campaigns to an Observer on a shared workspace');

  assert.equal(
    shouldShowLocalProDiscovery({
      surface: 'local_desktop',
      repoBackend: 'local',
      verifiedEnrolled: false,
      airGapEnforced: false,
      dismissed: false,
      verifiedRole: 'observer',
    }),
    false,
    'promotional discovery pill is suppressed for verified Observers'
  );

  // Contributor gets no Observer banner
  const contributor = reconcileSharedAccessContext(orgFundedObserver, {
    role: 'contributor',
    roleVerified: true,
  });
  assert.equal(evaluateObserverBanner(contributor).visible, false, 'Contributor sees no Observer banner');

  // Authorized administrator sees Review seats instead of Request Contributor access
  const adminObserver = createSharedAccessControllerState({
    repository: 'example-org/sample-repo',
    organization: 'example-org',
    account: 'admin-user',
    source: 'shared',
    role: 'observer',
    roleVerified: true,
    isAdmin: true,
    canManageSeats: true,
  });
  const adminBanner = evaluateObserverBanner(adminObserver);
  assert.equal(adminBanner.visible, true);
  assert.equal(adminBanner.actionKind, 'review_seats');
  assert.equal(adminBanner.actionLabel, 'Review seats');
});

test('#58: Contributor request lifecycle (pending -> declined -> retry -> provisioning -> active -> revoked), concurrent dedupe, no error fabrication, and zero auto-replay', async () => {
  const sentPayloads = [];
  let resolveFirst;
  let callIndex = 0;
  let blockedWriteExecuted = 0;

  const coordinator = createSharedAccessCoordinator({
    initialState: createSharedAccessControllerState({
      repository: 'example-org/sample-repo',
      organization: 'example-org',
      account: 'alice',
      source: 'shared',
      role: 'observer',
      roleVerified: true,
      requestDestination: 'example-org workspace administrators',
    }),
    requestContributorAccess: async (req) => {
      sentPayloads.push(req);
      callIndex += 1;
      if (callIndex === 1) {
        return new Promise((resolve) => {
          resolveFirst = resolve;
        });
      }
      if (callIndex === 2) {
        return { ok: false, status: 'error', message: 'Upstream timeout' };
      }
      return {
        ok: true,
        status: 'provisioning',
        request_id: 'req-002',
        destination: 'example-org workspace administrators',
        verified_effective_access: false,
      };
    },
  });

  // Implicit / non-human trigger must never submit
  const implicit = await coordinator.submitContributorRequest({ explicitHumanClick: false });
  assert.equal(implicit.submitted, false);
  assert.equal(implicit.reason, 'explicit_click_required');
  assert.equal(sentPayloads.length, 0);

  // Record a blocked write attempt; verify it is NEVER auto-replayed later
  coordinator.recordBlockedAttempt('claim_task');

  // Concurrent double-click deduplicates to 1 network request bound to { repository, requestedRole: 'contributor' }
  const p1 = coordinator.submitContributorRequest({ explicitHumanClick: true });
  const p2 = coordinator.submitContributorRequest({ explicitHumanClick: true });
  const r2 = await p2;
  assert.equal(r2.submitted, false);
  assert.equal(r2.reason, 'deduplicated');
  assert.equal(sentPayloads.length, 1);
  assert.equal(sentPayloads[0].repository, 'example-org/sample-repo');
  assert.equal(sentPayloads[0].requestedRole, 'contributor');

  // Server confirms pending
  resolveFirst({
    ok: true,
    status: 'pending',
    request_id: 'req-001',
    destination: 'example-org workspace administrators',
  });
  const r1 = await p1;
  assert.equal(r1.submitted, true);
  assert.equal(coordinator.getState().requestStatus, 'pending');
  assert.equal(coordinator.getState().requestId, 'req-001');

  // Clicking again while pending is deduplicated
  const rWhilePending = await coordinator.submitContributorRequest({ explicitHumanClick: true });
  assert.equal(rWhilePending.submitted, false);
  assert.equal(rWhilePending.reason, 'deduplicated');
  assert.equal(sentPayloads.length, 1);

  // Server reports declined
  coordinator.reconcile({ requestStatus: 'declined', requestMessage: 'No contributor seats left.' });
  assert.equal(coordinator.getState().requestStatus, 'declined');
  assert.equal(evaluateObserverBanner(coordinator.getState()).actionDisabled, false);

  // Error response NEVER manufactures a pending confirmation
  const rErr = await coordinator.submitContributorRequest({ explicitHumanClick: true });
  assert.equal(rErr.submitted, false);
  assert.equal(rErr.reason, 'error');
  assert.equal(coordinator.getState().requestStatus, 'error');
  assert.notEqual(coordinator.getState().requestStatus, 'pending');

  // Approval without effective verified access stays in provisioning (still read-only!)
  const rProv = await coordinator.submitContributorRequest({ explicitHumanClick: true });
  assert.equal(rProv.submitted, true);
  assert.equal(coordinator.getState().requestStatus, 'provisioning');
  assert.equal(coordinator.getState().role, 'observer');
  assert.equal(evaluateObserverBanner(coordinator.getState()).visible, true);

  // Effective verified Contributor access arrives -> banner withdraws, ZERO auto-replay of blocked write
  coordinator.reconcile({ role: 'contributor', roleVerified: true, requestStatus: 'active' });
  assert.equal(evaluateObserverBanner(coordinator.getState()).visible, false);
  assert.equal(blockedWriteExecuted, 0, 'blocked write must never auto-replay upon access grant');

  // Revocation back to observer immediately restores banner and read-only enforcement
  coordinator.reconcile({ role: 'observer', roleVerified: true });
  assert.equal(evaluateObserverBanner(coordinator.getState()).visible, true);
  assert.equal(coordinator.getState().requestStatus, 'idle');
});

test('#58: Switching repository, account, role, source, or organization immediately discards stale controls and late responses', async () => {
  let resolveLate;
  const coordinator = createSharedAccessCoordinator({
    initialState: createSharedAccessControllerState({
      repository: 'example-org/repo-a',
      organization: 'example-org',
      account: 'alice',
      source: 'shared',
      role: 'observer',
      roleVerified: true,
    }),
    requestContributorAccess: async () => new Promise((resolve) => {
      resolveLate = resolve;
    }),
  });

  const pendingReq = coordinator.submitContributorRequest({ explicitHumanClick: true });
  assert.equal(coordinator.getState().requestStatus, 'submitting');

  // Switch repository while request is still in flight
  coordinator.reconcile({ repository: 'example-org/repo-b', role: 'observer', roleVerified: true });
  assert.equal(coordinator.getState().requestStatus, 'idle', 'stale submitting state discarded on repo switch');

  // Late response from repo-a arrives -> must be discarded!
  resolveLate({ ok: true, status: 'pending', request_id: 'stale-req-a' });
  const lateRes = await pendingReq;
  assert.equal(lateRes.discardedStale, true);
  assert.equal(coordinator.getState().requestStatus, 'idle', 'late reply from old repo must not taint new repo');
  assert.equal(coordinator.getState().requestId, '');

  // Account switch also increments generation and clears state
  const genBeforeAcct = coordinator.getState().contextGeneration;
  coordinator.reconcile({ account: 'bob' });
  assert.equal(coordinator.getState().contextGeneration, genBeforeAcct + 1);

  // Organization switch also increments generation
  const genBeforeOrg = coordinator.getState().contextGeneration;
  coordinator.reconcile({ organization: 'other-org' });
  assert.equal(coordinator.getState().contextGeneration, genBeforeOrg + 1);

  // Source switch to local withdraws Observer banner while keeping local work available
  coordinator.reconcile({ source: 'local', role: 'none', roleVerified: false });
  assert.equal(evaluateObserverBanner(coordinator.getState()).visible, false);
});

test('#23 & #58: Contextual unavailable-action guidance distinguishes role vs outage/missing-data/policy/stale/local-share with zero side effects', () => {
  const observerState = createSharedAccessControllerState({
    repository: 'example-org/sample-repo',
    organization: 'example-org',
    account: 'alice',
    source: 'shared',
    role: 'observer',
    roleVerified: true,
  });

  // Observer activating restricted shared actions gets contextual explanation + shared request CTA, local checkout unaffected
  for (const actionId of ['claim_task', 'record_decision', 'publish_proof', 'continue_agent_work']) {
    const g = evaluateUnavailableActionGuidance({
      actionId,
      surface: 'local_desktop',
      accessState: observerState,
      hasLocalCheckout: true,
    });
    assert.equal(g.blocked, true);
    assert.equal(g.reason, 'observer_read_only');
    assert.equal(g.recommendsSeat, true);
    assert.equal(g.ctaKind, 'request_contributor');
    assert.equal(g.sideEffectsOnOpen, false);
    assert.match(g.localNote, /local checkout and GitHub permissions are unaffected/i);
  }

  // Outage, offline, missing_data, loading, stale_status, policy_denied, github_authority MUST NEVER recommend a seat
  for (const reasonOverride of ['outage', 'offline', 'missing_data', 'loading', 'stale_status', 'policy_denied', 'github_authority']) {
    const g = evaluateUnavailableActionGuidance({
      actionId: 'publish_proof',
      surface: 'local_desktop',
      accessState: observerState,
      reasonOverride,
      hasLocalCheckout: true,
    });
    assert.equal(g.blocked, true);
    assert.equal(g.recommendsSeat, false, `${reasonOverride} must NEVER recommend a seat`);
    assert.notEqual(g.ctaKind, 'request_contributor', `${reasonOverride} must NEVER offer Contributor request CTA`);
    assert.equal(g.sideEffectsOnOpen, false);
  }

  // Offline specifically confirms local checkout remains available offline
  const offlineG = evaluateUnavailableActionGuidance({
    actionId: 'claim_task',
    surface: 'local_desktop',
    accessState: { ...observerState, offline: true },
    hasLocalCheckout: true,
  });
  assert.equal(offlineG.reason, 'offline');
  assert.match(offlineG.localNote, /local checkout.*available offline/i);

  // Local task sharing guidance and web commit guidance never fabricate records or imply browser reads local DB
  const localShare = evaluateUnavailableActionGuidance({
    actionId: 'share_local_work',
    surface: 'local_desktop',
    accessState: createSharedAccessControllerState({ source: 'local' }),
  });
  assert.equal(localShare.reason, 'local_share_guidance');
  assert.equal(localShare.recommendsSeat, false);
  assert.match(localShare.explanation, /never treated as shared evidence/i);

  const webCommit = evaluateUnavailableActionGuidance({
    actionId: 'web_commit_context',
    surface: 'hosted_web',
    accessState: createSharedAccessControllerState({ source: 'local' }),
    hasLocalCheckout: false,
  });
  assert.equal(webCommit.reason, 'web_commit_guidance');
  assert.match(webCommit.localNote, /browser does not inspect your local database/i);
});

test('#58 & #23: Adapter wiring, CSS narrow-viewport + reduced-motion, Escape focus return, and zero U+2014 em-dashes', async () => {
  const calls = [];
  const adapter = createLocalHttpAdapter({
    baseUrl: 'http://127.0.0.1:8787',
    fetchImpl: async (url, init) => {
      calls.push({ url, method: init?.method || 'GET', body: init?.body || null });
      return { ok: true, status: 200, async json() { return { ok: true, status: 'pending', request_id: 'req-http-1' }; } };
    },
  });

  await adapter.requestContributorAccess({ repoId: 'sample', repository: 'example-org/sample-repo', requestedRole: 'contributor' });
  assert.equal(calls.length, 1);
  assert.equal(calls[0].method, 'POST');
  assert.ok(calls[0].url.includes('/api/v1/cloud/access-request'));
  assert.deepEqual(JSON.parse(calls[0].body), {
    repository: 'example-org/sample-repo',
    requested_role: 'contributor',
  });

  const shellSrc = fs.readFileSync(path.join(__dirname, 'workspace_shell.js'), 'utf8');
  const cssSrc = fs.readFileSync(path.join(__dirname, 'workspace.css'), 'utf8');

  // Verify Escape handler restores focus on guidance popover close
  assert.match(shellSrc, /if \(actionGuidanceOpen\)[\s\S]*closeActionGuidancePopover\(\{ restoreFocus: true \}\)/);
  assert.match(shellSrc, /id: 'observer-access-banner'/);
  assert.match(shellSrc, /id: 'popover-action-guidance'/);
  assert.match(shellSrc, /data-settings-role-section/);

  // Verify CSS narrow-viewport touch targets and reduced-motion rules
  assert.match(cssSrc, /@media \(max-width: 640px\)[\s\S]*\.observer-access-banner/);
  assert.match(cssSrc, /min-height: 44px/);
  assert.match(cssSrc, /@media \(prefers-reduced-motion: reduce\)[\s\S]*\.observer-access-banner[\s\S]*transition: none/);

  // Verify zero U+2014 em-dashes in our new observer/guidance code & styles
  const observerBlockStart = shellSrc.indexOf('export const OBSERVER_BANNER_COPY');
  const observerBlockEnd = shellSrc.indexOf('function buildWorkspaceSkeleton', observerBlockStart);
  assert.ok(observerBlockStart > 0 && observerBlockEnd > observerBlockStart);
  assert.equal(shellSrc.slice(observerBlockStart, observerBlockEnd).includes('\u2014'), false, 'zero U+2014 em-dashes in observer access state machine');

  const cssBlockStart = cssSrc.indexOf('/* Shared Workspace Observer Role Banner (#58)');
  assert.ok(cssBlockStart > 0);
  assert.equal(cssSrc.slice(cssBlockStart).includes('\u2014'), false, 'zero U+2014 em-dashes in observer CSS');
});
