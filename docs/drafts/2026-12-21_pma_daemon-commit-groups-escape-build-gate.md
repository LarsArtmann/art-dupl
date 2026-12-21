Title: daemon: per-directory commit groups escape the build gate (art-dupl 4af76a40 does not build with require_clean_build on)

--- body ---

## Symptom

`require_clean_build: true` and `require_clean_vet: true` are set on evo-x2
(`/etc/projects-management-automation/service.yaml`, daemon `99d0f483dfb3`),
and the daemon still produced a commit that does not build. art-dupl, branch
`fork`, 2026-12-21, two commits in the same second:

```console
$ git log --reverse --format='%h %ad %s' --date=format:'%H:%M:%S' 894ba672..f280283e | sed -n '4,5p'
4af76a40 05:00:54 chore: auto-commit 3 changed file(s) (heuristic) on fork
2edb5e75 05:00:54 chore: auto-commit 2 changed file(s) (heuristic) on fork
```

| Commit     | Files                                                        |
| ---------- | ------------------------------------------------------------ |
| `4af76a40` | `cmd/config_builder.go`, `cmd/flags.go`, `cmd/type_aware.go` |
| `2edb5e75` | `config/config.go`, `config/config_validate.go`              |

The command package in `4af76a40` reads `config.Config.TypeLoadWorkers`; the
field arrives with `2edb5e75`:

```console
$ git worktree add --detach /home/lars/.cache/art-dupl-a26c/wt-build 4af76a40
$ cd /home/lars/.cache/art-dupl-a26c/wt-build && go build ./...
cmd/config_builder.go:177:7: cfg.TypeLoadWorkers undefined (type *config.Config has no field or method TypeLoadWorkers)
```

All 24 daemon commits of that session, built one by one in a detached
worktree: 23 build, this one does not. `git bisect` stops on it, and the
change cannot be reverted in one step.

## Source-level cause

The gate runs once per batch, on the working tree, and the stable-tree stamp
promises that the commit holds the tree the gate read
(`pma-daemon/buildgate.go:405` `gateBlocksCommitOnStableTree`, stamp at
`:322`). The comment at `pma-daemon/batch.go:410` names what that promise
rests on: "the committer stages everything (AutoStage), so a file saved
mid-gate would land unbuilt".

With the default `group_window` (90 s, `pma-daemon/config/config.go:165`) the
committer does not stage everything. `planUnits`
(`pma-daemon/committer/committer.go:403`) turns the batch into one unit per
top-level directory (`pma-daemon/committer/group.go:144` `groupChanges`), and
each unit becomes its own commit (`committer.go:457`, `handler.Execute`).
Every commit is a slice of the verified tree, and no slice is built. The
tree that passed the gate, command package and field together, never becomes
a commit.

The two settings do not know about each other: the gate is correct only
while one commit holds the whole tree, and grouping is on by default
whenever `auto_stage` is on (`committer.go:404`).

## Design

- [ ] With `require_clean_build` on, commit the verified tree as one unit:
      `planUnits` returns a single unit, the group labels ride its trailer.
      The stamp is true again; gated repos give up the per-directory split.
- [ ] Or keep the groups and build each unit before its commit, from the
      staged index in a throwaway directory (`git write-tree` after staging
      the unit, `git archive`, `go build ./...`), holding the batch like a
      red tree.
- [ ] Say at `batch.go:410` which commit shapes the stamp covers.
- [ ] A test: two directories change in one batch, the second defines what
      the first uses; with the gate on, every commit of the batch builds.

Out of scope: hooks. Daemon commits skip them by the 2026-08-19 ruling
(#341) and by `core.hooksPath=/var/empty` in the service environment.

## To verify

On art-dupl, make an edit that spans `cmd/` and `config/` and let the daemon
commit: one commit, and `go build ./...` passes at it.

💘 Generated with Crush
