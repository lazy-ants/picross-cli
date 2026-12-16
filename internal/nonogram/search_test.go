package nonogram

import "testing"

func TestSolveStatuses(t *testing.T) {
	tests := []struct {
		name       string
		rows, cols [][]int
		want       Status
	}{
		{"unique line-solvable", [][]int{{2}, {1}}, [][]int{{2}, {1}}, Unique},
		{"two diagonals", [][]int{{1}, {1}}, [][]int{{1}, {1}}, Multiple},
		{"contradictory totals", [][]int{{2}, {2}}, [][]int{{1}, {1}}, NoSolution},
		{"too long for the board", [][]int{{3}}, [][]int{{1}, {1}}, NoSolution},
		{"all empty", [][]int{nil, nil}, [][]int{nil, nil}, Unique},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sol, got := Solve(tc.rows, tc.cols)
			if got != tc.want {
				t.Fatalf("status = %v, want %v", got, tc.want)
			}
			if (got == NoSolution) != (sol == nil) {
				t.Fatalf("solution %v inconsistent with status %v", sol, got)
			}
		})
	}
}

func TestSolutionsLimit(t *testing.T) {
	rows, cols := [][]int{{1}, {1}, {1}}, [][]int{{1}, {1}, {1}}
	if n := len(Solutions(rows, cols, 100)); n != 6 {
		t.Fatalf("3x3 permutation matrices: got %d solutions, want 6", n)
	}
	if n := len(Solutions(rows, cols, 2)); n != 2 {
		t.Fatalf("limit 2 returned %d solutions", n)
	}
	if Solutions(rows, cols, 0) != nil {
		t.Fatal("limit 0 should return nil")
	}
}

func TestSolutionsAreValid(t *testing.T) {
	rows, cols := [][]int{{1}, {1}, {1}}, [][]int{{1}, {1}, {1}}
	for _, sol := range Solutions(rows, cols, 10) {
		if !sol.Complete() {
			t.Fatalf("incomplete solution:\n%s", sol)
		}
		g := make(Grid, sol.Height())
		for r := range sol {
			g[r] = make([]bool, sol.Width())
			for c := range sol[r] {
				g[r][c] = sol[r][c] == Filled
			}
		}
		if !equalClues(g.RowClues(), rows) || !equalClues(g.ColClues(), cols) {
			t.Fatalf("solution does not satisfy the clues:\n%s", sol)
		}
	}
}

func equalClues(a, b [][]int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}
		for j := range a[i] {
			if a[i][j] != b[i][j] {
				return false
			}
		}
	}
	return true
}

// Some unique puzzles cannot be finished by line solving alone; the search
// must handle them. Find one among all 4x4 pictures to prove the point.
func TestSearchSolvesWhatPropagationCannot(t *testing.T) {
	const n = 4
	for mask := 0; mask < 1<<(n*n); mask++ {
		g := make(Grid, n)
		for r := range g {
			g[r] = make([]bool, n)
			for c := range g[r] {
				g[r][c] = mask&(1<<(r*n+c)) != 0
			}
		}
		rows, cols := g.RowClues(), g.ColClues()
		b := NewBoard(n, n)
		if !Propagate(rows, cols, b) || b.Complete() {
			continue
		}
		sol, status := Solve(rows, cols)
		if status != Unique {
			continue
		}
		for r := range g {
			for c := range g[r] {
				if (sol[r][c] == Filled) != g[r][c] {
					t.Fatalf("search returned a wrong picture for\n%s", g)
				}
			}
		}
		return
	}
	t.Fatal("no 4x4 puzzle found that needs backtracking")
}
