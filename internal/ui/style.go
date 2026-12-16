package ui

import (
	"regexp"
	"strconv"
	"strings"
)

// SGR attribute codes understood by Style.Paint.
const (
	Bold      = "1"
	Dim       = "2"
	Underline = "4"
	Reverse   = "7"
)

// FG selects a 256-colour foreground.
func FG(n int) string { return "38;5;" + strconv.Itoa(n) }

// BG selects a 256-colour background.
func BG(n int) string { return "48;5;" + strconv.Itoa(n) }

// Style decides whether text gets ANSI colour. The zero value is plain text,
// which is what NO_COLOR users, pipes and tests get.
type Style struct{ On bool }

// Paint wraps text in one SGR sequence combining all codes. Combining them in
// a single sequence avoids nested resets cutting a background short.
func (s Style) Paint(text string, codes ...string) string {
	if !s.On || len(codes) == 0 || text == "" {
		return text
	}
	return "\x1b[" + strings.Join(codes, ";") + "m" + text + "\x1b[0m"
}

// Bold renders text in bold.
func (s Style) Bold(text string) string { return s.Paint(text, Bold) }

// Dim renders text faint.
func (s Style) Dim(text string) string { return s.Paint(text, Dim) }

// ColorEnabled applies the NO_COLOR convention (https://no-color.org): any
// non-empty NO_COLOR disables colour, as does TERM=dumb or a non-terminal output.
func ColorEnabled(getenv func(string) string, isTTY bool) bool {
	if getenv("NO_COLOR") != "" || getenv("TERM") == "dumb" {
		return false
	}
	return isTTY
}

var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// StripANSI removes escape sequences, e.g. to measure or compare output.
func StripANSI(s string) string { return ansi.ReplaceAllString(s, "") }
