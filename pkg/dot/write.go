// SPDX-License-Identifier: GPL-2.0-or-later

package dot

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// Write writes m as a DOT graph that Parse reads back as m, and that
// Graphviz draws as the easy layout would (DESIGN.md §9.5). title, when
// not empty, is the graph's label, drawn above it.
//
// The graph is a digraph, or a graph when no edge has a head. Every node
// is declared first, in model order, so that the order survives; clusters
// follow, nested, each listing the nodes in it and not in a cluster inside
// it; then the rank=same sets, each inside the innermost cluster that
// holds all its nodes; then the edges, in model order.
//
// What DOT cannot say exactly comes back as an info: Parse reads a
// rank=same set as an order too, so a set without one gets the order it
// is written in, and an order that is not a set becomes one; a node
// beside another is an invisible edge in a rank=same set (as Parse reads
// it); Mermaid's classDef styles are not written.
func Write(m graphmodel.Model, title []string) (string, []graphmodel.Diagnostic) {
	w := &writer{m: m}
	return w.write(title), w.diags
}

type writer struct {
	m     graphmodel.Model
	b     strings.Builder
	diags []graphmodel.Diagnostic
	names []string // cluster names, by group
	inner []int    // the innermost group of each node, -1 for none
	sets  []rankSet
	extra []graphmodel.Edge // invisible edges for Beside pairs
}

type rankSet struct {
	nodes []int
	place graphmodel.RankPlace
}

func (w *writer) write(title []string) string {
	m := w.m
	directed := len(m.Edges) == 0
	for _, e := range m.Edges {
		directed = directed || e.Head != graphmodel.HeadNone || e.Tail != graphmodel.HeadNone
	}
	w.clusters()
	w.ranks()

	kind, op := "graph", "--"
	if directed {
		kind, op = "digraph", "->"
	}
	fmt.Fprintf(&w.b, "%s {\n", kind)
	if d := [...]string{"", "BT", "LR", "RL"}[m.Direction]; d != "" {
		fmt.Fprintf(&w.b, "  rankdir=%s\n", d)
	}
	if len(title) > 0 && strings.Join(title, "") != "" {
		fmt.Fprintf(&w.b, "  label=%s\n  labelloc=t\n", label(title))
	}
	w.b.WriteString("  node [shape=box]\n")

	if len(m.Nodes) > 0 {
		w.b.WriteString("\n")
	}
	for _, n := range m.Nodes {
		w.b.WriteString("  " + ID(n.ID))
		switch l := n.Label; {
		case len(l) == 1 && l[0] == "":
			w.b.WriteString(` [label=" "]`) // an empty label shows the id; " " is empty
		case len(l) > 0 && !(len(l) == 1 && l[0] == n.ID):
			fmt.Fprintf(&w.b, " [label=%s]", label(l))
		}
		w.b.WriteString("\n")
	}
	w.groups()
	if len(w.sets) > 0 {
		w.b.WriteString("\n")
	}
	for _, s := range w.sets {
		w.rankBlock(s)
	}
	if len(m.Edges)+len(w.extra) > 0 {
		w.b.WriteString("\n")
	}
	for _, e := range append(slices.Clone(m.Edges), w.extra...) {
		fmt.Fprintf(&w.b, "  %s %s %s", ID(m.Nodes[e.From].ID), op, ID(m.Nodes[e.To].ID))
		if attrs := edgeAttrs(e, directed); len(attrs) > 0 {
			fmt.Fprintf(&w.b, " [%s]", strings.Join(attrs, ", "))
		}
		w.b.WriteString("\n")
	}
	w.b.WriteString("}\n")

	if len(m.Classes) > 0 {
		for _, n := range m.Nodes {
			if n.Class != "" {
				w.note(n.Line, "classDef styles are not written to DOT")
				break
			}
		}
	}
	return w.b.String()
}

// edgeAttrs are the attributes that make Parse read e back.
func edgeAttrs(e graphmodel.Edge, directed bool) []string {
	var attrs []string
	if lines := graphmodel.EdgeLabelLines(e.Label); len(lines) > 0 {
		attrs = append(attrs, "label="+label(lines))
	}
	var style []string
	switch e.Stroke {
	case graphmodel.Dotted:
		style = append(style, "dashed")
	case graphmodel.Thick:
		style = append(style, "bold")
	}
	if e.Hidden {
		style = append(style, "invis")
	}
	if len(style) > 0 {
		attrs = append(attrs, "style="+value(strings.Join(style, ",")))
	}
	if directed {
		head, tail := e.Head != graphmodel.HeadNone, e.Tail != graphmodel.HeadNone
		switch {
		case head && tail:
			attrs = append(attrs, "dir=both")
		case tail:
			attrs = append(attrs, "dir=back")
		case !head:
			attrs = append(attrs, "dir=none")
		}
		if name := arrow(e.Head); head && name != "" {
			attrs = append(attrs, "arrowhead="+name)
		}
		if name := arrow(e.Tail); tail && name != "" {
			attrs = append(attrs, "arrowtail="+name)
		}
	}
	if e.NoConstraint {
		attrs = append(attrs, "constraint=false")
	}
	return attrs
}

