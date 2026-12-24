# Execution Runtime Adapters & Cold-vs-Warm Layers Qualification (`#127`)

## Inventory & Live Capability Probing

Darkmatter reuses existing host, Decapod/Pincher OCI, and explicitly authorized remote execution paths rather than introducing a daemon-per-repository, per-session VM, local Kubernetes/etcd cluster, or unmaintained `rkt` runtime.

`internal/workstation/runtime_adapters.go` (`darkmatter.runtime_adapters.v1`) performs bounded live capability probes (`InventoryRuntimeAdapters()` / `InventoryRuntimeAdaptersWithProber()`) across three profiles:

1. **`host_process` (Trusted Local Human Shell / Local Worktree Baseline)**:
   - Uses Go `github.com/creack/pty` + `Setsid` process groups + canonical repo/worktree scoping (`internal/terminal`, `internal/workstation/execution_layers.go`).
   - Probe: `verified_live` (`rootless: true`, `requires_linux_vm_on_macos: false`, `auto_cluster_provisioning: false`).
   - Boundary: explicitly labeled `os_process_group_and_canonical_worktree_scope` (`grants_governed_proof: false`); never escalates read-only mode or mints Decapod proof.
2. **`oci_confined` (Managed Isolated Agents)**:
   - Reuses existing rootless `podman` or `docker` profiles governed by Decapod/Pincher with shared immutable image layers, explicit mounts, CPU/memory limits, and network egress controls.
   - Live probe executes bounded `podman/docker info --format '{{json .}}'` (`1500 ms` timeout) to distinguish `verified_live` from `binary_present_daemon_stopped` / `binary_absent` / `probe_timeout`, inspecting rootless mode and Linux VM provider.
   - **Honest macOS Linux VM accounting**: On `darwin/arm64`, OCI containers do NOT use native Linux namespaces; they execute inside a Linux VM (`podman_machine_linux_vm`, `docker_desktop_linux_vm`, `colima_lima_linux_vm`, `orbstack_linux_vm`, or `lima_linux_vm`). Darkmatter sets `requires_linux_vm_on_macos: true` and `linux_vm_accounted: true`, explicitly accounting for VM startup latency and guest RAM overhead separately from bare-metal Linux container execution. If the CLI binary is present but the daemon/VM is stopped, `available` is `false` and `status` is `unavailable` (never fabricated as `ready`).
3. **`authorized_remote_k8s` (Opt-In Remote Workload Adapter)**:
   - Opt-in only when `DARKMATTER_AUTHORIZED_REMOTE_K8S_CONTEXT` and explicit `DARKMATTER_AUTHORIZED_REMOTE_K8S_AUTHORIZED=true` are configured and bounded `kubectl --context <ctx> auth can-i create pods` returns `yes`.
   - `auto_cluster_provisioning: false`: Darkmatter never installs local Kubernetes or etcd to borrow desired-vs-observed reconciliation semantics (`internal/workstation/workload.go`).

## Content-Addressed Immutable Layers Without Authority Inheritance

`internal/workstation/execution_layers.go` (`darkmatter.execution_layer.v1`) implements content-addressed immutable baseline layers (`LayerSpec`) and per-attempt fresh mutable allocation (`ExecutionLayerManager.PrepareAttempt` / `CleanupAttempt`):

- **Pinned immutable baseline**: Each `LayerSpec` pins `base_revision`, sorted `tool_versions`, `ttl_seconds`, and a deterministic `sha256:` digest computed over the pinned metadata and read-only (`0444`/`0555`) committed Git tree contents.
- **Zero authority or state inheritance**: Warm layer reuse allocates a **fresh per-attempt mutable `git worktree`** (`git worktree add --detach`), a **fresh empty `MutableStateDir`**, and a **fresh `AttemptAuthorityScope`** (`AttemptTokenID`, `InheritedFromLayer: false`, `InheritedCredentials: false`, `InheritedConversation: false`, `InheritedMutableCustody: false`, `InheritedProcessState: false`).
- **Forbidden state guard**: Immutable layers and fresh worktrees explicitly strip/reject `.env*`, `*.pem`, `*.key`, `id_rsa`, `id_ed25519`, `cloud-account.json`, `credentials.json`, `conversations/`, `transcripts/`, `.decapod/data/`, `.decapod/workspaces/`, `.decapod/sessions/`, `.decapod/governance.json`, `*.pid`, and `*.sock`.
- **External effect target safety**: A copied filesystem does not prove isolation of external side effects. Non-disposable `ExternalEffectTargets` acquire exclusive per-attempt locks; concurrent attempts targeting the same non-disposable external resource fail closed with `ErrSharedExternalTargetConflict`. Explicitly disposable targets (`disposable:...`) remain isolated per attempt.

## Empirical Cold-vs-Warm Measurements (`darwin/arm64`)

