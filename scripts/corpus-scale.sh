#!/usr/bin/env bash
# corpus-scale.sh: run art-dupl on a pinned corpus with ONE fixed flag set and
# record what a sweep of --type-load-workers values costs.
#
# Usage:
#   scripts/corpus-scale.sh fetch <owner/repo> <sha> [--force]
#   scripts/corpus-scale.sh run <owner/repo> <sha> <workers> [--force]
#   scripts/corpus-scale.sh sweep <owner/repo> <sha> [--force] [workers ...]
#   scripts/corpus-scale.sh collect <owner/repo> <sha>
#   scripts/corpus-scale.sh --self-test
#   scripts/corpus-scale.sh --help
#
# The sweep runs 1 2 4 8 unless worker counts are named, one run at a time,
# in the order given.
#
# Locations (override with CORPUS_ROOT, default ~/.cache/art-dupl-corpus):
#   <root>/<repo>                        the checkout, at exactly <sha>
#   <root>/bin/art-dupl                  the binary, built from this tree
#   <root>/runs/<repo>@<sha8>/w<N>.*     one run per worker count:
#                                        .out .err (stdout, stderr), .json
#                                        (the --json-out sidecar), .meta
#
# What one run is:
#   art-dupl --sort total-tokens --suggest-generics --type-aware --timing
#             --json-out <file> --type-load-workers <N> <checkout>
#   The flag set is fixed on purpose: only the worker count varies, so the
#   wall times compare and the result must not.
#
# The sha must be the full 40-character commit hash: GitHub serves a fetch by
# full hash, and a short hash could match more than one commit. A checkout at
# another commit is refused (exit 3) unless --force is given, which replaces
# the checkout. CORPUS_URL_TEMPLATE (default https://github.com/%s.git) and
# CORPUS_MEM_LIMIT (exported as GOMEMLIMIT for each run) adapt the two
# machine-specific inputs, as does CORPUS_MEM_FLOOR_GIB (default 8): the free
# memory a run needs before it starts; 0 turns the check off.
#
# Start a sweep when the machine is quiet: the meta file records the load and
# the free memory at the start of each run, and timings taken under load
# measure the neighbours. Two runs never overlap, because each run already
# runs several type checks at once.
#
# Exit codes: 0 done, 2 usage error, 3 checkout missing or at another commit,
# 4 a run failed (the binary's exit code is in the meta file), 5 not enough
# free memory for a run.

set -euo pipefail

readonly SCRIPT_NAME="${0##*/}"
CORPUS_ROOT="${CORPUS_ROOT:-$HOME/.cache/art-dupl-corpus}"
readonly CORPUS_URL_TEMPLATE="${CORPUS_URL_TEMPLATE:-https://github.com/%s.git}"
readonly CORPUS_MEM_LIMIT="${CORPUS_MEM_LIMIT:-}"
readonly CORPUS_MEM_FLOOR_GIB="${CORPUS_MEM_FLOOR_GIB:-8}"
readonly DEFAULT_SWEEP="1 2 4 8"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
readonly SCRIPT_DIR

help_text() {
	sed -n '2,/^$/p' "$0" | sed 's/^# \{0,1\}//'
}

die() {
	echo "$SCRIPT_NAME: $2" >&2
	exit "$1"
}

usage_line() {
	echo "usage: $SCRIPT_NAME fetch <owner/repo> <sha> [--force]" >&2
	echo "       $SCRIPT_NAME run <owner/repo> <sha> <workers> [--force]" >&2
	echo "       $SCRIPT_NAME sweep <owner/repo> <sha> [--force] [workers ...]" >&2
	echo "       $SCRIPT_NAME collect <owner/repo> <sha>" >&2
	echo "       $SCRIPT_NAME --self-test | --help" >&2
}

sha_is_full() {
	[[ "$1" =~ ^[0-9a-f]{40}$ ]]
}

workers_is_valid() {
	[[ "$1" =~ ^[0-9]+$ ]]
}

repo_is_valid() {
	[[ "$1" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]]
}

checkout_dir() {
	echo "$CORPUS_ROOT/${1##*/}"
}

runs_dir() {
	echo "$CORPUS_ROOT/runs/${1##*/}@${2:0:8}"
}

require_repo_and_sha() {
	repo_is_valid "$1" || die 2 "not an owner/repository: '$1'"
	sha_is_full "$2" || die 2 "the sha must be the full 40-character commit hash, got '$2'"
}

