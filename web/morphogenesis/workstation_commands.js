import { classifyBrowserNavigationUrl } from './browser_surface.js';

export const COMMAND_SYSTEM_SCHEMA = 'darkmatter.modal_commands.v1';
export const KEYBOARD_QUALIFICATION_SCHEMA = 'darkmatter.keyboard_command_qualification.v1';

export const COMMAND_MODES = Object.freeze({
  NORMAL: 'normal',
  PALETTE: 'palette',
  SEARCH: 'search',
  HINTS: 'hints',
  GUIDE: 'guide',
  TERMINAL: 'terminal',
  BROWSER: 'browser',
  INPUT: 'input',
  VOICE_PTT: 'voice_ptt',
});

export const OS_RESERVED_CHORDS = Object.freeze(new Set([
  'Mod+c',
  'Mod+v',
  'Mod+x',
  'Mod+a',
  'Mod+r',
  'Mod+t',
  'Mod+w',
  'Mod+l',
  'Mod+q',
  'Mod+n',
  'Mod+z',
  'Mod+Shift+z',
  'Ctrl+c',
  'Ctrl+v',
  'Ctrl+x',
  'Ctrl+a',
  'Ctrl+r',
  'Ctrl+t',
  'Ctrl+w',
  'Ctrl+l',
  'Ctrl+q',
  'Ctrl+n',
  'Ctrl+z',
]));

export const FLIGHT_RESERVED_KEYS = Object.freeze(new Set(['w', 'a', 's', 'd', 'q', 'e']));
export const FLIGHT_RESERVED_CODES = Object.freeze(new Set(['KeyW', 'KeyA', 'KeyS', 'KeyD', 'KeyQ', 'KeyE']));

const HINT_ALPHABET = 'asdfghjklqwertyuiopzxcvbnm';
const CHORD_TIMEOUT_MS = 900;
const MAX_HELD_INPUT_LOG = 32;
const DEFAULT_CLUSTER_RADIUS_PX = 8;

const GLOBAL_AUTHORITY_REGISTRY = new WeakMap();

/**
 * Generates collision-free, fixed-width prefix-free hint codes for arbitrary
 * target counts (including 200+ dense overlapping targets for #49 / #119).
 */
export function generateTargetHintLabels(count) {
  const n = Math.max(0, Math.floor(Number(count) || 0));
  if (n === 0) return [];
  const alpha = HINT_ALPHABET;
  const base = alpha.length;
  let width = 1;
  while (Math.pow(base, width) < n) width += 1;
  const labels = [];
  for (let i = 0; i < n; i += 1) {
    let val = i;
    let code = '';
    for (let pos = 0; pos < width; pos += 1) {
      code = alpha[val % base] + code;
      val = Math.floor(val / base);
    }
    labels.push(code);
  }
  return labels;
}

/**
 * Verifies that a set of target hint labels is strictly unique, non-empty,
 * lowercase-alphabetic, bounded in length, and prefix-free.
 */
export function verifyPrefixFreeHints(labels = []) {
  const list = Array.isArray(labels) ? labels.map((l) => String(l || '')) : [];
  const seen = new Set();
  const sorted = [...list].sort();
  let maxLen = 0;
  for (let i = 0; i < sorted.length; i += 1) {
    const code = sorted[i];
    if (!code || !/^[a-z]+$/.test(code)) {
      return Object.freeze({ ok: false, reason: 'invalid_label_format', count: list.length, offending: code });
    }
    if (seen.has(code)) {
      return Object.freeze({ ok: false, reason: 'duplicate_hint_label', count: list.length, offending: code });
    }
    seen.add(code);
    if (code.length > maxLen) maxLen = code.length;
    if (i > 0 && code.startsWith(sorted[i - 1])) {
      return Object.freeze({
        ok: false,
        reason: 'prefix_collision',
        count: list.length,
        offending: `${sorted[i - 1]} -> ${code}`,
      });
    }
  }
  return Object.freeze({ ok: true, reason: null, count: list.length, maxLength: maxLen });
}

function isTargetAuthorizedAndVisible(t) {
  if (!t || typeof t !== 'object') return false;
  if (t.authorized === false || t.authorized === null) return false;
  if (t.revoked === true) return false;
  if (t.visible === false || t.hidden === true || t.ariaHidden === true) return false;
  if (t.inActiveScope === false || t.inViewport === false) return false;
  return true;
}

/**
 * Filters strictly to authorized visible targets, groups dense overlapping
 * clusters, and disambiguates duplicate names using repository, module, kind,
 * and deterministic ordinal context (#49 / #119).
 */
export function buildDisambiguatedTargetHints(rawTargets = [], {
  clusterRadiusPx = DEFAULT_CLUSTER_RADIUS_PX,
} = {}) {
  const list = Array.isArray(rawTargets) ? rawTargets : [];
  const authorized = list.filter(isTargetAuthorizedAndVisible);
  const nameCounts = new Map();
  for (const t of authorized) {
    const key = String(t.name || t.label || t.id || '').trim().toLowerCase();
    nameCounts.set(key, (nameCounts.get(key) || 0) + 1);
  }
  const ordered = [...authorized].sort((a, b) => {
    const dy = (Number(a.y) || 0) - (Number(b.y) || 0);
    if (Math.abs(dy) > 4) return dy;
    const dx = (Number(a.x) || 0) - (Number(b.x) || 0);
    if (Math.abs(dx) > 4) return dx;
    const ra = String(a.repo || a.repository || '');
    const rb = String(b.repo || b.repository || '');
    if (ra !== rb) return ra.localeCompare(rb);
    const ma = String(a.module || a.component || a.path || '');
    const mb = String(b.module || b.component || b.path || '');
    if (ma !== mb) return ma.localeCompare(mb);
    const na = String(a.name || a.label || '');
    const nb = String(b.name || b.label || '');
    if (na !== nb) return na.localeCompare(nb);
    return String(a.id || '').localeCompare(String(b.id || ''));
  });

  const codes = generateTargetHintLabels(ordered.length);
  const radius = Math.max(1, Number(clusterRadiusPx) || DEFAULT_CLUSTER_RADIUS_PX);

  // Assign deterministic overlap clusters for dense overlapping projected targets (#49)
  const clusterIds = new Array(ordered.length);
  const clusters = [];
  for (let i = 0; i < ordered.length; i += 1) {
    const x = Number(ordered[i].x) || 0;
    const y = Number(ordered[i].y) || 0;
    let assigned = -1;
    for (let c = 0; c < clusters.length; c += 1) {
      const anchor = clusters[c].anchor;
      if (Math.abs(x - anchor.x) <= radius && Math.abs(y - anchor.y) <= radius) {
        assigned = c;
        break;
      }
    }
    if (assigned < 0) {
      assigned = clusters.length;
      clusters.push({ id: `cluster_${assigned + 1}`, anchor: { x, y }, members: [] });
    }
    clusters[assigned].members.push(i);
    clusterIds[i] = assigned;
  }

  // First build candidate display labels, then ensure zero duplicate displayLabels remain
  const preliminary = ordered.map((t, idx) => {
    const baseName = String(t.name || t.label || t.id || `target-${idx + 1}`).trim();
    const isDuplicate = (nameCounts.get(baseName.toLowerCase()) || 0) > 1;
    const repo = String(t.repo || t.repository || '').trim();
    const mod = String(t.module || t.component || t.path || '').trim();
    const kind = String(t.kind || 'target').trim();
    const disambiguator = isDuplicate ? [repo, mod].filter(Boolean).join(' / ') : '';
    const candidateLabel = disambiguator ? `${baseName} (${disambiguator})` : baseName;
    const cluster = clusters[clusterIds[idx]];
    const clusterIndex = cluster.members.indexOf(idx);
    return {
      hint: codes[idx],
      id: String(t.id || `target_${idx}`),
      name: baseName,
      displayLabel: candidateLabel,
      duplicate: isDuplicate,
      repo,
      module: mod,
      kind,
      x: Number(t.x) || 0,
      y: Number(t.y) || 0,
      clusterId: cluster.id,
      clusterSize: cluster.members.length,
      clusterIndex,
      activate: typeof t.activate === 'function' ? t.activate : null,
    };
  });

  const labelCounts = new Map();
  for (const item of preliminary) {
    const k = item.displayLabel.toLowerCase();
    labelCounts.set(k, (labelCounts.get(k) || 0) + 1);
  }
  const seenLabelOrd = new Map();
  for (const item of preliminary) {
    const k = item.displayLabel.toLowerCase();
    if ((labelCounts.get(k) || 0) > 1) {
      const ord = (seenLabelOrd.get(k) || 0) + 1;
      seenLabelOrd.set(k, ord);
      const suffix = item.id ? `${item.kind}:${item.id}` : `#${ord}`;
      item.displayLabel = `${item.displayLabel} [${suffix}]`;
    }
  }

  return preliminary;
}

export function normalizeKeyChord(chord) {
  const raw = String(chord || '').trim();
  if (!raw) return '';
  if (/[\x00-\x1f\x7f]/.test(raw)) return '';
  if (raw === '`' || raw === 'Backquote') return '`';
  const parts = raw.split('+').map((p) => p.trim()).filter(Boolean);
  if (parts.length === 1) {
    const k = parts[0];
    if (k === 'Escape' || k.toLowerCase() === 'esc') return 'escape';
    if (k === 'Enter' || k.toLowerCase() === 'return') return 'enter';
    if (k === 'Backspace') return 'backspace';
    if (k === 'Space' || k === ' ') return 'space';
    if (k === 'Tab') return 'tab';
    if (k.length === 1 || /^[a-zA-Z]{2}$/.test(k)) return k;
    return k.toLowerCase();
  }
  const mods = [];
  let key = '';
  for (const part of parts) {
    const low = part.toLowerCase();
    if (low === 'cmd' || low === 'meta' || low === 'mod' || low === 'super') mods.push('Mod');
    else if (low === 'ctrl' || low === 'control') mods.push('Ctrl');
    else if (low === 'alt' || low === 'opt' || low === 'option') mods.push('Alt');
    else if (low === 'shift') mods.push('Shift');
    else if (low === 'esc' || low === 'escape') key = 'escape';
    else if (low === 'enter' || low === 'return') key = 'enter';
    else if (low === 'space' || part === ' ') key = 'space';
    else if (low === 'tab') key = 'tab';
    else key = part.length === 1 ? part.toLowerCase() : part.toLowerCase();
  }
  if (!key) return '';
  const modOrder = ['Mod', 'Ctrl', 'Alt', 'Shift'];
  const uniqMods = modOrder.filter((m) => mods.includes(m));
  return [...uniqMods, key].filter(Boolean).join('+');
}

function isAltGraphEvent(ev) {
  if (!ev || typeof ev !== 'object') return false;
  if (typeof ev.getModifierState === 'function') {
    try {
      if (ev.getModifierState('AltGraph')) return true;
    } catch {}
  }
  if (ev.altGraphKey === true) return true;
  // On non-macOS European layouts (e.g. AZERTY), AltGr is delivered as ctrlKey + altKey with a printable key
  if (ev.ctrlKey && ev.altKey && !ev.metaKey && typeof ev.key === 'string' && ev.key.length === 1) {
    return true;
  }
  return false;
}

/**
 * Classifies a keyboard event cleanly across QWERTY, AZERTY, and Dvorak layouts,
 * separating logical characters (`ev.key`), physical scan codes (`ev.code`),
 * IME/dead-key composition, AltGr character entry, OS shortcuts, and 3D flight keys.
 */
export function classifyKeyboardEvent(ev, {
  layout = 'logical',
  flightLayoutMode = 'physical',
} = {}) {
  if (!ev || typeof ev !== 'object') {
    return Object.freeze({
      chord: '',
      physicalCode: '',
      key: '',
      isComposingLike: false,
      isDeadKey: false,
      isAltGraph: false,
      isBackquote: false,
      isFlightKey: false,
      isOsReserved: false,
      isTerminalControlChord: false,
      hasHostModifier: false,
      layout: String(layout || 'logical'),
    });
  }
  const key = String(ev.key || '');
  const code = String(ev.code || '');
  const isDeadKey = key === 'Dead' || key === 'Process' || key === 'Compose';
  const isComposingLike = Boolean(ev.isComposing || ev.keyCode === 229 || ev.which === 229 || isDeadKey);
  const isAltGraph = isAltGraphEvent(ev);
  const hasHostModifier = Boolean(ev.metaKey || ev.ctrlKey || ev.altKey) && !isAltGraph;

  const chord = isComposingLike || isAltGraph ? '' : eventToKeyChord(ev, { layout });
  const isBackquote = !isComposingLike && !isAltGraph && !ev.metaKey && !ev.ctrlKey && !ev.altKey
    && (key === '`' || (code === 'Backquote' && !ev.shiftKey && key !== '~'));

  const lowerKey = key.toLowerCase();
  const isFlightKey = !hasHostModifier && !isComposingLike && !isAltGraph && (
    flightLayoutMode === 'physical'
      ? (FLIGHT_RESERVED_CODES.has(code) || (!code && FLIGHT_RESERVED_KEYS.has(lowerKey)))
      : FLIGHT_RESERVED_KEYS.has(lowerKey)
  );

  const isOsReserved = Boolean(chord && OS_RESERVED_CHORDS.has(chord));
  // Ctrl+<single letter> without Meta/Alt/Shift is a literal UNIX terminal control byte (e.g. Ctrl+C, Ctrl+K, Ctrl+R)
  const isTerminalControlChord = Boolean(ev.ctrlKey && !ev.metaKey && !ev.altKey && !ev.shiftKey && /^[a-zA-Z\[\]\\^_]$/.test(key));

  return Object.freeze({
    chord,
    physicalCode: code,
    key,
    isComposingLike,
    isDeadKey,
    isAltGraph,
    isBackquote,
    isFlightKey,
    isOsReserved,
    isTerminalControlChord,
    hasHostModifier,
    layout: String(layout || 'logical'),
  });
}

