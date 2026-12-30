# Coded errors on go-error-family: migration status and self-review

**Created:** 2026-12-30 14:00 CET · Crush session (glm-5.4 main session; 21 subagents on glm-5.3-flash after the provider reset) · backlog basis: this session's own work, its gates and the git history `3694c2a3..22b5f48a`. Nothing outside the error migration (ADR-0031) was researched for this report.

## Scope

**Verified here** (every line is a command run for this report or in the final verification before it, with its exit status):

- `git rev-parse --short HEAD` prints `22b5f48a` (committed 2026-12-30 13:07:05); `git status --short` is empty at 14:03.
- `scripts/check-boundary.sh --full` exits 0 on that tree (build, vet, the tidy no-op check, the whole race suite, golangci-lint through BuildFlow, `erraudit lint ./... --max`); log `~/.cache/art-dupl-erraudit/ad-boundary-full2.txt`.
- `nix flake check` exits 0 in 3m16s on the same tree (log `~/.cache/art-dupl-erraudit/ad-flake-check2.txt`); the first run before it failed on one sandbox-only defect that is fixed (section d, item 3).
- `golangci-lint run --timeout 20m ./...` prints `0 issues.`; `erraudit lint ./... --max` exits 0 with no disable flag.
- `go test -count=1 ./internal/errorgate/` is green at 14:04: the scan reports 0 violations.
- Two CI-only clone gates, run locally with a binary built from HEAD at about 14:05: `art-dupl -t 5 .` prints `Detected 66 clone groups, 0 shown (26 non-actionable, 40 filtered suppressed)` and exits 0; `art-dupl check . -t 15` prints `No new clones detected (baseline: 0 groups)`.
- Six CLI error cases with a binary built from the tree (three quoted in section a): unknown flag, missing flag value, invalid flag value, `--threshold 0`, a missing path, an unreadable subdirectory.
- `git show 0aab4daf~1:errors/types.go` lists eight `ErrorType` constants (ConfigError, IOError, ValidationError, InternalError, AnalysisError, FileError, CacheError, ClonesFoundError): the old documentation said seven.
- The nix `vendorHash` is current: a forced `lib.fakeHash` build of the `vendor-hash` check in a scratch clone (`~/.cache/art-dupl-erraudit/hashclone`) returned the configured `sha256-KDFTwL/tZZ484QRHbThfFTWFkHrKX3WDmuh1E3snxow=`, and the store path `x63xyz29…-art-dupl-0.11.0-go-modules` holds `go-error-family` `v0.12.0` (it was already in the module set as an indirect requirement).
- The span: `git diff --shortstat 3694c2a3~1..HEAD` is 133 files, +5614 and -1701 lines, in 163 commits; `cmd/` is 36 files (+2258, -251), the other Go packages 79 files (+2332, -1307), the rest docs, scripts and config.

**NOT verified here:**

- GitHub. Nothing is pushed. The twelve required checks, Fetchability, Self-Analysis and Clone Detection never ran on this tree, and the macOS and windows test lanes are unproven (the new unreadable-entry tests skip there by design, see section b).
- The name of the one red run of the cmd suite (section d, item 1): its output was cut to the last lines and the test name was lost.
- The wording of the 103 error templates against the binary, except for the codes this session printed; no human has read them.
- The website (`website/`) beyond one grep for the retired names: exit codes and error text on the site were not read.
- Coverage numbers, a mutation scan and benchmarks for the new units. No benchmark was run; the changes sit outside the detection hot paths, which is a reading of the code, not a measurement.
- Everything before the context checkpoint of this session (subagent count, wall time, the dispatch order of 2026-12-28): every number in this report comes from git or from a log, none from memory of that day.
- `scripts/citation-sweep.py` and the `docs-gates` battery were not run on the twelve living docs this session edited; they run on this report and on the index (results in the last section).

## Session in one paragraph

