// SPDX-License-Identifier: GPL-2.0-or-later

// Package verify checks a layout result against the properties of a
// correct drawing, listed below, independently of the layout that made
// it: Check takes the model, the placement and the drawn text and reports
// every property the three break. It is used by every layout test and by the CLI's --verify.
package verify

import (
	"fmt"
	"math/bits"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/cells"
)

// The properties, as Problem.Property.
const (
	Nodes  = "nodes"  // every node has a box; boxes do not overlap; label lines complete, inside
	Paths  = "paths"  // every edge runs from its source box border to its target, 4-connected, through no box
	Share  = "share"  // two edges share a position only as a crossing or a joint
	Labels = "labels" // every edge label is complete, on its own edge, and overlaps nothing
	Heads  = "heads"  // arrowheads at the ends the model says, pointing into the box
	Groups = "groups" // a group rectangle contains exactly its members
	Text   = "text"   // the drawn text agrees with the placement
)

// Problem is one broken property.
type Problem struct {
	Property string
	Subject  string // node ID, "From->To", group ID or label; "" for the whole drawing
	Message  string
}

func (p Problem) String() string {
	if p.Subject == "" {
		return p.Property + ": " + p.Message
	}
	return p.Property + ": " + p.Subject + ": " + p.Message
}

// maxTextProblems caps the text mismatches reported, which tend to come in
// runs.
const maxTextProblems = 10

const (
	north = graphmodel.North
	east  = graphmodel.East
	south = graphmodel.South
	west  = graphmodel.West
)

type pos struct{ x, y int }

// Check returns the properties that m, p and text break, in a fixed order:
// nodes, edges in model order, groups, then the text.
func Check(m graphmodel.Model, p graphmodel.Placed, text string) []Problem {
	c := &checker{m: m, p: p}
	if len(p.Nodes) != len(m.Nodes) || len(p.Edges) != len(m.Edges) || len(p.Groups) != len(m.Groups) {
		c.add(Nodes, "", "placement has %d nodes, %d edges, %d groups; model has %d, %d, %d",
			len(p.Nodes), len(p.Edges), len(p.Groups), len(m.Nodes), len(m.Edges), len(m.Groups))
		return c.problems
	}
	c.boxes()
	c.paths()
	c.share()
	c.labels()
	c.groups()
	c.text(text)
	return c.problems
}

type checker struct {
	m        graphmodel.Model
	p        graphmodel.Placed
	problems []Problem
	boxAt    map[pos]int // lookup only: node whose box (border or inside) covers a position
}

func (c *checker) add(property, subject, format string, args ...any) {
	c.problems = append(c.problems, Problem{Property: property, Subject: subject, Message: fmt.Sprintf(format, args...)})
}

func (c *checker) edgeName(i int) string {
	e := c.m.Edges[i]
	return c.m.Nodes[e.From].ID + "->" + c.m.Nodes[e.To].ID
}

func (c *checker) groupName(i int) string {
	g := c.m.Groups[i]
	if g.ID != "" {
		return g.ID
	}
	return strings.Join(g.Label, " ")
}

func (c *checker) onCanvas(x, y int) bool {
	return x >= 0 && y >= 0 && x < c.p.Width && y < c.p.Height
}

func rectOnCanvas(r graphmodel.Rect, width, height int) bool {
	return r.X >= 0 && r.Y >= 0 && r.X+r.W <= width && r.Y+r.H <= height
}

