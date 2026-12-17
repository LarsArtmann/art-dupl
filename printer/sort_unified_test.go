package printer

import (
	"slices"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/domain"
)

func TestSortGroupsByCriteria_Size(t *testing.T) {
	t.Parallel()

	groups := []CloneGroup{
		{Hash: "b", Size: 5, Clones: []JSONClone{{}}},
		{Hash: "a", Size: 10, Clones: []JSONClone{{}}},
		{Hash: "c", Size: 3, Clones: []JSONClone{{}}},
	}

	sortGroupsByCriteria(groups, config.SortBySize, cloneGroupMetrics)

	if groups[0].Hash != "a" || groups[1].Hash != "b" || groups[2].Hash != "c" {
		t.Errorf("expected descending size order [a(10), b(5), c(3)], got %s, %s, %s",
			groups[0].Hash, groups[1].Hash, groups[2].Hash)
	}
}

func TestSortGroupsByCriteria_Occurrence(t *testing.T) {
	t.Parallel()

	groups := []CloneGroup{
		{Hash: "x", Size: 1, Clones: []JSONClone{{}, {}}},
		{Hash: "y", Size: 1, Clones: make([]JSONClone, 5)},
		{Hash: "z", Size: 1, Clones: []JSONClone{{}}},
	}

	sortGroupsByCriteria(groups, config.SortByOccurrence, cloneGroupMetrics)

	if groups[0].Hash != "y" || groups[1].Hash != "x" || groups[2].Hash != "z" {
		t.Errorf("expected descending occurrence [y(5), x(2), z(1)], got %s, %s, %s",
			groups[0].Hash, groups[1].Hash, groups[2].Hash)
	}
}

func TestSortGroupsByCriteria_Hash(t *testing.T) {
	t.Parallel()

	groups := []CloneGroup{
		{Hash: "charlie", Size: 1},
		{Hash: "alpha", Size: 1},
		{Hash: "bravo", Size: 1},
	}

	sortGroupsByCriteria(groups, config.SortByHash, cloneGroupMetrics)

	if groups[0].Hash != "alpha" || groups[1].Hash != "bravo" || groups[2].Hash != "charlie" {
		t.Errorf("expected ascending hash [alpha, bravo, charlie], got %s, %s, %s",
			groups[0].Hash, groups[1].Hash, groups[2].Hash)
	}
}

func TestSortGroupsByCriteria_TotalTokens(t *testing.T) {
	t.Parallel()

	// total tokens = Size * Count
	groups := []CloneGroup{
		{Hash: "low", Size: 10, Clones: []JSONClone{{}}},     // 10*1=10
		{Hash: "mid", Size: 5, Clones: make([]JSONClone, 4)}, // 5*4=20
		{Hash: "hi", Size: 3, Clones: make([]JSONClone, 10)}, // 3*10=30
	}

	sortGroupsByCriteria(groups, config.SortByTotalTokens, cloneGroupMetrics)

	if groups[0].Hash != "hi" || groups[1].Hash != "mid" || groups[2].Hash != "low" {
		t.Errorf("expected descending total tokens [hi(30), mid(20), low(10)], got %s, %s, %s",
			groups[0].Hash, groups[1].Hash, groups[2].Hash)
	}
}

func TestSortGroupsByCriteria_EmptyInput(t *testing.T) {
	t.Parallel()

	groups := []CloneGroup{}

	sortGroupsByCriteria(groups, config.SortBySize, cloneGroupMetrics)

	if len(groups) != 0 {
		t.Errorf("expected empty slice to remain empty, got %d items", len(groups))
	}
}

func TestSortGroupsByCriteria_SortByHashEmptyKeys(t *testing.T) {
	t.Parallel()

	// Groups with empty sort keys should not panic and should maintain relative order
	// (the comparator returns false when either key is empty, so sort.Slice treats them as equal)
	groups := []CloneGroup{
		{Hash: "", Size: 5},
		{Hash: "real", Size: 3},
		{Hash: "", Size: 10},
	}

	sortGroupsByCriteria(groups, config.SortByHash, cloneGroupMetrics)

	// "real" should come before empty keys (empty key returns false, so it sorts last)
	realIdx := -1

	for i, g := range groups {
		if g.Hash == "real" {
			realIdx = i
		}
	}

	if realIdx == -1 {
		t.Fatal("group with hash 'real' not found after sort")
	}
}

