# Terminal Emulator Qualification (`#123`)

## Decision

Darkmatter selects **`@xterm/xterm@6.0.0`** (`xterm.mjs` + `xterm.css`) paired with **`@xterm/addon-fit@0.11.0`** (`addon-fit.mjs`) as its default embedded terminal emulator, fronted by a pluggable `TerminalEmulatorAdapter` (`web/morphogenesis/terminal_surface.js`) and a server-side VT escape mediator (`internal/terminal/escape_filter.go`) over Go `github.com/creack/pty`.

`ghostty-web@0.4.0` (`libghostty-vt` compiled to WASM) was benchmarked head-to-head and **deferred** as the default embedded engine until it supports strict CSP without `'wasm-unsafe-eval'`, a screen-reader accessibility tree, and client-side OSC mediation hooks (or until a native macOS `libghostty` C/Metal framework is qualified for `DarkmatterApp.swift`).

## Measured Comparison (Apple M1 Max, macOS, Headless Chrome CDP + Real Go `creack/pty`)

| Criterion | `ghostty-web@0.4.0` (MIT) | `@xterm/xterm@6.0.0` + `addon-fit@0.11.0` (MIT) |
|---|---|---|
| Runtime payload size | `1,079 KB` (`666 KB` ESM + `413 KB` WASM) | `354 KB` (`345 KB` ESM + `2 KB` fit + `7 KB` CSS) |
| Strict CSP (`script-src 'self'`) | **FAIL** (`CompileError`: requires `'wasm-unsafe-eval'`) | **PASS** (zero CSP relaxation) |
| Cold init latency | `25.5 ms` | `20.9 ms` |
| Unicode / TrueColor / Alt-screen / Bracketed paste | `3.5 ms` | `3.3 ms` |
| 2 MB output flood throughput | `49.7 ms` | `135.3 ms` |
| JS Heap after 2 MB flood | `6.07 MB` | `20.07 MB` |
| 20x SIGWINCH resize burst | `72.0 ms` | `72.0 ms` |
| Key-to-paint p95 latency (60 Hz) | `16.8 ms` | `17.2 ms` |
| Screen-reader accessibility tree | **No** (canvas-only, zero ARIA live tree) | **Yes** (`screenReaderMode`, `.xterm-accessibility`) |
| Client-side OSC 52 / OSC 8 handler API | **No** (`parser.registerOscHandler` unavailable) | **Yes** (`parser.registerOscHandler(52/8)` verified) |
| Zero `innerHTML` / `localStorage` / `eval` hygiene | Pass | Pass |

## Real PTY Conformance Probes (`github.com/creack/pty`)

Verified against live macOS PTY sessions with `TERM=xterm-256color` and `COLORTERM=truecolor`:
- `darkmatter tui --fixture`: alternate screen (`CSI ?1049h`), SGR TrueColor, clean `q` exit (`366.7 ms`, exit `0`).
- `codex --help`: CSI color/formatting output (`31.7 ms`, exit `0`, zero live provider spend).
- `vim -Nu NONE -c q`: alternate screen entry/exit (`36.2 ms`, exit `0`).
- `/bin/sh` + `git rev-parse` + `stty size` + `SIGINT` + Unicode/CJK/emoji + 3,000-line output backpressure + PGID orphan reaping (`internal/terminal/terminal_test.go`).

## Security Mediation (Defense in Depth)

- **Server-side (`internal/terminal/escape_filter.go`)**: strips OSC 52 clipboard read/write escapes, strips OSC 8 hyperlinks with non-`https` or loopback/local targets (`javascript:`, `file:`, `data:`, `127.0.0.1`, `localhost`), strips OSC 7/1337 host side effects, and bounds malformed/unterminated escape sequences at `4096` bytes.
- **Client-side (`web/morphogenesis/terminal_surface.js`)**: registers fail-closed `parser.registerOscHandler(52)` and `parser.registerOscHandler(8)` handlers on `@xterm/xterm` and disables untrusted hyperlink auto-activation.
