// Package cache provides file-based caching for parsed AST nodes.
//
// This package enables incremental duplicate detection by caching the parsed
// AST nodes for each file. When a file hasn't changed (same content hash),
// its cached AST can be reused instead of re-parsing.
//
// Cache Structure:
//
//	.cache/art-dupl/
//	├── files/
//	│   ├── <hash1>.gob    # Serialized AST nodes for file with hash1
//	│   ├── <hash2>.gob    # Serialized AST nodes for file with hash2
//	│   └── ...
//	└── metadata.json      # Cache metadata (version, timestamps)
//
// Usage:
//
//	cache := cache.NewFileCache(".cache/art-dupl")
//	nodes, hit := cache.Get(fileHash)
//	if !hit {
//	    nodes = parseFile(path)
//	    cache.Set(fileHash, nodes)
//	}
package cache

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	// DefaultCacheDir is the default directory name for the cache.
	DefaultCacheDir = ".cache/art-dupl"

	// Directory permissions.
	cacheDirPerms = 0o750
	// File permissions.
	cacheFilePerms = 0o600
)

// FileCache provides caching for parsed AST nodes.
//
// LOCK ORDERING: when both locks are needed, FileCache.mu is always acquired
// BEFORE the LRU's internal mutex (never the reverse). The LRU never calls
// back into FileCache, so no deadlock is possible — preserve that property
// when adding methods.
type FileCache struct {
	mu       sync.RWMutex
	cacheDir string
	metadata Metadata
	mem      *lru
}

// Stats returns cache statistics.
type Stats struct {
	Hits      int64
	Misses    int64
	MemHits   int64 // In-memory LRU hits (no gob deserialization needed)
	Size      int   // Number of cached entries
	BytesUsed int64
}

// NewFileCache creates a new FileCache with the default in-memory LRU
// capacity. If cacheDir is empty, uses DefaultCacheDir.
func NewFileCache(cacheDir string) *FileCache {
	return NewFileCacheWithMemoryEntries(cacheDir, DefaultMemoryEntries)
}

// NewFileCacheWithMemoryEntries creates a new FileCache with a configurable
// in-memory LRU capacity. Values <= 0 fall back to DefaultMemoryEntries.
func NewFileCacheWithMemoryEntries(cacheDir string, memoryEntries int) *FileCache {
	if cacheDir == "" {
		cacheDir = DefaultCacheDir
	}

	if memoryEntries <= 0 {
		memoryEntries = DefaultMemoryEntries
	}

	fc := &FileCache{
		cacheDir: cacheDir,
		metadata: newMetadata(),
		mem:      newLRU(memoryEntries),
	}

	// Ensure cache directories exist (tests verify this)
	filesDir := filepath.Join(cacheDir, "files")

	err := os.MkdirAll(filesDir, cacheDirPerms)
	if err != nil {
		// Cache is best-effort — log and continue without it
		fmt.Fprintf(os.Stderr, "warning: failed to create cache directory %s: %v\n", filesDir, err)
	}

	// Load existing metadata if available
	fc.loadMetadata()

	return fc
}

// withCachePath runs fn while holding the read lock and passing it the
// resolved cache file path for contentHash.
func (fc *FileCache) withCachePath(contentHash string, fn func(cachePath string)) {
	fc.mu.RLock()
	defer fc.mu.RUnlock()

	fn(fc.cachePath(contentHash))
}

// Get retrieves cached AST nodes for the given content hash.
// Returns the nodes and true if found (cache hit), nil and false otherwise.
// On a hit, the returned nodes are a deep clone — callers may freely mutate them.
func (fc *FileCache) Get(contentHash string) ([]*syntax.Node, bool) {
	// Fast path: check in-memory LRU first (avoids gob deserialization).
	if nodes := fc.mem.get(contentHash); nodes != nil {
		atomic.AddInt64(&fc.metadata.HitCount, 1)

		return nodes, true
	}

	var (
		nodes []*syntax.Node
		hit   bool
	)

	fc.withCachePath(contentHash, func(path string) {
		// #nosec G304 -- Path constructed from controlled cache directory and content hash
		data, err := os.ReadFile(path)
		if err != nil {
			atomic.AddInt64(&fc.metadata.MissCount, 1)

			return
		}

		deserialized, derr := fc.deserialize(data)
		if derr != nil {
			fmt.Fprintf(os.Stderr, "warning: removing stale cache entry %s: %v\n", path, derr)

			removeErr := os.Remove(path)
			if removeErr != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to remove stale cache entry %s: %v\n", path, removeErr)
			}

			fc.mem.remove(contentHash)
			atomic.AddInt64(&fc.metadata.MissCount, 1)

			return
		}

		nodes = deserialized
		hit = true

		atomic.AddInt64(&fc.metadata.HitCount, 1)
	})

	if !hit {
		return nil, false
	}

	// Populate the LRU so subsequent hits skip disk I/O.
	fc.mem.put(contentHash, nodes)

	// Return a clone so the LRU's canonical copy is never mutated by callers.
	return syntax.CloneNodes(nodes), true
}

