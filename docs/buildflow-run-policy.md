# BuildFlow run policy: one pipeline at a time

Decided 2026-12-21 (plan A26b.6). The owner was not present; revisit on the
owner's word.

## Rule

One BuildFlow pipeline runs on this machine at a time. Before starting one,
check:

```bash
pgrep -af buildflow | grep -v -E 'pgrep|langserver'
```

Anything printed means a pipeline is running: wait for it. A run that belongs
to another session is not yours to stop.

## Why

The pipeline checkpoints into one SQLite state database,
`~/.local/state/buildflow/buildflow.db` (1.5 GB on 2026-12-21), which holds the
resume tables (`resume_runs`, `resume_steps`) beside the step timings and step
outputs. Its journal mode is WAL (read on 2026-12-21 with a read-only
connection). WAL lets readers and one writer proceed together, but a second
writer fails at once when no busy timeout is set.

The status report of 2026-11-15 (section f, item 24) recorded `SQLITE_BUSY` on
every checkpoint while two full runs overlapped. That observation is the basis
of this rule; it was not provoked again to write this page.

## What the rule covers

- Any pipeline run: plain `buildflow`, with or without `--build-mode`, with
  `-s <tool>` (a single-tool run repairs what it finds, so it writes too),
  with `--fix`.
- A manual commit while a pipeline runs: the repository's pre-commit hook runs
  `buildflow --build-mode pre-commit --staged-only`, which is a pipeline run.

Safe beside a running pipeline:

- Reading the state database with a read-only connection:
  `sqlite3.connect("file:<path>/buildflow.db?mode=ro", uri=True)`.

Not tested, so treat them as runs: `buildflow --dry-run` (it runs no step;
whether it records a run row was not checked), `buildflow format`,
`buildflow update`, `buildflow doctor`, `buildflow precommit install`, and
the `baseline` `add` and `remove` commands. Each of them was run only on an
idle machine.

## If a run is found

1. Wait for it to end; `pgrep` prints nothing when it has.
2. If a run has no visible progress for longer than its step timeout, it is
   stuck. Do not kill it on your own: the other session or the owner decides.

## Upstream option, not filed

A busy timeout or one serialized writer in BuildFlow would remove the failure
mode instead of routing around it. Filing that ask is the owner's call.
