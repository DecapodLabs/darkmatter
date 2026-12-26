# Bounded In-Process Cache & Optional Local Valkey Qualification (`#126`)

## Executive Decision (ADR)

- **Adopted Default Architecture:** Bounded in-process hot cache (`workstation.BoundedCache`, LRU + TTL + SHA-256 payload integrity + revocation generation fencing), bounded in-process transient notification bus (`workstation.EphemeralEventBus`, bounded per-subscriber queues + subscriber ceiling + bounded stream retention ring), monotonic `workstation.TransientHintReconciler`, bounded LRU server projection caches (`sceneObservationCache`, `govTrajectoryObservationCache`), and existing authoritative local stores (`SQLite`, `Decapod`, `Memoria`) plus optional content-addressed gzip disk projection caching (`.decapod/data/darkmatter-cache` or OS user cache dir, strictly disabled in `--read-only`, `--fixture`, `--snapshot`, `-export-projection`, and remote-view modes).
- **Valkey / Redis Verdict for Default Local Workstation Installation:** **DISQUALIFIED (`DISQUALIFIED_FOR_DEFAULT_LOCAL_INSTALL`)**.
- **Optional Local Valkey Status:** **DEFERRED (`DEFERRED_BEHIND_MEASURED_MULTIPROCESS_TRIGGER`)**. Do not bundle, auto-start, or require Valkey/Redis until measured multi-process contention crosses the quantitative trigger thresholds below.

Machine-readable paired qualification receipt: [`docs/qualification/cache-and-events-126.json`](cache-and-events-126.json).

## Authority Separation Contract

Every cache, event bus, and hint reconciler surface enforces the following non-negotiable boundaries:

| Invariant | Value | Enforced In |
| --- | --- | --- |
| `cache_is_authoritative` | `false` | `workstation.CacheStats`, `server.SceneCacheStats`, `server.GovTrajectoryCacheStats`, `GET /api/v1/workstation/resources` |
| `cache_outage_blocks_correctness` | `false` | `BoundedCache.GetOrCompute`, `SetEnabled(false)` cold fallback, `sceneObservationCache.SetEnabled(false)` |
| `events_are_authoritative` | `false` | `workstation.EventBusStats`, `workstation.HintReconcilerStats`, SSE `WatermarkNotifier` |
| `delivery_guaranteed` | `false` | `EphemeralEventBus` drop-oldest queues + `EventsSince` `resyncRequired` + SSE `cursor_reset` |
| `no_duplicated_governance_store` | `true` | Authoritative state stays exclusively in SQLite / Decapod / Memoria |
| `zero_cross_principal_leakage` | `true` | Length-prefixed `(principal_id, repo_id, key)` scoping, empty-principal refusal, principal-scoped bus fan-out, immediate revocation eviction & generation fencing |

## Reproducible Commands

```bash
# 1. Run the #126 cache & event qualification suite and adverse controls:
GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/workstation -run 'TestCacheAndEventQualification|TestBoundedCacheAndEventBus126'

# 2. Regenerate docs/qualification/cache-and-events-126.json from a live run:
GOMAXPROCS=2 CGO_ENABLED=0 DARKMATTER_WRITE_QUAL_126=1 go test -v -count=1 ./internal/workstation -run 'TestCacheAndEventQualificationSuite126'

# 3. Run Go microbenchmarks with allocation telemetry:
GOMAXPROCS=2 CGO_ENABLED=0 go test -bench='126$' -benchmem -benchtime=500ms -run='^$' ./internal/workstation

# 4. Run end-to-end loopback server LRU, cold-recompute, and WatermarkNotifier SSE tests:
GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/server -run 'TestServerCacheLRU|TestServerResourcesAuthority|TestWorkstationResourcesTelemetry'
```

## Measured Baseline vs. Cache Performance (`darwin/arm64`, Apple M1 Max, `GOMAXPROCS=2`, `CGO_ENABLED=0`)

Measured against a synthetic local Decapod SQLite WAL repository (`400` tasks, `2,500` events, `synthetic_only: true`):

