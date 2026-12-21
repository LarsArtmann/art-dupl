> **Live remainder:** archived 2026-12-18 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Kubernetes combined-mode first run: timing, findings, and the generated-marker leak

**Date:** 2026-12-16 02:56 CET
**Scope line:** This report VERIFIES (all from this session's live run, artifacts under `~/.cache/art-dupl-k8s/`): the combined-mode run `art-dupl --sort total-tokens --suggest-generics --type-aware --timing` on a shallow clone of `kubernetes/kubernetes` HEAD `b63bb470` completed exit 0 in 2h53m56s (stage table below, quoted from `run.err`), found 2,046 groups / 664 shown / 231 generics-hinted groups (`run.log` footer + `grep -c`), 9,668 files discovered vs 13,982 non-vendor Go files present (`find` + stderr header), 3,851 files carrying `Code generated` markers, and ~300 generator-shaped files (deepcopy/defaults/conversion/swagger-doc) carrying NO marker (per-file `grep -q 'Code generated'`). It did NOT verify: the total-tokens ORDERING itself (text output prints no token values; only block order is observable — `--json` would be a 3h re-run), peak RSS over time (only two point samples; `--timing` reports allocation totals, not peak), the per-module breakdown of the 2h7m type-load (staging vs root), whether upstream k8s changed its generated-file marker convention (shallow clone = no git history), and the test-threshold accounting (`max(30, t)` assumed, not read from output). Session-start `pgrep -af buildflow` was SKIPPED during the run and run only at report time: four BuildFlow pipelines were LIVE throughout (pid 13190 full, 436964/3730565/3758433 fix) — nothing rewrote files under the run (jsonv2gate `-count=1` green at report time), but the check should have preceded the build. Repo pin at report time: **`ec48a6ba`** (tree clean); the analyzed binary was built from `996ea5d0` (v0.10.0-37-g996ea5d0, ldflags-stamped; footer visible in `run.log`).

## The owner question

"What does `art-dupl --sort total-tokens -t ... --suggest-generics --type-aware --timing` on https://github.com/kubernetes/kubernetes?" — `-t` was left open; default `-t 5` was used (stated in the reply).

## Run setup (what actually ran)

```bash
# binary
go build -ldflags "-X .../cmd.Version=$(git describe --tags --always) \
  -X .../cmd.Commit=$(git rev-parse --short HEAD) -X .../cmd.Date=unknown" \
  -o ~/.cache/art-dupl-k8s/art-dupl ./cmd/art-dupl
# corpus
git clone --depth 1 https://github.com/kubernetes/kubernetes   # 29s, HEAD b63bb470
# run
GOMEMLIMIT=55GiB ./art-dupl --sort total-tokens --suggest-generics \
  --type-aware --timing ~/.cache/art-dupl-k8s/kubernetes   # exit 0, 2h53m56s
```

Build gotchas hit (both self-inflicted, ~3 min wasted): `go build .` at repo root fails ("build constraints exclude all Go files"), and `go build -o out ./cmd` SUCCEEDS but writes a **1.6MB archive** (`!<arch>`), not a binary — `./cmd` is a library package; the main package is `./cmd/art-dupl`. The non-executable output then produced a confusing mvdan/sh "could not parse ... `>` must be followed by a word" error instead of a clean exec failure. Two false starts before the correct `./cmd/art-dupl` target.

## Stage timing (verbatim from `--timing` stderr)

<!-- check-rows:ledger -->

| Stage         | Time                                                         | Note (from the report itself)                      |
| ------------- | ------------------------------------------------------------ | -------------------------------------------------- |
| crawl         | 2.872s                                                       | wall; includes back-pressure while feeding parsers |
| parse         | 1m59.832s                                                    | active, summed across workers                      |
| serialize     | 2.002s                                                       | active                                             |
| tree-build    | 1m45.779s                                                    | active, excludes channel waits                     |
| **type-load** | **2h7m12.887s**                                              | wall; go/packages type check — 74% of total wall   |
| search        | 1h3m6.619s                                                   | wall; includes print back-pressure                 |
| print         | 44m52.803s                                                   | wall — 26% of total for formatting 664 groups      |
| total         | 2h53m56.144s                                                 | wall                                               |
| allocations   | 510,553,627 objects, 137 GiB, 465 GC cycles, 245.074ms pause | peak RSS not sampled                               |

type-load + search + print ≈ 3h55m > 2h54m total: print ran under search via back-pressure (the stage note says so explicitly). Type-load is sequential wall time; staging modules' go/packages loads also download module-cache deps over the network (not separately measured).

## Results

- **2,046 clone groups detected, 664 shown** (363 non-actionable, 1,019 filtered suppressed) — footer: `Detected 2046 clone groups, 664 shown (363 non-actionable, 1019 filtered suppressed). [art-dupl v0.10.0-37-g996ea5d0-996ea5d]`
- **231 shown groups carry `generics:` hints**; several largest families carry the `already instantiates shared generics — further extraction may be over-engineering` veto (DRA pools/allocator).
- Shown-group member paths: staging 713, pkg 497, test 180, cmd 46, plugin 23, hack 5, third_party 2 (awk bucket of `run.log`).
- Top groups (block order = `--sort total-tokens` desc; `N` = instance count):

<!-- check-rows:ledger -->

| N | First member (rel. to repo root)                                                                       | Generics hint                                           |
| - | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------- |
| 2 | test/e2e_node/criproxy/proxy_runtime_service.go (38-676)                                               | yes — types identical after rename, so plain Type-2 too |
| 3 | staging/…/dynamic-resource-allocation/structured/internal/experimental/pools_experimental.go (167-565) | yes — 142 type diffs, over-engineering veto             |
| 2 | staging/…/internal/experimental/allocator_experimental.go (851-1641)                                   | yes — 337 type diffs, over-engineering veto             |
| 2 | pkg/apis/core/types.go (3043-3300) ↔ staging/k8s.io/api/core/v1/types.go                               | no                                                      |
| 2 | pkg/apis/core/types.go (374-1001) ↔ staging api/core/v1                                                | no                                                      |
| 2 | staging/…/apiextensions-api/…/v1/marshal.go ↔ v1beta1                                                  | yes — 76 type diffs                                     |
| 2 | cmd/kubeadm/…/v1/defaults.go ↔ v1beta4/defaults.go                                                     | yes — 112 type diffs                                    |
| 2 | staging/…/internal/experimental/pools_experimental.go (36-565) ↔ incubating                            | yes — 88 type diffs, over-engineering veto              |
| 2 | staging/k8s.io/api/resource/v1/types.go ↔ v1beta2                                                      | no                                                      |
| 4 | staging/…/apiserver/…/matching_test.go + webhook_test.go (4×)                                          | no                                                      |
| 2 | staging/…/internal/incubating/consumable_capacity.go ↔ stable                                          | yes — 9 type diffs                                      |
| 2 | staging/k8s.io/api/flowcontrol/v1beta1/types.go ↔ v1beta2                                              | no                                                      |

The ranking is dominated by k8s's structural reality: versioned-API copies (v1/v1beta1/v1beta2/v1alpha3), the internal→versioned scheme mirror (`pkg/apis/core` ↔ `staging/k8s.io/api/core/v1`), DRA's experimental/incubating/stable triplets, kubeadm per-apiVersion defaults, and e2e_node vs e2e_node_windows criproxy twins.

## Finding: ~300 generated files leak in marker-less

k8s HEAD `b63bb470` ships ~300 generator-shaped files (deepcopy.go, defaults.go, conversion.go, types_swagger_doc_generated.go) with **no `Code generated` marker anywhere** (checked per-file; e.g. `staging/src/k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/deepcopy.go` opens license → `package` with no build tag and no marker). 3,851 other files DO carry markers and were filtered. gogenfilter's contract is content-marker-based (plus filename categories that don't include deepcopy/defaulter/swagger families), so these leak in and their cross-version copies dominate the top of the total-tokens ranking. **Not an art-dupl bug under the current contract** — but it changes how the ranking reads, and it may indicate an upstream k8s convention change (unverified: shallow clone has no history). Full classification by generator family NOT done (out of session scope).

