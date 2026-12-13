// SPDX-License-Identifier: GPL-2.0-or-later

package render

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/dot"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/er"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graph"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/grapheasy"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/verify"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/sequence"
)

// Exit codes (docs/gridlayout/DIAGNOSTICS.md).
const (
	ExitOK         = 0 // drawn; warnings allowed
	ExitSyntax     = 1 // the source cannot be read
	ExitInternal   = 2 // a fault of the program
	ExitRejected   = 3 // read, but not laid out
	ExitIncomplete = 4 // laid out with an edge, a label or time missing
)

// Report is the outcome of rendering a diagram: the drawing, what was
// found on the way, and the exit code.
type Report struct {
	// Output is what to print: the drawing, its title above it, ending in
	// a newline; empty when nothing was drawn. For ExitIncomplete it holds
	// the partial drawing, which the CLI prints only when asked to.
	Output        string
	Width, Height int // of Output, in terminal columns and lines
	Diagnostics   []graphmodel.Diagnostic
	Exit          int
	// Model and Placed are what the easy layout drew, labels wrapped to
	// fit included; zero when it did not draw.
	Model  graphmodel.Model
	Placed graphmodel.Placed
	// Version is the program's version, for the JSON report; the CLI sets
	// it, and "" leaves it out.
	Version string
}

// tooManyNodes is the node count above which a diagram is reported as
// hard to read.
const tooManyNodes = 40

// Run renders a diagram. Mermaid flowcharts go to the layout config.Layout
// names; DOT always goes to the easy layout, and the classic one is
// refused for it. Sequence and ER diagrams, and flowcharts with the
// classic layout, are rendered as upstream does, an error being exit 1.
func Run(input string, config *diagram.Config) (r Report) {
	if config == nil {
		config = diagram.DefaultConfig()
	}
	defer func() {
		if p := recover(); p != nil {
			r = Report{Exit: ExitInternal, Diagnostics: []graphmodel.Diagnostic{{
				Severity: graphmodel.Error,
				Code:     "internal",
				Message:  fmt.Sprintf("internal error: %v", p),
			}}}
		}
	}()

	body, title := diagram.StripFrontmatter(input)
	offset := strings.Count(input, "\n") - strings.Count(body, "\n")
	syntax := config.From
	if syntax == "" || syntax == "auto" {
		syntax = DetectSyntax(body)
	}

	toDOT := config.To == "dot"
	var m graphmodel.Model
	var diags []graphmodel.Diagnostic
	switch {
	case syntax == "dot" || syntax == "graph-easy":
		if config.Layout == "classic" && !toDOT {
			name := map[string]string{"dot": "DOT", "graph-easy": "Graph::Easy's notation"}[syntax]
			return Report{Exit: ExitRejected, Diagnostics: []graphmodel.Diagnostic{{
				Severity: graphmodel.Error,
				Code:     "rejected",
				Message:  name + " is drawn only by the easy layout",
				Fixes:    []string{"layout:easy"},
			}}}
		}
		var gt []string
		var err error
		if syntax == "dot" {
			var g dot.Graph
			g, diags, err = dot.Parse(body)
			m, gt = g.Model, g.Title
		} else {
			var g grapheasy.Graph
			g, diags, err = grapheasy.Parse(body)
			m, gt = g.Model, g.Title
		}
		if err != nil {
			return syntaxReport(err, offset)
		}
		if title == "" {
			title = strings.Join(gt, "\n")
		}
	case sequence.IsSequenceDiagram(strings.TrimSpace(body)) || er.IsErDiagram(strings.TrimSpace(body)):
		if toDOT {
			return Report{Exit: ExitRejected, Diagnostics: []graphmodel.Diagnostic{{
				Severity: graphmodel.Error,
				Code:     "rejected",
				Message:  "only graphs can be written as DOT, not sequence or ER diagrams",
			}}}
		}
		return runUpstream(input, config)
	case config.Layout != "easy" && !toDOT:
		return runUpstream(input, config)
	default:
		props, err := graph.Parse(body, "cli")
		if err != nil {
			return syntaxReport(err, offset)
		}
		m, diags = screenMermaid(props.Model())
		diags = append(diags, MermaidHints(body, &m)...)
	}

	if toDOT {
		r = writeDOT(m, diags, title)
	} else {
		r = layoutEasy(m, diags, config)
	}
	if title != "" && r.Output != "" && !toDOT {
		r.Output = title + "\n\n" + r.Output
		r.Width, r.Height = displayWidth(r.Output), strings.Count(r.Output, "\n")+1
	}
	if r.Output != "" {
		r.Output += "\n"
	}
	for i := range r.Diagnostics {
		if r.Diagnostics[i].Subject.Line > 0 {
			r.Diagnostics[i].Subject.Line += offset
		}
	}
	return r
}

