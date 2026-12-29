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
//  5. Otherwise return ExitGeneralError.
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
