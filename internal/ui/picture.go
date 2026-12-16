package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

// Picture draws the finished image: filled squares as colour blocks in the
// puzzle's colour, everything else blank. It is also used by `--solve`.
func Picture(p *nonogram.Puzzle, st Style) string {
	color := nonogram.Palette[p.Color]
	var b strings.Builder
	for _, row := range p.Grid {
		for _, filled := range row {
			if filled {
				b.WriteString(st.Paint("██", FG(color)))
			} else {
				b.WriteString("  ")
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// SolvedScreen is shown when the last clue is satisfied: the revealed picture
// with the title, author and time.
func SolvedScreen(p *nonogram.Puzzle, elapsed time.Duration, newBest bool, st Style) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s in %s", st.Paint("Solved!", Bold, FG(nonogram.Palette["green"])),
		st.Bold(p.Title), game.FormatDuration(elapsed))
	if newBest {
		b.WriteString("  " + st.Paint("new best time", Bold, FG(nonogram.Palette["yellow"])))
	}
	b.WriteString("\n\n")
	b.WriteString(Picture(p, st))
	if p.Author != "" {
		fmt.Fprintf(&b, "\n%s\n", st.Dim("by "+p.Author))
	}
	return b.String()
}
