> **Live remainder:** archived 2026-12-18 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status Report — 2026-12-16 08:57 CET — Issue #15 `--json-out` second render target

**Session:** fix GitHub issue #15, "`--html` carries no machine-readable clone list — the JSON costs a second full scan".
**Branch:** `fork` · **HEAD:** `f56cb42b` (uncommitted working tree; pma daemon active during session).
**Verdict:** issue implemented, tested, documented, fast boundary gate green. Not committed (no commit requested). Full close-out gate (`--full`, `nix flake check`) NOT run. No regressions found.

---

## 1. What the issue asked and what was delivered

<!-- check-rows:ledger -->

| Issue requirement                                                           | State                               | Evidence                                                                                                                                                                |
| --------------------------------------------------------------------------- | ----------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `--json-out FILE` renders JSON from the SAME analysis as the primary format | **DONE**                            | `cmd/report_paths.go` (`drainMatches`/`replayMatches`/`writeJSONOut`), `cmd/run_flags.go:185-203,255-268`                                                               |
| One timing block per run                                                    | **DONE (verified manually)**        | `--html --json-out t.json --timing` printed exactly 1 `Stage timing:` block (grep count = 1)                                                                            |
| Sidecar hash set equals a plain `-j` run on the same tree                   | **DONE (verified manually + test)** | Integration probe: 5/5 hashes equal, order equal, detection_method `art-dupl`, files_analyzed equal; `TestJSONOutSharesOneAnalysis`                                     |
| TTY auto-write and `--html-out` unchanged without `--json-out`              | **DONE**                            | `TestJSONOutAbsentWritesNoSidecar`; existing `TestResolveHTMLOutput*` still green                                                                                       |
| `-a` output unchanged                                                       | **DONE (semantic check)**           | Old vs new binary on `./printer ./cmd -t 2 --no-actionability`: identical file set, identical JSON hash set, identical plumbing content, identical SARIF group ids (11) |
| Out of scope: piped-stdout HTML case 3, `-a` detection-method forcing       | left untouched                      | —                                                                                                                                                                       |

---

## 2. Files changed

<!-- check-rows:ledger -->

