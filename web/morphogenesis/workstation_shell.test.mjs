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
