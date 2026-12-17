# Go toolchain pin and JSON engine: the history behind the rules

> **Point-in-time record.** The rules live in `AGENTS.md` under Build & Test; this file
> keeps the dated narratives that produced them.

Moved here verbatim from the `AGENTS.md` Build & Test blockquote on 2026-12-17 (plan
A12.7): the `GOEXPERIMENT=jsonv2` paragraph with its 2026-09-29 corrections, the JSON
engine conventions as they were first written down, and the Go 1.27.1 patch-pin history
(the flip-flop between `go-version-auto-configure` and `go-mod-normalize`, the upstream
fix, and the 2026-11-29 violation).

## The block as it stood in AGENTS.md

> **`GOEXPERIMENT=jsonv2` is optional since ADR-0024** (the v1 API compiles and emits
> identical bytes with or without it); the flake and the linux/macOS CI lanes still set
> it. The CI **windows** Test lane deliberately runs WITHOUT it (2026-09-19): windows/amd64
> Go 1.27.1 crashes nondeterministically with fatal GC/runtime errors (`found pointer to
> free object`, `missing stackmap`, `fault`) across unrelated test binaries — binary-
> identical runs flip between pass and crash, the codebase has zero unsafe, so the
> experiment is scoped out of that lane until upstream is fixed.
> **2026-09-29 corrections to this paragraph**: (1) in the Go 1.27.1 RELEASE
> toolchain `encoding/json/v2` is importable and the v2 engine ships regardless of
> `GOEXPERIMENT` (verified: `env -u GOEXPERIMENT go doc encoding/json/v2` works), so
> the windows env-var scoping no longer meaningfully gates the engine — the lane's
> env split is historical; the crash class is the real variable. (2) The 2026-09-29
> "windows go/parser rejects the selector-key fixture with `exceeded max nesting
> depth`" incident was MISATTRIBUTED: the failure is interleaved mid-goroutine-dump
> of this same crash class (a corrupted `parser.nestLev` is the plausible mechanism),
> and the identical fixture passed on windows in the healthy e2f42b6e run minutes
> earlier — the fixture-scoped skip was removed. **Lesson: do not trust or
> file upstream failures that appear while the test binary is printing a fatal-error
> stack dump; cross-check a neighboring healthy run for the same commit family
> first.** (3) The jsonutil v1-only invariant was clobbered a THIRD time in commit
> ce716456 (restored in 9a97ec82) — same regression class as 2026-09-23/24; the
> `internal/jsonv2gate` AST gate catches it, keep it green.
> The project uses the v2 JSON ENGINE
> through the stable **v1 API** (`encoding/json`) for all output-wire-format
> paths. **`internal/jsonutil` is v1-only since 2026-09-23** (it briefly
> imported `encoding/json/v2` directly after ADR-0024; the pure v2 package
> REFUSES plain `time.Duration` with "no default representation", which broke
> `config.SaveConfig` for any config carrying a timeout — caught 2026-09-23,
> masked for days by stale `go test` caches). Go 1.27 removed the
> v2 struct-tag grammar (`format:` tags, go.dev/issue/71631), which broke
> `format:nano`. Convention: use `omitzero` (not `omitempty`) on custom
> `MarshalJSON` types. **`format:nano` is obsolete**: v1 defaults already
> marshal `time.Duration` as integer nanoseconds (`FormatDurationAsNano` v1
> default). Wire-format fidelity rules: ALL JSON output goes through
> `internal/jsonutil.MarshalIndent` (no HTML escaping of `<>&`, no trailing
> newline — both v2-era behaviors that v1 defaults would change); scalar
> (numeric/bool) fields on output structs must NOT use `omitempty` (v2 always
> emitted them, v1 would drop zeros). **Remaining direct `encoding/json/v2`
> imports: exactly TWO production files, both deliberate test-support
> (`internal/testutil/assert.go`, `internal/testutil/bdd_runners.go` —
> string-only payloads, pinned in the `jsonv2gate` allowlist as of the
> 2026-10-11 M21 sweep which migrated the enum helpers in
> `config/enum_helpers.go` and `pkg/enum/enum.go` to the v1 API).
> Production v2 usage beyond that allowlist fails the gate — migrate any
> file that must marshal Duration-bearing types to the v1 API** (see
> TODO_LIST fleet-audit entry). After Go toolchain or GOEXPERIMENT churn,
> re-verify with `go test -count=1 ./...` — cached results can predate the
> breakage.
> **Go toolchain: 1.27.1 everywhere (2026-09-23)**: go.mod pins `go 1.27.1`,
> `flake.nix` (`pkgs.go_1_27`) and `.golangci.yml` (`run.go`) match, and the CI
> matrix uses 1.27.1. The patch pin is DELIBERATE: `go get -u` (BuildFlow
> update) raises the go line to the toolchain version while BuildFlow's
> `go-mod-normalize` would rewrite it down to `go 1.27` — an endless flip-flop
> (observed 5x across 2026-09-19/23; BuildFlow's own preflight warns
> `workspace/go-line-flipflop`). **Resolution (2026-10-24 status)**: BOTH
> rewriters are fixed upstream and the `.buildflow.yml` skips were REMOVED —
> `go-version-auto-configure` unskipped 2026-10-07 (gvac v0.2.5) and
> `go-mod-normalize` unskipped 2026-10-14 (BuildFlow plumbing) — both now
> honor `tool_options.go-version-auto-configure.respect_patch_floor` (raise
> on a NEWER toolchain, never rewrite an existing patch pin down). Do NOT
> re-add the skips and do NOT "normalize" the go line by hand; the pin
> survived a live pre-commit-mode run 2026-10-24 (repair = no-op).
> **Violation + restore (2026-12-15)**: commit `14effd2f` (2026-11-29, a
> Crush GLM-5.4 session, one-line-only diff) rewrote the pin down to
> `go 1.27` — against this paragraph and the respect_patch_floor
> disposition; `TestGoModPinsPatchVersion` was red for 16 days until the
> boundary-gate run caught it. Restored to `go 1.27.1` via the test's own
> sed remedy. Lesson: the rewriter policy holds only while sessions obey it —
> the pin TEST is the enforcement, and it only fires when the cmd race suite
> actually runs.
> The pre-2026-09-18 guidance ("do NOT bump to 1.27") is obsolete — Go 1.27.1
> is stable and the bump also eliminates the old gopls `stdversion` false
> positives (`json.Unmarshal requires go1.27 (file is go1.26)`), which were
> pure IDE noise from `GOEXPERIMENT=jsonv2`.
> If gopls fails to load after a shell change, re-enter the devShell (`direnv reload`)
> so the toolchain matches go.mod; `GOTOOLCHAIN=local` + an older local go fails
> hard with `go.mod requires go >= 1.27.1` — `scripts/go-env-doctor.sh`
> diagnoses this with an actionable message.
> **LSP hygiene (2026-09-29)**: stale gopls state after toolchain/GOEXPERIMENT
> churn or daemon commits is fixed by `direnv reload` + an editor LSP restart
> (in agent sessions: restart the gopls client, don't trust pre-reload
> diagnostics). The 4 "bloop" warnings from the 2026-09-28 pass (b.N bench
> loops, unnamed benchmark sizes) are CLOSED; no open gopls findings.
