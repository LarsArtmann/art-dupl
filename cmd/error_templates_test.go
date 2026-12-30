package cmd

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/errorgate"
	errorfamily "github.com/larsartmann/go-error-family"
)

// goldenDocRelPath is the committed error reference document the golden test
// maintains, relative to the repository root.
const goldenDocRelPath = "docs/ERROR_REFERENCE.md"

// maxFieldRunes is the longest rune count a single template field may have.
const maxFieldRunes = 200

// docFileMode is the file mode the golden test writes the document with.
const docFileMode = 0o600

// emDashRune is the dash character no template field may contain.
const emDashRune = '\u2014'

// updateErrorReference rewrites the committed reference document from the live
// templates instead of comparing against it. The flag name is unique in this
// repository, so it can never clash with another package's flag.
var updateErrorReference = flag.Bool(
	"update-error-reference",
	false,
	"rewrite docs/ERROR_REFERENCE.md from the current error templates",
)

// repoRoot returns the repository root. The test binary runs with its package
// directory as the working directory, one level below the root (the route the
// jsonv2gate takes). The path of this file cannot be used instead: a
// -trimpath build, as the nix sandbox makes it, records it module-relative.
func repoRoot() (string, error) {
	return filepath.Abs("..")
}

// inspectedReport scans the repository once and shares the report with every
// test of this file; it is the same scan the error gate tests read.
var inspectedReport = sync.OnceValues(func() (*errorgate.Report, error) {
	root, err := repoRoot()
	if err != nil {
		return nil, err
	}

	return errorgate.Inspect(root)
})

// tableOwners pairs every template table with the code prefixes whose
// templates belong to it, mirroring the table split across the
// cmd/error_templates_*.go files.
var tableOwners = []struct {
	name     string
	table    map[string]errorfamily.MessageTemplate
	prefixes []string
}{
	{
		name:     "usageTemplates",
		table:    usageTemplates,
		prefixes: []string{"usage.", "config.", "gitignore.", "baseline.", "check.", "json."},
	},
	{
		name:     "analysisTemplates",
		table:    analysisTemplates,
		prefixes: []string{"analysis.", "report.", "type_load.", "parse."},
	},
	{
		name:     "engineTemplates",
		table:    engineTemplates,
		prefixes: []string{"clone.", "cache.", "internal.", "path."},
	},
}

func TestErrorTemplatesCoverEveryTerminalCode(t *testing.T) {
	t.Parallel()

	report, err := inspectedReport()
	if err != nil {
		t.Fatalf("errorgate scan failed: %v", err)
	}

	terminal := report.TerminalCodes()
	templates := allErrorTemplates()

	var missing []string

	for code, info := range terminal {
		if _, hasTemplate := templates[code]; hasTemplate {
			continue
		}

		site := info.Sites[0]
		missing = append(missing, fmt.Sprintf("%s (%s:%d: %s)", code, site.File, site.Line, site.Message))
	}

	slices.Sort(missing)

	var stale []string

	for code := range templates {
		if _, isTerminal := terminal[code]; !isTerminal {
			stale = append(stale, code)
		}
	}

	slices.Sort(stale)

	if len(missing) == 0 && len(stale) == 0 {
		return
	}

	t.Fatalf("template coverage is broken: missing templates: [%s]; stale templates: [%s]",
		strings.Join(missing, "; "), strings.Join(stale, "; "))
}

func TestTemplateFamilyMatchesCode(t *testing.T) {
	t.Parallel()

	report, err := inspectedReport()
	if err != nil {
		t.Fatalf("errorgate scan failed: %v", err)
	}

	var problems []string

	for code := range report.TerminalCodes() {
		problems = append(problems, tableProblems(code)...)
	}

	slices.Sort(problems)

	if len(problems) > 0 {
		t.Fatalf("template tables disagree with the scanned codes: %s", strings.Join(problems, "; "))
	}
}

// tableProblems names every way the table placement of one code's template
// disagrees with the table split: the template must live in exactly one table
// and that table must own the code's prefix.
func tableProblems(code string) []string {
	var holders, holderPrefixes []string

	for _, owner := range tableOwners {
		if _, inTable := owner.table[code]; !inTable {
			continue
		}

		holders = append(holders, owner.name)
		holderPrefixes = owner.prefixes
	}

	prefix, _, found := strings.Cut(code, ".")

	switch {
	case !found:
		return []string{code + " has no prefix dot"}
	case len(holders) == 0:
		return []string{code + " carries no template in any table"}
	case len(holders) > 1:
		return []string{code + " is registered by several tables: " + strings.Join(holders, ", ")}
	case !slices.Contains(holderPrefixes, prefix+"."):
		return []string{code + " sits in " + holders[0] + ", which does not own its prefix"}
	}

	return nil
}

