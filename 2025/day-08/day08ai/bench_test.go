package day08ai_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/roessland/advent-of-code/2025/day-08/day08"
	"github.com/roessland/advent-of-code/2025/day-08/day08ai"
)

// The benchmarks of day08ai start after the conversion to Points. The
// baseline benchmarks call package day08 with the same input.

func BenchmarkPart1(b *testing.B) {
	pts := day08ai.NewPoints(day08.ReadInput("input.txt"))
	b.ReportAllocs()
	for b.Loop() {
		day08ai.Part1(pts, 1000)
	}
}

func BenchmarkPart2(b *testing.B) {
	pts := day08ai.NewPoints(day08.ReadInput("input.txt"))
	b.ReportAllocs()
	for b.Loop() {
		day08ai.Part2(pts)
	}
}

func BenchmarkBaselinePart1(b *testing.B) {
	input := day08.ReadInput("input.txt")
	b.ReportAllocs()
	for b.Loop() {
		day08.Part1(input, 1000)
	}
}

func BenchmarkBaselinePart2(b *testing.B) {
	input := day08.ReadInput("input.txt")
	b.ReportAllocs()
	for b.Loop() {
		day08.Part2(input)
	}
}

// The scaling benchmarks use n uniform random boxes, and n connections in
// Part 1, as in the puzzle input.

var (
	sizes         = []int{500, 1000, 2000, 4000, 8000, 12000, 16000}
	baselineSizes = []int{500, 1000, 1500, 2000, 2500, 3000}
)

func uniformInput(n int) [][]int {
	return generators[0].gen(rand.New(rand.NewPCG(uint64(n), 8)), n)
}

func BenchmarkScalingPart1(b *testing.B) {
	for _, n := range sizes {
		pts := day08ai.NewPoints(uniformInput(n))
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				day08ai.Part1(pts, n)
			}
		})
	}
}

func BenchmarkScalingPart2(b *testing.B) {
	for _, n := range sizes {
		pts := day08ai.NewPoints(uniformInput(n))
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				day08ai.Part2(pts)
			}
		})
	}
}

func BenchmarkScalingBaselinePart1(b *testing.B) {
	for _, n := range baselineSizes {
		input := uniformInput(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				day08.Part1(input, n)
			}
		})
	}
}

func BenchmarkScalingBaselinePart2(b *testing.B) {
	for _, n := range baselineSizes {
		input := uniformInput(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				day08.Part2(input)
			}
		})
	}
}
