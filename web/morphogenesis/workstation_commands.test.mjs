import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  COMMAND_SYSTEM_SCHEMA,
  COMMAND_MODES,
  OS_RESERVED_CHORDS,
  FLIGHT_RESERVED_KEYS,
  generateTargetHintLabels,
  verifyPrefixFreeHints,
  buildDisambiguatedTargetHints,
  normalizeKeyChord,
  eventToKeyChord,
  classifyKeyboardEvent,
  isEditableElement,
  isAccessibilityInteractiveElement,
  extractElementFocusTarget,
  createModalCommandSystem,
  registerDefaultWorkstationCommands,
  attachGlobalKeyboardAuthority,
  renderCommandPaletteOverlay,
  renderContextKeyGuideOverlay,
  renderTargetHintsOverlay,
  renderFocusRecipientStatusPill,
} from './workstation_commands.js';
import { createTerminalSurfaceController } from './terminal_surface.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');

function createMiniDOM() {
  class MiniEl {
    constructor(tag, doc) {
      this.tagName = String(tag || 'DIV').toUpperCase();
      this.ownerDocument = doc;
      this.id = '';
      this.className = '';
      this.type = '';
      this.value = '';
      this.placeholder = '';
      this.href = '';
      this.open = false;
      this.children = [];
      this.parentNode = null;
      this.attributes = new Map();
      this._listeners = new Map();
      this._text = '';
    }
    get firstChild() { return this.children[0] || null; }
    get textContent() {
      if (this.children.length === 0) return this._text;
      return this._text + this.children.map((c) => c.textContent).join('');
    }
    set textContent(v) {
      this.children = [];
      this._text = String(v ?? '');
    }
    appendChild(child) {
      child.parentNode = this;
      this.children.push(child);
      return child;
    }
    removeChild(child) {
      const idx = this.children.indexOf(child);
      if (idx >= 0) {
        this.children.splice(idx, 1);
        child.parentNode = null;
      }
      return child;
    }
    setAttribute(k, v) {
      this.attributes.set(k, String(v));
      if (k === 'id') this.id = String(v);
    }
    getAttribute(k) { return this.attributes.has(k) ? this.attributes.get(k) : null; }
    hasAttribute(k) { return this.attributes.has(k); }
    removeAttribute(k) { this.attributes.delete(k); }
    addEventListener(type, fn) {
      if (!this._listeners.has(type)) this._listeners.set(type, new Set());
      this._listeners.get(type).add(fn);
    }
    removeEventListener(type, fn) { this._listeners.get(type)?.delete(fn); }
    dispatchEvent(ev) {
      const set = this._listeners.get(ev.type);
      if (!set) return true;
      for (const fn of [...set]) fn(ev);
      return true;
    }
    click() {
      this.dispatchEvent({ type: 'click', target: this, preventDefault() {}, stopPropagation() {} });
    }
    focus() {
      this.ownerDocument.activeElement = this;
    }
    querySelectorAll(predFnOrAttr) {
      const out = [];
      const walk = (n) => {
        for (const c of n.children) {
          if (typeof predFnOrAttr === 'function') {
            if (predFnOrAttr(c)) out.push(c);
          } else if (typeof predFnOrAttr === 'string') {
            if (predFnOrAttr.startsWith('[') && predFnOrAttr.endsWith(']')) {
              const inner = predFnOrAttr.slice(1, -1);
              const eqIdx = inner.indexOf('=');
              if (eqIdx >= 0) {
                const k = inner.slice(0, eqIdx);
                const val = inner.slice(eqIdx + 1).replace(/^"|"$/g, '');
                if (c.getAttribute(k) === val) out.push(c);
              } else if (c.hasAttribute(inner)) {
                out.push(c);
              }
            } else if (predFnOrAttr.startsWith('.')) {
              if (c.className.split(/\s+/).includes(predFnOrAttr.slice(1))) out.push(c);
            } else if (c.tagName.toLowerCase() === predFnOrAttr.toLowerCase()) {
              out.push(c);
            }
          }
          walk(c);
        }
      };
      walk(this);
      return out;
    }
    querySelector(sel) {
      return this.querySelectorAll(sel)[0] || null;
    }
  }

  const doc = {
    activeElement: null,
    createElement(tag) { return new MiniEl(tag, doc); },
  };
  return { doc, root: doc.createElement('div') };
}

