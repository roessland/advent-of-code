//go:build goexperiment.simd

// Package day08aisimd solves AoC 2025 Day 8 in a time that is linear in the
// number of boxes, for boxes with a uniform distribution. For more than 32768
// boxes, or for a bounding box with an edge of 131072 or more, it calls
// day08aisimple. It must be built with GOEXPERIMENT=simd.
//
// A uniform grid finds all pairs of boxes that are closer than a radius r,
// and skips most of the other pairs. An estimate from the box density gives
// r. The simd package tests several candidate pairs with one instruction.
//
// Part 1 needs the numConns closest pairs as a set, so buckets of distance
// replace the sort. Part 2 needs the longest edge of the minimum spanning
// tree. A grid search with a small radius connects most boxes. Then
// Borůvka's algorithm, with a grid search for the closest box in another
// circuit, connects the others.
package day08aisimd

import (
	"math"
	"math/bits"
	"simd"
	"slices"

	"github.com/roessland/advent-of-code/2025/day-08/day08aisimple"
)

const (
	maxPoints      = 1 << 15
	maxExtent      = 1<<17 - 1
	bucketBits     = 11
	batchSize      = 1024
	numBuckets     = 1 << bucketBits
	unitBallVolume = 4.0 / 3.0 * math.Pi

	// firstPassNeighbors is the mean number of boxes in reach of a box in
	// the grid search of Part2.
	firstPassNeighbors = 7

	// A pair of boxes is the index of the first box in the high bits, and the
	// index of the second box in the low bits.
	pairShift = 16
	pairMask  = 1<<pairShift - 1

	// maxLanes is the largest number of lanes in a vector.
	maxLanes = 16

	// vectorMaxCell is the largest cell edge for which the squared distance
	// between two boxes in adjacent cells fits in 32 bits.
	vectorMaxCell = 18919
)

// tailMask[k] has -1 in each of the first k lanes, and 0 in the other lanes.
var tailMask = func() (t [maxLanes + 1][maxLanes]int32) {
	for k := range t {
		for l := range k {
			t[k][l] = -1
		}
	}
	return t
}()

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
// grid. The points are in cell order, and each index in the search is an
// index in cell order.
type search struct {
	pts              Points
	n                int
	minX, minY, minZ int32
	extX, extY, extZ int64
	maxExt           int64

	// A key holds two indexes of idBits each, below the squared distance.
	// maxRadius is the largest radius that gives a squared distance that fits
	// in a key.
	idBits    uint
	distShift uint
	maxRadius int64

	// x, y and z are the coordinates in cell order, relative to the corner of
	// the bounding box. Each has maxLanes more zeros at the end, so that a
	// vector can load past the last point.
	x, y, z []int32
	cellOf  []int32
	start   []int32

	// The last grid has cell cells of this edge, and nx, ny and nz cells
	// along each axis.
	cell       int64
	nx, ny, nz int

	pairs []uint32
}

func newSearch(pts Points) *search {
	n := len(pts.X)
	if n > maxPoints {
		return nil
	}
	s := &search{pts: pts, n: n, cellOf: make([]int32, n)}
	buf := make([]int32, 3*(n+maxLanes))
	s.x, s.y, s.z = buf[:n+maxLanes], buf[n+maxLanes:2*(n+maxLanes)], buf[2*(n+maxLanes):]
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
	s.idBits = uint(max(bits.Len(uint(n-1)), 1))
	s.distShift = 2 * s.idBits
	s.maxRadius = min(2*s.maxExt+1, int64(1)<<((64-s.distShift)/2)-1)
	return s
}

// volume returns the volume of the bounding box. A flat axis counts as 1.
func (s *search) volume() float64 {
	return float64(max(s.extX, 1)) * float64(max(s.extY, 1)) * float64(max(s.extZ, 1))
}

func (s *search) clampRadius(r float64) int64 {
	return min(max(int64(r), 1), s.maxRadius)
}

// buildGrid puts the points in the cells of a grid with the given cell edge.
// It returns the number of cells along each axis. One layer of empty cells
// surrounds the grid, so that each neighbor index is valid. start[c] is the
// index of the first point of cell c.
func (s *search) buildGrid(cell int64) (nx, ny, nz int) {
	nx = int(s.extX/cell) + 3
	ny = int(s.extY/cell) + 3
	nz = int(s.extZ/cell) + 3
	cells := nx * ny * nz

	if cap(s.start) < cells+1 {
		s.start = make([]int32, cells+1)
	}
	start := s.start[:cells+1]
	clear(start)
	s.start = start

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
	for i, c := range cellOf {
		p := start[c+1]
		start[c+1] = p + 1
		s.x[p], s.y[p], s.z[p] = pts.X[i]-s.minX, pts.Y[i]-s.minY, pts.Z[i]-s.minZ
	}
	return nx, ny, nz
}

