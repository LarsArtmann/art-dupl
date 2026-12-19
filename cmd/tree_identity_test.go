package cmd

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/baseline"
	"github.com/LarsArtmann/art-dupl/internal/testutil"
	"github.com/LarsArtmann/art-dupl/printer"
)

const pinnedVersion = "1.0.0"

func gitInTest(t *testing.T, dir string, args ...string) string {
	t.Helper()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH; this test needs a real git")
	}

	out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, out)
	}

	return strings.TrimSpace(string(out))
}

func initGitRepo(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	gitInTest(t, dir, "init", "-q")

	if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), []byte("v1\n"), 0o600); err != nil {
		t.Fatalf("write tracked file: %v", err)
	}

	gitInTest(t, dir, "add", "tracked.txt")
	gitInTest(t, dir,
		"-c", "user.name=x", "-c", "user.email=x@x", "-c", "commit.gpgsign=false",
		"commit", "-q", "--allow-empty", "-m", "init",
	)

	return dir
}

func TestScanTreeIdentity(t *testing.T) {
	t.Run("clean repository", func(t *testing.T) {
		dir := initGitRepo(t)

		got := scanTreeIdentity(t.Context(), dir)

		want := treeIdentity{rev: gitInTest(t, dir, "rev-parse", "--short", "HEAD")}
		if got != want {
			t.Errorf("scanTreeIdentity(clean) = %+v, want %+v", got, want)
		}

		if got.String() != want.rev {
			t.Errorf("clean tree renders as %q, want %q", got.String(), want.rev)
		}
	})

	t.Run("dirty repository", func(t *testing.T) {
		dir := initGitRepo(t)

		if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), []byte("v2\n"), 0o600); err != nil {
			t.Fatalf("modify tracked file: %v", err)
		}

		got := scanTreeIdentity(t.Context(), dir)

		want := treeIdentity{rev: gitInTest(t, dir, "rev-parse", "--short", "HEAD"), dirty: true}
		if got != want {
			t.Errorf("scanTreeIdentity(dirty) = %+v, want %+v", got, want)
		}

		if got.String() != want.rev+" dirty" {
			t.Errorf("dirty tree renders as %q, want %q", got.String(), want.rev+" dirty")
		}
	})

	t.Run("file inside a repository", func(t *testing.T) {
		dir := initGitRepo(t)

		got := scanTreeIdentity(t.Context(), filepath.Join(dir, "tracked.txt"))

		want := treeIdentity{rev: gitInTest(t, dir, "rev-parse", "--short", "HEAD")}
		if got != want {
			t.Errorf("scanTreeIdentity(file) = %+v, want %+v", got, want)
		}
	})

	t.Run("repository without commits", func(t *testing.T) {
		dir := t.TempDir()
		gitInTest(t, dir, "init", "-q")

		if got := scanTreeIdentity(t.Context(), dir); got != (treeIdentity{}) {
			t.Errorf("scanTreeIdentity(no commits) = %+v, want the empty identity", got)
		}
	})

	t.Run("outside git", func(t *testing.T) {
		dir := t.TempDir()

		if _, err := exec.CommandContext(t.Context(), "git", "-C", dir, "rev-parse", "--short", "HEAD").Output(); err == nil {
			t.Skip("TMPDIR lives inside a git repository; the outside-git case cannot be built here")
		}

		if got := scanTreeIdentity(t.Context(), dir); got != (treeIdentity{}) {
			t.Errorf("scanTreeIdentity(outside git) = %+v, want the empty identity", got)
		}
	})

	t.Run("git missing", func(t *testing.T) {
		dir := initGitRepo(t)

		t.Setenv("PATH", "")

		if got := scanTreeIdentity(t.Context(), dir); got != (treeIdentity{}) {
			t.Errorf("scanTreeIdentity(git missing) = %+v, want the empty identity", got)
		}
	})
}

