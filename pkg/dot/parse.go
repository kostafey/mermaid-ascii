// SPDX-License-Identifier: GPL-2.0-or-later

// Package dot reads a subset of the Graphviz DOT language into a
// graphmodel.Model for the easy layout (docs/gridlayout/DESIGN.md §9). It
// is written from the DOT language reference; no Graphviz code or library
// is used.
package dot

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// Graph is a parsed DOT graph.
type Graph struct {
	Model graphmodel.Model
	// Title is the graph's own label, drawn above the drawing as a
	// Mermaid frontmatter title is (DESIGN.md §13 Q6); nil if none.
	Title []string
}

// Error is a syntax error, after which nothing is read.
type Error struct{ Diagnostic graphmodel.Diagnostic }

func (e *Error) Error() string {
	return fmt.Sprintf("line %d: %s", e.Diagnostic.Subject.Line, e.Diagnostic.Message)
}

func syntaxError(line int, message string, fixes ...string) error {
	return &Error{graphmodel.Diagnostic{
		Severity: graphmodel.Error,
		Code:     "syntax",
		Subject:  graphmodel.Subject{Line: line},
		Message:  message,
		Fixes:    fixes,
	}}
}

// Parse reads one DOT graph. A syntax error stops it, with an *Error. The
// diagnostics that come with a graph say what in it is not drawn.
func Parse(src string) (g Graph, diags []graphmodel.Diagnostic, err error) {
	p := &parser{
		nodeIndex:  map[string]int{},
		edgeIndex:  map[[2]int]int{},
		groupIndex: map[string]int{},
		noted:      map[string]bool{},
	}
	p.lx = newLexer(src, &p.diags)
	defer func() {
		if r := recover(); r != nil {
			le, ok := r.(lexError)
			if !ok {
				panic(r)
			}
			g, diags, err = Graph{}, nil, le.err
		}
	}()
	if err := p.graph(); err != nil {
		return Graph{}, nil, err
	}
	if g, err = p.build(); err != nil {
		return Graph{}, nil, err
	}
	return g, p.diags, nil
}

// lexError carries a lexer's error out of the parser to Parse.
type lexError struct{ err error }

type attr struct {
	name, value string
	html        bool // the value is an HTML string
	line        int
}

// attrs is a list of attribute settings; a later one wins.
type attrs []attr

func (a attrs) get(name string) (attr, bool) {
	for i := len(a) - 1; i >= 0; i-- {
		if a[i].name == name {
			return a[i], true
		}
	}
	return attr{}, false
}

// scope is the root graph or a subgraph.
type scope struct {
	parent     *scope
	node, edge attrs // defaults for the nodes created and edges made in it
	group      int   // the innermost cluster it is in, -1 for none
	cluster    int   // the cluster it is, -1 for none
	nodes      []int // every node mentioned in it, its subgraphs included
	has        map[int]bool
	rank       attr // rank=same|min|source|max|sink, a subgraph's own
}

func (s *scope) child() *scope {
	return &scope{
		parent:  s,
		node:    slices.Clone(s.node),
		edge:    slices.Clone(s.edge),
		group:   s.group,
		cluster: -1,
		has:     map[int]bool{},
	}
}

// rankRec is a subgraph with rank set: its nodes in writing order.
type rankRec struct {
	nodes []int
	place graphmodel.RankPlace
	line  int
}

type edgeRec struct {
	from, to int
	attrs    attrs
	line     int
}

type parser struct {
	lx   *lexer
	toks []token // read ahead

	directed, strict bool
	name             string

	nodes      []graphmodel.Node
	nodeAttrs  []attrs
	nodeGroup  []int          // innermost cluster, -1 for none
	nodeIndex  map[string]int // lookup only: id → node
	edges      []edgeRec
	edgeIndex  map[[2]int]int // lookup only, strict graphs: ends → edge
	groups     []graphmodel.Group
	groupAttrs []attrs
	groupIndex map[string]int // lookup only: cluster name → group
	graphAttrs attrs          // the root graph's
	ranks      []rankRec

	diags []graphmodel.Diagnostic
	noted map[string]bool // lookup only: what was reported as ignored
}

// ahead is the token k places ahead, read when first asked for.
func (p *parser) ahead(k int) token {
	for len(p.toks) <= k {
		t, err := p.lx.token()
		if err != nil {
			panic(lexError{err})
		}
		p.toks = append(p.toks, t)
	}
	return p.toks[k]
}

func (p *parser) peek() token { return p.ahead(0) }