// pairsWithin finds each pair of points with a distance of r or less, in no
// specific order. It calls emit with batches of pairs. A batch is valid until
// emit returns.
func (s *search) pairsWithin(r int64, emit func(pairs []uint32)) {
	// The cell edge is r, so that all points within r of a point are in the
	// 27 cells around it. If that gives many more cells than points, the
	// edge is the mean distance between points.
	cell := max(r, s.maxExt/int64(math.Cbrt(float64(4*s.n))+1)+1)
	nx, ny, nz := s.buildGrid(cell)
	s.cell, s.nx, s.ny, s.nz = cell, nx, ny, nz
	plane := nx * ny
	cells := plane * nz
	start := s.start

	if s.pairs == nil {
		s.pairs = make([]uint32, batchSize+maxLanes)
	}
	pairs := s.pairs
	r2 := r * r
	vector := cell <= vectorMaxCell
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
		runs := [5][2]int32{
			{0, rowEnd},
			{start[c+nx-1], start[c+nx+2]},
			{start[c+plane-nx-1], start[c+plane-nx+2]},
			{start[c+plane-1], start[c+plane+2]},
			{start[c+plane+nx-1], start[c+plane+nx+2]},
		}
		examined := int(rowEnd - a)
		for _, rg := range runs[1:] {
			examined += int(rg[1] - rg[0])
		}
		if need := int(b-a)*examined + maxLanes; m+need > len(pairs) {
			emit(pairs[:m])
			m = 0
			if need > len(pairs) {
				pairs = make([]uint32, need)
			}
		}
		if vector {
			m = scanVector(s.x, s.y, s.z, a, b, &runs, uint32(r2), pairs, m)
		} else {
			m = s.scanScalar(a, b, &runs, r2, pairs, m)
		}
	}
	emit(pairs[:m])
	s.pairs = pairs
}

// scanVector appends to pairs each pair of a point in [a, b) and a later
// point in a run that is within sqrt(r2). Run 0 starts after the point. A
// pair is written for every candidate, and the write is kept only if the
// pair is close. This is faster than a write in a branch that is hard to
// predict. It returns the new length of pairs.
//
// This is a function and not a method, because the compiler of the simd
// experiment stops with an internal error on a method that uses vectors.
func scanVector(x, y, z []int32, a, b int32, runs *[5][2]int32, r2 uint32, pairs []uint32, m int) int {
	var lanes simd.Int32s
	w := lanes.Len()
	r2v := simd.BroadcastUint32s(r2)
	var hits [maxLanes]int32
	for i := a; i < b; i++ {
		px := simd.BroadcastInt32s(x[i])
		py := simd.BroadcastInt32s(y[i])
		pz := simd.BroadcastInt32s(z[i])
		pbase := uint32(i) << pairShift
		runs[0][0] = i + 1
		for k := range runs {
			rg := runs[k]
			for j := int(rg[0]); j < int(rg[1]); j += w {
				dx := px.Sub(simd.LoadInt32s(x[j:]))
				dy := py.Sub(simd.LoadInt32s(y[j:]))
				dz := pz.Sub(simd.LoadInt32s(z[j:]))
				d := dx.Mul(dx).Add(dy.Mul(dy)).Add(dz.Mul(dz))
				hit := d.ToBits().LessEqual(r2v).ToInt32s()
				hit.And(simd.LoadInt32s(tailMask[min(int(rg[1])-j, w)][:])).Store(hits[:])
				for l := 0; l < w; l += 4 {
					base := pbase | uint32(j+l)
					pairs[m] = base
					m -= int(hits[l&(maxLanes-1)])
					pairs[m] = base + 1
					m -= int(hits[(l+1)&(maxLanes-1)])
					pairs[m] = base + 2
					m -= int(hits[(l+2)&(maxLanes-1)])
					pairs[m] = base + 3
					m -= int(hits[(l+3)&(maxLanes-1)])
				}
			}
		}
	}
	return m
}

