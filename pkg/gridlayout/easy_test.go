// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/cells"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/verify"
)

var options = graphmodel.Options{PaddingX: 5, PaddingY: 3, BorderPadding: 1}

// randomModel is a graph of n nodes with random edges, all of every kind
// of stroke and head, acyclic if asked.
func randomModel(rng *rand.Rand, n int, acyclic bool) graphmodel.Model {
	var m graphmodel.Model
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("N%d", i)
		m.Nodes = append(m.Nodes, graphmodel.Node{ID: id, Label: []string{id}})
	}
	for k := 0; k < n+rng.Intn(n); k++ {
		a, b := rng.Intn(n), rng.Intn(n)
		if acyclic && a > b {
			a, b = b, a
		}
		e := graphmodel.Edge{From: a, To: b, Stroke: graphmodel.Stroke(rng.Intn(3)), Head: graphmodel.Head(rng.Intn(4))}
		if rng.Intn(5) == 0 {
			e.Tail = graphmodel.HeadArrow
		}
		if rng.Intn(3) == 0 {
			e.Label = []string{"yes", "no", "ошибка", "重试", "two<br>lines", "a much longer label"}[rng.Intn(6)]
		}
		m.Edges = append(m.Edges, e)
	}
	return m
}

// check lays m out, draws it both ways and runs the checker; problems with
// an edge the layout reported as unroutable are expected.
func check(t *testing.T, m graphmodel.Model) (text string, unroutedEdges, unplacedLabels int) {
	t.Helper()
	return checkWith(t, m, options)
}

// checkWith is check with options o; with o.MaxWidth the model checked is
// the one Fit returns.
func checkWith(t *testing.T, m graphmodel.Model, o graphmodel.Options) (text string, unroutedEdges, unplacedLabels int) {
	t.Helper()
	given := m
	m, p, diags := gridlayout.Easy{}.Fit(m, o)
	unroutable, unlabelled := map[string]bool{}, map[string]bool{}
	for _, d := range diags {
		switch d.Code {
		case "edge-unroutable":
			unroutable[d.Subject.Edge] = true
		case "label-unplaced":
			unlabelled[d.Subject.Edge] = true
		case "width-step", "width", "hint-ignored":
		default:
			t.Errorf("unexpected diagnostic %v", d)
		}
	}
	for _, ascii := range []bool{false, true} {
		text = gridlayout.Draw(m, p, ascii)
		if err := boxesApart(p); err != nil {
			t.Errorf("%v\n%s", err, gridlayout.Draw(m, p, ascii))
			return text, len(unroutable), len(unlabelled)
		}
		if err := labelsApart(p, text); err != nil {
			t.Errorf("ascii=%v: %v\n%s", ascii, err, text)
			return text, len(unroutable), len(unlabelled)
		}
		for _, pr := range verify.Check(m, p, text) {
			if pr.Property == verify.Paths && unroutable[pr.Subject] ||
				pr.Property == verify.Labels && (unroutable[pr.Subject] || unlabelled[pr.Subject]) {
				continue
			}
			t.Errorf("ascii=%v: %s\n%s", ascii, pr, text)
			return text, len(unroutable), len(unlabelled)
		}
	}
	if again, _ := (gridlayout.Easy{}).Place(given, o); gridlayout.Draw(m, again, false) != gridlayout.Draw(m, p, false) {
		t.Errorf("two runs differ")
	}
	if !gridlayout.Squeezes(m, o) {
		t.Errorf("the squeeze gave up")
	}
	return text, len(unroutable), len(unlabelled)
}

// boxesApart checks that no two node boxes side by side touch: there is a
// blank between them at least. One above the other they may, as in
// Graph::Easy, which stacks the parts of a graph that share no edge.
func boxesApart(p graphmodel.Placed) error {
	for i, a := range p.Nodes {
		for j, b := range p.Nodes[i+1:] {
			ra, rb := a.Rect, b.Rect
			if ra.W == 0 || rb.W == 0 {
				continue // not placed
			}
			// Sharing a row, and grown by one character either side,
			// they would overlap.
			if ra.X-1 < rb.X+rb.W && rb.X < ra.X+ra.W+1 && ra.Y < rb.Y+rb.H && rb.Y < ra.Y+ra.H {
				return fmt.Errorf("the boxes of nodes %d and %d touch: %+v, %+v", i, i+1+j, ra, rb)
			}
		}
	}
	return nil
}

// labelsApart checks that every line of an edge label has a blank or the
// border of the drawing on either side, and no other edge's label one
// blank away on its row: two labels a blank apart read as one.
func labelsApart(p graphmodel.Placed, text string) error {
	var rows [][]string // the drawing by columns; "" after a wide cluster
	for _, line := range strings.Split(text, "\n") {
		var row []string
		for _, c := range cells.Split(line) {
			row = append(row, c.Text)
			for k := 1; k < c.Width; k++ {
				row = append(row, "")
			}
		}
		rows = append(rows, row)
	}
	at := func(x, y int) string {
		if y < 0 || y >= len(rows) || x < 0 || x >= len(rows[y]) {
			return " "
		}
		return rows[y][x]
	}
	owner := map[[2]int]int{} // lookup only: a label character's edge
	for i, ec := range p.Edges {
		for _, t := range ec.Label {
			for k := 0; k < cells.Width(t.Text); k++ {
				owner[[2]int{t.X + k, t.Y}] = i
			}
		}
	}
	for i, ec := range p.Edges {
		for _, t := range ec.Label {
			if t.Text == "" {
				continue
			}
			for _, x := range []int{t.X - 1, t.X + cells.Width(t.Text)} {
				if at(x, t.Y) != " " {
					return fmt.Errorf("label %q of edge %d touches %q at (%d,%d)", t.Text, i, at(x, t.Y), x, t.Y)
				}
			}
			for _, x := range []int{t.X - 2, t.X + cells.Width(t.Text) + 1} {
				if o, ok := owner[[2]int{x, t.Y}]; ok && o != i {
					return fmt.Errorf("label %q of edge %d at (%d,%d) is a blank from a label of edge %d", t.Text, i, t.X, t.Y, o)
				}
			}
		}
	}
	return nil
}

