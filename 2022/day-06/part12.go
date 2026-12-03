package main

import (
	"embed"
	_ "embed"
	"fmt"
	"io"
	"log"
)

//go:embed input.txt
var inputFiles embed.FS

func main() {
	input := ReadInput()
	part1(input)
	part2(input)
}

// like 5 mins
func part1(input string) {
	for i := 4 - 1; i < len(input); i++ {
		u := countUnique(input[i-4+1 : i+1])
		if u == 4 {
			fmt.Println(i + 1)
			return
		}
	}
}

// like 5  mins
func part2(input string) {
	for i := 14 - 1; i < len(input); i++ {
		u := countUnique(input[i-14+1 : i+1])
		if u == 14 {
			fmt.Println(i + 1)
			return
		}
	}
}

func countUnique(s string) int {
	m := map[rune]struct{}{}
	for _, c := range s {
		m[c] = struct{}{}
	}
	return len(m)
}

func ReadInput() string {
	f, err := inputFiles.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	buf, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	return string(buf)
}
