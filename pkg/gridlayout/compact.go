// SPDX-License-Identifier: GPL-2.0-or-later

// Squeezing the placement in characters (DESIGN.md §3.10). Graph::Easy
// has no such step: its drawing keeps every grid column and row as wide
// as the widest thing in it.

package gridlayout

import (
	"cmp"
	"slices"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/cells"
)

// compact squeezes a placement, columns first, then rows. Grid columns
// and rows are shared by the whole drawing, so a group frame takes in the
// width of every column it spans, a line is as long as the widest thing
// beside it, and the canvas may keep a blank margin. Here the drawing is
// pushed towards its left (top) side as far as the gaps between boxes,
// frames, lines and labels allow: boxes, the sides of frames, the lines
// across the squeezed axis and the labels keep their shape and move; the
// lines along it and the frames stretch between them. Nothing moves right
// or down, and things beside each other stay in their order. When a
// placement does not have the shape the squeeze relies on, that axis is
// left as it was.
func compact(m graphmodel.Model, p graphmodel.Placed, o graphmodel.Options) graphmodel.Placed {
	padX, padY := max(o.PaddingX, 1), max(o.PaddingY, 1)
	if q, ok := squeezeAxis(m, p, true, padX, padY); ok {
		p = q
	}
	if q, ok := squeezeAxis(m, p, false, padY, padX); ok {
		p = q
	}
	return p
}

type hardKind uint8

const (
	hardLine hardKind = iota // an edge glyph or a label character
	hardBox                  // a box border
	hardLo                   // the left side of a frame (top, squeezing rows)
	hardHi                   // its right side (bottom)
)

// hard is a character that keeps its place in its unit while the axis is
// squeezed. along is its coordinate on the squeezed axis, across the
// other one.
type hard struct {
	along, across int
	unit          int
	kind          hardKind
	label         int // the edge whose label this is a character of or lies under, -1
}

// sep keeps hard character b at least d after hard character a.
type sep struct{ a, b, d int }

// squeeze is one axis being squeezed: the x axis (columns) or the y axis
// (rows).
type squeeze struct {
	alongX bool
	// gap is the blank between two boxes or frames side by side along the
	// axis, gapAcross the one across it.
	gap, gapAcross int
	parent         []int // units, merged by union-find
	hards          []hard
	at             map[[2]int]int // lookup only: (along, across) → the first hard there
	seps           []sep
	// slide are the units of edge labels that may slide along their line,
	// in edge order.
	slide []int
	// ref is where a root unit starts now, pos where it starts after.
	ref, pos []int
	// part is the part of the graph each unit belongs to, by the unit as
	// it was made (graphParts).
	part []int
}

// unit makes a unit of part of the graph part.
func (s *squeeze) unit(part int) int {
	s.parent = append(s.parent, len(s.parent))
	s.part = append(s.part, part)
	return len(s.parent) - 1
}

func (s *squeeze) find(u int) int {
	for s.parent[u] != u {
		s.parent[u] = s.parent[s.parent[u]]
		u = s.parent[u]
	}
	return u
}

func (s *squeeze) union(a, b int) {
	a, b = s.find(a), s.find(b)
	if a != b {
		s.parent[max(a, b)] = min(a, b)
	}
}

func (s *squeeze) split(x, y int) (along, across int) {
	if s.alongX {
		return x, y
	}
	return y, x
}

func (s *squeeze) join(along, across int) (x, y int) {
	if s.alongX {
		return along, across
	}
	return across, along
}

// add records a hard character of unit u at (x, y) and returns its index.
func (s *squeeze) add(x, y, u int, k hardKind) int {
	along, across := s.split(x, y)
	return s.addAt(along, across, u, k)
}

func (s *squeeze) addAt(along, across, u int, k hardKind) int {
	key := [2]int{along, across}
	if _, ok := s.at[key]; !ok {
		s.at[key] = len(s.hards)
	}
	s.hards = append(s.hards, hard{along, across, u, k, -1})
	return len(s.hards) - 1
}

// stretch is the shape of a line piece that runs along the axis: it
// lengthens or shortens instead of moving.
func (s *squeeze) stretch() Sides {
	if s.alongX {
		return east | west
	}
	return north | south
}

func (s *squeeze) elastic(c graphmodel.EdgeCell) bool {
	return (c.Kind == graphmodel.Segment || c.Kind == graphmodel.Crossing) && c.Sides == s.stretch()
}

