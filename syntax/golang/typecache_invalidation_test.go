package golang

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/packages"
)

const (
	// typeCacheOtherSource is a package of the module that nothing imports.
	typeCacheOtherSource = "package other\n\nfunc Unrelated() int {\n\treturn 1\n}\n"

	// typeCacheOtherChangedSource changes that package's body.
	typeCacheOtherChangedSource = "package other\n\nfunc Unrelated() int {\n\treturn 2\n}\n"
)

// TestTypeCacheFollowsTheImportClosure is the design's third scenario in its
// real shape: only the leaf is requested, the package it imports is not
// scanned. A change in that package must still miss, and a change in a
// package outside the closure must not.
func TestTypeCacheFollowsTheImportClosure(t *testing.T) {
	base, leaf := writeTypeCacheModule(t, typeCacheBaseSource, typeCacheLeafSource)

	otherDir := filepath.Join(filepath.Dir(filepath.Dir(base)), "other")
	if err := os.Mkdir(otherDir, 0o750); err != nil {
		t.Fatalf("Mkdir(%s) failed: %v", otherDir, err)
	}

	other := filepath.Join(otherDir, "other.go")
	writeFile(t, other, typeCacheOtherSource)

	files := []string{leaf}

	store := newMemoryTypeCache()
	loadTypeData(t, files, TypeLoadOptions{Cache: store})

	writeFile(t, other, typeCacheOtherChangedSource)

	stats := &TypeCacheStats{}
	loadTypeData(t, files, TypeLoadOptions{Cache: store, CacheStats: stats})

	if stats.ModulesHit != 1 || stats.ModulesLoaded != 0 {
		t.Fatalf(
			"a change outside the import closure hit %d and loaded %d modules; want 1 and 0: the closure is wider than it should be",
			stats.ModulesHit,
			stats.ModulesLoaded,
		)
	}

	writeFile(t, base, typeCacheBaseChangedSource)

	stats = &TypeCacheStats{}
	loadTypeData(t, files, TypeLoadOptions{Cache: store, CacheStats: stats})

	if stats.ModulesHit != 0 || stats.ModulesLoaded != 1 {
		t.Fatalf(
			"a change in an unrequested dependency hit %d and loaded %d modules; want 0 and 1: the closure is narrower than it should be",
			stats.ModulesHit,
			stats.ModulesLoaded,
		)
	}
}

// TestTypeCacheKeyFollowsVersionAndToolchain is the design's fourth and fifth
// scenario at the key: a dependency at another version and another
// toolchain both change a file's key, and the same inputs keep it.
func TestTypeCacheKeyFollowsVersionAndToolchain(t *testing.T) {
	source := filepath.Join(t.TempDir(), "root.go")
	writeFile(t, source, "package root\n")

	root := &packages.Package{
		ID:      "root",
		PkgPath: "example.com/root",
		GoFiles: []string{source},
		Imports: map[string]*packages.Package{
			"example.com/dep": {
				ID:      "dep",
				PkgPath: "example.com/dep",
				Module:  &packages.Module{Path: "example.com/dep", Version: "v1.0.0"},
			},
		},
	}

	before := newTypeCacheKeyer(context.Background()).fileKey(source, root)

	if again := newTypeCacheKeyer(context.Background()).fileKey(source, root); again != before {
		t.Fatalf("the same inputs gave two keys: %s and %s", before, again)
	}

	dependency := root.Imports["example.com/dep"]
	dependency.Module = &packages.Module{Path: "example.com/dep", Version: "v1.1.0"}

	if bumped := newTypeCacheKeyer(context.Background()).fileKey(source, root); bumped == before {
		t.Fatal("a dependency at another version kept the file's key")
	}

	dependency.Module = &packages.Module{Path: "example.com/dep", Version: "v1.0.0"}

	otherToolchain := newTypeCacheKeyer(context.Background())
	otherToolchain.toolchain = "another go version"

	if key := otherToolchain.fileKey(source, root); key == before {
		t.Fatal("another toolchain kept the file's key")
	}
}
