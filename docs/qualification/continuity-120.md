# Native Workspace Continuity & Post-Interruption Lifecycle Qualification (`DecapodLabs/darkmatter#120`)

- **Schema:** `darkmatter.workspace_continuity_qualification.v1`
- **Journal Schema:** `darkmatter.workspace_journal.v2` (with deterministic migration from `darkmatter.workspace_journal.v1`)
- **Generated At (UTC):** `2026-12-26T03:37:44Z`
- **Platform / Toolchain:** `darwin/arm64` (`go1.27.4`)
- **Default Transcript Retention Policy:** `none_default` (`persist_raw_transcripts: false`)
- **Synthetic `running` Emitted:** `false`
- **Implicit Command Re-Execution Blocked:** `true`
- **Machine-Readable Receipt:** [`docs/qualification/continuity-120.json`](continuity-120.json)

## Adversarial & Fault-Injection Qualification Matrix

| Scenario ID | Category | Verdict | Enforcement Surface | Measured Proof |
|---|---|---|---|---|
| `scen_1_atomic_checkpoint_crash` | `durability` | **PASS** | `internal/workstation/journal.go:Save (0600 temp->fsync->rename+dirsync+SHA-256)` | Simulated mid-save crash with truncated .journal-*.tmp preserved prior 0600 SHA-256 checkpoint (rev_atomic_good_1) intact with zero corruption. |
| `scen_2_corruption_checksum_schema_migration` | `integrity_and_schema` | **PASS** | `internal/workstation/journal.go:LoadAndReconcileWithOptions` | Tampered SHA-256 -> checksum_mismatch_recovered_clean; truncated JSON -> corrupted_recovered_clean; future v99 -> schema_unsupported_reset; legacy v1 migrated cleanly to v2 while rejecting secret fields and stripping SSRF/loopback/query-token URLs with zero panics. |
| `scen_3_offline_restart_detach_reattach_and_reboot` | `lifecycle_reconciliation` | **PASS** | `internal/workstation/journal.go:reconcileTerminalMeta/reconcilePersistedWorkloadMeta, internal/workstation/workload.go:osProcessInspector` | Air-gapped loopback server honestly distinguished detached_live, reattached_live_external (verified PID/PGID/lstart), process_exited, interrupted, unknown, recoverable_governed_task, and post-reboot killed_after_reboot with zero synthetic running states and implicit_rerun_blocked=true. |
| `scen_4_sleep_wake_and_ws_disconnect_reconnect` | `sleep_wake_and_transport` | **PASS** | `internal/server/workstation_handlers.go:handleJournal/handleTerminalWS, internal/workstation/journal.go:LoadAndReconcileWithOptions` | 4-hour sleep/wake jump detected clock_jump_detected=true (14400s); real TCP WebSocket abrupt disconnect preserved backend PTY, reconciled as detached_live, and reconnected with fresh single-use ticket replaying BEFORE_DISCONNECT scrollback + live AFTER_RECONNECT output. |
| `scen_5_revocation_and_account_switch_isolation` | `auth_and_user_isolation` | **PASS** | `internal/server/workstation_handlers.go:switchAccountSession/revokeSession/validateJournalPrincipalAndEpoch` | Account switch alice->bob rotated epoch, scrubbed alice caches, revoked alice token (401), blocked bob->alice read (403 principal_mismatch), returned clean empty scope for bob, rejected stale epoch header (401), and enforced session revoke (401). |
| `scen_6_same_basename_repo_isolation` | `canonical_identity` | **PASS** | `internal/server/workstation_handlers.go:resolveAndValidateJournalRepo/validateCanonicalRepoRoot, internal/workstation/journal.go:StorageKey` | Distinct canonical repos sharing basename 'app' (org-a/app vs org-b/app) stayed isolated (org-b/app returned empty), mismatched (repo_id, repo_root) returned 403, and unregistered rogue/app returned 403. |
| `scen_7_duplicate_out_of_order_events` | `idempotency` | **PASS** | `internal/workstation/journal.go:ApplyLifecycleEvent, internal/server/workstation_handlers.go:handleJournal(/reconcile)` | Monotonic seq=5 applied; duplicate event_id rejected (duplicate_event_id), out-of-order seq=3 rejected (stale_or_out_of_order_seq), and synthetic running events rejected fail-closed. |
| `scen_8_private_and_incognito_zero_disk_writes` | `privacy_modes` | **PASS** | `internal/workstation/journal.go:Save/LoadAndReconcileWithOptions, internal/server/workstation_handlers.go:handleWorkstationSession(/privacy)/handleJournal` | Incognito/private mode refused PUT with 403 (disk_bytes_written=0, 0 files created in journal dir), returned empty private_mode_ephemeral on GET without leaking standard journals, and scrubbed in-memory caches on close. |
| `scen_9_zero_transcripts_secrets_and_url_policy` | `privacy_and_zero_secret` | **PASS** | `internal/workstation/journal.go, internal/server/secret_redactor.go:RedactSecretText, internal/server/zero_secret_gate.go:ZeroSecretGate, internal/workstation/url_policy.go` | persist_raw_transcripts=true denied (403); custom canary blocked fail-closed (400); raw_transcript stripped (transcript_retention_policy=none_default); secrets/cookies/tokens scrubbed from disk & response; file/private-IP/loopback/query-token URLs dropped. |
| `scen_10_temporary_web_path_and_explicit_reset` | `ephemeral_and_reset` | **PASS** | `internal/workstation/journal.go:ResetScope, internal/server/workstation_handlers.go:handleJournal(/reset)` | #21 temporary_view returned 403 on PUT & GET with zero journal pollution; POST /api/v1/workstation/journal/reset cleared local journal to empty while .git/HEAD, .decapod/governance.json, and .decapod/memoria/note.md remained byte-for-byte untouched. |