| Path | Samples | p50 | p95 | p99 | Throughput | Notes |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| `BoundedCache.Get` (warm hit, 2 KiB + SHA-256 verify + defensive copy) | 2,000 | `1.250 us` | `1.959 us` | `4.083 us` | `552,156 ops/s` | `BenchmarkBoundedCacheGet126-2`: `1,416 ns/op`, `2,088 B/op`, `3 allocs/op` |
| `BoundedCache.GetOrCompute` (warm cache-aside hit) | 500 | `0.500 us` | `0.833 us` | `1.250 us` | `1,657,457 ops/s` | `19,580x` faster than cold SQLite recompute p50 |
| `BoundedCache.Put` under eviction + TTL pressure (`max=64` / `128 KiB`) | 1,500 | `2.250 us` | `3.292 us` | `13.250 us` | `358,177 ops/s` | `1,436` LRU evictions, `32` TTL expirations, `1` oversized reject, `bytes_used == 131,072 <= max_bytes`; `BenchmarkBoundedCachePutEvict126-2`: `2,865 ns/op`, `4,343 B/op`, `6 allocs/op` |
| Authoritative SQLite cold recompute (`sqliteadapter.ReadSnapshot`) | 25 | `9.790 ms` | `10.644 ms` | `11.009 ms` | `102.3 ops/s` | Well inside `<= 100 ms` interactive budget even with caches flushed/disabled (`9.4x` headroom) |
| `EphemeralEventBus.Publish` multi-subscriber burst (`16` subs, `32` repos, `4` concurrent publishers) | 2,000 | `0.959 us` | `8.458 us` | `43.750 us` | `482,121 ops/s` | `26,016` slow-subscriber drops accounted, `1,968` retention evictions, `1` rejected over-cap subscriber, `0` goroutine leak; `BenchmarkEphemeralEventBusPublish126-2`: `640.5 ns/op`, `32 B/op`, `1 alloc/op` |

Whole-workstation scale context (`internal/eval/workstation_baseline_test.go`):
- 25k-event SQLite cold start: `30.66 ms` (budget `<= 150 ms`)
- 25k-event snapshot p95: `31.98 ms` (budget `<= 100 ms`)
- Keyset event page p95: `2.90 ms` (budget `<= 25 ms`)
- 550-repo estate list p95: `6.23 ms` (budget `<= 600 ms`)
- 4,000-repo stress estate list p95: `34.93 ms`

## Adverse Control Verification Matrix

| Adverse Control | Verdict | Measured Evidence |
| --- | --- | --- |
| **Dropped, duplicate, and out-of-order ephemeral events** | **PASS** | Dropped versions (`v1, v4, v6, v7, v9`), out-of-order (`v3, v2`), duplicate `EventID` and duplicate version, sequence gap (`seq 1 -> 7`), forged hint payload, and cross-principal hint (`principal_rejects: 1`). `TransientHintReconciler` never trusted forged payloads, rejected `2` stale/out-of-order hints and `2` duplicates, resynced authoritatively `3` times, and converged identically to SQLite `v10` (`digest: b64770630097f2e559c1d78a47b3b728`). |
| **Cold restart, explicit cache purge, cache outage, and payload corruption** | **PASS** | `Reclaim()` freed `1` entry / `632 B` cleanly; in-place payload bitflip was caught by SHA-256 verification (`corruptions_detected: 1`), evicted, and self-healed from SQLite; `SetEnabled(false)` recorded `outage_bypasses: 2` while recomputing exact authoritative state in `10.379 ms`; cold-restarted `EphemeralEventBus` signaled `resyncRequired: true` for stale client `afterSeq=42`; loopback `POST /api/v1/workstation/resources` flushed caches and subsequent `GET /api/scene/v1` recomputed identical semantic scene; stale SSE `Last-Event-ID` emitted `event: cursor_reset` with `resync_required: true`. |
| **Invalidation after revocation & cross-principal zero-leak isolation** | **PASS** | Length-prefixed key encoding defeated NUL-delimiter injection (`user\x00a` vs `user` + `a\x00repo`); empty `principalID` refused; `RevokePrincipal("user-a")` evicted cached entries immediately and blocked an in-flight pre-revocation `GetOrCompute` from repopulating cache (`inflight_stale_gen_rejects: 1`); `EphemeralEventBus.InvalidatePrincipal("user-a")` purged retained events (`1`) and closed revoked subscriber channels (`1`) while `user-b` remained unaffected and unscoped subscribers received zero principal-scoped events. |
| **Multi-subscriber / multi-repo burst pressure & bounded stream retention** | **PASS** | `16` subscribers (`8` fast, `8` intentionally stalled) + `4` concurrent publishers over `32` repos completed deadlock-free; 17th subscriber rejected fail-closed (`rejected_subscribers: 1`); queue depth stayed `<= 8`; bounded stream ring capped at `32` (`retention_evictions: 1968`) and signaled `overflow_resync: true`; `goroutine_delta == 0` after unsubscribe; `6` concurrent HTTP SSE subscribers converged identically to watermark `:m5` under rapid `BumpWatermark` burst with `0` leaked goroutines. |
| **Failing worker & authority separation (`#125` + `#126`)** | **PASS** | After `worker-v1` failed and `ReplaceWorker` advanced workload to `worker-v2` (generation `2`), `worker-v1` revocation + cache flush + cache outage (`SetEnabled(false)`) fenced stale post-failure worker events (`reason: stale_worker_generation`) while durable workload truth remained intact (`grants_authority: false`, `local_lease_authority_created: false`). |

