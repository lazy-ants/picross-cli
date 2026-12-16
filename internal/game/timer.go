package game

import (
	"fmt"
	"time"
)

// Timer measures play time. The clock is injectable so tests are deterministic.
type Timer struct {
	now     func() time.Time
	started time.Time
	acc     time.Duration
	running bool
}

// NewTimer returns a stopped timer. A nil clock means time.Now.
func NewTimer(now func() time.Time) *Timer {
	if now == nil {
		now = time.Now
	}
	return &Timer{now: now}
}

// Start begins (or resumes) counting. Starting a running timer does nothing.
func (t *Timer) Start() {
	if t.running {
		return
	}
	t.started = t.now()
	t.running = true
}

// Pause stops counting but keeps the elapsed time.
func (t *Timer) Pause() {
	if !t.running {
		return
	}
	t.acc += t.now().Sub(t.started)
	t.running = false
}

// Running reports whether the timer is counting.
func (t *Timer) Running() bool { return t.running }

// Elapsed is the total counted time.
func (t *Timer) Elapsed() time.Duration {
	if t.running {
		return t.acc + t.now().Sub(t.started)
	}
	return t.acc
}

// Set replaces the elapsed time, e.g. when resuming a saved game.
func (t *Timer) Set(d time.Duration) {
	t.acc = d
	if t.running {
		t.started = t.now()
	}
}

// FormatDuration renders d as m:ss, or h:mm:ss from one hour on.
func FormatDuration(d time.Duration) string {
	secs := int(d.Round(time.Second) / time.Second)
	if secs < 0 {
		secs = 0
	}
	h, m, s := secs/3600, secs%3600/60, secs%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}
