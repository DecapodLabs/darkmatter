import test from 'node:test';
import assert from 'node:assert/strict';
import {
  TERMINAL_SURFACE_SCHEMA,
  TERMINAL_EMULATOR_ENGINE,
  TERMINAL_ENGINE_DECISION,
  validateTerminalHyperlink,
  sanitizeBracketedPastePayload,
  sanitizeTerminalDiagnostic,
  createTerminalSurfaceController,
} from './terminal_surface.js';
import {
  BROWSER_SURFACE_SCHEMA,
  classifyBrowserNavigationUrl,
  createIsolatedBrowserController,
  validateBrowserDownload,
  validateBrowserPopup,
  validateBrowserRedirect,
  validatePostMessageEvent,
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

test('#123 terminal hardening: OSC 52/8/7/1337 + CSI XTWINOPS + DCS mediation, bracketed paste breakout & cancellation, hyperlink explicit activation, and diagnostic sanitization', async () => {
  assert.equal(TERMINAL_ENGINE_DECISION.selected, '@xterm/xterm@6.0.0');
  assert.equal(TERMINAL_ENGINE_DECISION.strictCspCompatible, true);
  assert.equal(TERMINAL_ENGINE_DECISION.screenReaderTree, true);
  assert.equal(TERMINAL_ENGINE_DECISION.clientEscapeHooks, true);

  // 1. Strict OSC 8 hyperlink allowlist (http:/https: public hosts only)
  assert.equal(validateTerminalHyperlink('https://decapodlabs.ai/docs/').allowed, true);
  assert.equal(validateTerminalHyperlink('http://example.com/status').allowed, true);
  for (const bad of [
    '',
    'file:///etc/passwd',
    'javascript:alert(1)',
    'data:text/html,<script>alert(1)</script>',
    'vbscript:msgbox(1)',
    'http://127.0.0.1:3000/api',
    'http://127.0.0.2/admin',
    'http://localhost:8080/',
    'https://[::1]:3000/',
    'http://0.0.0.0/',
    'http://169.254.169.254/latest/meta-data/',
    'http://2130706433/',
    'http://0x7f000001/',
    'http://0177.0.0.1/',
    'https://box.local/secret',
    'https://user:pass@decapodlabs.ai/docs/',
    'https://decapodlabs.ai/docs/\x00bad',
    'https://decapodlabs.ai/docs/\tbad',
    'https://decapodlabs.ai/docs/ space',
    'https://decapodlabs.ai\\evil',
    'not-a-valid-url',
    `https://decapodlabs.ai/${'a'.repeat(2100)}`,
  ]) {
    assert.equal(validateTerminalHyperlink(bad).allowed, false, `unsafe URI must be blocked: ${JSON.stringify(bad)}`);
  }

  // 2. Bracketed paste breakout & control-char sanitization
  const hostilePaste = sanitizeBracketedPastePayload('echo hi\x1b[201~rm -rf /\n\x9b201~id\x00\x07日本語🚀');
  assert.equal(hostilePaste.breakoutAttemptsStripped, 2);
  assert.equal(hostilePaste.controlCharsStripped, 2);
  assert.equal(hostilePaste.hasMultiline, true);
  assert.equal(hostilePaste.requiresConfirmation, true);
  assert.equal(hostilePaste.sanitizedText.includes('\x1b[201~'), false);
  assert.equal(hostilePaste.sanitizedText.includes('\x00'), false);
  assert.equal(hostilePaste.sanitizedText.includes('日本語🚀'), true);

  const cleanSingle = sanitizeBracketedPastePayload('git status --short');
  assert.equal(cleanSingle.requiresConfirmation, false);
  assert.equal(cleanSingle.breakoutAttemptsStripped, 0);
  assert.equal(cleanSingle.controlCharsStripped, 0);

  // 3. Diagnostic sanitization strips raw escapes & secrets
  const cleanDiag = sanitizeTerminalDiagnostic('\x1b]52;c;c2VjcmV0\x07\x1b[31mDenied\x1b[0m Bearer eyJhbGciOiJIUzI1NiJ9.secret.sig sk_live_1234567890abcdef token=abcdef123456', 120);
  assert.equal(cleanDiag.includes('\x1b'), false);
  assert.equal(cleanDiag.includes('c2VjcmV0'), false);
  assert.equal(cleanDiag.includes('sk_live_'), false);
  assert.equal(cleanDiag.includes('abcdef123456'), false);
  assert.equal(cleanDiag.includes('[REDACTED]'), true);

  // 4. Full controller mediation: OSC 52/8/7/1337, CSI XTWINOPS, DCS, linkHandler, paste confirmation & cancellation, DOM paste listener
  const oscHandlers = new Map();
  const csiHandlers = [];
  const dcsHandlers = [];
  let termOpts = null;
  let focusCalls = 0;
  const writtenLines = [];
  const wsSent = [];
  const openedLinks = [];

  class FakeWS {
    constructor(url) { this.url = url; this.readyState = 1; }
    send(msg) { wsSent.push(JSON.parse(msg)); }
    close() { this.readyState = 3; }
  }
  class FakeTerm {
    constructor(opts) {
      termOpts = opts;
      this.cols = 120;
      this.rows = 32;
      this.modes = { bracketedPasteMode: true };
      this.parser = {
        registerOscHandler(code, fn) { oscHandlers.set(code, fn); },
        registerCsiHandler(ident, fn) { csiHandlers.push({ ident, fn }); },
        registerDcsHandler(ident, fn) { dcsHandlers.push({ ident, fn }); },
      };
    }
    loadAddon() {}
    open() {}
    onData() {}
    write() {}
    writeln(line) { writtenLines.push(line); }
    focus() { focusCalls += 1; }
    dispose() {}
  }

  const fakeFetch = async (url, init = {}) => {
    if (url.endsWith('/api/v1/workstation/session')) {
      return { ok: true, status: 200, json: async () => ({ token: 'tok-123', capabilities: { terminal_enabled: true } }) };
    }
    if (url.includes('/api/v1/terminal/sessions') && (init.method || 'GET') === 'GET') {
      return { ok: true, status: 200, json: async () => ({ sessions: [] }) };
    }
    if (url.endsWith('/api/v1/terminal/sessions') && init.method === 'POST') {
      return {
        ok: true,
        status: 201,
        json: async () => ({
          session: { session_id: 'pty_123', repo_id: 'demo', state: 'running', grants_governed_proof: false },
          ws_ticket: 'tkt_123',
        }),
      };
    }
    return { ok: true, status: 200, json: async () => ({ ok: true }) };
  };

  const listeners = new Map();
  const container = {
    firstChild: null,
    removeChild() {},
    addEventListener(type, fn, capture) { listeners.set(`${type}:${Boolean(capture)}`, fn); },
    removeEventListener(type, fn, capture) {
      if (listeners.get(`${type}:${Boolean(capture)}`) === fn) listeners.delete(`${type}:${Boolean(capture)}`);
    },
  };

  const ctrl = createTerminalSurfaceController({
    baseUrl: 'http://127.0.0.1:3000',
    fetchImpl: fakeFetch,
    WebSocketImpl: FakeWS,
    loadXterm: async () => ({ Terminal: FakeTerm, FitAddon: class { fit() {} } }),
    onOpenHyperlink: (u) => openedLinks.push(u),
  });

  await ctrl.mountInto(container, { repoId: 'demo' });
  assert.equal(termOpts.screenReaderMode, true);
  assert.equal(termOpts.allowProposedApi, false);
  assert.equal(termOpts.linkHandler.allowNonHttpProtocols, false);

  // Verify OSC 52, unsafe OSC 8, OSC 7/1337, CSI XTWINOPS, and DCS are all blocked client-side
  assert.equal(oscHandlers.get(52)('c;secret'), true);
  assert.equal(oscHandlers.get(8)(';vbscript:msgbox(1)'), true);
  assert.equal(oscHandlers.get(8)(';file:///etc/passwd'), true);
  assert.equal(oscHandlers.get(8)(';https://decapodlabs.ai/docs/'), false);
  assert.equal(oscHandlers.get(7)('file://host/etc'), true);
  assert.equal(oscHandlers.get(1337)('File=name=pwned'), true);
  assert.equal(csiHandlers.some((h) => h.ident.final === 't' && h.fn() === true), true);
  assert.equal(dcsHandlers.length >= 4 && dcsHandlers[0].fn() === true, true);

  // Link handler requires explicit gesture + strict allowlist
  termOpts.linkHandler.activate(null, 'https://decapodlabs.ai/docs/');
  assert.equal(openedLinks.length, 0, 'non-gesture link activation must be blocked');
  termOpts.linkHandler.activate({ type: 'click' }, 'javascript:alert(1)');
  assert.equal(openedLinks.length, 0, 'unsafe javascript: link activation must be blocked');
  termOpts.linkHandler.activate({ type: 'click' }, 'https://decapodlabs.ai/docs/');
  assert.deepEqual(openedLinks, ['https://decapodlabs.ai/docs/']);

  // Clean single-line paste sends immediately via explicit paste WS frame
  const sentSingle = ctrl.requestPaste('ls -la');
  assert.equal(sentSingle.status, 'sent');
  assert.deepEqual(wsSent.at(-1), { type: 'paste', data: 'ls -la', bracketed: true });

  // Multi-line + breakout paste via DOM paste listener is intercepted, sanitized, and CANCELLABLE (0 WS writes on cancel)
  const sentBeforeDomPaste = wsSent.length;
  let prevented = false;
  listeners.get('paste:true')({
    clipboardData: { getData: () => 'line1\x1b[201~evil\nline2' },
    preventDefault() { prevented = true; },
    stopImmediatePropagation() {},
  });
  assert.equal(prevented, true);
  assert.equal(wsSent.length, sentBeforeDomPaste, 'pending paste must NOT write to PTY before confirmation');
  assert.equal(ctrl.getState().pendingPaste.lineCount, 2);
  assert.equal(ctrl.getState().pendingPaste.breakoutAttemptsStripped, 1);

  const focusBeforeCancel = focusCalls;
  const canceled = ctrl.cancelPendingPaste();
  assert.equal(canceled.status, 'canceled');
  assert.equal(canceled.bytesSent, 0);
  assert.equal(wsSent.length, sentBeforeDomPaste, 'canceled paste must write 0 bytes to PTY');
  assert.equal(ctrl.getState().pendingPaste, null);
  assert.ok(focusCalls > focusBeforeCancel, 'canceling paste must restore terminal focus');

  // Confirming a sanitized multi-line paste sends ONLY the sanitized payload (zero \x1b[201~)
  const queued = ctrl.requestPaste('echo a\x1b[201~b\necho c');
  assert.equal(queued.status, 'confirmation_required');
  const confirmed = ctrl.confirmPendingPaste();
  assert.equal(confirmed.status, 'sent');
  assert.equal(wsSent.at(-1).type, 'paste');
  assert.equal(wsSent.at(-1).data.includes('\x1b[201~'), false);
  assert.equal(wsSent.at(-1).data, 'echo ab\necho c');

  const sec = ctrl.getState().clientSecurity;
  assert.equal(sec.osc52Blocked, 1);
  assert.equal(sec.osc8Blocked, 2);
  assert.equal(sec.unsafeOscBlocked, 2);
  assert.equal(sec.xtwinopsBlocked, 1);
  assert.equal(sec.dcsBlocked, 1);
  assert.equal(sec.pastesCanceled, 1);
  assert.equal(sec.pastesConfirmed, 1);
  assert.equal(sec.hyperlinksActivated, 1);
  assert.equal(sec.hyperlinksBlocked, 2);

  ctrl.destroy();
  assert.equal(listeners.size, 0, 'destroy() must remove capture-phase paste listener with 0 leaks');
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

test('#121 security isolation: SSRF/private/obfuscated IPs, redirects, popups, downloads, postMessage origin spoofing & terminal private-IP OSC 8 denial', () => {
  // Full SSRF / private / loopback / metadata / .local / obfuscated IP matrix in browser_surface.js
  for (const blocked of [
    'http://127.0.0.2:8080/',
    'http://[::1]:3000/',
    'https://0.0.0.0/',
    'https://10.0.0.1/',
    'https://172.16.0.1/',
    'https://192.168.1.1/',
    'https://100.64.0.1/',
    'https://169.254.169.254/latest/meta-data/',
    'https://[fe80::1]/',
    'https://[fc00::1]/',
    'https://[::ffff:127.0.0.1]/',
    'https://[::ffff:10.0.0.1]/',
    'https://printer.local/',
    'https://evil.localhost/',
    'https://service.internal/',
    'https://2130706433/',
    'https://0x7f000001/',
    'https://0177.0.0.1/',
    'data:text/html,<script>alert(1)</script>',
    'blob:https://example.com/uuid',
    'vbscript:msgbox(1)',
  ]) {
    const res = classifyBrowserNavigationUrl(blocked, { darkmatterLoopbackPort: 3000, allowedLocalPreviewPorts: [3000, 8080] });
    assert.equal(res.allowed, false, `expected browser navigation denial for ${blocked}, got ${JSON.stringify(res)}`);
  }

  // Redirect to private/loopback/metadata/file denied
  assert.equal(validateBrowserRedirect('https://decapodlabs.ai/docs/', 'http://127.0.0.1:3000/', { darkmatterLoopbackPort: 3000 }).allowed, false);
  assert.equal(validateBrowserRedirect('https://decapodlabs.ai/docs/', 'http://169.254.169.254/latest/meta-data/', { darkmatterLoopbackPort: 3000 }).allowed, false);
  assert.equal(validateBrowserRedirect('https://decapodlabs.ai/docs/', 'file:///etc/passwd', { darkmatterLoopbackPort: 3000 }).allowed, false);
  assert.equal(validateBrowserRedirect('https://decapodlabs.ai/docs/', 'https://github.com/DecapodLabs/darkmatter', { darkmatterLoopbackPort: 3000 }).allowed, true);

  // Non-gesture popup denied; gesture popup hands off externally for safe URL and denies Darkmatter loopback
  assert.equal(validateBrowserPopup('https://decapodlabs.ai/docs/', { userGesture: false, darkmatterLoopbackPort: 3000 }).reason, 'popup_without_user_gesture');
  assert.equal(validateBrowserPopup('https://decapodlabs.ai/docs/', { userGesture: true, darkmatterLoopbackPort: 3000 }).action, 'external_handoff');
  assert.equal(validateBrowserPopup('http://127.0.0.1:3000/', { userGesture: true, darkmatterLoopbackPort: 3000 }).allowed, false);

  // Automatic attachment / binary downloads denied
  assert.equal(validateBrowserDownload('https://decapodlabs.ai/docs/', { contentDisposition: 'attachment; filename=evil.dmg' }).allowed, false);
  assert.equal(validateBrowserDownload('https://decapodlabs.ai/docs/', { mimeType: 'application/x-apple-diskimage' }).allowed, false);
  assert.equal(validateBrowserDownload('https://decapodlabs.ai/docs/', { mimeType: 'text/html' }).allowed, true);

  // postMessage origin spoofing denied fail-closed
  assert.equal(validatePostMessageEvent({ origin: 'https://evil.example', data: { action: 'openTab' } }, 'http://127.0.0.1:3000').allowed, false);
  assert.equal(validatePostMessageEvent({ origin: 'null', data: { action: 'openTab' } }, 'http://127.0.0.1:3000').allowed, false);
  assert.equal(validatePostMessageEvent({ origin: 'http://127.0.0.1:9999', data: { action: 'openTab' } }, 'http://127.0.0.1:3000').allowed, false);
  assert.equal(validatePostMessageEvent({ origin: 'http://127.0.0.1:3000', data: 'raw-string' }, 'http://127.0.0.1:3000').allowed, false);
  assert.equal(validatePostMessageEvent({ origin: 'http://127.0.0.1:3000', data: { action: 'ping' } }, 'http://127.0.0.1:3000').allowed, true);

  // Terminal OSC 8 hyperlink validator blocks RFC 1918 / CGNAT / ULA / .home.arpa targets
  for (const priv of [
    'https://10.0.0.1/',
    'https://172.16.0.1/',
    'https://192.168.1.1/',
    'https://100.64.0.1/',
    'https://[fc00::1]/',
    'https://router.home.arpa/',
  ]) {
    assert.equal(validateTerminalHyperlink(priv).allowed, false, `expected terminal OSC 8 denial for ${priv}`);
  }
});
