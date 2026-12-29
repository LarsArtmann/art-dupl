package errors

// SafeMarshal provides safe marshaling with consistent error handling.
// This is a generic JSON marshaling utility that handles common error cases
// with descriptive error messages. For type-specific marshaling functions,
// consider using the typed functions in their respective packages.

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/LarsArtmann/art-dupl/internal/jsonutil"
	errorfamily "github.com/larsartmann/go-error-family"
)

// Pre-defined error formats for static error wrapping.
var (
	ErrUnsupportedType error = errorfamily.NewCorruption("json.unsupported_type", "unsupported type")
)

// HandleMarshalingError provides unified JSON marshaling error handling.
// It inspects the concrete encoding/json error types (not their message
// strings, which are unstable) so callers can match ErrUnsupportedType
// via errors.Is.
//
// Marshal-time type incompatibilities (UnsupportedTypeError or
// UnsupportedValueError) and decode-time value/type mismatches
// (UnmarshalTypeError) become Corruption errors with code
// json.unsupported_type, carrying the original error as their cause. Any
// other unmarshal failure becomes a Corruption error with code
// json.unmarshal; any other operation yields an Orchestration error with
// code json.marshal. The detail message is "<operation> <context>".
func HandleMarshalingError(operation, context string, err error) error {
	if err == nil {
		return nil
	}

	if isUnsupportedJSONError(err) {
		return DetailCause(ErrUnsupportedType, err, operation+" "+context)
	}

	if operation == "unmarshal" {
		return Annotate(err, errorfamily.Corruption, "json.unmarshal", operation+" "+context)
	}

	return Annotate(err, errorfamily.Orchestration, "json.marshal", operation+" "+context)
}

// isUnsupportedJSONError reports whether err is one of encoding/json's typed
// complaints about a value or a type it cannot represent.
func isUnsupportedJSONError(err error) bool {
	_, isUnmarshalTypeErr := errors.AsType[*json.UnmarshalTypeError](err)
	_, isUnsupportedTypeErr := errors.AsType[*json.UnsupportedTypeError](err)
	_, isUnsupportedValueErr := errors.AsType[*json.UnsupportedValueError](err)

	return isUnmarshalTypeErr || isUnsupportedTypeErr || isUnsupportedValueErr
}

// marshalJSON marshals v and wraps any error via HandleMarshalingError.
func marshalJSON(v any, context, operation string) ([]byte, error) {
	data, err := jsonutil.Marshal(v)
	if err != nil {
		return nil, HandleMarshalingError(operation, context, err)
	}

	return data, nil
}

// SafeMarshal provides safe marshaling with consistent error handling.
func SafeMarshal(v any, context string) ([]byte, error) {
	return marshalJSON(v, context, "marshal")
}

// SafeMarshalNilSafe provides safe marshaling with nil check.
// Returns a Rejection error with code json.nil_value if the input is nil.
func SafeMarshalNilSafe(v any, nilErrorMessage string) ([]byte, error) {
	if v == nil {
		return nil, errorfamily.NewRejection("json.nil_value", nilErrorMessage)
	}

	return marshalJSON(v, nilErrorMessage, "marshal")
}

// SafeMarshalIndent provides safe indented marshaling with consistent error handling.
func SafeMarshalIndent(v any, prefix, indent, context string) ([]byte, error) {
	data, err := jsonutil.MarshalIndent(v, prefix, indent)
	if err != nil {
		return nil, HandleMarshalingError("marshal indent", fmt.Sprintf("%s (prefix: %q)", context, prefix), err)
	}

	return data, nil
}

// SafeMarshalIndentNilSafe provides safe indented marshaling with nil check.
// Returns a Rejection error with code json.nil_value if the input is nil.
func SafeMarshalIndentNilSafe(v any, prefix, indent, nilErrorMessage string) ([]byte, error) {
	if v == nil {
		return nil, errorfamily.NewRejection("json.nil_value", nilErrorMessage)
	}

	data, err := jsonutil.MarshalIndent(v, prefix, indent)
	if err != nil {
		return nil, HandleMarshalingError(
			"marshal indent",
			fmt.Sprintf("%s (prefix: %q)", nilErrorMessage, prefix),
			err,
		)
	}

	return data, nil
}

// SafeUnmarshal provides safe unmarshaling with consistent error handling.
func SafeUnmarshal(data []byte, v any, context string) error {
	err := json.Unmarshal(data, v)
	if err != nil {
		return HandleMarshalingError("unmarshal", context, err)
	}

	return nil
}
