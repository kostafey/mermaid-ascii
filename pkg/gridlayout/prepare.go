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
// where a sink does not count the side the flow points to.
func (g *engine) grow() {
	for n := range g.nodes {
		nd := &g.nodes[n]
		if nd.fixed {
			continue
		}
		nd.cx, nd.cy = 1, 1
		ends, outgoing := nd.outer, nd.outer > 0
		for _, i := range g.incident[n] {
			e := g.edges[i]
			if e.from == n {
				outgoing = true
				ends++
			}
			if e.to == n {
				ends++
			}
			if e.from == e.to {
				ends--
			}
		}
		if ends < 4 {
			continue
		}
		size := [2]*int{&nd.cx, &nd.cy}
		if g.flow == east || g.flow == west {
			size = [2]*int{&nd.cy, &nd.cx}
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
			if free >= ends {
				break
			}
			*size[k%2] += 2
		}
	}
}