// rect is r as along and across ranges.
func (s *squeeze) rect(r graphmodel.Rect) (a0, a1, c0, c1 int) {
	if s.alongX {
		return r.X, r.X + r.W - 1, r.Y, r.Y + r.H - 1
	}
	return r.Y, r.Y + r.H - 1, r.X, r.X + r.W - 1
}

// apart is the least distance between the borders of two boxes or frames
// next to each other: a blank of one inside a frame, the padding between
// two that are not one inside the other.
func (s *squeeze) apart(a, b hard) int {
	if a.kind == hardLo || b.kind == hardHi {
		return 2
	}
	return s.gap + 1
}

// textPositions are the character positions label line t covers.
func textPositions(t graphmodel.TextAt) [][2]int {
	var out [][2]int
	x := t.X
	for _, cl := range cells.Split(t.Text) {
		for k := 0; k < cl.Width; k++ {
			out = append(out, [2]int{x + k, t.Y})
		}
		x += cl.Width
	}
	return out
}

// squeezeAxis squeezes one axis of p; false when p is not shaped as
// expected.
func squeezeAxis(m graphmodel.Model, p graphmodel.Placed, alongX bool, gap, gapAcross int) (graphmodel.Placed, bool) {
	s := &squeeze{alongX: alongX, gap: gap, gapAcross: gapAcross, at: map[[2]int]int{}}
	nodePart, groupPart := graphParts(m)

	// Boxes: the border on either end of each row (column).
	boxUnit := make([]int, len(p.Nodes))
	for n, b := range p.Nodes {
		boxUnit[n] = -1
		if b.Rect.W == 0 {
			continue
		}
		u := s.unit(nodePart[n])
		boxUnit[n] = u
		a0, a1, c0, c1 := s.rect(b.Rect)
		for c := c0; c <= c1; c++ {
			s.addAt(a0, c, u, hardBox)
			s.addAt(a1, c, u, hardBox)
		}
	}

	// Nodes kept on one rank by a hint stay on it: along the flow they
	// move together, when they are on one rank now; nodes on the first or
	// last rank by a hint, with every node on that rank.
	if alongX == (m.Direction == graphmodel.LR || m.Direction == graphmodel.RL) {
		start := func(n int) int { a, _, _, _ := s.rect(p.Nodes[n].Rect); return a }
		together := func(ns []int) {
			lead := -1
			for _, n := range ns {
				switch {
				case boxUnit[n] < 0:
				case lead < 0:
					lead = n
				case start(n) == start(lead):
					s.union(boxUnit[lead], boxUnit[n])
				}
			}
		}
		for _, set := range m.Hints.SameRank {
			ns := set.Nodes
			if set.Place != graphmodel.RankAny && len(ns) > 0 && boxUnit[ns[0]] >= 0 {
				ns = slices.Clone(ns)
				for n := range p.Nodes {
					if boxUnit[n] >= 0 && start(n) == start(set.Nodes[0]) {
						ns = append(ns, n)
					}
				}
			}
			together(ns)
		}
		for _, b := range m.Hints.Beside {
			together([]int{b.A, b.B})
		}
	}

	// Frames: their two sides across the axis, and the label on the top
	// line, which slides along it between the corners when squeezing
	// columns.
	loUnit, hiUnit, labelOfGroup := make([]int, len(p.Groups)), make([]int, len(p.Groups)), make([]int, len(p.Groups))
	for gi, g := range p.Groups {
		loUnit[gi], hiUnit[gi], labelOfGroup[gi] = -1, -1, -1
		if g.Rect.W < 2 || g.Rect.H < 2 {
			continue
		}
		lo, hi := s.unit(groupPart[gi]), s.unit(groupPart[gi])
		loUnit[gi], hiUnit[gi] = lo, hi
		a0, a1, c0, c1 := s.rect(g.Rect)
		for c := c0; c <= c1; c++ {
			s.addAt(a0, c, lo, hardLo)
			s.addAt(a1, c, hi, hardHi)
		}
		if alongX && g.Label.Text != "" {
			u := s.unit(groupPart[gi])
			labelOfGroup[gi] = u
			for x := g.Label.X - 1; x <= g.Label.X+cells.Width(g.Label.Text); x++ { // the blanks too
				s.add(x, g.Label.Y, u, hardLine)
			}
		}
	}

	// Edges: the cells that do not run along the axis, joined into one
	// unit where they are next to each other across it; the ends kept to
	// their boxes.
	edgeUnits := make([][]int, len(p.Edges))
	for i, ec := range p.Edges {
		cs := ec.Cells
		if len(cs) == 0 {
			if len(ec.Label) > 0 {
				return p, false
			}
			continue
		}
		us := make([]int, len(cs))
		for k, c := range cs {
			us[k] = -1
			if s.elastic(c) {
				continue
			}
			us[k] = s.unit(nodePart[m.Edges[i].From])
			s.add(c.X, c.Y, us[k], hardLine)
			if k > 0 && us[k-1] >= 0 {
				a0, _ := s.split(cs[k-1].X, cs[k-1].Y)
				a1, _ := s.split(c.X, c.Y)
				if a0 == a1 {
					s.union(us[k-1], us[k])
				}
			}
		}
		me := m.Edges[i]
		if us[0] < 0 || us[len(us)-1] < 0 || boxUnit[me.From] < 0 || boxUnit[me.To] < 0 {
			return p, false
		}
		s.union(us[0], boxUnit[me.From])
		s.union(us[len(us)-1], boxUnit[me.To])
		edgeUnits[i] = us
	}

	// Edge labels: a label in its line moves with the line; one above a
	// horizontal piece moves with it when squeezing rows and slides along
	// it, between its ends or crossings, when squeezing columns.
	labelUnit := make([]int, len(p.Edges))
	for i, ec := range p.Edges {
		labelUnit[i] = -1
		if len(ec.Label) == 0 {
			continue
		}
		us := edgeUnits[i]
		lu := s.unit(nodePart[m.Edges[i].From])
		labelUnit[i] = lu
		first, last, bottom := -1, -1, 0
		for _, t := range ec.Label {
			for _, q := range textPositions(t) {
				h := s.add(q[0], q[1], lu, hardLine)
				s.hards[h].label = i
				if first < 0 || q[0] < s.xOf(first) {
					first = h
				}
				if last < 0 || q[0] > s.xOf(last) {
					last = h
				}
			}
			bottom = max(bottom, t.Y)
		}
		if first < 0 { // nothing to draw: keep it with the line
			s.union(lu, us[0])
			continue
		}
		inLine := false
		for k, c := range ec.Cells {
			if c.Kind == graphmodel.UnderLabel {
				s.union(lu, us[k])
				s.hards[s.at[s.key(c.X, c.Y)]].label = i
				inLine = true
			}
		}
		if inLine {
			if !alongX {
				s.slide = append(s.slide, lu)
			}
			continue
		}
		under := -1
		for k, c := range ec.Cells {
			if c.X == s.xOf(first) && c.Y == bottom+1 {
				under = k
			}
		}
		if under < 0 {
			return p, false
		}
		if !alongX {
			if us[under] < 0 {
				return p, false
			}
			s.union(lu, us[under])
			continue
		}
		// The run's ends on either side of the label: rigid cells, or
		// crossings, which stay with the line they cross.
		end := func(k, step int) (int, bool) {
			for ; k >= 0 && k < len(ec.Cells); k += step {
				if c := ec.Cells[k]; us[k] >= 0 || c.Kind == graphmodel.Crossing {
					h, ok := s.at[s.key(c.X, c.Y)]
					return h, ok
				}
			}
			return 0, false
		}
		ha, oka := end(under, -1)
		hb, okb := end(under, 1)
		if !oka || !okb {
			return p, false
		}
		if s.hards[ha].along > s.hards[hb].along {
			ha, hb = hb, ha
		}
		s.seps = append(s.seps,
			sep{ha, first, min(s.hards[first].along-s.hards[ha].along, 2)},
			sep{last, hb, min(s.hards[hb].along-s.hards[last].along, 2)})
		s.slide = append(s.slide, lu)
	}

	if len(s.hards) == 0 {
		return p, true
	}
	s.separate()
	if !s.solve() {
		return p, false
	}
	s.centre()
	return s.apply(p, s.shift, boxUnit, loUnit, hiUnit, labelOfGroup, edgeUnits, labelUnit)
}