func TestErrorTemplatesAreWellFormed(t *testing.T) {
	t.Parallel()

	var problems []string

	for _, code := range slices.Sorted(maps.Keys(allErrorTemplates())) {
		problems = append(problems, fieldProblems(code, allErrorTemplates()[code])...)
	}

	if len(problems) > 0 {
		t.Fatalf("malformed message templates: %s", strings.Join(problems, "; "))
	}
}

// fieldProblems names every writing rule one template breaks: each of the
// four fields must be non-empty, one line of at most maxFieldRunes runes,
// end with a period, and hold no em dash, brace or double space.
func fieldProblems(code string, tmpl errorfamily.MessageTemplate) []string {
	fields := []struct {
		name  string
		value string
	}{
		{name: "What", value: tmpl.What},
		{name: "Why", value: tmpl.Why},
		{name: "Fix", value: tmpl.Fix},
		{name: "WayOut", value: tmpl.WayOut},
	}

	var found []string

	for _, field := range fields {
		switch {
		case field.value == "":
			found = append(found, code+" "+field.name+" is empty")
		case utf8.RuneCountInString(field.value) > maxFieldRunes:
			found = append(found, fmt.Sprintf("%s %s has %d runes, over the %d limit",
				code, field.name, utf8.RuneCountInString(field.value), maxFieldRunes))
		case strings.Contains(field.value, "\n"):
			found = append(found, code+" "+field.name+" spans several lines")
		case !strings.HasSuffix(field.value, "."):
			found = append(found, code+" "+field.name+" does not end with a period")
		case strings.ContainsRune(field.value, emDashRune):
			found = append(found, code+" "+field.name+" contains an em dash")
		case strings.ContainsAny(field.value, "{}"):
			found = append(found, code+" "+field.name+" contains a brace placeholder")
		case strings.Contains(field.value, "  "):
			found = append(found, code+" "+field.name+" contains a double space")
		}
	}

	return found
}

func TestErrorHint(t *testing.T) {
	t.Parallel()

	codedUsage := errorfamily.NewRejection("usage.threshold", "bad threshold")

	wantTemplate, hasTemplate := allErrorTemplates()["usage.threshold"]
	if !hasTemplate {
		t.Fatal("no template registered for usage.threshold")
	}

	annotated := duplerrors.Annotatef(
		codedUsage,
		errorfamily.Orchestration,
		"analysis.failed",
		"while running the analysis",
	)

	if fix, wayOut, ok := ErrorHint(annotated); !ok || fix != wantTemplate.Fix || wayOut != wantTemplate.WayOut {
		t.Errorf("ErrorHint of an annotated coded error: got (%q, %q, %v), want (%q, %q, true)",
			fix, wayOut, ok, wantTemplate.Fix, wantTemplate.WayOut)
	}

	if _, _, ok := ErrorHint(errors.New("plain failure")); ok {
		t.Error("ErrorHint of an uncoded error reported ok")
	}

	if _, _, ok := ErrorHint(nil); ok {
		t.Error("ErrorHint of nil reported ok")
	}

	joined := errors.Join(errors.New("a"), codedUsage)

	if fix, wayOut, ok := ErrorHint(joined); !ok || fix != wantTemplate.Fix || wayOut != wantTemplate.WayOut {
		t.Errorf("ErrorHint of a joined tree: got (%q, %q, %v), want the coded member's advice (%q, %q, true)",
			fix, wayOut, ok, wantTemplate.Fix, wantTemplate.WayOut)
	}

	if _, _, ok := ErrorHint(errorfamily.NewCorruption("nosuch.code", "boom")); ok {
		t.Error("ErrorHint of a coded error without a template reported ok")
	}
}

// documentHeader is the fixed part of the generated reference: the title, the
// regeneration hint, and the family and exit-code overview, every statement
// verified against cmd/exit_codes.go (ExitCodeForError).
const documentHeader = "# Error reference\n" +
	"\n" +
	"Every error art-dupl reports carries a stable code (`prefix.name`) and a family.\n" +
	"The code identifies the condition; the family decides the process exit code and what a caller should do next.\n" +
	"This page is generated: run `go test ./cmd/ -run TestErrorReferenceGolden -update-error-reference` " +
	"after a template or a code changes, and commit the result.\n" +
	"\n" +
	"## Families and exit codes\n" +
	"\n" +
	"- **Rejection** (exit 2 for the prefixes `usage.` and `config.`, else 1): the input, a flag or a file was refused; nothing ran.\n" +
	"- **Conflict** (exit 1): the run completed and found what it was looking for, for example new clones in `check` mode.\n" +
	"- **Transient** (exit 1, 130 when the context was canceled or its deadline passed): the run was interrupted or timed out; running again is safe.\n" +
	"- **Corruption** (exit 1): a stored file could not be read back; the cache or baseline needs a fresh start.\n" +
	"- **Infrastructure** (exit 1): the environment refused an operation: a path, a permission, disk space, a toolchain.\n" +
	"- **Orchestration** (exit 3): an internal pipeline step failed; this is a defect to report.\n" +
	"- Exit 130: the run was canceled (Ctrl+C) or exceeded its deadline.\n" +
	"\n"

