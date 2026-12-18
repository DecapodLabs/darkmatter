import test from 'node:test';
import assert from 'node:assert/strict';

import {
  AMNION_CONTEXT_ENVELOPE_SCHEMA,
  classifyAmnionDirectiveBoundary,
  buildAmnionInvestigationEnvelope,
  parseTodoDirective,
  executeAmnionDirective,
  submitDecapodTodoFromAmnion,
} from './workspace_amnion.js';
import { WorkspaceStore } from './workspace_substrate.js';
import { WORKSPACE_SHELL_CONTRACT } from './workspace_shell.js';
import { createPreviewAdapter } from './preview_adapter.js';

test('Amnion directive boundary separates local action, inference, and governed mutation fail-closed', () => {
  const mut = classifyAmnionDirectiveBoundary({ directive: 'merge pr', hostRuntimeAvailable: true, providerAuthorized: true, requiresGovernedMutation: true });
  assert.equal(mut.boundary, 'governed_mutation');
  assert.equal(mut.admitted, false);
  assert.equal(mut.status, 'requires_decapod_authority');

  const unavail = classifyAmnionDirectiveBoundary({ directive: 'explain scc', hostRuntimeAvailable: false, providerAuthorized: true });
  assert.equal(unavail.admitted, false);
  assert.equal(unavail.status, 'runtime_unavailable');

  const unauth = classifyAmnionDirectiveBoundary({ directive: 'explain scc', hostRuntimeAvailable: true, providerAuthorized: false });
  assert.equal(unauth.admitted, false);
  assert.equal(unauth.status, 'authorization_expired');

  const local = classifyAmnionDirectiveBoundary({ directive: '/slice scc', hostRuntimeAvailable: true, providerAuthorized: true });
  assert.equal(local.boundary, 'local_deterministic_action');
  assert.equal(local.admitted, true);
});

test('Amnion investigation envelope preserves exact repo, revision, evidence refs, and read-only authority', () => {
  const env = buildAmnionInvestigationEnvelope({
    repository: 'DecapodLabs/darkmatter',
    revisionSha: 'db31c767',
    sliceExpression: 'scc(internal/scene)',
    paneRepresentation: 'matrix',
    evidenceRefs: ['repo:DecapodLabs/darkmatter', 'rev:db31c767'],
    providerId: 'amnion.local',
    runtimeStatus: 'connected',
  });
  assert.equal(env.schema, AMNION_CONTEXT_ENVELOPE_SCHEMA);
  assert.equal(env.repository, 'DecapodLabs/darkmatter');
  assert.equal(env.revision_sha, 'db31c767');
  assert.deepEqual(env.evidence_refs, ['repo:DecapodLabs/darkmatter', 'rev:db31c767']);
  assert.equal(env.governance_authority, 'read_only_observation');
});

test('Amnion investigation envelope rejects malformed evidence refs before string coercion', () => {
  const env = buildAmnionInvestigationEnvelope({
    repository: 'DecapodLabs/darkmatter',
    revisionSha: 'db31c767',
    evidenceRefs: [null, false, {}, ' ', 'receipt:valid_1', { ref: 'receipt:typed_2', kind: 'proof_receipt' }],
  });
  assert.deepEqual(env.evidence_refs, ['receipt:valid_1', 'receipt:typed_2']);
  assert.equal(env.rejected_evidence_count, 4);
  assert.equal(env.governance_authority, 'read_only_observation');
});

test('parseTodoDirective recognizes natural todo prefixes and optional priority tags', () => {
  assert.deepEqual(parseTodoDirective('todo: Fix cache invalidation'), {
    title: 'Fix cache invalidation',
    priority: 'medium',
    raw: 'todo: Fix cache invalidation',
  });
  assert.deepEqual(parseTodoDirective('queue todo [high] Harden loopback check'), {
    title: 'Harden loopback check',
    priority: 'high',
    raw: 'queue todo [high] Harden loopback check',
  });
  assert.deepEqual(parseTodoDirective('add todo: Document new bridge route'), {
    title: 'Document new bridge route',
    priority: 'medium',
    raw: 'add todo: Document new bridge route',
  });
  assert.deepEqual(parseTodoDirective('create todo (critical) Prevent silent fallback'), {
    title: 'Prevent silent fallback',
    priority: 'critical',
    raw: 'create todo (critical) Prevent silent fallback',
  });
  assert.equal(parseTodoDirective('Isolate SCC cycles'), null);
});

