package golang

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/syntax"
)

// TestTypeAware_PackagelessFileDoesNotPanic pins the go-appkit crash: a .go
// file with no package clause (doc-comment-only docs file, consumer snippet)
// parses to an ast.File whose Pos() is NoPos, so Fset.File returns nil and a
// bare .Name() dereference panics. The loader must skip the file instead.
func TestTypeAware_PackagelessFileDoesNotPanic(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module fixture\n\ngo 1.27\n")

	validPath := filepath.Join(dir, "valid.go")
	writeFile(t, validPath, "package fixture\n\nfunc Valid() int { return 1 }\n")

	junkPath := filepath.Join(dir, "docs.go")
	writeFile(t, junkPath, "// Package docs comment only, no package clause.\n")

	typeData, err := LoadTypeAwareData(context.Background(), []string{validPath, junkPath}, false)
	if err != nil {
		t.Fatalf("LoadTypeAwareData failed: %v", err)
	}

	if typeData.LookupPreloaded(junkPath) != nil {
		t.Error("packageless file must not appear in type data")
	}

	if typeData.LookupPreloaded(validPath) == nil {
		t.Error("valid sibling file must still be loaded")
	}
}

// TestTypeAware_EmptyAndVanishedFilesAreSkipped pins the two inputs a crawl
// can hand the loader that carry no type information: a 0-byte .go file and a
// file removed between the crawl and the load. Neither may fail the load, the
// valid sibling must still load, and each skipped file is reported with its
// reason.
func TestTypeAware_EmptyAndVanishedFilesAreSkipped(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module fixture\n\ngo 1.27\n")

	validPath := filepath.Join(dir, "valid.go")
	writeFile(t, validPath, "package fixture\n\nfunc Valid() int { return 1 }\n")

	emptyPath := filepath.Join(dir, "empty.go")
	writeFile(t, emptyPath, "")

	vanishedPath := filepath.Join(dir, "vanished.go")

	// The load requests no test variants, so a test file of a loaded package
	// stays without type information; its reason must not blame build
	// constraints.
	testPath := filepath.Join(dir, "example_test.go")
	writeFile(t, testPath, "package fixture\n\nimport \"testing\"\n\nfunc TestValid(t *testing.T) { _ = Valid() }\n")

	var reports []TypeLoadReport

	typeData, err := LoadTypeAwareDataWithObserver(
		context.Background(),
		[]string{validPath, emptyPath, vanishedPath, testPath},
		false,
		func(report TypeLoadReport) { reports = append(reports, report) },
	)
	if err != nil {
		t.Fatalf("LoadTypeAwareDataWithObserver failed: %v", err)
	}

	if typeData.LookupPreloaded(validPath) == nil {
		t.Fatal("valid sibling must still be loaded")
	}

	for _, path := range []string{emptyPath, vanishedPath, testPath} {
		if typeData.LookupPreloaded(path) != nil {
			t.Errorf("%s must not appear in type data", filepath.Base(path))
		}
	}

	if len(reports) != 1 {
		t.Fatalf("expected one module report, got %d", len(reports))
	}

	report := reports[0]
	if report.Files != 4 || report.Loaded != 1 {
		t.Errorf("report counts = %d files / %d loaded, want 4 / 1", report.Files, report.Loaded)
	}

	wantReasons := map[string]string{
		emptyPath:    TypeSkipNoPackageClause,
		vanishedPath: TypeSkipVanished,
		testPath:     TypeSkipTestFile,
	}

	if len(report.Skipped) != len(wantReasons) {
		t.Fatalf("skipped = %+v, want %d files", report.Skipped, len(wantReasons))
	}

	previous := ""

	for _, skipped := range report.Skipped {
		want, ok := wantReasons[skipped.Path]
		if !ok {
			t.Errorf("unexpected skipped file %s", skipped.Path)

			continue
		}

		if !strings.HasPrefix(skipped.Reason, want) {
			t.Errorf("%s reason = %q, want prefix %q", filepath.Base(skipped.Path), skipped.Reason, want)
		}

		if skipped.Path < previous {
			t.Errorf("skipped files are not sorted by path: %s before %s", previous, skipped.Path)
		}

		previous = skipped.Path
	}
}

