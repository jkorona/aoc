package aoc2026_day09

import (
	"slices"

	"github.com/jkorona/aoc/utils"
)

func fix(cell *utils.MatrixCursor) (rune, bool) {
	switch mapCell(cell) {
	case "BBFF", "BBIF", "BBII", "BBFI", "FFII", "FBII", "BFII":
		return 'F', true
	case "FBBF", "FBBI", "IBBI", "IBBF", "IFFI", "IFBI", "IBFI":
		return '7', true
	case "BFFB", "BIFB", "BFIB", "BIIB", "FIIF", "BIIF", "FIIB":
		return 'L', true
	case "FFBB", "IFBB", "FIBB", "IIBB", "IIFF", "IIFB", "IIBF":
		return 'J', true
	case "IBIB", "IFIB", "IFIF", "IBIF", "FBIB", "IBFB", "FBFB":
		return '-', true
	case "BIBI", "FIBI", "FIFI", "BIFI", "BIBF", "BFBI", "BFBF":
		return '|', true
	}
	return '?', false
}

func trace(cell *utils.MatrixCursor) []rune {
	if s, ok := fix(cell); ok {
		return []rune{s}
	}
	switch mapCell(cell) {
	case "IBFF":
		return []rune{'7', '-'}
	case "IFFB":
		return []rune{'J', '-'}
	case "IFBF":
		return []rune{'J', '7'}
	case "FIFB":
		return []rune{'J', 'L'}
	case "FIBF":
		return []rune{'J', '|'}
	case "BIFF":
		return []rune{'|', 'L'}
	case "FFIB":
		return []rune{'L', '-'}
	case "BFIF":
		return []rune{'F', 'L'}
	case "FBIF":
		return []rune{'F', '-'}
	case "FBFI":
		return []rune{'F', '7'}
	case "FFBI":
		return []rune{'I', '7'}
	case "BFFI":
		return []rune{'F', '|'}
	}

	return []rune{}
}

func mapCell(cell *utils.MatrixCursor) string {
	pattern := []rune{'B', 'B', 'B', 'B'}

	if left, ok := cell.Left(); ok {
		value := left.Value()
		inputs := []rune{'-', 'L', 'F'}
		switch {
		case value == '.':
			pattern[0] = 'F'
		case slices.Contains(inputs, value):
			pattern[0] = 'I'
		}
	}
	if left, ok := cell.Up(); ok {
		value := left.Value()
		inputs := []rune{'|', '7', 'F'}
		switch {
		case value == '.':
			pattern[1] = 'F'
		case slices.Contains(inputs, value):
			pattern[1] = 'I'
		}
	}
	if left, ok := cell.Right(); ok {
		value := left.Value()
		inputs := []rune{'-', 'J', '7'}
		switch {
		case value == '.':
			pattern[2] = 'F'
		case slices.Contains(inputs, value):
			pattern[2] = 'I'
		}
	}
	if left, ok := cell.Down(); ok {
		value := left.Value()
		inputs := []rune{'|', 'J', 'L'}
		switch {
		case value == '.':
			pattern[3] = 'F'
		case slices.Contains(inputs, value):
			pattern[3] = 'I'
		}
	}
	return string(pattern)
}

var times = map[rune]int{
	'|': 2,
	'F': 5,
	'-': 3,
	'7': 7,
	'J': 13,
	'L': 11,
}

func price(mx *utils.Matrix) int {
	sum := 0
	for y := range *mx {
		for x, c := range (*mx)[y] {
			base := times[c]
			sum += base * (1 + y + x*1000)
		}
	}
	return sum
}

func walk(curr *utils.MatrixCursor) (bool, int) {
	start := curr.Point()
	size := 1
	var iter func(curr, prev *utils.MatrixCursor) bool
	iter = func(curr, prev *utils.MatrixCursor) bool {
		next := walkA(curr)
		if next == nil || (prev != nil && next.Point() == prev.Point()) {
			next = walkB(curr)
		}
		if next == nil || (prev != nil && next.Point() == prev.Point()) {
			return false
		}
		if next.Point() == start {
			return true
		}
		size++
		return iter(next, curr)
	}
	return iter(curr, nil), size
}

func walkA(curr *utils.MatrixCursor) *utils.MatrixCursor {
	switch curr.Value() {
	case '-':
		if next, ok := curr.Left(); ok && mapCell(next)[2] == 'I' {
			return next
		}
	case '|':
		if next, ok := curr.Up(); ok && mapCell(next)[3] == 'I' {
			return next
		}
	case 'L':
		if next, ok := curr.Up(); ok && mapCell(next)[3] == 'I' {
			return next
		}
	case 'J':
		if next, ok := curr.Up(); ok && mapCell(next)[3] == 'I' {
			return next
		}
	case 'F':
		if next, ok := curr.Down(); ok && mapCell(next)[1] == 'I' {
			return next
		}
	case '7':
		if next, ok := curr.Down(); ok && mapCell(next)[1] == 'I' {
			return next
		}
	}
	return nil
}

func walkB(curr *utils.MatrixCursor) *utils.MatrixCursor {
	switch curr.Value() {
	case '-':
		if next, ok := curr.Right(); ok && mapCell(next)[0] == 'I' {
			return next
		}
	case '|':
		if next, ok := curr.Down(); ok && mapCell(next)[1] == 'I' {
			return next
		}
	case 'L':
		if next, ok := curr.Right(); ok && mapCell(next)[0] == 'I' {
			return next
		}
	case 'J':
		if next, ok := curr.Left(); ok && mapCell(next)[2] == 'I' {
			return next
		}
	case 'F':
		if next, ok := curr.Right(); ok && mapCell(next)[0] == 'I' {
			return next
		}
	case '7':
		if next, ok := curr.Left(); ok && mapCell(next)[2] == 'I' {
			return next
		}
	}
	return nil
}
