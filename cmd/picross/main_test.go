package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

func runCLI(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	// stdin is a regular file, i.e. not a terminal.
	in, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	var out, errb bytes.Buffer
	code = run(args, in, &out, &errb)
	return code, out.String(), errb.String()
}

func progressFlag(t *testing.T) string {
	return "-progress-file=" + filepath.Join(t.TempDir(), "p.json")
}

func TestListShowsEveryPuzzle(t *testing.T) {
	code, out, _ := runCLI(t, "-list", progressFlag(t))
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != len(puzzles.All()) {
		t.Fatalf("%d lines for %d puzzles:\n%s", len(lines), len(puzzles.All()), out)
	}
	if !strings.HasPrefix(lines[0], "01") || !strings.Contains(lines[0], "Heart") {
		t.Fatalf("first line = %q", lines[0])
	}
}

func TestListMarksSolvedPuzzles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.json")
	data := `{"version":1,"puzzles":{"heart":{"solved":true,"best_seconds":42}}}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	_, out, _ := runCLI(t, "-list", "-progress-file="+path)
	if !strings.Contains(strings.Split(out, "\n")[0], "✓") {
		t.Fatalf("solved puzzle not marked:\n%s", out)
	}
	if strings.Contains(strings.Split(out, "\n")[1], "✓") {
		t.Fatalf("unsolved puzzle marked:\n%s", out)
	}
}

func TestSolvePrintsPicture(t *testing.T) {
	code, out, _ := runCLI(t, "-solve", "1", "-no-color")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	p, _ := puzzles.ByID(1)
	if !strings.HasPrefix(out, "Heart (") || strings.Count(out, "██") != p.Grid.Filled() {
		t.Fatalf("unexpected output:\n%s", out)
	}
	if strings.Contains(out, "\x1b") {
		t.Fatal("-no-color output must not contain escapes")
	}
}

func TestUnknownPuzzleNumber(t *testing.T) {
	for _, args := range [][]string{{"-solve", "999"}, {"-puzzle", "999"}, {"-puzzle", "-3"}} {
		code, _, errOut := runCLI(t, args...)
		if code != 2 || !strings.Contains(errOut, "no puzzle") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errOut)
		}
	}
}

func TestInteractiveModeNeedsATerminal(t *testing.T) {
	code, _, errOut := runCLI(t, progressFlag(t))
	if code != 2 || !strings.Contains(errOut, "interactive terminal") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestBadFlagsAndArguments(t *testing.T) {
	if code, _, _ := runCLI(t, "-bogus"); code != 2 {
		t.Errorf("unknown flag: exit %d", code)
	}
	if code, _, errOut := runCLI(t, "extra"); code != 2 || !strings.Contains(errOut, "unexpected argument") {
		t.Errorf("stray argument: exit %d, %q", code, errOut)
	}
	if code, _, _ := runCLI(t, "-h"); code != 0 {
		t.Errorf("-h: exit %d", code)
	}
}
