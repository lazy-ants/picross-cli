# picross-cli

[![ci](https://github.com/lazy-ants/picross-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/lazy-ants/picross-cli/actions/workflows/ci.yml)

Nonograms (a.k.a. Picross) in your terminal. Fill the grid using only the numbers
on the edges and a hidden picture appears. No graphics, no dependencies, one static binary.

<p align="center">
  <img src="docs/demo.gif" alt="Solving the Ghost puzzle cell by cell until the picture appears" width="85%">
</p>

<p align="center"><em>Demo: replaying the stored solution of the Ghost puzzle.</em></p>

<p align="center">
  <img src="docs/screenshot-playing.svg" alt="Solving the Sailboat puzzle with the crosshair cursor" width="48%">
  <img src="docs/screenshot-solved.svg" alt="The finished picture and the personal best banner" width="48%">
</p>

```
Coffee  7x5  1:34

           1  1  1      1   
        4  1  1  1  4   1  3
    5  ██ ██ ██ ██ ██   ×  ×
  1 3  ██  ×  ×  × ██  ██ ██
1 1 1  ██  ×  ×  × ██   × ██
  1 3   ·  ·[ ·  ·  ·   ·  ·
    3   ·  ·  ·  ·  ·   ·  ·

filled 12/19   row 4, column 3
```

The game fits a standard 80x24 terminal.

## Rules

- Each number is a run of consecutive filled squares in that row or column.
- Several numbers mean several runs, in that order, separated by at least one empty square.
- `0` means the line is empty.
- Every bundled puzzle has **exactly one** solution, proven by the solver in the test suite,
  so you never need to guess. A single row or column always proves the next square, except in
  Crown: there some steps combine several lines, and a hint reveals the square instead of explaining it.

## Install

```sh
go install github.com/lazy-ants/picross-cli/cmd/picross@latest
```

or from a checkout:

```sh
make build        # writes bin/picross
make run
```

Requires Go 1.22+ and a Unix-like terminal (`stty` is used for raw input).

## Play

```sh
picross              # menu with all puzzles
picross -puzzle 7    # jump straight into puzzle 7
picross -file my.txt # play your own puzzle
picross -list        # list puzzles, marking the ones you solved
picross -solve 7     # print the solution (spoilers!)
```

| Key | Action |
| --- | --- |
| arrows / `WASD` | move the cursor |
| `space` / `z` | fill a square (again to clear it) |
| `x` | mark a square as empty |
| `c` / `backspace` | clear a square |
| `v` | start a span; move along a row or column and press fill, mark or clear to paint the whole stretch as one undo step |
| `h` | hint: fixes a wrong mark, otherwise explains and fills a square that logic proves |
| `e` | highlight wrong marks |
| `u` / `y` | undo / redo |
| `R` (twice) | clear the board |
| `q` / `esc` | back to the menu, `ctrl-c` quits |

Letter keys also work on the Russian and Ukrainian layouts, by their position on the keyboard.

The row and column under the cursor are highlighted, and a clue turns dim once its line
matches. Progress, unfinished boards and best times are saved to
`<user config dir>/picross-cli/progress.json` (override with `-progress-file` or `PICROSS_PROGRESS`).
A damaged progress file is kept as `progress.json.corrupt` instead of being overwritten,
and the game does not start when the file exists but cannot be read.
Colours follow [`NO_COLOR`](https://no-color.org) and can be switched off with `-no-color`.

## Adding puzzles

Puzzles are plain text files in `internal/puzzles/data`. See [CONTRIBUTING.md](CONTRIBUTING.md);
`picross -check my-puzzle.txt` proves that your puzzle has a unique solution and tells
whether single rows and columns are enough to solve it, and
`picross -file my-puzzle.txt` plays it without rebuilding. Ambiguous puzzles are refused. Progress is
saved by the puzzle's clues, so renaming the file keeps it.

## Layout

| Package | Role |
| --- | --- |
| `internal/nonogram` | clues, line solver, constraint propagation, backtracking, uniqueness proof, puzzle format |
| `internal/game` | board state, undo/redo, hints, mistakes, timer, saved progress |
| `internal/ui` | raw terminal, key decoding, rendering, session loop, menu |
| `internal/puzzles` | embedded puzzle pack |
| `cmd/picross` | command line |

## Development

```sh
make check    # gofmt, go vet, go test -race
```

## License

MIT © Lazy Ants
