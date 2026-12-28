// Package baseline records and compares sets of accepted clone hashes so
// art-dupl can run as a CI gate: a baseline captures the clones a codebase
// currently has, and a check reports only clones that are new relative to the
// baseline.
//
// File format (JSON):
//
//	{
//	  "version": "1.0",
//	  "threshold": 15,
//	  "recordedAt": "2026-06-20T18:30:00Z",
//	  "entries": [
//	    {"hash": "abc123", "files": ["a.go", "b.go"], "tokens": 42}
//	  ],
//	  "analyzer": {
//	    "version": "0.9.1",
//	    "cacheVersion": 9,
//	    "policy": "5f3c1e2a9b7d4c60"
//	  },
//	  "tree": {
//	    "rev": "abc1234",
//	    "dirty": false
//	  }
//	}
//
// Matching is by clone-group hash (content fingerprint), so renamed files or
// moved code that keeps the same structure still matches the baseline.
//
// The optional "analyzer" block states which hash space the entries live in
// (ADR-0029): group hashes are only comparable between runs sharing the same
// hashing policy and cache version. A baseline without the block cannot be
// verified; `check --baseline-version-must-match` refuses it, while the
// default run warns and compares anyway.
//
// The optional "tree" block records which git tree the baseline was recorded
// on (issue #19). It is provenance only: `check` never compares it.
package baseline

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/jsonutil"
	errorfamily "github.com/larsartmann/go-error-family"
)

// DefaultBaselinePath is the conventional location for the baseline file.
const DefaultBaselinePath = ".art-dupl-baseline.json"

// baselineVersion is the file-format version this binary reads and writes.
const baselineVersion = "1.0"

// ErrUnsupportedBaselineVersion is returned by Load when the on-disk baseline
// uses a file-format version this binary cannot interpret. CI must fail loudly
// rather than silently treating an incompatible file as an empty baseline.
var ErrUnsupportedBaselineVersion error = errorfamily.NewRejection(
	"baseline.unsupported_version",
	"unsupported baseline version",
)

// baselineFilePerm is the file mode for written baseline files.
const baselineFilePerm = 0o600

// Entry records a single accepted clone group.
type Entry struct {
	Hash   string   `json:"hash"`
	Files  []string `json:"files"`
	Tokens int      `json:"tokens"`
}

// AnalyzerIdentity records which analyzer produced a baseline (issue #13).
// Group hashes are only comparable between runs that share the same hashing
// POLICY: the algorithm revision plus the detection settings that change the
// serialized token stream. Without this, a `check` run under a different
// analyzer build silently compares today's groups against hashes from another
// algorithm revision, and the whole tree appears to regress with no code
// change.
//
// Version is provenance for humans and error messages; it deliberately does
// NOT participate in compatibility. Rebuilding the same algorithm under a
// different version string (a routine toolchain upgrade) must not invalidate a
// baseline.
type AnalyzerIdentity struct {
	Version      string `json:"version,omitempty"`
	CacheVersion int    `json:"cacheVersion"`
	Policy       string `json:"policy"`
}

// String renders the identity for error messages and logs.
func (a AnalyzerIdentity) String() string {
	version := a.Version
	if version == "" {
		version = "unknown"
	}

	return fmt.Sprintf(
		"art-dupl %s (algorithm revision %d, hashing policy %s)",
		version, a.CacheVersion, a.Policy,
	)
}

// CompatibleWith reports whether hashes recorded by `recorded` can be compared
// with hashes produced by this analyzer: same hashing policy, therefore same
// hash space. A baseline without a recorded policy (written before identity
// tracking) is never compatible — callers decide whether that is an error.
func (a AnalyzerIdentity) CompatibleWith(recorded AnalyzerIdentity) bool {
	if recorded.Policy == "" || a.Policy == "" {
		return false
	}

	return a.Policy == recorded.Policy && a.CacheVersion == recorded.CacheVersion
}

// TreeIdentity records which git tree a baseline was recorded on (issue #19):
// the short HEAD revision and whether the working tree had uncommitted
// changes. It is provenance for humans only — `check` never compares it.
type TreeIdentity struct {
	Rev   string `json:"rev"`
	Dirty bool   `json:"dirty"`
}

// File is the on-disk baseline representation.
type File struct {
	Version    string    `json:"version"`
	Threshold  int       `json:"threshold"`
	RecordedAt time.Time `json:"recordedAt"`
	Entries    []Entry   `json:"entries"`

	// Analyzer records the binary and hashing policy that produced this
	// baseline. Nil for baselines written before identity tracking existed,
	// and those cannot be verified (see AnalyzerIdentity.CompatibleWith).
	Analyzer *AnalyzerIdentity `json:"analyzer,omitempty"`

	// Tree records the git tree the baseline was recorded on. Zero for
	// baselines recorded outside a git repository or before tree provenance
	// existed. It is provenance only and never affects comparison.
	Tree TreeIdentity `json:"tree,omitzero"`

	// hashes is a lookup index built by indexHashes for O(1) Has() calls.
	hashes map[string]bool
}

