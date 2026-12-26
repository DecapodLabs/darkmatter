import test from 'node:test';
import assert from 'node:assert/strict';
import {
  WORKSTATION_LAYOUT_SCHEMA,
  WORKSTATION_SURFACE_KINDS,
  createComposableWorkspaceController,
} from './workstation_shell.js';

test('#117 composable workspace shell: tabs, splits, resize, focus mode, peer terminal/browser, and lazy lifecycle', () => {
  const lifecycleEvents = [];
  const ctrl = createComposableWorkspaceController({
    initialScope: {
      localUserKey: 'local-engineer',
      accountKey: 'acct-1',
      canonicalRepoId: 'DecapodLabs/darkmatter',
      isNativeHost: true,
      isTemporaryView: false,
    },
    onSurfaceMount: (pane, opts) => lifecycleEvents.push({ op: opts?.resumed ? 'resume' : 'mount', paneId: pane.paneId, kind: pane.surfaceKind }),
    onSurfaceSuspend: (pane, opts) => lifecycleEvents.push({ op: 'suspend', paneId: pane.paneId, kind: pane.surfaceKind, preserveLiveProcess: opts.preserveLiveProcess }),
    onSurfaceDispose: (info) => lifecycleEvents.push({ op: 'dispose', paneId: info.paneId, kind: info.surfaceKind }),
  });

  assert.equal(WORKSTATION_SURFACE_KINDS.includes('terminal'), true);
  assert.equal(WORKSTATION_SURFACE_KINDS.includes('browser'), true);

  // Split with peer terminal & browser surfaces
  const termSplit = ctrl.splitActiveTab('terminal', 'split-horizontal', { title: 'Repo PTY' });
  assert.equal(termSplit.ok, true);
  assert.equal(termSplit.pane.preserveLiveProcess, true);

  const browserSplit = ctrl.splitActiveTab('browser', 'split-vertical', { title: 'Docs' });
  assert.equal(browserSplit.ok, true);
  assert.equal(ctrl.getState().activeTab.panes.length, 3);

  // Resize clamping
  assert.equal(ctrl.setSplitRatio(0.95), 0.85);
  assert.equal(ctrl.setSplitRatio(0.05), 0.15);
  assert.equal(ctrl.setSplitRatio(0.62), 0.62);

  // Focus mode suspends inactive panes WITHOUT terminating live terminal processes
  ctrl.toggleFocusMode(true);
  const termSuspend = lifecycleEvents.find((e) => e.op === 'suspend' && e.paneId === termSplit.pane.paneId);
  assert.ok(termSuspend, 'inactive terminal pane should suspend rendering');
  assert.equal(termSuspend.preserveLiveProcess, true, 'suspending UI must never kill owned live terminal process');

  // Tabs & reopen closed tab
  const tab2 = ctrl.openTab({ title: 'Custody', surfaceKind: 'governance' });
  assert.equal(tab2.ok, true);
  assert.equal(ctrl.getState().tabs.length, 2);
  ctrl.cycleTab(1);
  assert.notEqual(ctrl.getState().activeTabId, tab2.tab.tabId);
  assert.equal(ctrl.closeTab(tab2.tab.tabId).ok, true);
  assert.equal(ctrl.reopenClosedTab().ok, true);
  assert.equal(ctrl.getState().tabs.length, 2);

  // Contextual focus-return & direct repo switching preserve context
  ctrl.updatePaneContext(null, { revisionSha: 'abc1234', searchQuery: 'manifold', scrollTop: 420 });
  ctrl.pushFocusReturn('Before switch');
  const sw1 = ctrl.switchRepository('DecapodLabs/pincher');
  assert.equal(sw1.ok, true);
  const swBack = ctrl.switchRepository('DecapodLabs/darkmatter');
  assert.equal(swBack.restored, true);
  assert.equal(swBack.context.revisionSha, 'abc1234');
  assert.equal(swBack.context.scrollTop, 420);

  // Stale switch generation rejected
  assert.equal(ctrl.switchRepository('DecapodLabs/stale', { expectedGeneration: 0 }).stale, true);

  // Focus return restores previous tab/pane
  assert.equal(ctrl.popFocusReturn().ok, true);
});

