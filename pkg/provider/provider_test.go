package provider

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LarsArtmann/art-dupl/internal/gitignore"
	"github.com/LarsArtmann/art-dupl/internal/jsonutil"
	"github.com/LarsArtmann/art-dupl/internal/testutil"
	"github.com/LarsArtmann/art-dupl/pkg/artdupl"
	"github.com/LarsArtmann/art-dupl/printer/finding"
	gofinding "github.com/larsartmann/go-finding"
	toolsdk "github.com/larsartmann/go-finding/toolsdk"
)

const toolName = finding.ToolName

const duplicatedFunction = `func processOrder(orderID string, quantity int) (int, error) {
	total := quantity * 3
	adjusted := total + 7
	scaled := adjusted * 2
	if scaled > 100 {
		scaled = scaled - 10
	}
	if orderID == "" {
		return 0, errors.New("empty order")
	}
	normalized := scaled / 2
	finalTotal := normalized + adjusted
	return finalTotal, nil
}
`

const renamedFunction = `func processShipment(shipmentID string, boxes int) (int, error) {
	total := boxes * 3
	adjusted := total + 11
	scaled := adjusted * 2
	if scaled > 100 {
		scaled = scaled - 10
	}
	if shipmentID == "" {
		return 0, errors.New("empty shipment")
	}
	normalized := scaled / 2
	finalTotal := normalized + adjusted
	return finalTotal, nil
}
`

func writeFile(tb testing.TB, dir, name, content string) {
	tb.Helper()

	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		tb.Fatalf("mkdir for %s: %v", path, err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		tb.Fatalf("write %s: %v", path, err)
	}
}

func dirContext(t *testing.T, dir string) context.Context {
	t.Helper()

	return gofinding.WithWorkingDir(context.Background(), dir)
}

func TestProviderRegistersValidSpec(t *testing.T) {
	var spec *toolsdk.Spec

	for i := range toolsdk.All() {
		if toolsdk.All()[i].Name == toolName {
			spec = &toolsdk.All()[i]

			break
		}
	}

	if spec == nil {
		t.Fatalf("toolsdk registry has no %q spec; registered: %d specs", toolName, len(toolsdk.All()))
	}

	if spec.Description == "" {
		t.Error("spec Description must not be empty")
	}

	if spec.Detect == nil {
		t.Error("spec Detect must be set")
	}

	if spec.Detect != nil && spec.Detect.Name() != toolName {
		t.Errorf("Detect.Name() = %q, want %q", spec.Detect.Name(), toolName)
	}

	if len(spec.Trigger.Files) == 0 {
		t.Error("spec Trigger.Files must not be empty")
	}

	if len(spec.Inputs) == 0 {
		t.Error("spec Inputs must not be empty")
	}
}

func TestDetectFindsType1AndType2Clones(t *testing.T) {
	dir := t.TempDir()
	header := "package fixtures\n\nimport \"errors\"\n\n"

	writeFile(t, dir, "a.go", header+duplicatedFunction)
	writeFile(t, dir, "b.go", header+duplicatedFunction)
	writeFile(t, dir, "c.go", header+renamedFunction)

	findings, err := cloneDetector{}.Detect(dirContext(t, dir))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	if len(findings) < 3 {
		t.Fatalf("Detect returned %d findings, want >= 3 (one per occurrence): %v", len(findings), findings)
	}

	files := map[string]bool{}
	groupIDs := map[gofinding.GroupID]int{}

	for _, f := range findings {
		if f.ToolName != toolName {
			t.Errorf("finding ToolName = %q, want %q", f.ToolName, toolName)
		}

		if f.GroupID == "" {
			t.Error("finding GroupID must not be empty")
		}

		if f.Rule != gofinding.RuleName(finding.RuleCloneDetected) {
			t.Errorf("finding Rule = %q, want %q", f.Rule, finding.RuleCloneDetected)
		}

		if f.Snippet == "" {
			t.Error("finding Snippet must be populated (IncludeFragments)")
		}

		for key, value := range f.Metadata {
			if value == "" {
				t.Errorf("finding metadata %q is empty; unclassified keys must be dropped", key)
			}
		}

		files[filepath.Base(string(f.Position.File))] = true
		groupIDs[f.GroupID]++
	}

	for _, want := range []string{"a.go", "b.go", "c.go"} {
		if !files[want] {
			t.Errorf("no finding for %s; files seen: %v", want, files)
		}
	}
}

func TestDetectCleanRepoReturnsNoFindings(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "only.go", "package fixtures\n\nfunc unique() int { return 42 }\n")

	findings, err := cloneDetector{}.Detect(dirContext(t, dir))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("Detect returned %d findings on a clone-free repo, want 0", len(findings))
	}
}

func TestDetectOnEmptyWorkingDir(t *testing.T) {
	findings, err := cloneDetector{}.Detect(dirContext(t, t.TempDir()))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("Detect returned %d findings on an empty dir, want 0", len(findings))
	}
}

// cloneDetector must satisfy the richer v2 contract so gofinding.RunDetect
// picks up coverage evidence through its DetectorV2 type assertion (the
// compile-time smoke for the upstream examples/detectorv2 consumption shape).
var _ gofinding.DetectorV2 = cloneDetector{}

