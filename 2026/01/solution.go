package aoc2026_day1

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	. "github.com/jkorona/aoc/utils"
)

var test = []string{
	"57",
	"57",
	"55",
	"57",
	"76",
	"78",
	"57",
	"45",
	"43",
	"78",
	"43",
	"76",
	"43",
	"78",
	"57",
	"45",
	"57",
	"76",
	"43",
	"43",
	"76",
}

type Entry struct {
	Key   string
	Count int
}

func Run() {
	run1()
}

func run1() {
	// input := test
	input := ReadLinesFromFile("./2026/01/input.txt")
	dict := make(map[string]Entry)
	for _, t := range input {
		if entry, ok := dict[t]; ok {
			entry.Count++
			dict[t] = entry
		} else {
			dict[t] = Entry{Key: t, Count: 1}
		}
	}

	sortedValues := slices.SortedFunc(maps.Values(dict), func(a, b Entry) int {
		// return b.Count - a.Count // part 1
		return a.Count - b.Count // part 2
	})

	var (
		a, _ = strconv.Atoi(sortedValues[0].Key)
		b, _ = strconv.Atoi(sortedValues[1].Key)
		c, _ = strconv.Atoi(sortedValues[2].Key)
	)

	fmt.Println(a * b * c)
}
