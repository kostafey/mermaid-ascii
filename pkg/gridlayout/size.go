// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Layout/Grid.pm: _prepare_layout and
// _balance_sizes, with sizes for this package's drawing (DESIGN.md §3.9).

package gridlayout

import (
	"slices"
	"strings"
	"time"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/cells"
)

// balanceSizes is _balance_sizes: grow the smallest entry by one, the
// first of equal ones, until the sum reaches need. Graph::Easy skips zero
// entries and miscounts the index when one precedes the smallest
// (ALGORITHM.md §13 D13); here every entry counts.
func balanceSizes(sizes []int, need int) {
	sum := 0
	for _, s := range sizes {
		sum += s
	}
	for ; sum < need && len(sizes) > 0; sum++ {
		smallest := 0
		for i, s := range sizes {
			if s < sizes[smallest] {
				smallest = i
			}
		}
		sizes[smallest]++
	}
}

// axis maps grid columns (or rows) to character columns (rows).
type axis struct {
	keys  []int       // occupied grid coordinates, ascending
	size  map[int]int // lookup only: characters taken by each
	start map[int]int // lookup only: first character of each
	total int
}

func newAxis() *axis { return &axis{size: map[int]int{}, start: map[int]int{}} }

func (a *axis) need(k, n int) {
	if _, ok := a.size[k]; !ok {
		a.keys = append(a.keys, k)
	}
	a.size[k] = max(a.size[k], n)
}

func (a *axis) finish() {
	slices.Sort(a.keys)
	a.total = 0
	for _, k := range a.keys {
		a.start[k] = a.total
		a.total += a.size[k]
	}
}

// span is the characters from grid coordinate k for n coordinates.
func (a *axis) span(k, n int) (start, length int) {
	for i := k; i < k+n; i++ {
		length += a.size[i]
	}
	return a.start[k], length
}

// between are the occupied coordinates strictly between lo and hi.
func (a *axis) between(lo, hi int) []int {
	var out []int
	for _, k := range a.keys {
		if k > lo && k < hi {
			out = append(out, k)
		}
	}
	return out
}

// isLoop reports whether path is a self-loop in one cell.
func isLoop(path []piece) bool {
	return len(path) == 1 && path[0].start != 0 && path[0].start == path[0].end
}

// labelOf is the label lines of edge e if piece p carries them, and their
// widest width.
func (g *engine) labelOf(e int, p piece) ([]string, int) {
	if !p.label {
		return nil, 0
	}
	lines := graphmodel.EdgeLabelLines(g.m.Edges[e].Label)
	w := 0
	for _, l := range lines {
		w = max(w, cells.Width(l))
	}
	return lines, w
}

// pieceSize is the smallest cell, in characters, that piece p of edge e
// can be drawn in: a straight piece takes nothing along its run, a piece
// at a node leaves the padding between the box and the next one, a loop
// needs room for its three sides.
func (g *engine) pieceSize(e int, p piece, o graphmodel.Options) (w, h int) {
	lines, lw := g.labelOf(e, p)
	if isLoop(g.edges[e].path) {
		span := loopSpan(lw, p.start)
		switch p.start {
		case south: // above the node: the label over the loop
			return span + 4, len(lines) + 2
		case north: // below: the label between its legs
			return span + 4, max(len(lines), 1) + 1
		}
		return 3, 5
	}
	if p.label && p.sides == east|west { // the label above the line
		w, h = lw+2, 2*len(lines)+1
	} else if p.label { // the label in the line, a blank either side
		w, h = lw+2, len(lines)+2
	}
	if p.sides&(east|west) != 0 {
		h = max(h, 1)
	}
	if p.sides&(north|south) != 0 {
		w = max(w, 1)
	}
	ends := p.start | p.end
	if ends&(east|west) != 0 {
		w = max(w, o.PaddingX, 1)
	}
	if ends&(north|south) != 0 {
		h = max(h, o.PaddingY, 1)
	}
	// A head where the piece turns needs a straight character before it,
	// between the middle and the border on its side; the middle is the
	// left or upper one of two.
	me := g.m.Edges[e]
	for _, end := range []struct {
		side Sides
		head graphmodel.Head
	}{{p.end, me.Head}, {p.start, me.Tail}} {
		if end.side == 0 || end.head == graphmodel.HeadNone || p.sides == end.side|opposite(end.side) {
			continue
		}
		switch end.side {
		case west:
			w = max(w, 3)
		case east:
			w = max(w, 2)
		case north:
			h = max(h, 3)
		case south:
			h = max(h, 2)
		}
	}
	// One piece with a head at each end needs two characters between.
	if len(g.edges[e].path) == 1 && me.Head != graphmodel.HeadNone && me.Tail != graphmodel.HeadNone {
		if ends&(east|west) != 0 {
			w = max(w, 2)
		} else {
			h = max(h, 2)
		}
	}
	return w, h
}

