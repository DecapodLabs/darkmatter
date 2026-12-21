import test from 'node:test';
import assert from 'node:assert/strict';

import { createLocalHttpAdapter } from './local_http_adapter.js';

function withForbiddenGlobalFetch(fn) {
  const prevFetch = globalThis.fetch;
  globalThis.fetch = () => {
    throw new Error('GLOBAL_FETCH_FORBIDDEN: adapter must use injected fetchImpl exclusively');
  };
  return Promise.resolve()
    .then(fn)
    .finally(() => {
      globalThis.fetch = prevFetch;
    });
}

function makeJsonResponse(body, { status = 200, contentType = 'application/json' } = {}) {
  const textBody = JSON.stringify(body);
  return {
    ok: status >= 200 && status < 300,
    status,
    headers: {
      get(name) {
        return String(name || '').toLowerCase() === 'content-type' ? contentType : null;
      },
    },
    async text() { return textBody; },
    async json() { return JSON.parse(textBody); },
  };
}

function validSdlcObservation(repoId = 'demo-repo') {
  return {
    schema_version: 'darkmatter.sdlc_observation.v1',
    read_only: true,
    grants_readiness: false,
    authority_boundary: 'Read-only metadata projection.',
    observed_at: '2026-12-21T16:00:00Z',
    anchor: { repo_id: repoId },
    health: 'active_fresh',
    extensions: [],
    iac_locations: [],
    ci_runs: [],
    runtime_deployments: [],
    telemetry_signals: [],
    correlations: [],
    summary: { iac_count: 0, ci_run_count: 0, runtime_count: 0, telemetry_count: 0, correlation_count: 0 },
  };
}

