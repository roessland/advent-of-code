package day24

import (
	"embed"
	"fmt"
	"sort"
	"strings"

	"github.com/roessland/advent-of-code/2024/aocutil"
)

//go:embed input*.txt
var Input embed.FS

type Type int

func ParseType(typ string) Type {
	switch typ {
	case "XOR":
		return TypeXor
	case "AND":
		return TypeAnd
	case "OR":
		return TypeOr
	}
	panic("unknown type " + typ)
}

func (t Type) String() string {
	switch t {
	case TypeXor:
		return "XOR"
	case TypeAnd:
		return "AND"
	case TypeOr:
		return "OR"
	case TypeConst:
		return "="
	}
	panic("unknown type")
}

const (
	TypeUnknown = 0
	TypeConst   = 1
	TypeAnd     = 2
	TypeOr      = 3
	TypeXor     = 4
)

type Gate struct {
	Name string
	Type Type
	SrcA string
	SrcB string
	Out  bool
	Dsts []string
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (g *Gate) String() string {
	if g.Type == TypeConst {
		return fmt.Sprintf("%s %v", g.Name, boolToInt(g.Out))
	}
	return fmt.Sprintf("%s %s %v %s", g.Name, g.SrcA, g.Type, g.SrcB)
}

func ReadInput(inputName string) (map[string]*Gate, []string) {
	f := aocutil.FSReadFile(Input, inputName)

	gateArr := []Gate{}
	zGates := []string{}

	sections := strings.Split(f, "\n\n")

	for _, line := range strings.Split(sections[0], "\n") {
		if line == "" {
			break
		}
		parts := strings.Split(line, ": ")
		constGate := Gate{
			Name: parts[0],
			Out:  parts[1] == "1",
			Type: TypeConst,
		}
		gateArr = append(gateArr, constGate)
	}

	for _, line := range strings.Split(sections[1], "\n") {
		// vpw XOR mdk -> z16
		parts := strings.Split(line, " ")
		gate := Gate{
			Name: parts[4],
			SrcA: parts[0],
			SrcB: parts[2],
			Type: ParseType(parts[1]),
		}
		gateArr = append(gateArr, gate)

		if gate.Name[0] == 'z' {
			zGates = append(zGates, gate.Name)
		}
	}

	sort.Strings(zGates)

	gs := make(map[string]*Gate)
	for _, gate := range gateArr {
		gs[gate.Name] = &gate
	}

	for _, gate := range gateArr {
		if gate.Type == TypeConst {
			continue
		}

		gs[gate.SrcA].Dsts = append(gs[gate.SrcA].Dsts, gate.Name)
		gs[gate.SrcB].Dsts = append(gs[gate.SrcB].Dsts, gate.Name)
	}

	return gs, zGates
}

func Update(gs map[string]*Gate, name string) {
	g, ok := gs[name]
	if !ok {
		panic("gate not found: " + name)
	}
	before := g.Out
	_ = before
	switch g.Type {
	case TypeConst:
		fmt.Println("const", g.Name, g.Out)
		return
	case TypeAnd:
		g.Out = gs[g.SrcA].Out && gs[g.SrcB].Out
	case TypeOr:
		g.Out = gs[g.SrcA].Out || gs[g.SrcB].Out
	case TypeXor:
		g.Out = gs[g.SrcA].Out != gs[g.SrcB].Out
	}

	if before != g.Out {
		for _, dst := range g.Dsts {
			Update(gs, dst)
		}
	}
}

func Part1(gates map[string]*Gate, zGates []string) int {
	for i := 0; i < 10; i++ {
		for _, g := range gates {
			Update(gates, g.Name)
		}
	}

	fmt.Println()
	z := 0
	for _, g := range zGates {
		n := aocutil.Atoi(g[1:])
		z += boolToInt(gates[g].Out) << n
	}
	return z
}
