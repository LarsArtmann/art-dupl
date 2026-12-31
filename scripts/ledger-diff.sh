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
#   - ledger-group `<hash>` `path:start-end` [`path:start-end` ...] — scan `<flags>`
#
# Paths are relative to the scan root. A new group needs a human judgment in
# the ledger (see scripts/self-scan.sh); --record only remembers its key.
#
# The trailing scan tag names the flags the group was recorded under. A hash
# depends on the hashing policy (`--type-aware` is part of it), so every scan
# keeps its own keys: a diff reads the lines of its own scan and the lines
# without a tag (the default scan); a group recorded under another scan is
# neither new nor gone.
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

# One collation for the sorted inputs of comm and join.
export LC_ALL=C

repo_root=$(cd "$(dirname "$0")/.." && pwd)

fail() {
	echo "ledger-diff: $*" >&2
	exit 2
}

root=$repo_root
ledger=$repo_root/docs/SELF_CLEAN_LEDGER.md
json_file=""
mode="diff"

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
		sed -n '2,/^set -euo pipefail$/p' "$0" | sed -e '$d' -e 's/^# \{0,1\}//'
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
group_lines=$(
	cat <<'PY'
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

# The scan flags of this run, for the record tag and for the report.
scan_args=${LEDGER_DIFF_SCAN_ARGS:--t 1 --type-aware}

# recorded_lines prints the ledger-group lines recorded under the given scan
# flags. A line without a scan tag was recorded under the default scan.
recorded_lines=$(
	cat <<'PY'
import re
import sys

ledger, scan = sys.argv[1], sys.argv[2]
line_re = re.compile(r"^- ledger-group `([0-9a-f]{16})` (.*)$")
tag_re = re.compile(r" — scan `(.*)`$")
try:
    with open(ledger, encoding="utf-8") as handle:
        for line in handle:
            match = line_re.match(line.rstrip("\n"))
            if not match:
                continue
            tag = tag_re.search(match.group(2))
            if (tag.group(1) if tag else "-t 1 --type-aware") == scan:
                print(line, end="")
except FileNotFoundError:
    pass
PY
)

# count prints the number of lines of a file.
count() {
	wc -l <"$1" | tr -d ' '
}

# scan_to writes the scan document of $root to the given file.
scan_to() {
	if [ -n "$json_file" ]; then
		cp "$json_file" "$1"
		return
	fi
	local -a scan_flags
	read -r -a scan_flags <<<"$scan_args"
	# shellcheck disable=SC2086  # ART_DUPL may carry arguments
	(cd "$repo_root" && ${ART_DUPL:-go run ./cmd/art-dupl} "${scan_flags[@]}" --json "$root") >"$1"
}

# collect fills the work directory: the scan document, the shown groups and
# their hashes, the hashes this scan recorded, and the new and gone hashes.
collect() {
	scan_to "$work/scan.json"
	python3 -c "$group_lines" "$root" <"$work/scan.json" | sort -t "$(printf '\t')" -k1,1 >"$work/shown.tsv"
	cut -f1 "$work/shown.tsv" | sort -u >"$work/shown.hashes"

	if [ -f "$ledger" ]; then
		python3 -c "$recorded_lines" "$ledger" "$scan_args" >"$work/recorded.lines"
	else
		: >"$work/recorded.lines"
	fi

	# The hash is the third space-separated token of a ledger-group line.
	cut -d ' ' -f3 "$work/recorded.lines" | tr -d '`' | sort -u >"$work/recorded.hashes"

	comm -23 "$work/shown.hashes" "$work/recorded.hashes" >"$work/new.hashes"
	comm -13 "$work/shown.hashes" "$work/recorded.hashes" >"$work/gone.hashes"
}

# report prints the summary and both lists; its exit status is the verdict.
report() {
	echo "== ledger-diff: $scan_args on $root =="
	echo "shown: $(count "$work/shown.hashes") | recorded in the ledger for this scan: $(count "$work/recorded.hashes") | new: $(count "$work/new.hashes") | gone: $(count "$work/gone.hashes")"

	if [ -s "$work/new.hashes" ]; then
		echo "NEW: judge each group in $ledger, then run scripts/ledger-diff.sh --record"
		join -t "$(printf '\t')" "$work/new.hashes" "$work/shown.tsv" | awk -F '\t' '{ print "  " $1 "  " $2 }'
	else
		echo "NEW: none"
	fi

	if [ -s "$work/gone.hashes" ]; then
		echo "GONE: recorded, no longer detected (the ledger keeps them as history)"
		while read -r hash; do
			# shellcheck disable=SC2016
			grep -F -- "\`$hash\`" "$work/recorded.lines" | sed -E 's/^- ledger-group `([0-9a-f]{16})` (.*)$/  \1  \2/'
		done <"$work/gone.hashes"
	else
		echo "GONE: none"
	fi

	[ "$(count "$work/new.hashes")" -eq 0 ]
}

record() {
	if [ "$(count "$work/new.hashes")" -eq 0 ]; then
		echo "ledger-diff: nothing to record (new: 0)"
		return 0
	fi
	[ -f "$ledger" ] || echo "# Clone-group ledger (started by scripts/ledger-diff.sh --record)" >"$ledger"

	{
		echo
		echo "## $(date '+%Y-%m-%d') — ledger-diff record"
		echo
		echo "Recorded by \`scripts/ledger-diff.sh --record\` at \`$scan_args\`: $(count "$work/new.hashes") group(s), keyed by content hash. Only the \`ledger-group\` lines below are machine-read; the judgment of each group belongs in this section."
		echo
		join -t "$(printf '\t')" "$work/new.hashes" "$work/shown.tsv" | awk -F '\t' -v scan="$scan_args" '{ print "- ledger-group `" $1 "` " $2 " — scan `" scan "`" }'
	} >>"$ledger"
	echo "ledger-diff: recorded $(count "$work/new.hashes") group(s) in $ledger"
}

self_test() {
	local fixture book out rc checks=0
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

	# The expected number of groups comes from the scanner itself, never from
	# a number typed here.
	root=$fixture
	scan_to "$work/first-scan.json"
	local shown
	shown=$(python3 -c 'import json, sys; print(len(json.load(sys.stdin).get("clone_groups") or []))' <"$work/first-scan.json")

	# run executes the script on the fixture; stdout and stderr land in `out`.
	# It goes through bash, not through the file: a sandbox may have no
	# /usr/bin/env behind the shebang.
	run() {
		set +e
		out=$(bash "$0" --root "$fixture" --ledger "$book" "$@" 2>&1)
		rc=$?
		set -e
	}

	# run_at executes the script on the fixture under other scan flags.
	run_at() {
		set +e
		out=$(LEDGER_DIFF_SCAN_ARGS="$1" bash "$0" --root "$fixture" --ledger "$book" 2>&1)
		rc=$?
		set -e
	}

	# passed counts one passed check.
	passed() {
		checks=$((checks + 1))
		echo "ok: $1"
	}

	# check asserts the exit code of the last run.
	check() {
		if [ "$rc" -ne "$2" ]; then
			bail "$1: exit $rc, want $2"
		fi
		passed "$1 (exit $2)"
	}

	# holds asserts a phrase in the output of the last run.
	holds() {
		if ! grep -F -- "$2" <<<"$out" >/dev/null; then
			bail "$1: the output lacks \"$2\""
		fi
		passed "$1"
	}

	# bail fails the self-test with the last output.
	bail() {
		echo "ledger-diff self-test FAILED: $1" >&2
		echo "$out" >&2
		exit 1
	}

	run
	check "a planted clone is new" 1
	holds "it is counted as new, none gone" "new: $shown | gone: 0"
	holds "it is listed for a judgment" "NEW: judge each group"

	run --record
	check "record succeeds" 0
	holds "record names the count and the ledger" "recorded $shown group(s) in $book"
	# shellcheck disable=SC2016
	if [ "$(grep -c -E '^- ledger-group `[0-9a-f]{16}` ' "$book")" -ne "$shown" ]; then
		bail "the ledger must hold exactly $shown ledger-group line(s)"
	fi
	passed "the ledger holds one machine-readable line per group"
	# Every record names the scan its keys belong to.
	# shellcheck disable=SC2016  # the backticks are literal ledger syntax
	if [ "$(grep -c -F -- ' — scan `-t 1`' "$book")" -ne "$shown" ]; then
		bail "every ledger-group line must carry the scan tag"
	fi
	passed "every recorded line names its scan"

	run
	check "the recorded clone is no longer new" 0
	holds "the second run has nothing to judge" "new: 0 | gone: 0"

	# A hash depends on the hashing policy, so another scan shares no keys.
	run_at "-t 1 --type-aware"
	check "a group recorded under another scan does not count here" 1
	holds "it is new for that scan, and nothing is gone" "new: $shown | gone: 0"
	holds "the other scan has nothing recorded" "for this scan: 0 |"

	run --json "$work/first-scan.json" --ledger "$work/EMPTY.md"
	check "a stored document against an empty ledger is new again" 1
	holds "the stored document shows the same count" "new: $shown | gone: 0"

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
	check "a removed clone is not an error" 0
	holds "it is reported as gone" "new: 0 | gone: $shown"
	holds "the gone clone keeps its recorded location" "pkg/sum.go:"

	local lines_before
	lines_before=$(wc -l <"$book")
	run --record
	check "record with nothing new succeeds" 0
	holds "it says that there is nothing to record" "nothing to record (new: 0)"
	if [ "$(wc -l <"$book")" -ne "$lines_before" ]; then
		bail "an empty record must not touch the ledger"
	fi
	passed "an empty record leaves the ledger untouched"

	run --help
	check "help is not a usage error" 0
	holds "help prints the whole header, down to the last option" "--json FILE"

	run --no-such-option
	check "an unknown option is a usage error" 2

	echo "ledger-diff self-test passed ($checks checks)"
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

case "$mode" in
diff)
	collect
	report
	;;
record)
	collect
	record
	;;
self-test)
	self_test
	;;
esac
