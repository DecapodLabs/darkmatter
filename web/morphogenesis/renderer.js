import { mountSuperstructure } from './superstructure_controller.js';
import { createLocalHttpAdapter } from './local_http_adapter.js';

const LOCAL_SHARING_CONTEXT_COPY = Object.freeze({
  workspace: {
    explanation: 'Team sharing gives authorized teammates and their agents access to the same tasks, decisions, history, and checks. Your local files stay on this machine and you can keep working locally for free.',
    sampleContext: 'In a shared workspace, both engineers see the same tasks, decisions, history, and checks tied to each revision without copying local databases.',
  },
  task: {
    explanation: 'This task is stored only in your local checkout. Team sharing lets authorized teammates and their agents pick up the same tasks, decisions, and checks without overwriting your local work.',
    sampleContext: 'One engineer’s agent claims a task and records a UTC timestamp decision; a teammate’s agent picks up the task at Revision B and verifies the recorded check.',
  },
  decision: {
    explanation: 'This decision is recorded only on this machine. Team sharing gives authorized teammates and their agents access to the same decisions and checks while keeping local browsing free.',
    sampleContext: 'One engineer’s agent records the UTC timestamp decision; a teammate’s agent reads that decision and checks that the timezone test passed at Revision B.',
  },
  history: {
    explanation: 'This history view comes from your local Git checkout and local records. Team sharing connects authorized teammates and their agents to shared decisions and checks bound to the same revisions.',
    sampleContext: 'Across Revision A and Revision B, both engineers and their agents inspect the same decision trail and revision-bound verification history.',
  },
  proof: {
    explanation: 'This proof status is evaluated from your local checkout and is not shared. Team sharing lets authorized teammates and their agents review the same revision-bound proofs and decisions.',
    sampleContext: 'After one engineer’s agent records the UTC decision, a teammate’s agent checks that the timezone test passed at Revision B before continuing.',
  },
});

