#!/usr/bin/env bash
# corpus-scale.sh: run art-dupl on a pinned corpus with ONE fixed flag set and
# record what a sweep of --type-load-workers values costs.
#
# Usage:
#   scripts/corpus-scale.sh fetch <owner/repo> <sha> [--force]
#   scripts/corpus-scale.sh run <owner/repo> <sha> <workers> [--force]
#   scripts/corpus-scale.sh sweep <owner/repo> <sha> [workers ...]   default: 1 2 4 8
#   scripts/corpus-scale.sh collect <owner/repo> <sha>
#   scripts/corpus-scale.sh --self-test
#   scripts/corpus-scale.sh --help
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
# another commit is refused (exit 3) unless --force is given.
#
# Sweep order is the order on the command line, one run at a time: several
# type checks run concurrently inside ONE run, and two runs at once would
# measure each other. Start a sweep when the machine is quiet; the meta file
# records the load and the free memory at the start of each run.
#
# Exit codes: 0 done, 2 usage error, 3 checkout missing or at another commit,
# 4 a run failed (the binary's exit code is in the meta file).

set -euo pipefail

readonly SCRIPT_NAME="${0##*/}"
readonly CORPUS_ROOT="${CORPUS_ROOT:-$HOME/.cache/art-dupl-corpus}"
readonly CORPUS_URL_TEMPLATE="${CORPUS_URL_TEMPLATE:-https://github.com/%s.git}"
readonly CORPUS_MEM_LIMIT="${CORPUS_MEM_LIMIT:-}"
readonly DEFAULT_SWEEP="1 2 4 8"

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
	echo "       $SCRIPT_NAME sweep <owner/repo> <sha> [workers ...]" >&2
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
	git -C "$1" rev-parse HEAD 2> /dev/null || true
}

# verify_checkout succeeds only when the checkout exists and is at sha.
verify_checkout() {
	local dir="$1" sha="$2" head
	head="$(checkout_head "$dir")"

	if [[ -z "$head" ]]; then
		return 3
	fi

	[[ "$head" == "$sha" ]]
}

cmd_fetch() {
	local repo="$1" sha="$2" force="${3:-}" dir head url

	require_repo_and_sha "$repo" "$sha"
	dir="$(checkout_dir "$repo")"
	url="$(printf "$CORPUS_URL_TEMPLATE" "$repo")"

	if [[ -z "$force" ]] && verify_checkout "$dir" "$sha"; then
		echo "present and verified: $dir"
		echo "  $(git -C "$dir" log -1 --format='%H %cI %s')"
		return 0
	fi

	head="$(checkout_head "$dir")"

	if [[ -n "$head" && -z "$force" ]]; then
		die 3 "the checkout is at $head, not at $sha; pass --force to move it (git switch --detach inside the checkout)"
	fi

	if [[ -n "$force" && -d "$dir" ]]; then
		echo "removing the checkout at $head (--force)"
		trash "$dir"
	fi

	mkdir -p "$dir"

	if [[ -z "$(checkout_head "$dir")" ]]; then
		git init -q "$dir"
		git -C "$dir" remote add origin "$url"
	fi

	git -C "$dir" fetch -q --depth 1 origin "$sha"
	git -C "$dir" switch -q --detach "$sha" 2> /dev/null || git -C "$dir" reset -q --hard "$sha"

	verify_checkout "$dir" "$sha" || die 3 "after the fetch the checkout is at '$(checkout_head "$dir")', not at $sha"

	echo "fetched and verified: $dir"
	echo "  $(git -C "$dir" log -1 --format='%H %cI %s')"
}

# build_binary builds art-dupl from this tree when the cached binary is older
# than any Go source, and prints its path.
build_binary() {
	local bin="$CORPUS_ROOT/bin/art-dupl" root
	root="$(cd "$(dirname "$0")/.." && pwd)"

	mkdir -p "$CORPUS_ROOT/bin"

	if [[ ! -x "$bin" ]] || [[ -n "$(find "$root" -name '*.go' -newer "$bin" -not -path '*/.git/*' -print -quit 2> /dev/null)" ]]; then
		echo "building $bin from $root" >&2
		(cd "$root" && go build -o "$bin" ./cmd/art-dupl)
	fi

	echo "$bin"
}

# mem_available_kib prints the memory available at the moment.
mem_available_kib() {
	awk '/^MemAvailable:/ { print $2 }' /proc/meminfo 2> /dev/null || echo 0
}