func contains(r graphmodel.Rect, x, y int) bool {
	return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

func intersect(a, b graphmodel.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// strictlyInside reports whether a lies in the inside of b, off its border.
func strictlyInside(a, b graphmodel.Rect) bool {
	return a.X > b.X && a.Y > b.Y && a.X+a.W < b.X+b.W && a.Y+a.H < b.Y+b.H
}

// borderSide is the side of r whose border holds (x, y): 0 off the border
// and at the corners.
func borderSide(r graphmodel.Rect, x, y int) graphmodel.Sides {
	if !contains(r, x, y) {
		return 0
	}
	right, bottom := r.X+r.W-1, r.Y+r.H-1
	onX := x == r.X || x == right
	onY := y == r.Y || y == bottom
	switch {
	case onX && onY:
		return 0
	case y == r.Y:
		return north
	case y == bottom:
		return south
	case x == r.X:
		return west
	case x == right:
		return east
	}
	return 0
}

// toward is the side of a that b lies on, 0 unless they are 4-neighbours.
func toward(a, b graphmodel.EdgeCell) graphmodel.Sides {
	switch {
	case b.X == a.X && b.Y == a.Y-1:
		return north
	case b.X == a.X+1 && b.Y == a.Y:
		return east
	case b.X == a.X && b.Y == a.Y+1:
		return south
	case b.X == a.X-1 && b.Y == a.Y:
		return west
	}
	return 0
}

func opposite(s graphmodel.Sides) graphmodel.Sides {
	return (s<<2 | s>>2) & (north | east | south | west)
}

func straight(s graphmodel.Sides) bool { return s == east|west || s == north|south }

func step(x, y int, s graphmodel.Sides) (int, int) {
	switch s {
	case north:
		return x, y - 1
	case east:
		return x + 1, y
	case south:
		return x, y + 1
	case west:
		return x - 1, y
	}
	return x, y
}

func (c *checker) boxes() {
	c.boxAt = map[pos]int{}
	for i, b := range c.p.Nodes {
		id, r := c.m.Nodes[i].ID, b.Rect
		if r.W < 3 || r.H < 3 {
			c.add(Nodes, id, "box %+v is smaller than 3x3", r)
			continue
		}
		if !rectOnCanvas(r, c.p.Width, c.p.Height) {
			c.add(Nodes, id, "box %+v is not on the %dx%d canvas", r, c.p.Width, c.p.Height)
		}
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				c.boxAt[pos{x, y}] = i
			}
		}
		want := c.m.Nodes[i].Label
		if len(b.Lines) != len(want) {
			c.add(Nodes, id, "label has %d lines, model has %d", len(b.Lines), len(want))
			continue
		}
		for k, t := range b.Lines {
			if t.Text != want[k] {
				c.add(Nodes, id, "label line %d is %q, model has %q", k, t.Text, want[k])
			}
			if t.Y <= r.Y || t.Y >= r.Y+r.H-1 || t.X <= r.X || t.X+cells.Width(t.Text) >= r.X+r.W {
				c.add(Nodes, id, "label line %q at (%d,%d) is not inside box %+v", t.Text, t.X, t.Y, r)
			}
			if k > 0 && t.Y <= b.Lines[k-1].Y {
				c.add(Nodes, id, "label line %d is not below line %d", k, k-1)
			}
		}
	}
	for i := range c.p.Nodes {
		for j := i + 1; j < len(c.p.Nodes); j++ {
			if intersect(c.p.Nodes[i].Rect, c.p.Nodes[j].Rect) {
				c.add(Nodes, c.m.Nodes[i].ID, "box overlaps the box of %s", c.m.Nodes[j].ID)
			}
		}
	}
}

func (c *checker) paths() {
	for i, ec := range c.p.Edges {
		name, e, cs := c.edgeName(i), c.m.Edges[i], ec.Cells
		if e.Hidden {
			if len(cs) > 0 || len(ec.Label) > 0 {
				c.add(Paths, name, "a hidden edge is drawn")
			}
			continue
		}
		if len(cs) < 2 {
			c.add(Paths, name, "path has %d cells; it needs one at each end", len(cs))
			continue
		}
		seen := map[pos]bool{} // lookup only
		for k, cell := range cs {
			if !c.onCanvas(cell.X, cell.Y) {
				c.add(Paths, name, "cell %d at (%d,%d) is off the canvas", k, cell.X, cell.Y)
			}
			if seen[pos{cell.X, cell.Y}] {
				c.add(Paths, name, "passes (%d,%d) twice", cell.X, cell.Y)
			}
			seen[pos{cell.X, cell.Y}] = true
			if k > 0 && toward(cs[k-1], cell) == 0 {
				c.add(Paths, name, "cells %d (%d,%d) and %d (%d,%d) are not 4-neighbours",
					k-1, cs[k-1].X, cs[k-1].Y, k, cell.X, cell.Y)
			}
		}
		last := len(cs) - 1
		for k := 1; k < last; k++ {
			c.middleCell(name, k, cs[k], toward(cs[k], cs[k-1])|toward(cs[k], cs[k+1]))
		}
		c.endCell(name, "source", cs[0], cs[1], e.Tail, e.From)
		c.endCell(name, "target", cs[last], cs[last-1], e.Head, e.To)

		for k, cell := range cs {
			owner, ok := c.boxAt[pos{cell.X, cell.Y}]
			if !ok {
				continue
			}
			port := cell.Kind == graphmodel.Segment && bits.OnesCount8(uint8(cell.Sides)) == 1
			if port && ((k == 0 && owner == e.From) || (k == last && owner == e.To)) {
				continue
			}
			c.add(Paths, name, "cell %d at (%d,%d) is in the box of %s", k, cell.X, cell.Y, c.m.Nodes[owner].ID)
		}
	}
}

