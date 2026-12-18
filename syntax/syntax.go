// Package syntax provides unified AST representation for code duplication detection.
//
// This package bridges the gap between language-specific AST parsers
// (golang/ast for Go code) and the language-agnostic suffix tree
// used by the detection algorithm.
//
// Core Types:
// - Node: Unified syntax tree node representing any language construct
// - Match: Represents a clone match with fragments (group of nodes)
// - Frags: Slice of node sequences (each fragment is a sequence of nodes)
//
// Design:
// - Language-agnostic: Works with any language that provides a parser
// - Type-safe: Uses int32 for types (see golang/constants for mapping)
// - Memory-optimized: Careful field ordering for cache efficiency
// - Position-aware: Tracks byte positions and line numbers for all nodes
//
// Usage Flow:
// 1. Parse source files -> language-specific AST (go/ast, etc.)
// 2. Transform AST -> unified syntax.Node tree (see syntax/golang/)
// 3. Build suffix tree from Node sequence (suffixtree.Update())
// 4. Find duplicates using suffix tree (FindDuplOver())
// 5. Convert matches to complete syntax units (FindSyntaxUnits())
//
// Key Functions:
// - FindSyntaxUnits(): Converts suffix tree matches to complete syntax units
// - hashSeq(): Creates hash of node sequence for duplicate detection
// - isCyclic/spansMultipleFiles(): Validation helpers
//
// Performance:
// - maxChildrenSerial constant prevents goroutine stack overflow
// - Node struct is 104B (int32 fields keep the scalar block small; see syntax_layout_test.go)
// - See docs/status/archived/legacy-undated/MEMORY_LAYOUT_OPTIMIZATION_PLAN.md
package syntax

import (
	"github.com/LarsArtmann/art-dupl/suffixtree"
)

// To avoid "goroutine stack exceeds" with gigantic slices (Composite Literals).
// 10_000 => 0.89s
// 20_000 => 1.53s
// 30_000 => 2.57s
// 40_000 => 3.89s
// 50_000 => 5.58s
// 60_000 => 7.95s
// 70_000 => 10.15s
// 80_000 => 13.11s
// 90_000 => 16.62s
// 100_000 => 21.42s.
const maxChildrenSerial = 10_000

// Node represents a syntax tree node.
//
// Memory Layout Optimized with int32 fields:
// - int32 fields grouped for cache efficiency (4B each, 16B total)
// - pointer field (8B)
// - string headers at end (32B: Filename + Name)
// - Fingerprint int32 + Statement bool fit in trailing padding (4B+1B+3B)
// Total: 64B.
//
// The Name field stores the original Go identifier for Ident, SelectorExpr,
// and FuncDecl nodes. It enables actionability analysis to distinguish
// `nil` from `err`, `Unlock` from `Close`, etc.
// Empty string means "not an identifier-bearing node" or structural-only mode.
//
// The Statement field marks direct children of block-like nodes (BlockStmt,
// CaseClause.Body, CommClause.Body). When true, serial() fingerprints the
// entire subtree into a single composite Type token instead of emitting
// each descendant individually. This makes threshold mean "N duplicated
// statements" rather than "N arbitrary AST nodes.".
//
// The VarType field stores the go/types type string for Ident nodes when
// type-aware mode is active. Empty string means no type info available.
// The actionability layer uses this to detect helper-dominance and
// type-aware false positives.
//
// The EnclosingReturnArity field stores the number of return values in the
// enclosing function (0 for void, >0 for functions returning values).
// The property engine uses this to detect control-flow traps where bare
// returns are forced by the function signature (e.g., http.HandlerFunc).
//
// The InterfaceMethod field is set on FuncDecl nodes when type-aware mode is
// active and go/types confirms the method satisfies an interface declared in
// the same package. The flag is also propagated to body statement nodes by the
// transformer (same save/restore pattern as EnclosingReturnArity) because
// FuncDecl nodes are never clone roots in Go files. The actionability layer
// uses this to suppress interface-contract boilerplate.
// Field ordering groups pointer/string fields first (72 bytes) and scalar
// fields last (32 bytes with padding). This keeps Val()'s hot reads
// (Type, Fingerprint, Statement) in a single cache line instead of
// straddling two, since the scalar block starts at offset 72 and fits
// within one 64-byte line.
type Node struct {
	Children             []*Node
	Filename             string
	Name                 string
	VarType              string
	Type                 int32
	Pos                  int32
	End                  int32
	Owns                 int32
	Fingerprint          int32
	EnclosingReturnArity int32
	Statement            bool
	InterfaceMethod      bool

	// IsAlias is set on TypeSpec nodes when the source uses `type X = Y`
	// (alias syntax) rather than `type X Y` (named type definition). The
	// actionability layer uses this to distinguish re-export shims (aliases,
	// non-actionable) from named type definitions (potentially actionable).
	IsAlias bool

	// GoSnippet marks nodes produced from Go source embedded in a .templ file
	// (component signatures, script bodies, embedded expressions) rather than
	// from the template markup itself. The golang and templ node-type enums
	// overlap numerically, so file kind alone cannot tell a Go Field (18) from
	// a templ ConditionalAttributeIfStatement (18); classification uses this
	// flag to pick the right table and to avoid templ fix suggestions on Go
	// members (issue #11).
	GoSnippet bool
}

