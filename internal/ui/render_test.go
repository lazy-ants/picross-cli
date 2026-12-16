package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

const heartText = "title: Heart\ncolor: red\n---\n.#.#.\n#####\n#####\n.###.\n..#..\n"

func newHeart(t testing.TB) *game.Game {
	t.Helper()
	p, err := nonogram.Parse(heartText)
	if err != nil {
		t.Fatal(err)
	}
	return game.New(p)
}

func TestBoardEmptyGolden(t *testing.T) {
	got := Board(View{Game: newHeart(t)}, Style{})
	want := "Heart  5x5  0:00\n\n" +
		"      2  4  4  4  2\n" +
		"1 1   ·  ·  ·  ·  ·\n" +
		"  5   ·  ·  ·  ·  ·\n" +
		"  5   ·  ·  ·  ·  ·\n" +
		"  3   ·  ·  ·  ·  ·\n" +
		"  1   ·  ·  ·  ·  ·\n" +
		"\nfilled 0/16\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestBoardWithMarksGolden(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 1, nonogram.Filled)
	g.Set(0, 3, nonogram.Filled)
	g.Set(0, 0, nonogram.Empty)
	got := Board(View{Game: g, Elapsed: 75 * time.Second}, Style{})
	want := "Heart  5x5  1:15\n\n" +
		"      2  4  4  4  2\n" +
		"1 1   ×  ██ ·  ██ ·\n" +
		"  5   ·  ·  ·  ·  ·\n" +
		"  5   ·  ·  ·  ·  ·\n" +
		"  3   ·  ·  ·  ·  ·\n" +
		"  1   ·  ·  ·  ·  ·\n" +
		"\nfilled 2/16\n"
	// Normalise glyph padding differences: compare the rows token by token.
	if tokens(got) != tokens(want) {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

// tokens collapses whitespace so the test checks content and order, not padding.
func tokens(s string) string { return strings.Join(strings.Fields(s), " ") }

func TestBoardSeparatesGroupsOfFive(t *testing.T) {
	rows := []string{"#.........", "..........", "..........", "..........", "..........", ".........#"}
	p, err := nonogram.Parse("title: Wide\n---\n" + strings.Join(rows, "\n") + "\n")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(Board(View{Game: game.New(p)}, Style{}), "\n")
	// title, blank, 1 clue line, 5 rows, blank group separator, 1 row.
	if lines[8] != "" || lines[9] == "" {
		t.Fatalf("expected a blank line between row 5 and row 6:\n%s", strings.Join(lines, "\n"))
	}
	// Columns 5 and 6 are separated by one extra space.
	first := lines[3]
	if !strings.Contains(first, "·   ·") {
		t.Fatalf("missing column group gap in %q", first)
	}
}

func TestBoardColourOnlyAddsEscapeCodes(t *testing.T) {
	g := newHeart(t)
	for c := 0; c < 5; c++ {
		g.Set(1, c, nonogram.Filled)
	}
	plain := Board(View{Game: g}, Style{})
	colored := Board(View{Game: g}, Style{On: true})
	if StripANSI(colored) != plain {
		t.Fatalf("colour changed the text:\n%q\n%q", StripANSI(colored), plain)
	}
	if !strings.Contains(colored, "\x1b[2m") {
		t.Fatal("satisfied clues should be dimmed")
	}
	if !strings.Contains(colored, "\x1b["+FG(nonogram.Palette["red"])+"m") {
		t.Fatal("filled cells should use the puzzle colour")
	}
}

func TestBoardUsesNarrowCluesForZeroLines(t *testing.T) {
	p, err := nonogram.Parse("title: Dot\n---\n#..\n...\n...\n")
	if err != nil {
		t.Fatal(err)
	}
	out := Board(View{Game: game.New(p)}, Style{})
	if !strings.Contains(out, " 0 ") && !strings.Contains(out, "0  ") {
		t.Fatalf("blank rows and columns should show a 0 clue:\n%s", out)
	}
}

func TestClueStringsAndPadLeft(t *testing.T) {
	if got := clueStrings(nil); len(got) != 1 || got[0] != "0" {
		t.Fatalf("clueStrings(nil) = %v", got)
	}
	if got := strings.Join(clueStrings([]int{3, 12}), " "); got != "3 12" {
		t.Fatalf("clueStrings = %q", got)
	}
	if padLeft("7", 3) != "  7" || padLeft("12345", 3) != "12345" || padLeft("██", 3) != " ██" {
		t.Fatal("padLeft must count runes, not bytes")
	}
}
