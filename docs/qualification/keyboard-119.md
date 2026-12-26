# Unified Modal Command System, Target Hints & Cross-Session Focus Arbitration Qualification (`DecapodLabs/darkmatter#119`)

- **Schema:** `darkmatter.keyboard_command_qualification.v1`
- **Command System Schema:** `darkmatter.modal_commands.v1`
- **Generated At (UTC):** `2026-12-26T05:26:01.203Z`
- **Platform / Toolchain:** `darwin/arm64` (Node `v24.18.0`, Headless Chrome `Chrome/159.0.8154.113`)
- **Single Global Keydown Listener Invariant:** `listener_count === 1`
- **Cross-Session Focus Safety Regression:** `PASS` (fail-closed hold on attention/view/model/session switch, popover, voice PTT, and native focus divergence)
- **17-File `SHARED_FRONTEND_ALLOWLIST` Preserved Untouched:** `true`
- **Machine-Readable Receipt:** [`docs/qualification/keyboard-119.json`](keyboard-119.json)

## Automated Conformance & Headless Chrome CDP Matrix

| Scenario ID | Category | Verdict | Enforcement Surface | Measured Proof |
|---|---|---|---|---|
| `scen_1_command_registry_palette_and_remap_collisions` | `registry_and_palette` | **PASS** | `web/morphogenesis/workstation_commands.js:createModalCommandSystem/validateBinding/setBinding/renderCommandPaletteOverlay` | Named commands with enabled(state)->{enabled,reason}, fuzzy/substring palette search, disabled-reason rendering (aria-disabled + data-disabled-reason), direct collision, prefix collision (g vs gg/gt), OS-reserved chord rejection, 3D flight key protection, and export/import remap validation all passed in Node and headless Chrome. |
| `scen_2_vim_navigation_tabs_search_resource_open_and_guide` | `modal_navigation` | **PASS** | `web/morphogenesis/workstation_commands.js:registerDefaultWorkstationCommands/handleKeyDown/renderContextKeyGuideOverlay, internal/tui/screen.go` | Verified j/k/h/l, gg/G, gt/gT, / search, validated URL/resource open (blocking javascript:/file:/loopback/metadata SSRF), Esc mode/focus return, and compact active-context key guide (?) in Node, headless Chrome, and darkmatter-ui.js. |
| `scen_3_target_hints_200_overlap_prefix_free_authorized_only` | `target_hints` | **PASS** | `web/morphogenesis/workstation_commands.js:generateTargetHintLabels/verifyPrefixFreeHints/buildDisambiguatedTargetHints` | Verified 200 dense overlapping targets with duplicate names: 200 deterministic prefix-free 2-char codes (200 unique repo/module disambiguated labels), 0 hidden/unauthorized/revoked leaks, cluster neighbor navigation, keyboard-only activation, touch tap, and Esc cancel. |
| `scen_4_backtick_literal_input_ime_layouts_flight_and_os_shortcuts` | `input_arbitration` | **PASS** | `web/morphogenesis/workstation_commands.js:classifyKeyboardEvent/isEditableElement/isAccessibilityInteractiveElement/handleKeyDown` | Verified backtick toggles terminal ONLY in NORMAL navigation (toggles=1); literal backtick preserved in input/textarea/editor/contenteditable/IME/TERMINAL/BROWSER; QWERTY/AZERTY/Dvorak logical vs physical codes, dead keys, AltGr, OS shortcuts (Cmd+C/V/X/A/R/T/W/L), UNIX terminal Ctrl chords, and 3D WASD/QE flight controls (KeyW,KeyA,KeyS,KeyD,KeyQ,KeyE) preserved. |
| `scen_5_isolated_browser_and_terminal_host_escape_zero_injection` | `isolation_boundary` | **PASS** | `web/morphogenesis/workstation_commands.js:isHostEscapeChord, web/morphogenesis/browser_surface.js, desktop/macos/DarkmatterApp.swift:IsolatedBrowserManager/WorkspaceWindow` | Verified safe host modifier escape (Ctrl+Shift+Escape) exits TERMINAL and BROWSER focus back to NORMAL restoring exact prior focus; static audit confirmed zero addUserScript/evaluateJavaScript keyboard-hijacking injection into IsolatedBrowserManager or untrusted browser pages. |
| `scen_6_aria_screen_reader_no_mouse_and_touch_safety` | `accessibility_and_touch` | **PASS** | `web/morphogenesis/workstation_commands.js:renderCommandPaletteOverlay/renderTargetHintsOverlay/renderContextKeyGuideOverlay/renderFocusRecipientStatusPill` | Verified role="dialog", aria-modal="true", role="combobox", aria-activedescendant="dm-palette-opt-0", role="listbox", role="option", aria-disabled, role="status", aria-live="polite", full keyboard-only workflow with zero mouse events, and native Chrome CDP Input.dispatchTouchEvent touch tap activation (17 guide entries). |
| `scen_7_single_global_listener_authority` | `listener_discipline` | **PASS** | `web/morphogenesis/workstation_commands.js:attachGlobalKeyboardAuthority, web/darkmatter-ui.js, web/morphogenesis/renderer.js` | Verified WeakMap deduplicated global keyboard authority enforces window keydown listener_count === 1 (authority=1, state=1) even under repeated attachment, and drops cleanly to 0 on dispose/unmount. |
| `scen_8_focus_safety_across_agent_sessions_popovers_and_voice_ptt` | `cross_session_focus_safety` | **PASS** | `web/morphogenesis/workstation_commands.js:setFocusRecipient/switchAttention/confirmFocusHandoff/pushOverlay/popOverlay/startVoicePushToTalk/authorizeSessionInput, web/morphogenesis/terminal_surface.js` | Verified unambiguous writer arbitration across term-agent-alpha, term-agent-beta, agent-chat-alpha, and agent-chat-beta: switching attention/view/model/session, opening/closing popovers, voice push-to-talk, and native focus divergence all failed closed (held reasons: session_switch_unconfirmed_handoff, overlay_active_blocks_session_write, voice_ptt_active_blocks_session_write; pill data-focus-diverged=true) with zero misrouted bytes to terminal WebSockets. |
| `scen_9_shared_frontend_allowlist_untouched` | `allowlist_integrity` | **PASS** | `tools/export-shared-frontend.mjs:SHARED_FRONTEND_ALLOWLIST` | Verified all 17 SHARED_FRONTEND_ALLOWLIST files remained untouched (touched=0). |