# checkout_head prints the commit a checkout is at, or nothing when the
# directory is no git checkout.
checkout_head() {
	git -C "$1" rev-parse HEAD 2>/dev/null || true
}

# verify_checkout succeeds only when the checkout exists and is at sha.
verify_checkout() {
	local head
	head="$(checkout_head "$1")"

	[[ -n "$head" && "$head" == "$2" ]]
}

cmd_fetch() {
	local repo="$1" sha="$2" force="${3:-}" dir head url

	require_repo_and_sha "$repo" "$sha"
	dir="$(checkout_dir "$repo")"
	url="${CORPUS_URL_TEMPLATE/\%s/$repo}"

	if [[ -z "$force" ]] && verify_checkout "$dir" "$sha"; then
		echo "present and verified: $dir"
		echo "  $(git -C "$dir" log -1 --format='%H %cI %s')"
		return 0
	fi

	head="$(checkout_head "$dir")"

	if [[ -n "$head" && -z "$force" ]]; then
		die 3 "the checkout is at $head, not at $sha; pass --force to replace it"
	fi

	if [[ -d "$dir" ]]; then
		echo "replacing the checkout${head:+ at $head}"
		trash "$dir"
	fi

	mkdir -p "$dir"
	git init -q "$dir"
	git -C "$dir" remote add origin "$url"
	git -C "$dir" fetch -q --depth 1 origin "$sha"
	git -C "$dir" switch -q --detach "$sha"

	verify_checkout "$dir" "$sha" || die 3 "after the fetch the checkout is at '$(checkout_head "$dir")', not at $sha"

	echo "fetched and verified: $dir"
	echo "  $(git -C "$dir" log -1 --format='%H %cI %s')"
}

# build_binary builds art-dupl from this tree when the cached binary is older
# than any Go source, and prints its path.
build_binary() {
	local bin="$CORPUS_ROOT/bin/art-dupl"

	mkdir -p "$CORPUS_ROOT/bin"

	if [[ ! -x "$bin" ]] || [[ -n "$(find "$SCRIPT_DIR/.." \( -name '*.go' -o -name go.mod \) -newer "$bin" -not -path '*/.git/*' -not -path '*/website/*' -print -quit 2>/dev/null)" ]]; then
		echo "building $bin from $SCRIPT_DIR/.." >&2
		(cd "$SCRIPT_DIR/.." && go build -o "$bin" ./cmd/art-dupl)
	fi

	echo "$bin"
}

# mem_available_kib prints the memory available at the moment.
mem_available_kib() {
	awk '/^MemAvailable:/ { print $2 }' /proc/meminfo 2>/dev/null || echo 0
}

# mem_floor_ok says whether a run may start with AVAILABLE_KIB free under a
# floor of FLOOR_GIB GiB. A run that begins near the limit pushes the machine
# into swap, and the kernel's out-of-memory killer picks its own victim.
# Like every predicate here it returns a status and never exits: 0 the run
# may start, 1 the floor is not met, 2 the floor is not a whole number.
mem_floor_ok() {
	[[ "$1" =~ ^[0-9]+$ ]] || return 2
	[[ "$1" -eq 0 || "$2" -ge $(($1 * 1048576)) ]]
}

load1() {
	cut -d ' ' -f1 /proc/loadavg 2>/dev/null || echo 0
}

# extract_stage_wall prints the wall duration the timing report gives for a
# stage, such as "2h7m12.887s", or nothing.
extract_stage_wall() {
	awk -v stage="$2" '$1 == stage && $3 ~ /^wall/ { print $2; exit }' "$1" 2>/dev/null
}

# extract_peak prints the report's peak memory with its unit, for example
# "9.3 GiB": the report rounds to the unit it chooses, so a bare number would
# read as MiB whatever the report said.
extract_peak() {
	awk '/^ *peak memory:/ { print $3 " " $4; exit }' "$1" 2>/dev/null
}

# extract_footer prints the report's last summary line.
extract_footer() {
	grep -E '^(Found total|Detected) [0-9]+ clone group' "$1" 2>/dev/null | tail -n 1
}

# result_digest digests the sorted group hashes of a --json-out document, so
# two runs can be compared without a diff tool.
result_digest() {
	grep -o '"hash": *"[0-9a-f]*"' "$1" 2>/dev/null | sort | sha256sum | cut -c1-16
}

