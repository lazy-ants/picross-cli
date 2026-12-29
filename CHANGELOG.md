# Changelog

## Unreleased

### Fixed
- Closing the terminal window or ending the program with a signal no longer loses the unfinished board
  or leaves the terminal in raw mode.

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
