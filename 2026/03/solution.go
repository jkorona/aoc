package aoc2026_day3

import (
	"fmt"
	"math"
	"strings"

	"github.com/jkorona/aoc/utils"
)

func Run() {
	data := utils.ReadLinesFromFile("./2026/03/input.txt")
	forest := make([][]string, len(data))
	for i, line := range data {
		forest[i] = strings.Split(line, "")
	}
	run1(forest)
	run2(forest)
}

func run1(forest [][]string) {
	count := 0
	for i := range forest {
		for j := 0; j < len(forest[i]); j++ {
			if !isTree(forest, i, j) {
				continue
			}

			maxSize := int(math.Min(float64(len(forest)-1-i), float64(len(forest[i])-1-j)))
			for k := 1; k <= maxSize; k++ {
				if isTree(forest, i+k, j) {
					if isTree(forest, i, j+k) {
						if isTree(forest, i+k, j+k) {
							count++
						}
					}
				}
			}

		}
	}
	fmt.Println(count)
}

func run2(forest [][]string) {
	count := 0
	for i := range forest {
		for j := 0; j < len(forest[i]); j++ {
			if !isTree(forest, i, j) {
				continue
			}

			for a := 1; a <= len(forest[i])-1-j; a++ {
				for b := 0; b <= len(forest)-1-i; b++ {
					if isTree(forest, i+b, j+a) {
						if isTree(forest, i+a, j-b) {
							if isTree(forest, i+a+b, j+a-b) {
								count++
							}
						}
					}
				}
			}

		}
	}
	fmt.Println(count)
}

func isTree(forest [][]string, i, j int) bool {
	if i < 0 || j < 0 || i >= len(forest) || j >= len(forest[i]) {
		return false
	}
	return forest[i][j] == "#"
}
