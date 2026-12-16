// Package game holds the state of a nonogram being played: the board, moves,
// undo history, hints and saved progress. It does no terminal I/O.
package game

import (
	"errors"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

// ErrOutOfBounds is returned for coordinates outside the board.
var ErrOutOfBounds = errors.New("position is outside the board")

// ErrNotStraight is returned when a span is neither in one row nor in one column.
var ErrNotStraight = errors.New("cells are not on one row or column")

// Pos is a board coordinate, 0-based.
type Pos struct{ R, C int }

// Game is one play-through of a puzzle.
type Game struct {
	Puzzle *nonogram.Puzzle
	board  nonogram.Board
	undo   []action
	redo   []action
}

// New starts a game with an empty board.
func New(p *nonogram.Puzzle) *Game {
	return &Game{Puzzle: p, board: nonogram.NewBoard(p.Height(), p.Width())}
}

// Height is the number of rows.
func (g *Game) Height() int { return g.Puzzle.Height() }

// Width is the number of columns.
func (g *Game) Width() int { return g.Puzzle.Width() }

// InBounds reports whether (r, c) is on the board.
func (g *Game) InBounds(r, c int) bool {
	return r >= 0 && r < g.Height() && c >= 0 && c < g.Width()
}

// At returns the cell at (r, c); out-of-range coordinates read as Unknown.
func (g *Game) At(r, c int) nonogram.Cell {
	if !g.InBounds(r, c) {
		return nonogram.Unknown
	}
	return g.board[r][c]
}

// Set marks a cell and reports whether the board changed.
func (g *Game) Set(r, c int, v nonogram.Cell) (bool, error) {
	if !g.InBounds(r, c) {
		return false, ErrOutOfBounds
	}
	old := g.board[r][c]
	if old == v {
		return false, nil
	}
	g.board[r][c] = v
	g.record(action{{r: r, c: c, from: old, to: v}})
	return true, nil
}

// Toggle sets the cell to v, or back to Unknown if it already is v.
func (g *Game) Toggle(r, c int, v nonogram.Cell) (bool, error) {
	if g.At(r, c) == v {
		v = nonogram.Unknown
	}
	return g.Set(r, c, v)
}

// Board returns a copy of the current board.
func (g *Game) Board() nonogram.Board { return g.board.Clone() }

// Count returns how many cells currently have state v.
func (g *Game) Count(v nonogram.Cell) int {
	n := 0
	for _, row := range g.board {
		for _, c := range row {
			if c == v {
				n++
			}
		}
	}
	return n
}

// Reset clears the whole board and forgets the undo history.
func (g *Game) Reset() {
	g.board = nonogram.NewBoard(g.Height(), g.Width())
	g.undo, g.redo = nil, nil
}
