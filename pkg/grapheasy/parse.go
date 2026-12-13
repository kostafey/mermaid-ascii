// SPDX-License-Identifier: GPL-2.0-or-later

// Package grapheasy reads Graph::Easy's own notation into a graphmodel.Model:
//
//	graph { flow: south; }
//	[ Bonn ] -- train --> [ Berlin ], [ Ulm ]
//	( Backend: [ api ] ==> [ worker ] )
//
// It follows Graph::Easy 0.76's parser (Parser.pm, with the attribute
// handling of Attributes.pm and Node.pm's label): the text is read as
// its fragments are, a node, a node list, an edge and the node it leads
// to, a group's start and end, a block of attributes, a class selector,
// with the same meaning; only what the model has no place for is left
// out, with a diagnostic (DESIGN.md §9.4).
package grapheasy

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// Graph is what Parse reads: the model and the graph's own label, drawn as
// a title above the drawing.
type Graph struct {
	Model graphmodel.Model
	Title []string
}

// Error is a syntax error, as the diagnostic to report.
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

// attrs are "name: value" pairs, in the order written; a later one wins.
type attrs [][2]string

func (a attrs) get(name string) (string, bool) {
	for i := len(a) - 1; i >= 0; i-- {
		if a[i][0] == name {
			return a[i][1], true
		}
	}
	return "", false
}

type node struct {
	id        string
	attrs     attrs
	group     int // the group it was last mentioned in, -1
	line      int
	anonymous bool // [ ]
}

type edge struct {
	from, to    int
	pattern     string // the edge's style as written: "--", "==", ".-"...
	label       string
	labelled    bool
	attrs       attrs
	bidi, undir bool
	line        int
}

type group struct {
	name      string
	attrs     attrs
	parent    int
	line      int
	anonymous bool // ( [ A ] ): no title
}

// ref is an entry of the left-hand stack: a node, or a group after ")".
type ref struct {
	group bool
	i     int
}

// edgeSpec is an edge as written, kept to link the nodes of a list that
// follows it: "[ A ] -> [ B ], [ C ]".
type edgeSpec struct {
	pattern     string
	label       string
	labelled    bool
	attrs       attrs
	bidi, undir bool
}

type parser struct {
	text string
	pos  int
	ends []int // the offset in text where each source line ends, by line

	nodes     []node
	nodeIndex map[string]int // lookup only
	edges     []edge
	groups    []group
	classes   map[string]attrs // lookup only: "node", "edge.red", ".red"...
	ids       int              // Graph::Easy's object counter: names anonymous nodes and groups
	sameRank  [][]int          // nodes set to rank: same together

	stack      []ref
	leftEdge   *edgeSpec
	leftStack  []ref
	groupStack []int

	diags []graphmodel.Diagnostic
	noted map[string]bool // lookup only
}

var (
	hexColour   = regexp.MustCompile(`:\s*("?)(#(?:[a-fA-F0-9]{6}|[a-fA-F0-9]{3}))("?)`)
	commentLine = regexp.MustCompile(`^\s*(#|$)`)
)

// prepare joins the source lines as Graph::Easy reads them: empty and
// commented lines dropped, tabs made spaces, a colour #fff after a colon
// kept from being a comment, a comment cut off, trailing blanks removed,
// and the lines put together with nothing between them.
func (p *parser) prepare(src string) {
	src = strings.ReplaceAll(strings.ReplaceAll(src, "\r\n", "\n"), "\r", "\n")
	var b strings.Builder
	for k, line := range strings.Split(src, "\n") {
		if !commentLine.MatchString(line) {
			line = strings.ReplaceAll(line, "\t", " ")
			line = hexColour.ReplaceAllString(line, `: $1\$2$3`)
			for i := 0; i < len(line); i++ {
				if line[i] == '#' && (i == 0 || line[i-1] != '\\') {
					line = line[:i]
					break
				}
			}
			b.WriteString(strings.TrimRight(line, " \t"))
		}
		for len(p.ends) <= k {
			p.ends = append(p.ends, b.Len())
		}
	}
	p.text = b.String()
}

