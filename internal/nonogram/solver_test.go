package nonogram

import (
	"strings"
	"testing"
)

func mustGrid(t testing.TB, rows ...string) Grid {
	t.Helper()
	g, err := ParseGrid(rows)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestPropagateSolvesLineSolvablePuzzle(t *testing.T) {
	g := mustGrid(t,
		".#.#.",
		"#####",
		"#####",
		".###.",
		"..#..",
	)
	b := NewBoard(g.Height(), g.Width())
	if !Propagate(g.RowClues(), g.ColClues(), b) {
		t.Fatal("unexpected contradiction")
	}
	if !b.Complete() {
		t.Fatalf("heart should be solvable by line solving alone:\n%s", b)
	}
	for r := range g {
		for c := range g[r] {
			if (b[r][c] == Filled) != g[r][c] {
				t.Fatalf("wrong cell at %d,%d:\n%s", r, c, b)
			}
		}
	}
}

func TestPropagateLeavesAmbiguousPuzzleOpen(t *testing.T) {
	// A 2x2 diagonal: two solutions, no line can decide anything.
	rows := [][]int{{1}, {1}}
	cols := [][]int{{1}, {1}}
	b := NewBoard(2, 2)
	if !Propagate(rows, cols, b) {
		t.Fatal("unexpected contradiction")
	}
	if b.String() != "..\n.." {
		t.Fatalf("board changed unexpectedly:\n%s", b)
	}
}

func TestPropagateDetectsContradiction(t *testing.T) {
	// Row says one filled square, columns demand two.
	if Propagate([][]int{{1}, nil}, [][]int{{1}, {1}}, NewBoard(2, 2)) {
		t.Fatal("expected contradiction")
	}
}

func TestPropagateKeepsPlayerKnowledge(t *testing.T) {
	g := mustGrid(t, "#.#", "...", "#.#")
	b := NewBoard(3, 3)
	b[1][1] = Empty
	if !Propagate(g.RowClues(), g.ColClues(), b) {
		t.Fatal("unexpected contradiction")
	}
	if b[1][1] != Empty {
		t.Fatal("known cell was overwritten")
	}
}

func TestBoardHelpers(t *testing.T) {
	b := NewBoard(2, 3)
	if b.Height() != 2 || b.Width() != 3 || b.Complete() {
		t.Fatal("fresh board has wrong shape or is complete")
	}
	b[0][1] = Filled
	c := b.Clone()
	c[0][1] = Empty
	if b[0][1] != Filled {
		t.Fatal("Clone shares memory with the original")
	}
	if b.Equal(c) || !b.Equal(b.Clone()) {
		t.Fatal("Equal is wrong")
	}
	if got := strings.ReplaceAll(b.String(), "\n", "|"); got != ".#.|..." {
		t.Fatalf("String = %q", got)
	}
	if got := b.Col(1); got[0] != Filled || got[1] != Unknown {
		t.Fatalf("Col = %v", got)
	}
}

func TestLineSolvable(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []string
		want bool
	}{
		{"heart", []string{".#.#.", "#####", "#####", ".###.", "..#.."}, true},
		{"ambiguous", []string{"#.", ".#"}, false},
	} {
		g, err := ParseGrid(tc.rows)
		if err != nil {
			t.Fatal(err)
		}
		p := &Puzzle{Grid: g, RowClues: g.RowClues(), ColClues: g.ColClues()}
		if got := LineSolvable(p); got != tc.want {
			t.Errorf("%s: LineSolvable = %v, want %v", tc.name, got, tc.want)
		}
	}
}
