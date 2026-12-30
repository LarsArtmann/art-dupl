# Testing Guide for art-dupl

## Testing Strategy

The project uses two complementary testing approaches:

- **Unit tests**: Native Go `testing` package — for algorithms, domain types, config validation
- **BDD tests**: Ginkgo/Gomega in `bdd/` — for user-facing workflows, CLI integration, feature scenarios

Both are first-class citizens. Do not migrate one to the other.

## Unit Tests (Native Go)

### Structure

- Test files: `*_test.go` next to source files
- Table-driven tests for multiple scenarios
- `t.Parallel()` for independent tests
- `t.Helper()` in assertion helpers

```go
func TestFunction(t *testing.T) {
    t.Parallel()

    tests := []struct {
        name     string
        input    InputType
        expected ExpectedType
    }{
        {name: "scenario 1", input: input1, expected: expected1},
    }

    for _, tt := range tests {
        tt := tt
        t.Run(tt.name, func(t *testing.T) {
            result := FunctionUnderTest(tt.input)
            if result != tt.expected {
                t.Errorf("got %v, want %v", result, tt.expected)
            }
        })
    }
}
```

### Global state and `t.Parallel()` — do not mix

`t.Parallel()` is for tests that touch **only their own** state. A test that
mutates **process-global** state must be serial, because the race detector flags
the unsynchronized read/write of the shared global even when the mutation is
"correct."

The main offender is `os.Stdout`/`os.Stderr`:

- `testutil.CaptureStdoutStderr` (and `CaptureCombinedOutput`, `cmd.executeTestCommand`)
  swap the global `os.Stdout`/`os.Stderr` pointers. A mutex serializes captures
  against **each other**, but NOT against sibling tests that read those globals
  directly (e.g. `fmt.Printf` → `os.Stdout`, `fmt.Fprintln(os.Stderr, …)`).
- So while a capture test is parallel, any parallel sibling that reads
  `os.Stdout`/`os.Stderr` races on the global pointer.

Rule: **a test that captures or reassigns `os.Stdout`/`os.Stderr` must NOT call
`t.Parallel()`** (or must guarantee no sibling test in the package reads those
globals directly). Prefer keeping such tests serial — the parallelism win on a
fast capture test is negligible and the race is silent and intermittent.

## Property and Parity Test Conventions

### Reference-implementation parity

When a hot path is refactored for performance (map → sorted slice, arena
allocation, caching), pair the optimized implementation with a **naive
reference implementation** in a `_test.go` file and assert that both agree on
the same inputs. The reference is allowed to be slow — it exists to define the
semantics the optimization must preserve.

Canonical example: `suffixtree/tran_parity_test.go` (ADR-0022). The pattern:

1. Write `referenceFindTran` — a full linear scan that implements the
   pre-refactor (map) semantics, independent of any cutoffs or fast paths.
2. Enumerate **all** states of trees built from representative corpora
   (`enumerateStates`), not just hand-picked ones — the bug class this catches
   (binary-search off-by-one on high-fanout states) only appears at specific
   shapes.
3. Assert agreement for every present key AND near-miss probes (keys that fall
   between/gap positions) — misses are where binary search diverges from scans.
4. Assert the structural invariants the fast path silently depends on (strictly
   ascending, unique keys). If the invariant breaks, the fast path's answers
   are undefined; the reference comparison alone would not localize it.

Use this pattern for any change where "same answers, faster" is the contract.

### Coverage-guard-in-test: assert the interesting branch actually ran

A benchmark or fixture test is green noise if the branch it was built to
measure never executes. Guard it with an explicit assertion:

- `suffixtree/linear_scan_boundary_test.go::TestBoundaryStatesUseExpectedBranch`
  verifies that the boundary benchmark fixtures really straddle the
  `linearScanMax` cutoff (n == linearScanMax vs n+1) and answer lookups
  correctly — "otherwise the benchmarks measure nothing".
- `syntax/syntax_test.go::TestSerializePreservesAllFields` asserts every field
  survives serialization, so a field dropped from `serial()` fails here instead
  of silently degrading actionability patterns downstream.

Rules of thumb:

