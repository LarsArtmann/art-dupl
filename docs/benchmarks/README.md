# Benchmark Baselines

This directory contains committed benchmark result snapshots for regression detection.

## Files

| File                                  | Date       | CPU                                | Notes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| ------------------------------------- | ---------- | ---------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `baseline-2026-08-10.txt`             | 2026-08-10 | AMD Ryzen AI MAX+ 395 (32 threads) | Re-run with count=5 for statistical significance. First run was thermally throttled (2x slower).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `baseline-2026-08-16.txt`             | 2026-08-16 | AMD Ryzen AI MAX+ 395 (32 threads) | count=10 for suffixtree and syntax packages. Includes cache line optimizations (Node/CloneNode field reordering + stack buffer in walkTrans/getAll). Allocation reduction: FindDuplOver -0.29% allocs/op (~21 fewer per call, ~400 fewer at 10k tokens). Timing comparison with baseline-2026-08-10 is inconclusive due to thermal throttling (baseline had only 5 samples, ±∞ CI).                                                                                                                                                                                                                                                                                                                   |
| `baseline-2026-08-16-v2.txt`          | 2026-08-16 | AMD Ryzen AI MAX+ 395 (32 threads) | count=10, suffixtree only. Major allocation reduction: contextList sync.Pool + posList elimination + state arena + tree back-pointer removal. **Search path**: FindDuplOver -78.5% allocs/op (7158→1543), par4/tokens_10000 -78.5% allocs (142761→30798), -97.6% bytes (7.4MB→175KB). **Construction**: STreeUpdate -30% allocs (arena eliminates per-state heap allocs). Timing still thermally noisy but consistently faster (par4/10k: 2.5ms→1.3ms).                                                                                                                                                                                                                                               |
| `baseline-2026-08-16-v3.txt`          | 2026-08-16 | AMD Ryzen AI MAX+ 395 (32 threads) | count=10, full suffixtree suite. Slice-based transitions (sorted `[]tran` values replacing `map[TokenValue]*tran`) + lazy allocation + 512-state arena blocks (ADR-0022). **Construction**: STreeUpdate/tokens_2000 -67% allocs (6214→2046), -39% bytes; tokens_100 -70% bytes. MemoryUsageManyTokens 10067→44 allocs. Search allocs unchanged (1543 — inherent `[]Pos`/Match output); map CPU share fell ~32%→~14%. See `baseline-2026-08-16-v3_notes.md`.                                                                                                                                                                                                                                           |
| `coverage-baseline.txt`               | 2026-08-16 | —                                  | Per-package `go test -cover` snapshot (total 75.2%). Regenerate with `scripts/check-coverage.sh` (or `--print` for stdout). A trend signal, not a gate: investigate drops, don't chase increases.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `CPU_TOPOLOGY.md`                     | 2026-08-16 | AMD Ryzen AI MAX+ 395              | CPU topology analysis + CCX-pinning A/B benchmarks (map-layout era: one-CCX `taskset` beat full machine by ~25-30%; **superseded 2026-09-22** — on the slice layout unpinned par32 is ~4% faster, see `baseline-2026-08-16-v3_notes.md`). Explains the 1-NUMA-node/2-die design and how to run affinity-aware benchmarks.                                                                                                                                                                                                                                                                                                                                                                             |
| `pinned-unpinned-2026-09-22.txt`      | 2026-09-22 | AMD Ryzen AI MAX+ 395              | T2.2 interleaved pinned/unpinned A/B (30 samples/arm) on the ADR-0022 slice layout: pinning no longer wins (par32 full machine +3.9% vs pinned par16, p=0.011); pinned runs have ~5x tighter CIs. Ambient load 8-19 disclosed per round.                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `linear-scan-boundary-2026-09-22.txt` | 2026-09-22 | AMD Ryzen AI MAX+ 395              | Pinned `FindTranBoundary` 4/8/9/16 (20 samples/size): per-probe lookup cost brackets the linear/binary crossover between 4 and 8, justifying `linearScanMax = 8`. Recorded on the constant's doc comment in `suffixtree/findtran.go`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `templ-text-precision-2026-11-06.md`  | 2026-11-06 | —                                  | Before/after corpus sweep for templ markup TEXT participating in the hash (issue #14). Go-only corpora byte-identical at `-t 1/2/5`; templ-heavy corpora lose only groups whose rendered text differs (DiscordSync `-t 1` 112 → 93 shown, nsfw 147 → 129, webphone 44 → 43). Lists the removed groups and the deliberate residual classes.                                                                                                                                                                                                                                                                                                                                                            |
| `templ-css-value-2026-11-06.md`       | 2026-11-06 | —                                  | Before/after sweep for constant CSS property VALUES joining the hash (CacheVersion 8 → 9). Five corpora at `-t 1/2/5` unchanged (the defect needs two instances sharing a property name with differing values); minimal reproduction drops from 2 groups to 1. Records why zero drift is the expected result.                                                                                                                                                                                                                                                                                                                                                                                         |
| `kubernetes-2026-12.md`               | 2026-12-21 | AMD Ryzen AI MAX+ 395 (32 threads) | kubernetes `b63bb470` (9,603 Go files, 40 modules) with `--type-load-workers` 1/2/4/8 on a calm machine: type-load 16m07s (a build-cache warm-up inside it) / 5m44s / 4m46s / 4m44s; total 57m10s / 46m47s / 42m53s / 42m49s; peak 8.8 to 9.3 GiB; one result digest in all four runs. The root module (5,299 files) is the floor. Reproduce with `scripts/corpus-scale.sh sweep`.                                                                                                                                                                                                                                                                                                                    |
| `kubernetes-precision-2026-12-21.md`  | 2026-12-21 | AMD Ryzen AI MAX+ 395 (32 threads) | Fifty verdicts on what the kubernetes report hides (plan A9.6): the full `--show-suppressed --explain` report (2,016 groups) joined with the sweep's shown-only report, which reproduces the footer (340 non-actionable, 657 shown, 1,019 filtered). Every filtered group lies only in test files with fewer than 30 tokens. Of 50 sampled groups with their source read, 0 is production logic that should have been shown, 33 are boilerplate or small test setup, 17 are real copies in test files. Two findings: the property labels printed extraction advice as their reason (fixed the same day), and the token-based test threshold hides 133 groups of 30 lines or more (an owner question). |

