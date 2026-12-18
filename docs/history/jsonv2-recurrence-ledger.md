# jsonv2 recurrence ledger

> **Point-in-time record.** This file is history, kept for evidence. The rules it taught
> live in `AGENTS.md`, in the "JSON canonical marshaler" bullet under Known Limitations.

Twenty-one times between 2026-09-23 and 2026-11-23 a tree, an auto-commit daemon or a
BuildFlow repair step re-migrated production files of art-dupl to direct `encoding/json/v2`
imports, and each time the tree was restored. The entries below moved here verbatim from
`AGENTS.md` on 2026-12-17 (plan A12.6), where they had grown into a 20 KB block that every
session loaded.

How to read it:

- The first bullet opens with the marshaling rules the regressions violated, then carries
  the recurrences up to #16 (the first three carry no number in its text).
- Each following bullet is one recurrence, #17 to #21.
- The count is reconciled against `git log --grep='recurrence'` (entry T19, 2026-10-11):
  git history is the canonical count.

## The ledger, verbatim

- **JSON canonical marshaler (ADR-0024)**: all production marshaling goes through `internal/jsonutil.MarshalIndent`/`Marshal` (no HTML escaping, no trailing newline — byte-identical to the v2-era wire format). Never call `json.Marshal`/`json.Encoder` directly in production code — direct v1 calls re-introduce HTML escaping and trailing newlines. `GOEXPERIMENT=jsonv2` stays set (engine under the stable v1 API); output bytes are experiment-independent by construction. **Recurrence (fixed 2026-09-24)**: auto-commit `30d7c6ab` re-migrated `internal/jsonutil` + `config/config_enum_test.go` to direct v2 imports (Duration refusal + wrong empty-indent output returned; the same breakage class as 2026-09-23) — restored to the v1-only implementations. The v1-only rule above is the invariant: any direct `encoding/json/v2` import in a Duration-bearing or output-wire path is a regression, even when a commit message looks routine. **Recurrence #4 (restored 2026-10-04)**: auto-commit `758646e5` (2026-10-03, four days after recurrence #3) again re-migrated `internal/jsonutil/jsonutil.go` + `config/config_migrate.go` to direct v2 imports — the SAME class a fourth time; `go test ./config/` failed with the Duration refusal and `internal/jsonutil` failed the empty-indent test, and the `jsonv2gate` scanner named both files. Restored from `758646e5^` (the known-good v1 state). Pattern across all four recurrences: the auto-commit daemon packages an in-flight or foreign migration edit; the jsonv2gate test is the only thing that catches it deterministically — keep it green and treat a red jsonv2gate as a restore-from-parent, not a re-migration. **Recurrence #5 (restored 2026-10-05, plan T01)**: auto-commits `db992e16`/`b2a3b4ec` (2026-10-04) had re-migrated BOTH files AGAIN — caught because `TestProviderFindingsGolden` went red AND non-deterministic (pure-v2 `json.MarshalEncode` does not sort map keys and always emits zero numerics like `"confidence": 0`/`"column": 0`, so the golden flipped between orderings) plus the gate itself; restored both from `d8e53515` (the last v1-only state, diff-verified). The invariant is now MECHANICALLY gated: `internal/jsonv2gate` (AST scanner test, runs in the default suite) fails on any production file that imports v2/jsontext while declaring a wire-facing `time.Duration` field, and requires reviewed rationale for any other production v2 import (`pkg/artdupl/types.go` was migrated to the v1 API by that gate on 2026-09-25 — it carried `Timeout time.Duration json:"timeout"` next to a v2 import, the exact latent-crash class). **Recurrence #6 (restored 2026-10-06)**: auto-commit `b729d8a7` (the 33-file sweep that also carried an unrelated docs-health session's leftovers) re-migrated BOTH files again; caught by the boundary gate's fresh `-count=1` run BEFORE any consumer rebuilt, restored verbatim from `b729d8a7^` (commit `2e3d3cd7`). **Recurrence #7 (restored 2026-10-11, commit `d3c326b7`)**: auto-commit `1215f59b` re-migrated BOTH files AND reverted the enum helpers' fresh v1 migration from `3b7fba94` — the daemon packaged a foreign in-flight edit while its author was still working; same catch path (tests + jsonv2gate), same restore-from-parent remedy. **Counter reconciliation (2026-10-11, plan T19): git history is the canonical count — #1..#7 verified by `git log --grep='recurrence'`** (the earlier in-tree mentions of "SIX"/"#8" were prose drift; this paragraph is now the single numbered ledger). **Recurrence #8 (restored 2026-10-16)**: auto-commit `7348b4ba` (2026-10-11 23:15) re-migrated `internal/jsonutil/jsonutil.go` + `config/config_migrate.go` AND `pkg/enum/enum.go` to direct v2 imports — the class now reaches beyond the two usual files, so the restore-from-parent checklist is: check the commit's full file list, not just the usual pair; caught by a fresh `-count=1` run, restored verbatim from `d3c326b7`. The class has fired EIGHT times; the daemon-hardening owner question (exclusion list vs pre-commit jsonv2gate hook, report §g Q1 since session 2) is the only structural fix. **Recurrence #9 (restored 2026-10-16, GitHub-issues session)**: auto-commit `05313e64` (the 11-file sweep, 03:08) re-migrated ALL THREE files again — and packaged the recurrence-#8 LEDGER UPDATE in the same commit, so AGENTS.md claimed the class was fixed while the tree was red; caught by the boundary gate's fresh `-count=1` run at the start of the 2026-10-16 issue-resolution session, restored verbatim from `d3c326b7` (diff-verified pure v2 re-migration, no other content). Lesson: a ledger entry committed by the daemon in the SAME commit as a re-migration is not evidence of anything — only a fresh `-count=1` run is. **Recurrence #10 (restored 2026-10-16, upstream-merge session)**: auto-commit `f8724119` (8-file sweep) re-migrated all three files again — AND was pushed to origin before any gate ran; caught by the task-boundary fast gate at the start of the golangci/dupl upstream-merge session, restored verbatim from `f8724119^` (diff-verified pure re-migration; the commit's other five files were unrelated daemon content and kept). The class has now fired TEN times and once reached the REMOTE — run the fast gate before pushing, not only at task boundaries. **Recurrence #11 (restored 2026-10-24, Ctrl+C-shutdown session)**: auto-commit `daf22c5a` (2026-10-17) re-migrated all three files again, and `93432fd9` (2026-10-18) reformatted `internal/jsonutil/jsonutil.go` on top of the broken state — the v2 file stayed broken and UNDETECTED for a week because no fresh `-count=1`/gate run happened in between; caught by the task-boundary fast gate at the start of this session, restored verbatim from `7e5dd8f9` (the recurrence-#10 restore; diff-verified pure reversal of both daemon commits). Lesson: the class survives any number of follow-up daemon commits while a plain `go build` stays green — only the gate/test run catches it, and the restore source is the last RESTORE commit, not the offending commit's parent (here the parent was already v2). **Recurrence #12 (restored 2026-10-24, close-out session) + STRUCTURAL FIX** — **RESOLVED 2026-12-17 (plan A5, decided on the plan's recommendation): `core.hooksPath=.githooks` is set repo-locally**, so git runs the tracked `.githooks/pre-commit` and no longer runs `.git/hooks/pre-commit` (BuildFlow's; its findings gate exits non-zero on pre-existing findings, 98 at error across five tools on 2026-12-17, and bricked every manual commit from 2026-11-23; BuildFlow's pre-commit mode is deliberately not chained, its disabled-linters guard is, in `--check` mode). The tracked hook fails closed on three classes: the jsonv2gate test, the go-line pin (go.mod and `.golangci.yml` must name the same three-part version) and the disabled-linters guard. Proof in a scratch clone (2026-12-17): a clean commit passes; a poisoned `pkg/enum/enum.go`, a pin flipped to `go 1.27` and a re-added `tagliatelle` each exit 1 and leave HEAD unmoved. From 2026-11-23 to 2026-12-17 no hooksPath was set in any scope, the tracked hook sat un-run and the class reached #21. **`git config --get core.hooksPath` must print `.githooks`; an empty value means the gate is dead again**, and until it is restored the invariant lives only in the suite (`-count=1` runs at session start and before any push). The auto-commit daemon bypasses git hooks either way, so the session-start run stays. Original #12 entry follows. auto-commit `e41c7d71` (08:47, while the repo sat parked) re-migrated all three files AGAIN — the jsonutil v2 encoder even shipped an EMPTY `if indent != "" || prefix != "" {}` block (indent silently ignored); restored verbatim from `018994d0` (landed as daemon commit `91419533`). Root-cause hole found this time: the global `~/.gitconfig` sets `core.hooksPath=.githooks`, but `.githooks/` was MISSING (untracked dir, killed by `git clean`) — no pre-commit hook ran at all and `.git/hooks/pre-commit` (BuildFlow's) was silently bypassed. **Fix: `.githooks/pre-commit` is now a TRACKED, executable hook running `go test -count=1 ./internal/jsonv2gate/`, blocking the commit on red** (fail-open only if `go` is absent, so the daemon never bricks; E2E-verified in a scratch clone — real poison rejected exit 1 with all three files named, green tree commits fine). It deliberately does NOT gate on `buildflow --build-mode pre-commit`: its findings gate is red on pre-existing conditions (AGENTS.md size, go-structure-linter advisories, nix-fmt roundtrip infra error) and would brick the daemon — restore that layer once a buildflow pre-commit run is green. The BuildFlow-side daemon-exclusion option (§g Q1) is now belt-and-suspenders, not the only defense. **Recurrence #13 (restored 2026-10-30, GitHub-issues session)**: the tree sat re-migrated at session start (all three files, pure v2 diff vs `91419533`) — the pre-commit hook did NOT block it because these were daemon commits made BEFORE the hook existed / via a path that bypassed it; caught by the session's first fresh `go test ./... -count=1`, restored verbatim from `91419533` (diff-verified: only the three files). Reminder: the hook guards future commits, but a red tree arriving from OUTSIDE (older daemon commits, checkouts of bad states) still needs a fresh test run to catch. **Recurrence #14 (restored 2026-11-06, GitHub-issues session)**: all three files sat re-migrated at session start (neither the hook nor a gate had run since the daemon commits), AND the tree would not build at all —
  the `chore(deps): update dependencies to latest` sweeps bumped the indirect `github.com/a-h/parse` pseudo-version while
  downgrading `github.com/a-h/templ` to v0.3.1070, so templ's parsers no longer satisfied `parse.Parser` (11 build errors
  inside the dependency). Restored the three files verbatim from `91419533` and pinned parse back to templ's declared
  requirement (`v0.0.0-20250122154542-74294addb73e`). **Dependency rule**: `github.com/a-h/parse` is pinned BY templ's
  go.mod (`templ` v0.3.1070 AND v0.3.1100 both require 20250122); `go get -u` must not bump it, and a `templ`/`parse`
  mismatch surfaces only as compile errors inside the dependency package — `go build ./...` after every dependency sweep,
  before tests. **Recurrence #15 (restored 2026-11-14, session-start gate)**: the tree sat re-migrated for 8 days —
  commit `5412d55d` (2026-11-06 dependency-refresh sweep) carried all three files' v2 state as its FIRST post-`91419533`
  appearance AND its own commit message NAMED the regression class and committed it anyway ("this commit does not address
  it") — the playbook says a red jsonv2gate is a restore-from-parent signal, never describe-and-commit; a follow-up daemon
  commit `58a00075` (2026-11-14, flake.lock sweep) re-touched jsonutil on top. Caught by the session-start fresh
  `go test -count=1 ./internal/jsonv2gate/` run; restored verbatim from `91419533` (landed as daemon commit `b480e26a`,
  0-line diff vs the restore source). Two facts verified this session: the tracked `.githooks/pre-commit` hook WORKS
  (live-tested in a scratch clone: poisoned enum.go rejected, no commit created) and WAS tracked at `5412d55d^` — so the
  hook was bypassed by the committing session (suspects: `--no-verify`, a no-`go` fail-open env, or a missing on-disk
  hook file at that moment; mechanism undetermined). Lesson: never commit this repo with `--no-verify`; and the hook
  only guards commits made through it — a red state arriving from OUTSIDE (older commits, foreign sessions) still needs
  the session-start fresh gate, which is exactly what caught #15. **Recurrence #16 (restored 2026-11-15, session-start
  gate)**: daemon commit `a1e60b6c` (2026-11-14, "11 changed files") re-migrated SIX files — the three usual ones PLUS
  `baseline/baseline.go` and `config/enum_helpers.go` (the class now reaches five production files). Caught by the
  session-start fresh `go test -count=1 ./internal/jsonv2gate/` run. **New lesson — restore sources must be chosen PER
  FILE**: `baseline.go` at HEAD carried the real ADR-0029 `AnalyzerIdentity` feature work on top of the v2 import, so a
  blanket restore-from-`91419533` would have silently deleted the feature (diff EVERY file against the restore source
  first; if a file carries feature work, restore from its last feature-carrying v1 commit — here `3cf34a23`, 2026-11-06).
  Plain files restored from `91419533` as before. Landed as daemon commit `7f7a58da`; verified green: full suite,
  boundary fast gate, arch-lint, self-scan `-t 5` (0 shown). Operational note (**mechanism CORRECTED 2026-11-15,
  see #17**): the first `git checkout <sha> -- <files>` restore "did NOT stick" was NOT a daemon race — BuildFlow's
  `go-auto-upgrade` repair tool rewrote the files mid-session; the `git restore --source=... --worktree --staged`
  retry stuck only because no pipeline was live at that moment. Verify a restore by grepping the content in the
  SAME command chain, not by trusting status output — and run `pgrep -af buildflow` BEFORE any forensic or restore
  work (a live pipeline rewrites Go files under you).
- **Recurrence #17 (2026-11-15 07:37, ROOT CAUSE CONFIRMED)**: daemon commit `2a9291ba` re-committed the poisoned
  v2 state ~11 minutes after the #16 restore landed — while a user-launched `buildflow --fix --build-mode=full`
  pipeline ran concurrently. **The engine is BuildFlow's `go-auto-upgrade` repair step** (fleet v1→v2 JSON
  migration policy) executing against this repo's ADR-0024 v1-API invariant: its own output names the rewrites
  (`rewrote: config/config_migrate.go, internal/jsonutil/jsonutil.go, pkg/artdupl/types.go + 1 more`), and its 79
  residual findings are the invariant HOLDING (Duration-wire and go-finding-boundary files correctly refuse
  migration). Every future `buildflow --fix` run re-poisons the tree; restore-only remediation is infinite churn.
  The #17 state itself was restored 2026-11-15 ~08:45 (per-file sources `91419533`/`3cf34a23`, diff-verified pure
  v2-import swaps, jsonv2gate + 34-pkg suite green) once the live pipeline exited — restore-only remains churn until
  Q1 lands. Structural fix PENDING owner Q1 (report §g): add `go-auto-upgrade` to `.buildflow.yml` `skip_steps` (exact
  precedent: the `golangci-lint-auto-configure` skip) and/or negotiate an upstream exclusion mechanism, plus
  root-cause the pre-commit hook bypass (`2a9291ba` is the SECOND commit to pass through the tracked hook).
  Session report: `docs/status/archived/2026-11-15_07-39_jsonv2-recurrence-16-root-caused-buildflow-go-auto-upgrade.md`.
  Lessons: (1) check `pgrep -af buildflow` before forensics — "file changed underneath me" means "another writer
  exists" first, mystery second; (2) ledger hypotheses stay marked as hypotheses until evidence lands (the #16
  note above carried a wrong mechanism for hours); (3) never pipe first-read gate output through `tail -N`.
