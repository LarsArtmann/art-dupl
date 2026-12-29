package cmd

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/internal/testutil"
	"github.com/LarsArtmann/art-dupl/printer"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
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

		if errorfamily.Classify(err) != errorfamily.Rejection {
			t.Errorf("%s rejection must be a Rejection (exit 2), got %T: %v", mode, err, err)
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

	if errorfamily.Classify(err) != errorfamily.Rejection {
		t.Errorf("expected a Rejection (exit 2), got %T: %v", err, err)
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
	if err := validateJSONOutTarget(
		jsonOutTestCmd(t, "--json-out", defaultHTMLReportPath),
		config.OutputFormatText,
	); err != nil {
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

	analyses := &atomic.Int64{}

	_, _, err = testutil.CaptureStdoutStderr(func() error {
		return sharedCmd.ExecuteContext(withAnalysisCounter(t.Context(), analyses))
	})
	if err != nil {
		t.Fatalf("--html --json-out run failed: %v", err)
	}

	if got := analyses.Load(); got != 1 {
		t.Errorf("--html --json-out ran %d analyses, want exactly 1: the sidecar must never pay for a second scan", got)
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
				if trimmed := strings.TrimSpace(
					stdout,
				); !strings.HasPrefix(trimmed, "[") ||
					!strings.Contains(trimmed, "a.go") {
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

// runJSONOutCommand runs one command with --json-out and returns stdout,
// stderr and the command error.
func runJSONOutCommand(t *testing.T, args []string) ([]byte, []byte, error) {
	t.Helper()

	cmd := NewRootCommand()
	AddFlags(cmd)
	cmd.SetArgs(args)

	return testutil.CaptureStdoutStderr(cmd.Execute)
}

// TestCheckJSONOutCarriesBaselineSplit: `check --json-out` writes the JSON
// document with the `baseline` block while stdout keeps the text report. The
// sidecar is a second render of the groups the check already built, so the
// gate verdict (exit 1 on new clones) is unchanged.
func TestCheckJSONOutCarriesBaselineSplit(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)
	writeCheckFixture(t, dir, "c.go", checkFixtureFamilyC)
	writeCheckFixture(t, dir, "d.go", checkFixtureFamilyD)

	sidecar := filepath.Join(t.TempDir(), "nested", "check.json")
	stdout, _, err := runJSONOutCommand(t, []string{
		"check", "--baseline-path", baselinePath, "--json-out", sidecar, "-t", "3", "--no-actionability", dir,
	})
	if err == nil {
		t.Fatal("check with a new clone family must fail the gate, sidecar or not")
	}

	if got := ExitCodeForError(err); got != 1 {
		t.Errorf("exit code = %d, want 1 (new clones found)", got)
	}

	if !strings.Contains(string(stdout), "Found total") {
		t.Errorf("stdout must keep the text report, got:\n%s", stdout)
	}

	data, readErr := os.ReadFile(sidecar)
	if readErr != nil {
		t.Fatalf("--json-out file was not written: %v", readErr)
	}

	var doc printer.JSONOutput
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("sidecar is not a JSON document: %v\n%s", err, data)
	}

	if doc.Baseline == nil {
		t.Fatal("sidecar must carry the baseline block")
	}

	if got := *doc.Baseline; got.InBaseline != 1 || got.New != 1 || got.Suppressed != 0 || got.Total != 2 {
		t.Errorf("baseline block = %+v, want {1 1 0 2}", got)
	}

	if len(doc.CloneGroups) != 1 || doc.CloneGroups[0].Hash == "" {
		t.Errorf("sidecar must hold exactly the new group with its hash, got %+v", doc.CloneGroups)
	}

	// The sidecar equals what `check --json` prints for the same tree.
	reference, refErr := runCheckJSON(t, []string{
		binaryName, "check", "--baseline-path", baselinePath, "--json", "-t", "3", "--no-actionability", dir,
	})
	if refErr == nil {
		t.Fatal("reference check --json with a new clone family must fail the gate")
	}

	if reference.Baseline == nil || *reference.Baseline != *doc.Baseline {
		t.Errorf("sidecar baseline block %+v differs from check --json %+v", doc.Baseline, reference.Baseline)
	}

	if reference.CloneGroups[0].Hash != doc.CloneGroups[0].Hash {
		t.Errorf("sidecar group hash %q differs from check --json %q",
			doc.CloneGroups[0].Hash, reference.CloneGroups[0].Hash)
	}
}

// TestCheckJSONOutRefusesTheBaselinePath: the sidecar must never name the
// baseline the check reads, or the run would destroy its own reference.
func TestCheckJSONOutRefusesTheBaselinePath(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	before, err := os.ReadFile(baselinePath)
	if err != nil {
		t.Fatalf("read baseline: %v", err)
	}

	_, stderr, err := runJSONOutCommand(t, []string{
		"check", "--baseline-path", baselinePath, "--json-out", baselinePath, "-t", "3", "--no-actionability", dir,
	})
	if err == nil {
		t.Fatal("--json-out naming the baseline file must be refused")
	}

	if got := ExitCodeForError(err); got != 2 {
		t.Errorf("exit code = %d, want 2 (validation); stderr: %s", got, stderr)
	}

	if !strings.Contains(string(stderr), "baseline") {
		t.Errorf("the refusal must name the baseline; stderr: %s", stderr)
	}

	after, err := os.ReadFile(baselinePath)
	if err != nil {
		t.Fatalf("re-read baseline: %v", err)
	}

	if !bytes.Equal(before, after) {
		t.Error("the baseline file was modified by the refused run")
	}
}

// statsSidecarKeys are the keys of the statistics JSON document that do not
// depend on the run's clock.
type statsSidecarKeys struct {
	Configuration struct {
		Threshold int `json:"threshold"`
	} `json:"configuration"`
	Overview struct {
		FilesScanned int `json:"filesScanned"`
		CloneGroups  int `json:"cloneGroups"`
		TotalClones  int `json:"totalClones"`
	} `json:"overview"`
	TopClones []struct {
		Category string `json:"category"`
	} `json:"topClones"`
}

// TestStatsJSONOutCarriesTheStatsDocument: `stats --json-out` writes the JSON
// statistics document whatever format the primary report has, and the
// primary report is untouched.
func TestStatsJSONOutCarriesTheStatsDocument(t *testing.T) {
	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)
	writeCheckFixture(t, dir, "b.go", checkFixtureFamilyB)

	sidecar := filepath.Join(t.TempDir(), "stats.json")
	stdout, _, err := runJSONOutCommand(t, []string{
		"stats", "--format", "csv", "--json-out", sidecar, "-t", "3", "--no-actionability", dir,
	})
	if err != nil {
		t.Fatalf("stats --json-out failed: %v", err)
	}

	if !strings.HasPrefix(string(stdout), "Metric,Value") {
		t.Errorf("stdout must keep the CSV report, got:\n%s", stdout)
	}

	data, readErr := os.ReadFile(sidecar)
	if readErr != nil {
		t.Fatalf("--json-out file was not written: %v", readErr)
	}

	var doc statsSidecarKeys
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("sidecar is not the stats JSON document: %v\n%s", err, data)
	}

	if doc.Configuration.Threshold != 3 || doc.Overview.FilesScanned != 2 || len(doc.TopClones) != 1 {
		t.Errorf("sidecar carries the wrong numbers: %+v", doc)
	}

	// The sidecar equals what `stats --format json` prints for the same tree.
	referenceOut, _, refErr := runJSONOutCommand(t, []string{
		"stats", "--format", "json", "-t", "3", "--no-actionability", dir,
	})
	if refErr != nil {
		t.Fatalf("reference stats --format json failed: %v", refErr)
	}

	var reference statsSidecarKeys
	if err := json.Unmarshal(referenceOut, &reference); err != nil {
		t.Fatalf("stats --format json stdout is not a JSON document: %v", err)
	}

	if !reflect.DeepEqual(doc, reference) {
		t.Errorf("sidecar %+v differs from stats --format json %+v", doc, reference)
	}
}

// TestStatsJSONOutRefusesTheOutputFilePath: the sidecar and --output-file
// naming one path would overwrite the primary report with the sidecar.
func TestStatsJSONOutRefusesTheOutputFilePath(t *testing.T) {
	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)

	target := filepath.Join(t.TempDir(), "report.txt")
	_, stderr, err := runJSONOutCommand(t, []string{
		"stats", "--output-file", target, "--json-out", target, "-t", "3", dir,
	})
	if err == nil {
		t.Fatal("--output-file and --json-out naming one path must be refused")
	}

	if got := ExitCodeForError(err); got != 2 {
		t.Errorf("exit code = %d, want 2 (validation); stderr: %s", got, stderr)
	}

	if _, statErr := os.Stat(target); !os.IsNotExist(statErr) {
		t.Error("the refused run must not create the shared file")
	}
}