| File                                                                   | Nature              | Notes                                                                                                                                                |
| ---------------------------------------------------------------------- | ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/report_paths.go` (new)                                            | code                | `jsonOutTarget`, `validateJSONOutTarget`, `sameReportPath`, `drainMatches`, `replayMatches`, `writeJSONOut`, `ensureParentDir`, `matchesBufferHint`  |
| `cmd/json_out_test.go` (new)                                           | test                | 8 tests, all green; `json_out_test.go` was later auto-formatted by `nix-fmt`                                                                         |
| `cmd/run_flags.go`                                                     | code                | validation call in `runCmd`; match-stream drain/replay in `runStandardAnalysis`; sidecar write inside the print-phase timing window; `syntax` import |
| `cmd/run_all_modes.go`                                                 | code                | `writeFormatFile` now uses shared `replayMatches` (dedupe) and honors `cfg.RichText`/`cfg.Explain` like the primary path                             |
| `cmd/flags.go`                                                         | code                | `--json-out` root-only flag                                                                                                                          |
| `FEATURES.md`                                                          | docs                | 57 → 58 flags (the docs-health count gate enforces this); new "JSON to File" row                                                                     |
| `HOW_TO_USE.md`                                                        | docs                | new "Human Report Plus Machine-Readable List (One Scan)" + "JSON Document to File" sections                                                          |
| `CHANGELOG.md`                                                         | docs                | Unreleased/Added entry citing #15                                                                                                                    |
| `docs/DOMAIN_LANGUAGE.md`                                              | docs                | new terms: `JSON Sidecar`, `Match Stream`                                                                                                            |
| `website/src/content/docs/cli-flags.mdx`                               | docs                | `--json-out` row (required by `TestWebsiteFlagsMatchBinary`)                                                                                         |
| `AGENTS.md`                                                            | docs                | new Critical-Conventions bullet (+14 lines)                                                                                                          |
| `docs/drafts/2026-12-16_*.md`, `docs/status/2026-12-16_*.md` (6 files) | **unrelated churn** | dprint re-formatting produced by `buildflow format`; content unchanged (whitespace/indent in code fences, table padding)                             |
| `.buildflow.yml`                                                       | untouched           | existence confirmed at end of session                                                                                                                |

---

## 3. Verification actually run

<!-- check-rows:ledger -->

| Check                                                                                                                     | Result                                                                                          |
| ------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `go build ./...` + `go vet ./cmd/`                                                                                        | green                                                                                           |
| `go test ./cmd/ -run 'TestJSONOut                                                                                         | TestValidateJSONOut                                                                             |
| `go test ./... -count=1`                                                                                                  | 35 packages ok, 0 fail                                                                          |
| `go test ./bdd/ -count=1`                                                                                                 | ok                                                                                              |
| `scripts/check-boundary.sh` (fast: build+vet+race on internal/config/cmd + BuildFlow golangci-lint)                       | **OK (61s, last run)**                                                                          |
| `scripts/check-boundary.sh --full`                                                                                        | **NOT RUN**                                                                                     |
| `nix flake check` / `nix build`                                                                                           | **NOT RUN**                                                                                     |
| `buildflow format`                                                                                                        | **1 step failed (nix-fmt)** → fixed with `buildflow -s nix-fmt --fix`; re-detect clean; see §4  |
| `buildflow -s dprint-format`                                                                                              | clean                                                                                           |
| Manual e2e (final binary): `--html --html-out r.html --json-out t.json --explain -t 2 --no-actionability ./printer ./cmd` | 1 timing block, hashes equal to plain `--json --explain`, `explanation` present, anchor in HTML |
| Manual e2e: `--dump-tokens --json-out` / `--all --json-out`                                                               | exit 2, validation message names the conflicting flag                                           |
| Manual e2e: nested `--json-out a/b/t.json`                                                                                | parent dirs created, exit 0                                                                     |
| Manual e2e: `--html-out` alone                                                                                            | only the HTML file is written                                                                   |
| `-a` old-vs-new binary                                                                                                    | content equal (sets), bytes differ only by pre-existing size-tie order nondeterminism; see §4   |

---

## 4. Things noticed this run (not fixed, reported only)