The session moved every error of the project to coded errors of `github.com/larsartmann/go-error-family` v0.12.0 (ADR-0031), deleted the in-house taxonomy, gave every code a user-facing template (`Fix:` and `Way out:` lines under each CLI error), generated `docs/ERROR_REFERENCE.md` from the templates, wired two gates (the `internal/errorgate` test and `erraudit` in the boundary gate) and swept twelve living documents. A smoke test of the real binary found four defects on the way, all fixed: `--threshold 0` silently meant the default, an entry the crawl could not read was skipped without a word, a wrong command line exited 1, and a path that did not exist was skipped. The z.ai subagent limit stopped the work for 5 hours 23 minutes (about 06:55 to 12:14); the session waited for the reset instead of switching provider.

## a) FULLY DONE

| # | Item | Evidence |
| - | ---- | -------- |
| 1 | Every production error is a coded error (family and `prefix.name` code) in `cmd/`, `config/`, `domain/`, `errors/`, `internal/`, `job/`, `baseline/`, `cache/`, `suffixtree/`, `syntax/`, `printer/`, `pkg/`, `scripts/daemon-gate/` | `internal/errorgate`: 0 violations (14:04); `erraudit lint ./... --max` exit 0 with no flag; whole-tree lint `0 issues.` |
| 2 | `errors/annotate.go`: `Annotate`/`Annotatef` keep a coded cause's family and code and print the `[family:code]` prefix once; `Detail`/`Detailf`/`DetailCause` make an instance of a coded sentinel | `go test ./errors/` in the full gate; the binary prints `[rejection:usage.threshold] threshold must be >= 1: 0 (…)` once, then `Fix: Pass a value of 1 or higher, for example --threshold 5.` and `Way out: Run without --threshold to use the default 5.` |
| 3 | The in-house taxonomy is gone: `errors/types.go` with `DuplError` and its eight categories, the `New*Error` and `Wrap*` constructors, `SafeUnmarshal` | deleted in `0aab4daf`; `TestNoDuplicateErrorNewMessages` deleted as vacuous on 2026-12-30; the alias test `TestAliasedSentinelsAreIdentical` stays |
| 4 | Templates for every code a CLI run can print: three tables (43 `usage.`, 32 `analysis.`, 28 `engine` entries), the registry with `ErrorHint` in `cmd/error_templates.go`, the hint printed by `cmd/art-dupl/main.go` | `cmd/error_templates_test.go`: coverage against the errorgate scan, well-formedness, `ErrorHint` cases, the golden |
| 5 | `docs/ERROR_REFERENCE.md`, generated: 103 codes under 14 prefixes, each with What, Why, Fix and Way out | `go test ./cmd/ -run TestErrorReferenceGolden` passes; `dprint check` passes on it |
| 6 | Gates: `internal/errorgate/gate_test.go` (no uncoded constructor, one family per code, a non-empty terminal code set) in every `go test ./...`, in `scripts/session-start.sh` and in `.githooks/pre-commit`; `erraudit lint ./... --max` as a step of `scripts/check-boundary.sh` in both profiles | `scripts/session-start.sh` prints `errorgate: green (every production error carries a family and a code, ADR-0031)`; the gate's self-test passes its 8 checks; a planted `errors.New` canary failed the gate by name and was removed |
| 7 | Lint config: ten stale `wrapcheck` suppressions of the retired constructors removed; `.Err(` kept with a comment (seven real findings without it: `ctx.Err()` returns) | whole-tree lint `0 issues.`; `scripts/check-disabled-linters.sh` exit 0 |
| 8 | Defect fixes: `--threshold 0` is rejected (exit 2); an entry the crawl cannot read fails the run as `[infrastructure:path.read]` (exit 1) in the suffix-tree modes; a flag the parser rejects exits 2; a path that does not exist is refused (exit 2, also when the other paths exist) | binary runs quoted in sections d and e; tests `TestExplicitZeroThresholdIsRejected`, `cmd/crawl_errors_run_test.go`, `cmd/exit_codes_test.go`, `cmd/validate_paths_test.go`, three BDD specs |
| 9 | Docs: `AGENTS.md` (stamp and nine bullets, 298 lines, net zero growth), `CHANGELOG.md` (Unreleased: Added 2, Changed 4, Fixed 4, Removed 1), `docs/api/API.md`, `FEATURES.md`, `TODO_LIST.md`, `docs/DOMAIN_LANGUAGE.md` (seven terms), `HOW_TO_USE.md`, `docs/TROUBLESHOOTING.md`, `TESTING.md`, `README.md`, the status line of ADR-0013, ADR-0031 | `dprint check` passes on each; the docs count gates stay green (`go test ./cmd/ -run 'TestCLIFlagCountMatchesDocs\|TestActionability\|TestNodeTypes\|TestCountGate'`) |
| 10 | Final verification on HEAD | boundary gate `--full` exit 0; `nix flake check` exit 0; self-analysis 66 detected and 0 shown; clone gate clean |

