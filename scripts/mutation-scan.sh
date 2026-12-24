#!/usr/bin/env bash
# mutation-scan.sh: the mutation scan of the test suite (monthly; the decision
# of 2026-12-22, plan A31, recorded in
# docs/research/2026-12-22_mutation-testing-spike.md).
#
# gremlins writes mutants INTO the source files of the module under test, and
# the auto-commit daemon would commit a mutated file. The scan therefore never
# runs on the checkout: it adds a detached worktree under the cache directory,
# runs gremlins there on HEAD, and writes the report beside it.
#
# usage: scripts/mutation-scan.sh [--force] [--packages "PATTERNS"] [--out DIR]
#        scripts/mutation-scan.sh --self-test
#
#   --force     run although the one-minute load is above the calm limit (a
#               loaded machine turns slow test runs into false timeouts)
#   --packages  package patterns (default: the five packages of the spike)
#   --out       report directory (default: <cache>/<date-time>)
#
# Exit codes: 0 the scan ran and the worktree is clean; 1 the tool failed or
# left a mutated file behind; 2 usage, load, or a call from the wrong place.
# A lived mutant is a verdict for the session to triage, never a failure.
#
# Overrides: MUTATION_SCAN_GREMLINS (the tool command), MUTATION_SCAN_CACHE,
# MUTATION_SCAN_REPO, MUTATION_SCAN_LOAD1, MUTATION_SCAN_WORKERS.
set -uo pipefail

calm_limit=28
default_packages="./suffixtree/... ./hash/... ./job/... ./syntax/..."
gremlins=${MUTATION_SCAN_GREMLINS:-go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.0}
cache=${MUTATION_SCAN_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/art-dupl/mutation}
repo=${MUTATION_SCAN_REPO:-$(cd "$(dirname "$0")/.." && pwd)}

usage() {
	sed -n '2,24p' "$0" | sed -e 's/^# \{0,1\}//' >&2
}

load1() {
	echo "${MUTATION_SCAN_LOAD1:-$(cut -d' ' -f1 /proc/loadavg)}"
}

realpath() {
	(cd "$1" && pwd)
}

# summarize prints one row per package and every mutant that was not killed.
summarize() {
	python3 - "$1" <<'PY'
import json, sys, collections

data = json.load(open(sys.argv[1]))
rows = collections.defaultdict(collections.Counter)
left = []
for entry in data["files"]:
    for mutant in entry["mutations"]:
        # The id names the file from the repository root; the tool's file_name
        # is relative to the package pattern the scan was given.
        package, _, name = mutant["id"].split(":", 1)[0].rpartition("/")
        package = package or "."
        rows[package][mutant["status"]] += 1
        if mutant["status"] != "KILLED":
            left.append((package, name, mutant["line"], mutant["status"], mutant["id"]))

print(f"{'package':16s} {'mutants':>7s} {'killed':>6s} {'lived':>5s} {'hung':>4s} {'not covered':>11s} {'efficacy':>8s}")
for package in sorted(rows):
    counts = rows[package]
    total = sum(counts.values())
    judged = counts["KILLED"] + counts["LIVED"]
    efficacy = f"{100 * counts['KILLED'] / judged:.1f}%" if judged else "n/a"
    print(f"{package:16s} {total:7d} {counts['KILLED']:6d} {counts['LIVED']:5d} {counts['RUN TIMED OUT']:4d} {counts['NOT COVERED']:11d} {efficacy:>8s}")
print()
print("mutants not killed (lived: triage; hung: the tests did not finish; not covered: no test reaches the line):")
for package, name, line, status, ident in sorted(left):
    print(f"  {status:13s} {package}/{name}:{line}  {ident}")
PY
}

