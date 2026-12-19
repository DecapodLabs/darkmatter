import test from 'node:test';
import assert from 'node:assert/strict';

import {
  executeAmnionDirective,
  submitDecapodTodoFromAmnion,
} from './workspace_amnion.js';

function makeEstateStore({ repos = [] } = {}) {
  const history = [];
  return {
    model: null,
    repos,
    activeRepoId: '',
    activeRepo: null,
    selectedRecord: null,
    recordAmnionExchange(input, reply) {
      history.push({ input, reply });
    },
    get history() {
      return history;
    },
  };
}

test('#76/#942 All Workspaces voice/text never fails with Workspace Not Loaded', async () => {
  const store = makeEstateStore({
    repos: [
      { id: 'decapod', full_name: 'DecapodLabs/decapod', org: 'DecapodLabs' },
      { id: 'darkmatter', full_name: 'DecapodLabs/darkmatter', org: 'DecapodLabs' },
    ],
  });

  const reply = await executeAmnionDirective(store, 'Coordinate auth tests across decapod and darkmatter');
  assert.equal(reply.ok, true);
  assert.notEqual(reply.intent, 'no_repo');
  assert.notEqual(reply.title, 'Workspace Not Loaded');
  assert.doesNotMatch(String(reply.summary || ''), /Load a repository before issuing spatial directives/i);
  assert.equal(reply.state, 'offline');
  assert.equal(reply.outcome_kind, 'disconnected');
  assert.ok(reply.citations.includes('scope:estate'));
});

test('#76/#942 Empty estate inventory returns honest empty_inventory setup guidance without execution', async () => {
  const store = makeEstateStore({ repos: [] });

  const reply = await executeAmnionDirective(store, 'What repositories do I have?');
  assert.equal(reply.ok, true);
  assert.equal(reply.intent, 'estate_empty_inventory');
  assert.equal(reply.state, 'offline');
  assert.equal(reply.outcome_kind, 'empty_inventory');
  assert.notEqual(reply.title, 'Workspace Not Loaded');

  const todoReply = await submitDecapodTodoFromAmnion(store, 'todo: Create first task');
  assert.equal(todoReply.ok, false);
  assert.equal(todoReply.intent, 'estate_empty_inventory');
  assert.equal(todoReply.outcome_kind, 'empty_inventory');
  assert.notEqual(todoReply.title, 'Workspace Not Loaded');
});

test('#76/#942 Ambiguous estate todo clarifies target repo instead of defaulting to an arbitrary repo', async () => {
  const store = makeEstateStore({
    repos: [
      { id: 'decapod', full_name: 'DecapodLabs/decapod', org: 'DecapodLabs' },
      { id: 'pincher', full_name: 'DecapodLabs/pincher', org: 'DecapodLabs' },
    ],
  });

  const reply = await submitDecapodTodoFromAmnion(store, 'todo: Tighten rate limiting');
  assert.equal(reply.ok, false);
  assert.equal(reply.needsClarification, true);
  assert.equal(reply.state, 'question');
  assert.equal(reply.outcome_kind, 'clarification');
  assert.equal(reply.intent, 'estate_ambiguous_target');
  assert.notEqual(reply.title, 'Workspace Not Loaded');
});
