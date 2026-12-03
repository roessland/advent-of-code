package main

import (
	"fmt"
	"time"

	"github.com/roessland/advent-of-code/2024/day-24/day24"
)

func main() {
	t0 := time.Now()
	fmt.Println("Part 1:", day24.Part1(day24.ReadInput("input.txt")))
	fmt.Println(time.Since(t0))
}
