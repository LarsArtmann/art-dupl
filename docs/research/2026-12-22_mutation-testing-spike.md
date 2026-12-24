# Mutation-Testing Spike (2026-12-22)

**Question.** Does mutation testing find real gaps in the test suite of art-dupl, and does it pay as a check that runs with every build?

**Verdict.** It finds real gaps: 27 mutants survived only because a test was missing, and eight cheap tests in `hash/` and `job/` now kill them; 107 more survive in the `syntax` packages for the same reason and are listed below. It does not pay as a per-check lane: the three small packages already catch every mutant that is not equivalent, the tool is not in nixpkgs, and it cannot skip accepted mutants. The decision is a monthly scan with `scripts/mutation-scan.sh`.

## 1. Setup

- Tool: gremlins v0.10.0, installed with `go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.0`. It reads the Go 1.27 export data of this repository.
- Tree: a detached worktree of `cd544756` (the HEAD of 2026-12-22, 07:00). gremlins writes mutants into the source files, and the auto-commit daemon would commit one, so the run never touched the checkout.
- Command: `GOEXPERIMENT=jsonv2 gremlins unleash --tags="" --workers 12 --test-cpu 2 --retry-timed-out --timeout-max 3m -o result.json ./suffixtree/... ./hash/... ./job/... ./syntax/...`.
- Wall time 24.5 minutes (07:15 to 07:40) for 712 mutants, at a one-minute load of 75 at the start and 72 at the end. The baseline test run passed (`baseline_verified` true); no mutant was not viable, errored or flaky.
- Evidence: `~/.cache/art-dupl-a29/mutation/` (`result.json`, `run.txt`, the single-mutant reruns under `recheck*/`, `rerun-*/`).

gremlins calls `test_efficacy` the ratio of killed to killed plus lived mutants; a mutant whose test run timed out and a mutant in a line no test reaches are left out of that ratio.

## 2. Results of the full run, and after the new tests

| Package         | Mutants | Killed | Lived | Hung | Not covered | Efficacy | Killed, not equivalent |
| --------------- | ------: | -----: | ----: | ---: | ----------: | -------: | ---------------------: |
| `suffixtree`    |      96 |     71 |     8 |   12 |           5 |    89.9% |                   100% |
| `hash`          |      11 |     11 |     0 |    0 |           0 |   100.0% |                   100% |
| `job`           |      70 |     55 |    13 |    0 |           2 |    80.9% |                   100% |
| `syntax`        |     216 |    142 |    59 |    3 |          12 |    70.6% |                  79.3% |
| `syntax/golang` |     261 |    194 |    55 |    3 |           9 |    77.9% |                  78.5% |
| `syntax/templ`  |      58 |     39 |    17 |    0 |           2 |    69.6% |                  69.6% |
| Total           |     712 |    512 |   152 |   18 |          30 |    77.1% |                  82.7% |

The full run alone read 485 killed, 162 lived, 18 hung and 47 not covered (efficacy 74.96%). The table shows the state after the tests of section 3: 27 mutants that lived or sat in unreached lines are killed, five that no test reached before are now reached and survive (section 5), and every verdict was confirmed by rerunning that mutant alone (`gremlins unleash --mutant <id>`).

- **Hung** means the test run with the mutant did not end within the limit. In `suffixtree` all twelve timed out in the full run at a load of 75; ten were rerun alone at a load of 21 and two at loads of 65 and 171, and every one timed out again after five minutes, where the unmutated suite takes 0.07 s. The test timeout of any CI run catches them without an assertion. The six in the `syntax` packages have only run under heavy load (50 to 130), where their unmutated tests are already slow; they are undetermined until a calm machine reruns them.
- **Not covered** means no test of the mutated package reaches the line. gremlins runs the tests of the mutated package only, so code that another package's tests exercise reads as not covered.
- **Killed, not equivalent** leaves the equivalent mutants of section 4 out of the ratio.

Time per mutant in the full run, at load 75: `hash` 29.0 s, `suffixtree` 9.5 s, `syntax/golang` 4.7 s, `syntax/templ` 3.6 s, `syntax` 3.3 s, `job` 2.4 s. Each mutant reruns the whole test suite of its package, so a package with slow tests costs that time per mutant.

## 3. Tests added, and the mutants each one kills

