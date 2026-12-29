package golang

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	errorfamily "github.com/larsartmann/go-error-family"
	"golang.org/x/tools/go/packages"
)

const (
	// TypeCacheVersion is the revision of the type-load cache's content:
	// raise it whenever the extraction code changes what an entry holds. It
	// is part of every key, so a bump empties the cache without a migration.
	TypeCacheVersion = "1"

	// fileHashBytes is the length of a file content hash in bytes.
	fileHashBytes = 16
	// keyBytes is the length of a cache key in bytes.
	keyBytes = 20
)

// TypeCacheStore keeps the entries of the type-load cache: one document per
// key. Get returns false for a key that has no entry or cannot be read.
type TypeCacheStore interface {
	Get(key string) ([]byte, bool)
	Put(key string, document []byte) error
}

// moduleLoadFunc loads the type information of one module's files into
// result. It is the type of the loader seam and of its cached variant.
type moduleLoadFunc func(
	ctx context.Context,
	moduleDir string,
	files []string,
	eraseHash bool,
	result TypeAwareData,
) error

// typeCacheKeyer computes the cache key of a file: its content, its package's
// closure and the toolchain, so that any change which could change a type
// string changes the key.
type typeCacheKeyer struct {
	// packageKeys memoizes package keys by package ID; a package is keyed
	// once per run however many files or importers it has.
	packageKeys map[string]string
	// fileHashes memoizes content hashes by absolute path.
	fileHashes map[string]string
	// toolchain identifies the Go toolchain and the build selection: the go
	// version, GOEXPERIMENT, GOOS, GOARCH, CGO_ENABLED and GOFLAGS.
	toolchain string
}

// newTypeCacheKeyer reads the toolchain identity once per run.
func newTypeCacheKeyer(ctx context.Context) *typeCacheKeyer {
	return &typeCacheKeyer{
		packageKeys: make(map[string]string),
		fileHashes:  make(map[string]string),
		toolchain:   goToolchainKey(ctx),
	}
}

