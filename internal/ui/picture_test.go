package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func TestPicturePlain(t *testing.T) {
	g := newHeart(t)
	got := Picture(g.Puzzle, Style{})
	want := "  ██  ██  \n" +
		"██████████\n" +
		"██████████\n" +
		"  ██████  \n" +
		"    ██    \n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestPictureUsesPuzzleColour(t *testing.T) {
	p, _ := nonogram.Parse("title: T\ncolor: cyan\n---\n#.\n")
	out := Picture(p, Style{On: true})
	if !strings.Contains(out, "\x1b["+FG(nonogram.Palette["cyan"])+"m██") {
		t.Fatalf("filled blocks not coloured cyan: %q", out)
	}
	if StripANSI(out) != "██  \n" {
		t.Fatalf("plain text = %q", StripANSI(out))
	}
}

func TestSolvedScreen(t *testing.T) {
	g := newHeart(t)
	out := SolvedScreen(g.Puzzle, 83*time.Second, true, Style{})
	for _, want := range []string{"Solved!", "Heart", "1:23", "new best time", "██"} {
		if !strings.Contains(out, want) {
			t.Errorf("solved screen lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(SolvedScreen(g.Puzzle, time.Second, false, Style{}), "new best") {
		t.Error("no best-time banner expected")
	}
	g.Puzzle.Author = "Lazy Ants"
	if !strings.Contains(SolvedScreen(g.Puzzle, time.Second, false, Style{}), "by Lazy Ants") {
		t.Error("author credit missing")
	}
}
