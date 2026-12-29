package cmd

import (
	"fmt"
	"os"

	"github.com/LarsArtmann/art-dupl/baseline"
	"github.com/LarsArtmann/art-dupl/config"
	errors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/accept"
	"github.com/LarsArtmann/art-dupl/internal/utils"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/printer"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/spf13/cobra"
)

const baselinePathFlag = "baseline-path"

// ErrClonesFound is the sentinel for the `check` gate verdict: new clone
// groups were found relative to the baseline. It carries the Conflict family,
// which maps to exit 1 at the CLI boundary (exit 2 stays reserved for a
// wrong invocation).
var ErrClonesFound error = errorfamily.NewConflict("check.clones_found", "new clone groups found")

// NewBaselineCommand creates the `baseline` subcommand that snapshots the
// currently-detected clones into a baseline file for later CI comparison.
func NewBaselineCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "baseline [flags] [paths...]",
		Short: "Record accepted clones to a baseline file",
		Long: "Runs clone detection and writes every detected clone-group hash to a\n" +
			"baseline file. Subsequent `art-dupl check` runs report only clones whose\n" +
			"hash is NOT in this baseline (i.e. newly introduced duplication).",
		Args: cobra.ArbitraryArgs,
		RunE: runBaseline,
	}

	addSharedFlags(cmd)
	cmd.Flags().String(baselinePathFlag, baseline.DefaultBaselinePath, "path to write the baseline file")
	//art-dupl:accept cleanup/constructor call idiom (2026-10-16 self-scan)
	addTestInclusionFlags(cmd)

	return cmd
}

// NewCheckCommand creates the `check` subcommand that reports only new clones
// relative to a baseline, exiting non-zero if any are found. Designed for CI.
func NewCheckCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check [flags] [paths...]",
		Short: "Report clones new relative to a baseline (CI mode)",
		Long: "Runs clone detection and compares against the baseline. Only clones with\n" +
			"a hash not present in the baseline are reported. Exits with code 1 if any\n" +
			"new clones are found, 0 otherwise. Run `art-dupl baseline` first to create\n" +
			"the baseline.",
		Args: cobra.ArbitraryArgs,
		RunE: runCheck,
	}

	addSharedFlags(cmd)
	cmd.Flags().String(baselinePathFlag, baseline.DefaultBaselinePath, "path to the baseline file")
	cmd.Flags().Bool("json", false, "output new clones as JSON")
	addJSONOutFlag(cmd)
	cmd.Flags().Bool(baselineVersionMustMatchFlag, false,
		"refuse to compare when the baseline was recorded by a different analyzer identity "+
			"(algorithm revision + hash-affecting detection settings); protects CI from "+
			"whole-tree false alarms after an analyzer upgrade")
	addTestInclusionFlags(cmd)

	return cmd
}

// addTestInclusionFlags gives baseline/check the same test-file controls the
// root command has: a baseline recorded with a different test-inclusion
// mode than the check run silently mismatches, which defeats the CI gate.
func addTestInclusionFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("ignore-tests", false, "exclude *_test.go files from analysis entirely")
	cmd.Flags().Bool("include-tests", false, "override --ignore-tests and analyze test files normally")
}

