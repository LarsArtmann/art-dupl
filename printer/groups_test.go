package printer

import (
	"slices"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/internal/testutil"
	"github.com/LarsArtmann/art-dupl/syntax"
)

const (
	healthSmall  = "small"
	healthMedium = "medium"
)

func TestGetCloneSize(t *testing.T) {
	t.Parallel()

	if got := GetCloneSize(nil); got != 0 {
		t.Errorf("GetCloneSize(nil) = %d, want 0", got)
	}

	if got := GetCloneSize([][]*syntax.Node{}); got != 0 {
		t.Errorf("GetCloneSize(empty) = %d, want 0", got)
	}

	if got := GetCloneSize([][]*syntax.Node{{}}); got != 0 {
		t.Errorf("GetCloneSize({empty group}) = %d, want 0", got)
	}

	node1 := &syntax.Node{}
	node2 := &syntax.Node{}
	group := [][]*syntax.Node{{node1, node2}}

	if got := GetCloneSize(group); got != 2 {
		t.Errorf("GetCloneSize() = %d, want 2", got)
	}
}

func TestBuildCloneGroups(t *testing.T) {
	t.Parallel()

	ch := make(chan syntax.Match, 2)
	nodeA := &syntax.Node{Filename: "a.go"}
	nodeB := &syntax.Node{Filename: "b.go"}

	ch <- syntax.Match{Hash: "abc", Frags: [][]*syntax.Node{{nodeA}}}

	ch <- syntax.Match{Hash: "abc", Frags: [][]*syntax.Node{{nodeB}}}

	close(ch)

	groups := BuildCloneGroups(ch)
	if len(groups) != 1 {
		t.Fatalf("BuildCloneGroups() returned %d groups, want 1", len(groups))
	}

	if len(groups["abc"]) != 2 {
		t.Errorf("group 'abc' has %d entries, want 2", len(groups["abc"]))
	}
}

func TestBuildCloneGroups_Empty(t *testing.T) {
	t.Parallel()

	ch := make(chan syntax.Match)
	close(ch)

	groups := BuildCloneGroups(ch)
	if len(groups) != 0 {
		t.Errorf("BuildCloneGroups(empty) = %d groups, want 0", len(groups))
	}
}

func TestComputeUniqueCounts(t *testing.T) {
	t.Parallel()

	nodeA := &syntax.Node{Filename: "a.go"}
	nodeA2 := &syntax.Node{Filename: "a.go"}
	nodeB := &syntax.Node{Filename: "b.go"}
	nodeC := &syntax.Node{Filename: "c.go"}

	groups := map[string][][]*syntax.Node{
		"h1": {{nodeA}, {nodeA2}, {nodeB}},
		"h2": {{nodeC}},
	}

	totals := ComputeUniqueCounts(groups)
	testutil.AssertFieldValue(t, totals["h1"], 2, "h1 unique count")
	testutil.AssertFieldValue(t, totals["h2"], 1, "h2 unique count")
}

func TestSortCloneGroupKeys(t *testing.T) {
	t.Parallel()

	smallNode := &syntax.Node{}
	bigNode := &syntax.Node{}
	medNode := &syntax.Node{}

	groups := map[string][][]*syntax.Node{
		healthSmall:  {{smallNode}},
		"big":        {{bigNode, medNode, smallNode}, {smallNode}, {medNode}},
		healthMedium: {{medNode, smallNode}, {smallNode}},
	}
	uniqueCounts := map[string]int{healthSmall: 1, "big": 3, healthMedium: 2}

	keys := []string{healthSmall, "big", healthMedium}
	SortCloneGroupKeys(keys, config.SortBySize, groups, uniqueCounts)

	testutil.AssertFieldValue(t, keys[0], "big", "config.SortBySize first key")

	keys = []string{healthSmall, "big", healthMedium}
	SortCloneGroupKeys(keys, config.SortByOccurrence, groups, uniqueCounts)

	testutil.AssertFieldValue(t, keys[0], "big", "config.SortByOccurrence first key")

	keys = []string{healthSmall, "big", healthMedium}
	SortCloneGroupKeys(keys, config.SortByHash, groups, uniqueCounts)

	testutil.AssertFieldValue(t, keys[0], "big", "config.SortByHash first key")
}

// TestSortCloneGroupKeys_TiesFallBackToHash pins the tie-break of the key
// sort that orders text, plumbing, SARIF and HTML output: groups that compare
// equal on the criterion keep ascending hash order whatever order the keys
// arrive in. Before the fallback the unstable sort left ties in map-iteration
// order, so two identical --all runs printed tied groups in different orders.
func TestSortCloneGroupKeys_TiesFallBackToHash(t *testing.T) {
	t.Parallel()

	node := &syntax.Node{}
	groups := map[string][][]*syntax.Node{
		"a": {{node, node, node}, {node, node, node}},
		"b": {{node, node, node}, {node, node, node}},
		"c": {{node, node, node}, {node, node, node}},
	}
	uniqueCounts := map[string]int{"a": 1, "b": 1, "c": 1}

	permutations := [][]string{{"c", "a", "b"}, {"b", "c", "a"}, {"a", "c", "b"}}
	criteria := []config.SortCriteria{config.SortBySize, config.SortByOccurrence, config.SortByTotalTokens}

	for _, sortBy := range criteria {
		for _, order := range permutations {
			keys := append([]string(nil), order...)

			SortCloneGroupKeys(keys, sortBy, groups, uniqueCounts)

			if !slices.Equal(keys, []string{"a", "b", "c"}) {
				t.Errorf("%v: tied keys sorted as %v from input %v, want [a b c]", sortBy, keys, order)
			}
		}
	}
}

// TestBuildCloneGroups_OrdersFragmentsByFile pins the one order in which the
// rest of the pipeline sees a group's clones: by file and position, whatever
// order the search delivered them in.
func TestBuildCloneGroups_OrdersFragmentsByFile(t *testing.T) {
	t.Parallel()

	lateFile := []*syntax.Node{{Filename: "b.go", Pos: 40}, {Filename: "b.go", Pos: 50}}
	earlyFile := []*syntax.Node{{Filename: "a.go", Pos: 10}, {Filename: "a.go", Pos: 20}}
	sameFileLater := []*syntax.Node{{Filename: "a.go", Pos: 60}, {Filename: "a.go", Pos: 70}}

	ch := make(chan syntax.Match, 3)
	ch <- syntax.Match{Hash: "abc", Frags: [][]*syntax.Node{lateFile}}

	ch <- syntax.Match{Hash: "abc", Frags: [][]*syntax.Node{sameFileLater}}

	ch <- syntax.Match{Hash: "abc", Frags: [][]*syntax.Node{earlyFile}}

	close(ch)

	groups := BuildCloneGroups(ch)

	got := groups["abc"]
	if len(got) != 3 {
		t.Fatalf("group has %d fragments, want 3", len(got))
	}

	if got[0][0] != earlyFile[0] || got[1][0] != sameFileLater[0] || got[2][0] != lateFile[0] {
		t.Fatalf("fragments ordered as %s:%d, %s:%d, %s:%d; want a.go:10, a.go:60, b.go:40",
			got[0][0].Filename, got[0][0].Pos, got[1][0].Filename, got[1][0].Pos, got[2][0].Filename, got[2][0].Pos)
	}
}
