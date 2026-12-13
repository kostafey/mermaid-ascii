// SPDX-License-Identifier: MIT

// Package graphmodel is the syntax-neutral description of a flowchart that
// parsers produce and layouts consume, and the placement a layout returns.
//
// Order is part of the model: Nodes, Edges and Groups are in the order the
// parser created them, and every other record refers to them by index.
package graphmodel

import (
	"regexp"
	"strings"
)

// Direction is the flow direction as written in the source.
type Direction uint8

const (
	TB Direction = iota // top to bottom (TD and TB)
	BT                  // bottom to top
	LR                  // left to right
	RL                  // right to left
)

func (d Direction) String() string {
	switch d {
	case BT:
		return "BT"
	case LR:
		return "LR"
	case RL:
		return "RL"
	default:
		return "TB"
	}
}

// Stroke is the line style of an edge.
type Stroke uint8

const (
	Solid Stroke = iota
	Dotted
	Thick
)

// Head is the decoration at one end of an edge.
type Head uint8

const (
	HeadNone Head = iota
	HeadArrow
	HeadCircle
	HeadCross
)

// Model is a parsed flowchart.
type Model struct {
	Direction Direction
	Nodes     []Node
	Edges     []Edge
	Groups    []Group
	// Classes maps a classDef name to its style properties. It is for
	// lookup by Node.Class only; nothing iterates it.
	Classes map[string]map[string]string
	// Hints ask for nodes to be placed in relation to each other; a layout
	// that cannot keep one says so.
	Hints Hints
}

// Hints are placement hints, by node index: from %% @... comments in
// Mermaid, from rank=same subgraphs and invisible edges in DOT.
type Hints struct {
	SameRank []RankSet  // nodes on one rank
	Beside   []Pair     // B next to A on the same rank
	Order    []NodeList // the order of nodes along a rank: left to right, top to bottom in LR
}

// RankPlace is where a set of nodes on one rank goes.
type RankPlace uint8

const (
	RankAny   RankPlace = iota // wherever its nodes put it
	RankFirst                  // the first rank: DOT rank=min, rank=source
	RankLast                   // the last rank: DOT rank=max, rank=sink
)

// RankSet is a set of nodes on one rank.
type RankSet struct {
	Nodes []int
	Place RankPlace
	Line  int // 1-based source line of the hint
}

// Pair is two nodes, by index.
type Pair struct{ A, B, Line int }

// NodeList is a list of nodes, by index.
type NodeList struct {
	Nodes []int
	Line  int
}

// Node is a box in the flowchart.
type Node struct {
	ID    string
	Label []string // display lines, already split at <br> and \n
	Class string   // classDef name, or ""
	Line  int      // 1-based source line of the first mention
	// Fallback marks a node created from a line that was taken whole as a
	// node declaration because it is not an edge statement. It is set for
	// a plain "A[label]" line and for lines the parser did not understand
	// ("style A fill:#f00"); a layout tells them apart by ID.
	Fallback bool
}

// Edge connects two nodes, by index into Model.Nodes.
type Edge struct {
	From, To int
	Label    string // source text; EdgeLabelLines splits it for layouts that break lines
	Stroke   Stroke
	Head     Head // at To
	Tail     Head // at From: HeadNone unless the edge is bidirectional
	Line     int  // 1-based source line
	// NoConstraint: the edge takes no part in ranking (DOT
	// constraint=false); it is drawn as any other.
	NoConstraint bool
	// Hidden: the edge counts for placement but is not drawn (DOT
	// style=invis).
	Hidden bool
}

// Group is a subgraph.
type Group struct {
	ID    string // may be ""
	Label []string
	// Members are the indexes of every node declared inside the group,
	// nested groups included, in node order.
	Members []int
	Parent  int // index into Model.Groups, -1 at top level; a parent precedes its children
	Line    int // 1-based source line of the subgraph statement
}

var labelBreak = regexp.MustCompile(`(?i)<br\s*/?>`)

// EdgeLabelLines splits an edge label into display lines at "\n" and at
// Mermaid's <br> tags, the breaks node labels already have. It returns nil
// for an empty label.
func EdgeLabelLines(label string) []string {
	if label == "" {
		return nil
	}
	return strings.Split(labelBreak.ReplaceAllString(label, "\n"), "\n")
}
