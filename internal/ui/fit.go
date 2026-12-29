package ui

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

// SizeFunc reports the terminal's current size in characters; 0, 0 means unknown.
type SizeFunc func() (cols, rows int)

// sizeOf asks the terminal behind f for its size, at most once a second: that is
// how often the timer redraws, and every question starts a process.
func sizeOf(f *os.File) SizeFunc {
	var asked time.Time
	var cols, rows int
	return func() (int, int) {
		if asked.IsZero() || time.Since(asked) >= time.Second {
			cols, rows, _ = Size(f) // 0, 0 on error
			asked = time.Now()
		}
		return cols, rows
	}
}

// Fit makes a screen fit the terminal. A screen that is too tall scrolls, which
// hides the column clues, so spacer lines are dropped, starting at the bottom.
// If that is not enough, or a line of the playing field (minCols wide) would be
// cut, the player is told what is needed instead.
func Fit(screen string, minCols int, size SizeFunc) string {
	if size == nil {
		return screen
	}
	cols, rows := size()
	if cols <= 0 || rows <= 0 {
		return screen
	}
	lines := strings.Split(strings.TrimRight(screen, "\n"), "\n")
	spacers := 0
	for _, l := range lines {
		if l == "" {
			spacers++
		}
	}
	// Frame ends the last line too, so the cursor needs one more row.
	minRows := len(lines) - spacers + 1
	if cols < minCols || rows < minRows {
		return fmt.Sprintf("Terminal too small: %dx%d\nNeeded: %dx%d\n", cols, rows, max(cols, minCols), max(rows, minRows))
	}
	for i := len(lines) - 1; i >= 0 && len(lines)+1 > rows; i-- {
		if lines[i] == "" {
			lines = append(lines[:i], lines[i+1:]...)
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// screenWidth is the number of columns the widest line takes.
func screenWidth(screen string) int {
	w := 0
	for _, l := range strings.Split(StripANSI(screen), "\n") {
		w = max(w, utf8.RuneCountInString(l))
	}
	return w
}

// beside puts right next to left, separated by a gap.
func beside(left, right []string) []string {
	const space = 4
	w := screenWidth(strings.Join(left, "\n"))
	out := make([]string, 0, max(len(left), len(right)))
	for i := 0; i < max(len(left), len(right)); i++ {
		l := ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			l += strings.Repeat(" ", w-screenWidth(l)+space) + right[i]
		}
		out = append(out, l)
	}
	return out
}