test('#119 modal command system: named commands, enabled/disabled reasons, remapping, collisions, Vim chords, URL validation, and strict focus arbitration', () => {
  let terminalToggles = 0;
  let tabCycles = 0;
  let tabPrevCycles = 0;
  let topJumps = 0;
  let bottomJumps = 0;
  let moves = [];
  let openedUrls = [];
  let restoredFocus = null;
  let canSplit = false;

  const cmd = createModalCommandSystem({
    getContext: () => ({
      canSplit,
      hasModel: canSplit,
      activeSurface: 'source',
      reducedMotion: true,
      darkmatterLoopbackPort: 3000,
    }),
    onFocusRestore: (t) => { restoredFocus = t; },
  });

  registerDefaultWorkstationCommands(cmd, {
    toggleTerminal: () => { terminalToggles += 1; },
    navDown: () => { moves.push('down'); },
    navUp: () => { moves.push('up'); },
    navLeft: () => { moves.push('left'); },
    navRight: () => { moves.push('right'); },
    navTop: () => { topJumps += 1; },
    navBottom: () => { bottomJumps += 1; },
    nextTab: () => { tabCycles += 1; },
    prevTab: () => { tabPrevCycles += 1; },
    openUrl: (url) => { openedUrls.push(url); return { ok: true, url }; },
  });

  // Disabled command reports explicit reason in both listCommands and executeCommand
  const blocked = cmd.executeCommand('workspace.split_horizontal');
  assert.equal(blocked.executed, false);
  assert.equal(blocked.reason, 'Load a repository first');
  const listed = cmd.listCommands('split');
  assert.equal(listed[0].id, 'workspace.split_horizontal');
  assert.equal(listed[0].enabled, false);
  assert.equal(listed[0].reason, 'Load a repository first');
  assert.equal(listed[0].disabledReason, 'Load a repository first');

  // Remap validation: direct collision, prefix collision, OS-reserved, 3D flight key, non-remappable, and valid remap
  assert.equal(cmd.setBinding('workspace.split_horizontal', '`').reason, 'chord_collision');
  assert.equal(cmd.setBinding('workspace.split_horizontal', '`').collidedWith, 'terminal.toggle');
  assert.equal(cmd.setBinding('workspace.split_horizontal', 'g').reason, 'chord_prefix_collision');
  assert.equal(cmd.setBinding('workspace.split_horizontal', 'jx').reason, 'chord_prefix_collision');
  assert.equal(cmd.setBinding('workspace.split_horizontal', 'Mod+c').reason, 'os_reserved_chord');
  assert.equal(cmd.setBinding('workspace.split_horizontal', 'Mod+v').reason, 'os_reserved_chord');
  assert.equal(cmd.setBinding('workspace.split_horizontal', 'w').reason, 'flight_key_collision');
  assert.equal(cmd.setBinding('host.escape_focus', 'Alt+x').reason, 'not_remappable');
  assert.equal(cmd.setBinding('workspace.split_horizontal', 'x').ok, true);
  assert.deepEqual(cmd.exportBindings(), { 'workspace.split_horizontal': 'x' });

  // Import bindings fails closed on collision while applying valid bindings
  const imported = cmd.importBindings({
    'workspace.focus_mode': 'm',
    'nav.down': 'k', // collides with nav.up
  });
  assert.equal(imported.ok, false);
  assert.equal(imported.applied.length, 1);
  assert.equal(imported.rejected[0].reason, 'chord_collision');
  cmd.resetBindings();

  // Backtick works ONLY in NORMAL navigation context
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Backquote' }).handled, true);
  assert.equal(terminalToggles, 1);

  // Backtick NEVER fires inside text inputs, editors, xterm, modal dialogs, IME composition, TERMINAL, or BROWSER
  for (const el of [
    { tagName: 'INPUT' },
    { tagName: 'TEXTAREA' },
    { tagName: 'SELECT' },
    { tagName: 'DIV', isContentEditable: true },
    { tagName: 'DIV', getAttribute: (k) => (k === 'contenteditable' ? 'plaintext-only' : null) },
    { tagName: 'DIV', getAttribute: (k) => (k === 'role' ? 'textbox' : null) },
    { tagName: 'TEXTAREA', className: 'xterm-helper-textarea' },
    { tagName: 'DIV', className: 'cm-editor' },
    { tagName: 'DIV', className: 'monaco-editor' },
    { tagName: 'DIV', getAttribute: (k) => (k === 'data-editor-surface' ? 'true' : null) },
    { tagName: 'DIALOG', open: true },
    { tagName: 'DIV', getAttribute: (k) => (k === 'role' ? 'dialog' : null) },
  ]) {
    assert.equal(
      cmd.handleKeyDown({ key: '`', code: 'Backquote' }, { activeElement: el }).handled,
      false,
      `backtick must never be stolen inside ${JSON.stringify(el)}`,
    );
  }
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Backquote', isComposing: true }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Backquote', keyCode: 229 }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'Dead', code: 'Backquote' }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'Process', code: 'Backquote' }).handled, false);
  assert.equal(terminalToggles, 1);

  // TERMINAL mode: literal backtick, j/k/h/l, Esc, and UNIX Ctrl+K / Ctrl+C / Ctrl+R pass through untouched
  cmd.setMode(COMMAND_MODES.TERMINAL, { focusTarget: { id: 'stage-canvas' } });
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Backquote' }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'j' }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'Escape' }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'k', ctrlKey: true }).handled, false, 'Ctrl+K must reach terminal readline');
  assert.equal(cmd.handleKeyDown({ key: 'c', ctrlKey: true }).handled, false, 'Ctrl+C must reach terminal SIGINT');
  assert.equal(terminalToggles, 1);
  // Cmd+K (metaKey) opens palette from terminal safely
  assert.equal(cmd.handleKeyDown({ key: 'k', metaKey: true }).commandId, 'palette.open');
  assert.equal(cmd.getState().mode, COMMAND_MODES.PALETTE);
  assert.equal(cmd.handleKeyDown({ key: 'Escape' }).handled, true);
  assert.equal(cmd.getState().mode, COMMAND_MODES.NORMAL);

  // Safe host modifier escape exits TERMINAL back to NORMAL and restores exact prior focus
  cmd.setMode(COMMAND_MODES.TERMINAL, { focusTarget: { id: 'stage-canvas' } });
  const escRes = cmd.handleKeyDown({ key: 'Escape', ctrlKey: true, shiftKey: true });
  assert.equal(escRes.handled, true);
  assert.equal(cmd.getState().mode, COMMAND_MODES.NORMAL);
  assert.deepEqual(restoredFocus, { id: 'stage-canvas' });

  // BROWSER mode: strict isolation (no literal key theft; safe host escape returns focus)
  cmd.setMode(COMMAND_MODES.BROWSER, { focusTarget: { id: 'repo-pill' } });
  assert.equal(cmd.handleKeyDown({ key: '`' }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'j' }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'f' }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'Escape', ctrlKey: true, shiftKey: true }).action, 'host_escape_to_normal');
  assert.deepEqual(restoredFocus, { id: 'repo-pill' });

  // Vim contextual navigation (j/k/h/l, gg, G, gt, gT) + pending chord Escape cancellation
  assert.equal(cmd.handleKeyDown({ key: 'j' }).commandId, 'nav.down');
  assert.equal(cmd.handleKeyDown({ key: 'k' }).commandId, 'nav.up');
  assert.equal(cmd.handleKeyDown({ key: 'h' }).commandId, 'nav.left');
  assert.equal(cmd.handleKeyDown({ key: 'l' }).commandId, 'nav.right');
  assert.deepEqual(moves, ['down', 'up', 'left', 'right']);

  assert.equal(cmd.handleKeyDown({ key: 'g' }).action, 'chord_pending');
  assert.equal(cmd.handleKeyDown({ key: 'Escape' }).action, 'chord_cancelled');
  assert.equal(cmd.handleKeyDown({ key: 'g' }).action, 'chord_pending');
  assert.equal(cmd.handleKeyDown({ key: 'g' }).commandId, 'nav.top');
  assert.equal(topJumps, 1);
  assert.equal(cmd.handleKeyDown({ key: 'G', shiftKey: true }).commandId, 'nav.bottom');
  assert.equal(bottomJumps, 1);
  assert.equal(cmd.handleKeyDown({ key: 'g' }).action, 'chord_pending');
  assert.equal(cmd.handleKeyDown({ key: 't' }).commandId, 'tab.next');
  assert.equal(tabCycles, 1);
  assert.equal(cmd.handleKeyDown({ key: 'g' }).action, 'chord_pending');
  assert.equal(cmd.handleKeyDown({ key: 'T', shiftKey: true }).commandId, 'tab.prev');
  assert.equal(tabPrevCycles, 1);

  // URL / resource open command validates security boundary fail-closed
  assert.equal(cmd.executeCommand('resource.open', { url: 'https://docs.example.com/guide' }).result.ok, true);
  assert.deepEqual(openedUrls, ['https://docs.example.com/guide']);
  assert.equal(cmd.executeCommand('resource.open', { url: 'javascript:alert(1)' }).result.blocked, true);
  assert.equal(cmd.executeCommand('resource.open', { url: 'file:///etc/passwd' }).result.blocked, true);
  assert.equal(cmd.executeCommand('resource.open', { url: 'http://127.0.0.1:3000/api/v1/health' }).result.blocked, true);
  assert.equal(cmd.executeCommand('resource.open', { url: 'http://169.254.169.254/latest/meta-data/' }).result.blocked, true);

  // Compact context key guide (?) toggles and shows ONLY active context bindings
  assert.equal(cmd.handleKeyDown({ key: '?', shiftKey: true }).commandId, 'guide.toggle');
  assert.equal(cmd.getState().mode, COMMAND_MODES.GUIDE);
  assert.equal(cmd.handleKeyDown({ key: 'Escape' }).action, 'guide_closed');
  assert.equal(cmd.getState().mode, COMMAND_MODES.NORMAL);
  const normalGuide = cmd.getContextKeyGuide();
  assert.ok(normalGuide.some((g) => g.id === 'terminal.toggle'));
  cmd.setMode(COMMAND_MODES.TERMINAL);
  const termGuide = cmd.getContextKeyGuide();
  assert.equal(termGuide.some((g) => g.id === 'terminal.toggle'), false, 'terminal guide must NOT advertise app-only backtick toggle');
  assert.ok(termGuide.some((g) => g.chord === 'Ctrl+Shift+Esc'));
  cmd.exitToNormal({ restoreFocus: false });

  // Reduced motion reflected in state (#50)
  assert.equal(cmd.getState().reducedMotionPreferred, true);
});

