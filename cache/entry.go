package cache

import (
	"bytes"
	"encoding/gob"
	"path/filepath"

	"github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	// CacheVersion is incremented when cache format changes.
	// v2 → v3: KeyWithParams changed the cache key format (now includes
	// detection mode, maxChildren, and typeAwareTag), orphaning all v2 entries.
	// v3 → v4: nested-statement token emission changed the serialized node
	// stream (composite statements now additionally emit nested block
	// statements as individual tokens), so v3 entries would reproduce the old
	// masked token stream and stale detection results.
	// v4 → v5: expression-aware templ detection changed the serialized stream
	// for .templ files (embedded Go expressions now emit child tokens,
	// else branches are structured, declaration names hash the declared name
	// only, CSS declarations are statement composites). v4 entries would
	// reproduce the old expression-blind streams for templ files.
	// v5 → v6: identTypeString now resolves aliases via types.Unalias, so
	// type-aware ('ta') hashes and suggest-generics ('sg') VarType strings
	// changed for alias-using files; IndexExpr/IndexListExpr nodes of generic
	// instantiations now carry the instantiation marker hash and instantiated
	// type on VarType (types.Info.Instances wiring). v5 entries would replay
	// alias-spelled type strings and pre-fix hashes.
	// v6 → v7: templ constant attribute values now participate in the node
	// type hash (markup identity: differing class/id/href values no longer
	// match; semantic mode sorts class-list tokens). v6 entries would replay
	// the old value-blind attribute hashes for .templ files.
	// v7 → v8: static markup text now participates in the node type hash as a
	// TextContent node (markup identity, issue #14: `<span>Active</span>` no
	// longer matches `<span>Inactive</span>`; semantic mode collapses
	// whitespace runs). v7 entries would replay the text-blind streams.
	// v8 → v9: constant CSS property VALUES now participate in the node type
	// hash (markup identity: `color: red` no longer matches `color: blue`).
	// v8 entries would replay the value-blind CSS property hashes.
	CacheVersion = 9
)

// cachePath returns the full path for a cache entry.
func (fc *FileCache) cachePath(contentHash string) string {
	return filepath.Join(fc.cacheDir, "files", contentHash+".gob")
}

// serialize converts nodes to bytes using gob encoding.
func (fc *FileCache) serialize(nodes []*syntax.Node) ([]byte, error) {
	// Create a wrapper that includes version info
	wrapper := &cacheEntry{
		Version: CacheVersion,
		Nodes:   nodes,
	}

	var buf bytes.Buffer

	enc := gob.NewEncoder(&buf)

	err := enc.Encode(wrapper)
	if err != nil {
		return nil, errors.Annotatef(
			err,
			errorfamily.Orchestration,
			"cache.serialize",
			"failed to serialize %d nodes",
			len(nodes),
		)
	}

	return buf.Bytes(), nil
}

// deserialize converts bytes back to nodes.
func (fc *FileCache) deserialize(data []byte) ([]*syntax.Node, error) {
	buf := bytes.NewBuffer(data)
	dec := gob.NewDecoder(buf)

	var wrapper cacheEntry

	err := dec.Decode(&wrapper)
	if err != nil {
		return nil, errors.Annotatef(
			err,
			errorfamily.Corruption,
			"cache.deserialize",
			"failed to deserialize nodes (dataSize=%d bytes)",
			len(data),
		)
	}

	// Check version compatibility
	if wrapper.Version != CacheVersion {
		return nil, errorfamily.Newf(
			errorfamily.Corruption,
			"cache.version_mismatch",
			"cache version mismatch: got %d, want %d",
			wrapper.Version,
			CacheVersion,
		)
	}

	return wrapper.Nodes, nil
}

// cacheEntry is the serialized format for cached AST nodes.
type cacheEntry struct {
	Version int
	Nodes   []*syntax.Node
}

//nolint:gochecknoinits // Required for gob registration of types used in cache serialization
func init() {
	// Register types for gob encoding (zero-values are intentional for registration)
	gob.Register(&syntax.Node{})
	gob.Register(&cacheEntry{})
}