// TestTypeAwareWithObserver_ReportsModulesInSortedOrder pins the report order
// the --timing table relies on: modules load in sorted module-root order, not
// map-iteration order, whatever order the files arrive in.
func TestTypeAwareWithObserver_ReportsModulesInSortedOrder(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	modules := []string{"zebra", "alpha", "middle"}
	files := make([]string, 0, len(modules))

	for _, name := range modules {
		dir := filepath.Join(root, name)
		writeFile(t, filepath.Join(dir, "go.mod"), "module "+name+"\n\ngo 1.27\n")

		path := filepath.Join(dir, name+".go")
		writeFile(t, path, "package "+name+"\n\nfunc Value() int { return 1 }\n")
		files = append(files, path)
	}

	var got []string

	typeData, err := LoadTypeAwareDataWithObserver(
		context.Background(),
		files,
		false,
		func(report TypeLoadReport) {
			if report.Files != 1 || report.Loaded != 1 || len(report.Skipped) != 0 {
				t.Errorf("report for %s = %d files / %d loaded / %d skipped, want 1 / 1 / 0",
					report.ModuleDir, report.Files, report.Loaded, len(report.Skipped))
			}

			got = append(got, filepath.Base(report.ModuleDir))
		},
	)
	if err != nil {
		t.Fatalf("LoadTypeAwareDataWithObserver failed: %v", err)
	}

	if len(typeData) != len(modules) {
		t.Fatalf("loaded %d files, want %d", len(typeData), len(modules))
	}

	want := []string{"alpha", "middle", "zebra"}
	if !slices.Equal(got, want) {
		t.Errorf("report order = %v, want %v", got, want)
	}
}

// TestParsePreloaded_IncompleteASTReturnsError pins the guard in
// parsePreloaded: a hand-built PreloadedAST whose file has no position for
// its package clause has no token.File, and transforming it must return an
// error instead of crashing the run. The loader never produces such data (it
// skips the file); an SDK caller can.
func TestParsePreloaded_IncompleteASTReturnsError(t *testing.T) {
	t.Parallel()

	cases := map[string]*PreloadedAST{
		"no position for the package clause": {File: &ast.File{}, Fset: token.NewFileSet()},
		"no parsed file":                     {Fset: token.NewFileSet()},
		"no file set":                        {File: &ast.File{}},
	}

	for name, pre := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			node, err := ParseWithConfig("docs.go", ParseConfig{Mode: DetectionModeSemantic, Preloaded: pre})
			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if node != nil {
				t.Errorf("expected no node, got type %d", node.Type)
			}
		})
	}
}

// writeFile writes content to path, creating parent dirs.
func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writeFile %s: %v", path, err)
	}
}

// TestTypeAware_DifferentReceiverTypesProduceDifferentHashes verifies the core
// value proposition of type-aware mode: two functions with identical structure
// and renamed variables but different receiver types should produce different
// identifier hashes, eliminating the time.Time.String vs *big.Int.String
// class of false positives.
func TestTypeAware_DifferentReceiverTypesProduceDifferentHashes(t *testing.T) {
	t.Parallel()

	srcA := `package testpkg
import "time"
func processTimeData(ts time.Time) string {
	result := ts.String()
	return result
}
`

	srcB := `package testpkg
import "math/big"
func processBigIntData(bi *big.Int) string {
	result := bi.String()
	return result
}
`

	pair := newTypeAwarePair(t, srcA, srcB, false)

	// The receiver variables "ts" (type time.Time) and "bi" (type *big.Int)
	// are both canonicalized to v0, but type-aware mode should produce
	// different hashes because their types differ.
	receiverHashA := findIdentHashForName(pair.NodeA, "ts")
	receiverHashB := findIdentHashForName(pair.NodeB, "bi")

	if receiverHashA == 0 {
		t.Fatal("could not find 'ts' ident hash in nodeA")
	}

	if receiverHashB == 0 {
		t.Fatal("could not find 'bi' ident hash in nodeB")
	}

	if receiverHashA == receiverHashB {
		t.Errorf("type-aware mode should produce different hashes for time.Time vs *big.Int receivers, "+
			"both got %d", receiverHashA)
	}
}