## a) FULLY DONE

1. Binary built with stamped version (two false starts first — see gotchas above), verified via `version --short`.
2. Shallow k8s clone (29s, HEAD `b63bb470`) into `~/.cache/art-dupl-k8s/` (evidence home, not /tmp).
3. The full combined-mode run: exit 0, 2h53m56s, under `GOMEMLIMIT=55GiB` guard; no OOM, GC pause 245ms.
4. Timing table captured (verbatim above); allocation totals captured.
5. Results summarized to the owner: 2,046/664/231, area distribution, top families, the over-engineering veto behavior observed on real data.
6. Marker-leak discovery: measured (3851 marked vs ~300 unmarked generator-shaped files), classified as contract-compliant behavior, reported to owner with the "not a bug, changes ranking interpretation" framing.
7. Reply delivered with timing table + results + caveat (before the status report).
8. Late-but-closed: session-start jsonv2gate run at report time — `-count=1` GREEN (`ok .../internal/jsonv2gate 0.071s`), on the same tree the binary came from.
9. BuildFlow pipeline check at report time: four pipelines live; no interference observed (build + run + gate all green).
10. SHAs pinned both sides (art-dupl `ec48a6ba` report-time / `996ea5d0` build-time; k8s `b63bb470`).

## b) PARTIALLY DONE

