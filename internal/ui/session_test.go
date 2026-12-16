package ui

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func newSession(t testing.TB) (*Session, *fakeClock) {
	t.Helper()
	clk := &fakeClock{t: time.Unix(1000, 0)}
	p, err := nonogram.Parse(heartText)
	if err != nil {
		t.Fatal(err)
	}
	return NewSession(p, "heart", clk.now), clk
}

// fakeClock is safe for use from the test and from a running PlayLoop goroutine.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (f *fakeClock) now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.t
}

func (f *fakeClock) advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.t = f.t.Add(d)
}

func press(s *Session, keys ...Key) {
	for _, k := range keys {
		s.Handle(k)
	}
}

func TestCursorMovementIsClamped(t *testing.T) {
	s, _ := newSession(t)
	press(s, KeyUp, KeyLeft)
	if s.Cursor != (game.Pos{R: 0, C: 0}) {
		t.Fatalf("cursor escaped the top-left corner: %v", s.Cursor)
	}
	for i := 0; i < 10; i++ {
		press(s, KeyDown, KeyRight)
	}
	if s.Cursor != (game.Pos{R: 4, C: 4}) {
		t.Fatalf("cursor escaped the bottom-right corner: %v", s.Cursor)
	}
}

func TestFillMarkClear(t *testing.T) {
	s, _ := newSession(t)
	press(s, KeyRight, KeyFill)
	if s.Game.At(0, 1) != nonogram.Filled {
		t.Fatal("fill failed")
	}
	press(s, KeyFill)
	if s.Game.At(0, 1) != nonogram.Unknown {
		t.Fatal("filling a filled cell should clear it")
	}
	press(s, KeyMark)
	if s.Game.At(0, 1) != nonogram.Empty {
		t.Fatal("mark failed")
	}
	press(s, KeyFill, KeyClear)
	if s.Game.At(0, 1) != nonogram.Unknown {
		t.Fatal("clear failed")
	}
}

func TestSpanFillWithAnchor(t *testing.T) {
	s, _ := newSession(t)
	press(s, KeyDown, KeyAnchor, KeyRight, KeyRight, KeyRight, KeyRight, KeyFill)
	if s.Game.Count(nonogram.Filled) != 5 {
		t.Fatalf("span should fill the whole row:\n%s", s.Game.Board())
	}
	if _, ok := s.Game.Undo(); !ok || s.Game.Count(nonogram.Filled) != 0 {
		t.Fatal("a span is one undo step")
	}
}

func TestSpanRejectsDiagonalAndCanBeCancelled(t *testing.T) {
	s, _ := newSession(t)
	press(s, KeyAnchor, KeyRight, KeyDown, KeyFill)
	if !strings.Contains(s.Message, "one row or one column") || s.Game.Count(nonogram.Filled) != 0 {
		t.Fatalf("diagonal span not rejected: %q", s.Message)
	}
	press(s, KeyEsc) // cancels the anchor instead of leaving
	if a := s.Handle(KeyEsc); a != ActionMenu {
		t.Fatalf("second Esc should go back to the menu, got %v", a)
	}
}

func TestUndoRedoMoveCursor(t *testing.T) {
	s, _ := newSession(t)
	press(s, KeyDown, KeyDown, KeyRight, KeyFill, KeyUp, KeyUp, KeyLeft)
	press(s, KeyUndo)
	if s.Cursor != (game.Pos{R: 2, C: 1}) || s.Game.At(2, 1) != nonogram.Unknown {
		t.Fatalf("undo: cursor=%v", s.Cursor)
	}
	press(s, KeyRedo)
	if s.Game.At(2, 1) != nonogram.Filled {
		t.Fatal("redo did not restore the fill")
	}
}

func TestHintMovesCursorAndExplains(t *testing.T) {
	s, _ := newSession(t)
	press(s, KeyHint)
	if !strings.HasPrefix(s.Message, "hint:") {
		t.Fatalf("message = %q", s.Message)
	}
	if s.Game.Count(nonogram.Unknown) != 24 {
		t.Fatal("a hint should resolve exactly one square")
	}
	if s.Game.At(s.Cursor.R, s.Cursor.C) == nonogram.Unknown {
		t.Fatal("cursor should sit on the hinted square")
	}
}

func TestToggleErrors(t *testing.T) {
	s, _ := newSession(t)
	press(s, KeyErrors)
	if !s.ShowErrors {
		t.Fatal("errors not enabled")
	}
	press(s, KeyErrors)
	if s.ShowErrors {
		t.Fatal("errors not disabled")
	}
}