test('#49 / #119 target hints: 200 overlapping dense targets are prefix-free, deterministic, disambiguated, authorized-only, and keyboard-navigable', () => {
  const labels = generateTargetHintLabels(200);
  assert.equal(labels.length, 200);
  const pf = verifyPrefixFreeHints(labels);
  assert.equal(pf.ok, true, `expected prefix-free hints, got ${pf.reason}`);
  assert.equal(pf.maxLength, 2);

  let activatedTarget = null;
  const denseTargets = [];
  for (let i = 0; i < 200; i += 1) {
    denseTargets.push({
      id: `node-${String(i).padStart(3, '0')}`,
      name: i % 4 === 0 ? 'server.go' : `module-${i % 25}`,
      repo: `org/repo-${i % 5}`,
      module: `internal/pkg-${i % 7}`,
      x: 400 + (i % 3),
      y: 300 + (i % 3),
      authorized: true,
      visible: true,
      activate: (t) => { activatedTarget = t; },
    });
  }
  // Inject hidden, unauthorized, revoked, aria-hidden, and out-of-scope targets to verify fail-closed exclusion
  denseTargets.push(
    { id: 'secret-unauth', name: 'private-secret', repo: 'private/restricted', authorized: false, visible: true, x: 400, y: 300 },
    { id: 'secret-null', name: 'null-auth', repo: 'private/restricted', authorized: null, visible: true, x: 400, y: 300 },
    { id: 'secret-revoked', name: 'revoked-target', repo: 'private/restricted', authorized: true, revoked: true, visible: true, x: 400, y: 300 },
    { id: 'hidden-node', name: 'hidden-target', repo: 'org/repo-0', authorized: true, visible: false, x: 400, y: 300 },
    { id: 'dom-hidden', name: 'dom-hidden', repo: 'org/repo-0', authorized: true, hidden: true, x: 400, y: 300 },
    { id: 'aria-hidden', name: 'sr-hidden', repo: 'org/repo-0', authorized: true, ariaHidden: true, x: 400, y: 300 },
    { id: 'out-of-scope', name: 'other-repo', repo: 'other/repo', authorized: true, inActiveScope: false, x: 400, y: 300 },
  );

  const hintsA = buildDisambiguatedTargetHints(denseTargets);
  const hintsB = buildDisambiguatedTargetHints([...denseTargets].reverse());
  assert.equal(hintsA.length, 200, 'only authorized visible in-scope targets may receive hints');
  assert.deepEqual(hintsA.map((h) => [h.hint, h.id]), hintsB.map((h) => [h.hint, h.id]), 'hint assignment must be strictly deterministic');
  assert.equal(verifyPrefixFreeHints(hintsA.map((h) => h.hint)).ok, true);
  assert.equal(new Set(hintsA.map((h) => h.displayLabel)).size, 200, 'every duplicate target must have a unique disambiguated label');
  assert.equal(hintsA.some((h) => h.id.startsWith('secret') || h.id.includes('hidden') || h.id === 'out-of-scope'), false);

  const dup = hintsA.find((h) => h.name === 'server.go');
  assert.equal(dup.duplicate, true);
  assert.match(dup.displayLabel, /server\.go \(org\/repo-\d+ \/ internal\/pkg-\d+\)/);
  assert.equal(dup.clusterSize, 200, 'all 200 overlapping targets should share an overlap cluster');

  const cmd = createModalCommandSystem({ getContext: () => ({ visibleTargets: denseTargets }) });
  cmd.setMode(COMMAND_MODES.HINTS, { focusTarget: { id: 'mesh-canvas' }, targets: denseTargets });
  assert.equal(cmd.getMatchingHints().length, 200);
  assert.equal(cmd.getOverlapCluster(hintsA[0].id).length, 200);

  // Keyboard-only Escape cancellation
  assert.equal(cmd.handleKeyDown({ key: 'Escape' }).action, 'hints_cancelled');
  assert.equal(cmd.getState().mode, COMMAND_MODES.NORMAL);

  // Keyboard-only arrow cycle + Enter activation in dense cluster
  cmd.setMode(COMMAND_MODES.HINTS, { targets: denseTargets });
  cmd.handleKeyDown({ key: 'ArrowDown' });
  cmd.handleKeyDown({ key: 'ArrowDown' });
  const enterRes = cmd.handleKeyDown({ key: 'Enter' });
  assert.equal(enterRes.action, 'hint_activated');
  assert.equal(activatedTarget.id, hintsA[2].id);

  // Direct prefix-free code typing with Backspace correction
  activatedTarget = null;
  cmd.setMode(COMMAND_MODES.HINTS, { targets: denseTargets });
  const targetHint = cmd.getMatchingHints()[137].hint;
  cmd.handleKeyDown({ key: targetHint[0] });
  cmd.handleKeyDown({ key: 'Backspace' });
  assert.equal(cmd.getMatchingHints().length, 200);
  for (const ch of targetHint) {
    cmd.handleKeyDown({ key: ch });
  }
  assert.ok(activatedTarget);
  assert.equal(activatedTarget.hint, targetHint);
  assert.equal(cmd.getState().mode, COMMAND_MODES.NORMAL);
});