## b) PARTIALLY DONE

1. **The unreadable-entry guard covers two of its three entry points.** Done: `cmd/crawl_errors.go` (a thread-safe collector carried in the context), the walk callback in `cmd/run_crawl.go`, the check in `finalizeTreeBuild` (`cmd/run_buildtree.go`) and before the dump in `cmd/dump_tokens.go`; an entry that matches a user `--exclude-pattern` is not recorded (`matchesUserExcludePattern`). Open: `--detection-methods hash` (`cmd/run_hash.go`) and the `--files` feed (`feedFromStdin`) build no collector, so `add` is a no-op there and an unreadable path is still skipped without a word. This is a capability that exists and is not wired into two of its callers. Effort: S to M. Row: `TODO_LIST.md`, "Unreadable entries in hash-only mode and in the `--files` feed".
2. **CI is unproven.** Nothing is pushed. Local equivalents exist for Lint, Test (linux), Nix Flake Check, Architecture Lint and now Self-Analysis and Clone Detection; Fetchability (the module proxy) and the macOS and windows lanes never ran. The new mode-0000 tests skip on windows and as root, so the unreadable-entry behavior has no proof on those systems at all. Effort: S once pushed. Row: TODO_LIST, "Verify CI on the coded-errors tree after the push".
3. **Templates exist, their wording is unchecked.** 103 entries pass a well-formedness test (four fields, one line, a closing period, length); a mechanical check that every flag and subcommand a template names exists is missing (one template named a `config show` command that does not exist and was caught by reading), and no human has read the text. Effort: S for the test, M for the read.
4. **The harvest of this report.** 17 rows go to `TODO_LIST.md`, five to `ROADMAP.md` (section f); three decisions wait for the owner (section g).

## c) NOT STARTED

1. **Website docs.** `website/src` was not read for exit codes or error text; the Fix/Way out reading exists only in the repository documents.
2. **A JSON error document for `--json` runs.** A failing `--json` run prints the human text; a machine consumer gets no `{code, family, message, fix, way_out}`.
3. **`art-dupl errors explain <code>`**: print one reference entry offline from the template registry.
4. **An ADR for the three behavior changes** (missing path refused, unreadable entry fails the run, flag-parser errors exit 2); they live in `CHANGELOG.md` and `AGENTS.md` only.
5. **Coverage, mutation and benchmark numbers** for `internal/errorgate`, `cmd/crawl_errors.go`, `cmd/exit_codes.go`, `errors/annotate.go`.
6. **The self-scan ledger** for the hidden groups this migration added: `-t 5` detects 66 today against 62 on 2026-11-23; nobody judged the four.
7. **A docs-status index gate.** The status-report skill expects `scripts/docs-index-check.sh`; this repository has no such script, so an unindexed report or a second "Latest snapshot" claim would pass.
8. **Flag-parser errors coded at the source** (`SetFlagErrorFunc`), which would remove the message-prefix rule.

## d) TOTALLY FUCKED UP

