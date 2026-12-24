import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { readFileSync, mkdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { pickRepository } from './picking.mjs';
import { chromium } from 'playwright-core';
import { exportSharedFrontend } from '../../tools/export-shared-frontend.mjs';
import { generate, mobile, decoy, rules, target, digest } from './estate.mjs';
import { transport } from './transport.mjs';
import { cloud, desktop, hostScripts, inject } from './hosts.mjs';

const seed = Number(process.argv[2] || 1);
const profile = process.argv[3] || 'small';
const fault = process.argv[4] || '';
const inputMode = process.env.INPUT_MODE || 'keyboard';
assert.ok(['keyboard', 'touch'].includes(inputMode), 'INPUT_MODE must be keyboard or touch');
const pickRoute = process.env.PICK_ROUTE || '';
assert.ok(['','beacon','wheel'].includes(pickRoute), 'unknown galaxy input route');
assert.ok(!pickRoute || fault !== 'decoy', 'decoy uses the chooser');
const dir = process.env.ARTIFACT_DIR;
const hosted = process.env.HOST_DIR != null;
assert.equal(hosted, process.env.HOST_SHA != null, 'supply both HOST_DIR and HOST_SHA');
const scripts = hosted ? hostScripts(process.env.HOST_DIR, process.env.HOST_SHA) : new Map();
const repoRoot = process.env.CANDIDATE_DIR || process.cwd();
const exported = exportSharedFrontend({ repoRoot, writeFiles: false, sourceCommit: process.env.CANDIDATE_SHA });
const { manifest } = exported;
assert.ok(/^[0-9a-f]{40}$/.test(manifest.source_commit));
const extraRuntimeAssets = [
  'morphogenesis/local_http_adapter.js',
  'morphogenesis/workstation_perf.js',
  'morphogenesis/workstation_shell.js',
  'morphogenesis/workstation_commands.js',
  'morphogenesis/terminal_surface.js',
  'morphogenesis/browser_surface.js',
  'amnion-ui.js',
];
for (const file of [...manifest.allowlist.map(name=>'morphogenesis/'+name), ...extraRuntimeAssets]) {
  const expected = execFileSync('git', ['show', manifest.source_commit + ':web/' + file], { maxBuffer: 4 << 20 });
  assert.equal(digest(readFileSync(join(repoRoot,'web',file))), digest(expected), 'wrong candidate asset ' + file);
}
if (fault === 'bundle') assert.equal(exported.manifestSha256, 'bad-bundle', 'bundle mismatch');
const limited = {
  absent: hosted ? 'unresolved' : 'unobserved',
  overseer: hosted ? 'unresolved' : 'inapplicable',
  issuer: hosted ? 'unresolved' : 'inapplicable',
  revoked: hosted ? 'unresolved' : 'inapplicable',
  stale: 'mismatched',
};
assert.ok(Object.hasOwn(limited, fault) || (!fault || (hosted ? ['denied','partial-edges'] : ['decoy','replay','changed-line']).includes(fault)), 'unknown control for host');
const browser = await chromium.launch({
  executablePath: process.env.CHROME_PATH || (process.platform === 'darwin' ?
    '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' : '/usr/bin/google-chrome'),
  args: ['--enable-unsafe-swiftshader', '--use-angle=swiftshader'],
});
const fixture = generate(seed, profile);
const read = transport(fixture);
const host = hosted ? cloud(fixture, read, fault !== 'denied') : desktop(read, fixture.manifest.revisions.C);
const viewport = seed % 2 ? { width: 1440, height: 900 } : { width: 1024, height: 768 };
const context = await browser.newContext({ viewport, deviceScaleFactor: 0.75, hasTouch: inputMode === 'touch', serviceWorkers: 'block' });
if (dir) {
  mkdirSync(dir, { recursive: true });
  await context.tracing.start({ screenshots: true, snapshots: true });
}
const page = await context.newPage();
page.setDefaultTimeout(60000);
const activate = async (locator) => {
  if (inputMode === 'touch') {
    await locator.tap();
  } else {
    await locator.click();
  }
};
const captureFocusState = () => page.evaluate(() => {
  const el = document.activeElement;
  const store = window.__DARKMATTER_WORKSPACE__?.store;
  return {
    activeTag: el?.tagName?.toLowerCase() || '',
    activeId: el?.id || '',
    activeClass: typeof el?.className === 'string' ? el.className : '',
    activePaneId: store?.activePaneId || '',
    representation: store?.getActivePane?.()?.representation || '',
    scaleMode: store?.scaleMode || '',
    viewport: { width: window.innerWidth, height: window.innerHeight },
  };
});
const report = { graphics:'software / SwiftShader requested', host:host.id, hostCommit:process.env.HOST_SHA,
  hostFiles:Object.fromEntries([...scripts].map(([name, bytes]) => [name, digest(bytes)])), visits:[], fixture: fixture.digest, seed, profile, fault, inputMode, viewport, browser: browser.version(),
  commit: manifest.source_commit, bundle: exported.manifestSha256, errors: [], requests: [], steps: [] };
page.on('pageerror', err => report.errors.push(err.message));
const html = `<!doctype html><meta charset="utf-8"><link rel="stylesheet" href="/morphogenesis/workspace.css">
<style>body{margin:0;background:#000;color:#fff}main{height:calc(100vh - 22px)}</style>
<header>Fixture data · synthetic investigation</header><main></main>
<script type="module">
import { mountWorkspace } from '/morphogenesis/workspace_shell.js';
${host.setup}
window.host = adapter.id;
mountWorkspace({ rootEl: document.querySelector('main'), adapter, initialView: 'galaxy',
  exposeDiagnostics: true, theme: '${seed % 2 ? 'dark' : 'light'}' });
</script>`;
let armed = false;
await page.route('**/*', async route => {
  const url = new URL(route.request().url());
  if (url.origin !== 'https://fixture.invalid') return route.abort();
  const path = url.pathname;
  if (path === '/') return route.fulfill({ body: html, contentType: 'text/html' });
  if (scripts.has(path)) return route.fulfill({ body:scripts.get(path), contentType:'text/javascript' });
  const name = path.split('/').at(-1);
  if (manifest.allowlist.includes(name) || extraRuntimeAssets.some(rel => path === '/' + rel)) {
    const body = readFileSync(join(repoRoot, 'web' + path));
    if (manifest.files[name] && digest(body) !== manifest.files[name].sha256) return route.abort();
    return route.fulfill({ body, contentType: name.endsWith('.css') ? 'text/css' : 'text/javascript' });
  }
  const body = route.request().method() === 'POST' ? route.request().postDataJSON() : null;
  if (url.pathname === '/api/investigations/v1' && body) report.saved = body.workspace;
  const json = host.respond(url, body);
  if (fault === 'changed-line' && json && typeof json.diff === 'string' && json.sha === fixture.manifest.revisions.B.sha) {
    json.diff = json.diff.replace(rules.B, 'return gap >= 9999 ? 111 : gap; // mutated-line-control');
  }
  const incomplete = fault === 'partial-edges' && path === '/mock/repo-structural-projection' &&
    json?.commit_sha === fixture.manifest.revisions.A.sha;
  if (incomplete) json.completeness = { status:'partial', partial_coverage:true };
  const injected = armed && inject(json, fault === 'replay' ? 'revoked' : fault, fixture.manifest.records.B.task);
  if (injected) armed = false;
  report.requests.push({ path, injected, incomplete, epoch:url.searchParams.get('epoch_id'), revision:url.searchParams.get('rev'), key: body?.project_id || url.searchParams.get('repo'),
    bytes:Buffer.byteLength(JSON.stringify(json || {})) });
  return route.fulfill({ status: json ? 200 : 404, json: json || {} });
});
let started = performance.now();
const step = async (name, action) => {
  const result = { name };
  report.steps.push(result);
  await action();
  result.ms = Math.round(performance.now() - started);
  result.focusState = await captureFocusState().catch(() => null);
  started = performance.now();
};
try {
  await step('All Workspaces', async () => {
    await page.goto('https://fixture.invalid');
    await page.locator('#estate-label', { hasText: 'All Workspaces' }).waitFor();
    assert.equal(await page.evaluate(() => window.host), host.id);
    await page.waitForFunction(() => Object.values(window.__DARKMATTER_WORKSPACE__.getPaneMetrics()).some(m => m.glContextOk));
  });
  await step('Lantern Audio', async () => {
    await page.locator('#btn-estate').click();
    const search = page.getByRole('searchbox');
    if (await search.count()) await search.first().fill('lantern-audio');
    for (const key of ['platform-infra', 'catalog-deploy', 'catalog-api', 'reader-mobile']) {
      await page.locator('.estate-item', { hasText: 'lantern-audio/' + key }).waitFor();
    }
  });
  await step(mobile, async () => {
    if (pickRoute) {
      await page.keyboard.press('Escape');
      await page.locator('.estate-item:visible').first().waitFor({ state:'hidden' });
      await pickRepository(page, mobile, pickRoute, report);
    } else {
      if (fault === 'decoy' && await page.getByRole('searchbox').count()) await page.getByRole('searchbox').first().fill('reader-mobile');
      await page.locator('.estate-item', { hasText: fault === 'decoy' ? decoy : mobile }).press('Enter');
    }
    await page.waitForFunction(() => window.__DARKMATTER_WORKSPACE__.store.scaleMode !== 'galaxy');
    const actual = await page.evaluate(() => window.__DARKMATTER_WORKSPACE__.store.repoKey);
    Object.assign(report.steps.at(-1), { expected: mobile, actual });
    assert.equal(actual, mobile, 'Repository selection diverged at reader-mobile');
    await page.locator('#estate-label', { hasText: 'reader-mobile' }).waitFor();
    await page.waitForFunction(() => window.__DARKMATTER_WORKSPACE__.store.model?.repository === 'lantern-audio/reader-mobile');
    const routes = await page.evaluate(() => window.__DARKMATTER_WORKSPACE__.store.model.edges.map(e=>[e.from,e.to,e.edgeKind || e.edge_kind || 'import']));
    for (const from of ['book','interview']) assert.ok(routes.some(([src,to,kind]) => src === from && to === 'audio' && kind === 'import'), from + ' -> exporter (code import)');
    assert.ok(routes.every(([, , kind]) => kind !== 'infra_provisions'), 'code imports must remain distinct from infrastructure references');
  });

  for (const title of ['book -> audio', 'interview -> audio', 'audio']) {
    await step('Outline · ' + title, async () => {
      const expected = fixture.manifest.revisions.C.sha;
      Object.assign(report.steps.at(-1), { expected:title, revision:expected });
      await page.waitForFunction(() => {
        const m = window.__DARKMATTER_WORKSPACE__.getPaneMetrics().pane_1;
        return m?.glContextOk && m.renderedPickIds > 0;
      });
      await page.getByRole('button', { name:'Architecture outline', exact:true }).click();
      const item = page.getByRole('treeitem').filter({ has:page.getByText(title, { exact:true }) });
      await item.click();
      const inspector = page.locator('.insp-title:visible');
      await inspector.waitFor();
      const visible = (await inspector.textContent()).trim();
      const picked = await page.evaluate(() => {
        const record = window.__DARKMATTER_WORKSPACE__.store.selectedRecord;
        return { id:record?.primitive_id, title:record?.title, revision:record?.revision_clock?.source_rev,
          from:record?.metadata?.from, to:record?.metadata?.to, kind:record?.primitive_kind };
      });
      Object.assign(report.steps.at(-1), { actual:visible, picked });
      assert.equal(visible, title);
      assert.equal(picked.title, title);
      assert.equal(picked.revision, expected);
      if (title !== 'audio') {
        assert.equal(picked.from, title.split(' ')[0]);
        assert.equal(picked.to, 'audio');
      } else {
        assert.equal(picked.kind, 'component_node');
        await page.waitForFunction(() => window.__DARKMATTER_WORKSPACE__.getPaneMetrics().pane_1.cameraFocusActive);
        await page.locator('#btn-estate').click();
        await page.keyboard.press('Escape');
        await page.locator('.estate-item:visible').first().waitFor({ state:'hidden' });
        assert.ok(await page.evaluate(() => window.__DARKMATTER_WORKSPACE__.getPaneMetrics().pane_1.cameraFocusActive));
        await page.keyboard.press('Escape');
        await page.waitForFunction(() => !window.__DARKMATTER_WORKSPACE__.getPaneMetrics().pane_1.cameraFocusActive);
        assert.equal((await inspector.textContent()).trim(), title);
      }
      await page.keyboard.press('Escape');
      await inspector.waitFor({state:'hidden'});
    });
  }
  await step('Spacetime', async () => {
    await page.locator('#repr-segment').getByText('Spacetime', {exact:true}).click();
    report.epochs = [];
    for (const key of ['A','B']) {
      const rev = fixture.manifest.revisions[key].sha;
      const short = rev.slice(0,8);
      const timeline = page.getByRole('group', {name:'Epoch timeline'});
      const button = timeline.getByTitle('Inspect revision ' + rev, { exact:true });
      assert.equal(await button.count(), 1, 'timeline endpoint must identify ' + rev);
      await button.click();
      const selected = page.locator('.safety-pill.epoch .safety-tag', {hasText:short});
      await selected.waitFor();
      assert.equal(await selected.getAttribute('title'), rev);
      const partial = fault === 'partial-edges' && key === 'A';
      await page.waitForFunction(() => {
        const store = window.__DARKMATTER_WORKSPACE__.store;
        const graph = store.getPaneHistoricalDependencies(store.activePaneId);
        return graph && graph.status !== 'loading';
      });
      assert.equal(await button.getAttribute('aria-pressed'), 'true');
      const observed = await page.evaluate(() => {
        const store = window.__DARKMATTER_WORKSPACE__.store;
        const graph = store.getPaneHistoricalDependencies(store.activePaneId);
        return { status:graph.status, revision:graph.revision, inputs:graph.edges.filter(e => e.to === 'audio').map(e => e.from).sort() };
      });
      report.epochs.push(observed);
      if (partial) {
        assert.ok(report.requests.some(r => r.incomplete), 'missing fault injection');
        assert.deepEqual(observed, { status:'unavailable', revision:rev, inputs:[] });
        await page.getByText('Dependencies unavailable', { exact:true }).waitFor();
      } else {
        assert.deepEqual(observed, { status:'observed', revision:rev, inputs:['book','interview'] });
      }
    }
    await page.getByRole('button', { name:'Return to HEAD', exact:true }).click();
    await page.locator('.safety-pill.epoch').waitFor({state:'hidden'});
    await page.waitForFunction(() => !window.__DARKMATTER_WORKSPACE__.store.getPane('pane_1').epochId);
  });
  await step('investigation', async () => {
    await page.locator('#repr-segment').getByText('Source', {exact:true}).click();
    if (fault === 'denied') {
      await page.getByText('File contents, symbols and patches are available in Desktop.', { exact:true }).waitFor();
      assert.equal(report.requests.filter(r => r.path === '/git-proxy').length, 0);
      assert.equal(await page.locator('.diff-add').count(), 0);
      return;
    }
    await page.getByText('Commits & Diffs', { exact:true }).click();
    for (const id of ['B', 'C', 'B']) {
      const record = fixture.manifest.records[id];
      const restoring = fault === 'replay' && report.visits.length === 2;
      if (restoring) {
        await page.reload();
        await page.locator('#estate-label', { hasText:'All Workspaces' }).waitFor();

        await page.locator('#btn-estate').click();
        await page.locator('.estate-item', { hasText:mobile }).press('Enter');
        await page.locator('#estate-label', { hasText:'reader-mobile' }).waitFor();
        await page.locator('#btn-investigations').click();
        await page.locator('.inv-item', { hasText:'Playback B' }).getByText('Restore').click();
        await page.locator('.diff-add.focus-line .comparison-open:focus').waitFor();
        assert.equal(await page.getByText('Granting Contributor', { exact:false }).count(), 0);
      } else {
        await page.locator('.source-diff-btn', { hasText: record.sha.slice(0,8) }).click();
      }
      await page.locator('.source-file-path', { hasText: record.sha.slice(0,8) }).waitFor();
      const row = page.locator('.diff-add', {hasText: rules[id]});
      await row.waitFor();
      assert.equal(await row.getAttribute('data-path'), target);
      assert.equal(await row.getAttribute('data-line'), '2');
      assert.ok((await page.locator('.diff-del').innerText()).includes(id === 'B' ? rules.A : rules.B));
      const expected = restoring ? 'inapplicable' : !report.visits.length && Object.hasOwn(limited, fault) ? limited[fault] : 'observed';
      const visit = { id, sha:record.sha, parent:record.parent, expected };
      report.visits.push(visit);
      armed = expected !== 'observed';
      const button = row.getByText('Custody');
      await activate(button);
      const card = page.locator('.gov-card').filter({ has:page.locator('.gov-item-body') });
      if (expected !== 'observed') {
        await card.getByText('Historical decision · ' + expected, { exact:true }).waitFor();
        assert.equal(armed, false, 'negative state appeared without injection');
        assert.equal(report.requests.filter(r => r.injected).length, 1);
        assert.equal(await page.getByText('Granting Contributor', { exact:false }).count(), 0);
        assert.equal(await card.locator('.gov-item-body').count(), 1);
      } else {
        await card.getByText('Granting Contributor · ' + record.contributor, { exact:true }).waitFor();
        const body = await card.innerText();
        for (const value of ['Decision · ' + record.grant, 'Execution · ' + record.agent,
          'Reviewer · ' + record.reviewer, 'Committer · ' + record.committer, 'Scope · update · ' + target,
          'Original intent · v1 · ' + record.instruction]) assert.ok(body.includes(value), 'missing ' + value);
        const expectedInputs = hosted ? ['sha256:' + digest(record.checks.join(','))]
          : record.checks.map(kind => kind + '-' + digest(kind));
        const inputs = body.split('\n').filter(line => line.startsWith('Input '));
        const expectedLines = expectedInputs.map((input, i) => hosted
          ? 'Input set ' + input + ' · passed · verified_current'
          : 'Input ' + input + ' · passed · observed · run ' + record.task + '-' + record.checks[i]);
        assert.deepEqual(inputs.sort(), expectedLines.sort());
        visit.inputs = inputs;
      }
      visit.actual = await card.innerText();
      visit.focusStateBeforeReturn = await captureFocusState();
      await activate(page.getByText('Return to Source', { exact:true }));
      assert.ok(await row.isVisible());
      assert.ok(await button.evaluate(element => element === document.activeElement), 'lost original line focus');
      visit.focusStateAfterReturn = await captureFocusState();
      assert.equal(await card.count(), 0);
      if (fault === 'replay' && report.visits.length === 1) {
        await page.locator('#btn-investigations').click();
        await page.getByLabel('View name').fill('Playback B');
        await page.getByLabel('View name').press('Enter');
        await page.locator('.inv-item', { hasText:'Playback B' }).waitFor();
        assert.deepEqual(report.saved.panes[0].comparison, { sha:record.sha, treeSha:record.tree_sha,
          parentSha:record.parent, path:'', offset:0, side:'new', number:2, file:target });
        const payload = JSON.stringify(report.saved);
        for (const secret of [record.instruction,record.contributor,record.grant,rules.B]) {
          assert.ok(!payload.includes(secret), 'saved view contains historical content');
        }
        await page.locator('#btn-investigations').click();
      }
    }
  });
  await step('Return to All Workspaces', async () => {
    await page.locator('#btn-estate').click();
    await page.locator('.estate-item', {hasText:'All Workspaces (Constellation)'}).click();
    await page.locator('#estate-label', { hasText:'All Workspaces' }).waitFor();

    const entering = await page.evaluate(() => window.__DARKMATTER_WORKSPACE__.getPaneMetrics().pane_1);
    report.steps.at(-1).entering = entering;
    assert.equal(entering.representation, 'mesh', 'All Workspaces retained the previous repository reader');
    assert.equal(await page.locator('.diff-add:visible').count(), 0);
    await page.waitForFunction(() => {
      const view = window.__DARKMATTER_WORKSPACE__;
      const m = view.getPaneMetrics().pane_1;
      return view.store.scaleMode === 'galaxy' && m?.glContextOk && m.mode === 'galaxy_constellation' &&
        m.visibleLabels > 0 && m.cameraPose.dist > 0 && m.cameraPose.target.every(Number.isFinite);
    });
    report.steps.at(-1).galaxy = await page.evaluate(() => window.__DARKMATTER_WORKSPACE__.getPaneMetrics().pane_1);
    await page.keyboard.press('/');
    const search = page.getByRole('searchbox', { name:'Filter organizations and repositories' });
    await search.fill(mobile);
    await page.locator('.dm-spotlight-name', {hasText:mobile}).waitFor();
    await search.press('Enter');
    await page.locator('#estate-label', {hasText:mobile.split('/')[1]}).waitFor();
    await page.waitForFunction(repo => {
      const store = window.__DARKMATTER_WORKSPACE__.store;
      return store.scaleMode !== 'galaxy' && !store.loading && store.model?.repository === repo;
    }, mobile);
    const actual = await page.evaluate(() => window.__DARKMATTER_WORKSPACE__.store.repoKey);
    Object.assign(report.steps.at(-1), { expected:mobile, actual });
    assert.equal(actual, mobile);
    if (fault !== 'denied') {
      const original = fixture.manifest.records.B;
      await page.locator('.source-file-path', { hasText:original.sha.slice(0,8) }).waitFor();
      const restored = page.locator('.diff-add.focus-line', { hasText:rules.B });
      await restored.waitFor();
      assert.equal(await restored.getAttribute('data-path'), target);
      assert.equal(await restored.getAttribute('data-line'), '2');
      const reader = await page.evaluate(() => window.__DARKMATTER_WORKSPACE__.getPaneMetrics().pane_1);
      report.steps.at(-1).restored = reader;
      assert.equal(reader.activeDiffSha, original.sha);
    }
    assert.equal(await page.getByText('Granting Contributor', {exact:false}).count(), 0);
  });
  assert.deepEqual(report.errors, []);
} catch (err) {
  console.log(await page.locator('body').innerText(), report.errors, await page.evaluate(() => window.__DARKMATTER_WORKSPACE__?.getPaneMetrics()));
  if (dir) await page.screenshot({ path: join(dir, 'failure.png') });
  throw err;
} finally {
  if (dir) await context.tracing.stop({ path: join(dir, 'trace.zip') });
  if (dir) writeFileSync(join(dir,'report.json'),JSON.stringify(report,null,2));
  console.log(JSON.stringify(report));
  await browser.close();
  fixture.verify();
  fixture.dispose();
}