test('local_http_adapter routes every read, mutation, reasoning, program, investigation, and Amnion call through injected fetchImpl with global fetch forbidden', async () => {
  await withForbiddenGlobalFetch(async () => {
    const calls = [];
    const fetchImpl = async (url, init = {}) => {
      if (init.signal?.aborted) {
        throw Object.assign(new Error('The operation was aborted'), { name: 'AbortError' });
      }
      const u = String(url);
      calls.push({
        url: u,
        method: init.method || 'GET',
        headers: { ...(init.headers || {}) },
        body: init.body,
        hasSignal: Boolean(init.signal),
      });

      if (u.endsWith('/api/amnion/v1/session')) {
        return makeJsonResponse({ token: 'sess-tok-injected-1', protocol: 'amnion.bridge.v1' });
      }
      if (u.includes('/api/amnion/v1/routing')) {
        return makeJsonResponse({ repo_id: 'demo-repo', effective: { harness: 'antigravity', model: 'latest' } });
      }
      if (u.includes('/api/amnion/v1/dispatch')) {
        return makeJsonResponse({ status: 'submitted', intent: { id: 'int_1', state: 'submitted', summary: 'Submitted' } }, { status: 202 });
      }
      if (u.includes('/api/amnion/v1/provider')) {
        return makeJsonResponse({ configured: true, provider: 'ollama' });
      }
      if (u.includes('/api/amnion/v1/todos')) {
        return makeJsonResponse({ ok: true, id: 'todo_1', todos: [] });
      }
      if (u.includes('/api/sdlc/v1/refresh')) {
        return makeJsonResponse(validSdlcObservation('demo-repo'));
      }
      if (u.includes('/api/programs/v1')) {
        return makeJsonResponse({ programs: [], ok: true });
      }
      if (u.includes('/api/investigations/v1/experiments')) {
        return makeJsonResponse({ experiments: [], ok: true });
      }
      if (u.includes('/api/investigations/v1')) {
        return makeJsonResponse({ investigations: [], investigation: { investigation_id: 'inv-1' }, ok: true });
      }
      return makeJsonResponse({ ok: true, repositories: [] });
    };

    const adapter = createLocalHttpAdapter({ baseUrl: 'http://127.0.0.1:4199/', fetchImpl });
    const ac = new AbortController();

    // Reads
    await adapter.fetchHealth({ signal: ac.signal });
    await adapter.fetchRepositories({ signal: ac.signal });
    await adapter.fetchCodebaseMesh({ repoId: 'demo-repo', rev: 'HEAD', signal: ac.signal });
    await adapter.fetchSensitivity({ repoId: 'demo-repo', signal: ac.signal });
    await adapter.fetchSurgical({ repoId: 'demo-repo', signal: ac.signal });
    await adapter.fetchFusion({ repos: ['demo-repo'], signal: ac.signal });
    await adapter.runSpatialQuery({ repoId: 'demo-repo', question: 'Q1', signal: ac.signal });

    // Reasoning & Frontier POSTs (previously using global fetch!)
    await adapter.evaluateReasoning({ repoId: 'demo-repo', expr: { op: 'entity', ids: ['a'] }, signal: ac.signal });
    await adapter.evaluateProgram({ repoId: 'demo-repo', program: { steps: [] }, signal: ac.signal });
    await adapter.evaluateCounterfactual({ repoId: 'demo-repo', perturbation: { cut: [] }, signal: ac.signal });
    await adapter.evaluateDesignSpace({ repoId: 'demo-repo', signal: ac.signal });
    await adapter.evaluateTemporalDrift({ repoId: 'demo-repo', fromRev: 'abc', signal: ac.signal });

    // Programs CRUD (previously using global fetch!)
    await adapter.programs.list({ repoId: 'demo-repo', signal: ac.signal });
    await adapter.programs.save({ title: 'p1', signal: ac.signal });
    await adapter.programs.replay('prog-1', { rev: 'HEAD', signal: ac.signal });
    await adapter.programs.remove('prog-1', { signal: ac.signal });

    // Investigations CRUD & experiments (previously using global fetch!)
    await adapter.investigations.list({ repoId: 'demo-repo', signal: ac.signal });
    await adapter.investigations.save({ title: 'i1', signal: ac.signal });
    await adapter.investigations.reopen('inv-1', { mode: 'strict', signal: ac.signal });
    await adapter.investigations.compare({ title: 'cmp', arms: [], signal: ac.signal });
    await adapter.investigations.remove('inv-1', { signal: ac.signal });
    await adapter.investigations.listExperiments({ repoId: 'demo-repo', signal: ac.signal });
    await adapter.investigations.replayExperiment('exp-1', { signal: ac.signal });
    await adapter.investigations.removeExperiment('exp-1', { signal: ac.signal });

    // Authenticated mutations & Amnion paths (previously missing fetchImpl + calling undefined getSharedAmnionAdapter!)
    await adapter.createWarRoomSession({ repoId: 'demo-repo', title: 'inc', signal: ac.signal });
    await adapter.postWarRoomEvent({ sessionId: 'wr-1', kind: 'note', signal: ac.signal });
    await adapter.runSandboxSimulation({ repoId: 'demo-repo', scenarioId: 'sc-1', signal: ac.signal });
    await adapter.postControlPlaneDomainAction({ repoId: 'demo-repo', domainId: 'delivery', action: 'check', signal: ac.signal });
    await adapter.refreshSDLCExtension({ repoId: 'demo-repo', extension: 'builtin.local_iac', signal: ac.signal });

    const routing = await adapter.fetchAmnionRouting('demo-repo', { signal: ac.signal });
    assert.equal(routing.effective.harness, 'antigravity');
    const savedRouting = await adapter.saveAmnionRouting({ repo: 'demo-repo', harness: 'claude', model: 'latest', signal: ac.signal });
    assert.equal(savedRouting.effective.harness, 'antigravity');
    const dispatched = await adapter.dispatchAmnionIntent({ repo: 'demo-repo', prompt: 'Check status', signal: ac.signal });
    assert.equal(dispatched.intent.id, 'int_1');
    const prov = await adapter.saveAmnionProviderKey({ provider: 'ollama', base_url: 'http://127.0.0.1:11434/v1', signal: ac.signal });
    assert.equal(prov.configured, true);
    await adapter.listDecapodTodos({ repoId: 'demo-repo', signal: ac.signal });
    await adapter.createDecapodTodo({ repoId: 'demo-repo', title: 'Audit', signal: ac.signal });

    // Verify URL prefixing, repo scoping, session headers, and signal forwarding
    assert.ok(calls.length >= 30, `expected >= 30 recorded fetchImpl calls, got ${calls.length}`);
    for (const c of calls) {
      assert.ok(c.url.startsWith('http://127.0.0.1:4199/api/'), `URL must respect baseUrl prefix: ${c.url}`);
      assert.equal(c.hasSignal, true, `AbortSignal must be forwarded for ${c.method} ${c.url}`);
    }

    const sessionCalls = calls.filter((c) => c.url === 'http://127.0.0.1:4199/api/amnion/v1/session');
    assert.equal(sessionCalls.length, 1, 'session token acquired once and cached via injected fetchImpl');

    for (const pathPart of [
      '/api/amnion/v1/routing',
      '/api/amnion/v1/dispatch',
      '/api/amnion/v1/provider',
      '/api/amnion/v1/todos',
      '/api/sdlc/v1/refresh',
      '/api/v1/warroom/sessions',
      '/api/v1/sandbox/simulate',
      '/api/v1/control-plane/domain/delivery',
    ]) {
      const hit = calls.find((c) => c.url.includes(pathPart));
      assert.ok(hit, `expected call matching ${pathPart}`);
      assert.equal(hit.headers['X-Amnion-Token'], 'sess-tok-injected-1', `expected X-Amnion-Token header on ${pathPart}`);
    }

    const invListCall = calls.find((c) => c.method === 'GET' && c.url.includes('/api/investigations/v1?'));
    assert.ok(invListCall && invListCall.url.includes('repo=demo-repo'), 'investigations.list preserves repo URL scoping');

    const routingGetCall = calls.find((c) => c.method === 'GET' && c.url.includes('/api/amnion/v1/routing'));
    assert.ok(routingGetCall && routingGetCall.url.includes('repo=demo-repo'), 'fetchAmnionRouting preserves repo URL scoping');
  });
});

