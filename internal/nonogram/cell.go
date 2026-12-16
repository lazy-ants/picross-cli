// Package nonogram contains the pure logic of nonogram (Picross) puzzles:
// clues, a line solver, a full solver and puzzle parsing. It has no I/O.
package nonogram

// Cell is the state of one square of a board.
type Cell uint8

const (
	// Unknown is a square the player has not decided yet.
	Unknown Cell = iota
	// Filled is a square that belongs to the picture.
	Filled
	// Empty is a square marked as not part of the picture.
	Empty
)

// String returns a one-character form: '.' unknown, '#' filled, 'x' empty.
func (c Cell) String() string {
	switch c {
	case Filled:
		return "#"
	case Empty:
		return "x"
	default:
		return "."
	}
}