Captured directly from `go test -v -count=1 ./internal/workstation -run TestColdVsWarmEmpiricalMeasurementHarness127` (`RunColdVsWarmBenchmark`, 3 real cold attempts + 3 real warm attempts on a disposable local Git repository with 18 committed source/fixture files, verified SHA-256 immutable layers, real `git worktree add --detach`, `git rev-parse HEAD` qualified action, and verified post-attempt cleanup):

| Metric | Cold Launch (Fresh Layer Build + Worktree) | Warm Launch (Verified Immutable Layer + Fresh Worktree) | Delta / Ratio |
|---|---:|---:|---:|
| Host platform | `darwin/arm64` | `darwin/arm64` | Native host (`0` Linux VM tax) |
| Mean launch latency (`launch_ms`) | `800.68 ms` | `57.92 ms` | `13.8x` faster (`-742.76 ms`) |
| Mean time to first qualified action (`ttfa_ms`) | `831.01 ms` | `87.01 ms` | `9.6x` faster (`-744.00 ms`) |
| Immutable layer disk footprint (`disk_layer_bytes`) | `33,514 B` | `33,514 B` (reused read-only) | Shared read-only baseline |
| Fresh mutable per-attempt delta (`disk_mutable_delta_bytes`) | `33,554 B` | `33,554 B` (fresh worktree) | Isolated mutable copy per attempt |
| Mean process CPU (`cpu_ms`) | `48.86 ms` | `5.82 ms` | `8.4x` lower CPU |
| Peak process RSS (`peak_rss_kb`) | `17,024 KiB` | `17,024 KiB` | Bounded single-process RSS |
| Post-attempt cleanup verified | `3/3` (`0` residual paths) | `3/3` (`0` residual paths) | Deterministic removal |

### Honest macOS Linux VM Accounting

The table above measures the native `host_process` + Git worktree immutable-layer baseline on `darwin/arm64` (`0 ms` VM boot tax, `0 MiB` guest VM RAM). When `oci_confined` is selected on macOS (`darwin/arm64`), container execution requires an already-running Linux VM (`Podman machine`, `Docker Desktop`, `Colima`, `OrbStack`, or `Lima`), adding host-managed VM boot latency (typically multi-second cold VM start when stopped) and resident Linux guest memory overhead. Darkmatter discloses `requires_linux_vm_on_macos: true` and `linux_vm_provider` directly on `GET /api/v1/workstation/runtime-adapters` and never implies native Linux namespaces exist on macOS.

## Negative-Control & Fail-Closed Qualification Matrix

All controls are verified automatically in `internal/workstation/runtime_adapters_test.go` and `internal/server/workstation_security_test.go`:

| Control | Expected Behavior | Verified Result |
|---|---|---|
| Denied isolation boundary (`oci_confined` or `authorized_remote_k8s` unavailable) | Fail closed (`ErrIsolationBoundaryDenied` / HTTP `403 isolation_boundary_denied`), `fallback_occurred: false`, zero downgrade to `host_process` | Passed (`TestRuntimeAdapterLiveProbesMacOSHonestyAndNoDowngrade127`, `TestExecutionLayersNegativeControlsIsolationAndCleanup127`, `TestWorkstationSecurityIsolation121`) |
| Stale cache / template (clock past `TTL`) | Reject warm reuse with `ErrLayerStale` | Passed |
| Changed base revision (`rev1 -> rev2` against pinned warm layer) | Reject warm reuse with `ErrLayerBaseRevisionMismatch` | Passed |
| Corrupted immutable layer digest (tampered file bytes) | Reject warm reuse with `ErrLayerCorrupted` | Passed |
| Forbidden state non-inheritance (`.env`, `.decapod/data/decapod.db`, `conversations/agent_chat.jsonl`) | Excluded from immutable layer and absent in fresh attempt worktree; fresh `AttemptTokenID` per attempt | Passed |
| Shared non-disposable external effect target contention | Refuse second concurrent attempt with `ErrSharedExternalTargetConflict` | Passed |
| Post-cancellation / authority revocation cleanup | Worktree removed, mutable temp state removed, external target lock released, authority revoked, `cleanup_verified: true`, zero residual paths | Passed |

## Explicitly Unsupported Profiles

- **Unmaintained `rkt` runtime**: Unsupported; not inventoried or invoked.
- **Local Kubernetes / etcd auto-provisioning (`minikube`, `kind`, `k3d`)**: Explicitly prohibited (`auto_cluster_provisioning: false`).
- **Daemon-per-repository or per-session dedicated VM spawning**: Explicitly prohibited; Darkmatter reuses host process groups or existing configured OCI/remote runtimes.
- **Silent isolation downgrade**: Unsupported by design (`fallback_to_weaker_isolation: false`).
- **Shared authority / credential cache across warm attempts**: Prohibited by design (`InheritedCredentials: false`, `InheritedFromLayer: false`).
