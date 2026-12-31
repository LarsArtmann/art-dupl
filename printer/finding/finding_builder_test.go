package finding

import (
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/domain"
	"github.com/LarsArtmann/art-dupl/internal/jsonutil"
	gofinding "github.com/larsartmann/go-finding"
)

// legacyToFinding is the pre-Builder construction path: an unvalidated
// NewFinding plus direct field assignment, fed the same helper outputs the
// Builder path consumes (message, severity, position, confidence, tags,
// range, metadata, related references and the sibling IDs).
// TestBuilderConversionIsByteIdenticalToLegacyConstruction pins the Builder
// conversion to it: if a go-finding upgrade ever changes Builder semantics
// (ID generation, defaults, normalization), that test fails before the wire
// format can drift.
//
// The helpers are shared on purpose. The test isolates the go-finding
// construction, and a copied helper only drifts: the column-less position and
// range copies this file used to carry had already fallen behind production.
func legacyToFinding(
	group domain.ProcessedCloneGroup,
	cl domain.ProcessedClone,
	ids []gofinding.ID,
	index int,
	opts Options,
) gofinding.Finding {
	f := gofinding.NewFinding(
		gofinding.RuleName(RuleCloneDetected),
		gofinding.ToolName(ToolName),
		findingMessage(group),
		severityFor(group.TotalTokenCount(), resolveThreshold(opts.Threshold)),
		positionOf(cl),
		confidenceOf(cl),
	)

	f.Category = gofinding.CategoryDuplication
	f.GroupID = GroupIDOf(group)
	f.Tags = cloneTags(cl)
	f.Range = rangeOf(cl)
	f.Snippet = cl.Fragment
	f.Metadata = metadataFor(group, cl, opts)
	f.Related = relatedOf(group, ids, index)

	if cl.Classification.Suggestion != "" {
		f.FixStrategy = gofinding.FixStrategySuggest
		f.Suggestion = cl.Classification.Suggestion
	}

	return f
}

// TestBuilderConversionIsByteIdenticalToLegacyConstruction marshals both
// construction paths over fixture groups and requires identical bytes: the
// Builder conversion must be a pure validation upgrade, never a wire change.
func TestBuilderConversionIsByteIdenticalToLegacyConstruction(t *testing.T) {
	t.Parallel()

	groups := []domain.ProcessedCloneGroup{
		testGroup("abcdef0123456789", 10),
		testGroup("ffffffffffffffff", 4, 12),
		testGroup("", 40),
		testGroupWithSuggestion(),
	}

	for _, group := range groups {
		opts := Options{Version: "test", Threshold: 5, DetectionMethod: "semantic"}

		built := ToFindings(group, opts)
		ids := findingIDs(group)

		legacy := make([]gofinding.Finding, 0, len(group.Clones))
		for i, cl := range group.Clones {
			legacy = append(legacy, legacyToFinding(group, cl, ids, i, opts))
		}

		builtJSON, err := jsonutil.MarshalIndent(built, "", "  ")
		if err != nil {
			t.Fatalf("marshal built: %v", err)
		}

		legacyJSON, err := jsonutil.MarshalIndent(legacy, "", "  ")
		if err != nil {
			t.Fatalf("marshal legacy: %v", err)
		}

		if string(builtJSON) != string(legacyJSON) {
			t.Fatalf("Builder output diverged from legacy construction for group %q:\nbuilt:\n%s\nlegacy:\n%s",
				group.Hash, builtJSON, legacyJSON)
		}
	}
}

// testGroupWithSuggestion returns a group whose clones carry an extraction
// suggestion, exercising the FixStrategy/Suggestion branch of both paths.
func testGroupWithSuggestion() domain.ProcessedCloneGroup {
	group := testGroup("suggestion0000001", 25)
	for i := range group.Clones {
		group.Clones[i].Classification.Suggestion = "Extract the shared accumulator into a helper"
	}

	return group
}

// TestBuilderRejectsMalformedConstruction pins the validation boundary the
// adapter now relies on: Build must fail (and MustBuild panic) on the
// malformed classes go-finding's validators exist to catch. Our domain data
// can never produce these; the test documents why MustBuild is safe.
func TestBuilderRejectsMalformedConstruction(t *testing.T) {
	t.Parallel()

	pos := gofinding.Position{File: "a.go", Line: 1, Offset: 0}

	t.Run("empty rule", func(t *testing.T) {
		t.Parallel()

		if _, err := gofinding.NewBuilder("", "tool", "msg", gofinding.SeverityInfo, pos).Build(); err == nil {
			t.Fatal("empty rule must fail Build")
		} else if !strings.Contains(err.Error(), "Rule") {
			t.Fatalf("empty rule error should name Rule, got: %v", err)
		}
	})

	t.Run("invalid tag", func(t *testing.T) {
		t.Parallel()

		_, err := gofinding.NewBuilder("rule", "tool", "msg", gofinding.SeverityInfo, pos).
			WithTags(gofinding.Tag("Bad_Tag")).
			Build()
		if err == nil {
			t.Fatal("non-lowercase-hyphenated tag must fail Build")
		} else if !strings.Contains(err.Error(), "Tags[0]") {
			t.Fatalf("invalid tag error should name Tags[0], got: %v", err)
		}
	})

	t.Run("inverted range", func(t *testing.T) {
		t.Parallel()

		_, err := gofinding.NewBuilder("rule", "tool", "msg", gofinding.SeverityInfo, pos).
			WithRange(gofinding.Range{
				Start: gofinding.Position{File: "a.go", Line: 10, Offset: 100},
				End:   gofinding.Position{File: "a.go", Line: 1, Offset: 0},
			}).
			Build()
		if err == nil {
			t.Fatal("inverted range must fail Build")
		}
	})

	t.Run("adapter output passes validation", func(t *testing.T) {
		t.Parallel()

		for _, f := range ToFindings(testGroup("valid1234567890", 10), Options{Threshold: 5}) {
			if err := f.Validate(); err != nil {
				t.Fatalf("adapter finding must validate: %v", err)
			}
		}
	})
}
