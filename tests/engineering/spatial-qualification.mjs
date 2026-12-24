#!/usr/bin/env node
import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import http from 'node:http';
import os from 'node:os';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { exportSharedFrontend } from '../../tools/export-shared-frontend.mjs';
import { decoy, digest, generate, mobile, rules, target } from './estate.mjs';
import { desktop, inject } from './hosts.mjs';
import { transport } from './transport.mjs';

export const SPATIAL_QUALIFICATION_SCHEMA = 'darkmatter.spatial_qualification.v1';

export const REQUIRED_SPATIAL_TEST_MODULES = Object.freeze([
  'investigation.test.mjs',
  'shared_release_conformance.test.mjs',
  'workspace_webgl_fallback.test.mjs',
  'workspace_historical_dependencies.test.mjs',
  'workspace_source_context_17_18.test.mjs',
  'workstation_shell.test.mjs',
  'workstation_commands.test.mjs',
  'workstation_perf.test.mjs',
  'terminal_browser_surface.test.mjs',
]);

export const CANDIDATE_RUNTIME_EXTRAS = Object.freeze([
  'morphogenesis/local_http_adapter.js',
  'morphogenesis/workstation_perf.js',
  'morphogenesis/workstation_shell.js',
  'morphogenesis/workstation_commands.js',
  'morphogenesis/terminal_surface.js',
  'morphogenesis/browser_surface.js',
  'amnion-ui.js',
]);

export const RUN_CLASSES = Object.freeze(['quick', 'scale', 'device']);

export function enumerateSpatialTestModules(repoRoot, requiredModules = REQUIRED_SPATIAL_TEST_MODULES) {
  const morphDir = join(repoRoot, 'web', 'morphogenesis');
  if (!existsSync(morphDir)) {
    throw new Error(`Spatial test directory missing: ${morphDir}`);
  }
  const modules = readdirSync(morphDir, { withFileTypes: true })
    .filter((entry) => entry.isFile() && entry.name.endsWith('.test.mjs'))
    .map((entry) => entry.name)
    .sort((a, b) => (a < b ? -1 : a > b ? 1 : 0));

  if (modules.length === 0) {
    throw new Error('Spatial test suite is empty: no *.test.mjs modules found under web/morphogenesis');
  }
  const present = new Set(modules);
  const missing = requiredModules.filter((name) => !present.has(name));
  if (missing.length > 0) {
    throw new Error(`Required spatial test module(s) omitted: ${missing.join(', ')}`);
  }
  return modules.map((name) => join('web', 'morphogenesis', name));
}

export function verifyCandidateAssets(repoRoot, { expectedCommit = '', allowDirty = false } = {}) {
  const headCommit = expectedCommit
    || execFileSync('git', ['rev-parse', 'HEAD'], { cwd: repoRoot, encoding: 'utf8' }).trim();
  if (!/^[0-9a-f]{40}$/.test(headCommit)) {
    throw new Error(`Candidate commit must be a full 40-hex SHA, got ${headCommit}`);
  }
  const exported = exportSharedFrontend({
    repoRoot,
    writeFiles: false,
    sourceCommit: headCommit,
  });
  const { manifest } = exported;
  const rendererFiles = {};
  const checkedNames = [
    ...manifest.allowlist.map((name) => `morphogenesis/${name}`),
    ...CANDIDATE_RUNTIME_EXTRAS,
  ];

  const mismatches = [];
  for (const rel of checkedNames) {
    const diskBytes = readFileSync(join(repoRoot, 'web', rel));
    const diskSha = digest(diskBytes);
    rendererFiles[`web/${rel}`] = diskSha;

    const baseName = rel.split('/').at(-1);
    if (manifest.files[baseName] && manifest.files[baseName].sha256 !== diskSha) {
      mismatches.push(`manifest hash mismatch for web/${rel}`);
    }
    if (!allowDirty) {
      let gitBytes;
      try {
        gitBytes = execFileSync('git', ['show', `${headCommit}:web/${rel}`], { cwd: repoRoot, maxBuffer: 8 << 20 });
      } catch {
        mismatches.push(`missing committed candidate asset web/${rel} at ${headCommit}`);
        continue;
      }
      const gitSha = digest(gitBytes);
      if (gitSha !== diskSha) {
        mismatches.push(`asset hash mismatch for web/${rel}: disk=${diskSha.slice(0, 12)} commit=${gitSha.slice(0, 12)}`);
      }
    }
  }
  if (mismatches.length > 0) {
    throw new Error(`Candidate asset verification failed:\n- ${mismatches.join('\n- ')}`);
  }
  return {
    candidate_revision: headCommit,
    dirty_worktree_allowed: Boolean(allowDirty),
    asset_manifest_sha256: exported.manifestSha256,
    allowlist_count: manifest.allowlist.length,
    renderer_files: rendererFiles,
    manifest,
  };
}

export function verifyNotReusedResult(report, candidate) {
  if (!report || typeof report !== 'object') {
    throw new Error('Qualification report missing or malformed');
  }
  if (report.candidate_revision !== candidate.candidate_revision) {
    throw new Error(
      `Reused qualification result rejected: report revision ${report.candidate_revision} != candidate ${candidate.candidate_revision}`,
    );
  }
  if (report.asset_manifest_sha256 !== candidate.asset_manifest_sha256) {
    throw new Error(
      `Reused qualification result rejected: manifest hash ${report.asset_manifest_sha256} != candidate ${candidate.asset_manifest_sha256}`,
    );
  }
  const repFiles = report.renderer_files || {};
  for (const [file, sha] of Object.entries(candidate.renderer_files || {})) {
    if (repFiles[file] !== sha) {
      throw new Error(`Reused qualification result rejected: file hash mismatch for ${file}`);
    }
  }
  return true;
}

export function validatePublicSyntheticReport(report) {
  const serialized = JSON.stringify(report);
  const forbidden = [
    /\/Users\/[^/]+\//i,
    /\/home\/[^/]+\//i,
    /ghp_[A-Za-z0-9_]+/,
    /Bearer\s+[A-Za-z0-9._~+/=-]+/i,
  ];
  for (const re of forbidden) {
    if (re.test(serialized)) {
      throw new Error(`Public qualification report leaked forbidden host/secret pattern: ${re}`);
    }
  }
  if (report.synthetic_only !== true) {
    throw new Error('Public qualification report must explicitly mark synthetic_only: true');
  }
  if (!RUN_CLASSES.includes(report.run_class)) {
    throw new Error(`Invalid run_class ${report.run_class}; expected one of ${RUN_CLASSES.join(', ')}`);
  }
  return true;
}

