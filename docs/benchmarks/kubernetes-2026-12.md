# Kubernetes at scale: type-load workers (2026-12-21)

Plan A9 of the 2026-12-17 master plan. Question: what does `--type-load-workers
N` buy on the largest tree of the corpus, and is the result the same for every
N? Related issues: art-dupl#16 (sequential module loads) and art-dupl#20 (a
scale corpus).

## Setup

| Item    | Value                                                                                                                |
| ------- | -------------------------------------------------------------------------------------------------------------------- |
| Host    | `evo-x2`, AMD Ryzen AI MAX+ 395, 32 CPUs, 123 GiB RAM                                                                |
| Machine | calm: 1-minute load 8.6 to 11.9 at the start of each run, 28 to 32 GiB available                                     |
| Tree    | `kubernetes/kubernetes` at `b63bb470f728d1215ebf2aa9c11c91ca3cdcd210` (2026-12-09), 9,603 Go files                   |
| Modules | 40 with their own `go.mod`; 6,133 of 9,603 files typed (the rest are `_test.go` files or built for another platform) |
| Binary  | `v0.10.1-0.20261221150712-f90b9f6e91dd-f90b9f6`, built from a frozen worktree at `f90b9f6e`                          |
| Flags   | `--sort total-tokens --suggest-generics --type-aware --timing --json-out <file> --type-load-workers N`               |
| Script  | `scripts/corpus-scale.sh` (`fetch`, `run`, `sweep`, `collect`); runs are sequential by design                        |
| Caches  | AST cache warm from the run of 2026-12-16; Go build cache trimmed at 02:57 that day (see finding 4)                  |

## Sweep

| Workers | Exit | Type-load | Total  | Peak resident | Load at start | Result digest      |
| ------- | ---- | --------- | ------ | ------------- | ------------- | ------------------ |
| 1       | 0    | 8m53s     | 48m07s | 9.3 GiB       | 18.22         | `45cce95e709167c3` |
| 2       | 0    | 5m44s     | 46m47s | 9.3 GiB       | 11.87         | `45cce95e709167c3` |
| 4       | 0    | 4m46s     | 42m53s | 9.0 GiB       | 9.89          | `45cce95e709167c3` |
| 8       | 0    | 4m44s     | 42m49s | 8.8 GiB       | 8.63          | `45cce95e709167c3` |

The runs of two, four and eight workers started at 19:24, 20:11 and 20:54 and
ended at 21:37; the one-worker row is the second repeat, which started at
03:42 on 2026-12-22. The digest is a SHA-256 over the sorted group hashes of
the JSON document, so an identical digest means an identical set of groups.
Every run printed:

`Detected 2016 clone groups, 657 shown (340 non-actionable, 1019 filtered suppressed).`

**The one-worker row is a repeat.** The first run of the sweep took 16m07s
and contains a warm-up (finding 4). Two repeats followed; both reproduced
the digest, and both started on a calm machine.

- The first (2026-12-21, 22:29 to 23:19) took 8m58s of type loading in
  50m05s, but its first four minutes overlapped this session's own work: two
  lint runs, a binary build, two type-aware probes and the boundary gate. The
  one-minute load reached 76, and the crawl took 30 s where every other run
  took 1 to 2 s. Those four minutes are the phase the row exists to measure.
- The second (2026-12-22, 03:42 to 04:31, `rerun-w1-clean.sh`, started only
  after the session had declared its Go work finished) took 8m53s in 48m07s.
  Its load was sampled every half minute: 13 to 73, median 26, so other
  sessions were active for part of it. It is the row, and the stages and per
  module tables show the same run.

## Stages

Wall times as the `--timing` report prints them; phases overlap, so they do
not add up to the total.

| Stage     | 1 worker                                            | 2 workers | 4 workers | 8 workers |
| --------- | --------------------------------------------------- | --------- | --------- | --------- |
| crawl     | 2.2s                                                | 1.0s      | 1.8s      | 1.4s      |
| parse     | active time summed over workers, 15.4s at 8 workers |           |           |           |
| type-load | 8m53s                                               | 5m44s     | 4m46s     | 4m44s     |
| search    | 55m31s                                              | 58m58s    | 53m28s    | 53m53s    |
| print     | 29.7s                                               | 2.8s      | 2.0s      | 2.5s      |
| total     | 48m07s                                              | 46m47s    | 42m53s    | 42m49s    |

## Per module

