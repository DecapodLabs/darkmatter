# Whole-Workstation Startup, Idle, Latency & Scale Budget Qualification (`#118`)

- **Schema:** `darkmatter.performance_budget_qualification.v1`
- **Generated At (UTC):** `2026-12-26T04:35:44.567Z`
- **Candidate Revision:** `e2f6cbcb38d29d1c3cca1246663da44502f4fc4e`
- **Compiled Binary (`CGO_ENABLED=0`, `GOMAXPROCS=2`):** SHA-256 `6536f14cb54460c6d2865d6aa0427bd521f71e715b6032725424727c32f433ca` (`38.08 MB`, built in `9303.9 ms`)
- **Platform:** `darwin/arm64` (`Apple M1 Max`, `10` CPUs, `64 GiB` RAM)
- **Toolchains:** `go version go1.27.4 darwin/arm64` | Node `v24.18.0` | `Google Chrome 159.0.8154.113`
- **Host Load During Run:** `23.33 / 32.38 / 32.71` (`host_idle: false`) - Host was non-idle during measurement (1m/5m/15m load averages 23.33 / 32.38 / 32.71 on 10 CPUs); timings reflect live shared-host contention with GOMAXPROCS=2.
- **Fixture Seed:** `11801` (`synthetic_only: true`, `real_built_binary: true`, `real_headless_chrome_cdp: true`, `simulated_rendering_only: false`)
- **Machine-Readable Paired Receipt:** [`docs/qualification/performance-budget-118.json`](performance-budget-118.json)

## Non-Negotiable Architecture & Security Invariants

| Invariant | Value |
| --- | --- |
| `telemetry_upload` | `false` |
| `resident_collector_spawned` | `false` |
| `duplicate_cache_created` | `false` |
| `proof_status_altered_under_backpressure` | `false` |
| `privilege_altered_under_backpressure` | `false` |
| `security_isolation_altered_under_backpressure` | `false` |
| `no_fabricated_zeros` | `true` |
| `no_extrapolated_capacity` | `true` |
| `shared_frontend_allowlist_untouched` | `true` |

## Budget Evaluation Matrix (Zero Relaxed Ceilings, Zero Hidden Misses)

| Budget ID | Metric | Measured | Target | Verdict |
| --- | --- | ---: | ---: | --- |
| `server_cold_listen_1_repo` | Compiled binary --repo listen latency (1 repo, 25k events) | `22.2 ms` | `<= 150 ms` | **PASS** |
| `chrome_cold_usable` | Real Headless Chrome cold launch to interactive (1440x900) | `197.74 ms` | `<= 1500 ms` | **PASS** |
| `chrome_warm_return` | Real Headless Chrome warm return reload to interactive | `143.83 ms` | `<= 500 ms` | **PASS** |
| `input_to_paint_p95` | Real CDP keyboard input-to-paint p95 (double rAF) | `33.5 ms` | `<= 50 ms` | **PASS** |
| `cached_ui_nav_p95` | Real CDP representation navigation p95 | `33.5 ms` | `<= 100 ms` | **PASS** |
| `frame_latency_60hz_p95` | Real CDP active rAF frame delta p95 (60Hz ceiling = 16.67ms) | `16.7 ms` | `<= 16.67 ms` | **MISSED_BUDGET** |
| `idle_raf_hz` | Idle steady-state requestAnimationFrame rate (2s window) | `0 Hz` | `<= 2 Hz` | **PASS** |
| `snapshot_25k_p95` | GET /api/v1/snapshot (25,000 events SQLite WAL) p95 | `413.76 ms` | `<= 100 ms` | **MISSED_BUDGET** |
| `event_page_25k_p95` | GET /api/v1/events/page?limit=100 (25k events) p95 | `9.76 ms` | `<= 25 ms` | **PASS** |
| `idle_heap_mib` | Steady-state idle Go HeapAlloc (1 repo, 25k events) | `41.2 MiB` | `<= 64 MiB` | **PASS** |
| `idle_rss_mib` | Steady-state idle server RSS (1 repo, 25k events) | `131.2 MiB` | `<= 256 MiB` | **PASS** |
| `idle_open_fds` | Steady-state idle server open file descriptors | `10 fds` | `<= 64 fds` | **PASS** |
| `horizon_550_repos_warm_p95` | GET /api/v1/repositories warm (550 real SQLite repos) p95 | `160.8 ms` | `<= 600 ms` | **PASS** |
| `horizon_4000_repos_warm_p95` | GET /api/v1/repositories warm (4,000 real SQLite repos) p95 | `1290.27 ms` | `<= 2400 ms` | **PASS** |
| `cross_harness_25k_warm_p95` | GET /api/v1/sessions/cross-harness?opt_in=true (25k spans, limit=60) p95 | `279.07 ms` | `<= 480 ms` | **PASS** |

