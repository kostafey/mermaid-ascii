// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout

import (
	"slices"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// engine holds one layout run: records by index, in Model order
// (DESIGN.md §2.1). Phases are methods over these records; none reads
// source text.
type engine struct {
	m      graphmodel.Model
	nodes  []node
	edges  []edge
	chains []chain
	// incident lists every edge at a node, in and out, by edge index:
	// Graph::Easy's node.edges in ord_values order with ids replaced by
	// indexes (ALGORITHM.md §12, item 4).
	incident [][]int
	root     int   // the node the first chain starts at, -1 before chains
	flow     Sides // the direction of the graph: south for TB, east for LR...

	cells    map[Coord]cell // lookup only
	reserved []Coord        // cells taken for good (reserve)
	// Groups (§5): their frames, the innermost group whose inside holds a
	// cell, and the group tree.
	frames    []frame
	interior  map[Coord]int // lookup only
	groups    []groupInfo
	nodeGroup []int // innermost group of each node, -1
	log       []undo
	queue     []action
	run       runState
	// cancel, when set, is asked during long searches whether to stop
	// (the deadline, DESIGN.md §8).
	cancel func() bool
	// guard sets a toll on the free cells beside nodes that wait for
	// edges (portTolls).
	guard bool
}

type node struct {
	cx, cy int   // size in cells (§3.1)
	pos    Coord // top-left cell, if placed
	placed bool
	rank   int  // §3.2: longest path from a source, 0 for sources
	chain  int  // chain index, -1
	next   int  // next node in its chain, -1
	try    int  // viable positions to skip when placing (§3.5, §3.6)
	fixed  bool // a group block: its size is given, not grown
	// outer is the number of edges at the node that this layout does not
	// see: a group member's edges out of the group, routed later (§5).
	// They count for growth and reserved ports.
	outer int
}

type edge struct {
	from, to      int
	bidirectional bool // drawn with heads at both ends: followed both ways by chains
	constraint    bool // counted by ranks and followed by chains
	route         bool // traced at this level; an edge into a group block is routed later (§5)
	hidden        bool // counted for placement, never routed (DESIGN.md §6)
	path          []piece
}

func newEngine(m graphmodel.Model) *engine {
	g := &engine{
		m:        m,
		nodes:    make([]node, len(m.Nodes)),
		edges:    make([]edge, len(m.Edges)),
		incident: make([][]int, len(m.Nodes)),
		root:     -1,
		flow:     flowOf(m.Direction),
		cells:    map[Coord]cell{},
		interior: map[Coord]int{},
		guard:    true,
	}
	for i := range g.nodes {
		g.nodes[i] = node{cx: 1, cy: 1, chain: -1, next: -1}
	}
	for i, e := range m.Edges {
		g.edges[i] = edge{
			from:          e.From,
			to:            e.To,
			bidirectional: e.Tail != graphmodel.HeadNone,
			constraint:    !e.NoConstraint,
			route:         !e.Hidden,
			hidden:        e.Hidden,
		}
		g.incident[e.From] = append(g.incident[e.From], i)
		if e.To != e.From {
			g.incident[e.To] = append(g.incident[e.To], i)
		}
	}
	return g
}

// successors are the distinct nodes n has edges to, self-loops included,
// by node index (Node.pm successors, with indexes for ids).
func (g *engine) successors(n int) []int {
	var out []int
	seen := map[int]bool{} // lookup only
	for _, i := range g.incident[n] {
		if e := g.edges[i]; e.from == n && !seen[e.to] {
			seen[e.to] = true
			out = append(out, e.to)
		}
	}
	slices.Sort(out)
	return out
}

// hasPredecessors reports an edge into n, a self-loop included
// (Node.pm has_predecessors).
func (g *engine) hasPredecessors(n int) bool {
	for _, i := range g.incident[n] {
		if g.edges[i].to == n {
			return true
		}
	}
	return false
}

// flowOf is Graph::Easy's flow for a direction: TB flows south, LR east,
// BT north, RL west.
func flowOf(d graphmodel.Direction) Sides {
	switch d {
	case graphmodel.LR:
		return east
	case graphmodel.BT:
		return north
	case graphmodel.RL:
		return west
	default:
		return south
	}
}

// turnLeft is the direction 90 degrees counter-clockwise of s (Graph::Easy
// _shift(-90)).
func turnLeft(s Sides) Sides {
	switch s {
	case north:
		return west
	case west:
		return south
	case south:
		return east
	default:
		return north
	}
}