Typed files out of requested, and the load time. Nine of the 40 modules are
listed; the report prints ten rows per run and counts the rest as "and 30
more".

| Module                            | Typed / requested | 1 worker | 8 workers |
| --------------------------------- | ----------------- | -------- | --------- |
| root                              | 3,270 / 5,299     | 3m38s    | 4m44s     |
| staging `apiserver`               | 738 / 1,169       | 47s      | 1m58s     |
| staging `kubectl`                 | 254 / 427         | 34s      | 1m24s     |
| staging `client-go`               | 277 / 441         | 19s      | 1m22s     |
| staging `api`                     | 200 / 209         | 18s      | 1m20s     |
| staging `apiextensions-apiserver` | 127 / 206         | 19s      | 1m18s     |
| staging `cloud-provider`          | 73 / 88           | 15s      | 1m07s     |
| `dynamic-resource-allocation`     | 84 / 131          | 21s      | 1m04s     |
| staging `apimachinery`            | 309 / 506         | 14s      | 1m00s     |

## Findings

1. **The second worker is the big one.** Type loading falls from 8m53s to
   5m44s with two workers; four and eight take 58 seconds and two more off
   that.
2. **The root module is the floor.** It is 41 percent of the one-worker type
   load and the whole of it at eight workers: one module's load is sequential,
   and 5,299 requested files take 3m38s alone and 4m44s beside seven other
   loads.
3. **The staging modules get slower with more workers.** `apiserver` takes
   47s alone and 1m58s beside seven other loads: eight loads compete for the
   same CPUs.
4. **The first run paid a build-cache warm-up.** Its root module took
   10m11s; the two repeats took 3m47s and 3m38s for the same module, and the
   runs with seven other loads beside it 4m44s. The Go build cache had been
   trimmed at 02:57 that morning, and the first run recompiled part of what
   the trimming removed. The two repeats put the whole type load at 8m58s and
   8m53s, so about 7 minutes of the first run's 16 are warm-up.
5. **More workers do not shorten the search.** The `search` row is 53 to 59
   minutes in every run and overlaps the other phases; the run's total is 43
   minutes at eight workers, against 48 at one.
6. **Peak memory does not depend on N**: 8.8 to 9.3 GiB resident.
7. **The result does not depend on N**: one digest in six runs.

For comparison, the first load of this tree on this host (2026-12-16, one
worker, cold Go build cache) took 2h07m of type loading in a 2h54m run. The
cold build cache was most of that; the parallel loader (art-dupl#16) and the
warm cache are the rest.

## Search threads

Five runs of the same tree on two binaries, on the night of 2026-12-21 to 22.
`--search-workers N` runs the suffix-tree search on N goroutines.

| Binary              | Flags beyond `--sort total-tokens`                                          | Search | Total  | Shown | Result digest      |
| ------------------- | --------------------------------------------------------------------------- | ------ | ------ | ----- | ------------------ |
| `f90b9f6e`          | none (sequential search)                                                    | 19m11s | 19m58s | 709   | `291d2f788c05bc8c` |
| `f90b9f6e`          | `--search-workers 16`                                                       | 17m34s | 18m18s | 708   | `9e8c2e7abfe15de4` |
| `f90b9f6e`          | `--suggest-generics --type-aware --type-load-workers 8 --search-workers 16` | 56m58s | 44m33s | 657   | `45cce95e709167c3` |
| `5c68355` (the fix) | none (sequential search)                                                    | 14m49s | 15m41s | 722   | `fd897caf0f086a94` |
| `5c68355` (the fix) | `--search-workers 16`                                                       | 17m00s | 17m49s | 722   | `fd897caf0f086a94` |

The first three ran at a one-minute load of 8.3 to 11.5 at the end of each
run. The last two ran at a load of 12 to 19: other sessions throughout, and
the session's own full gate, Go builds and a headless browser between them.

1. **Sixteen search threads: no gain that a second pair confirms.** The
   first pair has the search 8 percent shorter on sixteen threads (19m11s
   against 17m34s). The second pair, on the fixed binary under the higher
   load, has it 13 percent longer (14m49s against 17m00s). The two
   sequential runs differ more from each other (19m11s and 14m49s) than the
   flag moves the time within either pair, so the machine's load decides
   more than the flag. In combined mode the search is 56m58s with sixteen
   threads, against 53m28s to 58m58s in the sweep's runs without the flag,
   which is inside the spread of those runs. The search is 96 percent of a
   syntax-only run, so more search threads are not where the time goes:
   something that does not parallelize bounds the phase. In the
   `--timing` report the search row includes the wait for the consumer that
   turns matches into groups, so the next step is a profile of that consumer
   on a quiet machine.
2. **The first pair's two syntax-only runs disagreed on one group, and that
   was a bug.** Both detected 2,098 groups; the sequential run showed 709 and
   counted 1,029 as filtered, the parallel run showed 708 and counted 1,030.
   The one group is three clones of 18 tokens, two in test files and one in
   `test/utils/oidc/testserver.go`. The overlap stage sorted the fragments by
   token count and start only and walked the groups map in Go's randomized
   order; two fragments with the same count and the same start tie, the first
   is kept and the other is dropped as contained, and the parallel search
   delivers matches in another order. The sort has a total order now (token
   count, file, start, end, group hash, position), the one that ends first
   goes first and both are kept, and a group's clones are ordered by file and
   position before any consumer reads the first of them. Pinned by
   `TestEliminateOverlaps_IsIndependentOfInputOrder` (red before the fix on
   the first of 200 walks). The rerun of both modes with the fixed binary
   (the last two rows) gives one digest for both, `fd897caf0f086a94`, and
   byte-identical text reports. Both show 722 groups: the 709 of the old
   sequential run plus 13 groups that have one member in a test file and one
   outside, which the test-file rules hid before because they read the first
   clone. None of the 709 is gone, and their clones keep their order.
3. **The syntax-only crawl row is not a crawl cost.** It reads 44s against
   1.0 to 1.8s in the combined runs, because a syntax-only run has no
   type-load phase in front of it: the row counts the time the crawl was
   paused while the parsers worked through what it had fed them.

## What to do with it

- Two to four workers are enough for a tree of this shape; eight costs
  contention in the small modules for two seconds.
- The next gains are not in more workers: the root module's own load (a
  type-load cache, `docs/planning/2026-12-21_type-load-cache-design.md`) and
  the search phase.