func (p *parser) advance() token {
	t := p.ahead(0)
	p.toks = p.toks[1:]
	return t
}

func keyword(t token, kw string) bool {
	return t.kind == tID && !t.quoted && strings.EqualFold(t.text, kw)
}

func isKeyword(t token) bool {
	for _, kw := range [...]string{"strict", "graph", "digraph", "subgraph", "node", "edge"} {
		if keyword(t, kw) {
			return true
		}
	}
	return false
}

func unexpected(t token, want string) error {
	return syntaxError(t.line, fmt.Sprintf("expected %s, found %s", want, t.describe()))
}

func (p *parser) expect(kind tokKind) (token, error) {
	t := p.advance()
	if t.kind != kind {
		return t, unexpected(t, "'"+kind.String()+"'")
	}
	return t, nil
}

// graph = [ "strict" ] ( "graph" | "digraph" ) [ id ] "{" stmts "}" .
func (p *parser) graph() error {
	t := p.advance()
	if keyword(t, "strict") {
		p.strict = true
		t = p.advance()
	}
	switch {
	case keyword(t, "digraph"):
		p.directed = true
	case keyword(t, "graph"):
	case t.kind == tEOF:
		return syntaxError(t.line, "no graph: the input is empty")
	default:
		return unexpected(t, "'digraph' or 'graph'")
	}
	if t := p.peek(); t.kind == tID && !isKeyword(t) {
		p.name = p.advance().text
	}
	open, err := p.expect(tLBrace)
	if err != nil {
		return err
	}
	root := &scope{group: -1, cluster: -1, has: map[int]bool{}}
	if err := p.stmts(root, open); err != nil {
		return err
	}
	if t := p.peek(); t.kind != tEOF {
		return syntaxError(t.line, fmt.Sprintf("%s after the end of the graph: one graph per input", t.describe()))
	}
	return nil
}

// stmts = { stmt [ ";" ] } "}" .
func (p *parser) stmts(sc *scope, open token) error {
	for {
		switch t := p.peek(); t.kind {
		case tRBrace:
			p.advance()
			return nil
		case tEOF:
			return syntaxError(open.line, "the { opened here is not closed", "close-brace")
		case tSemi:
			p.advance()
		default:
			if err := p.stmt(sc); err != nil {
				return err
			}
		}
	}
}

func (p *parser) stmt(sc *scope) error {
	t := p.peek()
	switch {
	case keyword(t, "graph") || keyword(t, "node") || keyword(t, "edge"):
		p.advance()
		if p.peek().kind != tLBracket {
			return syntaxError(t.line, fmt.Sprintf("'%s' is a keyword: write %s [...], or quote it to use it as an id", t.text, t.text), "quote-id:"+t.text)
		}
		kind := strings.ToLower(t.text)
		list, err := p.attrList(sc, kind)
		if err != nil {
			return err
		}
		switch kind {
		case "node":
			sc.node = append(sc.node, list...)
		case "edge":
			sc.edge = append(sc.edge, list...)
		default:
			p.setGraphAttrs(sc, list)
		}
		return nil
	case t.kind == tID && p.ahead(1).kind == tEqual:
		p.advance()
		p.advance()
		a, err := p.value(t)
		if err != nil {
			return err
		}
		if err := p.check(sc, "graph", a); err != nil {
			return err
		}
		p.setGraphAttrs(sc, attrs{a})
		return nil
	case keyword(t, "subgraph") || t.kind == tLBrace:
		nodes, err := p.subgraph(sc)
		if err != nil {
			return err
		}
		return p.edgeStmt(sc, nodes)
	}
	n, err := p.nodeRef(sc)
	if err != nil {
		return err
	}
	if k := p.peek().kind; k == tArrow || k == tDashes {
		return p.edgeStmt(sc, []int{n})
	}
	if p.peek().kind == tLBracket {
		list, err := p.attrList(sc, "node")
		if err != nil {
			return err
		}
		p.nodeAttrs[n] = append(p.nodeAttrs[n], list...)
	}
	return nil
}

// value reads the right side of name = value.
func (p *parser) value(name token) (attr, error) {
	v := p.advance()
	if v.kind != tID && v.kind != tHTML {
		return attr{}, unexpected(v, "a value for "+name.text)
	}
	return attr{name: name.text, value: v.text, html: v.kind == tHTML, line: name.line}, nil
}