export function eventToKeyChord(ev, { layout = 'logical' } = {}) {
  if (!ev) return '';
  const key = String(ev.key || '');
  const code = String(ev.code || '');
  if (!key && !code) return '';
  if (key === 'Dead' || key === 'Process' || key === 'Compose') return '';
  if (isAltGraphEvent(ev)) return '';

  const mods = [];
  if (ev.metaKey) mods.push('Mod');
  if (ev.ctrlKey) mods.push('Ctrl');
  if (ev.altKey) mods.push('Alt');
  if (ev.shiftKey && (ev.metaKey || ev.ctrlKey || ev.altKey || key.length > 1)) mods.push('Shift');

  if (mods.length === 0) {
    if (key === '`') return '`';
    if (code === 'Backquote' && !ev.shiftKey && key !== '~') return '`';
    if (key === 'Escape') return 'escape';
    if (key === 'Enter') return 'enter';
    if (key === 'Backspace') return 'backspace';
    if (key === 'Tab') return 'tab';
    if (key === ' ') return 'space';
    if (layout === 'physical' && /^Key[A-Z]$/.test(code)) {
      const ch = code.slice(3);
      return ev.shiftKey ? ch : ch.toLowerCase();
    }
    return key;
  }

  let normKey = key === ' ' ? 'space'
    : (key === 'Escape' ? 'escape'
      : (key === 'Enter' ? 'enter'
        : (key === 'Tab' ? 'tab'
          : (key === 'Backspace' ? 'backspace' : key.toLowerCase()))));
  // Handle Option/Alt-produced dead/accented glyphs on macOS (e.g. Alt+k) via physical code fallback
  if ((ev.metaKey || ev.ctrlKey || ev.altKey) && (!normKey || normKey.charCodeAt(0) > 127) && /^Key[A-Z]$/.test(code)) {
    normKey = code.slice(3).toLowerCase();
  }
  return [...mods, normKey].filter(Boolean).join('+');
}

function getAttr(el, name) {
  if (!el || typeof el !== 'object') return '';
  if (typeof el.getAttribute === 'function') {
    const val = el.getAttribute(name);
    if (val !== null && val !== undefined) return String(val);
  }
  if (el.attributes && typeof el.attributes.get === 'function') {
    const val = el.attributes.get(name);
    if (val !== null && val !== undefined) return String(val);
  }
  if (el.dataset && name.startsWith('data-')) {
    const camel = name.slice(5).replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
    if (el.dataset[camel] !== undefined) return String(el.dataset[camel]);
  }
  return '';
}

function hasClosest(el, selector) {
  if (!el || typeof el !== 'object') return false;
  if (typeof el.closest === 'function') {
    try {
      if (el.closest(selector)) return true;
    } catch {}
  }
  return false;
}

function findAncestorAttr(el, attrName) {
  let cur = el;
  let guard = 0;
  while (cur && typeof cur === 'object' && guard < 24) {
    const val = getAttr(cur, attrName);
    if (val) return val;
    cur = cur.parentNode || cur.parentElement || null;
    guard += 1;
  }
  return '';
}

export function isTerminalOrEditorElement(el) {
  if (!el || typeof el !== 'object') return false;
  const cls = String(el.className || '');
  if (/\b(?:xterm|xterm-helper-textarea|cm-editor|cm-content|monaco-editor)\b/.test(cls)) return true;
  if (getAttr(el, 'data-terminal-surface') === 'true' || getAttr(el, 'data-terminal-slot') === 'true') return true;
  if (getAttr(el, 'data-editor-surface') === 'true') return true;
  if (findAncestorAttr(el, 'data-terminal-surface') === 'true' || findAncestorAttr(el, 'data-terminal-slot') === 'true') return true;
  if (findAncestorAttr(el, 'data-editor-surface') === 'true') return true;
  if (hasClosest(el, '.xterm, .xterm-helper-textarea, [data-terminal-slot], [data-terminal-surface], [data-editor-surface], .cm-editor, .monaco-editor')) {
    return true;
  }
  return false;
}

export function isEditableElement(el) {
  if (!el || typeof el !== 'object') return false;
  const tag = String(el.tagName || '').toLowerCase();
  if (tag === 'input' || tag === 'textarea' || tag === 'select') return true;
  if (el.isContentEditable === true) return true;
  const ce = getAttr(el, 'contenteditable').toLowerCase();
  if (ce === '' && typeof el.hasAttribute === 'function' && el.hasAttribute('contenteditable')) return true;
  if (ce === 'true' || ce === 'plaintext-only') return true;
  const role = getAttr(el, 'role').toLowerCase();
  if (role === 'textbox' || role === 'searchbox' || role === 'combobox' || role === 'spinbutton') return true;
  if (isTerminalOrEditorElement(el)) return true;
  return false;
}

export function isAccessibilityInteractiveElement(el) {
  if (!el || typeof el !== 'object') return false;
  const tag = String(el.tagName || '').toLowerCase();
  if (tag === 'button' || tag === 'summary' || tag === 'details' || tag === 'option') return true;
  if (tag === 'a' && (el.href || getAttr(el, 'href'))) return true;
  const role = getAttr(el, 'role').toLowerCase();
  return [
    'button',
    'link',
    'menuitem',
    'menuitemcheckbox',
    'menuitemradio',
    'option',
    'tab',
    'switch',
    'checkbox',
    'radio',
    'slider',
    'treeitem',
  ].includes(role);
}

function isInModalDialog(el) {
  if (!el || typeof el !== 'object') return false;
  const tag = String(el.tagName || '').toLowerCase();
  if (tag === 'dialog' && el.open !== false) return true;
  const role = getAttr(el, 'role').toLowerCase();
  if (role === 'dialog' || role === 'alertdialog') return true;
  if (getAttr(el, 'aria-modal') === 'true') return true;
  if (findAncestorAttr(el, 'aria-modal') === 'true') return true;
  if (hasClosest(el, 'dialog[open], [role="dialog"], [role="alertdialog"], [aria-modal="true"]')) return true;
  return false;
}

/**
 * Extracts a canonical, inspectable nativeFocusTarget descriptor from a DOM element
 * or synthetic focus descriptor so focus arbitration never guesses ownership.
 */
export function extractElementFocusTarget(el) {
  if (!el || typeof el !== 'object') return null;
  const tagName = String(el.tagName || '').toUpperCase() || null;
  const role = getAttr(el, 'role').toLowerCase() || (typeof el.role === 'string' ? el.role.toLowerCase() : null);
  const sessionId = String(
    el.sessionId
    || getAttr(el, 'data-session-id')
    || findAncestorAttr(el, 'data-session-id')
    || '',
  ).trim() || null;
  const inTerminal = Boolean(el.inTerminal || isTerminalOrEditorElement(el) && (
    getAttr(el, 'data-terminal-surface') === 'true'
    || getAttr(el, 'data-terminal-slot') === 'true'
    || findAncestorAttr(el, 'data-terminal-surface') === 'true'
    || findAncestorAttr(el, 'data-terminal-slot') === 'true'
    || /\bxterm\b/.test(String(el.className || ''))
    || hasClosest(el, '.xterm, [data-terminal-slot], [data-terminal-surface], #dm-terminal-dock')
  ));
  const inBrowser = Boolean(el.inBrowser
    || getAttr(el, 'data-isolated-browser-viewport') === 'true'
    || findAncestorAttr(el, 'data-isolated-browser-viewport') === 'true'
    || hasClosest(el, '[data-isolated-browser-viewport], #dm-browser-dock'));
  const inEditor = Boolean(el.inEditor
    || getAttr(el, 'data-editor-surface') === 'true'
    || findAncestorAttr(el, 'data-editor-surface') === 'true'
    || hasClosest(el, '[data-editor-surface], .cm-editor, .monaco-editor'));
  const surface = String(
    el.surface
    || getAttr(el, 'data-surface-kind')
    || findAncestorAttr(el, 'data-surface-kind')
    || (inTerminal ? 'terminal' : (inBrowser ? 'browser' : (inEditor ? 'editor' : ''))),
  ).trim() || null;
  return Object.freeze({
    id: String(el.id || getAttr(el, 'id') || '').trim() || null,
    tagName,
    role,
    surface,
    sessionId,
    editable: isEditableElement(el),
    interactiveAT: isAccessibilityInteractiveElement(el),
    inModal: Boolean(el.inModal || isInModalDialog(el)),
    inTerminal,
    inBrowser,
    inEditor,
  });
}

function chordsMatch(registeredChord, eventChord, { allowCtrlForMod = true } = {}) {
  if (!registeredChord || !eventChord) return false;
  if (registeredChord === eventChord) return true;
  if (allowCtrlForMod && registeredChord.startsWith('Mod+') && eventChord === `Ctrl+${registeredChord.slice(4)}`) {
    return true;
  }
  return false;
}

/**
 * One discoverable modal command system and single focus arbitration authority (#119 / #49 / #50).
 * Owns named commands, enabled/disabled reasons, collision-validated remappable chords,
 * fuzzy command palette, `/` search, Vim-style navigation (`j/k/h/l`, `gg/G`, `gt/gT`),
 * prefix-free authorized-only target hints (`f`), compact context key guide (`?`),
 * reduced-motion stopping policy, strict literal input & IME protection, and
 * fail-closed focus safety across agent sessions, popovers, and voice push-to-talk.
 */
