package aoc2026_day2

import (
	"strings"

	"github.com/jkorona/aoc/utils"
)

func Run() {
	program := utils.ReadFile("./2026/02/input.txt")
	run1(program)
	run2(program)
}

var pattern = map[string]int{
	"r": 1,
	"o": 2,
	"y": 3,
	"g": 4,
	"b": 5,
	"v": 6,
}

func calcDist(start, end int) int {
	d := end - start
	if d > 0 {
		return d
	}
	return 6 + d

}

func run1(program string) {
	steps := strings.Split(program, "")
	current := 1
	distance := 0
	for _, step := range steps {
		if val, ok := pattern[step]; ok {
			distance += calcDist(current, val)
			current = val
		} else {
			panic("Unknown step: " + step)
		}
	}
	println(distance)
}

func run2(program string) {
	steps := strings.Split(program, "")
	dict := make(map[string]int)
	for _, step := range steps {
		dict[step]++
	}

	current := 1
	distance := 0

	for len(dict) > 0 {
		farestColor := ""
		farestDistance := -1
		for color, count := range dict {
			if count > 0 {
				colorValue := pattern[color]
				dist := calcDist(current, colorValue)
				if dist > farestDistance {
					farestDistance = dist
					farestColor = color
				}
			}
		}

		if farestColor == "" {
			break
		}

		distance += farestDistance
		current = pattern[farestColor]
		dict[farestColor]--
		if dict[farestColor] == 0 {
			delete(dict, farestColor)
		}
	}

	println(distance)
}