export function createLocalTeamSharing(doc, hostAdapter) {
  const make = (tag, id, text) => {
    const node = doc.createElement(tag);
    if (id) node.id = id;
    if (text) node.textContent = text;
    return node;
  };
  const dialog = make('dialog', 'dm-local-team-sharing');
  dialog.setAttribute('aria-labelledby', 'dm-team-sharing-title');
  const title = make('h2', 'dm-team-sharing-title', 'Pick up the work together');
  title.tabIndex = -1;
  const sourceBadge = make('p', 'dm-team-sharing-source', 'Local workspace · Not shared');
  sourceBadge.setAttribute('data-team-sharing-source', 'local');
  const explanation = make('p', 'dm-team-sharing-explanation', LOCAL_SHARING_CONTEXT_COPY.workspace.explanation);
  const details = make('details');
  const learn = make('summary', 'dm-team-sharing-learn', 'Learn more');
  const sample = make('section');
  sample.setAttribute('data-team-sharing-sample', '');
  const sampleContext = make('p', 'dm-team-sharing-sample-context', LOCAL_SHARING_CONTEXT_COPY.workspace.sampleContext);
  sample.append(
    make('h3', '', 'Sample project (synthetic example)'),
    make('p', '', 'Two engineers and their agents review the same repository: one engineer’s agent records the decision to use UTC for imported timestamps, and a teammate’s agent finds that decision and checks that the timezone test passed at Revision B.'),
    sampleContext,
  );
  details.append(
    learn,
    make('p', 'dm-team-sharing-paid-detail', 'Personal work is free. With Darkmatter Pro, you pay for access to your team’s hosted workspace.'),
    sample,
    make('p', '', 'If you choose to connect a repository online, you review what to share and who can read it before sharing begins. Viewing this example never sends local data, changes backends, or starts checkout.'),
  );
  const offlineNote = make('p', 'dm-team-sharing-offline', 'Offline example only · Your local tasks, decisions, history, and proofs remain usable offline without sign-in or network access.');
  offlineNote.hidden = true;
  const actions = make('div');
  actions.className = 'dm-team-sharing-actions';
  let opener = null;
  let handedOff = false;
  let policyCheck = null;
  const informationURL = hostAdapter?.getTeamSharingInformationURL?.();
  const online = informationURL && typeof hostAdapter?.fetchHealth === 'function'
    ? make('a', 'dm-team-sharing-online', 'View team options')
    : null;
  if (online) {
    online.hidden = true;
    online.target = '_blank';
    online.rel = 'noopener noreferrer';
    online.addEventListener('click', event => {
      if (online.hidden || handedOff || !dialog.open) {
        event.preventDefault();
        return;
      }
      handedOff = true;
      dialog.close();
    });
    actions.append(online);
  }
  function isBrowserOffline() {
    return doc?.defaultView?.navigator?.onLine === false;
  }
  function resetOnlineAction() {
    policyCheck?.abort();
    policyCheck = null;
    offlineNote.hidden = true;
    if (online) {
      online.hidden = true;
      online.removeAttribute('href');
    }
  }
  async function checkOnlineAvailability(signal) {
    if (isBrowserOffline()) {
      offlineNote.hidden = false;
      return;
    }
    let health;
    try {
      health = await hostAdapter.fetchHealth({ signal });
    } catch {
      if (!signal.aborted && dialog.open) offlineNote.hidden = false;
      return;
    }
    if (signal.aborted || !dialog.open) return;
    if (health?.status !== 'ok' || health.air_gap_enforced !== false || health.remote_view_enabled) {
      offlineNote.hidden = false;
      return;
    }
    offlineNote.hidden = true;
    online.href = informationURL;
    online.hidden = false;
  }
  const dismiss = make('button', 'dm-team-sharing-dismiss', 'Keep working locally');
  dismiss.type = 'button';
  actions.append(dismiss);
  dialog.append(title, sourceBadge, explanation, details, offlineNote, actions);
  const hostContainer = doc.body || doc.documentElement;
  if (hostContainer && typeof hostContainer.appendChild === 'function') {
    hostContainer.appendChild(dialog);
  }

  let docEscAttached = false;
  const onDocKeydown = event => {
    if (event.key === 'Escape' && dialog.open) {
      event.preventDefault?.();
      event.stopPropagation?.();
      dialog.close();
    }
  };
  const detachDocEscape = () => {
    if (docEscAttached) {
      doc.removeEventListener?.('keydown', onDocKeydown);
      docEscAttached = false;
    }
  };

  dialog.addEventListener('keydown', event => {
    event.stopPropagation?.();
    if (event.key === 'Escape' && dialog.open) {
      event.preventDefault?.();
      dialog.close();
    }
  });
  dialog.addEventListener('click', event => {
    if (event.target === dialog && dialog.open) {
      dialog.close();
    }
  });
  dialog.addEventListener('close', () => {
    if (dialog.open) return;
    detachDocEscape();
    resetOnlineAction();
    opener?.focus?.({ preventScroll: true });
    opener = null;
  });
  dismiss.addEventListener('click', () => dialog.close());

  return {
    open(trigger, contextOpts = {}) {
      if (dialog.open) return;
      const surface = trigger?.closest?.('.workspace-app, .dm-superstructure-root');
      if (surface?.querySelector('#loading-veil:not(.hidden)')) return;
      if (surface?.getAttribute?.('data-workspace-source') === 'shared') return;
      if (surface?.querySelector?.('#observer-access-banner:not(.hidden)')) return;
      const ctxKey = typeof contextOpts === 'string'
        ? contextOpts
        : String(contextOpts?.context || trigger?.getAttribute?.('data-local-team-sharing') || 'workspace');
      const copy = LOCAL_SHARING_CONTEXT_COPY[ctxKey] || LOCAL_SHARING_CONTEXT_COPY.workspace;
      const label = (typeof contextOpts === 'object' && contextOpts?.sourceLabel) || 'Local workspace · Not shared';
      sourceBadge.textContent = label;
      explanation.textContent = copy.explanation;
      sampleContext.textContent = copy.sampleContext;
      dialog.setAttribute('data-team-sharing-context', ctxKey);
      const theme = surface?.getAttribute('data-theme') || doc.documentElement?.getAttribute('data-theme');
      dialog.setAttribute('data-theme', theme === 'light' ? 'light' : 'dark');
      resetOnlineAction();
      opener = trigger;
      handedOff = false;
      details.open = false;
      dialog.showModal();
      if (!docEscAttached && typeof doc.addEventListener === 'function') {
        doc.addEventListener('keydown', onDocKeydown);
        docEscAttached = true;
      }
      title.focus({ preventScroll: true });
      if (online) {
        if (isBrowserOffline()) {
          offlineNote.hidden = false;
        } else {
          policyCheck = new AbortController();
          void checkOnlineAvailability(policyCheck.signal);
        }
      } else if (isBrowserOffline()) {
        offlineNote.hidden = false;
      }
    },
    close() {
      if (dialog.open) dialog.close();
    },
    destroy() {
      detachDocEscape();
      resetOnlineAction();
      dialog.remove();
    },
  };
}