test('#119 multi-layout (QWERTY, AZERTY, Dvorak), 3D WASD/QE flight preservation, OS shortcuts, IME, and AT controls', () => {
  const triggered = [];
  const cmd = createModalCommandSystem({
    getContext: () => ({ activeSurface: 'mesh', flightActive: true, flightLayoutMode: 'physical' }),
  });
  registerDefaultWorkstationCommands(cmd, {
    navDown: () => triggered.push('down'),
    navUp: () => triggered.push('up'),
    openSearch: () => { triggered.push('search'); cmd.setMode(COMMAND_MODES.SEARCH); },
    openPalette: () => { triggered.push('palette'); cmd.setMode(COMMAND_MODES.PALETTE); },
    toggleTerminal: () => triggered.push('terminal'),
  });

  // QWERTY 3D WASD/QE flight keys are preserved (never stolen)
  for (const [key, code] of [['w', 'KeyW'], ['a', 'KeyA'], ['s', 'KeyS'], ['d', 'KeyD'], ['q', 'KeyQ'], ['e', 'KeyE']]) {
    const res = cmd.handleKeyDown({ key, code });
    assert.equal(res.handled, false);
    assert.equal(res.reason, 'flight_control_passthrough');
  }

  // AZERTY: physical KeyW emits 'z' (still preserved as physical 3D flight key!), unshifted ':', shifted '/', dead key 'Dead', AltGr '@'
  assert.equal(cmd.handleKeyDown({ key: 'z', code: 'KeyW' }).reason, 'flight_control_passthrough');
  assert.equal(cmd.handleKeyDown({ key: 'Dead', code: 'BracketLeft' }).reason, 'ime_composing');
  assert.equal(cmd.handleKeyDown({ key: '@', code: 'Digit0', ctrlKey: true, altKey: true }).reason, 'altgraph_passthrough');
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Digit7', getModifierState: (m) => m === 'AltGraph' }).reason, 'altgraph_passthrough');
  assert.equal(cmd.handleKeyDown({ key: '/', code: 'Period', shiftKey: true }).commandId, 'search.open');
  cmd.exitToNormal({ restoreFocus: false });
  assert.equal(cmd.handleKeyDown({ key: ':', code: 'Period' }).commandId, 'palette.open');
  cmd.exitToNormal({ restoreFocus: false });
  // AZERTY physical Backquote key ('²') in NORMAL toggles terminal cleanly
  assert.equal(cmd.handleKeyDown({ key: '²', code: 'Backquote' }).commandId, 'terminal.toggle');

  // Dvorak: logical 'j' sits on physical KeyC, logical 'k' sits on physical KeyV
  assert.equal(cmd.handleKeyDown({ key: 'j', code: 'KeyC' }).commandId, 'nav.down');
  assert.equal(cmd.handleKeyDown({ key: 'k', code: 'KeyV' }).commandId, 'nav.up');
  // Dvorak physical KeyW (',' key) preserved for 3D flight
  assert.equal(cmd.handleKeyDown({ key: ',', code: 'KeyW' }).reason, 'flight_control_passthrough');

  // Native OS / browser shortcuts always pass through untouched
  for (const key of ['c', 'v', 'x', 'a', 'r', 't', 'w', 'l']) {
    const res = cmd.handleKeyDown({ key, metaKey: true });
    assert.equal(res.handled, false, `Cmd+${key} must not be stolen`);
    assert.equal(res.reason, 'native_os_shortcut');
  }

  // Accessibility interactive controls preserve Enter / Space / Arrow / Tab
  const btn = { tagName: 'BUTTON', getAttribute: () => null };
  assert.equal(isAccessibilityInteractiveElement(btn), true);
  assert.equal(cmd.handleKeyDown({ key: 'Enter' }, { activeElement: btn }).reason, 'accessibility_control_passthrough');
  assert.equal(cmd.handleKeyDown({ key: ' ' }, { activeElement: btn }).reason, 'accessibility_control_passthrough');

  // IME compositionstate from compositionstart/compositionend blocks shortcuts completely
  cmd.setImeComposing(true);
  assert.equal(cmd.handleKeyDown({ key: 'j' }).reason, 'ime_composing');
  assert.equal(cmd.handleKeyDown({ key: '`' }).reason, 'ime_composing');
  cmd.setImeComposing(false);
  assert.equal(cmd.handleKeyDown({ key: 'j' }).commandId, 'nav.down');
});

