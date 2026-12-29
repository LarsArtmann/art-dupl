package cmd

import (
	"context"
	"time"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/domain"
	"github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/printer"
	"github.com/LarsArtmann/art-dupl/printer/actionability"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
)

func printDupls(
	ctx context.Context,
	p printer.Printer,
	fread printer.ReadFile,
	duplChan <-chan syntax.Match,
	sortBy config.SortCriteria,
	format config.OutputFormat,
	threshold int,
	detectionMethod string,
	semantic bool,
	suppression SuppressionConfig,
) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	groups := printer.BuildCloneGroups(duplChan)

	// The drain above is where the output phase waits for the search: mark
	// the instant so --timing can split search wait from formatting.
	job.MarkTime(ctx, job.MarkSearchDrained, time.Now())

	groups = printer.EliminateOverlaps(groups)
	groups = syntax.DeduplicateMemberSets(fread, groups)
	keys := getSortedKeys(groups, sortBy)

	err := printHeader(p, sortBy, threshold)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "report.header",
			"print header (threshold: %d, sortBy: %s, detection: %s)", threshold, sortBy.String(), detectionMethod)
	}

	err = printCloneGroups(p, fread, groups, keys, sortBy, semantic, suppression)
	if err != nil {
		// `fread: %v` printed a function pointer, which helps nobody: dropped.
		return errors.Annotatef(err, errorfamily.Infrastructure, "report.print_groups",
			"print clone groups (sortBy: %s)", sortBy.String())
	}

	err = handleJSONOutput(p, format, threshold, sortBy, detectionMethod)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "report.json",
			"json output (threshold: %d, sortBy: %s, detection: %s)", threshold, sortBy.String(), detectionMethod)
	}

	if ctx.Err() != nil {
		return errors.Annotatef(ctx.Err(), errorfamily.Transient, "analysis.canceled",
			"context cancelled after output (threshold: %d, sortBy: %s)", threshold, sortBy.String())
	}

	return printFooter(p)
}

func getSortedKeys(groups map[string][][]*syntax.Node, sortBy config.SortCriteria) []string {
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}

	uniqueCounts := printer.ComputeUniqueCounts(groups)
	printer.SortCloneGroupKeys(keys, sortBy, groups, uniqueCounts)

	return keys
}

func printHeader(p printer.Printer, sortBy config.SortCriteria, threshold int) error {
	err := p.PrintHeader()
	if err != nil {
		return errors.Annotatef(err, errorfamily.Orchestration, "analysis.failed",
			"failed to print header (sortBy: %s, threshold: %d)", sortBy.String(), threshold)
	}

	return nil
}

func printCloneGroups(
	p printer.Printer,
	fread printer.ReadFile,
	groups map[string][][]*syntax.Node,
	keys []string,
	sortBy config.SortCriteria,
	semantic bool,
	suppression SuppressionConfig,
) error {
	var stats printer.SuppressionStats

	for _, k := range keys {
		uniq := syntax.Unique(groups[k])
		if len(uniq) <= 1 {
			continue
		}

		stats.DetectedTotal++

		if semantic && !suppression.NoActionability {
			result := actionability.EvaluateActionabilityWithDisabled(
				printer.ToCloneNodeSeqs(uniq), suppression.DisabledPatterns,
			)
			if result == domain.NonActionable {
				stats.SuppressedActionable++

				//art-dupl:accept guard idiom shared across helpers (2026-10-16 self-scan)
				if !suppression.ShowSuppressed {
					continue
				}
			}
		}

		if hs, ok := p.(printer.HashSetter); ok {
			hs.SetHash(k)
		}

		group, err := printer.NodesToGroup(
			fread, k, uniq,
			printer.WithGenericsMinLines(suppression.GenericsMinLines),
			printer.WithGenericDecls(suppression.GenericDecls),
			printer.WithDisabledPatterns(suppression.DisabledPatterns),
		)
		if err != nil {
			return errors.Annotatef(err, errorfamily.Orchestration, "clone.process",
				"failed to process clones for hash %s", k)
		}

		if shouldSuppressGroup(group, suppression) {
			stats.SuppressedOther++

			if !suppression.ShowSuppressed {
				continue
			}
		}

		// Honor the PROCESSED verdict, not just the pattern table's: the
		// trivial-fragment shape label is assigned in ProcessClones (line
		// counts require file content the pattern checks never see), so the
		// early gate above cannot catch it. Same conditions as that gate.
		if semantic && !suppression.NoActionability &&
			group.Clones[0].Classification.Actionability == domain.NonActionable {
			stats.SuppressedActionable++

			if !suppression.ShowSuppressed {
				continue
			}
		}

		stats.Shown++

		err = p.PrintClones(group, sortBy)
		if err != nil {
			return errors.Annotatef(err, errorfamily.Infrastructure, "report.print_groups",
				"failed to print clones for hash %s (sortBy: %s)", k, sortBy.String())
		}
	}

	if ss, ok := p.(printer.SuppressionStatsSetter); ok {
		ss.SetSuppressionStats(stats)
	}

	return nil
}

func handleJSONOutput(
	p printer.Printer,
	format config.OutputFormat,
	threshold int,
	sortBy config.SortCriteria,
	detectionMethod string,
) error {
	jsonPrinter, ok := p.(*printer.JSONPrinter)
	if !ok {
		return nil
	}

	// `--simple-json` builds the same printer but a different document. Without
	// this branch it emitted byte-identical FULL JSON, so the documented
	// "lightweight impact scores" format never existed on the CLI.
	if format == config.OutputFormatSimpleJSON {
		return jsonPrinter.OutputSimpleJSON(sortBy)
	}

	err := jsonPrinter.OutputJSON(threshold, sortBy, detectionMethod)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"report.json",
			"failed to output JSON (threshold: %d, sortBy: %s, detection: %s)",
			threshold,
			sortBy.String(),
			detectionMethod,
		)
	}

	return nil
}

func printFooter(p printer.Printer) error {
	err := p.PrintFooter()
	if err != nil {
		return errors.Annotate(err, errorfamily.Infrastructure, "report.footer", "failed to print footer")
	}

	return nil
}