func TestDetectV2ReportsFilesScanned(t *testing.T) {
	dir := t.TempDir()
	header := "package fixtures\n\nimport \"errors\"\n\n"

	writeFile(t, dir, "a.go", header+duplicatedFunction)
	writeFile(t, dir, "b.go", header+duplicatedFunction)
	writeFile(t, dir, "clean.go", "package fixtures\n\nfunc unique() int { return 42 }\n")

	res, err := cloneDetector{}.DetectV2(dirContext(t, dir))
	if err != nil {
		t.Fatalf("DetectV2: %v", err)
	}

	if res.FilesScanned != 3 {
		t.Errorf("FilesScanned = %d, want 3 (crawl count incl. clean files)", res.FilesScanned)
	}

	if len(res.Findings) < 2 {
		t.Errorf("DetectV2 returned %d findings, want >= 2 (a.go/b.go occurrences)", len(res.Findings))
	}
}

func TestDetectV2MeasuresAHiddenWorkingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".hidden-checkout")
	header := "package fixtures\n\nimport \"errors\"\n\n"

	writeFile(t, dir, "a.go", header+duplicatedFunction)
	writeFile(t, dir, "b.go", header+renamedFunction)

	res, err := cloneDetector{}.DetectV2(dirContext(t, dir))
	if err != nil {
		t.Fatalf("DetectV2: %v", err)
	}

	if res.FilesScanned != 2 {
		t.Errorf("FilesScanned = %d, want 2 (the hidden working directory itself must be crawled)", res.FilesScanned)
	}

	if len(res.Findings) < 2 {
		t.Errorf("DetectV2 returned %d findings, want >= 2 (a.go/b.go occurrences)", len(res.Findings))
	}
}

// Detect and DetectV2 must agree on the findings for the same run (the
// DetectorV2 contract requires it: hosts may call either).
func TestDetectV2MatchesDetectFindings(t *testing.T) {
	dir := t.TempDir()
	header := "package fixtures\n\nimport \"errors\"\n\n"

	writeFile(t, dir, "a.go", header+duplicatedFunction)
	writeFile(t, dir, "b.go", header+renamedFunction)

	ctx := dirContext(t, dir)

	v1, err := cloneDetector{}.Detect(ctx)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	res, err := cloneDetector{}.DetectV2(ctx)
	if err != nil {
		t.Fatalf("DetectV2: %v", err)
	}

	if len(res.Findings) != len(v1) {
		t.Fatalf("DetectV2 returned %d findings, Detect returned %d; contracts disagree",
			len(res.Findings), len(v1))
	}

	for i := range v1 {
		if res.Findings[i].ID != v1[i].ID || res.Findings[i].GroupID != v1[i].GroupID {
			t.Errorf("finding %d diverges: v2 ID=%s/GroupID=%s, v1 ID=%s/GroupID=%s",
				i, res.Findings[i].ID, res.Findings[i].GroupID, v1[i].ID, v1[i].GroupID)
		}
	}
}

// A measured zero: an empty tree scans zero files and finds zero clones —
// distinct from the un-measured zero a v1 detector reports (FilesScanned
// unset because the crawl never ran).
func TestDetectV2EmptyTreeIsMeasuredZero(t *testing.T) {
	res, err := cloneDetector{}.DetectV2(dirContext(t, t.TempDir()))
	if err != nil {
		t.Fatalf("DetectV2 on empty tree: %v", err)
	}

	if res.FilesScanned != 0 || len(res.Findings) != 0 {
		t.Errorf("empty tree: FilesScanned=%d findings=%d, want 0/0", res.FilesScanned, len(res.Findings))
	}

	if len(res.SkippedModules) != 0 {
		t.Errorf("SkippedModules = %v, want empty (crawl descends nested modules by policy)",
			res.SkippedModules)
	}
}

func TestCollectSourceFilesExcludesDefaults(t *testing.T) {
	dir := t.TempDir()

	writeFile(t, dir, "real.go", "package fixtures\n")
	writeFile(t, dir, "real.templ", "package templates\n\ntempl page() {\n\t<div>ok</div>\n}\n")
	writeFile(t, dir, "vendor/lib.go", "package lib\n")
	writeFile(t, dir, "node_modules/pkg.go", "package pkg\n")
	writeFile(t, dir, "examples/demo.go", "package demo\n")
	writeFile(t, dir, ".git/config", "")
	writeFile(t, dir, "generated.go", "// Code generated by sqlc. DO NOT EDIT.\n\npackage db\n")
	writeFile(t, dir, "templ_page_templ.go", "// Code generated by templ. DO NOT EDIT.\n\npackage templates\n")
	writeFile(t, dir, "README.md", "# docs\n")

	files, err := collectSourceFiles(dir, nil)
	if err != nil {
		t.Fatalf("collectSourceFiles: %v", err)
	}

	want := []string{filepath.Join(dir, "real.go"), filepath.Join(dir, "real.templ")}

	if len(files) != len(want) {
		t.Fatalf("collectSourceFiles returned %v, want %v", files, want)
	}

	for i, path := range want {
		if files[i] != path {
			t.Errorf("files[%d] = %q, want %q", i, files[i], path)
		}
	}
}

func TestProviderVersionResolvesFromDeps(t *testing.T) {
	version := providerVersion()
	if version == "" {
		t.Error("providerVersion must not return empty")
	}
}

