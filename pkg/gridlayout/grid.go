// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout

// The cell grid (DESIGN.md §2.2) and the undo log every change to it goes
// through (§3.5).

// cell is what occupies a grid position: a node, or up to two edge pieces
// (two at a crossing).
type cell struct {
	node   int // node index, -1 if none
	pieces [2]pieceRef
	// border is the side of group frame's line in a frame cell (north for
	// the top line), all four at a corner, 0 off a frame.
	border Sides
	group  int // the group whose frame this is
}

type pieceRef struct{ edge, piece int } // edge -1 if none

var noPiece = pieceRef{-1, -1}

// piece is one grid cell of an edge path.
type piece struct {
	at    Coord
	sides Sides // the sides the line runs to, the node sides of the ends included
	start Sides // on the first piece: the side facing the source node
	end   Sides // on the last piece: the side facing the target node
	label bool  // the edge label is drawn in this piece (§3.8)
}

func (p piece) plain() bool {
	return p.start == 0 && p.end == 0 && !p.label && (p.sides == east|west || p.sides == north|south)
}

// undo is one logged change: a grid position, a node's placement or an
// edge's path, with the value it had before.
type undo struct {
	kind    uint8
	at      Coord
	prev    cell
	had     bool
	node    int
	prevPos Coord
	placed  bool
	edge    int
	path    []piece
}

const (
	undoCell = iota
	undoNode
	undoPath
)

func (g *engine) setCell(c Coord, v cell) {
	prev, had := g.cells[c]
	g.log = append(g.log, undo{kind: undoCell, at: c, prev: prev, had: had})
	g.cells[c] = v
}

func (g *engine) setPlaced(n int, pos Coord, placed bool) {
	nd := &g.nodes[n]
	g.log = append(g.log, undo{kind: undoNode, node: n, prevPos: nd.pos, placed: nd.placed})
	nd.pos, nd.placed = pos, placed
}

func (g *engine) setPath(e int, path []piece) {
	g.log = append(g.log, undo{kind: undoPath, edge: e, path: g.edges[e].path})
	g.edges[e].path = path
}

// revert undoes the log back to length to.
func (g *engine) revert(to int) {
	for i := len(g.log) - 1; i >= to; i-- {
		u := g.log[i]
		switch u.kind {
		case undoCell:
			if u.had {
				g.cells[u.at] = u.prev
			} else {
				delete(g.cells, u.at)
			}
		case undoNode:
			g.nodes[u.node].pos, g.nodes[u.node].placed = u.prevPos, u.placed
		case undoPath:
			g.edges[u.edge].path = u.path
		}
	}
	g.log = g.log[:to]
}

// reserve blocks cell c for nodes and edges alike, for good: a cell taken
// by something other than the layout's own nodes and edges.
func (g *engine) reserve(c Coord) {
	g.cells[c] = cell{node: -1, pieces: [2]pieceRef{noPiece, noPiece}}
	g.reserved = append(g.reserved, c)
}

// occupied reports whether anything is at c.
func (g *engine) occupied(c Coord) bool {
	_, ok := g.cells[c]
	return ok
}

// nodeAt is the node at c, -1 if none.
func (g *engine) nodeAt(c Coord) int {
	if cl, ok := g.cells[c]; ok {
		return cl.node
	}
	return -1
}

