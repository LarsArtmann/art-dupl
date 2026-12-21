package cache

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Prune removes the oldest cache entries using hysteresis to avoid sorting on
// every call. Pruning is triggered when the cache exceeds 110% of maxEntries
// (high water mark) and evicts down to 90% of maxEntries (low water mark).
// This amortizes the O(n log n) sort cost across many cache misses instead of
// paying it on every miss.
//
// Entries are evicted by modification time (oldest first). Evicted entries are
// also removed from the in-memory LRU.
//
// If maxEntries <= 0, no pruning occurs.
func (fc *FileCache) Prune(maxEntries int) (int, error) {
	if maxEntries <= 0 {
		return 0, nil
	}

	fc.mu.Lock()
	defer fc.mu.Unlock()

	filesDir := filepath.Join(fc.cacheDir, "files")

	entries, err := os.ReadDir(filesDir)
	if err != nil {
		return 0, nil // Directory might not exist yet
	}

	// Hysteresis: only prune when entries exceed 110% of maxEntries.
	// This avoids the O(n log n) sort on every cache miss.
	highWater := maxEntries + maxEntries/10
	if len(entries) <= highWater {
		return 0, nil
	}

	// Evict down to 90% of maxEntries (low water mark).
	lowWater := max(maxEntries-maxEntries/10, 0)

	type entryInfo struct {
		name    string
		modTime time.Time
	}

	infos := make([]entryInfo, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		infos = append(infos, entryInfo{name: entry.Name(), modTime: info.ModTime()})
	}

	sort.Slice(infos, func(i, j int) bool {
		return infos[i].modTime.Before(infos[j].modTime)
	})

	evicted := 0

	for i := range len(infos) - lowWater {
		path := filepath.Join(filesDir, infos[i].name)

		if err := os.Remove(path); err == nil {
			// Strip the ".gob" suffix to recover the content hash for LRU eviction.
			hash := strings.TrimSuffix(infos[i].name, ".gob")
			fc.mem.remove(hash)

			evicted++
		}
	}

	return evicted, nil
}
