#!/usr/bin/env bash
# Open Graph image of the website (plan A30a).
#
# website/public/og/home.png is the social preview card: a 1200x630 capture of
# the top of the built landing page. The stamp file website/og-image.sha256
# records a SHA-256 over the sources whose text and styles the capture shows; an
# edit to any of them without a regen fails --check, so the card cannot go
# stale unnoticed again (it said "7 output formats" for two months after the
# eighth format shipped).
#
# Modes:
#   --check (default)  verify the stamp against the current sources (hermetic:
#                      two tracked files and sha256sum, no browser)
#   --regen            rebuild the site, recapture, restamp (local-only: needs
#                      pnpm with website/node_modules installed, GNU sed, magick
#                      and chromium, e.g.
#                      `nix shell nixpkgs#chromium nixpkgs#imagemagick -c bash scripts/og-image.sh --regen`)
#   --self-test        prove --check passes on a matching stamp, fails on an
#                      edited, a missing source and a missing stamp, and passes
#                      after a restamp (hermetic, no browser)
#
# The capture opens a COPY of the build output through file://, never a local
# server: the copy's root-absolute asset links are made relative, and
# --disable-web-security lifts the cross-origin rule that would otherwise block
# the brand fonts on a file:// page.
#
# Exit codes: 0 in order, 1 stale or failed, 2 usage.
set -euo pipefail
cd "$(dirname "$0")/.."

SHOT=website/public/og/home.png
STAMP=website/og-image.sha256
SOURCES=(
	website/src/components/Header.astro
	website/src/components/Logo.astro
	website/src/components/Icon.astro
	website/src/components/HeroSection.astro
	website/src/layouts/LandingLayout.astro
	website/src/data/config.ts
	website/src/data/hero-code.ts
	website/src/styles/global.css
)
WIDTH=1200
HEIGHT=630
# Scratch directories kept in globals: the EXIT traps run after the
# functions that create them have returned.
REGEN_TMP=""
SELF_TEST_ROOT=""

die() {
	echo "OG IMAGE STALE: $*" >&2
	exit 1
}

help_text() {
	sed -n '2,/^set -euo pipefail$/p' "$0" | sed -e '$d' -e 's/^# \{0,1\}//'
}

usage() {
	echo "usage: $0 [--check|--regen|--self-test] (try --help)" >&2
	exit 2
}

# sources_hash ROOT: one SHA-256 over the sources' contents, in list order. A
# source that does not exist takes the text MISSING plus its name.
sources_hash() {
	local root="$1" file
	{
		for file in "${SOURCES[@]}"; do
			if [ -f "$root/$file" ]; then
				cat "$root/$file"
			else
				echo "MISSING $file"
			fi
		done
	} | sha256sum | cut -d' ' -f1
}

# check ROOT: the stamp must name the hash of ROOT's sources.
check() {
	local root="$1" expected actual
	[ -f "$root/$STAMP" ] || die "$STAMP is missing (regenerate: nix shell nixpkgs#chromium nixpkgs#imagemagick -c bash scripts/og-image.sh --regen)"
	[ -f "$root/$SHOT" ] || die "$SHOT is missing (regenerate: nix shell nixpkgs#chromium nixpkgs#imagemagick -c bash scripts/og-image.sh --regen)"
	expected=$(awk '/^[0-9a-f]{64}/ { print $1; exit }' "$root/$STAMP")
	[ -n "$expected" ] || die "$STAMP has no sha256 line"
	actual=$(sources_hash "$root")
	[ "$actual" = "$expected" ] || die "a source behind $SHOT changed (sha $actual, stamp $expected): an edit to the header, logo, icon, hero, layout, site config, hero code or global stylesheet is not in the picture yet.
     Look at the landing page's top 630 pixels; if the change is visible, regenerate:
       nix shell nixpkgs#chromium nixpkgs#imagemagick -c bash scripts/og-image.sh --regen
     then commit the image and $STAMP with the change."
}

