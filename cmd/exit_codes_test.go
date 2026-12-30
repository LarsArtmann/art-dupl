package cmd

import (
	"context"
	"errors"
	"fmt"
	"testing"

	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	errorfamily "github.com/larsartmann/go-error-family"
)

func TestExitCodeForError(t *testing.T) {
	t.Parallel()

	wrappedCancel := fmt.Errorf("wrapped: %w", context.Canceled)
	wrappedUsage := fmt.Errorf("ctx: %w", errorfamily.NewRejection("usage.threshold", "bad threshold"))
	wrappedConfig := fmt.Errorf("ctx: %w", errorfamily.NewRejection("config.parse", "bad config"))
	wrappedOrchestration := fmt.Errorf("ctx: %w",
		errorfamily.NewOrchestration("internal.singleflight_type", "boom"))

	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "nil returns success", err: nil, want: ExitSuccess},
		{name: "context canceled returns interrupted", err: context.Canceled, want: ExitInterrupted},
		{name: "deadline exceeded returns interrupted", err: context.DeadlineExceeded, want: ExitInterrupted},
		{name: "wrapped cancel returns interrupted", err: wrappedCancel, want: ExitInterrupted},
		{
			name: "usage rejection returns config exit",
			err:  errorfamily.NewRejection("usage.threshold", "bad threshold"),
			want: ExitConfigError,
		},
		{
			name: "config rejection returns config exit",
			err:  errorfamily.NewRejection("config.parse", "bad config"),
			want: ExitConfigError,
		},
		{
			name: "wrapped usage rejection returns config exit",
			err:  wrappedUsage,
			want: ExitConfigError,
		},
		{
			name: "wrapped config rejection returns config exit",
			err:  wrappedConfig,
			want: ExitConfigError,
		},
		{
			name: "orchestration error returns internal exit",
			err:  errorfamily.NewOrchestration("internal.singleflight_type", "boom"),
			want: ExitInternalError,
		},
		{
			name: "wrapped orchestration error returns internal exit",
			err:  wrappedOrchestration,
			want: ExitInternalError,
		},
		{
			name: "joined orchestration returns internal exit",
			err: errors.Join(errorfamily.NewOrchestration("internal.singleflight_type", "boom"),
				errors.New("plain failure")),
			want: ExitInternalError,
		},
		{
			name: "joined usage rejection returns config exit",
			err: errors.Join(errorfamily.NewRejection("usage.threshold", "bad threshold"),
				errors.New("read failed")),
			want: ExitConfigError,
		},
		{
			name: "infrastructure error returns general",
			err:  errorfamily.NewInfrastructure("config.read", "cannot read config"),
			want: ExitGeneralError,
		},
		{
			name: "transient error returns general",
			err:  errorfamily.NewTransient("analysis.timeout", "analysis timed out"),
			want: ExitGeneralError,
		},
		{
			name: "conflict error returns general",
			err:  errorfamily.NewConflict("check.clones_found", "new clones found"),
			want: ExitGeneralError,
		},
		{name: "generic error returns general", err: errors.New("oops"), want: ExitGeneralError},
		{
			name: "annotation keeps coded cause's exit",
			err: duplerrors.Annotate(errorfamily.NewRejection("usage.threshold", "bad threshold"),
				errorfamily.Orchestration, "x.y", "context"),
			want: ExitConfigError,
		},
		{
			name: "unknown flag returns config exit",
			err:  errors.New("unknown flag: --no-such-flag"),
			want: ExitConfigError,
		},
		{
			name: "unknown shorthand flag returns config exit",
			err:  errors.New(`unknown shorthand flag: 'z' in -z`),
			want: ExitConfigError,
		},
		{
			name: "flag needs an argument returns config exit",
			err:  errors.New("flag needs an argument: --threshold"),
			want: ExitConfigError,
		},
		{
			name: "bad flag syntax returns config exit",
			err:  errors.New("bad flag syntax: --threshold=abc"),
			want: ExitConfigError,
		},
		{
			name: "invalid argument returns config exit",
			err:  errors.New(`invalid argument "abc" for "-t, --threshold" flag: invalid argument`),
			want: ExitConfigError,
		},
		{
			// The parser check reads the top-level message only, so an annotated
			// Infrastructure error whose cause text starts with a parser form is
			// not re-classified and stays a general error.
			name: "annotated infrastructure around parse error returns general",
			err: duplerrors.Annotatef(errors.New("unknown flag: --a"),
				errorfamily.Infrastructure, "config.read", "outer"),
			want: ExitGeneralError,
		},
		{
			// Decision under test: when the project annotates a parse error as a
			// coded usage rejection, the wrapper message hides the parser form, so
			// isFlagParseError does not match — rule 4 (coded usage) still returns
			// ExitConfigError.
			name: "annotated usage rejection around parse error returns config exit",
			err: duplerrors.Annotatef(errors.New("unknown flag: --a"),
				errorfamily.Rejection, "usage.flag", "loading x"),
			want: ExitConfigError,
		},
		{
			// Cancel wins over the parser message form: the cancel rule runs first.
			name: "canceled with parse form message returns interrupted",
			err:  fmt.Errorf("unknown flag: --a: %w", context.Canceled),
			want: ExitInterrupted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := ExitCodeForError(tt.err)
			if got != tt.want {
				t.Errorf("ExitCodeForError() = %d, want %d", got, tt.want)
			}
		})
	}
}
