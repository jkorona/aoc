package aoc2026_day12

import "github.com/jkorona/aoc/utils"

type Schematic struct {
	recursiveModes map[string][]string
	mundaneModes   map[string][]string
}

type Side string

const (
	North Side = "N"
	East  Side = "E"
	South Side = "S"
	West  Side = "W"
)

var flip map[Side]Side = map[Side]Side{
	North: South,
	South: North,
	East:  West,
	West:  East,
}

type Signposts map[Side]map[Side]int
type Distances map[utils.Point]int
type Trace struct {
	point utils.Point
	entry Side
	dist  int
}