// NewFile creates an empty baseline ready to accept entries.
func NewFile(threshold int) *File {
	return &File{
		Version:    "1.0",
		Threshold:  threshold,
		RecordedAt: time.Now().UTC(),
		Entries:    []Entry{},
		hashes:     make(map[string]bool),
	}
}

// SetAnalyzer records the analyzer identity in the baseline, replacing any
// previous value. The identity is copied so later caller mutation cannot
// corrupt the file.
func (bf *File) SetAnalyzer(identity AnalyzerIdentity) {
	copied := identity
	bf.Analyzer = &copied
}

// SetTree records the scanned tree's identity in the baseline, replacing any
// previous value.
func (bf *File) SetTree(identity TreeIdentity) {
	bf.Tree = identity
}

// Add records a clone group in the baseline. Duplicate hashes are ignored.
// The files slice is copied so later caller mutation cannot corrupt the entry.
func (bf *File) Add(hash string, files []string, tokens int) {
	if hash == "" || bf.hashes[hash] {
		return
	}

	filesCopy := slices.Clone(files)

	bf.Entries = append(bf.Entries, Entry{Hash: hash, Files: filesCopy, Tokens: tokens})
	bf.hashes[hash] = true
}

// Has reports whether the baseline already accepts the given clone hash.
func (bf *File) Has(hash string) bool {
	bf.ensureIndex()

	return bf.hashes[hash]
}

// Len returns the number of accepted clone groups.
func (bf *File) Len() int { return len(bf.Entries) }

// Load reads a baseline from disk. Returns a wrapped error if the file cannot
// be read or parsed.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- path is user-provided, validated by caller
	if err != nil {
		return nil, errors.Annotatef(err, errorfamily.Infrastructure, "baseline.read", "read baseline %s", path)
	}

	var loaded File

	err = json.Unmarshal(data, &loaded)
	if err != nil {
		return nil, errors.Annotatef(err, errorfamily.Corruption, "baseline.parse", "parse baseline %s", path)
	}

	if loaded.Version != baselineVersion {
		return nil, errors.Detailf(ErrUnsupportedBaselineVersion, "load baseline %s: version %q", path, loaded.Version)
	}

	loaded.ensureIndex()

	return &loaded, nil
}

// Save writes the baseline to disk as formatted JSON. Entries are sorted by
// hash for deterministic, reviewable diffs. The write is atomic: data is
// written to a temp file in the same directory and then renamed, so a crash
// mid-write never leaves a truncated baseline that would silently empty the
// CI accepted-set.
func (bf *File) Save(path string) error {
	bf.ensureIndex()

	sort.Slice(bf.Entries, func(i, j int) bool {
		return bf.Entries[i].Hash < bf.Entries[j].Hash
	})

	data, err := jsonutil.MarshalIndent(bf, "", "  ")
	if err != nil {
		return errors.Annotate(err, errorfamily.Orchestration, "baseline.marshal", "marshal baseline")
	}

	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), ".art-dupl-baseline-*.tmp")
	if err != nil {
		return errors.Annotate(err, errorfamily.Infrastructure, "baseline.write", "create temp baseline file")
	}

	tmpName := tmp.Name()
	removeTemp := func() { _ = os.Remove(tmpName) }

	_, err = tmp.Write(data)
	if err != nil {
		_ = tmp.Close()

		removeTemp()

		return errors.Annotatef(err, errorfamily.Infrastructure, "baseline.write", "write baseline %s", path)
	}

	err = tmp.Close()
	if err != nil {
		removeTemp()

		return errors.Annotatef(err, errorfamily.Infrastructure, "baseline.write", "close baseline %s", path)
	}

	err = os.Chmod(tmpName, baselineFilePerm)
	if err != nil {
		removeTemp()

		return errors.Annotatef(err, errorfamily.Infrastructure, "baseline.write", "chmod baseline %s", path)
	}

	err = os.Rename(tmpName, path)
	if err != nil {
		removeTemp()

		return errors.Annotatef(err, errorfamily.Infrastructure, "baseline.write", "write baseline %s", path)
	}

	return nil
}

// Exists reports whether a baseline file is present at the given path.
func Exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// ensureIndex builds the hash lookup map if it hasn't been built yet.
func (bf *File) ensureIndex() {
	if bf.hashes == nil {
		bf.hashes = make(map[string]bool, len(bf.Entries))
		for _, e := range bf.Entries {
			if e.Hash != "" {
				bf.hashes[e.Hash] = true
			}
		}
	}
}
