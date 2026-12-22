package aoc2026_day7

import (
	"fmt"
	"strconv"

	"github.com/jkorona/aoc/utils"
)

func Run() {
	data := utils.ReadLinesFromFile("./2026/07/input.txt")

	run1(data)
	run2(data)
}

func run1(data []string) {
	insts := make(map[string]*Descriptor)
	for _, line := range data {
		insts[id(line)] = parse(line)
	}
	x, y := find(insts, "SHOVEL")
	fmt.Printf("%d,%d\n", x, y)
}

func find(insts map[string]*Descriptor, pt string) (int, int) {
	desc := insts[pt]

	if desc.x >= 0 {
		return desc.x, desc.y
	}

	var x, y int
	if desc.kind == Between {
		from_x, from_y := find(insts, desc.opts["from"])
		to_x, to_y := find(insts, desc.opts["to"])

		x = (from_x + to_x) / 2
		y = (from_y + to_y) / 2
	}

	if desc.kind == IsFrom {
		dx, _ := strconv.Atoi(desc.opts["dx"])
		dy, _ := strconv.Atoi(desc.opts["dy"])
		from_x, from_y := find(insts, desc.opts["from"])

		x = from_x + dx
		y = from_y + dy
	}

	desc.x = x
	desc.y = y
	return x, y
}

func run2(data []string) {
	equations := make([]*Equation, 0, len(data))
	for _, line := range data {
		desc := parse(line)

		equations = append(equations, descToEquation(id(line), desc))
	}

	vars := make(map[string]bool)
	for _, eq := range equations {
		for v := range eq.coefficients {
			vars[v] = true
		}
	}

	for v := range vars {
		if v == "X" {
			continue
		}

		var pivot *Equation

		for _, eq := range equations {
			if eq.used || eq.coefficients[v] == 0 {
				continue
			}

			if pivot == nil {
				pivot = eq
				pivot.used = true
				continue
			}

			eliminate(eq, pivot, v)
		}
	}

	for _, eq := range equations {
		if eq.used {
			continue
		}

		if c, ok := eq.coefficients["X"]; ok && len(eq.coefficients) == 1 {
			x := eq.rhsX / c
			y := eq.rhsY / c

			fmt.Printf("%.0f,%.0f\n", x, y)
			return
		}
	}
}
