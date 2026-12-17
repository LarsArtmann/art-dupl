package printer

import (
	"cmp"
	"slices"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/domain"
)

// GroupMetrics extracts the four comparable dimensions from a clone group of
// any concrete type. The factory uses these accessors so the sort-criteria
// switch lives in exactly one place.
type GroupMetrics[T any] struct {
	Size    func(T) int
	Count   func(T) int
	SortKey func(T) string // hash or filename — the ascending sort key for SortByHash
}

// makeGroupComparator returns a comparison function (negative = a before b,
// zero = equal, positive = a after b) for slices.SortFunc. All four branches
// are expressed here so call sites never repeat the switch.
//
// Every primary criterion falls back to the group's sort key (hash or
// filename, ascending). Groups compare equal on the primary criterion all the
// time (two groups of the same size), and SortFunc is not stable: without the
// fallback, tied groups came out in map-iteration order, so two identical runs
// of --all printed them in different orders.
func makeGroupComparator[T any](sortBy config.SortCriteria, m GroupMetrics[T]) func(a, b T) int {
	bySize := func(a, b T) int { return cmp.Compare(m.Size(b), m.Size(a)) } // descending

	switch sortBy {
	case config.SortByOccurrence:
		return then(func(a, b T) int { return cmp.Compare(m.Count(b), m.Count(a)) }, bySortKey(m)) // descending
	case config.SortByHash:
		return bySortKey(m)
	case config.SortByTotalTokens:
		return then(
			func(a, b T) int { return cmp.Compare(m.Size(b)*m.Count(b), m.Size(a)*m.Count(a)) }, // descending
			bySortKey(m),
		)
	case config.SortBySize:
		return then(bySize, bySortKey(m))
	default: // future criteria keep size ordering rather than panicking
		return then(bySize, bySortKey(m))
	}
}

// then chains two comparators: the second decides only when the first ties.
func then[T any](first, next func(a, b T) int) func(a, b T) int {
	return func(a, b T) int {
		return cmp.Or(first(a, b), next(a, b))
	}
}

// bySortKey orders groups by their sort key ascending; empty keys sort last so
// they cannot destabilise the sort.
func bySortKey[T any](m GroupMetrics[T]) func(a, b T) int {
	return func(a, b T) int {
		ka, kb := m.SortKey(a), m.SortKey(b)

		return bySortKeyCompare(ka, kb)
	}
}

// bySortKeyCompare is the two-key form of bySortKey.
func bySortKeyCompare(ka, kb string) int {
	switch {
	case ka == kb:
		return 0
	case ka == "":
		return 1
	case kb == "":
		return -1
	default:
		return cmp.Compare(ka, kb)
	}
}

// sortGroupsByCriteria sorts a slice of clone groups in-place using the
// generic comparator factory.
func sortGroupsByCriteria[T any](groups []T, sortBy config.SortCriteria, m GroupMetrics[T]) {
	slices.SortFunc(groups, makeGroupComparator(sortBy, m))
}

// SortGroupClones returns a sorted copy of the clones in group: it pulls
// group.Clones, sorts it according to the variadic sortBy, and returns the
// result so callers don't have to repeat the local-variable + sort dance.
func SortGroupClones(group domain.ProcessedCloneGroup, sortBy ...config.SortCriteria) []domain.ProcessedClone {
	clones := group.Clones
	SortProcessedClonesByCriteria(clones, ExtractSortCriteria(sortBy...))

	return clones
}

// SortProcessedClonesByCriteria sorts individual clones within a group.
// Size/TotalTokens sort by TokenCount (descending). Occurrence/Hash are
// group-level properties identical for every clone, so they are no-ops here;
// within-group ordering falls back to filename/line (see byNameAndLineProcessed).
func SortProcessedClonesByCriteria(clones []domain.ProcessedClone, sortBy config.SortCriteria) {
	switch sortBy {
	case config.SortBySize, config.SortByTotalTokens:
		slices.SortFunc(clones, func(a, b domain.ProcessedClone) int {
			return cmp.Compare(b.TokenCount, a.TokenCount) // descending
		})
	case config.SortByOccurrence, config.SortByHash:
		// Intentionally a no-op: occurrence (group size) and hash are group-level
		// attributes that are identical for every clone within a single group, so
		// sorting individual occurrences by them has no defined order.
	}
}
