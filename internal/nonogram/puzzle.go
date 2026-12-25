package nonogram

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Palette maps colour names usable in puzzle files to ANSI 256-colour codes.
var Palette = map[string]int{
	"red": 160, "orange": 208, "yellow": 220, "green": 34, "cyan": 37, "blue": 33,
	"purple": 98, "magenta": 170, "pink": 211, "brown": 130, "gray": 245, "white": 255,
}

// DefaultColor is used when a puzzle does not specify one.
const DefaultColor = "white"

// ColorNames lists the valid colour names, sorted.
func ColorNames() []string {
	names := make([]string, 0, len(Palette))
	for n := range Palette {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Puzzle is a nonogram: a picture plus the clues derived from it.
type Puzzle struct {
	Title     string
	Author    string
	Color     string // key of Palette, used when the finished picture is shown
	Grid      Grid   // the solution
	RowClues  [][]int
	ColClues  [][]int
	rawHeader map[string]string
}

// Parse reads the puzzle text format:
//
//	title: Heart
//	author: Lazy Ants
//	color: red
//	size: 5x5        (optional, WIDTHxHEIGHT, checked against the picture)
//	---
//	.#.#.
//	#####
//	...
//
// Lines in the header that start with '#' are comments. The picture uses
// '#' for filled and '.' for empty squares; clues are derived from it.
func Parse(text string) (*Puzzle, error) {
	text = strings.TrimPrefix(text, "\ufeff") // a UTF-8 byte order mark, as Windows editors write
	// A line ends with CRLF, LF or, in files saved by classic Mac editors, a lone CR.
	lines := strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text), "\n")
	sep := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "---" {
			sep = i
			break
		}
	}
	if sep < 0 {
		return nil, fmt.Errorf("missing '---' line between header and picture")
	}

	p := &Puzzle{Color: DefaultColor, rawHeader: map[string]string{}}
	for i, l := range lines[:sep] {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		key, val, ok := strings.Cut(l, ":")
		if !ok {
			return nil, fmt.Errorf("line %d: expected 'key: value', got %q", i+1, l)
		}
		key, val = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(val)
		switch key {
		case "title":
			p.Title = val
		case "author":
			p.Author = val
		case "color":
			val = strings.ToLower(val) // "Red" is as good as "red"
			if _, ok := Palette[val]; !ok {
				return nil, fmt.Errorf("line %d: unknown color %q (use one of %s)", i+1, val, strings.Join(ColorNames(), ", "))
			}
			p.Color = val
		case "size":
			p.rawHeader["size"] = val
		default:
			return nil, fmt.Errorf("line %d: unknown header key %q", i+1, key)
		}
	}
	if p.Title == "" {
		return nil, fmt.Errorf("missing 'title'")
	}

	var rows []string
	for _, l := range lines[sep+1:] {
		if l = strings.TrimSpace(l); l != "" {
			rows = append(rows, l)
		}
	}
	g, err := ParseGrid(rows)
	if err != nil {
		return nil, err
	}
	if size, ok := p.rawHeader["size"]; ok {
		w, h, err := parseSize(size)
		if err != nil {
			return nil, err
		}
		if w != g.Width() || h != g.Height() {
			return nil, fmt.Errorf("size says %dx%d but the picture is %dx%d", w, h, g.Width(), g.Height())
		}
	}
	p.Grid = g
	p.RowClues = g.RowClues()
	p.ColClues = g.ColClues()
	return p, nil
}

func parseSize(s string) (w, h int, err error) {
	ws, hs, ok := strings.Cut(strings.ToLower(s), "x")
	if ok {
		w, err = strconv.Atoi(strings.TrimSpace(ws))
		if err == nil {
			h, err = strconv.Atoi(strings.TrimSpace(hs))
		}
	}
	if !ok || err != nil || w < 1 || h < 1 {
		return 0, 0, fmt.Errorf("invalid size %q (expected WIDTHxHEIGHT)", s)
	}
	return w, h, nil
}

// Width is the number of columns.
func (p *Puzzle) Width() int { return p.Grid.Width() }

// Height is the number of rows.
func (p *Puzzle) Height() int { return p.Grid.Height() }
