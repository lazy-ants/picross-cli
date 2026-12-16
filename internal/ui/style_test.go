package ui

import "testing"

func TestPaintPlainStyleReturnsTextUnchanged(t *testing.T) {
	if got := (Style{}).Paint("x", Bold, FG(1)); got != "x" {
		t.Fatalf("plain Paint = %q", got)
	}
}

func TestPaintCombinesCodesInOneSequence(t *testing.T) {
	got := Style{On: true}.Paint("hi", Bold, FG(34), BG(236))
	want := "\x1b[1;38;5;34;48;5;236mhi\x1b[0m"
	if got != want {
		t.Fatalf("Paint = %q, want %q", got, want)
	}
}

func TestPaintSkipsEmptyInput(t *testing.T) {
	st := Style{On: true}
	if st.Paint("", Bold) != "" || st.Paint("x") != "x" {
		t.Fatal("empty text or no codes should produce no escape sequences")
	}
}

func TestBoldAndDim(t *testing.T) {
	st := Style{On: true}
	if st.Bold("a") != "\x1b[1ma\x1b[0m" || st.Dim("a") != "\x1b[2ma\x1b[0m" {
		t.Fatal("unexpected Bold/Dim output")
	}
	if (Style{}).Bold("a") != "a" {
		t.Fatal("plain Bold must not add escapes")
	}
}

func TestColorEnabled(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	tests := []struct {
		name string
		env  map[string]string
		tty  bool
		want bool
	}{
		{"terminal", map[string]string{"TERM": "xterm-256color"}, true, true},
		{"pipe", map[string]string{"TERM": "xterm"}, false, false},
		{"NO_COLOR set", map[string]string{"NO_COLOR": "1", "TERM": "xterm"}, true, false},
		{"NO_COLOR empty is ignored", map[string]string{"NO_COLOR": "", "TERM": "xterm"}, true, true},
		{"dumb terminal", map[string]string{"TERM": "dumb"}, true, false},
	}
	for _, tc := range tests {
		if got := ColorEnabled(env(tc.env), tc.tty); got != tc.want {
			t.Errorf("%s: ColorEnabled = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestStripANSI(t *testing.T) {
	st := Style{On: true}
	s := st.Paint("ab", Bold, FG(9)) + " " + st.Dim("cd")
	if got := StripANSI(s); got != "ab cd" {
		t.Fatalf("StripANSI = %q", got)
	}
}
