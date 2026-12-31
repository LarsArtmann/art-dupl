package cmd

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/pkg/logger"
	"github.com/LarsArtmann/art-dupl/syntax/golang"
)

// maxSkippedTypeFiles caps how many files without type information the
// verbose summary lists; the rest are counted.
const maxSkippedTypeFiles = 10

// typeLoadOptions configures one type-information load.
type typeLoadOptions struct {
	// eraseHash loads the data for --suggest-generics: variable types are
	// collected but not encoded into the identifier hash.
	eraseHash bool

	// verbose lists the files that got no type information once the load
	// ends.
	verbose bool

	// workers is how many modules load their type information at once.
	workers int
}

// typeLoadProgress turns the loader's per-module reports into stderr output:
// one line per finished module load, so the longest phase of a type-aware run
// shows progress, and under --verbose the files that got no type information.
type typeLoadProgress struct {
	stderr  io.Writer
	label   string
	verbose bool
	skipped []golang.SkippedTypeFile

	// timing receives one row per module for the --timing report; nil when
	// --timing is off.
	timing *runTiming
}

// newTypeLoadProgress returns the progress reporter for one load. label names
// the mode in every line it prints.
func newTypeLoadProgress(ctx context.Context, stderr io.Writer, label string, opts typeLoadOptions) *typeLoadProgress {
	return &typeLoadProgress{
		stderr:  stderr,
		label:   label,
		verbose: opts.verbose,
		timing:  runTimingFrom(ctx),
	}
}

// observer is passed to golang.LoadTypeAwareDataWithObserver.
func (p *typeLoadProgress) observer(report golang.TypeLoadReport) {
	p.skipped = append(p.skipped, report.Skipped...)
	p.timing.recordTypeLoad(report)

	module := report.ModuleDir
	if module == "" {
		module = "no module root"
	}

	fmt.Fprintf(
		p.stderr,
		"🔍 %s: %d/%d files typed in %s (%s)\n",
		p.label,
		report.Loaded,
		report.Files,
		report.Duration.Round(time.Millisecond),
		module,
	)
}

// reportSkipped prints the verbose summary of files that carry no type
// information. go/packages says nothing about them, so without this list a
// file silently drops out of every type-aware verdict.
func (p *typeLoadProgress) reportSkipped() {
	if !p.verbose || len(p.skipped) == 0 {
		return
	}

	fmt.Fprintf(
		p.stderr,
		"🔍 %s: %d file(s) carry no type information and are analyzed without it:\n",
		p.label,
		len(p.skipped),
	)

	shown := min(len(p.skipped), maxSkippedTypeFiles)
	for _, file := range p.skipped[:shown] {
		fmt.Fprintf(p.stderr, "     %s: %s\n", file.Path, file.Reason)
	}

	if rest := len(p.skipped) - shown; rest > 0 {
		fmt.Fprintf(p.stderr, "     and %d more\n", rest)
	}
}

// typeLoadLabel names the mode in the progress lines.
func typeLoadLabel(eraseHash bool) string {
	if eraseHash {
		return "Suggest-generics mode"
	}

	return "Type-aware mode"
}

// replayFiles hands an already-collected file list back to the pipeline on a
// fresh buffered channel after type-info loading drained the original stream.
func replayFiles(files []string) chan string {
	newChan := make(chan string, len(files))

	for _, f := range files {
		newChan <- f
	}

	close(newChan)

	return newChan
}

// collectFiles drains a files channel into a slice, aborting early when the
// context is canceled. The combined mode uses it to crawl once and replay the
// file list for both detection passes.
func collectFiles(ctx context.Context, filesChan chan string) []string {
	var allFiles []string

	for file := range filesChan {
		if ctx.Err() != nil {
			return allFiles
		}

		allFiles = append(allFiles, file)
	}

	return allFiles
}

// loadTypeAwareData drains the files channel, loads type-checking data via
// go/packages, and returns the type-aware data map and a new channel that
// replays all collected files (both .go and .templ) for the subsequent
// parsing phase.
//
// This is a blocking operation: the entire file set must be known before
// go/packages can resolve imports and type-check.
func loadTypeAwareData(
	ctx context.Context,
	filesChan chan string,
	stderr io.Writer,
	opts typeLoadOptions,
) (golang.TypeAwareData, chan string) {
	allFiles := collectFiles(ctx, filesChan)
	typeData := loadGoFilesTypeData(ctx, stderr, allFiles, typeLoadLabel(opts.eraseHash), opts)

	return typeData, replayFiles(allFiles)
}

// loadGoFilesTypeData loads type-checking data for the .go files of a crawled
// file list via go/packages, reporting progress under label and recording
// the type-load phase. It returns nil when there is no Go file to load or the
// load failed; the caller then analyzes without type information.
func loadGoFilesTypeData(
	ctx context.Context,
	stderr io.Writer,
	allFiles []string,
	label string,
	opts typeLoadOptions,
) golang.TypeAwareData {
	goFiles := goFilesOnly(allFiles)
	if len(goFiles) == 0 {
		return nil
	}

	fmt.Fprintf(stderr, "🔍 %s: loading type information for %d Go files...\n", label, len(goFiles))

	progress := newTypeLoadProgress(ctx, stderr, label, opts)

	typeLoadStart := time.Now()

	typeData, err := golang.LoadTypeAwareDataWithOptions(ctx, goFiles, golang.TypeLoadOptions{
		EraseHash: opts.eraseHash,
		Observer:  progress.observer,
		Workers:   opts.workers,
	})

	job.RecordStage(ctx, job.PhaseTypeLoad, time.Since(typeLoadStart))
	if err != nil {
		if ctx.Err() == nil {
			logger.Default.Error("type loading failed, falling back to syntax-only", "mode", label, "err", err)
		}

		typeData = nil
	}

	progress.reportSkipped()

	return typeData
}

// goFilesOnly keeps the Go source files of a crawled file list: go/packages
// loads types for .go files alone, and .templ files are analyzed without
// type information.
func goFilesOnly(files []string) []string {
	goFiles := make([]string, 0, len(files))

	for _, f := range files {
		if filepath.Ext(f) == ".go" {
			goFiles = append(goFiles, f)
		}
	}

	return goFiles
}
