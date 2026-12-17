package golang

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/tools/go/packages"
)

// PreloadedAST holds a pre-parsed AST file together with its type-checking
// results. When provided to the transformer, the pre-loaded AST is used instead
// of re-parsing the file, and the TypeInfo is consulted to encode variable
// types into identifier hashes.
type PreloadedAST struct {
	File     *ast.File
	TypeInfo *types.Info
	Fset     *token.FileSet

	// PkgPath is the import path of the package the file belongs to. Used to
	// qualify generic-declaration names so the reuse-existing-generic verdict
	// can match them against fully-qualified type strings in VarType
	// ("github.com/x/pkg.Box[int]" resolves to the indexed key
	// "github.com/x/pkg.Box"). Empty when unknown.
	PkgPath string

	// EraseHash, when true, populates VarType on nodes but does NOT encode the
	// type string into the identifier hash. Used by --suggest-generics so that
	// clones with different concrete types still match, while the type info is
	// preserved for post-detection generics-extraction classification.
	EraseHash bool
}

// TypeAwareData is a map from absolute file path to its pre-loaded AST and type info.
type TypeAwareData map[string]*PreloadedAST

// WithEraseHash returns a shallow copy of the map with every PreloadedAST's
// EraseHash flag set to the given value. The underlying ASTs, file sets, and
// type info are shared (read-only by the transformer), so this never
// re-type-checks — it exists so the combined type-aware + suggest-generics
// mode can derive both hash dispositions from a single go/packages load,
// which is the expensive part (10-100x parsing).
func (td TypeAwareData) WithEraseHash(eraseHash bool) TypeAwareData {
	if td == nil {
		return nil
	}

	result := make(TypeAwareData, len(td))

	for path, pre := range td {
		shallow := *pre
		shallow.EraseHash = eraseHash
		result[path] = &shallow
	}

	return result
}

// LookupPreloaded returns the pre-loaded data for the given file path, or nil
// if type-aware data was not loaded for this file.
func (td TypeAwareData) LookupPreloaded(file string) *PreloadedAST {
	if td == nil {
		return nil
	}

	absFile, err := filepath.Abs(file)
	if err != nil {
		return nil
	}

	return td[absFile]
}

// Skip reasons reported for requested files that produced no type
// information. go/packages returns neither a diagnostic nor an AST with a
// position for such files, so the loader names the reason itself.
const (
	// TypeSkipNoPackageClause: the source is empty, comment-only, or fails to
	// parse before its package clause, so there is nothing to type-check.
	TypeSkipNoPackageClause = "no Go package clause"
	// TypeSkipVanished: the file existed when the crawl listed it and is gone
	// when go/packages opens it (a build, a branch switch, a temp dir cleanup).
	TypeSkipVanished = "file no longer exists"
	// TypeSkipUnreadable: the file exists but cannot be opened.
	TypeSkipUnreadable = "file cannot be read"
	// TypeSkipTestFile: a _test.go file. The load requests no test variants
	// of a package, so test files are analyzed without type information.
	TypeSkipTestFile = "test file (the type load covers no test files)"
	// TypeSkipExcluded: the file has a package clause, yet go/packages
	// returned nothing for it. Build constraints land here.
	TypeSkipExcluded = "not returned by go/packages (build constraints)"
)

// SkippedTypeFile is one requested file that produced no type information.
type SkippedTypeFile struct {
	Path string

	// Reason is one of the TypeSkip* constants, followed by ": " and the
	// parser's own message where it has one.
	Reason string
}

// TypeLoadReport describes one module's finished type load.
type TypeLoadReport struct {
	// ModuleDir is the module root the load ran from, "" when no go.mod
	// encloses the files.
	ModuleDir string

	// Files is the number of files requested for the module.
	Files int

	// Loaded is the number of requested files that produced type information.
	Loaded int

	// Skipped lists the requested files that produced none, sorted by path.
	Skipped []SkippedTypeFile

	// Duration is the wall time of this module's load.
	Duration time.Duration
}

// TypeLoadObserver is called once per finished module load, on the loading
// goroutine between two loads. It must return quickly and must not load type
// information itself.
type TypeLoadObserver func(TypeLoadReport)