~~1. **Memory profile**: allocation totals from `--timing` + two point-in-time RSS samples (0.5GB → 2.2GB during load start); no continuous peak-RSS sampling, so the true peak (likely during type-load retention + search) is unrecorded.~~ done 2026-12-18: `--timing` prints the peak memory row (plan A10; GitHub #17 closed).
~~2. **Type-load anatomy**: 2h7m total known; per-module split (root vs ~30 staging modules), network download share, and parallelization opportunities NOT measured.~~ done 2026-12-18 for the split: `--timing` prints per-module type-load rows (plan A10); the parallel loads are TODO_LIST row "Module type-load concurrency behind a flag" (plan A8; GitHub #16).
~~3. **Print stage**: 44m53s wall observed; suspected cause is `previewFirstLine` file reads + back-pressure — suspected only, NOT diagnosed (no profile, no experiment).~~ resolved 2026-12-18 by errata 1 and plan A10: the print row is search wait plus formatting, and `--timing` splits the two (GitHub #17 closed); previews are TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~4. **Sort verification**: block order taken as total-tokens desc; the actual token values are not printed in text output, so monotonicity is inferred, not proven (`--json` would show them).~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run" (the next k8s run takes `--json-out`, so the order is provable from the document).
~~5. **Marker-less leak**: counted (~300) and exampled, but not classified per generator family, and upstream convention change unverified.~~ resolved 2026-12-18 by errata 2 (67 files, not about 300): gogenfilter v3.8.0 detects `deepcopy.go` and `_*_swagger_doc_generated.go` by shape, with `deepcopy` and `swagger-doc` as `--include-generated` categories (gogenfilter#104, plan A2).
~~6. **Test-file share**: 180 member rows under `test/` known; group-level count and whether `-t 30` test-threshold shaped them NOT analyzed.~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".

## c) NOT STARTED

~~1. `--json` (or `--simple-json`) companion run for machine-readable total-tokens values and dedup-able ranking (~3h).~~ duplicate 2026-12-18: one run now yields both documents (`--json-out`, plan A10 and A11); the next k8s run is TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20).
~~2. Threshold sensitivity on k8s (`-t 3`, `-t 10`).~~ duplicate 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run" (threshold sweep).
~~3. Kubernetes as a recurring corpus entry (pinned worktree under `~/projects/.corpus-pins/`, committed benchmark doc under `docs/benchmarks/`, CPU-topology notes per house rules).~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20).
~~4. gogenfilter extension for k8s-generator families (deepcopy-gen/defaulter-gen/conversion-gen/swagger-doc) — owner decision pending (Q1).~~ decided 2026-12-18: gogenfilter v3.8.0 detects `deepcopy.go` and `_*_swagger_doc_generated.go` by shape, with `deepcopy` and `swagger-doc` as `--include-generated` categories (gogenfilter#104, plan A2).
~~5. Upstream verification of the k8s marker-convention question (needs k8s git history or upstream search).~~ done 2026-12-16 by errata 2: k8s's `hack/boilerplate/boilerplate.generatego.txt` is license-only; the census at `b63bb470` is in the errata.
~~6. Peak-RSS sampling in `--timing` (feature work).~~ done 2026-12-17: plan A10 peak memory row.
~~7. Per-module type-load breakdown in `--timing` (feature work).~~ done 2026-12-17: plan A10 per-module type-load rows.
~~8. Monthly self-scan (`scripts/self-scan.sh` + ledger append) — fleet cadence due 2026-12-14, already overdue before this session; untouched here.~~ done 2026-12-17: plan A13.
~~9. Docs-health cadence wave (due 2026-12-14 per AGENTS) — untouched; this report also pushes the live-report count past the 15-report cadence threshold (15 live before, 16 after).~~ adopted 2026-12-18: TODO_LIST row "Docs-health drain" (plan A14); part 1 ran on 2026-12-18.
~~10. HARVEST of this report's section (f) into TODO_LIST/ROADMAP — awaiting owner go-ahead per the wait-for-instructions contract.~~ done 2026-12-18: harvested by plan A14a; every item of this report carries its verdict or its TODO row.

## d) TOTALLY FUCKED UP

Nothing landed broken: exit 0, no source edits, no commits by me, gates green at report time, binary and results reproducible. Honest near-misses that could have been damage:

~~1. **Skipped the session-start jsonv2gate** (recurrence #13's standing rule) before building and running from the tree — caught up only at report time (green). Had the tree been poisoned by a daemon commit, I would have run a 3-hour analysis on it and pinned results to a broken build without noticing. The rule exists precisely for this session shape.~~ verified 2026-12-18: the ritual is `scripts/session-start.sh` (plan A6; GitHub #18 closed).
~~2. **Skipped `pgrep -af buildflow` before the build** — four BuildFlow pipelines were live the entire session; the #16/#17 lessons say check BEFORE forensic/build work because a live pipeline rewrites Go files under you. Nothing was rewritten this time (verified after the fact), but the miss was luck, not discipline.~~ verified 2026-12-18: the same script prints live BuildFlow pipelines before any build (plan A6).
~~3. Two failed build attempts from not checking the flake's `subPackages` (or `ls cmd/`) first — cheap waste, but the second failure produced a silent archive-not-binary that manifested as a confusing shell-parse error rather than a clear exec failure; I burned an extra round-trip diagnosing it.~~ verified 2026-12-18: AGENTS.md names the main package (`./cmd/art-dupl`, not `./cmd`) and the archive-not-binary failure mode.
~~4. k8s clone SHA was captured only at report time, not at run start — the run's provenance technically rests on "no pull happened in between", which is true but unrecorded when it mattered.~~ adopted 2026-12-18: TODO_LIST row "Scanned-tree provenance" (plan A16; GitHub #19) puts the analyzed tree's sha into every footer.

## e) WHAT WE SHOULD IMPROVE

~~1. **Print stage** (26% of wall on big repos): parallelize/`errgroup` the preview reads, or make previews lazy/optional (`--no-preview`), or reuse the already-parsed fragments instead of re-reading files in `previewFirstLine`.~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run" (lazy or parallel previews, `--no-preview`); the honest print split landed with plan A10.
~~2. **Type-load wall** (74% of wall): measure per-module; consider parallelizing independent module loads (root + staging are disjoint go.mod roots) and a pre-flight network-warm check. Both feature work, unprofiled.~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A8) and TODO_LIST row "Type-load cache spike" (plan A28).
~~3. **`--timing` completeness**: add peak RSS (`runtime.ReadMemStats` peak or `/proc/self/status` VmHWM at end) and per-module type-load rows — the two numbers this run lacked.~~ done 2026-12-17: plan A10 (peak memory row, per-module type-load rows).
~~4. **Machine-readable big-repo runs**: one run currently yields text OR JSON; a `--output-multiple` (or post-run JSON re-serialization from a saved report) would let rankings be diffed without a 3h re-run.~~ done 2026-12-17: `--json-out FILE` renders the JSON document beside any primary format from one analysis (plan A10, issue #15).
~~5. **Generated-marker contract**: decide (owner) whether gogenfilter grows a k8s-generator category or whether the "unmarked generated code" class is accepted as legitimate clone signal for k8s-like repos.~~ decided 2026-12-18: gogenfilter v3.8.0 detects `deepcopy.go` and `_*_swagger_doc_generated.go` by shape, with `deepcopy` and `swagger-doc` as `--include-generated` categories (gogenfilter#104, plan A2).
~~6. **Session discipline**: the two skipped pre-flight checks (jsonv2gate, pgrep buildflow) should be a single scripted session-start ritual, not memory-dependent steps.~~ done 2026-12-17: `scripts/session-start.sh` (plan A6; GitHub #18 closed).
~~7. **Corpus provenance**: capture + echo the analyzed tree's HEAD at run start (the tool could print the repo HEAD it analyzed when available — tiny feature, big provenance win).~~ duplicate 2026-12-18: TODO_LIST row "Scanned-tree provenance" (plan A16; GitHub #19).

## f) NEXT THINGS (brainstorm, ~35 — most are ROADMAP fuel, not commitments)

~~1. Run the session-start ritual NOW in every future session: fresh `-count=1` jsonv2gate + `pgrep -af buildflow`, before any build/run from the tree.~~ done 2026-12-17: `scripts/session-start.sh` (plan A6; GitHub #18 closed).
~~2. HARVEST this report: route section (f) items into TODO_LIST/ROADMAP with docs-health rigor (brainstorm rules apply).~~ done 2026-12-18: harvested by plan A14a.
~~3. Capture peak RSS in `--timing` (VmHWM read at finish; one line, zero risk).~~ done 2026-12-17: plan A10 peak memory row.
~~4. Add per-module type-load rows to `--timing`.~~ done 2026-12-17: plan A10 per-module type-load rows.
~~5. Diagnose the print stage: confirm preview-read share, then implement parallel or lazy previews.~~ done 2026-12-17 in part: the print row splits search wait from formatting (plan A10; GitHub #17 closed); lazy or parallel previews are TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~6. Add `--no-preview` (suppress `previewFirstLine` file reads) for huge-repo runs.~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~7. Prototype parallel module loads in `LoadTypeAwareData` (per-go.mod groups are disjoint; measure wall win on k8s).~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A8; GitHub #16).
~~8. Machine-readable companion output for big runs (JSON alongside text in one run, or cheap re-serialization).~~ done 2026-12-17: `--json-out FILE` renders the JSON document beside any primary format from one analysis (plan A10, issue #15).
~~9. Decide gogenfilter k8s-generator category (pending Q1 below); if yes, implement + corpus-validate on k8s clone.~~ done 2026-12-17: gogenfilter v3.8.0 detects `deepcopy.go` and `_*_swagger_doc_generated.go` by shape, with `deepcopy` and `swagger-doc` as `--include-generated` categories (gogenfilter#104, plan A2); the effect on a full k8s ranking is measured by TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20).
~~10. Verify upstream k8s generated-marker convention (clone with history or upstream search); record the verdict in the gogenfilter decision.~~ done 2026-12-16 by errata 2 (the k8s boilerplate is license-only).
~~11. Add kubernetes as a benchmark corpus entry: pinned worktree, committed timing doc, threshold choice (pending Q2).~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20).
~~12. Re-run the k8s corpus after any print/type-load perf fix to quantify the win (same SHA).~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20), which runs the worker sweep on `b63bb470`.
~~13. Threshold sweep on k8s (`-t 3`, `-t 10`) once the run cost drops below ~1h via fixes 5/7.~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~14. Test-file analysis pass on the k8s results (the 180 `test/` member rows): are the `-t 30` groups worth showing?~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~15. File the criproxy e2e_node/e2e_node_windows twin (676 lines) as a real k8s upstream dedup candidate — via verify-before-filing + github-voice if the owner wants upstream contribution.~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run" (owner decision).
~~16. Same for the DRA experimental/incubating/stable triplets: they are feature-gated copies; a generics or codegen-based dedup proposal could go upstream (owner decision).~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run" (owner decision).
~~17. Check whether `--suggest-generics`' over-engineering veto wording ("already instantiates shared generics") is actionable for the DRA families or correctly terminal (evidence: 3 top groups carry it).~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~18. Confirm the `already instantiates shared generics` detection against k8s generics usage (slices/maps funcs) — first corpus where the veto fires on a big scale.~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~19. Non-actionable share on k8s: 363 non-actionable of 2046 — mine the labels for new pattern candidates (house mining precedent: 2026-10-11 accept-directive mining).~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20); plan step A9.6 judges 20 non-actionable and 20 suppressed groups on this corpus.
~~20. The 1,019 filtered-suppressed groups: sample 20, verify each filter is correct (routine but never done on a k8s-scale corpus).~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20); plan step A9.6 judges 20 suppressed groups on this corpus.
~~21. Add the k8s clone stats to `docs/benchmarks/README.md` corpus table (even as one-off evidence) if not adopted as recurring.~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~22. `self-scan.sh` monthly cadence — OVERDUE (due 2026-12-14): run `-t 1 --type-aware` self-scan + append ledger.~~ done 2026-12-17: plan A13.
~~23. Docs-health cadence wave — OVERDUE (due 2026-12-14): archive drain so this report's arrival doesn't breach the 15-report threshold.~~ adopted 2026-12-18: TODO_LIST row "Docs-health drain" (plan A14).
~~24. Consider raising the cadence threshold or scheduling the wave automatically the month a big-repo report lands (owner call).~~ decided 2026-12-18 (decision Q7): one docs-gates change owns the cadence mechanics (plan A21c); the archive drain itself is plan A14.
~~25. Record the `./cmd` vs `./cmd/art-dupl` build gotcha in HOW_TO_USE or AGENTS Build section (done in AGENTS this session — verify it survived daemon commits).~~ done 2026-12-18: the AGENTS.md bullet "Main package is `./cmd/art-dupl`, NOT `./cmd`" survived the daemon commits and the diet.
~~26. Investigate why `go build -o out ./cmd` (library package) succeeds silently with an archive — a `--` guard or docs note could save the next session 3 minutes.~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~27. gogenfilter: filename-fallback heuristic for `*deepcopy.go` etc. WITHOUT markers (riskier than content-based; needs precision data from item 9).~~ superseded 2026-12-18: content-based shape detection shipped instead (gogenfilter v3.8.0, plan A2).
~~28. Extend `--dump-tokens` provenance: print analyzed repo HEAD when crawling a git repo (ties to e7).~~ duplicate 2026-12-18: TODO_LIST row "Scanned-tree provenance" (plan A16; GitHub #19).
~~29. Memory: streaming/release strategy for the type-data map during parse (137 GiB allocated total suggests churn worth one profile pass).~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~30. GC pause 245ms is fine, but 465 cycles in 2h54m hints at allocation pressure during search — one `GODEBUG=gctrace=1` run on a smaller corpus would localize it.~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~31. Repeat the run with `--search-workers` pinned (16 vs 32) once for the CPU-topology notes (the 2-L3-domain machine argues for measuring, not assuming).~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20); plan step A9.3 runs the 1, 2, 4 and 8 worker sweep.
~~32. Capture a `--plumbing` run on k8s for scripted downstream analysis (fast, no print stage).~~ adopted 2026-12-18: TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".
~~33. Sample the 363 non-actionable groups for false suppressions at k8s scale (pattern table has never seen a corpus this large).~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20); plan step A9.6 judges 20 non-actionable groups on this corpus.
~~34. Verify the `signature-fragment` / `trivial-fragment` shape labels didn't over-suppress legit k8s groups (`--show-suppressed` sample).~~ duplicate 2026-12-18: TODO_LIST row "Module type-load concurrency behind a flag" (plan A9, k8s scale script + worker sweep; GitHub #20); plan step A9.6 judges 20 suppressed groups on this corpus.
~~35. Add "analyzed-repo HEAD" to the text footer (one line: `[art-dupl v… @ kubernetes b63bb470]`) — provenance in every future report.~~ duplicate 2026-12-18: TODO_LIST row "Scanned-tree provenance" (plan A16; GitHub #19).

## g) QUESTIONS I CANNOT FIGURE OUT MYSELF

~~1. **Generated-marker contract**: should gogenfilter grow a kubernetes-generator category (deepcopy-gen/defaulter-gen/conversion-gen/swagger-doc — content heuristics beyond `Code generated`, since upstream files now ship marker-less), so unmarked generated code stops dominating clone rankings on k8s-like repos — or is unmarked generated code legitimate clone signal we deliberately keep? This decides items 9, 10, 27 and re-shapes every future k8s-scale ranking.~~ decided 2026-12-18: see (c) item 4 (gogenfilter v3.8.0 detects `deepcopy.go` and `_*_swagger_doc_generated.go` by shape, with `deepcopy` and `swagger-doc` as `--include-generated` categories (gogenfilter#104, plan A2)).
~~2. **Corpus status**: should kubernetes become a recurring art-dupl benchmark corpus (pinned worktree + committed baseline/timing docs, ~3h per run), and if yes at which threshold — or was this a one-off feasibility answer?~~ decided 2026-12-18: kubernetes is the scale corpus of plan A9 (a pinned shallow clone, the worker sweep on `b63bb470`, a committed benchmark doc; GitHub #20); the threshold is that plan's to record.
~~3. **Print-stage priority**: is 26% of wall on giant repos worth fixing next (parallel/lazy previews, `--no-preview`), or accepted cost now and revisit only after type-load parallelization (74% of wall)?~~ decided 2026-12-18: the type-load wall comes first (plan A8, A9, A28); preview work sits in TODO_LIST row "k8s corpus follow-ups from the 2026-12-16 run".

## Artifacts

- `~/.cache/art-dupl-k8s/run.log` — 258,538 bytes, full text report (664 groups)
- `~/.cache/art-dupl-k8s/run.err` — progress + combined-mode note + stage timing
- `~/.cache/art-dupl-k8s/art-dupl` — binary, v0.10.0-37-g996ea5d0 (built from `996ea5d0`)
- `~/.cache/art-dupl-k8s/kubernetes` — shallow clone, HEAD `b63bb470`

## Errata (2026-12-16, added after source verification while filing the issues)

1. **The print stage is not formatting cost.** "print 45m = 26%" and "text previews read file content" above are wrong. `executeAnalysis` returns right after spawning the search goroutine (`cmd/run_analysis.go:496-500`), `duplChan` is unbuffered (`:509`), and the print row spans the whole drain (`cmd/run_flags.go:218-232`): it is search wait plus formatting, in unknown proportion. Filed as art-dupl#17.
2. **Marker-less generated files: 67, not ~300.** The 300 figure matched `defaults.go`/`conversion.go`/`register.go` names that are hand-written in kubeadm. Census at `b63bb470`: `deepcopy.go` 6/6 marker-less, `*_swagger_doc_generated.go` 61/61 marker-less, `zz_generated*.go` 1,249/1,249 marked; `openapi.go` (6) is hand-written test support. k8s's `hack/boilerplate/boilerplate.generatego.txt` is license-only. Filed as gogenfilter#104.
3. **Modules: 41 `go.mod` roots** (37 under `staging/`), not "~30 staging modules". The loop that loads them is sequential (`syntax/golang/typeinfo.go:129-137`) — filed as art-dupl#16.
4. Dual output was already tracked as art-dupl#15 (`--json-out FILE`); the k8s data point went in as a comment, not a new issue.
5. Considered and NOT filed: "CLI filters 6 generated categories, the provider filters all". The CLI's `FilterGeneric` catch-all (`cmd/run_analysis.go:342`) catches every marked file, so the clone sets do not diverge.

Filed from this report: art-dupl#16, #17, #18 (session-start script), #19 (scanned-tree provenance), #20 (k8s scale corpus); gogenfilter#104. Drafts: `docs/drafts/2026-12-16_*.md`.
