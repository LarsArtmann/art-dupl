package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/internal/testutil"
	"github.com/LarsArtmann/art-dupl/printer"
)

// checkFixtureFamilyA/B are two functions with an identical body (one clone
// group), differing only in names so semantic mode reports a Type-2 clone.
const checkFixtureFamilyA = `package dup

func alpha(x int) int {
	a := x + 1
	b := a * 2
	c := b - 3
	d := c + 4
	e := d * 5
	f := e - 6
	return f
}
`

const checkFixtureFamilyB = `package dup

func beta(y int) int {
	a := y + 1
	b := a * 2
	c := b - 3
	d := c + 4
	e := d * 5
	f := e - 6
	return f
}
`

// checkFixtureFamilyC/D are a SECOND, structurally different clone family used
// to introduce a genuinely new group after a baseline was recorded.
const checkFixtureFamilyC = `package dup

func gamma(z int) int {
	p := z * 2
	q := p + 7
	r := q / 2
	s := r - 9
	t := s * 3
	u := t + 11
	return u
}
`

const checkFixtureFamilyD = `package dup

func delta(w int) int {
	p := w * 2
	q := p + 7
	r := q / 2
	s := r - 9
	t := s * 3
	u := t + 11
	return u
}
`

func writeCheckFixture(t *testing.T, dir, name, content string) {
	t.Helper()

	err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600)
	if err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

// recordCheckBaseline writes the baseline for the fixture directory and
// returns its path.
func recordCheckBaseline(t *testing.T, dir string, extraArgs ...string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "baseline.json")
	args := append([]string{binaryName, "baseline", "--baseline-path", path, "-t", "3", "--no-actionability"}, extraArgs...)
	args = append(args, dir)

	output, err := executeTestCommand(t, args)
	if err != nil {
		t.Fatalf("baseline failed: %v\nOutput: %s", err, output)
	}

	return path
}

// recordTwoFamilyBaseline writes the standard two-family fixture pair
// ("a.go"/familyA + "b.go"/familyB) into a fresh temp dir, records a baseline
// over it, and returns the fixture dir and the baseline path.
func recordTwoFamilyBaseline(t *testing.T) (string, string) {
	t.Helper()

	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)
	writeCheckFixture(t, dir, "b.go", checkFixtureFamilyB)

	baselinePath := recordCheckBaseline(t, dir)

	return dir, baselinePath
}

// TestCheckSummarySplitsBaselineFromNew (issue #12): the summary line must
// report how many detected groups the baseline already accepts and how many
// are new, instead of a single count that conflates the two populations.
func TestCheckSummarySplitsBaselineFromNew(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	output, err := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", baselinePath,
		"-t", "3", "--no-actionability", dir,
	})
	if err != nil {
		t.Fatalf("check with unchanged tree failed: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "clone groups (1 in baseline, 0 new)") {
		t.Errorf("expected baseline split '(1 in baseline, 0 new)', got:\n%s", output)
	}

	// Introduce a second clone family: the split must name it as new while
	// still counting the absorbed group.
	writeCheckFixture(t, dir, "c.go", checkFixtureFamilyC)
	writeCheckFixture(t, dir, "d.go", checkFixtureFamilyD)

	output, err = executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", baselinePath,
		"-t", "3", "--no-actionability", dir,
	})
	if err == nil {
		t.Fatalf("check with a new clone family must exit non-zero, got success:\n%s", output)
	}

	if !strings.Contains(string(output), "clone groups (1 in baseline, 1 new)") {
		t.Errorf("expected baseline split '(1 in baseline, 1 new)', got:\n%s", output)
	}
}

// TestCheckSummaryReportsSuppressedGroups: when filters suppress groups, the
// split must say so rather than presenting a green verdict that merely hides
// everything.
func TestCheckSummaryReportsSuppressedGroups(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	output, err := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", baselinePath,
		"-t", "3", "--no-actionability", "--min-lines", "99", dir,
	})
	if err != nil {
		t.Fatalf("check with suppression failed: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "clone groups (0 in baseline, 0 new, 1 suppressed)") {
		t.Errorf("expected baseline split naming the suppressed group, got:\n%s", output)
	}
}

