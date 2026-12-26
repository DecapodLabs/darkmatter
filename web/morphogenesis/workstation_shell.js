export const WORKSTATION_LAYOUT_SCHEMA = 'darkmatter.workstation_layout.v1';

export const WORKSTATION_SURFACE_KINDS = Object.freeze([
  'mesh',
  'matrix',
  'spacetime',
  'field',
  'governance',
  'source',
  'terminal',
  'browser',
]);

export const WORKSTATION_LAYOUT_MODES = Object.freeze([
  'single',
  'split-horizontal',
  'split-vertical',
  'stack',
]);

const VALID_SURFACE_SET = new Set(WORKSTATION_SURFACE_KINDS);
const VALID_LAYOUT_SET = new Set(WORKSTATION_LAYOUT_MODES);
const MAX_TABS = 16;
const MAX_PANES_PER_TAB = 4;
const MAX_CLOSED_TABS = 12;
const MAX_FOCUS_RETURN_DEPTH = 24;
const MAX_REPO_CONTEXT_CACHE = 32;

function clampRatio(value) {
  const n = Number(value);
  if (!Number.isFinite(n)) return 0.5;
  return Math.min(0.85, Math.max(0.15, Number(n.toFixed(4))));
}

function normalizeScope(scope = {}) {
  return Object.freeze({
    localUserKey: String(scope.localUserKey || '').trim(),
    accountKey: String(scope.accountKey || '').trim(),
    canonicalRepoId: String(scope.canonicalRepoId || '').trim(),
    isNativeHost: Boolean(scope.isNativeHost),
    isTemporaryView: Boolean(scope.isTemporaryView),
    isHostedGuest: Boolean(scope.isHostedGuest),
  });
}

function defaultLabelForSurface(kind) {
  switch (kind) {
    case 'mesh': return 'Mesh';
    case 'matrix': return 'Matrix';
    case 'spacetime': return 'Spacetime';
    case 'field': return 'Metrics';
    case 'governance': return 'Custody';
    case 'source': return 'Source';
    case 'terminal': return 'Terminal';
    case 'browser': return 'Browser';
    default: return 'Workspace';
  }
}

function cloneContextSnapshot(ctx = {}) {
  return {
    repoKey: String(ctx.repoKey || ''),
    revisionSha: String(ctx.revisionSha || ''),
    sliceId: String(ctx.sliceId || 'slice_repo'),
    epochId: ctx.epochId ? String(ctx.epochId) : null,
    selectedId: ctx.selectedId ? String(ctx.selectedId) : null,
    scrollTop: Number.isFinite(Number(ctx.scrollTop)) ? Number(ctx.scrollTop) : 0,
    searchQuery: String(ctx.searchQuery || ''),
    filters: ctx.filters && typeof ctx.filters === 'object' ? { ...ctx.filters } : {},
    camera: ctx.camera && typeof ctx.camera === 'object' ? { ...ctx.camera } : null,
    inspectorOpen: Boolean(ctx.inspectorOpen),
    terminalSessionId: ctx.terminalSessionId ? String(ctx.terminalSessionId) : null,
    browserUrl: ctx.browserUrl ? String(ctx.browserUrl) : '',
  };
}

/**
 * Composable persistent workspace shell controller (#117 / #21 / #29).
 * Manages typed workspace/tab/pane identity, split/stack/tab layouts, resize ratios,
 * focus mode, contextual focus-return stacks, peer terminal & browser surfaces,
 * lazy surface mounting & inactive disposal without killing live processes, and
 * strictly scoped persistence boundaries.
 */
