package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

// Exit codes of -check.
const (
	exitUnique    = 0
	exitAmbiguous = 1
	exitInvalid   = 2
)

// runCheck parses a puzzle file and proves (by exhaustive search) whether its
// clues have exactly one solution.
func runCheck(path string, stdout, stderr io.Writer) int {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "picross: %v\n", err)
		return exitInvalid
	}
	p, err := nonogram.Parse(string(data))
	if err != nil {
		fmt.Fprintf(stderr, "picross: %s: %v\n", path, err)
		return exitInvalid
	}
	fmt.Fprintf(stdout, "%s: %q %dx%d, %d filled squares\n", path, p.Title, p.Width(), p.Height(), p.Grid.Filled())
	fmt.Fprintf(stdout, "rows:    %s\n", formatClues(p.RowClues))
	fmt.Fprintf(stdout, "columns: %s\n", formatClues(p.ColClues))

	err = nonogram.CheckUnique(p)
	var amb *nonogram.AmbiguousError
	switch {
	case err == nil:
		fmt.Fprintln(stdout, "OK: the clues have exactly one solution")
		if nonogram.LineSolvable(p) {
			fmt.Fprintln(stdout, "logic: one row or column at a time is enough")
		} else {
			fmt.Fprintln(stdout, "logic: hard, some steps need several rows and columns together")
		}
		return exitUnique
	case errors.As(err, &amb):
		fmt.Fprintf(stdout, "AMBIGUOUS: %v\n", err)
		return exitAmbiguous
	default:
		fmt.Fprintf(stderr, "picross: %v\n", err)
		return exitInvalid
	}
}

func formatClues(all [][]int) string {
	parts := make([]string, len(all))
	for i, c := range all {
		if len(c) == 0 {
			parts[i] = "0"
			continue
		}
		s := make([]string, len(c))
		for j, n := range c {
			s[j] = fmt.Sprint(n)
		}
		parts[i] = strings.Join(s, ",")
	}
	return strings.Join(parts, " | ")
}