test('#119 single global listener invariant (listener_count === 1) across duplicate attachments and IME lifecycle', () => {
  const registered = new Map();
  const fakeWindow = {
    document: { activeElement: null },
    addEventListener(type, fn) {
      if (!registered.has(type)) registered.set(type, new Set());
      registered.get(type).add(fn);
    },
    removeEventListener(type, fn) {
      registered.get(type)?.delete(fn);
    },
    dispatch(type, ev) {
      for (const fn of [...(registered.get(type) || [])]) fn(ev);
    },
  };

  let hits = 0;
  const cmd = createModalCommandSystem();
  registerDefaultWorkstationCommands(cmd, { navDown: () => { hits += 1; } });

  const h1 = attachGlobalKeyboardAuthority({ target: fakeWindow, commandSystem: cmd });
  assert.equal(h1.getListenerCount(), 1);
  assert.equal(registered.get('keydown').size, 1);

  // Attaching a second authority on the same window deduplicates cleanly instead of leaking duplicates
  const h2 = attachGlobalKeyboardAuthority({ target: fakeWindow, commandSystem: cmd });
  assert.equal(h1.isDisposed(), true);
  assert.equal(h2.getListenerCount(), 1);
  assert.equal(registered.get('keydown').size, 1, 'global keydown listener_count MUST stay === 1');
  assert.equal(cmd.getState().listenerCount, 1);

  // Single keydown executes exactly once (never double-fired)
  fakeWindow.dispatch('keydown', { key: 'j', preventDefault() {} });
  assert.equal(hits, 1);

  // compositionstart/end events automatically guard IME
  fakeWindow.dispatch('compositionstart', {});
  fakeWindow.dispatch('keydown', { key: 'j', preventDefault() {} });
  assert.equal(hits, 1, 'IME compositionstart must suppress command dispatch');
  fakeWindow.dispatch('compositionend', {});
  fakeWindow.dispatch('keydown', { key: 'j', preventDefault() {} });
  assert.equal(hits, 2);

  h2.dispose();
  assert.equal(registered.get('keydown').size, 0);
  assert.equal(cmd.getState().listenerCount, 0);
});

