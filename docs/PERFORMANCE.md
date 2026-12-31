# Performance Optimization Guide

Every number in this guide comes from a run. The runs are named so they can
be repeated, and the reports they come from are under `docs/benchmarks/`.
Where nothing was measured, this guide says so.

Three trees stand for three sizes:

| Tree           | Files analyzed | Modules | Commit     |
| -------------- | -------------- | ------- | ---------- |
| `go-appkit`    | 333            | 16      | `8f7e8f29` |
| `go-cqrs-lite` | 3,443          | 104     | `10c9f987` |
| `kubernetes`   | 9,603          | 40      | `b63bb470` |

All ran on one host (32 CPUs, 123 GiB) with art-dupl at `f90b9f6e` or later.
Your tree differs. Measure it.

## Measure first: `--timing`

`--timing` prints one row per stage after the report. Active rows are summed
over all workers and can exceed the total; wall rows overlap each other.

| Row           | What it counts                                                                                     |
| ------------- | -------------------------------------------------------------------------------------------------- |
| `crawl`       | walking the tree, and the pauses while the parsers work through the files                           |
| `parse`       | parsing, summed over all workers                                                                  |
| `type-load`   | the type check of `--type-aware` and `--suggest-generics`, one row per module follows               |
| `ingest`      | crawl, type load, parse, serialize and tree build, overlapped (both passes in combined mode)        |
| `search`      | the suffix-tree walk and the consumer that turns matches into clone groups, as one wall span       |
| `search-wait` | the part of the output phase spent waiting for the last match                                      |
| `print`       | formatting and writing after the last match arrived                                                |

In combined mode (`--type-aware` with `--suggest-generics`) `parse`, `serialize`
and `tree-build` list one indented row per pass under their sum. The wall rows
`ingest`, `search-wait` and `print` together account for nearly all of `total`.

```bash
art-dupl --timing . 2> timing.txt
```

The timing report goes to stderr, so the clone report on stdout stays clean.

## What a run costs

| Tree           | Flags                                                   | Search | Total  | Peak resident |
| -------------- | ------------------------------------------------------- | ------ | ------ | ------------- |
| `go-appkit`    | defaults                                                | 0.34s  | 0.48s  | 74 MiB        |
| `go-cqrs-lite` | defaults                                                | 51.4s  | 54.2s  | 699 MiB       |
| `kubernetes`   | defaults                                                | 19m11s | 19m58s | 4.1 GiB       |
| `kubernetes`   | `--suggest-generics --type-aware --type-load-workers 8` | 53m53s | 42m49s | 8.8 GiB       |

Two facts follow from the table.

1. **The search is the run.** It is 95 percent of the time on `go-cqrs-lite`
   and 96 percent on `kubernetes`. Parsing is 1.5s of 54s on the first and
   7.6s of 20 minutes on the second.
2. **Combined mode searches twice.** `--type-aware` together with
   `--suggest-generics` runs one type load and then two searches, one per
   hash disposition, so its search row is about twice that of a plain run.

Reports: [benchmarks/kubernetes-2026-12.md](benchmarks/kubernetes-2026-12.md)
and the `--incremental` runs named below.

## `--workers`: how many goroutines parse

| Value         | Behavior                  |
| ------------- | ------------------------- |
| `0` (default) | as many as there are CPUs |
| `1`           | one, sequential           |
| `N`           | N workers                 |

**Leave it at the default.** Parsing is a small share of every measured run,
and one worker cost 2 percent on `go-cqrs-lite` (52.5s against 54.2s, which
is inside the spread of repeated runs) and nothing measurable on
`go-appkit`.

## `--search-workers`: how many goroutines walk the suffix tree

The default is sequential. The search on `kubernetes` was measured twice in
each mode. In the first pair sixteen workers shortened it from 19m11s to
17m34s; in the second pair, on a later build under a higher load, they
lengthened it from 14m49s to 17m00s. The two sequential runs differ more from
each other than the flag moves the time within either pair. In combined mode
the difference was inside the spread of repeated runs.

**Leave it at the default.** No gain survived a second measurement. The
`search` row also contains the consumer that
turns matches into groups, and that part does not parallelize with the walk.
More search threads are not where the time goes.

## `--type-load-workers`: how many modules are type-checked at once

This flag matters for `--type-aware` and `--suggest-generics`. The type load
runs one module at a time with the default.

| Type-load workers | Type load on `kubernetes` | Total  |
| ----------------- | ------------------------- | ------ |
| 1                 | 8m53s                     | 48m07s |
| 2                 | 5m44s                     | 46m47s |
| 4                 | 4m46s                     | 42m53s |
| 8                 | 4m44s                     | 42m49s |

**Use two to four.** The second worker is the big one. Eight gains two
seconds over four and costs contention in the small modules: the staging
module `apiserver` takes 47s alone and 1m58s beside seven other loads.

The floor is the largest module. One module's load is sequential, and the
`kubernetes` root module alone takes 4m44s for 5,299 files.

