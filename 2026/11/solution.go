package aoc2026_day11

import (
	"slices"

	"github.com/jkorona/aoc/utils"
)

func Run() {
	program := utils.ReadLinesFromFile("./2026/11/input.txt")

	run1(program)
	run2(program)
}

func run1(program []string) {
	println(executeProgram(program, 2026))
}

func run2(program []string) {
	ranges := []Range{{2026, 2026}}
	slices.Reverse(program)
	for _, line := range program {
		ranges = merge(transform(line, ranges))
	}

	sum := 0
	for _, r := range ranges {
		sum += int(r.hi) - int(r.lo) + 1
	}

	println(sum)
}

func executeProgram(program []string, acc int64) int64 {
	for _, expr := range program {
		acc = parse(expr)(acc)
	}
	return acc
}
