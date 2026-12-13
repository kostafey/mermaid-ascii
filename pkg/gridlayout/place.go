// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Layout/Path.pm: _shuffle_dir,
// _near_places, _clear_tries, _find_node_place; Node.pm: _do_place.

package gridlayout

import (
	"cmp"
	"slices"
)

// minDist is the distance between a node and the nodes placed near it:
// Graph::Easy's edge minlen (1, not ported) + 1.
const minDist = 2

// sideOrder is _shuffle_dir: the order sides are tried in for a flow, so
// that a node is put forward in the flow first, then to the side.
func sideOrder(flow Sides) [4]Sides {
	switch flow {
	case south:
		return [4]Sides{south, west, east, north}
	case west:
		return [4]Sides{west, north, south, east}
	case north:
		return [4]Sides{north, east, west, south}
	default:
		return [4]Sides{east, south, west, north}
	}
}

// nearPlace is a cell near a node and the side of the node it lies on.
type nearPlace struct {
	at   Coord
	side Sides
}

// nearPlaces is _near_places: the cells at distance d from the border of
// node n were it at pos, one per cell of each side, sides in the order of
// dir. Unless loose, occupied cells are left out.
func (g *engine) nearPlaces(n int, pos Coord, d int, dir Sides, loose bool) []nearPlace {
	cx, cy := g.nodes[n].cx, g.nodes[n].cy
	var out []nearPlace
	add := func(c Coord, side Sides) {
		if loose || !g.occupied(c) {
			out = append(out, nearPlace{c, side})
		}
	}
	for _, side := range sideOrder(dir) {
		switch side {
		case east:
			for y := 0; y < cy; y++ {
				add(Coord{pos.X + cx - 1 + d, pos.Y + y}, side)
			}
		case south:
			for x := 0; x < cx; x++ {
				add(Coord{pos.X + x, pos.Y + cy - 1 + d}, side)
			}
		case west:
			for y := 0; y < cy; y++ {
				add(Coord{pos.X - d, pos.Y + y}, side)
			}
		case north:
			for x := 0; x < cx; x++ {
				add(Coord{pos.X + x, pos.Y - d}, side)
			}
		}
	}
	return out
}

// clearAround is _clear_tries for one position: no other node in the
// ring of cells around n were it at pos, corners included, so that nodes
// never touch and a channel for edges stays free between them.
func (g *engine) clearAround(n int, pos Coord) bool {
	cx, cy := g.nodes[n].cx, g.nodes[n].cy
	for x := pos.X - 1; x <= pos.X+cx; x++ {
		for _, y := range [2]int{pos.Y - 1, pos.Y + cy} {
			if o := g.nodeAt(Coord{x, y}); o >= 0 && o != n {
				return false
			}
		}
	}
	for y := pos.Y; y < pos.Y+cy; y++ {
		for _, x := range [2]int{pos.X - 1, pos.X + cx} {
			if o := g.nodeAt(Coord{x, y}); o >= 0 && o != n {
				return false
			}
		}
	}
	return true
}

// linked reports whether node n is joined to a node already placed, by
// edges either way.
func (g *engine) linked(n int) bool {
	seen := make([]bool, len(g.nodes))
	seen[n] = true
	stack := []int{n}
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if v != n && g.nodes[v].placed {
			return true
		}
		for _, e := range g.incident[v] {
			for _, w := range [2]int{g.m.Edges[e].From, g.m.Edges[e].To} {
				if !seen[w] {
					seen[w] = true
					stack = append(stack, w)
				}
			}
		}
	}
	return false
}

// fits is _do_place's test: every cell of n at pos is free.
func (g *engine) fits(n int, pos Coord) bool {
	for dy := 0; dy < g.nodes[n].cy; dy++ {
		for dx := 0; dx < g.nodes[n].cx; dx++ {
			if g.occupied(Coord{pos.X + dx, pos.Y + dy}) {
				return false
			}
		}
	}
	return true
}

// placed returns the placed nodes among ns, keeping their order.
func (g *engine) placedOf(ns []int, except int) []int {
	var out []int
	for _, n := range ns {
		if n != except && g.nodes[n].placed {
			out = append(out, n)
		}
	}
	return out
}

// predecessors are the distinct nodes with an edge into n, by index.
func (g *engine) predecessors(n int) []int {
	var out []int
	seen := map[int]bool{} // lookup only
	for _, i := range g.incident[n] {
		if e := g.edges[i]; e.to == n && !seen[e.from] {
			seen[e.from] = true
			out = append(out, e.from)
		}
	}
	slices.Sort(out)
	return out
}