func TestSortGroupsByCriteria_ProcessedCloneSlice(t *testing.T) {
	t.Parallel()

	// Verify the factory works with []domain.ProcessedClone (the text printer's type)
	groups := [][]domain.ProcessedClone{
		{domain.ProcessedClone{Filename: "b.go", Fragment: "short", TokenCount: 5}},
		{
			domain.ProcessedClone{
				Filename: "a.go", Fragment: "much longer fragment",
				TokenCount: 10,
			},
		},
	}

	sortGroupsByCriteria(groups, config.SortBySize, GroupMetrics[[]domain.ProcessedClone]{
		Size:    totalFragmentSize,
		Count:   func(g []domain.ProcessedClone) int { return len(g) },
		SortKey: func(g []domain.ProcessedClone) string { return g[0].Filename },
	})

	if groups[0][0].Filename != "a.go" {
		t.Errorf("expected a.go first (fragment len 19 > 5), got %s", groups[0][0].Filename)
	}
}

func TestSortGroupsByCriteria_DefaultToSize(t *testing.T) {
	t.Parallel()

	// Unknown criteria should default to size sorting
	groups := []CloneGroup{
		{Hash: "b", Size: 5},
		{Hash: "a", Size: 10},
	}

	sortGroupsByCriteria(groups, config.SortCriteria("__unknown__"), cloneGroupMetrics)

	if groups[0].Hash != "a" {
		t.Errorf("expected default-to-size sorting, got first=%s", groups[0].Hash)
	}
}

func TestSortGroupsByCriteria_EqualValues(t *testing.T) {
	t.Parallel()

	// Equal values should not cause any issues
	groups := []CloneGroup{
		{Hash: "c", Size: 5},
		{Hash: "b", Size: 5},
		{Hash: "a", Size: 5},
	}

	sortGroupsByCriteria(groups, config.SortBySize, cloneGroupMetrics)

	// All size=5, order is unspecified but should not panic
	for _, g := range groups {
		if g.Size != 5 {
			t.Errorf("expected all size=5, got %d", g.Size)
		}
	}
}

func TestSortGroupsByCriteria_SingleElement(t *testing.T) {
	t.Parallel()

	groups := []CloneGroup{
		{Hash: "only", Size: 42},
	}

	sortGroupsByCriteria(groups, config.SortBySize, cloneGroupMetrics)

	if len(groups) != 1 || groups[0].Hash != "only" {
		t.Errorf("single element should be unchanged, got %v", groups)
	}
}

// TestSortCloneGroups_PublicAPI covers the public SortCloneGroups wrapper:
// the production entry point that uses the shared cloneGroupMetrics var.
// The tests above target sortGroupsByCriteria directly; this one verifies
// the wrapper delegates correctly for every supported criterion.
func TestSortCloneGroups_PublicAPI(t *testing.T) {
	t.Parallel()

	mkGroups := func() []CloneGroup {
		return []CloneGroup{
			{Hash: "aaa", Size: 10, Clones: make([]JSONClone, 2)}, // size 10, count 2, tokens 20
			{Hash: "zzz", Size: 5, Clones: make([]JSONClone, 6)},  // size 5,  count 6, tokens 30
			{Hash: "mmm", Size: 50, Clones: make([]JSONClone, 1)}, // size 50, count 1, tokens 50
		}
	}

	t.Run("SortBySize descending", func(t *testing.T) {
		t.Parallel()

		groups := mkGroups()
		SortCloneGroups(groups, config.SortBySize)

		if groups[0].Size != 50 || groups[2].Size != 5 {
			t.Errorf("expected descending sizes [50,10,5], got [%d,%d,%d]",
				groups[0].Size, groups[1].Size, groups[2].Size)
		}
	})

	t.Run("SortByOccurrence descending", func(t *testing.T) {
		t.Parallel()

		groups := mkGroups()
		SortCloneGroups(groups, config.SortByOccurrence)

		if groups[0].Size != 5 || groups[2].Size != 50 {
			t.Errorf("expected descending counts [6,2,1], got sizes [%d,%d,%d]",
				groups[0].Size, groups[1].Size, groups[2].Size)
		}
	})

	t.Run("SortByHash ascending", func(t *testing.T) {
		t.Parallel()

		groups := mkGroups()
		SortCloneGroups(groups, config.SortByHash)

		if groups[0].Hash != "aaa" || groups[2].Hash != "zzz" {
			t.Errorf("expected ascending hashes [aaa,mmm,zzz], got [%s,%s,%s]",
				groups[0].Hash, groups[1].Hash, groups[2].Hash)
		}
	})

	t.Run("SortByTotalTokens descending", func(t *testing.T) {
		t.Parallel()

		groups := mkGroups()
		SortCloneGroups(groups, config.SortByTotalTokens)

		// tokens: 50 (size50*1), 30 (size5*6), 20 (size10*2)
		if groups[0].Size != 50 || groups[1].Size != 5 || groups[2].Size != 10 {
			t.Errorf("expected token-descending [50,30,20] → sizes [50,5,10], got sizes [%d,%d,%d]",
				groups[0].Size, groups[1].Size, groups[2].Size)
		}
	})
}

