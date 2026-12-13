// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Layout/Scout.pm: _find_path_astar (the
// start and stop sets) and Layout/Path.pm: _trace_path.

package gridlayout

// trace routes edge e between its placed ends and records the path; it
// returns the search error when there is none (_find_path).
//
// A self-loop takes one cell beside its node when one is free (the loop
// table). Between two one-cell nodes a straight line, or one with a single
// bend, through free cells is taken as it is. Otherwise A* runs: starts
// are the cells beside the source, sides in the order of the flow turned
// 90 degrees counter-clockwise (_shift(-90)), stops the cells beside the
// target in flow order; a self-loop leaves its start cell before it may
// stop. An A* path is then straightened.
func (g *engine) trace(e int) error {
	ed := g.edges[e]
	labelled := g.m.Edges[e].Label != ""
	reserved := g.reservedPorts(e)
	free := func(c Coord) bool { return !reserved[c] && !g.occupied(c) && g.passable(e, c) }
	if ed.from == ed.to {
		if p := g.loopPath(ed.from, free, labelled); p != nil {
			g.addPath(e, p)
			return nil
		}
	} else if p := g.shortcut(ed.from, ed.to, free); p != nil && (!labelled || g.markLabel(p)) {
		g.addPath(e, p)
		return nil
	}
	path, err := g.searchPath(e, reserved, free, false)
	if err != nil {
		return err
	}
	if labelled && !g.markLabel(path) {
		// No piece for the label: search again for a path with one. If
		// there is none, the edge keeps its path and the label is reported.
		if again, err := g.searchPath(e, reserved, free, true); err == nil && g.markLabel(again) {
			path = again
		}
	}
	g.addPath(e, path)
	return nil
}

// searchPath finds a path for edge e by A* and straightens it.
func (g *engine) searchPath(e int, reserved map[Coord]bool, free func(Coord) bool, straight bool) ([]piece, error) {
	ed := g.edges[e]
	lo, hi, _ := g.bounds()
	use := func(c Coord) cellUse {
		if reserved[c] {
			return cellBlocked
		}
		return g.useFor(e, c)
	}
	a := &astar{use: use, min: lo, max: hi, cancel: g.cancel, loop: ed.from == ed.to, straight: straight}
	if g.guard {
		toll := g.portTolls(e, reserved)
		a.toll = func(c Coord) int { return toll[c] }
	}
	for _, p := range g.nearPlaces(ed.from, g.nodes[ed.from].pos, 1, turnLeft(g.flow), true) {
		a.starts = append(a.starts, astarStart{at: p.at, out: p.side})
	}
	for _, p := range g.nearPlaces(ed.to, g.nodes[ed.to].pos, 1, g.flow, true) {
		a.stops = append(a.stops, astarStop{at: p.at, into: opposite(p.side)})
	}
	found, err := a.run()
	if err != nil {
		return nil, err
	}
	out, into := a.starts[found.start].out, a.stops[found.stop].into
	cells := straighten(found.cells, out, into, free)
	return makePieces(cells, opposite(out), into), nil
}

// markLabel chooses the piece of path that carries the edge label and
// marks it (DESIGN.md §3.8): a straight piece in a free cell, horizontal
// first, then nearest the middle of the path, then the first. Graph::Easy
// takes the first or last straight cell it meets and loses the label
// when there is none (ALGORITHM.md §13 D10). It reports false when no
// piece qualifies.
func (g *engine) markLabel(path []piece) bool {
	best := -1
	key := func(i int) (int, int) {
		vertical := 0
		if path[i].sides == north|south {
			vertical = 1
		}
		return vertical, abs(2*i - (len(path) - 1))
	}
	for i, p := range path {
		if (p.sides != east|west && p.sides != north|south) || g.occupied(p.at) {
			continue
		}
		if best < 0 {
			best = i
			continue
		}
		v, d := key(i)
		bv, bd := key(best)
		if v < bv || v == bv && d < bd {
			best = i
		}
	}
	if best < 0 {
		return false
	}
	path[best].label = true
	return true
}

