package aoc2026_day08

import (
	"math"
	"regexp"
	"strconv"

	"github.com/jkorona/aoc/utils"
)

func Run() {
	data := utils.ReadLinesFromFile("./2026/08/input.txt")

	seed := regexp.MustCompile(`Seed: (\w+)`).FindStringSubmatch(data[0])[1]
	startStr := regexp.MustCompile(`Password start: (\d+)`).FindStringSubmatch(data[1])[1]
	lengthStr := regexp.MustCompile(`Password length: (\d+)`).FindStringSubmatch(data[2])[1]

	start, _ := strconv.Atoi(startStr)
	length, _ := strconv.Atoi(lengthStr)

	run1(seed, start, length)
	run2(seed, start, length)
}

func run1(seed string, start, length int) {
	generated := seed

	ptr := 0
	for len(generated) < start+length {
		generated += utils.Reverse([]rune(generated[ptr : ptr+ptr+1]))
		ptr++
	}

	println(generated[start-1 : start-1+length])
}

func run2(seed string, start, length int) {
	offset := 100000000000000
	start = start - 1 + offset

	for i := range length {
		j := start + i
		for j >= len(seed) {
			n := int(math.Ceil((-1 + math.Sqrt(float64(1+(8*(j+1-len(seed)))))) / 2))
			j = len(seed) - 2 - j + n + ((n+1)*n)/2
		}
		print(string(seed[j]))
	}
	print("\n")
}