// arrow is the Graphviz arrow for h, "" for the default one.
func arrow(h graphmodel.Head) string {
	switch h {
	case graphmodel.HeadCircle:
		return "odot"
	case graphmodel.HeadCross:
		return "tee"
	}
	return ""
}

// clusters names the groups and finds each node's innermost group.
func (w *writer) clusters() {
	m := w.m
	used := map[string]bool{} // lookup only
	for g, gr := range m.Groups {
		name := "cluster_" + gr.ID
		if gr.ID == "" || used[name] {
			name = fmt.Sprintf("cluster_%d", g)
		}
		used[name] = true
		w.names = append(w.names, name)
	}
	w.inner = make([]int, len(m.Nodes))
	for n := range w.inner {
		w.inner[n] = -1
	}
	for g, gr := range m.Groups {
		for _, n := range gr.Members {
			if w.inner[n] < 0 || w.depth(g) > w.depth(w.inner[n]) {
				w.inner[n] = g
			}
		}
	}
}

func (w *writer) depth(g int) int {
	d := 0
	for ; g >= 0; g = w.m.Groups[g].Parent {
		d++
	}
	return d
}

// groups writes the clusters: nested when the model lists them parent
// first, depth first, as Parse would read them back; else each one in
// model order inside its reopened parents.
func (w *writer) groups() {
	m := w.m
	var order []int
	var walk func(parent int)
	walk = func(parent int) {
		for g, gr := range m.Groups {
			if gr.Parent == parent {
				order = append(order, g)
				walk(g)
			}
		}
	}
	walk(-1)
	nested := true
	for i, g := range order {
		nested = nested && g == i
	}
	for g, gr := range m.Groups {
		switch {
		case nested && gr.Parent < 0:
			w.b.WriteString("\n")
			w.group(g, "  ", true)
		case !nested:
			w.b.WriteString("\n")
			indent := w.open(gr.Parent)
			w.group(g, indent, false)
			w.close(gr.Parent)
		}
	}
}

// group writes cluster g at indent, with its label and its own nodes, and
// its children when nested.
func (w *writer) group(g int, indent string, nested bool) {
	gr := w.m.Groups[g]
	fmt.Fprintf(&w.b, "%ssubgraph %s {\n", indent, ID(w.names[g]))
	if len(gr.Label) > 0 && strings.Join(gr.Label, "") != "" {
		fmt.Fprintf(&w.b, "%s  label=%s\n", indent, label(gr.Label))
	}
	for n, in := range w.inner {
		if in == g {
			fmt.Fprintf(&w.b, "%s  %s\n", indent, ID(w.m.Nodes[n].ID))
		}
	}
	if nested {
		for c, child := range w.m.Groups {
			if child.Parent == g {
				w.group(c, indent+"  ", true)
			}
		}
	}
	fmt.Fprintf(&w.b, "%s}\n", indent)
}

// open reopens group g and its parents, outermost first, and returns the
// indent inside them; close closes them.
func (w *writer) open(g int) string {
	var chain []int
	for ; g >= 0; g = w.m.Groups[g].Parent {
		chain = append([]int{g}, chain...)
	}
	indent := "  "
	for _, c := range chain {
		fmt.Fprintf(&w.b, "%ssubgraph %s {\n", indent, ID(w.names[c]))
		indent += "  "
	}
	return indent
}

func (w *writer) close(g int) {
	depth := w.depth(g)
	for i := depth; i > 0; i-- {
		fmt.Fprintf(&w.b, "%s}\n", strings.Repeat("  ", i))
	}
}