// loopSides is the order _find_path_loop tries the sides of a node for a
// self-loop, by flow.
func loopSides(flow Sides) [4]Sides {
	switch flow {
	case west:
		return [4]Sides{south, north, east, west}
	case north:
		return [4]Sides{west, east, south, north}
	case south:
		return [4]Sides{east, west, north, south}
	default:
		return [4]Sides{north, south, west, east}
	}
}

// loopPath is _find_path_loop: the first free cell beside n, sides in
// the order of loopSides; the loop leaves the node and comes back on that
// side, in one piece. A labelled loop goes above or below the node only,
// where its top or bottom run takes the label. nil when no side is free.
func (g *engine) loopPath(n int, free func(Coord) bool, labelled bool) []piece {
	places := g.nearPlaces(n, g.nodes[n].pos, 1, east, true)
	for _, side := range loopSides(g.flow) {
		if labelled && (side == east || side == west) {
			continue
		}
		for _, p := range places {
			if p.side == side && free(p.at) {
				back := opposite(side)
				return []piece{{at: p.at, sides: back, start: back, end: back, label: labelled}}
			}
		}
	}
	return nil
}

// shortcut is the straight and one-bend part of _find_path, for two
// one-cell nodes: a straight line when they share a row or column, else
// horizontal then vertical, else vertical then horizontal. Every cell must
// be free: a shortcut never crosses. nil when none fits.
func (g *engine) shortcut(src, dst int, free func(Coord) bool) []piece {
	s, d := g.nodes[src], g.nodes[dst]
	if s.cx != 1 || s.cy != 1 || d.cx != 1 || d.cy != 1 {
		return nil
	}
	from, to := s.pos, d.pos
	dx, dy := sign(to.X-from.X), sign(to.Y-from.Y)
	var tries [][]Coord
	if dx == 0 || dy == 0 {
		tries = append(tries, line(from, to, dx, dy))
	} else {
		bend := Coord{to.X, from.Y}
		tries = append(tries,
			append(line(from, bend, dx, 0), append([]Coord{bend}, line(bend, to, 0, dy)...)...))
		bend = Coord{from.X, to.Y}
		tries = append(tries,
			append(line(from, bend, 0, dy), append([]Coord{bend}, line(bend, to, dx, 0)...)...))
	}
	for _, cells := range tries {
		ok := len(cells) > 0
		for _, c := range cells {
			ok = ok && free(c)
		}
		if ok {
			return makePieces(cells, toward(cells[0], from), toward(cells[len(cells)-1], to))
		}
	}
	return nil
}