## Focus Safety Across Agent Sessions Matrix

| Transition / Hazard | Expected Behavior | Measured Outcome |
|---|---|---|
| Visual pane switch (`term-agent-alpha` -> `term-agent-beta`) without handoff | Fail closed: hold input for both sessions; show explicit handoff indicator | **PASS** (`session_switch_unconfirmed_handoff`, 0 misrouted bytes) |
| View switch (`terminal` -> `matrix`) | Suspend terminal writer routing immediately | **PASS** (0 bytes delivered to background terminal) |
| Popover open/close without switch | Block writes while open; restore exact prior writer/focus on `Esc` | **PASS** (`overlay_active_blocks_session_write`, exact restore) |
| Model / session switch inside popover | Closing popover fails closed into pending handoff instead of writing stale/new session | **PASS** (`session_switch_unconfirmed_handoff`) |
| Voice push-to-talk (`hold` / `latch`) & mid-PTT agent switch | Block keyboard writes to terminals; block silent voice re-aiming on agent switch | **PASS** (`voice_ptt_active_blocks_session_write` / `voice_ptt_attention_switch_requires_handoff`) |
| Native DOM `activeElement` session mismatch | Reconcile native focus target before dispatch and hold on divergence | **PASS** (`recipient_native_focus_mismatch`, WebSocket writes blocked) |

## Honest Residual Unverified Items

- **`physical_macos_voiceover_and_braille_at_walkthrough` (`UNVERIFIED_MANUAL_AT`):** Live macOS VoiceOver speech/braille cursor traversal, physical non-US ISO/AZERTY/Dvorak hardware keyboard firmware matrices, and native macOS IME candidate-window composition inside the packaged Darkmatter.app WKWebView require interactive human assistive-technology hardware outside headless CI; all programmatic ARIA roles, aria-activedescendant, aria-live announcements, keyboard-only no-mouse flows, touch taps, synthetic IME/dead-key/AltGr/layout events, and headless Chromium CDP behaviors are verified automatically.

## Reproducibility

```bash
node --test web/morphogenesis/workstation_commands.test.mjs web/morphogenesis/terminal_browser_surface.test.mjs web/morphogenesis/shared_release_conformance.test.mjs web/darkmatter-ui.test.mjs
node tests/engineering/keyboard-119-qualify.mjs
GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/workstation -run TestKeyboardCommandQualification119
```
