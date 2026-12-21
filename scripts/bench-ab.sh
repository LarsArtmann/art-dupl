#!/usr/bin/env bash
# scripts/bench-ab.sh: an interleaved A/B of two art-dupl binaries on one corpus.
#
# Builds the two arms from git refs (or takes two ready binaries), runs them
# in alternating rounds on one corpus, and writes one benchstat file per arm
# with a line per run for every stage of the --timing report, the wall time,
# the allocation count and the peak memory. The rounds interleave the arms
# because two runs taken hours apart compare the machine, not the code
# (docs/benchmarks/README.md).
#
# Every run also writes a JSON sidecar, and the script reports whether all
# runs found the same clone set (a digest of the group hashes). A timing
# difference between arms with different digests is a difference in work,
# not in speed.
#
# Usage:
#   scripts/bench-ab.sh --before-ref <git-ref> --after-ref <git-ref> --corpus <dir> [options]
#   scripts/bench-ab.sh --before-bin <file> --after-bin <file> --corpus <dir> [options]
#   scripts/bench-ab.sh --self-test
#
# Options:
#   --args "<flags>"   art-dupl flags for every run (default "-t 5"; values
#                      with spaces are not supported)
#   --runs N           rounds; each round runs both arms (default 5)
#   --out DIR          output directory (default ~/.cache/art-dupl-ab/<time>)
#   --gap SECONDS      pause between two runs (default 5)
#   --calm-load N      wait until the 1-minute load is below N in three
#                      samples 30 s apart before the first round
#                      (default 0: no wait)
#   --pin CPUS         taskset CPU list for both arms, for example 0-7,16-23
#   --benchstat FILE   the benchstat binary (default: benchstat from PATH;
#                      without it a median table is written instead)
#   --self-test        build the working tree once, use it as both arms on a
#                      tiny corpus, and check the output
#
# A ref named "worktree" builds the working tree as it stands, without a
# detached worktree. The runs start in the output directory, so a flag that
# resolves a path against the working directory (--incremental's cache) is
# shared by both arms.
#
# Output in the output directory: before.txt and after.txt (benchstat format),
# summary.txt, meta.txt, and <arm>-<round>.out, .err, .json, .wall, .load,
# .digest.

set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

usage() {
	sed -n '2,/^set -euo/p' "${BASH_SOURCE[0]}" | sed '$d' | sed 's/^# \{0,1\}//'
}

log() {
	printf '%s %s\n' "$(date '+%F %T')" "$*" >&2
}

die() {
	printf 'error: %s\n' "$*" >&2
	exit 2
}

load1() {
	cut -d' ' -f1 /proc/loadavg
}

wait_for_calm() {
	local calm=0 load
	while ((calm < 3)); do
		load="$(load1)"
		if awk -v load="$load" -v limit="$calm_load" 'BEGIN { exit (load < limit) ? 0 : 1 }'; then
			calm=$((calm + 1))
		else
			calm=0
			log "load1 ${load} is not below ${calm_load}; waiting"
		fi

		if ((calm < 3)); then
			sleep 30
		fi
	done
}

# build_arm builds one arm from a git ref into $out. A failed build keeps its
# worktree, so the build error can be reproduced in place.
build_arm() {
	local arm="$1" ref="$2"
	local source_dir="$out/src-$arm"

	if [[ "$ref" == worktree ]]; then
		(cd "$repo_root" && go build -o "$out/$arm" ./cmd/art-dupl)
		log "$arm: built from the working tree"

		return
	fi

	git -C "$repo_root" worktree add --detach "$source_dir" "$ref" >&2
	if (cd "$source_dir" && go build -o "$out/$arm" ./cmd/art-dupl); then
		git -C "$repo_root" worktree remove "$source_dir" >&2
		log "$arm: built from $(git -C "$repo_root" rev-parse --short "$ref")"
	else
		die "building $arm from $ref failed; the worktree is kept at $source_dir"
	fi
}

# run_arm runs one arm once and writes its raw outputs plus the wall time.
run_arm() {
	local arm="$1" round="$2"
	local stem="$out/$arm-$round"
	local started finished
	local prefix=()

	if [[ -n "$pin" ]]; then
		prefix=(taskset -c "$pin")
	fi

	log "round $round: $arm (load1 $(load1))"
	started="$(date +%s%N)"
	(
		cd "$out"
		# shellcheck disable=SC2086 # the flags are words by contract
		ARTDUPL_NO_PROGRESS=1 "${prefix[@]}" "$out/$arm" $args --timing --json-out "$stem.json" "$corpus" >"$stem.out" 2>"$stem.err"
	) || die "the $arm run of round $round failed; see $stem.err"
	finished="$(date +%s%N)"
	printf '%s\n' "$((finished - started))" >"$stem.wall"
	printf '%s\n' "$(load1)" >"$stem.load"

	if ((gap > 0)); then
		sleep "$gap"
	fi
}

