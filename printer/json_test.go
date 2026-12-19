package printer

import (
	"bytes"
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/domain"
	"github.com/LarsArtmann/art-dupl/internal/testutil"
	"github.com/LarsArtmann/art-dupl/syntax"
)

func TestJSONPrinter_PrintHeader(t *testing.T) {
	var buf bytes.Buffer

	printer := NewJSON(&buf, mockReadFile(""))

	err := printer.PrintHeader()
	if err != nil {
		t.Fatalf("PrintHeader failed: %v", err)
	}

	jsonPrinter := printer.(*JSONPrinter)
	testutil.AssertFieldValue(t, jsonPrinter.cloneIndex, 0, "iota")

	testutil.AssertFieldValue(t, jsonPrinter.filesCount, 0, "filesCount")

	testutil.AssertFieldValue(t, jsonPrinter.totalClones, 0, "totalClones")
}

func TestJSONPrinter_PrintClones(t *testing.T) {
	// Create test file content
	testContent := `package main

import "fmt"

func foo() {
	fmt.Println("hello")
}

func bar() {
	fmt.Println("hello")
}
`

	var buf bytes.Buffer

	printer := NewJSON(&buf, mockReadFile(testContent))

	// Create mock duplicate nodes
	nodes := createMockNodes(t)
	dups := [][]*syntax.Node{nodes}

	err := printer.PrintClones(processTestNodes(mockReadFile(testContent), "test", dups))
	if err != nil {
		t.Fatalf("PrintClones failed: %v", err)
	}

	jsonPrinter := printer.(*JSONPrinter)
	testutil.AssertFieldValue(t, jsonPrinter.cloneIndex, 1, "iota")

	testutil.AssertFieldValue(t, len(jsonPrinter.cloneGroups), 1, "clone groups")
}

func TestJSONPrinter_OutputJSON(t *testing.T) {
	testContent := `package main

func foo() {
	return "test"
}
`

	var buf bytes.Buffer

	printer := NewJSON(&buf, mockReadFile(testContent))

	// Add some mock data
	jsonPrinter := printer.(*JSONPrinter)
	jsonPrinter.cloneGroups = []CloneGroup{
		{
			Hash: "test-hash",
			Size: 100,
			Clones: []JSONClone{
				{
					Filename:  testFilename,
					LineStart: 1,
					LineEnd:   5,
					Fragment:  "test fragment",
				},
			},
		},
	}
	jsonPrinter.totalClones = 1
	jsonPrinter.filesCount = 1

	err := jsonPrinter.OutputJSON(15, "size", "")
	if err != nil {
		t.Fatalf("OutputJSON failed: %v", err)
	}

	output := buf.String()
	testutil.AssertStringContains(t, output, "\"version\":", "JSON output missing version field")
	testutil.AssertStringContains(
		t,
		output,
		"\"clone_groups\":",
		"JSON output missing clone_groups field",
	)
	testutil.AssertStringContains(t, output, "test-hash", "JSON output missing test hash")
}

func TestJSONPrinter_EmptyOutput(t *testing.T) {
	var buf bytes.Buffer

	printer := NewJSON(&buf, mockReadFile(""))

	// Properly initialize the printer
	err := printer.PrintHeader()
	if err != nil {
		t.Fatalf("PrintHeader failed: %v", err)
	}

	jsonPrinter := printer.(*JSONPrinter)

	err = jsonPrinter.OutputJSON(15, "size", "")
	if err != nil {
		t.Fatalf("OutputJSON with empty data failed: %v", err)
	}

	// Parse JSON to validate structure
	var output JSONOutput

	err = json.Unmarshal(buf.Bytes(), &output)
	if err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if len(output.CloneGroups) != 0 {
		t.Errorf("Expected 0 clone groups, got %d", len(output.CloneGroups))
	}

	if output.Summary.TotalCloneGroups != 0 {
		t.Errorf("Expected 0 total clone groups, got %d", output.Summary.TotalCloneGroups)
	}

	if output.Summary.TotalClones != 0 {
		t.Errorf("Expected 0 total clones, got %d", output.Summary.TotalClones)
	}
}