- If a fixture has a "critical" configuration (boundary size, flag combination,
  branch trigger), write a cheap companion test that proves the configuration
  lands where intended.
- Prefer structural assertions (fixture has exactly n transitions) over
  instrumentation (test-only counters in production code).
- When adding a new cutoff, mode, or fast path: add the guard test in the same
  commit as the benchmark or feature.

## Concurrency: Atomic/Mutex Mixing

The cache once shipped a real data race of the _mixing_ class: `Get` incremented
`HitCount`/`MissCount` with `atomic.AddInt64` (no lock), while `Clear` reset
them by replacing the whole `metadata` struct under `fc.mu` — a plain write
racing with the atomic adds. Full-repo audit (2026-08-16) found one sibling
(`printer/html.go` mutated `iota`/`stats` unguarded next to a mutex-guarded
`dupls`); both are fixed.

Rules that prevent the class:

1. **One shared word, one access discipline.** If any access to a field is
   atomic, EVERY access must be atomic (Add/Load/Store/Swap) — even accesses
   that already hold a mutex. Holding a mutex does not make a plain read/write
   of the same word race-free against lock-free atomic accessors.
2. **Never reset by struct replacement.** Reset shared counter fields
   individually with `atomic.Store*`; copying over a struct that contains
   atomically-accessed fields silently reintroduces plain accesses.
3. **Guard everything a method mutates, or nothing.** A method that locks a
   mutex around ONE field while mutating sibling fields unguarded advertises
   concurrency safety it does not provide (see `htmlprinter.PrintClones`).
4. **Immutable-after-construction fields need no lock** — but say so in a
   comment (e.g. `FilterStats.reasons`, `AcceptedSet.readFile`), so later
   readers do not "fix" them into the locked path nor mutate them.
5. **Hand off via channel or goroutine spawn.** The suffix tree is built by
   one goroutine and searched read-only by many; the happens-before edges
   (channel close, `go` statement) are the entire proof. Never add a write
   path to the tree after search starts.

Regression tests: `cache/clear_race_test.go`
(`TestClearConcurrentWithGets`, `TestConcurrentMixedAccess`) — run the suite
with `go test -race ./...` to re-verify.

## BDD Tests (Ginkgo/Gomega)

Location: `bdd/` directory. Helpers in `internal/testutil/bdd.go`.

Key helpers: `NewBDDTestSetupForGinkgo()`, `CreateTestFiles()`, `CreateDuplicateFiles()`, `RunArtDupl()`, `RunArtDuplOnDir()`, `RunArtDuplWithStdin()`, `Cleanup()`.

Covers: CLI commands, config files, filtering, sorting, stats subcommand, plumbing output, SDK workflows.

```bash
go test -v ./bdd          # Run BDD tests
go test -v ./bdd -run "..." # Specific test
```

## Benchmarks

```go
func BenchmarkFunction(b *testing.B) {
    b.ReportAllocs()
    setupData := prepareTestData()
    b.ResetTimer()
    for b.Loop() {
        ImportantFunction(setupData)
    }
}
```

```bash
go test -bench=. ./...          # Run all benchmarks
go test -bench=. -benchmem ./... # With allocation reporting
```

## Fuzzing

```go
func FuzzSerialize(f *testing.F) {
    f.Add("package main\nfunc main() {}")
    f.Fuzz(func(t *testing.T, input string) {
        node := Parse(input)
        tokens := Serialize(node)
        if len(tokens) == 0 && len(input) > 0 {
            t.Errorf("empty tokens for non-empty input")
        }
    })
}
```

```bash
go test -fuzz=FuzzParseBytes -fuzztime=10s ./syntax/templ/  # Run fuzz tests
go test -fuzz=FuzzParseBytes -fuzztime=60s ./syntax/templ/  # Longer duration
```

## Coverage

Target: 80% minimum.

```bash
go test -coverprofile=coverage.out ./...   # Tests with coverage
go tool cover -html=coverage.out           # HTML coverage report → browser
go tool cover -func=coverage.out           # Summary in terminal
```

**Trend tracking**: `scripts/check-coverage.sh` snapshots coverage into
`docs/benchmarks/coverage-baseline.txt` (test-only packages excluded); compare
across waves to catch erosion — the baseline is advisory (trend signal), not a
per-package gate.

