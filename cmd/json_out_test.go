package cmd

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/testutil"
	"github.com/LarsArtmann/art-dupl/syntax"
	"github.com/spf13/cobra"
)

// jsonOutTestCmd builds a command carrying the flags --json-out validation
// reads, so each case can set exactly the combination it names.
func jsonOutTestCmd(t *testing.T, args ...string) *cobra.Command {
	t.Helper()

	cmd := &cobra.Command{Use: "test"}

	cmd.Flags().String("json-out", "", "")
	cmd.Flags().String("html-out", "", "")
	cmd.Flags().String("diff-report", "", "")
	cmd.Flags().Bool("all", false, "")
	cmd.Flags().Bool("dump-tokens", false, "")
	cmd.Flags().Bool("list-patterns", false, "")
	cmd.Flags().Bool("recommend-threshold", false, "")

	if err := cmd.Flags().Parse(args); err != nil {
		t.Fatalf("parse test flags %v: %v", args, err)
	}

	return cmd
}

func TestValidateJSONOutTargetUnsetIsNoOp(t *testing.T) {
	t.Parallel()

	for _, format := range []config.OutputFormat{config.OutputFormatText, config.OutputFormatHTML, config.OutputFormatJSON} {
		if err := validateJSONOutTarget(jsonOutTestCmd(t), format); err != nil {
			t.Errorf("format %s without --json-out must validate, got %v", format, err)
		}
	}
}

func TestValidateJSONOutTargetRejectsNonRenderingModes(t *testing.T) {
	t.Parallel()

	modes := []string{"--all", "--dump-tokens", "--list-patterns", "--recommend-threshold"}

	for _, mode := range modes {
		cmd := jsonOutTestCmd(t, mode, "--json-out", "triage.json")

		err := validateJSONOutTarget(cmd, config.OutputFormatText)
		if err == nil {
			t.Fatalf("%s with --json-out must be rejected (the file would never be written)", mode)
		}

		if !duplerrors.Is(err, duplerrors.ValidationError) {
			t.Errorf("%s rejection must be a validation error (exit 2), got %T: %v", mode, err, err)
		}

		if !strings.Contains(err.Error(), mode) {
			t.Errorf("%s rejection must name the conflicting flag, got %q", mode, err.Error())
		}
	}
}

func TestValidateJSONOutTargetRejectsDiffReport(t *testing.T) {
	t.Parallel()

	cmd := jsonOutTestCmd(t, "--diff-report", "baseline.json", "--json-out", "triage.json")

	err := validateJSONOutTarget(cmd, config.OutputFormatText)
	if err == nil {
		t.Fatal("--diff-report with --json-out must be rejected")
	}

	if !duplerrors.Is(err, duplerrors.ValidationError) {
		t.Errorf("expected validation error (exit 2), got %T: %v", err, err)
	}
}

func TestValidateJSONOutTargetRejectsSharedDestination(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	shared := filepath.Join(dir, "report.out")

	// Both spellings of the same file must collide, not just byte-equal flags.
	cmd := jsonOutTestCmd(t, "--html-out", shared, "--json-out", filepath.Join(dir, ".", "report.out"))

	err := validateJSONOutTarget(cmd, config.OutputFormatHTML)
	if err == nil {
		t.Fatal("--json-out sharing the --html-out path must be rejected (one write would overwrite the other)")
	}

	if !strings.Contains(err.Error(), "overwrite") {
		t.Errorf("rejection must explain the overwrite, got %q", err.Error())
	}
}

func TestValidateJSONOutTargetRejectsTerminalHTMLDefaultPath(t *testing.T) {
	t.Parallel()

	cmd := jsonOutTestCmd(t, "--json-out", "./"+defaultHTMLReportPath)

	err := validateJSONOutTarget(cmd, config.OutputFormatHTML)
	if err == nil {
		t.Fatal("--json-out on the terminal HTML report path must be rejected")
	}

	if !strings.Contains(err.Error(), defaultHTMLReportPath) {
		t.Errorf("rejection must name the colliding path, got %q", err.Error())
	}

	// The same target is fine for a non-HTML primary format: nothing else
	// writes that path there.
	if err := validateJSONOutTarget(jsonOutTestCmd(t, "--json-out", defaultHTMLReportPath), config.OutputFormatText); err != nil {
		t.Errorf("text output must allow any --json-out path, got %v", err)
	}
}

