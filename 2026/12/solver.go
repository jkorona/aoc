package aoc2026_day12

import (
	"fmt"
	"math"
	"regexp"

	"github.com/jkorona/aoc/utils"
)

var roomRegExp = regexp.MustCompile(`Room "(.)"`)

func parse(data []string) Schematic {
	schematic := Schematic{
		mundaneModes:   make(map[string][]string),
		recursiveModes: make(map[string][]string),
	}
	index := 0
	for index < len(data) {
		matches := roomRegExp.FindStringSubmatch(data[index])
		roomName := matches[1]
		recursiveMode := make([]string, 0)
		for index = index + 2; data[index] != ""; index++ {
			recursiveMode = append(recursiveMode, data[index])
		}
		mundaneMode := make([]string, 0)
		for index = index + 1; index < len(data) && data[index] != ""; index++ {
			mundaneMode = append(mundaneMode, data[index])
		}
		schematic.mundaneModes[roomName] = mundaneMode
		schematic.recursiveModes[roomName] = recursiveMode
		index = index + 2
	}
	return schematic
}

type WarehouseSolver struct {
	schematic        Schematic
	mundaneSignposts map[string]Signposts
	cache            map[string]int
}

func NewWarehoseSolver(schematic Schematic) WarehouseSolver {
	return WarehouseSolver{
		schematic:        schematic,
		mundaneSignposts: make(map[string]Signposts),
		cache:            make(map[string]int),
	}
}

func (ws *WarehouseSolver) solve() int {
	for key, mm := range ws.schematic.mundaneModes {
		ws.mundaneSignposts[key] = solveMundane(mm)
	}
	solution := ws.solveWithCache("T", 9, West, East)
	if solution == math.MaxInt {
		return -1
	}
	return solution
}

func (ws *WarehouseSolver) solveWithCache(id string, level int, entry Side, exit Side) int {
	key := cacheKey(id, level, entry, exit)
	if result, ok := ws.cache[key]; ok {
		return result
	}
	result := ws.solveRecursive(id, level, entry, exit)
	ws.cache[key] = result
	return result
}

func (ws *WarehouseSolver) solveRecursive(id string, level int, entry Side, exit Side) int {
	if level == 0 {
		if dist, ok := ws.mundaneSignposts[id][entry][exit]; ok {
			return dist
		}
		return math.MaxInt
	}
	mx := utils.NewMatrix(ws.schematic.recursiveModes[id])
	entries := map[Side]utils.Point{
		North: {X: mx.Width() / 2, Y: 0},
		East:  {X: mx.Width() - 1, Y: mx.Height() / 2},
		South: {X: mx.Width() / 2, Y: mx.Height() - 1},
		West:  {X: 0, Y: mx.Height() / 2},
	}
	start := entries[entry]
	end := entries[exit]

	visited := map[string]bool{fk(start, entry): true}
	queue := utils.NewQueue[Trace]()
	queue.Enqueue(Trace{point: start, entry: entry, dist: 0})

	for !queue.IsEmpty() {
		trace, _ := queue.Dequeue()
		visited[fk(trace.point, trace.entry)] = true
		cs := mx.CursorAt(trace.point)

		if trace.point == end {
			dist := ws.solveWithCache(string(cs.Value()), level-1, trace.entry, exit)
			if dist != math.MaxInt {
				return trace.dist + dist
			}
			continue
		}

		dirs := map[Side]*utils.MatrixCursor{
			South: val(cs.Up()),
			North: val(cs.Down()),
			East:  val(cs.Left()),
			West:  val(cs.Right()),
		}
		for newEntry, next := range dirs {
			if next == nil {
				continue
			}
			if _, ok := visited[fk(next.Point(), trace.entry)]; !ok {
				newExit := flip[newEntry]
				if newExit != trace.entry {
					dist := ws.solveWithCache(string(cs.Value()), level-1, trace.entry, newExit)
					if dist != math.MaxInt {
						queue.Enqueue(Trace{
							entry: newEntry,
							point: next.Point(),
							dist:  trace.dist + dist + 1,
						})
					}
				}
			}
		}
	}

	return math.MaxInt
}

func solveMundane(room []string) Signposts {
	solution := make(Signposts)
	mx := utils.NewMatrix(room)
	entries := map[Side]utils.Point{
		North: {X: mx.Width() / 2, Y: 0},
		East:  {X: mx.Width() - 1, Y: mx.Height() / 2},
		South: {X: mx.Width() / 2, Y: mx.Height() - 1},
		West:  {X: 0, Y: mx.Height() / 2},
	}

	for entrySide, entryPt := range entries {
		dists := bfs(mx, entryPt)
		solution[entrySide] = make(map[Side]int)

		for exitSide, exitPt := range entries {
			if dist, ok := dists[exitPt]; ok && dist != 0 {
				solution[entrySide][exitSide] = dist
			}
		}
	}
	return solution
}

func bfs(mx utils.Matrix, start utils.Point) Distances {
	dists := Distances{start: 0}
	visited := map[utils.Point]bool{start: true}
	queue := utils.NewQueue[utils.Point]()
	queue.Enqueue(start)

	for !queue.IsEmpty() {
		next, _ := queue.Dequeue()
		for _, n := range mx.CursorAt(next).Adjecent() {
			if n.Value() == '#' {
				continue
			}
			if _, ok := visited[n.Point()]; !ok {
				visited[n.Point()] = true
				dists[n.Point()] = dists[next] + 1
				queue.Enqueue(n.Point())
			}
		}
	}

	return dists
}

func fk(pt utils.Point, dir Side) string {
	return fmt.Sprintf("%d|%d|%s", pt.X, pt.Y, dir)
}

func cacheKey(id string, level int, entry Side, exit Side) string {
	return fmt.Sprintf("%s|%d|%s|%s", id, level, entry, exit)
}

func val[T any](val T, _ bool) T {
	return val
}
