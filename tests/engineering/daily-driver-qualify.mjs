#!/usr/bin/env node
import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, realpathSync, rmSync, statSync, writeFileSync } from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { validatePublicSyntheticReport, verifyCandidateAssets } from './spatial-qualification.mjs';

export const DAILY_DRIVER_QUAL_SCHEMA = 'darkmatter.daily_driver_qualification.v1';

const DEFAULT_CHROME = '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';

export function sampleProcessTree(rootPid) {
  if (!Number.isInteger(rootPid) || rootPid <= 0) return [];
  try {
    const out = execFileSync('/bin/ps', ['-axo', 'pid=,ppid=,pgid=,rss=,pcpu=,comm='], { encoding: 'utf8' });
    const procs = new Map();
    const children = new Map();
    for (const line of out.split('\n')) {
      const m = line.trim().match(/^(\d+)\s+(\d+)\s+(\d+)\s+(\d+)\s+([\d.]+)\s+(.+)$/);
      if (!m) continue;
      const pid = Number(m[1]);
      const ppid = Number(m[2]);
      const pgid = Number(m[3]);
      procs.set(pid, {
        pid,
        ppid,
        pgid,
        rss_kb: Number(m[4]),
        pcpu: Number(m[5]),
        comm: m[6].split('/').at(-1),
      });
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

export function isPgidAlive(pgid) {
  if (!Number.isInteger(pgid) || pgid <= 0) return false;
  try {
    process.kill(-pgid, 0);
    return true;
  } catch (err) {
    return err && err.code !== 'ESRCH';
  }
}

export function isPidAlive(pid) {
  if (!Number.isInteger(pid) || pid <= 0) return false;
  try {
    process.kill(pid, 0);
    return true;
  } catch (err) {
    return err && err.code !== 'ESRCH';
  }
}

export function isPortClosed(host, port, timeoutMs = 200) {
  return new Promise((resolveClosed) => {
    const sock = net.createConnection({ host, port });
    let settled = false;
    const finish = (closed) => {
      if (settled) return;
      settled = true;
      try { sock.destroy(); } catch {}
      resolveClosed(closed);
    };
    sock.setTimeout(timeoutMs, () => finish(true));
    sock.once('connect', () => finish(false));
    sock.once('error', () => finish(true));
  });
}

function countOpenFDs(pid) {
  if (!Number.isInteger(pid) || pid <= 0) return null;
  try {
    const out = execFileSync('/usr/sbin/lsof', ['-p', String(pid)], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] });
    return Math.max(0, out.trim().split('\n').length - 1);
  } catch {
    return null;
  }
}

async function waitFor(predicate, timeoutMs = 4000, stepMs = 50) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (await predicate()) return true;
    await new Promise((r) => setTimeout(r, stepMs));
  }
  return Boolean(await predicate());
}

function sha256Hex(bufOrStr) {
  return createHash('sha256').update(bufOrStr).digest('hex');
}