// scanScalar does the work of scanVector with 64-bit arithmetic, for a cell
// edge that is too large for 32-bit squared distances.
func (s *search) scanScalar(a, b int32, runs *[5][2]int32, r2 int64, pairs []uint32, m int) int {
	x, y, z := s.x, s.y, s.z
	for i := a; i < b; i++ {
		pbase := uint32(i) << pairShift
		runs[0][0] = i + 1
		for _, rg := range runs {
			for j := rg[0]; j < rg[1]; j++ {
				dx, dy, dz := int64(x[i]-x[j]), int64(y[i]-y[j]), int64(z[i]-z[j])
				pairs[m] = pbase | uint32(j)
				if dx*dx+dy*dy+dz*dz <= r2 {
					m++
				}
			}
		}
	}
	return m
}

// key returns the key of a pair: the squared distance, then the two indexes.
func (s *search) key(pair uint32) uint64 {
	p, q := int(pair>>pairShift), int(pair&pairMask)
	dx, dy, dz := int64(s.x[p]-s.x[q]), int64(s.y[p]-s.y[q]), int64(s.z[p]-s.z[q])
	return uint64(dx*dx+dy*dy+dz*dz)<<s.distShift | uint64(p)<<s.idBits | uint64(q)
}

// bucketShift returns the shift that maps a key with a distance of r or less
// to a bucket. Buckets are in ascending order of distance.
func (s *search) bucketShift(r int64) uint {
	return s.distShift + uint(max(bits.Len64(uint64(r*r))-bucketBits, 0))
}

// bucketCounts returns the number of keys in each bucket.
func bucketCounts(keys []uint64, shift uint) *[numBuckets]int32 {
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
	idBits uint
}

func newCircuits(n int, idBits uint) *circuits {
	buf := make([]int32, 2*n)
	c := &circuits{parent: buf[:n], size: buf[n:], count: n, idBits: idBits}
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
	idMask := uint64(1)<<c.idBits - 1
	c.union(int32(k>>c.idBits&idMask), int32(k&idMask))
}

// unionPairs connects the two boxes of each pair. Consecutive pairs with the
// same first box share one lookup of its circuit.
func (c *circuits) unionPairs(pairs []uint32) {
	lastP := int32(-1)
	var rootP int32
	for _, pair := range pairs {
		if p := int32(pair >> pairShift); p != lastP {
			lastP, rootP = p, c.find(p)
		}
		q := int32(pair & pairMask)
		if c.parent[q] == rootP {
			continue
		}
		rootQ := c.find(q)
		if rootQ == rootP {
			continue
		}
		if c.size[rootP] < c.size[rootQ] {
			rootP, rootQ = rootQ, rootP
		}
		c.parent[rootQ] = rootP
		c.size[rootP] += c.size[rootQ]
		c.count--
	}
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
	collect := func(batch []uint32) {
		for _, pair := range batch {
			keys = append(keys, s.key(pair))
		}
	}
	s.pairsWithin(r, collect)
	for len(keys) < numConns && r < s.maxRadius {
		grow := 2.0
		if len(keys) > 0 {
			grow = max(1.2*math.Cbrt(want/float64(len(keys))), 1.5)
		}
		r = s.clampRadius(float64(r)*grow + 1)
		keys = keys[:0]
		s.pairsWithin(r, collect)
	}
	if len(keys) < numConns {
		return day08aisimple.Part1(pts.input(), numConns)
	}

	// The order of the connections has no effect on the circuits. Thus only
	// the bucket that holds connection number numConns needs a sort.
	shift := s.bucketShift(r)
	counts := bucketCounts(keys, shift)
	last, fromLast := 0, numConns
	for fromLast > int(counts[last]) {
		fromLast -= int(counts[last])
		last++
	}
	c := newCircuits(n, s.idBits)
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
	c := newCircuits(n, s.idBits)

	// The radius gives each box about firstPassNeighbors boxes in reach.
	r := s.clampRadius(math.Cbrt(firstPassNeighbors * s.volume() / (float64(n) * unitBallVolume)))
	s.pairsWithin(r, c.unionPairs)

	var last edge
	if c.count == 1 {
		last = s.lastEdgeWithin(r)
	} else {
		last = c.connectAll(s)
	}
	return (int(s.x[last.hi]) + int(s.minX)) * (int(s.x[last.lo]) + int(s.minX))
}