func NewNode() *Node {
	return &Node{}
}

func (n *Node) AddChildren(children ...*Node) {
	n.Children = append(n.Children, children...)
}

// Clone returns a deep copy of the node subtree. The incremental cache stores
// serialized node trees that are shared across goroutines on a cache hit, where
// each file rewrites Filename; Clone yields an independent copy safe to mutate.
func (n *Node) Clone() *Node {
	if n == nil {
		return nil
	}

	clone := &Node{
		Children:             n.Children,
		Filename:             n.Filename,
		Name:                 n.Name,
		VarType:              n.VarType,
		Type:                 n.Type,
		Pos:                  n.Pos,
		End:                  n.End,
		Owns:                 n.Owns,
		Fingerprint:          n.Fingerprint,
		EnclosingReturnArity: n.EnclosingReturnArity,
		Statement:            n.Statement,
		InterfaceMethod:      n.InterfaceMethod,
		IsAlias:              n.IsAlias,
		GoSnippet:            n.GoSnippet,
	}
	if len(n.Children) > 0 {
		clone.Children = make([]*Node, len(n.Children))
		for i, c := range n.Children {
			clone.Children[i] = c.Clone()
		}
	}

	return clone
}

// CloneNodes returns independent deep copies of all node subtrees (no shared
// pointers). This is the single canonical helper for cloning cached node
// slices — the cache LRU layer and the incremental parser both use it so that
// callers can mutate results without corrupting canonical cached copies.
func CloneNodes(nodes []*Node) []*Node {
	result := make([]*Node, len(nodes))

	for i, node := range nodes {
		result[i] = node.Clone()
	}

	return result
}

// Val returns the token value for suffix tree compatibility.
// Implements the suffixtree.Token interface.
//
// For statement nodes, returns the composite Fingerprint so the suffix tree
// matches at statement granularity. For non-statement nodes, returns the
// semantic-encoded Type.
func (n *Node) Val() suffixtree.TokenValue {
	if n.Statement {
		return suffixtree.TokenValue(n.Fingerprint)
	}

	return suffixtree.TokenValue(n.Type)
}

// NewSyntheticFileNode creates a synthetic node representing an entire file.
// This is used for file-level duplicate detection where we want to match
// entire files rather than specific code fragments.
//

func NewSyntheticFileNode(filename string, size int) *Node {
	return &Node{
		Filename: InternFilename(filename),
		Pos:      0,
		End:      int32(size),
		Type:     1,
		// Owns and Children intentionally omitted - will be set later
	}
}

type Match struct {
	Hash  string
	Frags [][]*Node
}

