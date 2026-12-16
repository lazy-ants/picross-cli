package nonogram

import (
	"slices"
	"testing"
)

// bits converts "#.#" style strings to []bool.
func bits(s string) []bool {
	out := make([]bool, len(s))
	for i, ch := range s {
		out[i] = ch == '#'
	}
	return out
}

func TestLineClues(t *testing.T) {
	tests := []struct {
		line string
		want []int
	}{
		{"", nil},
		{".....", nil},
		{"#", []int{1}},
		{".###.", []int{3}},
		{"#.#.#", []int{1, 1, 1}},
		{"##.###", []int{2, 3}},
		{"..##..#", []int{2, 1}},
		{"#####", []int{5}},
	}
	for _, tc := range tests {
		t.Run(tc.line, func(t *testing.T) {
			if got := LineClues(bits(tc.line)); !slices.Equal(got, tc.want) {
				t.Fatalf("LineClues(%q) = %v, want %v", tc.line, got, tc.want)
			}
		})
	}
}

func TestCellString(t *testing.T) {
	for cell, want := range map[Cell]string{Unknown: ".", Filled: "#", Empty: "x"} {
		if got := cell.String(); got != want {
			t.Errorf("Cell(%d).String() = %q, want %q", cell, got, want)
		}
	}
}
