package cmd

import (
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/domain"
	"github.com/LarsArtmann/art-dupl/printer"
	"github.com/LarsArtmann/art-dupl/syntax"
	"github.com/LarsArtmann/art-dupl/syntax/golang"
)

// countingPrinter tracks how many times PrintClones is called and captures
// suppression stats. Used to verify that --suggest-generics does NOT filter
// clone groups (enhancer, not filter).
type countingPrinter struct {
	printedGroups int
	stats         printer.SuppressionStats
}

func (c *countingPrinter) PrintHeader() error { return nil }

func (c *countingPrinter) PrintClones(_ domain.ProcessedCloneGroup, _ ...config.SortCriteria) error {
	c.printedGroups++
	return nil
}

func (c *countingPrinter) PrintFooter() error { return nil }

func (c *countingPrinter) SetSuppressionStats(stats printer.SuppressionStats) {
	c.stats = stats
}

var (
	_ printer.Printer                = (*countingPrinter)(nil)
	_ printer.SuppressionStatsSetter = (*countingPrinter)(nil)
)

func noopReadFileForOutputTest(filename string) ([]byte, error) {
	return []byte("package p\n"), nil
}

// TestPrintCloneGroups_ShowsAllClonesRegardlessOfGenericsCandidate verifies
// that printCloneGroups shows ALL clone groups — both generics candidates and
// non-candidates. This is the core enhancer behavior: --suggest-generics
// annotates rather than filters.
func TestPrintCloneGroups_ShowsAllClonesRegardlessOfGenericsCandidate(t *testing.T) {
	t.Parallel()

	// Group A: generics candidate (different VarType across instances).
	// Two tokens per fragment: the test measures generics candidacy, not
	// trivial-fragment suppression, so the fragments must not be 1-token
	// 1-line shapes (issue #11 labels those non-actionable).
	groupA := [][]*syntax.Node{
		{
			{Type: golang.Ident, Name: "k", VarType: "int64", Filename: "a.go", Pos: 1, End: 2},
			{Type: golang.Ident, Name: "v", Filename: "a.go", Pos: 3, End: 4},
		},
		{
			{Type: golang.Ident, Name: "g", VarType: "string", Filename: "b.go", Pos: 1, End: 2},
			{Type: golang.Ident, Name: "v", Filename: "b.go", Pos: 3, End: 4},
		},
	}

	// Group B: non-generics candidate (same VarType)
	groupB := [][]*syntax.Node{
		{
			{Type: golang.Ident, Name: "x", VarType: "int", Filename: "c.go", Pos: 1, End: 2},
			{Type: golang.Ident, Name: "v", Filename: "c.go", Pos: 3, End: 4},
		},
		{
			{Type: golang.Ident, Name: "y", VarType: "int", Filename: "d.go", Pos: 1, End: 2},
			{Type: golang.Ident, Name: "v", Filename: "d.go", Pos: 3, End: 4},
		},
	}

	groups := map[string][][]*syntax.Node{
		"hash-a": groupA,
		"hash-b": groupB,
	}
	keys := []string{"hash-a", "hash-b"}

	cp := &countingPrinter{}

	err := printCloneGroups(
		cp,
		noopReadFileForOutputTest,
		groups,
		keys,
		config.SortBySize,
		true,                // semantic
		SuppressionConfig{}, // no suppression at all
	)
	if err != nil {
		t.Fatalf("printCloneGroups failed: %v", err)
	}

	if cp.printedGroups != 2 {
		t.Errorf("expected 2 groups printed (enhancer mode shows all), got %d", cp.printedGroups)
	}

	if cp.stats.Shown != 2 {
		t.Errorf("expected stats.Shown=2, got %d", cp.stats.Shown)
	}
}
