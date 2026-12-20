package aoc2026_day12

import "github.com/jkorona/aoc/utils"

func Run() {
	data := utils.ReadLinesFromFile("./2026/12/input.txt")
	solver := NewWarehoseSolver(parse(data))
	println(solver.solve())
}
