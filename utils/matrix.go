package utils

import (
	"fmt"
	"strings"
)

type Matrix [][]rune

func NewMatrix(data []string) Matrix {
	m := make(Matrix, len(data))
	for y, line := range data {
		m[y] = make([]rune, len(line))
		for x, elem := range line {
			m[y][x] = elem
		}
	}
	return m
}

func (mx *Matrix) Cursor() *MatrixCursor {
	return NewMatrixCursor(mx, 0, 0)
}

func (mx *Matrix) CursorAt(pt Point) *MatrixCursor {
	return NewMatrixCursor(mx, pt.X, pt.Y)
}

func (mx *Matrix) FindAll(pattern rune) []*MatrixCursor {
	all := make([]*MatrixCursor, 0)
	for y, row := range *mx {
		for x, val := range row {
			if val == pattern {
				all = append(all, NewMatrixCursor(mx, x, y))
			}
		}
	}
	return all
}

func (mx *Matrix) FindFn(fn func(c *MatrixCursor) bool) *MatrixCursor {
	for y, row := range *mx {
		for x := range row {
			c := NewMatrixCursor(mx, x, y)
			if fn(c) {
				return c
			}
		}
	}
	return nil
}

func (mx *Matrix) ForEach(fn func(cursor *MatrixCursor)) {
	for y := range *mx {
		for x := range (*mx)[y] {
			fn(mx.Cursor().Get(x, y))
		}
	}
}

func (mx *Matrix) Width() int {
	return len((*mx)[0])
}

func (mx *Matrix) Height() int {
	return len(*mx)
}

func (mx *Matrix) Print() {
	for _, row := range *mx {
		println(strings.Join(strings.Split(string(row), ""), " "))
	}
}

type MatrixCursor struct {
	x, y   int
	matrix *Matrix
}

func NewMatrixCursor(m *Matrix, x, y int) *MatrixCursor {
	return &MatrixCursor{
		x:      x,
		y:      y,
		matrix: m,
	}
}

func (c *MatrixCursor) Value() rune {
	return (*c.matrix)[c.y][c.x]
}

func (c *MatrixCursor) Set(val rune) {
	(*c.matrix)[c.y][c.x] = val
}

func (c *MatrixCursor) Get(x, y int) *MatrixCursor {
	return NewMatrixCursor(c.matrix, x, y)
}

func (c *MatrixCursor) Up() (*MatrixCursor, bool) {
	if c.y == 0 {
		return nil, false
	}
	return NewMatrixCursor(c.matrix, c.x, c.y-1), true
}

func (c *MatrixCursor) Down() (*MatrixCursor, bool) {
	if c.y == len(*c.matrix)-1 {
		return nil, false
	}
	return NewMatrixCursor(c.matrix, c.x, c.y+1), true
}

func (c *MatrixCursor) Right() (*MatrixCursor, bool) {
	if c.x == len((*c.matrix)[c.y])-1 {
		return nil, false
	}
	return NewMatrixCursor(c.matrix, c.x+1, c.y), true
}

func (c *MatrixCursor) Left() (*MatrixCursor, bool) {
	if c.x == 0 {
		return nil, false
	}
	return NewMatrixCursor(c.matrix, c.x-1, c.y), true
}

func (c *MatrixCursor) Adjecent() []*MatrixCursor {
	r := make([]*MatrixCursor, 0)

	if up, ok := c.Up(); ok {
		r = append(r, up)
	}
	if down, ok := c.Down(); ok {
		r = append(r, down)
	}
	if left, ok := c.Left(); ok {
		r = append(r, left)
	}
	if right, ok := c.Right(); ok {
		r = append(r, right)
	}
	return r
}

func (c *MatrixCursor) ID() string {
	return fmt.Sprintf("%d,%d", c.x, c.y)
}

func (c *MatrixCursor) GetMovedBy(dx, dy int) (*MatrixCursor, bool) {
	x := c.x + dx
	y := c.y + dy

	if x < 0 || y < 0 || y >= len(*c.matrix) || x >= len((*c.matrix)[0]) {
		return nil, false
	}

	return NewMatrixCursor(c.matrix, x, y), true
}

func (c *MatrixCursor) Next() (*MatrixCursor, bool) {
	pt := c.Point()
	if pt.X < len((*c.matrix)[pt.Y])-1 {
		return c.Get(pt.X+1, pt.Y), true
	}
	if pt.Y < len(*c.matrix)-1 {
		return c.Get(0, pt.Y+1), true
	}
	return nil, false
}

func (c *MatrixCursor) Point() Point {
	return Point{
		X: c.x,
		Y: c.y,
	}
}