// nodeSize is the size of a node's box in characters: the label, a
// border, and BorderPadding columns either side; blank rows above and
// below only for BorderPadding above 1 (DESIGN.md §3.9).
func (g *engine) nodeSize(n int, o graphmodel.Options) (w, h int) {
	label := g.m.Nodes[n].Label
	for _, l := range label {
		w = max(w, cells.Width(l))
	}
	pad := max(o.BorderPadding, 0)
	return w + 2 + 2*pad, len(label) + 2 + 2*max(pad-1, 0)
}

// size turns the grid into a placement in characters (§3.9).
func (g *engine) size(o graphmodel.Options) graphmodel.Placed {
	cols, rows := newAxis(), newAxis()
	for n, nd := range g.nodes {
		if !nd.placed {
			continue
		}
		w, h := g.nodeSize(n, o)
		if nd.cx == 1 {
			cols.need(nd.pos.X, w)
		}
		if nd.cy == 1 {
			rows.need(nd.pos.Y, h)
		}
		// Every column and row of a block takes three characters at least,
		// so that a line meeting it in the middle of one misses the corners.
		for x := nd.pos.X; x < nd.pos.X+nd.cx; x++ {
			cols.need(x, min(nd.cx-1, 1)*3)
		}
		for y := nd.pos.Y; y < nd.pos.Y+nd.cy; y++ {
			rows.need(y, min(nd.cy-1, 1)*3)
		}
	}
	for e, ed := range g.edges {
		for _, p := range ed.path {
			w, h := g.pieceSize(e, p, o)
			cols.need(p.at.X, w)
			rows.need(p.at.Y, h)
		}
	}
	// A frame's cells are two characters across: the line outside, a
	// blank inside.
	for _, f := range g.frames {
		right, bottom := f.pos.X+f.cx-1, f.pos.Y+f.cy-1
		for x := f.pos.X; x <= right; x++ {
			cols.need(x, 0)
		}
		for y := f.pos.Y; y <= bottom; y++ {
			rows.need(y, 0)
		}
		cols.need(f.pos.X, 2)
		cols.need(right, 2)
		rows.need(f.pos.Y, 2)
		rows.need(bottom, 2)
	}

	// Multi-cell nodes spread their size over their columns and rows, in
	// row-major order of their top-left cells.
	var multi []int
	for n, nd := range g.nodes {
		if nd.placed && (nd.cx > 1 || nd.cy > 1) {
			multi = append(multi, n)
		}
	}
	slices.SortStableFunc(multi, func(a, b int) int {
		pa, pb := g.nodes[a].pos, g.nodes[b].pos
		if pa.Y != pb.Y {
			return pa.Y - pb.Y
		}
		return pa.X - pb.X
	})
	for _, n := range multi {
		nd := g.nodes[n]
		w, h := g.nodeSize(n, o)
		spread := func(a *axis, from, count, need int) {
			sizes := make([]int, count)
			for i := range sizes {
				sizes[i] = a.size[from+i]
			}
			balanceSizes(sizes, need)
			for i, s := range sizes {
				a.size[from+i] = s
			}
		}
		spread(cols, nd.pos.X, nd.cx, w)
		spread(rows, nd.pos.Y, nd.cy, h)
	}
	// A group label goes on the top line: "┌─ label ─┐" at least.
	for _, f := range g.frames {
		if lw := cells.Width(groupLabel(g.m, f.group)); lw > 0 {
			inner := make([]int, f.cx-2)
			for i := range inner {
				inner[i] = cols.size[f.pos.X+1+i]
			}
			balanceSizes(inner, lw+2)
			for i, w := range inner {
				cols.size[f.pos.X+1+i] = w
			}
		}
	}
	g.keepApart(cols, rows, o)
	cols.finish()
	rows.finish()
	labels := g.groupLabels(cols, rows)

	p := graphmodel.Placed{
		Nodes:  make([]graphmodel.NodeBox, len(g.nodes)),
		Edges:  make([]graphmodel.EdgeCells, len(g.edges)),
		Groups: make([]graphmodel.GroupBox, len(g.m.Groups)),
	}
	for n, nd := range g.nodes {
		if nd.placed {
			p.Nodes[n] = g.box(n, cols, rows)
		}
	}
	for e := range g.edges {
		p.Edges[e] = g.edgeCells(e, cols, rows)
	}
	for _, f := range g.frames {
		x, w := cols.span(f.pos.X, f.cx)
		y, h := rows.span(f.pos.Y, f.cy)
		p.Groups[f.group] = graphmodel.GroupBox{Rect: graphmodel.Rect{X: x, Y: y, W: w, H: h}, Label: labels[f.group]}
	}
	p.Width, p.Height = cols.total, rows.total
	return p
}

