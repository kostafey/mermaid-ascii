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
	root     int // the node the first chain starts at, -1 before chains
}

type node struct {
	rank  int // §3.2: longest path from a source, 0 for sources
	chain int // chain index, -1
	next  int // next node in its chain, -1
}

type edge struct {
	from, to      int
	bidirectional bool // drawn with heads at both ends: followed both ways by chains
	constraint    bool // counted by ranks and followed by chains
}

func newEngine(m graphmodel.Model) *engine {
	g := &engine{
		m:        m,
		nodes:    make([]node, len(m.Nodes)),
		edges:    make([]edge, len(m.Edges)),
		incident: make([][]int, len(m.Nodes)),
		root:     -1,
	}
	for i := range g.nodes {
		g.nodes[i] = node{chain: -1, next: -1}
	}
	for i, e := range m.Edges {
		g.edges[i] = edge{
			from:          e.From,
			to:            e.To,
			bidirectional: e.Tail != graphmodel.HeadNone,
			constraint:    true,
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
