//go:build goexperiment.simd

package day08aisimd

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// bruteForcePairs returns the squared distance of each pair of points that is
// at most r apart, in ascending order.
func bruteForcePairs(pts Points, r int64) []int64 {
	var ds []int64
	for i := range pts.X {
		for j := range i {
			dx, dy, dz := int64(pts.X[i]-pts.X[j]), int64(pts.Y[i]-pts.Y[j]), int64(pts.Z[i]-pts.Z[j])
			if d := dx*dx + dy*dy + dz*dz; d <= r*r {
				ds = append(ds, d)
			}
		}
	}
	slices.Sort(ds)
	return ds
}

func randomPoints(rng *rand.Rand, n int, extent int32, clustered bool) Points {
	pts := Points{X: make([]int32, n), Y: make([]int32, n), Z: make([]int32, n)}
	for i := range n {
		spread := extent
		var cx, cy, cz int32
		if clustered {
			spread = max(extent/10, 1)
			cx, cy, cz = int32(i%3)*extent/3, int32(i%5)*extent/5, int32(i%7)*extent/7
		}
		pts.X[i] = cx + rng.Int32N(spread)
		pts.Y[i] = cy + rng.Int32N(spread)
		pts.Z[i] = cz + rng.Int32N(spread)
	}
	return pts
}

func TestPairsWithinFindsEachClosePairOnce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, clustered := range []bool{false, true} {
		for _, n := range []int{2, 3, 5, 17, 100, 1000, 2000} {
			for _, r := range []int64{1, 50, 700, 5000, 18000, 19000, 60000, 400000} {
				pts := randomPoints(rng, n, 100000, clustered)
				s := newSearch(pts)
				r = s.clampRadius(float64(r))

				var got []int64
				s.pairsWithin(r, func(batch []uint32) {
					for _, e := range batch {
						p, q := int(e>>pairShift), int(e&pairMask)
						require.NotEqual(t, p, q)
						dx, dy, dz := int64(s.x[p]-s.x[q]), int64(s.y[p]-s.y[q]), int64(s.z[p]-s.z[q])
						got = append(got, dx*dx+dy*dy+dz*dz)
					}
				})
				slices.Sort(got)

				require.Equal(t, bruteForcePairs(pts, r), got, "clustered=%v n=%d r=%d", clustered, n, r)
			}
		}
	}
}

func TestVectorMaxCellKeepsDistancesIn32Bits(t *testing.T) {
	const maxUint32 = 1<<32 - 1
	farthest := func(cell int64) int64 { return 3 * (2*cell - 1) * (2*cell - 1) }
	require.LessOrEqual(t, farthest(vectorMaxCell), int64(maxUint32))
	require.Greater(t, farthest(vectorMaxCell+1), int64(maxUint32))
}

func TestPairsWithinIncludesPairsAtExactlyTheRadius(t *testing.T) {
	for _, r := range []int64{1, 7, 1000, vectorMaxCell, vectorMaxCell + 1} {
		var pts Points
		for x := range int64(5) {
			for y := range int64(5) {
				for z := range int64(5) {
					pts.X = append(pts.X, int32(x*r))
					pts.Y = append(pts.Y, int32(y*r))
					pts.Z = append(pts.Z, int32(z*r))
				}
			}
		}
		s := newSearch(pts)

		var got []int64
		s.pairsWithin(r, func(batch []uint32) {
			for _, e := range batch {
				p, q := int(e>>pairShift), int(e&pairMask)
				dx, dy, dz := int64(s.x[p]-s.x[q]), int64(s.y[p]-s.y[q]), int64(s.z[p]-s.z[q])
				got = append(got, dx*dx+dy*dy+dz*dz)
			}
		})

		require.Len(t, got, 300, "r=%d", r)
		require.Equal(t, bruteForcePairs(pts, r), got, "r=%d", r)
	}
}