export function createComposableWorkspaceController({
  initialScope = {},
  onSurfaceMount = null,
  onSurfaceSuspend = null,
  onSurfaceDispose = null,
  onPersistLayout = null,
} = {}) {
  let seq = 0;
  const nextId = (prefix) => `${prefix}_${++seq}`;

  let scope = normalizeScope(initialScope);
  let switchGen = 0;
  let focusMode = false;
  let terminalDockOpen = false;
  let terminalDockHeightRatio = 0.36;
  let terminalPreviousFocus = null;
  const listeners = new Set();
  const focusReturnStack = [];
  const closedTabs = [];
  const mountedSurfaces = new Map(); // paneId -> { surfaceKind, mounted, suspended, preserveLiveProcess }
  const repoContextCache = new Map(); // repoKey -> context snapshot (bounded LRU)

  function setBoundedRepoContext(repoKey, snapshot) {
    if (!repoKey) return;
    if (repoContextCache.has(repoKey)) {
      repoContextCache.delete(repoKey);
    } else if (repoContextCache.size >= MAX_REPO_CONTEXT_CACHE) {
      const oldest = repoContextCache.keys().next().value;
      if (oldest !== undefined) repoContextCache.delete(oldest);
    }
    repoContextCache.set(repoKey, cloneContextSnapshot(snapshot));
  }

  function makePane(surfaceKind = 'mesh', opts = {}) {
    const kind = VALID_SURFACE_SET.has(surfaceKind) ? surfaceKind : 'mesh';
    return {
      paneId: String(opts.paneId || nextId('pane')),
      surfaceKind: kind,
      title: String(opts.title || defaultLabelForSurface(kind)),
      repoKey: String(opts.repoKey || scope.canonicalRepoId || ''),
      preserveLiveProcess: kind === 'terminal' || Boolean(opts.preserveLiveProcess),
      context: cloneContextSnapshot(opts.context),
    };
  }

  function makeTab(opts = {}) {
    const panes = Array.isArray(opts.panes) && opts.panes.length > 0
      ? opts.panes.slice(0, MAX_PANES_PER_TAB).map((p) => makePane(p.surfaceKind, p))
      : [makePane(opts.surfaceKind || 'mesh', opts)];
    const activePaneId = panes.some((p) => p.paneId === opts.activePaneId)
      ? opts.activePaneId
      : panes[0].paneId;
    return {
      tabId: String(opts.tabId || nextId('tab')),
      title: String(opts.title || panes[0].title || 'Observatory'),
      repoKey: String(opts.repoKey || panes[0].repoKey || scope.canonicalRepoId || ''),
      layoutMode: VALID_LAYOUT_SET.has(opts.layoutMode) ? opts.layoutMode : 'single',
      splitRatio: clampRatio(opts.splitRatio ?? 0.5),
      panes,
      activePaneId,
    };
  }

  let workspaceId = nextId('ws');
  let tabs = [makeTab({ title: 'Observatory', surfaceKind: 'mesh' })];
  let activeTabId = tabs[0].tabId;

  function activeTab() {
    return tabs.find((t) => t.tabId === activeTabId) || tabs[0];
  }

  function activePane() {
    const tab = activeTab();
    return tab.panes.find((p) => p.paneId === tab.activePaneId) || tab.panes[0];
  }

  function emit(reason, detail = {}) {
    const snap = getState();
    for (const fn of [...listeners]) {
      try {
        fn(snap, { reason, ...detail });
      } catch {}
    }
    if (typeof onPersistLayout === 'function' && isPersistenceAllowed()) {
      try {
        onPersistLayout(exportPersistedLayout());
      } catch {}
    }
  }

  function isPersistenceAllowed() {
    return Boolean(
      scope.isNativeHost
      && !scope.isTemporaryView
      && !scope.isHostedGuest
      && scope.localUserKey
      && scope.canonicalRepoId,
    );
  }

  function reconcileSurfaceLifecycles() {
    const currentTab = activeTab();
    const visiblePaneIds = new Set();
    if (focusMode) {
      visiblePaneIds.add(currentTab.activePaneId);
    } else if (currentTab.layoutMode === 'stack') {
      visiblePaneIds.add(currentTab.activePaneId);
    } else {
      for (const p of currentTab.panes) visiblePaneIds.add(p.paneId);
    }

    const allKnownPaneIds = new Set();
    for (const tab of tabs) {
      for (const pane of tab.panes) {
        allKnownPaneIds.add(pane.paneId);
        const existing = mountedSurfaces.get(pane.paneId);
        if (visiblePaneIds.has(pane.paneId)) {
          if (!existing || !existing.mounted) {
            mountedSurfaces.set(pane.paneId, {
              surfaceKind: pane.surfaceKind,
              mounted: true,
              suspended: false,
              preserveLiveProcess: pane.preserveLiveProcess,
            });
            if (typeof onSurfaceMount === 'function') {
              onSurfaceMount(pane);
            }
          } else if (existing.suspended) {
            existing.suspended = false;
            if (typeof onSurfaceMount === 'function') {
              onSurfaceMount(pane, { resumed: true });
            }
          }
        } else if (existing && existing.mounted && !existing.suspended) {
          existing.suspended = true;
          if (typeof onSurfaceSuspend === 'function') {
            onSurfaceSuspend(pane, { preserveLiveProcess: pane.preserveLiveProcess });
          }
        }
      }
    }

    for (const [paneId, info] of [...mountedSurfaces.entries()]) {
      if (!allKnownPaneIds.has(paneId)) {
        mountedSurfaces.delete(paneId);
        if (typeof onSurfaceDispose === 'function') {
          onSurfaceDispose({ paneId, ...info });
        }
      }
    }
  }

  function openTab(opts = {}) {
    if (tabs.length >= MAX_TABS) {
      return { ok: false, reason: 'max_tabs_reached', tab: null };
    }
    const tab = makeTab(opts);
    tabs.push(tab);
    activeTabId = tab.tabId;
    focusMode = false;
    reconcileSurfaceLifecycles();
    emit('tab_opened', { tabId: tab.tabId });
    return { ok: true, reason: null, tab };
  }

  function closeTab(tabId) {
    const idx = tabs.findIndex((t) => t.tabId === tabId);
    if (idx < 0) return { ok: false, reason: 'tab_not_found' };
    if (tabs.length === 1) {
      return { ok: false, reason: 'cannot_close_last_tab' };
    }
    const [removed] = tabs.splice(idx, 1);
    closedTabs.unshift({
      title: removed.title,
      repoKey: removed.repoKey,
      layoutMode: removed.layoutMode,
      splitRatio: removed.splitRatio,
      panes: removed.panes.map((p) => ({
        surfaceKind: p.surfaceKind,
        title: p.title,
        repoKey: p.repoKey,
        context: cloneContextSnapshot(p.context),
      })),
    });
    if (closedTabs.length > MAX_CLOSED_TABS) closedTabs.length = MAX_CLOSED_TABS;
    if (activeTabId === removed.tabId) {
      activeTabId = tabs[Math.max(0, idx - 1)].tabId;
    }
    reconcileSurfaceLifecycles();
    emit('tab_closed', { tabId: removed.tabId });
    return { ok: true, reason: null, closedTabId: removed.tabId };
  }

  function reopenClosedTab() {
    if (closedTabs.length === 0) return { ok: false, reason: 'no_closed_tabs' };
    const spec = closedTabs.shift();
    return openTab(spec);
  }

  function activateTab(tabId) {
    if (!tabs.some((t) => t.tabId === tabId)) return false;
    if (activeTabId === tabId) return true;
    switchGen += 1;
    activeTabId = tabId;
    reconcileSurfaceLifecycles();
    emit('tab_activated', { tabId, switchGen });
    return true;
  }

  function cycleTab(delta = 1) {
    if (tabs.length <= 1) return activeTabId;
    const idx = tabs.findIndex((t) => t.tabId === activeTabId);
    const nextIdx = (idx + (delta >= 0 ? 1 : -1) + tabs.length) % tabs.length;
    activateTab(tabs[nextIdx].tabId);
    return activeTabId;
  }

  function splitActiveTab(surfaceKind = 'source', direction = 'split-horizontal', opts = {}) {
    const tab = activeTab();
    if (tab.panes.length >= MAX_PANES_PER_TAB) {
      return { ok: false, reason: 'max_panes_reached', pane: null };
    }
    const mode = VALID_LAYOUT_SET.has(direction) && direction !== 'single'
      ? direction
      : 'split-horizontal';
    const pane = makePane(surfaceKind, {
      repoKey: opts.repoKey || tab.repoKey,
      title: opts.title,
      context: opts.context,
    });
    tab.panes.push(pane);
    tab.layoutMode = mode;
    tab.activePaneId = pane.paneId;
    focusMode = false;
    reconcileSurfaceLifecycles();
    emit('pane_split', { tabId: tab.tabId, paneId: pane.paneId, layoutMode: mode });
    return { ok: true, reason: null, pane };
  }

  function closePane(paneId) {
    const tab = activeTab();
    const idx = tab.panes.findIndex((p) => p.paneId === paneId);
    if (idx < 0) return { ok: false, reason: 'pane_not_found' };
    if (tab.panes.length <= 1) {
      return { ok: false, reason: 'cannot_close_last_pane' };
    }
    const [removed] = tab.panes.splice(idx, 1);
    if (tab.activePaneId === removed.paneId) {
      tab.activePaneId = tab.panes[Math.max(0, idx - 1)].paneId;
    }
    if (tab.panes.length === 1) {
      tab.layoutMode = 'single';
      focusMode = false;
    }
    reconcileSurfaceLifecycles();
    emit('pane_closed', { tabId: tab.tabId, paneId: removed.paneId });
    return { ok: true, reason: null, closedPaneId: removed.paneId };
  }

  function focusPane(paneId) {
    const tab = activeTab();
    if (!tab.panes.some((p) => p.paneId === paneId)) return false;
    if (tab.activePaneId === paneId) return true;
    tab.activePaneId = paneId;
    reconcileSurfaceLifecycles();
    emit('pane_focused', { tabId: tab.tabId, paneId });
    return true;
  }

  function cyclePane(delta = 1) {
    const tab = activeTab();
    if (tab.panes.length <= 1) return tab.activePaneId;
    const idx = tab.panes.findIndex((p) => p.paneId === tab.activePaneId);
    const nextIdx = (idx + (delta >= 0 ? 1 : -1) + tab.panes.length) % tab.panes.length;
    focusPane(tab.panes[nextIdx].paneId);
    return tab.activePaneId;
  }

  function setPaneSurface(paneId, surfaceKind) {
    if (!VALID_SURFACE_SET.has(surfaceKind)) return false;
    const tab = activeTab();
    const pane = tab.panes.find((p) => p.paneId === (paneId || tab.activePaneId));
    if (!pane) return false;
    if (pane.surfaceKind === surfaceKind) return true;
    const prev = mountedSurfaces.get(pane.paneId);
    if (prev && typeof onSurfaceDispose === 'function') {
      onSurfaceDispose({ paneId: pane.paneId, ...prev });
      mountedSurfaces.delete(pane.paneId);
    }
    pane.surfaceKind = surfaceKind;
    pane.title = defaultLabelForSurface(surfaceKind);
    pane.preserveLiveProcess = surfaceKind === 'terminal';
    reconcileSurfaceLifecycles();
    emit('pane_surface_changed', { tabId: tab.tabId, paneId: pane.paneId, surfaceKind });
    return true;
  }

  function setLayoutMode(mode) {
    if (!VALID_LAYOUT_SET.has(mode)) return false;
    const tab = activeTab();
    if (mode === 'single' && tab.panes.length > 1) {
      focusMode = true;
    } else {
      tab.layoutMode = mode;
      focusMode = false;
    }
    reconcileSurfaceLifecycles();
    emit('layout_mode_changed', { tabId: tab.tabId, layoutMode: tab.layoutMode, focusMode });
    return true;
  }

  function setSplitRatio(ratio) {
    const tab = activeTab();
    tab.splitRatio = clampRatio(ratio);
    emit('split_resized', { tabId: tab.tabId, splitRatio: tab.splitRatio });
    return tab.splitRatio;
  }

  function toggleFocusMode(explicit = null) {
    const next = explicit === null ? !focusMode : Boolean(explicit);
    if (focusMode === next) return focusMode;
    focusMode = next;
    reconcileSurfaceLifecycles();
    emit('focus_mode_toggled', { focusMode });
    return focusMode;
  }

  function toggleTerminalDock(explicit = null, { previousFocusId = null } = {}) {
    const next = explicit === null ? !terminalDockOpen : Boolean(explicit);
    if (next && !terminalDockOpen) {
      terminalPreviousFocus = previousFocusId || activePane().paneId;
    }
    terminalDockOpen = next;
    emit('terminal_dock_toggled', {
      terminalDockOpen,
      restoreFocusTarget: next ? null : terminalPreviousFocus,
    });
    return {
      open: terminalDockOpen,
      restoreFocusTarget: next ? null : terminalPreviousFocus,
    };
  }

  function setTerminalDockHeightRatio(ratio) {
    terminalDockHeightRatio = Math.min(0.75, Math.max(0.18, clampRatio(ratio)));
    emit('terminal_dock_resized', { terminalDockHeightRatio });
    return terminalDockHeightRatio;
  }

  function updatePaneContext(paneId, patch = {}) {
    const tab = activeTab();
    const pane = tab.panes.find((p) => p.paneId === (paneId || tab.activePaneId));
    if (!pane) return null;
    pane.context = cloneContextSnapshot({ ...pane.context, ...patch });
    if (pane.repoKey) {
      setBoundedRepoContext(pane.repoKey, pane.context);
    }
    emit('pane_context_updated', { tabId: tab.tabId, paneId: pane.paneId });
    return pane.context;
  }

  function switchRepository(nextRepoKey, { expectedGeneration = null } = {}) {
    const gen = ++switchGen;
    if (expectedGeneration !== null && expectedGeneration < switchGen - 1) {
      return { ok: false, stale: true, generation: gen };
    }
    const cleanRepo = String(nextRepoKey || '').trim();
    const curPane = activePane();
    if (curPane.repoKey) {
      setBoundedRepoContext(curPane.repoKey, curPane.context);
    }
    scope = normalizeScope({ ...scope, canonicalRepoId: cleanRepo });
    const tab = activeTab();
    tab.repoKey = cleanRepo;
    curPane.repoKey = cleanRepo;
    const restored = repoContextCache.get(cleanRepo);
    if (restored) {
      setBoundedRepoContext(cleanRepo, restored);
      curPane.context = cloneContextSnapshot({ ...restored, repoKey: cleanRepo });
    } else {
      curPane.context = cloneContextSnapshot({ repoKey: cleanRepo });
    }
    emit('repository_switched', { repoKey: cleanRepo, generation: gen, restored: Boolean(restored) });
    return { ok: true, stale: false, generation: gen, restored: Boolean(restored), context: curPane.context };
  }

  function pushFocusReturn(label = '') {
    const tab = activeTab();
    const pane = activePane();
    focusReturnStack.push({
      label: String(label || pane.title),
      tabId: tab.tabId,
      paneId: pane.paneId,
      repoKey: pane.repoKey,
      context: cloneContextSnapshot(pane.context),
      focusMode,
    });
    if (focusReturnStack.length > MAX_FOCUS_RETURN_DEPTH) {
      focusReturnStack.shift();
    }
    return focusReturnStack.length;
  }

  function popFocusReturn() {
    if (focusReturnStack.length === 0) return { ok: false, entry: null };
    const entry = focusReturnStack.pop();
    if (tabs.some((t) => t.tabId === entry.tabId)) {
      activeTabId = entry.tabId;
      const tab = activeTab();
      if (tab.panes.some((p) => p.paneId === entry.paneId)) {
        tab.activePaneId = entry.paneId;
        const pane = activePane();
        pane.context = cloneContextSnapshot(entry.context);
      }
    }
    focusMode = Boolean(entry.focusMode);
    reconcileSurfaceLifecycles();
    emit('focus_returned', { entry });
    return { ok: true, entry };
  }

  function setScope(nextScope = {}) {
    const prev = scope;
    const normalized = normalizeScope({ ...scope, ...nextScope });
    const accountChanged = prev.accountKey !== normalized.accountKey || prev.localUserKey !== normalized.localUserKey;
    scope = normalized;
    if (accountChanged || normalized.isTemporaryView || normalized.isHostedGuest) {
      clearPrivateState({ reason: accountChanged ? 'account_changed' : 'temporary_scope' });
    }
    emit('scope_updated', { scope });
    return scope;
  }

  function clearPrivateState({ reason = 'cleared' } = {}) {
    repoContextCache.clear();
    closedTabs.length = 0;
    focusReturnStack.length = 0;
    terminalPreviousFocus = null;
    for (const tab of tabs) {
      for (const pane of tab.panes) {
        if (pane.surfaceKind === 'browser') {
          pane.context.browserUrl = '';
        }
        pane.context.searchQuery = '';
      }
    }
    emit('private_state_cleared', { reason });
  }

  function exportPersistedLayout() {
    if (!isPersistenceAllowed()) return null;
    return {
      schema_version: WORKSTATION_LAYOUT_SCHEMA,
      workspace_id: workspaceId,
      scope: {
        local_user_key: scope.localUserKey,
        account_key: scope.accountKey,
        canonical_repo_id: scope.canonicalRepoId,
      },
      active_tab_id: activeTabId,
      focus_mode: focusMode,
      terminal_dock_open: terminalDockOpen,
      terminal_dock_height_ratio: terminalDockHeightRatio,
      tabs: tabs.map((t) => ({
        tab_id: t.tabId,
        title: t.title,
        repo_key: t.repoKey,
        layout_mode: t.layoutMode,
        split_ratio: t.splitRatio,
        active_pane_id: t.activePaneId,
        panes: t.panes.map((p) => ({
          pane_id: p.paneId,
          surface_kind: p.surfaceKind,
          title: p.title,
          repo_key: p.repoKey,
          context: {
            repoKey: p.context.repoKey,
            revisionSha: p.context.revisionSha,
            sliceId: p.context.sliceId,
            epochId: p.context.epochId,
            scrollTop: p.context.scrollTop,
            terminalSessionId: p.context.terminalSessionId,
            browserUrl: /^https?:\/\//i.test(p.context.browserUrl) ? p.context.browserUrl : '',
          },
        })),
      })),
    };
  }

  function restorePersistedLayout(snapshot) {
    if (!isPersistenceAllowed()) {
      return { ok: false, reason: 'persistence_not_permitted_for_scope' };
    }
    if (!snapshot || typeof snapshot !== 'object' || snapshot.schema_version !== WORKSTATION_LAYOUT_SCHEMA) {
      return { ok: false, reason: 'invalid_or_unsupported_schema' };
    }
    const snapScope = snapshot.scope || {};
    if (
      String(snapScope.local_user_key || '') !== scope.localUserKey
      || String(snapScope.account_key || '') !== scope.accountKey
      || String(snapScope.canonical_repo_id || '') !== scope.canonicalRepoId
    ) {
      return { ok: false, reason: 'scope_identity_mismatch' };
    }
    if (!Array.isArray(snapshot.tabs) || snapshot.tabs.length === 0) {
      return { ok: false, reason: 'empty_tabs' };
    }
    const restoredTabs = snapshot.tabs.slice(0, MAX_TABS).map((t) => makeTab({
      tabId: t.tab_id,
      title: t.title,
      repoKey: t.repo_key || scope.canonicalRepoId,
      layoutMode: t.layout_mode,
      splitRatio: t.split_ratio,
      activePaneId: t.active_pane_id,
      panes: Array.isArray(t.panes)
        ? t.panes.map((p) => ({
            paneId: p.pane_id,
            surfaceKind: p.surface_kind,
            title: p.title,
            repoKey: p.repo_key || scope.canonicalRepoId,
            context: p.context,
          }))
        : [],
    }));
    workspaceId = String(snapshot.workspace_id || workspaceId);
    tabs = restoredTabs;
    activeTabId = restoredTabs.some((t) => t.tabId === snapshot.active_tab_id)
      ? snapshot.active_tab_id
      : restoredTabs[0].tabId;
    focusMode = Boolean(snapshot.focus_mode);
    terminalDockOpen = Boolean(snapshot.terminal_dock_open);
    terminalDockHeightRatio = Math.min(0.75, Math.max(0.18, clampRatio(snapshot.terminal_dock_height_ratio ?? 0.36)));
    reconcileSurfaceLifecycles();
    emit('layout_restored', { workspaceId });
    return { ok: true, reason: null };
  }

  function getState() {
    const tab = activeTab();
    const pane = activePane();
    return {
      schemaVersion: WORKSTATION_LAYOUT_SCHEMA,
      workspaceId,
      scope,
      persistenceAllowed: isPersistenceAllowed(),
      switchGeneration: switchGen,
      focusMode,
      terminalDockOpen,
      terminalDockHeightRatio,
      activeTabId: tab.tabId,
      activePaneId: pane.paneId,
      activeTab: tab,
      activePane: pane,
      tabs: tabs.map((t) => ({
        ...t,
        panes: t.panes.map((p) => ({
          ...p,
          lifecycle: mountedSurfaces.get(p.paneId) || { mounted: false, suspended: false, preserveLiveProcess: p.preserveLiveProcess },
        })),
      })),
      focusReturnDepth: focusReturnStack.length,
      closedTabCount: closedTabs.length,
      repoContextCacheSize: repoContextCache.size,
      repoContextCacheMax: MAX_REPO_CONTEXT_CACHE,
      mountedSurfaceCount: [...mountedSurfaces.values()].filter((s) => s.mounted && !s.suspended).length,
      suspendedSurfaceCount: [...mountedSurfaces.values()].filter((s) => s.mounted && s.suspended).length,
    };
  }

  reconcileSurfaceLifecycles();

  return Object.freeze({
    getState,
    subscribe(fn) {
      if (typeof fn !== 'function') return () => {};
      listeners.add(fn);
      return () => listeners.delete(fn);
    },
    openTab,
    closeTab,
    reopenClosedTab,
    activateTab,
    cycleTab,
    splitActiveTab,
    closePane,
    focusPane,
    cyclePane,
    setPaneSurface,
    setLayoutMode,
    setSplitRatio,
    toggleFocusMode,
    toggleTerminalDock,
    setTerminalDockHeightRatio,
    updatePaneContext,
    switchRepository,
    pushFocusReturn,
    popFocusReturn,
    setScope,
    clearPrivateState,
    exportPersistedLayout,
    restorePersistedLayout,
    isPersistenceAllowed,
  });
}
