// Package day06 solves AoC 2025 Day 6
package day06

import (
	"embed"
	"strings"

	"github.com/roessland/advent-of-code/2025/aocutil"
)

//go:embed input*.txt
var InputFS embed.FS

type Input struct {
	Nums [][]int
	Ops  []string
}

func ReadInput(inputName string) Input {
	var input Input
	lines := aocutil.FSReadLines(InputFS, inputName)

	for _, line := range lines {
		lineNums := aocutil.GetIntsInString(line)
		if len(lineNums) > 0 {
			input.Nums = append(input.Nums, lineNums)
		} else {
			input.Ops = strings.Fields(strings.TrimSuffix(line, "\n"))
		}
	}

	return input
}

func zeroElem(op string) int {
	switch op {
	case "*":
		return 1
	case "+":
		return 0
	default:
		panic("unknown op")
	}
}

func reduceFn(op string) func(int, int) int {
	switch op {
	case "*":
		return func(a, b int) int { return a * b }
	case "+":
		return func(a, b int) int { return a + b }
	default:
		panic("unknown op")
	}
}

func Reduce(in Input, j int) int {
	acc := zeroElem(in.Ops[j])
	fn := reduceFn(in.Ops[j])
	for i := range in.Nums {
		acc = fn(acc, in.Nums[i][j])
	}
	return acc
}

func Part1(input Input) int {
	total := 0
	for j := range input.Nums[0] {
		total += Reduce(input, j)
	}
	return total
}