// attrs = "[" [ attr { [ ";" | "," ] attr } ] "]" { attrs } . An attribute
// without "= value" is true, as Graph::Easy reads it.
func (p *parser) attrList(sc *scope, kind string) (attrs, error) {
	var list attrs
	for p.peek().kind == tLBracket {
		open := p.advance()
		for {
			t := p.advance()
			switch t.kind {
			case tRBracket:
			case tSemi, tComma:
				continue
			case tEOF:
				return nil, syntaxError(open.line, "the [ opened here is not closed", "close-bracket")
			case tID:
				a := attr{name: t.text, value: "true", line: t.line}
				if p.peek().kind == tEqual {
					p.advance()
					var err error
					if a, err = p.value(t); err != nil {
						return nil, err
					}
				}
				if err := p.check(sc, kind, a); err != nil {
					return nil, err
				}
				list = append(list, a)
				continue
			default:
				return nil, unexpected(t, "an attribute or ']'")
			}
			break
		}
	}
	return list, nil
}

// setGraphAttrs sets attributes of the graph or subgraph sc.
func (p *parser) setGraphAttrs(sc *scope, list attrs) {
	switch {
	case sc.parent == nil:
		p.graphAttrs = append(p.graphAttrs, list...)
	case sc.cluster >= 0:
		p.groupAttrs[sc.cluster] = append(p.groupAttrs[sc.cluster], list...)
	}
	if sc.parent != nil {
		if a, ok := list.get("rank"); ok {
			sc.rank = a
		}
	}
}

// rankPlace reads a subgraph's rank value.
func rankPlace(v string) (graphmodel.RankPlace, bool) {
	switch strings.ToLower(v) {
	case "same":
		return graphmodel.RankAny, true
	case "min", "source":
		return graphmodel.RankFirst, true
	case "max", "sink":
		return graphmodel.RankLast, true
	}
	return graphmodel.RankAny, false
}

// boolean reads a Graphviz boolean: false, no or 0 is false.
func boolean(v string) (value, ok bool) {
	switch strings.ToLower(v) {
	case "false", "no":
		return false, true
	case "true", "yes":
		return true, true
	}
	n, err := strconv.Atoi(v)
	return n != 0, err == nil
}

// subgraph = [ "subgraph" [ id ] ] "{" stmts "}" . A subgraph whose name
// starts with "cluster" (in any case) is a group; another one groups
// nothing. It returns the nodes mentioned in it.
func (p *parser) subgraph(sc *scope) ([]int, error) {
	line := p.peek().line
	name, named := "", false
	if keyword(p.peek(), "subgraph") {
		p.advance()
		if t := p.peek(); t.kind == tID && !isKeyword(t) {
			name, named = p.advance().text, true
		}
	}
	open, err := p.expect(tLBrace)
	if err != nil {
		return nil, err
	}
	child := sc.child()
	if named && len(name) >= 7 && strings.EqualFold(name[:7], "cluster") {
		g, ok := p.groupIndex[name]
		if !ok {
			g = len(p.groups)
			p.groups = append(p.groups, graphmodel.Group{ID: name, Parent: sc.group, Line: line})
			p.groupAttrs = append(p.groupAttrs, nil)
			p.groupIndex[name] = g
		}
		child.group, child.cluster = g, g
	}
	if err := p.stmts(child, open); err != nil {
		return nil, err
	}
	if place, ok := rankPlace(child.rank.value); ok && child.rank.name != "" && len(child.nodes) > 0 {
		p.ranks = append(p.ranks, rankRec{nodes: slices.Clone(child.nodes), place: place, line: child.rank.line})
	}
	return child.nodes, nil
}

// nodeRef = id [ ":" id [ ":" id ] ] . Ports are rejected.
func (p *parser) nodeRef(sc *scope) (int, error) {
	t := p.advance()
	switch {
	case t.kind == tHTML:
		return 0, syntaxError(t.line, "an HTML string as a node id is not supported: write a quoted id", "quote-id")
	case t.kind != tID:
		return 0, unexpected(t, "a node id")
	case isKeyword(t):
		return 0, syntaxError(t.line, fmt.Sprintf("'%s' is a keyword: quote it to use it as a node id", t.text), "quote-id:"+t.text)
	}
	if p.peek().kind == tColon {
		p.advance()
		port := p.advance()
		return 0, &Error{graphmodel.Diagnostic{
			Severity: graphmodel.Error,
			Code:     "syntax",
			Subject:  graphmodel.Subject{Node: t.text, Line: t.line},
			Message:  fmt.Sprintf("ports are not supported: write %s instead of %s:%s", t.text, t.text, port.text),
			Fixes:    []string{"drop-port:" + t.text},
		}}
	}
	return p.mention(sc, t.text, t.line), nil
}

