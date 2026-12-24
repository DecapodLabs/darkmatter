export const TERMINAL_SURFACE_SCHEMA = 'darkmatter.terminal_surface.v1';
export const TERMINAL_EMULATOR_ENGINE = '@xterm/xterm@6.0.0';
export const WORKSTATION_TOKEN_HEADER = 'X-Darkmatter-Workstation-Token';

/**
 * Pluggable terminal emulator surface (#116 / #123 / #121).
 * Defaults to vendored @xterm/xterm@6.0.0 + FitAddon with screenReaderMode,
 * client-side OSC 52 / OSC 8 mediation, live authenticated loopback WebSocket,
 * SIGWINCH resize sync, disconnect/reconnect scrollback preservation, and
 * honest lifecycle banners (never faking a running process).
 */
export function createTerminalSurfaceController({
  baseUrl = '',
  fetchImpl = typeof fetch === 'function' ? fetch.bind(globalThis) : null,
  WebSocketImpl = typeof WebSocket === 'function' ? WebSocket : null,
  loadXterm = null,
  onStateChange = null,
} = {}) {
  let workstationToken = '';
  let capabilities = null;
  let activeSession = null;
  let activeWS = null;
  let activeTerm = null;
  let activeFit = null;
  let resizeObserver = null;
  let mountedContainer = null;
  let destroyed = false;
  let clientOscBlocked = 0;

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

  function closeSocketOnly() {
    if (activeWS) {
      try { activeWS.close(); } catch {}
      activeWS = null;
    }
  }

  async function mountInto(containerEl, { repoId = 'default', cwd = '', theme = 'dark' } = {}) {
    if (!containerEl || destroyed) return { ok: false, reason: 'no_container' };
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
        theme: theme === 'light'
          ? { background: '#f8fafc', foreground: '#0f172a', cursor: '#0f172a' }
          : { background: '#09090b', foreground: '#eef1f7', cursor: '#60a5fa' },
      });

      // Defense in depth (#121/#123): block privileged OSC 52 clipboard & unsafe OSC 8 links client-side too
      if (term.parser && typeof term.parser.registerOscHandler === 'function') {
        term.parser.registerOscHandler(52, () => { clientOscBlocked += 1; return true; });
        term.parser.registerOscHandler(8, (data) => {
          const parts = String(data || '').split(';');
          const uri = (parts[1] || '').trim();
          if (uri && !/^https:\/\/(?!localhost\b|127\.0\.0\.1\b|\[::1\]\b)/i.test(uri)) {
            clientOscBlocked += 1;
            return true;
          }
          return false;
        });
      }

      const fit = new FitAddon();
      term.loadAddon(fit);
      while (containerEl.firstChild) containerEl.removeChild(containerEl.firstChild);
      term.open(containerEl);
      try { fit.fit(); } catch {}
      term.onData((data) => {
        if (activeWS && activeWS.readyState === 1) {
          activeWS.send(JSON.stringify({ type: 'input', data }));
        }
      });
      activeTerm = term;
      activeFit = fit;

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
          activeTerm.writeln(`\r\n[Darkmatter Terminal] ${created.message || created.reason}`);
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
            activeTerm.writeln(`\r\n[Session ${msg.session.state}: ${msg.session.exit_reason || 'ended'}]`);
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
    closeSocketOnly();
    emit('ui_detached');
  }

  function destroy() {
    destroyed = true;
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
    return {
      schemaVersion: TERMINAL_SURFACE_SCHEMA,
      emulator: TERMINAL_EMULATOR_ENGINE,
      authenticated: Boolean(workstationToken),
      capabilities,
      session: activeSession,
      connected: Boolean(activeWS && activeWS.readyState === 1),
      clientOscBlocked,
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
    detachUI,
    destroy,
    getState,
  });
}