func Serialize(n *Node) []*Node {
	return SerializeWithMaxChildren(n, maxChildrenSerial)
}

// SerializeWithMaxChildren serializes a node tree with a caller-specified
// maximum children cap. This allows the job layer to thread config.MaxChildrenSerial
// into the serialization without a global variable.
func SerializeWithMaxChildren(n *Node, maxChildren int) []*Node {
	if maxChildren <= 0 {
		maxChildren = maxChildrenSerial
	}

	arena := make([]Node, countSerializedNodes(n, maxChildren))
	stream := make([]*Node, 0, len(arena))

	s := nodeSerializer{arena: arena, stream: stream}
	s.serial(n, maxChildren)

	return s.stream
}

// nodeSerializer writes shallow node copies into a pre-counted arena instead
// of allocating one Node per emitted token. The arena index always equals the
// stream length, so the serializer needs no separate cursor.
//
// The tree must not be mutated between countSerializedNodes and serial —
// both are invoked back-to-back inside SerializeWithMaxChildren, which is the
// only supported entry point.
type nodeSerializer struct {
	arena  []Node
	stream []*Node
}

func (s *nodeSerializer) serial(n *Node, maxChildren int) int {
	// Shallow-copy the node into the arena so mutations (fingerprinting, Owns
	// counting) never corrupt the original tree. This makes Serialize
	// idempotent and safe for concurrent access to cached trees.
	node := &s.arena[len(s.stream)]
	*node = Node{
		Children:             n.Children,
		Filename:             n.Filename,
		Name:                 n.Name,
		VarType:              n.VarType,
		Type:                 n.Type,
		Pos:                  n.Pos,
		End:                  n.End,
		Owns:                 n.Owns,
		Fingerprint:          n.Fingerprint,
		EnclosingReturnArity: n.EnclosingReturnArity,
		Statement:            n.Statement,
		InterfaceMethod:      n.InterfaceMethod,
		IsAlias:              n.IsAlias,
		GoSnippet:            n.GoSnippet,
	}
	s.stream = append(s.stream, node)

	if n.Statement {
		// Statement-level tokenization: fingerprint the entire subtree into
		// one composite value so the suffix tree matches at statement granularity.
		// Children remain in memory for classification/actionability, and the
		// statement children of nested blocks (loop/if/switch bodies, case
		// clauses, else-if chain links) are ADDITIONALLY emitted as their own
		// statement tokens so clones that diverge inside nested blocks stay
		// detectable (see serialNestedStatements). GenDecl specs stay
		// composite-only: a single-spec declaration would otherwise emit two
		// tokens for one source statement.
		//
		// The fingerprint is stored in the Fingerprint field, NOT in Type, so
		// that DecodeBaseType(Type) still returns the correct base AST type for
		// actionability analysis.
		node.Fingerprint = fingerprintSubtree(n)
		node.Owns = 0

		return 1 + s.serialNestedStatements(n, maxChildren)
	}

	var count int

	// Mirrors countSerializedNodes exactly: children with index > maxChildren
	// are skipped (i.e. at most maxChildren+1 children are visited).
	for i, child := range n.Children {
		if i > maxChildren {
			break
		}

		count += s.serial(child, maxChildren)
	}

	node.Owns = int32(count) // #nosec G115 -- Child count bounded by maxChildren

	return int(node.Owns) + 1
}