// TestSortGroupsByCriteria_TiesFallBackToSortKey pins the deterministic
// tie-break: groups that compare equal on the primary criterion (two groups of
// the same size is the common case in a real tree) keep the ascending sort-key
// order whatever order they arrive in. Before the tie-breaker, SortFunc left
// ties in input order, so two identical --all runs printed tied groups in
// different orders.
func TestSortGroupsByCriteria_TiesFallBackToSortKey(t *testing.T) {
	t.Parallel()

	permutations := [][]string{
		{"c", "a", "b"},
		{"b", "c", "a"},
		{"a", "c", "b"},
		{"c", "b", "a"},
	}
	criteria := []config.SortCriteria{config.SortBySize, config.SortByOccurrence, config.SortByTotalTokens}

	for _, sortBy := range criteria {
		for _, order := range permutations {
			groups := make([]CloneGroup, 0, len(order))
			for _, hash := range order {
				groups = append(groups, CloneGroup{Hash: hash, Size: 7, Clones: make([]JSONClone, 3)})
			}

			sortGroupsByCriteria(groups, sortBy, cloneGroupMetrics)

			got := []string{groups[0].Hash, groups[1].Hash, groups[2].Hash}
			if !slices.Equal(got, []string{"a", "b", "c"}) {
				t.Errorf("%v: tied groups sorted as %v from input %v, want [a b c]", sortBy, got, order)
			}
		}
	}
}

// TestSortGroupsByCriteria_PrimaryCriterionWins pins that the sort key only
// breaks ties: the larger group still comes first under size when its hash
// sorts last.
func TestSortGroupsByCriteria_PrimaryCriterionWins(t *testing.T) {
	t.Parallel()

	groups := []CloneGroup{
		{Hash: "aaa", Size: 1, Clones: make([]JSONClone, 1)},
		{Hash: "zzz", Size: 9, Clones: make([]JSONClone, 1)},
	}

	sortGroupsByCriteria(groups, config.SortBySize, cloneGroupMetrics)

	if groups[0].Hash != "zzz" || groups[1].Hash != "aaa" {
		t.Errorf("expected [zzz(9), aaa(1)], got %s, %s", groups[0].Hash, groups[1].Hash)
	}
}

// TestTextGroupSortKey_IsOrderIndependent pins the text printer's sort key:
// it is the smallest filename in the group, not the first clone's, so the
// tie-break does not depend on the order clones are stored in.
func TestTextGroupSortKey_IsOrderIndependent(t *testing.T) {
	t.Parallel()

	groups := [][]domain.ProcessedClone{
		{{Filename: "/src/zeta.go"}, {Filename: "/src/alpha.go"}},
		{{Filename: "/src/middle.go"}},
	}
	metrics := textGroupMetrics()

	if got := metrics.SortKey(groups[0]); got != "/src/alpha.go" {
		t.Errorf("SortKey(group) = %q, want the smallest filename /src/alpha.go", got)
	}

	if got := metrics.SortKey(nil); got != "" {
		t.Errorf("SortKey(empty) = %q, want \"\"", got)
	}
}