// xOf is the x of hard character h, whichever the axis.
func (s *squeeze) xOf(h int) int {
	x, _ := s.join(s.hards[h].along, s.hards[h].across)
	return x
}

// separate adds the gaps between neighbours: between hard characters
// next to each other in a row (column), or one row (column) apart, a
// blank at least, as much as there is now; between boxes and frames, the
// padding or the blank inside a frame, as much as there is now, also for
// those up to gapAcross rows (columns) apart, so that what is beside each
// other diagonally does not end up too close above each other. Hard
// characters in one place belong together.
func (s *squeeze) separate() {
	// cl is the cluster of the hard character: the gaps hold only within
	// one (clusters).
	type entry struct{ cl, across, along, h int }
	cluster := s.clusters()
	var near, objects []entry
	for i, h := range s.hards {
		cl := cluster[i]
		near = append(near, entry{cl, h.across, h.along, i}, entry{cl, h.across + 1, h.along, i})
		if h.kind != hardLine {
			for r := 0; r <= s.gapAcross; r++ {
				objects = append(objects, entry{cl, h.across + r, h.along, i})
			}
		}
	}
	order := func(a, b entry) int {
		if c := cmp.Compare(a.cl, b.cl); c != 0 {
			return c
		}
		if c := cmp.Compare(a.across, b.across); c != 0 {
			return c
		}
		if c := cmp.Compare(a.along, b.along); c != 0 {
			return c
		}
		return cmp.Compare(a.h, b.h)
	}
	slices.SortFunc(near, order)
	slices.SortFunc(objects, order)
	for _, es := range [][]entry{near, objects} {
		for k := 1; k < len(es); k++ {
			if a, b := es[k-1], es[k]; a.cl == b.cl && a.across == b.across && a.along == b.along {
				s.union(s.hards[a.h].unit, s.hards[b.h].unit)
			}
		}
	}
	link := func(es []entry, d func(a, b hard) int) {
		for k := 1; k < len(es); k++ {
			a, b := es[k-1], es[k]
			ha, hb := s.hards[a.h], s.hards[b.h]
			if a.cl != b.cl || a.across != b.across || s.find(ha.unit) == s.find(hb.unit) {
				continue
			}
			s.seps = append(s.seps, sep{a.h, b.h, min(b.along-a.along, d(ha, hb))})
		}
	}
	link(near, func(a, b hard) int {
		if a.kind != hardLine && b.kind != hardLine {
			return s.apart(a, b)
		}
		return 2
	})
	link(objects, s.apart)
	// Two labels on one row keep two blanks between them, whatever lies
	// between, so as not to read as one; squeezing rows, two labels closer
	// than that across stay on different rows.
	var labels []entry
	for i, h := range s.hards {
		switch {
		case h.label < 0:
		case s.alongX:
			labels = append(labels, entry{cluster[i], h.across, h.along, i})
		default:
			for k := 0; k < 3; k++ {
				labels = append(labels, entry{cluster[i], h.across + k, h.along, i})
			}
		}
	}
	slices.SortFunc(labels, order)
	link(labels, func(a, b hard) int {
		switch {
		case a.label == b.label:
			return 0
		case s.alongX:
			return 3
		}
		return 1
	})
}

