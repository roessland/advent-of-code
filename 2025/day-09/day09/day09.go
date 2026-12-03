// Package day09 solves AoC 2025 Day 9
package day09

import (
	"embed"

	"github.com/roessland/advent-of-code/2025/aocutil"
	"github.com/roessland/gopkg/mathutil"
)

//go:embed input*.txt
var InputFS embed.FS

type Pos struct {
	X, Y int
}

func ReadInput(inputName string) []Pos {
	var vertices []Pos
	for _, pos := range aocutil.FSGetIntsInStringLines(InputFS, inputName) {
		vertices = append(vertices, Pos{X: pos[0], Y: pos[1]})
	}
	return vertices
}

func Area(a, b Pos) int {
	di := mathutil.AbsInt(a.X-b.X) + 1
	dj := mathutil.AbsInt(a.Y-b.Y) + 1
	return di * dj
}

func Part1(input []Pos) int {
	maxArea := 0
	for ka, a := range input {
		for kb, b := range input {
			if ka == kb {
				continue
			}
			area := Area(a, b)
			if area > maxArea {
				maxArea = area
			}
		}
	}
	return maxArea
}
