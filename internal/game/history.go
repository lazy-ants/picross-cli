package game

import "github.com/lazy-ants/picross-cli/internal/nonogram"

// move is a single cell change.
type move struct {
	r, c     int
	from, to nonogram.Cell
}

// action is one undo step: usually a single move, several for a span fill.
type action []move

// record pushes a finished action and discards the redo stack.
func (g *Game) record(a action) {
	g.undo = append(g.undo, a)
	g.redo = nil
}

// CanUndo reports whether there is something to undo.
func (g *Game) CanUndo() bool { return len(g.undo) > 0 }

// CanRedo reports whether there is something to redo.
func (g *Game) CanRedo() bool { return len(g.redo) > 0 }

// Undo reverts the last action and returns the position of its first move,
// so a UI can bring the cursor there.
func (g *Game) Undo() (Pos, bool) {
	if !g.CanUndo() {
		return Pos{}, false
	}
	a := g.undo[len(g.undo)-1]
	g.undo = g.undo[:len(g.undo)-1]
	for i := len(a) - 1; i >= 0; i-- {
		g.board[a[i].r][a[i].c] = a[i].from
	}
	g.redo = append(g.redo, a)
	return Pos{a[0].r, a[0].c}, true
}

// Redo re-applies the last undone action.
func (g *Game) Redo() (Pos, bool) {
	if !g.CanRedo() {
		return Pos{}, false
	}
	a := g.redo[len(g.redo)-1]
	g.redo = g.redo[:len(g.redo)-1]
	for _, m := range a {
		g.board[m.r][m.c] = m.to
	}
	g.undo = append(g.undo, a)
	return Pos{a[0].r, a[0].c}, true
}
