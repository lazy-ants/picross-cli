package ui

import (
	"bufio"
	"io"
	"slices"
	"strings"
	"testing"
)

func decode(t *testing.T, input string) Key {
	t.Helper()
	k, err := ReadKey(bufio.NewReader(strings.NewReader(input)))
	if err != nil {
		t.Fatalf("ReadKey(%q): %v", input, err)
	}
	return k
}

func TestReadKey(t *testing.T) {
	tests := []struct {
		in   string
		want Key
	}{
		{"\x1b[A", KeyUp}, {"\x1b[B", KeyDown}, {"\x1b[C", KeyRight}, {"\x1b[D", KeyLeft},
		{"\x1bOA", KeyUp}, {"\x1bOD", KeyLeft},
		{"w", KeyUp}, {"s", KeyDown}, {"a", KeyLeft}, {"d", KeyRight},
		{" ", KeyFill}, {"z", KeyFill}, {"x", KeyMark},
		{"c", KeyClear}, {"\x7f", KeyClear}, {"\x1b[3~", KeyClear},
		{"u", KeyUndo}, {"y", KeyRedo}, {"\x12", KeyRedo},
		{"h", KeyHint}, {"e", KeyErrors}, {"v", KeyAnchor}, {"R", KeyReset},
		{"\r", KeyEnter}, {"\n", KeyEnter},
		{"q", KeyMenu}, {"\x03", KeyQuit},
		{"\x1b", KeyEsc},
		{"\x1b[1;5C", KeyRight}, // modified arrow keys still move
		{"\x1b[2~", KeyNone},    // Insert is not bound
		{"\x1bq", KeyNone},      // Alt+q is ignored
		{"%", KeyNone},
	}
	for _, tc := range tests {
		if got := decode(t, tc.in); got != tc.want {
			t.Errorf("ReadKey(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestReadKeyConsumesOneKeyAtATime(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("\x1b[Ax"))
	k1, _ := ReadKey(r)
	k2, _ := ReadKey(r)
	if k1 != KeyUp || k2 != KeyMark {
		t.Fatalf("got %v then %v", k1, k2)
	}
}

func TestReadKeyEOF(t *testing.T) {
	if _, err := ReadKey(bufio.NewReader(strings.NewReader(""))); err != io.EOF {
		t.Fatalf("err = %v, want io.EOF", err)
	}
	// A truncated escape sequence must not hang or panic.
	if got := decode(t, "\x1b["); got != KeyNone {
		t.Fatalf("truncated sequence decoded as %v", got)
	}
}

// The same physical keys on a Cyrillic layout, next to what they are on a Latin one.
func TestReadKeyOnCyrillicLayouts(t *testing.T) {
	latin := []rune("zxcuyhevwasdqZXCUYHEVWASDQR")
	for _, layout := range []struct{ name, keys string }{
		{"Russian", "ячсгнруМцфывйЯЧСГНРУМЦФЫВЙК"},
		{"Ukrainian", "ячсгнруМцфівйЯЧСГНРУМЦФІВЙК"},
	} {
		for i, r := range []rune(layout.keys) {
			if got, want := decode(t, string(r)), decode(t, string(latin[i])); got != want {
				t.Errorf("%s %q = %v, want %v as for %q", layout.name, r, got, want, latin[i])
			}
		}
	}
	for _, in := range []string{"к", "ж", "é", "\xd1", "\xff"} {
		if got := decode(t, in); got != KeyNone {
			t.Errorf("ReadKey(%q) = %v, want none", in, got)
		}
	}
}

func TestReadKeyTakesAWholeCharacter(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("жч\xd1x"))
	var got []Key
	for {
		k, err := ReadKey(r)
		if err != nil {
			break
		}
		got = append(got, k)
	}
	if want := []Key{KeyNone, KeyMark, KeyNone, KeyMark}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
