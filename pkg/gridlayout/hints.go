// SPDX-License-Identifier: GPL-2.0-or-later

// Placement hints (DESIGN.md §6). Graph::Easy reads rank=same and does
// nothing with it.

package gridlayout

import (
	"fmt"
	"slices"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// alongFlow and acrossFlow are a cell's coordinate along the flow and
// across it; atFlow makes a cell from them.
func (g *engine) alongFlow(c Coord) int {
	if g.flow == east || g.flow == west {
		return c.X
	}
	return c.Y
}

func (g *engine) acrossFlow(c Coord) int {
	if g.flow == east || g.flow == west {
		return c.Y
	}
	return c.X
}

func (g *engine) atFlow(along, across int) Coord {
	if g.flow == east || g.flow == west {
		return Coord{along, across}
	}
	return Coord{across, along}
}

// acrossSize is node n's size across the flow, in cells.
func (g *engine) acrossSize(n int) int {
	if g.flow == east || g.flow == west {
		return g.nodes[n].cy
	}
	return g.nodes[n].cx
}

// upstream reports whether coordinate a along the flow comes before b.
func (g *engine) upstream(a, b int) bool {
	if g.flow == north || g.flow == west {
		return a > b
	}
	return a < b
}

// applyRankHints gives the members of a same-rank set one rank: the
// highest among them, 0 for the first rank, the highest of the graph for
// the last. Ranks order the chains and the placement.
func (g *engine) applyRankHints() {
	top := 0
	for _, nd := range g.nodes {
		top = max(top, nd.rank)
	}
	for _, s := range g.m.Hints.SameRank {
		r := 0
		switch s.Place {
		case graphmodel.RankLast:
			r = top
		case graphmodel.RankAny:
			for _, n := range s.Nodes {
				r = max(r, g.nodes[n].rank)
			}
		}
		for _, n := range s.Nodes {
			g.nodes[n].rank = r
		}
	}
}

// rankLine is the coordinate along the flow that node n must take for a
// same-rank hint, and a cell across the flow to look for room from: those
// of a member already placed; for a set on the first or last rank with
// none placed, the first or last coordinate taken so far. ok is false
// when no hint fixes it.
func (g *engine) rankLine(n int) (line, from int, ok bool) {
	for _, s := range g.m.Hints.SameRank {
		if !slices.Contains(s.Nodes, n) {
			continue
		}
		for _, m := range s.Nodes {
			if m != n && g.nodes[m].placed {
				return g.alongFlow(g.nodes[m].pos), g.acrossFlow(g.nodes[m].pos), true
			}
		}
		if s.Place == graphmodel.RankAny {
			continue
		}
		found := false
		for m, nd := range g.nodes {
			if m == n || !nd.placed {
				continue
			}
			a := g.alongFlow(nd.pos)
			if !found || s.Place == graphmodel.RankFirst && g.upstream(a, line) || s.Place == graphmodel.RankLast && g.upstream(line, a) {
				line, from, found = a, g.acrossFlow(nd.pos), true
			}
		}
		if found {
			return line, from, true
		}
	}
	return 0, 0, false
}

// besidePlaces are the two cells where node n is next to node a on its
// rank, one free cell between: after a across the flow, then before it.
func (g *engine) besidePlaces(a, n int) [2]Coord {
	at := g.nodes[a].pos
	along, across := g.alongFlow(at), g.acrossFlow(at)
	return [2]Coord{
		g.atFlow(along, across+g.acrossSize(a)+1),
		g.atFlow(along, across-g.acrossSize(n)-1),
	}
}

// hintQueue moves the nodes of sets on the first rank to the front of
// the queue, and those on the last rank, with the edges at them, to its
// end: the first rank is then taken before any other node is placed, and
// the last after all of them.
func (g *engine) hintQueue(q []action) []action {
	first, last := make([]bool, len(g.nodes)), make([]bool, len(g.nodes))
	var front []action
	for _, s := range g.m.Hints.SameRank {
		for _, n := range s.Nodes {
			switch {
			case s.Place == graphmodel.RankFirst && !first[n]:
				first[n] = true
				front = append(front, action{kind: actPlace, node: n, parent: -1, edge: -1})
			case s.Place == graphmodel.RankLast:
				last[n] = true
			}
		}
	}
	var mid, back, traces []action
	for _, a := range q {
		switch {
		case a.kind != actTrace && last[a.node]:
			back = append(back, action{kind: actPlace, node: a.node, parent: -1, edge: -1})
		case a.kind == actTrace && (last[g.edges[a.edge].from] || last[g.edges[a.edge].to]):
			traces = append(traces, a)
		default:
			mid = append(mid, a)
		}
	}
	return append(append(append(front, mid...), back...), traces...)
}

// hinted reports whether placing node n at c keeps its hints, as far as
// the nodes placed so far go. A node outside a set on the first (last)
// rank does not go before (after) that rank. Without across, only the
// ranks count, not the order across the flow (Beside, Order).
func (g *engine) hinted(n int, c Coord, across bool) bool {
	if line, _, ok := g.rankLine(n); ok && g.alongFlow(c) != line {
		return false
	}
	for _, s := range g.m.Hints.SameRank {
		if s.Place == graphmodel.RankAny || slices.Contains(s.Nodes, n) {
			continue
		}
		for _, m := range s.Nodes {
			if !g.nodes[m].placed {
				continue
			}
			line, at := g.alongFlow(g.nodes[m].pos), g.alongFlow(c)
			if s.Place == graphmodel.RankFirst && g.upstream(at, line) || s.Place == graphmodel.RankLast && g.upstream(line, at) {
				return false
			}
			break
		}
	}
	if !across {
		return true
	}
	for _, b := range g.m.Hints.Beside {
		other := b.A
		switch n {
		case b.A:
			other = b.B
		case b.B:
		default:
			continue
		}
		if other != n && g.nodes[other].placed {
			if p := g.besidePlaces(other, n); c != p[0] && c != p[1] {
				return false
			}
		}
	}
	for _, l := range g.m.Hints.Order {
		i := slices.Index(l.Nodes, n)
		if i < 0 {
			continue
		}
		at := g.acrossFlow(c)
		for j, m := range l.Nodes {
			if m == n || !g.nodes[m].placed || g.alongFlow(g.nodes[m].pos) != g.alongFlow(c) {
				continue
			}
			// Between the two, room for the members listed between them
			// that are not placed yet, each with a free cell after it.
			room := 0
			for _, b := range l.Nodes[min(i, j)+1 : max(i, j)] {
				if b != n && b != m && !g.nodes[b].placed {
					room += g.acrossSize(b) + 1
				}
			}
			mAt := g.acrossFlow(g.nodes[m].pos)
			if j < i && at < mAt+g.acrossSize(m)+1+room || j > i && mAt < at+g.acrossSize(n)+1+room {
				return false
			}
		}
	}
	return true
}

// hintPlaces are the cells added to node n's candidates for its hints:
// beside its partner, then along its rank from the member placed, in
// steps of two either way.
func (g *engine) hintPlaces(n int) []Coord {
	var out []Coord
	for _, b := range g.m.Hints.Beside {
		switch {
		case b.B == n && b.A != n && g.nodes[b.A].placed:
			p := g.besidePlaces(b.A, n)
			out = append(out, p[0], p[1])
		case b.A == n && b.B != n && g.nodes[b.B].placed:
			p := g.besidePlaces(b.B, n)
			out = append(out, p[1], p[0]) // A before B
		}
	}
	reach := 2*len(g.nodes) + 8
	if line, from, ok := g.rankLine(n); ok {
		out = append(out, g.atFlow(line, from))
		for k := 2; k <= reach; k += 2 {
			out = append(out, g.atFlow(line, from+k), g.atFlow(line, from-k))
		}
	}
	// Clear of a first (last) rank: down (up) the flow from a node on it.
	step := 2
	if g.flow == north || g.flow == west {
		step = -2
	}
	for _, s := range g.m.Hints.SameRank {
		if s.Place == graphmodel.RankAny || slices.Contains(s.Nodes, n) {
			continue
		}
		dir := step
		if s.Place == graphmodel.RankLast {
			dir = -step
		}
		for _, m := range s.Nodes {
			if g.nodes[m].placed {
				at := g.nodes[m].pos
				for k := 1; k <= reach; k++ {
					out = append(out, g.atFlow(g.alongFlow(at)+k*dir, g.acrossFlow(at)))
				}
				break
			}
		}
	}
	return out
}

// hasHints reports whether a hint bears on node n: one that names it, or
// a set on the first or last rank, which every other node keeps clear of.
func (g *engine) hasHints(n int) bool {
	h := g.m.Hints
	for _, s := range h.SameRank {
		if slices.Contains(s.Nodes, n) || s.Place != graphmodel.RankAny {
			return true
		}
	}
	for _, b := range h.Beside {
		if b.A == n || b.B == n {
			return true
		}
	}
	for _, l := range h.Order {
		if slices.Contains(l.Nodes, n) {
			return true
		}
	}
	return false
}

// localHints are h for the nodes of one level, renumbered by local; a set
// or list keeps the nodes it has there, and is dropped with fewer than
// two (a set on the first or last rank: fewer than one).
func localHints(h graphmodel.Hints, local func(int) (int, bool)) graphmodel.Hints {
	nodes := func(ns []int) []int {
		var out []int
		for _, n := range ns {
			if l, ok := local(n); ok {
				out = append(out, l)
			}
		}
		return out
	}
	var out graphmodel.Hints
	for _, s := range h.SameRank {
		if ns := nodes(s.Nodes); len(ns) >= 2 || len(ns) == 1 && s.Place != graphmodel.RankAny {
			out.SameRank = append(out.SameRank, graphmodel.RankSet{Nodes: ns, Place: s.Place, Line: s.Line})
		}
	}
	for _, b := range h.Beside {
		a, oka := local(b.A)
		bb, okb := local(b.B)
		if oka && okb {
			out.Beside = append(out.Beside, graphmodel.Pair{A: a, B: bb, Line: b.Line})
		}
	}
	for _, l := range h.Order {
		if ns := nodes(l.Nodes); len(ns) >= 2 {
			out.Order = append(out.Order, graphmodel.NodeList{Nodes: ns, Line: l.Line})
		}
	}
	return out
}

// hintDiagnostics checks the hints of m on the drawing p and reports each
// one not kept, as a hint-ignored warning. A node's place along the flow
// is the side of its box the flow comes from.
func hintDiagnostics(m graphmodel.Model, p graphmodel.Placed) []graphmodel.Diagnostic {
	along := func(r graphmodel.Rect) int {
		switch m.Direction {
		case graphmodel.BT:
			return -(r.Y + r.H)
		case graphmodel.LR:
			return r.X
		case graphmodel.RL:
			return -(r.X + r.W)
		}
		return r.Y
	}
	across := func(r graphmodel.Rect) (lo, hi int) {
		if m.Direction == graphmodel.LR || m.Direction == graphmodel.RL {
			return r.Y, r.Y + r.H
		}
		return r.X, r.X + r.W
	}
	box := func(n int) (graphmodel.Rect, bool) {
		r := p.Nodes[n].Rect
		return r, r.W > 0
	}
	ids := func(ns []int) string {
		var out []string
		for _, n := range ns {
			out = append(out, m.Nodes[n].ID)
		}
		return strings.Join(out, ", ")
	}
	var out []graphmodel.Diagnostic
	warn := func(line int, format string, args ...any) {
		out = append(out, graphmodel.Diagnostic{
			Severity: graphmodel.Warning, Code: "hint-ignored",
			Subject: graphmodel.Subject{Line: line},
			Message: fmt.Sprintf(format, args...),
		})
	}
	first, last, seen := 0, 0, false
	for n := range m.Nodes {
		if r, ok := box(n); ok {
			a := along(r)
			if !seen || a < first {
				first = a
			}
			if !seen || a > last {
				last = a
			}
			seen = true
		}
	}
	for _, s := range m.Hints.SameRank {
		lead := -1
		for _, n := range s.Nodes {
			r, ok := box(n)
			if !ok {
				continue
			}
			if lead < 0 {
				lead = n
			} else if lr, _ := box(lead); along(r) != along(lr) {
				warn(s.Line, "the hint that %s share a rank is not kept: %s is not on the rank of %s", ids(s.Nodes), m.Nodes[n].ID, m.Nodes[lead].ID)
				break
			}
			if s.Place == graphmodel.RankFirst && along(r) != first || s.Place == graphmodel.RankLast && along(r) != last {
				which := "first"
				if s.Place == graphmodel.RankLast {
					which = "last"
				}
				warn(s.Line, "the hint that %s are on the %s rank is not kept: %s is not", ids(s.Nodes), which, m.Nodes[n].ID)
				break
			}
		}
	}
	for _, b := range m.Hints.Beside {
		ra, oka := box(b.A)
		rb, okb := box(b.B)
		if !oka || !okb {
			continue
		}
		kept := along(ra) == along(rb)
		lo1, hi1 := across(ra)
		lo2, hi2 := across(rb)
		lo, hi := min(hi1, hi2), max(lo1, lo2) // the gap between them
		for n := range m.Nodes {
			r, ok := box(n)
			if !kept || !ok || n == b.A || n == b.B {
				continue
			}
			if l, h := across(r); along(r) == along(ra) && l >= lo && h <= hi {
				kept = false
			}
		}
		if !kept {
			warn(b.Line, "the hint that %s goes beside %s is not kept", m.Nodes[b.B].ID, m.Nodes[b.A].ID)
		}
	}
	for _, l := range m.Hints.Order {
		if a, b, ok := outOfOrder(l.Nodes, box, along, across); ok {
			warn(l.Line, "the hint that %s go in this order is not kept: %s comes before %s", ids(l.Nodes), m.Nodes[b].ID, m.Nodes[a].ID)
		}
	}
	return out
}

// outOfOrder finds two nodes of ns on one rank, a listed before b, with b
// placed before a across the flow.
func outOfOrder(ns []int, box func(int) (graphmodel.Rect, bool), along func(graphmodel.Rect) int,
	across func(graphmodel.Rect) (int, int)) (a, b int, found bool) {
	for i, a := range ns {
		for _, b := range ns[i+1:] {
			ra, oka := box(a)
			rb, okb := box(b)
			if !oka || !okb || along(ra) != along(rb) {
				continue
			}
			if la, _ := across(ra); func() bool { lb, _ := across(rb); return la > lb }() {
				return a, b, true
			}
		}
	}
	return 0, 0, false
}
