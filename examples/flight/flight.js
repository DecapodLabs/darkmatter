import { WorkspaceStore } from '../../web/morphogenesis/workspace_substrate.js';
import { mountMesh3DView } from '../../web/morphogenesis/workspace_mesh3d.js';
import { createPreviewAdapter } from '../../web/morphogenesis/preview_adapter.js';
const $ = (id) => document.getElementById(id),
  fixture = createPreviewAdapter(),
  repo = 'ref-observatory-core';
const store = new WorkspaceStore({
  adapter: fixture,
  initialRepo: repo,
  initialView: 'repo',
  theme: 'dark',
});
let mesh;
async function boot() {
  await store.loadEstate();
  await store.loadRepo(repo);
  store.setViewFilter('mesh', { labelMode: 'compact' });
  mesh = mountMesh3DView($('stage'), store, store.activePaneId, { move, after });
  if (!mesh.getMetrics().glContextOk)
    throw Error(
      'This study needs WebGL 2. Open it in a desktop browser with hardware acceleration enabled.',
    );
  setup();
}
boot().catch((e) => {
  console.error(e);
  $('error').textContent = e.message;
});
let home,
  points = [],
  target = '',
  lock = '',
  subject = null,
  mode = '',
  undo = [],
  pressed = new Set(),
  fine = false,
  fast = false,
  showing = '',
  flash = 0,
  anchor = null,
  choice = '',
  text = '',
  action = 'Todo',
  event = null,
  drafts = [],
  savedText = {};
