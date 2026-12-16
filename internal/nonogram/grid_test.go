package nonogram

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseGridAndClues(t *testing.T) {
	g, err := ParseGrid([]string{
		".#.#.",
		"#####",
		".###.",
		"..#..",
	})
	if err != nil {
		t.Fatal(err)
	}
	if g.Height() != 4 || g.Width() != 5 {
		t.Fatalf("size = %dx%d, want 5x4", g.Width(), g.Height())
	}
	wantRows := [][]int{{1, 1}, {5}, {3}, {1}}
	if got := g.RowClues(); !reflect.DeepEqual(got, wantRows) {
		t.Errorf("RowClues = %v, want %v", got, wantRows)
	}
	wantCols := [][]int{{1}, {3}, {3}, {3}, {1}}
	if got := g.ColClues(); !reflect.DeepEqual(got, wantCols) {
		t.Errorf("ColClues = %v, want %v", got, wantCols)
	}
	if g.Filled() != 11 {
		t.Errorf("Filled = %d, want 11", g.Filled())
	}
}

func TestParseGridErrors(t *testing.T) {
	tests := []struct {
		name string
		rows []string
		want string
	}{
		{"no rows", nil, "no rows"},
		{"empty row", []string{""}, "width"},
		{"ragged", []string{"##", "#"}, "row 2"},
		{"bad char", []string{"#o"}, "invalid character"},
		{"too wide", []string{strings.Repeat("#", MaxSize+1)}, "width"},
		{"too tall", make([]string, MaxSize+1), "rows"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseGrid(tc.rows)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestGridStringRoundTrip(t *testing.T) {
	rows := []string{"#.#", ".#.", "###"}
	g, err := ParseGrid(rows)
	if err != nil {
		t.Fatal(err)
	}
	if got := g.String(); got != strings.Join(rows, "\n") {
		t.Fatalf("String() = %q", got)
	}
}

func TestGridCol(t *testing.T) {
	g, _ := ParseGrid([]string{"#.", "##", ".#"})
	if got := LineClues(g.Col(0)); !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("col 0 clue = %v", got)
	}
}