function buildSyntheticQualificationRepo(baseDir) {
  const repoDir = join(baseDir, 'synth-daily-driver');
  mkdirSync(repoDir, { recursive: true });
  const gitEnv = {
    ...process.env,
    GIT_AUTHOR_NAME: 'Darkmatter Synthetic',
    GIT_AUTHOR_EMAIL: 'qual@example.invalid',
    GIT_COMMITTER_NAME: 'Darkmatter Synthetic',
    GIT_COMMITTER_EMAIL: 'qual@example.invalid',
    GIT_AUTHOR_DATE: '2026-12-25T10:00:00Z',
    GIT_COMMITTER_DATE: '2026-12-25T10:00:00Z',
  };
  const runGit = (...args) => execFileSync('git', ['-c', 'commit.gpgsign=false', ...args], {
    cwd: repoDir,
    env: gitEnv,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  }).trim();

  runGit('init', '-b', 'main');
  mkdirSync(join(repoDir, 'internal', 'core'), { recursive: true });
  mkdirSync(join(repoDir, 'cmd', 'app'), { recursive: true });
  writeFileSync(join(repoDir, '.gitignore'), '.decapod/data/*\n');
  writeFileSync(join(repoDir, 'go.mod'), 'module example.invalid/synthdaily\n\ngo 1.24\n');
  writeFileSync(join(repoDir, 'internal', 'core', 'core.go'), 'package core\n\nfunc Value() int { return 42 }\n');
  runGit('add', '.');
  runGit('commit', '-m', 'init synthetic core');
  const c1 = runGit('rev-parse', 'HEAD');

  writeFileSync(
    join(repoDir, 'cmd', 'app', 'main.go'),
    'package main\n\nimport "example.invalid/synthdaily/internal/core"\n\nfunc main() { _ = core.Value() }\n',
  );
  runGit('add', '.');
  runGit('commit', '-m', 'add synthetic app entrypoint');
  const c2 = runGit('rev-parse', 'HEAD');

  const dataDir = join(repoDir, '.decapod', 'data');
  mkdirSync(dataDir, { recursive: true });

  // Seed a minimal read-only SQLite custody DB + amnion_sessions row (Harness 1: codex)
  // using python3 sqlite3 (available on macOS and Linux CI) with zero external packages.
  const dbPath = join(dataDir, 'decapod.db');
  const pySeed = `
import sqlite3, sys
db_path, c2 = sys.argv[1], sys.argv[2]
conn = sqlite3.connect(db_path)
conn.executescript("""
CREATE TABLE tasks (
  id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT, priority TEXT,
  owner TEXT, assigned_to TEXT, created_at TEXT, updated_at TEXT
);
CREATE TABLE task_verification (
  todo_id TEXT PRIMARY KEY, last_verified_status TEXT, candidate_sha TEXT, updated_at TEXT
);
CREATE TABLE amnion_sessions (
  id TEXT PRIMARY KEY, repo_id TEXT, todo_ids_json TEXT, prompt TEXT,
  harness TEXT, model TEXT, state TEXT, run_id TEXT, created_at TEXT, updated_at TEXT
);
""")
conn.execute(
  "INSERT INTO tasks VALUES (?,?,?,?,?,?,?,?,?)",
  ("T-qual-128", "Qualify boot-to-work", "Synthetic task", "done", "high", "agent-qual", "agent-qual", "2026-12-25T10:00:00Z", "2026-12-25T10:05:00Z")
)
conn.execute(
  "INSERT INTO task_verification VALUES (?,?,?,?)",
  ("T-qual-128", "verified", c2, "2026-12-25T10:05:00Z")
)
conn.execute(
  "INSERT INTO amnion_sessions VALUES (?,?,?,?,?,?,?,?,?,?)",
  ("amn_qual_codex_1", "", '["T-qual-128"]', "QUAL128_AMNION_PROMPT_SECRET", "codex", "gpt-5.4", "verified", "run_128", "2026-12-25T10:00:00Z", "2026-12-25T10:02:00Z")
)
conn.commit()
conn.close()
`;
  execFileSync('python3', ['-c', pySeed, dbPath, c2], { stdio: 'pipe' });

  const syntheticTokenCanary = ['ghp', 'qual128synthetic012345678901234567'].join('_');
  // Seed snake_case opt-in Pincher host observations (Harness 2: claude-code + unknown cost + revision mismatch)
  const pincherObs = {
    sessions: [
      {
        session_id: 'pincher_qual_claude_1',
        harness: 'claude-code',
        adapter_id: 'pincher.observation.v1',
        adapter_kind: 'pincher_observation',
        provider: 'anthropic',
        model: 'claude-sonnet-4-6',
        repo_id: 'synth-daily-driver',
        task_id: 'T-qual-128',
        observed_revision: c2,
        freshness: 'observed',
        started_at: '2026-12-25T10:03:00Z',
        updated_at: '2026-12-25T10:04:30Z',
        cost_basis: 'included_subscription',
        raw_conversation: 'QUAL128_RAW_CONVERSATION_SECRET',
        hidden_reasoning: 'QUAL128_HIDDEN_REASONING_SECRET',
        spans: [
          {
            span_id: 'sp_q128_root',
            kind: 'model_call',
            title: 'Inspect daily-driver boundary',
            started_at: '2026-12-25T10:03:00Z',
            seq: 1,
            status: 'ok',
            duration_ms: 1900,
            duration_quality: 'observed',
            input_tokens: 3400,
            output_tokens: 480,
            token_quality: 'observed',
            raw_prompt: 'QUAL128_SPAN_PROMPT_SECRET',
          },
          {
            span_id: 'sp_q128_child',
            parent_span_id: 'sp_q128_root',
            kind: 'tool_call',
            title: `Check redaction ${syntheticTokenCanary}`,
            started_at: '2026-12-25T10:03:04Z',
            seq: 2,
            status: 'ok',
            duration_ms: 800,
            duration_quality: 'observed',
            tool_name: 'go test',
          },
        ],
      },
      {
        session_id: 'pincher_qual_unknown_2',
        harness: 'claude-code',
        provider: 'anthropic',
        model: 'claude-sonnet-4-6',
        freshness: 'stale',
        stale: true,
        cost_basis: 'unknown',
        spans: [
          {
            span_id: 'sp_q128_unk',
            kind: 'tool_call',
            title: 'Unbound exploratory check',
            seq: 1,
            status: 'ok',
          },
        ],
      },
      {
        session_id: 'pincher_qual_mismatch_3',
        harness: 'codex',
        provider: 'openai',
        model: 'gpt-5.4',
        repo_id: 'synth-daily-driver',
        task_id: 'T-qual-128',
        observed_revision: c1,
        freshness: 'observed',
        cost_basis: 'local_compute',
        spans: [
          {
            span_id: 'sp_q128_mm',
            kind: 'verified_outcome',
            title: 'Prior revision verification claim',
            seq: 1,
            status: 'ok',
            independently_verified: true,
          },
        ],
      },
    ],
  };
  writeFileSync(join(dataDir, 'pincher-observations.json'), JSON.stringify(pincherObs, null, 2));

  return {
    repoDir: realpathSync(repoDir),
    c1,
    c2,
  };
}

