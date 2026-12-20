import { createAmnionAdapter, mountAmnionPanel as mountLocalAmnionPanel } from '../amnion-ui.js';

export const LOCAL_HTTP_ADAPTER_ID = 'local_desktop_http';

export function createLocalHttpAdapter({ baseUrl = '', fetchImpl = null } = {}) {
  const prefix = String(baseUrl || '').replace(/\/+$/, '');
  const doFetch = typeof fetchImpl === 'function' ? fetchImpl : (...args) => globalThis.fetch(...args);
  let sharedAmnionAdapter = null;
  function getAmnionAdapter() {
    if (!sharedAmnionAdapter) {
      sharedAmnionAdapter = createAmnionAdapter({ basePath: `${prefix}/api/amnion/v1` });
    }
    return sharedAmnionAdapter;
  }

  function buildUrl(path, params = null) {
    const qp = new URLSearchParams();
    if (params) {
      for (const [k, v] of Object.entries(params)) {
        if (v !== undefined && v !== null && v !== '') qp.set(k, String(v));
      }
    }
    const qs = qp.toString();
    return `${prefix}${path}${qs ? `?${qs}` : ''}`;
  }

  async function getJSON(path, params = null, signal = undefined) {
    const resp = await doFetch(buildUrl(path, params), { cache: 'no-store', signal });
    if (!resp.ok) {
      const err = new Error(`HTTP ${resp.status} on ${path}`);
      err.status = resp.status;
      throw err;
    }
    return resp.json();
  }

  async function postJSON(path, params = null, body = null, signal = undefined) {
    const init = {
      method: 'POST',
      cache: 'no-store',
      headers: { 'Content-Type': 'application/json' },
      signal,
    };
    if (body !== null && body !== undefined) {
      init.body = JSON.stringify(body);
    }
    const resp = await doFetch(buildUrl(path, params), init);
    let payload = null;
    try {
      payload = await resp.json();
    } catch (_) {
      payload = null;
    }
    if (!resp.ok) {
      const msg = payload?.error?.message || payload?.message || `HTTP ${resp.status} on ${path}`;
      const err = new Error(msg);
      err.status = resp.status;
      err.code = payload?.error?.code || payload?.code || '';
      err.payload = payload;
      throw err;
    }
    return payload;
  }

  function repoParam(repoId) {
    return repoId && repoId !== 'default' ? repoId : '';
  }

  return {
    id: LOCAL_HTTP_ADAPTER_ID,
    surface: 'local_desktop',
    sourceFree: false,
    localExecutionAvailable: true,

    getCapabilities() {
      return {
        surface: 'local_desktop',
        label: 'Local Desktop',
        shortLabel: 'Local',
        detail: 'Local loopback Darkmatter observatory; zero remote source upload without authorization.',
        sourceFree: false,
        localExecutionAvailable: true,
        amnionStatus: 'available',
        cloudStatus: 'local_only',
        classicViewHref: '/classic',
        canInitializeRepo: true,
      };
    },

    getHostMenuActions() {
      return [];
    },

    async fetchHealth({ signal } = {}) {
      return getJSON('/api/v1/health', null, signal);
    },

    async fetchRepositories({ signal } = {}) {
      return getJSON('/api/v1/repositories', null, signal);
    },

    async fetchCloudStatus({ repoId, signal } = {}) {
      return getJSON('/api/v1/cloud/status', { repo: repoParam(repoId) }, signal);
    },

    async startCloudLogin({ repoId, signal } = {}) {
      return postJSON('/api/v1/cloud/login', { repo: repoParam(repoId) }, {}, signal);
    },

    async fetchCloudAccount({ signal } = {}) {
      return getJSON('/api/v1/cloud/account', null, signal);
    },

    async signOutCloudAccount({ signal } = {}) {
      return postJSON('/api/v1/cloud/account/logout', null, {}, signal);
    },

    async syncCloudAccount({ signal } = {}) {
      return postJSON('/api/v1/cloud/account/sync', null, {}, signal);
    },

    async openCloudBillingPortal({ repoId, signal } = {}) {
      return postJSON('/api/v1/cloud/billing', { repo: repoParam(repoId) }, {}, signal);
    },

    async initCloudBackend({ repoId, repository, confirm = true, signal } = {}) {
      return postJSON('/api/v1/cloud/init-backend', { repo: repoParam(repoId) }, {
        repository: String(repository || '').trim(),
        confirm: Boolean(confirm),
      }, signal);
    },

    async fetchSharedAccessStatus({ repoId, repository = '', signal } = {}) {
      return getJSON('/api/v1/cloud/status', {
        repo: repoParam(repoId),
        repository: String(repository || '').trim(),
      }, signal);
    },

    async requestContributorAccess({ repoId, repository, requestedRole = 'contributor', signal } = {}) {
      return postJSON('/api/v1/cloud/access-request', { repo: repoParam(repoId) }, {
        repository: String(repository || '').trim(),
        requested_role: String(requestedRole || 'contributor').trim() || 'contributor',
      }, signal);
    },

    async openSeatManagement({ repoId, signal } = {}) {
      return postJSON('/api/v1/cloud/billing', { repo: repoParam(repoId) }, {}, signal);
    },

    async fetchCodebaseHistory({ repoId, pinnedHead, cursor, limit, signal } = {}) {
      return getJSON('/api/codebase/v1/history', {
        repo: repoParam(repoId),
        pinned_head: pinnedHead || '',
        cursor: cursor !== undefined ? cursor : '',
        limit: limit !== undefined ? limit : '',
      }, signal);
    },

    async fetchCodebaseMesh({ repoId, rev = 'HEAD', compare = '', pinnedHead = '', signal } = {}) {
      return getJSON('/api/codebase/v1/mesh', {
        repo: repoParam(repoId),
        rev,
        compare,
        pinned_head: pinnedHead,
      }, signal);
    },

    async fetchCodebaseOverlay({ repoId, rev = 'HEAD', pinnedHead = '', signal } = {}) {
      return getJSON('/api/codebase/v1/overlay', {
        repo: repoParam(repoId),
        rev,
        pinned_head: pinnedHead,
      }, signal);
    },

    async fetchCodebaseMetrics({ repoId, rev = 'HEAD', compare = '', pinnedHead = '', signal } = {}) {
      return getJSON('/api/codebase/v1/metrics', {
        repo: repoParam(repoId),
        rev,
        compare,
        pinned_head: pinnedHead,
      }, signal);
    },

    async fetchEcosystem({ signal } = {}) {
      return getJSON('/api/codebase/v1/ecosystem', null, signal);
    },


    async fetchEpochIndex({ repoId, pinnedHead = '', signal } = {}) {
      return getJSON('/api/codebase/v1/epochs', {
        repo: repoParam(repoId),
        pinned_head: pinnedHead,
      }, signal);
    },

    async fetchEpochDetail({ repoId, epochId, pinnedHead = '', signal } = {}) {
      return getJSON('/api/codebase/v1/epoch', {
        repo: repoParam(repoId),
        epoch_id: epochId,
        pinned_head: pinnedHead,
      }, signal);
    },

    async fetchFileSource({ repoId, path, rev = '', line = 1, signal } = {}) {
      return getJSON('/api/codebase/v1/source', {
        repo: repoParam(repoId),
        path,
        rev,
        line,
      }, signal);
    },

    async fetchCommitDiff({ repoId, sha, parentSha = '', path, offset, signal } = {}) {
      return getJSON('/api/codebase/v1/diff', {
        repo: repoParam(repoId),
        sha, parent: parentSha || undefined, path, offset,
      }, signal);
    },

    async fetchGitRefs({ repoId, signal } = {}) {
      return getJSON('/api/codebase/v1/git/refs', {
        repo: repoParam(repoId),
      }, signal);
    },

    async fetchRepoHead({ repoId, signal } = {}) {
      const refs = await getJSON('/api/codebase/v1/git/refs', {
        repo: repoParam(repoId),
      }, signal);
      if (!refs || refs.error) return refs;
      return {
        sha: refs.head_sha || '',
        short_sha: refs.head_short_sha || '',
        branch: refs.default_branch || '',
      };
    },

    async fetchGitCommits({ repoId, ref = '', page = 1, perPage = 25, signal } = {}) {
      return getJSON('/api/codebase/v1/git/commits', {
        repo: repoParam(repoId),
        ref: ref || undefined,
        page,
        per_page: perPage,
      }, signal);
    },

    async fetchGitCommit({ repoId, ref = '', signal } = {}) {
      return getJSON('/api/codebase/v1/git/commit', {
        repo: repoParam(repoId),
        ref,
      }, signal);
    },

    async fetchGitTree({ repoId, rev = '', path = '', signal } = {}) {
      return getJSON('/api/codebase/v1/git/tree', {
        repo: repoParam(repoId),
        rev: rev || undefined,
        path: path || undefined,
      }, signal);
    },

    async fetchTrackedContext({ repoId, rev = '', parentSha = '', signal } = {}) {
      return getJSON('/api/codebase/v1/tracked-context', {
        repo: repoParam(repoId),
        rev: rev || undefined,
        parent: parentSha || undefined,
      }, signal);
    },

    async fetchFileSymbols({ repoId, path, rev = '', signal } = {}) {
      return getJSON('/api/codebase/v1/symbols', {
        repo: repoParam(repoId),
        path,
        rev,
      }, signal);
    },

    async fetchComponentDetail({ repoId, compId, inventory, after, exactPath, rev = 'HEAD', pinnedHead = '', signal } = {}) {
      return getJSON('/api/codebase/v1/component-detail', {
        inventory: inventory ? 1 : undefined, after, exact_path:exactPath,
        repo: repoParam(repoId),
        component: compId,
        rev,
        pinned_head: pinnedHead,
      }, signal);
    },

    async fetchComponentHistory({ repoId, compId, limit, signal } = {}) {
      return getJSON('/api/codebase/v1/component-history', {
        repo: repoParam(repoId),
        component: compId,
        limit: limit || '',
      }, signal);
    },

    async fetchCodebaseTrajectory({ repoId, compId, limit, signal } = {}) {
      return getJSON('/api/codebase/v1/trajectory', {
        repo: repoParam(repoId),
        component: compId,
        limit: limit || '',
      }, signal);
    },

    async fetchGovernanceScene({ repoId, signal } = {}) {
      return getJSON('/api/scene/v1', { repo: repoParam(repoId) }, signal);
    },

    async fetchLiveActivity({ repoId, since = '', until = '', cursor = '', limit = '', kind = '', agent = '', freezeAt = '', signal } = {}) {
      return getJSON('/api/scene/v1/activity', {
        repo: repoParam(repoId),
        since,
        until,
        cursor,
        limit,
        kind,
        agent,
        freeze_at: freezeAt,
      }, signal);
    },

    async fetchWorkspaceExplorer({ repoId, worktree = '', baseline = '', state = '', path = '', includePatch = false, signal } = {}) {
      return getJSON('/api/scene/v1/explorer', {
        repo: repoParam(repoId),
        worktree,
        baseline,
        state: state && state !== 'all' ? state : '',
        path,
        include_patch: includePatch ? '1' : '',
      }, signal);
    },

    async fetchSupervisoryReentry({ repoId, baselineRef = '', signal } = {}) {
      return getJSON('/api/scene/v1/reentry-delta', {
        repo: repoParam(repoId),
        baseline_ref: baselineRef,
      }, signal);
    },

    async fetchGovernanceTrajectory({ repoId, subject, canonicalId, rev, treeSha, parentSha, objectId, watermark, signal } = {}) {
      return getJSON('/api/governance/v1/trajectory', {
        repo: repoParam(repoId),
        subject: subject || canonicalId || '',
        rev, tree_sha:treeSha, parent_sha:parentSha, object_id:objectId, watermark,
      }, signal);
    },

    async fetchInterventionPreview({ repoId, canonicalId, kind, id, signal } = {}) {
      return getJSON('/api/scene/v1/intervention-preview', {
        repo: repoParam(repoId),
        canonical_id: canonicalId,
        kind: kind || '',
        id: id || '',
      }, signal);
    },


    async fetchSDLCStatus({ repoId, signal } = {}) {
      return getJSON('/api/sdlc/v1/status', { repo: repoParam(repoId) }, signal);
    },

    async fetchSDLCObservation({ repoId, extension = '', signal } = {}) {
      return getJSON('/api/sdlc/v1/observation', {
        repo: repoParam(repoId),
        extension,
      }, signal);
    },

    async fetchSDLCComponentDetail({ repoId, compId, signal } = {}) {
      return getJSON('/api/sdlc/v1/component', {
        repo: repoParam(repoId),
        component: compId || '',
      }, signal);
    },

    async fetchInfraSummary({ repoId, signal } = {}) {
      return getJSON('/api/v1/infra/summary', { repo: repoParam(repoId) }, signal);
    },

    async fetchInfraCBOM({ repoId, signal } = {}) {
      return getJSON('/api/v1/infra/cbom', { repo: repoParam(repoId) }, signal);
    },

    async fetchSecretsStatus({ refresh = false, signal } = {}) {
      try {
        return await getJSON('/api/v1/secrets/status', { refresh: refresh ? 'true' : '' }, signal);
      } catch (err) {
        if (err && (err.status === 403 || err.status === 404)) {
          return {
            schema_version: 'darkmatter.vaultbridge.v1',
            enabled: false,
            read_only: true,
            in_memory_only: true,
            zero_disk_writes: true,
            unavailable_in_remote_view: err.status === 403,
            providers: [],
          };
        }
        throw err;
      }
    },

    async fetchSDLCConnectors({ repoId, signal } = {}) {
      return getJSON('/api/sdlc/v1/connectors', { repo: repoParam(repoId) }, signal);
    },

    async fetchDeliveryPolicy({ repoId, env = '', signal } = {}) {
      return getJSON('/api/delivery/v1/policy', {
        repo: repoParam(repoId),
        env,
      }, signal);
    },

    async fetchDeliveryAdapters({ signal } = {}) {
      return getJSON('/api/delivery/v1/adapters', null, signal);
    },

    async fetchDeliveryReceipts({ repoId, signal } = {}) {
      return getJSON('/api/delivery/v1/receipts', { repo: repoParam(repoId) }, signal);
    },

    async fetchDiscoveryIllumination({ repoId, signal } = {}) {
      return getJSON('/api/v1/discovery/illuminate', { repo: repoParam(repoId) }, signal);
    },


    async fetchPRWorkbench({ repoId, base = '', candidate = '', disposition = '', signal } = {}) {
      return getJSON('/api/v1/workbench/pr', {
        repo: repoParam(repoId),
        base,
        candidate,
        disposition,
      }, signal);
    },

    async fetchFleetConstellation({ group = '', repos = [], signal } = {}) {
      const reposCsv = Array.isArray(repos) ? repos.filter(Boolean).join(',') : String(repos || '');
      return getJSON('/api/v1/constellation/fleet', {
        group,
        repos: reposCsv,
      }, signal);
    },

    async fetchConvergenceMatrix({ group = '', repos = [], signal } = {}) {
      const reposCsv = Array.isArray(repos) ? repos.filter(Boolean).join(',') : String(repos || '');
      return getJSON('/api/v1/constellation/matrix', {
        group,
        repos: reposCsv,
      }, signal);
    },

    async fetchFleetBlastRadius({ repoId = '', contract = '', component = '', group = '', signal } = {}) {
      return getJSON('/api/v1/constellation/blast-radius', {
        repo: repoParam(repoId),
        contract,
        component,
        group,
      }, signal);
    },

    async validatePerspectivePermalink({ permalink = '', signal } = {}) {
      return getJSON('/api/v1/perspectives/validate', { permalink }, signal);
    },


    async fetchSecurityLens({ repoId = '', purl = '', cve = '', signal } = {}) {
      return getJSON('/api/v1/lenses/security', {
        repo: repoParam(repoId),
        purl,
        cve,
      }, signal);
    },

    async fetchInquisitionCockpit({ repoId = '', alert = '', signal } = {}) {
      return getJSON('/api/v1/lenses/inquisition', {
        repo: repoParam(repoId),
        alert,
      }, signal);
    },

    async fetchSteeringOverview({ repoId = '', env = '', framework = '', signal } = {}) {
      return getJSON('/api/v1/steering/overview', {
        repo: repoParam(repoId),
        env,
        framework,
      }, signal);
    },

    async fetchIdentityCockpit({ repoId = '', env = '', principal = '', ou = '', signal } = {}) {
      return getJSON('/api/v1/identity/cockpit', {
        repo: repoParam(repoId),
        env,
        principal,
        ou,
      }, signal);
    },


    async fetchWarRoomSessions({ repoId = '', signal } = {}) {
      return getJSON('/api/v1/warroom/sessions', {
        repo: repoParam(repoId),
      }, signal);
    },

    async fetchWarRoomSession({ sessionId = '', repoId = '', sinceSeq = 0, exportKind = '', signal } = {}) {
      return getJSON(`/api/v1/warroom/sessions/${encodeURIComponent(String(sessionId || ''))}`, {
        repo: repoParam(repoId),
        since_seq: sinceSeq > 0 ? String(sinceSeq) : '',
        export: exportKind,
      }, signal);
    },

    async createWarRoomSession({ repoId = '', title = '', mode = 'incident', severity = 'P1', actorId = '', signal } = {}) {
      let token = '';
      try {
        const st = await getAmnionAdapter().getStatus();
        token = String(st?.session_token || st?.token || '');
      } catch (_) {}
      const headers = { 'Content-Type': 'application/json' };
      if (token) headers['X-Amnion-Token'] = token;
      const resp = await doFetch(buildUrl('/api/v1/warroom/sessions'), {
        method: 'POST',
        cache: 'no-store',
        headers,
        body: JSON.stringify({
          repo_id: repoParam(repoId),
          title,
          mode,
          severity,
          actor_id: actorId,
        }),
        signal,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok) {
        return {
          ok: false,
          status: resp.status,
          error: data?.error || `War-Room create failed (HTTP ${resp.status})`,
          message: data?.message || 'War-Room mutations require an authenticated local desktop session.',
        };
      }
      return { ok: true, session: data };
    },

    async postWarRoomEvent({ sessionId = '', signal, ...payload } = {}) {
      let token = '';
      try {
        const st = await getAmnionAdapter().getStatus();
        token = String(st?.session_token || st?.token || '');
      } catch (_) {}
      const headers = { 'Content-Type': 'application/json' };
      if (token) headers['X-Amnion-Token'] = token;
      const resp = await doFetch(buildUrl(`/api/v1/warroom/sessions/${encodeURIComponent(String(sessionId || ''))}/events`), {
        method: 'POST',
        cache: 'no-store',
        headers,
        body: JSON.stringify(payload),
        signal,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok) {
        return {
          ok: false,
          status: resp.status,
          error: data?.error || `War-Room event failed (HTTP ${resp.status})`,
          message: data?.message || 'War-Room event requires an authenticated local desktop session.',
        };
      }
      return { ok: true, ...data };
    },

    async fetchScorecardsOverview({ repoId = '', group = '', env = '', signal } = {}) {
      return getJSON('/api/v1/scorecards/overview', {
        repo: repoParam(repoId),
        group,
        env,
      }, signal);
    },

    async fetchScorecardsBriefing({ repoId = '', group = '', audience = 'boardroom', title = '', format = 'json', signal } = {}) {
      return getJSON('/api/v1/scorecards/briefing', {
        repo: repoParam(repoId),
        group,
        audience,
        title,
        format,
      }, signal);
    },

    async fetchMarketplaceCatalog({ repoId = '', category = '', posture = '', badge = '', q = '', signal } = {}) {
      return getJSON('/api/v1/marketplace/catalog', {
        repo: repoParam(repoId),
        category,
        posture,
        badge,
        q,
      }, signal);
    },

    async fetchMarketplaceWizard({ extensionId = '', org = '', repoId = '', env = '', trackerProject = '', mirrorStatus = false, signal } = {}) {
      return getJSON(`/api/v1/marketplace/wizard/${encodeURIComponent(String(extensionId || ''))}`, {
        org,
        repo: repoParam(repoId),
        env,
        tracker_project: trackerProject,
        mirror_status: mirrorStatus ? 'true' : '',
      }, signal);
    },


    async fetchSandboxOverview({ repoId = '', signal } = {}) {
      return getJSON('/api/v1/sandbox/overview', {
        repo: repoParam(repoId),
      }, signal);
    },

    async runSandboxSimulation({ repoId = '', scenarioId = '', title = '', mutations = [], includeScorecard = true, signal } = {}) {
      let token = '';
      try {
        const st = await getAmnionAdapter().getStatus();
        token = String(st?.session_token || st?.token || '');
      } catch (_) {}
      const headers = { 'Content-Type': 'application/json' };
      if (token) headers['X-Amnion-Token'] = token;
      const resp = await doFetch(buildUrl('/api/v1/sandbox/simulate'), {
        method: 'POST',
        cache: 'no-store',
        headers,
        body: JSON.stringify({
          repo_id: repoParam(repoId),
          scenario_id: scenarioId,
          title,
          mutations,
          include_scorecard: Boolean(includeScorecard),
        }),
        signal,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok) {
        return {
          ok: false,
          status: resp.status,
          error: data?.error || `Sandbox simulation unavailable (HTTP ${resp.status})`,
          message: data?.message || 'Counterfactual simulation POST requires an authenticated loopback session.',
        };
      }
      return { ok: true, report: data };
    },

    async fetchDiligenceRoom({ repoId = '', format = 'json', signal } = {}) {
      return getJSON('/api/v1/diligence/room', {
        repo: repoParam(repoId),
        format,
      }, signal);
    },

    async fetchDiligenceAirGap({ verifyDigest = '', signal } = {}) {
      return getJSON('/api/v1/diligence/airgap', {
        verify_digest: verifyDigest,
      }, signal);
    },

    async fetchDiligencePartnerView({ repoId = '', partnerId = '', slices = [], viewerOrg = '', signal } = {}) {
      const sliceCsv = Array.isArray(slices) ? slices.filter(Boolean).join(',') : String(slices || '');
      return getJSON('/api/v1/diligence/partner', {
        repo: repoParam(repoId),
        partner_id: partnerId,
        slices: sliceCsv,
        viewer_org: viewerOrg,
      }, signal);
    },

    async fetchFormalStrata({ repoId = '', prover = '', verdict = '', signal } = {}) {
      return getJSON('/api/v1/formal/strata', {
        repo: repoParam(repoId),
        prover,
        verdict,
      }, signal);
    },

    async fetchFormalPQGraph({ repoId = '', fips = '', weakOnly = false, signal } = {}) {
      return getJSON('/api/v1/formal/pq-graph', {
        repo: repoParam(repoId),
        fips,
        weak_only: weakOnly ? '1' : '',
      }, signal);
    },

    async fetchFormalOutcomes({ repoId = '', horizon = '', initiative = '', signal } = {}) {
      return getJSON('/api/v1/formal/outcomes', {
        repo: repoParam(repoId),
        horizon,
        initiative,
      }, signal);
    },


    async fetchControlPlaneManifest({ repoId = '', role = '', aal = '', env = '', signal } = {}) {
      return getJSON('/api/v1/control-plane/manifest', {
        repo: repoParam(repoId),
        role,
        aal,
        env,
      }, signal);
    },

    async fetchControlPlaneDomain({ repoId = '', domainId = '', role = '', aal = '', env = '', signal } = {}) {
      return getJSON(`/api/v1/control-plane/domain/${encodeURIComponent(String(domainId || ''))}`, {
        repo: repoParam(repoId),
        role,
        aal,
        env,
      }, signal);
    },

    async fetchControlPlaneAgentConfig({ repoId = '', role = '', aal = '', env = '', signal } = {}) {
      return getJSON('/api/v1/control-plane/agent-config', {
        repo: repoParam(repoId),
        role,
        aal,
        env,
      }, signal);
    },

    async postControlPlaneDomainAction({ repoId = '', domainId = '', action = '', reason = '', parameters = {}, role = '', aal = '', env = '', signal } = {}) {
      let token = '';
      try {
        const st = await getAmnionAdapter().getStatus();
        token = String(st?.session_token || st?.token || '');
      } catch (_) {}
      const headers = { 'Content-Type': 'application/json' };
      if (token) headers['X-Amnion-Token'] = token;
      if (role) headers['X-Darkmatter-Role'] = String(role);
      if (aal) headers['X-Darkmatter-AAL'] = String(aal);
      const resp = await doFetch(buildUrl(`/api/v1/control-plane/domain/${encodeURIComponent(String(domainId || ''))}`, {
        repo: repoParam(repoId),
        env,
      }), {
        method: 'POST',
        cache: 'no-store',
        headers,
        body: JSON.stringify({
          action,
          repo_id: repoParam(repoId),
          environment: env,
          reason,
          parameters,
        }),
        signal,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok) {
        return {
          ok: false,
          status: resp.status,
          error: data?.error || `Control-plane action failed (HTTP ${resp.status})`,
          message: data?.message || 'Control-plane mutation refused.',
          step_up_required: Boolean(data?.step_up_required),
          step_up_command: data?.step_up_command || '',
          receipt: data?.receipt || null,
        };
      }
      return { ok: true, ...data };
    },

    async refreshSDLCExtension({ repoId, extension = '', signal } = {}) {
      let token = '';
      try {
        const st = await getAmnionAdapter().getStatus();
        token = String(st?.session_token || st?.token || '');
      } catch (_) {}
      const headers = { 'Content-Type': 'application/json' };
      if (token) headers['X-Amnion-Token'] = token;
      const resp = await doFetch(buildUrl('/api/sdlc/v1/refresh', { repo: repoParam(repoId), extension }), {
        method: 'POST',
        cache: 'no-store',
        headers,
        body: JSON.stringify({ repo: repoParam(repoId), extension }),
        signal,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok) {
        return {
          ok: false,
          status: resp.status,
          error: data?.error || `Refresh unavailable (HTTP ${resp.status})`,
          message: data?.message || 'Refresh requires an authenticated local desktop session.',
        };
      }
      return { ok: true, observation: data };
    },

    async evaluateReasoning({ repoId, rev = 'HEAD', compare = '', stratum = 'code_graph', expr, signal } = {}) {
      const url = buildUrl('/api/codebase/v1/reason', { repo: repoParam(repoId) });
      const resp = await fetch(url, {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ rev, compare, stratum, expr }),
        signal,
      });
      if (!resp.ok) return null;
      return resp.json();
    },

    async evaluateProgram({ repoId, rev = 'HEAD', compare = '', pinnedHead = '', program, signal } = {}) {
      const url = buildUrl('/api/codebase/v1/programs/evaluate', { repo: repoParam(repoId) });
      const resp = await fetch(url, {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          repo: repoParam(repoId),
          rev,
          compare_rev: compare || '',
          pinned_head: pinnedHead || '',
          program,
        }),
        signal,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok) return { error: data?.error || `Program evaluation failed (HTTP ${resp.status})` };
      return data;
    },

    async evaluateCounterfactual({ repoId, rev = 'HEAD', pinnedHead = '', perturbation, signal } = {}) {
      const url = buildUrl('/api/codebase/v1/counterfactual', { repo: repoParam(repoId) });
      const resp = await fetch(url, {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          repo: repoParam(repoId),
          rev,
          pinned_head: pinnedHead || '',
          perturbation,
        }),
        signal,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok) return { error: data?.error || `Counterfactual evaluation failed (HTTP ${resp.status})` };
      return data;
    },

    async evaluateDesignSpace({
      repoId,
      rev = 'HEAD',
      pinnedHead = '',
      stratum = 'code_graph',
      selectedObjectives = [],
      customCandidates = [],
      maxCandidates = 24,
      signal,
    } = {}) {
      const url = buildUrl('/api/codebase/v1/design-space', { repo: repoParam(repoId) });
      const resp = await fetch(url, {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          repo: repoParam(repoId),
          rev,
          pinned_head: pinnedHead || '',
          stratum,
          selected_objectives: selectedObjectives,
          custom_candidates: customCandidates,
          max_candidates: maxCandidates,
        }),
        signal,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok) return { error: data?.error || `Design space evaluation failed (HTTP ${resp.status})` };
      return data;
    },

    async evaluateTemporalDrift({
      repoId,
      fromRev = '',
      toRev = 'HEAD',
      pinnedHead = '',
      stratum = 'code_graph',
      selectedObjectives = [],
      scopeModuleIds = [],
      maxCandidates = 16,
      signal,
    } = {}) {
      const url = buildUrl('/api/codebase/v1/design-space/temporal-drift', { repo: repoParam(repoId) });
      const resp = await fetch(url, {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          repo: repoParam(repoId),
          from_rev: fromRev,
          to_rev: toRev,
          pinned_head: pinnedHead || '',
          stratum,
          selected_objectives: selectedObjectives,
          scope_module_ids: scopeModuleIds,
          max_candidates: maxCandidates,
        }),
        signal,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok) return { error: data?.error || `Temporal drift evaluation failed (HTTP ${resp.status})` };
      return data;
    },

    async fetchSensitivity({ repoId, rev = 'HEAD', pinnedHead = '', stratum = 'code_graph', signal } = {}) {
      return getJSON('/api/codebase/v1/sensitivity', {
        repo: repoParam(repoId),
        rev,
        pinned_head: pinnedHead || '',
        stratum,
      }, signal);
    },

    async fetchSurgical({ repoId, rev = 'HEAD', pinnedHead = '', stratum = 'code_graph', signal } = {}) {
      return getJSON('/api/codebase/v1/surgical', {
        repo: repoParam(repoId),
        rev,
        pinned_head: pinnedHead || '',
        stratum,
      }, signal);
    },

    async fetchFusion({ repos = [], signal } = {}) {
      return getJSON('/api/codebase/v1/fusion', {
        repos: Array.isArray(repos) && repos.length > 0 ? repos.join(',') : '',
      }, signal);
    },

    programs: {
      mode: 'local_durable',
      async list({ repoId = '', signal } = {}) {
        const resp = await fetch(buildUrl('/api/programs/v1', { repo: repoParam(repoId) }), { cache: 'no-store', signal });
        if (!resp.ok) return [];
        const body = await resp.json().catch(() => ({}));
        return Array.isArray(body?.programs) ? body.programs : (Array.isArray(body) ? body : []);
      },
      async save(payload = {}) {
        const { signal, ...body } = payload;
        const resp = await fetch(buildUrl('/api/programs/v1'), {
          method: 'POST',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(body),
          signal,
        });
        const data = await resp.json().catch(() => ({}));
        if (!resp.ok) return { error: data?.error || `Program save failed (HTTP ${resp.status})` };
        return data;
      },
      async replay(id, payload = {}) {
        const { signal, ...body } = payload;
        const resp = await fetch(buildUrl(`/api/programs/v1/${encodeURIComponent(id)}/replay`), {
          method: 'POST',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(body),
          signal,
        });
        const data = await resp.json().catch(() => ({}));
        if (!resp.ok) return { error: data?.error || `Program replay failed (HTTP ${resp.status})` };
        return data;
      },
      async remove(id, { signal } = {}) {
        const resp = await fetch(buildUrl(`/api/programs/v1/${encodeURIComponent(id)}`), {
          method: 'DELETE',
          cache: 'no-store',
          signal,
        });
        return { ok: resp.ok };
      },
    },

    async runSpatialQuery({ repoId, question, rev = 'HEAD', compare = '', stratum = 'code_graph', canonicalId = '', regionId = '', signal } = {}) {
      return getJSON('/api/amnion/v1/spatial-query', {
        repo: repoParam(repoId),
        question,
        rev,
        compare,
        stratum,
        canonical_id: canonicalId,
        region_id: regionId,
      }, signal);
    },

    async fetchAmnionRouting(repoId) {
      const amn = getSharedAmnionAdapter();
      const token = amn?.ensureSession ? await amn.ensureSession().catch(() => '') : '';
      if (!token) return null;
      const resp = await fetch(buildUrl(`/api/amnion/v1/routing?repo=${encodeURIComponent(repoParam(repoId) || '')}`), {
        cache: 'no-store',
        headers: { 'X-Amnion-Token': token },
      });
      if (!resp.ok) return null;
      return resp.json().catch(() => null);
    },

    async saveAmnionRouting(payload = {}) {
      const amn = getSharedAmnionAdapter();
      const token = amn?.ensureSession ? await amn.ensureSession().catch(() => '') : '';
      if (!token) return null;
      const resp = await fetch(buildUrl('/api/amnion/v1/routing'), {
        method: 'PUT',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json', 'X-Amnion-Token': token },
        body: JSON.stringify(payload),
      });
      if (!resp.ok) return null;
      return resp.json().catch(() => null);
    },

    async dispatchAmnionIntent(payload = {}) {
      const amn = getSharedAmnionAdapter();
      const token = amn?.ensureSession ? await amn.ensureSession().catch(() => '') : '';
      if (!token) return null;
      const resp = await fetch(buildUrl('/api/amnion/v1/dispatch'), {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json', 'X-Amnion-Token': token },
        body: JSON.stringify(payload),
      });
      if (!resp.ok) return null;
      return resp.json().catch(() => null);
    },

    async saveAmnionProviderKey(payload = {}) {
      const amn = getSharedAmnionAdapter();
      const token = amn?.ensureSession ? await amn.ensureSession().catch(() => '') : '';
      if (!token) return null;
      const resp = await fetch(buildUrl('/api/amnion/v1/provider'), {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json', 'X-Amnion-Token': token },
        body: JSON.stringify(payload),
      });
      if (!resp.ok) return null;
      return resp.json().catch(() => null);
    },

    investigations: {
      mode: 'local_durable',
      async list({ signal } = {}) {
        const resp = await fetch(buildUrl('/api/investigations/v1'), { cache: 'no-store', signal });
        if (!resp.ok) return [];
        const body = await resp.json();
        return Array.isArray(body?.investigations) ? body.investigations : (Array.isArray(body) ? body : []);
      },
      async save(payload = {}) {
        const { signal, ...body } = payload;
        const resp = await fetch(buildUrl('/api/investigations/v1'), {
          method: 'POST',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(body),
          signal,
        });
        const data = await resp.json().catch(() => ({}));
        if (!resp.ok) return { error: data?.error || `Save failed (HTTP ${resp.status})` };
        return data;
      },
      async reopen(id, { mode = '', evaluateAgainstHead = false, signal } = {}) {
        const payload = {};
        if (mode) payload.mode = mode;
        if (evaluateAgainstHead) payload.evaluate_against_head = true;
        const resp = await fetch(buildUrl(`/api/investigations/v1/${encodeURIComponent(id)}/reopen`), {
          method: 'POST',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload),
          signal,
        });
        const data = await resp.json().catch(() => ({}));
        if (!resp.ok) return { status: resp.status, ...data };
        return data;
      },
      async remove(id, { signal } = {}) {
        const resp = await fetch(buildUrl(`/api/investigations/v1/${encodeURIComponent(id)}`), {
          method: 'DELETE',
          cache: 'no-store',
          signal,
        });
        return { ok: resp.ok };
      },
      async compare(payload = {}) {
        const { signal, ...body } = payload;
        const resp = await fetch(buildUrl('/api/investigations/v1/compare'), {
          method: 'POST',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(body),
          signal,
        });
        const data = await resp.json().catch(() => ({}));
        if (!resp.ok) return { status: resp.status, error: data?.error || data?.message || `Compare failed (HTTP ${resp.status})`, ...data };
        return data;
      },
      async listExperiments({ repoId = '', signal } = {}) {
        const resp = await fetch(buildUrl('/api/investigations/v1/experiments', { repo: repoParam(repoId) }), {
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) return [];
        const body = await resp.json().catch(() => ({}));
        return Array.isArray(body?.experiments) ? body.experiments : [];
      },
      async replayExperiment(id, { signal } = {}) {
        const resp = await fetch(buildUrl(`/api/investigations/v1/experiments/${encodeURIComponent(id)}/replay`), {
          method: 'POST',
          cache: 'no-store',
          headers: { 'Content-Type': 'application/json' },
          body: '{}',
          signal,
        });
        const data = await resp.json().catch(() => ({}));
        if (!resp.ok) return { status: resp.status, ...data };
        return data;
      },
      async removeExperiment(id, { signal } = {}) {
        const resp = await fetch(buildUrl(`/api/investigations/v1/experiments/${encodeURIComponent(id)}`), {
          method: 'DELETE',
          cache: 'no-store',
          signal,
        });
        return { ok: resp.ok };
      },
    },

    subscribeEvents({ repoId, onEvent } = {}) {
      if (typeof EventSource === 'undefined') return () => {};
      const es = new EventSource(buildUrl('/api/v1/events', { repo: repoParam(repoId) }));
      es.addEventListener('snapshot_changed', (ev) => {
        let parsed = {};
        try { parsed = JSON.parse(ev.data || '{}'); } catch (_) {}
        if (typeof onEvent === 'function') onEvent(parsed);
      });
      return () => {
        try { es.close(); } catch (_) {}
      };
    },

    async listDecapodTodos({ repoId, status = '', signal } = {}) {
      return getAmnionAdapter().listTodos(repoParam(repoId), { status, signal });
    },

    async createDecapodTodo({ repoId, signal, ...payload } = {}) {
      return getAmnionAdapter().createTodo(repoParam(repoId), payload, { signal });
    },

    mountAmnionPanel(containerEl, opts = {}) {
      const amnionAdapter = getAmnionAdapter();
      return mountLocalAmnionPanel(containerEl, {
        adapter: amnionAdapter,
        ...opts,
      });
    },
  };
}