const PROTECTED_HASH_PREFIXES = ['#inv=', '#reason=', '#dm='];
const PROTECTED_QUERY_KEYS = ['repo', 'rev', 'compare', 'pinned_head'];

function stripProtectedLocation(win, { stripQuerySelection = false } = {}) {
  if (!win?.location || !win?.history || typeof win.history.replaceState !== 'function') return;
  const pathname = String(win.location.pathname || '/');
  const rawSearch = String(win.location.search || '');
  const rawHash = String(win.location.hash || '');

  let nextSearch = rawSearch;
  if (stripQuerySelection && rawSearch) {
    try {
      const params = new URLSearchParams(rawSearch);
      let changed = false;
      for (const k of PROTECTED_QUERY_KEYS) {
        if (params.has(k)) {
          params.delete(k);
          changed = true;
        }
      }
      if (changed) {
        const qs = params.toString();
        nextSearch = qs ? `?${qs}` : '';
      }
    } catch (_) {
      nextSearch = '';
    }
  }

  let nextHash = rawHash;
  if (PROTECTED_HASH_PREFIXES.some((prefix) => rawHash.startsWith(prefix))) {
    nextHash = '';
  }

  if (nextSearch !== rawSearch || nextHash !== rawHash) {
    try {
      win.history.replaceState(null, '', `${pathname}${nextSearch}${nextHash}`);
    } catch (_) {}
  }
}

function captureRestoreHint(handle, win) {
  if (!handle) return null;
  const snap = typeof handle.getStateSnapshot === 'function' ? handle.getStateSnapshot() : null;
  let repoId = String(snap?.selectedRepoId || handle.workspace?.store?.repoKey || '').trim();
  if (!repoId && win?.location?.search) {
    try {
      repoId = String(new URLSearchParams(win.location.search).get('repo') || '').trim();
    } catch (_) {}
  }
  const rev = snap?.codebaseRev && snap.codebaseRev !== 'HEAD' ? String(snap.codebaseRev) : '';
  return {
    repoId,
    rev,
    perspective: String(snap?.perspective || ''),
    theme: String(snap?.theme || ''),
    mode: String(snap?.mode || ''),
    hadProtectedData: Boolean(
      snap?.hasProtectedData
      || (repoId && snap?.surface !== 'signed_out_preview')
      || (win?.location?.hash && PROTECTED_HASH_PREFIXES.some((p) => String(win.location.hash).startsWith(p))),
    ),
  };
}

function isAuthError(err) {
  if (!err || typeof err !== 'object') return false;
  if (err.status === 401 || err.status === 403) return true;
  const code = String(err.code || '').toLowerCase();
  return code === 'unauthorized' || code === 'session_expired' || code === 'forbidden' || code === 'revoked';
}