func (c *checker) middleCell(name string, k int, cell graphmodel.EdgeCell, want graphmodel.Sides) {
	ok := false
	switch cell.Kind {
	case graphmodel.Segment, graphmodel.Crossing, graphmodel.UnderLabel:
		ok = cell.Sides == want && straight(want)
	case graphmodel.Corner:
		ok = cell.Sides == want && !straight(want) && bits.OnesCount8(uint8(want)) == 2
	case graphmodel.Joint:
		ok = cell.Sides&want == want && bits.OnesCount8(uint8(cell.Sides)) >= 3
	}
	if !ok {
		c.add(Paths, name, "cell %d at (%d,%d) is kind %d with sides %04b; the path turns %04b there",
			k, cell.X, cell.Y, cell.Kind, cell.Sides, want)
	}
}

// endCell checks the cell at one end of an edge: a one-sided Segment on the
// border of the node's box facing away from it, or, where the model has a
// head, an arrowhead just outside the border pointing into it.
func (c *checker) endCell(name, which string, cell, next graphmodel.EdgeCell, head graphmodel.Head, node int) {
	r := c.p.Nodes[node].Rect
	away := toward(cell, next)
	if head != graphmodel.HeadNone {
		if cell.Kind != graphmodel.Arrowhead {
			c.add(Heads, name, "the model has a head at the %s; its end cell is kind %d", which, cell.Kind)
			return
		}
		bx, by := step(cell.X, cell.Y, cell.Sides)
		if bits.OnesCount8(uint8(cell.Sides)) != 1 || contains(r, cell.X, cell.Y) ||
			borderSide(r, bx, by) != opposite(cell.Sides) {
			c.add(Heads, name, "the %s arrowhead at (%d,%d) does not point into the box %+v", which, cell.X, cell.Y, r)
		}
		if away != opposite(cell.Sides) {
			c.add(Heads, name, "the line does not reach the %s arrowhead at (%d,%d) straight", which, cell.X, cell.Y)
		}
		return
	}
	if cell.Kind == graphmodel.Arrowhead {
		c.add(Heads, name, "arrowhead at the %s, where the model has none", which)
		return
	}
	if cell.Kind != graphmodel.Segment || bits.OnesCount8(uint8(cell.Sides)) != 1 {
		c.add(Paths, name, "the %s end at (%d,%d) is not a one-sided segment", which, cell.X, cell.Y)
		return
	}
	if side := borderSide(r, cell.X, cell.Y); side == 0 || side != cell.Sides || away != cell.Sides {
		c.add(Paths, name, "the %s end at (%d,%d) does not leave the border of %+v", which, cell.X, cell.Y, r)
	}
}

type ref struct{ edge, cell int }

// cellsAt indexes every edge cell by position, in edge order.
func (c *checker) cellsAt() map[pos][]ref {
	at := map[pos][]ref{} // lookup only
	for i, ec := range c.p.Edges {
		for k, cell := range ec.Cells {
			at[pos{cell.X, cell.Y}] = append(at[pos{cell.X, cell.Y}], ref{i, k})
		}
	}
	return at
}

func (c *checker) share() {
	at := c.cellsAt()
	for i, ec := range c.p.Edges {
		for k, cell := range ec.Cells {
			refs := at[pos{cell.X, cell.Y}]
			if len(refs) < 2 || refs[0] != (ref{i, k}) {
				continue // alone, or reported from its first edge
			}
			others := make([]string, 0, len(refs)-1)
			for _, r := range refs[1:] {
				others = append(others, c.edgeName(r.edge))
			}
			if !c.sharedOK(refs) {
				c.add(Share, c.edgeName(i), "shares (%d,%d) with %s other than as a crossing or a joint",
					cell.X, cell.Y, strings.Join(others, ", "))
			}
		}
	}
}

func (c *checker) sharedOK(refs []ref) bool {
	cell := func(r ref) graphmodel.EdgeCell { return c.p.Edges[r.edge].Cells[r.cell] }
	if len(refs) == 2 && refs[0].edge != refs[1].edge {
		a, b := cell(refs[0]), cell(refs[1])
		if a.Kind == graphmodel.Crossing && b.Kind == graphmodel.Crossing {
			return straight(a.Sides) && straight(b.Sides) && a.Sides != b.Sides
		}
	}
	for k, r := range refs {
		if cell(r).Kind != graphmodel.Joint {
			return false
		}
		for _, q := range refs[:k] {
			if q.edge == r.edge {
				return false
			}
		}
	}
	return true
}