func TestResetNeedsConfirmation(t *testing.T) {
	s, _ := newSession(t)
	press(s, KeyFill, KeyReset)
	if s.Game.Count(nonogram.Filled) != 1 || !strings.Contains(s.Message, "again") {
		t.Fatal("first R must only ask for confirmation")
	}
	press(s, KeyDown, KeyReset) // another key in between cancels the confirmation
	if s.Game.Count(nonogram.Filled) != 1 {
		t.Fatal("confirmation must expire after another key")
	}
	press(s, KeyReset)
	if s.Game.Count(nonogram.Filled) != 0 {
		t.Fatal("second R should clear the board")
	}
}

func TestSolvingStopsClockAndFreezesBoard(t *testing.T) {
	s, clk := newSession(t)
	clk.advance(90 * time.Second)
	for r := range s.Game.Puzzle.Grid {
		for c, filled := range s.Game.Puzzle.Grid[r] {
			if filled {
				s.Game.Set(r, c, nonogram.Filled)
			}
		}
	}
	press(s, KeyErrors) // any key triggers the solved check
	if !s.Solved || s.Timer.Running() {
		t.Fatal("completion not detected")
	}
	clk.advance(time.Hour)
	if s.Timer.Elapsed() != 90*time.Second {
		t.Fatalf("clock kept running: %v", s.Timer.Elapsed())
	}
	press(s, KeyClear, KeyFill)
	if !s.Game.Solved() {
		t.Fatal("a solved board must not change")
	}
	out := s.Render(Style{})
	if !strings.Contains(out, "Solved!") || !strings.Contains(out, "1:30") {
		t.Fatalf("solved screen:\n%s", out)
	}
	if a := s.Handle(KeyEnter); a != ActionMenu {
		t.Fatalf("Enter on the solved screen should leave, got %v", a)
	}
}

func TestMenuAndQuitKeys(t *testing.T) {
	s, _ := newSession(t)
	if s.Handle(KeyMenu) != ActionMenu || s.Handle(KeyQuit) != ActionQuit {
		t.Fatal("q should go to the menu and Ctrl-C should quit")
	}
	if s.Handle(KeyEsc) != ActionMenu {
		t.Fatal("Esc without an anchor should go to the menu")
	}
}

func TestPersistSavesBoardThenSolveOnce(t *testing.T) {
	s, clk := newSession(t)
	prog := game.NewProgress()
	press(s, KeyFill)
	clk.advance(10 * time.Second)
	s.Persist(prog)
	if b, el, ok := prog.SavedBoard("heart", 5, 5); !ok || b[0][0] != nonogram.Filled || el != 10*time.Second {
		t.Fatalf("board not saved: ok=%v el=%v", ok, el)
	}

	prog.MarkSolved("heart", 100*time.Second) // an earlier, slower solve
	s.Solved = true
	s.Persist(prog)
	if secs, _ := prog.Best("heart"); secs != 10 || !s.NewBest {
		t.Fatalf("best = %d newBest = %v", secs, s.NewBest)
	}
	clk.advance(time.Hour)
	s.Persist(prog) // idempotent
	if secs, _ := prog.Best("heart"); secs != 10 {
		t.Fatalf("best changed on repeated persist: %d", secs)
	}
}

func TestResumeRestoresBoardAndTime(t *testing.T) {
	s, clk := newSession(t)
	b := nonogram.NewBoard(5, 5)
	b[1][1] = nonogram.Filled
	if err := s.Resume(b, 2*time.Minute); err != nil {
		t.Fatal(err)
	}
	clk.advance(5 * time.Second)
	if s.Game.At(1, 1) != nonogram.Filled || s.Timer.Elapsed() != 125*time.Second {
		t.Fatalf("resume: cell=%v elapsed=%v", s.Game.At(1, 1), s.Timer.Elapsed())
	}
	if err := s.Resume(nonogram.NewBoard(2, 2), 0); err == nil {
		t.Fatal("a board of the wrong size must be rejected")
	}
}

func TestRenderContainsHelpAndMessages(t *testing.T) {
	s, _ := newSession(t)
	press(s, KeyAnchor)
	out := s.Render(Style{})
	for _, want := range []string{"Heart", "space fill", "span from row 1, column 1", "span start set"} {
		if !strings.Contains(out, want) {
			t.Errorf("render lacks %q:\n%s", want, out)
		}
	}
}
