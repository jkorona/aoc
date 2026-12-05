package aoc2026_day5

import (
	"strconv"
	"strings"

	"github.com/jkorona/aoc/utils"
)

func Run() {
	data := utils.ReadFile("./2026/05/input.txt")
	exprs := strings.Split(data, " ")
	btns := make([]TransformFn, 0)

	for _, expr := range exprs {
		for _, f := range factories {
			if btn, ok := f(expr); ok {
				btns = append(btns, btn)
				break
			}
		}
	}

	run1(btns)
	run2(btns)
}

func run1(btns []TransformFn) {
	set := make(map[string]bool)
	for i := range len(btns) {
		for j := range len(btns) {
			for k := range len(btns) {
				v := btns[i](btns[j](btns[k]("0")))
				set[v] = true
			}
		}
	}
	println(sum(set))
}

func sum(set map[string]bool) int {
	sum := 0
	for str := range set {
		num, _ := strconv.Atoi(str)
		sum += num
	}

	return sum
}

func run2(btns []TransformFn) {
	set := make(map[string]bool)

	queue := utils.NewQueue[string]()
	queue.Enqueue("0")

	for !queue.IsEmpty() {
		expr, _ := queue.Dequeue()
		for _, btn := range btns {
			result := btn(expr)
			if _, ok := set[result]; ok || len(result) > 4 {
				continue
			}
			set[result] = true
			queue.Enqueue(result)
		}
	}
	println(sum(set))
}
