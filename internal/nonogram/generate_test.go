package nonogram

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestNewAcceptsUniquePuzzle(t *testing.T) {
	p, err := New("Heart", "me", "red", []string{".#.#.", "#####", "#####", ".###.", "..#.."})
	if err != nil {
		t.Fatal(err)
	}
	if p.Color != "red" || p.Width() != 5 {
		t.Fatalf("unexpected puzzle %+v", p)
	}
}

func TestNewRejectsAmbiguousPuzzle(t *testing.T) {
	_, err := New("Diagonal", "", "", []string{"#.", ".#"})
	var amb *AmbiguousError
	if !errors.As(err, &amb) {
		t.Fatalf("err = %v, want *AmbiguousError", err)
	}
	if !amb.Alternative.Complete() {
		t.Fatal("alternative solution should be complete")
	}
	if amb.Row != 0 || amb.Col != 0 {
		t.Fatalf("difference at %d,%d, want 0,0", amb.Row, amb.Col)
	}
	if !strings.Contains(err.Error(), "row 1, column 1") {
		t.Fatalf("message = %q", err)
	}
}

func TestNewValidatesInput(t *testing.T) {
	if _, err := New("", "", "", []string{"#"}); err == nil {
		t.Error("empty title accepted")
	}
	if _, err := New("T", "", "plaid", []string{"#"}); err == nil {
		t.Error("unknown colour accepted")
	}
	if _, err := New("T", "", "", []string{"#o"}); err == nil {
		t.Error("bad bitmap accepted")
	}
}

func TestFormatRoundTrip(t *testing.T) {
	p, err := New("Arrow", "Lazy Ants", "blue", []string{"..#..", ".###.", "#####", "..#..", "..#.."})
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(p.Format())
	if err != nil {
		t.Fatalf("Parse(Format()) failed: %v\n%s", err, p.Format())
	}
	if !reflect.DeepEqual(p.Grid, back.Grid) || back.Title != p.Title || back.Author != p.Author || back.Color != p.Color {
		t.Fatalf("round trip changed the puzzle:\n%s", p.Format())
	}
}

func TestCheckUniqueOnParsedPuzzle(t *testing.T) {
	p, err := Parse("title: Diagonal\n---\n#.\n.#\n")
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckUnique(p); err == nil {
		t.Fatal("expected ambiguity error")
	}
}
