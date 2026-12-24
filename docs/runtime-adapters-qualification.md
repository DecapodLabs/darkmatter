# Execution Runtime Adapters Qualification (`#127`)

## Inventory & Design Principles

Darkmatter reuses existing host, Decapod/Pincher OCI, and explicitly authorized remote execution paths rather than introducing a daemon-per-repository, per-session VM, local Kubernetes/etcd cluster, or unmaintained `rkt` runtime.

`internal/workstation/runtime_adapters.go` (`darkmatter.runtime_adapters.v1`) truthfully inventories three profiles:

1. **`host_process` (Trusted Local Human Shell)**:
   - Uses Go `github.com/creack/pty` + `Setsid` process groups + canonical repo/worktree scoping (`internal/terminal`).
   - Overhead: `<15 ms` spawn, zero VM tax, zero extra daemons.
   - Boundary: explicitly labeled `trusted_local_human_shell` (`grants_governed_proof: false`); never escalates read-only mode or mints Decapod proof.
2. **`oci_confined` (Managed Isolated Agents)**:
   - Reuses existing rootless `podman` or `docker` profiles governed by Decapod/Pincher with shared immutable layers, explicit mounts, CPU/memory limits, and network egress controls.
   - **macOS honesty**: On `darwin/arm64`, OCI containers require a Linux VM (Lima/Podman machine/Docker Desktop) because macOS does not provide native Linux namespaces. Darkmatter explicitly discloses `requires_linux_vm_on_macos: true` and accounts for VM startup and RAM overhead rather than claiming bare-metal Linux container costs.
3. **`authorized_remote_k8s` (Opt-In Remote Workload Adapter)**:
   - Reports `unsupported_unconfigured` unless explicitly configured and authorized via remote credentials.
   - `auto_cluster_provisioning: false`: Darkmatter never installs local Kubernetes or etcd to borrow desired-vs-observed reconciliation semantics (`internal/workstation/workload.go`).

## Fail-Closed Isolation Invariant

`EvaluateAdapterAdmission` guarantees `fallback_to_weaker_isolation: false`: if `oci_confined` or `authorized_remote_k8s` is requested and unavailable or denied, admission fails closed rather than silently falling back to an unconfined host process.
