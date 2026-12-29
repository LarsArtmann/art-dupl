package cache

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/LarsArtmann/art-dupl/errors"
	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	// typeCacheHighWaterPercent is the fill level, in percent of the entry
	// budget, at which the type cache prunes.
	typeCacheHighWaterPercent = 110
	// typeCacheLowWaterPercent is the level it prunes down to. The gap keeps
	// a cache at its budget from pruning on every write, as FileCache.Prune
	// does.
	typeCacheLowWaterPercent = 90
	// percent is one whole in the two water marks above.
	percent = 100

	// typeCacheEntrySuffix ends the name of every stored entry.
	typeCacheEntrySuffix = ".json"
	// hexDigits lists the characters a key may consist of.
	hexDigits = "0123456789abcdef"
)

// TypeCache is the file store of the type-load cache: one document per key,
// in a file named after the key under the directory. A key is a hex string,
// so it is always a plain file name. MaxEntries bounds the number of
// entries; 0 means unlimited.
type TypeCache struct {
	dir        string
	maxEntries int
}

// NewTypeCache returns the store under dir and creates the directory.
func NewTypeCache(dir string, maxEntries int) (*TypeCache, error) {
	if err := os.MkdirAll(dir, cacheDirPerms); err != nil {
		return nil, errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.type_cache",
			"failed to create the type cache directory %s",
			dir,
		)
	}

	return &TypeCache{dir: dir, maxEntries: maxEntries}, nil
}

// Get returns the document stored under key. ok is false when the key has no
// document or it cannot be read; either way the caller loads without the
// cache.
func (c *TypeCache) Get(key string) ([]byte, bool) {
	path, err := c.path(key)
	if err != nil {
		return nil, false
	}

	document, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}

	return document, true
}

// Put stores the document under key, then prunes when the cache is over its
// high water. The document is written to a temporary file and renamed, so a
// concurrent reader finds either the old document or the new one.
func (c *TypeCache) Put(key string, document []byte) error {
	path, err := c.path(key)
	if err != nil {
		return err
	}

	temp, err := os.CreateTemp(c.dir, "entry-*")
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.type_cache",
			"failed to create a type cache entry %s",
			c.dir,
		)
	}

	tempName := temp.Name()

	if _, err := temp.Write(document); err != nil {
		_ = temp.Close()
		_ = os.Remove(tempName)

		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.type_cache",
			"failed to write a type cache entry %s",
			tempName,
		)
	}

	if err := temp.Close(); err != nil {
		_ = os.Remove(tempName)

		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.type_cache",
			"failed to close a type cache entry %s",
			tempName,
		)
	}

	if err := os.Rename(tempName, path); err != nil {
		_ = os.Remove(tempName)

		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.type_cache",
			"failed to store a type cache entry %s",
			path,
		)
	}

	return c.prune()
}

// Count returns the number of entries in the cache.
func (c *TypeCache) Count() (int, error) {
	entries, err := c.entryInfos()
	if err != nil {
		return 0, err
	}

	return len(entries), nil
}

// path returns the file a key is stored in.
func (c *TypeCache) path(key string) (string, error) {
	if key == "" || strings.Trim(key, hexDigits) != "" {
		return "", errorfamily.Newf(
			errorfamily.Orchestration,
			"internal.type_cache_key",
			"type cache key must be hexadecimal, got %q",
			key,
		)
	}

	return filepath.Join(c.dir, key+typeCacheEntrySuffix), nil
}

// prune removes the oldest entries once the cache is over its high water,
// down to its low water.
func (c *TypeCache) prune() error {
	if c.maxEntries <= 0 {
		return nil
	}

	entries, err := c.entryInfos()
	if err != nil {
		return err
	}

	if len(entries)*percent <= c.maxEntries*typeCacheHighWaterPercent {
		return nil
	}

	keep := c.maxEntries * typeCacheLowWaterPercent / percent

	for _, entry := range entries[:max(len(entries)-keep, 0)] {
		if err := os.Remove(filepath.Join(c.dir, entry.Name())); err != nil {
			return errors.Annotatef(
				err,
				errorfamily.Infrastructure,
				"cache.type_cache",
				"failed to remove a type cache entry %s",
				entry.Name(),
			)
		}
	}

	return nil
}

// entryInfos returns the stored entries, oldest modification first.
func (c *TypeCache) entryInfos() ([]os.FileInfo, error) {
	dirEntries, err := os.ReadDir(c.dir)
	if err != nil {
		return nil, errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.type_cache",
			"failed to read the type cache directory %s",
			c.dir,
		)
	}

	infos := make([]os.FileInfo, 0, len(dirEntries))

	for _, dirEntry := range dirEntries {
		if dirEntry.IsDir() || !strings.HasSuffix(dirEntry.Name(), typeCacheEntrySuffix) {
			continue
		}

		info, err := dirEntry.Info()
		if err != nil {
			return nil, errors.Annotatef(
				err,
				errorfamily.Infrastructure,
				"cache.type_cache",
				"failed to read a type cache entry %s",
				dirEntry.Name(),
			)
		}

		infos = append(infos, info)
	}

	slices.SortFunc(infos, func(a, b os.FileInfo) int {
		return a.ModTime().Compare(b.ModTime())
	})

	return infos, nil
}
