# How to Use art-dupl - A Practical Guide

**Last Updated:** 2026-12-31 (Stage Timing: the combined-mode pass rows and the `search-wait` row of a `--json-out` run; previous, 2026-12-18: provider section names the coverage evidence, run properties and relative IDs; Stage Timing section with the measured Kubernetes example; `--json-out` on `check` and `stats`; `--timing` module rows)

This guide provides practical examples and workflows for using **art-dupl** effectively in real-world scenarios.

## Table of Contents

1. [Quick Start](#quick-start)
2. [Basic Workflows](#basic-workflows)
3. [CI/CD Integration](#cicd-integration)
4. [Advanced Scenarios](#advanced-scenarios)
5. [Output Interpretation](#output-interpretation)
6. [Best Practices](#best-practices)

## Quick Start

### Installation

```bash
# Install directly
go install github.com/LarsArtmann/art-dupl/cmd/art-dupl@latest

# Or build from source
git clone https://github.com/LarsArtmann/art-dupl.git && cd art-dupl
go build ./cmd/art-dupl
```

### First Analysis

```bash
# Analyze current directory
./art-dupl

# See what's happening
./art-dupl -v
```

## Basic Workflows

### 1. Finding Large Duplicates

For meaningful refactoring opportunities, focus on larger code blocks:

```bash
# Find only substantial duplicates (50+ tokens)
./art-dupl -t 50

# Even larger for architectural issues
./art-dupl -t 100
```

### 2. Creating Reports

#### HTML Report for Review

```bash
# Generate comprehensive HTML report
./art-dupl --html -t 30 > dupl_report.html

# Open in browser
open dupl_report.html  # macOS
xdg-open dupl_report.html  # Linux
```

When stdout is a **terminal** (no redirection), `--html` automatically writes
the report to `art-dupl-report.html` in the current directory and prints a
notice — raw HTML on a terminal is unreadable. Redirect or pipe stdout, or pass
`--html-out <path>`, to control the destination explicitly:

```bash
./art-dupl --html -t 30                 # terminal → art-dupl-report.html + notice
./art-dupl --html -t 30 | cat           # pipe → stdout
./art-dupl --html -t 30 --html-out r.html  # explicit file, no notice
```

#### JSON for Automation

```bash
# JSON output with statistics
./art-dupl --json -t 20 > dupl_report.json

# Pretty-print JSON
./art-dupl --json -t 20 | jq '.' > dupl_report_pretty.json
```

Each entry in `clone_groups` carries an `anchor_id` that matches the HTML
report's deep-link anchor for the same group, so cross-format links (issue
references, dashboards) stay valid regardless of sort order. The minimal
`--simple-json` and `--plumbing` outputs deliberately omit it.

#### Human Report Plus Machine-Readable List (One Scan)

`--json-out <file>` writes the JSON document as a second render target from the
**same analysis** as the primary format, so a triage list never costs a second
scan of the tree:

```bash
# HTML for the human, JSON for triage — one crawl, one detection pass
./art-dupl --html --json-out triage.json -t 1 --type-aware ./src

# Also works when the primary format is text
./art-dupl --json-out triage.json -t 5 ./src
```

`--json-out` renders exactly what `--json` alone would for the same matches,
suppression settings, and `--sort` order (same `clone_groups[].hash` set, same
`anchor_id` values the HTML report deep-links to). The analysis runs once;
only the print phase is paid twice, once per target. It creates missing parent
directories, mirroring `--html-out`. It cannot be combined with modes that
never render clone groups (`--all`, `--dump-tokens`, `--list-patterns`,
`--recommend-threshold`, `--diff-report`), and it refuses a path that collides
with `--html-out` (or with the terminal HTML report path), so one write never
overwrites the other.

`check` and `stats` honor `--json-out` too, from the groups each command has
already built (never a second scan): `check --json-out triage.json` writes the
`check --json` document (the new groups plus the `baseline` block) beside the
text report, and `stats --json-out stats.json` writes the statistics document
`stats --format json` prints. `check` refuses a sidecar path that names its
baseline file, `stats` one that names `--output-file`, and every command
refuses `--json-out -`, because stdout carries the primary report.

### 3. Analyzing Specific Code

#### Target Directories

```bash
# Analyze only source code (exclude tests)
./art-dupl ./cmd ./internal -t 30

# Analyze specific package
./art-dupl ./internal/handlers -t 25
```

#### Target File Types

```bash
# Analyze test files only
find . -name '*_test.go' | ./art-dupl --files -t 20

# Analyze generated files separately
find . -name '*_gen.go' | ./art-dupl --files -t 50
```

Test files (`*_test.go`) are excluded by default (`ignoreFiles` default,
see the config example below). Pass `--include-tests` to analyze them
normally, overriding that default for a single run:

```bash
# Include test files in the analysis
./art-dupl --include-tests -t 10 ./...
```

When test files are in the analysis, two rules keep the noise down:
`--test-threshold` (default `max(30, threshold)`) and `--suppress-test-low`
(on by default). Both apply to a group only when every clone of it is in a
test file. A group with one clone in production code is judged by the normal
rules and shown (since 2026-12-22).

#### Reading File Paths from stdin

`--files` (`-f`) reads newline-delimited file paths from stdin instead of walking a
directory tree, so any path-selection tool composes cleanly:

```bash
# Analyze test files only
find . -name '*_test.go' | ./art-dupl --files -t 20

# Analyze files changed on this branch
git diff --name-only main | grep '\.go$' | ./art-dupl --files -t 10

# Same list, with the repository's .gitignore rules applied to it
find . -name '*.go' | ./art-dupl --files .
```

Four behaviors worth knowing:

- **Ctrl+C cancels everything, cleanly.** The stdin scanner and the whole
  pipeline share one context: interrupting mid-read closes the reader,
  aborts parsing, and exits with code 130 (`interrupted`), leaving no
  half-written output.
- **Normal filtering still applies** to stdin paths: the generated-code
  filter, `--only <type>`, and exclude patterns all run, and the usual
  unmatched `--include-pattern`/`--exclude-pattern` warnings print when
  stdin reaches EOF. Paths are matched slash-normalized (a leading `./`
  is trimmed).
- **A positional path is not walked under `--files`; it names the ignore
  root.** The list comes from stdin alone. A positional path such as the `.`
  in `find . -name '*.go' | ./art-dupl --files .` tells art-dupl where to
  read `.gitignore` files from (that directory and its parents), and the rules
  found there drop matching piped paths, exactly as the directory walk would.
  Without a positional path the current directory is that root;
  `--include-ignored` switches the rules off. (Since 2026-12-19: before,
  piped paths bypassed every `.gitignore` rule whatever the arguments.)
- **An empty pipe is not silent.** When stdin holds no path, art-dupl prints
  `warning: --files read no paths from stdin; pipe a newline-delimited file list or pass paths as arguments`
  and still exits 0 with zero clone groups: a broken pipeline stays visible
  instead of looking like a clean scan.

## Smart Filtering

art-dupl automatically filters common generated code patterns:

```bash
# Generated code is filtered by default:
# - SQLC (.go files in sqlc-managed directories)
# - Templ (*_templ.go generated files)
# - Protobuf (.pb.go files)
# - Mockgen (mockgen-generated files)
# - Stringer (stringer-generated files)
# - Deepcopy (Kubernetes deepcopy-gen output, including marker-less deepcopy.go files)
# - Swagger-doc (Kubernetes gen_swagger *_swagger_doc_generated.go files)
# - Generic (any file with "Code generated by" comment)

# Override: include specific generated types
art-dupl --include-generated sqlc ./src
art-dupl --include-generated templ ./src
art-dupl --include-generated protobuf ./src
art-dupl --include-generated mockgen ./src
art-dupl --include-generated stringer ./src
art-dupl --include-generated deepcopy ./src
art-dupl --include-generated swagger-doc ./src
art-dupl --include-generated generic ./src

# Include multiple generated types at once
art-dupl --include-generated sqlc,templ ./src

# Include all generated code
art-dupl --include-generated all ./src

# Custom include/exclude patterns
art-dupl --include-pattern "vendor/*" ./src
art-dupl --exclude-pattern "*_test.go" ./src
```

### Pattern Semantics and Zero-Match Warnings

`--exclude-pattern` values are **globs, not regular expressions**:

- `*` matches any run of characters except `/`
- `**` matches across directory separators (any depth)
- A pattern without a separator (e.g. `*_test.go`) matches the file name at any depth
- A pattern with a separator (e.g. `gen/*.go`, `**/mocks/*.go`) matches against the path relative to the analyzed root

Because a regex-style pattern like `.*_gen\.go` silently matches nothing as a glob,
art-dupl warns on stderr when a `--exclude-pattern` matches no candidate file:

```bash
art-dupl --exclude-pattern ".*_gen\\.go" ./src
# warning: --exclude-pattern ".*_gen\\.go" matched no files — patterns are globs
# (e.g. "**/gen/*.go", "*_mock.go"), not regular expressions
```

A warning means the pattern is either a typo or written as a regex; replace it
with the glob equivalent (usually: drop the leading `.*`, escape nothing,
use `**/` for depth). The warning is advisory — the run still succeeds.

### .gitignore Honoring

art-dupl excludes files matching `.gitignore` patterns by default. It walks up
the directory tree to find all `.gitignore` files and supports globs, directory-only
patterns (trailing `/`), anchored patterns (leading `/`), and negation (`!`):

```bash
# .gitignore patterns are honored automatically
art-dupl ./src

# Override: analyze files even if .gitignore excludes them
art-dupl --include-ignored ./src
```

### Example/Demo Directory Exclusion

art-dupl excludes `examples/`, `demo/`, and `demos/` directories by default.
These typically contain throwaway scripts that inflate false-positive counts
without providing refactoring value:

```bash
# Default: examples/ and demo/ are excluded
art-dupl ./src

# Override: include example/demo directories in analysis
art-dupl --include-examples ./src
```

### Showing Suppressed Groups

Use `--show-suppressed` to surface clone groups that would normally be filtered
by actionability patterns, min-lines, test-threshold, or accept directives.
This is primarily useful for calibration — measuring recall (false negatives)
by seeing what the tool suppresses:

```bash
# Show all groups including suppressed ones (with [non-actionable] badges)
art-dupl --show-suppressed --explain ./src
```

### Line-Count Filtering

Use `--min-lines` to suppress clone groups that span fewer than N source lines.
A group is suppressed if ANY clone in the group is shorter than the threshold:

```bash
# Only report clones spanning 5+ lines
art-dupl --min-lines 5 ./src

# Combine with threshold for stricter filtering
art-dupl -t 10 --min-lines 10 ./src
```

### Debugging Token Output

Use `--dump-tokens` to inspect the serialized token stream without running
clone detection. Output is tab-separated: filename, byte offset,
`line:col` source position (multi-line statement tokens append
`-endline:endcol`), type, name, statement flag:

```bash
art-dupl --dump-tokens ./src/file.go
# sample.go  14  3:1-3:25  62  add  false
```

Positions make it easy to map a stream range back to source lines when
debugging false negatives/positives.

### Stage Timing (`--timing`)

Use `--timing` to see where a run spends its time. Every row says what it
measures: active rows sum goroutine busy time across workers and can exceed the
total, wall rows are elapsed time and may overlap.

```bash
art-dupl --timing --type-aware ./src
# ⏱️  Stage timing:
#      (parse/serialize/tree-build sum active time across workers; phases are wall and may overlap)
#   crawl         45ms   wall; includes back-pressure while feeding parsers
#   parse        360ms   active, summed across workers
#   type-load     1m34s  wall; go/packages type check (--type-aware/--suggest-generics)
#        …k8s.io/component-base  1m15s   122/187 files typed
#        …k8s.io/mount-utils        12s     7/19 files typed
#   ingest        1m34s  wall; type-load + crawl+parse+serialize+build overlapped
#   search         79ms  wall; includes print back-pressure
#   search-wait    76ms  wall; output phase waiting for the search to finish
#   print           4ms  wall; formatting and writing after the last match arrived
#   total         1m34s  wall
#   allocations: 6131752 objects, 974 MiB total, 126 GC cycles, 25ms GC pause
#   peak memory: 231 MiB resident (process high-water mark)
```

- `type-load` and its module rows appear only with `--type-aware` or
  `--suggest-generics`: one row per Go module, slowest first (at most ten, the
  rest are counted), with how many of the module's files were typed. A file
  without type information is a test file, is built for another platform, or
  has no package clause; `--verbose` lists each one with its reason. Type
  checking is 10-100x slower than parsing, so on a multi-module tree this
  phase is usually the whole run.
- `search-wait` and `print` split the output phase: `search-wait` is the time
  the output phase waited for the search to deliver its last match, `print`
  is the formatting after it. A large `search-wait` means the search is the
  cost, not the output.
- `peak memory` is the high-water mark of the process's resident memory (Linux
  and macOS; omitted on Windows).

Combined mode (`--type-aware` with `--suggest-generics`) runs two passes over
one type load, and the report tells them apart: one indented row per pass
under `parse`, `serialize` and `tree-build`, beside their sum. `search` is
one wall span over both searches, which run at the same time, so the phase
rows add up to `total`.

```bash
art-dupl --timing --type-aware --suggest-generics ./src
# ⏱️  Stage timing:
#      (parse/serialize/tree-build sum active time across workers; phases are wall and may overlap)
#      (indented pass rows are one pass's share of the stage above them)
#   crawl         108ms   wall; includes back-pressure while feeding parsers
#   parse         1.311s  active, summed across workers
#        type-aware        652ms
#        type-erased       659ms
#   type-load     37.318s  wall; go/packages type check (--type-aware/--suggest-generics)
#   ingest        37.661s  wall; type-load + crawl+parse+serialize+build overlapped
#   search        5.332s   wall; includes print back-pressure
#   search-wait   5.332s   wall; output phase waiting for the search to finish
#   print         249ms    wall; formatting and writing after the last match arrived
#   total         43.253s  wall
```

A `--json-out` run records `search-wait` as well: its output phase starts by
draining the match stream, and until 2026-12-31 that wait was recorded
nowhere.

Benchmark baselines committed under `docs/benchmarks/` use this report;
allocation counts (not wall time) are the deterministic comparison metric
on noisy machines.

### Quiet and Color Control

```bash
# Suppress progress messages (for CI/piped output)
art-dupl --quiet ./src
art-dupl -q ./src
```

`--quiet` suppresses progress output only. Misconfiguration diagnostics —
the "matched no files" warnings for `--exclude-pattern`/`--include-pattern`
— always print to stderr, because in CI they are the only signal that a
pattern is doing nothing.

```bash
# Disable colored output
art-dupl --no-color ./src

# Or via environment variable
NO_COLOR=1 art-dupl ./src
```

### Parallel Search

Art-dupl offers two levels of parallelism controlled independently:

```bash
# --workers: parallel file parsing (0 = auto-detect CPU cores, default)
art-dupl --workers 0 ./src

# --search-workers: parallel suffix tree search (0 or 1 = sequential, default)
#                 Values >1 dispatch root-level subtrees to concurrent goroutines.
#                 Results are identical to sequential mode (only output order may differ).
art-dupl --search-workers 4 ./src

# Combine both for maximum throughput on large codebases
art-dupl --workers 0 --search-workers 4 ./large-monorepo
```

**When to use `--search-workers`:** The suffix tree search phase can be CPU-intensive
on large codebases. Setting `--search-workers` to 2-8 (matching available cores)
typically speeds up analysis without changing results. Use `0` or `1` for sequential
mode, which has lower memory overhead and is easier to profile.

> **Note:** Ukkonen's suffix tree construction is inherently sequential and cannot
> be parallelized. Only the search phase benefits from `--search-workers`.

**A third level, `--type-load-workers`:** only `--type-aware`, `--suggest-generics` and the combined
mode load type information, and they load it module by module (one `go.mod` root at a time).
By default the modules load one after another. With `--type-load-workers 4`, four modules are
typed at once:

```bash
art-dupl --type-aware --type-load-workers 4 ./monorepo
```

The result is the same as with one worker; only the time changes. Several type checks run at
once, so memory use rises with the number of workers. On a tree with a single module the flag
has no effect.

### Exit Codes

| Code | Meaning                                                                                                                                                                                                   | Example                                                                    |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| 0    | Success (clones may or may not be found)                                                                                                                                                                  | A clean run that prints the report and exits                               |
| 1    | Everything else: an entry that could not be read during the crawl (`path.read`), or `check` finding new clones (an answer, not a misconfiguration)                                                        | `art-dupl check . -t 15` reports a clone group that is not in the baseline |
| 2    | A wrong invocation: a refused flag or config file (codes starting with `usage.` or `config.`), a flag the parser rejected, a missing path, a malformed config file, or a baseline that cannot be compared | `art-dupl --threshold 0 .` refuses a threshold below 1                     |
| 3    | An internal pipeline failure (family Orchestration)                                                                                                                                                       | The analysis pipeline itself failed — please report it                     |
| 130  | The run was canceled (Ctrl+C) or its time limit passed                                                                                                                                                    | Interrupting a long run with Ctrl+C                                        |

**Reading an error:** every coded error prints its code in square brackets (for
example `[rejection:usage.threshold]`), followed by a `Fix:` line and a
`Way out:` line. The full list of codes lives in
[`docs/ERROR_REFERENCE.md`](docs/ERROR_REFERENCE.md).

```text
  ERROR  
  Configuration validation failed (paths: [.]): [rejection:usage.threshold] threshold must be >= 1: 0 (use --
  threshold/-t with a value of 1 or higher; default is 5).
Fix: Pass a value of 1 or higher, for example --threshold 5.

Way out: Run without --threshold to use the default 5.
```

## CI/CD Integration

### GitHub Actions Example

```yaml
name: Code Duplication Check
on: [push, pull_request]

jobs:
  art-dupl-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
      - name: Set GOEXPERIMENT
        run: echo "GOEXPERIMENT=jsonv2" >> $GITHUB_ENV

      - name: Install art-dupl
        run: go install github.com/LarsArtmann/art-dupl/cmd/art-dupl@latest

      - name: Run art-dupl analysis
        run: |
          art-dupl --json -t 30 > dupl_report.json
          TOTAL_CLONES=$(jq '.summary.total_clones' dupl_report.json)
          echo "Found $TOTAL_CLONES code clones"

          # Fail if too many duplicates
          if [ "$TOTAL_CLONES" -gt 50 ]; then
            echo "Too many code duplicates: $TOTAL_CLONES"
            exit 1
          fi
```

### Pre-commit Hook

```bash
#!/bin/sh
# .git/hooks/pre-commit

echo "Running duplication check..."
art-dupl --json -t 25 > /tmp/dupl_check.json
CLONES=$(jq '.summary.total_clones' /tmp/dupl_check.json)

if [ "$CLONES" -gt 10 ]; then
  echo "⚠️  Found $CLONES code clones. Consider refactoring before committing."
  echo "Run 'art-dupl --html -t 25 > report.html' to see details."
  exit 1
fi
```

## Advanced Scenarios

### 1. Using Configuration Files

Create `dupl.json` for team consistency:

```json
{
  "threshold": 30,
  "outputFormat": "json",
  "paths": ["./cmd", "./internal"],
  "includeVendor": false,
  "ignoreFiles": ["*_test.go", "*_mock.go", "*_gen.go"],
  "verbose": true,
  "outputFile": "reports/art-dupl.json"
}
```

```bash
# Use configuration
./art-dupl --config dupl.json

# Override specific settings
./art-dupl --config dupl.json -t 50 --html
```

### 2. Progressive Refactoring Workflow

```bash
# Step 1: Get baseline
./art-dupl --json -t 15 > baseline.json
echo "Baseline: $(jq '.summary.total_clones' baseline.json) clones"

# Step 2: Focus on largest duplicates first
./art-dupl -t 100 --html > large_clones.html

# Step 3: After refactoring, measure improvement
./art-dupl --json -t 15 > after_refactor.json
echo "After: $(jq '.summary.total_clones' after_refactor.json) clones"

# Step 4: Compare
echo "Improvement: $(jq '.summary.total_clones' baseline.json) → $(jq '.summary.total_clones' after_refactor.json')"
```

### 3. Monitoring Technical Debt

```bash
#!/bin/bash
# art-dupl_monitor.sh - Monthly technical debt report

DATE=$(date +%Y-%m)
REPORT_DIR="reports/$DATE"
mkdir -p "$REPORT_DIR"

# Generate different views
./art-dupl --json -t 15 > "$REPORT_DIR/all_clones.json"
./art-dupl --json -t 50 > "$REPORT_DIR/large_clones.json"
./art-dupl --html -t 30 > "$REPORT_DIR/detailed_report.html"

# Extract metrics
ALL_CLONES=$(jq '.summary.total_clones' "$REPORT_DIR/all_clones.json")
LARGE_CLONES=$(jq '.summary.total_clones' "$REPORT_DIR/large_clones.json")
FILES_ANALYZED=$(jq '.summary.files_analyzed' "$REPORT_DIR/all_clones.json")

echo "=== $DATE Duplication Report ==="
echo "Files analyzed: $FILES_ANALYZED"
echo "All clones (15+ tokens): $ALL_CLONES"
echo "Large clones (50+ tokens): $LARGE_CLONES"
echo "Duplication ratio: $(echo "scale=2; $ALL_CLONES / $FILES_ANALYZED" | bc) per file"
```

### 4. Incremental Analysis and Cache Statistics

`--incremental` caches parsed ASTs keyed by file content hash, so unchanged files skip parsing on re-runs:

```bash
# First run populates the cache, second run hits it
art-dupl --incremental ./src
art-dupl --incremental ./src

# See cache effectiveness inside the stats subcommand (text, JSON, or CSV)
art-dupl stats --incremental ./src
```

The stats output gains a `Cache:` section reporting this run's hit rate, hits/misses (per file), in-memory LRU hits, and cached entry count. All values are run-scoped — a fresh run on a warm cache reports 100%. Without `--incremental`, the section is omitted entirely.

**Not a speed-up yet.** Measured on 2026-12-22: a run with `--incremental` is slower than one
without it at every size measured (54.2s against 2m26s with a warm cache on a tree of
3,443 files), because the search takes longer on nodes read from the cache. Until that
is fixed, leave the flag out when you want a fast run; the numbers are in
[`docs/PERFORMANCE.md`](docs/PERFORMANCE.md).

### 5. Type-Aware Detection

Type-aware mode uses `go/types` to encode each local variable's static type into its hash.
This eliminates false positives where the same method name has different receiver types
(e.g., `time.Time.String()` vs `*big.Int.String()`):

```bash
# Enable type-aware mode (requires semantic mode, which is the default)
art-dupl --type-aware -t 15 ./src

# Combine with threshold for maximum precision
art-dupl --type-aware -t 30 ./src
```

**Tradeoffs:**

- 10-100x slower than syntax-only analysis (full type checking via `go/packages`)
- Compatible with `--incremental` (type data is threaded through the incremental parser)
- Falls back gracefully to syntax-only if type checking fails (missing dependencies, etc.)

### Combined Mode (`--type-aware --suggest-generics`)

Passing both flags runs the two analyses together over **one shared type-check**
(ADR-0026): a type-aware pass reports exactly-duplicated code (identical types),
and a type-erased pass reports cross-type families as generics candidates:

```bash
# Both analyses in one run: exact duplicates AND generics opportunities
art-dupl --type-aware --suggest-generics -t 5 ./src
```

Semantics:

- Type-erased families are kept only with ≥2 divergent type positions (the
  generics-candidate structure). Zero-divergence families are exact duplicates
  of type-aware groups (not reported twice); single-position divergence is the
  receiver noise `--type-aware` exists to eliminate.
- A family with a same-type pair plus a divergent member reports BOTH the pair
  (actionable now) and the full family (extract to generic).
- Actionability, line gates, and accept directives apply identically to both passes.
- Cost: one type-check + two cheap parse/tree passes (NOT two type-checks).

### Generics-Extraction Enhancer (`--suggest-generics`)

Highlights clones where the algorithm is identical but local variable types differ across instances — the class of duplication that Go generics can eliminate. Uses type-erased hashing so structurally-identical functions on different types still match, then classifies by comparing type information at corresponding positions.

**Enhancer, not filter**: All clone groups are shown. Generics candidates are annotated with a `generics:` hint line and a suggestion. Use `--min-tokens` or `--threshold` to reduce noise.

**Reuse vs extract**: when every type divergence in a candidate is an instantiation of one generic that already exists in the analyzed code (`Box[int]` vs `Box[string]` with `type Box[T any]` declared), the suggestion is `Reuse existing generic Box[T1]` — pointing at the existing parameterization instead of proposing a new abstraction. Any other divergence shape keeps the `Extract to generic function` suggestion.

```bash
# Highlight generics-extraction candidates among all clones
art-dupl --suggest-generics -t 1 ./src

# Combine with --explain for detailed hints
art-dupl --suggest-generics -t 1 --explain ./src

# JSON output includes generics_candidate and generics_hint fields
art-dupl --suggest-generics -t 1 --json ./src
```

**Tradeoffs:**

- Same ~100x slower as `--type-aware` (full type checking required)
- Combine with `--type-aware` to run BOTH analyses in one pass over one shared type-check (see "Combined Mode" below)
- INVALID with `--exact` or `--structural`: these modes make the type-divergent grouping the enhancer needs impossible, so the combination is rejected with a coded error instead of silently paying the slow parse for zero candidates
- Candidates require ≥2 distinct positions with differing types and ≥4 lines per instance (tune or disable with `--suggest-generics-min-lines`, `0` disables the line gate)
- Use `--min-tokens` to filter noise from small clone groups
- Output shows `generics:` hint line with type differences (text), `generics_candidate`/`generics_hint` fields (JSON), or result properties (SARIF). When every divergence is a type-argument pair of one generic (`list[int]` vs `list[string]`), the hint reads `differs only in generic instantiation` instead of listing the types as unrelated differences.

```bash
# Only annotate candidates where every instance spans at least 10 lines
art-dupl --suggest-generics --suggest-generics-min-lines 10 -t 1 ./src
```

### Token-Count Filtering (`--min-tokens`)

Suppresses clone groups where any clone has fewer than N tokens. Complements `--threshold` (statement-based) and `--min-lines` (line-based) for fine-grained noise control.

```bash
# Suppress clones with fewer than 15 tokens
art-dupl --min-tokens 15 -t 1 ./src

# Combine with suggest-generics to surface type-divergent clones
art-dupl --suggest-generics --min-tokens 20 -t 1 ./src
```

## Accepting Clone Groups

> See [`docs/WORKFLOW.md`](docs/WORKFLOW.md) for the full zero-false-positive workflow guide, including confidence tiers and accept-directive best practices.

When you review a clone group and decide it is intentional (not harmful duplication),
you can suppress it permanently by adding an inline directive in the source code:

```go
func processOrder(o *Order) error {
	//art-dupl:accept
	if o == nil {
		return errors.New("nil order")
	}
	if o.ID == 0 {
		return errors.New("missing ID")
	}
	return nil
}
```

The `//art-dupl:accept` directive suppresses the entire clone group containing
the line where the directive appears. Place the directive inside the clone's
line range (between `LineStart` and `LineEnd`).

### Hash-Specific Acceptance

For precision, include the group hash from the clone report:

```go
//art-dupl:accept a1b2c3d4e5f6
```

This only suppresses the group with hash `a1b2c3d4e5f6`. Other clone groups
overlapping the same lines are still reported. The hash must be a hex token —
group hashes are 16-char lowercase hex, and a non-hex single token after the
prefix (e.g. a sentence that merely mentions the directive) is ignored rather
than becoming an accept that can never fire.

### Stale Directive Warnings

After a text/HTML run, art-dupl warns when a hash-specific directive matched
NO clone groups this run:

```text
warning: stale //art-dupl:accept a1b2c3d4e5f6 at src/order.go:42 — matched no clone groups this run; remove it or update the hash
```

That almost always means the accepted code was edited since the directive was
written: the group's content hash changed under it, so the directive has been
silently dead ever since. Fix it by copying the fresh hash from a new report
or removing the directive. Machine formats (JSON, SARIF, LSP, plumbing, CSV) keep
a diagnostics-free stderr and never print this warning.

### Placement Near-Miss Hints

Directives are honored on any line within the clone's range or up to 5 lines
above `LineStart`. When a directive sits FARTHER above — but still within 10
lines of a group start — art-dupl recognizes the intent and says so:

```text
warning: //art-dupl:accept at src/order.go:42 sits 8 lines above a clone group starting at line 50 — outside the 5-line acceptance window; move the directive onto the flagged range or within 5 lines above it
```

The classic cause: placing the directive above a function's doc comment while
the flagged range begins inside the body. Like the stale-directive warning,
this hint prints only for text/HTML output and even under `--quiet`.

### Disabling Accept Directives

To see all clone groups regardless of accept directives (useful for auditing):

```bash
art-dupl --no-accept-directives ./src
```

### Showing Non-Actionable Clones

By default, art-dupl suppresses clones that match known boilerplate patterns (guard clauses, error propagation, RAII defers, etc.). To see ALL clones including boilerplate:

```bash
art-dupl --no-actionability ./src
```

Note: `--no-actionability` only un-filters output. Pattern evaluation still runs, and
generics candidacy stays pattern-gated — a pattern-matched group never becomes a
`--suggest-generics` candidate even under this flag. To make one pattern stop
matching entirely (including candidacy and the recorded label), disable it by label:

```bash
art-dupl --disable-pattern append-collector-tail ./src
```

### Explaining Clone Reports

To understand WHY each clone group was reported, use `--explain`:

```bash
art-dupl --explain ./src
```

This adds an explanation line after each clone group header showing the clone type, actionability verdict (and the specific boilerplate pattern if non-actionable), category, token/line counts, and extractability estimate:

```
found 3 clones:
  explain: type-2 | actionable | function | 25 tokens, 5 lines | extractable: ~15 lines saved across 3 sites
  fix: Extract to shared helper
  file1.go:10-20  | func process(data string) error {
  file2.go:15-25  | func handle(input string) error {
```

Clones in `.templ` files get templ-specific suggestions (component extraction
and parameterization wording instead of Go helper phrasing).

With `--format json`, `--explain` attaches the same information as a structured
`explanation` object on every clone (added 2026-09-29):

```json
{
  "filename": "file1.go",
  "line_start": 10,
  "line_end": 20,
  "clone_type": "type-2",
  "category": "function",
  "explanation": {
    "clone_type": "type-2",
    "actionability": "actionable",
    "category": "function",
    "tokens": 25,
    "lines": 5,
    "extractability": "~15 lines saved across sites",
    "suggestion": "Extract to shared helper"
  }
}
```

The flat `non_actionable_pattern` field stays for backward compatibility; prefer
`explanation.pattern` in new consumers. Without `--explain`, the object is omitted.

### How It Works

- Directives are scanned lazily: only files containing clones are read.
- Each file is scanned at most once per run (cached).
- The directive must be on a line within the clone's reported line range.
- The directive is recognized in any `//` comment: standalone lines, trailing inline comments (`code(); //art-dupl:accept`), and the gofmt-canonical form with a space (`// art-dupl:accept`). Block comments (`/* */`) are not scanned.

### Directives in Templ Markup

In `.templ` files, two directive forms work inside markup (issue #9):

```templ
templ Badges(label string, n int) {
	<div class="badges">
		// art-dupl:accept conditional-span twin (preferred)
		<span class="badge">{ label }{ fmt.Sprintf("%d", n) }</span>
		<!-- art-dupl:accept conditional-span twin -->
		<span class="badge">{ label }{ fmt.Sprintf("%d", n) }</span>
	</div>
}
```

- **`// art-dupl:accept ...` on its own line is the preferred form**: templ parses a line-leading `//` as a Go comment and drops it from the rendered output entirely — the suppression marker never reaches the browser. (A `//` after non-whitespace text on the same line is markup text and renders; keep the directive on its own line.)
- **`<!-- art-dupl:accept ... -->` is also recognized** (no nested `//` needed): browsers never display HTML comments, so nothing appears on the page. Note templ passes HTML comments through to the HTML source, so the marker text does ship in the page bytes — prefer the Go-comment form when that matters.
- Both forms support the same grammar: bare accept, `<hex>` hash precision, or a trailing description.

## Diff Reports

Track clone evolution over time by comparing current results against a baseline:

```bash
# Step 1: Record a baseline
art-dupl baseline . -t 15

# Step 2: After code changes, see what's new/suppressed/resolved
art-dupl --diff-report .art-dupl-baseline.json . -t 15

# JSON output for automation
art-dupl --diff-report .art-dupl-baseline.json --json . -t 15
```

The diff report shows three sections:

- **New**: clone groups not in the baseline (potential regressions)
- **Suppressed**: groups in the baseline that were filtered this run (actionability changes, threshold changes)
- **Resolved**: groups in the baseline that no longer appear (successful refactoring)

## Threshold Recommendation

Not sure what threshold to use? Let art-dupl suggest one:

```bash
# Get a threshold recommendation based on codebase size
art-dupl --recommend-threshold ./src

# Output:
# Analyzing 523 Go files...
# Test ratio: 0.42 (220 test files / 523 total)
# Recommended threshold: 10
# Rationale: Large codebase with moderate test ratio. Threshold 10 balances noise reduction with sensitivity.
```

The heuristic considers file count and test-to-production ratio. Use the suggestion as a starting point and adjust based on your domain.

## Controlling Actionability Patterns

art-dupl suppresses 20 known boilerplate patterns by default. You can selectively re-enable specific patterns:

```bash
# List all available pattern labels
art-dupl --list-patterns
# Output:
# signature-only
# interface-implementation
# interface-method
# raii-defer
# ... (20 total)

# Re-enable guard-clause clones (show them even though they match the pattern)
art-dupl --disable-pattern guard-clause ./src

# Disable multiple patterns
art-dupl --disable-pattern guard-clause --disable-pattern raii-defer ./src

# Disable ALL actionability filtering
art-dupl --no-actionability ./src
```

## YAML Configuration

In addition to JSON, art-dupl now supports YAML config files:

```yaml
# .artdupl.yml
threshold: 15
outputFormat: json
paths:
  - ./cmd
  - ./internal
includeVendor: false
verbose: true
```

```bash
# Auto-detected by extension
art-dupl --config .artdupl.yml ./src

# Works the same as JSON config
art-dupl --config dupl.json ./src
```

YAML config uses the same field names and tags as JSON. Internally it bridges to JSON to reuse all existing serialization hooks.

## HTML Report to File

Write the HTML report directly to a file (no shell redirection needed):

```bash
# Write and auto-open in browser
art-dupl --html-out report.html ./src

# Write without opening (for CI/headless)
art-dupl --html-out report.html --quiet ./src

# Clone groups have stable IDs for deep-linking
# Open report.html#group-a1b2c3d4 to jump directly to a group
```

## JSON Document to File

`--json-out <file>` writes the JSON document alongside any primary format, from
the same analysis:

```bash
# Human report on stdout, triage list in a file, one scan
art-dupl --html --json-out triage.json ./src

# Text output plus the machine-readable list
art-dupl --json-out triage.json -t 5 ./src

# The check's JSON (new groups plus the baseline block) beside its text report
art-dupl check --json-out triage.json ./src

# The statistics document beside the text statistics
art-dupl stats --json-out stats.json ./src
```

## Output Interpretation

### Understanding Text Output

```
internal/handlers/auth.go:45-73
internal/handlers/user.go:89-117
```

- `file.go:startLine-endLine` - Location of duplicate code
- Two or more lines grouped together = one clone set
- Line numbers are inclusive

### Understanding JSON Output

```json
{
  "version": "1.0",
  "timestamp": "2025-12-14T09:19:06.351297Z",
  "threshold": 15,
  "files_analyzed": 2,
  "clone_groups": [
    {
      "hash": "5e8f50b6f5a834485490605819523fd92711f92ba855f603bc2375925bc4753a",
      "size": 4,
      "files": [
        {
          "filename": "./cli.go",
          "line_start": 80,
          "line_end": 88,
          "fragment": "if err != nil {\n\tif _, err := fmt.Fprintf(..."
        }
      ]
    }
  ],
  "summary": {
    "total_clone_groups": 8,
    "total_clones": 19,
    "complexity_score": 2.11
  }
}
```

- `version` - Output format version
- `timestamp` - When analysis was performed
- `threshold` - Threshold used for analysis
- `files_analyzed` - Number of files processed
- `clone_groups` - Array of clone groups
- `hash` - Unique identifier for this clone group
- `size` - Number of files in this clone group
- `files` - Array of files with this clone pattern
- `filename` - Path to file containing clone
- `line_start` - Starting line number of clone
- `line_end` - Ending line number of clone
- `fragment` - Code fragment (truncated for display)
- `summary` - Analysis summary statistics
- `total_clone_groups` - Total number of clone groups found
- `total_clones` - Total number of individual clones
- `complexity_score` - Duplication complexity metric

### Understanding LSP Output

`--lsp` emits clone groups as a JSON array of publishDiagnostics-style
payloads — one entry per file, one diagnostic per clone occurrence:

```json
[
  {
    "uri": "internal/handlers/auth.go",
    "diagnostics": [
      {
        "range": { "start": { "line": 44, "character": 0 }, "end": { "line": 72, "character": 1 } },
        "severity": 1,
        "code": "art-dupl/duplicate-code",
        "source": "art-dupl",
        "message": "Duplicate code: 40 tokens in 2 instances",
        "relatedInformation": [ ...sibling occurrences... ],
        "data": { "group_id": "5e8f50b6f5a83448" }
      }
    ]
  }
]
```

- `uri` - File the diagnostics belong to (documents are sorted by file)
- `severity` - LSP severity mapped from the token-count ladder: 1 (error) at
  > = 4x the threshold, 2 (warning) at >= 2x, 3 (info) otherwise
- `code`/`source` - Always `art-dupl/duplicate-code` / `art-dupl`
- `relatedInformation` - Sibling occurrences of the same clone group
- `data.group_id` - The clone-group hash — the same stable id as JSON's
  `clone_groups[].hash` and SARIF's `go-finding/groupId` property
- An empty run emits `[]` (never null), so parsers see one stable shape

Each diagnostic round-trips through go-finding's `FromLSP(uri, diag)`, which
restores the finding including its group id — the same adapter path the
BuildFlow toolsdk provider uses, so editor integrations and CI see identical
results.

**Column semantics:** `character` values are **byte offsets into the line**
(go/token columns, 0-based via `toZeroBased`), NOT UTF-16 code units — the
LSP spec's default. Editors position non-ASCII text by UTF-16 offsets, so on
lines containing multi-byte runes the diagnostic may highlight a few
characters off. ASCII-only lines (the overwhelming majority in Go and templ
source) are unaffected. The same byte-column convention applies to the
`column_start`/`column_end` fields in `--json` output and the
`startColumn`/`endColumn` of SARIF regions (SARIF also specifies these as
byte offsets, so SARIF consumers are exact).

### Understanding HTML Report

The HTML report provides:

- Syntax-highlighted code fragments
- Side-by-side comparison
- Easy navigation between clone sets
- Statistics summary

## Best Practices

### 1. Setting Thresholds

The default threshold is **5**, tuned on real-world Go codebases to balance precision and recall.
With statement-level tokenization, each Go statement is one token, so `-t 5`
means "report clones with at least 5 duplicated statements."

| Threshold | Use Case                                   |
| --------- | ------------------------------------------ |
| 3         | Maximum sensitivity (may include noise)    |
| **5**     | **Default**, best precision/recall balance |
| 10        | Focus on substantial duplication           |
| 15-30     | Large codebases, reduce noise              |
| 30+       | Only major copy-paste blocks               |

### 2. Common Ignore Patterns

```json
{
  "ignoreFiles": [
    "*_test.go", // Test files often repeat setup code
    "*_mock.go", // Generated mocks
    "*_gen.go", // Generated code
    "vendor/*", // Dependencies
    "*.pb.go", // Protocol buffers
    "*.mock.go", // Mock implementations
    "testdata/*" // Test data
  ]
}
```

### 3. Refactoring Strategy

1. **Start Large**: Begin with high threshold (50+) to find major issues
2. **Analyze Impact**: Check if clones are in critical paths
3. **Extract Functions**: Pull common code to shared functions
4. **Create Utilities**: Build helper functions for common patterns
5. **Measure Improvement**: Run art-dupl again to verify reduction

### 4. Team Guidelines

- **Reviews**: Include art-dupl reports in code reviews
- **Thresholds**: Set team-wide thresholds via config files
- **Automation**: Integrate into CI/CD with clear failure criteria
- **Documentation**: Document accepted patterns that may generate clones

### 5. CI Integration with baseline/check

art-dupl provides two subcommands for CI/pre-commit gating:

```bash
# Step 1: Record the current state as a baseline
art-dupl baseline . -t 15
# Writes .art-dupl-baseline.json with all current clone-group hashes.
# Commit this file: git add .art-dupl-baseline.json

# Step 2: Run check in CI; reports ONLY new clones not in the baseline
art-dupl check . -t 15
# Exit code 0: no new clones (all current clones are in the baseline)
# Exit code 1: new clones detected (CI gate fails)

# Step 3: After accepting new clones, update the baseline
art-dupl baseline . -t 15
git add .art-dupl-baseline.json && git commit -m "chore: update clone baseline"
```

The baseline file uses content-hash matching, so renamed files or moved code that keeps the same structure still matches. Use `--json` with `check` for structured output, and `--baseline-path` to customize the file location.

`check` prints the group accounting on its summary line, so you can see where the
verdict comes from without diffing the report against the baseline JSON:

```text
Found total 151 clone groups (150 in baseline, 1 new). [art-dupl v0.9.1]
```

A third component appears only when filters suppressed groups
(`..., 3 suppressed`), which distinguishes "green because nothing new was
introduced" from "green because everything was filtered".

Baselines also record the analyzer identity that produced them (binary version,
algorithm revision, and the hash-affecting detection settings). Add
`--baseline-version-must-match` to refuse a comparison against a baseline
recorded under different settings or a different algorithm revision — the case
where a cross-binary run reports the whole tree as new; the refusal exits with
code 2:

```bash
art-dupl check . -t 15 --baseline-version-must-match
# Error: baseline .art-dupl-baseline.json was recorded by art-dupl v0.9.0
# (algorithm revision 7, hashing policy ...); running art-dupl v0.9.1 ...
# clone-group hashes are not comparable, re-record the baseline with the
# running binary or drop --baseline-version-must-match
```

The binary version alone does not gate compatibility: rebuilding the same
algorithm under a new version string does not invalidate a baseline. Baselines
written before identity tracking existed cannot be verified and are refused by
the flag (drop it to compare unverified).

Without the flag, the same mismatch is still announced on stderr (exit code
unchanged), so a green verdict cannot hide an incomparable comparison:

```text
warning: baseline .art-dupl-baseline.json and the running analyzer are not comparable
  baseline: art-dupl v0.9.0 (algorithm revision 8, hashing policy d973d75f6075aa52)
  running : art-dupl v0.9.1 (algorithm revision 9, hashing policy 1882541478cec25f)
  effect  : clone-group hashes are not comparable, so every recorded group reads as new
  fix     : re-record with `art-dupl baseline`, or pass --baseline-version-must-match to make this an error
```

`--diff-report` prints the same warning for text output.

**Streams under `--json`.** The JSON document goes to stdout and nothing else
does: progress and status lines (the parsing line, the file count, the result
line) still go to stderr, so a pipe such as
`art-dupl check . --json | jq .baseline.new` works without redirecting
anything — capture stderr when those lines are unwanted in a log. The mismatch
warning above is suppressed under `--json` (it appears only as accounting in
the `baseline` block below), so re-record or compare identities in CI when
that matters:

```json
"baseline": {"in_baseline": 150, "new": 1, "suppressed": 0, "total": 151}
```

Here `clone_groups` holds the NEW groups only, and `total` is what the detector
found. Anything that changes hashing (an algorithm revision bump, `--exact`,
`--type-aware`, a different detector set) puts the baseline in a different hash
space; re-record it after upgrading.

GitHub Actions and pre-commit hook templates are included in `templates/github-actions-duplicate-check.yml` and `templates/pre-commit-hook.yaml`.

**Which tree was scanned.** No flag is needed: when the scanned directory is inside a git repository, the report footer names the scanned commit, for example `Found total 3 clone groups. [art-dupl v1.0.0, tree 1a2b3c4d]`, or `tree 1a2b3c4d dirty` when there are uncommitted changes. JSON reports carry the same value in their `tree` field, HTML reports in a `tree` badge, and the baseline file under `tree`. `art-dupl check` never compares it: a baseline recorded on another commit is still valid. Outside a git repository nothing is added.

## Troubleshooting

### Common Issues

#### Too Many False Positives

```bash
# Four detection modes control how identifier names participate in matching:
# --semantic (default): alpha-normalizes local variables, detects Type 2 (renamed) clones
# --exact: matches identifier names verbatim (copy-paste / Type 1 only)
# --structural: ignores all names, matches by AST shape (loosest, most results)
# --type-aware: uses go/types to encode variable types into hashes, eliminating false
#   positives where same method names have different receiver types
./art-dupl -t 40            # semantic mode (default)
./art-dupl --exact -t 40    # exact name matching
./art-dupl --structural -t 40  # shape-only matching
./art-dupl --type-aware -t 40  # type-aware (slower, more precise)

# Clones are labeled type-1 (exact), type-2 (renamed), or type-3 (near-miss)
# in JSON, SARIF, and --rich-text output.

# Or ignore certain patterns
./art-dupl --config dupl.json  # with ignoreFiles patterns
```

#### Why Isn't My Clone Inside a Loop/If Body Detected?

art-dupl matches at STATEMENT granularity: each statement is one token, and
statements inside loop/if/switch bodies are additionally emitted as their own
tokens (since ADR-0023, September 2026), so "shared loop skeleton, divergent
accumulator" clones ARE detected — two functions whose loops share the first
two body statements match at `-t 2`.

Two deliberate scope cuts remain (see `docs/adr/0023-nested-statement-token-emission.md`):

- **Closure bodies** (`func() { ... }` under `t.Run`, `defer`, `go`, callbacks)
  are still fingerprinted as part of the enclosing statement.
- **Declaration specs** (`var (...)` blocks sharing SOME specs) are only
  matched as whole declarations.

If you suspect a missed clone, lower `-t` AND add `--no-actionability` —
but note the tool's behavior contract: threshold = number of duplicated
statements. For debugging, compare token streams:

```bash
./art-dupl --dump-tokens ./file.go   # shows the emitted token stream
```

#### Writing Test Fixtures That Actually Fire

art-dupl counts duplicated STATEMENTS, not lines or AST nodes. A fixture
pair whose duplication lives entirely INSIDE one composite statement (a
single loop body, one `if/else` arm) can emit too few top-level statement
tokens to clear the default threshold of 5. Recipes that reliably fire:

- Give each duplicated function **at least 6 flat top-level statements**
  (simple assignments count), or drop `-t` to 1-2 while debugging.
- Make the A/B variants differ in SHAPE (operators), not only in literal
  values — semantic mode normalizes literals, and fixtures differing only
  in values are rejected by the cyclic-pattern check.
- Verify with `-t 1 --no-actionability` FIRST; a fixture that needs
  `--show-suppressed` to fire is telling you the group is boilerplate-shaped,
  not that detection failed.

`TESTING.md` ("The fixture must fire in the core tool first") carries the
full E2E-writing rules.

#### Performance Issues

```bash
# See which stage the time goes to (the report goes to stderr)
./art-dupl --timing . 2> timing.txt

# Limit scope
./art-dupl ./specific/package -t 30

# With --type-aware: four modules type-checked at once
./art-dupl --type-aware --type-load-workers 4 .
```

The search is most of a run and parsing a small share, so more parse workers
change little, and `--incremental` made every measured run slower. The
measured walls for three tree sizes and what each flag is worth are in
[`docs/PERFORMANCE.md`](docs/PERFORMANCE.md) and on the website:
[Performance](https://art-dupl.lars.software/guides/performance/).

#### Memory Issues with Large Files

```bash
# Adjust maxChildrenSerial in config
{
  "maxChildrenSerial": 5000  // Lower for large files
}
```

#### The Run Stops with `[infrastructure:path.read]`

An entry could not be read during the crawl (for example a file or directory
your user has no permission for). Two ways out: fix the permission, or pass
`--exclude-pattern` for that directory so it is skipped.

### Getting Help

```bash
# See all options
./art-dupl -h

# Check configuration
cat dupl.json | jq '.'
```

## Integration Examples

### with jq for Analysis

```bash
# Top 10 files with most clones
./art-dupl --json | jq -r '.clone_groups[] | .files[] | .filename' | sort | uniq -c | sort -nr | head -10

# Average clone size
./art-dupl --json | jq '[.clone_groups[] | .files[0] | (.line_end - .line_start + 1)] | add / length'

# Clones by package
./art-dupl --json | jq -r '.clone_groups[] | .files[0].filename | split("/")[0:2] | join("/")' | sort | uniq -c
```

### with grep for Context

```bash
# Find clones containing specific patterns
./art-dupl -t 20 | grep -B1 -A1 "func.*Error"

# Check if clones involve specific packages
./art-dupl -t 20 | grep -B1 -A1 "database/sql"
```

This guide should help you effectively integrate art-dupl into your development workflow. Remember that the goal is maintainable code, not zero duplication; some duplication may be acceptable for clarity or performance reasons.

## SDK / Provider Integration

Two programmatic integration channels exist beyond the CLI:

1. **Go SDK** (`pkg/artdupl`): construct `artdupl.New(artdupl.Options{...})`
   and call `FindClones(ctx, files)`. A clean repo returns
   `ErrNoDuplicatesFound` (check with `errors.Is`) — that is success, not
   failure.

2. **toolsdk provider** (`pkg/provider`): a self-registering go-finding
   provider. Blank-import it and the tool registers itself — BuildFlow uses
   this to run art-dupl as its core Go+templ duplication detector
   (jscpd stays as the non-Go backup lane). Fixed contract: semantic mode,
   threshold 5 statements; honors `.gitignore`; skips vendor/generated/
   dot-directories; classification metadata is CLI-only (ADR-0025). A
   `DetectV2` call also returns coverage evidence (`FilesScanned`, so a
   consumer can tell an empty crawl from an empty result), the report carries
   the run properties `art-dupl/threshold` and `art-dupl/detection-method`,
   and finding IDs are relative to the scanned directory (the same clone has
   the same ID on any machine).
