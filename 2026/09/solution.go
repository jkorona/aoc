package aoc2026_day09

import "github.com/jkorona/aoc/utils"

func Run() {
	data := utils.ReadLinesFromFile("./2026/09/test.txt")

	mx := utils.NewMatrix(data)
	run1(mx)
}

func run1(mx utils.Matrix) {
	mx.ForEach(func(c *utils.MatrixCursor) {

	})
}