export function runSpatialTestSuite(repoRoot, modules) {
  const start = performance.now();
  let output;
  try {
    output = execFileSync(process.execPath, ['--test', '--test-concurrency=1', ...modules], {
      cwd: repoRoot,
      encoding: 'utf8',
      maxBuffer: 32 << 20,
      stdio: ['ignore', 'pipe', 'pipe'],
    });
  } catch (err) {
    const tail = String(err?.stdout || '').slice(-2000);
    const errTail = String(err?.stderr || '').slice(-1000);
    throw new Error(`Spatial suite exited ${err?.status}:\n${tail}\n${errTail}`);
  }
  const passMatch = output.match(/ℹ pass (\d+)/);
  const failMatch = output.match(/ℹ fail (\d+)/);
  const totalMatch = output.match(/ℹ tests (\d+)/);
  const passed = passMatch ? Number(passMatch[1]) : 0;
  const failed = failMatch ? Number(failMatch[1]) : 0;
  const total = totalMatch ? Number(totalMatch[1]) : 0;
  assert.ok(total > 0 && failed === 0 && passed === total, `Spatial suite failed: pass=${passed} fail=${failed} total=${total}`);
  return {
    module_count: modules.length,
    modules,
    tests_total: total,
    tests_passed: passed,
    tests_failed: failed,
    duration_ms: Math.round(performance.now() - start),
  };
}

async function waitHttp(url, timeoutMs = 15000) {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const r = await fetch(url);
      if (r.ok) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 80));
  }
  throw new Error(`Timed out waiting for ${url}`);
}

async function openCDPClient(cdpPort) {
  await waitHttp(`http://127.0.0.1:${cdpPort}/json/list`);
  const tabs = await (await fetch(`http://127.0.0.1:${cdpPort}/json/list`)).json();
  const ws = new WebSocket(tabs[0].webSocketDebuggerUrl);
  let seq = 0;
  const pending = new Map();
  const pageErrors = [];
  const consoleErrors = [];
  ws.onmessage = (ev) => {
    const m = JSON.parse(ev.data);
    if (m.method === 'Runtime.exceptionThrown') {
      const desc = m.params.exceptionDetails?.exception?.description || m.params.exceptionDetails?.text || 'exception';
      pageErrors.push(desc);
    }
    if (m.method === 'Runtime.consoleAPICalled' && m.params?.type === 'error') {
      consoleErrors.push((m.params.args || []).map((a) => a.value ?? a.description ?? '').join(' '));
    }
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
    if (r.exceptionDetails) {
      throw new Error(r.exceptionDetails.exception?.description || r.exceptionDetails.text || 'JS eval error');
    }
    return r.result?.value;
  };
  return { ws, send, evalJs, pageErrors, consoleErrors };
}