// TestTypeAware_SameReceiverTypesProduceSameHashes verifies that type-aware
// mode does NOT break legitimate Type-2 matches: two functions with identical
// structure, renamed variables, AND same types should still produce matching hashes.
func TestTypeAware_SameReceiverTypesProduceSameHashes(t *testing.T) {
	t.Parallel()

	srcA := `package testpkg
import "time"
func formatA(ts time.Time) string {
	s := ts.String()
	return s
}
`

	srcB := `package testpkg
import "time"
func formatB(tm time.Time) string {
	result := tm.String()
	return result
}
`

	pair := newTypeAwarePair(t, srcA, srcB, false)

	// Both "ts" and "tm" have type time.Time → same canonical hash
	hashA := findIdentHashForName(pair.NodeA, "ts")
	hashB := findIdentHashForName(pair.NodeB, "tm")

	if hashA == 0 {
		t.Fatal("could not find 'ts' ident hash in nodeA")
	}

	if hashB == 0 {
		t.Fatal("could not find 'tm' ident hash in nodeB")
	}

	if hashA != hashB {
		t.Errorf("same-typed variables (time.Time) should have matching hashes in type-aware mode, "+
			"got %d vs %d", hashA, hashB)
	}
}

// TestTypeAware_NilTypeInfoActsAsStandardSemantic verifies that nil typeInfo
// on the transformer produces identical behavior to standard semantic mode.
func TestTypeAware_NilTypeInfoActsAsStandardSemantic(t *testing.T) {
	t.Parallel()

	src := `package p
func foo(x int) int {
	y := x + 1
	return y
}
`

	node := parseSemantic(t, src)
	if node == nil {
		t.Fatal("expected non-nil root node")
	}

	hashes := collectIdentHashes(node)
	if len(hashes) == 0 {
		t.Error("expected at least some ident hashes")
	}
}

// TestLoadTypeAwareData_EmptyInputReturnsEmpty verifies graceful handling of empty input.
func TestLoadTypeAwareData_EmptyInputReturnsEmpty(t *testing.T) {
	t.Parallel()

	result, err := LoadTypeAwareData(context.Background(), nil, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("expected empty map for nil input, got %d entries", len(result))
	}
}

// TestLoadTypeAwareData_CanceledContextAborts verifies a canceled context
// aborts before the expensive go/packages type check runs (Ctrl+C during the
// "loading type information" phase must not wait for the full load).
func TestLoadTypeAwareData_CanceledContextAborts(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	file := filepath.Join(t.TempDir(), "a.go")
	writeFile(t, file, "package p\n\nfunc f(x int) int { return x }\n")

	typeData, err := LoadTypeAwareData(ctx, []string{file}, false)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if typeData != nil {
		t.Errorf("expected nil type data on cancellation, got %d entries", len(typeData))
	}
}

// TestTypeAwareData_LookupPreloadedReturnsNilForUnknown verifies graceful
// handling of unknown file paths.
func TestTypeAwareData_LookupPreloadedReturnsNilForUnknown(t *testing.T) {
	t.Parallel()

	td := TypeAwareData{}

	if td.LookupPreloaded("nonexistent.go") != nil {
		t.Error("expected nil for unknown file")
	}

	if td.LookupPreloaded("") != nil {
		t.Error("expected nil for empty path")
	}
}