## Debugging a Missed Clone: The 10-Line Fixture Pattern

When a detection question arises ("why is this clone missed?"), a synthetic
fixture answers it deterministically in seconds — reading token dumps of real
code does not (this cost a full diagnostic round before ADR-0023). Recipe:

```bash
mkdir -p /tmp/detq && cd /tmp/detq
printf 'module detq\n\ngo 1.26\n' > go.mod

# Two functions sharing a skeleton with one divergent statement
cat > a.go <<'GO'
package detq

func fa(items []int) int {
	total := 0
	for _, it := range items {
		total += it
		total *= 2
	}
	return total
}
GO
cat > b.go <<'GO'
package detq

func fb(items []int) int {
	sum := 0
	for _, it := range items {
		sum += it
		sum *= 3
	}
	return sum
}
GO

go build -o /tmp/art-dupl ./cmd/art-dupl   # from the art-dupl repo
/tmp/art-dupl -t 1 --no-actionability --show-suppressed .
/tmp/art-dupl --dump-tokens a.go           # inspect the emitted token stream
```

`--dump-tokens` shows what actually enters the suffix tree: each `true`
statement row is one token; statements you expected but do not see are the
masking suspect. Encode the finding permanently as a spec in
`bdd/nested_block_clone_test.go` (or a unit test in
`syntax/nested_statement_serial_test.go`) so the behavior can never silently
regress. A/B pairs whose statements differ ONLY in literal values
(`n += 1` vs `n += 2`) are token-identical in semantic mode and get rejected
by the cyclic-pattern check — make fixture statements differ in shape
(operator), not just in literal.

### The fixture must fire in the core tool first

Rule for every E2E/BDD fixture (gotcha from the core-lane arc, 2026-09-25):
before encoding a fixture into `bdd/` or a consumer-side test, run it through
the core tool directly and watch the group APPEAR:

```bash
/tmp/art-dupl -t 1 --no-actionability --show-suppressed /tmp/detq
```

A fixture that does not fire in the core tool tests nothing — the E2E assertion
then passes (or fails) for reasons unrelated to the behavior under test, and
the suite grows green noise. Order of operations:

1. Core tool fires on the fixture (`-t 1 --no-actionability`) — detection is real.
2. Core tool fires at the FLAG CONFIGURATION the E2E uses (default `-t 5` needs
   ≥6 duplicated flat statements; nested-body-only duplication may not clear it).
3. Only then write the BDD spec, asserting on the group's shape (files, line
   counts, hash), not just "exit code 0".

If step 1 passes but step 2 does not, the fixture is wrong for the threshold —
do not weaken the assertion to compensate; reshape the fixture.

## Platform-Correct Expectations

A test that builds expected paths must build them the way the crawl does, or it
is green on the author's machine and red on windows only (the crawl-pruning
lesson of 2026-10-24 to 2026-11-24, AGENTS.md):

- Build expectations with `filepath.ToSlash(filepath.Join(...))`; crawl and walk
  output is slash-normalized.
- Never put a NUL byte into a path probe: windows `filepath` rejects it
  (`Abs: invalid argument`).
- Compare resolved paths (`filepath.EvalSymlinks` on both sides); macOS maps
  `/var` to `/private/var`.
- On windows a file carries no exec bit; test executability by name only there.

## Running Tests

```bash
export GOEXPERIMENT=jsonv2    # Required for encoding/json/v2
go test ./...                               # All tests
go test -race ./...                         # With race detector
go test $(go list ./... | grep -v /bdd)     # Unit tests only (excludes BDD)
go test ./cmd/... ./bdd/...                 # Integration tests only
golangci-lint run --timeout 5m ./...        # Lint
nix flake check                             # Full CI (format + lint + test)
```

## Self-Test Gate

The `self-test` Nix check enforces the **zero-duplication invariant**: art-dupl must detect zero clones in its own source at threshold 1.

```bash
nix build .#checks.x86_64-linux.self-test
```

