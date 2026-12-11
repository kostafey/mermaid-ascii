// SPDX-License-Identifier: MIT

package graph

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/elliotchance/orderedmap/v2"
	"github.com/mattn/go-runewidth"
)

// Model returns the parsed graph in the syntax-neutral form that layouts
// take. Line numbers count from the first line of the text given to Parse.
//
// Nodes are in first-appearance order (the order of p.data), edges in the
// order the parser created them, groups in the order of their subgraph
// statements.
func (p *Properties) Model() graphmodel.Model {
	m := graphmodel.Model{
		Direction: modelDirection(p.direction),
		Nodes:     make([]graphmodel.Node, 0, p.data.Len()),
		Classes:   make(map[string]map[string]string, len(*p.styleClasses)),
	}

	index := make(map[string]int, p.data.Len())
	var edges []textEdge
	for el := p.data.Front(); el != nil; el = el.Next() {
		spec := p.nodeSpecs[el.Key]
		index[el.Key] = len(m.Nodes)
		m.Nodes = append(m.Nodes, graphmodel.Node{
			ID:       el.Key,
			Label:    slices.Clone(spec.label.lines),
			Class:    spec.styleClass,
			Line:     spec.line,
			Fallback: spec.fallback,
		})
		edges = append(edges, el.Value...)
	}

	// p.data groups edges by source node; seq restores creation order.
	slices.SortFunc(edges, func(a, b textEdge) int { return cmp.Compare(a.seq, b.seq) })
	m.Edges = make([]graphmodel.Edge, 0, len(edges))
	for _, e := range edges {
		tail := graphmodel.HeadNone
		if e.isBidirectional {
			tail = modelHead(e.head)
		}
		m.Edges = append(m.Edges, graphmodel.Edge{
			From:   index[e.parent.name],
			To:     index[e.child.name],
			Label:  e.label,
			Stroke: modelStroke(e.stroke),
			Head:   modelHead(e.head),
			Tail:   tail,
			Line:   e.line,
		})
	}

	groupIndex := make(map[*textSubgraph]int, len(p.subgraphs))
	m.Groups = make([]graphmodel.Group, 0, len(p.subgraphs))
	for i, sg := range p.subgraphs {
		groupIndex[sg] = i
		parent := -1
		if sg.parent != nil {
			parent = groupIndex[sg.parent]
		}
		members := make([]int, 0, len(sg.nodes))
		for _, name := range sg.nodes {
			members = append(members, index[name])
		}
		m.Groups = append(m.Groups, graphmodel.Group{
			ID:      sg.id,
			Label:   slices.Clone(sg.label.lines),
			Members: members,
			Parent:  parent,
			Line:    sg.line,
		})
	}

	for name, class := range *p.styleClasses {
		m.Classes[name] = maps.Clone(class.styles)
	}
	return m
}

// fromModel is the inverse of Model: Draw(fromModel(p.Model())) draws what
// Draw(p) draws. Layout settings are the defaults of Parse.
func fromModel(m graphmodel.Model) *Properties {
	data := orderedmap.NewOrderedMap[string, []textEdge]()
	nodeSpecs := make(map[string]graphNodeSpec, len(m.Nodes))
	for _, n := range m.Nodes {
		data.Set(n.ID, []textEdge{})
		nodeSpecs[n.ID] = graphNodeSpec{
			label:      labelFromLines(n.Label),
			styleClass: n.Class,
			line:       n.Line,
			fallback:   n.Fallback,
		}
	}

	// Appending in creation order regroups the edges by source with each
	// source's edges in its own order, which is how Parse built p.data.
	for i, e := range m.Edges {
		from, to := m.Nodes[e.From].ID, m.Nodes[e.To].ID
		edges, _ := data.Get(from)
		data.Set(from, append(edges, textEdge{
			parent:          textNode{name: from},
			child:           textNode{name: to},
			label:           e.Label,
			isBidirectional: e.Tail != graphmodel.HeadNone,
			stroke:          classicStroke(e.Stroke),
			head:            classicHead(e.Head),
			line:            e.Line,
			seq:             i,
		}))
	}

	subgraphs := make([]*textSubgraph, 0, len(m.Groups))
	for _, g := range m.Groups {
		sg := &textSubgraph{
			id:       g.ID,
			name:     strings.Join(g.Label, "\n"), // only logged
			label:    labelFromLines(g.Label),
			nodes:    make([]string, 0, len(g.Members)),
			children: []*textSubgraph{},
			line:     g.Line,
		}
		for _, member := range g.Members {
			sg.nodes = append(sg.nodes, m.Nodes[member].ID)
		}
		if g.Parent >= 0 {
			sg.parent = subgraphs[g.Parent]
			sg.parent.children = append(sg.parent.children, sg)
		}
		subgraphs = append(subgraphs, sg)
	}

	styleClasses := make(map[string]styleClass, len(m.Classes))
	for name, styles := range m.Classes {
		styleClasses[name] = styleClass{name: name, styles: maps.Clone(styles)}
	}

	graphDirection := "TD"
	if m.Direction == graphmodel.LR || m.Direction == graphmodel.RL {
		graphDirection = "LR"
	}

	return &Properties{
		data:             data,
		nodeSpecs:        nodeSpecs,
		styleClasses:     &styleClasses,
		boxBorderPadding: defaultBoxBorderPadding,
		graphDirection:   graphDirection,
		styleType:        "cli",
		paddingX:         defaultPaddingX,
		paddingY:         defaultPaddingY,
		subgraphs:        subgraphs,
		direction:        m.Direction.String(),
		edgeCount:        len(m.Edges),
	}
}

