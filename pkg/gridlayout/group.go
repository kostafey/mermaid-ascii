// SPDX-License-Identifier: GPL-2.0-or-later

// Groups as blocks laid out inside out (DESIGN.md §5, decision Q5). This
// replaces Graph::Easy's splicing and repair (Layout/Repair.pm), whose
// group areas are irregular and may hold other nodes (ALGORITHM.md §10,
// §13 D14); it is the step Graph::Easy's _layout has as a TODO
// (Layout.pm:563-580).

package gridlayout

import "github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"

// groupInfo is one group of the tree.
type groupInfo struct {
	parent   int
	children []int // child groups, by index
	direct   []int // member nodes not in a child group, by index
}

// frame is a group's block in the grid: its frame runs on the outer ring
// of cells, a ring of free cells inside it keeps the members off it.
type frame struct {
	group  int
	pos    Coord
	cx, cy int
}

// innermost is the innermost group of each node, -1 for none.
func innermost(m graphmodel.Model) []int {
	in := make([]int, len(m.Nodes))
	for n := range in {
		in[n] = -1
	}
	for gi, grp := range m.Groups { // a parent precedes its children
		for _, n := range grp.Members {
			in[n] = gi
		}
	}
	return in
}

func groupTree(m graphmodel.Model) ([]groupInfo, []int) {
	in := innermost(m)
	t := make([]groupInfo, len(m.Groups))
	for gi, grp := range m.Groups {
		t[gi].parent = grp.Parent
		if grp.Parent >= 0 {
			t[grp.Parent].children = append(t[grp.Parent].children, gi)
		}
	}
	for n, gi := range in {
		if gi >= 0 {
			t[gi].direct = append(t[gi].direct, n)
		}
	}
	return t, in
}

// inside reports whether node n is in group gi, nested groups included.
func (g *engine) inside(gi, n int) bool {
	if g.groups == nil {
		return false
	}
	for x := g.nodeGroup[n]; x >= 0; x = g.groups[x].parent {
		if x == gi {
			return true
		}
	}
	return false
}

// passable reports whether edge e may use the free cell c: inside a
// group only with an end in it.
func (g *engine) passable(e int, c Coord) bool {
	gi, ok := g.interior[c]
	if !ok {
		return true
	}
	return g.inside(gi, g.edges[e].from) || g.inside(gi, g.edges[e].to)
}

// levelContent is a laid-out level: a group's block, or the whole graph,
// in its own cells.
type levelContent struct {
	nodes  []placedNode
	paths  []placedPath
	frames []frame
	failed []placedFailure
	cx, cy int // the block's size, for a group
}

type placedNode struct {
	n      int
	pos    Coord
	cx, cy int
}

type placedPath struct {
	e    int
	path []piece
}

type placedFailure struct {
	e   int
	err error
}

// shift moves every cell of c by d.
func (c *levelContent) shift(d Coord) {
	for i := range c.nodes {
		c.nodes[i].pos = Coord{c.nodes[i].pos.X + d.X, c.nodes[i].pos.Y + d.Y}
	}
	for i := range c.paths {
		moved := make([]piece, len(c.paths[i].path))
		for k, p := range c.paths[i].path {
			p.at = Coord{p.at.X + d.X, p.at.Y + d.Y}
			moved[k] = p
		}
		c.paths[i].path = moved
	}
	for i := range c.frames {
		c.frames[i].pos = Coord{c.frames[i].pos.X + d.X, c.frames[i].pos.Y + d.Y}
	}
}

// freeRing is the distance from a group's frame to the box around its
// content, in cells, the frame's own cell included.
const freeRing = 2

