// SPDX-License-Identifier: GPL-2.0-or-later

// Package sketch builds graphmodel.Placed values by hand, for tests of the
// drawing and the checker: boxes with centred labels, edges through their
// corner points.
package sketch

import (
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/cells"
)

// Box returns a box with its label lines centred, the way the layout
// centres them: the left half of any odd spare column and row.
func Box(x, y, w, h int, lines ...string) graphmodel.NodeBox {
	b := graphmodel.NodeBox{Rect: graphmodel.Rect{X: x, Y: y, W: w, H: h}}
	top := y + 1 + (h-2-len(lines))/2
	for k, line := range lines {
		lx := x + 1 + (w-2-cells.Width(line))/2
		b.Lines = append(b.Lines, graphmodel.TextAt{X: lx, Y: top + k, Text: line})
	}
	return b
}

// End is how an edge ends at a box.
type End uint8

const (
	Port End = iota // a one-sided segment on the box border
	Head            // an arrowhead just outside the border
)

// Edge returns the cells of a line through points, its start, its corners
// and its end, each two consecutive points on one row or column. The ends
// are drawn as start and end say; the cells between are segments and
// corners.
func Edge(start, end End, points ...[2]int) []graphmodel.EdgeCell {
	var out []graphmodel.EdgeCell
	add := func(x, y int) { out = append(out, graphmodel.EdgeCell{X: x, Y: y}) }
	add(points[0][0], points[0][1])
	for i := 1; i < len(points); i++ {
		x, y := points[i-1][0], points[i-1][1]
		tx, ty := points[i][0], points[i][1]
		for x != tx || y != ty {
			x += sign(tx - x)
			y += sign(ty - y)
			add(x, y)
		}
	}
	last := len(out) - 1
	for k := range out {
		var sides graphmodel.Sides
		if k > 0 {
			sides |= toward(out[k], out[k-1])
		}
		if k < last {
			sides |= toward(out[k], out[k+1])
		}
		out[k].Sides = sides
		out[k].Kind = graphmodel.Segment
		if sides != graphmodel.East|graphmodel.West && sides != graphmodel.North|graphmodel.South && k > 0 && k < last {
			out[k].Kind = graphmodel.Corner
		}
	}
	if start == Head {
		out[0].Kind, out[0].Sides = graphmodel.Arrowhead, opposite(out[0].Sides)
	}
	if end == Head {
		out[last].Kind, out[last].Sides = graphmodel.Arrowhead, opposite(out[last].Sides)
	}
	return out
}

// Mark sets the kind of the cell of cs at (x, y), and returns cs.
func Mark(cs []graphmodel.EdgeCell, kind graphmodel.CellKind, x, y int) []graphmodel.EdgeCell {
	for k := range cs {
		if cs[k].X == x && cs[k].Y == y {
			cs[k].Kind = kind
		}
	}
	return cs
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

func toward(a, b graphmodel.EdgeCell) graphmodel.Sides {
	switch {
	case b.Y < a.Y:
		return graphmodel.North
	case b.X > a.X:
		return graphmodel.East
	case b.Y > a.Y:
		return graphmodel.South
	default:
		return graphmodel.West
	}
}

func opposite(s graphmodel.Sides) graphmodel.Sides {
	return (s<<2 | s>>2) & (graphmodel.North | graphmodel.East | graphmodel.South | graphmodel.West)
}