export function createModalCommandSystem({
  getContext = () => ({}),
  onModeChange = null,
  onFocusRestore = null,
  onFocusDivergence = null,
  now = () => Date.now(),
} = {}) {
  let mode = COMMAND_MODES.NORMAL;
  let previousMode = COMMAND_MODES.NORMAL;
  let previousFocusTarget = null;
  let sequenceBuffer = '';
  let sequenceTimestamp = 0;
  let hintFilter = '';
  let activeHints = [];
  let selectedHintIndex = 0;
  let searchQuery = '';
  let paletteQuery = '';
  let paletteSelectedIndex = 0;
  let imeComposing = false;
  let lastAriaAnnouncement = '';

  // Reconciled focus & cross-session writer arbitration state (#119)
  let activeRecipientSessionId = null;
  let activeRecipientKind = 'navigation';
  let visualSelectedSessionId = null;
  let activeSurface = 'mesh';
  let activeModelId = null;
  let nativeFocusTarget = null;
  let overlayStack = [];
  let pendingHandoff = null;
  let voicePushToTalk = {
    active: false,
    mode: null,
    targetSessionId: null,
    priorRecipientSessionId: null,
    priorRecipientKind: 'navigation',
    priorModality: COMMAND_MODES.NORMAL,
    priorSurface: 'mesh',
    priorFocusTarget: null,
    attentionChangedDuringPtt: false,
  };
  let divergence = {
    diverged: false,
    reason: null,
    heldInputCount: 0,
    heldInputs: [],
    lastBlockedAt: null,
    indicatorText: '',
  };

  const commands = new Map();
  const customBindings = new Map();
  const listeners = new Set();
  let attachedGlobalListeners = 0;

  function emit(reason, detail = {}) {
    const state = getState();
    for (const fn of [...listeners]) {
      try { fn(state, { reason, ...detail }); } catch {}
    }
  }

  function announce(text) {
    lastAriaAnnouncement = String(text || '').trim();
  }

  function recordDivergence(reason, indicatorText, heldSample = null) {
    const ts = now();
    divergence = {
      diverged: true,
      reason: String(reason || 'focus_diverged'),
      heldInputCount: divergence.heldInputCount + (heldSample ? 1 : 0),
      heldInputs: heldSample
        ? [...divergence.heldInputs.slice(-(MAX_HELD_INPUT_LOG - 1)), { ...heldSample, ts, reason }]
        : divergence.heldInputs,
      lastBlockedAt: heldSample ? ts : divergence.lastBlockedAt,
      indicatorText: String(indicatorText || 'Focus held: confirm recipient session before typing'),
    };
    announce(divergence.indicatorText);
    if (typeof onFocusDivergence === 'function') {
      try { onFocusDivergence(getFocusState(), { reason, heldSample }); } catch {}
    }
    emit('focus_divergence', { reason, indicatorText: divergence.indicatorText });
  }

  function clearDivergence() {
    if (!divergence.diverged && !divergence.reason && !divergence.indicatorText) return;
    divergence = {
      ...divergence,
      diverged: false,
      reason: null,
      indicatorText: '',
    };
  }

  function registerCommand(spec) {
    if (!spec || !spec.id) throw new Error('registerCommand requires an id');
    const id = String(spec.id);
    const aliases = Array.isArray(spec.aliases)
      ? spec.aliases.map((a) => normalizeKeyChord(a)).filter(Boolean)
      : [];
    commands.set(id, {
      id,
      title: String(spec.title || id),
      category: String(spec.category || 'Workspace'),
      description: String(spec.description || ''),
      defaultChord: normalizeKeyChord(spec.defaultChord || ''),
      aliases,
      contexts: Array.isArray(spec.contexts) && spec.contexts.length > 0 ? [...spec.contexts] : [COMMAND_MODES.NORMAL],
      allowInTerminal: Boolean(spec.allowInTerminal),
      allowInBrowser: Boolean(spec.allowInBrowser),
      allowInInput: Boolean(spec.allowInInput),
      allowOsReserved: Boolean(spec.allowOsReserved),
      allowFlightOverride: Boolean(spec.allowFlightOverride),
      remappable: spec.remappable !== false,
      enabled: typeof spec.enabled === 'function' ? spec.enabled : () => ({ enabled: true, ok: true, reason: null }),
      run: typeof spec.run === 'function' ? spec.run : () => ({ ok: true }),
    });
    return id;
  }

  function effectiveChord(cmd) {
    if (customBindings.has(cmd.id)) return customBindings.get(cmd.id);
    return cmd.defaultChord;
  }

  function effectiveChords(cmd) {
    const primary = effectiveChord(cmd);
    const list = [];
    if (primary) list.push(primary);
    // Aliases remain active unless primary was explicitly cleared to '' or collides
    if (!customBindings.has(cmd.id) && Array.isArray(cmd.aliases)) {
      for (const a of cmd.aliases) {
        if (a && !list.includes(a)) list.push(a);
      }
    }
    return list;
  }

  function isMultiKeySeq(chord) {
    return Boolean(chord && chord.length > 1 && !chord.includes('+') && /^[a-zA-Z]{2,}$/.test(chord));
  }

  function validateBinding(commandId, nextChord) {
    const cmd = commands.get(commandId);
    if (!cmd) return { ok: false, reason: 'command_not_found', chord: '' };
    if (!cmd.remappable) return { ok: false, reason: 'not_remappable', chord: effectiveChord(cmd) };
    const raw = String(nextChord ?? '').trim();
    if (!raw) {
      return { ok: true, reason: null, chord: '' };
    }
    const normalized = normalizeKeyChord(raw);
    if (!normalized) {
      return { ok: false, reason: 'invalid_chord', chord: '' };
    }
    if (!cmd.allowOsReserved && OS_RESERVED_CHORDS.has(normalized)) {
      return { ok: false, reason: 'os_reserved_chord', chord: normalized };
    }
    if (
      !cmd.allowFlightOverride
      && cmd.contexts.includes(COMMAND_MODES.NORMAL)
      && normalized.length === 1
      && FLIGHT_RESERVED_KEYS.has(normalized.toLowerCase())
    ) {
      return { ok: false, reason: 'flight_key_collision', chord: normalized };
    }
    for (const other of commands.values()) {
      if (other.id === commandId) continue;
      const sharesContext = other.contexts.some((c) => cmd.contexts.includes(c));
      if (!sharesContext) continue;
      for (const otherChord of effectiveChords(other)) {
        if (otherChord === normalized) {
          return { ok: false, reason: 'chord_collision', collidedWith: other.id, chord: normalized };
        }
        // Prevent ambiguous single-key vs multi-key sequence prefixes (e.g. 'g' vs 'gg')
        const aSeq = isMultiKeySeq(normalized);
        const bSeq = isMultiKeySeq(otherChord);
        if ((aSeq && otherChord.length === 1 && normalized.startsWith(otherChord))
          || (bSeq && normalized.length === 1 && otherChord.startsWith(normalized))) {
          return { ok: false, reason: 'chord_prefix_collision', collidedWith: other.id, chord: normalized };
        }
      }
    }
    return { ok: true, reason: null, chord: normalized };
  }

  function setBinding(commandId, nextChord) {
    const check = validateBinding(commandId, nextChord);
    if (!check.ok) return check;
    customBindings.set(commandId, check.chord);
    emit('binding_updated', { commandId, chord: check.chord });
    return { ok: true, reason: null, chord: check.chord };
  }

  function exportBindings() {
    const out = {};
    for (const [id, chord] of customBindings.entries()) {
      out[id] = chord;
    }
    return Object.freeze(out);
  }

  function importBindings(map = {}) {
    const applied = [];
    const rejected = [];
    if (!map || typeof map !== 'object') {
      return { ok: false, applied, rejected: [{ commandId: '', reason: 'invalid_bindings_map' }] };
    }
    for (const [commandId, chord] of Object.entries(map)) {
      const res = setBinding(commandId, chord);
      if (res.ok) applied.push({ commandId, chord: res.chord });
      else rejected.push({ commandId, chord: String(chord ?? ''), reason: res.reason, collidedWith: res.collidedWith || null });
    }
    return { ok: rejected.length === 0, applied, rejected };
  }

  function resetBindings() {
    customBindings.clear();
    emit('bindings_reset', {});
  }

  function evaluateEnabled(cmd, ctx) {
    try {
      const res = cmd.enabled(ctx);
      if (typeof res === 'boolean') {
        const reason = res ? null : 'Unavailable in current context';
        return { enabled: res, reason, disabledReason: reason };
      }
      if (res && typeof res === 'object') {
        const ok = res.ok !== false && res.enabled !== false;
        const reason = ok ? null : String(res.reason || 'Unavailable in current context');
        return { enabled: ok, reason, disabledReason: reason };
      }
      return { enabled: true, reason: null, disabledReason: null };
    } catch {
      const reason = 'Command availability check failed';
      return { enabled: false, reason, disabledReason: reason };
    }
  }

  function listCommands(query = '') {
    const ctx = { ...getContext(), focus: getFocusState(), mode };
    const q = String(query || '').trim().toLowerCase();
    const out = [];
    for (const cmd of commands.values()) {
      const chord = effectiveChord(cmd);
      const chords = effectiveChords(cmd);
      const availability = evaluateEnabled(cmd, ctx);
      const haystack = `${cmd.title} ${cmd.category} ${cmd.description} ${cmd.id} ${chords.join(' ')}`.toLowerCase();
      let score = 1;
      if (q) {
        const titleLow = cmd.title.toLowerCase();
        const idLow = cmd.id.toLowerCase();
        const idx = haystack.indexOf(q);
        if (idx < 0) {
          let qi = 0;
          let consecutive = 0;
          let maxConsecutive = 0;
          for (let hi = 0; hi < haystack.length && qi < q.length; hi += 1) {
            if (haystack[hi] === q[qi]) {
              qi += 1;
              consecutive += 1;
              if (consecutive > maxConsecutive) maxConsecutive = consecutive;
            } else {
              consecutive = 0;
            }
          }
          if (qi < q.length) continue;
          score = 10 + maxConsecutive * 3;
        } else if (titleLow.startsWith(q) || idLow === q) {
          score = 120;
        } else if (titleLow.includes(q)) {
          score = 80;
        } else if (idx === 0) {
          score = 70;
        } else {
          score = 40;
        }
      }
      out.push({
        id: cmd.id,
        title: cmd.title,
        category: cmd.category,
        description: cmd.description,
        chord,
        chords,
        defaultChord: cmd.defaultChord,
        contexts: cmd.contexts,
        remappable: cmd.remappable,
        enabled: availability.enabled,
        reason: availability.reason,
        disabledReason: availability.disabledReason,
        score,
      });
    }
    out.sort((a, b) => (b.score - a.score) || Number(b.enabled) - Number(a.enabled) || a.title.localeCompare(b.title));
    return out;
  }

  function executeCommand(commandId, args = {}) {
    const cmd = commands.get(commandId);
    if (!cmd) return { ok: false, executed: false, reason: 'command_not_found' };
    const ctx = { ...getContext(), focus: getFocusState(), mode };
    const availability = evaluateEnabled(cmd, ctx);
    if (!availability.enabled) {
      announce(`${cmd.title} unavailable: ${availability.reason}`);
      emit('command_blocked', { commandId, reason: availability.reason });
      return { ok: false, executed: false, reason: availability.reason };
    }
    const result = cmd.run(ctx, args);
    announce(`Executed ${cmd.title}`);
    emit('command_executed', { commandId, result });
    return { ok: true, executed: true, result };
  }

  function setImeComposing(active) {
    imeComposing = Boolean(active);
    emit('ime_composition_changed', { imeComposing });
  }

  function syncNativeFocus(el) {
    nativeFocusTarget = extractElementFocusTarget(el);
    if (nativeFocusTarget?.surface) {
      activeSurface = nativeFocusTarget.surface;
    }
    // Reconcile native focus session against active writer session fail-closed!
    if (
      activeRecipientSessionId
      && nativeFocusTarget?.sessionId
      && nativeFocusTarget.sessionId !== activeRecipientSessionId
      && overlayStack.length === 0
      && !voicePushToTalk.active
    ) {
      recordDivergence(
        'recipient_native_focus_mismatch',
        `Focus held: native focus (${nativeFocusTarget.sessionId}) diverges from active writer (${activeRecipientSessionId})`,
      );
    }
    return nativeFocusTarget;
  }

  function setFocusRecipient({
    sessionId = null,
    kind = 'navigation',
    surface = null,
    nativeFocusTarget: focusEl = undefined,
    modelId = undefined,
    explicit = true,
  } = {}) {
    const nextSession = sessionId ? String(sessionId).trim() : null;
    activeRecipientSessionId = nextSession;
    activeRecipientKind = String(kind || (nextSession ? 'terminal' : 'navigation'));
    if (nextSession) visualSelectedSessionId = nextSession;
    if (surface) activeSurface = String(surface);
    if (modelId !== undefined) activeModelId = modelId ? String(modelId) : null;
    if (focusEl !== undefined) {
      nativeFocusTarget = extractElementFocusTarget(focusEl);
    }
    if (explicit) {
      pendingHandoff = null;
      clearDivergence();
    }
    if (activeRecipientKind === 'terminal') {
      mode = COMMAND_MODES.TERMINAL;
    } else if (activeRecipientKind === 'browser') {
      mode = COMMAND_MODES.BROWSER;
    } else if (activeRecipientKind === 'voice') {
      mode = COMMAND_MODES.VOICE_PTT;
    } else if (activeRecipientKind === 'navigation') {
      mode = COMMAND_MODES.NORMAL;
    }
    emit('focus_recipient_changed', {
      activeRecipientSessionId,
      activeRecipientKind,
      activeSurface,
    });
    return getFocusState();
  }

  /**
   * Switches visual attention, view, model, or selected agent session WITHOUT
   * silently redirecting live keyboard writes to a different terminal/session.
   * When an active writer exists (or voice PTT is live), clears implicit routing
   * and enters explicit fail-closed pendingHandoff until confirmed (#119).
   */
  function switchAttention({
    visualSessionId = undefined,
    surface = undefined,
    modelId = undefined,
    reason = 'attention_switch',
  } = {}) {
    const prevRecipient = activeRecipientSessionId;
    const prevKind = activeRecipientKind;
    const nextVisual = visualSessionId !== undefined
      ? (visualSessionId ? String(visualSessionId).trim() : null)
      : visualSelectedSessionId;
    const nextSurface = surface !== undefined ? String(surface || activeSurface) : activeSurface;
    const nextModel = modelId !== undefined ? (modelId ? String(modelId) : null) : activeModelId;

    const sessionChanged = nextVisual !== prevRecipient && (Boolean(prevRecipient) || Boolean(nextVisual));
    const surfaceChangedAway = Boolean(prevRecipient) && surface !== undefined && nextSurface !== activeSurface;
    const modelChanged = modelId !== undefined && nextModel !== activeModelId && (Boolean(prevRecipient) || Boolean(voicePushToTalk.active));

    visualSelectedSessionId = nextVisual;
    activeSurface = nextSurface;
    activeModelId = nextModel;

    if (voicePushToTalk.active && (sessionChanged || modelChanged)) {
      voicePushToTalk.attentionChangedDuringPtt = true;
      pendingHandoff = Object.freeze({
        fromSessionId: voicePushToTalk.targetSessionId || prevRecipient,
        toSessionId: nextVisual,
        toKind: nextSurface === 'terminal' ? 'terminal' : 'agent_chat',
        reason: String(reason),
        requestedAt: now(),
        confirmed: false,
      });
      recordDivergence(
        'voice_ptt_attention_switch_requires_handoff',
        `Voice/input held after ${reason}: confirm handoff to ${nextVisual || nextSurface}`,
      );
      return getFocusState();
    }

    if (overlayStack.length > 0 && (sessionChanged || modelChanged || surfaceChangedAway)) {
      // Mark top overlay so closing it will NOT silently resume writing to the stale recipient
      const top = overlayStack[overlayStack.length - 1];
      top.attentionChangedWhileOpen = true;
      top.pendingTargetSessionId = nextVisual;
      top.pendingReason = String(reason);
    }

    if (prevRecipient && (sessionChanged || surfaceChangedAway || modelChanged)) {
      activeRecipientSessionId = null;
      activeRecipientKind = 'held';
      pendingHandoff = Object.freeze({
        fromSessionId: prevRecipient,
        fromKind: prevKind,
        toSessionId: nextVisual,
        toKind: nextSurface === 'terminal' ? 'terminal' : (nextVisual ? 'agent_chat' : 'navigation'),
        reason: String(reason),
        requestedAt: now(),
        confirmed: false,
      });
      if (mode === COMMAND_MODES.TERMINAL || mode === COMMAND_MODES.BROWSER) {
        previousMode = mode;
        mode = COMMAND_MODES.NORMAL;
        if (typeof onModeChange === 'function') {
          onModeChange(mode, { previousMode, activeHints });
        }
      }
      recordDivergence(
        'session_switch_unconfirmed_handoff',
        `Focus held after ${reason}: confirm handoff to ${nextVisual || nextSurface} (previous writer: ${prevRecipient})`,
      );
    } else {
      emit('attention_switched', { visualSelectedSessionId, activeSurface, activeModelId, reason });
    }
    return getFocusState();
  }

  function confirmFocusHandoff(targetSessionId, {
    kind = null,
    surface = null,
    nativeFocusTarget: focusEl = undefined,
  } = {}) {
    const resolvedSession = String(targetSessionId || pendingHandoff?.toSessionId || visualSelectedSessionId || '').trim();
    if (!resolvedSession) {
      return { ok: false, reason: 'no_target_session_to_confirm', focus: getFocusState() };
    }
    const resolvedKind = kind || pendingHandoff?.toKind || (surface === 'terminal' ? 'terminal' : 'agent_chat');
    const resolvedSurface = surface || (resolvedKind === 'terminal' ? 'terminal' : activeSurface);
    setFocusRecipient({
      sessionId: resolvedSession,
      kind: resolvedKind,
      surface: resolvedSurface,
      nativeFocusTarget: focusEl !== undefined
        ? focusEl
        : { id: `session-${resolvedSession}`, tagName: resolvedKind === 'terminal' ? 'TEXTAREA' : 'DIV', surface: resolvedSurface, sessionId: resolvedSession, inTerminal: resolvedKind === 'terminal' },
      explicit: true,
    });
    announce(`Focus handoff confirmed to ${resolvedSession}`);
    return { ok: true, reason: null, sessionId: resolvedSession, focus: getFocusState() };
  }

  function cancelFocusHandoff() {
    pendingHandoff = null;
    activeRecipientSessionId = null;
    activeRecipientKind = 'navigation';
    clearDivergence();
    exitToNormal({ restoreFocus: false });
    announce('Focus handoff cancelled; returned to workspace navigation');
    return getFocusState();
  }

  function pushOverlay({
    id,
    kind = 'popover',
    modal = true,
    returnFocus = null,
  } = {}) {
    const overlayId = String(id || `overlay_${overlayStack.length + 1}`);
    const existingIdx = overlayStack.findIndex((o) => o.id === overlayId);
    if (existingIdx >= 0) overlayStack.splice(existingIdx, 1);
    const entry = {
      id: overlayId,
      kind: String(kind || 'popover'),
      modal: Boolean(modal),
      returnFocus: returnFocus || previousFocusTarget || null,
      priorRecipientSessionId: activeRecipientSessionId,
      priorRecipientKind: activeRecipientKind,
      priorModality: mode,
      priorSurface: activeSurface,
      attentionChangedWhileOpen: false,
      pendingTargetSessionId: null,
      pendingReason: null,
    };
    overlayStack.push(entry);
    emit('overlay_pushed', { overlayId, kind: entry.kind, depth: overlayStack.length });
    return getFocusState();
  }

  function popOverlay(id = null, { restoreFocus = true } = {}) {
    if (overlayStack.length === 0) return getFocusState();
    let idx = overlayStack.length - 1;
    if (id) {
      const found = overlayStack.findIndex((o) => o.id === String(id));
      if (found >= 0) idx = found;
    }
    const [popped] = overlayStack.splice(idx, 1);
    if (popped.attentionChangedWhileOpen) {
      // Do NOT blindly restore old writer or write to new session if model/session switched in popover!
      activeRecipientSessionId = null;
      activeRecipientKind = 'held';
      mode = COMMAND_MODES.NORMAL;
      pendingHandoff = Object.freeze({
        fromSessionId: popped.priorRecipientSessionId,
        toSessionId: popped.pendingTargetSessionId || visualSelectedSessionId,
        toKind: activeSurface === 'terminal' ? 'terminal' : 'agent_chat',
        reason: popped.pendingReason || 'popover_session_switch',
        requestedAt: now(),
        confirmed: false,
      });
      recordDivergence(
        'session_switch_unconfirmed_handoff',
        `Focus held after popover selection: confirm handoff to ${pendingHandoff.toSessionId || activeSurface}`,
      );
    } else if (overlayStack.length === 0) {
      activeRecipientSessionId = popped.priorRecipientSessionId;
      activeRecipientKind = popped.priorRecipientKind;
      activeSurface = popped.priorSurface;
      if (popped.priorModality === COMMAND_MODES.TERMINAL || popped.priorModality === COMMAND_MODES.BROWSER) {
        mode = popped.priorModality;
      } else {
        mode = COMMAND_MODES.NORMAL;
      }
      if (restoreFocus && typeof onFocusRestore === 'function') {
        onFocusRestore(popped.returnFocus);
      }
    }
    emit('overlay_popped', { overlayId: popped.id, depth: overlayStack.length });
    return getFocusState();
  }

  function startVoicePushToTalk({
    targetSessionId = null,
    mode: pttMode = 'hold',
    focusTarget = null,
  } = {}) {
    const resolvedTarget = String(targetSessionId || activeRecipientSessionId || visualSelectedSessionId || '').trim() || null;
    voicePushToTalk = {
      active: true,
      mode: pttMode === 'latch' ? 'latch' : 'hold',
      targetSessionId: resolvedTarget,
      priorRecipientSessionId: activeRecipientSessionId,
      priorRecipientKind: activeRecipientKind,
      priorModality: mode,
      priorSurface: activeSurface,
      priorFocusTarget: focusTarget || previousFocusTarget || null,
      attentionChangedDuringPtt: false,
    };
    mode = COMMAND_MODES.VOICE_PTT;
    if (typeof onModeChange === 'function') {
      onModeChange(mode, { previousMode: voicePushToTalk.priorModality, activeHints });
    }
    announce(`Voice push-to-talk active (${resolvedTarget || 'workspace'})`);
    emit('voice_ptt_started', { targetSessionId: resolvedTarget, mode: voicePushToTalk.mode });
    return getFocusState();
  }

  function stopVoicePushToTalk({ restoreFocus = true } = {}) {
    if (!voicePushToTalk.active) return getFocusState();
    const prev = { ...voicePushToTalk };
    voicePushToTalk = {
      active: false,
      mode: null,
      targetSessionId: null,
      priorRecipientSessionId: null,
      priorRecipientKind: 'navigation',
      priorModality: COMMAND_MODES.NORMAL,
      priorSurface: activeSurface,
      priorFocusTarget: null,
      attentionChangedDuringPtt: false,
    };
    if (prev.attentionChangedDuringPtt) {
      activeRecipientSessionId = null;
      activeRecipientKind = 'held';
      mode = COMMAND_MODES.NORMAL;
      recordDivergence(
        'voice_ptt_attention_switch_requires_handoff',
        `Focus held after voice push-to-talk session change: confirm handoff to ${visualSelectedSessionId || activeSurface}`,
      );
    } else {
      activeRecipientSessionId = prev.priorRecipientSessionId;
      activeRecipientKind = prev.priorRecipientKind;
      activeSurface = prev.priorSurface;
      mode = prev.priorModality;
      clearDivergence();
      if (restoreFocus && typeof onFocusRestore === 'function') {
        onFocusRestore(prev.priorFocusTarget);
      }
    }
    if (typeof onModeChange === 'function') {
      onModeChange(mode, { previousMode: COMMAND_MODES.VOICE_PTT, activeHints });
    }
    announce('Voice push-to-talk released');
    emit('voice_ptt_stopped', { restoredSessionId: activeRecipientSessionId });
    return getFocusState();
  }

  /**
   * Fail-closed input dispatch gate evaluated BEFORE every terminal or agent
   * session write (#119). Reconciles shortcut modality, overlay stack, voice PTT,
   * native focus target, and active writer session so keystrokes never reach
   * the wrong session.
   */
  function authorizeSessionInput({
    targetSessionId,
    inputKind = 'key',
    payload = '',
    activeElement = null,
    event = null,
  } = {}) {
    const target = String(targetSessionId || '').trim();
    if (activeElement) {
      nativeFocusTarget = extractElementFocusTarget(activeElement);
    }
    const sample = {
      targetSessionId: target || null,
      inputKind: String(inputKind || 'key'),
      payloadBytes: typeof payload === 'string' ? payload.length : 0,
    };

    if (event && (event.isComposing || event.keyCode === 229 || event.which === 229 || event.key === 'Dead' || event.key === 'Process')) {
      return Object.freeze({
        allowed: false,
        action: 'drop',
        reason: 'ime_composing_passthrough',
        recipientSessionId: activeRecipientSessionId,
        indicatorText: 'IME composition active',
        snapshot: getFocusState(),
      });
    }

    if (overlayStack.length > 0 || mode === COMMAND_MODES.PALETTE || mode === COMMAND_MODES.SEARCH || mode === COMMAND_MODES.HINTS || mode === COMMAND_MODES.GUIDE) {
      const topOverlay = overlayStack[overlayStack.length - 1]?.id || mode;
      const indicator = `Input held: overlay (${topOverlay}) owns keyboard focus`;
      recordDivergence('overlay_active_blocks_session_write', indicator, sample);
      return Object.freeze({
        allowed: false,
        action: 'hold',
        reason: 'overlay_active_blocks_session_write',
        recipientSessionId: activeRecipientSessionId,
        indicatorText: indicator,
        snapshot: getFocusState(),
      });
    }

    if (voicePushToTalk.active || mode === COMMAND_MODES.VOICE_PTT) {
      if (
        inputKind === 'voice_transcript'
        && !voicePushToTalk.attentionChangedDuringPtt
        && target
        && target === voicePushToTalk.targetSessionId
      ) {
        return Object.freeze({
          allowed: true,
          action: 'deliver',
          reason: 'authorized_voice_ptt_recipient',
          recipientSessionId: target,
          indicatorText: '',
          snapshot: getFocusState(),
        });
      }
      const reason = voicePushToTalk.attentionChangedDuringPtt
        ? 'voice_ptt_attention_switch_requires_handoff'
        : 'voice_ptt_active_blocks_session_write';
      const indicator = 'Input held: voice push-to-talk owns active modality';
      recordDivergence(reason, indicator, sample);
      return Object.freeze({
        allowed: false,
        action: 'hold',
        reason,
        recipientSessionId: voicePushToTalk.targetSessionId,
        indicatorText: indicator,
        snapshot: getFocusState(),
      });
    }

    if (pendingHandoff && !pendingHandoff.confirmed) {
      const indicator = `Input held: confirm focus handoff to ${pendingHandoff.toSessionId || activeSurface} (previous writer: ${pendingHandoff.fromSessionId || 'none'})`;
      recordDivergence('session_switch_unconfirmed_handoff', indicator, sample);
      return Object.freeze({
        allowed: false,
        action: 'hold',
        reason: 'session_switch_unconfirmed_handoff',
        recipientSessionId: null,
        indicatorText: indicator,
        snapshot: getFocusState(),
      });
    }

    if (!target || !activeRecipientSessionId) {
      const indicator = `Input held: no confirmed active writer for ${target || 'unknown session'}`;
      recordDivergence('no_active_writer_recipient', indicator, sample);
      return Object.freeze({
        allowed: false,
        action: 'hold',
        reason: 'no_active_writer_recipient',
        recipientSessionId: activeRecipientSessionId,
        indicatorText: indicator,
        snapshot: getFocusState(),
      });
    }

    if (target !== activeRecipientSessionId) {
      const indicator = `Input held: active writer is ${activeRecipientSessionId}, not ${target}`;
      recordDivergence('target_session_mismatch', indicator, sample);
      return Object.freeze({
        allowed: false,
        action: 'hold',
        reason: 'target_session_mismatch',
        recipientSessionId: activeRecipientSessionId,
        indicatorText: indicator,
        snapshot: getFocusState(),
      });
    }

    if (nativeFocusTarget?.sessionId && nativeFocusTarget.sessionId !== target) {
      const indicator = `Input held: native focus (${nativeFocusTarget.sessionId}) diverges from target (${target})`;
      recordDivergence('recipient_native_focus_mismatch', indicator, sample);
      return Object.freeze({
        allowed: false,
        action: 'hold',
        reason: 'recipient_native_focus_mismatch',
        recipientSessionId: activeRecipientSessionId,
        indicatorText: indicator,
        snapshot: getFocusState(),
      });
    }

    if (nativeFocusTarget?.inModal) {
      const indicator = 'Input held: modal dialog owns native keyboard focus';
      recordDivergence('modal_native_focus_blocks_session_write', indicator, sample);
      return Object.freeze({
        allowed: false,
        action: 'hold',
        reason: 'modal_native_focus_blocks_session_write',
        recipientSessionId: activeRecipientSessionId,
        indicatorText: indicator,
        snapshot: getFocusState(),
      });
    }

    if (visualSelectedSessionId && visualSelectedSessionId !== activeRecipientSessionId) {
      const indicator = `Input held: visual selection (${visualSelectedSessionId}) diverges from writer (${activeRecipientSessionId})`;
      recordDivergence('visual_vs_writer_mismatch', indicator, sample);
      return Object.freeze({
        allowed: false,
        action: 'hold',
        reason: 'visual_vs_writer_mismatch',
        recipientSessionId: activeRecipientSessionId,
        indicatorText: indicator,
        snapshot: getFocusState(),
      });
    }

    return Object.freeze({
      allowed: true,
      action: 'deliver',
      reason: 'authorized_active_recipient',
      recipientSessionId: activeRecipientSessionId,
      indicatorText: '',
      snapshot: getFocusState(),
    });
  }

  function setMode(nextMode, { focusTarget = null, targets = null, sessionId = undefined } = {}) {
    if (!Object.values(COMMAND_MODES).includes(nextMode)) return mode;
    if (mode !== nextMode) {
      if (mode === COMMAND_MODES.NORMAL || mode === COMMAND_MODES.TERMINAL || mode === COMMAND_MODES.BROWSER) {
        previousMode = mode;
      }
      if (focusTarget !== null) previousFocusTarget = focusTarget;
      mode = nextMode;
      sequenceBuffer = '';
      if (nextMode === COMMAND_MODES.HINTS) {
        hintFilter = '';
        selectedHintIndex = 0;
        activeHints = buildDisambiguatedTargetHints(Array.isArray(targets) ? targets : (getContext().visibleTargets || []));
        announce(`Target hints open: ${activeHints.length} authorized visible targets`);
      } else {
        hintFilter = '';
        selectedHintIndex = 0;
        activeHints = [];
      }
      if (nextMode === COMMAND_MODES.PALETTE) {
        paletteSelectedIndex = 0;
        announce('Command palette open');
      } else if (nextMode === COMMAND_MODES.GUIDE) {
        announce('Context keyboard guide open');
      } else if (nextMode === COMMAND_MODES.TERMINAL) {
        activeSurface = 'terminal';
        activeRecipientKind = 'terminal';
        if (sessionId) {
          activeRecipientSessionId = String(sessionId);
          visualSelectedSessionId = activeRecipientSessionId;
          pendingHandoff = null;
          clearDivergence();
        }
      } else if (nextMode === COMMAND_MODES.BROWSER) {
        activeSurface = 'browser';
        activeRecipientKind = 'browser';
      } else if (nextMode === COMMAND_MODES.NORMAL) {
        if (activeRecipientKind === 'terminal' || activeRecipientKind === 'browser') {
          activeRecipientKind = 'navigation';
          activeRecipientSessionId = null;
        }
      }
      if (typeof onModeChange === 'function') {
        onModeChange(mode, { previousMode, activeHints });
      }
      emit('mode_changed', { mode, previousMode });
    }
    return mode;
  }

  function exitToNormal({ restoreFocus = true } = {}) {
    const target = previousFocusTarget;
    mode = COMMAND_MODES.NORMAL;
    sequenceBuffer = '';
    hintFilter = '';
    selectedHintIndex = 0;
    activeHints = [];
    if (overlayStack.length > 0) {
      overlayStack = [];
    }
    if (activeRecipientKind === 'terminal' || activeRecipientKind === 'browser' || activeRecipientKind === 'overlay') {
      activeRecipientKind = 'navigation';
      activeRecipientSessionId = null;
    }
    if (typeof onModeChange === 'function') {
      onModeChange(mode, { previousMode, activeHints });
    }
    if (restoreFocus && typeof onFocusRestore === 'function') {
      onFocusRestore(target);
    }
    announce('Returned to workspace navigation');
    emit('mode_exited', { mode, restoredTarget: restoreFocus ? target : null });
    return { mode, restoredTarget: target };
  }

  function isHostEscapeChord(ev) {
    if (!ev) return false;
    const key = String(ev.key || '');
    return key === 'Escape' && (Boolean(ev.shiftKey) && (Boolean(ev.ctrlKey) || Boolean(ev.metaKey) || Boolean(ev.altKey)));
  }

  function handleKeyDown(ev, { activeElement = null, layout = 'logical' } = {}) {
    if (!ev || ev.defaultPrevented) {
      return { handled: false, reason: 'already_prevented' };
    }

    // Reconcile native focus BEFORE evaluating shortcuts (#119)
    const effectiveActiveEl = activeElement || ev.target || null;
    if (effectiveActiveEl) {
      syncNativeFocus(effectiveActiveEl);
    }

    const classified = classifyKeyboardEvent(ev, {
      layout: layout || getContext().keyboardLayout || 'logical',
      flightLayoutMode: getContext().flightLayoutMode || 'physical',
    });

    // Never intercept IME text composition, keyCode 229, dead keys, or AltGr character entry (#119)
    if (imeComposing || classified.isComposingLike) {
      return { handled: false, reason: 'ime_composing' };
    }
    if (classified.isAltGraph) {
      return { handled: false, reason: 'altgraph_passthrough' };
    }

    const editable = isEditableElement(effectiveActiveEl);
    const inATControl = isAccessibilityInteractiveElement(effectiveActiveEl);
    const inModal = isInModalDialog(effectiveActiveEl);
    const key = classified.key;
    const chord = classified.chord;

    // Explicit safe host escape chord exits TERMINAL, BROWSER, or VOICE_PTT back to NORMAL
    if ((mode === COMMAND_MODES.TERMINAL || mode === COMMAND_MODES.BROWSER || mode === COMMAND_MODES.VOICE_PTT) && isHostEscapeChord(ev)) {
      ev.preventDefault?.();
      if (mode === COMMAND_MODES.VOICE_PTT) {
        stopVoicePushToTalk({ restoreFocus: true });
      } else {
        exitToNormal({ restoreFocus: true });
      }
      return { handled: true, action: 'host_escape_to_normal', mode };
    }

    // Voice PTT mode: never route literal keys to workspace or underlying sessions
    if (mode === COMMAND_MODES.VOICE_PTT) {
      if (key === 'Escape') {
        ev.preventDefault?.();
        stopVoicePushToTalk({ restoreFocus: true });
        return { handled: true, action: 'voice_ptt_cancelled', mode };
      }
      return { handled: false, reason: 'voice_ptt_active' };
    }

    // In TERMINAL or BROWSER mode (or native focus inside terminal/browser), NEVER steal literal input
    if (mode === COMMAND_MODES.TERMINAL || mode === COMMAND_MODES.BROWSER || nativeFocusTarget?.inTerminal || nativeFocusTarget?.inBrowser) {
      const surfaceMode = (mode === COMMAND_MODES.TERMINAL || nativeFocusTarget?.inTerminal)
        ? COMMAND_MODES.TERMINAL
        : COMMAND_MODES.BROWSER;
      // Preserve UNIX Ctrl+<letter> control chords (Ctrl+C, Ctrl+D, Ctrl+K, Ctrl+R, Ctrl+L) inside terminals!
      if (surfaceMode === COMMAND_MODES.TERMINAL && classified.isTerminalControlChord) {
        return { handled: false, reason: 'passthrough_terminal_ctrl' };
      }
      for (const cmd of commands.values()) {
        const allowed = surfaceMode === COMMAND_MODES.TERMINAL ? cmd.allowInTerminal : cmd.allowInBrowser;
        if (!allowed) continue;
        if (!(ev.metaKey || ev.ctrlKey || ev.altKey)) continue;
        // Require Meta or Ctrl+Shift in terminal so plain Ctrl+K never steals readline kill-line
        const allowCtrlForMod = surfaceMode !== COMMAND_MODES.TERMINAL || Boolean(ev.shiftKey);
        const matched = effectiveChords(cmd).some((c) => c.includes('+') && chordsMatch(c, chord, { allowCtrlForMod }));
        if (matched) {
          ev.preventDefault?.();
          const res = executeCommand(cmd.id, { event: ev });
          return { handled: true, commandId: cmd.id, result: res };
        }
      }
      return { handled: false, reason: `passthrough_${surfaceMode}` };
    }

    // Compact Context Key Guide mode (?)
    if (mode === COMMAND_MODES.GUIDE) {
      if (key === 'Escape' || key === '?') {
        ev.preventDefault?.();
        exitToNormal({ restoreFocus: true });
        return { handled: true, action: 'guide_closed', mode };
      }
      return { handled: false, reason: 'overlay_guide' };
    }

    // In PALETTE or SEARCH mode, Escape cancels and restores focus; arrow/Enter handled by overlay
    if (mode === COMMAND_MODES.PALETTE || mode === COMMAND_MODES.SEARCH) {
      if (key === 'Escape') {
        ev.preventDefault?.();
        exitToNormal({ restoreFocus: true });
        return { handled: true, action: 'exit_overlay', mode };
      }
      if (mode === COMMAND_MODES.PALETTE) {
        const items = listCommands(paletteQuery);
        if (key === 'ArrowDown' || (ev.ctrlKey && key.toLowerCase() === 'n') || (!editable && key === 'j')) {
          if (items.length > 0) {
            ev.preventDefault?.();
            paletteSelectedIndex = (paletteSelectedIndex + 1) % items.length;
            emit('palette_selection_changed', { index: paletteSelectedIndex, item: items[paletteSelectedIndex] });
            return { handled: true, action: 'palette_next', index: paletteSelectedIndex };
          }
        }
        if (key === 'ArrowUp' || (ev.ctrlKey && key.toLowerCase() === 'p') || (!editable && key === 'k')) {
          if (items.length > 0) {
            ev.preventDefault?.();
            paletteSelectedIndex = (paletteSelectedIndex - 1 + items.length) % items.length;
            emit('palette_selection_changed', { index: paletteSelectedIndex, item: items[paletteSelectedIndex] });
            return { handled: true, action: 'palette_prev', index: paletteSelectedIndex };
          }
        }
        if (key === 'Enter') {
          ev.preventDefault?.();
          const chosen = items[paletteSelectedIndex] || items.find((c) => c.enabled);
          if (!chosen) return { handled: true, action: 'palette_empty' };
          if (!chosen.enabled) {
            announce(`${chosen.title} disabled: ${chosen.reason}`);
            emit('palette_item_disabled', { commandId: chosen.id, reason: chosen.reason });
            return { handled: true, action: 'palette_disabled', commandId: chosen.id, reason: chosen.reason };
          }
          exitToNormal({ restoreFocus: false });
          const res = executeCommand(chosen.id, { event: ev });
          return { handled: true, action: 'palette_executed', commandId: chosen.id, result: res };
        }
      }
      return { handled: false, reason: `overlay_${mode}` };
    }

    // In HINTS mode, incremental prefix filtering + keyboard-only navigation activates authorized target
    if (mode === COMMAND_MODES.HINTS) {
      if (key === 'Escape') {
        ev.preventDefault?.();
        exitToNormal({ restoreFocus: true });
        return { handled: true, action: 'hints_cancelled' };
      }
      if (key === 'Backspace') {
        ev.preventDefault?.();
        hintFilter = hintFilter.slice(0, -1);
        selectedHintIndex = 0;
        const matches = getMatchingHints();
        announce(`${matches.length} matching target hints`);
        emit('hints_filtered', { hintFilter, matches });
        return { handled: true, action: 'hints_backspace', hintFilter };
      }
      if (key === 'ArrowDown' || (ev.ctrlKey && key.toLowerCase() === 'n')) {
        const matches = getMatchingHints();
        if (matches.length > 0) {
          ev.preventDefault?.();
          selectedHintIndex = (selectedHintIndex + 1) % matches.length;
          emit('hints_selection_changed', { selectedHintIndex, target: matches[selectedHintIndex] });
          return { handled: true, action: 'hints_next', selectedHintIndex };
        }
      }
      if (key === 'ArrowUp' || (ev.ctrlKey && key.toLowerCase() === 'p')) {
        const matches = getMatchingHints();
        if (matches.length > 0) {
          ev.preventDefault?.();
          selectedHintIndex = (selectedHintIndex - 1 + matches.length) % matches.length;
          emit('hints_selection_changed', { selectedHintIndex, target: matches[selectedHintIndex] });
          return { handled: true, action: 'hints_prev', selectedHintIndex };
        }
      }
      if (key === 'Enter') {
        const matches = getMatchingHints();
        const chosen = matches[selectedHintIndex] || matches[0];
        if (chosen) {
          ev.preventDefault?.();
          exitToNormal({ restoreFocus: false });
          if (typeof chosen.activate === 'function') chosen.activate(chosen);
          announce(`Activated ${chosen.displayLabel}`);
          emit('hint_activated', { target: chosen });
          return { handled: true, action: 'hint_activated', target: chosen };
        }
      }
      if (key.length === 1 && !ev.metaKey && !ev.ctrlKey && !ev.altKey && /[a-z]/i.test(key)) {
        ev.preventDefault?.();
        hintFilter += key.toLowerCase();
        selectedHintIndex = 0;
        const matches = getMatchingHints();
        const exact = matches.find((m) => m.hint === hintFilter);
        if (exact && matches.length === 1) {
          exitToNormal({ restoreFocus: false });
          if (typeof exact.activate === 'function') exact.activate(exact);
          announce(`Activated ${exact.displayLabel}`);
          emit('hint_activated', { target: exact });
          return { handled: true, action: 'hint_activated', target: exact };
        }
        announce(matches.length > 0 ? `${matches.length} matching hints for ${hintFilter}` : `No target hint matching ${hintFilter}`);
        emit('hints_filtered', { hintFilter, matches });
        return { handled: true, action: 'hints_filtered', hintFilter, matchCount: matches.length };
      }
      return { handled: false, reason: 'hints_ignored_key' };
    }

    // Editable DOM inputs, editors, or open modal inputs: NEVER steal bare keys or backtick!
    if (editable || (inModal && !ev.metaKey && !ev.ctrlKey && !ev.altKey)) {
      if (key === 'Escape') {
        if (editable) effectiveActiveEl?.blur?.();
        return { handled: false, reason: editable ? 'editable_escape' : 'modal_escape' };
      }
      if (classified.isOsReserved) {
        return { handled: false, reason: 'native_os_shortcut' };
      }
      for (const cmd of commands.values()) {
        if (!cmd.allowInInput) continue;
        if (!(ev.metaKey || ev.ctrlKey || ev.altKey)) continue;
        const matched = effectiveChords(cmd).some((c) => c.includes('+') && chordsMatch(c, chord, { allowCtrlForMod: true }));
        if (matched) {
          ev.preventDefault?.();
          const res = executeCommand(cmd.id, { event: ev });
          return { handled: true, commandId: cmd.id, result: res };
        }
      }
      return { handled: false, reason: editable ? 'editable_passthrough' : 'modal_passthrough' };
    }

    // Preserve native accessibility controls' Space/Enter/Arrow/Tab keys
    if (inATControl && !ev.metaKey && !ev.ctrlKey && !ev.altKey) {
      if (['Enter', ' ', 'Tab', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(key)) {
        return { handled: false, reason: 'accessibility_control_passthrough' };
      }
    }

    // Preserve native OS/browser shortcuts (Cmd/Ctrl+C/V/X/A/R/T/W/L/Z) unless explicitly bound
    if (classified.isOsReserved) {
      return { handled: false, reason: 'native_os_shortcut' };
    }

    // Preserve 3D WASD/QE flight controls when 3D flight context is active
    const ctxNow = getContext();
    const flightProtected = Boolean(ctxNow.flightActive || ctxNow.preserveFlightKeys === true || (ctxNow.activeSurface === 'mesh' && ctxNow.preserveFlightKeys !== false));
    if (flightProtected && classified.isFlightKey && !sequenceBuffer) {
      return { handled: false, reason: 'flight_control_passthrough' };
    }

    // NORMAL mode: handle Escape for cancelling pending chords or closing top overlay
    if (key === 'Escape') {
      if (sequenceBuffer) {
        sequenceBuffer = '';
        ev.preventDefault?.();
        emit('chord_cancelled', {});
        return { handled: true, action: 'chord_cancelled' };
      }
      if (overlayStack.length > 0) {
        ev.preventDefault?.();
        popOverlay(null, { restoreFocus: true });
        return { handled: true, action: 'overlay_popped' };
      }
    }

    // NORMAL mode: handle two-key Vim chords (gg, gt, gT, gb) with bounded timeout
    const t = now();
    if (sequenceBuffer && (t - sequenceTimestamp) > CHORD_TIMEOUT_MS) {
      sequenceBuffer = '';
    }

    if (!ev.metaKey && !ev.ctrlKey && !ev.altKey && key.length === 1) {
      const candidateSeq = sequenceBuffer + key;
      if (sequenceBuffer) {
        for (const cmd of commands.values()) {
          if (cmd.contexts.includes(COMMAND_MODES.NORMAL) && effectiveChords(cmd).includes(candidateSeq)) {
            sequenceBuffer = '';
            ev.preventDefault?.();
            const res = executeCommand(cmd.id, { event: ev });
            return { handled: true, commandId: cmd.id, result: res };
          }
        }
        sequenceBuffer = '';
      } else {
        const hasPrefix = [...commands.values()].some((cmd) => (
          cmd.contexts.includes(COMMAND_MODES.NORMAL)
          && effectiveChords(cmd).some((c) => isMultiKeySeq(c) && c.startsWith(key))
        ));
        const hasExact = [...commands.values()].some((cmd) => (
          cmd.contexts.includes(COMMAND_MODES.NORMAL)
          && effectiveChords(cmd).includes(key)
        ));
        if (hasPrefix && !hasExact) {
          sequenceBuffer = key;
          sequenceTimestamp = t;
          ev.preventDefault?.();
          emit('chord_pending', { prefix: sequenceBuffer });
          return { handled: true, action: 'chord_pending', prefix: sequenceBuffer };
        }
      }
    }

    // Direct single-chord dispatch in NORMAL mode (with physical Backquote fallback for backtick command)
    for (const cmd of commands.values()) {
      if (!cmd.contexts.includes(COMMAND_MODES.NORMAL)) continue;
      const chords = effectiveChords(cmd);
      const matched = chords.some((c) => (
        chordsMatch(c, chord, { allowCtrlForMod: true })
        || (c === '`' && classified.isBackquote)
      ));
      if (matched) {
        ev.preventDefault?.();
        const res = executeCommand(cmd.id, { event: ev });
        return { handled: true, commandId: cmd.id, result: res };
      }
    }

    return { handled: false, reason: 'unmatched' };
  }

  function getMatchingHints() {
    if (!hintFilter) return activeHints;
    return activeHints.filter((h) => h.hint.startsWith(hintFilter));
  }

  function getOverlapCluster(targetId) {
    const item = activeHints.find((h) => h.id === String(targetId || ''));
    if (!item) return [];
    return activeHints.filter((h) => h.clusterId === item.clusterId);
  }

  function getContextKeyGuide() {
    if (mode === COMMAND_MODES.TERMINAL) {
      return [
        { chord: 'Ctrl+Shift+Esc', label: 'Return to workspace navigation', category: 'Focus', id: 'host.escape_focus' },
        { chord: 'Mod+k', label: 'Command palette', category: 'Navigation', id: 'palette.open' },
      ];
    }
    if (mode === COMMAND_MODES.BROWSER) {
      return [
        { chord: 'Ctrl+Shift+Esc', label: 'Return to workspace navigation', category: 'Focus', id: 'host.escape_focus' },
        { chord: 'Mod+k', label: 'Command palette', category: 'Navigation', id: 'palette.open' },
      ];
    }
    if (mode === COMMAND_MODES.VOICE_PTT) {
      return [
        { chord: 'Release V / Esc', label: 'End voice push-to-talk and restore focus', category: 'Voice', id: 'voice.stop' },
        { chord: 'Ctrl+Shift+Esc', label: 'Safe host focus escape', category: 'Focus', id: 'host.escape_focus' },
      ];
    }
    if (mode === COMMAND_MODES.HINTS) {
      return [
        { chord: 'a-z', label: 'Filter authorized target hint', category: 'Hints', id: 'hints.filter' },
        { chord: '↑/↓', label: 'Cycle dense overlap cluster', category: 'Hints', id: 'hints.cycle' },
        { chord: 'Enter', label: 'Activate selected hint', category: 'Hints', id: 'hints.activate' },
        { chord: 'Backspace', label: 'Undo hint character', category: 'Hints', id: 'hints.undo' },
        { chord: 'Esc', label: 'Cancel hints and restore focus', category: 'Hints', id: 'hints.cancel' },
      ];
    }
    if (mode === COMMAND_MODES.PALETTE) {
      return [
        { chord: '↑/↓', label: 'Move command selection', category: 'Palette', id: 'palette.move' },
        { chord: 'Enter', label: 'Run enabled command', category: 'Palette', id: 'palette.run' },
        { chord: 'Esc', label: 'Close palette and restore focus', category: 'Palette', id: 'palette.close' },
      ];
    }
    const items = listCommands('')
      .filter((c) => c.enabled && c.chord && c.contexts.includes(COMMAND_MODES.NORMAL))
      .slice(0, 18)
      .map((c) => ({ chord: c.chord, label: c.title, category: c.category, id: c.id }));
    const ctxNow = getContext();
    if (ctxNow.activeSurface === 'mesh' || ctxNow.flightActive) {
      items.push({ chord: 'W/A/S/D + Q/E', label: '3D camera flight (preserved)', category: '3D Flight', id: 'flight.wasdqe' });
    }
    return items;
  }

  function getFocusState() {
    return Object.freeze({
      activeRecipientSessionId,
      activeRecipientKind,
      visualSelectedSessionId,
      activeSurface,
      activeModelId,
      modality: mode,
      overlayStack: Object.freeze(overlayStack.map((o) => Object.freeze({
        id: o.id,
        kind: o.kind,
        modal: o.modal,
        priorRecipientSessionId: o.priorRecipientSessionId,
        priorModality: o.priorModality,
        attentionChangedWhileOpen: o.attentionChangedWhileOpen,
      }))),
      nativeFocusTarget,
      voicePushToTalk: Object.freeze({
        active: voicePushToTalk.active,
        mode: voicePushToTalk.mode,
        targetSessionId: voicePushToTalk.targetSessionId,
        attentionChangedDuringPtt: voicePushToTalk.attentionChangedDuringPtt,
      }),
      pendingHandoff,
      divergence: Object.freeze({
        diverged: divergence.diverged,
        reason: divergence.reason,
        heldInputCount: divergence.heldInputCount,
        lastBlockedAt: divergence.lastBlockedAt,
        indicatorText: divergence.indicatorText,
      }),
      imeComposing,
      listenerCount: attachedGlobalListeners,
    });
  }

  function getState() {
    return {
      schemaVersion: COMMAND_SYSTEM_SCHEMA,
      mode,
      previousMode,
      sequenceBuffer,
      hintFilter,
      selectedHintIndex,
      activeHintCount: activeHints.length,
      matchingHintCount: getMatchingHints().length,
      searchQuery,
      paletteQuery,
      paletteSelectedIndex,
      imeComposing,
      lastAriaAnnouncement,
      listenerCount: attachedGlobalListeners,
      reducedMotionPreferred: Boolean(getContext().reducedMotion),
      focus: getFocusState(),
    };
  }

  function _setAttachedGlobalListenerCount(count) {
    attachedGlobalListeners = Math.max(0, Number(count) || 0);
  }

  return Object.freeze({
    registerCommand,
    validateBinding,
    setBinding,
    exportBindings,
    importBindings,
    resetBindings,
    listCommands,
    executeCommand,
    setMode,
    exitToNormal,
    handleKeyDown,
    getMatchingHints,
    getOverlapCluster,
    getContextKeyGuide,
    setSearchQuery(q) { searchQuery = String(q || ''); },
    setPaletteQuery(q) { paletteQuery = String(q || ''); paletteSelectedIndex = 0; emit('palette_query_changed', { paletteQuery }); },
    setImeComposing,
    syncNativeFocus,
    setFocusRecipient,
    switchAttention,
    confirmFocusHandoff,
    cancelFocusHandoff,
    pushOverlay,
    popOverlay,
    startVoicePushToTalk,
    stopVoicePushToTalk,
    authorizeSessionInput,
    getFocusState,
    getState,
    _setAttachedGlobalListenerCount,
    subscribe(fn) {
      if (typeof fn !== 'function') return () => {};
      listeners.add(fn);
      return () => listeners.delete(fn);
    },
  });
}

/**
 * Registers the complete canonical #119 modal command catalog on a command system instance.
 */
export function registerDefaultWorkstationCommands(cmd, handlers = {}) {
  if (!cmd || typeof cmd.registerCommand !== 'function') {
    throw new Error('registerDefaultWorkstationCommands requires a modal command system');
  }
  const h = handlers || {};

  cmd.registerCommand({
    id: 'palette.open',
    title: 'Open Command Palette',
    category: 'Navigation',
    description: 'Search and invoke workspace commands by keyboard',
    defaultChord: 'Mod+k',
    aliases: [':'],
    contexts: [COMMAND_MODES.NORMAL, COMMAND_MODES.TERMINAL, COMMAND_MODES.BROWSER],
    allowInTerminal: true,
    allowInBrowser: true,
    allowInInput: true,
    run: (ctx, args) => {
      if (typeof h.openPalette === 'function') return h.openPalette(ctx, args);
      cmd.setMode(COMMAND_MODES.PALETTE);
      return { ok: true, mode: COMMAND_MODES.PALETTE };
    },
  });

  cmd.registerCommand({
    id: 'search.open',
    title: 'Search Workspace',
    category: 'Navigation',
    description: 'Filter modules, files, decisions, and evidence',
    defaultChord: '/',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => {
      if (typeof h.openSearch === 'function') return h.openSearch(ctx, args);
      cmd.setMode(COMMAND_MODES.SEARCH);
      return { ok: true, mode: COMMAND_MODES.SEARCH };
    },
  });

  cmd.registerCommand({
    id: 'hints.open',
    title: 'Show Target Hints',
    category: 'Navigation',
    description: 'Show prefix-free keyboard hints for authorized visible targets',
    defaultChord: 'f',
    contexts: [COMMAND_MODES.NORMAL],
    enabled: (ctx) => {
      if (ctx.scaleMode === 'galaxy') {
        return { enabled: false, reason: 'In galaxy view, f opens isolate; select a repository for target hints' };
      }
      if (Array.isArray(ctx.visibleTargets) && ctx.visibleTargets.filter(isTargetAuthorizedAndVisible).length === 0) {
        return { enabled: false, reason: 'No authorized visible targets available' };
      }
      return { enabled: true, reason: null };
    },
    run: (ctx, args) => {
      if (typeof h.openHints === 'function') return h.openHints(ctx, args);
      cmd.setMode(COMMAND_MODES.HINTS, { targets: ctx.visibleTargets || [] });
      return { ok: true, count: cmd.getMatchingHints().length };
    },
  });

  cmd.registerCommand({
    id: 'terminal.toggle',
    title: 'Toggle Repository Terminal',
    category: 'Terminal',
    description: 'Open or hide repo-scoped PTY terminal from navigation context only',
    defaultChord: '`',
    contexts: [COMMAND_MODES.NORMAL],
    allowInTerminal: false,
    allowInBrowser: false,
    allowInInput: false,
    enabled: (ctx) => ctx.readOnly
      ? { enabled: false, reason: 'Terminal unavailable in read-only mode' }
      : { enabled: true, reason: null },
    run: (ctx, args) => (typeof h.toggleTerminal === 'function' ? h.toggleTerminal(ctx, args) : { ok: true }),
  });

  cmd.registerCommand({
    id: 'nav.down',
    title: 'Move Down / Next Target',
    category: 'Navigation',
    defaultChord: 'j',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => (typeof h.navDown === 'function' ? h.navDown(ctx, args) : { ok: true, delta: 1 }),
  });

  cmd.registerCommand({
    id: 'nav.up',
    title: 'Move Up / Previous Target',
    category: 'Navigation',
    defaultChord: 'k',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => (typeof h.navUp === 'function' ? h.navUp(ctx, args) : { ok: true, delta: -1 }),
  });

  cmd.registerCommand({
    id: 'nav.left',
    title: 'Move Left / Previous Pane',
    category: 'Navigation',
    defaultChord: 'h',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => (typeof h.navLeft === 'function' ? h.navLeft(ctx, args) : { ok: true, axis: 'x', delta: -1 }),
  });

  cmd.registerCommand({
    id: 'nav.right',
    title: 'Move Right / Next Pane',
    category: 'Navigation',
    defaultChord: 'l',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => (typeof h.navRight === 'function' ? h.navRight(ctx, args) : { ok: true, axis: 'x', delta: 1 }),
  });

  cmd.registerCommand({
    id: 'nav.top',
    title: 'Jump to Top',
    category: 'Navigation',
    defaultChord: 'gg',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => (typeof h.navTop === 'function' ? h.navTop(ctx, args) : { ok: true, position: 'top' }),
  });

  cmd.registerCommand({
    id: 'nav.bottom',
    title: 'Jump to Bottom',
    category: 'Navigation',
    defaultChord: 'G',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => (typeof h.navBottom === 'function' ? h.navBottom(ctx, args) : { ok: true, position: 'bottom' }),
  });

  cmd.registerCommand({
    id: 'tab.next',
    title: 'Next Workspace Tab',
    category: 'Workspace',
    defaultChord: 'gt',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => (typeof h.nextTab === 'function' ? h.nextTab(ctx, args) : { ok: true, delta: 1 }),
  });

  cmd.registerCommand({
    id: 'tab.prev',
    title: 'Previous Workspace Tab',
    category: 'Workspace',
    defaultChord: 'gT',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => (typeof h.prevTab === 'function' ? h.prevTab(ctx, args) : { ok: true, delta: -1 }),
  });

  cmd.registerCommand({
    id: 'resource.open',
    title: 'Open URL or Workspace Resource',
    category: 'Navigation',
    description: 'Open a validated HTTPS URL in isolated browser or inspect a local workspace resource',
    defaultChord: 'o',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args = {}) => {
      const rawTarget = String(args.url || args.resource || '').trim();
      if (rawTarget && (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(rawTarget) || rawTarget.includes('.'))) {
        const verdict = classifyBrowserNavigationUrl(rawTarget, {
          darkmatterLoopbackPort: ctx.darkmatterLoopbackPort || null,
          allowedLocalPreviewPorts: ctx.allowedLocalPreviewPorts || [],
        });
        if (!verdict.allowed) {
          return { ok: false, blocked: true, reason: verdict.reason };
        }
        if (typeof h.openUrl === 'function') {
          return h.openUrl(verdict.normalizedUrl, verdict, ctx);
        }
        return { ok: true, action: verdict.action, url: verdict.normalizedUrl };
      }
      if (typeof h.openResource === 'function') {
        return h.openResource(rawTarget, ctx, args);
      }
      return { ok: true, resource: rawTarget };
    },
  });

  cmd.registerCommand({
    id: 'guide.toggle',
    title: 'Toggle Context Key Guide',
    category: 'Help',
    description: 'Show compact bindings for the active keyboard context',
    defaultChord: '?',
    contexts: [COMMAND_MODES.NORMAL],
    run: (ctx, args) => {
      if (typeof h.toggleGuide === 'function') return h.toggleGuide(ctx, args);
      if (cmd.getState().mode === COMMAND_MODES.GUIDE) {
        cmd.exitToNormal({ restoreFocus: true });
      } else {
        cmd.setMode(COMMAND_MODES.GUIDE);
      }
      return { ok: true, mode: cmd.getState().mode };
    },
  });

  cmd.registerCommand({
    id: 'host.escape_focus',
    title: 'Escape Terminal / Browser Focus',
    category: 'Focus',
    description: 'Safe host modifier chord returning focus from terminal or isolated browser',
    defaultChord: 'Ctrl+Shift+escape',
    contexts: [COMMAND_MODES.TERMINAL, COMMAND_MODES.BROWSER, COMMAND_MODES.VOICE_PTT],
    allowInTerminal: true,
    allowInBrowser: true,
    remappable: false,
    run: () => cmd.exitToNormal({ restoreFocus: true }),
  });

  cmd.registerCommand({
    id: 'workspace.split_horizontal',
    title: 'Split Workspace Horizontally',
    category: 'Workspace',
    defaultChord: 'Mod+\\',
    contexts: [COMMAND_MODES.NORMAL],
    enabled: (ctx) => ctx.hasModel === false
      ? { enabled: false, reason: 'Load a repository first' }
      : { enabled: true, reason: null },
    run: (ctx, args) => (typeof h.splitHorizontal === 'function' ? h.splitHorizontal(ctx, args) : { ok: true }),
  });

  cmd.registerCommand({
    id: 'workspace.focus_mode',
    title: 'Toggle Focus Mode',
    category: 'Workspace',
    defaultChord: 'z',
    contexts: [COMMAND_MODES.NORMAL],
    enabled: (ctx) => ctx.scaleMode === 'galaxy'
      ? { enabled: false, reason: 'Focus mode applies inside a repository workspace' }
      : { enabled: true, reason: null },
    run: (ctx, args) => (typeof h.toggleFocusMode === 'function' ? h.toggleFocusMode(ctx, args) : { ok: true }),
  });

  cmd.registerCommand({
    id: 'browser.toggle',
    title: 'Toggle Isolated Browser Surface',
    category: 'Browser',
    defaultChord: 'Mod+Shift+b',
    contexts: [COMMAND_MODES.NORMAL, COMMAND_MODES.TERMINAL, COMMAND_MODES.BROWSER],
    allowInTerminal: true,
    allowInBrowser: true,
    allowInInput: true,
    run: (ctx, args) => (typeof h.toggleBrowser === 'function' ? h.toggleBrowser(ctx, args) : { ok: true }),
  });

  return cmd;
}

