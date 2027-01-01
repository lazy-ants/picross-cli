# Changelog

## 0.4.0

### Added
- Letter keys work on the Russian and Ukrainian keyboard layouts. They did nothing there, `q` included.

### Fixed
- A progress file that exists but cannot be read, for example because it belongs to another user, is no longer
  replaced with empty progress. The game says so and does not start.

## 0.3.0

### Added
- `-check` tells whether a puzzle can be solved one row or column at a time.

### Fixed
- Closing the terminal window or ending the program with a signal no longer loses the unfinished board
  or leaves the terminal in raw mode.
- Everything fits a standard 80x24 terminal. On Rocket, Sword and in the menu with a solved puzzle
  selected the top of the screen, with the column clues, was scrolled away. The picture is now shown
  beside the menu, spacer lines are dropped when rows are short, and a terminal that is still too small
  gets a message with the size it needs.
- The README claimed that single lines are always enough; Crown needs more.

## 0.2.0

### Added
- Play your own puzzle file with `-file`.

### Fixed
- A damaged progress file is kept as it is instead of being overwritten.
- Puzzle files that start with a UTF-8 byte order mark are accepted.
- Puzzle files with lone CR line endings and capitalised colour names are accepted.

### Tests
- Undo and redo of a span that clears cells are covered.

## 0.1.0

First release.
