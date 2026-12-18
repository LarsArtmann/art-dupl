# Status Report — 2026-12-18 15:55 CET — `.buildflow.yml` deleter forensics (plan A26a)

**Session:** execute plan task A26a, "who deleted `.buildflow.yml` in `8ce90a47` and `57782482`".
**Branch:** `fork` · **HEAD:** `20e23c77` at writing (auto-commit daemon active; five BuildFlow pipelines live on the host, load about 100).
**Verdict:** the deleter is **not identified**. What is established: exact timelines for both deletions, a proof that each was a real deletion of a tracked file and not a rename, the source-level exclusion of the pipeline's own code and of the auto-commit daemon, and fourteen real pipeline runs on today's binary that left the file alone. One guard was added: the pre-commit hook now refuses a commit made while the file is missing or has lost a skip step.

---

## 1. The question and why it matters

`.buildflow.yml` carries the two `skip_steps` entries that keep BuildFlow's `go-auto-upgrade` away from this repository's v1-API JSON files (ADR-0024). The file was deleted twice, each time in an auto-commit that also carried the six re-poisoned files, and each deletion started a new jsonv2 recurrence (#19 to #21). Knowing the actor would end the restore ritual; not knowing it means the invariant has to be held by gates.

## 2. Timeline

Times in CET; the pipeline database records UTC. Source: `~/.local/state/buildflow/buildflow.db`, table `step_timings`, read-only.

| When (CET)                    | Window 1                                                                                                                        | Window 2                                                                                                                                     |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| Day before                    | 2026-11-15 12:14: the session report "jsonv2 recurrence #18 + protective skip" closes with the skip on disk                     | 2026-11-23 01:21: `.buildflow.yml` recreated from `c00f3222` (commit `fb34125f`); the skip verified live in a `buildflow --dry-run`          |
| Pipeline start                | 12:36:02, full run `20261115-113602-053e06bd`, BuildFlow `1d474a0`                                                              | 01:38:59, full run `20261123-003920-3eddced4`, BuildFlow `769b3a4`                                                                           |
| `go-auto-upgrade` detect      | 12:36:18 (repair to 12:36:44, verify to 12:36:50), all three phases `success`                                                   | 01:39:30 (repair to 01:39:48, verify to 01:40:00), all three phases `success`                                                                |
| Running at the commit instant | `nix-build` only (12:36:50 to 12:43:56, failed)                                                                                 | `nix-build` (01:40:01 to 01:48:33, failed) and the `go-structure-linter` repair (01:40:29 to 01:40:41)                                       |
| Daemon commit                 | 12:37:13: `8ce90a47`, 9 files (`D .buildflow.yml`, `M .golangci.yml`, `M go.mod`, six JSON files); its message says "8 changed" | 01:40:31: `57782482`, 14 files (`D .buildflow.yml`, `M .golangci.yml`, `M go.mod`, six JSON files, five more); its message says "13 changed" |
| Gap start to commit           | 71 s                                                                                                                            | 93 s                                                                                                                                         |

File history (`git log --diff-filter=AD -- .buildflow.yml`): added 2026-09-23 (`e4f5d7d1`), deleted 2026-11-15 (`8ce90a47`), re-added 2026-11-23 (`fb34125f`), deleted 2026-11-23 (`57782482`), re-added 2026-11-23 (`161b7dd9`). Exactly two deletions. Neither commit adds a file under any other BuildFlow config name (`.buildflow.yaml`, `buildflow.yml`, `buildflow.yaml`), so neither was a rename.

## 3. What was checked and what it showed

| #  | Check                                                                                                      | Result                                                                                                                                                                                                                                                                                                                                     |
| -- | ---------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1  | Pipeline database: every step of both runs, start and end per phase                                        | Table above. Stored outputs are counts only (for example `go-structure-linter`: 10 findings, 1 error); no logs are kept.                                                                                                                                                                                                                   |
| 2  | Other logs: `~/.local/state/pma/ai-run/*.json` (80 records), the journal, session transcripts              | No record of this repository for either window; no November session store survives for it.                                                                                                                                                                                                                                                 |
| 3  | Auto-commit daemon, 399 commits with a stated file count                                                   | 390 exact, 6 under, 3 over. Of the 5 commits that contain a deletion, the 4 mixed ones are under by exactly their deletion count, and the lone deletion commit `0df11e1c` states 1 and deletes 1. The daemon commits a deletion on its own, so the file was gone within about one poll of each commit.                                     |
| 4  | Daemon source (`pma-daemon/committer/status.go`, projects-management-automation)                           | Its comment states the mechanism: the status parser drops an unstaged deletion into no bucket, while the commit still removes the file (its issue #360). Nothing in the daemon deletes a working-tree file; its `os.Remove` calls hit a pid file, lock files and recorder files.                                                           |
| 5  | BuildFlow source at `1d474a0`: every production `os.Remove`, `os.RemoveAll`, `os.Rename` site              | Probe files (`.buildflow-envguard-*`, the doctor's probe file and directory), a temp report, a temp dir, an audit-log retention sweep, the pre-commit hook path it installs, a telemetry opt-out file, a journal file, cache paths. None touches the config.                                                                               |
| 6  | BuildFlow source at `1d474a0`: every caller of the config path resolvers, and every writer under `config/` | Readers only (the loader, doctor checks, the config CLI); the sole writer is `buildflow config init`, which writes defaults.                                                                                                                                                                                                               |
| 7  | BuildFlow source at `1d474a0`: git subcommands that discard or remove tracked files                        | One: `git read-tree HEAD` in `tools/providers/cmdrun_nix.go`, a repair for a corrupt index. It rewrites the index only and cannot remove a working-tree file.                                                                                                                                                                              |
| 8  | The launcher: shell aliases, functions, `direnv`                                                           | `buildflow` is invoked plainly from four shell configs, the system flake and `.envrc`; nothing stashes or cleans first.                                                                                                                                                                                                                    |
| 9  | Probe, today's binary `0e03d480-dirty`, scratch clone at `7af38f97`, single step in fix mode               | `gitignore-upserter` (28 s), `nix-checker` (4 s), `dprint-format` (7 s) and `go-structure-linter` (17 s) ran and left the file in place with no other change. `golangci-lint-auto-configure` and `go-auto-upgrade` refused to run (disabled via `skip_steps`), so they were not exercised. `preflight-doctor` is not a runnable step name. |
| 10 | Real runs since 2026-12-16 on today's binary                                                               | 14 full runs of this repository are recorded, one of them with 83 steps. None records `go-auto-upgrade`; other repositories recorded 421 such rows in the same days. The file is present with both skip steps and the tree is not poisoned.                                                                                                |

## 4. Actors

| Actor                                    | Status                        | Basis                                                                              |
| ---------------------------------------- | ----------------------------- | ---------------------------------------------------------------------------------- |
| BuildFlow's own code (November revision) | Excluded as the deleter       | Checks 5 to 7. An external command that a step spawns is not excluded by this.     |
| Auto-commit daemon                       | Excluded as the deleter       | Checks 3 and 4: it records the deletion, it makes none.                            |
| The command that launched both pipelines | Not a deleter by construction | Check 8.                                                                           |
| Agent session working in the repository  | Not excluded                  | Sessions were active around both windows; their transcripts do not survive.        |
| Owner's own action at the keyboard       | Not excluded                  | Both pipelines were started by hand; nothing records what else ran in that minute. |

**Most likely actor: undetermined.** The deletion is bounded to about one daemon poll before each commit, 12:36 to 12:37:13 on 2026-11-15 and 01:39 to 01:40:31 on 2026-11-23, which is the first minute of each pipeline or the minute before it.

**One inference did not hold up.** I first reasoned that the file must have been gone before `go-auto-upgrade`'s detect phase, because its skip lives in that file. That holds only if the skip was honoured inside a `--fix` run by the November binaries, and it cannot be verified: no pipeline ran between the moment the skip was written and window 1, and the live verification before window 2 was a dry run. So "gone within the first 16 seconds" is not claimed here.

## 5. Guards

| Guard                                  | State                                                                                                                                                      |
| -------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/pipelineconfig` in the suite | Since 2026-11-23: fails when the file is missing or a skip step is lost, and prints the restore ritual.                                                    |
| `scripts/session-start.sh`             | Since 2026-12-17: checks the file and both skip steps at every session start.                                                                              |
| `.githooks/pre-commit`                 | **New, 2026-12-18:** a fourth fail-closed check runs the same two tests, so a manual commit made while the file is gone or a skip step is lost is refused. |
| Auto-commit daemon path                | Not covered by the hook: its path bypasses git hooks. The suite gate and the session-start script are the backstop.                                        |

Proof of the new check, in a scratch clone with the hook installed: a clean tree commits (exit 0, 1 s); with `.buildflow.yml` removed the commit is refused (exit 1, `TestBuildflowConfigExists` and `TestBuildflowConfigKeepsGoAutoUpgradeSkipped` fail naming the restore command, HEAD unmoved); with the `go-auto-upgrade` skip line removed it is refused (exit 1, HEAD unmoved); after `git restore` it commits again.

**Proposal that would answer the question next time:** have BuildFlow log, at the start of every run, which config file it resolved and which steps that file skips. A pipeline that starts without the file would then leave a timestamped line, and the pipeline database already holds the step rows around it. This is an upstream change (repository BuildFlow) and is routed to the TODO list.

## 6. Honest review

### a) FULLY DONE

- A26a.1 timeline from the pipeline database, with per-phase start and end times.
- A26a.2 search for daemon and pipeline logs; the result is that none survive, which is itself the finding.
- A26a.3 the actor table above.
- A26a.4a and A26a.4b: this report, with the guard section and the new pre-commit check.
- Correction of my own earlier record: the execution-log rows for A14a, A14b and A22b had been appended to the plan's overview table instead of its log; they were moved (cell-by-cell comparison against the previous state).

### b) PARTIALLY DONE

- The single-step probe covered four steps; two update tools refused to run because the current config skips them. The first probe line for `preflight-doctor` was void (unknown step name) and is not counted.

### c) NOT STARTED

- A faithful reproduction with the November binary on the November tree. No build of `1d474a0` exists on this machine, and building one under the current host load was not worth it.

### d) TOTALLY FUCKED UP

- An ordering inference was stated as settled in my working notes before its premise (the skip honoured in fix mode) was checked. It is withdrawn in section 4.
- A first verification script compared rows with a regex that required padded cells and reported three false mismatches; the cell-level comparison replaced it.

### e) WHAT WE SHOULD IMPROVE (session-level lessons)

- Bound a deletion by what the committer does with deletions, not by assumed poll intervals: here the daemon's own counting quirk (it undercounts by exactly its deletions) proved it commits a lone deletion, which is what makes the one-minute bound legitimate.
- Read the tool's source at the revision that ran, not the checkout's head. The deleter question became answerable-in-the-negative only because BuildFlow keeps its history locally.
- Withdrawn inferences belong in the report, next to the surviving ones.

## f) Up to 50 things to get done next

~~1. Reconstruct the two deletion windows from commit and file mtimes (`8ce90a47`, `57782482`).~~ done 2026-12-18: section 2, from the pipeline database; both commits are dated by their author time, 2026-11-15 12:37:13 and 2026-11-23 01:40:31 CET.
~~2. Daemon and pipeline logs for both windows.~~ done 2026-12-18: none exist; stored step outputs are counts only, the pma run records never name this repository, the journal is empty, and no session store from November survives.
~~3. List actors active in each window.~~ done 2026-12-18: section 4.
~~4. Write-up: the timeline and the most likely actor.~~ done 2026-12-18: this report; the actor is undetermined and the report says so.
~~5. Add the guard proposal to the write-up.~~ done 2026-12-18: section 5; the pre-commit hook runs the pipeline config gate as its fourth check, proven in a scratch clone.
~~6. Name the deleter.~~ decided 2026-12-18: not identified after every check that could exclude an actor; no further forensics funded unless the file disappears a third time (owner question Q4, answered by recommendation). The conditional next action is written in the struck TODO row for this task.
~~7. Probe every first-minute pipeline step singly with today's binary.~~ decided 2026-12-18: not run. Today's binary left the file intact in 14 real runs, so the probe would test a binary that no longer shows the behavior; the four steps that did run are negative.
~~8. Ask BuildFlow upstream for a start-of-run log line naming the resolved config file and its skip steps.~~ routed 2026-12-18: the open TODO row "Log the resolved config file and its skip steps at run start" under "BuildFlow upstream"; filing it is left to the session that runs the verify-before-filing and voice gates.

## g) Questions only the owner can answer

- **Q1: Who deleted `.buildflow.yml` twice, and is more forensics wanted?** DECIDED by recommendation 2026-12-18: unknown; stop here. The invariant is held by three gates (suite, session start, pre-commit). If it happens a third time, `git log --diff-filter=D -- .buildflow.yml` plus the pipeline database give the one-minute window, and the session-start script names the live pipelines. The owner was not present; revisit on the owner's word.
- **Q2: Keep the fourth pre-commit check although the daemon's path bypasses hooks?** DECIDED by recommendation 2026-12-18: yes. A manual commit is the one path a person controls, the check costs under a second, and its refusal message names the restore command. The owner was not present; revisit on the owner's word.