func groupLabel(m graphmodel.Model, gi int) string {
	return strings.Join(m.Groups[gi].Label, " ")
}

// groupLabels places each group's label on its top line, in the first
// gap wide enough between the edges crossing that line. When a group has
// none, its last inner column grows to make one at its right end, and the
// labels are placed again from the start, since the columns moved.
func (g *engine) groupLabels(cols, rows *axis) map[int]graphmodel.TextAt {
	for {
		out, grown := g.placeGroupLabels(cols, rows)
		if !grown {
			return out
		}
	}
}

func (g *engine) placeGroupLabels(cols, rows *axis) (map[int]graphmodel.TextAt, bool) {
	out := map[int]graphmodel.TextAt{} // lookup only
	for _, f := range g.frames {
		text := groupLabel(g.m, f.group)
		lw := cells.Width(text)
		if lw == 0 {
			continue
		}
		x0, w := cols.span(f.pos.X, f.cx)
		var crossings []int // characters of the top line an edge crosses
		for x := f.pos.X; x < f.pos.X+f.cx; x++ {
			if cl := g.cells[Coord{x, f.pos.Y}]; cl.pieces[0].edge >= 0 {
				crossings = append(crossings, cols.start[x]+(cols.size[x]-1)/2)
			}
		}
		fits := func(at int) bool {
			for _, c := range crossings {
				if c >= at-1 && c <= at+lw {
					return false
				}
			}
			return at+lw <= x0+w-2
		}
		at := x0 + 3
		for !fits(at) && at+lw <= x0+w-2 {
			at++
		}
		if !fits(at) {
			cols.size[f.pos.X+f.cx-2] += lw + 3
			cols.finish()
			return nil, true
		}
		out[f.group] = graphmodel.TextAt{X: at, Y: rows.start[f.pos.Y], Text: text}
	}
	return out, false
}

