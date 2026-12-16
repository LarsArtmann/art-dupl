## Symptom

`--timing` on `kubernetes/kubernetes@b63bb470` (9,668 files, art-dupl `v0.10.0-37-g996ea5d0`, `--sort total-tokens --suggest-generics --type-aware`):

```console
  crawl            2.872s   wall; includes back-pressure while feeding parsers
  parse         1m59.832s   active, summed across workers
  serialize        2.002s   active
  tree-build    1m45.779s   active, excludes channel waits
  type-load    2h7m12.887s   wall; go/packages type check (--type-aware/--suggest-generics)
  search       1h3m6.619s   wall; includes print back-pressure
  print        44m52.803s   wall
  total        2h53m56.144s   wall
  allocations: 510553627 objects, 137 GiB total, 465 GC cycles, 245.074ms GC pause
```

Three questions this output cannot answer:

1. **Peak memory.** 137 GiB is allocation churn. The run needed a guessed `GOMEMLIMIT=55GiB`; how close it came is unknown.
2. **Where the 2h7m went.** One row covers all 41 modules.
3. **Does printing cost 45 minutes?** Unknown, and the row suggests yes. I reported "print is 26% of the run" before reading the code.

## Root cause (source)

All at d3c3178d.

`cmd/timing.go:111-126` prints `Mallocs`, `TotalAlloc`, `NumGC` and `PauseTotalNs` deltas — no resident-set figure.

`cmd/type_aware.go:86-88` — one `RecordStage` around the whole `LoadTypeAwareData` call.

`cmd/run_analysis.go:496-500` returns right after spawning the search goroutine, `duplChan` is unbuffered (`:509`), and `cmd/run_flags.go:218-232` stamps the print row from before the drain to after it. So `print` is search wait plus formatting. Its note says `wall` while `search` says `includes print back-pressure` (`cmd/timing.go:76-77`):

```go
	job.PhaseSearch:    "wall; includes print back-pressure",
	job.PhasePrint:     "wall",
```

## Design

- [ ] Peak memory row: `VmHWM` from `/proc/self/status` on Linux, `runtime.MemStats.Sys` elsewhere, printed beside the allocations line.
- [ ] Per-module type-load rows: one stage per module, sorted descending, top 10 plus `and N more`, each with its file count.
- [ ] Print row: record when `duplChan` closes and print `wall (Xs waiting for search, Ys formatting)`; minimum fix is a note change to `wall; includes waiting on search`.

## To verify

- [ ] `--timing` on `./internal/...` shows the memory row on Linux and the fallback elsewhere.
- [ ] A fixture with two `go.mod` roots prints two type-load rows.
- [ ] `TestTimingFlagPrintsStageReport` covers the new rows; a slow-producer fixture shows wait > format.

Out of scope: making type-load faster (#16 covers the module loop).

💘 Generated with Crush