export async function runCandidateBrowserJourney({
  repoRoot,
  candidate,
  seed = 1,
  chromePath = process.env.CHROME_PATH || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  inputMode = 'keyboard',
  fault = '',
} = {}) {
  assert.ok(['keyboard', 'touch'].includes(inputMode), `Unsupported inputMode: ${inputMode}`);
  assert.ok(['', 'decoy', 'stale', 'changed-line'].includes(fault), `Unsupported fault control: ${fault}`);
  if (!existsSync(chromePath)) {
    throw new Error(`Chrome binary not found at ${chromePath}`);
  }
  const fixture = generate(seed, 'small');
  const read = transport(fixture);
  const host = desktop(read, fixture.manifest.revisions.C);
  const viewport = seed % 2 ? { width: 1440, height: 900 } : { width: 1024, height: 768 };

  const servedAssetHashes = {};
  const failedAssetRequests = [];
  let savedWorkspace = null;
  let missingAuthRequested = false;
  let staleResponseInjected = false;
  let wrongRepoBlocked = false;
  let staleCustodyArmed = fault === 'stale';

  const html = `<!doctype html><meta charset="utf-8"><link rel="stylesheet" href="/morphogenesis/workspace.css">
<style>body{margin:0;background:#070b13;color:#fff}main{height:calc(100vh - 22px)}</style>
<header>Fixture data · synthetic qualification</header><main></main>
<script type="module">
import { mountWorkspace } from '/morphogenesis/workspace_shell.js';
import { createLocalHttpAdapter } from '/morphogenesis/local_http_adapter.js';
const adapter = createLocalHttpAdapter({ baseUrl: '' });
window.__DM_MOUNT__ = mountWorkspace({
  rootEl: document.querySelector('main'),
  adapter,
  initialView: 'galaxy',
  exposeDiagnostics: true,
  theme: '${seed % 2 ? 'dark' : 'light'}',
});
</script>`;

  const server = http.createServer((req, res) => {
    const url = new URL(req.url, 'http://127.0.0.1');
    if (url.pathname === '/') {
      res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
      res.end(html);
      return;
    }
    if (url.pathname.startsWith('/morphogenesis/') || url.pathname === '/amnion-ui.js') {
      const rel = url.pathname.slice(1);
      const fullPath = join(repoRoot, 'web', rel);
      const expectedSha = candidate.renderer_files[`web/${rel}`];
      if (!expectedSha || !existsSync(fullPath)) {
        failedAssetRequests.push({ path: url.pathname, reason: !expectedSha ? 'unverified_asset' : 'missing_file' });
        res.writeHead(404);
        res.end('not found');
        return;
      }
      const bytes = readFileSync(fullPath);
      const actualSha = digest(bytes);
      if (actualSha !== expectedSha) {
        failedAssetRequests.push({ path: url.pathname, reason: 'sha256_mismatch' });
        res.writeHead(500);
        res.end('asset hash mismatch');
        return;
      }
      servedAssetHashes[`web/${rel}`] = actualSha;
      const contentType = rel.endsWith('.css') ? 'text/css; charset=utf-8' : 'text/javascript; charset=utf-8';
      res.writeHead(200, { 'Content-Type': contentType });
      res.end(bytes);
      return;
    }
    if (url.pathname === '/api/control/missing-auth') {
      missingAuthRequested = true;
      res.writeHead(401, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({ error: 'unauthorized', message: 'Authorization required.' }));
      return;
    }
    if (url.pathname === '/api/control/stale-diff') {
      staleResponseInjected = true;
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        repo_id: mobile,
        repository: mobile,
        sha: fixture.manifest.revisions.A.sha,
        tree_sha: fixture.manifest.revisions.A.tree_sha,
        parent_sha: '',
        comparison: 'root',
        offset: 0,
        diff: 'diff --git a/x b/x\n',
      }));
      return;
    }
    if (url.pathname === '/api/control/wrong-repo') {
      wrongRepoBlocked = true;
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        repo_id: decoy,
        repository: decoy,
        sha: fixture.manifest.revisions.B.sha,
        tree_sha: fixture.manifest.revisions.B.tree_sha,
        parent_sha: fixture.manifest.revisions.B.parent,
        comparison: 'first_parent',
        offset: 0,
        diff: 'diff --git a/audio/exporter.mjs b/audio/exporter.mjs\n',
      }));
      return;
    }

    const chunks = [];
    req.on('data', (c) => chunks.push(c));
    req.on('end', () => {
      const rawBody = Buffer.concat(chunks).toString('utf8');
      const parsedBody = rawBody ? JSON.parse(rawBody) : null;
      if (url.pathname === '/api/investigations/v1' && parsedBody) {
        savedWorkspace = parsedBody.workspace;
      }
      const payload = host.respond(url, parsedBody);
      if (fault === 'changed-line' && payload && typeof payload.diff === 'string' && payload.sha === fixture.manifest.revisions.B.sha) {
        payload.diff = payload.diff.replace(rules.B, 'return gap >= 9999 ? 111 : gap; // mutated-line-control');
      }
      if (staleCustodyArmed && payload && inject(payload, 'stale', fixture.manifest.records.B.task)) {
        staleCustodyArmed = false;
      }
      res.writeHead(payload ? 200 : 404, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(payload || { error: 'not_found' }));
    });
  });

  await new Promise((res) => server.listen(0, '127.0.0.1', res));
  const { port } = server.address();
  const baseUrl = `http://127.0.0.1:${port}`;
  const cdpPort = 9400 + Math.floor(Math.random() * 400);
  const chromeProfile = mkdtempSync(join(os.tmpdir(), 'dm-qual-chrome-'));
  const chrome = spawn(chromePath, [
    '--headless=new',
    '--no-sandbox',
    '--enable-unsafe-swiftshader',
    '--use-angle=swiftshader',
    `--remote-debugging-port=${cdpPort}`,
    `--user-data-dir=${chromeProfile}`,
    'about:blank',
  ], { stdio: 'ignore' });

  try {
    const { ws, send, evalJs, pageErrors, consoleErrors } = await openCDPClient(cdpPort);
    await send('Page.enable');
    await send('Runtime.enable');
    await send('Emulation.setDeviceMetricsOverride', {
      width: viewport.width,
      height: viewport.height,
      deviceScaleFactor: 1,
      mobile: inputMode === 'touch',
    });
    if (inputMode === 'touch') {
      await send('Emulation.setTouchEmulationEnabled', { enabled: true, maxTouchPoints: 2 });
    }
    await send('Page.navigate', { url: baseUrl });

    const waitAllWorkspaces = () => evalJs(`new Promise((resolve, reject) => {
      const deadline = Date.now() + 20000;
      const poll = () => {
        const label = document.querySelector('#estate-label')?.textContent || '';
        const wsApi = window.__DARKMATTER_WORKSPACE__;
        if (label.includes('All Workspaces') && wsApi?.store) return resolve(true);
        if (Date.now() > deadline) return reject(new Error('All Workspaces timeout: ' + label));
        setTimeout(poll, 40);
      };
      poll();
    })`);

    try {
      await waitAllWorkspaces();
    } catch (err) {
      throw new Error(
        `${err.message} | failedAssets=${JSON.stringify(failedAssetRequests)} pageErrors=${JSON.stringify(pageErrors)} consoleErrors=${JSON.stringify(consoleErrors)}`,
      );
    }

    const tapOrActivate = async (selectorOrFinderJs, label = '') => {
      const box = await evalJs(`new Promise((resolve, reject) => {
        const deadline = Date.now() + 8000;
        const poll = () => {
          const el = (${selectorOrFinderJs});
          if (el) {
            el.scrollIntoView({ block: 'center', inline: 'center' });
            const r = el.getBoundingClientRect();
            return resolve({ x: Math.round(r.left + r.width / 2), y: Math.round(r.top + r.height / 2), tag: el.tagName });
          }
          if (Date.now() > deadline) {
            return reject(new Error('element not found for interaction: ' + ${JSON.stringify(label || selectorOrFinderJs)}));
          }
          setTimeout(poll, 40);
        };
        poll();
      })`);
      if (inputMode === 'touch') {
        await send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [{ x: box.x, y: box.y }] });
        await send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
      } else {
        await evalJs(`(() => {
          const el = (${selectorOrFinderJs});
          if (!el) throw new Error('element vanished before click: ' + ${JSON.stringify(label || selectorOrFinderJs)});
          el.focus?.();
          el.click();
        })()`);
      }
    };

    const focusSnapshot = () => evalJs(`(() => {
      const el = document.activeElement;
      const st = window.__DARKMATTER_WORKSPACE__?.store;
      return {
        activeTag: el?.tagName?.toLowerCase() || '',
        activeId: el?.id || '',
        activeClass: typeof el?.className === 'string' ? el.className : '',
        activePaneId: st?.activePaneId || '',
        representation: st?.getActivePane?.()?.representation || '',
        scaleMode: st?.scaleMode || '',
        viewport: { width: window.innerWidth, height: window.innerHeight },
      };
    })()`);

    const steps = [];

    // Step 1: Select Lantern Audio -> reader-mobile among similarly named choices via visible chooser.
    await tapOrActivate(`document.querySelector('#btn-estate')`);
    await new Promise((r) => setTimeout(r, 150));
    const estateItems = await evalJs(`[...document.querySelectorAll('.estate-item')].map(el => el.textContent.trim())`);
    for (const key of ['platform-infra', 'catalog-deploy', 'catalog-api', 'reader-mobile']) {
      assert.ok(estateItems.some((n) => n.includes(`lantern-audio/${key}`)), `Missing lantern-audio/${key} in chooser`);
    }
    assert.ok(estateItems.some((n) => n.includes(decoy)), `Missing decoy ${decoy} in chooser`);

    const chosenRepoTarget = fault === 'decoy' ? decoy : mobile;
    if (inputMode === 'keyboard') {
      await evalJs(`(() => {
        const el = [...document.querySelectorAll('.estate-item')].find(e => e.textContent.includes(${JSON.stringify(chosenRepoTarget)}));
        if (!el) throw new Error('missing chooser item ' + ${JSON.stringify(chosenRepoTarget)});
        el.focus();
        el.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }));
        el.click();
      })()`);
    } else {
      await tapOrActivate(`[...document.querySelectorAll('.estate-item')].find(e => e.textContent.includes(${JSON.stringify(chosenRepoTarget)}))`);
    }

    await evalJs(`new Promise((resolve, reject) => {
      const deadline = Date.now() + 15000;
      const poll = () => {
        const st = window.__DARKMATTER_WORKSPACE__.store;
        if (st.scaleMode !== 'galaxy' && !st.loading && st.repoKey) return resolve(true);
        if (Date.now() > deadline) return reject(new Error('repository selection timeout'));
        setTimeout(poll, 40);
      };
      poll();
    })`);

    const repoState = await evalJs(`(() => {
      const st = window.__DARKMATTER_WORKSPACE__.store;
      return {
        repoKey: st.repoKey,
        repository: st.model?.repository || '',
        edges: (st.model?.edges || []).map((e) => [e.from, e.to, e.edgeKind || e.edge_kind || 'import']),
      };
    })()`);
    assert.equal(repoState.repoKey, mobile, `Repository selection diverged: expected ${mobile}, got ${repoState.repoKey}`);
    assert.equal(repoState.repository, mobile);
    assert.ok(repoState.edges.some(([f, t, k]) => f === 'book' && t === 'audio' && k === 'import'));
    assert.ok(repoState.edges.some(([f, t, k]) => f === 'interview' && t === 'audio' && k === 'import'));
    assert.ok(repoState.edges.every(([, , k]) => k !== 'infra_provisions'));
    steps.push({ name: 'select_reader_mobile', focus: await focusSnapshot() });

    // Step 2: Follow both callers (book -> audio, interview -> audio) and audio via visible Architecture outline.
    const outlineTitles = [];
    for (const title of ['book -> audio', 'interview -> audio', 'audio']) {
      await tapOrActivate(`document.querySelector('button[aria-label="Architecture outline"]')`, 'Architecture outline');
      await new Promise((r) => setTimeout(r, 140));
      await tapOrActivate(
        `[...document.querySelectorAll('[role="treeitem"]')].find(el => el.textContent.trim() === ${JSON.stringify(title)} || [...el.querySelectorAll('*')].some(c => c.childElementCount === 0 && c.textContent.trim() === ${JSON.stringify(title)}))`,
        `outline treeitem ${title}`,
      );
      await new Promise((r) => setTimeout(r, 160));
      const picked = await evalJs(`(() => {
        const insp = [...document.querySelectorAll('.insp-title')].find(el => el.offsetParent !== null);
        const rec = window.__DARKMATTER_WORKSPACE__.store.selectedRecord;
        return {
          visible: insp ? insp.textContent.trim() : '',
          title: rec?.title || '',
          revision: rec?.revision_clock?.source_rev || '',
          from: rec?.metadata?.from || '',
          to: rec?.metadata?.to || '',
        };
      })()`);
      assert.equal(picked.visible, title, `Outline inspector mismatch for ${title}`);
      assert.equal(picked.revision, fixture.manifest.revisions.C.sha);
      outlineTitles.push(picked);
      await evalJs(`window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))`);
      await new Promise((r) => setTimeout(r, 80));
      if (title === 'audio') {
        await evalJs(`window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))`);
        await new Promise((r) => setTimeout(r, 80));
      }
    }
    steps.push({ name: 'outline_callers', focus: await focusSnapshot(), picked: outlineTitles });

    // Step 3: Compare revisions A & B in Spacetime via visible Epoch timeline, then return to HEAD.
    await tapOrActivate(`[...document.querySelectorAll('#repr-segment button')].find(b => b.textContent.trim() === 'Spacetime')`);
    await new Promise((r) => setTimeout(r, 180));
    const epochsObserved = [];
    for (const key of ['A', 'B']) {
      const rev = fixture.manifest.revisions[key].sha;
      await tapOrActivate(`document.querySelector('[role="group"][aria-label="Epoch timeline"] [title=${JSON.stringify(`Inspect revision ${rev}`)}]')`);
      const obs = await evalJs(`new Promise((resolve, reject) => {
        const deadline = Date.now() + 10000;
        const poll = () => {
          const st = window.__DARKMATTER_WORKSPACE__.store;
          const g = st.getPaneHistoricalDependencies(st.activePaneId);
          if (g && g.status !== 'loading' && g.revision === ${JSON.stringify(rev)}) {
            return resolve({
              status: g.status,
              revision: g.revision,
              inputs: (g.edges || []).filter(e => e.to === 'audio').map(e => e.from).sort(),
            });
          }
          if (Date.now() > deadline) return reject(new Error('Spacetime epoch load timeout for ' + ${JSON.stringify(rev)}));
          setTimeout(poll, 40);
        };
        poll();
      })`);
      assert.deepEqual(obs, { status: 'observed', revision: rev, inputs: ['book', 'interview'] });
      epochsObserved.push(obs);
    }
    await tapOrActivate(`[...document.querySelectorAll('button')].find(b => b.textContent.trim() === 'Return to HEAD')`);
    await new Promise((r) => setTimeout(r, 120));
    steps.push({ name: 'spacetime_compare', focus: await focusSnapshot(), epochs: epochsObserved });

    // Step 4: Switch to Source -> Commits & Diffs -> open revision B -> assert repo, parent, revision, path, line, text.
    await tapOrActivate(`[...document.querySelectorAll('#repr-segment button')].find(b => b.textContent.trim() === 'Source')`);
    await new Promise((r) => setTimeout(r, 180));
    await tapOrActivate(`[...document.querySelectorAll('button')].find(b => b.textContent.trim() === 'Commits & Diffs')`);
    await new Promise((r) => setTimeout(r, 160));
    const recB = fixture.manifest.records.B;
    await tapOrActivate(`[...document.querySelectorAll('.source-diff-btn')].find(b => b.textContent.includes(${JSON.stringify(recB.sha.slice(0, 8))}))`);

    const hunk = await evalJs(`new Promise((resolve, reject) => {
      const deadline = Date.now() + 10000;
      const poll = () => {
        const rows = [...document.querySelectorAll('.diff-add')];
        if (rows.length > 0) {
          const addRow = rows.find(el => el.textContent.includes(${JSON.stringify(rules.B)}));
          if (!addRow) {
            return reject(new Error('Expected changed line not found; saw: ' + rows.map(r => r.textContent.trim()).join(' | ')));
          }
          const delText = [...document.querySelectorAll('.diff-del')].map(el => el.textContent).join('\\n');
          const st = window.__DARKMATTER_WORKSPACE__.store;
          const metrics = window.__DARKMATTER_WORKSPACE__.getPaneMetrics?.()?.[st.activePaneId] || {};
          const diffSha = metrics.activeDiffSha || st.getActivePane?.()?.comparison?.sha || '';
          const diffData = [...(st.diffCache?.values?.() || [])].find(d => d?.sha === diffSha) || null;
          return resolve({
            repository: diffData?.repo_id || st.model?.repository || st.repoKey,
            revision: diffSha,
            parent: diffData?.parent_sha || st.getActivePane?.()?.comparison?.parentSha || '',
            path: addRow.getAttribute('data-path') || '',
            line: addRow.getAttribute('data-line') || '',
            addedText: addRow.textContent.trim(),
            removedText: delText,
          });
        }
        if (Date.now() > deadline) return reject(new Error('Diff B load timeout'));
        setTimeout(poll, 40);
      };
      poll();
    })`);
    assert.equal(hunk.repository, mobile);
    assert.equal(hunk.revision, recB.sha);
    assert.equal(hunk.parent, recB.parent);
    assert.equal(hunk.path, target);
    assert.equal(hunk.line, '2');
    assert.ok(hunk.addedText.includes(rules.B));
    assert.ok(hunk.removedText.includes(rules.A));
    steps.push({ name: 'source_hunk_B', focus: await focusSnapshot(), hunk });

    // Step 5: Open Custody -> assert observed contributor/decision (fails on stale watermark) -> Return to Source (focus restored).
    await tapOrActivate(`[...document.querySelectorAll('.diff-add')].find(el => el.textContent.includes(${JSON.stringify(rules.B)}))?.querySelector('button')`);
    const custodyBody = await evalJs(`new Promise((resolve, reject) => {
      const deadline = Date.now() + 10000;
      const poll = () => {
        const card = [...document.querySelectorAll('.gov-card')].find(c => c.querySelector('.gov-item-body'));
        const txt = card ? card.innerText : '';
        if (card && txt && !txt.includes('Reading historical custody')) return resolve(txt);
        if (Date.now() > deadline) return reject(new Error('Custody card timeout'));
        setTimeout(poll, 40);
      };
      poll();
    })`);
    assert.ok(
      custodyBody.includes(`Granting Contributor · ${recB.contributor}`),
      `Expected observed Granting Contributor in Custody (stale/fault control triggered): ${custodyBody.slice(0, 200)}`,
    );
    assert.ok(custodyBody.includes(`Decision · ${recB.grant}`));
    assert.ok(custodyBody.includes(`Execution · ${recB.agent}`));
    assert.ok(custodyBody.includes(`Original intent · v1 · ${recB.instruction}`));
    assert.ok(custodyBody.includes(`Scope · update · ${target}`));
    const focusBeforeReturn = await focusSnapshot();

    await tapOrActivate(`[...document.querySelectorAll('button')].find(b => b.textContent.trim() === 'Return to Source')`);
    await new Promise((r) => setTimeout(r, 120));
    const focusRestored = await evalJs(`(() => {
      const row = [...document.querySelectorAll('.diff-add')].find(el => el.textContent.includes(${JSON.stringify(rules.B)}));
      const btn = row?.querySelector('button');
      return {
        rowVisible: Boolean(row && row.offsetParent !== null),
        buttonFocused: Boolean(btn && document.activeElement === btn),
        custodyClosed: document.querySelectorAll('.gov-card .gov-item-body').length === 0,
      };
    })()`);
    assert.equal(focusRestored.rowVisible, true);
    assert.equal(focusRestored.buttonFocused, true, 'Return to Source lost focus on original hunk Custody button');
    assert.equal(focusRestored.custodyClosed, true);
    const focusAfterReturn = await focusSnapshot();
    steps.push({ name: 'custody_and_return', focusBeforeReturn, focusAfterReturn });

    // Step 6: Save investigation ("Playback B") -> reload page -> reselect repo -> reopen saved investigation -> verify hunk & zero secrets.
    await tapOrActivate(`document.querySelector('#btn-investigations')`);
    await new Promise((r) => setTimeout(r, 120));
    await evalJs(`(() => {
      const input = document.querySelector('input[aria-label="View name"]')
        || [...document.querySelectorAll('label')].find(l => l.textContent.includes('View name'))?.control
        || document.querySelector('#inv-panel input[type="text"], .inv-create input');
      if (!input) throw new Error('missing View name input');
      input.focus();
      input.value = 'Playback B';
      input.dispatchEvent(new Event('input', { bubbles: true }));
      input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }));
      const saveBtn = [...document.querySelectorAll('button')].find(b => b.textContent.trim() === 'Save');
      if (saveBtn) saveBtn.click();
    })()`);
    await evalJs(`new Promise((resolve, reject) => {
      const deadline = Date.now() + 8000;
      const poll = () => {
        const item = [...document.querySelectorAll('.inv-item')].find(el => el.textContent.includes('Playback B'));
        if (item) return resolve(true);
        if (Date.now() > deadline) return reject(new Error('Saved investigation Playback B did not appear'));
        setTimeout(poll, 40);
      };
      poll();
    })`);
    assert.ok(savedWorkspace, 'Saved workspace payload was not persisted to /api/investigations/v1');
    const savedSerialized = JSON.stringify(savedWorkspace);
    for (const secret of [recB.instruction, recB.contributor, recB.grant, rules.B]) {
      assert.ok(!savedSerialized.includes(secret), 'Saved view leaked historical content');
    }

    await send('Page.reload', { ignoreCache: true });
    await waitAllWorkspaces();
    await tapOrActivate(`document.querySelector('#btn-estate')`);
    await new Promise((r) => setTimeout(r, 140));
    await tapOrActivate(`[...document.querySelectorAll('.estate-item')].find(e => e.textContent.includes(${JSON.stringify(mobile)}))`);
    await evalJs(`new Promise((resolve, reject) => {
      const deadline = Date.now() + 15000;
      const poll = () => {
        const label = document.querySelector('#estate-label')?.textContent || '';
        const st = window.__DARKMATTER_WORKSPACE__.store;
        if (label.includes('reader-mobile') && st.scaleMode !== 'galaxy' && !st.loading) return resolve(true);
        if (Date.now() > deadline) return reject(new Error('Reload repo select timeout'));
        setTimeout(poll, 40);
      };
      poll();
    })`);
    await tapOrActivate(`document.querySelector('#btn-investigations')`);
    await new Promise((r) => setTimeout(r, 120));
    await tapOrActivate(
      `[...([...document.querySelectorAll('.inv-item')].find(el => el.textContent.includes('Playback B'))?.querySelectorAll('button') || [])].find(b => b.textContent.trim() === 'Restore')`,
      'Restore Playback B',
    );
    const reopened = await evalJs(`new Promise((resolve, reject) => {
      const deadline = Date.now() + 10000;
      const poll = () => {
        const focused = document.querySelector('.diff-add.focus-line');
        if (focused && focused.textContent.includes(${JSON.stringify(rules.B)})) {
          return resolve({
            path: focused.getAttribute('data-path'),
            line: focused.getAttribute('data-line'),
            activeDiffSha: window.__DARKMATTER_WORKSPACE__.getPaneMetrics?.()?.[window.__DARKMATTER_WORKSPACE__.store.activePaneId]?.activeDiffSha || '',
          });
        }
        if (Date.now() > deadline) return reject(new Error('Reopened saved investigation hunk timeout'));
        setTimeout(poll, 40);
      };
      poll();
    })`);
    assert.equal(reopened.path, target);
    assert.equal(reopened.line, '2');
    assert.equal(reopened.activeDiffSha, recB.sha);
    steps.push({ name: 'reopen_saved_investigation', focus: await focusSnapshot(), reopened });

    // Step 7: Issue #7 required negative controls against candidate WorkspaceStore (missing auth, stale response, wrong repo).
    const controls = await evalJs(`(async () => {
      const store = window.__DARKMATTER_WORKSPACE__.store;
      const missingAuthResp = await fetch('/api/control/missing-auth');
      const stalePayload = await (await fetch('/api/control/stale-diff')).json();
      const wrongRepoPayload = await (await fetch('/api/control/wrong-repo')).json();

      const origFetchDiff = store.adapter.fetchCommitDiff;
      store.diffCache.clear();
      store.adapter.fetchCommitDiff = async () => stalePayload;
      const staleRejected = await store.fetchDiff(${JSON.stringify(recB.sha)}, {
        parentSha: ${JSON.stringify(recB.parent)},
        treeSha: ${JSON.stringify(recB.tree_sha)},
      });
      const cacheAfterStale = store.diffCache.size;

      store.adapter.fetchCommitDiff = async () => wrongRepoPayload;
      const wrongRepoRejected = await store.fetchDiff(${JSON.stringify(recB.sha)}, {
        parentSha: ${JSON.stringify(recB.parent)},
        treeSha: ${JSON.stringify(recB.tree_sha)},
      });
      const cacheAfterWrongRepo = store.diffCache.size;
      store.adapter.fetchCommitDiff = origFetchDiff;

      return {
        missing_auth_status: missingAuthResp.status,
        stale_response_rejected: Boolean(staleRejected?.error) && cacheAfterStale === 0,
        wrong_repo_rejected: Boolean(wrongRepoRejected?.error) && cacheAfterWrongRepo === 0,
      };
    })()`);

    assert.equal(controls.missing_auth_status, 401);
    assert.equal(controls.stale_response_rejected, true);
    assert.equal(controls.wrong_repo_rejected, true);
    assert.equal(missingAuthRequested, true);
    assert.equal(staleResponseInjected, true);
    assert.equal(wrongRepoBlocked, true);
    assert.deepEqual(failedAssetRequests, []);
    assert.deepEqual(pageErrors, []);

    ws.close();
    return {
      passed: true,
      seed,
      input_mode: inputMode,
      fault: fault || 'none',
      viewport,
      fixture_digest: fixture.digest,
      served_assets_verified: Object.keys(servedAssetHashes).length,
      steps,
      controls,
      page_errors: pageErrors,
    };
  } finally {
    await new Promise((resolveExit) => {
      if (chrome.exitCode !== null) return resolveExit();
      chrome.once('exit', () => resolveExit());
      chrome.kill('SIGTERM');
      setTimeout(() => {
        try { chrome.kill('SIGKILL'); } catch {}
        resolveExit();
      }, 3000);
    });
    server.close();
    fixture.verify();
    fixture.dispose();
    rmSync(chromeProfile, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
  }
}