// Set stores AST nodes for the given content hash.
// Set stores nodes for contentHash in both cache layers.
//
// OWNERSHIP CONTRACT: the LRU layer stores the caller's slice directly (no
// defensive clone). Callers must not mutate nodes after calling Set — or must
// pass a slice they will never touch again. The incremental parser satisfies
// this by passing freshly deep-cloned nodes (see parseFile in job/incremental).
func (fc *FileCache) Set(contentHash string, nodes []*syntax.Node) error {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	// Ensure cache directory exists
	filesDir := filepath.Join(fc.cacheDir, "files")

	err := os.MkdirAll(filesDir, cacheDirPerms)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.mkdir",
			"failed to create cache directory for %s",
			contentHash,
		)
	}

	data, err := fc.serialize(nodes)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Orchestration,
			"cache.serialize",
			"serialize nodes for hash %s",
			contentHash,
		)
	}

	cachePath := fc.cachePath(contentHash)

	err = os.WriteFile(cachePath, data, cacheFilePerms)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.write",
			"failed to write cache file %s",
			cachePath,
		)
	}

	// Store the canonical copy in the LRU. The caller's slice is independent.
	fc.mem.put(contentHash, nodes)

	fc.metadata.UpdatedAt = time.Now()

	err = fc.saveMetadata()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to save cache metadata: %v\n", err)
	}

	return nil
}

// Has checks if a cache entry exists for the given hash.
func (fc *FileCache) Has(contentHash string) bool {
	var exists bool

	fc.withCachePath(contentHash, func(path string) {
		_, err := os.Stat(path)
		exists = err == nil
	})

	return exists
}

// Remove deletes a cache entry.
func (fc *FileCache) Remove(contentHash string) error {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	cachePath := fc.cachePath(contentHash)

	err := os.Remove(cachePath)
	if err != nil && !os.IsNotExist(err) {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.remove",
			"failed to remove cache entry %s for hash %s",
			cachePath,
			contentHash,
		)
	}

	fc.mem.remove(contentHash)

	return nil
}

// Clear removes all cache entries.
func (fc *FileCache) Clear() error {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	filesDir := filepath.Join(fc.cacheDir, "files")

	err := os.RemoveAll(filesDir)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.clear",
			"failed to clear cache directory %s",
			filesDir,
		)
	}

	// Recreate the files directory so subsequent Set() calls work
	err = os.MkdirAll(filesDir, cacheDirPerms)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.clear",
			"failed to recreate cache directory %s",
			filesDir,
		)
	}

	fc.mem.clear()

	// Reset metadata without replacing the struct: HitCount/MissCount are
	// also accessed atomically by Get, which does not hold fc.mu.
	fc.metadata.CreatedAt = time.Now()
	fc.metadata.UpdatedAt = time.Now()
	atomic.StoreInt64(&fc.metadata.HitCount, 0)
	atomic.StoreInt64(&fc.metadata.MissCount, 0)

	return nil
}

// Stats returns cache statistics.
func (fc *FileCache) Stats() Stats {
	fc.mu.RLock()
	defer fc.mu.RUnlock()

	stats := Stats{
		Hits:    atomic.LoadInt64(&fc.metadata.HitCount),
		Misses:  atomic.LoadInt64(&fc.metadata.MissCount),
		MemHits: fc.mem.hits(),
	}

	filesDir := filepath.Join(fc.cacheDir, "files")

	entries, err := os.ReadDir(filesDir)
	if err == nil {
		stats.Size = len(entries)
		for _, entry := range entries {
			info, err := entry.Info()
			if err == nil {
				stats.BytesUsed += info.Size()
			}
		}
	}

	return stats
}
