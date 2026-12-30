package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/LarsArtmann/art-dupl/errors"
	errorfamily "github.com/larsartmann/go-error-family"
)

// Metadata contains cache metadata.
type Metadata struct {
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	HitCount  int64     `json:"hitCount"`  // Accessed atomically
	MissCount int64     `json:"missCount"` // Accessed atomically
}

// newMetadata creates a new Metadata with current timestamps.
func newMetadata() Metadata {
	return Metadata{
		Version:   CacheVersion,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// loadMetadata loads cache metadata from disk.
func (fc *FileCache) loadMetadata() {
	metadataPath := filepath.Join(fc.cacheDir, "metadata.json")
	// #nosec G304 -- Path constructed from controlled cache directory
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return
	}

	_ = json.Unmarshal(data, &fc.metadata)

	if fc.metadata.Version != 0 && fc.metadata.Version != CacheVersion {
		fmt.Fprintf(os.Stderr,
			"warning: cache version mismatch (metadata: got %d, want %d) — stale entries will be evicted on access\n",
			fc.metadata.Version, CacheVersion)
	}
}

// saveMetadata saves cache metadata to disk.
// The hit/miss counters are read atomically: Get increments them without
// holding fc.mu, so a plain struct copy would be a data race.
func (fc *FileCache) saveMetadata() error {
	metadataPath := filepath.Join(fc.cacheDir, "metadata.json")

	snapshot := Metadata{
		Version:   fc.metadata.Version,   // immutable after loadMetadata
		CreatedAt: fc.metadata.CreatedAt, // mutated only under fc.mu
		UpdatedAt: fc.metadata.UpdatedAt, // mutated only under fc.mu
		HitCount:  atomic.LoadInt64(&fc.metadata.HitCount),
		MissCount: atomic.LoadInt64(&fc.metadata.MissCount),
	}

	data, err := errors.SafeMarshalIndent(snapshot, "", "  ", "cache metadata")
	if err != nil {
		return errors.Annotate(err, errorfamily.Orchestration, "cache.serialize", "failed to marshal cache metadata")
	}

	err = os.WriteFile(metadataPath, data, cacheFilePerms)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"cache.metadata",
			"write cache metadata file %s",
			metadataPath,
		)
	}

	return nil
}