export async function runWorkstationCandidateJourney({
  repoRoot,
  darkmatterBin,
  chromePath = process.env.CHROME_PATH || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
} = {}) {
  if (!existsSync(chromePath)) {
    throw new Error(`Chrome binary not found at ${chromePath}`);
  }
  const tmpWork = mkdtempSync(join(os.tmpdir(), 'dm-ws-qual-'));
  const fakeHome = join(tmpWork, 'home');
  mkdirSync(join(fakeHome, '.config'), { recursive: true });
  const synthRepo = join(tmpWork, 'synthetic-repo');
  mkdirSync(synthRepo, { recursive: true });
  execFileSync('git', ['init', '-b', 'main', synthRepo], { stdio: 'ignore' });
  execFileSync('git', ['-C', synthRepo, 'config', 'user.email', 'qual@example.invalid'], { stdio: 'ignore' });
  execFileSync('git', ['-C', synthRepo, 'config', 'user.name', 'Darkmatter Synthetic'], { stdio: 'ignore' });
  writeFileSync(join(synthRepo, 'README.md'), '# Synthetic Workstation Qualification Repo\n');
  execFileSync('git', ['-C', synthRepo, 'add', 'README.md'], { stdio: 'ignore' });
  execFileSync('git', ['-C', synthRepo, 'commit', '-m', 'init synthetic repo'], { stdio: 'ignore' });

  let binPath = darkmatterBin;
  if (!binPath) {
    binPath = join(tmpWork, 'darkmatter-candidate');
    execFileSync('go', ['build', '-o', binPath, './cmd/darkmatter'], {
      cwd: repoRoot,
      env: { ...process.env, CGO_ENABLED: '0' },
      stdio: 'pipe',
    });
  }
  const binSha = createHash('sha256').update(readFileSync(binPath)).digest('hex');

  const childEnv = {
    ...process.env,
    HOME: fakeHome,
    XDG_CONFIG_HOME: join(fakeHome, '.config'),
  };

  const startServer = (extraArgs) => new Promise((res, rej) => {
    const proc = spawn(binPath, ['-repo', synthRepo, '-no-open', '-addr', '127.0.0.1:0', ...extraArgs], {
      env: childEnv,
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    let buf = '';
    const timer = setTimeout(() => rej(new Error(`candidate server timeout: ${buf}`)), 15000);
    proc.stdout.on('data', (d) => {
      buf += d.toString();
      const m = /http:\/\/127\.0\.0\.1:\d+/.exec(buf);
      if (m) {
        clearTimeout(timer);
        res({ proc, url: m[0] });
      }
    });
    proc.on('exit', (code) => {
      clearTimeout(timer);
      rej(new Error(`candidate server exited early (${code}): ${buf}`));
    });
  });

  const stopServer = (proc) => new Promise((resolveStop) => {
    if (!proc || proc.exitCode !== null) return resolveStop();
    proc.once('exit', () => resolveStop());
    proc.kill('SIGTERM');
    setTimeout(() => {
      try { proc.kill('SIGKILL'); } catch {}
      resolveStop();
    }, 3000);
  });

  const live = await startServer([]);
  let restarted = null;
  const readonly = await startServer(['-read-only']);
  const cdpPort = 9800 + Math.floor(Math.random() * 150);
  const chrome = spawn(chromePath, [
    '--headless=new',
    '--no-sandbox',
    `--remote-debugging-port=${cdpPort}`,
    `--user-data-dir=${join(tmpWork, 'chrome-profile')}`,
    'about:blank',
  ], { stdio: 'ignore' });

  try {
    const { ws, send, evalJs, pageErrors } = await openCDPClient(cdpPort);
    await send('Page.enable');
    await send('Runtime.enable');
    await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false });
    await send('Page.navigate', { url: live.url });

    await evalJs(`new Promise((resolve, reject) => {
      const deadline = Date.now() + 15000;
      const poll = () => {
        if (document.querySelector('#workspace-app') && document.querySelector('#repr-segment button')) return resolve(true);
        if (Date.now() > deadline) return reject(new Error('workstation mount timeout'));
        setTimeout(poll, 30);
      };
      poll();
    })`);

    // 1. Key mode / focus: ':' opens command palette, Esc closes cleanly.
    const paletteOpen = await evalJs(`(() => {
      window.dispatchEvent(new KeyboardEvent('keydown', { key: ':', bubbles: true, cancelable: true }));
      const open = !document.querySelector('#dm-command-palette-backdrop')?.classList.contains('hidden');
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
      const closed = document.querySelector('#dm-command-palette-backdrop')?.classList.contains('hidden');
      return open && closed;
    })()`);

    // 2. Real PTY: backtick opens repo-scoped PTY + @xterm/xterm connected to backend.
    const ptyState = await evalJs(`(async () => {
      window.dispatchEvent(new KeyboardEvent('keydown', { key: '\`', code: 'Backquote', bubbles: true, cancelable: true }));
      await new Promise((r) => setTimeout(r, 750));
      return {
        visible: !document.querySelector('#dm-terminal-dock')?.classList.contains('hidden'),
        hasXtermDom: Boolean(document.querySelector('#dm-terminal-dock .xterm')),
      };
    })()`);

    // 3. Isolated browser surface: Ctrl+Shift+Esc escape focus -> Cmd+Shift+B toggles isolated browser panel.
    const browserSurfaceVisible = await evalJs(`(async () => {
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', ctrlKey: true, shiftKey: true, bubbles: true, cancelable: true }));
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'b', metaKey: true, shiftKey: true, bubbles: true, cancelable: true }));
      await new Promise((r) => setTimeout(r, 150));
      return !document.querySelector('#dm-browser-dock')?.classList.contains('hidden');
    })()`);

    // 4. Independent backend readback: PTY session list + continuity journal save.
    const sessResp = await (await fetch(`${live.url}/api/v1/workstation/session`, { method: 'POST' })).json();
    const hdr = { 'X-Darkmatter-Workstation-Token': sessResp.token, 'Content-Type': 'application/json' };
    const sessions = await (await fetch(`${live.url}/api/v1/terminal/sessions`, { headers: hdr })).json();

    const saveJournal = await (await fetch(`${live.url}/api/v1/workstation/journal`, {
      method: 'PUT',
      headers: hdr,
      body: JSON.stringify({
        scope: { local_user_id: 'qual', account_id: 'local', canonical_repo_root: synthRepo },
        selected_repo_id: 'default',
        layout_mode: 'split-horizontal',
        split_ratio: 0.5,
        terminals: (sessions.sessions || []).map((s) => ({
          session_id: s.session_id,
          title: s.title,
          repo_id: s.repo_id,
          authority_profile: s.authority_profile,
          saved_state: s.state,
        })),
        browser_tabs: [{ tab_id: 'b1', title: 'Synthetic Docs', url: 'https://decapodlabs.ai/docs/darkmatter/?token=redactme' }],
      }),
    })).json();

    // Tear down all created PTY sessions explicitly and verify zero active running sessions remain before restart.
    let terminatedCount = 0;
    for (const s of (sessions.sessions || [])) {
      const del = await (await fetch(`${live.url}/api/v1/terminal/sessions/${encodeURIComponent(s.session_id)}`, {
        method: 'DELETE',
        headers: hdr,
      })).json();
      if (del?.ok && del?.state === 'terminated') terminatedCount += 1;
    }
    const afterTeardown = await (await fetch(`${live.url}/api/v1/terminal/sessions`, { headers: hdr })).json();
    const activeAfterTeardown = (afterTeardown.sessions || []).filter((s) => s.state !== 'terminated' && s.state !== 'exited');

    // 5. Real restart continuity & stale-token denial: stop server 1, launch fresh server 2 on same isolated HOME.
    ws.close();
    await stopServer(live.proc);
    restarted = await startServer([]);
    const stalePrevTokenResp = await fetch(`${restarted.url}/api/v1/terminal/sessions`, {
      headers: { 'X-Darkmatter-Workstation-Token': sessResp.token },
    });
    const sessResp2 = await (await fetch(`${restarted.url}/api/v1/workstation/session`, { method: 'POST' })).json();
    const hdr2 = { 'X-Darkmatter-Workstation-Token': sessResp2.token, 'Content-Type': 'application/json' };
    const restoredJournal = await (await fetch(
      `${restarted.url}/api/v1/workstation/journal?user_id=qual&account_id=local&repo_root=${encodeURIComponent(synthRepo)}`,
      { headers: hdr2 },
    )).json();

    // 6. Denied access negative control: read-only server rejects PTY creation with 403.
    const roSess = await (await fetch(`${readonly.url}/api/v1/workstation/session`, { method: 'POST' })).json();
    const roPtyResp = await fetch(`${readonly.url}/api/v1/terminal/sessions`, {
      method: 'POST',
      headers: { 'X-Darkmatter-Workstation-Token': roSess.token, 'Content-Type': 'application/json' },
      body: JSON.stringify({ repo_id: 'default' }),
    });

    const result = {
      passed: (
        paletteOpen
        && ptyState.visible
        && ptyState.hasXtermDom
        && (sessions.sessions || []).length >= 1
        && (sessions.sessions || []).every((s) => s.grants_governed_proof === false)
        && browserSurfaceVisible
        && Boolean(saveJournal.ok)
        && restoredJournal.status === 'restored'
        && !(restoredJournal.journal?.browser_tabs?.[0]?.url || '').includes('redactme')
        && roPtyResp.status === 403
        && (stalePrevTokenResp.status === 401 || stalePrevTokenResp.status === 403)
        && terminatedCount === (sessions.sessions || []).length
        && activeAfterTeardown.length === 0
        && pageErrors.length === 0
      ),
      candidate_binary_sha256: binSha,
      key_mode_palette_ok: paletteOpen,
      real_pty_ok: ptyState.visible && ptyState.hasXtermDom && (sessions.sessions || []).length >= 1,
      isolated_browser_ok: browserSurfaceVisible,
      restart_continuity_restored: restoredJournal.status === 'restored',
      secret_query_stripped: !(restoredJournal.journal?.browser_tabs?.[0]?.url || '').includes('redactme'),
      read_only_denied_status: roPtyResp.status,
      stale_token_denied_status: stalePrevTokenResp.status,
      terminated_sessions_count: terminatedCount,
      active_sessions_after_teardown: activeAfterTeardown.length,
      page_errors: pageErrors,
    };
    assert.equal(result.passed, true, `Workstation candidate journey failed: ${JSON.stringify(result)}`);
    return result;
  } finally {
    await stopServer(chrome);
    await stopServer(live.proc);
    if (restarted) await stopServer(restarted.proc);
    await stopServer(readonly.proc);
    rmSync(tmpWork, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
  }
}

export async function runSpatialQualification({
  repoRoot = resolve(fileURLToPath(new URL('../..', import.meta.url))),
  seed = 1,
  runClass = 'quick',
  allowDirty = false,
  runBrowser = true,
  runWorkstation = false,
  inputMode = 'keyboard',
  fault = '',
  previousReportPath = '',
} = {}) {
  assert.ok(RUN_CLASSES.includes(runClass), `Unsupported runClass: ${runClass}`);
  const modules = enumerateSpatialTestModules(repoRoot);
  const candidate = verifyCandidateAssets(repoRoot, { allowDirty });
  const spatialSuite = runSpatialTestSuite(repoRoot, modules);

  const browserJourney = runBrowser
    ? await runCandidateBrowserJourney({ repoRoot, candidate, seed, inputMode, fault })
    : { skipped: true };

  const workstationJourney = runWorkstation
    ? await runWorkstationCandidateJourney({ repoRoot })
    : { skipped: true };

  const report = {
    schema_version: SPATIAL_QUALIFICATION_SCHEMA,
    synthetic_only: true,
    run_class: runClass,
    scale_and_device_separate: true,
    seed,
    candidate_revision: candidate.candidate_revision,
    dirty_worktree_allowed: candidate.dirty_worktree_allowed,
    asset_manifest_sha256: candidate.asset_manifest_sha256,
    renderer_files: candidate.renderer_files,
    spatial_suite: spatialSuite,
    browser_journey: browserJourney,
    workstation_journey: workstationJourney,
    passed: spatialSuite.tests_failed === 0
      && (browserJourney.skipped || browserJourney.passed === true)
      && (workstationJourney.skipped || workstationJourney.passed === true),
  };

  if (previousReportPath) {
    const prev = JSON.parse(readFileSync(previousReportPath, 'utf8'));
    verifyNotReusedResult(prev, candidate);
  }
  validatePublicSyntheticReport(report);
  return report;
}

const isMain = process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (isMain) {
  const args = process.argv.slice(2);
  const getArg = (flag, fallback) => {
    const idx = args.indexOf(flag);
    return idx >= 0 && args[idx + 1] ? args[idx + 1] : fallback;
  };
  const report = await runSpatialQualification({
    seed: Number(getArg('--seed', '1')),
    runClass: getArg('--mode', 'quick'),
    allowDirty: args.includes('--allow-dirty'),
    runBrowser: !args.includes('--no-browser'),
    runWorkstation: args.includes('--with-workstation'),
    inputMode: getArg('--input-mode', 'keyboard'),
    fault: getArg('--fault', ''),
    previousReportPath: getArg('--verify-report', ''),
  });
  process.stdout.write(JSON.stringify(report, null, 2) + '\n');
  if (!report.passed) process.exit(1);
}
