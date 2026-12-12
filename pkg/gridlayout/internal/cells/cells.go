// SPDX-License-Identifier: GPL-2.0-or-later

// Package cells splits text into terminal cells the way the layout measures
// it: one entry per grapheme-like cluster, with its display width from
// go-runewidth. Zero-width runes (combining marks, variation selectors)
// join the cluster before them, and a zero-width joiner joins the next rune
// too, which is the rule of pkg/graph's textCells.
package cells

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

// Cell is one cluster and the number of columns it takes.
type Cell struct {
	Text  string
	Width int
}

// Split returns the clusters of text in order. A cluster's width is
// runewidth.StringWidth of its text, as in pkg/graph; a leading zero-width
// cluster has Width 0.
func Split(text string) []Cell {
	var out []Cell
	var cluster strings.Builder
	width := 0 // width of the cluster's first visible rune
	joinNext := false
	flush := func() {
		if cluster.Len() > 0 {
			text := cluster.String()
			out = append(out, Cell{Text: text, Width: runewidth.StringWidth(text)})
			cluster.Reset()
			width = 0
		}
	}
	for _, r := range text {
		w := runewidth.RuneWidth(r)
		if cluster.Len() > 0 && w > 0 && width > 0 && !joinNext {
			flush()
		}
		cluster.WriteRune(r)
		if w > 0 && width == 0 {
			width = w
		}
		if r == '‍' {
			joinNext = true
		} else if w > 0 {
			joinNext = false
		}
	}
	flush()
	return out
}

// Width is the display width of text: the sum of its cells.
func Width(text string) int {
	w := 0
	for _, c := range Split(text) {
		w += c.Width
	}
	return w
}
