package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

// loadFile turns a puzzle file into a playable entry. Like the bundled pack, it
// must have exactly one solution, so the player never has to guess.
func loadFile(path string) (puzzles.Entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return puzzles.Entry{}, err
	}
	p, err := nonogram.Parse(string(data))
	if err != nil {
		return puzzles.Entry{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := nonogram.CheckUnique(p); err != nil {
		return puzzles.Entry{}, fmt.Errorf("%s: %w", path, err)
	}
	return puzzles.Entry{ID: 1, Slug: fileSlug(p), Puzzle: p}, nil
}

// fileSlug keys saved progress by the clues, not the file name: renaming the file
// keeps the progress, and a changed puzzle never restores a stale board. The
// colon keeps it apart from the slugs of the bundled pack.
func fileSlug(p *nonogram.Puzzle) string {
	clues := formatClues(p.RowClues) + "/" + formatClues(p.ColClues)
	sum := sha256.Sum256([]byte(strings.TrimSpace(clues)))
	return fmt.Sprintf("file:%x", sum[:8])
}
