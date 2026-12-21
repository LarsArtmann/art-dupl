package suffixtree

import (
	"context"
	"runtime"
	"testing"
)

// walkAllocThreshold is the duplicate length the walk benchmark looks for.
const walkAllocThreshold = 10

// sinkPositions keeps the result of a measured getAll call alive, so the
// compiler cannot drop the call.
var sinkPositions []Pos

// shiftTokens returns a copy of the letters with every one moved by shift
// places in the alphabet, so a shifted block shares no token sequence with
// the block it came from.
func shiftTokens(tokens []Token, shift rune) []Token {
	shifted := make([]Token, 0, len(tokens))

	for _, token := range tokens {
		value, ok := token.(char)
		if !ok {
			panic("the benchmark tokens are letters")
		}

		shifted = append(shifted, char('a'+(rune(value)-'a'+shift)%26))
	}

	return shifted
}

// BenchmarkWalkTransAllocs measures the allocations of one full walk of
// walkTrans over a tree with two separate duplicated blocks. The walk
// acquires one pooled contextList per state, allocates one position slice
// per leaf, and concatenates the positions into a Match at every state that
// emits one, so allocs/match says what the walk spends per reported clone.
// Requested by three reports of 2026-08-16, built 2026-12-21.
func BenchmarkWalkTransAllocs(b *testing.B) {
	for _, size := range []int{500, 2000} {
		b.Run("tokens_"+itoa(size), func(b *testing.B) {
			block := genTokenSequence(size / 5)
			other := shiftTokens(block, 13)
			data := make([]Token, 0, 5*len(block)+2)
			data = append(data, block...)
			data = append(data, block...)
			data = append(data, char(0))
			data = append(data, other...)
			data = append(data, other...)
			data = append(data, char(1))

			tree := New()
			mustUpdate(tree, data...)

			matches := 0
			for range tree.FindDuplOver(context.Background(), walkAllocThreshold) {
				matches++
			}

			b.ResetTimer()
			b.ReportAllocs()

			var before, after runtime.MemStats

			runtime.ReadMemStats(&before)

			for range b.N {
				for range tree.FindDuplOver(context.Background(), walkAllocThreshold) {
				}
			}

			runtime.ReadMemStats(&after)

			b.StopTimer()
			b.ReportMetric(float64(matches), "matches")
			b.ReportMetric(float64(after.Mallocs-before.Mallocs)/float64(b.N*matches), "allocs/match")
		})
	}
}

// BenchmarkStackBufferFallback measures contextList.getAll on both sides of
// the stack buffer threshold: with at most maxStackKeys keys the key list
// lives in a stack array, above it the fallback allocates one. Each key
// holds one position, so the result slice is the only other allocation:
// one allocs/op up to the threshold, two above it.
func BenchmarkStackBufferFallback(b *testing.B) {
	for _, size := range []int{1, 8, maxStackKeys, maxStackKeys + 1, 2 * maxStackKeys} {
		b.Run("keys_"+itoa(size), func(b *testing.B) {
			list := &contextList{lists: make(map[TokenValue][]Pos, size)}
			for key := range size {
				list.lists[TokenValue(key)] = []Pos{Pos(key)}
			}

			b.ResetTimer()
			b.ReportAllocs()

			for range b.N {
				sinkPositions = list.getAll()
			}
		})
	}
}

// BenchmarkContextListPool measures one acquire-and-release cycle of the
// contextList pool at three walk depths (the walk holds one contextList per
// recursion level), against an unpooled contextList at each level. Zero
// allocs/op on the pooled side means every acquisition hit the pool.
func BenchmarkContextListPool(b *testing.B) {
	for _, depth := range []int{1, 16, 256} {
		b.Run("pooled_depth_"+itoa(depth), func(b *testing.B) {
			held := make([]*contextList, depth)

			b.ResetTimer()
			b.ReportAllocs()

			for range b.N {
				for i := range depth {
					held[i] = acquireContextList()
				}

				for i := depth - 1; i >= 0; i-- {
					releaseContextList(held[i])
				}
			}
		})

		b.Run("unpooled_depth_"+itoa(depth), func(b *testing.B) {
			held := make([]*contextList, depth)

			b.ResetTimer()
			b.ReportAllocs()

			for range b.N {
				for i := range depth {
					held[i] = &contextList{lists: make(map[TokenValue][]Pos, 4)}
				}

				for i := depth - 1; i >= 0; i-- {
					clear(held[i].lists)
				}
			}
		})
	}
}