func TestErrorReferenceGolden(t *testing.T) {
	t.Parallel()

	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}

	docPath := filepath.Join(root, goldenDocRelPath)

	rendered, renderErr := renderErrorReference()
	if renderErr != nil {
		t.Fatalf("render the error reference: %v", renderErr)
	}

	if *updateErrorReference {
		if writeErr := os.WriteFile(docPath, []byte(rendered), docFileMode); writeErr != nil {
			t.Fatalf("write %s: %v", docPath, writeErr)
		}

		return
	}

	committed, readErr := os.ReadFile(docPath)
	if readErr != nil {
		t.Fatalf(
			"read %s: %v (generate it once with go test ./cmd/ -run TestErrorReferenceGolden -update-error-reference)",
			docPath,
			readErr,
		)
	}

	assertDocumentEquals(t, docPath, string(committed), rendered)
}

// assertDocumentEquals fails with the first differing line when the committed
// document and the rendered document disagree.
func assertDocumentEquals(t *testing.T, docPath, committed, rendered string) {
	t.Helper()

	committedLines := strings.Split(committed, "\n")
	renderedLines := strings.Split(rendered, "\n")

	for i, renderedLine := range renderedLines {
		if i >= len(committedLines) {
			break
		}

		if committedLines[i] != renderedLine {
			t.Fatalf(
				"%s is stale at line %d: committed %q, rendered %q (regenerate with go test ./cmd/ -run TestErrorReferenceGolden -update-error-reference)",
				docPath,
				i+1,
				committedLines[i],
				renderedLine,
			)
		}
	}

	if len(committedLines) != len(renderedLines) {
		t.Fatalf(
			"%s is stale: committed has %d lines, rendered has %d (regenerate with go test ./cmd/ -run TestErrorReferenceGolden -update-error-reference)",
			docPath,
			len(committedLines),
			len(renderedLines),
		)
	}
}

// renderErrorReference builds the generated error reference document from the
// registered templates and the error gate scan of the repository.
func renderErrorReference() (string, error) {
	report, err := inspectedReport()
	if err != nil {
		return "", fmt.Errorf("scan the repository: %w", err)
	}

	var b strings.Builder

	b.WriteString(documentHeader)
	b.WriteString(codeSections(report.TerminalCodes(), allErrorTemplates()))

	return finishDocument(b.String()), nil
}

// codeSections renders one H2 section per code prefix and one H3 entry per
// code of that prefix, prefixes and codes both in alphabetical order.
func codeSections(terminal map[string]errorgate.CodeInfo, templates map[string]errorfamily.MessageTemplate) string {
	codesByPrefix := make(map[string][]string)

	for code := range terminal {
		prefix, _, found := strings.Cut(code, ".")
		if !found {
			continue
		}

		prefix += "."

		codesByPrefix[prefix] = append(codesByPrefix[prefix], code)
	}

	prefixes := make([]string, 0, len(codesByPrefix))

	for prefix := range codesByPrefix {
		prefixes = append(prefixes, prefix)
	}

	slices.Sort(prefixes)

	var b strings.Builder

	for _, prefix := range prefixes {
		writePrefixSection(&b, prefix, codesByPrefix[prefix], terminal, templates)
	}

	return b.String()
}

// writePrefixSection renders the H2 heading of one prefix and, in alphabetical
// order, the H3 entry of every scanned code carrying that prefix.
func writePrefixSection(
	b *strings.Builder,
	prefix string,
	codes []string,
	terminal map[string]errorgate.CodeInfo,
	templates map[string]errorfamily.MessageTemplate,
) {
	slices.Sort(codes)

	writeLine(b, "## `"+prefix+"`")
	writeLine(b, "")

	for _, code := range codes {
		writeCodeSection(b, code, terminal[code], templates[code])
	}
}

// writeCodeSection renders one code: the H3 heading with the code's family
// from the scan, then the four fields of its message template as list items.
func writeCodeSection(
	b *strings.Builder,
	code string,
	info errorgate.CodeInfo,
	tmpl errorfamily.MessageTemplate,
) {
	family := "Unknown"

	if len(info.Families) > 0 {
		family = info.Families[0]
	}

	writeLine(b, "### `"+code+"` ("+family+")")
	writeLine(b, "")
	writeLine(b, "- **What:** "+tmpl.What)
	writeLine(b, "- **Why:** "+tmpl.Why)
	writeLine(b, "- **Fix:** "+tmpl.Fix)
	writeLine(b, "- **Way out:** "+tmpl.WayOut)
	writeLine(b, "")
}

// writeLine writes the text followed by a newline.
func writeLine(b *strings.Builder, text string) {
	b.WriteString(text)
	b.WriteString("\n")
}

// finishDocument cuts trailing blank lines so the document ends with exactly
// one newline.
func finishDocument(body string) string {
	return strings.TrimRight(body, "\n") + "\n"
}
