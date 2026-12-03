//go:build goexperiment.simd

package day08aisimd

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

// BenchmarkPairsWithin times the grid search of Part 2 alone.
func BenchmarkPairsWithin(b *testing.B) {
	for _, n := range []int{1000, 32000} {
		pts := randomPoints(rand.New(rand.NewPCG(uint64(n), 8)), n, 100000, false)
		s := newSearch(pts)
		r := s.clampRadius(math.Cbrt(firstPassNeighbors * s.volume() / (float64(n) * unitBallVolume)))
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			total := 0
			for b.Loop() {
				s.pairsWithin(r, func(batch []uint32) { total += len(batch) })
			}
			b.ReportMetric(float64(total)/float64(b.N)/float64(n), "pairs/box")
		})
	}
}
