package cmd

import (
	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/domain"
	"github.com/LarsArtmann/art-dupl/printer/actionability"
)

// SuppressionConfig groups the filter thresholds used to suppress clone groups.
// Passing it as a single value avoids 3-parameter function signatures that are
// prone to argument-swap bugs.
type SuppressionConfig struct {
	SuppressTestLow bool
	TestThreshold   int
	MinLines        int
	MinTokens       int
	// GenericsMinLines gates generics-extraction candidacy (classification-time
	// precision filter, unlike the fields above which suppress whole groups).
	// 0 disables the gate.
	GenericsMinLines int
	// GenericDecls is the run-wide generic-declaration index (qualified name →
	// type-param count, from golang.CollectGenericDecls over the loaded
	// type-aware data). Powers the reuse-existing-generic suggestion; nil or
	// empty falls back to the extraction suggestion everywhere.
	GenericDecls     map[string]int
	AcceptDirectives *AcceptedSet
	NoActionability  bool
	ShowSuppressed   bool
	DisabledPatterns map[actionability.PatternLabel]bool
}

// buildSuppressionConfig constructs a complete SuppressionConfig from the
// effective configuration. Every subcommand that calls printCloneGroups or
// printDupls MUST use this helper instead of building a struct literal —
// a truncated literal silently disables accept directives, actionability
// filtering, and disabled-pattern suppression.
func buildSuppressionConfig(cfg *config.Config) SuppressionConfig {
	return SuppressionConfig{
		SuppressTestLow:  cfg.EffectiveSuppressTestLow(),
		TestThreshold:    cfg.EffectiveTestThreshold(),
		MinLines:         cfg.MinLines,
		MinTokens:        cfg.MinTokens,
		GenericsMinLines: cfg.SuggestGenericsMinLines,
		AcceptDirectives: newAcceptSet(cfg),
		NoActionability:  cfg.NoActionability,
		ShowSuppressed:   cfg.ShowSuppressed,
		DisabledPatterns: buildDisabledPatternSet(cfg.DisabledPatterns),
	}
}

// shouldSuppressGroup checks if a clone group should be filtered out based on
// suppress-test-low, test-threshold, and min-lines settings.
//
// The two test rules are for groups that live in test files only. A group
// with a member in production code is a production finding, whatever its
// token count: until 2026-12-22 the rules read the test mark of the FIRST
// clone, so a mixed group's verdict followed the order of its clones.
func shouldSuppressGroup(
	group domain.ProcessedCloneGroup,
	suppression SuppressionConfig,
) bool {
	if len(group.Clones) == 0 {
		return false
	}

	if suppression.AcceptDirectives != nil && suppression.AcceptDirectives.IsAccepted(group) {
		return true
	}

	if onlyInTestFiles(group.Clones) {
		if suppression.SuppressTestLow && allLowPriority(group.Clones) {
			return true
		}

		if suppression.TestThreshold > 0 && group.TokenCount < suppression.TestThreshold {
			return true
		}
	}

	if suppression.MinLines > 0 && minCloneLineCount(group) < suppression.MinLines {
		return true
	}

	if suppression.MinTokens > 0 && minCloneTokenCount(group) < suppression.MinTokens {
		return true
	}

	return false
}

// onlyInTestFiles reports whether every clone of the group is in a test file.
func onlyInTestFiles(clones []domain.ProcessedClone) bool {
	for _, clone := range clones {
		if !clone.Classification.IsTest {
			return false
		}
	}

	return true
}

// allLowPriority reports whether every clone of the group is low priority. A
// group with one more important member is not test boilerplate.
func allLowPriority(clones []domain.ProcessedClone) bool {
	for _, clone := range clones {
		if clone.Classification.Priority != domain.PriorityLow {
			return false
		}
	}

	return true
}

// minCloneTokenCount returns the smallest TokenCount across all clones in a group.
// Used by min-tokens filtering: if ANY clone has fewer tokens than the threshold,
// the entire group is suppressed.
func minCloneTokenCount(group domain.ProcessedCloneGroup) int {
	if len(group.Clones) == 0 {
		return 0
	}

	result := group.Clones[0].TokenCount
	for _, c := range group.Clones[1:] {
		if c.TokenCount < result {
			result = c.TokenCount
		}
	}

	return result
}

// minCloneLineCount returns the smallest LineCount across all clones in a group.
// Used by min-lines filtering: if ANY clone is shorter than the threshold, the
// entire group is suppressed.
func minCloneLineCount(group domain.ProcessedCloneGroup) int {
	if len(group.Clones) == 0 {
		return 0
	}

	result := group.Clones[0].LineCount()
	for _, c := range group.Clones[1:] {
		if lc := c.LineCount(); lc < result {
			//art-dupl:accept flag/accumulator assignment idiom (2026-10-16 self-scan)
			result = lc
		}
	}

	return result
}
