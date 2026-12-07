package aoc2026_day7

import (
	"fmt"
	"strconv"

	"github.com/jkorona/aoc/utils"
)

func Run() {
	data := utils.ReadLinesFromFile("./2026/07/input.txt")

	insts := make(map[string]*Descriptor)
	for _, line := range data {
		insts[id(line)] = parse(line)
	}

	run1(insts)
	run2(insts)
}

func run1(insts map[string]*Descriptor) {
	x, y := find(insts, "SHOVEL")
	fmt.Printf("%d,%d\n", x, y)
}

// func run2(insts map[string]*Descriptor) {
// 	x, y := find(insts, "X")
// 	fmt.Printf("%d,%d\n", x, y)
// }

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
