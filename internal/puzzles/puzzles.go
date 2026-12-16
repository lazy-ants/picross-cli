// Package puzzles ships the built-in puzzle pack. Every puzzle is a text file
// in data/ named NN-slug.txt (see nonogram.Parse for the format).
package puzzles

import (
	"embed"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"sync"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

//go:embed data/*.txt
var dataFS embed.FS

var fileName = regexp.MustCompile(`^(\d{2})-([a-z0-9]+(?:-[a-z0-9]+)*)\.txt$`)

// Entry is one puzzle of the pack.
type Entry struct {
	ID   int    // the NN of the file name, starting at 1
	Slug string // stable identifier used for saved progress, e.g. "heart"
	*nonogram.Puzzle
}

// Load parses every embedded puzzle, sorted by ID.
func Load() ([]Entry, error) {
	files, err := dataFS.ReadDir("data")
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, f := range files {
		m := fileName.FindStringSubmatch(f.Name())
		if m == nil {
			return nil, fmt.Errorf("data/%s: file name must look like NN-slug.txt", f.Name())
		}
		raw, err := dataFS.ReadFile("data/" + f.Name())
		if err != nil {
			return nil, err
		}
		p, err := nonogram.Parse(string(raw))
		if err != nil {
			return nil, fmt.Errorf("data/%s: %w", f.Name(), err)
		}
		id, _ := strconv.Atoi(m[1])
		entries = append(entries, Entry{ID: id, Slug: m[2], Puzzle: p})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	return entries, nil
}

var (
	once    sync.Once
	cached  []Entry
	loadErr error
)

// All returns the built-in puzzles. A broken embedded file is a programming
// error that the package tests catch, so All panics instead of returning it.
func All() []Entry {
	once.Do(func() { cached, loadErr = Load() })
	if loadErr != nil {
		panic(loadErr)
	}
	return cached
}

// ByID finds a puzzle by its number.
func ByID(id int) (Entry, bool) {
	for _, e := range All() {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// BySlug finds a puzzle by its slug.
func BySlug(slug string) (Entry, bool) {
	for _, e := range All() {
		if e.Slug == slug {
			return e, true
		}
	}
	return Entry{}, false
}
