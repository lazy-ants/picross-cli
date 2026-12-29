package ui

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

func durationOf(seconds int) time.Duration { return time.Duration(seconds) * time.Second }

// Options configure Run.
type Options struct {
	Entries      []puzzles.Entry
	Progress     *game.Progress
	ProgressPath string // where progress is written; empty disables saving
	// Start is the index of a puzzle to open straight away, or -1 for the menu.
	Start int
	Style Style
	Now   func() time.Time // nil means time.Now
	Size  SizeFunc         // nil means the terminal of Run's input
}

// Run takes over the terminal behind in/out: raw mode, alternate screen, the
// menu and the games. It restores the terminal on every exit path. Closing the
// terminal window or a termination signal counts as quitting, so the board is
// saved then too.
func Run(in *os.File, out io.Writer, opt Options) error {
	restore, err := RawMode(in)
	if err != nil {
		return err
	}
	defer restore()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(stop)
	fmt.Fprint(out, EnterScreen)
	defer fmt.Fprint(out, LeaveScreen)

	if opt.Size == nil {
		opt.Size = sizeOf(in)
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	return runScreens(quitOn(stop, ReadKeys(in)), ticker.C, out, opt)
}

// runScreens is Run without the terminal: it only talks to channels and a
// writer, which keeps the navigation logic testable.
func runScreens(keys <-chan Key, ticks <-chan time.Time, out io.Writer, opt Options) error {
	menu := &Menu{Entries: opt.Entries, Progress: opt.Progress, Size: opt.Size}
	var saveErr error
	save := func(s *Session) {
		s.Persist(opt.Progress)
		if opt.ProgressPath == "" {
			return
		}
		if err := opt.Progress.Save(opt.ProgressPath); err != nil && saveErr == nil {
			saveErr = fmt.Errorf("could not save progress: %w", err)
		}
	}

	idx := opt.Start
	for {
		if idx < 0 {
			choice, err := menu.Loop(keys, out, opt.Style)
			if err != nil {
				return err
			}
			if choice < 0 {
				return saveErr
			}
			idx = choice
		}

		e := opt.Entries[idx]
		s := NewSession(e.Puzzle, e.Slug, opt.Now)
		s.Size = opt.Size
		if b, elapsed, ok := opt.Progress.SavedBoard(e.Slug, e.Height(), e.Width()); ok {
			s.Resume(b, elapsed) // a stale board of another shape was already filtered out
		}
		action, err := PlayLoop(s, keys, ticks, out, opt.Style, save)
		if err != nil {
			return err
		}
		menu.Cursor = idx
		idx = -1
		if action == ActionQuit {
			return saveErr
		}
	}
}
