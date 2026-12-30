package errors

import (
	"errors"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestAnnotateNilError(t *testing.T) {
	if err := Annotate(nil, errorfamily.Rejection, "usage.threshold", "context"); err != nil {
		t.Errorf("Annotate(nil, ...) = %v, want nil", err)
	}

	if err := Annotatef(nil, errorfamily.Rejection, "usage.threshold", "context %d", 1); err != nil {
		t.Errorf("Annotatef(nil, ...) = %v, want nil", err)
	}
}

func TestAnnotate(t *testing.T) {
	tests := []struct {
		name       string
		cause      error
		fallback   errorfamily.Family
		code       string
		message    string
		wantFamily errorfamily.Family
		wantCode   string
		wantCoded  bool   // the result is itself a *errorfamily.Error
		wantText   string // the exact Error() text
	}{
		{
			name:       "coded cause keeps family and code with one prefix",
			cause:      errorfamily.NewRejection("usage.threshold", "must be at least 1"),
			fallback:   errorfamily.Infrastructure,
			code:       "internal.annotation",
			message:    "loading clones failed",
			wantFamily: errorfamily.Rejection,
			wantCode:   "usage.threshold",
			wantCoded:  false,
			wantText:   "loading clones failed: [rejection:usage.threshold] must be at least 1",
		},
		{
			name:       "uncoded cause gets fallback family and code",
			cause:      errors.New("boom"),
			fallback:   errorfamily.Infrastructure,
			code:       "cache.read",
			message:    "reading the cache failed",
			wantFamily: errorfamily.Infrastructure,
			wantCode:   "cache.read",
			wantCoded:  true,
			wantText:   "[infrastructure:cache.read] reading the cache failed: boom",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Annotate(tc.cause, tc.fallback, tc.code, tc.message)
			if result == nil {
				t.Fatal("Annotate returned nil for a non-nil cause")
			}

			if got := errorfamily.Classify(result); got != tc.wantFamily {
				t.Errorf("family = %s, want %s", got, tc.wantFamily)
			}

			if got := errorfamily.Code(result); got != tc.wantCode {
				t.Errorf("code = %q, want %q", got, tc.wantCode)
			}

			if got := result.Error(); got != tc.wantText {
				t.Errorf("Error() = %q, want %q", got, tc.wantText)
			}

			if got := strings.Count(result.Error(), "["); got != 1 {
				t.Errorf("Error() carries %d code prefixes, want exactly 1", got)
			}

			if tc.wantCoded {
				assertCodedFallback(t, result, tc.message, tc.cause)
			} else {
				assertPlainWrapper(t, result)
			}

			if !errors.Is(result, tc.cause) {
				t.Errorf("errors.Is(result, cause) = false, want true")
			}
		})
	}
}

// assertPlainWrapper asserts that result is not itself a coded error: every
// coded node renders its "[family:code]" prefix first, a plain context wrapper
// starts with its own message instead.
func assertPlainWrapper(t *testing.T, result error) {
	t.Helper()

	if strings.HasPrefix(result.Error(), "[") {
		t.Errorf("Error() = %q, want no code prefix of its own", result.Error())
	}
}

// assertCodedFallback asserts that result is itself a coded error carrying
// message as its own message and cause as its direct cause, as the uncoded
// fallback path of Annotate builds it.
func assertCodedFallback(t *testing.T, result error, message string, cause error) {
	t.Helper()

	coded, ok := errors.AsType[*errorfamily.Error](result)
	if !ok {
		t.Fatal("fallback result is not a coded error")
	}

	if got := coded.Message(); got != message {
		t.Errorf("message = %q, want %q", got, message)
	}

	if got := coded.Cause(); !errors.Is(got, cause) {
		t.Errorf("cause = %v, want %v", got, cause)
	}
}

func TestAnnotateCodedCauseCarriesCodeOnce(t *testing.T) {
	stdlibSentinel := errors.New("disk on fire")
	codedSentinel := errorfamily.NewRejection("usage.threshold", "must be at least 1")
	cause := codedSentinel.WithCause(stdlibSentinel)

	result := Annotate(cause, errorfamily.Infrastructure, "internal.annotation", "loading clones failed")
	if result == nil {
		t.Fatal("Annotate returned nil for a non-nil cause")
	}

	if !errors.Is(result, codedSentinel) {
		t.Errorf("errors.Is(result, codedSentinel) = false, want true")
	}

	if !errors.Is(result, stdlibSentinel) {
		t.Errorf("errors.Is(result, stdlibSentinel) = false, want true")
	}

	if got := errorfamily.Code(result); got != "usage.threshold" {
		t.Errorf("code = %q, want %q", got, "usage.threshold")
	}

	if got := errorfamily.Classify(result); got != errorfamily.Rejection {
		t.Errorf("family = %s, want %s", got, errorfamily.Rejection)
	}

	found, ok := errors.AsType[codedClassified](result)
	if !ok {
		t.Fatal("result tree does not satisfy codedClassified")
	}

	if got := found.ErrorCode(); got != "usage.threshold" {
		t.Errorf("codedClassified.ErrorCode() = %q, want %q", got, "usage.threshold")
	}

	if got := found.ErrorFamily(); got != errorfamily.Rejection {
		t.Errorf("codedClassified.ErrorFamily() = %s, want %s", got, errorfamily.Rejection)
	}

	want := "loading clones failed: " + cause.Error()
	if result.Error() != want {
		t.Errorf("Error() = %q, want %q", result.Error(), want)
	}

	if got := strings.Count(result.Error(), "["); got != 1 {
		t.Errorf("Error() carries %d code prefixes, want exactly 1", got)
	}
}