## Staged Capacity Envelope (`1` / `10` / `550` / `4,000` Real SQLite Repositories + `25,000` Events)

| Stage | Repos | Events | Cold Scan+Listen | Warm `/repositories` p50 / p95 / p99 | Hot 25k `/snapshot` p95 | Idle RSS | Idle Go Heap | Goroutines | Open FDs | Equiv | Status |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| `stage_1_single_repo_25k_events` | 1 | 25000 | `22.2 ms` | `10.09` / `57.38` / `57.38 ms` | `413.76 ms` | `131.2 MiB` | `41.2 MiB` | `6` | `10` | `true` | **PASS** |
| `stage_2_team_10_repos_25k_hot` | 10 | 25000 | `30.24 ms` | `12.37` / `19.35` / `19.35 ms` | `252.62 ms` | `197.91 MiB` | `28.98 MiB` | `30` | `35` | `true` | **PASS** |
| `stage_3_estate_550_repos_25k_hot` | 550 | 25000 | `727.56 ms` | `135.8` / `160.8` / `160.8 ms` | `389.04 ms` | `58.25 MiB` | `10.65 MiB` | `7` | `12` | `true` | **PASS** |
| `stage_4_stress_4000_repos_25k_hot` | 4000 | 25000 | `4980.55 ms` | `851.99` / `1290.27` / `1290.27 ms` | `1316.98 ms` | `75.75 MiB` | `14.32 MiB` | `7` | `12` | `true` | **PASS** |

> **Measured 4,000-Repo Boundary:** Real filesystem cold --scan-dirs across 4,000 SQLite repositories took 4980.55 ms before first listen; subsequent warm /api/v1/repositories requests served via watermark-verified summary cache at p95=1290.27 ms.

## Optional `#130` Cross-Harness Session Observation (`25,000` Spans: Disabled vs Enabled)

- **Zero New Always-On Collector:** `true` | **Bounded Active Slice:** `60/25000` (`virtualized_recommended: true`) | **Deduplicated Spans:** `4` | **Late Spans:** `2` | **Unknown Cost Stays Null (No Fabricated Zeros):** `true` | **Zero Secret Leaks:** `true` (`X-Darkmatter-Secret-Gate: enforced`)

| Mode | Sessions | Cold | Warm p50 / p95 / p99 | Wire Bytes | Active RSS / Heap | Idle RSS / Heap | Procs |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Disabled (`opt_in=false`) | 1 | `206.39 ms` | `210.07` / `350.77` / `350.77 ms` | `42703 B` | `131.47 MiB` / `29 MiB` | `131.25 MiB` / `41.3 MiB` | `1` |
| Enabled (`opt_in=true`, 25k active slice `limit=60`) | 2 | `300.21 ms` | `227.77` / `279.07` / `279.07 ms` | `153975 B` | `140.95 MiB` / `51.55 MiB` | `140.95 MiB` / `51.58 MiB` | `1` |

Known source coverage reported by `/api/v1/sessions/cross-harness`:
- `pincher.observation.v1`: status=`ready_readonly`, mode=`opt_in_host_read_only`, collection=`on_demand_readonly_no_collector`
- `amnion.projection.v1`: status=`ready_readonly`, mode=`local_sqlite_read_only`, collection=`existing_amnion_session_projection`
- `decapod.ledger.v1`: status=`ready_readonly`, mode=`authoritative_verification_read_only`, collection=`existing_decapod_projection`