| Test                                                                                                                | Mutants killed                                     |
| ------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------- |
| `hash/filter_boundary_test.go`: `TestFilterDuplicateGroupsKeepsAGroupOfExactlyTheThresholdSize`                     | 1 (the inclusive size threshold)                   |
| `job/parse_stats_test.go`: `TestParseStatsSumTheLinesOfEveryFile` (four parse paths, two files of different length) | 7 (the line count of every parse path)             |
| `job/parse_stats_test.go`: `TestIncrementalParserPrunesTheCacheOnlyWithALimit`                                      | 1 (the eviction call)                              |
| `job/parse_stats_test.go`: `TestSetTypeAwareDataPicksTheCacheKeyTag`                                                | 1 (the cache key tag)                              |
| `job/parse_stats_test.go`: `TestProfileConvertsTheUnitsOfTheRuntime`                                                | 5 (the unit conversions of `Profile`)              |
| `job/parse_stats_test.go`: `TestBadNodeTypeIsOutsideTheNodeTypeRange`                                               | 1 (the sentinel's value)                           |
| `job/profiler_test.go`: `TestPrintProfileResultReportsTheRuntimeUnits`                                              | 10 (nine conversions, the average-pause guard)     |
| `job/timing_test.go`: `TestMarkTimeRecordsTheInstantOnTheContextTiming`                                             | 1 (the timing marker)                              |
| `suffixtree/threshold_boundary_test.go`: two tests                                                                  | 0 (kept: they pin the inclusive threshold)         |
| `job/parse_stats_test.go`: `TestNormalizeWorkerCountKeepsOneWorkerSequential`                                       | 0 (the survivor needs a one-CPU machine to differ) |

The two tests that kill nothing are kept for what they document, not counted above.

## 4. Triage, part 2: equivalent mutants (45)

A mutant is equivalent when no input can make it observable. Each row gives the invariant.

| Where                                                                                        | Count | Invariant                                                                                                                                                                                        |
| -------------------------------------------------------------------------------------------- | ----: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `suffixtree/dupl.go`, `findtran.go`, `suffixtree.go` (the eight survivors)                   |     8 | two performance switches, two keys that are never equal, a stack-buffer size, a capacity estimate, the sentinel's own leaf, a child context of exactly the threshold's length, an overflow guard |
| `job`: four channel buffer sizes                                                             |     4 | a capacity hint changes no output                                                                                                                                                                |
| `job`: six logging lines (a failed cache clear or write, the line after a prune)             |     6 | the log line is the only difference                                                                                                                                                              |
| `job`: `Prune(0)`, the one-worker guard, the `NumGC > 0` guard                               |     3 | a zero limit makes the prune a no-op; one CPU gives one worker either way; a collection has happened before the printer reads                                                                    |
| `syntax/syntax.go`: the count that `serial` returns                                          |     5 | the caller discards the return value                                                                                                                                                             |
| `syntax/dedup_member_sets.go`: the member order, the last two comparisons, the line lookup   |    13 | the member set is only compared for equality; ties there cannot occur                                                                                                                            |
| `syntax/hash_seq.go`: the capacity check; `node.go`: the guard around an empty children loop |     2 | the block does nothing without children                                                                                                                                                          |
| `syntax/syntax_match.go`: an index guard and the cycle count                                 |     2 | valid input never reaches the guard arm                                                                                                                                                          |
| `syntax/golang/normalizer.go`: the `_` name; `parse.go`: the panic recovery                  |     2 | the lowercase check excludes `_` already; a test cannot tell what a recovery logs                                                                                                                |

The count that `serial` returns is dead code: `SerializeWithMaxChildren` discards it. Removing the return value is a small cleanup.

## 5. Triage, part 1: real test gaps (107 lived, 30 not covered)

### Behavioral gaps: a test asserts something a user of the package sees (68)

| Package         | What no test checks                                                                                                                       | Mutants | The test that closes it                                                                                      |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ------: | ------------------------------------------------------------------------------------------------------------ |
| `syntax`        | the content of a serialization under a limit of 0, of N, and the off-by-one at N                                                          |       6 | assert the stream for a tree with more children than the limit (an idempotency check kills none of them)     |
| `syntax`        | fragments whose last node owns a different number of children are shortened (`units.go`, `syntax_match.go`)                               |       7 | a match whose second fragment ends in a composite the first does not                                         |
| `syntax`        | the richness order of member-set deduplication: token span first, byte extent second                                                      |       6 | two groups with the same members whose token spans differ but byte extents agree, and the reverse            |
| `syntax`        | a clone that spans exactly two files is dropped as a unit (`spansMultipleFiles`)                                                          |       3 | two units in two files                                                                                       |
| `syntax`        | `hashSeq` has no test at all, only benchmarks                                                                                             |       2 | the hash of a fixed sequence of four and more nodes                                                          |
| `syntax`        | `Node.Clone` gives the clone children of its own                                                                                          |       1 | mutate a child of the clone, read the original                                                               |
| `syntax`        | `buildMatch` ends a fragment after a composite's children                                                                                 |       2 | a fragment whose last node is a composite                                                                    |
| `syntax`        | a unit that starts where its covering unit starts is subsumed (`trimSubsumedIndexes`)                                                     |       3 | two units with the same start and different ends                                                             |
| `syntax`        | the pattern-cycle checks and their index arithmetic, the templ container arm, the end clamp                                               |       7 | a repeating statement pattern, a match that ends at the end of the sequence, an else container in a template |
| `syntax/golang` | a named result used in the body is canonicalized (`normalizer.go`)                                                                        |       2 | `func f() (err error) { return err }` compared with a second name                                            |
| `syntax/golang` | the alias flag after a transform (`type X = Y` against `type X Y`)                                                                        |       1 | read `IsAlias` on both declarations                                                                          |
| `syntax/golang` | the return arity of a function with results (`funcReturnArity`)                                                                           |       3 | one, two and no results                                                                                      |
| `syntax/golang` | a snippet whose first declaration is not a function (the mutant crashes)                                                                  |       1 | a script that starts with a `var`                                                                            |
| `syntax/golang` | structural mode on two node kinds (`transform.go`, identifier hashing switched off)                                                       |       2 | the same tree in semantic and structural mode                                                                |
| `syntax/golang` | a local named `a` or `z`, an uppercase name, a `:=` inside a type-switch case, a non-generic name in the generic index, standard packages |      11 | one fixture each (`isSnippetLocalName`, `declareType`, `indexFuncDecl`, `isStandardPackage`)                 |
| `syntax/templ`  | the transformer's own tests parse no children expression, script element, doctype, raw element or CSS parameter                           |       6 | one template per construct, compared at token level                                                          |
| `syntax/templ`  | the `else` branch of a component `if`, a `default:` case, the branches of a conditional attribute                                         |       5 | one template each (`transform_expressions.go`, `transform_node.go`)                                          |

### Defensive gaps: nil arguments, error returns and counters (39)

These change what the function does for an input that no production caller produces: a nil argument to a guard (`info == nil || fn == nil`), a failed lookup, a counter nobody asserts (`typecache.go` statistics). They are real gaps of a lower kind, and one table test with each argument nil closes most of them. They sit in `syntax/golang/typeinfo.go` (10), `typecache.go` (7), `generic_decl_index.go` (4), `typecache_keys.go` (4), `normalizer.go` (3), `interface_method.go` (3), `snippet.go` (1), `transform.go` (1), and the guards and boundaries of `syntax/templ` (6).

### Lines no test reaches (30)

| Package         | Where                                                                                        | Mutants |
| --------------- | -------------------------------------------------------------------------------------------- | ------: |
| `suffixtree`    | `STree.At`, the accessor with its bounds guard                                               |       5 |
| `job`           | the warning arm of `SetTypeAwareData`, the clear-error log of the parallel parser            |       2 |
| `syntax`        | `HashIdentifier` and `EncodeSemanticType` (`semantic.go`, exercised only by `syntax/golang`) |       7 |
| `syntax`        | tie branches of the member-set comparison (`dedup_member_sets.go`)                           |       5 |
| `syntax/golang` | `matchingBracket` error returns, a replace directive in the cache key, cache write errors    |       9 |
| `syntax/templ`  | a call-template arm and the Go code of a script element (`transform_components.go`)          |       2 |

## 6. Decision

**No per-check lane. A monthly scan with `scripts/mutation-scan.sh`.**

1. The three small packages (`suffixtree`, `hash`, `job`) catch every mutant that is not equivalent after the tests above. A lane would guard a state that is already clean.
2. gremlins is not in nixpkgs. A sandboxed check needs it packaged in `flake.nix` first.
3. gremlins has no list of accepted mutants. The 21 equivalent mutants of the three packages cap their efficacy below 100 percent for good (89.9, 100, 80.9), so a threshold is hand-tuned per package, and every new performance guard would lower the cap and turn the gate red.
4. A lane costs the whole test suite of a package once per mutant: 96 mutants for `suffixtree`, and about half a minute per mutant for `hash` under load. The five packages took 24.5 minutes under load; a calm run is faster but not small.

The scan costs the hot path nothing. `scripts/mutation-scan.sh` adds a detached worktree under `~/.cache/art-dupl/mutation/`, runs the tool there on HEAD, refuses a machine above a one-minute load of 28, restores and fails on a mutant left behind, and prints the table of section 2 with every mutant that was not killed. Its self-test is hermetic (a fixture repository and a fake tool) and runs as the flake check `mutation-scan`; four planted defects were each caught by the check meant for them. The cadence is recorded in `AGENTS.md` beside the self-scan.

**Reopen the lane when both hold:** gremlins accepts a committed list of mutants to skip, and the run of `suffixtree/` and `job/` fits under two minutes on a calm machine. Then package the tool in the flake and gate those two packages on the ratio with the accepted mutants removed.

## 7. Rerun

```bash
scripts/mutation-scan.sh                                    # the five packages, at HEAD
scripts/mutation-scan.sh --packages "./suffixtree/... ./hash/..."
scripts/mutation-scan.sh --self-test
```

To rerun one mutant of this report: `gremlins unleash --tags="" --silent --mutant <id> ./<package>/`, exit code 0 when the tests kill it, 13 when it lives, 14 when no test reaches it, 15 when the run times out.

## 8. What the tool got wrong, and what it taught

- A load of 75 produced 18 timeouts in one run; twelve are real hangs, six are undetermined. A mutation run belongs on a calm machine, which is why the script refuses one above 28.
- The ratio of the tool says nothing about equivalence. `suffixtree` reads 89.9 percent and is fully caught once the eight equivalent mutants are left out; `job` reads 56.9 percent in the full run and was 100 percent not-equivalent after fourteen tests lines were added.
- Coverage says nothing about assertions. `hashSeq` was covered by benchmarks and asserted by nobody; the limited serialization was covered twice by an idempotency check.
