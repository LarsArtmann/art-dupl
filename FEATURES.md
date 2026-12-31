# art-dupl Feature Documentation

> **Last Updated:** 2026-12-31
> **Version:** v0.11.0 (latest release)

## Overview

**art-dupl** is a Go tool for finding code clones using suffix tree algorithms and hash-based detection. It analyzes abstract syntax trees (ASTs) to find structural code clones while ignoring literal values. Supports multi-method detection, professional CLI (Fang/Cobra), 8 output formats, and 39 actionability patterns (plus 4 property-engine labels). Tuned on real-world Go projects (the documented dedup corpus: go-sse, go-cqrs-lite, go-paperless, DiscordSync, branching-flow, webphone — 5,600+ Go files and 65+ templ files as of 2026-11-22) to minimize false positives at the default threshold.

---

## 🚀 Core Features

### Supported Languages

| Language  | Extension | Status           | Notes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| --------- | --------- | ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Go**    | `.go`     | FULLY_FUNCTIONAL | Full AST analysis, 53 node types                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| **Templ** | `.templ`  | FULLY_FUNCTIONAL | Pure Go parser, all three modes, ON by default; expression-aware (conditions, string/attr expressions, `{{ goCode }}`, component-call args, top-level Go code all participate in matching); markup identity participates — constant attribute values (incl. class-list order tolerance), static text content, and constant CSS property values are hashed, so parallel sections that render different ids/classes/words/colors are not clones (2026-11-06, issues #6/#14); Go code embedded in a `.templ` file classifies through the Go table (never gets templ fix suggestions) |

### Detection Methods

| Feature                              | Status           | Description                                                             |
| ------------------------------------ | ---------------- | ----------------------------------------------------------------------- |
| **Suffix Tree Detection (art-dupl)** | FULLY_FUNCTIONAL | Ukkonen's algorithm on serialized ASTs, O(1) map-based transitions      |
| **Hash-Based Detection**             | FULLY_FUNCTIONAL | XXH3 streaming hash (~20x faster than SHA-256), content-addressed dedup |
| **Multi-Detection Mode**             | FULLY_FUNCTIONAL | Run both methods simultaneously via goroutines, results deduplicated    |

### Output Formats

| Feature                | Status           | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ---------------------- | ---------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Text Output**        | FULLY_FUNCTIONAL | Human-readable clone listing with file paths, line numbers, one-line source preview, diff hints                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| **HTML Output**        | FULLY_FUNCTIONAL | Dark theme, syntax highlighting, VSCode links, diff visualization                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| **JSON Output**        | FULLY_FUNCTIONAL | Structured data with version, timestamp, clone_groups, summary; each group carries `anchor_id` matching the HTML report deep-link (`printer/json.go`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| **Simple-JSON Output** | FULLY_FUNCTIONAL | Simpler JSON format with score=impact, instances with token_count                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| **Plumbing Output**    | FULLY_FUNCTIONAL | Machine-readable `file:startLine-endLine` format for CI/CD                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| **SARIF Output**       | FULLY_FUNCTIONAL | SARIF 2.1.0 for GitHub Advanced Security, clones reported as results with `relatedLocations` linking sibling occurrences (multi-clone groups) and `region.snippet` source text on the primary result only (related regions carry NO snippet — upstream `ToSARIF` parity, 2026-10-11); `fingerprints` + `go-finding/groupId` preserved, byte-level golden pinned, cross-checked against go-finding `ToSARIF`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| **LSP Output**         | FULLY_FUNCTIONAL | `--lsp` emits clone groups as a JSON array of publishDiagnostics-style payloads, one entry per file and one diagnostic per clone occurrence, for editor integrations                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| **go-finding Adapter** | FULLY_FUNCTIONAL | `printer/finding` converts clone groups to go-finding `Finding` values via the validated `Builder` + `Template`: one deterministic `GroupID` per group (the group hash), clone metadata in `Finding.Metadata`, sibling `clone-of` links, semantic tags (`duplication` + `type-1/2/3`), and byte-derived start/end columns. **Library-only by decision (ADR-0028): consumers reach findings via `--sarif` + `FindingsFromSARIF`, there is no `--output finding` CLI format.** Accept-directive groups can surface as `Suppression{InSource}` findings (opt-in). SARIF results carry the same id as the `go-finding/groupId` property (pinned by a cross-check against `Report.ToSARIF` AND by real-CLI-bytes integration tests); LSP round-trips via `Data.GroupID`. Evaluation verdict summarized at [`docs/feedback/2026-06-05_art-dupl-integration-evaluation.md`](docs/feedback/2026-06-05_art-dupl-integration-evaluation.md).                                                                                                 |
| **BuildFlow Provider** | FULLY_FUNCTIONAL | `pkg/provider` self-registers art-dupl as a BuildFlow tool via the go-finding toolsdk (`toolsdk.Register` at init). BuildFlow consumes it with one blank import - no executor glue. `Detect` runs the public SDK (semantic mode) on the working dir from context and returns one finding per clone occurrence with GroupID, severity ladder, snippets, sibling links, and byte columns. Declared options: `threshold` (int, 1-1000, default 5) and `emit-suppressed-accepted` (bool, default false). The crawl honors `.gitignore` (shared `internal/gitignore` matcher, B1), and severity is capped at warning (detector-only, gate-safe). Classification metadata is CLI-only by decision (ADR-0025); `internal/jsonv2gate` guards the JSON invariant; verified LIVE in BuildFlow 2026-09-25 (E2E, cache, budget, lane split). `DetectV2` (go-finding core v1.15.0+) returns the same findings plus coverage evidence: `FilesScanned` is the crawl's measured file count, `SkippedModules` stays empty by the never-skip policy. |
| **CSV Output**         | FULLY_FUNCTIONAL | Stats CSV uses `encoding/csv` for proper escaping and quoting                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |

### Batch & Report Generation

| Feature                         | Status           | Description                                                               |
| ------------------------------- | ---------------- | ------------------------------------------------------------------------- |
| **All Formats (--all)**         | FULLY_FUNCTIONAL | Generate all output formats for all detection methods at once             |
| **Custom Output Directory**     | FULLY_FUNCTIONAL | `--output-dir` specifies destination for batch generation                 |
| **Output File (--output-file)** | FULLY_FUNCTIONAL | Write stats output to file instead of stdout                              |
| **HTML Diff Visualization**     | FULLY_FUNCTIONAL | Side-by-side or inline diff via LCS algorithm, configurable with `--diff` |
| **Rich Text Output**            | FULLY_FUNCTIONAL | `--rich-text` adds priority/category/actionability badges to text output  |

### Statistics Subcommand

| Feature                     | Status           | Description                                                                                                                                                                                           |
| --------------------------- | ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Text Stats**              | FULLY_FUNCTIONAL | Colored summary via lipgloss (default)                                                                                                                                                                |
| **JSON Stats**              | FULLY_FUNCTIONAL | Structured statistics for CI/CD integration                                                                                                                                                           |
| **CSV Stats**               | FULLY_FUNCTIONAL | Spreadsheet-compatible format using `encoding/csv`                                                                                                                                                    |
| **Health Grade**            | FULLY_FUNCTIONAL | A-F health grade (`domain.HealthScore`) with validation                                                                                                                                               |
| **Clone Metrics**           | FULLY_FUNCTIONAL | Total clones, groups, files affected, duplication %                                                                                                                                                   |
| **Spread Analysis**         | FULLY_FUNCTIONAL | Complexity scores, severity distributions                                                                                                                                                             |
| **Actionability Class.**    | FULLY_FUNCTIONAL | AST-based detection of 38 denylist boilerplate patterns + 4 property-engine labels (full table with examples and priority order: [`docs/ACTIONABILITY_PATTERNS.md`](docs/ACTIONABILITY_PATTERNS.md))  |
| **Clone Classification**    | FULLY_FUNCTIONAL | 17 categories (function, method, test, struct, interface, handler, loop, conditional, test-boilerplate, test-fixture, assignment, expression, block, call, return, defer, unknown), 4 priority levels |
| **Refactoring Suggestions** | FULLY_FUNCTIONAL | Category + actionability pattern based suggestions (`printer/clone_classify.go::getSuggestion`)                                                                                                       |
| **Stats Recommendations**   | FULLY_FUNCTIONAL | Grade-specific (A-F) actionable next steps in stats output                                                                                                                                            |
| **Stats Visualizations**    | FULLY_FUNCTIONAL | ASCII bar charts for size/token distribution in text stats                                                                                                                                            |
| **Filter Breakdown**        | FULLY_FUNCTIONAL | Reports files filtered by each category (sqlc, templ, etc.) in stats                                                                                                                                  |

### Sorting Options

| Feature                  | Status           | Description                                                  |
| ------------------------ | ---------------- | ------------------------------------------------------------ |
| **Size Sorting**         | FULLY_FUNCTIONAL | Sort clone groups by token count (largest first; default)    |
| **Occurrence Sorting**   | FULLY_FUNCTIONAL | Sort clone groups by number of files (most widespread first) |
| **Hash Sorting**         | FULLY_FUNCTIONAL | Sort clone groups by hash value (alphabetical)               |
| **Total Tokens Sorting** | FULLY_FUNCTIONAL | Sort clone groups by total token count (highest total first) |

### CI Integration

| Feature                           | Status           | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| --------------------------------- | ---------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`//art-dupl:accept` directive** | FULLY_FUNCTIONAL | Suppress accepted clone groups via inline comments in source code. Optional hash for precision matching. Override with `--no-accept-directives`.                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| **`.gitignore` honoring**         | FULLY_FUNCTIONAL | Files matching `.gitignore` patterns excluded by default. Override with `--include-ignored`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| **Baseline CI gating**            | FULLY_FUNCTIONAL | `art-dupl baseline` + `art-dupl check` for recording and comparing clone states across runs. The check summary reports the split (`Found total N clone groups (B in baseline, W new[, S suppressed])`, issue #12) and `check --json` carries the same accounting as a `baseline` block; baselines record the producing analyzer identity (version, algorithm revision, hashing policy), a mismatch is warned about by default on `check` and `--diff-report`, and `check --baseline-version-must-match` turns it into a hard refusal instead of a whole-tree false alarm (issue #13, ADR-0029) |
| **Scanned-tree provenance**       | FULLY_FUNCTIONAL | text, JSON and HTML reports and baselines name the git commit and dirty state that was scanned, so two runs on different commits can be told apart; outside git nothing changes (issue #19, 2026-12-19)                                                                                                                                                                                                                                                                                                                                                                                        |
| **Typed exit codes**              | FULLY_FUNCTIONAL | Family rules: 0=success, 1=general, 2=`usage.`/`config.` Rejection, 3=Orchestration, 130=cancel/deadline (ADR-0031)                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| **Type-aware validation**         | FULLY_FUNCTIONAL | `--type-aware` errors with `--structural`/`--exact`, warns with `--incremental`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |

---

## 🔍 Semantic Detection

| Feature                                 | Status           | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| --------------------------------------- | ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Semantic Mode**                       | FULLY_FUNCTIONAL | Alpha-normalizes local identifiers (including closures); detects Type 2 (renamed) clones (default)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| **Exact Mode**                          | FULLY_FUNCTIONAL | `--exact` matches identifier names verbatim (copy-paste / Type 1 only)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| **Structural-Only Mode**                | FULLY_FUNCTIONAL | `--structural` ignores all names; matches by AST shape only                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| **DetectionMode Enum**                  | FULLY_FUNCTIONAL | Single `Config.DetectionMode` enum replaces former bool flags (ADR-0007)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| **Clone Type Classification**           | FULLY_FUNCTIONAL | Labels each clone type-1/2/3 in JSON, SARIF, and `--rich-text` output                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| **Mutual Exclusion**                    | FULLY_FUNCTIONAL | `--semantic` / `--exact` / `--structural` are mutually exclusive                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| **Type-Aware Mode**                     | FULLY_FUNCTIONAL | `--type-aware` uses `go/types` to encode variable types into hashes, eliminating same-method-different-receiver-type false positives (e.g. `time.Time.String` vs `*big.Int.String`). Also enables type-aware interface-method detection (same-package interface scanning for the `interface-method` actionability pattern). 10-100x slower. Follow-up items in TODO_LIST                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| **Type-Load Progress**                  | FULLY_FUNCTIONAL | `--type-aware`/`--suggest-generics` print one line per module as its types load; `--verbose` lists every file without type information with its reason (test file, other platform, no package clause, removed)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| **Generics-Extraction Enhancer**        | FULLY_FUNCTIONAL | `--suggest-generics` highlights clones where the algorithm is identical but local variable types differ - the class of duplication Go generics can eliminate. Uses type-erased hashing so structurally-identical functions on different types still match, then classifies by comparing `VarType` at corresponding positions. **Enhancer, not filter**: all clone groups are shown; candidates are annotated with `generics:` hint (text) and `generics_candidate`/`generics_hint` fields (JSON, SARIF properties). Precision gates: ≥2 divergent type positions, min-lines per instance (`--suggest-generics-min-lines`, default 4, 0 disables), no actionability-pattern match. **Reuse-vs-extract** (2026-10-11): when every divergence instantiates one generic already declared in the analyzed code, the suggestion becomes `Reuse existing generic Name[T1]` (run-wide generic-decl index from the type-aware load) instead of `Extract to generic function`. Same ~100x type-checking cost as `--type-aware`. Covered by 5 BDD scenarios. |
| **Combined Type-Aware + Generics Mode** | FULLY_FUNCTIONAL | `--type-aware --suggest-generics` together run both analyses over ONE shared go/packages type-check (ADR-0026): a type-aware pass reports exact type-matched duplicates, a type-erased pass contributes cross-type families with ≥2 divergent type positions (`syntax.IsGenericsCandidateStructure`). Zero-divergence families (exact pass-1 duplicates) and single-position receiver noise are dropped. SDK mirrors the semantics (`Options.TypeAware` + `Options.SuggestGenerics`, FindClones + streaming). Covered by 3 BDD scenarios + 3 SDK tests.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |

**Note:** Default is semantic mode (alpha-normalized). Use `--exact` for verbatim name matching or `--structural` for shape-only analysis.

---

## 🔧 Refactoring Advisor

| Feature                                  | Status           | Description                                                                                                                                                     |
| ---------------------------------------- | ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Clone Type Classification**            | FULLY_FUNCTIONAL | Labels each clone type-1/2/3 in JSON, SARIF, and `--rich-text` output                                                                                           |
| **Extractability Score**                 | FULLY_FUNCTIONAL | `lines_saved` + `extractable` fields in JSON for refactoring prioritization                                                                                     |
| **Actionability Verdict**                | FULLY_FUNCTIONAL | Labels clones actionable vs non-actionable (test boilerplate, idioms, etc.)                                                                                     |
| **Actionability Override**               | FULLY_FUNCTIONAL | `--no-actionability` disables filtering, showing ALL clones including boilerplate                                                                               |
| **Disable Specific Pattern**             | FULLY_FUNCTIONAL | `--disable-pattern <label>` selectively re-enables a single boilerplate pattern                                                                                 |
| **List Patterns**                        | FULLY_FUNCTIONAL | `--list-patterns` prints all 43 pattern labels (38 denylist + 1 shape + 4 property-engine)                                                                      |
| **Explain Mode**                         | FULLY_FUNCTIONAL | `--explain` prints why each clone group was reported (type, actionability, category, extractability)                                                            |
| **Property-Based Extractability Engine** | PARTIALLY_DONE   | Second-pass analysis using 4 computable properties (control-flow, ROI, parameterizability, confidence). Patterns run first, engine catches misses. See ADR-0017 |
| **Confidence Tiers**                     | PARTIALLY_DONE   | Three-tier output: actionable / low-confidence / non-actionable with `confidence` field in JSON                                                                 |
| **Pattern in JSON**                      | FULLY_FUNCTIONAL | `non_actionable_pattern` field in JSON/SARIF output identifies which boilerplate pattern matched                                                                |
| **Overlap Elimination**                  | FULLY_FUNCTIONAL | Suppresses nested clone groups; only the largest match is reported                                                                                              |
| **Test Noise Suppression**               | FULLY_FUNCTIONAL | `--ignore-tests` excludes test files; `--include-tests` overrides                                                                                               |

---

## 🚀 CI Integration

| Feature                | Status           | Description                                                                 |
| ---------------------- | ---------------- | --------------------------------------------------------------------------- |
| **Baseline Recording** | FULLY_FUNCTIONAL | `art-dupl baseline` snapshots accepted clones to `.art-dupl-baseline.json`  |
| **CI Check Mode**      | FULLY_FUNCTIONAL | `art-dupl check` reports only new clones; exits 1 for CI gates              |
| **Diff Report**        | FULLY_FUNCTIONAL | `--diff-report <baseline>` shows new/suppressed/resolved clone groups       |
| **GitHub Actions**     | FULLY_FUNCTIONAL | `templates/github-actions-duplicate-check.yml` template included            |
| **Pre-Commit Hook**    | FULLY_FUNCTIONAL | `templates/pre-commit-hook.yaml` for pre-commit framework integration       |
| **CI Self-Test**       | FULLY_FUNCTIONAL | Nix `self-test` check enforces art-dupl's own zero-duplication invariant    |
| **Lint Config Guard**  | FULLY_FUNCTIONAL | Nix check + GitHub workflow reject `exhaustruct`/`tagliatelle` re-additions |

---

## 🛡️ Smart Filtering

| Feature                       | Status           | Description                                                                                                                                                               |
| ----------------------------- | ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **SQLC Detection**            | FULLY_FUNCTIONAL | Auto-detects `sqlc.yaml` in parent dirs, filters generated `.go`                                                                                                          |
| **Templ Filtering**           | FULLY_FUNCTIONAL | `.templ` source files included by default; `*_templ.go` filtered by default                                                                                               |
| **Lazy Content Reading**      | FULLY_FUNCTIONAL | gogenfilter v3.4.0 `FilterDetailedAndContent` reads file content only when phase-2 detection runs. Phase-1 filename catches skip disk I/O entirely.                       |
| **Protobuf Filtering**        | FULLY_FUNCTIONAL | Filters `.pb.go`, `_grpc.pb.go` files                                                                                                                                     |
| **Mockgen Filtering**         | FULLY_FUNCTIONAL | Filters mockgen generated files                                                                                                                                           |
| **Stringer Filtering**        | FULLY_FUNCTIONAL | Filters stringer generated files                                                                                                                                          |
| **Deepcopy Filtering**        | FULLY_FUNCTIONAL | Filters Kubernetes deepcopy-gen output, including the marker-less `deepcopy.go` files (gogenfilter v3.8.0)                                                                |
| **Swagger-Doc Filtering**     | FULLY_FUNCTIONAL | Filters Kubernetes gen_swagger `*_swagger_doc_generated.go` files (gogenfilter v3.8.0)                                                                                    |
| **Include Overrides**         | FULLY_FUNCTIONAL | `--include-generated <category>` to override (`sqlc`, `templ`, `protobuf`, `mockgen`, `stringer`, `deepcopy`, `swagger-doc`, `generic`, `all`)                            |
| **Custom Include/Exclude**    | FULLY_FUNCTIONAL | `--include-pattern` / `--exclude-pattern` glob patterns; user-supplied patterns that match zero files print a warning after the run (unconditional, even under `--quiet`) |
| **Directory Exclusions**      | FULLY_FUNCTIONAL | `vendor/`, `.git/`, `node_modules/` excluded by default                                                                                                                   |
| **Node Modules**              | FULLY_FUNCTIONAL | `--include-node-modules` includes for hash detection                                                                                                                      |
| **File Type Filter (--only)** | FULLY_FUNCTIONAL | Restrict to `go` or `templ` file types                                                                                                                                    |

---

## ⚡ Performance & Concurrency

| Feature                   | Status           | Description                                                                                                                                                                                                                                                                                                     |
| ------------------------- | ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Parallel Parsing**      | FULLY_FUNCTIONAL | Worker pool via `--workers` flag (0=auto, NumCPU)                                                                                                                                                                                                                                                               |
| **Parallel Search**       | FULLY_FUNCTIONAL | `--search-workers` flag parallelizes suffix tree DFS across root subtrees (0/1=sequential, >1=N workers). 1.5-3.4x speedup.                                                                                                                                                                                     |
| **Memory-Compact Tree**   | FULLY_FUNCTIONAL | Suffix tree data stored as `[]TokenValue` (int32, 4 bytes) instead of `[]Token` (interface, 16 bytes). 75% pointer-array memory reduction.                                                                                                                                                                      |
| **Incremental Analysis**  | FULLY_FUNCTIONAL | SHA-256 content-hash AST caching, `--incremental` flag, CacheVersion 9 (mode-aware keys prevent cross-mode contamination; 9 = constant CSS property values join the templ hash, 2026-11-06 — full history in `cache/file_cache.go`); slower than a plain run in every measured tree (2026-12-22, open TODO row) |
| **Git-Aware Incremental** | REMOVED          | `--since` flag removed (was a dead stub, never read). Only content-hash caching via `--incremental` works. Git-diff file selection not implemented.                                                                                                                                                             |
| **Cache Management**      | FULLY_FUNCTIONAL | `--cache-dir`, `--clear-cache`, `--max-cache-entries`, `--memory-cache-entries`, file-based gob serialization, hysteresis pruning (110%/90%)                                                                                                                                                                    |
| **In-Memory LRU Cache**   | FULLY_FUNCTIONAL | Configurable-entry (`--memory-cache-entries`, default 512) `container/list`-based LRU on top of `FileCache`. O(1) hit, no gob deserialization (~5x faster than disk, benchmark-proven in `BenchmarkFileCacheGet`). Deep-clone on read; `MemHits` surfaced in verbose stats. (`cache/lru.go`)                    |
| **Parallel Incremental**  | FULLY_FUNCTIONAL | `ParseIncrementalParallel` worker pool + `singleflight.Group` dedup for byte-identical files (commit `94b5205`)                                                                                                                                                                                                 |
| **Execution Timeout**     | FULLY_FUNCTIONAL | `--timeout` with context cancellation (default 30m)                                                                                                                                                                                                                                                             |
| **Performance Profiling** | EXPERIMENTAL     | Hidden `--profile` flag; pprof CPU/mem profile capture                                                                                                                                                                                                                                                          |
| **SIMD Optimizations**    | N/A              | `syntax/hash_seq.go` (renamed from `hash_simd.go`) uses sync.Pool + xxh3, no hand-written SIMD                                                                                                                                                                                                                  |

---

## 🖥️ Professional CLI (via Fang)

| Feature                      | Status           | Description                                                                                                                                                                                                                                                                      |
| ---------------------------- | ---------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Styled Help Output**       | FULLY_FUNCTIONAL | Rich, themed help text via the Fang framework (v2, `charm.land/fang/v2`)                                                                                                                                                                                                         |
| **Shell Completion**         | FULLY_FUNCTIONAL | bash, zsh, fish, PowerShell with `--no-descriptions` option                                                                                                                                                                                                                      |
| **Man Page Generation**      | FULLY_FUNCTIONAL | `art-dupl man` generates manual pages                                                                                                                                                                                                                                            |
| **Version Information**      | FULLY_FUNCTIONAL | Version, commit, build date; `version --json`, `version --short`; plain `version` warns on stderr when multiple art-dupl copies are reachable in PATH (marks the running copy and the copy shell resolution picks — symlink-deduped, each labeled with its own reported version) |
| **Configurable Verbosity**   | FULLY_FUNCTIONAL | `-v` (verbose), `-vv` (extra verbose), `--quiet`/`-q` (suppress status)                                                                                                                                                                                                          |
| **Color Control**            | FULLY_FUNCTIONAL | `--no-color` flag, `NO_COLOR` env var (lipgloss native)                                                                                                                                                                                                                          |
| **Typed Exit Codes**         | FULLY_FUNCTIONAL | 0=success, 1=general, 2=`usage.`/`config.` Rejection, 3=Orchestration, 130=cancel/deadline (ADR-0013, family rules per ADR-0031)                                                                                                                                                 |
| **Coded errors**             | FULLY_FUNCTIONAL | Every error carries a family and a stable `prefix.name` code; the CLI prints `Fix:` and `Way out:` lines for every code a run can show, and `docs/ERROR_REFERENCE.md` documents them                                                                                             |
| **Line-Count Filtering**     | FULLY_FUNCTIONAL | `--min-lines` suppresses clone groups with fewer lines (minimum across all clones)                                                                                                                                                                                               |
| **Token-Count Filtering**    | FULLY_FUNCTIONAL | `--min-tokens` suppresses clone groups where any clone has fewer than N tokens                                                                                                                                                                                                   |
| **Test Threshold**           | FULLY_FUNCTIONAL | `--test-threshold` sets a separate (higher) threshold for groups whose clones are all in test files                                                                                                                                                                              |
| **Test Suppression**         | FULLY_FUNCTIONAL | `--suppress-test-low` suppresses low-priority groups whose clones are all in test files                                                                                                                                                                                          |
| **Token Dump**               | FULLY_FUNCTIONAL | `--dump-tokens` outputs serialized token stream with byte offsets and `line:col` source positions (span for multi-line statement tokens) for debugging false positives                                                                                                           |
| **Stage Timing**             | FULLY_FUNCTIONAL | `--timing` prints what each row measures (active vs wall), one row per module of a type load, one row per pass in combined mode, search wait split from formatting, allocation totals and peak resident memory                                                                   |
| **Rich Text Output**         | FULLY_FUNCTIONAL | `--rich-text` adds priority/category/actionability badges to text output                                                                                                                                                                                                         |
| **Explain Mode**             | FULLY_FUNCTIONAL | `--explain` prints a per-group rationale (type, actionability, category, savings)                                                                                                                                                                                                |
| **Actionability Toggle**     | FULLY_FUNCTIONAL | `--no-actionability` shows all clones, including non-actionable boilerplate                                                                                                                                                                                                      |
| **Disable Pattern**          | FULLY_FUNCTIONAL | `--disable-pattern <label>` re-enables a specific boilerplate pattern                                                                                                                                                                                                            |
| **List Patterns**            | FULLY_FUNCTIONAL | `--list-patterns` prints all 43 pattern labels (38 denylist + 1 shape + 4 property-engine)                                                                                                                                                                                       |
| **Threshold Recommendation** | FULLY_FUNCTIONAL | `--recommend-threshold` suggests CI gate and deep-audit thresholds                                                                                                                                                                                                               |
| **Token-Count Filter**       | FULLY_FUNCTIONAL | `--min-tokens N` suppresses clone groups where any clone has < N tokens                                                                                                                                                                                                          |
| **Diff Report**              | FULLY_FUNCTIONAL | `--diff-report <baseline>` shows new/suppressed/resolved clones                                                                                                                                                                                                                  |
| **HTML to File**             | FULLY_FUNCTIONAL | `--html-out <file>` writes HTML report to file with auto-open                                                                                                                                                                                                                    |
| **JSON to File**             | FULLY_FUNCTIONAL | `--json-out <file>` also writes the machine-readable JSON document from the SAME analysis (no second scan); `check` (new groups plus the `baseline` block) and `stats` (the statistics document) honor it too                                                                    |
| **Quiet Mode**               | FULLY_FUNCTIONAL | `--quiet`/`-q` suppresses progress and status output                                                                                                                                                                                                                             |
| **Color Control**            | FULLY_FUNCTIONAL | `--no-color` disables colored output                                                                                                                                                                                                                                             |
| **Type-Aware Mode**          | FULLY_FUNCTIONAL | `--type-aware` encodes variable types into hashes via `go/types` (see Semantic)                                                                                                                                                                                                  |
| **Parallel Search**          | FULLY_FUNCTIONAL | `--search-workers N` parallelizes suffix tree search (0/1=sequential, >1=N workers)                                                                                                                                                                                              |
| **Parallel Type Load**       | FULLY_FUNCTIONAL | `--type-load-workers N` loads the type information of up to N modules at once (0/1=one at a time, >1=N at once); default 1                                                                                                                                                       |
| **Version Subcommand**       | FULLY_FUNCTIONAL | `art-dupl version` prints the resolved version, commit and build date (ldflags, else `debug.ReadBuildInfo`); `--json` as a document, `--short` the version only                                                                                                                  |

---

## 🔧 Configuration

| Feature                      | Status           | Description                                                                          |
| ---------------------------- | ---------------- | ------------------------------------------------------------------------------------ |
| **Command-Line Flags**       | FULLY_FUNCTIONAL | 59 flags for full control                                                            |
| **JSON Configuration Files** | FULLY_FUNCTIONAL | `--config` / `-c` flag, JSON-tagged Config struct                                    |
| **Configuration Merging**    | FULLY_FUNCTIONAL | CLI flags override file config, file overrides defaults                              |
| **Threshold Control**        | FULLY_FUNCTIONAL | Adjustable minimum duplicated statement count (default: 5)                           |
| **Threshold Recommendation** | FULLY_FUNCTIONAL | `--recommend-threshold` suggests CI gate and deep-audit thresholds based on codebase |
| **Vendor Directory Control** | FULLY_FUNCTIONAL | `--vendor` to include vendor directory                                               |
| **File Input from Stdin**    | FULLY_FUNCTIONAL | `--files` / `-f` reads file paths from stdin                                         |
| **YAML Config Files**        | FULLY_FUNCTIONAL | `--config` auto-detects `.yaml`/`.yml` alongside JSON                                |

---

## 📦 SDK / Programmatic API

| Feature                | Status           | Description                                                          |
| ---------------------- | ---------------- | -------------------------------------------------------------------- |
| **Detector Interface** | FULLY_FUNCTIONAL | `FindClones()`, `FindClonesStreamResult()`, `Close()`                |
| **Options Builder**    | FULLY_FUNCTIONAL | Full configuration via `Options` struct                              |
| **Progress Callbacks** | FULLY_FUNCTIONAL | Stage, completed, total, percentage, current file                    |
| **Result Type**        | FULLY_FUNCTIONAL | CloneGroups, Summary, Metadata                                       |
| **Validation**         | FULLY_FUNCTIONAL | 12 domain sentinel errors, `ValidateOptions()`, `Clone.IsValid()`    |
| **Custom FileReader**  | FULLY_FUNCTIONAL | Injectable file reader for testing/custom sources                    |
| **TypeAware Mode**     | FULLY_FUNCTIONAL | `Options.TypeAware` - go/types-based false-positive elimination      |
| **SuggestGenerics**    | FULLY_FUNCTIONAL | `Options.SuggestGenerics` - finds clones extractable via Go generics |

---

## 🧪 Testing

| Feature               | Status           | Description                                      |
| --------------------- | ---------------- | ------------------------------------------------ |
| **Unit Tests**        | FULLY_FUNCTIONAL | Standard `testing` package, table-driven tests   |
| **BDD Tests**         | FULLY_FUNCTIONAL | Ginkgo/Gomega in `bdd/` directory, user-focused  |
| **Integration Tests** | FULLY_FUNCTIONAL | CLI integration tests in `cmd/`                  |
| **Golden File Tests** | FULLY_FUNCTIONAL | HTML output golden testing                       |
| **Fuzz Tests**        | FULLY_FUNCTIONAL | Fuzz tests for templ parser and suffix tree      |
| **Benchmarks**        | FULLY_FUNCTIONAL | `_bench_test.go` files with allocation reporting |
| **Race Detection**    | FULLY_FUNCTIONAL | All tests pass with `-race` flag                 |

---

## 🏗️ Architecture Components

| Component        | Status           | Description                                                                                                                                                                                                                                                                                                                             |
| ---------------- | ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **suffixtree/**  | FULLY_FUNCTIONAL | Core Ukkonen's suffix tree, O(1) map transitions, memory-compact `[]TokenValue` storage, parallel search                                                                                                                                                                                                                                |
| **syntax/**      | FULLY_FUNCTIONAL | AST handling, Go + Templ parsers, serialization                                                                                                                                                                                                                                                                                         |
| **job/**         | FULLY_FUNCTIONAL | Parsing pipeline, parallel workers, incremental                                                                                                                                                                                                                                                                                         |
| **printer/**     | FULLY_FUNCTIONAL | 8 output formats, sorting, classification, templ-based HTML                                                                                                                                                                                                                                                                             |
| **hash/**        | FULLY_FUNCTIONAL | XXH3 streaming hash detection                                                                                                                                                                                                                                                                                                           |
| **config/**      | FULLY_FUNCTIONAL | Multi-source config with validation                                                                                                                                                                                                                                                                                                     |
| **detection/**   | FULLY_FUNCTIONAL | Multi-detector coordination via goroutines                                                                                                                                                                                                                                                                                              |
| **cache/**       | FULLY_FUNCTIONAL | File-based AST caching with SHA-256 content hashing, in-memory LRU layer, hysteresis pruning (110%/90%)                                                                                                                                                                                                                                 |
| **domain/**      | FULLY_FUNCTIONAL | Value objects: ProcessedClone, enums, validation sentinels                                                                                                                                                                                                                                                                              |
| **errors/**      | FULLY_FUNCTIONAL | Every error is a coded error on `github.com/larsartmann/go-error-family` (family + stable `prefix.name` code, ADR-0031); the `errors` package offers Annotate/Annotatef, Detail/Detailf/DetailCause and JSON helpers; gates keep it so (`internal/errorgate` in the suite and pre-commit, `erraudit lint ./... --max` at zero findings) |
| **pkg/artdupl/** | FULLY_FUNCTIONAL | Public SDK with Detector interface, comprehensive godoc                                                                                                                                                                                                                                                                                 |
| **daemon-gate**  | FULLY_FUNCTIONAL | Static stdlib-only pre-commit gate binary for the auto-commit daemon (`nix build .#daemon-gate`); fails open on infra errors, fails closed on verdicts; deployment pending the Q1 SystemNix decision (`docs/status/2026-10-11_12-07_daemon-gate-q1-decision.md`)                                                                        |

---

## 🔮 Experimental / In Progress

| Feature                   | Status       | Description                                  |
| ------------------------- | ------------ | -------------------------------------------- |
| **Performance Profiling** | EXPERIMENTAL | `--profile` flag exists, pprof capture works |

---

## 💡 Worth Considering (fleet libraries, audited 2026-11-23)

Verdicts from the fleet library review (`docs/review/libs/`, dashboard `docs/review/libs/index.html`). Each row is a deliberate NOT-ADOPTED with the condition that flips it:

| Library                      | Status            | Description                                                                                                                                                                                                                         |
| ---------------------------- | ----------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **linter-autoconfigure-sdk** | WORTH CONSIDERING | Not adopted: its value lands host-side (BuildFlow owns the pipeline). Flip: a consumer-side config-policy carve-out ships (asked in linter-autoconfigure-sdk#4) and the repo can keep auto-config ON with banned-linter exemptions. |
| **go-policy-dsl**            | WORTH CONSIDERING | Not adopted: art-dupl has no policy author/engine; the DSL has no execution model. Flip: library-policy (or any fleet dep-gate) starts scanning art-dupl and repo-local policies become required.                                   |
| **go-dag-app**               | WORTH CONSIDERING | Not adopted: zero samber/do usage — no DI layer for a DAG app composition root to sit on. Flip: art-dupl grows a DI-based service layer.                                                                                            |
| **go-linter-sdk**            | WORTH CONSIDERING | Not adopted: dual-SDK split-brain (toolsdk already owns the registry lane). Coverage-IDEA borrowed via toolsdk `DetectV2` instead (shipped 2026-11-23). Flip: a rule-registry need the toolsdk spec cannot express.                 |
| **go-compliance**            | WORTH CONSIDERING | Not adopted: art-dupl is the SUPPLIER (its provider feeds dupl-gate). Flip: a compliance-report need over art-dupl's own repo state.                                                                                                |

---

## 🚫 Known Limitations

| Limitation                                         | Impact | Description                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| -------------------------------------------------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Go and Templ Only**                              | High   | Only `.go` and `.templ` files supported                                                                                                                                                                                                                                                                                                                                                                                                                   |
| **Structural mode collapses equivalence classes**  | Medium | `--structural` ignores ALL identifiers and literals by design, so several distinct semantics share one shape: indexing is indistinguishable from generic instantiation (`cache[i]` ≡ `cache[T]`), and renamed/mislabeled operators of the same AST shape match. Useful for shape surveys, not semantic claims (pinned by `syntax/golang/instantiation_test.go`).                                                                                          |
| **Default mode cannot disambiguate instantiation** | Medium | The syntax-only default pipeline (no `go/types`) cannot tell `Box[T]` (instantiation) from `arr[i]` (indexing) — the parser-level ambiguity is only resolvable in `--type-aware`/`--suggest-generics` via `types.Info.Instances` (pinned by `TestSemanticDefault_InstantiationAndIndexingStayEquivalent`; ROADMAP default-flip gate tracks this).                                                                                                         |
| **Templ `-t 1` whole-file phantom**                | Low    | Two templ files sharing only a component name+signature can report a whole-file clone group at thresholds below the real shared-token count (the zero-content File token prefix matches). Invisible at the default threshold 5. Documented in AGENTS.md (2026-10-04); the windows CI "go/parser rejects the fixture" incident that once accompanied it was MISATTRIBUTED to this limitation (interleaved fatal-error dump from an unrelated crash class). |
| **Type-aware loader needs module boundaries**      | Low    | `LoadTypeAwareData` groups files by nearest `go.mod` and loads per module (fixed 2026-10-11, plan T7). Before the fix, foreign-module corpora collapsed into one erroring `command-line-arguments` pseudo-package and type-aware/suggest-generics recall was ~0 outside the current module. Multi-module workspaces are supported; files outside any module fall back to the erroring package and are reported via type-load warnings.                    |
| **No Git-Diff Incremental**                        | Low    | Only content-hash caching (`--incremental`); git-diff file selection not implemented                                                                                                                                                                                                                                                                                                                                                                      |
| **Legacy tags without assets**                     | Low    | v0.2.0 and v0.3.0 have git tags but no GitHub release assets; every release since v0.5.0 ships full assets via goreleaser.                                                                                                                                                                                                                                                                                                                                |

---

## 📋 Quick Reference

### Detection Methods

```bash
art-dupl                       # Default: suffix tree
art-dupl -m hash               # Hash-based (faster)
art-dupl -m "hash,art-dupl"    # Both methods
```

### Output Formats

```bash
art-dupl                       # Text (default)
art-dupl --html                # HTML report
art-dupl --html-out report.html  # HTML report to file (auto-opens)
art-dupl --json                # JSON with statistics
art-dupl --plumbing            # Machine-readable
art-dupl --sarif               # SARIF 2.1.0
art-dupl --all -o ./reports    # All formats to directory
```

### Diff Reports

```bash
# Record baseline, then see what changed
art-dupl baseline . -t 15
art-dupl --diff-report .art-dupl-baseline.json . -t 15
art-dupl --diff-report .art-dupl-baseline.json --json . -t 15
```

### Type-Aware & Generics Detection

```bash
# Type-aware: encode variable types into hashes (eliminates false positives)
art-dupl --type-aware -t 5 ./src

# Generics-extraction candidates (same algorithm, different types)
art-dupl --suggest-generics -t 1 ./src

# Filter noise by token count
art-dupl --min-tokens 15 -t 1 ./src
```

### Threshold Recommendation

```bash
# Get CI gate and deep-audit thresholds based on codebase size
art-dupl --recommend-threshold ./src
```

### Pattern Control

```bash
# List all 43 actionability pattern labels (38 denylist + 1 shape + 4 property-engine)
art-dupl --list-patterns

# Re-enable a specific boilerplate pattern
art-dupl --disable-pattern guard-clause ./src
```

### Filtering

```bash
art-dupl --include-generated sqlc  # Include sqlc-generated files (filtered by default)
art-dupl --only go             # Go files only
art-dupl --include-pattern "gen/*" --exclude-pattern "mock_*"
```

### Performance

```bash
art-dupl --workers 8           # 8 parallel parsing workers
art-dupl --search-workers 4    # 4 parallel search workers
art-dupl --type-aware --type-load-workers 4    # type up to 4 modules at once
art-dupl --incremental         # AST caching
art-dupl --cache-dir /tmp/cache
art-dupl --clear-cache
```

### Stats

```bash
art-dupl stats                 # Text statistics
art-dupl stats --format json   # JSON statistics
art-dupl stats --format csv    # CSV for spreadsheets
art-dupl stats --output-file report.txt  # Write to file
```
