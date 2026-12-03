//go:build goexperiment.simd

package day08aisimd_test

import (
	"testing"

	"github.com/roessland/advent-of-code/2025/day-08/day08"
	"github.com/roessland/advent-of-code/2025/day-08/day08aisimd"
	"github.com/stretchr/testify/require"
)

func TestPart1Ex(t *testing.T) {
	input := day08.ReadInput("input-ex1.txt")

	require.Equal(t, 40, day08aisimd.Part1(day08aisimd.NewPoints(input), 10))
}

func TestPart1(t *testing.T) {
	input := day08.ReadInput("input.txt")

	require.Equal(t, 79056, day08aisimd.Part1(day08aisimd.NewPoints(input), 1000))
}

func TestPart2Ex(t *testing.T) {
	input := day08.ReadInput("input-ex1.txt")

	require.Equal(t, 25272, day08aisimd.Part2(day08aisimd.NewPoints(input)))
}

func TestPart2(t *testing.T) {
	input := day08.ReadInput("input.txt")

	require.Equal(t, 4639477, day08aisimd.Part2(day08aisimd.NewPoints(input)))
}
