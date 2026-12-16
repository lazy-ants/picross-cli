package ui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/nonogram"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

func testEntries(t testing.TB) []puzzles.Entry {
	t.Helper()
	all := puzzles.All()
	if len(all) < 3 {
		t.Fatal("the pack should have at least three puzzles")
	}
	return all[:3]
}

func TestMenuNavigationAndChoice(t *testing.T) {
	m := &Menu{Entries: testEntries(t), Progress: game.NewProgress()}
	m.Handle(KeyUp)
	if m.Cursor != 0 {
		t.Fatalf("cursor went above the list: %d", m.Cursor)
	}
	m.Handle(KeyDown)
	m.Handle(KeyDown)
	m.Handle(KeyDown)
	if m.Cursor != 2 {
		t.Fatalf("cursor = %d, want 2 (clamped)", m.Cursor)
	}
	if c, q := m.Handle(KeyEnter); c != 2 || q {
		t.Fatalf("Enter = %d, %v", c, q)
	}
	for _, k := range []Key{KeyMenu, KeyEsc, KeyQuit} {
		if _, q := m.Handle(k); !q {
			t.Errorf("key %v should quit", k)
		}
	}
	if c, q := m.Handle(KeyMark); c != -1 || q {
		t.Fatal("unrelated keys must do nothing")
	}
}

func TestMenuRenderShowsProgress(t *testing.T) {
	entries := testEntries(t)
	prog := game.NewProgress()
	prog.MarkSolved(entries[0].Slug, 65*time.Second)
	b := nonogram.NewBoard(entries[1].Height(), entries[1].Width())
	b[0][0] = nonogram.Filled
	prog.SaveBoard(entries[1].Slug, b, time.Second)

	m := &Menu{Entries: entries, Progress: prog}
	out := m.Render(Style{})
	for _, want := range []string{"1/3 solved", "01  Heart", "✓ 1:05", "in progress", "> 01"} {
		if !strings.Contains(out, want) {
			t.Errorf("menu lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "██") {
		t.Error("the picture of a solved puzzle under the cursor should be previewed")
	}
	m.Cursor = 1
	if strings.Contains(m.Render(Style{}), "██") {
		t.Error("unsolved puzzles must not be previewed")
	}
}

func TestMenuRenderColourOnlyAddsEscapes(t *testing.T) {
	m := &Menu{Entries: testEntries(t), Progress: game.NewProgress()}
	if StripANSI(m.Render(Style{On: true})) != m.Render(Style{}) {
		t.Fatal("colour changed the menu text")
	}
}

func TestMenuLoopReturnsChoiceOrQuit(t *testing.T) {
	m := &Menu{Entries: testEntries(t), Progress: game.NewProgress()}
	var out bytes.Buffer
	if c, err := m.Loop(feed(KeyDown, KeyEnter), &out, Style{}); err != nil || c != 1 {
		t.Fatalf("choice = %d, err = %v", c, err)
	}
	if c, _ := m.Loop(feed(KeyMenu), &out, Style{}); c != -1 {
		t.Fatalf("quit returned %d", c)
	}
	if c, _ := m.Loop(feed(), &out, Style{}); c != -1 {
		t.Fatal("closed input should count as quitting")
	}
	if _, err := m.Loop(feed(KeyEnter), failingWriter{}, Style{}); err == nil {
		t.Fatal("write errors must propagate")
	}
}
