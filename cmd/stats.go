package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/LarsArtmann/art-dupl/config"
	errors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/utils"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/printer"
	"github.com/LarsArtmann/art-dupl/printer/stats"
	"github.com/LarsArtmann/art-dupl/syntax"
	"github.com/LarsArtmann/gogenfilter/v3"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/spf13/cobra"
)

// NewStatsCommand creates the stats command.
func NewStatsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats [flags] [paths...]",
		Short: "Show aggregated duplication statistics",
		Long: "Prints comprehensive duplication statistics: clone counts, token totals, and file impact metrics in text, JSON, or CSV format." +
			" With --incremental, also reports this run's AST-cache effectiveness (hit rate, memory hits, entry count).",
		Args: cobra.ArbitraryArgs,
		RunE: runStats,
	}

	addSharedFlags(cmd)
	addIncrementalFlags(cmd)

	// Stats-specific: output format
	cmd.Flags().String("format", "text", "output format: text, json, csv (default: text)")
	cmd.Flags().String("output-file", "", "write stats output to file instead of stdout")
	addJSONOutFlag(cmd)

	return cmd
}

// applyFilterStats applies filter statistics to the stats config.
func applyFilterStats(sp printer.StatsPrinter, filterStats *FilterStats) {
	if filterStats == nil {
		return
	}

	totalFiltered := filterStats.TotalFiltered()
	if totalFiltered <= 0 {
		return
	}

	breakdown := make(map[string]int)

	for _, reason := range gogenfilter.AllFilterReasons() {
		if reason == "not_filtered" {
			continue
		}

		count := filterStats.FilteredBy(string(reason))
		if count > 0 {
			breakdown[string(reason)] = count
		}
	}

	sp.SetFilterStats(totalFiltered, breakdown)

	sourceBreakdown := filterStats.SourceBreakdown()
	if len(sourceBreakdown) > 0 {
		sp.SetFilterSourceStats(sourceBreakdown)
	}
}

// runStats implements the stats command.
//

func runStats(c *cobra.Command, arguments []string) error {
	ctx := c.Context()
	formatStr, _ := c.Flags().GetString("format")
	outputFile, _ := c.Flags().GetString("output-file")
	sidecarTarget := jsonOutTarget(c)

	if err := rejectStdoutJSONOut(c); err != nil {
		return err
	}

	// The sidecar would overwrite the primary report.
	if sidecarTarget != "" && outputFile != "" {
		err := rejectSameDestination(sidecarTarget, "--output-file", outputFile, "give --json-out its own file")
		if err != nil {
			return err
		}
	}

	// Parse and validate format
	format, err := config.ParseOutputFormat(formatStr)
	if err != nil {
		return errors.Annotate(err, errorfamily.Rejection, "usage.output_format", "invalid format value")
	}

	mergedConfig, err := BuildConfigFromFlags(c, arguments)
	if err != nil {
		return err
	}

	// Add timeout context if specified
	var cancel context.CancelFunc

	ctx, cancel = utils.ApplyTimeout(ctx, mergedConfig.Timeout)
	defer cancel()

	// Start profiling for timing
	startProfile := job.StartProfile()

	// Run analysis
	duplChan, parseStats, filterStats, _, err := executeAnalysis(
		ctx,
		mergedConfig,
		mergedConfig.Paths,
		format,
		c.ErrOrStderr(),
	)
	if err != nil {
		return wrapAnalysisError(err, mergedConfig.Paths)
	}

	// End profiling
	endProfile := job.EndProfile(startProfile)
	duration := endProfile.Duration

	// Create stats printer
	writer, cleanup, err := createOutputWriter(outputFile, c.ErrOrStderr())
	if err != nil {
		return err
	}

	defer cleanup()

	p := stats.NewStats(writer, os.ReadFile, mergedConfig.Threshold)

	// Build groups from matches and print
	groups := printer.BuildCloneGroups(duplChan)
	groups = printer.EliminateOverlaps(groups)
	groups = syntax.DeduplicateMemberSets(os.ReadFile, groups)
	keys := getSortedKeys(groups, config.SortByHash)

	err = printStatsReport(p, format, mergedConfig, parseStats, filterStats, duration, groups, keys)
	if err != nil {
		return err
	}

	// A second render of the same groups, never a second scan: the sidecar is
	// the JSON statistics document, whatever format the primary report has.
	if sidecarTarget != "" {
		err = writeStatsJSONOut(sidecarTarget, mergedConfig, parseStats, filterStats, duration, groups, keys)
		if err != nil {
			return err
		}
	}

	return nil
}

