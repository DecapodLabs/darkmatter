# Terminal Emulator Qualification, Hardening & Engine ADR (`#123`)

## Executive Decision (ADR)

- **Selected Production Engine:** Vendored MIT **`@xterm/xterm@6.0.0`** (`web/vendor/xterm/xterm.mjs`, `web/vendor/xterm/xterm.css`) paired with **`@xterm/addon-fit@0.11.0`** (`web/vendor/xterm/addon-fit.mjs`), embedded offline via `web/embed.go` (zero runtime CDN dependencies) behind the pluggable `createTerminalSurfaceController` boundary (`web/morphogenesis/terminal_surface.js`).
- **PTY Backend Retained:** Pure-Go `github.com/creack/pty` (`CGO_ENABLED=0`) in `internal/terminal/session.go` with isolated POSIX process groups (`Setsid: true, Setctty: true`) for deterministic `-pgid` orphan reaping and a server-side UTF-8-aware VT escape & paste mediator (`internal/terminal/escape_filter.go`). **No Rust rewrite.**
- **Deferred Alternatives:**
  - **`ghostty-web@0.4.0` (`coder/ghostty-web`, MIT, `libghostty-vt` WASM):** **DEFERRED** (`DEFERRED_CSP_A11Y_AND_MEDIATION_GAPS`). Fails Darkmatter's `StrictCSP` (`script-src 'self'`) because `WebAssembly.compile()` requires `'wasm-unsafe-eval'`, ships a `3.12x` larger runtime payload (`1,104,963 B` vs `354,049 B`), lacks a screen-reader ARIA accessibility tree (`has_accessibility_tree: false`, `has_aria_live: false`, `2` DOM nodes), and exposes zero client-side VT/OSC/CSI/DCS mediation hooks while its built-in `OSC8LinkProvider` calls `window.open(s, "_blank", "noopener,noreferrer")` without a scheme or loopback allowlist.
  - **Native `libghostty-vt` / `libghostty` (C ABI / Metal / Zig):** **DEFERRED** (`DEFERRED_PACKAGING_AND_PARITY`). Integrating native C/Zig bindings into Darkmatter would either break the pure-Go `CGO_ENABLED=0` static server build contract or split macOS desktop terminal rendering into a platform-only Metal `NSView` that diverges from browser `/morphogenesis/` parity, and installed `Ghostty.app 1.4.0` does not ship a stable versioned Homebrew C framework ABI.

Machine-readable paired qualification receipt: [`docs/qualification/terminal-123.json`](terminal-123.json).

## Reproducible Commands

```bash
# 1. Run server-side escape mediation, 500-case fuzz resilience, and real creack/pty TUI qualification tests:
GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/terminal -run 'TestTerminal'

# 2. Regenerate docs/qualification/terminal-123.json from a live run on this machine:
GOMAXPROCS=2 CGO_ENABLED=0 DARKMATTER_WRITE_QUAL_123=1 go test -v -count=1 ./internal/terminal -run 'TestTerminalRealPTYQualificationSuite123|TestTerminalQualificationArtifactContract123'

# 3. Run authenticated loopback HTTP + WebSocket escape and bracketed-paste hardening proofs:
GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/server -run 'TestWorkstationSecurityIsolation121|TestWorkstationTerminalEscapeAndPasteHardening123'

# 4. Run Node/Web UI hardening, paste-cancellation, and 17-file shared-frontend conformance suites:
node --test web/morphogenesis/terminal_browser_surface.test.mjs web/morphogenesis/shared_release_conformance.test.mjs web/darkmatter-ui.test.mjs
```

## Head-to-Head Engine Comparison (`darwin/arm64`, Isolated Headless Chrome CDP)

Each engine was evaluated in a fresh isolated Headless Chrome process against both Darkmatter's production `StrictCSP` (`default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'self'`) and a relaxed CSP (`script-src 'self' 'wasm-unsafe-eval'`) to permit fair throughput/latency measurement of `ghostty-web@0.4.0`.

