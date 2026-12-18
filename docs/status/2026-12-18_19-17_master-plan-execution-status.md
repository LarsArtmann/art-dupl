# Status Report: master plan execution, 2026-12-18 19:17

Master plan: `docs/planning/2026-12-17_00-09_SUPERB-art-dupl-all-updates-master-plan.md` (48 task rows).
This report covers the plan run of 2026-12-17 and 2026-12-18, with detail on the last segment (15:00 to 16:46 CET).

**Scope line.** Describes `art-dupl` at HEAD `1d09d610` on branch `fork`.

**Verified here** (fresh commands, 19:12 to 19:20 CET):

- `git rev-parse --short HEAD` prints `1d09d610`; `git rev-list --left-right --count origin/fork...HEAD` prints
  `0 4` (four commits ahead of the remote, none behind); `git status --porcelain` was empty at 19:17, before
  this report and its harvest edits.
- `gh run list --workflow ci.yml`: run `50322749933` on `a1ba2af2` is `completed/success`; its job list (read at
  16:23) shows all eight jobs `success` on attempt 1.
- Section 12 of the plan was read back: 16 execution-log rows, every one `done`.
- The dependency-refresh evidence is in `~/.cache/art-dupl-a15/` (twelve logs; the commands that produced them are
  in section b).
- `git config --get core.hooksPath` prints `.githooks` (repo-local); the global value is empty.
- `docs-gates run` after this report was written: nine of ten gates pass; the end of section f has the matrix.

**Not verified here:**

- The fourteen plan rows closed before 15:00 today (A1 to A14b, A22b) are reported from the plan's execution log.
  Nothing of theirs was re-run in this segment.
- The dependency refresh has no CI evidence. Its four commits are unpushed, so the Nix Flake Check, Performance
  Regression and Lint jobs have not seen them.
- No local `benchstat` comparison for the refresh: the host load was between 64 and 243 while it was tested.
- `nix flake check` was not run locally (the `nix build` of the package was).
- For `a1ba2af2` only the CI workflow was read. The five other gate workflows were not checked on that commit.
- The lint language server's diagnostics (a typecheck warning at `cmd/run_printer.go:57`, a syntax error in a file
  that is not on disk) were not investigated. Build, test suite and boundary gate pass.

## What was forgotten, what could be better, what can still improve

- **Forgotten or nearly forgotten:** the push of the verified dependency refresh (the session stopped between the
  gate result at 16:46 and the push); a 0.007 second test run that was taken as proof until a verbose rerun showed
  five tests; one `rm -rf` typed into a command (blocked by the guard, nothing ran); the TODO row of A22b was left
  open while the plan log says done. Details in section d.
- **Could have been done better:** push at the moment a gate passes, before the bookkeeping; do not hand-run a CI
  retry loop twice before writing the script; check the plan log against the TODO rows at every close-out.
- **Can still improve:** a load check in the boundary gate, one script for the CI-green check, one Go-version
  source for the workflows, a documented scratch-clone variant of the module-hash ritual. Section e.

## a) FULLY DONE

### Closed in the last segment

**A24, Windows Test lane.** The job-level `GOEXPERIMENT` expression and the matrix include were removed from
`.github/workflows/ci.yml` (commit `7af38f97`, pushed). TODO row G9 is struck and the plan has its log row.
Evidence:

- CI run `50259747623` on `7af38f97`: the windows job was `success` in all three attempts (08:45:59 to 08:48:09,
  09:01:15 to 09:04:11 and 09:07:23 to 09:10:05 UTC), each with `Test = success` and `Race Test = success`. The
  run as a whole reads `completed/cancelled` because the macOS job was cancelled in every attempt.
