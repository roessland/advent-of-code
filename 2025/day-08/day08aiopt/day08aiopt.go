// Package day08aiopt solves AoC 2025 Day 8 without an assumption about how the
// boxes are spread out.
//
// A k-d tree with n leaves takes O(n log n) time to build, and it has depth
// log n for any input. A best-first search over pairs of tree nodes then
// produces the pairs of boxes in order of distance. The search orders pairs of
// nodes by the distance between their bounding boxes, and it splits the larger
// node of the pair with the smallest distance. Part 1 takes the first numConns
// pairs. Part 2 takes pairs until all boxes are in one circuit. It skips each
// pair of nodes whose boxes are all in the same circuit.
//
// There is no limit on the number of boxes or on the coordinates, as long as a
// squared distance fits in an int.
package day08aiopt

import (
	"math/rand/v2"
	"slices"
)

// node is a box of the k-d tree. The permutation holds the indexes of its
// points in [from, to). A leaf holds one point.
type node struct {
	lo, hi      [3]int
	left, right int32
	from, to    int32
}

func (n *node) leaf() bool { return n.left < 0 }

func (n *node) size() int32 { return n.to - n.from }

type tree struct {
	pts   [][]int
	perm  []int32
	nodes []node
}

func newTree(pts [][]int) *tree {
	t := &tree{pts: pts, perm: make([]int32, len(pts)), nodes: make([]node, 0, 2*len(pts))}
	for i := range t.perm {
		t.perm[i] = int32(i)
	}
	t.build(0, len(pts))
	return t
}

// build adds the node for the points in [from, to) of the permutation, and
// the nodes below it. It splits at the median of the longest side.
func (t *tree) build(from, to int) int32 {
	nd := node{left: -1, right: -1, from: int32(from), to: int32(to)}
	first := t.pts[t.perm[from]]
	copy(nd.lo[:], first)
	copy(nd.hi[:], first)
	for _, i := range t.perm[from+1 : to] {
		for k, c := range t.pts[i][:3] {
			nd.lo[k] = min(nd.lo[k], c)
			nd.hi[k] = max(nd.hi[k], c)
		}
	}
	id := int32(len(t.nodes))
	t.nodes = append(t.nodes, nd)
	if to-from == 1 {
		return id
	}

	axis := 0
	for k := 1; k < 3; k++ {
		if nd.hi[k]-nd.lo[k] > nd.hi[axis]-nd.lo[axis] {
			axis = k
		}
	}
	mid := (from + to) / 2
	selectNth(t.perm[from:to], mid-from, func(i int32) int { return t.pts[i][axis] })
	left := t.build(from, mid)
	right := t.build(mid, to)
	t.nodes[id].left, t.nodes[id].right = left, right
	return id
}

// selectNth reorders s so that the element at index n is the one that a sort
// by key would put there, with no larger key before it and no smaller key
// after it. It takes O(len(s)) time on average.
func selectNth(s []int32, n int, key func(int32) int) {
	lo, hi := 0, len(s)-1
	for lo < hi {
		pivot := key(s[lo+rand.IntN(hi-lo+1)])
		i, j := lo, hi
		for i <= j {
			for key(s[i]) < pivot {
				i++
			}
			for key(s[j]) > pivot {
				j--
			}
			if i <= j {
				s[i], s[j] = s[j], s[i]
				i++
				j--
			}
		}
		switch {
		case n <= j:
			hi = j
		case n >= i:
			lo = i
		default:
			return
		}
	}
}

// gap returns the smallest squared distance between a point in node a and a
// point in node b.
func (t *tree) gap(a, b int32) int {
	x, y := &t.nodes[a], &t.nodes[b]
	d := 0
	for k := range 3 {
		g := max(x.lo[k]-y.hi[k], y.lo[k]-x.hi[k], 0)
		d += g * g
	}
	return d
}

func (t *tree) dist2(i, j int32) int {
	a, b := t.pts[i], t.pts[j]
	x, y, z := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return x*x + y*y + z*z
}

// item is a pair of nodes with the smallest squared distance that a pair of
// their points can have. A pair of equal nodes stands for each pair of points
// in the node.
type item struct {
	d    int
	a, b int32
}

// queue is a binary min-heap of items by distance.
type queue []item

func (q *queue) push(it item) {
	*q = append(*q, it)
	s := *q
	i := len(s) - 1
	for i > 0 {
		p := (i - 1) / 2
		if s[p].d <= it.d {
			break
		}
		s[i] = s[p]
		i = p
	}
	s[i] = it
}

