// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Layout.pm: _layout (building the
// action stack) and Layout/Chain.pm: layout.

package gridlayout

import (
	"cmp"
	"slices"
)

type actionKind uint8

const (
	actPlace actionKind = iota // place node anywhere (Graph::Easy ACTION_NODE)
	actChain                   // place node next to parent (ACTION_CHAIN)
	actTrace                   // route edge (ACTION_TRACE)
)

// action is one entry of the queue (DESIGN.md §3.4). There is no SPLICE:
// groups are blocks placed like nodes (§5).
type action struct {
	kind   actionKind
	node   int // place, chain: the node
	parent int // chain: the node to place next to; -1 otherwise
	edge   int // trace: the edge; place, chain: the edge that led here, or -1
}

// queueBuilder tracks which nodes have an action and which edges a trace.
type queueBuilder struct {
	g      *engine
	q      []action
	queued []bool // node has a place or chain action (Graph::Easy's node _todo cleared)
	traced []bool // edge has a trace (edge _todo cleared)
}

func (b *queueBuilder) place(kind actionKind, n, parent, e int) {
	b.queued[n] = true
	b.q = append(b.q, action{kind: kind, node: n, parent: parent, edge: e})
}

func (b *queueBuilder) trace(e int) {
	if !b.g.edges[e].route {
		b.traced[e] = true // routed later, across a group frame (§5)
		return
	}
	if !b.traced[e] {
		b.traced[e] = true
		b.q = append(b.q, action{kind: actTrace, node: -1, parent: -1, edge: e})
	}
}

// buildQueue is the action queue of _layout: the root, then each chain
// (the root's first, then longer first, then by start index where
// Graph::Easy uses the name), then every node and its remaining edges.
// Graph::Easy sorts those edges by target name and leaves ties in hash
// order (ALGORITHM.md §12, item 1); here they go by target index, then
// edge index.
func (g *engine) buildQueue() []action {
	b := &queueBuilder{g: g, queued: make([]bool, len(g.nodes)), traced: make([]bool, len(g.edges))}
	for c := range g.chains {
		g.chains[c].done = false
	}
	if g.root >= 0 {
		b.place(actPlace, g.root, -1, -1)
	}
	var order []int
	for c, ch := range g.chains {
		if ch.start >= 0 {
			order = append(order, c)
		}
	}
	slices.SortFunc(order, func(a, c int) int {
		ra, rc := g.chains[a].start == g.root, g.chains[c].start == g.root
		if ra != rc {
			if ra {
				return -1
			}
			return 1
		}
		if l := cmp.Compare(g.chains[c].len, g.chains[a].len); l != 0 {
			return l
		}
		return cmp.Compare(g.chains[a].start, g.chains[c].start)
	})
	for _, c := range order {
		b.chainLayout(c, -1)
	}
	for n := range g.nodes {
		b.place(actPlace, n, -1, -1)
		for _, e := range g.byTarget(n) {
			b.trace(e)
		}
	}
	return b.q
}

// byTarget is the edges at n by target index, then edge index.
func (g *engine) byTarget(n int) []int {
	es := slices.Clone(g.incident[n])
	slices.SortStableFunc(es, func(a, b int) int { return cmp.Compare(g.edges[a].to, g.edges[b].to) })
	return es
}

// edgeFromTo is the first edge from a to b, -1 if none.
func (g *engine) edgeFromTo(a, b int) int {
	for _, i := range g.incident[a] {
		if g.edges[i].from == a && g.edges[i].to == b {
			return i
		}
	}
	return -1
}

// chainLayout queues chain c (Chain.pm layout): its nodes in order, the
// edges between neighbours, the other edges inside it shortest first, its
// self-loops, then for each node the chains its edges lead to, depth
// first. via is the edge that led to the chain, or -1.
func (b *queueBuilder) chainLayout(c, via int) {
	g := b.g
	if g.chains[c].done {
		return
	}
	g.chains[c].done = true
	nodes := g.chainNodes(c)

	if !b.queued[nodes[0]] {
		b.place(actPlace, nodes[0], -1, via)
	}
	for k := 1; k < len(nodes); k++ {
		if n, pre := nodes[k], nodes[k-1]; !b.queued[n] {
			b.place(actChain, n, pre, g.edgeFromTo(pre, n))
		}
	}
	for k := 1; k < len(nodes); k++ {
		pre, n := nodes[k-1], nodes[k]
		for _, e := range g.incident[pre] {
			if g.edges[e].to == n {
				b.trace(e)
			}
		}
	}

	// Edges inside the chain, by how many chain steps they span.
	pos := map[int]int{} // lookup only: node → place in the chain
	for k, n := range nodes {
		pos[n] = k
	}
	for _, n := range nodes {
		type span struct{ steps, edge int }
		var inner []span
		for _, e := range g.incident[n] {
			ed := g.edges[e]
			to, in := pos[ed.to]
			if ed.to == n || !in || b.traced[e] {
				continue
			}
			steps := to - pos[n]
			if steps < 0 {
				steps = -steps // backward: counted from the target to the source
			}
			inner = append(inner, span{steps, e})
		}
		slices.SortStableFunc(inner, func(a, c span) int { return cmp.Compare(a.steps, c.steps) })
		for _, s := range inner {
			b.trace(s.edge)
		}
	}
	for _, n := range nodes {
		for _, e := range g.incident[n] {
			if g.edges[e].from == n && g.edges[e].to == n {
				b.trace(e)
			}
		}
	}
	for _, n := range nodes {
		for _, e := range g.byTarget(n) {
			tc := g.nodes[g.edges[e].to].chain
			if tc < 0 || g.chains[tc].done {
				continue
			}
			b.chainLayout(tc, e)
			b.trace(e)
		}
	}
}
