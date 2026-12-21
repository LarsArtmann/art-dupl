package syntax

import "github.com/LarsArtmann/art-dupl/suffixtree"

type Match struct {
	Hash  string
	Frags [][]*Node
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
