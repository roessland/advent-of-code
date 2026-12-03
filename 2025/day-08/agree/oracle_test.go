//go:build goexperiment.simd

package agree

import (
	"container/heap"
	"slices"
)

func dist2(a, b []int) int {
	dx, dy, dz := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return dx*dx + dy*dy + dz*dz
}

// primLongestEdge returns the longest edge of the minimum spanning tree, built
// with Prim's algorithm in O(n²). unique is true when no other pair of boxes
// has the same distance, so that the answer does not depend on tie-breaking.
func primLongestEdge(input [][]int) (a, b int, unique bool) {
	n := len(input)
	const inf = int(^uint(0) >> 1)
	best := make([]int, n)
	from := make([]int, n)
	done := make([]bool, n)
	for i := range best {
		best[i] = inf
	}
	best[0] = 0
	longest := -1
	for range n {
		u := -1
		for i := range n {
			if !done[i] && (u < 0 || best[i] < best[u]) {
				u = i
			}
		}
		done[u] = true
		if u != 0 && best[u] > longest {
			longest, a, b = best[u], u, from[u]
		}
		for v := range n {
			if d := dist2(input[u], input[v]); !done[v] && d < best[v] {
				best[v], from[v] = d, u
			}
		}
	}
	count := 0
	for i := range n {
		for j := range i {
			if dist2(input[i], input[j]) == longest {
				count++
			}
		}
	}
	return a, b, count == 1
}

type pairDist struct{ d, a, b int }

type maxHeap []pairDist

func (h maxHeap) Len() int           { return len(h) }
func (h maxHeap) Less(i, j int) bool { return h[i].d > h[j].d }
func (h maxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *maxHeap) Push(x any)        { *h = append(*h, x.(pairDist)) }
func (h *maxHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// closestPairsProduct connects the numConns closest pairs and returns the
// product of the three largest circuit sizes. ok is false when the answer
// depends on tie-breaking or when fewer than three circuits remain.
func closestPairsProduct(input [][]int, numConns int) (product int, ok bool) {
	n := len(input)
	h := &maxHeap{}
	for i := range n {
		for j := range i {
			p := pairDist{dist2(input[i], input[j]), i, j}
			switch {
			case h.Len() <= numConns:
				heap.Push(h, p)
			case p.d < (*h)[0].d:
				(*h)[0] = p
				heap.Fix(h, 0)
			}
		}
	}
	pairs := slices.Clone(*h)
	slices.SortFunc(pairs, func(x, y pairDist) int { return x.d - y.d })
	if len(pairs) > numConns && pairs[numConns-1].d == pairs[numConns].d {
		return 0, false
	}

	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	for _, p := range pairs[:numConns] {
		parent[find(p.a)] = find(p.b)
	}
	sizes := map[int]int{}
	for i := range n {
		sizes[find(i)]++
	}
	var sorted []int
	for _, sz := range sizes {
		sorted = append(sorted, sz)
	}
	if len(sorted) < 3 {
		return 0, false
	}
	slices.SortFunc(sorted, func(x, y int) int { return y - x })
	return sorted[0] * sorted[1] * sorted[2], true
}