test('#117 / #21 / #29 scoped persistence: native local restores cleanly; temporary/hosted and account switches stay isolated', () => {
  const nativeCtrl = createComposableWorkspaceController({
    initialScope: {
      localUserKey: 'local-engineer',
      accountKey: 'acct-a',
      canonicalRepoId: 'org/repo-alpha',
      isNativeHost: true,
      isTemporaryView: false,
    },
  });
  nativeCtrl.splitActiveTab('terminal', 'split-horizontal');
  nativeCtrl.updatePaneContext(null, { browserUrl: 'https://decapodlabs.ai/docs/darkmatter/' });
  const exported = nativeCtrl.exportPersistedLayout();
  assert.equal(exported.schema_version, WORKSTATION_LAYOUT_SCHEMA);

  // Same identity restores
  const restoredCtrl = createComposableWorkspaceController({
    initialScope: {
      localUserKey: 'local-engineer',
      accountKey: 'acct-a',
      canonicalRepoId: 'org/repo-alpha',
      isNativeHost: true,
      isTemporaryView: false,
    },
  });
  assert.equal(restoredCtrl.restorePersistedLayout(exported).ok, true);
  assert.equal(restoredCtrl.getState().activeTab.panes.length, 2);

  // Account switch or different repo MUST reject restore
  const wrongAccountCtrl = createComposableWorkspaceController({
    initialScope: {
      localUserKey: 'local-engineer',
      accountKey: 'acct-b',
      canonicalRepoId: 'org/repo-alpha',
      isNativeHost: true,
      isTemporaryView: false,
    },
  });
  assert.equal(wrongAccountCtrl.restorePersistedLayout(exported).reason, 'scope_identity_mismatch');

  // Temporary hosted view (#21) MUST never persist or restore
  const tempCtrl = createComposableWorkspaceController({
    initialScope: {
      localUserKey: 'local-engineer',
      accountKey: 'acct-a',
      canonicalRepoId: 'org/repo-alpha',
      isNativeHost: true,
      isTemporaryView: true,
    },
  });
  assert.equal(tempCtrl.isPersistenceAllowed(), false);
  assert.equal(tempCtrl.exportPersistedLayout(), null);
  assert.equal(tempCtrl.restorePersistedLayout(exported).reason, 'persistence_not_permitted_for_scope');
});

