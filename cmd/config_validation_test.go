package cmd

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/spf13/cobra"
)

func newValidationCmd(t *testing.T) *cobra.Command {
	t.Helper()

	cmd := &cobra.Command{Use: "test"}
	addSharedFlags(cmd)
	// incremental is a root-only flag; add it manually for tests
	cmd.Flags().Bool("incremental", false, "enable incremental analysis with AST caching")

	return cmd
}

func parseTestFlags(t *testing.T, cmd *cobra.Command, args ...string) {
	t.Helper()

	cmd.SetArgs(args)

	if err := cmd.ParseFlags(args); err != nil {
		t.Fatalf("ParseFlags(%v) error: %v", args, err)
	}
}

func TestValidateMutualExclusionTypeAware(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "type-aware plus structural errors",
			args:    []string{"--type-aware", "--structural"},
			wantErr: true,
			errMsg:  "type-aware",
		},
		{
			name:    "type-aware plus exact errors",
			args:    []string{"--type-aware", "--exact"},
			wantErr: true,
			errMsg:  "type-aware",
		},
		{
			name:    "type-aware alone is fine",
			args:    []string{"--type-aware"},
			wantErr: false,
		},
		{
			name:    "type-aware plus semantic is fine",
			args:    []string{"--type-aware", "--semantic"},
			wantErr: false,
		},
		{
			name:    "structural alone is fine",
			args:    []string{"--structural"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cmd := newValidationCmd(t)
			parseTestFlags(t, cmd, tt.args...)

			err := validateMutualExclusion(cmd)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("validateMutualExclusion(%v) expected error, got nil", tt.args)
				}

				if !strings.Contains(strings.ToLower(err.Error()), tt.errMsg) {
					t.Errorf("error %q does not contain %q", err.Error(), tt.errMsg)
				}
			} else if err != nil {
				t.Fatalf("validateMutualExclusion(%v) unexpected error: %v", tt.args, err)
			}
		})
	}
}

func TestWarnTypeAwareIncremental(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantWarning bool
	}{
		{
			name:        "type-aware plus incremental is now compatible (no warning)",
			args:        []string{"--type-aware", "--incremental"},
			wantWarning: false,
		},
		{
			name:        "type-aware alone does not warn",
			args:        []string{"--type-aware"},
			wantWarning: false,
		},
		{
			name:        "incremental alone does not warn",
			args:        []string{"--incremental"},
			wantWarning: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newValidationCmd(t)
			parseTestFlags(t, cmd, tt.args...)

			oldStderr := os.Stderr
			r, w, _ := os.Pipe()
			os.Stderr = w

			warnTypeAwareIncremental(cmd)

			_ = w.Close()

			os.Stderr = oldStderr

			var buf bytes.Buffer

			_, _ = io.Copy(&buf, r)
			output := buf.String()

			if tt.wantWarning {
				if !strings.Contains(strings.ToLower(output), "type-aware") {
					t.Errorf("expected warning containing 'type-aware', got %q", output)
				}
			} else if output != "" {
				t.Errorf("expected no warning, got %q", output)
			}
		})
	}
}

func TestValidateMutualExclusionSuggestGenerics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "suggest-generics plus structural errors",
			args:    []string{"--suggest-generics", "--structural"},
			wantErr: true,
			errMsg:  "suggest-generics",
		},
		{
			name:    "suggest-generics plus exact errors",
			args:    []string{"--suggest-generics", "--exact"},
			wantErr: true,
			errMsg:  "suggest-generics",
		},
		{
			name:    "suggest-generics alone is fine",
			args:    []string{"--suggest-generics"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cmd := newValidationCmd(t)
			// suggest-generics is a root-only flag, not part of addSharedFlags.
			cmd.Flags().Bool("suggest-generics", false, "annotate generics-extraction candidates")
			parseTestFlags(t, cmd, tt.args...)

			err := validateMutualExclusion(cmd)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected validation error for %v, got nil", tt.args)
				}

				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("error %q should mention %q", err.Error(), tt.errMsg)
				}

				if !strings.Contains(err.Error(), "--semantic") {
					t.Errorf("error %q should tell the user which mode is required", err.Error())
				}

				return
			}

			if err != nil {
				t.Errorf("unexpected validation error for %v: %v", tt.args, err)
			}
		})
	}
}

func TestExplicitZeroThresholdIsRejected(t *testing.T) {
	t.Parallel()

	cmd := newValidationCmd(t)
	parseTestFlags(t, cmd, "--threshold", "0")

	cfg, err := BuildConfigFromFlags(cmd, nil)
	if err == nil {
		t.Fatalf("BuildConfigFromFlags(--threshold 0) expected error, got nil (cfg: %+v)", cfg)
	}

	if code := errorfamily.Code(err); code != "usage.threshold" {
		t.Errorf("error code = %q, want %q", code, "usage.threshold")
	}

	if code := ExitCodeForError(err); code != ExitConfigError {
		t.Errorf("exit code = %d, want %d", code, ExitConfigError)
	}
}

func TestExplicitZeroWorkersMeansAuto(t *testing.T) {
	t.Parallel()

	cmd := newValidationCmd(t)
	// workers is a root-only flag, not part of addSharedFlags.
	cmd.Flags().Int("workers", 0, "number of concurrent workers for file parsing (0 = auto-detect based on CPU cores)")
	parseTestFlags(t, cmd, "--workers", "0")

	cfg, err := BuildConfigFromFlags(cmd, nil)
	if err != nil {
		t.Fatalf("BuildConfigFromFlags(--workers 0) unexpected error: %v", err)
	}

	if cfg.Workers != 0 {
		t.Errorf("cfg.Workers = %d, want 0 (explicit zero flag reaches the config)", cfg.Workers)
	}
}