// findNodePlace is _find_node_place as a list of candidates (DESIGN.md
// §3.6): next to the chain parent, (0, 0), near placed predecessors and
// successors, then down a column. Positions that do not fit or touch
// another node are dropped, and so are repeats; the node's try skips that
// many of the rest (§13 D2). It returns the position and how many viable
// candidates the list had before the column walk.
func (g *engine) findNodePlace(n, parent int) (Coord, int) {
	var list []Coord
	near := func(m, d int) {
		for _, p := range g.nearPlaces(m, g.nodes[m].pos, d, g.flow, false) {
			list = append(list, p.at)
		}
	}
	if parent >= 0 && g.nodes[parent].placed {
		near(parent, minDist)
	}
	list = append(list, Coord{0, 0})

	// Placed predecessors, nearest the sources first: Graph::Easy's ranks
	// are negative and it sorts them descending.
	pre := g.placedOf(g.predecessors(n), n)
	slices.SortStableFunc(pre, func(a, b int) int { return cmp.Compare(g.nodes[a].rank, g.nodes[b].rank) })
	switch len(pre) {
	case 1:
		near(pre[0], minDist)
		near(pre[0], minDist+2)
	case 2:
		p0, p1 := g.nodes[pre[0]].pos, g.nodes[pre[1]].pos
		dx, dy := p0.X-p1.X, p0.Y-p1.Y
		switch {
		case dx != 0 && dy != 0: // the two corners of their rectangle (§13 D3)
			list = append(list, Coord{p0.X, p1.Y}, Coord{p1.X, p0.Y})
		case dx == 0:
			list = append(list, Coord{p1.X, p1.Y + dy/2})
		default:
			list = append(list, Coord{p1.X + dx/2, p1.Y})
		}
		near(pre[0], minDist)
		near(pre[1], minDist)
	}
	for _, s := range g.placedOf(g.successors(n), n) {
		near(s, minDist)
		near(s, minDist+2)
	}

	// With hints (DESIGN.md §6) only the candidates that keep them count,
	// and cells along the node's rank are added; when none is free, those
	// that keep its rank, the order across it dropped; when none of these
	// either, the node is placed as if it had no hints. A hint not kept is
	// reported later.
	var seen map[Coord]bool // lookup only
	skip := g.nodes[n].try
	pick := func(list []Coord, hinted, across bool) (found Coord, viable int, ok bool) {
		seen = map[Coord]bool{}
		skip = g.nodes[n].try
		for _, c := range list {
			if seen[c] || !g.fits(n, c) || !g.clearAround(n, c) || hinted && !g.hinted(n, c, across) {
				continue
			}
			seen[c] = true
			viable++
			if !ok {
				if skip == 0 {
					found, ok = c, true
				} else {
					skip--
				}
			}
		}
		return found, viable, ok
	}
	if g.hasHints(n) {
		places := append(list, g.hintPlaces(n)...)
		for _, across := range []bool{true, false} {
			if found, viable, ok := pick(places, true, across); ok {
				return found, viable
			}
		}
	}
	found, viable, ok := pick(list, false, false)
	if ok {
		return found, viable
	}

	// Down the column of the first predecessor (D4: the column Graph::Easy
	// computes from the rank is overwritten), or without one down column 0.
	// That is the first rank when the flow is east or west; when it is
	// south or north, it is along the flow, and a second source of a
	// graph had its chain placed under the first one's, to read as one
	// chain. So a node joined to one placed goes across the flow on the
	// first rank, row 0 then; a part of the graph joined to nothing placed
	// still goes down column 0, under the others.
	at := func(k int) Coord { return Coord{0, k} }
	switch {
	case len(pre) > 0:
		col := g.nodes[pre[0]].pos.X
		at = func(k int) Coord { return Coord{col, k} }
	case g.linked(n):
		at = func(k int) Coord { return g.atFlow(0, k) }
	}
	k := 0
	for g.occupied(at(k)) {
		k += 2
	}
	if g.occupied(at(k - 1)) {
		k++
	}
	for ; ; k += 2 {
		c := at(k)
		if seen[c] || !g.fits(n, c) || !g.clearAround(n, c) {
			continue
		}
		if skip == 0 {
			return c, viable
		}
		skip--
	}
}
