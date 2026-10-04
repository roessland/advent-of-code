package day08_test

import (
	"testing"

	"github.com/roessland/advent-of-code/2025/day-08/day08"
	"github.com/stretchr/testify/require"
)

func TestPart1Ex(t *testing.T) {
	input := day08.ReadInput("input-ex1.txt")

	require.Equal(t, 40, day08.Part1(input, 10))
}

func TestPart1(t *testing.T) {
	input := day08.ReadInput("input.txt")

	require.Equal(t, 79056, day08.Part1(input, 1000))
}

func TestPart2Ex(t *testing.T) {
	input := day08.ReadInput("input-ex1.txt")

	require.Equal(t, 25272, day08.Part2(input))
}

func TestPart2(t *testing.T) {
	input := day08.ReadInput("input.txt")

	require.Equal(t, 4639477, day08.Part2(input))
}

func TestDistsSortedAscending(t *testing.T) {
	input := day08.ReadInput("input-ex1.txt")
	pairDists := day08.Dists(input)

	require.Len(t, pairDists, len(input)*(len(input)-1)/2)
	for i := 1; i < len(pairDists); i++ {
		require.LessOrEqual(t, pairDists[i-1].Dist2, pairDists[i].Dist2)
	}
}
