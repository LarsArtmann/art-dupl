package cmd

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	errorfamily "github.com/larsartmann/go-error-family"
)

// skipUnreadableTest skips the unreadable-tree tests on platforms where the
// permission trick cannot hide an entry: root reads through mode 0000, and
// Windows has no directory permission bits to clear.
func skipUnreadableTest(t *testing.T) {
	t.Helper()

	if runtime.GOOS == "windows" {
		t.Skip("windows has no mode-0000 directories")

		return
	}

	if os.Geteuid() == 0 {
		t.Skip("root reads through the mode-0000 directory this test relies on")
	}
}

// writeUnreadableTree builds a temp directory holding a readable dup.go and a
// second copy of the same file inside a subdirectory locked of mode 0000, so
// the crawl discovers the first copy and cannot read the second.
func writeUnreadableTree(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	content := "package main\n\nfunc a() { println(1) }\n"
	writeTestFile(t, filepath.Join(dir, "dup.go"), content, 0o600)

	locked := filepath.Join(dir, "locked")

	if err := os.Mkdir(locked, 0o700); err != nil {
		t.Fatalf("mkdir locked: %v", err)
	}

	writeTestFile(t, filepath.Join(locked, "dup.go"), content, 0o600)

	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatalf("chmod locked: %v", err)
	}

	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })

	return dir
}

// unreadableTestParams assembles the build parameters the real analysis path
// uses: a filter and tracked filter stats, so --exclude-pattern values are
// active during the crawl.
func unreadableTestParams(t *testing.T, dir string, excludePatterns ...string) buildParams {
	t.Helper()

	cfg := config.DefaultConfig()
	cfg.Paths = []string{dir}
	cfg.Threshold = 1
	cfg.ExcludePatterns = excludePatterns

	filterParam, err := setupFilter(io.Discard, cfg)
	if err != nil {
		t.Fatalf("setupFilter() error = %v", err)
	}

	return buildParams{
		ctx:          t.Context(),
		paths:        []string{dir},
		cfg:          cfg,
		filterParam:  filterParam,
		filterStats:  newTrackedFilterStats(filterParam, cfg),
		outputFormat: config.OutputFormatText,
		stderr:       io.Discard,
	}
}

func TestBuildSuffixTreeUnreadableEntry(t *testing.T) {
	t.Parallel()

	skipUnreadableTest(t)

	dir := writeUnreadableTree(t)

	result := buildSuffixTree(unreadableTestParams(t, dir))

	if result.err == nil {
		t.Fatal("buildSuffixTree() error = nil, want the unreadable entry to fail the run")
	}

	if code := errorfamily.Code(result.err); code != "path.read" {
		t.Errorf("errorfamily.Code(result.err) = %q, want path.read", code)
	}

	if family := errorfamily.Classify(result.err); family != errorfamily.Infrastructure {
		t.Errorf("errorfamily.Classify(result.err) = %v, want Infrastructure", family)
	}

	if !strings.Contains(result.err.Error(), "locked") {
		t.Errorf("error %q does not name the unreadable directory", result.err.Error())
	}
}

func TestBuildSuffixTreeUnreadableEntryExcludedByPattern(t *testing.T) {
	t.Parallel()

	skipUnreadableTest(t)

	dir := writeUnreadableTree(t)

	result := buildSuffixTree(unreadableTestParams(t, dir, "locked"))

	if result.err != nil {
		t.Fatalf(
			"buildSuffixTree() error = %v, want the excluded unreadable directory to be skipped silently",
			result.err,
		)
	}

	if result.tree == nil {
		t.Error("buildSuffixTree() returned nil tree for the readable files")
	}

	if len(result.data) == 0 {
		t.Error("buildSuffixTree() returned empty data for the readable files")
	}
}

func TestExecuteAnalysisUnreadableEntry(t *testing.T) {
	t.Parallel()

	skipUnreadableTest(t)

	dir := writeUnreadableTree(t)

	cfg := config.DefaultConfig()
	cfg.Threshold = 1

	_, _, _, _, err := executeAnalysis(t.Context(), cfg, []string{dir}, config.OutputFormatText, io.Discard)
	if err == nil {
		t.Fatal("executeAnalysis() error = nil, want the unreadable entry to fail the run")
	}

	// The annotation keeps the coded cause's family and code.
	if code := errorfamily.Code(err); code != "path.read" {
		t.Errorf("errorfamily.Code(err) = %q, want path.read", code)
	}

	if got := ExitCodeForError(err); got != ExitGeneralError {
		t.Errorf("ExitCodeForError(err) = %d, want %d", got, ExitGeneralError)
	}
}
