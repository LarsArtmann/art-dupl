package golang

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/LarsArtmann/art-dupl/syntax"
)

const (
	typeCacheModuleFile = "module example.com/typemod\n\ngo 1.27\n"

	typeCacheBaseSource = `package base

type Item struct {
	Name string
}

func New(name string) *Item {
	return &Item{Name: name}
}
`

	typeCacheLeafSource = `package leaf

import "example.com/typemod/base"

func Describe(item *base.Item) string {
	prefix := "item: "
	local := base.New(item.Name)

	return prefix + local.Name
}
`

	// typeCacheLeafChangedSource adds a statement to the leaf's function.
	typeCacheLeafChangedSource = `package leaf

import "example.com/typemod/base"

func Describe(item *base.Item) string {
	prefix := "item: "
	local := base.New(item.Name)
	count := len(local.Name)

	return prefix + local.Name + string(rune(count))
}
`

	// typeCacheBaseChangedSource adds a function to the package the leaf
	// imports, without touching the leaf's own file.
	typeCacheBaseChangedSource = `package base

type Item struct {
	Name string
}

func New(name string) *Item {
	return &Item{Name: name}
}

func Len(item *Item) int {
	return len(item.Name)
}
`
)

// memoryTypeCache is a TypeCacheStore that keeps its documents in memory.
type memoryTypeCache struct {
	documents map[string][]byte
}

func newMemoryTypeCache() *memoryTypeCache {
	return &memoryTypeCache{documents: make(map[string][]byte)}
}

func (m *memoryTypeCache) Get(key string) ([]byte, bool) {
	document, ok := m.documents[key]

	return document, ok
}

func (m *memoryTypeCache) Put(key string, document []byte) error {
	m.documents[key] = document

	return nil
}

// corruptTypeCache answers every Get with a document that decodes to nothing.
type corruptTypeCache struct{}

func (corruptTypeCache) Get(string) ([]byte, bool) { return []byte("{not json"), true }
func (corruptTypeCache) Put(string, []byte) error  { return nil }

// TestTypeCacheServesUnchangedModuleWithoutLoading is the design's first
// scenario: once the entries are written, an unchanged module is served
// without a load, and its trees equal the ones from a load.
func TestTypeCacheServesUnchangedModuleWithoutLoading(t *testing.T) {
	base, leaf := writeTypeCacheModule(t, typeCacheBaseSource, typeCacheLeafSource)
	files := []string{base, leaf}

	fresh := loadTypeData(t, files, TypeLoadOptions{})

	store := newMemoryTypeCache()
	stats := &TypeCacheStats{}
	loadTypeData(t, files, TypeLoadOptions{Cache: store, CacheStats: stats})

	if stats.ModulesLoaded != 1 || stats.ModulesHit != 0 || len(store.documents) != len(files) {
		t.Fatalf("the first cached load loaded %d modules, hit %d and wrote %d documents; want 1, 0 and %d",
			stats.ModulesLoaded, stats.ModulesHit, len(store.documents), len(files))
	}

	loads := 0

	withModuleLoader(t, func(_ context.Context, _ string, _ []string, _ bool, _ TypeAwareData) error {
		loads++

		return errors.New("the unchanged module was loaded")
	})

	stats = &TypeCacheStats{}
	cached := loadTypeData(t, files, TypeLoadOptions{Cache: store, CacheStats: stats})

	if loads != 0 || stats.ModulesHit != 1 || stats.ModulesLoaded != 0 || stats.FileHits != len(files) ||
		stats.FileMisses != 0 {
		t.Fatalf(
			"the second cached load called the loader %d times, hit %d and loaded %d modules, with %d file hits and %d misses",
			loads,
			stats.ModulesHit,
			stats.ModulesLoaded,
			stats.FileHits,
			stats.FileMisses,
		)
	}

	for _, path := range files {
		pre := cached.LookupPreloaded(path)
		if pre == nil || pre.Cached == nil || pre.File != nil || pre.TypeInfo != nil {
			t.Fatalf("%s: a served entry must carry the record and no AST; got %+v", path, pre)
		}
	}

	freshBase, freshLeaf := treesOf(t, base, leaf, fresh)
	cachedBase, cachedLeaf := treesOf(t, base, leaf, cached)

	assertSameTree(t, freshBase, cachedBase, "base")
	assertSameTree(t, freshLeaf, cachedLeaf, "leaf")
}

// TestTypeCacheMissesOnChangedFile is the design's second and third
// scenario: a change in a leaf file, and a change in the package it imports,
// each load the module again and give the trees of a load without the cache.
func TestTypeCacheMissesOnChangedFile(t *testing.T) {
	cases := []struct {
		name string
		base string
		leaf string
	}{
		{name: "leaf file changed", base: typeCacheBaseSource, leaf: typeCacheLeafChangedSource},
		{name: "imported file changed", base: typeCacheBaseChangedSource, leaf: typeCacheLeafSource},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base, leaf := writeTypeCacheModule(t, typeCacheBaseSource, typeCacheLeafSource)
			files := []string{base, leaf}

			store := newMemoryTypeCache()
			loadTypeData(t, files, TypeLoadOptions{Cache: store})

			if tc.base != typeCacheBaseSource {
				writeFile(t, base, tc.base)
			}

			if tc.leaf != typeCacheLeafSource {
				writeFile(t, leaf, tc.leaf)
			}

			fresh := loadTypeData(t, files, TypeLoadOptions{})

			stats := &TypeCacheStats{}
			cached := loadTypeData(t, files, TypeLoadOptions{Cache: store, CacheStats: stats})

			if stats.ModulesLoaded != 1 || stats.ModulesHit != 0 {
				t.Fatalf("the cached load hit %d and loaded %d modules after a change; want 0 and 1",
					stats.ModulesHit, stats.ModulesLoaded)
			}

			freshBase, freshLeaf := treesOf(t, base, leaf, fresh)
			cachedBase, cachedLeaf := treesOf(t, base, leaf, cached)

			assertSameTree(t, freshBase, cachedBase, "base")
			assertSameTree(t, freshLeaf, cachedLeaf, "leaf")
		})
	}
}

