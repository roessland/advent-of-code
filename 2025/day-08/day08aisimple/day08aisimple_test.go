package day08aisimple_test

import (
	"testing"

	"github.com/roessland/advent-of-code/2025/day-08/day08"
	"github.com/roessland/advent-of-code/2025/day-08/day08aisimple"
	"github.com/stretchr/testify/require"
)

func TestPart1Ex(t *testing.T) {
	require.Equal(t, 40, day08aisimple.Part1(day08.ReadInput("input-ex1.txt"), 10))
}

func TestPart1(t *testing.T) {
	require.Equal(t, 79056, day08aisimple.Part1(day08.ReadInput("input.txt"), 1000))
}

func TestPart2Ex(t *testing.T) {
	require.Equal(t, 25272, day08aisimple.Part2(day08.ReadInput("input-ex1.txt")))
}

func TestPart2(t *testing.T) {
	require.Equal(t, 4639477, day08aisimple.Part2(day08.ReadInput("input.txt")))
}
