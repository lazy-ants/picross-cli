package ui

import (
	"bufio"
	"io"
	"os"
	"strings"
	"time"
)

// Frame turns a screen into terminal output for raw mode: cursor home, each
// line cleared to its end and terminated with CRLF (raw mode does not translate
// "\n"), then everything below cleared.
func Frame(screen string) string {
	var b strings.Builder
	b.WriteString("\x1b[H")
	for _, line := range strings.Split(strings.TrimRight(screen, "\n"), "\n") {
		b.WriteString(line)
		b.WriteString("\x1b[K\r\n")
	}
	b.WriteString("\x1b[J")
	return b.String()
}

// ReadKeys decodes key presses from in on a goroutine. Unknown input is
// skipped and the channel is closed at end of input or on a read error.
func ReadKeys(in io.Reader) <-chan Key {
	ch := make(chan Key)
	go func() {
		defer close(ch)
		br := bufio.NewReader(in)
		for {
			k, err := ReadKey(br)
			if err != nil {
				return
			}
			if k != KeyNone {
				ch <- k
			}
		}
	}()
	return ch
}

// quitOn passes keys through and adds KeyQuit for every signal on stop.
func quitOn(stop <-chan os.Signal, keys <-chan Key) <-chan Key {
	ch := make(chan Key)
	go func() {
		defer close(ch)
		for {
			select {
			case <-stop:
				ch <- KeyQuit
			case k, ok := <-keys:
				if !ok {
					return
				}
				ch <- k
			}
		}
	}()
	return ch
}

// PlayLoop drives a session: it draws, then waits for a key or a clock tick
// (which just redraws the timer). save, if not nil, is called whenever the
// player leaves and the moment the puzzle gets solved, so progress is never
// lost. It returns when the session asks to leave, the input ends or the
// screen cannot be written any more, as when the terminal window was closed.
func PlayLoop(s *Session, keys <-chan Key, ticks <-chan time.Time, out io.Writer, st Style, save func(*Session)) (Action, error) {
	wasSolved := s.Solved
	for {
		if _, err := io.WriteString(out, Frame(Fit(s.Render(st), s.minCols(), s.Size))); err != nil {
			if save != nil {
				save(s)
			}
			return ActionQuit, err
		}
		select {
		case k, ok := <-keys:
			if !ok {
				if save != nil {
					save(s)
				}
				return ActionQuit, nil
			}
			action := s.Handle(k)
			if save != nil && (action != ActionNone || (s.Solved && !wasSolved)) {
				save(s)
			}
			wasSolved = s.Solved
			if action != ActionNone {
				return action, nil
			}
		case <-ticks:
		}
	}
}
