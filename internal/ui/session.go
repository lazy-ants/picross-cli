package ui

import (
	"fmt"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

// Action tells the caller what the player wants after a key press.
type Action int

const (
	// ActionNone keeps playing.
	ActionNone Action = iota
	// ActionMenu returns to the puzzle list.
	ActionMenu
	// ActionQuit leaves the program.
	ActionQuit
)

// helpLine has to fit 80 columns; the README lists every key.
const helpLine = "arrows  space fill  x mark  c clear  v span  h hint  e errors  u undo  q menu"

// Session is one puzzle being played: the game, its clock and the UI state
// (cursor, pending span anchor, messages). Handle and Render are pure with
// respect to the terminal, so the whole session is unit-testable.
type Session struct {
	Slug       string
	Game       *game.Game
	Timer      *game.Timer
	Cursor     game.Pos
	ShowErrors bool
	Message    string
	Solved     bool
	NewBest    bool
	Size       SizeFunc // nil means any size will do

	anchor       *game.Pos
	confirmReset bool
	persisted    bool
}

// NewSession starts a puzzle; the clock starts immediately. A nil clock means time.Now.
func NewSession(p *nonogram.Puzzle, slug string, now func() time.Time) *Session {
	s := &Session{Slug: slug, Game: game.New(p), Timer: game.NewTimer(now)}
	s.Timer.Start()
	return s
}

// Resume restores a saved board and the time already spent on it.
func (s *Session) Resume(b nonogram.Board, elapsed time.Duration) error {
	if err := s.Game.Restore(b); err != nil {
		return err
	}
	s.Timer.Set(elapsed)
	s.checkSolved()
	return nil
}

// Handle applies one key press.
func (s *Session) Handle(k Key) Action {
	if k != KeyReset {
		s.confirmReset = false
	}
	switch k {
	case KeyQuit:
		return ActionQuit
	case KeyMenu:
		return ActionMenu
	}
	if s.Solved {
		if k == KeyEnter || k == KeyEsc {
			return ActionMenu
		}
		return ActionNone
	}

	s.Message = ""
	switch k {
	case KeyEsc:
		if s.anchor == nil {
			return ActionMenu
		}
		s.anchor = nil
		s.Message = "span cancelled"
	case KeyUp, KeyDown, KeyLeft, KeyRight:
		s.move(k)
	case KeyFill:
		s.paint(nonogram.Filled)
	case KeyMark:
		s.paint(nonogram.Empty)
	case KeyClear:
		s.paint(nonogram.Unknown)
	case KeyAnchor:
		if s.anchor != nil {
			s.anchor = nil
			s.Message = "span cancelled"
		} else {
			a := s.Cursor
			s.anchor = &a
			s.Message = "span start set: move along a row or column, then press space, x or c"
		}
	case KeyUndo:
		if p, ok := s.Game.Undo(); ok {
			s.Cursor = p
			s.Message = "undone"
		}
	case KeyRedo:
		if p, ok := s.Game.Redo(); ok {
			s.Cursor = p
			s.Message = "redone"
		}
	case KeyHint:
		s.hint()
	case KeyErrors:
		s.ShowErrors = !s.ShowErrors
	case KeyReset:
		if !s.confirmReset {
			s.confirmReset = true
			s.Message = "press R again to clear the whole board"
		} else {
			s.confirmReset = false
			s.Game.Reset()
			s.anchor = nil
			s.Message = "board cleared"
		}
	}
	s.checkSolved()
	return ActionNone
}

func (s *Session) move(k Key) {
	switch k {
	case KeyUp:
		s.Cursor.R--
	case KeyDown:
		s.Cursor.R++
	case KeyLeft:
		s.Cursor.C--
	case KeyRight:
		s.Cursor.C++
	}
	s.Cursor.R = min(max(s.Cursor.R, 0), s.Game.Height()-1)
	s.Cursor.C = min(max(s.Cursor.C, 0), s.Game.Width()-1)
}

func (s *Session) paint(v nonogram.Cell) {
	if s.anchor != nil {
		n, err := s.Game.SetSpan(*s.anchor, s.Cursor, v)
		if err != nil {
			s.Message = "a span must stay in one row or one column"
			return
		}
		s.anchor = nil
		s.Message = fmt.Sprintf("%d cell(s) changed", n)
		return
	}
	if v == nonogram.Unknown {
		s.Game.Set(s.Cursor.R, s.Cursor.C, v)
		return
	}
	s.Game.Toggle(s.Cursor.R, s.Cursor.C, v)
}

func (s *Session) hint() {
	h, ok := s.Game.ApplyHint()
	if !ok {
		s.Message = "nothing left to hint"
		return
	}
	s.Cursor = h.Pos
	what := map[nonogram.Cell]string{nonogram.Filled: "filled", nonogram.Empty: "empty"}[h.Value]
	switch h.Kind {
	case game.HintMistake:
		s.Message = fmt.Sprintf("hint: fixed a wrong mark, the square is %s", what)
	case game.HintDeduce:
		s.Message = fmt.Sprintf("hint: %s proves this square is %s", h.Why, what)
	default:
		s.Message = fmt.Sprintf("hint: revealed a square (%s)", what)
	}
}

func (s *Session) checkSolved() {
	if !s.Solved && s.Game.Solved() {
		s.Solved = true
		s.Timer.Pause()
		s.anchor = nil
		s.Message = ""
	}
}

// Persist records the outcome in prog: a solve (with its time) or the
// unfinished board. Solves are recorded once.
func (s *Session) Persist(prog *game.Progress) {
	if !s.Solved {
		prog.SaveBoard(s.Slug, s.Game.Board(), s.Timer.Elapsed())
		return
	}
	if s.persisted {
		return
	}
	prev, had := prog.Best(s.Slug)
	prog.MarkSolved(s.Slug, s.Timer.Elapsed())
	cur, _ := prog.Best(s.Slug)
	s.NewBest = had && cur < prev
	s.persisted = true
}

// minCols is the narrowest terminal that shows the whole playing field.
func (s *Session) minCols() int {
	if s.Solved {
		return 2 * s.Game.Width()
	}
	return screenWidth(Board(View{Game: s.Game}, Style{}))
}

// Render returns the current screen.
func (s *Session) Render(st Style) string {
	if s.Solved {
		return SolvedScreen(s.Game.Puzzle, s.Timer.Elapsed(), s.NewBest, st) +
			"\n" + st.Dim("press enter to go back to the menu") + "\n"
	}
	out := Board(View{
		Game: s.Game, Elapsed: s.Timer.Elapsed(),
		Cursor: s.Cursor, ShowCursor: true, ShowErrors: s.ShowErrors,
	}, st)
	if s.anchor != nil {
		out += fmt.Sprintf("span from row %d, column %d\n", s.anchor.R+1, s.anchor.C+1)
	}
	out += "\n" + s.Message + "\n" + st.Dim(helpLine) + "\n"
	return out
}
