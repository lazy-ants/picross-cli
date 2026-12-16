package game

import (
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (f *fakeClock) now() time.Time          { return f.t }
func (f *fakeClock) advance(d time.Duration) { f.t = f.t.Add(d) }

func TestTimerCountsOnlyWhileRunning(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1000, 0)}
	tm := NewTimer(clk.now)

	clk.advance(time.Minute)
	if tm.Elapsed() != 0 {
		t.Fatal("a timer that was never started must read zero")
	}

	tm.Start()
	clk.advance(30 * time.Second)
	if got := tm.Elapsed(); got != 30*time.Second {
		t.Fatalf("running elapsed = %v", got)
	}

	tm.Pause()
	clk.advance(time.Hour)
	if got := tm.Elapsed(); got != 30*time.Second {
		t.Fatalf("paused elapsed = %v", got)
	}

	tm.Start()
	clk.advance(15 * time.Second)
	if got := tm.Elapsed(); got != 45*time.Second {
		t.Fatalf("resumed elapsed = %v", got)
	}
}

func TestTimerStartAndPauseAreIdempotent(t *testing.T) {
	clk := &fakeClock{t: time.Unix(0, 0)}
	tm := NewTimer(clk.now)
	tm.Start()
	clk.advance(10 * time.Second)
	tm.Start() // must not reset the start time
	clk.advance(10 * time.Second)
	tm.Pause()
	tm.Pause()
	if tm.Elapsed() != 20*time.Second || tm.Running() {
		t.Fatalf("elapsed=%v running=%v", tm.Elapsed(), tm.Running())
	}
}

func TestTimerSetResumesFromSavedTime(t *testing.T) {
	clk := &fakeClock{t: time.Unix(0, 0)}
	tm := NewTimer(clk.now)
	tm.Set(90 * time.Second)
	tm.Start()
	clk.advance(10 * time.Second)
	if got := tm.Elapsed(); got != 100*time.Second {
		t.Fatalf("elapsed = %v, want 1m40s", got)
	}
	tm.Set(5 * time.Second) // while running: restarts from now
	clk.advance(2 * time.Second)
	if got := tm.Elapsed(); got != 7*time.Second {
		t.Fatalf("elapsed after Set while running = %v", got)
	}
}

func TestNewTimerDefaultsToWallClock(t *testing.T) {
	tm := NewTimer(nil)
	tm.Start()
	if tm.Elapsed() < 0 {
		t.Fatal("negative elapsed time")
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "0:00"},
		{999 * time.Millisecond, "0:01"},
		{59 * time.Second, "0:59"},
		{61 * time.Second, "1:01"},
		{10*time.Minute + 5*time.Second, "10:05"},
		{time.Hour, "1:00:00"},
		{time.Hour + 2*time.Minute + 3*time.Second, "1:02:03"},
		{-5 * time.Second, "0:00"},
	}
	for _, tc := range tests {
		if got := FormatDuration(tc.d); got != tc.want {
			t.Errorf("FormatDuration(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}
