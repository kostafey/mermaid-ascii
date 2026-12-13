// SPDX-License-Identifier: GPL-2.0-or-later

package dot

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// describe writes a parsed graph one item per line: the direction, the
// title, nodes with their label lines, edges as tail, stroke and head
// (`a --> b`, `a <..o b`), groups with their parent and members.
func describe(g Graph) string {
	m := g.Model
	var b strings.Builder
	fmt.Fprintf(&b, "dir %s\n", m.Direction)
	if g.Title != nil {
		fmt.Fprintf(&b, "title %s\n", strings.Join(g.Title, "|"))
	}
	for _, n := range m.Nodes {
		fmt.Fprintf(&b, "node %s: %s\n", n.ID, strings.Join(n.Label, "|"))
	}
	heads := map[graphmodel.Head]string{graphmodel.HeadNone: "", graphmodel.HeadArrow: ">", graphmodel.HeadCircle: "o", graphmodel.HeadCross: "x"}
	for _, e := range m.Edges {
		tail := heads[e.Tail]
		if tail == ">" {
			tail = "<"
		}
		line := [...]string{"--", "..", "=="}[e.Stroke]
		fmt.Fprintf(&b, "edge %s %s%s%s %s", m.Nodes[e.From].ID, tail, line, heads[e.Head], m.Nodes[e.To].ID)
		if e.Label != "" {
			fmt.Fprintf(&b, ": %s", strings.ReplaceAll(e.Label, "\n", "|"))
		}
		if e.Hidden {
			b.WriteString(" (hidden)")
		}
		if e.NoConstraint {
			b.WriteString(" (no constraint)")
		}
		b.WriteString("\n")
	}
	ids := func(ns []int) string {
		var out []string
		for _, n := range ns {
			out = append(out, m.Nodes[n].ID)
		}
		return strings.Join(out, " ")
	}
	for _, s := range m.Hints.SameRank {
		fmt.Fprintf(&b, "same-rank%s %s (line %d)\n", [...]string{"", " first", " last"}[s.Place], ids(s.Nodes), s.Line)
	}
	for _, p := range m.Hints.Beside {
		fmt.Fprintf(&b, "beside %s %s (line %d)\n", m.Nodes[p.A].ID, m.Nodes[p.B].ID, p.Line)
	}
	for _, l := range m.Hints.Order {
		fmt.Fprintf(&b, "order %s (line %d)\n", ids(l.Nodes), l.Line)
	}
	for _, gr := range m.Groups {
		var names []string
		for _, n := range gr.Members {
			names = append(names, m.Nodes[n].ID)
		}
		parent := "-"
		if gr.Parent >= 0 {
			parent = m.Groups[gr.Parent].ID
		}
		fmt.Fprintf(&b, "group %s (%s) in %s: %s\n", gr.ID, strings.Join(gr.Label, "|"), parent, strings.Join(names, " "))
	}
	return b.String()
}

