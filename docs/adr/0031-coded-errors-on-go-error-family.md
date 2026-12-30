# ADR-0031: Coded Errors on go-error-family

**Date:** 2026-12-28
**Status:** Accepted (the owner asked for the strict erraudit contract on 2026-12-28; it
supersedes the "do NOT migrate to go-error-family" posture of 2026-11-24, plan A22a)

## Context

`erraudit lint ./... --max` reported 275 findings on 2026-12-28 (`erraudit` `ca4cf24`):
191 `stdlib_constructor` errors (`errors.New`, `fmt.Errorf`, `errors.Join` in production
code) and 84 `generic_return` warnings. Under `--max` the linter enforces the constructor
policy of the one error library the module graph carries,
`github.com/larsartmann/go-error-family` (v0.12.0, until now an indirect dependency of
go-finding). The 2026-11-24 disposition kept the in-house taxonomy (`errors.DuplError`
with eight `ErrorType` values) and disabled `generic_return`; that made the audit pass
only with a flag and left every failure anonymous: no stable identity beyond a message
string, no behavioral class, no per-condition fix hint.

The fleet (BuildFlow: 1,260 call sites, go-cqrs-lite: 2,015, go-appkit: 145) uses
`errorfamily` constructors directly at the call site with dotted codes.

## Decision

art-dupl uses go-error-family as its only error model. Every error the program creates
is a coded `*errorfamily.Error`: a family, a stable code, a message, and a cause. The
in-house taxonomy is retired. The documented exit codes (0, 1, 2, 3, 130) are preserved
by a policy at the CLI boundary, and every code has a What/Why/Fix template that the CLI
prints as a hint.

## The model

- **Family** is the behavioral class: whose fault, retryable or not, default tone. It is
  decided once, where the failure originates, and never changed by a layer above.
- **Code** is the stable identity of a failure condition, `area.subject` in lowercase
  snake case (for example `usage.threshold`, `baseline.unsupported_version`). `errors.Is`
  matches a coded error by code AND family, so an instance built with a sentinel's code
  satisfies `errors.Is(err, Sentinel)` without wrapping the sentinel value. A code is a
  published contract: renaming one is a breaking change for every `errors.Is` matcher.
- **Cause** is the error underneath, reachable through `Unwrap`.

`Error()` renders as `[family:code] message: cause`.

## Four ways to build an error

Production code uses only these. Each takes `error` and returns `error`; sentinels are
declared with the explicit `error` interface type.

| Need                                                                                       | Write                                                                                                                               |
| ------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------- |
| A package-level sentinel                                                                   | `var ErrFoo error = errorfamily.New<Family>("area.subject", "message")`                                                             |
| A new failure without a cause                                                              | `errorfamily.New<Family>("area.subject", "message")` or `errorfamily.Newf(errorfamily.<Family>, "area.subject", "format", args...)` |
| Context around an error (the old `fmt.Errorf("ctx: %w", err)`)                             | `errors.Annotatef(err, errorfamily.<Fallback>, "area.subject", "ctx", args...)`                                                     |
| A specific instance of a sentinel's condition (the old `fmt.Errorf("%w: detail", ErrFoo)`) | `errors.Detailf(ErrFoo, "detail", args...)`, with a cause `errors.DetailCause(ErrFoo, cause, "detail")`                             |

`errors` is `github.com/LarsArtmann/art-dupl/errors`, the project's error-utility package
(import it as `duplerrors` or `arterrors` where the file also needs the standard
`errors`).

`Annotatef` keeps the classification of a coded cause (its code and family); the
fallback family and the code apply only when the cause is uncoded (an `os`, `context` or
`go/packages` error). The message becomes `ctx: cause`. `Detailf` produces the sentinel's
code and family with the message `sentinel message: detail`.