- `--search-workers` is not worth a recommendation yet: sixteen threads
  shorten the search by 8 percent (see "Search threads").

## Evidence

Under `~/.cache/art-dupl-corpus/runs/kubernetes@b63bb470/`: `w{1,2,4,8}.out`
(the report), `.err` (the timing report), `.json` (the JSON document) and
`.meta` (start, load, memory, digest). The sweep log and the watcher's load
samples are under `~/.cache/art-dupl-a9/` (`sweep.log`, `load.log`,
`watchdog.log`). The first repeat left `w1-first.*` (the sweep's one-worker
run) beside `w1.*` (the repeat), with `rerun-w1.log` and its load samples in
`rerun-w1.load`; the second repeat is `rerun-w1-clean.sh` with
`rerun-w1-clean.log` and `rerun-w1-clean.load`.
The search-thread runs left `syn-s1.*`, `syn-s16.*` and `t8s16.*` in the same
directory, and the rerun with the fixed binary `fix-s1.*` and `fix-s16.*`.

## Method notes

- **Calm-machine gate.** The sweep waited two hours for five samples, a minute
  apart, with a 1-minute load under 28 and at least 28 GiB free. The machine
  had been at load 70 to 125 for most of the afternoon.
- **Memory watchdog.** A watcher would have stopped a run below 6 GiB
  available. It never fired during the sweep; the lowest it saw, 5.2 GiB, was
  in the afternoon before the sweep started.
- **Two faults of the tooling, both fixed.** `collect` printed the peak memory
  as MiB whatever the report said (it said 9.3 GiB); the script keeps the unit
  now, and its self-test grew from 42 to 43 checks. The watcher declared the
  corpus root read-only and then tried to pass it to the sweep as an
  assignment; bash refused the assignment and the sweep ran under the
  script's default root, which is why the evidence is under
  `art-dupl-corpus` and not under `art-dupl-k8s`.
- **Not done in this sweep:** a run with the build cache emptied (finding 4
  rests on one warm-up and the trimmed-cache timestamp), and an undisturbed
  one-worker repeat. The first repeat (2026-12-21, 22:29 to 23:19) overlapped
  the session's own lint runs, build, probes and gate in its first four
  minutes; the second waits for the chain and for the session's `go-work-done`
  file before it tests for a calm machine.

## Related measurement

What the report of this tree hides, judged on 50 groups with their source read: [kubernetes-precision-2026-12-21.md](kubernetes-precision-2026-12-21.md).
