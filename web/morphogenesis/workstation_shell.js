import { classifyBrowserNavigationUrl } from './browser_surface.js';

export const WORKSTATION_LAYOUT_SCHEMA = 'darkmatter.workstation_layout.v1';
export const WORKSTATION_JOURNAL_SCHEMA = 'darkmatter.workspace_journal.v2';
export const WORKSTATION_TOKEN_HEADER = 'X-Darkmatter-Workstation-Token';
export const WORKSTATION_EPOCH_HEADER = 'X-Darkmatter-Session-Epoch';

export const WORKSTATION_PRIVACY_MODES = Object.freeze([
  'standard',
  'private',
  'incognito',
]);

export const WORKSTATION_LIFECYCLE_STATES = Object.freeze([
  'reattached_live_external',
  'detached_live',
  'process_exited',
  'unknown',
  'interrupted',
  'killed_after_reboot',
  'recoverable_governed_task',
]);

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
const VALID_PRIVACY_MODE_SET = new Set(WORKSTATION_PRIVACY_MODES);
const VALID_LIFECYCLE_SET = new Set(WORKSTATION_LIFECYCLE_STATES);
const FORBIDDEN_SECRET_KEY_SET = new Set([
  'secret', 'secret_value', 'plaintext', 'plaintext_secret', 'private_key',
  'kms_key_ref', 'kms_arn', 'signing_secret', 'access_token', 'refresh_token',
  'id_token', 'auth_token', 'token', 'tokens', 'api_key', 'apikey', 'password',
  'passwd', 'dsn', 'connection_string', 'client_secret', 'aws_secret_access_key',
  'aws_session_token', 'bearer_token', 'authorization', 'cookie', 'cookies',
  'set_cookie', 'credentials', 'raw_token', 'session_token', 'workstation_token',
  'vault_token', 'bao_token',
]);
const SECRET_VALUE_REDACT_RE = /(?:-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----|\b(?:authorization|cookie|set-cookie|x-darkmatter-workstation-token|x-api-key)\s*:\s*[^\r\n]+|\bBearer\s+[A-Za-z0-9._~+/=-]{8,}|\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b|\bgithub_pat_[A-Za-z0-9_]{20,}\b|\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b|\bsk-ant-[A-Za-z0-9_-]{20,}\b|\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{24,}\b|\b(?:sk|rk)_(?:live|test)_[A-Za-z0-9]{16,}\b|\bwhsec_[A-Za-z0-9]{16,}\b|\bsbp_[A-Za-z0-9]{20,}\b|\bsb_secret_[A-Za-z0-9_-]{16,}\b|\bnvapi-[A-Za-z0-9_-]{16,}\b|\bxox[baprs]-[A-Za-z0-9-]{10,}\b|\bAIza[0-9A-Za-z_-]{35}\b|\bhvs\.[A-Za-z0-9_-]{20,}\b|\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b|DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+|(?:[?&;\s]|^)(?:token|access_token|refresh_token|ticket|api_key|apikey|secret|session_token|workstation_token|password)=[^\s&;"']+)/gi;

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

function normalizePrivacyMode(raw) {
  const clean = String(raw || 'standard').trim().toLowerCase();
  if (!clean) return 'standard';
  return VALID_PRIVACY_MODE_SET.has(clean) ? clean : 'standard';
}

export function sanitizeRestorableBrowserUrl(rawUrl, opts = {}) {
  const raw = String(rawUrl || '').trim();
  if (!raw) return '';
  const dec = classifyBrowserNavigationUrl(raw, opts);
  if (!dec.allowed || dec.action !== 'embed_isolated' || !dec.normalizedUrl) {
    return '';
  }
  try {
    const parsed = new URL(dec.normalizedUrl);
    if (parsed.protocol !== 'https:' || parsed.username || parsed.password) {
      return '';
    }
    parsed.search = '';
    parsed.hash = '';
    return parsed.href;
  } catch {
    return '';
  }
}

export function redactContinuityText(rawText) {
  const str = String(rawText ?? '');
  if (!str) return '';
  return str.replace(SECRET_VALUE_REDACT_RE, '[REDACTED]').replace(/[\x00-\x1f\x7f]/g, ' ').trim();
}

export function stripSecretBearingFields(input, prefix = '') {
  const rejectedFields = [];
  if (!input || typeof input !== 'object' || Array.isArray(input)) {
    return { clean: null, rejectedFields };
  }
  const clean = {};
  for (const [k, v] of Object.entries(input)) {
    const low = String(k || '').trim().toLowerCase();
    const fieldPath = prefix ? `${prefix}.${low}` : low;
    if (!low) continue;
    if (FORBIDDEN_SECRET_KEY_SET.has(low)) {
      rejectedFields.push(fieldPath);
      continue;
    }
    if (typeof v === 'string') {
      const redacted = redactContinuityText(v);
      if (redacted !== v.replace(/[\x00-\x1f\x7f]/g, ' ').trim()) {
        rejectedFields.push(fieldPath);
      }
      clean[k] = redacted;
    } else if (typeof v === 'number' || typeof v === 'boolean') {
      clean[k] = v;
    } else if (v && typeof v === 'object' && !Array.isArray(v)) {
      const nested = stripSecretBearingFields(v, fieldPath);
      rejectedFields.push(...nested.rejectedFields);
      if (nested.clean && Object.keys(nested.clean).length > 0) {
        clean[k] = nested.clean;
      }
    }
  }
  return { clean: Object.keys(clean).length > 0 ? clean : null, rejectedFields };
}

function normalizeScope(scope = {}) {
  const localUserKey = String(scope.localUserKey || '').trim();
  const accountKey = String(scope.accountKey || '').trim();
  const explicitPrincipal = String(scope.principalId || '').trim();
  const principalId = explicitPrincipal || (localUserKey || accountKey ? `local:${localUserKey}|acct:${accountKey}` : '');
  const privacyMode = normalizePrivacyMode(scope.privacyMode);
  const sessionEpoch = Number.isFinite(Number(scope.sessionEpoch)) && Number(scope.sessionEpoch) > 0
    ? Math.floor(Number(scope.sessionEpoch))
    : 0;
  return Object.freeze({
    localUserKey,
    accountKey,
    principalId,
    canonicalRepoId: String(scope.canonicalRepoId || '').trim(),
    canonicalRepoRoot: String(scope.canonicalRepoRoot || '').trim(),
    privacyMode,
    sessionEpoch,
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
      && scope.privacyMode === 'standard'
      && !scope.isTemporaryView
      && !scope.isHostedGuest
      && (scope.localUserKey || scope.principalId)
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
    const accountChanged = prev.accountKey !== normalized.accountKey
      || prev.localUserKey !== normalized.localUserKey
      || prev.principalId !== normalized.principalId;
    const repoRootChanged = Boolean(
      prev.canonicalRepoRoot
      && normalized.canonicalRepoRoot
      && prev.canonicalRepoRoot !== normalized.canonicalRepoRoot,
    );
    const enteredPrivate = normalized.privacyMode === 'private' || normalized.privacyMode === 'incognito';
    scope = normalized;
    if (accountChanged || repoRootChanged || enteredPrivate || normalized.isTemporaryView || normalized.isHostedGuest) {
      const reason = accountChanged
        ? 'account_changed'
        : repoRootChanged
          ? 'repo_root_changed'
          : enteredPrivate
            ? `privacy_mode_${normalized.privacyMode}`
            : 'temporary_scope';
      clearPrivateState({ reason });
    }
    emit('scope_updated', { scope });
    return scope;
  }

  function setPrivacyMode(mode) {
    const raw = String(mode || '').trim().toLowerCase();
    if (!VALID_PRIVACY_MODE_SET.has(raw)) {
      return { ok: false, reason: 'invalid_privacy_mode', privacyMode: scope.privacyMode };
    }
    const prev = scope.privacyMode;
    scope = normalizeScope({ ...scope, privacyMode: raw });
    if (raw !== 'standard' || prev !== 'standard') {
      clearPrivateState({ reason: `privacy_mode_${raw}` });
    }
    emit('privacy_mode_changed', { privacyMode: raw, persistenceAllowed: isPersistenceAllowed() });
    return {
      ok: true,
      privacyMode: raw,
      persistenceAllowed: isPersistenceAllowed(),
      diskWrites: 0,
    };
  }

  function closePrivateSession() {
    clearPrivateState({ reason: 'private_session_closed' });
    tabs = [makeTab({ title: 'Observatory', surfaceKind: 'mesh', repoKey: '' })];
    activeTabId = tabs[0].tabId;
    focusMode = false;
    terminalDockOpen = false;
    scope = normalizeScope({ ...scope, privacyMode: 'standard' });
    reconcileSurfaceLifecycles();
    emit('private_session_closed', { scrubbed: true, diskWrites: 0 });
    return { ok: true, scrubbed: true, diskWrites: 0 };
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
        pane.context.camera = null;
        pane.context.filters = {};
      }
    }
    emit('private_state_cleared', { reason });
  }

  function exportPersistedLayout(urlOpts = {}) {
    if (!isPersistenceAllowed()) return null;
    return {
      schema_version: WORKSTATION_LAYOUT_SCHEMA,
      workspace_id: workspaceId,
      privacy_mode: 'standard',
      persist_raw_transcripts: false,
      transcript_retention_policy: 'none_default',
      session_epoch: scope.sessionEpoch,
      scope: {
        local_user_key: scope.localUserKey,
        account_key: scope.accountKey,
        principal_id: scope.principalId,
        canonical_repo_id: scope.canonicalRepoId,
        canonical_repo_root: scope.canonicalRepoRoot,
      },
      active_tab_id: activeTabId,
      focus_mode: focusMode,
      terminal_dock_open: terminalDockOpen,
      terminal_dock_height_ratio: terminalDockHeightRatio,
      tabs: tabs.map((t) => ({
        tab_id: t.tabId,
        title: redactContinuityText(t.title),
        repo_key: t.repoKey,
        layout_mode: t.layoutMode,
        split_ratio: t.splitRatio,
        active_pane_id: t.activePaneId,
        panes: t.panes.map((p) => {
          const cleanCam = stripSecretBearingFields(p.context.camera, 'camera').clean;
          const cleanFilters = stripSecretBearingFields(p.context.filters, 'filters').clean || {};
          return {
            pane_id: p.paneId,
            surface_kind: p.surfaceKind,
            title: redactContinuityText(p.title),
            repo_key: p.repoKey,
            context: {
              repoKey: p.context.repoKey,
              revisionSha: p.context.revisionSha,
              sliceId: p.context.sliceId,
              epochId: p.context.epochId,
              scrollTop: p.context.scrollTop,
              searchQuery: redactContinuityText(p.context.searchQuery),
              camera: cleanCam,
              filters: cleanFilters,
              terminalSessionId: p.context.terminalSessionId,
              browserUrl: sanitizeRestorableBrowserUrl(p.context.browserUrl, urlOpts),
            },
          };
        }),
      })),
    };
  }

  function restorePersistedLayout(snapshot, urlOpts = {}) {
    if (!isPersistenceAllowed()) {
      return { ok: false, reason: 'persistence_not_permitted_for_scope' };
    }
    if (!snapshot || typeof snapshot !== 'object' || snapshot.schema_version !== WORKSTATION_LAYOUT_SCHEMA) {
      return { ok: false, reason: 'invalid_or_unsupported_schema' };
    }
    if (snapshot.privacy_mode && snapshot.privacy_mode !== 'standard') {
      return { ok: false, reason: 'private_mode_restore_denied' };
    }
    const snapScope = snapshot.scope || {};
    if (
      String(snapScope.local_user_key || '') !== scope.localUserKey
      || String(snapScope.account_key || '') !== scope.accountKey
      || String(snapScope.canonical_repo_id || '') !== scope.canonicalRepoId
    ) {
      return { ok: false, reason: 'scope_identity_mismatch' };
    }
    if (snapScope.principal_id && scope.principalId && String(snapScope.principal_id) !== scope.principalId) {
      return { ok: false, reason: 'scope_identity_mismatch' };
    }
    if (
      (snapScope.canonical_repo_root || scope.canonicalRepoRoot)
      && String(snapScope.canonical_repo_root || '') !== scope.canonicalRepoRoot
    ) {
      return { ok: false, reason: 'canonical_repo_root_mismatch' };
    }
    if (scope.sessionEpoch > 0 && Number(snapshot.session_epoch) > 0 && Number(snapshot.session_epoch) !== scope.sessionEpoch) {
      return { ok: false, reason: 'session_epoch_mismatch' };
    }
    if (!Array.isArray(snapshot.tabs) || snapshot.tabs.length === 0) {
      return { ok: false, reason: 'empty_tabs' };
    }
    let droppedBrowserUrls = 0;
    const rejectedSecretFields = [];
    const restoredTabs = snapshot.tabs.slice(0, MAX_TABS).map((t) => makeTab({
      tabId: t.tab_id,
      title: redactContinuityText(t.title),
      repoKey: t.repo_key || scope.canonicalRepoId,
      layoutMode: t.layout_mode,
      splitRatio: t.split_ratio,
      activePaneId: t.active_pane_id,
      panes: Array.isArray(t.panes)
        ? t.panes.map((p) => {
            const rawCtx = p.context && typeof p.context === 'object' ? p.context : {};
            const camRes = stripSecretBearingFields(rawCtx.camera, 'camera');
            const fltRes = stripSecretBearingFields(rawCtx.filters, 'filters');
            rejectedSecretFields.push(...camRes.rejectedFields, ...fltRes.rejectedFields);
            const rawUrl = String(rawCtx.browserUrl || '').trim();
            const safeUrl = sanitizeRestorableBrowserUrl(rawUrl, urlOpts);
            if (rawUrl && !safeUrl) droppedBrowserUrls += 1;
            return {
              paneId: p.pane_id,
              surfaceKind: p.surface_kind,
              title: redactContinuityText(p.title),
              repoKey: p.repo_key || scope.canonicalRepoId,
              context: {
                ...rawCtx,
                searchQuery: redactContinuityText(rawCtx.searchQuery),
                camera: camRes.clean,
                filters: fltRes.clean || {},
                browserUrl: safeUrl,
              },
            };
          })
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
    emit('layout_restored', { workspaceId, droppedBrowserUrls, rejectedSecretFields });
    return {
      ok: true,
      reason: null,
      droppedBrowserUrls,
      rejectedSecretFields: [...new Set(rejectedSecretFields)],
    };
  }

  function getState() {
    const tab = activeTab();
    const pane = activePane();
    return {
      schemaVersion: WORKSTATION_LAYOUT_SCHEMA,
      workspaceId,
      scope,
      privacyMode: scope.privacyMode,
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
    setPrivacyMode,
    closePrivateSession,
    clearPrivateState,
    exportPersistedLayout,
    restorePersistedLayout,
    isPersistenceAllowed,
  });
}

function normalizeHonestLifecycleState(rawLifecycle, rawReconciled) {
  const cand1 = String(rawLifecycle || '').trim().toLowerCase();
  if (VALID_LIFECYCLE_SET.has(cand1)) return cand1;
  const cand2 = String(rawReconciled || '').trim().toLowerCase();
  if (VALID_LIFECYCLE_SET.has(cand2)) return cand2;
  if (cand2 === 'live_reattachable') return 'detached_live';
  if (cand2 === 'exited' || cand2 === 'terminated') return 'process_exited';
  // NEVER emit synthetic 'running' status when live OS identity is unverified (#120).
  return 'unknown';
}

/**
 * Pure deterministic client-side workspace journal reconciler (#120).
 * Enforces zero synthetic 'running' states, zero implicit command re-execution,
 * default zero raw transcript retention, secret-field rejection, and URL policy
 * filtering across terminal tabs, governed agent workloads, and browser tabs.
 */
export function reconcileJournalSnapshot(rawJournal, urlOpts = {}) {
  if (!rawJournal || typeof rawJournal !== 'object') {
    return Object.freeze({
      schema_version: WORKSTATION_JOURNAL_SCHEMA,
      privacy_mode: 'standard',
      persist_raw_transcripts: false,
      transcript_retention_policy: 'none_default',
      implicit_rerun_blocked: true,
      restore_status: 'empty',
      terminals: Object.freeze([]),
      workloads: Object.freeze([]),
      browser_tabs: Object.freeze([]),
      dropped_browser_tabs: 0,
      rejected_secret_fields: Object.freeze([]),
      synthetic_running_emitted: false,
    });
  }

  const camClean = stripSecretBearingFields(rawJournal.camera, 'camera');
  const fltClean = stripSecretBearingFields(rawJournal.filters, 'filters');
  const rejected = new Set([
    ...(Array.isArray(rawJournal.rejected_secret_fields) ? rawJournal.rejected_secret_fields : []),
    ...camClean.rejectedFields,
    ...fltClean.rejectedFields,
  ]);

  const rawSearch = String(rawJournal.search_query || '');
  const cleanSearch = redactContinuityText(rawSearch);
  if (cleanSearch !== rawSearch.replace(/[\x00-\x1f\x7f]/g, ' ').trim()) {
    rejected.add('search_query');
  }

  const terminals = (Array.isArray(rawJournal.terminals) ? rawJournal.terminals : []).map((t) => {
    const lifecycle = normalizeHonestLifecycleState(t?.lifecycle_status, t?.reconciled_state);
    if (t?.raw_transcript || t?.scrollback) {
      rejected.add('terminal.raw_transcript');
    }
    return Object.freeze({
      session_id: String(t?.session_id || ''),
      title: redactContinuityText(t?.title || ''),
      repo_id: String(t?.repo_id || ''),
      canonical_cwd: String(t?.canonical_cwd || ''),
      authority_profile: String(t?.authority_profile || ''),
      task_id: String(t?.task_id || ''),
      reconciled_state: lifecycle,
      lifecycle_status: lifecycle,
      reconcile_reason: redactContinuityText(t?.reconcile_reason || ''),
      ui_attached: Boolean(t?.ui_attached),
      can_reattach: Boolean(t?.can_reattach),
      implicit_rerun_blocked: true,
      transcript_stored: false,
    });
  });

  const workloads = (Array.isArray(rawJournal.workloads) ? rawJournal.workloads : []).map((w) => {
    const lifecycle = normalizeHonestLifecycleState(w?.lifecycle_status, w?.reconciled_state);
    return Object.freeze({
      workload_id: String(w?.workload_id || ''),
      session_id: String(w?.session_id || ''),
      repo_id: String(w?.repo_id || ''),
      task_id: String(w?.task_id || ''),
      kind: String(w?.kind || ''),
      lifecycle_status: lifecycle,
      reconciled_state: lifecycle,
      reconcile_reason: redactContinuityText(w?.reconcile_reason || ''),
      orphan_detected: Boolean(w?.orphan_detected),
      implicit_rerun_blocked: true,
      grants_authority: false,
      establishes_verified_completion: false,
    });
  });

  let droppedBrowserTabs = Number.isFinite(Number(rawJournal.dropped_browser_tabs))
    ? Number(rawJournal.dropped_browser_tabs)
    : 0;
  const browserTabs = [];
  for (const bt of (Array.isArray(rawJournal.browser_tabs) ? rawJournal.browser_tabs : [])) {
    const safeUrl = sanitizeRestorableBrowserUrl(bt?.url, urlOpts);
    if (!safeUrl) {
      droppedBrowserTabs += 1;
      continue;
    }
    browserTabs.push(Object.freeze({
      tab_id: String(bt?.tab_id || ''),
      title: redactContinuityText(bt?.title || ''),
      url: safeUrl,
      lifecycle_status: 'restorable_metadata_only',
    }));
  }

  return Object.freeze({
    schema_version: String(rawJournal.schema_version || WORKSTATION_JOURNAL_SCHEMA),
    workspace_id: String(rawJournal.workspace_id || ''),
    principal_id: String(rawJournal.principal_id || ''),
    repo_id: String(rawJournal.repo_id || rawJournal.selected_repo_id || ''),
    canonical_repo_root: String(rawJournal.canonical_repo_root || rawJournal.scope?.canonical_repo_root || ''),
    revision: String(rawJournal.revision || rawJournal.selected_revision || ''),
    boot_id: String(rawJournal.boot_id || ''),
    privacy_mode: normalizePrivacyMode(rawJournal.privacy_mode),
    persist_raw_transcripts: false,
    transcript_retention_policy: 'none_default',
    search_query: cleanSearch,
    camera: camClean.clean,
    filters: fltClean.clean || {},
    restored_after_boot: Boolean(rawJournal.restored_after_boot),
    clock_jump_detected: Boolean(rawJournal.clock_jump_detected),
    implicit_rerun_blocked: true,
    restore_status: String(rawJournal.restore_status || 'restored'),
    terminals: Object.freeze(terminals),
    workloads: Object.freeze(workloads),
    browser_tabs: Object.freeze(browserTabs),
    dropped_browser_tabs: droppedBrowserTabs,
    rejected_secret_fields: Object.freeze([...rejected].sort()),
    synthetic_running_emitted: false,
  });
}

/**
 * Authenticated loopback continuity client (#120).
 * Coordinates atomic workspace journal save/restore/reconcile/reset, privacy mode
 * zero-write enforcement, account switching, session revocation recovery, and
 * sleep/wake or disconnect/reconnect lifecycle reconciliation.
 */
export function createWorkspaceContinuityClient({
  baseUrl = '',
  fetchImpl = typeof fetch === 'function' ? fetch.bind(globalThis) : null,
  shellController = null,
  onStateChange = null,
} = {}) {
  let token = '';
  let sessionEpoch = 0;
  let privacyMode = 'standard';
  let lastJournal = null;
  let lastStatus = 'idle';
  let diskWritesAttempted = 0;

  function resolveUrl(p) {
    if (!baseUrl) return p;
    return `${baseUrl.replace(/\/$/, '')}${p}`;
  }

  function emit(reason) {
    if (typeof onStateChange === 'function') {
      try { onStateChange(getState(), { reason }); } catch {}
    }
  }

  function authHeaders() {
    const hdrs = { Accept: 'application/json' };
    if (token) hdrs[WORKSTATION_TOKEN_HEADER] = token;
    if (sessionEpoch > 0) hdrs[WORKSTATION_EPOCH_HEADER] = String(sessionEpoch);
    return hdrs;
  }

  async function authenticate({ userId = '', accountId = '', principalId = '', mode = 'standard' } = {}) {
    if (!fetchImpl) throw new Error('HTTP transport unavailable');
    const cleanMode = normalizePrivacyMode(mode);
    const resp = await fetchImpl(resolveUrl('/api/v1/workstation/session'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify({
        user_id: userId,
        account_id: accountId,
        principal_id: principalId,
        privacy_mode: cleanMode,
      }),
    });
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      return { ok: false, status: resp.status, error: data.error || `http_${resp.status}` };
    }
    token = String(data.token || '');
    sessionEpoch = Number(data.session_epoch || 0);
    privacyMode = normalizePrivacyMode(data.privacy_mode || cleanMode);
    if (shellController && typeof shellController.setScope === 'function') {
      shellController.setScope({
        localUserKey: userId || data.local_user_id || '',
        accountKey: accountId || data.account_id || '',
        principalId: principalId || data.principal_id || '',
        privacyMode,
        sessionEpoch,
      });
    }
    emit('session_authenticated');
    return { ok: true, status: resp.status, sessionEpoch, privacyMode, data };
  }

  function handleUnauthorized() {
    token = '';
    sessionEpoch = 0;
    lastJournal = null;
    lastStatus = 'session_revoked';
    if (shellController && typeof shellController.clearPrivateState === 'function') {
      shellController.clearPrivateState({ reason: 'session_revoked' });
    }
    emit('session_revoked');
  }

  async function saveCheckpoint(snapshot) {
    const reqMode = normalizePrivacyMode(snapshot?.privacy_mode || snapshot?.scope?.privacy_mode || privacyMode);
    const isTemp = Boolean(snapshot?.scope?.temporary_view || shellController?.getState?.()?.scope?.isTemporaryView);
    if (isTemp) {
      lastStatus = 'temporary_denied';
      emit('save_blocked_temporary');
      return { ok: false, status: 403, error: 'temporary_denied', diskWritesAttempted };
    }
    if (reqMode === 'private' || reqMode === 'incognito') {
      lastStatus = 'private_mode_ephemeral';
      emit('save_blocked_private_mode');
      return { ok: false, status: 403, error: 'private_mode_persistence_disabled', diskWritesAttempted };
    }
    if (!token) {
      return { ok: false, status: 401, error: 'workstation_token_required', diskWritesAttempted };
    }
    diskWritesAttempted += 1;
    const resp = await fetchImpl(resolveUrl('/api/v1/workstation/journal'), {
      method: 'PUT',
      headers: { ...authHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify(snapshot),
    });
    const data = await resp.json().catch(() => ({}));
    if (resp.status === 401) {
      handleUnauthorized();
      return { ok: false, status: 401, error: data.error || 'workstation_session_revoked', diskWritesAttempted };
    }
    if (resp.ok && data.journal) {
      lastJournal = reconcileJournalSnapshot(data.journal);
      lastStatus = 'saved';
      emit('checkpoint_saved');
    }
    return { ok: resp.ok, status: resp.status, data, journal: lastJournal, diskWritesAttempted };
  }

  async function restoreWorkspace({
    userId = '',
    accountId = '',
    principalId = '',
    repoId = '',
    repoRoot = '',
    temporary = false,
    mode = privacyMode,
    trigger = 'relaunch',
    clockJumpMs = 0,
  } = {}) {
    const effMode = normalizePrivacyMode(mode);
    if (temporary) {
      lastJournal = null;
      lastStatus = 'temporary_denied';
      emit('restore_blocked_temporary');
      return { ok: false, status: 403, error: 'temporary_denied', journal: null };
    }
    if (effMode === 'private' || effMode === 'incognito') {
      lastJournal = reconcileJournalSnapshot({ privacy_mode: effMode, restore_status: 'private_mode_ephemeral' });
      lastStatus = 'private_mode_ephemeral';
      emit('restore_private_ephemeral');
      return { ok: true, status: 200, journal: lastJournal };
    }
    if (!token) {
      return { ok: false, status: 401, error: 'workstation_token_required', journal: null };
    }
    const qs = new URLSearchParams();
    if (userId) qs.set('user_id', userId);
    if (accountId) qs.set('account_id', accountId);
    if (principalId) qs.set('principal_id', principalId);
    if (repoId) qs.set('repo_id', repoId);
    if (repoRoot) qs.set('repo_root', repoRoot);
    qs.set('privacy_mode', effMode);
    if (trigger) qs.set('trigger', trigger);
    if (clockJumpMs > 0) qs.set('clock_jump_ms', String(clockJumpMs));
    const resp = await fetchImpl(resolveUrl(`/api/v1/workstation/journal?${qs.toString()}`), {
      method: 'GET',
      headers: authHeaders(),
    });
    const data = await resp.json().catch(() => ({}));
    if (resp.status === 401) {
      handleUnauthorized();
      return { ok: false, status: 401, error: data.error || 'workstation_session_revoked', journal: null };
    }
    if (!resp.ok) {
      lastStatus = data.error || `http_${resp.status}`;
      emit('restore_denied');
      return { ok: false, status: resp.status, error: data.error || `http_${resp.status}`, journal: null };
    }
    lastJournal = reconcileJournalSnapshot(data.journal);
    lastStatus = String(data.status || lastJournal.restore_status || 'restored');
    emit('workspace_restored');
    return { ok: true, status: resp.status, restoreStatus: lastStatus, journal: lastJournal };
  }

  async function reconcileAfterInterruption({ scope = {}, repoId = '', trigger = 'sleep_wake', clockJumpMs = 0, event = null } = {}) {
    if (!token) {
      return { ok: false, status: 401, error: 'workstation_token_required', journal: null };
    }
    const resp = await fetchImpl(resolveUrl('/api/v1/workstation/journal/reconcile'), {
      method: 'POST',
      headers: { ...authHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify({
        scope,
        repo_id: repoId,
        session_epoch: sessionEpoch,
        trigger,
        clock_jump_ms: clockJumpMs,
        event,
      }),
    });
    const data = await resp.json().catch(() => ({}));
    if (resp.status === 401) {
      handleUnauthorized();
      return { ok: false, status: 401, error: data.error || 'workstation_session_revoked', journal: null };
    }
    if (resp.ok && data.journal) {
      lastJournal = reconcileJournalSnapshot(data.journal);
      lastStatus = String(data.status || 'reconciled');
      emit('workspace_reconciled');
    }
    return {
      ok: resp.ok,
      status: resp.status,
      applied: Boolean(data.applied),
      eventReason: String(data.event_reason || ''),
      journal: lastJournal,
    };
  }

  async function switchAccount({ userId = '', accountId = '', principalId = '', mode = 'standard' } = {}) {
    if (!token) {
      return { ok: false, status: 401, error: 'workstation_token_required' };
    }
    const resp = await fetchImpl(resolveUrl('/api/v1/workstation/session/switch-account'), {
      method: 'POST',
      headers: { ...authHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify({
        user_id: userId,
        account_id: accountId,
        principal_id: principalId,
        privacy_mode: normalizePrivacyMode(mode),
      }),
    });
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      return { ok: false, status: resp.status, error: data.error || `http_${resp.status}` };
    }
    token = String(data.token || '');
    sessionEpoch = Number(data.session_epoch || 0);
    privacyMode = normalizePrivacyMode(data.privacy_mode || mode);
    lastJournal = null;
    lastStatus = 'account_switched';
    if (shellController && typeof shellController.setScope === 'function') {
      shellController.setScope({
        localUserKey: data.local_user_id || userId,
        accountKey: data.account_id || accountId,
        principalId: data.principal_id || principalId,
        privacyMode,
        sessionEpoch,
      });
    }
    emit('account_switched');
    return { ok: true, status: resp.status, sessionEpoch, previousPrincipalScrubbed: Boolean(data.previous_principal_scrubbed) };
  }

  async function setPrivacyMode(nextMode, { closePrivateSession = false } = {}) {
    const clean = normalizePrivacyMode(nextMode);
    privacyMode = closePrivateSession ? 'standard' : clean;
    if (shellController) {
      if (closePrivateSession && typeof shellController.closePrivateSession === 'function') {
        shellController.closePrivateSession();
      } else if (typeof shellController.setPrivacyMode === 'function') {
        shellController.setPrivacyMode(clean);
      }
    }
    if (clean !== 'standard' || closePrivateSession) {
      lastJournal = null;
    }
    if (token && fetchImpl) {
      const resp = await fetchImpl(resolveUrl('/api/v1/workstation/session/privacy'), {
        method: 'POST',
        headers: { ...authHeaders(), 'Content-Type': 'application/json' },
        body: JSON.stringify({ privacy_mode: clean, close_private_session: Boolean(closePrivateSession) }),
      });
      const data = await resp.json().catch(() => ({}));
      emit('privacy_mode_updated');
      return { ok: resp.ok, status: resp.status, privacyMode, data };
    }
    emit('privacy_mode_updated');
    return { ok: true, status: 200, privacyMode, diskWrites: 0 };
  }

  async function resetWorkspace({ scope = {}, repoId = '', clearAll = false } = {}) {
    if (!token) {
      return { ok: false, status: 401, error: 'workstation_token_required' };
    }
    const resp = await fetchImpl(resolveUrl('/api/v1/workstation/journal/reset'), {
      method: 'POST',
      headers: { ...authHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify({ scope, repo_id: repoId, clear_all: Boolean(clearAll) }),
    });
    const data = await resp.json().catch(() => ({}));
    if (resp.status === 401) {
      handleUnauthorized();
      return { ok: false, status: 401, error: data.error || 'workstation_session_revoked' };
    }
    if (resp.ok) {
      lastJournal = null;
      lastStatus = 'reset';
      if (shellController && typeof shellController.clearPrivateState === 'function') {
        shellController.clearPrivateState({ reason: 'explicit_workspace_reset' });
      }
      emit('workspace_reset');
    }
    return {
      ok: resp.ok,
      status: resp.status,
      authoritativeStoresUntouched: Boolean(data.authoritative_stores_untouched),
      data,
    };
  }

  function getState() {
    return Object.freeze({
      authenticated: Boolean(token),
      sessionEpoch,
      privacyMode,
      lastStatus,
      journal: lastJournal,
      diskWritesAttempted,
    });
  }

  return Object.freeze({
    authenticate,
    saveCheckpoint,
    restoreWorkspace,
    reconcileAfterInterruption,
    switchAccount,
    setPrivacyMode,
    resetWorkspace,
    getState,
  });
}

/**
 * XSS-safe DOM renderer for workspace continuity, privacy mode, honest lifecycle
 * reconciliation badges, and explicit reset controls (#120).
 * Uses strictly createElement + textContent (zero raw HTML sinks, zero U+2014 em-dashes).
 */
export function renderWorkspaceContinuityControls(containerEl, journalState, {
  doc = containerEl?.ownerDocument || (typeof document !== 'undefined' ? document : null),
  onPrivacyModeChange = null,
  onReconcile = null,
  onReset = null,
} = {}) {
  if (!containerEl || !doc) return null;
  while (containerEl.firstChild) containerEl.removeChild(containerEl.firstChild);

  const snap = reconcileJournalSnapshot(journalState);
  const section = doc.createElement('section');
  section.setAttribute('data-continuity-panel', 'true');
  section.setAttribute('data-privacy-mode', snap.privacy_mode);
  section.setAttribute('data-implicit-rerun-blocked', 'true');
  section.setAttribute('data-transcript-policy', snap.transcript_retention_policy);

  const header = doc.createElement('div');
  header.setAttribute('data-continuity-header', 'true');
  const title = doc.createElement('strong');
  title.textContent = `Workspace Continuity (${snap.privacy_mode} | ${snap.restore_status})`;
  header.appendChild(title);

  const policyNote = doc.createElement('span');
  policyNote.setAttribute('data-continuity-policy-note', 'true');
  policyNote.textContent = 'No raw terminal transcript persistence by default; no implicit command re-execution.';
  header.appendChild(policyNote);

  const actions = doc.createElement('div');
  actions.setAttribute('data-continuity-actions', 'true');
  for (const mode of WORKSTATION_PRIVACY_MODES) {
    const btn = doc.createElement('button');
    btn.type = 'button';
    btn.setAttribute('data-continuity-privacy-btn', mode);
    btn.setAttribute('aria-pressed', snap.privacy_mode === mode ? 'true' : 'false');
    btn.textContent = mode;
    if (typeof onPrivacyModeChange === 'function') {
      btn.addEventListener('click', () => onPrivacyModeChange(mode));
    }
    actions.appendChild(btn);
  }
  if (typeof onReconcile === 'function') {
    const recBtn = doc.createElement('button');
    recBtn.type = 'button';
    recBtn.setAttribute('data-continuity-action', 'reconcile');
    recBtn.textContent = 'Reconcile';
    recBtn.addEventListener('click', () => onReconcile());
    actions.appendChild(recBtn);
  }
  if (typeof onReset === 'function') {
    const resetBtn = doc.createElement('button');
    resetBtn.type = 'button';
    resetBtn.setAttribute('data-continuity-action', 'reset');
    resetBtn.textContent = 'Reset Workspace';
    resetBtn.addEventListener('click', () => onReset());
    actions.appendChild(resetBtn);
  }
  header.appendChild(actions);
  section.appendChild(header);

  const list = doc.createElement('div');
  list.setAttribute('data-continuity-items', 'true');
  for (const term of snap.terminals) {
    const row = doc.createElement('div');
    row.setAttribute('data-continuity-terminal', term.session_id);
    row.setAttribute('data-lifecycle-state', term.lifecycle_status);
    row.textContent = `Terminal ${term.title || term.session_id}: ${term.lifecycle_status}`;
    list.appendChild(row);
  }
  for (const wl of snap.workloads) {
    const row = doc.createElement('div');
    row.setAttribute('data-continuity-workload', wl.workload_id);
    row.setAttribute('data-lifecycle-state', wl.lifecycle_status);
    row.textContent = `Workload ${wl.workload_id}: ${wl.lifecycle_status}`;
    list.appendChild(row);
  }
  for (const tab of snap.browser_tabs) {
    const row = doc.createElement('div');
    row.setAttribute('data-continuity-browser-tab', tab.tab_id);
    row.setAttribute('data-lifecycle-state', tab.lifecycle_status);
    row.textContent = `Browser ${tab.title || tab.url}: ${tab.lifecycle_status}`;
    list.appendChild(row);
  }
  section.appendChild(list);
  containerEl.appendChild(section);
  return section;
}
