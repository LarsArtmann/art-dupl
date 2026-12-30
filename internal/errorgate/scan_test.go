package errorgate

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// fixtureRoot is the committed canary tree the tests scan.
const fixtureRoot = "testdata/tree"

// TestInspectReportsExpectedCodesAndViolations asserts the whole report of one
// scan over the fixture tree: every code with sorted families and sites, and
// exactly the three violations of bad.go.
func TestInspectReportsExpectedCodesAndViolations(t *testing.T) {
	report, inspectErr := Inspect(fixtureRoot)
	if inspectErr != nil {
		t.Fatal(inspectErr)
	}

	want := &Report{
		Codes: map[string]CodeInfo{
			"a.multi": {
				Families: []string{"Infrastructure", "Rejection"},
				Sites: []Site{
					{File: "multi1.go", Line: lineOf(t, "multi1.go", `NewRejection(`), Message: "multi one"},
					{File: "multi2.go", Line: lineOf(t, "multi2.go", `Annotate(`), Message: "multi two"},
				},
			},
			"a.ok": {
				Families: []string{"Rejection"},
				Sites:    []Site{{File: "ok.go", Line: lineOf(t, "ok.go", `NewRejection(`), Message: "msg"}},
			},
			"a.ok2": {
				Families: []string{"Infrastructure"},
				Sites:    []Site{{File: "ok.go", Line: lineOf(t, "ok.go", `Annotate(`), Message: "msg"}},
			},
			"provider.x": {
				Families: []string{"Infrastructure"},
				Sites: []Site{{
					File: "provider/p.go", Line: lineOf(t, "provider/p.go", `NewInfrastructure(`), Message: "provider",
				}},
			},
			"sdk.only": {
				Families: []string{"Infrastructure"},
				Sites: []Site{
					{File: "pkg/x.go", Line: lineOf(t, "pkg/x.go", `NewInfrastructure(`), Message: "sdk only"},
				},
			},
		},
		Violations: []Violation{
			{File: "bad.go", Line: lineOf(t, "bad.go", `errors.New(`), Rule: uncodedRule, Message: uncodedMessage},
			{File: "bad.go", Line: lineOf(t, "bad.go", `fmt.Errorf(`), Rule: uncodedRule, Message: uncodedMessage},
			{File: "bad.go", Line: lineOf(t, "bad.go", `duplerrors.Wrap(`), Rule: retiredRule, Message: retiredMessage},
		},
	}

	if !reflect.DeepEqual(report, want) {
		t.Errorf("report mismatch\ngot:  %#v\nwant: %#v", report, want)
	}
}

// TestUncodedConstructorRule asserts the uncoded-constructor rule fires for
// the stdlib errors and fmt constructors of bad.go, at their lines.
func TestUncodedConstructorRule(t *testing.T) {
	want := []Violation{
		{File: "bad.go", Line: lineOf(t, "bad.go", `errors.New(`), Rule: uncodedRule, Message: uncodedMessage},
		{File: "bad.go", Line: lineOf(t, "bad.go", `fmt.Errorf(`), Rule: uncodedRule, Message: uncodedMessage},
	}

	got := ruleViolations(t, uncodedRule)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("uncoded-constructor violations mismatch\ngot:  %#v\nwant: %#v", got, want)
	}
}

// TestRetiredConstructorRule asserts the retired-constructor rule fires for
// the Wrap call of bad.go, at its line.
func TestRetiredConstructorRule(t *testing.T) {
	want := []Violation{
		{File: "bad.go", Line: lineOf(t, "bad.go", `duplerrors.Wrap(`), Rule: retiredRule, Message: retiredMessage},
	}

	got := ruleViolations(t, retiredRule)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("retired-constructor violations mismatch\ngot:  %#v\nwant: %#v", got, want)
	}
}

