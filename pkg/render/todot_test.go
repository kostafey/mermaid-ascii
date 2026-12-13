// SPDX-License-Identifier: GPL-2.0-or-later

package render

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/dot"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// modelText writes what a model says for the drawing, leaving out source
// lines, group ids, classes and fallback marks.
func modelText(m graphmodel.Model) string {
	var b strings.Builder
	fmt.Fprintf(&b, "dir %d\n", m.Direction)
	for _, n := range m.Nodes {
		label := n.Label
		if len(label) == 0 {
			label = []string{n.ID}
		}
		fmt.Fprintf(&b, "node %q %q\n", n.ID, label)
	}
	for _, e := range m.Edges {
		fmt.Fprintf(&b, "edge %d %d %q stroke=%d head=%d tail=%d hidden=%v noconstraint=%v\n",
			e.From, e.To, graphmodel.EdgeLabelLines(e.Label), e.Stroke, e.Head, e.Tail, e.Hidden, e.NoConstraint)
	}
	for _, g := range m.Groups {
		label := g.Label
		if strings.Join(label, "") == "" {
			label = nil
		}
		fmt.Fprintf(&b, "group %q parent=%d members=%v\n", label, g.Parent, g.Members)
	}
	for _, s := range m.Hints.SameRank {
		fmt.Fprintf(&b, "same-rank %v %d\n", s.Nodes, s.Place)
	}
	for _, o := range m.Hints.Order {
		fmt.Fprintf(&b, "order %v\n", o.Nodes)
	}
	for _, p := range m.Hints.Beside {
		fmt.Fprintf(&b, "beside %d %d\n", p.A, p.B)
	}
	return b.String()
}

// toDOTDiffers are the corpus graphs whose DOT is read back as another
// model, and why: what DOT says only approximately (dot-approximation).
var toDOTDiffers = map[string]string{
	"grapheasy/testdata/graph-easy/6_ranks.txt": "rank: 0 on two nodes, a rank=same set in DOT, which also orders them",
}

// TestToDOTRoundTrip writes every graph of the corpora as DOT (--to dot)
// and reads the DOT back: the model must be the same, and the drawing
// byte for byte, at the natural width and at 80 columns.
func TestToDOTRoundTrip(t *testing.T) {
	var files []string
	for _, pattern := range []string{
		"../gridlayout/testdata/cases/*.mmd",
		"../gridlayout/testdata/graph-easy/*.mmd",
		"../dot/testdata/cases/*.dot",
		"../dot/testdata/graph-easy/*.dot",
		"../dot/testdata/skill/*.dot",
		"../grapheasy/testdata/graph-easy/*.txt",
	} {
		more, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, more...)
	}
	from := map[string]string{".mmd": "mermaid", ".dot": "dot", ".txt": "graph-easy"} // lookup only
	written, unread := 0, 0
	for _, path := range files {
		name := strings.TrimPrefix(path, "../")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			config := func(syntax, to string, width int) *diagram.Config {
				c := diagram.DefaultConfig()
				c.Layout, c.PaddingYDefault, c.From, c.To, c.MaxWidth = "easy", true, syntax, to, width
				return c
			}
			w := Run(string(src), config(from[filepath.Ext(path)], "dot", 0))
			if w.Exit == ExitSyntax {
				unread++
				return
			}
			if w.Exit != ExitOK {
				t.Fatalf("exit %d: %v", w.Exit, w.Diagnostics)
			}
			written++
			back, diags, err := dot.Parse(w.Output)
			if err != nil {
				t.Fatalf("%v\n%s", err, w.Output)
			}
			for _, d := range diags {
				t.Errorf("reading the DOT back: %s: %s", d.Code, d.Message)
			}
			why, differs := toDOTDiffers[name]
			same := modelText(w.Model) == modelText(back.Model)
			switch {
			case differs && same:
				t.Errorf("listed as read back otherwise (%s), but it is the same", why)
			case differs:
				if len(w.Diagnostics) == 0 {
					t.Errorf("read back otherwise (%s), with no dot-approximation", why)
				}
			case !same:
				t.Fatalf("read back otherwise:\n%s\nwritten:\n%s\nread back:\n%s", w.Output, modelText(w.Model), modelText(back.Model))
			}
			for _, width := range []int{0, 80} {
				a := Run(string(src), config(from[filepath.Ext(path)], "drawing", width))
				b := Run(w.Output+"\n", config("dot", "drawing", width))
				if a.Exit != b.Exit || a.Output != b.Output {
					t.Errorf("max-width %d: drawn otherwise from the DOT (exit %d, %d)\nsource:\n%s\nDOT:\n%s", width, a.Exit, b.Exit, a.Output, b.Output)
				}
			}
		})
	}
	t.Logf("%d graphs written as DOT and read back, %d not read", written, unread)
}

