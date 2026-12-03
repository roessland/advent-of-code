package day07

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	require.Equal(t, 21, Part1(ReadInput("input-ex.txt")))
	require.Equal(t, 1638, Part1(ReadInput("input.txt")))
}