scan() {
	local force=0 packages=$default_packages out=""
	while [ $# -gt 0 ]; do
		case "$1" in
		--force) force=1 ;;
		--packages)
			[ $# -ge 2 ] || {
				usage
				exit 2
			}
			packages=$2
			shift
			;;
		--out)
			[ $# -ge 2 ] || {
				usage
				exit 2
			}
			out=$2
			shift
			;;
		*)
			usage
			exit 2
			;;
		esac
		shift
	done

	if ! git -C "$repo" rev-parse --show-toplevel >/dev/null 2>&1; then
		echo "mutation-scan: $repo is not a git checkout" >&2
		exit 2
	fi

	load=$(load1)
	if awk -v current="$load" -v limit="$calm_limit" 'BEGIN { exit !(current > limit) }' && [ "$force" != 1 ]; then
		echo "mutation-scan: the one-minute load is $load, above the calm limit of $calm_limit;" >&2
		echo "a loaded machine turns slow test runs into false timeouts. Wait, or pass --force." >&2
		exit 2
	fi

	head=$(git -C "$repo" rev-parse HEAD)
	worktree="$cache/wt"
	if [ -d "$worktree" ] && [ "$(realpath "$PWD")" = "$(realpath "$worktree")" ]; then
		echo "mutation-scan: called from inside the scan's own worktree $worktree" >&2
		exit 2
	fi

	if [ -d "$worktree/.git" ] || [ -f "$worktree/.git" ]; then
		git -C "$worktree" restore . >/dev/null 2>&1
		git -C "$worktree" switch --detach "$head" >/dev/null 2>&1
	else
		mkdir -p "$cache"
		git -C "$repo" worktree add --detach "$worktree" "$head" >/dev/null 2>&1
	fi
	if [ "$(git -C "$worktree" rev-parse HEAD)" != "$head" ]; then
		echo "mutation-scan: could not move the worktree $worktree to $head" >&2
		exit 1
	fi

	pending=$(git -C "$repo" status --short | grep -c -E '\.go$')
	if [ -z "$out" ]; then
		out="$cache/$(date +%Y-%m-%d_%H-%M)"
	fi
	mkdir -p "$out"

	workers=${MUTATION_SCAN_WORKERS:-$(($(nproc) / 2))}
	[ "$workers" -ge 1 ] || workers=1

	echo "== mutation scan of $head on: $packages ==" >&2
	echo "worktree $worktree, report $out, load $load, $workers workers" >&2
	if [ "$pending" -gt 0 ]; then
		echo "note: the scan reads HEAD; $pending Go files with uncommitted changes are not scanned" >&2
	fi

	# shellcheck disable=SC2086  # the tool command carries arguments
	(cd "$worktree" && GOEXPERIMENT=jsonv2 $gremlins unleash --tags="" --workers "$workers" --test-cpu 2 \
		--retry-timed-out --timeout-max 3m -o "$out/result.json" $packages) >"$out/run.txt" 2>&1
	tool_rc=$?

	left=$(git -C "$worktree" status --short | wc -l)
	if [ "$left" -gt 0 ]; then
		echo "mutation-scan: $left files were left changed in the worktree; restoring them" >&2
		git -C "$worktree" status --short >&2
		git -C "$worktree" restore .
	fi

	if [ "$tool_rc" -ne 0 ] || [ ! -s "$out/result.json" ]; then
		echo "mutation-scan: gremlins ended with $tool_rc; the last lines of $out/run.txt:" >&2
		tail -n 20 "$out/run.txt" >&2
		exit 1
	fi
	if [ "$left" -gt 0 ]; then
		exit 1
	fi

	summarize "$out/result.json" | tee "$out/summary.txt"
	echo
	echo "== Next steps ==" >&2
	echo "1. Triage every mutant above that is not killed: a real test gap gets a test," >&2
	echo "   an equivalent mutant gets its reason in docs/research/ (see the 2026-12-22 report)." >&2
	echo "2. Record the date and the verdicts next to the self-scan cadence in AGENTS.md." >&2
	exit 0
}

