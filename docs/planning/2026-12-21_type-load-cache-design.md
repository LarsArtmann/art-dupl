# Type-load cache: design note (draft)

Plan A28 of the 2026-12-17 master plan. Written 2026-12-21. Status: A28.1
(the split of the type-load wall) and the three parts of the A28.2 design are
drafted here. A28.3 (prototype) and A28.4 (architecture decision, go or
no-go) are open and depend on a quiet machine. The owner was not present;
revisit on the owner's word.

## 1. What was measured (A28.1)

Two trees, the loader with `--type-load-workers` (plan A8).

| Tree                  | Modules | Files typed / requested | One worker              | Eight workers | Machine                |
| --------------------- | ------- | ----------------------- | ----------------------- | ------------- | ---------------------- |
| go-appkit `8f7e8f29`  | 16      | 128 / 328               | 330 s (run: 333 s)      | 36 s (run)    | loaded, load 77 to 125 |
| kubernetes `b63bb470` | 40      | 9,603 requested         | 16m07s (warm-up inside) | 4m44s         | calm, load 8.6 to 11.9 |

- go-appkit: type-aware mode, 2026-12-21 15:57. The one-worker figure is the
  sum of the per-module rows and equals the run's wall time: type loading IS
  the run. The absolute numbers are inflated by the load; the ratio (nine
  times) is the usable part.
- kubernetes: combined mode, 2026-12-21 18:27 to 21:37. Workers 2 and 4:
  5m44s and 4m46s. The one-worker run includes a Go build-cache warm-up (the
  cache had been trimmed that morning): its root module took 10m11s against
  4m44s in every later run, so about 5.5 minutes of the 16 are warm-up. A
  one-worker repeat on a calm machine is queued.
- The first load of kubernetes on this host (2026-12-16, one worker, cold Go
  build cache) took 2h07m of a 2h54m run.

Requested files are fewer than discovered files because `_test.go` files are
never requested and files built for another platform are excluded by their
build constraints; both are analyzed without type information.

### Which modules dominate

go-appkit (one worker / eight workers), by load time, with the typed files:

| Module   | Typed / requested | One worker | Eight workers |
| -------- | ----------------- | ---------- | ------------- |
| appshell | 17 / 49           | 72 s       | 32 s          |
| root     | 20 / 50           | 50 s       | 33 s          |
| cqrs     | 9 / 35            | 33 s       | 33 s          |
| otel     | 14 / 28           | 28 s       | 26 s          |
| docs     | 2 / 3             | 21 s       | 2 s           |
| health   | 6 / 16            | 19 s       | 10 s          |
| httpx    | 13 / 22           | 11 s       | 12 s          |

The time follows the size of a module's import closure, not the number of
files art-dupl asks for: `docs` types two files and took 21 seconds, and every
module that imports the root module loads the root module's packages again.
More workers cannot remove that; they only run the redundant loads side by
side.

kubernetes (one worker / eight workers):

| Module                         | Typed / requested | One worker | Eight workers |
| ------------------------------ | ----------------- | ---------- | ------------- |
| root (`kubernetes/kubernetes`) | 3,270 / 5,299     | 10m11s     | 4m44s         |
| staging apiserver              | 738 / 1,169       | 45 s       | 1m58s         |
| staging kubectl                | 254 / 427         | 34 s       | 1m24s         |
| staging client-go              | 277 / 441         | 19 s       | 1m22s         |
| staging api                    | 200 / 209         | 16 s       | 1m20s         |

The root module is 63 percent of the one-worker wall and the whole floor at
eight workers. The staging modules get SLOWER at eight workers (eight loads
compete for the same CPUs), which is why 2 workers already reach 5m44s and 8
add 40 seconds of gain.

## 2. What the time consists of (hypotheses for A28.3 to test)

None of the four parts below was isolated by a measurement yet.

- (a) Go's own build cache: compiling and writing export data. Paid once per
  toolchain and dependency set: 2h07m cold on kubernetes, minutes warm. Not
  art-dupl's to cache.
- (b) `go list` per module: the module graph and the package dependencies.
  Seconds per module; more for the kubernetes root.
- (c) Parsing and type-checking the requested packages from the build
  cache's export data: proportional to the closure, not to the typed files.
- (d) Redundant loads across modules: a dependency's packages are loaded once
  per dependent module.

