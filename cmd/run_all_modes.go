package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/LarsArtmann/art-dupl/config"
	errors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/printer"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
)

// runAllModes runs all detection methods and generates all output formats.
//
//nolint:funlen // Function orchestrates multi-format output generation
func runAllModes(ctx context.Context, cfg *config.Config, sortBy, outputDir string, stderr io.Writer) error {
	// Set detection methods to all available methods
	cfg.DetectionMethods = config.AllDetectionMethods()

	// Set output directory if not specified
	if outputDir == "" {
		outputDir = "reports/art-dupl"
	}

	err := os.MkdirAll(outputDir, 0o750)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"report.output_dir",
			"failed to create output directory %q (sortBy=%s)",
			outputDir,
			sortBy,
		)
	}

	fmt.Fprintf(
		stderr,
		"📂 Running all detection methods and generating all output formats in %s...\n",
		outputDir,
	)

	tree := treeLabel(ctx, cfg.Paths)

	// Run analysis once
	duplChan, parseStats, _, _, err := executeAnalysis(ctx, cfg, cfg.Paths, cfg.OutputFormat, stderr)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Orchestration,
			"analysis.failed",
			"analysis failed for paths %v (sortBy=%s, outputDir=%s)",
			cfg.Paths,
			sortBy,
			outputDir,
		)
	}

	// Check for cancellation after analysis completes
	if ctx.Err() != nil {
		return errors.Annotatef(
			ctx.Err(),
			errorfamily.Transient,
			"analysis.canceled",
			"context cancelled (sortBy=%s, outputDir=%s)",
			sortBy,
			outputDir,
		)
	}

	// Convert channel to slice for reuse
	var matches []syntax.Match
	for match := range duplChan {
		matches = append(matches, match)
	}

	// Generate all output formats
	formats := config.AllOutputFormats()
	sortByEnum := config.SortCriteria(sortBy)

	// Convert detection methods to comma-separated string
	detectionMethodStr := detectionMethodsToString(cfg.DetectionMethods)

	// Build suppression config once so all formats share a single AcceptedSet
	// cache (files scanned once instead of once-per-format).
	suppression := buildSuppressionConfig(cfg)

	for _, format := range formats {
		filename := filepath.Join(outputDir, "report."+string(format))

		err := writeFormatFile(
			ctx,
			cfg,
			matches,
			tree,
			parseStats,
			format,
			filename,
			sortByEnum,
			detectionMethodStr,
			suppression,
			stderr,
		)
		if err != nil {
			return errors.Annotatef(
				err,
				errorfamily.Infrastructure,
				"report.write",
				"write format file failed (format=%s, filename=%s, sortBy=%s, detectionMethod=%s)",
				format,
				filename,
				sortByEnum,
				detectionMethodStr,
			)
		}

		fmt.Fprintf(stderr, "  ✅ Generated %s\n", filename)
	}

	fmt.Fprintf(stderr, "\n✨ All formats generated successfully!\n")

	return nil
}

// writeFormatFile writes a single output format to a file.
func writeFormatFile(
	ctx context.Context,
	cfg *config.Config,
	matches []syntax.Match,
	tree string,
	parseStats job.ParseStats,
	format config.OutputFormat,
	filename string,
	sortByEnum config.SortCriteria,
	detectionMethodStr string,
	suppression SuppressionConfig,
	stderr io.Writer,
) error {
	// #nosec G304 -- filename is constructed from controlled config output dir and format
	file, err := os.Create(filename)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"report.write",
			"failed to create output file %q",
			filename,
			)
	}

	defer func() {
		closeErr := file.Close()
		if closeErr != nil {
			fmt.Fprintf(stderr, "warning: failed to close file %q: %v\n", filename, closeErr)
		}
	}()

	// Build metadata for HTML report
	metadata := newReportMetadata(cfg, sortByEnum.String(), tree)

	p := createPrinter(
		format,
		cfg.Threshold,
		cfg.DiffMode,
		metadata,
		GetVersion(),
	)(
		file,
		os.ReadFile,
	)

	setJSONPrinterFilesCount(p, parseStats.FilesCount)

	// The CSV report is the statistics report in CSV form. The stats printer
	// writes nothing unless it is told its format: with the zero value its
	// format switch matches no case, which left --all's report.csv at 0 bytes
	// while every other report was written.
	if sp, ok := p.(printer.StatsPrinter); ok {
		sp.ApplyStatsConfig(printer.StatsConfig{
			Format:              format,
			FilesCount:          parseStats.FilesCount,
			DetectionMethods:    detectionMethodStr,
			SemanticDetection:   cfg.DetectionMode.IsSemantic(),
			Timestamp:           time.Now().UTC().Format(time.RFC3339),
			TotalEstimatedLines: parseStats.LinesCount,
			Cache:               cacheMetricsFrom(parseStats.Cache),
		})
	}

	if cfg.RichText {
		if rts, ok := p.(printer.RichTextSetter); ok {
			rts.SetRichText(true)
		}
	}

	if cfg.Explain {
		if es, ok := p.(printer.ExplainSetter); ok {
			es.SetExplain(true)
		}
	}

	setVersionFooter(p, tree)

	err = printDupls(
		ctx,
		p,
		os.ReadFile,
		replayMatches(ctx, matches),
		sortByEnum,
		format,
		cfg.Threshold,
		detectionMethodStr,
		cfg.DetectionMode.IsSemantic(),
		suppression,
	)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"report.print",
			"failed to print %s format (filename=%s, sortBy=%s, detectionMethod=%s)",
			format,
			filename,
			sortByEnum,
			detectionMethodStr,
		)
	}

	return nil
}