self_test() {
	base=$(mktemp -d)
	trap 'rm -rf -- "$base"' EXIT
	export HOME="$base/home"
	# Signing is off: the fixture commits in a temporary home, where no key is.
	git() { command git -c user.name=self-test -c user.email=self-test@localhost -c init.defaultBranch=main -c commit.gpgsign=false "$@"; }
	git init -q "$base/repo"
	echo 'package repo' >"$base/repo/a.go"
	git -C "$base/repo" add a.go
	git -C "$base/repo" commit -q -m first
	head=$(git -C "$base/repo" rev-parse HEAD)

	# The fake tool stands in for gremlins: it records its arguments, writes a
	# small report to the -o path, and leaves a mutant behind when asked. Its
	# interpreter line names the bash that runs this self-test, because the nix
	# sandbox has no /usr/bin/env.
	printf '#!%s\n' "$(command -v bash)" >"$base/fake-gremlins"
	cat >>"$base/fake-gremlins" <<'FAKE'
set -u
printf '%s\n' "$@" >"$FAKE_ARGS"
pwd >"$FAKE_CWD"
while [ $# -gt 0 ]; do
	[ "$1" = -o ] && out=$2
	shift
done
cat >"$out" <<'JSON'
{"files": [
  {"file_name": "suffixtree/a.go", "mutations": [
    {"id": "suffixtree/a.go:A:ARITHMETIC_BASE#1", "line": 3, "status": "KILLED"},
    {"id": "suffixtree/a.go:A:CONDITIONALS_NEGATION#1", "line": 4, "status": "LIVED"},
    {"id": "suffixtree/a.go:A:INVERT_LOGICAL#1", "line": 5, "status": "RUN TIMED OUT"}]},
  {"file_name": "b.go", "mutations": [
    {"id": "hash/b.go:B:REMOVE_SELF_ASSIGNMENTS#1", "line": 7, "status": "NOT COVERED"},
    {"id": "hash/b.go:B:CONDITIONALS_BOUNDARY#1", "line": 8, "status": "KILLED"}]},
  {"file_name": "c.go", "mutations": [
    {"id": "c.go:C:INVERT_NEGATIVES#1", "line": 9, "status": "KILLED"}]}
]}
JSON
[ "${FAKE_LEAVE_MUTANT:-0}" = 1 ] && echo '// mutated' >>a.go
exit 0
FAKE
	chmod +x "$base/fake-gremlins"

	export MUTATION_SCAN_REPO="$base/repo" MUTATION_SCAN_CACHE="$base/cache"
	export MUTATION_SCAN_GREMLINS="$base/fake-gremlins" FAKE_ARGS="$base/args.txt" FAKE_CWD="$base/cwd.txt"
	export MUTATION_SCAN_LOAD1=4 MUTATION_SCAN_WORKERS=2
	script=$(realpath "$(dirname "$0")")/$(basename "$0")
	passed=0
	check() {
		passed=$((passed + 1))
		echo "ok $passed - $1"
	}
	fails() {
		echo "not ok - $1"
		exit 1
	}

	# 1: a loaded machine is refused, and the message names the load.
	out=$(MUTATION_SCAN_LOAD1=140.5 bash "$script" 2>&1)
	status=$?
	if [ "$status" -eq 2 ] && grep -q 'load is 140.5' <<<"$out" && grep -q -- '--force' <<<"$out"; then
		check "a load above the calm limit is refused with exit 2"
	else
		fails "exit $status for a loaded machine: $out"
	fi

	# 2: --force runs anyway.
	out=$(MUTATION_SCAN_LOAD1=140.5 bash "$script" --force --out "$base/report-1" 2>&1)
	status=$?
	if [ "$status" -eq 0 ] && grep -q 'load 140.5' <<<"$out"; then
		check "--force runs on a loaded machine"
	else
		fails "exit $status with --force: $out"
	fi

	# 3: the worktree is detached, outside the checkout, at HEAD.
	if [ "$(git -C "$base/cache/wt" rev-parse HEAD)" = "$head" ] &&
		! git -C "$base/cache/wt" symbolic-ref -q HEAD >/dev/null 2>&1 &&
		[ "$(git -C "$base/cache/wt" rev-parse --show-toplevel)" != "$(realpath "$base/repo")" ]; then
		check "the scan runs on a detached worktree at HEAD, outside the checkout"
	else
		fails "the worktree is not a detached checkout of $head outside the repository"
	fi

	# 4: the tool gets the default packages and its timeout limit.
	last=$(tail -n 4 "$base/args.txt" | tr '\n' ' ')
	if grep -q -x -- '--timeout-max' "$base/args.txt" && grep -q -x -- '3m' "$base/args.txt" &&
		[[ "$last" == *"./suffixtree/... ./hash/... ./job/... ./syntax/..."* ]]; then
		check "the tool receives the five packages and the timeout limit"
	else
		fails "the tool received: $(tr '\n' ' ' <"$base/args.txt")"
	fi

	# 5: the tool runs in the worktree; the checkout stays as it was.
	if [ "$(cat "$base/cwd.txt")" = "$(realpath "$base/cache/wt")" ] && [ -z "$(git -C "$base/repo" status --short)" ]; then
		check "the tool runs in the worktree and the checkout stays clean"
	else
		fails "the tool ran in $(cat "$base/cwd.txt")"
	fi

	# 6: the summary counts each status and lists what was not killed. The
	# second file is named as the tool names it for one package pattern.
	summary="$base/report-1/summary.txt"
	lived_line=$(printf '  %-13s %s  %s' LIVED suffixtree/a.go:4 suffixtree/a.go:A:CONDITIONALS_NEGATION#1)
	if grep -q -E '^suffixtree +3 +1 +1 +1 +0 +50\.0%$' "$summary" &&
		grep -q -E '^hash +2 +1 +0 +0 +1 +100\.0%$' "$summary" &&
		grep -q -E '^\. +1 +1 +0 +0 +0 +100\.0%$' "$summary" &&
		grep -q -E '^  NOT COVERED +hash/b\.go:7  hash/b\.go:B:REMOVE_SELF_ASSIGNMENTS#1$' "$summary" &&
		grep -q -F "$lived_line" "$summary" &&
		! grep -q 'ARITHMETIC_BASE#1' "$summary"; then
		check "the summary counts every status and lists only mutants that were not killed"
	else
		fails "the summary reads: $(tr '\n' '|' <"$summary")"
	fi

	# 7: a mutant left behind fails the scan and is restored.
	out=$(FAKE_LEAVE_MUTANT=1 bash "$script" --out "$base/report-2" 2>&1)
	status=$?
	if [ "$status" -eq 1 ] && grep -q 'left changed in the worktree' <<<"$out" &&
		[ -z "$(git -C "$base/cache/wt" status --short)" ]; then
		check "a mutated file left behind fails the scan and is restored"
	else
		fails "exit $status with a mutant left behind: $out"
	fi

	# 8: a failed tool fails the scan with its last lines.
	sed -i 's/^exit 0$/exit 3/' "$base/fake-gremlins"
	out=$(bash "$script" --out "$base/report-3" 2>&1)
	status=$?
	sed -i 's/^exit 3$/exit 0/' "$base/fake-gremlins"
	if [ "$status" -eq 1 ] && grep -q 'gremlins ended with 3' <<<"$out"; then
		check "a failed tool ends the scan with exit 1"
	else
		fails "exit $status for a failed tool: $out"
	fi

	# 9: the scan refuses to run from inside its own worktree.
	out=$(cd "$base/cache/wt" && bash "$script" 2>&1)
	status=$?
	if [ "$status" -eq 2 ] && grep -q 'own worktree' <<<"$out"; then
		check "a call from inside the scan worktree is refused"
	else
		fails "exit $status from inside the worktree: $out"
	fi

	# 10: an unknown option prints the usage and exits 2.
	out=$(bash "$script" --nope 2>&1)
	status=$?
	if [ "$status" -eq 2 ] && grep -q 'usage:' <<<"$out"; then
		check "an unknown option prints the usage"
	else
		fails "exit $status for an unknown option: $out"
	fi

	# 11: an existing worktree moves to a new HEAD.
	echo '// more' >>"$base/repo/a.go"
	git -C "$base/repo" commit -q -am second
	bash "$script" --out "$base/report-4" >/dev/null 2>&1
	status=$?
	if [ "$status" -eq 0 ] && [ "$(git -C "$base/cache/wt" rev-parse HEAD)" = "$(git -C "$base/repo" rev-parse HEAD)" ]; then
		check "an existing worktree is moved to the new HEAD"
	else
		fails "exit $status; the worktree is at $(git -C "$base/cache/wt" rev-parse --short HEAD)"
	fi

	git -C "$base/repo" worktree remove --force "$base/cache/wt" >/dev/null 2>&1
	echo "mutation-scan self-test: $passed checks ok"
	exit 0
}

case "${1:-}" in
--self-test) self_test ;;
--help | -h)
	usage
	exit 0
	;;
esac

scan "$@"
