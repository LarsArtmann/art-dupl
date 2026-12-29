package errors

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

const testValue = "value"

// assertUnwrapsToCause asserts that err unwraps to the expected cause.
func assertUnwrapsToCause(t *testing.T, err, cause error, msg string) {
	t.Helper()

	if !errors.Is(err, cause) {
		t.Error(msg)
	}
}

func TestMarshalError(t *testing.T) {
	t.Run("typed json error becomes json.unsupported_type", func(t *testing.T) {
		cause := &json.UnmarshalTypeError{Value: "string", Type: reflect.TypeFor[int]()}

		result := HandleMarshalingError("marshal", "test data", cause)
		if result == nil {
			t.Fatal("Should return error")
		}

		if code := errorfamily.Code(result); code != "json.unsupported_type" {
			t.Errorf("Code should be json.unsupported_type, got %q", code)
		}

		if family := errorfamily.Classify(result); family != errorfamily.Corruption {
			t.Errorf("Family should be Corruption, got %v", family)
		}

		if !errors.Is(result, ErrUnsupportedType) {
			t.Error("Should match ErrUnsupportedType")
		}

		assertUnwrapsToCause(t, result, cause, "Should unwrap to cause")

		msg := result.Error()
		if msg == "" {
			t.Error("Error message should not be empty")
		}

		for _, want := range []string{
			"[corruption:json.unsupported_type]",
			"unsupported type: marshal test data",
			cause.Error(),
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("Error message %q should contain %q", msg, want)
			}
		}
	})

	t.Run("unmarshal failure becomes json.unmarshal", func(t *testing.T) {
		cause := errors.New("json syntax error")

		result := HandleMarshalingError("unmarshal", "test data", cause)
		if result == nil {
			t.Fatal("Should return error")
		}

		if code := errorfamily.Code(result); code != "json.unmarshal" {
			t.Errorf("Code should be json.unmarshal, got %q", code)
		}

		if family := errorfamily.Classify(result); family != errorfamily.Corruption {
			t.Errorf("Family should be Corruption, got %v", family)
		}

		assertUnwrapsToCause(t, result, cause, "Should unwrap to cause")
	})

	t.Run("marshal failure becomes json.marshal", func(t *testing.T) {
		cause := errors.New("generic json error")

		result := HandleMarshalingError("marshal", "test data", cause)
		if result == nil {
			t.Fatal("Should return error")
		}

		if code := errorfamily.Code(result); code != "json.marshal" {
			t.Errorf("Code should be json.marshal, got %q", code)
		}

		if family := errorfamily.Classify(result); family != errorfamily.Orchestration {
			t.Errorf("Family should be Orchestration, got %v", family)
		}

		assertUnwrapsToCause(t, result, cause, "Should unwrap to cause")
	})
}

func TestHandleMarshalingError(t *testing.T) {
	t.Run("nil error returns nil", func(t *testing.T) {
		result := HandleMarshalingError("marshal", "test", nil)
		if result != nil {
			t.Error("Should return nil for nil error")
		}
	})

	t.Run("handles unsupported value", func(t *testing.T) {
		err := errors.New("json: unsupported value")

		result := HandleMarshalingError("marshal", "test", err)
		if result == nil {
			t.Fatal("Should return error")
		}

		if code := errorfamily.Code(result); code != "json.marshal" {
			t.Errorf("Code should be json.marshal, got %q", code)
		}

		if family := errorfamily.Classify(result); family != errorfamily.Orchestration {
			t.Errorf("Family should be Orchestration, got %v", family)
		}
	})

	tests := []struct {
		name string
		err  string
	}{
		{"unsupported type", "json: unsupported type"},
		{"invalid UTF-8", "json: invalid UTF-8"},
		{"generic error", "generic json error"},
	}
	for _, tt := range tests {
		t.Run("handles "+tt.name, func(t *testing.T) {
			err := errors.New(tt.err)

			result := HandleMarshalingError("marshal", "test", err)
			if result == nil {
				t.Fatal("Should return error")
			}
		})
	}
}

