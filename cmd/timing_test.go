package cmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/printer"
	"github.com/LarsArtmann/art-dupl/syntax"
	"github.com/LarsArtmann/art-dupl/syntax/golang"
)

// TestTimingFlagPrintsStageReport verifies the --timing flag produces a
// stderr report covering every pipeline stage and phase plus allocation
// counters.
func TestTimingFlagPrintsStageReport(t *testing.T) {
	tmpDir := t.TempDir()

	createDuplicateTestFiles(t, tmpDir)

	cmd := NewRootCommand()
	AddFlags(cmd)
	cmd.SetArgs([]string{flagKeyThreshold, "10", "--timing", "--quiet", tmpDir})

	buf := &bytes.Buffer{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("runCmd() error = %v", err)
	}

	out := buf.String()

	for _, want := range []string{
		"Stage timing:",
		"crawl",
		"parse",
		"serialize",
		"tree-build",
		"ingest",
		"search",
		"search-wait",
		"print",
		"total",
		"allocations:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("timing report missing %q\nreport:\n%s", want, out)
		}
	}

	// Windows exposes no portable high-water mark, so the row is omitted there.
	if runtime.GOOS != "windows" {
		peak := timingReportValue(out, "peak memory:")
		if peak == "" {
			t.Errorf("timing report missing the peak memory row:\n%s", out)
		}

		if peak == "0 B" {
			t.Errorf("peak memory row reports no resident memory:\n%s", out)
		}
	}
}

// timingReportValue returns the text that follows a row label in the timing
// report, or "" when the report has no such row.
func timingReportValue(report, label string) string {
	for line := range strings.SplitSeq(report, "\n") {
		if value, found := strings.CutPrefix(strings.TrimSpace(line), label); found {
			return strings.TrimSpace(value)
		}
	}

	return ""
}

// hasTimingRow reports whether the timing report has a stage row for stage.
func hasTimingRow(report, stage string) bool {
	for line := range strings.SplitSeq(report, "\n") {
		if strings.HasPrefix(line, "  "+stage+" ") {
			return true
		}
	}

	return false
}

// timingSubRow reports whether the timing report lists label as a sub-row of
// base: a row indented under the base stage's row, before the next stage.
func timingSubRow(report, base, label string) bool {
	lines := strings.Split(report, "\n")

	inBase := false
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "  "+base+" "):
			inBase = true
		case strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "       "):
			inBase = false
		case inBase && strings.HasPrefix(strings.TrimSpace(line), label+" "):
			return true
		}
	}

	return false
}

// TestTimingJSONOutRunRecordsSearchWait pins that a --json-out run files the
// wait for the search under search-wait: the drain of the match stream is
// where such a run waits, and it belongs to the output phase. The phase used
// to start after the drain, so the wait was recorded nowhere.
func TestTimingJSONOutRunRecordsSearchWait(t *testing.T) {
	tmpDir := t.TempDir()

	createDuplicateTestFiles(t, tmpDir)

	cmd := NewRootCommand()
	AddFlags(cmd)
	cmd.SetArgs([]string{
		flagKeyThreshold, "10", "--timing", "--quiet",
		"--json-out", filepath.Join(t.TempDir(), "report.json"), tmpDir,
	})

	buf := &bytes.Buffer{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("runCmd() error = %v", err)
	}

	out := buf.String()

	if !hasTimingRow(out, job.PhaseSearchWait) {
		t.Errorf("--json-out run recorded no search-wait row:\n%s", out)
	}

	if !hasTimingRow(out, job.PhasePrint) {
		t.Errorf("--json-out run recorded no print row:\n%s", out)
	}
}

// TestTimingDisabledByDefault verifies no timing output appears without the
// flag, so default runs stay clean.
func TestTimingDisabledByDefault(t *testing.T) {
	tmpDir := t.TempDir()

	createDuplicateTestFiles(t, tmpDir)

	cmd := NewRootCommand()
	AddFlags(cmd)
	cmd.SetArgs([]string{flagKeyThreshold, "10", "--quiet", tmpDir})

	buf := &bytes.Buffer{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("runCmd() error = %v", err)
	}

	if strings.Contains(buf.String(), "Stage timing") {
		t.Errorf("timing report printed without --timing:\n%s", buf.String())
	}
}

