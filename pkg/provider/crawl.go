package provider

import (
	"io/fs"
	"path/filepath"
	"strings"

	errors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/gitignore"
	"github.com/LarsArtmann/gogenfilter/v3"
	errorfamily "github.com/larsartmann/go-error-family"
)

// excludedDirs are directory names never analyzed, mirroring the CLI's
// default exclusions (vendor/node_modules/examples/demo/demos); dot-
// directories (.git, .direnv, ...) are skipped wholesale.
var excludedDirs = map[string]struct{}{ // fixed exclusion set, read-only
	"vendor":       {},
	"node_modules": {},
	"examples":     {},
	"demo":         {},
	"demos":        {},
}

// collectSourceFiles walks root and returns every analyzable source file:
// .go and .templ files outside excluded directories, with generated Go files
// removed via gogenfilter (all categories, content-based detection included)
// and .gitignore-ignored files removed via the shared matcher (parity with
// the CLI crawl and jscpd's --gitignore). A nil ignore matcher (no .gitignore
// found) disables the gitignore layer. A file whose generated-filter check
// fails I/O-wise (e.g. vanished mid-walk) is skipped rather than failing the
// whole run.
func collectSourceFiles(root string, ignore *gitignore.GitignoreMatcher) ([]string, error) {
	filterConfig, err := gogenfilter.WithFilterOptions(gogenfilter.FilterAll)
	if err != nil {
		return nil, errors.Annotate(
			err,
			errorfamily.Orchestration,
			"provider.filter",
			"configure generated-code filter",
		)
	}

	filter, err := gogenfilter.NewFilter(filterConfig)
	if err != nil {
		return nil, errors.Annotate(err, errorfamily.Orchestration, "provider.filter", "create generated-code filter")
	}

	var files []string

	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			// The root is exempt: a checkout under a hidden directory (a
			// pinned worktree under .corpus-pins, for example) was chosen by
			// the caller. Skipping it returned no file, and the pipeline
			// reported a clean run over an unanalyzed tree.
			if path != root && isSkippedDirName(entry.Name()) {
				return fs.SkipDir
			}

			if ignore.IsIgnoredDir(path) {
				return fs.SkipDir
			}

			return nil
		}

		if !isSourceFile(path) {
			return nil
		}

		if ignore.IsIgnored(path) {
			return nil
		}

		if filepath.Ext(path) == ".templ" {
			files = append(files, path)

			return nil
		}

		filtered, filterErr := filter.Filter(path)
		if filterErr != nil || filtered {
			// Deliberate skip: a file that vanished or became unreadable
			// mid-walk must not fail the whole detection run.
			return nil //nolint:nilerr // deliberate skip, see comment above
		}

		files = append(files, path)

		return nil
	})
	if walkErr != nil {
		return nil, errors.Annotatef(walkErr, errorfamily.Infrastructure, "provider.walk", "walk %s", root)
	}

	return files, nil
}

// isSkippedDirName reports whether a directory name is never entered: one of
// the fixed exclusions, or a hidden (dot-prefixed) name such as .git.
func isSkippedDirName(name string) bool {
	_, excluded := excludedDirs[name]

	return excluded || strings.HasPrefix(name, ".")
}

// isSourceFile reports whether path has a supported source extension.
// Templ's generated output (*_templ.go) is handled by gogenfilter's filename
// phase, not here — one authority for generated-file detection.
func isSourceFile(path string) bool {
	switch filepath.Ext(path) {
	case ".go", ".templ":
		return true
	default:
		return false
	}
}
