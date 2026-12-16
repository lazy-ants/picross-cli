package nonogram

import (
	"slices"
	"testing"
)

// cells converts ".#x" style strings to []Cell.
func cells(s string) []Cell {
	out := make([]Cell, len(s))
	for i, ch := range s {
		switch ch {
		case '#':
			out[i] = Filled
		case 'x':
			out[i] = Empty
		}
	}
	return out
}

func cellString(cs []Cell) string {
	b := make([]byte, len(cs))
	for i, c := range cs {
		b[i] = c.String()[0]
	}
	return string(b)
}

func TestSolveLine(t *testing.T) {
	tests := []struct {
		name string
		clue []int
		line string
		want string
	}{
		{"overlap in the middle", []int{3}, ".....", "..#.."},
		{"no overlap possible", []int{1}, ".....", "....."},
		{"full line", []int{5}, ".....", "#####"},
		{"empty clue clears the line", nil, "...", "xxx"},
		{"two blocks pinned", []int{1, 1}, "...", "#x#"},
		{"mixed blocks pinned", []int{2, 1}, "....", "##x#"},
		{"known filled anchors the block", []int{3}, "#....", "###xx"},
		{"known empty shifts the block", []int{3}, "x....", "x.##."},
		{"single filled square finishes block of one", []int{1}, "..#..", "xx#xx"},
		{"leftover space on the right", []int{2, 2}, ".......", "......."},
		{"tight fit with gap", []int{2, 2}, ".....", "##x##"},
		{"already solved line stays solved", []int{1, 2}, "#x##", "#x##"},
		{"overlap of larger block", []int{4}, "......", "..##.."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := SolveLine(tc.clue, cells(tc.line))
			if !ok {
				t.Fatalf("SolveLine(%v, %q) reported a contradiction", tc.clue, tc.line)
			}
			if s := cellString(got); s != tc.want {
				t.Fatalf("SolveLine(%v, %q) = %q, want %q", tc.clue, tc.line, s, tc.want)
			}
		})
	}
}

func TestSolveLineContradictions(t *testing.T) {
	tests := []struct {
		name string
		clue []int
		line string
	}{
		{"block too long", []int{4}, "..."},
		{"blocks do not fit", []int{2, 2}, "...."},
		{"too many filled squares", []int{1}, "#.#"},
		{"empty clue but filled square", nil, ".#."},
		{"filled square cannot be reached", []int{2}, "xx#.#"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := SolveLine(tc.clue, cells(tc.line)); ok {
				t.Fatalf("SolveLine(%v, %q) should report a contradiction", tc.clue, tc.line)
			}
		})
	}
}

func TestSolveLineDoesNotModifyInput(t *testing.T) {
	in := cells("...")
	before := slices.Clone(in)
	SolveLine([]int{3}, in)
	if !slices.Equal(in, before) {
		t.Fatal("SolveLine modified its input")
	}
}

// Every arrangement of a clue must be accepted, and every deduction must hold
// in all arrangements: checked exhaustively against brute force for short lines.
func TestSolveLineMatchesBruteForce(t *testing.T) {
	const n = 8
	for mask := 0; mask < 1<<n; mask++ {
		line := make([]bool, n)
		for i := range line {
			line[i] = mask&(1<<i) != 0
		}
		clue := LineClues(line)
		got, ok := SolveLine(clue, make([]Cell, n))
		if !ok {
			t.Fatalf("clue %v of a real line was rejected", clue)
		}
		// The real line must be consistent with every deduction.
		for i, c := range got {
			if (c == Filled && !line[i]) || (c == Empty && line[i]) {
				t.Fatalf("clue %v: deduction %q contradicts real line %v", clue, cellString(got), line)
			}
		}
		// Every fixed square must be forced: another arrangement differing there must not exist.
		for i, c := range got {
			if c == Unknown {
				continue
			}
			for other := 0; other < 1<<n; other++ {
				cand := make([]bool, n)
				for x := range cand {
					cand[x] = other&(1<<x) != 0
				}
				if slices.Equal(LineClues(cand), clue) && cand[i] != (c == Filled) {
					t.Fatalf("clue %v: square %d claimed %v but %v is also valid", clue, i, c, cand)
				}
			}
		}
	}
}
