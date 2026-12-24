import test from 'node:test';
import assert from 'node:assert/strict';

import {
  mountWorkspace,
  buildDarkmatterProCheckoutUrl,
  calculateDarkmatterProEstimate,
  shouldShowLocalProDiscovery,
  DARKMATTER_PRO_ESTIMATE_DISCLOSURE,
} from './workspace_shell.js';
import { createPreviewAdapter } from './preview_adapter.js';

function createMockElement(tagName, ownerDoc) {
  const listeners = new Map();
  const attrs = new Map();
  const children = [];
  let classSet = new Set();
  let ownText = '';
  const el = {
    tagName: String(tagName).toUpperCase(),
    nodeType: 1,
    ownerDocument: ownerDoc,
    parentNode: null,
    children,
    get firstChild() { return children[0] || null; },
    style: { cssText: '', setProperty() {}, removeProperty() {} },
    id: '',
    dataset: new Proxy({}, {
      set(target, prop, value) {
        target[prop] = String(value);
        const attr = 'data-' + String(prop).replace(/[A-Z]/g, (m) => '-' + m.toLowerCase());
        attrs.set(attr, String(value));
        return true;
      },
      get(target, prop) { return target[prop]; },
    }),
    tabIndex: 0,
    width: 800,
    height: 600,
    clientWidth: 800,
    clientHeight: 600,
    value: '',
    type: '',
    href: '',
    target: '',
    rel: '',
    placeholder: '',
    hidden: false,
    disabled: false,
    selected: false,
    open: false,
    isConnected: true,
    get textContent() {
      if (children.length === 0) return ownText;
      return ownText + children.map((c) => c.textContent).join(' ');
    },
    set textContent(v) {
      for (const c of children) c.parentNode = null;
      children.length = 0;
      ownText = String(v ?? '');
    },
    get className() { return [...classSet].join(' '); },
    set className(v) { classSet = new Set(String(v || '').split(/\s+/).filter(Boolean)); },
    closest: () => null,
    contains(node) {
      if (node === el) return true;
      return children.some((c) => c.contains?.(node));
    },
    classList: {
      add: (...cls) => cls.forEach((c) => c && classSet.add(c)),
      remove: (...cls) => cls.forEach((c) => classSet.delete(c)),
      toggle: (c, force) => {
        if (force === undefined) {
          if (classSet.has(c)) { classSet.delete(c); return false; }
          classSet.add(c); return true;
        }
        if (force) classSet.add(c); else classSet.delete(c);
        return Boolean(force);
      },
      contains: (c) => classSet.has(c),
    },
    setAttribute(k, v) {
      attrs.set(k, String(v));
      if (k === 'class') el.className = String(v);
      if (k === 'id') el.id = String(v);
    },
    getAttribute(k) {
      if (k === 'class') return el.className;
      if (k === 'id') return el.id;
      return attrs.has(k) ? attrs.get(k) : null;
    },
    removeAttribute(k) { attrs.delete(k); },
    appendChild(child) {
      if (!child) return child;
      if (child.parentNode && child.parentNode !== el) child.parentNode.removeChild?.(child);
      child.parentNode = el;
      children.push(child);
      return child;
    },
    append(...nodes) {
      for (const n of nodes) if (n && typeof n === 'object') el.appendChild(n);
    },
    removeChild(child) {
      const idx = children.indexOf(child);
      if (idx >= 0) { children.splice(idx, 1); child.parentNode = null; }
      return child;
    },
    remove() { if (el.parentNode) el.parentNode.removeChild(el); },
    replaceChildren(...next) {
      for (const c of children) c.parentNode = null;
      children.length = 0;
      ownText = '';
      for (const c of next) el.appendChild(c);
    },
    addEventListener(type, fn) {
      if (!listeners.has(type)) listeners.set(type, new Set());
      listeners.get(type).add(fn);
    },
    removeEventListener(type, fn) { listeners.get(type)?.delete(fn); },
    dispatchEvent(ev) {
      const evt = { preventDefault() {}, stopPropagation() {}, ...ev, target: el };
      for (const fn of [...(listeners.get(evt.type) || [])]) fn(evt);
      return true;
    },
    click() { el.dispatchEvent({ type: 'click' }); },
    focus() { ownerDoc.activeElement = el; },
    getBoundingClientRect() { return { left: 0, top: 0, width: 800, height: 600, right: 800, bottom: 600 }; },
    getContext() {
      return new Proxy({
        canvas: el,
        measureText: (t) => ({ width: String(t || '').length * 7 }),
        createLinearGradient: () => ({ addColorStop() {} }),
        createRadialGradient: () => ({ addColorStop() {} }),
        createImageData: (w, h) => ({ data: new Uint8ClampedArray(Math.max(1, w) * Math.max(1, h) * 4), width: w, height: h }),
      }, {
        get(target, prop) { return prop in target ? target[prop] : () => {}; },
      });
    },
    querySelectorAll(selector) {
      const out = [];
      const matchSingle = (node, part) => {
        const p = part.trim();
        if (!p) return true;
        if (p.startsWith('#')) return node.id === p.slice(1);
        if (p.startsWith('.')) return node.classList.contains(p.slice(1));
        if (p.startsWith('[') && p.endsWith(']')) {
          const inner = p.slice(1, -1);
          const eq = inner.indexOf('=');
          if (eq < 0) return node.getAttribute(inner) !== null;
          const k = inner.slice(0, eq).trim();
          const v = inner.slice(eq + 1).trim().replace(/^["']|["']$/g, '');
          return node.getAttribute(k) === v;
        }
        return node.tagName.toLowerCase() === p.toLowerCase();
      };
      const match = (node) => {
        const tokens = selector.match(/(#[^\s.\[]+|\.[^\s.\[]+|\[[^\]]+\]|^[a-zA-Z0-9_-]+)/g) || [selector];
        return tokens.every((tok) => matchSingle(node, tok));
      };
      const walk = (node) => {
        for (const c of node.children) {
          if (match(c)) out.push(c);
          walk(c);
        }
      };
      walk(el);
      return out;
    },
    querySelector(selector) { return el.querySelectorAll(selector)[0] || null; },
  };
  return el;
}

function createMockEnv() {
  const openedUrls = [];
  const doc = {
    activeElement: null,
    visibilityState: 'visible',
    documentElement: null,
    body: null,
    createElement(tag) { return createMockElement(tag, doc); },
    createElementNS(_ns, tag) { return createMockElement(tag, doc); },
    addEventListener() {},
    removeEventListener() {},
    getElementById(id) { return doc.body.querySelector('#' + id); },
  };
  doc.documentElement = createMockElement('html', doc);
  doc.body = createMockElement('body', doc);
  doc.documentElement.appendChild(doc.body);
  const win = {
    document: doc,
    devicePixelRatio: 1,
    innerWidth: 1280,
    innerHeight: 800,
    location: { pathname: '/', search: '', hash: '', href: 'http://127.0.0.1:8787/' },
    history: { replaceState() {} },
    addEventListener() {},
    removeEventListener() {},
    matchMedia: () => ({ matches: false, addEventListener() {}, removeEventListener() {} }),
    requestAnimationFrame: () => 1,
    cancelAnimationFrame() {},
    setTimeout: (fn, ms) => setTimeout(fn, ms),
    clearTimeout: (id) => clearTimeout(id),
    open(url) { openedUrls.push(String(url)); return {}; },
  };
  doc.defaultView = win;
  return { doc, win, openedUrls };
}

test('Settings -> Darkmatter Pro planner preserves input focus on every keystroke, updates live USD estimate, supports purchase-first without repo slug, and suppresses promos after purchase', async () => {
  const { doc, win, openedUrls } = createMockEnv();
  const container = doc.createElement('div');
  doc.body.appendChild(container);

  let statusPayload = {
    available: true,
    authenticated: false,
    repo_backend: 'local',
    repo_backend_is_cloud: false,
    detected_repo: '',
    enrolled_repos: [],
    detected_repo_enrolled: false,
  };

  const prevRAF = globalThis.requestAnimationFrame;
  const prevCAF = globalThis.cancelAnimationFrame;
  globalThis.requestAnimationFrame = () => 1;
  globalThis.cancelAnimationFrame = () => {};

  const preview = createPreviewAdapter();
  const adapter = {
    ...preview,
    surface: 'local_desktop',
    getCapabilities: () => ({
      surface: 'local_desktop',
      airGapEnforced: false,
      priorPurchaser: false,
      promotionalSuppressed: false,
    }),
    fetchHealth: async () => ({ status: 'ok', air_gap_enforced: false, remote_view_enabled: false }),
    fetchCloudStatus: async () => statusPayload,
  };

  const ws = mountWorkspace({
    rootEl: container,
    adapter,
    doc,
    win,
  });

  try {
    // Initially discovery pill is shown on free local workspace
    const pill = container.querySelector('#dm-pro-discovery-pill');
    assert.ok(pill);
    assert.equal(pill.classList.contains('hidden'), false, 'discovery pill visible for unpaid local user');

    // Open Settings -> Darkmatter Pro & Billing
    ws.openSettings(true, 'billing');

    const repoInput = container.querySelector('[data-pro-input="repository"]');
    const contribInput = container.querySelector('[data-pro-input="contributors"]');
    const obsInput = container.querySelector('[data-pro-input="observers"]');
    const cadenceSelect = container.querySelector('[data-pro-input="cadence"]');
    const checkoutBtn = container.querySelector('[data-pro-action="checkout"]');
    const estimateTotal = container.querySelector('[data-pro-estimate-total="true"]');
    const estimateSavings = container.querySelector('[data-pro-estimate-savings="true"]');
    const disclosure = container.querySelector('[data-pro-estimate-disclosure="true"]');
    const seatErr = container.querySelector('[data-pro-error="seat-plan"]');
    const pricingLink = container.querySelector('[data-pro-link="pricing"]');
    const procurementLink = container.querySelector('[data-pro-link="procurement"]');

    assert.ok(repoInput && contribInput && obsInput && cadenceSelect && checkoutBtn);
    assert.equal(disclosure.textContent, DARKMATTER_PRO_ESTIMATE_DISCLOSURE);
    assert.equal(pricingLink.href, 'https://decapodlabs.ai/pricing/');
    assert.equal(procurementLink.href, 'https://decapodlabs.ai/trust/#procurement');

    // Purchase-first: checkout is enabled even when repo input is empty!
    assert.equal(repoInput.value, '');
    assert.equal(checkoutBtn.disabled, false, 'purchase-first checkout must stay enabled without repo slug');
    assert.equal(estimateTotal.textContent, 'Estimated subtotal: $50/mo');

    // Focus repoInput and type character-by-character -> focus MUST NOT be lost!
    repoInput.focus();
    for (const partial of ['e', 'ex', 'example-org/', 'example-org/sample-repo']) {
      repoInput.value = partial;
      repoInput.dispatchEvent({ type: 'input' });
      assert.equal(doc.activeElement, repoInput, `focus must remain on repoInput while typing "${partial}"`);
      assert.equal(container.querySelector('[data-pro-input="repository"]'), repoInput, 'repoInput DOM node must not be replaced');
    }
    assert.equal(seatErr.hidden, true);
    assert.equal(checkoutBtn.disabled, false);

    // Typing path traversal shows inline error and disables checkout without losing focus
    repoInput.value = '../escape';
    repoInput.dispatchEvent({ type: 'input' });
    assert.equal(doc.activeElement, repoInput, 'focus preserved on validation error');
    assert.equal(seatErr.hidden, false);
    assert.equal(checkoutBtn.disabled, true);

    // Clearing repoInput restores purchase-first valid state without losing focus
    repoInput.value = '';
    repoInput.dispatchEvent({ type: 'input' });
    assert.equal(doc.activeElement, repoInput);
    assert.equal(seatErr.hidden, true);
    assert.equal(checkoutBtn.disabled, false);

    // Focus contributors input and change to 2 -> live estimate updates in-place without focus loss
    contribInput.focus();
    contribInput.value = '2';
    contribInput.dispatchEvent({ type: 'input' });
    assert.equal(doc.activeElement, contribInput, 'focus preserved on contributors input');
    assert.equal(container.querySelector('[data-pro-input="contributors"]'), contribInput);
    assert.equal(estimateTotal.textContent, 'Estimated subtotal: $100/mo');

    // Focus observers input and change to 1 -> live estimate updates in-place without focus loss
    obsInput.focus();
    obsInput.value = '1';
    obsInput.dispatchEvent({ type: 'input' });
    assert.equal(doc.activeElement, obsInput, 'focus preserved on observers input');
    assert.equal(container.querySelector('[data-pro-input="observers"]'), obsInput);
    assert.equal(estimateTotal.textContent, 'Estimated subtotal: $120/mo');

    // Switch cadence to year -> updates to annual subtotal + 8% savings in-place
    cadenceSelect.focus();
    cadenceSelect.value = 'year';
    cadenceSelect.dispatchEvent({ type: 'change' });
    assert.equal(doc.activeElement, cadenceSelect, 'focus preserved on cadence select');
    assert.equal(estimateTotal.textContent, 'Estimated subtotal: $1,324.80/yr');
    assert.match(estimateSavings.textContent, /Includes 8% annual savings \(\$115\.20\/yr|save \$115\.20\/yr/);

    // Clicking checkout without repo slug opens exact purchase-first URL
    checkoutBtn.click();
    await new Promise((r) => setTimeout(r, 10));
    assert.equal(openedUrls.length, 1);
    assert.equal(
      openedUrls[0],
      'https://decapodlabs.ai/darkmatter/?intent=onboard&purchase_contract=darkmatter_pro&seats=2&observers=1&billing=year&source=desktop'
    );

    // After status reports prior_purchaser / promotional_suppressed, discovery pill hides permanently!
    statusPayload = {
      available: true,
      authenticated: true,
      account: 'octocat',
      repo_backend: 'local',
      repo_backend_is_cloud: false,
      detected_repo: 'example-org/sample-repo',
      enrolled_repos: [],
      detected_repo_enrolled: false,
      prior_purchaser: true,
      promotional_suppressed: true,
    };
    const refreshBtn = container.querySelector('[data-pro-action="refresh-status"]');
    assert.ok(refreshBtn);
    refreshBtn.click();
    await new Promise((r) => setTimeout(r, 20));

    assert.equal(pill.classList.contains('hidden'), true, 'discovery pill must stay hidden for prior purchasers / suppressed promos');
    assert.equal(
      shouldShowLocalProDiscovery({ surface: 'local_desktop', repoBackend: 'local', priorPurchaser: true }),
      false
    );
    assert.equal(
      shouldShowLocalProDiscovery({ surface: 'local_desktop', repoBackend: 'local', promotionalSuppressed: true }),
      false
    );
    assert.equal(
      buildDarkmatterProCheckoutUrl({ seats: 1, observers: 0, billing: 'month' }),
      'https://decapodlabs.ai/darkmatter/?intent=onboard&purchase_contract=darkmatter_pro&seats=1&observers=0&billing=month&source=desktop'
    );
    assert.equal(calculateDarkmatterProEstimate({ seats: 1, observers: 0, billing: 'year' }).formattedSubtotal, '$552/yr');
  } finally {
    ws.destroy?.();
    if (prevRAF === undefined) delete globalThis.requestAnimationFrame;
    else globalThis.requestAnimationFrame = prevRAF;
    if (prevCAF === undefined) delete globalThis.cancelAnimationFrame;
    else globalThis.cancelAnimationFrame = prevCAF;
  }
});