test('#119 ARIA / screen-reader roles, keyboard-only no-mouse operation, and touch-safe overlays', () => {
  const { doc, root } = createMiniDOM();
  let executed = [];
  const cmd = createModalCommandSystem({
    getContext: () => ({
      hasModel: false,
      visibleTargets: [
        { id: 't1', name: 'auth.go', repo: 'org/a', module: 'pkg/auth', x: 10, y: 10, authorized: true, visible: true, activate: (t) => executed.push(t.id) },
        { id: 't2', name: 'auth.go', repo: 'org/b', module: 'pkg/auth', x: 12, y: 10, authorized: true, visible: true, activate: (t) => executed.push(t.id) },
      ],
    }),
  });
  registerDefaultWorkstationCommands(cmd, {
    navDown: () => executed.push('nav.down'),
  });

  // 1. Command Palette ARIA & disabled reason + keyboard-only navigation
  cmd.setMode(COMMAND_MODES.PALETTE);
  cmd.setPaletteQuery('split');
  const palDialog = renderCommandPaletteOverlay(root, cmd, { doc });
  assert.equal(palDialog.getAttribute('role'), 'dialog');
  assert.equal(palDialog.getAttribute('aria-modal'), 'true');
  const combo = palDialog.querySelector('[role="combobox"]');
  assert.ok(combo);
  assert.equal(combo.getAttribute('aria-activedescendant'), 'dm-palette-opt-0');
  const live = palDialog.querySelector('[aria-live="polite"]');
  assert.ok(live);
  const opt = palDialog.querySelector('[role="option"]');
  assert.equal(opt.getAttribute('aria-disabled'), 'true');
  assert.equal(opt.getAttribute('data-disabled-reason'), 'Load a repository first');

  // Pressing Enter on disabled option refuses execution and announces reason
  const disRes = cmd.handleKeyDown({ key: 'Enter' });
  assert.equal(disRes.action, 'palette_disabled');
  assert.equal(disRes.reason, 'Load a repository first');

  // Search for enabled command and execute purely via keyboard (no mouse)
  cmd.setPaletteQuery('move down');
  renderCommandPaletteOverlay(root, cmd, { doc });
  const runRes = cmd.handleKeyDown({ key: 'Enter' });
  assert.equal(runRes.action, 'palette_executed');
  assert.deepEqual(executed, ['nav.down']);

  // 2. Touch/tap activation on Target Hints overlay + ARIA live region
  cmd.setMode(COMMAND_MODES.HINTS);
  const hintsDialog = renderTargetHintsOverlay(root, cmd, { doc });
  assert.equal(hintsDialog.getAttribute('role'), 'dialog');
  assert.ok(hintsDialog.querySelector('[aria-live="polite"]'));
  const hintBtns = hintsDialog.querySelectorAll('[role="option"]');
  assert.equal(hintBtns.length, 2);
  hintBtns[1].click(); // touch tap without mouse hover
  assert.equal(executed.includes('t2'), true);

  // 3. Context Key Guide overlay
  cmd.setMode(COMMAND_MODES.GUIDE);
  const guideDialog = renderContextKeyGuideOverlay(root, cmd, { doc });
  assert.equal(guideDialog.getAttribute('role'), 'dialog');
  assert.equal(guideDialog.getAttribute('data-context-key-guide'), 'true');
  assert.ok(guideDialog.querySelectorAll('li').length > 0);
});

