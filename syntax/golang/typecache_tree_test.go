//go:build typecachebench

package golang

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/LarsArtmann/art-dupl/syntax"
)

// TestTypeCacheWallOnTree measures the type-load wall of a real tree with
// and without the type-load cache, and checks that every file's token stream
// is the same. It is the prototype's measurement (plan A28.3) and runs only
// with its build tag and two environment variables:
//
//	ARTDUPL_TYPECACHE_TREE         the tree to type, every .go file outside vendor
//	ARTDUPL_TYPECACHE_DIR          an empty scratch directory for the entries
//	ARTDUPL_TYPECACHE_WORKERS      type-load workers per run, 0 for one at a time
//	ARTDUPL_TYPECACHE_CACHED_ONLY  when set, no type-check without the cache and
//	                               no stream equality: only the first run against
//	                               the entries and the warm runs are measured
//
// A large tree needs go test's -timeout. Four cached loads of kubernetes
// (about 10,000 files) take 35 minutes at one worker and 18 at eight, and a
// full pass there is seven loads. Without the flag go test stops the test at
// its default of ten minutes, after the entries are written and before one
// line of the report.
//
//	go test -tags typecachebench -run TestTypeCacheWallOnTree -count=1 -v -timeout 120m ./syntax/golang/
func TestTypeCacheWallOnTree(t *testing.T) {
	tree := os.Getenv("ARTDUPL_TYPECACHE_TREE")
	dir := os.Getenv("ARTDUPL_TYPECACHE_DIR")
	if tree == "" || dir == "" {
		t.Skip("set ARTDUPL_TYPECACHE_TREE and ARTDUPL_TYPECACHE_DIR")
	}

	workers := 0

	if value := os.Getenv("ARTDUPL_TYPECACHE_WORKERS"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			t.Fatalf("ARTDUPL_TYPECACHE_WORKERS is %q, not a number", value)
		}

		workers = parsed
	}

	// A pass with ARTDUPL_TYPECACHE_CACHED_ONLY set measures the first run
	// against existing entries and the warm runs, at another worker count.
	// The stream equality needs a type-check without the cache and is
	// proven by the full pass.
	typeChecks := 3

	if os.Getenv("ARTDUPL_TYPECACHE_CACHED_ONLY") != "" {
		typeChecks = 0
	}

	files := goFilesOfTree(t, tree)
	if len(files) == 0 {
		t.Fatalf("no Go files under %s", tree)
	}

	store, err := newFileStore(dir, os.Getenv("ARTDUPL_TYPECACHE_CACHED_ONLY") != "")
	if err != nil {
		t.Fatalf("newFileStore(%s) failed: %v", dir, err)
	}

	options := TypeLoadOptions{Workers: workers}

	coldStats := &TypeCacheStats{}
	coldStart := time.Now()
	loadTree(t, files, TypeLoadOptions{Cache: store, Workers: workers, CacheStats: coldStats})
	cold := time.Since(coldStart)

	warmStats := &TypeCacheStats{}
	cachedOptions := TypeLoadOptions{Cache: store, Workers: workers, CacheStats: warmStats}

	// A fresh load and a cached load alternate, so a change in the machine's
	// load during the pass weighs on both sides alike.
	const pairs = 3

	var fresh, cached []time.Duration

	var freshData, cachedData TypeAwareData

	for range pairs {
		if typeChecks > 0 {
			freshStart := time.Now()
			freshData = loadTree(t, files, options)
			fresh = append(fresh, time.Since(freshStart))
		}

		cachedStart := time.Now()
		cachedData = loadTree(t, files, cachedOptions)
		cached = append(cached, time.Since(cachedStart))
	}

	entries := countEntries(t, store)
	listingPerRun := warmStats.Listing / pairs

	t.Logf(
		"tree %s: %d Go files, %d type-load workers; %d entries of %s",
		tree,
		len(files),
		workers,
		entries,
		bytesOf(store.bytes()),
	)
	t.Logf("first run with the cache, which writes the entries: %s (listing %s)", cold, coldStats.Listing)
	t.Logf("cached, median of %d runs: %s, of which listing is %s per run", pairs, median(cached), listingPerRun)

	if typeChecks > 0 {
		t.Logf("fresh, median of %d runs: %s", pairs, median(fresh))
		t.Logf("pairs, fresh then cached: %s", wallsPaired(fresh, cached))
	}

	t.Logf("the last cached run hit %d and loaded %d modules: %d file hits, %d file misses, %d write errors",
		warmStats.ModulesHit, warmStats.ModulesLoaded, warmStats.FileHits, warmStats.FileMisses, warmStats.WriteErrors)

	if typeChecks == 0 {
		return
	}

	if mismatches := streamMismatches(t, files, freshData, cachedData); len(mismatches) > 0 {
		t.Fatalf(
			"%d files produce another token stream from the cache, for example %s",
			len(mismatches),
			strings.Join(mismatches[:min(len(mismatches), 5)], ", "),
		)
	}
}