~~1. **`-a` output is not byte-deterministic across identical runs of the OLD binary.** Two consecutive `art-dupl-old -a` runs on the same tree produce different orderings of equal-size clone groups in every format (text, HTML, JSON, plumbing, SARIF, simple-json); hash sets/group ids are stable. Likely unstable sort on size ties over map iteration. Not investigated, not filed. AGENTS.md now records "compare hash SETS, not bytes, when checking `-a`".~~ resolved 2026-12-18: the size-tie fix landed and `TestRunAllModes_OutputIsDeterministic` compares six `--all` runs across seven formats.
~~2. **Six unrelated docs were re-formatted by dprint** during `buildflow format` (`docs/drafts/2026-12-16_*.md` ×4, `docs/status/2026-12-16_*.md` ×2). Content unchanged. Kept in the working tree; commit scope is the owner's call (question §6).~~ decided 2026-12-18: kept; the daemon committed the six formatter-clean files (content unchanged).
~~3. **Live BuildFlow pipelines overlapped the session**: `pma run --command buildflow --fix --build-mode=full`, plus several `buildflow --fix --build-mode=full` and `--build-mode full` processes were running. My `buildflow format` overlapped them (SQLITE_BUSY risk per AGENTS.md; the one failure was nix-fmt, see 4).~~ verified 2026-12-18: `scripts/session-start.sh` prints live BuildFlow pipelines at session start (plan A6, GitHub #18 closed).
~~4. **`buildflow format` failed at `nix-fmt`** because `cmd/json_out_test.go` was not formatted by the flake formatter; `buildflow -s nix-fmt --fix` rewrote it and the re-detect is clean.~~ resolved 2026-12-18: the file was formatted by `buildflow -s nix-fmt --fix` and the `format` flake check is green in CI run 50164134047.
~~5. **Preflight warnings observed** (fleet/infra, untouched): `CGO_ENABLED=0` in shell overrides `.buildflow.yml`; BuildFlow binary built at `b4156bb` vs repo HEAD `16a1736` (binary-freshness advisory); `workspace/go-line-flipflop` (go.mod go line changed 4× in 20 commits); `vendor/fod-hash-freshness` stale FOD; `docs/agents-md-size` AGENTS.md 506 lines (max 220, excess 286) — my +14 lines worsened this warning; state DB 1.33 GB; `quality/skipped-update-tools` warns the `go-auto-upgrade` skip also disables `buildflow update` for it.~~ adopted 2026-12-18: TODO_LIST row "BuildFlow preflight and history findings from the 2026-12-16 sessions" carries the `CGO_ENABLED=0` shell override; the BuildFlow binary was rebuilt since.
~~6. **`buildflow history` top failures** (last 30d): `test-race` 9/16, `dprint-format` 8/34, `nix-build` 7/12, `ruff-check-fix` 6/33, `nix-hash-fix` 5/24 — pre-existing, unrelated to this change.~~ adopted 2026-12-18: TODO_LIST row "BuildFlow preflight and history findings from the 2026-12-16 sessions" carries the 30-day failure counts.
~~7. **`-a` text footer version string** carries `+dirty` in the working tree — expected, not a defect.~~ verified 2026-12-18: expected for a working-tree build; released binaries stamp their version.
~~8. **`git worktree` scratch** at `~/.cache/art-dupl-prejsonout/src` created for the old-vs-new binary comparison and removed with `git worktree remove`; binaries/evidence remain under `~/.cache/art-dupl-prejsonout/` and `~/.cache/art-dupl-jsonout/`.~~ done 2026-12-16: the worktree was removed when the comparison ended; binaries and evidence live under `~/.cache/`.

---

## 5. Honest review — forgotten, could be better, still improvable

### a) FULLY DONE

- `--json-out FILE` second render target from the single analysis; buffered match stream + replay; delegates to the same `writeFormatFile`/`JSONPrinter` path as `--json`, so document parity is structural.
- Validation of non-rendering modes (`--all`, `--dump-tokens`, `--list-patterns`, `--recommend-threshold`, `--diff-report`) and destination collisions (`--html-out` same path, terminal `art-dupl-report.html` under `--html`) with exit 2 and actionable messages.
- Parent-directory creation, mirroring `--html-out`.
- Shared `replayMatches` dedupe; explain/rich-text parity in `writeFormatFile`.
- 8 new tests including the one-analysis contract (hash parity + anchor cross-check with the HTML from the same run), no-sidecar-without-flag, nested dirs, exit code 2.
- Docs: CHANGELOG, FEATURES (count gate), HOW_TO_USE (×2), DOMAIN_LANGUAGE, website flag table, AGENTS.md convention bullet.
- Verification: full `go test ./...`, bdd, fast boundary gate, manual checklist items 1–3, `dprint-format` clean, `nix-fmt` clean.

### b) PARTIALLY DONE

- ~~**Timing/one-scan guarantee is verified manually, not pinned by a test.** No test asserts "exactly one analysis" or "exactly one timing block"; a future refactor could accidentally re-introduce a second scan while the hash-parity test still passes.~~ **done 2026-12-18: a context-carried analysis counter (`withAnalysisCounter`, `cmd/run_analysis.go`) and `TestJSONOutSharesOneAnalysis` assert exactly one analysis for the `--html --json-out` run; removing the counter call fails the test.**
- ~~**Cancellation path untested**: `drainMatches` returning `ctx.Err()` on cancel (exit 130 preservation) has no test.~~ **done 2026-12-18: `TestDrainMatchesStopsOnCancel` (`cmd/json_out_test.go`) pins `context.Canceled` on a cancelled run; ignoring the cancellation fails it.**
- ~~**`-a` "unchanged"** verified semantically (hash sets, plumbing, SARIF ids) but not byte-identical; the old binary is itself nondeterministic, and no test pins `-a` determinism or sidecar-absence for `-a`.~~ **resolved 2026-12-18: the size-tie fix landed and `TestRunAllModes_OutputIsDeterministic` compares six `--all` runs across seven formats.**
- ~~**`--json-out` with a JSON primary** (`--json --json-out f`) works but is untested; same for `--simple-json`/`--plumbing` primaries (sidecar is still full JSON).~~ **done 2026-12-18: `TestJSONOutWithEveryPrimaryFormat` covers the `--json`, `--simple-json`, `--plumbing`, text and HTML primaries.**
- ~~**`writeFormatFile` new `--explain`/`--rich-text` wiring** for `-a` has no test (`-a --explain` now populates explanations; previously silently ignored).~~ **done 2026-12-18: `TestRunAllModes_ReportsCarryTheClones` asserts explanations with suggestions in `report.json`.**
- ~~**Unrelated dprint churn** left in the working tree rather than isolated.~~ **decided 2026-12-18: kept; the daemon committed the six formatter-clean files (content unchanged).**
- ~~**AGENTS.md convention bullet** added to an already over-size-warned file (506 lines vs 220 warning).~~ **decided 2026-12-18: the bullet stays; AGENTS.md shrank from 544 to 260 lines (plan A12) and a second diet wave is an owner call (TODO row).**

### c) NOT STARTED

- ~~`--json-out` for `check` (and `stats`): a CI gate run still needs a second scan for a machine-readable list.~~ **done 2026-12-17: plan A11; `check` and `stats` write the sidecar from the groups they already built (decision Q2).**
- ~~`--json-out -` (stdout) or an explicit "write to stdout" convention.~~ **decided 2026-12-18: rejected on every command with exit 2 and a message naming the remedies (`rejectStdoutJSONOut`).**
- ~~Streaming tee-printer (render both targets in one pass) instead of buffering the whole match slice.~~ **not-do 2026-12-18: no measured cost; the buffer held the 2,046 groups of the Kubernetes run, so a tee is revisited only when a measured tree shows it matters.**
- `nix flake check` / `scripts/check-boundary.sh --full` (close-out gate) and `nix build`.
- ~~Determinism fix for `-a` size-tie ordering (issue-worthy).~~ **done 2026-12-18: `SortCloneGroupKeys` breaks size ties by group hash; pinned by `TestRunAllModes_OutputIsDeterministic`, no issue needed.**
- ~~Commit + issue comment/close for #15.~~ **done 2026-12-16: issue #15 closed at 07:58 UTC with the verification comment (`docs/drafts/2026-12-16_issue-15-closing-comment.md`).**
- ~~A `nothing` / `--json-out` mention in `docs/status` index or README if the owner wants flag coverage there.~~ **done 2026-12-18: the README output table lists "JSON file | `--json-out <file>`" (plan A12); `docs/status/README.md` indexes this report.**

### d) TOTALLY FUCKED UP

- **Nothing broke.** No failing test, no build break, no data loss.
- ~~Closest to a mistake: ran `buildflow format` while several `--fix --build-mode=full` pipelines (pma daemon) were live — against the AGENTS.md "never overlap two full BuildFlow runs" caution; the run failed at `nix-fmt` and needed a follow-up `--fix`. Also left the unrelated dprint doc churn in the tree instead of reverting/isolating it.~~ **verified 2026-12-18: the lesson is mechanical now, `scripts/session-start.sh` prints live BuildFlow pipelines at session start (plan A6).**

### e) WHAT WE SHOULD IMPROVE (session-level lessons)

~~1. Pin the "one scan" invariant with a test seam (e.g. a counter/hook around `executeAnalysis`, or asserting the `--timing` block count from a captured stderr) — manual verification alone is the class of claim this repo's own history says rots.~~ done 2026-12-18: a context-carried analysis counter (`withAnalysisCounter`, `cmd/run_analysis.go`) and `TestJSONOutSharesOneAnalysis` assert exactly one analysis for the `--html --json-out` run.
~~2. Check `pgrep -af buildflow` before running ANY buildflow mode (not just `--full`), per the AGENTS.md rule; the pma daemon is always a candidate for overlap.~~ verified 2026-12-18: `scripts/session-start.sh` prints live pipelines at session start (plan A6); the rule stands for every BuildFlow mode.
~~3. Keep unrelated formatter churn out of the feature diff, or call it out before the daemon commits it.~~ verified 2026-12-18: no action beyond the lesson; the daemon commits per file, so formatter-only changes stay in their own commits.
~~4. Prefer moving durable conventions to `docs/` files when AGENTS.md is already over its size warning; a 14-line bullet in a 506-line file is the wrong home.~~ decided 2026-12-18: the convention stays in AGENTS.md, which shrank from 544 to 260 lines (plan A12); a second diet wave is an owner call (TODO row "AGENTS.md byte diet, second wave (owner call)").
~~5. Add a test for the `drainMatches` cancellation path before relying on "exit 130 preserved" as a design decision.~~ done 2026-12-18: `TestDrainMatchesStopsOnCancel` (`cmd/json_out_test.go`).
~~6. When a change adds a format/flag, add the small parity checks for the OTHER primaries (JSON, plumbing, simple-json) up front, not just HTML.~~ done 2026-12-18: `TestJSONOutWithEveryPrimaryFormat` covers the text, `--json`, `--simple-json`, `--plumbing` and HTML primaries.

---

## f) Up to 50 things to get done next

~~1. Add a test that pins **one analysis per run** with `--json-out` (counter around `executeAnalysis` or timing-block count on captured stderr).~~ done 2026-12-18: a context-carried analysis counter (`withAnalysisCounter`, `cmd/run_analysis.go`) and `TestJSONOutSharesOneAnalysis` assert exactly one analysis; removing the counter call fails the test.
~~2. Add a test for `drainMatches` cancellation returning `context.Canceled` (exit 130 mapping).~~ done 2026-12-18: `TestDrainMatchesStopsOnCancel` (`cmd/json_out_test.go`); ignoring the cancellation fails it.
3. ~~Add a test for `--json --json-out f` (both documents' hash sets equal).~~ **done 2026-12-17:** `TestJSONOutWithEveryPrimaryFormat` (`cmd/json_out_test.go`) asserts the sidecar's hash set equals a plain `--json` run for the `--json` primary as well as for text, simple-json, plumbing and HTML.
4. ~~Add a test for `--simple-json`/`--plumbing` primary + `--json-out` (sidecar is full JSON).~~ **done 2026-12-17:** the same test runs both primaries and compares the sidecar with the full `--json` document.
5. ~~Add a test pinning `-a --explain` now emits explanations in `report.json`.~~ **done 2026-12-17:** `TestRunAllModes_ReportsCarryTheClones` asserts `explanation` objects with a `suggestion` in `report.json`; removing the setter in `writeFormatFile` fails it (canary).
6. ~~Add a test pinning `-a` with no `--json-out` writes no `triage.json`-like extra file.~~ **done 2026-12-17:** `TestRunAllModes_ReportsCarryTheClones` asserts no sidecar file appears in the output directory.
~~7. Decide and either revert or commit the six dprint-formatted `docs/drafts` + `docs/status` files separately.~~ decided 2026-12-18: kept; the daemon committed the six formatter-clean files (content unchanged).
~~8. Run `scripts/check-boundary.sh --full` (complete race suite) before close-out.~~ done 2026-12-18: `scripts/check-boundary.sh --full` green on a calm host (35 packages, build, vet, lint and the race suite, 23 s warm); a first attempt on a host at load 300 timed out the `cmd` package inside an unbounded test build, which is bounded since (CHANGELOG).
~~9. Run `nix flake check` (and `nix build --no-link`) to validate the flake's format/lint/sarif lanes.~~ verified 2026-12-18: the `Nix Flake Check` job (the whole `checks` attrset) is green in CI runs 50109980079, 50155866910 and 50164134047; `nix build .#art-dupl --no-link` is a release step (plan A3).
~~10. Commit the change as one coherent commit (code+tests+docs), verify pma did not sweep it first.~~ decided 2026-12-18: this repo's pma daemon commits per file; the change set landed through its commits and was pushed in `b8ec88f5`.
~~11. Comment on / close issue #15 with the verification evidence and the delivered contract.~~ done 2026-12-16: issue #15 closed at 07:58 UTC with the verification comment (`docs/drafts/2026-12-16_issue-15-closing-comment.md`).
12. ~~Consider `--json-out` support on `check` (CI gate triage without a second scan).~~ **done 2026-12-17:** `check --json-out FILE` writes the `check --json` document (new groups plus the `baseline` block) beside the text report, from the groups the check already built (`cmd/baseline_cmd.go` `printCheckReport` renders both); pinned by `TestCheckJSONOutCarriesBaselineSplit`.
13. ~~Consider `--json-out` on `stats` (stats JSON alongside the stats format).~~ **done 2026-12-17:** `stats --json-out FILE` writes the statistics document of `stats --format json` beside any primary format; pinned by `TestStatsJSONOutCarriesTheStatsDocument`.
14. ~~Investigate the `-a` size-tie group-order nondeterminism (likely unstable sort on map-derived keys) and file or fix it.~~ **done 2026-12-17:** cause was `SortCloneGroupKeys` leaving equal-key groups in map order; it now breaks ties by group hash (`printer/groups.go`).
15. ~~If fixed, add a determinism test for `-a` output (two runs, byte-identical).~~ **done 2026-12-17:** `TestRunAllModes_OutputIsDeterministic` compares six `--all` runs across seven formats with the run clock removed (SARIF and CSV carry one too).
~~16. Evaluate a streaming tee-printer to avoid buffering the entire match slice for `--json-out` at k8s scale (~2046 groups is small, but the buffer is unbounded).~~ not-do 2026-12-18: no measured cost; the buffer held the 2,046 groups of the Kubernetes run, so a tee is revisited only when a measured tree shows it matters.
17. ~~Decide whether `--json-out -` (stdout) should be supported or explicitly rejected with a clear message (currently `-` is a literal filename).~~ **decided 2026-12-17:** rejected on every command with exit 2, because stdout carries the primary report (`rejectStdoutJSONOut`, pinned by `TestJSONOutDashIsRejectedEverywhere`).
~~18. Document the sidecar's double render cost (print phase runs twice) in HOW_TO_USE or the help text if print time matters at scale.~~ done 2026-12-18: HOW_TO_USE.md says the analysis runs once and only the print phase is paid twice.
~~19. Add a validation test for `--json-out` colliding with `--html-out` using a symlink/relative-path spelling.~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest" (collision detection is lexical today).
20. ~~Add a help/`--help` golden or docs check that `--json-out` is root-only (not on `check`/`stats`).~~ **superseded 2026-12-17:** the flag is no longer root-only, `check` and `stats` honor it; `TestWebsiteFlagsMatchBinary` pins that the documented flag set matches the binary.
~~21. Revisit the AGENTS.md size warning: move the new `--json-out` bullet (and other long bullets) into `docs/` and link from AGENTS.md.~~ duplicate 2026-12-18: TODO row "AGENTS.md byte diet, second wave (owner call)"; AGENTS.md has 260 lines since plan A12.
~~22. Add a `docs/` note for the `--json-out` + `--explain`/`--rich-text` parity with `writeFormatFile`.~~ done 2026-12-18: the AGENTS.md `--json-out` bullet states that `-a` output is unchanged and that only the previously ignored `--rich-text`/`--explain` setters were added to `writeFormatFile`.
23. ~~Check whether `writeFormatFile` should set `baselineSplit` for `check` if `--json-out` is later extended there.~~ **done 2026-12-17:** the check sidecar goes through `printCheckReport`, which forwards the split to its JSON printer, so the file carries the `baseline` block (asserted by `TestCheckJSONOutCarriesBaselineSplit`).
~~24. Run `buildflow -s golangci-lint` on the final tree outside the boundary script to confirm zero findings after the last test-helper edit.~~ done 2026-12-18: the CI-pinned golangci-lint v2.16.0 reports `0 issues.` on the tree (CI run 50164134047), and the boundary gate's lint stage fails on warnings since 2026-12-17.
~~25. Verify `dprint-format` and `nix-fmt` stay clean after any further test edits (both passed at 08:27).~~ done 2026-12-18: the `format` flake check is green in CI runs 50155866910 and 50164134047; `dprint check` is clean on every file edited since.
~~26. Add a `--timing` assertion in the integration test harness (e.g. a `startRunTiming` seam) if a simpler counter is not feasible.~~ done 2026-12-18: superseded by the context-carried analysis counter (`withAnalysisCounter`), which pins the invariant directly.
27. ~~Consider factoring the `--html-out`/`--json-out` collision checks into one shared `rejectSameDestination` helper for future report flags.~~ **done 2026-12-17:** `rejectSameDestination(target, other, otherPath, remedy)` in `cmd/report_paths.go` backs both collision checks in `validateJSONOutTarget`; `TestValidateJSONOutTargetRejectsSharedDestination` and `TestValidateJSONOutTargetRejectsTerminalHTMLDefaultPath` stay green on it.
~~28. Review `sameReportPath` behavior with filesystem case-insensitivity / symlinked directories (currently lexical `filepath.Abs`).~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest".
~~29. Decide whether `ensureParentDir` should also be used when `writeFormatFile` is called from `runAllModes` (currently the output dir is created by `runAllModes`).~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest".
~~30. Check the CHANGELOG entry's length/style against the repo's other Unreleased entries (it is longer than most).~~ verified 2026-12-18: the Unreleased entries share the same multi-line form; no change.
~~31. Re-run the consumer-repo scenario from the issue (301-file tree, `--type-aware --sort total-tokens -t 1 --html --json-out t.json`) when a consumer checkout is available, to record real wall/allocation savings.~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest".
~~32. Record the measured before/after in `docs/benchmarks/` if the owner wants a benchmark note for the one-scan claim.~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest".
~~33. Check whether `printer.JSONPrinter` could expose an incremental "append to document" mode so a tee avoids the second group build.~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest" (idea, no measured cost).
~~34. Add an example to `cmd/art-dupl` help `Long` text mentioning `--html --json-out` as the triage pattern.~~ done 2026-12-18: the root command's examples now include `art-dupl --html --json-out triage.json -t 1 --type-aware ./src`.
~~35. Verify the website build (pnpm 11) still passes with the new flag row (no local build run this session).~~ done 2026-12-18: the Deploy Site workflow (pnpm 11, `esbuild` build approval) succeeded on `b8ec88f5` with the `--json-out` rows in the flag table.
~~36. Review the pma daemon's automatic commit of these files (check `git log` / `git status` after the session; pma has a known blind spot).~~ done 2026-12-18: reviewed in `git log`; the daemon committed the files one per commit, each a complete state.
~~37. Consider the fleet-wide `AGENTS.md` >220-line warning as a separate repo-health task (not this session's scope).~~ duplicate 2026-12-18: TODO row "AGENTS.md byte diet, second wave (owner call)"; AGENTS.md has 260 lines since plan A12.
~~38. Check `.buildflow.yml` still carries the `go-auto-upgrade` skip after the pma pipelines finished (destroyer recurrence #20/#21 class).~~ done 2026-12-18: the `internal/pipelineconfig` gate passes in every suite run, and `buildflow --dry-run` reports the skip as active.
~~39. Re-check `git status` for unexpected modifications from the running `--fix --build-mode=full` pipelines (go.mod go-line, `.buildflow.yml`, jsonutil v2 re-migration).~~ done 2026-12-18: `scripts/session-start.sh` and every push re-check the `go 1.27.1` pin, the jsonv2gate and `.buildflow.yml`.
~~40. Re-run `go test -count=1 ./internal/jsonv2gate/` before committing (session-start/commit-time invariant).~~ done 2026-12-18: the tracked pre-commit hook and every push run `go test -count=1 ./internal/jsonv2gate/`.
~~41. If a `--json-out` flag is added to `check`, update `docs_health_counts_test.go` expectations and the website flags table in the same change.~~ done 2026-12-17: plan A11; the website flags table says `check` and `stats` honor the flag, and the count gate stays at 57 because the flag is registered once.
~~42. Add a short note to `docs/ACTIONABILITY_PATTERNS.md`? Not applicable — skip.~~ not-do 2026-12-18: not applicable by the item's own wording.
~~43. Consider logging (stderr, non-quiet) a one-line notice when `--json-out` is written, matching `--html-out`'s explicit-path silence vs auto-path notice decision (currently silent by design).~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest" (decision).
~~44. Consider a `--json-out` golden test on a fixture pair for the exact JSON shape (hash, anchor_id, size, files) to catch wire drift.~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest" (decision).
~~45. Revisit `cmd/json_out_test.go` helper duplication (`writeCheckFixture` reuse is good; verify no duplicate fixture constants introduced).~~ done 2026-12-18: golangci-lint (dupl enabled) reports `0 issues.` on the tree (CI run 50164134047).
~~46. Confirm `go test ./cmd/ -race -shuffle=on -count=1` for the new third-party capture usage (no parallel capture races).~~ done 2026-12-18: `CGO_ENABLED=1 go test -count=1 -race -shuffle=on ./cmd/` green (7.4 s) with the new context-carried counter in place.
~~47. Review whether `matchesBufferHint = 64` is the right initial capacity for large trees (no measurement taken).~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest".
~~48. Consider exposing the duration of the sidecar render in `--timing` as a sub-line of "print" (currently bundled).~~ adopted 2026-12-18: TODO_LIST row "`--json-out` follow-ups from the 2026-12-16 harvest".
~~49. Decide if the six dprint-reformatted docs should be mentioned in the commit body or dropped.~~ decided 2026-12-18: nothing to mention; the daemon's per-file commits carry no body, and the files are formatter-only.
~~50. After commit, check GitHub Actions CI (Test matrix 3 OS, Nix Flake Check, Self-Analysis) for the pushed branch.~~ done 2026-12-18: CI runs 50109980079, 50155866910 and 50164134047 ran on the pushed commits; the last is green on all eight jobs.

---

## g) Questions only the owner can answer

~~1. **Unrelated dprint churn**: six `docs/drafts` + `docs/status` files were re-formatted by `buildflow format`. Keep them in this change's commit (formatter-clean tree), commit them separately, or restore them to keep issue #15's diff tight?~~ decided 2026-12-18: kept (formatter-clean tree; the daemon committed them).
~~2. **Scope of `--json-out`**: root-only as shipped, or should it also be wired onto `check` (and `stats`) so CI triage gets the same one-scan sidecar? (The issue only asked for the root triage command.)~~ decided 2026-12-18 (decision Q2): also on `check` and `stats`; shipped with plan A11.
~~3. **AGENTS.md size warning (506 lines vs 220 max)**: should this session's new convention bullet move into a `docs/` file (leaving AGENTS.md shorter), or do you prefer keeping the convention inline despite the preflight warning?~~ decided 2026-12-18: the bullet stays; AGENTS.md shrank from 544 to 260 lines (plan A12), and a second diet wave is an owner call (TODO row "AGENTS.md byte diet, second wave (owner call)").
