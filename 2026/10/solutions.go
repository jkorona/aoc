package aoc2026_day10

import "github.com/jkorona/aoc/utils"

func Run() {
	data := utils.ReadLinesFromFile("./2026/10/test.txt")

	chunks := [][]string{
		{},
	}
	for _, line := range data {
		chunks[len(chunks)-1] = append(chunks[len(chunks)-1], line)
		if line == "" {
			chunks = append(chunks, []string{})
		}
	}

	run1(chunks)
	run2(chunks)
}

func run1(chunks [][]string) {
	dists := make([]int, 0)
	for _, chunk := range chunks {
		dists = append(dists, solveOne(chunk))
	}

	println(utils.Mul(dists))
}

func run2(chunks [][]string) {
	println(len(chunks))
}

func solveOne(data []string) int {
	mx := utils.NewMatrix(data)

	dists := make([]int, 0)
	for _, robot := range mx.FindAll('@') {
		dists = append(dists, bfs(robot))
	}

	return utils.Sum(dists)
}

func bfs(c *utils.MatrixCursor) int {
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
			return current.Distance
		}

		for _, adj := range cursor.Adjecent() {
			if adj.Value() == '#' || visited[adj.ID()] {
				continue
			}
			visited[adj.ID()] = true
			queue.Enqueue(Node{Cursor: *adj, Distance: current.Distance + 1})
		}

	}

	return -1
}
