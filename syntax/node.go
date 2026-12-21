package syntax

import "github.com/LarsArtmann/art-dupl/suffixtree"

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