// LoadTypeAwareData loads type information for the given Go files using
// go/packages. Returns a map from absolute file path to PreloadedAST.
//
// The context aborts the load: it is passed to packages.Config.Context (so
// go/packages cancels the type check) and checked between per-module loads.
// Without it the full type check blocks for the entire load duration and
// Ctrl+C appears dead during the "loading type information" phase.
//
// When eraseHash is true, each PreloadedAST has EraseHash set so that the
// transformer populates VarType on nodes without encoding the type into the
// identifier hash. This is used by --suggest-generics to detect generics-
// extraction candidates that --type-aware would suppress.
//
// Files are grouped by their nearest enclosing module (nearest ancestor
// directory with a go.mod) and one go/packages load runs per module with
// Config.Dir set to the module root. Without this, `file=` patterns for files
// from DIFFERENT packages collapse into a single synthesized
// "command-line-arguments" package with type errors whenever the load's
// working directory is outside the target module — cross-package identifiers
// then resolve against one merged symbol table and types.Info.Instances stays
// empty or wrong (found while wiring the instantiation marker,
// generics-precision cluster T7).
//
// This is significantly slower than parsing alone (10-100x) because it runs the
// full Go type checker with import resolution.
func LoadTypeAwareData(ctx context.Context, files []string, eraseHash bool) (TypeAwareData, error) {
	return LoadTypeAwareDataWithObserver(ctx, files, eraseHash, nil)
}

// LoadTypeAwareDataWithObserver is LoadTypeAwareData with progress reporting:
// observer is called once per finished module load, with the files that got no
// type information and why. A nil observer disables reporting. Modules load in
// sorted module-root order, so the reports come in a stable order.
func LoadTypeAwareDataWithObserver(
	ctx context.Context,
	files []string,
	eraseHash bool,
	observer TypeLoadObserver,
) (TypeAwareData, error) {
	if len(files) == 0 {
		return TypeAwareData{}, nil
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	absFiles := make([]string, 0, len(files))
	seen := make(map[string]bool, len(files))

	for _, f := range files {
		abs, err := filepath.Abs(f)
		if err != nil {
			abs = f
		}

		if !seen[abs] {
			seen[abs] = true
			absFiles = append(absFiles, abs)
		}
	}

	result := make(TypeAwareData, len(absFiles))
	groups := groupFilesByModule(absFiles)

	for _, moduleDir := range slices.Sorted(maps.Keys(groups)) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		moduleFiles := groups[moduleDir]
		start := time.Now()

		err := loadModuleTypeAware(ctx, moduleDir, moduleFiles, eraseHash, result)
		if err != nil {
			return nil, err
		}

		if observer != nil {
			skipped := skippedTypeFiles(moduleFiles, result)

			observer(TypeLoadReport{
				ModuleDir: moduleDir,
				Files:     len(moduleFiles),
				Loaded:    len(moduleFiles) - len(skipped),
				Skipped:   skipped,
				Duration:  time.Since(start),
			})
		}
	}

	return result, nil
}

// skippedTypeFiles lists the module's requested files that produced no type
// information, sorted by path.
func skippedTypeFiles(moduleFiles []string, result TypeAwareData) []SkippedTypeFile {
	skipped := make([]SkippedTypeFile, 0)

	for _, file := range moduleFiles {
		if result[file] != nil {
			continue
		}

		skipped = append(skipped, SkippedTypeFile{Path: file, Reason: skipReasonFor(file)})
	}

	slices.SortFunc(skipped, func(a, b SkippedTypeFile) int {
		return strings.Compare(a.Path, b.Path)
	})

	return skipped
}

// skipReasonFor names why a requested file yielded no type information.
// go/packages reports nothing for such files, so the reason is read off the
// file itself: gone, unreadable, without a package clause, or excluded from
// the load despite having one.
func skipReasonFor(file string) string {
	if _, err := os.Stat(file); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return TypeSkipVanished
		}

		return TypeSkipUnreadable + ": " + err.Error()
	}

	_, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.PackageClauseOnly)
	if err == nil {
		if strings.HasSuffix(file, "_test.go") {
			return TypeSkipTestFile
		}

		return TypeSkipExcluded
	}

	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		return TypeSkipUnreadable + ": " + pathErr.Err.Error()
	}

	return TypeSkipNoPackageClause + ": " + parseErrorMessage(err)
}