func TestPrintStageTimingReportRowOrder(t *testing.T) {
	stages := map[string]time.Duration{
		job.StageCrawl:      10 * time.Millisecond,
		job.StageParse:      100 * time.Millisecond,
		job.StageSerialize:  30 * time.Millisecond,
		job.StageTreeBuild:  20 * time.Millisecond,
		job.PhaseTypeLoad:   400 * time.Millisecond,
		job.PhaseIngest:     500 * time.Millisecond,
		job.PhaseSearch:     50 * time.Millisecond,
		job.PhaseSearchWait: 40 * time.Millisecond,
		job.PhasePrint:      5 * time.Millisecond,
		job.PhaseTotal:      time.Second,
	}

	var (
		before runtime.MemStats
		after  runtime.MemStats
	)

	buf := &bytes.Buffer{}
	printStageTimingReport(buf, stages, nil, &before, &after)

	out := buf.String()

	rows := []string{
		job.StageCrawl,
		job.StageParse,
		job.StageSerialize,
		job.StageTreeBuild,
		job.PhaseTypeLoad,
		job.PhaseIngest,
		job.PhaseSearch,
		job.PhaseSearchWait,
		job.PhasePrint,
		job.PhaseTotal,
	}

	lineOf := make(map[string]int, len(rows))

	for i, line := range strings.Split(out, "\n") {
		for _, stage := range rows {
			if strings.HasPrefix(line, "  "+stage+" ") {
				lineOf[stage] = i
			}
		}
	}

	for i, stage := range rows {
		if _, ok := lineOf[stage]; !ok {
			t.Fatalf("stage row %q missing from report:\n%s", stage, out)
		}

		if i > 0 && lineOf[stage] <= lineOf[rows[i-1]] {
			t.Errorf("stage %q printed before %q:\n%s", rows[i-1], stage, out)
		}
	}
}

// TestPrintStageTimingReportListsPassRowsUnderTheirStage requires the
// labeled sub-rows of a stage under that stage's row, label-sorted, and never
// under a later stage.
func TestPrintStageTimingReportListsPassRowsUnderTheirStage(t *testing.T) {
	stages := map[string]time.Duration{
		job.StageCrawl: 10 * time.Millisecond,
		job.StageParse: 150 * time.Millisecond,
		job.LabeledStage(job.StageParse, "type-erased"): 70 * time.Millisecond,
		job.LabeledStage(job.StageParse, "type-aware"):  80 * time.Millisecond,
		job.StageSerialize: 30 * time.Millisecond,
		job.LabeledStage(job.StageTreeBuild, "orphan"): time.Millisecond,
	}

	var (
		before runtime.MemStats
		after  runtime.MemStats
	)

	buf := &bytes.Buffer{}
	printStageTimingReport(buf, stages, nil, &before, &after)

	out := buf.String()
	lines := strings.Split(out, "\n")

	lineOf := func(needle string) int {
		t.Helper()

		for i, line := range lines {
			if strings.HasPrefix(line, needle) {
				return i
			}
		}

		return -1
	}

	parse := lineOf("  " + job.StageParse + " ")
	aware := lineOf("       type-aware ")
	erased := lineOf("       type-erased ")
	serialize := lineOf("  " + job.StageSerialize + " ")

	if parse < 0 || aware < 0 || erased < 0 || serialize < 0 {
		t.Fatalf("stage or pass rows missing from report:\n%s", out)
	}

	if !(parse < aware && aware < erased && erased < serialize) {
		t.Errorf("pass rows must follow the parse row, type-aware first, before serialize:\n%s", out)
	}

	if lineOf("orphan") >= 0 || lineOf("(indented pass rows") >= 0 {
		t.Errorf("a sub-row whose stage is absent must not print, nor may the pass-row header:\n%s", out)
	}

	stages[job.LabeledStage(job.StageParse, "type-erased")] = 0
	withPasses := &bytes.Buffer{}
	printStageTimingReport(withPasses, stages, nil, &before, &after)

	if !strings.Contains(withPasses.String(), "(indented pass rows are one pass's share of the stage above them)") {
		t.Errorf("a report with pass rows must explain them:\n%s", withPasses.String())
	}

	if strings.Count(out, "(parse/serialize/tree-build sum active time across workers;") != 1 {
		t.Errorf("the report header must print once:\n%s", out)
	}
}