## Honest Post-Interruption Lifecycle Taxonomy

| State | Semantics | Implicit Re-Execution |
|---|---|---|
| `reattached_live_external` | Verified live external session matching current `boot_id` + OS PID/PGID/`lstart` (or active attached session) | Blocked (`false`) |
| `detached_live` | Live backend PTY or verified surviving process group detached from UI (`0` subscribers) | Blocked (`false`) |
| `process_exited` | Process/session previously exited or terminated cleanly/non-zero | Blocked (`false`) |
| `unknown` | Unobserved or unverifiable process identity without proof of live execution | Blocked (`false`) |
| `interrupted` | Previously running session absent/vanished or PID recycled by unrelated process on same boot | Blocked (`false`) |
| `killed_after_reboot` | OS `boot_id` changed since checkpoint; zero signals sent, zero synthetic `running` | Blocked (`false`) |
| `recoverable_governed_task` | Decapod-governed task (`managed_agent_execution` + `task_id`) whose local PTY is absent; requires explicit task verification before resume | Blocked (`false`) |

## Honest Residual Unverified Items

- **`macos_gui_app_relaunch_and_native_sleep_wake_notification` (`UNVERIFIED_GUI_ONLY`):** Interactive macOS WindowServer relaunch and OS NSWorkspace.didWakeNotification delivery inside Darkmatter.app require a live GUI desktop session outside headless CI; all backend atomic checkpointing, boot_id reboot detection, sleep/wake clock-jump reconciliation, PID/PGID/lstart verification, TCP WebSocket reconnect, privacy mode zero-write, auth/repo isolation, and ES-module UI controls are verified automatically in Go and Node tests.

## Reproducibility

```bash
GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/workstation -run 'TestContinuity120|TestWorkspaceJournal'
DARKMATTER_WRITE_QUAL_120=1 GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/server -run 'TestContinuityQualificationSuite120'
node --test web/morphogenesis/workstation_shell.test.mjs web/darkmatter-ui.test.mjs
```
