import { spawn } from 'node:child_process';
import { execFileSync } from 'node:child_process';
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import os from 'node:os';
import { join } from 'node:path';

const CHROME = process.env.CHROME_BIN || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const DARKMATTER_BIN = process.env.DARKMATTER_BIN || '/opt/homebrew/bin/darkmatter';
const OUT_DIR = process.env.OUT_DIR || join(os.tmpdir(), 'darkmatter-e2e-128');
const CDP_PORT = Number(process.env.CDP_PORT || 9358);

async function waitHttp(url, timeoutMs = 15000) {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const r = await fetch(url);
      if (r.ok) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error(`Timed out waiting for ${url}`);
}

await mkdir(OUT_DIR, { recursive: true });
const synthRepo = await mkdtemp(join(os.tmpdir(), 'dm-e2e-repo-'));
execFileSync('git', ['init', synthRepo], { stdio: 'ignore' });
execFileSync('git', ['-C', synthRepo, 'config', 'user.email', 'ci@example.com'], { stdio: 'ignore' });
execFileSync('git', ['-C', synthRepo, 'config', 'user.name', 'Darkmatter Synthetic'], { stdio: 'ignore' });
await writeFile(join(synthRepo, 'README.md'), '# Synthetic Workstation Repo\n');
execFileSync('git', ['-C', synthRepo, 'add', 'README.md'], { stdio: 'ignore' });
execFileSync('git', ['-C', synthRepo, 'commit', '-m', 'init synthetic repo'], { stdio: 'ignore' });

const t0 = performance.now();
const srv = spawn(DARKMATTER_BIN, ['-repo', synthRepo, '-no-open', '-addr', '127.0.0.1:0'], {
  stdio: ['ignore', 'pipe', 'pipe'],
});
const serverUrl = await new Promise((resolve, reject) => {
  let buf = '';
  const timer = setTimeout(() => reject(new Error(`server start timeout: ${buf}`)), 15000);
  srv.stdout.on('data', (d) => {
    buf += d.toString();
    const m = /http:\/\/127\.0\.0\.1:\d+/.exec(buf);
    if (m) {
      clearTimeout(timer);
      resolve(m[0]);
    }
  });
  srv.on('exit', (c) => reject(new Error(`server exited ${c}: ${buf}`)));
});
const serverListenMs = Number((performance.now() - t0).toFixed(2));

// Start read-only negative control server on separate loopback port
const roSrv = spawn(DARKMATTER_BIN, ['-repo', synthRepo, '-read-only', '-no-open', '-addr', '127.0.0.1:0'], {
  stdio: ['ignore', 'pipe', 'pipe'],
});
const roUrl = await new Promise((resolve, reject) => {
  let buf = '';
  const timer = setTimeout(() => reject(new Error('ro server timeout')), 15000);
  roSrv.stdout.on('data', (d) => {
    buf += d.toString();
    const m = /http:\/\/127\.0\.0\.1:\d+/.exec(buf);
    if (m) {
      clearTimeout(timer);
      resolve(m[0]);
    }
  });
});

const chrome = spawn(CHROME, [
  '--headless=new',
  '--no-sandbox',
  `--remote-debugging-port=${CDP_PORT}`,
  `--user-data-dir=${join(OUT_DIR, '.chrome-profile')}`,
  'about:blank',
], { stdio: 'ignore' });