A profile of one module's load (go trace, or timings around `go list` and
`packages.Load`) separates (b) from (c) and is the prototype's first step.
**First profile (2026-12-21, plan A28.3).** The listing half of part (b),
measured on go-appkit `8f7e8f29` (16 modules, warm Go build cache, machine
under a load of about 12): `go list -deps -e -json=ImportPath,Dir ./...` per
module, in sequence, takes 1.66 s in total for 4,395 package entries with
their transitive dependencies (the slowest module, `cqrs`, 347 ms). Against
the type-load of 330 s at one worker and 36 s at eight, the floor of a cached
run on this tree is under two seconds of listing plus the hashing of the
files. Not measured yet: the same listing on the kubernetes root module, and
how the 36 s split between listing, export-data compilation and type-checking.

## 3. Cache key (A28.2a)

**What is cached.** Not `go/types` values, which cannot be serialized: the
data art-dupl derives from them.

- Per file: for each identifier position, the type string the transformer
  appends to the hash (`v0\x00time.Time`) and stores in `Node.VarType`.
- Per file: per function declaration, the interface-method flag.

`EnclosingReturnArity` comes from the syntax tree alone and is not cached.
Type-aware and suggest-generics modes read the same strings (the second
stores them without hashing), so one cache serves both.

**Key of one file:**

```
H(file content,
  package key,
  build selection: GOOS, GOARCH, CGO_ENABLED, build flags, tags,
  toolchain: go version and GOEXPERIMENT,
  loader version: raised whenever the extraction code changes)
```

**Key of one package:** a hash over the content hashes of its own files and
the keys of the packages it imports. Any change inside the transitive import
closure of the scanned tree changes the file's key. For imports from outside
the tree: the module path with the content hashes of `go.mod` and `go.sum`
that pin it; a local `replace` directory contributes its own `go.mod`,
`go.sum` and source hashes.

The package graph is needed to compute the keys, which costs one `go list`
per module (part b) even on a full hit. That is the floor of a cached run,
to be measured.

## 4. Invalidation and storage (A28.2b)

- One file per package under `--cache-dir/typeinfo/<module hash>/<package
  hash>`, holding positions, type strings and interface flags.
- Lookup per file. Any miss of a module loads that module as today and then
  writes every package of it, not only the files that missed.
- A partial miss could load only the missed packages' patterns instead of
  the whole module; whether that is cheaper is an open question (Q1).
- A separate entry budget (`--max-type-cache-entries`), because entries are
  larger than AST entries; the existing pruning (high and low water marks)
  applies unchanged.
- Loader version: a bump empties the cache; no migration.

**Correctness proof (A28.3b).** A verify mode loads both ways and compares
the token hashes per file. The prototype must show identical output in five
scenarios:

1. an unchanged tree;
2. one file changed in a leaf package;
3. one file changed in a package that everything imports;
4. a dependency's version changed in `go.sum`;
5. the toolchain changed.

A key that misses an input produces stale types and therefore wrong hashes
without any error; the verify mode is the only guard, so it stays available
as a flag after the prototype.

## 5. Memory (A28.2c)

- Today the parsed ASTs and the type information of every module stay
  resident until the tree is built; the kubernetes runs peak at 8.8 to 9.3
  GiB resident.
- A cache hit needs no AST and no type information: the entry is a list of
  positions and strings.
- Size per file is unknown until the prototype writes entries for the
  kubernetes tree; the note is updated with the measured bytes.
- Hits can be streamed: an entry is dropped once its file is transformed.
  Misses still hold the module's information until every file of that module
  is transformed, so a mostly-missing run keeps today's peak.

## 6. Expected effect, and the questions the prototype answers

- Small tree: 36 seconds become the cost of hashing a few hundred files and
  reading the cache: seconds.
- Large tree, unchanged: the 4m44s floor becomes hashing the import closure
  of the tree plus reading the cache. The closure's file count is not
  measured (the tree has 9,603 discovered Go files and their dependencies
  beyond that); the effect is seconds only if the per-module `go list` of
  section 3 stays cheap.
- Large tree, typical change: the changed files' packages and everything in
  the tree that imports them re-type. Usually seconds; the worst case is a
  root package everything imports, which re-types most of the tree.

Open questions:

- Q1: does a partial miss pay the whole module's load, and is a per-package
  load cheaper?
- Q2: which inputs select files and affect types besides those in the key
  (build constraints per file, `GOFLAGS`, cgo compiler flags)? Each one
  found is added to the key; the verify scenarios are extended to cover it.
- Q3: is it worth it? Decided in A28.4 on the prototype's numbers. Proposed
  acceptance: a second-run type-load wall under 30 seconds on kubernetes
  with identical output in the five scenarios.

Alternative considered and set aside: one `go.work` over all modules, one
load. It changes the package graph (workspace mode) for every consumer and
does nothing for the kubernetes root, which is the floor by itself.
