# Plan: every update LarsArtmann/art-dupl needs (2026-12-17)

**Date:** 2026-12-17 00:09 CET
**Repo pin:** `d305ed76` on `fork` (1 ahead of `origin/fork` when planning started). Latest release `v0.10.0` is 64 commits behind HEAD.
**Inputs:** GitHub issues #15 (closed today) and #16–#20 (open), gogenfilter#104 (shipped upstream as v3.8.0, not adopted here yet), `TODO_LIST.md`, `ROADMAP.md`, `FEATURES.md`, the three most recent status reports, CI/dependency/hook facts.

## Scope line — what this plan verified, and what it did not

**Verified by command in the planning session:** branch state (`git status -sb`, `git rev-list`), issue states (`gh issue list/view`), `core.hooksPath` unset, jsonv2gate green (`go test -count=1 ./internal/jsonv2gate/`), two live BuildFlow pipelines (`pgrep`), the red CI run and its cause (`gh run view 49755260806 --log-failed`: five `gosec G602` findings), the CHANGELOG gap (`grep`: no entry for the type-aware panic fix), `date`.

**Delegated to four read-only subagents and not re-read by me:** the backlog digest (TODO_LIST 39 open rows, ROADMAP ideas, FEATURES non-DONE rows), the open items of the three most recent status reports, the infra/CI/dependency/release facts (CI history, `go list -m -u all`, upstream drift, nix, hooks, website), and the #15 / gogenfilter#104 touch points. Their numbers are quoted below with the source named; a number that decides a task should be re-checked when that task starts.

**Not verified:** whether each G602 site is a real bounds bug or a provably safe index (read at execution, A1.2); the dated-live-report count that the cadence gate computes (`docs-gates cadence .`, A14.0); whether gogenfilter `master` equals the `v3.8.0` tag commit; the size of most "rest" tasks (estimated, not measured).

## 1. Facts the ranking rests on

