package errorgate

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestProductionCodeCarriesCodedErrors(t *testing.T) {
	report := inspectRepo(t)

	for _, v := range sortedViolations(report.Violations) {
		t.Errorf("%s:%d [%s] %s", v.File, v.Line, v.Rule, v.Message)
	}

	if t.Failed() {
		t.Log("Remediation: every error of production code uses one of two shapes. " +
			"A NEW error is errorfamily.New<Family>(\"prefix.name\", \"message\") or " +
			"errorfamily.New(family, \"prefix.name\", \"message\") of github.com/larsartmann/go-error-family. " +
			"A CAUSE gets context with errors.Annotate or errors.Annotatef of the project package " +
			"github.com/LarsArtmann/art-dupl/errors. Stdlib errors.New, errors.Join, fmt.Errorf, and any " +
			"Wrap/Wrapf call are forbidden in production code (tests may use them).")
	}
}

func TestEveryCodeHasOneFamily(t *testing.T) {
	report := inspectRepo(t)

	codes := slices.Sorted(maps.Keys(report.Codes))

	for _, code := range codes {
		info := report.Codes[code]
		if len(info.Families) == 1 {
			continue
		}

		sites := make([]string, 0, len(info.Sites))
		for _, site := range info.Sites {
			sites = append(sites, fmt.Sprintf("%s:%d", site.File, site.Line))
		}

		t.Errorf("code %q has %d families (%s) at sites %s",
			code, len(info.Families), strings.Join(info.Families, ", "), strings.Join(sites, ", "))
	}
}

func TestTerminalCodesAreNotEmpty(t *testing.T) {
	report := inspectRepo(t)

	if got := len(report.TerminalCodes()); got < 50 {
		t.Fatalf("only %d terminal codes found; the scan saw too little of the tree to trust", got)
	}
}

// inspectRepo runs one scan of the repository root, located the same way the
// sibling jsonv2gate test locates it.
func inspectRepo(t *testing.T) *Report {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	report, err := Inspect(root)
	if err != nil {
		t.Fatal(err)
	}

	return report
}

// sortedViolations orders violations by file and line for stable output.
func sortedViolations(violations []Violation) []Violation {
	sorted := slices.Clone(violations)

	slices.SortFunc(sorted, func(a, b Violation) int {
		if c := strings.Compare(a.File, b.File); c != 0 {
			return c
		}

		return a.Line - b.Line
	})

	return sorted
}