cmd_run() {
	local repo="$1" sha="$2" workers="$3" force="${4:-}" dir out base bin
	local start end exit_code load_at_start mem_at_start rc

	require_repo_and_sha "$repo" "$sha"
	workers_is_valid "$workers" || die 2 "the worker count must be a whole number, got '$workers'"
	verify_checkout "$(checkout_dir "$repo")" "$sha" || die 3 "no checkout of $repo at $sha (run: $SCRIPT_NAME fetch $repo $sha)"

	dir="$(checkout_dir "$repo")"
	out="$(runs_dir "$repo" "$sha")"
	base="$out/w$workers"

	if [[ -f "$base.meta" && -z "$force" ]]; then
		echo "already recorded: $base.meta (pass --force to run it again)"
		return 0
	fi

	mkdir -p "$out"
	bin="$(build_binary)"

	load_at_start="$(load1)"
	mem_at_start="$(mem_available_kib)"

	rc=0
	mem_floor_ok "$CORPUS_MEM_FLOOR_GIB" "$mem_at_start" || rc=$?

	if ((rc == 2)); then
		die 2 "CORPUS_MEM_FLOOR_GIB must be a whole number of GiB, got '$CORPUS_MEM_FLOOR_GIB'"
	fi

	if ((rc != 0)); then
		die 5 "only $mem_at_start KiB available, a run wants $CORPUS_MEM_FLOOR_GIB GiB free (CORPUS_MEM_FLOOR_GIB; 0 turns the check off)"
	fi

	start="$(date +%s)"

	echo "run: --type-load-workers $workers on $dir (load $load_at_start, $mem_at_start KiB available)" >&2

	set +e
	GOMEMLIMIT="$CORPUS_MEM_LIMIT" "$bin" --sort total-tokens --suggest-generics --type-aware --timing \
		--json-out "$base.json" --type-load-workers "$workers" "$dir" >"$base.out" 2>"$base.err"
	exit_code=$?
	set -e

	end="$(date +%s)"

	{
		echo "workers=$workers"
		echo "exit=$exit_code"
		echo "wall_seconds=$((end - start))"
		echo "started=$(date -d "@$start" --iso-8601=seconds 2>/dev/null || echo "$start")"
		echo "binary_version=$("$bin" version --short 2>/dev/null || echo unknown)"
		echo "corpus=$repo"
		echo "corpus_sha=$sha"
		echo "host=$(hostname)"
		echo "load1_start=$load_at_start"
		echo "mem_available_start_kib=$mem_at_start"
		echo "mem_limit=$CORPUS_MEM_LIMIT"
		echo "mem_floor_gib=$CORPUS_MEM_FLOOR_GIB"
		echo "type_load_wall=$(extract_stage_wall "$base.err" type-load)"
		echo "total_wall=$(extract_stage_wall "$base.err" total)"
		echo "peak_memory=$(extract_peak "$base.err")"
		echo "footer=$(extract_footer "$base.out")"
		echo "result_digest=$(result_digest "$base.json")"
	} >"$base.meta"

	echo "exit $exit_code in $((end - start)) s; type-load $(extract_stage_wall "$base.err" type-load), peak $(extract_peak "$base.err")" >&2
	echo "  $(extract_footer "$base.out")"

	[[ "$exit_code" -eq 0 ]] || die 4 "the run exited $exit_code; output kept in $base.out and $base.err"
}

cmd_sweep() {
	local repo="$1" sha="$2" force="" arg
	local -a workers_list=()

	shift 2

	for arg in "$@"; do
		if [[ "$arg" == "--force" ]]; then
			force="--force"
		else
			workers_is_valid "$arg" || die 2 "the worker count must be a whole number, got '$arg'"
			workers_list+=("$arg")
		fi
	done

	if [[ "${#workers_list[@]}" -eq 0 ]]; then
		read -r -a workers_list <<<"$DEFAULT_SWEEP"
	fi

	cmd_fetch "$repo" "$sha" "$force"

	for arg in "${workers_list[@]}"; do
		cmd_run "$repo" "$sha" "$arg" "$force"
	done

	cmd_collect "$repo" "$sha"
}

meta_value() {
	sed -n "s/^$2=//p" "$1" 2>/dev/null | head -n 1
}

# meta_files lists the recorded runs, lowest worker count first.
meta_files() {
	local path name
	local -a rows=()

	for path in "$1"/w*.meta; do
		[[ -e "$path" ]] || continue
		name="${path##*/}"
		name="${name#w}"
		rows+=("$(printf '%010d' "${name%.meta}") $path")
	done

	if [[ "${#rows[@]}" -eq 0 ]]; then
		return 0
	fi

	printf '%s\n' "${rows[@]}" | sort | cut -d ' ' -f2-
}

