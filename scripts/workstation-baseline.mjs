import { spawn } from 'node:child_process';
import { execFileSync } from 'node:child_process';
import { mkdir, stat, writeFile } from 'node:fs/promises';
import os from 'node:os';
import { join } from 'node:path';

const CHROME = process.env.CHROME_BIN || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const DARKMATTER_BIN = process.env.DARKMATTER_BIN || '/opt/homebrew/bin/darkmatter';
const OUT_DIR = process.env.OUT_DIR || join(os.tmpdir(), 'darkmatter-workstation-baseline');
const CDP_PORT = Number(process.env.CDP_PORT || 9348);

const TARGETS = Object.freeze({
  input_ack_p95_ms: 50,
  warm_cached_nav_p95_ms: 100,
  frame_budget_60hz_ms: 16.7,
  max_idle_raf_hz: 2.0,
});

function sampleProcessTree(rootPid) {
  try {
    const out = execFileSync('ps', ['-axo', 'pid=,ppid=,rss=,pcpu=,comm='], { encoding: 'utf8' });
    const procs = new Map();
    const children = new Map();
    for (const line of out.split('\n')) {
      const m = line.trim().match(/^(\d+)\s+(\d+)\s+(\d+)\s+([\d.]+)\s+(.+)$/);
      if (!m) continue;
      const pid = Number(m[1]);
      const ppid = Number(m[2]);
      procs.set(pid, { pid, ppid, rss_kb: Number(m[3]), pcpu: Number(m[4]), comm: m[5] });
      if (!children.has(ppid)) children.set(ppid, []);
      children.get(ppid).push(pid);
    }
    const tree = [];
    const seen = new Set();
    const stack = [rootPid];
    while (stack.length > 0) {
      const p = stack.pop();
      if (seen.has(p) || !procs.has(p)) continue;
      seen.add(p);
      tree.push(procs.get(p));
      for (const c of children.get(p) || []) stack.push(c);
    }
    return tree;
  } catch {
    return [];
  }
}

function countOpenFDs(pid) {
  try {
    const out = execFileSync('lsof', ['-p', String(pid)], { encoding: 'utf8' });
    return Math.max(0, out.trim().split('\n').length - 1);
  } catch {
    return null;
  }
}

async function waitHttp(url, timeoutMs = 15000) {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const res = await fetch(url);
      if (res.ok) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error(`Timed out waiting for ${url}`);
}

await mkdir(OUT_DIR, { recursive: true });
const binStat = await stat(DARKMATTER_BIN);