// printStatsReport renders one statistics report into p: the numbers of the
// run, every clone group, and the footer that emits the document for the
// machine formats.
func printStatsReport(
	p printer.Printer,
	format config.OutputFormat,
	cfg *config.Config,
	parseStats job.ParseStats,
	filterStats *FilterStats,
	duration time.Duration,
	groups map[string][][]*syntax.Node,
	keys []string,
) error {
	configureStatsPrinter(p, format, cfg, parseStats, filterStats, duration)

	err := printHeader(p, config.SortByHash, cfg.Threshold)
	if err != nil {
		return errors.Annotate(err, errorfamily.Infrastructure, "report.stats", "failed to print stats header")
	}

	err = printCloneGroups(p, os.ReadFile, groups, keys, config.SortByHash, cfg.DetectionMode.IsSemantic(),
		buildSuppressionConfig(cfg))
	if err != nil {
		return err
	}

	err = p.PrintFooter()
	if err != nil {
		return errors.Annotate(err, errorfamily.Infrastructure, "report.stats", "failed to print stats footer")
	}

	return nil
}

// writeStatsJSONOut renders the statistics JSON document into the --json-out
// file from the groups the command already built: the document
// `stats --format json` prints.
func writeStatsJSONOut(
	target string,
	cfg *config.Config,
	parseStats job.ParseStats,
	filterStats *FilterStats,
	duration time.Duration,
	groups map[string][][]*syntax.Node,
	keys []string,
) error {
	return writeJSONOutFile(target, func(file *os.File) error {
		return printStatsReport(
			stats.NewStats(file, os.ReadFile, cfg.Threshold),
			config.OutputFormatJSON,
			cfg,
			parseStats,
			filterStats,
			duration,
			groups,
			keys,
		)
	})
}

// configureStatsPrinter applies stats configuration and filter stats to the printer.
func configureStatsPrinter(
	p printer.Printer,
	format config.OutputFormat,
	mergedConfig *config.Config,
	parseStats job.ParseStats,
	filterStats *FilterStats,
	duration time.Duration,
) {
	detectionMethodStr := detectionMethodsToString(mergedConfig.DetectionMethods)

	sp, ok := p.(printer.StatsPrinter)
	if !ok {
		return
	}

	sp.ApplyStatsConfig(printer.StatsConfig{
		Format:              format,
		FilesCount:          parseStats.FilesCount,
		DetectionMethods:    detectionMethodStr,
		SemanticDetection:   mergedConfig.DetectionMode.IsSemantic(),
		Timestamp:           time.Now().UTC().Format(time.RFC3339),
		AnalysisDuration:    duration,
		TotalEstimatedLines: parseStats.LinesCount,
		Cache:               cacheMetricsFrom(parseStats.Cache),
	})

	applyFilterStats(sp, filterStats)
}

// cacheMetricsFrom converts this run's incremental-cache statistics into the
// printer-boundary view, computing the hit rate. Returns nil when the run did
// not use the incremental cache so output sections are skipped entirely.
func cacheMetricsFrom(stats *job.RunCacheStats) *printer.CacheMetrics {
	if stats == nil {
		return nil
	}

	metrics := &printer.CacheMetrics{
		Hits:       int64(stats.Hits),
		Misses:     int64(stats.Misses),
		MemoryHits: stats.MemoryHits,
		Entries:    stats.Entries,
	}

	if total := stats.Hits + stats.Misses; total > 0 {
		metrics.HitRatePct = float64(stats.Hits) / float64(total) * 100
	}

	return metrics
}

// parseDuration parses a duration string using time package.
func parseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s) //nolint:wrapcheck // Simple pass-through for time.ParseDuration
}

// createOutputWriter returns an io.Writer for stats output.
// If filename is empty, it returns os.Stdout with a no-op cleanup.
// Otherwise it creates the file and returns a cleanup function that closes it.
func createOutputWriter(filename string, stderr io.Writer) (io.Writer, func(), error) {
	if filename == "" {
		return os.Stdout, func() {}, nil
	}

	// #nosec G304 -- user-controlled output path
	f, err := os.Create(filename)
	if err != nil {
		return nil, nil, errors.Annotate(
			err,
			errorfamily.Infrastructure,
			"report.write",
			"failed to create output file",
		)
	}

	cleanup := func() {
		closeErr := f.Close()
		if closeErr != nil {
			fmt.Fprintf(stderr, "warning: failed to close file %q: %v\n", filename, closeErr)
		}
	}

	return f, cleanup, nil
}