// goToolchainKey names the toolchain go/packages drives: the go command on
// the PATH, which need not be the toolchain this binary was built with.
func goToolchainKey(ctx context.Context) string {
	names := []string{"GOVERSION", "GOEXPERIMENT", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS"}

	//nolint:gosec // the arguments are fixed, and "go" is the toolchain on the PATH, which the type checker calls the same way
	output, err := exec.CommandContext(ctx, "go", append([]string{"env", "-json"}, names...)...).Output()
	if err != nil {
		return "fallback " + runtime.Version() + " " + os.Getenv("GOEXPERIMENT")
	}

	return string(output)
}

// fileKey returns the cache key of the file at path in pkg: a hex string.
func (k *typeCacheKeyer) fileKey(path string, pkg *packages.Package) string {
	return k.hash([]string{TypeCacheVersion, k.toolchain, k.fileHash(path), k.packageKey(pkg)})
}

// packageKey returns the key of a package: its own identity and the keys of
// its imports, in import path order.
func (k *typeCacheKeyer) packageKey(pkg *packages.Package) string {
	if key, ok := k.packageKeys[pkg.ID]; ok {
		return key
	}

	parts := []string{k.ownKey(pkg)}

	for _, importPath := range slices.Sorted(maps.Keys(pkg.Imports)) {
		parts = append(parts, k.packageKey(pkg.Imports[importPath]))
	}

	key := k.hash(parts)
	k.packageKeys[pkg.ID] = key

	return key
}

// ownKey identifies a package without its imports. The standard library is
// covered by the toolchain key; a module at a pinned version by that version;
// anything else, the main module, a checkout or a local replacement, by the
// content of its files.
func (k *typeCacheKeyer) ownKey(pkg *packages.Package) string {
	if isStandardPackage(pkg) {
		return "std\x00" + pkg.PkgPath
	}

	if module := pkg.Module; module != nil && module.Version != "" &&
		(module.Replace == nil || module.Replace.Version != "") {
		return k.moduleKey(module) + "\x00" + pkg.PkgPath
	}

	sources := slices.Concat(pkg.GoFiles, pkg.OtherFiles)
	slices.Sort(sources)

	parts := []string{"files\x00" + pkg.PkgPath}

	for _, path := range sources {
		parts = append(parts, path, k.fileHash(path))
	}

	return k.hash(parts)
}

// isStandardPackage reports whether pkg is part of the Go toolchain's own
// standard library, which the toolchain key covers. go/packages has no field
// for it: a standard package has no module, and the first element of its
// path has no dot.
func isStandardPackage(pkg *packages.Package) bool {
	if pkg.Module != nil || pkg.PkgPath == "command-line-arguments" {
		return false
	}

	first, _, _ := strings.Cut(pkg.PkgPath, "/")

	return !strings.Contains(first, ".")
}

// moduleKey identifies a module at a pinned version, with its replacement
// when it has one.
func (k *typeCacheKeyer) moduleKey(module *packages.Module) string {
	own := "module\x00" + module.Path + "\x00" + module.Version
	if module.Replace != nil {
		own += "\x00replace\x00" + module.Replace.Path + "\x00" + module.Replace.Version
	}

	return own
}

// fileHash returns the content hash of a file, or a marker naming the error
// when it cannot be read, so that a vanished or unreadable file still
// changes a key.
func (k *typeCacheKeyer) fileHash(path string) string {
	if hash, ok := k.fileHashes[path]; ok {
		return hash
	}

	content, err := os.ReadFile(path)

	hash := "missing\x00" + path

	switch {
	case err == nil:
		sum := sha256.Sum256(content)
		hash = hex.EncodeToString(sum[:fileHashBytes])
	case !errors.Is(err, fs.ErrNotExist):
		hash = "unreadable\x00" + path
	}

	k.fileHashes[path] = hash

	return hash
}

// hash joins the parts and returns the hex prefix of their SHA-256.
func (k *typeCacheKeyer) hash(parts []string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x01")))

	return hex.EncodeToString(sum[:keyBytes])
}

// packageGraph is the listing of one module load: the unique packages that
// hold the requested files, and the package of each requested file.
type packageGraph struct {
	// packages lists each package once, by ID.
	packages []*packages.Package
	// byFile maps a requested file to the package that holds it, when go
	// list returned one for it.
	byFile map[string]*packages.Package
}

// listPackageGraph loads the package graph of the files WITHOUT
// type-checking: go/packages in listing mode runs go list and parses
// nothing, which is the floor of a cached run.
func listPackageGraph(ctx context.Context, moduleDir string, files []string) (*packageGraph, error) {
	patterns := make([]string, len(files))

	for i, f := range files {
		patterns[i] = "file=" + f
	}

	cfg := &packages.Config{
		Context: ctx,
		Dir:     moduleDir,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedImports | packages.NeedDeps |
			packages.NeedModule | packages.NeedCompiledGoFiles,
	}

	loaded, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, duplerrors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"type_load.list",
			"listing the packages of %d files",
			len(files),
		)
	}

	graph := &packageGraph{byFile: make(map[string]*packages.Package, len(files))}
	seen := make(map[string]bool, len(loaded))

	for _, pkg := range loaded {
		if pkg == nil || seen[pkg.ID] {
			continue
		}

		seen[pkg.ID] = true
		graph.packages = append(graph.packages, pkg)

		for _, path := range slices.Concat(pkg.GoFiles, pkg.CompiledGoFiles) {
			abs := absolutePath(path)
			if graph.byFile[abs] == nil {
				graph.byFile[abs] = pkg
			}
		}
	}

	return graph, nil
}

// absolutePath returns the absolute, cleaned form of path, or path itself
// when that cannot be formed.
func absolutePath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}

	return abs
}