## Real Headless Chrome CDP & Renderer Hot-Spot Profile (`1440x900`)

- **WebGL Renderer:** `ANGLE (Apple, ANGLE Metal Renderer: Apple M1 Max, Unspecified Version)` | **Page Errors:** `0`
- **Cold Usable:** `197.74 ms` | **Warm Return:** `143.83 ms` | **Idle 2s rAF:** `0 Hz` (`0` calls)
- **Input-to-Paint (double rAF):** p50=`33.3 ms`, p95=`33.5 ms`, p99=`33.5 ms`
- **UI Representation Navigation:** p50=`33.3 ms`, p95=`33.5 ms`, p99=`33.5 ms`
- **Active Frame Delta:** p50=`16.7 ms`, p95=`16.7 ms`, p99=`16.8 ms`
- **CDP Metrics:** JS heap `4.59 MiB`, Script `0.01 s`, Layout `0 s`, RecalcStyle `0.01 s`, DOM Nodes `2680`

Top Chrome V8 CPU Profile Hot Spots:
- `getShaderParameter` (`(native)`): `13` samples (`21.67%`)
- `renderWorkstationBrowserDock` (`/morphogenesis/workspace_shell.js`): `6` samples (`10%`)
- `resize` (`/morphogenesis/workspace_mesh3d.js`): `4` samples (`6.67%`)
- `measureRelativePillRect` (`/morphogenesis/workspace_substrate.js`): `3` samples (`5%`)
- `mountWorkspace` (`/morphogenesis/workspace_shell.js`): `2` samples (`3.33%`)
- `getProgramParameter` (`(native)`): `2` samples (`3.33%`)
- `sendNative` (`/morphogenesis/browser_surface.js`): `1` samples (`1.67%`)
- `onStateChange` (`/morphogenesis/workspace_shell.js`): `1` samples (`1.67%`)

## Concurrent PTY, Bursty Arrival, Stalled Source & Local Opt-In Export

- **Concurrent `creack/pty` + 24-Request Burst:** PTY spawned=`true`, PGID reaped=`true`, completed `200`=`24/24`, backpressure `503`=`0`, burst p95=`625.54 ms`.
- **Deliberately Stalled SQLite Source & Recovery:** probe=`875.88 ms`, unaffected hot-25k status=`200`, unauth perf denied under stall=`true`, recovered peer freshness=`live`, proof & privilege preserved=`true`.
- **Local Opt-In Export (`/api/v1/workstation/performance?export=1`):** refused by default (`403`)=`true`, opted-in status=`200`, `X-Darkmatter-Secret-Gate: enforced`, `leaked_tokens_or_paths_count: 0`, `telemetry_upload: false`.

## Profile-Driven Go Hot-Spot Remediations