// TestCheckBaselineVersionMustMatchAcceptsSamePolicy: a check run whose
// analyzer identity matches the baseline's must proceed normally.
func TestCheckBaselineVersionMustMatchAcceptsSamePolicy(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	output, err := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", baselinePath,
		"--" + baselineVersionMustMatchFlag,
		"-t", "3", "--no-actionability", dir,
	})
	if err != nil {
		t.Fatalf("matching identity must pass: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "0 new") {
		t.Errorf("expected a zero-new split, got:\n%s", output)
	}
}

// TestCheckBaselineVersionMustMatchRefusesDifferentPolicy (issue #13): a
// baseline recorded under different hash-affecting settings must be refused
// with both identities named, instead of reporting the whole tree as new.
func TestCheckBaselineVersionMustMatchRefusesDifferentPolicy(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	output, err := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", baselinePath,
		"--" + baselineVersionMustMatchFlag, "--exact",
		"-t", "3", "--no-actionability", dir,
	})
	if err == nil {
		t.Fatalf("mismatched identity must fail, got success:\n%s", output)
	}

	text := string(output)
	if !strings.Contains(text, "was recorded by art-dupl") {
		t.Errorf("error must name the recording analyzer, got:\n%s", text)
	}

	if !strings.Contains(text, "hashing policy") {
		t.Errorf("error must name the hashing policy, got:\n%s", text)
	}
}

// TestCheckBaselineVersionMustMatchRefusesLegacyBaseline: a baseline written
// before identity tracking cannot be verified, so the strict gate refuses it
// rather than silently checking unverified hashes.
func TestCheckBaselineVersionMustMatchRefusesLegacyBaseline(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	legacyPath := filepath.Join(t.TempDir(), "legacy.json")
	stripAnalyzerIdentity(t, baselinePath, legacyPath)

	output, err := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", legacyPath,
		"--" + baselineVersionMustMatchFlag,
		"-t", "3", "--no-actionability", dir,
	})
	if err == nil {
		t.Fatalf("legacy baseline must be refused by the strict gate, got success:\n%s", output)
	}

	if !strings.Contains(string(output), "carries no analyzer identity") {
		t.Errorf("error must explain the missing identity, got:\n%s", output)
	}
}

// TestCheckLegacyBaselineWithoutFlagStillWorks: the strict gate is opt-in, so
// existing CI setups keep comparing unverified hashes.
func TestCheckLegacyBaselineWithoutFlagStillWorks(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	legacyPath := filepath.Join(t.TempDir(), "legacy.json")
	stripAnalyzerIdentity(t, baselinePath, legacyPath)

	output, err := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", legacyPath,
		"-t", "3", "--no-actionability", dir,
	})
	if err != nil {
		t.Fatalf("legacy baseline without the strict flag must pass: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "1 in baseline") {
		t.Errorf("expected the baseline split line, got:\n%s", output)
	}
}

// rewriteBaselineJSON rewrites a baseline with mutate applied to the decoded
// document and stores the result at dst.
func rewriteBaselineJSON(t *testing.T, src, dst string, mutate func(map[string]any)) {
	t.Helper()

	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read baseline %s: %v", src, err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("decode baseline %s: %v", src, err)
	}

	mutate(parsed)

	rewritten, err := json.Marshal(parsed)
	if err != nil {
		t.Fatalf("encode rewritten baseline: %v", err)
	}

	if err := os.WriteFile(dst, rewritten, 0o600); err != nil {
		t.Fatalf("write rewritten baseline %s: %v", dst, err)
	}
}

// stripAnalyzerIdentity rewrites a baseline without its analyzer identity,
// reproducing a file recorded by an older binary.
func stripAnalyzerIdentity(t *testing.T, src, dst string) {
	t.Helper()

	rewriteBaselineJSON(t, src, dst, func(parsed map[string]any) {
		delete(parsed, "analyzer")
	})
}

