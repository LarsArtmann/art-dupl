#!/usr/bin/env bash
# check-boundary.sh: the task-boundary gate.
#
# WHY: the 2026-09-29 jsonutil incident. A foreign working-tree edit rode a
# docs sweep into a pushed commit and lived about 90 minutes because task
# boundaries ran scoped test runs, and stale `go test` caches masked the
# breakage for days before that. This script is the non-negotiable gate at
# every task boundary.
#
# Usage:
#   scripts/check-boundary.sh                # fast profile (every task boundary)
#   scripts/check-boundary.sh --full         # complete race suite (close-outs)
#   scripts/check-boundary.sh --self-test    # hermetic checks of this script
#   scripts/check-boundary.sh --help         # this header
#
# Fast profile: build + vet + race on the wire-sensitive packages (internal/
# (jsonutil, jsonv2gate) plus config and cmd, which carries the docs count
# gate) + BuildFlow-owned golangci-lint. Uses -count=1 so stale caches cannot
# mask a regression. Lint rides in the fast profile because session 2 of the
# generics-precision plan shipped 8 real findings through a green fast gate
# (2026-10-11): build+vet cannot see them and CI only catches them after push.
# The lint call delegates to BuildFlow (the covered project's lint owner); it
# is detect-only, never --fix, and passes --fail-on warning: BuildFlow exits 0
# on warning-severity findings by default, and a varnamelen finding passed this
# gate that way (2026-12-17).
# Cost: about 13s with a warm BuildFlow result cache, up to about 3min cold
# (the first run of the day).
# Full profile: the complete CGO-enabled race suite, also -count=1, plus lint.
#
# Load preflight: when the one-minute load average is more than twice the CPU
# count, a note says so before the first step. It changes no exit code. The
# race suite and the lint step run slower on such a machine and
# timing-sensitive tests can fail there: on 2026-12-21 the flake's race check
# failed once at a load of 108 and passed on the rebuild of the identical
# derivation two minutes later. CHECK_BOUNDARY_LOAD1 and CHECK_BOUNDARY_CPUS
# override the two values (for the self-test).
#
# Test timeout: both go test runs carry -timeout 15m (Go's silent default is
# 10 minutes per test binary), so a hung test ends with a goroutine dump that
# the failure note explains.
#
# Lint failures: the lint step keeps BuildFlow's output and prints its last 40
# lines on failure, because a transient failure (two BuildFlow runs colliding
# on their shared database) must not look like a lint finding.
#
# Error audit: both profiles run `erraudit lint ./... --max` (ADR-0031, coded
# errors on the go-error-family). It fails the gate on a bare error or an
# uncoded stdlib error constructor. It fails open when erraudit is not in
# PATH, with a note on stderr.
#
# Exit codes: 0 pass, 1 gate failed, 2 usage error.

set -euo pipefail
cd "$(dirname "$0")/.."

help_text() {
	sed -n '2,/^set -euo pipefail$/p' "$0" | sed -e '$d' -e 's/^# \{0,1\}//'
}

# load_note LOAD1 CPUS prints one note to stderr when the load is more than
# twice the CPU count.
load_note() {
	local load1="$1" cpus="$2"
	if ! awk -v load1="$load1" -v cpus="$cpus" 'BEGIN { exit !(load1 > 2 * cpus) }'; then
		return 0
	fi

	echo "note: this machine is busy (1-min load $load1 on $cpus CPUs); the race suite and the lint step run slower and timing-sensitive tests can fail here; a failure that appears only under load is worth a second run once the load is below $cpus" >&2
}

# preflight measures the one-minute load average and the CPU count, lets the
# two CHECK_BOUNDARY_* variables override them, and records both for the
# summary line.
load_summary="load not measured"

preflight() {
	local load1="" cpus

	cpus="$(nproc 2>/dev/null || echo 1)"
	if [ -n "${CHECK_BOUNDARY_LOAD1:-}" ]; then
		load1="$CHECK_BOUNDARY_LOAD1"
	elif [ -r /proc/loadavg ]; then
		load1="$(awk '{ print $1 }' /proc/loadavg)"
	else
		load1="$(sysctl -n vm.loadavg 2>/dev/null | awk '{ print $2 }')"
	fi

	[ -n "$load1" ] || return 0
	cpus="${CHECK_BOUNDARY_CPUS:-$cpus}"
	load_summary="1-min load $load1 on $cpus CPUs at start"
	load_note "$load1" "$cpus"
}