// keepApart gives the columns between two nodes or group frames in one
// grid row together at least PaddingX characters, and the rows between two
// in one grid column at least PaddingY, so that boxes without an edge
// between them do not touch. Graph::Easy lets empty columns take no space
// at all.
func (g *engine) keepApart(cols, rows *axis, o graphmodel.Options) {
	apart := func(a *axis, lo, hi, need int) {
		ks := a.between(lo, hi)
		if len(ks) == 0 {
			// Nothing in the columns between, which take no room: the
			// first of them takes the gap, or two chains side by side
			// touch (┌───┐┌───┐). Rows are left as Graph::Easy has them:
			// the parts of a graph without an edge between them go one
			// under the other, box on box.
			if a == cols && hi > lo+1 {
				a.need(lo+1, need)
			}
			return
		}
		sum := 0
		for _, k := range ks {
			sum += a.size[k]
		}
		if sum < need {
			a.size[ks[0]] += need - sum
		}
	}
	// Nodes and group frames, as rectangles of cells.
	type rect struct {
		pos    Coord
		cx, cy int
	}
	var rects []rect
	for _, nd := range g.nodes {
		if nd.placed {
			rects = append(rects, rect{nd.pos, nd.cx, nd.cy})
		}
	}
	for _, f := range g.frames {
		rects = append(rects, rect{f.pos, f.cx, f.cy})
	}
	for _, a := range rects {
		for _, b := range rects {
			sharesRow := a.pos.Y < b.pos.Y+b.cy && b.pos.Y < a.pos.Y+a.cy
			sharesCol := a.pos.X < b.pos.X+b.cx && b.pos.X < a.pos.X+a.cx
			if sharesRow && a.pos.X+a.cx <= b.pos.X {
				apart(cols, a.pos.X+a.cx-1, b.pos.X, max(o.PaddingX, 1))
			}
			if sharesCol && a.pos.Y+a.cy <= b.pos.Y {
				apart(rows, a.pos.Y+a.cy-1, b.pos.Y, max(o.PaddingY, 1))
			}
		}
	}
}

// box is node n's box, stretched over its columns and rows, the label
// centred: the left half of an odd spare column and the upper half of an
// odd spare row.
func (g *engine) box(n int, cols, rows *axis) graphmodel.NodeBox {
	nd := g.nodes[n]
	x, w := cols.span(nd.pos.X, nd.cx)
	y, h := rows.span(nd.pos.Y, nd.cy)
	b := graphmodel.NodeBox{Rect: graphmodel.Rect{X: x, Y: y, W: w, H: h}}
	label := g.m.Nodes[n].Label
	top := y + 1 + (h-2-len(label))/2
	for k, line := range label {
		b.Lines = append(b.Lines, graphmodel.TextAt{X: x + 1 + (w-2-cells.Width(line))/2, Y: top + k, Text: line})
	}
	return b
}

// cellRect is a grid cell in characters, and the column and row its lines
// run on: the middle, the left or upper of two.
func cellRect(c Coord, cols, rows *axis) (r graphmodel.Rect, cx, cy int) {
	r = graphmodel.Rect{X: cols.start[c.X], Y: rows.start[c.Y], W: cols.size[c.X], H: rows.size[c.Y]}
	return r, r.X + (r.W-1)/2, r.Y + (r.H-1)/2
}

