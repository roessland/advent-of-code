package day21

import (
	"embed"
	"strings"

	"github.com/roessland/advent-of-code/2024/aocutil"
	"github.com/roessland/gopkg/mathutil"
)

//go:embed input*.txt
var Input embed.FS

type Code struct {
	Seq []byte
	Num int
}

type Pos struct {
	X, Y int
}

func PosDist(a, b Pos) int {
	return mathutil.AbsInt(a.X-b.X) + mathutil.AbsInt(a.Y-b.Y)
}

var numPos = map[byte]Pos{
	'7': {0, 0},
	'8': {1, 0},
	'9': {2, 0},
	'4': {0, 1},
	'5': {1, 1},
	'6': {2, 1},
	'1': {0, 2},
	'2': {1, 2},
	'3': {2, 2},
	'0': {1, 3},
	'A': {2, 3},
}

var dirPos = map[byte]Pos{
	'^': {1, 0},
	'A': {2, 0},
	'<': {0, 1},
	'v': {1, 1},
	'>': {2, 1},
}

func NumDist(a, b byte) int {
	aPos, bPos := numPos[a], numPos[b]
	return PosDist(aPos, bPos)
}

func DirDist(a, b byte) int {
	aPos, bPos := dirPos[a], dirPos[b]
	return PosDist(aPos, bPos)
}

func ReadInput(inputName string) (m []Code) {
	codes := []Code{}
	for _, line := range strings.Split(aocutil.FSReadFile(Input, inputName), "\n") {
		codes = append(codes, Code{Seq: []byte(line), Num: aocutil.Atoi(line[0:3])})
	}

	return codes
}

type Leg struct {
	From, To byte
}

func ForEachLeg(seq []byte) func(func(Leg) bool) {
	return func(yield func(Leg) bool) {
		yield(Leg{'A', seq[0]})
		for i := 0; i < len(seq)-1; i++ {
			if !yield(Leg{seq[i], seq[i+1]}) {
				return
			}
		}
	}
}

// "   ^ A
// " < v >
// B returns keypresses in level above needed to press b when starting at a.
func B(a, b byte) []byte {
	if a == b {
		return []byte{'A'}
	}

	switch [2]byte{a, b} {
	case [2]byte{'^', 'A'}:
		return []byte{'>', 'A'}
	case [2]byte{'^', '<'}:
		return []byte{'v', '<', 'A'}
	case [2]byte{'^', 'v'}:
		return []byte{'v', 'A'}
	case [2]byte{'^', '>'}:
		return []byte{'v', '>', 'A'}

	case [2]byte{'A', '^'}:
		return []byte{'<', 'A'}
	case [2]byte{'A', '<'}:
		return []byte{'v', '<', '<', 'A'}
	case [2]byte{'A', 'v'}:
		return []byte{'<', 'v', 'A'}
	case [2]byte{'A', '>'}:
		return []byte{'v', 'A'}

	case [2]byte{'<', '^'}:
		return []byte{'>', '^', 'A'}
	case [2]byte{'<', 'A'}:
		return []byte{'>', '>', '^', 'A'}
	case [2]byte{'<', 'v'}:
		return []byte{'>', 'A'}
	case [2]byte{'<', '>'}:
		return []byte{'>', '>', 'A'}

	case [2]byte{'v', '^'}:
		return []byte{'^', 'A'}
	case [2]byte{'v', 'A'}:
		return []byte{'^', '>', 'A'}
	case [2]byte{'v', '<'}:
		return []byte{'<', 'A'}
	case [2]byte{'v', '>'}:
		return []byte{'>', 'A'}

	case [2]byte{'>', '^'}:
		return []byte{'<', '^', 'A'}
	case [2]byte{'>', 'A'}:
		return []byte{'^', 'A'}
	case [2]byte{'>', '<'}:
		return []byte{'<', '<', 'A'}
	case [2]byte{'>', 'v'}:
		return []byte{'<', 'A'}
	}
	panic("invalid")
}

var cache = map[[3]byte]int{}

func T(n int, from, to byte) int {
	if n == 0 {
		return 1
	}
	cacheKey := [3]byte{byte(n), from, to}
	cached, ok := cache[cacheKey]
	if ok {
		return cached
	}

	sum := 0
	for leg := range ForEachLeg(B(from, to)) {
		sum += T(n-1, leg.From, leg.To)
	}

	cache[cacheKey] = sum
	return sum
}

func PossiblePaths(a, b byte) []string {
	if a == b {
		return []string{"A"}
	}

	if strings.Contains("789456123", string(a)) && strings.Contains("789456123", string(b)) {
		return Path2(a, b, true, true)
	}

	if strings.Contains("8956230A", string(a)) && strings.Contains("8956230A", string(b)) {
		return Path2(a, b, true, true)
	}

	if strings.Contains("0A", string(a)) && strings.Contains("741", string(b)) {
		return Path2(a, b, true, false)
	}

	if strings.Contains("0A", string(b)) && strings.Contains("741", string(a)) {
		return Path2(a, b, false, true)
	}

	panic("unhandled case " + string(a) + string(b))
}

func Path2(a, b byte, withVertFirst bool, withHorzFirst bool) []string {
	posA := numPos[a]
	posB := numPos[b]
	deltaPos := Pos{posB.X - posA.X, posB.Y - posA.Y}
	vert := ""
	horz := ""
	if deltaPos.Y > 0 {
		vert = strings.Repeat("v", deltaPos.Y)
	} else if deltaPos.Y < 0 {
		vert = strings.Repeat("^", -deltaPos.Y)
	}
	if deltaPos.X > 0 {
		horz = strings.Repeat(">", deltaPos.X)
	} else if deltaPos.X < 0 {
		horz = strings.Repeat("<", -deltaPos.X)
	}
	paths := []string{}
	if withVertFirst {
		paths = append(paths, vert+horz+"A")
	}
	if withHorzFirst {
		paths = append(paths, horz+vert+"A")
	}
	return paths
}

const Inf = 99999999999999999

func What(code string, n int) int {
	code = "A" + code
	total := 0
	for i := 0; i < len(code)-1; i++ {
		from := code[i]
		to := code[i+1]
		legTaps := Inf

		for _, path := range PossiblePaths(from, to) {
			pathTaps := 0
			for leg := range ForEachLeg([]byte(path)) {
				pathTaps += T(n, leg.From, leg.To)
			}
			if pathTaps < legTaps {
				legTaps = pathTaps
			}
		}

		if legTaps == Inf {
			panic("legTaps == Inf")
		}
		total += legTaps
	}
	return total
}

func Part12(inputName string) (int, int) {
	codes := ReadInput(inputName)
	totalComplexity1 := 0
	totalComplexity2 := 0
	for _, code := range codes {
		complexity1 := What(string(code.Seq), 2) * code.Num
		complexity2 := What(string(code.Seq), 25) * code.Num
		totalComplexity1 += complexity1
		totalComplexity2 += complexity2
	}
	return totalComplexity1, totalComplexity2
}

// 308926747404926 too high, 25
//
