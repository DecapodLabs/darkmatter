import assert from 'node:assert/strict';
import test from 'node:test';
import { createLocalTeamSharing } from './renderer.js';
import { createLocalHttpAdapter } from './local_http_adapter.js';

class Node extends EventTarget {
  constructor(tag) {
    super();
    this.tag = tag;
    this.textContent = "";
    this.children = [];
    this.open = false;
    this.attributes = new Map();
  }
  setAttribute(name, value) { this.attributes.set(name, value); }
  removeAttribute(name) { this.attributes.delete(name); delete this[name]; }
  append(...children) { this.children.push(...children); }
  appendChild(child) { this.append(child); }
  focus(options) { this.focusOptions = options; }
  showModal() { this.open = true; }
  close() {
    this.open = false;
    this.dispatchEvent(new Event('close'));
  }
  remove() { this.removed = true; }
  find(predicate) {
    if (predicate(this)) return this;
    return this.children.map(child => child.find(predicate)).find(Boolean);
  }
}

const expectedURL = 'https://decapodlabs.ai/darkmatter/#feature=team-sharing';
const onlineHealth = { status: 'ok', air_gap_enforced: false };
const finishPolicyCheck = () => new Promise(setImmediate);

test('local team sharing is initially closed and restores the active view control on dismissal', () => {
  const body = new Node('body');
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) });
  const dialog = body.find(node => node.id === 'dm-local-team-sharing');
  const title = body.find(node => node.id === 'dm-team-sharing-title');
  const learn = body.find(node => node.id === 'dm-team-sharing-learn');
  assert.equal(dialog.open, false);
  assert.equal(dialog.attributes.get('aria-labelledby'), title.id);
  assert.equal(learn.tag, 'summary');
  assert.ok(body.find(node => node.attributes.has('data-team-sharing-sample')));
  const trigger = new Node('button');
  disclosure.open(trigger);
  assert.equal(dialog.open, true);
  assert.deepEqual(title.focusOptions, { preventScroll: true });
  body.find(node => node.id === 'dm-team-sharing-dismiss').dispatchEvent(new Event('click'));
  assert.equal(dialog.open, false);
  assert.deepEqual(trigger.focusOptions, { preventScroll: true });
  disclosure.destroy();
  assert.equal(dialog.removed, true);
});

test('only one online activation carries the fixed public feature after loopback policy allows it', async () => {
  const body = new Node('body');
  const requests = [];
  const adapter = createLocalHttpAdapter({ fetchImpl: async (path, options) => {
    requests.push({ path, method: options.method || 'GET' });
    return { ok: true, json: async () => onlineHealth };
  } });
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) }, adapter);
  const link = body.find(node => node.id === 'dm-team-sharing-online');
  assert.equal(link.href, undefined);
  assert.equal(link.hidden, true);
  assert.equal(link.target, '_blank');
  assert.equal(link.rel, 'noopener noreferrer');
  assert.deepEqual(requests, []);
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
  disclosure.open(new Node('button'));
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
  await finishPolicyCheck();
  assert.deepEqual(requests, [{ path: '/api/v1/health', method: 'GET' }]);
  assert.equal(link.href, expectedURL);
  assert.equal(link.hidden, false);
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), true);
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
});

test('restricted and unavailable local network policy leave the example available', async () => {
  for (const response of [
    async () => ({ status: 'ok', air_gap_enforced: true }),
    async () => ({ ...onlineHealth, remote_view_enabled: true }),
    async () => ({ status: 'ok' }),
    async () => { throw new Error('Health unavailable'); },
  ]) {
    const body = new Node('body');
    const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) }, {
      getTeamSharingInformationURL: () => expectedURL,
      fetchHealth: response,
    });
    disclosure.open(new Node('button'));
    await finishPolicyCheck();
    const link = body.find(node => node.id === 'dm-team-sharing-online');
    assert.equal(link.hidden, true);
    assert.equal(link.href, undefined);
    assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
    assert.ok(body.find(node => node.attributes.has('data-team-sharing-sample')));
  }
});

test('a late policy response cannot enable a subsequently opened disclosure', async () => {
  const body = new Node('body');
  const pending = [];
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) }, {
    getTeamSharingInformationURL: () => expectedURL,
    fetchHealth: ({ signal }) => new Promise(resolve => pending.push({ signal, resolve })),
  });
  const dialog = body.find(node => node.id === 'dm-local-team-sharing');
  const link = body.find(node => node.id === 'dm-team-sharing-online');
  disclosure.open(new Node('button'));
  dialog.close();
  assert.equal(pending[0].signal.aborted, true);
  disclosure.open(new Node('button'));
  pending[0].resolve(onlineHealth);
  await finishPolicyCheck();
  assert.equal(link.hidden, true);
  assert.equal(link.href, undefined);
  pending[1].resolve(onlineHealth);
  await finishPolicyCheck();
  assert.equal(link.hidden, false);
  assert.equal(link.href, expectedURL);
});

test('paid-feature information stays inside Learn more and resets closed on every local opening', () => {
  const body = new Node('body');
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) });
  const dialog = body.find(node => node.id === 'dm-local-team-sharing');
  const details = body.find(node => node.tag === 'details');
  const paidDetail = details.find(node => node.id === 'dm-team-sharing-paid-detail');
  assert.equal(paidDetail.textContent, 'Personal work is free. With Darkmatter Pro, you pay for access to your team’s hosted workspace.');
  assert.equal(dialog.children.some(node => node.textContent.includes('Darkmatter Pro')), false);

  const trigger = new Node('button');
  disclosure.open(trigger);
  assert.equal(details.open, false);
  details.open = true;
  dialog.close();
  disclosure.open(trigger);
  assert.equal(details.open, false);
});

test('loading prevents the disclosure and the active workspace theme scopes the dialog', () => {
  const body = new Node('body');
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) });
  const dialog = body.find(node => node.id === 'dm-local-team-sharing');
  const trigger = new Node('button');
  let loading = true;
  trigger.closest = () => ({
    querySelector: () => loading ? {} : null,
    getAttribute: () => 'light',
  });
  disclosure.open(trigger);
  assert.equal(dialog.open, false);
  loading = false;
  disclosure.open(trigger);
  assert.equal(dialog.open, true);
  assert.equal(dialog.attributes.get('data-theme'), 'light');
});

test('the local sample remains available when the host does not offer outbound navigation', () => {
  for (const adapter of [undefined, { getTeamSharingInformationURL: () => null }]) {
    const body = new Node('body');
    const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) }, adapter);
    disclosure.open(new Node('button'));
    assert.ok(body.find(node => node.attributes.has('data-team-sharing-sample')));
    assert.equal(body.find(node => node.id === 'dm-team-sharing-online'), undefined);
  }
});