// parseErrorMessage returns the first parser message without its position,
// which the caller prints beside the path.
func parseErrorMessage(err error) string {
	if list, ok := errors.AsType[scanner.ErrorList](err); ok && len(list) > 0 {
		return list[0].Msg
	}

	return err.Error()
}

// groupFilesByModule buckets absolute files by their nearest ancestor
// directory containing a go.mod. Files with no enclosing module share the ""
// bucket and load relative to the process working directory (legacy
// behavior). The module lookup is cached per directory — repository trees
// share directory prefixes, so the walk runs once per distinct ancestor
// chain, not once per file.
func groupFilesByModule(absFiles []string) map[string][]string {
	groups := make(map[string][]string)

	cache := make(map[string]string)

	moduleFor := func(dir string) string {
		if m, ok := cache[dir]; ok {
			return m
		}

		m := nearestModuleDir(dir)
		cache[dir] = m

		return m
	}

	for _, f := range absFiles {
		module := moduleFor(filepath.Dir(f))
		groups[module] = append(groups[module], f)
	}

	return groups
}

// nearestModuleDir walks up from dir and returns the first ancestor holding a
// go.mod, or "" when none exists up to the filesystem root.
func nearestModuleDir(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}

		dir = parent
	}
}

// loadModuleTypeAware loads one module's files with Config.Dir anchored at
// the module root so `file=` patterns resolve to their REAL packages instead
// of a synthesized command-line-arguments merge. An empty moduleDir keeps the
// legacy cwd-relative load.
func loadModuleTypeAware(
	ctx context.Context,
	moduleDir string,
	files []string,
	eraseHash bool,
	result TypeAwareData,
) error {
	patterns := make([]string, len(files))
	for i, f := range files {
		patterns[i] = "file=" + f
	}

	cfg := &packages.Config{
		Context: ctx,
		Mode:    packages.NeedName | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
	}

	if moduleDir != "" {
		cfg.Dir = moduleDir
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return fmt.Errorf("go/packages.Load failed: %w", err)
	}

	for _, pkg := range pkgs {
		if pkg.TypesInfo == nil {
			continue
		}

		for _, syntaxFile := range pkg.Syntax {
			if syntaxFile == nil {
				continue
			}

			// A packageless file (doc-comment-only, empty, or unparseable
			// before the package clause) yields an ast.File whose Pos() is
			// NoPos; Fset.File returns nil for it and there is no type
			// information to harvest, so skip rather than dereference.
			tokFile := pkg.Fset.File(syntaxFile.Pos())
			if tokFile == nil {
				continue
			}

			filename := tokFile.Name()

			absName, err := filepath.Abs(filename)
			if err != nil {
				absName = filename
			}

			result[absName] = &PreloadedAST{
				File:      syntaxFile,
				TypeInfo:  pkg.TypesInfo,
				Fset:      pkg.Fset,
				PkgPath:   pkg.PkgPath,
				EraseHash: eraseHash,
			}
		}
	}

	return nil
}

// identTypeString returns the canonical type string for the object that ident
// refers to, or "" if type information is unavailable. Uses the type checker's
// Uses map (identifier references) and falls back to Defs (definitions).
//
// Aliases are resolved via types.Unalias: a variable declared through an alias
// (`type MyDur = time.Duration`) and one declared directly must produce the
// SAME string, otherwise the generics classifier would count them as a type
// divergence (false candidate — plan T4, generics-precision cluster). Type
// identity, not alias spelling, is what divergence comparison means.
func identTypeString(info *types.Info, ident *ast.Ident) string {
	if info == nil || ident == nil {
		return ""
	}

	if obj, ok := info.Uses[ident]; ok && obj != nil {
		if t := obj.Type(); t != nil {
			return types.Unalias(t).String()
		}
	}

	if obj, ok := info.Defs[ident]; ok && obj != nil {
		if t := obj.Type(); t != nil {
			return types.Unalias(t).String()
		}
	}

	return ""
}
