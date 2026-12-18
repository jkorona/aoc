package aoc2026_day09

import (
	"github.com/jkorona/aoc/utils"
)

func Run() {
	data := utils.ReadLinesFromFile("./2026/09/input.txt")

	mx := utils.NewMatrix(data)
	run1(mx)
	run2(mx)
}

func deduct(mx *utils.Matrix) {
	changed := true
	for changed {
		changed = false
		mx.ForEach(func(c *utils.MatrixCursor) {
			if c.Value() == '.' {
				if symbol, ok := fix(c); ok {
					changed = true
					c.Set(symbol)
				}
			}
		})
	}
}

func run1(mx utils.Matrix) {
	deduct(&mx)
	println(price(&mx))
}

type Trace struct {
	pos utils.Point
	alt rune
}

func fill(mx *utils.Matrix) bool {
	c := mx.Cursor()
	s := utils.NewStack[Trace]()
	total := (len(*mx) * len((*mx)[0])) - len(mx.FindAll('#'))
	for {
		for c.Value() != '.' {
			ok := false
			if c, ok = c.Next(); !ok {
				mx.Print()
				isLoop, size := walk(mx.Cursor())
				if isLoop && size == total {
					return true
				}
				return false
			}
		}
		rewind := false
		symbols := trace(c)
		switch len(symbols) {
		case 0:
			rewind = true
		case 1:
			c.Set(symbols[0])
			s.Push(Trace{pos: c.Point(), alt: '?'})
		case 2:
			c.Set(symbols[0])
			s.Push(Trace{pos: c.Point(), alt: symbols[1]})
		default:
			continue
		}
		if !rewind {
			isLoop, size := walk(c)
			if isLoop && size == total {
				return true
			}
			if !isLoop {
				continue
			}
		}
		trace, ok := s.Pop()
		for ok {
			c = mx.Cursor().Get(trace.pos.X, trace.pos.Y)
			if trace.alt != '?' {
				c.Set(trace.alt)
				s.Push(Trace{pos: c.Point(), alt: '?'})
				break
			}
			c.Set('.')
			trace, ok = s.Pop()
		}
	}
}

func run2(mx utils.Matrix) {
	deduct(&mx)
	fill(&mx)
	println(price(&mx))
}