func TestReplayMatchesPreservesEveryMatchOnce(t *testing.T) {
	t.Parallel()

	want := []syntax.Match{{Hash: "aaa"}, {Hash: "bbb"}, {Hash: "ccc"}}

	got := make([]syntax.Match, 0, len(want))
	for match := range replayMatches(t.Context(), want) {
		got = append(got, match)
	}

	if len(got) != len(want) {
		t.Fatalf("replayed %d matches, want %d", len(got), len(want))
	}

	for i := range want {
		if got[i].Hash != want[i].Hash {
			t.Errorf("match %d = %q, want %q (order must be preserved)", i, got[i].Hash, want[i].Hash)
		}
	}
}

// TestJSONOutSharesOneAnalysis is the issue #15 contract: a single run renders
// the primary format AND the JSON sidecar, and the sidecar's clone groups match
// what a plain --json run reports for the same tree — so triage never pays for
// a second scan.
func TestJSONOutSharesOneAnalysis(t *testing.T) {
	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)
	writeCheckFixture(t, dir, "b.go", checkFixtureFamilyB)

	commonArgs := []string{"-t", "3", "--no-actionability", dir}

	plainCmd := NewRootCommand()
	AddFlags(plainCmd)
	plainCmd.SetArgs(append([]string{"--json"}, commonArgs...))

	plainStdout, _, err := testutil.CaptureStdoutStderr(plainCmd.Execute)
	if err != nil {
		t.Fatalf("plain --json run failed: %v", err)
	}

	plainDoc := decodeJSONOutDoc(t, plainStdout)

	htmlPath := filepath.Join(dir, "report.html")
	jsonPath := filepath.Join(dir, "triage.json")

	sharedCmd := NewRootCommand()
	AddFlags(sharedCmd)
	sharedCmd.SetArgs(append(
		[]string{"--html", "--html-out", htmlPath, "--json-out", jsonPath},
		commonArgs...,
	))

	_, _, err = testutil.CaptureStdoutStderr(sharedCmd.Execute)
	if err != nil {
		t.Fatalf("--html --json-out run failed: %v", err)
	}

	sidecarBytes, readErr := os.ReadFile(jsonPath)
	if readErr != nil {
		t.Fatalf("--json-out file was not written: %v", readErr)
	}

	sidecarDoc := decodeJSONOutDoc(t, sidecarBytes)

	if len(sidecarDoc.CloneGroups) == 0 {
		t.Fatal("sidecar must carry the clone groups the analysis found, got none")
	}

	plainHashes := jsonOutHashes(t, "plain --json", plainDoc)
	sidecarHashes := jsonOutHashes(t, "sidecar", sidecarDoc)

	if len(plainHashes) != len(sidecarHashes) {
		t.Fatalf("sidecar hash set %v differs from plain --json %v", sidecarHashes, plainHashes)
	}

	for hash := range plainHashes {
		if !sidecarHashes[hash] {
			t.Errorf("sidecar is missing group %s that plain --json reported (%v)", hash, plainHashes)
		}
	}

	if sidecarDoc.Threshold != 3 {
		t.Errorf("sidecar threshold = %d, want 3", sidecarDoc.Threshold)
	}

	if sidecarDoc.FilesAnalyzed != plainDoc.FilesAnalyzed || sidecarDoc.FilesAnalyzed == 0 {
		t.Errorf("sidecar files_analyzed = %d, plain --json = %d", sidecarDoc.FilesAnalyzed, plainDoc.FilesAnalyzed)
	}

	// Both documents came from one analysis: every sidecar anchor must exist in
	// the HTML report rendered by the same run.
	htmlBytes, readErr := os.ReadFile(htmlPath)
	if readErr != nil {
		t.Fatalf("--html-out file was not written: %v", readErr)
	}

	for _, group := range sidecarDoc.CloneGroups {
		if group.AnchorID == "" {
			t.Errorf("sidecar group %s carries no anchor_id", group.Hash)

			continue
		}

		if !strings.Contains(string(htmlBytes), `id="`+group.AnchorID+`"`) {
			t.Errorf("HTML report lacks the anchor %q the sidecar names for group %s", group.AnchorID, group.Hash)
		}
	}
}

