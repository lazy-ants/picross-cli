package ui

import "bufio"

// Key is a decoded key press.
type Key int

// The keys the game reacts to.
const (
	KeyNone Key = iota
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyFill   // space, z
	KeyMark   // x
	KeyClear  // c, backspace, delete
	KeyUndo   // u
	KeyRedo   // y, ctrl-r
	KeyHint   // h
	KeyErrors // e
	KeyAnchor // v
	KeyReset  // R
	KeyEnter
	KeyEsc
	KeyMenu // q
	KeyQuit // ctrl-c
)

// ReadKey blocks until one key press is available and decodes it. Unknown
// input yields KeyNone. A lone ESC is only recognised when no further bytes
// are already buffered, which is how terminals deliver the plain Escape key.
func ReadKey(r *bufio.Reader) (Key, error) {
	b, err := r.ReadByte()
	if err != nil {
		return KeyNone, err
	}
	switch b {
	case 0x1b:
		return readEscape(r), nil
	case ' ', 'z', 'Z':
		return KeyFill, nil
	case 'x', 'X':
		return KeyMark, nil
	case 'c', 'C', 0x7f, 0x08:
		return KeyClear, nil
	case 'u', 'U':
		return KeyUndo, nil
	case 'y', 'Y', 0x12:
		return KeyRedo, nil
	case 'h', 'H':
		return KeyHint, nil
	case 'e', 'E':
		return KeyErrors, nil
	case 'v', 'V':
		return KeyAnchor, nil
	case 'R':
		return KeyReset, nil
	case 'w', 'W':
		return KeyUp, nil
	case 's', 'S':
		return KeyDown, nil
	case 'a', 'A':
		return KeyLeft, nil
	case 'd', 'D':
		return KeyRight, nil
	case '\r', '\n':
		return KeyEnter, nil
	case 'q', 'Q':
		return KeyMenu, nil
	case 0x03:
		return KeyQuit, nil
	}
	return KeyNone, nil
}

// readEscape decodes what follows an ESC byte: CSI/SS3 arrow keys and Delete.
func readEscape(r *bufio.Reader) Key {
	if r.Buffered() == 0 {
		return KeyEsc
	}
	intro, _ := r.ReadByte()
	if intro != '[' && intro != 'O' {
		return KeyNone // Alt+key combination: ignore
	}
	var params []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return KeyNone
		}
		if b >= 0x40 && b <= 0x7e { // final byte
			switch b {
			case 'A':
				return KeyUp
			case 'B':
				return KeyDown
			case 'C':
				return KeyRight
			case 'D':
				return KeyLeft
			case '~':
				if string(params) == "3" {
					return KeyClear
				}
			}
			return KeyNone
		}
		params = append(params, b)
	}
}