try {
  await waitHttp(`http://127.0.0.1:${CDP_PORT}/json/list`);
  const tabs = await (await fetch(`http://127.0.0.1:${CDP_PORT}/json/list`)).json();
  const ws = new WebSocket(tabs[0].webSocketDebuggerUrl);
  let seq = 0;
  const pending = new Map();
  const pageErrors = [];
  ws.onmessage = (ev) => {
    const m = JSON.parse(ev.data);
    if (m.method === 'Runtime.exceptionThrown') pageErrors.push(m.params.exceptionDetails?.text || 'exception');
    if (m.id && pending.has(m.id)) {
      const { resolve, reject } = pending.get(m.id);
      pending.delete(m.id);
      if (m.error) reject(new Error(m.error.message));
      else resolve(m.result);
    }
  };
  await new Promise((r, j) => { ws.onopen = r; ws.onerror = j; });
  const send = (method, params = {}) => new Promise((resolve, reject) => {
    const id = ++seq;
    pending.set(id, { resolve, reject });
    ws.send(JSON.stringify({ id, method, params }));
  });
  const evalJs = async (expression) => {
    const r = await send('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true });
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.text || 'JS error');
    return r.result?.value;
  };
  const snap = async (name) => {
    const { data } = await send('Page.captureScreenshot', { format: 'png' });
    await writeFile(join(OUT_DIR, `${name}.png`), Buffer.from(data, 'base64'));
  };

  await send('Page.enable');
  await send('Runtime.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 2, mobile: false });

  // 1. Cold launch to usable
  const nav0 = performance.now();
  await send('Page.navigate', { url: serverUrl });
  await evalJs(`new Promise((resolve) => {
    const f = () => (document.querySelector('#workspace-app') && document.querySelector('#repr-segment button')) ? resolve(true) : setTimeout(f, 15);
    f();
  })`);
  const coldInteractiveMs = Number((performance.now() - nav0).toFixed(2));
  await new Promise((r) => setTimeout(r, 900));
  await snap('01_workstation_default');

  // 2. Idle RAF verification (target <= 2 Hz)
  const idle2s = await evalJs(`new Promise((resolve) => {
    let n = 0;
    const orig = window.requestAnimationFrame;
    window.requestAnimationFrame = function(cb) { n += 1; return orig.call(window, cb); };
    setTimeout(() => { window.requestAnimationFrame = orig; resolve({ calls_2s: n, hz: Number((n / 2).toFixed(2)) }); }, 2000);
  })`);

  // 3. Command palette (:) + screenshot + Esc restore
  const paletteCheck = await evalJs(`(() => {
    const t0 = performance.now();
    window.dispatchEvent(new KeyboardEvent('keydown', { key: ':', bubbles: true, cancelable: true }));
    const open = !document.querySelector('#dm-command-palette-backdrop')?.classList.contains('hidden');
    const items = document.querySelectorAll('.dm-ws-palette-item').length;
    return { open, items, ack_ms: Number((performance.now() - t0).toFixed(2)) };
  })()`);
  await new Promise((r) => setTimeout(r, 150));
  await snap('02_command_palette');
  await evalJs(`window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))`);

  // 4. Backtick opens live repo-scoped PTY + @xterm/xterm connected via authenticated WebSocket
  const termCheck = await evalJs(`(async () => {
    window.dispatchEvent(new KeyboardEvent('keydown', { key: '\`', code: 'Backquote', bubbles: true, cancelable: true }));
    await new Promise((r) => setTimeout(r, 800));
    const visible = !document.querySelector('#dm-terminal-dock')?.classList.contains('hidden');
    const hasXtermDom = Boolean(document.querySelector('#dm-terminal-dock .xterm'));
    const authorityBadge = document.querySelector('.dm-ws-term-authority')?.textContent || '';
    return { visible, hasXtermDom, authorityBadge };
  })()`);
  await snap('03_backtick_live_terminal');

  // 5. Verify live PTY + journal + workloads + resources + friction APIs end-to-end
  const sessResp = await (await fetch(`${serverUrl}/api/v1/workstation/session`, { method: 'POST' })).json();
  const tok = sessResp.token;
  const hdr = { 'X-Darkmatter-Workstation-Token': tok, 'Content-Type': 'application/json' };
  const activeSessions = await (await fetch(`${serverUrl}/api/v1/terminal/sessions`, { headers: hdr })).json();
  const resources = await (await fetch(`${serverUrl}/api/v1/workstation/resources`, { headers: hdr })).json();
  const adapters = await (await fetch(`${serverUrl}/api/v1/workstation/runtime-adapters`, { headers: hdr })).json();

  // Save continuity journal & reload
  const saveJ = await (await fetch(`${serverUrl}/api/v1/workstation/journal`, {
    method: 'PUT',
    headers: hdr,
    body: JSON.stringify({
      scope: { local_user_id: 'e2e', account_id: 'local', canonical_repo_root: synthRepo },
      selected_repo_id: 'default',
      layout_mode: 'split-horizontal',
      split_ratio: 0.5,
      terminals: (activeSessions.sessions || []).map((s) => ({
        session_id: s.session_id,
        title: s.title,
        repo_id: s.repo_id,
        authority_profile: s.authority_profile,
        saved_state: s.state,
      })),
      browser_tabs: [{ tab_id: 'b1', title: 'Docs', url: 'https://decapodlabs.ai/docs/darkmatter/?token=stripme' }],
    }),
  })).json();
  const loadJ = await (await fetch(
    `${serverUrl}/api/v1/workstation/journal?user_id=e2e&account_id=local&repo_root=${encodeURIComponent(synthRepo)}`,
    { headers: hdr },
  )).json();

  // Negative control: read-only server MUST deny terminal creation (403)
  const roSess = await (await fetch(`${roUrl}/api/v1/workstation/session`, { method: 'POST' })).json();
  const roTermResp = await fetch(`${roUrl}/api/v1/terminal/sessions`, {
    method: 'POST',
    headers: { 'X-Darkmatter-Workstation-Token': roSess.token, 'Content-Type': 'application/json' },
    body: JSON.stringify({ repo_id: 'default' }),
  });

  // 6. Toggle Isolated Browser surface (Cmd+Shift+B) + screenshot
  await evalJs(`window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', ctrlKey: true, shiftKey: true, bubbles: true, cancelable: true }))`);
  await evalJs(`window.dispatchEvent(new KeyboardEvent('keydown', { key: 'b', metaKey: true, shiftKey: true, bubbles: true, cancelable: true }))`);
  await new Promise((r) => setTimeout(r, 200));
  await snap('04_isolated_browser_surface');
  const browserVisible = await evalJs(`!document.querySelector('#dm-browser-dock')?.classList.contains('hidden')`);

  const allSessionsDenyGovernedProof = (activeSessions.sessions || []).length > 0
    && (activeSessions.sessions || []).every((s) => s.grants_governed_proof === false);

  const report = {
    schema_version: 'darkmatter.workstation_e2e.v1',
    server_listen_ms: serverListenMs,
    cold_interactive_ms: coldInteractiveMs,
    idle_2s: idle2s,
    palette: paletteCheck,
    terminal: {
      ...termCheck,
      live_backend_sessions: (activeSessions.sessions || []).length,
      all_sessions_deny_governed_proof: allSessionsDenyGovernedProof,
    },
    browser_visible: browserVisible,
    continuity: {
      saved_ok: Boolean(saveJ.ok),
      restored_status: loadJ.status,
      reconciled_live_reattachable: (loadJ.journal?.terminals || []).some((t) => t.reconciled_state === 'live_reattachable'),
      stripped_query_secret: !(loadJ.journal?.browser_tabs?.[0]?.url || '').includes('stripme'),
    },
    negative_controls: {
      read_only_terminal_status: roTermResp.status,
    },
    resources: {
      goroutines: resources.goroutines,
      heap_mb: Number(((resources.heap_alloc_bytes || 0) / (1024 * 1024)).toFixed(2)),
      active_terminal_sessions: resources.active_terminal_sessions,
    },
    adapters_inventoried: (adapters.adapters || []).length,
    page_errors: pageErrors,
    passed: (
      idle2s.hz <= 2.0
      && paletteCheck.open
      && paletteCheck.items >= 10
      && termCheck.visible
      && termCheck.hasXtermDom
      && (activeSessions.sessions || []).length >= 1
      && allSessionsDenyGovernedProof
      && browserVisible
      && loadJ.status === 'restored'
      && roTermResp.status === 403
      && pageErrors.length === 0
    ),
  };

  await writeFile(join(OUT_DIR, 'e2e-report.json'), `${JSON.stringify(report, null, 2)}\n`);
  console.log(JSON.stringify(report, null, 2));
  ws.close();
  if (!report.passed) process.exitCode = 1;
} finally {
  chrome.kill('SIGTERM');
  srv.kill('SIGTERM');
  roSrv.kill('SIGTERM');
  await rm(synthRepo, { recursive: true, force: true });
}
