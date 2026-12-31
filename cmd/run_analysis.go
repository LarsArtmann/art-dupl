package cmd

import (
	"context"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"github.com/LarsArtmann/art-dupl/cache"
	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/detection"
	"github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
)

// analysisCounterKey carries a per-run analysis counter in the context.
type analysisCounterKey struct{}

// withAnalysisCounter returns a context under which executeAnalysis counts
// every call into counter. Tests use it to pin that a command runs exactly
// one analysis, which is the promise --json-out rests on.
func withAnalysisCounter(ctx context.Context, counter *atomic.Int64) context.Context {
	return context.WithValue(ctx, analysisCounterKey{}, counter)
}

// countAnalysis records one analysis run when ctx carries a counter.
func countAnalysis(ctx context.Context) {
	if counter, ok := ctx.Value(analysisCounterKey{}).(*atomic.Int64); ok {
		counter.Add(1)
	}
}

// executeAnalysis runs the core duplicate analysis logic.
func executeAnalysis(
	ctx context.Context,
	cfg *config.Config,
	paths []string,
	outputFormat config.OutputFormat,
	stderr io.Writer,
) (chan syntax.Match, job.ParseStats, *FilterStats, map[string]int, error) {
	countAnalysis(ctx)

	err := validatePaths(paths, cfg.FilesFromStdin)
	if err != nil {
		return nil, job.ParseStats{}, nil, nil, errors.Annotate(
			err,
			errorfamily.Rejection,
			"usage.paths",
			"path validation failed",
		)
	}

	startProfile := startProfiling(stderr, cfg)

	filterParam, err := setupFilter(stderr, cfg)
	if err != nil {
		return nil, job.ParseStats{}, nil, nil, errors.Annotatef(
			err,
			errorfamily.Orchestration,
			"analysis.failed",
			"failed to setup filter (outputFormat: %s)",
			outputFormat,
		)
	}

	var filterStats *FilterStats = newTrackedFilterStats(filterParam, cfg)

	if cfg.DetectionMethods.IsHashOnly() {
		ch, ps, fs, err := executeHashOnlyAnalysis(ctx, cfg, paths, filterParam, filterStats, outputFormat, stderr)

		return ch, ps, fs, nil, err
	}

	if isCombinedTypeAndGenericsMode(cfg) {
		return executeCombinedAnalysis(ctx, cfg, paths, filterParam, filterStats, outputFormat, stderr)
	}

	ingestStart := time.Now()

	result := buildSuffixTree(buildParams{
		ctx:          ctx,
		paths:        paths,
		cfg:          cfg,
		filterParam:  filterParam,
		filterStats:  filterStats,
		outputFormat: outputFormat,
		stderr:       stderr,
	})
	job.RecordStage(ctx, job.PhaseIngest, time.Since(ingestStart))

	if result.err != nil {
		return nil, job.ParseStats{}, nil, nil, errors.Annotatef(
			result.err,
			errorfamily.Orchestration,
			"analysis.tree_build",
			"failed to build suffix tree for paths %v (outputFormat: %s)",
			paths,
			outputFormat,
		)
	}

	multiDetector := detection.NewMultiDetector(detection.Config{
		Methods:       cfg.DetectionMethods,
		Verbose:       cfg.Verbose,
		SearchWorkers: cfg.SearchWorkers,
	}, result.data, result.tree)

	duplChan := spawnCloneDetection(ctx, multiDetector, cfg.Threshold)

	endProfiling(cfg, startProfile)

	return duplChan, result.parseStats, filterStats, result.genericDecls, nil
}

// spawnCloneDetection starts a goroutine that drains clone matches from the detector.
func spawnCloneDetection(
	ctx context.Context,
	detector *detection.MultiDetector,
	threshold int,
) chan syntax.Match {
	duplChan := make(chan syntax.Match)

	// The search span starts when the search is launched, not when the
	// goroutine happens to run: under load that gap is a scheduler delay, and
	// the search row must cover the whole wait the output phase sees.
	searchStart := time.Now()

	go func() {
		defer close(duplChan)

		matches := detector.FindDuplOver(ctx, threshold)
		for match := range matches {
			select {
			case duplChan <- match:
			case <-ctx.Done():
				return
			}
		}

		job.RecordSpan(ctx, job.PhaseSearch, searchStart, time.Now())
	}()

	return duplChan
}

// printCacheStats reports cache effectiveness to stderr in verbose mode.
// Without this, hits/misses/mem-hits are tracked but never surfaced.
func printCacheStats(stderr io.Writer, cfg *config.Config, stats cache.Stats) {
	if !cfg.Verbose {
		return
	}

	_, _ = fmt.Fprintf(
		stderr,
		"📦 Cache: %d hits (%d in memory), %d misses, %d entries on disk\n",
		stats.Hits, stats.MemHits, stats.Misses, stats.Size,
	)
}
