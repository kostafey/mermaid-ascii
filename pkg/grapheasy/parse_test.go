// SPDX-License-Identifier: GPL-2.0-or-later

package grapheasy

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// describe writes a parse compactly: the direction, the title, the nodes,
// the edges (tail head: "<", line "--" solid, ".." dotted, "==" thick,
// head ">" arrow, "o" circle, "x" cross), the groups and the hints.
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
		fmt.Fprintf(&b, "edge %s %s%s%s %s", m.Nodes[e.From].ID, tail, [...]string{"--", "..", "=="}[e.Stroke], heads[e.Head], m.Nodes[e.To].ID)
		if e.Label != "" {
			fmt.Fprintf(&b, ": %s", strings.ReplaceAll(e.Label, "\n", "|"))
		}
		if e.Hidden {
			b.WriteString(" (hidden)")
		}
		b.WriteString("\n")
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
	for _, s := range m.Hints.SameRank {
		var names []string
		for _, n := range s.Nodes {
			names = append(names, m.Nodes[n].ID)
		}
		fmt.Fprintf(&b, "same-rank %s\n", strings.Join(names, " "))
	}
	return b.String()
}

func TestParse(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"empty", ``, "dir LR\n"},
		{"flow and title", "graph { flow: south; label: My graph; }\n[ A ] -> [ B ]", `
dir TB
title My graph
node A: A
node B: B
edge A --> B`},
		{"flows", "graph { flow: up; }\n[ A ]", "dir BT\nnode A: A"},
		{"edge styles", `[ a ] -> [ b ]
[ a ] ==> [ c ]
[ a ] ..> [ d ]
[ a ] - > [ e ]
[ a ] ~~> [ f ]
[ a ] .-> [ g ]
[ a ] <-> [ h ]
[ a ] -- [ i ]
[ a ] -> { style: invisible; } [ j ]
[ a ] -> { arrowstyle: none; } [ k ]
[ a ] -> { arrowshape: dot; } [ l ]
[ a ] -> { arrow-shape: x; } [ m ]
[ a ] -> { style: bold; } [ n ]`, `
dir LR
node a: a
node b: b
node c: c
node d: d
node e: e
node f: f
node g: g
node h: h
node i: i
node j: j
node k: k
node l: l
node m: m
node n: n
edge a --> b
edge a ==> c
edge a ..> d
edge a ..> e
edge a ..> f
edge a ..> g
edge a <--> h
edge a -- i
edge a --> j (hidden)
edge a -- k
edge a --o l
edge a --x m
edge a ==> n`},
		{"labels", `[ A ] -- car --> [ B ]
[ A ] == Au--to ==> [ C ]
[ A ] -- x --> { label: y; } [ D ]
[ E ] { label: Foo\nBar; }
[ Bonn \( \#1 \) ] -> [ char\[\] ]
[ F ] { label: "50%25 \; off"; }`, `
dir LR
node A: A
node B: B
node C: C
node D: D
node E: Foo|Bar
node Bonn ( #1 ): Bonn ( #1 )
node char[]: char[]
node F: 50% ; off
edge A --> B: car
edge A ==> C: Au--to
edge A --> D: y
edge Bonn ( #1 ) --> char[]`},
		{"lists and chains", "[ A ], [ B ] -> [ C ], [ D ]\n -> [ E ]", `
dir LR
node A: A
node B: B
node C: C
node D: D
node E: E
edge A --> C
edge B --> C
edge A --> D
edge B --> D
edge C --> E
edge D --> E`},
		{"groups", `( Outer
  ( Inner: [ A ] -> [ B ] )
  [ C ]
)
( G1 [ X ] )
( G2 [ X ] [ Y ] )
( [ Z ] )`, `
dir LR
node A: A
node B: B
node C: C
node X: X
node Y: Y
node Z: Z
edge A --> B
group Outer (Outer) in -: A B C
group Inner: (Inner:) in Outer: A B
group G1 (G1) in -:
group G2 (G2) in -: X Y
group Group #10 () in -: Z`},
		{"group attributes", "( G [ A ] ) { label: Backend; }", `
dir LR
node A: A
group G (Backend) in -: A`},
		{"classes", `edge.red { style: dotted; }
node { label: N; }
.big { label: Big; }
[ a ] -> { class: red; } [ b ] { class: big; }`, `
dir LR
node a: N
node b: Big
edge a ..> b`},
		{"the pattern's style over the class's", "edge { style: invisible; }\n[ a ] ==> [ b ]\n[ a ] -> [ c ]", `
dir LR
node a: a
node b: b
node c: c
edge a ==> b
edge a --> c (hidden)`},
		{"ranks", `[ a ], [ b ] { rank: same; }
[ c ] { rank: 2; } -> [ d ] { rank: 2; }
[ e ] { rank: 3; }`, `
dir LR
node a: a
node b: b
node c: c
node d: d
node e: e
edge c --> d
same-rank a b
same-rank c d`},
		{"comments and colours", "# a comment\n[ a ] { color: #fff; } # here too\n[ b ] -> [ c ] # \\# is not one: [ d\\#1 ]", `
dir LR
node a: a
node b: b
node c: c
edge b --> c`},
		{"anonymous nodes", "[ ] -> [ Bonn ] -> [ ]", `
dir LR
node #0:
node Bonn: Bonn
node #3:
edge #0 --> Bonn
edge Bonn --> #3`},
		{"autolabel", "graph { autolabel: 10; }\n[ Abcdefghijklmn ] -- a long edge label --> [ B ]", `
dir LR
node Abcdefghijklmn: Ab ... mn
node B: B
edge Abcdefghijklmn --> B: a  ... el`},
		{"a statement over lines", "[ Bonn ] -> [ Berlin ]\n -> [ Kassel ]\n[ Ulm ]\n { color: red; } --> [ Mainz ]", `
dir LR
node Bonn: Bonn
node Berlin: Berlin
node Kassel: Kassel
node Ulm: Ulm
node Mainz: Mainz
edge Bonn --> Berlin
edge Berlin --> Kassel
edge Ulm --> Mainz`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _, err := Parse(tc.src)
			if err != nil {
				t.Fatal(err)
			}
			trim := func(s string) string {
				lines := strings.Split(strings.TrimSpace(s), "\n")
				for i, l := range lines {
					lines[i] = strings.TrimRight(l, " ")
				}
				return strings.Join(lines, "\n")
			}
			if got, want := describe(g), tc.want; trim(got) != trim(want) {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	for _, tc := range []struct {
		src   string
		line  int
		fixes string
	}{
		{"[ A | B ]", 1, "escape-pipe:A | B"},
		{"[ A ]\n[ B ] -> ( G [ C ] )", 2, "edge-to-node"},
		{"( G [ A ] ) -> [ B ]", 1, "edge-to-node"},
		{"[ A ]\n\n[ Bonn", 3, "close-bracket"},
		{"[ A ] { color: red", 1, "close-brace"},
		{"[ A ]\n)", 2, "remove-paren"},
		{"[ A ] - x --> [ B ]", 1, "edge-label-form"},
		{"[ Bonn ]--test-->[ Berlin ]", 1, "edge-label-form"},
		{"[ A ] { color red; }", 1, "attribute-form"},
		{"invalid", 1, ""},
	} {
		t.Run(tc.src, func(t *testing.T) {
			_, _, err := Parse(tc.src)
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("got %v, want a syntax error", err)
			}
			d := e.Diagnostic
			if d.Code != "syntax" || d.Subject.Line != tc.line || strings.Join(d.Fixes, ",") != tc.fixes {
				t.Errorf("line %d, fixes %q (%s); want line %d, fixes %q", d.Subject.Line, d.Fixes, d.Message, tc.line, tc.fixes)
			}
		})
	}
}

func TestParseDiagnostics(t *testing.T) {
	_, diags, err := Parse(`graph { flow: sideways; fill: red; }
[ a ] { color: red; origin: b; offset: 2,0; } -> [ b ] { color: blue; }
[ a ] -> { start: south; } [ ]`)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range diags {
		got = append(got, fmt.Sprintf("%d %s %s: %s", d.Subject.Line, d.Severity, d.Code, d.Message))
	}
	want := []string{
		"3 info anonymous-node: an anonymous node [ ] is drawn as an empty box; Graph::Easy leaves it blank",
		"0 info ignored-attribute: graph attribute fill is ignored",
		"0 info ignored-attribute: flow sideways is ignored",
		"2 info ignored-attribute: node attribute color is ignored",
		"2 info ignored-attribute: node attribute origin is ignored",
		"2 info ignored-attribute: node attribute offset is ignored",
		"3 info ignored-attribute: edge attribute start is ignored",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
