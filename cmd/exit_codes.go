package cmd

import (
	"context"
	"errors"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	ExitSuccess       = 0
	ExitGeneralError  = 1
	ExitConfigError   = 2
	ExitInternalError = 3
	ExitInterrupted   = 130
)

// coded is one error tree node that carries both a stable code and a
// behavioral family. *errorfamily.Error satisfies it.
type coded interface {
	errorfamily.Coded
	errorfamily.Classified
}

// ExitCodeForError maps an error to the appropriate process exit code. The
// rules, in order:
//
//  1. A nil error returns ExitSuccess.
//  2. An error matching context.Canceled or context.DeadlineExceeded (via
//     errors.Is) returns ExitInterrupted.
//  3. If any coded node of the whole error tree has family Orchestration,
//     return ExitInternalError.
//  4. Else, if any coded node of the tree is a Rejection whose code starts
//     with "usage." or "config.", return ExitConfigError.
//  5. Else, if the top-level error's own message starts with one of pflag's
//     parser error forms (isFlagParseError), return ExitConfigError: those
//     plain errors are a refused flag or config value. The check reads the
//     message of the top-level error only, so an annotated coded error never
//     matches: such an error's message starts with its own annotation text,
//     not with a parser form (a usage/config coded one is already handled by
//     rule 4).
//  6. Otherwise return ExitGeneralError.
//
// The whole tree is walked: a node first, then its single Unwrap() error
// cause, or every error of its Unwrap() []error slice for joined errors.
func ExitCodeForError(err error) int {
	if err == nil {
		return ExitSuccess
	}

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return ExitInterrupted
	}

	if anyCoded(err, isOrchestration) {
		return ExitInternalError
	}

	if anyCoded(err, isUsageRejection) {
		return ExitConfigError
	}

	if isFlagParseError(err) {
		return ExitConfigError
	}

	return ExitGeneralError
}

// anyCoded reports whether pred holds for any coded node in err's tree. The
// node itself is visited first, then its single cause, or every member of a
// joined tree. Uncoded nodes are visited but never match.
func anyCoded(err error, pred func(family errorfamily.Family, code string) bool) bool {
	if err == nil {
		return false
	}

	if node, ok := err.(coded); ok && pred(node.ErrorFamily(), node.ErrorCode()) {
		return true
	}

	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, child := range joined.Unwrap() {
			if anyCoded(child, pred) {
				return true
			}
		}

		return false
	}

	return anyCoded(errors.Unwrap(err), pred)
}

// flagParseErrorPrefixes holds the message forms of pflag's parser errors,
// which reach us as plain errors without a family or code. Source of truth:
// pflag's failf calls in its flag.go (fang reads the same forms to decide
// whether to print its usage hint).
var flagParseErrorPrefixes = []string{
	"unknown flag:",
	"unknown shorthand flag:",
	"flag needs an argument:",
	"bad flag syntax:",
	"invalid argument",
}

// isFlagParseError reports whether err's own message starts with one of
// pflag's parser error forms. Only the top-level message is inspected, so a
// wrapper that annotates a parse error ("loading x: unknown flag: --a") does
// not match here; such errors are classified by their code instead.
func isFlagParseError(err error) bool {
	message := err.Error()

	for _, prefix := range flagParseErrorPrefixes {
		if strings.HasPrefix(message, prefix) {
			return true
		}
	}

	return false
}

// isOrchestration matches a coded node whose family is Orchestration.
func isOrchestration(family errorfamily.Family, _ string) bool {
	return family == errorfamily.Orchestration
}

// isUsageRejection matches a coded Rejection node whose code targets CLI usage
// or config-file values.
func isUsageRejection(family errorfamily.Family, code string) bool {
	return family == errorfamily.Rejection &&
		(strings.HasPrefix(code, "usage.") || strings.HasPrefix(code, "config."))
}
