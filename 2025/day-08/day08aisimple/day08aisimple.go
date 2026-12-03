// Package day08aisimple solves AoC 2025 Day 8 with as little code as possible.
package day08aisimple

import (
	"math"
	"slices"
)

func d2(a, b []int) int {
	x, y, z := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return x*x + y*y + z*z
}

func Part1(in [][]int, k int) int {
	n, p := len(in), slices.Clone(in)
	slices.SortFunc(p, func(a, b []int) int { return a[0] - b[0] })
	var e [][3]int
	for r := 85*(p[n-1][0]-p[0][0])/int(math.Cbrt(float64(n)))/100 + 1; len(e) < k; r = r*5/4 + 1 {
		e = e[:0]
		for i, a := range p {
			for j := i + 1; j < n && p[j][0]-a[0] <= r; j++ {
				if d := d2(a, p[j]); d <= r*r {
					e = append(e, [3]int{d, i, j})
				}
			}
		}
	}
	slices.SortFunc(e, func(a, b [3]int) int { return a[0] - b[0] })
	u, c := make([]int, n), make([]int, n)
	for i := range u {
		u[i] = i
	}
	f := func(i int) int {
		for u[i] != i {
			u[i] = u[u[i]]
			i = u[i]
		}
		return i
	}
	for _, x := range e[:k] {
		u[f(x[1])] = f(x[2])
	}
	for i := range u {
		c[f(i)]++
	}
	slices.Sort(c)
	return c[n-1] * c[n-2] * c[n-3]
}

func Part2(p [][]int) (r int) {
	d, f, q := slices.Repeat([]int{math.MaxInt}, len(p)), make([]int, len(p)), make([]int, len(p)-1)
	for i := range q {
		q[i] = i + 1
	}
	for u, w := 0, -1; len(q) > 0; {
		m := 0
		for i, v := range q {
			if s := d2(p[u], p[v]); s < d[v] {
				d[v], f[v] = s, u
			}
			if d[v] < d[q[m]] {
				m = i
			}
		}
		u = q[m]
		if d[u] > w {
			w, r = d[u], p[u][0]*p[f[u]][0]
		}
		q[m] = q[len(q)-1]
		q = q[:len(q)-1]
	}
	return
}
