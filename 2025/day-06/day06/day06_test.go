package day06

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	require.Equal(t, 4277556, Part1(ReadInput("input-ex.txt")))
	require.Equal(t, 6172481852142, Part1(ReadInput("input.txt")))
}
