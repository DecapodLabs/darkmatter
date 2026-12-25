# Boot-to-Work Daily-Driver Qualification (`#128`)

## Scope and Authority Boundary

This qualification report records reproducible, synthetic-only automated verification of Darkmatter's end-to-end boot-to-work daily-driver journey (`#128`) reconciled with cross-harness execution inspection (`#130`), Homebrew native packaging parity (`#112`), and source product documentation (`#98`) on Apple silicon macOS (`darwin/arm64`).

> **Automated Proof vs. Human Daily-Use Separation:** Every measurement below is produced by automated qualification against synthetic local Git+Decapod repositories (`synthetic_only: true`, `live_payment_triggered: false`). This artifact **does not** claim human daily-use sign-off or founder adoption (`founder_adoption_claimed: false`). Human daily-use friction and interactive WindowServer/DMG click-through remain explicitly tracked as `UNVERIFIED` below.

## Reproducible Commands

```bash
# 1. Run standalone boot-to-work qualification against the current source candidate:
node tests/engineering/daily-driver-qualify.mjs --mode quick

# 2. Run the exact same qualification against the installed Homebrew native package:
node tests/engineering/daily-driver-qualify.mjs --bin /opt/homebrew/bin/darkmatter --target installed_homebrew

# 3. Run the canonical Go, UI, and qualification helper test suites:
go test -p=1 -count=1 ./...
node --test web/darkmatter-ui.test.mjs tests/engineering/daily-driver-qualify.test.mjs

# 4. Verify native macOS Swift isolation and Homebrew update rules:
bash desktop/macos/test-security.sh
bash desktop/macos/test-updates.sh
```

Machine-readable paired qualification receipt: [`docs/qualification/daily-driver-128.json`](daily-driver-128.json).

## Root-Cause Defect Uncovered & Remediated During Qualification

- **Silent field loss on canonical snake_case `pincher-observations.json` (`internal/server/cross_harness_handlers.go`):** `CrossHarnessRawSession` and `CrossHarnessRawSpan` previously omitted `json:"snake_case,omitempty"` struct tags. When `readPincherObservationsReadOnly` decoded canonical snake_case Pincher observation JSON on disk, multi-word keys (`session_id`, `task_id`, `observed_revision`, `cost_basis`, `raw_conversation`, `hidden_reasoning`, `span_id`, `parent_span_id`, `duration_ms`, `input_tokens`, `cost_usd`, `proof_ref`, `raw_prompt`) were silently dropped. Added canonical snake_case tags and backwards-compatible `UnmarshalJSON` decoders plus regression coverage (`TestCrossHarnessLocalPincherSnakeCaseJSONAndUnknownCostRedaction`).

## Side-by-Side Qualification Results (Apple silicon `darwin/arm64`, 10 CPUs)

