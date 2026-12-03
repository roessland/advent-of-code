package day21

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart12(t *testing.T) {
	// 029A
	assert.Equal(t, 1, NumDist('A', '0'))
	assert.Equal(t, 1, NumDist('0', '2'))
	assert.Equal(t, 3, NumDist('2', '9'))
	assert.Equal(t, 3, NumDist('9', 'A'))

	assert.Equal(t, 0, DirDist('A', 'A'))
	assert.Equal(t, 1, T(0, 'A', '^')) // ^
	assert.Equal(t, 2, T(1, 'A', '^')) // <A
	assert.Equal(t, T(2, 'A', '<')+T(2, '<', 'A'), T(3, 'A', '^'))
	assert.Equal(t, T(2, 'A', '<')+T(2, '<', 'A'), T(3, 'A', '^'))

	// 029A
	assert.Equal(t, 4, T(1, 'A', '<')) // A<
	assert.Equal(t, 4, T(1, '<', 'A')) // <A
	assert.Equal(t, 2, T(1, 'A', '^')) // A^
	assert.Equal(t, 2, T(1, '^', 'A')) // ^A
	assert.Equal(t, 2, T(1, 'A', '>')) // A>
	assert.Equal(t, 3, T(1, '>', '^')) // >^
	assert.Equal(t, 1, T(1, '^', '^')) // ^^
	assert.Equal(t, 2, T(1, '^', 'A')) // ^A
	assert.Equal(t, 3, T(1, 'A', 'v')) // Av
	assert.Equal(t, 1, T(1, 'v', 'v')) // vv
	assert.Equal(t, 1, T(1, 'v', 'v')) // vv
	assert.Equal(t, 3, T(1, 'v', 'A')) // vA

	L1 := len("v<<A>>^A<A>AvA<^AA>A<vAAA>^A")
	n1 := 1
	p1 := 0
	p1 += T(n1, 'A', '<')
	p1 += T(n1, '<', 'A')
	p1 += T(n1, 'A', '^')
	p1 += T(n1, '^', 'A')
	p1 += T(n1, 'A', '>')
	p1 += T(n1, '>', '^')
	p1 += T(n1, '^', '^')
	p1 += T(n1, '^', 'A')
	p1 += T(n1, 'A', 'v')
	p1 += T(n1, 'v', 'v')
	p1 += T(n1, 'v', 'v')
	p1 += T(n1, 'v', 'A')
	assert.Equal(t, L1, p1)

	// A<
	// v<<A
	// v<A<AA>>^A
	// <vA<AA>>^A vAA<^A>A<v<A>>^AvA^A<vA>^A<v<A>^A>AAvA^A<v<A>A>^AAAvA<^A>Av<<A>>^A<A>AvA<^AA>A<vAAA>^A<A^A>^^AvvvA
	// ----------
	assert.Equal(t, 10, T(2, 'A', '<'))

	// <A
	// >>^A
	// vA A ^<A >A
	//
	// <vA<AA>>^A vAA<^A>A <v<A>>^AvA^A<vA>^A<v<A>^A>AAvA^A<v<A>A>^AAAvA<^A>Av<<A>>^A<A>AvA<^AA>A<vAAA>^A<A^A>^^AvvvA
	//            --------
	assert.Equal(t, 1, T(0, '<', 'A'))
	assert.Equal(t, 4, T(1, '<', 'A'))
	assert.Equal(t, 8, T(2, '<', 'A'))

	// A^
	// <A
	// v<<A >>^A
	assert.Equal(t, 8, T(2, 'A', '^'))

	// ^A
	// >A
	// vA^A
	assert.Equal(t, 4, T(2, '^', 'A'))

	// A>
	// vA
	// v<A>^A
	assert.Equal(t, 6, T(2, 'A', '>'))

	// >^
	// ^<A
	// <A v<A >>^A
	assert.Equal(t, 9, T(2, '>', '^'))

	// ^^
	// A
	// A
	assert.Equal(t, 1, T(2, '^', '^'))

	// ^A
	// >A
	// vA ^A
	assert.Equal(t, 4, T(2, '^', 'A'))

	// Av
	// v<A
	// v<A <A >>^A
	assert.Equal(t, 9, T(2, 'A', 'v'))

	// vv
	// A
	// A
	assert.Equal(t, 1, T(2, 'v', 'v'))

	// vv
	// A
	// A
	assert.Equal(t, 1, T(2, 'v', 'v'))

	// vA
	// >^A
	// vA ^<A >A
	assert.Equal(t, 7, T(2, 'v', 'A'))

	// vAA<^A>A<v<A>>^AvA^A<vA>^A<v<A>^A>AAvA^A<v<A>A>^AAAvA<^A>Av<<A>>^A<A>AvA<^AA>A<vAAA>^A<A^A>^^AvvvA")
	L2 := len("<vA<AA>>^AvAA<^A>A<v<A>>^AvA^A<vA>^A<v<A>^A>AAvA^A<v<A>A>^AAAvA<^A>A")
	n2 := 2
	p2 := 0
	p2 += T(n2, 'A', '<')
	p2 += T(n2, '<', 'A')
	p2 += T(n2, 'A', '^')
	p2 += T(n2, '^', 'A')
	p2 += T(n2, 'A', '>')
	p2 += T(n2, '>', '^')
	p2 += T(n2, '^', '^')
	p2 += T(n2, '^', 'A')
	p2 += T(n2, 'A', 'v')
	p2 += T(n2, 'v', 'v')
	p2 += T(n2, 'v', 'v')
	p2 += T(n2, 'v', 'A')
	assert.Equal(t, L2, p2)
	assert.Equal(t, 68, L2)

	// assert.Equal(t, 3, Taps("012", 0))
	// assert.Equal(t, 1, Taps("A", 1))
	// assert.Equal(t, 2, Taps("0", 1))
	// assert.Equal(t, 4, Taps("02", 1))
	// assert.Equal(t, 8, Taps("029", 1))
	// assert.Equal(t, 12, Taps("029A", 1))

	// Keypad: 02 (dist 1, 1)
	// Keypad 1: <A^A
	// Keypad 2: v<<A >>^A <A >A
	// assert.Equal(t, 2, Taps("02", 0))
	// assert.Equal(t, 4, Taps("02", 1))
	// assert.Equal(t, 12, Taps("02", 2))
	// assert.Equal(t, 28, Taps("029A", 2))
	// assert.Equal(t, 28, Taps("029A", 2))

	// {
	// 	one, two := day20.Part12("input.txt")
	// 	assert.Equal(t, 1307, one)
	// 	assert.Equal(t, 986545, two)
	// }
	assert.Equal(t, len("<vA<AA>>^AvAA<^A>A<v<A>>^AvA^A<vA>^A<v<A>^A>AAvA^A<v<A>A>^AAAvA<^A>A"), What("029A", 2), "029a")
	assert.Equal(t, len("<v<A>>^AAAvA^A<vA<AA>>^AvAA<^A>A<v<A>A>^AAAvA<^A>A<vA>^A<A>A"), What("980A", 2), "980a")
	assert.Equal(t, len("<v<A>>^A<vA<A>>^AAvAA<^A>A<v<A>>^AAvA^A<vA>^AA<A>A<v<A>A>^AAAvA<^A>A"), What("179A", 2), "179a")
	assert.Equal(t, len("<v<A>>^AA<vA<A>>^AAvAA<^A>A<vA>^A<A>A<vA>^A<A>A<v<A>A>^AAvA<^A>A"), What("456A", 2), "456a")
	assert.Equal(t, len("<v<A>>^AvA^A<vA<AA>>^AAvA<^A>AAvA^A<vA>^AA<A>A<v<A>A>^AAAvA<^A>A"), What("379A", 2), "379a")

	a, b := Part12("input-ex1.txt")
	assert.Equal(t, 126384, a)
	assert.Equal(t, 154115708116294, b)

	a2, b2 := Part12("input.txt")
	assert.Equal(t, 217662, a2)
	assert.Equal(t, 263617786809000, b2)
}
