package nonogram

// Status is the outcome of solving a puzzle.
type Status int

const (
	// NoSolution means the clues cannot be satisfied.
	NoSolution Status = iota
	// Unique means exactly one picture satisfies the clues.
	Unique
	// Multiple means at least two different pictures satisfy the clues.
	Multiple
)

func (s Status) String() string {
	switch s {
	case Unique:
		return "unique"
	case Multiple:
		return "multiple solutions"
	default:
		return "no solution"
	}
}

// Solutions returns up to limit distinct solutions of the clues. It combines
// line propagation with backtracking: when propagation stalls, the first
// unknown cell is tried as filled and then as empty.
func Solutions(rowClues, colClues [][]int, limit int) []Board {
	if limit < 1 {
		return nil
	}
	var found []Board
	search(rowClues, colClues, NewBoard(len(rowClues), len(colClues)), limit, &found)
	return found
}

func search(rowClues, colClues [][]int, b Board, limit int, found *[]Board) {
	if len(*found) >= limit || !Propagate(rowClues, colClues, b) {
		return
	}
	r, c, ok := firstUnknown(b)
	if !ok {
		*found = append(*found, b)
		return
	}
	for _, v := range [...]Cell{Filled, Empty} {
		next := b.Clone()
		next[r][c] = v
		search(rowClues, colClues, next, limit, found)
	}
}

func firstUnknown(b Board) (r, c int, ok bool) {
	for r := range b {
		for c := range b[r] {
			if b[r][c] == Unknown {
				return r, c, true
			}
		}
	}
	return 0, 0, false
}

// Solve classifies the puzzle and returns its first solution (nil if none).
func Solve(rowClues, colClues [][]int) (Board, Status) {
	sols := Solutions(rowClues, colClues, 2)
	switch len(sols) {
	case 0:
		return nil, NoSolution
	case 1:
		return sols[0], Unique
	default:
		return sols[0], Multiple
	}
}
