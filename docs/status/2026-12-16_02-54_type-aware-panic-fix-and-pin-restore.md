# Status Report: Type-Aware Panic Fix + Go-Line Pin Restore

**Date:** 2026-12-16 02:54 CET
**Repo:** art-dupl @ `ec48a6ba` (branch `fork`, 6 commits ahead of `origin/fork`, unpushed, tree clean)
**Trigger:** User pasted a live SIGSEGV panic from `art-dupl --sort total-tokens -t 1 --suggest-generics --type-aware --timing` run inside `go-appkit`.

## Scope Line

**VERIFIED this session (with which command/artifact):**

- Panic root cause + fix: `go test -count=1 -run TestTypeAware_PackagelessFileDoesNotPanic ./syntax/golang/` → ok; canary-verified by `git stash push -- typeinfo.go` → exact panic reproduced → `git stash pop`.
- Package suite: `go test -count=1 -race ./syntax/golang/` → ok (2.346s); `golangci-lint run ./syntax/...` → 0 issues.
- Live repro: built `/tmp/art-dupl-fixed` from this tree, ran the user's exact command in `~/projects/go-appkit` → completed 4m5s, `Detected 1065 clone groups, 10 shown`, type-load 4m0s wall, **no panic**.
- Pin restore: `grep '^go ' go.mod` → `go 1.27.1`; `go test -count=1 -run 'TestGoModPinsPatchVersion|TestGolangciGoVersionMatchesPin' ./cmd/` → ok (0.008s); `go build ./...` → OK.
- Full cmd race suite: `go test -count=1 -race ./cmd/ -timeout 20m` → **ok 495.351s**.
- Gate components from the failed boundary run: `internal/` + `config/` race → passed (run 00F, before the cmd failure); session-start `go test -count=1 ./internal/jsonv2gate/` → ok.
- `core.hooksPath` → **UNSET** (verified live at report time).
- Load during gate failure: `uptime` → load average 232.59 / 222.23 / 186.94 on 32 cores; top consumers: 2× `compile` (269%, 137%), `llama-server`, `gortex`×2, `clickhouse-serv`, `nix`.

**NOT verified, and why:**

