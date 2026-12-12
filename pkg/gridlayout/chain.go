// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Layout/Chain.pm (new, add_node,
// length, nodes, merge) and Layout.pm (_find_chains, _follow_chain).

package gridlayout

import (
	"cmp"
	"slices"
)

// chain is a path of nodes start → … → end linked by node.next; a chain's
// nodes are placed one after another along the flow (ALGORITHM.md §3).
// A chain emptied by a merge has start and end -1 and is skipped.
type chain struct {
	start, end int
	len        int
	done       bool // its actions are queued (§4)
}

func (g *engine) newChain(start int) int {
	g.chains = append(g.chains, chain{start: start, end: start, len: 1})
	c := len(g.chains) - 1
	g.nodes[start].chain, g.nodes[start].next = c, -1
	return c
}

// addNode appends n to chain c.
func (g *engine) addNode(c, n int) {
	ch := &g.chains[c]
	g.nodes[ch.end].next = n
	ch.end = n
	ch.len++
	g.nodes[n].chain, g.nodes[n].next = c, -1
}

// lengthFrom is the number of nodes from n to the end of its chain.
func (g *engine) lengthFrom(n int) int {
	l := 0
	for ; n >= 0; n = g.nodes[n].next {
		l++
	}
	return l
}

// chainNodes are the nodes of chain c in order.
func (g *engine) chainNodes(c int) []int {
	var out []int
	for n := g.chains[c].start; n >= 0; n = g.nodes[n].next {
		out = append(out, n)
	}
	return out
}

// merge appends the nodes of chain other from where on to chain c,
// stopping before the first node already in c.
//
// Graph::Easy leaves other pointing into c and keeps its old length when
// where is not other's start (ALGORITHM.md §3); here other ends before
// where and both lengths are counted again, so every node is in exactly
// one chain's list.
func (g *engine) merge(c, other, where int) {
	if c == other {
		return
	}
	if where < 0 || g.nodes[where].chain != other {
		where = g.chains[other].start
	}
	before := -1
	for n := g.chains[other].start; n != where; n = g.nodes[n].next {
		before = n
	}

	g.nodes[g.chains[c].end].next = where
	last := where
	for n := where; n >= 0; {
		g.nodes[n].chain = c
		last = n
		next := g.nodes[n].next
		if next >= 0 && g.nodes[next].chain == c { // points back into c
			g.nodes[n].next = -1
			break
		}
		n = next
	}
	g.chains[c].end = last
	g.chains[c].len = g.lengthFrom(g.chains[c].start)

	if before < 0 {
		g.chains[other] = chain{start: -1, end: -1}
		return
	}
	g.nodes[before].next = -1
	g.chains[other].end = before
	g.chains[other].len = g.lengthFrom(g.chains[other].start)
}

// findChains covers every node with chains, starting them in the order of
// _find_chains: rank, then nodes without predecessors first, then index
// where Graph::Easy uses the name (ALGORITHM.md §12, item 7). The first
// node in that order is the root.
func (g *engine) findChains() {
	g.chains = g.chains[:0]
	for i := range g.nodes {
		g.nodes[i].chain, g.nodes[i].next = -1, -1
	}
	order := make([]int, len(g.nodes))
	for i := range order {
		order[i] = i
	}
	pred := func(n int) int {
		if g.hasPredecessors(n) {
			return 1
		}
		return 0
	}
	slices.SortFunc(order, func(a, b int) int {
		if c := cmp.Compare(g.nodes[a].rank, g.nodes[b].rank); c != 0 {
			return c
		}
		if c := cmp.Compare(pred(a), pred(b)); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	g.root = -1
	if len(order) > 0 {
		g.root = order[0]
	}
	onBranch := make([]bool, len(g.nodes))
	done := 0
	for _, n := range order {
		if done >= len(g.nodes) {
			break
		}
		if g.nodes[n].chain < 0 {
			done += g.followChain(n, onBranch)
		}
	}
}

// followChain starts a chain at start and extends it along the flow:
// straight on while there is one successor not in a chain yet; at a fork
// it follows every successor (recursing) and merges the longest chain
// found behind them, the first by index on a tie (ALGORITHM.md §12, item
// 8), unless that would take the root. It returns the number of nodes it
// put into chains. onBranch marks the nodes of the current recursion,
// which a chain must not loop back into.
func (g *engine) followChain(start int, onBranch []bool) int {
	g.newChain(start)
	done := 1
	for n := start; ; {
		onBranch[n] = true
		c := g.nodes[n].chain
		suc := g.chainSuccessors(n, c, onBranch)
		if len(suc) == 1 && g.nodes[suc[0]].chain < 0 {
			g.addNode(c, suc[0])
			done++
			onBranch[n] = false
			n = suc[0]
			continue
		}
		best, bestLen := -1, -1
		for _, s := range suc {
			if g.nodes[s].chain < 0 {
				done += g.followChain(s, onBranch)
			}
			sc := g.nodes[s].chain
			if sc == c {
				continue
			}
			if g.chains[sc].len > bestLen {
				best, bestLen = s, g.chains[sc].len
			}
		}
		// A recursion may have taken chain c over from its start; Graph::Easy
		// then merges into the emptied chain and leaves the nodes without a
		// chain start. Here nothing is merged.
		if best >= 0 && best != g.root && g.chains[c].start >= 0 {
			g.merge(c, g.nodes[best].chain, best)
		}
		onBranch[n] = false
		return done
	}
}

// chainSuccessors are the nodes a chain may continue to from n: along the
// edges at n (against the direction too for a bidirectional edge), not
// self-loops, not constraint=false edges, not into the current branch or
// into chain c; distinct, by index.
func (g *engine) chainSuccessors(n, c int, onBranch []bool) []int {
	var out []int
	seen := map[int]bool{} // lookup only
	for _, i := range g.incident[n] {
		e := g.edges[i]
		if e.from == e.to || !e.constraint {
			continue
		}
		to := e.to
		if e.bidirectional && to == n {
			to = e.from
		}
		if to == n || onBranch[to] || g.nodes[to].chain == c || seen[to] {
			continue
		}
		seen[to] = true
		out = append(out, to)
	}
	slices.Sort(out)
	return out
}
