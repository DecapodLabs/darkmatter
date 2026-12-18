import assert from 'node:assert/strict';
import test from 'node:test';
import { createLocalTeamSharing } from './renderer.js';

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

test('only one online activation carries the fixed public feature and blocks duplicate activation', () => {
  const body = new Node('body');
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) });
  const link = body.find(node => node.id === 'dm-team-sharing-online');
  assert.equal(link.href, expectedURL);
  assert.equal(link.target, '_blank');
  assert.equal(link.rel, 'noopener noreferrer');
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
  disclosure.open(new Node('button'));
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), true);
  assert.equal(link.dispatchEvent(new Event('click', { cancelable: true })), false);
});

test('paid-feature information stays inside Learn more and resets closed on every local opening', () => {
  const body = new Node('body');
  const disclosure = createLocalTeamSharing({ body, createElement: tag => new Node(tag) });
  const dialog = body.find(node => node.id === 'dm-local-team-sharing');
  const details = body.find(node => node.tag === 'details');
  const paidDetail = details.find(node => node.id === 'dm-team-sharing-paid-detail');
  assert.equal(paidDetail.textContent, 'Online team sharing is a paid feature.');
  assert.equal(dialog.children.some(node => node.textContent.includes('paid feature')), false);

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