test('executeAmnionDirective queues Decapod todo with spatial selection context locally and refuses truthfully in read-only mode', async () => {
  const capturedPayloads = [];
  const recorded = [];
  const baseStore = {
    repoKey: 'darkmatter',
    activePaneId: 'pane_1',
    model: {
      repository: 'darkmatter',
      repoKey: 'darkmatter',
      headSha: '75427a7fac60e895b5ae9c01a8f27393e9e34b86',
      headShort: '75427a7f',
      components: [],
      edges: [],
      sccs: [],
      sdpViolations: [],
      overlay: { bindings: [] },
    },
    selectedRecord: {
      primitive_kind: 'component_node',
      primitive_id: 'comp:internal/amnionbridge',
      title: 'internal/amnionbridge',
      metadata: { shortId: 'internal/amnionbridge', filePath: 'internal/amnionbridge/todos.go' },
      revision_clock: { source_rev: '75427a7fac60e895b5ae9c01a8f27393e9e34b86' },
    },
    getActivePane() { return { paneId: 'pane_1', representation: 'mesh', sliceId: 'slice_repo' }; },
    getActiveSlice() { return { id: 'slice_repo', expression: 'repo(darkmatter)' }; },
    recordAmnionExchange(input, reply) { recorded.push({ input, reply }); },
  };


  const localStore = {
    ...baseStore,
    canAuthorDecapodTodos() { return true; },
    async createDecapodTodo(payload) {
      capturedPayloads.push(payload);
      return {
        ok: true,
        id: 'todo_ws_235',
        title: payload.title,
        backend: { elected: 'cloud', label: 'Decapod Cloud', is_cloud: true },
        agent_prompt: `Work on Decapod todo todo_ws_235: ${payload.title}`,
        handoff_command: 'decapod todo show todo_ws_235',
      };
    },
  };

  const reply = await executeAmnionDirective(localStore, 'queue todo [high] Add bridge todo tests');
  assert.equal(reply.ok, true);
  assert.equal(reply.intent, 'decapod_todo_created');
  assert.equal(reply.data.id, 'todo_ws_235');
  assert.equal(reply.data.agent_prompt, 'Work on Decapod todo todo_ws_235: Add bridge todo tests');
  assert.equal(capturedPayloads.length, 1);
  assert.equal(capturedPayloads[0].priority, 'high');
  assert.equal(capturedPayloads[0].selection_context.component_id, 'internal/amnionbridge');
  assert.equal(capturedPayloads[0].selection_context.file_path, 'internal/amnionbridge/todos.go');
  assert.equal(capturedPayloads[0].selection_context.accepted_rev, '75427a7fac60e895b5ae9c01a8f27393e9e34b86');


  const directReply = await submitDecapodTodoFromAmnion(localStore, 'Tighten CSP header assertions');
  assert.equal(directReply.ok, true);
  assert.equal(capturedPayloads[1].title, 'Tighten CSP header assertions');


  const previewStore = {
    ...baseStore,
    canAuthorDecapodTodos() { return false; },
    _adapterMethod() { return null; },
  };
  const refused = await executeAmnionDirective(previewStore, 'todo: Should not write in hosted preview');
  assert.equal(refused.ok, false);
  assert.equal(refused.intent, 'decapod_todo_unavailable');
  assert.match(refused.summary, /Hosted and read-only preview surfaces cannot write tasks/);
});

test('WorkspaceStore and WORKSPACE_SHELL_CONTRACT expose Decapod todo authoring only when local adapter provides it', async () => {
  assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes('createDecapodTodo'));
  assert.ok(WORKSPACE_SHELL_CONTRACT.optional_adapter_methods.includes('listDecapodTodos'));

  const previewStore = new WorkspaceStore({ adapter: createPreviewAdapter() });
  assert.equal(previewStore.canAuthorDecapodTodos(), false);
  const previewCap = previewStore.getCapabilityDisclosure().capabilities.find((c) => c.id === 'decapod_todos');
  assert.equal(previewCap?.available, false);
  const previewErr = await previewStore.createDecapodTodo({ title: 'Should be rejected' });
  assert.equal(previewErr.capability_unavailable, true);

  const localAdapter = {
    ...createPreviewAdapter(),
    surface: 'local_desktop',
    localExecutionAvailable: true,
    async listDecapodTodos() { return { ok: true, todos: [] }; },
    async createDecapodTodo(p) { return { ok: true, id: 'todo_local_99', title: p.title }; },
  };
  const localStore = new WorkspaceStore({ adapter: localAdapter });
  assert.equal(localStore.canAuthorDecapodTodos(), true);
  const localCap = localStore.getCapabilityDisclosure().capabilities.find((c) => c.id === 'decapod_todos');
  assert.equal(localCap?.available, true);
});