# restamp ROOT: write the current sources hash into ROOT's stamp.
restamp() {
	local root="$1"
	echo "$(sources_hash "$root")  (sha256 over the sources listed in scripts/og-image.sh)" > "$root/$STAMP"
}

regen() {
	local chromium_bin="$1" size
	command -v pnpm >/dev/null || die "pnpm is not on PATH"
	command -v magick >/dev/null || die "magick is not on PATH (run via nix shell nixpkgs#imagemagick)"
	command -v chromium >/dev/null || chromium_bin=""
	[ -n "$chromium_bin" ] || die "chromium is not on PATH (run via: nix shell nixpkgs#chromium -c bash $0 --regen)"
	[ -d website/node_modules ] || die "website/node_modules is missing (run: pnpm install --frozen-lockfile, in website/)"
	(cd website && pnpm build > /dev/null)
	REGEN_TMP="$(mktemp -d)"
	trap 'rm -rf "$REGEN_TMP"' EXIT
	cp -r website/dist/. "$REGEN_TMP/"
	sed -i -E 's#="/#="#g; s#url\(/#url(#g' "$REGEN_TMP/index.html"
	"$chromium_bin" --headless --disable-gpu --no-sandbox --hide-scrollbars \
		--disable-web-security --allow-file-access-from-files \
		--force-prefers-reduced-motion \
		--screenshot="$PWD/$SHOT" --window-size="${WIDTH},${HEIGHT}" \
		"file://$REGEN_TMP/index.html" > /dev/null 2>&1
	size=$(magick identify -format '%wx%h' "$SHOT")
	[ "$size" = "${WIDTH}x${HEIGHT}" ] || die "the capture is $size, expected ${WIDTH}x${HEIGHT}"
	restamp .
	echo "captured $SHOT at ${WIDTH}x${HEIGHT} and stamped $STAMP"
}

self_test() {
	local root checks=0 failures=0 file rc
	root="$(mktemp -d)"
	SELF_TEST_ROOT="$root"
	trap 'rm -rf "$SELF_TEST_ROOT"' EXIT
	for file in "${SOURCES[@]}"; do
		mkdir -p "$root/$(dirname "$file")"
		echo "source $file" > "$root/$file"
	done
	mkdir -p "$root/$(dirname "$SHOT")"
	: > "$root/$SHOT"
	restamp "$root"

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
	# must_fail NAME: check must exit 1 on ROOT as it stands now.
	must_fail() {
		local name="$1"
		rc=0
		(check "$root") > /dev/null 2>&1 || rc=$?
		note "$name" "$((rc == 1))"
	}

	rc=0
	(check "$root") > /dev/null 2>&1 || rc=$?
	note "a matching stamp passes" "$((rc == 0))"

	echo "one more line" >> "$root/website/src/components/HeroSection.astro"
	must_fail "an edited source fails"
	restamp "$root"
	rc=0
	(check "$root") > /dev/null 2>&1 || rc=$?
	note "a restamp passes" "$((rc == 0))"

	mv "$root/website/src/data/config.ts" "$root/config.ts.aside"
	must_fail "a missing source fails"
	mv "$root/config.ts.aside" "$root/website/src/data/config.ts"

	mv "$root/$STAMP" "$root/stamp.aside"
	must_fail "a missing stamp fails"
	mv "$root/stamp.aside" "$root/$STAMP"

	rc=0
	bash "$0" --no-such-mode > /dev/null 2>&1 || rc=$?
	note "an unknown mode is a usage error" "$((rc == 2))"

	if ((failures > 0)); then
		echo "og-image self-test FAILED ($failures of $checks checks)" >&2
		exit 1
	fi
	echo "og-image self-test passed ($checks checks)"
}

case "${1:---check}" in
--check) check . ;;
--regen) regen "$(command -v chromium || true)" ;;
--self-test) self_test ;;
-h | --help) help_text ;;
*) usage ;;
esac
