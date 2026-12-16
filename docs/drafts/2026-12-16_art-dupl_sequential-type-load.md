## Symptom

`--type-aware --suggest-generics` on `kubernetes/kubernetes@b63bb470` (41 `go.mod` roots, 9,668 Go files after filtering), art-dupl `v0.10.0-37-g996ea5d0`:

```console
  type-load    2h7m12.887s   wall; go/packages type check (--type-aware/--suggest-generics)
  total        2h53m56.144s   wall
```

74% of the run is the type check. Crawl, parse, serialize and tree-build together take under 4 minutes.

## Root cause (source)

`syntax/golang/typeinfo.go:129-137` (d3c3178d):

```go
	for moduleDir, moduleFiles := range groupFilesByModule(absFiles) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if err := loadModuleTypeAware(ctx, moduleDir, moduleFiles, eraseHash, result); err != nil {
			return nil, err
		}
	}
```

One `packages.Load` per module, strictly one after another. `go/packages` parallelizes inside a load; across the 41 modules the later ones wait for the earlier ones, each with its own `go list` and — for the staging modules, which have no `vendor/` — its own dependency resolution.

Not measured: how the 2h7m splits between modules. The root module alone could be most of it, and then concurrency buys little. #17 adds the per-module rows that answer this.

## Design

- [ ] Per-module timing rows first (#17).
- [ ] Bounded concurrency over the loop (`errgroup.SetLimit`), workers from a flag, default 1 (today's behavior).
- [ ] `result` is written from the loop body today (`typeinfo.go:245`); concurrent loads need per-goroutine maps merged afterwards or a mutex.
- [ ] Keep first-error-wins and ctx cancellation (the loop returns on the first failing module).
- [ ] Sweep 1/2/4/8 workers on the same SHA: wall time and peak RSS, since parallel loads multiply transient compile memory.

## To verify

- [ ] Same SHA, same flags, every worker count: `Detected 2046 clone groups, 664 shown (363 non-actionable, 1019 filtered suppressed)`.
- [ ] `-race` on a multi-module fixture with workers > 1.

Out of scope: sharing type info between the two combined-mode passes (already one load, ADR-0026) and caching type info across runs.

💘 Generated with Crush
