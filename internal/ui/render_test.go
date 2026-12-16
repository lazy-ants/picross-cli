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

func TestCursorIsABracketWithoutColour(t *testing.T) {
	g := newHeart(t)
	out := Board(View{Game: g, Cursor: game.Pos{R: 2, C: 3}, ShowCursor: true}, Style{})
	if strings.Count(out, "[") != 1 {
		t.Fatalf("expected exactly one cursor marker:\n%s", out)
	}
	lines := strings.Split(out, "\n")
	// Row 3 is the third grid line (after title, blank, one clue line... heart has 1 clue line).
	if !strings.Contains(lines[5], "[") {
		t.Fatalf("cursor marker is not on row 3:\n%s", out)
	}
	if !strings.Contains(out, "row 3, column 4") {
		t.Fatalf("status line should name the cursor position:\n%s", out)
	}
}

func TestNoCursorByDefault(t *testing.T) {
	out := Board(View{Game: newHeart(t)}, Style{})
	if strings.Contains(out, "[") || strings.Contains(out, "column") {
		t.Fatalf("cursor drawn although ShowCursor is false:\n%s", out)
	}
}

func TestCrosshairColoursRowAndColumn(t *testing.T) {
	g := newHeart(t)
	out := Board(View{Game: g, Cursor: game.Pos{R: 1, C: 1}, ShowCursor: true}, Style{On: true})
	bg := "\x1b[" + BG(crosshairBG)
	// A 5x5 crosshair covers 5 + 5 - 1 = 9 cells; the cursor cell is also reversed.
	if n := strings.Count(out, bg) + strings.Count(out, ";"+BG(crosshairBG)); n != 9 {
		t.Fatalf("crosshair cells = %d, want 9", n)
	}
	if n := strings.Count(out, ";"+Reverse+"m"); n != 1 {
		t.Fatalf("reverse-video cells = %d, want 1", n)
	}
	if StripANSI(out) == "" || strings.Contains(StripANSI(out), "[") {
		t.Fatal("coloured cursor must not use the bracket marker")
	}
}

func TestActiveClueIsBold(t *testing.T) {
	out := Board(View{Game: newHeart(t), Cursor: game.Pos{R: 1, C: 0}, ShowCursor: true}, Style{On: true})
	if !strings.Contains(out, "\x1b[1m  5\x1b[0m") && !strings.Contains(out, "\x1b[1m5\x1b[0m") {
		t.Fatalf("row clue under the cursor should be bold: %q", out)
	}
}

func TestErrorsAreHiddenUnlessRequested(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Filled) // wrong: the picture is blank there
	out := Board(View{Game: g}, Style{})
	if strings.Contains(out, "!") || strings.Contains(out, "mistake") {
		t.Fatalf("mistakes leaked while ShowErrors is off:\n%s", out)
	}
}

func TestErrorsAreMarkedWithoutColour(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Filled) // wrong fill
	g.Set(1, 0, nonogram.Empty)  // wrong empty mark
	g.Set(1, 1, nonogram.Filled) // correct
	out := Board(View{Game: g, ShowErrors: true}, Style{})
	if strings.Count(out, "!") != 2 {
		t.Fatalf("expected two '!' markers:\n%s", out)
	}
	if !strings.Contains(out, "2 mistake(s)") {
		t.Fatalf("status line should count mistakes:\n%s", out)
	}
}

func TestNoMistakesMessage(t *testing.T) {
	g := newHeart(t)
	g.Set(1, 1, nonogram.Filled)
	out := Board(View{Game: g, ShowErrors: true}, Style{})
	if !strings.Contains(out, "no mistakes") || strings.Contains(out, "!") {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestMistakeColouringBeatsCrosshair(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Filled)
	out := Board(View{Game: g, ShowErrors: true, ShowCursor: true, Cursor: game.Pos{R: 0, C: 2}}, Style{On: true})
	if !strings.Contains(out, BG(errorBG)) {
		t.Fatalf("a wrong fill should be drawn on a red background: %q", out)
	}
	if !strings.Contains(out, "\x1b[1;"+FG(errorFG)+";"+BG(errorBG)+"m") {
		t.Fatalf("wrong fill must not also receive the crosshair background: %q", out)
	}
}