# emit_lines turns one run's timing report into benchstat lines.
emit_lines() {
	local arm="$1" round="$2"
	local stem="$out/$arm-$round"

	awk -v round="$round" -v wall_file="$stem.wall" '
		function to_ns(duration,    rest, token, unit, number, total_ns) {
			rest = duration
			total_ns = 0

			while (match(rest, /[0-9]+(\.[0-9]+)?[a-zµ]+/)) {
				token = substr(rest, RSTART, RLENGTH)
				rest = substr(rest, RSTART + RLENGTH)
				unit = token
				sub(/^[0-9.]+/, "", unit)
				number = token + 0

				if (unit == "h") number *= 3600e9
				else if (unit == "ms") number *= 1e6
				else if (unit == "m") number *= 60e9
				else if (unit == "s") number *= 1e9
				else if (unit == "µs" || unit == "us") number *= 1e3

				total_ns += number
			}

			return total_ns
		}
		# A stage under a millisecond is printed as <1ms and recorded as 1ms.
		/^[[:space:]]+(crawl|parse|serialize|tree-build|type-load|ingest|search|search-wait|print|total)[[:space:]]+[0-9<]/ {
			printf "BenchmarkArtDupl/%s\t%d\t%.0f ns/op\n", $1, round, to_ns($2)
		}
		/^[[:space:]]+allocations: / {
			printf "BenchmarkArtDupl/alloc-objects\t%d\t%d objects/op\n", round, $2
		}
		/^[[:space:]]+peak memory: / {
			bytes = $3 * (($4 == "GiB") ? 1073741824 : 1048576)
			printf "BenchmarkArtDupl/peak-memory\t%d\t%.0f B/op\n", round, bytes
		}
		END {
			getline < wall_file
			printf "BenchmarkArtDupl/wall\t%d\t%d ns/op\n", round, $1
		}
	' "$stem.err" >>"$out/$arm.txt"
}

# digest_of fingerprints the clone set of one run: the number of groups
# followed by a hash of their group hashes. The count keeps an empty result
# from reading as agreement.
digest_of() {
	local json="$1" hashes
	hashes="$(grep -o -E '"hash": *"[0-9a-f]+"' "$json" || true)"
	printf '%s %s\n' "$(printf '%s\n' "$hashes" | grep -c . || true)" "$(printf '%s\n' "$hashes" | sha256sum | cut -c1-16)"
}

# median_table compares the two arms without benchstat: the median per
# benchmark, and the change from before to after.
median_table() {
	awk '
		# median returns the median run of one benchmark for one arm; the
		# table value[arm, name, run] is filled by the read rule below.
		function median(arm, name,    sorted, i, j, swap, n) {
			n = runs[arm, name]

			for (i = 1; i <= n; i++) sorted[i] = value[arm, name, i]

			for (i = 1; i <= n; i++)
				for (j = i + 1; j <= n; j++)
					if (sorted[j] < sorted[i]) {
						swap = sorted[i]
						sorted[i] = sorted[j]
						sorted[j] = swap
					}

			return (n % 2) ? sorted[(n + 1) / 2] : (sorted[n / 2] + sorted[n / 2 + 1]) / 2
		}
		FNR == 1 { arm++ }
		{
			value[arm, $1, ++runs[arm, $1]] = $3
			names[$1] = 1
		}
		END {
			printf "%-34s %16s %16s %9s\n", "benchmark", "before (median)", "after (median)", "change"

			for (name in names) {
				if (runs[2, name] == 0) continue

				before = median(1, name)
				after = median(2, name)
				change = (before > 0) ? sprintf("%+.1f%%", (after - before) * 100 / before) : "n/a"
				printf "%-34s %16.0f %16.0f %9s\n", name, before, after, change
			}
		}
	' "$out/before.txt" "$out/after.txt" | sort
}

