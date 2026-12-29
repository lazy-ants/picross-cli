package ui

import (
	"strings"
	"testing"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

func fixed(cols, rows int) SizeFunc { return func() (int, int) { return cols, rows } }

func TestFitDropsSpacersFromTheBottomUp(t *testing.T) {
	const screen = "title\n\na\n\nb\n\nhelp\n"
	for rows, want := range map[int]string{
		8: screen,
		7: "title\n\na\n\nb\nhelp\n",
		6: "title\n\na\nb\nhelp\n",
		5: "title\na\nb\nhelp\n",
	} {
		if got := Fit(screen, 0, fixed(80, rows)); got != want {
			t.Errorf("%d rows: %q, want %q", rows, got, want)
		}
	}
}

func TestFitSaysWhatIsNeeded(t *testing.T) {
	if got := Fit("a\nb\nc\n", 30, fixed(20, 10)); !strings.Contains(got, "20x10") || !strings.Contains(got, "30x10") {
		t.Errorf("too narrow: %q", got)
	}
	if got := Fit("a\nb\nc\n", 30, fixed(80, 3)); !strings.Contains(got, "80x3") || !strings.Contains(got, "80x4") {
		t.Errorf("too low: %q", got)
	}
}

func TestFitLeavesTheScreenAloneWhenTheSizeIsUnknown(t *testing.T) {
	for _, size := range []SizeFunc{nil, fixed(0, 0)} {
		if got := Fit("a\n\nb\n", 99, size); got != "a\n\nb\n" {
			t.Errorf("got %q", got)
		}
	}
}

// Every bundled puzzle has to be playable in a standard 80x24 terminal.
func TestEverythingFitsAStandardTerminal(t *testing.T) {
	check := func(what, screen string, minCols int) {
		t.Helper()
		got := Fit(screen, minCols, fixed(80, 24))
		if strings.Contains(got, "too small") {
			t.Errorf("%s: %q", what, got)
		}
		if n := strings.Count(got, "\n"); n > 23 {
			t.Errorf("%s: %d lines", what, n)
		}
		if w := screenWidth(got); w > 80 {
			t.Errorf("%s: %d columns", what, w)
		}
	}
	m := &Menu{Entries: puzzles.All(), Progress: game.NewProgress()}
	for i, e := range puzzles.All() {
		s := NewSession(e.Puzzle, e.Slug, nil)
		check(e.Title, s.Render(Style{}), s.minCols())
		press(s, KeyErrors, KeyAnchor) // the tallest screen: a pending span and a message
		out := s.Render(Style{})
		check(e.Title+" with a span", out, s.minCols())
		if got := Fit(out, s.minCols(), fixed(80, 24)); !strings.HasPrefix(got, e.Title) || !strings.Contains(got, "q menu") {
			t.Errorf("%s: the title or the help is missing:\n%s", e.Title, got)
		}
		press(s, KeyEsc)
		for !s.Solved {
			press(s, KeyHint)
		}
		check(e.Title+" solved", s.Render(Style{}), s.minCols())

		m.Progress.MarkSolved(e.Slug, 1)
		m.Cursor = i
		check("menu on "+e.Title, m.Render(Style{}), 0)
	}
}

func TestPlayLoopFitsTheTerminal(t *testing.T) {
	s, _ := newSession(t)
	s.Size = fixed(10, 24)
	var out strings.Builder
	if _, err := PlayLoop(s, feed(KeyQuit), nil, &out, Style{}, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Terminal too small: 10x24") {
		t.Fatalf("no warning:\n%s", out.String())
	}
}
