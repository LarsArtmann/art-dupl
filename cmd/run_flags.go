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
	"github.com/LarsArtmann/art-dupl/internal/utils"
	"github.com/LarsArtmann/art-dupl/printer"
	"github.com/LarsArtmann/art-dupl/printer/actionability"
	"github.com/LarsArtmann/art-dupl/syntax"
	"github.com/charmbracelet/x/term"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/spf13/cobra"
)

// wrapAnalysisError annotates an analysis error with context about the paths
// being analyzed.
func wrapAnalysisError(err error, paths []string) error {
	return errors.Annotatef(err, errorfamily.Orchestration, "analysis.failed", "analysis failed for paths %v", paths)
}

// setDetectionMethods parses and sets detection methods from flag value.
func setDetectionMethods(appConfig *config.Config, detectionMethods string) error {
	parsedMethods, err := config.ParseDetectionMethods(detectionMethods)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Rejection,
			"usage.detection_methods",
			"invalid detection methods %q",
			detectionMethods,
		)
	}

	appConfig.DetectionMethods = parsedMethods

	return nil
}

// parseOutputFormat reads the output-format flags from the cobra command and
// returns the corresponding config.OutputFormat. Returns config.OutputFormatText
// when no format flag is set.
func parseOutputFormat(cmd *cobra.Command) config.OutputFormat {
	if v, _ := cmd.Flags().GetBool("html"); v {
		return config.OutputFormatHTML
	}

	if v, _ := cmd.Flags().GetBool("plumbing"); v {
		return config.OutputFormatPlumbing
	}

	if v, _ := cmd.Flags().GetBool("sarif"); v {
		return config.OutputFormatSARIF
	}

	if v, _ := cmd.Flags().GetBool("lsp"); v {
		return config.OutputFormatLSP
	}

	if v, _ := cmd.Flags().GetBool("simple-json"); v {
		return config.OutputFormatSimpleJSON
	}

	if v, _ := cmd.Flags().GetBool("json"); v {
		return config.OutputFormatJSON
	}

	return config.OutputFormatText
}

// runCmd implements Cobra command execution.
func runCmd(cmd *cobra.Command, args []string) error {
	if noColor, _ := cmd.Flags().GetBool("no-color"); noColor {
		_ = os.Setenv("NO_COLOR", "1")
	}

	sortBy, _ := cmd.Flags().GetString("sort")

	_, err := config.ParseSortCriteria(sortBy)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Rejection, "usage.sort", "invalid --sort value %q", sortBy)
	}

	mergedConfig, err := BuildConfigFromFlags(cmd, args)
	if err != nil {
		return err
	}

	mergedConfig.OutputFormat = parseOutputFormat(cmd)

	err = validateJSONOutTarget(cmd, mergedConfig.OutputFormat)
	if err != nil {
		return err
	}

	err = config.ValidateConfig(mergedConfig)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Rejection,
			"usage.config",
			"configuration validation failed (paths: %v)",
			mergedConfig.Paths,
		)
	}

	ctx := cmd.Context()

	ctx, cancel := utils.ApplyTimeout(ctx, mergedConfig.Timeout)
	//art-dupl:accept standard context cleanup idiom
	defer cancel()

	var timing *runTiming
	if enableTiming, _ := cmd.Flags().GetBool("timing"); enableTiming {
		timing, ctx = startRunTiming(ctx)
	}

	return dispatchAnalysis(ctx, cmd, mergedConfig, sortBy, timing)
}

