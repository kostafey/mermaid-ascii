// SPDX-License-Identifier: GPL-2.0-or-later

package verify

import (
	"fmt"
	"math/bits"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/cells"
)

// expect is what one character position of the text may hold. The glyph
// sets take Unicode and ASCII alike; the checker does not need to know
// which the text was drawn in.
type expect struct {
	what  string // for messages
	exact string // a label cluster, if not ""
	set   string // otherwise one of these glyphs
	cont  bool   // the second column of a two-column label cluster
}

const continuation = "\x00"

var (
	frameSets = map[graphmodel.Sides]string{ // lookup only
		south | east: "┌+", south | west: "┐+", north | east: "└+", north | west: "┘+",
		east | west: "─-", north | south: "│|",
	}
	portSets = map[graphmodel.Sides]string{ // lookup only
		north: "┴─-", south: "┬─-", east: "├│|", west: "┤│|",
	}
	lineSets = map[graphmodel.Sides]string{ // lookup only
		east | west: "─┄━-.=", north | south: "│┆┃|:I",
		south | east: "┌┏+", south | west: "┐┓+", north | east: "└┗+", north | west: "┘┛+",
	}
	arrowSets = map[graphmodel.Sides]string{ // lookup only
		north: "▲^", east: "►>", south: "▼v", west: "◄<",
	}
)

const (
	crossingSet = "┼╋┿╂+"
	jointSet    = "├┤┬┴┼┣┫┳┻╋+"
)

// text parses the drawing back into character positions and compares each
// with what the placement puts there: frames, edge glyphs of the right
// kind, label text, and blanks everywhere else.
func (c *checker) text(text string) {
	want := c.expected()
	rows := strings.Split(text, "\n")
	if text == "" {
		rows = nil // an empty graph draws nothing
	}
	if len(rows) != c.p.Height {
		c.add(Text, "", "text has %d rows, the canvas %d", len(rows), c.p.Height)
	}
	reported := 0
	report := func(format string, args ...any) {
		if reported < maxTextProblems {
			c.add(Text, "", format, args...)
		} else if reported == maxTextProblems {
			c.add(Text, "", "more differences not listed")
		}
		reported++
	}
	for y := 0; y < min(len(rows), c.p.Height); y++ {
		got := parseRow(rows[y])
		if len(got) != c.p.Width {
			report("row %d is %d columns wide, the canvas %d", y, len(got), c.p.Width)
		}
		for x := 0; x < min(len(got), c.p.Width); x++ {
			if msg := match(got[x], want[y][x]); msg != "" {
				report("(%d,%d): %s", x, y, msg)
			}
		}
	}
}

// parseRow splits a row into positions; a two-column cluster is followed
// by a continuation position.
func parseRow(row string) []string {
	var out []string
	for _, cl := range cells.Split(row) {
		if cl.Width == 0 && len(out) > 0 {
			out[len(out)-1] += cl.Text
			continue
		}
		out = append(out, cl.Text)
		for k := 1; k < cl.Width; k++ {
			out = append(out, continuation)
		}
	}
	return out
}

func match(got string, w expect) string {
	switch {
	case w.cont:
		if got != continuation {
			return fmt.Sprintf("%q where the second column of %s should be", got, w.what)
		}
	case w.exact != "":
		if got != w.exact {
			return fmt.Sprintf("%q where %s has %q", got, w.what, w.exact)
		}
	case w.set != "":
		if len([]rune(got)) != 1 || !strings.Contains(w.set, got) {
			return fmt.Sprintf("%q where %s should be one of %q", got, w.what, w.set)
		}
	default:
		if got != " " {
			return fmt.Sprintf("%q where the placement has nothing", got)
		}
	}
	return ""
}

// expected builds the position-by-position expectation from the placement.
func (c *checker) expected() [][]expect {
	want := make([][]expect, c.p.Height)
	for y := range want {
		want[y] = make([]expect, c.p.Width)
	}
	put := func(x, y int, e expect) {
		if c.onCanvas(x, y) {
			want[y][x] = e
		}
	}
	frame := func(r graphmodel.Rect, what string) {
		if r.W < 2 || r.H < 2 {
			return
		}
		right, bottom := r.X+r.W-1, r.Y+r.H-1
		for x := r.X + 1; x < right; x++ {
			put(x, r.Y, expect{what: what, set: frameSets[east|west]})
			put(x, bottom, expect{what: what, set: frameSets[east|west]})
		}
		for y := r.Y + 1; y < bottom; y++ {
			put(r.X, y, expect{what: what, set: frameSets[north|south]})
			put(right, y, expect{what: what, set: frameSets[north|south]})
		}
		put(r.X, r.Y, expect{what: what, set: frameSets[south|east]})
		put(right, r.Y, expect{what: what, set: frameSets[south|west]})
		put(r.X, bottom, expect{what: what, set: frameSets[north|east]})
		put(right, bottom, expect{what: what, set: frameSets[north|west]})
	}
	label := func(t graphmodel.TextAt, what string) {
		x := t.X
		for _, cl := range cells.Split(t.Text) {
			if cl.Width == 0 {
				continue // joins the cluster before it, which parseRow does too
			}
			put(x, t.Y, expect{what: what, exact: cl.Text})
			for k := 1; k < cl.Width; k++ {
				put(x+k, t.Y, expect{what: what, cont: true})
			}
			x += cl.Width
		}
	}

	for gi, g := range c.p.Groups {
		frame(g.Rect, "the frame of group "+c.groupName(gi))
	}
	for i, b := range c.p.Nodes {
		frame(b.Rect, "the box of "+c.m.Nodes[i].ID)
	}
	for i, ec := range c.p.Edges {
		what, e := "edge "+c.edgeName(i), c.m.Edges[i]
		for k, cell := range ec.Cells {
			var set string
			switch cell.Kind {
			case graphmodel.Segment, graphmodel.Corner:
				if bits.OnesCount8(uint8(cell.Sides)) == 1 {
					set = portSets[cell.Sides]
				} else {
					set = lineSets[cell.Sides]
				}
			case graphmodel.Crossing:
				set = crossingSet
			case graphmodel.Joint:
				set = jointSet
			case graphmodel.Arrowhead:
				head := e.Head
				if k == 0 {
					head = e.Tail
				}
				switch head {
				case graphmodel.HeadCircle:
					set = "●o"
				case graphmodel.HeadCross:
					set = "✕x"
				default:
					set = arrowSets[cell.Sides]
				}
			default: // UnderLabel: the label's text is checked there
				continue
			}
			if set == "" {
				set = "\uffff" // malformed sides, reported by paths(); no glyph fits
			}
			put(cell.X, cell.Y, expect{what: what, set: set})
		}
	}
	for i, b := range c.p.Nodes {
		for _, t := range b.Lines {
			label(t, "the label of "+c.m.Nodes[i].ID)
		}
	}
	for i, ec := range c.p.Edges {
		for _, t := range ec.Label {
			label(t, "the label of edge "+c.edgeName(i))
		}
	}
	for gi, g := range c.p.Groups {
		if g.Label.Text != "" { // the blanks either side of it on the border
			put(g.Label.X-1, g.Label.Y, expect{})
			put(g.Label.X+cells.Width(g.Label.Text), g.Label.Y, expect{})
		}
		label(g.Label, "the label of group "+c.groupName(gi))
	}
	return want
}
