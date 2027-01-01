// Command picross is a terminal nonogram game.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
	"github.com/lazy-ants/picross-cli/internal/ui"
)

const usage = `picross - nonograms in your terminal

Usage:
  picross                 pick a puzzle from the menu
  picross -puzzle N       play puzzle N (see -list)
  picross -file FILE      play your own puzzle file
  picross -list           list the bundled puzzles
  picross -solve N        print the solution of puzzle N
  picross -check FILE     validate a puzzle file and prove its solution is unique

Flags:
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run is main without process-level side effects; it returns the exit code.
func run(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("picross", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}
	var (
		list     = fs.Bool("list", false, "list the bundled puzzles and exit")
		puzzle   = fs.Int("puzzle", 0, "start directly on puzzle `N`")
		solve    = fs.Int("solve", 0, "print the solution of puzzle `N` and exit")
		check    = fs.String("check", "", "validate puzzle `file` and exit")
		file     = fs.String("file", "", "play the puzzle in `file`")
		noColor  = fs.Bool("no-color", false, "disable colours")
		progress = fs.String("progress-file", "", "progress `path` (default: $PICROSS_PROGRESS or the user config dir)")
	)
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "picross: unexpected argument %q\n", fs.Arg(0))
		return 2
	}

	if *file != "" && (*puzzle != 0 || *solve != 0 || *list || *check != "") {
		fmt.Fprintln(stderr, "picross: -file cannot be combined with -puzzle, -solve, -list or -check")
		return 2
	}
	if *check != "" {
		return runCheck(*check, stdout, stderr)
	}

	entries, err := puzzles.Load()
	if err != nil {
		fmt.Fprintf(stderr, "picross: %v\n", err)
		return 1
	}
	st := ui.Style{On: !*noColor && ui.ColorEnabled(os.Getenv, ui.IsTerminal(os.Stdout))}

	switch {
	case *list:
		return runList(entries, *progress, stdout, stderr)
	case *solve != 0:
		return runSolve(entries, *solve, st, stdout, stderr)
	}

	start := -1
	if *file != "" {
		entry, err := loadFile(*file)
		if err != nil {
			fmt.Fprintf(stderr, "picross: %v\n", err)
			return 2
		}
		entries, start = []puzzles.Entry{entry}, 0
	}
	if *puzzle != 0 {
		idx, ok := indexOf(entries, *puzzle)
		if !ok {
			fmt.Fprintf(stderr, "picross: no puzzle %d (valid: 1-%d)\n", *puzzle, len(entries))
			return 2
		}
		start = idx
	}
	if !ui.IsTerminal(stdin) {
		fmt.Fprintln(stderr, "picross: the game needs an interactive terminal (try -list or -solve N instead)")
		return 2
	}
	path, err := progressPath(*progress)
	if err != nil {
		fmt.Fprintf(stderr, "picross: %v\n", err)
		return 1
	}
	prog, ok := loadForPlay(path, stderr)
	if !ok {
		return 1
	}
	opt := ui.Options{Entries: entries, Progress: prog, ProgressPath: path, Start: start, Style: st}
	if err := ui.Run(stdin, stdout, opt); err != nil {
		fmt.Fprintf(stderr, "picross: %v\n", err)
		return 1
	}
	return 0
}

// loadForPlay loads the progress of a session that will save it again. A damaged
// file is moved aside first; if that fails the game does not start, because
// saving would destroy it. The same goes for a file that cannot be read.
func loadForPlay(path string, stderr io.Writer) (*game.Progress, bool) {
	prog, err := game.Load(path)
	switch {
	case err == nil:
	case errors.Is(err, game.ErrCorrupt):
		backup, moveErr := game.SetAside(path)
		if moveErr != nil {
			fmt.Fprintf(stderr, "picross: %v\npicross: cannot move it aside: %v\n", err, moveErr)
			return nil, false
		}
		fmt.Fprintf(stderr, "picross: %v\npicross: kept it as %s, starting with empty progress\n", err, backup)
	default:
		fmt.Fprintf(stderr, "picross: cannot read the saved progress: %v\npicross: playing would replace it; fix the file or choose another with -progress-file\n", err)
		return nil, false
	}
	return prog, true
}

// progressPath resolves where progress lives: the flag wins, then the default.
func progressPath(flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}
	return game.DefaultPath()
}

func indexOf(entries []puzzles.Entry, id int) (int, bool) {
	for i, e := range entries {
		if e.ID == id {
			return i, true
		}
	}
	return 0, false
}

func runList(entries []puzzles.Entry, flagPath string, stdout, stderr io.Writer) int {
	path, err := progressPath(flagPath)
	if err != nil {
		fmt.Fprintf(stderr, "picross: %v\n", err)
		return 1
	}
	prog, err := game.Load(path)
	if err != nil {
		fmt.Fprintf(stderr, "picross: %v (ignoring saved progress)\n", err)
	}
	var b strings.Builder
	for _, e := range entries {
		mark := " "
		if prog.Solved(e.Slug) {
			mark = "✓"
		}
		fmt.Fprintf(&b, "%02d %s %-10s %2dx%-2d  %s\n", e.ID, mark, e.Title, e.Width(), e.Height(), e.Slug)
	}
	fmt.Fprint(stdout, b.String())
	return 0
}

func runSolve(entries []puzzles.Entry, id int, st ui.Style, stdout, stderr io.Writer) int {
	idx, ok := indexOf(entries, id)
	if !ok {
		fmt.Fprintf(stderr, "picross: no puzzle %d (valid: 1-%d)\n", id, len(entries))
		return 2
	}
	e := entries[idx]
	fmt.Fprintf(stdout, "%s (%dx%d)\n\n%s", e.Title, e.Width(), e.Height(), ui.Picture(e.Puzzle, st))
	return 0
}
