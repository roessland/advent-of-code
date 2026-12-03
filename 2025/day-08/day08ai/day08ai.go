// Package day08ai solves AoC 2025 Day 8 in a time that is linear in the
// number of boxes, for boxes with a uniform distribution. For more than 16384
// boxes, or for a bounding box with an edge of 131072 or more, it calls
// day08aisimple.
//
// A uniform grid finds all pairs of boxes that are closer than a radius r,
// and skips most of the other pairs. An estimate from the box density gives
// r.
//
// Part 1 needs the numConns closest pairs as a set, so buckets of distance
// replace the sort. Part 2 needs the longest edge of the minimum spanning
// tree, so Borůvka's algorithm replaces the sort.
package day08ai

import (
	"math"
	"math/bits"
	"slices"

	"github.com/roessland/advent-of-code/2025/day-08/day08aisimple"
)

const (
	idBits         = 14
	idMask         = 1<<idBits - 1
	distShift      = 2 * idBits
	maxPoints      = 1 << idBits
	maxExtent      = 1<<17 - 1
	bucketBits     = 11
	batchSize      = 1024
	numBuckets     = 1 << bucketBits
	unitBallVolume = 4.0 / 3.0 * math.Pi

	// firstPassNeighbors is the mean number of boxes in reach of a box in
	// the grid search of Part2.
	firstPassNeighbors = 10
)

// Points holds the junction boxes as one slice for each axis.
type Points struct {
	X, Y, Z []int32
}

func NewPoints(input [][]int) Points {
	n := len(input)
	buf := make([]int32, 3*n)
	pts := Points{X: buf[:n], Y: buf[n : 2*n], Z: buf[2*n:]}
	for i, p := range input {
		pts.X[i], pts.Y[i], pts.Z[i] = int32(p[0]), int32(p[1]), int32(p[2])
	}
	return pts
}

func (p Points) input() [][]int {
	in := make([][]int, len(p.X))
	for i := range in {
		in[i] = []int{int(p.X[i]), int(p.Y[i]), int(p.Z[i])}
	}
	return in
}

// search finds close pairs of points. It owns the scratch memory for the
// grid.
type search struct {
	pts              Points
	n                int
	minX, minY, minZ int32
	extX, extY, extZ int64
	maxExt           int64

	sorted []cellPoint
	cellOf []int32
	start  []int32

	keys []uint64
}

// cellPoint is a point in cell order. The coordinates are relative to the
// corner of the bounding box. id is the index in the input.
type cellPoint struct {
	x, y, z, id int32
}

func newSearch(pts Points) *search {
	n := len(pts.X)
	if n > maxPoints {
		return nil
	}
	s := &search{pts: pts, n: n, sorted: make([]cellPoint, n), cellOf: make([]int32, n)}
	if n == 0 {
		return s
	}
	minX, maxX := pts.X[0], pts.X[0]
	minY, maxY := pts.Y[0], pts.Y[0]
	minZ, maxZ := pts.Z[0], pts.Z[0]
	for i := 1; i < n; i++ {
		minX, maxX = min(minX, pts.X[i]), max(maxX, pts.X[i])
		minY, maxY = min(minY, pts.Y[i]), max(maxY, pts.Y[i])
		minZ, maxZ = min(minZ, pts.Z[i]), max(maxZ, pts.Z[i])
	}
	s.minX, s.minY, s.minZ = minX, minY, minZ
	s.extX, s.extY, s.extZ = int64(maxX-minX), int64(maxY-minY), int64(maxZ-minZ)
	s.maxExt = max(s.extX, s.extY, s.extZ)
	if s.maxExt > maxExtent {
		return nil
	}
	return s
}

// allPairsRadius is a radius that is larger than the distance between each
// two points.
func (s *search) allPairsRadius() int64 {
	return 2*s.maxExt + 1
}

// volume returns the volume of the bounding box. A flat axis counts as 1.
func (s *search) volume() float64 {
	return float64(max(s.extX, 1)) * float64(max(s.extY, 1)) * float64(max(s.extZ, 1))
}

func (s *search) clampRadius(r float64) int64 {
	return min(max(int64(r), 1), s.allPairsRadius())
}

