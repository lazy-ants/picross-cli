package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

const (
	groupSize = 5 // a visual gap every five rows and columns
	cellWidth = 3 // one pad column plus a two-character glyph
)

// View is everything needed to draw the playing field.
type View struct {
	Game    *game.Game
	Elapsed time.Duration
	// Cursor is drawn, with a crosshair along its row and column, when
	// ShowCursor is set.
	Cursor     game.Pos
	ShowCursor bool
	// ShowErrors highlights marks that contradict the solution.
	ShowErrors bool
}

// crosshairBG is the background of the cursor's row and column.
const crosshairBG = 236

// Colours of a wrong mark: white on red for fills, red text for empty marks.
const (
	errorFG = 231
	errorBG = 160
)

func clueStrings(clue []int) []string {
	if len(clue) == 0 {
		return []string{"0"}
	}
	out := make([]string, len(clue))
	for i, n := range clue {
		out[i] = strconv.Itoa(n)
	}
	return out
}

func padLeft(s string, width int) string {
	if n := utf8.RuneCountInString(s); n < width {
		return strings.Repeat(" ", width-n) + s
	}
	return s
}

// gap is the extra space drawn before column c to separate groups of five.
func gap(c int) string {
	if c > 0 && c%groupSize == 0 {
		return " "
	}
	return ""
}

func (v View) cellText(r, c int, st Style) string {
	var glyph string
	var codes []string
	switch v.Game.At(r, c) {
	case nonogram.Filled:
		glyph, codes = "██", []string{FG(nonogram.Palette[v.Game.Puzzle.Color])}
	case nonogram.Empty:
		glyph, codes = " ×", []string{Dim}
	default:
		glyph, codes = " ·", []string{Dim}
	}
	pad := " "
	mistake := v.ShowErrors && v.Game.IsMistake(r, c)
	if mistake {
		pad = "!" // visible even without colour
		if v.Game.At(r, c) == nonogram.Filled {
			codes = []string{Bold, FG(errorFG), BG(errorBG)}
		} else {
			codes = []string{Bold, FG(errorBG)}
		}
	}
	if v.ShowCursor {
		if !mistake && (r == v.Cursor.R || c == v.Cursor.C) {
			codes = append(codes, BG(crosshairBG))
		}
		if r == v.Cursor.R && c == v.Cursor.C {
			codes = append(codes, Reverse)
			if !st.On {
				pad = "[" // without colour the cursor is a bracket before the glyph
			}
		}
	}
	return st.Paint(pad+glyph, codes...)
}

// clueStyle emphasises the clue of the cursor's line and dims finished lines.
func clueStyle(st Style, text string, satisfied, active bool) string {
	switch {
	case active:
		return st.Bold(text)
	case satisfied:
		return st.Dim(text)
	}
	return text
}

// Board draws the title, the column clues, the row clues with the grid, and a
// status line. Lines are separated by "\n" and the result ends with a newline.
func Board(v View, st Style) string {
	g := v.Game
	p := g.Puzzle
	h, w := g.Height(), g.Width()

	rowTexts := make([]string, h)
	leftW := 0
	for r := range rowTexts {
		rowTexts[r] = strings.Join(clueStrings(p.RowClues[r]), " ")
		leftW = max(leftW, len(rowTexts[r]))
	}
	maxH := 1
	for _, clue := range p.ColClues {
		maxH = max(maxH, len(clueStrings(clue)))
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s  %dx%d  %s\n\n", st.Bold(p.Title), w, h, game.FormatDuration(v.Elapsed))

	for line := 0; line < maxH; line++ {
		b.WriteString(strings.Repeat(" ", leftW+1))
		for c := 0; c < w; c++ {
			b.WriteString(gap(c))
			strs := clueStrings(p.ColClues[c])
			text := ""
			if idx := line - (maxH - len(strs)); idx >= 0 {
				text = strs[idx]
			}
			text = padLeft(text, cellWidth)
			text = clueStyle(st, text, g.ColSatisfied(c), v.ShowCursor && c == v.Cursor.C)
			b.WriteString(text)
		}
		b.WriteByte('\n')
	}

	for r := 0; r < h; r++ {
		if r > 0 && r%groupSize == 0 {
			b.WriteByte('\n')
		}
		label := padLeft(rowTexts[r], leftW)
		label = clueStyle(st, label, g.RowSatisfied(r), v.ShowCursor && r == v.Cursor.R)
		b.WriteString(label + " ")
		for c := 0; c < w; c++ {
			b.WriteString(gap(c))
			b.WriteString(v.cellText(r, c, st))
		}
		b.WriteByte('\n')
	}

	fmt.Fprintf(&b, "\nfilled %d/%d", g.Count(nonogram.Filled), p.Grid.Filled())
	if v.ShowCursor {
		fmt.Fprintf(&b, "   row %d, column %d", v.Cursor.R+1, v.Cursor.C+1)
	}
	if v.ShowErrors {
		if n := len(g.Mistakes()); n == 0 {
			b.WriteString("   no mistakes")
		} else {
			b.WriteString("   " + st.Paint(fmt.Sprintf("%d mistake(s)", n), Bold, FG(errorBG)))
		}
	}
	b.WriteByte('\n')
	return b.String()
}
