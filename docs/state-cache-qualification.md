# Transient State Cache & Optional Valkey Qualification (`#126`)

## Decision

Darkmatter uses a **bounded in-process LRU + TTL cache (`internal/workstation/cache.go`)** paired with existing authoritative local SQLite / Decapod / Memoria stores and a bounded in-process `EphemeralEventBus`.

**Bundled or mandatory Valkey / Redis is disqualified for default local workstation installation.**

## Measured Justification

1. **Single-process architecture**: Darkmatter runs as a single pure-Go loopback server (`cmd/darkmatter`) serving the native `Darkmatter.app` host and browser workspace. Hot read paths (`internal/eval/workstation_baseline_test.go`) already meet all budgets without an external cache daemon:
   - 25k-event SQLite cold start: `30.66 ms` (budget `<= 150 ms`)
   - 25k-event snapshot p95: `31.98 ms` (budget `<= 100 ms`)
   - Keyset event page p95: `2.90 ms` (budget `<= 25 ms`)
   - 550-repo estate list p95: `6.23 ms` (budget `<= 600 ms`)
   - 4,000-repo stress estate list p95: `34.93 ms`
   - Steady-state Go idle heap: `3.67 MiB`, `0` goroutine leaks.
2. **Resource & security boundary**: Spawning a resident Valkey daemon on every developer workstation would add an extra background process, resident memory floor, socket/port attack surface, and crash/restart lifecycle without solving any measured single-host bottleneck.
3. **In-process contract (`internal/workstation/cache.go`)**:
   - Strict `MaxEntries` + `MaxBytes` eviction caps and TTL expiration.
   - Keys strictly scoped by `(principal_id, repo_id, key)` with immediate `InvalidatePrincipal` and `InvalidateRepo` on account switch or revocation (zero cross-principal secret leakage).
   - Cache flush or outage never blocks correctness; cached hints never confer governance authority or replace Decapod/SQLite receipts.
   - `EphemeralEventBus` drops oldest queued notifications for slow consumers with explicit drop counters rather than blocking producers.

## Future Opt-In Criteria

An optional local or shared Valkey adapter may only be introduced behind an explicit opt-in profile if measured multi-process workstation contention proves in-process caching insufficient, and only over private authenticated local IPC (Unix socket, zero externally listening default port, explicit `maxmemory` + `allkeys-lru` eviction, zero governance authority).