func (q *queue) pop() item {
	s := *q
	top, last := s[0], s[len(s)-1]
	s = s[:len(s)-1]
	*q = s
	i := 0
	for {
		c := 2*i + 1
		if c >= len(s) {
			break
		}
		if c+1 < len(s) && s[c+1].d < s[c].d {
			c++
		}
		if s[c].d >= last.d {
			break
		}
		s[i] = s[c]
		i = c
	}
	if len(s) > 0 {
		s[i] = last
	}
	return top
}

// pairs yields the pairs of points in order of squared distance.
type pairs struct {
	t *tree
	q queue

	// skip reports that no pair of points in the two nodes is needed. It may
	// be nil.
	skip func(a, b int32) bool
}

func newPairs(t *tree, skip func(a, b int32) bool) *pairs {
	p := &pairs{t: t, skip: skip}
	p.q.push(item{0, 0, 0})
	return p
}

func (p *pairs) push(a, b int32) {
	p.q.push(item{p.t.gap(a, b), a, b})
}

// next returns the next pair of points, and its squared distance.
func (p *pairs) next() (i, j int32, d int) {
	nodes := p.t.nodes
	for {
		it := p.q.pop()
		if p.skip != nil && p.skip(it.a, it.b) {
			continue
		}
		x, y := &nodes[it.a], &nodes[it.b]
		switch {
		case it.a == it.b:
			if !nodes[x.left].leaf() {
				p.push(x.left, x.left)
			}
			if !nodes[x.right].leaf() {
				p.push(x.right, x.right)
			}
			p.push(x.left, x.right)
		case x.leaf() && y.leaf():
			return p.t.perm[x.from], p.t.perm[y.from], it.d
		case y.leaf() || (!x.leaf() && x.size() >= y.size()):
			p.push(x.left, it.b)
			p.push(x.right, it.b)
		default:
			p.push(it.a, y.left)
			p.push(it.a, y.right)
		}
	}
}

// circuits is a union-find over the boxes. A root holds the negated size of
// its circuit. Another box holds the index of its parent.
type circuits []int

func newCircuits(n int) circuits {
	c := make(circuits, n)
	for i := range c {
		c[i] = -1
	}
	return c
}

func (c circuits) find(i int32) int32 {
	for c[i] >= 0 {
		if g := c[c[i]]; g >= 0 {
			c[i] = g
		}
		i = int32(c[i])
	}
	return i
}

// union joins the circuits of a and b. It reports whether they were apart.
func (c circuits) union(a, b int32) bool {
	a, b = c.find(a), c.find(b)
	if a == b {
		return false
	}
	if c[a] > c[b] {
		a, b = b, a
	}
	c[a] += c[b]
	c[b] = int(a)
	return true
}

// Part1 connects the numConns closest pairs of boxes. It returns the product
// of the sizes of the three largest circuits, or 0 when there are fewer than
// three circuits.
func Part1(in [][]int, numConns int) int {
	c := newCircuits(len(in))
	p := newPairs(newTree(in), nil)
	for range numConns {
		i, j, _ := p.next()
		c.union(i, j)
	}

	sizes := []int{0, 0, 0}
	for _, v := range c {
		if v < 0 {
			sizes = append(sizes, -v)
		}
	}
	slices.Sort(sizes)
	n := len(sizes)
	return sizes[n-1] * sizes[n-2] * sizes[n-3]
}

// Part2 connects the closest pairs of boxes until all boxes are in one
// circuit. It returns the product of the X coordinates of the last pair.
func Part2(in [][]int) int {
	t := newTree(in)
	c := newCircuits(len(in))

	// joined[n] is true when all points of node n are in one circuit. Circuits
	// only merge, so it stays true.
	joined := make([]bool, len(t.nodes))
	var allJoined func(n int32) bool
	allJoined = func(n int32) bool {
		nd := &t.nodes[n]
		if nd.leaf() || joined[n] {
			return true
		}
		l, r := &t.nodes[nd.left], &t.nodes[nd.right]
		if allJoined(nd.left) && allJoined(nd.right) && c.find(t.perm[l.from]) == c.find(t.perm[r.from]) {
			joined[n] = true
		}
		return joined[n]
	}
	p := newPairs(t, func(a, b int32) bool {
		if !allJoined(a) || !allJoined(b) {
			return false
		}
		return c.find(t.perm[t.nodes[a].from]) == c.find(t.perm[t.nodes[b].from])
	})

	for count := len(in); ; {
		i, j, _ := p.next()
		if c.union(i, j) {
			count--
			if count == 1 {
				return in[i][0] * in[j][0]
			}
		}
	}
}
