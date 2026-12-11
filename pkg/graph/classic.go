// SPDX-License-Identifier: MIT

package graph

import "github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"

// Classic is the grid layout of this package behind graphmodel.Layout.
//
// It draws the graph itself: Placed.Text is the drawing Draw makes,
// Placed.Nodes and Placed.Groups hold the boxes, and Placed.Edges and the
// label positions are left empty. With ShowCoords, Text and the canvas size
// include the coordinate overlay but the boxes do not. Options.MaxWidth is
// not used; the caller retries with smaller padding.
type Classic struct{}

var _ graphmodel.Layout = Classic{}

func (Classic) Place(m graphmodel.Model, o graphmodel.Options) (graphmodel.Placed, []graphmodel.Diagnostic) {
	p := fromModel(m)
	p.applyOptions(o)
	g := newMappedGraph(p)
	d := g.drawWithOverlay(p.ShowCoords)

	maxX, maxY := getDrawingSize(d)
	placed := graphmodel.Placed{
		Width:  maxX + 1,
		Height: maxY + 1,
		Nodes:  make([]graphmodel.NodeBox, len(m.Nodes)),
		Groups: make([]graphmodel.GroupBox, len(m.Groups)),
		Text:   drawingToString(d),
	}

	// g.nodes is in mkGraph's order, not in model order.
	byName := make(map[string]*node, len(g.nodes))
	for _, n := range g.nodes {
		byName[n.name] = n
	}
	for i, mn := range m.Nodes {
		n := byName[mn.ID]
		if n == nil || n.drawingCoord == nil || n.drawing == nil {
			continue
		}
		w, h := getDrawingSize(n.drawing)
		placed.Nodes[i].Rect = graphmodel.Rect{X: n.drawingCoord.x, Y: n.drawingCoord.y, W: w + 1, H: h + 1}
	}

	// g.subgraphs is index-aligned with p.subgraphs and so with m.Groups.
	for i, sg := range g.subgraphs {
		if sg.maxX <= sg.minX || sg.maxY <= sg.minY {
			continue // not drawn
		}
		placed.Groups[i].Rect = graphmodel.Rect{X: sg.minX, Y: sg.minY, W: sg.maxX - sg.minX + 1, H: sg.maxY - sg.minY + 1}
	}

	return placed, nil
}

// newMappedGraph builds the graph for p and lays it out.
func newMappedGraph(properties *Properties) *graph {
	g := mkGraph(properties.data, properties.nodeSpecs)
	g.setStyleClasses(properties)
	g.paddingX = properties.paddingX
	g.paddingY = properties.paddingY
	g.useAscii = properties.useAscii
	g.setSubgraphs(properties.subgraphs)
	g.createMapping()
	return &g
}

// drawWithOverlay draws a mapped graph, with the coordinate overlay if asked.
func (g *graph) drawWithOverlay(showCoords bool) *drawing {
	d := g.draw()
	if showCoords {
		d = d.debugDrawingWrapper()
		d = d.debugCoordWrapper(*g)
	}
	return d
}
