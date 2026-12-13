// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout_test

import (
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graph"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
)

// TestSqueezeHugsGroups: after the squeeze a frame is one blank away from
// its content on every side, where the shared grid columns made the inner
// frames of 6_nested_groups 14 columns too wide, and a group under a
// longer chain that shares no edge with it as wide as the chain
// (8_align; DESIGN.md §3.10).
func TestSqueezeHugsGroups(t *testing.T) {
	for _, src := range []string{`graph LR
subgraph Outer
  E --> F
  subgraph Inner1 [In 1]
    A --> B
  end
  subgraph Inner2 [In 2]
    C --> D
  end
end
`, `graph LR
A --> B --> C --> D --> E
subgraph G [Group]
  X --> Y
end
`} {
		hugs(t, src)
	}
}

func hugs(t *testing.T, src string) {
	t.Helper()
	p0, err := graph.Parse(src, "cli")
	if err != nil {
		t.Fatal(err)
	}
	m := p0.Model()
	text, unrouted, _ := check(t, m)
	if unrouted > 0 {
		t.Fatalf("%d edges unrouted", unrouted)
	}
	p, _ := gridlayout.Easy{}.Place(m, options)
	for gi, g := range m.Groups {
		var in []graphmodel.Rect
		for _, n := range g.Members {
			in = append(in, p.Nodes[n].Rect)
		}
		for ci, c := range m.Groups {
			if c.Parent == gi {
				in = append(in, p.Groups[ci].Rect)
			}
		}
		left, top, right, bottom := in[0].X, in[0].Y, in[0].X+in[0].W, in[0].Y+in[0].H
		for _, r := range in[1:] {
			left, top = min(left, r.X), min(top, r.Y)
			right, bottom = max(right, r.X+r.W), max(bottom, r.Y+r.H)
		}
		r := p.Groups[gi].Rect
		if r.X != left-2 || r.Y != top-2 || r.X+r.W != right+2 || r.Y+r.H != bottom+2 {
			t.Errorf("group %s: frame %+v, content from (%d,%d) to (%d,%d)\n%s", g.ID, r, left, top, right, bottom, text)
		}
	}
}
