package day08ai_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/roessland/advent-of-code/2025/day-08/day08"
	"github.com/roessland/advent-of-code/2025/day-08/day08ai"
	"github.com/stretchr/testify/require"
)

func TestPart1Ex(t *testing.T) {
	input := day08.ReadInput("input-ex1.txt")

	require.Equal(t, 40, day08ai.Part1(day08ai.NewPoints(input), 10))
}

func TestPart1(t *testing.T) {
	input := day08.ReadInput("input.txt")

	require.Equal(t, 79056, day08ai.Part1(day08ai.NewPoints(input), 1000))
}

func TestPart2Ex(t *testing.T) {
	input := day08.ReadInput("input-ex1.txt")

	require.Equal(t, 25272, day08ai.Part2(day08ai.NewPoints(input)))
}

func TestPart2(t *testing.T) {
	input := day08.ReadInput("input.txt")

	require.Equal(t, 4639477, day08ai.Part2(day08ai.NewPoints(input)))
}

type generator struct {
	name string
	gen  func(rng *rand.Rand, n int) [][]int
}

var generators = []generator{
	{"uniform", func(rng *rand.Rand, n int) [][]int {
		pts := make([][]int, n)
		for i := range pts {
			pts[i] = []int{rng.IntN(100000), rng.IntN(100000), rng.IntN(100000)}
		}
		return pts
	}},
	{"clustered", func(rng *rand.Rand, n int) [][]int {
		centers := make([][]int, 5)
		for i := range centers {
			centers[i] = []int{rng.IntN(90000), rng.IntN(90000), rng.IntN(90000)}
		}
		pts := make([][]int, n)
		for i := range pts {
			c := centers[rng.IntN(len(centers))]
			pts[i] = []int{c[0] + rng.IntN(3000), c[1] + rng.IntN(3000), c[2] + rng.IntN(3000)}
		}
		return pts
	}},
	{"coplanar", func(rng *rand.Rand, n int) [][]int {
		pts := make([][]int, n)
		for i := range pts {
			pts[i] = []int{rng.IntN(100000), 777, rng.IntN(100000)}
		}
		return pts
	}},
}

func TestMatchesReferenceOnRandomInputs(t *testing.T) {
	for _, g := range generators {
		for _, n := range []int{8, 20, 100, 500, 1000, 2000} {
			t.Run(fmt.Sprintf("%s/%d", g.name, n), func(t *testing.T) {
				rng := rand.New(rand.NewPCG(uint64(n), 8))
				input := g.gen(rng, n)

				require.Equal(t, day08.Part2(input), day08ai.Part2(day08ai.NewPoints(input)))
				for _, numConns := range []int{1, n / 4, n / 2} {
					require.Equal(t, day08.Part1(input, numConns), day08ai.Part1(day08ai.NewPoints(input), numConns), "numConns=%d", numConns)
				}
			})
		}
	}
}