## How to Compare Against Baseline

```bash
# Run benchmarks and compare
go test ./suffixtree/... ./syntax/... ./syntax/golang/... -bench=. -benchmem -count=3 -run='^$' > /tmp/bench_current.txt
benchstat baseline-2026-08-10.txt /tmp/bench_current.txt
```

## How to Compare Two Builds on a Corpus

`scripts/corpus-diff.py` replaces the hand-written analyzer every
detection-change session used to rewrite. It runs a reference and a new binary
over the same corpus with `--json` and reports what matters:

- **groups** added / removed,
- **member sets** whose displayed spans (`file:start-end`) are identical but
  whose group hash changed (a granularity/identity change, not a fixed clone),
- **clone counts by category**, i.e. where the change landed,
- **suppression summary** (detected/shown/non-actionable/filtered) from the
  text footer — catches pattern or threshold behavior changes the group-set
  diff cannot see.

```bash
go build -o /tmp/art-dupl-new ./cmd/art-dupl
scripts/corpus-diff.py --before ./result/bin/art-dupl --after /tmp/art-dupl-new \
  --args "-t 2" --json /tmp/diff.json ~/projects/.corpus-pins/DiscordSync@4c0502c3
```

Use pinned corpus worktrees (`~/projects/.corpus-pins/<repo>@<hash>`, created
with `git worktree add --detach`): live consumer repos drift under their own
daemons, and drift invalidates before/after comparisons. Run the same script
with `--before X --after X` first — the output must be empty, otherwise the
corpus is moving, not the detector.

Registered pins: `branching-flow@dbdeb0f1`, `DiscordSync@4c0502c3`,
`go-cqrs-lite@10c9f987`, `go-paperless@1909797`, `go-sse@67a16fa`,
`nsfw-classifier@a7cec08a`, `webphone@10327ed8` (added 2026-11-22 — the
templ-heavy project behind the signature-fragment pattern; keep/remove
pending owner decision). Validate detection changes at the default `-t 5`
AND at a low threshold (`-t 3`, webphone's working threshold): the
2026-11-22 session showed junk classes that are invisible at `-t 5`.

## Before/After Corpus Reports

`templ-text-precision-2026-11-06.md` (issue #14, markup text) and
`templ-css-value-2026-11-06.md` (constant CSS property values) are the two
sweeps for the markup-identity work. Both record the exact command, the pinned
corpus revisions, and the removed groups, so a later session can tell an
intended precision change from a regression.

## Timing Benchmarks: Pin the Cores (Required)

The dev machine (AMD Ryzen AI MAX+ 395) is thermally noisy and has 2 L3 domains.
For any benchmark whose **timing** columns matter, pin to one CCX and prefer
allocation columns when the run is unpinned:

```bash
# One L3 domain (CCX0): CPUs 0-7 + 16-23
taskset -c 0-7,16-23 go test ./suffixtree/ -run '^$' -bench . -benchmem -count=10 > /tmp/bench_pinned.txt
```

Rules of thumb (measured 2026-08-16, revised 2026-09-22, see `CPU_TOPOLOGY.md`):

- **Parallel search benches**: pin for CI tightness, not speed — on the
  current (slice) layout the full machine is marginally FASTER (par32 vs
  pinned par16, +3.9%, p=0.011); the old 25-30% pinning win was a property
  of the superseded map layout. Pin when comparing against committed
  baselines (they were captured pinned).
- **Sequential benches**: pinning removes cross-CCX scheduler migration noise;
  single-core benches are valid either way, but pinned runs have tighter CIs
  (±4% vs ±19% measured on threshold_10).
- **Allocs/op columns are deterministic** regardless of pinning — when in doubt,
  compare allocations, not nanoseconds.
- Compare only pinned-vs-pinned or unpinned-vs-unpinned runs; `benchstat`
  cannot normalize affinity. Interleave A/B rounds (never compare runs taken
  hours apart) and normalize the `-GOMAXPROCS` suffix before benchstat.

## Generating a New Baseline

When making significant performance changes, generate a new baseline:

```bash
GOEXPERIMENT=jsonv2 go test \
  ./suffixtree/... ./syntax/... ./syntax/golang/... \
  ./cache/... ./printer/actionability/... ./cmd/... ./pkg/format/... ./printer/... \
  -bench=. -benchmem -count=5 -run='^$' \
  > docs/benchmarks/baseline-$(date +%Y-%m-%d).txt
```
