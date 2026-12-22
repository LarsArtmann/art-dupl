package suffixtree

import (
	"context"
	"slices"
	"testing"
)

// The threshold is inclusive, and the search reads the token before each
// occurrence to tell a clone from a repeat. Both facts are pinned here where
// each matters: a clone of exactly the threshold's length, and an occurrence
// that ends at the last token. Two survivors of the mutation run of
// 2026-12-22 asked for these tests.

func boundaryTokens(values ...TokenValue) []Token {
	tokens := make([]Token, 0, len(values))
	for _, v := range values {
		tokens = append(tokens, &testToken{val: int(v)})
	}

	return tokens
}

// matchesOf builds a tree from the values and returns the matches of one
// search, each with sorted positions, shortest length first.
func matchesOf(t *testing.T, values []TokenValue, threshold int) []Match {
	t.Helper()

	tree := New()
	mustUpdate(tree, boundaryTokens(values...)...)

	matches := collectMatches(tree.FindDuplOver(context.Background(), threshold))
	for _, m := range matches {
		slices.Sort(m.Ps)
	}

	slices.SortFunc(matches, func(a, b Match) int {
		if a.Len != b.Len {
			return int(a.Len - b.Len)
		}

		return slices.Compare(a.Ps, b.Ps)
	})

	return matches
}

func sameMatches(a, b []Match) bool {
	return slices.EqualFunc(a, b, func(x, y Match) bool {
		return x.Len == y.Len && slices.Equal(x.Ps, y.Ps)
	})
}

func TestFindDuplOverReportsACloneOfExactlyTheThresholdLength(t *testing.T) {
	// a b c d x a b c d: the only repeated run of four or more tokens is
	// a b c d, at 0 and 5.
	got := matchesOf(t, []TokenValue{1, 2, 3, 4, 9, 1, 2, 3, 4}, 4)
	want := []Match{{Ps: []Pos{0, 5}, Len: 4}}

	if !sameMatches(got, want) {
		t.Fatalf("a clone of exactly the threshold length: got %v, want %v", got, want)
	}
}

func TestFindDuplOverAtThresholdOneReadsTheTokenBeforeTheLastOne(t *testing.T) {
	// a b a b: "a" and "a b" start at 0 and 2. "b" starts at 1 and 3 and is
	// not a clone, because both occurrences follow the same token; the
	// second one ends at the last token.
	got := matchesOf(t, []TokenValue{1, 2, 1, 2}, 1)
	want := []Match{{Ps: []Pos{0, 2}, Len: 1}, {Ps: []Pos{0, 2}, Len: 2}}

	if !sameMatches(got, want) {
		t.Fatalf("threshold 1 on a b a b: got %v, want %v", got, want)
	}
}
