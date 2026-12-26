# Transient State Cache & Optional Valkey Qualification (`#126`)

## Decision

Darkmatter uses a **bounded in-process LRU + TTL + integrity-verified cache (`internal/workstation/cache.go`)** paired with bounded LRU server projection caches (`internal/server/hardening.go`), existing authoritative local SQLite / Decapod / Memoria stores, optional content-addressed disk projection caches (`internal/manifold/disk_cache.go`), a bounded in-process `EphemeralEventBus`, and monotonic `TransientHintReconciler`.

**Bundled or mandatory Valkey / Redis is disqualified for default local workstation installation (`DISQUALIFIED_FOR_DEFAULT_LOCAL_INSTALL`).** Optional local Valkey remains explicitly deferred behind quantitative multi-process re-evaluation thresholds.

Full repeatable qualification report and machine-readable measured receipts:
- [`docs/qualification/cache-and-events-126.md`](qualification/cache-and-events-126.md)
- [`docs/qualification/cache-and-events-126.json`](qualification/cache-and-events-126.json)

## Measured Justification

1. **Single-process architecture & measured headroom (`internal/workstation/cache_event_qual_126_test.go`, `internal/eval/workstation_baseline_test.go`)**: Darkmatter runs as a single pure-Go loopback server (`cmd/darkmatter`) serving `Darkmatter.app` and browser tabs. Both hot cache paths and cold authoritative SQLite recomputation clear all interactive budgets with wide margin:
   - `BoundedCache.Get` warm hit (2 KiB + SHA-256 verification + defensive copy): `1.25 us` p50 / `1.96 us` p95 (`552k ops/s`; `1,416 ns/op` in Go bench)
   - `BoundedCache.GetOrCompute` warm cache-aside hit: `0.50 us` p50 / `0.83 us` p95 (`19,580x` faster than cold SQLite recompute)
   - `BoundedCache.Put` under deterministic LRU + byte-cap + TTL pressure: `2.25 us` p50 / `3.29 us` p95 (`358k ops/s`; `bytes_used <= max_bytes` strictly preserved)
   - Authoritative SQLite cold recompute (`400` tasks / `2,500` events): `9.79 ms` p50 / `10.64 ms` p95 (budget `<= 100 ms`)
   - `EphemeralEventBus.Publish` multi-subscriber burst (`16` subs / `32` repos): `0.96 us` p50 / `8.46 us` p95 (`482k ops/s`, `0` goroutine leaks, truthful slow-consumer drops and bounded retention)
   - 25k-event SQLite cold start: `30.66 ms` (budget `<= 150 ms`); 25k-event snapshot p95: `31.98 ms` (budget `<= 100 ms`); keyset event page p95: `2.90 ms` (budget `<= 25 ms`); 550-repo estate list p95: `6.23 ms` (budget `<= 600 ms`); 4,000-repo stress estate list p95: `34.93 ms`.
2. **Resource & security boundary**: Spawning a resident Valkey daemon on every developer workstation would add an extra background process, resident memory floor, IPC serialization overhead, socket/auth attack surface, and crash/restart lifecycle without solving any measured single-host bottleneck.
3. **Hardened in-process contract (`internal/workstation/cache.go`, `internal/server/hardening.go`, `internal/server/workstation_handlers.go`)**:
   - Strict `MaxEntries` + `MaxBytes` + TTL expiration, SHA-256 payload corruption detection with automatic authoritative fallback, and explicit `cache_is_authoritative: false` / `cache_outage_blocks_correctness: false` / `no_duplicated_governance_store: true` invariants exposed on `GET /api/v1/workstation/resources`.
   - Collision-proof length-prefixed `(principal_id, repo_id, key)` scoping, empty-principal refusal, immediate `RevokePrincipal` / `InvalidatePrincipal` eviction, and per-principal generation fencing (`PutIfGeneration`) preventing in-flight pre-revocation writes from repopulating cache.
   - `EphemeralEventBus` enforces principal-scoped fan-out, subscriber ceiling, bounded stream retention ring (`EventsSince` signals `resyncRequired: true` on overflow/flush/cold restart/outage), and non-blocking drop-oldest queues with exact drop accounting.
   - `TransientHintReconciler` rejects dropped/duplicate/out-of-order hints and forged payloads, reconciling monotonically from authoritative SQLite / Decapod state without regressions.

## Future Opt-In Criteria (Valkey Re-Evaluation Trigger)

An optional local Valkey adapter may only be reconsidered behind an explicit opt-in profile if measured multi-process contention crosses all quantitative thresholds (`>= 4` concurrent independent Darkmatter processes sharing an estate, sustained cross-process cold recompute p95 `> 100 ms` with disk projection cache hit ratio `< 0.75`, and a proven cross-process fan-out bottleneck), and only over a private authenticated local Unix domain socket (`0600`, per-boot random AUTH token, zero externally listening default TCP port, explicit `maxmemory` + TTL + `allkeys-lru` eviction, zero cluster/mandatory service, zero governance authority, and zero cross-principal payload sharing).