// writeDOT is the report for --to dot: the model written as DOT
// (dot.Write), the title as the graph's label.
func writeDOT(m graphmodel.Model, diags []graphmodel.Diagnostic, title string) Report {
	r := Report{Diagnostics: diags, Model: m}
	if hasError(diags) {
		r.Exit = ExitSyntax
		return r
	}
	var lines []string
	if title != "" {
		lines = strings.Split(title, "\n")
	}
	text, found := dot.Write(m, lines)
	r.Diagnostics = append(r.Diagnostics, found...)
	r.Output = strings.TrimSuffix(text, "\n")
	r.Width, r.Height = displayWidth(r.Output), strings.Count(r.Output, "\n")+1
	return r
}

// DetectSyntax tells DOT from Mermaid by the first line that is neither
// blank nor a comment (DESIGN.md §9.3): "strict", "digraph", or "graph"
// followed by "{" or by a name is DOT; anything else, "graph TD" included,
// is Mermaid.
func DetectSyntax(input string) string {
	inComment := false
	lines := strings.Split(input, "\n")
	for k, line := range lines {
		line = strings.TrimSpace(line)
		if inComment {
			if _, rest, ok := strings.Cut(line, "*/"); ok {
				inComment, line = false, strings.TrimSpace(rest)
			} else {
				continue
			}
		}
		if strings.HasPrefix(line, "/*") {
			if _, rest, ok := strings.Cut(line[2:], "*/"); ok {
				line = strings.TrimSpace(rest)
			} else {
				inComment = true
				continue
			}
		}
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#") {
			continue
		}
		// Comments inside the line are blanks: strict/**/digraph/**/{
		line = inlineComment.ReplaceAllString(line, " ")
		if strings.HasPrefix(line, "[") || strings.HasPrefix(line, "(") {
			return "graph-easy"
		}
		// The selector's { may be on a later line.
		rest := strings.Join(append([]string{line}, lines[k+1:]...), "\n")
		if m := classSelector.FindStringSubmatch(rest); m != nil {
			// "graph {" opens a DOT graph or Graph::Easy's graph
			// attributes; those are "name: value", with no = and no edge.
			if m[1] != "graph" || graphEasyAttributes(rest) {
				return "graph-easy"
			}
			return "dot"
		}
		fields := strings.Fields(strings.ReplaceAll(line, "{", " { "))
		switch first := strings.ToLower(fields[0]); {
		case first == "strict" || first == "digraph":
			return "dot"
		case first == "graph" && len(fields) > 1 && !mermaidDirection.MatchString(strings.TrimRight(fields[1], ";")):
			return "dot"
		}
		return "mermaid"
	}
	return "mermaid"
}

// classSelector is the start of a Graph::Easy class selector: "node {",
// "edge.red, .big {", "graph {".
var classSelector = regexp.MustCompile(`^(\.\w+|graph|(?:edge|group|node)(?:\.\w+)?)(?:\s*,\s*(?:\.\w+|graph|(?:edge|group|node)(?:\.\w+)?))*\s*\{`)

// graphEasyAttributes reports whether the first { } block of text holds
// Graph::Easy attributes, "name: value", rather than DOT statements.
func graphEasyAttributes(text string) bool {
	_, body, _ := strings.Cut(text, "{")
	body, _, _ = strings.Cut(body, "}")
	return strings.Contains(body, ":") && !strings.ContainsAny(body, "=") &&
		!strings.Contains(body, "->") && !strings.Contains(body, "--")
}