// TestCheckIgnoresRecordedTree (issue #19): the tree block is provenance, so
// a baseline recorded on another commit still gates exactly like one recorded
// on this tree, with or without the strict identity flag.
func TestCheckIgnoresRecordedTree(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	otherTree := filepath.Join(t.TempDir(), "other-tree.json")
	rewriteBaselineJSON(t, baselinePath, otherTree, func(parsed map[string]any) {
		parsed["tree"] = map[string]any{"rev": "0000000", "dirty": true}
	})

	for _, args := range [][]string{
		{binaryName, "check", "--baseline-path", otherTree, "-t", "3", "--no-actionability", dir},
		{
			binaryName, "check", "--baseline-path", otherTree,
			"--" + baselineVersionMustMatchFlag, "-t", "3", "--no-actionability", dir,
		},
	} {
		output, err := executeTestCommand(t, args)
		if err != nil {
			t.Fatalf("check must not compare the recorded tree, got: %v\nOutput: %s", err, output)
		}

		if !strings.Contains(string(output), "1 in baseline, 0 new") {
			t.Errorf("expected the unchanged-tree split, got:\n%s", output)
		}
	}
}

// analyzerIdentityForMode is a helper for the policy-sensitivity test below.
func analyzerIdentityForMode(t *testing.T, mutate func(*config.Config)) string {
	t.Helper()

	cfg := config.DefaultConfig()
	mutate(cfg)

	return analyzerIdentity(cfg).Policy
}

func TestAnalyzerIdentityTracksHashAffectingSettings(t *testing.T) {
	t.Parallel()

	baselinePolicy := analyzerIdentityForMode(t, func(*config.Config) {})

	mutations := map[string]func(*config.Config){
		"detection mode": func(c *config.Config) { c.DetectionMode = config.DetectionModeExact },
		"type aware":     func(c *config.Config) { c.TypeAware = true },
		"suggest generics": func(c *config.Config) {
			c.SuggestGenerics = true
		},
		"max children": func(c *config.Config) { c.MaxChildrenSerial = 7 },
		"detection methods": func(c *config.Config) {
			c.DetectionMethods = append(c.DetectionMethods, config.DetectionMethodHash)
		},
	}

	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := analyzerIdentityForMode(t, mutate); got == baselinePolicy {
				t.Errorf("%s must change the hashing policy, got identical policy %s", name, got)
			}
		})
	}
}

// TestDetectionMethodsPolicyKeyIsOrderIndependent: the policy keys on the
// detector SET, not its spelling order, and an empty set keys as the empty
// string.
func TestDetectionMethodsPolicyKeyIsOrderIndependent(t *testing.T) {
	t.Parallel()

	a := detectionMethodsPolicyKey([]config.DetectionMethod{
		config.DetectionMethodArtDupl, config.DetectionMethodHash,
	})
	b := detectionMethodsPolicyKey([]config.DetectionMethod{
		config.DetectionMethodHash, config.DetectionMethodArtDupl,
	})

	if a != b {
		t.Errorf("method-set key depends on order: %q vs %q", a, b)
	}
	if got := detectionMethodsPolicyKey(nil); got != "" {
		t.Errorf("empty method set keys as %q, want an empty key: the analyzer policy must not change when no method is selected", got)
	}
}

// checkFixtureLongFamilyE/F are a LONGER clone family (14 statements, ~15
// lines) used to separate baseline-matched groups from min-lines-suppressed
// ones in a single check run.
const checkFixtureLongFamilyE = `package dup

func epsilon(z int) int {
	p := z * 2
	q := p + 7
	r := q / 2
	s := r - 9
	t := s * 3
	u := t + 11
	v := u - 13
	w := v + 17
	x := w / 2
	y := x - 19
	aa := y * 3
	bb := aa + 23
	cc := bb - 29
	return cc
}
`

const checkFixtureLongFamilyF = `package dup

func zeta(k int) int {
	p := k * 2
	q := p + 7
	r := q / 2
	s := r - 9
	t := s * 3
	u := t + 11
	v := u - 13
	w := v + 17
	x := w / 2
	y := x - 19
	aa := y * 3
	bb := aa + 23
	cc := bb - 29
	return cc
}
`