self_test() {
	local checks=0 failures=0 good out rc

	note_result() {
		checks=$((checks + 1))
		if (("$2")); then
			echo "ok: $1"
		else
			echo "FAILED: $1"
			failures=$((failures + 1))
		fi
	}

	out="$(load_note 99 4 2>&1)"
	if [[ $out == *busy* && $out == *"on 4 CPUs"* ]]; then good=1; else good=0; fi
	note_result "a load of 99 on 4 CPUs prints the busy note" "$good"

	out="$(load_note 3 4 2>&1)"
	if [ -z "$out" ]; then good=1; else good=0; fi
	note_result "a load of 3 on 4 CPUs prints nothing" "$good"

	out="$(load_note 8 4 2>&1)"
	if [ -z "$out" ]; then good=1; else good=0; fi
	note_result "a load of exactly twice the CPU count prints nothing" "$good"

	out="$( (CHECK_BOUNDARY_LOAD1=99 CHECK_BOUNDARY_CPUS=4 preflight) 2>&1)"
	if [[ $out == *busy* ]]; then good=1; else good=0; fi
	note_result "preflight honors the two override variables" "$good"

	out="$( (CHECK_BOUNDARY_LOAD1=1 CHECK_BOUNDARY_CPUS=4 preflight) 2>&1)"
	if [ -z "$out" ]; then good=1; else good=0; fi
	note_result "preflight prints nothing on a quiet machine" "$good"

	rc=0
	bash "$0" --no-such-mode >/dev/null 2>&1 || rc=$?
	note_result "an unknown argument is a usage error" "$((rc == 2))"

	rc=0
	out="$(bash "$0" --help 2>&1)" || rc=$?
	if ((rc == 0)) && [[ $out == check-boundary.sh* ]]; then good=1; else good=0; fi
	note_result "--help exits 0 and prints this header" "$good"

	out="$(grep -c -E 'go test -count=1 -race -timeout 15m \./' "$0")"
	note_result "both go test runs carry the explicit timeout" "$((out == 2))"

	if ((failures > 0)); then
		echo "check-boundary self-test FAILED ($failures of $checks checks)" >&2
		exit 1
	fi

	echo "check-boundary self-test passed ($checks checks)"
}

mode="fast"
case "${1:-}" in
"") ;;
--full) mode="full" ;;
--self-test)
	self_test
	exit $?
	;;
-h | --help)
	help_text
	exit 0
	;;
*)
	echo "unknown argument: $1 (supported: --full, --self-test, --help)" >&2
	exit 2
	;;
esac

start=$SECONDS
preflight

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
	echo "== boundary gate (full): build + vet + tidy + lint + erraudit + race ./... =="
	go build ./...
	go vet ./...
	if ! CGO_ENABLED=1 go test -count=1 -race -timeout 15m ./...; then
		echo "BOUNDARY GATE FAILED (full race suite)" >&2
		echo "note: a \"test timed out\" panic means a test hung or the machine was too slow; see the load note above" >&2
		exit 1
	fi
else
	echo "== boundary gate (fast): build + vet + tidy + race on internal/config/cmd + lint + erraudit =="
	go build ./...
	go vet ./...
	if ! CGO_ENABLED=1 go test -count=1 -race -timeout 15m ./internal/... ./config/... ./cmd/...; then
		echo "BOUNDARY GATE FAILED (fast profile)" >&2
		echo "note: this profile covers internal/, config/, cmd/; for close-outs run scripts/check-boundary.sh --full" >&2
		echo "note: a \"test timed out\" panic means a test hung or the machine was too slow; see the load note above" >&2
		exit 1
	fi
fi

lint_log=$(mktemp)
lint_cleanup() {
	rm -f "$lint_log"
}
trap lint_cleanup EXIT
if ! buildflow -s golangci-lint --fail-on warning >"$lint_log" 2>&1; then
	echo "BOUNDARY GATE FAILED (golangci-lint via buildflow)" >&2
	echo "note: re-run with: buildflow -s golangci-lint --fail-on warning --format finding" >&2
	echo "note: the last 40 lines of buildflow's output follow" >&2
	tail -n 40 "$lint_log" >&2
	exit 1
fi

erraudit_log=$(mktemp)
erraudit_cleanup() {
	rm -f "$erraudit_log"
}
trap erraudit_cleanup EXIT
if command -v erraudit >/dev/null 2>&1; then
	if ! erraudit lint ./... --max >"$erraudit_log" 2>&1; then
		echo "BOUNDARY GATE FAILED (erraudit: an error path without a coded error)" >&2
		echo "note: every error is a coded error of go-error-family (ADR-0031): a new error is" >&2
		echo "      errorfamily.New<Family>(\"prefix.name\", \"message\"), context for a cause is errors.Annotatef;" >&2
		echo "      the findings follow" >&2
		tail -n 40 "$erraudit_log" >&2
		exit 1
	fi
else
	echo "note: erraudit not in PATH, the error audit was skipped" >&2
fi
rm -f "$erraudit_log"
trap - EXIT

echo "boundary gate OK ($((SECONDS - start))s, $mode profile, $load_summary)"
