package ui

import (
	"bufio"
	"unicode"
)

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

// cyrillic maps the letters of the Russian and Ukrainian layouts to the Latin
// letter on the same physical key, so that the game works without switching.
var cyrillic = map[rune]rune{
	'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'н': 'y', 'г': 'u',
	'ф': 'a', 'ы': 's', 'і': 's', 'в': 'd', 'р': 'h',
	'я': 'z', 'ч': 'x', 'с': 'c', 'м': 'v',
}

// latinKey returns the Latin letter of a Cyrillic key, in the same case, and
// every other character as it is.
func latinKey(r rune) rune {
	l, ok := cyrillic[unicode.ToLower(r)]
	switch {
	case !ok:
		return r
	case unicode.IsUpper(r):
		return unicode.ToUpper(l)
	}
	return l
}

// ReadKey blocks until one key press is available and decodes it. Unknown
// input yields KeyNone. A lone ESC is only recognised when no further bytes
// are already buffered, which is how terminals deliver the plain Escape key.
func ReadKey(r *bufio.Reader) (Key, error) {
	ch, _, err := r.ReadRune()
	if err != nil {
		return KeyNone, err
	}
	switch latinKey(ch) {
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
