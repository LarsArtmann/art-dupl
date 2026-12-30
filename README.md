# art-dupl

**Last Updated:** 2026-12-22 (performance section rebuilt on measured walls, with a link to the performance guide; the before-and-after example of the loop-skeleton detection since 2026-12-20; code-derived numbers, not a binary run: actionability pattern totals 43 incl. signature-fragment, node-type counts, output formats; `go test ./cmd/ -run Docs` green)

[![CI](https://github.com/LarsArtmann/art-dupl/actions/workflows/ci.yml/badge.svg)](https://github.com/LarsArtmann/art-dupl/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-e8a020.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/LarsArtmann/art-dupl.svg)](https://pkg.go.dev/github.com/LarsArtmann/art-dupl)
[![Website](https://img.shields.io/badge/website-art--dupl.lars.software-e8a020.svg)](https://art-dupl.lars.software)

**Professional code clone detection for Go.** Analyzes source code at the AST level to find real, fixable duplication - ignoring variable names, literal values, and idiomatic boilerplate so every reported clone is actionable.

A fork of [mibk/dupl](https://github.com/mibk/dupl) (via [golangci/dupl](https://github.com/golangci/dupl)) with major enhancements: multi-method detection, three matching modes (semantic / exact / structural), 8 output formats, `.templ` support, generated-code filtering, incremental analysis, baseline CI gating, and a professional CLI.

---

## Quick Start

```bash
go install github.com/LarsArtmann/art-dupl/cmd/art-dupl@latest
```

```bash
art-dupl                          # Scan current directory (threshold: 5 statements)
art-dupl -t 15                    # Larger clones only
art-dupl --html > report.html     # HTML report with syntax highlighting
art-dupl --json -t 10             # JSON for CI/CD
art-dupl stats                    # Project health statistics
```

Full documentation: **[art-dupl.lars.software](https://art-dupl.lars.software)**

---

## Why art-dupl?

| Capability               | Original dupl                                                                                                 | art-dupl                                                                                                                                                                       |
| ------------------------ | ------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Detection algorithm      | Suffix tree only                                                                                              | Suffix tree + hash-based + multi-method                                                                                                                                        |
| Semantic matching        | No                                                                                                            | Yes - alpha-normalization finds renamed clones (Type 2)                                                                                                                        |
| Statement-level matching | Counts tokens (syntax-tree nodes), 100 by default, so a shared loop body with a divergent tail stays under it | Counts statements, 5 by default, and emits nested statements too: the shared loop skeleton is one clone group                                                                  |
| Matching modes           | 1                                                                                                             | 3 - semantic (default), exact, structural                                                                                                                                      |
| Output formats           | Text, HTML                                                                                                    | Text, Rich-text, HTML, JSON, Simple-JSON, SARIF, plumbing                                                                                                                      |
| Stats subcommand         | No                                                                                                            | Yes - health grades (A–F), CSV, JSON, recommendations                                                                                                                          |
| Templ support            | No                                                                                                            | Full `.templ` AST analysis                                                                                                                                                     |
| Generated code filtering | No                                                                                                            | Auto-detects sqlc, protobuf, mockgen, stringer, templ, Kubernetes deepcopy-gen and swagger-doc output, generic                                                                 |
| Incremental analysis     | No                                                                                                            | AST caching with SHA-256 content hashing                                                                                                                                       |
| CI baseline gating       | No                                                                                                            | `baseline` + `check` subcommands                                                                                                                                               |
| Diff visualization       | No                                                                                                            | Side-by-side and inline diffs in HTML                                                                                                                                          |
| Clone classification     | No                                                                                                            | Type 1 / 2 / 3 labels + extractability scores                                                                                                                                  |
| Actionability filtering  | No                                                                                                            | Suppresses 43 pattern labels (38 boilerplate rules + 1 shape label + 4 property-engine labels: test scaffolding, error wrapping, Lock+Defer, etc.) - only in `--semantic` mode |
| Parallel parsing         | No                                                                                                            | Worker pool with auto-detect                                                                                                                                                   |
| Programmatic SDK         | No                                                                                                            | `pkg/artdupl` - Detector interface with streaming                                                                                                                              |

### Before and after: a shared loop skeleton

Two functions in one package filter the same way and differ only in what they
collect. Their `for` loops are not copies of each other, because the last line
of each body differs; what they share is the five statements above that line:

```go
for _, user := range s.users {
	if user.Disabled {
		continue
	}

	name := strings.TrimSpace(user.Name)
	if name == "" {
		continue
	}

	email := strings.TrimSpace(user.Email)
	if email == "" {
		continue
	}

	names = append(names, name) // the other function has: count++
}
```

The original `dupl` counts tokens, serialized syntax-tree nodes, and needs 100 of
them by default, so this skeleton stays invisible. art-dupl counts statements,
compares the statements inside a loop body as well, and needs five:

```console
$ dupl store
Found total 0 clone groups.

$ art-dupl store
found 2 clones:
  store/count.go:7-19  | if user.Disabled {
  store/names.go:7-19  | if user.Disabled {

Found total 1 clone groups. [art-dupl v0.11.0]
```

Lowering `dupl` to `-t 3` does surface the skeleton, in the fourth of four
groups, after thirteen single-line fragments.

---

## Detection Methods

Controlled with `-m` / `--detection-methods`:

| Method      | Flag                    | Description                                                      |
| ----------- | ----------------------- | ---------------------------------------------------------------- |
| Suffix tree | `-m art-dupl` (default) | Ukkonen's algorithm on serialized ASTs - finds structural clones |
| Hash-based  | `-m hash`               | Rolling hash on file content - faster, different tradeoffs       |
| Combined    | `-m "hash,art-dupl"`    | Runs both in parallel, deduplicates results                      |

### Three Matching Modes

| Mode                   | Flag           | What it detects                                                                                              | Example                 |
| ---------------------- | -------------- | ------------------------------------------------------------------------------------------------------------ | ----------------------- |
| **Semantic** (default) | `--semantic`   | Same logic with renamed variables **and** different literal values. `a.String()` does NOT match `b.Error()`. | Type 2 renamed clones   |
| Exact                  | `--exact`      | Verbatim name matching. Copy-paste only.                                                                     | Type 1 exact clones     |
| Structural             | `--structural` | AST shape only. `a.String()` matches `b.Error()`.                                                            | Raw structural patterns |

---

## Output Formats

| Format      | Flag                | Use case                                                                                                  |
| ----------- | ------------------- | --------------------------------------------------------------------------------------------------------- |
| Text        | _(default)_         | Quick terminal review                                                                                     |
| Rich text   | `--rich-text`       | Priority badges and refactoring suggestions                                                               |
| HTML        | `--html`            | Detailed report with syntax highlighting and diffs                                                        |
| JSON        | `--json` / `-j`     | CI/CD integration with metadata and summary                                                               |
| Simple JSON | `--simple-json`     | Lightweight JSON with impact scores                                                                       |
| SARIF       | `--sarif`           | GitHub Advanced Security / CodeQL integration                                                             |
| Plumbing    | `--plumbing` / `-p` | Machine-readable `file:startLine-endLine` for scripts                                                     |
| LSP         | `--lsp`             | Per-file `publishDiagnostics`-style JSON                                                                  |
| JSON file   | `--json-out <file>` | The JSON document written beside any primary format, from the same scan; `check` and `stats` honor it too |
| HTML file   | `--html-out <file>` | The HTML report written to a file instead of stdout                                                       |

Generate all formats at once: `art-dupl --all --output-dir ./reports`

`stats` additionally emits CSV: `art-dupl stats --format csv`.

Sort results: `--sort size` (default), `occurrence`, `hash`, `total-tokens`

---

## CI/CD Integration

```bash
# Record accepted clones (commit the baseline file)
art-dupl baseline . -t 5

# CI gate: exits 1 if NEW clones are found
art-dupl check . -t 5
```

Exit codes for a pipeline: `0` nothing to act on, `1` new clones or a failed run, `2` a wrong invocation (a refused flag, path or config file), `3` an internal failure, `130` a canceled run. Every error prints a stable code in brackets with a `Fix:` and a `Way out:` line; [docs/ERROR_REFERENCE.md](docs/ERROR_REFERENCE.md) lists every code with its meaning and remedies.

**GitHub Actions template** included at [`templates/github-actions-duplicate-check.yml`](templates/github-actions-duplicate-check.yml).

**Pre-commit hook** template at [`templates/pre-commit-hook.yaml`](templates/pre-commit-hook.yaml).

**SARIF upload** to GitHub Security tab:

```bash
art-dupl --sarif -t 10 > results.sarif
# Upload via github/codeql-action/upload-sarif
```

---

## Smart Filtering

Generated code is filtered by default. Override with `--include-generated`:

```bash
art-dupl                                    # Default: filters all generated code
art-dupl --include-generated sqlc           # Include sqlc-generated files
art-dupl --include-generated templ,protobuf # Include multiple categories
art-dupl --include-generated all            # Include everything
```

Detected categories: `sqlc`, `templ`, `protobuf`, `mockgen`, `stringer`, `deepcopy` (Kubernetes deepcopy-gen output, including marker-less `deepcopy.go` files), `swagger-doc` (Kubernetes gen_swagger documentation), `generic` (any "Code generated by" comment).

Additional filtering:

```bash
art-dupl --only go                          # Analyze .go files only
art-dupl --only templ                       # Analyze .templ files only
art-dupl --exclude-pattern "*_test.go"      # Exclude test files
art-dupl --include-pattern "internal/*"     # Include specific paths
```

---

## Performance

```bash
art-dupl --timing .                              # one row per stage: where the time goes
art-dupl --type-aware --type-load-workers 4 .    # four modules type-checked at once
```

The search is most of a run (95 percent on a tree of 3,443 files) and
parsing a small share, so more parse workers are not a speed-up, and
`--incremental` made every measured run slower. Measured walls for three tree sizes and what each flag is worth:
[docs/PERFORMANCE.md](docs/PERFORMANCE.md).

---

## Configuration

Create `dupl.json`:

```json
{
  "threshold": 10,
  "outputFormat": "json",
  "paths": ["./src", "./lib"]
}
```

```bash
art-dupl -c dupl.json         # CLI flags override config; config overrides defaults
```

---

## Programmatic SDK

```go
import "github.com/LarsArtmann/art-dupl/pkg/artdupl"

opts := artdupl.DefaultOptions()
opts.Threshold = 10

detector, err := artdupl.NewDetector(opts)
if err != nil {
    return err
}
defer detector.Close()

result, err := detector.FindClones(ctx, []string{"./src/parser.go", "./src/util.go"})
```

`FindClones` takes an explicit FILE list - it never crawls. A path that is not
a regular file (a directory, fifo, socket) is rejected with
`artdupl.ErrNotARegularFile` instead of silently reporting a clean repo.

The SDK has zero imports of `config/` or `errors/` - fully independent types. See [SDK Design](SDK_DESIGN.md) and [pkg.go.dev](https://pkg.go.dev/github.com/LarsArtmann/art-dupl/pkg/artdupl).

### toolsdk Provider (BuildFlow integration)

art-dupl ships a self-registering [go-finding toolsdk](https://github.com/larsartmann/go-finding) provider: any consumer that blank-imports `pkg/provider` gets a fully-wired duplication detector with zero glue code.

```go
import (
    _ "github.com/LarsArtmann/art-dupl/pkg/provider" // the import is the registration
)
```

The provider runs the SDK in semantic mode at the default threshold
(5 statements, overridable via the declared toolsdk `threshold` option) over
Go + templ files, honors `.gitignore`, skips
vendor/generated/dot-directories, and emits go-finding `Finding` values with a
deterministic `GroupID` per clone group. `ErrNoDuplicatesFound` from the SDK
maps to an empty finding list - a clean repo is success, not an error.
Classification metadata (actionability, clone type) is intentionally
CLI-only - see [ADR-0025](docs/adr/0025-sdk-findings-classification-free.md).
A `DetectV2` call also returns coverage evidence (the number of files scanned,
so an empty crawl can be told from an empty result), the report records the
threshold and the detection mode once per run, and every finding ID is relative
to the scanned directory, so the same clone has the same ID on any machine.
Consumer #1 is [BuildFlow](https://github.com/larsartmann/BuildFlow), where
art-dupl is the core Go+templ duplication detector and jscpd covers the
other languages.

---

## Supported Languages

| Language | Extension | Notes                                                      |
| -------- | --------- | ---------------------------------------------------------- |
| Go       | `.go`     | Full AST analysis, 53 node types                           |
| Templ    | `.templ`  | Full AST analysis via official templ parser, 29 node types |

`.templ` source files included by default. Templ-generated `*_templ.go` files filtered by default.

---

## Architecture

```
Source Files (.go, .templ)
    ↓
Parsing (go/parser + templ parser)     ← parallel worker pool
    ↓
AST Serialization → unified syntax.Node[]
    ↓
Suffix Tree (Ukkonen's algorithm)      ← sorted transition slices (ADR-0022)
    ↓
Duplicate Search → syntax.Match
    ↓
Clone Classification → domain.ProcessedCloneGroup
    ↓
Output Formatting (text, HTML, JSON, SARIF, plumbing, rich-text)
```

| Package         | Purpose                                                    |
| --------------- | ---------------------------------------------------------- |
| `suffixtree/`   | Ukkonen's suffix tree, sorted slice transitions (ADR-0022) |
| `syntax/`       | AST handling, Go and Templ parsers, alpha-normalization    |
| `detection/`    | Multi-method detection coordination via goroutines         |
| `hash/`         | XXH3 rolling hash-based detection                          |
| `job/`          | File parsing pipeline with parallel workers                |
| `printer/`      | 8 output formats with sorting and classification           |
| `domain/`       | Domain types: `ProcessedClone`, enums, `Extractability`    |
| `config/`       | Multi-source configuration with typed enums                |
| `baseline/`     | Baseline recording + CI check file format                  |
| `cache/`        | File-based AST caching with SHA-256 content hashing        |
| `pkg/artdupl/`  | Public SDK with `Detector` interface                       |
| `pkg/provider/` | Self-registering BuildFlow toolsdk detector                |

---

## Development

```bash
go build ./...                              # Build all packages
go test ./...                               # Run all tests
go test -race ./...                         # Run with race detector
golangci-lint run --timeout 5m ./...        # Lint
nix build                                   # Reproducible build (Go 1.27)
nix flake check                             # Full CI check
```

Tests use standard `testing` + Ginkgo/Gomega BDD. See [CONTRIBUTING.md](CONTRIBUTING.md) and [TESTING.md](TESTING.md).

---

## License

[MIT](LICENSE) - Based on [mibk/dupl](https://github.com/mibk/dupl) (via [golangci/dupl](https://github.com/golangci/dupl)).
