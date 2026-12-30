package cmd

import (
	"errors"

	errorfamily "github.com/larsartmann/go-error-family"
)

// templateTables lists the three template tables of this package in one
// place: first the codes that reject a command line or configuration value,
// then the codes of the analysis, report, type loading and parsing, then the
// codes of the detection engine and its caches. Registration and the merged
// view both walk this slice, so a new table only needs one entry here.
var templateTables = []map[string]errorfamily.MessageTemplate{
	usageTemplates,
	analysisTemplates,
	engineTemplates,
}

// registerErrorTemplates registers every template of every table with
// go-error-family, overriding any earlier template for the same code, and
// reports true so the blank var below is a completed assignment.
func registerErrorTemplates() bool {
	for _, table := range templateTables {
		for code, tmpl := range table {
			errorfamily.RegisterTemplate(code, tmpl)
		}
	}

	return true
}

// This blank var runs registerErrorTemplates once when the cmd package
// loads. An init function would trip the gochecknoinits linter, so the
// registration rides on package variable initialization instead; the var
// holds nothing and exists only for that side effect.
var _ = registerErrorTemplates()

// allErrorTemplates returns every template of every table in one map, keyed
// by code. Each call returns a fresh copy, so callers may edit the result
// without touching the tables that registration reads. Tests and the
// documentation renderer use it.
func allErrorTemplates() map[string]errorfamily.MessageTemplate {
	merged := make(map[string]errorfamily.MessageTemplate)

	for _, table := range templateTables {
		for code, tmpl := range table {
			merged[code] = tmpl
		}
	}

	return merged
}

// ErrorHint returns the Fix and WayOut advice of the message template of the
// first error tree node whose code has a registered template. The node is
// visited before its causes, and a joined error is visited member by member,
// so the outermost templated code wins. A context annotation keeps the code
// of its cause, so an annotated error names the fix of the cause it wraps.
// ok is false for a nil error, an error that carries no code anywhere in its
// tree, or a tree whose codes all lack a template.
func ErrorHint(err error) (fix, wayOut string, ok bool) {
	if err == nil {
		return "", "", false
	}

	if node, isCoded := err.(coded); isCoded {
		if tmpl, hasTemplate := errorfamily.TemplateForCode(node.ErrorCode()); hasTemplate {
			return tmpl.Fix, tmpl.WayOut, true
		}
	}

	if joined, isJoined := err.(interface{ Unwrap() []error }); isJoined {
		for _, child := range joined.Unwrap() {
			if childFix, childWayOut, childOK := ErrorHint(child); childOK {
				return childFix, childWayOut, true
			}
		}

		return "", "", false
	}

	return ErrorHint(errors.Unwrap(err))
}
