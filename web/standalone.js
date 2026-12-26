import { mountDarkmatter } from '/darkmatter-ui.js';
import { createAmnionAdapter } from '/amnion-ui.js';

function subscribeSnapshot(repoId, { connected, changed, cursorReset, interrupted }) {
  const query = repoId ? '?repo=' + encodeURIComponent(repoId) : '';
  const streamUrl = '/api/v1/events' + query;
  let stream = null;
  let closed = false;

  const openStream = () => {
    if (closed || stream) return;
    const next = new EventSource(streamUrl);
    const receive = (notify) => (event) => {
      if (closed || next !== stream) return;
      let notice;
      try {
        notice = JSON.parse(event.data);
      } catch (_) {
        interrupted();
        return;
      }
      if (typeof notice?.watermark !== 'string' || notice.watermark.length > 512) {
        interrupted();
        return;
      }
      notify(notice.watermark, notice.cursor_status);
    };
    next.addEventListener('connected', receive(connected));
    next.addEventListener('cursor_reset', receive(cursorReset || connected));
    next.addEventListener('snapshot_changed', receive(changed));
    next.addEventListener('error', () => {
      if (!closed && next === stream) interrupted();
    });
    stream = next;
  };

  const closeStream = () => {
    if (!stream) return;
    try { stream.close(); } catch (_) {}
    stream = null;
  };

  const onVisibilityChange = () => {
    if (closed) return;
    if (typeof document !== 'undefined' && document.hidden === true) {
      closeStream();
    } else {
      openStream();
    }
  };

  if (typeof document === 'undefined' || document.hidden !== true) {
    openStream();
  }
  if (typeof document !== 'undefined' && typeof document.addEventListener === 'function') {
    document.addEventListener('visibilitychange', onVisibilityChange);
  }

  return () => {
    closed = true;
    closeStream();
    if (typeof document !== 'undefined' && typeof document.removeEventListener === 'function') {
      document.removeEventListener('visibilitychange', onVisibilityChange);
    }
  };
}