// line is the source line the text at offset at comes from.
func (p *parser) line(at int) int {
	for k, end := range p.ends {
		if at < end {
			return k + 1
		}
	}
	return len(p.ends)
}

// Parse reads one graph in Graph::Easy's notation. A syntax error stops
// it, with an *Error. The diagnostics that come with a graph say what in
// it is not drawn.
func Parse(src string) (Graph, []graphmodel.Diagnostic, error) {
	p := &parser{
		nodeIndex: map[string]int{},
		classes:   map[string]attrs{},
		noted:     map[string]bool{},
	}
	p.prepare(src)
	for {
		p.skipSpace()
		if p.pos >= len(p.text) {
			break
		}
		ok, err := p.statement()
		if err != nil {
			return Graph{}, nil, err
		}
		if !ok {
			return Graph{}, nil, p.unreadable()
		}
	}
	g, err := p.build()
	if err != nil {
		return Graph{}, nil, err
	}
	return g, p.diags, nil
}

func (p *parser) skipSpace() {
	for p.pos < len(p.text) && isSpace(p.text[p.pos]) {
		p.pos++
	}
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

// unreadable is the error for text no fragment matches, with what most
// likely is wrong.
func (p *parser) unreadable() error {
	rest := p.text[p.pos:]
	line := p.line(p.pos)
	show := rest
	if len(show) > 40 {
		show = show[:40] + "..."
	}
	switch {
	case strings.HasPrefix(rest, "[") && !strings.Contains(rest, "]"):
		return syntaxError(line, fmt.Sprintf("the [ of a node is not closed: %q", show), "close-bracket")
	case strings.Contains(rest, "{") && !strings.Contains(rest[strings.Index(rest, "{"):], "}"):
		return syntaxError(line, fmt.Sprintf("the { of an attribute block is not closed: %q", show), "close-brace")
	case strings.HasPrefix(rest, ")"):
		return syntaxError(line, "a ) closes no group", "remove-paren")
	case len(rest) > 0 && strings.ContainsRune("<-=.~", rune(rest[0])):
		return syntaxError(line, fmt.Sprintf("cannot read the edge %q: an edge is -->, ==>, ..>, - >, ~~>, .-> or --, and a label goes between the same pattern on both sides, with blanks: -- label -->", show), "edge-label-form")
	}
	return syntaxError(line, fmt.Sprintf("cannot read %q", show))
}

// statement reads one fragment at p.pos, as the first of Graph::Easy's
// handlers that matches it does; false when none does.
func (p *parser) statement() (bool, error) {
	if ok, err := p.classSelector(); ok || err != nil {
		return ok, err
	}
	if ok, err := p.groupStart(); ok || err != nil {
		return ok, err
	}
	if ok, err := p.groupEnd(); ok || err != nil {
		return ok, err
	}
	if ok, err := p.strayAttributes(); ok || err != nil {
		return ok, err
	}
	if ok, err := p.nodeStatement(); ok || err != nil {
		return ok, err
	}
	if ok, err := p.commaNode(); ok || err != nil {
		return ok, err
	}
	return p.edgeStatement()
}

var (
	classSelector = regexp.MustCompile(`^\s*((?:\.\w+|graph|(?:edge|group|node)(?:\.\w+)?)(?:\s*,\s*(?:\.\w+|graph|(?:edge|group|node)(?:\.\w+)?))*)\s*\{\s*([^}]+?)\s*\}`)
	groupStart    = regexp.MustCompile(`^\s*\(\s*([^\[\)\(]*?)\s*([\[\)\(])`)
	groupEnd      = regexp.MustCompile(`^\s*\)\s*`)
	attrBlock     = regexp.MustCompile(`^\s*\{\s*([^}]+?)\s*\}`)
	optAttrBlock  = regexp.MustCompile(`^\s*\{([^}]+?)\}`)
	nodeRef       = regexp.MustCompile(`^\s*\[((?:\\.|[^\]\\])*)\]`)
	comma         = regexp.MustCompile(`^\s*,`)
)

// classSelector: "node { ... }", "edge.red, .foo { ... }", "graph { ... }".
func (p *parser) classSelector() (bool, error) {
	m := classSelector.FindStringSubmatchIndex(p.text[p.pos:])
	if m == nil {
		return false, nil
	}
	at := p.pos
	list, body := p.text[p.pos+m[2]:p.pos+m[3]], p.text[p.pos+m[4]:p.pos+m[5]]
	a, err := p.attributes(body, at)
	if err != nil {
		return true, err
	}
	for _, class := range strings.Split(list, ",") {
		class = strings.ToLower(strings.TrimSpace(class))
		p.classes[class] = append(p.classes[class], a...)
	}
	p.pos += m[1]
	p.stack, p.leftEdge, p.leftStack = nil, nil, nil
	return true, nil
}

// groupStart: "( Name [", "( Name (", or an empty group "( Name )".
func (p *parser) groupStart() (bool, error) {
	m := groupStart.FindStringSubmatchIndex(p.text[p.pos:])
	if m == nil {
		return false, nil
	}
	at := p.pos
	name, end := p.text[p.pos+m[2]:p.pos+m[3]], p.text[p.pos+m[4]:p.pos+m[5]]
	g := p.newGroup(name, p.line(at))
	if end == ")" {
		p.pos += m[1]
		p.stack = []ref{{group: true, i: g}}
		return true, nil
	}
	p.pos += m[4] // the "[" or "(" stays, to be read next
	p.groupStack = append(p.groupStack, g)
	return true, nil
}

// groupEnd: ")" with optional attributes; the group is then the left side.
func (p *parser) groupEnd() (bool, error) {
	m := groupEnd.FindStringIndex(p.text[p.pos:])
	if m == nil {
		return false, nil
	}
	at := p.pos
	if len(p.groupStack) == 0 {
		return true, syntaxError(p.line(at), "a ) closes no group", "remove-paren")
	}
	p.pos += m[1]
	g := p.groupStack[len(p.groupStack)-1]
	p.groupStack = p.groupStack[:len(p.groupStack)-1]
	if a, ok, err := p.optionalAttributes(); err != nil {
		return true, err
	} else if ok {
		p.groups[g].attrs = append(p.groups[g].attrs, a...)
	}
	p.stack = []ref{{group: true, i: g}}
	return true, nil
}

// strayAttributes: "{ ... }" after a node or list read before it; for the
// group being read when there is none.
func (p *parser) strayAttributes() (bool, error) {
	m := attrBlock.FindStringSubmatchIndex(p.text[p.pos:])
	if m == nil {
		return false, nil
	}
	at := p.pos
	a, err := p.attributes(p.text[p.pos+m[2]:p.pos+m[3]], at)
	if err != nil {
		return true, err
	}
	p.pos += m[1]
	stack := p.stack
	if len(stack) == 0 {
		for _, g := range p.groupStack {
			stack = append(stack, ref{group: true, i: g})
		}
		if len(stack) > 0 {
			stack = stack[len(stack)-1:]
		}
	}
	if len(stack) == 0 {
		return true, syntaxError(p.line(at), "attributes, but no node or group before them to take them")
	}
	p.applyAll(stack, a)
	return true, nil
}

// nodeStatement: "[ A ]" with optional attributes, starting a new
// statement.
func (p *parser) nodeStatement() (bool, error) {
	name, ok := p.matchNode()
	if !ok {
		return false, nil
	}
	at := p.pos
	p.pos += len(name.raw)
	a, _, err := p.optionalAttributes()
	if err != nil {
		return true, err
	}
	n, err := p.newNode(name.text, p.line(at))
	if err != nil {
		return true, err
	}
	p.applyAll([]ref{{i: n}}, a)
	p.stack = []ref{{i: n}}
	p.leftEdge, p.leftStack = nil, nil
	return true, nil
}

// commaNode: ", [ B ]" with optional attributes, adding to the node list;
// after an edge, the edge leads to it too.
func (p *parser) commaNode() (bool, error) {
	m := comma.FindStringIndex(p.text[p.pos:])
	if m == nil {
		return false, nil
	}
	save := p.pos
	p.pos += m[1]
	name, ok := p.matchNode()
	if !ok {
		p.pos = save
		return false, nil
	}
	at := p.pos
	p.pos += len(name.raw)
	a, _, err := p.optionalAttributes()
	if err != nil {
		return true, err
	}
	n, err := p.newNode(name.text, p.line(at))
	if err != nil {
		return true, err
	}
	// Graph::Easy sets a list's attributes on every node of it so far.
	p.applyAll(append(slices.Clone(p.stack), ref{i: n}), a)
	p.stack = append(p.stack, ref{i: n})
	if p.leftEdge != nil {
		if err := p.link(p.leftStack, []ref{{i: n}}, *p.leftEdge, p.line(at)); err != nil {
			return true, err
		}
	}
	return true, nil
}

// edgeStatement: an edge with optional attributes and the node it leads
// to, continuing the statement: "-- label --> { ... } [ B ] { ... }". An
// edge to a group is not drawn.
func (p *parser) edgeStatement() (bool, error) {
	if len(p.stack) == 0 {
		return false, nil
	}
	start := p.pos
	for _, e := range matchEdges(p.text, p.pos) {
		p.pos = e.end
		a, _, err := p.optionalAttributes()
		if err != nil {
			return true, err
		}
		if name, ok := p.matchNode(); ok {
			at := p.pos
			p.pos += len(name.raw)
			na, _, err := p.optionalAttributes()
			if err != nil {
				return true, err
			}
			spec := edgeSpec{pattern: e.pattern, label: e.label, labelled: e.labelled, attrs: a, bidi: e.bidi, undir: e.undir}
			// The right-hand node is made before the edges, as in Graph::Easy.
			n, err := p.newNode(name.text, p.line(at))
			if err != nil {
				return true, err
			}
			p.applyAll([]ref{{i: n}}, na)
			if err := p.link(p.stack, []ref{{i: n}}, spec, p.line(e.at)); err != nil {
				return true, err
			}
			p.leftEdge, p.leftStack = &spec, p.stack
			p.stack = []ref{{i: n}}
			return true, nil
		}
		if groupStart.MatchString(p.text[p.pos:]) {
			return true, syntaxError(p.line(e.at), "an edge to a group is not supported: draw it to a node in the group", "edge-to-node")
		}
	}
	p.pos = start
	return false, nil
}

type nodeName struct{ raw, text string }

func (p *parser) matchNode() (nodeName, bool) {
	m := nodeRef.FindStringSubmatch(p.text[p.pos:])
	if m == nil {
		return nodeName{}, false
	}
	return nodeName{raw: m[0], text: m[1]}, true
}

// optionalAttributes reads a "{ ... }" if one follows.
func (p *parser) optionalAttributes() (attrs, bool, error) {
	m := optAttrBlock.FindStringSubmatchIndex(p.text[p.pos:])
	if m == nil {
		return nil, false, nil
	}
	at := p.pos
	a, err := p.attributes(p.text[p.pos+m[2]:p.pos+m[3]], at)
	if err != nil {
		return nil, true, err
	}
	p.pos += m[1]
	return a, true, nil
}

var singleAttr = regexp.MustCompile(`^\s*([^:]+?)\s*:\s*("(?:\\"|[^"])+"|(?:\\;|[^;])+?)(?:\s*;\s*|\s*$)`)

// attributes reads "name: value; name: value" (Parser.pm
// _parse_attributes): a value may be quoted, and \; is a semicolon.
func (p *parser) attributes(text string, at int) (attrs, error) {
	var out attrs
	text = strings.TrimSpace(text)
	for text != "" {
		m := singleAttr.FindStringSubmatch(text)
		if m == nil {
			return nil, syntaxError(p.line(at), fmt.Sprintf("cannot read the attribute %q: write name: value;", text), "attribute-form")
		}
		name := strings.ToLower(strings.TrimSpace(m[1]))
		if alias, ok := aliases[name]; ok {
			name = alias
		}
		out = append(out, [2]string{name, unquoteAttribute(unquote(m[2], false))})
		text = strings.TrimSpace(text[len(m[0]):])
	}
	return out, nil
}

var (
	escaped = regexp.MustCompile(`\\([\[\(\{\}\]\)#<>\-\.\=])`)
	blanks  = regexp.MustCompile(`\s+`)

	// aliases are the attribute names Graph::Easy also takes with a hyphen.
	aliases = map[string]string{ // lookup only
		"auto-label": "autolabel", "auto-link": "autolink", "auto-title": "autotitle",
		"arrow-style": "arrowstyle", "arrow-shape": "arrowshape",
		"border-color": "bordercolor", "border-style": "borderstyle", "border-width": "borderwidth",
		"font-size": "fontsize", "label-color": "labelcolor", "label-pos": "labelpos",
		"text-style": "textstyle", "text-wrap": "textwrap",
		"point-style": "pointstyle", "point-shape": "pointshape",
	}

	quotedValue  = regexp.MustCompile(`^["'](.*)["']$`)
	backslashed  = regexp.MustCompile(`\\([#"';\\])`)
	badPercent   = regexp.MustCompile(`%[^2-7][a-fA-F0-9]|%7f`)
	goodPercent  = regexp.MustCompile(`%[2-7][a-fA-F0-9]`)
	autolabelLen = regexp.MustCompile(`^name\s*,\s*`)
)

// unquoteAttribute is what Graph::Easy does to a value as it stores it
// (Attributes.pm unquote_attribute): quotes around it dropped, \#, \",
// \', \; and \\ unescaped, %00 to %1f, %7f and bytes above %7f dropped,
// and the other %XX decoded.
func unquoteAttribute(v string) string {
	if m := quotedValue.FindStringSubmatch(v); m != nil {
		v = m[1]
	}
	v = backslashed.ReplaceAllString(v, "$1")
	v = badPercent.ReplaceAllString(v, "")
	return goodPercent.ReplaceAllStringFunc(v, func(x string) string {
		n, _ := strconv.ParseUint(x[1:], 16, 8)
		return string(rune(n))
	})
}

// unquote turns \[, \#, \- etc. into the character and, unless keep,
// runs of blanks into one (Parser.pm _unquote).
func unquote(s string, keep bool) string {
	s = escaped.ReplaceAllString(s, "$1")
	if !keep {
		s = blanks.ReplaceAllString(s, " ")
	}
	return s
}

// newGroup makes a group, nested in the group being read; an unnamed one
// is called "Group #<id>", as Graph::Easy calls it.
func (p *parser) newGroup(name string, line int) int {
	id := p.ids
	p.ids++
	name = strings.TrimSpace(unquote(name, false))
	anonymous := name == ""
	if anonymous {
		name = fmt.Sprintf("Group #%d", id)
	}
	parent := -1
	if len(p.groupStack) > 0 {
		parent = p.groupStack[len(p.groupStack)-1]
	}
	p.groups = append(p.groups, group{name: name, parent: parent, line: line, anonymous: anonymous})
	return len(p.groups) - 1
}

var splitNode = regexp.MustCompile(`[^\\]\|`)

// newNode finds or makes the node written as name, and moves it into the
// group being read, as Graph::Easy does with every mention. An empty name
// is a new anonymous node, "#<id>"; a name split by | is a node of
// several cells, not supported.
func (p *parser) newNode(raw string, line int) (int, error) {
	name := unquote(raw, true)
	anonymous := strings.TrimSpace(name) == ""
	if !anonymous && splitNode.MatchString(name) {
		n := strings.TrimSpace(blanks.ReplaceAllString(name, " "))
		return 0, &Error{graphmodel.Diagnostic{
			Severity: graphmodel.Error, Code: "syntax",
			Subject: graphmodel.Subject{Node: n, Line: line},
			Message: fmt.Sprintf("nodes of several cells, [ %s ], are not supported: write separate nodes, or \\| for a | in the name", n),
			Fixes:   []string{"escape-pipe:" + n},
		}}
	}
	var i int
	if anonymous {
		i = len(p.nodes)
		p.nodes = append(p.nodes, node{id: fmt.Sprintf("#%d", p.ids), group: -1, line: line, anonymous: true})
		p.ids++
		p.note("anonymous", line, "an anonymous node [ ] is drawn as an empty box; Graph::Easy leaves it blank", "anonymous-node")
	} else {
		name = strings.ReplaceAll(blanks.ReplaceAllString(strings.TrimSpace(name), " "), `\|`, "|")
		var ok bool
		if i, ok = p.nodeIndex[name]; !ok {
			i = len(p.nodes)
			p.nodeIndex[name] = i
			p.nodes = append(p.nodes, node{id: name, group: -1, line: line})
			p.ids++
		}
	}
	if len(p.groupStack) > 0 {
		p.nodes[i].group = p.groupStack[len(p.groupStack)-1]
	}
	return i, nil
}

// applyAll sets attributes on every node or group of refs; rank: same
// set on several nodes at once puts them on one rank.
func (p *parser) applyAll(refs []ref, a attrs) {
	if len(a) == 0 {
		return
	}
	var ns []int
	for _, r := range refs {
		if r.group {
			p.groups[r.i].attrs = append(p.groups[r.i].attrs, a...)
		} else {
			p.nodes[r.i].attrs = append(p.nodes[r.i].attrs, a...)
			ns = append(ns, r.i)
		}
	}
	if v, ok := a.get("rank"); ok && v == "same" && len(ns) > 1 {
		p.sameRank = append(p.sameRank, ns)
	}
}

// link makes an edge from every node of left to every node of right, in
// that order (Parser.pm _link_lists). A group on either side is not
// supported.
func (p *parser) link(left, right []ref, e edgeSpec, line int) error {
	for _, l := range left {
		for _, r := range right {
			if l.group || r.group {
				return syntaxError(line, "an edge from a group is not supported: draw it from a node in the group", "edge-to-node")
			}
			p.ids++
			p.edges = append(p.edges, edge{from: l.i, to: r.i, pattern: e.pattern, label: e.label, labelled: e.labelled,
				attrs: slices.Clone(e.attrs), bidi: e.bidi, undir: e.undir, line: line})
		}
	}
	return nil
}

// note reports, once per key, something in the source that is not drawn.
func (p *parser) note(key string, line int, message string, code ...string) {
	if p.noted[key] {
		return
	}
	p.noted[key] = true
	c := "ignored-attribute"
	if len(code) > 0 {
		c = code[0]
	}
	p.diags = append(p.diags, graphmodel.Diagnostic{
		Severity: graphmodel.Info, Code: c,
		Subject: graphmodel.Subject{Line: line},
		Message: message,
	})
}

// resolve is attribute name of an object of kind ("node", "edge",
// "group"): its own, else its class's (kind.class, then .class), else the
// kind's.
func (p *parser) resolve(kind string, own attrs, name string) (string, bool) {
	if v, ok := own.get(name); ok {
		return v, true
	}
	if class, ok := own.get("class"); ok {
		class = strings.ToLower(class)
		for _, c := range []string{kind + "." + class, "." + class} {
			if v, ok := p.classes[c].get(name); ok {
				return v, true
			}
		}
	}
	return p.classes[kind].get(name)
}

// used are the attributes drawn, by kind; any other is reported once.
var used = map[string][]string{ // lookup only
	"graph": {"flow", "label", "autolabel"},
	"node":  {"label", "class", "rank", "autolabel"},
	"edge":  {"label", "class", "style", "arrowstyle", "arrowshape", "autolabel"},
	"group": {"label", "class", "autolabel"},
}

// shorten cuts a label longer than autolabel, inherited from the graph,
// to its start, " ... " and its end, as Graph::Easy's label() does for
// ASCII output.
func (p *parser) shorten(kind string, own attrs, label string) string {
	v, ok := p.resolve(kind, own, "autolabel")
	if !ok {
		v, ok = p.classes["graph"].get("autolabel")
	}
	if !ok || label == "" {
		return label
	}
	n, err := strconv.Atoi(strings.TrimSpace(autolabelLen.ReplaceAllString(v, "")))
	if err != nil {
		return label
	}
	n = min(max(n, -n), 99999)
	runes := []rune(label)
	if len(runes) <= n {
		return label
	}
	k := max(n/2-3, 0)
	return string(runes[:k]) + " ... " + string(runes[len(runes)-k:])
}

func (p *parser) check(kind string, a attrs, line int) {
	for _, kv := range a {
		if !slices.Contains(used[kind], kv[0]) {
			p.note(kind+" "+kv[0], line, fmt.Sprintf("%s attribute %s is ignored", kind, kv[0]))
		}
	}
}

var styles = []struct {
	re    *regexp.Regexp
	style string
}{ // Parser.pm _edge_style, in its order: a later match wins
	{regexp.MustCompile(`^(= )+$`), "double-dash"},
	{regexp.MustCompile(`^=+$`), "double"},
	{regexp.MustCompile(`^\.+$`), "dotted"},
	{regexp.MustCompile(`^(- )+$`), "dashed"},
	{regexp.MustCompile(`^(..-)+$`), "dot-dot-dash"},
	{regexp.MustCompile(`^(\.-)+$`), "dot-dash"},
	{regexp.MustCompile(`^~+$`), "wave"},
	{regexp.MustCompile(`^#+$`), "bold"},
}

// patternStyle is the style an edge pattern stands for, "" for none.
func patternStyle(pattern string) string {
	style := ""
	for _, s := range styles {
		if s.re.MatchString(pattern) {
			style = s.style
		}
	}
	return style
}

var (
	dottedStyle = regexp.MustCompile(`^(dot|dash|wave)`)
	thickStyle  = regexp.MustCompile(`^(bold|broad|wide|double)`)
)

// stroke is the line drawn for a Graph::Easy edge style; hidden for
// invisible.
func stroke(style string) (graphmodel.Stroke, bool) {
	switch {
	case strings.HasPrefix(style, "invisible"):
		return graphmodel.Solid, true
	case dottedStyle.MatchString(style):
		return graphmodel.Dotted, false
	case thickStyle.MatchString(style):
		return graphmodel.Thick, false
	}
	return graphmodel.Solid, false
}

var labelBreak = regexp.MustCompile(`\\[nrlc]`)

// labelLines splits a label into lines as Graph::Easy draws it: at \n, \r,
// \l and \c not escaped, each line trimmed, \| a bar and \\ a backslash.
func labelLines(label string) []string {
	var out []string
	rest := label
	for {
		cut := -1
		for _, m := range labelBreak.FindAllStringIndex(rest, -1) {
			if m[0] == 0 || rest[m[0]-1] != '\\' {
				cut = m[0]
				break
			}
		}
		part := rest
		if cut >= 0 {
			part = rest[:cut]
		}
		part = strings.ReplaceAll(strings.ReplaceAll(part, `\|`, "|"), `\\`, `\`)
		out = append(out, strings.TrimSpace(part))
		if cut < 0 {
			return out
		}
		rest = rest[cut+2:]
	}
}

// direction reads a flow: east, south, west, north, their synonyms, or
// degrees.
func direction(v string) (graphmodel.Direction, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "east", "right", "forward", "front", "90":
		return graphmodel.LR, true
	case "south", "down", "180":
		return graphmodel.TB, true
	case "west", "left", "back", "270":
		return graphmodel.RL, true
	case "north", "up", "0":
		return graphmodel.BT, true
	}
	return graphmodel.LR, false
}

// build makes the Model.
func (p *parser) build() (Graph, error) {
	var g Graph
	m := &g.Model
	ga := p.classes["graph"]
	p.check("graph", ga, 0)
	m.Direction = graphmodel.LR // Graph::Easy flows east
	if v, ok := ga.get("flow"); ok {
		if d, ok := direction(v); ok {
			m.Direction = d
		} else {
			p.note("flow="+v, 0, fmt.Sprintf("flow %s is ignored", v))
		}
	}
	if v, ok := ga.get("label"); ok && v != "" {
		g.Title = labelLines(v)
	}

	ranks := map[string][]int{} // lookup only: rank number → nodes
	var rankOrder []string
	for i, n := range p.nodes {
		p.check("node", n.attrs, n.line)
		label := n.id
		if n.anonymous {
			label = ""
		}
		if v, ok := p.resolve("node", n.attrs, "label"); ok {
			label = v
		}
		label = p.shorten("node", n.attrs, label)
		m.Nodes = append(m.Nodes, graphmodel.Node{ID: n.id, Label: labelLines(label), Line: n.line})
		if v, ok := n.attrs.get("rank"); ok && v != "same" && v != "auto" {
			if _, err := strconv.Atoi(v); err == nil {
				if _, seen := ranks[v]; !seen {
					rankOrder = append(rankOrder, v)
				}
				ranks[v] = append(ranks[v], i)
			}
		}
	}
	for _, ns := range p.sameRank {
		m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: dedupe(ns), Line: p.nodes[ns[0]].line})
	}
	for _, v := range rankOrder {
		if ns := ranks[v]; len(ns) > 1 {
			m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: ns, Line: p.nodes[ns[0]].line})
		}
	}

	for _, e := range p.edges {
		p.check("edge", e.attrs, e.line)
		// The pattern's style is the edge's own, under its attributes and
		// over its class's.
		style, ok := e.attrs.get("style")
		if !ok {
			style = patternStyle(e.pattern)
		}
		if style == "" {
			style, _ = p.resolve("edge", nil, "style")
			if class, ok := e.attrs.get("class"); ok {
				style, _ = p.resolve("edge", attrs{{"class", class}}, "style")
			}
		}
		me := graphmodel.Edge{From: e.from, To: e.to, Line: e.line}
		me.Stroke, me.Hidden = stroke(style)
		label := e.label
		if v, ok := p.resolve("edge", e.attrs, "label"); ok && (!e.labelled || hasOwn(e.attrs, "label")) {
			label = v
		}
		if label = p.shorten("edge", e.attrs, label); label != "" {
			me.Label = strings.Join(labelLines(label), "\n")
		}
		head := graphmodel.HeadArrow
		if v, ok := p.resolve("edge", e.attrs, "arrowshape"); ok {
			switch v {
			case "dot", "inv-dot":
				head = graphmodel.HeadCircle
			case "x", "cross":
				head = graphmodel.HeadCross
			}
		}
		if v, ok := p.resolve("edge", e.attrs, "arrowstyle"); ok && v == "none" {
			head = graphmodel.HeadNone
		}
		switch {
		case e.undir:
		case e.bidi:
			me.Head, me.Tail = head, head
		default:
			me.Head = head
		}
		m.Edges = append(m.Edges, me)
	}

	for _, gr := range p.groups {
		p.check("group", gr.attrs, gr.line)
		mg := graphmodel.Group{ID: gr.name, Parent: gr.parent, Line: gr.line}
		label := gr.name
		if gr.anonymous {
			label = ""
		}
		if v, ok := p.resolve("group", gr.attrs, "label"); ok {
			label = v
		}
		if label = p.shorten("group", gr.attrs, label); label != "" {
			mg.Label = labelLines(label)
		}
		m.Groups = append(m.Groups, mg)
	}
	for n, nd := range p.nodes {
		for gi := nd.group; gi >= 0; gi = m.Groups[gi].Parent {
			m.Groups[gi].Members = append(m.Groups[gi].Members, n)
		}
	}
	return g, nil
}

func hasOwn(a attrs, name string) bool {
	_, ok := a.get(name)
	return ok
}

func dedupe(ns []int) []int {
	var out []int
	for _, n := range ns {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}