**Forbidden in production code** (each one is an erraudit `--max` finding): `errors.New`,
`errors.Join`, `fmt.Errorf` even with `%w`, any `.Wrap(` or `.Wrapf(` call including
`errorfamily.Wrap` and `errorfamily.Wrapf`, and the retired taxonomy (`DuplError`,
`ErrorType`, `New*Error`, `Wrap*`, `Is`, `WrapIO`). Several errors that happened together
are reported by annotating the primary one and naming the others in the message, or by
`errorfamily.Compose(errs...)`.

## Family by situation (first match wins)

| Situation                                                                                                                              | Family         | Code area                                                                        | Exit |
| -------------------------------------------------------------------------------------------------------------------------------------- | -------------- | -------------------------------------------------------------------------------- | ---- |
| A flag value, flag combination, SDK option or config-file VALUE is invalid                                                             | Rejection      | `usage.*`, `config.*`                                                            | 2    |
| A path or file the caller named cannot be used (missing, not a regular file, too large, ignored by a pattern)                          | Rejection      | `input.*`                                                                        | 1    |
| A source file cannot be parsed or transformed (Go, templ, snippet, incomplete preloaded AST)                                           | Rejection      | `parse.*`                                                                        | 1    |
| A baseline recorded by another analyzer version is refused                                                                             | Rejection      | `baseline.*`                                                                     | 1    |
| The `check` gate found new clones                                                                                                      | Conflict       | `check.*`                                                                        | 1    |
| An operation was canceled or timed out                                                                                                 | Transient      | `analysis.canceled`, `analysis.timeout`                                          | 130  |
| `go/packages` or `go list` failed; writing or reading a file or directory failed; a dependency failed                                  | Infrastructure | `type_load.*`, `report.*`, `cache.*`, `baseline.*`, `config.read`                | 1    |
| Persisted or received data is damaged (baseline JSON, cache entry, a document that cannot be decoded)                                  | Corruption     | `baseline.parse`, `cache.deserialize`, `json.unmarshal`, `json.unsupported_type` | 1    |
| An invariant of the program broke: an impossible state, an unexpected type, the program's own document cannot be marshaled or rendered | Orchestration  | `internal.*`, `json.marshal`, `analysis.*`, `clone.zero_length`                  | 3    |

Test-support packages (`internal/testutil`, `bdd`) use the `testutil.*` area; the daemon
gate binary uses `daemon_gate.*`; the BuildFlow provider uses `provider.*`.

## Exit codes

`cmd.ExitCodeForError` decides at the CLI boundary; the SDK carries no exit codes.

1. nil: 0.
2. `errors.Is` against `context.Canceled` or `context.DeadlineExceeded`: 130.
3. Any coded error in the chain (joins included) has family Orchestration: 3.
4. Any coded error in the chain is a Rejection whose code starts with `usage.` or
   `config.`: 2.
5. Otherwise 1.

## The CLI boundary

`cmd/error_templates.go` registers one `errorfamily.MessageTemplate` per code on the
DefaultRegistry (the CLI's `init`; the SDK registers nothing, so importing
`pkg/artdupl` has no global side effect). `cmd/art-dupl/main.go` prints the template's
`Fix` line for the root cause's code instead of guessing a hint. Two tests hold the
system together:

- every code in production code has exactly one template, every code is used with one
  family, and the rendered reference equals `docs/ERROR_REFERENCE.md` (golden);
- `internal/errorgate`: no production file calls a stdlib error constructor (the twin of
  `internal/jsonv2gate`, run by the session-start script and the pre-commit hook).

## Consequences

- `erraudit lint ./... --max` exits 0 without a disable flag; `scripts/check-boundary.sh`
  runs it at every task boundary.
- Error text changes from `validation error: msg` to `[rejection:usage.threshold] msg`;
  tests match sentinels with `errors.Is` and codes with `errorfamily.Code`.
- The exit codes 2 and 3 are now derived from family and code, so a wrapped validation
  error keeps exit 2 where the old outermost-type rule could lose it.
- Adding go-error-family to `scripts/daemon-gate` (done 2026-12-30) added one first-party module
  with no dependencies of its own; the binary's fail-open and fail-closed verdicts are unchanged.
