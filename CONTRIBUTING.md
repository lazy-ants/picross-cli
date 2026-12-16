# Contributing

Bug reports and new puzzles are welcome.

## Adding a puzzle

1. Draw it in a text file. `#` is a filled square, `.` an empty one:

   ```
   title: Heart
   author: Your Name
   color: red
   ---
   .#.#.
   #####
   #####
   .###.
   ..#..
   ```

   - `title` is required; `author` is shown on the victory screen; `color` is one of
     `red orange yellow green cyan blue purple magenta pink brown gray white`
     (default `white`).
   - The bitmap must be rectangular and not blank. Bundled puzzles are between 5 and 15
     squares per side (the pack tests enforce this).
2. Check it:

   ```sh
   picross -check my-puzzle.txt
   ```

   The solver tries every possibility. Exit code `0` means the clues have exactly one
   solution, `1` means more than one picture fits the clues (the output names the first square
   where another valid picture differs), and
   `2` means the file is invalid. **Only unique puzzles are accepted**: a player must always
   be able to finish by logic alone.
3. Save the file as `internal/puzzles/data/NN-slug.txt`, where `NN` is the next free
   two-digit number (ids are consecutive) and `slug` is the lowercase title.
4. Run `make check`. The puzzle pack tests re-prove uniqueness and verify ids, titles,
   slugs, authors and sizes.

Ambiguous? The usual cause is a 2x2 "checkerboard" of filled squares somewhere in the
picture. Add or remove one square nearby and check again.

## Code

- Standard library only; please do not add dependencies.
- `make check` (gofmt, `go vet`, `go test -race`) must pass.
- Behaviour changes come with tests. Game logic lives in `internal/game` and
  `internal/nonogram` and is tested without a terminal; the UI is tested through
  `Session`, `PlayLoop` and golden renderings.
- Keep commits focused, with a short imperative subject in the existing
  `type(scope): summary` style.