func TestCapAdvisorySeverities(t *testing.T) {
	tests := []struct {
		name         string
		in           gofinding.Severity
		want         gofinding.Severity
		wantTag      bool
		wantTagValue string
	}{
		{
			"error downgraded to warning",
			gofinding.SeverityError,
			gofinding.SeverityWarning,
			true,
			"original-severity-error",
		},
		{
			"critical downgraded to warning",
			gofinding.SeverityCritical,
			gofinding.SeverityWarning,
			true,
			"original-severity-critical",
		},
		{"warning untouched", gofinding.SeverityWarning, gofinding.SeverityWarning, false, ""},
		{"info untouched", gofinding.SeverityInfo, gofinding.SeverityInfo, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := []gofinding.Finding{
				gofinding.NewFinding(
					"rule",
					"art-dupl",
					"msg",
					tt.in,
					gofinding.Pos("a.go", 1, 1),
					gofinding.ConfidenceNone,
				),
			}

			capAdvisorySeverities(findings)

			if findings[0].Severity != tt.want {
				t.Errorf("Severity = %q, want %q", findings[0].Severity, tt.want)
			}

			gotTag := ""

			for _, tag := range findings[0].Tags {
				if string(tag) == tt.wantTagValue {
					gotTag = string(tag)
				}
			}

			if tt.wantTag && gotTag == "" {
				t.Errorf("Tags = %v, want %q present", findings[0].Tags, tt.wantTagValue)
			}

			if !tt.wantTag && len(findings[0].Tags) != 0 {
				t.Errorf("Tags = %v, want none for untouched severity", findings[0].Tags)
			}
		})
	}
}

// TestDetectFindingsNeverExceedWarningSeverity pins the interchange contract
// regardless of threshold tuning: the provider path must never emit error or
// critical severity, because interchange consumers gate on error-or-above
// over findings nothing can auto-fix (detector-only provider).
func TestDetectFindingsNeverExceedWarningSeverity(t *testing.T) {
	dir := t.TempDir()
	header := "package fixtures\n\nimport \"errors\"\n\n"

	writeFile(t, dir, "a.go", header+duplicatedFunction)
	writeFile(t, dir, "b.go", header+duplicatedFunction)
	writeFile(t, dir, "c.go", header+renamedFunction)
	writeFile(t, dir, "d.go", header+renamedFunction)

	findings, err := cloneDetector{}.Detect(dirContext(t, dir))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	if len(findings) == 0 {
		t.Fatal("Detect returned no findings; fixtures must contain clones")
	}

	for _, f := range findings {
		if f.Severity == gofinding.SeverityError || f.Severity == gofinding.SeverityCritical {
			t.Errorf(
				"finding %s carries gate-failing severity %q; SDK interchange must cap at warning",
				f.ID,
				f.Severity,
			)
		}
	}
}

