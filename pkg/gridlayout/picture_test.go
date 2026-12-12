// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout

import (
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// picture draws the grid for tests: a node's cells as the first letter of
// its ID, pieces with their line glyph, a crossing as ┼, a self-loop as
// @, a reserved cell as #, a free cell as a dot.
func (g *engine) picture() string {
	lo, hi, ok := g.bounds()
	if !ok {
		return ""
	}
	var b strings.Builder
	for y := lo.Y + 1; y < hi.Y; y++ {
		if y > lo.Y+1 {
			b.WriteByte('\n')
		}
		for x := lo.X + 1; x < hi.X; x++ {
			cl, ok := g.cells[Coord{x, y}]
			switch {
			case !ok:
				b.WriteByte('.')
			case cl.node >= 0:
				b.WriteString(g.m.Nodes[cl.node].ID[:1])
			case cl.pieces[0].edge < 0:
				b.WriteByte('#')
			case cl.pieces[1].edge >= 0:
				b.WriteString("┼")
			default:
				p := g.edges[cl.pieces[0].edge].path[cl.pieces[0].piece]
				if p.start != 0 && p.start == p.end && len(g.edges[cl.pieces[0].edge].path) == 1 {
					b.WriteByte('@') // a self-loop
				} else {
					b.WriteString(lineGlyph(p.sides, graphmodel.Solid, false))
				}
			}
		}
	}
	return b.String()
}
