import { createAmnionAdapter, mountAmnionPanel as mountLocalAmnionPanel, redactAmnionSensitiveText } from '../amnion-ui.js';

export const LOCAL_HTTP_ADAPTER_ID = 'local_desktop_http';

const SDLC_OBSERVATION_SCHEMA_VERSION = 'darkmatter.sdlc_observation.v1';
const VALID_SDLC_HEALTH_STATES = new Set([
  'active_fresh',
  'configured',
  'unconfigured',
  'stale',
  'degraded',
  'rate_limited',
  'auth_expired',
  'disabled',
  'unsupported_in_mode',
]);

function readResponseHeader(resp, headerName) {
  if (!resp || !resp.headers) return '';
  if (typeof resp.headers.get === 'function') {
    return String(resp.headers.get(headerName) || '');
  }
  const target = String(headerName || '').toLowerCase();
  for (const [k, v] of Object.entries(resp.headers)) {
    if (String(k).toLowerCase() === target) return String(v || '');
  }
  return '';
}

function isJsonContentType(contentType) {
  const ct = String(contentType || '').trim().toLowerCase();
  if (!ct) return true;
  return /\bapplication\/(?:[a-z0-9.+-]+\+)?json\b/.test(ct);
}

function validateSDLCObservationContract(data) {
  const missing = [];
  const errors = [];
  if (!data || typeof data !== 'object' || Array.isArray(data)) {
    return { ok: false, code: 'invalid_payload_type', missing: ['observation_object'], errors: ['Observation payload must be a JSON object.'] };
  }
  if (data.schema_version !== SDLC_OBSERVATION_SCHEMA_VERSION) {
    missing.push('schema_version');
    errors.push(`schema_version must equal ${SDLC_OBSERVATION_SCHEMA_VERSION}`);
  }
  if (data.read_only !== true) {
    missing.push('read_only');
    errors.push('read_only must be true');
  }
  if (data.grants_readiness !== false) {
    missing.push('grants_readiness');
    errors.push('grants_readiness must be false');
  }
  if (typeof data.observed_at !== 'string' || !data.observed_at.trim() || !Number.isFinite(Date.parse(data.observed_at))) {
    missing.push('observed_at');
    errors.push('observed_at must be a valid ISO-8601 timestamp');
  }
  if (!data.anchor || typeof data.anchor !== 'object' || Array.isArray(data.anchor) || typeof data.anchor.repo_id !== 'string' || !data.anchor.repo_id.trim()) {
    missing.push('anchor.repo_id');
    errors.push('anchor.repo_id must be a non-empty string');
  }
  if (typeof data.health !== 'string' || !VALID_SDLC_HEALTH_STATES.has(data.health)) {
    missing.push('health');
    errors.push('health must be a valid SDLC health state');
  }
  for (const arrField of ['extensions', 'iac_locations', 'ci_runs', 'runtime_deployments', 'telemetry_signals', 'correlations']) {
    if (!Array.isArray(data[arrField])) {
      missing.push(arrField);
      errors.push(`${arrField} must be an array`);
    }
  }
  if (!data.summary || typeof data.summary !== 'object' || Array.isArray(data.summary)) {
    missing.push('summary');
    errors.push('summary must be an object');
  }
  if (missing.length > 0) {
    return { ok: false, code: 'invalid_observation_contract', missing, errors };
  }
  return { ok: true, code: '', missing: [], errors: [] };
}

