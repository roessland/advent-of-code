package day08aisimple_test

import (
	"testing"

	"github.com/roessland/advent-of-code/2025/day-08/day08"
	"github.com/roessland/advent-of-code/2025/day-08/day08aisimple"
)

func BenchmarkPart1(b *testing.B) {
	input := day08.ReadInput("input.txt")
	for b.Loop() {
		day08aisimple.Part1(input, 1000)
	}
}

func BenchmarkPart2(b *testing.B) {
	input := day08.ReadInput("input.txt")
	for b.Loop() {
		day08aisimple.Part2(input)
	}
}
