package nonogram

// SolveLine deduces which squares of one line are certain, given the line's
// clue and what is already known about it.
//
// It runs a dynamic program over all ways to place the clue's blocks that
// agree with the known squares and returns a copy of line in which every
// square that is filled (or empty) in *all* of those placements is set. The
// second result is false when no placement fits, i.e. the line contradicts
// its clue.
func SolveLine(clue []int, line []Cell) ([]Cell, bool) {
	n, k := len(line), len(clue)

	emptyBefore := make([]int, n+1) // emptyBefore[i] = number of Empty squares in line[:i]
	for i, c := range line {
		emptyBefore[i+1] = emptyBefore[i]
		if c == Empty {
			emptyBefore[i+1]++
		}
	}
	// place reports whether block j fits starting at i and returns the state
	// that follows it: the block, then one separating empty square.
	place := func(i, j int) (next int, ok bool) {
		end := i + clue[j]
		if end > n || emptyBefore[end]-emptyBefore[i] != 0 {
			return 0, false
		}
		if end == n {
			return n, true
		}
		if line[end] == Filled {
			return 0, false
		}
		return end + 1, true
	}

	// good[i][j]: line[i:] can still hold blocks j..k-1.
	good := make([][]bool, n+1)
	reach := make([][]bool, n+1)
	for i := range good {
		good[i] = make([]bool, k+1)
		reach[i] = make([]bool, k+1)
	}
	good[n][k] = true
	for i := n - 1; i >= 0; i-- {
		for j := 0; j <= k; j++ {
			ok := line[i] != Filled && good[i+1][j]
			if !ok && j < k {
				if next, fits := place(i, j); fits && good[next][j+1] {
					ok = true
				}
			}
			good[i][j] = ok
		}
	}
	if !good[0][0] {
		return nil, false
	}

	// Walk the valid placements forward and record what each square can be.
	canFill := make([]bool, n)
	canEmpty := make([]bool, n)
	reach[0][0] = true
	for i := 0; i < n; i++ {
		for j := 0; j <= k; j++ {
			if !reach[i][j] {
				continue
			}
			if line[i] != Filled && good[i+1][j] {
				canEmpty[i] = true
				reach[i+1][j] = true
			}
			if j < k {
				if next, fits := place(i, j); fits && good[next][j+1] {
					for x := i; x < i+clue[j]; x++ {
						canFill[x] = true
					}
					if end := i + clue[j]; end < n {
						canEmpty[end] = true
					}
					reach[next][j+1] = true
				}
			}
		}
	}

	out := make([]Cell, n)
	copy(out, line)
	for i := range out {
		switch {
		case canFill[i] && !canEmpty[i]:
			out[i] = Filled
		case canEmpty[i] && !canFill[i]:
			out[i] = Empty
		}
	}
	return out, true
}