func TestFormatStageDuration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   time.Duration
		want string
	}{
		{"zero stays 0s", 0, "0s"},
		{"sub-millisecond is real work", 350 * time.Microsecond, "<1ms"},
		{"exactly 1ms", time.Millisecond, "1ms"},
		{"milliseconds", 42 * time.Millisecond, "42ms"},
		{"seconds", 2 * time.Second, "2s"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := formatStageDuration(tc.in); got != tc.want {
				t.Errorf("formatStageDuration(%v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TestRecordPrintPhaseSplitsWaitFromFormat feeds the output phase from a
// search that finishes late: the wait for it must land in search-wait, and
// print must hold only the work done after the last match arrived.
func TestRecordPrintPhaseSplitsWaitFromFormat(t *testing.T) {
	timing, ctx := startRunTiming(context.Background())

	const searchDelay = 40 * time.Millisecond

	matches := make(chan syntax.Match)
	go func() {
		time.Sleep(searchDelay)
		close(matches)
	}()

	printStart := time.Now()
	err := printDupls(
		ctx,
		printer.NewText(io.Discard, os.ReadFile),
		os.ReadFile,
		matches,
		config.SortBySize,
		config.OutputFormatText,
		5,
		"art-dupl",
		true,
		SuppressionConfig{},
	)
	if err != nil {
		t.Fatalf("printDupls() error = %v", err)
	}

	timing.recordPrintPhase(ctx, printStart)

	stages := timing.stages.Snapshot()
	wait := stages[job.PhaseSearchWait]
	formatting := stages[job.PhasePrint]

	if wait < searchDelay-10*time.Millisecond {
		t.Errorf("search-wait = %v, want about the %v the search took to finish", wait, searchDelay)
	}

	if formatting >= searchDelay-10*time.Millisecond {
		t.Errorf("print = %v, want only the formatting after the last match arrived", formatting)
	}
}

// TestRecordPrintPhaseWithoutDrainMarkKeepsWholePhase covers a caller that
// prints without draining the match stream through printDupls: no mark exists,
// so print spans the whole phase and no search-wait row is written.
func TestRecordPrintPhaseWithoutDrainMarkKeepsWholePhase(t *testing.T) {
	timing, ctx := startRunTiming(context.Background())

	start := time.Now()
	time.Sleep(5 * time.Millisecond)
	timing.recordPrintPhase(ctx, start)

	stages := timing.stages.Snapshot()

	if _, ok := stages[job.PhaseSearchWait]; ok {
		t.Errorf("search-wait row written without a drain mark:\n%v", stages)
	}

	if stages[job.PhasePrint] < 5*time.Millisecond {
		t.Errorf("print = %v, want the whole phase of at least 5ms", stages[job.PhasePrint])
	}
}

// TestPrintTypeLoadRows requires the per-module rows under the type-load
// phase: slowest module first, capped, with the file counts, and a readable
// name for a tree without a module root.
func TestPrintTypeLoadRows(t *testing.T) {
	rows := make([]golang.TypeLoadReport, 0, 13)
	for i := range 12 {
		rows = append(rows, golang.TypeLoadReport{
			ModuleDir: fmt.Sprintf("/mods/mod%02d", i),
			Files:     10 + i,
			Loaded:    9 + i,
			Duration:  time.Duration(i+1) * time.Second,
		})
	}

	rows = append(rows, golang.TypeLoadReport{Files: 3, Loaded: 3, Duration: 99 * time.Second})

	var (
		before runtime.MemStats
		after  runtime.MemStats
	)

	buf := &bytes.Buffer{}
	printStageTimingReport(buf, map[string]time.Duration{job.PhaseTypeLoad: 2 * time.Minute}, rows, &before, &after)

	out := buf.String()
	lines := strings.Split(out, "\n")

	lineOf := func(needle string) int {
		t.Helper()

		for i, line := range lines {
			if strings.Contains(line, needle) {
				return i
			}
		}

		return -1
	}

	slowest := lineOf("(no module root)")
	newest := lineOf("/mods/mod11")
	oldestShown := lineOf("/mods/mod03")

	if slowest < 0 || newest < 0 || oldestShown < 0 {
		t.Fatalf("module rows missing from report:\n%s", out)
	}

	if typeLoadRow := lineOf("type-load"); typeLoadRow < 0 || typeLoadRow > slowest {
		t.Errorf("module rows must follow the type-load row:\n%s", out)
	}

	if slowest > newest || newest > oldestShown {
		t.Errorf("module rows are not sorted slowest first:\n%s", out)
	}

	for _, want := range []string{"20/21 files typed", "and 3 more modules"} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}

	if lineOf("/mods/mod02") >= 0 {
		t.Errorf("report lists a module beyond the row cap:\n%s", out)
	}
}

func TestShortenStart(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{"short input stays", "short", 10, "short"},
		{"exact length stays", "abcdefghij", 10, "abcdefghij"},
		{"cut drops the start and keeps the end", "abcdefghij", 6, "…fghij"},
		{"too small a width keeps the input", "ab", 2, "ab"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := shortenStart(tc.in, tc.max)
			if got != tc.want {
				t.Errorf("shortenStart(%q, %d) = %q, want %q", tc.in, tc.max, got, tc.want)
			}

			if width := len([]rune(got)); width > tc.max {
				t.Errorf("shortenStart(%q, %d) = %q is %d runes wide", tc.in, tc.max, got, width)
			}
		})
	}
}

// writeGoModule writes a one-file Go module into dir.
func writeGoModule(t *testing.T, dir string) {
	t.Helper()

	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}

	goMod := fmt.Sprintf("module example.com/%s\n\ngo 1.27\n", filepath.Base(dir))
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatalf("write main.go: %v", err)
	}
}