func runBaseline(c *cobra.Command, arguments []string) error {
	ctx := c.Context()

	mergedConfig, err := BuildConfigFromFlags(c, arguments)
	if err != nil {
		return err
	}

	ctx, cancel := utils.ApplyTimeout(ctx, mergedConfig.Timeout)
	defer cancel()

	tree := lookupTreeIdentity(ctx, crawlRoot(mergedConfig.Paths))

	startProfile := job.StartProfile()

	duplChan, parseStats, filterStats, _, err := executeAnalysis(
		ctx, mergedConfig, mergedConfig.Paths, config.OutputFormatText, c.ErrOrStderr(),
	)
	if err != nil {
		return wrapAnalysisError(err, mergedConfig.Paths)
	}

	_ = job.EndProfile(startProfile)

	groups := printer.BuildCloneGroups(duplChan)
	groups = printer.EliminateOverlaps(groups)
	groups = syntax.DeduplicateMemberSets(os.ReadFile, groups)
	keys := getSortedKeys(groups, config.SortByHash)

	bf := baseline.NewFile(mergedConfig.Threshold)
	bf.SetAnalyzer(analyzerIdentity(mergedConfig))
	bf.SetTree(baseline.TreeIdentity{Rev: tree.rev, Dirty: tree.dirty})

	recorder := newBaselineRecorderPrinter(bf)

	// When recording a baseline, bypass accept directives so the baseline
	// captures ALL detected groups. If directives suppress groups during
	// recording, those groups are absent from the baseline; later removing
	// the directives would cause them to appear as "new" clones with no
	// audit trail. The baseline is the complete snapshot; directives are a
	// separate suppression mechanism checked at analysis time.
	recordingSuppression := buildSuppressionConfig(mergedConfig)
	recordingSuppression.AcceptDirectives = nil

	err = printCloneGroups(recorder, os.ReadFile, groups, keys, config.SortByHash,
		mergedConfig.DetectionMode.IsSemantic(),
		recordingSuppression)
	if err != nil {
		return errors.Annotate(err, errorfamily.Orchestration, "analysis.failed", "recording baseline")
	}

	path, _ := c.Flags().GetString(baselinePathFlag)

	err = bf.Save(path)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "baseline.write", "saving baseline to %s", path)
	}

	fmt.Fprintf(c.ErrOrStderr(),
		"Recorded %d clone groups (%d files, %d filtered) to %s\n",
		bf.Len(), parseStats.FilesCount, filteredCount(filterStats), path)

	if !mergedConfig.NoAcceptDirectives {
		fmt.Fprintf(c.ErrOrStderr(),
			"Note: baseline includes all groups regardless of %s directives.\n", accept.MarkerText)
	}

	return nil
}

func runCheck(c *cobra.Command, arguments []string) error {
	ctx := c.Context()

	path, _ := c.Flags().GetString(baselinePathFlag)
	if !baseline.Exists(path) {
		return errorfamily.Newf(errorfamily.Rejection, "usage.baseline_path",
			"baseline file %s not found; run `art-dupl baseline` first", path,
		)
	}

	if err := rejectStdoutJSONOut(c); err != nil {
		return err
	}

	// The sidecar would overwrite the very baseline this check reads.
	if target := jsonOutTarget(c); target != "" {
		err := rejectSameDestination(
			target,
			"the baseline this check compares against",
			path,
			"give --json-out its own file",
		)
		if err != nil {
			return err
		}
	}

	bf, err := baseline.Load(path)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "baseline.read", "loading baseline %s", path)
	}

	mergedConfig, err := BuildConfigFromFlags(c, arguments)
	if err != nil {
		return err
	}

	jsonPrimary, _ := c.Flags().GetBool("json")

	if mustMatch, _ := c.Flags().GetBool(baselineVersionMustMatchFlag); mustMatch {
		if err := ensureBaselineIdentityMatches(bf, mergedConfig, path); err != nil {
			return err
		}
	} else if !jsonPrimary {
		// Machine output keeps stderr clean; interactive runs are told why the
		// comparison may be meaningless (same convention as the accept-directive
		// warnings).
		warnIncomparableBaseline(c.ErrOrStderr(), bf, mergedConfig, path)
	}

	ctx, cancel := utils.ApplyTimeout(ctx, mergedConfig.Timeout)
	defer cancel()

	tree := treeLabel(ctx, mergedConfig.Paths)

	duplChan, parseStats, _, _, err := executeAnalysis(
		ctx, mergedConfig, mergedConfig.Paths, config.OutputFormatText, c.ErrOrStderr(),
	)
	if err != nil {
		return wrapAnalysisError(err, mergedConfig.Paths)
	}

	groups := printer.BuildCloneGroups(duplChan)
	groups = printer.EliminateOverlaps(groups)
	groups = syntax.DeduplicateMemberSets(os.ReadFile, groups)
	keys := getSortedKeys(groups, config.SortByHash)

	primary := printer.NewText(os.Stdout, os.ReadFile)
	if jsonPrimary {
		primary = printer.NewJSON(os.Stdout, os.ReadFile)
	}

	newCloneCount, err := printCheckReport(primary, bf, groups, tree, keys, mergedConfig, parseStats.FilesCount)
	if err != nil {
		return err
	}

	// A second render of the same groups, never a second scan: the sidecar is
	// the JSON document with the `baseline` block, for triage while stdout
	// carries the text report.
	if target := jsonOutTarget(c); target != "" {
		err = writeCheckJSONOut(target, bf, groups, tree, keys, mergedConfig, parseStats.FilesCount)
		if err != nil {
			return err
		}
	}

	if newCloneCount > 0 {
		fmt.Fprintf(c.ErrOrStderr(),
			"\n\U0001f534 %d new clone group(s) detected (baseline had %d). "+
				"Run `art-dupl baseline` to update.\n",
			newCloneCount, bf.Len())

		// The gate verdict is not a configuration error: return the
		// Conflict-family sentinel ErrClonesFound so CI sees exit 1 (as
		// `check --help` documents), not exit 2 ("your flags were wrong").
		return errors.Detailf(ErrClonesFound, "%d new clone group(s) introduced", newCloneCount)
	}

	fmt.Fprintf(c.ErrOrStderr(), "\n\u2705 No new clones detected (baseline: %d groups).\n", bf.Len())

	return nil
}