var (
	mermaidDirection = regexp.MustCompile(`^(?i:TD|TB|BT|LR|RL)$`)
	inlineComment    = regexp.MustCompile(`/\*.*?\*/`)
)

// syntaxReport is exit 1 for a parser's error.
func syntaxReport(err error, offset int) Report {
	d := graphmodel.Diagnostic{Severity: graphmodel.Error, Code: "syntax", Message: err.Error()}
	var de *dot.Error
	var ge *grapheasy.Error
	switch {
	case errors.As(err, &de):
		d = de.Diagnostic
	case errors.As(err, &ge):
		d = ge.Diagnostic
	}
	if d.Subject.Line > 0 {
		d.Subject.Line += offset
	}
	return Report{Exit: ExitSyntax, Diagnostics: []graphmodel.Diagnostic{d}}
}

// runUpstream renders as upstream does; its errors are exit 1, and its
// width fitting is reported as diagnostics.
func runUpstream(input string, config *diagram.Config) Report {
	out, status, err := RenderDiagramWithStatus(input, config)
	if err != nil {
		return Report{Exit: ExitSyntax, Diagnostics: []graphmodel.Diagnostic{{
			Severity: graphmodel.Error, Code: "classic", Message: err.Error(),
		}}}
	}
	r := Report{Output: out}
	if drawn := strings.TrimSuffix(out, "\n"); drawn != "" {
		r.Width, r.Height = displayWidth(drawn), strings.Count(drawn, "\n")+1
	}
	switch {
	case status.Requested && status.Compacted && status.Met:
		r.Diagnostics = append(r.Diagnostics, graphmodel.Diagnostic{
			Severity: graphmodel.Info, Code: "width-step",
			Message: fmt.Sprintf("graph exceeded --max-width %d; used compact spacing (%d columns)", status.Limit, status.Width),
		})
	case status.Requested && !status.Met:
		r.Diagnostics = append(r.Diagnostics, graphmodel.Diagnostic{
			Severity: graphmodel.Warning, Code: "width",
			Message: fmt.Sprintf("graph is %d columns wide; it could not fit --max-width %d even with compact spacing", status.Width, status.Limit),
		})
	}
	return r
}

var (
	// Mermaid statements the easy layout reads but does not draw; the
	// parser takes such a line whole as a node (SEAM.md §2).
	ignoredStatement = regexp.MustCompile(`^(class|style|linkStyle|click|direction|accTitle|accDescr)\b`)
	plainID          = regexp.MustCompile(`^[^\s\[\](){}<>|"';]+$`)
)

// screenMermaid sorts the nodes the Mermaid parser made from whole lines
// (DESIGN.md §8): a statement the easy layout does not draw is left out
// with an info, a plain node id is a node, anything else a syntax error.
func screenMermaid(m graphmodel.Model) (graphmodel.Model, []graphmodel.Diagnostic) {
	var diags []graphmodel.Diagnostic
	drop := make([]bool, len(m.Nodes))
	for i, n := range m.Nodes {
		switch {
		case !n.Fallback || plainID.MatchString(n.ID):
		case ignoredStatement.MatchString(n.ID):
			drop[i] = true
			diags = append(diags, graphmodel.Diagnostic{
				Severity: graphmodel.Info, Code: "ignored-statement",
				Subject: graphmodel.Subject{Line: n.Line},
				Message: fmt.Sprintf("%q is not drawn by the easy layout", n.ID),
			})
		default:
			drop[i] = true
			diags = append(diags, graphmodel.Diagnostic{
				Severity: graphmodel.Error, Code: "syntax",
				Subject: graphmodel.Subject{Line: n.Line},
				Message: fmt.Sprintf("cannot read %q: it is neither an edge nor a node", n.ID),
			})
		}
	}
	return dropNodes(m, drop), diags
}

var hintComment = regexp.MustCompile(`^%%\s*@(\S+)(.*)$`)

