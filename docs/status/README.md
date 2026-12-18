# 📊 art-dupl Status Reports

This directory contains comprehensive status reports for the art-dupl project.

## 📄 Recent Reports

| Date       | Time  | Report                                                                                                                                          | Key Highlights                                                                                                                                        |
| ---------- | ----- | ----------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-12-18 | 15:55 | [`.buildflow.yml` deleter forensics](./2026-12-18_15-55_buildflow-yml-deleter-forensics.md)                                                     | deleter not identified; the pipeline's own code and the auto-commit daemon are excluded at source level; the pre-commit hook now runs the config gate |
| 2026-12-16 | 08:57 | [Issue #15 `--json-out` second render target](./archived/2026-12-16_08-57_issue-15-json-out-render-target.md)                                   | `--json-out` written from the one scan; sidecar equals `--json`; follow-ups tracked in TODO_LIST                                                      |
| 2026-12-16 | 02:56 | [Kubernetes combined-mode first run](./archived/2026-12-16_02-56_kubernetes-combined-mode-first-run.md)                                         | k8s `b63bb470` in 2h53m: 2,046 detected, type-load 74% of wall; filed #16 to #20                                                                      |
| 2026-12-16 | 02:54 | [Type-aware panic fix + go-line pin restore](./archived/2026-12-16_02-54_type-aware-panic-fix-and-pin-restore.md)                               | packageless files skip the type loader; `go 1.27.1` pin restored                                                                                      |
| 2026-11-25 | 03:17 | [Duplication-trends proposal: evidence probe, review, self-review](./archived/2026-11-25_03-17_trends-proposal-evidence-probe-review-status.md) | what BuildFlow persists for art-dupl; the proposal's evidence base                                                                                    |
| 2026-11-25 | 01:42 | [erraudit `generic_return` disposition executed](./archived/2026-11-25_01-42_erraudit-generic-return-disposition-executed.md)                   | strict audit green with `generic_return` disabled                                                                                                     |
| 2026-11-24 | 19:01 | [Trends proposal self-review, round 2](./archived/2026-11-24_19-01_trends-proposal-storage-corrections-self-review.md)                          | storage corrections and a re-evaluation                                                                                                               |
| 2026-11-24 | 15:47 | [v0.10.0 released end to end](./archived/2026-11-24_15-47_v0100-release-complete-red-ci-era-closed.md)                                          | red-CI era closed; the release workflow blemish fix-forwarded                                                                                         |
| 2026-11-24 | 11:27 | [Duplication-trends dashboard proposal](./archived/2026-11-24_11-27_trends-proposal-self-review.md)                                             | proposal and brutal self-review                                                                                                                       |
| 2026-11-24 | 07:26 | [Red CI root-caused, v0.10.0 prep](./archived/2026-11-24_07-26_red-ci-rootcause-fixes-v0100-prep.md)                                            | windows, macOS and release-gate fixes shipped                                                                                                         |
| 2026-11-24 | 06:44 | [Docs-health audit battery green](./archived/2026-11-24_06-44_docs-health-audit-battery-green-2026-0x-sweep.md)                                 | battery 3 red to 5/5 pass; 2026-0x corpus swept                                                                                                       |
| 2026-11-23 | 04:27 | [Execution plan run, tiers 1 to 100](./archived/2026-11-23_04-27_execution-plan-run-tiers-1-to-100.md)                                          | fleet library review outcomes executed                                                                                                                |
| 2026-11-23 | 01:56 | [Dogfood sweep + recurrence #21](./archived/2026-11-23_01-56_dogfood-sweep-recurrence-21-pipelineconfig-gate.md)                                | `-t 1 --suggest-generics --type-aware`; the `internal/pipelineconfig` gate                                                                            |
| 2026-11-23 | 01:21 | [Fleet library review run](./archived/2026-11-23_01-21_fleet-lib-review-status.md)                                                              | 7 first-party libraries audited                                                                                                                       |
| 2026-11-23 | 01:18 | [Follow-up close-out: recurrence #20](./archived/2026-11-23_01-18_follow-up-close-out-recurrence-20-verification-battery.md)                    | verification battery, sandbox gate fix                                                                                                                |
| 2026-11-23 | 00:15 | [webphone detection precision](./archived/2026-11-23_00-15_webphone-detection-precision-signature-fragment.md)                                  | signature-fragment pattern, PATH-shadow warning, recurrence #19 restored                                                                              |
| 2026-11-15 | 12:14 | [jsonv2 recurrence #18 + protective skip](./archived/2026-11-15_12-14_jsonv2-recurrence-18-and-protective-skip-landed.md)                       | `go-auto-upgrade` skip landed and live-verified                                                                                                       |
| 2026-11-15 | 09:24 | [Docs-health wave completed + jsonv2 #17 restored](./archived/2026-11-15_09-24_docs-health-completion-and-jsonv2-restore.md)                    | docs-health wave done; tree restored                                                                                                                  |
| 2026-11-15 | 08:18 | [Docs-health cadence wave + 2026-0x triage](./archived/2026-11-15_08-18_docs-health-cadence-wave-and-2026-0x-docs-triage.md)                    | cadence wave and docs triage                                                                                                                          |
| 2026-11-15 | 07:39 | [jsonv2 recurrence #16 root-caused](./archived/2026-11-15_07-39_jsonv2-recurrence-16-root-caused-buildflow-go-auto-upgrade.md)                  | engine is BuildFlow `go-auto-upgrade`                                                                                                                 |
| 2026-11-06 | 09:09 | [Full status: follow-up execution](./archived/2026-11-06_09-09_full-status-follow-up-execution.md)                                              | a) done / b) partial / c) not started / d) still broken, 50 ranked next items, 3 owner questions                                                      |
| 2026-11-06 | 08:53 | [Issue follow-up queue](./archived/2026-11-06_08-53_issue-follow-up-queue.md)                                                                   | nix build repair (stale vendorHash FOD), ADR-0029, check --json, gate exit code, CSS value hashing, corpus-diff                                       |
| 2026-11-06 | 08:06 | [GitHub issues #9–#14 resolution](./archived/2026-11-06_08-06_github-issues-9-14-resolution.md)                                                 | Six issues closed with evidence; templ text hashing (CacheVersion 8), GoSnippet, baseline identity                                                    |
| 2026-01-22 | 02:08 | [Comprehensive Reflection & Execution Plan](./archived/2026-01-22_02-08_COMPREHENSIVE_REFLECTION_AND_EXECUTION_PLAN.md)                         | Critical reflection, 4-phase execution plan, work vs impact analysis                                                                                  |
| 2026-01-22 | 01:37 | [Session Summary & Next Steps](./archived/2026-01-22_01-37_SESSION_SUMMARY_AND_NEXT_STEPS.md)                                                   | Session metrics, 7/14 tasks completed, 100% test reliability                                                                                          |
| 2026-01-22 | 01:24 | [BDD Test Fixes & Quality Improvements](./archived/2026-01-22_01-24_BDD_TEST_FIXES_AND_QUALITY_IMPROVEMENTS.md)                                 | Test reliability: 81.5% → 100%, 10 tests fixed                                                                                                        |
| 2026-01-22 | 00:34 | [Fang Integration Comprehensive Status](./archived/2026-01-22_00-34_fang-integration-comprehensive-status.md)                                   | CLI framework integration                                                                                                                             |

> No dated report is live (2026-12-18): the rows above are archived, their links
> point into `./archived/`. The 28 undated legacy reports moved to
> `./archived/legacy-undated/` (listed in `./archived/MANIFEST-2026-12-18.md`).

## 📊 Current State

**Last Updated:** 2026-12-18

| Where to look                       | What it holds                                                              |
| ----------------------------------- | -------------------------------------------------------------------------- |
| `../../FEATURES.md`                 | what exists, by status                                                     |
| `../../TODO_LIST.md`                | open work, by priority                                                     |
| `../../ROADMAP.md`                  | direction and raw ideas                                                    |
| `./archived/`                       | dated snapshots (reports, plans, audits) and the undated legacy reports    |
| `./archived/MANIFEST-2026-12-18.md` | the reports archived on 2026-12-18 and the legacy files moved the same day |

- Dated live reports: none. The docs-health drain of 2026-12-18 gave every dated report a verdict on each item and archived all nineteen.
- Next docs-health pass: due 2027-01-18 (AGENTS.md, cadence bullet).
- The narrative this index carried from 2026-01-22 (task completion, lint violations, the milestones of that week) is archived as `./archived/2026-01-22_02-08_status-index-narrative.md`.
