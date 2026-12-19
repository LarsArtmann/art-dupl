#!/usr/bin/env bash
# ci-green.sh answers one question for one commit: is every gate workflow
# green on that commit? Gate workflows are all runs for the commit except
# Auto Tag, Deploy Site, Release (case-insensitive) and schedule or
# workflow_dispatch runs; --all keeps everything. Exit codes: 0 all green,
# 1 not green, 2 usage error, unresolvable commit, or no runs.
set -euo pipefail

declare -A reruns

usage() {
  cat <<'EOF'
usage: ci-green.sh [--sha <commit>] [--wait <minutes>] [--retry <n>] [--all] [--help]

Is every gate workflow green on one commit? Gate workflows are all workflow
runs for the commit except Auto Tag, Deploy Site, Release (case-insensitive)
and runs with event schedule or workflow_dispatch; --all keeps everything.

  --sha <commit>    commit to check (default: HEAD)
  --wait <minutes>  poll every 30s until counted runs settle, at most N minutes (default: 0)
  --retry <n>       rerun failed jobs up to n times per workflow on failure or cancel
  --all             include automation workflows
  --help            this usage

Exit codes: 0 all gate workflows green, 1 at least one not green, 2 usage error or no runs.
EOF
}

require_tools() {
  local tool
  for tool in git gh jq; do
    if ! command -v "$tool" >/dev/null 2>&1; then
      echo "ci-green: missing required tool: $tool" >&2
      exit 2
    fi
  done
}

parse_args() {
  sha_arg="HEAD"
  wait_minutes=0
  retry_count=0
  include_all=0
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --sha | --wait | --retry)
        if [[ $# -lt 2 ]]; then
          echo "ci-green: $1 needs a value" >&2
          exit 2
        fi
        case "$1" in
          --sha) sha_arg="$2" ;;
          --wait) wait_minutes="$2" ;;
          --retry) retry_count="$2" ;;
        esac
        shift 2
        ;;
      --all) include_all=1; shift ;;
      --help) usage; exit 0 ;;
      *) echo "ci-green: unknown argument: $1" >&2; usage >&2; exit 2 ;;
    esac
  done
  if [[ ! "$wait_minutes" =~ ^[0-9]+$ || ! "$retry_count" =~ ^[0-9]+$ ]]; then
    echo "ci-green: --wait and --retry need non-negative whole numbers" >&2
    exit 2
  fi
}

resolve_sha() {
  if ! sha="$(git rev-parse --verify --quiet "${sha_arg}^{commit}")"; then
    echo "ci-green: cannot resolve commit: $sha_arg (is it pushed?)" >&2
    exit 2
  fi
  short_sha="${sha:0:8}"
}

filter_runs() {
  jq -c --arg all "$include_all" '
    map(select(($all == "1") or (((.workflowName // "") | ascii_downcase) as $n
      | ($n != "auto tag" and $n != "deploy site" and $n != "release")
      and (.event != "schedule" and .event != "workflow_dispatch"))))
    | group_by(.workflowName)
    | map({name: .[0].workflowName, total: length, run: max_by(.databaseId),
           older: ((map(.databaseId) | sort)[:-1])})
    | sort_by(.name)
  ' <<<"$1"
}

load_counted() {
  local raw
  raw="$(gh run list --commit "$sha" --limit 100 --json databaseId,workflowName,status,conclusion,event,attempt)"
  if [[ -z "$raw" || "$raw" == "[]" ]]; then
    echo "ci-green: commit $short_sha has no workflow runs; is it pushed?" >&2
    exit 2
  fi
  counted="$(filter_runs "$raw")"
  if [[ "$counted" == "[]" ]]; then
    echo "ci-green: commit $short_sha has no gate workflow runs (only automation runs matched)" >&2
    exit 2
  fi
}

settle_runs() {
  local wait_seconds deadline pending reran used name id
  wait_seconds=0
  if [[ "$wait_minutes" -gt 0 ]]; then
    wait_seconds=$((wait_minutes * 60))
  elif [[ "$retry_count" -gt 0 ]]; then
    wait_seconds=3600
  fi
  deadline=$(( $(date +%s) + wait_seconds ))
  while :; do
    load_counted
    pending="$(jq '[.[] | select(.run.status == "queued" or .run.status == "in_progress")] | length' <<<"$counted")"
    reran=0
    if [[ "$pending" -eq 0 && "$retry_count" -gt 0 ]]; then
      while IFS=$'\t' read -r name id; do
        used="${reruns["$name"]:-0}"
        if [[ "$used" -lt "$retry_count" ]]; then
          reruns["$name"]=$((used + 1))
          echo "ci-green: rerunning failed jobs of $name (run $id), rerun $((used + 1)) of $retry_count"
          gh run rerun "$id" --failed
          reran=1
        fi
      done < <(jq -r '.[] | select(.run.conclusion == "failure" or .run.conclusion == "cancelled") | [.name, (.run.databaseId | tostring)] | @tsv' <<<"$counted")
      if [[ "$reran" -eq 1 ]]; then
        pending=1
        sleep 15
      fi
    fi
    if [[ "$pending" -eq 0 || "$(date +%s)" -ge "$deadline" ]]; then
      break
    fi
    sleep 30
  done
}

print_verdicts() {
  local green=0 total row name id status conclusion attempt runs_total older jobs state
  total="$(jq 'length' <<<"$counted")"
  while IFS= read -r row; do
    IFS=$'\t' read -r name id status conclusion attempt runs_total older < <(
      jq -r '[.name, (.run.databaseId | tostring), .run.status, (.run.conclusion // ""), ((.run.attempt // 0) | tostring), (.total | tostring), (.older | map(tostring) | join(", "))] | @tsv' <<<"$row"
    )
    state="$conclusion"
    if [[ -z "$state" ]]; then state="$status"; fi
    if [[ "$conclusion" == "success" ]]; then
      printf 'PASS  %s  run %s  attempt %s\n' "$name" "$id" "$attempt"
      green=$((green + 1))
    else
      jobs="$(gh run view "$id" --json jobs 2>/dev/null | jq -r '[(.jobs // [])[] | select((.conclusion // "") != "success" and (.conclusion // "") != "skipped") | .name] | join(", ")' || true)"
      printf 'FAIL  %s  run %s  %s  (%s)\n' "$name" "$id" "$state" "$jobs"
    fi
    if [[ "$runs_total" -gt 1 ]]; then
      echo "      note: ignoring older run(s) of $name: $older"
    fi
  done < <(jq -c '.[]' <<<"$counted")
  echo "ci-green: $green of $total gate workflows green on $short_sha"
  if [[ "$green" -eq "$total" ]]; then
    exit 0
  fi
  exit 1
}

main() {
  require_tools
  parse_args "$@"
  resolve_sha
  settle_runs
  print_verdicts
}

main "$@"