func TestCollectSourceFiles_GitignorePattern(t *testing.T) {
	dir := t.TempDir()

	write := func(name, content string) {
		t.Helper()

		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	write(".gitignore", "ignored.go\n!keep.go\n")
	write("kept.go", "package a\n")
	write("ignored.go", "package a\n")
	write("keep.go", "package a\n")
	write("sub/nested.go", "package a\n")
	write("sub/.gitignore", "nested.go\n")
	write("sub/other.go", "package a\n")

	ignore := gitignore.LoadTree(dir, io.Discard)
	if ignore == nil {
		t.Fatal("expected a matcher for the fixture's .gitignore files")
	}

	files, err := collectSourceFiles(dir, ignore)
	if err != nil {
		t.Fatalf("collectSourceFiles: %v", err)
	}

	got := make(map[string]bool, len(files))
	for _, f := range files {
		rel, relErr := filepath.Rel(dir, f)
		if relErr != nil {
			t.Fatal(relErr)
		}

		got[filepath.ToSlash(rel)] = true
	}

	for _, want := range []string{"kept.go", "keep.go", "sub/other.go"} {
		if !got[want] {
			t.Errorf("expected %s in results (kept or negated), got %v", want, files)
		}
	}

	for _, banned := range []string{"ignored.go", "sub/nested.go"} {
		if got[banned] {
			t.Errorf("%s is gitignored but was collected", banned)
		}
	}
}

func TestCollectSourceFiles_NoGitignoreFallback(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if ignore := gitignore.LoadTree(dir, io.Discard); ignore != nil {
		t.Fatal("expected nil matcher when no .gitignore exists anywhere")
	}

	files, err := collectSourceFiles(dir, nil)
	if err != nil {
		t.Fatalf("collectSourceFiles: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("nil matcher must disable the gitignore layer, got %v", files)
	}
}

func TestCollectSourceFiles_HiddenRootIsAnalyzed(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".hidden-checkout")

	src := "package a\n"

	for _, name := range []string{"a.go", "sub/b.go", ".git/c.go"} {
		path := filepath.Join(dir, name)

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	files, err := collectSourceFiles(dir, nil)
	if err != nil {
		t.Fatalf("collectSourceFiles: %v", err)
	}

	if len(files) != 2 {
		t.Fatalf(
			"a root under a hidden directory must be analyzed (only hidden directories below it are skipped), got %v",
			files,
		)
	}
}

func TestProviderDetect_ConcurrentSameWorkingDir(t *testing.T) {
	dir := t.TempDir()

	src := "package a\n\nfunc Alpha(items []int) int {\n\ttotal := 0\n\tscaled := 0\n\toffset := 100\n\tflag := false\n\tfor _, item := range items {\n\t\ttotal += item\n\t\tscaled += item * 2\n\t}\n\tif total > offset {\n\t\tflag = true\n\t}\n\treturn total\n}\n"

	for _, name := range []string{"a1.go", "a2.go"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	const workers = 8

	results := make(chan []gofinding.Finding, workers)
	errs := make(chan error, workers)

	for range workers {
		go func() {
			ctx := gofinding.WithWorkingDir(context.Background(), dir)

			findings, err := cloneDetector{}.Detect(ctx)
			if err != nil {
				errs <- err

				return
			}

			results <- findings
		}()
	}

	var first []gofinding.Finding

	for range workers {
		select {
		case err := <-errs:
			t.Fatalf("concurrent Detect: %v", err)
		case findings := <-results:
			if first == nil {
				first = findings
			} else if len(findings) != len(first) {
				t.Fatalf("racy Detect: got %d findings, want %d", len(findings), len(first))
			}
		case <-time.After(30 * time.Second):
			t.Fatal("timeout waiting for concurrent Detect")
		}
	}

	if len(first) == 0 {
		t.Fatal("fixture clone not detected through Provider.Detect")
	}
}

func TestFindingsFromGroups_GroupIDStableAcrossRuns(t *testing.T) {
	dir := t.TempDir()

	src := "package b\n\nfunc Beta(items []int) int {\n\ttotal := 0\n\tscaled := 0\n\toffset := 100\n\tflag := false\n\tfor _, item := range items {\n\t\ttotal += item\n\t\tscaled += item * 2\n\t}\n\tif total > offset {\n\t\tflag = true\n\t}\n\treturn total\n}\n"

	for _, name := range []string{"b1.go", "b2.go"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	ctx := toolsdk.EnsureContext(gofinding.WithWorkingDir(context.Background(), dir))

	findingsA, err := cloneDetector{}.Detect(ctx)
	if err != nil {
		t.Fatalf("detect A: %v", err)
	}

	findingsB, err := cloneDetector{}.Detect(ctx)
	if err != nil {
		t.Fatalf("detect B: %v", err)
	}

	if len(findingsA) == 0 || len(findingsA) != len(findingsB) {
		t.Fatalf("unstable finding counts: %d vs %d", len(findingsA), len(findingsB))
	}

	for i := range findingsA {
		if findingsA[i].GroupID != findingsB[i].GroupID {
			t.Fatalf("GroupID not stable at %d: %q vs %q", i, findingsA[i].GroupID, findingsB[i].GroupID)
		}
	}
}

func TestStripEmptyMetadata_DropsFullClassificationKeySet(t *testing.T) {
	findings := []gofinding.Finding{{
		// A CLI-run finding carries EVERY metadata key; the SDK path
		// zero-values Classification, so after stripEmptyMetadata the
		// classification set must be GONE while interchange keys survive.
		GroupID: "abc",
		Metadata: map[string]string{
			finding.MetadataKeyGroupSize:            "4",
			finding.MetadataKeyGroupTokens:          "16",
			finding.MetadataKeyDetectionMethod:      "semantic",
			finding.MetadataKeyCloneType:            "type-2",
			finding.MetadataKeyCategory:             "block",
			finding.MetadataKeyPriority:             "high",
			finding.MetadataKeyActionability:        "actionable",
			finding.MetadataKeyNonActionablePattern: "",
		},
	}}

	for _, key := range []string{
		finding.MetadataKeyCloneType,
		finding.MetadataKeyCategory,
		finding.MetadataKeyPriority,
		finding.MetadataKeyActionability,
		finding.MetadataKeyNonActionablePattern,
		finding.MetadataKeyGenericsCandidate,
		finding.MetadataKeyGenericsHint,
	} {
		findings[0].Metadata[key] = "" // zero-valued = what the SDK path produces
	}

	stripEmptyMetadata(findings)

	for _, key := range []string{
		finding.MetadataKeyCloneType,
		finding.MetadataKeyCategory,
		finding.MetadataKeyPriority,
		finding.MetadataKeyActionability,
		finding.MetadataKeyNonActionablePattern,
		finding.MetadataKeyGenericsCandidate,
		finding.MetadataKeyGenericsHint,
	} {
		if _, ok := findings[0].Metadata[key]; ok {
			t.Errorf("classification key %q survived stripEmptyMetadata; BuildFlow would render a ghost column", key)
		}
	}

	for _, key := range []string{
		finding.MetadataKeyGroupSize,
		finding.MetadataKeyGroupTokens,
		finding.MetadataKeyDetectionMethod,
	} {
		if findings[0].Metadata[key] == "" {
			t.Errorf("interchange key %q must survive stripEmptyMetadata", key)
		}
	}
}

func TestCollectSourceFiles_GeneratedContentFiltered(t *testing.T) {
	dir := t.TempDir()

	write := func(name, content string) {
		t.Helper()

		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// gogenfilter content-only detection (v3.4.0+): generated files are
	// caught even with unexpected filenames; hand-written files never are.
	write("weird_name.go", "// Code generated by sqlc. DO NOT EDIT.\n\npackage db\n")
	write("hand_written.go", "package app\n\nfunc Run() {}\n")

	files, err := collectSourceFiles(dir, nil)
	if err != nil {
		t.Fatalf("collectSourceFiles: %v", err)
	}

	joined := strings.Join(files, ";")
	if strings.Contains(joined, "weird_name.go") {
		t.Errorf("content-generated file must be filtered, got %v", files)
	}

	if !strings.Contains(joined, "hand_written.go") {
		t.Errorf("hand-written file must survive, got %v", files)
	}
}

func TestLoadTree_SlashVariantsIgnored(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("skipme/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ignore := gitignore.LoadTree(dir, io.Discard)
	if ignore == nil {
		t.Fatal("expected matcher")
	}

	inside := filepath.Join(dir, "skipme", "a.go")

	if !ignore.IsIgnored(inside) {
		t.Errorf("native-separator path under dir-only pattern must be ignored: %s", inside)
	}

	forward := dir + "/skipme/a.go"

	if !ignore.IsIgnored(forward) {
		t.Errorf("forward-slash path under dir-only pattern must be ignored: %s", forward)
	}
}

func TestDetect_MultiModuleWorkspaceShape(t *testing.T) {
	dir := t.TempDir()

	write := func(rel, content string) {
		t.Helper()

		path := filepath.Join(dir, filepath.FromSlash(rel))

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Three modules plus workspace scaffolding.
	for _, mod := range []string{"mod-a", "mod-b", "mod-c"} {
		write(mod+"/go.mod", "module example.com/"+mod+"\n\ngo 1.27\n")
	}

	// Cross-module clone pair: identical 6-statement bodies in mod-a and
	// mod-b (function names differ — package-level API surface).

	cloneBody := "package %s\n\nfunc Process%s(items []int) int {\n\ttotal := 0\n\tscaled := 0\n\toffset := 100\n\tflag := false\n\tfor _, item := range items {\n\t\ttotal += item\n\t\tscaled += item * 2\n\t}\n\tif total > offset {\n\t\tflag = true\n\t}\n\treturn total\n}\n"

	write("mod-a/clone.go", fmt.Sprintf(cloneBody, "a", "A"))
	write("mod-b/clone.go", fmt.Sprintf(cloneBody, "b", "B"))
	// mod-c: a templ file (parsed structurally) and a unique Go file.
	write("mod-c/page.templ", "package c\n\ntempl page() {\n\t<div>unique</div>\n}\n")
	write("mod-c/unique.go", "package c\n\nfunc UniqueC() int { return 7 }\n")

	// Noise that must NOT reach detection: vendor copy of the clone,
	// generated file, dot-dir file.
	write("mod-a/vendor/example.com/mod-b/clone.go", fmt.Sprintf(cloneBody, "b", "B"))
	write("mod-b/gen.go", "// Code generated by sqlc. DO NOT EDIT.\n\npackage b\n")
	write(".hidden/skip.go", "package h\n")

	ctx := toolsdk.EnsureContext(gofinding.WithWorkingDir(context.Background(), dir))

	findings, err := cloneDetector{}.Detect(ctx)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}

	var crossModule bool

	for _, f := range findings {
		if strings.Contains(string(f.Position.File), "mod-a") {
			crossModule = true
		}

		for _, loc := range f.Related {
			if strings.Contains(string(loc.Position.File), "mod-b") {
				crossModule = true
			}
		}

		if strings.Contains(string(f.Position.File), "vendor/") ||
			strings.Contains(string(f.Position.File), ".hidden") ||
			strings.Contains(string(f.Position.File), "gen.go") {
			t.Errorf("finding reaches excluded file: %s", f.Position.File)
		}
	}

	if !crossModule {
		t.Fatalf("cross-module clone not detected; findings: %+v", findings)
	}
}

func TestDetectHonorsCanceledContext(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, dir, "a.go", "package a\n\n"+duplicatedFunction)
	writeFile(t, dir, "b.go", "package b\n\n"+renamedFunction)

	ctx, cancel := context.WithCancel(dirContext(t, dir))
	cancel()

	detector := cloneDetector{}

	findings, err := detector.Detect(ctx)
	if err == nil {
		t.Fatalf("Detect with canceled ctx must fail, got %d findings", len(findings))
	}

	if !strings.Contains(err.Error(), context.Canceled.Error()) {
		t.Errorf("error %v should wrap context.Canceled", err)
	}
}

func TestCollectSourceFilesNonexistentRoot(t *testing.T) {
	t.Parallel()

	files, err := collectSourceFiles(filepath.Join(t.TempDir(), "does-not-exist"), nil)
	if err == nil {
		t.Fatalf("collectSourceFiles on missing root must error, got files=%v", files)
	}

	if !strings.Contains(err.Error(), "walk") {
		t.Errorf("error should name the walk phase, got: %v", err)
	}
}

// TestCollectSourceFilesVanishedFileSkipped pins the nilerr path: a .go entry
// that cannot be read by the generated-code filter (here: a dangling symlink)
// is skipped without failing the crawl.
func TestCollectSourceFilesVanishedFileSkipped(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, dir, "keep.go", "package keep\n\nfunc kept() {}\n")

	dangling := filepath.Join(dir, "ghost.go")
	if err := os.Symlink(filepath.Join(dir, "gone-away.go"), dangling); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	files, err := collectSourceFiles(dir, nil)
	if err != nil {
		t.Fatalf("vanished file must not fail the crawl: %v", err)
	}

	for _, f := range files {
		if strings.HasSuffix(f, "ghost.go") {
			t.Errorf("dangling file should be skipped, got %v", files)
		}
	}

	if len(files) != 1 {
		t.Errorf("expected only keep.go, got %v", files)
	}
}

// TestCollectSourceFilesWalkErrorPolicy pins the deliberate strictness: an
// unreadable directory FAILS the whole crawl (wrapped error), unlike a
// vanished FILE which is skipped. The provider is a pipeline detector — a
// partially-crawled tree would silently under-report, so strictness wins over
// the CLI's tolerance. If this test ever needs to flip to tolerance, change
// the walk callback's `if err != nil { return err }` and this comment.
func TestCollectSourceFilesWalkErrorPolicy(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced on Windows; walk-error policy covered on unix")
	}

	if os.Geteuid() == 0 {
		t.Skip("permission bits do not stop root")
	}

	dir := t.TempDir()
	writeFile(t, dir, "sealed/inner.go", "package inner\n\nfunc sealed() {}\n")

	sealedDir := filepath.Join(dir, "sealed")
	if err := os.Chmod(sealedDir, 0o000); err != nil {
		t.Fatalf("chmod sealed dir: %v", err)
	}

	t.Cleanup(func() {
		if chmodErr := os.Chmod(sealedDir, 0o755); chmodErr != nil {
			t.Logf("restore sealed dir perms: %v", chmodErr)
		}
	})

	files, err := collectSourceFiles(dir, nil)
	if err == nil {
		t.Fatalf("unreadable directory must fail the crawl (strict policy), got files=%v", files)
	}

	if !strings.Contains(err.Error(), "walk") {
		t.Errorf("error should name the walk phase, got: %v", err)
	}
}

// sortFindingsForTest orders findings deterministically (file, start line) so
// equivalence and golden comparisons are independent of the SDK's group
// emission order (parallel search makes output order unspecified).
func sortFindingsForTest(findings []gofinding.Finding) {
	slices.SortStableFunc(findings, func(a, b gofinding.Finding) int {
		if c := strings.Compare(string(a.Position.File), string(b.Position.File)); c != 0 {
			return c
		}

		return cmp.Compare(a.Position.Line, b.Position.Line)
	})
}

// TestDetectEquivalenceWithSharedAdapter pins the composition contract:
// Detect(ctx) must equal "SDK groups → toProcessedGroup → finding.ToFindings
// → capAdvisorySeverities → stripEmptyMetadata" for the same tree. Any drift
// in the provider's mapping layer breaks this instead of silently producing
// different pipelines for the CLI and the BuildFlow lane.
func TestDetectEquivalenceWithSharedAdapter(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, dir, "alpha.go", "package alpha\n\n"+duplicatedFunction)
	writeFile(t, dir, "beta.go", "package beta\n\n"+renamedFunction)

	detector := cloneDetector{}

	providerFindings, err := detector.Detect(dirContext(t, dir))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	if len(providerFindings) == 0 {
		t.Fatal("fixture must produce findings")
	}

	sdkDetector, err := artdupl.NewDetector(providerOptions())
	if err != nil {
		t.Fatalf("NewDetector: %v", err)
	}

	defer func() { _ = sdkDetector.Close() }()

	files, err := collectSourceFiles(dir, nil)
	if err != nil {
		t.Fatalf("collectSourceFiles: %v", err)
	}

	result, err := sdkDetector.FindClones(dirContext(t, dir), files)
	if err != nil {
		t.Fatalf("FindClones: %v", err)
	}

	expected := make([]gofinding.Finding, 0, len(result.CloneGroups))
	for _, group := range result.CloneGroups {
		expected = append(expected, finding.ToFindings(toProcessedGroup(group), finding.Options{
			Version:         providerVersion(),
			Threshold:       artdupl.DefaultThreshold,
			DetectionMethod: semanticMode,
		})...)
	}

	capAdvisorySeverities(expected)
	stripEmptyMetadata(expected)
	expected = gofinding.Relativize(expected, dir)

	sortFindingsForTest(providerFindings)
	sortFindingsForTest(expected)

	if len(providerFindings) != len(expected) {
		t.Fatalf("finding count drift: provider=%d adapter=%d", len(providerFindings), len(expected))
	}

	for i := range expected {
		if !reflect.DeepEqual(providerFindings[i], expected[i]) {
			t.Errorf("finding[%d] drift:\n provider=%+v\n adapter =%+v", i, providerFindings[i], expected[i])
		}
	}
}

// TestProviderFindingsGolden pins the provider's full finding shape for a
// fixed fixture: positions, snippets, severity caps, tags, and the ABSENCE of
// classification metadata (ADR-0025). Classification leaks or severity-cap
// regressions break this golden instead of shipping to BuildFlow.
func TestProviderFindingsGolden(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("golden pins POSIX-normalized path shapes; classification drift covered on unix lanes")
	}

	dir := t.TempDir()
	writeFile(t, dir, "one.go", "package one\n\n"+duplicatedFunction)
	writeFile(t, dir, "two.go", "package two\n\n"+renamedFunction)

	findings, err := (cloneDetector{}).Detect(dirContext(t, dir))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	for i := range findings {
		findings[i].ID = gofinding.ID(fmt.Sprintf("finding-%02d", i+1))
		findings[i].Metadata["version"] = "golden"
	}

	sortFindingsForTest(findings)

	data, err := jsonutil.MarshalIndent(findings, "", "  ")
	if err != nil {
		t.Fatalf("marshal findings: %v", err)
	}

	// t.TempDir() paths are machine-specific; normalize them so the golden
	// is byte-stable on every machine and in CI.
	data = bytes.ReplaceAll(data, []byte(dir), []byte("<fixture>"))

	testutil.RequireGolden(t, data)
}

func BenchmarkCollectSourceFiles(b *testing.B) {
	dir := b.TempDir()

	for i := range 20 {
		sub := filepath.Join(dir, fmt.Sprintf("pkg%02d", i))
		for j := range 10 {
			writeFile(b, sub, fmt.Sprintf("file%02d.go", j), "package p\n\n"+duplicatedFunction)
		}
	}

	ignore := gitignore.LoadTree(dir, io.Discard)

	b.ResetTimer()

	for range b.N {
		files, loopErr := collectSourceFiles(dir, ignore)
		if loopErr != nil {
			b.Fatalf("collectSourceFiles: %v", loopErr)
		}

		_ = files
	}
}

// TestProviderVersionFromBuildInfo pins the version-resolution rules through
// the build-info seam: release self-builds report their own version,
// dependency builds (BuildFlow's consumption mode) read the dependency table,
// and everything else falls back to the dev placeholder.
func TestProviderVersionFromBuildInfo(t *testing.T) {
	t.Parallel()

	release := &debug.BuildInfo{
		Main: debug.Module{Path: modulePath, Version: "v0.8.0"},
	}
	if got := providerVersionFrom(release); got != "v0.8.0" {
		t.Errorf("release self-build version = %q, want v0.8.0", got)
	}

	dependency := &debug.BuildInfo{
		Main: debug.Module{Path: "github.com/LarsArtmann/BuildFlow", Version: "v1.0.0"},
		Deps: []*debug.Module{
			{Path: "github.com/larsartmann/go-finding", Version: "v1.13.0"},
			{Path: modulePath, Version: "v0.7.2"},
		},
	}
	if got := providerVersionFrom(dependency); got != "v0.7.2" {
		t.Errorf("dependency version = %q, want v0.7.2", got)
	}

	devel := &debug.BuildInfo{
		Main: debug.Module{Path: modulePath, Version: "(devel)"},
		Deps: []*debug.Module{{Path: modulePath, Version: "v0.7.2"}},
	}
	if got := providerVersionFrom(devel); got != "v0.7.2" {
		t.Errorf("devel self-build with dep entry = %q, want v0.7.2 (dep table wins)", got)
	}

	consumer := &debug.BuildInfo{
		Main: debug.Module{Path: "github.com/LarsArtmann/BuildFlow", Version: "v1.0.0"},
	}
	if got := providerVersionFrom(consumer); got != versionFallback {
		t.Errorf("consumer without art-dupl dep = %q, want %q", got, versionFallback)
	}
}

// BenchmarkDetectWorkspaceScale measures a full provider Detect (crawl +
// suffix-tree detection + finding conversion) against a real multi-module
// workspace, at BuildFlow-workspace scale (33 Go modules):
//
//	ARTDUPL_WORKSPACE_DIR=$HOME/projects/BuildFlow \
//	  go test -bench BenchmarkDetectWorkspaceScale -benchtime 1x -benchmem ./pkg/provider/
//
// Skipped without ARTDUPL_WORKSPACE_DIR so the default suite stays hermetic.
// The numbers feed the Spec.Timeout decision (TODO D1): if Detect stays in the
// seconds range and honors ctx cancellation, consumers can bound it with a
// context deadline and no Spec-level timeout field is needed.
func BenchmarkDetectWorkspaceScale(b *testing.B) {
	dir := os.Getenv("ARTDUPL_WORKSPACE_DIR")
	if dir == "" {
		b.Skip("set ARTDUPL_WORKSPACE_DIR to a workspace root (e.g. BuildFlow's 33-module tree)")
	}

	detector := cloneDetector{}

	b.ResetTimer()

	for range b.N {
		ctx := gofinding.WithWorkingDir(toolsdk.EnsureContext(context.Background()), dir)

		findings, err := detector.Detect(ctx)
		if err != nil {
			b.Fatalf("Detect: %v", err)
		}

		b.SetBytes(int64(len(findings)))
	}
}

// TestDetectThresholdOption exercises the declared "threshold" knob end to
// end: unset = default 5 (both small and large clones reported), raised = the
// small clone group disappears while the large one survives, wrong kind = a
// loud Spec.ValidateOptions error (consumer config typo), and out-of-range =
// the SDK's domain sentinel.
func TestDetectThresholdOption(t *testing.T) {
	t.Parallel()

	small := strings.Repeat("_ = 1\n", 8)
	large := strings.Repeat("_ = 2\n", 30)
	header := "package fixtures\n\nfunc f() {\n"

	dir := t.TempDir()
	writeFile(t, dir, "a.go", header+small+"}\n")
	writeFile(t, dir, "b.go", header+small+"}\n")
	writeFile(t, dir, "c.go", header+large+"}\n")
	writeFile(t, dir, "d.go", header+large+"}\n")

	count := func(t *testing.T, values toolsdk.OptionValues) int {
		t.Helper()

		ctx := dirContext(t, dir)

		if values != nil {
			if err := Provider.ValidateOptions(values); err != nil {
				t.Fatalf("ValidateOptions: %v", err)
			}

			ctx = toolsdk.WithOptions(ctx, values)
		}

		findings, err := cloneDetector{}.Detect(ctx)
		if err != nil {
			t.Fatalf("Detect: %v", err)
		}

		return len(findings)
	}

	defaultFindings := count(t, nil)
	if defaultFindings < 4 {
		t.Fatalf("default threshold: %d findings, want >= 4 (two groups x two occurrences)", defaultFindings)
	}

	raised := count(t, toolsdk.OptionValues{providerOptionThreshold: 20})
	if raised != 2 {
		t.Fatalf("threshold=20: %d findings, want 2 (only the 30-statement group survives)", raised)
	}

	if err := Provider.ValidateOptions(toolsdk.OptionValues{"threashold": 20}); err == nil {
		t.Fatal("typo'd option name must fail ValidateOptions")
	}

	badDir := t.TempDir()
	writeFile(t, badDir, "a.go", header+small+"}\n")
	writeFile(t, badDir, "b.go", header+small+"}\n")
	badCtx := toolsdk.WithOptions(dirContext(t, badDir), toolsdk.OptionValues{providerOptionThreshold: 0})

	detector := cloneDetector{}
	if _, err := detector.Detect(badCtx); !errors.Is(err, artdupl.ErrInvalidThreshold) {
		t.Fatalf("threshold=0 error = %v, want ErrInvalidThreshold", err)
	}

	tooLargeCtx := toolsdk.WithOptions(dirContext(t, badDir), toolsdk.OptionValues{providerOptionThreshold: 1001})
	if _, err := detector.Detect(tooLargeCtx); !errors.Is(err, artdupl.ErrThresholdTooLarge) {
		t.Fatalf("threshold=1001 error = %v, want ErrThresholdTooLarge", err)
	}
}

// A wrong-kind option value that bypassed Spec.ValidateOptions (the only way
// to get one into the context) fails Detect loudly with the fleet's
// ErrOptionKindMismatch via the typed accessors — the old hand-rolled reads
// silently treated it as unset.
func TestDetectWrongKindOptionBypassFailsLoudly(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, dir, "a.go", "package fixtures\n\nfunc f() {}\n")

	detector := cloneDetector{}

	badThreshold := toolsdk.WithOptions(dirContext(t, dir), toolsdk.OptionValues{providerOptionThreshold: "5"})
	if _, err := detector.Detect(badThreshold); !errors.Is(err, toolsdk.ErrOptionKindMismatch) {
		t.Fatalf("threshold wrong-kind error = %v, want ErrOptionKindMismatch", err)
	}

	badEmit := toolsdk.WithOptions(dirContext(t, dir), toolsdk.OptionValues{providerOptionEmitSuppressedAccepted: 1})
	if _, err := detector.Detect(badEmit); !errors.Is(err, toolsdk.ErrOptionKindMismatch) {
		t.Fatalf("emit-suppressed-accepted wrong-kind error = %v, want ErrOptionKindMismatch", err)
	}
}

