package game

import (
	"testing"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func TestUndoRedo(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 1, nonogram.Filled)
	g.Set(2, 2, nonogram.Empty)

	pos, ok := g.Undo()
	if !ok || pos != (Pos{2, 2}) || g.At(2, 2) != nonogram.Unknown {
		t.Fatalf("first undo: pos=%v ok=%v cell=%v", pos, ok, g.At(2, 2))
	}
	if _, ok := g.Undo(); !ok || g.At(0, 1) != nonogram.Unknown {
		t.Fatal("second undo failed")
	}
	if _, ok := g.Undo(); ok {
		t.Fatal("undo with empty history must report false")
	}

	if pos, ok := g.Redo(); !ok || pos != (Pos{0, 1}) || g.At(0, 1) != nonogram.Filled {
		t.Fatalf("redo: pos=%v ok=%v", pos, ok)
	}
	if _, ok := g.Redo(); !ok || g.At(2, 2) != nonogram.Empty {
		t.Fatal("second redo failed")
	}
	if g.CanRedo() {
		t.Fatal("redo stack should be empty")
	}
}

func TestNewMoveClearsRedo(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Filled)
	g.Undo()
	if !g.CanRedo() {
		t.Fatal("redo should be available after undo")
	}
	g.Set(1, 1, nonogram.Filled)
	if g.CanRedo() {
		t.Fatal("a new move must discard the redo stack")
	}
}

func TestUnchangedMoveIsNotRecorded(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Unknown)
	if g.CanUndo() {
		t.Fatal("a no-op must not create an undo step")
	}
}

func TestToggleIsUndoable(t *testing.T) {
	g := newHeart(t)
	g.Toggle(3, 3, nonogram.Filled)
	g.Toggle(3, 3, nonogram.Filled) // clears again
	g.Undo()
	if g.At(3, 3) != nonogram.Filled {
		t.Fatal("undo of the clearing toggle should restore the fill")
	}
}

func TestResetForgetsHistory(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Filled)
	g.Reset()
	if g.CanUndo() || g.CanRedo() {
		t.Fatal("Reset must clear the history")
	}
}