const panel = $('panel'),
  edit = (el) => el?.closest?.('input,textarea,select,[contenteditable="true"]'),
  esc = (s) =>
    String(s ?? '').replace(
      /[<>&"']/g,
      (c) => ({ '<': '&lt;', '>': '&gt;', '&': '&amp;', '"': '&quot;', "'": '&#39;' })[c],
    );

const keyPart = (c) => Number(pressed.has(c));
const incidents = [
  {
    type: 'Bug',
    id: 'DM-142',
    name: 'domain/metrics',
    label: 'Totals double after a cache refresh',
    ago: '2m',
    note: 'The second refresh shows 84 requests instead of 42. Reproduced with the same input.',
    agent: 'Codex',
    session: 'run-47',
  },
  {
    type: 'Bug',
    id: 'DM-137',
    name: 'api/gateway',
    label: 'Timeout when replaying a request',
    ago: '18m',
    note: 'The replay exceeds 1 second after a policy change. No cause has been confirmed.',
    agent: 'Claude Code',
    session: 'run-32',
  },
  {
    type: 'Review',
    id: 'DM-119',
    name: 'domain/graph',
    label: 'Check the metrics import cycle',
    ago: '43m',
    note: 'Graph and metrics depend on one another. The dependency is observed. Runtime effects are unknown.',
    agent: 'Antigravity',
    session: 'run-21',
  },
  {
    type: 'Decision',
    id: 'DM-103',
    name: 'kernel/cache',
    label: 'Preserve the cached value on retry',
    ago: '1h',
    note: 'A prior snapshot passed the initial-load test. A retry was never covered.',
    agent: 'Codex',
    session: 'run-11',
  },
];
const rev = () => store.model.headSha.slice(0, 8);
const comp = (id) => points.find((x) => x.id === id);
const links = (id) =>
  store.model.edges.filter((e) => e.edgeKind === 'import' && (e.from === id || e.to === id));
const adjacent = (id, out) =>
  [
    ...new Set(
      links(id)
        .filter((e) => (out ? e.from === id : e.to === id))
        .map((e) => (out ? e.to : e.from)),
    ),
  ].sort();
const notice = (s, ms = 2400) => {
  clearTimeout(flash);
  $('notice').textContent = s;
  flash = setTimeout(() => ($('notice').textContent = ''), ms);
};
function clear() {
  pressed.clear();
  fast = fine = false;
}
function move(cam, dt) {
  if (!pressed.size || mode) return;
  const x = keyPart('KeyD') - keyPart('KeyA'),
    y = keyPart('KeyW') - keyPart('KeyS'),
    spin = keyPart('KeyE') - keyPart('KeyQ'),
    zoom = keyPart('ArrowDown') - keyPart('ArrowUp');
  const rate = (fine || keyPart('KeyZ') ? 0.23 : fast ? 2.45 : 1) * Math.min(0.045, dt);
  if (x || y) {
    if (lock) {
      lock = '';
      subject = null;
      event = null;
      store.selectRecord(null);
    }
    let v = (cam.dist * 0.56 * rate) / Math.hypot(x, y),
      c = Math.cos(cam.yaw),
      s = Math.sin(cam.yaw),
      q = Math.sin(cam.pitch);
    const d = [x * c - y * s * q, y * Math.cos(cam.pitch), -x * s - y * c * q];
    for (let i = 0; i < 3; i++) {
      cam.target[i] += v * d[i];
      cam.tTarget[i] = cam.target[i];
      cam.vTarget[i] = 0;
    }
  }
  if (spin) {
    cam.yaw += spin * rate * 1.28;
    cam.tYaw = cam.yaw;
    cam.vYaw = 0;
  }
  if (zoom) {
    cam.dist = Math.max(3, Math.min(108, cam.dist * Math.exp(rate * zoom * 1.23)));
    cam.tDist = cam.dist;
    cam.vDist = 0;
  }
}
function after(cam, w, h) {
  if (!mesh) return;
  const poseKey = [
    ...cam.target,
    cam.yaw,
    cam.pitch,
    cam.dist,
    w,
    h,
    fast,
    fine,
    lock,
    event?.id,
    keyPart('KeyZ'),
  ].join('|');
  if (after.last === poseKey && showing) return;
  after.last = poseKey;
  points = mesh.points();
  const visible = points.filter(
    (p) => p.visible && p.x > 12 && p.x < w - 12 && p.y > 84 && p.y < h - 105,
  );
  for (const a of visible) a.rank = Math.hypot(a.x - w / 2, a.y - h / 2);
  visible.sort((a, b) => a.rank - b.rank || a.z - b.z || a.id.localeCompare(b.id));
  let near = visible[0],
    old = visible.find((p) => p.id === target);
  if (near && old && old.rank <= near.rank + 8) near = old;
  if (near?.rank > Math.min(w, h) * 0.32) near = null;
  target = near?.id || '';
  const here = lock || target,
    item = comp(here),
    signature = [here, lock, event?.id, fast, fine, keyPart('KeyZ')].join(':');
  if (item && item.visible) {
    const h = $('halo'),
      size = Math.min(137, Math.max(39, 1830 / cam.dist));
    h.style.cssText =
      'display:block;left:' +
      item.x +
      'px;top:' +
      item.y +
      'px;width:' +
      size +
      'px;height:' +
      size +
      'px;opacity:' +
      (lock ? 1 : 0.65);
  } else $('halo').style.display = 'none';
  if (showing === signature) return;
  showing = signature;
  $('mode').textContent = lock ? 'LOCKED' : fine || keyPart('KeyZ') ? 'FINE' : fast ? 'FAST' : 'NEAR';
  $('name').textContent = here || 'Free flight';
  $('grab').disabled = !here;
  $('grab').innerHTML = (lock ? 'Back' : 'Snap') + ' <kbd>F</kbd>';
  $('detail').textContent =
    event?.label ||
    (here
      ? adjacent(here, false).length +
        ' callers   ·   ' +
        adjacent(here, true).length +
        ' imports   ·   ' +
        (incidents.find((i) => i.name === here)?.id || 'No recent reports')
      : 'Press R to return to the full mesh');
}
function remember() {
  undo.push({ pose: mesh.getCameraPose(), lock, event });
  if (undo.length > 36) undo.shift();
}
function focus(id, ev = null) {
  if (!comp(id)) return notice('This module is unavailable in this view.');
  remember();
  clear();
  lock = id;
  event = ev;
  subject = comp(id).rec;
  store.selectRecord(subject);
  const p = mesh.points().find((x) => x.id === id);
  mesh.fly(p.pos, Math.min(18, Math.max(10, mesh.getCameraPose().dist * 0.78)));
}
function back() {
  const prev = undo.pop();
  if (!prev) return reset();
  lock = prev.lock;
  event = prev.event;
  store.selectRecord(comp(lock)?.rec || null);
  mesh.restoreCameraPose(prev.pose);
  clear();
}
function reset() {
  clear();
  undo = [];
  lock = '';
  event = null;
  store.selectRecord(null);
  mesh.restoreCameraPose(home);
  showing = '';
}
function hop(out) {
  const origin = lock || target;
  if (!origin) return notice('Move closer to a component first.');
  const ids = adjacent(origin, out);
  if (!ids.length)
    return notice(
      out
        ? 'No observed imports here. Try ← for callers.'
        : 'No observed callers here. Try → for imports.',
    );
  if (ids.length === 1) return focus(ids[0]);
  openList(
    'links',
    out ? 'Follow an import' : 'Follow a caller',
    ids.map((id) => ({
      name: id,
      label: out ? origin + ' → ' + id : id + ' → ' + origin,
      type: 'Import',
    })),
  );
}
function show(k, title, body) {
  if (mode === 'compose' && $('input'))
    savedText[anchor.key] = { text: $('input').value, choice, action };
  clear();
  $('notice').textContent = '';
  mode = k;
  panel.className = k === 'settings' ? 'settings' : '';
  panel.hidden = false;
  document.body.classList.add('open');
  panel.innerHTML =
    '<button class="close" aria-label="Close">×</button><h2 id="title">' + esc(title) + '</h2>' + body;
  panel.querySelector('.close').onclick = closePanel;
  panel.querySelector('button.close')?.focus({ preventScroll: true });
}
function closePanel() {
  if (mode === 'compose' && $('input'))
    savedText[anchor.key] = { text: $('input').value, choice, action };
  mode = '';
  panel.hidden = true;
  panel.className = '';
  panel.replaceChildren();
  document.body.classList.remove('open');
  clear();
  canvas()?.focus({ preventScroll: true });
}
const canvas = () => document.querySelector('.mesh-gl-canvas');
function openList(k, title, items) {
  show(
    k,
    title,
    '<p class="hsub">↑ ↓ to choose · Enter to fly · Esc to return</p>' +
      items
        .map(
          (it, i) =>
            '<button class="item ' +
            (it.type === 'Bug' ? 'bug' : '') +
            '" data-index="' +
            i +
            '"><small>' +
            esc([it.type, it.id, it.ago].filter(Boolean).join(' · ').toUpperCase()) +
            '</small><strong>' +
            esc(it.label) +
            '</strong><span>' +
            esc(it.name) +
            '</span></button>',
        )
        .join('') +
      '<p class="caption">Synthetic events · Session-only drafts · No live actions</p>',
  );
  const buttons = [...panel.querySelectorAll('.item')];
  let i = 0;
  function sel(n) {
    i = (n + buttons.length) % buttons.length;
    buttons[i].focus();
  }
  buttons.forEach((b, j) => {
    b.onclick = () => {
      const it = items[j];
      closePanel();
      if (it.draft) {
        reviewSaved(it);
        return;
      }
      focus(it.name, it.id ? it : null);
      if (it.id) notice(it.id + '   ·   ' + it.note + '   K to reply', 5000);
    };
    b.onfocus = () => (i = j);
  });
  panel.onkeydown = (e) => {
    if (!['activity', 'links'].includes(mode)) return;
    if (e.key === 'ArrowUp' || e.key === 'ArrowDown') {
      e.preventDefault();
      sel(i + (e.key === 'ArrowDown' ? 1 : -1));
    }
  };
  if (buttons.length) sel(0);
}
function activity() {
  openList('activity', 'Activity', [...incidents, ...drafts]);
}
function reviewSaved(it) {
  show(
    'review',
    'Saved draft',
    '<small>' +
      esc(it.type) +
      ' · ' +
      esc(it.id) +
      '</small><div class="trail">' +
      esc(it.name) +
      ' @ ' +
      esc(it.rev) +
      '</div><div class="box">' +
      esc(it.label) +
      '</div><p>' +
      esc(it.route) +
      '</p><p>' +
      esc(it.context) +
      '</p><p class="caption">In memory only. Nothing was sent or executed.</p><div class="row"><button id="locate">Locate target</button><button id="copy">Copy brief</button></div>',
  );
  $('locate').onclick = () => {
    closePanel();
    if (comp(it.name)) focus(it.name, it.event);
    else reset();
  };
  $('copy').onclick = async () => {
    try {
      await navigator.clipboard.writeText(
        [it.type, it.name + ' @ ' + it.rev, it.label, it.route, it.context].join('\n'),
      );
      $('copy').textContent = 'Copied';
    } catch {
      $('copy').textContent = 'Select text to copy';
    }
  };
}
const agents = ['Codex', 'Claude Code', 'Antigravity · agy'],
  agentModel = ['', '', ''];
const models = [
  { name: 'MLX · Local', addr: 'http://127.0.0.1:8080/v1', local: true },
  { name: 'Ollama · Local', addr: 'http://127.0.0.1:11434/v1', local: true },
  { name: 'NVIDIA NIM', addr: 'https://integrate.api.nvidia.com/v1' },
  { name: 'Gemini API', addr: 'Separate API credentials' },
  { name: 'OpenAI API', addr: 'https://api.openai.com/v1' },
];
let interpreter = 0,
  worker = 0,
  executor = 0,
  sharing = true,
  voiceEnabled = false,
  rec = null,
  voiceStart = 0,
  heard = '',
  recordAt = null,
  run = null,
  runId = 0;
function opts(list, idx) {
  return list
    .map(
      (x, i) =>
        '<option value="' +
        i +
        '" ' +
        (idx === i ? 'selected' : '') +
        '>' +
        esc(x.name || x) +
        '</option>',
    )
    .join('');
}
function row(title, note, id, list, val) {
  return (
    '<div class="line"><div>' +
    title +
    '<p class="caption">' +
    note +
    '</p></div><select aria-label="' +
    title +
    '" id="' +
    id +
    '">' +
    opts(list, val) +
    '</select></div>'
  );
}
function settings(tab = 0) {
  show('settings', 'Settings', '');
  const tabs = ['Routing', 'Models', 'Voice', 'Team context', 'Agents'],
    icons = [
      'M3 5h14m-4-4 4 4-4 4M17 15H3m4 4-4-4 4-4',
      'M2 5l8-4 8 4-8 4z M2 10l8 4 8-4M2 15l8 4 8-4',
      'M7 4a3 3 0 0 1 6 0v5a3 3 0 0 1-6 0z M4 8v1a6 6 0 0 0 12 0V8M10 15v4',
      'M8 6a3 3 0 1 0 0 .01M17 6a3 3 0 1 0 0 .01M1 17a5 5 0 0 1 10 0M12 12a5 5 0 0 1 7 5',
      'M2 5h16v12H2z M6 9l3 2-3 2 M11 14h4 M10 5V2',
    ];
  panel.innerHTML =
    '<div class="side"><small>SETTINGS</small>' +
    tabs
      .map(
        (t, i) =>
          '<button data-t="' +
          i +
          '" class="' +
          (i === tab ? 'sel' : '') +
          '"><svg width="17" height="17" viewBox="0 0 20 20" stroke="currentColor" fill="none" stroke-width="1.5"><path d="' +
          icons[i] +
          '"/></svg>' +
          t +
          '</button>',
      )
      .join('') +
    '</div><div class="content"><button class="close" aria-label="Close">×</button><h2 id="title">' +
    tabs[tab] +
    '</h2><div id="section"></div></div>';
  panel.querySelector('.close').onclick = closePanel;
  panel.querySelectorAll('[data-t]').forEach((b) => (b.onclick = () => settings(+b.dataset.t)));
  const el = $('section');
  if (tab === 0) {
    el.innerHTML =
      '<p class="hsub">Defaults for new requests. Existing runs keep their route.</p>' +
      row('Interpret intent', 'Resolve names and context.', 'intent', models, interpreter) +
      row('Pincher model', 'Generate inside the governed loop.', 'worker', models, worker) +
      row('External agent', 'Delegate through its supported interface.', 'exec', agents, executor) +
      '<div class="box"><small>PINCHER · ROUTE PREVIEW</small><div id="preview"></div><p class="caption">No automatic fallback. External agents keep their own sign-in and execution policies.</p></div><button id="try" class="link">Try a simulated model switch →</button><p class="caption">Simulation only. No provider or agent is connected.</p>';
    function preview() {
      interpreter = +$('intent').value;
      worker = +$('worker').value;
      executor = +$('exec').value;
      $('preview').textContent =
        models[interpreter].name +
        '  →  ' +
        models[worker].name +
        '  ·  ' +
        (models[worker].local && models[interpreter].local
          ? 'Local models'
          : 'Includes remote inference');
    }
    el.onchange = preview;
    preview();
    $('try').onclick = () => {
      closePanel();
      if (run) showRun();
      else compose('Explain the import cycle in metrics', null, 'Ask');
    };
  } else if (tab === 1) {
    el.innerHTML =
      '<p class="hsub">Session profiles for local and remote inference.</p>' +
      models
        .map(
          (m) =>
            '<div class="line"><div>' +
            esc(m.name) +
            '<p class="caption">' +
            esc(m.addr) +
            '</p></div><span class="pill ' +
            (m.local ? 'local' : '') +
            '">' +
            (m.local ? 'Local' : 'Remote') +
            '</span></div>',
        )
        .join('') +
      '<form id="newmodel"><small>NEW MODEL PROFILE</small><label>Model ID<input id="modelname" placeholder="team / code-model" required maxlength="70" autocomplete="off"></label><label>Endpoint · no secrets<input type="url" id="addr" required placeholder="https://inference.example.com/v1" autocomplete="off"></label><p id="bad" class="caption">Use HTTPS for remote endpoints. No credentials or network calls.</p><button class="cta wide">Add profile</button></form>';
    $('newmodel').onsubmit = (e) => {
      e.preventDefault();
      try {
        const u = new URL($('addr').value),
          name = $('modelname').value.trim(),
          local = ['127.0.0.1', 'localhost', '[::1]'].includes(u.hostname);
        if (
          !name ||
          models.some((m) => m.name === name) ||
          u.search ||
          u.hash ||
          u.username ||
          u.password ||
          !(u.protocol === 'https:' || (local && u.protocol === 'http:'))
        )
          throw Error();
        models.push({ name, addr: u.href, local });
        worker = models.length - 1;
        settings(0);
      } catch {
        $('bad').textContent =
          'Use a unique name and HTTPS or loopback URL without credentials, query or fragment.';
      }
    };
  } else if (tab === 2) {
    el.innerHTML =
      $('voiceHelp').innerHTML +
      '<button class="cta wide" id="allow">' +
      (voiceEnabled ? 'Disable voice' : 'Enable voice for this session') +
      '</button><p class="caption" id="micstatus">Requires browser speech recognition and microphone permission. K always works for typing.</p>';
    $('allow').onclick = () => {
      if (!voiceEnabled && !(window.SpeechRecognition || window.webkitSpeechRecognition)) {
        $('micstatus').textContent = 'Speech recognition unavailable. Press K on the mesh to type.';
        return;
      }
      voiceEnabled = !voiceEnabled;
      $('mic').className = voiceEnabled ? 'on' : '';
      $('mic').textContent = voiceEnabled ? 'Space · Talk' : 'Voice off';
      closePanel();
      notice(voiceEnabled ? 'Hold Space to talk · Tap to latch' : 'Voice off');
    };
  } else if (tab === 4) {
    el.innerHTML =
      '<p class="hsub">Choose the preferred model within each agent. The host owns sign-in and checks model availability.</p>' +
      agents
        .map(
          (a, i) =>
            '<div class="line"><div><strong>' +
            a +
            '</strong><p class="caption">' +
            ['Agent session', 'Agent session', 'Official runtime · ACP or headless CLI'][i] +
            '</p></div><input style="width:48%" maxlength="65" aria-label="' +
            a +
            ' model preference" data-agent="' +
            i +
            '" placeholder="Host default" value="' +
            esc(agentModel[i]) +
            '"></div>',
        )
        .join('') +
      '<div class="box"><small>SESSION BOUNDARY</small>Steering goes back to the session that owns the work. Choosing a different agent starts a separate handoff.<p class="caption">Preferences only. No keys, account tokens or API connections. Never use the Antigravity session as a model endpoint.</p></div>';
    el.querySelectorAll('[data-agent]').forEach(
      (x) => (x.oninput = () => (agentModel[x.dataset.agent] = x.value.trim())),
    );
  } else {
    el.innerHTML =
      '<p>Give the next agent a decision and the evidence behind it. Recheck anything that changed.</p><div class="box"><small>OBSERVATORY CORE · TEAM EXAMPLE</small><strong>Preserve cached values on retry</strong><p>Codex · DM-103 · revision 40000000</p><div class="warn">Earlier revision · Recheck required</div><p>Initial load passed. A second refresh was never tested. The metrics report at ' +
      rev() +
      ' is still open.</p></div><label><input type="checkbox" id="shared" ' +
      (sharing ? 'checked' : '') +
      '> Include the sample team record when applicable</label><p class="caption">Synthetic comparison only. No workspace enrollment, upload or subscription.</p>';
    $('shared').onchange = () => (sharing = $('shared').checked);
  }
  panel.querySelector('.close').focus();
}
function at() {
  const id = lock || target || 'Workspace';
  return { id, ev: event, rev: rev(), key: [store.repoKey, rev(), id, event?.id].join('/') };
}
// Only names from this synthetic fixture are candidates. Never execute text.
function resolve(raw) {
  const words = raw
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, ' ')
      .trim()
      .split(/ +/),
    has = (w) => words.includes(w);
  let names = points.filter((p) => has(p.id.split('/').pop())).map((p) => p.id);
  let issue =
    incidents.find((v) => has(v.id.split('-')[1])) ||
    ((has('latest') || has('recent')) && has('bug')
      ? incidents.find((i) => i.type === 'Bug' && (!names.length || names.includes(i.name)))
      : null);
  if (issue && !names.includes(issue.name)) names.push(issue.name);
  if (!names.length) {
    let prefixes = points.filter((p) => has(p.id.split('/')[0])).map((p) => p.id);
    if (prefixes.length) names = prefixes;
  }
  if (has('workspace') || has('everywhere') || has('global')) names.unshift('Workspace');
  return { names: [...new Set(names)], issue };
}
function compose(initial = null, where = null, intent = null) {
  if (initial && run && !run.done && /\b(switch|swap|replace|change (the )?model)\b/i.test(initial)) {
    showRun();
    suggestModel(initial);
    return;
  }
  anchor = where || at();
  const previous = initial === null ? savedText[anchor.key] : null;
  text = initial ?? previous?.text ?? '';
  choice = previous?.text ? previous.choice : '';
  action =
    intent ||
    (previous?.text && previous.action) ||
    (/^(add |create )?(a )?todo\b/i.test(text) ? 'Todo' : anchor.ev ? 'Steer' : 'Todo');
  show(
    'compose',
    'Amnion',
    '<p class="hsub">From ' +
      esc(anchor.id) +
      ' · ' +
      anchor.rev +
      '</p><textarea id="input" aria-label="Instruction" placeholder="Describe the change or name another module…"></textarea><div id="pick"></div><div id="resolution"></div><div class="row"><select id="act" style="width:41%" aria-label="Action">' +
      ['Ask', 'Todo', 'Steer', 'Delegate']
        .map((x) => '<option ' + (x === action ? 'selected' : '') + '>' + x + '</option>')
        .join('') +
      '</select><button class="cta" id="save">Save</button></div><p class="caption">Enter confirms · Esc keeps this draft with its original target. Demo only.</p><small>TRY AN INSTRUCTION</small><div id="examples"></div>',
  );
  const box = $('input');
  box.value = text;
  function render() {
    const res = resolve(box.value),
      multi = res.names.length > 1;
    if (!choice) choice = multi ? '' : res.names[0] || anchor.id;
    const ev =
      res.issue?.name === choice
        ? res.issue
        : anchor.ev?.name === choice
          ? anchor.ev
          : incidents.find((i) => i.name === choice && i.type === 'Bug');
    const need = action === 'Steer' && !ev;
    const inherited = sharing && ['domain/metrics', 'kernel/cache'].includes(choice);
    const route =
      action === 'Steer'
        ? ev
          ? ev.agent + ' · ' + ev.session
          : 'Choose an active report'
        : action === 'Delegate'
          ? agents[executor] + ' · ' + (agentModel[executor] || 'Host default')
          : action === 'Ask'
            ? models[worker].name
            : 'Decapod · todo draft';
    const context = inherited
      ? 'DM-103 · Preserve cached values on retry. Prior check at 40000000 covers first load only. Recheck the second refresh.'
      : 'Current observation only';
    $('pick').innerHTML =
      '<small>DIRECTED TO</small><select id="dst" aria-label="Target"><option value="">Choose a target…</option>' +
      ['Workspace', ...points.map((x) => x.id).sort()]
        .map((id) => '<option ' + (id === choice ? 'selected' : '') + '>' + esc(id) + '</option>')
        .join('') +
      '</select>';
    $('dst').onchange = () => {
      choice = $('dst').value;
      render();
    };
    $('resolution').innerHTML =
      '<div class="route-note">' +
      esc(route) +
      ' · ' +
      rev() +
      '</div>' +
      (choice && choice !== anchor.id
        ? '<div class="warn">Target differs from your starting point.</div>'
        : '') +
      (multi && !choice ? '<p class="warn">Multiple matches. Choose the intended module.</p>' : '') +
      (ev
        ? '<div class="box"><small>' + ev.id + ' · ' + ev.type + '</small>' + esc(ev.label) + '</div>'
        : '') +
      (inherited ? '<p class="caption">Team context · ' + esc(context) + '</p>' : '') +
      (need ? '<p class="warn">No associated run. Choose Todo or Delegate.</p>' : '');
    $('save').textContent =
      action === 'Ask'
        ? 'Simulate run'
        : action === 'Steer'
          ? 'Stage input'
          : action === 'Delegate'
            ? 'Stage handoff'
            : 'Save demo todo';
    $('save').disabled = !choice || !box.value.trim() || need;
    $('save').onclick = () => {
      if ($('save').disabled) return;
      const d = {
        draft: true,
        label: box.value.trim(),
        name: choice,
        id: 'D' + (drafts.length + 1),
        route,
        rev: anchor.rev,
        context,
        type: action,
        event: ev || null,
      };
      box.value = '';
      closePanel();
      if (action === 'Ask') {
        startRun(d);
        return;
      }
      drafts.unshift(d);
      notice('Saved ' + d.id + ' · ' + d.name + ' · B to review · Nothing sent', 3700);
    };
  }
  $('act').onchange = () => {
    action = $('act').value;
    render();
  };
  box.oninput = () => {
    choice = '';
    render();
  };
  box.onkeydown = (e) => {
    if (e.key === 'Enter' && !e.isComposing && !e.shiftKey) {
      e.preventDefault();
      $('save').click();
    }
  };
  for (const [msg, kind] of [
    ['Add a todo to reproduce the latest metrics bug', 'Todo'],
    ['Explain who imports the gateway', 'Ask'],
    ['Reproduce bug 142 with two refreshes', 'Steer'],
  ]) {
    const b = document.createElement('button');
    b.className = 'example';
    b.textContent = msg;
    b.onclick = () => {
      box.value = msg;
      choice = '';
      action = kind;
      $('act').value = kind;
      render();
      box.focus();
    };
    $('examples').append(b);
  }
  render();
  box.focus();
  box.setSelectionRange(box.value.length, box.value.length);
}
// The run is a scripted demonstration. Each generation owns its timer and output.
function startRun(d) {
  if (run && !run.done) {
    savedText[anchor.key] = { text: d.label, choice, action };
    showRun();
    notice('A request is already active. Draft preserved.');
    return;
  }
  const id = d.name,
    incoming = adjacent(id, false),
    outgoing = adjacent(id, true);
  run = {
    id: ++runId,
    d,
    generation: 1,
    model: worker,
    lines: [],
    step: 0,
    done: false,
    log: [],
    script: [
      'Read AGENTS.md and resolve the Decapod task.',
      'Check the repository, revision and active scope.',
      d.context,
      'Inspect ' + id + ' at ' + d.rev + '.',
      id === 'Workspace'
        ? '12 modules · 18 relationships.'
        : 'Callers · ' + (incoming.join(', ') || 'none observed'),
      id === 'Workspace'
        ? 'Graph and metrics import each other.'
        : 'Imports · ' + (outgoing.join(', ') || 'none observed'),
      id === 'domain/metrics' || id === 'domain/graph'
        ? 'Graph and metrics form a cycle. Static links alone cannot prove a runtime failure.'
        : 'These links describe static dependencies only.',
      'Inspection complete. No files changed.',
    ],
  };
  showRun();
  advance();
}
function advance() {
  const r = run,
    g = r.generation;
  if (r.paused || r.done) return;
  const str = r.script[r.step],
    token = str.match(/\S+\s*/g) || [];
  let k = 0;
  r.partial = '';
  function tick() {
    if (r !== run || r.generation !== g || r.paused) return;
    r.partial += token[k++];
    if (k === token.length) {
      r.lines.push({ g, text: r.partial });
      r.partial = '';
      r.step++;
      if (r.step === r.script.length) r.done = true;
    }
    paintRun();
    if (!r.done)
      r.timer = setTimeout(
        k === token.length
          ? () => {
              if (run === r && r.generation === g) advance();
            }
          : tick,
        k === token.length ? 730 : 190,
      );
  }
  tick();
}
function suggestModel(s) {
  const words = s
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, ' ')
    .trim();
  const hit = models
    .map((m, i) => [i, m.name.toLowerCase().split(/[^a-z0-9]+/)[0]])
    .filter(([i, w]) => i !== run.model && w && words.split(' ').includes(w));
  if (hit.length === 1) {
    $('newRoute').value = String(hit[0][0]);
    $('newRoute').onchange();
    $('spoken').textContent = 'Review switch · ' + s;
  } else $('spoken').textContent = 'Choose the replacement model explicitly.';
}
function paintRun() {
  $('feed').innerHTML = '<b class="dot"></b> Activity <kbd>B</kbd>';
  $('feed').title = run.done ? 'Replay complete' : 'Simulating a live run';
  if (mode !== 'run') return;
  $('stream').innerHTML =
    run.lines
      .map(
        (x) =>
          '<div><small>' +
          (x.mark ? 'HANDOFF' : x.partial ? 'CANCELLED · TURN ' + x.g : 'TURN ' + x.g) +
          '</small>' +
          esc(x.text) +
          '</div>',
      )
      .join('') +
    '<div class="green">' +
    esc(run.partial || '') +
    '</div>';
  $('stream').scrollTop = $('stream').scrollHeight;
  $('live').textContent =
    (run.done ? 'Complete' : run.paused ? 'Paused' : 'Generating') +
    '  ·  ' +
    models[run.model].name +
    '  ·  Turn ' +
    run.generation;
  $('switch').disabled = run.done || +$('newRoute').value === run.model;
  $('stop').textContent = run.done ? 'Replay' : run.paused ? 'Resume' : 'Pause';
}
function showRun() {
  const r = run;
  show(
    'run',
    'Pincher · Run ' + String(r.id).padStart(2, '0'),
    '<p class="hsub">Simulated stream · Same task and revision</p><div class="box"><small>' +
      esc(r.d.name) +
      ' · ' +
      r.d.rev +
      '</small>' +
      esc(r.d.label) +
      '</div><div id="live" class="route-note"></div><div id="stream" style="height:178px;overflow:auto;padding:0 4px;font-size:13px"></div><small>REPLACE THE ACTIVE MODEL</small><div id="spoken" class="caption"></div><select id="newRoute" aria-label="Switch to">' +
      opts(models, (r.model + 1) % models.length) +
      '</select><p id="policy" class="caption"></p><div class="row"><button id="stop">Pause</button><button id="switch" class="cta">Switch now</button></div><p class="caption">Scripted fixture. No model calls, network dispatch or tool side effects. Press P to return to this run.</p>',
  );
  $('newRoute').onchange = () => {
    let m = models[+$('newRoute').value];
    $('policy').textContent =
      (m.local
        ? 'Local model. '
        : 'Remote · ' +
          m.addr +
          ' · Would send the prompt, target, applicable team record and confirmed results. ') +
      'Continue from confirmed steps. Discard unfinished text.';
    paintRun();
  };
  $('newRoute').onchange();
  $('stop').onclick = () => {
    if (r.done) {
      startRun(r.d);
      return;
    }
    r.paused = !r.paused;
    clearTimeout(r.timer);
    if (!r.paused) advance();
    paintRun();
  };
  $('switch').onclick = () => {
    let idx = +$('newRoute').value;
    if (r.done || idx === r.model) return;
    clearTimeout(r.timer);
    let prev = r.model;
    const unfinished = r.partial?.trim() || '';
    r.model = idx;
    r.generation++;
    r.paused = false;
    if (unfinished) r.lines.push({ partial: true, g: r.generation - 1, text: unfinished + '…' });
    r.lines.push({
      mark: true,
      text:
        models[prev].name +
        ' → ' +
        models[idx].name +
        '. Stopped turn ' +
        (r.generation - 1) +
        '. Re-read instructions and task state. ' +
        r.step +
        ' confirmed ' +
        (r.step === 1 ? 'step' : 'steps') +
        ' retained.',
    });
    r.partial = '';
    $('spoken').textContent = '';
    $('newRoute').value = String(prev);
    $('newRoute').onchange();
    advance();
  };
}
// Microphone access is opt-in. Capture the subject before transcription begins.
function voice() {
  if (!voiceEnabled) return settings(2);
  if (rec) {
    finishVoice();
    return;
  }
  const R = window.SpeechRecognition || window.webkitSpeechRecognition;
  if (!R) return notice('Use K for text.');
  const r = new R();
  rec = r;
  recordAt = at();
  voiceStart = performance.now();
  heard = '';
  r.lang = 'en-US';
  r.continuous = true;
  r.interimResults = true;
  $('mic').textContent = 'Listening';
  $('mic').className = 'listening';
  $('tele').textContent = 'Listening · Release or tap to finish';
  r.onresult = (e) => {
    if (r !== rec) return;
    heard = Array.from(e.results, (z) => z[0].transcript)
      .join(' ')
      .trim();
    $('tele').textContent = heard || 'Listening…';
  };
  r.onerror = (e) => {
    if (r !== rec) return;
    abortVoice();
    notice('Speech unavailable (' + e.error + '). Press K to type.', 4000);
  };
  r.onend = () => {
    if (r !== rec) return;
    const before = recordAt,
      spoken = heard;
    quiet();
    if (spoken)
      compose(
        spoken,
        before,
        /^(show|what|why|who|how|explain|find)\b/i.test(spoken)
          ? 'Ask'
          : /^(tell|steer|ask the agent)/i.test(spoken)
            ? 'Steer'
            : 'Todo',
      );
    else notice('No speech detected. Press K to type.');
  };
  try {
    r.start();
  } catch {
    abortVoice();
    notice('Use K to type instead.');
  }
}
function quiet() {
  rec = null;
  $('tele').textContent = '';
  $('mic').className = 'on';
  $('mic').textContent = 'Space · Talk';
}
function abortVoice() {
  if (rec) {
    const r = rec;
    quiet();
    try {
      r.abort();
    } catch {}
  }
}
function finishVoice() {
  if (rec) {
    $('tele').textContent = 'Finishing…';
    try {
      rec.stop();
    } catch {
      abortVoice();
    }
  }
}
function help() {
  show(
    'help',
    'Flight controls',
    '<p>Pan toward a block, snap to it, then follow the actual imports. Open Activity to investigate a report.</p>' +
      [
        ['W A S D', 'Pan in screen space'],
        ['Shift / Z', 'Fast / fine movement'],
        ['Q E / ↑ ↓', 'Orbit / zoom'],
        ['F / Esc', 'Snap / return'],
        ['← →', 'Callers / imports'],
        ['B', 'Activity and drafts'],
        ['K / ⌘A / ⌘K', 'Open Amnion'],
        ['Space', 'Hold to talk · tap to latch'],
        ['P', 'Pincher run and model switch'],
        [',', 'Settings'],
        ['R', 'Reset view'],
      ]
        .map(([k, t]) => '<div class="line"><kbd>' + k + '</kbd>' + t + '</div>')
        .join('') +
      '<p class="caption">Synthetic sample. One mesh, two bugs and no real agents. Drafts disappear on reload. Uses the Darkmatter renderer from this checkout.</p>',
  );
}
function setup() {
  $('rev').textContent = rev();
  home = mesh.getCameraPose();
  Object.assign(home, { dist: innerWidth < 670 ? 57 : 39, yaw: 0.18, pitch: 0.56 });
  mesh.restoreCameraPose(home);
  canvas().focus();
  $('grab').onclick = () => (lock ? back() : focus(target));
  $('ask').onclick = () => compose();
  $('feed').onclick = activity;
  $('settings').onclick = () => settings();
  $('help').onclick = help;
  $('mic').onclick = () => (rec ? finishVoice() : settings(2));
  store.subscribe((_, m) => {
    if (m.type === 'select' && !mode) {
      let id = store.selectedRecord?.metadata?.componentId;
      if (id && lock !== id) {
        remember();
        lock = id;
        event = null;
        subject = store.selectedRecord;
      }
    }
  });
  const drive = ['KeyW', 'KeyA', 'KeyS', 'KeyD', 'KeyQ', 'KeyE', 'KeyZ', 'ArrowUp', 'ArrowDown'];
  addEventListener(
    'keydown',
    (e) => {
      if (e.isComposing || e.defaultPrevented) return;
      if (e.key === 'Escape') {
        e.preventDefault();
        if (rec) abortVoice();
        else if (mode) closePanel();
        else if (undo.length || lock) back();
        else reset();
        return;
      }
      if (mode) {
        if (
          mode === 'run' &&
          e.code === 'Space' &&
          !e.repeat &&
          !e.target.closest('select,button') &&
          voiceEnabled
        ) {
          e.preventDefault();
          voice();
          return;
        }
        if (e.key === 'Tab') {
          let els = [...panel.querySelectorAll('button:not(:disabled),select,textarea,input')];
          let i = els.indexOf(document.activeElement);
          if ((i <= 0 && e.shiftKey) || (i === els.length - 1 && !e.shiftKey)) {
            e.preventDefault();
            els[e.shiftKey ? els.length - 1 : 0].focus();
          }
        }
        return;
      }
      if (edit(e.target)) return;
      if ((e.metaKey && !e.shiftKey && !e.altKey && e.code === 'KeyA') || ((e.metaKey || e.ctrlKey) && e.code === 'KeyK')) {
        e.preventDefault();
        if (!rec) compose();
        return;
      }
      if (e.metaKey || e.altKey) return;
      if (e.target.closest?.('button') && ['Space', 'Enter'].includes(e.code) && !rec) return;
      if (e.code === 'ControlLeft' || e.code === 'ControlRight') {
        fine = true;
        return;
      }
      if (e.ctrlKey) return;
      if (e.code.startsWith('Shift')) {
        fast = true;
        return;
      }
      if (drive.includes(e.code)) {
        e.preventDefault();
        fast = e.shiftKey;
        pressed.add(e.code);
        return;
      }
      if (e.repeat) return;
      if (e.code === 'Space') {
        e.preventDefault();
        voice();
        return;
      }
      if (rec) return;
      const fn = {
        KeyF: () => (lock ? back() : target ? focus(target) : notice('No nearby module')),
        KeyB: activity,
        KeyR: reset,
        KeyK: () => compose(),
        Enter: () => compose(),
        KeyP: () => (run ? showRun() : compose('Explain who imports the gateway', null, 'Ask')),
        Comma: () => settings(),
        Slash: help,
        ArrowLeft: () => hop(false),
        ArrowRight: () => hop(true),
      }[e.code];
      if (fn) {
        e.preventDefault();
        fn();
      }
    },
    true,
  );
  addEventListener('keyup', (e) => {
    pressed.delete(e.code);
    fast = e.shiftKey;
    fine = e.ctrlKey;
    if (e.code === 'Space' && rec) {
      if (performance.now() - voiceStart < 280) {
        $('tele').textContent = heard || 'Listening · Tap Space to finish';
      } else finishVoice();
    }
  });
  addEventListener('blur', () => {
    clear();
    abortVoice();
  });
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) {
      clear();
      abortVoice();
    }
  });
  document.addEventListener(
    'pointerdown',
    (e) => {
      if (rec && !e.target.closest('#mic,canvas')) abortVoice();
      if (mode && !panel.contains(e.target) && !e.target.closest('header')) {
        closePanel();
        e.stopPropagation();
        e.preventDefault();
      }
    },
    true,
  );
  window.addEventListener('pagehide', abortVoice);
}