# report_digests says whether every run found the same clone set. No group
# in every run is reported as what it is: no evidence.
report_digests() {
	local distinct count digest
	distinct="$(sort -u "$out"/*.digest)"
	read -r count digest <<<"$(printf '%s\n' "$distinct" | head -1)"

	if [[ "$(printf '%s\n' "$distinct" | wc -l)" -ne 1 ]]; then
		log "NOTICE: the runs found different clone sets ($(printf '%s\n' "$distinct" | tr '\n' ';')): a timing difference is then a difference in work"
	elif [[ "$count" -eq 0 ]]; then
		log "NOTICE: every run found no clone group at these flags, so the clone-set check proves nothing; a lower threshold makes it meaningful"
	else
		log "all runs found the same ${count} clone groups (digest ${digest})"
	fi
}

# same_binary_check writes a notice when one binary used as both arms still
# differs by more than a tenth on a stage: the machine is too noisy for the
# run. A notice is printed and never fails the run.
same_binary_check() {
	awk '
		function median(arm, name,    sorted, i, j, swap, n) {
			n = runs[arm, name]

			for (i = 1; i <= n; i++) sorted[i] = value[arm, name, i]

			for (i = 1; i <= n; i++)
				for (j = i + 1; j <= n; j++)
					if (sorted[j] < sorted[i]) {
						swap = sorted[i]
						sorted[i] = sorted[j]
						sorted[j] = swap
					}

			return (n % 2) ? sorted[(n + 1) / 2] : (sorted[n / 2] + sorted[n / 2 + 1]) / 2
		}
		FNR == 1 { arm++ }
		{
			value[arm, $1, ++runs[arm, $1]] = $3
			names[$1] = 1
		}
		END {
			for (name in names) {
				if (runs[2, name] == 0) continue

				before = median(1, name)
				after = median(2, name)

				if (before <= 0) continue

				difference = ((after > before) ? after - before : before - after) / before

				if (difference > 0.1) {
					printf "NOTICE: one binary used as both arms differs by %.0f%% on %s (%.0f against %.0f); the machine is too noisy for this stage\n", difference * 100, name, before, after
				}
			}
		}
	' "$out/before.txt" "$out/after.txt" >"$out/same-binary.txt"

	if [[ -s "$out/same-binary.txt" ]]; then
		log "$(cat "$out/same-binary.txt")"
	fi
}

write_meta() {
	{
		echo "date: $(date '+%F %T')"
		echo "host: $(uname -n), $(nproc) CPUs, load1 $(load1)"
		echo "corpus: $corpus"
		echo "args: $args --timing --json-out <file>"
		echo "runs per arm: $runs, gap ${gap}s, interleaved"
		echo "pin: ${pin:-none}"
		echo "before: $before_source"
		echo "after: $after_source"
		echo "go: $(go version)"
	} >"$out/meta.txt"
}

compare() {
	local round arm

	corpus="$(realpath "$corpus")"

	if [[ -z "$out" ]]; then
		out="${HOME}/.cache/art-dupl-ab/$(date +%Y%m%d-%H%M%S)"
	fi

	mkdir -p "$out"

	if ((calm_load > 0)); then
		log "waiting for a 1-minute load below ${calm_load}"
		wait_for_calm
	fi

	if [[ -n "$before_ref" ]]; then
		build_arm before "$before_ref"
		before_source="$before_ref"
	else
		before_source="$before_bin"
		cp "$before_bin" "$out/before"
	fi

	if [[ -n "$after_ref" && "$after_ref" == "$before_ref" ]]; then
		cp "$out/before" "$out/after"
		after_source="$after_ref"
	elif [[ -n "$after_ref" ]]; then
		build_arm after "$after_ref"
		after_source="$after_ref"
	else
		after_source="$after_bin"
		cp "$after_bin" "$out/after"
	fi

	before_source="${before_source} ($("$out/before" version --short 2>/dev/null || echo unknown))"
	after_source="${after_source} ($("$out/after" version --short 2>/dev/null || echo unknown))"

	write_meta
	: >"$out/before.txt"
	: >"$out/after.txt"

	for ((round = 1; round <= runs; round++)); do
		# Odd rounds run before first, even rounds after first, so a drift
		# of the machine over the session lands on both arms alike.
		if ((round % 2)); then
			run_arm before "$round"
			run_arm after "$round"
		else
			run_arm after "$round"
			run_arm before "$round"
		fi

		for arm in before after; do
			emit_lines "$arm" "$round"
			digest_of "$out/$arm-$round.json" >"$out/$arm-$round.digest"
		done
	done

	if [[ -n "$benchstat_bin" ]]; then
		"$benchstat_bin" "$out/before.txt" "$out/after.txt" >"$out/summary.txt" || die "benchstat failed on $out/before.txt and $out/after.txt"
	else
		median_table >"$out/summary.txt"
	fi

	report_digests

	if [[ "$(realpath "$out/before")" == "$(realpath "$out/after")" ]]; then
		same_binary_check
	fi

	log "benchstat files and summary: $out"
	cat "$out/summary.txt"
}