/**
 * Enforces the single global keyboard arbitration authority invariant (`listener_count === 1`).
 * Deduplicates attachment per host window/document via WeakMap so duplicate global
 * `keydown` listeners cannot accumulate across mounts or surfaces (#119).
 */
export function attachGlobalKeyboardAuthority({
  target,
  commandSystem,
  getActiveElement = null,
  onUnhandledKeyDown = null,
  onHandledKeyDown = null,
} = {}) {
  if (!target || typeof target.addEventListener !== 'function') {
    throw new Error('attachGlobalKeyboardAuthority requires an EventTarget');
  }
  if (!commandSystem || typeof commandSystem.handleKeyDown !== 'function') {
    throw new Error('attachGlobalKeyboardAuthority requires a commandSystem');
  }

  // Deduplicate: replace any prior registration on the exact same target so global keydown count stays === 1
  const existing = GLOBAL_AUTHORITY_REGISTRY.get(target);
  if (existing && typeof existing.dispose === 'function') {
    existing.dispose();
  }

  let disposed = false;
  let activeKeydownListenerCount = 0;

  const resolveActiveEl = (ev) => {
    if (typeof getActiveElement === 'function') {
      try { return getActiveElement(ev); } catch {}
    }
    return target.document?.activeElement || target.activeElement || ev?.target || null;
  };

  const onKeyDown = (ev) => {
    if (disposed) return;
    const activeEl = resolveActiveEl(ev);
    const res = commandSystem.handleKeyDown(ev, { activeElement: activeEl });
    if (res?.handled) {
      if (typeof onHandledKeyDown === 'function') onHandledKeyDown(ev, res);
    } else if (typeof onUnhandledKeyDown === 'function') {
      onUnhandledKeyDown(ev, res);
    }
  };

  const onCompositionStart = () => {
    if (!disposed) commandSystem.setImeComposing(true);
  };
  const onCompositionEnd = () => {
    if (!disposed) commandSystem.setImeComposing(false);
  };
  const onFocusIn = (ev) => {
    if (!disposed) commandSystem.syncNativeFocus(ev?.target || resolveActiveEl(ev));
  };

  target.addEventListener('keydown', onKeyDown);
  activeKeydownListenerCount = 1;
  target.addEventListener('compositionstart', onCompositionStart);
  target.addEventListener('compositionend', onCompositionEnd);
  target.addEventListener('focusin', onFocusIn);
  commandSystem._setAttachedGlobalListenerCount?.(activeKeydownListenerCount);

  const handle = Object.freeze({
    getListenerCount: () => activeKeydownListenerCount,
    isDisposed: () => disposed,
    dispose() {
      if (disposed) return;
      disposed = true;
      target.removeEventListener?.('keydown', onKeyDown);
      target.removeEventListener?.('compositionstart', onCompositionStart);
      target.removeEventListener?.('compositionend', onCompositionEnd);
      target.removeEventListener?.('focusin', onFocusIn);
      activeKeydownListenerCount = 0;
      commandSystem._setAttachedGlobalListenerCount?.(0);
      if (GLOBAL_AUTHORITY_REGISTRY.get(target) === handle) {
        GLOBAL_AUTHORITY_REGISTRY.delete(target);
      }
    },
  });

  GLOBAL_AUTHORITY_REGISTRY.set(target, handle);
  return handle;
}