async function revalidateBeforeRestore(adapter, hint, signal) {
  if (!adapter || typeof adapter !== 'object') {
    return {
      sessionValid: !hint?.hadProtectedData,
      repoAuthorized: false,
      authorizedRepoIds: [],
      reason: hint?.hadProtectedData ? 'adapter_unavailable' : 'ok',
    };
  }

  let checkedAnything = false;

  if (typeof adapter.revalidateSession === 'function') {
    checkedAnything = true;
    try {
      const res = await adapter.revalidateSession({ repoId: hint?.repoId || '', signal });
      if (signal?.aborted) return { aborted: true };
      if (!res || res.ok === false || res.valid === false || res.authenticated === false || res.revoked === true) {
        return {
          sessionValid: false,
          repoAuthorized: false,
          authorizedRepoIds: [],
          reason: String(res?.reason || res?.code || 'session_revoked'),
        };
      }
    } catch (err) {
      if (signal?.aborted || err?.name === 'AbortError') return { aborted: true };
      return {
        sessionValid: false,
        repoAuthorized: false,
        authorizedRepoIds: [],
        reason: isAuthError(err) ? 'session_revoked' : 'revalidation_unavailable',
      };
    }
  } else if (typeof adapter.fetchHealth === 'function') {
    checkedAnything = true;
    try {
      const health = await adapter.fetchHealth({ signal });
      if (signal?.aborted) return { aborted: true };
      if (health && (
        health.authenticated === false
        || health.session_valid === false
        || health.revoked === true
        || health.status === 'unauthorized'
      )) {
        return {
          sessionValid: false,
          repoAuthorized: false,
          authorizedRepoIds: [],
          reason: String(health.reason || 'session_revoked'),
        };
      }
    } catch (err) {
      if (signal?.aborted || err?.name === 'AbortError') return { aborted: true };
      if (isAuthError(err) || hint?.hadProtectedData) {
        return {
          sessionValid: false,
          repoAuthorized: false,
          authorizedRepoIds: [],
          reason: isAuthError(err) ? 'session_revoked' : 'revalidation_unavailable',
        };
      }
    }
  }

  if (typeof adapter.fetchRepositories === 'function') {
    checkedAnything = true;
    try {
      const repoPayload = await adapter.fetchRepositories({ signal });
      if (signal?.aborted) return { aborted: true };
      const list = Array.isArray(repoPayload?.repositories)
        ? repoPayload.repositories
        : (Array.isArray(repoPayload) ? repoPayload : []);
      const authorizedRepoIds = list
        .map((r) => String(r?.id || r?.repo_key || r?.repo_id || '').trim())
        .filter(Boolean);
      const prevRepo = String(hint?.repoId || '').trim();
      const repoAuthorized = !prevRepo || authorizedRepoIds.includes(prevRepo);
      return {
        sessionValid: true,
        repoAuthorized,
        authorizedRepoIds,
        reason: repoAuthorized ? 'ok' : 'repo_unauthorized',
      };
    } catch (err) {
      if (signal?.aborted || err?.name === 'AbortError') return { aborted: true };
      return {
        sessionValid: false,
        repoAuthorized: false,
        authorizedRepoIds: [],
        reason: isAuthError(err) ? 'session_revoked' : 'revalidation_unavailable',
      };
    }
  }

  if (!checkedAnything && hint?.hadProtectedData) {
    return {
      sessionValid: false,
      repoAuthorized: false,
      authorizedRepoIds: [],
      reason: 'revalidation_unavailable',
    };
  }

  return {
    sessionValid: true,
    repoAuthorized: false,
    authorizedRepoIds: [],
    reason: 'ok',
  };
}

