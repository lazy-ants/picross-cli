package nonogram

import "strings"

// Board is a mutable grid of cells: what a player (or the solver) currently knows.
type Board [][]Cell

// NewBoard returns a board of Unknown cells.
func NewBoard(height, width int) Board {
	b := make(Board, height)
	for r := range b {
		b[r] = make([]Cell, width)
	}
	return b
}

// Height is the number of rows.
func (b Board) Height() int { return len(b) }

// Width is the number of columns.
func (b Board) Width() int {
	if len(b) == 0 {
		return 0
	}
	return len(b[0])
}

// Clone returns a deep copy.
func (b Board) Clone() Board {
	c := make(Board, len(b))
	for r := range b {
		c[r] = append([]Cell(nil), b[r]...)
	}
	return c
}

// Col returns a copy of column c.
func (b Board) Col(c int) []Cell {
	col := make([]Cell, len(b))
	for r := range b {
		col[r] = b[r][c]
	}
	return col
}

// Complete reports whether no cell is Unknown.
func (b Board) Complete() bool {
	for _, row := range b {
		for _, c := range row {
			if c == Unknown {
				return false
			}
		}
	}
	return true
}

// Equal reports whether both boards have identical cells.
func (b Board) Equal(o Board) bool {
	if len(b) != len(o) {
		return false
	}
	for r := range b {
		if len(b[r]) != len(o[r]) {
			return false
		}
		for c := range b[r] {
			if b[r][c] != o[r][c] {
				return false
			}
		}
	}
	return true
}

// String renders one row per line using Cell.String.
func (b Board) String() string {
	var sb strings.Builder
	for r, row := range b {
		if r > 0 {
			sb.WriteByte('\n')
		}
		for _, c := range row {
			sb.WriteString(c.String())
		}
	}
	return sb.String()
}
