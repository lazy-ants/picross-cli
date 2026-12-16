package game

import "github.com/lazy-ants/picross-cli/internal/nonogram"

// IsMistake reports whether the player's mark at (r, c) contradicts the
// solution: filled where the picture is blank, or marked empty where it is not.
func (g *Game) IsMistake(r, c int) bool {
	switch g.At(r, c) {
	case nonogram.Filled:
		return !g.Puzzle.Grid[r][c]
	case nonogram.Empty:
		return g.Puzzle.Grid[r][c]
	}
	return false
}

// Mistakes lists all wrong marks in row-major order.
func (g *Game) Mistakes() []Pos {
	var out []Pos
	for r := 0; r < g.Height(); r++ {
		for c := 0; c < g.Width(); c++ {
			if g.IsMistake(r, c) {
				out = append(out, Pos{r, c})
			}
		}
	}
	return out
}