// TestCheckSummarySuppressedCountDoesNotDoubleCountBaseline: with one
// baseline-matched group and one min-lines-suppressed group, the split must
// report both truthfully. An earlier formula subtracted the baseline count
// twice and reported "(1 in baseline, 0 new)" for a two-group run.
func TestCheckSummarySuppressedCountDoesNotDoubleCountBaseline(t *testing.T) {
	dir := t.TempDir()
	writeCheckFixture(t, dir, "a.go", checkFixtureFamilyA)
	writeCheckFixture(t, dir, "b.go", checkFixtureFamilyB)
	writeCheckFixture(t, dir, "e.go", checkFixtureLongFamilyE)
	writeCheckFixture(t, dir, "f.go", checkFixtureLongFamilyF)

	baselinePath := recordCheckBaseline(t, dir)

	output, err := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", baselinePath,
		"-t", "3", "--no-actionability", "--min-lines", "10", dir,
	})
	if err != nil {
		t.Fatalf("check with min-lines failed: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "clone groups (1 in baseline, 0 new, 1 suppressed)") {
		t.Errorf("expected '(1 in baseline, 0 new, 1 suppressed)', got:\n%s", output)
	}
}

// runCheckJSON executes `check --json` and decodes its stdout as the JSON
// document. Assumes args carry absolute paths (no repo-root resolution).
func runCheckJSON(t *testing.T, args []string) (printer.JSONOutput, error) {
	t.Helper()

	rootCmd := NewRootCommand()
	AddFlags(rootCmd)
	rootCmd.SetArgs(args[1:])

	var parsed printer.JSONOutput

	stdout, stderr, err := testutil.CaptureStdoutStderr(rootCmd.Execute)

	if len(stdout) > 0 {
		if decodeErr := json.Unmarshal(stdout, &parsed); decodeErr != nil {
			t.Fatalf("check --json stdout is not a JSON document: %v\ngot: %s\nstderr: %s",
				decodeErr, stdout, stderr)
		}
	}

	return parsed, err
}

// TestCheckJSONEmitsDocumentAndBaselineSplit (issue #12): `check --json` used
// to print nothing at all, because the JSON document is produced by
// OutputJSON and only the main analysis path called it. The document must
// carry both the new groups and the baseline accounting.
func TestCheckJSONEmitsDocumentAndBaselineSplit(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	doc, err := runCheckJSON(t, []string{
		binaryName, "check", "--baseline-path", baselinePath, "--json",
		"-t", "3", "--no-actionability", dir,
	})
	if err != nil {
		t.Fatalf("check --json on an unchanged tree failed: %v", err)
	}

	if doc.Baseline == nil {
		t.Fatal("check --json must emit a baseline block")
	}

	if got := *doc.Baseline; got.InBaseline != 1 || got.New != 0 ||
		got.Suppressed != 0 || got.Total != 1 {
		t.Errorf("expected {1 0 0 1}, got %+v", got)
	}

	if len(doc.CloneGroups) != 0 {
		t.Errorf("an unchanged tree must report no new clone groups, got %d", len(doc.CloneGroups))
	}

	if doc.FilesAnalyzed == 0 {
		t.Error("check --json must report the analyzed file count")
	}

	// Introduce a second family: the new group belongs in clone_groups, and
	// the split must account for both populations.
	writeCheckFixture(t, dir, "c.go", checkFixtureFamilyC)
	writeCheckFixture(t, dir, "d.go", checkFixtureFamilyD)

	doc, err = runCheckJSON(t, []string{
		binaryName, "check", "--baseline-path", baselinePath, "--json",
		"-t", "3", "--no-actionability", dir,
	})
	if err == nil {
		t.Fatal("check --json with a new clone family must exit non-zero")
	}

	if got := *doc.Baseline; got.InBaseline != 1 || got.New != 1 ||
		got.Suppressed != 0 || got.Total != 2 {
		t.Errorf("expected {1 1 0 2}, got %+v", got)
	}

	if len(doc.CloneGroups) != 1 {
		t.Errorf("expected exactly the new clone group in clone_groups, got %d", len(doc.CloneGroups))
	}

	if len(doc.CloneGroups) == 1 && doc.CloneGroups[0].Hash == "" {
		t.Error("new clone group must carry its hash")
	}
}