func TestSafeMarshal(t *testing.T) {
	t.Run("successful marshal", func(t *testing.T) {
		data := map[string]string{"key": testValue}

		result, err := SafeMarshal(data, "test data")
		if err != nil {
			t.Errorf("Should not error: %v", err)
		}

		if len(result) == 0 {
			t.Error("Should return data")
		}
	})

	t.Run("marshal error", func(t *testing.T) {
		// Channel cannot be marshaled
		data := make(chan int)

		_, err := SafeMarshal(data, "test data")
		if err == nil {
			t.Error("Should error for unmarshalable data")
		}
	})
}

func TestSafeMarshalNilSafe(t *testing.T) {
	t.Run("successful marshal", func(t *testing.T) {
		data := map[string]string{"key": testValue}

		result, err := SafeMarshalNilSafe(data, "nil error")
		if err != nil {
			t.Errorf("Should not error: %v", err)
		}

		if len(result) == 0 {
			t.Error("Should return data")
		}
	})

	t.Run("nil input", func(t *testing.T) {
		_, err := SafeMarshalNilSafe(nil, "input is nil")
		if err == nil {
			t.Error("Should error for nil input")
		}

		if code := errorfamily.Code(err); code != "json.nil_value" {
			t.Errorf("Code should be json.nil_value, got %q", code)
		}

		if family := errorfamily.Classify(err); family != errorfamily.Rejection {
			t.Errorf("Family should be Rejection, got %v", family)
		}
	})

	t.Run("marshal error", func(t *testing.T) {
		data := make(chan int)

		_, err := SafeMarshalNilSafe(data, "nil error")
		if err == nil {
			t.Error("Should error for unmarshalable data")
		}
	})
}

func TestSafeMarshalIndent(t *testing.T) {
	t.Run("successful indent marshal", func(t *testing.T) {
		data := map[string]string{"key": "value"}

		result, err := SafeMarshalIndent(data, "", "  ", "test data")
		if err != nil {
			t.Errorf("Should not error: %v", err)
		}

		if len(result) == 0 {
			t.Error("Should return data")
		}
		// Check it's indented
		if string(result)[0] != '{' {
			t.Error("Should start with brace")
		}
	})

	t.Run("indent marshal error", func(t *testing.T) {
		data := make(chan int)

		_, err := SafeMarshalIndent(data, "", "  ", "test data")
		if err == nil {
			t.Error("Should error for unmarshalable data")
		}
	})
}

func TestSafeMarshalIndentNilSafe(t *testing.T) {
	t.Run("successful indent marshal", func(t *testing.T) {
		data := map[string]string{"key": "value"}

		result, err := SafeMarshalIndentNilSafe(data, "", "  ", "nil error")
		if err != nil {
			t.Errorf("Should not error: %v", err)
		}

		if len(result) == 0 {
			t.Error("Should return data")
		}
	})

	t.Run("nil input", func(t *testing.T) {
		_, err := SafeMarshalIndentNilSafe(nil, "", "  ", "input is nil")
		if err == nil {
			t.Error("Should error for nil input")
		}
	})

	t.Run("indent marshal error", func(t *testing.T) {
		data := make(chan int)

		_, err := SafeMarshalIndentNilSafe(data, "", "  ", "nil error")
		if err == nil {
			t.Error("Should error for unmarshalable data")
		}
	})
}

func TestSafeUnmarshal(t *testing.T) {
	t.Run("successful unmarshal", func(t *testing.T) {
		data := []byte(`{"key":"value"}`)

		var result map[string]string

		err := SafeUnmarshal(data, &result, "test data")
		if err != nil {
			t.Errorf("Should not error: %v", err)
		}

		if result["key"] != "value" {
			t.Error("Should unmarshal correctly")
		}
	})

	t.Run("unmarshal error", func(t *testing.T) {
		data := []byte(`{invalid json`)

		var result map[string]string

		err := SafeUnmarshal(data, &result, "test data")
		if err == nil {
			t.Error("Should error for invalid JSON")
		}

		if code := errorfamily.Code(err); code != "json.unmarshal" {
			t.Errorf("Code should be json.unmarshal, got %q", code)
		}

		if family := errorfamily.Classify(err); family != errorfamily.Corruption {
			t.Errorf("Family should be Corruption, got %v", family)
		}
	})
}