load1() {
	cut -d ' ' -f1 /proc/loadavg 2> /dev/null || echo 0
}

# first_match prints the first capture group of the first line matching the
# extended regular expression, or nothing.
first_match() {
	local file="$1" pattern="$2"
	sed -n -E "0,/$pattern/s/.*$pattern.*/\1/p" "$file" 2> /dev/null | head -n 1
}

extract_stage_wall() {
	first_match "$1" "^ *$2 ([^ ]+) wall"
}

extract_peak_mib() {
	first_match "$1" "peak memory: ([0-9]+) MiB"
}

extract_footer() {
	grep -E '^(Found total|Detected) [0-9]+ clone group' "$1" 2> /dev/null | tail -n 1
}

# result_digest digests the sorted group hashes of a --json-out document, so
# two runs can be compared without a diff tool.
result_digest() {
	grep -o '"hash": *"[0-9a-f]*"' "$1" 2> /dev/null | sort | sha256sum | cut -c1-16
}

cmd_run() {
	local repo="$1" sha="$2" workers="$3" force="${4:-}" dir out base bin start end exit_code

	require_repo_and_sha "$repo" "$sha"
	workers_is_valid "$workers" || die 2 "the worker count must be a whole number, got '$workers'"
	verify_checkout "$(checkout_dir "$repo")" "$sha" || die 3 "no checkout of $repo at $sha; run: $SCRIPT_NAME fetch $repo $sha"

	dir="$(checkout_dir "$repo")"
	out="$(runs_dir "$repo" "$sha")"
	base="$out/w$workers"

	if [[ -f "$base.meta" && -z "$force" ]]; then
		echo "already recorded: $base.meta (pass --force to run it again)"
		return 0
	fi

	mkdir -p "$out"
	bin="$(build_binary)"

	start="$(date +%s)"

	echo "run: --type-load-workers $workers on $dir (load $(load1), $(mem_available_kib) KiB available)" >&2

	set +e
	GOMEMLIMIT="$CORPUS_MEM_LIMIT" "$bin" --sort total-tokens --suggest-generics --type-aware --timing \
		--json-out "$base.json" --type-load-workers "$workers" "$dir" > "$base.out" 2> "$base.err"
	exit_code=$?
	set -e

	end="$(date +%s)"

	{
		echo "workers=$workers"
		echo "exit=$exit_code"
		echo "wall_seconds=$((end - start))"
		echo "started=$(date -d "@$start" --iso-8601=seconds 2> /dev/null || echo "$start")"
		echo "binary_version=$("$bin" version --short 2> /dev/null || echo unknown)"
		echo "corpus=$repo"
		echo "corpus_sha=$sha"
		echo "host=$(hostname)"
		echo "load1_start=$("$0" --load1-at-start 2> /dev/null || true)"
		echo "type_load_wall=$(extract_stage_wall "$base.err" type-load)"
		echo "total_wall=$(extract_stage_wall "$base.err" total)"
		echo "peak_memory_mib=$(extract_peak_mib "$base.err")"
		echo "footer=$(extract_footer "$base.out")"
		echo "result_digest=$(result_digest "$base.json")"
	} > "$base.meta"

	echo "exit $exit_code in $((end - start)) s; type-load $(extract_stage_wall "$base.err" type-load), peak $(extract_peak_mib "$base.err") MiB" >&2
	echo "  $(extract_footer "$base.out")"

	[[ "$exit_code" -eq 0 ]] || die 4 "the run exited $exit_code; output kept in $base.out and $base.err"
}

