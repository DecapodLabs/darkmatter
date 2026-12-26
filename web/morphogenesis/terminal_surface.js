export const TERMINAL_SURFACE_SCHEMA = 'darkmatter.terminal_surface.v1';
export const TERMINAL_EMULATOR_ENGINE = '@xterm/xterm@6.0.0';
export const WORKSTATION_TOKEN_HEADER = 'X-Darkmatter-Workstation-Token';

export const TERMINAL_ENGINE_DECISION = Object.freeze({
  selected: '@xterm/xterm@6.0.0',
  fitAddon: '@xterm/addon-fit@0.11.0',
  deferred: Object.freeze(['ghostty-web@0.4.0', 'libghostty-vt']),
  strictCspCompatible: true,
  screenReaderTree: true,
  clientEscapeHooks: true,
  offlineVendored: true,
});

const TERMINAL_MAX_HYPERLINK_LEN = 2048;
const TERMINAL_DEFAULT_DIAG_MAX_LEN = 160;
const TERMINAL_PASTE_CONFIRM_BYTE_LIMIT = 4096;
const BLOCKED_PRIVILEGED_OSC_CODES = Object.freeze([6, 7, 9, 21, 50, 777, 1337]);

const DIAG_ANSI_STRIP_RE = /(?:\x1b(?:\][^\x07\x1b\r\n]*(?:\x07|\x1b\\)?|\[[0-?]*[ -/]*[@-~]?|[P_^X][^\x1b\r\n]*(?:\x1b\\)?|[@-Z\\-_])|(?:\u009d)[^\x07\u009c\r\n]*(?:\u009c|\x07)?|(?:\u009b)[0-?]*[ -/]*[@-~]?|[\u0090\u0098\u009e\u009f][^\u009c\r\n]*(?:\u009c)?)/g;
const DIAG_SECRET_REDACT_RE = /\b(?:bearer\s+[A-Za-z0-9._~+/=-]{8,}|(?:sk|nvapi|ghp|gho|ghu|ghs|ghr|xoxb|xoxp)[_-][A-Za-z0-9_-]{8,}|(?:token|ticket|api[_-]?key|secret|password)\s*[=:]\s*[^\s,;'"&]{6,})/gi;
const PASTE_BREAKOUT_RE = /(?:\x1b\[20[01]~|\u009b20[01]~)/g;

function hasTerminalControlChar(text) {
  const s = String(text ?? '');
  for (let i = 0; i < s.length; i += 1) {
    const code = s.charCodeAt(i);
    if (code < 0x20 || code === 0x7f || (code >= 0x80 && code <= 0x9f)) {
      return true;
    }
  }
  return false;
}

function isObfuscatedHostLiteral(host) {
  if (/^(?:0x[0-9a-f]+|\d+)$/i.test(host)) return true;
  const parts = host.split('.');
  if (parts.length >= 2 && parts.length <= 4) {
    const allNum = parts.every((p) => /^(?:0x[0-9a-f]+|\d+)$/i.test(p));
    if (allNum) {
      const hasHexOrOctal = parts.some((p) => /^0x/i.test(p) || (p.length > 1 && p.startsWith('0')));
      if (hasHexOrOctal || parts.length !== 4) return true;
    }
  }
  return false;
}

/**
 * Strict fail-closed validator for OSC 8 terminal hyperlinks (#121/#123).
 * Allows only http:/https: public destinations with zero control characters,
 * zero embedded credentials, and zero loopback/local/metadata targets.
 */
export function validateTerminalHyperlink(rawUrl) {
  const raw = String(rawUrl ?? '');
  if (!raw) {
    return Object.freeze({ allowed: false, url: '', reason: 'empty_uri' });
  }
  if (raw.length > TERMINAL_MAX_HYPERLINK_LEN) {
    return Object.freeze({ allowed: false, url: '', reason: 'uri_too_long' });
  }
  if (hasTerminalControlChar(raw) || /\s/.test(raw) || raw.includes('\\')) {
    return Object.freeze({ allowed: false, url: '', reason: 'control_or_whitespace_char' });
  }
  let parsed;
  try {
    parsed = new URL(raw);
  } catch {
    return Object.freeze({ allowed: false, url: '', reason: 'malformed_uri' });
  }
  const proto = String(parsed.protocol || '').toLowerCase();
  if (proto !== 'https:' && proto !== 'http:') {
    return Object.freeze({ allowed: false, url: '', reason: 'disallowed_scheme' });
  }
  if (parsed.username || parsed.password) {
    return Object.freeze({ allowed: false, url: '', reason: 'userinfo_forbidden' });
  }
  const rawHost = String(parsed.hostname || '').toLowerCase().replace(/^\[|\]$/g, '');
  if (!rawHost) {
    return Object.freeze({ allowed: false, url: '', reason: 'missing_host' });
  }
  if (
    rawHost === 'localhost' ||
    rawHost.endsWith('.localhost') ||
    rawHost.endsWith('.local') ||
    rawHost.endsWith('.internal') ||
    rawHost.endsWith('.home.arpa') ||
    rawHost.endsWith('.') ||
    rawHost === '0.0.0.0' ||
    rawHost === '::' ||
    rawHost === '::1' ||
    rawHost === '0:0:0:0:0:0:0:1' ||
    rawHost.startsWith('127.') ||
    rawHost.startsWith('10.') ||
    rawHost.startsWith('192.168.') ||
    /^172\.(?:1[6-9]|2\d|3[01])\./.test(rawHost) ||
    /^100\.(?:6[4-9]|[7-9]\d|1[01]\d|12[0-7])\./.test(rawHost) ||
    rawHost.startsWith('169.254.') ||
    rawHost.startsWith('::ffff:127.') ||
    rawHost.startsWith('::ffff:7f') ||
    rawHost.startsWith('::ffff:10.') ||
    rawHost.startsWith('::ffff:192.168.') ||
    rawHost.startsWith('::ffff:169.254.') ||
    /^::ffff:(?:0a|a9fe|c0a8|ac1[0-9a-f])/i.test(rawHost) ||
    /^fe[89ab]/i.test(rawHost) ||
    /^f[cd]/i.test(rawHost) ||
    isObfuscatedHostLiteral(rawHost)
  ) {
    return Object.freeze({ allowed: false, url: '', reason: 'loopback_or_local_blocked' });
  }
  return Object.freeze({ allowed: true, url: parsed.href, reason: 'ok' });
}

/**
 * Strips raw ANSI/OSC/CSI/DCS/APC/PM control sequences and redacts secrets/tokens
 * before rendering terminal diagnostics or error banners (#123).
 */
export function sanitizeTerminalDiagnostic(rawText, maxLen = TERMINAL_DEFAULT_DIAG_MAX_LEN) {
  const limit = Number.isFinite(Number(maxLen)) && Number(maxLen) > 0 ? Number(maxLen) : TERMINAL_DEFAULT_DIAG_MAX_LEN;
  let cleaned = String(rawText ?? '').replace(DIAG_ANSI_STRIP_RE, '');
  cleaned = cleaned.replace(DIAG_SECRET_REDACT_RE, '[REDACTED]');
  let out = '';
  let prevSpace = false;
  for (let i = 0; i < cleaned.length; i += 1) {
    const ch = cleaned[i];
    const code = cleaned.charCodeAt(i);
    if (ch === '\r' || ch === '\n' || ch === '\t' || ch === ' ') {
      if (out.length > 0 && !prevSpace) {
        out += ' ';
        prevSpace = true;
      }
      continue;
    }
    if (code < 0x20 || code === 0x7f || (code >= 0x80 && code <= 0x9f)) {
      continue;
    }
    out += ch;
    prevSpace = false;
  }
  out = out.trim();
  if (out.length <= limit) return out;
  if (limit <= 3) return out.slice(0, limit);
  return `${out.slice(0, limit - 3)}...`;
}

/**
 * Sanitizes clipboard paste payloads for safe bracketed paste delivery (#123):
 * - Neutralizes embedded bracketed paste breakout markers (\x1b[201~, \x1b[200~, \x9b201~)
 * - Strips dangerous C0/C1/ESC control bytes while preserving tabs, newlines, and UTF-8 graphemes
 * - Flags multi-line, breakout-bearing, control-bearing, or oversized pastes for explicit confirmation/cancellation
 */
export function sanitizeBracketedPastePayload(rawText, {
  stripControlChars = true,
  maxSafeInlineBytes = TERMINAL_PASTE_CONFIRM_BYTE_LIMIT,
} = {}) {
  const original = String(rawText ?? '');
  let breakoutAttemptsStripped = 0;
  const withoutBreakouts = original.replace(PASTE_BREAKOUT_RE, () => {
    breakoutAttemptsStripped += 1;
    return '';
  });

  let controlCharsStripped = 0;
  let sanitizedText = '';
  if (stripControlChars) {
    for (let i = 0; i < withoutBreakouts.length; i += 1) {
      const ch = withoutBreakouts[i];
      const code = withoutBreakouts.charCodeAt(i);
      if (ch === '\t' || ch === '\n' || ch === '\r' || (code >= 0x20 && code !== 0x7f && !(code >= 0x80 && code <= 0x9f))) {
        sanitizedText += ch;
      } else {
        controlCharsStripped += 1;
      }
    }
  } else {
    sanitizedText = withoutBreakouts;
  }

  const normalizedLines = sanitizedText.replace(/\r\n/g, '\n').replace(/\r/g, '\n');
  const lineCount = normalizedLines.length === 0 ? 0 : normalizedLines.split('\n').length;
  const hasMultiline = lineCount > 1 || /[\r\n]/.test(sanitizedText);
  const byteLength = new TextEncoder().encode(sanitizedText).length;
  const oversized = byteLength > maxSafeInlineBytes;
  const warnings = [];
  if (breakoutAttemptsStripped > 0) warnings.push('bracketed_paste_breakout_stripped');
  if (controlCharsStripped > 0) warnings.push('control_characters_stripped');
  if (hasMultiline) warnings.push('multiline_paste_confirmation');
  if (oversized) warnings.push('large_paste_confirmation');
  const requiresConfirmation = warnings.length > 0;

  return Object.freeze({
    sanitizedText,
    originalLength: original.length,
    sanitizedLength: sanitizedText.length,
    byteLength,
    lineCount,
    hasMultiline,
    breakoutAttemptsStripped,
    controlCharsStripped,
    oversized,
    requiresConfirmation,
    warnings: Object.freeze(warnings),
    sanitizedPreview: sanitizeTerminalDiagnostic(sanitizedText, 120),
  });
}

/**
 * Pluggable terminal emulator surface (#116 / #123 / #121).
 * Defaults to vendored @xterm/xterm@6.0.0 + FitAddon with screenReaderMode,
 * client-side OSC 52 / OSC 8 / OSC 6/7/9/21/50/777/1337 / CSI XTWINOPS / DCS mediation,
 * explicit safe hyperlink activation, bracketed-paste breakout neutralization &
 * cancellable multi-line paste safety, live authenticated loopback WebSocket,
 * SIGWINCH resize sync, disconnect/reconnect scrollback preservation, and
 * honest lifecycle banners (never faking a running process).
 */
export function createTerminalSurfaceController({
  baseUrl = '',
  fetchImpl = typeof fetch === 'function' ? fetch.bind(globalThis) : null,
  WebSocketImpl = typeof WebSocket === 'function' ? WebSocket : null,
  loadXterm = null,
  onOpenHyperlink = null,
  onStateChange = null,
  focusArbitrator = null,
} = {}) {
  let workstationToken = '';
  let capabilities = null;
  let activeSession = null;
  let activeWS = null;
  let activeTerm = null;
  let activeFit = null;
  let resizeObserver = null;
  let mountedContainer = null;
  let pasteListener = null;
  let destroyed = false;
  let pendingPaste = null;
  let boundFocusArbitrator = focusArbitrator;
  let lastFocusBlockReason = '';
  const clientSecurity = {
    osc52Blocked: 0,
    osc8Blocked: 0,
    unsafeOscBlocked: 0,
    xtwinopsBlocked: 0,
    dcsBlocked: 0,
    pasteBreakoutsNeutralized: 0,
    pastesConfirmed: 0,
    pastesCanceled: 0,
    hyperlinksActivated: 0,
    hyperlinksBlocked: 0,
    focusMismatchBlocked: 0,
  };

  function authorizeWriterInput(inputKind, payload) {
    if (!boundFocusArbitrator || typeof boundFocusArbitrator.authorizeSessionInput !== 'function') {
      return { allowed: true, reason: 'no_arbitrator_bound' };
    }
    const targetSessionId = activeSession?.session_id || '';
    const activeEl = mountedContainer?.ownerDocument?.activeElement || null;
    const verdict = boundFocusArbitrator.authorizeSessionInput({
      targetSessionId,
      inputKind,
      payload,
      activeElement: activeEl,
    });
    if (!verdict || verdict.allowed !== true) {
      clientSecurity.focusMismatchBlocked += 1;
      lastFocusBlockReason = String(verdict?.reason || 'focus_mismatch');
      emit('input_held_focus_mismatch');
      return verdict || { allowed: false, reason: 'focus_mismatch' };
    }
    return verdict;
  }

  function setFocusArbitrator(nextArbitrator) {
    boundFocusArbitrator = nextArbitrator || null;
  }

  function emit(reason) {
    if (typeof onStateChange === 'function') {
      try { onStateChange(getState(), { reason }); } catch {}
    }
  }

  function resolveUrl(path) {
    if (!baseUrl) return path;
    return `${baseUrl.replace(/\/$/, '')}${path}`;
  }

  function resolveWsUrl(path) {
    if (baseUrl) {
      return `${baseUrl.replace(/\/$/, '').replace(/^http/, 'ws')}${path}`;
    }
    if (typeof window !== 'undefined' && window.location) {
      const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      return `${proto}//${window.location.host}${path}`;
    }
    return `ws://127.0.0.1:3000${path}`;
  }

  async function ensureSessionToken() {
    if (workstationToken && capabilities) return { token: workstationToken, capabilities };
    if (!fetchImpl) throw new Error('HTTP transport unavailable');
    const resp = await fetchImpl(resolveUrl('/api/v1/workstation/session'), {
      method: 'POST',
      headers: { Accept: 'application/json' },
    });
    if (!resp.ok) {
      const errBody = await resp.json().catch(() => ({}));
      throw new Error(errBody.message || `Workstation session denied (${resp.status})`);
    }
    const data = await resp.json();
    workstationToken = String(data.token || '');
    capabilities = data.capabilities || {};
    emit('session_authenticated');
    return { token: workstationToken, capabilities };
  }

  async function listSessions(repoId = '') {
    const { token } = await ensureSessionToken();
    const qs = repoId ? `?repo=${encodeURIComponent(repoId)}` : '';
    const resp = await fetchImpl(resolveUrl(`/api/v1/terminal/sessions${qs}`), {
      headers: { [WORKSTATION_TOKEN_HEADER]: token, Accept: 'application/json' },
    });
    if (!resp.ok) {
      const errBody = await resp.json().catch(() => ({}));
      throw new Error(errBody.message || `Failed to list sessions (${resp.status})`);
    }
    const data = await resp.json();
    return Array.isArray(data.sessions) ? data.sessions : [];
  }

  async function createSession({ repoId, cwd = '', cols = 120, rows = 32, authorityProfile = 'trusted_local_human_shell', taskId = '' } = {}) {
    const { token, capabilities: caps } = await ensureSessionToken();
    if (caps && caps.terminal_enabled === false) {
      return { ok: false, reason: 'terminal_disabled_read_only', session: null };
    }
    const resp = await fetchImpl(resolveUrl('/api/v1/terminal/sessions'), {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        [WORKSTATION_TOKEN_HEADER]: token,
      },
      body: JSON.stringify({
        repo_id: String(repoId || 'default'),
        cwd: String(cwd || ''),
        cols,
        rows,
        authority_profile: authorityProfile,
        task_id: taskId,
      }),
    });
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      return { ok: false, reason: data.error || `http_${resp.status}`, message: data.message || 'Terminal launch rejected', session: null };
    }
    activeSession = data.session || null;
    emit('session_created');
    return { ok: true, session: activeSession, wsTicket: String(data.ws_ticket || '') };
  }

  async function requestReconnectTicket(sessionId) {
    const { token } = await ensureSessionToken();
    const resp = await fetchImpl(resolveUrl(`/api/v1/terminal/sessions/${encodeURIComponent(sessionId)}/ticket`), {
      method: 'POST',
      headers: { [WORKSTATION_TOKEN_HEADER]: token },
    });
    if (!resp.ok) return '';
    const data = await resp.json().catch(() => ({}));
    return String(data.ws_ticket || '');
  }

  async function terminateSession(sessionId = activeSession?.session_id) {
    if (!sessionId) return { ok: false, reason: 'no_active_session' };
    const { token } = await ensureSessionToken();
    closeSocketOnly();
    const resp = await fetchImpl(resolveUrl(`/api/v1/terminal/sessions/${encodeURIComponent(sessionId)}`), {
      method: 'DELETE',
      headers: { [WORKSTATION_TOKEN_HEADER]: token },
    });
    if (activeSession && activeSession.session_id === sessionId) {
      activeSession = { ...activeSession, state: 'terminated', exit_reason: 'user_terminated' };
    }
    emit('session_terminated');
    return { ok: resp.ok };
  }

  function getSafePendingPaste() {
    if (!pendingPaste) return null;
    return Object.freeze({
      lineCount: pendingPaste.lineCount,
      byteLength: pendingPaste.byteLength,
      hasMultiline: pendingPaste.hasMultiline,
      breakoutAttemptsStripped: pendingPaste.breakoutAttemptsStripped,
      controlCharsStripped: pendingPaste.controlCharsStripped,
      oversized: pendingPaste.oversized,
      warnings: pendingPaste.warnings,
      sanitizedPreview: pendingPaste.sanitizedPreview,
      bracketed: pendingPaste.bracketed,
    });
  }

  function sendPasteToSocket(sanitizedText, bracketed) {
    if (!sanitizedText) return false;
    if (!activeWS || activeWS.readyState !== 1) return false;
    const auth = authorizeWriterInput('terminal_paste', sanitizedText);
    if (!auth.allowed) return false;
    activeWS.send(JSON.stringify({
      type: 'paste',
      data: sanitizedText,
      bracketed: Boolean(bracketed),
    }));
    return true;
  }

  function activateHyperlink(rawUrl, { explicitGesture = true } = {}) {
    const verdict = validateTerminalHyperlink(rawUrl);
    if (!verdict.allowed || !explicitGesture) {
      clientSecurity.hyperlinksBlocked += 1;
      emit('hyperlink_blocked');
      return Object.freeze({
        ok: false,
        url: '',
        reason: verdict.allowed ? 'explicit_gesture_required' : verdict.reason,
      });
    }
    clientSecurity.hyperlinksActivated += 1;
    if (typeof onOpenHyperlink === 'function') {
      try { onOpenHyperlink(verdict.url); } catch {}
    }
    emit('hyperlink_activated');
    return Object.freeze({ ok: true, url: verdict.url, reason: 'ok' });
  }

  function requestPaste(rawText, { bracketedPasteMode = null, forceConfirm = false } = {}) {
    const prepared = sanitizeBracketedPastePayload(rawText);
    clientSecurity.pasteBreakoutsNeutralized += prepared.breakoutAttemptsStripped;
    const bracketed = bracketedPasteMode !== null
      ? Boolean(bracketedPasteMode)
      : Boolean(activeTerm?.modes?.bracketedPasteMode);
    if (!prepared.sanitizedText) {
      emit('paste_empty_after_sanitize');
      return Object.freeze({
        ok: false,
        status: 'empty_after_sanitize',
        breakoutAttemptsStripped: prepared.breakoutAttemptsStripped,
        controlCharsStripped: prepared.controlCharsStripped,
      });
    }
    if (prepared.requiresConfirmation || forceConfirm) {
      pendingPaste = { ...prepared, bracketed };
      emit('paste_confirmation_required');
      return Object.freeze({
        ok: true,
        status: 'confirmation_required',
        pendingPaste: getSafePendingPaste(),
      });
    }
    const sent = sendPasteToSocket(prepared.sanitizedText, bracketed);
    emit(sent ? 'paste_sent' : 'paste_not_connected');
    return Object.freeze({
      ok: sent,
      status: sent ? 'sent' : 'not_connected',
      bytesSent: sent ? prepared.byteLength : 0,
      bracketed,
    });
  }

  function confirmPendingPaste() {
    if (!pendingPaste) {
      return Object.freeze({ ok: false, status: 'no_pending_paste' });
    }
    const current = pendingPaste;
    pendingPaste = null;
    const sent = sendPasteToSocket(current.sanitizedText, current.bracketed);
    clientSecurity.pastesConfirmed += 1;
    emit('paste_confirmed');
    focus();
    return Object.freeze({
      ok: sent,
      status: sent ? 'sent' : 'not_connected',
      bytesSent: sent ? current.byteLength : 0,
      bracketed: current.bracketed,
    });
  }

  function cancelPendingPaste() {
    if (!pendingPaste) {
      return Object.freeze({ ok: false, status: 'no_pending_paste' });
    }
    pendingPaste = null;
    clientSecurity.pastesCanceled += 1;
    emit('paste_canceled');
    focus();
    return Object.freeze({ ok: true, status: 'canceled', bytesSent: 0 });
  }

  function closeSocketOnly() {
    if (activeWS) {
      try { activeWS.close(); } catch {}
      activeWS = null;
    }
  }

  function detachPasteListener() {
    if (mountedContainer && pasteListener && typeof mountedContainer.removeEventListener === 'function') {
      try { mountedContainer.removeEventListener('paste', pasteListener, true); } catch {}
    }
    pasteListener = null;
  }

  async function mountInto(containerEl, { repoId = 'default', cwd = '', theme = 'dark' } = {}) {
    if (!containerEl || destroyed) return { ok: false, reason: 'no_container' };
    if (mountedContainer && mountedContainer !== containerEl) {
      detachPasteListener();
    }
    mountedContainer = containerEl;

    const loader = loadXterm || (async () => {
      const [{ Terminal }, { FitAddon }] = await Promise.all([
        import('/vendor/xterm/xterm.mjs'),
        import('/vendor/xterm/addon-fit.mjs'),
      ]);
      return { Terminal, FitAddon };
    });

    if (!activeTerm) {
      const { Terminal, FitAddon } = await loader();
      const term = new Terminal({
        cols: 120,
        rows: 24,
        scrollback: 5000,
        fontSize: 13,
        fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
        cursorBlink: true,
        screenReaderMode: true,
        allowProposedApi: false,
        linkHandler: {
          allowNonHttpProtocols: false,
          activate: (event, uri) => {
            activateHyperlink(uri, { explicitGesture: Boolean(event) });
          },
        },
        theme: theme === 'light'
          ? { background: '#f8fafc', foreground: '#0f172a', cursor: '#0f172a' }
          : { background: '#09090b', foreground: '#eef1f7', cursor: '#60a5fa' },
      });

      // Defense in depth (#121/#123): mediate privileged OSC 52/8/6/7/9/21/50/777/1337,
      // CSI XTWINOPS (\x1b[...t), and DCS control strings client-side in addition to server-side EscapeSanitizer.
      if (term.parser && typeof term.parser.registerOscHandler === 'function') {
        term.parser.registerOscHandler(52, () => {
          clientSecurity.osc52Blocked += 1;
          return true;
        });
        term.parser.registerOscHandler(8, (data) => {
          const raw = String(data ?? '');
          const semi = raw.indexOf(';');
          if (semi < 0) {
            clientSecurity.osc8Blocked += 1;
            return true;
          }
          const params = raw.slice(0, semi);
          const rawUri = raw.slice(semi + 1);
          if (hasTerminalControlChar(params) || hasTerminalControlChar(rawUri)) {
            clientSecurity.osc8Blocked += 1;
            return true;
          }
          const uri = rawUri.trim();
          if (!uri) return false; // Closing OSC 8 hyperlink tag is safe
          const verdict = validateTerminalHyperlink(uri);
          if (!verdict.allowed) {
            clientSecurity.osc8Blocked += 1;
            return true;
          }
          return false;
        });
        for (const oscCode of BLOCKED_PRIVILEGED_OSC_CODES) {
          term.parser.registerOscHandler(oscCode, () => {
            clientSecurity.unsafeOscBlocked += 1;
            return true;
          });
        }
      }
      if (term.parser && typeof term.parser.registerCsiHandler === 'function') {
        term.parser.registerCsiHandler({ final: 't' }, () => {
          clientSecurity.xtwinopsBlocked += 1;
          return true;
        });
      }
      if (term.parser && typeof term.parser.registerDcsHandler === 'function') {
        for (const ident of [
          { intermediates: '$', final: 'q' },
          { intermediates: '+', final: 'q' },
          { final: 'q' },
          { final: 'p' },
        ]) {
          try {
            term.parser.registerDcsHandler(ident, () => {
              clientSecurity.dcsBlocked += 1;
              return true;
            });
          } catch {}
        }
      }

      const fit = new FitAddon();
      term.loadAddon(fit);
      while (containerEl.firstChild) containerEl.removeChild(containerEl.firstChild);
      term.open(containerEl);
      try { fit.fit(); } catch {}
      term.onData((data) => {
        if (activeWS && activeWS.readyState === 1) {
          const auth = authorizeWriterInput('terminal_key', data);
          if (!auth.allowed) return;
          activeWS.send(JSON.stringify({ type: 'input', data }));
        }
      });
      activeTerm = term;
      activeFit = fit;

      if (typeof containerEl.addEventListener === 'function') {
        pasteListener = (ev) => {
          const text = ev?.clipboardData?.getData?.('text/plain');
          if (typeof text !== 'string' || text.length === 0) return;
          const prepared = sanitizeBracketedPastePayload(text);
          if (prepared.requiresConfirmation || prepared.breakoutAttemptsStripped > 0 || prepared.controlCharsStripped > 0) {
            ev.preventDefault?.();
            ev.stopImmediatePropagation?.();
            requestPaste(text);
          }
        };
        containerEl.addEventListener('paste', pasteListener, true);
      }

      if (typeof ResizeObserver === 'function') {
        resizeObserver = new ResizeObserver(() => {
          syncResize();
        });
        resizeObserver.observe(containerEl);
      }
    } else {
      syncResize();
    }

    // Reattach existing running session for this repo if present, else create one
    let wsTicket = '';
    if (activeSession && activeSession.repo_id === repoId && activeSession.state === 'running') {
      wsTicket = await requestReconnectTicket(activeSession.session_id);
    } else {
      const existing = await listSessions(repoId).catch(() => []);
      const running = existing.find((s) => s.state === 'running');
      if (running) {
        activeSession = running;
        wsTicket = await requestReconnectTicket(running.session_id);
      } else {
        const created = await createSession({
          repoId,
          cwd,
          cols: activeTerm.cols || 120,
          rows: activeTerm.rows || 24,
        });
        if (!created.ok) {
          const safeBanner = sanitizeTerminalDiagnostic(created.message || created.reason || 'Terminal unavailable', 140);
          activeTerm.writeln(`\r\n[Darkmatter Terminal] ${safeBanner}`);
          return created;
        }
        wsTicket = created.wsTicket;
      }
    }

    if (activeSession && wsTicket && WebSocketImpl) {
      connectWebSocket(activeSession.session_id, wsTicket);
    }
    focus();
    return { ok: true, session: activeSession };
  }

  function connectWebSocket(sessionId, ticket) {
    closeSocketOnly();
    const ws = new WebSocketImpl(resolveWsUrl(`/api/v1/terminal/sessions/${encodeURIComponent(sessionId)}/ws?ticket=${encodeURIComponent(ticket)}`));
    ws.binaryType = 'arraybuffer';
    ws.onopen = () => {
      syncResize();
      emit('ws_connected');
    };
    ws.onmessage = (ev) => {
      if (!activeTerm) return;
      if (typeof ev.data === 'string') {
        try {
          const msg = JSON.parse(ev.data);
          if (msg.type === 'session_closed' && msg.session) {
            activeSession = msg.session;
            const safeState = sanitizeTerminalDiagnostic(msg.session.state || 'closed', 32);
            const safeReason = sanitizeTerminalDiagnostic(msg.session.exit_reason || 'ended', 96);
            activeTerm.writeln(`\r\n[Session ${safeState}: ${safeReason}]`);
            emit('session_closed');
            return;
          }
        } catch {}
        activeTerm.write(ev.data);
      } else if (ev.data instanceof ArrayBuffer) {
        activeTerm.write(new Uint8Array(ev.data));
      }
    };
    ws.onclose = () => {
      if (activeWS === ws) activeWS = null;
      emit('ws_disconnected');
    };
    activeWS = ws;
  }

  function syncResize() {
    if (!activeTerm) return;
    if (activeFit) {
      try { activeFit.fit(); } catch {}
    }
    if (activeWS && activeWS.readyState === 1) {
      activeWS.send(JSON.stringify({ type: 'resize', cols: activeTerm.cols, rows: activeTerm.rows }));
    }
  }

  function focus() {
    if (activeTerm && typeof activeTerm.focus === 'function') {
      try { activeTerm.focus(); } catch {}
    }
  }

  function detachUI() {
    // Detaches UI socket cleanly WITHOUT killing the persistent backend PTY session (#116/#117)
    pendingPaste = null;
    closeSocketOnly();
    emit('ui_detached');
  }

  function destroy() {
    destroyed = true;
    pendingPaste = null;
    detachPasteListener();
    closeSocketOnly();
    if (resizeObserver) {
      try { resizeObserver.disconnect(); } catch {}
      resizeObserver = null;
    }
    if (activeTerm) {
      try { activeTerm.dispose(); } catch {}
      activeTerm = null;
      activeFit = null;
    }
    mountedContainer = null;
  }

  function getState() {
    const clientOscBlocked = clientSecurity.osc52Blocked + clientSecurity.osc8Blocked + clientSecurity.unsafeOscBlocked;
    return {
      schemaVersion: TERMINAL_SURFACE_SCHEMA,
      emulator: TERMINAL_EMULATOR_ENGINE,
      engineDecision: TERMINAL_ENGINE_DECISION,
      authenticated: Boolean(workstationToken),
      capabilities,
      session: activeSession,
      connected: Boolean(activeWS && activeWS.readyState === 1),
      clientOscBlocked,
      clientSecurity: Object.freeze({ ...clientSecurity, lastFocusBlockReason }),
      pendingPaste: getSafePendingPaste(),
      mounted: Boolean(mountedContainer && activeTerm),
    };
  }

  return Object.freeze({
    ensureSessionToken,
    listSessions,
    createSession,
    terminateSession,
    mountInto,
    syncResize,
    focus,
    requestPaste,
    confirmPendingPaste,
    cancelPendingPaste,
    activateHyperlink,
    setFocusArbitrator,
    detachUI,
    destroy,
    getState,
  });
}

export const WORKLOAD_LIFECYCLE_SCHEMA = 'darkmatter.workload.v1';

export const WORKLOAD_OBSERVED_STATES = Object.freeze([
  'pending',
  'starting',
  'running',
  'stopping',
  'succeeded',
  'failed',
  'canceled',
  'interrupted',
  'orphaned',
  'unknown',
  'unsupported',
]);

export const WORKLOAD_STATE_META = Object.freeze({
  pending: Object.freeze({ label: 'Pending', tone: 'neutral', terminal: false }),
  starting: Object.freeze({ label: 'Starting', tone: 'info', terminal: false }),
  running: Object.freeze({ label: 'Running', tone: 'ok', terminal: false }),
  stopping: Object.freeze({ label: 'Stopping', tone: 'warn', terminal: false }),
  succeeded: Object.freeze({ label: 'Succeeded', tone: 'ok', terminal: true }),
  failed: Object.freeze({ label: 'Failed', tone: 'danger', terminal: true }),
  canceled: Object.freeze({ label: 'Canceled', tone: 'neutral', terminal: true }),
  interrupted: Object.freeze({ label: 'Interrupted', tone: 'warn', terminal: true }),
  orphaned: Object.freeze({ label: 'Orphaned', tone: 'danger', terminal: false }),
  unknown: Object.freeze({ label: 'Unknown', tone: 'warn', terminal: false }),
  unsupported: Object.freeze({ label: 'Unsupported', tone: 'danger', terminal: true }),
});

function normalizeObservedWorkloadState(raw) {
  const s = String(raw || '').trim().toLowerCase();
  if (s === 'ready') return 'running';
  if (s === 'cancelled' || s === 'terminated') return 'canceled';
  if (s === 'orphan') return 'orphaned';
  if (Object.prototype.hasOwnProperty.call(WORKLOAD_STATE_META, s)) return s;
  return 'unknown';
}

/**
 * Pure deterministic workload lifecycle projection (#125).
 * Preserves stable repo/task/attempt/session identity and explicit desired-vs-observed
 * semantics while strictly enforcing that local workload state never grants authority
 * or proves Decapod verification.
 */
export function summarizeWorkloadLifecycle(workloads = []) {
  const list = Array.isArray(workloads) ? workloads : [];
  const counts = {
    total: 0,
    pending: 0,
    starting: 0,
    running: 0,
    stopping: 0,
    succeeded: 0,
    failed: 0,
    canceled: 0,
    interrupted: 0,
    orphaned: 0,
    unknown: 0,
    unsupported: 0,
  };
  const items = [];
  for (const raw of list) {
    if (!raw || typeof raw !== 'object') continue;
    const spec = raw.spec && typeof raw.spec === 'object' ? raw.spec : {};
    const workloadId = String(spec.workload_id || raw.workload_id || '').trim();
    if (!workloadId) continue;
    const observed = normalizeObservedWorkloadState(raw.observed_state);
    const desired = String(spec.desired_state || 'running').trim().toLowerCase();
    const meta = WORKLOAD_STATE_META[observed] || WORKLOAD_STATE_META.unknown;
    counts.total += 1;
    if (Object.prototype.hasOwnProperty.call(counts, observed)) {
      counts[observed] += 1;
    } else {
      counts.unknown += 1;
    }
    const orphan = raw.orphan_process && typeof raw.orphan_process === 'object' ? raw.orphan_process : null;
    const resources = raw.resources && typeof raw.resources === 'object' ? raw.resources : {};
    items.push(Object.freeze({
      workload_id: workloadId,
      session_id: String(spec.session_id || ''),
      repo_id: String(spec.repo_id || ''),
      task_id: String(spec.task_id || ''),
      attempt_id: String(spec.attempt_id || ''),
      revision_sha: String(spec.revision_sha || ''),
      worker_id: String(spec.worker_id || ''),
      worker_generation: Number.isFinite(Number(raw.worker_generation)) ? Number(raw.worker_generation) : 1,
      attempt: Number.isFinite(Number(raw.attempt)) ? Number(raw.attempt) : 1,
      retries_used: Number.isFinite(Number(raw.retries_used)) ? Number(raw.retries_used) : 0,
      max_retries: Number.isFinite(Number(spec.max_retries)) ? Number(spec.max_retries) : 0,
      desired_state: desired === 'cancelled' ? 'canceled' : desired,
      observed_state: observed,
      state_label: meta.label,
      state_tone: meta.tone,
      readiness: String(raw.readiness || 'unknown'),
      health: String(raw.health || 'unknown'),
      exit_code: raw.exit_code === null || raw.exit_code === undefined ? null : Number(raw.exit_code),
      exit_reason: String(raw.exit_reason || ''),
      retry_allowed: Boolean(raw.retry_allowed),
      retry_blocked_reason: String(raw.retry_blocked_reason || ''),
      orphan_detected: Boolean(raw.orphan_detected || observed === 'orphaned'),
      orphan_reap_eligible: Boolean(orphan && orphan.reap_eligible && orphan.verified_scope_match),
      orphan_pgid: orphan && Number.isFinite(Number(orphan.pgid)) ? Number(orphan.pgid) : 0,
      authority_revoked: Boolean(raw.authority_revoked),
      authority_expired: Boolean(raw.authority_expired),
      can_cancel: observed === 'pending' || observed === 'starting' || observed === 'running' || observed === 'stopping',
      can_reap: observed === 'orphaned' && Boolean(orphan && orphan.reap_eligible && orphan.verified_scope_match),
      can_retry: Boolean(raw.retry_allowed) && !raw.authority_revoked && !raw.authority_expired,
      resources: Object.freeze({
        measured: Boolean(resources.measured),
        process_count: Number.isFinite(Number(resources.process_count)) ? Number(resources.process_count) : 0,
        current_rss_kb: Number.isFinite(Number(resources.current_rss_kb)) ? Number(resources.current_rss_kb) : 0,
        peak_rss_kb: Number.isFinite(Number(resources.peak_rss_kb)) ? Number(resources.peak_rss_kb) : 0,
        orphan_descendants: Number.isFinite(Number(resources.orphan_descendants)) ? Number(resources.orphan_descendants) : 0,
      }),
      grants_authority: false,
      establishes_verified_completion: false,
    }));
  }
  items.sort((a, b) => a.workload_id.localeCompare(b.workload_id));
  return Object.freeze({
    schema_version: WORKLOAD_LIFECYCLE_SCHEMA,
    counts: Object.freeze(counts),
    workloads: Object.freeze(items),
    grants_authority: false,
    establishes_verified_completion: false,
    local_scheduler_created: false,
    local_lease_authority_created: false,
  });
}

/**
 * Authenticated loopback workload lifecycle client (#125).
 * Observes and reconciles local workspace workloads via /api/v1/workstation/workloads
 * without introducing a client-side scheduler, timer loop, or second authority.
 */
export function createWorkloadLifecycleController({
  baseUrl = '',
  fetchImpl = typeof fetch === 'function' ? fetch.bind(globalThis) : null,
  onStateChange = null,
} = {}) {
  let workstationToken = '';
  let lastSummary = summarizeWorkloadLifecycle([]);
  let lastReconciliation = null;

  function resolveUrl(path) {
    if (!baseUrl) return path;
    return `${baseUrl.replace(/\/$/, '')}${path}`;
  }

  function emit(reason) {
    if (typeof onStateChange === 'function') {
      try { onStateChange(getState(), { reason }); } catch {}
    }
  }

  async function ensureToken() {
    if (workstationToken) return workstationToken;
    if (!fetchImpl) throw new Error('HTTP transport unavailable');
    const resp = await fetchImpl(resolveUrl('/api/v1/workstation/session'), {
      method: 'POST',
      headers: { Accept: 'application/json' },
    });
    if (!resp.ok) {
      const errBody = await resp.json().catch(() => ({}));
      throw new Error(errBody.message || `Workstation session denied (${resp.status})`);
    }
    const data = await resp.json();
    workstationToken = String(data.token || '');
    return workstationToken;
  }

  async function requestJSON(path, { method = 'GET', body = null } = {}) {
    const token = await ensureToken();
    const headers = { [WORKSTATION_TOKEN_HEADER]: token, Accept: 'application/json' };
    const init = { method, headers };
    if (body !== null) {
      headers['Content-Type'] = 'application/json';
      init.body = JSON.stringify(body);
    }
    const resp = await fetchImpl(resolveUrl(path), init);
    const data = await resp.json().catch(() => ({}));
    return { ok: resp.ok, status: resp.status, data };
  }

  async function listWorkloads(repoId = '') {
    const qs = repoId ? `?repo=${encodeURIComponent(repoId)}` : '';
    const res = await requestJSON(`/api/v1/workstation/workloads${qs}`);
    if (!res.ok) return { ok: false, status: res.status, error: res.data.error || `http_${res.status}`, summary: lastSummary };
    lastSummary = summarizeWorkloadLifecycle(res.data.workloads);
    lastReconciliation = res.data.reconciliation || null;
    emit('workloads_listed');
    return { ok: true, status: res.status, summary: lastSummary, reconciliation: lastReconciliation };
  }

  async function reconcileWorkloads() {
    const res = await requestJSON('/api/v1/workstation/workloads/reconcile', { method: 'POST' });
    if (!res.ok) return { ok: false, status: res.status, error: res.data.error || `http_${res.status}`, summary: lastSummary };
    lastSummary = summarizeWorkloadLifecycle(res.data.workloads);
    lastReconciliation = res.data.reconciliation || null;
    emit('workloads_reconciled');
    return { ok: true, status: res.status, summary: lastSummary, reconciliation: lastReconciliation };
  }

  async function cancelWorkload(workloadId, { repoId = '', reason = 'user_canceled' } = {}) {
    const res = await requestJSON(`/api/v1/workstation/workloads/${encodeURIComponent(workloadId)}/cancel`, {
      method: 'POST',
      body: { repo_id: repoId, reason },
    });
    if (res.ok) {
      emit('workload_canceled');
    }
    return { ok: res.ok, status: res.status, data: res.data };
  }

  async function reapOrphanWorkload(workloadId, { repoId = '', reason = 'operator_orphan_reap' } = {}) {
    const res = await requestJSON(`/api/v1/workstation/workloads/${encodeURIComponent(workloadId)}/reap`, {
      method: 'POST',
      body: { repo_id: repoId, reason },
    });
    if (res.ok) {
      emit('workload_orphan_reaped');
    }
    return { ok: res.ok, status: res.status, data: res.data };
  }

  async function retryWorkload(workloadId, opts = {}) {
    const res = await requestJSON(`/api/v1/workstation/workloads/${encodeURIComponent(workloadId)}/retry`, {
      method: 'POST',
      body: opts,
    });
    if (res.ok) {
      emit('workload_retried');
    }
    return { ok: res.ok, status: res.status, data: res.data };
  }

  function getState() {
    return Object.freeze({
      schemaVersion: WORKLOAD_LIFECYCLE_SCHEMA,
      authenticated: Boolean(workstationToken),
      summary: lastSummary,
      reconciliation: lastReconciliation,
      grantsAuthority: false,
      establishesVerifiedCompletion: false,
    });
  }

  return Object.freeze({
    listWorkloads,
    reconcileWorkloads,
    cancelWorkload,
    reapOrphanWorkload,
    retryWorkload,
    getState,
  });
}

/**
 * XSS-safe DOM renderer for local workstation workload lifecycle state (#125).
 * Uses strictly createElement + textContent (zero innerHTML).
 */
export function renderWorkloadLifecyclePanel(containerEl, summary, {
  doc = containerEl?.ownerDocument || (typeof document !== 'undefined' ? document : null),
  onCancel = null,
  onReap = null,
  onRetry = null,
  onReconcile = null,
} = {}) {
  if (!containerEl || !doc) return null;
  while (containerEl.firstChild) containerEl.removeChild(containerEl.firstChild);

  const proj = summary && Array.isArray(summary.workloads)
    ? summary
    : summarizeWorkloadLifecycle(Array.isArray(summary) ? summary : []);

  const panel = doc.createElement('section');
  panel.setAttribute('data-workloads-panel', 'true');
  panel.setAttribute('data-grants-authority', 'false');
  panel.setAttribute('data-verified-completion', 'false');

  const header = doc.createElement('div');
  header.setAttribute('data-workloads-header', 'true');
  const title = doc.createElement('strong');
  title.textContent = `Workloads (${proj.counts.running} running, ${proj.counts.orphaned} orphaned, ${proj.counts.interrupted} interrupted)`;
  header.appendChild(title);

  const notice = doc.createElement('span');
  notice.setAttribute('data-workloads-authority-notice', 'true');
  notice.textContent = 'Local observation only; workload state never grants authority or proves Decapod verification.';
  header.appendChild(notice);

  if (typeof onReconcile === 'function') {
    const recBtn = doc.createElement('button');
    recBtn.type = 'button';
    recBtn.setAttribute('data-workload-action', 'reconcile');
    recBtn.textContent = 'Reconcile';
    recBtn.addEventListener('click', () => onReconcile());
    header.appendChild(recBtn);
  }
  panel.appendChild(header);

  const listEl = doc.createElement('div');
  listEl.setAttribute('data-workloads-list', 'true');
  for (const w of proj.workloads) {
    const row = doc.createElement('article');
    row.setAttribute('data-workload-id', w.workload_id);
    row.setAttribute('data-workload-state', w.observed_state);
    row.setAttribute('data-workload-desired', w.desired_state);

    const idEl = doc.createElement('code');
    idEl.textContent = `${w.workload_id} [${w.repo_id}${w.task_id ? ` / ${w.task_id}` : ''}${w.attempt_id ? ` / ${w.attempt_id}` : ''}]`;
    row.appendChild(idEl);

    const badge = doc.createElement('span');
    badge.setAttribute('data-workload-badge', w.observed_state);
    badge.textContent = `${w.state_label} (desired: ${w.desired_state}, readiness: ${w.readiness})`;
    row.appendChild(badge);

    if (w.exit_reason) {
      const reasonEl = doc.createElement('span');
      reasonEl.setAttribute('data-workload-exit-reason', 'true');
      reasonEl.textContent = w.exit_reason;
      row.appendChild(reasonEl);
    }

    if (w.can_cancel && typeof onCancel === 'function') {
      const btn = doc.createElement('button');
      btn.type = 'button';
      btn.setAttribute('data-workload-action', 'cancel');
      btn.setAttribute('data-target-workload', w.workload_id);
      btn.textContent = 'Cancel';
      btn.addEventListener('click', () => onCancel(w));
      row.appendChild(btn);
    }
    if (w.can_reap && typeof onReap === 'function') {
      const btn = doc.createElement('button');
      btn.type = 'button';
      btn.setAttribute('data-workload-action', 'reap');
      btn.setAttribute('data-target-workload', w.workload_id);
      btn.textContent = `Reap orphan PGID ${w.orphan_pgid}`;
      btn.addEventListener('click', () => onReap(w));
      row.appendChild(btn);
    }
    if (w.can_retry && typeof onRetry === 'function') {
      const btn = doc.createElement('button');
      btn.type = 'button';
      btn.setAttribute('data-workload-action', 'retry');
      btn.setAttribute('data-target-workload', w.workload_id);
      btn.textContent = 'Retry';
      btn.addEventListener('click', () => onRetry(w));
      row.appendChild(btn);
    }
    listEl.appendChild(row);
  }
  panel.appendChild(listEl);
  containerEl.appendChild(panel);
  return panel;
}
