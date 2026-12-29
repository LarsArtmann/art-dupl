package cmd

import (
	"context"
	"io"
	"os"

	"github.com/LarsArtmann/art-dupl/baseline"
	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/domain"
	"github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/jsonutil"
	"github.com/LarsArtmann/art-dupl/printer"
	"github.com/LarsArtmann/art-dupl/printer/actionability"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
)

// runDiffReport runs clone detection, then compares the results against a
// baseline file and outputs a diff report showing new, suppressed, and
// resolved clone groups.
func runDiffReport(
	ctx context.Context,
	mergedConfig *config.Config,
	baselinePath string,
	useJSON bool,
	stderr io.Writer,
) error {
	if !baseline.Exists(baselinePath) {
		return errorfamily.Newf(
			errorfamily.Rejection,
			"usage.baseline_path",
			"baseline file %s not found; run `art-dupl baseline` first",
			baselinePath,
		)
	}

	bf, err := baseline.Load(baselinePath)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "baseline.read", "loading baseline %s", baselinePath)
	}

	// The diff report is only as meaningful as the hash space it compares in:
	// a baseline from another algorithm revision or detection setting turns
	// every group into "new" and every recorded group into "resolved". The
	// text report says so; JSON keeps stdout/stderr machine-clean.
	if !useJSON {
		warnIncomparableBaseline(stderr, bf, mergedConfig, baselinePath)
	}

	duplChan, _, _, _, err := executeAnalysis(
		ctx, mergedConfig, mergedConfig.Paths, config.OutputFormatText, stderr,
	)
	if err != nil {
		return wrapAnalysisError(err, mergedConfig.Paths)
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	groups := printer.BuildCloneGroups(duplChan)
	groups = printer.EliminateOverlaps(groups)
	groups = syntax.DeduplicateMemberSets(os.ReadFile, groups)
	keys := getSortedKeys(groups, config.SortByHash)

	suppression := buildSuppressionConfig(mergedConfig)

	currentGroups, err := collectCurrentGroups(keys, groups, mergedConfig, suppression)
	if err != nil {
		return errors.Annotate(err, errorfamily.Orchestration, "analysis.collect", "collecting clone groups")
	}

	report := printer.NewDiffReport(currentGroups, bf)

	if useJSON {
		return outputDiffJSON(report)
	}

	if err := printer.PrintDiffText(os.Stdout, report); err != nil {
		return errors.Annotate(err, errorfamily.Infrastructure, "report.diff_write", "write diff report")
	}

	return nil
}

func collectCurrentGroups(
	keys []string,
	groups map[string][][]*syntax.Node,
	mergedConfig *config.Config,
	suppression SuppressionConfig,
) ([]domain.ProcessedCloneGroup, error) {
	var currentGroups []domain.ProcessedCloneGroup

	for _, k := range keys {
		uniq := syntax.Unique(groups[k])
		if len(uniq) <= 1 {
			continue
		}

		if mergedConfig.DetectionMode.IsSemantic() && !suppression.NoActionability {
			result := actionability.EvaluateActionabilityWithDisabled(
				printer.ToCloneNodeSeqs(uniq), suppression.DisabledPatterns,
			)
			if result == domain.NonActionable && !suppression.ShowSuppressed {
				continue
			}
		}

		group, err := printer.NodesToGroup(
			os.ReadFile, k, uniq,
			printer.WithGenericsMinLines(mergedConfig.SuggestGenericsMinLines),
			printer.WithDisabledPatterns(suppression.DisabledPatterns),
		)
		if err != nil {
			return nil, errors.Annotatef(
				err,
				errorfamily.Orchestration,
				"clone.process",
				"processing clones for group %s",
				k,
			)
		}

		if shouldSuppressGroup(group, suppression) && !suppression.ShowSuppressed {
			continue
		}

		currentGroups = append(currentGroups, group)
	}

	return currentGroups, nil
}

func outputDiffJSON(report printer.DiffReport) error {
	data, err := jsonutil.MarshalIndent(report, "", "  ")
	if err != nil {
		return errors.Annotate(err, errorfamily.Orchestration, "json.marshal", "marshal diff report")
	}

	if _, err := os.Stdout.Write(data); err != nil {
		return errors.Annotate(err, errorfamily.Infrastructure, "report.diff_write", "write diff report")
	}

	return nil
}
