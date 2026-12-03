package day09

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	require.Equal(t, 50, Part1(ReadInput("input-ex.txt")))
	require.Equal(t, 4786902990, Part1(ReadInput("input.txt")))
}