// MermaidHints reads the placement hints in Mermaid comments into m
// (DESIGN.md §6.2):
//
//	%% @same-rank A B C
//	%% @beside X Y
//	%% @order A B C
//
// A hint with an unknown name or node id, or too few nodes, is a
// hint-ignored warning.
func MermaidHints(src string, m *graphmodel.Model) []graphmodel.Diagnostic {
	index := map[string]int{} // lookup only
	for i, n := range m.Nodes {
		index[n.ID] = i
	}
	var diags []graphmodel.Diagnostic
	warn := func(line int, format string, args ...any) {
		diags = append(diags, graphmodel.Diagnostic{
			Severity: graphmodel.Warning, Code: "hint-ignored",
			Subject: graphmodel.Subject{Line: line},
			Message: fmt.Sprintf(format, args...),
		})
	}
	for k, raw := range strings.Split(src, "\n") {
		line := k + 1
		match := hintComment.FindStringSubmatch(strings.TrimSpace(raw))
		if match == nil {
			continue
		}
		name, ids := match[1], strings.Fields(strings.ReplaceAll(match[2], ",", " "))
		var nodes []int
		known := true
		for _, id := range ids {
			n, ok := index[id]
			if !ok {
				warn(line, "@%s: there is no node %s", name, id)
				known = false
				continue
			}
			nodes = append(nodes, n)
		}
		switch {
		case name != "same-rank" && name != "beside" && name != "order":
			warn(line, "@%s is not a hint: use @same-rank, @beside or @order", name)
		case !known:
		case name == "beside" && len(nodes) != 2:
			warn(line, "@beside takes two nodes, not %d", len(nodes))
		case len(nodes) < 2:
			warn(line, "@%s takes two nodes or more", name)
		case name == "same-rank":
			m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: nodes, Line: line})
		case name == "beside":
			m.Hints.Beside = append(m.Hints.Beside, graphmodel.Pair{A: nodes[0], B: nodes[1], Line: line})
		default:
			m.Hints.Order = append(m.Hints.Order, graphmodel.NodeList{Nodes: nodes, Line: line})
		}
	}
	return diags
}

// dropNodes leaves out the nodes marked, which have no edges.
func dropNodes(m graphmodel.Model, drop []bool) graphmodel.Model {
	index := make([]int, len(m.Nodes))
	var nodes []graphmodel.Node
	for i, n := range m.Nodes {
		index[i] = len(nodes)
		if !drop[i] {
			nodes = append(nodes, n)
		}
	}
	out := m
	out.Nodes = nodes
	out.Edges = make([]graphmodel.Edge, len(m.Edges))
	for i, e := range m.Edges {
		e.From, e.To = index[e.From], index[e.To]
		out.Edges[i] = e
	}
	out.Groups = make([]graphmodel.Group, len(m.Groups))
	for i, g := range m.Groups {
		var members []int
		for _, n := range g.Members {
			if !drop[n] {
				members = append(members, index[n])
			}
		}
		g.Members = members
		out.Groups[i] = g
	}
	return out
}

// layoutEasy lays m out with the easy layout and draws it.
func layoutEasy(m graphmodel.Model, diags []graphmodel.Diagnostic, config *diagram.Config) Report {
	r := Report{Diagnostics: diags}
	if hasError(diags) {
		r.Exit = ExitSyntax
		return r
	}
	if len(m.Nodes) == 0 {
		r.Exit = ExitRejected
		r.Diagnostics = append(r.Diagnostics, graphmodel.Diagnostic{
			Severity: graphmodel.Error, Code: "rejected", Message: "the graph has no nodes",
		})
		return r
	}
	if len(m.Nodes) > tooManyNodes {
		r.Diagnostics = append(r.Diagnostics, graphmodel.Diagnostic{
			Severity: graphmodel.Warning, Code: "too-many-nodes",
			Message: fmt.Sprintf("%d nodes, more than %d, are hard to read in one drawing", len(m.Nodes), tooManyNodes),
			Fixes:   []string{"split-diagram"},
		})
	}

	layout := gridlayout.Easy{}
	if config.Timeout > 0 {
		layout.Deadline = time.Now().Add(config.Timeout)
	}
	o := easyOptions(config)
	m, p, found := layout.Fit(m, o)
	r.Model, r.Placed = m, p
	r.Diagnostics = append(r.Diagnostics, found...)
	r.Output = gridlayout.Draw(m, p, config.UseAscii)
	r.Width, r.Height = p.Width, p.Height
	if config.Verify {
		r.Diagnostics = append(r.Diagnostics, checkDrawing(m, p, r.Output, found)...)
	}
	switch {
	case hasCode(r.Diagnostics, "verify"):
		r.Exit = ExitInternal
	case hasError(r.Diagnostics):
		r.Exit = ExitIncomplete
	}
	return r
}