func TestTreeIdentityString(t *testing.T) {
	tests := []struct {
		name     string
		identity treeIdentity
		want     string
	}{
		{name: "unknown", identity: treeIdentity{}, want: ""},
		{name: "clean", identity: treeIdentity{rev: "abc1234"}, want: "abc1234"},
		{name: "dirty", identity: treeIdentity{rev: "abc1234", dirty: true}, want: "abc1234 dirty"},
		{name: "dirty without a revision", identity: treeIdentity{dirty: true}, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.identity.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCrawlRoot(t *testing.T) {
	tests := []struct {
		name  string
		paths []string
		want  string
	}{
		{name: "no paths", paths: nil, want: "."},
		{name: "no paths, empty slice", paths: []string{}, want: "."},
		{name: "first path wins", paths: []string{"a", "b"}, want: "a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crawlRoot(tt.paths); got != tt.want {
				t.Errorf("crawlRoot(%v) = %q, want %q", tt.paths, got, tt.want)
			}
		})
	}
}

// stubTreeIdentity pins the tree identity every run of this test reports and
// restores the real lookup afterwards, so no test depends on the HEAD sha.
func stubTreeIdentity(t *testing.T, identity treeIdentity) {
	t.Helper()

	original := lookupTreeIdentity
	t.Cleanup(func() {
		lookupTreeIdentity = original
	})

	lookupTreeIdentity = func(context.Context, string) treeIdentity {
		return identity
	}
}

func pinVersion(t *testing.T) {
	t.Helper()

	saveVersionGlobals(t)
	Version = pinnedVersion
	Commit = "unknown"
}

func newCloneFixture(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)
	writeCheckFixture(t, dir, "b.go", checkFixtureFamilyB)

	return dir
}

func readReport(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(content)
}

func decodeJSONReport(t *testing.T, document string) printer.JSONOutput {
	t.Helper()

	var doc printer.JSONOutput

	if err := json.Unmarshal([]byte(document), &doc); err != nil {
		t.Fatalf("not a JSON report: %v\n%s", err, document)
	}

	return doc
}

func TestRunFooterNamesScannedTree(t *testing.T) {
	stubTreeIdentity(t, treeIdentity{rev: "abc1234"})
	pinVersion(t)

	output, err := executeTestCommand(t, []string{
		binaryName, "-t", "3", "--no-actionability", newCloneFixture(t),
	})
	if err != nil {
		t.Fatalf("run failed: %v\nOutput: %s", err, output)
	}

	testutil.AssertStringContains(
		t,
		string(output),
		"\nFound total 1 clone groups. [art-dupl "+pinnedVersion+", tree abc1234]\n",
		"the footer must name the scanned tree after the version",
	)
}

func TestRunFooterNamesTheRealGitTree(t *testing.T) {
	pinVersion(t)

	repo := initGitRepo(t)
	writeCheckFixture(t, repo, "a.go", checkFixtureFamilyA)
	writeCheckFixture(t, repo, "b.go", checkFixtureFamilyB)
	gitInTest(t, repo, "add", "a.go", "b.go")
	gitInTest(t, repo,
		"-c", "user.name=x", "-c", "user.email=x@x", "-c", "commit.gpgsign=false",
		"commit", "-q", "-m", "fixture",
	)

	output, err := executeTestCommand(t, []string{
		binaryName, "-t", "3", "--no-actionability", repo,
	})
	if err != nil {
		t.Fatalf("run failed: %v\nOutput: %s", err, output)
	}

	rev := gitInTest(t, repo, "rev-parse", "--short", "HEAD")

	testutil.AssertStringContains(
		t,
		string(output),
		"\nFound total 1 clone groups. [art-dupl "+pinnedVersion+", tree "+rev+"]\n",
		"a run inside a repository must name its HEAD revision",
	)
}

func TestRunOutsideGitIsUnchanged(t *testing.T) {
	stubTreeIdentity(t, treeIdentity{})
	pinVersion(t)

	fixture := newCloneFixture(t)

	output, err := executeTestCommand(t, []string{
		binaryName, "-t", "3", "--no-actionability", fixture,
	})
	if err != nil {
		t.Fatalf("run failed: %v\nOutput: %s", err, output)
	}

	testutil.AssertStringContains(
		t,
		string(output),
		"\nFound total 1 clone groups. [art-dupl "+pinnedVersion+"]\n",
		"the footer must stay version-only outside git",
	)
	testutil.AssertStringNotContains(t, string(output), ", tree ", "no tree must leave the text output unchanged")

	jsonStdout, _, err := runJSONOutCommand(t, []string{"--json", "-t", "3", "--no-actionability", fixture})
	if err != nil {
		t.Fatalf("--json run failed: %v", err)
	}

	testutil.AssertStringNotContains(t, string(jsonStdout), `"tree":`, "no tree must keep the JSON document unchanged")

	report := filepath.Join(t.TempDir(), "report.html")
	if _, _, err := runJSONOutCommand(t, []string{
		"--html", "--html-out", report, "-t", "3", "--no-actionability", fixture,
	}); err != nil {
		t.Fatalf("--html run failed: %v", err)
	}

	testutil.AssertStringNotContains(t, readReport(t, report), "🌳 tree", "no tree must keep the HTML report unchanged")
}