This builds art-dupl, runs `art-dupl -t 1 --plumbing .` on the full source tree, and fails if any output is produced. The invariant means: **art-dupl must never ship with duplication that it itself can detect**. If this check fails, either fix the duplication or lower the detection sensitivity (but prefer fixing the duplication).

## Error Gates and Error Assertions

Errors are coded (`github.com/larsartmann/go-error-family`, ADR-0031): each carries a family and a stable `prefix.name` code. Assert on the code/family/shape, never on message text or a type assertion:

- `errors.Is(err, ErrX)` — matches a sentinel (code AND family); test sentinels are built with `errorfamily.New<Family>("code", "message")`.
- `errorfamily.Code(err) == "prefix.name"` — matches a code.
- `errorfamily.Classify(err) == errorfamily.<Family>` — matches a family.
- `errors.AsType[T](err)` — matches a shape (never a bare `err.(T)` on an error).

Gates (each runs in every `go test ./...`; the error gate also in `scripts/session-start.sh` and `.githooks/pre-commit`):

- `internal/errorgate/` — forbids `errors.New`/`errors.Join`/`fmt.Errorf` in production code, and that every code has exactly one family with non-empty terminal codes (`TestProductionCodeCarriesCodedErrors`, `TestEveryCodeHasOneFamily`, `TestTerminalCodesAreNotEmpty`).
- `erraudit lint ./... --max` (a step of `scripts/check-boundary.sh`) — exits 0 with no disable flag.
- `cmd/error_templates_test.go` — every terminal code has a well-formed template and hint (`TestErrorTemplatesCoverEveryTerminalCode`, `TestErrorTemplatesAreWellFormed`, `TestErrorHint`); `cmd/exit_codes_test.go` pins the exit-code rules.

The error reference `docs/ERROR_REFERENCE.md` is generated, never edited by hand; regenerate the golden with `go test ./cmd/ -run TestErrorReferenceGolden -update-error-reference`. In TEST files only, stdlib `errors.New`, `fmt.Errorf`, and `errors.Join` are allowed — the production gate above forbids them in non-test code.

## Mutation Scan

`scripts/mutation-scan.sh` runs gremlins (`github.com/go-gremlins/gremlins`, pinned at v0.10.0) over `suffixtree/`, `hash/`, `job/` and `syntax/` once a month (the decision of 2026-12-22, with the first report: `docs/research/2026-12-22_mutation-testing-spike.md`). gremlins writes mutants into the source files, so the script runs it on a detached worktree under `~/.cache/art-dupl/mutation/`, never on the checkout.

```bash
scripts/mutation-scan.sh                                            # the five packages
scripts/mutation-scan.sh --packages "./suffixtree/... ./hash/..."   # a subset
scripts/mutation-scan.sh --self-test                                # hermetic, the flake check mutation-scan
```

The report lands under `~/.cache/art-dupl/mutation/<date>_<hour-minute>/`. The script refuses a machine whose one-minute load is above 28 (`--force` overrides): a loaded machine turns slow test runs into false timeouts. It prints one row per package (`killed`, `lived`, `hung`, `not covered`, and `efficacy`, which is killed over killed plus lived) and every mutant that was not killed; a row's package comes from the mutant's id, which names the file from the repository root, where the tool's own file name is relative to the package pattern it was given. A lived mutant is a verdict to triage, never a failure of the script:

- **A real test gap gets a test.** The first report lists the behavioral gaps of the `syntax` packages with the test that closes each.
- **An equivalent mutant is recorded with the invariant** that makes it unobservable: a discarded return value, an order-only sort key, a log line.
- **Hung** means the tests did not finish with the mutant; the test timeout of any CI run catches it without an assertion.

Four rules from the spike for tests that mutation testing can trust:

- An idempotency check kills nothing: a serialization compared with a second call under the same limit passes under every wrong limit. Assert the content of the stream.
- One input cannot tell a sum from an assignment (`stats.LinesCount += lines`). Count over two inputs of different length.
- A bound on a printed number must bracket the runtime's own value. A mutant that prints bytes where megabytes belong sits under a loose "below a million" line.
- gremlins runs the tests of the mutated package only. Code that only another package's tests exercise reads as `not covered` (`syntax/semantic.go` through the tests of `syntax/golang`).
