// Package day08 solves AoC 2025 Day 8
package day08

import (
	"cmp"
	"embed"
	"slices"

	"github.com/roessland/advent-of-code/2025/aocutil"
	"github.com/roessland/gopkg/disjointset"
)

//go:embed input*.txt
var InputFS embed.FS

func ReadInput(inputName string) [][]int {
	return aocutil.FSGetIntsInStringLines(InputFS, inputName)
}

func ThreeLargestCircuitSizes(uf *disjointset.DisjointSet, n int) []int {
	type root = int
	sizes := make(map[root]int)
	for i := range n {
		r := uf.Find(i)
		sizes[r]++
	}
	var sizesLst []int
	for _, sz := range sizes {
		sizesLst = append(sizesLst, sz)
	}
	slices.Sort(sizesLst)
	k := len(sizesLst)
	return []int{sizesLst[k-1], sizesLst[k-2], sizesLst[k-3]}
}

func Dist2(a, b []int) int {
	return (a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2])
}

type Pair struct {
	A, B int
}

type PairDist2 struct {
	Pair
	Dist2 int
}

func Dists(input [][]int) []PairDist2 {
	var pairDists []PairDist2

	for ia, a := range input {
		for ib, b := range input {
			if ib >= ia {
				break
			}
			pairDists = append(pairDists, PairDist2{
				Pair: Pair{A: ia, B: ib}, Dist2: Dist2(a, b),
			})
		}
	}
	slices.SortFunc(pairDists, func(p, q PairDist2) int {
		return cmp.Compare(p.Dist2, q.Dist2)
	})
	return pairDists
}

func Part1(input [][]int, numConns int) int {
	n := len(input)
	uf := disjointset.Make(n)

	for _, p := range Dists(input)[:numConns] {
		uf.Union(p.A, p.B)
	}

	sizes := ThreeLargestCircuitSizes(uf, n)
	return sizes[0] * sizes[1] * sizes[2]
}

func Part2(input [][]int) int {
	uf := disjointset.Make(len(input))

	for _, p := range Dists(input) {
		uf.Union(p.A, p.B)
		if uf.Count == 1 {
			return input[p.A][0] * input[p.B][0]
		}
	}

	panic("boxes do not form one circuit")
}
