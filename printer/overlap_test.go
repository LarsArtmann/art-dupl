package printer

import (
	"testing"

	"github.com/LarsArtmann/art-dupl/syntax"
)

const overlapTestFile = "test.go"

func TestEliminateOverlaps_NestedCloneSuppressed(t *testing.T) {
	t.Parallel()

	// Group A: large clone (pos 0-100)
	// Group B: small clone nested inside A (pos 10-30)
	// B should be suppressed because it's contained in A
	largeFrag := []*syntax.Node{
		{Type: 1, Pos: 0, End: 50, Filename: overlapTestFile, Owns: 10},
		{Type: 2, Pos: 50, End: 100, Filename: overlapTestFile},
	}
	smallFrag := []*syntax.Node{
		{Type: 1, Pos: 10, End: 20, Filename: overlapTestFile, Owns: 2},
		{Type: 2, Pos: 20, End: 30, Filename: overlapTestFile},
	}

	groups := map[string][][]*syntax.Node{
		"large": {largeFrag},
		"small": {smallFrag},
	}

	result := EliminateOverlaps(groups)

	if _, exists := result["large"]; !exists {
		t.Error("Expected large clone group to be preserved")
	}

	if _, exists := result["small"]; exists {
		t.Error("Expected small (nested) clone group to be eliminated")
	}
}

func TestEliminateOverlaps_NonOverlappingKept(t *testing.T) {
	t.Parallel()

	// art-dupl: accepted: Pos/End values ARE the test; each node literal exercises a distinct overlap scenario. A helper would take more params than duplicated lines.
	// Two clones in the same file at different positions — both should be kept
	fragA := []*syntax.Node{
		{Type: 1, Pos: 0, End: 50, Filename: overlapTestFile, Owns: 5},
	}
	fragB := []*syntax.Node{
		{Type: 1, Pos: 100, End: 150, Filename: overlapTestFile, Owns: 5},
	}

	groups := map[string][][]*syntax.Node{
		"A": {fragA},
		"B": {fragB},
	}

	result := EliminateOverlaps(groups)

	if len(result) != 2 {
		t.Errorf("Expected 2 groups (non-overlapping), got %d", len(result))
	}
}

func TestEliminateOverlaps_IdenticalRangeKept(t *testing.T) {
	t.Parallel()

	// Two clones at the exact same range but different hashes — both kept
	fragA := []*syntax.Node{
		{Type: 1, Pos: 0, End: 50, Filename: overlapTestFile, Owns: 5},
	}
	fragB := []*syntax.Node{
		{Type: 2, Pos: 0, End: 50, Filename: overlapTestFile, Owns: 5},
	}

	groups := map[string][][]*syntax.Node{
		"A": {fragA},
		"B": {fragB},
	}

	result := EliminateOverlaps(groups)

	if len(result) != 2 {
		t.Errorf("Expected 2 groups (identical range, different hash), got %d", len(result))
	}
}

func TestEliminateOverlaps_DifferentFilesKept(t *testing.T) {
	t.Parallel()

	// Same range but different files — both kept
	fragA := []*syntax.Node{
		{Type: 1, Pos: 0, End: 50, Filename: "a.go", Owns: 5},
	}
	fragB := []*syntax.Node{
		{Type: 1, Pos: 0, End: 50, Filename: "b.go", Owns: 5},
	}

	groups := map[string][][]*syntax.Node{
		"A": {fragA},
		"B": {fragB},
	}

	result := EliminateOverlaps(groups)

	if len(result) != 2 {
		t.Errorf("Expected 2 groups (different files), got %d", len(result))
	}
}

// TestEliminateOverlaps_IsIndependentOfInputOrder pins that a fragment's
// verdict depends on its content alone. Two fragments with the same token
// count that start at the same node and end at different nodes tie for the
// sort (token count, then start), and an unstable sort leaves a tie in input
// order: the first is accepted, the second is rejected as contained. The
// input order is the walk order of the groups map and, with a parallel
// search, the arrival order of the matches. On kubernetes (2026-12-22) that
// made the output depend on the search's worker count: 709 groups shown by
// the sequential search, 708 by sixteen workers. Both fragments are views
// that share a first token, so neither fits inside the other, and both are
// kept whatever the order.
func TestEliminateOverlaps_IsIndependentOfInputOrder(t *testing.T) {
	t.Parallel()

	nearFrag := []*syntax.Node{
		{Type: 1, Pos: 10, End: 20, Filename: overlapTestFile, Owns: 10},
		{Type: 2, Pos: 30, End: 40, Filename: overlapTestFile},
		{Type: 3, Pos: 45, End: 50, Filename: overlapTestFile},
	}
	farFrag := []*syntax.Node{
		{Type: 1, Pos: 10, End: 20, Filename: overlapTestFile, Owns: 10},
		{Type: 4, Pos: 40, End: 70, Filename: overlapTestFile},
		{Type: 5, Pos: 80, End: 90, Filename: overlapTestFile},
	}
	otherFileFrag := []*syntax.Node{{Type: 1, Pos: 0, End: 30, Filename: "other.go"}}

	groups := map[string][][]*syntax.Node{
		"far":  {farFrag, otherFileFrag},
		"near": {nearFrag, otherFileFrag},
	}

	for call := range 200 {
		result := EliminateOverlaps(groups)

		for _, hash := range []string{"near", "far"} {
			if len(result[hash]) != 2 {
				t.Fatalf("call %d: group %q kept %d fragments, want 2: the verdict followed the input order",
					call, hash, len(result[hash]))
			}
		}
	}
}