// TestJSONOutAbsentWritesNoSidecar pins the non-regression side of the flag:
// without --json-out the HTML path behaves exactly as before.
func TestJSONOutAbsentWritesNoSidecar(t *testing.T) {
	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)
	writeCheckFixture(t, dir, "b.go", checkFixtureFamilyB)

	htmlPath := filepath.Join(dir, "report.html")

	rootCmd := NewRootCommand()
	AddFlags(rootCmd)
	rootCmd.SetArgs([]string{"--html", "--html-out", htmlPath, "-t", "3", "--no-actionability", dir})

	_, _, err := testutil.CaptureStdoutStderr(rootCmd.Execute)
	if err != nil {
		t.Fatalf("--html run failed: %v", err)
	}

	if _, statErr := os.Stat(htmlPath); statErr != nil {
		t.Fatalf("--html-out file was not written: %v", statErr)
	}

	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		t.Fatalf("read dir: %v", readErr)
	}

	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			t.Errorf("no JSON file may appear without --json-out, found %s", entry.Name())
		}
	}
}

// TestJSONOutCreatesParentDirectory keeps --json-out symmetric with --html-out:
// naming a file inside a missing directory creates the directory.
func TestJSONOutCreatesParentDirectory(t *testing.T) {
	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)
	writeCheckFixture(t, dir, "b.go", checkFixtureFamilyB)

	jsonPath := filepath.Join(dir, "triage", "nested", "triage.json")

	rootCmd := NewRootCommand()
	AddFlags(rootCmd)
	rootCmd.SetArgs([]string{"--json-out", jsonPath, "-t", "3", "--no-actionability", dir})

	_, _, err := testutil.CaptureStdoutStderr(rootCmd.Execute)
	if err != nil {
		t.Fatalf("run with a nested --json-out path failed: %v", err)
	}

	if _, statErr := os.Stat(jsonPath); statErr != nil {
		t.Fatalf("--json-out did not create its parent directory chain: %v", statErr)
	}
}

func TestJSONOutRejectionExitsValidation(t *testing.T) {
	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)

	rootCmd := NewRootCommand()
	AddFlags(rootCmd)
	rootCmd.SetArgs([]string{"--dump-tokens", "--json-out", filepath.Join(dir, "t.json"), dir})

	_, stderr, err := testutil.CaptureStdoutStderr(rootCmd.Execute)
	if err == nil {
		t.Fatal("--dump-tokens with --json-out must fail instead of silently dropping the file")
	}

	if got := ExitCodeForError(err); got != 2 {
		t.Errorf("exit code = %d, want 2 (config/validation); stderr: %s", got, stderr)
	}
}

type jsonOutDoc struct {
	Threshold     int `json:"threshold"`
	FilesAnalyzed int `json:"files_analyzed"`
	CloneGroups   []struct {
		Hash     string `json:"hash"`
		AnchorID string `json:"anchor_id"`
	} `json:"clone_groups"`
}

func decodeJSONOutDoc(t *testing.T, data []byte) jsonOutDoc {
	t.Helper()

	var doc jsonOutDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("document is not valid JSON (%d bytes): %v", len(data), err)
	}

	return doc
}

func jsonOutHashes(t *testing.T, label string, doc jsonOutDoc) map[string]bool {
	t.Helper()

	hashes := make(map[string]bool, len(doc.CloneGroups))
	for _, group := range doc.CloneGroups {
		if group.Hash == "" {
			t.Errorf("%s: clone group without a hash", label)
		}

		hashes[group.Hash] = true
	}

	return hashes
}