func TestEasySmall(t *testing.T) {
	for _, tc := range []struct {
		name string
		m    graphmodel.Model
		want string
	}{
		{"chain", graphmodel.Model{
			Nodes: []graphmodel.Node{{ID: "A", Label: []string{"A"}}, {ID: "B", Label: []string{"B"}}},
			Edges: []graphmodel.Edge{{From: 0, To: 1, Head: graphmodel.HeadArrow}},
		}, `
+---+
| A |
+---+
  |  
  |  
  v  
+---+
| B |
+---+`},
		// Labels of the two edges between a pair, side by side, two blanks
		// apart; they touched before (render.pyexit 1).
		{"labels of opposite edges", graphmodel.Model{
			Nodes: []graphmodel.Node{{ID: "A", Label: []string{"A"}}, {ID: "B", Label: []string{"B"}}},
			Edges: []graphmodel.Edge{
				{From: 0, To: 1, Head: graphmodel.HeadArrow, Label: "render.py"},
				{From: 1, To: 0, Head: graphmodel.HeadArrow, Label: "exit 1"},
			},
		}, `
+---------+       
|    A    |<--+   
+---------+   |   
     |        |   
 render.py  exit 1
     v        |   
+---------+   |   
|    B    |---+   
+---------+       `},
		// Two sources top to bottom: the second chain starts beside the
		// first on the first rank, not under it (M, P, D, Q, X in one
		// column read as one chain).
		{"two sources top to bottom", graphmodel.Model{
			Direction: graphmodel.TB,
			Nodes: []graphmodel.Node{
				{ID: "M", Label: []string{"M"}}, {ID: "P", Label: []string{"P"}}, {ID: "X", Label: []string{"X"}},
				{ID: "D", Label: []string{"D"}}, {ID: "Q", Label: []string{"Q"}},
			},
			Edges: []graphmodel.Edge{
				{From: 0, To: 1, Head: graphmodel.HeadArrow}, {From: 1, To: 2, Head: graphmodel.HeadArrow},
				{From: 3, To: 4, Head: graphmodel.HeadArrow}, {From: 4, To: 2, Head: graphmodel.HeadArrow},
			},
		}, `
+---+     +---+
| M |     | D |
+---+     +---+
  |         |  
  |         |  
  v         v  
+---+     +---+
| P |     | Q |
+---+     +---+
  |         |  
  |         |  
  |         v  
  |       +---+
  +------>| X |
          +---+`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := gridlayout.Easy{}.Place(tc.m, options)
			got := gridlayout.Draw(tc.m, p, true)
			if want := strings.TrimPrefix(tc.want, "\n"); got != want {
				t.Errorf("got\n%s\nwant\n%s", got, want)
			}
			check(t, tc.m)
		})
	}
}

// TestRandom lays out random DAGs and random graphs with cycles, 3 to 25
// nodes, fixed seeds, 500 of each (corpus 4, DESIGN.md §12), and runs the
// checker on every drawing.
func TestRandom(t *testing.T) {
	total, unrouted, labels, unlabelled := 0, 0, 0, 0
	for _, acyclic := range []bool{true, false} {
		rng := rand.New(rand.NewSource(map[bool]int64{true: 1, false: 2}[acyclic]))
		for i := 0; i < 500; i++ {
			m := randomModel(rng, 3+rng.Intn(23), acyclic)
			m.Direction = graphmodel.Direction(rng.Intn(4))
			_, u, l := check(t, m)
			if t.Failed() {
				t.Fatalf("graph %d (acyclic %v): %+v", i, acyclic, m.Edges)
			}
			total += len(m.Edges)
			unrouted += u
			unlabelled += l
			for _, e := range m.Edges {
				if e.Label != "" {
					labels++
				}
			}
		}
	}
	t.Logf("%d of %d edges unrouted, %d of %d labels unplaced", unrouted, total, unlabelled, labels)
	if unrouted*100 > total || unlabelled*100 > labels {
		t.Errorf("%d of %d edges unrouted, %d of %d labels unplaced", unrouted, total, unlabelled, labels)
	}
}

// TestRandomTight runs the checker on random graphs, with groups and
// without, at the smallest spacing the --max-width ladder takes
// (-x 1 -y 1 -p 0), where a cell is as narrow as its piece allows.
func TestRandomTight(t *testing.T) {
	tight := graphmodel.Options{PaddingX: 1, PaddingY: 1}
	rng := rand.New(rand.NewSource(4))
	for i := 0; i < 300; i++ {
		var m graphmodel.Model
		if i%3 == 2 {
			m = groupedModel(rng, 3+rng.Intn(15))
		} else {
			m = randomModel(rng, 3+rng.Intn(15), i%3 == 0)
		}
		m.Direction = graphmodel.Direction(rng.Intn(4))
		checkWith(t, m, tight)
		if t.Failed() {
			t.Fatalf("graph %d: %+v\n%+v", i, m.Groups, m.Edges)
		}
	}
}
