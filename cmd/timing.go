package cmd

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/syntax/golang"
	"github.com/dustin/go-humanize"
)

// maxTypeLoadRows caps how many per-module type-load rows the --timing report
// lists; the rest are counted.
const maxTypeLoadRows = 10

// typeLoadColumnWidth is the width of the module column of the --timing
// report; longer module roots are shortened in the middle.
const typeLoadColumnWidth = 44

// runTiming wraps one analysis run's stage collector with wall-clock phase
// recording, allocation counters, and the per-module type-load rows. A nil
// *runTiming is inert: every method tolerates nil so call sites never need a
// timing-enabled special case.
type runTiming struct {
	stages    *job.StageTiming
	startedAt time.Time
	memBefore runtime.MemStats

	// typeLoads holds one row per module whose types were loaded, in load
	// order. The observer that appends and finish that reads both run on the
	// run's goroutine, so it needs no lock.
	typeLoads []golang.TypeLoadReport
}

type runTimingContextKey struct{}

// startRunTiming begins timing a run and returns the context the analysis
// pipeline should use so its stages record into the collector and its type
// load can append rows.
func startRunTiming(ctx context.Context) (*runTiming, context.Context) {
	rt := &runTiming{stages: job.NewStageTiming(), startedAt: time.Now(), memBefore: job.ReadMemStats()}
	ctx = job.WithStageTiming(ctx, rt.stages)

	return rt, context.WithValue(ctx, runTimingContextKey{}, rt)
}

// runTimingFrom returns the run's timing collector, or nil when --timing is
// off.
func runTimingFrom(ctx context.Context) *runTiming {
	rt, _ := ctx.Value(runTimingContextKey{}).(*runTiming)

	return rt
}

// recordTypeLoad adds one module's finished type load to the --timing report.
func (rt *runTiming) recordTypeLoad(report golang.TypeLoadReport) {
	if rt != nil {
		rt.typeLoads = append(rt.typeLoads, report)
	}
}

// recordPrintPhase splits the output phase at the instant the match stream
// was drained: search-wait is the time the phase waited for the search, print
// is the formatting and writing after the last match arrived.
func (rt *runTiming) recordPrintPhase(ctx context.Context, start time.Time) {
	if rt == nil {
		return
	}

	end := time.Now()

	if drained, ok := rt.stages.Marked(job.MarkSearchDrained); ok && !drained.Before(start) {
		job.RecordStage(ctx, job.PhaseSearchWait, drained.Sub(start))
		job.RecordStage(ctx, job.PhasePrint, end.Sub(drained))

		return
	}

	job.RecordStage(ctx, job.PhasePrint, end.Sub(start))
}

// finish records the total wall time and prints the stage report, the
// per-module type-load rows, and the allocation and memory counters to w.
func (rt *runTiming) finish(ctx context.Context, w io.Writer) {
	if rt == nil {
		return
	}

	job.RecordStage(ctx, job.PhaseTotal, time.Since(rt.startedAt))

	var after runtime.MemStats
	runtime.ReadMemStats(&after)

	printStageTimingReport(w, rt.stages.Snapshot(), rt.typeLoads, &rt.memBefore, &after)
}

