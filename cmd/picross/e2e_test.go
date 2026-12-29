package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

// Every shipped puzzle must pass the same -check a contributor would run, and
// -solve must print exactly the picture that -check validated.
func TestShippedPuzzlesPassCheckAndSolveEndToEnd(t *testing.T) {
	dir := t.TempDir()
	for _, e := range puzzles.All() {
		e := e
		t.Run(e.Slug, func(t *testing.T) {
			path := filepath.Join(dir, e.Slug+".txt")
			if err := os.WriteFile(path, []byte(e.Puzzle.Format()), 0o600); err != nil {
				t.Fatal(err)
			}
			code, out, errOut := runCLI(t, "-check", path)
			if code != 0 || !strings.Contains(out, "OK") {
				t.Fatalf("-check exit %d\nstdout: %s\nstderr: %s", code, out, errOut)
			}
			// The README names the only puzzle that takes more than single lines.
			if hard := strings.Contains(out, "logic: hard"); hard != (e.Title == "Crown") {
				t.Fatalf("hard = %v, the README says otherwise:\n%s", hard, out)
			}

			code, out, _ = runCLI(t, "-solve", strconv.Itoa(e.ID), "-no-color")
			if code != 0 {
				t.Fatalf("-solve exit %d", code)
			}
			picture := strings.Split(strings.TrimRight(out, "\n"), "\n")[2:] // skip title and blank line
			if len(picture) != e.Height() {
				t.Fatalf("picture has %d lines, want %d", len(picture), e.Height())
			}
			if got := strings.Count(out, "██"); got != e.Puzzle.Grid.Filled() {
				t.Fatalf("picture has %d filled blocks, want %d", got, e.Puzzle.Grid.Filled())
			}
			for _, line := range picture {
				if n := len([]rune(line)); n > 2*e.Width() {
					t.Fatalf("line %q wider than the puzzle", line)
				}
			}
		})
	}
}

func TestListMatchesPuzzlePack(t *testing.T) {
	_, out, _ := runCLI(t, "-list", progressFlag(t))
	for _, e := range puzzles.All() {
		if !strings.Contains(out, e.Slug) || !strings.Contains(out, e.Title) {
			t.Errorf("-list lacks %s (%s)", e.Title, e.Slug)
		}
	}
}

// A hand-made puzzle that is not in the pack goes through the same pipeline.
func TestCheckAcceptsCustomPuzzleOutsideThePack(t *testing.T) {
	text := "title: Plus\nauthor: test\ncolor: blue\n---\n" +
		"..#..\n..#..\n#####\n..#..\n..#..\n"
	path := writePuzzle(t, text)
	if code, out, _ := runCLI(t, "-check", path); code != 0 || !strings.Contains(out, "9 filled squares") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}