// layoutLevel lays out group gi (-1: the whole graph) from its direct
// members and its child groups, each laid out first as a block of fixed
// size. Edges between two direct members are routed here; edges that
// reach into a child block count for placement only and are routed at the
// end, across the frames, by layoutGroups.
func layoutLevel(m graphmodel.Model, tree []groupInfo, in []int, gi int) levelContent {
	var members, children []int
	if gi < 0 {
		for n, x := range in {
			if x < 0 {
				members = append(members, n)
			}
		}
		for c, t := range tree {
			if t.parent < 0 {
				children = append(children, c)
			}
		}
	} else {
		members, children = tree[gi].direct, tree[gi].children
	}
	blocks := make([]levelContent, len(children))
	for k, c := range children {
		blocks[k] = layoutLevel(m, tree, in, c)
	}

	// The level as a model: members, then one node per child block.
	sub := graphmodel.Model{Direction: m.Direction}
	local := map[int]int{} // lookup only: global node → local node
	for _, n := range members {
		local[n] = len(sub.Nodes)
		sub.Nodes = append(sub.Nodes, m.Nodes[n])
	}
	blockOf := map[int]int{} // lookup only: child group → local node
	for _, c := range children {
		blockOf[c] = len(sub.Nodes)
		sub.Nodes = append(sub.Nodes, graphmodel.Node{ID: m.Groups[c].ID})
	}
	mapNode := func(n int) (int, bool) {
		if l, ok := local[n]; ok {
			return l, true
		}
		// The child of this level whose subtree holds n.
		for x := in[n]; x >= 0; x = tree[x].parent {
			if tree[x].parent == gi {
				l, ok := blockOf[x]
				return l, ok
			}
		}
		return 0, false
	}
	var global []int // local edge → global edge
	var route []bool
	for e, me := range m.Edges {
		from, okf := mapNode(me.From)
		to, okt := mapNode(me.To)
		_, df := local[me.From]
		_, dt := local[me.To]
		if !okf || !okt || from == to && !(df && dt) {
			continue // outside this level, or inside one child block
		}
		le := me
		le.From, le.To = from, to
		sub.Edges = append(sub.Edges, le)
		global = append(global, e)
		route = append(route, df && dt)
	}

	g := newEngine(sub)
	seen := map[int]bool{} // lookup only: global edges in this level
	for _, e := range global {
		seen[e] = true
	}
	for e, me := range m.Edges {
		if seen[e] {
			continue
		}
		for _, n := range [2]int{me.From, me.To} {
			if l, ok := local[n]; ok {
				g.nodes[l].outer++
			}
		}
	}
	for k, c := range children {
		nd := &g.nodes[blockOf[c]]
		nd.fixed, nd.cx, nd.cy = true, blocks[k].cx, blocks[k].cy
	}
	for le := range g.edges {
		g.edges[le].route = route[le]
	}
	if len(sub.Edges) == 0 {
		g.placeRow()
	} else {
		g.layoutGrid()
	}

	var out levelContent
	for _, n := range members {
		nd := g.nodes[local[n]]
		out.nodes = append(out.nodes, placedNode{n, nd.pos, nd.cx, nd.cy})
	}
	for k, c := range children {
		b := blocks[k]
		b.shift(g.nodes[blockOf[c]].pos)
		out.nodes = append(out.nodes, b.nodes...)
		out.paths = append(out.paths, b.paths...)
		out.frames = append(out.frames, b.frames...)
		out.failed = append(out.failed, b.failed...)
	}
	for le, e := range global {
		switch {
		case !route[le]:
		case g.edges[le].path != nil:
			out.paths = append(out.paths, placedPath{e, g.edges[le].path})
		default:
			out.failed = append(out.failed, placedFailure{e, g.run.failed[le]})
		}
	}
	if gi < 0 {
		return out
	}

	// The block: what was placed, a ring of free cells, the frame.
	lo, hi, ok := g.bounds()
	if !ok {
		lo, hi = Coord{-1, -1}, Coord{1, 1}
	}
	// bounds grows the content by one cell; one more makes the free ring
	// two cells wide, room for the edges that leave the group.
	out.shift(Coord{freeRing - lo.X, freeRing - lo.Y})
	out.cx, out.cy = hi.X-lo.X+1+2*freeRing, hi.Y-lo.Y+1+2*freeRing
	out.frames = append([]frame{{group: gi, cx: out.cx, cy: out.cy}}, out.frames...)
	return out
}

// placeRow places the nodes of a level without edges in a row across the
// flow, in index order, one free cell apart: the shape upstream draws for
// a group of unconnected members.
func (g *engine) placeRow() {
	g.grow()
	at := Coord{}
	for n := range g.nodes {
		g.placeAt(n, at)
		if g.flow == south || g.flow == north {
			at.X += g.nodes[n].cx + 1
		} else {
			at.Y += g.nodes[n].cy + 1
		}
	}
}

// layoutGroups lays out a model with groups: every level inside out, then
// one engine for the whole graph holding every node, frame and path, in
// which the edges into and out of groups are routed in index order.
func layoutGroups(m graphmodel.Model) *engine {
	tree, in := groupTree(m)
	content := layoutLevel(m, tree, in, -1)

	g := newEngine(m)
	g.groups, g.nodeGroup = tree, in
	g.run.failed = make([]error, len(g.edges))
	for _, pn := range content.nodes {
		nd := &g.nodes[pn.n]
		nd.cx, nd.cy, nd.fixed = pn.cx, pn.cy, true
		g.placeAt(pn.n, pn.pos)
	}
	// Frames outer first, so the inside of a nested group is its own.
	for _, f := range content.frames {
		g.frames = append(g.frames, f)
		right, bottom := f.pos.X+f.cx-1, f.pos.Y+f.cy-1
		for y := f.pos.Y; y <= bottom; y++ {
			for x := f.pos.X; x <= right; x++ {
				c := Coord{x, y}
				var side Sides
				switch {
				case (x == f.pos.X || x == right) && (y == f.pos.Y || y == bottom):
					side = north | east | south | west
				case y == f.pos.Y:
					side = north
				case y == bottom:
					side = south
				case x == f.pos.X:
					side = west
				case x == right:
					side = east
				}
				if side != 0 {
					g.cells[c] = cell{node: -1, pieces: [2]pieceRef{noPiece, noPiece}, border: side, group: f.group}
				} else {
					g.interior[c] = f.group
				}
			}
		}
	}
	for _, pp := range content.paths {
		g.addPath(pp.e, pp.path)
	}
	for _, f := range content.failed {
		g.run.failed[f.e] = f.err
	}
	for e := range g.edges {
		if g.edges[e].path == nil && g.run.failed[e] == nil {
			g.run.failed[e] = g.trace(e)
		}
	}
	return g
}