func TestToDOT(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"Graph::Easy", `graph { label: Trip; }
[ Bonn ] -- train --> [ Berlin ]
( Ostsee: [ Kiel ] [ Rostock ] )
[ Berlin ] ..> [ Rostock ], [ Kiel ]
[ Kiel ] -> { arrowshape: x; } [ X ]
[ Kiel ] <=> [ Y "q" ]
[ ] -- [ Z\n1 ]
[ a ], [ b ] { rank: same; }`, `digraph {
  rankdir=LR
  label="Trip"
  labelloc=t
  node [shape=box]

  Bonn
  Berlin
  Kiel
  Rostock
  X
  "Y \"q\""
  "#12" [label=" "]
  "Z\n1" [label="Z\n1"]
  a
  b

  subgraph "cluster_Ostsee:" {
    label="Ostsee:"
    Kiel
    Rostock
  }

  { rank=same; a; b }

  Bonn -> Berlin [label="train"]
  Berlin -> Rostock [style=dashed]
  Berlin -> Kiel [style=dashed]
  Kiel -> X [arrowhead=tee]
  Kiel -> "Y \"q\"" [style=bold, dir=both]
  "#12" -> "Z\n1" [dir=none]
}`},
		{"undirected", "[ a ] -- [ b ] -- [ c ]", `graph {
  rankdir=LR
  node [shape=box]

  a
  b
  c

  a -- b
  b -- c
}`},
		{"Mermaid", `---
title: Deploy
---
graph TD
  subgraph outer [Outer]
    subgraph inner [Inner]
      a[Build & test] --o b
    end
    c
  end
  a -.->|ok| c
  c ==> d
  d <--> a
  d --x e
%% @same-rank b c
%% @order c b`, `digraph {
  label="Deploy"
  labelloc=t
  node [shape=box]

  a [label="Build &amp; test"]
  b
  c
  d
  e

  subgraph cluster_outer {
    label="Outer"
    c
    subgraph cluster_inner {
      label="Inner"
      a
      b
    }
  }

  subgraph cluster_outer {
    { rank=same; c; b }
  }

  a -> b [arrowhead=odot]
  a -> c [label="ok", style=dashed]
  c -> d [style=bold]
  d -> a [dir=both]
  d -> e [arrowhead=tee]
}`},
		{"hints DOT says otherwise", "graph LR\n  a --> b\n  a --> c\n%% @beside b c\n%% @order b c", `digraph {
  rankdir=LR
  node [shape=box]

  a
  b
  c

  { rank=same; b; c }

  a -> b
  a -> c
  b -> c [style=invis]
}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := diagram.DefaultConfig()
			c.To = "dot"
			r := Run(tc.src, c)
			if r.Exit != ExitOK {
				t.Fatalf("exit %d: %v", r.Exit, r.Diagnostics)
			}
			if got := strings.TrimSuffix(r.Output, "\n"); got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestToDOTRejected(t *testing.T) {
	c := diagram.DefaultConfig()
	c.To = "dot"
	r := Run("sequenceDiagram\n  A->>B: hi", c)
	if r.Exit != ExitRejected || r.Output != "" {
		t.Errorf("exit %d, output %q; want exit %d and no output", r.Exit, r.Output, ExitRejected)
	}
	c.To = "svg"
	if err := c.Validate(); err == nil {
		t.Errorf("--to svg is accepted")
	}
}
