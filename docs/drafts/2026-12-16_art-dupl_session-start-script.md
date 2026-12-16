## Symptom

The rules exist and sit in the recurrence ledger of `AGENTS.md`: run a fresh `-count=1` jsonv2gate at session start (recurrence #13), and `pgrep -af buildflow` before any build or forensic work (recurrences #16/#17 — a live pipeline rewrites Go files under you). Nothing runs them for you.

2026-12-15/16 session: I built the binary and started a 2h54m k8s analysis without either check. Caught up at report time: gate green, and four BuildFlow pipelines had been live for the whole run (`buildflow --build-mode full` plus three `--fix --build-mode=full`). No damage — the tree was healthy — but that was luck.

## Root cause (source)

- `scripts/check-boundary.sh` is the task-boundary gate (build + vet + `-count=1 -race` + lint). Its only `buildflow` line is the lint call (`scripts/check-boundary.sh:56`); it has no session-start role.
- `scripts/daemon-gate/main.go` guards the daemon's commits (build + jsonv2gate), not sessions.
- No file under `scripts/` contains `pgrep`.

## Design

`scripts/session-start.sh`:

- [ ] `git rev-parse --short HEAD` plus dirty count — the sha every status report has to pin.
- [ ] `go test -count=1 ./internal/jsonv2gate/`; on red, print the restore ritual from `AGENTS.md` and exit non-zero.
- [ ] `pgrep -af buildflow`: print what is running, one warning line when pipelines are live.
- [ ] `.buildflow.yml` present with both `skip_steps` — the `internal/pipelineconfig` gate asserts this in the suite; surface it here too.

## To verify

- [ ] Healthy tree: three lines, exit 0.
- [ ] A planted `encoding/json/v2` import in `internal/jsonutil/jsonutil.go`: exit non-zero naming the file.

Out of scope: calling it from the crush `session-reminders` hook (crush-config repo).

💘 Generated with Crush