# format_seconds prints a duration the timing report gives (2h7m12.887s,
# 171ms, <1ms) as whole seconds, or "?" when it cannot be read.
format_seconds() {
	local value="$1" hours=0 minutes=0 seconds

	if [[ -z "$value" || "$value" == *ms ]]; then
		[[ -n "$value" ]] && echo 0 || echo "?"
		return
	fi

	value="${value%s}"

	if [[ "$value" == *h* ]]; then
		hours="${value%%h*}"
		value="${value#*h}"
	fi

	if [[ "$value" == *m* ]]; then
		minutes="${value%%m*}"
		value="${value#*m}"
	fi

	seconds="${value%.*}"

	if [[ ! "$hours" =~ ^[0-9]+$ || ! "$minutes" =~ ^[0-9]+$ || ! "$seconds" =~ ^[0-9]+$ ]]; then
		echo "?"
		return
	fi

	echo $((hours * 3600 + minutes * 60 + seconds))
}

# collect_table prints one row per recorded run and whether every run
# produced the same result. One return value says whether any run exists.
collect_table() {
	local out="$1" meta digest first_digest="" verdict="identical" count=0 peak

	printf '%s\n' "| workers | exit | type-load s | total s | peak resident | load at start | result |" \
		"| ------- | ---- | ----------- | ------- | ------------- | ------------- | ------ |"

	while IFS= read -r meta; do
		[[ -n "$meta" ]] || continue

		digest="$(meta_value "$meta" result_digest)"

		if [[ -z "$digest" ]]; then
			verdict="INCOMPLETE (no result digest in ${meta##*/})"
		elif [[ -z "$first_digest" ]]; then
			first_digest="$digest"
		elif [[ "$digest" != "$first_digest" ]]; then
			verdict="DIFFERENT"
		fi

		count=$((count + 1))
		peak="$(meta_value "$meta" peak_memory)"

		# A meta file written before the unit was kept has no peak_memory line;
		# the run's own report beside it still carries the value and the unit.
		if [[ -z "$peak" ]]; then
			peak="$(extract_peak "${meta%.meta}.err")"
		fi

		printf '| %s | %s | %s | %s | %s | %s | %s |\n' \
			"$(meta_value "$meta" workers)" \
			"$(meta_value "$meta" exit)" \
			"$(format_seconds "$(meta_value "$meta" type_load_wall)")" \
			"$(format_seconds "$(meta_value "$meta" total_wall)")" \
			"$peak" \
			"$(meta_value "$meta" load1_start)" \
			"$digest"
	done < <(meta_files "$out")

	if [[ "$count" -eq 0 ]]; then
		echo "no recorded runs in $out"
		return 1
	fi

	echo "result across $count runs: $verdict"
}

cmd_collect() {
	local repo="$1" sha="$2" out meta

	require_repo_and_sha "$repo" "$sha"
	out="$(runs_dir "$repo" "$sha")"
	collect_table "$out"

	while IFS= read -r meta; do
		[[ -n "$meta" ]] || continue
		echo "w$(meta_value "$meta" workers): $(meta_value "$meta" footer)"
	done < <(meta_files "$out")
}

# write_meta writes a meta file the way cmd_run does, for the self-test.
write_meta() {
	{
		echo "workers=$2"
		echo "exit=0"
		echo "type_load_wall=$3s"
		echo "total_wall=$4s"
		echo "peak_memory=$5"
		echo "load1_start=11"
		echo "footer=Detected 10 clone groups, 3 shown (7 filtered suppressed)."
		echo "result_digest=$6"
	} >"$1"
}