// line is the cells strictly between a and b, which share a row or
// column, stepping by dx, dy.
func line(a, b Coord, dx, dy int) []Coord {
	var out []Coord
	for c := (Coord{a.X + dx, a.Y + dy}); c != b; c = (Coord{c.X + dx, c.Y + dy}) {
		out = append(out, c)
	}
	return out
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

// makePieces turns the cells of a path into pieces: each connects the
// cells before and after it; the first also the source side, the last the
// target side.
func makePieces(cells []Coord, start, end Sides) []piece {
	out := make([]piece, len(cells))
	last := len(cells) - 1
	for i, c := range cells {
		pc := piece{at: c}
		if i == 0 {
			pc.start = start
			pc.sides |= start
		} else {
			pc.sides |= toward(c, cells[i-1])
		}
		if i == last {
			pc.end = end
			pc.sides |= end
		} else {
			pc.sides |= toward(c, cells[i+1])
		}
		out[i] = pc
	}
	return out
}

// straighten is _straighten_path, rewritten on the list of steps (§13 D8,
// D9): where three bends in a row make a step (in, turn, back, turn
// again), the middle part is replaced by one corner on the line the path
// came in on, if every new cell is free and off the rest of the path. It
// repeats until no step is left. out is the direction the path leaves
// the source in, into the one it enters the target in.
//
// A* with its cost for bends finds no such step it could have avoided
// through free cells, since the straightened path is cheaper; this
// matters only for paths found otherwise.
func straighten(cells []Coord, out, into Sides, free func(Coord) bool) []Coord {
	for {
		n := len(cells)
		dir := make([]Sides, n+1) // dir[i]: entering cell i; dir[n]: into the target
		dir[0], dir[n] = out, into
		for i := 1; i < n; i++ {
			dir[i] = toward(cells[i-1], cells[i])
		}
		var bends []int
		for i := 0; i < n; i++ {
			if dir[i] != dir[i+1] {
				bends = append(bends, i)
			}
		}
		changed := false
		for k := 0; k+2 < len(bends) && !changed; k++ {
			ia, ib, ic := bends[k], bends[k+1], bends[k+2]
			in, ab := dir[ia], dir[ia+1]
			if dir[ib+1] != in || dir[ic+1] != ab {
				continue
			}
			a, c := cells[ia], cells[ic]
			corner := Coord{a.X, c.Y}
			if in == east || in == west {
				corner = Coord{c.X, a.Y}
			}
			var repl []Coord
			for p := a.step(in); ; p = p.step(in) {
				repl = append(repl, p)
				if p == corner {
					break
				}
			}
			for p := corner.step(ab); p != c; p = p.step(ab) {
				repl = append(repl, p)
			}
			kept := map[Coord]bool{} // lookup only
			for i, p := range cells {
				if i <= ia || i >= ic {
					kept[p] = true
				}
			}
			ok := true
			for _, p := range repl {
				ok = ok && free(p) && !kept[p]
			}
			if ok {
				cells = append(append(append([]Coord{}, cells[:ia+1]...), repl...), cells[ic:]...)
				changed = true
			}
		}
		if !changed {
			return cells
		}
	}
}

// costPort is the toll for passing through a free cell beside a node that
// still waits for edges of its own.
var costPort = 12

// portTolls charges costPort for the free cells beside every node with
// edges still to route other than e (DESIGN.md §5).
func (g *engine) portTolls(e int, reserved map[Coord]bool) map[Coord]int {
	pending := g.pending(e)
	toll := map[Coord]int{} // lookup only
	for n, nd := range g.nodes {
		if !nd.placed || pending[n] == 0 {
			continue
		}
		for _, p := range g.nearPlaces(n, nd.pos, 1, g.flow, false) {
			if !reserved[p.at] {
				toll[p.at] = costPort
			}
		}
	}
	return toll
}

// pending counts, per node, the edge ends still to route other than e's.
func (g *engine) pending(e int) []int {
	pending := make([]int, len(g.nodes))
	for n, nd := range g.nodes {
		pending[n] = nd.outer
	}
	for i, ed := range g.edges {
		if i == e || ed.path != nil || ed.hidden {
			continue
		}
		pending[ed.from]++
		pending[ed.to]++ // a self-loop takes two sides
	}
	return pending
}

// reservedPorts are the free cells beside a placed node other than e's
// ends that the node needs for its own edges still to be routed: all its
// free side cells when there are no more of them than edge ends waiting.
// Graph::Easy routes past such a node and later finds no free cell beside
// it (ALGORITHM.md §11.3); this is new.
func (g *engine) reservedPorts(e int) map[Coord]bool {
	pending := g.pending(e)
	reserved := map[Coord]bool{} // lookup only
	for n, nd := range g.nodes {
		if !nd.placed || pending[n] == 0 || n == g.edges[e].from || n == g.edges[e].to {
			continue
		}
		var free []Coord
		for _, p := range g.nearPlaces(n, nd.pos, 1, g.flow, false) {
			free = append(free, p.at)
		}
		if len(free) <= pending[n] {
			for _, c := range free {
				reserved[c] = true
			}
		}
	}
	return reserved
}
