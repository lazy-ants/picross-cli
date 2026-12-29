// Package ui implements the terminal interface: raw input, key decoding,
// rendering and the interactive screens. It depends only on the standard library.
package ui

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Escape sequences to enter and leave the alternate screen with a hidden cursor.
// Line wrapping is off meanwhile: a wrapped line would push the rest down a row.
const (
	EnterScreen = "\x1b[?1049h\x1b[?25l\x1b[?7l\x1b[2J"
	LeaveScreen = "\x1b[?7h\x1b[?25h\x1b[?1049l"
)

// IsTerminal reports whether f is a terminal. A character-device check alone
// is not enough (/dev/null is one), so it also asks stty, which only succeeds
// on a real terminal.
func IsTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	_, err = stty(f, "-g")
	return err == nil
}

// RawMode puts the terminal behind f into raw mode (no line buffering, no
// echo) using stty and returns a function that restores the previous state.
func RawMode(f *os.File) (restore func() error, err error) {
	saved, err := stty(f, "-g")
	if err != nil {
		return nil, fmt.Errorf("cannot read terminal settings (is stdin a terminal?): %w", err)
	}
	if _, err := stty(f, "raw", "-echo"); err != nil {
		return nil, fmt.Errorf("cannot enable raw mode: %w", err)
	}
	return func() error {
		_, err := stty(f, saved)
		return err
	}, nil
}

// Size returns the terminal's width and height in characters.
func Size(f *os.File) (cols, rows int, err error) {
	out, err := stty(f, "size")
	if err != nil {
		return 0, 0, err
	}
	return parseSize(out)
}

// parseSize understands the "ROWS COLS" output of `stty size`.
func parseSize(out string) (cols, rows int, err error) {
	fields := strings.Fields(out)
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("unexpected stty size output %q", out)
	}
	rows, err1 := strconv.Atoi(fields[0])
	cols, err2 := strconv.Atoi(fields[1])
	if err1 != nil || err2 != nil || rows <= 0 || cols <= 0 {
		return 0, 0, fmt.Errorf("unexpected stty size output %q", out)
	}
	return cols, rows, nil
}

func stty(f *os.File, args ...string) (string, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = f
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}
