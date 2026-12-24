export const COMMAND_SYSTEM_SCHEMA = 'darkmatter.modal_commands.v1';

export const COMMAND_MODES = Object.freeze({
  NORMAL: 'normal',
  PALETTE: 'palette',
  SEARCH: 'search',
  HINTS: 'hints',
  TERMINAL: 'terminal',
  BROWSER: 'browser',
  INPUT: 'input',
});

const HINT_ALPHABET = 'asdfghjklqwertyuiopzxcvbnm';
const CHORD_TIMEOUT_MS = 900;

/**
 * Generates collision-free prefix-free hint codes for arbitrary target counts
 * (including 200+ dense overlapping targets for #49 / #119).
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
 * Disambiguates visible targets with identical names using repository and module
 * context while preserving deterministic screen-projection ordering (#49 / #119).
 */
export function buildDisambiguatedTargetHints(rawTargets = []) {
  const authorized = rawTargets.filter((t) => t && t.authorized !== false && t.visible !== false);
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
    return String(a.id || '').localeCompare(String(b.id || ''));
  });
  const codes = generateTargetHintLabels(ordered.length);
  return ordered.map((t, idx) => {
    const baseName = String(t.name || t.label || t.id || `target-${idx + 1}`).trim();
    const isDuplicate = (nameCounts.get(baseName.toLowerCase()) || 0) > 1;
    const repo = String(t.repo || t.repository || '').trim();
    const mod = String(t.module || t.component || t.path || '').trim();
    const disambiguator = isDuplicate ? [repo, mod].filter(Boolean).join(' / ') : '';
    return {
      hint: codes[idx],
      id: String(t.id || `target_${idx}`),
      name: baseName,
      displayLabel: disambiguator ? `${baseName} (${disambiguator})` : baseName,
      duplicate: isDuplicate,
      repo,
      module: mod,
      kind: String(t.kind || 'target'),
      x: Number(t.x) || 0,
      y: Number(t.y) || 0,
      activate: typeof t.activate === 'function' ? t.activate : null,
    };
  });
}

export function normalizeKeyChord(chord) {
  const raw = String(chord || '').trim();
  if (!raw) return '';
  if (raw === '`' || raw === 'Backquote') return '`';
  const parts = raw.split('+').map((p) => p.trim()).filter(Boolean);
  if (parts.length === 1) {
    const k = parts[0];
    if (k.length === 1 || /^[a-zA-Z]{2}$/.test(k)) return k;
    return k.toLowerCase();
  }
  const mods = [];
  let key = '';
  for (const part of parts) {
    const low = part.toLowerCase();
    if (low === 'cmd' || low === 'meta' || low === 'mod') mods.push('Mod');
    else if (low === 'ctrl' || low === 'control') mods.push('Ctrl');
    else if (low === 'alt' || low === 'opt' || low === 'option') mods.push('Alt');
    else if (low === 'shift') mods.push('Shift');
    else key = part.length === 1 ? part.toLowerCase() : part.toLowerCase();
  }
  const uniqMods = [...new Set(mods)];
  return [...uniqMods, key].filter(Boolean).join('+');
}

export function eventToKeyChord(ev) {
  if (!ev) return '';
  const key = String(ev.key || '');
  if (!key) return '';
  const mods = [];
  if (ev.metaKey) mods.push('Mod');
  if (ev.ctrlKey) mods.push('Ctrl');
  if (ev.altKey) mods.push('Alt');
  if (ev.shiftKey && (ev.metaKey || ev.ctrlKey || ev.altKey || key.length > 1)) mods.push('Shift');
  if (mods.length === 0) {
    if (key === '`' || ev.code === 'Backquote') return '`';
    if (key === 'Escape') return 'escape';
    if (key === 'Enter') return 'enter';
    if (key === 'Backspace') return 'backspace';
    if (key === ' ') return 'space';
    return key;
  }
  const normKey = key === ' ' ? 'space' : (key === 'Escape' ? 'escape' : key.toLowerCase());
  return [...mods, normKey].join('+');
}

export function isEditableElement(el) {
  if (!el || typeof el !== 'object') return false;
  const tag = String(el.tagName || '').toLowerCase();
  if (tag === 'input' || tag === 'textarea' || tag === 'select') return true;
  if (el.isContentEditable) return true;
  const role = typeof el.getAttribute === 'function' ? String(el.getAttribute('role') || '').toLowerCase() : '';
  return role === 'textbox' || role === 'searchbox' || role === 'combobox';
}