- CI run `50322749933` on `a1ba2af2`: all eight jobs `success` on attempt 1, macOS included.
- Finding that changed the task: the env split had never split. `matrix.goexperiment == 'false' && '' ||
  'jsonv2'` evaluates to `jsonv2`, because the empty string is falsy in GitHub expressions. It stood from
  `ea05eb1e` (2026-09-19) to `7af38f97`, and the windows job's logged env reads `GOEXPERIMENT: jsonv2` in runs
  `45458540556`, `46251924603` and `50259266580`. The planned fallback ("restore the env line if the crash class
  returns") is therefore void.
- The crash class recurred with the experiment on: run `50259266580` (commit `cec759e8`), windows job
  `155013563482`, eleven packages dead within 0.2 s of start (`fatal error: exception dispatched below goroutine
  stack bottom`, `fatal error: unsafe.Slice: len out of range`). The same commit family passed on two other
  runners the same morning. The failure follows the runner, not the variable. `gh run rerun <id> --failed` clears
  it.

**A26a, `.buildflow.yml` deleter forensics.** Report:
`docs/status/2026-12-18_15-55_buildflow-yml-deleter-forensics.md` (pushed in `a1ba2af2`). Outcome:

- History holds exactly two deletions of the file: `8ce90a47` (2026-11-15 12:37:13 CET) and `57782482`
  (2026-11-23 01:40:31 CET). Neither commit adds a file under another config name, so neither was a rename.
- Both deletion windows were reconstructed from the pipeline database down to the step. BuildFlow's own code
  (read at `1d474a0` and `f7daca1b2`) and the pma auto-commit daemon (read at `99d0f483`) are excluded at source
  level: neither has a code path that deletes the file.
- The deleter is **not identified**. The report says so; owner question Q1 stands.
- Guard: `.githooks/pre-commit` runs `go test -count=1 ./internal/jsonv2gate/ ./internal/pipelineconfig/` as a
  fourth fail-closed check. Proven in a scratch clone (`~/.cache/art-dupl-a26a/hook-test.log`): clean tree exits
  0 in 1 s; `.buildflow.yml` removed gives exit 1 with HEAD unmoved and names
  `git restore --source=c00f3222 --worktree --staged .buildflow.yml`; the `go-auto-upgrade` skip line removed gives
  exit 1; after `git restore --worktree -- .buildflow.yml` the hook exits 0 again.
- Verified at report time that this hook is the effective one in this clone (`core.hooksPath` is `.githooks`
  repo-locally); BuildFlow's `.git/hooks/pre-commit` is bypassed here while that setting stands.

**Bookkeeping of the same segment (all pushed in `a1ba2af2`):**

- Plan rows A14a, A14b and A22b had been appended to the overview table instead of the execution log. They were
  moved, proven cell-identical against a copy taken before the fix.
- `TODO_LIST.md`: G9 struck; macOS row updated; new row for the windows crash recurrence; A26a row struck; a
  BuildFlow upstream row for logging the resolved config file and its skip steps.
- `AGENTS.md`: three paragraphs corrected (windows lane wording, CI-gate verification discipline, hook wiring).
- `docs/status/README.md`: index row for the forensics report.
- An open verification gap from the previous checkpoint is closed: `go test -count=1 ./cmd/ -run 'DocsHealth|Docs'
  -v` ran five tests, five passed (`TestActionabilityPatternCountsMatchDocs`, `TestCLIFlagCountMatchesDocs`,
  `TestNodeTypesCountsMatchDocs`, `TestDetectionModeCountMatchesDocs`, `TestOutputFormatCountMatchesDocs`).

### All execution-log rows of the plan

The evidence column quotes the plan's section 12. Nothing in this table was re-run for this report.

| Row           | Task (plan name, shortened)                   | Evidence as logged                                                               |
| ------------- | --------------------------------------------- | -------------------------------------------------------------------------------- |
| A1            | Make CI green: five `gosec G602` findings     | Lint green in runs `50105102746` and `50109980079`                               |
| A2            | Adopt gogenfilter v3.8.0 end to end           | verified locally, same push as A1                                                |
| A4            | Owner decision packet: 18 parked questions    | verified locally                                                                 |
| A5            | Restore the pre-commit gate wiring            | verified in a scratch clone                                                      |
| A6            | `scripts/session-start.sh`                    | verified on the real tree and in a scratch clone; #18 closed                     |
| A7            | `--timing` tells the truth                    | pushed in `ad9ac87f`; #17 closed                                                 |
| A10           | Regression hardening for the week's fixes     | run `50109980079`: ubuntu and windows Test green after the clock fix             |
| A10 follow-up | `-a` output assertion in the Test lane        | verified on CI                                                                   |
| A11           | `--json-out` on `check` and `stats`           | pushed in `b8ec88f5`; run `50155866910` green on every lane (macOS on attempt 2) |
| A12           | Living-docs truth sync                        | pushed in `0a72d8b1`; run `50164134047` green on all eight jobs                  |
| A13           | Monthly self-scan                             | verified                                                                         |
| A14a          | Docs-health drain, part 1                     | verified                                                                         |
| A14b          | Docs-health drain, part 2                     | verified                                                                         |
| A22b          | v2-JSON audit beyond the jsonv2gate allowlist | verified; its TODO row (line 79) is still open, see section d                    |
| A24           | Windows Test lane                             | run `50259747623` on `7af38f97`                                                  |
| A26a          | `.buildflow.yml` deleter forensics            | verified; the deleter is not identified                                          |

Count: 16 log rows, 15 plan tasks.

## b) PARTIALLY DONE

**A15, dependency refresh.** Everything is committed locally in four daemon commits (`891d7ef2`,
`68309b20`, `e7a57d89`, `1d09d610`); none is pushed.

| Step   | Result                 | Evidence                                                                                                                                                                                                                                                                                                          |
| ------ | ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A15.1  | nine modules bumped    | `go get` rc 0. templ v0.3.1070 to v0.3.1118, `charm.land/lipgloss/v2` v2.0.6 to v2.1.1, ginkgo v2.34.0 to v2.38.0, gomega v1.44.0 to v1.46.0, go-diff v1.4.0 to v1.4.5, pflag v1.0.10 to v1.1.0, xxh3 v1.1.0 to v1.2.1, x/sync v0.24.0 to v0.25.0, x/tools v0.52.0 to v0.54.0. The `go 1.27.1` line is unchanged. |
| A15.2  | parse pin checked      | templ v0.3.1118 requires `github.com/a-h/parse v0.0.42` (read from its go.mod); ours is v0.0.42.                                                                                                                                                                                                                  |
| A15.3  | build before the tests | failed with 11 errors, all in `printer/report_templ.go` (`templ.ResolveAttributeValue`, `templ.JoinURLErrs`), none inside templ or parse; green after the regeneration (rc 0).                                                                                                                                    |
| A15.4  | regenerate and review  | `go run github.com/a-h/templ/cmd/templ generate` rc 0; one file changed (512 lines added, 412 removed); header `templ: version: v0.3.1118`.                                                                                                                                                                       |
| A15.5  | full suite             | `go test -count=1 ./... -timeout 60m`: 35 `ok`, 0 `FAIL`, 0 panics, 16:18:31 to 16:18:47.                                                                                                                                                                                                                         |
| A15.6  | goldens                | nothing moved: the golden tests in `printer` and `pkg/provider` passed without `-update`.                                                                                                                                                                                                                         |
| A15.7  | allocation gate        | `scripts/check-alloc-regression.sh` rc 0, "allocation gate passed". `BenchmarkMemoryUsage` drew 4823 against a budget of 4824 (six draws: five 4823, one 4824); budget tightened to 4823.                                                                                                                         |
| A15.8  | timing comparison      | **not done locally** (host load 64 to 243). The Performance Tests workflow compares before and after inside one runner; its run on the push is the evidence.                                                                                                                                                      |
| A15.9  | nix                    | first build failed with the stale module-directory signature; new `vendorHash` `sha256-1n04itNOJ7qv1h8b1fLmNpbDBCxpx0PD5d0PSsM1RfA=`; `nix build .#art-dupl --no-link` rc 0 at 16:29:36.                                                                                                                          |
| A15.10 | changelog              | entry "Dependency refresh (2026-12-18)" under Unreleased, Chore.                                                                                                                                                                                                                                                  |
| gate   | task boundary          | `scripts/check-boundary.sh`: "boundary gate OK (903s, fast profile)", rc 0 at 16:46:10.                                                                                                                                                                                                                           |

**Remaining:** push the four commits; read CI on the new head (Nix Flake Check with its `vendor-hash`,
`alloc-gate` and `format` checks, Performance Regression, Lint); strike TODO line 76; add the plan log row with
the evidence. Effort S. No blocker.

## c) NOT STARTED

32 of the 48 plan rows. None was started; the run followed the plan's order and stopped at A15. Every row has an
open TODO row (line numbers from `TODO_LIST.md` at report time).

| Plan row | Task (shortened)                                                         | TODO line     | Note                                                |
| -------- | ------------------------------------------------------------------------ | ------------- | --------------------------------------------------- |
| A16      | Scanned-tree provenance: `tree <sha>` in footers, field in baselines     | 40            | design notes exist, no code (closes #19)            |
| A17      | CI lane alignment + release-pipeline proof                               | 77            | read-only preparation done (see section e)          |
| A8       | Module type-load concurrency behind a flag                               | 37            | closes #16                                          |
| A9       | k8s scale script + worker sweep                                          | 37            | about three hours of background runtime             |
| A28      | Type-load cache spike                                                    | 87            |                                                     |
| A18      | fang v1 to v2                                                            | 110           |                                                     |
| A19a     | `cmd/run_suppression.go` carve-out                                       | 112           |                                                     |
| A19b     | file-size-check policy                                                   | 120           | owner call recorded in A4                           |
| A20a     | statix + govet lanes for `flake.nix`                                     | 111           |                                                     |
| A20b     | small lanes: bandit INFO, empty-snapshot guard C, flake decision, timing | 118, 122, 104 | the gate's load check belongs here                  |
| A21a     | harden the docs-health batch tools                                       | 115           |                                                     |
| A21b     | check-rows leveling over 160 archived files                              | 114           |                                                     |
| A21c     | docs-gates annotator upstream fixes                                      | 117           | other repository                                    |
| A22a     | error-handling follow-ups                                                | 78            |                                                     |
| A23a     | BuildFlow dupl-gate bump to v0.11.0 + gogenfilter sweep, part 1          | 80            | needs the release and an idle foreign session       |
| A23b     | gogenfilter consumer sweep, part 2                                       | 80            |                                                     |
| A23c     | fleet audits                                                             | 81, 94, 206   |                                                     |
| A23d     | installs: multi-copy sweep, binary into the nix profile                  | 99, 102       | owner-gated                                         |
| A25      | branch protection + failure notifications                                | 207           | owner action on GitHub                              |
| A26b     | pre-commit brick triage + sqlite policy                                  | 83, 119       |                                                     |
| A26c     | pma auto-commit blind spot                                               | 217           | other repository                                    |
| A27a     | ADR-0029 rollout checks + re-review of five NOT-ADOPTED libraries        | 84            |                                                     |
| A27b     | linter Pareto re-review                                                  | 85            |                                                     |
| A27c     | trends-proposal cite verification                                        | 100           |                                                     |
| A27d     | benchmark baseline regen after A15                                       | 86            | needs a quiet host                                  |
| A29a     | ROADMAP quick wins 1                                                     | 88            |                                                     |
| A29b     | ROADMAP quick wins 2                                                     | 89            |                                                     |
| A29c     | performance optimization guide                                           | 90            |                                                     |
| A30a     | website: OG image, `og:` meta, sitemap, canonical                        | 91            |                                                     |
| A30b     | website: Lighthouse budgets, Dependabot                                  | 92            |                                                     |
| A31      | mutation-testing spike                                                   | 93            | very heavy on the CPU                               |
| A3       | release v0.11.0                                                          | 33            | last; needs idle pipelines and green gate workflows |

32 of 48 rows open is 67 percent. The plan is not a one-session plan: in about 43 hours it closed 15 rows.

## d) TOTALLY FUCKED UP

1. **Verified work is unpushed.** The four commits of the dependency refresh have been local since 16:46 (two and
   a half hours at report time). Severity: low (committed, nothing lost), but the remote carries no CI evidence for
   the refresh. Root cause: the session stopped between the gate result and the push. Mitigation: the push is the
   first next step.
2. **The boundary gate took 15 minutes.** `scripts/check-boundary.sh` ran 903 s; the `cmd` race suite alone
   432.9 s. AGENTS.md documents the fast profile at about 13 s warm. Cause: no load check in the gate, and other
   repositories' pipelines (dnsblockd, pim-sync, paperless-facts) held the host at a load of 135 to 243. Severity:
   medium, every task boundary slows down and timing evidence is unusable on that host.
3. **The `.buildflow.yml` deleter is unknown.** It struck twice; each deletion let `go-auto-upgrade` re-poison six
   files. Severity: high. Root cause: not found. Mitigation: the `internal/pipelineconfig` test and the hook's
   fourth check fail as soon as the file is missing or has lost a skip step.
4. **A22b is recorded twice, once as done and once as open.** The plan's log says done and verified; TODO line 79
   is open. One of the two is wrong; which one was not checked. Severity: low, bookkeeping.
5. **CI depends on runner luck.** The macOS job was cancelled after exactly 15 minutes with zero steps in three
   attempts of run `50259747623` (runner not acquired). The windows job dies from a runtime crash on some runners
   (run `50259266580`). Both clear on a re-run; there is no automatic retry (decided by recommendation, TODO lines
   61 and 62). Severity: medium; a cancelled run can hide a real failure.
6. **Three months of a false premise.** The windows lane was documented as running without the JSON experiment and
   ran with it from `ea05eb1e` (2026-09-19) on. Fixed by A24; every test conclusion drawn from that lane in the
   period rested on the wrong premise.
7. **A stale sentence in AGENTS.md** says the CI matrix uses Go 1.27.1. CI takes `go-version: stable`, which was
   1.27.5 on the windows runner on 2026-12-18. Fix belongs to A17 (added to TODO line 77).
8. **My own errors in this segment.** (i) One `rm -rf` in a command; the guard blocked the whole command, nothing
   ran. (ii) A 0.007 second test run was taken as proof at first; only the verbose rerun showed five tests ran.
   (iii) A `git diff` of the regenerated file came back empty because the daemon had already committed it, which
   nearly read as "no change". (iv) A first grep for the plan's log rows read the overview table instead.
9. **Editor diagnostics disagree with the build.** The lint language server reports a typecheck warning at
   `cmd/run_printer.go:57` and a syntax error in `syntax/golang/zz_scratch_probe_test.go`; `ls` shows that file
   does not exist. Six `golangci-lint-langserver` processes were alive at 16:35. Not investigated; nothing here is
   proven broken.
10. **The plan is not going to finish in this session.** 15 of 48 rows done, 1 in verification, 32 not started.
    Four of the open rows need a quiet host (A9, A27d, A31, the A3 release gate).
11. **One docs gate is red on this tree.** `docs-gates run` (after this report was written): nine of ten gates
    pass; `audit-all` fails with 1,240 unharvested items in 202 archived reports. No live report is affected, and
    this report reads FRESH with 0 unharvested items. The condition is older than today and tracked at TODO line 74
    (owner-gated). Severity: low for the code, medium for the docs gates, which cannot be used as a release gate
    until it is ground down.

## e) WHAT WE SHOULD IMPROVE

1. **Push order at a task boundary.** Pattern: gate, then bookkeeping, then push. Impact: verified work sat local
   for hours. Fix: gate, push, bookkeeping, push.
2. **No load check in the boundary gate.** Impact: 903 s instead of 13 s, and timing evidence is wasted. Fix: the
   gate prints the load and warns before the race suites (A20b, TODO line 104 area).
3. **Module-hash ritual in a dirty tree.** The documented remedy puts a placeholder hash into `flake.nix`, which
   the auto-commit daemon would commit. Fix: document the scratch-clone variant that was used today (new TODO row).
4. **A fast `ok` reads as proof.** `go test -run X` that matches no test is also `ok`. Fix: a TESTING.md rule to
   count `=== RUN` lines with `-v` when a run is suspiciously fast (new TODO row).
5. **The CI retry loop was hand-run before it was a script.** `.crush/docs-health-work/ci-watch-retry.sh` exists
   now (git-ignored). Fix: A17 moves it to `scripts/` as the per-commit CI-green check (TODO line 77).
6. **Four workflows set the Go version three ways:** `1.27.1` by hand (arch-lint, performance), `go.mod`
   (release), `stable` (ci, clone detection). Fix: A17, `go-version-file: go.mod` everywhere.
7. **Plan log rows landed in the wrong table once.** Fix: anchor new log rows on the last log row.
8. **Plan log and TODO rows are not reconciled at close-out** (A22b). Fix: strike the row in the same edit as the
   log row.
9. **Stale lint-language-server state after a dependency bump.** Fix: restart it and re-read diagnostics before
   acting on any (new TODO row).
10. **Name the arbiter before a timing check.** Under load, decide up front that CI's Performance workflow is the
    evidence instead of measuring locally and discarding the result.

## f) Up to 50 things to get done next

Every item says where it is tracked. Items marked "row added from this report" were harvested into `TODO_LIST.md`
while this report was written.

~~1. Push the four dependency-refresh commits and read CI on the new head (Nix Flake Check with `vendor-hash`, `alloc-gate` and `format`; Performance Regression; Lint).~~ duplicate 2026-12-18: TODO line 76 (plan A15); Critical, S, Cleanup.
~~2. Strike TODO line 76 and add the A15 plan log row with the evidence of section b.~~ duplicate 2026-12-18: TODO line 76 (plan A15); High, S, Documentation.
~~3. Reconcile A22b: TODO line 79 is open, the plan log says done; check the evidence and correct one of them.~~ duplicate 2026-12-18: row added from this report; Medium, S, Documentation.
~~4. A17: `go-version-file: go.mod` in every workflow, Clone Detection trigger on `fork`, CI-green check script, goreleaser cleanup, stale AGENTS.md sentence.~~ duplicate 2026-12-18: TODO line 77 (plan A17); High, M, Quality.
~~5. A16: scanned-tree sha in footers, JSON, HTML and baselines; close #19.~~ duplicate 2026-12-18: TODO line 40 (plan A16); High, M, Feature.
~~6. A8: module type-load concurrency behind a flag; close #16.~~ duplicate 2026-12-18: TODO line 37 (plan A8); High, L, Performance.
~~7. A26b: triage the 98 pre-existing pre-commit findings and write the sqlite policy.~~ duplicate 2026-12-18: TODO lines 83 and 119 (plan A26b); Medium, M, Cleanup.
~~8. A26c: pma auto-commit daemon blind spot.~~ duplicate 2026-12-18: TODO line 217 (plan A26c); Medium, M, Bug.
~~9. A18: fang v1 to v2, with the help goldens.~~ duplicate 2026-12-18: TODO line 110 (plan A18); Medium, M, Cleanup.
~~10. A19a: `cmd/run_suppression.go` carve-out.~~ duplicate 2026-12-18: TODO line 112 (plan A19a); Medium, M, Quality.
~~11. A19b: file-size-check policy for the top offenders.~~ duplicate 2026-12-18: TODO line 120 (plan A19b); Medium, M, Quality.
~~12. A22a: error-handling follow-ups.~~ duplicate 2026-12-18: TODO line 78 (plan A22a); Medium, M, Quality.
~~13. A20a: statix and govet lanes for `flake.nix`.~~ duplicate 2026-12-18: TODO line 111 (plan A20a); Medium, S, Quality.
~~14. A20b: small lanes, including the boundary gate's load check.~~ duplicate 2026-12-18: TODO lines 118, 122 and 104 (plan A20b); Medium, M, Quality.
~~15. A21a: harden the docs-health batch tools.~~ duplicate 2026-12-18: TODO line 115 (plan A21a); Medium, S, Quality.
~~16. A21b: check-rows leveling over the 160 archived files.~~ duplicate 2026-12-18: TODO line 114 (plan A21b); Medium, L, Documentation.
~~17. A21c: docs-gates annotator upstream fixes.~~ duplicate 2026-12-18: TODO line 117 (plan A21c); Medium, M, Bug.
~~18. A23a: BuildFlow dupl-gate bump to v0.11.0 and gogenfilter sweep, part 1.~~ duplicate 2026-12-18: TODO line 80 (plan A23a); High, M, Cleanup; blocked on the release and an idle foreign session.
~~19. A23b: gogenfilter consumer sweep, part 2, and confirm gogenfilter#104 is closed.~~ duplicate 2026-12-18: TODO line 80 (plan A23b); Medium, M, Cleanup.
~~20. A23c: fleet audits.~~ duplicate 2026-12-18: TODO lines 81, 94 and 206 (plan A23c); Medium, M, Quality.
~~21. A23d: multi-copy install sweep and the corrected binary into the nix profile.~~ duplicate 2026-12-18: TODO lines 99 and 102 (plan A23d); Medium, S, Cleanup; owner-gated.
~~22. A25: branch protection with required checks and failure notifications.~~ duplicate 2026-12-18: TODO line 207 (plan A25); Medium, S, Quality.
~~23. A27a: ADR-0029 rollout checks and the five NOT-ADOPTED libraries on their flip triggers.~~ duplicate 2026-12-18: TODO line 84 (plan A27a); Medium, M, Quality.
~~24. A27b: linter Pareto re-review.~~ duplicate 2026-12-18: TODO line 85 (plan A27b); Low, M, Quality.
~~25. A27c: verify the trends proposal's cross-repo cites.~~ duplicate 2026-12-18: TODO line 100 (plan A27c); Medium, S, Documentation.
~~26. A27d: benchmark baseline regen after the dependency refresh, on a quiet host.~~ duplicate 2026-12-18: TODO line 86 (plan A27d); Medium, M, Documentation.
~~27. A29a: README before/after example, `scripts/ledger-diff.sh`, stdin documentation.~~ duplicate 2026-12-18: TODO line 88 (plan A29a); Medium, S, Documentation.
~~28. A29b: suffix-tree micro-benchmark trio and A/B runner.~~ duplicate 2026-12-18: TODO line 89 (plan A29b); Medium, M, Quality.
~~29. A29c: performance optimization guide.~~ duplicate 2026-12-18: TODO line 90 (plan A29c); Medium, M, Documentation.
~~30. A30a: website OG image, `og:` meta, sitemap and canonical URLs.~~ duplicate 2026-12-18: TODO line 91 (plan A30a); Medium, S, Feature.
~~31. A30b: website Lighthouse budgets and Dependabot.~~ duplicate 2026-12-18: TODO line 92 (plan A30b); Medium, S, Quality.
~~32. A28: type-load cache spike with a go or no-go.~~ duplicate 2026-12-18: TODO line 87 (plan A28); Medium, L, Performance.
~~33. A9: k8s scale script and worker sweep (about three hours in the background).~~ duplicate 2026-12-18: TODO line 37 (plan A9); Medium, L, Performance.
~~34. A31: mutation-testing spike, then decide lane or drop.~~ duplicate 2026-12-18: TODO line 93 (plan A31); Medium, L, Quality.
~~35. A3: release v0.11.0 with the full gate and `pre-release-check.sh`.~~ duplicate 2026-12-18: TODO line 33 (plan A3); Critical, M, Release.
~~36. Bump the go-compliance dupl-gate to `@v0.11.0` once v0.11.0 exists.~~ duplicate 2026-12-18: row added from this report; Medium, S, Cleanup.
~~37. Identify the `.buildflow.yml` deleter.~~ decided 2026-12-18: not identifiable from history, file mtimes, the pipeline database or the BuildFlow and pma sources (forensics report Q1); the pipelineconfig gate and the hook's fourth check are the standing mitigation.
~~38. Revisit "no automatic CI retry" once the CI-green script can re-run failed jobs itself.~~ duplicate 2026-12-18: TODO lines 61, 62 and 77; Medium, S, Quality.
~~39. Document the scratch-clone variant of the module-hash remedy in AGENTS.md.~~ duplicate 2026-12-18: row added from this report; Low, S, Documentation.
~~40. TESTING.md: a fast `ok` is not proof that tests ran.~~ duplicate 2026-12-18: row added from this report; Low, S, Documentation.
~~41. Restart the lint language server after the dependency change and clear its stale diagnostics.~~ duplicate 2026-12-18: row added from this report; Low, S, Cleanup.
~~42. Flip the goreleaser nix pipe to `skip_upload: auto` when `LarsArtmann/nur-packages` exists.~~ duplicate 2026-12-18: TODO line 202; Low, S, Cleanup.

Harvest: items 3, 36, 39, 40 and 41 were added to `TODO_LIST.md`; item 4's stale-AGENTS.md clause was appended to
TODO line 77. `docs-gates run` after the report was written: nine of ten gates PASS (`freshness`, `annotate`,
`routing`, `cadence`, `stub`, `citations`, `stamps`, `vocabulary`, `agents`); this report reads FRESH with 0
unharvested §f items; `audit-all` FAILS on archived reports only (section d, item 11). Log:
`~/.cache/art-dupl-a15/docs-gates-run.log`.

## g) Questions only the owner can answer

1. **Who else can write into this repository's working tree?** `.buildflow.yml` was deleted at 2026-11-15 12:37 CET
   and 2026-11-23 01:40 CET. Tried: the full history of the file, commit and file mtimes, the BuildFlow state
   database for both windows, BuildFlow's source at both versions, the pma committer source, session stores (none
   from November survive). Every actor with a code path is excluded. Only you know which other agent session,
   script or person had the tree open at those two moments.
2. **May the heavy runs start while your pipelines keep the host busy?** The k8s sweep (about three hours), the
   mutation-testing spike, the benchmark baseline regen and the release gate (which wants no running pipeline)
   were all deferred for load reasons. Today's load went from 64 to 243 and back to 60 without ever being low for
   long. Start them under load with CI as the timing arbiter, or wait for an idle host?
3. **Which Go version should CI prove?** After A17 every workflow reads `go.mod` (1.27.1, the floor). Today CI
   tests `stable` (1.27.5). Floor only, or a two-entry matrix (floor and newest) at double the Test lane time?
   The plan says floor only; I would keep that for a library unless you want the newest toolchain exercised too.