function clearChildren(node) {
  if (!node) return;
  while (node.firstChild) node.removeChild(node.firstChild);
}

/**
 * Accessible, keyboard-only, touch-safe, XSS-safe Command Palette renderer (#119).
 * Uses strictly createElement + textContent with ARIA dialog/combobox/listbox/option,
 * aria-activedescendant, aria-live announcements, and clear disabled-reason badges.
 */
export function renderCommandPaletteOverlay(containerEl, commandSystem, {
  doc = containerEl?.ownerDocument || (typeof document !== 'undefined' ? document : null),
  onClose = null,
  onExecute = null,
} = {}) {
  if (!containerEl || !doc || !commandSystem) return null;
  clearChildren(containerEl);

  const state = commandSystem.getState();
  if (state.mode !== COMMAND_MODES.PALETTE) return null;

  const dialog = doc.createElement('div');
  dialog.className = 'dm-ws-palette-dialog';
  dialog.setAttribute('role', 'dialog');
  dialog.setAttribute('aria-modal', 'true');
  dialog.setAttribute('aria-label', 'Command Palette');
  dialog.setAttribute('data-command-palette-overlay', 'true');

  const input = doc.createElement('input');
  input.type = 'search';
  input.id = 'dm-modal-palette-input';
  input.className = 'dm-ws-palette-input';
  input.value = state.paletteQuery || '';
  input.placeholder = 'Search commands (fuzzy)...';
  input.setAttribute('role', 'combobox');
  input.setAttribute('aria-expanded', 'true');
  input.setAttribute('aria-autocomplete', 'list');
  input.setAttribute('aria-controls', 'dm-modal-palette-listbox');
  input.setAttribute('aria-label', 'Search workspace commands');
  dialog.appendChild(input);

  const live = doc.createElement('div');
  live.className = 'dm-sr-only';
  live.setAttribute('role', 'status');
  live.setAttribute('aria-live', 'polite');
  live.setAttribute('data-palette-live', 'true');
  dialog.appendChild(live);

  const listbox = doc.createElement('div');
  listbox.id = 'dm-modal-palette-listbox';
  listbox.className = 'dm-ws-palette-list';
  listbox.setAttribute('role', 'listbox');
  listbox.setAttribute('aria-label', 'Matching commands');
  dialog.appendChild(listbox);

  const renderOptions = () => {
    clearChildren(listbox);
    const curState = commandSystem.getState();
    const items = commandSystem.listCommands(curState.paletteQuery);
    const activeIdx = items.length > 0 ? Math.min(curState.paletteSelectedIndex, items.length - 1) : -1;
    let activeId = '';

    for (let i = 0; i < items.length && i < 24; i += 1) {
      const item = items[i];
      const optId = `dm-palette-opt-${i}`;
      const isSelected = i === activeIdx;
      if (isSelected) activeId = optId;

      const btn = doc.createElement('button');
      btn.type = 'button';
      btn.id = optId;
      btn.className = `dm-ws-palette-item${item.enabled ? '' : ' is-disabled'}${isSelected ? ' is-selected' : ''}`;
      btn.setAttribute('role', 'option');
      btn.setAttribute('aria-selected', isSelected ? 'true' : 'false');
      btn.setAttribute('aria-disabled', item.enabled ? 'false' : 'true');
      btn.setAttribute('data-command-id', item.id);
      if (!item.enabled && item.reason) {
        btn.setAttribute('data-disabled-reason', item.reason);
      }

      const titleSpan = doc.createElement('span');
      titleSpan.className = 'dm-ws-palette-title';
      titleSpan.textContent = item.title;
      btn.appendChild(titleSpan);

      const catSpan = doc.createElement('span');
      catSpan.className = 'dm-ws-palette-cat';
      catSpan.textContent = item.category;
      btn.appendChild(catSpan);

      if (!item.enabled && item.reason) {
        const reasonSpan = doc.createElement('span');
        reasonSpan.className = 'dm-ws-palette-reason';
        reasonSpan.textContent = item.reason;
        btn.appendChild(reasonSpan);
      }

      if (item.chord) {
        const kbd = doc.createElement('kbd');
        kbd.className = 'kbd-hint';
        kbd.textContent = item.chord;
        btn.appendChild(kbd);
      }

      btn.addEventListener('click', () => {
        if (!item.enabled) {
          live.textContent = `${item.title} disabled: ${item.reason || 'Unavailable'}`;
          return;
        }
        commandSystem.exitToNormal({ restoreFocus: false });
        const res = commandSystem.executeCommand(item.id);
        if (typeof onExecute === 'function') onExecute(item, res);
      });
      listbox.appendChild(btn);
    }

    if (activeId) {
      input.setAttribute('aria-activedescendant', activeId);
    } else {
      input.removeAttribute('aria-activedescendant');
    }
    live.textContent = items.length === 0
      ? 'No matching commands'
      : `${items.length} commands available${activeIdx >= 0 ? `; selected ${items[activeIdx].title}` : ''}`;
  };

  input.addEventListener('input', () => {
    commandSystem.setPaletteQuery(input.value);
    renderOptions();
  });

  const closeBtn = doc.createElement('button');
  closeBtn.type = 'button';
  closeBtn.className = 'dm-ws-palette-close';
  closeBtn.setAttribute('aria-label', 'Close Command Palette');
  closeBtn.textContent = 'Esc';
  closeBtn.addEventListener('click', () => {
    commandSystem.exitToNormal({ restoreFocus: true });
    if (typeof onClose === 'function') onClose();
  });
  dialog.appendChild(closeBtn);

  renderOptions();
  containerEl.appendChild(dialog);
  if (typeof input.focus === 'function') input.focus({ preventScroll: true });
  return dialog;
}

