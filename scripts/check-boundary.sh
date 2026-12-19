#!/usr/bin/env bash
# check-boundary.sh — the task-boundary gate.
#
# WHY: the 2026-09-29 jsonutil incident — a foreign working-tree edit rode a
# docs sweep into a pushed commit and lived ~90 minutes because task boundaries
# ran scoped test runs, and stale `go test` caches masked the breakage for days
# before that. This script is the non-negotiable gate at every task boundary.
#
# Usage:
#   scripts/check-boundary.sh          # fast profile (every task boundary)
#   scripts/check-boundary.sh --full   # complete race suite (close-outs)
#
# Fast profile: build + vet + race on the wire-sensitive packages
# (internal/ — jsonutil, jsonv2gate — plus config and cmd, which carries the
# docs count gate) + BuildFlow-owned golangci-lint. Uses -count=1 so stale
# caches cannot mask a regression. Lint rides in the fast profile because
# session 2 of the generics-precision plan shipped 8 real findings through
# a green fast gate (2026-10-11) — build+vet cannot see them and CI only
# catches them after push. The lint call delegates to BuildFlow (the covered
# project's lint owner); it is detect-only, never --fix, and passes
# --fail-on warning: BuildFlow exits 0 on warning-severity findings by
# default, and a varnamelen finding passed this gate that way (2026-12-17).
# Cost: ~13s warm BuildFlow result cache, up to ~3min cold (first run of the
# day).
# Full profile: the complete CGO-enabled race suite, also -count=1, plus lint.

set -euo pipefail
cd "$(dirname "$0")/.."

mode="fast"
if [ "${1:-}" = "--full" ]; then
	mode="full"
elif [ -n "${1:-}" ]; then
	echo "unknown argument: $1 (supported: --full)" >&2
	exit 2
fi

start=$SECONDS

# Tidy gate: CI's Lint job has a "Check dependencies" step that rejects an
# untidy go.mod/go.sum, and `go get` leaves stale go.sum lines behind
# (2026-12-18), so run the same check locally without depending on git state.
tidy_mod_copy=$(mktemp)
tidy_sum_copy=$(mktemp)
tidy_cleanup() {
	rm -f "$tidy_mod_copy" "$tidy_sum_copy"
}
trap tidy_cleanup EXIT
cp go.mod "$tidy_mod_copy"
cp go.sum "$tidy_sum_copy"
go mod tidy
if ! cmp -s go.mod "$tidy_mod_copy" || ! cmp -s go.sum "$tidy_sum_copy"; then
	echo "BOUNDARY GATE FAILED (go.mod/go.sum not tidy)" >&2
	echo "note: go mod tidy changed go.mod or go.sum; the tidied files are left in the working tree" >&2
	echo "note: commit them, CI's \"Check dependencies\" step rejects an untidy tree" >&2
	exit 1
fi
rm -f "$tidy_mod_copy" "$tidy_sum_copy"
trap - EXIT

if [ "$mode" = "full" ]; then
	echo "== boundary gate (full): build + vet + tidy + lint + race ./... =="
	go build ./...
	go vet ./...
	if ! CGO_ENABLED=1 go test -count=1 -race ./...; then
		echo "BOUNDARY GATE FAILED (full race suite)" >&2
		exit 1
	fi
else
	echo "== boundary gate (fast): build + vet + tidy + race on internal/config/cmd + lint =="
	go build ./...
	go vet ./...
	if ! CGO_ENABLED=1 go test -count=1 -race ./internal/... ./config/... ./cmd/...; then
		echo "BOUNDARY GATE FAILED (fast profile)" >&2
		echo "note: this profile covers internal/, config/, cmd/ — for close-outs run scripts/check-boundary.sh --full" >&2
		exit 1
	fi
fi

if ! buildflow -s golangci-lint --fail-on warning >/dev/null 2>&1; then
	echo "BOUNDARY GATE FAILED (golangci-lint via buildflow)" >&2
	echo "note: re-run with: buildflow -s golangci-lint --fail-on warning --format finding" >&2
	exit 1
fi

echo "boundary gate OK ($((SECONDS - start))s, $mode profile)"
