package game

import (
	"testing"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func TestHintDeducesFromLines(t *testing.T) {
	g := newHeart(t)
	h, ok := g.Hint()
	if !ok || h.Kind != HintDeduce {
		t.Fatalf("hint = %+v, ok=%v", h, ok)
	}
	// Whatever is suggested must agree with the solution.
	if (h.Value == nonogram.Filled) != g.Puzzle.Grid[h.Pos.R][h.Pos.C] {
		t.Fatalf("hint contradicts the solution: %+v", h)
	}
	if h.Why == "" {
		t.Fatal("a hint must explain itself")
	}
}

func TestHintPrefersMistakes(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Filled) // wrong
	h, ok := g.Hint()
	if !ok || h.Kind != HintMistake || h.Pos != (Pos{0, 0}) || h.Value != nonogram.Empty {
		t.Fatalf("hint = %+v", h)
	}
	if applied, ok := g.ApplyHint(); !ok || applied != h {
		t.Fatalf("ApplyHint = %+v, want %+v", applied, h)
	}
	if g.At(0, 0) != nonogram.Empty || len(g.Mistakes()) != 0 {
		t.Fatal("applying a mistake hint must fix the square")
	}
}

func TestHintRevealWhenNoLineIsDecisive(t *testing.T) {
	// Two diagonals: no row or column can decide anything by itself.
	p, err := nonogram.Parse("title: Diagonal\n---\n#.\n.#\n")
	if err != nil {
		t.Fatal(err)
	}
	g := New(p)
	h, ok := g.Hint()
	if !ok || h.Kind != HintReveal || h.Pos != (Pos{0, 0}) || h.Value != nonogram.Filled {
		t.Fatalf("hint = %+v, ok=%v", h, ok)
	}
}

func TestRepeatedHintsSolveThePuzzle(t *testing.T) {
	g := newHeart(t)
	for i := 0; i < 25 && !g.Solved(); i++ {
		if _, ok := g.ApplyHint(); !ok {
			break
		}
	}
	if !g.Solved() {
		t.Fatalf("hints alone did not solve the puzzle:\n%s", g.Board())
	}
	if len(g.Mistakes()) != 0 {
		t.Fatal("hints must never introduce mistakes")
	}
}

func TestNoHintWhenBoardIsComplete(t *testing.T) {
	g := newHeart(t)
	for r := 0; r < 5; r++ {
		for c := 0; c < 5; c++ {
			v := nonogram.Empty
			if g.Puzzle.Grid[r][c] {
				v = nonogram.Filled
			}
			g.Set(r, c, v)
		}
	}
	if _, ok := g.Hint(); ok {
		t.Fatal("no hint expected on a completed board")
	}
	if _, ok := g.ApplyHint(); ok {
		t.Fatal("ApplyHint should report false")
	}
}

func TestHintIsUndoable(t *testing.T) {
	g := newHeart(t)
	g.ApplyHint()
	if !g.CanUndo() {
		t.Fatal("an applied hint must be undoable")
	}
}