/**
 * Compact discoverable Context Key Guide (`?`) renderer (#119).
 * Displays ONLY active-context bindings, respecting user remaps and focus state.
 */
export function renderContextKeyGuideOverlay(containerEl, commandSystem, {
  doc = containerEl?.ownerDocument || (typeof document !== 'undefined' ? document : null),
  onClose = null,
} = {}) {
  if (!containerEl || !doc || !commandSystem) return null;
  clearChildren(containerEl);

  const state = commandSystem.getState();
  const entries = commandSystem.getContextKeyGuide();
  const dialog = doc.createElement('section');
  dialog.className = 'dm-ws-guide-dialog';
  dialog.setAttribute('role', 'dialog');
  dialog.setAttribute('aria-label', 'Context Keyboard Guide');
  dialog.setAttribute('data-context-key-guide', 'true');
  dialog.setAttribute('data-guide-mode', state.mode);

  const header = doc.createElement('div');
  header.className = 'dm-ws-guide-header';
  const title = doc.createElement('strong');
  title.textContent = `Key Guide (${state.mode.toUpperCase()})`;
  header.appendChild(title);

  const closeBtn = doc.createElement('button');
  closeBtn.type = 'button';
  closeBtn.setAttribute('aria-label', 'Close Key Guide');
  closeBtn.textContent = 'Close (Esc)';
  closeBtn.addEventListener('click', () => {
    commandSystem.exitToNormal({ restoreFocus: true });
    if (typeof onClose === 'function') onClose();
  });
  header.appendChild(closeBtn);
  dialog.appendChild(header);

  const list = doc.createElement('ul');
  list.className = 'dm-ws-guide-list';
  for (const item of entries) {
    const li = doc.createElement('li');
    li.setAttribute('data-guide-command', item.id || item.chord);
    const kbd = doc.createElement('kbd');
    kbd.textContent = item.chord;
    const lbl = doc.createElement('span');
    lbl.textContent = item.label;
    li.appendChild(kbd);
    li.appendChild(lbl);
    list.appendChild(li);
  }
  dialog.appendChild(list);
  containerEl.appendChild(dialog);
  return dialog;
}