| Criterion | `ghostty-web@0.4.0` (MIT, WASM) | `@xterm/xterm@6.0.0` + `addon-fit@0.11.0` (MIT, Vendored) |
| --- | --- | --- |
| Offline runtime payload | `1,104,963 B` (`681,918 B` ESM + `423,045 B` WASM) | `354,049 B` (`344,970 B` ESM + `1,967 B` fit + `7,112 B` CSS) (`3.12x` smaller) |
| Darkmatter `StrictCSP` (`script-src 'self'`) | **FAIL** (`WebAssembly.compile()` blocked without `'wasm-unsafe-eval'`) | **PASS** (zero CSP relaxation) |
| Cold init latency | `33.0 ms` (relaxed CSP only) | `26.3 ms` (`StrictCSP`) / `26.4 ms` (relaxed CSP) |
| Feature probe (alt-screen, bracketed paste, SGR mouse, 24-bit TrueColor, CJK/ZWJ/emoji, OSC 8) | `5.8 ms` | `3.4 ms` |
| 2 MiB output flood throughput | `60.8 ms` (`32.90 MiB/s`) | `78.6 ms` (`25.45 MiB/s`, `StrictCSP`) / `76.2 ms` (`26.25 MiB/s`, relaxed) |
| JS Heap after 2 MiB flood (isolated process) | `7.05 MiB` (`+6.42 MiB` JS heap + WASM linear memory) | `9.55 MiB` (`+8.92 MiB`, bounded at `5,032` scrollback lines) |
| 20x resize burst | `102.6 ms` | `106.0 ms` (`StrictCSP`) / `107.7 ms` (relaxed) |
| Key-to-frame / echo latency (60 Hz rAF) | `33.3 ms` p50 / `34.9 ms` p95 | `16.6 ms` p50 / `17.8 ms` p95 (`StrictCSP`) |
| Screen-reader / ARIA accessibility tree | **No** (`has_accessibility_tree: false`, `has_aria_live: false`, `2` DOM nodes) | **Yes** (`screenReaderMode: true`, `.xterm-accessibility`, `aria-live`, `89` DOM nodes) |
| IME composition support | Yes (`compositionstart`) | Yes (`compositionstart`, `.composition-view`, `.xterm-helper-textarea`) |
| Client-side VT/OSC/CSI/DCS mediation hooks | **No** (`registerOscHandler`, `registerCsiHandler`, `registerDcsHandler`, `linkHandler` absent; `OSC8LinkProvider` calls `window.open()` unallowlisted) | **Yes** (all 4 hooks verified + `linkHandler.allowNonHttpProtocols: false`) |
| Malformed / fuzzed escape resilience | Pass (`focus_retained_after_fuzz: true`) | Pass (`focus_retained_after_fuzz: true`) |
| Zero `innerHTML` / `eval` / `localStorage` | Pass | Pass |

## Real Go `creack/pty` & Interactive TUI Conformance (`darwin/arm64`, `GOMAXPROCS=2`)

Measured with `TERM=xterm-256color`, `COLORTERM=truecolor`, UTF-8 locale defaults, and server-side `EscapeSanitizer` active on every stream:

| Workload / Real TUI Probe | Status | Measured Result | Notes |
| --- | --- | --- | --- |
| Real `creack/pty` echo round-trip (25 samples) | **PASS** | `0.15 ms` p50 / `0.17 ms` p95 / `0.17 ms` p99 (`0.13-0.18 ms`) | Live `/bin/sh -i` over `github.com/creack/pty` |
| 10x `SIGWINCH` resize burst (`pty.Getsize` verified) | **PASS** | `0.15 ms` total | Every kernel `ioctl` winsize matched requested `(cols, rows)` |
| Large output backpressure & bounded scrollback (`720,101 B`) | **PASS** | `87.43 ms` (`7.85 MiB/s`), `scrollback_observed_bytes == 262,144` | Strictly capped at `256 KiB` ring buffer, zero deadlock |
| Synthetic interactive TUI stress (`/bin/sh` over `creack/pty`) | **PASS** | `9.82 ms`, exit `0` | Alt-screen (`?1049h`/`l`), bracketed paste (`?2004h`/`l`), SGR mouse (`?1000h`/`1006h`), 24-bit TrueColor, CJK/ZWJ/emoji (`日本語_café_👨‍👩‍👧‍👦_🚀`), live attack stripping |
| Real `vim` (`VIM - Vi IMproved 9.1`) | **PASS** | `21.26 ms`, exit `0`, `alt_screen_observed: true` | `vim -Nu NONE -n -c redraw! -c qa!` over real `creack/pty` |
| Real `tmux` (`tmux 3.8`) | **PASS** | `49.36 ms`, exit `0`, `alt_screen_observed: true` | Isolated socket `-L <ephemeral> -f /dev/null`, verified `kill-server` zero-orphan cleanup |
| Real `codex` CLI non-spending probe (`codex-cli 0.180.0`) | **PASS** | `15.95 ms`, exit `0`, `zero_provider_spend: true` | `codex --version` and `codex --help` over real `creack/pty`; zero API requests |
| Live paid Codex LLM interactive session | `NOT_RUN_NO_PROVIDER_SPEND` | `$0` spend | Explicitly skipped per zero-unfunded-provider-spend boundary; never fabricated |

## Defense-in-Depth Hardening & Adverse Control Matrix

Every privileged escape and paste boundary is enforced on **both** the Go server (`internal/terminal/escape_filter.go`, `internal/terminal/session.go`, `internal/server/workstation_handlers.go`) and the embedded web surface (`web/morphogenesis/terminal_surface.js`, `web/morphogenesis/workspace_shell.js`):