// dispatchAnalysis routes to the appropriate analysis mode based on CLI flags.
// Handles --all (batch generation), --dump-tokens (token inspection), and the
// default standard-analysis path.
func dispatchAnalysis(
	ctx context.Context,
	cmd *cobra.Command,
	mergedConfig *config.Config,
	sortBy string,
	timing *runTiming,
) error {
	allFlag, _ := cmd.Flags().GetBool("all")
	outputDir, _ := cmd.Flags().GetString("output-dir")

	if allFlag {
		return runAllModes(ctx, mergedConfig, sortBy, outputDir, cmd.ErrOrStderr())
	}

	if dumpTokens, _ := cmd.Flags().GetBool("dump-tokens"); dumpTokens {
		return dumpTokensOutput(ctx, mergedConfig, os.Stdout, cmd.ErrOrStderr())
	}

	if listPatterns, _ := cmd.Flags().GetBool("list-patterns"); listPatterns {
		actionability.ListActionabilityPatterns(os.Stdout)

		return nil
	}

	if recommend, _ := cmd.Flags().GetBool("recommend-threshold"); recommend {
		return runRecommendThreshold(ctx, mergedConfig)
	}

	if diffReportPath, _ := cmd.Flags().GetString("diff-report"); diffReportPath != "" {
		useJSON, _ := cmd.Flags().GetBool("json")

		return runDiffReport(ctx, mergedConfig, diffReportPath, useJSON, cmd.ErrOrStderr())
	}

	return runStandardAnalysis(ctx, cmd, mergedConfig, sortBy, timing)
}

// runStandardAnalysis runs the default clone-detection pipeline and prints results.
func runStandardAnalysis(
	ctx context.Context,
	cmd *cobra.Command,
	mergedConfig *config.Config,
	sortBy string,
	timing *runTiming,
) error {
	tree := treeLabel(ctx, mergedConfig.Paths)

	duplChan, parseStats, _, genericDecls, err := executeAnalysis(
		ctx,
		mergedConfig,
		mergedConfig.Paths,
		mergedConfig.OutputFormat,
		cmd.ErrOrStderr(),
	)
	if err != nil {
		return wrapAnalysisError(err, mergedConfig.Paths)
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	// The output phase starts here: a --json-out run consumes the match stream
	// first in drainMatches, so the phase clock starts before that drain or
	// the wait for the search would be recorded nowhere.
	printStart := time.Now()

	// A second render target (--json-out) needs the match stream once more, so
	// the single analysis is buffered and replayed instead of re-run: the
	// crawl and detection phases are the expensive part, not rendering.
	jsonOut := jsonOutTarget(cmd)

	var matches []syntax.Match

	matchStream := (<-chan syntax.Match)(duplChan)

	if jsonOut != "" {
		matches, err = drainMatches(ctx, matchStream)
		if err != nil {
			// drainMatches only fails on cancellation; surface the bare context
			// error so the run keeps exit 130 instead of an analysis failure.
			return err
		}

		matchStream = replayMatches(ctx, matches)
	}

	metadata := newReportMetadata(mergedConfig, sortBy, tree)

	out, cleanup, err := openHTMLOutput(cmd, mergedConfig.OutputFormat)
	if err != nil {
		return err
	}

	if cleanup != nil {
		defer cleanup()
	}

	p := createPrinter(
		mergedConfig.OutputFormat,
		mergedConfig.Threshold,
		mergedConfig.DiffMode,
		metadata,
		GetVersion(),
	)(out, os.ReadFile)

	setJSONPrinterFilesCount(p, parseStats.FilesCount)

	if mergedConfig.RichText {
		if rts, ok := p.(printer.RichTextSetter); ok {
			rts.SetRichText(true)
		}
	}

	if mergedConfig.Explain {
		if es, ok := p.(printer.ExplainSetter); ok {
			es.SetExplain(true)
		}
	}

	setVersionFooter(p, tree)

	suppression := buildSuppressionConfig(mergedConfig)
	suppression.GenericDecls = genericDecls

	err = printDupls(
		ctx,
		p,
		os.ReadFile,
		matchStream,
		config.SortCriteria(sortBy),
		mergedConfig.OutputFormat,
		mergedConfig.Threshold,
		detectionMethodsToString(mergedConfig.DetectionMethods),
		mergedConfig.DetectionMode.IsSemantic(),
		suppression,
	)
	if err == nil && jsonOut != "" {
		err = writeJSONOut(
			ctx,
			mergedConfig,
			jsonOut,
			matches,
			tree,
			parseStats,
			sortBy,
			suppression,
			cmd.ErrOrStderr(),
		)
	}

	timing.recordPrintPhase(ctx, printStart)

	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"report.print",
			"failed to print duplicates (sortBy: %s, threshold: %d)",
			sortBy,
			mergedConfig.Threshold,
		)
	}

	// Human-readable channels only: machine formats (JSON, SARIF, plumbing,
	// CSV) keep a diagnostics-free stderr so downstream parsers of piped
	// output are never surprised.
	if mergedConfig.OutputFormat == config.OutputFormatText || mergedConfig.OutputFormat == config.OutputFormatHTML {
		suppression.AcceptDirectives.WarnDeadDirectives(cmd.ErrOrStderr())
		suppression.AcceptDirectives.WarnNearMissDirectives(cmd.ErrOrStderr())
	}

	timing.finish(ctx, cmd.ErrOrStderr())

	return nil
}

