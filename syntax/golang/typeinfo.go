package golang

import (
	"context"
	"errors"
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

	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	errorfamily "github.com/larsartmann/go-error-family"
	"golang.org/x/sync/errgroup"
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

	// Record, when non-nil, receives the type-derived data the transformer
	// reads for this file, for the type-load cache writer. Reading it after
	// the transform and freezing it with NewCachedTypes yields the file's
	// cache entry.
	Record *CachedTypes

	// Cached is the file's type-derived data read from the type-load cache.
	// When set, File, TypeInfo and Fset are nil: the file is parsed by the
	// regular parser and the transformer looks positions up here instead of
	// reading go/types.
	Cached *CachedTypes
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
//
// Several modules can load at once through LoadTypeAwareDataWithOptions
// (TypeLoadOptions.Workers).
func LoadTypeAwareData(ctx context.Context, files []string, eraseHash bool) (TypeAwareData, error) {
	return LoadTypeAwareDataWithOptions(ctx, files, TypeLoadOptions{EraseHash: eraseHash})
}

// TypeLoadOptions configures LoadTypeAwareDataWithOptions.
type TypeLoadOptions struct {
	// EraseHash sets PreloadedAST.EraseHash on every loaded file (see
	// LoadTypeAwareData).
	EraseHash bool

	// Workers is the number of modules whose type information is loaded at
	// once. 0 and 1 load one module at a time.
	Workers int

	// Observer, when non-nil, is called once per finished module load, in
	// sorted module-root order (see LoadTypeAwareDataWithObserver).
	Observer TypeLoadObserver

	// Cache, when non-nil, serves a module from the type-load cache when
	// every requested file has an entry there, and receives the entries of
	// the modules that were loaded (see cachedModuleLoader).
	Cache TypeCacheStore

	// CacheStats, when non-nil, receives what the cache did in this load.
	CacheStats *TypeCacheStats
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
	return LoadTypeAwareDataWithOptions(ctx, files, TypeLoadOptions{
		EraseHash: eraseHash,
		Observer:  observer,
	})
}

// loadModuleFunc is the per-module load. It is a variable so tests can stand in
// a failing or a slow module without building a broken Go module on disk.
//
// seam: tests replace it to inject a failing or slow module
var loadModuleFunc moduleLoadFunc = loadModuleTypeAware

// moduleLoaderFor returns the per-module load of one run: the seam, wrapped
// in the type-load cache when the options name a store.
func moduleLoaderFor(opts TypeLoadOptions) moduleLoadFunc {
	if opts.Cache == nil {
		return loadModuleFunc
	}

	return cachedModuleLoader(opts.Cache, loadModuleFunc, opts.CacheStats)
}

// moduleLoad is one module's outcome of a load.
type moduleLoad struct {
	data     TypeAwareData
	duration time.Duration
}

// LoadTypeAwareDataWithOptions is LoadTypeAwareData with the settings in opts.
//
// With Workers of 0 or 1 the modules load one after another, which is the
// original behavior. With Workers of 2 or more, at most that many modules load
// at once: one goroutine per module inside a bounded errgroup, each writing
// into its own result map, so no two goroutines share a map. The maps are
// merged after the load, in sorted module-root order, and the observer runs in
// that same order, so the reports do not depend on which module finished first.
//
// A failing module ends the load: the errgroup's context cancels the sibling
// loads and the first error is returned, as the sequential path returns the
// first failing module's error.
//
// Every module's type information is retained until the load ends whatever the
// worker count is, but several type checks are in flight at once, so peak
// memory rises with Workers.
func LoadTypeAwareDataWithOptions(ctx context.Context, files []string, opts TypeLoadOptions) (TypeAwareData, error) {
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
	moduleDirs := slices.Sorted(maps.Keys(groups))
	loader := moduleLoaderFor(opts)

	if opts.Workers < 2 {
		return loadModulesOneAtATime(ctx, groups, moduleDirs, opts, loader, result)
	}

	return loadModulesSideBySide(ctx, groups, moduleDirs, opts, loader, result)
}

// loadModulesOneAtATime loads the modules in sorted order, one after another.
func loadModulesOneAtATime(
	ctx context.Context,
	groups map[string][]string,
	moduleDirs []string,
	opts TypeLoadOptions,
	loader moduleLoadFunc,
	result TypeAwareData,
) (TypeAwareData, error) {
	for _, moduleDir := range moduleDirs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		moduleFiles := groups[moduleDir]
		start := time.Now()

		if err := loader(ctx, moduleDir, moduleFiles, opts.EraseHash, result); err != nil {
			return nil, err
		}

		reportModuleLoad(opts.Observer, moduleDir, moduleFiles, result, time.Since(start))
	}

	return result, nil
}

// loadModulesSideBySide loads at most opts.Workers modules at once.
func loadModulesSideBySide(
	ctx context.Context,
	groups map[string][]string,
	moduleDirs []string,
	opts TypeLoadOptions,
	loader moduleLoadFunc,
	result TypeAwareData,
) (TypeAwareData, error) {
	loads := make([]moduleLoad, len(moduleDirs))
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(opts.Workers)

	for i, moduleDir := range moduleDirs {
		moduleFiles := groups[moduleDir]

		group.Go(func() error {
			if err := groupCtx.Err(); err != nil {
				return err
			}

			part := make(TypeAwareData, len(moduleFiles))
			start := time.Now()

			if err := loader(groupCtx, moduleDir, moduleFiles, opts.EraseHash, part); err != nil {
				return err
			}

			loads[i] = moduleLoad{data: part, duration: time.Since(start)}

			return nil
		})
	}

	if err := group.Wait(); err != nil {
		return nil, duplerrors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"type_load.modules",
			"loading the type information of %d modules",
			len(moduleDirs),
		)
	}

	for i, moduleDir := range moduleDirs {
		maps.Copy(result, loads[i].data)
		reportModuleLoad(opts.Observer, moduleDir, groups[moduleDir], result, loads[i].duration)
	}

	return result, nil
}

// reportModuleLoad calls observer, when set, with the outcome of one loaded
// module. result must already hold that module's files.
func reportModuleLoad(
	observer TypeLoadObserver,
	moduleDir string,
	moduleFiles []string,
	result TypeAwareData,
	duration time.Duration,
) {
	if observer == nil {
		return
	}

	skipped := skippedTypeFiles(moduleFiles, result)

	observer(TypeLoadReport{
		ModuleDir: moduleDir,
		Files:     len(moduleFiles),
		Loaded:    len(moduleFiles) - len(skipped),
		Skipped:   skipped,
		Duration:  duration,
	})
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
		return duplerrors.Annotate(err, errorfamily.Infrastructure, "type_load.packages", "go/packages.Load failed")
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
