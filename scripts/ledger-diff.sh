#!/usr/bin/env bash
# Compares the clone groups of a -t 1 self-scan with the groups the self-clean
# ledger already recorded.
#
# Both sides are keyed by a group's content hash (the `hash` field of `--json`).
# It depends on the matched statements and on the hashing policy, not on line
# numbers, so a recorded group keeps its key when the code moves.
#
#   scripts/ledger-diff.sh              scan the repo, list new and gone groups
#   scripts/ledger-diff.sh --record     append the new groups to the ledger
#   scripts/ledger-diff.sh --self-test  prove both on a throwaway fixture
#
# --record writes one machine-readable line per new group, and only these
# lines are read back:
#
#   - ledger-group `<hash>` `path:start-end` [`path:start-end` ...]
#
# Paths are relative to the scan root. A new group needs a human judgment in
# the ledger (see scripts/self-scan.sh); --record only remembers its key.
#
# Exit codes: 0 nothing new, 1 new groups wait for a judgment, 2 usage error
# or a failed scan.
#
# Environment:
#   ART_DUPL               the scanner; default `go run ./cmd/art-dupl` from the
#                          repository root
#   LEDGER_DIFF_SCAN_ARGS  the scan flags; default `-t 1 --type-aware`, the
#                          monthly routine of scripts/self-scan.sh
#
# Options:
#   --root DIR     the directory to scan (default: the repository)
#   --ledger FILE  the ledger to compare with and record into
#                  (default: docs/SELF_CLEAN_LEDGER.md)
#   --json FILE    use this scan document instead of running a scan
set -euo pipefail

repo_root=$(cd "$(dirname "$0")/.." && pwd)

usage() {
	sed -n '2,60p' "$0" | grep -E '^# (Options:|   --)' | sed -e 's/^# //' >&2
}

fail() {
	echo "ledger-diff: $*" >&2
	exit 2
}

root=$repo_root
ledger=$repo_root/docs/SELF_CLEAN_LEDGER.md
json_file=""
mode=diff

while [ "$#" -gt 0 ]; do
	case "$1" in
	--record) mode=record ;;
	--self-test) mode=self-test ;;
	--root | --ledger | --json)
		[ -n "${2:-}" ] || fail "$1 needs a value"
		case "$1" in
		--root) root=$(cd "$2" && pwd) ;;
		--ledger) ledger=$2 ;;
		--json) json_file=$2 ;;
		esac
		shift
		;;
	-h | --help)
		sed -n '2,31p' "$0" | sed -e 's/^# //' -e 's/^#$//'
		exit 0
		;;
	*)
		fail "unknown argument: $1 (try --help)"
		;;
	esac
	shift
done

# group_lines turns a scan document into one "hash<TAB>where" line per group,
# paths relative to the given root.
group_lines=$(cat <<'PY'
import json
import os
import sys

root = sys.argv[1]
document = json.load(sys.stdin)
for group in document.get("clone_groups") or []:
    where = sorted(
        "{}:{}-{}".format(
            os.path.relpath(member["filename"], root),
            member["line_start"],
            member["line_end"],
        )
        for member in group.get("files") or []
    )
    print(group["hash"] + "\t" + " ".join("`" + path + "`" for path in where))
PY
)

# collect fills the work directory: the scan document, the shown groups and
# their hashes, the recorded hashes, and the new and gone hashes.
collect() {
	if [ -n "$json_file" ]; then
		cp "$json_file" "$work/scan.json"
	else
		local -a scan_args
		read -r -a scan_args <<<"${LEDGER_DIFF_SCAN_ARGS:--t 1 --type-aware}"
		# shellcheck disable=SC2086  # ART_DUPL may carry arguments
		(cd "$repo_root" && ${ART_DUPL:-go run ./cmd/art-dupl} "${scan_args[@]}" --json "$root") >"$work/scan.json"
	fi
	python3 -c "$group_lines" "$root" <"$work/scan.json" >"$work/shown.tsv"

	cut -f1 "$work/shown.tsv" | sort -u >"$work/shown.hashes"

	if [ -f "$ledger" ]; then
		grep -o -E 'ledger-group `[0-9a-f]{16}`' "$ledger" | grep -o -E '[0-9a-f]{16}' | sort -u >"$work/recorded.hashes" || true
		grep -E '^- ledger-group `[0-9a-f]{16}` ' "$ledger" >"$work/recorded.lines" || true
	else
		: >"$work/recorded.hashes"
		: >"$work/recorded.lines"
	fi

	comm -23 "$work/shown.hashes" "$work/recorded.hashes" >"$work/new.hashes"
	comm -13 "$work/shown.hashes" "$work/recorded.hashes" >"$work/gone.hashes"
}

count() {
	wc -l <"$1" | tr -d ' '
}

# report prints the summary and both lists; its exit status is the verdict.
report() {
	local hash
	echo "== ledger-diff: ${LEDGER_DIFF_SCAN_ARGS:--t 1 --type-aware} on $root =="
	echo "shown: $(count "$work/shown.hashes") | recorded in the ledger: $(count "$work/recorded.hashes") | new: $(count "$work/new.hashes") | gone: $(count "$work/gone.hashes")"

	if [ -s "$work/new.hashes" ]; then
		echo "NEW: judge each group in $ledger, then run scripts/ledger-diff.sh --record"
		while read -r hash; do
			grep -F -- "$hash"$'\t' "$work/shown.tsv" | awk -F '\t' '{ print "  " $1 "  " $2 }'
		done <"$work/new.hashes"
	else
		echo "NEW: none"
	fi

	if [ -s "$work/gone.hashes" ]; then
		echo "GONE: recorded, no longer detected (the ledger keeps them as history)"
		while read -r hash; do
			grep -F -- "\`$hash\`" "$work/recorded.lines" | sed -E 's/^- ledger-group `([0-9a-f]{16})` (.*)$/  \1  \2/'
		done <"$work/gone.hashes"
	else
		echo "GONE: none"
	fi

	[ "$(count "$work/new.hashes")" -eq 0 ]
}

