package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const heart = "title: Heart\n---\n.#.#.\n#####\n#####\n.###.\n..#..\n"

func TestLoadFileBuildsAPlayableEntry(t *testing.T) {
	e, err := loadFile(writePuzzle(t, heart))
	if err != nil {
		t.Fatal(err)
	}
	if e.ID != 1 || e.Title != "Heart" || !strings.HasPrefix(e.Slug, "file:") {
		t.Fatalf("entry = %d %q %q", e.ID, e.Title, e.Slug)
	}
}

func TestFileProgressKeyFollowsTheCluesNotTheName(t *testing.T) {
	a, errA := loadFile(writePuzzle(t, heart))
	renamed, errB := loadFile(writePuzzle(t, strings.Replace(heart, "Heart", "Love", 1)))
	other, errC := loadFile(writePuzzle(t, "title: Bar\n---\n#####\n"))
	if errA != nil || errB != nil || errC != nil {
		t.Fatal(errA, errB, errC)
	}
	if a.Slug != renamed.Slug || a.Slug == other.Slug {
		t.Fatalf("slugs: %s %s %s", a.Slug, renamed.Slug, other.Slug)
	}
}

func TestFileRejections(t *testing.T) {
	ambiguous := writePuzzle(t, "title: Checker\n---\n#.\n.#\n")
	valid := writePuzzle(t, heart)
	cases := map[string][]string{
		"ambiguous":    {"-file", ambiguous},
		"malformed":    {"-file", writePuzzle(t, "nonsense")},
		"missing":      {"-file", filepath.Join(t.TempDir(), "none.txt")},
		"with -puzzle": {"-file", valid, "-puzzle", "1"},
		"with -list":   {"-file", valid, "-list"},
		"with -solve":  {"-file", valid, "-solve", "1"},
		"with -check":  {"-file", valid, "-check", valid},
	}
	for name, args := range cases {
		code, _, errOut := runCLI(t, args...)
		if code != 2 || errOut == "" || strings.Contains(errOut, "interactive terminal") {
			t.Errorf("%s: exit %d, stderr %q", name, code, errOut)
		}
	}
}

func TestValidFileStillNeedsATerminal(t *testing.T) {
	code, _, errOut := runCLI(t, "-file", writePuzzle(t, heart))
	if code != 2 || !strings.Contains(errOut, "interactive terminal") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}