// mention finds or creates node id and records that it is mentioned in
// sc: it then belongs to sc's clusters (Graphviz's semantics).
func (p *parser) mention(sc *scope, id string, line int) int {
	n, ok := p.nodeIndex[id]
	if !ok {
		n = len(p.nodes)
		p.nodeIndex[id] = n
		p.nodes = append(p.nodes, graphmodel.Node{ID: id, Line: line})
		p.nodeAttrs = append(p.nodeAttrs, slices.Clone(sc.node))
		p.nodeGroup = append(p.nodeGroup, -1)
	}
	for s := sc; s != nil; s = s.parent {
		if !s.has[n] {
			s.has[n] = true
			s.nodes = append(s.nodes, n)
		}
	}
	p.join(n, sc.group, line)
	return n
}

// within reports whether group a is group b or inside it.
func (p *parser) within(a, b int) bool {
	for ; a >= 0; a = p.groups[a].Parent {
		if a == b {
			return true
		}
	}
	return false
}

// join puts node n into group g. A node keeps the deepest group it was
// mentioned in; one mentioned in two clusters apart stays in the first.
func (p *parser) join(n, g, line int) {
	cur := p.nodeGroup[n]
	switch {
	case g < 0 || p.within(cur, g):
	case cur < 0 || p.within(g, cur):
		p.nodeGroup[n] = g
	default:
		id := p.nodes[n].ID
		p.diags = append(p.diags, graphmodel.Diagnostic{
			Severity: graphmodel.Warning,
			Code:     "node-in-two-clusters",
			Subject:  graphmodel.Subject{Node: id, Group: p.groups[g].ID, Line: line},
			Message: fmt.Sprintf("node %s is already in cluster %s and stays there; a node is drawn in one cluster only",
				id, p.groups[cur].ID),
		})
	}
}

// edgeStmt = operand edge_op operand { edge_op operand } [ attrs ] .
// Edges are made after the statement is read, operands left to right,
// tails outer and heads inner (SEAM.md §2).
func (p *parser) edgeStmt(sc *scope, first []int) error {
	ops := [][]int{first}
	var lines []int
	for {
		t := p.peek()
		if t.kind != tArrow && t.kind != tDashes {
			break
		}
		p.advance()
		switch {
		case t.kind == tArrow && !p.directed:
			return syntaxError(t.line, "-> in an undirected graph: write -- or make it a digraph", "use-edge-op:--", "use-digraph")
		case t.kind == tDashes && p.directed:
			return syntaxError(t.line, "-- in a digraph: write -> or make it a graph", "use-edge-op:->", "use-graph")
		}
		lines = append(lines, t.line)
		if keyword(p.peek(), "subgraph") || p.peek().kind == tLBrace {
			nodes, err := p.subgraph(sc)
			if err != nil {
				return err
			}
			ops = append(ops, nodes)
		} else {
			n, err := p.nodeRef(sc)
			if err != nil {
				return err
			}
			ops = append(ops, []int{n})
		}
	}
	var list attrs
	if p.peek().kind == tLBracket {
		var err error
		if list, err = p.attrList(sc, "edge"); err != nil {
			return err
		}
	}
	for i := 0; i+1 < len(ops); i++ {
		for _, t := range ops[i] {
			for _, h := range ops[i+1] {
				p.addEdge(sc, t, h, list, lines[i])
			}
		}
	}
	return nil
}

// addEdge makes edge t → h with the scope's defaults and the statement's
// attributes. In a strict graph, a second edge between the same nodes
// only adds the statement's attributes to the first.
func (p *parser) addEdge(sc *scope, t, h int, list attrs, line int) {
	if p.strict {
		key := [2]int{t, h}
		if !p.directed && t > h {
			key = [2]int{h, t}
		}
		if e, ok := p.edgeIndex[key]; ok {
			p.edges[e].attrs = append(p.edges[e].attrs, list...)
			return
		}
		p.edgeIndex[key] = len(p.edges)
	}
	a := append(slices.Clone(sc.edge), list...)
	p.edges = append(p.edges, edgeRec{from: t, to: h, attrs: a, line: line})
}

// note reports, once per key, something in the source that is not drawn.
func (p *parser) note(key string, line int, message string) {
	if p.noted[key] {
		return
	}
	p.noted[key] = true
	p.diags = append(p.diags, graphmodel.Diagnostic{
		Severity: graphmodel.Info,
		Code:     "ignored-attribute",
		Subject:  graphmodel.Subject{Line: line},
		Message:  message,
	})
}