// edgeCells draws edge e's path in characters: from the source border to
// the target border through the middle of each cell, with a port where a
// line leaves or meets a box without a head, an arrowhead beside the
// border where it has one, the crossings marked, and the label on its
// piece: above a horizontal line, in a vertical one (DESIGN.md §2.4, §3.8,
// §4).
func (g *engine) edgeCells(e int, cols, rows *axis) graphmodel.EdgeCells {
	path := g.edges[e].path
	if len(path) == 0 {
		return graphmodel.EdgeCells{}
	}
	var core []Coord               // the characters inside grid cells, source to target
	crossing := map[Coord]bool{}   // lookup only
	underLabel := map[Coord]bool{} // lookup only
	var labels []graphmodel.TextAt
	var srcBorder, dstBorder Coord
	if isLoop(path) {
		lines, lw := g.labelOf(e, path[0])
		core, srcBorder, dstBorder, labels = loopCells(path[0], cols, rows, lines, lw)
	} else {
		for i, p := range path {
			r, cx, cy := cellRect(p.at, cols, rows)
			if r.W == 0 || r.H == 0 {
				continue // a straight piece in a column or row that takes no room
			}
			in := p.start
			if i > 0 {
				in = toward(p.at, path[i-1].at)
			}
			out := p.end
			if i < len(path)-1 {
				out = toward(p.at, path[i+1].at)
			}
			core = append(core, halfLine(r, cx, cy, in, true)...)
			core = append(core, Coord{cx, cy})
			core = append(core, halfLine(r, cx, cy, out, false)...)
			if cl := g.cells[p.at]; cl.pieces[1].edge >= 0 {
				crossing[Coord{cx, cy}] = true
			}
			lines, _ := g.labelOf(e, p)
			if p.sides == east|west { // above the line, the last line just over it
				for k, l := range lines {
					labels = append(labels, graphmodel.TextAt{
						X: r.X + 1 + (r.W-2-cells.Width(l))/2, Y: cy - len(lines) + k, Text: l})
				}
			} else { // in the line, centred on it
				top := cy - (len(lines)-1)/2
				for k, l := range lines {
					labels = append(labels, graphmodel.TextAt{X: r.X + (r.W-cells.Width(l))/2, Y: top + k, Text: l})
					if l != "" {
						underLabel[Coord{cx, top + k}] = true
					}
				}
			}
		}
		first, last := core[0], core[len(core)-1]
		srcBorder, dstBorder = first.step(path[0].start), last.step(path[len(path)-1].end)
	}

	me := g.m.Edges[e]
	var out []graphmodel.EdgeCell
	add := func(c Coord, kind graphmodel.CellKind, sides Sides) {
		out = append(out, graphmodel.EdgeCell{X: c.X, Y: c.Y, Kind: kind, Sides: sides})
	}
	if me.Tail == graphmodel.HeadNone {
		add(srcBorder, graphmodel.Segment, toward(srcBorder, core[0]))
	}
	for i, c := range core {
		var sides Sides
		if i > 0 {
			sides |= toward(c, core[i-1])
		} else {
			sides |= toward(c, srcBorder)
		}
		if i < len(core)-1 {
			sides |= toward(c, core[i+1])
		} else {
			sides |= toward(c, dstBorder)
		}
		switch {
		case i == 0 && me.Tail != graphmodel.HeadNone:
			add(c, graphmodel.Arrowhead, toward(c, srcBorder))
		case i == len(core)-1 && me.Head != graphmodel.HeadNone:
			add(c, graphmodel.Arrowhead, toward(c, dstBorder))
		case crossing[c]:
			add(c, graphmodel.Crossing, sides)
		case underLabel[c]:
			add(c, graphmodel.UnderLabel, sides)
		case sides == east|west || sides == north|south:
			add(c, graphmodel.Segment, sides)
		default:
			add(c, graphmodel.Corner, sides)
		}
	}
	if me.Head == graphmodel.HeadNone {
		add(dstBorder, graphmodel.Segment, toward(dstBorder, core[len(core)-1]))
	}
	return graphmodel.EdgeCells{Cells: out, Label: labels}
}

// halfLine is the characters of cell r from its border on side s to the
// middle (cx, cy), the middle left out: toward the middle when in, away
// from it otherwise.
func halfLine(r graphmodel.Rect, cx, cy int, s Sides, in bool) []Coord {
	var out []Coord
	switch s {
	case east:
		for x := r.X + r.W - 1; x > cx; x-- {
			out = append(out, Coord{x, cy})
		}
	case west:
		for x := r.X; x < cx; x++ {
			out = append(out, Coord{x, cy})
		}
	case south:
		for y := r.Y + r.H - 1; y > cy; y-- {
			out = append(out, Coord{cx, y})
		}
	case north:
		for y := r.Y; y < cy; y++ {
			out = append(out, Coord{cx, y})
		}
	}
	if !in {
		slices.Reverse(out)
	}
	return out
}