// wallsPaired renders each fresh wall beside the cached wall that followed
// it.
func wallsPaired(fresh, cached []time.Duration) string {
	pairs := make([]string, len(fresh))

	for i := range fresh {
		pairs[i] = fresh[i].Round(time.Millisecond).String() + " / " + cached[i].Round(time.Millisecond).String()
	}

	return strings.Join(pairs, ", ")
}

// fileStore is a TypeCacheStore on disk, the shape cache.TypeCache has
// without the import: one document per key under dir.
type fileStore struct {
	dir string
}

func newFileStore(dir string, allowEntries bool) (*fileStore, error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	if len(entries) > 0 && !allowEntries {
		return nil, fmt.Errorf("%s holds %d entries; name an empty directory", dir, len(entries))
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}

	return &fileStore{dir: dir}, nil
}

func (s *fileStore) Get(key string) ([]byte, bool) {
	document, err := os.ReadFile(filepath.Join(s.dir, key+".json"))
	if err != nil {
		return nil, false
	}

	return document, true
}

func (s *fileStore) Put(key string, document []byte) error {
	return os.WriteFile(filepath.Join(s.dir, key+".json"), document, 0o600)
}

func (s *fileStore) bytes() int64 {
	entries, _ := os.ReadDir(s.dir)

	var total int64

	for _, entry := range entries {
		if info, err := entry.Info(); err == nil {
			total += info.Size()
		}
	}

	return total
}

// goFilesOfTree lists the Go files of a tree that a scan would type: no
// test files, nothing under vendor or a module cache.
func goFilesOfTree(t *testing.T, tree string) []string {
	t.Helper()

	var files []string

	skipDirs := []string{"vendor", "node_modules", ".git", "testdata"}

	err := filepath.WalkDir(tree, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			if slices.Contains(skipDirs, entry.Name()) {
				return filepath.SkipDir
			}

			return nil
		}

		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walking %s failed: %v", tree, err)
	}

	slices.Sort(files)

	return files
}

// loadTree loads the type information of the files and fails the test on an
// error.
func loadTree(t *testing.T, files []string, opts TypeLoadOptions) TypeAwareData {
	t.Helper()

	data, err := LoadTypeAwareDataWithOptions(context.Background(), files, opts)
	if err != nil {
		t.Fatalf("LoadTypeAwareDataWithOptions failed: %v", err)
	}

	return data
}

// countEntries returns the number of documents the store holds.
func countEntries(t *testing.T, store *fileStore) int {
	t.Helper()

	entries, err := os.ReadDir(store.dir)
	if err != nil {
		t.Fatalf("reading %s failed: %v", store.dir, err)
	}

	return len(entries)
}

// streamMismatches returns the files whose token stream differs between two
// loads.
func streamMismatches(t *testing.T, files []string, fresh, cached TypeAwareData) []string {
	t.Helper()

	var mismatches []string

	for _, file := range files {
		freshStream := streamDigest(t, file, fresh.LookupPreloaded(file))
		cachedStream := streamDigest(t, file, cached.LookupPreloaded(file))

		if freshStream != cachedStream {
			mismatches = append(mismatches, file)
		}
	}

	return mismatches
}

// streamDigest hashes the token stream of a file under its preloaded entry.
func streamDigest(t *testing.T, file string, pre *PreloadedAST) string {
	t.Helper()

	if pre == nil {
		return "no type information"
	}

	node := transformWithPreloaded(t, file, pre)

	sum := sha256.New()

	for _, token := range syntax.Serialize(node) {
		var fields [16]byte

		binary.LittleEndian.PutUint32(fields[0:4], uint32(token.Type))
		binary.LittleEndian.PutUint32(fields[4:8], uint32(token.Fingerprint))
		binary.LittleEndian.PutUint32(fields[8:12], uint32(token.EnclosingReturnArity))
		binary.LittleEndian.PutUint16(fields[12:14], bools(token.Statement, token.InterfaceMethod))

		sum.Write(fields[:])
		sum.Write([]byte(token.Name))
		sum.Write([]byte{0})
		sum.Write([]byte(token.VarType))
		sum.Write([]byte{0})
	}

	return hex.EncodeToString(sum.Sum(nil))
}

func bools(first, second bool) uint16 {
	value := uint16(0)
	if first {
		value |= 1
	}

	if second {
		value |= 2
	}

	return value
}

func median(walls []time.Duration) time.Duration {
	sorted := slices.Clone(walls)
	slices.Sort(sorted)

	return sorted[len(sorted)/2]
}

func bytesOf(total int64) string {
	switch {
	case total >= 1<<20:
		return strconv.FormatInt(total>>20, 10) + " MiB"
	case total >= 1<<10:
		return strconv.FormatInt(total>>10, 10) + " KiB"
	default:
		return strconv.FormatInt(total, 10) + " B"
	}
}