// check looks at one attribute as it is written, for a node, an edge or a
// graph, and reports what is not drawn (DESIGN.md §9.2). An HTML label is
// a syntax error.
func (p *parser) check(sc *scope, kind string, a attr) error {
	if a.name == "label" && a.html {
		return syntaxError(a.line, "HTML labels (label=<...>) are not supported: write a quoted label, with \\n for a line break", "plain-label")
	}
	ignored := func() { p.note(kind+" "+a.name, a.line, fmt.Sprintf("%s attribute %s is ignored", kind, a.name)) }
	value := func() { p.note(a.name+"="+a.value, a.line, fmt.Sprintf("%s=%s is ignored", a.name, a.value)) }
	switch kind {
	case "node":
		switch a.name {
		case "label":
		case "shape":
			switch strings.ToLower(a.value) {
			case "point", "none", "plaintext", "plain":
				p.note("shape="+a.value, a.line, fmt.Sprintf("shape=%s is drawn as a box", a.value))
			}
		default:
			ignored()
		}
	case "edge":
		switch a.name {
		case "label", "arrowhead", "arrowtail":
		case "style":
			if _, _, _, ok := edgeStyle(a.value); !ok {
				value()
			}
		case "penwidth":
			if _, err := strconv.ParseFloat(a.value, 64); err != nil {
				value()
			}
		case "dir":
			switch a.value {
			case "forward", "back", "both", "none":
			default:
				value()
			}
		case "constraint":
			if _, ok := boolean(a.value); !ok {
				value()
			}
		default:
			ignored()
		}
	default:
		switch {
		case sc.parent == nil && a.name == "label":
		case sc.parent == nil && a.name == "labelloc":
			// The title is drawn above: labelloc=t (or top) says so.
			if !strings.HasPrefix(strings.ToLower(a.value), "t") {
				value()
			}
		case sc.parent == nil && a.name == "rankdir":
			if _, ok := direction(a.value); !ok {
				value()
			}
		case sc.cluster >= 0 && a.name == "label":
		case sc.parent != nil && a.name == "rank":
			if _, ok := rankPlace(a.value); !ok {
				value()
			}
		case a.name == "label":
			p.note("subgraph label", a.line, "the label of a subgraph that is not a cluster is not drawn: name it cluster_... to draw a frame")
		default:
			ignored()
		}
	}
	return nil
}

func direction(v string) (graphmodel.Direction, bool) {
	switch strings.ToUpper(v) {
	case "TB":
		return graphmodel.TB, true
	case "BT":
		return graphmodel.BT, true
	case "LR":
		return graphmodel.LR, true
	case "RL":
		return graphmodel.RL, true
	}
	return graphmodel.TB, false
}

// edgeStyle reads an edge's style list, such as "dashed, setlinewidth(3)".
// ok is false if a part of it is not understood (and ignored).
func edgeStyle(v string) (dotted, thick, hidden, ok bool) {
	ok = true
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		switch {
		case part == "dashed" || part == "dotted":
			dotted = true
		case part == "bold":
			thick = true
		case part == "invis" || part == "invisible":
			hidden = true
		case part == "solid" || part == "":
		case strings.HasPrefix(part, "setlinewidth(") && strings.HasSuffix(part, ")"):
			w, err := strconv.ParseFloat(strings.TrimSpace(part[len("setlinewidth("):len(part)-1]), 64)
			if err != nil {
				ok = false
			}
			thick = thick || w > 1
		default:
			ok = false
		}
	}
	return dotted, thick, hidden, ok
}

func head(v string) graphmodel.Head {
	switch v {
	case "none":
		return graphmodel.HeadNone
	case "dot", "odot":
		return graphmodel.HeadCircle
	case "tee":
		return graphmodel.HeadCross // Graphviz has no cross; Write writes tee for one
	}
	return graphmodel.HeadArrow
}