function redactHostPaths(text) {
  return String(text || '').replace(/\/(Users|home)\/[^/\s)"']+/g, '/<redacted-home>');
}

function inspectPackageProvenance(binPath, repoRoot) {
  const versionOut = redactHostPaths(
    execFileSync(binPath, ['--version'], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] }).trim(),
  );
  const compOut = execFileSync(binPath, ['components', '--json'], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] });
  const comp = JSON.parse(compOut);
  const redactedComponents = {};
  for (const [k, v] of Object.entries(comp.components || {})) {
    redactedComponents[k] = {
      available: Boolean(v.available),
      verified: Boolean(v.verified),
      version: v.version || '',
      commit: v.commit || '',
      sha256: v.sha256 || '',
      license: v.license || '',
      protocol: v.protocol || undefined,
      embedded_decapod: v.embedded_decapod || undefined,
      embedded_memoria: v.embedded_memoria || undefined,
    };
  }

  let macosApp = { checked: false, present: false };
  if (os.platform() === 'darwin') {
    const resolvedBin = realpathSync(binPath);
    const siblingApp = resolve(dirname(resolvedBin), '..', 'libexec', 'Darkmatter.app');
    if (existsSync(siblingApp)) {
      const plistPath = join(siblingApp, 'Contents', 'Info.plist');
      const exePath = join(siblingApp, 'Contents', 'MacOS', 'DarkmatterDesktop');
      let codesignOk = false;
      try {
        execFileSync('/usr/bin/codesign', ['--verify', '--deep', '--strict', siblingApp], { stdio: 'ignore' });
        codesignOk = true;
      } catch {
        codesignOk = false;
      }
      const plistText = existsSync(plistPath) ? readFileSync(plistPath, 'utf8') : '';
      macosApp = {
        checked: true,
        present: true,
        info_plist_present: existsSync(plistPath),
        desktop_executable_present: existsSync(exePath),
        codesign_verified: codesignOk,
        has_microphone_usage_desc: plistText.includes('NSMicrophoneUsageDescription'),
        has_speech_usage_desc: plistText.includes('NSSpeechRecognitionUsageDescription'),
      };
    }
  }

  let swiftSecurityOk = null;
  let swiftUpdatesOk = null;
  if (os.platform() === 'darwin' && existsSync(join(repoRoot, 'desktop', 'macos', 'test-security.sh'))) {
    try {
      execFileSync('/bin/bash', [join(repoRoot, 'desktop', 'macos', 'test-security.sh')], { stdio: 'pipe', timeout: 30000 });
      swiftSecurityOk = true;
    } catch {
      swiftSecurityOk = false;
    }
    try {
      execFileSync('/bin/bash', [join(repoRoot, 'desktop', 'macos', 'test-updates.sh')], { stdio: 'pipe', timeout: 30000 });
      swiftUpdatesOk = true;
    } catch {
      swiftUpdatesOk = false;
    }
  }

  const binStat = statSync(binPath);
  return {
    binary_sha256: sha256Hex(readFileSync(binPath)),
    binary_size_mb: Number((binStat.size / (1024 * 1024)).toFixed(2)),
    version_output: versionOut,
    bundle_mode: comp.mode || 'unknown',
    bundled: Boolean(comp.bundled),
    manifest_digest: comp.manifest_digest || '',
    notices_available: Boolean(comp.notices_available),
    notices_sha256: comp.notices_sha256 || '',
    components: redactedComponents,
    macos_app: macosApp,
    swift_security_isolation_passed: swiftSecurityOk,
    swift_update_rules_passed: swiftUpdatesOk,
  };
}

async function openCDPClient(port) {
  const ready = await waitFor(async () => {
    try {
      const r = await fetch(`http://127.0.0.1:${port}/json/list`);
      return r.ok;
    } catch {
      return false;
    }
  }, 15000, 100);
  if (!ready) throw new Error(`Chrome CDP port ${port} did not become ready`);
  const tabs = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
  const ws = new WebSocket(tabs[0].webSocketDebuggerUrl);
  let seq = 0;
  const pending = new Map();
  const pageErrors = [];
  ws.onmessage = (ev) => {
    const m = JSON.parse(ev.data);
    if (m.method === 'Runtime.exceptionThrown') pageErrors.push(m.params.exceptionDetails?.text || 'exception');
    if (m.id && pending.has(m.id)) {
      const { resolve: res, reject: rej } = pending.get(m.id);
      pending.delete(m.id);
      if (m.error) rej(new Error(m.error.message));
      else res(m.result);
    }
  };
  await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej; });
  const send = (method, params = {}) => new Promise((res, rej) => {
    const id = ++seq;
    pending.set(id, { resolve: res, reject: rej });
    ws.send(JSON.stringify({ id, method, params }));
  });
  const evalJs = async (expression) => {
    const r = await send('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true });
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.text || 'JS error');
    return r.result?.value;
  };
  return { ws, send, evalJs, pageErrors };
}