## Architectural Decision Record: Why Local Valkey Is Disqualified by Default

1. **Zero measured single-host bottleneck:** Darkmatter runs as a single pure-Go loopback server (`cmd/darkmatter`) serving `Darkmatter.app` and browser tabs. In-process `BoundedCache` achieves `1.25 us` p50 (`552k ops/s`), `EphemeralEventBus` achieves `0.96 us` p50 (`482k ops/s`), and cold SQLite recompute achieves `9.79 ms` p50 (`10.64 ms` p95) against a `100 ms` interactive budget. Adding an external IPC hop to a local Valkey daemon (typically `50-200 us` per Unix-socket round-trip plus serialization) would *increase* hot-path latency while solving no single-process bottleneck.
2. **Lower resident footprint and failure surface:** A resident Valkey process adds an extra supervised daemon, baseline RSS footprint, crash/restart recovery loop, and local IPC/auth attack surface on every developer laptop. Existing content-addressed gzip disk projection caches (`.decapod/data/darkmatter-cache` or OS user cache dir) already handle cross-restart warming without any background service and stay strictly zero-write in `--read-only`, `--fixture`, `--snapshot`, and remote-view modes.
3. **Quantitative Re-Evaluation Trigger Thresholds for Optional Local Valkey:**
   An opt-in local Valkey adapter may only be reconsidered if ALL of the following are empirically measured in a reproducible benchmark:
   - `>= 4` concurrent independent Darkmatter server processes actively sharing the same local repository estate;
   - sustained cross-process cold recomputation p95 exceeds `100 ms` despite disk projection caching;
   - disk projection cache hit ratio drops below `75%` (`0.75`); and
   - a cross-process transient event fan-out bottleneck is proven in measurement.
4. **Mandatory Security & Architecture Preconditions If Ever Adopted:**
   - Strictly opt-in (never bundled or mandatory on default workstation install; zero cluster requirement).
   - Private authenticated local Unix domain socket (`0600`) with per-boot random AUTH token; zero externally listening default TCP port.
   - Explicit `maxmemory` cap, TTL, and `allkeys-lru` eviction enforced at startup.
   - Strict non-authoritative boundary (`cache_is_authoritative: false`, `cache_outage_blocks_correctness: false`, zero duplicated governance store, zero cross-principal secret/payload copying).

## Explicit `DEFERRED` / `UNVERIFIED` Items

| Item | Status | Explanation |
| --- | --- | --- |
| Live Valkey daemon IPC benchmark | `DEFERRED_NOT_ADOPTED` | Valkey is disqualified for default single-process workstation installation because bounded in-process caching + authoritative SQLite meets all latency, resource, and adverse-control budgets with wide headroom. Live Valkey IPC benchmarking is deferred unless the quantitative multi-process trigger thresholds above are ever reached. |
