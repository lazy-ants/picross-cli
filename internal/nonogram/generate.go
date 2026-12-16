package nonogram

import (
	"fmt"
	"strings"
)

// AmbiguousError is returned for puzzles that have more than one solution.
// Such a puzzle cannot be solved by logic alone, so it must not be shipped.
type AmbiguousError struct {
	// Alternative is a second picture that satisfies the same clues.
	Alternative Board
	// Row and Col locate the first square (0-based) where it differs from
	// the intended picture.
	Row, Col int
}

func (e *AmbiguousError) Error() string {
	return fmt.Sprintf("puzzle has more than one solution (first difference at row %d, column %d)", e.Row+1, e.Col+1)
}

// CheckUnique verifies that the puzzle's clues admit exactly one solution,
// which must be its own picture. It returns an *AmbiguousError otherwise.
func CheckUnique(p *Puzzle) error {
	sols := Solutions(p.RowClues, p.ColClues, 2)
	switch len(sols) {
	case 0:
		return fmt.Errorf("clues cannot be satisfied")
	case 1:
		return nil
	}
	// Report where the other solution departs from the intended picture.
	for _, alt := range sols {
		for r := range p.Grid {
			for c := range p.Grid[r] {
				if (alt[r][c] == Filled) != p.Grid[r][c] {
					return &AmbiguousError{Alternative: alt, Row: r, Col: c}
				}
			}
		}
	}
	return &AmbiguousError{Alternative: sols[1]}
}

// New builds a puzzle from a '#'/'.' bitmap and rejects it unless the clues
// determine the picture uniquely.
func New(title, author, color string, rows []string) (*Puzzle, error) {
	if color == "" {
		color = DefaultColor
	}
	if _, ok := Palette[color]; !ok {
		return nil, fmt.Errorf("unknown color %q", color)
	}
	g, err := ParseGrid(rows)
	if err != nil {
		return nil, err
	}
	p := &Puzzle{Title: title, Author: author, Color: color, Grid: g, RowClues: g.RowClues(), ColClues: g.ColClues()}
	if title == "" {
		return nil, fmt.Errorf("missing title")
	}
	if err := CheckUnique(p); err != nil {
		return nil, err
	}
	return p, nil
}

// Format writes the puzzle in the text format understood by Parse.
func (p *Puzzle) Format() string {
	var b strings.Builder
	fmt.Fprintf(&b, "title: %s\n", p.Title)
	if p.Author != "" {
		fmt.Fprintf(&b, "author: %s\n", p.Author)
	}
	fmt.Fprintf(&b, "color: %s\n", p.Color)
	fmt.Fprintf(&b, "size: %dx%d\n---\n%s\n", p.Width(), p.Height(), p.Grid)
	return b.String()
}
