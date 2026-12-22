package syntax

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestSortGroupFragments(t *testing.T) {
	t.Parallel()

	fragment := func(filename string, start, end int32) []*Node {
		return []*Node{{Filename: filename, Pos: start, End: start}, {Filename: filename, Pos: end, End: end}}
	}

	lateFile := fragment("b.go", 5, 9)
	earlyPosition := fragment("a.go", 1, 4)
	sameStartLonger := fragment("a.go", 5, 20)
	sameStartShorter := fragment("a.go", 5, 8)

	frags := [][]*Node{lateFile, {}, sameStartLonger, earlyPosition, sameStartShorter}

	SortGroupFragments(frags)

	want := [][]*Node{earlyPosition, sameStartShorter, sameStartLonger, lateFile, {}}

	if !slices.EqualFunc(frags, want, slices.Equal) {
		t.Fatalf(
			"fragments sorted as %s; want a.go:1, then the two fragments at a.go:5, then b.go:5, then the empty one",
			describeFragmentOrder(frags),
		)
	}
}

func describeFragmentOrder(frags [][]*Node) string {
	parts := make([]string, 0, len(frags))

	for _, frag := range frags {
		if len(frag) == 0 {
			parts = append(parts, "empty")

			continue
		}

		parts = append(parts, fmt.Sprintf("%s:%d", frag[0].Filename, frag[0].Pos))
	}

	return strings.Join(parts, " ")
}
