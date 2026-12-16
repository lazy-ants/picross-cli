package nonogram

// LineClues returns the lengths of the consecutive runs of filled squares in
// line, in order. A line without any filled square has no runs and returns nil.
func LineClues(line []bool) []int {
	var clue []int
	run := 0
	for _, filled := range line {
		if filled {
			run++
			continue
		}
		if run > 0 {
			clue = append(clue, run)
			run = 0
		}
	}
	if run > 0 {
		clue = append(clue, run)
	}
	return clue
}
