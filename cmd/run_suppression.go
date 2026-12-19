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

	cls := group.Clones[0].Classification

	if suppression.SuppressTestLow && cls.IsTest && cls.Priority == domain.PriorityLow {
		return true
	}

	if suppression.TestThreshold > 0 && cls.IsTest && group.TokenCount < suppression.TestThreshold {
		return true
	}

	if suppression.MinLines > 0 && minCloneLineCount(group) < suppression.MinLines {
		return true
	}

	if suppression.MinTokens > 0 && minCloneTokenCount(group) < suppression.MinTokens {
		return true
	}

	return false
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
