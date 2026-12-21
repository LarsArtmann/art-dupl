# The auto-commit daemon's blind spot: summary + pointer

> **This is a summary, not a copy.** The canonical report lives upstream:
> [`LarsArtmann/projects-management-automation#362`](https://github.com/LarsArtmann/projects-management-automation/issues/362)
> (filed 2026-12-21). This page records what was measured on this repository,
> which options were weighed, and what this repository does meanwhile.
> Verdicts were written on 2026-12-21. The owner was not present; revisit them
> on the owner's word.

## What was observed

Branch `fork`, 2026-12-21 04:29 to 06:53, daemon `99d0f483dfb3`, settings
`/etc/projects-management-automation/service.yaml` (`commit_strategy:
on-change`, `debounce_duration: 60s`, `min_commit_interval: 120s`,
`require_clean_build` and `require_clean_vet: true`, no `group_window`).

24 daemon commits in 2 h 24 min, for about six logical changes. A change
that crosses top-level directories arrives as one commit per directory:

| Time     | Commits                                                         |
| -------- | --------------------------------------------------------------- |
| 05:00:54 | `4af76a40` (3 files in `cmd`), `2edb5e75` (2 files in `config`) |
| 05:07:18 | `b5dbce43` (4 files in `pkg`), `13ce221b` (3 files in `cmd`)    |
| 05:16:19 | `daad91c4` (`syntax`), `bcac5b4f` (`pkg`), `ddb93835` (`cmd`)   |
| 06:53:19 | `6be090cb` (4 documents), `f280283e` (`flake.nix`)              |

Each of the 24 commits was built on its own in a detached worktree
(`go build ./...`): 23 build, `4af76a40` does not. The command package there
reads `config.Config.TypeLoadWorkers`; the field is in the next commit.

## Root cause (read in the daemon's source)

- The build gate runs once per batch on the working tree
  (`pma-daemon/buildgate.go:405`), and a stamp before and after promises that
  the commit holds the tree the gate read (`:322`).
- That promise rests on "the committer stages everything"
  (`pma-daemon/batch.go:410`). With the default `group_window` of 90 s
  (`pma-daemon/config/config.go:165`) it does not: `planUnits`
  (`pma-daemon/committer/committer.go:403`) makes one unit per top-level
  directory (`pma-daemon/committer/group.go:144`) and one commit per unit
  (`committer.go:457`). No unit is built.
- Hooks never run on a daemon commit: `NoVerify: true`
  (`pma-daemon/committer/committer.go:123`, unconditional since 2026-10-19),
  by the 2026-08-19 incident ruling (upstream #341), and the service sets
  `core.hooksPath=/var/empty` as well.

## Options weighed

| Option                                                               | Gives                                               | Costs                                                        | Verdict (2026-12-21)                                                         |
| -------------------------------------------------------------------- | --------------------------------------------------- | ------------------------------------------------------------ | ---------------------------------------------------------------------------- |
| 1. One commit per verified tree when the build gate is on (upstream) | The gate keeps its promise                          | Gated repositories lose the per-directory split              | **Recommended**, filed as upstream #362                                      |
| 2. Build each unit before its commit (upstream)                      | The split stays                                     | One build per directory group per batch                      | Named in #362 as the alternative                                             |
| 3. `group_window: 0` on this host                                    | One commit per commit window, today, no code change | Root-owned file, fleet-wide; I found no per-repository layer | Owner decision                                                               |
| 4. Run the repository hook in daemon commits                         | The commit-time gate covers daemon commits          | Reverses the 2026-08-19 ruling and the service setting       | Not proposed; owner decision                                                 |
| 5. Guards in this repository (in place)                              | A bad state is caught before a push                 | None                                                         | In place: `scripts/session-start.sh`, the boundary gate, the push rule below |

On option 3: `Config.Merge` takes an override only when the value is above
zero (`pma-daemon/config/load.go:192`), and a search for a per-repository
configuration type in `pma-daemon/config` found none.

## What this repository does meanwhile

- `scripts/session-start.sh` runs the JSON gate first in every session: the
  commit-time hook covers hand commits only.
- A push is a commit verified as a whole tree in a clean worktree, pushed by
  its SHA. A daemon commit in the middle of a change is never a push
  candidate, because it may be a slice that does not build.
- `git bisect` on this branch can stop on a daemon commit between two
  directories of one change: build the neighbouring commits before
  believing the failure.

## Open for the owner

- Should this host set `group_window: 0`, or wait for upstream #362?
- Should a repository whose hook needs only Go be able to opt into hooks on
  daemon commits?