// applyOptions is Apply for graphmodel.Options.
func (p *Properties) applyOptions(o graphmodel.Options) {
	p.boxBorderPadding = o.BorderPadding
	p.paddingX = o.PaddingX
	p.paddingY = o.PaddingY
	if o.StyleType != "" {
		p.styleType = o.StyleType
	}
	p.useAscii = o.ASCII
	p.ShowCoords = o.ShowCoords
}

// labelFromLines rebuilds a label from lines that newGraphLabel already
// split, without normalising them again.
func labelFromLines(lines []string) graphLabel {
	label := graphLabel{lines: slices.Clone(lines)}
	for _, line := range lines {
		label.width = Max(label.width, runewidth.StringWidth(line))
	}
	return label
}

// graphLineStarts returns the 1-based line of mermaid on which each of
// lines, the result of splitGraphLines(mermaid), starts. splitGraphLines
// drops only its separators, a newline outside brackets or a literal \n, so
// walking the lines and the separators between them covers mermaid exactly.
func graphLineStarts(mermaid string, lines []string) []int {
	starts := make([]int, len(lines))
	pos, line := 0, 1
	for i, text := range lines {
		starts[i] = line
		line += strings.Count(text, "\n")
		pos += len(text)
		if pos < len(mermaid) {
			if mermaid[pos] == '\n' {
				line++
				pos++
			} else {
				pos += len(`\n`)
			}
		}
	}
	return starts
}

// markFallback records that name was created from a line taken whole as a
// node.
func (p *Properties) markFallback(name string) {
	spec := p.nodeSpecs[name]
	spec.fallback = true
	p.nodeSpecs[name] = spec
}

// setNewNodeLines gives every node not in existing the current line.
func (p *Properties) setNewNodeLines(existing map[string]bool) {
	for el := p.data.Front(); el != nil; el = el.Next() {
		if existing[el.Key] {
			continue
		}
		spec := p.nodeSpecs[el.Key]
		spec.line = p.line
		p.nodeSpecs[el.Key] = spec
	}
}

func modelDirection(token string) graphmodel.Direction {
	switch token {
	case "BT":
		return graphmodel.BT
	case "LR":
		return graphmodel.LR
	case "RL":
		return graphmodel.RL
	default: // "", "TD", "TB"
		return graphmodel.TB
	}
}

func modelStroke(s edgeStroke) graphmodel.Stroke {
	switch s {
	case strokeDotted:
		return graphmodel.Dotted
	case strokeThick:
		return graphmodel.Thick
	default:
		return graphmodel.Solid
	}
}

func classicStroke(s graphmodel.Stroke) edgeStroke {
	switch s {
	case graphmodel.Dotted:
		return strokeDotted
	case graphmodel.Thick:
		return strokeThick
	default:
		return strokeSolid
	}
}

func modelHead(h edgeHead) graphmodel.Head {
	switch h {
	case headNone:
		return graphmodel.HeadNone
	case headCircle:
		return graphmodel.HeadCircle
	case headCross:
		return graphmodel.HeadCross
	default:
		return graphmodel.HeadArrow
	}
}

func classicHead(h graphmodel.Head) edgeHead {
	switch h {
	case graphmodel.HeadNone:
		return headNone
	case graphmodel.HeadCircle:
		return headCircle
	case graphmodel.HeadCross:
		return headCross
	default:
		return headArrow
	}
}