record() {
	local hash where
	if [ "$(count "$work/new.hashes")" -eq 0 ]; then
		echo "ledger-diff: nothing to record (new: 0)"
		return 0
	fi
	[ -f "$ledger" ] || fail "ledger $ledger does not exist"

	{
		echo
		echo "## $(date '+%Y-%m-%d') — ledger-diff record"
		echo
		echo "Recorded by \`scripts/ledger-diff.sh --record\` at \`${LEDGER_DIFF_SCAN_ARGS:--t 1 --type-aware}\`: $(count "$work/new.hashes") group(s), keyed by content hash. Only the \`ledger-group\` lines below are machine-read; the judgment of each group belongs in this section."
		echo
		while read -r hash; do
			where=$(grep -F -- "$hash"$'\t' "$work/shown.tsv" | cut -f2)
			echo "- ledger-group \`$hash\` $where"
		done <"$work/new.hashes"
	} >>"$ledger"
	echo "ledger-diff: recorded $(count "$work/new.hashes") group(s) in $ledger"
}

self_test() {
	local fixture book binary out rc
	fixture="$work/repo"
	book="$work/LEDGER.md"
	mkdir -p "$fixture/pkg"

	cat >"$fixture/pkg/sum.go" <<'EOF'
package pkg

func Sum(a, b int) int {
	sum := a + b
	sum *= 2
	sum += 1
	sum -= 3
	sum %= 7
	return sum
}
EOF
	cat >"$fixture/pkg/total.go" <<'EOF'
package pkg

func Total(x, y int) int {
	total := x + y
	total *= 2
	total += 1
	total -= 3
	total %= 7
	return total
}
EOF

	if [ -z "${ART_DUPL:-}" ]; then
		(cd "$repo_root" && go build -o "$work/art-dupl" ./cmd/art-dupl)
		ART_DUPL="$work/art-dupl"
	fi
	export ART_DUPL
	export LEDGER_DIFF_SCAN_ARGS="-t 1"

	# run executes the script on the fixture and leaves stdout+stderr in `out`.
	run() {
		set +e
		out=$("$0" --root "$fixture" --ledger "$book" "$@" 2>&1)
		rc=$?
		set -e
	}

	# check asserts one expected exit code and names the failure with the output.
	check() {
		local what=$1 want=$2
		if [ "$rc" -ne "$want" ]; then
			echo "ledger-diff self-test FAILED: $what: exit $rc, want $want" >&2
			echo "$out" >&2
			exit 1
		fi
		echo "ok: $what"
	}

	# contains asserts a phrase in the last output.
	contains() {
		local what=$1 phrase=$2
		if ! grep -F -- "$phrase" <<<"$out" > /dev/null; then
			echo "ledger-diff self-test FAILED: $what: output lacks \"$phrase\"" >&2
			echo "$out" >&2
			exit 1
		fi
		echo "ok: $what"
	}

	run
	check "a planted group is new (exit 1)" 1
	contains "the planted group is reported" "new: 1 | gone: 0"
	local hash
	hash=$(cut -f1 "$work_new_probe" 2> /dev/null || true)

	run --record
	check "record succeeds (exit 0)" 0
	contains "record names the ledger" "recorded 1 group(s) in $book"
	if [ "$(grep -c -E '^- ledger-group `[0-9a-f]{16}` ' "$book")" -ne 1 ]; then
		echo "ledger-diff self-test FAILED: the ledger must hold exactly one ledger-group line" >&2
		cat "$book" >&2
		exit 1
	fi
	echo "ok: the ledger holds one ledger-group line"

	run
	check "the recorded group is no longer new (exit 0)" 0
	contains "second run reports nothing to judge" "new: 0 | gone: 0"

	cp "$work/scan.json" "$work/first-scan.json"
	run --json "$work/first-scan.json" --ledger "$work/EMPTY.md"
	check "a stored document against an empty ledger (exit 1)" 1
	contains "the stored document still shows the group as new" "new: 1 | gone: 0"

	cat >"$fixture/pkg/total.go" <<'EOF'
package pkg

func Total(x, y int) int {
	if x > y {
		return x
	}
	return y
}
EOF

	run
	check "after the clone is gone (exit 0)" 0
	contains "the removed group is reported as gone" "new: 0 | gone: 1"
	contains "the gone group keeps its recorded location" "pkg/sum.go:"

	local lines_before
	lines_before=$(wc -l <"$book")
	run --record
	check "record with nothing new (exit 0)" 0
	contains "nothing to record says so" "nothing to record (new: 0)"
	if [ "$(wc -l <"$book")" -ne "$lines_before" ]; then
		echo "ledger-diff self-test FAILED: an empty record must not touch the ledger" >&2
		exit 1
	fi
	echo "ok: an empty record leaves the ledger untouched"

	run --no-such-option
	check "an unknown option is a usage error (exit 2)" 2

	echo "ledger-diff self-test passed (9 checks)"
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

case "$mode" in
diff | record)
	collect
	if [ "$mode" = "record" ]; then
		record
	else
		report
	fi
	;;
self-test)
	self_test
	;;
esac
