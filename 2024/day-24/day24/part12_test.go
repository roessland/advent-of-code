package day24

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	assert.Equal(t, 56278503604006, Part1(ReadInput("input.txt")))
}
