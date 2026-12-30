// Package errorgate holds the scanner behind the coded-error invariant of
// ADR-0031: every error of the production code carries a family and a code of
// github.com/larsartmann/go-error-family. The gate test of this directory and
// the template coverage test of package cmd read the same scan. The package
// is standard-library only: no project import, no third-party import.
package errorgate

import (
	"cmp"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Site is one place where an error code is used.
type Site struct {
	File    string // slash-separated path relative to root
	Line    int
	Message string // the message literal or format string of the site
}

// CodeInfo describes one error code.
type CodeInfo struct {
	Families []string // the distinct family names seen for the code, sorted
	Sites    []Site   // every site, in file and line order
}

// Violation is one place where production code breaks the coded-error rules.
type Violation struct {
	File    string
	Line    int
	Rule    string
	Message string
}

// Report is the result of one scan.
type Report struct {
	Codes      map[string]CodeInfo
	Violations []Violation
}

// NonTerminalCodePrefixes lists the code prefixes of errors no CLI run can
// print: test support, the BuildFlow provider, the daemon gate.
var NonTerminalCodePrefixes = []string{"testutil.", "provider.", "daemon_gate."}

const (
	familyImportPath  = "github.com/larsartmann/go-error-family"
	projectErrorsPath = "github.com/LarsArtmann/art-dupl/errors"
	stdErrorsPath     = "errors"
	stdFmtPath        = "fmt"

	uncodedRule = "uncoded-constructor"
	retiredRule = "retired-constructor"
)

const (
	uncodedMessage = "uncoded error: use a coded error of go-error-family " +
		"(errorfamily.New<Family>, or errors.Annotatef for a cause)"
	retiredMessage = "the retired Wrap/Wrapf constructors are gone: use errors.Annotate or errors.Annotatef"
)

// skippedDirNames are the directories no scan enters.
var skippedDirNames = map[string]bool{
	"vendor":           true,
	"node_modules":     true,
	"website":          true,
	"examples":         true,
	"demo":             true,
	"demos":            true,
	"testdata":         true,
	"gogenfilter-real": true,
}

// codeShape matches the dotted lowercase codes of go-error-family, such as
// usage.threshold; every other string is not a code.
var codeShape = regexp.MustCompile(`^[a-z0-9_]+\.[a-z0-9_]+$`)

// scanError wraps one filesystem or parse failure so Inspect never returns an
// unwrapped error of another package.
type scanError struct {
	op   string
	path string
	err  error
}

func (e *scanError) Error() string {
	return "errorgate: " + e.op + " " + e.path + ": " + e.err.Error()
}

func (e *scanError) Unwrap() error {
	return e.err
}

// Inspect walks root and reports every coded-error site and every violation of
// the coded-error rules in production Go files. It skips the directories named
// in skippedDirNames, every dot directory, and every nested module (a
// directory with its own go.mod); the root directory itself is always walked.
func Inspect(root string) (*Report, error) {
	s := &scan{root: root, fset: token.NewFileSet(), report: &Report{Codes: make(map[string]CodeInfo)}}

	walkErr := filepath.WalkDir(root, s.walk)
	if walkErr != nil {
		return nil, &scanError{op: "walk", path: root, err: walkErr}
	}

	s.finalize()

	return s.report, nil
}

// TerminalCodes returns the codes that can reach a user's terminal: every
// code outside the SDK directory pkg/ whose prefix is not in
// NonTerminalCodePrefixes (test support, the BuildFlow provider, the daemon
// gate). A code with at least one site outside pkg/ can reach the terminal
// even when the SDK also uses it.
func (r *Report) TerminalCodes() map[string]CodeInfo {
	terminal := make(map[string]CodeInfo, len(r.Codes))

	for code, info := range r.Codes {
		if hasNonTerminalPrefix(code) || !hasSiteOutsideSDK(info.Sites) {
			continue
		}

		terminal[code] = info
	}

	return terminal
}

// scan carries the state of one Inspect run.
type scan struct {
	root   string
	fset   *token.FileSet
	report *Report
}

// walk is the filepath.WalkDirFunc of one scan.
func (s *scan) walk(path string, entry os.DirEntry, err error) error {
	if err != nil {
		return err
	}

	if entry.IsDir() {
		return s.skipDir(path, entry)
	}

	if !isProductionFile(entry.Name()) {
		return nil
	}

	return s.scanFile(path)
}

// skipDir skips every directory outside the scan's reach.
func (s *scan) skipDir(path string, entry os.DirEntry) error {
	if path == s.root {
		return nil
	}

	name := entry.Name()

	if strings.HasPrefix(name, ".") || skippedDirNames[name] || hasOwnGoMod(path) {
		return filepath.SkipDir
	}

	return nil
}

// hasOwnGoMod reports whether the directory holds its own go.mod, which makes
// it a nested module (materialized by the nix sandbox) that is not ours to
// scan.
func hasOwnGoMod(dir string) bool {
	info, statErr := os.Stat(filepath.Join(dir, "go.mod"))

	return statErr == nil && info.Mode().IsRegular()
}

// isProductionFile reports whether the name is a production Go file: a .go
// file that is not a test.
func isProductionFile(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}

// scanFile parses one production file and records its calls.
func (s *scan) scanFile(path string) error {
	file, parseErr := parser.ParseFile(s.fset, path, nil, parser.SkipObjectResolution)
	if parseErr != nil {
		return &scanError{op: "parse", path: path, err: parseErr}
	}

	rel, relErr := filepath.Rel(s.root, path)
	if relErr != nil {
		return &scanError{op: "relative path", path: path, err: relErr}
	}

	s.visitCalls(file, filepath.ToSlash(rel), importTable(file))

	return nil
}

// visitCalls walks the file's AST and records every call expression.
func (s *scan) visitCalls(file *ast.File, rel string, imports map[string]string) {
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}

		s.recordCall(call, imports, rel, s.fset.Position(call.Pos()).Line)

		return true
	})
}

