# ADR-0030: A Type-Load Cache That Lists Packages Saves Nothing

**Date:** 2026-12-22
**Status:** Proposed (the recommendation is no-go; the owner decides what
happens to the prototype's code)

## Context

`--type-aware` and combined mode load type information with `go/packages`.
That phase is the longest part of such a run, and `--type-load-workers`
(2026-12-21) is what shortens it today: on kubernetes (`b63bb470`, about
10,000 Go files in 40 modules) the type load takes 16m07s at one worker
(first run, cold build cache), 8m53s and 8m58s in two repeats, 5m44s at two,
4m46s at four and 4m44s at eight.

The type-load cache prototype of 2026-12-21 (design note:
`docs/planning/2026-12-21_type-load-cache-design.md`) stores one entry per
file, keyed by a hash over the file's package listing, and replays the
entries instead of type-checking. It is not wired into the CLI; nothing in
production sets `TypeLoadOptions.Cache`.

The prototype was measured on two trees. Small tree: go-appkit `8f7e8f29`
(135 Go files, 16 modules), fresh and cached loads alternating, medians of
three. Large tree: kubernetes, the cached half alone in four passes, against
the fresh walls of the worker sweep's five runs.

| Tree       | Workers | Fresh type check | Cached load | Listing inside the cached load |
| ---------- | ------- | ---------------- | ----------- | ------------------------------ |
| go-appkit  | 1       | 14.46 s          | 16.05 s     | 13.9 s                         |
| go-appkit  | 8       | 3.01 s           | 4.42 s      | 19.5 s (process time)          |
| kubernetes | 1       | 8m53s            | 8m39s       | 8m43s                          |
| kubernetes | 8       | 4m44s            | 4m36s       | 30m00s (process time)          |

Every comparison is a tie or a loss for the cache. On the large tree every
module and every file hit on every run (0 misses, 0 write errors), so misses
do not explain it.

## Decision

**No-go.** The cache is not shipped and is not wired into the CLI.

The reason is in the last column. A cached load does no type-checking: it
lists the packages of every module to compute its keys, reads the entries and
replays them. That listing costs as much as a full load, at both worker
counts, on both trees. A full load is itself, with a warm build cache,
almost entirely that listing: the checking is a small tail. A cache whose key
needs the expensive part cannot remove the expensive part.

The worker flag gives the same saving with none of the costs: no cache
directory, no invalidation surface, no second on-disk format to version.

## What a Second Attempt Has to Change

1. **The cached path must run no `go list`.** Cache the listing itself, keyed
   by the module file, the sum file, the toolchain and the build inputs
   (`GOFLAGS`, build tags, `CGO_ENABLED`), and validate it against directory
   modification times. Only then is reading the entries the whole cost.
2. **A file a fresh load cannot type must not make its module a miss.** On the
   small tree one such file kept one of 16 modules loading on every run.
3. **Measure with the existing harness**, with `-timeout`, alternating fresh
   and cached loads on both trees, before any of it is wired into the CLI.

The same finding names the next performance target regardless of the cache:
the package listing is 95 percent or more of a type-aware run's load phase.

## Consequences

- The prototype's code stays in the tree behind the unused
  `TypeLoadOptions.Cache` seam until the owner decides between removing it
  and funding the second design (TODO row "Type-load cache"). It changes no
  user-visible behavior.
- `docs/PERFORMANCE.md` keeps its advice: two to four `--type-load-workers`.
- The first large-tree measurement was lost to `go test`'s default timeout of
  ten minutes; the harness's header says to pass `-timeout` (a cached-only
  pass on kubernetes takes 35 minutes at one worker).
- The measurements were taken on a shared machine (one-minute load 19 to 130
  from other sessions). The verdict rests on how close the two sides are in
  four comparisons, not on a percentage; evidence under
  `~/.cache/art-dupl-a29/harness-after.log`, `harness-after2.log` and the
  per-pass logs beside them.
