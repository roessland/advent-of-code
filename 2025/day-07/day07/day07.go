// Package day07 solves AoC 2025 Day 7
package day07

import (
	"embed"

	"github.com/roessland/advent-of-code/2025/aocutil"
)

//go:embed input*.txt
var InputFS embed.FS

func ReadInput(inputName string) [][]byte {
	return aocutil.FSReadLinesAsBytes(InputFS, inputName)
}

func Part1(input [][]byte) int {
	at := func(i, j int) byte {
		return input[i][j]
	}
	beamAbove := func(i, j int) bool {
		above := at(i-1, j)
		return above == '|' || above == 'S'

	}
	for {
		done := true
		set := func(i, j int, c byte) {
			if input[i][j] != c {
				done = false
			}
			input[i][j] = c
		}
		split := func(i, j int) {
			set(i, j-1, '|')
			set(i, j+1, '|')
		}
		continueBeam := func(i, j int) {
			set(i, j, '|')
		}
		for i := range input {
			if i == 0 {
				continue
			}
			for j, c := range input[i] {
				switch c {
				case '.':
					if beamAbove(i, j) {
						continueBeam(i, j)
					}
				case '^':
					if beamAbove(i, j) {
						split(i, j)
					}
				}
			}
		}

		if done {
			break
		}
	}

	// count splits
	splits := 0
	for i := range input {
		if i == 0 {
			continue
		}
		for j := range input[0] {
			if at(i, j) == '^' && beamAbove(i, j) {
				splits++
			}

		}
	}

	return splits
}