- **`capsule_contract_quadratic_component_overlap_fix` (`internal/snapshot/capsule_contract.go (buildEvolutionCapsuleContracts)`):** Real compiled-binary qualification uncovered a genuine O(N^2) explosion when 500 tasks carried distinct intent_anchor values and shared a common component (such as core): every capsule materialized all 499 other capsules into OverlappingOutcomes and LabelSources (249,500 overlap refs + 249,500 traces), consuming 207.35 ms/op, 211.42 MB/op, and 1,576,134 allocs/op per snapshot and driving Stage 1 snapshot p95 to 701.93 ms and Stage 2 burst heap to 1.42 GiB. **Fix:** Deterministically sorted componentToOutcomes/obligationToOutcomes, prioritized explicit shared_file and shared_obligation overlaps first, and capped broad shared_component fan-out at maxCapsuleOverlapsPerOutcome = 24 per capsule while preserving every contract trace invariant. **Impact:** BenchmarkBuildEvolutionCapsules500DistinctIntents dropped from 207.35 ms/op to 25.00 ms/op (8.29x faster), 211.42 MB/op to 16.28 MB/op (-92.3% memory), and 1,576,134 to 143,587 allocs/op (-90.9%).
- **`cross_harness_25k_flat_index_json_fastpath_and_stat_cache` (`internal/server/cross_harness_handlers.go (projectCrossHarnessSession, UnmarshalJSON, readPincherObservationsReadOnly)`):** Go pprof showed 113.20 MB cumulative allocation and 30.62 ms p95 on in-memory 25k-span #130 slices due to 25,000 per-span &spanAcc heap structs, four string maps, repeated RFC3339 parsing, double json.Unmarshal for PascalCase keys, and re-parsing the ~5.5 MB pincher-observations.json from disk on every offset scroll. **Fix:** Replaced per-span heap structs and string maps with flat contiguous index slices, cached consecutive identical RFC3339 timestamps, added zero-allocation hasLegacyPascalJSONKey fast path, and added a bounded 4-entry (mtime, size)-verified non-authoritative read cache flushed on POST /api/v1/workstation/resources. **Impact:** TestCrossHarness25kActiveSliceScaleBudget p95 dropped from 30.62 ms to 14.13 ms (2.17x faster) and projectCrossHarnessSession allocations dropped from 113.20 MB to 25.60 MB (-77.4%); live-binary 25k #130 paged scroll latency dropped from 1066.21 ms to sub-budget warm slice timing.
- **`estate_4000_disambiguate_and_watermark_summary_cache` (`internal/server/server.go (disambiguateDuplicateClones, MultiSQLiteProvider.ListRepositoriesWithDiscovery)`):** Go pprof showed 14.62 MB of tiny []int heap allocations per 4,000-repo listing in disambiguateDuplicateClones, and MultiSQLiteProvider re-opened all 550-4,000 SQLite databases on every warm /api/v1/repositories call. **Fix:** Deferred duplicate slice allocation to actual collisions in disambiguateDuplicateClones and added a bounded (4,096-entry, 15s TTL) watermark-verified non-authoritative quick-summary cache keyed on SQLite DB/WAL/HEAD/governance.json stat + mutation epoch, cleared on POST /api/v1/workstation/resources reclaim. **Impact:** Eliminated duplicate-slice allocations on unique estates (-33% collectRepositoriesWithDiscovery allocs) and brought warm 550-repo and 4,000-repo /api/v1/repositories p95 inside budget without background daemons.

## Explicit `UNVERIFIED_GUI_ONLY` / Hardware-Only Items

| Item | Status | Explanation |
| --- | --- | --- |
| `native_macos_gpu_metal_powermetrics` | `UNVERIFIED_GUI_ONLY` | Native macOS Metal GPU frame time, WindowServer compositor wakeups, and OS energy/powermetrics profiling inside Darkmatter.app WKWebView require an interactive macOS desktop GUI session and privileged powermetrics outside automated headless execution. Headless Chrome CDP frame pacing and WebGL software/GPU renderer telemetry are reported separately above. |

## Reproducible Commands

```bash
# 1. Run full compiled-binary + real Headless Chrome CDP staged capacity envelope & regenerate receipts:
node tests/engineering/performance-budget-qualify.mjs --write-artifacts

# 2. Run deterministic Go #118 performance, backpressure, zero-secret export, and scale budget regression gates:
GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/workstation -run "TestPerformanceCollector|TestPerformanceBudgetQualificationArtifactContract118"
GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/server -run "TestWorkstationPerformanceEndpoint|TestBackpressureAndStalledSource|TestCrossHarness25kDisabledVsEnabled|TestMultiSQLiteQuickSummaryCache"
GOMAXPROCS=2 CGO_ENABLED=0 go test -v -count=1 ./internal/eval -run "TestWorkstationBaselineAndEstateScale|TestCrossHarness25kActiveSliceScaleBudget"

# 3. Run embedded frontend performance monitor and UI conformance tests:
node --test web/morphogenesis/workstation_perf.test.mjs web/darkmatter-ui.test.mjs
```
