package config

import (
	"encoding/json"

	"github.com/LarsArtmann/art-dupl/domain"
	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	errorfamily "github.com/larsartmann/go-error-family"
)

// Static errors for config validation.
var (
	// ErrInvalidDetectionMethod re-exported from domain for cross-package
	// errors.Is() compatibility.
	ErrInvalidDetectionMethod       = domain.ErrInvalidDetectionMethod
	ErrInvalidType            error = errorfamily.NewRejection("config.invalid_value", "invalid type")

	// ErrInvalidThreshold and ErrThresholdTooLarge are re-exported from domain
	// so that errors.Is() works across config, SDK, and domain boundaries.
	ErrInvalidThreshold  = domain.ErrInvalidThreshold
	ErrThresholdTooLarge = domain.ErrThresholdTooLarge
)

// isValidStringType validates a string type against a set of valid values.
func isValidStringType[T ~string](val T, validValues map[T]bool) bool {
	return validValues[val]
}

// isValidable is a constraint for types with an IsValid() method.
type isValidable interface {
	IsValid() bool
}

// isValidMethod returns a function that calls IsValid() on a value.
// This eliminates duplicate anonymous functions like func(s T) bool { return s.IsValid() }.
func isValidMethod[T isValidable]() func(T) bool {
	return func(v T) bool {
		return v.IsValid()
	}
}

// unmarshalStringType unmarshals JSON into a string type with validation.
func unmarshalStringType[T ~string](
	data []byte,
	isValid func(T) bool,
	defaultVal T,
	typeName string,
) (T, error) {
	var str string

	err := json.Unmarshal(data, &str)
	if err != nil {
		return defaultVal, duplerrors.Annotatef(
			err,
			errorfamily.Rejection,
			"config.parse",
			"unmarshaling %s from data %q (defaultValue=%s)",
			typeName,
			string(data),
			defaultVal,
		)
	}

	typed := T(str)
	if !isValid(typed) {
		return defaultVal, duplerrors.Detailf(ErrInvalidType, "%s (value=%q, defaultVal=%v)", typeName, str, defaultVal)
	}

	return typed, nil
}

// unmarshalStringTypeToPointer unmarshals JSON into a pointer to a string type with validation.
func unmarshalStringTypeToPointer[T ~string](
	data []byte,
	isValid func(T) bool,
	defaultVal T,
	typeName string,
	target *T,
) error {
	val, err := unmarshalStringType(data, isValid, defaultVal, typeName)
	if err != nil {
		return duplerrors.Annotatef(
			err,
			errorfamily.Rejection,
			"config.parse",
			"unmarshal to %s failed (target=%v, defaultVal=%v)",
			typeName,
			target,
			defaultVal,
		)
	}

	*target = val

	return nil
}

// marshalStringType marshals a string type to JSON with validation.
// Invalid values produce an error rather than silently serializing as null,
// so corrupted in-memory state surfaces at the marshaling boundary instead of
// being hidden. Callers that need to omit a zero value must handle that case
// themselves (as FileType.MarshalJSON does for FileTypeAll).
func marshalStringType[T ~string](val T, isValid func(T) bool, typeName string) ([]byte, error) {
	if !isValid(val) {
		return nil, duplerrors.Detailf(ErrInvalidType, "%q is not a valid %s", val, typeName)
	}

	data, err := json.Marshal(string(val))
	if err != nil {
		return nil, duplerrors.Annotatef(
			err,
			errorfamily.Orchestration,
			"json.marshal",
			"failed to marshal %s (val=%v)",
			typeName,
			val,
		)
	}

	return data, nil
}
