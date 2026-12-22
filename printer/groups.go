package printer

import (
	"cmp"
	"slices"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/syntax"
)

// GetCloneSize returns the token count of the first clone in a group.
// Returns 0 if the group is empty or has no fragments.
func GetCloneSize(group [][]*syntax.Node) int {
	if len(group) > 0 {
		return len(group[0])
	}

	return 0
}

// BuildCloneGroups builds a map of hash to clone groups from matches. The
// fragments of a group are then ordered by file and position, so a parallel
// search, which delivers matches in the order its workers finish, changes
// nothing a consumer sees.
func BuildCloneGroups(duplChan <-chan syntax.Match) map[string][][]*syntax.Node {
	groups := make(map[string][][]*syntax.Node)
	for dupl := range duplChan {
		groups[dupl.Hash] = append(groups[dupl.Hash], dupl.Frags...)
	}

	for _, frags := range groups {
		syntax.SortGroupFragments(frags)
	}

	return groups
}

// cloneRange represents the byte range of a single clone fragment in a file.
type cloneRange struct {
	filename string
	start    int32
	end      int32
}

// EliminateOverlaps removes clone fragments that are fully contained within
// larger fragments from other groups. The suffix tree emits at every internal
// node, producing nested matches — a 50-token clone also yields 15-token
// sub-clones. This function suppresses those redundant sub-clones.
//
// Algorithm: process fragments largest-first, accept each unless its range
// is strictly contained within an already-accepted fragment's range.
//
// The order is total (token count, file, start, end, group hash, position
// in the group), so neither the walk order of the groups map nor the arrival
// order of the matches decides anything. An unstable sort leaves a tie in
// input order, and two fragments with the same token count and the same
// start are a tie unless the end decides: the one that ends first goes first,
// the other does not fit inside it, and both are kept.
func EliminateOverlaps(groups map[string][][]*syntax.Node) map[string][][]*syntax.Node {
	type fragRef struct {
		hash string
		idx  int
		rng  cloneRange
		size int
	}

	var allFrags []fragRef

	for hash, frags := range groups {
		for i, frag := range frags {
			if len(frag) == 0 {
				continue
			}

			first := frag[0]
			last := frag[len(frag)-1]
			allFrags = append(allFrags, fragRef{
				hash: hash,
				idx:  i,
				rng: cloneRange{
					filename: first.Filename,
					start:    first.Pos,
					end:      last.End,
				},
				size: len(frag),
			})
		}
	}

	slices.SortFunc(allFrags, func(a, b fragRef) int {
		return cmp.Or(
			cmp.Compare(b.size, a.size),
			cmp.Compare(a.rng.filename, b.rng.filename),
			cmp.Compare(a.rng.start, b.rng.start),
			cmp.Compare(a.rng.end, b.rng.end),
			cmp.Compare(a.hash, b.hash),
			cmp.Compare(a.idx, b.idx),
		)
	})

	accepted := make(map[string][]cloneRange)
	rejected := make(map[string]map[int]bool)

	for _, fr := range allFrags {
		if isContained(fr.rng, accepted[fr.rng.filename]) {
			if rejected[fr.hash] == nil {
				rejected[fr.hash] = make(map[int]bool)
			}

			rejected[fr.hash][fr.idx] = true
		} else {
			accepted[fr.rng.filename] = append(accepted[fr.rng.filename], fr.rng)
		}
	}

	result := make(map[string][][]*syntax.Node)

	for hash, frags := range groups {
		rej := rejected[hash]

		var kept [][]*syntax.Node

		for i, frag := range frags {
			if !rej[i] {
				kept = append(kept, frag)
			}
		}

		if len(kept) > 0 {
			result[hash] = kept
		}
	}

	return result
}

// isContained checks if rng is strictly inside any of the accepted ranges.
// Identical ranges (same start AND end) are NOT considered contained —
// they represent different hash views of the same code and should both be kept.
func isContained(rng cloneRange, accepted []cloneRange) bool {
	for _, acc := range accepted {
		if rng.start >= acc.start && rng.end <= acc.end {
			if rng.start == acc.start && rng.end == acc.end {
				continue
			}

			return true
		}
	}

	return false
}

// ComputeUniqueCounts calculates unique file counts for each clone group.
func ComputeUniqueCounts(groups map[string][][]*syntax.Node) map[string]int {
	uniqueCounts := make(map[string]int)
	for k, v := range groups {
		uniqueCounts[k] = syntax.CountUniqueFiles(v)
	}

	return uniqueCounts
}

// SortCloneGroupKeys sorts clone group hashes based on specified criteria.
// Ties fall back to the hash (ascending): groups compare equal on a criterion
// all the time (two groups of the same size), and without the fallback the
// unstable sort left ties in map-iteration order, so two identical --all runs
// printed tied groups in different orders. Hash order is also the order for
// unknown criteria.
func SortCloneGroupKeys(
	keys []string,
	sortBy config.SortCriteria,
	groups map[string][][]*syntax.Node,
	uniqueCounts map[string]int,
) {
	hashOrder := func(_, _ string) int { return 0 }

	var primary func(a, b string) int

	switch sortBy {
	case config.SortByOccurrence:
		primary = func(a, b string) int { return cmp.Compare(len(groups[b]), len(groups[a])) } // descending
	case config.SortByTotalTokens:
		tokens := groupTokenCounts(groups)
		primary = func(a, b string) int { return cmp.Compare(tokens[b], tokens[a]) } // descending
	case config.SortBySize:
		primary = func(a, b string) int { return cmp.Compare(GetCloneSize(groups[b]), GetCloneSize(groups[a])) } // descending
	case config.SortByHash:
		primary = hashOrder
	default:
		primary = hashOrder
	}

	slices.SortFunc(keys, then(primary, cmp.Compare))
}

// groupTokenCounts sums the tokens of every clone in each group. Counted once
// per sort instead of once per comparison.
func groupTokenCounts(groups map[string][][]*syntax.Node) map[string]int {
	tokens := make(map[string]int, len(groups))

	for key, group := range groups {
		total := 0

		for _, nodes := range group {
			total += len(nodes)
		}

		tokens[key] = total
	}

	return tokens
}
