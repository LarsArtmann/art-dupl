# Path-handling fleet audit (2026-12-21)

**Question.** Where does the owner's Go code take a filesystem path apart in a
way that breaks on Windows: by matching or splitting on `filepath.Separator`
(Windows paths may arrive with `/` from a user, a config file or a tool), or by
splitting on `:` (a Windows drive letter holds a colon)?

**Scope.** Every `.go` file under `~/projects` (first-party checkouts, the
nested copies they contain, and a few third-party trees: nixpkgs, forks).
Read-only; nothing outside this repository was changed.

**Status of the verdicts.** The separator batches were classified by two
delegated readers (Z.ai `glm-5.3-flash`, one batch of 50 hits each, 0 undecided
between them). Seven of their 19 defect lines, covering 6 of the 15 distinct
sites, were re-read firsthand before being recorded here; every one was
confirmed. The other 9 sites stand as reader verdicts. The colon batches were
read firsthand (the readers had reached their usage limit). The owner was not
present; every verdict is revisited on the owner's word.

## Method

- Separator class: `rg` for `string(filepath.Separator)` and
  `filepath.Separator` used as a match key or split argument, 100 hits, two
  batches.
- Colon class: `rg` for `strings.Split`, `SplitN`, `SplitAfter` and `Cut` with
  a `":"` separator, 59 hits after removing obvious non-path calls by hand,
  two batches.
- Each hit was read with its enclosing function and classified:
  `DEFECT` (the bug class), `CONVERTS` (a `filepath.Clean`, `Abs`, `Join`,
  `Rel`, `Dir` or walk output puts every operand in native form first),
  `NOT-A-PATH` (the value is a time, a URL, an identifier, a key-value line),
  `POSITION-REF` (a `file:line[:column]` reference), `HANDLED` (the split
  exists to convert a drive path), `WINDOWS-ONLY` (code that never runs on
  Windows), `UNSURE`.

## Counts

| Class          | Separator hits | Colon hits |
| -------------- | -------------- | ---------- |
| DEFECT         | 19             | 3          |
| CONVERTS       | 74             | n/a        |
| NOT-A-PATH     | 6              | 46         |
| POSITION-REF   | n/a            | 7          |
| HANDLED        | n/a            | 3          |
| WINDOWS-ONLY   | 1              | 0          |
| UNSURE         | 0              | 0          |
| Total          | 100            | 59         |

Four of the 19 separator defect lines are the same four sites in
`project-discovery-sdk-rel`, a release copy of `project-discovery-sdk`; the
distinct defect count is 15 separator sites and 3 colon sites.

## Defects (18 distinct sites, 11 repositories)

"Verified" marks the sites re-read firsthand. Paths are relative to
`~/projects`.