- **Recurrence #18 (2026-11-15 09:40, skip landed same session)**: a fresh user-launched `buildflow --fix
  --build-mode=full` (pid 3847584, started 09:39:50) re-poisoned the SAME SIX files (jsonutil, config_migrate,
  config/enum_helpers, pkg/enum, baseline.go, pkg/artdupl/types.go — plus a legit flake.lock sweep) via
  `go-auto-upgrade`, committed by the daemon as `e0142e27` just 63 seconds after pipeline start (the rewriter fires
  EARLY). Caught by the session-start fresh jsonv2gate; restored with a SINGLE source `4c3e6b13` (the docs-wave
  commit, post-#17-restore) after diffing all six: zero feature work since, pure 11±-line import swaps — the
  #16 per-file rule collapses to one source whenever the diff-vs-known-good is pure poison. Verified green:
  jsonv2gate + full 34-pkg fresh suite. **Protective fix landed the same session**: `go-auto-upgrade` added to
  `.buildflow.yml` `skip_steps` (exact `golangci-lint-auto-configure` precedent, ADR-0024 rationale inline); the
  fleet-facing decision Q1 (keep the skip / upstream exclusion mechanism / migrate the policy) stays owner-gated.
  Lesson: restore-source choice = newest commit where the files were known-v1, proven by diff, not ritual.
- **Recurrence #19 (restored 2026-11-22, session-start gate)**: daemon commit `8ce90a47` (the "8 changed
  files" sweep) re-poisoned the SAME SIX files — last known-v1 at `d9e66e58`, diff-verified pure v2
  import swaps with zero feature work, single-source restore, jsonv2gate green in the same chain. The same
  commit also flipped the go.mod line to `go 1.27` and quoted `.golangci.yml` `run.go` (both restored to
  the unquoted `1.27.1` pin; the pin tests caught it). The `.buildflow.yml` `go-auto-upgrade` skip was
  ASSUMED to have held (then-hypothesis: a stale pipeline or direct repair-tool invocation) — **disproven
  by #20 forensics**: `8ce90a47` itself deleted `.buildflow.yml`, so no skip existed.
- **Recurrence #20 (restored 2026-11-23, session-start gate) + ROOT CAUSE of the #17–#19 skip failure**:
  a user `buildflow --fix` pipeline (~00:21:35, minutes after the prior session closed) re-poisoned the
  same six files + the go-line pin (file mtimes 00:22:41, daemon commit `cee67b4a` 00:23:31; a second
  pipeline at 00:32:15 found the tree already poisoned — mtimes prove it rewrote nothing). Forensics:
  **`8ce90a47` (the #19 commit) deleted `.buildflow.yml` in its entirety** — 41 lines carrying the
  `go-auto-upgrade` skip and the `golangci-lint-auto-configure` skip plus `env:`; the commit message
  doesn't even list the file among its "8 changed files". Every pipeline after 2026-11-15 12:37 ran
  with ZERO project overrides. Remediation (all diff-verified pure): six files from `e16e45f2`,
  go.mod + `.golangci.yml` pin from `0c486ae9` (pin tests green), `.buildflow.yml` recreated from
  `c00f3222` — skip verified LIVE via `buildflow --dry-run`: "go-auto-upgrade: skipped via skip_steps
  config". The DELETER remains unidentified (something removed the file during the 12:37 pipeline
  window); if `.buildflow.yml` vanishes again, that is the recurring destroyer and owner Q1 gains a
  second question. Lesson: stat mtimes reconstruct poison chronology when commit timestamps alone
  can't — the live pipeline was innocent until the mtimes placed the rewrite 10 minutes earlier.
- **Recurrence #21 (restored 2026-11-23 ~01:45, mid-sweep session) + the destroyer strikes a SECOND time**:
  daemon commit `57782482` DELETED `.buildflow.yml` again (same signature as `8ce90a47` in #20 —
  `git log --diff-filter=D -- .buildflow.yml` names both), so a live `buildflow --fix` pipeline
  (pid 1165938, started 01:38:58) ran with zero overrides and `go-auto-upgrade` re-poisoned the
  same six files + flipped the go-line pin (`go 1.27`, quoted `.golangci.yml` `run.go`). Caught
  mid-session by the sweep's config test failing with the Duration refusal. Restored (all
  diff-verified pure): six files from `fb34125f`, pins from `0c486ae9`, `.buildflow.yml` from
  `c00f3222`. TWO new facts: (1) `fb34125f` (the #20 remediation commit) itself shipped the
  FLIPPED pin — never trust a remediation commit's landed content, diff-verify in the restore
  chain; (2) the destroyer's deletion rides daemon auto-commits, and it has now fired twice, so
  owner Q1 gains a standing second question (WHO deletes the file). **Structural fix landed same
  session**: the `internal/pipelineconfig` gate (canary-verified green→red→green) fails the suite
  when `.buildflow.yml` is missing or loses either skip step (`go-auto-upgrade`,
  `golangci-lint-auto-configure`), naming the restore ritual — "skip verified live" is a
  point-in-time claim; the gate makes existence a continuously enforced invariant.

## Tolerances

- `config/config_test.go` imports `encoding/json/v2` directly (three `json.Unmarshal` calls). Deliberate: the `internal/jsonv2gate` scanner guards production files, and a test may call the v2 package; production output still goes through `internal/jsonutil` on the v1 API (recorded 2026-12-18).
