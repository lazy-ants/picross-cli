package nonogram

import (
	"reflect"
	"strings"
	"testing"
)

const heartText = `# a comment
title: Heart
author: Lazy Ants
color: red
size: 5x5
---
.#.#.
#####
#####
.###.
..#..
`

func TestParsePuzzle(t *testing.T) {
	p, err := Parse(heartText)
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Heart" || p.Author != "Lazy Ants" || p.Color != "red" {
		t.Fatalf("header = %q %q %q", p.Title, p.Author, p.Color)
	}
	if p.Width() != 5 || p.Height() != 5 {
		t.Fatalf("size = %dx%d", p.Width(), p.Height())
	}
	if want := [][]int{{1, 1}, {5}, {5}, {3}, {1}}; !reflect.DeepEqual(p.RowClues, want) {
		t.Fatalf("RowClues = %v, want %v", p.RowClues, want)
	}
	if want := [][]int{{2}, {4}, {4}, {4}, {2}}; !reflect.DeepEqual(p.ColClues, want) {
		t.Fatalf("ColClues = %v, want %v", p.ColClues, want)
	}
}

func TestParseDefaultsAndLineEndings(t *testing.T) {
	p, err := Parse("title: Dot\r\n---\r\n#\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if p.Color != DefaultColor || p.Author != "" {
		t.Fatalf("defaults wrong: color=%q author=%q", p.Color, p.Author)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name, text, want string
	}{
		{"no separator", "title: X\n#.#", "'---'"},
		{"no title", "author: A\n---\n#", "title"},
		{"bad header line", "title\n---\n#", "key: value"},
		{"unknown key", "title: X\nfoo: bar\n---\n#", "unknown header key"},
		{"unknown color", "title: X\ncolor: plaid\n---\n#", "unknown color"},
		{"size mismatch", "title: X\nsize: 3x3\n---\n##\n##", "3x3"},
		{"bad size", "title: X\nsize: big\n---\n#", "invalid size"},
		{"no picture", "title: X\n---\n", "no rows"},
		{"bad picture", "title: X\n---\n#o", "invalid character"},
		{"ragged picture", "title: X\n---\n##\n#", "row 2"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.text)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestColorNamesSortedAndComplete(t *testing.T) {
	names := ColorNames()
	if len(names) != len(Palette) {
		t.Fatalf("got %d names for %d colours", len(names), len(Palette))
	}
	for i := 1; i < len(names); i++ {
		if names[i-1] >= names[i] {
			t.Fatalf("names not sorted: %v", names)
		}
	}
}

// Notepad on Windows saves UTF-8 files with a byte order mark.
func TestParseIgnoresAByteOrderMark(t *testing.T) {
	p, err := Parse("\xef\xbb\xbf" + heartText)
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Heart" || p.Width() != 5 || p.Height() != 5 {
		t.Fatalf("got %q %dx%d", p.Title, p.Width(), p.Height())
	}
}

// Files saved by classic Mac editors end every line with a lone CR.
func TestParseAcceptsALoneCRAsLineTerminator(t *testing.T) {
	p, err := Parse(strings.ReplaceAll(heartText, "\n", "\r"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Heart" || p.Width() != 5 || p.Height() != 5 {
		t.Fatalf("got %q %dx%d", p.Title, p.Width(), p.Height())
	}
}

func TestParseColorNameIsCaseInsensitive(t *testing.T) {
	p, err := Parse("title: X\ncolor: Red\n---\n#")
	if err != nil {
		t.Fatal(err)
	}
	if p.Color != "red" {
		t.Fatalf("color = %q, want red", p.Color)
	}
}
