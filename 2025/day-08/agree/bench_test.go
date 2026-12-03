//go:build goexperiment.simd

package agree

import (
	"fmt"
	"testing"

	"github.com/roessland/advent-of-code/2025/day-08/day08"
)

// BenchmarkPuzzleInput times every implementation on the puzzle input, after
// its conversion of the input.
func BenchmarkPuzzleInput(b *testing.B) {
	input := day08.ReadInput("input.txt")
	for _, impl := range append([]implementation{referenceImplementation}, fastImplementations...) {
		part1, part2 := impl.solve(input)
		b.Run(impl.name+"/part1", func(b *testing.B) {
			for b.Loop() {
				part1(1000)
			}
		})
		b.Run(impl.name+"/part2", func(b *testing.B) {
			for b.Loop() {
				part2()
			}
		})
	}
}

// BenchmarkScaling times every implementation on uniform random boxes, with n
// connections in Part 1. An implementation runs up to the size where it takes
// about a second.
func BenchmarkScaling(b *testing.B) {
	maxSize := map[string]int{"day08": 3000, "day08ai": 16000}
	for _, n := range []int{500, 1000, 2000, 3000, 4000, 8000, 16000, 32000} {
		input := problem(uint64(n), n, 0, 13)
		for _, impl := range append([]implementation{referenceImplementation}, fastImplementations...) {
			if limit, ok := maxSize[impl.name]; ok && n > limit {
				continue
			}
			part1, part2 := impl.solve(input)
			b.Run(fmt.Sprintf("%s/part1/%d", impl.name, n), func(b *testing.B) {
				for b.Loop() {
					part1(n)
				}
			})
			b.Run(fmt.Sprintf("%s/part2/%d", impl.name, n), func(b *testing.B) {
				for b.Loop() {
					part2()
				}
			})
		}
	}
}

var shapeNames = []string{"uniform", "clusters", "flat", "line", "twoFar", "slab", "dups", "coreOutliers"}

// BenchmarkShapes times every implementation on boxes with a non-uniform
// spread. Implementations that slow down quickly on such boxes stop at 8000.
func BenchmarkShapes(b *testing.B) {
	for _, kind := range []uint8{0, 1, 2, 4, 7} {
		for _, n := range []int{1000, 2000, 4000, 8000, 16000, 32000, 64000, 128000} {
			input := problem(7, n, kind, 13)
			for _, impl := range append([]implementation{referenceImplementation}, fastImplementations...) {
				if impl.name == "day08" || (impl.name != "day08aiopt" && n > 8000) {
					continue
				}
				part1, part2 := impl.solve(input)
				b.Run(fmt.Sprintf("%s/%s/part1/%d", shapeNames[kind], impl.name, n), func(b *testing.B) {
					for b.Loop() {
						part1(n)
					}
				})
				b.Run(fmt.Sprintf("%s/%s/part2/%d", shapeNames[kind], impl.name, n), func(b *testing.B) {
					for b.Loop() {
						part2()
					}
				})
			}
		}
	}
}
