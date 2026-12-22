# Changelog

All notable changes to art-dupl will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Three micro-benchmarks of the suffix-tree search walk, and a runner for before/after comparisons** (2026-12-21, plan A29b): `BenchmarkWalkTransAllocs`, `BenchmarkStackBufferFallback` and `BenchmarkContextListPool` in `suffixtree/micro_bench_test.go`, guarded by the allocation gate; they show that the pool saves two allocations per context list at every walk depth and that a walk allocates about 1.2 objects per token in the tree. `scripts/bench-ab.sh` compares two builds on one corpus in alternating rounds, writes one benchstat file per arm from the timing report, digests every run's clone set, and can wait for a calm machine (`--calm-load`); `--self-test` checks it.
- **`scripts/fix-rows.py` strikes table rows only when the row is unambiguous** (2026-12-21, plan A21a): the documentation tool that rewrites a table row into `| ~~3~~ **verdict** | ~~cell~~ |` now requires a bare row number to sit on exactly one row of the file and an anchored verdict (`{"3": ["anchor text", "verdict"]}`) to match exactly one row carrying the anchor; otherwise it exits 2 and writes nothing. `--dry-run` reports without writing. The session tool it replaces matched by row number alone and struck the first match, which over-struck seven rows in a pass. 19 hermetic probes under `--self-test`, run by the flake check `fix-rows`. Prose strikes were the second session tool; they go through `scripts/annotate-status-items.py` (`N@anchor` keys, `--verify` to preview), and both old call forms still work through forwarders.
- **The pipeline's findings gate runs on manual commits** (2026-12-21, plan A26b.3 to A26b.6): `.buildflow-baseline.json` records the reviewed findings (three whole-rule accepts with their reasons in AGENTS.md, and 85 exact identifiers of the file-size check), `.buildflow.yml` names it, and `buildflow --build-mode pre-commit` exits 0 with no error finding. `.githooks/pre-commit` chains that gate as its fifth check on the staged files; since 2026-12-17 it was deliberately not chained because it failed on findings that already existed. `docs/buildflow-run-policy.md` states the one-pipeline-at-a-time rule. The `pytest-test` step is skipped: the repository has no pytest tests.
- **`scripts/corpus-scale.sh`: repeatable runs on a large corpus** (2026-12-21, plan A9.1 to A9.4): `fetch` clones into `~/.cache/`, verifies the sha and refuses a moved sha without an override; `run` records one run with fixed flags and `--timing` to files plus a meta file; `sweep` runs 1, 2, 4 and 8 type-load workers and waits for a calm machine; `collect` prints one table with the result digest of each run. The peak memory is kept with its unit (`9.3 GiB`): the first version printed the number and said MiB whatever the report said. Self-test: 43 hermetic checks, the flake check `corpus-scale`. First use: kubernetes `b63bb470` on 2026-12-21, four runs with one result digest.
- **The website's social preview is complete and cannot go stale unnoticed** (2026-12-20, plan A30a): the landing page's card now carries the page title as `og:title` and `twitter:title`, the image's width, height and alt text, and `og:site_name`; documentation pages (Starlight) gained `og:image` with the same three companions and `twitter:image`; the preview image was recaptured from the corrected page; and the new `scripts/og-image.sh` stamps the image against the eight sources it shows (flake check `og-image`, `--regen` to recapture). Verified with a build: every tag renders exactly once, the sitemap lists 14 URLs, `robots.txt` names it, canonical URLs are absolute, and the live site serves the image.
- **Parallel type loading for trees with many modules** (2026-12-21, plan A8, issue #16): `--type-load-workers N` loads the type information of up to N modules at once in `--type-aware`, `--suggest-generics` and combined runs; the default of 1 keeps the one-module-at-a-time behavior. The result is the same as with one worker. Several type checks run at once, so memory use rises with the number of workers. The SDK mirrors the setting as `Options.TypeLoadWorkers`.
- **Lighthouse CI measures the live website** (2026-12-21, plan A30b): a `Lighthouse` workflow runs after every successful deploy and on demand, collects three Lighthouse runs each for the landing page, the installation guide and the output-formats guide, and asserts the median run against `website/lighthouserc.json`. The reports are uploaded as a workflow artifact, never to a public URL. The budgets come from the first run (three pages: performance 1, accessibility 1 and twice 0.96, best practices 1, search engine optimization 1): performance and best practices must stay at 0.95 or above, accessibility and search engine optimization at 1, and a missed budget fails the workflow. The landing page's first of three runs is cold (0.84 and 0.95 in two runs where the second and third scored 1), so performance keeps a margin and the median of three runs is asserted.
- **The task-boundary gate tells the truth on a loaded machine** (2026-12-21, plan A20b.5): `scripts/check-boundary.sh` prints a note when the one-minute load is more than twice the CPU count, runs its two `go test` commands with an explicit `-timeout 15m`, and shows the last 40 lines of BuildFlow's output when the lint step fails instead of discarding it. `--self-test` runs eight hermetic checks (the flake check `boundary-gate`), `--help` prints the header, and both modes exit instead of falling through into the gate.
- **Empty-snapshot guard in the docs-freshness gate** (2026-12-20, plan A20b, "guard C" of the empty-snapshot proposal): `scripts/check-docs-freshness.sh` now lists every `docs/status/*.md` that has no H1 or no content line beside stamps, banners and HTML comments, so a snapshot that a session left empty is seen instead of being archived by hand later. It warns by default and fails `--strict`. The script gained `--self-test` (six checks on a throwaway tree), which runs as the flake check `docs-freshness`.
- **Kubernetes generated files are filtered: marker-less `deepcopy.go` and `types_swagger_doc_generated.go`**
  (2026-12-17, gogenfilter v3.8.0, gogenfilter#104): kubernetes/kubernetes writes both under a license-only
  boilerplate, so they carry no "Code generated" line and polluted every scan (67 such files at `b63bb470`).
  Both are now detected by shape: a `deepcopy.go` whose top-level functions are all `DeepCopy`, `DeepCopyInto`
  or `DeepCopyObject`, and a `_swagger_doc_generated.go` carrying the `AUTO-GENERATED FUNCTIONS` banner. Two
  `--include-generated` categories restore them, `deepcopy` and `swagger-doc`, and `all` includes both. A
  hand-written `deepcopy.go` that declares anything else stays in the analysis.
- **`--json-out FILE`: a second render target from the same analysis** (2026-12-16, #15): `--html` puts the human
  report on stdout and carried nothing machine-readable, so the triage list (`hash`, `size`, `category`,
  occurrences, `generics_candidate`) cost a second `--json` scan of the same tree — 54.6 s wall and 771 MB of
  allocations on a 301-file consumer repo. `--json-out` renders the JSON document from the SAME analysis (the
  match stream is buffered once and replayed to both renderers, so crawl and detection never run twice) and
  keeps the sidecar identical to what `--json` alone emits for the same matches, suppression, and `--sort`
  order, including the `anchor_id` values the HTML report deep-links to. It creates missing parent directories
  (like `--html-out`) and refuses combinations that would silently drop the file (`--all`, `--dump-tokens`,
  `--list-patterns`, `--recommend-threshold`, `--diff-report`) or overwrite the HTML report (shared path).
- **`--json-out` on `check` and `stats`** (2026-12-17): both subcommands write the sidecar from the groups they
  already built, so `check --json-out triage.json` yields the `check --json` document (the new groups plus the
  `baseline` block) beside the text report, and `stats --json-out stats.json` the statistics document of
  `stats --format json`. Both used to reject the flag as unknown. `check` refuses a path that names its baseline
  file, `stats` one that names `--output-file`, and every command refuses `--json-out -` (stdout carries the
  primary report).
- **`--timing` tells a type-aware run where the time goes** (2026-12-17, closes #17): `type-load` lists one row
  per Go module, slowest first, with `N/M files typed`; the former `print` row is split into `search-wait` (the
  time the output phase waited for the search) and `print` (formatting after the last match arrived); a
  `peak memory` row gives the high-water mark of the process's resident memory (Linux and macOS).
- **The type load shows progress and reports what it skipped** (2026-12-17): `--type-aware` and
  `--suggest-generics` print one line per module as its types load (`N/M files typed in X`). Under `--verbose`
  every file without type information is listed with its reason: a test file (the load covers no tests), a file
  built for another platform, a 0-byte file, or one removed after the crawl.
- **`scripts/ci-green.sh`: a per-commit CI-green check over every gate workflow** (2026-12-19): one line per workflow and the exit code 0 when all are green, 1 when not, 2 on a usage error or a commit without runs; flags `--sha`, `--wait`, `--retry` and `--all`. It replaces the hand-rolled `gh run list` poll.
- **The Clone Detection workflow is a real gate** (2026-12-19): it builds art-dupl from the commit it checks (it installed `@latest`), requires the committed baseline, runs a `check` command that exists, writes the JSON report with `--json-out` for the failure artifact, and triggers on `fork`. Before, the step passed `--output-dir`, which `check` does not know, so it always failed behind `|| true`, and no baseline file existed. `.art-dupl-baseline.json` is now committed, recorded at `-t 15` with zero clone groups. To accept new clones: `go run ./cmd/art-dupl baseline . -t 15` and commit the file with the change that added them.
- **The boundary gate fails on an untidy module file** (2026-12-19): `scripts/check-boundary.sh` runs `go mod tidy` and fails when `go.mod` or `go.sum` change, leaving the tidied files in the tree. The CI Lint job ran that check and the local gate did not, which is how the dependency refresh went red on 2026-12-18.
- **Reports and baselines record which git tree was scanned** (2026-12-19): text footers read `[art-dupl <version>, tree <sha>]` (`tree <sha> dirty` with uncommitted changes), JSON reports carry a `tree` field, HTML reports show a tree badge, and `art-dupl baseline` stores the tree in the baseline file, which `check` records but never compares; outside a git repository the output is unchanged. Closes #19.
- **`scripts/ledger-diff.sh` lists the clone groups a `-t 1` self-scan shows that `docs/SELF_CLEAN_LEDGER.md` has not recorded** (2026-12-19): groups are keyed by their content hash, which survives a move. The script exits 1 while there is a group to judge, and `--record` appends one `ledger-group` line per new group. Its `--self-test` (19 checks on a throwaway fixture) runs as the flake's `ledger-diff` check. The first run found one group nobody had judged; it is extracted (see Chore).
# Changelog

All notable changes to art-dupl will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

- **A performance guide built on measured runs** (2026-12-22, plan A29c): `docs/PERFORMANCE.md` is rewritten
  around three trees (333, 3,443 and 9,603 files analyzed): the wall of every stage, what each flag is worth
  (`--workers`, `--search-workers`, `--type-load-workers`, `--incremental`, `--cache-dir`, `--timing`,
  `--json-out`), and a list of what was not measured. The old guide promised a tree of 5,000 files in under a
  minute; the measured tree of 9,603 files takes 19m58s with defaults and 42m49s in combined mode. It also
  called `--incremental` incompatible with `--type-aware`, which has been wrong since the incremental parser
  took type data. The website's performance page carries the same tables, `HOW_TO_USE.md` links both, and the
  README's performance section no longer recommends a parse-cache flag that slowed every measured run.
- **Three micro-benchmarks of the suffix-tree search walk- **Three micro-benchmarks of the suffix-tree search walk, and a runner for before/after comparisons** (2026-12-21, plan A29b): `BenchmarkWalkTransAllocs`, `BenchmarkStackBufferFallback` and `BenchmarkContextListPool` in `suffixtree/micro_bench_test.go`, guarded by the allocation gate; they show that the pool saves two allocations per context list at every walk depth and that a walk allocates about 1.2 objects per token in the tree. `scripts/bench-ab.sh` compares two builds on one corpus in alternating rounds, writes one benchstat file per arm from the timing report, digests every run's clone set, and can wait for a calm machine (`--calm-load`); `--self-test` checks it.
- **`scripts/fix-rows.py` strikes table rows only when the row is unambiguous** (2026-12-21, plan A21a): the documentation tool that rewrites a table row into `| ~~3~~ **verdict** | ~~cell~~ |` now requires a bare row number to sit on exactly one row of the file and an anchored verdict (`{"3": ["anchor text", "verdict"]}`) to match exactly one row carrying the anchor; otherwise it exits 2 and writes nothing. `--dry-run` reports without writing. The session tool it replaces matched by row number alone and struck the first match, which over-struck seven rows in a pass. 19 hermetic probes under `--self-test`, run by the flake check `fix-rows`. Prose strikes were the second session tool; they go through `scripts/annotate-status-items.py` (`N@anchor` keys, `--verify` to preview), and both old call forms still work through forwarders.
- **The pipeline's findings gate runs on manual commits** (2026-12-21, plan A26b.3 to A26b.6): `.buildflow-baseline.json` records the reviewed findings (three whole-rule accepts with their reasons in AGENTS.md, and 85 exact identifiers of the file-size check), `.buildflow.yml` names it, and `buildflow --build-mode pre-commit` exits 0 with no error finding. `.githooks/pre-commit` chains that gate as its fifth check on the staged files; since 2026-12-17 it was deliberately not chained because it failed on findings that already existed. `docs/buildflow-run-policy.md` states the one-pipeline-at-a-time rule. The `pytest-test` step is skipped: the repository has no pytest tests.
- **`scripts/corpus-scale.sh`: repeatable runs on a large corpus** (2026-12-21, plan A9.1 to A9.4): `fetch` clones into `~/.cache/`, verifies the sha and refuses a moved sha without an override; `run` records one run with fixed flags and `--timing` to files plus a meta file; `sweep` runs 1, 2, 4 and 8 type-load workers and waits for a calm machine; `collect` prints one table with the result digest of each run. The peak memory is kept with its unit (`9.3 GiB`): the first version printed the number and said MiB whatever the report said. Self-test: 43 hermetic checks, the flake check `corpus-scale`. First use: kubernetes `b63bb470` on 2026-12-21, four runs with one result digest.
- **The website's social preview is complete and cannot go stale unnoticed** (2026-12-20, plan A30a): the landing page's card now carries the page title as `og:title` and `twitter:title`, the image's width, height and alt text, and `og:site_name`; documentation pages (Starlight) gained `og:image` with the same three companions and `twitter:image`; the preview image was recaptured from the corrected page; and the new `scripts/og-image.sh` stamps the image against the eight sources it shows (flake check `og-image`, `--regen` to recapture). Verified with a build: every tag renders exactly once, the sitemap lists 14 URLs, `robots.txt` names it, canonical URLs are absolute, and the live site serves the image.
- **Parallel type loading for trees with many modules** (2026-12-21, plan A8, issue #16): `--type-load-workers N` loads the type information of up to N modules at once in `--type-aware`, `--suggest-generics` and combined runs; the default of 1 keeps the one-module-at-a-time behavior. The result is the same as with one worker. Several type checks run at once, so memory use rises with the number of workers. The SDK mirrors the setting as `Options.TypeLoadWorkers`.
- **Lighthouse CI measures the live website** (2026-12-21, plan A30b): a `Lighthouse` workflow runs after every successful deploy and on demand, collects three Lighthouse runs each for the landing page, the installation guide and the output-formats guide, and asserts the median run against `website/lighthouserc.json`. The reports are uploaded as a workflow artifact, never to a public URL. The budgets come from the first run (three pages: performance 1, accessibility 1 and twice 0.96, best practices 1, search engine optimization 1): performance and best practices must stay at 0.95 or above, accessibility and search engine optimization at 1, and a missed budget fails the workflow. The landing page's first of three runs is cold (0.84 and 0.95 in two runs where the second and third scored 1), so performance keeps a margin and the median of three runs is asserted.
- **The task-boundary gate tells the truth on a loaded machine** (2026-12-21, plan A20b.5): `scripts/check-boundary.sh` prints a note when the one-minute load is more than twice the CPU count, runs its two `go test` commands with an explicit `-timeout 15m`, and shows the last 40 lines of BuildFlow's output when the lint step fails instead of discarding it. `--self-test` runs eight hermetic checks (the flake check `boundary-gate`), `--help` prints the header, and both modes exit instead of falling through into the gate.
- **Empty-snapshot guard in the docs-freshness gate** (2026-12-20, plan A20b, "guard C" of the empty-snapshot proposal): `scripts/check-docs-freshness.sh` now lists every `docs/status/*.md` that has no H1 or no content line beside stamps, banners and HTML comments, so a snapshot that a session left empty is seen instead of being archived by hand later. It warns by default and fails `--strict`. The script gained `--self-test` (six checks on a throwaway tree), which runs as the flake check `docs-freshness`.
- **Kubernetes generated files are filtered: marker-less `deepcopy.go` and `types_swagger_doc_generated.go`**
  (2026-12-17, gogenfilter v3.8.0, gogenfilter#104): kubernetes/kubernetes writes both under a license-only
  boilerplate, so they carry no "Code generated" line and polluted every scan (67 such files at `b63bb470`).
  Both are now detected by shape: a `deepcopy.go` whose top-level functions are all `DeepCopy`, `DeepCopyInto`
  or `DeepCopyObject`, and a `_swagger_doc_generated.go` carrying the `AUTO-GENERATED FUNCTIONS` banner. Two
  `--include-generated` categories restore them, `deepcopy` and `swagger-doc`, and `all` includes both. A
  hand-written `deepcopy.go` that declares anything else stays in the analysis.
- **`--json-out FILE`: a second render target from the same analysis** (2026-12-16, #15): `--html` puts the human
  report on stdout and carried nothing machine-readable, so the triage list (`hash`, `size`, `category`,
  occurrences, `generics_candidate`) cost a second `--json` scan of the same tree — 54.6 s wall and 771 MB of
  allocations on a 301-file consumer repo. `--json-out` renders the JSON document from the SAME analysis (the
  match stream is buffered once and replayed to both renderers, so crawl and detection never run twice) and
  keeps the sidecar identical to what `--json` alone emits for the same matches, suppression, and `--sort`
  order, including the `anchor_id` values the HTML report deep-links to. It creates missing parent directories
  (like `--html-out`) and refuses combinations that would silently drop the file (`--all`, `--dump-tokens`,
  `--list-patterns`, `--recommend-threshold`, `--diff-report`) or overwrite the HTML report (shared path).
- **`--json-out` on `check` and `stats`** (2026-12-17): both subcommands write the sidecar from the groups they
  already built, so `check --json-out triage.json` yields the `check --json` document (the new groups plus the
  `baseline` block) beside the text report, and `stats --json-out stats.json` the statistics document of
  `stats --format json`. Both used to reject the flag as unknown. `check` refuses a path that names its baseline
  file, `stats` one that names `--output-file`, and every command refuses `--json-out -` (stdout carries the
  primary report).
- **`--timing` tells a type-aware run where the time goes** (2026-12-17, closes #17): `type-load` lists one row
  per Go module, slowest first, with `N/M files typed`; the former `print` row is split into `search-wait` (the
  time the output phase waited for the search) and `print` (formatting after the last match arrived); a
  `peak memory` row gives the high-water mark of the process's resident memory (Linux and macOS).
- **The type load shows progress and reports what it skipped** (2026-12-17): `--type-aware` and
  `--suggest-generics` print one line per module as its types load (`N/M files typed in X`). Under `--verbose`
  every file without type information is listed with its reason: a test file (the load covers no tests), a file
  built for another platform, a 0-byte file, or one removed after the crawl.
- **`scripts/ci-green.sh`: a per-commit CI-green check over every gate workflow** (2026-12-19): one line per workflow and the exit code 0 when all are green, 1 when not, 2 on a usage error or a commit without runs; flags `--sha`, `--wait`, `--retry` and `--all`. It replaces the hand-rolled `gh run list` poll.
- **The Clone Detection workflow is a real gate** (2026-12-19): it builds art-dupl from the commit it checks (it installed `@latest`), requires the committed baseline, runs a `check` command that exists, writes the JSON report with `--json-out` for the failure artifact, and triggers on `fork`. Before, the step passed `--output-dir`, which `check` does not know, so it always failed behind `|| true`, and no baseline file existed. `.art-dupl-baseline.json` is now committed, recorded at `-t 15` with zero clone groups. To accept new clones: `go run ./cmd/art-dupl baseline . -t 15` and commit the file with the change that added them.
- **The boundary gate fails on an untidy module file** (2026-12-19): `scripts/check-boundary.sh` runs `go mod tidy` and fails when `go.mod` or `go.sum` change, leaving the tidied files in the tree. The CI Lint job ran that check and the local gate did not, which is how the dependency refresh went red on 2026-12-18.
- **Reports and baselines record which git tree was scanned** (2026-12-19): text footers read `[art-dupl <version>, tree <sha>]` (`tree <sha> dirty` with uncommitted changes), JSON reports carry a `tree` field, HTML reports show a tree badge, and `art-dupl baseline` stores the tree in the baseline file, which `check` records but never compares; outside a git repository the output is unchanged. Closes #19.
- **`scripts/ledger-diff.sh` lists the clone groups a `-t 1` self-scan shows that `docs/SELF_CLEAN_LEDGER.md` has not recorded** (2026-12-19): groups are keyed by their content hash, which survives a move. The script exits 1 while there is a group to judge, and `--record` appends one `ledger-group` line per new group. Its `--self-test` (19 checks on a throwaway fixture) runs as the flake's `ledger-diff` check. The first run found one group nobody had judged; it is extracted (see Chore).

### Fixed

- **A suppressed clone group states the property that failed instead of extraction advice** (2026-12-21, plan A9.6): the four property-engine labels (`property-control-flow`, `property-roi`, `property-parameterizable`, `property-engine`) had no entry in the reason table, so `--explain` printed lines like `why: Consider extracting to shared test utility` on groups the tool had just decided not to show (299 of 340 on kubernetes). Each label now states its reason; nothing else about those groups changes.
- **The Python scripts pass the security scan without a remaining finding** (2026-12-21, plan A20b.1): `scripts/fix-rows.py` carries the executable mark like its siblings and is formatted the way the pipeline's formatter wants; the nine informational findings and the one warning of `bandit-check` that belong to committed records and to scripts that run fixed tools are accepted with their reasons in `.buildflow-baseline.json`, so the step exits 0 at the strictest threshold.
- **Three oversized production files are split along responsibility seams** (2026-12-21, plan A19b.2 to A19b.4), same-package moves of whole declarations with the code lines unchanged as a multiset: `cache/file_cache.go` 584 to 310 lines (new `entry.go`, `key.go`, `metadata.go`, `prune.go`), `cmd/run_analysis.go` 573 to 151 (new `run_buildtree.go`, `run_setup.go`), `syntax/syntax.go` 568 to 256 (new `node.go`, `units.go`). Race tests of the three packages, the whole-repository lint (0 issues), the architecture lint and the clone check are green. Test files are not split: they are recorded in the findings baseline.
- **Shell and Python script findings** (2026-12-21): three unquoted expansions flagged by shellcheck in `scripts/bench-realworld.sh` and `scripts/check-coverage.sh` (the package list is an array now), four possible `None` dereferences in the self-test of `scripts/citation-sweep.py`, and two unused names in `scripts/sync-review-index.py`.
- **Documentation links and the site title did not meet the contrast requirement in light mode** (2026-12-21, plan A30b): Lighthouse's `color-contrast` audit failed on the installation guide and the output-formats guide (accessibility 0.96 against 1.00 on the landing page). Text links and the site title used `#ca8a04`, 2.94:1 on white and 2.81:1 on the navigation background where 4.5:1 is required. The light theme's accent is `#a16207` now: 4.92:1 on white, 4.71:1 on the navigation background, 4.51:1 on the inline-code background, and white text on the accent 4.92:1 (WCAG relative luminance; the same arithmetic reproduces the ratios the audit reported). Lighthouse run 50808266568 then scored accessibility 1 on all three pages in all nine reports, and the accessibility budget is 1 since.
- **The website's dependency audit had never run** (2026-12-21): the Deploy Site workflow's audit step carried npm's `--omit=dev` behind `continue-on-error: true`. The flag came in with npm on 2026-07-13 and survived the pnpm migration on 2026-08-15; pnpm 9, 10 and 11 all reject it, so the step printed `Unknown option: 'omit'` on every run while the workflow stayed green (read in the oldest retained run, of 2026-09-22). The step now runs `pnpm audit --audit-level=high` over all dependencies and fails the run on any high or critical advisory; the HTML validation step, which could not fail a run either, is a gate now too, and no workflow step carries `continue-on-error: true` any more. A lockfile update inside the declared ranges moved six packages to patched versions (`fast-uri` 3.1.5 to 3.1.9, `sharp` 0.35.4 to 0.35.6, `source-map-js` 1.2.1 to 1.3.0, `undici` 8.10.2 to 8.14.1, `postcss-selector-parser` 6.1.4 to 6.1.6, `semver` 7.8.5 to 7.8.6): 25 advisories became 3, all moderate and all in `css-what` 7.0.0, accepted for now because it parses only the site's own SVGs at build time and the patched version 8 is outside the ranges `svgo` 4.1.0 and `css-select` 6 declare. Proven with the pinned pnpm 11.20.0: frozen install, type check, 15 pages built, HTML valid, both gate commands green.
- **The website said the tool has seven output formats** (2026-12-20): the landing page's hero strip and paragraph, its description, a feature card, the output section's title and list, the documentation's meta description and the output-formats guide all said seven. There are eight: the LSP output (`--lsp`) shipped on 2026-10-06 and was missing from the list, the guide and the feature inventory. All say eight now, the guide documents LSP from `HOW_TO_USE.md`, and `FEATURES.md` carries an LSP row.
- **`--type-aware` crashed on a `.go` file without a package clause** (2026-12-15): one doc-only file (a `doc.go`
  that holds only comments, a snippet) made every `--type-aware`, `--suggest-generics` or combined run die with a
  nil-pointer panic while loading types. The loader now skips such files by design.
- **`--all` wrote an empty `report.csv`** (2026-12-17): the file had been 0 bytes for as long as `--all`
  existed, because its printer was never told to write CSV, and nothing checked report contents. It now holds
  the statistics report in CSV form (threshold, detection methods, file and clone counts, duplication ratio,
  health score). `--all --explain` and `--all --rich-text` also reach `report.text` now.
- **Identical runs of `--all` (and of every format) list clone groups in a fixed order** (2026-12-17): two
  groups that tie on the sort criterion, such as the same size under the default `--sort size`, came out in
  map-iteration order, so text, plumbing, SARIF and HTML reports flipped between orderings from run to run
  (measured: 11 against 9 across 20 identical runs). Ties now fall back to the group hash.
- **`--type-aware` survives files that vanish or carry no package clause** (2026-12-17): a file removed between
  the crawl and the type load is skipped by design instead of depending on what go/packages happened to return,
  and a preloaded AST without a position returns an error instead of crashing the run.
- **A starved `go build` no longer aborts the `cmd` test package** (2026-12-18): the helper that builds the binary
  for the process-level tests had no bound, so on an overloaded host it ran into the package timeout and took every
  remaining test with it (observed at a host load of 300: `TestHTMLAutoWriteOnRealPTY`, 7m34s into its build). The
  build is bounded at five minutes now and fails only its own test, naming the cause.
- **CI reads the Go version from `go.mod`** (2026-12-19): every `setup-go` step uses `go-version-file: go.mod`; the arch-lint workflow lost its hand-written `GOTOOLCHAIN` pin and the performance workflow its `GO_VERSION` variable; the Test matrix lost its `go-version` dimension.
- **CI generates templ with the go.mod-pinned generator** (2026-12-19): all five workflow steps run `go run github.com/a-h/templ/cmd/templ generate`. The hand-pinned `templ@v0.3.1020` step regenerated `printer/report_templ.go` with calls to `templ.ResolveAttributeValue` and `templ.JoinURLErrs`, which the v0.3.1118 runtime no longer has, and turned the Test and Coverage jobs red on 2026-12-18.
- **`go.sum` is tidy after the dependency refresh** (2026-12-19): `go mod tidy` removed 68 stale lines and one unused indirect requirement (`github.com/klauspost/cpuid/v2`); the nix `vendorHash` moved with it.
- **`--files` honors `.gitignore` rules** (2026-12-19): paths piped to `--files` bypassed every ignore rule, while the argument validation and `AGENTS.md` named the positional path as the root those rules are read from. The stdin feed now applies the rules found from the positional path (the current directory when there is none), exactly as the directory walk does; `--include-ignored` takes the list as given. A list that comes from `git ls-files` is unaffected, because that list excludes ignored files already. `HOW_TO_USE.md` states the four behaviors of the flag.

### Chore

- **One linter fewer, and no dead reference in the lint configuration** (2026-12-21, plan A27b): `gochecknoglobals` is disabled. In three months none of its findings was wanted: 49 suppression directives protected deliberate package-level tables, defaults and test seams, and those directives are now plain comments carrying their reasons. Three directives for a linter that is not enabled and one exclusion entry that matched nothing are removed, so the lint-config audit reports nothing. 103 linters remain enabled with 0 findings.
- **The Go version pin in `go.mod` is `go 1.27.1` again** (2026-12-15): a dependency sweep had rewritten it to
  `go 1.27`, against the pin policy, and `TestGoModPinsPatchVersion` stayed red for 16 days.
- **The templ generator is pinned inside the module graph** (`tools.go`, build tag `tools`): the nix build now
  generates templ components with the `go.mod` templ version. The nixpkgs CLI floats ahead of it and emits code
  that the pinned templ runtime cannot compile.
- **CI pins golangci-lint v2.16.0** in the Lint job and asserts the pin in a `lint-version-pinned` flake check:
  the action's bundled lint could not read the export data of the Go 1.27.4 toolchain.
- **The `.gitignore` matchers share one rule loop** (2026-12-17, monthly self-scan): `IsIgnored` and `IsIgnoredDir`
  duplicated about thirty lines that differed in one call. Both are one-line wrappers over a single evaluator now,
  with no behavior change.
- **The task-boundary gate fails on lint warnings again** (2026-12-17): `scripts/check-boundary.sh` ran
  `buildflow -s golangci-lint`, which reports warning-severity findings and still exits 0, so the gate's lint stage
  passed a tree that carried a `varnamelen` finding. The gate passes `--fail-on warning` now.
- **The `--json-out` one-analysis promise is pinned** (2026-12-18): a context-carried counter
  (`withAnalysisCounter`) lets `TestJSONOutSharesOneAnalysis` assert that the `--html --json-out` run performs
  exactly one analysis, `TestDrainMatchesStopsOnCancel` covers the drain's cancellation path, and `art-dupl --help`
  shows the `--html --json-out` triage example.
- **Dependency refresh** (2026-12-18): templ v0.3.1070 → v0.3.1118, `charm.land/lipgloss/v2` v2.0.6 → v2.1.1,
  ginkgo v2.34.0 → v2.38.0, gomega v1.44.0 → v1.46.0, go-diff v1.4.0 → v1.4.5, pflag v1.0.10 → v1.1.0,
  xxh3 v1.1.0 → v1.2.1, x/sync v0.24.0 → v0.25.0 and x/tools v0.52.0 → v0.54.0, with their indirect pins.
  `github.com/a-h/parse` follows templ's own requirement (v0.0.42). `printer/report_templ.go` is regenerated:
  the new generator no longer emits `templ.ResolveAttributeValue` or `templ.JoinURLErrs`, which the new runtime
  no longer has. The nix `vendorHash` is refreshed and the allocation budget of `BenchmarkMemoryUsage` is
  tightened by one (4824 → 4823).
- **`.goreleaser.yaml` uses the list form `formats` for archive overrides** (2026-12-19): the deprecated `archives.format_overrides.format` key is gone and the output is unchanged (Windows stays a zip). The `brews` and `dockers` deprecation notices stay on purpose: both migrations change the release artifact and are an owner decision (TODO row "Migrate the two deprecated goreleaser pipes").
- **CLI framework moved to fang v2** (2026-12-19): the import path is `charm.land/fang/v2` (v2.1.0) and the v1 module is gone from `go.mod`. Help and error output are byte-identical to v1 (nine invocations compared, with and without color); no golden changed. The new process test `TestCLIErrorOutput_Process` pins the unknown-flag message, its stream and the exit code. The `encoding/json` to `json/v2` finding of the same fleet scan stays declined (ADR-0024).
- **Two Nix linters guard `flake.nix`** (2026-12-19): the flake checks `statix` (anti-patterns) and `deadnix` (unused bindings and arguments, the vet-style pass) run on every `nix flake check`. Both found the file clean on their first run, so the checks pin that state; each was proven to fail on a planted defect.
- **The two `--json-out` sidecar writers share one helper** (2026-12-19, found by the first `ledger-diff` run): `check` and `stats` each closed the sidecar file and joined the close error in their own two-statement tail. Both now call `writeJSONOutFile` (`cmd/report_paths.go`), which creates the file, hands it to the writer and always closes it; `openJSONOutFile` and `closeJSONOutFile` folded into it. Output and exit codes are unchanged.
- **A stray BuildFlow probe file is gone from the repository root** (2026-12-19): `buildflow-fsprobe-1646633396`, 2048 bytes written by a filesystem-speed probe that a killed BuildFlow pipeline left behind and an auto-commit swept in on 2026-11-23. It is removed, and `.gitignore` now ignores `/buildflow-fsprobe-*`.

## [0.10.0] - 2026-11-23

> **Upgrade note (added 2026-12-17):** the serialized token stream changed four times in this release (cache version 5 to 9: type-alias and instantiation markers, constant attribute values, static markup text, constant CSS values). Incremental caches rebuild themselves, but a recorded baseline does not: **run `art-dupl baseline` again**, or `check` reports the whole tree as new. `check --baseline-version-must-match` refuses such a comparison and names both analyzers.

### Added

- **`DetectV2` scan-coverage in the SDK provider** (2026-11-23): `pkg/provider` now implements go-finding's `DetectorV2` — `Detect(ctx)` gains a v2 twin returning `DetectResult{Findings, FilesScanned}`, with `FilesScanned` = the real crawl count instead of the always-zero placeholder BuildFlow previously rendered (indistinguishable from a genuine zero). `SkippedModules` stays empty by the never-skip policy; v1 `Detect` is unchanged and v1/v2 finding parity is pinned by test.
- **CI Fetchability lane** (2026-11-23): a dedicated CI job proves the pinned go-finding versions are downloadable from the module proxy — the tag exists on `proxy.golang.org`, not just as a local git object (catches the 410-Gone / poisoned-tag class before a release depends on it).

- **`signature-fragment` actionability pattern** (2026-11-22): kills the Go-snippet signature-tail junk class in `.templ` files — two embedded helpers whose signatures merely end alike (`..., lang Lang) string`) no longer surface the shared tail as its own clone fragment at low thresholds (user-reported webphone `-t 3` junk). Fires only when every instance's root is a `GoSnippet` node with base type ∈ {FuncType, Field, FieldList} (the golang/templ node enums overlap numerically, so the flag reaches the actionability layer via `domain.CloneNode.GoSnippet`); statement fragments, markup, and plain `.go` files are untouched. Pattern count 42 → 43; five pinned corpora byte-identical at default threshold; SARIF golden regenerated for the new rule descriptor. See `docs/ACTIONABILITY_PATTERNS.md`.
- **PATH-shadow warning on `version`** (2026-11-22): plain `art-dupl version` (`--json`/`--short` stay machine-clean) warns when multiple `art-dupl` binaries resolve on PATH, probing each foreign copy's own `version --short` (2s timeout) and naming which copy wins — the stale-binary diagnosis class (a 2026-10-18 build silently serving a 2026-11-22 debugging session) surfaced twice in one week (`cmd/path_shadow.go`).
- **`check` reports the baseline split** (2026-11-06, #12): the summary line is now
  `Found total N clone groups (B in baseline, W new[, S suppressed])` instead of a single count that mixed
  baseline-accepted groups with newly introduced ones — the only number a CI verdict depends on no longer
  requires a jq pass over the baseline JSON. Check summaries also stamp the build version.
- **`check --baseline-version-must-match`** (2026-11-06, #13): baselines now record the analyzer identity that
  produced them (binary version, algorithm revision, and a hashing-policy fingerprint over detection mode,
  `--type-aware`, `--suggest-generics`, and serialization width). With the flag, `check` refuses to compare when
  the recorded policy differs and names both analyzers; without it, a baseline recorded by another build silently
  lives in a different hash space and reports the whole tree as new. Opt-in: existing baselines and CI keep
  working unverified, and a rebuild of the same algorithm does not invalidate a baseline.
- **Static markup text participates in templ detection** (2026-11-06, #14): text inside `.templ` markup is markup
  identity, not noise — `TextContent` (node type 102) hashes it, so parallel-by-design sections that render
  different words (`<th>File</th>` vs `<th>Author</th>`) no longer clone. Semantic mode collapses whitespace runs
  and coalesces the parser's line-break-split text nodes (reflowing a paragraph is not a clone difference); exact
  mode hashes verbatim; structural mode ignores values. Go-only corpora are unchanged at `-t 1/2/5`; templ-heavy
  corpora drop only text-divergent groups (DiscordSync `-t 1` 112→93 shown, nsfw-classifier 147→129).
  See [`docs/benchmarks/templ-text-precision-2026-11-06.md`](docs/benchmarks/templ-text-precision-2026-11-06.md).
  CacheVersion 7 → 8.
- **Go snippets in `.templ` files classify as Go** (2026-11-06, #11): nodes parsed from embedded Go carry a
  `GoSnippet` marker, so category and fix suggestions come from the Go table. A Go parameter fragment inside a
  templ file was previously rated `conditional` and told to "extract the shared markup block to a child templ
  component"; it now matches how the same fragment classifies in a `.go` file.
- **`templ-children-idiom` actionability pattern** (2026-10-16, #7): a bare `{ children... }` slot-injection expression in `.templ` files is templ's composition mechanism — any two wrapper components produced an identical token and a clone group with an inapplicable "extract to component" suggestion. The pattern suppresses such groups (still surfaced by `--show-suppressed`, disable-able via `--disable-pattern templ-children-idiom`); scoped by `.templ` filename because templ node 22 numerically collides with `golang.FuncLit`.
- **Binary provenance on every text report** (2026-10-16, #8): when release ldflags are absent, `GetVersion()` falls back to `debug.ReadBuildInfo()` — `go install` builds report their module version (`v0.9.0`), checkout builds report `dev-<short vcs.revision>` (commit/date fall back to `vcs.revision`/`vcs.time`). The text report's summary lines stamp the effective version (`Found total N clone groups. [art-dupl <version>]`), so a pasted report names its build without `go version -m` archaeology; `version --json/--short` print the resolved values. Directly-constructed printers keep the historical footer bytes.
- **Pre-release version-stamp gate** (2026-10-16, #5): `scripts/pre-release-check.sh --version vX.Y.Z` now asserts CHANGELOG.md's newest `## [X.Y.Z]` header equals the pending tag — `flake.nix` derives the stamped version from it, so tagging without the changelog section ships binaries reporting the PREVIOUS version (the v0.7.1/v0.7.2/v0.9.0 drift class).
- **ADR-0028: go-finding adapter stays library-only** (2026-10-16, #3): ratifies that `printer/finding` serves embedders and constant-homes the GroupID=hash interchange contract; there is no `--output finding` CLI format and `Report.Summary` stays unfilled (no production caller). Consumers reach findings via `--sarif` + `FindingsFromSARIF`.
- **Local summary of the go-finding integration evaluation** (2026-10-16, #4): `docs/feedback/2026-06-05_art-dupl-integration-evaluation.md` summarizes the upstream verdict (consumer-side output layer only) with a link to the canonical doc in the go-finding repo — readers of this repo no longer hit a dead path.
- **`nil-guard-after-helper` actionability pattern** (2026-10-11, plan T13): suppresses canonical early-return preludes (`x := H(y)` + `if x == nil { return false }`, 2–4 statements, either comparison order). FP-guarded: guard bodies must return only plumbing — resource-closing returns (`return tx.Rollback()`), error construction, and state mutation stay actionable; comma-ok guards deliberately declined. Data-backed by 2 branching-flow accept directives. Lone guards stay `guard-clause`; 2-statement assign+nil-check shapes keep their `assign-error-check` label (higher priority, same suppression outcome).
- **Option-apply-loop covers seeded/guarded constructors** (2026-10-11, plan T13 gap fix): target seeding (`cfg := defaultConfig()`, `cfg := Config{seed: true}`) and lookup guards (`if !ok { return }`) before the apply loop now match — closing 4 measured false-candidate families (`2384b605 754d60f8 87e6d65d 67761296`). Seeds carrying closures or nested literals (real defaulting logic) do NOT match. Corpus: go-cqrs-lite `-t 2` candidate families 33→29; default-threshold output byte-identical on all 6 repos.
- **Already-generic annotation** (2026-10-11, plan T6): generics candidates that already instantiate a shared declared generic but diverge at plain-type positions too (the per-exporter `type Option = catalog.Option[Exporter]` wrapper class) carry "already instantiates shared generics — further extraction may be over-engineering" in their hint instead of a plain extraction push; pure reuse groups keep the "Reuse existing generic" suggestion without the note.
- **Accept-directive placement near-miss hints** (2026-10-11, plan T15): a directive 6–10 lines above a clone group's start (outside the 5-line acceptance window, inside the intent radius) now prints a stderr hint naming the distance and window — the classic "directive above the doc comment, flagged range inside the body" surprise. Text/HTML formats only (machine formats stay diagnostics-free); prints even under `--quiet`.
- **Actionability patterns `append-collector-tail` + `option-apply-loop`** (2026-10-11, plan T12): suppress clone groups that are Go collector plumbing rather than duplicated algorithms — `out := make([]T, 0, n)` / `out = append(out, x)` shapes with guard-only control flow (deep-copy plumbing `slices.Clone`/`maps.Clone` + plain copies explicitly allowed; domain-receiver `.Clone()` still counts as real logic), and bare option-apply constructor loops (`for _, opt := range opts { opt(x) }`). Matchers identify node roles by TYPE, never by child position (AssignStmt serializes `[rhs..., lhs...]`). Corpus effect at `-t 2` (`--no-actionability` candidate families, 3-binary sweep at pinned HEADs): go-cqrs-lite 54→33, art-dupl 4→0, go-sse 1→0, go-paperless 1→0, branching-flow 1→0; default-threshold output byte-identical on all 6 repos (clone-free invariant holds). Generics-candidacy precision after labeling the 33 survivors: 10/33 = 30.3% on the session-2-compatible criterion, 2/33 strict — the surviving false mass is pattern gaps (see `docs/research/2026-10-11_suggest-generics-precision-baseline.md` ledger + `data/2026-10-11_precision-remeasure/`).
- **Reuse-existing-generic suggestions** (2026-10-11, plan T5): a syntax-level generic-declaration index (`map[qualified name]typeParamCount`, collected during the parse walk) turns candidates whose divergent types are all instantiations of one already-declared generic into "Reuse existing generic `Foo[T]`" instead of "extract a new abstraction" (CLI + SDK; `printer.WithGenericDecls`).
- **Instantiation-aware hints + per-module type loader** (2026-10-11, plan T7/T8/T9): `types.Info.Instances` marks `IndexExpr`/`IndexListExpr` as instantiations in `--type-aware`/`--suggest-generics` modes (the instantiated type string lands in `VarType`, so the erased pass sees type-argument divergence positions); groups differing only in type arguments get the hint "differs only in generic instantiation: `list[int]` vs `list[string]`". Root-caused and fixed the field-recall mystery along the way: `LoadTypeAwareData` now groups files by nearest `go.mod` ancestor and loads per module (`Config.Dir` at the module root) — foreign-module corpora previously collapsed into one erroring `command-line-arguments` pseudo-package. Corpus candidates at `-t 2` went 0 → 152/2/3/0/2 (cqrs/sse/paperless/discordsync/branching-flow). CacheVersion 6.
- **Executable limitation tests for the documented artifacts** (2026-10-11, plan T2/T3): the instantiation-vs-indexing collision is fixture-verified and pinned (`syntax/golang/instantiation_test.go` — semantic default keeps them equivalent BY DESIGN, type-aware hashes differ via the Instances marker); the templ `-t 1` whole-file phantom and structural-mode equivalence classes carry CURRENT-behavior pins (drift protection for documented artifacts, not behavior changes).
- **`types.Unalias` in type strings** (2026-10-11, plan T4): alias vs direct spellings of the same type now produce identical `VarType` strings (population-time in `identTypeString`), eliminating the alias/import-alias false-divergence class; import-alias spelling was already path-canonical (pinned by test). CacheVersion 5→6.
- **Lint in the fast boundary gate** (2026-10-11): `scripts/check-boundary.sh` now runs `buildflow -s golangci-lint` (detect-only, ~13s warm) after build+vet+race — session 2 shipped 8 real lint findings through a green lintless gate.
- **SARIF related locations + region snippets** (2026-10-11): CLI SARIF results in a multi-occurrence group now carry `relatedLocations` — one entry per sibling occurrence with its physical location and a `clone-of` message, matching what go-finding `Report.ToSARIF()` emits. The **primary** region carries the clone's source text as `region.snippet` (omitted when no fragment was extracted); related regions carry location data only, byte-parity with upstream (sibling snippets measured at 9.1% of SARIF bytes at `-t 1` and dropped by every go-finding consumer's import path — see `docs/benchmarks/sarif-snippet-share-2026-10-11.md`). Single-clone results emit no `relatedLocations` (`omitempty`). The T09 cross-check contract now also pins related-location parity between the CLI printer and `ToSARIF()`.
- **`daemon-gate` flake package** (2026-10-11): `nix build .#daemon-gate` produces the static pre-commit gate binary for the auto-commit daemon (see `docs/status/2026-10-11_12-07_daemon-gate-q1-decision.md`); deployment pending the Q1 owner answer.

### Changed

- **go-finding core bumped v1.15.0 → v1.16.0** (2026-11-23): resolves the mixed pin (toolsdk was already v1.16.0). The bump is adopted in three pieces: run-level SARIF propertyBag (`printer/finding` records `art-dupl/threshold` and the detection method once per run instead of copying metadata onto every result); `gofinding.Relativize` at the provider run core (finding IDs are checkout-independent — they no longer embed absolute host paths and agree with CLI-lane IDs for the same source fact); hand-rolled option readers replaced by the toolsdk typed accessors (`IntFromContext`/`BoolFromContext`, wrong-kind options now fail loudly instead of silently defaulting). Provider golden regenerated for the relativized `position.file` fields.

### Fixed

- **Windows: gitignored directories are pruned again** (2026-11-24, found while preparing this release; entry added 2026-12-18): the directory check probed the path with a NUL byte, which windows `filepath` rejects, so on windows the crawl descended into every gitignored directory from the day pruning shipped (2026-10-24) until this release. Crawls were slower there; which files were analyzed never changed. A windows-only diagnostic test pinned the intermediate values for one CI cycle and was removed with the fix.
- **SDK rejects directory inputs instead of reporting a clean repo** (2026-11-14): `FindClones`/`FindClonesStreamResult`
  accepted directory paths, parsed them to zero files, and returned `ErrNoDuplicatesFound` — a consumer passing `"."`
  believed the repo was clean. Existing-but-non-regular inputs (directories, fifos, sockets) are now rejected up front
  with `ErrNotARegularFile` naming the path; nonexistent paths keep skip-with-warning semantics.
- **`astro check` blocks the website deploy again** (2026-11-14): the deploy workflow carried `continue-on-error: true`
  on the check step since 2026-07-13, which silently absorbed a real failure — a 2026-09-11 dependency sweep installed
  TypeScript 7 while `astro check` requires TS 6. `website` typescript is pinned back to `^6.0.3` (check: 30 files,
  0 errors; build green) and the step now fails the workflow, so a broken site cannot deploy.
- **`--simple-json` emits the documented lightweight format** (2026-11-06): the flag produced byte-identical FULL
  JSON because `OutputSimpleJSON` had no caller — the "lightweight JSON with impact scores" shape (`[{hash, score,
  instances}]`) never reached the CLI. The output layer now branches on the format and the simple document sorts
  like every other output. Pin: `TestSimpleJSONFormatEmitsImpactArray`.
- **`check` exits 1 when new clones are found, as documented** (2026-11-06): the gate verdict was returned as a
  validation error, so CI saw exit 2 — the code reserved for "your invocation was wrong". It is now a typed
  `ClonesFoundError` that exits 1 (matching `check --help` and the README), while a missing baseline or a bad flag
  still exits 2. Pin: `TestCheckNewClonesExitCodeIsOne`.
- **`check --json` emits a JSON document again** (2026-11-06): the document is produced by `JSONPrinter.OutputJSON`,
  which only the main analysis path called, so `check --json` wrote nothing at all — a CI job parsing it saw an
  empty stream rather than an empty result set. The document now includes `files_analyzed`, the new clone groups,
  and a `baseline` block (`in_baseline`, `new`, `suppressed`, `total`) so machine consumers get the same accounting
  the text footer prints.
- **Baseline mismatches are announced by default** (2026-11-06): `check` without `--baseline-version-must-match`
  (and every text `--diff-report` run) prints a stderr warning naming both analyzer identities and the remedy when
  the baseline came from a different hashing policy, or predates identity tracking. Exit codes are unchanged, and
  `--json` runs stay quiet.
- **templ constant CSS property values participate in fingerprints** (2026-11-06): `color: red` and `color: blue`
  in otherwise identical `css` blocks produced identical tokens, so unrelated rules grouped as clones. Values now
  fold into the property hash (markup identity, same class as attributes and text): semantic mode collapses
  whitespace runs but never token-sorts (CSS shorthand order is semantic), exact mode hashes verbatim, structural
  mode ignores the value. CacheVersion 8 → 9; corpora at `-t 1/2/5` unchanged, minimal reproduction 2 groups → 1
  (see [`docs/benchmarks/templ-css-value-2026-11-06.md`](docs/benchmarks/templ-css-value-2026-11-06.md)).
- **templ constant attribute values participate in fingerprints** (2026-10-16, #6): `<p class="mt-4 …">` and `<p class="mt-2 …">` previously produced identical tokens — constant attribute values were dropped from the hash, so unrelated elements grouped as `[type-1]` exact clones. Values now fold into the attribute hash (markup identity, mirroring the Go KeyValueExpr field-name policy): differing `class`/`id`/`href` values no longer match; semantic mode sorts `class`-list tokens first, so `class="a b"` still matches `class="b a"` (CSS class order carries no meaning); exact mode hashes values verbatim; structural mode ignores them as before. CacheVersion 6 → 7 (v6 entries would replay value-blind hashes).
- **`--disable-pattern` now disables the pattern everywhere** (2026-10-11): the flag previously only stopped group suppression; the recorded `non_actionable_pattern` label still named the pattern and generics candidacy stayed vetoed, so disabling `append-collector-tail` did not restore the suppressed TRUE-family hints. `printer.WithDisabledPatterns` threads the disabled set into `ProcessClones`'s label evaluation (run + diff-report paths), so a disabled pattern neither labels the group nor disqualifies candidacy. Pinned by `TestProcessClones_DisabledPatternRestoresCandidacy` and verified end-to-end (`--disable-pattern append-collector-tail` restores art-dupl's `17b5f676` family).
- **`append-collector-tail` was production-inert until 2026-10-11** (plan T12, session 3): the original matcher read `Children[0]` of `AssignStmt` as the assignment target, but serialization emits `[rhs..., lhs...]` — the pattern never fired on real clones, and hand-built test fixtures used target-first order so they passed. Session 2's measured "surgical −7" was `option-apply-loop` alone (cqrs 54→46); the fixed matcher reaches 33. The rewritten tests parse real source via `golang.ParseSnippet` (unit), exercise the CLI end-to-end with `--show-suppressed --explain` label attribution (BDD), and the corpus sweep re-validated all 6 repos.
- **SARIF `category` property emitted only when non-empty** (2026-10-11): defensive; no empty categories observed on real corpora (0 of 37,779 results).
- **`--files` warns when stdin provides no paths** (2026-10-11): `-f` is the shorthand for `--files` (read the file list from stdin), so `art-dupl -f sarif <dir>` silently set the stdin flag, read zero files, and reported "Found total 0 clone groups" with exit 0 — the earlier "SARIF sees 0 groups" observation was this flag misuse, not a printer bug. Stdin mode with zero content lines now prints a stderr warning naming both remedies (pipe a file list or pass paths as arguments); positional paths alongside `--files` stay valid because they serve as the `.gitignore` discovery root. Unknown flags already failed correctly; only the empty-stdin case was silent.
- **SARIF golden fixture is now time-independent** (2026-10-11): the golden test pins the printer clock (`startTimeUtc`/`endTimeUtc` frozen at a fixed instant) and asserts a non-empty results set before writing, so `-update` can neither produce a run-to-run diff nor silently freeze an empty wire. Regenerated once for the two new actionability patterns (`append-collector-tail`, `option-apply-loop`).
- **2026-11-14 docs-health pass cleared all five red docs-gates (annotate, audit-all, cadence, freshness, routing)**: every open report item annotated with inline evidence, stale reports archived to docs/status/archived/ (regime A), the solo HTML reports archived with a manifest, and the docs stamps refreshed.
- **Fixed every ruff finding in scripts/ (2026-11-14)**: PLW1510 explicit check=False on both subprocess.run calls, F841 unused variables removed, SIM102 nested-if flattened, EXE001 shebang executable bit — `ruff check scripts/` is clean.
- **Fixed shellcheck SC2207 in scripts/bench-realworld.sh (2026-11-14)**: the unquoted command-substitution split became a mapfile read.
- **dist/ added to the go.mod ignore directive (2026-11-14)**: closes the recurring gomod-check info finding.

## [0.9.0] - 2026-10-06

> Note: the documented 0.8.0 era (2026-09-29) was never tagged; v0.9.0
> subsumes it. Everything since v0.7.2 ships in this tag.

### Added

- **Expression-aware templ detection** (2026-10-04): embedded Go fragments in `.templ` files (conditions, string/attribute expressions, `{{ goCode }}` statements, component-call arguments, conditional attributes, top-level Go declarations) are parsed through `golang.ParseSnippet` and emitted as child tokens, so they participate in matching; renamed locals still match Type-2 via snippet-scoped alpha-normalization while called functions, selector fields, and literal keys stay verbatim (kills the `if user.IsAdmin` vs `if user.IsGuest` false-positive class). Else branches, switch defaults, fallthrough, CSS declarations, and declaration/component-callee tokens got structural fixes riding the same change. CacheVersion bumped 4 -> 5 (v4 entries would reproduce expression-blind results).
- **Combined type-aware + suggest-generics two-pass mode** (ADR-0026, 2026-10-03): `--type-aware --suggest-generics` runs ONE shared `go/packages` type-check feeding both hash dispositions; the type-erased pass contributes only families with >=2 divergent type positions. SDK mirrors the semantics; presentation gates apply identically to both passes.
- **Provider threshold knob** (2026-10-05, D1 art-dupl side): the toolsdk `Spec` declares a `threshold` option (default `artdupl.DefaultThreshold`, range 1-1000) consumed via `toolsdk.WithOptions`/`OptionsFromContext`; unknown option names and out-of-range values fail validation. Lands with the upstream go-finding `toolsdk/v1.14.0` options channel (LarsArtmann/go-finding#41).
- **`--lsp` output format** (2026-10-05, plan T05): publishDiagnostics-style JSON — one `{uri, diagnostics}` document per file, one diagnostic per clone occurrence with the severity ladder, sibling related information, and the clone-group hash in `data.group_id` (the same id as JSON `clone_groups[].hash` and SARIF `go-finding/groupId`); each diagnostic round-trips through go-finding `FromLSP`. Empty runs emit `[]`. Machine-format gates (diagnostics-free stderr) apply.
- **`emit-suppressed-accepted` provider option + suppression surfacing** (2026-10-05, plan T06): accept-directive groups can be emitted with go-finding in-source `Suppression` annotations instead of plain findings; `internal/accept` extracts the AcceptedSet from `cmd` (cmd keeps aliases; arch-lint `accept` component). Default false is byte-identical to the old output. SARIF round-trip via `ToSARIFWithOpts(WithIncludeSuppressed())` pinned.
- **Semantic tags on findings** (2026-10-05, plan T08): every classified finding carries `duplication` (the go-finding category, keeping category-in-tags validation trivially green) plus its Bellon taxonomy `type-1`/`type-2`/`type-3`.
- **Start/end columns on clone positions** (2026-10-06, plan T13): byte-derived 1-based columns flow extraction → `domain.ProcessedClone` → SDK `Clone` → go-finding `Position.Column`, and SARIF regions gain `startColumn`/`endColumn` (identical regions across both SARIF producers). Unknown columns stay 0 and drop from the wire; finding IDs gain column precision.
- **SARIF cross-check contract** (2026-10-05, plan T09): the same groups rendered through the CLI's hand-rolled printer and go-finding `Report.ToSARIF()` must agree on ruleId/level/groupId per location across the severity ladder.

### Changed

- **Findings construct via the validated `Builder` + `Template`** (2026-10-05, plan T04): `toFinding` uses go-finding's recommended construction path, so malformed findings fail loudly at build time instead of reaching the wire.
- **go-finding core bumped v1.13.0 → v1.14.0** (2026-10-05, plan T07a): additive upstream (TextEdit/Edits, always-serialized `Summary.FilesScanned`); no art-dupl call sites changed. Nix vendorHash refreshed.

### Fixed

- **jsonv2 recurrence #5** (2026-10-05): daemon auto-commits had again re-migrated `internal/jsonutil` + `config/config_migrate.go` to direct `encoding/json/v2` imports (Duration refusal + non-deterministic map-key ordering in the findings golden); restored to the v1-only implementations. Caught by `internal/jsonv2gate` + `TestProviderFindingsGolden`; recorded in AGENTS.md.

## [0.8.0] - 2026-09-29

### Added

- **BuildFlow provider honors `.gitignore`** (post-v0.7.2 hardening): the toolsdk crawl now excludes gitignored files via a shared `internal/gitignore` matcher (extracted from `cmd/`; nested `.gitignore` files honored git-style with directory-level pruning; CLI `--include-ignored` unchanged). Provider Spec hardened with an explicit no-op `HealthCheck`, a stated fixed contract (semantic mode, threshold 5), an 8-goroutine `-race` concurrency/determinism suite, and a multi-module workspace fixture. Source: `docs/status/2026-09-25_09-43_core-lane-live-phase2-hardening-full-arc.md` (B1/B2/B4/B6).
- **ADR-0025 — SDK findings stay classification-free**: actionability/clone-type metadata remains CLI-only by design; the SDK pipeline never computes it (`docs/adr/0025-sdk-findings-classification-free.md`).
- **`internal/jsonv2gate` AST gate**: a scanner test in the default suite fails on any production file importing `encoding/json/v2`/`jsontext` while declaring a wire-facing (`json:` tag ≠ `-`) `time.Duration` field; other production v2 importers require a reviewed allowlist rationale. Wired via the default suite so CI and `nix flake check` get it with zero plumbing.
- **Monthly self-scan refactor**: duplicated `len(rules)==0` tail in the gitignore matcher extracted to `matcherFromRules` (2026-09-25 self-scan finding; ledger updated in `docs/SELF_CLEAN_LEDGER.md`).
- **Dead-directive detector**: after a text/HTML run, one stderr warning per `//art-dupl:accept <hash>` directive that matched zero clone groups (stale hash after refactors — the directive has been silently dead since the accepted code changed). Machine formats (JSON/SARIF/plumbing/CSV) keep a diagnostics-free stderr. Covered by unit + end-to-end CLI tests (`cmd/accept_directive_test.go`, `cmd/accept_directive_integration_test.go`).
- **Accept-directive grammar hardened**: the precision-hash token must be hex (group hashes are XXH3 16-char hex); a single non-hex token after the prefix means the line is NOT a directive — prose merely mentioning the syntax (the DiscordSync corpus regression) is ignored instead of becoming a never-firing precision directive. Suppression behavior is unchanged for every previously-working directive.
- **Go-line pin gate** (`cmd/go_line_pin_test.go`): mechanical test asserting `go.mod` pins `go 1.27.1` and `.golangci.yml` `run.go` matches, with a failure message naming the flip-flop class and the fix. The pin had already flipped to `go 1.27` again via an auto-commit on 2026-09-28 — restored.
- **SARIF→go-finding integration test** (issue #2): a committed BDD spec feeds real CLI `--sarif` bytes through go-finding's `FindingsFromSARIF` and asserts the exact clone groups come back, cross-checked against the JSON channel's `clone_groups[].hash` for the same tree.
- **Provider test-gap bundle closed**: context-cancellation, vanished-file skip (`nilerr` path), nonexistent-root and walk-error strictness policy tests, a Detect↔shared-adapter equivalence pin, a machine-independent findings golden (temp paths sanitized), a crawl-overhead benchmark (`docs/benchmarks/crawl-overhead-2026-09-29.txt`, ~2.2 ms per 200 files — no caching needed), and a build-info seam with table tests for version resolution. GOOS=windows/darwin and both GOEXPERIMENT settings compile-verified.
- **GOROOT dogfood script** (`scripts/dogfood-goroot.sh`): runs the CLI over `src/math/rand/v2` (generic methods) and `src/go/types` (alias-heavy, gotypesalias permanently on) in all three type modes; gates on clean type loading.
- **Docs**: integration-evaluation summary with a live in-repo path (`docs/research/2026-06-05_go-finding-integration-evaluation-summary.md`); `SDK_DESIGN.md` architecture diagram now covers ADR-0025 and the BuildFlow provider; HOW_TO_USE gained a stdin section, an E2E-fixture recipe, and stale-directive documentation; TESTING.md gained the "fixture must fire in the core tool first" rule.

### Fixed

- **`pkg/artdupl/types.go` carried a wire-facing `time.Duration` next to a direct `encoding/json/v2` import** — the exact latent "no default representation" crash class from 2026-09-23/24. Caught by the new `internal/jsonv2gate` gate on its first run; migrated to the v1 API (identical aux-struct pattern).
- **Go 1.27 struct-literal selector keys collapsed** (real false-positive gap, status 2026-09-14 f9): `KeyValueExpr` encoded only `*ast.Ident` keys, so legal Go 1.27 selector keys (`T{A.B: 1}`) silently dropped out of the semantic encoding — `K{A.B: 1}` in `func f(A int)` became indistinguishable from `K{X.B: 1}` in `func g(X int)` once the root idents alpha-normalized. `structLiteralKeyName` now encodes the raw selector path at any depth (`TestKeyValueExpr_SelectorKeyRootNotNormalized` proves the fix load-bearing).
- **Remaining production `encoding/json/v2` importers migrated to the v1 API**: `baseline/baseline.go` and `config/config_migrate.go` (the last allowlisted production importers; both decode-only paths — v1 preserved case-insensitive matching, last-wins duplicates, and RawMessage scans, verified empirically under both GOEXPERIMENT settings against the Go 1.27 release notes). `internal/jsonv2gate` allowlist shrunk to enum helpers and test-support files.
- **`printer/html_golden_test.go` rendered header+footer only**: the clone-group golden (`TestHTMLOutputGoldenWithCloneGroup`) now exercises the templ clone-group/diff templates, so HTML changes there break goldens instead of shipping golden-blind (status 2026-08-16 f21).
- **KeyValueExpr token-comparison helper was blind to statement fingerprints**: `tokensEqualKV` compared `Node.Type` only, but composite statement tokens carry distinctions in `Fingerprint` — the strengthened helper compares what the suffix tree actually consumes.

## [0.7.2] - 2026-09-25

### Changed

- **Provider findings severity capped at warning**: the toolsdk interchange downgrades error-severity findings to warning (`maxAdvisorySeverity`), preserving the original severity in an `original-severity-` tag, so a detector-only tool can never fail pipeline gates keyed on error-or-above (BuildFlow's default findings gate). The CLI and SARIF output ladders are untouched.

## [0.7.1] - 2026-09-24

### Added

- **Pre-release gate script** (`scripts/pre-release-check.sh`): codifies the go-release Phase 0–4 checks — dirty-tree, toolchain pinning, replace-directive and pseudo-version scans, tidy idempotence, build/vet/test (opt-in `--race`/`--lint`), remote tag-collision check via `git ls-remote` (the v0.7.0 collision class), and a green-CI gate via `gh` with explicit `--skip-ci` override.
- **Stale-shell doctor** (`scripts/go-env-doctor.sh`): detects the `GOTOOLCHAIN=local` + older-go trap and prints the exact fix (`direnv reload` / `nix develop` / one-off toolchain override) instead of a bare version error.
- **Monthly self-scan routine**: `scripts/self-scan.sh` runs the documented `-t 1 --type-aware` self-scan; per-group decisions land in the new durable ledger `docs/SELF_CLEAN_LEDGER.md` (seeded with the 2026-09-19 and 2026-09-22 sweeps). Cadence documented in AGENTS.md.
- **arch-lint in `nix flake check`**: new `arch-lint` check runs `go-arch-lint check` inside the sandbox via buildGoModule's env (same pattern as the `lint` check), so package-boundary breaks surface locally and not only in CI. CI workflow kept.
- **Both-separator `shouldSkipPath` table cases**: native-separator variants via `filepath.FromSlash` pin the Windows slash-normalization invariant, plus a POSIX literal-backslash case documenting that backslashes are boundaries only on Windows.
- **Timing evidence for ADR-0022 (T2.2, T23, boundary)**: interleaved pinned/unpinned A/B (30 samples/arm) shows CCX pinning no longer speeds up the slice-layout search — full-machine par32 is 3.9% faster than pinned par16 (p=0.011), reversing the map-layout-era 25-30% claim; pinning remains the protocol for regression benchmarks (~5x tighter CIs). `perf stat` vs the last map-layout commit (`23fa1b4f`) confirms the layout's cache claim in hardware counters: cache-references −67.8%, cache-misses −59.2% (<3% round variance). `FindTranBoundary` 4/8/9/16 fixtures bracket the linear/binary lookup crossover (between 4 and 8) and justify `linearScanMax = 8` on the constant's doc comment. Evidence: `docs/benchmarks/pinned-unpinned-2026-09-22.txt`, `linear-scan-boundary-2026-09-22.txt`, updated `baseline-2026-08-16-v3_notes.md`, ADR-0022 addendum, CPU_TOPOLOGY.md supersession note.
- **go-finding output adapter (GAP-2)**: new `printer/finding` package converts clone groups into go-finding `Finding` values with a deterministic `GroupID` per group (the group's content hash), clone-specific data in `Finding.Metadata`, and `clone-of` links between sibling occurrences. SARIF results now carry the group id as the `go-finding/groupId` property, so go-finding consumers (SARIF import, LSP) reconstruct exactly the groups art-dupl found. Dependency: `github.com/larsartmann/go-finding v1.12.0` ([#1](https://github.com/LarsArtmann/art-dupl/issues/1)).
- **gogenfilter v3.6.1**: `MatchPattern` now treats Windows drive paths (`C:/...`) as absolute, so `--exclude-pattern`/`--include-pattern` work on Windows. Root cause of the Windows BDD failures in release CI.

### Fixed

- **`internal/jsonutil` refused `time.Duration` (config save/load crash)**: the package still imported `encoding/json/v2`/`jsontext` directly after ADR-0024, and the pure v2 API has no default representation for `time.Duration` — `config.SaveConfig` failed for any config carrying a timeout. `jsonutil` now marshals through the stable v1 API with explicit no-HTML-escape + no-trailing-newline neutralization (byte-identical wire format, durations as integer nanoseconds). The regression had been masked for days by stale `go test` caches; after toolchain/GOEXPERIMENT churn, verify with `go test -count=1 ./...`.
- **Banned-linter re-add loop closed**: BuildFlow's `golangci-lint-auto-configure` re-added `exhaustruct`/`tagliatelle` from fleet defaults on every pipeline run, fighting the repo guard and leaving the nix `disabled-linters` check chronically red (committed re-adds fail in the read-only sandbox). The auto-configurer is now skipped via `.buildflow.yml` `skip_steps`; the linter set is hand-curated.
- **go.mod go-line flip-flop ended**: `go get -u` (BuildFlow update) raised the directive to the toolchain version while `go-mod-normalize` rewrote it down to `go 1.27` — five flips across 2026-09-19/23. Resolution: the patch pin `go 1.27.1` is deliberate (aligns `.golangci.yml` `run.go`, flake `go_1_27`, CI; keeps the stale-shell guard hard-failing below 1.27.1) and `go-mod-normalize` is skipped for this repo.
- **Corpus re-baseline post-v0.7.0** (2026-09-23): go-sse 16 shown at `-t 1` / 0 at default (unchanged); go-cqrs-lite 411 shown at `-t 2` at corpus HEAD `873eb8ed7` (repo actively edited, +31 since 09-14 is corpus-side drift); go-paperless 0 shown at default (dropped from 1 after its findByName consolidation); DiscordSync 5 at default. Determinism re-verified: sorted group sets byte-identical across parallel and sequential (`--search-workers 1`) runs.
- **`--dump-tokens` positions verified on a templ file** (2026-09-23): 127 tokens on `printer/report.templ` — root/component/element spans and inline positions all match the source; zero degenerate (`?`/0:0) positions.
- **`t.Chdir` sweep**: the single working-directory-mutating test (Ginkgo spec) now uses `DeferCleanup(os.Chdir, ...)` with strict error checks instead of ignored-error manual chdir/defer (`t.Chdir` itself is unavailable in Ginkgo specs).
- **`errors.AsType[E]` migration**: `errors.HandleMarshalingError` classifies the three json error types via the Go 1.26+ generic instead of pointer `errors.As` (sentinel `errors.Is` matching elsewhere is untouched by design).
- **Release CI hardening**: register `internal/jsonutil` in the architecture config; pin the arch-lint toolchain and upgrade go-arch-lint to v1.19.0 (old go/packages cannot read Go 1.27 export data); skip the stdin-cancel stderr test and the exit-code process test on Windows (os.Pipe/AV runner limitations; logic covered on unix and in-process respectively); normalize the crawl paths to forward slashes so vendor/`.git`/examples skipping and pattern filtering work on Windows; portable sed in the linter auto-fixer; +2 alloc budget for cross-machine variance under Go 1.27.1.

## [0.7.0] - 2026-09-18

### Changed

- **Go toolchain aligned on 1.27.1**: go.mod (already 1.27.1), `flake.nix` (`pkgs.go_1_27`), and `.golangci.yml` (`run.go`) now agree; the previous mixed state failed every local build under `GOTOOLCHAIN=local`.
- **JSON I/O moved to the stable v1 API (`encoding/json`) with v2-engine output semantics**: Go 1.27 removed the v2 struct-tag grammar (`format:` tags, go.dev/issue/71631), breaking `format:nano`. All `encoding/json/v2`/`jsontext` imports were migrated to the v1 API behind `internal/jsonutil` (no HTML escaping, no trailing newline) so every wire format — config files, baselines, JSON/SARIF/diff reports, stats — stays byte-compatible with v2-era output. Durations marshal as integer nanoseconds via v1 defaults; scalar output fields dropped `omitempty` (v1 would otherwise omit the zeros v2 always emitted); v2 error classification in `errors.HandleMarshalingError` now maps the v1 error types.
- **`--suggest-generics` with `--exact`/`--structural` is now a validation error**: the enhancer's `VarType` population is unreachable outside semantic mode, so those combinations silently paid the 10-100x type-aware load while never finding candidates. Wording mirrors the `--type-aware` rejections.
- **`--html-out` creates missing parent directories** on demand; failures require an unwritable path (e.g. beneath a regular file), covered by an updated test.
- **Coverage baseline noise filtered**: `scripts/check-coverage.sh` excludes `cmd/art-dupl`, `examples`, `internal/testhelpers`, and `internal/testutil` from the run and the baseline file.
- **Self-clean at `-t 1` (ADR-0023 follow-up)**: extracted three genuine duplication clusters (`syntax/templ/transform_node.go` attribute-case skeleton, `printer/text.go` classification-suffix logic, `cmd/type_aware.go` file-replay loop) and marked the deliberate mirrors (`FilterStats` exclude/include API, LCS removed/added branches, flatten twins) with `//art-dupl:accept`; remaining `-t 1` groups are idiomatic guard clauses and pattern-fixture pairs, deliberately left.
- **templ `-t 1` sibling groups: no actionability pattern (NO-GO)**: reviewed on go-sse (29 templ occurrences at `-t 1`, all meta/anchor/script sibling idioms, collapsing to 4 by `-t 2`) and templ-components (same-shape cross-file templ clones that ARE genuine). An html-sibling-boilerplate pattern would add over-suppression risk for zero measured benefit — same verdict as the 2026-09-14 defer-pattern review.
- **Nested-statement token emission (ADR-0023)**: Clones that share statements inside loop/if/switch/select bodies or `else if` chains — previously invisible at EVERY threshold, mode, and filter combination — are now detected. Fully-identical composite matches keep their previous group shapes, sizes, and hashes via subsumed-unit trimming. Corpus results: go-cqrs-lite `-t 2` 206→380 shown groups (genuine cross-engine clones); default `-t 5` counts unchanged on go-sse, go-paperless, and art-dupl itself. **Migration note:** reported clone counts may increase at low thresholds; baseline files record group hashes, which are unchanged for previously-detected clones — no baseline migration needed.
- **`CacheVersion` bumped to 4**: Nested emission changed the serialized token stream; v3 cache entries would reproduce stale detection results and are rejected by the version check.
- **`--timing` sub-millisecond stages render as `<1ms`** instead of the misleading `0s`.

### Added

- **Source positions in `--dump-tokens`**: token rows now carry `line:col` (byte columns, go/token semantics) plus an `-endline:endcol` span for multi-line statement tokens, so stream offsets map directly back to source lines when debugging false negatives/positives. Files that vanish mid-run degrade to `?` instead of failing the dump.
- **Zero-match warning for `--include-pattern`**: an include glob that matches no candidate file prints the same class of misconfiguration warning `--exclude-pattern` already had (patterns are globs, not regexes). Both warnings stay unconditional under `--quiet` — they are diagnostics, not progress output (`HOW_TO_USE.md` documents the split).
- **`anchor_id` in JSON output**: each `clone_groups` entry carries the stable HTML deep-link anchor (`groupAnchorID(hash, display-position)`), enabling HTML ↔ JSON cross-format linking. Anchors are derived after the final sort so the positional fallback matches the HTML report exactly. The minimal/plumbing JSON format stays unchanged.
- **Real-PTY end-to-end test for HTML auto-write** (`cmd/html_pty_test.go`): runs the compiled binary under `script(1)` so a genuine terminal exercises TTY-probe → auto-write → notice; skips when `script(1)` is unavailable.
- **Testing conventions documented** (`TESTING.md`): reference-implementation parity pattern (naive reference + full-state enumeration + invariant assertions, per `suffixtree/tran_parity_test.go`) and coverage-guard-in-test pattern (assert the interesting branch actually ran, per `TestBoundaryStatesUseExpectedBranch`).
- **Keyboard focus ring for `.anchor-link`** (HTML report): `:focus-visible` outline matching the hover accent, so perm links are reachable by keyboard.

- **Deterministic benchmark input** (`suffixtree`): `generateRandomTokens` uses a fixed RNG seed; the time-seeded input made allocs/op vary ±25 and could fail the ±1 alloc gate spuriously. `BenchmarkMemoryUsage` budget re-captured at the deterministic value.
- **Regression guards for detection granularity**: `syntax/nested_statement_serial_test.go` (emission structure, arena-count mirror, divergent-tail detection, guard-clone trimming), `bdd/nested_block_clone_test.go` (end-to-end DescribeTable over the five masking classes), `syntax/golang/nodetypes_pin_test.go` (pins node-type literals the syntax package relies on).
- **Pinned node-type constants** (`syntax`): `IsStatementContainer`, `genDeclNodeType`, `blockStmtNodeType` with a cross-package consistency test.

- **In-memory LRU cache layer** (`cache/lru.go`): 512-entry `container/list`-based LRU on top of `FileCache`. `Get` checks LRU first (O(1), no gob deserialization), falls back to disk, promotes disk hits into LRU. All `Get` returns are deep clones so callers can't corrupt the canonical copy. `Set`/`Remove`/`Clear`/`Prune` keep both layers in sync.
- **Hysteresis pruning** (`cache/file_cache.go::Prune`): Pruning triggers at 110% of `maxEntries` (high water) and evicts to 90% (low water), evicting from both disk and LRU. Eliminates the O(n log n) sort on every cache miss.
- **`CacheVersion` bumped to 3**: The `KeyWithParams` format change (`"mode:maxChildren:typeAwareTag"`) orphaned all v2 on-disk entries. Bumping the version makes rejection explicit — old entries are auto-removed by the version-mismatch check.
- **`cacheKey()` unit test** (`job/incremental_test.go`): 5 subtests verifying the params format and isolation across detection mode, maxChildren, and typeAwareTag axes.
- **`stampFilename` refactoring** (`job/incremental.go`): Replaced `cloneWithFilename` (deep-clone + stamp) with `stampFilename` (in-place stamp) on the cache-hit fast path, since `Get` now returns deep clones. The singleflight slow path still uses `deepCloneNodes` because the result is shared across concurrent callers.
- **`interface-assertion` actionability pattern**: Suppresses compile-time interface checks (`var _ I = (*T)(nil)`) as non-actionable boilerplate. These declarations are duplicated across types by design. Total actionability patterns: 23 to 25.
- **`type-alias-block` actionability pattern**: Suppresses multi-node `type(...)` blocks where all specs are package-type aliases (`type ( X = pkg.A; Y = pkg.B )`). Detects via SelectorExpr children (external package reference). Does NOT suppress blocks with non-alias named types (`type ( Severity string; Priority string )`) which carry divergence risk.
- **Example/demo directory exclusion** (`--include-examples`): Directories named `examples/`, `demo/`, `demos/` are excluded by default to reduce false positives from throwaway code. Override with `--include-examples`. Config field: `IncludeExamples`.
- **`--show-suppressed` flag**: Surfaces clone groups that would normally be filtered by actionability patterns, min-lines, test-threshold, or accept directives. Used for calibration to measure recall (false negatives). Suppressed groups show with their `[non-actionable]` badge and pattern label. Config field: `ShowSuppressed`.
- **Channel-receive terminal statement**: `single-simple-statement` pattern now catches `ExprStmt(UnaryExpr)` (e.g., `<-statsChan` standalone channel receive). Prevents trivial synchronization boilerplate from appearing at threshold 1.
- **`subtreeHasType` helper** (`printer/actionability/`): Generic recursive check for any base type in a CloneNode subtree. Used by `isPackageTypeAlias` to detect SelectorExpr references.
- **Test coverage for new patterns**: `TestIsInterfaceAssertion` (5 cases), `TestIsTypeAliasBlock` (6 cases), `TestIsTestHelperDelegate` (5 cases including b.Helper() for testing.B). Example-dir exclusion cases added to `TestShouldSkipPath`.
- **`bool-accumulator-initializer` actionability pattern**: Suppresses consecutive boolean flag initializers (`hasX := false`, `hasY := false`) as non-actionable boilerplate. Handles `:=`, `var x bool = false`, and package-level `var x = false` forms. Triggered by go-humanize-linter `-t 1` false-positive feedback. Total actionability patterns: 22 to 23.
- **Type-aware interface-method detection**: `--type-aware` now uses `go/types` to verify whether a FuncDecl satisfies a same-package interface, suppressing custom interface method boilerplate beyond the static stdlib name list (`commonInterfaceMethodNames`). The `golang.IsInterfaceMethod()` function scans the package scope for interfaces with a matching method name and checks `types.Implements` for both value and pointer receivers. The `InterfaceMethod` flag is propagated from FuncDecl to body statement nodes via the transformer (same save/restore pattern as `EnclosingReturnArity`). See ADR-0018.
- **Parallel suffix tree search** (`--search-workers`): `FindDuplOverParallel` dispatches root-level subtrees to concurrent goroutines via a semaphore-limited worker pool. Root subtrees are disjoint, so results are identical to sequential (only output order differs). Benchmarks: 1.5-3.4x speedup (1K-10K tokens). CLI: `--search-workers N` (0 or 1 = sequential, >1 = N workers). SDK: `Options.SearchWorkers`. See ADR-0019.
- **Memory-compact suffix tree storage**: `STree.data` changed from `[]Token` (interface, 16 bytes/elem) to `[]TokenValue` (int32, 4 bytes/elem), reducing pointer-array memory by 75%. The tree no longer retains references to original `Token` objects. See ADR-0019.
- **gogenfilter v3.4.0 content-only detection**: gogenfilter's detector `checkContent` field is now content-only (no filename gate) for SQLC/templ/protobuf/go-enum. Phase-2 detection catches generated files by content even without the expected filename suffix. This eliminates the need for art-dupl's former `filterExcludedGenerated` defense-in-depth workaround.
- **`humanize.IBytes` for byte formatting**: Text printer byte sizes now use `github.com/dustin/go-humanize` for correct IEC unit labels (KiB/MiB/GiB) instead of hand-rolled SI labels with binary divisors (KB/MB/GB).
- **BDD tests for interface-method suppression** (`bdd/type_aware_test.go`): 3 Ginkgo specs verifying suppression with `--type-aware`, classification with `--explain`, and non-suppression without `--type-aware`.
- **BDD test for bool-accumulator-initializer** (`bdd/actionability_test.go`): Verifies suppression at threshold 1 and revelation with `--no-actionability`.
- **Output writer injection (100%)**: All `os.Stderr` writes in production `cmd/` code now accept injectable `io.Writer` parameters threaded from cobra's `cmd.ErrOrStderr()`. Eliminates the `CaptureStdoutStderr` global-state race surface entirely, making all cmd tests safely parallelizable. `CrawlOptions` struct gained a `Stderr io.Writer` field for crawl-path error reporting.
- **Parallel search fuzz tests** (`suffixtree/fuzz_test.go`): `FuzzFindDuplOverParallel` and `FuzzCtxCancelFindDuplOverParallel` verify no panic and channel-always-closes on arbitrary input.
- **Property tests parameterized for parallel search**: All 6 `TestProperty_*` tests now run against both sequential and parallel `FindDuplOver` paths via a `searchMode` parameter.
- **BDD tests for `--search-workers`** (`bdd/search_workers_test.go`): 3 Ginkgo specs verifying identical results to sequential, workers=1 fallback, and graceful cancellation.
- **FuncLit flag-reset test**: Verifies closures inside interface method bodies don't inherit the `InterfaceMethod` flag (FuncLit resets it).
- **SDK InterfaceMethod pipeline test**: Verifies `InterfaceMethod` flows through the SDK boundary to `pkg/artdupl.Clone`.
- **Extractability engine integration test**: End-to-end `EvaluateExtractability` test with format-specifier-differing `CloneNode` trees (4 subtests).
- **Property engine labels in `--list-patterns`**: The 4 property labels are now included in `AllActionabilityPatterns()` and listed flat by `--list-patterns` (no comment separator).
- **Lazy-read nil-content regression test**: Directly asserts phase-1 filename detection returns nil content (the core performance guarantee of the v3.4.0 migration).
- **Calibration harness** (`scripts/calibrate-confidence.sh`): Reusable script for running art-dupl on Go projects to measure false-positive rates. Initial calibration on 8 projects: 24 clones, 0 false positives.
- **Large-scale calibration report** (`docs/calibration/confidence-calibration-large-2026-08-05.md`): Manually labeled 87 clone groups across 6 projects (4,764 Go files). Measured **86.2% precision** (75 TP / 12 FP). The initial "0% false positives" claim was incorrect — it lacked manual verification. Findings: confidence values are well-calibrated (no threshold tuning needed); the 12 FPs fall into 4 addressable categories (demo dirs, type-alias re-exports, report WriteString coincidences, test boilerplate). Documented 6 specific suppression-pattern recommendations.
- **go-arch-lint GitHub Actions workflow** (`.github/workflows/arch-lint.yml`): Runs `go-arch-lint check` as a CI step. go-arch-lint cannot run in the pure Nix sandbox (it uses `go/packages`), so the workflow provides the Go toolchain + module cache it needs. Enforces `.go-arch-lint.yml` component boundaries with 0 violations.
- **Auto-fix guard test** (`scripts/check_disabled_linters_test.go`): Go test verifying `check-disabled-linters.sh` removes banned linters via `sed -i` when writable, fails on read-only files, preserves comments mentioning linter names, and handles missing config. Exercises the writable auto-fix path that the Nix sandbox never reaches.
- **`--search-workers` documented in HOW_TO_USE.md**: Parallel search section added to the user guide.
- **`--suggest-generics` flag**: Finds clones where the algorithm is identical but local variable types differ across instances — the class of duplication that `--type-aware` suppresses and Go generics can eliminate. Uses type-erased hashing (`EraseHash` mode) so structurally-identical functions on different types still match, then `ClassifyGenericsCandidate()` compares `VarType` at corresponding positions to flag real candidates. Outputs `generics:` hint line (text) and `generics_candidate`/`generics_hint` fields (JSON). CLI: `--suggest-generics`. SDK: `Options.SuggestGenerics`. Takes precedence over `--type-aware` when both are set. Same ~100x type-checking cost as `--type-aware`.
- **`--min-tokens` flag**: Suppresses clone groups where ANY clone has fewer than N tokens. Complements `--threshold` (statement-based) and `--min-lines` (line-based) for token-granularity noise filtering. Config field: `MinTokens`. Validated as non-negative.
- **Four new actionability patterns** (`printer/actionability/actionability_idioms.go`): `defer-call` (bare `defer cleanupFunc()`), `test-framework-call` (`t.Parallel()`, `b.Helper()`, `t.Cleanup()`), `state-flag-mutation` (`w.flushed = true` single field assignment), `empty-default` (`if x == "" { x = default }` idiom). Total actionability patterns: 25 to 29.
- **"Detected vs Actionable" summary output**: Text footer now separates detected from shown clone groups: `Detected 56 clone groups, 0 shown (16 non-actionable, 40 filtered suppressed).` New `SuppressionStats` struct + `SuppressionStatsSetter` interface in `printer/printer.go`. Falls back to old format when no suppression occurs.
- **Category-specific refactoring suggestions**: `getSuggestion` now returns category-specific guidance for Assignment, Expression, Block, Call, Return, and Defer categories (was generic "Review and extract common logic" for all).
- **Category fallback expansion**: 14 more AST node types mapped to categories (`IncDecStmt`, `LabeledStmt`, `ExprStmt`, `BranchStmt`, `UnaryExpr`, `CompositeLit`, `KeyValueExpr`, `IndexExpr`, `SliceExpr`, `TypeAssertExpr`, `StarExpr`, `ParenExpr`, `SendStmt`, `Ident`, `BasicLit`, `MapType`, `ChanType`, `ArrayType`). Vastly reduces `unknown` categorization.
- **Node serialization regression guard** (`TestSerializePreservesAllFields`): Comprehensive test verifying every `Node` field survives `serial()` on both non-statement and statement paths. Prevents silent field-omission bugs like the `IsAlias` incident.
- **Full-pipeline integration tests** (`printer/actionability/pipeline_integration_test.go`): End-to-end tests that write Go source → parse → serialize → suffix tree → `FindSyntaxUnits` → actionability evaluation. Catches cross-layer bugs that unit tests with hand-constructed data miss.
- **`--timing` stage report** (plan T1): Opt-in root flag printing a per-stage wall-clock and allocation report to stderr after the run. Records active-time stages (parse, serialize, tree-build) per goroutine so the report survives parallel workers, plus wall-clock phases (ingest, search, print, total). A nil `StageTiming` collector is a zero-cost no-op. Ships with `scripts/bench-realworld.sh` and a first end-to-end measurement against cli/cli (916 files, 3 runs per mode).
- **Three actionability patterns** (plan T7–T9, `printer/actionability/actionability_preamble.go`): `test-preamble` (t.TempDir/t.Setenv/env-var test file preambles), `testmain-boilerplate` (the one-per-package `TestMain` including `m.Run()`/`os.Exit` scaffolding), and `embed-directive` (`//go:embed` + `embed.FS` + `fs.Sub` compiler-bound declarations). 7 pipeline-level tests including over-suppression guards. Deliberately NO `defer-cleanup-of-arbitrary-resource` matcher: corpus evidence showed those DiscordSync groups are already covered by the existing `raii-defer`/`defer-call` patterns (evidence over assumption). Corpus delta (plan T10): go-sse 1→0 shown groups (`-t 1`), go-cqrs-lite 221→207 (`-t 2`), DiscordSync unchanged at 4 genuine survivors (`-t 3`).
- **Run-scoped cache stats in `stats` subcommand** (plan T11): new `Cache:` section (text), `cache` object (JSON), and CSV rows reporting per-run incremental-cache effectiveness: hits/misses are run-scoped per-file counts (NOT the cache's persisted lifetime counters), plus LRU `memory_hits` and post-run `entries`. Section omitted entirely without `--incremental`; the stats subcommand gained the shared `addIncrementalFlags()` group. E2E-verified: cold run 0%, warm run 100%.
- **`--exclude-pattern` zero-match warning** (plan T12, `cmd/filter_stats.go`): after the crawl, warns once per user-supplied pattern that matched zero files (matching semantics identical to the real filter via `gogenfilter.MatchPattern`). Merged-in defaults (`IgnoreFiles`, `*_test.go`) are not tracked. Glob semantics and the warning are documented in HOW_TO_USE.md.
- **Coverage baseline** (plan T16): `scripts/check-coverage.sh` (snapshot to `docs/benchmarks/coverage-baseline.txt`, or stdout with `--print`) and the committed baseline: 75.2% total, suffixtree 95.8%, syntax 80.7%, printer 76.9%, cmd 73.9%.
- **TTY-aware HTML auto-write** (plan T17, `cmd/run_flags.go::resolveHTMLOutput`): running with HTML output on a TTY and no `--html-out` now auto-writes `art-dupl-report.html` and prints a stderr notice naming the file. Explicit `--html-out` always wins (silently). Non-HTML formats ALWAYS write to stdout even when `--html-out` is set — previously this silently wrote an empty HTML file. Piped stdout emits HTML to stdout. The TTY probe is injected (`charmbracelet/x/term`) so the resolution is unit-testable without a PTY.
- **Stable clone-group anchors** (plan T18, `printer/html_views.go`): `CloneGroupView.AnchorID` derives from the group's content hash (`group-` + alphanumeric filter, positional fallback), so IDs are stable across sort-order changes — the same group deep-links identically wherever it renders. Permalinks (`#group-...`) on both full and diff views, hover-styled; the anchor click handler stops event propagation so the surrounding group header toggle is unaffected.
- **Transition-layout parity property tests** (plan T20, `suffixtree/tran_parity_test.go`): compares `findTran` against a naive reference full scan across every state and probe (present keys, ±1 near-misses, far probes) plus the strictly-ascending/unique transition invariant. 5 adversarial streams + 1000 seeded random streams (alphabets 2–41), with a guard asserting the binary-search branch (states with > `linearScanMax` transitions) actually executed.
- **High-fanout fuzz seeds + `FuzzTranLookupSemantics`** (plan T21, `suffixtree/fuzz_test.go`): `FuzzFindDuplOver` gained full-alphabet and interleave ramps (up to 200 distinct tokens). New `FuzzTranLookupSemantics` asserts lookup SEMANTICS (every state × every distinct probe must agree with the reference scan, not just no-panic). 74-input seed corpus committed to `suffixtree/testdata/fuzz/` so seeds run in every plain `go test`.
- **`linearScanMax` boundary micro-benchmarks** (plan T22, `suffixtree/linear_scan_boundary_test.go`): exact 8 vs 9 transitions per state, hit and just-above-miss probes. Unpinned: 8 → ~57–60ns/16 probes, 9 → ~69–75ns/18 probes — the linear-scan cutoff stays justified. Fixture guard asserts the states actually straddle the cutoff.
- **Cache `Clear()` concurrent-stats regression test** (plan T4): asserts hit/miss counters stay consistent while concurrent `Get` calls race a `Clear`, under `-race`. Locks in the cache metadata race fix.
- **CI allocation-regression gate proven** (plan T6): `scripts/check-alloc-regression.sh` wired into `nix flake check` with committed budgets (`scripts/alloc-budgets.txt`, 21 suffixtree + 8 syntax entries) and a fail-injection proof that the gate actually fires. Extended to `syntax/` serialization via `syntax/alloc_budget_test.go` (plan T15, budget = 2 allocs exact per serialize call, `//go:build !race`).

### Changed

- **Bool-guard name set broadened**: `findOkVarName` now accepts `ok`, `found`, `exists`, `success`, `present` (was `ok` only) via the new `isBoolGuardVarName` helper function.
- **Format specifier parser rewritten**: `isFormatSpecifierDifference` now properly handles `%%` (escaped percent), width specifiers (`%5d` vs `%3d`), precision (`%.2f`), flags, and argument indices (`%[1]d`). Was a naive char-after-`%` comparison.
- **Lazy content reading**: `shouldIncludeFile` now uses `FilterDetailedAndContent` (gogenfilter v3.4.0). Files caught by phase-1 filename/pattern detection are never opened; content is only read when phase-2 content detection runs, and the returned bytes are reused for the `ReasonGeneric` override classification. No double read.
- **Text printer byte labels**: `KB/MB/GB` changed to `KiB/MiB/GiB` (correct IEC labels for binary divisors — the old labels were technically wrong).
- **go.mod gogenfilter upgraded to v3.4.0**: No local replace directive needed. The dependency is now a real tagged version.
- **Auto-fix guard script**: `scripts/check-disabled-linters.sh` now auto-removes banned linters via `sed -i` when the file is writable, instead of just failing.
- **`--list-patterns` output format**: All patterns listed flat (denylist first, then property labels), no comment separator line. Non-breaking for existing consumers.
- **`--suggest-generics` help text**: Changed from "incompatible with --type-aware" to "takes precedence over --type-aware" since `--type-aware --suggest-generics` combined works correctly (type-aware loads type info, suggest-generics uses `eraseHash=true` which overrides type-aware hashing).
- **`getSuggestion` refactored**: 13-case switch replaced with `productionSuggestions` map lookup (gocyclo 16→3).
- **Suffix tree data layout overhaul** (see ADR-0022): state transitions are now a sorted `[]tran` of values (linear scan ≤ 8 entries, binary search above) instead of `map[TokenValue]*tran` — leaves (80–90% of states) never allocate, and search iterates slices instead of hashing maps. States are arena-allocated in 16 KB blocks; the `tree` back-pointer was removed in favor of `data []TokenValue` parameters; `ActEnd` unexported to `actEnd`; `addTran` is a method on `*STree` (consistent with `fork`). Construction: −67% allocs, −39% bytes (2k-token trees); search: map CPU overhead fell from ~32% to ~14%, par4/10k-tokens ~2.5× faster than two sessions ago. Allocation budgets are regression-tested via `testing.AllocsPerRun` (`alloc_budget_test.go`).
- **Arena node serialization** (plan T13, `syntax/syntax.go`): `SerializeWithMaxChildren` pre-counts emitted nodes (`countSerializedNodes`), allocates one `[]Node` arena, and `nodeSerializer` writes shallow copies by arena index instead of one `&Node{}` per token. `BenchmarkSerialize/Size10000`: 10015 → 2 allocs/op, bytes −24%; 100-node tree 105 → 2. Follow-up `sync.Pool` for the `[]*Node` stream was measured as NO-GO (~0.03% of run allocations after the arena) — documented in TODO_LIST parked tier.
- **Benchmarks modernized to `b.Loop()`** (plan T19.2): `parallel_bench_test.go` (3 sites) and `memory_bench_test.go`; `b.Loop()` prevents dead-code elimination of benchmark bodies and makes the now-redundant `b.ResetTimer()` calls unnecessary (removed).

### Fixed

- **htmlprinter mixed-access race**: `iota`, `dupls`, and `stats` were guarded by two different locks (only `dupls` by `dupMutex`), so concurrent `PrintClones` could observe inconsistent state. All three now share one mutex; `OutputHTML` resets `iota` under the same lock.
- **Self-test duplication at threshold 1**: the `var m runtime.MemStats; runtime.ReadMemStats(&m)` idiom was duplicated by the `--timing` feature in `cmd/timing.go` vs `job/profiler.go` — art-dupl's own canonical self-test caught it. Extracted `job.ReadMemStats()` as the single home, used at all three snapshot sites.
- **Alloc gate never fired**: `scripts/check-alloc-regression.sh` name-matching compared unstripped benchmark names (including the `-procs` suffix), so no budget ever matched. Caught via fail-injection while wiring the gate into the flake check (plan T6).
- **Race condition in `cmd` tests**: `TestStatsHonorsAcceptDirectives` and `TestBaselineRecordHonorsAcceptDirectives` had `t.Parallel()` while using `CaptureStdoutStderr` (which mutates process-global `os.Stdout`/`os.Stderr`). Two parallel sibling tests reading those globals directly caused a data race on the pointer. Removed `t.Parallel()` from the 2 racing tests; codified the serial-capture rule in `TESTING.md`.
- **FuncDecl `Name` not set by transformer**: The `syntax.Node` docstring claimed `Name` stores the function name for FuncDecl nodes, but the transformer never set it. This made the static interface-method name list silently non-functional. Fixed by adding `o.Name = funcName` in the transformer's `FuncDecl` case.
- **interface-method pattern was dead code for Go files**: The pattern exclusively checked FuncDecl-rooted clones, but FuncDecl is not a Statement node, and `FindSyntaxUnits` rejects non-Statement clone roots in `.go` files. The pattern could never fire on real Go code. Fixed by propagating the `InterfaceMethod` flag from FuncDecl to body statement nodes and rewriting the pattern matcher with two paths (FuncDecl root for edge cases, statement root for normal Go files).
- **`godox` lint trigger**: `cmd/suppression_config_test.go` contained the word "bug" in a doc comment, triggering the `godox` linter (which flags TODO/BUG/FIXME keywords). Changed to "issue".
- **run_hash.go stderr bypass**: `progressFilesChan` call used `os.Stderr` directly instead of the injected `stderr` parameter. Fixed.
- **`IsAlias` field dropped during serialization** (`syntax/syntax.go:serial()`): Shallow-copy of nodes for the token stream was missing the `IsAlias` field, so token stream nodes always had `IsAlias=false`. This made type-alias re-exports (`type X = pkg.Y`) appear as actionable clones instead of being suppressed by `single-declaration` and `type-alias-block` patterns. Fixed by adding `IsAlias` to the shallow copy.
- **`BasicLit.Name` never populated** (`syntax/golang/transform.go`): The literal value was encoded into `Type` but never set on `Name`. Since `collectStringLiterals()` checks `Name != ""`, the parameterizability engine was silently non-functional since inception — it never vetoed any clone. Fixed by adding `o.Name = n.Value`.
- **Parameterizability veto too aggressive**: The veto fired for ANY literal difference, including clones with control flow (if/for/switch) where the structural pattern is genuinely worth extracting. Added `anySeqHasControlFlow()` guard that skips the veto when any clone instance contains control-flow statements.
- **Cache key cross-mode contamination** (`cache/file_cache.go`): `cache.Key(content)` was SHA-256 of file content only. Switching detection modes (semantic/exact/structural), maxChildren, or type-aware modes incorrectly reused cached ASTs from a prior configuration — a silent correctness bug. Fixed by adding `KeyWithParams(content, params)` that composes `mode:maxChildren:typeAwareTag` into the key.
- **`KeyWithParams` hash collision** (`cache/file_cache.go`): Concatenated `content || params` without a length delimiter. `content="ab",params="cd"` hashed the same stream as `content="a",params="bcd"`. Fixed by adding `strconv.Itoa(len(content)) + ":"` length-prefix before content.
- **EraseHash invariant not enforced** (`job/incremental.go`): `SetTypeAwareData` read only the first map entry's `EraseHash` to derive the cache tag, trusting a global invariant. Now iterates ALL entries; mismatches log a warning.
- **Baseline captured directive-suppressed groups** (`cmd/baseline_cmd.go`): `runBaseline` honored `//art-dupl:accept` directives during recording, so directive-suppressed groups were absent from the baseline, then appeared as "new" clones when directives were removed — with no audit trail. Fixed by setting `AcceptDirectives = nil` before recording so the baseline captures ALL detected groups.
- **Crashing benchmarks** (`suffixtree/suffixtree_bench_test.go`): `BenchmarkFindTran` indexed a map as a slice (nil pointer dereference). `BenchmarkTestAndSplit` indexed out of range. Both fixed.
- **Data race in `cache` metadata counters** (`cache/file_cache.go`): `Metadata.HitCount`/`MissCount` are incremented atomically (without the mutex) by `Get`, but `saveMetadata` read them via plain struct copy during JSON marshaling, and `Clear` replaced the whole struct — both mixed atomic and non-atomic access to the same words. Found by running `go test -race ./...` (previously only `./suffixtree/` was race-checked). Fixed by atomic-load snapshot in `saveMetadata` and atomic-store reset in `Clear`.

### Removed

- **`filterExcludedGenerated` defense-in-depth workaround**: Eliminated (~160 lines net). gogenfilter v3.4.0+ handles content-only detection natively via its `checkContent` field. The `matchedGeneratedCategory` and `allowsContent` helpers remain for the generic-override path (`--include-generated` flags).
- **`FilterSourceDefenseInDepth` constant**: `FilterStats.Record()` now always uses `FilterSourceGogenfilter`. The `SourceBreakdown()` plumbing remains for future extensibility.
- **Stale "defense-in-depth" comments**: 4 references in `bdd/filter_features_test.go` and 2 in production code updated to reflect content-only detection.
- **Stale gomoddirectives config**: `replace-allow-list` for gogenfilter and `replace-local: true` removed from `.golangci.yml` (no replace directives remain in go.mod).
- **go.mod local replace directive**: Removed `replace github.com/LarsArtmann/gogenfilter/v3 => /home/lars/...`.

## [0.6.2] - 2026-08-04

Patch release: `go install`-usable templ build and test-race hardening.

### Fixed

- **Committed generated `report_templ.go`** so `go install` works without the templ toolchain.
- **Command tests no longer race on global output** (streamlined capture, serial where needed).

### Changed

- **`.envrc` switched to the Go environment** for non-Nix workflows.

## [0.6.1] - 2026-07-29

Patch release fixing a silent regression where `//art-dupl:accept` directives
were ignored in `stats`, `baseline record`, `check`, and `--all` subcommands.

### Fixed

- **Accept directives honored in all subcommands**: The `stats`, `baseline record`,
  `check`, and `--all` modes constructed truncated `SuppressionConfig` literals
  missing the `AcceptDirectives`, `NoActionability`, and `DisabledPatterns` fields.
  Go zero-values made `nil` `AcceptDirectives` mean "skip the check entirely"
  rather than "no directives found," silently bypassing every `//art-dupl:accept`
  directive in source code. Extracted `buildSuppressionConfig()` as the single
  construction path so future fields cannot be silently omitted.

### Changed

- **Hoisted `buildSuppressionConfig` outside the `--all` format loop**: All output
  formats now share a single `AcceptedSet` cache, scanning each source file once
  instead of once per format.

### Added

- **Regression tests for accept-directive behavior** (`cmd/accept_directive_integration_test.go`):
  Integration tests verifying that `stats` and `baseline record` honor
  `//art-dupl:accept` directives, plus a unit test (`cmd/suppression_config_test.go`)
  asserting `buildSuppressionConfig` populates all struct fields.

## [0.6.0] - 2026-07-28

Minor release headlined by the **extractability analysis engine**, **7 new actionability patterns** (including templ-rendering-idiom and structural error-wrapping), and a **DiscordSync false-positive regression suite** based on a real-world corpus (82 groups, 97% false positives at threshold 1).

### Added

- **Extractability analysis engine** (`printer/actionability/extractability_engine.go`): Estimates whether a detected clone group is ROI-positive for extraction by analyzing group size, clone count, category, and AST structure. Results surface as a new `confidence` field on JSON clones and as `low-confidence`/`actionable` labels in `--explain` text output. The engine classifies clones into `Actionable`, `LowConfidence`, and `NonActionable` tiers.
- **7 new actionability patterns** (`printer/actionability/actionability_patterns_expanded.go`, `actionability_control_flow.go`):
  - **`templ-rendering-idiom`**: Suppresses templ/HTML empty-state rendering convention (`if len(x) == 0 { text } else { for ... }`). Fires on `.go` files including generated `_templ.go` with `--include-generated templ`.
  - **Structural `error-wrapping`**: Any `CallExpr` referencing the error variable matches, no name allowlist needed (`if err != nil { return ..., wrap(err) }`).
  - **`single-call-expression`**: Lone `CallExpr` or `ExprStmt(CallExpr)` (e.g., `t.Parallel()`, `errors.New("foo")`).
  - **`single-simple-statement`**: Lone terminal statement (`return nil`, `x := 0`, `break`, `i++`).
  - **`single-declaration`**: Lone const/type alias re-export (`Foo = pkg.Foo`, `type Mode = domain.Mode`).
  - **`bool-guard`**: 2-statement assign + guard pattern (`X, ok := helper(); if !ok { return }`).
  - **`test-helper-delegate`**: 2-statement `t.Helper()` + single delegate call (irreducible Go test boilerplate).
- **`confidence` field in JSON output**: New `confidence` float field on `printer.JSONClone`, populated when extractability analysis is active.
- **Actionability label in `--explain`**: Text output now shows `low-confidence (<pattern>)` or `actionable` alongside existing clone type and category info.
- **DiscordSync false-positive regression suite** (`bdd/discordsync_regression_test.go`): 9 BDD specs against a real-world corpus extracted from a DiscordSync feedback session. Covers HTTP error guards, queryError wrapping, FuncLit defer cleanup, bool-to-string guards, and logging one-liners — validates both raw detection and actionability suppression.
- **Extractability benchmarks** (`printer/actionability/extractability_bench_test.go`): Performance regression tests for the extractability engine.
- **GitHub Actions distribution planning docs** (`docs/`): Research and planning for CI-based binary distribution.

### Changed

- **Renamed "denylist" to "actionability"** throughout codebase and workflow documentation, reflecting the shift from simple suppression lists to a richer classification engine.
- **Unified output formatting** across HTML, JSON, and text printers — shared `toJSONClone` conversion point, consistent field naming.
- **Restructured clone detection pipeline** across `domain`, `printer`, and `syntax` layers for clearer separation of concerns.
- **Improved hash sequence generation** (`syntax/golang/transform.go`): Better encoding of distinguishing AST tokens to reduce false-positive collisions.

### Fixed

- **Lint config drift (4th time)**: The auto-commit daemon re-enabled `tagliatelle` in `.golangci.yml`. Re-disabled.
- **`runtime.Caller(0)` path resolution broke under nix `-trimpath`**: BDD discordsync tests and bench tests used `runtime.Caller(0)` to locate testdata, which returns module-relative paths (not filesystem paths) under `-trimpath`. Fixed to use working-directory-relative paths (`filepath.Join("..", "testdata", ...)`).
- **Stale vendorHash**: Updated `flake.nix` vendorHash after Go module dependency update.
- **Self-test duplication**: Resolved cross-package `countNodes`/`countAllNodes` duplication and test boilerplate duplication that caused the nix self-test check to fail at threshold 1.

## [0.5.1] - 2026-07-26

Patch release fixing version embedding, a silent error swallow in `.gitignore` parsing, and release process gaps identified in the v0.5.0 self-review.

### Fixed

- **Version string now prints the release version**: `art-dupl version` reports `0.5.1` instead of a commit hash. The `flake.nix` version is now an explicit string bumped per release (was `self.rev`, which always resolved to the commit hash).
- **`.gitignore` scanner error no longer silently swallowed**: `parseGitignoreFile` now checks `scanner.Err()` after the scan loop and propagates errors. Previously, a `.gitignore` with a line exceeding the 64 KiB buffer would silently drop all patterns after the error. The caller (`LoadGitignore`) now prints a warning to stderr.
- **Lint config drift (again)**: The auto-commit daemon re-enabled `exhaustruct` and `tagliatelle` in `.golangci.yml` (the documented recurring regression). Re-disabled both for the third time.

### Added

- **Pre-commit hook guard**: `scripts/install-hooks.sh` appends the `check-disabled-linters.sh` guard to `.git/hooks/pre-commit` after the buildflow step. The guard fails the commit if `exhaustruct` or `tagliatelle` are re-added, stopping the daemon regression at the source. Idempotent and re-runnable.
- **`--include-ignored` documented in HOW_TO_USE.md**: The `.gitignore` override flag was the only v0.5.0 flag missing from the usage guide.
- **RELEASE.md process improvements**: Added quality-gate reminders for version-string verification, docs-coverage check (`grep -F -- '--flag' HOW_TO_USE.md`), manual release commits (`chore(release): cut vX.Y.Z`), `git push --follow-tags`, and pre-commit hook re-installation.

### Changed

- **FEATURES.md version header**: Updated from "Analysis of fork branch" to explicit version tagging (`v0.5.1`).

## [0.5.0] - 2026-07-26

**Fork stabilization sprint (2026-07-24 to 2026-07-26)**, headlined by inline `//art-dupl:accept` directives, diff-report baseline comparison, selective actionability pattern control, and `.gitignore` honoring.

### Added

- **`//art-dupl:accept` inline directive**: Suppress accepted clone groups by adding `//art-dupl:accept` comments directly in source code. Supports optional hash for precision matching (`//art-dupl:accept <hash>`). Lazy file scanning with RWMutex + double-checked locking. Override with `--no-accept-directives`. Eliminates baseline file management for CI workflows.
- **`single-declaration` actionability pattern**: Lone package-level `ValueSpec`/`TypeSpec`-alias nodes (const re-export `Foo = pkg.Foo`, type alias `type Mode = domain.Mode`, iota enum starter `BadNode = iota`) are now classified non-actionable boilerplate. Composite type definitions (`type Foo struct{...}`, `type Bar interface{...}`) are intentionally kept visible via `subtreeHasCompositeType`. Eliminates the low-threshold re-export false positives without hiding real type-definition duplication.
- **`.gitignore` honoring**: Files matching `.gitignore` patterns are now excluded by default during file enumeration. Walks up the directory tree to find all `.gitignore` files. Supports globs, directory-only, anchored, and negation patterns. Override with `--include-ignored`.
- **Type-aware validation**: `--type-aware` now errors when combined with `--structural` or `--exact` (meaningless combinations). Warns to stderr when combined with `--incremental` (silently falls back to syntax-only).
- **`--semantic` deprecation notice**: Prints a gentle warning when `--semantic` flag is explicitly used (it's the default and redundant).
- **New clone categories**: `BlockStmt` -> `block`, `CallExpr` -> `call`, `ReturnStmt` -> `return`, `DeferStmt`/`GoStmt` -> `defer`. Reduces `unknown` category fallback.
- **Progress output in hash-only mode**: `progressFilesChan` now wired into `executeHashOnlyAnalysis` in `cmd/run_hash.go`.
- **SDK `Options.TypeAware` field**: SDK users can now enable go/types-based detection. Falls back gracefully to syntax-only on type checking failure.
- **`RELEASE.md` checklist**: 7-step release process with quality gate reminders.
- **CI guard for disabled linters**: `scripts/check-disabled-linters.sh` + Nix check that fails if `exhaustruct` or `tagliatelle` appear in `.golangci.yml`.
- **ADR-0015**: Type-aware detection design documentation.
- **ADR-0016**: JSON tag convention decision (keep split: snake_case for public types, camelCase for internal).
- **SDK_DESIGN.md rewrite**: Matches actual `pkg/artdupl/types.go` implementation.
- **Progress unit tests** (`cmd/progress_test.go`): 8 tests covering `shouldShowProgress`, env var suppression, channel forwarding, suppressed mode.
- **Accept directive tests** (`cmd/accept_directive_test.go`): 7 tests for line range matching, hash precision, caching, nil safety.
- **Gitignore tests** (`cmd/gitignore_test.go`): 6 tests for exclusion, directory patterns, negation, nil safety.
- **BDD type-aware tests** (`bdd/type_aware_test.go`): 7 Ginkgo specs for type-aware validation, accept directive, deprecation warning.
- **SDK TypeAware tests** (`pkg/artdupl/detector_type_aware_test.go`): 3 tests for type-aware clone detection, graceful fallback, and default options.
- **SDK `DefaultThreshold` constant**: `pkg/artdupl.DefaultThreshold = 5` mirrors `config.DefaultThreshold`. The SDK cannot import `config/` due to arch-lint, so the value is duplicated with a comment pointing to the source.
- **Filter source tracking**: `FilterStats` now distinguishes `FilterSourceGogenfilter` (standard filename-gated checks) from `FilterSourceDefenseInDepth` (content-based catch for generated files lacking expected suffixes). `SourceBreakdown()` exposed via `SetFilterSourceStats` on `StatsPrinter`, rendered in text and JSON stats output.
- **Defense-in-depth BDD tests** (`bdd/filter_features_test.go`): 2 Ginkgo specs verifying that non-suffix generated files (e.g., `gen_template.go` without `_templ.go`) are excluded by content check, and included when the templ category is explicitly enabled.
- **Defense-in-depth generated code filtering**: `filterExcludedGenerated()` in `cmd/util.go` adds a content-based header check that catches generated files lacking expected filename suffixes (e.g., `gen_template.go` without `_templ.go`). Closes the gap where filename-gated category filters (`FilterTempl`/`FilterSQLC`/`FilterProtobuf`) miss suffixless generated files. Activated when `--include-generated generic` disables the generic catch-all.
- **Three new actionability patterns**: `guard-clause` (lone IfStmt with return-only body, no else: `if !enabled { return }`), `single-simple-statement` (lone terminal statement: `return nil`, `x := 0`, `break`, `i++`), and `test-helper-delegate` (2-stmt body: `t.Helper()` + single delegate call, irreducible Go test boilerplate). Total patterns: 15 to 18.
- **`--no-actionability` flag**: Disables actionability filtering entirely, showing ALL clone groups including boilerplate (guard clauses, error propagation, RAII defers). Gates via `if semantic && !suppression.NoActionability` in `cmd/run_output.go`. BDD tested in `bdd/actionability_test.go`.
- **`--explain` flag**: Adds a per-group explanation line after each clone group header showing clone type, actionability verdict (+ specific boilerplate pattern label), category, token/line counts, extractability estimate, and suggestion. Implemented in `printer/text.go::writeExplanation` via the `ExplainSetter` interface (text-only by design; machine-readable formats get the structured `non_actionable_pattern` field instead).
- **`non_actionable_pattern` JSON field**: `printer.JSONClone` now serializes the matched actionability pattern identifier (e.g. `guard-clause`, `raii-defer`) so programmatic consumers (CI pipelines, SARIF tooling) can see WHY a clone was suppressed. Mapped in `toJSONClone()`. `simpleJSONClone` is intentionally minimal and omits it.
- **`--diff-report <baseline>` mode**: Shows only new, suppressed, and resolved clone groups vs a baseline file. Enables the extract-verify-improve loop without manual JSON diffing. Supports text and JSON output (`--diff-report <path> --json`).
- **`--disable-pattern <label>` flag**: Selectively re-enables clone groups that match a specific actionability boilerplate pattern. Accepts repeatable labels (e.g., `--disable-pattern guard-clause --disable-pattern raii-defer`). Combine with `--list-patterns` to discover available labels.
- **`--list-patterns` flag**: Prints all 20 registered actionability pattern labels in priority order, then exits. No analysis is run. Useful for discovering valid `--disable-pattern` arguments.
- **`--recommend-threshold` flag**: Heuristic that scans the codebase and recommends a threshold based on file count and test-to-production ratio. Prints the suggested value with rationale.
- **`--html-out <file>` flag**: Writes the HTML report directly to a file instead of stdout, eliminating shell redirection. Automatically opens the report in the default browser unless `--quiet` is set.
- **HTML deep-linking**: Clone groups in the HTML report now have stable `id="group-<hash>"` attributes, enabling direct deep links and anchor navigation.
- **YAML config file support**: `--config` now auto-detects `.yaml`/`.yml` files alongside JSON. Internally bridges YAML → JSON to reuse all existing `json` tags and custom `MarshalJSON`/`UnmarshalJSON` hooks.
- **`interface-method` actionability pattern**: Pattern #20 detects FuncDecl bodies matching common interface method names (Get, Set, Read, Write, Close, etc.) with ≤4 statements. These are often irreducible interface implementations that cannot be deduplicated further. Total patterns: 19 to 20.
- **Templ expression normalization**: `syntax/templ/normalize.go` canonicalizes identifier names in templ expression contexts (`{ expr.Method() }`) during semantic mode, reducing false positives from variable renames in template expressions.
- **SARIF actionability metadata**: SARIF results now include `non_actionable_pattern` and `category` in the `Properties` map, closing the parity gap with JSON output for GitHub Advanced Security consumers.
- **`version` subcommand**: `art-dupl version [--json|--short]` prints structured version info (version, commit, date). Version vars injected via ldflags in `flake.nix`.
- **`--quiet`/`--no-color` flags**: `-q`/`--quiet` suppresses progress and status output. `--no-color` sets `NO_COLOR=1` for lipgloss. Both shared across all subcommands.
- **CI self-test Nix check**: `self-test` check builds art-dupl and runs `art-dupl -t 1 --plumbing .`, asserting the tool's own zero-duplication invariant.
- **SARIF validation Nix check**: `sarif-validate` check runs `TestSARIF*` tests to ensure SARIF output remains valid.
- **GitHub lint-config-guard workflow**: `.github/workflows/lint-config-guard.yml` triggers on `.golangci.yml` changes and rejects commits that re-add `exhaustruct` or `tagliatelle`.
- **Performance tuning guide**: `docs/PERFORMANCE.md` with tables for workers, incremental, threshold, modes, and output formats.
- **Cross-package alias tests**: `domain/cross_package_alias_test.go` verifies bidirectional `errors.Is` + pointer identity for all 10 aliased sentinels across config/pkg/artdupl/syntax-golang packages.
- **BDD diff report tests**: `bdd/diff_report_test.go` with 3 Ginkgo specs: new clones detected, resolved clones reported, JSON output structure.

### Changed

- **Printer package split**: `printer/` god-package split into cohesive sub-packages. `printer/actionability/` (pattern suppression + clone classification, leaf package importing only domain+syntax). `printer/stats/` (statistics collection + formatting, imports printer root for interfaces). Root `printer/` retains interfaces (`Printer`, `StatsPrinter`), core processing, and format printers. Behavior-preserving refactor enforced by `.go-arch-lint.yml`.
- **Lint config cleanup**: `exhaustruct` and `tagliatelle` removed from `.golangci.yml` enable list. Both are impractical for this codebase (exhaustruct: Go zero-value initialization; tagliatelle: intentional snake_case/camelCase split per ADR-0016).
- **Detector pipeline refactor**: Extracted `loadTypeAwareDataIfEnabled` helper from `buildAnalysisPipeline` to reduce cyclomatic complexity.
- **Em-dash cleanup**: 52 em-dashes replaced with commas across AGENTS.md and 7 ADR docs (0002-0008).
- **Stale planning docs annotated**: `docs/planning/2026-07-01_*` HTML files marked as SUPERSEDED.
- **Progress output injectable**: `progressFilesChan` now takes an `io.Writer` parameter instead of using global `os.Stderr` directly. Production callers pass `os.Stderr`; tests pass `io.Discard`. Eliminates brittle `os.Stderr` pipe swapping in tests.
- **`//nolint:exhaustruct` cleanup**: Removed 11 `//nolint:exhaustruct` directives across 7 files now that the linter is permanently disabled.
- **SDK threshold consistency**: All SDK test fixtures and documentation now use `DefaultThreshold` instead of hardcoded `15`. Updated `doc.go`, `SDK_DESIGN.md`, and 17 test fixtures across `detector_validation_test.go`, `detector_test.go`, and `basic_test.go`.
- **Type-aware fallback test hardened**: `TestDetector_TypeAwareFallback` now uses real assertions instead of discarding results (`_ = result; _ = err`). Verifies graceful fallback returns no error or `ErrNoDuplicatesFound`, and result is non-nil when error is nil.
- **BDD fixture consolidation**: `testutil.DuplicateFuncSource(name)` is now the single canonical helper for BDD test fixtures, replacing scattered duplicate template constants across multiple test files.
- **Filter marker unification**: `matchedGeneratedCategory` (`cmd/util.go`) is now the single source of truth for templ/sqlc/protobuf marker matching. Both the include path (`allowsContent`) and the defense-in-depth path (`filterExcludedGenerated`) delegate to it, eliminating two parallel switches with opposite polarity.
- **`bytes.Contains` fast-path**: The common case (non-generated files) now returns after a single `bytes.Contains(content, []byte("Code generated"))` with no `string(content)` allocation; escape analysis confirms the constant-needle `[]byte` conversions stay on the stack.
- **Dedup-to-zero refactors** (art-dupl self-report driven to 0 groups at `-t 1`): `helper()` method extracted in `internal/testutil` (collapsed 14 `if s.T != nil { s.T.Helper() }` sites), generic `withLock[T]` helper in `cmd/filter_stats.go` (replaced `withReadLock` + `copyMapUnderLock`), `diffStatTable` map consolidation in `printer/html_views.go` (3 near-identical switches → one table), and `isAcquireMethod`/`isTestingVarName` converted to `slices.Contains` over package-level name sets.
- **`generatorIncludes` refactor**: Converted from a struct with 6 boolean fields to `map[gogenfilter.FilterReason]bool`, enabling O(1) lookup and 1-line category addition. All `generatorIncludes{SQLC: true}` struct literals updated to map syntax.
- **Remaining switch-case predicates converted**: `isCleanupMethod`, `isLoggingMethod`, `isAssertionMethod`, `isWrappingCallName` in `printer/actionability*.go` converted to `slices.Contains` over package-level name sets, completing the pattern established by `isAcquireMethod`/`isTestingVarName`.
- **Actionability pattern table extraction**: Pattern checks centralized into a package-level `actionabilityPatternTable` variable, enabling `AllActionabilityPatterns()`, `ListActionabilityPatterns()`, and `EvaluateActionabilityWithDisabled()` from a single source of truth.
- **Examples threshold fix**: `examples/examples_sdk_demo.go` now uses `artdupl.DefaultThreshold` instead of hardcoded `15`, completing the SDK threshold consistency sweep.

### Fixed

- **Accept-directive UX**: Two bugs fixed: (1) directives placed above `LineStart` were not scanned (now scans up to 5 lines above, matching linter conventions); (2) multi-word text after `//art-dupl:accept` was treated as a hash and never matched (now: single-token text = hash match, multi-word text = bare accept with human-readable description).
- **Accept-directive inline scanner**: `cmd/accept_directive.go` now uses `strings.Index` instead of `strings.HasPrefix`, recognizing `//art-dupl:accept` anywhere on the line (standalone comment OR trailing inline comment like `code(); //art-dupl:accept`), matching golangci-lint/revive convention. Previously inline trailing directives were silently dropped — a correctness bug contradicting the tool's own documentation.
- **Accept-directive gofmt-style comments**: The scanner now matches `//\s*art-dupl:accept` (regex), tolerating the space between `//` and `art-dupl` that gofmt enforces for comment lines. Previously `// art-dupl:accept` (the idiomatic Go form) was silently ignored, leaving every directive written in gofmt-canonical style dead. This affected ~6 directives in this repo's own source.
- **`ErrInvalidDetectionMode` aliasing**: `syntax/golang.ErrInvalidDetectionMode` and `domain.ErrInvalidDetectionMode` were two distinct `errors.New(...)` pointers, so `errors.Is` across packages silently returned `false`. Re-aliased `syntax/golang` to `domain.ErrInvalidDetectionMode`; regression test `TestErrInvalidDetectionModeAlias` locks the cross-package equality.
- **Orphaned `isTestingVarName` test**: `printer/actionability_switch_test.go` referenced `isTestingVarName` after it was converted to `slices.Contains(testingVarNames, ...)` during the dedup sprint, breaking `go test ./printer/...`. Fixed to call `slices.Contains` directly.
- **Orphaned `isLoggingMethod` test**: Same class of bug — `printer/actionability_switch_test.go` referenced `isLoggingMethod` after conversion to inline `slices.Contains(loggingMethodNames, ...)`. Fixed to call `slices.Contains` directly.
- **`collectCurrentGroups` error swallowing**: `cmd/diff_report.go` silently swallowed `ProcessClones` errors with `continue` (introduced to satisfy funlen linter). This was a data correctness bug — file read errors during diff report generation were silently dropped. Fixed to return the error, propagating it to the caller.

## [0.4.0] - 2026-07-24

**Engineering sprints (2026-06-15 to 2026-07-24)**, headlined by type-aware duplicate detection, templ semantic mode, and baseline CI gating.

### Added

- **`--type-aware` detection mode**: Uses `golang.org/x/tools/go/packages` to run full Go type checking, then encodes each local variable's static type into the identifier hash. Eliminates the `same-method-name-different-receiver-type` class of false positives (e.g., `a.String()` where `a` is `time.Time` vs `*big.Int`). Opt-in via `--type-aware` flag (10-100x slower than parsing alone). Falls back gracefully if type checking fails. NOT compatible with `--incremental` (silently falls back to syntax-only). See `syntax/golang/typeinfo.go` and `cmd/type_aware.go`.
- **Text output code preview**: Text and `--rich-text` modes now print a one-line source preview after each clone location (`file:line-line  | <first source line>`). Lets you triage clones without opening files. Preview is truncated to 60 runes; `--plumbing` output is unchanged (still machine-readable). Implemented in `printer/text.go::previewFirstLine`, prefers `Fragment`, falls back to `ReadFile` at `LineStart`.
- **`SortCloneGroups` direct test coverage**: `TestSortCloneGroups_PublicAPI` (4 subtests) covers the public wrapper that delegates to the shared `cloneGroupMetrics` var. Previously only tested via the private `sortGroupsByCriteria`.
- **`// art-dupl: accepted: <rationale>` markers**: 3 test files (`bdd/exit_codes_test.go`, `printer/overlap_test.go`, `printer/semantic_precision_test.go`) now document deliberate structural similarities so future dedup runs surface them as intentional rather than re-reporting.
- **`-t 25` guidance in `deduplicate-code` skill**: Skill doc now recommends `-t 25` for test-heavy libraries and `--exclude-pattern '*_test.go'` for production-only sweeps, reducing test-scaffolding noise in dedup reports.
- **`version --short`/`-s` flag**: Prints just the version string without build info. Useful for scripts.
- **`version --json` with `cmd.OutOrStdout`**: Version subcommand now uses cobra's output writer for testability.
- **Exit code documentation in `--help`**: Root command Long description now includes the exit code table (0, 1, 2, 3, 130).
- **Config validation for `--workers`, `--min-lines`, `--max-cache-entries`**: All three now reject negative values via `validateNonNegative`.
- **`NewProcessedCloneGroup` constructor**: Domain constructor that computes `TokenCount` from clones automatically, preventing inconsistent state and eliminating exhaustruct warnings.
- **`dispatchAnalysis` extraction**: Separates allFlag/dumpTokens/standard-analysis routing from `runCmd`, reducing gocyclo below threshold.
- **20+ new unit/integration/BDD tests**: printBuildingStatus quiet behavior (4), version subcommand text/JSON/short (3), parseOutputFormat (6), wrapped exit codes (3), config validation exit codes (5), BDD version/exit-code/exit-code-help (6).
- **ADR-0013**: Typed exit codes design decision.
- **ADR-0014**: SuppressionConfig struct extraction rationale.
- **`--quiet`/`-q` flag**: Suppresses non-essential status output (progress messages, profiling notices). Clone results are still printed to stdout.
- **`--no-color` flag**: Explicitly disables colored output. Complements the `NO_COLOR` environment variable.
- **Typed exit codes**: `ExitCodeForError` maps errors to exit codes: 0=success, 1=general error, 2=config/validation error, 3=internal error, 130=interrupted (SIGINT). Enables CI pipelines to distinguish failure modes.
- **`SuppressionConfig` struct**: Groups `SuppressTestLow`, `TestThreshold`, and `MinLines` into a single value, eliminating 3-parameter function signatures prone to argument-swap bugs.
- **86+ new tests**: Integration tests for actionability patterns via `EvaluateActionabilityWithLabel` (error wrapping, cobra command, builder callback, table-driven test with non-testing receiver), exit code tests, and existing unit test coverage backfilled.
- **`--min-lines` flag**: Suppresses clone groups spanning fewer than N source lines (0 = disabled). Complementary filter to `--threshold`.
- **`--dump-tokens` debug flag**: Outputs the serialized token stream (filename, position, type, semantic hash, name) without running clone detection. Essential for debugging false positives/negatives.
- **KeyValueExpr field name encoding**: Struct field names in composite literals (`Point{X:1}` vs `Size{W:1}`) now encoded into the KeyValueExpr node Type via `encodeSemanticType`. Field names are API surface, not local variables. 3 tests added.
- **Error wrapping detection for 2-stmt bodies**: `isReturnOrWrappedReturn` now handles `log.Print(err); return err` pattern via `isLogOrPrintStmt` + `isLoggingMethod`.
- **Templ semantic mode**: HTML element tag names (`<a>`, `<div>`, `<button>`), attribute names (`href`, `class`, `hx-get`), and component callee names (`@demoSection(...)`) are now encoded into node Types via `syntax.EncodeSemanticType()`. Templ detection was previously purely structural; every element had the same token. Eliminated 84% of templ false positives on real projects (SwettySwipperWeb: 31→5 groups, DiscordSync: 10→5).
- **Statement-level tokenization for templ**: Each HTML element subtree is now fingerprinted as a single composite token (same mechanism as Go statements). Threshold now counts duplicated HTML _elements_, not arbitrary AST nodes. Sentinel nodes between files fix suffix-tree maximal-repeat detection.
- **Literal value normalization in semantic mode**: Semantic mode now hashes BasicLit KIND (STRING, INT, FLOAT) instead of VALUE. This enables Type-2 clone detection where only literal values differ, the most common real-world duplication pattern. Exact mode still hashes verbatim values.
- **Generic type parameter alpha-normalization**: Type parameters (`T`, `U` in generics) are now declared in the per-function symbol table. `func Map[T any]()` and `func Filter[U any]()` with the same body now match as clones.
- **Lock+Defer Unlock actionability pattern**: `m.Lock(); defer m.Unlock()` and `m.RLock(); defer m.RUnlock()` 2-statement patterns now suppressed as idiomatic Go boilerplate. Added `isAcquireMethod()` helper and `RUnlock` to cleanup methods.
- **Node.Fingerprint field**: Separate `Fingerprint int32` field on `syntax.Node` for statement-level composite hashes. `Val()` routes between `Fingerprint` (statements) and `Type` (non-statements). Fits in existing struct padding (still 64B aligned).
- **`--include-generated` flag**: Unified generated-code inclusion (`sqlc`, `templ`, `protobuf`, `mockgen`, `stringer`, `generic`, `all`). Replaces the separate `--include-sqlc`, `--include-templ`, `--include-protobuf`, `--include-mockgen`, `--include-stringer`, and `--include-generic` flags.
- **Three detection modes**: `--semantic` (default), `--exact`, `--structural` replace the former `Semantic`/`Exact` bool flags via a single `Config.DetectionMode` enum (ADR-0007).
- **Baseline CI gating**: `art-dupl baseline` records accepted clones; `art-dupl check` reports only new clones and exits 1 for CI gates.
- **Parallel incremental parsing**: `ParseIncrementalParallel` worker pool with `singleflight.Group` deduplication for byte-identical files.
- **Cache eviction**: `--max-cache-entries` flag with LRU-style `Prune` eviction.
- **HTML collapse controls**: "Collapse All" / "Expand All" toolbar buttons on clone groups.
- **SARIF rule metadata**: `precision`, `problem.severity`, and `tags` properties for GitHub Code Scanning / SonarQube.
- **Two new actionability patterns**: assign+error-check (`err := f(); if err != nil { return }`) and single-CallExpr (`errors.New("foo")`) now classified as NonActionable.
- **Performance regression tests**: `TestPerfRegressionSerialize` + `TestPerfRegressionHashSeq` with threshold gating in `flake.nix` `checks.bench`.
- **JSON config migration shim**: `Config.UnmarshalJSON` converts legacy `"semantic": false` → `"detectionMode": "exact"`.
- **`CloneRef` value object**: Shared `domain.CloneRef` (Filename, LineStart, LineEnd, Fragment) embedded across `ProcessedClone` and `pkg/artdupl.Clone` to eliminate field-name drift.
- **Clone type consolidation**: `domain.CloneRef` now embedded in ALL clone-bearing types (`JSONClone`, `CloneOccurrenceView`, `CloneWithContent`, `FileInfo`, `simpleJSONClone`). Eliminated `CloneWithContentMixin` and `LineRangeMixin` (strict subsets of CloneRef). Added `toJSONClone()` shared conversion helper. Field names unified across printer and SDK DTOs.
- **Generic sort comparator factory**: `sortGroupsByCriteria[T]` unifies 3 parallel 4-criteria sort implementations.
- **Astro + Starlight documentation website**: Complete public documentation site deployed to `art-dupl.lars.software` with landing page, 13 Starlight docs pages, brand theming, and Firebase hosting with security headers.
- **ADRs 0005-0008**: Split-brain type unification, non-destructive serial, detection mode enum, semantic encoding layout.
- **`encoding/json/v2` migration**: All JSON marshaling uses `encoding/json/v2` (requires `GOEXPERIMENT=jsonv2`, set in `flake.nix`).
- **Goroutine leak elimination** (7 fixes): Context-aware channel sends in SDK streaming, job/parse pipeline, buildtree, incremental, run_all_modes, run_hash, and detector_pipeline. All bare sends converted to `select { case ch <- v: case <-ctx.Done(): }` pattern.
- **SDK decoupled from `config/`**: `pkg/artdupl/` has ZERO imports of `config/` and `errors/`. Owns its own `detectorConfig`, error sentinels, and types.
- **Domain package is a true leaf**: `domain/` no longer imports internal `errors/`. Uses stdlib `errors.New()`.
- **String interning** (`InternFilename`): Wired into all 4 transformer construction sites to deduplicate filename strings across parsed files.
- **Fuzz tests**: Added for templ parser (`FuzzParseBytes`, 2M+ execs) and suffix tree.
- **Architecture enforcement** (`.go-arch-lint.yml`): SDK banned from `config/`, domain banned from `errors/`, detection banned from `config/`.
- **SDK streaming**: `FindClonesStreamResult` with `StreamResult` type for error propagation in streaming results.
- **`ClonePriority.Rank()`**: Ordinal comparison method replaces fragile `priorityScore`/`priorityHigher` string comparisons.
- **`context.Context` to all detectors**: All `MethodDetector` implementations accept context for goroutine leak prevention.
- **`sendCtx[T]` generic helper**: Centralizes context-aware channel send pattern.
- **Cache eviction** (`cache.Prune`): LRU-style eviction by modification time, wired via `Config.MaxCacheEntries`.
- **Dead code removed**: `ParseClonePriority`/`ParseCloneCategory`/`ParseCloneActionability`, `ErrInvalidLineNumber`, 5 dead error constructors, `EnumValidationError` type, `domain.Filepath`/`LineNumber` branded types, dead `config.DetectionConfig`.
- **Field name alignment**: `StartLine`→`LineStart`, `EndLine`→`LineEnd` unified across `ProcessedClone`, `JSONClone`, SDK `Clone`, and `LineRangeMixin`.
- **Printer split**: `actionability.go` (624L) split into 4 category files. `hash_simd.go`→`hash_seq.go` (no SIMD code). Empty `golang.go` merged into `doc.go`.
- **`CaptureStdoutStderr` / `CaptureCombinedOutput` test utilities** (`internal/testutil/capture.go`): Cross-platform stdout/stderr capture using `os.Pipe()` replacement (replaces Unix-only `syscall.Dup`/`syscall.Dup2` fd-duplication). Works on Windows, macOS, Linux.
- **Stats integration tests**: `cmd/stats_integration_test.go` exercises the `stats` subcommand end-to-end with real output capture.
- **Hash detector comprehensive unit tests**: `hash/detector_test.go` covers XXH3 streaming, content-addressed dedup, and filter logic.
- **Config enum type tests**: `config/enum_test.go` validates `SortCriteria`, `OutputFormat`, `DiffMode` marshaling, parsing, and validation.
- **`--max-cache-entries` CLI flag exposure**: Previously wired through config but missing the CLI flag registration (commit `bc872ca6`).

### Changed

- **Default threshold raised from 1 to 5**: Filters trivial single-statement duplicates while catching meaningful cloning. Users can lower to 3 for more sensitivity or raise to 10+ for noise reduction. Validated across 15 real-world projects at 100% precision.
- **Templ detection now semantic-aware**: Previously purely structural (every HTML element shared the same token). Now distinguishes elements by tag name, attribute names, and component callee names.
- **Cache keys migrated from SHA-1 to SHA-256**: `CacheVersion` bumped to 2. Old caches are automatically invalidated.
- **ValueSpec/TypeSpec declarations fingerprinted as single composite tokens**: Each `var`/`const`/`type` declaration is now a single token, preventing partial expression prefix matching in declaration-only files.
- **Non-destructive AST serialization**: `serial()` shallow-copies each node before writing Type/Owns; the original tree is never mutated (ADR-0006).
- **`omitzero` instead of `omitempty`** for custom `MarshalJSON` enum types (json/v2 compatibility).
- **3 anti-idiomatic linters disabled**: `exhaustruct` (50 false positives, incompatible with Go zero-value design), `gochecknoglobals` (27 false positives, flags sync.Pool/lookup maps/test fixtures), `recvcheck` (9 false positives, string enums legitimately mix pointer/value receivers).
- **Two high-complexity functions refactored**: `evaluateActionabilityDetailed` (gocyclo 17→3, table-driven) and `applyPatternLabel` (gocyclo 17→2, map lookup).
- **Builder callback threshold lowered**: From 3 to 2 calls for more aggressive FP suppression of builder/fluent API patterns.
- **`isReturnOrWrappedReturn` extended**: Now handles 2-statement error handling bodies (`log.Print(err); return err`) in addition to single-statement returns.
- **HOW_TO_USE.md threshold table updated**: Recommendations now reflect default=5 (was project-size-based with 10-50 range).
- **11 stale docs removed**: SIMD (4 files), STATICPOOL, EXECUTION_PLAN, IMPROVEMENT_PLAN, MODERNIZATION_FINAL_REPORT, code-quality-improvements, enum-consolidation-plan, phase0-validation-safety-report.
- **CI workflow rewritten** (`.github/workflows/ci.yml`): Removed deprecated `justfile` commands, added `templ generate` to every Go job, bumped `golangci-lint-action` to v2.12.2, dropped incompatible `oldstable` from Go matrix, replaced `just test-race` with `CGO_ENABLED=1 go test -race ./...`, removed FlakeHub-gated `magic-nix-cache-action`.
- **gogenfilter fetcher SSH → HTTPS**: `git+ssh://` → `github:LarsArtmann/...` in `flake.nix` (repo is public, CI has no SSH key).
- **Lint config overhaul**: 569 → 0 issues. `exhaustruct` disabled (67 false positives, incompatible with Go zero-value init). `tagliatelle` disabled (66 issues from JSON tag split-brain). `varnamelen` configured with 50+ idiomatic Go short names. `mnd` configured with common-value ignore list. 40 real code fixes: 11 `thelper`, 3 `goprintffuncname`, 14 `gochecknoglobals` (documented rationale), 1 `funlen` extraction, 1 `godoclint`, 1 `nonamedreturns`, lint auto-fixes.

### Fixed

- **`--min-lines` only checked first clone**: `shouldSuppressGroup` was comparing only `group.Clones[0].LineCount()` against the threshold. Fixed by extracting `minCloneLineCount()` which walks ALL clones and returns the smallest. A group is suppressed if ANY clone falls below the threshold.
- **`dumpTokensOutput` untestable**: Refactored to accept `io.Writer` instead of hardcoding `os.Stdout`, enabling unit tests.
- **gocyclo on `runCmd`**: Extracted `parseOutputFormat()` and `runStandardAnalysis()` to reduce cyclomatic complexity below threshold.
- **Lint config gaps**: Added `exhaustruct` and `gochecknoglobals` to `_test.go` exclusions, and `cobra.Command` to `exhaustruct` exclude list (30+ fields, intentional partial initialization).
- **`containsTRunCall` overmatching**: Function now verifies the receiver Ident matches common `*testing.T` variable names (t, tt, tc, test, etc.) instead of matching any `.Run` selector.
- **Cobra detection overmatching**: `isCommandLiteral` now verifies the SelectorExpr receiver Ident is "cobra" or "fang", not just any selector named "Command".
- **`assertionMethodNames` global variable**: Replaced with `isAssertionMethod()` switch function (gochecknoglobals compliance).
- **`isWrappingCall` per-call map allocation**: Replaced with `isWrappingCallName()` switch function (performance).
- **Node.Fingerprint corrupting BaseType for statement nodes**: `serial()` was overwriting `node.Type` with the fingerprint hash, making `DecodeBaseType()` return garbage for ALL statement-level matches. Every actionability pattern that checked `BaseType == golang.IfStmt` etc. was silently broken. Fixed by adding separate `Fingerprint` field (commit `930b91a`).
- **Templ callee identity loss**: `transformTemplElementExpression` created bare `ComponentRender` nodes with no name encoding. Every `@call()` in every templ file produced an identical suffix-tree token, causing false positives in demo files. Fixed by encoding callee name via `extractCalleeName()` (commit `23a3b03`).
- **Windows test failures (`syscall.Dup`/`syscall.Dup2`)**: `bdd/execute.go` and `cmd/stats_integration_test.go` used Unix-only fd-duplication for output capture. Replaced with cross-platform `os.Pipe()` capture helper (`CaptureStdoutStderr`/`CaptureCombinedOutput`). All tests now pass on Windows.
- **Windows permission test (`TestHashFile_UnreadableFile`)**: Set file permission `0o000` expected `os.Open` to fail, but Windows doesn't enforce Unix permissions. Added `runtime.GOOS == "windows"` skip with clear message.
- **Windows config test (`TestSaveConfig_DirectoryCreationFails`)**: Used `/proc/fake/subdir/config.json` (Linux-only). Replaced with platform-agnostic approach: create regular file, then `MkdirAll` under it.
- **`--workers 0` routing bug**: Gate was `> 1` (parallel) instead of `!= 1`. `0` (auto-detect) silently fell through to sequential instead of parallel. Fixed to `!= 1` routing (commit `5cd5b9b9`).
- **HOW_TO_USE.md broken CLI commands**: 21 commands used single-dash (`-threshold`) instead of double-dash (`--threshold`). Fixed all to Fang/Cobra standard (commit `7175df46`).
- **Website deployment failure**: Firebase `FIREBASE_TOKEN` deprecated; migrated to `GOOGLE_APPLICATION_CREDENTIALS`. Added HTML validation, `astro check`, and security headers (commit `be132a1c`).

### Removed

- **Idiom category deleted**: The `domain.CategoryIdiom` classification was fundamentally broken: the two-layer classification architecture (per-clone `ClassifyClone` then group-level `EvaluateActionabilityWithLabel`) created a contradictory state where clones were labeled "idiom, typically not actionable" but had `Actionability=Actionable` (overwritten by the group evaluator). The 14 AST-based actionability patterns already handle genuinely non-actionable clones with precision. Small clones are now classified by their actual AST type (function, struct, unknown, etc.) and the actionability patterns determine whether they're worth fixing.
- **`--since` flag removed**: Was a dead stub that was accepted and stored but never read by any analysis code. Git-diff file selection is not implemented; only content-hash caching via `--incremental` works.

### Deprecated

- **Per-generator `--include-*` flags**: `--include-sqlc`, `--include-templ`, `--include-protobuf`, `--include-mockgen`, `--include-stringer`, and `--include-generic` are now hidden aliases. They still work but print a deprecation warning pointing to `--include-generated`.

## [0.3.0] - 2026-06-12

### Added

- **CSV output with proper escaping**: Stats CSV now uses `encoding/csv` for correct field quoting and escaping
- **`--output-file` flag for stats**: Write stats output to a file instead of stdout
- **Clone actionability classification**: AST-based non-actionable pattern detection
  - Interface method implementations, test scaffolding, interface satisfaction, Go builtin patterns
  - `domain.CloneActionability` typed enum: `actionable` vs `non-actionable`
- **`domain.HealthScore` typed enum**: A-F health grade with `IsValid()`, `String()`, JSON marshaling
- **`domain.CloneCategory.IsValid()/String()`**: Validation and stringer consistent with `CloneSeverity`/`HealthScore`
- **`domain.ClonePriority.IsValid()/String()`**: Same pattern, enables type-safe priority comparisons
- **Semantic operator encoding**: Binary, unary, increment, and assignment operators hashed into semantic node type
- **Idiom category**: Clones with <5 tokens classified as `idiom` (near-zero actionability)
- **HTML printer migrated to `templ`**: Report generation via type-safe templ components instead of `fmt.Fprintf`
- **SDK documentation**: Comprehensive godoc for `pkg/artdupl/` public API
- **BDD tests for `--only` and `--include-generic`**: Stats subcommand integration coverage
- **`--simple-json` CLI flag**: Simpler JSON output format with `score=impact`

### Fixed

- **`priorityScore()` now uses `domain.ClonePriority`**: Eliminates fragile raw string comparisons
- **`TopCloneGroup` uses typed domain values**: `domain.ClonePriority` and `domain.CloneCategory` instead of `string`
- **Documentation accuracy**: Fixed incorrect "Semantic OFF by default" (it's ON), removed dead SIMD/string-interning claims
- **Semantic classification accuracy**: Operator encoding and idiom category reduce false positives
- **GoReleaser nix install**: Removed unnecessary `-r` flag from `cp` command
- **All lint issues to zero**: godoclint, gci, wsl whitespace warnings eliminated

### Changed

- **`GetCategoryEmoji` complexity 16→2**: Map lookup replaces 14-case switch
- **Clone classification decoupled from `syntax/golang`**: `printer/clone_classify.go` no longer imports AST internals
- **Printer test deduplication**: Shared `boolTestCase` runner eliminates test table duplication
- **Populated `docs/DOMAIN_LANGUAGE.md`**: 20 glossary terms, 9 value objects, 6 bounded contexts

### Removed

- **`internal/simd/` dead code**: 163 lines with 2 stale TODOs, never shipped

## [0.2.0] - 2026-05-21

### Added

- **Smart filtering**: Protobuf, mockgen, stringer, and generic (`--include-*`) generated code detection
- **`--include-generic` filter**: Catch-all for any tool following Go's `Code generated by` convention

### Fixed

- **`os.Exit(1)` test killer**: `statError` removed, `validatePaths` added
- **BDD `prepareSubcommandArgs` bug**: 9 hidden test failures from flag-value parsing
- **21 lint issues → 0**: errcheck, goconst, exhaustruct, err113, gci, golines, gocyclo
- **Nix lint sandbox**: Set `GOLANGCI_LINT_CACHE` in `flake.nix`
- **`buildJSONData` complexity 16→<10**: 6 extracted helpers
- **CI consolidation**: 3 overlapping workflows → single `ci.yml`
- **SDK version**: Hardcoded → `runtime/debug.ReadBuildInfo()`

### Removed

- **`internal/simd/` dead code** and `hashSeqSIMD()` indirection

## [0.1.0] - 2026-05-03

### Added

- **SARIF output format**: SARIF 2.1.0 for GitHub Advanced Security / CodeQL integration
- **Multi-detection methods**: Hash, suffix-tree, or combined via goroutines
- **Templ file support**: Full `.templ` analysis via pure Go parser
- **Statistics subcommand**: `art-dupl stats` with text, JSON, CSV, health grade
- **Configuration file support**: JSON-based `dupl.json` with reflection-based config merging
- **`detection.MethodDetector` interface**: Pluggable detector registry
- **Domain-driven types**: `LineNumber`, `Threshold`, `TokenCount`, `Filepath` with validation
- **Rich error types**: 11 `DuplError` types with context, wrapping, and categorization
- **BDD test suite**: Ginkgo/Gomega behavior-driven tests
- **Professional CLI**: Fang/Cobra with auto-completion, man pages, version info
- **Semantic detection ON by default**: `--structural` flag disables it
  - Methods with different receivers distinguished (e.g., `CrushMode.IsValid` vs `SafetyMode.IsValid`)
  - Extended to `FuncDecl` (receiver + name) and `TypeSpec` (type name)
- **Major file splits**: `cmd/run.go` → 5, `printer/stats.go` → 7, `domain/` → 6, `pkg/artdupl/` → 5
- **O(1) suffix tree transitions**: Map-based lookup replaces O(n) linear search

### Fixed

- **Gosec security violations**: G115 integer overflow, G301/G304/G306 file permissions
- **JSON output inconsistencies**: `detection_method` vs `detection_methods`
- **Double-counting**: Fixed in `TotalDuplicateLines`, added unique duplicate lines metric
- **`SortByTotalTokens` bug**: Incorrect sorting in `printer/sorter.go` and `printer/text.go`

## [0.0.1] - Initial Fork

### Added

- Fork from original `dupl` project
- Go AST-based structural clone detection using suffix tree algorithm (Ukkonen's)
- XXH3 streaming hash-based detection (~20x faster than SHA-256)
- Basic CLI with threshold configuration
- Text and HTML output formats
- Vendor directory exclusion
- CGO-free builds: Pure Go implementation

---

[Unreleased]: https://github.com/LarsArtmann/art-dupl/compare/v0.8.0...HEAD
[0.8.0]: https://github.com/LarsArtmann/art-dupl/compare/v0.7.2...v0.8.0
[0.7.2]: https://github.com/LarsArtmann/art-dupl/compare/v0.7.1...v0.7.2
[0.7.1]: https://github.com/LarsArtmann/art-dupl/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/LarsArtmann/art-dupl/compare/v0.6.2...v0.7.0
[0.6.2]: https://github.com/LarsArtmann/art-dupl/compare/v0.6.1...v0.6.2
[0.6.1]: https://github.com/LarsArtmann/art-dupl/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/LarsArtmann/art-dupl/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/LarsArtmann/art-dupl/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/LarsArtmann/art-dupl/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/LarsArtmann/art-dupl/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/LarsArtmann/art-dupl/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/LarsArtmann/art-dupl/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/LarsArtmann/art-dupl/releases/tag/v0.1.0
[0.0.1]: https://github.com/LarsArtmann/art-dupl/releases/tag/v0.0.1