// serialNestedStatements emits the statement tokens hidden inside a composite
// statement: direct statement-atom children (e.g. `else if` chain links,
// which the Go transformer flags as statements) plus the statement children
// of nested block containers (for/if/switch bodies via their BlockStmt,
// whose own children recurse through serial). Without this descent, two
// composite statements sharing leading statements but diverging deeper
// inside produce different composite fingerprints and zero matching tokens —
// the loop-skeleton false-negative class. With it, the shared interior
// statements enter the suffix tree and match at statement granularity.
//
// GenDecl children (ValueSpec/TypeSpec) are deliberately NOT emitted: a
// single-spec `var x T = v` declaration would contribute two tokens for one
// source statement (the spec span equals the GenDecl span), inflating
// threshold counts without adding recall. Declaration specs remain covered
// by the GenDecl composite fingerprint alone.
//
// Mirrors countSerializedNodes exactly (arena pre-count).
func (s *nodeSerializer) serialNestedStatements(n *Node, maxChildren int) int {
	count := 0

	for i, child := range n.Children {
		if i > maxChildren {
			break
		}

		if child.Statement {
			if DecodeBaseType(n.Type) == genDeclNodeType {
				continue
			}

			count += s.serial(child, maxChildren)

			continue
		}

		if IsStatementContainer(child.Type) {
			for j, grandChild := range child.Children {
				if j > maxChildren {
					break
				}

				if grandChild.Statement {
					count += s.serial(grandChild, maxChildren)
				}
			}
		}
	}

	return count
}

// countSerializedNodes returns the exact number of nodes serial() will emit
// for the subtree, so the arena and stream can be allocated once at the
// final size. It must traverse with identical semantics: a statement node
// emits itself plus its nested statement tokens (serialNestedStatements),
// GenDecl spec children are skipped, children beyond index maxChildren are
// skipped.
func countSerializedNodes(n *Node, maxChildren int) int {
	if n.Statement {
		count := 1

		if DecodeBaseType(n.Type) != genDeclNodeType {
			count += countNestedStatementTokens(n, maxChildren)
		}

		return count
	}

	count := 1

	for i := range n.Children {
		//art-dupl:accept guard idiom shared across helpers (2026-10-16 self-scan)
		if i > maxChildren {
			break
		}

		count += countSerializedNodes(n.Children[i], maxChildren)
	}

	return count
}

// countNestedStatementTokens mirrors the traversal of serialNestedStatements
// (excluding the GenDecl guard, which its only caller applies). Kept as a
// separate helper so the statement branch of countSerializedNodes stays
// readable; the traversal MUST stay in lockstep with serialNestedStatements.
func countNestedStatementTokens(n *Node, maxChildren int) int {
	count := 0

	for i, child := range n.Children {
		if i > maxChildren {
			break
		}

		if child.Statement {
			count += countSerializedNodes(child, maxChildren)

			continue
		}

		if IsStatementContainer(child.Type) {
			for j, grandChild := range child.Children {
				if j > maxChildren {
					break
				}

				if grandChild.Statement {
					count += countSerializedNodes(grandChild, maxChildren)
				}
			}
		}
	}

	return count
}

// Node type constants pinned from syntax/golang/nodetypes.go (the packages
// cannot share the iota block because golang imports syntax). The pinned
// values are guarded by TestPinnedNodeTypeConstants in syntax/golang, and the
// values must stay unused by syntax/templ's parallel raw enum.
const (
	genDeclNodeType   int32 = 24 // golang.GenDecl
	blockStmtNodeType int32 = 6  // golang.BlockStmt

	// templElseStatementNodeType pins syntax/templ.ComponentElseStatement
	// (100, deliberately above the golang 0-53 node-type range so no Go type
	// can collide with this check). Templ else branches are statement
	// containers with the same serializer semantics as the Go BlockStmt.
	templElseStatementNodeType int32 = 100
)

// IsStatementContainer reports whether a non-statement child node is a block
// whose statement children the serializer emits as individual statement
// tokens after the parent composite statement token.
//
// BlockStmt qualifies for Go files and the templ else container for templ
// files: every statement in the unified tree hangs either directly off a
// statement atom (else-if chain links, GenDecl specs, templ GoCode blocks) or
// off a statement container (function/for/if/switch/select bodies, else
// blocks). CaseClause and CommClause nodes are themselves marked as statement
// atoms by the Go transformer, so their bodies are reached through the direct
// statement-child branch, not through this container check.
func IsStatementContainer(nodeType int32) bool {
	return nodeType == blockStmtNodeType || nodeType == templElseStatementNodeType
}