self_test() {
	local tmp_help tmp fixture got full_sha=0000000000000000000000000000000000000000
	local checks=0 failures=0 rc

	tmp_help="$(mktemp)"
	SELF_TEST_TMP="$tmp_help"
	trap 'rm -rf "$SELF_TEST_TMP"' EXIT

	note() {
		local name="$1" good="$2"
		checks=$((checks + 1))
		if ((good)); then
			echo "ok: $name"
		else
			echo "FAILED: $name"
			failures=$((failures + 1))
		fi
	}
	# exits_with CODE NAME CMD...: the command must exit with CODE.
	exits_with() {
		local code="$1" name="$2"
		rc=0
		shift 2
		"$@" >/dev/null 2>&1 || rc=$?
		note "$name" "$((rc == code))"
	}
	# same NAME GOT WANT: two strings must be equal.
	same() {
		local name="$1" good=1
		[[ "$2" == "$3" ]] || good=0
		note "$name" "$good"
	}
	# differs NAME A B: two strings must not be equal.
	differs() {
		local name="$1" good=1
		[[ "$2" != "$3" ]] || good=0
		note "$name" "$good"
	}
	# table_says TEXT: the table of the fixture runs must contain TEXT.
	table_says() {
		grep -qF -- "$1" <<<"$(collect_table "$fixture")"
	}

	rc=0
	bash "$0" --help >"$tmp_help" 2>&1 || rc=$?
	note "--help exits 0 and prints the usage" "$((rc == 0 && $(grep -c 'corpus-scale.sh fetch <owner/repo> <sha>' "$tmp_help") >= 1))"

	exits_with 2 "an unknown mode is a usage error (exit 2)" bash "$0" --no-such-mode
	exits_with 2 "fetch without a sha is a usage error (exit 2)" bash "$0" fetch owner/repo
	exits_with 2 "a short sha is refused (exit 2)" bash "$0" fetch owner/repo b63bb470f
	exits_with 2 "a malformed repository is refused (exit 2)" bash "$0" fetch "not a repo" "$full_sha"
	exits_with 2 "run without a worker count is a usage error (exit 2)" bash "$0" run owner/repo "$full_sha"
	exits_with 2 "a worker count that is not a number is a usage error (exit 2)" bash "$0" run owner/repo "$full_sha" eight
	exits_with 2 "a sweep refuses a worker count that is not a number (exit 2)" bash "$0" sweep owner/repo "$full_sha" x

	exits_with 0 "a full lowercase hash is a valid sha" sha_is_full b63bb470f5a1c4b2c8f0a6e7d3b2c1a0f9e8d7c6
	exits_with 1 "an upper-case hash is not a valid sha" sha_is_full B63BB470F5A1C4B2C8F0A6E7D3B2C1A0F9E8D7C6
	exits_with 0 "0 is a valid worker count" workers_is_valid 0
	exits_with 0 "8 is a valid worker count" workers_is_valid 8
	exits_with 1 "a word is not a worker count" workers_is_valid eight
	exits_with 1 "a negative number is not a worker count" workers_is_valid -1

	exits_with 0 "8 GiB free passes a floor of 8 GiB" mem_floor_ok 8 8388608
	exits_with 1 "one KiB less fails a floor of 8 GiB" mem_floor_ok 8 8388607
	exits_with 0 "a floor of 0 turns the check off" mem_floor_ok 0 1
	exits_with 2 "a floor that is not a whole number is a usage error (exit 2)" mem_floor_ok eight 8388608

	exits_with 1 "a missing checkout is not verified" verify_checkout "/nonexistent-corpus-$RANDOM" "$full_sha"

	same "the checkout lives under CORPUS_ROOT, named after the repository" \
		"$(CORPUS_ROOT=/tmp/x checkout_dir kubernetes/kubernetes)" "/tmp/x/kubernetes"
	same "runs are kept per repository and the first eight hash characters" \
		"$(CORPUS_ROOT=/tmp/x runs_dir kubernetes/kubernetes b63bb470f5a1c4b2c8f0a6e7d3b2c1a0f9e8d7c6)" "/tmp/x/runs/kubernetes@b63bb470"

	same "millisecond durations count as zero whole seconds" "$(format_seconds 628ms)" 0
	same "2h7m12.887s becomes 7632 seconds" "$(format_seconds 2h7m12.887s)" 7632
	same "1h3m6.619s becomes 3786 seconds" "$(format_seconds 1h3m6.619s)" 3786
	same "a bare seconds duration is read" "$(format_seconds 44s)" 44
	same "a sub-millisecond duration is zero" "$(format_seconds '<1ms')" 0
	same "an unreadable duration reads as ?" "$(format_seconds nonsense)" "?"
	same "an empty duration reads as ?" "$(format_seconds "")" "?"

	tmp="$(mktemp -d)"
	SELF_TEST_TMP="$tmp $tmp_help"

	printf ' crawl 2.872s wall; includes back-pressure\n type-load 2h7m12.887s wall; go/packages type check\n total 2h53m56.144s wall\n peak memory: 485 MiB resident (process high-water mark)\n' >"$tmp/err"

	same "the type-load duration is read from a timing report" "$(extract_stage_wall "$tmp/err" type-load)" 2h7m12.887s
	same "the total duration is read from a timing report" "$(extract_stage_wall "$tmp/err" total)" 2h53m56.144s
	same "a missing stage reads as nothing" "$(extract_stage_wall "$tmp/err" missing)" ""
	same "the peak memory is read with its unit" "$(extract_peak "$tmp/err")" "485 MiB"

	printf ' total 1s wall\n peak memory: 9.3 GiB resident (process high-water mark)\n' >"$tmp/err"
	same "a peak reported in GiB keeps that unit" "$(extract_peak "$tmp/err")" "9.3 GiB"

	printf 'Found total 1 clone group. [art-dupl dev]\n' >"$tmp/out"
	same "the report's summary line is read" "$(extract_footer "$tmp/out")" "Found total 1 clone group. [art-dupl dev]"

	printf '{"clone_groups": [{"hash": "bbb"}, {"hash": "aaa"}]}\n' >"$tmp/a.json"
	printf '{"clone_groups": [{"hash": "aaa"}, {"hash": "bbb"}]}\n' >"$tmp/b.json"
	printf '{"clone_groups": [{"hash": "aaa"}, {"hash": "ccc"}]}\n' >"$tmp/c.json"

	same "the result digest ignores group order" "$(result_digest "$tmp/a.json")" "$(result_digest "$tmp/b.json")"
	differs "the result digest changes with a group" "$(result_digest "$tmp/a.json")" "$(result_digest "$tmp/c.json")"

	fixture="$tmp/runs/fixture@12345678"
	mkdir -p "$fixture"

	write_meta "$fixture/w1.meta" 1 600 900 "1000 MiB" aaaa
	write_meta "$fixture/w12.meta" 12 40 340 "3000 MiB" aaaa
	write_meta "$fixture/w4.meta" 4 150 450 "1800 MiB" aaaa
	write_meta "$fixture/w2.meta" 2 300 640 "1400 MiB" aaaa

	got="$(collect_table "$fixture")"

	same "the table has one row per recorded run" "$(grep -c '^| [0-9]' <<<"$got")" 4
	exits_with 0 "a row carries workers, exit, stage and total seconds, peak memory, load and digest" \
		grep -q '^| 1 | 0 | 600 | 900 | 1000 MiB | 11 | aaaa |$' <<<"$got"
	same "rows are ordered by worker count, not by file name" \
		"$(grep '^| [0-9]' <<<"$got" | cut -d '|' -f2 | tr -d ' ' | paste -sd, -)" "1,2,4,12"
	exits_with 0 "equal digests read as identical" table_says "result across 4 runs: identical"

	write_meta "$fixture/w12.meta" 12 40 340 "3000 MiB" bbbb
	exits_with 0 "one differing digest reads as DIFFERENT" table_says "result across 4 runs: DIFFERENT"

	write_meta "$fixture/w12.meta" 12 40 340 "3000 MiB" ""
	exits_with 0 "a run without a result digest reads as INCOMPLETE" table_says "INCOMPLETE"

	exits_with 1 "a directory without runs says so and exits 1" collect_table "$tmp/runs/empty"

	rm -rf "$tmp" "$tmp_help"
	SELF_TEST_TMP=""

	if ((failures == 0)); then
		echo "corpus-scale self-test passed ($checks checks)"
	else
		echo "corpus-scale self-test FAILED ($failures of $checks checks)" >&2
		exit 1
	fi
}

# usage_error prints the usage and one line naming what is missing.
usage_error() {
	usage_line
	echo "$SCRIPT_NAME: $*" >&2
	exit 2
}

mode="${1:-}"

if [[ $# -gt 0 ]]; then
	shift
fi

case "$mode" in
fetch | collect)
	[[ $# -ge 2 ]] || usage_error "$mode needs <owner/repo> <sha>"
	"cmd_$mode" "$@"
	;;
run)
	[[ $# -ge 3 ]] || usage_error "run needs <owner/repo> <sha> <workers>"
	cmd_run "$@"
	;;
sweep)
	[[ $# -ge 2 ]] || usage_error "sweep needs <owner/repo> <sha>"
	cmd_sweep "$@"
	;;
--self-test)
	self_test
	;;
-h | --help)
	help_text
	;;
*)
	usage_error "unknown argument or missing arguments: $*"
	;;
esac