/**
 * One discoverable modal command system (#119 / #49 / #50).
 * Owns named commands, enabled/disabled reasons, remappable chords, command palette,
 * Vim-style navigation (j/k/h/l, gg/G, gt/gT, /), collision-free target hints (f),
 * reduced-motion stopping policy, and strict focus arbitration so app hotkeys
 * (including backtick) never steal literal input from terminals, editors, inputs,
 * IME composition, or browser surfaces.
 */
export function createModalCommandSystem({
  getContext = () => ({}),
  onModeChange = null,
  onFocusRestore = null,
  now = () => Date.now(),
} = {}) {
  let mode = COMMAND_MODES.NORMAL;
  let previousMode = COMMAND_MODES.NORMAL;
  let previousFocusTarget = null;
  let sequenceBuffer = '';
  let sequenceTimestamp = 0;
  let hintFilter = '';
  let activeHints = [];
  let searchQuery = '';
  const commands = new Map();
  const customBindings = new Map();
  const listeners = new Set();

  function emit(reason, detail = {}) {
    const state = getState();
    for (const fn of [...listeners]) {
      try { fn(state, { reason, ...detail }); } catch {}
    }
  }

  function registerCommand(spec) {
    if (!spec || !spec.id) throw new Error('registerCommand requires an id');
    const id = String(spec.id);
    commands.set(id, {
      id,
      title: String(spec.title || id),
      category: String(spec.category || 'Workspace'),
      description: String(spec.description || ''),
      defaultChord: normalizeKeyChord(spec.defaultChord || ''),
      contexts: Array.isArray(spec.contexts) && spec.contexts.length > 0 ? [...spec.contexts] : [COMMAND_MODES.NORMAL],
      allowInTerminal: Boolean(spec.allowInTerminal),
      allowInBrowser: Boolean(spec.allowInBrowser),
      allowInInput: Boolean(spec.allowInInput),
      remappable: spec.remappable !== false,
      enabled: typeof spec.enabled === 'function' ? spec.enabled : () => ({ ok: true, reason: null }),
      run: typeof spec.run === 'function' ? spec.run : () => ({ ok: true }),
    });
    return id;
  }

  function effectiveChord(cmd) {
    if (customBindings.has(cmd.id)) return customBindings.get(cmd.id);
    return cmd.defaultChord;
  }

  function setBinding(commandId, nextChord) {
    const cmd = commands.get(commandId);
    if (!cmd) return { ok: false, reason: 'command_not_found' };
    if (!cmd.remappable) return { ok: false, reason: 'not_remappable' };
    const normalized = normalizeKeyChord(nextChord);
    if (normalized) {
      for (const other of commands.values()) {
        if (other.id === commandId) continue;
        const sharesContext = other.contexts.some((c) => cmd.contexts.includes(c));
        if (sharesContext && effectiveChord(other) === normalized) {
          return { ok: false, reason: 'chord_collision', collidedWith: other.id };
        }
      }
    }
    customBindings.set(commandId, normalized);
    emit('binding_updated', { commandId, chord: normalized });
    return { ok: true, reason: null, chord: normalized };
  }

  function resetBindings() {
    customBindings.clear();
    emit('bindings_reset', {});
  }

  function evaluateEnabled(cmd, ctx) {
    try {
      const res = cmd.enabled(ctx);
      if (typeof res === 'boolean') {
        return { enabled: res, disabledReason: res ? null : 'Unavailable in current context' };
      }
      if (res && typeof res === 'object') {
        const ok = res.ok !== false && res.enabled !== false;
        return { enabled: ok, disabledReason: ok ? null : String(res.reason || 'Unavailable in current context') };
      }
      return { enabled: true, disabledReason: null };
    } catch {
      return { enabled: false, disabledReason: 'Command availability check failed' };
    }
  }

  function listCommands(query = '') {
    const ctx = getContext();
    const q = String(query || '').trim().toLowerCase();
    const out = [];
    for (const cmd of commands.values()) {
      const chord = effectiveChord(cmd);
      const availability = evaluateEnabled(cmd, ctx);
      const haystack = `${cmd.title} ${cmd.category} ${cmd.description} ${cmd.id} ${chord}`.toLowerCase();
      let score = 1;
      if (q) {
        const idx = haystack.indexOf(q);
        if (idx < 0) {
          // subsequence fuzzy check
          let qi = 0;
          for (let hi = 0; hi < haystack.length && qi < q.length; hi += 1) {
            if (haystack[hi] === q[qi]) qi += 1;
          }
          if (qi < q.length) continue;
          score = 10;
        } else {
          score = idx === 0 ? 100 : (cmd.title.toLowerCase().includes(q) ? 60 : 30);
        }
      }
      out.push({
        id: cmd.id,
        title: cmd.title,
        category: cmd.category,
        description: cmd.description,
        chord,
        defaultChord: cmd.defaultChord,
        contexts: cmd.contexts,
        enabled: availability.enabled,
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
    const ctx = getContext();
    const availability = evaluateEnabled(cmd, ctx);
    if (!availability.enabled) {
      emit('command_blocked', { commandId, reason: availability.disabledReason });
      return { ok: false, executed: false, reason: availability.disabledReason };
    }
    const result = cmd.run(ctx, args);
    emit('command_executed', { commandId, result });
    return { ok: true, executed: true, result };
  }

  function setMode(nextMode, { focusTarget = null, targets = null } = {}) {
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
        activeHints = buildDisambiguatedTargetHints(Array.isArray(targets) ? targets : (getContext().visibleTargets || []));
      } else {
        hintFilter = '';
        activeHints = [];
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
    activeHints = [];
    if (typeof onModeChange === 'function') {
      onModeChange(mode, { previousMode, activeHints });
    }
    if (restoreFocus && typeof onFocusRestore === 'function') {
      onFocusRestore(target);
    }
    emit('mode_exited', { mode, restoredTarget: restoreFocus ? target : null });
    return { mode, restoredTarget: target };
  }

  function isHostEscapeChord(ev) {
    if (!ev) return false;
    const key = String(ev.key || '');
    return key === 'Escape' && (Boolean(ev.shiftKey) && (Boolean(ev.ctrlKey) || Boolean(ev.metaKey) || Boolean(ev.altKey)));
  }

  function handleKeyDown(ev, { activeElement = null } = {}) {
    if (!ev || ev.defaultPrevented) {
      return { handled: false, reason: 'already_prevented' };
    }
    // Never intercept IME text composition (#119)
    if (ev.isComposing || ev.keyCode === 229) {
      return { handled: false, reason: 'ime_composing' };
    }

    const editable = isEditableElement(activeElement || ev.target);
    const key = String(ev.key || '');
    const chord = eventToKeyChord(ev);

    // Explicit safe host escape chord exits TERMINAL or BROWSER focus back to app navigation
    if ((mode === COMMAND_MODES.TERMINAL || mode === COMMAND_MODES.BROWSER) && isHostEscapeChord(ev)) {
      ev.preventDefault?.();
      exitToNormal({ restoreFocus: true });
      return { handled: true, action: 'host_escape_to_normal', mode };
    }

    // In TERMINAL or BROWSER mode, never steal literal input (including backtick, j/k, f, /, Esc)
    if (mode === COMMAND_MODES.TERMINAL || mode === COMMAND_MODES.BROWSER) {
      // Only explicitly allowed modifier host commands (e.g. Mod+K palette) can fire if opted in
      for (const cmd of commands.values()) {
        const allowed = mode === COMMAND_MODES.TERMINAL ? cmd.allowInTerminal : cmd.allowInBrowser;
        if (allowed && effectiveChord(cmd) === chord && (ev.metaKey || ev.ctrlKey || ev.altKey)) {
          ev.preventDefault?.();
          const res = executeCommand(cmd.id, { event: ev });
          return { handled: true, commandId: cmd.id, result: res };
        }
      }
      return { handled: false, reason: `passthrough_${mode}` };
    }

    // In PALETTE or SEARCH mode, Escape cancels and restores focus; other keys pass to input
    if (mode === COMMAND_MODES.PALETTE || mode === COMMAND_MODES.SEARCH) {
      if (key === 'Escape') {
        ev.preventDefault?.();
        exitToNormal({ restoreFocus: true });
        return { handled: true, action: 'exit_overlay', mode };
      }
      return { handled: false, reason: `overlay_${mode}` };
    }

    // In HINTS mode, incremental prefix filtering activates matching authorized visible target
    if (mode === COMMAND_MODES.HINTS) {
      if (key === 'Escape') {
        ev.preventDefault?.();
        exitToNormal({ restoreFocus: true });
        return { handled: true, action: 'hints_cancelled' };
      }
      if (key === 'Backspace') {
        ev.preventDefault?.();
        hintFilter = hintFilter.slice(0, -1);
        emit('hints_filtered', { hintFilter, matches: getMatchingHints() });
        return { handled: true, action: 'hints_backspace', hintFilter };
      }
      if (key.length === 1 && !ev.metaKey && !ev.ctrlKey && !ev.altKey && /[a-z]/i.test(key)) {
        ev.preventDefault?.();
        hintFilter += key.toLowerCase();
        const matches = getMatchingHints();
        const exact = matches.find((m) => m.hint === hintFilter);
        if (exact && matches.length === 1) {
          exitToNormal({ restoreFocus: false });
          if (typeof exact.activate === 'function') exact.activate(exact);
          emit('hint_activated', { target: exact });
          return { handled: true, action: 'hint_activated', target: exact };
        }
        emit('hints_filtered', { hintFilter, matches });
        return { handled: true, action: 'hints_filtered', hintFilter, matchCount: matches.length };
      }
      return { handled: false, reason: 'hints_ignored_key' };
    }

    // Editable DOM input (input/textarea/select/contentEditable): never steal bare keys or backtick!
    if (editable) {
      if (key === 'Escape') {
        activeElement?.blur?.();
        return { handled: false, reason: 'editable_escape' };
      }
      for (const cmd of commands.values()) {
        if (cmd.allowInInput && effectiveChord(cmd) === chord && (ev.metaKey || ev.ctrlKey || ev.altKey)) {
          ev.preventDefault?.();
          const res = executeCommand(cmd.id, { event: ev });
          return { handled: true, commandId: cmd.id, result: res };
        }
      }
      return { handled: false, reason: 'editable_passthrough' };
    }

    // NORMAL mode: handle two-key Vim chords (gg, gt, gT) with bounded timeout
    const t = now();
    if (sequenceBuffer && (t - sequenceTimestamp) > CHORD_TIMEOUT_MS) {
      sequenceBuffer = '';
    }

    if (!ev.metaKey && !ev.ctrlKey && !ev.altKey && key.length === 1) {
      const candidateSeq = sequenceBuffer + key;
      if (sequenceBuffer) {
        for (const cmd of commands.values()) {
          if (cmd.contexts.includes(COMMAND_MODES.NORMAL) && effectiveChord(cmd) === candidateSeq) {
            sequenceBuffer = '';
            ev.preventDefault?.();
            const res = executeCommand(cmd.id, { event: ev });
            return { handled: true, commandId: cmd.id, result: res };
          }
        }
        sequenceBuffer = '';
      } else {
        // Check if any normal command starts with a multi-character prefix (e.g. 'g' for 'gg', 'gt', 'gT')
        const hasPrefix = [...commands.values()].some((cmd) => {
          const c = effectiveChord(cmd);
          return cmd.contexts.includes(COMMAND_MODES.NORMAL) && c.length > 1 && !c.includes('+') && c.startsWith(key);
        });
        const hasExact = [...commands.values()].some((cmd) =>
          cmd.contexts.includes(COMMAND_MODES.NORMAL) && effectiveChord(cmd) === key,
        );
        if (hasPrefix && !hasExact) {
          sequenceBuffer = key;
          sequenceTimestamp = t;
          ev.preventDefault?.();
          emit('chord_pending', { prefix: sequenceBuffer });
          return { handled: true, action: 'chord_pending', prefix: sequenceBuffer };
        }
      }
    }

    // Direct single-chord dispatch in NORMAL mode
    for (const cmd of commands.values()) {
      if (!cmd.contexts.includes(COMMAND_MODES.NORMAL)) continue;
      if (effectiveChord(cmd) === chord) {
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

  function getContextKeyGuide() {
    const ctx = getContext();
    if (mode === COMMAND_MODES.TERMINAL) {
      return [
        { chord: 'Ctrl+Shift+Esc', label: 'Return to workspace navigation' },
        { chord: 'Mod+K', label: 'Command palette' },
      ];
    }
    if (mode === COMMAND_MODES.BROWSER) {
      return [
        { chord: 'Ctrl+Shift+Esc', label: 'Return to workspace navigation' },
        { chord: 'Mod+K', label: 'Command palette' },
      ];
    }
    if (mode === COMMAND_MODES.HINTS) {
      return [
        { chord: 'a-z', label: 'Filter target hint' },
        { chord: 'Backspace', label: 'Undo hint char' },
        { chord: 'Esc', label: 'Cancel hints' },
      ];
    }
    return listCommands('')
      .filter((c) => c.enabled && c.chord)
      .slice(0, 12)
      .map((c) => ({ chord: c.chord, label: c.title, id: c.id }));
  }

  function getState() {
    return {
      schemaVersion: COMMAND_SYSTEM_SCHEMA,
      mode,
      previousMode,
      sequenceBuffer,
      hintFilter,
      activeHintCount: activeHints.length,
      matchingHintCount: getMatchingHints().length,
      searchQuery,
      reducedMotionPreferred: Boolean(getContext().reducedMotion),
    };
  }

  return Object.freeze({
    registerCommand,
    setBinding,
    resetBindings,
    listCommands,
    executeCommand,
    setMode,
    exitToNormal,
    handleKeyDown,
    getMatchingHints,
    getContextKeyGuide,
    setSearchQuery(q) { searchQuery = String(q || ''); },
    getState,
    subscribe(fn) {
      if (typeof fn !== 'function') return () => {};
      listeners.add(fn);
      return () => listeners.delete(fn);
    },
  });
}
