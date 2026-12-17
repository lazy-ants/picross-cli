package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

// EnvProgressFile overrides where progress is stored.
const EnvProgressFile = "PICROSS_PROGRESS"

const progressVersion = 1

// ErrCorrupt marks a progress file that was read but could not be decoded.
var ErrCorrupt = errors.New("corrupt progress file")

// SetAside renames a damaged progress file so that the next Save cannot destroy
// it. Earlier backups are never overwritten. It returns the new name.
func SetAside(path string) (string, error) {
	backup := path + ".corrupt"
	for n := 1; ; n++ {
		if _, err := os.Lstat(backup); errors.Is(err, fs.ErrNotExist) {
			return backup, os.Rename(path, backup)
		} else if err != nil {
			return "", err
		}
		backup = fmt.Sprintf("%s.corrupt.%d", path, n)
	}
}

// Record is what is remembered about one puzzle.
type Record struct {
	Solved         bool     `json:"solved,omitempty"`
	BestSeconds    int      `json:"best_seconds,omitempty"`
	Board          []string `json:"board,omitempty"`
	ElapsedSeconds int      `json:"elapsed_seconds,omitempty"`
}

// Progress is the player's saved state across puzzles, keyed by puzzle slug.
type Progress struct {
	Version int               `json:"version"`
	Puzzles map[string]Record `json:"puzzles"`
}

// NewProgress returns empty progress.
func NewProgress() *Progress {
	return &Progress{Version: progressVersion, Puzzles: map[string]Record{}}
}

// DefaultPath is $PICROSS_PROGRESS or <user config dir>/picross-cli/progress.json.
func DefaultPath() (string, error) {
	if p := os.Getenv(EnvProgressFile); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "picross-cli", "progress.json"), nil
}

// Load reads progress from path. A missing file yields empty progress and no
// error. A corrupt file yields empty progress together with an error, so the
// caller can warn and carry on instead of refusing to start.
func Load(path string) (*Progress, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return NewProgress(), nil
	}
	if err != nil {
		return NewProgress(), err
	}
	p := NewProgress()
	if err := json.Unmarshal(data, p); err != nil {
		return NewProgress(), fmt.Errorf("%s: %w: %w", path, ErrCorrupt, err)
	}
	if p.Puzzles == nil {
		p.Puzzles = map[string]Record{}
	}
	return p, nil
}

// Save writes progress atomically (temp file + rename).
func (p *Progress) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Solved reports whether the puzzle was ever completed.
func (p *Progress) Solved(slug string) bool { return p.Puzzles[slug].Solved }

// Best returns the best solve time in seconds, if any.
func (p *Progress) Best(slug string) (int, bool) {
	r := p.Puzzles[slug]
	return r.BestSeconds, r.Solved && r.BestSeconds > 0
}

// MarkSolved records a completion and drops the saved partial board.
func (p *Progress) MarkSolved(slug string, elapsed time.Duration) {
	r := p.Puzzles[slug]
	secs := max(int(elapsed.Round(time.Second)/time.Second), 1)
	if !r.Solved || r.BestSeconds == 0 || secs < r.BestSeconds {
		r.BestSeconds = secs
	}
	r.Solved = true
	r.Board, r.ElapsedSeconds = nil, 0
	p.Puzzles[slug] = r
}

// SaveBoard remembers an unfinished board and the time spent on it. An empty
// board is not worth saving and removes any earlier one.
func (p *Progress) SaveBoard(slug string, b nonogram.Board, elapsed time.Duration) {
	r := p.Puzzles[slug]
	if b.String() == nonogram.NewBoard(b.Height(), b.Width()).String() {
		r.Board, r.ElapsedSeconds = nil, 0
	} else {
		r.Board = EncodeBoard(b)
		r.ElapsedSeconds = int(elapsed / time.Second)
	}
	if !r.Solved && r.BestSeconds == 0 && len(r.Board) == 0 && r.ElapsedSeconds == 0 {
		delete(p.Puzzles, slug)
		return
	}
	p.Puzzles[slug] = r
}

// SavedBoard returns the remembered board if it still fits the given size.
func (p *Progress) SavedBoard(slug string, height, width int) (nonogram.Board, time.Duration, bool) {
	r, ok := p.Puzzles[slug]
	if !ok || len(r.Board) == 0 {
		return nil, 0, false
	}
	b, err := DecodeBoard(r.Board, height, width)
	if err != nil {
		return nil, 0, false
	}
	return b, time.Duration(r.ElapsedSeconds) * time.Second, true
}

// EncodeBoard writes a board as rows of '.', '#' and 'x'.
func EncodeBoard(b nonogram.Board) []string {
	rows := make([]string, len(b))
	for r, row := range b {
		buf := make([]byte, len(row))
		for c, cell := range row {
			buf[c] = cell.String()[0]
		}
		rows[r] = string(buf)
	}
	return rows
}

// DecodeBoard is the inverse of EncodeBoard and validates the shape.
func DecodeBoard(rows []string, height, width int) (nonogram.Board, error) {
	if len(rows) != height {
		return nil, fmt.Errorf("saved board has %d rows, expected %d", len(rows), height)
	}
	b := nonogram.NewBoard(height, width)
	for r, row := range rows {
		if len(row) != width {
			return nil, fmt.Errorf("saved row %d has length %d, expected %d", r+1, len(row), width)
		}
		for c := range row {
			switch row[c] {
			case '.':
			case '#':
				b[r][c] = nonogram.Filled
			case 'x':
				b[r][c] = nonogram.Empty
			default:
				return nil, fmt.Errorf("saved board has invalid character %q", row[c])
			}
		}
	}
	return b, nil
}

// Restore replaces the board with a saved one and clears the undo history.
func (g *Game) Restore(b nonogram.Board) error {
	if b.Height() != g.Height() || b.Width() != g.Width() {
		return fmt.Errorf("board is %dx%d, puzzle is %dx%d", b.Width(), b.Height(), g.Width(), g.Height())
	}
	g.board = b.Clone()
	g.undo, g.redo = nil, nil
	return nil
}
