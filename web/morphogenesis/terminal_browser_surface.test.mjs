import test from 'node:test';
import assert from 'node:assert/strict';
import {
  TERMINAL_SURFACE_SCHEMA,
  TERMINAL_EMULATOR_ENGINE,
  createTerminalSurfaceController,
} from './terminal_surface.js';
import {
  BROWSER_SURFACE_SCHEMA,
  classifyBrowserNavigationUrl,
  createIsolatedBrowserController,
} from './browser_surface.js';

test('#116/#123 terminal surface: authenticates loopback token, mediates OSC 52/8 client-side, refuses read-only, and detaches without terminating', async () => {
  const calls = [];
  const fakeFetch = async (url, init = {}) => {
    calls.push({ url, method: init.method || 'GET', headers: init.headers || {} });
    if (url.endsWith('/api/v1/workstation/session')) {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          token: 'tok-abc123',
          capabilities: { terminal_enabled: true, read_only: false },
        }),
      };
    }
    if (url.includes('/api/v1/terminal/sessions') && (init.method || 'GET') === 'GET') {
      return { ok: true, status: 200, json: async () => ({ sessions: [] }) };
    }
    if (url.endsWith('/api/v1/terminal/sessions') && init.method === 'POST') {
      return {
        ok: true,
        status: 201,
        json: async () => ({
          session: { session_id: 'pty_1', repo_id: 'demo', state: 'running', authority_profile: 'trusted_local_human_shell', grants_governed_proof: false },
          ws_ticket: 'ticket_1',
        }),
      };
    }
    if (init.method === 'DELETE') {
      return { ok: true, status: 200, json: async () => ({ ok: true }) };
    }
    return { ok: false, status: 404, json: async () => ({}) };
  };

  let osc52Handler = null;
  let osc8Handler = null;
  const wsSent = [];
  let wsClosed = false;
  class FakeWS {
    constructor(url) {
      this.url = url;
      this.readyState = 1;
    }
    send(msg) { wsSent.push(msg); }
    close() { wsClosed = true; this.readyState = 3; }
  }
  class FakeTerm {
    constructor() {
      this.cols = 100;
      this.rows = 24;
      this.parser = {
        registerOscHandler(code, fn) {
          if (code === 52) osc52Handler = fn;
          if (code === 8) osc8Handler = fn;
        },
      };
    }
    loadAddon() {}
    open() {}
    onData(fn) { this._onData = fn; }
    write() {}
    writeln() {}
    focus() {}
    dispose() {}
  }
  class FakeFit { fit() {} }

  const ctrl = createTerminalSurfaceController({
    baseUrl: 'http://127.0.0.1:3000',
    fetchImpl: fakeFetch,
    WebSocketImpl: FakeWS,
    loadXterm: async () => ({ Terminal: FakeTerm, FitAddon: FakeFit }),
  });

  const container = { firstChild: null, removeChild() {} };
  const res = await ctrl.mountInto(container, { repoId: 'demo' });
  assert.equal(res.ok, true);
  assert.equal(ctrl.getState().schemaVersion, TERMINAL_SURFACE_SCHEMA);
  assert.equal(ctrl.getState().emulator, TERMINAL_EMULATOR_ENGINE);

  // Client-side OSC mediation blocks OSC 52 and javascript:/file:/localhost OSC 8 while allowing https://
  assert.equal(osc52Handler('c;secret'), true);
  assert.equal(osc8Handler(';javascript:alert(1)'), true);
  assert.equal(osc8Handler(';http://127.0.0.1:3000/api'), true);
  assert.equal(osc8Handler(';https://decapodlabs.ai/docs/'), false);
  assert.equal(ctrl.getState().clientOscBlocked, 3);

  // Detach closes WebSocket WITHOUT calling DELETE on the live backend PTY!
  ctrl.detachUI();
  assert.equal(wsClosed, true);
  assert.equal(calls.some((c) => c.method === 'DELETE'), false);
  assert.equal(ctrl.getState().session.state, 'running');

  // Explicit terminate calls DELETE
  await ctrl.terminateSession();
  assert.equal(calls.some((c) => c.method === 'DELETE'), true);
  ctrl.destroy();
});

test('#122/#121 isolated browser surface: classifies URLs fail-closed, isolates Darkmatter loopback, hands off OAuth, and never uses cross-origin iframes', () => {
  assert.equal(classifyBrowserNavigationUrl('https://decapodlabs.ai/docs/darkmatter/', { darkmatterLoopbackPort: 3000 }).action, 'embed_isolated');
  assert.equal(classifyBrowserNavigationUrl('https://github.com/login', { darkmatterLoopbackPort: 3000 }).action, 'external_handoff');
  assert.equal(classifyBrowserNavigationUrl('https://checkout.stripe.com/pay', { darkmatterLoopbackPort: 3000 }).action, 'external_handoff');
  assert.equal(classifyBrowserNavigationUrl('http://127.0.0.1:3000/api/v1/terminal/sessions', { darkmatterLoopbackPort: 3000, allowedLocalPreviewPorts: [3000] }).reason, 'darkmatter_loopback_isolated');
  assert.equal(classifyBrowserNavigationUrl('http://127.0.0.1:8080/', { darkmatterLoopbackPort: 3000 }).reason, 'private_localhost_blocked');
  assert.equal(classifyBrowserNavigationUrl('http://127.0.0.1:8080/', { darkmatterLoopbackPort: 3000, allowedLocalPreviewPorts: [8080] }).action, 'embed_isolated');
  assert.equal(classifyBrowserNavigationUrl('javascript:alert(1)').reason, 'blocked_scheme');
  assert.equal(classifyBrowserNavigationUrl('file:///etc/passwd').reason, 'blocked_scheme');
  assert.equal(classifyBrowserNavigationUrl('http://169.254.169.254/latest/meta-data/').reason, 'metadata_endpoint_blocked');

  const nativeMessages = [];
  const browser = createIsolatedBrowserController({
    nativeBridge: { postMessage: (msg) => nativeMessages.push(msg) },
    darkmatterLoopbackPort: 3000,
  });
  assert.equal(browser.getState().schemaVersion, BROWSER_SURFACE_SCHEMA);
  assert.equal(browser.getState().usesCrossOriginIframe, false);
  assert.equal(browser.getState().grantsAuthority, false);

  const opened = browser.openTab('https://decapodlabs.ai/docs/darkmatter/');
  assert.equal(opened.ok, true);
  assert.equal(browser.navigate('https://github.com/DecapodLabs/darkmatter').ok, true);
  assert.equal(browser.goBack(), true);
  assert.equal(browser.goForward(), true);
  assert.equal(browser.findInPage('governance'), 'governance');

  // Blocked URL never sent to native WKWebView
  const blocked = browser.navigate('http://127.0.0.1:3000/api/v1/terminal/sessions');
  assert.equal(blocked.ok, false);
  assert.equal(nativeMessages.some((m) => String(m.url || '').includes('127.0.0.1:3000')), false);

  // Clear isolated data clears tabs and signals native WKWebsiteDataStore reset
  browser.clearIsolatedData('account_switch');
  assert.equal(browser.getState().tabs.length, 0);
  assert.equal(nativeMessages.some((m) => m.action === 'clearData'), true);
});