export function createDesktopSuperstructureLifecycle({
  doc = typeof document !== 'undefined' ? document : null,
  win = typeof window !== 'undefined' ? window : null,
  createAdapter = () => createLocalHttpAdapter(),
  mount = mountSuperstructure,
  initialOptions = {},
} = {}) {
  let activeHandle = null;
  let activeSharing = null;
  let lifecycleInstalled = false;
  let suspendedForBfcache = false;
  let permanentlyUnloaded = false;
  let restoreGeneration = 0;
  let revalidationAbort = null;
  let restorableHint = null;
  let pendingRestorePromise = null;
  let revalidationStatus = 'initial';

  const baseOptions = {
    syncUrlHash: true,
    syncDocumentTheme: true,
    ...initialOptions,
  };

  function teardownActive() {
    if (revalidationAbort) {
      try { revalidationAbort.abort('teardown'); } catch (_) {}
      revalidationAbort = null;
    }
    if (activeSharing) {
      const sharing = activeSharing;
      activeSharing = null;
      try { sharing.destroy(); } catch (_) {}
    }
    if (activeHandle) {
      const handle = activeHandle;
      activeHandle = null;
      try { handle.unmount(); } catch (_) {}
    }
    if (win && Object.prototype.hasOwnProperty.call(win, '__DM_DIAGNOSTICS__')) {
      win.__DM_DIAGNOSTICS__ = undefined;
    }
  }

  function mountFresh(adapter, extraOpts = {}) {
    if (!doc) return null;
    const rootEl = doc.getElementById('dm-app');
    if (!rootEl) return null;
    if (activeHandle || activeSharing) teardownActive();
    const sharingOptions = {};
    if (doc.body && extraOpts.autoBoot !== false) {
      activeSharing = createLocalTeamSharing(doc, adapter);
      const adapterActions = typeof adapter?.getHostMenuActions === 'function'
        ? adapter.getHostMenuActions()
        : [];
      const existingActions = Array.isArray(baseOptions.hostMenuActions) ? baseOptions.hostMenuActions : [];
      sharingOptions.onLocalTeamSharing = activeSharing.open;
      sharingOptions.hostMenuActions = [
        ...adapterActions,
        ...existingActions,
        {
          id: 'local-team-sharing',
          label: 'Share with team',
          detail: 'Local only · explain team sharing offline',
          onSelect: () => activeSharing?.open(
            doc.getElementById('btn-host-menu') || doc.getElementById('dm-app-menu-btn'),
            { context: 'workspace', sourceLabel: 'Local checkout · Not shared' },
          ),
        },
      ];
    }
    activeHandle = mount({
      rootEl,
      adapter,
      initialOptions: {
        ...baseOptions,
        ...sharingOptions,
        ...extraOpts,
      },
    });
    if (win && activeHandle) {
      win.__DM_DIAGNOSTICS__ = activeHandle.diagnostics;
    }
    return activeHandle;
  }

  function detachLifecycleListeners() {
    if (!lifecycleInstalled || !win || typeof win.removeEventListener !== 'function') return;
    win.removeEventListener('pagehide', onPageHide);
    win.removeEventListener('pageshow', onPageShow);
    win.removeEventListener('unload', onUnload);
    lifecycleInstalled = false;
  }

  function permanentCleanup() {
    restoreGeneration += 1;
    permanentlyUnloaded = true;
    suspendedForBfcache = false;
    restorableHint = null;
    revalidationStatus = 'unloaded';
    teardownActive();
    detachLifecycleListeners();
  }

  function onPageHide(event) {
    if (permanentlyUnloaded) return;
    restoreGeneration += 1;
    if (event && event.persisted === true) {
      if (activeHandle) {
        restorableHint = captureRestoreHint(activeHandle, win);
      }
      teardownActive();
      suspendedForBfcache = true;
      revalidationStatus = 'suspended';
      return;
    }
    permanentCleanup();
  }

  function onUnload() {
    permanentCleanup();
  }

  async function restoreFromBfcache() {
    if (permanentlyUnloaded || !doc) return null;
    const gen = ++restoreGeneration;
    if (revalidationAbort) {
      try { revalidationAbort.abort('superseded'); } catch (_) {}
    }
    const abortCtrl = new AbortController();
    revalidationAbort = abortCtrl;
    if (activeHandle) teardownActive();

    const hint = restorableHint;
    const adapter = createAdapter();
    const check = await revalidateBeforeRestore(adapter, hint, abortCtrl.signal);

    if (gen !== restoreGeneration || permanentlyUnloaded || abortCtrl.signal.aborted || check?.aborted) {
      return null;
    }
    if (revalidationAbort === abortCtrl) revalidationAbort = null;
    suspendedForBfcache = false;

    if (!check.sessionValid) {
      revalidationStatus = check.reason || 'session_revoked';
      restorableHint = null;
      stripProtectedLocation(win, { stripQuerySelection: true });
      const neutralHandle = mountFresh(adapter, {
        autoBoot: false,
        workspace: false,
        repo: '',
        selectedRepoId: '',
        rev: '',
        compare: '',
      });
      if (neutralHandle && typeof neutralHandle.clearProtectedState === 'function') {
        await neutralHandle.clearProtectedState({ reason: revalidationStatus });
      }
      if (gen !== restoreGeneration || permanentlyUnloaded) {
        teardownActive();
        return null;
      }
      return activeHandle;
    }

    const restoreOpts = {};
    if (hint?.theme) restoreOpts.theme = hint.theme;

    if (hint && check.repoAuthorized && hint.repoId) {
      revalidationStatus = 'restored';
      restoreOpts.repo = hint.repoId;
      restoreOpts.selectedRepoId = hint.repoId;
      if (hint.rev) restoreOpts.rev = hint.rev;
      if (hint.perspective) restoreOpts.perspective = hint.perspective;
      if (hint.mode) restoreOpts.mode = hint.mode;
    } else {
      revalidationStatus = hint?.repoId ? 'repo_selection_cleared' : 'restored';
      stripProtectedLocation(win, { stripQuerySelection: true });
      const fallbackRepo = Array.isArray(check.authorizedRepoIds) && check.authorizedRepoIds.length > 0
        ? check.authorizedRepoIds[0]
        : '';
      restoreOpts.repo = fallbackRepo;
      restoreOpts.selectedRepoId = fallbackRepo;
      restoreOpts.rev = '';
      restoreOpts.compare = '';
    }

    restorableHint = null;
    return mountFresh(adapter, restoreOpts);
  }

  function onPageShow(event) {
    if (permanentlyUnloaded) return;
    if (!event || event.persisted !== true) return;
    if (!suspendedForBfcache && activeHandle) return;
    const p = restoreFromBfcache().finally(() => {
      if (pendingRestorePromise === p) pendingRestorePromise = null;
    });
    pendingRestorePromise = p;
  }

  function installLifecycleListeners() {
    if (lifecycleInstalled || !win || typeof win.addEventListener !== 'function') return;
    win.addEventListener('pagehide', onPageHide);
    win.addEventListener('pageshow', onPageShow);
    win.addEventListener('unload', onUnload);
    lifecycleInstalled = true;
  }

  function boot() {
    if (permanentlyUnloaded || activeHandle || !doc) return activeHandle;
    const rootEl = doc.getElementById('dm-app');
    if (!rootEl) return null;
    installLifecycleListeners();
    revalidationStatus = 'booted';
    return mountFresh(createAdapter());
  }

  return {
    boot,
    getActiveHandle: () => activeHandle,
    getState: () => ({
      mounted: Boolean(activeHandle),
      suspendedForBfcache,
      permanentlyUnloaded,
      lifecycleInstalled,
      revalidationStatus,
    }),
    whenIdle: async () => {
      if (pendingRestorePromise) await pendingRestorePromise;
    },
    dispose: permanentCleanup,
  };
}

let defaultLifecycle = null;

export function bootDesktopSuperstructure() {
  if (typeof document === 'undefined') return null;
  if (!defaultLifecycle) {
    defaultLifecycle = createDesktopSuperstructureLifecycle();
  }
  return defaultLifecycle.boot();
}

if (typeof document !== 'undefined') {
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', bootDesktopSuperstructure, { once: true });
  } else {
    bootDesktopSuperstructure();
  }
}