// ranks makes the rank=same sets: the model's, in the order of a matching
// Order hint if there is one; an Order hint without a set; a Beside pair
// that no set holds. A Beside pair without an invisible edge gets one.
func (w *writer) ranks() {
	m := w.m
	usedOrder := make([]bool, len(m.Hints.Order))
	for _, s := range m.Hints.SameRank {
		nodes, ordered := s.Nodes, len(s.Nodes) < 2
		for i, o := range m.Hints.Order {
			if !usedOrder[i] && sameSet(o.Nodes, s.Nodes) {
				usedOrder[i], nodes, ordered = true, o.Nodes, true
				break
			}
		}
		if !ordered {
			w.note(s.Line, fmt.Sprintf("rank=same also orders %s as written", w.list(nodes)))
		}
		w.sets = append(w.sets, rankSet{nodes: nodes, place: s.Place})
	}
	for i, o := range m.Hints.Order {
		if !usedOrder[i] {
			w.sets = append(w.sets, rankSet{nodes: o.Nodes})
			w.note(o.Line, fmt.Sprintf("the order of %s is written as rank=same, which also puts them on one rank", w.list(o.Nodes)))
		}
	}
	for _, p := range m.Hints.Beside {
		held := false
		for _, s := range w.sets {
			held = held || slices.Contains(s.nodes, p.A) && slices.Contains(s.nodes, p.B)
		}
		if !held {
			w.sets = append(w.sets, rankSet{nodes: []int{p.A, p.B}})
		}
		hidden := false
		for _, e := range m.Edges {
			hidden = hidden || e.Hidden && e.From == p.A && e.To == p.B
		}
		if !hidden {
			w.extra = append(w.extra, graphmodel.Edge{From: p.A, To: p.B, Head: graphmodel.HeadArrow, Hidden: true})
			w.note(p.Line, fmt.Sprintf("%s beside %s is written as an invisible edge in a rank=same set",
				m.Nodes[p.B].ID, m.Nodes[p.A].ID))
		}
	}
}

func sameSet(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for _, n := range a {
		if !slices.Contains(b, n) {
			return false
		}
	}
	return true
}

// rankBlock writes one rank=same set inside the innermost cluster that
// holds all its nodes, so that Graphviz keeps the cluster.
func (w *writer) rankBlock(s rankSet) {
	g := w.inner[s.nodes[0]]
	for _, n := range s.nodes[1:] {
		for !w.within(w.inner[n], g) {
			g = w.m.Groups[g].Parent
		}
	}
	rank := [...]string{"same", "min", "max"}[s.place]
	var ids []string
	for _, n := range s.nodes {
		ids = append(ids, ID(w.m.Nodes[n].ID))
	}
	indent := w.open(g)
	fmt.Fprintf(&w.b, "%s{ rank=%s; %s }\n", indent, rank, strings.Join(ids, "; "))
	w.close(g)
}

// within reports whether group a is group b or inside it; every group is
// within -1, the graph.
func (w *writer) within(a, b int) bool {
	for ; a >= 0; a = w.m.Groups[a].Parent {
		if a == b {
			return true
		}
	}
	return b < 0
}

func (w *writer) list(nodes []int) string {
	var ids []string
	for _, n := range nodes {
		ids = append(ids, w.m.Nodes[n].ID)
	}
	return strings.Join(ids, " ")
}

func (w *writer) note(line int, message string) {
	w.diags = append(w.diags, graphmodel.Diagnostic{
		Severity: graphmodel.Info,
		Code:     "dot-approximation",
		Subject:  graphmodel.Subject{Line: line},
		Message:  message,
	})
}

var (
	plainID = regexp.MustCompile(`^[A-Za-z_\x80-\x{10FFFF}][A-Za-z_0-9\x80-\x{10FFFF}]*$`)
	numeral = regexp.MustCompile(`^-?(\.[0-9]+|[0-9]+(\.[0-9]*)?)$`)
)

// ID writes a node or cluster id: bare when DOT reads it so, else quoted.
func ID(id string) string {
	if (plainID.MatchString(id) || numeral.MatchString(id)) && !keywords[strings.ToLower(id)] {
		return id
	}
	return `"` + strings.ReplaceAll(id, `"`, `\"`) + `"`
}

var keywords = map[string]bool{"node": true, "edge": true, "graph": true, "digraph": true, "subgraph": true, "strict": true} // lookup only

// value writes an attribute value that is a word or a list of words.
func value(v string) string {
	if plainID.MatchString(v) {
		return v
	}
	return `"` + v + `"`
}

// label writes display lines as a quoted label: \ and " escaped, & as
// &amp; (Parse and Graphviz decode entities), lines joined by \n. A last
// empty line takes one more \n, as a break at the very end adds none.
func label(lines []string) string {
	esc := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `&`, `&amp;`)
	parts := make([]string, len(lines))
	for i, l := range lines {
		parts[i] = esc.Replace(l)
	}
	text := strings.Join(parts, `\n`)
	if len(lines) > 1 && lines[len(lines)-1] == "" {
		text += `\n`
	}
	if text == " " {
		text = `\ ` // " " is an empty label, Graph::Easy's anonymous node
	}
	return `"` + text + `"`
}
