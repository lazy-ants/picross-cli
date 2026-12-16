package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

func TestProgressSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "progress.json")
	p := NewProgress()
	p.MarkSolved("heart", 95*time.Second)
	b := nonogram.NewBoard(2, 2)
	b[0][1] = nonogram.Filled
	b[1][0] = nonogram.Empty
	p.SaveBoard("house", b, 42*time.Second)
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Solved("heart") || got.Solved("house") {
		t.Fatal("solved flags lost")
	}
	if secs, ok := got.Best("heart"); !ok || secs != 95 {
		t.Fatalf("Best = %d, %v", secs, ok)
	}
	board, elapsed, ok := got.SavedBoard("house", 2, 2)
	if !ok || elapsed != 42*time.Second || !board.Equal(b) {
		t.Fatalf("saved board lost: ok=%v elapsed=%v\n%s", ok, elapsed, board)
	}
	if _, err := os.Stat(path + ".tmp"); err == nil {
		t.Fatal("temporary file was left behind")
	}
}

func TestLoadMissingFileIsEmptyProgress(t *testing.T) {
	p, err := Load(filepath.Join(t.TempDir(), "absent.json"))
	if err != nil || p == nil || len(p.Puzzles) != 0 {
		t.Fatalf("Load = %v, %v", p, err)
	}
}

func TestLoadCorruptFileReturnsErrorAndEmptyProgress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.json")
	os.WriteFile(path, []byte("{not json"), 0o600)
	p, err := Load(path)
	if err == nil || p == nil || p.Puzzles == nil {
		t.Fatalf("Load = %v, %v", p, err)
	}
}

func TestMarkSolvedKeepsBestTimeAndDropsBoard(t *testing.T) {
	p := NewProgress()
	b := nonogram.NewBoard(1, 1)
	b[0][0] = nonogram.Filled
	p.SaveBoard("dot", b, time.Second)
	p.MarkSolved("dot", 50*time.Second)
	p.MarkSolved("dot", 80*time.Second) // slower: best stays
	if secs, _ := p.Best("dot"); secs != 50 {
		t.Fatalf("best = %d", secs)
	}
	p.MarkSolved("dot", 20*time.Second)
	if secs, _ := p.Best("dot"); secs != 20 {
		t.Fatalf("best = %d, want 20", secs)
	}
	if _, _, ok := p.SavedBoard("dot", 1, 1); ok {
		t.Fatal("a solved puzzle must not keep its partial board")
	}
	p.MarkSolved("fast", 100*time.Millisecond)
	if secs, ok := p.Best("fast"); !ok || secs != 1 {
		t.Fatalf("sub-second solve should count as 1s, got %d, %v", secs, ok)
	}
}

func TestSaveEmptyBoardRemovesEntry(t *testing.T) {
	p := NewProgress()
	b := nonogram.NewBoard(2, 2)
	b[0][0] = nonogram.Filled
	p.SaveBoard("x", b, time.Second)
	p.SaveBoard("x", nonogram.NewBoard(2, 2), 0)
	if _, ok := p.Puzzles["x"]; ok {
		t.Fatal("an empty board should not be stored")
	}
}

func TestDecodeBoardValidation(t *testing.T) {
	tests := []struct {
		name string
		rows []string
		want string
	}{
		{"wrong height", []string{"..", ".."}, "rows"},
		{"wrong width", []string{"...", "..."}, "length"},
		{"bad character", []string{"..", ".?"}, "invalid character"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := 3
			if tc.name != "wrong height" {
				h = 2
			}
			_, err := DecodeBoard(tc.rows, h, 2)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
	p := NewProgress()
	p.Puzzles["x"] = Record{Board: []string{"##"}}
	if _, _, ok := p.SavedBoard("x", 2, 2); ok {
		t.Fatal("a saved board of the wrong shape must be ignored")
	}
}

func TestRestore(t *testing.T) {
	g := newHeart(t)
	g.Set(0, 0, nonogram.Filled)
	b := nonogram.NewBoard(5, 5)
	b[2][2] = nonogram.Empty
	if err := g.Restore(b); err != nil {
		t.Fatal(err)
	}
	if g.At(2, 2) != nonogram.Empty || g.At(0, 0) != nonogram.Unknown || g.CanUndo() {
		t.Fatal("Restore must replace the board and clear history")
	}
	if err := g.Restore(nonogram.NewBoard(2, 2)); err == nil {
		t.Fatal("Restore must reject a board of the wrong size")
	}
}

func TestDefaultPathHonoursEnv(t *testing.T) {
	t.Setenv(EnvProgressFile, "/tmp/custom.json")
	if got, err := DefaultPath(); err != nil || got != "/tmp/custom.json" {
		t.Fatalf("DefaultPath = %q, %v", got, err)
	}
}
