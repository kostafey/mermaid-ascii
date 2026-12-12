// SPDX-License-Identifier: GPL-2.0-or-later

package verify_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/sketch"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/verify"
)

func TestCheckAcceptsValidPlacements(t *testing.T) {
	for _, tc := range sketch.Cases() {
		for _, text := range []string{tc.Unicode, tc.ASCII} {
			for _, p := range verify.Check(tc.Model, tc.Placed, text) {
				t.Errorf("%s: %s", tc.Name, p)
			}
		}
	}
}

func clone(m graphmodel.Model, p graphmodel.Placed) (graphmodel.Model, graphmodel.Placed) {
	m.Nodes = slices.Clone(m.Nodes)
	m.Edges = slices.Clone(m.Edges)
	m.Groups = slices.Clone(m.Groups)
	for i := range m.Groups {
		m.Groups[i].Members = slices.Clone(m.Groups[i].Members)
	}
	p.Nodes = slices.Clone(p.Nodes)
	for i := range p.Nodes {
		p.Nodes[i].Lines = slices.Clone(p.Nodes[i].Lines)
	}
	p.Edges = slices.Clone(p.Edges)
	for i := range p.Edges {
		p.Edges[i].Cells = slices.Clone(p.Edges[i].Cells)
		p.Edges[i].Label = slices.Clone(p.Edges[i].Label)
	}
	p.Groups = slices.Clone(p.Groups)
	return m, p
}

func TestCheckFindsEachDefect(t *testing.T) {
	cases := map[string]sketch.Case{} // lookup only
	for _, tc := range sketch.Cases() {
		cases[tc.Name] = tc
	}
	for _, d := range []struct {
		name, base string
		mutate     func(*graphmodel.Model, *graphmodel.Placed)
		text       func(string) string
		want       string
	}{
		{"boxes overlap", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Nodes[1].Rect.X = 3
		}, nil, verify.Nodes},
		{"label line missing", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Nodes[0].Lines = nil
		}, nil, verify.Nodes},
		{"label line on the border", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Nodes[0].Lines[0].X = 0
		}, nil, verify.Nodes},
		{"label line differs from the model", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			m.Nodes[0].Label = []string{"Z"}
		}, nil, verify.Nodes},
		{"gap in a path", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Edges[0].Cells = slices.Delete(p.Edges[0].Cells, 3, 4)
		}, nil, verify.Paths},
		{"path through a box", "group", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Nodes[2].Rect.X = 16
		}, nil, verify.Paths},
		{"corner with the wrong sides", "self-loop", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Edges[0].Cells[2].Sides = graphmodel.South | graphmodel.West
		}, nil, verify.Paths},
		{"end off the border", "inline label", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Edges[0].Cells = p.Edges[0].Cells[1:]
			p.Edges[0].Cells[0].Sides = graphmodel.South
		}, nil, verify.Paths},
		{"shared position that is no crossing", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			sketch.Mark(p.Edges[1].Cells, graphmodel.Segment, 12, 4)
		}, nil, verify.Share},
		{"arrowhead pointing away", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Edges[0].Cells[len(p.Edges[0].Cells)-1].Sides = graphmodel.West
		}, nil, verify.Heads},
		{"arrowhead the model does not have", "inline label", func(m *graphmodel.Model, p *graphmodel.Placed) {
			m.Edges[0].Head = graphmodel.HeadNone
		}, nil, verify.Heads},
		{"head the placement does not draw", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			m.Edges[1].Head = graphmodel.HeadArrow
		}, nil, verify.Heads},
		{"edge label missing", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Edges[0].Label = nil
		}, nil, verify.Labels},
		{"edge label over its line", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Edges[0].Label[0].Y = 4
		}, nil, verify.Labels},
		{"edge label away from its edge", "crossing", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Edges[0].Label[0].X, p.Edges[0].Label[0].Y = 16, 7
		}, nil, verify.Labels},
		{"inline label not covering its cell", "inline label", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Edges[0].Label[0].X = 3
		}, nil, verify.Labels},
		{"group takes in a non-member", "group", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Groups[0].Rect.W = 23
		}, nil, verify.Groups},
		{"member outside its group", "group", func(m *graphmodel.Model, p *graphmodel.Placed) {
			m.Groups[0].Members = []int{0, 1, 2}
		}, nil, verify.Groups},
		{"group label off the border", "group", func(m *graphmodel.Model, p *graphmodel.Placed) {
			p.Groups[0].Label.Y = 1
		}, nil, verify.Groups},
		{"stray character", "crossing", nil, func(s string) string {
			return strings.Replace(s, "      ┌───┐", "  x   ┌───┐", 1)
		}, verify.Text},
		{"wrong arrowhead glyph", "crossing", nil, func(s string) string {
			return strings.Replace(s, "►", "▲", 1)
		}, verify.Text},
		{"wrong label text", "crossing", nil, func(s string) string {
			return strings.Replace(s, "yes", "yez", 1)
		}, verify.Text},
		{"missing row", "crossing", nil, func(s string) string {
			return s[:strings.LastIndex(s, "\n")]
		}, verify.Text},
		{"line missing from the text", "inline label", nil, func(s string) string {
			return strings.Replace(s, "  │  \n yes", "     \n yes", 1)
		}, verify.Text},
	} {
		t.Run(d.name, func(t *testing.T) {
			base := cases[d.base]
			m, p := clone(base.Model, base.Placed)
			if d.mutate != nil {
				d.mutate(&m, &p)
			}
			text := base.Unicode
			if d.text != nil {
				text = d.text(text)
				if text == base.Unicode {
					t.Fatal("the text mutation changed nothing")
				}
			}
			problems := verify.Check(m, p, text)
			t.Log(problems)
			for _, pr := range problems {
				if pr.Property == d.want {
					return
				}
			}
			t.Errorf("no %q problem; got %v", d.want, problems)
		})
	}
}
