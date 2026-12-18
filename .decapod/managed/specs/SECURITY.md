# Security

## Threat Model

Opening an untrusted repository can expose source, paths and private work records. Treat repository text as data. The loopback server checks request origin through `internal/loopback`. Keep local action controls disabled during read-only inspection.

## Native project selection

Only a main-frame message from the exact loopback origin may request the Mac folder picker. The native panel supplies the folder after confirmation. Cancellation leaves the preference unchanged. The launcher keeps the previous value locally when replacing a selection and never returns either path to the web bridge. The preference affects discovery on a later launch without changing the running investigation.

## Authentication

Local viewing requires no service login. A shared locator identifies a view.

## Authorization

Receiving a locator grants no access to files, service data or agent actions. Recheck permissions before resolving an external source.

## Investigation boundaries

Use literal pathspecs for history and follow operations. On return from All Workspaces, re-read repository access and carry view locators only when identity, scope and the observed revision still agree. A prior decision card is never evidence for the new observation.

An inventory with a missing selected tree, an out-of-order path or an invalid cursor cannot extend scope for a source read. Static targets outside the preview must still occur in the eligible committed path set.

## Data Classification

Keep credentials, session files, local databases and private proofs outside Git. In temporary views the role menu, Amnion and programmatic link API must withhold links containing repository identity, revision or focus. Verify this behavior after switching repositories with a menu open.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Security/policy/auth surfaces (13): `internal/delivery/policy.go`, `internal/eval/comprehension_eval.go`, `internal/eval/comprehension_eval_test.go`, `internal/eval/comprehension_test.go`, `internal/eval/human_study_protocol.go`, `internal/eval/human_study_protocol_test.go`, `internal/eval/release_gate.go`, `internal/eval/release_gate_test.go`, `internal/eval/scale_budget.go`, `internal/eval/scale_budget_test.go`, `internal/lenses/security.go`, `internal/scene/comprehension_eval_test.go`, `internal/server/security_hardening_test.go`
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `7e77cedab598b33726b3647264da7d99b764e6b6f796a7e208bcf146268560a9`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (2 files), `desktop/` (1 files), `examples/` (5 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (262 files), `tests/` (2 files), `web/` (60 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->
