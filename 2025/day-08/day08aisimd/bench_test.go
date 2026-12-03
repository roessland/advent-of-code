//go:build goexperiment.simd

package day08aisimd_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/roessland/advent-of-code/2025/day-08/day08"
	"github.com/roessland/advent-of-code/2025/day-08/day08ai"
	"github.com/roessland/advent-of-code/2025/day-08/day08aisimd"
)

// The benchmarks start after the conversion to Points. Each benchmark runs
// day08ai and day08aisimd on the same input.

func BenchmarkPuzzleInput(b *testing.B) {
	input := day08.ReadInput("input.txt")
	scalar, simd := day08ai.NewPoints(input), day08aisimd.NewPoints(input)
	b.Run("part1/day08ai", func(b *testing.B) {
		for b.Loop() {
			day08ai.Part1(scalar, 1000)
		}
	})
	b.Run("part1/day08aisimd", func(b *testing.B) {
		for b.Loop() {
			day08aisimd.Part1(simd, 1000)
		}
	})
	b.Run("part2/day08ai", func(b *testing.B) {
		for b.Loop() {
			day08ai.Part2(scalar)
		}
	})
	b.Run("part2/day08aisimd", func(b *testing.B) {
		for b.Loop() {
			day08aisimd.Part2(simd)
		}
	})
}

func uniformInput(n int) [][]int {
	rng := rand.New(rand.NewPCG(uint64(n), 8))
	pts := make([][]int, n)
	for i := range pts {
		pts[i] = []int{rng.IntN(100000), rng.IntN(100000), rng.IntN(100000)}
	}
	return pts
}

// The scaling benchmarks use n uniform random boxes, and n connections in
// Part 1, as in the puzzle input. day08ai accepts at most 16384 boxes.
func BenchmarkScaling(b *testing.B) {
	for _, n := range []int{1000, 2000, 4000, 8000, 16000, 32000} {
		input := uniformInput(n)
		simd := day08aisimd.NewPoints(input)
		b.Run(fmt.Sprintf("part1/day08aisimd/%d", n), func(b *testing.B) {
			for b.Loop() {
				day08aisimd.Part1(simd, n)
			}
		})
		b.Run(fmt.Sprintf("part2/day08aisimd/%d", n), func(b *testing.B) {
			for b.Loop() {
				day08aisimd.Part2(simd)
			}
		})
		if n > 16000 {
			continue
		}
		scalar := day08ai.NewPoints(input)
		b.Run(fmt.Sprintf("part1/day08ai/%d", n), func(b *testing.B) {
			for b.Loop() {
				day08ai.Part1(scalar, n)
			}
		})
		b.Run(fmt.Sprintf("part2/day08ai/%d", n), func(b *testing.B) {
			for b.Loop() {
				day08ai.Part2(scalar)
			}
		})
	}
}
