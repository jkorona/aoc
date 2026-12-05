package aoc2026_day4

import (
	"strings"

	"github.com/jkorona/aoc/utils"
)

func Run() {
	barcodes := utils.ReadLinesFromFile("./2026/04/input.txt")
	run1(barcodes)
	run2(barcodes)
}

func run1(barcodes []string) {
	numOfInstructions := 0
	for _, barcode := range barcodes {
		numOfInstructions += calc(barcode)
	}
	println(numOfInstructions)
}

func run2(barcodes []string) {
	barcode := strings.Join(barcodes, "")
	numOfInstructions := calc(barcode)
	println(numOfInstructions)
}

func calc(barcode string) int {
out:
	for chunkSize := 1; chunkSize < len(barcode); chunkSize++ {
		for chunkPos := range chunkSize {
			if !matches(barcode, chunkPos, chunkSize) {
				continue out
			}
		}
		return chunkSize
	}
	return len(barcode)
}

func matches(barcode string, chunkPos, chunkSize int) bool {
	set := make(map[string]bool)
	for i := chunkPos; i < len(barcode); i += chunkSize {
		char := string(barcode[i])
		if char != "?" {
			set[char] = true
			if len(set) > 1 {
				break
			}
		}
	}
	return len(set) <= 1
}