test('local_http_adapter preserves AbortSignal cancellation across read, reasoning, investigation, and Amnion paths with global fetch forbidden', async () => {
  await withForbiddenGlobalFetch(async () => {
    const fetchImpl = async (_url, init = {}) => {
      if (init.signal?.aborted) {
        throw Object.assign(new Error('Aborted by caller'), { name: 'AbortError' });
      }
      return makeJsonResponse({ token: 'sess-tok-cancel' });
    };

    const adapter = createLocalHttpAdapter({ baseUrl: 'http://127.0.0.1:4199', fetchImpl });
    const aborted = new AbortController();
    aborted.abort('cancelled_by_test');

    await assert.rejects(() => adapter.fetchRepositories({ signal: aborted.signal }), { name: 'AbortError' });
    await assert.rejects(() => adapter.evaluateReasoning({ repoId: 'demo', expr: { op: 'entity', ids: ['a'] }, signal: aborted.signal }), { name: 'AbortError' });
    await assert.rejects(() => adapter.investigations.reopen('inv-1', { signal: aborted.signal }), { name: 'AbortError' });
    await assert.rejects(() => adapter.programs.list({ repoId: 'demo', signal: aborted.signal }), { name: 'AbortError' });
    await assert.rejects(() => adapter.refreshSDLCExtension({ repoId: 'demo', extension: 'builtin.local_iac', signal: aborted.signal }), { name: 'AbortError' });
    await assert.rejects(() => adapter.fetchAmnionRouting('demo', { signal: aborted.signal }), { name: 'AbortError' });
    await assert.rejects(() => adapter.dispatchAmnionIntent({ repo: 'demo', prompt: 'hi', signal: aborted.signal }), { name: 'AbortError' });
    await assert.rejects(() => adapter.saveAmnionProviderKey({ provider: 'ollama', signal: aborted.signal }), { name: 'AbortError' });
  });
});
