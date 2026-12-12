// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout

import (
	"math/bits"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/cells"
)

// Draw renders p, the placement of m, as text: p.Height rows of p.Width
// columns joined by "\n", without a final newline.
//
// Every character position is decided by p, so nothing is merged: group
// frames, then boxes, then edge cells, then text, each writing only the
// positions p gives it (DESIGN.md §4). A one-sided Segment is the end of a
// line on a box border and turns the border into a junction. Positions
// outside the canvas are skipped; the checker reports them.
func Draw(m graphmodel.Model, p graphmodel.Placed, ascii bool) string {
	c := newCanvas(p.Width, p.Height)
	for _, g := range p.Groups {
		c.frame(g.Rect, ascii)
	}
	for _, b := range p.Nodes {
		c.frame(b.Rect, ascii)
	}

	// A crossing or a joint is drawn from what every edge puts there.
	type share struct {
		horizontal, vertical graphmodel.Stroke
		sides                graphmodel.Sides
		edges, thick         int
	}
	shared := map[[2]int]*share{} // lookup only
	get := func(c graphmodel.EdgeCell) *share {
		k := [2]int{c.X, c.Y}
		if shared[k] == nil {
			shared[k] = &share{}
		}
		return shared[k]
	}
	for i, ec := range p.Edges {
		stroke := m.Edges[i].Stroke
		for _, cell := range ec.Cells {
			switch cell.Kind {
			case graphmodel.Crossing:
				if cell.Sides == east|west {
					get(cell).horizontal = stroke
				} else {
					get(cell).vertical = stroke
				}
			case graphmodel.Joint:
				sh := get(cell)
				sh.sides |= cell.Sides
				sh.edges++
				if stroke == graphmodel.Thick {
					sh.thick++
				}
			}
		}
	}

	for i, ec := range p.Edges {
		edge := m.Edges[i]
		for j, cell := range ec.Cells {
			var glyph string
			switch cell.Kind {
			case graphmodel.Segment, graphmodel.Corner:
				if bits.OnesCount8(uint8(cell.Sides)) == 1 {
					glyph = portGlyph(cell.Sides, edge.Stroke, ascii)
				} else {
					glyph = lineGlyph(cell.Sides, edge.Stroke, ascii)
				}
			case graphmodel.Crossing:
				sh := shared[[2]int{cell.X, cell.Y}]
				glyph = crossingGlyph(sh.horizontal, sh.vertical, ascii)
			case graphmodel.Joint:
				sh := shared[[2]int{cell.X, cell.Y}]
				stroke := graphmodel.Solid
				if sh.thick == sh.edges {
					stroke = graphmodel.Thick
				}
				glyph = lineGlyph(sh.sides, stroke, ascii)
			case graphmodel.Arrowhead:
				head := edge.Head
				if j == 0 {
					head = edge.Tail
				}
				glyph = headGlyph(head, cell.Sides, ascii)
			default: // UnderLabel: the label text is drawn there
				continue
			}
			c.set(cell.X, cell.Y, glyph)
		}
	}

	for _, b := range p.Nodes {
		for _, t := range b.Lines {
			c.text(t)
		}
	}
	for _, ec := range p.Edges {
		for _, t := range ec.Label {
			c.text(t)
		}
	}
	for _, g := range p.Groups {
		if g.Label.Text != "" { // a blank either side of the label on the border
			c.set(g.Label.X-1, g.Label.Y, " ")
			c.set(g.Label.X+cells.Width(g.Label.Text), g.Label.Y, " ")
		}
		c.text(g.Label)
	}
	return c.String()
}

// canvas holds one string per character position, row-major. The position
// after a two-column cluster holds "".
type canvas struct {
	width, height int
	rows          [][]string
}

func newCanvas(width, height int) *canvas {
	c := &canvas{width: width, height: height, rows: make([][]string, max(height, 0))}
	for y := range c.rows {
		c.rows[y] = make([]string, max(width, 0))
		for x := range c.rows[y] {
			c.rows[y][x] = " "
		}
	}
	return c
}

func (c *canvas) inside(x, y int) bool {
	return x >= 0 && y >= 0 && x < c.width && y < c.height
}

func (c *canvas) set(x, y int, s string) {
	if c.inside(x, y) {
		c.rows[y][x] = s
	}
}

// frame draws the border of r.
func (c *canvas) frame(r graphmodel.Rect, ascii bool) {
	if r.W < 2 || r.H < 2 {
		return
	}
	right, bottom := r.X+r.W-1, r.Y+r.H-1
	for x := r.X + 1; x < right; x++ {
		c.set(x, r.Y, frameGlyph(east|west, ascii))
		c.set(x, bottom, frameGlyph(east|west, ascii))
	}
	for y := r.Y + 1; y < bottom; y++ {
		c.set(r.X, y, frameGlyph(north|south, ascii))
		c.set(right, y, frameGlyph(north|south, ascii))
	}
	c.set(r.X, r.Y, frameGlyph(south|east, ascii))
	c.set(right, r.Y, frameGlyph(south|west, ascii))
	c.set(r.X, bottom, frameGlyph(north|east, ascii))
	c.set(right, bottom, frameGlyph(north|west, ascii))
}

// text writes t cluster by cluster; a zero-width cluster joins the
// position before it.
func (c *canvas) text(t graphmodel.TextAt) {
	x, last := t.X, t.X
	for _, cell := range cells.Split(t.Text) {
		if cell.Width == 0 {
			if c.inside(last, t.Y) {
				c.rows[t.Y][last] += cell.Text
			}
			continue
		}
		c.set(x, t.Y, cell.Text)
		for k := 1; k < cell.Width; k++ {
			c.set(x+k, t.Y, "")
		}
		last = x
		x += cell.Width
	}
}

func (c *canvas) String() string {
	var b strings.Builder
	for y, row := range c.rows {
		if y > 0 {
			b.WriteByte('\n')
		}
		for _, s := range row {
			b.WriteString(s)
		}
	}
	return b.String()
}