/**
 * Accessible, touch-safe Target Hints (`f`) overlay renderer (#49 / #119).
 */
export function renderTargetHintsOverlay(containerEl, commandSystem, {
  doc = containerEl?.ownerDocument || (typeof document !== 'undefined' ? document : null),
  maxVisible = 24,
} = {}) {
  if (!containerEl || !doc || !commandSystem) return null;
  clearChildren(containerEl);

  const state = commandSystem.getState();
  if (state.mode !== COMMAND_MODES.HINTS) return null;

  const matches = commandSystem.getMatchingHints();
  const dialog = doc.createElement('section');
  dialog.className = 'dm-ws-hints-dialog';
  dialog.setAttribute('role', 'dialog');
  dialog.setAttribute('aria-label', 'Target Hints');
  dialog.setAttribute('data-target-hints-overlay', 'true');

  const live = doc.createElement('div');
  live.setAttribute('role', 'status');
  live.setAttribute('aria-live', 'polite');
  live.setAttribute('data-hints-live', 'true');
  live.textContent = `${matches.length} authorized targets · filter: ${state.hintFilter || 'none'} · Esc cancel`;
  dialog.appendChild(live);

  const list = doc.createElement('div');
  list.setAttribute('role', 'listbox');
  list.setAttribute('aria-label', 'Authorized visible targets');
  const limit = Math.max(1, Number(maxVisible) || 24);
  for (let i = 0; i < matches.length && i < limit; i += 1) {
    const item = matches[i];
    const btn = doc.createElement('button');
    btn.type = 'button';
    btn.setAttribute('role', 'option');
    btn.setAttribute('aria-selected', i === state.selectedHintIndex ? 'true' : 'false');
    btn.setAttribute('data-hint-code', item.hint);
    btn.setAttribute('data-target-id', item.id);
    if (item.clusterSize > 1) {
      btn.setAttribute('data-overlap-cluster-size', String(item.clusterSize));
    }
    const kbd = doc.createElement('kbd');
    kbd.textContent = item.hint;
    const lbl = doc.createElement('span');
    lbl.textContent = item.displayLabel;
    btn.appendChild(kbd);
    btn.appendChild(lbl);
    btn.addEventListener('click', () => {
      commandSystem.exitToNormal({ restoreFocus: false });
      item.activate?.(item);
    });
    list.appendChild(btn);
  }
  dialog.appendChild(list);
  containerEl.appendChild(dialog);
  return dialog;
}