// labelPositions returns every position the text t covers.
func labelPositions(t graphmodel.TextAt) []pos {
	var out []pos
	x := t.X
	for _, cl := range cells.Split(t.Text) {
		for k := 0; k < cl.Width; k++ {
			out = append(out, pos{x + k, t.Y})
		}
		x += cl.Width
	}
	return out
}

func (c *checker) labels() {
	at := c.cellsAt()
	frame := c.frameAt()
	taken := map[pos]string{} // lookup only: label text positions taken so far, by owner
	for i, ec := range c.p.Edges {
		name := c.edgeName(i)
		want := graphmodel.EdgeLabelLines(c.m.Edges[i].Label)
		if c.m.Edges[i].Hidden {
			continue // paths() reports one drawn
		}
		if len(ec.Label) != len(want) {
			c.add(Labels, name, "label has %d lines, model has %d (%q)", len(ec.Label), len(want), c.m.Edges[i].Label)
			continue
		}
		under := map[pos]bool{} // lookup only
		for _, cell := range ec.Cells {
			if cell.Kind == graphmodel.UnderLabel {
				under[pos{cell.X, cell.Y}] = true
			}
		}
		covered := map[pos]bool{} // lookup only
		inline := 0
		for k, t := range ec.Label {
			if t.Text != want[k] {
				c.add(Labels, name, "label line %d is %q, model has %q", k, t.Text, want[k])
			}
			onEdge := false
			for _, q := range labelPositions(t) {
				covered[q] = true
				if under[q] {
					onEdge = true
					continue
				}
				c.labelClash(name, q, at, frame, taken)
			}
			for _, q := range labelPositions(t) {
				taken[q] = name
			}
			if onEdge || t.Text == "" { // an empty line covers nothing
				inline++
			}
		}
		for _, cell := range ec.Cells {
			if cell.Kind == graphmodel.UnderLabel && !covered[pos{cell.X, cell.Y}] {
				c.add(Labels, name, "under-label cell (%d,%d) is not covered by the label", cell.X, cell.Y)
			}
		}
		switch {
		case len(ec.Label) == 0 || inline == len(ec.Label):
		case inline > 0:
			c.add(Labels, name, "%d of %d label lines are on the line, the others are not", inline, len(ec.Label))
		default:
			c.labelAbove(name, i, ec.Label)
		}
	}
	for gi, g := range c.p.Groups {
		qs := labelPositions(g.Label)
		if len(qs) > 0 { // the blanks either side of it on the border
			qs = append(qs, pos{g.Label.X - 1, g.Label.Y}, pos{qs[len(qs)-1].x + 1, g.Label.Y})
		}
		for _, q := range qs {
			if refs := at[q]; len(refs) > 0 {
				c.add(Labels, c.groupName(gi), "group label is drawn over %s at (%d,%d)", c.edgeName(refs[0].edge), q.x, q.y)
			}
			if other, ok := taken[q]; ok {
				c.add(Labels, c.groupName(gi), "group label overlaps the label of %s at (%d,%d)", other, q.x, q.y)
			}
			taken[q] = "group " + c.groupName(gi)
		}
	}
}

// labelClash reports what an edge label position covers other than its own
// under-label cells.
func (c *checker) labelClash(name string, q pos, at map[pos][]ref, frame map[pos]int, taken map[pos]string) {
	if !c.onCanvas(q.x, q.y) {
		c.add(Labels, name, "label at (%d,%d) is off the canvas", q.x, q.y)
	}
	if n, ok := c.boxAt[q]; ok {
		c.add(Labels, name, "label at (%d,%d) is in the box of %s", q.x, q.y, c.m.Nodes[n].ID)
	}
	if g, ok := frame[q]; ok {
		c.add(Labels, name, "label at (%d,%d) is on the frame of group %s", q.x, q.y, c.groupName(g))
	}
	if refs := at[q]; len(refs) > 0 {
		c.add(Labels, name, "label at (%d,%d) is drawn over %s", q.x, q.y, c.edgeName(refs[0].edge))
	}
	if other, ok := taken[q]; ok {
		c.add(Labels, name, "label at (%d,%d) overlaps the label of %s", q.x, q.y, other)
	}
}

