# Terminal Emulator Qualification (`#123`)

## Decision

Darkmatter selects vendored MIT **`@xterm/xterm@6.0.0`** (`web/vendor/xterm/xterm.mjs` + `xterm.css`) paired with **`@xterm/addon-fit@0.11.0`** (`web/vendor/xterm/addon-fit.mjs`) as its default embedded offline terminal emulator, fronted by the pluggable `createTerminalSurfaceController` boundary (`web/morphogenesis/terminal_surface.js`) and a UTF-8-aware server-side VT escape & paste mediator (`internal/terminal/escape_filter.go`) over pure-Go `github.com/creack/pty` (`CGO_ENABLED=0`).

`ghostty-web@0.4.0` (`libghostty-vt` compiled to WASM) and native `libghostty-vt` were evaluated head-to-head and **deferred** until strict CSP compatibility without `'wasm-unsafe-eval'`, a screen-reader ARIA accessibility tree, and client-side OSC/CSI/DCS/hyperlink mediation hooks exist (or a versioned signed native `libghostty` C/XCFramework ABI can be integrated without breaking pure-Go browser parity).

Complete measured ADR, fallback triggers, adverse-control matrix, and repeatable command ledger:
- [`docs/qualification/terminal-123.md`](qualification/terminal-123.md)
- [`docs/qualification/terminal-123.json`](qualification/terminal-123.json)

## Measured Comparison (`darwin/arm64`, Isolated Headless Chrome CDP + Real Go `creack/pty`)

| Criterion | `ghostty-web@0.4.0` (MIT) | `@xterm/xterm@6.0.0` + `addon-fit@0.11.0` (MIT) |
| --- | --- | --- |
| Offline runtime payload | `1,104,963 B` (`681,918 B` ESM + `423,045 B` WASM) | `354,049 B` (`344,970 B` ESM + `1,967 B` fit + `7,112 B` CSS) (`3.12x` smaller) |
| Strict CSP (`script-src 'self'`) | **FAIL** (`WebAssembly.compile()` requires `'wasm-unsafe-eval'`) | **PASS** (zero CSP relaxation) |
| Cold init latency | `33.0 ms` (relaxed CSP only) | `26.3 ms` (`StrictCSP`) |
| Feature probe (alt-screen, bracketed paste, SGR mouse, TrueColor, CJK/ZWJ/emoji, OSC 8) | `5.8 ms` | `3.4 ms` |
| 2 MiB output flood throughput | `60.8 ms` (`32.90 MiB/s`) | `78.6 ms` (`25.45 MiB/s`) |
| JS Heap after 2 MiB flood | `7.05 MiB` (plus WASM memory) | `9.55 MiB` (bounded at `5,032` lines) |
| 20x resize burst | `102.6 ms` | `106.0 ms` |
| Key-to-frame / echo latency (60 Hz rAF) | `33.3 ms` p50 / `34.9 ms` p95 | `16.6 ms` p50 / `17.8 ms` p95 |
| Screen-reader accessibility tree | **No** (canvas-only, `2` DOM nodes, zero ARIA live tree) | **Yes** (`screenReaderMode: true`, `.xterm-accessibility`, `aria-live`, `89` DOM nodes) |
| Client-side VT/OSC/CSI/DCS mediation hooks | **No** (no parser hooks; `OSC8LinkProvider` calls `window.open()` unallowlisted) | **Yes** (`registerOscHandler`, `registerCsiHandler`, `registerDcsHandler`, `linkHandler`) |
| Malformed escape fuzz resilience | Pass | Pass |

## Real PTY Conformance Probes (`github.com/creack/pty`)

Verified against live macOS `creack/pty` sessions (`TERM=xterm-256color`, `COLORTERM=truecolor`, `GOMAXPROCS=2`, `internal/terminal/qual_123_test.go`):
- Real PTY echo round-trip (25 samples): `0.15 ms` p50 / `0.17 ms` p95; 10x `SIGWINCH` kernel `pty.Getsize` burst: `0.15 ms`; `720 KB` output flood bounded cleanly at `256 KiB` scrollback cap.
- `vim 9.1` (`-Nu NONE -n -c redraw! -c qa!`): alternate screen observed, `21.26 ms`, exit `0`.
- `tmux 3.8` (ephemeral isolated `-L` socket + verified `kill-server` cleanup): alternate screen observed, `49.36 ms`, exit `0`, zero orphan server.
- `codex-cli 0.180.0` (`--version`, `--help`): `15.95 ms`, exit `0`, zero provider spend. Live paid Codex API sessions are explicitly marked `NOT_RUN_NO_PROVIDER_SPEND`.
- Synthetic interactive TUI stress + `/bin/sh` + `git rev-parse` + `SIGINT` + CJK/ZWJ/emoji (`日本語_café_👨‍👩‍👧‍👦_🚀`) + 500-case malformed escape fuzz + PGID orphan reaping (`internal/terminal/terminal_test.go`, `internal/terminal/qual_123_test.go`).

## Security Mediation (Defense in Depth)

- **Server-side (`internal/terminal/escape_filter.go`, `internal/terminal/session.go`, `internal/server/workstation_handlers.go`)**: blocks OSC 52 across 7-bit/8-bit/UTF-8 C1 forms, enforces strict public `http:`/`https:` OSC 8 allowlist (blocking `file:`, `javascript:`, `data:`, `vbscript:`, control chars, credentials, loopback/local/metadata/obfuscated IPs), blocks OSC 6/7/9/21/50/777/1337 and title queries, blocks CSI XTWINOPS (`\x1b[...t`), blocks DCS/APC/PM/SOS (including `DCS tmux;` OSC 52 smuggling), bounds malformed floods cleanly without corrupting UTF-8, neutralizes bracketed-paste `\x1b[201~` breakouts on both `WriteInput` and WS `type: "paste"`, and sanitizes diagnostics (`SanitizeDiagnosticText`).
- **Client-side (`web/morphogenesis/terminal_surface.js`, `web/morphogenesis/workspace_shell.js`)**: enforces `screenReaderMode: true`, `allowProposedApi: false`, `linkHandler.allowNonHttpProtocols: false` with explicit gesture-gated `activateHyperlink`, registers fail-closed `registerOscHandler` (`52`, `8`, `6`, `7`, `9`, `21`, `50`, `777`, `1337`), `registerCsiHandler({ final: 't' })`, and `registerDcsHandler`, intercepts and sanitizes multi-line/breakout clipboard pastes with cancellable confirmation (`[data-terminal-paste-guard="true"]`, `0` PTY bytes written on cancel), and redacts terminal diagnostics (`sanitizeTerminalDiagnostic`).
