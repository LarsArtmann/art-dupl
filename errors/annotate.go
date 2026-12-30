// Package errors keeps coded errors of github.com/larsartmann/go-error-family
// carrying every error of this project. This package adds context annotations
// that keep the coded cause's family and code (Annotate, Annotatef), detail
// instances of a coded sentinel (Detail, Detailf, DetailCause), and the JSON
// marshal helpers.
package errors

import (
	"errors"
	"fmt"

	errorfamily "github.com/larsartmann/go-error-family"
)

// CodeUncodedSentinel is the code used by Detail, Detailf and DetailCause when
// the given sentinel is not a coded error (not a *errorfamily.Error). It marks
// an internal contract violation: the sentinel carries no family and no code.
const CodeUncodedSentinel = "internal.uncoded_sentinel"

// codedClassified is the interface Annotate searches for: one error value that
// carries both a stable code (errorfamily.Coded) and a behavioral family
// (errorfamily.Classified). *errorfamily.Error satisfies it.
type codedClassified interface {
	errorfamily.Coded
	errorfamily.Classified
}

// Annotate adds context to err without re-classifying it. The fallback family
// and code classify the result only when no value in err's tree implements both
// errorfamily.Coded and errorfamily.Classified (one value must carry both: a
// joined tree could otherwise match the two interfaces on different nodes).
// When one does, its family and code are kept and only the message is replaced.
// The cause stays reachable, so errors.Is(result, err) holds. A nil err returns
// nil.
func Annotate(err error, fallback errorfamily.Family, code, message string) error {
	if err == nil {
		return nil
	}

	found, ok := errors.AsType[codedClassified](err)
	if !ok {
		return errorfamily.New(fallback, code, message).WithCause(err)
	}

	return errorfamily.New(found.ErrorFamily(), found.ErrorCode(), message).WithCause(err)
}

// Annotatef adds formatted context to err without re-classifying it. The
// message is built with fmt.Sprintf(format, args...) and everything else is
// delegated to Annotate. A nil err returns nil.
func Annotatef(err error, fallback errorfamily.Family, code, format string, args ...any) error {
	return Annotate(err, fallback, code, fmt.Sprintf(format, args...))
}

// Detail returns a specific instance of the sentinel's condition with extra
// detail. The result keeps the sentinel's family and code, so
// errors.Is(result, sentinel) holds, and its message is the sentinel's message
// followed by ": " and detail when the detail is not empty. A sentinel that is
// not a *errorfamily.Error (including nil) yields an Orchestration error with
// code CodeUncodedSentinel.
func Detail(sentinel error, detail string) error {
	return DetailCause(sentinel, nil, detail)
}

// Detailf returns a specific instance of the sentinel's condition with
// formatted extra detail. The detail is built with fmt.Sprintf(format, args...)
// and everything else is delegated to Detail.
func Detailf(sentinel error, format string, args ...any) error {
	return Detail(sentinel, fmt.Sprintf(format, args...))
}

// DetailCause returns a specific instance of the sentinel's condition with a
// cause and extra detail. The cause is attached underneath the result, so
// errors.Is finds it, and the message follows the Detail rules. A sentinel that
// is not a *errorfamily.Error (including nil) yields an Orchestration error
// with code CodeUncodedSentinel, with the sentinel as its cause when it is
// non-nil.
func DetailCause(sentinel error, cause error, detail string) error {
	found, ok := errors.AsType[*errorfamily.Error](sentinel)
	if !ok || found == nil {
		return uncodedDetail(sentinel)
	}

	message := found.Message()

	if detail != "" {
		message = message + ": " + detail
	}

	result := errorfamily.New(found.ErrorFamily(), found.ErrorCode(), message)
	if cause != nil {
		result = result.WithCause(cause)
	}

	return result
}

// uncodedDetail builds the Orchestration fallback for a Detail call whose
// sentinel is not a coded *errorfamily.Error. The sentinel becomes the cause
// when it is non-nil.
func uncodedDetail(sentinel error) error {
	message := fmt.Sprintf("Detail requires a coded error sentinel (got %T)", sentinel)
	result := errorfamily.New(errorfamily.Orchestration, CodeUncodedSentinel, message)

	if sentinel != nil {
		result = result.WithCause(sentinel)
	}

	return result
}
