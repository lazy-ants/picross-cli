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
}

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
	return st.Paint(" "+glyph, codes...)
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
			if g.ColSatisfied(c) {
				text = st.Dim(text)
			}
			b.WriteString(text)
		}
		b.WriteByte('\n')
	}

	for r := 0; r < h; r++ {
		if r > 0 && r%groupSize == 0 {
			b.WriteByte('\n')
		}
		label := padLeft(rowTexts[r], leftW)
		if g.RowSatisfied(r) {
			label = st.Dim(label)
		}
		b.WriteString(label + " ")
		for c := 0; c < w; c++ {
			b.WriteString(gap(c))
			b.WriteString(v.cellText(r, c, st))
		}
		b.WriteByte('\n')
	}

	fmt.Fprintf(&b, "\nfilled %d/%d\n", g.Count(nonogram.Filled), p.Grid.Filled())
	return b.String()
}
