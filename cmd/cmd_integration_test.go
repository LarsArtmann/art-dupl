package cmd

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/suffixtree"
	"github.com/LarsArtmann/art-dupl/syntax"
)

// --- Integration Tests for Command Handlers ---

const flagKeyThreshold = "--threshold"

func writeTestFile(t *testing.T, path, content string, perm os.FileMode) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
}

func buildSuffixTreeWithFile(
	t *testing.T,
	tmpDir string,
	cfg *config.Config,
) (*suffixtree.STree, []*syntax.Node, job.ParseStats) {
	t.Helper()
	ctx := t.Context()

	result := buildSuffixTree(buildParams{
		ctx:          ctx,
		paths:        []string{tmpDir},
		cfg:          cfg,
		filterParam:  nil,
		outputFormat: config.OutputFormatText,
		stderr:       io.Discard,
	})
	if result.err != nil {
		t.Fatalf("buildSuffixTree() error = %v", result.err)
	}

	if result.tree == nil {
		t.Error("buildSuffixTree() returned nil tree")
	}

	if len(result.data) == 0 {
		t.Error("buildSuffixTree() returned empty data")
	}

	if result.parseStats.FilesCount < 1 {
		t.Errorf("Expected at least 1 file parsed, got %d", result.parseStats.FilesCount)
	}

	return result.tree, result.data, result.parseStats
}

