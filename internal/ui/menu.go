package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/nonogram"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

// Menu is the puzzle selection screen.
type Menu struct {
	Entries  []puzzles.Entry
	Progress *game.Progress
	Cursor   int
	Size     SizeFunc // nil means any size will do
}

// Handle applies a key. choice is the index of the chosen puzzle, or -1.
func (m *Menu) Handle(k Key) (choice int, quit bool) {
	switch k {
	case KeyUp:
		m.Cursor = max(m.Cursor-1, 0)
	case KeyDown:
		m.Cursor = min(m.Cursor+1, len(m.Entries)-1)
	case KeyEnter, KeyFill:
		return m.Cursor, false
	case KeyMenu, KeyEsc, KeyQuit:
		return -1, true
	}
	return -1, false
}

// status returns the marker shown next to a puzzle: solved, started or new.
func (m *Menu) status(e puzzles.Entry, st Style) string {
	switch {
	case m.Progress.Solved(e.Slug):
		mark := st.Paint("✓", Bold, FG(nonogram.Palette["green"]))
		if secs, ok := m.Progress.Best(e.Slug); ok {
			return fmt.Sprintf("%s %s", mark, game.FormatDuration(durationOf(secs)))
		}
		return mark
	case m.Progress.Puzzles[e.Slug].Board != nil:
		return st.Dim("… in progress")
	}
	return ""
}

// Render draws the list and, next to it, the picture of a solved puzzle under the cursor.
func (m *Menu) Render(st Style) string {
	var b strings.Builder
	solved := 0
	titleW := 0
	for _, e := range m.Entries {
		titleW = max(titleW, len(e.Title))
		if m.Progress.Solved(e.Slug) {
			solved++
		}
	}
	fmt.Fprintf(&b, "%s  %d/%d solved\n\n", st.Bold("picross"), solved, len(m.Entries))
	var list []string
	for i, e := range m.Entries {
		line := fmt.Sprintf("%02d  %-*s  %2dx%-2d  %s", e.ID, titleW, e.Title, e.Width(), e.Height(), m.status(e, st))
		if i == m.Cursor {
			line = "> " + st.Paint(strings.TrimRight(StripANSI(line), " "), Bold, Reverse)
		} else {
			line = "  " + line
		}
		list = append(list, line)
	}
	if sel := m.Entries[m.Cursor]; m.Progress.Solved(sel.Slug) {
		// Beside the list, not below: together they would not fit 24 rows.
		picture := strings.Split(strings.TrimSuffix(Picture(sel.Puzzle, st), "\n"), "\n")
		list = beside(list, picture)
	}
	b.WriteString(strings.Join(list, "\n") + "\n")
	b.WriteString("\n" + st.Dim("↑/↓ select · enter play · q quit") + "\n")
	return b.String()
}

// Loop shows the menu until a puzzle is chosen (its index) or the player
// quits (-1). Closed input counts as quitting.
func (m *Menu) Loop(keys <-chan Key, out io.Writer, st Style) (int, error) {
	for {
		if _, err := io.WriteString(out, Frame(Fit(m.Render(st), 0, m.Size))); err != nil {
			return -1, err
		}
		k, ok := <-keys
		if !ok {
			return -1, nil
		}
		if choice, quit := m.Handle(k); quit {
			return -1, nil
		} else if choice >= 0 {
			return choice, nil
		}
	}
}