// labelAbove checks a label drawn above a horizontal piece: its lines on
// consecutive rows, and under the last one a straight horizontal run of
// the edge spanning every column of the label.
func (c *checker) labelAbove(name string, edge int, lines []graphmodel.TextAt) {
	left, right := lines[0].X, lines[0].X
	for k, t := range lines {
		if k > 0 && t.Y != lines[k-1].Y+1 {
			c.add(Labels, name, "label lines %d and %d are not on consecutive rows", k-1, k)
		}
		left = min(left, t.X)
		right = max(right, t.X+cells.Width(t.Text))
	}
	row := lines[len(lines)-1].Y + 1
	run := map[int]bool{} // lookup only
	for _, cell := range c.p.Edges[edge].Cells {
		if cell.Y == row && cell.Kind == graphmodel.Segment && cell.Sides == east|west {
			run[cell.X] = true
		}
	}
	for x := left; x < right; x++ {
		if !run[x] {
			c.add(Labels, name, "label is neither on its line nor above a straight horizontal piece of it (column %d)", x)
			return
		}
	}
}

// frameAt indexes group border positions by group.
func (c *checker) frameAt() map[pos]int {
	at := map[pos]int{} // lookup only
	for gi, g := range c.p.Groups {
		r := g.Rect
		for x := r.X; x < r.X+r.W; x++ {
			at[pos{x, r.Y}] = gi
			at[pos{x, r.Y + r.H - 1}] = gi
		}
		for y := r.Y; y < r.Y+r.H; y++ {
			at[pos{r.X, y}] = gi
			at[pos{r.X + r.W - 1, y}] = gi
		}
	}
	return at
}

func (c *checker) groups() {
	ancestor := func(a, b int) bool { // a is an ancestor of b
		for p := c.m.Groups[b].Parent; p >= 0; p = c.m.Groups[p].Parent {
			if p == a {
				return true
			}
		}
		return false
	}
	for gi, g := range c.p.Groups {
		name, r, mg := c.groupName(gi), g.Rect, c.m.Groups[gi]
		if r.W < 3 || r.H < 3 || !rectOnCanvas(r, c.p.Width, c.p.Height) {
			c.add(Groups, name, "rectangle %+v is too small or not on the %dx%d canvas", r, c.p.Width, c.p.Height)
			continue
		}
		member := map[int]bool{} // lookup only
		for _, n := range mg.Members {
			member[n] = true
		}
		for n, b := range c.p.Nodes {
			switch {
			case member[n] && !strictlyInside(b.Rect, r):
				c.add(Groups, name, "member %s is not inside the rectangle %+v", c.m.Nodes[n].ID, r)
			case !member[n] && intersect(b.Rect, r):
				c.add(Groups, name, "the rectangle %+v takes in %s, which is not a member", r, c.m.Nodes[n].ID)
			}
		}
		if mg.Parent >= 0 && !strictlyInside(r, c.p.Groups[mg.Parent].Rect) {
			c.add(Groups, name, "is not inside its parent group %s", c.groupName(mg.Parent))
		}
		for o := gi + 1; o < len(c.p.Groups); o++ {
			if !ancestor(gi, o) && !ancestor(o, gi) && intersect(r, c.p.Groups[o].Rect) {
				c.add(Groups, name, "overlaps group %s", c.groupName(o))
			}
		}
		want := strings.Join(mg.Label, " ")
		l := g.Label
		if l.Text != want {
			c.add(Groups, name, "label is %q, model has %q", l.Text, want)
		} else if want != "" && (l.Y != r.Y || l.X < r.X+2 || l.X+cells.Width(l.Text) > r.X+r.W-2) {
			c.add(Groups, name, "label at (%d,%d) is not on the top border of %+v, a blank and a corner from each end", l.X, l.Y, r)
		}
		for i, ec := range c.p.Edges {
			e := c.m.Edges[i]
			ins := 0
			if member[e.From] {
				ins++
			}
			if member[e.To] {
				ins++
			}
			for _, cell := range ec.Cells {
				if !contains(r, cell.X, cell.Y) {
					if ins == 2 {
						c.add(Groups, name, "edge %s between members leaves the group at (%d,%d)", c.edgeName(i), cell.X, cell.Y)
					}
					continue
				}
				if ins == 0 {
					c.add(Groups, name, "edge %s between non-members enters the group at (%d,%d)", c.edgeName(i), cell.X, cell.Y)
					continue
				}
				side := borderSide(r, cell.X, cell.Y)
				onBorder := cell.X == r.X || cell.Y == r.Y || cell.X == r.X+r.W-1 || cell.Y == r.Y+r.H-1
				across := (side == north || side == south) && cell.Sides == north|south ||
					(side == east || side == west) && cell.Sides == east|west
				if onBorder && (ins == 2 || !across || cell.Kind != graphmodel.Segment && cell.Kind != graphmodel.Crossing) {
					c.add(Groups, name, "edge %s is on the frame at (%d,%d) other than crossing it straight", c.edgeName(i), cell.X, cell.Y)
				}
			}
		}
	}
}
