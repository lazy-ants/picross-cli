package game

import (
	"reflect"
	"testing"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func TestMistakes(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Filled) // picture is blank here: wrong
	g.Set(0, 1, nonogram.Filled) // correct
	g.Set(1, 0, nonogram.Empty)  // picture is filled here: wrong
	g.Set(0, 2, nonogram.Empty)  // correct
	g.Set(4, 4, nonogram.Unknown)

	want := []Pos{{0, 0}, {1, 0}}
	if got := g.Mistakes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Mistakes = %v, want %v", got, want)
	}
	if !g.IsMistake(0, 0) || g.IsMistake(0, 1) || g.IsMistake(4, 4) {
		t.Fatal("IsMistake disagrees with Mistakes")
	}
}

func TestNoMistakesOnSolutionOrBlankBoard(t *testing.T) {
	g := newHeart(t)
	if len(g.Mistakes()) != 0 {
		t.Fatal("a blank board has no mistakes")
	}
	fillSolution(g)
	if len(g.Mistakes()) != 0 {
		t.Fatal("the solution has no mistakes")
	}
}

func TestIsMistakeOutOfBounds(t *testing.T) {
	if newHeart(t).IsMistake(9, 9) {
		t.Fatal("out of range cells are never mistakes")
	}
}
