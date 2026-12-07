package aoc2026_day6

import (
	"fmt"
	"math"
	"strings"

	"github.com/jkorona/aoc/utils"
)

type Node struct {
	value     string
	neighbors []*Node
}

func (n *Node) add(nb *Node) {
	n.neighbors = append(n.neighbors, nb)
}

func (n *Node) find(fn func(nb *Node) bool) *Node {
	for _, nb := range n.neighbors {
		if fn(nb) {
			return nb
		}
	}
	return nil
}

func (n *Node) findAll(fn func(nb *Node) bool) []*Node {
	r := make([]*Node, 0)
	for _, nb := range n.neighbors {
		if fn(nb) {
			r = append(r, nb)
		}
	}
	return r
}

func Run() {
	data := utils.ReadLinesFromFile("./2026/06/input.txt")
	nodes := parseNodes(data)

	run1(nodes)
	run2(nodes)
}

func parseNodes(data []string) map[string]*Node {
	nodes := make(map[string]*Node)
	for _, line := range data {
		from, toList := func() (string, string) {
			tmp := strings.Split(line, "-")
			return tmp[0], tmp[1]
		}()

		node, ok := nodes[from]
		if !ok {
			node = &Node{value: from}
			nodes[from] = node
		}

		for _, to := range strings.Split(toList, ",") {
			nb, ok := nodes[to]
			if !ok {
				nb = &Node{value: to}
				nodes[to] = nb
			}
			node.add(nb)
			nb.add(node)
		}
	}
	return nodes
}

func createMx(start *Node, size int, edge *Node) [][]*Node {
	mx := make([][]*Node, size)
	mx[0] = make([]*Node, size)
	// set top right corner
	mx[0][0] = start
	// start the edge
	mx[0][1] = edge

	visited := map[string]bool{
		start.value: true,
		edge.value:  true,
	}

	// fill the rest of top row
	for x := 2; x < size; x++ {
		prev := mx[0][x-1]
		next := prev.find(func(nb *Node) bool {
			return len(nb.neighbors) != 4 && !visited[nb.value]
		})
		visited[next.value] = true
		mx[0][x] = next
	}

	// fill the rest of the matrix, row by row
	for y := 1; y < size; y++ {
		mx[y] = make([]*Node, size)
		for x := 0; x < size; x++ {
			top := mx[y-1][x]
			next := top.find(func(nb *Node) bool {
				return !visited[nb.value]
			})
			visited[next.value] = true
			mx[y][x] = next
		}
	}
	return mx
}

func findCorners(nodes map[string]*Node) []*Node {
	r := make([]*Node, 0)
	for _, n := range nodes {
		if len(n.neighbors) == 2 {
			r = append(r, n)
		}
	}
	return r
}

func run1(nodes map[string]*Node) {
	start := findCorners(nodes)[0]
	edge := start.find(isEdge)
	size := int(math.Sqrt(float64(len(nodes))))
	mx := createMx(start, size, edge)

	center := size / 2
	println(mx[center][center].value)
}

type coord struct {
	x, y int
}

func run2(nodes map[string]*Node) {
	points := map[string]coord{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}
	size := int(math.Sqrt(float64(len(nodes))))
	corners := findCorners(nodes)

	for _, corner := range corners {
		for _, edge := range corner.findAll(isEdge) {
			mx := createMx(corner, size, edge)

			offsets := make(map[int]bool)
			x_offset := 0
			y_offset := 0
			for value, coords := range points {
				new := findCoords(mx, value)

				x_offset = coords.x - new.x
				y_offset = coords.y - new.y

				offsets[x_offset] = true
				offsets[y_offset] = true
			}

			if len(offsets) <= 2 {
				p := findCoords(mx, "2026")

				println(fmt.Sprintf("%d,%d", x_offset+p.x, y_offset+p.y))

				return
			}
		}
	}
}

func findCoords(mx [][]*Node, value string) coord {
	for y, row := range mx {
		for x, cell := range row {
			if cell.value == value {
				return coord{x, y}
			}
		}
	}
	return coord{-1, -1}
}

func isEdge(nb *Node) bool {
	return len(nb.neighbors) == 3
}
