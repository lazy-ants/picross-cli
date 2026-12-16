package game

import (
	"testing"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func fillSolution(g *Game) {
	for r := range g.Puzzle.Grid {
		for c, filled := range g.Puzzle.Grid[r] {
			if filled {
				g.Set(r, c, nonogram.Filled)
			}
		}
	}
}

func TestSolvedOnlyWhenPictureMatches(t *testing.T) {
	g := newHeart(t)
	if g.Solved() {
		t.Fatal("an empty board is not solved")
	}
	fillSolution(g)
	if !g.Solved() {
		t.Fatal("the full solution must be recognised")
	}
	g.Set(0, 0, nonogram.Filled) // one extra square
	if g.Solved() {
		t.Fatal("an extra filled square breaks the solution")
	}
}

func TestEmptyMarksDoNotMatter(t *testing.T) {
	g := newHeart(t)
	fillSolution(g)
	g.Set(0, 0, nonogram.Empty)
	g.Set(0, 2, nonogram.Empty)
	if !g.Solved() {
		t.Fatal("empty marks must not affect solved detection")
	}
}

func TestRowAndColumnSatisfied(t *testing.T) {
	g := newHeart(t)
	for c := 0; c < 5; c++ {
		g.Set(1, c, nonogram.Filled) // row 2 clue is 5
	}
	if !g.RowSatisfied(1) {
		t.Fatal("row 2 should be satisfied")
	}
	if g.RowSatisfied(0) {
		t.Fatal("row 1 is still empty")
	}
	if g.ColSatisfied(0) {
		t.Fatal("column 1 needs two squares")
	}
	g.Set(2, 0, nonogram.Filled)
	if !g.ColSatisfied(0) {
		t.Fatal("column 1 should be satisfied")
	}
}

func TestBlankRowIsSatisfiedByNoFills(t *testing.T) {
	p, err := nonogram.Parse("title: Dot\n---\n#..\n...\n...\n")
	if err != nil {
		t.Fatal(err)
	}
	g := New(p)
	if !g.RowSatisfied(2) || !g.ColSatisfied(2) {
		t.Fatal("rows and columns with clue 0 are satisfied while unfilled")
	}
	g.Set(2, 2, nonogram.Filled)
	if g.RowSatisfied(2) {
		t.Fatal("a fill in a blank row must unsatisfy it")
	}
}
