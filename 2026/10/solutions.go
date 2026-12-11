package aoc2026_day10

import (
	"container/heap"
	"strings"

	"github.com/jkorona/aoc/utils"
)

func Run() {
	data := utils.ReadLinesFromFile("./2026/10/input.txt")

	chunks := [][]string{
		{},
	}
	for _, line := range data {
		chunks[len(chunks)-1] = append(chunks[len(chunks)-1], line)
		if line == "" {
			chunks = append(chunks, []string{})
		}
	}

	ends := run1(chunks)
	run2(chunks, ends)
}

func run1(chunks [][]string) [][]utils.Point {
	dists := make([]int, 0)
	chunkEnds := make([][]utils.Point, 0)
	for _, chunk := range chunks {
		dist, ends := solveOne(chunk)
		dists = append(dists, dist)
		chunkEnds = append(chunkEnds, ends)
	}

	println(utils.Mul(dists))
	return chunkEnds
}

func run2(chunks [][]string, ends [][]utils.Point) {
	dists := make([]int, 0)
	for i, chunk := range chunks {
		mx := utils.NewMatrix(chunk)
		dist := aStar(mx.FindAll('@'), ends[i])
		dists = append(dists, dist)
	}

	println(utils.Mul(dists))
}

func solveOne(data []string) (int, []utils.Point) {
	mx := utils.NewMatrix(data)

	dists := make([]int, 0)
	ends := make([]utils.Point, 0)
	for _, robot := range mx.FindAll('@') {
		result := bfs(robot)
		ends = append(ends, result.shelter)
		dists = append(dists, result.distance)
	}

	return utils.Sum(dists), ends
}

type SearchResult struct {
	distance int
	shelter  utils.Point
}

func bfs(c *utils.MatrixCursor) SearchResult {
	type Node struct {
		Cursor   utils.MatrixCursor
		Distance int
	}

	queue := utils.NewQueue[Node]()
	queue.Enqueue(Node{Cursor: *c, Distance: 0})

	visited := map[string]bool{
		c.ID(): true,
	}

	for !queue.IsEmpty() {
		current, _ := queue.Dequeue()
		cursor := current.Cursor

		if cursor.Value() == 'S' {
			return SearchResult{
				distance: current.Distance,
				shelter:  cursor.Point(),
			}
		}

		for _, adj := range cursor.Adjecent() {
			if adj.Value() == '#' || visited[adj.ID()] {
				continue
			}
			visited[adj.ID()] = true
			queue.Enqueue(Node{Cursor: *adj, Distance: current.Distance + 1})
		}

	}

	return SearchResult{distance: -1, shelter: utils.Point{X: -1, Y: -1}}
}

func aStar(starts []*utils.MatrixCursor, ends []utils.Point) int {
	dirs := []utils.Point{
		{X: 1, Y: 0},
		{X: -1, Y: 0},
		{X: 0, Y: 1},
		{X: 0, Y: -1},
	}

	pq := &PriorityQueue{}
	heap.Init(pq)

	heap.Push(pq, Node{
		Points: starts,
		G:      0,
		F:      heuristic(starts, ends),
	})

	gScore := map[string]int{id(starts): 0}

	for pq.Len() > 0 {
		current := heap.Pop(pq).(Node)

		if current.G > gScore[id(current.Points)] {
			continue
		}

		if done(current.Points, ends) {
			return current.G
		}

		for _, dir := range dirs {
			newCursors := make([]*utils.MatrixCursor, 0)
			for _, c := range current.Points {
				if next, potato := c.GetMovedBy(dir.X, dir.Y); potato && next.Value() != '#' {
					newCursors = append(newCursors, next)
					continue
				}
				newCursors = append(newCursors, c)
			}

			tentativeG := current.G + 1
			previousG, visited := gScore[id(newCursors)]

			if visited && tentativeG >= previousG {
				continue
			}

			gScore[id(newCursors)] = tentativeG
			heap.Push(pq, Node{
				Points: newCursors,
				G:      tentativeG,
				F:      tentativeG + heuristic(newCursors, ends),
			})

		}
	}

	return -1
}

func done(cursors []*utils.MatrixCursor, ends []utils.Point) bool {
	for i, c := range cursors {
		if c.Point() != ends[i] {
			return false
		}
	}
	return true
}

func id(cursors []*utils.MatrixCursor) string {
	ids := make([]string, 0)
	for _, c := range cursors {
		ids = append(ids, c.ID())
	}
	return strings.Join(ids, ":")
}

func heuristic(cursors []*utils.MatrixCursor, ends []utils.Point) int {
	max := 0
	for i, c := range cursors {
		curr := manhattan(c.Point(), ends[i])
		if curr > max {
			max = curr
		}
	}
	return max
}

func manhattan(a, b utils.Point) int {
	return abs(a.X-b.X) + abs(a.Y-b.Y)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
