package aoc2026_day7

import (
	"regexp"
	"strconv"
)

type Kind string

const (
	Between Kind = "between"
	IsAt    Kind = "is_at"
	IsFrom  Kind = "is_from"
)

type Descriptor struct {
	kind Kind
	opts map[string]string
	x    int
	y    int
}
type Parser func(input string) (*Descriptor, bool)

var parsers = []Parser{
	func(input string) (*Descriptor, bool) {
		re := regexp.MustCompile(`is between ([A-Z]+) and ([A-Z]+)`)
		matches := re.FindStringSubmatch(input)

		if len(matches) == 0 {
			return nil, false
		}

		return &Descriptor{
			kind: Between,
			opts: map[string]string{
				"from": matches[1],
				"to":   matches[2],
			},
			x: -1,
			y: -1,
		}, true
	},
	func(input string) (*Descriptor, bool) {
		re := regexp.MustCompile(`is at (\d+),(\d+)`)
		matches := re.FindStringSubmatch(input)

		if len(matches) == 0 {
			return nil, false
		}

		x, _ := strconv.Atoi(matches[1])
		y, _ := strconv.Atoi(matches[2])

		return &Descriptor{
			kind: IsAt,
			x:    x,
			y:    y,
		}, true
	},
	func(input string) (*Descriptor, bool) {
		re := regexp.MustCompile(`is ([+-]\d+),([+-]\d+) from ([A-Z]+)`)
		matches := re.FindStringSubmatch(input)

		if len(matches) == 0 {
			return nil, false
		}

		return &Descriptor{
			kind: IsFrom,
			opts: map[string]string{
				"dx":   matches[1],
				"dy":   matches[2],
				"from": matches[3],
			},
			x: -1,
			y: -1,
		}, true
	},
}

var re *regexp.Regexp = regexp.MustCompile(`([A-Z]+)`)

func id(input string) string {
	return re.FindString(input)
}

func parse(input string) *Descriptor {
	for _, parser := range parsers {
		if desc, ok := parser(input); ok {
			return desc
		}
	}
	return nil
}