// lastEdgeWithin returns the pair of boxes that completes the circuit, when
// the pairs of boxes with a distance of r or less are connected in order of
// distance.
func (s *search) lastEdgeWithin(r int64) edge {
	var keys []uint64
	s.pairsWithin(r, func(batch []uint32) {
		for _, pair := range batch {
			keys = append(keys, s.key(pair))
		}
	})
	slices.Sort(keys)
	c := newCircuits(s.n, s.idBits)
	idMask := uint64(1)<<s.idBits - 1
	for _, k := range keys {
		c.unionKey(k)
		if c.count == 1 {
			return edge{int64(k >> s.distShift), int32(k >> s.idBits & idMask), int32(k & idMask)}
		}
	}
	panic("boxes do not form one circuit")
}

// edge is a connection between two boxes. Edges are in order of squared
// distance, then of the larger index, then of the smaller index.
type edge struct {
	d      int64
	hi, lo int32
}

func (e edge) less(f edge) bool {
	if e.d != f.d {
		return e.d < f.d
	}
	if e.hi != f.hi {
		return e.hi < f.hi
	}
	return e.lo < f.lo
}

// connectAll joins all circuits into one with Borůvka's algorithm: each
// round connects each circuit, except the largest, to its closest box in a
// different circuit. It returns the longest connection that it made.
func (c *circuits) connectAll(s *search) edge {
	n := len(c.parent)
	giant := int32(0)
	for i := range c.parent {
		if int(c.parent[i]) == i && c.size[i] > c.size[giant] {
			giant = int32(i)
		}
	}
	// active holds each box that is not in the largest circuit.
	var active []int32
	for i := range n {
		if c.find(int32(i)) != giant {
			active = append(active, int32(i))
		}
	}

	// slot[root] is 1 + the index in found of the closest connection of the
	// circuit with that root.
	slot := make([]int32, n)
	type found struct {
		root int32
		edge edge
	}
	var round []found
	var longest edge
	for c.count > 1 {
		round = round[:0]
		for _, i := range active {
			root := c.find(i)
			e := c.closestOutside(s, i, root)
			switch k := slot[root]; {
			case k == 0:
				round = append(round, found{root, e})
				slot[root] = int32(len(round))
			case e.less(round[k-1].edge):
				round[k-1].edge = e
			}
		}
		for _, f := range round {
			slot[f.root] = 0
		}
		for _, f := range round {
			c.union(f.edge.hi, f.edge.lo)
			if longest.less(f.edge) {
				longest = f.edge
			}
		}
		giantRoot := c.find(giant)
		active = slices.DeleteFunc(active, func(i int32) bool { return c.find(i) == giantRoot })
	}
	return longest
}

// closestOutside returns the shortest connection from box i, in the circuit
// with root, to a box in a different circuit. It searches the grid in shells
// of cells around the cell of the box, nearest first, until the next shell is
// farther away than the best connection.
func (c *circuits) closestOutside(s *search, i, root int32) edge {
	cell, nx, ny, nz := s.cell, s.nx, s.ny, s.nz
	x, y, z := s.x, s.y, s.z
	start := s.start
	cx := int(int64(x[i])/cell) + 1
	cy := int(int64(y[i])/cell) + 1
	cz := int(int64(z[i])/cell) + 1

	best := edge{d: math.MaxInt64}
	scan := func(lo, hi int32) {
		for j := lo; j < hi; j++ {
			dx, dy, dz := int64(x[i]-x[j]), int64(y[i]-y[j]), int64(z[i]-z[j])
			d := dx*dx + dy*dy + dz*dz
			if d > best.d || j == i || c.find(j) == root {
				continue
			}
			if e := (edge{d, max(i, j), min(i, j)}); e.less(best) {
				best = e
			}
		}
	}
	for sh := 0; ; sh++ {
		for zz := max(cz-sh, 1); zz <= min(cz+sh, nz-2); zz++ {
			for yy := max(cy-sh, 1); yy <= min(cy+sh, ny-2); yy++ {
				row := (zz*ny + yy) * nx
				if zz-cz == sh || cz-zz == sh || yy-cy == sh || cy-yy == sh {
					scan(start[row+max(cx-sh, 1)], start[row+min(cx+sh, nx-2)+1])
					continue
				}
				if cx-sh >= 1 {
					scan(start[row+cx-sh], start[row+cx-sh+1])
				}
				if cx+sh <= nx-2 {
					scan(start[row+cx+sh], start[row+cx+sh+1])
				}
			}
		}
		reach := int64(sh) * cell
		if best.d != math.MaxInt64 && best.d <= reach*reach {
			return best
		}
		if cx-sh <= 1 && cx+sh >= nx-2 && cy-sh <= 1 && cy+sh >= ny-2 && cz-sh <= 1 && cz+sh >= nz-2 {
			return best
		}
	}
}