| #   | Fact                                                                                                                                                                                                                                                                       | Evidence                                                                               | Source                                 |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------- |
| F1  | **CI is red on `fork`**: the `CI` workflow fails in `Nix Flake Check`, `art-dupl-lint.drv`, with five `gosec G602 slice index out of range` findings: `pkg/artdupl/detector_conversion.go:70,108,110,115`, `printer/diff.go:273`                                           | run `49755260806`, 2026-12-16; sandbox golangci-lint 2.16.0                            | personally verified                    |
| F2  | `[Unreleased]` holds one entry (`--json-out`, #15). The type-aware SIGSEGV fix on packageless files and the go-line pin restore from the 2026-12-16 02:54 session have **no CHANGELOG entry**                                                                              | `grep -i 'packageless\|SIGSEGV' CHANGELOG.md` → 0 hits; Unreleased section is 13 lines | personally verified                    |
| F3  | gogenfilter **v3.8.0 is tagged** with the #104 fix: `FilterDeepcopy` matches marker-less `deepcopy.go` by content signature, new `FilterSwaggerDoc`. **Consumers that enumerate generators explicitly must opt in**                                                        | gogenfilter CHANGELOG `[v3.8.0] — 2026-12-16`; `git ls-remote --tags`                  | touch-point read                       |
| F4  | art-dupl pins gogenfilter v3.7.0 (`go.mod:83`, `flake.nix:15`) and `setupFilter` enables exactly six categories (`cmd/run_analysis.go:336-343`), so a plain version bump changes nothing for CLI users                                                                     | source read                                                                            | touch-point read                       |
| F5  | 11 direct dependencies have updates: gogenfilter, templ v0.3.1070→v0.3.1118, lipgloss/v2 v2.0.6→v2.1.1, ginkgo, gomega, go-diff, pflag, xxh3 v1.1.0→v1.2.1, x/sync, x/tools; `fang v1` is deprecated (v1.0.1 is the last release)                                          | `go list -m -u all`                                                                    | infra read                             |
| F6  | `core.hooksPath` is unset at every level: git runs the untracked BuildFlow `.git/hooks/pre-commit`, and the tracked `.githooks/pre-commit` (the jsonv2 recurrence blocker) never executes. The tracked hook's header still claims a global hooksPath                       | `git config --list --show-origin` → no match                                           | infra read + my own `git config --get` |
| F7  | `docs/status/` holds 48 top-level files (561 archived); the README "Recent Reports" table lists 7 and omits everything after 2026-11-06                                                                                                                                    | `ls docs/status/*.md \| wc -l` → 48                                                    | infra read + status read               |
| F8  | Living docs carry stale claims: FEATURES header says v0.9.0 (v0.10.0 shipped 2026-11-23), a truncated table row at `FEATURES.md:208`, provider row lacks `DetectV2`, TODO_LIST/ROADMAP stamps predate their content, README's output table lacks `--json-out`/`--html-out` | backlog digest §E, touch-point read                                                    | delegated                              |
| F9  | Two cadences are overdue since 2026-12-14: the monthly self-scan and the monthly docs-health pass                                                                                                                                                                          | `AGENTS.md` cadence notes; TODO_LIST rows 50 and 127                                   | delegated                              |
| F10 | 39 open actionable TODO rows, of which 14 wait on an owner decision; 7 parked; 5 deferred by design                                                                                                                                                                        | TODO_LIST digest                                                                       | delegated                              |
| F11 | Release pipeline fix never exercised: the only `Release` run (v0.10.0) failed on the nix pipe; `skip_upload: true` landed afterwards                                                                                                                                       | run `45355769903`; `.goreleaser.yaml:171-183`                                          | infra read                             |
| F12 | Latent defects without tests: `-a` never asserts `report.csv`/SARIF (issue #15's probe saw a 0-byte CSV); `-a` size-tie ordering is nondeterministic; `--json-out` is root-only                                                                                            | `cmd/cmd_integration_test.go:299-326`; json-out report items 12–15                     | touch-point read                       |
| F13 | No upstream drift: `fork` is 2792 ahead and 0 behind `upstream/master`                                                                                                                                                                                                     | `git rev-list --left-right --count`                                                    | infra read                             |
| F14 | Kubernetes-scale run (HEAD `b63bb470`): 2h53m56s wall, type-load 2h7m13s (74%), 41 `go.mod` roots loaded one after another, 67 marker-less generated files                                                                                                                 | `docs/status/2026-12-16_02-56_kubernetes-combined-mode-first-run.md`                   | previous session, measured             |

## 2. Errata — backlog claims that are stale (pareto Step 0)

Read this before trusting `TODO_LIST.md` or `FEATURES.md`; A12 fixes the files.

1. `TODO_LIST.md` row id **"#15"** is the old fleet-audit numbering (filepath.Separator matching), not GitHub #15. GitHub #15 (`--json-out`) is done and closed.
2. `TODO_LIST.md:3` says "Last Updated 2026-11-23" while nine rows are dated 2026-11-24; `:50` and `:127` pin a 2026-12-14 cadence that has lapsed.
3. `FEATURES.md:3-4` claims v0.9.0 is the latest release; `:208` is a truncated table row; `:40` describes only v1 `Detect`.
4. `AGENTS.md` says 15 live reports after the 2026-12-13 archive wave; the directory holds 48 top-level files. The cadence gate counts only DATED reports, so the true number is between the two and must be measured (A14.0).
5. My own 2026-12-16 report overstated two things, already corrected in its errata: the `print` timing row is search wait plus formatting (not print cost), and the marker-less k8s file count is 67 (not ~300).
6. `TODO_LIST.md:133` (a struck row) still carries unstruck residual scope ("check every other LarsArtmann repo on Go 1.27 for the json/v2 class") that no open row owns; same pattern at `:118` and `:143`. A12.3 gives them rows.
7. Not stale, but commonly assumed: the goreleaser nix pipe is intentionally `skip_upload: true` until `LarsArtmann/nur-packages` exists.

## 3. Who gets value from what

| Customer                                                                 | What they feel                                                                           | Plan tasks                |
| ------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- | ------------------------- |
| CLI users on v0.10.0                                                     | a `--type-aware` crash on packageless files; generated k8s-style files polluting results | A1, A2, A3                |
| Lars's own dedup audits (`--type-aware --sort total-tokens -t 1 --html`) | one scan instead of two since #15; type-load is nearly all of the wait                   | A7, A8, A9, A11, A28      |
| Every future session in this repo                                        | stale maps (TODO_LIST/FEATURES), a dead commit gate, a red CI                            | A1, A5, A6, A12, A13, A14 |
| BuildFlow (provider lane)                                                | already gets the new filters through `FilterAll`; the dupl-gate pin lags                 | A23a                      |
| The fleet (other LarsArtmann repos)                                      | the gogenfilter fix and the json/v2 class reach them only by sweep                       | A23                       |

## 4. Pareto breakdown

48 macro tasks, about 59 hours. The tiers are nested: each one contains the tier above.

### The 1% that delivers 51% — 1 task, 60 min

**A1 — Make CI green.** Five gosec findings in one lint derivation. While CI is red nothing can be released, `pre-release-check` refuses, and every later task's verification signal is missing. This one task restores the signal every other task is verified against.

### The 4% that delivers 64% — 3 tasks, 4h10

- **A1** (above).
- **A2 — Adopt gogenfilter v3.8.0 end to end.** The upstream fix exists; without the CLI opt-in it reaches nobody. This is the update the day's work was aimed at.
- **A3 — Release v0.11.0.** 64 commits are sitting unreleased, including the panic fix and `--json-out`. It is also the first exercise of the fixed release pipeline (F11).

### The 20% that delivers 80% — 11 tasks, 13h35

The three above, plus:

- **A4 — Owner decision packet** (30 min of owner time). 14 TODO rows and three of the tasks below wait on answers that only Lars can give. Cheapest unblock in the repo.
- **A5 — Restore the pre-commit gate wiring.** The jsonv2 class fired 21 times; its only structural blocker is dead (F6).
- **A6 — Session-start script** (#18). Turns A1's and A5's lessons into something that runs, instead of prose two sessions skipped in one day.
- **A7 — `--timing` tells the truth** (#17). Per-module rows and the wait/format split are the prerequisite for every speed decision (A8, A9, A28).
- **A10 — Regression hardening for this week's fixes.** Two sessions shipped today and neither closed `-a` CSV/determinism, packageless edge cases, or `--json-out` combos (F12).
- **A12 — Living-docs truth sync.** FEATURES says v0.9.0; TODO_LIST's map is three weeks stale; AGENTS.md is 506 lines against a 220-line health target (F8, §2).
- **A13 — Monthly self-scan** and **A14a — Docs-health drain, part 1.** Both cadences lapsed on 2026-12-14 (F7, F9).

### The other 80% of the tasks — the last 20% of the value (37 tasks, about 45 h)

Speed after the measurement (A8, A9, A28), `--json-out` on `check`/`stats` (A11), the archive half of the docs drain (A14b), dependency refresh (A15), provenance (A16), lane alignment (A17), fang v2 (A18), code-structure debt (A19a/b), flake lanes (A20a/b), docs tooling (A21a/b/c), error handling (A22a/b), cross-repo ripple (A23a–d), Windows lane (A24), branch protection (A25), daemon hygiene (A26a–c), overdue reviews (A27a–d), ROADMAP quick wins (A29a–c), website polish (A30a/b), mutation-testing spike (A31). Several of these are high-value but low-urgency, blocked on owners, or belong to other repos; they are sequenced in the graph and table below, not dropped.

## 5. Execution graph

```mermaid
flowchart LR
  subgraph T1["1% tier: the unlock"]
    A1["A1 CI green<br/>5x gosec G602"]
  end
  subgraph T4["4% tier: ship it"]
    A2["A2 gogenfilter v3.8.0<br/>+ CLI opt-in"]
    A3["A3 release v0.11.0"]
  end
  subgraph T20["20% tier: keep it trustworthy"]
    direction TB
    A4["A4 owner decision packet"]
    A5["A5 pre-commit gate wiring"]
    A6["A6 session-start script"]
    A7["A7 timing truth"]
    A10["A10 regression hardening"]
    A12["A12 living-docs sync"]
    A13["A13 monthly self-scan"]
    A14a["A14a docs-health drain 1"]
  end
  subgraph SPEED["speed: type-aware wait"]
    A8["A8 module concurrency"]
    A9["A9 k8s scale script + sweep"]
    A28["A28 type-load cache spike"]
  end
  subgraph REST["the other 80% of tasks: last 20% of value"]
    direction TB
    R1["A11 json-out on check/stats"]
    R2["A14b archive drain"]
    R3["A15 dependency refresh"]
    R4["A16 tree provenance"]
    R5["A17 lane alignment"]
    R6["A18 to A31"]
  end
  A1 --> A2
  A2 --> A10
  A10 --> A3
  A1 --> R5
  R5 --> A3
  A4 --> A5
  A5 --> A6
  A1 --> A12
  A3 --> A14a
  A14a --> R2
  A3 --> R1
  A10 --> R1
  A3 --> R3
  R3 --> R6
  A7 --> A8
  A8 --> A9
  A9 --> A28
  A7 -.-> A3
  R4 -.-> A3
```

Three lanes run independently and can be worked in parallel sessions: **ship** (A1 → A2 → A10 → A3), **trust** (A4 → A5 → A6, plus A12, A13, A14), **speed** (A7 → A8 → A9 → A28). A7 and A16 are dashed into the release: nice to have in v0.11.0, not required.

## 6. Macro plan — every update as a 30–100 min task, sorted

Sorted by tier (1% → 4% → 20% → rest), then by execution order inside the tier. `min` is the estimate for the whole task; section 7 splits each into TODOs of at most 12 minutes. Impact and customer value are my judgment (H/M/L); "Needs" names tasks that must land first.

| #    | Task                                                                                                                                                                                                                          | Tier | min | Impact | Cust. value | Needs       | Closes / sources                                |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- | --- | ------ | ----------- | ----------- | ----------------------------------------------- |
| A1   | **Make CI green**: fix the five `gosec G602` findings, reproduce in the sandbox toolchain, confirm the newest `CI` run green                                                                                                  | 1%   | 60  | H      | H           | —           | run `49755260806`                               |
| A2   | **Adopt gogenfilter v3.8.0 end to end**: module + flake rev + vendorHash; enable `FilterDeepcopy`/`FilterSwaggerDoc` in `setupFilter` with two `--include-generated` categories; tests, docs, website; prove on the k8s clone | 4%   | 100 | H      | H           | A1          | gogenfilter#104; k8s report                     |
| A3   | **Release v0.11.0**: CHANGELOG (incl. the missing panic-fix entry), full gate, `nix flake check`, `pre-release-check`, tag, verify proxy/assets, first exercise of the fixed release pipeline                                 | 4%   | 90  | H      | H           | A1, A2, A10 | F2, F11                                         |
| A4   | **Owner decision packet**: 18 parked questions, one recommendation each, answers recorded in `TODO_LIST.md`                                                                                                                   | 20%  | 30  | H      | M           | —           | §8; TODO_LIST owner rows                        |
| A5   | **Restore the pre-commit gate wiring**: `core.hooksPath=.githooks` per decision, layering versus BuildFlow's hook, go-line check in the hook, scratch-clone proof                                                             | 20%  | 45  | H      | M           | A4 (Q1)     | AGENTS recurrence #12; TODO G5                  |
| A6   | **`scripts/session-start.sh`**: HEAD pin, fresh jsonv2gate, live BuildFlow check, `.buildflow.yml` check                                                                                                                      | 20%  | 45  | M      | M           | —           | #18                                             |
| A7   | **`--timing` tells the truth**: per-module type-load rows, progress ticks, print wait/format split, peak memory row                                                                                                           | 20%  | 100 | M      | M           | —           | #17; panic-pin 17–18                            |
| A10  | **Regression hardening for this week's fixes**: packageless 0-byte + vanished-file cases, nil-guard, skipped-files report, `-a` CSV + determinism, `--json-out` combos                                                        | 20%  | 100 | H      | H           | —           | json-out report 1–6, 14–15; panic-pin 4–7       |
| A12  | **Living-docs truth sync**: FEATURES header/rows, README output table, TODO_LIST stamp + residual rows + plan rows, ROADMAP stamp, AGENTS.md diet, status README                                                              | 20%  | 100 | M      | H           | —           | §2; F8                                          |
| A13  | **Monthly self-scan** (overdue since 2026-12-14): run, judge every shown group, append `docs/SELF_CLEAN_LEDGER.md`                                                                                                            | 20%  | 45  | M      | L           | —           | F9                                              |
| A14a | **Docs-health drain, part 1**: measure the dated-live count, harvest the three recent reports into TODO_LIST (deduped), annotate resolved items inline                                                                        | 20%  | 100 | M      | M           | —           | F7; F9                                          |
| A14b | **Docs-health drain, part 2**: archive fully-resolved reports (banner + manifest + README), decide the ~29 undated legacy reports, re-run the docs-gates battery                                                              | rest | 100 | M      | M           | A14a        | F7                                              |
| A11  | **`--json-out` on `check` and `stats`**: shared sidecar helper, baseline split in the sidecar, reject `-`, tests, docs                                                                                                        | rest | 60  | M      | M           | A10         | json-out report 12–13, 17, 23                   |
| A15  | **Dependency refresh** (everything but gogenfilter): templ, lipgloss/v2, ginkgo, gomega, go-diff, pflag, xxh3, x/sync, x/tools, indirect batch; `templ generate`, goldens, alloc-gate, benchstat, vendorHash                  | rest | 100 | M      | M           | A3          | F5                                              |
| A16  | **Scanned-tree provenance**: `tree <sha>` in footers, optional `tree` field in baselines                                                                                                                                      | rest | 75  | M      | M           | —           | #19                                             |
| A17  | **CI lane alignment + release-pipeline proof**: one Go-version source for all workflows, `goreleaser check`, snapshot build, `-a` non-empty assertion in CI                                                                   | rest | 45  | M      | M           | A1          | F11; Go `stable` vs `1.27.1`                    |
| A8   | **Module type-load concurrency behind a flag** (default 1 = today): bounded errgroup, merged results, first-error and ctx semantics, SDK mirror, race test                                                                    | rest | 100 | M      | M           | A7          | #16                                             |
| A9   | **k8s scale script + worker sweep**: `scripts/corpus-scale.sh`, 1/2/4/8 workers on `b63bb470`, benchmark doc, precision sample                                                                                                | rest | 100 | M      | L           | A7, A8      | #16, #20                                        |
| A28  | **Type-load cache spike**: design note, prototype on a go-appkit-scale tree, ADR draft, go/no-go                                                                                                                              | rest | 100 | M      | M           | A7          | ROADMAP L81–L82; panic-pin 26                   |
| A18  | **fang v1 → v2** (module deprecated): imports, help goldens, docs                                                                                                                                                             | rest | 65  | L      | M           | A15         | TODO_LIST:39                                    |
| A19a | **`cmd/run_suppression.go` carve-out** from the run command file                                                                                                                                                              | rest | 40  | L      | L           | —           | TODO_LIST:41                                    |
| A19b | **file-size-check policy execution** for the top offenders, per the A4 decision                                                                                                                                               | rest | 100 | L      | L           | A4 (Q6)     | TODO_LIST:49                                    |
| A20a | **statix + govet lanes** for `flake.nix`                                                                                                                                                                                      | rest | 80  | L      | L           | —           | TODO_LIST:40                                    |
| A20b | **Small lanes**: bandit INFO exclusion, empty-snapshot guard C, test-flake sandbox-exclusion decision, `-timeout` preflight                                                                                                   | rest | 75  | L      | L           | —           | TODO_LIST:47, 51, 33; panic-pin 11              |
| A21a | **Harden docs-health batch tools**: anchor-uniqueness abort, `--dry-run`, self-test fixture                                                                                                                                   | rest | 75  | L      | L           | —           | TODO_LIST:44                                    |
| A21b | **check-rows leveling** over the 160 wave-archived files                                                                                                                                                                      | rest | 100 | L      | L           | A14b        | TODO_LIST:43                                    |
| A21c | **docs-gates annotator upstream fixes** (repo: docs-gates)                                                                                                                                                                    | rest | 60  | L      | L           | A4 (Q7)     | TODO_LIST:46                                    |
| A22a | **Error-handling follow-ups**: `capture.go` seams + typing test, bare `fmt.Errorf` production sweep                                                                                                                           | rest | 90  | L      | L           | A4 (Q8)     | erraudit report 3–6                             |
| A22b | **v2-JSON audit** beyond the jsonv2gate allowlist                                                                                                                                                                             | rest | 45  | L      | L           | —           | panic-pin 35                                    |
| A23a | **BuildFlow dupl-gate bump to v0.11.0 + gogenfilter consumer sweep, part 1** (repo: BuildFlow + 4 repos)                                                                                                                      | rest | 100 | M      | L           | A3          | TODO_LIST:128, 132                              |
| A23b | **gogenfilter consumer sweep, part 2** (remaining repos)                                                                                                                                                                      | rest | 100 | L      | L           | A23a        | TODO_LIST:132                                   |
| A23c | **Fleet audits**: filepath.Separator fleet audit, packageless `.go` sweep, go-appkit corpus pin                                                                                                                               | rest | 100 | L      | L           | A10         | TODO_LIST:134; panic-pin 19, 30                 |
| A23d | **Installs**: multi-copy sweep across machines, corrected binary into the nix profile (owner-gated)                                                                                                                           | rest | 60  | L      | L           | A4 (Q10)    | TODO_LIST:28, 31                                |
| A24  | **Windows lane**: confirm the exe-start fix on the windows lane, retire the GOEXPERIMENT env split (G9)                                                                                                                       | rest | 75  | L      | L           | A3          | TODO_LIST:85, 136                               |
| A25  | **Branch protection + failure notifications** (owner action on GitHub settings; recipe M20)                                                                                                                                   | rest | 45  | M      | L           | A4 (Q11)    | TODO_LIST:135                                   |
| A26a | **`.buildflow.yml` deleter forensics** (it was deleted twice by an unidentified actor)                                                                                                                                        | rest | 50  | M      | L           | —           | AGENTS recurrence #20–#21; panic-pin 32         |
| A26b | **Pre-commit brick triage** (98 findings at error across five tools: file-size-check 81, pnpm-audit 11, docs-gates 3, two unnamed) + sqlite resume-DB policy doc                                                              | rest | 88  | L      | L           | A5          | hook run 2026-12-17; panic-pin 33; TODO_LIST:48 |
| A26c | **pma auto-commit blind spot** (repo: pma)                                                                                                                                                                                    | rest | 40  | L      | L           | —           | TODO_LIST:145                                   |
| A27a | **ADR-0029 rollout checks + re-review of the 5 NOT-ADOPTED libs on their flip triggers**                                                                                                                                      | rest | 90  | L      | L           | A15         | panic-pin 41–42                                 |
| A27b | **Linter Pareto re-review** (106 keep verdicts aging)                                                                                                                                                                         | rest | 50  | L      | L           | A15         | panic-pin 49                                    |
| A27c | **Trends-proposal cross-repo cite verification** + appendix amendment                                                                                                                                                         | rest | 75  | L      | L           | A4 (Q12)    | TODO_LIST:29                                    |
| A27d | **Benchmark baseline regen** after the dependency refresh (benchstat doc)                                                                                                                                                     | rest | 50  | M      | L           | A15         | F5; infra read                                  |
| A29a | **ROADMAP quick wins 1**: README before/after example, `scripts/ledger-diff.sh`, `--files` stdin doc                                                                                                                          | rest | 75  | L      | M           | A12         | ROADMAP L76, L84; panic-pin 47                  |
| A29b | **ROADMAP quick wins 2**: suffix-tree micro-benchmark trio + A/B runner                                                                                                                                                       | rest | 65  | L      | L           | A15         | ROADMAP L83                                     |
| A29c | **Performance optimization guide** (`--workers`, `--search-workers`, `--incremental`, `--cache-dir`)                                                                                                                          | rest | 40  | L      | M           | A9          | ROADMAP L113                                    |
| A30a | **Website**: OG image + `og:` meta, sitemap + canonical                                                                                                                                                                       | rest | 50  | L      | L           | —           | ROADMAP L102, L104                              |
| A30b | **Website**: Lighthouse budgets wired, Dependabot for website deps                                                                                                                                                            | rest | 65  | L      | L           | —           | ROADMAP L103, L106                              |
| A31  | **Mutation-testing spike** on `suffixtree/`, decide lane or drop                                                                                                                                                              | rest | 100 | L      | L           | —           | ROADMAP L59                                     |

Totals: 48 tasks, 3,543 min (about 59 h). The 20% tier is 11 tasks and 815 min (13.6 h); the 4% tier is 3 tasks and 250 min.

Not scheduled, by decision (section 9): the ROADMAP's language-support, LSP, watch-mode, UI, suffix-array, winnowing, CFG and ML items, and the trigger-bound rows (toolsdk validation hook G11, `emit-suppressed-accepted` flip, incremental type checking implementation until A28 says go).

## 7. Micro breakdown — every macro task as TODOs of at most 12 minutes

Same order as section 6. "Proof" is what must be true when the row is done; a row without a observable proof is not done. Every code row ends with the package's tests green before the next row starts.

### A1 — Make CI green (60 min)

| #    | micro-TODO                                                                                                                                               | min | proof                                               |
| ---- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | --------------------------------------------------- |
| A1.1 | Reproduce in the sandbox toolchain: `nix develop -c golangci-lint run --timeout 5m ./...`                                                                | 8   | the five G602 lines print locally                   |
| A1.2 | Read the four `pkg/artdupl/detector_conversion.go` sites (70, 108, 110, 115); classify each: real bounds bug or provably safe index                      | 10  | one-line verdict per site, kept for the commit body |
| A1.3 | Fix the four `detector_conversion.go` sites (guard, or a named bounds helper that makes the limit visible to gosec; `//nolint:gosec` only with a reason) | 10  | `go build ./...` green                              |
| A1.4 | Fix `printer/diff.go:273` the same way                                                                                                                   | 5   | build green                                         |
| A1.5 | `go test -count=1 ./pkg/artdupl/ ./printer/`                                                                                                             | 8   | both packages `ok`                                  |
| A1.6 | Re-run the sandbox lint over the whole tree                                                                                                              | 8   | `0 issues`                                          |
| A1.7 | Push, then poll workflow-scoped: `gh run list --workflow ci.yml --limit 1` until the newest run is `completed / success`                                 | 10  | newest `CI` run success                             |

### A2 — Adopt gogenfilter v3.8.0 end to end (100 min)

| #     | micro-TODO                                                                                                                                                                                                                                | min | proof                                            |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------------------------------------ |
| A2.1  | `go get github.com/LarsArtmann/gogenfilter/v3@v3.8.0` + tidy; `flake.nix:15` rev to the v3.8.0 commit; `go build ./...`                                                                                                                   | 6   | builds against v3.8.0                            |
| A2.2  | `vendorHash = lib.fakeHash`, `nix build .#art-dupl --no-link`, take `got:`                                                                                                                                                                | 12  | the real hash is printed                         |
| A2.3  | Paste the hash, rebuild; `trash result` if a link appeared                                                                                                                                                                                | 8   | `nix build` succeeds, no `result` link left      |
| A2.4  | `config.Config`: `IncludeDeepcopy`, `IncludeSwaggerDoc` (json tags, defaults); `cmd/config_builder.go`: two `generatedCategory*` constants, `generatedCategories()`, the switch, the `all` expansion                                      | 10  | `go test ./config/ ./cmd/ -run 'Include          |
| A2.5  | `setupFilter` (`cmd/run_analysis.go:336-343`): two `filterEntry` rows; `cmd/flags.go:30` help text lists `deepcopy`, `swagger-doc`                                                                                                        | 8   | verbose log names both filters                   |
| A2.6  | `cmd/util.go`: `newGeneratorIncludes` entries for `ReasonDeepcopy`/`ReasonSwaggerDoc`; `allowsContent` delegates to `IsDeepcopyGenerated`/`IsSwaggerDocGenerated` (the mockgen/stringer pattern at `:196-215`)                            | 12  | override unit test for one category passes       |
| A2.7  | Tests, part 1: marker-less `deepcopy.go` fixture and a `_swagger_doc_generated.go` fixture get their reasons (next to `TestMarkersMatchGogenfilter`)                                                                                      | 12  | new test green                                   |
| A2.8  | Tests, part 2: `--include-generated deepcopy`, `swagger-doc`, `all` restore the files; filter stats count the new reasons                                                                                                                 | 8   | new tests green                                  |
| A2.9  | Docs: README `:122-131`, HOW_TO_USE `:178-196`, FEATURES `:152,375`, `docs/DOMAIN_LANGUAGE.md:40` — append the two categories                                                                                                             | 10  | `go test ./cmd/ -run DocsHealth` green           |
| A2.10 | Website: `cli-flags.mdx:46`, `guides/filtering.mdx:19-31`, `quick-start.mdx:64`                                                                                                                                                           | 8   | `TestWebsiteFlagsMatchBinary` green; site builds |
| A2.11 | Proof on the k8s clone, scoped to three dirs (`staging/src/k8s.io/apiextensions-api`, `.../apiextensions-apiserver`, `staging/src/k8s.io/api/scheduling`): the `deepcopy.go` and swagger-doc groups are gone, the files count as filtered | 6   | command output pasted into the commit body       |

### A3 — Release v0.11.0 (90 min)

| #    | micro-TODO                                                                                                                                                                                                           | min | proof                                                           |
| ---- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | --------------------------------------------------------------- |
| A3.1 | CHANGELOG: cut `[0.11.0] - <date>`; **Fixed**: type-aware SIGSEGV on packageless/empty `.go` files; **Added**: `--json-out FILE`, deepcopy and swagger-doc generated-code filtering; **Chore**: go-line pin restored | 12  | no user-facing change since v0.10.0 is missing from the section |
| A3.2 | FEATURES header: version and date                                                                                                                                                                                    | 4   | header names v0.11.0                                            |
| A3.3 | `pgrep -af buildflow` empty, then `scripts/check-boundary.sh --full`                                                                                                                                                 | 12  | gate prints pass                                                |
| A3.4 | `nix flake check` + `nix build .#art-dupl --no-link`                                                                                                                                                                 | 12  | all checks pass                                                 |
| A3.5 | `scripts/pre-release-check.sh` (12 steps, workflow-scoped CI poll)                                                                                                                                                   | 10  | script exits 0                                                  |
| A3.6 | Push; newest run of each of the six gate workflows green                                                                                                                                                             | 8   | six green runs                                                  |
| A3.7 | Annotated tag `v0.11.0`, push the tag, watch the `Release` workflow (first run of the fixed nix pipe)                                                                                                                | 12  | Release run `success`                                           |
| A3.8 | Verify: `gh release view v0.11.0` assets, `go install github.com/LarsArtmann/art-dupl/cmd/art-dupl@v0.11.0`, `art-dupl version --short`; strike the release rows in TODO_LIST                                        | 12  | installed binary reports v0.11.0                                |

### A4 — Owner decision packet (30 min, owner time)

| #     | micro-TODO                                                                         | min | proof                          |
| ----- | ---------------------------------------------------------------------------------- | --- | ------------------------------ |
| A4.1a | Read section 8, rows Q1–Q9, each with its recommendation                           | 8   | notes on nine rows             |
| A4.1b | Read section 8, rows Q10–Q18                                                       | 7   | 18 rows read                   |
| A4.2a | Accept or override Q1–Q9; record the answers as `DECIDED` lines in `TODO_LIST.md`  | 8   | nine `DECIDED` lines           |
| A4.2b | Accept or override Q10–Q18 the same way (A4 = the only task that writes decisions) | 7   | every §8 row carries a verdict |

### A5 — Restore the pre-commit gate wiring (45 min, after A4 Q1)

| #    | micro-TODO                                                                                                                                                       | min | proof                                        |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------------------------------------- |
| A5.1 | `git config core.hooksPath .githooks` (this repo) or the global flip, as decided                                                                                 | 2   | `git config --get core.hooksPath` prints it  |
| A5.2 | Decide the layering with BuildFlow's `.git/hooks/pre-commit` (chain in warn-only mode, or leave it un-run) and write the decision into the tracked hook's header | 10  | header states the decision                   |
| A5.3 | Correct the header's false claim about a global hooksPath                                                                                                        | 5   | claim removed                                |
| A5.4 | Add the go-line pin check to `.githooks/pre-commit` (`go 1.27.1` unquoted in go.mod and `.golangci.yml`)                                                         | 10  | a flipped pin is rejected in a scratch clone |
| A5.5 | Scratch-clone proof: poisoned `pkg/enum/enum.go` → exit 1; clean tree → commit passes                                                                            | 10  | both outcomes observed                       |
| A5.6 | AGENTS.md recurrence #12 paragraph: "DISCONNECTED" note replaced by the resolved state                                                                           | 8   | paragraph updated                            |

### A6 — `scripts/session-start.sh` (45 min)

| #    | micro-TODO                                                                                                             | min | proof                                        |
| ---- | ---------------------------------------------------------------------------------------------------------------------- | --- | -------------------------------------------- |
| A6.1 | Script skeleton: `set -euo pipefail`, HEAD sha + dirty count                                                           | 8   | prints the sha                               |
| A6.2 | jsonv2gate `go test -count=1 ./internal/jsonv2gate/`; on red print the restore ritual from AGENTS.md and exit non-zero | 8   | planted v2 import → non-zero naming the file |
| A6.3 | `pgrep -af buildflow`: list pipelines, one warning line when any is live                                               | 5   | warning printed while a pipeline runs        |
| A6.4 | `.buildflow.yml` present with `go-auto-upgrade` and `golangci-lint-auto-configure` in `skip_steps`                     | 8   | removing the file → non-zero                 |
| A6.5 | Healthy-tree run: three lines, exit 0                                                                                  | 8   | observed                                     |
| A6.6 | AGENTS.md Build section: one line pointing at the script                                                               | 5   | line present                                 |
| A6.7 | Close #18 with the commit reference                                                                                    | 3   | issue closed                                 |

### A7 — `--timing` tells the truth (100 min)

| #     | micro-TODO                                                                                                                                  | min | proof                                              |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------------------------------------------- |
| A7.1  | `job/timing.go`: per-module stage keys (`type-load:<module>`)                                                                               | 8   | stage names documented                             |
| A7.2  | `LoadTypeAwareData`: optional progress callback (module, file count, duration) that does not change the call signature for existing callers | 12  | existing callers compile untouched                 |
| A7.3  | `cmd/type_aware.go` and the combined path: pass a callback that records the stage and prints one tick per finished module                   | 12  | a two-module fixture prints two ticks              |
| A7.4  | `spawnCloneDetection`: stamp the `duplChan` close time; `run_flags.go`: split the print row into wait and format                            | 12  | both numbers recorded                              |
| A7.5  | `cmd/timing.go`: print `wall (Xs waiting for search, Ys formatting)`; note text updated                                                     | 6   | report line shows both                             |
| A7.6  | Peak memory row: `VmHWM` from `/proc/self/status` on Linux, `runtime.MemStats.Sys` elsewhere (build-tagged file)                            | 12  | row printed on Linux, fallback compiles for darwin |
| A7.7  | Per-module rows: sorted descending, top 10 plus `and N more`, with file counts                                                              | 10  | fixture prints the table                           |
| A7.8  | Tests: extend `TestTimingFlagPrintsStageReport`; slow-producer fixture shows wait > format                                                  | 12  | tests green                                        |
| A7.9  | Tests: two-`go.mod` fixture prints two type-load rows; peak row asserted with a non-zero value                                              | 10  | tests green                                        |
| A7.10 | HOW_TO_USE `--timing` section, FEATURES row, CHANGELOG entry; close #17                                                                     | 6   | docs gate green                                    |

### A10 — Regression hardening for this week's fixes (100 min)

| #      | micro-TODO                                                                                                                 | min | proof                                    |
| ------ | -------------------------------------------------------------------------------------------------------------------------- | --- | ---------------------------------------- |
| A10.1  | Type-aware regression test: a 0-byte `.go` file among the inputs                                                           | 10  | test green, no panic                     |
| A10.2  | Type-loader test: a file that vanishes between crawl and load                                                              | 10  | test green                               |
| A10.3  | Defense-in-depth nil-guard at `syntax/golang/parse.go:75` with a comment on what it guards                                 | 8   | guard covered by A10.1                   |
| A10.4  | `LoadTypeAwareData` reports which files it skipped (verbose stderr summary)                                                | 12  | summary printed for A10.1/A10.2 fixtures |
| A10.5  | `-a` test: `report.csv` and `report.sarif` exist and are non-empty                                                         | 10  | test green or fails with the 0-byte CSV  |
| A10.6  | If the CSV is 0 bytes: trace the CSV branch of `writeFormatFile` and fix it                                                | 12  | A10.5 green                              |
| A10.7  | `-a` size-tie order: run the integration 20 times and record the orderings                                                 | 10  | a reproducible nondeterminism, or none   |
| A10.8  | If unstable: add a stable secondary sort key (hash) and a determinism test                                                 | 12  | 20 runs identical                        |
| A10.9  | `--json-out` combos: `--json` primary, `--simple-json` primary, `--plumbing` primary, `-a --explain`, `-a` without sidecar | 12  | five tests green                         |
| A10.10 | `rejectSameDestination` shared helper for the collision checks (json-out report item 27)                                   | 4   | helper used by both call sites           |

### A12 — Living-docs truth sync (100 min)

| #     | micro-TODO                                                                                                                                                  | min | proof                                         |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | --------------------------------------------- |
| A12.1 | FEATURES.md: header version and date; the truncated Version Subcommand row (`:208`); provider row gains `DetectV2`/`FilesScanned`; `--json-out` row wording | 12  | `go test ./cmd/ -run DocsHealth` green        |
| A12.2 | README output-format table: add `--json-out` and `--html-out`                                                                                               | 8   | table lists both                              |
| A12.3 | TODO_LIST: header stamp; strike rows done by #15; add the three residual-scope rows (json/v2 fleet audit, BuildFlow train push, PATH re-verify)             | 12  | three new open rows                           |
| A12.4 | TODO_LIST: add rows for #16–#20 and this plan's tasks that no row covers yet (dedupe by meaning)                                                            | 12  | every plan task maps to a row or a struck row |
| A12.5 | ROADMAP.md stamp                                                                                                                                            | 5   | stamp current                                 |
| A12.6 | AGENTS.md diet, part 1 (needs A4 Q15): move the jsonv2 recurrence ledger (#1–#21) to `docs/history/jsonv2-recurrence-ledger.md`                             | 12  | history file exists, AGENTS links it          |
| A12.7 | AGENTS.md diet, part 2: leave a 10-line summary with the restore ritual and the link; line count under 300                                                  | 12  | `wc -l AGENTS.md`                             |
| A12.8 | `docs/status/README.md` live table: add the 2026-11-24 to 2026-12-17 reports                                                                                | 10  | table lists them                              |
| A12.9 | Citation sweep + docs count gate                                                                                                                            | 8   | both green                                    |

### A13 — Monthly self-scan (45 min)

| #     | micro-TODO                                                                              | min | proof                  |
| ----- | --------------------------------------------------------------------------------------- | --- | ---------------------- |
| A13.1 | No BuildFlow pipeline running, then `scripts/self-scan.sh`                              | 12  | scan output saved      |
| A13.2 | Triage every shown group: extract, accept with a directive, or new-pattern candidate    | 12  | a verdict per group    |
| A13.3 | Apply the verdicts (directives or TODO rows)                                            | 12  | tree reflects them     |
| A13.4 | Append the decisions to `docs/SELF_CLEAN_LEDGER.md`; set the next due date in AGENTS.md | 5   | ledger entry with date |

### A14a — Docs-health drain, part 1 (100 min)

| #     | micro-TODO                                                                                                                        | min | proof                              |
| ----- | --------------------------------------------------------------------------------------------------------------------------------- | --- | ---------------------------------- |
| A14.0 | `docs-gates cadence .` — the dated live count the gate computes                                                                   | 5   | number recorded in the commit body |
| A14.1 | HARVEST the 2026-12-16 02:54 and 08:57 reports into TODO_LIST (items already in this plan are referenced, not duplicated)         | 12  | rows added                         |
| A14.2 | HARVEST the 2026-12-16 02:56 and 2026-11-25 reports the same way                                                                  | 12  | rows added                         |
| A14.3 | ANNOTATE the 08:57 report: items 8, 10, 11, 36, 38–40, 49, 50 are done (gate run, commit, #15 closed) — mark inline with evidence | 12  | struck with `done at`              |
| A14.4 | ANNOTATE the 02:54 report: items 12, 20–21 (if released), 38, 44 as the evidence allows                                           | 12  | struck with evidence               |
| A14.5 | ANNOTATE the 11-25 erraudit report: items 7–9 and 11–13 map to existing TODO rows (routed)                                        | 12  | routed verdicts                    |
| A14.6 | ANNOTATE the 02:56 k8s report: its errata already resolve the wrong claims; mark items resolved by issues #16–#20 as filed        | 12  | verdicts inline                    |
| A14.7 | Re-run `docs-gates` on the four reports; the unharvested count dropped                                                            | 12  | before/after counts                |

### A14b — Docs-health drain, part 2 (100 min)

| #       | micro-TODO                                                                                                                                                                   | min | proof                        |
| ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ---------------------------- |
| A14.3b  | ARCHIVE the erraudit report (fully resolved after A14.5): `git mv`, `> **Live remainder:**` banner, MANIFEST row, README removal; commit or unstage right after the `git mv` | 12  | three places agree           |
| A14.8   | ARCHIVE the next fully-resolved report the same way                                                                                                                          | 12  | three places agree           |
| A14.9   | ARCHIVE a third one                                                                                                                                                          | 12  | three places agree           |
| A14.10a | List the ~29 undated legacy reports with sizes and one line each on what they are                                                                                            | 12  | list saved                   |
| A14.10b | Apply the A4 decision to the first half: batch-archive with manifest rows, or leave                                                                                          | 12  | decision applied             |
| A14.10c | Apply it to the second half                                                                                                                                                  | 12  | decision applied or recorded |
| A14.11  | Full docs-gates battery                                                                                                                                                      | 12  | green                        |
| A14.12  | AGENTS.md cadence line: "next due" date in the future                                                                                                                        | 5   | line updated                 |

### A11 — `--json-out` on `check` and `stats` (60 min)

| #     | micro-TODO                                                                 | min | proof                                     |
| ----- | -------------------------------------------------------------------------- | --- | ----------------------------------------- |
| A11.1 | Extract the sidecar write into a helper both subcommands can call          | 12  | `run` behavior unchanged (existing tests) |
| A11.2 | `check`: sidecar carries the baseline split (`SetBaselineSplit` forwarded) | 12  | test asserts the `baseline` block         |
| A11.3 | `stats`: sidecar carries the stats document                                | 8   | test green                                |
| A11.4 | `--json-out -` is rejected with a message naming stdout as reserved        | 8   | exit 2 test                               |
| A11.5 | Docs: HOW_TO_USE, website `cli-flags.mdx`, counts gate; CHANGELOG          | 12  | docs gate green                           |
| A11.6 | Close the json-out report items 12, 13, 17, 23 inline                      | 3   | verdicts                                  |

### A15 — Dependency refresh (100 min)

| #      | micro-TODO                                                                                                                                                          | min | proof                                       |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------------------------------- |
| A15.1  | `go get` the batch: templ v0.3.1118, lipgloss/v2 v2.1.1, ginkgo v2.38.0, gomega v1.46.0, go-diff v1.4.5, pflag v1.1.0, xxh3 v1.2.1, x/sync v0.25.0, x/tools v0.54.0 | 10  | go.mod updated                              |
| A15.2  | `a-h/parse` line equals what templ v0.3.1118's go.mod requires                                                                                                      | 6   | the two lines match                         |
| A15.3  | `go build ./...` first (the templ/parse mismatch class shows here)                                                                                                  | 8   | builds                                      |
| A15.4  | `go run github.com/a-h/templ/cmd/templ generate`; review the generated diff                                                                                         | 10  | diff is generated-only                      |
| A15.5  | `go test -count=1 ./...`                                                                                                                                            | 12  | all packages ok                             |
| A15.6  | Golden refresh only where positions or ids moved (review the diff before `-update`)                                                                                 | 10  | goldens current                             |
| A15.7  | `scripts/check-alloc-regression.sh` (xxh3 bump may move the budgets)                                                                                                | 10  | within budget, or a justified budget change |
| A15.8  | Benchstat against `docs/benchmarks/` baselines                                                                                                                      | 12  | no unexplained regression                   |
| A15.9  | Nix `vendorHash` refresh + `nix build .#art-dupl --no-link`                                                                                                         | 12  | builds                                      |
| A15.10 | CHANGELOG chore entry                                                                                                                                               | 5   | entry present                               |

### A16 — Scanned-tree provenance (75 min)

| #     | micro-TODO                                                                                                               | min | proof                          |
| ----- | ------------------------------------------------------------------------------------------------------------------------ | --- | ------------------------------ |
| A16.1 | `cmd/tree_identity.go`: `git rev-parse --short HEAD` + dirty flag for the crawl root; empty outside git or without `git` | 12  | unit tests for all three cases |
| A16.2 | Footer `[art-dupl <version>, tree <sha>]` in text; `tree` field in JSON and HTML metadata                                | 12  | formats updated                |
| A16.3 | `baseline.File`: optional `tree: {rev, dirty}`, recorded, never compared                                                 | 10  | round-trip test                |
| A16.4 | Tests: in-repo footer names the sha; outside git byte-identical to today                                                 | 12  | both green                     |
| A16.5 | Tests: old baseline without the field loads; new baseline loads in a binary that ignores it                              | 12  | both green                     |
| A16.6 | Docs, CHANGELOG; close #19                                                                                               | 8   | issue closed                   |

### A17 — CI lane alignment + release-pipeline proof (45 min)

| #     | micro-TODO                                                                                            | min | proof                                 |
| ----- | ----------------------------------------------------------------------------------------------------- | --- | ------------------------------------- |
| A17.1 | `ci.yml` and `art-dupl-check.yml`: `go-version: stable` → `go-version-file: go.mod`                   | 8   | one source for the Go version         |
| A17.2 | Check that the pinned golangci-lint-action's bundled lint reads the export data of go.mod's toolchain | 8   | Lint job green after the change       |
| A17.3 | `goreleaser check` and a local snapshot build (`--snapshot --skip=publish`)                           | 12  | both succeed                          |
| A17.4 | `-a` non-empty assertion runs in the Test lane (from A10.5)                                           | 8   | assertion visible in the workflow run |
| A17.5 | Push; six gate workflows green                                                                        | 9   | six green runs                        |

### A8 — Module type-load concurrency behind a flag (100 min)

| #    | micro-TODO                                                                                          | min | proof                                                     |
| ---- | --------------------------------------------------------------------------------------------------- | --- | --------------------------------------------------------- |
| A8.1 | Design comment: bounded errgroup, one goroutine per module, default limit 1 equals today's behavior | 5   | comment in `typeinfo.go`                                  |
| A8.2 | Worker parameter in `LoadTypeAwareData`; per-goroutine result maps merged after the load            | 12  | single-worker result identical to before (existing tests) |
| A8.3 | First-error and ctx semantics with `errgroup.WithContext`: a failing module cancels its siblings    | 10  | failing-module test                                       |
| A8.4 | `--type-load-workers N` flag, `config.Config.TypeLoadWorkers`, default 1, validation                | 12  | flag listed, invalid values exit 2                        |
| A8.5 | SDK: `Options.TypeLoadWorkers` mirror                                                               | 8   | SDK test                                                  |
| A8.6 | `-race` test: four workers on a multi-module fixture produce the same `TypeAwareData` as one        | 12  | race-clean                                                |
| A8.7 | Cancellation test: ctx cancelled mid-load returns `ctx.Err()`                                       | 10  | test green                                                |
| A8.8 | Docs (HOW_TO_USE, website flag row, counts gate) and CHANGELOG                                      | 8   | docs gate green                                           |

### A9 — k8s scale script + worker sweep (100 min active time; the runs themselves take hours in the background)

| #    | micro-TODO                                                                                                                     | min | proof                               |
| ---- | ------------------------------------------------------------------------------------------------------------------------------ | --- | ----------------------------------- |
| A9.1 | `scripts/corpus-scale.sh <repo> <sha>`: shallow clone into `~/.cache/`, verify the sha, refuse a moved sha without an override | 12  | script run on `kubernetes b63bb470` |
| A9.2 | Run wrapper: fixed flags, stdout/stderr to files, `--timing` captured                                                          | 10  | one run recorded                    |
| A9.3 | Start the 1/2/4/8-worker sweep in the background                                                                               | 10  | four jobs running                   |
| A9.4 | Collect: per-module rows, wall per worker count, peak memory                                                                   | 10  | one table                           |
| A9.5 | `docs/benchmarks/kubernetes-2026-12.md`: host, sha, flags, stage table, sweep table, result line identical across runs         | 12  | file committed                      |
| A9.6 | Precision sample: 20 non-actionable and 20 suppressed groups judged, verdicts in a ledger file                                 | 12  | 40 verdicts                         |
| A9.7 | Close #20 and #16 with links to the benchmark doc                                                                              | 4   | both closed                         |

### A28 — Type-load cache spike (100 min)

| #      | micro-TODO                                                                                                           | min | proof                        |
| ------ | -------------------------------------------------------------------------------------------------------------------- | --- | ---------------------------- |
| A28.1  | Read the A7 per-module rows for go-appkit-scale and k8s: which modules dominate                                      | 12  | the split written down       |
| A28.2a | Design note, part 1: cache key (module go.mod + go.sum hash, per-file content hashes, mode, toolchain, GOEXPERIMENT) | 12  | key section drafted          |
| A28.2b | Design note, part 2: invalidation and storage                                                                        | 12  | invalidation section drafted |
| A28.2c | Design note, part 3: memory (what stays resident, what is released) and open questions                               | 12  | note in `docs/planning/`     |
| A28.3a | Prototype, part 1: write the first-run type-load cache on a go-appkit-scale tree                                     | 12  | cache written                |
| A28.3b | Prototype, part 2: second-run path that reads the cache; same hashes as a fresh load                                 | 12  | outputs identical            |
| A28.3c | Measure the second-run type-load wall (three runs, median)                                                           | 12  | before/after numbers         |
| A28.4  | ADR draft with a go/no-go recommendation                                                                             | 12  | ADR draft exists             |

### A18 — fang v1 → v2 (65 min)

| #     | micro-TODO                                                                    | min | proof            |
| ----- | ----------------------------------------------------------------------------- | --- | ---------------- |
| A18.1 | Read the `charm.land/fang/v2` migration notes; list every call site in `cmd/` | 12  | list written     |
| A18.2 | Bump the module; fix imports until it compiles                                | 12  | `go build ./...` |
| A18.3 | Capture help and error output before/after; review the diffs                  | 12  | diff reviewed    |
| A18.4 | Update goldens intentionally; add an error-output test                        | 12  | tests green      |
| A18.5 | Docs that name fang (AGENTS architecture line, FEATURES)                      | 5   | mentions updated |
| A18.6 | Boundary gate + CHANGELOG                                                     | 12  | gate pass        |

### A19a — `cmd/run_suppression.go` carve-out (40 min)

| #      | micro-TODO                                                                  | min | proof                            |
| ------ | --------------------------------------------------------------------------- | --- | -------------------------------- |
| A19a.1 | List the functions and tests that move                                      | 8   | list                             |
| A19a.2 | Move + fix references                                                       | 12  | build green                      |
| A19a.3 | Docs count gate (AST dispatch counts are unaffected; flag counts unchanged) | 10  | `go test ./cmd/ -run DocsHealth` |
| A19a.4 | Boundary gate                                                               | 10  | gate pass                        |

### A19b — file-size-check policy execution (100 min, after A4 Q6)

| #      | micro-TODO                                                     | min | proof                             |
| ------ | -------------------------------------------------------------- | --- | --------------------------------- |
| A19b.1 | Top 10 files from the file-size-check output, with line counts | 10  | list                              |
| A19b.2 | Split offender 1 along a responsibility seam                   | 12  | file under the limit, tests green |
| A19b.3 | Split offender 2                                               | 12  | same                              |
| A19b.4 | Split offender 3                                               | 12  | same                              |
| A19b.5 | Apply the test-file threshold decision in the check config     | 12  | `_test.go` rows drop out          |
| A19b.6 | TODO rows for the remaining offenders                          | 12  | rows exist                        |
| A19b.7 | Full boundary gate                                             | 12  | gate pass                         |
| A19b.8 | CHANGELOG + AGENTS note                                        | 8   | note present                      |

### A20a — statix + govet lanes (80 min)

| #       | micro-TODO                                                                        | min | proof           |
| ------- | --------------------------------------------------------------------------------- | --- | --------------- |
| A20a.1  | Add the `statix` check to `flake.nix`                                             | 12  | check evaluates |
| A20a.2  | Fix statix findings, part 1                                                       | 12  | count drops     |
| A20a.3  | Fix statix findings, part 2                                                       | 12  | check green     |
| A20a.4  | Add the govet static-check lane                                                   | 12  | check evaluates |
| A20a.5  | Fix its findings                                                                  | 12  | check green     |
| A20a.6a | Start `nix flake check`; add the AGENTS gate table row while it runs              | 10  | row added       |
| A20a.6b | Read the `nix flake check` result (the run itself takes longer in the background) | 10  | all checks pass |

### A20b — Small lanes (75 min)

| #       | micro-TODO                                                                                                  | min | proof                             |
| ------- | ----------------------------------------------------------------------------------------------------------- | --- | --------------------------------- |
| A20b.1  | bandit lane: exclude INFO                                                                                   | 10  | lane green                        |
| A20b.2  | Empty-snapshot guard C in `check-docs-freshness.sh`, part 1                                                 | 12  | guard written                     |
| A20b.3  | Guard C test                                                                                                | 12  | guard fires on an empty snapshot  |
| A20b.4  | Test-flake sandbox-exclusion list: document or decide "none"                                                | 12  | decision in AGENTS                |
| A20b.5  | `-timeout` / uptime preflight in `check-boundary.sh`                                                        | 12  | preflight message on a loaded box |
| A20b.6a | AGENTS note for the small lanes                                                                             | 9   | note written                      |
| A20b.6b | Run the gate that covers the new checks and read the result (the run itself takes longer in the background) | 8   | gate pass                         |

### A21a — Harden docs-health batch tools (75 min)

| #      | micro-TODO                             | min | proof                            |
| ------ | -------------------------------------- | --- | -------------------------------- |
| A21a.1 | `fix-rows.py`: anchor-uniqueness abort | 12  | ambiguous anchor → non-zero exit |
| A21a.2 | `fix-prose.py`: same                   | 12  | same                             |
| A21a.3 | `--dry-run` on both                    | 12  | no writes under the flag         |
| A21a.4 | Self-test fixture, part 1              | 12  | fixture runs                     |
| A21a.5 | Self-test fixture, part 2 + doc header | 12  | `--self-test` green              |
| A21a.6 | Strike the TODO row                    | 5   | row struck                       |

### A21b — check-rows leveling over the 160 archived files (100 min)

| #       | micro-TODO                                                            | min | proof         |
| ------- | --------------------------------------------------------------------- | --- | ------------- |
| A21b.1  | Run `verify-group.sh` over `docs/status/archived/`; save the report   | 12  | report saved  |
| A21b.2  | Fix flagged rows, batch 1 (content-anchored, never line-number keyed) | 12  | count drops   |
| A21b.3  | Batch 2                                                               | 12  | count drops   |
| A21b.4  | Batch 3                                                               | 12  | count drops   |
| A21b.5  | Batch 4                                                               | 12  | count drops   |
| A21b.6  | Batch 5 (or remaining)                                                | 12  | zero findings |
| A21b.7a | Re-run `verify-group.sh` over the leveled files                       | 8   | zero findings |
| A21b.7b | Ledger note: what was leveled, what was left and why                  | 8   | green, noted  |

### A21c — docs-gates annotator upstream fixes (60 min, repo: docs-gates)

| #      | micro-TODO                                                        | min | proof              |
| ------ | ----------------------------------------------------------------- | --- | ------------------ |
| A21c.1 | Read `annotate.go` strike emission                                | 12  | notes              |
| A21c.2 | Per-cell strikes instead of whole-row spans                       | 12  | upstream test      |
| A21c.3 | Its test                                                          | 12  | green upstream     |
| A21c.4 | Ambiguous-key warning                                             | 12  | warning printed    |
| A21c.5 | Upstream PR with the two fixes; art-dupl TODO row struck on merge | 12  | PR link in the row |

### A22a — Error-handling follow-ups (90 min)

| #       | micro-TODO                                                              | min | proof                |
| ------- | ----------------------------------------------------------------------- | --- | -------------------- |
| A22a.1  | `internal/testutil/capture.go`: code the `errors.Join` seam (per A4 Q8) | 8   | coded error returned |
| A22a.2  | Unit test: pipe-failure error is typed IOError                          | 8   | test green           |
| A22a.3  | List bare `fmt.Errorf` in production paths                              | 12  | list                 |
| A22a.4  | Wrap batch 1                                                            | 12  | list shrinks         |
| A22a.5  | Wrap batch 2                                                            | 12  | list shrinks         |
| A22a.6  | Wrap batch 3                                                            | 12  | list shrinks         |
| A22a.7  | Wrap batch 4 (or remaining)                                             | 12  | list empty           |
| A22a.8a | Run `scripts/check-boundary.sh` (fast profile)                          | 10  | gate pass            |
| A22a.8b | Read its lint rows; fix anything this change introduced                 | 4   | no new findings      |

### A22b — v2-JSON audit beyond the allowlist (45 min)

| #      | micro-TODO                                                         | min | proof      |
| ------ | ------------------------------------------------------------------ | --- | ---------- |
| A22b.1 | Grep `encoding/json/v2` and `jsontext` imports in production files | 10  | list       |
| A22b.2 | Classify each against the two allowlisted test-support files       | 12  | table      |
| A22b.3 | Migrate or allowlist with rationale, part 1                        | 12  | gate green |
| A22b.4 | Part 2 + AGENTS note                                               | 11  | gate green |

### A23a — BuildFlow dupl-gate bump + gogenfilter consumer sweep, part 1 (100 min, other repos)

| #      | micro-TODO                                                     | min | proof                     |
| ------ | -------------------------------------------------------------- | --- | ------------------------- |
| A23a.1 | BuildFlow: bump the dupl-gate pin to v0.11.0 (repo: BuildFlow) | 12  | pin updated               |
| A23a.2 | BuildFlow: lane soak, note the result                          | 12  | note in the row           |
| A23a.3 | Read the per-repo checklist (F11)                              | 12  | checklist at hand         |
| A23a.4 | Consumer 1 → gogenfilter v3.8.0                                | 12  | build + tests green there |
| A23a.5 | Consumer 2                                                     | 12  | same                      |
| A23a.6 | Consumer 3                                                     | 12  | same                      |
| A23a.7 | Consumer 4                                                     | 12  | same                      |
| A23a.8 | Record results in the TODO row                                 | 6   | row updated               |

### A23b — gogenfilter consumer sweep, part 2 (100 min)

| #       | micro-TODO                                                                                         | min | proof             |
| ------- | -------------------------------------------------------------------------------------------------- | --- | ----------------- |
| A23b.1  | Consumer 5 → v3.8.0                                                                                | 12  | green there       |
| A23b.2  | Consumer 6                                                                                         | 12  | green             |
| A23b.3  | Consumer 7                                                                                         | 12  | green             |
| A23b.4  | Consumer 8                                                                                         | 12  | green             |
| A23b.5  | Consumer 9                                                                                         | 12  | green             |
| A23b.6a | Start build and test in consumers 1–5 (one background run per repo)                                | 6   | five runs started |
| A23b.6b | Start build and test in consumers 6–9 the same way                                                 | 6   | nine runs started |
| A23b.6c | Read all nine results; re-run only what failed (the runs themselves take longer in the background) | 12  | nine green        |
| A23b.7  | Strike the TODO row                                                                                | 4   | row struck        |

### A23c — Fleet audits (100 min)

| #       | micro-TODO                                                                  | min | proof                   |
| ------- | --------------------------------------------------------------------------- | --- | ----------------------- |
| A23c.1  | `filepath.Separator` matching audit, repos 1–3                              | 12  | findings list           |
| A23c.2  | Audit, repos 4–6                                                            | 12  | findings list           |
| A23c.3  | Audit, repos 7–9                                                            | 12  | findings list           |
| A23c.4  | Packageless `.go` sweep, first-party repos part 1                           | 12  | list                    |
| A23c.5  | Packageless sweep, part 2                                                   | 12  | list                    |
| A23c.6  | Add go-appkit to the corpus pins                                            | 12  | pin exists              |
| A23c.7a | TODO rows for the real findings of the `filepath.Separator` audit           | 12  | rows exist              |
| A23c.7b | TODO rows for the real findings of the packageless sweep and the corpus pin | 12  | every finding has a row |

### A23d — Installs (60 min)

| #      | micro-TODO                                                        | min | proof            |
| ------ | ----------------------------------------------------------------- | --- | ---------------- |
| A23d.1 | Multi-copy sweep, machine 1 (`~/go/bin`, `~/.local/bin`, profile) | 12  | list             |
| A23d.2 | Sweep, machine 2                                                  | 12  | list             |
| A23d.3 | Install the corrected binary into the nix profile (after A4 Q10)  | 12  | profile switched |
| A23d.4 | `art-dupl version --short` on PATH reports v0.11.0                | 12  | output           |
| A23d.5 | Strike TODO rows 28 and 31                                        | 12  | rows struck      |

### A24 — Windows lane (75 min)

| #      | micro-TODO                                                                                           | min | proof             |
| ------ | ---------------------------------------------------------------------------------------------------- | --- | ----------------- |
| A24.1  | Confirm `TestExitCodes_Process` green on the windows lane                                            | 5   | run log           |
| A24.2  | `ci.yml`: retire the GOEXPERIMENT env split, part 1                                                  | 12  | diff              |
| A24.3  | Part 2 + matrix simplification                                                                       | 12  | actionlint green  |
| A24.4  | One full green windows Test lane after the change                                                    | 12  | run green         |
| A24.5  | AGENTS paragraph on the historical env split                                                         | 8   | paragraph updated |
| A24.6a | Watch the windows Test lane run until it completes (the queue wait is background); save the run link | 12  | run link saved    |
| A24.6b | Strike TODO rows 85 and 136, with the run link as evidence                                           | 12  | rows struck       |

### A25 — Branch protection + failure notifications (45 min, owner action)

| #     | micro-TODO                                                         | min | proof           |
| ----- | ------------------------------------------------------------------ | --- | --------------- |
| A25.1 | Apply recipe M20: required checks = the six gate job display names | 12  | settings screen |
| A25.2 | Failure notifications on                                           | 12  | settings screen |
| A25.3 | Prove a red run blocks merge                                       | 12  | observed        |
| A25.4 | AGENTS note; strike the TODO row                                   | 9   | row struck      |

### A26a — `.buildflow.yml` deleter forensics (50 min)

| #       | micro-TODO                                                                                | min | proof                 |
| ------- | ----------------------------------------------------------------------------------------- | --- | --------------------- |
| A26a.1  | Reconstruct the two deletion windows from commit and file mtimes (`8ce90a47`, `57782482`) | 12  | timeline              |
| A26a.2  | Daemon and pipeline logs for both windows                                                 | 12  | log lines             |
| A26a.3  | List actors active in each window                                                         | 12  | candidate list        |
| A26a.4a | Write-up: the timeline and the most likely actor                                          | 8   | draft                 |
| A26a.4b | Add the guard proposal to the write-up                                                    | 6   | doc in `docs/status/` |

### A26b — Pre-commit brick triage + sqlite policy (88 min)

| #       | micro-TODO                                                                                                       | min | proof                                   |
| ------- | ---------------------------------------------------------------------------------------------------------------- | --- | --------------------------------------- |
| A26b.1  | Triage the file-size-check class (81 findings): fix, threshold, or exempt                                        | 12  | decision per group                      |
| A26b.2a | `pnpm audit` in `website/`: list the 11 advisories with the fixed version of each                                | 10  | list                                    |
| A26b.2b | Apply the bumps to the fixed ranges; `pnpm install` and `astro build` (the install wait is background)           | 12  | zero advisories, or exemptions recorded |
| A26b.3a | Name the two tools the hook summary does not list (full summary, or `buildflow --format finding` on a quiet box) | 6   | tool list                               |
| A26b.3b | Triage the cue-vet finding (ci.yml / cue-policy schema) and what the fifth tool reports                          | 12  | green or exempt                         |
| A26b.4  | Triage the docs-gates class (3 red)                                                                              | 12  | green or exempt                         |
| A26b.5  | Manual commit goes through the BuildFlow hook without `--no-verify`                                              | 12  | commit created                          |
| A26b.6  | sqlite resume-DB policy doc (single instance, `busy_timeout`)                                                    | 12  | doc                                     |

### A26c — pma auto-commit blind spot (40 min, repo: pma)

| #       | micro-TODO                                                     | min | proof        |
| ------- | -------------------------------------------------------------- | --- | ------------ |
| A26c.1  | Reproduce: a format-only change committed without its hook run | 12  | repro        |
| A26c.2  | Proposal: post-format hook or debounce                         | 12  | proposal doc |
| A26c.3a | Write the upstream issue (repo: pma)                           | 8   | issue text   |
| A26c.3b | File it; update the TODO row                                   | 8   | issue link   |

### A27a — ADR-0029 rollout checks + NOT-ADOPTED re-review (90 min)

| #       | micro-TODO                                                         | min | proof           |
| ------- | ------------------------------------------------------------------ | --- | --------------- |
| A27a.1  | `check --baseline-version-must-match` exercised on a real baseline | 12  | run recorded    |
| A27a.2  | The mismatch notice printed on the default path                    | 12  | stderr captured |
| A27a.3  | Docs match the behavior (HOW_TO_USE, website)                      | 12  | docs gate green |
| A27a.4  | Re-review NOT-ADOPTED libs 1–2 against their flip triggers         | 12  | verdicts        |
| A27a.5  | Libs 3–4                                                           | 12  | verdicts        |
| A27a.6  | Lib 5 + `docs/review/libs/index.html` ledger rows                  | 12  | rows updated    |
| A27a.7a | Run `python3 scripts/citation-sweep.py`                            | 10  | report          |
| A27a.7b | Fix every stale citation it names; re-run                          | 8   | exit 0          |

### A27b — Linter Pareto re-review (50 min)

| #       | micro-TODO                                                  | min | proof        |
| ------- | ----------------------------------------------------------- | --- | ------------ |
| A27b.1  | Run the lint-config audit over the 106 enabled linters      | 12  | report       |
| A27b.2  | Judge the noisy candidates, part 1                          | 12  | verdicts     |
| A27b.3  | Part 2                                                      | 12  | verdicts     |
| A27b.4a | Draft the new AGENTS "Linter Pareto" note from the verdicts | 8   | draft        |
| A27b.4b | Replace the old note in AGENTS.md                           | 6   | note current |

### A27c — Trends-proposal cross-repo cite verification (75 min)

| #       | micro-TODO                                                                         | min | proof             |
| ------- | ---------------------------------------------------------------------------------- | --- | ----------------- |
| A27c.1a | Verify the BuildFlow `file:line` cite in `execution/pipeline_phases_2.go`          | 12  | cite checked      |
| A27c.1b | Verify the cite in `execution/timings_setup.go` and the step name `art-dupl`       | 12  | each cite checked |
| A27c.2  | Verify the overview cites                                                          | 12  | checked           |
| A27c.3  | Verify the go-compliance cites                                                     | 12  | checked           |
| A27c.4  | Query the real state DB: `SELECT count(*) FROM step_outputs WHERE step='art-dupl'` | 12  | number recorded   |
| A27c.5a | Amend the proposal appendix, part 1: mark the firsthand claims                     | 8   | markers set       |
| A27c.5b | Part 2: mark the explorer claims; correct what A27c.4 contradicted                 | 7   | appendix updated  |

### A27d — Benchmark baseline regen (50 min)

| #       | micro-TODO                                                              | min | proof               |
| ------- | ----------------------------------------------------------------------- | --- | ------------------- |
| A27d.1  | Run the guarded benchmarks after A15                                    | 12  | results             |
| A27d.2  | `benchstat` old vs new                                                  | 12  | table               |
| A27d.3  | Write `docs/benchmarks/<date>-deps.md`                                  | 12  | file                |
| A27d.4a | List the benchmarks whose change is intended (from the benchstat table) | 4   | list                |
| A27d.4b | Refresh the committed baselines for those; leave the rest               | 10  | baselines committed |

### A29a — ROADMAP quick wins 1 (75 min)

| #      | micro-TODO                                                            | min | proof           |
| ------ | --------------------------------------------------------------------- | --- | --------------- |
| A29a.1 | README before/after example (loop-skeleton detection)                 | 12  | example renders |
| A29a.2 | README build check + mobile view                                      | 12  | page fine       |
| A29a.3 | `scripts/ledger-diff.sh`: new `-t 1` groups vs `SELF_CLEAN_LEDGER.md` | 12  | script runs     |
| A29a.4 | Its self-test + AGENTS mention                                        | 12  | self-test green |
| A29a.5 | HOW_TO_USE: `-f/--files` stdin semantics (stdin + positional combine) | 12  | section present |
| A29a.6 | Strike ROADMAP/TODO mentions                                          | 5   | rows updated    |

### A29b — Suffix-tree micro-benchmark trio + A/B runner (65 min)

| #      | micro-TODO                                                 | min | proof            |
| ------ | ---------------------------------------------------------- | --- | ---------------- |
| A29b.1 | Micro-benchmark 1 (`FindDuplOver`)                         | 12  | runs             |
| A29b.2 | Micro-benchmark 2 (parallel search)                        | 12  | runs             |
| A29b.3 | Micro-benchmark 3 (tree build)                             | 12  | runs             |
| A29b.4 | `scripts/bench-ab.sh`: two binaries, one corpus, benchstat | 12  | script runs      |
| A29b.5 | Docs in `docs/benchmarks/README.md`                        | 5   | documented       |
| A29b.6 | Alloc budgets unchanged or justified                       | 12  | alloc-gate green |

### A29c — Performance optimization guide (40 min)

| #       | micro-TODO                                                                    | min | proof         |
| ------- | ----------------------------------------------------------------------------- | --- | ------------- |
| A29c.1  | Outline + first half (`--workers`, `--search-workers`)                        | 12  | draft         |
| A29c.2  | Second half (`--incremental`, `--cache-dir`, `--timing`) with the k8s numbers | 12  | draft         |
| A29c.3a | Website page for the guide + link from HOW_TO_USE                             | 8   | page and link |
| A29c.3b | `astro build`; fix what it flags (the install and build wait is background)   | 8   | site builds   |

### A30a — Website: social preview (50 min)

| #       | micro-TODO                                                                              | min | proof             |
| ------- | --------------------------------------------------------------------------------------- | --- | ----------------- |
| A30a.1  | OG image asset                                                                          | 12  | asset committed   |
| A30a.2  | `og:` / `twitter:` meta in the layout                                                   | 12  | tags rendered     |
| A30a.3  | Sitemap + canonical URLs                                                                | 12  | sitemap served    |
| A30a.4a | Merge; watch the Deploy Site workflow until it completes (the queue wait is background) | 8   | Deploy Site green |
| A30a.4b | Open the deployed preview: OG tags in the page source, sitemap reachable                | 6   | preview renders   |

### A30b — Website: budgets + Dependabot (65 min)

| #       | micro-TODO                                                                    | min | proof         |
| ------- | ----------------------------------------------------------------------------- | --- | ------------- |
| A30b.1  | `lighthouserc.json` budgets defined                                           | 12  | file          |
| A30b.2  | Lighthouse CI wired into a workflow                                           | 12  | workflow runs |
| A30b.3  | Fix or set realistic budgets from the first run                               | 12  | run green     |
| A30b.4  | Dependabot for `website/` deps                                                | 12  | config        |
| A30b.5a | Strike ROADMAP row L103 (Lighthouse budgets) with the config path as evidence | 6   | row struck    |
| A30b.5b | Strike ROADMAP row L106 (Dependabot) the same way                             | 6   | rows updated  |

### A31 — Mutation-testing spike (100 min)

| #      | micro-TODO                                                                      | min | proof               |
| ------ | ------------------------------------------------------------------------------- | --- | ------------------- |
| A31.1  | Pick the tool (greblins if it reads Go 1.27), install, smoke run                | 12  | one mutant reported |
| A31.2  | Full run on `suffixtree/`                                                       | 12  | report              |
| A31.3  | Second package (`hash/`)                                                        | 12  | report              |
| A31.4  | Third (`job/`)                                                                  | 12  | report              |
| A31.5  | Fourth (`syntax/`)                                                              | 12  | report              |
| A31.6  | Triage survivors, part 1: real test gaps                                        | 12  | list                |
| A31.7  | Triage, part 2: equivalent mutants                                              | 12  | list                |
| A31.8a | Decide from the triage lists: a flake-check lane on the clean packages, or drop | 8   | decision written    |
| A31.8b | Update the ROADMAP row with the decision                                        | 8   | row updated         |

## 8. Owner decisions needed (questions are not tasks)

Each row blocks the tasks in the last column. The recommendation is what I would do; the plan proceeds on the recommendation only where the row says so.

| #   | Question                                                                                                                                   | Recommendation                                                                                                                                                | Unblocks      |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------- |
| Q1  | Hook wiring: set `core.hooksPath=.githooks` for this repo now (and fleet-wide later)? What happens to BuildFlow's `.git/hooks/pre-commit`? | Local `hooksPath` now; the tracked hook runs first; BuildFlow's hook demoted to warn-only; triage its five finding tools (98 findings at error on 2026-12-17) | A5, A26b      |
| Q2  | `--json-out`: root-only as shipped, or also on `check` and `stats`?                                                                        | Also on both, next release                                                                                                                                    | A11           |
| Q3  | Should the threshold and the test-inclusion setting join the analyzer policy fingerprint (baseline `-t` mismatch)?                         | Yes in v0.12 with a migration note; `--baseline-version-must-match` default-on afterwards                                                                     | ADR follow-up |
| Q4  | jsonv2 daemon-hardening fleet decision, and who deleted `.buildflow.yml` twice?                                                            | Keep the `pipelineconfig` gate as the invariant; fund one forensics hour                                                                                      | A26a          |
| Q5  | Subagent dispatch policy for this repo (task M34)                                                                                          | Record "zai `glm-5.3-flash`, one probe dispatch before any fan-out" in AGENTS                                                                                 | —             |
| Q6  | file-size-check: split the offenders or raise the threshold for tests?                                                                     | Split the three non-test offenders; threshold for `_test.go`                                                                                                  | A19b          |
| Q7  | docs-gates regime: extend the verdict marker list, standardize the banner, add a next-due guard?                                           | One upstream issue (repo: docs-gates) asking for all three                                                                                                    | A21c          |
| Q8  | erraudit: sponsor an `extension` recognizer for `duplerrors`, or keep `--disable generic_return`?                                          | Keep the disable; code the `capture.go` `errors.Join` seam                                                                                                    | A22a          |
| Q9  | Create `LarsArtmann/nur-packages` for the goreleaser nix pipe?                                                                             | No; keep `skip_upload: true` and the in-repo flake                                                                                                            | —             |
| Q10 | Install the corrected binary into the nix system profile, and sweep other machines for stale copies?                                       | Yes, right after v0.11.0                                                                                                                                      | A23d          |
| Q11 | Branch protection with the six gate jobs as required checks, plus failure notifications?                                                   | Yes                                                                                                                                                           | A25           |
| Q12 | Trends dashboard Q1–Q4 (store, engine, depth, retention)                                                                                   | No decision before A27c verified the proposal's cites                                                                                                         | A27c          |
| Q13 | Release shape: v0.11.0 (minor) now, or a v0.10.1 patch?                                                                                    | v0.11.0: `--json-out` and the new filter categories are features                                                                                              | A3            |
| Q14 | Is the four-minute combined mode on go-appkit-scale repos a supported use case?                                                            | Yes; A28 runs this cycle                                                                                                                                      | A28           |
| Q15 | May the jsonv2 recurrence ledger leave AGENTS.md for `docs/history/`?                                                                      | Yes                                                                                                                                                           | A12.6–A12.7   |
| Q16 | `emit-suppressed-accepted` default flip (plan T06/T18)?                                                                                    | Keep `false`; revisit when a consumer asks                                                                                                                    | —             |
| Q17 | Does `--include-generated all` include the new `deepcopy` and `swagger-doc` categories?                                                    | Yes                                                                                                                                                           | A2            |
| Q18 | Gates under load: tolerate with a timeout knob, or fail loudly when the box is saturated?                                                  | Fail loudly; the `pgrep` preflight is the escape hatch                                                                                                        | A20b          |

## 9. Not planned in this cycle, and why

- **ROADMAP architecture items**: TypeScript/JavaScript and Python support, LSP server mode, watch mode, Web UI, `art-dupl init`, plugin architecture, suffix array + LCP, per-file position offset map, winnowing pre-filter, CFG-based Type-3 detection, ML actionability, cross-language type matching. Each is a multi-week project that needs its own plan and evidence of demand.
- **Trigger-bound rows**: the toolsdk per-value validation hook (G11; file only when a fleet tool needs it), `anchor_id` in minimal JSON (pending consumer demand), Windows stdin cancellation (platform investment question), awesome-go submission (gated on a v1.0 tag).
- **Implementation before evidence**: incremental type checking and type-check caching wait for the A28 spike; parallel module loads stay behind a default of 1 until the A9 sweep shows a win.
- **Owner-only actions without a decision**: the trends dashboard build, the DescribeTable recipe in the deduplicate-code skill, the erraudit extension sponsorship.
- **Done, not to be re-planned**: GitHub #15 (`--json-out`), upstream golangci/dupl sync (0 commits behind).

## 10. How to tell the plan worked

When the 20% tier is done:

- [ ] The newest run of each of the six gate workflows is `completed / success`.
- [ ] `gh release view v0.11.0` exists and the Release run is green.
- [ ] A k8s-style tree reports zero `deepcopy.go` / swagger-doc clone groups and counts them as filtered.
- [ ] A commit with a `encoding/json/v2` import in `internal/jsonutil` is rejected by a hook that actually ran.
- [ ] `scripts/session-start.sh` exists and the last session ran it.
- [ ] `FEATURES.md` names the current release; `TODO_LIST.md` has no row that this plan found stale.
- [ ] The dated-live-report count is at or below 15 and the next docs-health and self-scan due dates are in the future.
- [ ] `art-dupl --timing` prints per-module type-load rows, the print wait/format split and a peak memory row.

## 11. Sources

- `TODO_LIST.md` (39 open rows, 14 owner-gated), `ROADMAP.md`, `FEATURES.md` — backlog digest subagent.
- `docs/status/2026-12-16_08-57_issue-15-json-out-render-target.md`, `docs/status/2026-12-16_02-54_type-aware-panic-fix-and-pin-restore.md`, `docs/status/2026-11-25_01-42_erraudit-generic-return-disposition-executed.md` — status-harvest subagent; `docs/status/2026-12-16_02-56_kubernetes-combined-mode-first-run.md` — previous session.
- CI runs `49755260806` (red) and `45355769903` (v0.10.0 release), `go list -m -u all`, `git rev-list` against `upstream/master`, `flake.nix`, `.goreleaser.yaml`, workflows, hooks — infra subagent and my own commands.
- GitHub #15 (closed), #16–#20 (open), gogenfilter#104 and tag `v3.8.0` — touch-point subagent and `gh`.
- Research reads were done by four read-only subagents on `zai/glm-5.3-flash`; nothing in this plan was written from memory alone.

## 12. Execution log

Started 2026-12-17 11:17 CET on the owner's instruction to execute the whole list. One row per macro task; a task is `done` only with the proof named in its micro table.

| Task          | State                                                                                                                                                                                       | Evidence                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A1            | done, verified on CI (Lint green in runs 50105102746 and 50109980079)                                                                                                                       | Root cause: gosec v2.30.0 false positive behind `len(x) == 0` guards (securego/gosec#1877, open). The five reads are provably safe; three carry a reasoned `//nolint:gosec`. `nix develop -c golangci-lint run ./...`: `0 issues.` First CI run `50034010164`: `Nix Flake Check` green, `Lint` red for the opposite reason (the Lint job's golangci-lint 2.15.0 lacks the finding, so `nolintlint` called the directives unused). Fix: the Lint job pins the flake's version (v2.16.0) and a new flake check `lint-version-pinned` fails on drift (canary: red with the pin at v2.15.0).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| A2            | done, verified locally, same push as A1                                                                                                                                                     | `go.mod` v3.8.0; flake `rev` `2c89a9b3` (the `v3.8.0` tag commit); `vendorHash` unchanged, the module FOD never contains the replaced module. `setupFilter` enables `FilterDeepcopy` and `FilterSwaggerDoc`; categories `deepcopy` and `swagger-doc`, both in `all`. 5 unit tests and 5 BDD specs (canary: red with the deepcopy entry disabled). k8s proof, three staging dirs at `b63bb470`: before 63 groups / 24 shown with 4 `deepcopy.go` and 2 swagger mentions; after 59 / 21 with 0 and 0; `stats` counts `deepcopy-gen: 26 files` and `swagger-doc: 3 files` as filtered. Website builds (15 pages); fresh suite 35 of 35 packages ok; `go mod verify` clean.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| A10           | done, verified locally and on CI (run 50109980079: ubuntu and windows Test green after the clock fix)                                                                                       | A10.1-A10.3: `TestTypeAware_EmptyFileIsReportedAndSurvived` (0-byte file end to end), `TestTypeAware_EmptyAndVanishedFilesAreSkipped`, `TestParsePreloaded_IncompleteASTReturnsError`; canary: guard removed, nil-pointer panic. A10.4: `--verbose` summary with `golang.TypeSkip*` reasons (test file, other platform, 0-byte, removed, unreadable). A10.5/A10.6: `report.csv` was 0 bytes in every `--all` run and now holds the CSV statistics report; `TestRunAllModes_Integration` requires every report non-empty, `TestRunAllModes_ReportsCarryTheClones` requires both clone groups in each format. A10.7: 20 runs before the fix: text, simple-json, plumbing, sarif, html in 2 orderings (11 against 9), json in 20. A10.8: after the hash tie-break in `printer.SortCloneGroupKeys` and in the comparator factory: 20 runs (all inside one second) byte-identical in text, simple-json, plumbing, sarif, lsp, csv, html, json identical once its `timestamp` is removed; two runs 1.5 s apart differ raw in exactly json, sarif and csv (their clocks) and are identical in all 8 formats once the clock is normalized; `TestRunAllModes_OutputIsDeterministic` (6 runs, 7 formats), canaried. A10.9: `TestJSONOutWithEveryPrimaryFormat` (text, `--json`, `--simple-json`, `--plumbing`, `--html --html-out`), `-a --explain --rich-text` and `-a` without sidecar pinned. A10.10: `rejectSameDestination` backs both collision checks; json-out report item 27 struck. Gate: race green on cmd, printer, printer/stats, syntax/golang, job; golangci-lint 2.16.0 `0 issues.`; boundary gate OK.                                                                                                                                                                                                                                                                                                                                                                                              |
| A7            | done, verified, pushed in `ad9ac87f`, #17 closed                                                                                                                                            | Two deliberate deviations from the micro table: per-module rows live on `runTiming` reached through ctx (`runTimingFrom`) because they carry file counts, which the duration map of stage keys cannot hold (A7.1), and wait and format are two rows, `search-wait` and `print`, instead of one composite row (A7.5). A7.2/A7.3: `LoadTypeAwareDataWithObserver`, existing callers untouched; one tick per module in plain and combined mode. A7.4: `job.MarkSearchDrained` is set by the FIRST drain (`printDupls`, or `drainMatches` under `--json-out`). A7.6: `getrusage` high-water mark in `cmd/peakmem_unix.go` (bytes on darwin, KiB elsewhere), row omitted on Windows; more accurate on macOS than `MemStats.Sys`. A7.7: rows slowest first, top 10, `and N more modules`, `N/M files typed`. Proof on a real tree (k8s `component-base`, `mount-utils`, `metrics` with `--type-aware --timing`): `type-load 1m34s` with `component-base 1m15s 122/187 files typed`; `search 79ms` = `search-wait 76ms` + `print 4ms`; `peak memory 231 MiB`. Tests: `TestRecordPrintPhaseSplitsWaitFromFormat` (canary: without the mark the report says `search-wait = 0s`, `print = 40ms`), `TestTimingListsEveryTypeLoadModule` (two `go.mod`, two rows and two ticks; canary: 0 rows), `TestPrintTypeLoadRows`, `TestTimingFlagPrintsStageReport` (peak row non-zero). Cross-builds windows and darwin OK, self-scan `-t 5` 0 shown, no dead directive. Docs: HOW_TO_USE, FEATURES (2 rows), website `cli-flags.mdx`, CHANGELOG; close comment for #17 passes the voice checker.                                                                                                                                                                                                                                                                                                                                                                                                                            |
| A4            | done, verified locally                                                                                                                                                                      | 18 decisions recorded in `TODO_LIST.md`: the struck "Owner decision packet" row carries one `DECIDED by recommendation` line per question and says the owner was absent and can override by editing the row; Q12 is `DEFERRED` until A27c. The AGENTS.md "Session tooling note" is replaced by the Q5 decision. Rows for A1, A2 and A7 struck DONE; new open row for the starved macOS lane. Docs gate `go test ./cmd/ -run 'DocsHealth\|Docs'` green.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| A5            | done, verified in a scratch clone                                                                                                                                                           | `git config core.hooksPath .githooks` is set for this repo (local config, not tracked). `.githooks/pre-commit` now runs three fail-closed checks: the jsonv2gate test, the go-line pin, and the disabled-linters guard in its new `--check` mode (`scripts/check-disabled-linters.sh`). Scratch clone `~/.cache/art-dupl-a5/clone`: a clean commit passes; a poisoned `pkg/enum/enum.go`, a flipped go line and a re-added `tagliatelle` each exit 1 with HEAD unmoved. The AGENTS.md recurrence #12 paragraph states the resolved state.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| A6            | done, verified on the real tree and in a scratch clone, #18 closed                                                                                                                          | `scripts/session-start.sh` (first commit `4955d4bc`, pushed with `2a8957ce`): HEAD and dirty count, jsonv2gate, live BuildFlow pipelines, `.buildflow.yml` with both skip steps, hook wiring. Real tree at 18:07: five lines and exit 0, and it named a live `buildflow --build-mode full`. Scratch clone: a poisoned enum.go, a deleted `.buildflow.yml` and a lost skip step each exit 1 with the restore hint; an unset `core.hooksPath` warns and exits 0. Listed first in the AGENTS.md Build & Test block. GitHub #18 closed 2026-12-17.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| A10 follow-up | done, verified on CI                                                                                                                                                                        | CI run 50105102746 caught the determinism test comparing SARIF and CSV with their one-second clock (20 binary runs had finished inside one second, which hid it). The line stripper became `stripRunClock` (RFC3339 timestamps and the CSV analysis-time row), pinned by `TestStripRunClock`; two binary runs 1.5 s apart differ raw in exactly json, sarif and csv and are identical in all 8 formats without the clock.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| A11           | done, verified, pushed in `b8ec88f5`; CI run 50155866910 green on every lane (macOS on rerun attempt 2)                                                                                     | `--json-out` is honored by `check` and `stats`; both used to reject the flag as unknown. `printCheckReport` (`cmd/baseline_cmd.go`) and `printStatsReport` (`cmd/stats.go`) render stdout and the sidecar from the groups already built, so there is no second scan; the sidecar equals `check --json` with the `baseline` block, and `stats --format json`. `--json-out -` is refused on every command (exit 2), `check` refuses its baseline path, `stats` its `--output-file`. Pinned by `TestCheckJSONOutCarriesBaselineSplit`, `TestCheckJSONOutRefusesTheBaselinePath`, `TestStatsJSONOutCarriesTheStatsDocument`, `TestStatsJSONOutRefusesTheOutputFilePath`, `TestJSONOutDashIsRejectedEverywhere`; five canaries in the scratch clone, each removing one behavior, all failed their test. Binary: sidecar group hash `ceb531cef794f1e9` equals `check --json`, gate exit 1. Docs: HOW_TO_USE, website flag row, FEATURES, CHANGELOG. Report items 3 to 6, 12 to 15, 17, 20 and 23 of the json-out report are closed with evidence.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| A12           | done, verified, pushed in `0a72d8b1`; CI run 50164134047 green on all eight jobs                                                                                                            | FEATURES: header names v0.10.0 and the 2026-12-17 date, the "Version Subcommand" row (cut off after `[--json`) is complete, the provider row names `DetectV2` and `FilesScanned`. README output-format table lists `--json-out` and `--html-out`. TODO_LIST: three stale rows struck (the v0.10.0 release row, whose real demand was the missing upgrade note: it was added to the 0.10.0 CHANGELOG section and the GitHub release notes; the analyzer-policy question, decided as Q3 with a v0.12 row for the implementation; the go-line alignment row), three residuals resolved (json/v2 fleet audit: new open row; BuildFlow warnings budget: obsolete, BuildFlow's config carries none on master or origin; PATH re-verify: binary verified at `0e03d4804`, symptom check stays open), 22 open rows and 2 struck rows added so every plan task maps to a row. ROADMAP stamp, 9 ideas marked as graduated. AGENTS.md diet: the jsonv2 ledger (L423 to L517) and the toolchain blockquote (L68 to L150) moved VERBATIM to `docs/history/jsonv2-recurrence-ledger.md` and `docs/history/go-toolchain-and-json-engine.md` (substring-proven), replaced by four compact rule bullets that also carry the rules hidden in the ledger (the `a-h/parse` dependency rule, per-file restore sources, the forensic lessons); a whitespace-normalized comparison proves the rest of the file changed in whitespace only. `wc -l`: 544 to 260. `docs/status/README.md`: 19 unindexed reports added, 7 dead links repointed to `archived/`. Citation sweep: 8 citations re-pointed (they had named lines that since held other text), 9 reports, 0 stale; every count gate green. **Deviation:** the line target is met, the byte weight fell only from 145 KB to 126 KB, because the remaining weight is single-line design rationale in Known Limitations (templ 5.4 KB, actionability 5.2 KB, accept directive 4.2 KB), which the file's doctrine keeps there; a second wave is an owner call (TODO_LIST row). |
| A13           | done, verified                                                                                                                                                                              | First scan (`scripts/self-scan.sh`, `-t 1 --type-aware`, no BuildFlow pipeline running): `Detected 1417 clone groups, 4 shown (1097 non-actionable, 316 filtered suppressed)`. Three groups were three windows of one twin: `GitignoreMatcher.IsIgnored` and `IsIgnoredDir` duplicated the ~30-line rule loop; extracted into `isIgnored(path, dirIncludesSelf)`, the two one-line pattern wrappers removed, race suites of `cmd`, `hash`, `internal/gitignore` and `pkg/provider` green. The fourth was a lone `if !v { continue }` statement in `cmd/report_paths.go` and `hash/file_detector.go`; accepted with a bare directive above each twin (no pattern can see the branch keyword, the bridge to `domain.CloneNode` keeps the base type only), recorded as the new-pattern candidate row "Actionability: a lone guard-continue statement". Re-scan: `Detected 1414 clone groups, 0 shown (1097 non-actionable, 317 filtered suppressed)`. Ledger section `## 2026-12-17` in `docs/SELF_CLEAN_LEDGER.md`; the AGENTS.md cadence bullet reads "Last sweep 2026-12-17 (1414 detected, 4 shown → 0); next due 2027-01-17" (same line count, so the line-numbered citations hold). Found and fixed on the way: the boundary gate's lint stage could not fail on lint warnings (`buildflow -s golangci-lint` exits 0 on warning-severity findings; reproduced in a scratch clone, exit 69 with `--fail-on warning`), so the gate passes that flag now. The directive line itself had raised a `varnamelen` finding in `hash/file_detector.go` (`fh` became `fileHash`); the CI-pinned golangci-lint v2.16.0 reports `0 issues.` on the whole tree.                                                                                                                                                                                                                                                                                                                                                     |
| A14a          | done, verified                                                                                                                                                                              | Cadence count at the start of the pass: 19 dated live reports. Harvest: the open items of the four reports are rows in `TODO_LIST.md` (the k8s follow-ups row, the BuildFlow preflight row, the type-load row's real-signal part, the docs-health drain row); items this plan already carries are referenced, not duplicated. Annotation: every numbered item of the four reports carries a dated verdict (53, 65 and 35 verdicts in the 08:57, k8s and erraudit reports, the rest in the 02:54 report), and `audit-all` reads 0 unharvested items in live reports. Archive: `dcb65e5a` moved the four with the tool's banner, four rows in `MANIFEST-2026-12-18.md` and README paths; the count line read 552 snapshots after that wave. The pass crossed midnight, so 203 verdict markers were re-dated from 2026-12-17 to 2026-12-18.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| A14b          | done, verified                                                                                                                                                                              | A14.3b, A14.8, A14.9: the erraudit report and three further reports were archived in part 1 (`dcb65e5a`). Second wave on 2026-12-18: the fifteen older reports of 2026-11-15 to 2026-11-25 carry a dated verdict on all 607 items and 33 owner questions (annotate gate clean over 6,503 struck items, routing green), archived in `22244ce9` with banners, fifteen manifest rows and README paths; the count line reads 568 snapshots (306 A, 23 A-lite, 239 B) after the status index's January narrative joined the archive as a regime-B snapshot. A14.11: the battery is green on nine of ten gates (cadence ARCHIVE-HEALTHY and PURGE-HEALTHY; `audit-all` red for its recorded reason, 0 in the live corpus). A14.12: the AGENTS.md cadence line names 2027-01-18. A14.10a: 28 undated legacy reports are listed (none indexed, three hold 34 open checkboxes). A14.10b and A14.10c: decided by recommendation and applied (the owner was not present): the 28 undated reports and one loose text file moved to `docs/status/archived/legacy-undated/` with a manifest table, three checklists checked and bannered, the stats proposals parked, `2026-10-05_pass-verdicts/` left in place. Code proof for the drain's one Go test change (`.crush/a14-verify.sh`, load limit 45): three canaries (a dropped count analysis fails the one-analysis test, an ignored cancellation fails the drain test, a starved build fails with its named cause), the shuffled cmd race suite, golangci-lint at 0 issues and the full boundary gate on 35 packages; pass 6, fail 0, at 08:20.                                                                                                                                                                                                                                                                                                                                                                                                                    |
| A22b          | done, verified                                                                                                                                                                              | List: outside `vendor/` exactly two production files import `encoding/json/v2` (`internal/testutil/assert.go` and `internal/testutil/bdd_runners.go`, both allowlisted with their rationale) and no file imports `encoding/json/jsontext`; 28 `_test.go` files import the v2 package. Table by use, counted per import alias: 61 `Unmarshal` calls decode CLI output across the 28 files; 15 `Marshal` calls in five files (`bdd/configuration_file_test.go`, `domain/clone_ref_test.go`, `domain/domain_test.go`, `domain/enums_test.go`, `printer/finding/finding_test.go`) encode fixture types, none carrying a `time.Duration`; the gate's own test names the type only as text it scans for. Disposition: tolerated by rule, nothing migrated: the gate skips `_test.go` files (the suffix check in the walk of `internal/jsonv2gate/jsonv2gate_test.go`), a test defines no wire format, and the v2 decoder is the stricter reader; the note is in AGENTS.md. The one non-Go hit, `reports/jscpd-report.json`, is an ignored artifact of 2026-08-12.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| A24           | done, verified on CI (run 50259747623 on `7af38f97`)                                                                                                                                        | A24.1: `TestExitCodes_Process` green on the windows lane in run `50249103890`. A24.2/A24.3: `7af38f97` removes the job-level `GOEXPERIMENT` expression and the matrix include from the Test job; actionlint clean. A24.4: the windows job is `success` in all three attempts of run `50259747623` (08:45, 09:01 and 09:07 UTC), each with `Test` and `Race Test` green. A24.5: the AGENTS.md bullet. A24.6b: TODO row G9 struck with the run id. **Finding that changed the record: the split never split.** `matrix.goexperiment == 'false' && ''                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| A26a          | done, verified; the deleter itself is not identified (report `docs/status/2026-12-18_15-55_buildflow-yml-deleter-forensics.md`)                                                             | A26a.1: both windows rebuilt from the BuildFlow database with per-phase times. `8ce90a47` (2026-11-15 12:37:13 CET) and `57782482` (2026-11-23 01:40:31 CET) each delete the file 71 s and 93 s after a full pipeline started, bundled with the go-auto-upgrade damage; neither adds a replacement file, so neither is a rename. A26a.2: no daemon or pipeline logs survive (stored outputs are counts only, no session store from November). A26a.3: actors table. Excluded at source level: BuildFlow's code at `1d474a0` (every remove/rename site, every config path resolver, every git subcommand) and the auto-commit daemon (399 commits: it undercounts by exactly its deletions and commits a lone deletion, so the file was gone within about one poll of each commit); the launcher has no wrapper. Not excluded: sessions and the keyboard. A26a.4a/4b: the report, with a guard section. Probe with today's binary: four steps ran and left the file; two refused to run; one name was void. 14 real runs since 2026-12-16 left the file intact. Guard added: `.githooks/pre-commit` runs the `internal/pipelineconfig` test as its fourth check; scratch-clone proof (clean and restored trees commit, missing file and lost skip step are refused with HEAD unmoved). Withdrawn inference: that the file had to be gone before go-auto-upgrade's detect phase (it presupposes the skip was honoured in fix mode by the November binaries, which no run can show). Routed: upstream ask for a start-of-run config log line (BuildFlow upstream TODO row). On the way: the A14a, A14b and A22b log rows were found in the overview table and moved here.                                                                                                                                                                                                                                                                                                                                    |
| A15           | done, verified on CI (run 50467553555 on `0c1d6db0`: Lint, Test on ubuntu, macOS and windows, Coverage, Fetchability, Self-Analysis and Nix Flake Check; Performance Tests run 50467553586) | A15.1: the nine lines at the pushed head (templ v0.3.1118, lipgloss/v2 v2.1.1, ginkgo v2.38.0, gomega v1.46.0, go-diff v1.4.5, pflag v1.1.0, xxh3 v1.2.1, x/sync v0.25.0, x/tools v0.54.0). A15.2: `github.com/a-h/parse v0.0.42` on both sides (go.mod line 104 and line 6 of templ v0.3.1118's go.mod), re-read 2026-12-19. A15.3 to A15.6: build, generated-only templ diff, the fresh suite and the goldens were green locally on 2026-12-18 and are green in the three Test lanes and Coverage. A15.7: the `alloc-gate` check is green in the local `nix flake check` on `0c1d6db0`. A15.8: Performance Tests runs 50459159954 and 50467553586 green (that job only warns, see A17). A15.9: the refresh took two steps. `1d09d610` kept the old `vendorHash`, which held locally only because Nix trusts a module directory that already exists; `go mod tidy` on 2026-12-19 dropped the unused `klauspost/cpuid/v2` requirement, the true hash moved to `sha256-bj/3h2ebWGpENvtV716Rrgc8GJ0FKDk0rG8uHO2LeGs=` (commit `9bbfbbf4`), and Nix Flake Check is green on `0c1d6db0`. A15.10: the changelog entry under Chore. **Finding that changed the record: `go get` does not prune.** The push of `1d09d610` failed the Lint job on 68 stale `go.sum` lines; the boundary gate now runs `go mod tidy` and fails on a change.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| A16           | done, verified on CI (run 50467553555 on `0c1d6db0`; issue #19 closed 2026-12-19)                                                                                                           | A16.1: `cmd/tree_identity.go` (75 lines): `git rev-parse --short HEAD` plus `git status --porcelain` for the crawl root, a five-second timeout per call, empty outside git or without the binary. A16.2: the footer reads `[art-dupl <version>, tree <sha>]` on all three summary lines (seen live in the clone gate's own output on `0c1d6db0`); JSON has a top-level `tree` field (`omitzero`, so the bytes are unchanged when it is empty); HTML has a tree badge. A16.3: `baseline.File.Tree` holds `{rev, dirty}`, recorded and never compared. A16.4 and A16.5: `cmd/tree_identity_test.go` (443 lines) covers clean, dirty, a file as crawl root, a repository without commits, git missing, outside git, the real-repository footer, a legacy baseline without the field, and a baseline from another commit passing both check paths; green in `go test -count=1 -race ./...` on a clean worktree and in the three Test lanes. **Finding at the gate: the tests need a `git` binary, which the nix sandbox lacks**, so the first `nix flake check` failed six subtests; the flake's test and race checks now provide `git`, and the tests skip with a reason where it is absent (both paths run by hand). A16.6: CHANGELOG line 45, HOW_TO_USE section 5, a FEATURES row in the CI Integration table. 19 files, 992 insertions; lint 0 issues.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| A17           | done, verified on CI (four of four gate workflows green on `0c1d6db0`: CI 50467553555, Architecture Lint 50467553511, Clone Detection 50467553582, Performance Tests 50467553586)           | A17.1: five `go-version-file: go.mod` steps in `ci.yml` and one in `art-dupl-check.yml` (pushed in `440bea34`); arch-lint and performance dropped their hand-written `1.27.1` pins. A17.2: the Lint job is green in runs 50459159927 and 50467553555. A17.3: the snapshot release succeeds (`goreleaser release --snapshot --skip=publish,docker,sign`, syft borrowed from nixpkgs: five binaries, five archives with SBOMs, six packages, checksums; 3 min 29 s). `goreleaser check` reports the configuration valid with three deprecation notices kept by decision (`brews`, `dockers`, `docker_manifests`); recorded as the owner-gated TODO row "Migrate the two deprecated goreleaser pipes" (the owner was not present; revisit on the owner's word). Signing and image steps are CI-proven only, since this machine has no cosign and no docker. A17.4: the `-a` non-empty assertion is `TestRunAllModes_Integration` (`cmd/cmd_integration_test.go:300`), unskipped in the Test lane. A17.5: four gate workflows run per push; Lint Config Guard is path-filtered to its two files and Deploy Site is automation, so the plan's "six green runs" is four here by construction. **Finding that changed the record: the three red days had two causes, both on the generator side.** The workflows installed `templ@v0.3.1020` and regenerated `printer/report_templ.go` with two calls the v0.3.1118 runtime removed (Test and Coverage red), and `go mod tidy` pruned 68 lines that CI then diffed against (Lint red). Beyond the plan: the Clone Detection gate was hollow (a `--output-dir` flag `check` never had, behind `\|\| true`; `@latest` instead of the commit; no baseline file) and is real since `440bea34` (`.art-dupl-baseline.json`, zero groups at `-t 15`); `scripts/ci-green.sh` replaces the hand-rolled poll; AGENTS.md carries the six facts.                                                                                                                             |
| A19a | done, verified on CI (four of four gate workflows green on `ca34ae82`: CI 50511846201, Architecture Lint 50511846235, Clone Detection 50511846261, Performance Tests 50511846226) | A19a.1: `SuppressionConfig`, `buildSuppressionConfig`, `shouldSuppressGroup`, `minCloneTokenCount` and `minCloneLineCount` move, plus the four suppression-only tests. A19a.2: new `cmd/run_suppression.go` (121 lines) and `cmd/run_suppression_test.go` (242 lines); `cmd/run_output.go` shrinks from 335 to 221 lines; build green. A19a.3: the plan's `-run DocsHealth` matches NO test by name (exit 0 with nothing run), the real count gates are `TestActionabilityPatternCountsMatchDocs`, `TestCLIFlagCountMatchesDocs`, `TestNodeTypesCountsMatchDocs` and their siblings; `go test -count=1 ./cmd/ -run 'MatchDocs\|CountGate\|Mirror\|WebsiteFlags'` is green with unchanged counts (57 flags, 43 patterns). A19a.4: the boundary gate ran step by step on a clean worktree at `ca34ae82` (build, vet, tidy leaves nothing dirty, race suite, lint `0 issues.`, `nix flake check` rc 0), because a BuildFlow pipeline was running in another checkout and two full runs must not overlap. The first worktree run failed the flake's formatter check on one blank line in the new test: the flake formats with gofumpt, which is stricter than the gofmt the agent had run. The owner was not present; revisit on the owner's word. |
| A22a | done, verified on CI (same runs as A19a on `ca34ae82`) | A22a.1: `joinCaptureError` in `internal/testutil/capture.go` returns the function's own error unchanged when both copy errors are nil, and otherwise `duplerrors.WrapIO(errors.Join(...), "output", "copy captured output")`; the seam is the package variable `copyToBuffer`. A22a.2: four new tests (`PassesThroughFnError`, `TagsCopyFailureAsIOError`, `KeepsFnErrorAlongCopyFailure`, `CombinedOutputConcatenatesStdoutThenStderr`, 128 lines) pass under `-race`. A22a.3: the list of truly bare `fmt.Errorf` calls in production paths is EMPTY. A call-aware scan (it follows `%w` onto continuation lines) finds 89 wrapping calls and 0 bare ones outside the support, SDK, domain and error packages, and every package it covers reads n of 0. So A22a.4 to A22a.7 have nothing left to wrap. What changed instead is a category improvement: three `fmt.Errorf` in `config/enum_helpers.go` now return the `ValidationError` category with the same text. `config/config_validate.go` and `config/detection_method.go` were left alone on purpose: they wrap a caller's error with `%w`, and the category wrapper returns such an error unchanged, which would drop the caller's context. A22a.8: the gate steps ran on the clean worktree at `ca34ae82`, all green; erraudit's advisory rows for the package are unchanged, as the project's disposition records. The owner was not present; revisit on the owner's word. |
| A27a | done, verified on CI (same runs as A19a on `ca34ae82`; the screenshot and its stamp are local-only files, checked by the flake's screenshot check where the HTML exists) | A27a.1: on a real baseline, strict mode with a changed policy exits 2 and names both analyzers. A27a.2: default mode with the same mismatch exits 0 and prints the warning with its `fix :` line on stderr; under `--json` stdout is the clean document. A27a.3: `HOW_TO_USE.md` (the exit code 2, a new paragraph on the streams under `--json`, one false sentence replaced) and the website guide `ci-cd.mdx`; `astro build` rc 0 with 15 pages. A27a.4: `linter-autoconfigure-sdk.md` and `go-policy-dsl.md`, A27a.5: `go-dag-app.md` and `go-linter-sdk.md`, A27a.6: `go-compliance.md`: each carries a dated re-review against its flip triggers; all five verdicts stay NOT-ADOPTED. The dashboard `index.html` has the five re-review rows and a new screenshot. The first regeneration was wrong twice: its capture window (4300 px) clipped the footer because the page had grown, and the stamp was never written. The recipe now captures 4800 px and refuses a capture that ends in content; the committed screenshot is 1440x4320 with a whole footer. A27a.7: the citation sweep exits 0 and names nothing to repair. Fact for the owner: `go-policy-dsl`'s fleet scan lists this repo on two items, `fang v1 to v2` (A18) and `encoding/json to json/v2` (declined by ADR-0024). The owner was not present; revisit on the owner's word. |
| A18 | done, verified on CI (four of four gate workflows green on `0f810b81`: CI 50517005262, Architecture Lint 50517005044, Clone Detection 50517005014, Performance Tests 50517005086) | A18.1: the module ships `UPGRADE_GUIDE_V2.md`; for this file the migration is the import path plus the module bump, because the code already used the v2 forms (`WithColorSchemeFunc`, Lip Gloss v2). Exactly one Go file imports fang: `cmd/art-dupl/main.go`, with nine symbols (`Execute`, `DefaultErrorHandler`, `Styles`, `Option`, `WithVersion`, `WithColorSchemeFunc`, `WithErrorHandler`, `WithNotifySignal`, `DefaultColorScheme`), and all nine exist in v2 under the same names. A18.2: `go get charm.land/fang/v2@v2.1.0`, one import line, `go mod tidy`; v1 is gone from `go.mod` and `go.sum`; `go build ./...` green. A18.3: nine invocations (the help of five commands, version in three forms, an unknown flag, a validation error) captured from a v1 binary and a v2 binary, each without color and with forced color. All 18 exit codes are equal and every file is byte-identical except the two version outputs, which differ only in each binary's own commit hash and build date. A18.4: no golden changed (the `cmd` and `config` suites pass unchanged); new process test `TestCLIErrorOutput_Process` in `cmd/cli_error_output_test.go` pins that the unknown-flag error names the flag, points at help, reaches the custom handler, leaves stdout empty, exits 1, and carries escapes only when color is forced. A18.5: the architecture line in `AGENTS.md` and the help row in `FEATURES.md` name v2. A18.6: the module hash was re-derived with the documented recipe (`lib.fakeHash`, build, read `got: sha256-KDFTwL/...`); `nix build .#art-dupl` and the allocation gate pass with it; CHANGELOG entry written. The gate ran on a clean worktree at `0f810b81`: build, vet, tidy, `go mod verify`, race suite, docs count gates, clone gate, gofumpt, lint `0 issues.`, `nix flake check` and `nix flake check --all-systems` all rc 0. Way of working: the Z.ai agents hit their five-hour limit at this row (reset 22:58); per the standing rule no other provider was used, and this row was done by the main session. The owner was not present; revisit on the owner's word. |