1. **One red run of the cmd suite is unexplained.** One `go test -count=1 ./cmd/ ./bdd/` run at about 13:30 failed in `cmd` while `bdd` passed; the output was cut to the last five lines, so the test name is lost. Seven other runs that day passed, among them `-race`, the sandbox and three back-to-back runs. Likeliest cause, by the order of the commands and not by evidence: the run came right after the `usage.paths` template edit and before the golden regeneration in the same command chain, so `TestErrorReferenceGolden` compared against the old `docs/ERROR_REFERENCE.md`. The alternative is a load-sensitive timing test (`TestRecordPrintPhaseSplitsWaitFromFormat` rests on a 40 ms fixture). Severity: an unexplained red is a CI risk until it is named. Mitigation: none needed if the first explanation holds; the row in section f names both probes.
2. **The exit-code rules are written in six places.** `AGENTS.md` ("Typed exit codes"), `HOW_TO_USE.md` ("Exit Codes"), `docs/TROUBLESHOOTING.md`, `FEATURES.md` (two rows), `docs/api/API.md` and the generated `docs/ERROR_REFERENCE.md` each state the five rules in their own words, written by six subagents in one afternoon. They agree today; nothing keeps them aligned. This session built the split brain it is documented to avoid.
3. **A sandbox-only defect shipped into the tree and was caught only by the last gate.** `cmd/error_templates_test.go` found the repository root through the path of the test file; the nix sandbox builds with `-trimpath`, which records that path module-relative, so three tests failed `nix flake check` with `lstat /build/source/cmd/github.com/LarsArtmann/art-dupl: no such file or directory` while `go test ./cmd/` was green. Fixed (root from the working directory; `go test -trimpath ./cmd/` passes); the lesson is in `AGENTS.md`. It cost one flake-check round and would have cost a red CI run had the session ended without that gate.
4. **Flag-parser errors are classified by message prefix.** `cmd/exit_codes.go` returns 2 for an error whose message starts with one of five pflag forms; pflag returns plain errors and fang reads the same prefixes (its source calls it a hack). A wording change in pflag silently turns exit 2 back into 1, and no test can see it before the dependency moves.
5. **The crawl prints uncoded text beside the coded failure.** A run that fails with `path.read` may also print `error: cannot stat …` or `error: walking …` from `cmd/run_crawl.go`, plain lines that predate the migration and are kept for the callers that do not read the coded error.
6. **The history of the migration is 163 commits of daemon slices.** Most are `chore: auto-commit N changed file(s)` commits that were never built one by one (the daemon's build gate judges the working tree); `git bisect` through 2026-12-28 to 2026-12-30 will stop on slices that do not compile. Nothing is pushed. Known behavior, recorded in `AGENTS.md`; the fix is an owner setting.

## Self-review: what was forgotten, what was stupid, what is better next time

- **Forgotten:** the test name of the red run (the output was tailed, not saved); `nix flake check` until the end of the session (a checkpoint run after the template tests were written would have found item d3 ninety minutes earlier); the two CI-only clone gates until this report; `scripts/citation-sweep.py` after the docs sweep; the website.
- **Stupid, and still done:** six hand-written copies of the exit rules (d2); a collector that rides a context value because the crawl function takes twelve positional parameters and nobody refactored it; waiting 5 hours 23 minutes for a provider reset because the standing rule forbids a provider switch without the owner (right by the rule, expensive by the clock).
- **Better next time:** run `nix flake check` when a change adds a test that walks the tree; save a failing suite's output to a file before anything else; give every table of exit codes one generated home before six writers start.
- **Did I lie?** No claim was made that I knew to be false. Three claims were looser than they should have been: "seven categories" stood in the `CHANGELOG.md` for an hour until a subagent counted eight (now verified against `0aab4daf~1`); "arch-lint OK" for single items rested on subagent reports until the flake check ran it on the whole tree; the first summary of the session said 101 codes, 102 and 103 followed as the work grew.
- **Ghost systems:** the unreadable-entry collector is a ghost for hash-only mode and the `--files` feed (b1). `ErrorHint` is reachable only through `cmd/art-dupl/main.go`, so in-process callers (tests, the BDD harness) never print the Fix lines; that is by design but untested as a contract. The type-load cache prototype (`ADR-0030`) was already a ghost before this session and is untouched.
- **Scope creep:** the four defect fixes and the two docs beyond the plan (`README.md`, `docs/TROUBLESHOOTING.md`) were found by the smoke test and the docs sweep; each is recorded in `CHANGELOG.md`. No unrelated code was touched.
- **Removed something useful?** `TestNoDuplicateErrorNewMessages` guarded against two sentinels with one message; with coded sentinels the identity is the code, and the one-family gate covers the dangerous case, but no rule now flags two codes with one message (section f, "errorgate: code shape and shared messages").
- **Split brains:** the exit rules (d2); the error-creation rules are stated in four places (`AGENTS.md`, `docs/api/API.md`, `TESTING.md`, ADR-0031); `README.md` and `HOW_TO_USE.md` each carry the five codes.
- **Tests:** good where behavior is small and pure (exit rules, annotation, collector, path validation). Weak where wording is the product: nothing checks that a template names real flags, nothing executes a Fix step, and the BDD helpers still match substrings (`assertErrorMessage` matches "error", "no such", "not found") and discard errors (`output, _ :=`).
- **Inherited claims:** the subagent reports were treated as claims and checked by whole-tree gates at the end, which caught one defect (d3) and two stale statements (a TODO row for work already done; a changelog count). The per-item claims ("0 issues", "no findings") were not re-run per item.

## e) WHAT WE SHOULD IMPROVE

| # | Improvement | Impact | Fix |
| - | ----------- | ------ | --- |
| 1 | Run `nix flake check` at the checkpoint where a tree-walking test or a new file lands | one round of a red CI avoided | add the rule to the close-out list in `AGENTS.md`; done for the root-finding rule, open as a habit |
| 2 | Save a failing suite's output before reading it | names flakes instead of losing them | `go test ./... > file 2>&1` then grep `--- FAIL`, never a bare `tail` |
| 3 | One generated home for the exit rules | removes a six-way split brain | the reference renderer already owns the section; turn the five hand-written copies into links (TODO row) |
| 4 | A mechanical reviewer for templates | the Fix and Way out lines are the product | a test that named flags and subcommands exist; a test that no internal identifier leaks (TODO row) |
| 5 | Code parser errors where they are born | exit 2 stops depending on pflag's wording | `SetFlagErrorFunc` and a coded unknown-command path (TODO row) |
| 6 | Crawl API: an options struct and a returned error | removes twelve positional parameters and the context-carried collector | `cmd/run_crawl.go` (TODO row) |
| 7 | A second provider path for subagents | 5 hours of wall time per limit hit | owner decision (section g, question 3) |
| 8 | A docs-status index gate | an unindexed report can pass unnoticed | a small script and a flake check (TODO row) |

## f) Next tasks

The route column says where each item went at report time: `TODO` is a row in `TODO_LIST.md` (section "Coded errors follow-ups"), `ROADMAP` is `ROADMAP.md` ("UX and Defaults" and "Documentation and Adoption"), `owner` is section g. Items 19 to 23 are ideas without a commitment.

<!-- check-rows:ledger -->

| # | Task | Impact | Effort | Category | Route |
| - | ---- | ------ | ------ | -------- | ----- |
| 1 | Verify CI on the coded-errors tree after the push: push `fork`, read the twelve required checks plus Fetchability, Self-Analysis and Clone Detection job by job with `scripts/ci-green.sh --sha <sha> --wait 20`, rerun a cancelled macOS lane once | Critical | S | Quality | owner question 1, TODO |
| 2 | Name the one red cmd run of 2026-12-30: edit a template and run the golden test without the update flag (it must fail by design), then `go test -count=20 ./cmd/` under load; a timing test that fails under load gets a timing review | High | S | Bug | TODO |
| 3 | Unreadable entries in hash-only mode and in the `--files` feed: wire the collector into `cmd/run_hash.go` and `feedFromStdin`, cover each with a mode-0000 test, and decide whether `--exclude-pattern` prunes a directory before the walk opens it | High | M | Bug | TODO (row of 2026-12-30) |
| 4 | Template guard test: named flags and subcommands exist, in `cmd/error_templates_test.go` (every `--flag` of a Fix or Way out is a flag of the command the text names; every `art-dupl <word>` a registered subcommand) | High | S | Quality | TODO |
| 5 | Read the 103 error templates against the binary: run the Fix step of ten sampled codes, unify the voice, and have the owner read the `usage.` table | High | M | Documentation | TODO |
| 6 | Code flag-parser errors at the source: `SetFlagErrorFunc` and the unknown-command path produce a coded `usage.flag` Rejection; the message-prefix rule in `cmd/exit_codes.go` stays as a fallback with a test | Medium | M | Quality | TODO |
| 7 | One source for the exit rules: the generated reference section is the statement, the five hand-written copies link to it | Medium | S | Documentation | TODO |
| 8 | Crawl API: options struct and an explicit error return for `crawlPathsWithFileCheck`; drop the two plain-text stderr lines once every caller reads the coded error | Medium | M | Cleanup | TODO |
| 9 | ADR for the three behavior changes of 2026-12-30 (missing path refused, unreadable entry fails the run, flag-parser errors exit 2) | Medium | S | Documentation | TODO |
| 10 | Website docs: exit codes and reading an error where the site documents CI usage | Medium | S | Documentation | TODO |
| 11 | Coverage of the new error units (`internal/errorgate`, `cmd/crawl_errors.go`, `cmd/exit_codes.go`, `errors/annotate.go`), with tests where a file stays below its package median | Medium | M | Quality | TODO |
| 12 | daemon-gate `detail`: test the uncoded-sentinel path (`daemon_gate.uncoded_sentinel`) in `scripts/daemon-gate/main_test.go` | Low | S | Quality | TODO |
| 13 | BDD helpers assert the code, not a substring: `assertErrorMessage` and `verifyBadFlag` in `bdd/error_handling_test.go` check `errorfamily.Code` and stop discarding the error | Medium | S | Quality | TODO |
| 14 | errorgate: code shape and shared messages (a code is lower-case `prefix.name`; two codes never share one message), in `internal/errorgate/scan.go` | Medium | S | Quality | TODO |
| 15 | Docs-status index gate: every dated report under `docs/status/` is indexed in `docs/status/README.md`, exactly one row claims "Latest snapshot", no link dangles; a flake check | Medium | S | Quality | TODO |
| 16 | Self-scan ledger: judge the four new hidden groups (66 detected against 62 on 2026-11-23) with `scripts/self-scan.sh` and `scripts/ledger-diff.sh`, before the 2027-01-17 due date | Medium | S | Cleanup | TODO |
| 17 | Archive the coded-errors migration plan with its per-file tables under `docs/planning/` (it lives in `~/.cache/art-dupl-erraudit/PLAN.md`, the only record of which file moved in which wave) | Medium | S | Documentation | TODO |
| 18 | `--exclude-pattern` pruning and the lenient-versus-strict crawl policy | Medium | M | Decision | owner question 2 (folded into item 3) |
| 19 | JSON error document for `--json` runs (`{code, family, message, fix, way_out}` on stderr) | Medium | M | Feature | ROADMAP |
| 20 | `art-dupl errors explain <code>`: one reference entry offline from the template registry | Low | M | Feature | ROADMAP |
| 21 | Error reference on the website: build `docs/ERROR_REFERENCE.md` into the site docs | Low | S | Documentation | ROADMAP |
| 22 | `--help` epilogue: one line that every error carries a code and where the reference lives | Low | S | Documentation | ROADMAP |
| 23 | Subagent provider policy after a limit hit | Medium | S | Process | owner question 3 |

## g) Questions for the owner

1. **May I push `fork`, and is this the v0.12.0 release candidate?** I cannot push without your word, and the CI lanes (macOS, windows, Fetchability) can only run after a push. The tree changes three behaviors users can see: a path that does not exist is refused with exit 2 (it was skipped with a line on stderr), an entry the crawl cannot read fails the run with exit 1 (it was skipped silently), and a wrong command line exits 2 (it exited 1).
2. **How strict should the crawl be?** I made an unreadable entry fail the run because the BuildFlow provider already fails on walk errors and a partial report is worse than an error. Should hash-only mode and the `--files` feed fail the same way (my assumption, item 3), or only warn, and should `--exclude-pattern` prune a directory before the walk opens it?
3. **After a provider limit, may a session switch providers?** The z.ai five-hour limit cost 5 hours 23 minutes today; the standing rule is to ask before any switch, so the session waited. Which provider may a session use as the fallback, or should it always wait?

## Report gates

Filled in after the report, the index row and the harvest were written:

- `dprint check` on this report, `docs/status/README.md`, `TODO_LIST.md`, `ROADMAP.md`.
- `scripts/check-docs-freshness.sh --strict` (the empty-snapshot guard for this file).
- `python3 scripts/citation-sweep.py` (the citation gate over the reports).
- `docs-gates freshness .`, `docs-gates cadence .`, `docs-gates rows` on this report.