const tServer0 = performance.now();
const srv = spawn(DARKMATTER_BIN, ['-fixture', '-no-open', '-addr', '127.0.0.1:0'], {
  stdio: ['ignore', 'pipe', 'pipe'],
});
const serverUrl = await new Promise((resolve, reject) => {
  let buf = '';
  const timer = setTimeout(() => reject(new Error('server listen timeout')), 15000);
  srv.stdout.on('data', (chunk) => {
    buf += chunk.toString();
    const match = /http:\/\/127\.0\.0\.1:\d+/.exec(buf);
    if (match) {
      clearTimeout(timer);
      resolve(match[0]);
    }
  });
  srv.on('exit', (code) => reject(new Error(`server exited ${code}`)));
});
const serverListenMs = Number((performance.now() - tServer0).toFixed(2));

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
  ws.onmessage = (ev) => {
    const msg = JSON.parse(ev.data);
    if (msg.id && pending.has(msg.id)) {
      const { resolve, reject } = pending.get(msg.id);
      pending.delete(msg.id);
      if (msg.error) reject(new Error(msg.error.message));
      else resolve(msg.result);
    }
  };
  await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej; });
  const send = (method, params = {}) => new Promise((resolve, reject) => {
    const id = ++seq;
    pending.set(id, { resolve, reject });
    ws.send(JSON.stringify({ id, method, params }));
  });
  const evalJs = async (expression) => {
    const res = await send('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true });
    if (res.exceptionDetails) throw new Error(res.exceptionDetails.text || 'JS evaluation failed');
    return res.result?.value;
  };

  await send('Page.enable');
  await send('Runtime.enable');
  await send('Performance.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 2, mobile: false });

  const tNav0 = performance.now();
  await send('Page.navigate', { url: serverUrl });
  await evalJs(`new Promise((resolve) => {
    const poll = () => {
      if (document.querySelector('#workspace-app') && document.querySelector('#repr-segment button')) resolve(true);
      else setTimeout(poll, 15);
    };
    poll();
  })`);
  const coldInteractiveMs = Number((performance.now() - tNav0).toFixed(2));

  const idle2s = await evalJs(`new Promise((resolve) => {
    let rafs = 0;
    const orig = window.requestAnimationFrame;
    const start = performance.now();
    const deltas = [];
    let last = start;
    window.requestAnimationFrame = function(cb) {
      rafs += 1;
      const now = performance.now();
      deltas.push(now - last);
      last = now;
      return orig.call(window, cb);
    };
    setTimeout(() => {
      window.requestAnimationFrame = orig;
      deltas.sort((a, b) => a - b);
      const pct = (p) => deltas.length ? deltas[Math.min(deltas.length - 1, Math.floor(p * deltas.length))] : 0;
      resolve({
        window_ms: Math.round(performance.now() - start),
        idle_raf_calls: rafs,
        idle_raf_hz: Number((rafs / 2).toFixed(2)),
        frame_p50_ms: Number(pct(0.5).toFixed(2)),
        frame_p95_ms: Number(pct(0.95).toFixed(2)),
        frame_p99_ms: Number(pct(0.99).toFixed(2)),
      });
    }, 2000);
  })`);

  const warmNav = await evalJs(`(async () => {
    const btns = Array.from(document.querySelectorAll('#repr-segment button'));
    const samples = [];
    for (let round = 0; round < 3; round++) {
      for (const btn of btns) {
        const t0 = performance.now();
        btn.click();
        await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
        samples.push(Number((performance.now() - t0).toFixed(2)));
      }
    }
    samples.sort((a, b) => a - b);
    const pct = (p) => samples.length ? samples[Math.min(samples.length - 1, Math.floor(p * samples.length))] : 0;
    return { samples: samples.length, p50_ms: pct(0.5), p95_ms: pct(0.95), p99_ms: pct(0.99), max_ms: samples[samples.length - 1] || 0 };
  })()`);

  const inputAck = await evalJs(`(async () => {
    const samples = [];
    for (let i = 0; i < 15; i++) {
      const t0 = performance.now();
      window.dispatchEvent(new KeyboardEvent('keydown', { key: '/', bubbles: true, cancelable: true }));
      await new Promise((r) => requestAnimationFrame(r));
      samples.push(Number((performance.now() - t0).toFixed(2)));
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
      await new Promise((r) => requestAnimationFrame(r));
    }
    samples.sort((a, b) => a - b);
    const pct = (p) => samples.length ? samples[Math.min(samples.length - 1, Math.floor(p * samples.length))] : 0;
    return { samples: samples.length, p50_ms: pct(0.5), p95_ms: pct(0.95), p99_ms: pct(0.99), max_ms: samples[samples.length - 1] || 0 };
  })()`);

  const perf = await send('Performance.getMetrics');
  const perfMap = Object.fromEntries(perf.metrics.map((m) => [m.name, m.value]));
  const serverTree = sampleProcessTree(srv.pid);
  const openFDs = countOpenFDs(srv.pid);

  const report = {
    schema_version: 'darkmatter.workstation_baseline.v1',
    captured_at: new Date().toISOString(),
    platform: { os: os.platform(), arch: os.arch(), cpus: os.cpus().length, total_mem_gb: Number((os.totalmem() / (1024 ** 3)).toFixed(1)) },
    artifact: { binary_size_mb: Number((binStat.size / (1024 * 1024)).toFixed(2)) },
    targets: TARGETS,
    measurements: {
      server_listen_ms: serverListenMs,
      cold_interactive_ms: coldInteractiveMs,
      idle_2s: idle2s,
      warm_cached_nav: warmNav,
      input_ack: inputAck,
      server_process_count: serverTree.length,
      server_rss_mb: Number((serverTree.reduce((acc, p) => acc + p.rss_kb, 0) / 1024).toFixed(2)),
      server_open_fds: openFDs,
      renderer_heap_mb: Number(((perfMap.JSHeapUsedSize || 0) / (1024 * 1024)).toFixed(2)),
      dom_nodes: perfMap.Nodes || 0,
      js_event_listeners: perfMap.JSEventListeners || 0,
    },
    budget_checks: {
      input_ack_p95: inputAck.p95_ms <= TARGETS.input_ack_p95_ms,
      warm_cached_nav_p95: warmNav.p95_ms <= TARGETS.warm_cached_nav_p95_ms,
      idle_raf_budget: idle2s.idle_raf_hz <= TARGETS.max_idle_raf_hz,
    },
    telemetry_notice: 'Local opt-in synthetic baseline only; zero source files, logs, or user identifiers exported.',
  };

  const outFile = join(OUT_DIR, 'workstation-baseline.json');
  await writeFile(outFile, `${JSON.stringify(report, null, 2)}\n`);
  console.log(JSON.stringify(report, null, 2));
  ws.close();
} finally {
  chrome.kill('SIGTERM');
  srv.kill('SIGTERM');
}