**The load is the package listing, not the type-checking.** A prototype cache
that skips the type-checking but still lists each module's packages took
8m39s at one worker and 4m36s at eight on `kubernetes`, against 8m53s and
4m44s for a full load. With a warm build cache nearly all of the phase is the
`go` command working out the package graph, so any further speed-up has to
start there ([ADR-0030](adr/0030-type-load-cache-no-go.md)).

The one-worker row is a repeat: the first run of the sweep took 16m07s
because its Go build cache was cold. The full table with the load of each run
is in
[benchmarks/kubernetes-2026-12.md](benchmarks/kubernetes-2026-12.md).

## `--type-aware`: when the precision is worth the time

The numbers in this section are for combined mode, `--type-aware` together with
`--suggest-generics`, which is how type-aware runs were measured. It searches
twice (see above), so `--type-aware` on its own costs less.

Type-aware mode encodes each local variable's static type, which removes
clones that differ only in a receiver type (`a.String()` on a `time.Time`
against a `*big.Int`). Its cost is the type load before the search.

On `kubernetes` combined mode takes 2.2 times a plain run (42m53s with four
type-load workers, against 19m58s). On `go-appkit` (135 files to type, no
test files) the type load is 2.9s with eight workers, against a whole plain
run of 0.5s.

Test files are never typed: they carry no type information in any type-aware
run.

## `--incremental` and `--cache-dir`: the parse cache

`--incremental` stores each file's parsed tree under `--cache-dir` (default
`.cache/art-dupl`) and skips parsing a file whose content is unchanged.

```bash
art-dupl --incremental .                           # uses .cache/art-dupl/
art-dupl --incremental --cache-dir /tmp/cache .     # another location
art-dupl --incremental --clear-cache .              # drop the entries first
art-dupl --incremental --max-cache-entries 5000 .   # limit the store
art-dupl --incremental --memory-cache-entries 512 . # entries kept in memory
```

**Do not use it yet.** In every measured tree it made the run slower, and
in both trees large enough to measure it slowed the search, which it does
not touch:

| Tree           | Without the cache | With the cache, first run | With the cache, warm | Objects allocated (without, warm) |
| -------------- | ----------------- | ------------------------- | -------------------- | --------------------------------- |
| `go-appkit`    | 0.48s             | 0.92s                     | 0.60s                | 1.1 million, 5.3 million          |
| `go-cqrs-lite` | 54.2s             | 2m22s                     | 2m26s                | 13.0 million, 51.9 million        |

On `go-cqrs-lite` a warm cache made the search 2 minutes 23s against 51s, and
the peak memory 3.3 GiB against 699 MiB. The cause is not established. The
allocation count points at the path that reads an entry: it decodes the
nodes and hands out a deep copy of them, where a parse produces one set of
nodes. Until that is fixed (`TODO_LIST.md`), a plain run is faster than a
cached one at every size measured.

What the cache does, for when that changes:

- **Key:** the file's content hash, together with the detection mode and the
  type-aware disposition, so an entry is never reused for another algorithm.
- **Invalidation:** a changed file is parsed again. A new `cache.CacheVersion`
  ignores every entry of the old format.
- **Memory:** the last `--memory-cache-entries` entries (default 512) are
  kept in memory; the rest are read from disk.
- **Eviction:** `--max-cache-entries N` prunes at 110 percent of N down to
  90 percent, so it does not sort on every write. `0` is unlimited.

## `--json-out`: a second report from the same run

`--json-out FILE` writes the JSON document beside the report on stdout. It
is a second target of one analysis, not a second scan, so triage does not
pay for the run twice.

## Threshold and detection mode

A lower `-t` and a mode that matches more both yield more matches, and more
matches cost more time in the consumer after the walk. No run in this
guide's reports varied the threshold, so there is no number for it. If a run
is too slow, `-t 10` or higher is the first thing to try, and `--timing`
shows whether the `search` row shrank.

## What was not measured

- The threshold's effect on time.
- The output formats against each other. The `print` row was 0.5s to 0.7s on
  `go-cqrs-lite` and 1.8s to 2.5s on `kubernetes` for the text and the JSON
  report; HTML was not timed on its own.
- Trees between 10,000 and 100,000 files.

## Benchmarking

```bash
go test -run='^TestPerfRegression' -v ./syntax/...    # performance regression tests
go test -bench=. ./...                                 # all benchmarks
nix build .#checks.x86_64-linux.bench                  # the same in the sandbox
```

Allocation counts per operation are pinned in `scripts/alloc-budgets.txt`
and checked by the `alloc-gate` flake check, because they are deterministic
where timings are not.

For a whole tree, `scripts/corpus-scale.sh` fetches a repository at a commit
and runs art-dupl on it with a report, a timing report and a result digest
per run. `scripts/bench-ab.sh` compares two builds on the benchmarks.

## Evidence

- [benchmarks/kubernetes-2026-12.md](benchmarks/kubernetes-2026-12.md): the
  type-load worker sweep, the search-thread runs, the stages per run.
- [benchmarks/README.md](benchmarks/README.md): how to compare with the
  committed baselines, and why only pinned runs compare with pinned ones.