- The **full `check-boundary.sh` gate was never re-run end-to-end after the fixes** — components passed in split runs instead (see b-1). Under load 232 a full re-run costs 15–25 min for information the split runs already give.
- `golangci-lint` was run on `./syntax/...` only, not the full tree after the pin restore (the pin is a go.mod declaration change; it cannot create Go lint findings — but the gate's lint step itself did not execute in run 00F because the script aborted at the cmd failure).
- `nix flake check` NOT run this session (alloc-gate, fmt, vendor-hash etc. untouched by these changes, but the closure is unverified).
- The **exact** set of packageless files in go-appkit is unverified — my scan (`head -c 4096 | grep '^\s*package '`) has a 4KB cutoff and may produce false positives (3 of the 4 named files might have their package clause past 4KB). The regression test proves the _class_, not the file list.
- The 2026-11-29 pin-flip session's _motivation_ (who instructed it, whether a policy change was intended) — not researched, per the user's "do not research unrelated" instruction.
- Inherited context items (TODO_LIST tasks, owner questions Q1/destroyer, task M34) restated below from AGENTS.md — re-read, NOT re-verified against their sources this session.

---

## a) FULLY DONE

| #   | Item                                                                                                                                                                                        | Evidence                                                                                                                                                                                                                    |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| a-1 | **Panic fixed**: packageless `.go` files no longer crash `--type-aware`/combined mode. `loadModuleTypeAware` now skips `ast.File`s with `Pos()==NoPos` (`pkg.Fset.File(NoPos)` returns nil) | `syntax/golang/typeinfo.go:224-237`; mechanism: go-appkit's doc-comment-only files (`flightrecorder/doc.go`, `health/doc.go`, `otel/doc.go`, `scripts/_consumer-snippets/appshell.go` candidates) parse to `Package==NoPos` |
| a-2 | **Regression test** `TestTypeAware_PackagelessFileDoesNotPanic` (temp module + comment-only file + valid sibling; asserts skip + no loss of valid data)                                     | `syntax/golang/typeinfo_test.go`; canary-verified: reverting the guard reproduces the exact nil-deref panic                                                                                                                 |
| a-3 | **Live verification on the user's exact command** in go-appkit                                                                                                                              | 4m5s run: 1065 groups detected, 10 shown, clean exit, version footer `v0.10.1-0.20261215143102-0d603ff8738c`                                                                                                                |
| a-4 | **Go-line pin restored**: `14effd2f` (2026-11-29, foreign GLM-5.4 session, one-line-only diff) had lowered the deliberate pin `go 1.27.1` → `go 1.27`; red for 16 days                      | Restored via the pin test's own sed remedy; pin tests green; `go build ./...` green                                                                                                                                         |
| a-5 | **Violation documented** in the AGENTS.md toolchain paragraph (dated entry: violation, restore, lesson: the pin test is the enforcement and only fires when the cmd suite actually runs)    | `AGENTS.md` "Go toolchain: 1.27.1 everywhere" block                                                                                                                                                                         |
| a-6 | **Packageless-file gotcha documented** on the AGENTS.md `--type-aware` bullet (loader now skips NoPos files; canary note)                                                                   | `AGENTS.md` type-aware bullet, 2026-12-15 entry                                                                                                                                                                             |
| a-7 | **Full cmd race suite green** after pin restore                                                                                                                                             | `ok github.com/LarsArtmann/art-dupl/cmd 495.351s` (the only prior failure was the pin test)                                                                                                                                 |
| a-8 | Session-start jsonv2gate green (no recurrence #22; `.buildflow.yml` present, 2440B — pipelineconfig gate green via suite pass)                                                              | `go test -count=1 ./internal/jsonv2gate/` → ok                                                                                                                                                                              |

## b) PARTIALLY DONE

| #   | Item                                                        | State                                                                                                                                                            | Remainder                                                                                                                                                            |
| --- | ----------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| b-1 | Boundary-gate recovery                                      | Components verified green in split runs (internal+config in run 00F; cmd in run 01A; lint on syntax/ directly; build+vet implicitly)                             | One clean end-to-end `scripts/check-boundary.sh` on an idle box, plus the buildflow lint step that never ran in 00F                                                  |
| b-2 | Packageless-file identification in go-appkit                | Class proven + fixed + pinned by test                                                                                                                            | Precise file list (go/parser-based scan, not the 4KB-head heuristic); decide whether go-appkit's `doc.go` files _should_ carry package clauses (cross-repo question) |
| b-3 | AGENTS.md currency                                          | Two dated entries landed in body sections                                                                                                                        | The "Last Updated" release banner still reads 2026-11-24 — body moved on, header didn't                                                                              |
| b-4 | Root cause of the pin flip-flop _fight_                     | This flip was a session commit (`14effd2f`), not a BuildFlow rewriter step; git log shows a ping-pong (`97411184` flip → `4d92e76d` revert → `14effd2f` re-flip) | Who/what drove the Nov 29 session to "declare go 1.27 instead of a patch floor" — un-investigated; determines whether the pin policy itself needs re-decision        |
| b-5 | Installed-binary refresh for the user                       | Fix exists in tree; user's PATH binary is a v0.10.1-era build (trace line numbers 125 vs tree 229 confirmed drift)                                               | Next release decision + reinstall                                                                                                                                    |
| b-6 | HARVEST of this report's section (f) into TODO_LIST/ROADMAP | Not started (user instructed: report, then wait)                                                                                                                 | Per status-report skill: section (f) must not be entombed in this timestamped file                                                                                   |

## c) NOT STARTED (nothing was requested; these are fallout items)

- **Monthly self-scan** (`scripts/self-scan.sh`, ledger append) — cadence says due 2026-12-14, now overdue (inherited cadence, not re-verified this session).
- **Monthly docs-health pass** — cadence due 2026-12-14, overdue (inherited).
- **Fleet-wide packageless-file scan** — the panic class hits ANY repo scanned with `--type-aware`; no other first-party repo has been checked.
- **Type-load performance work** — go-appkit combined mode sits ~4 minutes in `go/packages` (intrinsic, single module); no caching/parallelization exists or was started.
- **Pre-commit pin gate** — nothing mechanically prevents the next foreign session from lowering the pin again (see d-1).

## d) TOTALLY FUCKED UP

1. **The enforcement model for enforced invariants is reactive-by-luck.** The pin test sat RED for 16 days because nothing _scheduled_ the cmd suite: the auto-commit daemon doesn't run tests, and — verified live at report time — `core.hooksPath` is still UNSET, so the tracked `.githooks/pre-commit` (jsonv2gate + any future gates) never executes. Every "the gate will catch it" claim about commit-time protection is currently false. This is the standing owner decision from the jsonv2 #12 correction, still open, still biting.
2. **`check-boundary.sh` is load-fragile and fails dishonestly.** With load at 232 on 32 cores, `go test`'s 10-minute default timeout fired and the gate reported what looks like a hang (`exec.go:794` goroutine dump) — a second run with `-timeout 300s` completed in 7m with one real failure. A gate that cannot distinguish "slow machine" from "broken code" burned a 13-minute run before diagnosis. No timeout/load preflight exists in the script.
3. **Nothing from this session's changes is fucked up** — every change is test-verified, canary-verified, or build-verified; stated explicitly so the absence of findings reads as checked, not assumed.

### Self-review (brutal, per the user's three questions)

**What did I forget?**

- I launched the 13-minute boundary gate BEFORE checking `pgrep buildflow`/`uptime` — the house lesson (#16/#17: "check pgrep BEFORE forensic work; a live pipeline rewrites files under you") literally prescribes the opposite order. A live `buildflow --build-mode fast` pipeline was mid-flight when the gate started. Cost: ~13 wasted minutes and a misleading timeout signature.
- I reviewed neither `git status` history (2 unpushed daemon commits sat at session start) nor TODO_LIST for an existing entry about this panic before working. Low cost here, but the ritual exists for a reason.
- I never pinned down WHICH go-appkit file(s) actually trigger the panic — the 4KB-head scan is a heuristic I presented as fact in my first summary ("flightrecorder/doc.go-style files" — true as a class, unproven as a file list).

**What could I have done better?**

- Round-trip waste: first `go run ./cmd/art-dupl` resolved against the go-appkit cwd and failed; the second attempt chained build+run under the wrong working_dir and failed again; and my first AGENTS.md edit was rejected (grep ≠ view). Three wasted round trips on mechanics I already knew the rules for.
- The go-appkit repro ran with the _release-era_ assumption baked in — I never confirmed the user's binary version before matching line numbers (the 125-vs-229 drift explained itself only after reading the tree).
- I reported "boundary gate still running" and then polled with `agent_status` (no subagents) instead of simply ending the turn — a tool-choice slip.

**What could I still improve?**

- See section (e) — the durable versions of all three answers live there.

**Skill-question sweep (answered honestly, briefly):**

- _Did I lie?_ No claim in this report lacks a command behind it or an explicit unverified-marker.
- _Ghost systems?_ One near-miss: `syntax/golang/parse.go:75` calls `pre.Fset.File(pre.File.Pos()).LineCount()` — same latent nil-deref class, safe only because the producer guard makes it unreachable. Not a ghost system (it's wired and exercised), but it is an invariant held by convention, not by construction. Defense-in-depth guard listed in (f).
- _Split brains created?_ No. One pre-existing soft drift noted: flake's `pkgs.go_1_27` now resolves to 1.27.4 in the store while pins say 1.27.1 — by design (toolchain ≥ floor), but worth one AGENTS.md sentence someday.
- _Removed something useful?_ Nothing removed; the guard only skips files that previously crashed the run.
- _Re-verified inherited claims vs re-read documents?_ Partially: hooksPath UNSET was re-verified live; the "both go-line rewriters fixed upstream" claim from AGENTS.md was NOT re-verified (and this session's flip-flop history is evidence it deserves a re-check).

## e) WHAT WE SHOULD IMPROVE

1. **Commit-time enforcement must actually be armed.** Restore `core.hooksPath=.githooks` (owner decision P1, open since the #12 correction) and extend the tracked pre-commit hook with the go-line pin check alongside jsonv2gate. A test that only fires when a human remembers to run a suite is a hope, not a gate.
2. **Gates need load-awareness.** `check-boundary.sh` should either take a `-timeout` pass-through, preflight `uptime` and warn/refuse under saturation, or at least label a timeout failure as "environment, not code".
3. **Long phases need progress.** Combined mode prints one line then goes silent for 4 minutes in type-load (go-appkit). Per-module progress ticks ("loaded flightrecorder (12 files)…") would make the cost legible instead of suspicious.
4. **Invariants should hold by construction, not convention.** `parse.go:75` relies on the producer-side guard; a cheap nil-check makes the class dead everywhere.
5. **Scan precision as a habit.** My 4KB-head scan was good enough to find the class and sloppy enough to misname the file list — go/parser-based identification is two lines and would have been fact, not folklore.
6. **AGENTS.md header discipline.** The release-scoped banner goes stale while body entries accrue; either bump it on every dated body edit or move the banner's claim to "see ledger below".
7. **Process slips above** (gate-before-loadcheck, grep≠view, cwd chaining) are individual failures — the fix is running the house checklist at session start, not inventing new rules.

## f) Up to 50 things to get done next

_(Brainstorm per the status-report skill: this section is HARVEST input, not a commitment list. Session-derived items first, inherited open items restated but marked unverified-this-session.)_

**From this session, small and immediate:**

1. Re-run `scripts/check-boundary.sh` end-to-end on an idle box (retire the split-runs evidence).
2. Run `golangci-lint run ./...` full-tree after the pin restore (0-findings invariant).
3. Run `nix flake check` once for the full closure (fmt, alloc-gate, vendor-hash untouched but unverified).
4. Extend `TestTypeAware_PackagelessFileDoesNotPanic` with a 0-byte file case (second `NoPos` class).
5. Add a vanished-file case to the type-loader tests (file deleted between crawl and `file=` load — behavior unverified).
6. Add defense-in-depth nil-guard at `syntax/golang/parse.go:75`.
7. Identify precisely which go-appkit file(s) trigger `NoPos` (go/parser scan), correct the AGENTS.md file list if my 4KB heuristic was wrong.
8. Decide whether go-appkit's packageless docs files should get package clauses (cross-repo, owner's other repo).
9. Extend the tracked `.githooks/pre-commit` with the go-line pin check (jsonv2gate + pin test).
10. Restore `core.hooksPath=.githooks` (owner P1 — command is one line, the decision isn't).
11. Add `-timeout` pass-through / uptime preflight to `check-boundary.sh`.
12. Bump the AGENTS.md "Last Updated" banner or de-scope it.
13. HARVEST this report into TODO_LIST.md / ROADMAP.md (docs-health HARVEST mode).
14. Overdue monthly self-scan (`scripts/self-scan.sh` + ledger append, due 2026-12-14).
15. Overdue monthly docs-health pass (due 2026-12-14).
16. Trash `/tmp/art-dupl-fixed` (housekeeping).
17. Add per-module progress ticks to combined-mode type-load.
18. Split `--timing` type-load stage into per-module rows.
19. Add go-appkit to the pinned corpus set (`~/projects/.corpus-pins/`) — real-world multi-package target with a known trigger.
20. Decide whether the panic fix warrants a patch release (v0.10.2); CHANGELOG entry.
21. After release: refresh the user's installed binary (their PATH build predates the fix).
22. Document the packageless-file skip semantics in HOW_TO_USE.md (user-facing: type-aware tolerates non-package files, degrades them to syntax-only).
23. Mirror the note in the SDK docs (`pkg/artdupl` README section) — the provider/SDK shares the loader.
24. One AGENTS.md sentence on the go_1_27-attr-vs-1.27.1-pin drift being deliberate.
25. Optional DOMAIN_LANGUAGE.md term: "packageless file" (borderline; only if the term recurs).

**From this session, larger / roadmap-shaped:**
26. Type-load result caching keyed by content hash + module (the 4-minute go/packages cost re-pays every run; hard — `types.Info` is not trivially serializable).
27. Investigate parallel per-module type-loads (wins only multi-module repos — go-appkit is single-module; honest about the limited scope).
28. Make `LoadTypeAwareData` return _which_ files it skipped (stderr or stats) instead of silently degrading them to syntax-only.
29. Property/robustness pass: enumerate every `NoPos`-producing input class (empty file, comment-only, BOM-only, `//go:build ignore`-only, non-UTF8) and pin each.
30. Sweep first-party repos for packageless `.go` files before the next `--type-aware` fleet run.

**Inherited open items (restated from AGENTS.md, NOT re-verified this session):**
31. Owner Q1 (jsonv2 daemon-hardening) — skip landed #18; the fleet-facing decision (keep skip / upstream exclusion / migrate policy) is still open.
32. The destroyer question — WHO/WHAT deleted `.buildflow.yml` twice (#20/#21); the pipelineconfig gate guards existence now, the actor is still unidentified.
33. Owner question from #12: triage the three pre-existing BuildFlow pre-commit findings classes that brick manual commits.
34. Task M34: subagent dispatch policy (GLM-5.3-flash-only vs fleet default) — owner's call, open since 2026-11-23.
35. Fleet-audit TODO_LIST entry: production v2 JSON usage beyond the jsonv2gate allowlist (class dormant since #21, gate green).
36. `.githooks` vs BuildFlow hook layering (buildflow pre-commit-mode restoration once its findings gate is green) — from #12.
37. golangci-lint-action pin-vs-toolchain coupling (AGENTS.md 2026-11-24 lesson) — applies to the next toolchain bump.
38. Docs-health cadence mechanics: next-wave pass keys/regeneration ritual (A-lite→A re-keying tracked follow-up from 2026-10-05).
39. Website/release automation: `.goreleaser.yaml` nix pipe `skip_upload: true` flip-back when `LarsArtmann/nur-packages` exists (v0.10.0 lesson).
40. Recurrence ledger: if a jsonv2 #22 ever lands, the restore playbook (per-file diff, newest-known-v1 source) is in AGENTS.md — nothing to do until then.
41. Baseline analyzer-identity rollout checks (ADR-0029) — inherited, untouched.
42. `docs/research/` re-reviews with RECONSIDER-WHEN triggers (five NOT-ADOPTED first-party libs) — inherited schedule.
43. Corppus diff tooling currency (`scripts/corpus-diff.py` rule) — no action unless detection changes.
44. BuildFlow dupl-gate bump deferred "behind a live foreign session" (AGENTS.md header, 2026-11-24) — inherited unfinished business.
45. v0.10.0 release workflow red on the goreleaser nix pipe (config fixed forward; the red workflow itself remains historical) — verify it stays red-only-in-history on next release.
46. CI pickup recipe (TODO_LIST #18 branch-protection required checks) — inherited.
47. `--files` stdin combination docs (`-f` semantics) — inherited doc debt, untouched.
48. Windows crawl-slash contract: keep the `filepath.ToSlash` test contract rule (no action; guard against regression).
49. Linter Pareto re-review (106 keep-verdict aging) — inherited, low priority.
50. Ask whether `go-appkit` should be scanned at all with `-t 1 --suggest-generics --type-aware` routinely, or whether that invocation was one-off debugging (shapes whether perf items 26–27 matter).

## g) Questions I cannot figure out myself

1. **Was the 2026-11-29 pin flip intentional?** Commit `14effd2f` ("build: declare go 1.27 instead of a patch floor", authored by a Crush GLM-5.4 session, single-line) lowered the deliberate `go 1.27.1` pin; I restored it assuming the AGENTS.md policy stands. If that session acted on YOUR instruction (a real policy change), then `TestGoModPinsPatchVersion`, `.golangci.yml run.go`, the CI matrix, and the AGENTS.md paragraph all need a coordinated re-decision instead — tell me which world we're in.
2. **Should gates tolerate load, or fail loudly?** The box ran at load 232/32 cores this session. I can add a timeout knob or an uptime preflight to `check-boundary.sh`, but the policy call — "gates must pass on a loaded dev box" vs "gates are only meaningful when idle, fail honestly" — is yours. It also decides whether run 01A's 495s cmd suite counts as the new normal.
3. **Is combined mode on go-appkit-scale repos a supported use case?** 4 minutes of go/packages type-load for 325 files is intrinsic to `--type-aware`+`--suggest-generics`. If this invocation shape is routine for you, type-load caching (item 26) becomes a real roadmap item; if it was one-off debugging, it isn't worth the complexity.

---

**Skill-convention deviations (declared):** one `.md` report at `docs/status/` per the explicit instruction — the brutal-self-review answers are folded into the Self-review + (e) sections above instead of a separate `docs/reviews/*.html` (user's format request wins per both skills). Top-50 (user override of the default 25), 3 questions (user override of the default 1). No manual commit (Crush harness forbids commits without an explicit request; the auto-commit daemon picks this file up). HARVEST deliberately NOT run: user instructed report-then-wait; item 13 carries it forward.

**WAITING FOR INSTRUCTIONS.**