export function createLocalHttpAdapter({ baseUrl = '', fetchImpl = null } = {}) {
  const prefix = String(baseUrl || '').replace(/\/+$/, '');
  const doFetch = typeof fetchImpl === 'function' ? fetchImpl : (...args) => globalThis.fetch(...args);
  const lastKnownSDLCObservations = new Map();
  let sharedAmnionAdapter = null;
  function getAmnionAdapter() {
    if (!sharedAmnionAdapter) {
      sharedAmnionAdapter = createAmnionAdapter({ fetchImpl: doFetch, basePath: `${prefix}/api/amnion/v1` });
    }
    return sharedAmnionAdapter;
  }

  async function resolveOptionalSessionToken(signal) {
    try {
      const amn = getAmnionAdapter();
      const tok = typeof amn.ensureSession === 'function'
        ? await amn.ensureSession({ signal })
        : '';
      return String(tok || '');
    } catch (err) {
      if (err?.name === 'AbortError' || signal?.aborted) throw err;
      return '';
    }
  }

  const AMNION_PROVIDER_ERROR_CODES = new Set([
    'auth_required',
    'invalid_api_key',
    'missing_api_key',
    'provider_rejected',
    'provider_key_replacement_required',
    'invalid_provider_url',
    'invalid_provider_revision',
    'provider_configuration_changed',
    'capability_mismatch',
    'quota_exhausted',
    'rate_limited',
  ]);

  const AMNION_SERVICE_ERROR_CODES = new Set([
    'runtime_unavailable',
    'provider_unavailable',
    'pincher_unreachable',
    'pincher_read_failed',
    'service_unavailable',
    'runtime_protocol_incompatible',
  ]);

  async function callAmnionEndpoint({
    operation,
    method = 'GET',
    path,
    params = null,
    body = undefined,
    signal = undefined,
    isDispatch = false,
  }) {
    const amn = getAmnionAdapter();
    const redactCtx = {
      apiKey: body && typeof body === 'object' ? String(body.api_key || body.key || '') : '',
      promptText: body && typeof body === 'object' ? String(body.prompt || body.intent || body.message || '') : '',
      token: '',
    };

    let token = '';
    try {
      token = typeof amn?.ensureSession === 'function' ? await amn.ensureSession({ signal }) : '';
    } catch (err) {
      if (err?.name === 'AbortError' || signal?.aborted) throw err;
      const st = Number(err?.status || 0);
      if (st === 502 || st === 503 || st === 504 || err?.code === 'service_unavailable' || (st === 0 && err?.code !== 'session_expired')) {
        return {
          ok: false,
          status: st,
          category: 'service_unavailable',
          code: 'service_unavailable',
          error: 'Local Amnion service is unavailable.',
          message: 'Unable to reach the local Amnion bridge before sending the request.',
          guidance: 'Verify local Darkmatter is running and try again.',
          action: 'retry',
          retryable: true,
          auto_retry_safe: false,
          may_have_been_accepted: false,
        };
      }
      amn?.clearSession?.();
      return {
        ok: false,
        status: st || 401,
        category: 'session_expired',
        code: 'session_expired',
        error: 'Amnion session missing or expired.',
        message: 'Local Amnion session could not be established or has expired.',
        guidance: 'Refresh the local Amnion session or reload Darkmatter and try again.',
        action: 'refresh_session',
        retryable: true,
        auto_retry_safe: false,
        may_have_been_accepted: false,
      };
    }

    if (!token) {
      amn?.clearSession?.();
      return {
        ok: false,
        status: 401,
        category: 'session_expired',
        code: 'session_expired',
        error: 'Amnion session missing or expired.',
        message: 'Local Amnion session token is missing.',
        guidance: 'Refresh the local Amnion session and try again.',
        action: 'refresh_session',
        retryable: true,
        auto_retry_safe: false,
        may_have_been_accepted: false,
      };
    }
    redactCtx.token = token;

    const headers = { 'X-Amnion-Token': token };
    const init = {
      method,
      cache: 'no-store',
      headers,
      signal,
    };
    if (body !== undefined) {
      headers['Content-Type'] = 'application/json';
      init.body = JSON.stringify(body);
    }

    let resp;
    try {
      resp = await doFetch(buildUrl(path, params), init);
    } catch (err) {
      if (signal?.aborted && err?.name === 'AbortError') throw err;
      if (isDispatch) {
        return {
          ok: false,
          status: 0,
          category: 'unknown_dispatch_outcome',
          code: 'unknown_dispatch_outcome',
          error: 'Dispatch outcome could not be confirmed.',
          message: 'The dispatch request was sent, but the response timed out or dropped. Your request may have already been accepted.',
          guidance: 'Inspect Stashed Intents or check run status before submitting again to avoid duplicate work.',
          action: 'check_status',
          retryable: false,
          auto_retry_safe: false,
          may_have_been_accepted: true,
          detail: redactAmnionSensitiveText(err?.message || '', redactCtx),
        };
      }
      return {
        ok: false,
        status: 0,
        category: 'service_unavailable',
        code: 'service_unavailable',
        error: 'Local Amnion service is unavailable.',
        message: redactAmnionSensitiveText(err?.message || 'Unable to reach local Amnion service.', redactCtx),
        guidance: 'Verify local Darkmatter is running and retry.',
        action: 'retry',
        retryable: true,
        auto_retry_safe: false,
        may_have_been_accepted: false,
      };
    }

    const readJsonSafe = async () => {
      const ct = readResponseHeader(resp, 'content-type');
      if (ct && !isJsonContentType(ct)) {
        return { parsed: null, parseError: 'invalid_content_type' };
      }
      try {
        if (typeof resp.text === 'function') {
          const rawText = await resp.text();
          if (!rawText || !rawText.trim()) return { parsed: null, parseError: 'empty_body' };
          return { parsed: JSON.parse(rawText), parseError: '' };
        }
        if (typeof resp.json === 'function') {
          return { parsed: await resp.json(), parseError: '' };
        }
        return { parsed: null, parseError: 'unreadable_body' };
      } catch (_) {
        return { parsed: null, parseError: 'malformed_json' };
      }
    };

    const { parsed, parseError } = await readJsonSafe();

    if (!resp.ok) {
      const rawCode = String(parsed?.code || parsed?.error || '').toLowerCase().trim();
      const rawMessage = String(parsed?.message || parsed?.detail || parsed?.error || '');
      const safeMessage = redactAmnionSensitiveText(rawMessage, redactCtx);
      const providerName = redactAmnionSensitiveText(String(parsed?.provider || body?.provider || ''), redactCtx);

      const isBridgeSessionError = (
        (resp.status === 401 && (
          rawCode === 'unauthorized'
          || rawCode === 'session_expired'
          || rawCode === 'invalid_session'
          || /x-amnion-token|session\s+token/i.test(rawMessage)
          || ((operation === 'routing_read' || operation === 'routing_save') && !AMNION_PROVIDER_ERROR_CODES.has(rawCode))
        ))
        || (resp.status === 403 && rawCode === 'forbidden_origin')
      );

      if (isBridgeSessionError) {
        amn?.clearSession?.();
        return {
          ok: false,
          status: resp.status,
          category: 'session_expired',
          code: rawCode || 'session_expired',
          error: 'Amnion session expired or unauthorized.',
          message: safeMessage || 'Local Amnion session is no longer valid.',
          guidance: 'Refresh the local Amnion session and try again.',
          action: 'refresh_session',
          retryable: true,
          auto_retry_safe: false,
          may_have_been_accepted: false,
        };
      }

      if (resp.status === 502 || resp.status === 503 || resp.status === 504 || AMNION_SERVICE_ERROR_CODES.has(rawCode)) {
        return {
          ok: false,
          status: resp.status,
          category: 'service_unavailable',
          code: rawCode || 'service_unavailable',
          error: 'Amnion runtime service is unavailable.',
          message: safeMessage || `Amnion service unavailable (HTTP ${resp.status}).`,
          guidance: 'Check that the local Darkmatter runtime is available, then retry.',
          action: 'retry',
          retryable: true,
          auto_retry_safe: false,
          may_have_been_accepted: false,
        };
      }

      const isProviderRejection = (
        AMNION_PROVIDER_ERROR_CODES.has(rawCode)
        || (operation === 'provider_save' && (resp.status === 400 || resp.status === 401 || resp.status === 403 || resp.status === 409 || resp.status === 422))
        || (isDispatch && (resp.status === 401 || resp.status === 403))
      );

      if (isProviderRejection) {
        return {
          ok: false,
          status: resp.status,
          category: 'provider_rejected',
          code: rawCode || 'provider_rejected',
          provider: providerName,
          error: providerName ? `Provider (${providerName}) rejected credentials or configuration.` : 'Provider rejected credentials or configuration.',
          message: safeMessage || 'Provider authentication or configuration failed.',
          guidance: 'Verify your provider endpoint and API key in Amnion settings, save a valid credential, and retry.',
          action: 'configure_provider_key',
          retryable: true,
          auto_retry_safe: false,
          may_have_been_accepted: false,
        };
      }

      return {
        ok: false,
        status: resp.status,
        category: resp.status >= 500 ? 'service_unavailable' : 'request_rejected',
        code: rawCode || `http_${resp.status}`,
        error: safeMessage || `Amnion request failed (HTTP ${resp.status}).`,
        message: safeMessage || `Amnion request failed (HTTP ${resp.status}).`,
        guidance: resp.status >= 500
          ? 'Check the local Amnion runtime and retry.'
          : 'Review the request settings and try again.',
        action: 'retry',
        retryable: resp.status >= 500,
        auto_retry_safe: false,
        may_have_been_accepted: false,
      };
    }

    const validObj = Boolean(parsed && typeof parsed === 'object' && !Array.isArray(parsed));
    const validDispatchShape = !isDispatch || Boolean(validObj && parsed.intent && typeof parsed.intent === 'object');
    if (parseError || !validObj || !validDispatchShape) {
      if (isDispatch) {
        return {
          ok: false,
          status: resp.status,
          category: 'unknown_dispatch_outcome',
          code: 'unknown_dispatch_outcome',
          error: 'Dispatch outcome could not be confirmed.',
          message: 'The dispatch request returned an unreadable or incomplete response. Your request may have already been accepted.',
          guidance: 'Inspect Stashed Intents or check run status before submitting again to avoid duplicate work.',
          action: 'check_status',
          retryable: false,
          auto_retry_safe: false,
          may_have_been_accepted: true,
        };
      }
      return {
        ok: false,
        status: resp.status,
        category: 'invalid_response',
        code: parseError || 'malformed_response',
        error: 'Amnion returned an unreadable response.',
        message: 'Expected a valid JSON object from the local Amnion bridge.',
        guidance: 'Verify the local Darkmatter runtime and retry.',
        action: 'retry',
        retryable: true,
        auto_retry_safe: false,
        may_have_been_accepted: false,
      };
    }

    return { ok: true, ...parsed };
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

  function parseRetryAfterMs(raw) {
    const text = String(raw || '').trim();
    if (!text) return 0;
    const secs = Number(text);
    if (Number.isFinite(secs) && secs > 0) return Math.min(Math.round(secs * 1000), 10000);
    const ts = Date.parse(text);
    if (Number.isFinite(ts)) {
      const delta = ts - Date.now();
      return delta > 0 ? Math.min(delta, 10000) : 0;
    }
    return 0;
  }

  async function getJSON(path, params = null, signal = undefined) {
    const resp = await doFetch(buildUrl(path, params), { cache: 'no-store', signal });
    const corrHeader = readResponseHeader(resp, 'X-Darkmatter-Correlation-Id')
      || readResponseHeader(resp, 'X-Request-Id');
    if (!resp.ok) {
      let payload = null;
      try {
        if (typeof resp.json === 'function') {
          payload = await resp.json();
        }
      } catch (_) {
        payload = null;
      }
      const rawCode = (payload && typeof payload.error === 'string' ? payload.error : payload?.error?.code)
        || payload?.code
        || '';
      const rawMsg = (payload && typeof payload.message === 'string' ? payload.message : payload?.error?.message)
        || `HTTP ${resp.status} on ${path}`;
      const err = new Error(redactAmnionSensitiveText(String(rawMsg)));
      err.status = resp.status;
      err.code = String(rawCode || '');
      err.correlationId = String(payload?.correlation_id || payload?.diagnostic?.correlation_id || corrHeader || '');
      err.diagnostic = payload?.diagnostic && typeof payload.diagnostic === 'object' ? payload.diagnostic : null;
      err.retryAfterMs = parseRetryAfterMs(readResponseHeader(resp, 'Retry-After'));
      err.payload = payload;
      throw err;
    }
    const data = await resp.json();
    if (corrHeader && data && typeof data === 'object' && !Array.isArray(data) && !data.correlation_id) {
      try {
        data.correlation_id = corrHeader;
      } catch (_) {
        // Frozen or non-extensible payload; ignore.
      }
    }
    return data;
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

    getTeamSharingInformationURL() {
      return 'https://decapodlabs.ai/darkmatter/#feature=team-sharing';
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

    async fetchReturnToWorkBriefing({
      repoId = '',
      sinceSeq = '',
      sinceRevision = '',
      baselineRef = '',
      windowId = '',
      signal = undefined,
    } = {}) {
      return getJSON('/api/scene/v1/return-to-work-briefing', {
        repo: repoParam(repoId),
        since_seq: sinceSeq !== undefined && sinceSeq !== null && sinceSeq !== '' ? String(sinceSeq) : '',
        since_revision: String(sinceRevision || ''),
        baseline_ref: String(baselineRef || ''),
        window_id: String(windowId || ''),
      }, signal);
    },

    async fetchAutomationRules({ repoId = '', signal = undefined } = {}) {
      return callAmnionEndpoint({
        operation: 'automation_rules_list',
        method: 'GET',
        path: '/api/amnion/v1/automation/rules',
        params: { repo: repoParam(repoId) },
        signal,
      });
    },

    async previewAutomationRule({ rule, sampleEvent, signal = undefined } = {}) {
      return callAmnionEndpoint({
        operation: 'automation_preview',
        method: 'POST',
        path: '/api/amnion/v1/automation/preview',
        body: { rule, sample_event: sampleEvent },
        signal,
      });
    },

    async controlAutomationRule({
      ruleId,
      action,
      repoId = '',
      expectedVersion = 1,
      effectiveRevision = '',
      explicitAuthorizationRef = '',
      actor = 'operator',
      reason = '',
      signal = undefined,
    } = {}) {
      const safeAction = ['enable', 'pause', 'resume', 'cancel'].includes(String(action || '').toLowerCase())
        ? String(action).toLowerCase()
        : 'pause';
      return callAmnionEndpoint({
        operation: 'automation_rule_control',
        method: 'POST',
        path: `/api/amnion/v1/automation/rules/${encodeURIComponent(String(ruleId || ''))}/${safeAction}`,
        body: {
          rule_id: String(ruleId || ''),
          repo_id: repoParam(repoId) || String(repoId || ''),
          action: safeAction,
          expected_version: Number(expectedVersion) || 1,
          effective_revision: String(effectiveRevision || ''),
          explicit_authorization_ref: String(explicitAuthorizationRef || ''),
          actor: String(actor || 'operator'),
          reason: String(reason || ''),
        },
        signal,
      });
    },

    async fetchAutomationOccurrences({ repoId = '', ruleId = '', signal = undefined } = {}) {
      return callAmnionEndpoint({
        operation: 'automation_occurrences',
        method: 'GET',
        path: '/api/amnion/v1/automation/occurrences',
        params: {
          repo: repoParam(repoId),
          rule_id: String(ruleId || ''),
        },
        signal,
      });
    },

    async resolveScopedPrerequisite({ spec = null, request = {}, signal = undefined } = {}) {
      return callAmnionEndpoint({
        operation: 'automation_prerequisite_resolve',
        method: 'POST',
        path: '/api/amnion/v1/automation/prerequisites/resolve',
        body: spec ? { spec, request } : { request },
        signal,
      });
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
      const data = await getJSON('/api/sdlc/v1/observation', {
        repo: repoParam(repoId),
        extension,
      }, signal);
      if (validateSDLCObservationContract(data).ok) {
        const rKey = repoParam(repoId);
        lastKnownSDLCObservations.set(`${rKey}::${String(extension || '')}`, data);
        lastKnownSDLCObservations.set(`${rKey}::`, data);
      }
      return data;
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
      const token = await resolveOptionalSessionToken(signal);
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
      const token = await resolveOptionalSessionToken(signal);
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
      const token = await resolveOptionalSessionToken(signal);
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


    async fetchControlPlaneManifest({ repoId = '', repositoryKey = '', role = '', aal = '', env = '', signal } = {}) {
      return getJSON('/api/v1/control-plane/manifest', {
        repo: repoParam(repoId),
        ...(repositoryKey ? { repository_key: String(repositoryKey) } : {}),
        role,
        aal,
        env,
      }, signal);
    },

    async fetchControlPlaneDomain({ repoId = '', repositoryKey = '', domainId = '', role = '', aal = '', env = '', signal } = {}) {
      return getJSON(`/api/v1/control-plane/domain/${encodeURIComponent(String(domainId || ''))}`, {
        repo: repoParam(repoId),
        ...(repositoryKey ? { repository_key: String(repositoryKey) } : {}),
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
      const token = await resolveOptionalSessionToken(signal);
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
      const rKey = repoParam(repoId);
      const extKey = String(extension || '');
      const cacheKey = `${rKey}::${extKey}`;
      const lastKnown = lastKnownSDLCObservations.get(cacheKey) || lastKnownSDLCObservations.get(`${rKey}::`) || null;

      const buildStaleFailure = ({ status = 0, code, error, message, retryable = true, missingFields = null } = {}) => ({
        ok: false,
        status,
        code,
        error,
        message,
        stale: true,
        retryable,
        ...(Array.isArray(missingFields) && missingFields.length > 0 ? { missing_fields: missingFields } : {}),
        ...(lastKnown ? { last_observed_at: lastKnown.observed_at, observation: lastKnown } : {}),
      });

      const token = await resolveOptionalSessionToken(signal);
      const headers = { 'Content-Type': 'application/json' };
      if (token) headers['X-Amnion-Token'] = token;

      let resp;
      try {
        resp = await doFetch(buildUrl('/api/sdlc/v1/refresh', { repo: rKey, extension: extKey }), {
          method: 'POST',
          cache: 'no-store',
          headers,
          body: JSON.stringify({ repo: rKey, extension: extKey }),
          signal,
        });
      } catch (err) {
        if (err?.name === 'AbortError' || signal?.aborted) throw err;
        return buildStaleFailure({
          status: 0,
          code: 'refresh_network_error',
          error: 'Observation refresh request failed.',
          message: 'Unable to reach the local observation endpoint. Retaining last known observation as stale; retry when available.',
          retryable: true,
        });
      }

      if (!resp.ok) {
        let errPayload = null;
        try {
          if (typeof resp.text === 'function') {
            const raw = await resp.text();
            if (raw && raw.trim()) errPayload = JSON.parse(raw);
          } else if (typeof resp.json === 'function') {
            errPayload = await resp.json();
          }
        } catch (_) {
          errPayload = null;
        }
        return buildStaleFailure({
          status: resp.status,
          code: String(errPayload?.code || (resp.status === 401 || resp.status === 403 ? 'unauthorized' : `http_${resp.status}`)),
          error: errPayload?.error || `Refresh unavailable (HTTP ${resp.status})`,
          message: errPayload?.message || 'Refresh requires an authenticated local desktop session.',
          retryable: resp.status >= 500 || resp.status === 429 || resp.status === 408,
        });
      }

      if (resp.status === 204 || resp.status === 205) {
        return buildStaleFailure({
          status: resp.status,
          code: 'unexpected_no_content',
          error: `Observation refresh returned no content (HTTP ${resp.status}).`,
          message: 'Expected a JSON observation payload. Retaining last known observation as stale; retry refresh.',
          retryable: true,
        });
      }

      const contentType = readResponseHeader(resp, 'content-type');
      if (contentType && !isJsonContentType(contentType)) {
        const mediaType = contentType.split(';')[0].trim();
        return buildStaleFailure({
          status: resp.status,
          code: 'invalid_content_type',
          error: `Observation refresh returned unexpected Content-Type (${mediaType}).`,
          message: 'Expected application/json observation payload. Retaining last known observation as stale; retry refresh.',
          retryable: true,
        });
      }

      let data;
      try {
        if (typeof resp.text === 'function') {
          const rawText = await resp.text();
          if (!rawText || !rawText.trim()) {
            return buildStaleFailure({
              status: resp.status,
              code: 'malformed_json',
              error: 'Observation refresh returned an empty response body.',
              message: 'Unable to decode refreshed observation payload. Retaining last known observation as stale; retry refresh.',
              retryable: true,
            });
          }
          data = JSON.parse(rawText);
        } else if (typeof resp.json === 'function') {
          data = await resp.json();
        } else {
          throw new Error('Response body reader unavailable');
        }
      } catch (_) {
        return buildStaleFailure({
          status: resp.status,
          code: 'malformed_json',
          error: 'Observation refresh returned invalid or truncated JSON.',
          message: 'Unable to decode refreshed observation payload. Retaining last known observation as stale; retry refresh.',
          retryable: true,
        });
      }

      const check = validateSDLCObservationContract(data);
      if (!check.ok) {
        return buildStaleFailure({
          status: resp.status,
          code: check.code,
          error: check.code === 'invalid_payload_type'
            ? 'Observation refresh returned a non-object JSON payload.'
            : `Observation refresh payload failed contract validation (${check.missing.join(', ')}).`,
          message: 'Refreshed observation is incomplete or invalid. Retaining last known observation as stale; retry refresh.',
          retryable: true,
          missingFields: check.missing,
        });
      }

      lastKnownSDLCObservations.set(cacheKey, data);
      lastKnownSDLCObservations.set(`${rKey}::`, data);
      return { ok: true, stale: false, observed_at: data.observed_at, observation: data };
    },

    async evaluateReasoning({ repoId, rev = 'HEAD', compare = '', stratum = 'code_graph', expr, signal } = {}) {
      const url = buildUrl('/api/codebase/v1/reason', { repo: repoParam(repoId) });
      const resp = await doFetch(url, {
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
      const resp = await doFetch(url, {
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
      const resp = await doFetch(url, {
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
      const resp = await doFetch(url, {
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
      const resp = await doFetch(url, {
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
        const resp = await doFetch(buildUrl('/api/programs/v1', { repo: repoParam(repoId) }), { cache: 'no-store', signal });
        if (!resp.ok) return [];
        const body = await resp.json().catch(() => ({}));
        return Array.isArray(body?.programs) ? body.programs : (Array.isArray(body) ? body : []);
      },
      async save(payload = {}) {
        const { signal, ...body } = payload;
        const resp = await doFetch(buildUrl('/api/programs/v1'), {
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
        const resp = await doFetch(buildUrl(`/api/programs/v1/${encodeURIComponent(id)}/replay`), {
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
        const resp = await doFetch(buildUrl(`/api/programs/v1/${encodeURIComponent(id)}`), {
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

    async fetchAmnionRouting(repoIdOrOpts = '', maybeOpts = {}) {
      const repoId = (repoIdOrOpts && typeof repoIdOrOpts === 'object')
        ? (repoIdOrOpts.repoId || repoIdOrOpts.repo || '')
        : repoIdOrOpts;
      const signal = (repoIdOrOpts && typeof repoIdOrOpts === 'object')
        ? repoIdOrOpts.signal
        : maybeOpts?.signal;
      return callAmnionEndpoint({
        operation: 'routing_read',
        method: 'GET',
        path: '/api/amnion/v1/routing',
        params: { repo: repoParam(repoId) },
        signal,
      });
    },

    async saveAmnionRouting(payload = {}) {
      const { signal, ...body } = payload || {};
      return callAmnionEndpoint({
        operation: 'routing_save',
        method: 'PUT',
        path: '/api/amnion/v1/routing',
        body,
        signal,
      });
    },

    async dispatchAmnionIntent(payload = {}) {
      const { signal, ...body } = payload || {};
      return callAmnionEndpoint({
        operation: 'dispatch',
        method: 'POST',
        path: '/api/amnion/v1/dispatch',
        body,
        signal,
        isDispatch: true,
      });
    },

    async saveAmnionProviderKey(payload = {}) {
      const { signal, ...body } = payload || {};
      return callAmnionEndpoint({
        operation: 'provider_save',
        method: 'POST',
        path: '/api/amnion/v1/provider',
        body,
        signal,
      });
    },

    investigations: {
      mode: 'local_durable',
      async list({ repoId = '', signal } = {}) {
        const resp = await doFetch(buildUrl('/api/investigations/v1', { repo: repoParam(repoId) }), { cache: 'no-store', signal });
        if (!resp.ok) return [];
        const body = await resp.json();
        return Array.isArray(body?.investigations) ? body.investigations : (Array.isArray(body) ? body : []);
      },
      async save(payload = {}) {
        const { signal, ...body } = payload;
        const resp = await doFetch(buildUrl('/api/investigations/v1'), {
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
        const resp = await doFetch(buildUrl(`/api/investigations/v1/${encodeURIComponent(id)}/reopen`), {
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
        const resp = await doFetch(buildUrl(`/api/investigations/v1/${encodeURIComponent(id)}`), {
          method: 'DELETE',
          cache: 'no-store',
          signal,
        });
        return { ok: resp.ok };
      },
      async compare(payload = {}) {
        const { signal, ...body } = payload;
        const resp = await doFetch(buildUrl('/api/investigations/v1/compare'), {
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
        const resp = await doFetch(buildUrl('/api/investigations/v1/experiments', { repo: repoParam(repoId) }), {
          cache: 'no-store',
          signal,
        });
        if (!resp.ok) return [];
        const body = await resp.json().catch(() => ({}));
        return Array.isArray(body?.experiments) ? body.experiments : [];
      },
      async replayExperiment(id, { signal } = {}) {
        const resp = await doFetch(buildUrl(`/api/investigations/v1/experiments/${encodeURIComponent(id)}/replay`), {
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
        const resp = await doFetch(buildUrl(`/api/investigations/v1/experiments/${encodeURIComponent(id)}`), {
          method: 'DELETE',
          cache: 'no-store',
          signal,
        });
        return { ok: resp.ok };
      },
    },

    subscribeEvents({
      repoId,
      onEvent,
      onVisibilityChange = null,
      doc = typeof document !== 'undefined' ? document : null,
      EventSourceImpl = typeof EventSource !== 'undefined' ? EventSource : null,
    } = {}) {
      if (typeof EventSourceImpl !== 'function') return () => {};
      const streamUrl = buildUrl('/api/v1/events', { repo: repoParam(repoId) });
      let es = null;
      let closed = false;
      let suspendedByVisibility = false;

      const closeStream = () => {
        if (!es) return;
        try { es.close(); } catch (_) {}
        es = null;
      };

      const openStream = () => {
        if (closed || es) return;
        const stream = new EventSourceImpl(streamUrl);
        stream.addEventListener('snapshot_changed', (ev) => {
          if (closed || stream !== es) return;
          let parsed = {};
          try { parsed = JSON.parse(ev.data || '{}'); } catch (_) {}
          if (typeof onEvent === 'function') onEvent(parsed);
        });
        es = stream;
      };

      const handleVisibility = () => {
        if (closed) return;
        const isHidden = Boolean(doc && doc.hidden === true);
        if (isHidden) {
          if (!suspendedByVisibility) {
            suspendedByVisibility = true;
            closeStream();
            if (typeof onVisibilityChange === 'function') {
              try { onVisibilityChange({ suspended: true, active: false }); } catch (_) {}
            }
          }
          return;
        }
        if (suspendedByVisibility) {
          suspendedByVisibility = false;
          openStream();
          if (typeof onVisibilityChange === 'function') {
            try { onVisibilityChange({ suspended: false, active: Boolean(es) }); } catch (_) {}
          }
        }
      };

      if (doc && doc.hidden === true) {
        suspendedByVisibility = true;
      } else {
        openStream();
      }
      if (doc && typeof doc.addEventListener === 'function') {
        doc.addEventListener('visibilitychange', handleVisibility);
      }

      return () => {
        closed = true;
        closeStream();
        if (doc && typeof doc.removeEventListener === 'function') {
          doc.removeEventListener('visibilitychange', handleVisibility);
        }
      };
    },

    async listDecapodTodos({ repoId, status = '', signal } = {}) {
      return getAmnionAdapter().listTodos(repoParam(repoId), { status, signal });
    },

    async createDecapodTodo({ repoId, signal, ...payload } = {}) {
      return getAmnionAdapter().createTodo(repoParam(repoId), payload, { signal });
    },

    async fetchCrossHarnessSessions({
      repoId = '',
      rev = '',
      optIn = false,
      sessionId = '',
      harness = '',
      provider = '',
      model = '',
      taskId = '',
      q = '',
      limit = 100,
      offset = 0,
      account = '',
      signal = undefined,
    } = {}) {
      const params = {
        repo: repoParam(repoId),
        opt_in: optIn ? 'true' : 'false',
        limit: String(Math.max(1, Math.min(500, Math.floor(Number(limit) || 100)))),
        offset: String(Math.max(0, Math.floor(Number(offset) || 0))),
      };
      if (rev) params.rev = String(rev);
      if (sessionId) params.session_id = String(sessionId);
      if (harness) params.harness = String(harness);
      if (provider) params.provider = String(provider);
      if (model) params.model = String(model);
      if (taskId) params.task_id = String(taskId);
      if (q) params.q = String(q);
      if (account) params.account = String(account);
      const resp = await doFetch(buildUrl('/api/v1/sessions/cross-harness', params), {
        method: 'GET',
        cache: 'no-store',
        signal,
      });
      const data = await resp.json().catch(() => null);
      if (!resp.ok || !data || typeof data !== 'object') {
        return {
          ok: false,
          status: resp.status,
          error: data?.error || `http_${resp.status}`,
          message: data?.message || `Cross-harness session inspection unavailable (HTTP ${resp.status}).`,
          read_only: true,
        };
      }
      return { ok: true, ...data };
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