// TestCheckWarnsOnIncomparableBaselineWithoutFlag (issue #13): the strict gate
// is opt-in, but silence is not an option — a mismatched hash space must be
// stated on stderr so a reader can tell "no new clones" from "nothing was
// comparable".
func TestCheckWarnsOnIncomparableBaselineWithoutFlag(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	output, _ := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", baselinePath, "--exact",
		"-t", "3", "--no-actionability", dir,
	})

	text := string(output)
	if !strings.Contains(text, "warning: baseline") {
		t.Errorf("expected an identity warning, got:\n%s", text)
	}

	if !strings.Contains(text, "clone-group hashes are not comparable") {
		t.Errorf("warning must explain the incompatibility, got:\n%s", text)
	}

	if !strings.Contains(text, "--"+baselineVersionMustMatchFlag) {
		t.Errorf("warning must name the strict flag, got:\n%s", text)
	}
}

// TestCheckWarnsOnLegacyBaselineWithoutFlag: a baseline without identity
// cannot be verified, which is worth saying even when the strict gate is off.
func TestCheckWarnsOnLegacyBaselineWithoutFlag(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	legacyPath := filepath.Join(t.TempDir(), "legacy.json")
	stripAnalyzerIdentity(t, baselinePath, legacyPath)

	output, err := executeTestCommand(t, []string{
		binaryName, "check", "--baseline-path", legacyPath,
		"-t", "3", "--no-actionability", dir,
	})
	if err != nil {
		t.Fatalf("legacy baseline without the strict flag must pass: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "carries no analyzer identity") {
		t.Errorf("expected a legacy-identity warning, got:\n%s", output)
	}
}

// TestDiffReportWarnsOnIncomparableBaseline: the diff report compares hashes
// too, so it must make the same statement instead of reporting the whole tree
// as new and every recorded group as resolved.
func TestDiffReportWarnsOnIncomparableBaseline(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	output, _ := executeTestCommand(t, []string{
		binaryName, "--diff-report", baselinePath, "--exact",
		"-t", "3", "--no-actionability", dir,
	})

	if !strings.Contains(string(output), "clone-group hashes are not comparable") {
		t.Errorf("diff report must warn about the incomparable baseline, got:\n%s", output)
	}
}

// TestCheckNewClonesExitCodeIsOne pins the documented contract: `check` exits
// 1 when new clones are found, and exit 2 stays reserved for a wrong
// invocation. The gate verdict used to be a ValidationError (exit 2), which a
// CI consumer keying on the documented code would misread as misconfiguration.
func TestCheckNewClonesExitCodeIsOne(t *testing.T) {
	dir, baselinePath := recordTwoFamilyBaseline(t)

	writeCheckFixture(t, dir, "c.go", checkFixtureFamilyC)
	writeCheckFixture(t, dir, "d.go", checkFixtureFamilyD)

	err := runCheckForError(t, []string{
		binaryName, "check", "--baseline-path", baselinePath,
		"-t", "3", "--no-actionability", dir,
	})
	if err == nil {
		t.Fatal("expected the gate to report new clones")
	}

	if got := ExitCodeForError(err); got != ExitGeneralError {
		t.Errorf("new clones must exit %d, got %d (err: %v)", ExitGeneralError, got, err)
	}

	// A wrong invocation still exits 2: the two verdicts stay distinguishable.
	badErr := runCheckForError(t, []string{
		binaryName, "check", "--baseline-path", filepath.Join(t.TempDir(), "missing.json"),
		dir,
	})
	if badErr == nil {
		t.Fatal("expected a missing baseline to fail")
	}

	if got := ExitCodeForError(badErr); got != ExitConfigError {
		t.Errorf("a missing baseline must exit %d, got %d", ExitConfigError, got)
	}
}

// runCheckForError executes a command and returns its error without asserting
// on the captured output.
func runCheckForError(t *testing.T, args []string) error {
	t.Helper()

	rootCmd := NewRootCommand()
	AddFlags(rootCmd)
	rootCmd.SetArgs(args[1:])

	_, _, err := testutil.CaptureStdoutStderr(rootCmd.Execute)

	return err
}