test('#119 focus safety across agent sessions: switching attention, views, models/sessions, popovers, voice PTT, and terminal WebSocket fail-closed', async () => {
  const { doc, root } = createMiniDOM();
  let restored = null;
  const cmd = createModalCommandSystem({
    onFocusRestore: (t) => { restored = t; },
  });

  // 1. Explicitly focus terminal session alpha
  const termAlphaEl = doc.createElement('textarea');
  termAlphaEl.id = 'term-alpha-input';
  termAlphaEl.setAttribute('data-session-id', 'term-agent-alpha');
  termAlphaEl.setAttribute('data-terminal-surface', 'true');
  cmd.setFocusRecipient({
    sessionId: 'term-agent-alpha',
    kind: 'terminal',
    surface: 'terminal',
    nativeFocusTarget: termAlphaEl,
  });

  const okAlpha = cmd.authorizeSessionInput({
    targetSessionId: 'term-agent-alpha',
    inputKind: 'terminal_key',
    payload: 'pwd\n',
    activeElement: termAlphaEl,
  });
  assert.equal(okAlpha.allowed, true);
  assert.equal(okAlpha.action, 'deliver');

  // Direct attempt to write to a different session while alpha is focused fails closed
  const wrongTarget = cmd.authorizeSessionInput({
    targetSessionId: 'term-agent-beta',
    inputKind: 'terminal_key',
    payload: 'whoami\n',
  });
  assert.equal(wrongTarget.allowed, false);
  assert.equal(wrongTarget.action, 'hold');
  assert.equal(wrongTarget.reason, 'target_session_mismatch');

  // 2. Switch visual attention to term-agent-beta WITHOUT confirming handoff -> BOTH sessions fail closed!
  cmd.switchAttention({
    visualSessionId: 'term-agent-beta',
    surface: 'terminal',
    reason: 'attention_switch',
  });
  const heldAlpha = cmd.authorizeSessionInput({ targetSessionId: 'term-agent-alpha', payload: 'ls\n' });
  const heldBeta = cmd.authorizeSessionInput({ targetSessionId: 'term-agent-beta', payload: 'ls\n' });
  assert.equal(heldAlpha.allowed, false);
  assert.equal(heldBeta.allowed, false);
  assert.equal(heldBeta.reason, 'session_switch_unconfirmed_handoff');
  assert.equal(cmd.getFocusState().divergence.diverged, true);

  // Focus pill renders explicit fail-closed indicator + confirm handoff control
  const pill = renderFocusRecipientStatusPill(root, cmd, { doc });
  assert.equal(pill.getAttribute('data-focus-diverged'), 'true');
  assert.match(pill.textContent, /confirm handoff/i);
  const confirmBtn = pill.querySelector('[data-confirm-handoff="term-agent-beta"]');
  assert.ok(confirmBtn);
  confirmBtn.click();

  // After explicit handoff confirmation, ONLY term-agent-beta receives input
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'term-agent-beta', payload: 'git status\n' }).allowed, true);
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'term-agent-alpha', payload: 'git status\n' }).allowed, false);

  // 3. Switching view (terminal -> matrix) suspends terminal writer fail-closed
  cmd.switchAttention({ surface: 'matrix', reason: 'view_switch' });
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'term-agent-beta', payload: 'j' }).allowed, false);

  // 4. Popover open/close & model/session switch inside popover
  cmd.setFocusRecipient({
    sessionId: 'agent-chat-alpha',
    kind: 'agent_chat',
    surface: 'amnion',
    modelId: 'model-alpha',
    nativeFocusTarget: { id: 'chat-alpha', tagName: 'TEXTAREA', sessionId: 'agent-chat-alpha', surface: 'amnion' },
  });
  cmd.pushOverlay({ id: 'model-popover', kind: 'popover', modal: true, returnFocus: { id: 'chat-alpha' } });
  const duringPopover = cmd.authorizeSessionInput({ targetSessionId: 'agent-chat-alpha', payload: 'hi' });
  assert.equal(duringPopover.allowed, false);
  assert.equal(duringPopover.reason, 'overlay_active_blocks_session_write');

  // Closing popover without switching restores exact prior writer & focus
  cmd.popOverlay('model-popover', { restoreFocus: true });
  assert.deepEqual(restored, { id: 'chat-alpha' });
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'agent-chat-alpha', payload: 'hi' }).allowed, true);

  // Opening popover, switching model/session inside popover, then closing MUST NOT blindly write to either session!
  cmd.pushOverlay({ id: 'session-popover', kind: 'popover', modal: true, returnFocus: { id: 'chat-alpha' } });
  cmd.switchAttention({ visualSessionId: 'agent-chat-beta', modelId: 'model-beta', reason: 'model_session_switch' });
  cmd.popOverlay('session-popover', { restoreFocus: true });
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'agent-chat-alpha', payload: 'oops' }).allowed, false);
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'agent-chat-beta', payload: 'oops' }).allowed, false);
  assert.equal(cmd.getFocusState().pendingHandoff.toSessionId, 'agent-chat-beta');
  cmd.confirmFocusHandoff('agent-chat-beta', { kind: 'agent_chat', surface: 'amnion' });
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'agent-chat-beta', payload: 'confirmed' }).allowed, true);

  // 5. Voice push-to-talk (hold & session switch during PTT)
  cmd.startVoicePushToTalk({ targetSessionId: 'agent-chat-beta', mode: 'hold', focusTarget: { id: 'chat-beta' } });
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'agent-chat-beta', inputKind: 'terminal_key', payload: 'v' }).allowed, false);
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'agent-chat-beta', inputKind: 'voice_transcript', payload: 'status' }).allowed, true);
  // Switching active agent during voice PTT blocks silent re-aiming for BOTH keyboard and voice!
  cmd.switchAttention({ visualSessionId: 'agent-chat-gamma', reason: 'agent_switch_during_ptt' });
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'agent-chat-beta', inputKind: 'voice_transcript', payload: 'stop' }).allowed, false);
  assert.equal(cmd.authorizeSessionInput({ targetSessionId: 'agent-chat-gamma', inputKind: 'voice_transcript', payload: 'stop' }).allowed, false);
  cmd.stopVoicePushToTalk({ restoreFocus: true });
  assert.equal(cmd.getFocusState().divergence.diverged, true);

  // 6. Native DOM focus divergence (activeElement belongs to another session or modal dialog)
  cmd.confirmFocusHandoff('term-agent-alpha', { kind: 'terminal', surface: 'terminal', nativeFocusTarget: termAlphaEl });
  const termBetaEl = doc.createElement('textarea');
  termBetaEl.setAttribute('data-session-id', 'term-agent-beta');
  const nativeDiverge = cmd.authorizeSessionInput({
    targetSessionId: 'term-agent-alpha',
    payload: 'danger',
    activeElement: termBetaEl,
  });
  assert.equal(nativeDiverge.allowed, false);
  assert.equal(nativeDiverge.reason, 'recipient_native_focus_mismatch');

  // 7. Live terminal_surface.js WebSocket dispatch fails closed when focus arbitrator diverges!
  const sentFrames = [];
  let onDataCb = null;
  class FakeWS {
    constructor() { this.readyState = 1; }
    send(frame) { sentFrames.push(JSON.parse(frame)); }
    close() { this.readyState = 3; }
  }
  class FakeTerm {
    constructor() { this.cols = 80; this.rows = 24; this.modes = { bracketedPasteMode: true }; }
    loadAddon() {}
    open() {}
    onData(cb) { onDataCb = cb; }
    writeln() {}
    write() {}
    focus() {}
    dispose() {}
  }
  class FakeFit { fit() {} }

  const termCtrl = createTerminalSurfaceController({
    baseUrl: 'http://127.0.0.1:3000',
    focusArbitrator: cmd,
    fetchImpl: async (url) => {
      if (url.endsWith('/session')) {
        return { ok: true, json: async () => ({ token: 'tok', capabilities: { terminal_enabled: true } }) };
      }
      if (url.includes('/terminal/sessions?')) {
        return { ok: true, json: async () => ({ sessions: [] }) };
      }
      return {
        ok: true,
        json: async () => ({
          session: { session_id: 'term-agent-alpha', repo_id: 'repo-1', state: 'running' },
          ws_ticket: 'ticket-1',
        }),
      };
    },
    WebSocketImpl: FakeWS,
    loadXterm: async () => ({ Terminal: FakeTerm, FitAddon: FakeFit }),
  });

  const termSlot = doc.createElement('div');
  termSlot.setAttribute('data-session-id', 'term-agent-alpha');
  doc.activeElement = termAlphaEl;
  await termCtrl.mountInto(termSlot, { repoId: 'repo-1' });
  cmd.setFocusRecipient({
    sessionId: 'term-agent-alpha',
    kind: 'terminal',
    surface: 'terminal',
    nativeFocusTarget: termAlphaEl,
  });

  // Authorized write succeeds
  onDataCb('echo ok\r');
  assert.equal(sentFrames.filter((f) => f.type === 'input').length, 1);

  // Switch attention to term-agent-beta -> terminal_surface refuses BOTH keystroke and paste fail-closed!
  cmd.switchAttention({ visualSessionId: 'term-agent-beta', surface: 'terminal', reason: 'switch_agent_pane' });
  onDataCb('rm -rf /\r');
  const blockedPaste = termCtrl.requestPaste('echo wrong-session');
  assert.equal(blockedPaste.ok, false);
  assert.equal(sentFrames.filter((f) => f.type === 'input').length, 1, 'misrouted keystroke must NEVER hit WebSocket');
  assert.equal(sentFrames.filter((f) => f.type === 'paste').length, 0, 'misrouted paste must NEVER hit WebSocket');
  assert.equal(termCtrl.getState().clientSecurity.focusMismatchBlocked, 2);
  assert.equal(termCtrl.getState().clientSecurity.lastFocusBlockReason, 'session_switch_unconfirmed_handoff');
  termCtrl.destroy();
});

test('#119 isolated browser zero-injection invariant: never injects keyboard hijacking listeners into untrusted pages', () => {
  const browserSrc = fs.readFileSync(path.join(__dirname, 'browser_surface.js'), 'utf8');
  assert.equal(/addUserScript|evaluateJavaScript|contentWindow\.addEventListener|document\.write/.test(browserSrc), false);

  const swiftPath = path.join(repoRoot, 'desktop', 'macos', 'DarkmatterApp.swift');
  if (fs.existsSync(swiftPath)) {
    const swiftSrc = fs.readFileSync(swiftPath, 'utf8');
    const isoStart = swiftSrc.indexOf('final class IsolatedBrowserManager');
    const isoEnd = swiftSrc.indexOf('final class WorkspaceWindow');
    assert.ok(isoStart >= 0 && isoEnd > isoStart, 'IsolatedBrowserManager class must exist in DarkmatterApp.swift');
    const isoSlice = swiftSrc.slice(isoStart, isoEnd);
    assert.equal(/addUserScript|evaluateJavaScript/.test(isoSlice), false, 'IsolatedBrowserManager must NEVER inject keyboard-hijacking JS into untrusted pages');
  }
});
