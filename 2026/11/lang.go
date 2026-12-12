package aoc2026_day11

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
)

func op(token string, reverse bool) func(a, b int64) int64 {
	return func(a, b int64) int64 {
		if token == "+" && !reverse {
			return a + b
		}
		return a - b
	}
}

func val(token string) func(acc int64) int64 {
	return func(acc int64) int64 {
		if token == "acc" {
			return acc
		}
		num, _ := strconv.Atoi(token)
		return int64(num)
	}
}

func cond(cmp string, p string, reverse bool) func(acc int64) bool {
	return func(acc int64) bool {
		if cmp == "" {
			return true
		}
		value := val(p)(acc)
		if cmp == ">" && !reverse {
			return acc > value
		}
		return acc < value
	}
}

func parse(expr string) func(acc int64) int64 {
	var re regexp.Regexp = *regexp.MustCompile(`acc = (acc|-?\d+) ([+-]) (acc|-?\d+)(?: if acc ([<>]) (-?\d+))?`)
	matches := re.FindStringSubmatch(expr)
	if len(matches) == 0 {
		panic(fmt.Errorf("Unknown expression: %v", expr))
	}

	exec := func(acc int64) int64 {
		if cond(matches[4], matches[5], false)(acc) {
			return op(matches[2], false)(val(matches[1])(acc), val(matches[3])(acc))
		}
		return acc
	}

	return exec
}

type Range struct {
	lo int64
	hi int64
}

func transform(expr string, ranges []Range) []Range {
	var re regexp.Regexp = *regexp.MustCompile(`acc = (acc|-?\d+) ([+-]) (acc|-?\d+)(?: if acc ([<>]) (-?\d+))?`)
	matches := re.FindStringSubmatch(expr)

	newRanges := make([]Range, 0)

	for _, r := range ranges {
		var (
			newLo int64
			newHi int64
		)

		if matches[2] == "+" {
			value, _ := strconv.Atoi(matches[3])
			newLo = r.lo - int64(value)
			newHi = r.hi - int64(value)
		}

		if matches[2] == "-" {
			value, _ := strconv.Atoi(matches[1])
			newLo = int64(value) - r.hi
			newHi = int64(value) - r.lo
		}

		switch matches[4] {
		case ">":
			value, _ := strconv.Atoi(matches[5])
			newRanges = append(newRanges, Range{lo: max(newLo, int64(value+1)), hi: newHi})
			newRanges = append(newRanges, Range{lo: r.lo, hi: min(r.hi, int64(value))})
		case "<":
			value, _ := strconv.Atoi(matches[5])
			newRanges = append(newRanges, Range{lo: newLo, hi: min(newHi, int64(value-1))})
			newRanges = append(newRanges, Range{lo: max(r.lo, int64(value)), hi: r.hi})
		default:
			newRanges = append(newRanges, Range{lo: newLo, hi: newHi})
		}
	}

	return newRanges
}

func merge(ranges []Range) []Range {
	newRanges := make([]Range, 0)
	slices.SortFunc(ranges, func(a, b Range) int {
		return int(a.lo) - int(b.lo)
	})
	for _, r := range ranges {
		if r.lo > r.hi {
			continue
		}
		var (
			lo int64 = math.MaxInt64
			hi int64 = math.MaxInt64
		)
		if len(newRanges) > 0 {
			lo = newRanges[len(newRanges)-1].lo
			hi = newRanges[len(newRanges)-1].hi
		}

		if r.lo <= hi+1 && r.hi >= lo-1 {
			newRanges[len(newRanges)-1] = Range{lo: min(r.lo, lo), hi: max(r.hi, hi)}
		} else {
			newRanges = append(newRanges, r)
		}
	}
	return newRanges
}
