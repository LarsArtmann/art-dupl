# Domain Language

A **Unified Language** for art-dupl, shared across Developer, Contributor, and AI.
Inspired by Domain-Driven Design (DDD) Ubiquitous Language.

Every term below should mean the **same thing** to everyone who reads it.

## Glossary

| Term                    | Definition                                                                                                                                                  | Context                                                                               |
| ----------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| Clone                   | A detected duplicate code fragment, defined by file and line range                                                                                          | Core detection output                                                                 |
| Clone Group             | Two or more Clones sharing the same structural or semantic pattern                                                                                          | All output formats                                                                    |
| Clone Occurrence        | One member of a Clone Group; BuildFlow's `finding_count` counts occurrences with no suppression, never groups                                               | `pkg/provider`, `finding.ToFindings`                                                  |
| Shown Groups            | Clone Groups a CLI run prints after actionability, accept directives and filters; the footer reports detected against shown                                 | text report footer, `Detected N clone groups, M shown`                                |
| Token                   | A single AST node serialized into an integer type for matching                                                                                              | Suffix tree / hash input                                                              |
| Threshold               | Minimum number of consecutive duplicated statements to consider a Clone (default: 5)                                                                        | CLI `--threshold` flag                                                                |
| Semantic Mode           | Matching by AST structure + identifier/operator names (default ON)                                                                                          | Detection method selection                                                            |
| Exact Mode              | Matching by identifier names verbatim, no alpha-normalization (Type 1 only)                                                                                 | `--exact` flag                                                                        |
| Type-Aware Mode         | Semantic mode enhanced with go/types static type encoding per local variable                                                                                | `--type-aware` flag                                                                   |
| Structural Mode         | Matching by AST shape only, ignoring identifier/operator names                                                                                              | `--structural` flag                                                                   |
| Detection Method        | Algorithm used to find Clones: suffix tree, hash, or both                                                                                                   | `--detection-methods` / `-m` flag                                                     |
| Suffix Tree             | Ukkonen's algorithm on serialized AST tokens, finds repeated substrings                                                                                     | Core algorithm                                                                        |
| Hash Detection          | Rolling XXH3 hash on AST token sequences, content-addressed dedup                                                                                           | Alternative detection method                                                          |
| Multi-Detection         | Running both suffix tree and hash detection in parallel                                                                                                     | `-m "hash,art-dupl"`                                                                  |
| Category                | Classification of clone code type: function, method, struct, etc.                                                                                           | `domain.CloneCategory`                                                                |
| Priority                | How important a clone is to address: critical, high, medium, low                                                                                            | `domain.ClonePriority`                                                                |
| Actionability           | Whether a clone can realistically be deduplicated                                                                                                           | `domain.CloneActionability`                                                           |
| Health Score            | A-F grade for codebase duplication health                                                                                                                   | `domain.HealthScore`                                                                  |
| Severity                | Impact level of a clone, collapsed into `ClonePriority` (low, medium, high, critical)                                                                       | `domain.ClonePriority`                                                                |
| Non-Actionable          | Clone that follows idiomatic Go patterns, not worth deduplicating                                                                                           | Interface impls, test scaffolding                                                     |
| Smart Filtering         | Automatic exclusion of generated code (sqlc, templ, protobuf, etc.)                                                                                         | File selection pipeline                                                               |
| Output Format           | Presentation mode: text, HTML, JSON, CSV, plumbing, SARIF, simple-json                                                                                      | `--html` / `--json` / `--plumbing` / `--sarif` / `--simple-json` flags                |
| JSON Sidecar            | Fixed JSON document written to a file as a SECOND render target from the same analysis as the primary format                                                | `--json-out` flag, `cmd/report_paths.go`                                              |
| Match Stream            | The detector's `<-chan syntax.Match`; buffered once (`drainMatches`) and replayed so one analysis feeds every render target                                 | `cmd/report_paths.go` replay contract                                                 |
| Stats                   | Aggregated duplication metrics subcommand                                                                                                                   | `art-dupl stats`                                                                      |
| sendCtx                 | Generic helper for context-aware channel sends, preventing goroutine leaks                                                                                  | `job/sendctx.go`                                                                      |
| CloneNode               | Immutable recursive tree DTO bridging syntax.Node to actionability evaluation                                                                               | `domain.CloneNode`                                                                    |
| Test Threshold          | Separate minimum token count for _test.go files (default: max(30, threshold))                                                                               | `--test-threshold` flag                                                               |
| Min Lines               | Suppresses clone groups spanning fewer than N source lines (0 = disabled)                                                                                   | `--min-lines` flag                                                                    |
| Dump Tokens             | Debug mode that outputs the serialized token stream without running detection                                                                               | `--dump-tokens` flag                                                                  |
| Include Generated       | Override to analyze generated code by category (sqlc, templ, protobuf, mockgen, stringer, deepcopy, swagger-doc, generic, all)                              | `--include-generated` flag                                                            |
| ProcessedClone          | Decoupled DTO representing a clone fragment for printer output                                                                                              | `domain.ProcessedClone`                                                               |
| Incremental Mode        | Re-parse only files whose content hash changed                                                                                                              | `--incremental`                                                                       |
| Finding                 | The go-finding interchange record for one tool result (clone occurrence, here)                                                                              | `printer/finding/` adapter, SARIF output                                              |
| GroupID                 | Stable content-hash identifier of a Clone Group; identical across formats and runs                                                                          | `finding.GroupIDOf`, SARIF `go-finding/groupId`, JSON `clone_groups[].hash`           |
| toolsdk                 | The go-finding Tool SDK: registration contract providers implement to expose a tool                                                                         | `pkg/provider/`, BuildFlow integration                                                |
| Provider                | art-dupl's self-registering toolsdk provider; BuildFlow consumes it via blank import                                                                        | `pkg/provider/provider.go`                                                            |
| Advisory Cap            | Provider findings are severity-capped at warning so detector output never fails gates                                                                       | v0.7.2 `maxAdvisorySeverity`                                                          |
| Original Severity       | The pre-cap severity preserved in an `original-severity-` metadata tag                                                                                      | `pkg/provider` metadata                                                               |
| Actionability Pattern   | Named denylist rule suppressing idiomatic-Go clone groups (43 total: 38 denylist + 1 shape + 4 property labels)                                             | `printer/actionability/`, `docs/ACTIONABILITY_PATTERNS.md`                            |
| Markup Identity         | Markup that renders differently is not a clone: text, constant attribute values, and constant CSS values are hashed                                         | `syntax/templ/` node encoding                                                         |
| Text Content            | Static markup text, emitted as a `TextContent` token (node 102) and whitespace-collapsed in semantic mode                                                   | `syntax/templ/transformText`                                                          |
| Go Snippet              | Node flag marking Go source embedded in a `.templ` file, so classification uses the Go tables and Go fix wording                                            | `syntax.Node.GoSnippet`                                                               |
| Cache Version           | Algorithm revision of the serialized token stream; a bump invalidates caches and every recorded baseline hash space                                         | `cache.CacheVersion`                                                                  |
| Hashing Policy          | Fingerprint of the settings that change group hashes (cache version, detection mode, type-aware, suggest-generics, max-children, detector set)              | `cmd/analyzerPolicyParts`                                                             |
| Analyzer Identity       | What produced a baseline: binary version (provenance only), cache version, and hashing policy                                                               | `baseline.AnalyzerIdentity`, baseline JSON `analyzer` block                           |
| Baseline Split          | A check run's accounting: groups the baseline accepts, groups that are new, groups suppressed elsewhere                                                     | `printer.BaselineSplit`, JSON `baseline` block, text footer                           |
| Coverage Evidence       | The measured scan proof a DetectorV2 run returns: FilesScanned (crawl count) + SkippedModules (always empty here, never-skip policy)                        | `pkg/provider` `DetectV2`, `gofinding.DetectResult` (core v1.15.0+)                   |
| Run Property            | Per-run metadata recorded ONCE on the go-finding report propertyBag, not copied per finding                                                                 | `finding.ToReport` `SetRunProperty("art-dupl/threshold"/"art-dupl/detection-method")` |
| Checkout-Independent ID | Finding IDs regenerated from dir-relative slash paths, identical for the same clone fact on any machine                                                     | `gofinding.Relativize` in the provider run core (upstream go-finding#47)              |
| Mixed Pin               | Two submodules of one workspace repo pinned at different versions; resolved by bumping both to v1.16.0 (2026-11-23)                                         | go.mod: core + toolsdk pins                                                           |
| Stamp Defect            | A release tag whose CHANGELOG section was never stamped (v1.16.0 notes sat under [Unreleased]); filed upstream go-finding#54                                | go-finding CHANGELOG.md at tag 5f568e0                                                |
| Error Family            | One of six coded-error behavior classes (Rejection, Conflict, Transient, Corruption, Infrastructure, Orchestration) that decides exit code, retry, and tone | `github.com/larsartmann/go-error-family` (ADR-0031)                                   |
| Error Code              | A `prefix.name` identifier naming the specific error condition, carried by every coded error                                                                | `errorfamily.Code(err)`, `docs/ERROR_REFERENCE.md`                                    |
| Context Annotation      | Context added to a wrapped cause via `errors.Annotate`/`Annotatef`, keeping the cause's family and code                                                     | `errors/annotate.go`                                                                  |
| Sentinel Detail         | An instance of a coded sentinel error carrying extra facts via `errors.Detail`/`Detailf`/`DetailCause`                                                      | `errors/annotate.go`                                                                  |
| Error Template          | The What/Why/Fix/WayOut text registered for a terminal code, printed by the CLI as `Fix:` and `Way out:` lines                                              | `cmd/error_templates.go`                                                              |
| Error Reference         | The generated list of every error code with its template                                                                                                    | `docs/ERROR_REFERENCE.md`                                                             |
| Error Gate              | The test forbidding uncoded errors in production code and any code registered with two families                                                             | `internal/errorgate`                                                                  |

## Entities

Objects with identity and lifecycle.

| Term        | Definition                                                     | Context                  |
| ----------- | -------------------------------------------------------------- | ------------------------ |
| AST         | Abstract Syntax Tree (parsed representation of Go/Templ source | Suffix tree / hash input |
| Suffix Tree | Data structure built from serialized ASTs for clone search     | Core algorithm           |
| Clone Group | A cluster of duplicate fragments sharing a pattern             | Primary detection output |

## Value Objects

Immutable objects defined by attributes.

| Term               | Definition                                                  | Context                     |
| ------------------ | ----------------------------------------------------------- | --------------------------- |
| CloneCategory      | Category enum: function, method, test, struct, etc.         | `domain.CloneCategory`      |
| ClonePriority      | Priority enum: critical, high, medium, low                  | `domain.ClonePriority`      |
| CloneActionability | Actionability enum: actionable, non-actionable              | `domain.CloneActionability` |
| HealthScore        | Health grade enum: A, B, C, D, F                            | `domain.HealthScore`        |
| CloneRef           | Shared value object: Filename, LineStart, LineEnd, Fragment | `domain.CloneRef`           |
| CloneNode          | Recursive tree DTO for actionability evaluation             | `domain.CloneNode`          |

## Events

Things that happen in the domain.

| Term             | Definition                                    | Context                 |
| ---------------- | --------------------------------------------- | ----------------------- |
| CloneDetected    | A clone group was found by a detection method | Detection pipeline      |
| AnalysisComplete | All files parsed, all detections finished     | Stats / output pipeline |
| FileFiltered     | A file was excluded by smart filtering        | File selection pipeline |

## Commands

Actions the system can perform.

| Term            | Definition                                        | Context               |
| --------------- | ------------------------------------------------- | --------------------- |
| DetectClones    | Run detection on a set of files                   | CLI `art-dupl`        |
| ShowStats       | Display aggregated duplication statistics         | CLI `art-dupl stats`  |
| ClassifyClone   | Assign category, priority, actionability to clone | Printer pipeline      |
| FilterFiles     | Apply smart filtering to input file list          | Job pipeline          |
| BuildSuffixTree | Construct suffix tree from serialized ASTs        | Suffix tree algorithm |

## Bounded Contexts

Subsystems with distinct vocabulary.

| Context        | Description                                                         |
| -------------- | ------------------------------------------------------------------- |
| Detection      | Finding duplicate code via suffix tree, hash, or multi-method       |
| Classification | Assigning category, priority, and actionability to clones           |
| Output         | Formatting and presenting results in text, HTML, JSON, etc.         |
| Configuration  | Merging defaults, config files, and CLI flags                       |
| Filtering      | Selecting which files to analyze (smart filtering, include/exclude) |
| Stats          | Aggregating metrics and computing health scores                     |
| SDK            | Public programmatic API for embedding art-dupl in other tools       |

---

> **How to use this file:**
>
> - Keep terms concise: one clear sentence per definition
> - Update when new domain concepts emerge
> - Use these terms consistently in code, docs, and conversations
> - When in doubt about a word's meaning, check here first