// TestJSONPrinter_Tree pins the scanned-tree provenance (issue #19): the
// document's metadata names the tree when it is known and keeps its
// historical shape when it is not.
func TestJSONPrinter_Tree(t *testing.T) {
	t.Parallel()

	render := func(tree string) string {
		var buf bytes.Buffer

		jp := NewJSON(&buf, mockReadFile("")).(*JSONPrinter)
		jp.SetTree(tree)

		if err := jp.OutputJSON(15, "size", ""); err != nil {
			t.Fatalf("OutputJSON() error: %v", err)
		}

		return buf.String()
	}

	for _, tree := range []string{"abc1234", "abc1234 dirty"} {
		t.Run(tree, func(t *testing.T) {
			t.Parallel()

			output := render(tree)

			testutil.AssertStringContains(
				t,
				output,
				`"tree": "`+tree+`"`,
				"document metadata must name the scanned tree",
			)

			var doc JSONOutput

			if err := json.Unmarshal([]byte(output), &doc); err != nil {
				t.Fatalf("parse JSON output: %v", err)
			}

			if doc.Tree != tree {
				t.Errorf("Tree = %q, want %q", doc.Tree, tree)
			}
		})
	}

	if output := render(""); strings.Contains(output, `"tree"`) {
		t.Errorf("unknown tree must keep the document unchanged, got:\n%s", output)
	}
}

func TestToJSONClone_NonActionablePattern(t *testing.T) {
	t.Parallel()

	cl := domain.ProcessedClone{
		Filename: "a.go", LineStart: 1, LineEnd: 5,
		Classification: domain.CloneClassification{
			NonActionablePattern: "guard-clause",
			Actionability:        domain.NonActionable,
			CloneType:            domain.CloneType2,
		},
	}

	got := toJSONClone(cl)

	if got.NonActionablePattern != "guard-clause" {
		t.Errorf("NonActionablePattern = %q, want %q", got.NonActionablePattern, "guard-clause")
	}
}

func TestJSONPrinter_NonActionablePatternSerialized(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	jp := NewJSON(&buf, mockReadFile("")).(*JSONPrinter)
	jp.cloneGroups = []CloneGroup{
		{
			Hash: "h",
			Size: 10,
			Clones: []JSONClone{
				{
					Filename: "a.go", LineStart: 1, LineEnd: 5,
					NonActionablePattern: "guard-clause",
					Actionability:        domain.NonActionable,
				},
			},
		},
	}
	jp.totalClones = 1
	jp.filesCount = 1

	if err := jp.OutputJSON(5, "size", ""); err != nil {
		t.Fatalf("OutputJSON: %v", err)
	}

	var output JSONOutput

	if err := json.Unmarshal(buf.Bytes(), &output); err != nil {
		t.Fatalf("parse output: %v", err)
	}

	got := output.CloneGroups[0].Clones[0].NonActionablePattern
	if got != "guard-clause" {
		t.Errorf("NonActionablePattern = %q, want %q", got, "guard-clause")
	}
}

func createMockNodes(t *testing.T) []*syntax.Node {
	t.Helper()
	// Create a simple mock node structure
	// In practice, these would be real AST nodes from parsed Go code
	nodes := testutil.CreateMockNodes(2, testFilename)

	// Adjust positions for specific test requirements
	nodes[0].Pos = 10
	nodes[0].End = 30
	nodes[1].Pos = 40
	nodes[1].End = 60

	return nodes
}

func TestJSONPrinter_SetHash(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	p := NewJSON(&buf, mockReadFile(""))
	jp := p.(*JSONPrinter)

	jp.SetHash("abc123")

	if jp.currentHash != "abc123" {
		t.Errorf("currentHash = %q, want %q", jp.currentHash, "abc123")
	}
}

func TestJSONPrinter_SetFilesCount(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	p := NewJSON(&buf, mockReadFile(""))
	jp := p.(*JSONPrinter)

	jp.SetFilesCount(42)

	testutil.AssertFieldValue(t, jp.filesCount, 42, "filesCount")
}

func TestJSONPrinter_PrintFooter(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	p := NewJSON(&buf, mockReadFile(""))

	err := p.PrintFooter()
	if err != nil {
		t.Fatalf("PrintFooter() error: %v", err)
	}
}

func TestJSONPrinter_PrintClones_WithHash(t *testing.T) {
	t.Parallel()

	testContent := "package main\n\nfunc foo() {\n\tfmt.Println(\"hello\")\n}\n"

	var buf bytes.Buffer

	p := NewJSON(&buf, mockReadFile(testContent))
	jp := p.(*JSONPrinter)
	jp.SetHash("deadbeef")

	nodes := createMockNodes(t)
	dups := [][]*syntax.Node{nodes}

	err := p.PrintClones(processTestNodes(mockReadFile(testContent), "test", dups))
	if err != nil {
		t.Fatalf("PrintClones() error: %v", err)
	}

	if len(jp.cloneGroups) != 1 {
		t.Fatalf("clone groups = %d, want 1", len(jp.cloneGroups))
	}

	if jp.cloneGroups[0].Hash != "deadbeef" {
		t.Errorf("hash = %q, want %q", jp.cloneGroups[0].Hash, "deadbeef")
	}
}