| Adverse Control | Verdict | Enforced Boundary |
| --- | --- | --- |
| **OSC 52 clipboard read/write exfiltration** | **PASS** | Blocked server-side across 7-bit BEL, 7-bit ST, 8-bit C1 (`0x9D`), UTF-8 C1 (`0xC2 0x9D`), and 1-byte chunk splits (`blocked_osc52`), plus blocked client-side via `parser.registerOscHandler(52)`. |
| **OSC 8 hyperlink strict allowlist & explicit activation** | **PASS** | Strict `http:` / `https:` allowlist only; blocks `file:`, `javascript:`, `data:`, `vbscript:`, `mailto:`, control characters, userinfo (`user:pass@`), `localhost`, `127.0.0.0/8`, `::1`, `0.0.0.0`, `169.254.0.0/16`, `.local`, obfuscated decimal/hex/octal IPs, and oversized/malformed URIs on both server and client. Client enforces `linkHandler.allowNonHttpProtocols: false` and requires an explicit user gesture (`activateHyperlink`). |
| **Privileged OSC 6/7/9/21/50/777/1337, CSI XTWINOPS & DCS/APC/PM/SOS** | **PASS** | Server strips file/cwd/notification/font/title-query OSCs (`blocked_unsafe_osc`), CSI XTWINOPS (`\x1b[...t` window resize/move/size/title reporting, `blocked_xtwinops`), and DCS/APC/PM/SOS control strings including `DCS tmux;` OSC 52 passthrough smuggling (`blocked_control_strings`), while keeping valid multi-byte UTF-8 (`日本語`, `🚀`, `👨‍👩‍👧‍👦`, `·`, `©`) byte-exact. Client mirrors OSC/CSI/DCS blocks on `@xterm/xterm`. |
| **Bracketed paste breakout & cancellable multi-line paste** | **PASS** | Server (`SanitizeBracketedPasteInput`, `WritePaste`, WS `type: "paste"`) and client (`sanitizeBracketedPastePayload`) strip embedded `\x1b[201~`, `\x1b[200~`, `\x9b201~`, and dangerous C0/C1 controls while preserving normal interactive keystrokes (`Ctrl+C`, `ESC`, arrows, SGR mouse). Multi-line, breakout-bearing, control-bearing, or `> 4096 B` pastes require explicit user confirmation (`confirmPendingPaste`) or clean cancellation (`cancelPendingPaste`, `0` PTY bytes written, terminal focus restored), surfaced via an XSS-safe confirmation bar (`[data-terminal-paste-guard="true"]`). |
| **Malformed escape fuzzing & diagnostic sanitization** | **PASS** | `500` deterministic malformed/truncated/split-chunk fuzz cases recover cleanly (`0` panics, `0` focus locks, `0` leaked blocked sequences). `SanitizeDiagnosticText` / `sanitizeTerminalDiagnostic` strip raw ANSI/OSC/CSI/DCS/C1 controls and redact bearer/API/token patterns before emitting session titles, exit reasons, HTTP errors, or terminal banners. |

## Fallback & Re-Evaluation Criteria

Re-evaluate `ghostty-web` or native `libghostty-vt` behind `terminal_surface.js` only if **any** of the following triggers is met with new empirical measurements:
1. **`ghostty-web` security + accessibility parity:** Ships strict CSP compatibility without requiring `'wasm-unsafe-eval'` (or Darkmatter explicitly approves an isolated WASM boundary), provides a screen-reader ARIA accessibility tree, and exposes client-side OSC/CSI/DCS/hyperlink mediation hooks.
2. **Measured production bottleneck on `@xterm/xterm@6.0.0`:** Real engineering sessions exceed `@xterm/xterm@6.0.0` throughput (`> 25 MiB/s` measured) or 60 Hz frame pacing (`16.6 ms` p50 / `17.8 ms` p95 measured).
3. **Stable native `libghostty` ABI:** Upstream publishes a versioned, signed C/XCFramework ABI compatible with macOS packaging without breaking pure-Go `CGO_ENABLED=0` browser `/morphogenesis/` fallback parity.

## Honest Residual `NOT_RUN` / `UNVERIFIED` Items

| Item | Status | Explanation |
| --- | --- | --- |
| Live paid Codex interactive agent session | `NOT_RUN_NO_PROVIDER_SPEND` | Intentionally skipped to maintain `$0` unfunded LLM API spend. Real local `codex-cli 0.180.0` (`--version`, `--help`) was verified over real `creack/pty` alongside real `vim 9.1`, real `tmux 3.8`, and synthetic interactive TUI stress workloads. |
| Physical-machine VoiceOver screen-reader audio pass | `UNVERIFIED_MANUAL_AT` | Automated DOM verification confirms `@xterm/xterm@6.0.0` renders `screenReaderMode: true`, `.xterm-accessibility`, `aria-live`, and labeled `<textarea>` input (`89` DOM nodes vs `ghostty-web`'s `2` canvas-only nodes); live macOS VoiceOver auditory navigation remains a manual accessibility check. |
