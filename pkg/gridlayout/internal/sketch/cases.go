// SPDX-License-Identifier: GPL-2.0-or-later

package sketch

import (
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/cells"
)

// Case is a hand-made placement and its drawing in both character sets.
type Case struct {
	Name           string
	Model          graphmodel.Model
	Placed         graphmodel.Placed
	Unicode, ASCII string
}

// Cases are valid placements covering every cell kind, stroke and head,
// labels in a vertical line and above a horizontal one, a group, a
// self-loop, Cyrillic and CJK text.
func Cases() []Case {
	return []Case{inlineLabel(), crossing(), group(), selfLoop()}
}

func nodes(ids ...string) []graphmodel.Node {
	out := make([]graphmodel.Node, len(ids))
	for i, id := range ids {
		out[i] = graphmodel.Node{ID: id, Label: []string{id}}
	}
	return out
}

// Rows joins lines into a drawing, padding each with blanks to width.
func Rows(width int, lines ...string) string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l + strings.Repeat(" ", width-cells.Width(l))
	}
	return strings.Join(out, "\n")
}

// A -->|yes| B, top-down: the label in the vertical line.
func inlineLabel() Case {
	m := graphmodel.Model{
		Nodes: nodes("A", "B"),
		Edges: []graphmodel.Edge{{From: 0, To: 1, Label: "yes", Head: graphmodel.HeadArrow}},
	}
	edge := Mark(Edge(Port, Head, [2]int{2, 2}, [2]int{2, 6}), graphmodel.UnderLabel, 2, 4)
	p := graphmodel.Placed{
		Width: 5, Height: 10,
		Nodes: []graphmodel.NodeBox{Box(0, 0, 5, 3, "A"), Box(0, 7, 5, 3, "B")},
		Edges: []graphmodel.EdgeCells{{Cells: edge, Label: []graphmodel.TextAt{{X: 1, Y: 4, Text: "yes"}}}},
	}
	return Case{
		Name: "inline label", Model: m, Placed: p,
		Unicode: Rows(5,
			"┌───┐",
			"│ A │",
			"└─┬─┘",
			"  │",
			" yes",
			"  │",
			"  ▼",
			"┌───┐",
			"│ B │",
			"└───┘"),
		ASCII: Rows(5,
			"+---+",
			"| A |",
			"+---+",
			"  |",
			" yes",
			"  |",
			"  v",
			"+---+",
			"| B |",
			"+---+"),
	}
}

// A <==>|yes| B crossing C -.- D: thick over dotted, heads at both ends,
// ports at both ends, a label above a horizontal piece.
func crossing() Case {
	m := graphmodel.Model{
		Nodes: nodes("A", "B", "C", "D"),
		Edges: []graphmodel.Edge{
			{From: 0, To: 1, Label: "yes", Stroke: graphmodel.Thick, Head: graphmodel.HeadArrow, Tail: graphmodel.HeadArrow},
			{From: 2, To: 3, Stroke: graphmodel.Dotted},
		},
	}
	ab := Mark(Edge(Head, Head, [2]int{5, 4}, [2]int{15, 4}), graphmodel.Crossing, 12, 4)
	cd := Mark(Edge(Port, Port, [2]int{12, 2}, [2]int{12, 6}), graphmodel.Crossing, 12, 4)
	p := graphmodel.Placed{
		Width: 21, Height: 9,
		Nodes: []graphmodel.NodeBox{Box(0, 3, 5, 3, "A"), Box(16, 3, 5, 3, "B"), Box(10, 0, 5, 3, "C"), Box(10, 6, 5, 3, "D")},
		Edges: []graphmodel.EdgeCells{
			{Cells: ab, Label: []graphmodel.TextAt{{X: 6, Y: 3, Text: "yes"}}},
			{Cells: cd},
		},
	}
	return Case{
		Name: "crossing", Model: m, Placed: p,
		Unicode: Rows(21,
			"          ┌───┐",
			"          │ C │",
			"          └─┬─┘",
			"┌───┐ yes   ┆   ┌───┐",
			"│ A │◄━━━━━━┿━━►│ B │",
			"└───┘       ┆   └───┘",
			"          ┌─┴─┐",
			"          │ D │",
			"          └───┘"),
		ASCII: Rows(21,
			"          +---+",
			"          | C |",
			"          +---+",
			"+---+ yes   :   +---+",
			"| A |<======+==>| B |",
			"+---+       :   +---+",
			"          +---+",
			"          | D |",
			"          +---+"),
	}
}