// clusters gives each hard character its cluster: the parts of the graph
// (graphParts) whose characters share a row (a column, squeezing rows),
// directly or through others. Parts in rows of their own, one under the
// other as Graph::Easy stacks the parts that share no edge, keep no gap
// to each other: no squeeze can make them meet, and with one, a part
// under a wider one kept its width (8_align: the group under a long
// chain stayed as wide as the chain). With one cluster, as in a graph of
// one part, every gap holds as before.
func (s *squeeze) clusters() []int {
	type band struct{ lo, hi int }
	bands := map[int]band{} // lookup only: by part
	var parts []int
	for _, h := range s.hards {
		pt := s.part[h.unit]
		b, ok := bands[pt]
		if !ok {
			parts = append(parts, pt)
			b = band{h.across, h.across}
		}
		bands[pt] = band{min(b.lo, h.across), max(b.hi, h.across)}
	}
	slices.SortFunc(parts, func(a, b int) int {
		if c := cmp.Compare(bands[a].lo, bands[b].lo); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	of := map[int]int{} // lookup only: a part's cluster
	cl, reach := -1, 0
	for k, pt := range parts {
		if k == 0 || bands[pt].lo > reach {
			cl++
			reach = bands[pt].hi
		}
		reach = max(reach, bands[pt].hi)
		of[pt] = cl
	}
	out := make([]int, len(s.hards))
	for i, h := range s.hards {
		out[i] = of[s.part[h.unit]]
	}
	return out
}

// graphParts numbers the parts of m: the nodes joined by edges, or in one
// group, are one part. It returns the part of each node and each group.
func graphParts(m graphmodel.Model) (node, group []int) {
	root := make([]int, len(m.Nodes)+len(m.Groups))
	for i := range root {
		root[i] = i
	}
	find := func(x int) int {
		for root[x] != x {
			root[x] = root[root[x]]
			x = root[x]
		}
		return x
	}
	join := func(a, b int) {
		if a, b = find(a), find(b); a != b {
			root[max(a, b)] = min(a, b)
		}
	}
	for _, e := range m.Edges {
		join(e.From, e.To)
	}
	for gi, g := range m.Groups {
		for _, n := range g.Members {
			join(len(m.Nodes)+gi, n)
		}
		if g.Parent >= 0 {
			join(len(m.Nodes)+gi, len(m.Nodes)+g.Parent)
		}
	}
	node, group = make([]int, len(m.Nodes)), make([]int, len(m.Groups))
	for n := range node {
		node[n] = find(n)
	}
	for gi := range group {
		group[gi] = find(len(m.Nodes) + gi)
	}
	return node, group
}

// solve places every unit as near the start of the axis as the gaps
// allow: the least solution of the difference constraints, by repeated
// relaxation. The current places satisfy them all, so it exists and moves
// nothing forward.
func (s *squeeze) solve() bool {
	n := len(s.parent)
	s.ref, s.pos = make([]int, n), make([]int, n)
	seen := make([]bool, n)
	for _, h := range s.hards {
		r := s.find(h.unit)
		if !seen[r] || h.along < s.ref[r] {
			s.ref[r], seen[r] = h.along, true
		}
	}
	slices.SortStableFunc(s.seps, func(a, b sep) int { return cmp.Compare(s.hards[a.b].along, s.hards[b.b].along) })
	for round := 0; ; round++ {
		if round > n {
			return false
		}
		changed := false
		for _, c := range s.seps {
			if lo := s.after(c); s.pos[s.find(s.hards[c.b].unit)] < lo {
				s.pos[s.find(s.hards[c.b].unit)], changed = lo, true
			}
		}
		if !changed {
			return true
		}
	}
}

// after is the least start of b's root unit that sep c allows, where a's
// is now.
func (s *squeeze) after(c sep) int {
	a, b := s.hards[c.a], s.hards[c.b]
	ra, rb := s.find(a.unit), s.find(b.unit)
	return s.pos[ra] + a.along - s.ref[ra] + c.d - (b.along - s.ref[rb])
}

// centre moves each edge label that may slide along its line to the middle
// of the room it has there, as Graph::Easy centres a label in its cell;
// a label merged with anything else stays.
func (s *squeeze) centre() {
	owner := make([]int, len(s.parent)) // a root's label, -1 before any, -2 for none
	for r := range owner {
		owner[r] = -1
	}
	for _, h := range s.hards {
		switch r := s.find(h.unit); {
		case owner[r] == -1:
			owner[r] = h.label
		case owner[r] != h.label:
			owner[r] = -2
		}
		if h.label < 0 {
			owner[s.find(h.unit)] = -2
		}
	}
	for _, u := range s.slide {
		r := s.find(u)
		if owner[r] < 0 {
			continue
		}
		lo, hi, bounded := s.pos[r], 0, false
		for _, c := range s.seps {
			ra, rb := s.find(s.hards[c.a].unit), s.find(s.hards[c.b].unit)
			switch {
			case ra == rb:
			case rb == r:
				lo = max(lo, s.after(c))
			case ra == r:
				// a may start as late as b's place less the gap.
				a, b := s.hards[c.a], s.hards[c.b]
				late := s.pos[rb] + b.along - s.ref[rb] - c.d - (a.along - s.ref[r])
				if !bounded || late < hi {
					hi, bounded = late, true
				}
			}
		}
		if bounded && hi >= lo {
			s.pos[r] = lo + (hi-lo)/2
		}
	}
}

// shift is how far unit u moves, 0 for none.
func (s *squeeze) shift(u int) int {
	if u < 0 {
		return 0
	}
	r := s.find(u)
	return s.pos[r] - s.ref[r]
}

// apply moves everything by its unit's shift and redraws the lines along
// the axis between their moved ends.
func (s *squeeze) apply(p graphmodel.Placed, shift func(int) int, boxUnit, loUnit, hiUnit, labelOfGroup []int, edgeUnits [][]int, labelUnit []int) (graphmodel.Placed, bool) {
	move := func(x, y, d int) (int, int) {
		if s.alongX {
			return x + d, y
		}
		return x, y + d
	}
	moveText := func(ts []graphmodel.TextAt, d int) []graphmodel.TextAt {
		if ts == nil {
			return nil
		}
		out := make([]graphmodel.TextAt, len(ts))
		for k, t := range ts {
			t.X, t.Y = move(t.X, t.Y, d)
			out[k] = t
		}
		return out
	}
	out := graphmodel.Placed{
		Nodes:  make([]graphmodel.NodeBox, len(p.Nodes)),
		Edges:  make([]graphmodel.EdgeCells, len(p.Edges)),
		Groups: make([]graphmodel.GroupBox, len(p.Groups)),
		Text:   p.Text,
	}
	for n, b := range p.Nodes {
		d := shift(boxUnit[n])
		b.Rect.X, b.Rect.Y = move(b.Rect.X, b.Rect.Y, d)
		b.Lines = moveText(b.Lines, d)
		out.Nodes[n] = b
	}
	for gi, g := range p.Groups {
		if loUnit[gi] >= 0 {
			dlo, dhi := shift(loUnit[gi]), shift(hiUnit[gi])
			if s.alongX {
				g.Rect.X, g.Rect.W = g.Rect.X+dlo, g.Rect.W+dhi-dlo
				g.Label.X += shift(labelOfGroup[gi])
			} else {
				g.Rect.Y, g.Rect.H = g.Rect.Y+dlo, g.Rect.H+dhi-dlo
				g.Label.Y += dlo
			}
		}
		out.Groups[gi] = g
	}
	for i, ec := range p.Edges {
		us := edgeUnits[i]
		if us == nil {
			out.Edges[i] = ec
			continue
		}
		var cs []graphmodel.EdgeCell
		prev := -1 // the last cell that moved
		for k, c := range ec.Cells {
			if us[k] < 0 {
				continue
			}
			c.X, c.Y = move(c.X, c.Y, shift(us[k]))
			if prev >= 0 {
				last := cs[len(cs)-1]
				pa, pc := s.split(last.X, last.Y)
				na, nc := s.split(c.X, c.Y)
				switch {
				case pc == nc && pa != na:
					run, ok := s.run(ec.Cells[prev+1:k], pa, na, pc, shift)
					if !ok {
						return p, false
					}
					cs = append(cs, run...)
				case prev+1 != k || pa != na:
					return p, false // the line would break
				}
			}
			cs = append(cs, c)
			prev = k
		}
		out.Edges[i] = graphmodel.EdgeCells{Cells: cs, Label: moveText(ec.Label, shift(labelUnit[i]))}
	}

	extent := 0
	for _, h := range s.hards {
		extent = max(extent, h.along+shift(h.unit)+1)
	}
	out.Width, out.Height = p.Width, p.Height
	if s.alongX {
		out.Width = extent
	} else {
		out.Height = extent
	}
	return out, true
}

// run redraws a line along the axis strictly between from and to on
// across: straight pieces, and crossings where the lines it crossed have
// moved to.
func (s *squeeze) run(old []graphmodel.EdgeCell, from, to, across int, shift func(int) int) ([]graphmodel.EdgeCell, bool) {
	crossAt := map[int]bool{} // lookup only
	for _, c := range old {
		if c.Kind != graphmodel.Crossing {
			continue
		}
		h, ok := s.at[s.key(c.X, c.Y)]
		if !ok {
			return nil, false
		}
		crossAt[s.hards[h].along+shift(s.hards[h].unit)] = true
	}
	step := 1
	if to < from {
		step = -1
	}
	var out []graphmodel.EdgeCell
	crossed := 0
	for a := from + step; a != to; a += step {
		kind := graphmodel.Segment
		if crossAt[a] {
			kind = graphmodel.Crossing
			crossed++
		}
		x, y := s.join(a, across)
		out = append(out, graphmodel.EdgeCell{X: x, Y: y, Kind: kind, Sides: s.stretch()})
	}
	return out, crossed == len(crossAt)
}

func (s *squeeze) key(x, y int) [2]int {
	along, across := s.split(x, y)
	return [2]int{along, across}
}
