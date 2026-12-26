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

- Tracked significant codebase files: 439 across `.github/` (4), `README.md/` (1), `cmd/` (7), `desktop/` (1), `go.mod/` (1), `go.sum/` (1), `internal/` (324), `scripts/` (4), `tests/` (2), `web/` (94)
- Core modules: 0 | Workflows: 4 | Integration targets: 0
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `c6e5c720bdbd742e65b5c9b86e100c3206da94e64c2cdd27cef194122295fde1`
- Significant implementation surfaces: `.github/` (4 files), `README.md/` (1 files), `cmd/` (7 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (324 files), `scripts/` (4 files), `tests/` (2 files), `web/` (94 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->