func TestRunReportsCarryScannedTree(t *testing.T) {
	stubTreeIdentity(t, treeIdentity{rev: "abc1234", dirty: true})

	fixture := newCloneFixture(t)

	t.Run("json document", func(t *testing.T) {
		stdout, _, err := runJSONOutCommand(t, []string{"--json", "-t", "3", "--no-actionability", fixture})
		if err != nil {
			t.Fatalf("--json run failed: %v", err)
		}

		testutil.AssertStringContains(t, string(stdout), `"tree": "abc1234 dirty"`, "the JSON metadata must name the tree")

		if got := decodeJSONReport(t, string(stdout)).Tree; got != "abc1234 dirty" {
			t.Errorf("Tree = %q, want %q", got, "abc1234 dirty")
		}
	})

	t.Run("json sidecar", func(t *testing.T) {
		sidecar := filepath.Join(t.TempDir(), "sidecar.json")
		if _, _, err := runJSONOutCommand(t, []string{
			"--json-out", sidecar, "-t", "3", "--no-actionability", fixture,
		}); err != nil {
			t.Fatalf("--json-out run failed: %v", err)
		}

		if got := decodeJSONReport(t, readReport(t, sidecar)).Tree; got != "abc1234 dirty" {
			t.Errorf("sidecar Tree = %q, want %q", got, "abc1234 dirty")
		}
	})

	t.Run("html report", func(t *testing.T) {
		report := filepath.Join(t.TempDir(), "report.html")
		if _, _, err := runJSONOutCommand(t, []string{
			"--html", "--html-out", report, "-t", "3", "--no-actionability", fixture,
		}); err != nil {
			t.Fatalf("--html run failed: %v", err)
		}

		testutil.AssertStringContains(t, readReport(t, report), "🌳 tree abc1234 dirty", "the HTML metadata must name the tree")
	})

	t.Run("all modes", func(t *testing.T) {
		outputDir := filepath.Join(t.TempDir(), "reports")
		if _, _, err := runJSONOutCommand(t, []string{
			"--all", "--output-dir", outputDir, "-t", "3", fixture,
		}); err != nil {
			t.Fatalf("--all run failed: %v", err)
		}

		testutil.AssertStringContains(
			t,
			readReport(t, filepath.Join(outputDir, "report.text")),
			", tree abc1234 dirty]",
			"the --all text report must name the tree",
		)

		if got := decodeJSONReport(t, readReport(t, filepath.Join(outputDir, "report.json"))).Tree; got != "abc1234 dirty" {
			t.Errorf("--all report.json Tree = %q, want %q", got, "abc1234 dirty")
		}

		testutil.AssertStringContains(
			t,
			readReport(t, filepath.Join(outputDir, "report.html")),
			"🌳 tree abc1234 dirty",
			"the --all HTML report must name the tree",
		)
	})
}

func TestCheckReportsCarryScannedTree(t *testing.T) {
	stubTreeIdentity(t, treeIdentity{rev: "abc1234"})
	pinVersion(t)

	dir, baselinePath := recordTwoFamilyBaseline(t)

	output, err := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", baselinePath, "-t", "3", "--no-actionability", dir,
	})
	if err != nil {
		t.Fatalf("check failed: %v\nOutput: %s", err, output)
	}

	testutil.AssertStringContains(
		t,
		string(output),
		"Found total 1 clone groups (1 in baseline, 0 new). [art-dupl "+pinnedVersion+", tree abc1234]",
		"the check summary must name the scanned tree",
	)

	doc, err := runCheckJSON(t, []string{
		binaryName, "check", "--baseline-path", baselinePath, "--json", "-t", "3", "--no-actionability", dir,
	})
	if err != nil {
		t.Fatalf("check --json failed: %v", err)
	}

	if doc.Tree != "abc1234" {
		t.Errorf("check --json Tree = %q, want %q", doc.Tree, "abc1234")
	}
}

func TestBaselineRecordsScannedTree(t *testing.T) {
	stubTreeIdentity(t, treeIdentity{rev: "abc1234", dirty: true})

	path := recordCheckBaseline(t, newCloneFixture(t))

	loaded, err := baseline.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := baseline.TreeIdentity{Rev: "abc1234", Dirty: true}
	if loaded.Tree != want {
		t.Errorf("recorded Tree = %+v, want %+v", loaded.Tree, want)
	}
}

func TestBaselineOutsideGitIsUnchanged(t *testing.T) {
	stubTreeIdentity(t, treeIdentity{})

	path := recordCheckBaseline(t, newCloneFixture(t))

	testutil.AssertStringNotContains(t, readReport(t, path), `"tree":`, "no tree must keep the baseline file unchanged")

	loaded, err := baseline.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if loaded.Tree != (baseline.TreeIdentity{}) {
		t.Errorf("recorded Tree = %+v, want the zero identity", loaded.Tree)
	}
}
