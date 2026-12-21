import { mountSuperstructure } from './superstructure_controller.js';
import { createLocalHttpAdapter } from './local_http_adapter.js';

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
    if (activeHandle) teardownActive();
    activeHandle = mount({
      rootEl,
      adapter,
      initialOptions: {
        ...baseOptions,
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