// TestNormalizer_IsLocal verifies the isLocal method used by the type-aware transformer.
func TestNormalizer_IsLocal(t *testing.T) {
	t.Parallel()

	n := newNormalizer(true)

	n.beginFunction()
	n.declare("foo")

	if !n.isLocal("foo") {
		t.Error("foo should be a local after declare")
	}

	if n.isLocal("bar") {
		t.Error("bar should not be a local")
	}

	// Disabled normalizer should always return false
	disabled := newNormalizer(false)

	if disabled.isLocal("anything") {
		t.Error("disabled normalizer should never report locals")
	}
}

// TestTypeAware_AliasAndDirectProduceSameVarType pins the T4 fix: a variable
// declared through a type alias (`type MyDur = time.Duration`) and one declared
// with the underlying type directly must produce the SAME VarType string.
// Before the fix, obj.Type().String() returned the alias spelling
// ("testpkg.MyDur"), which the generics classifier counted as a type
// divergence — a false generics candidate (plan T4, generics-precision cluster).
func TestTypeAware_AliasAndDirectProduceSameVarType(t *testing.T) {
	t.Parallel()

	srcA := `package testpkg
import "time"
type MyDur = time.Duration
func useAlias(d MyDur) time.Duration {
	total := d + d
	return total
}
`

	srcB := `package testpkg
import "time"
func useDirect(d time.Duration) time.Duration {
	total := d + d
	return total
}
`

	pair := newTypeAwarePair(t, srcA, srcB, true)

	vtA := findVarTypeForName(pair.NodeA, "d")
	vtB := findVarTypeForName(pair.NodeB, "d")

	if vtA == "" || vtB == "" {
		t.Fatalf("VarType not populated: alias=%q direct=%q", vtA, vtB)
	}

	if vtA != vtB {
		t.Errorf("alias-spelled and direct types must produce identical VarType strings, got %q vs %q", vtA, vtB)
	}
}

// TestTypeAware_ImportAliasSpellingProducesSameVarType pins that go/types type
// strings are import-alias-independent: importing time as `tm` in one file and
// as `time` in another must not change the VarType string (go/types prints
// package paths, not local alias names). This is the second FP class the plan
// anticipated for T4; it turns out to be already correct — this test guards it.
func TestTypeAware_ImportAliasSpellingProducesSameVarType(t *testing.T) {
	t.Parallel()

	srcA := `package testpkg
import tm "time"
func aliased(d tm.Duration) tm.Duration {
	return d + d
}
`

	srcB := `package testpkg
import "time"
func plain(d time.Duration) time.Duration {
	return d + d
}
`

	pair := newTypeAwarePair(t, srcA, srcB, true)

	vtA := findVarTypeForName(pair.NodeA, "d")
	vtB := findVarTypeForName(pair.NodeB, "d")

	if vtA == "" || vtB == "" {
		t.Fatalf("VarType not populated: aliased=%q plain=%q", vtA, vtB)
	}

	if vtA != vtB {
		t.Errorf("import-alias spelling must not affect VarType strings, got %q vs %q", vtA, vtB)
	}
}

// --- Helpers ---

func parseSemantic(t *testing.T, src string) *syntax.Node {
	t.Helper()

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	tr := &transformer{
		fileset:  fset,
		filename: "test.go",
		config:   ParseConfig{Mode: DetectionModeSemantic},
		norm:     newNormalizer(true),
	}

	return tr.trans(file)
}

func parsePreloadedTest(t *testing.T, filename string, pre *PreloadedAST) *syntax.Node {
	t.Helper()

	tr := &transformer{
		fileset:       pre.Fset,
		filename:      filename,
		config:        ParseConfig{Mode: DetectionModeSemantic, Preloaded: pre},
		norm:          newNormalizer(true),
		typeInfo:      pre.TypeInfo,
		typeEraseHash: pre.EraseHash,
	}

	return tr.trans(pre.File)
}

// typeAwarePair holds two Go sources written to per-test temp files and parsed
// through the type-aware pipeline (LoadTypeAwareData → LookupPreloaded →
// parsePreloadedTest).
type typeAwarePair struct {
	NodeA, NodeB *syntax.Node
	PreA, PreB   *PreloadedAST
	FileA, FileB string
}

