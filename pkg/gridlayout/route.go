// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Layout/Scout.pm: _find_path_astar (the
// start and stop sets) and Layout/Path.pm: _trace_path.

package gridlayout

// trace routes edge e between its placed ends and records the path; it
// returns the search error when there is none.
//
// Starts are the cells beside the source, sides in the order of the flow
// turned 90 degrees counter-clockwise (_shift(-90)); stops the cells beside
// the target in flow order. A self-loop leaves its start cell before it
// may stop, so it comes back on another side.
func (g *engine) trace(e int) error {
	ed := g.edges[e]
	lo, hi, _ := g.bounds()
	reserved := g.reservedPorts(e)
	use := func(c Coord) cellUse {
		if reserved[c] {
			return cellBlocked
		}
		return g.use(c)
	}
	a := &astar{use: use, min: lo, max: hi, cancel: g.cancel, loop: ed.from == ed.to}
	for _, p := range g.nearPlaces(ed.from, g.nodes[ed.from].pos, 1, turnLeft(g.flow), true) {
		a.starts = append(a.starts, astarStart{at: p.at, out: p.side})
	}
	for _, p := range g.nearPlaces(ed.to, g.nodes[ed.to].pos, 1, g.flow, true) {
		a.stops = append(a.stops, astarStop{at: p.at, into: opposite(p.side)})
	}
	found, err := a.run()
	if err != nil {
		return err
	}
	g.addPath(e, a.pieces(found))
	return nil
}

// pieces turns a found path into pieces: each connects the cells before
// and after it, and the ends connect to their nodes.
func (a *astar) pieces(p astarPath) []piece {
	out := make([]piece, len(p.cells))
	last := len(p.cells) - 1
	for i, c := range p.cells {
		pc := piece{at: c}
		if i == 0 {
			pc.start = opposite(a.starts[p.start].out)
			pc.sides |= pc.start
		} else {
			pc.sides |= toward(c, p.cells[i-1])
		}
		if i == last {
			pc.end = a.stops[p.stop].into
			pc.sides |= pc.end
		} else {
			pc.sides |= toward(c, p.cells[i+1])
		}
		out[i] = pc
	}
	return out
}

// reservedPorts are the free cells beside a placed node other than e's
// ends that the node needs for its own edges still to be routed: all its
// free side cells when there are no more of them than edge ends waiting.
// Graph::Easy routes past such a node and later finds no free cell beside
// it (ALGORITHM.md §11.3); this is new.
func (g *engine) reservedPorts(e int) map[Coord]bool {
	pending := make([]int, len(g.nodes))
	for i, ed := range g.edges {
		if i == e || ed.path != nil {
			continue
		}
		pending[ed.from]++
		pending[ed.to]++ // a self-loop takes two sides
	}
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
