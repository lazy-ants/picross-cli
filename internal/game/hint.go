package game

import (
	"fmt"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

// HintKind says how a hint was found.
type HintKind int

const (
	// HintDeduce is a square that one row or column proves by logic alone.
	HintDeduce HintKind = iota
	// HintMistake points at a wrong mark that should be corrected.
	HintMistake
	// HintReveal is a square taken from the solution because no single line
	// offers a deduction from what is on the board.
	HintReveal
)

// Hint suggests the value of one square.
type Hint struct {
	Pos   Pos
	Value nonogram.Cell
	Kind  HintKind
	// Why is a short explanation such as "row 3" or "column 7".
	Why string
}

func (g *Game) solutionCell(r, c int) nonogram.Cell {
	if g.Puzzle.Grid[r][c] {
		return nonogram.Filled
	}
	return nonogram.Empty
}

// Hint finds the most useful next square. Wrong marks come first; then a
// square the line solver can prove from the current board; finally any
// unknown square from the solution. It reports false when nothing is left.
func (g *Game) Hint() (Hint, bool) {
	if m := g.Mistakes(); len(m) > 0 {
		p := m[0]
		return Hint{Pos: p, Value: g.solutionCell(p.R, p.C), Kind: HintMistake,
			Why: fmt.Sprintf("row %d, column %d is wrong", p.R+1, p.C+1)}, true
	}

	// No mistakes: everything on the board is true, so line solving is sound.
	for r := 0; r < g.Height(); r++ {
		out, ok := nonogram.SolveLine(g.Puzzle.RowClues[r], g.board[r])
		if !ok {
			continue
		}
		for c, v := range out {
			if g.board[r][c] == nonogram.Unknown && v != nonogram.Unknown {
				return Hint{Pos: Pos{r, c}, Value: v, Kind: HintDeduce, Why: fmt.Sprintf("row %d", r+1)}, true
			}
		}
	}
	for c := 0; c < g.Width(); c++ {
		col := g.board.Col(c)
		out, ok := nonogram.SolveLine(g.Puzzle.ColClues[c], col)
		if !ok {
			continue
		}
		for r, v := range out {
			if col[r] == nonogram.Unknown && v != nonogram.Unknown {
				return Hint{Pos: Pos{r, c}, Value: v, Kind: HintDeduce, Why: fmt.Sprintf("column %d", c+1)}, true
			}
		}
	}

	for r := 0; r < g.Height(); r++ {
		for c := 0; c < g.Width(); c++ {
			if g.board[r][c] == nonogram.Unknown {
				return Hint{Pos: Pos{r, c}, Value: g.solutionCell(r, c), Kind: HintReveal,
					Why: "no line is decisive"}, true
			}
		}
	}
	return Hint{}, false
}

// ApplyHint computes a hint and writes it to the board (as an undoable move).
func (g *Game) ApplyHint() (Hint, bool) {
	h, ok := g.Hint()
	if !ok {
		return Hint{}, false
	}
	g.Set(h.Pos.R, h.Pos.C, h.Value)
	return h, true
}