// TestDetectEmitSuppressedAcceptedOption exercises the declared
// "emit-suppressed-accepted" knob end to end: a clone group covered by an
// in-source //art-dupl:accept directive is emitted with in-source
// suppression annotations when the option is on (every finding of the group
// — acceptance is per group, not per occurrence), while the default (off)
// output carries no suppressions at all, byte-identical to the pre-flag
// behavior. Wrong-kind values fail the Spec's option validation loudly.
func TestDetectEmitSuppressedAcceptedOption(t *testing.T) {
	t.Parallel()

	header := "package fixtures\n\n"

	dir := t.TempDir()
	writeFile(t, dir, "a.go", header+"// art-dupl:accept reviewed duplication\n"+duplicatedFunction)
	writeFile(t, dir, "b.go", header+duplicatedFunction)

	detect := func(t *testing.T, values toolsdk.OptionValues) []gofinding.Finding {
		t.Helper()

		ctx := dirContext(t, dir)

		if values != nil {
			if err := Provider.ValidateOptions(values); err != nil {
				t.Fatalf("ValidateOptions: %v", err)
			}

			ctx = toolsdk.WithOptions(ctx, values)
		}

		findings, err := cloneDetector{}.Detect(ctx)
		if err != nil {
			t.Fatalf("Detect: %v", err)
		}

		return findings
	}

	if err := Provider.ValidateOptions(toolsdk.OptionValues{providerOptionEmitSuppressedAccepted: true}); err != nil {
		t.Fatalf("ValidateOptions(bool): %v", err)
	}

	if err := Provider.ValidateOptions(toolsdk.OptionValues{providerOptionEmitSuppressedAccepted: "yes"}); err == nil {
		t.Fatal("wrong-kind value must fail ValidateOptions")
	}

	defaultFindings := detect(t, nil)
	if len(defaultFindings) < 2 {
		t.Fatalf("default: %d findings, want >= 2 (one per occurrence)", len(defaultFindings))
	}

	for _, f := range defaultFindings {
		if f.Suppression != nil {
			t.Errorf("default run: finding %q carries suppression %q; the option must not change default output",
				f.ID, f.Suppression.Kind)
		}
	}

	emit := detect(t, toolsdk.OptionValues{providerOptionEmitSuppressedAccepted: true})
	if len(emit) != len(defaultFindings) {
		t.Fatalf("emit run: %d findings, want %d (same groups, now annotated)", len(emit), len(defaultFindings))
	}

	for _, f := range emit {
		if f.Suppression == nil {
			t.Errorf("emit run: finding %q is not suppressed; the directive accepts the whole group", f.ID)

			continue
		}

		if f.Suppression.Kind != gofinding.SuppressionInSource {
			t.Errorf("finding %q Suppression.Kind = %q, want %q",
				f.ID, f.Suppression.Kind, gofinding.SuppressionInSource)
		}

		if f.Suppression.Rule != gofinding.RuleName(finding.RuleCloneDetected) {
			t.Errorf("finding %q Suppression.Rule = %q, want %q",
				f.ID, f.Suppression.Rule, finding.RuleCloneDetected)
		}
	}
}
