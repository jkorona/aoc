package main

import (
	"fmt"
	"os"

	aoc_2025 "github.com/jkorona/aoc/2025"
	aoc_2026 "github.com/jkorona/aoc/2026"
)

var solutions = map[string]map[string]func(){
	"2025": aoc_2025.AoC_2026,
	"2026": aoc_2026.AoC_2026,
}

func main() {
	year := os.Args[1]
	day := os.Args[2]

	if ss, ok := solutions[year]; ok {
		if solution, ok := ss[day]; ok {
			solution()
		} else {
			fmt.Printf("No solution found for day %s in year %s\n", day, year)
		}
	} else {
		fmt.Printf("No solution found for year %s\n", year)
	}
}