// TestTypeCacheTreatsCorruptEntryAsMiss: a document that does not decode
// costs a load, never a wrong tree.
func TestTypeCacheTreatsCorruptEntryAsMiss(t *testing.T) {
	base, leaf := writeTypeCacheModule(t, typeCacheBaseSource, typeCacheLeafSource)
	files := []string{base, leaf}

	fresh := loadTypeData(t, files, TypeLoadOptions{})

	stats := &TypeCacheStats{}
	cached := loadTypeData(t, files, TypeLoadOptions{Cache: corruptTypeCache{}, CacheStats: stats})

	if stats.ModulesLoaded != 1 || stats.ModulesHit != 0 {
		t.Fatalf("a corrupt entry hit %d and loaded %d modules; want 0 and 1", stats.ModulesHit, stats.ModulesLoaded)
	}

	freshBase, freshLeaf := treesOf(t, base, leaf, fresh)
	cachedBase, cachedLeaf := treesOf(t, base, leaf, cached)

	assertSameTree(t, freshBase, cachedBase, "base")
	assertSameTree(t, freshLeaf, cachedLeaf, "leaf")
}

// TestTypeCacheServesBothHashDispositions: one store serves the type-aware
// and the suggest-generics disposition, each with its own trees.
func TestTypeCacheServesBothHashDispositions(t *testing.T) {
	base, leaf := writeTypeCacheModule(t, typeCacheBaseSource, typeCacheLeafSource)
	files := []string{base, leaf}

	store := newMemoryTypeCache()
	loadTypeData(t, files, TypeLoadOptions{Cache: store})

	fresh := loadTypeData(t, files, TypeLoadOptions{EraseHash: true})

	stats := &TypeCacheStats{}
	cached := loadTypeData(t, files, TypeLoadOptions{Cache: store, EraseHash: true, CacheStats: stats})

	if stats.ModulesHit != 1 {
		t.Fatalf("the erased disposition hit %d modules; want 1", stats.ModulesHit)
	}

	freshBase, freshLeaf := treesOf(t, base, leaf, fresh)
	cachedBase, cachedLeaf := treesOf(t, base, leaf, cached)

	assertSameTree(t, freshBase, cachedBase, "base")
	assertSameTree(t, freshLeaf, cachedLeaf, "leaf")

	_, plainLeaf := treesOf(t, base, leaf, loadTypeData(t, files, TypeLoadOptions{}))
	if slices.Equal(collectIdentHashes(plainLeaf), collectIdentHashes(freshLeaf)) {
		t.Fatal(
			"the erased and the encoded disposition produced the same identifier hashes; the comparison proves nothing",
		)
	}
}

// writeTypeCacheModule writes a module of two packages, the second importing
// the first, and returns the two Go files.
func writeTypeCacheModule(t *testing.T, base, leaf string) (string, string) {
	t.Helper()

	root := t.TempDir()

	writeFile(t, filepath.Join(root, "go.mod"), typeCacheModuleFile)

	baseDir := filepath.Join(root, "base")
	leafDir := filepath.Join(root, "leaf")

	if err := os.Mkdir(baseDir, 0o750); err != nil {
		t.Fatalf("Mkdir(%s) failed: %v", baseDir, err)
	}

	if err := os.Mkdir(leafDir, 0o750); err != nil {
		t.Fatalf("Mkdir(%s) failed: %v", leafDir, err)
	}

	baseFile := filepath.Join(baseDir, "base.go")
	leafFile := filepath.Join(leafDir, "leaf.go")

	writeFile(t, baseFile, base)
	writeFile(t, leafFile, leaf)

	return baseFile, leafFile
}

// loadTypeData loads the type information of files with the options.
func loadTypeData(t *testing.T, files []string, opts TypeLoadOptions) TypeAwareData {
	t.Helper()

	data, err := LoadTypeAwareDataWithOptions(context.Background(), files, opts)
	if err != nil {
		t.Fatalf("LoadTypeAwareDataWithOptions failed: %v", err)
	}

	for _, path := range files {
		if data.LookupPreloaded(path) == nil {
			t.Fatalf("no type information for %s", path)
		}
	}

	return data
}

// treesOf transforms the two files with their preloaded entries.
func treesOf(t *testing.T, base, leaf string, data TypeAwareData) (*syntax.Node, *syntax.Node) {
	t.Helper()

	baseNode := transformWithPreloaded(t, base, data.LookupPreloaded(base))
	leafNode := transformWithPreloaded(t, leaf, data.LookupPreloaded(leaf))

	return baseNode, leafNode
}

// withModuleLoader replaces the loader seam for the test and restores it.
func withModuleLoader(t *testing.T, loader moduleLoadFunc) {
	t.Helper()

	previous := loadModuleFunc
	loadModuleFunc = loader

	t.Cleanup(func() { loadModuleFunc = previous })
}

