package ui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSize(t *testing.T) {
	tests := []struct {
		in         string
		cols, rows int
		ok         bool
	}{
		{"24 80", 80, 24, true},
		{"  50 132\n", 132, 50, true},
		{"", 0, 0, false},
		{"24", 0, 0, false},
		{"a b", 0, 0, false},
		{"0 80", 0, 0, false},
		{"24 80 1", 0, 0, false},
	}
	for _, tc := range tests {
		cols, rows, err := parseSize(tc.in)
		if (err == nil) != tc.ok || cols != tc.cols || rows != tc.rows {
			t.Errorf("parseSize(%q) = %d, %d, %v", tc.in, cols, rows, err)
		}
	}
}

func TestIsTerminalFalseForRegularFile(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "plain"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if IsTerminal(f) {
		t.Fatal("a regular file is not a terminal")
	}
}

func TestRawModeFailsWithoutTerminal(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := RawMode(f); err == nil {
		t.Fatal("RawMode on /dev/null must fail instead of pretending")
	}
}

func TestIsTerminalFalseForDevNull(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if IsTerminal(f) {
		t.Fatal("/dev/null is a character device but not a terminal")
	}
}
