// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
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
