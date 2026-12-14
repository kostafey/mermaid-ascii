// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Node.pm: _grow (without ports, which
// neither syntax has).

package gridlayout

// grow sizes every node in cells: a node with four or more edge ends
// becomes a block, so that every edge gets a port of its own (DESIGN.md
// §3.1, decision Q1). A self-loop counts once. The block grows by two
// cells at a time, alternating, starting across the flow, until the free
// ports suffice:
//
//	free = Σ north, south: 1 + cx/2  +  Σ east, west: 1 + cy/2
//
// where a sink does not count the side the flow points to. A node with
// edges routed late keeps one free port more (slack).
//
// Not in Graph::Easy (fan): top to bottom or bottom to top, a node with
// four edges out or more first grows across the flow until the side the
// flow leaves by has a port for each. The alternating growth gives that
// side two or three ports, so the other children went beside the node
// and above it, against the flow: r -> {a b c d e f g} came out as a
// star, with g above r. Left to right the same rule made tall boxes with
// empty rows, a row of a grown node taking three lines at least
// (4_nodes_6_edges, 7_star): there the growth stays Graph::Easy's.
func (g *engine) grow() {
	for n := range g.nodes {
		nd := &g.nodes[n]
		if nd.fixed {
			continue
		}
		nd.cx, nd.cy = 1, 1
		ends, outgoing := nd.outer, nd.outer > 0
		late := nd.outer > 0
		outs := 0 // edges to other nodes
		for _, i := range g.incident[n] {
			e := g.edges[i]
			if e.hidden {
				continue // it takes no port
			}
			late = late || !e.route
			if e.from == n {
				outgoing = true
				ends++
			}
			if e.to == n {
				ends++
			}
			if e.from == e.to {
				ends--
			} else if e.from == n {
				outs++
			}
		}
		if ends+slack(late) < 4 {
			continue
		}
		size := [2]*int{&nd.cx, &nd.cy}
		if g.flow == east || g.flow == west {
			size = [2]*int{&nd.cy, &nd.cx}
		}
		// Top to bottom or bottom to top, a node with four edges out or
		// more first grows across the flow until the side the flow leaves
		// by has a port for each (fan).
		if (g.flow == south || g.flow == north) && outs >= 4 {
			for 1+*size[0]/2 < outs {
				*size[0] += 2
			}
		}
		for k := 0; ; k++ {
			free := 0
			for _, side := range [4]Sides{north, south, east, west} {
				if !outgoing && side == g.flow {
					continue
				}
				if side == north || side == south {
					free += 1 + nd.cx/2
				} else {
					free += 1 + nd.cy/2
				}
			}
			if free >= ends+slack(late) {
				break
			}
			*size[k%2] += 2
		}
	}
}

// slack is the free port a node keeps beyond its edge ends when some of
// its edges are routed late, across a group frame (DESIGN.md §5): those
// find the node's other ports taken by edges routed before, and a port it
// shares with a neighbour reserved for that one.
func slack(late bool) int {
	if late {
		return 1
	}
	return 0
}