func TestJSONPrinter_OutputSimpleJSON(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	p := NewJSON(&buf, mockReadFile(""))
	jp := p.(*JSONPrinter)

	jp.cloneGroups = []CloneGroup{
		{
			Hash: "abc",
			Size: 10,
			Clones: []JSONClone{
				{Filename: "a.go", LineStart: 1, LineEnd: 5, Fragment: "code"},
				{Filename: "b.go", LineStart: 2, LineEnd: 6, Fragment: "code"},
			},
		},
	}
	jp.totalClones = 2

	err := jp.OutputSimpleJSON(config.SortBySize)
	if err != nil {
		t.Fatalf("OutputSimpleJSON() error: %v", err)
	}

	output := buf.String()

	testutil.AssertStringContains(t, output, `"hash"`, "OutputSimpleJSON() missing hash field")

	testutil.AssertStringContains(t, output, `"abc"`, "OutputSimpleJSON() missing hash value")

	testutil.AssertStringContains(t, output, `"score"`, "OutputSimpleJSON() missing score field")

	testutil.AssertStringContains(
		t,
		output,
		`"instances"`,
		"OutputSimpleJSON() missing instances field",
	)
}

func TestJSONPrinter_OutputSimpleJSON_Empty(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	p := NewJSON(&buf, mockReadFile(""))
	jp := p.(*JSONPrinter)

	err := jp.OutputSimpleJSON(config.SortBySize)
	if err != nil {
		t.Fatalf("OutputSimpleJSON(empty) error: %v", err)
	}

	output := buf.String()

	if output != "[]" && output != "[\n]" {
		t.Errorf("OutputSimpleJSON(empty) = %q, want empty array", output)
	}
}

func TestJSONPrinter_PrintClones_MultipleGroups(t *testing.T) {
	t.Parallel()

	testContent := "package main\n\nfunc foo() {\n\tfmt.Println(\"hello\")\n}\n"

	var buf bytes.Buffer

	p := NewJSON(&buf, mockReadFile(testContent))
	jp := p.(*JSONPrinter)

	nodes := createMockNodes(t)

	for range 2 {
		err := p.PrintClones(
			processTestNodes(mockReadFile(testContent), "test", [][]*syntax.Node{nodes}),
		)
		if err != nil {
			t.Fatalf("PrintClones error: %v", err)
		}
	}

	if len(jp.cloneGroups) != 2 {
		t.Errorf("clone groups = %d, want 2", len(jp.cloneGroups))
	}

	testutil.AssertFieldValue(t, jp.totalClones, 2, "totalClones")
}

func mockReadFile(content string) ReadFile {
	return func(filename string) ([]byte, error) {
		return []byte(content), nil
	}
}

func TestJSONPrinter_AnchorIDSerialized(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	jp := NewJSON(&buf, mockReadFile("")).(*JSONPrinter)
	jp.cloneGroups = []CloneGroup{
		{
			Hash: "abcdef0123456789",
			Size: 10,
			Clones: []JSONClone{
				{Filename: "a.go", LineStart: 1, LineEnd: 5},
			},
		},
		{
			Hash: "", // degenerate hash: falls back to the positional anchor
			Size: 5,
			Clones: []JSONClone{
				{Filename: "b.go", LineStart: 7, LineEnd: 9},
			},
		},
	}
	jp.totalClones = 2
	jp.filesCount = 2

	if err := jp.OutputJSON(5, "size", ""); err != nil {
		t.Fatalf("OutputJSON: %v", err)
	}

	var output JSONOutput

	if err := json.Unmarshal(buf.Bytes(), &output); err != nil {
		t.Fatalf("parse output: %v", err)
	}

	if len(output.CloneGroups) != 2 {
		t.Fatalf("CloneGroups len = %d, want 2", len(output.CloneGroups))
	}

	want := groupAnchorID("abcdef0123456789", 1)
	if got := output.CloneGroups[0].AnchorID; got != want {
		t.Errorf("AnchorID = %q, want %q (must match the HTML view derivation)", got, want)
	}

	if want := groupAnchorID("", 2); output.CloneGroups[1].AnchorID != want {
		t.Errorf("empty-hash AnchorID = %q, want positional fallback %q", output.CloneGroups[1].AnchorID, want)
	}
}