func TestRunCmd_Integration(t *testing.T) {
	t.Run("basic execution with duplicate code", func(t *testing.T) {
		tmpDir := t.TempDir()

		createDuplicateTestFiles(t, tmpDir)

		cmd := NewRootCommand()
		AddFlags(cmd)
		cmd.SetArgs([]string{flagKeyThreshold, "10", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err != nil {
			t.Errorf("runCmd() error = %v", err)
		}
	})

	t.Run("invalid sort option returns error", func(t *testing.T) {
		tmpDir := t.TempDir()

		file1 := filepath.Join(tmpDir, "file1.go")
		writeTestFile(t, file1, "package main\n", 0o600)

		cmd := NewRootCommand()
		AddFlags(cmd)
		cmd.SetArgs([]string{"--sort", "invalid", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err == nil {
			t.Error("runCmd() expected error for invalid sort option")
		}
	})

	t.Run("invalid detection methods returns error", func(t *testing.T) {
		tmpDir := t.TempDir()

		cmd := NewRootCommand()
		AddFlags(cmd)
		cmd.SetArgs([]string{"--detection-methods", "invalid-method", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err == nil {
			t.Error("runCmd() expected error for invalid detection methods")
		}
	})

	t.Run("output format", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			formatFlag string
		}{
			{"json", "--json"},
			{"plumbing", "--plumbing"},
			{"html", "--html"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				runOutputFormatTest(t, tc.formatFlag)
			})
		}
	})

	t.Run("verbose output", func(t *testing.T) {
		tmpDir := t.TempDir()

		file1 := filepath.Join(tmpDir, "file1.go")
		writeTestFile(t, file1, "package main\nfunc main() {}\n", 0o600)

		cmd := NewRootCommand()
		AddFlags(cmd)
		cmd.SetArgs([]string{"--verbose", flagKeyThreshold, "10", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err != nil {
			t.Errorf("runCmd() error = %v", err)
		}
	})

	t.Run("with vendor flag", func(t *testing.T) {
		tmpDir := t.TempDir()

		vendorDir := filepath.Join(tmpDir, "vendor")
		if err := os.MkdirAll(vendorDir, 0o750); err != nil {
			t.Fatalf("Failed to create vendor dir: %v", err)
		}

		file1 := filepath.Join(vendorDir, "file1.go")
		writeTestFile(t, file1, "package main\n", 0o600)

		cmd := NewRootCommand()
		AddFlags(cmd)
		cmd.SetArgs([]string{"--vendor", flagKeyThreshold, "10", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err != nil {
			t.Errorf("runCmd() error = %v", err)
		}
	})
}

func TestWorkers_AutoDetection(t *testing.T) {
	t.Run("workers 0 uses parallel path without hanging", func(t *testing.T) {
		tmpDir := t.TempDir()
		createDuplicateTestFiles(t, tmpDir)

		cmd := NewRootCommand()
		AddFlags(cmd)
		cmd.SetArgs([]string{"--workers", "0", flagKeyThreshold, "10", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err != nil {
			t.Errorf("workers=0: runCmd() error = %v", err)
		}
	})

	t.Run("workers 0 and workers 1 produce same result", func(t *testing.T) {
		tmpDir := t.TempDir()
		createDuplicateTestFiles(t, tmpDir)

		cfg0 := config.DefaultConfig()
		cfg0.Threshold = 10
		cfg0.Workers = 0
		cfg0.DetectionMethods = nil

		_, data0, ps0 := buildSuffixTreeWithFile(t, tmpDir, cfg0)

		cfg1 := config.DefaultConfig()
		cfg1.Threshold = 10
		cfg1.Workers = 1
		cfg1.DetectionMethods = nil

		_, data1, ps1 := buildSuffixTreeWithFile(t, tmpDir, cfg1)

		if ps0.FilesCount != ps1.FilesCount {
			t.Errorf("FilesCount: workers=0 got %d, workers=1 got %d", ps0.FilesCount, ps1.FilesCount)
		}

		if len(data0) != len(data1) {
			t.Errorf("data length: workers=0 got %d, workers=1 got %d", len(data0), len(data1))
		}
	})
}

func TestRunStats_Integration(t *testing.T) {
	t.Run("basic stats execution", func(t *testing.T) {
		tmpDir := t.TempDir()

		createDuplicateTestFiles(t, tmpDir)

		cmd := NewStatsCommand()
		cmd.SetArgs([]string{flagKeyThreshold, "10", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err != nil {
			t.Errorf("runStats() error = %v", err)
		}
	})

	t.Run("stats format", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			format string
		}{
			{"json", "json"},
			{"csv", "csv"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				runStatsFormatTest(t, tc.format)
			})
		}
	})

	t.Run("stats invalid format returns error", func(t *testing.T) {
		tmpDir := t.TempDir()

		cmd := NewStatsCommand()
		cmd.SetArgs([]string{"--format", "invalid", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err == nil {
			t.Error("runStats() expected error for invalid format")
		}
	})

	t.Run("stats with verbose", func(t *testing.T) {
		tmpDir := t.TempDir()

		file1 := filepath.Join(tmpDir, "file1.go")
		writeTestFile(t, file1, "package main\nfunc main() {}\n", 0o600)

		cmd := NewStatsCommand()
		cmd.SetArgs([]string{"--verbose", flagKeyThreshold, "10", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err != nil {
			t.Errorf("runStats() error = %v", err)
		}
	})
}

func TestRunAllModes_Integration(t *testing.T) {
	t.Run("generates all output formats", func(t *testing.T) {
		tmpDir := t.TempDir()
		outputDir := filepath.Join(tmpDir, "reports")

		createDuplicateTestFiles(t, tmpDir)

		cmd := NewRootCommand()
		AddFlags(cmd)
		cmd.SetArgs([]string{"--all", "--output-dir", outputDir, flagKeyThreshold, "10", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		if err != nil {
			t.Errorf("runAllModes() error = %v", err)
		}

		for _, format := range config.AllOutputFormats() {
			reportFile := filepath.Join(outputDir, "report."+string(format))

			info, statErr := os.Stat(reportFile)
			if os.IsNotExist(statErr) {
				t.Errorf("Expected report file %s to be created", reportFile)

				continue
			}

			// A report that exists but is empty is the --all failure mode that
			// looks like success: report.csv sat at 0 bytes because its
			// printer was never told its format.
			if statErr != nil {
				t.Errorf("stat %s: %v", reportFile, statErr)

				continue
			}

			if info.Size() == 0 {
				t.Errorf("Expected report file %s to hold a report, found it empty", reportFile)
			}
		}
	})
}

func TestExecuteAnalysis_Integration(t *testing.T) {
	t.Run("basic analysis", func(t *testing.T) {
		tmpDir := t.TempDir()

		createDuplicateTestFiles(t, tmpDir)

		cfg := &config.Config{
			Threshold:        10,
			DetectionMethods: config.DetectionMethods{config.DetectionMethodArtDupl},
			IncludeTempl:     true,
			IncludeSQLC:      true,
		}

		ctx := t.Context()

		duplChan, parseStats, filterStats, _, err := executeAnalysis(
			ctx,
			cfg,
			[]string{tmpDir},
			config.OutputFormatText,
			io.Discard,
		)
		if err != nil {
			t.Fatalf("executeAnalysis() error = %v", err)
		}

		matchCount := 0
		for range duplChan {
			matchCount++
		}

		if parseStats.FilesCount < 2 {
			t.Errorf("Expected at least 2 files parsed, got %d", parseStats.FilesCount)
		}

		_ = filterStats
		_ = matchCount
	})

	t.Run("analysis with profile enabled", func(t *testing.T) {
		tmpDir := t.TempDir()

		file1 := filepath.Join(tmpDir, "file1.go")
		writeTestFile(t, file1, "package main\nfunc main() {}\n", 0o600)

		cfg := &config.Config{
			Threshold:        10,
			Profile:          true,
			DetectionMethods: config.DetectionMethods{config.DetectionMethodArtDupl},
			IncludeTempl:     true,
			IncludeSQLC:      true,
		}

		ctx := t.Context()

		duplChan, _, _, _, err := executeAnalysis(ctx, cfg, []string{tmpDir}, config.OutputFormatText, io.Discard)
		if err != nil {
			t.Fatalf("executeAnalysis() error = %v", err)
		}

		for range duplChan {
			// Drain channel
		}
	})
}

func TestBuildSuffixTree_Integration(t *testing.T) {
	t.Run("builds tree from files", func(t *testing.T) {
		tmpDir := t.TempDir()

		code := `package test

func Example() int {
	return 42
}
`

		file1 := filepath.Join(tmpDir, "file1.go")
		if err := os.WriteFile(file1, []byte(code), 0o600); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		cfg := &config.Config{
			Threshold:        10,
			DetectionMethods: config.DetectionMethods{config.DetectionMethodArtDupl},
		}

		_, _, _ = buildSuffixTreeWithFile(t, tmpDir, cfg)
	})

	t.Run("verbose output", func(t *testing.T) {
		tmpDir := t.TempDir()

		file1 := filepath.Join(tmpDir, "file1.go")
		writeTestFile(t, file1, "package main\n", 0o600)

		cfg := &config.Config{
			Verbose:          true,
			DetectionMethods: config.DetectionMethods{config.DetectionMethodArtDupl},
		}

		tree, _, _ := buildSuffixTreeWithFile(t, tmpDir, cfg)
		_ = tree
	})
}

// createTiedCloneFiles writes two clone groups that compare equal on every
// sort criterion (three clones of five statements each), the shape that makes
// an unstable group order visible.
func createTiedCloneFiles(t *testing.T, dir string) {
	t.Helper()

	for n := 1; n <= 3; n++ {
		alpha := "package tie\n\nfunc Alpha%d(x, y int) int {\n\tsum := x + y\n\tsum *= 2\n\tif sum > 10 {\n\t\tsum -= 1\n\t}\n\treturn sum\n}\n"
		beta := "package tie\n\nfunc Beta%d(p, q string) string {\n\tout := p + q\n\tout += \"!\"\n\tif out != \"\" {\n\t\tout = \"x\"\n\t}\n\treturn out\n}\n"

		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("alpha%d.go", n)), []byte(fmt.Sprintf(alpha, n)), 0o600); err != nil {
			t.Fatalf("write alpha%d.go: %v", n, err)
		}

		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("beta%d.go", n)), []byte(fmt.Sprintf(beta, n)), 0o600); err != nil {
			t.Fatalf("write beta%d.go: %v", n, err)
		}
	}
}

// TestRunAllModes_ReportsCarryTheClones runs --all with --explain and
// --rich-text on a tree with clones and checks that every report which lists
// clones lists both groups. An empty report used to pass as success:
// report.csv sat at 0 bytes because its printer was never told its format.
func TestRunAllModes_ReportsCarryTheClones(t *testing.T) {
	tmpDir := t.TempDir()
	createTiedCloneFiles(t, tmpDir)

	outputDir := filepath.Join(t.TempDir(), "reports")

	cmd := NewRootCommand()
	AddFlags(cmd)
	cmd.SetArgs([]string{"--all", "--explain", "--rich-text", "--output-dir", outputDir, flagKeyThreshold, "4", tmpDir})

	buf := &bytes.Buffer{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("runAllModes() error = %v", err)
	}

	readReport := func(format string) string {
		t.Helper()

		data, err := os.ReadFile(filepath.Join(outputDir, "report."+format))
		if err != nil {
			t.Fatalf("read report.%s: %v", format, err)
		}

		return string(data)
	}

	text := readReport("text")
	for _, want := range []string{"alpha1.go", "beta1.go", "explain: type-1", "fix: "} {
		if !strings.Contains(text, want) {
			t.Errorf("report.text lacks %q\n%s", want, text)
		}
	}

	for format, want := range map[string]string{
		"plumbing":    "alpha1.go",
		"simple-json": "alpha1.go",
		"json":        "alpha1.go",
		"sarif":       "alpha1.go",
		"lsp":         "alpha1.go",
		"html":        "alpha1.go",
		"csv":         "Clone Groups,2",
	} {
		if report := readReport(format); !strings.Contains(report, want) {
			t.Errorf("report.%s lacks %q\n%s", format, want, firstLines(report, 12))
		}
	}

	// --explain reaches the JSON document too: `writeFormatFile` used to drop
	// the flag, so report.json carried no explanation object at all.
	jsonReport := readReport("json")

	for _, want := range []string{`"explanation": {`, `"suggestion":`} {
		if !strings.Contains(jsonReport, want) {
			t.Errorf("report.json from an --explain run lacks %s\n%s", want, firstLines(jsonReport, 12))
		}
	}

	for _, entry := range []string{"triage.json", "report.json.out"} {
		if _, err := os.Stat(filepath.Join(outputDir, entry)); !os.IsNotExist(err) {
			t.Errorf("--all without --json-out must not write %s", entry)
		}
	}
}

// TestRunAllModes_OutputIsDeterministic pins that identical --all runs write
// identical reports: two groups that tie on the sort criterion used to come
// out in map-iteration order, so text, plumbing, SARIF and HTML flipped
// between two orderings from run to run. Reports are compared with the run
// clock removed (stripRunClock); everything else must be byte-identical.
func TestRunAllModes_OutputIsDeterministic(t *testing.T) {
	tmpDir := t.TempDir()
	createTiedCloneFiles(t, tmpDir)

	const runs = 6

	first := make(map[string]string, 8)

	for run := 0; run < runs; run++ {
		outputDir := filepath.Join(t.TempDir(), "reports")

		cmd := NewRootCommand()
		AddFlags(cmd)
		cmd.SetArgs([]string{"--all", "--output-dir", outputDir, flagKeyThreshold, "4", tmpDir})

		buf := &bytes.Buffer{}
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		if err := cmd.Execute(); err != nil {
			t.Fatalf("run %d: runAllModes() error = %v", run, err)
		}

		for _, format := range []string{"text", "plumbing", "sarif", "simple-json", "html", "json", "csv"} {
			data, err := os.ReadFile(filepath.Join(outputDir, "report."+format))
			if err != nil {
				t.Fatalf("run %d: read report.%s: %v", run, format, err)
			}

			report := stripRunClock(string(data))

			reference, seen := first[format]
			if !seen {
				first[format] = report

				continue
			}

			if report != reference {
				t.Errorf("run %d: report.%s differs from run 0\n--- run 0\n%s\n--- run %d\n%s", run, format,
					firstLines(reference, 8), run, firstLines(report, 8))
			}
		}
	}
}

// runClockPattern matches the RFC3339 timestamps reports fill with the run's
// own clock: the JSON "timestamp", the CSV "Timestamp" and the SARIF
// "startTimeUtc"/"endTimeUtc" fields.
var runClockPattern = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})`) //nolint:gochecknoglobals // compiled pattern

// analysisDurationPattern matches the CSV "Analysis Time" row, whose rounded
// duration flips between "0s" and "1s" with scheduling noise.
var analysisDurationPattern = regexp.MustCompile(`(?m)^(Analysis Time,).*$`) //nolint:gochecknoglobals // compiled pattern

// stripRunClock removes the bytes a report fills with the run's own clock;
// they are the only bytes allowed to differ between two identical runs.
func stripRunClock(report string) string {
	clockless := runClockPattern.ReplaceAllString(report, "<time>")

	return analysisDurationPattern.ReplaceAllString(clockless, "${1}<duration>")
}

// TestStripRunClock pins the normalizer the determinism test relies on: a
// clock field it misses is a flaky test on a loaded runner, where six runs
// straddle a second boundary (CI run 50105102746, ubuntu).
func TestStripRunClock(t *testing.T) {
	t.Parallel()

	first := "\t\"timestamp\": \"2026-12-17T15:35:11.598318527Z\"\n" +
		"Timestamp,2026-12-17T15:35:11Z\nAnalysis Time,0s\n" +
		"\"startTimeUtc\": \"2026-12-17T15:35:11Z\",\"endTimeUtc\": \"2026-12-17T15:35:11Z\"\n" +
		"Clone Groups,2\n"
	second := "\t\"timestamp\": \"2026-12-17T15:35:12.000000001Z\"\n" +
		"Timestamp,2026-12-17T15:35:12Z\nAnalysis Time,1s\n" +
		"\"startTimeUtc\": \"2026-12-17T15:35:12Z\",\"endTimeUtc\": \"2026-12-17T15:35:13Z\"\n" +
		"Clone Groups,2\n"

	normalized := stripRunClock(first)
	if normalized != stripRunClock(second) {
		t.Fatalf("two runs one second apart must normalize equal:\n%s\n---\n%s", normalized, stripRunClock(second))
	}

	if strings.Contains(normalized, "2026") {
		t.Errorf("a timestamp survived the normalizer:\n%s", normalized)
	}

	for _, want := range []string{"Analysis Time,<duration>", "Clone Groups,2", "\"endTimeUtc\": \"<time>\""} {
		if !strings.Contains(normalized, want) {
			t.Errorf("normalized report lacks %q:\n%s", want, normalized)
		}
	}
}

// firstLines returns the first n lines of s, for failure messages.
func firstLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[:n]
	}

	return strings.Join(lines, "\n")
}