const root = document.getElementById('darkmatter-app');
if (root) {
  let cockpit = null;

  async function fetchHorizonJSON({ signal } = {}) {
    const resp = await fetch('/api/v1/horizon', {
      method: 'GET',
      headers: { Accept: 'application/json' },
      cache: 'no-store',
      signal,
    });
    if (!resp.ok) return null;
    return resp.json();
  }

  async function boot() {
    const params = new URLSearchParams(window.location.search || '');
    const paramRepo = params.get('repo') || '';
    const rawParamLens = params.get('lens') || '';
    const paramZoomRaw = params.get('zoom');
    const paramTheme = params.get('theme') || '';
    const paramDensity = params.get('density') || '';
    const paramInspect = params.get('inspect') || '';
    const paramRev = params.get('rev') || '';
    const paramCompare = params.get('compare') || '';
    const paramIsolate = params.get('isolate') || '';
    const paramInspectComponent = params.get('component') || '';
    const paramInspectCollision = params.get('collision') === '1' || paramInspect === 'collision';
    const paramAssembly = params.get('assembly') === '1';
    const paramAssemblyRepos = params.get('repos') || '';
    const paramView = params.get('view') || '';
    const paramPerspective = params.get('perspective') || '';
    const paramHorizonView = params.get('horizon_view') || '';
    const paramAtlasScope = params.get('atlas_scope') || '';
    const paramAtlasScopeId = params.get('atlas_scope_id') || '';
    const paramWorktree = params.get('worktree') || '';
    const paramBaseline = params.get('baseline') || '';
    const paramEvolutionView = params.get('evolution_view') || '';

    let horizon = null;
    let repos = [];
    let discovery = null;
    try {
      horizon = await fetchHorizonJSON();
      if (horizon && Array.isArray(horizon.repositories)) {
        repos = horizon.repositories;
      }
      if (horizon && horizon.discovery && typeof horizon.discovery === 'object') {
        discovery = horizon.discovery;
      }
    } catch (_) {

    }

    if (repos.length === 0 || !discovery) {
      try {
        const resp = await fetch('/api/v1/repositories', {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
        });
        if (resp.ok) {
          const body = await resp.json();
          if (repos.length === 0 && Array.isArray(body && body.repositories)) {
            repos = body.repositories;
          }
          if (!discovery && body && body.discovery && typeof body.discovery === 'object') {
            discovery = body.discovery;
          }
        }
      } catch (_) {

      }
    }

    const matchedRepo = paramRepo && repos.find((r) => r.id === paramRepo);
    const initialRepo = matchedRepo ? matchedRepo.id : (paramRepo || (repos.length > 0 ? repos[0].id : ''));
    const multiRepoDefaultHorizon = !paramRepo && !rawParamLens && !paramAssembly && repos.length > 1;
    const paramLens = rawParamLens || (multiRepoDefaultHorizon ? 'evolution' : 'manifold');
    let initialZoom = (multiRepoDefaultHorizon || (paramLens !== 'manifold' && repos.length > 1 && !paramRepo)) ? 0 : 1;
    if (paramZoomRaw !== null && paramZoomRaw !== '') {
      const parsed = Number(paramZoomRaw);
      if (!Number.isNaN(parsed) && parsed >= 0 && parsed <= 2) {
        initialZoom = parsed;
      }
    }



    let amnionAdapter = null;
    let headerSlot = null;
    let notificationsEnabled = typeof EventSource !== 'undefined';
    let cloudConnect = null;
    try {
      const hResp = await fetch('/api/v1/health', {
        method: 'GET',
        headers: { Accept: 'application/json' },
        cache: 'no-store',
      });
      if (hResp.ok) {
        const health = await hResp.json();
        const isFixture = health?.mode === 'fixture' || health?.is_fixture === true;
        if (isFixture) {
          notificationsEnabled = false;
          headerSlot = document.createElement('span');
          headerSlot.className = 'dm-badge dm-badge--amber';
          headerSlot.setAttribute('role', 'status');
          headerSlot.setAttribute('data-fixture-mode', 'true');
          headerSlot.textContent = 'OFFLINE FIXTURE';
        }
        if (health?.amnion_enabled === true && !isFixture) {

          amnionAdapter = createAmnionAdapter();
        }
        if (!isFixture && (health?.amnion_startup_unavailable === true || (health?.interaction_degraded === true && !headerSlot))) {
          headerSlot = document.createElement('span');
          headerSlot.className = 'dm-badge dm-badge--amber';
          headerSlot.setAttribute('role', 'status');
          if (health?.amnion_startup_unavailable === true) {
            headerSlot.setAttribute('data-amnion-startup-unavailable', 'true');
          } else {
            headerSlot.setAttribute('data-interaction-degraded', 'true');
          }
          headerSlot.textContent = 'Local interaction unavailable';
        }
        if (health && health.cloud_connect_enabled === true) {
          cloudConnect = {
            async getStatus(repoId, { signal } = {}) {
              const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
              const r = await fetch('/api/v1/cloud/status' + qs, {
                method: 'GET',
                headers: { Accept: 'application/json' },
                cache: 'no-store',
                signal,
              });
              if (!r.ok) throw new Error('HTTP ' + r.status);
              return r.json();
            },
            async startLogin(repoId, { signal } = {}) {
              const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
              const r = await fetch('/api/v1/cloud/login' + qs, {
                method: 'POST',
                headers: { Accept: 'application/json' },
                cache: 'no-store',
                signal,
              });
              if (!r.ok) throw new Error('HTTP ' + r.status);
              return r.json();
            },
            async fetchCloudSnapshot(repoId, { signal } = {}) {
              const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
              const r = await fetch('/api/v1/cloud/snapshot' + qs, {
                method: 'GET',
                headers: { Accept: 'application/json' },
                cache: 'no-store',
                signal,
              });
              if (!r.ok) throw new Error('HTTP ' + r.status);
              return r.json();
            },
            async openBillingPortal(repoId, { signal } = {}) {
              const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
              const r = await fetch('/api/v1/cloud/billing' + qs, {
                method: 'POST',
                headers: { Accept: 'application/json' },
                cache: 'no-store',
                signal,
              });
              if (!r.ok) throw new Error('HTTP ' + r.status);
              return r.json();
            },
            async addMember(repoId, payload, { signal } = {}) {
              const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
              const r = await fetch('/api/v1/cloud/members' + qs, {
                method: 'POST',
                headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
                body: JSON.stringify(payload || {}),
                cache: 'no-store',
                signal,
              });
              if (!r.ok) throw new Error('HTTP ' + r.status);
              return r.json();
            },
          };
        }
      }
    } catch (_) {

      amnionAdapter = null;
    }

    const paramAmnionOpen = params.get('amnion') === '1';

    const onChooseProjectFolder = typeof window.webkit?.messageHandlers?.chooseProjectFolder?.postMessage === 'function'
      ? () => window.webkit.messageHandlers.chooseProjectFolder.postMessage(null)
      : undefined;

    cockpit = mountDarkmatter(root, {
      mode: 'local',
      title: 'Darkmatter',
      headerSlot,
      theme: paramTheme === 'light' || paramTheme === 'dark' ? paramTheme : 'auto',
      density: paramDensity === 'compact' || paramDensity === 'comfortable' ? paramDensity : undefined,
      amnion: amnionAdapter || undefined,
      cloudConnect: cloudConnect || undefined,
      initialAmnionOpen: paramAmnionOpen,
      horizon,
      discovery,
      onChooseProjectFolder,
      repositories: repos,
      selectedRepoId: initialRepo,
      initialLens: paramLens,
      initialZoomLevel: initialZoom,
      initialRev: paramRev,
      initialCompareRev: paramCompare,
      initialIsolate: paramIsolate,
      initialInspectComponent: paramInspectComponent,
      initialInspectCollision: paramInspectCollision,
      initialAssemblyMode: paramAssembly,
      initialAssemblyRepos: paramAssemblyRepos,
      initialManifoldView: paramView,
      initialPerspective: paramPerspective,
      initialHorizonView: paramHorizonView,
      initialAtlasScope: paramAtlasScope,
      initialAtlasScopeId: paramAtlasScopeId,
      initialWorktree: paramWorktree,
      initialBaseline: paramBaseline,
      initialEvolutionView: paramEvolutionView,
      pollIntervalMs: 5000,
      subscribeSnapshot: notificationsEnabled ? subscribeSnapshot : undefined,
      fetchHorizon: fetchHorizonJSON,
      async fetchInbox({ signal } = {}) {
        const resp = await fetch('/api/v1/inbox', {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) return null;
        return resp.json();
      },
      async fetchAssembly({ repos: filterRepos, signal } = {}) {
        const qs = filterRepos ? ('?repos=' + encodeURIComponent(filterRepos)) : '';
        const resp = await fetch('/api/manifold/assembly' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const details = resp.status === 400 ? await resp.json().catch(() => null) : null;
          const reason = (details?.error === 'assembly_repository_limit' || details?.error === 'invalid_repository_selection')
            && typeof details.message === 'string' ? details.message : 'HTTP ' + resp.status;
          const err = new Error(reason);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      onThemeChange(theme) {
        if (document.body) document.body.dataset.theme = theme;
      },
      onDensityChange(density) {
        if (document.body) document.body.dataset.density = density;
      },
      async fetchAtlas(repoId, { scope, scope_id, retain_intent, retain_evidence, signal } = {}) {
        const qp = new URLSearchParams();
        if (repoId && repoId !== 'default') qp.set('repo', repoId);
        if (scope) qp.set('scope', scope);
        if (scope_id) qp.set('scope_id', scope_id);
        if (Array.isArray(retain_intent) && retain_intent.length > 0) {
          qp.set('retain_intent', retain_intent.join(','));
        }
        if (Array.isArray(retain_evidence) && retain_evidence.length > 0) {
          qp.set('retain_evidence', retain_evidence.join(','));
        }
        const qs = qp.toString() ? ('?' + qp.toString()) : '';
        const resp = await fetch('/api/scene/v1/atlas' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      async fetchManifold(repoId, { rev, compare, isolate, cursor, limit, signal } = {}) {
        const qp = new URLSearchParams();
        if (repoId && repoId !== 'default') qp.set('repo', repoId);
        if (rev) qp.set('rev', rev);
        if (compare) qp.set('compare', compare);
        if (isolate) qp.set('isolate', isolate);
        if (cursor) qp.set('cursor', cursor);
        if (limit) qp.set('limit', String(limit));
        const qs = qp.toString() ? ('?' + qp.toString()) : '';
        const resp = await fetch('/api/manifold' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      async fetchExplorer(repoId, { worktree, baseline, state, path, includePatch, signal } = {}) {
        const qp = new URLSearchParams();
        if (repoId && repoId !== 'default') qp.set('repo', repoId);
        if (worktree) qp.set('worktree', worktree);
        if (baseline) qp.set('baseline', baseline);
        if (state && state !== 'all') qp.set('state', state);
        if (path) qp.set('path', path);
        if (includePatch) qp.set('include_patch', '1');
        const qs = qp.toString() ? ('?' + qp.toString()) : '';
        const resp = await fetch('/api/v1/explorer' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      async fetchEvolutionMap(repoId, { capsule, relationKind, focus, signal } = {}) {
        const qp = new URLSearchParams();
        if (repoId && repoId !== 'default') qp.set('repo', repoId);
        if (capsule) qp.set('capsule', capsule);
        if (relationKind) qp.set('relation_kind', relationKind);
        if (focus) qp.set('focus', focus);
        const qs = qp.toString() ? ('?' + qp.toString()) : '';
        const resp = await fetch('/api/v1/evolution-map' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      async fetchManifoldLineage(repoId, { component, rev, cursor, limit, signal } = {}) {
        const qp = new URLSearchParams();
        if (repoId && repoId !== 'default') qp.set('repo', repoId);
        if (component) qp.set('component', component);
        if (rev) qp.set('rev', rev);
        if (cursor) qp.set('cursor', cursor);
        if (limit) qp.set('limit', String(limit));
        const resp = await fetch('/api/manifold/lineage?' + qp.toString(), {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      async fetchRepositories({ signal } = {}) {
        const resp = await fetch('/api/v1/repositories', {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) return [];
        const body = await resp.json();
        return Array.isArray(body && body.repositories) ? body.repositories : [];
      },
      async fetchActivity(repoId, { since, until, cursor, limit, kind, agent, freeze_at, signal } = {}) {
        const qp = new URLSearchParams();
        if (repoId && repoId !== 'default') qp.set('repo', repoId);
        if (since) qp.set('since', since);
        if (until) qp.set('until', until);
        if (cursor) qp.set('cursor', cursor);
        if (limit) qp.set('limit', String(limit));
        if (kind) qp.set('kind', kind);
        if (agent) qp.set('agent', agent);
        if (freeze_at) qp.set('freeze_at', freeze_at);
        const qs = qp.toString() ? ('?' + qp.toString()) : '';
        const resp = await fetch('/api/v1/activity' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      async fetchEvolutionCapsules(repoId, { baselineRef, signal } = {}) {
        const qp = new URLSearchParams();
        if (repoId && repoId !== 'default') qp.set('repo', repoId);
        if (baselineRef) qp.set('baseline_ref', baselineRef);
        const qs = qp.toString() ? ('?' + qp.toString()) : '';
        const resp = await fetch('/api/v1/evolution-capsules' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      async fetchSnapshot(repoId, { signal } = {}) {
        const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
        const resp = await fetch('/api/v1/snapshot' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        const snapshot = await resp.json();
        const checkout = snapshot.source?.checkout_id;
        if (repoId && repoId !== 'default' && checkout && checkout !== repoId) {
          throw new Error('The observation belongs to a different checkout.');
        }
        return snapshot;
      },
      async fetchConstellation(repoId, { signal } = {}) {
        const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
        const resp = await fetch('/api/v1/constellation' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) return null;
        return resp.json();
      },
      async fetchIntentCoverage(repoId, { state: stateFilter, obligation, maxRows, signal } = {}) {
        const qp = new URLSearchParams();
        if (repoId && repoId !== 'default') qp.set('repo', repoId);
        if (stateFilter) qp.set('state', stateFilter);
        if (obligation) qp.set('obligation', obligation);
        if (maxRows) qp.set('max_rows', String(maxRows));
        const qs = qp.toString() ? ('?' + qp.toString()) : '';
        const resp = await fetch('/api/v1/intent-coverage' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      async fetchCockpit(repoId, { signal } = {}) {
        const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
        const resp = await fetch('/api/v1/cockpit' + qs, {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
      async fetchCrossHarnessSessions({ repoId, rev, optIn = false, limit = 100, offset = 0, signal } = {}) {
        const qp = new URLSearchParams();
        if (repoId && repoId !== 'default') qp.set('repo', repoId);
        if (rev) qp.set('rev', rev);
        qp.set('opt_in', optIn ? 'true' : 'false');
        qp.set('limit', String(limit));
        qp.set('offset', String(offset));
        const resp = await fetch('/api/v1/sessions/cross-harness?' + qp.toString(), {
          method: 'GET',
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) {
          const err = new Error('HTTP ' + resp.status);
          err.status = resp.status;
          throw err;
        }
        return resp.json();
      },
    });

    if (paramInspect === 'first') {
      const snap = await cockpit.refresh();
      if (snap && Array.isArray(snap.gravity_wells) && snap.gravity_wells.length > 0) {
        const w = snap.gravity_wells[0];
        cockpit.openInspector('gravity_well', w.title || w.id, w);
      } else if (snap && Array.isArray(snap.tasks) && snap.tasks.length > 0) {
        const t = snap.tasks[0];
        cockpit.openInspector('task', t.title || t.id, t);
      }
    }

    window.addEventListener('beforeunload', () => {
      if (cockpit) cockpit.unmount();
    });
  }

  boot();
}
