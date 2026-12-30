package domain_test

import (
	"errors"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/domain"
	"github.com/LarsArtmann/art-dupl/pkg/artdupl"
	syntaxgolang "github.com/LarsArtmann/art-dupl/syntax/golang"
)

// TestAliasedSentinelsAreIdentical verifies that every sentinel re-exported
// from domain/ into config/, pkg/artdupl/, or syntax/golang/ points to the
// exact same error value. This prevents the class of bug where two
// errors.New("same message") in different packages cause errors.Is to
// silently return false across package boundaries.
func TestAliasedSentinelsAreIdentical(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		canon   error
		aliased error
	}{
		{"config.ErrInvalidDetectionMethod", domain.ErrInvalidDetectionMethod, config.ErrInvalidDetectionMethod},
		{"config.ErrInvalidDetectionMode", domain.ErrInvalidDetectionMode, config.ErrInvalidDetectionMode},
		{"config.ErrInvalidDiffMode", domain.ErrInvalidDiffMode, config.ErrInvalidDiffMode},
		{"config.ErrInvalidThreshold", domain.ErrInvalidThreshold, config.ErrInvalidThreshold},
		{"config.ErrThresholdTooLarge", domain.ErrThresholdTooLarge, config.ErrThresholdTooLarge},
		{"config.ErrInvalidOutputFormat", domain.ErrInvalidOutputFormat, config.ErrInvalidOutputFormat},
		{"config.ErrInvalidSortCriteria", domain.ErrInvalidSortCriteria, config.ErrInvalidSortCriteria},
		{"pkg/artdupl.ErrInvalidThreshold", domain.ErrInvalidThreshold, artdupl.ErrInvalidThreshold},
		{"pkg/artdupl.ErrThresholdTooLarge", domain.ErrThresholdTooLarge, artdupl.ErrThresholdTooLarge},
		{"pkg/artdupl.ErrCloneLineEndBeforeStart", domain.ErrLineEndBeforeStart, artdupl.ErrCloneLineEndBeforeStart},
		{"pkg/artdupl.ErrUnsupportedMethod", domain.ErrInvalidDetectionMethod, artdupl.ErrUnsupportedMethod},
		{"syntax/golang.ErrInvalidDetectionMode", domain.ErrInvalidDetectionMode, syntaxgolang.ErrInvalidDetectionMode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if !errors.Is(tt.aliased, tt.canon) {
				t.Errorf("aliased sentinel %s does not match canonical via errors.Is", tt.name)
			}

			if !errors.Is(tt.canon, tt.aliased) {
				t.Errorf("canonical does not match aliased %s via errors.Is (reverse)", tt.name)
			}

			//nolint:errorlint // intentional pointer-identity check: aliases must be the same value
			if tt.canon != tt.aliased {
				t.Errorf("%s is a distinct error value, not an alias", tt.name)
			}
		})
	}
}
