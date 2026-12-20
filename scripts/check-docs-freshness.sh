#!/usr/bin/env bash
# Docs-health freshness gate: warns when a living doc's "Last Updated"
# stamp drifts too far behind the repo's HEAD date, so documentation rot
# is visible before it lies. Strict mode (STRICT=1) exits non-zero — wire
# into `nix flake check` only after one clean cycle in warn mode (the
# gate never observed failing is untested; Verschlimmbesserung guard
# from docs/planning/2026-09-28_21-57_SUPERB-docs-health-completion-plan.md M13).
#
# Usage: scripts/check-docs-freshness.sh [--strict] [--self-test]
#   --strict     exit 1 on any stale doc or empty status snapshot (CI mode;
#                default is warn-only)
#   --self-test  run fixture checks against a throwaway tree and exit
#
# Guard C (empty-snapshot guard, proposal
# docs/planning/2026-09-28_23-59_empty-snapshot-prevention-proposal.md):
# every docs/status/*.md (non-recursive) needs an H1 and at least one
# non-boilerplate line; stamps, banners and HTML comments don't count.

set -uo pipefail

MAX_AGE_DAYS=30
strict=0

check_doc() {
	local file="$1"
	[[ -f "$file" ]] || return 0
	local stamp
	stamp="$(grep -m1 -oE 'Last Updated\*\*:?[~ ]*[0-9]{4}-[0-9]{2}-[0-9]{2}|Last Updated:?\*\* [0-9]{4}-[0-9]{2}-[0-9]{2}|"Last Updated:"? [0-9]{4}-[0-9]{2}-[0-9]{2}' "$file" 2>/dev/null | grep -oE '[0-9]{4}-[0-9]{2}-[0-9]{2}' | head -1)"
	if [[ -z "$stamp" ]]; then
		echo "WARN $file: no Last-Updated stamp found (add one: **Last Updated:** YYYY-MM-DD)"
		return 0
	fi
	local ts age
	ts="$(date -d "$stamp" +%s 2>/dev/null || date -j -f '%Y-%m-%d' "$stamp" +%s)"
	age=$(((head_ts - ts) / 86400))
	if ((age > MAX_AGE_DAYS)); then
		echo "STALE $file: Last Updated $stamp is $age days behind HEAD ($head_date)"
		stale=$((stale + 1))
	fi
}

snapshot_guard() {
	local dir="$1"
	local file line trimmed in_comment has_h1 has_content
	empty=0
	for file in "$dir"/*.md; do
		[[ -e "$file" ]] || return 0
		[[ -f "$file" ]] || continue
		has_h1=0
		has_content=0
		in_comment=0
		while IFS= read -r line || [[ -n "$line" ]]; do
			trimmed="${line#"${line%%[![:space:]]*}"}"
			trimmed="${trimmed%"${trimmed##*[![:space:]]}"}"
			if ((in_comment)); then
				[[ "$trimmed" == *"-->"* ]] && in_comment=0
				continue
			fi
			if [[ -z "$trimmed" ]]; then
				continue
			fi
			if [[ "$trimmed" == "<!--"* ]]; then
				in_comment=1
				[[ "$trimmed" == *"-->"* ]] && in_comment=0
				continue
			fi
			if [[ "$trimmed" == "# "* ]]; then
				has_h1=1
				continue
			fi
			if [[ "$trimmed" == "**Last Updated"* || "$trimmed" == "> **Live remainder:"* ]]; then
				continue
			fi
			has_content=1
		done < "$file"
		if ((!has_h1)); then
			echo "EMPTY $file: no H1"
			empty=$((empty + 1))
		elif ((!has_content)); then
			echo "EMPTY $file: no content line"
			empty=$((empty + 1))
		fi
	done
}

self_test() {
	local tmp
	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT
	mkdir -p "$tmp/docs/status" "$tmp/docs/none"
	: > "$tmp/docs/status/2026-12-20_empty.md"
	printf '**Last Updated:** 2026-12-20\n' > "$tmp/docs/status/2026-12-20_stamp.md"
	printf '# Good snapshot\nReal content line.\n' > "$tmp/docs/status/2026-12-20_good.md"
	printf '# Skeleton\n**Last Updated:** 2026-12-20\n<!-- filler\nstill filler -->\n' > "$tmp/docs/status/2026-12-20_boilerplate.md"
	local checks=0 failures=0 guard_out ok
	check() {
		local name="$1" good="$2"
		checks=$((checks + 1))
		if ((good)); then
			echo "ok: $name"
		else
			echo "FAILED: $name"
			failures=$((failures + 1))
		fi
	}
	snapshot_guard "$tmp/docs/status" > "$tmp/guard.out"
	guard_out="$(<"$tmp/guard.out")"
	ok=0
	grep -qF "2026-12-20_empty.md: no H1" <<<"$guard_out" && ok=1
	check "2026-12-20_empty.md" "$ok"
	ok=0
	grep -qF "2026-12-20_stamp.md: no H1" <<<"$guard_out" && ok=1
	check "2026-12-20_stamp.md" "$ok"
	ok=0
	grep -qF "2026-12-20_boilerplate.md: no content line" <<<"$guard_out" && ok=1
	check "2026-12-20_boilerplate.md" "$ok"
	ok=1
	grep -qF "2026-12-20_good.md" <<<"$guard_out" && ok=0
	check "2026-12-20_good.md" "$ok"
	ok=0
	((empty == 3)) && ok=1
	check "empty counter" "$ok"
	snapshot_guard "$tmp/docs/none" > /dev/null
	ok=0
	((empty == 0)) && ok=1
	check "empty directory" "$ok"
	if ((failures > 0)); then
		echo "check-docs-freshness self-test FAILED ($failures of $checks checks)" >&2
		exit 1
	fi
	echo "check-docs-freshness self-test passed ($checks checks)"
	exit 0
}

case "${1:-}" in
	--strict) strict=1 ;;
	--self-test) self_test ;;
esac

head_date="$(git log -1 --format=%cd --date=short)"
head_ts="$(date -d "$head_date" +%s 2>/dev/null || date -j -f '%Y-%m-%d' "$head_date" +%s)"
stale=0
empty=0

for doc in FEATURES.md TODO_LIST.md ROADMAP.md README.md AGENTS.md HOW_TO_USE.md; do
	check_doc "$doc"
done

snapshot_guard docs/status

# Count drift is NOT this script's job: the Go count gate
# (cmd/docs_health_counts_test.go) re-derives documented numbers from code
# and fails CI on drift — run `go test -run 'Counts|CountGate' ./cmd/`.

if ((strict)); then
	if ((stale > 0)); then
		echo "FAIL: $stale stale living doc(s) (strict mode)" >&2
	fi
	if ((empty > 0)); then
		echo "FAIL: $empty empty status snapshot(s) (strict mode)" >&2
	fi
	((stale > 0 || empty > 0)) && exit 1
else
	if ((stale > 0)); then
		echo "WARN: $stale stale living doc(s) — run a docs-health pass (warn-only; use --strict to enforce)"
	fi
	if ((empty > 0)); then
		echo "WARN: $empty empty status snapshot(s) (warn-only; use --strict to enforce)"
	fi
fi
exit 0
