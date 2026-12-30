package cmd

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// ansiEscape matches a terminal color or style escape, so a styled output can
// be compared with the plain one.
var ansiEscape = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")

// TestCLIErrorOutput_Process pins what the command-line framework prints for an
// unknown flag. That layer is wired in the binary's main package, so it is only
// reachable through the real process: the flag must be named, the hint must
// point at help, stdout must stay empty, the exit code must be the config
// error (a refused flag is a usage rejection and exits 2), and color must
// change the bytes but never the text.
func TestCLIErrorOutput_Process(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping subprocess test in short mode")
	}

	binaryPath := buildTestBinary(t)

	const (
		wantMessage = "Unknown flag: --no-such-flag."
		wantHint    = "Try --help for usage."
		wantHandler = "Get Help: art-dupl --help"
	)

	cases := []struct {
		name  string
		env   []string
		color bool
	}{
		{name: "without color", env: []string{"NO_COLOR=1"}},
		{name: "with forced color", env: []string{"CLICOLOR_FORCE=1"}, color: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := runBinaryCapture(t, binaryPath, tc.env, "--no-such-flag")

			if code != ExitConfigError {
				t.Errorf("exit code = %d, want %d (ExitConfigError)", code, ExitConfigError)
			}

			if len(stdout) != 0 {
				t.Errorf("stdout = %q, want empty: the error belongs on stderr", stdout)
			}

			if hasEscapes := ansiEscape.Match(stderr); hasEscapes != tc.color {
				t.Errorf("stderr has styled escapes = %t, want %t\nstderr:\n%s", hasEscapes, tc.color, stderr)
			}

			plain := ansiEscape.ReplaceAllString(string(stderr), "")

			for _, want := range []string{wantMessage, wantHint, wantHandler} {
				if !strings.Contains(plain, want) {
					t.Errorf("stderr lacks %q\nstderr:\n%s", want, plain)
				}
			}
		})
	}
}

// runBinaryCapture runs the binary with extra environment variables and
// returns its stdout, its stderr and its exit code. A failure to START the
// process is fatal; a non-zero exit is a result for the caller to assert on.
func runBinaryCapture(t *testing.T, binaryPath string, extraEnv []string, args ...string) ([]byte, []byte, int) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), binaryPath, args...)
	cmd.Env = append(os.Environ(), "GOEXPERIMENT=jsonv2")
	cmd.Env = append(cmd.Env, extraEnv...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if _, started := errors.AsType[*exec.ExitError](err); !started {
			t.Fatalf("failed to start %s: %v", binaryPath, err)
		}
	}

	return stdout.Bytes(), stderr.Bytes(), cmd.ProcessState.ExitCode()
}