// TestTimingListsEveryTypeLoadModule runs --type-aware --timing over a tree
// with two Go modules and requires one row per module under the type-load
// phase: on a 41-module tree that phase used to be a single two-hour number.
func TestTimingListsEveryTypeLoadModule(t *testing.T) {
	root := t.TempDir()

	for _, mod := range []string{"alpha", "beta"} {
		writeGoModule(t, filepath.Join(root, mod))
	}

	cmd := NewRootCommand()
	AddFlags(cmd)
	cmd.SetArgs([]string{"--type-aware", "--timing", "--quiet", root})

	buf := &bytes.Buffer{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("runCmd() error = %v", err)
	}

	out := buf.String()

	for _, want := range []string{"type-load", "alpha", "beta", "1/1 files typed"} {
		if !strings.Contains(out, want) {
			t.Errorf("timing report missing %q\nreport:\n%s", want, out)
		}
	}

	moduleRows := 0
	for line := range strings.SplitSeq(out, "\n") {
		if strings.Contains(line, "files typed") && !strings.Contains(line, "🔍") {
			moduleRows++
		}
	}

	if moduleRows != 2 {
		t.Errorf("got %d module rows, want 2\nreport:\n%s", moduleRows, out)
	}

	// The same load also prints one progress tick per finished module.
	ticks := 0
	for line := range strings.SplitSeq(out, "\n") {
		if strings.HasPrefix(line, "🔍") && strings.Contains(line, "files typed") {
			ticks++
		}
	}

	if ticks != 2 {
		t.Errorf("got %d progress ticks, want 2\noutput:\n%s", ticks, out)
	}
}

// TestTimingCombinedModeRecordsIngestAndPassRows runs combined mode with
// --timing and requires the ingest row (the phase the type load sits in, which
// combined mode used not to record at all) and one sub-row per pass under the
// parse, serialize and tree-build stages, whose sums span both passes.
func TestTimingCombinedModeRecordsIngestAndPassRows(t *testing.T) {
	root := t.TempDir()

	for _, mod := range []string{"alpha", "beta"} {
		writeGoModule(t, filepath.Join(root, mod))
	}

	cmd := NewRootCommand()
	AddFlags(cmd)
	cmd.SetArgs([]string{"--type-aware", "--suggest-generics", "--timing", "--quiet", root})

	buf := &bytes.Buffer{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("runCmd() error = %v", err)
	}

	out := buf.String()

	for _, stage := range []string{job.PhaseTypeLoad, job.PhaseIngest, job.PhaseSearch, job.PhaseTotal} {
		if !hasTimingRow(out, stage) {
			t.Errorf("combined mode timing report has no %q row:\n%s", stage, out)
		}
	}

	for _, stage := range []string{job.StageParse, job.StageSerialize, job.StageTreeBuild} {
		for _, pass := range []string{"type-aware", "type-erased"} {
			if !timingSubRow(out, stage, pass) {
				t.Errorf("no %q row under %q; the two passes must be told apart:\n%s", pass, stage, out)
			}
		}
	}

	if timingSubRow(out, job.StageCrawl, "type-aware") {
		t.Errorf("the crawl runs once for both passes and has no pass rows:\n%s", out)
	}
}
