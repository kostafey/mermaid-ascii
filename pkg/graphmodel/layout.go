// SPDX-License-Identifier: MIT

package graphmodel

// Layout places a Model on a character canvas.
type Layout interface {
	Place(Model, Options) (Placed, []Diagnostic)
}

// Options are the settings that do not come from the diagram source.
type Options struct {
	PaddingX, PaddingY int    // space between nodes (-x, -y)
	BorderPadding      int    // space between label and box border (-p)
	ASCII              bool   // plain ASCII instead of box-drawing characters
	StyleType          string // "cli" or "html": how classDef colours are emitted
	MaxWidth           int    // widest output wanted, 0 for no limit
	ShowCoords         bool   // overlay grid coordinates (classic only)
}

// Severity of a Diagnostic.
type Severity uint8

const (
	Info Severity = iota
	Warning
	Error
)

func (s Severity) String() string {
	switch s {
	case Warning:
		return "warning"
	case Error:
		return "error"
	default:
		return "info"
	}
}

// Diagnostic is one finding about the input or the layout.
type Diagnostic struct {
	Severity Severity
	Code     string // stable, see docs/gridlayout/DIAGNOSTICS.md
	Subject  Subject
	Message  string
	Fixes    []string // source changes that are expected to help; may be empty
}

// Subject is what a Diagnostic is about. Empty fields do not apply.
type Subject struct {
	Node  string // node ID
	Edge  string // "From->To" by node ID
	Group string // group ID or label
	Line  int    // 1-based source line, 0 if unknown
}

// Placed is the result of a layout, in character cells. X grows to the
// right and Y downwards; (0, 0) is the top-left corner of the canvas.
type Placed struct {
	Width, Height int
	Nodes         []NodeBox   // index-aligned with Model.Nodes
	Edges         []EdgeCells // index-aligned with Model.Edges; nil from a layout that does not report edges
	Groups        []GroupBox  // index-aligned with Model.Groups
	// Text is the drawing, set by a layout that draws itself (classic).
	// It is empty when the drawing is to be made from the fields above.
	Text string
}

// Rect is a rectangle in character cells, border included.
type Rect struct{ X, Y, W, H int }

// NodeBox is the box of one node.
type NodeBox struct {
	Rect  Rect
	Lines []TextAt // label lines; nil from a layout that does not report them
}

// EdgeCells are the characters of one edge.
type EdgeCells struct {
	Cells []EdgeCell // every character of the line, from source to target
	Label []TextAt   // label lines, on the edge's own cells
}

// EdgeCell is one character of an edge line.
type EdgeCell struct {
	X, Y  int
	Kind  CellKind
	Sides Sides // where the line continues; for an arrowhead, the side it points to
}

// CellKind is the role of an edge character.
type CellKind uint8

const (
	Segment   CellKind = iota // straight piece; with one side, the end of the line on a box border
	Corner                    // a bend
	Crossing                  // two edges crossing at right angles
	Joint                     // edges meeting and continuing as one
	Arrowhead                 // the end at a node
	// UnderLabel is a position of a straight piece that the edge's own
	// label text covers: the line runs through the label there.
	UnderLabel
)

// Sides is a set of directions.
type Sides uint8

const (
	North Sides = 1 << iota
	East
	South
	West
)

// GroupBox is the frame of one group.
type GroupBox struct {
	Rect  Rect
	Label TextAt // on the top border; empty from a layout that does not report it
}

// TextAt is text drawn from column X on row Y. Its width is its display
// width in terminal columns.
type TextAt struct {
	X, Y int
	Text string
}