// TestJSONOutWithEveryPrimaryFormat pins that the sidecar is the same document
// whichever format leads the run: the default text report, --json,
// --simple-json, --plumbing and --html each render their own primary output
// while --json-out writes the full JSON document for the same analysis.
func TestJSONOutWithEveryPrimaryFormat(t *testing.T) {
	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)
	writeCheckFixture(t, dir, "b.go", checkFixtureFamilyB)

	commonArgs := []string{"-t", "3", "--no-actionability", dir}

	plainCmd := NewRootCommand()
	AddFlags(plainCmd)
	plainCmd.SetArgs(append([]string{"--json"}, commonArgs...))

	plainStdout, _, err := testutil.CaptureStdoutStderr(plainCmd.Execute)
	if err != nil {
		t.Fatalf("plain --json run failed: %v", err)
	}

	plainHashes := jsonOutHashes(t, "plain --json", decodeJSONOutDoc(t, plainStdout))

	tests := []struct {
		name        string
		primary     []string
		checkOutput func(t *testing.T, stdout string)
	}{
		{
			name: "default text report",
			checkOutput: func(t *testing.T, stdout string) {
				if !strings.Contains(stdout, "Found total") {
					t.Errorf("primary output is not the text report:\n%s", stdout)
				}
			},
		},
		{
			name:    "--json",
			primary: []string{"--json"},
			checkOutput: func(t *testing.T, stdout string) {
				if len(decodeJSONOutDoc(t, []byte(stdout)).CloneGroups) == 0 {
					t.Errorf("primary --json output carries no clone groups:\n%s", stdout)
				}
			},
		},
		{
			name:    "--simple-json",
			primary: []string{"--simple-json"},
			checkOutput: func(t *testing.T, stdout string) {
				if trimmed := strings.TrimSpace(stdout); !strings.HasPrefix(trimmed, "[") || !strings.Contains(trimmed, "a.go") {
					t.Errorf("primary --simple-json output is not the impact array:\n%s", stdout)
				}
			},
		},
		{
			name:    "--plumbing",
			primary: []string{"--plumbing"},
			checkOutput: func(t *testing.T, stdout string) {
				if !strings.Contains(stdout, "a.go:") {
					t.Errorf("primary --plumbing output lists no locations:\n%s", stdout)
				}
			},
		},
		{
			name:    "--html to a file",
			primary: []string{"--html", "--html-out", "<report>"},
			checkOutput: func(t *testing.T, stdout string) {
				if strings.Contains(stdout, "<html") {
					t.Errorf("HTML went to stdout although --html-out names a file")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outDir := t.TempDir()
			sidecar := filepath.Join(outDir, "nested", "triage.json")
			report := filepath.Join(outDir, "report.html")

			args := []string{"--json-out", sidecar}
			for _, flag := range tt.primary {
				if flag == "<report>" {
					flag = report
				}

				args = append(args, flag)
			}

			args = append(args, commonArgs...)

			cmd := NewRootCommand()
			AddFlags(cmd)
			cmd.SetArgs(args)

			stdout, _, err := testutil.CaptureStdoutStderr(cmd.Execute)
			if err != nil {
				t.Fatalf("run failed: %v", err)
			}

			tt.checkOutput(t, string(stdout))

			if strings.Contains(strings.Join(tt.primary, " "), "--html") {
				htmlBytes, readErr := os.ReadFile(report)
				if readErr != nil {
					t.Fatalf("--html-out file was not written: %v", readErr)
				}

				if !strings.Contains(string(htmlBytes), "a.go") {
					t.Errorf("HTML report lacks the clones:\n%s", firstLines(string(htmlBytes), 12))
				}
			}

			sidecarBytes, readErr := os.ReadFile(sidecar)
			if readErr != nil {
				t.Fatalf("--json-out file was not written: %v", readErr)
			}

			doc := decodeJSONOutDoc(t, sidecarBytes)
			if len(doc.CloneGroups) == 0 {
				t.Fatal("sidecar must carry the clone groups the analysis found, got none")
			}

			hashes := jsonOutHashes(t, tt.name+" sidecar", doc)
			if len(hashes) != len(plainHashes) {
				t.Fatalf("sidecar hash set %v differs from plain --json %v", hashes, plainHashes)
			}

			for hash := range plainHashes {
				if !hashes[hash] {
					t.Errorf("sidecar is missing group %s that plain --json reported", hash)
				}
			}
		})
	}
}