test('#120 continuity shell: privacy modes, same-basename canonical root isolation, secret/URL stripping, and honest 7-state reconciliation', async () => {
  const {
    WORKSTATION_PRIVACY_MODES,
    WORKSTATION_LIFECYCLE_STATES,
    reconcileJournalSnapshot,
    sanitizeRestorableBrowserUrl,
  } = await import('./workstation_shell.js');

  assert.deepEqual([...WORKSTATION_PRIVACY_MODES], ['standard', 'private', 'incognito']);
  assert.deepEqual([...WORKSTATION_LIFECYCLE_STATES], [
    'reattached_live_external',
    'detached_live',
    'process_exited',
    'unknown',
    'interrupted',
    'killed_after_reboot',
    'recoverable_governed_task',
  ]);

  // 1. Two repos with identical basename '/tmp/a/app' vs '/tmp/b/app' must NEVER cross-restore
  let persistedEvents = 0;
  const repoACtrl = createComposableWorkspaceController({
    initialScope: {
      localUserKey: 'alice',
      accountKey: 'acct-a',
      principalId: 'principal:alice',
      canonicalRepoId: 'app',
      canonicalRepoRoot: '/tmp/a/app',
      sessionEpoch: 2,
      privacyMode: 'standard',
      isNativeHost: true,
    },
    onPersistLayout: () => { persistedEvents += 1; },
  });
  repoACtrl.updatePaneContext(null, {
    revisionSha: 'rev_a',
    searchQuery: 'inspect ghp_12345678901234567890123456',
    camera: { zoom: 1.4, access_token: 'secret_tok' },
    filters: { lane: 'open', password: 'secret_password' },
    browserUrl: 'https://decapodlabs.ai/docs/?token=leak#frag',
  });
  const exportedA = repoACtrl.exportPersistedLayout({ darkmatterLoopbackPort: 3000 });
  assert.ok(exportedA);
  assert.equal(exportedA.persist_raw_transcripts, false);
  assert.equal(exportedA.transcript_retention_policy, 'none_default');
  assert.equal(exportedA.tabs[0].panes[0].context.browserUrl, 'https://decapodlabs.ai/docs/');
  assert.equal(exportedA.tabs[0].panes[0].context.camera.access_token, undefined);
  assert.equal(exportedA.tabs[0].panes[0].context.filters.password, undefined);
  assert.ok(!exportedA.tabs[0].panes[0].context.searchQuery.includes('ghp_1234567890'));

  // Same basename but different canonicalRepoRoot -> rejected!
  const repoBCtrl = createComposableWorkspaceController({
    initialScope: {
      localUserKey: 'alice',
      accountKey: 'acct-a',
      principalId: 'principal:alice',
      canonicalRepoId: 'app',
      canonicalRepoRoot: '/tmp/b/app',
      sessionEpoch: 2,
      privacyMode: 'standard',
      isNativeHost: true,
    },
  });
  assert.equal(repoBCtrl.restorePersistedLayout(exportedA).reason, 'canonical_repo_root_mismatch');

  // Stale session epoch -> rejected!
  const staleEpochCtrl = createComposableWorkspaceController({
    initialScope: {
      localUserKey: 'alice',
      accountKey: 'acct-a',
      principalId: 'principal:alice',
      canonicalRepoId: 'app',
      canonicalRepoRoot: '/tmp/a/app',
      sessionEpoch: 3,
      privacyMode: 'standard',
      isNativeHost: true,
    },
  });
  assert.equal(staleEpochCtrl.restorePersistedLayout(exportedA).reason, 'session_epoch_mismatch');

  // 2. Private & incognito modes write ZERO persisted checkpoints and scrub memory on close
  const writesBeforePriv = persistedEvents;
  assert.equal(repoACtrl.setPrivacyMode('incognito').persistenceAllowed, false);
  assert.equal(repoACtrl.exportPersistedLayout(), null);
  repoACtrl.updatePaneContext(null, { searchQuery: 'private-query', camera: { zoom: 9 }, filters: { x: 1 } });
  assert.equal(persistedEvents, writesBeforePriv, 'incognito updates must trigger zero persistence callbacks');
  const closed = repoACtrl.closePrivateSession();
  assert.equal(closed.scrubbed, true);
  assert.equal(closed.diskWrites, 0);
  assert.equal(repoACtrl.getState().activePane.context.searchQuery, '');
  assert.equal(repoACtrl.getState().activePane.context.camera, null);

  // 3. Honest reconciliation never emits synthetic 'running', strips secrets & SSRF URLs
  const reconciled = reconcileJournalSnapshot({
    schema_version: 'darkmatter.workspace_journal.v2',
    workspace_id: 'ws_1',
    privacy_mode: 'standard',
    camera: { zoom: 2, cookie: 'sid=evil' },
    filters: { api_key: 'sk_live_1234567890abcdef1234' },
    search_query: 'Bearer secretToken9999999999',
    terminals: [
      { session_id: 't1', reconciled_state: 'running', raw_transcript: 'secret pty output' },
      { session_id: 't2', lifecycle_status: 'reattached_live_external' },
      { session_id: 't3', reconciled_state: 'live_reattachable' },
      { session_id: 't4', lifecycle_status: 'process_exited' },
      { session_id: 't5', lifecycle_status: 'interrupted' },
      { session_id: 't6', lifecycle_status: 'killed_after_reboot' },
      { session_id: 't7', lifecycle_status: 'recoverable_governed_task' },
    ],
    browser_tabs: [
      { tab_id: 'b1', title: 'Docs', url: 'https://decapodlabs.ai/docs/?token=strip' },
      { tab_id: 'b2', title: 'SSRF', url: 'http://169.254.169.254/latest/meta-data/' },
      { tab_id: 'b3', title: 'Loopback', url: 'http://127.0.0.1:3000/api/v1/workstation/journal' },
      { tab_id: 'b4', title: 'OAuth', url: 'https://accounts.google.com/signin' },
    ],
  }, { darkmatterLoopbackPort: 3000 });

  assert.equal(reconciled.synthetic_running_emitted, false);
  assert.equal(reconciled.implicit_rerun_blocked, true);
  assert.equal(reconciled.persist_raw_transcripts, false);
  assert.equal(reconciled.terminals[0].lifecycle_status, 'unknown', 'unverified running must downgrade to unknown');
  assert.equal(reconciled.terminals[0].transcript_stored, false);
  assert.equal(reconciled.terminals[1].lifecycle_status, 'reattached_live_external');
  assert.equal(reconciled.terminals[2].lifecycle_status, 'detached_live');
  assert.equal(reconciled.terminals[3].lifecycle_status, 'process_exited');
  assert.equal(reconciled.terminals[4].lifecycle_status, 'interrupted');
  assert.equal(reconciled.terminals[5].lifecycle_status, 'killed_after_reboot');
  assert.equal(reconciled.terminals[6].lifecycle_status, 'recoverable_governed_task');
  assert.equal(reconciled.browser_tabs.length, 1);
  assert.equal(reconciled.browser_tabs[0].url, 'https://decapodlabs.ai/docs/');
  assert.equal(reconciled.dropped_browser_tabs, 3);
  assert.ok(reconciled.rejected_secret_fields.includes('camera.cookie'));
  assert.ok(reconciled.rejected_secret_fields.includes('filters.api_key'));
  assert.ok(reconciled.rejected_secret_fields.includes('terminal.raw_transcript'));
  assert.equal(sanitizeRestorableBrowserUrl('javascript:alert(1)'), '');
});
