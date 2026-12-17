#!/usr/bin/env bash
# CI guard + auto-fixer: verify that disabled linters are not re-enabled in .golangci.yml.
#
# The auto-committer has re-added exhaustruct and tagliatelle to the enable
# list multiple times. This script detects them and, when the file is writable,
# auto-removes them so the fix is immediate. In read-only contexts (Nix sandbox,
# CI containers) it fails the build instead.
#
# Usage: ./scripts/check-disabled-linters.sh [--check] [config-file]
# Exit codes: 0 = pass (or auto-fixed), 1 = disabled linter found and not fixable
#
# --check never rewrites the file: a banned entry is a failure. The pre-commit
# hook uses it, because an auto-fix would repair the working copy while the
# commit lands with the banned entry still staged.

set -euo pipefail

CHECK_ONLY=0
if [ "${1:-}" = "--check" ]; then
	CHECK_ONLY=1
	shift
fi

CONFIG="${1:-.golangci.yml}"

if [ ! -f "$CONFIG" ]; then
	echo "ERROR: $CONFIG not found" >&2
	exit 1
fi

# Disabled linters that must never appear in enable or exclusion sections.
DISABLED_LINTERS="exhaustruct tagliatelle"

FAILED=0

for linter in $DISABLED_LINTERS; do
	# Check for the linter as an enabled entry ("- lintername") or as a settings key ("lintername:")
	# Comments mentioning the name are allowed for documentation purposes.
	# POSIX-portable detection: no \b (BSD grep/sed lack it); the
	# ([[:space:]]|$) anchor keeps "- linter" matching without eating
	# "- linter-variant" names.
	if grep -qE "^[[:space:]]*-[[:space:]]+${linter}([[:space:]]|$)|^[[:space:]]*${linter}:" "$CONFIG"; then
		# Attempt auto-fix: remove the offending line(s) if the file is writable
		# and the caller did not ask for a check.
		if [ "$CHECK_ONLY" -eq 0 ] && [ -w "$CONFIG" ]; then
			# Rewrite via grep -v instead of sed -i: BSD and GNU sed disagree
			# on -i semantics, and in-place edits of freshly written files are
			# unreliable on Windows runners.
			grep -vE "^[[:space:]]*-[[:space:]]+${linter}([[:space:]]|$)|^[[:space:]]*${linter}:" "$CONFIG" >"$CONFIG.tmp" || true
			mv -f "$CONFIG.tmp" "$CONFIG"
			echo "WARN: auto-removed '${linter}' from $CONFIG" >&2
			echo "  This linter is intentionally disabled (see CHANGELOG / AGENTS.md)." >&2
		else
			if [ "$CHECK_ONLY" -eq 1 ]; then
				echo "FAIL: '${linter}' is enabled or configured in $CONFIG (--check, so it was not auto-fixed)" >&2
			else
				echo "FAIL: '${linter}' is enabled or configured in $CONFIG (read-only, cannot auto-fix)" >&2
			fi
			echo "  This linter has been intentionally disabled." >&2
			echo "  Remove it from both the enable list and any settings blocks." >&2
			echo "  (Comments mentioning it are fine — only enable/settings entries trigger this guard.)" >&2
			FAILED=1
		fi
	fi
done

if [ "$FAILED" -eq 0 ]; then
	echo "OK: no disabled linters in $CONFIG"
fi

exit "$FAILED"