self_test() {
	local name stage checks=0

	out="${HOME}/.cache/art-dupl-ab/self-test-$(date +%Y%m%d-%H%M%S)"
	corpus="$out/corpus/pkg"
	mkdir -p "$corpus"

	for name in SummaryA SummaryB; do
		cat >"$corpus/${name}.go" <<EOF
package pkg

import "fmt"

func ${name}(values []int) int {
	total := 0
	for _, value := range values {
		if value > 0 {
			total += value
		}
	}
	fmt.Println("total", total)
	return total
}
EOF
	done

	runs=2
	args="-t 3"
	gap=0
	calm_load=0
	pin=""
	before_ref=worktree
	after_ref=worktree

	log "self-test: output in $out"
	compare

	for stage in crawl parse tree-build search total wall alloc-objects; do
		if [[ "$(grep -c -E "^BenchmarkArtDupl/${stage}[[:space:]]" "$out/before.txt")" -eq 0 || "$(grep -c -E "^BenchmarkArtDupl/${stage}[[:space:]]" "$out/after.txt")" -eq 0 ]]; then
			die "self-test: stage ${stage} is missing from an arm file"
		fi

		checks=$((checks + 1))
	done

	if [[ "$(sort -u "$out"/*.digest | wc -l)" -ne 1 ]]; then
		die "self-test: one binary as both arms produced different clone sets"
	fi

	if [[ "$(cut -d' ' -f1 "$out/before-1.digest")" -eq 0 ]]; then
		die "self-test: the fixture corpus produced no clone group, so the clone-set check would prove nothing"
	fi

	if ! grep -q . "$out/summary.txt"; then
		die "self-test: the summary is empty"
	fi

	if [[ "$(grep -c . "$out/before.txt")" -ne "$(grep -c . "$out/after.txt")" ]]; then
		die "self-test: the arm files differ in length"
	fi

	printf 'SELF-TEST OK (%s stages, %s runs)\n' "$checks" "$((runs * 2))"
}

before_ref=""
after_ref=""
before_bin=""
after_bin=""
before_source=""
after_source=""
corpus=""
out=""
runs=5
args="-t 5"
gap=5
calm_load=0
pin=""
benchstat_bin=""

if [[ $# -eq 0 ]]; then
	usage
	exit 2
fi

while [[ $# -gt 0 ]]; do
	case "$1" in
	--before-ref)
		before_ref="$2"
		shift 2
		;;
	--after-ref)
		after_ref="$2"
		shift 2
		;;
	--before-bin)
		before_bin="$2"
		shift 2
		;;
	--after-bin)
		after_bin="$2"
		shift 2
		;;
	--corpus)
		corpus="$2"
		shift 2
		;;
	--args)
		args="$2"
		shift 2
		;;
	--runs)
		runs="$2"
		shift 2
		;;
	--out)
		out="$2"
		shift 2
		;;
	--gap)
		gap="$2"
		shift 2
		;;
	--calm-load)
		calm_load="$2"
		shift 2
		;;
	--pin)
		pin="$2"
		shift 2
		;;
	--benchstat)
		benchstat_bin="$2"
		shift 2
		;;
	--self-test)
		self_test
		exit 0
		;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		printf 'error: unknown argument %s\n\n' "$1" >&2
		usage >&2
		exit 2
		;;
	esac
done

[[ -n "$before_ref" || -n "$before_bin" ]] || die "name the before arm with --before-ref or --before-bin"
[[ -n "$after_ref" || -n "$after_bin" ]] || die "name the after arm with --after-ref or --after-bin"
[[ -z "$before_ref" || -z "$before_bin" ]] || die "name the before arm once, as a ref or as a binary"
[[ -z "$after_ref" || -z "$after_bin" ]] || die "name the after arm once, as a ref or as a binary"
[[ -n "$corpus" && -d "$corpus" ]] || die "name an existing corpus directory with --corpus"
[[ "$runs" =~ ^[1-9][0-9]*$ ]] || die "--runs takes a whole number of at least 1"
[[ "$calm_load" =~ ^[0-9]+([.][0-9]+)?$ ]] || die "--calm-load takes a load average such as 4 or 3.5"

compare
