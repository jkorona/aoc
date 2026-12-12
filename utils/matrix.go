package utils

import "fmt"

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

func (mx *Matrix) ForEach(fn func(cursor *MatrixCursor)) {
	for y := range *mx {
		for x := range (*mx)[y] {
			fn(mx.Cursor().Get(x, y))
		}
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

func (c *MatrixCursor) Point() Point {
	return Point{
		X: c.x,
		Y: c.y,
	}
}