// useFor is what A* may do at c for edge e: pass a free cell, cross a
// plain straight piece of one other edge, nothing else; for groups (§5),
// cross a frame straight when exactly one end of e is inside the group,
// and pass the inside of a group only with an end of e in it.
func (g *engine) useFor(e int, c Coord) cellUse {
	cl, ok := g.cells[c]
	if !ok {
		if !g.passable(e, c) {
			return cellBlocked
		}
		return cellFree
	}
	if cl.border != 0 && cl.pieces[0].edge < 0 {
		ed := g.edges[e]
		if g.inside(cl.group, ed.from) == g.inside(cl.group, ed.to) {
			return cellBlocked
		}
		switch cl.border {
		case north, south:
			return cellBorderH
		case east, west:
			return cellBorderV
		}
		return cellBlocked // a corner
	}
	switch {
	case cl.node >= 0 || cl.pieces[0].edge < 0 || cl.pieces[1].edge >= 0 || cl.border != 0:
		return cellBlocked // a node, a reserved cell, a crossing, a crossed frame
	}
	p := g.edges[cl.pieces[0].edge].path[cl.pieces[0].piece]
	switch {
	case !p.plain():
		return cellBlocked
	case p.sides == east|west:
		return cellCrossH
	default:
		return cellCrossV
	}
}

// placeAt puts node n with its top-left cell at pos.
func (g *engine) placeAt(n int, pos Coord) {
	nd := g.nodes[n]
	for dy := 0; dy < nd.cy; dy++ {
		for dx := 0; dx < nd.cx; dx++ {
			g.setCell(Coord{pos.X + dx, pos.Y + dy}, cell{node: n, pieces: [2]pieceRef{noPiece, noPiece}})
		}
	}
	g.setPlaced(n, pos, true)
}

// addPath records the path of edge e in the grid; a cell already holding
// a piece of another edge becomes a crossing.
func (g *engine) addPath(e int, path []piece) {
	for i, p := range path {
		cl, ok := g.cells[p.at]
		switch {
		case !ok:
			cl = cell{node: -1, pieces: [2]pieceRef{{e, i}, noPiece}}
		case cl.pieces[0].edge < 0: // a frame
			cl.pieces[0] = pieceRef{e, i}
		default:
			cl.pieces[1] = pieceRef{e, i}
		}
		g.setCell(p.at, cl)
	}
	g.setPath(e, path)
}

// removePath takes edge e's path out of the grid: a crossing keeps the
// other edge's piece, a frame cell its frame.
func (g *engine) removePath(e int) {
	for _, p := range g.edges[e].path {
		cl := g.cells[p.at]
		switch {
		case cl.pieces[1].edge == e:
			cl.pieces[1] = noPiece
		case cl.pieces[1].edge >= 0:
			cl.pieces[0], cl.pieces[1] = cl.pieces[1], noPiece
		case cl.border != 0:
			cl.pieces[0] = noPiece
		default:
			g.clearCell(p.at)
			continue
		}
		g.setCell(p.at, cl)
	}
	g.setPath(e, nil)
}

func (g *engine) clearCell(c Coord) {
	prev, had := g.cells[c]
	g.log = append(g.log, undo{kind: undoCell, at: c, prev: prev, had: had})
	delete(g.cells, c)
}

// bounds is the box around every placed node, routed piece and reserved
// cell, grown by
// one cell on each side: the A* search box, as Graph::Easy's covers every
// occupied cell. Graph::Easy only ever grows its box (ALGORITHM.md §13
// D15); this one follows the current state.
func (g *engine) bounds() (lo, hi Coord, ok bool) {
	add := func(c Coord) {
		if !ok {
			lo, hi, ok = c, c, true
			return
		}
		lo.X, lo.Y = min(lo.X, c.X), min(lo.Y, c.Y)
		hi.X, hi.Y = max(hi.X, c.X), max(hi.Y, c.Y)
	}
	for _, nd := range g.nodes {
		if nd.placed {
			add(nd.pos)
			add(Coord{nd.pos.X + nd.cx - 1, nd.pos.Y + nd.cy - 1})
		}
	}
	for _, e := range g.edges {
		for _, p := range e.path {
			add(p.at)
		}
	}
	for _, c := range g.reserved {
		add(c)
	}
	for _, f := range g.frames {
		add(f.pos)
		add(Coord{f.pos.X + f.cx - 1, f.pos.Y + f.cy - 1})
	}
	return Coord{lo.X - 1, lo.Y - 1}, Coord{hi.X + 1, hi.Y + 1}, ok
}
