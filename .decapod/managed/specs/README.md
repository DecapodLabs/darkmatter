# Darkmatter Living Specs

Darkmatter connects Git history, architecture and local Decapod evidence. Start with the [walkthrough](../../../README.md) for a sample investigation.

## Spec Index

- [Intent](INTENT.md) describes the questions an engineer can answer at a selected revision.
- [Architecture](ARCHITECTURE.md) traces the path from loopback HTTP to the repository readers and the shared renderer.
- [Interfaces](INTERFACES.md) covers command options, coverage reports and inspection controls.
- [Semantics](SEMANTICS.md) defines the difference between an observed zero and incomplete evidence.
- [Security](SECURITY.md) describes source access, permission boundaries and temporary views.
- [Operations](OPERATIONS.md) covers local startup, release packaging and recovery.
- [Validation](VALIDATION.md) ties claims to tests and describes the limits of each check.

Maintain these documents alongside the code. Decapod refreshes the generated contracts and attestations below each authored section.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Tracked significant codebase files: 336 across `.github/` (1), `README.md/` (1), `cmd/` (2), `desktop/` (1), `examples/` (5), `go.mod/` (1), `go.sum/` (1), `internal/` (262), `tests/` (2), `web/` (60)
- Core modules: 0 | Workflows: 1 | Integration targets: 0
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `be161e224e9fad863c7e58613f96c8f7c39387e5fd1c6765c50f38828cc1757f`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (2 files), `desktop/` (1 files), `examples/` (5 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (262 files), `tests/` (2 files), `web/` (60 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->