// buildDisabledPatternSet converts a list of pattern label strings to a set
// for O(1) lookup during actionability evaluation.
func buildDisabledPatternSet(labels []string) map[actionability.PatternLabel]bool {
	if len(labels) == 0 {
		return nil
	}

	set := make(map[actionability.PatternLabel]bool, len(labels))
	for _, label := range labels {
		set[actionability.PatternLabel(label)] = true
	}

	return set
}

// defaultHTMLReportPath is where the HTML report is auto-written when HTML
// output would go to a terminal and no --html-out is given. Raw HTML dumped
// on a terminal is unreadable, so the report goes to a file instead.
const defaultHTMLReportPath = "art-dupl-report.html"

// openHTMLOutput returns the output writer for the printer.
//
// Resolution order (HTML format only; other formats always get stdout):
//  1. --html-out set          → that file (explicit flag wins, no notice)
//  2. stdout is a terminal    → defaultHTMLReportPath + notice on stderr
//  3. stdout piped/redirected → stdout (script-friendly)
//
// When --html-out is set, it creates the file and returns a cleanup function
// to close it.
func openHTMLOutput(cmd *cobra.Command, format config.OutputFormat) (io.Writer, func(), error) {
	return resolveHTMLOutput(
		cmd,
		format,
		defaultHTMLReportPath,
		func() bool { return term.IsTerminal(os.Stdout.Fd()) },
		cmd.ErrOrStderr(),
	)
}

// resolveHTMLOutput is the testable core of openHTMLOutput: stdoutIsTTY is
// injected so tests can exercise the terminal branch without a real TTY.
func resolveHTMLOutput(
	cmd *cobra.Command,
	format config.OutputFormat,
	defaultPath string,
	stdoutIsTTY func() bool,
	stderr io.Writer,
) (io.Writer, func(), error) {
	if format != config.OutputFormatHTML {
		return os.Stdout, nil, nil
	}

	target, _ := cmd.Flags().GetString("html-out")
	auto := false

	if target == "" && stdoutIsTTY() {
		target, auto = defaultPath, true
	}

	if target == "" {
		return os.Stdout, nil, nil
	}

	if dir := filepath.Dir(target); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, nil, errors.Annotatef(
				err,
				errorfamily.Infrastructure,
				"report.output_dir",
				"creating HTML output directory %s",
				dir,
			)
		}
	}

	f, err := os.Create(target)
	if err != nil {
		return nil, nil, errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"report.html",
			"creating HTML output file %s",
			target,
		)
	}

	if auto {
		fmt.Fprintf(
			stderr,
			"stdout is a terminal: HTML report goes to %s (use --html-out <path> to override, or redirect stdout for pipe mode)\n",
			target,
		)
	}

	return f, func() { _ = f.Close() }, nil
}

// setJSONPrinterFilesCount sets the files count on a JSON printer if the printer is a JSON printer.
func setJSONPrinterFilesCount(p printer.Printer, filesCount int) {
	if jsonPrinter, ok := p.(*printer.JSONPrinter); ok {
		jsonPrinter.SetFilesCount(filesCount)
	}
}

// setVersionFooter stamps the effective build version and the scanned tree
// onto printers that implement the optional VersionFooterSetter and
// TreeIdentitySetter interfaces.
func setVersionFooter(p printer.Printer, tree string) {
	if vfs, ok := p.(printer.VersionFooterSetter); ok {
		vfs.SetVersionFooter(GetVersion())
	}

	if ts, ok := p.(printer.TreeIdentitySetter); ok {
		ts.SetTree(tree)
	}
}