func TestAnnotatef(t *testing.T) {
	cause := errors.New("boom")

	result := Annotatef(cause, errorfamily.Infrastructure, "cache.read", "reading cache file %q", "clones.bin")
	if result == nil {
		t.Fatal("Annotatef returned nil for a non-nil cause")
	}

	if got := errorfamily.Classify(result); got != errorfamily.Infrastructure {
		t.Errorf("family = %s, want %s", got, errorfamily.Infrastructure)
	}

	if got := errorfamily.Code(result); got != "cache.read" {
		t.Errorf("code = %q, want %q", got, "cache.read")
	}

	want := `[infrastructure:cache.read] reading cache file "clones.bin": boom`
	if result.Error() != want {
		t.Errorf("Error() = %q, want %q", result.Error(), want)
	}

	if !errors.Is(result, cause) {
		t.Errorf("errors.Is(result, cause) = false, want true")
	}
}

func TestDetailKeepsSentinelIdentity(t *testing.T) {
	sentinel := errorfamily.NewRejection("usage.threshold", "must be at least 1")
	cause := errors.New("threshold violated")

	tests := []struct {
		name  string
		build func() error
	}{
		{"Detail", func() error { return Detail(sentinel, "got 0") }},
		{"Detailf", func() error { return Detailf(sentinel, "got %d", 0) }},
		{"DetailCause", func() error { return DetailCause(sentinel, cause, "got 0") }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.build()
			if result == nil {
				t.Fatal("detail helper returned nil for a coded sentinel")
			}

			if got := errorfamily.Classify(result); got != errorfamily.Rejection {
				t.Errorf("family = %s, want %s", got, errorfamily.Rejection)
			}

			if got := errorfamily.Code(result); got != "usage.threshold" {
				t.Errorf("code = %q, want %q", got, "usage.threshold")
			}

			found, ok := errors.AsType[*errorfamily.Error](result)
			if !ok {
				t.Fatal("result is not a *errorfamily.Error")
			}

			if got := found.Message(); got != "must be at least 1: got 0" {
				t.Errorf("message = %q, want %q", got, "must be at least 1: got 0")
			}

			if !errors.Is(result, sentinel) {
				t.Errorf("errors.Is(result, sentinel) = false, want true")
			}
		})
	}

	if !errors.Is(DetailCause(sentinel, cause, "got 0"), cause) {
		t.Errorf("errors.Is(DetailCause result, cause) = false, want true")
	}
}

func TestDetailEmptyDetailKeepsSentinelMessage(t *testing.T) {
	sentinel := errorfamily.NewCorruption("cache.deserialize", "damaged cache entry")

	result := Detail(sentinel, "")
	if result == nil {
		t.Fatal("Detail returned nil for a coded sentinel")
	}

	if !errors.Is(result, sentinel) {
		t.Errorf("errors.Is(result, sentinel) = false, want true")
	}

	found, ok := errors.AsType[*errorfamily.Error](result)
	if !ok {
		t.Fatal("result is not a *errorfamily.Error")
	}

	if got := found.Message(); got != "damaged cache entry" {
		t.Errorf("message = %q, want the sentinel message %q", got, "damaged cache entry")
	}
}

func TestDetailUncodedSentinel(t *testing.T) {
	tests := []struct {
		name        string
		sentinel    error
		wantMessage string
	}{
		{
			name:        "stdlib error",
			sentinel:    errors.New("not a coded sentinel"),
			wantMessage: "Detail requires a coded error sentinel (got *errors.errorString)",
		},
		{
			name:        "nil sentinel",
			sentinel:    nil,
			wantMessage: "Detail requires a coded error sentinel (got <nil>)",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Detail(tc.sentinel, "detail")
			if result == nil {
				t.Fatal("Detail returned nil for an uncoded sentinel")
			}

			if got := errorfamily.Classify(result); got != errorfamily.Orchestration {
				t.Errorf("family = %s, want %s", got, errorfamily.Orchestration)
			}

			if got := errorfamily.Code(result); got != CodeUncodedSentinel {
				t.Errorf("code = %q, want %q", got, CodeUncodedSentinel)
			}

			found, ok := errors.AsType[*errorfamily.Error](result)
			if !ok {
				t.Fatal("result is not a *errorfamily.Error")
			}

			if got := found.Message(); got != tc.wantMessage {
				t.Errorf("message = %q, want %q", got, tc.wantMessage)
			}

			if tc.sentinel != nil && !errors.Is(result, tc.sentinel) {
				t.Errorf("errors.Is(result, sentinel) = false, want the sentinel as cause")
			}
		})
	}
}

func TestDetailResultSurvivesAnnotatef(t *testing.T) {
	sentinel := errorfamily.NewRejection("usage.threshold", "must be at least 1")

	result := Annotatef(
		Detail(sentinel, "got 0"),
		errorfamily.Infrastructure,
		"internal.annotation",
		"loading clones failed",
	)
	if result == nil {
		t.Fatal("Annotatef returned nil for a non-nil cause")
	}

	if !errors.Is(result, sentinel) {
		t.Errorf("errors.Is(result, sentinel) = false, want true")
	}

	if got := errorfamily.Classify(result); got != errorfamily.Rejection {
		t.Errorf("family = %s, want %s", got, errorfamily.Rejection)
	}

	if got := errorfamily.Code(result); got != "usage.threshold" {
		t.Errorf("code = %q, want %q", got, "usage.threshold")
	}
}
