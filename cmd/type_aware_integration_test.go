package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/syntax/golang"
)

// TestTypeAware_EmptyFileIsReportedAndSurvived pins the end-to-end contract
// for a 0-byte .go file in the tree under --type-aware: the run succeeds, the
// file is counted as not typed in the progress line, and under --verbose it is
// named with its reason. A plain run prints no summary.
func TestTypeAware_EmptyFileIsReportedAndSurvived(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	createDuplicateTestFiles(t, tmpDir)

	emptyPath := filepath.Join(tmpDir, "empty.go")
	if err := os.WriteFile(emptyPath, nil, 0o600); err != nil {
		t.Fatalf("write empty file: %v", err)
	}

	tests := []struct {
		name       string
		args       []string
		wantLines  []string
		unwantLine string
	}{
		{
			name: "verbose names the file",
			args: []string{"--type-aware", "--verbose", flagKeyThreshold, "10", tmpDir},
			wantLines: []string{
				"Type-aware mode: 2/3 files typed",
				emptyPath + ": " + golang.TypeSkipNoPackageClause,
			},
			unwantLine: "and 1 more",
		},
		{
			name:       "plain run prints no summary",
			args:       []string{"--type-aware", flagKeyThreshold, "10", tmpDir},
			wantLines:  []string{"Type-aware mode: 2/3 files typed"},
			unwantLine: "carry no type information",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewRootCommand()
			AddFlags(cmd)
			cmd.SetArgs(tt.args)

			buf := &bytes.Buffer{}
			cmd.SetOut(buf)
			cmd.SetErr(buf)

			if err := cmd.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			out := buf.String()
			for _, want := range tt.wantLines {
				if !strings.Contains(out, want) {
					t.Errorf("output lacks %q\n%s", want, out)
				}
			}

			if strings.Contains(out, tt.unwantLine) {
				t.Errorf("output must not contain %q\n%s", tt.unwantLine, out)
			}
		})
	}
}

// TestLoadTypeAwareData_VanishedFileIsReported pins the file a crawl listed
// but that is gone when the loader opens it: the load still returns the valid
// files, and the verbose summary names the vanished one with its reason.
func TestLoadTypeAwareData_VanishedFileIsReported(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	validPath := filepath.Join(dir, "valid.go")
	if err := os.WriteFile(validPath, []byte("package fixture\n\nfunc Valid() int { return 1 }\n"), 0o600); err != nil {
		t.Fatalf("write valid file: %v", err)
	}

	vanishedPath := filepath.Join(dir, "vanished.go")

	filesChan := make(chan string, 2)
	filesChan <- validPath
	filesChan <- vanishedPath
	close(filesChan)

	stderr := &bytes.Buffer{}

	typeData, replay := loadTypeAwareData(
		context.Background(),
		filesChan,
		stderr,
		typeLoadOptions{verbose: true},
	)

	if typeData.LookupPreloaded(validPath) == nil {
		t.Fatal("valid file must be typed")
	}

	if typeData.LookupPreloaded(vanishedPath) != nil {
		t.Error("vanished file must not be typed")
	}

	replayed := collectFiles(context.Background(), replay)
	if len(replayed) != 2 {
		t.Errorf("replayed %d files, want 2: %v", len(replayed), replayed)
	}

	out := stderr.String()
	for _, want := range []string{
		"Type-aware mode: 1/2 files typed",
		vanishedPath + ": " + golang.TypeSkipVanished,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stderr lacks %q\n%s", want, out)
		}
	}
}

// TestLoadTypeAwareData_PlainRunPrintsNoSummary pins that the skipped-file
// summary is verbose-only: without the flag the progress line is all a user
// sees.
func TestLoadTypeAwareData_PlainRunPrintsNoSummary(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	emptyPath := filepath.Join(dir, "empty.go")
	if err := os.WriteFile(emptyPath, nil, 0o600); err != nil {
		t.Fatalf("write empty file: %v", err)
	}

	filesChan := make(chan string, 1)
	filesChan <- emptyPath
	close(filesChan)

	stderr := &bytes.Buffer{}

	_, _ = loadTypeAwareData(context.Background(), filesChan, stderr, typeLoadOptions{})

	out := stderr.String()
	if !strings.Contains(out, "Type-aware mode: 0/1 files typed") {
		t.Errorf("stderr lacks the progress line\n%s", out)
	}

	if strings.Contains(out, "carry no type information") {
		t.Errorf("plain run must not print the summary\n%s", out)
	}
}
