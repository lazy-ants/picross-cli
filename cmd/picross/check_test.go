package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePuzzle(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.txt")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCheckAcceptsUniquePuzzle(t *testing.T) {
	path := writePuzzle(t, "title: Heart\ncolor: red\n---\n.#.#.\n#####\n#####\n.###.\n..#..\n")
	code, out, _ := runCLI(t, "-check", path)
	if code != 0 || !strings.Contains(out, "OK") || !strings.Contains(out, `"Heart" 5x5`) {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	if !strings.Contains(out, "rows:    1,1 | 5 | 5 | 3 | 1") || !strings.Contains(out, "columns: 2 | 4 | 4 | 4 | 2") {
		t.Fatalf("clue summary missing:\n%s", out)
	}
}

func TestCheckReportsAmbiguousPuzzle(t *testing.T) {
	// A 2x2 checkerboard has two solutions.
	path := writePuzzle(t, "title: Checker\n---\n#.\n.#\n")
	code, out, _ := runCLI(t, "-check", path)
	if code != 1 || !strings.Contains(out, "AMBIGUOUS") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}

func TestCheckRejectsInvalidInput(t *testing.T) {
	cases := map[string]string{
		"no separator": "title: X\n#.#\n",
		"ragged rows":  "title: X\n---\n#.#\n#.\n",
		"bad glyph":    "title: X\n---\n#?#\n",
		"bad colour":   "title: X\ncolor: chartreuse\n---\n#\n",
		"empty":        "",
	}
	for name, text := range cases {
		code, _, errOut := runCLI(t, "-check", writePuzzle(t, text))
		if code != 2 || errOut == "" {
			t.Errorf("%s: exit %d, stderr %q", name, code, errOut)
		}
	}
	if code, _, errOut := runCLI(t, "-check", filepath.Join(t.TempDir(), "missing.txt")); code != 2 || errOut == "" {
		t.Errorf("missing file: exit %d, stderr %q", code, errOut)
	}
}

func TestFormatClues(t *testing.T) {
	got := formatClues([][]int{{1, 2}, nil, {10}})
	if got != "1,2 | 0 | 10" {
		t.Fatalf("formatClues = %q", got)
	}
}
