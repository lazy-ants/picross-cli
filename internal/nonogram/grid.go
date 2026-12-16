package nonogram

import (
	"errors"
	"fmt"
	"strings"
)

// Grid is a rectangular bitmap; true marks a filled square. It is the
// solution of a puzzle.
type Grid [][]bool

// MaxSize is the largest supported width or height.
const MaxSize = 30

// ParseGrid reads a bitmap written with '#' (filled) and '.' (empty).
// All rows must have the same, non-zero length.
func ParseGrid(rows []string) (Grid, error) {
	if len(rows) == 0 {
		return nil, errors.New("grid has no rows")
	}
	if len(rows) > MaxSize {
		return nil, fmt.Errorf("grid has %d rows, maximum is %d", len(rows), MaxSize)
	}
	width := len(rows[0])
	if width == 0 || width > MaxSize {
		return nil, fmt.Errorf("grid width must be 1-%d, got %d", MaxSize, width)
	}
	g := make(Grid, len(rows))
	for r, row := range rows {
		if len(row) != width {
			return nil, fmt.Errorf("row %d has length %d, expected %d", r+1, len(row), width)
		}
		g[r] = make([]bool, width)
		for c, ch := range row {
			switch ch {
			case '#':
				g[r][c] = true
			case '.':
			default:
				return nil, fmt.Errorf("row %d column %d: invalid character %q (use '#' or '.')", r+1, c+1, ch)
			}
		}
	}
	return g, nil
}

// Height is the number of rows.
func (g Grid) Height() int { return len(g) }

// Width is the number of columns.
func (g Grid) Width() int {
	if len(g) == 0 {
		return 0
	}
	return len(g[0])
}

// Col returns a copy of column c.
func (g Grid) Col(c int) []bool {
	col := make([]bool, len(g))
	for r := range g {
		col[r] = g[r][c]
	}
	return col
}

// Filled counts the filled squares.
func (g Grid) Filled() int {
	n := 0
	for _, row := range g {
		for _, v := range row {
			if v {
				n++
			}
		}
	}
	return n
}

// RowClues returns the clue of every row, top to bottom.
func (g Grid) RowClues() [][]int {
	clues := make([][]int, len(g))
	for r, row := range g {
		clues[r] = LineClues(row)
	}
	return clues
}

// ColClues returns the clue of every column, left to right.
func (g Grid) ColClues() [][]int {
	clues := make([][]int, g.Width())
	for c := range clues {
		clues[c] = LineClues(g.Col(c))
	}
	return clues
}

// String renders the grid back to '#' and '.' rows.
func (g Grid) String() string {
	var b strings.Builder
	for r, row := range g {
		if r > 0 {
			b.WriteByte('\n')
		}
		for _, v := range row {
			if v {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
	}
	return b.String()
}
