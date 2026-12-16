package game

import "github.com/lazy-ants/picross-cli/internal/nonogram"

// SetSpan applies v to every cell on the straight line between from and to
// (inclusive, same row or same column) as ONE undo step. If every cell on the
// span already has state v and v is not Unknown, the span is cleared instead,
// mirroring Toggle. It returns the number of cells changed.
func (g *Game) SetSpan(from, to Pos, v nonogram.Cell) (int, error) {
	if !g.InBounds(from.R, from.C) || !g.InBounds(to.R, to.C) {
		return 0, ErrOutOfBounds
	}
	if from.R != to.R && from.C != to.C {
		return 0, ErrNotStraight
	}
	var cells []Pos
	dr, dc := sign(to.R-from.R), sign(to.C-from.C)
	for p := from; ; p = (Pos{p.R + dr, p.C + dc}) {
		cells = append(cells, p)
		if p == to {
			break
		}
	}

	if v != nonogram.Unknown {
		all := true
		for _, p := range cells {
			if g.board[p.R][p.C] != v {
				all = false
				break
			}
		}
		if all {
			v = nonogram.Unknown
		}
	}

	var a action
	for _, p := range cells {
		if old := g.board[p.R][p.C]; old != v {
			g.board[p.R][p.C] = v
			a = append(a, move{r: p.R, c: p.C, from: old, to: v})
		}
	}
	if len(a) > 0 {
		g.record(a)
	}
	return len(a), nil
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}