/**
 * Unambiguous Focus Writer / Recipient status indicator (#119).
 * Shows exact active recipient session and explicit fail-closed handoff control
 * whenever focus target and active session diverge.
 */
export function renderFocusRecipientStatusPill(containerEl, commandSystem, {
  doc = containerEl?.ownerDocument || (typeof document !== 'undefined' ? document : null),
} = {}) {
  if (!containerEl || !doc || !commandSystem) return null;
  clearChildren(containerEl);

  const focus = commandSystem.getFocusState();
  const pill = doc.createElement('div');
  pill.className = `dm-ws-focus-pill${focus.divergence.diverged ? ' is-diverged' : ''}`;
  pill.setAttribute('role', 'status');
  pill.setAttribute('aria-live', 'polite');
  pill.setAttribute('data-focus-recipient-pill', 'true');
  pill.setAttribute('data-active-recipient-session', focus.activeRecipientSessionId || '');
  pill.setAttribute('data-active-surface', focus.activeSurface || '');
  pill.setAttribute('data-modality', focus.modality || '');
  pill.setAttribute('data-focus-diverged', focus.divergence.diverged ? 'true' : 'false');

  const text = doc.createElement('span');
  if (focus.divergence.diverged) {
    text.textContent = focus.divergence.indicatorText || 'Focus held: confirm handoff';
  } else if (focus.voicePushToTalk.active) {
    text.textContent = `Voice PTT -> ${focus.voicePushToTalk.targetSessionId || 'workspace'}`;
  } else if (focus.activeRecipientSessionId) {
    text.textContent = `Writer: ${focus.activeRecipientSessionId} (${focus.activeRecipientKind})`;
  } else {
    text.textContent = `Navigation (${focus.activeSurface})`;
  }
  pill.appendChild(text);

  if (focus.pendingHandoff && !focus.pendingHandoff.confirmed && focus.pendingHandoff.toSessionId) {
    const confirmBtn = doc.createElement('button');
    confirmBtn.type = 'button';
    confirmBtn.setAttribute('data-confirm-handoff', focus.pendingHandoff.toSessionId);
    confirmBtn.textContent = `Confirm handoff to ${focus.pendingHandoff.toSessionId}`;
    confirmBtn.addEventListener('click', () => {
      commandSystem.confirmFocusHandoff(focus.pendingHandoff.toSessionId);
    });
    pill.appendChild(confirmBtn);
  }

  containerEl.appendChild(pill);
  return pill;
}