// importTable maps each import's local name (the alias, or the last path
// element) to its import path.
func importTable(file *ast.File) map[string]string {
	table := make(map[string]string, len(file.Imports))

	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		table[importName(imp, path)] = path
	}

	return table
}

// importName returns the local name one import binds: the alias when given,
// otherwise the last path element.
func importName(imp *ast.ImportSpec, path string) string {
	if imp.Name != nil {
		return imp.Name.Name
	}

	if slash := strings.LastIndex(path, "/"); slash >= 0 {
		return path[slash+1:]
	}

	return path
}

// recordCall classifies one call expression as a violation or a code site.
func (s *scan) recordCall(call *ast.CallExpr, imports map[string]string, file string, line int) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}

	if sel.Sel.Name == "Wrap" || sel.Sel.Name == "Wrapf" {
		s.addViolation(file, line, retiredRule, retiredMessage)

		return
	}

	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return
	}

	switch imports[ident.Name] {
	case stdErrorsPath:
		s.recordStdErrors(sel.Sel.Name, file, line)
	case stdFmtPath:
		s.recordStdFmt(sel.Sel.Name, file, line)
	case familyImportPath:
		s.recordFamilyCall(sel.Sel.Name, call.Args, file, line)
	case projectErrorsPath:
		s.recordAnnotate(sel.Sel.Name, call.Args, file, line)
	}
}

// recordStdErrors flags the stdlib errors constructors the invariant forbids.
func (s *scan) recordStdErrors(method, file string, line int) {
	if method != "New" && method != "Join" {
		return
	}

	s.addViolation(file, line, uncodedRule, uncodedMessage)
}

// recordStdFmt flags the stdlib fmt constructor the invariant forbids.
func (s *scan) recordStdFmt(method, file string, line int) {
	if method == "Errorf" {
		s.addViolation(file, line, uncodedRule, uncodedMessage)
	}
}