// A group with a Cyrillic label around a CJK and a Cyrillic node; a circle
// head inside it and a cross head on an edge leaving it.
func group() Case {
	m := graphmodel.Model{
		Nodes: []graphmodel.Node{
			{ID: "X", Label: []string{"中文"}},
			{ID: "Y", Label: []string{"дом"}},
			{ID: "Z", Label: []string{"Z"}},
		},
		Edges: []graphmodel.Edge{
			{From: 0, To: 1, Head: graphmodel.HeadCircle},
			{From: 1, To: 2, Head: graphmodel.HeadCross},
		},
		Groups: []graphmodel.Group{{ID: "g", Label: []string{"Группа"}, Members: []int{0, 1}, Parent: -1}},
	}
	p := graphmodel.Placed{
		Width: 23, Height: 10,
		Nodes: []graphmodel.NodeBox{Box(2, 1, 8, 3, "中文"), Box(8, 6, 7, 3, "дом"), Box(18, 6, 5, 3, "Z")},
		Edges: []graphmodel.EdgeCells{
			{Cells: Edge(Port, Head, [2]int{9, 2}, [2]int{11, 2}, [2]int{11, 5})},
			{Cells: Edge(Port, Head, [2]int{14, 7}, [2]int{17, 7})},
		},
		Groups: []graphmodel.GroupBox{{
			Rect:  graphmodel.Rect{X: 0, Y: 0, W: 16, H: 10},
			Label: graphmodel.TextAt{X: 3, Y: 0, Text: "Группа"},
		}},
	}
	return Case{
		Name: "group", Model: m, Placed: p,
		Unicode: Rows(23,
			"┌─ Группа ─────┐",
			"│ ┌──────┐     │",
			"│ │ 中文 ├─┐   │",
			"│ └──────┘ │   │",
			"│          │   │",
			"│          ●   │",
			"│       ┌─────┐│  ┌───┐",
			"│       │ дом ├──✕│ Z │",
			"│       └─────┘│  └───┘",
			"└──────────────┘"),
		ASCII: Rows(23,
			"+- Группа -----+",
			"| +------+     |",
			"| | 中文 |-+   |",
			"| +------+ |   |",
			"|          |   |",
			"|          o   |",
			"|       +-----+|  +---+",
			"|       | дом |--x| Z |",
			"|       +-----+|  +---+",
			"+--------------+"),
	}
}

// A --> A: a loop from the right side round to the top.
func selfLoop() Case {
	m := graphmodel.Model{
		Nodes: nodes("A"),
		Edges: []graphmodel.Edge{{From: 0, To: 0, Head: graphmodel.HeadArrow}},
	}
	loop := Edge(Port, Head, [2]int{4, 3}, [2]int{6, 3}, [2]int{6, 0}, [2]int{2, 0}, [2]int{2, 1})
	p := graphmodel.Placed{
		Width: 7, Height: 5,
		Nodes: []graphmodel.NodeBox{Box(0, 2, 5, 3, "A")},
		Edges: []graphmodel.EdgeCells{{Cells: loop}},
	}
	return Case{
		Name: "self-loop", Model: m, Placed: p,
		Unicode: Rows(7,
			"  ┌───┐",
			"  ▼   │",
			"┌───┐ │",
			"│ A ├─┘",
			"└───┘"),
		ASCII: Rows(7,
			"  +---+",
			"  v   |",
			"+---+ |",
			"| A |-+",
			"+---+"),
	}
}
