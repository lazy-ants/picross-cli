package nonogram

import "slices"

// LineSolvable reports whether the puzzle can be finished looking at one row or
// column at a time. A unique puzzle that is not line solvable still needs no
// guess, but some steps have to combine several lines.
func LineSolvable(p *Puzzle) bool {
	b := NewBoard(p.Height(), p.Width())
	return Propagate(p.RowClues, p.ColClues, b) && b.Complete()
}

// Propagate applies SolveLine to every row and column of b, over and over,
// until nothing changes. It reports false if some line contradicts its clue.
// Cells of b are updated in place.
func Propagate(rowClues, colClues [][]int, b Board) bool {
	for {
		changed := false
		for r := range b {
			out, ok := SolveLine(rowClues[r], b[r])
			if !ok {
				return false
			}
			if !slices.Equal(out, b[r]) {
				copy(b[r], out)
				changed = true
			}
		}
		for c := range colClues {
			col := b.Col(c)
			out, ok := SolveLine(colClues[c], col)
			if !ok {
				return false
			}
			if !slices.Equal(out, col) {
				for r := range b {
					b[r][c] = out[r]
				}
				changed = true
			}
		}
		if !changed {
			return true
		}
	}
}
