// SPDX-License-Identifier: GPL-2.0-or-later

package dot_test

import (
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/render"
)

// TestRankHints draws DOT with each kind of hint (DESIGN.md §6.3) and
// requires every hint kept, checked on the drawing, with the checker
// passing: rank=same visibly holds in the drawing.
func TestRankHints(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"same", `digraph { a -> b; a -> c; c -> d; { rank=same; b; d } }`},
		{"same, in a named subgraph", `digraph { a -> b -> c; a -> d; subgraph s { rank=same; c d } }`},
		{"min", `digraph { a -> b -> c; x -> c; { rank=min; x } }`},
		{"source", `digraph { a -> b -> c -> d; e -> d; { rank=source; a; e } }`},
		{"max", `digraph { a -> b -> c -> d; a -> e; { rank=max; e } }`},
		{"sink", `digraph { rankdir=LR; a -> b -> c; a -> e; { rank=sink; e } }`},
		{"invisible edge beside", `digraph { a -> b; c -> d; { rank=same; b -> d [style=invis] } }`},
		{"constraint=false", `digraph { a -> b -> c; c -> a [constraint=false]; a -> c [constraint=false] }`},
		{"in a cluster", `digraph { subgraph cluster_x { label=X; a -> b; a -> c; c -> d; { rank=same; b; d } } }`},
		{"bottom to top", `digraph { rankdir=BT; a -> b; a -> c; c -> d; { rank=same; b; d }; { rank=min; a } }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := diagram.NewTestConfig(false, "cli")
			c.Verify = true
			c.PaddingYDefault = true
			r := render.Run(tc.src, c)
			if r.Exit != render.ExitOK {
				t.Errorf("exit %d\n%s", r.Exit, r.Text())
			}
			for _, d := range r.Diagnostics {
				if d.Severity != graphmodel.Info {
					t.Errorf("%s\n%s", strings.TrimSpace(r.Text()), r.Output)
					break
				}
			}
		})
	}
}