// TestJSONOutDashIsRejectedEverywhere: "-" means stdout on many CLIs, but
// stdout carries the primary report here, so a sidecar written there would
// corrupt it. Every command that honors --json-out refuses it up front.
func TestJSONOutDashIsRejectedEverywhere(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	// A failing run leaves the sidecar behind in the package directory, where
	// it would fail every later run of this test; remove it on the way out.
	t.Cleanup(func() {
		_ = os.Remove("-")
	})

	tests := []struct {
		name string
		args []string
	}{
		{"run", []string{"--json-out", "-", dir}},
		{"check", []string{"check", "--baseline-path", baselinePath, "--json-out", "-", dir}},
		{"stats", []string{"stats", "--json-out", "-", dir}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, stderr, err := runJSONOutCommand(t, tt.args)
			if err == nil {
				t.Fatalf("--json-out - must be refused\nstderr: %s", stderr)
			}

			if got := ExitCodeForError(err); got != 2 {
				t.Errorf("exit code = %d, want 2 (validation); stderr: %s", got, stderr)
			}

			if !strings.Contains(string(stderr), "stdout") || !strings.Contains(string(stderr), "--json-out -") {
				t.Errorf("the refusal must name --json-out - and stdout; stderr: %s", stderr)
			}

			if _, statErr := os.Stat("-"); !os.IsNotExist(statErr) {
				t.Error("a file named \"-\" was created")
			}
		})
	}
}

// TestDrainMatchesStopsOnCancel pins the interrupt path of a --json-out run:
// once the run is cancelled the drain stops waiting for the search and
// reports the cancellation, so the exit stays 130 instead of hanging.
func TestDrainMatchesStopsOnCancel(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	matches := make(chan syntax.Match)

	got, err := drainMatches(ctx, matches)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("drainMatches on a cancelled run returned error %v, want context.Canceled", err)
	}

	if got != nil {
		t.Errorf("drainMatches on a cancelled run returned %d matches, want none", len(got))
	}
}
