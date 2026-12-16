package ui

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lazy-ants/picross-cli/internal/game"
)

func TestRunScreensPlaysAndSavesProgress(t *testing.T) {
	entries := testEntries(t)
	path := filepath.Join(t.TempDir(), "progress.json")
	prog := game.NewProgress()
	opt := Options{Entries: entries, Progress: prog, ProgressPath: path, Start: -1}

	// Menu -> first puzzle: fill one square, go back, quit.
	var out bytes.Buffer
	keys := feed(KeyEnter, KeyFill, KeyMenu, KeyMenu)
	if err := runScreens(keys, nil, &out, opt); err != nil {
		t.Fatal(err)
	}
	saved, err := game.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok := saved.SavedBoard(entries[0].Slug, entries[0].Height(), entries[0].Width()); !ok {
		t.Fatal("the unfinished board should have been saved on leaving")
	}

	// Second run resumes that board, then solves the puzzle with hints.
	hints := make([]Key, 30)
	for i := range hints {
		hints[i] = KeyHint
	}
	opt.Progress = saved
	out.Reset()
	keys = feed(append(append([]Key{KeyEnter}, hints...), KeyEnter, KeyMenu)...)
	if err := runScreens(keys, nil, &out, opt); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Solved!") {
		t.Fatalf("no solved screen was shown:\n%s", out.String())
	}
	final, _ := game.Load(path)
	if !final.Solved(entries[0].Slug) {
		t.Fatal("the solve was not persisted")
	}
	if _, _, ok := final.SavedBoard(entries[0].Slug, entries[0].Height(), entries[0].Width()); ok {
		t.Fatal("a solved puzzle must drop its partial board")
	}
}

func TestRunScreensStartsDirectlyOnAPuzzle(t *testing.T) {
	entries := testEntries(t)
	var out bytes.Buffer
	opt := Options{Entries: entries, Progress: game.NewProgress(), Start: 1}
	if err := runScreens(feed(KeyQuit), nil, &out, opt); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(StripANSI(out.String()), entries[1].Title) || strings.Contains(out.String(), "solved\r\n") {
		t.Fatalf("expected to land on %q directly:\n%s", entries[1].Title, out.String())
	}
}

func TestRunScreensReportsSaveFailures(t *testing.T) {
	entries := testEntries(t)
	dir := t.TempDir()
	// The progress "file" is a directory, so every save fails.
	opt := Options{Entries: entries, Progress: game.NewProgress(), ProgressPath: dir, Start: 0}
	err := runScreens(feed(KeyFill, KeyQuit), nil, &bytes.Buffer{}, opt)
	if err == nil || !strings.Contains(err.Error(), "could not save progress") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunScreensEndsWhenInputCloses(t *testing.T) {
	opt := Options{Entries: testEntries(t), Progress: game.NewProgress(), Start: -1}
	if err := runScreens(feed(), nil, &bytes.Buffer{}, opt); err != nil {
		t.Fatal(err)
	}
}
