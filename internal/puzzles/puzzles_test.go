package puzzles

import (
	"strings"
	"testing"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func TestPackLoads(t *testing.T) {
	entries, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("the pack is empty")
	}
}

// The pack's core promise: every puzzle can be solved by logic, i.e. its
// clues admit exactly one picture and it is the intended one.
func TestEveryPuzzleHasExactlyOneSolution(t *testing.T) {
	for _, e := range All() {
		t.Run(e.Slug, func(t *testing.T) {
			if err := nonogram.CheckUnique(e.Puzzle); err != nil {
				t.Fatalf("puzzle %02d %q: %v", e.ID, e.Title, err)
			}
			sol, status := nonogram.Solve(e.RowClues, e.ColClues)
			if status != nonogram.Unique {
				t.Fatalf("status = %v", status)
			}
			for r := range e.Grid {
				for c := range e.Grid[r] {
					if (sol[r][c] == nonogram.Filled) != e.Grid[r][c] {
						t.Fatalf("solver found a different picture at row %d column %d", r+1, c+1)
					}
				}
			}
		})
	}
}

func TestMetadata(t *testing.T) {
	titles := map[string]bool{}
	slugs := map[string]bool{}
	for i, e := range All() {
		if e.ID != i+1 {
			t.Errorf("numbering has a gap: position %d has ID %d", i+1, e.ID)
		}
		if strings.TrimSpace(e.Title) == "" || titles[e.Title] {
			t.Errorf("puzzle %d: title %q is empty or duplicated", e.ID, e.Title)
		}
		if slugs[e.Slug] {
			t.Errorf("puzzle %d: slug %q is duplicated", e.ID, e.Slug)
		}
		titles[e.Title], slugs[e.Slug] = true, true
		if e.Author == "" {
			t.Errorf("puzzle %d: missing author", e.ID)
		}
		if w, h := e.Width(), e.Height(); min(w, h) < 5 || max(w, h) > 15 {
			t.Errorf("puzzle %d: size %dx%d is outside 5..15", e.ID, w, h)
		}
		if e.Grid.Filled() == 0 {
			t.Errorf("puzzle %d: picture is blank", e.ID)
		}
	}
}

func TestLookups(t *testing.T) {
	first := All()[0]
	if got, ok := ByID(first.ID); !ok || got.Slug != first.Slug {
		t.Fatalf("ByID(%d) = %v, %v", first.ID, got.Slug, ok)
	}
	if got, ok := BySlug(first.Slug); !ok || got.ID != first.ID {
		t.Fatalf("BySlug(%q) = %v, %v", first.Slug, got.ID, ok)
	}
	if _, ok := ByID(0); ok {
		t.Error("ByID(0) should not exist")
	}
	if _, ok := BySlug("no-such-puzzle"); ok {
		t.Error("unknown slug found")
	}
}