func TestParse(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"empty", `digraph {}`, "dir TB\n"},
		{"strict, name, comments", "strict/*x*/digraph/*y*/ G { // z\n# w\n a -> b }", `
dir TB
node a: a
node b: b
edge a --> b`},
		{"undirected", `graph { a -- b -- c }`, `
dir TB
node a: a
node b: b
node c: c
edge a -- b
edge b -- c`},
		{"keywords in any case", `STRICT DIGRAPH "graph" { EDGE [label=foo] SUBGRAPH cluster_me { a -> b } }`, `
dir TB
node a: a
node b: b
edge a --> b: foo
group cluster_me () in -: a b`},
		{"rankdir and title", "digraph G { rankdir=LR; label=\"Map of \\G\\nsecond\" a }", `
dir LR
title Map of G|second
node a: a`},
		{"rankdir in graph [...]", `digraph { graph [rankdir=bt] a }`, `
dir BT
node a: a`},
		{"expansion: tails outer, heads inner", `digraph { {a b} -> {c d} }`, `
dir TB
node a: a
node b: b
node c: c
node d: d
edge a --> c
edge a --> d
edge b --> c
edge b --> d`},
		{"chain through a subgraph", `digraph { a -> {b c} -> d }`, `
dir TB
node a: a
node b: b
node c: c
node d: d
edge a --> b
edge a --> c
edge b --> d
edge c --> d`},
		{"edges inside an operand come first", `digraph { {x -> y} -> z }`, `
dir TB
node x: x
node y: y
node z: z
edge x --> y
edge x --> z
edge y --> z`},
		{"scoped defaults", `digraph {
  node [label="N:\N"] a
  { node [label="inner"] b }
  c
  b -> c
}`, `
dir TB
node a: N:a
node b: inner
node c: N:c
edge b --> c`},
		{"defaults apply when a node is created", `digraph { a; node [label=x]; a; b }`, `
dir TB
node a: a
node b: x`},
		{"node statement attributes", `digraph { a [label="A"]; a [label="B"] }`, `
dir TB
node a: B`},
		{"label escapes", `digraph G {
  a [label="one\ntwo\lthree\r"]
  b [label=""]
  c [label="back\\slash \q"]
  d [label="R&amp;D &lt;b&gt;"]
  e [label="\N in \G\n\n"]
  a -> b [label="\E \T \H"]
}`, `
dir TB
node a: one|two|three
node b: b
node c: back\slash q
node d: R&D <b>
node e: e in G|
edge a --> b: a->b a b`},
		{"continuation and concatenation", "digraph { a [label=\"x\\\ny\" + \"z\"] \"p\" + \"q\" }", `
dir TB
node a: xyz
node pq: pq`},
		{"quotes and backslashes", `digraph { "say \"hi\"" -> "a\\" }`, `
dir TB
node say "hi": say "hi"
node a\\: a\
edge say "hi" --> a\\`},
		{"numbers and Cyrillic", `digraph { -1.5 -> .5 -> 10. ; Привет -> мир_2 }`, `
dir TB
node -1.5: -1.5
node .5: .5
node 10.: 10.
node Привет: Привет
node мир_2: мир_2
edge -1.5 --> .5
edge .5 --> 10.
edge Привет --> мир_2`},
		{"edge styles", `digraph {
  a -> b [style=dashed]
  a -> c [style=dotted]
  a -> d [style=bold]
  a -> e [penwidth=2]
  a -> f [style="setlinewidth(3), dashed"]
  a -> g [style="setlinewidth(1)"]
  a -> h [style=invis]
}`, `
dir TB
node a: a
node b: b
node c: c
node d: d
node e: e
node f: f
node g: g
node h: h
edge a ..> b
edge a ..> c
edge a ==> d
edge a ==> e
edge a ..> f
edge a --> g
edge a --> h (hidden)`},
		{"hints", `digraph {
  { rank=same; a; b; c }
  subgraph s { rank=min; d e }
  subgraph cluster_x { graph [rank=sink]; f }
  a -> b [style=invis]
  b -> d [style=invis]
  a -> c [constraint=false]
  c -> d [constraint=0]
  d -> e [constraint=yes]
  { rank=SAME c f }
}`, `
dir TB
node a: a
node b: b
node c: c
node d: d
node e: e
node f: f
edge a --> b (hidden)
edge b --> d (hidden)
edge a --> c (no constraint)
edge c --> d (no constraint)
edge d --> e
same-rank a b c (line 2)
same-rank first d e (line 3)
same-rank last f (line 4)
same-rank c f (line 10)
beside a b (line 5)
order a b c (line 2)
order d e (line 3)
order c f (line 10)
group cluster_x () in -: f`},
		{"heads", `digraph {
  a -> b [dir=none]
  a -> c [dir=back]
  a -> d [dir=both]
  a -> e [arrowhead=none]
  a -> f [arrowhead=dot, arrowtail=odot, dir=both]
}`, `
dir TB
node a: a
node b: b
node c: c
node d: d
node e: e
node f: f
edge a -- b
edge a <-- c
edge a <--> d
edge a -- e
edge a o--o f`},
		{"heads in an undirected graph", `graph { a -- b [dir=forward]; a -- c [arrowhead=normal] }`, `
dir TB
node a: a
node b: b
node c: c
edge a --> b
edge a -- c`},
		{"strict merges repeated edges", `strict graph { a -- b; b -- a [label=x]; a -- a; a -- a }`, `
dir TB
node a: a
node b: b
edge a -- b: x
edge a -- a`},
		{"repeated edges in a non-strict graph", `digraph { a -> b; a -> b }`, `
dir TB
node a: a
node b: b
edge a --> b
edge a --> b`},
		{"clusters, nested", `digraph {
  subgraph cluster_out {
    label="Outer"
    a
    subgraph cluster_in { graph [label="In \G"] b -> c }
  }
  d -> b
}`, `
dir TB
node a: a
node b: b
node c: c
node d: d
edge b --> c
edge d --> b
group cluster_out (Outer) in -: a b c
group cluster_in (In cluster_in) in cluster_out: b c`},
		{"a mention inside a cluster moves the node in", `digraph { a -> b; subgraph cluster_x { b } }`, `
dir TB
node a: a
node b: b
edge a --> b
group cluster_x () in -: b`},
		{"a node keeps its deepest cluster", `digraph { subgraph cluster_o { subgraph cluster_i { a } a } }`, `
dir TB
node a: a
group cluster_o () in -: a
group cluster_i () in cluster_o: a`},
		{"other subgraphs group nothing", `digraph { subgraph s { label=x; a } { b } subgraph { c } subgraph Cluster_C { d } }`, `
dir TB
node a: a
node b: b
node c: c
node d: d
group Cluster_C () in -: d`},
		{"a reopened cluster is one group", `digraph { subgraph cluster_a { x } y subgraph cluster_a { z } }`, `
dir TB
node x: x
node y: y
node z: z
group cluster_a () in -: x z`},
		{"bare attributes and separators", "digraph { node [ center\n compound; fixedsize, x=1 ] a -> b [] }", `
dir TB
node a: a
node b: b
edge a --> b`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _, err := Parse(tc.src)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.TrimSuffix(strings.TrimPrefix(tc.want, "\n"), "\n") + "\n"
			if got := describe(g); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestParseLines(t *testing.T) {
	g, _, err := Parse("digraph {\n  a\n  subgraph cluster_x {\n    b ->\n      c\n  }\n}")
	if err != nil {
		t.Fatal(err)
	}
	m := g.Model
	if got := []int{m.Nodes[0].Line, m.Nodes[1].Line, m.Nodes[2].Line, m.Edges[0].Line, m.Groups[0].Line}; !slices.Equal(got, []int{2, 4, 5, 4, 3}) {
		t.Errorf("lines of a, b, c, b->c, cluster_x: %v", got)
	}
}

func TestParseErrors(t *testing.T) {
	for _, tc := range []struct {
		src     string
		line    int
		message string
		fixes   []string
		node    string
	}{
		{"", 1, "no graph", nil, ""},
		{"flowchart TD\nA --> B", 1, "expected 'digraph' or 'graph'", nil, ""},
		{"digraph {\n  a -> b\n", 1, "the { opened here is not closed", []string{"close-brace"}, ""},
		{"digraph {\n  { a\n}", 1, "the { opened here is not closed", []string{"close-brace"}, ""},
		{"digraph { a }\n}", 2, "after the end of the graph", nil, ""},
		{"digraph {\n  a [label=\"x]\n}", 2, "no closing quote", []string{"close-quote"}, ""},
		{"digraph {\n /* a\n}", 2, "comment opened here is not closed", []string{"close-comment"}, ""},
		{"digraph { a [label=<b>bold</b>] }", 1, "HTML labels", []string{"plain-label"}, ""},
		{"digraph { edge [label=<x>] }", 1, "HTML labels", []string{"plain-label"}, ""},
		{"digraph { <x> -> b }", 1, "HTML string as a node id", []string{"quote-id"}, ""},
		{"digraph {\n a:p -> b }", 2, "ports are not supported", []string{"drop-port:a"}, "a"},
		{"digraph { a -> b:n:w }", 1, "ports are not supported", []string{"drop-port:b"}, "b"},
		{"digraph {\n r [shape=record, label=\"a|b\"] }", 2, "record fields", []string{"plain-label:r"}, "r"},
		{"digraph { node [shape=Mrecord] \"{x}\" }", 1, "record fields", []string{"plain-label:{x}"}, "{x}"},
		{"graph {\n a -> b }", 2, "-> in an undirected graph", []string{"use-edge-op:--", "use-digraph"}, ""},
		{"digraph { a -- b }", 1, "-- in a digraph", []string{"use-edge-op:->", "use-graph"}, ""},
		{"digraph { node -> b }", 1, "'node' is a keyword", []string{"quote-id:node"}, ""},
		{"digraph { a -> subgraph }", 1, "expected '{'", nil, ""},
		{"digraph { a [x=] }", 1, "expected a value for x", nil, ""},
		{"digraph { a [x=1 }", 1, "expected an attribute or ']'", nil, ""},
		{"digraph {\n a [x=1", 2, "the [ opened here is not closed", []string{"close-bracket"}, ""},
		{"digraph { \"a\" + b }", 1, "a + must join two quoted strings", nil, ""},
		{"digraph { a ! b }", 1, "unexpected character '!'", nil, ""},
	} {
		t.Run(tc.src, func(t *testing.T) {
			_, _, err := Parse(tc.src)
			var se *Error
			if !errors.As(err, &se) {
				t.Fatalf("want a syntax error, got %v", err)
			}
			d := se.Diagnostic
			if d.Code != "syntax" || d.Severity != graphmodel.Error || d.Subject.Line != tc.line ||
				!strings.Contains(d.Message, tc.message) || !slices.Equal(d.Fixes, tc.fixes) || d.Subject.Node != tc.node {
				t.Errorf("got %+v\nwant line %d, %q, fixes %v, node %q", d, tc.line, tc.message, tc.fixes, tc.node)
			}
		})
	}
}

func TestParseDiagnostics(t *testing.T) {
	_, diags, err := Parse(`digraph {
  node [color=red, shape=point]
  edge [color=blue, style=tapered, weight=2]
  a [color=green, style=filled] b [shape=point]
  subgraph s { rank=same; label=x; a; b }
  subgraph cluster_c { label=C; labeljust=l; rankdir=LR; c }
  rankdir=XY; 123abc
  subgraph cluster_d { c }
  labelloc=b
}`)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range diags {
		got = append(got, fmt.Sprintf("%d %s %s: %s", d.Subject.Line, d.Severity, d.Code, d.Message))
	}
	want := []string{
		"2 info ignored-attribute: node attribute color is ignored",
		"2 info ignored-attribute: shape=point is drawn as a box",
		"3 info ignored-attribute: edge attribute color is ignored",
		"3 info ignored-attribute: style=tapered is ignored",
		"3 info ignored-attribute: edge attribute weight is ignored",
		"4 info ignored-attribute: node attribute style is ignored",
		"5 info ignored-attribute: the label of a subgraph that is not a cluster is not drawn: name it cluster_... to draw a frame",
		"6 info ignored-attribute: graph attribute labeljust is ignored",
		"6 info ignored-attribute: graph attribute rankdir is ignored",
		"7 info ignored-attribute: rankdir=XY is ignored",
		`7 warning number-split: "123abc" is read as the number "123" followed by "abc", as Graphviz reads it; quote it to make it one id`,
		"8 warning node-in-two-clusters: node c is already in cluster cluster_c and stays there; a node is drawn in one cluster only",
		"9 info ignored-attribute: labelloc=b is ignored",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestParseWritten reads what Write writes where DOT has no word of its
// own: an empty box, a cross, the title's place.
func TestParseWritten(t *testing.T) {
	g, diags, err := Parse(`digraph {
  labelloc=t; label=T
  a [label=" "]; b [label="\ "]
  a -> b [arrowhead=tee]
  b -> a [dir=both, arrowtail=tee, arrowhead=odot]
}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(diags) > 0 {
		t.Errorf("diagnostics: %v", diags)
	}
	m := g.Model
	if got := fmt.Sprintf("%q %q", m.Nodes[0].Label, m.Nodes[1].Label); got != `[""] [" "]` {
		t.Errorf("labels %s, want an empty one and a blank one", got)
	}
	if e := m.Edges[0]; e.Head != graphmodel.HeadCross || e.Tail != graphmodel.HeadNone {
		t.Errorf("tee: head %d, tail %d", e.Head, e.Tail)
	}
	if e := m.Edges[1]; e.Head != graphmodel.HeadCircle || e.Tail != graphmodel.HeadCross {
		t.Errorf("both: head %d, tail %d", e.Head, e.Tail)
	}
}
