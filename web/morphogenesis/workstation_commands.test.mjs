import test from 'node:test';
import assert from 'node:assert/strict';
import {
  COMMAND_MODES,
  generateTargetHintLabels,
  buildDisambiguatedTargetHints,
  createModalCommandSystem,
} from './workstation_commands.js';

test('#119 modal command system: named commands, disabled reasons, remapping, collisions, Vim chords, and strict focus arbitration', () => {
  let terminalToggles = 0;
  let tabCycles = 0;
  let topJumps = 0;
  let restoredFocus = null;
  let canSplit = false;

  const cmd = createModalCommandSystem({
    getContext: () => ({ canSplit, reducedMotion: true }),
    onFocusRestore: (t) => { restoredFocus = t; },
  });

  cmd.registerCommand({
    id: 'terminal.toggle',
    title: 'Toggle Repository Terminal',
    category: 'Terminal',
    defaultChord: '`',
    run: () => { terminalToggles += 1; },
  });
  cmd.registerCommand({
    id: 'workspace.split',
    title: 'Split Workspace',
    category: 'Workspace',
    defaultChord: 's',
    enabled: (ctx) => ctx.canSplit ? { ok: true } : { ok: false, reason: 'Load a repository first' },
    run: () => 'split',
  });
  cmd.registerCommand({
    id: 'nav.top',
    title: 'Jump to Top',
    category: 'Navigation',
    defaultChord: 'gg',
    run: () => { topJumps += 1; },
  });
  cmd.registerCommand({
    id: 'tab.next',
    title: 'Next Tab',
    category: 'Workspace',
    defaultChord: 'gt',
    run: () => { tabCycles += 1; },
  });
  cmd.registerCommand({
    id: 'palette.open',
    title: 'Open Palette',
    category: 'Navigation',
    defaultChord: 'Mod+Shift+p',
    allowInTerminal: true,
    allowInBrowser: true,
    run: () => cmd.setMode(COMMAND_MODES.PALETTE),
  });

  // Disabled command reports explicit reason
  const blocked = cmd.executeCommand('workspace.split');
  assert.equal(blocked.executed, false);
  assert.equal(blocked.reason, 'Load a repository first');

  // Remap collision detection
  assert.equal(cmd.setBinding('workspace.split', '`').reason, 'chord_collision');
  assert.equal(cmd.setBinding('workspace.split', 'x').ok, true);

  // Backtick works in NORMAL navigation context
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Backquote' }).handled, true);
  assert.equal(terminalToggles, 1);

  // Backtick NEVER fires inside text inputs, IME composition, TERMINAL, or BROWSER focus
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Backquote' }, { activeElement: { tagName: 'INPUT' } }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Backquote' }, { activeElement: { tagName: 'TEXTAREA' } }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Backquote', isComposing: true }).handled, false);

  cmd.setMode(COMMAND_MODES.TERMINAL, { focusTarget: { id: 'stage-canvas' } });
  assert.equal(cmd.handleKeyDown({ key: '`', code: 'Backquote' }).handled, false);
  assert.equal(terminalToggles, 1, 'terminal focus must pass literal backtick to shell');

  // Safe host modifier escape exits TERMINAL back to NORMAL and restores exact prior focus
  const escRes = cmd.handleKeyDown({ key: 'Escape', ctrlKey: true, shiftKey: true });
  assert.equal(escRes.handled, true);
  assert.equal(cmd.getState().mode, COMMAND_MODES.NORMAL);
  assert.deepEqual(restoredFocus, { id: 'stage-canvas' });

  // Same isolation holds in BROWSER mode
  cmd.setMode(COMMAND_MODES.BROWSER, { focusTarget: { id: 'repo-pill' } });
  assert.equal(cmd.handleKeyDown({ key: '`' }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'j' }).handled, false);
  assert.equal(cmd.handleKeyDown({ key: 'p', metaKey: true, shiftKey: true }).handled, true);
  assert.equal(cmd.getState().mode, COMMAND_MODES.PALETTE);
  assert.equal(cmd.handleKeyDown({ key: 'Escape' }).handled, true);
  assert.equal(cmd.getState().mode, COMMAND_MODES.NORMAL);

  // Two-key Vim chords (gg, gt)
  assert.equal(cmd.handleKeyDown({ key: 'g' }).action, 'chord_pending');
  assert.equal(cmd.handleKeyDown({ key: 'g' }).commandId, 'nav.top');
  assert.equal(topJumps, 1);
  assert.equal(cmd.handleKeyDown({ key: 'g' }).action, 'chord_pending');
  assert.equal(cmd.handleKeyDown({ key: 't' }).commandId, 'tab.next');
  assert.equal(tabCycles, 1);

  // Reduced motion reflected in state (#50)
  assert.equal(cmd.getState().reducedMotionPreferred, true);
});

test('#49 / #119 target hints: 200 overlapping dense targets disambiguated by repo/module with keyboard-only activation and Esc cancel', () => {
  const labels = generateTargetHintLabels(200);
  assert.equal(labels.length, 200);
  assert.equal(new Set(labels).size, 200, 'all 200 hint labels must be unique and collision-free');

  let activatedTarget = null;
  const denseTargets = [];
  for (let i = 0; i < 200; i += 1) {
    denseTargets.push({
      id: `node-${i}`,
      name: i % 4 === 0 ? 'server.go' : `module-${i}`,
      repo: `org/repo-${i % 5}`,
      module: `internal/pkg-${i % 17}`,
      x: 400 + (i % 3),
      y: 300 + (i % 3),
      authorized: true,
      visible: true,
      activate: (t) => { activatedTarget = t; },
    });
  }
  // Add an unauthorized hidden target to confirm fail-closed filtering
  denseTargets.push({
    id: 'secret-node',
    name: 'private-secret',
    repo: 'private/restricted',
    authorized: false,
    visible: true,
  });

  const hints = buildDisambiguatedTargetHints(denseTargets);
  assert.equal(hints.length, 200, 'unauthorized target must be excluded from hints');
  const dup = hints.find((h) => h.name === 'server.go');
  assert.equal(dup.duplicate, true);
  assert.match(dup.displayLabel, /server\.go \(org\/repo-\d+ \/ internal\/pkg-\d+\)/, 'duplicate names must be disambiguated with repo and module context');

  const cmd = createModalCommandSystem({ getContext: () => ({ visibleTargets: denseTargets }) });
  cmd.setMode(COMMAND_MODES.HINTS, { focusTarget: { id: 'mesh-canvas' }, targets: denseTargets });
  assert.equal(cmd.getMatchingHints().length, 200);

  // Keyboard-only Escape cancellation
  assert.equal(cmd.handleKeyDown({ key: 'Escape' }).action, 'hints_cancelled');
  assert.equal(cmd.getState().mode, COMMAND_MODES.NORMAL);

  // Re-enter hints and activate exact 2-char hint purely by keyboard
  cmd.setMode(COMMAND_MODES.HINTS, { targets: denseTargets });
  const targetHint = cmd.getMatchingHints()[137].hint;
  for (const ch of targetHint) {
    cmd.handleKeyDown({ key: ch });
  }
  assert.ok(activatedTarget, 'typing exact hint code must activate target');
  assert.equal(activatedTarget.hint, targetHint);
  assert.equal(cmd.getState().mode, COMMAND_MODES.NORMAL);
});