// easyOptions are the layout settings from config. The easy layout's
// vertical padding is Graph::Easy's 3 unless -y was given (DESIGN.md §3.9).
func easyOptions(config *diagram.Config) graphmodel.Options {
	o := graphOptions(config)
	if config.PaddingYDefault {
		o.PaddingY = 3
	}
	return o
}

// checkDrawing runs the checker over a drawing; what it finds about an edge
// or label the layout already reported is not repeated.
func checkDrawing(m graphmodel.Model, p graphmodel.Placed, text string, found []graphmodel.Diagnostic) []graphmodel.Diagnostic {
	reported := map[string]bool{} // lookup only
	for _, d := range found {
		if d.Subject.Edge != "" {
			reported[d.Subject.Edge] = true
		}
	}
	var out []graphmodel.Diagnostic
	for _, pr := range verify.Check(m, p, text) {
		if (pr.Property == verify.Paths || pr.Property == verify.Labels) && reported[pr.Subject] {
			continue
		}
		out = append(out, graphmodel.Diagnostic{
			Severity: graphmodel.Error, Code: "verify",
			Message: "the checker finds the drawing wrong: " + pr.String(),
		})
	}
	return out
}

func hasError(ds []graphmodel.Diagnostic) bool {
	for _, d := range ds {
		if d.Severity == graphmodel.Error {
			return true
		}
	}
	return false
}

func hasCode(ds []graphmodel.Diagnostic, code string) bool {
	for _, d := range ds {
		if d.Code == code {
			return true
		}
	}
	return false
}

// Text is the diagnostics as text, one line each:
//
//	error: edge-unroutable: line 7: edge B -> E cannot be routed: no path (fixes: split-diagram)
func (r Report) Text() string {
	var b strings.Builder
	for _, d := range r.Diagnostics {
		fmt.Fprintf(&b, "%s: %s: ", d.Severity, d.Code)
		if d.Subject.Line > 0 {
			fmt.Fprintf(&b, "line %d: ", d.Subject.Line)
		}
		b.WriteString(d.Message)
		if len(d.Fixes) > 0 {
			fmt.Fprintf(&b, " (fixes: %s)", strings.Join(d.Fixes, ", "))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

type jsonReport struct {
	OK          bool             `json:"ok"`
	Width       int              `json:"width"`
	Height      int              `json:"height"`
	Version     string           `json:"version,omitempty"`
	Diagnostics []jsonDiagnostic `json:"diagnostics"`
}

type jsonDiagnostic struct {
	Severity string      `json:"severity"`
	Code     string      `json:"code"`
	Subject  jsonSubject `json:"subject"`
	Message  string      `json:"message"`
	Fixes    []string    `json:"fixes"`
}

type jsonSubject struct {
	Node  string `json:"node,omitempty"`
	Edge  string `json:"edge,omitempty"`
	Group string `json:"group,omitempty"`
	Line  int    `json:"line,omitempty"`
}

// JSON is the report as one JSON object, without a newline: the form
// docs/gridlayout/DIAGNOSTICS.md describes.
func (r Report) JSON() []byte {
	out := jsonReport{OK: r.Exit == ExitOK, Width: r.Width, Height: r.Height, Version: r.Version, Diagnostics: []jsonDiagnostic{}}
	for _, d := range r.Diagnostics {
		fixes := d.Fixes
		if fixes == nil {
			fixes = []string{}
		}
		out.Diagnostics = append(out.Diagnostics, jsonDiagnostic{
			Severity: d.Severity.String(),
			Code:     d.Code,
			Subject:  jsonSubject{Node: d.Subject.Node, Edge: d.Subject.Edge, Group: d.Subject.Group, Line: d.Subject.Line},
			Message:  d.Message,
			Fixes:    fixes,
		})
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false) // "B->E", not "B-\u003eE"
	if err := enc.Encode(out); err != nil {
		panic(err) // the types above always marshal
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}