// pairsWithin finds each pair of points with a distance of r or less, in no
// specific order. It calls emit with batches of keys. A key holds the squared
// distance in the high bits, then the two input indexes. A batch is valid
// until emit returns.
func (s *search) pairsWithin(r int64, emit func(keys []uint64)) {
	// The cell edge is r, so that all points within r of a point are in the
	// 27 cells around it. If that gives many more cells than points, the
	// edge is the mean distance between points.
	cell := max(r, s.maxExt/int64(math.Cbrt(float64(4*s.n))+1)+1)

	// One layer of empty cells surrounds the grid, so that each neighbor
	// index is valid.
	nx := int(s.extX/cell) + 3
	ny := int(s.extY/cell) + 3
	nz := int(s.extZ/cell) + 3
	plane := nx * ny
	cells := plane * nz

	if cap(s.start) < cells+1 {
		s.start = make([]int32, cells+1)
	}
	start := s.start[:cells+1]
	clear(start)

	pts := s.pts
	cellOf := s.cellOf
	for i := range cellOf {
		cx := int(int64(pts.X[i]-s.minX) / cell)
		cy := int(int64(pts.Y[i]-s.minY) / cell)
		cz := int(int64(pts.Z[i]-s.minZ) / cell)
		c := int32(((cz+1)*ny+cy+1)*nx + cx + 1)
		cellOf[i] = c
		start[c+1]++
	}
	// start[c+1] becomes the start of cell c. The placement loop below
	// moves it to the end of cell c, which is the start of cell c+1.
	var sum int32
	for c := 1; c <= cells; c++ {
		count := start[c]
		start[c] = sum
		sum += count
	}
	sorted := s.sorted
	for i, c := range cellOf {
		p := start[c+1]
		start[c+1] = p + 1
		sorted[p] = cellPoint{pts.X[i] - s.minX, pts.Y[i] - s.minY, pts.Z[i] - s.minZ, int32(i)}
	}

	if s.keys == nil {
		s.keys = make([]uint64, batchSize)
	}
	keys := s.keys
	r2 := r * r
	m := 0
	for c := nx + 1; c < cells-plane-nx-1; c++ {
		a, b := start[c], start[c+1]
		if a == b {
			continue
		}
		// Each pair of cells is examined from the cell that is first in
		// grid order. The cells after this one that can hold a point within
		// r are 13 of its 26 neighbors: the next cell in its row, and 4 runs
		// of 3 adjacent cells.
		rowEnd := start[c+2]
		ranges := [4][2]int32{
			{start[c+nx-1], start[c+nx+2]},
			{start[c+plane-nx-1], start[c+plane-nx+2]},
			{start[c+plane-1], start[c+plane+2]},
			{start[c+plane+nx-1], start[c+plane+nx+2]},
		}
		examined := int(rowEnd - a)
		for _, rg := range ranges {
			examined += int(rg[1] - rg[0])
		}
		// The loops below write each examined pair, and keep the write only
		// if the pair is close. This is faster than a write in a branch that
		// is hard to predict.
		if need := int(b-a) * examined; m+need > len(keys) {
			emit(keys[:m])
			m = 0
			if need > len(keys) {
				keys = make([]uint64, need)
			}
		}
		for i := a; i < b; i++ {
			p := sorted[i]
			pid := uint64(p.id) << idBits
			for _, q := range sorted[i+1 : rowEnd] {
				dx, dy, dz := int64(p.x-q.x), int64(p.y-q.y), int64(p.z-q.z)
				d := dx*dx + dy*dy + dz*dz
				keys[m] = uint64(d)<<distShift | pid | uint64(q.id)
				if d <= r2 {
					m++
				}
			}
			for _, rg := range ranges {
				for _, q := range sorted[rg[0]:rg[1]] {
					dx, dy, dz := int64(p.x-q.x), int64(p.y-q.y), int64(p.z-q.z)
					d := dx*dx + dy*dy + dz*dz
					keys[m] = uint64(d)<<distShift | pid | uint64(q.id)
					if d <= r2 {
						m++
					}
				}
			}
		}
	}
	emit(keys[:m])
	s.keys = keys
}

// bucketShift returns the shift that maps a key with a distance of r or less
// to a bucket. Buckets are in ascending order of distance.
func bucketShift(r int64) int {
	return distShift + max(bits.Len64(uint64(r*r))-bucketBits, 0)
}

// bucketCounts returns the number of keys in each bucket.
func bucketCounts(keys []uint64, shift int) *[numBuckets]int32 {
	var counts [numBuckets]int32
	for _, k := range keys {
		counts[k>>shift]++
	}
	return &counts
}

// circuits is a union-find over the junction boxes.
type circuits struct {
	parent []int32
	size   []int32
	count  int
}

func newCircuits(n int) *circuits {
	buf := make([]int32, 2*n)
	c := &circuits{parent: buf[:n], size: buf[n:], count: n}
	c.reset()
	return c
}

func (c *circuits) reset() {
	for i := range c.parent {
		c.parent[i] = int32(i)
		c.size[i] = 1
	}
	c.count = len(c.parent)
}

func (c *circuits) find(i int32) int32 {
	parent := c.parent
	for parent[i] != i {
		parent[i] = parent[parent[i]]
		i = parent[i]
	}
	return i
}

func (c *circuits) union(a, b int32) {
	a, b = c.find(a), c.find(b)
	if a == b {
		return
	}
	if c.size[a] < c.size[b] {
		a, b = b, a
	}
	c.parent[b] = a
	c.size[a] += c.size[b]
	c.count--
}

func (c *circuits) unionKey(k uint64) {
	c.union(int32(k>>idBits&idMask), int32(k&idMask))
}