// fingerprintSubtree hashes the pre-order Type sequence of a node and all its
// descendants into a single int32 using FNV-1a. This produces a deterministic,
// order-sensitive composite token representing one complete statement.
//
// The function reads original Type values set during trans() (which already
// include semantic encoding: alpha-normalized identifiers, literal values,
// operator hashes). Two statements with identical semantic content produce
// identical fingerprints, enabling Type 1/Type 2 clone detection at statement
// granularity.
func fingerprintSubtree(n *Node) int32 {
	return int32(fingerprintSubtreeInto(n, fnvOffset32))
}

func fingerprintSubtreeInto(n *Node, hash uint32) uint32 {
	hash = fnvStep32(hash, uint32(n.Type))

	for _, child := range n.Children {
		hash = fingerprintSubtreeInto(child, hash)
	}

	return hash
}

func fnvStep32(hash, value uint32) uint32 {
	return (hash ^ value) * fnvPrime32
}

// FindSyntaxUnits finds all complete syntax units in the match group and returns them
// with the corresponding hash.
func FindSyntaxUnits(data []*Node, m suffixtree.Match, threshold int) Match {
	if len(m.Ps) == 0 {
		return Match{}
	}

	firstSeq := data[m.Ps[0] : m.Ps[0]+m.Len]
	indexes := trimSubsumedIndexes(getUnitsIndexes(firstSeq, threshold), firstSeq)

	// Statement-level threshold: when the match contains statement tokens,
	// require at least `threshold` statements. In legacy mode (no statement
	// tokens), the per-node threshold check in getUnitsIndexes is sufficient.
	if len(indexes) > 0 && firstSeq[indexes[0]].Statement && len(indexes) < threshold {
		return Match{}
	}

	// When a matched file uses statement-level tokenization but the match
	// falls entirely in the non-statement portion (structural wrappers like
	// FuncDecl/File), the legacy Owns-based indexes are not meaningful clone
	// units — skip them. Only applies to Go files; templ files may have
	// non-statement component declarations that are valid clone units.
	//
	// The check must cover EVERY fragment position, not just the first
	// (issue #11): a match whose first fragment sits in a .templ file used
	// to admit sibling fragments that are non-statement fragments inside
	// statement-bearing Go files — one-line func params riding templ
	// expression fragments into mixed-parser mega-groups. Templ membership
	// must never lower the effective unit bar for Go members.
	if len(indexes) > 0 && !firstSeq[indexes[0]].Statement &&
		anyFragUnitIsNonStatementGo(data, m, indexes) {
		return Match{}
	}

	if len(indexes) > 0 && len(m.Ps) > 1 {
		indexes = validateOwnershipConsistency(data, m, firstSeq, indexes)
	}

	if len(indexes) == 0 || isCyclic(indexes, firstSeq) || spansMultipleFiles(indexes, firstSeq) {
		return Match{}
	}

	return buildMatch(data, m, firstSeq, indexes)
}

// Unique removes duplicate entries from a group of syntax nodes based on file and range.
// Two clones are considered duplicates if they have the same filename and the same range (start-end).
func Unique(group [][]*Node) [][]*Node {
	type rangeKey struct {
		filename string
		start    int
		end      int
	}

	seen := make(map[rangeKey]struct{})

	var newGroup [][]*Node

	for _, seq := range group {
		if len(seq) == 0 {
			continue
		}

		first := seq[0]
		last := seq[len(seq)-1]

		key := rangeKey{filename: first.Filename, start: int(first.Pos), end: int(last.End)}
		if _, exists := seen[key]; !exists {
			seen[key] = struct{}{}

			newGroup = append(newGroup, seq)
		}
	}

	return newGroup
}

// CountUniqueFiles returns the number of unique files in a clone group.
func CountUniqueFiles(group [][]*Node) int {
	uniqueFiles := make(map[string]bool)

	for _, seq := range group {
		if len(seq) > 0 {
			uniqueFiles[seq[0].Filename] = true
		}
	}

	return len(uniqueFiles)
}
