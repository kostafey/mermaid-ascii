// SPDX-License-Identifier: GPL-2.0-or-later

// Replaces Graph::Easy 0.76, Layout.pm: _assign_ranks (DESIGN.md §3.2,
// decision Q2).

package gridlayout

// assignRanks gives every node the length of the longest path to it from
// a source, over the edges that count for ranks (not self-loops, not
// constraint=false), with back edges left out.
//
// Graph::Easy ranks by a walk whose heap ignores its comparator, which
// makes ranks depth-first (ALGORITHM.md §2, D1). Ranks only order chains
// and the neighbours tried in placement, and same-rank hints need real
// levels, so the longest path is used instead.
//
// Back edges are found by a depth-first search from the sources, then from
// every node not reached yet, each in index order: an edge to a node on
// the current search path is a back edge. The other edges form a DAG.
func (g *engine) assignRanks() {
	counts := func(i int) bool {
		e := g.edges[i]
		return e.from != e.to && e.constraint
	}
	const (
		unseen = iota
		onPath
		finished
	)
	state := make([]uint8, len(g.nodes))
	back := make([]bool, len(g.edges))
	var visit func(v int)
	visit = func(v int) {
		state[v] = onPath
		for _, i := range g.incident[v] {
			if e := g.edges[i]; e.from == v && counts(i) {
				switch state[e.to] {
				case unseen:
					visit(e.to)
				case onPath:
					back[i] = true
				}
			}
		}
		state[v] = finished
	}
	source := make([]bool, len(g.nodes))
	for v := range g.nodes {
		source[v] = true
	}
	for i, e := range g.edges {
		if counts(i) {
			source[e.to] = false
		}
	}
	for v := range g.nodes {
		if source[v] && state[v] == unseen {
			visit(v)
		}
	}
	for v := range g.nodes {
		if state[v] == unseen {
			visit(v)
		}
	}

	// Longest path over the DAG, in topological order.
	indegree := make([]int, len(g.nodes))
	for i, e := range g.edges {
		if counts(i) && !back[i] {
			indegree[e.to]++
		}
	}
	var queue []int
	for v := range g.nodes {
		g.nodes[v].rank = 0
		if indegree[v] == 0 {
			queue = append(queue, v)
		}
	}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, i := range g.incident[v] {
			e := g.edges[i]
			if e.from != v || !counts(i) || back[i] {
				continue
			}
			g.nodes[e.to].rank = max(g.nodes[e.to].rank, g.nodes[v].rank+1)
			if indegree[e.to]--; indegree[e.to] == 0 {
				queue = append(queue, e.to)
			}
		}
	}
}
