package game

import (
	"errors"
	"testing"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func TestSetSpanFillsRowAndColumnInBothDirections(t *testing.T) {
	tests := []struct {
		name     string
		from, to Pos
		cells    []Pos
	}{
		{"row left to right", Pos{1, 0}, Pos{1, 3}, []Pos{{1, 0}, {1, 1}, {1, 2}, {1, 3}}},
		{"row right to left", Pos{1, 3}, Pos{1, 1}, []Pos{{1, 1}, {1, 2}, {1, 3}}},
		{"column top to bottom", Pos{0, 2}, Pos{2, 2}, []Pos{{0, 2}, {1, 2}, {2, 2}}},
		{"column bottom to top", Pos{4, 4}, Pos{3, 4}, []Pos{{3, 4}, {4, 4}}},
		{"single cell", Pos{2, 2}, Pos{2, 2}, []Pos{{2, 2}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newHeart(t)
			n, err := g.SetSpan(tc.from, tc.to, nonogram.Filled)
			if err != nil || n != len(tc.cells) {
				t.Fatalf("n=%d err=%v, want %d", n, err, len(tc.cells))
			}
			if got := g.Count(nonogram.Filled); got != len(tc.cells) {
				t.Fatalf("filled = %d, want %d", got, len(tc.cells))
			}
			for _, p := range tc.cells {
				if g.At(p.R, p.C) != nonogram.Filled {
					t.Fatalf("%v not filled", p)
				}
			}
		})
	}
}

func TestSetSpanIsOneUndoStep(t *testing.T) {
	g := newHeart(t)
	g.SetSpan(Pos{0, 0}, Pos{0, 4}, nonogram.Filled)
	if _, ok := g.Undo(); !ok || g.Count(nonogram.Filled) != 0 {
		t.Fatal("a single undo must revert the whole span")
	}
	if _, ok := g.Redo(); !ok || g.Count(nonogram.Filled) != 5 {
		t.Fatal("a single redo must restore the whole span")
	}
}

func TestSetSpanTogglesWhenAlreadySet(t *testing.T) {
	g := newHeart(t)
	g.SetSpan(Pos{0, 0}, Pos{0, 2}, nonogram.Empty)
	g.SetSpan(Pos{0, 0}, Pos{0, 2}, nonogram.Empty)
	if g.Count(nonogram.Empty) != 0 {
		t.Fatal("repeating a span should clear it")
	}
}

func TestSetSpanOverlapOnlyChangesDifferentCells(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 1, nonogram.Filled)
	n, _ := g.SetSpan(Pos{0, 0}, Pos{0, 2}, nonogram.Filled)
	if n != 2 {
		t.Fatalf("changed %d cells, want 2", n)
	}
}

func TestSetSpanClearsWithUnknown(t *testing.T) {
	g := newHeart(t)
	g.SetSpan(Pos{2, 0}, Pos{2, 4}, nonogram.Filled)
	g.SetSpan(Pos{2, 1}, Pos{2, 3}, nonogram.Unknown)
	if g.Count(nonogram.Filled) != 2 {
		t.Fatal("clear span should leave only the ends")
	}
}

func TestSetSpanErrors(t *testing.T) {
	g := newHeart(t)
	if _, err := g.SetSpan(Pos{0, 0}, Pos{1, 1}, nonogram.Filled); !errors.Is(err, ErrNotStraight) {
		t.Errorf("diagonal err = %v", err)
	}
	if _, err := g.SetSpan(Pos{0, 0}, Pos{0, 9}, nonogram.Filled); !errors.Is(err, ErrOutOfBounds) {
		t.Errorf("out of bounds err = %v", err)
	}
	if g.CanUndo() {
		t.Error("failed spans must not touch the history")
	}
}

func TestSetSpanClearIsOneUndoStep(t *testing.T) {
	g := newHeart(t)
	g.SetSpan(Pos{2, 0}, Pos{2, 4}, nonogram.Filled)
	g.SetSpan(Pos{2, 1}, Pos{2, 3}, nonogram.Unknown)
	if _, ok := g.Undo(); !ok || g.Count(nonogram.Filled) != 5 {
		t.Fatalf("one undo must restore the whole cleared span, filled = %d", g.Count(nonogram.Filled))
	}
	if _, ok := g.Undo(); !ok || g.Count(nonogram.Filled) != 0 {
		t.Fatal("the next undo must revert the original fill")
	}
}