// build makes the Model (DESIGN.md §9.2).
func (p *parser) build() (Graph, error) {
	var g Graph
	m := &g.Model
	if a, ok := p.graphAttrs.get("rankdir"); ok {
		m.Direction, _ = direction(a.value)
	}
	if a, ok := p.graphAttrs.get("label"); ok && a.value != "" {
		g.Title = labelLines(a.value, func(c byte) (string, bool) {
			return p.name, c == 'G'
		})
	}

	m.Nodes = p.nodes
	for n := range m.Nodes {
		id := m.Nodes[n].ID
		raw := `\N`
		if a, ok := p.nodeAttrs[n].get("label"); ok && a.value != "" {
			raw = a.value
		}
		text := substitute(raw, func(c byte) (string, bool) {
			switch c {
			case 'N':
				return id, true
			case 'G':
				return p.name, true
			}
			return "", false
		})
		if s, ok := p.nodeAttrs[n].get("shape"); ok && hasFields(text) &&
			(strings.EqualFold(s.value, "record") || strings.EqualFold(s.value, "Mrecord")) {
			return Graph{}, &Error{graphmodel.Diagnostic{
				Severity: graphmodel.Error,
				Code:     "syntax",
				Subject:  graphmodel.Subject{Node: id, Line: s.line},
				Message: fmt.Sprintf("record fields (| { } < >) are not supported in node %s: write the fields as label lines with \\n, or as separate nodes",
					id),
				Fixes: []string{"plain-label:" + id},
			}}
		}
		m.Nodes[n].Label = lines(text)
		if raw == " " {
			// label=" ", Graph::Easy's anonymous node: an empty box.
			m.Nodes[n].Label = []string{""}
		}
	}

	for _, r := range p.ranks {
		m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: r.nodes, Place: r.place, Line: r.line})
		if len(r.nodes) > 1 {
			m.Hints.Order = append(m.Hints.Order, graphmodel.NodeList{Nodes: r.nodes, Line: r.line})
		}
	}
	for _, e := range p.edges {
		style, _ := e.attrs.get("style")
		dotted, thick, hidden, _ := edgeStyle(style.value)
		if w, ok := e.attrs.get("penwidth"); ok {
			if f, err := strconv.ParseFloat(w.value, 64); err == nil && f > 1 {
				thick = true
			}
		}
		me := graphmodel.Edge{From: e.from, To: e.to, Line: e.line, Hidden: hidden}
		if c, ok := e.attrs.get("constraint"); ok {
			if v, ok := boolean(c.value); ok && !v {
				me.NoConstraint = true
			}
		}
		if hidden && e.from != e.to {
			for _, r := range p.ranks {
				if slices.Contains(r.nodes, e.from) && slices.Contains(r.nodes, e.to) {
					m.Hints.Beside = append(m.Hints.Beside, graphmodel.Pair{A: e.from, B: e.to, Line: e.line})
					break
				}
			}
		}
		switch {
		case dotted:
			me.Stroke = graphmodel.Dotted
		case thick:
			me.Stroke = graphmodel.Thick
		}
		dir := "none"
		if p.directed {
			dir = "forward"
		}
		if a, ok := e.attrs.get("dir"); ok {
			dir = a.value
		}
		ah, _ := e.attrs.get("arrowhead")
		at, _ := e.attrs.get("arrowtail")
		if dir == "forward" || dir == "both" {
			me.Head = head(ah.value)
		}
		if dir == "back" || dir == "both" {
			me.Tail = head(at.value)
		}
		if a, ok := e.attrs.get("label"); ok && a.value != "" {
			tail, hd := p.nodes[e.from].ID, p.nodes[e.to].ID
			op := "--"
			if p.directed {
				op = "->"
			}
			me.Label = strings.Join(labelLines(a.value, func(c byte) (string, bool) {
				switch c {
				case 'E':
					return tail + op + hd, true
				case 'T':
					return tail, true
				case 'H':
					return hd, true
				case 'G':
					return p.name, true
				}
				return "", false
			}), "\n")
		}
		m.Edges = append(m.Edges, me)
	}

	m.Groups = p.groups
	for gi := range m.Groups {
		if a, ok := p.groupAttrs[gi].get("label"); ok && a.value != "" {
			id := m.Groups[gi].ID
			m.Groups[gi].Label = labelLines(a.value, func(c byte) (string, bool) {
				return id, c == 'G'
			})
		}
	}
	for n, gi := range p.nodeGroup {
		for ; gi >= 0; gi = m.Groups[gi].Parent {
			m.Groups[gi].Members = append(m.Groups[gi].Members, n)
		}
	}
	return g, nil
}

// hasFields reports whether a record label has fields: an unescaped |, {,
// }, < or >.
func hasFields(label string) bool {
	for i := 0; i < len(label); i++ {
		switch label[i] {
		case '\\':
			i++
		case '|', '{', '}', '<', '>':
			return true
		}
	}
	return false
}
