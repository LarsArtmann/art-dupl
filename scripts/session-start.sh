#!/usr/bin/env bash
# Session-start health check for art-dupl. Run it in the first minute of a
# session, before the first edit.
#
# It answers six questions that each cost this repo days when they went
# unnoticed:
# 1. What is checked out: the HEAD sha and how many files are dirty?
# 2. Is the jsonv2 invariant intact? The auto-commit class behind 21
#    recurrences turns the tree red without a single failing build.
# 3. Is the coded-error invariant intact (ADR-0031)? Production code must not
#    create uncoded errors, and an error code must not carry two families.
# 4. Is a BuildFlow pipeline live? It rewrites Go files under the session.
# 5. Does .buildflow.yml still carry its two skip steps? Without them the next
#    pipeline re-poisons the tree.
# 6. Is the pre-commit gate wired? An unset core.hooksPath leaves the tracked
#    hook in the tree but not on the path.
#
# Usage: scripts/session-start.sh
# Exit codes: 0 = healthy (warnings allowed), 1 = a check failed.
# A live pipeline and an unwired hook are warnings, not failures: neither is
# a reason to stop, both are a reason to be careful.

set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

FAILED=0

head_sha="$(git rev-parse --short HEAD)"
dirty_count="$(git status --porcelain | wc -l | tr -d ' ')"
echo "HEAD ${head_sha}, ${dirty_count} dirty file(s)"

if go test -count=1 ./internal/jsonv2gate/ >/dev/null 2>&1; then
	echo "jsonv2gate: green (the v1-only JSON invariant holds)"
else
	echo "FAIL: the jsonv2gate is red. A production file imports encoding/json/v2, which breaks" >&2
	echo "      time.Duration config round-trips and deterministic output (ADR-0024)." >&2
	go test -count=1 ./internal/jsonv2gate/ 2>&1 | grep -E '^\s+[a-z].*\.go:[0-9]+:|--- FAIL' | head -n 10 >&2 || true
	echo "      This is the auto-commit recurrence class (#1-#21), not a bug to fix by migrating." >&2
	echo "      Restore ritual (AGENTS.md, JSON canonical marshaler, recurrence ledger):" >&2
	echo "        1. pgrep -af buildflow   a live pipeline re-poisons the tree; wait until it exited" >&2
	echo "        2. git log --oneline -5 -- internal/jsonutil config/config_migrate.go pkg/enum baseline/baseline.go config/enum_helpers.go pkg/artdupl/types.go" >&2
	echo "        3. Diff every poisoned file against the newest commit where it was known good" >&2
	echo "           and restore it from there, one source per file when a file carries newer work" >&2
	echo "        4. go test -count=1 ./internal/jsonv2gate/   must be green before anything else" >&2
	FAILED=1
fi

if go test -count=1 ./internal/errorgate/ >/dev/null 2>&1; then
	echo "errorgate: green (every production error carries a family and a code, ADR-0031)"
else
	echo "FAIL: the errorgate is red. A production file creates an uncoded error, or one code" >&2
	echo "      carries two families (ADR-0031). The gate's output names each file and line." >&2
	go test -count=1 ./internal/errorgate/ 2>&1 | grep -E '^\s+[a-z].*\.go:[0-9]+:|--- FAIL' | head -n 10 >&2 || true
	echo "      New error: errorfamily.New<Family>(\"prefix.name\", \"message\"). Context for a cause: errors.Annotatef." >&2
	FAILED=1
fi

pipeline_count=0
while IFS= read -r pipeline; do
	pipeline_count=$((pipeline_count + 1))
	echo "  live: ${pipeline}"
done < <(pgrep -af buildflow || true)

if [ "$pipeline_count" -gt 0 ]; then
	echo "WARN: ${pipeline_count} BuildFlow process(es) are live; they rewrite Go files under this session"
else
	echo "no BuildFlow pipeline is live"
fi

if [ ! -f .buildflow.yml ]; then
	echo "FAIL: .buildflow.yml is missing, so the next BuildFlow pipeline runs with no project override" >&2
	echo "      and its go-auto-upgrade step re-poisons the jsonv2 files (recurrences #17-#21)." >&2
	echo "      Restore it from the last commit that has it: git log --oneline -3 -- .buildflow.yml" >&2
	FAILED=1
else
	missing_steps=""
	for step in go-auto-upgrade golangci-lint-auto-configure; do
		if ! grep -q "$step" .buildflow.yml; then
			missing_steps="${missing_steps} ${step}"
		fi
	done

	if [ -n "$missing_steps" ]; then
		echo "FAIL: .buildflow.yml lost its skip step(s):${missing_steps}" >&2
		echo "      Without them the next pipeline re-poisons the tree or re-adds banned linters." >&2
		echo "      Restore them: git log --oneline -3 -- .buildflow.yml" >&2
		FAILED=1
	else
		echo ".buildflow.yml: present with both skip steps"
	fi
fi

hooks_path="$(git config --get core.hooksPath || true)"
if [ "$hooks_path" = ".githooks" ]; then
	echo "pre-commit gate: wired (core.hooksPath=.githooks)"
else
	echo "WARN: core.hooksPath is '${hooks_path:-unset}', so the tracked pre-commit gate does not run." >&2
	echo "      Wire it for this clone: git config core.hooksPath .githooks" >&2
fi

if [ "$FAILED" -ne 0 ]; then
	echo "Session check FAILED: fix the FAIL lines above before editing anything." >&2
	exit 1
fi