// timingStageOrder is the fixed presentation order of stage rows; stages not
// present in the snapshot are skipped.
var timingStageOrder = []string{ // static presentation table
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

// timingStageNotes explains what each row measures so the numbers cannot be
// misread (active time vs wall time, overlap).
var timingStageNotes = map[string]string{ // static presentation table
	job.StageCrawl:      "wall; includes back-pressure while feeding parsers",
	job.StageParse:      "active, summed across workers",
	job.StageSerialize:  "active",
	job.StageTreeBuild:  "active, excludes channel waits",
	job.PhaseTypeLoad:   "wall; go/packages type check (--type-aware/--suggest-generics)",
	job.PhaseIngest:     "wall; type-load + crawl+parse+serialize+build overlapped",
	job.PhaseSearch:     "wall; includes print back-pressure",
	job.PhaseSearchWait: "wall; output phase waiting for the search to finish",
	job.PhasePrint:      "wall; formatting and writing after the last match arrived",
	job.PhaseTotal:      "wall",
}

// formatStageDuration renders a stage duration for the --timing report.
// Sub-millisecond stages would render as "0s" via Round(time.Millisecond),
// which reads as missing instrumentation; they are real work, so they render
// as "<1ms" instead.
func formatStageDuration(d time.Duration) string {
	if d > 0 && d < time.Millisecond {
		return "<1ms"
	}

	return d.Round(time.Millisecond).String()
}

// printStageTimingReport writes the per-stage table, the per-module type-load
// rows, the per-pass rows, and the allocation and memory counters. Active
// stages sum goroutine-local time and can exceed the total when workers run in
// parallel; phase rows are wall-clock and can overlap where the pipeline
// streams concurrently. A stage recorded under a stage label (combined mode's
// two passes) lists one indented row per pass under its sum.
func printStageTimingReport(
	w io.Writer,
	stages map[string]time.Duration,
	typeLoads []golang.TypeLoadReport,
	before, after *runtime.MemStats,
) {
	_, _ = fmt.Fprintln(w, "⏱️  Stage timing:")
	_, _ = fmt.Fprintln(w, "     (parse/serialize/tree-build sum active time across workers; phases are wall and may overlap)")

	if hasPassRows(stages) {
		_, _ = fmt.Fprintln(w, "     (indented pass rows are one pass's share of the stage above them)")
	}

	for _, stage := range timingStageOrder {
		d, ok := stages[stage]
		//art-dupl:accept guard idiom shared across helpers (2026-10-16 self-scan)
		if !ok {
			continue
		}

		_, _ = fmt.Fprintf(w, "  %-12s %10s   %s\n", stage, formatStageDuration(d), timingStageNotes[stage])

		if stage == job.PhaseTypeLoad {
			printTypeLoadRows(w, typeLoads)
		}

		printPassRows(w, stage, stages)
	}

	objects := after.Mallocs - before.Mallocs
	bytes := after.TotalAlloc - before.TotalAlloc
	gcCycles := after.NumGC - before.NumGC

	var pause time.Duration
	if after.NumGC >= before.NumGC && len(after.PauseNs) > 0 {
		// PauseTotalNs is cumulative across the process lifetime, so the
		// delta is valid even when NumGC wraps uint32.
		pause = time.Duration(after.PauseTotalNs - before.PauseTotalNs)
	}

	_, _ = fmt.Fprintf(
		w,
		"  allocations: %d objects, %s total, %d GC cycles, %s GC pause\n",
		objects, humanize.IBytes(bytes), gcCycles, pause.Round(time.Microsecond),
	)

	if peak := peakResidentBytes(); peak > 0 {
		_, _ = fmt.Fprintf(w, "  peak memory: %s resident (process high-water mark)\n", humanize.IBytes(peak))
	}
}

// hasPassRows reports whether any stage of the snapshot was recorded under a
// stage label.
func hasPassRows(stages map[string]time.Duration) bool {
	for _, stage := range timingStageOrder {
		if passesOf(stage, stages) != nil {
			return true
		}
	}

	return false
}

// printPassRows lists the labeled sub-stages of stage under its row, one
// indented row per pass, sorted by name so the report does not depend on map
// order.
func printPassRows(w io.Writer, stage string, stages map[string]time.Duration) {
	for _, pass := range passesOf(stage, stages) {
		_, _ = fmt.Fprintf(w, "       %-12s %10s\n", pass, formatStageDuration(stages[job.LabeledStage(stage, pass)]))
	}
}

// passesOf returns the names of the passes stage was recorded under, sorted,
// or nil when the stage has no pass rows.
func passesOf(stage string, stages map[string]time.Duration) []string {
	var passes []string

	for name := range stages {
		if job.IsLabeledStage(name, stage) {
			passes = append(passes, name[len(stage)+2:len(name)-1])
		}
	}

	slices.Sort(passes)

	return passes
}

// printTypeLoadRows lists the per-module type loads under the type-load row,
// slowest first, with the share of each module's files that was typed.
func printTypeLoadRows(w io.Writer, typeLoads []golang.TypeLoadReport) {
	if len(typeLoads) == 0 {
		return
	}

	rows := slices.Clone(typeLoads)
	slices.SortFunc(rows, func(a, b golang.TypeLoadReport) int {
		if order := cmp.Compare(b.Duration, a.Duration); order != 0 {
			return order
		}

		return strings.Compare(a.ModuleDir, b.ModuleDir)
	})

	shown := min(len(rows), maxTypeLoadRows)
	for _, row := range rows[:shown] {
		name := row.ModuleDir
		if name == "" {
			name = "(no module root)"
		}

		_, _ = fmt.Fprintf(w, "       %-*s %10s   %d/%d files typed\n",
			typeLoadColumnWidth, shortenStart(name, typeLoadColumnWidth),
			formatStageDuration(row.Duration), row.Loaded, row.Files)
	}

	if rest := len(rows) - shown; rest > 0 {
		_, _ = fmt.Fprintf(w, "       and %d more modules\n", rest)
	}
}

// shortenStart trims s to at most max runes by cutting its start, because
// the end of a module path is the part that names the module. The cut is
// marked with a leading ellipsis.
func shortenStart(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max || max < 2 {
		return s
	}

	return "…" + string(runes[len(runes)-(max-1):])
}
