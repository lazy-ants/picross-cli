package game

import (
	"errors"
	"testing"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

const heartText = "title: Heart\n---\n.#.#.\n#####\n#####\n.###.\n..#..\n"

func newHeart(t testing.TB) *Game {
	t.Helper()
	p, err := nonogram.Parse(heartText)
	if err != nil {
		t.Fatal(err)
	}
	return New(p)
}

func TestNewGameIsEmpty(t *testing.T) {
	g := newHeart(t)
	if g.Height() != 5 || g.Width() != 5 {
		t.Fatalf("size = %dx%d", g.Width(), g.Height())
	}
	if g.Count(nonogram.Unknown) != 25 {
		t.Fatal("a new board must be all unknown")
	}
}

func TestSetAndAt(t *testing.T) {
	g := newHeart(t)
	changed, err := g.Set(1, 2, nonogram.Filled)
	if err != nil || !changed {
		t.Fatalf("Set = %v, %v", changed, err)
	}
	if g.At(1, 2) != nonogram.Filled {
		t.Fatal("cell was not set")
	}
	if changed, _ := g.Set(1, 2, nonogram.Filled); changed {
		t.Fatal("setting the same value must report no change")
	}
}

func TestOutOfBounds(t *testing.T) {
	g := newHeart(t)
	for _, p := range []Pos{{-1, 0}, {0, -1}, {5, 0}, {0, 5}} {
		if _, err := g.Set(p.R, p.C, nonogram.Filled); !errors.Is(err, ErrOutOfBounds) {
			t.Errorf("Set(%v) err = %v, want ErrOutOfBounds", p, err)
		}
		if g.At(p.R, p.C) != nonogram.Unknown {
			t.Errorf("At(%v) should read as unknown", p)
		}
	}
}

func TestToggle(t *testing.T) {
	tests := []struct {
		name  string
		start nonogram.Cell
		press nonogram.Cell
		want  nonogram.Cell
	}{
		{"fill unknown", nonogram.Unknown, nonogram.Filled, nonogram.Filled},
		{"fill again clears", nonogram.Filled, nonogram.Filled, nonogram.Unknown},
		{"mark unknown", nonogram.Unknown, nonogram.Empty, nonogram.Empty},
		{"mark again clears", nonogram.Empty, nonogram.Empty, nonogram.Unknown},
		{"fill over mark", nonogram.Empty, nonogram.Filled, nonogram.Filled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newHeart(t)
			g.Set(0, 0, tc.start)
			g.Toggle(0, 0, tc.press)
			if got := g.At(0, 0); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBoardReturnsCopyAndReset(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Filled)
	b := g.Board()
	b[0][0] = nonogram.Empty
	if g.At(0, 0) != nonogram.Filled {
		t.Fatal("Board() leaked internal state")
	}
	g.Reset()
	if g.Count(nonogram.Unknown) != 25 {
		t.Fatal("Reset did not clear the board")
	}
}
