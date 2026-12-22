package syntax

import (
	"cmp"
	"slices"
)

// SortGroupFragments orders a group's fragments by file and position, the
// one order in which every consumer sees a group. The first clone decides
// what the statistics report says about a group, and the search delivers
// fragments in the order its workers finish: on kubernetes (2026-12-22) the
// sequential search and sixteen search workers disagreed on one group. An
// empty fragment sorts last.
func SortGroupFragments(frags [][]*Node) {
	slices.SortFunc(frags, func(a, b []*Node) int {
		if len(a) == 0 || len(b) == 0 {
			return cmp.Compare(emptyFragmentRank(a), emptyFragmentRank(b))
		}

		return cmp.Or(
			cmp.Compare(a[0].Filename, b[0].Filename),
			cmp.Compare(a[0].Pos, b[0].Pos),
			cmp.Compare(a[len(a)-1].End, b[len(b)-1].End),
			cmp.Compare(len(a), len(b)),
		)
	})
}

// emptyFragmentRank orders an empty fragment after every other fragment.
func emptyFragmentRank(frag []*Node) int {
	if len(frag) == 0 {
		return 1
	}

	return 0
}