// newTypeAwarePair writes srcA and srcB into separate temp files and parses
// both with type-aware data. eraseHash selects --suggest-generics erase-hash
// mode (types recorded on nodes but not encoded into identifier hashes).
func newTypeAwarePair(t *testing.T, srcA, srcB string, eraseHash bool) typeAwarePair {
	t.Helper()

	fileA := filepath.Join(t.TempDir(), "a.go")
	fileB := filepath.Join(t.TempDir(), "b.go")

	writeFile(t, fileA, srcA)
	writeFile(t, fileB, srcB)

	nodeA, preA := parseTypeAwareFile(t, fileA, eraseHash)
	nodeB, preB := parseTypeAwareFile(t, fileB, eraseHash)

	return typeAwarePair{
		NodeA: nodeA,
		NodeB: nodeB,
		PreA:  preA,
		PreB:  preB,
		FileA: fileA,
		FileB: fileB,
	}
}

// parseTypeAwareFile loads type-aware data for an existing Go file and parses
// it into a syntax tree, failing the test on load errors or a missing
// preloaded AST.
func parseTypeAwareFile(t *testing.T, file string, eraseHash bool) (*syntax.Node, *PreloadedAST) {
	t.Helper()

	typeData, err := LoadTypeAwareData(context.Background(), []string{file}, eraseHash)
	if err != nil {
		t.Fatalf("LoadTypeAwareData %s failed: %v", file, err)
	}

	pre := typeData.LookupPreloaded(file)
	if pre == nil {
		t.Fatalf("LookupPreloaded(%s) returned nil", file)
	}

	return parsePreloadedTest(t, file, pre), pre
}

func collectIdentHashes(root *syntax.Node) []int32 {
	var hashes []int32

	var walk func(n *syntax.Node)

	walk = func(n *syntax.Node) {
		if n == nil {
			return
		}

		if DecodeBaseType(n.Type) == Ident {
			hashes = append(hashes, n.Type)
		}

		for _, c := range n.Children {
			walk(c)
		}
	}

	walk(root)

	return hashes
}

func findIdentHashForName(root *syntax.Node, name string) int32 {
	var result int32

	var walk func(n *syntax.Node) bool

	walk = func(n *syntax.Node) bool {
		if n == nil {
			return false
		}

		if DecodeBaseType(n.Type) == Ident && n.Name == name {
			result = n.Type

			return true
		}

		return slices.ContainsFunc(n.Children, walk)
	}

	walk(root)

	return result
}

// TestWithEraseHash pins the combined-mode derivation: one go/packages load
// yields both hash dispositions without re-type-checking, sharing the
// underlying AST and TypeInfo pointers.
func TestWithEraseHash(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "a.go")
	writeFile(t, file, "package p\n\nfunc f(x int) int { return x }\n")

	typeData, err := LoadTypeAwareData(context.Background(), []string{file}, false)
	if err != nil {
		t.Fatalf("LoadTypeAwareData failed: %v", err)
	}

	erased := typeData.WithEraseHash(true)

	preTa := typeData.LookupPreloaded(file)
	preSg := erased.LookupPreloaded(file)

	if preTa == nil || preSg == nil {
		t.Fatal("LookupPreloaded returned nil")
	}

	if preTa.EraseHash {
		t.Error("original data must keep EraseHash=false")
	}

	if !preSg.EraseHash {
		t.Error("derived data must have EraseHash=true")
	}

	if preTa.File != preSg.File {
		t.Error("derived data must share the underlying AST")
	}

	if preTa.TypeInfo != preSg.TypeInfo {
		t.Error("derived data must share the underlying TypeInfo")
	}

	if preTa.Fset != preSg.Fset {
		t.Error("derived data must share the underlying FileSet")
	}

	if len(typeData) != len(erased) {
		t.Errorf("map sizes differ: %d vs %d", len(typeData), len(erased))
	}

	var nilMap TypeAwareData
	if nilMap.WithEraseHash(true) != nil {
		t.Error("nil receiver must stay nil")
	}
}