// TestCodeWithTwoFamilies asserts the code a.multi, used with two families in
// two files, carries both family names sorted and both sites in file order.
func TestCodeWithTwoFamilies(t *testing.T) {
	report, inspectErr := Inspect(fixtureRoot)
	if inspectErr != nil {
		t.Fatal(inspectErr)
	}

	info, ok := report.Codes["a.multi"]
	if !ok {
		t.Fatal("code a.multi is missing from the report")
	}

	wantFamilies := []string{"Infrastructure", "Rejection"}
	if !reflect.DeepEqual(info.Families, wantFamilies) {
		t.Errorf("families of a.multi\ngot:  %v\nwant: %v", info.Families, wantFamilies)
	}

	wantFiles := []string{"multi1.go", "multi2.go"}
	gotFiles := make([]string, 0, len(info.Sites))

	for _, site := range info.Sites {
		gotFiles = append(gotFiles, site.File)
	}

	if !reflect.DeepEqual(gotFiles, wantFiles) {
		t.Errorf("sites of a.multi\ngot:  %v\nwant: %v", gotFiles, wantFiles)
	}
}

// TestSkippedTreesProduceNoViolations asserts the nested module and the test
// file are outside the scan: their uncoded constructors yield no violation.
func TestSkippedTreesProduceNoViolations(t *testing.T) {
	report, inspectErr := Inspect(fixtureRoot)
	if inspectErr != nil {
		t.Fatal(inspectErr)
	}

	if got := len(report.Violations); got != 3 {
		t.Errorf("violation count\ngot:  %d\nwant: 3 (only bad.go)", got)
	}

	for _, violation := range report.Violations {
		if strings.HasPrefix(violation.File, "nested/") {
			t.Errorf("nested module scanned: %+v", violation)
		}

		if violation.File == "skip_test.go" {
			t.Errorf("test file scanned: %+v", violation)
		}
	}
}

// TestTerminalCodesExcludesSDKAndPrefixedCodes asserts TerminalCodes keeps
// only codes that can reach a user's terminal, while Codes still lists every
// code of the scan.
func TestTerminalCodesExcludesSDKAndPrefixedCodes(t *testing.T) {
	report, inspectErr := Inspect(fixtureRoot)
	if inspectErr != nil {
		t.Fatal(inspectErr)
	}

	got := slices.Sorted(maps.Keys(report.TerminalCodes()))

	want := []string{"a.multi", "a.ok", "a.ok2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("terminal codes\ngot:  %v\nwant: %v", got, want)
	}

	for _, code := range []string{"sdk.only", "provider.x"} {
		if _, listed := report.Codes[code]; !listed {
			t.Errorf("code %s is missing from Codes although it is only excluded from TerminalCodes", code)
		}
	}
}

// TestInspectMissingRootFails asserts a missing root returns an error and no
// report.
func TestInspectMissingRootFails(t *testing.T) {
	report, inspectErr := Inspect(filepath.Join(fixtureRoot, "missing"))
	if inspectErr == nil {
		t.Fatal("want an error for a missing root")
	}

	if report != nil {
		t.Errorf("want a nil report with the error\ngot: %#v", report)
	}
}

// ruleViolations scans the fixture tree and returns the violations of one
// rule, in report order.
func ruleViolations(t *testing.T, rule string) []Violation {
	t.Helper()

	report, inspectErr := Inspect(fixtureRoot)
	if inspectErr != nil {
		t.Fatal(inspectErr)
	}

	got := []Violation{}

	for _, violation := range report.Violations {
		if violation.Rule == rule {
			got = append(got, violation)
		}
	}

	return got
}

// lineOf returns the 1-based line of a fixture file that contains needle, so
// the expected report tracks the fixture files without hardcoded numbers.
func lineOf(t *testing.T, fixture, needle string) int {
	t.Helper()

	data, readErr := os.ReadFile(filepath.Join(fixtureRoot, fixture))
	if readErr != nil {
		t.Fatalf("read fixture %s: %v", fixture, readErr)
	}

	for index, text := range strings.Split(string(data), "\n") {
		if strings.Contains(text, needle) {
			return index + 1
		}
	}

	t.Fatalf("fixture %s has no line containing %q", fixture, needle)

	return 0
}
