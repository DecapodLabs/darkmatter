# Security Isolation Qualification Report (`DecapodLabs/darkmatter#121`)

- **Schema:** `darkmatter.security_isolation_qualification.v1`
- **Generated At (UTC):** `2026-12-26T02:02:41Z`
- **Platform / Toolchain:** `darwin/arm64` (`go1.27.4`)
- **Built Candidate Binary SHA-256 (`CGO_ENABLED=0`):** `d0e1d7f9e733d522f89ee4073040e5cb32b7829d9396b66769a62c062d482d99`
- **Live Loopback Transport Verified:** `true` (real compiled `darkmatter` subprocesses over TCP/HTTP/WebSocket)
- **UI-Only Enforcement:** `false` (every boundary enforced server-side / native-host-side)
- **macOS Swift Policy (`desktop/macos/test-security.sh`):** `PASS` — Verified via `bash desktop/macos/test-security.sh` (all SSRF/private/loopback/metadata/obfuscated IP, blocked scheme, popup gesture, redirect, and download preconditions passed) and `swiftc -typecheck desktop/macos/DarkmatterApp.swift`.

## Adversarial Negative-Control Matrix

| Control ID | Category | Verdict | Enforcement Surface | Measured Proof |
|---|---|---|---|---|
| `ctrl_loopback_bind_only` | `local_transport` | **PASS** | `cmd/darkmatter/main.go:isLoopbackAddr` | Real built binary refused 0.0.0.0:0, [::]:0, and 192.168.1.5:0 with exit code 2 (zero public sockets opened). |
| `ctrl_1_malicious_escapes_and_csp` | `terminal_and_document_isolation` | **PASS** | `internal/terminal/escape_filter.go, internal/terminal/session.go, internal/server/server.go:StrictCSP` | Live built binary served StrictCSP across UI/vendor assets, mediated OSC 52 / unsafe OSC 8 / CSI XTWINOPS / DCS tmux / bracketed paste breakout over real TCP WebSocket, and stripped DECAPOD_SESSION_PASSWORD from PTY env. |
| `ctrl_2_session_rotation_revocation_replay` | `session_custody` | **PASS** | `internal/server/workstation_handlers.go:rotateSession/revokeSession/validateTokenDetailed` | Session rotation incremented epoch 1->2, severed live epoch-1 TCP WebSocket, rejected rotated token (401), stale epoch cookie (401), pre-rotation WS ticket (401), and replayed revoked token after re-mint (401). |
| `ctrl_3_repo_profile_path_symlink_containment` | `filesystem_and_scope_isolation` | **PASS** | `internal/terminal/session.go:resolveScopedWorkdir, internal/server/workstation_handlers.go:validateCanonicalRepoRoot/enforceTerminalSessionScope, internal/server/server.go:hasUnsafeRequestPath` | Rejected unregistered repo (403), ../ traversal (400), symlink escape on terminal cwd and journal root (400/403), wrong user_id/repo session access (403), and raw encoded /%2e%2e/ traversal (400). |
| `ctrl_4_readonly_and_hosted_escalation_denied` | `privilege_separation` | **PASS** | `internal/server/server.go, internal/server/remote_view.go:isRemoteViewWorkstationOrTerminalRoute, internal/server/workstation_handlers.go` | Separate live --read-only and --remote-view-config binaries returned server-enforced 403 across PTY, workloads, journal, runtime-adapters, and resources enumeration (and 401 for revoked remote tokens). |
| `ctrl_5_csrf_dns_rebinding_and_ws_hijack` | `origin_and_csrf_hardening` | **PASS** | `internal/loopback/request.go:RequestRejection/StrictMutationRejection, internal/server/workstation_handlers.go:handleTerminalWS` | All 8 HTTP CSRF/DNS-rebinding vectors (Origin, null Origin, Referer, Sec-Fetch-Site, no-cors, attacker Host, lookalike Host, 0.0.0.0 Host) and cross-origin/missing-Origin WS upgrades returned 403. |
| `ctrl_6_url_schemes_ssrf_redirects_popups_downloads` | `browser_and_url_isolation` | **PASS** | `internal/workstation/url_policy.go, internal/server/workstation_handlers.go:handleBrowserEvaluateURL, desktop/macos/DarkmatterApp.swift:IsolatedBrowserPolicy, web/morphogenesis/browser_surface.js` | Live built binary denied all 16 adversarial URL/SSRF/redirect/popup/download probes server-side with 403 (covering file/javascript/data/blob, Darkmatter loopback, 127/8, ::1, 169.254.169.254, 10/8, 172.16/12, 192.168/16, .local, obfuscated IPs, non-gesture popups, attachment downloads). |
| `ctrl_7_human_shell_and_decapod_custody` | `governed_execution_custody` | **PASS** | `internal/terminal/session.go:verifyLocalDecapodCustody, internal/server/workstation_handlers.go` | Human shell labeled surface_class=human_shell, governed_proof_capable=false, authority_class=local_human_interactive; denied /claim-proof, proof flags, human->managed escalation, unclaimed tasks, and protected branch main (403); admitted verified claimed task on isolated branch. |
| `ctrl_8_secrets_out_of_logs_errors_telemetry` | `secret_redaction` | **PASS** | `internal/server/secret_redactor.go, internal/server/zero_secret_gate.go, cmd/darkmatter/main.go:ErrorLog` | Zero session tokens, synthetic Stripe/GitHub/Supabase/webhook keys, query ?token=, or canaries appeared in subprocess stdout/stderr logs, HTTP error payloads, or ZeroSecretGate-enforced /api/v1/workstation/resources. |
| `ctrl_9_cross_harness_130_isolation` | `cross_harness_observation_isolation` | **PASS** | `internal/server/cross_harness_handlers.go, internal/server/zero_secret_gate.go` | Hostile #130 Pincher observations (ANSI OSC 52, XSS tags, Supabase/Stripe/GitHub/webhook keys, ?token=, raw transcripts/prompts/CoT) scrubbed source-side behind ZeroSecretGate; external-origin denied (403); consent withdrawal (opt_in=false) returned zero cached external sessions with metadata-only defaults and zero authority. |

## Honest Residual Unverified Items

- **`macos_gui_wkwebview_interactive_runtime` (`UNVERIFIED_GUI_ONLY`):** Live WindowServer GUI interaction with native macOS WKWebView IsolatedBrowserManager tabs (live NSWindow rendering, real WKDownload interception, and OS clipboard isolation in GUI session) requires an interactive macOS desktop GUI session outside automated headless CI; Swift policy logic and typecheck are verified automatically via desktop/macos/test-security.sh and swiftc -typecheck.

## Reproducibility

```bash
bash desktop/macos/test-security.sh
DARKMATTER_WRITE_QUAL_121=1 DARKMATTER_QUAL_121_SWIFT_PASS=1 GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./cmd/darkmatter -run TestLiveBinarySecurityIsolationQualification121
```
