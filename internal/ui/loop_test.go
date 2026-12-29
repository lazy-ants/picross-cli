package ui

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFrameUsesCRLFAndClears(t *testing.T) {
	got := Frame("one\ntwo\n")
	want := "\x1b[Hone\x1b[K\r\ntwo\x1b[K\r\n\x1b[J"
	if got != want {
		t.Fatalf("Frame = %q, want %q", got, want)
	}
}

// feed returns a channel that delivers the keys and then reports end of input.
func feed(keys ...Key) <-chan Key {
	ch := make(chan Key, len(keys))
	for _, k := range keys {
		ch <- k
	}
	close(ch)
	return ch
}

func TestPlayLoopReturnsActionAndSaves(t *testing.T) {
	s, _ := newSession(t)
	var out bytes.Buffer
	saves := 0
	action, err := PlayLoop(s, feed(KeyFill, KeyRight, KeyMenu), nil, &out, Style{}, func(*Session) { saves++ })
	if err != nil || action != ActionMenu {
		t.Fatalf("action=%v err=%v", action, err)
	}
	if saves != 1 {
		t.Fatalf("saves = %d, want 1 (only when leaving)", saves)
	}
	// One frame is drawn before waiting for each of the three keys; leaving ends the loop.
	if n := strings.Count(out.String(), "\x1b[H"); n != 3 {
		t.Fatalf("frames drawn = %d, want 3", n)
	}
	if !strings.Contains(out.String(), "Heart") {
		t.Fatal("frames should contain the board")
	}
}

func TestPlayLoopTicksRedrawWithoutHandlingKeys(t *testing.T) {
	s, clk := newSession(t)
	ticks := make(chan time.Time, 1)
	keys := make(chan Key)
	var out bytes.Buffer
	done := make(chan Action)
	go func() { a, _ := PlayLoop(s, keys, ticks, &out, Style{}, nil); done <- a }()

	clk.advance(65 * time.Second)
	ticks <- time.Now()
	keys <- KeyQuit
	if a := <-done; a != ActionQuit {
		t.Fatalf("action = %v", a)
	}
	if !strings.Contains(out.String(), "1:05") {
		t.Fatalf("tick did not refresh the clock:\n%s", out.String())
	}
}

func TestPlayLoopSavesOnSolveAndOnEndOfInput(t *testing.T) {
	s, _ := newSession(t)
	var saves int
	solve := func() {
		for r := range s.Game.Puzzle.Grid {
			for c, filled := range s.Game.Puzzle.Grid[r] {
				if filled {
					s.Game.Set(r, c, 1)
				}
			}
		}
	}
	solve()
	var out bytes.Buffer
	// First key makes the solved state visible and triggers a save; then input ends.
	action, _ := PlayLoop(s, feed(KeyErrors), nil, &out, Style{}, func(*Session) { saves++ })
	if action != ActionQuit || saves != 2 {
		t.Fatalf("action=%v saves=%d, want quit with 2 saves (on solve, on end of input)", action, saves)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, bytes.ErrTooLarge }

func TestPlayLoopStopsOnWriteError(t *testing.T) {
	s, _ := newSession(t)
	if _, err := PlayLoop(s, feed(KeyFill), nil, failingWriter{}, Style{}, nil); err == nil {
		t.Fatal("write errors must end the loop")
	}
}

func TestReadKeysSkipsUnknownAndCloses(t *testing.T) {
	ch := ReadKeys(strings.NewReader("%\x1b[Aq"))
	var got []Key
	for k := range ch {
		got = append(got, k)
	}
	if len(got) != 2 || got[0] != KeyUp || got[1] != KeyMenu {
		t.Fatalf("keys = %v", got)
	}
}

func TestPlayLoopSavesWhenTheScreenIsGone(t *testing.T) {
	s, _ := newSession(t)
	saves := 0
	if _, err := PlayLoop(s, nil, nil, failingWriter{}, Style{}, func(*Session) { saves++ }); err == nil || saves != 1 {
		t.Fatalf("err=%v saves=%d, want an error and one save", err, saves)
	}
}

func TestQuitOnTurnsASignalIntoQuit(t *testing.T) {
	stop := make(chan os.Signal, 1)
	keys := make(chan Key)
	got := quitOn(stop, keys)

	keys <- KeyFill
	if k := <-got; k != KeyFill {
		t.Fatalf("key = %v, want it passed through", k)
	}
	stop <- os.Interrupt // while no key is pressed
	if k := <-got; k != KeyQuit {
		t.Fatalf("key = %v, want KeyQuit", k)
	}
	close(keys)
	if _, ok := <-got; ok {
		t.Fatal("the end of input must be passed on")
	}
}