func TestJSONPrinter_ExplainObject(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	jp := NewJSON(&buf, mockReadFile("")).(*JSONPrinter)
	jp.SetExplain(true)
	jp.SetHash("h")
	jp.SetFilesCount(1)

	group := domain.ProcessedCloneGroup{
		Clones: []domain.ProcessedClone{
			{
				TokenCount: 10,
				Filename:   "a.go", LineStart: 1, LineEnd: 5,
				Classification: domain.CloneClassification{
					NonActionablePattern: "guard-clause",
					Actionability:        domain.NonActionable,
					CloneType:            domain.CloneType2,
					Category:             domain.CategoryBlock,
					Tokens:               10,
					Lines:                5,
					Suggestion:           "why: guard clause boilerplate",
				},
			},
		},
	}

	if err := jp.PrintClones(group); err != nil {
		t.Fatalf("PrintClones: %v", err)
	}

	if err := jp.OutputJSON(5, "size", ""); err != nil {
		t.Fatalf("OutputJSON: %v", err)
	}

	var output JSONOutput

	if err := json.Unmarshal(buf.Bytes(), &output); err != nil {
		t.Fatalf("parse output: %v", err)
	}

	clone := output.CloneGroups[0].Clones[0]
	if clone.Explanation == nil {
		t.Fatal("explanation object missing with --explain set")
	}

	if clone.Explanation.Pattern != "guard-clause" {
		t.Errorf("explanation pattern = %q, want guard-clause", clone.Explanation.Pattern)
	}

	if clone.Explanation.Actionability != domain.NonActionable {
		t.Errorf("explanation actionability = %v, want %v", clone.Explanation.Actionability, domain.NonActionable)
	}

	if clone.Explanation.Tokens != 10 || clone.Explanation.Lines != 5 {
		t.Errorf("explanation tokens/lines = %d/%d, want 10/5", clone.Explanation.Tokens, clone.Explanation.Lines)
	}

	if clone.Explanation.CloneType != domain.CloneType2 || clone.Explanation.Category != domain.CategoryBlock {
		t.Errorf("explanation clone_type/category = %v/%v", clone.Explanation.CloneType, clone.Explanation.Category)
	}

	if clone.Explanation.Suggestion == "" {
		t.Error("explanation suggestion missing")
	}

	if clone.NonActionablePattern != "guard-clause" {
		t.Error("non_actionable_pattern must stay for back-compat alongside the explanation object")
	}
}

func TestJSONPrinter_NoExplainOmitsObject(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	jp := NewJSON(&buf, mockReadFile("")).(*JSONPrinter)
	jp.cloneGroups = []CloneGroup{
		{
			Hash: "h",
			Size: 10,
			Clones: []JSONClone{
				{Filename: "a.go", LineStart: 1, LineEnd: 5},
			},
		},
	}
	jp.totalClones = 1
	jp.filesCount = 1

	if err := jp.OutputJSON(5, "size", ""); err != nil {
		t.Fatalf("OutputJSON: %v", err)
	}

	if bytes.Contains(buf.Bytes(), []byte(`"explanation"`)) {
		t.Error("explanation object must be absent without --explain")
	}
}

func TestBuildExplanationMirrorsWriteExplanation(t *testing.T) {
	t.Parallel()

	cls := domain.CloneClassification{
		CloneType:            domain.CloneType2,
		Actionability:        domain.Actionable,
		Category:             domain.CategoryCall,
		Tokens:               42,
		Lines:                7,
		Suggestion:           "extract to helper",
		Extractability:       domain.Extractability{CanExtract: true, EstimatedLinesSaved: 12},
		NonActionablePattern: "",
	}

	e := buildExplanation(domain.ProcessedClone{Classification: cls})

	if e.CloneType != domain.CloneType2 || e.Category != domain.CategoryCall {
		t.Fatalf("clone_type/category mismatch: %v/%v", e.CloneType, e.Category)
	}

	if e.Tokens != 42 || e.Lines != 7 {
		t.Fatalf("tokens/lines mismatch: %d/%d", e.Tokens, e.Lines)
	}

	if e.Extractability == "" {
		t.Fatal("extractability estimate missing for extractable clone")
	}

	if e.Suggestion != "extract to helper" {
		t.Errorf("suggestion = %q", e.Suggestion)
	}

	cls.Extractability.CanExtract = false

	e = buildExplanation(domain.ProcessedClone{Classification: cls})
	if e.Extractability != "" {
		t.Errorf("extractability must be empty when not extractable, got %q", e.Extractability)
	}
}
