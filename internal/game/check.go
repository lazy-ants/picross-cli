package game

import (
	"slices"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func (g *Game) rowFilled(r int) []bool {
	line := make([]bool, g.Width())
	for c := range line {
		line[c] = g.board[r][c] == nonogram.Filled
	}
	return line
}

func (g *Game) colFilled(c int) []bool {
	line := make([]bool, g.Height())
	for r := range line {
		line[r] = g.board[r][c] == nonogram.Filled
	}
	return line
}

// RowSatisfied reports whether the filled cells of row r match its clue.
func (g *Game) RowSatisfied(r int) bool {
	return slices.Equal(nonogram.LineClues(g.rowFilled(r)), g.Puzzle.RowClues[r])
}

// ColSatisfied reports whether the filled cells of column c match its clue.
func (g *Game) ColSatisfied(c int) bool {
	return slices.Equal(nonogram.LineClues(g.colFilled(c)), g.Puzzle.ColClues[c])
}

// Solved reports whether every row and column matches its clue. Empty marks
// are irrelevant: only the filled cells decide.
func (g *Game) Solved() bool {
	for r := 0; r < g.Height(); r++ {
		if !g.RowSatisfied(r) {
			return false
		}
	}
	for c := 0; c < g.Width(); c++ {
		if !g.ColSatisfied(c) {
			return false
		}
	}
	return true
}