// Part1 connects the numConns closest pairs of boxes. It returns the product
// of the sizes of the three largest circuits.
func Part1(pts Points, numConns int) int {
	s := newSearch(pts)
	if s == nil {
		return day08aisimple.Part1(pts.input(), numConns)
	}
	n := s.n

	// A ball of radius r around each of n uniform points holds
	// n²/2 · ball/volume pairs. Ask for 50% more than numConns, because
	// balls near the faces of the box hold fewer points.
	want := 1.5*float64(numConns) + 16
	r := s.clampRadius(math.Cbrt(want * 2 * s.volume() / (float64(n) * float64(n) * unitBallVolume)))
	keys := make([]uint64, 0, int(want))
	collect := func(batch []uint64) {
		keys = append(keys, batch...)
	}
	s.pairsWithin(r, collect)
	for len(keys) < numConns && r < s.allPairsRadius() {
		grow := 2.0
		if len(keys) > 0 {
			grow = max(1.2*math.Cbrt(want/float64(len(keys))), 1.5)
		}
		r = s.clampRadius(float64(r)*grow + 1)
		keys = keys[:0]
		s.pairsWithin(r, collect)
	}

	// The order of the connections has no effect on the circuits. Thus only
	// the bucket that holds connection number numConns needs a sort.
	shift := bucketShift(r)
	counts := bucketCounts(keys, shift)
	last, fromLast := 0, numConns
	for fromLast > int(counts[last]) {
		fromLast -= int(counts[last])
		last++
	}
	c := newCircuits(n)
	lastBucket := make([]uint64, 0, counts[last])
	for _, k := range keys {
		switch b := int(k >> shift); {
		case b < last:
			c.unionKey(k)
		case b == last:
			lastBucket = append(lastBucket, k)
		}
	}
	slices.Sort(lastBucket)
	for _, k := range lastBucket[:fromLast] {
		c.unionKey(k)
	}

	var s0, s1, s2 int32
	for i, p := range c.parent {
		if int(p) != i {
			continue
		}
		switch sz := c.size[i]; {
		case sz > s0:
			s0, s1, s2 = sz, s0, s1
		case sz > s1:
			s1, s2 = sz, s1
		case sz > s2:
			s2 = sz
		}
	}
	return int(s0) * int(s1) * int(s2)
}

// Part2 connects the closest pairs of boxes until all boxes are in one
// circuit. It returns the product of the X coordinates of the last pair.
//
// The last pair is the longest edge of the minimum spanning tree. A grid
// search with a small radius connects most boxes, and the order of those
// connections has no effect. Borůvka's algorithm then finds the remaining
// edges of the tree, which are all longer than the radius.
func Part2(pts Points) int {
	s := newSearch(pts)
	if s == nil {
		return day08aisimple.Part2(pts.input())
	}
	n := s.n
	c := newCircuits(n)

	// The radius gives each box about firstPassNeighbors boxes in reach.
	r := s.clampRadius(math.Cbrt(firstPassNeighbors * s.volume() / (float64(n) * unitBallVolume)))
	s.pairsWithin(r, func(batch []uint64) {
		for _, k := range batch {
			c.unionKey(k)
		}
	})
	if c.count == 1 {
		// The last pair is closer than r. Find the full tree.
		c.reset()
	}

	a, b := c.connectAll(pts)
	return int(pts.X[a]) * int(pts.X[b])
}

// connectAll joins all circuits into one with Borůvka's algorithm: each
// round connects each circuit, except the largest, to its closest box in a
// different circuit. It returns the longest connection that it made.
func (c *circuits) connectAll(pts Points) (int32, int32) {
	n := len(c.parent)
	root := make([]int32, n)
	closest := make([]uint64, n)
	var longest uint64
	for c.count > 1 {
		largest := int32(0)
		for i := range root {
			r := c.find(int32(i))
			root[i] = r
			closest[i] = math.MaxUint64
			if c.size[r] > c.size[largest] {
				largest = r
			}
		}
		for i, ri := range root {
			if ri == largest {
				continue
			}
			x, y, z := pts.X[i], pts.Y[i], pts.Z[i]
			ys, zs := pts.Y[:len(pts.X)], pts.Z[:len(pts.X)]
			rs := root[:len(pts.X)]
			var minDist int64 = math.MaxInt64
			minJ := 0
			for j, qx := range pts.X {
				dx, dy, dz := int64(x-qx), int64(y-ys[j]), int64(z-zs[j])
				d := dx*dx + dy*dy + dz*dz
				if d < minDist && rs[j] != ri {
					minDist, minJ = d, j
				}
			}
			key := uint64(minDist)<<distShift | uint64(max(i, minJ))<<idBits | uint64(min(i, minJ))
			closest[ri] = min(closest[ri], key)
		}
		for i, key := range closest {
			if key != math.MaxUint64 && root[i] == int32(i) {
				c.unionKey(key)
				longest = max(longest, key)
			}
		}
	}
	return int32(longest >> idBits & idMask), int32(longest & idMask)
}