| Dimension | Installed Homebrew `v5.3.0` (`/opt/homebrew/bin/darkmatter`) | Built Source Candidate (from `5bb1527` + `#128` fix) |
| --- | --- | --- |
| Binary SHA-256 / Size | `d1d071c7...` (`69.9 MB`, bundled) | `facc5323...` (`37.31 MB`, unbundled dev build) |
| Bundled Component Provenance (`#112`) | `amnion=0.4.1`, `decapod=0.201.2`, `pincher=0.5.0` (all SHA-256 verified, `manifest=b7fb8cfa...`, MIT notices verified) | Unbundled dev build (release archive built via `scripts/build-release.sh`) |
| `Darkmatter.app` Codesign & Info.plist | **PASS** (`codesign --verify --deep --strict`, mic + speech usage descriptions present) | N/A (unbundled dev binary) |
| Swift `test-security.sh` & `test-updates.sh` | **PASS** / **PASS** | **PASS** / **PASS** |
| Offline Zero-GUI CLI & TUI (`query`, `tui --once`, `--export-projection`) | **PASS** (`870.32 ms`, `checkout_unchanged: true`, `gui_launched: false`) | **PASS** (`812.81 ms`, `checkout_unchanged: true`, `gui_launched: false`) |
| Loopback Boot (`--repo --no-open`) & Diff/Briefing Drill-Down | **PASS** (`844.59 ms` bundled extract+listen, diff `200`, briefing `200`) | **PASS** (`13.55 ms` listen, diff `200`, briefing `200`) |
| Headless Chrome Interactive (`1440x900`) | **PASS** (`cold: 133.61 ms`, `idle_2s: 0.0 Hz`, palette `7.6 ms / 14 items`, live `@xterm/xterm` PTY, isolated browser dock, `0` page errors) | **PASS** (`cold: 148.5 ms`, `idle_2s: 0.0 Hz`, palette `8.1 ms / 14 items`, live `@xterm/xterm` PTY, isolated browser dock, `0` page errors) |
| Cross-Harness (`#130`) Opt-In, Unknown Cost, Redacted Ref, Zero Secret Gate | `opt_in` off=`1` / on=`4`, `secret_gate=enforced`, `0` leaks, `dm-ref:v1:...` valid; **DIVERGENCE:** `snake_case_pincher_decoded: false` (fixed in source candidate) | **PASS** (`opt_in` off=`1` / on=`4`, `secret_gate=enforced`, `0` leaks, `snake_case_pincher_decoded: true`, `unknown_cost_stays_null: true`, `revision_mismatch_blocked: true`) |
| Darkmatter Pro Commercial Handoff (Zero Live Payments) | **DIVERGENCE:** returns legacy `https://decapodlabs.ai/signup/` (pre-PR `#149` release) | **PASS** (`https://decapodlabs.ai/darkmatter/?intent=onboard&purchase_contract=darkmatter_pro&source=desktop`, `live_payment_triggered: false`) |
| Process Tree, Resource Footprint & `SIGTERM` Cleanup | **PASS** (`2` procs, `183.2 MB` RSS, `13` FDs, `9` goroutines, exit `0`, `zero_leaked_child_processes: true`, `zero_orphan_sockets: true`) | **PASS** (`2` procs, `45.11 MB` RSS, `13` FDs, `9` goroutines, `8.51 MB` heap, exit `0`, `zero_leaked_child_processes: true`, `zero_orphan_sockets: true`) |
| Restart Continuity & Stale Token Denial | **PASS** (stale token `401`, journal restored `interrupted`, `implicit_rerun_blocked: true`, query secret stripped) | **PASS** (stale token `401`, journal restored `interrupted`, `implicit_rerun_blocked: true`, query secret stripped) |
| Offline / Air-Gap / Expired / Revoked Scope Denial & Recovery | **PASS** (`read_only: 403`, `air_gap_cloud: 403`, `air_gap_snap: 200`, `missing/expired/revoked: 401`, `wrong_repo: 403`, `remote_workstation: 405/404`, `recovery: 200`, `0` raw audit leaks) | **PASS** (`read_only: 403`, `air_gap_cloud: 403`, `air_gap_snap: 200`, `missing/expired/revoked: 401`, `wrong_repo: 403`, `remote_workstation: 405/404`, `recovery: 200`, `0` raw audit leaks) |

## Explicit `UNVERIFIED` / `BLOCKED` Items

| Item | Status | Explanation |
| --- | --- | --- |
| Sustained human daily-driver session & founder adoption | `UNVERIFIED` | Requires real human engineering use and separately recorded daily-use friction; automated synthetic qualification never establishes founder adoption. |
| Interactive macOS WindowServer / notarized DMG click-through & live dictation | `UNVERIFIED` | Automated headless runs verify `Darkmatter.app` codesign, `Info.plist`, Swift policy tests, and loopback server + Chrome UI; interactive GUI window launch, audio hardware dictation, and live Homebrew relaunch require an interactive macOS desktop session. |
| Next packaged Homebrew release (`v5.3.1+`) carrying `#149` Pro handoff & `#128` snake_case Pincher fix | `PENDING_RELEASE` | Verified on built source candidate; installed Homebrew `v5.3.0` predates both changes until the next release is packaged and published. |
| Pincher embedded Decapod diamond parity (`pincher 0.5.0` embeds `decapod 0.185.0` vs bundled `decapod 0.201.2`) | `BLOCKED_UPSTREAM` | Tracked explicitly by `scripts/check-runtime-freshness.sh` until a newer upstream Pincher release aligns with Decapod `0.201.2`. |