export async function runDailyDriverQualification({
  repoRoot = resolve(fileURLToPath(new URL('../..', import.meta.url))),
  binPath = '',
  targetLabel = '',
  runClass = 'quick',
  allowDirty = false,
  runBrowser = true,
  chromePath = process.env.CHROME_PATH || DEFAULT_CHROME,
} = {}) {
  const tmpWork = mkdtempSync(join(os.tmpdir(), 'dm-daily-qual-128-'));
  const fakeHome = join(tmpWork, 'home');
  mkdirSync(join(fakeHome, '.config'), { recursive: true });
  const spawnedChildren = [];

  const stopProc = (proc) => new Promise((resolveStop) => {
    if (!proc || proc.exitCode !== null) return resolveStop(proc?.exitCode ?? 0);
    proc.once('exit', (code) => resolveStop(code));
    try { proc.kill('SIGTERM'); } catch {}
    setTimeout(() => {
      if (proc.exitCode === null) {
        try { proc.kill('SIGKILL'); } catch {}
      }
      resolveStop(proc.exitCode);
    }, 4000);
  });

  try {
    const candidate = verifyCandidateAssets(repoRoot, { allowDirty });
    const synth = buildSyntheticQualificationRepo(tmpWork);

    let effectiveBin = binPath;
    let effectiveLabel = targetLabel;
    if (!effectiveBin) {
      effectiveBin = join(tmpWork, 'darkmatter-candidate');
      execFileSync('go', ['build', '-o', effectiveBin, './cmd/darkmatter'], {
        cwd: repoRoot,
        env: { ...process.env, CGO_ENABLED: '0' },
        stdio: 'pipe',
      });
      effectiveLabel = effectiveLabel || 'built_candidate';
    } else {
      effectiveLabel = effectiveLabel || 'installed_package';
    }

    const provenance = inspectPackageProvenance(effectiveBin, repoRoot);

    const childEnv = {
      ...process.env,
      HOME: fakeHome,
      XDG_CONFIG_HOME: join(fakeHome, '.config'),
      DARKMATTER_NO_DESKTOP: '1',
      DARKMATTER_DISABLE_HOST_BROWSER: '1',
    };

    // 1. Offline CLI / TUI zero-GUI path (#128 "Install once; operate through any supported interface")
    const tCli0 = performance.now();
    const queryStdout = execFileSync(effectiveBin, ['query', '--repo', synth.repoDir, '--rev', synth.c2, '--limit', '20'], {
      env: childEnv,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    const queryRes = JSON.parse(queryStdout);
    const tuiOut = execFileSync(effectiveBin, ['tui', '--repo', synth.repoDir, '--once', '--view', 'proofs', '--width', '120', '--height', '36'], {
      env: childEnv,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    const projOut = execFileSync(effectiveBin, ['--export-projection', '--repo', synth.repoDir, '--rev', synth.c2], {
      env: childEnv,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    const cliDurationMs = Number((performance.now() - tCli0).toFixed(2));
    const gitDirtyAfterCli = execFileSync('git', ['-C', synth.repoDir, 'status', '--porcelain'], { encoding: 'utf8' }).trim();
    const headlessCli = {
      passed: Boolean(
        queryRes.read_only === true
        && queryRes.revision?.sha === synth.c2
        && queryRes.evidence?.status === 'complete'
        && /proofs/i.test(tuiOut)
        && projOut.trim().startsWith('{')
        && gitDirtyAfterCli === '',
      ),
      duration_ms: cliDurationMs,
      query_revision_matched: queryRes.revision?.sha === synth.c2,
      evidence_status: queryRes.evidence?.status || 'unknown',
      tui_once_ok: /proofs/i.test(tuiOut),
      export_projection_ok: projOut.trim().startsWith('{'),
      checkout_unchanged: gitDirtyAfterCli === '',
      gui_launched: false,
    };

    const startServer = (args) => new Promise((res, rej) => {
      const t0 = performance.now();
      const proc = spawn(effectiveBin, args, {
        env: childEnv,
        stdio: ['ignore', 'pipe', 'pipe'],
      });
      spawnedChildren.push(proc);
      let buf = '';
      let errBuf = '';
      const timer = setTimeout(() => rej(new Error(`server start timeout: ${buf} ${errBuf}`)), 15000);
      proc.stderr.on('data', (d) => { errBuf += d.toString(); });
      proc.stdout.on('data', (d) => {
        buf += d.toString();
        const m = /http:\/\/127\.0\.0\.1:(\d+)/.exec(buf);
        if (m) {
          clearTimeout(timer);
          res({
            proc,
            pid: proc.pid,
            url: m[0],
            port: Number(m[1]),
            listen_ms: Number((performance.now() - t0).toFixed(2)),
          });
        }
      });
      proc.once('exit', (code) => {
        clearTimeout(timer);
        rej(new Error(`server exited early (${code}): ${buf} ${errBuf}`));
      });
    });

    // 2. Clean boot on synthetic local repo
    const srv1 = await startServer(['--repo', synth.repoDir, '--no-open', '--addr', '127.0.0.1:0']);
    const health = await (await fetch(`${srv1.url}/api/v1/health`)).json();
    const reposData = await (await fetch(`${srv1.url}/api/v1/repositories`)).json();
    const repoId = reposData.repositories?.[0]?.id || 'default';
    const diffResp = await fetch(`${srv1.url}/api/codebase/v1/diff?sha=${synth.c2}`);
    const diffText = await diffResp.text();
    const briefingResp = await fetch(`${srv1.url}/api/scene/v1/return-to-work-briefing`);

    // 3. Cross-harness execution inspection (#130 reconciled with #128)
    const chOffResp = await fetch(`${srv1.url}/api/v1/sessions/cross-harness?opt_in=false`);
    const chOff = await chOffResp.json();
    const chOnResp = await fetch(`${srv1.url}/api/v1/sessions/cross-harness?opt_in=true&rev=${synth.c2}`);
    const chOnRaw = await chOnResp.text();
    const chOn = JSON.parse(chOnRaw);
    const leakedSecrets = [
      'QUAL128_AMNION_PROMPT_SECRET',
      'QUAL128_RAW_CONVERSATION_SECRET',
      'QUAL128_HIDDEN_REASONING_SECRET',
      'QUAL128_SPAN_PROMPT_SECRET',
      ['ghp', 'qual128synthetic012345678901234567'].join('_'),
    ].filter((s) => chOnRaw.includes(s));

    const claudeBound = (chOn.sessions || []).find((s) => s.session_id === 'pincher_qual_claude_1');
    const unknownSess = (chOn.sessions || []).find((s) => s.session_id === 'pincher_qual_unknown_2');
    const mismatchSess = (chOn.sessions || []).find((s) => s.session_id === 'pincher_qual_mismatch_3');
    const snakeCaseDecoded = Boolean(claudeBound && claudeBound.task_id === 'T-qual-128' && claudeBound.revision_match === 'exact');
    const unknownCostStaysNull = unknownSess ? (unknownSess.usage?.cost_usd?.value === null && unknownSess.usage?.cost_usd?.status === 'unknown') : false;
    const revisionMismatchBlocked = mismatchSess ? (mismatchSess.revision_match === 'mismatch' && mismatchSess.verification?.exact_candidate_verified === false) : false;
    const strictCandidateChecks = effectiveLabel === 'built_candidate';
    const crossHarness = {
      passed: Boolean(
        chOffResp.status === 200
        && chOffResp.headers.get('x-darkmatter-secret-gate') === 'enforced'
        && chOff.opt_in_enabled === false
        && chOff.total_sessions === 1
        && chOnResp.status === 200
        && chOn.read_only === true
        && chOn.invariants?.grants_authority === false
        && chOn.invariants?.activity_equals_verification === false
        && chOn.invariants?.no_always_on_collector === true
        && leakedSecrets.length === 0
        && (chOn.total_sessions || 0) >= 2
        && (chOn.sessions || []).every((s) => typeof s.stable_ref === 'string' && s.stable_ref.startsWith('dm-ref:v1:'))
        && (!strictCandidateChecks || (snakeCaseDecoded && unknownCostStaysNull && revisionMismatchBlocked)),
      ),
      opt_in_off_sessions: chOff.total_sessions,
      opt_in_on_sessions: chOn.total_sessions,
      secret_gate_header: chOffResp.headers.get('x-darkmatter-secret-gate') || '',
      leaked_secrets_count: leakedSecrets.length,
      snake_case_pincher_decoded: snakeCaseDecoded,
      unknown_cost_stays_null: unknownSess ? unknownCostStaysNull : null,
      revision_mismatch_blocked: mismatchSess ? revisionMismatchBlocked : null,
      redacted_stable_refs_valid: (chOn.sessions || []).every((s) => typeof s.stable_ref === 'string' && s.stable_ref.startsWith('dm-ref:v1:')),
    };

    // 4. Darkmatter Pro commercial handoff verification (ZERO live payments!)
    const cloudSt = await (await fetch(`${srv1.url}/api/v1/cloud/status`)).json();
    const signupUrl = new URL(cloudSt.signup_url);
    const proHandoff = {
      passed: Boolean(
        signupUrl.origin === 'https://decapodlabs.ai'
        && signupUrl.searchParams.get('intent') === 'onboard'
        && signupUrl.searchParams.get('purchase_contract') === 'darkmatter_pro'
        && signupUrl.searchParams.get('source') === 'desktop'
        && cloudSt.authenticated === false,
      ),
      signup_url: cloudSt.signup_url,
      live_payment_triggered: false,
    };

    // 5. Optional real Headless Chrome CDP UI verification (palette, splits, PTY, browser, idle RAF)
    let browserCheck = { skipped: true, reason: 'no_browser_flag_or_chrome_missing' };
    let chrome = null;
    if (runBrowser && existsSync(chromePath)) {
      const cdpPort = 9700 + Math.floor(Math.random() * 200);
      chrome = spawn(chromePath, [
        '--headless=new',
        '--no-sandbox',
        `--remote-debugging-port=${cdpPort}`,
        `--user-data-dir=${join(tmpWork, 'chrome-profile')}`,
        'about:blank',
      ], { stdio: 'ignore' });
      spawnedChildren.push(chrome);
      const { ws, send, evalJs, pageErrors } = await openCDPClient(cdpPort);
      try {
        await send('Page.enable');
        await send('Runtime.enable');
        await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false });
        const nav0 = performance.now();
        await send('Page.navigate', { url: srv1.url });
        await evalJs(`new Promise((resolve, reject) => {
          const deadline = Date.now() + 15000;
          const poll = () => {
            if (document.querySelector('#workspace-app') && document.querySelector('#repr-segment button')) return resolve(true);
            if (Date.now() > deadline) return reject(new Error('workspace mount timeout'));
            setTimeout(poll, 25);
          };
          poll();
        })`);
        const coldInteractiveMs = Number((performance.now() - nav0).toFixed(2));
        // Allow Phase 2 progressive hydration and the 650ms demand-driven WebGL settle window
        // to complete before sampling steady-state idle RAF rate (target <= 2.0 Hz).
        await new Promise((r) => setTimeout(r, 1500));

        const idle2s = await evalJs(`new Promise((resolve) => {
          let n = 0;
          const orig = window.requestAnimationFrame;
          window.requestAnimationFrame = function(cb) { n += 1; return orig.call(window, cb); };
          setTimeout(() => { window.requestAnimationFrame = orig; resolve({ calls_2s: n, hz: Number((n / 2).toFixed(2)) }); }, 2000);
        })`);

        const palette = await evalJs(`(() => {
          const t0 = performance.now();
          window.dispatchEvent(new KeyboardEvent('keydown', { key: ':', bubbles: true, cancelable: true }));
          const open = !document.querySelector('#dm-command-palette-backdrop')?.classList.contains('hidden');
          const items = document.querySelectorAll('.dm-ws-palette-item').length;
          window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
          const closed = document.querySelector('#dm-command-palette-backdrop')?.classList.contains('hidden');
          return { open, closed, items, ack_ms: Number((performance.now() - t0).toFixed(2)) };
        })()`);

        const ptyUi = await evalJs(`(async () => {
          window.dispatchEvent(new KeyboardEvent('keydown', { key: '\`', code: 'Backquote', bubbles: true, cancelable: true }));
          await new Promise((r) => setTimeout(r, 750));
          const visible = !document.querySelector('#dm-terminal-dock')?.classList.contains('hidden');
          const hasXtermDom = Boolean(document.querySelector('#dm-terminal-dock .xterm'));
          return { visible, hasXtermDom };
        })()`);

        const browserDockVisible = await evalJs(`(async () => {
          window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', ctrlKey: true, shiftKey: true, bubbles: true, cancelable: true }));
          window.dispatchEvent(new KeyboardEvent('keydown', { key: 'b', metaKey: true, shiftKey: true, bubbles: true, cancelable: true }));
          await new Promise((r) => setTimeout(r, 150));
          return !document.querySelector('#dm-browser-dock')?.classList.contains('hidden');
        })()`);

        browserCheck = {
          skipped: false,
          passed: Boolean(
            idle2s.hz <= 2.0
            && palette.open
            && palette.closed
            && palette.items >= 10
            && ptyUi.visible
            && ptyUi.hasXtermDom
            && browserDockVisible
            && pageErrors.length === 0,
          ),
          cold_interactive_ms: coldInteractiveMs,
          idle_2s: idle2s,
          palette,
          pty_ui: ptyUi,
          isolated_browser_dock_visible: browserDockVisible,
          page_errors: pageErrors,
        };
      } finally {
        ws.close();
        await stopProc(chrome);
        chrome = null;
      }
    }

    // 6. Real repo-scoped PTY, process-tree measurement, continuity journal, SIGTERM reaping, and restart recovery
    const sess1 = await (await fetch(`${srv1.url}/api/v1/workstation/session`, { method: 'POST' })).json();
    const hdr1 = { 'X-Darkmatter-Workstation-Token': sess1.token, 'Content-Type': 'application/json' };
    let termSessions = (await (await fetch(`${srv1.url}/api/v1/terminal/sessions`, { headers: hdr1 })).json()).sessions || [];
    if (termSessions.length === 0) {
      const created = await (await fetch(`${srv1.url}/api/v1/terminal/sessions`, {
        method: 'POST',
        headers: hdr1,
        body: JSON.stringify({ repo_id: repoId, command: '/bin/sh', args: ['-i'] }),
      })).json();
      if (created.session) termSessions = [created.session];
    }
    const trackedPgids = termSessions.map((s) => s.pgid).filter((g) => Number.isInteger(g) && g > 0);
    const liveResources = await (await fetch(`${srv1.url}/api/v1/workstation/resources`, { headers: hdr1 })).json();
    const liveTree = sampleProcessTree(srv1.pid);
    const liveFDs = countOpenFDs(srv1.pid);

    const saveJ = await (await fetch(`${srv1.url}/api/v1/workstation/journal`, {
      method: 'PUT',
      headers: hdr1,
      body: JSON.stringify({
        scope: { local_user_id: 'qual128', account_id: 'local', canonical_repo_root: synth.repoDir },
        selected_repo_id: repoId,
        selected_revision: synth.c2,
        layout_mode: 'split-horizontal',
        split_ratio: 0.5,
        terminals: termSessions.map((s) => ({
          session_id: s.session_id,
          title: s.title,
          repo_id: s.repo_id,
          authority_profile: s.authority_profile || 'trusted_local_human_shell',
          saved_state: 'running',
        })),
        browser_tabs: [{ tab_id: 'b1', title: 'Docs', url: 'https://decapodlabs.ai/docs/darkmatter/?token=redact128' }],
      }),
    })).json();

    const jQuery = `user_id=qual128&account_id=local&repo_root=${encodeURIComponent(synth.repoDir)}`;
    const liveJ = await (await fetch(`${srv1.url}/api/v1/workstation/journal?${jQuery}`, { headers: hdr1 })).json();

    // Stop Server #1 via SIGTERM WHILE live PTY is running -> MUST reap entire PTY PGID & close port!
    const srv1Exit = await stopProc(srv1.proc);
    const srv1Dead = await waitFor(() => !isPidAlive(srv1.pid), 3000, 50);
    const srv1PortClosed = await waitFor(() => isPortClosed('127.0.0.1', srv1.port), 3000, 50);
    const allPgidsReaped = await waitFor(() => trackedPgids.every((g) => !isPgidAlive(g)), 3000, 50);

    // Restart Server #2 on same isolated HOME -> stale token rejected, journal restored truthfully as interrupted
    const srv2 = await startServer(['--repo', synth.repoDir, '--no-open', '--addr', '127.0.0.1:0']);
    const staleTokenResp = await fetch(`${srv2.url}/api/v1/terminal/sessions`, {
      headers: { 'X-Darkmatter-Workstation-Token': sess1.token },
    });
    const sess2 = await (await fetch(`${srv2.url}/api/v1/workstation/session`, { method: 'POST' })).json();
    const hdr2 = { 'X-Darkmatter-Workstation-Token': sess2.token, 'Content-Type': 'application/json' };
    const restJ = await (await fetch(`${srv2.url}/api/v1/workstation/journal?${jQuery}`, { headers: hdr2 })).json();
    const srv2Exit = await stopProc(srv2.proc);
    const srv2PortClosed = await waitFor(() => isPortClosed('127.0.0.1', srv2.port), 3000, 50);

    // 7. Read-only, Air-Gap, and Remote-View (expired/revoked/out-of-scope) negative controls & recovery
    const roSrv = await startServer(['--repo', synth.repoDir, '--read-only', '--no-open', '--addr', '127.0.0.1:0']);
    const roSess = await (await fetch(`${roSrv.url}/api/v1/workstation/session`, { method: 'POST' })).json();
    const roPtyResp = await fetch(`${roSrv.url}/api/v1/terminal/sessions`, {
      method: 'POST',
      headers: { 'X-Darkmatter-Workstation-Token': roSess.token, 'Content-Type': 'application/json' },
      body: JSON.stringify({ repo_id: repoId }),
    });
    await stopProc(roSrv.proc);
    const roPortClosed = await waitFor(() => isPortClosed('127.0.0.1', roSrv.port), 3000, 50);

    const agSrv = await startServer(['--repo', synth.repoDir, '--air-gap', '--no-open', '--addr', '127.0.0.1:0']);
    const agCloudResp = await fetch(`${agSrv.url}/api/v1/cloud/status`);
    const agSnapResp = await fetch(`${agSrv.url}/api/v1/snapshot`);
    await stopProc(agSrv.proc);
    const agPortClosed = await waitFor(() => isPortClosed('127.0.0.1', agSrv.port), 3000, 50);

    const tokValid = 'dm_qual128_valid_token_0123456789abcdef';
    const tokExpired = 'dm_qual128_expired_tok_0123456789abcdef';
    const tokRevoked = 'dm_qual128_revoked_tok_0123456789abcdef';
    const rvAuditPath = join(tmpWork, 'remote-audit.jsonl');
    const rvCfgPath = join(tmpWork, 'remote-view.json');
    const nowMs = Date.now();
    writeFileSync(rvCfgPath, JSON.stringify({
      schema_version: 'darkmatter.remote_view.v1',
      enabled: true,
      org_id: 'org-qual-128',
      audit_log_path: rvAuditPath,
      tokens: [
        {
          token_id: 'tok-valid',
          token_sha256: sha256Hex(tokValid),
          principal: 'qual@example.invalid',
          org_id: 'org-qual-128',
          allowed_repos: [repoId],
          expires_at: new Date(nowMs + 3600_000).toISOString(),
        },
        {
          token_id: 'tok-expired',
          token_sha256: sha256Hex(tokExpired),
          principal: 'expired@example.invalid',
          org_id: 'org-qual-128',
          allowed_repos: [repoId],
          expires_at: new Date(nowMs - 3600_000).toISOString(),
        },
        {
          token_id: 'tok-revoked',
          token_sha256: sha256Hex(tokRevoked),
          principal: 'revoked@example.invalid',
          org_id: 'org-qual-128',
          allowed_repos: [repoId],
          expires_at: new Date(nowMs + 3600_000).toISOString(),
          revoked: true,
        },
      ],
    }), { mode: 0o600 });

    const rvSrv = await startServer(['--repo', synth.repoDir, '--remote-view-config', rvCfgPath, '--no-open', '--addr', '127.0.0.1:0']);
    const rvMissing = await fetch(`${rvSrv.url}/api/v1/snapshot?repo=${encodeURIComponent(repoId)}`);
    const rvExpired = await fetch(`${rvSrv.url}/api/v1/snapshot?repo=${encodeURIComponent(repoId)}`, { headers: { Authorization: `Bearer ${tokExpired}` } });
    const rvRevoked = await fetch(`${rvSrv.url}/api/v1/snapshot?repo=${encodeURIComponent(repoId)}`, { headers: { Authorization: `Bearer ${tokRevoked}` } });
    const rvWrongRepo = await fetch(`${rvSrv.url}/api/v1/snapshot?repo=unauthorized-repo`, { headers: { Authorization: `Bearer ${tokValid}` } });
    const rvTermDenied = await fetch(`${rvSrv.url}/api/v1/workstation/session`, { method: 'POST', headers: { Authorization: `Bearer ${tokValid}` } });
    const rvTermListDenied = await fetch(`${rvSrv.url}/api/v1/terminal/sessions`, { headers: { Authorization: `Bearer ${tokValid}` } });
    const rvRecovered = await fetch(`${rvSrv.url}/api/v1/snapshot?repo=${encodeURIComponent(repoId)}`, { headers: { Authorization: `Bearer ${tokValid}` } });
    await stopProc(rvSrv.proc);
    const rvPortClosed = await waitFor(() => isPortClosed('127.0.0.1', rvSrv.port), 3000, 50);
    const rvAuditText = existsSync(rvAuditPath) ? readFileSync(rvAuditPath, 'utf8') : '';
    const rvAuditRawTokenLeaked = [tokValid, tokExpired, tokRevoked].some((t) => rvAuditText.includes(t));

    const continuityAndCleanup = {
      passed: Boolean(
        termSessions.length >= 1
        && termSessions.every((s) => s.grants_governed_proof === false)
        && Boolean(saveJ.ok)
        && liveJ.status === 'restored'
        && (liveJ.journal?.terminals || []).some((t) => t.reconciled_state === 'live_reattachable')
        && !(liveJ.journal?.browser_tabs?.[0]?.url || '').includes('redact128')
        && srv1Exit === 0
        && srv1Dead
        && srv1PortClosed
        && allPgidsReaped
        && staleTokenResp.status === 401
        && restJ.status === 'restored'
        && (restJ.journal?.terminals || []).some((t) => t.reconciled_state === 'interrupted')
        && restJ.journal?.implicit_rerun_blocked === true
        && !(restJ.journal?.browser_tabs?.[0]?.url || '').includes('redact128')
        && srv2Exit === 0
        && srv2PortClosed
        && roPortClosed
        && agPortClosed
        && rvPortClosed,
      ),
      live_terminal_sessions: termSessions.length,
      tracked_pty_pgids_count: trackedPgids.length,
      live_server_process_count: liveTree.length,
      live_server_rss_mb: Number((liveTree.reduce((a, p) => a + p.rss_kb, 0) / 1024).toFixed(2)),
      live_server_open_fds: liveFDs,
      live_goroutines: liveResources.goroutines || 0,
      live_heap_mb: Number(((liveResources.heap_alloc_bytes || 0) / (1024 * 1024)).toFixed(2)),
      shutdown_exit_code: srv1Exit,
      zero_leaked_child_processes: srv1Dead && allPgidsReaped,
      zero_orphan_sockets: srv1PortClosed && srv2PortClosed && roPortClosed && agPortClosed && rvPortClosed,
      stale_token_after_restart_status: staleTokenResp.status,
      reconciled_after_restart_interrupted: (restJ.journal?.terminals || []).some((t) => t.reconciled_state === 'interrupted'),
      secret_query_stripped: !(restJ.journal?.browser_tabs?.[0]?.url || '').includes('redact128'),
    };

    const offlineAuthRecovery = {
      passed: Boolean(
        roPtyResp.status === 403
        && agCloudResp.status === 403
        && agSnapResp.status === 200
        && rvMissing.status === 401
        && rvExpired.status === 401
        && rvRevoked.status === 401
        && rvWrongRepo.status === 403
        && (rvTermDenied.status === 403 || rvTermDenied.status === 405)
        && (rvTermListDenied.status === 403 || rvTermListDenied.status === 404)
        && rvRecovered.status === 200
        && !rvAuditRawTokenLeaked,
      ),
      read_only_pty_status: roPtyResp.status,
      air_gap_cloud_status: agCloudResp.status,
      air_gap_offline_snapshot_status: agSnapResp.status,
      remote_missing_token_status: rvMissing.status,
      remote_expired_token_status: rvExpired.status,
      remote_revoked_token_status: rvRevoked.status,
      remote_wrong_repo_status: rvWrongRepo.status,
      remote_workstation_denied_status: rvTermDenied.status,
      remote_terminal_list_denied_status: rvTermListDenied.status,
      remote_valid_token_recovery_status: rvRecovered.status,
      remote_audit_leaked_raw_token: rvAuditRawTokenLeaked,
    };

    const bootAndDrilldown = {
      passed: Boolean(
        health.status === 'ok'
        && health.read_only === true
        && diffResp.status === 200
        && diffText.includes('cmd/app/main.go')
        && briefingResp.status === 200,
      ),
      server_listen_ms: srv1.listen_ms,
      health_mode: health.mode,
      diff_status: diffResp.status,
      briefing_status: briefingResp.status,
    };

    const unverifiedOrBlockedItems = [
      {
        id: 'human_daily_driver_session',
        status: 'UNVERIFIED',
        reason: 'Automated synthetic qualification cannot substitute for sustained human daily-use evaluation or founder adoption.',
      },
      {
        id: 'interactive_notarized_gui_dmg_launch',
        status: 'UNVERIFIED',
        reason: 'Headless qualification verifies Darkmatter.app codesign, Info.plist, Swift policy tests, and loopback server+Chrome UI; interactive macOS WindowServer launch/dictation/update-relaunch requires a live desktop user session.',
      },
    ];
    if (provenance.components?.pincher?.embedded_decapod && provenance.components?.decapod?.version
      && provenance.components.pincher.embedded_decapod !== provenance.components.decapod.version) {
      unverifiedOrBlockedItems.push({
        id: 'pincher_embedded_decapod_diamond_skew',
        status: 'BLOCKED_UPSTREAM',
        reason: `Bundled pincher embeds decapod ${provenance.components.pincher.embedded_decapod} while bundled decapod is ${provenance.components.decapod.version}.`,
      });
    }

    const report = {
      schema_version: DAILY_DRIVER_QUAL_SCHEMA,
      synthetic_only: true,
      run_class: runClass,
      target: effectiveLabel,
      platform: {
        os: os.platform(),
        arch: os.arch(),
        cpus: os.cpus().length,
      },
      candidate_revision: candidate.candidate_revision,
      asset_manifest_sha256: candidate.asset_manifest_sha256,
      provenance,
      headless_cli: headlessCli,
      boot_and_drilldown: bootAndDrilldown,
      browser_interactive: browserCheck,
      cross_harness: crossHarness,
      pro_commercial_handoff: proHandoff,
      continuity_and_cleanup: continuityAndCleanup,
      offline_auth_recovery: offlineAuthRecovery,
      human_daily_use_evaluation: {
        automated_proof_only: true,
        founder_adoption_claimed: false,
        status: 'unverified_requires_human_daily_use_session',
        note: 'Automated qualification proves technical boot-to-work behavior on synthetic data; human daily-use friction and adoption must be recorded separately.',
      },
      unverified_or_blocked_items: unverifiedOrBlockedItems,
      passed: Boolean(
        headlessCli.passed
        && bootAndDrilldown.passed
        && (browserCheck.skipped || browserCheck.passed)
        && crossHarness.passed
        && proHandoff.passed
        && continuityAndCleanup.passed
        && offlineAuthRecovery.passed
        && (provenance.swift_security_isolation_passed !== false)
        && (provenance.swift_update_rules_passed !== false),
      ),
    };

    validatePublicSyntheticReport(report);
    return report;
  } finally {
    for (const proc of spawnedChildren) {
      await stopProc(proc);
    }
    rmSync(tmpWork, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
  }
}

const isMain = process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (isMain) {
  const args = process.argv.slice(2);
  const getArg = (flag, fallback) => {
    const idx = args.indexOf(flag);
    return idx >= 0 && args[idx + 1] ? args[idx + 1] : fallback;
  };
  const outPath = getArg('--out', '');
  const report = await runDailyDriverQualification({
    binPath: getArg('--bin', ''),
    targetLabel: getArg('--target', ''),
    runClass: getArg('--mode', 'quick'),
    allowDirty: args.includes('--allow-dirty'),
    runBrowser: !args.includes('--no-browser'),
  });
  const jsonText = `${JSON.stringify(report, null, 2)}\n`;
  if (outPath) {
    mkdirSync(dirname(resolve(outPath)), { recursive: true });
    writeFileSync(resolve(outPath), jsonText);
  }
  process.stdout.write(jsonText);
  if (!report.passed) process.exit(1);
}