cmd_sweep() {
	local repo="$1" sha="$2" shift_count=2 workers_list=("$DEFAULT_SWEEP") workers

	shift "$shift_count"

	if [[ $# -gt 0 ]]; then
		workers_list=("$@")
	fi

	cmd_fetch "$repo" "$sha"

	for workers in "${workers_list[@]}"; do
		cmd_run "$repo" "$sha" "$workers" "${CORPUS_FORCE:-}"
	done

	cmd_collect "$repo" "$sha"
}

meta_value() {
	sed -n "s/^$2=//p" "$1" 2> /dev/null | head -n 1
}

# format_seconds prints a duration the timing report gives (1h2m3.5s, 628ms,
# <1ms) as whole seconds.
format_seconds() {
	local value="$1" h m s

	value="${value#<}"
	value="${value%<}"

	if [[ "$value" == *ms ]]; then
		echo "0"
		return
	fi

	h="$(sed -n -E 's/^(?:([0-9]+)h)?(?:([0-9]+)m)?([0-9.]+)s$/\1/p' <<< "$value")"
	m="$(sed -n -E 's/^(?:([0-9]+)h)?(?:([0-9]+)m)?([0-9.]+)s$/\2/p' <<< "$value")"
	s="$(sed -n -E 's/^(?:([0-9]+)h)?(?:([0-9]+)m)?([0-9.]+)s$/\3/p' <<< "$value")"

	if [[ -z "$s" ]]; then
		echo "?"
		return
	fi

	echo "$(( ${h:-0} * 3600 + ${m:-0} * 60 + ${s%.*} ))"
}

# collect_table prints one row per recorded run, lowest worker count first,
# and whether every run produced the same result.
collect_table() {
	local out="$1" meta first_digest="" verdict="identical" rows=0

	printf '%s\n' "| workers | exit | type-load | total | peak MiB | load at start | result |" "| ------- | ---- | --------- | ----- | -------- | ------------- | ------ |"

	for meta in $(ls "$out"/w*.meta 2> /dev/null | sort -t w -k 2 -n); do
		local digest
		digest="$(meta_value "$meta" result_digest)"

		if [[ -z "$digest" ]]; then
			verdict="INCOMPLETE (no result digest in $meta)"
		elif [[ -z "$first_digest" ]]; then
			first_digest="$digest"
		elif [[ "$digest" != "$first_digest" ]]; then
			verdict="DIFFERENT"
		fi

		rows=$((rows + 1))
		printf '| %s | %s | %ss | %ss | %s | %s | %s |\n' \
			"$(meta_value "$meta" workers)" \
			"$(meta_value "$meta" exit)" \
			"$(format_seconds "$(meta_value "$meta" type_load_wall)")" \
			"$(format_seconds "$(meta_value "$meta" total_wall)")" \
			"${meta_value_peak:-$(meta_value "$meta" peak_memory_mib)}" \
			"$(meta_value "$meta" load1_start)" \
			"$digest"
	done

	if [[ "$rows" -eq 0 ]]; then
		echo "no recorded runs in $out"
		return 1
	fi

	echo "result across $rows runs: $verdict"
}

cmd_collect() {
	local repo="$1" sha="$2" out meta

	require_repo_and_sha "$repo" "$sha"
	out="$(runs_dir "$repo" "$sha")"
	collect_table "$out"

	for meta in $(ls "$out"/w*.meta 2> /dev/null | sort -t w -k 2 -n); do
		echo "w$(meta_value "$meta" workers): $(meta_value "$meta" footer)"
	done
}

note_result() {
	if [[ "$2" -eq 0 ]]; then
		echo "ok: $1"
	else
		echo "FAILED: $1"
		FAILED=$((FAILED + 1))
	fi
}

expect_exit() {
	local want="$1" shift_count=1 got
	shift "$shift_count"
	got=0
	"$@" > /dev/null 2>&1 || got=$?
	[[ "$got" -eq "$want" ]]
}

self_test() {
	local tmp fixture got

	FAILED=0

	bash "$0" --help > "$tmp_help" 2>&1
	note_result "--help exits 0 and prints the usage" "$?"
	grep -q 'corpus-scale.sh fetch <owner/repo> <sha>' "$tmp_help"
	note_result "--help names every mode" "$?"

	expect_exit 2 bash "$0" --no-such-mode
	note_result "an unknown mode is a usage error (exit 2)" "$?"

	expect_exit 2 bash "$0" fetch owner/repo
	note_result "fetch without a sha is a usage error (exit 2)" "$?"

	expect_exit 2 bash "$0" fetch owner/repo b63bb470f
	note_result "a short sha is refused (exit 2)" "$?"

	expect_exit 2 bash "$0" fetch "not a repo" 0000000000000000000000000000000000000000
	note_result "a malformed repository is refused (exit 2)" "$?"

	sha_is_full b63bb470f5a1c4b2c8f0a6e7d3b2c1a0f9e8d7c6
	note_result "a full lowercase hash is accepted" "$?"

	workers_is_valid 8 && ! workers_is_valid eight && ! workers_is_valid -1
	note_result "the worker count must be a non-negative whole number" "$?"

	tmp="$(mktemp -d)"

	CORPUS_ROOT="$tmp/empty" expect_exit 3 verify_checkout "$tmp/empty/no-checkout" 0000000000000000000000000000000000000000
	note_result "a missing checkout is refused (exit 3)" "$?"

	CORPUS_ROOT="$tmp/empty" checkout_dir kubernetes/kubernetes | grep -q 'empty/kubernetes$'
	note_result "the checkout lives under CORPUS_ROOT, named after the repository" "$?"

	[[ "$(format_seconds 628ms)" == 0 && "$(format_seconds 171ms)" == 0 ]]
	note_result "millisecond durations count as zero whole seconds" "$?"

	[[ "$(format_seconds 2h7m12.887s)" == 7632 && "$(format_seconds 1h3m6.619s)" == 3786 ]]
	note_result "hour-minute-second durations become whole seconds" "$?"

	[[ "$(format_seconds '<1ms')" == 0 && "$(format_seconds nonsense)" == '?' ]]
	note_result "a sub-millisecond and an unreadable duration are told apart" "$?"

	fixture="$tmp/runs/fixture@12345678"
	mkdir -p "$fixture"

	write_meta "$fixture/w1.meta" 1 600 900 1000 aaaa
	write_meta "$fixture/w4.meta" 4 150 450 1800 aaaa
	write_meta "$fixture/w2.meta" 2 300 640 1400 aaaa
	write_meta "$fixture/w8.meta" 8 90 390 2600 aaaa

	got="$(collect_table "$fixture")"
	[[ "$(grep -c '^| [0-9]' <<< "$got")" -eq 4 ]]
	note_result "the table has one row per recorded run" "$?"

	grep -q '^| 1 | 0 | 600s | 900s | 1000 | 11 | aaaa |$' <<< "$got"
	note_result "a row carries workers, exit, stage and total seconds, peak memory, load and digest" "$?"

	[[ "$(grep '^| [0-9]' <<< "$got" | cut -d '|' -f2 | tr -d ' ' | paste -sd, -)" == "1,2,4,8" ]]
	note_result "rows are ordered by worker count, not by file name" "$?"

	grep -q 'result across 4 runs: identical' <<< "$got"
	note_result "equal digests read as identical" "$?"

	write_meta "$fixture/w8.meta" 8 90 390 2600 bbbb
	grep -q 'result across 4 runs: DIFFERENT' "$(collect_table "$fixture")"
	note_result "one differing digest reads as DIFFERENT" "$?"

	write_meta "$fixture/w8.meta" 8 1 390 2600 ""
	grep -q 'INCOMPLETE' "$(collect_table "$fixture")"
	note_result "a run without a result digest reads as INCOMPLETE" "$?"

	trash "$tmp" "$tmp_help" > /dev/null 2>&1

	if [[ "$FAILED" -eq 0 ]]; then
		echo "corpus-scale self-test passed (18 checks)"
	else
		echo "corpus-scale self-test FAILED ($FAILED of 18 checks)" >&2
		exit 1
	fi
}

# write_meta writes a meta file the way cmd_run does, for the self-test.
write_meta() {
	local file="$1" workers="$2" type_load="$3" total="$4" peak="$5" digest="$6"
	{
		echo "workers=$workers"
		echo "exit=0"
		echo "type_load_wall=${type_load}s"
		echo "total_wall=${total}s"
		echo "peak_memory_mib=$peak"
		echo "load1_start=11"
		echo "footer=Detected 10 clone groups, 3 shown (7 filtered suppressed)."
		echo "result_digest=$digest"
	} > "$file"
}

tmp_help="$(mktemp)"
trap 'trash "$tmp_help" > /dev/null 2>&1 || true' EXIT

case "${1:-}" in
fetch | run | sweep | collect)
	[[ $# -ge 2 ]] || {
		usage_line
		exit 2
	}
	"cmd_$1" "$@"
	exit $?
	;;
--self-test)
	self_test
	exit $?
	;;
-h | --help)
	help_text
	exit 0
	;;
*)
	if [[ -z "${CORPUS_INNER:-}" && "${1:-}" == "--load1-at-start" ]]; then
		load1
		exit 0
	fi

	usage_line
	echo "$SCRIPT_NAME: unknown argument or missing arguments: $*" >&2
	exit 2
	;;
esac
