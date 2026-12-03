//go:build goexperiment.simd

// Package agree checks that all fast implementations of AoC 2025 Day 8 give
// the same answers as the reference solution and as a simple O(n²) oracle.
package agree

import (
	"math/rand/v2"
	"testing"

	"github.com/roessland/advent-of-code/2025/day-08/day08"
	"github.com/roessland/advent-of-code/2025/day-08/day08ai"
	"github.com/roessland/advent-of-code/2025/day-08/day08aiopt"
	"github.com/roessland/advent-of-code/2025/day-08/day08aisimd"
	"github.com/roessland/advent-of-code/2025/day-08/day08aisimple"
	"github.com/stretchr/testify/require"
)

// An implementation converts its input once. The returned functions then solve
// the puzzle.
type implementation struct {
	name  string
	solve func(input [][]int) (part1 func(numConns int) int, part2 func() int)
}

var referenceImplementation = implementation{
	"day08",
	func(input [][]int) (func(int) int, func() int) {
		return func(k int) int { return day08.Part1(input, k) }, func() int { return day08.Part2(input) }
	},
}

var fastImplementations = []implementation{
	{
		"day08aisimple",
		func(input [][]int) (func(int) int, func() int) {
			return func(k int) int { return day08aisimple.Part1(input, k) }, func() int { return day08aisimple.Part2(input) }
		},
	},
	{
		"day08aiopt",
		func(input [][]int) (func(int) int, func() int) {
			return func(k int) int { return day08aiopt.Part1(input, k) }, func() int { return day08aiopt.Part2(input) }
		},
	},
	{
		"day08ai",
		func(input [][]int) (func(int) int, func() int) {
			pts := day08ai.NewPoints(input)
			return func(k int) int { return day08ai.Part1(pts, k) }, func() int { return day08ai.Part2(pts) }
		},
	},
	{
		"day08aisimd",
		func(input [][]int) (func(int) int, func() int) {
			pts := day08aisimd.NewPoints(input)
			return func(k int) int { return day08aisimd.Part1(pts, k) }, func() int { return day08aisimd.Part2(pts) }
		},
	},
}

const numKinds = 8

// problem builds n boxes of one of numKinds shapes. extentBits sets the size
// of the bounding box to 2^(4+extentBits%26) - 1. The largest box keeps each
// squared distance below 2^63.
func problem(seed uint64, n int, kind uint8, extentBits uint8) [][]int {
	rng := rand.New(rand.NewPCG(seed, 8))
	extent := 1<<(4+extentBits%26) - 1
	offset := rng.IntN(1_000_000) - 500_000
	coord := func(limit int) int { return offset + rng.IntN(limit+1) }

	pts := make([][]int, n)
	switch kind % numKinds {
	case 0: // uniform
		for i := range pts {
			pts[i] = []int{coord(extent), coord(extent), coord(extent)}
		}
	case 1: // a few clusters
		centers := make([][]int, 1+rng.IntN(7))
		for i := range centers {
			centers[i] = []int{rng.IntN(extent + 1), rng.IntN(extent + 1), rng.IntN(extent + 1)}
		}
		spread := max(extent/20, 1)
		for i := range pts {
			c := centers[rng.IntN(len(centers))]
			pts[i] = []int{
				offset + min(c[0]+rng.IntN(spread), extent),
				offset + min(c[1]+rng.IntN(spread), extent),
				offset + min(c[2]+rng.IntN(spread), extent),
			}
		}
	case 2: // one flat axis
		for i := range pts {
			pts[i] = []int{coord(extent), offset + 7, coord(extent)}
		}
	case 3: // one line
		for i := range pts {
			pts[i] = []int{offset + 7, coord(extent), offset + 9}
		}
	case 4: // two clusters that are far apart
		near := max(extent/50, 1)
		for i := range pts {
			if i%2 == 0 {
				pts[i] = []int{coord(near), coord(near), coord(near)}
			} else {
				pts[i] = []int{offset + extent - rng.IntN(near+1), offset + extent - rng.IntN(near+1), offset + extent - rng.IntN(near+1)}
			}
		}
	case 5: // a thin slab
		thin := max(extent/100, 1)
		for i := range pts {
			pts[i] = []int{coord(extent), coord(extent), coord(thin)}
		}
	case 6: // many boxes at the same few places
		for i := range pts {
			pts[i] = []int{coord(3), coord(3), coord(3)}
		}
	case 7: // a dense core and a few outliers
		core := max(extent/30, 1)
		for i := range pts {
			if rng.IntN(10) == 0 {
				pts[i] = []int{coord(extent), coord(extent), coord(extent)}
			} else {
				pts[i] = []int{coord(core), coord(core), coord(core)}
			}
		}
	}
	return pts
}

