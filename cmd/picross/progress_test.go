package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestDamagedProgressSurvivesTheNextSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	for n, want := range []string{path + ".corrupt", path + ".corrupt.1"} {
		content := strings.Repeat("{", n+1)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		var errOut bytes.Buffer
		prog, ok := loadForPlay(path, &errOut)
		if !ok || len(prog.Puzzles) != 0 || !strings.Contains(errOut.String(), want) {
			t.Fatalf("ok=%v stderr=%q", ok, errOut.String())
		}
		if err := prog.Save(path); err != nil {
			t.Fatal(err)
		}
		if got := read(t, want); got != content {
			t.Fatalf("backup = %q, want %q", got, content)
		}
	}
	if read(t, path+".corrupt") != "{" {
		t.Fatal("the first backup was overwritten")
	}
}

func TestGoodAndMissingProgressAreLeftAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	var errOut bytes.Buffer
	for i := 0; i < 2; i++ {
		prog, ok := loadForPlay(path, &errOut)
		if !ok || errOut.Len() != 0 {
			t.Fatalf("ok=%v stderr=%q", ok, errOut.String())
		}
		if err := prog.Save(path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(path + ".corrupt"); !os.IsNotExist(err) {
		t.Fatalf("unexpected backup: %v", err)
	}
}
