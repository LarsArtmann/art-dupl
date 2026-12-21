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