// printCheckReport renders one check report into p: the header, every clone
// group through the baseline filter, and the footer that carries the summary.
// It returns how many groups the baseline does not know. The text printer
// writes the summary line; the JSON printer emits the document with the
// `baseline` block.
func printCheckReport(
	p printer.Printer,
	bf *baseline.File,
	groups map[string][][]*syntax.Node,
	tree string,
	keys []string,
	cfg *config.Config,
	filesCount int,
) (int, error) {
	setVersionFooter(p, tree)

	filter := newBaselineFilterPrinter(p, bf)

	err := printHeader(filter, config.SortByHash, cfg.Threshold)
	if err != nil {
		return 0, errors.Annotate(err, errorfamily.Infrastructure, "report.check", "check header")
	}

	err = printCloneGroups(filter, os.ReadFile, groups, keys, config.SortByHash,
		cfg.DetectionMode.IsSemantic(), buildSuppressionConfig(cfg))
	if err != nil {
		return 0, errors.Annotate(err, errorfamily.Infrastructure, "report.check", "check output")
	}

	// Report the baseline-vs-new split (issue #12): the raw group count
	// conflated "accepted long ago" with "introduced now", which is the only
	// number a CI reader cares about.
	if splitSetter, ok := p.(printer.BaselineSplitSetter); ok {
		splitSetter.SetBaselineSplit(filter.Split())
	}

	setJSONPrinterFilesCount(p, filesCount)

	// `check --json` once produced no JSON at all: the document is emitted by
	// OutputJSON, which only the main analysis path called.
	err = handleJSONOutput(p, config.OutputFormatJSON, cfg.Threshold, config.SortByHash,
		detectionMethodsToString(cfg.DetectionMethods))
	if err != nil {
		return 0, errors.Annotate(err, errorfamily.Infrastructure, "report.check", "check JSON output")
	}

	err = filter.PrintFooter()
	if err != nil {
		return 0, errors.Annotate(err, errorfamily.Infrastructure, "report.check", "check footer")
	}

	return filter.newCloneCount, nil
}

// writeCheckJSONOut renders the check's JSON document into the --json-out
// file from the groups the check already built.
func writeCheckJSONOut(
	target string,
	bf *baseline.File,
	groups map[string][][]*syntax.Node,
	tree string,
	keys []string,
	cfg *config.Config,
	filesCount int,
) error {
	return writeJSONOutFile(target, func(file *os.File) error {
		_, err := printCheckReport(printer.NewJSON(file, os.ReadFile), bf, groups, tree, keys, cfg, filesCount)

		return err
	})
}

// filteredCount returns the total number of filtered files, or 0 if nil.
func filteredCount(fs *FilterStats) int {
	if fs == nil {
		return 0
	}

	return fs.TotalFiltered()
}