// recordFamilyCall records the code site of an errorfamily constructor: New
// and Newf take the family selector as the first argument and the code as the
// second; a New<Family> constructor names the family in its suffix and takes
// the code as the first argument. The message is the next string literal.
func (s *scan) recordFamilyCall(method string, args []ast.Expr, file string, line int) {
	switch method {
	case "New", "Newf":
		family, familyOK := selectorName(arg(args, 0))
		code, codeOK := stringLiteral(arg(args, 1))
		if familyOK && codeOK {
			s.addCode(code, family, nextStringLiteral(args, 2), file, line)
		}
	default:
		if !strings.HasPrefix(method, "New") {
			return
		}

		code, codeOK := stringLiteral(arg(args, 0))
		if !codeOK {
			return
		}

		s.addCode(code, strings.TrimPrefix(method, "New"), nextStringLiteral(args, 1), file, line)
	}
}

// recordAnnotate records the code site of a project errors call: Annotate and
// Annotatef take the cause, then the family selector, then the code, then the
// message literal or format string.
func (s *scan) recordAnnotate(method string, args []ast.Expr, file string, line int) {
	if method != "Annotate" && method != "Annotatef" {
		return
	}

	family, familyOK := selectorName(arg(args, 1))
	code, codeOK := stringLiteral(arg(args, 2))
	if !familyOK || !codeOK {
		return
	}

	s.addCode(code, family, nextStringLiteral(args, 3), file, line)
}

// addViolation appends one rule violation.
func (s *scan) addViolation(file string, line int, rule, message string) {
	s.report.Violations = append(s.report.Violations, Violation{
		File:    file,
		Line:    line,
		Rule:    rule,
		Message: message,
	})
}

// addCode appends one site to the code, registering the family on first use.
// A code that is not a dotted lowercase literal is ignored.
func (s *scan) addCode(code, family, message, file string, line int) {
	if !codeShape.MatchString(code) {
		return
	}

	info := s.report.Codes[code]
	if !slices.Contains(info.Families, family) {
		info.Families = append(info.Families, family)
	}

	info.Sites = append(info.Sites, Site{File: file, Line: line, Message: message})
	s.report.Codes[code] = info
}

// finalize sorts every code's sites by file then line and its family names
// alphabetically, so one scan always yields the same report.
func (s *scan) finalize() {
	for code, info := range s.report.Codes {
		slices.SortFunc(info.Sites, compareSites)
		slices.Sort(info.Families)
		s.report.Codes[code] = info
	}
}

// compareSites orders sites by file, then by line.
func compareSites(a, b Site) int {
	if byFile := strings.Compare(a.File, b.File); byFile != 0 {
		return byFile
	}

	return cmp.Compare(a.Line, b.Line)
}

// hasNonTerminalPrefix reports whether the code belongs to a producer no CLI
// run can print: test support, the BuildFlow provider, or the daemon gate.
func hasNonTerminalPrefix(code string) bool {
	for _, prefix := range NonTerminalCodePrefixes {
		if strings.HasPrefix(code, prefix) {
			return true
		}
	}

	return false
}

// hasSiteOutsideSDK reports whether any site lies outside the SDK directory
// pkg/.
func hasSiteOutsideSDK(sites []Site) bool {
	for _, site := range sites {
		if !strings.HasPrefix(site.File, "pkg/") {
			return true
		}
	}

	return false
}

// arg returns the index-th argument, or nil when the call has too few.
func arg(args []ast.Expr, index int) ast.Expr {
	if index < len(args) {
		return args[index]
	}

	return nil
}

// stringLiteral returns the unquoted value of a string literal expression.
func stringLiteral(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}

	value, unquoteErr := strconv.Unquote(lit.Value)
	if unquoteErr != nil {
		return "", false
	}

	return value, true
}

// selectorName returns the selected name of a family expression such as
// errorfamily.Rejection.
func selectorName(expr ast.Expr) (string, bool) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	return sel.Sel.Name, true
}

// nextStringLiteral returns the unquoted string at the index, or an empty
// string when the argument is missing or not a literal.
func nextStringLiteral(args []ast.Expr, index int) string {
	value, ok := stringLiteral(arg(args, index))
	if !ok {
		return ""
	}

	return value
}