| # | Repository                 | Site                                                            | What breaks on Windows                                                                                   | Verified |
| - | -------------------------- | --------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------- |
| 1 | ai-task-prioritizer        | `pkg/core/graph/file_helper.go:19` (`IsPathSafe`)              | `../x.json` has no native-separator segment, so the traversal check passes and the write lands outside | yes      |
| 2 | ai-task-prioritizer        | `internal/services/standard_schema_reader.go:183`               | same class on a user-supplied issue-file path                                                           | reader   |
| 3 | BuildFlow                  | `modules/nix-checker/check_stale_pins.go:145`                   | `ToSlash` output is split on the native separator: the `archived` component is never found              | yes      |
| 4 | BuildFlow                  | `tools/providers/cmdrun_launcher.go:41`                         | `tools/gradlew` reads as a bare PATH name: the wrong fallback tier                                       | yes      |
| 5 | code-duplicate-analyzer    | `internal/discovery/filesystem_discoverer.go:169`               | prefix strip fails on `C:/x`, the depth count runs over the whole path                                   | reader   |
| 6 | DiscordSync                | `cmd/discordsync/storage_drift.go:51`                           | raw configured base path with a separator never matches the joined database paths                       | reader   |
| 7 | erraudit                   | `cmd/erraudit/cmd/pipeline/path.go:46` (`IsPackagePattern`)    | `pkg/errors` is read as a bare package name                                                              | yes      |
| 8 | go-taskqueue               | `internal/executor/worktree.go:194` (`worktreeRoot`)           | a `/`-style configured projects directory never matches the worktree prefix                              | yes      |
| 9 | go-taskqueue               | `internal/harvest/discovery.go:179`                             | `./tq.sock` is read as an HTTP address instead of a socket path                                         | reader   |
| 10 | project-dependency-graph   | `discovery/lightweight.go:49`                                   | root depth counted on a raw configured directory                                                        | reader   |
| 11 | project-dependency-graph   | `discovery/lightweight.go:79`                                   | the depth check built on that root depth                                                                 | reader   |
| 12 | project-discovery-sdk      | `domain/filter.go:91`                                           | a trailing `/` on an exclusion pattern is not trimmed                                                   | yes      |
| 13 | project-discovery-sdk      | `domain/filter.go:97`                                           | `pattern + separator` never matches a native path                                                        | yes      |
| 14 | project-discovery-sdk      | `domain/filter.go:108`                                          | same for the segment form of the pattern                                                                 | yes      |
| 15 | project-discovery-sdk      | `detection/unified.go:44`                                       | `TrimPrefix(dirPath, projectPath)` mixes a native walk path with a raw project path                    | reader   |
| 16 | Code-To-CV-Agent           | `internal/config/config.go:396` (`splitList`)                   | directory lists from the environment are split on `:`; a drive letter cuts the first entry            | yes      |
| 17 | file-and-image-renamer     | `pkg/config/config_env.go:73` (`parseWatchPaths`)              | a colon-separated list of watch directories                                                               | yes      |
| 18 | projects-management-automation | `pkg/domain/types/config/config_loader.go:207`           | `PROJECTS_CLI_SEARCH_PATHS`, a list of directories, is split on `:`                                       | yes      |

Sites 12 to 15 exist unchanged in `project-discovery-sdk-rel/domain/filter.go`
and `project-discovery-sdk-rel/detection/unified.go` (the reader diffed the
copies). Site 1 is the one with a security consequence: a path-safety check
that a forward-slash traversal bypasses.

## Position references that cut at the first field

A `file:line[:column]` reference whose file part is an absolute Windows path is
split at the drive letter when the code takes the FIRST fields as the file.
Display or parsing only, no file is opened at a wrong path, but the file name
is wrong.

| Repository             | Site                                                      | Breaks on a drive letter |
| ---------------------- | --------------------------------------------------------- | ------------------------ |
| ai-task-prioritizer    | `internal/apps/dedupe/main.go:525`                        | yes                      |
| auto-deduplicate       | `internal/services/incremental_validator.go:213`          | yes                      |
| Code-Quality-Agent     | `pkg/analyzer/artdupl/adapter.go:125` (`parseFileRange`)  | yes                      |
| go-finding             | `cmd/go-finding/internal/detectors/govet.go:86`           | yes                      |
| templates              | `reporter.go:152`                                         | yes                      |
| CV                     | `baseline.go:156` (`splitIdentity`)                       | no (takes the last fields) |

The go-finding site exists in the `crm-sandbox-t25/go-finding` checkout too.
The Code-Quality-Agent site parses this tool's own `path:start-end` output.

## Sites that handle the drive letter

`research/watchmode.go:69` and `templ/watchmode.go:69` (`normalizePath`) split
on the colon exactly to convert `C:/x` and are correct.

## Packageless files

A sweep of 75,890 `.go` files for a missing `package` clause (block comments
removed first) finds 36:

| Where                 | Count | Kind                                                                     |
| --------------------- | ----- | ------------------------------------------------------------------------ |
| SKILLS                | 29    | documentation snippets under `how-to-golang/references/`                 |
| integration-examples  | 2     | markdown text with a `.go` name                                          |
| go-appkit             | 1     | `scripts/_consumer-snippets/appshell.go`, a recipe file the Go tool ignores |
| nixpkgs               | 1     | third-party                                                              |

Nothing in first-party build code. The go-appkit file is the one that crashed
type-aware runs before the loader skip of 2026-12-15.

## What follows

The TODO_LIST rows of 2026-12-21 carry the sites above, one row per
repository. No site was changed and no issue was filed: each filing needs the
owner's word, since these are cross-repository changes.