// connections maps a fuzz value to a number of connections. Half of the
// values give a number of the same size as the puzzle's, and half give any
// number up to all pairs.
func connections(n int, k uint32) int {
	total := n * (n - 1) / 2
	if k&1 == 0 {
		return 1 + int(k>>1)%min(total, 2*n)
	}
	return 1 + int(k>>1)%total
}

// check runs each fast implementation on one problem. A fast implementation
// must not panic on any problem. It must give the oracle's answer when that
// answer does not depend on tie-breaking.
func check(t *testing.T, seed uint64, n int, kind, extentBits uint8, k uint32) {
	t.Helper()
	input := problem(seed, n, kind, extentBits)
	numConns := connections(n, k)

	wantA, wantB, unique := primLongestEdge(input)
	want2 := input[wantA][0] * input[wantB][0]
	want1, ok := closestPairsProduct(input, numConns)

	for _, impl := range fastImplementations {
		part1, part2 := impl.solve(input)
		got2 := part2()
		got1 := part1(numConns)
		if unique {
			require.Equal(t, want2, got2, "%s part 2: seed=%d n=%d kind=%d extentBits=%d", impl.name, seed, n, kind, extentBits)
		}
		if ok {
			require.Equal(t, want1, got1, "%s part 1: seed=%d n=%d kind=%d extentBits=%d numConns=%d", impl.name, seed, n, kind, extentBits, numConns)
		}
	}
}

func FuzzImplementationsAgree(f *testing.F) {
	for kind := range uint8(numKinds) {
		for _, n := range []uint16{0, 1, 5, 17, 150, 997} {
			f.Add(uint64(kind)*31+uint64(n), n, kind, uint8(13), uint32(n)*2)
			f.Add(uint64(kind)*17+uint64(n), n, kind, uint8(2), uint32(n)*2+1)
		}
	}
	f.Fuzz(func(t *testing.T, seed uint64, n uint16, kind, extentBits uint8, k uint32) {
		check(t, seed, 3+int(n)%1200, kind, extentBits, k)
	})
}

// FuzzLargerProblems is FuzzImplementationsAgree with more boxes, for the
// cases that need many cells and many batches of pairs.
func FuzzLargerProblems(f *testing.F) {
	for kind := range uint8(numKinds) {
		f.Add(uint64(kind), uint16(2000), kind, uint8(13), uint32(kind))
	}
	f.Fuzz(func(t *testing.T, seed uint64, n uint16, kind, extentBits uint8, k uint32) {
		check(t, seed, 1200+int(n)%2800, kind, extentBits, k)
	})
}

// TestRandomSweep runs a fixed set of problems, so that a plain test run
// covers every shape and many sizes.
func TestRandomSweep(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range 300 {
		seed := rng.Uint64()
		n := 3 + rng.IntN(400)
		kind := uint8(i % numKinds)
		extentBits := uint8(rng.IntN(26))
		k := rng.Uint32()
		t.Run("", func(t *testing.T) { check(t, seed, n, kind, extentBits, k) })
	}
}

func TestOracleMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for i := range 100 {
		n := 4 + rng.IntN(120)
		input := problem(rng.Uint64(), n, uint8(i%numKinds), 13)
		numConns := connections(n, rng.Uint32())

		if a, b, unique := primLongestEdge(input); unique {
			require.Equal(t, day08.Part2(input), input[a][0]*input[b][0])
		}
		if want, ok := closestPairsProduct(input, numConns); ok {
			require.Equal(t, day08.Part1(input, numConns), want)
		}
	}
}

// TestLargest runs boxes in numbers above the limits of a 16-bit index, with
// the oracle as the reference.
func TestLargest(t *testing.T) {
	if testing.Short() {
		t.Skip("the oracle takes seconds")
	}
	for _, n := range []int{1 << 15, 40000} {
		input := problem(5, n, 0, 13)
		a, b, unique := primLongestEdge(input)
		require.True(t, unique)
		want1, ok := closestPairsProduct(input, 1000)
		require.True(t, ok)
		for _, impl := range fastImplementations {
			part1, part2 := impl.solve(input)
			require.Equal(t, input[a][0]*input[b][0], part2(), "%s n=%d", impl.name, n)
			require.Equal(t, want1, part1(1000), "%s n=%d", impl.name, n)
		}
	}
}