// loopSpan is the run of a self-loop between its legs, above or below
// the node (start south or north), for a label lw wide. Above, the label
// goes over the run, as wide as it; below, it goes between the legs, a
// blank either side.
func loopSpan(lw int, start Sides) int {
	if start == north && lw > 0 {
		return lw + 2
	}
	return max(lw, 1)
}

// loopCells draws a self-loop beside the node, against the node's border:
// out from the border, round and back in further along. Above or below
// the node its run between the legs is as long as the label, which goes
// over the run (above the node) or between the legs (below it); e.g.
// above a node, without a label:
//
//	┌─┐
//	│ ▼
//	┴──
func loopCells(p piece, cols, rows *axis, lines []string, lw int) (core []Coord, src, dst Coord, labels []graphmodel.TextAt) {
	r, cx, cy := cellRect(p.at, cols, rows)
	span := loopSpan(lw, p.start)
	left := cx - (span+1)/2
	right := left + span + 1
	run := func(y int) []Coord {
		var out []Coord
		for x := left; x <= right; x++ {
			out = append(out, Coord{x, y})
		}
		return out
	}
	text := func(y int) {
		for k, l := range lines {
			labels = append(labels, graphmodel.TextAt{X: left + 1 + (span-cells.Width(l))/2, Y: y + k, Text: l})
		}
	}
	switch p.start { // the side facing the node
	case south: // above the node
		b := r.Y + r.H // the node's top border
		core = append(append([]Coord{{left, b - 1}}, run(b-2)...), Coord{right, b - 1})
		text(b - 2 - len(lines))
		return core, Coord{left, b}, Coord{right, b}, labels
	case north: // below
		b := r.Y - 1 // the node's bottom border
		legs := max(len(lines), 1)
		for y := b + 1; y <= b+legs; y++ {
			core = append(core, Coord{left, y})
		}
		core = append(core, run(b+legs+1)...)
		for y := b + legs; y > b; y-- {
			core = append(core, Coord{right, y})
		}
		text(b + 1)
		return core, Coord{left, b}, Coord{right, b}, labels
	case west: // right of the node
		b := r.X - 1
		return []Coord{{b + 1, cy - 1}, {b + 2, cy - 1}, {b + 2, cy}, {b + 2, cy + 1}, {b + 1, cy + 1}},
			Coord{b, cy - 1}, Coord{b, cy + 1}, nil
	default: // left of the node
		b := r.X + r.W
		return []Coord{{b - 1, cy - 1}, {b - 2, cy - 1}, {b - 2, cy}, {b - 2, cy + 1}, {b - 1, cy + 1}},
			Coord{b, cy - 1}, Coord{b, cy + 1}, nil
	}
}

// Easy is the "easy" layout: Graph::Easy's, translated (package doc).
type Easy struct {
	// Deadline, when set, stops the layout: what is not routed by then
	// stays unrouted, with one "timeout" diagnostic (DESIGN.md §8).
	Deadline time.Time
}

var _ graphmodel.Layout = Easy{}

// Place lays m out and returns the placement in characters with the
// diagnostics: an edge that cannot be routed or a label that cannot be
// placed is reported, never dropped silently. An unrouted edge has no
// cells in the placement. With o.MaxWidth set it is Fit, whose node labels
// may be wrapped: a caller that checks the placement against the model
// calls Fit, which returns the model drawn.
func (l Easy) Place(m graphmodel.Model, o graphmodel.Options) (graphmodel.Placed, []graphmodel.Diagnostic) {
	_, p, diags := l.Fit(m, o)
	return p, diags
}

// layout lays m out on the grid; cancel, when it reports true, stops it.
func layout(m graphmodel.Model, cancel func() bool) *engine {
	if len(m.Groups) > 0 {
		return layoutGroups(m, cancel)
	}
	g := newEngine(m)
	g.cancel = cancel
	g.layoutGrid()
	return g
}
