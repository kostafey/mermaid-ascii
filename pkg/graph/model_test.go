// SPDX-License-Identifier: MIT

package graph

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram/testutil"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// TestModelRoundTrip checks that the model loses nothing classic draws:
// every golden graph, drawn from Properties, from fromModel(Model()) and by
// Classic.Place, gives the same bytes in both character sets.
func TestModelRoundTrip(t *testing.T) {
	for _, dir := range []string{"ascii", "extended-chars", "multibyte"} {
		t.Run(dir, func(t *testing.T) {
			files, err := os.ReadDir(filepath.Join("testdata", dir))
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range files {
				if file.IsDir() || !strings.HasSuffix(file.Name(), ".txt") {
					continue
				}
				t.Run(file.Name(), func(t *testing.T) {
					checkModelRoundTrip(t, filepath.Join("testdata", dir, file.Name()))
				})
			}
		})
	}
}

func checkModelRoundTrip(t *testing.T, path string) {
	tc, err := testutil.ReadTestCase(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse(tc.Mermaid, "cli")
	if err != nil {
		t.Fatal(err)
	}
	m := p.Model()
	if again := fromModel(m).Model(); !reflect.DeepEqual(m, again) {
		t.Fatalf("Model() after fromModel differs:\n got %+v\nwant %+v", again, m)
	}

	for _, useAscii := range []bool{true, false} {
		p.paddingX, p.paddingY, p.useAscii = tc.PaddingX, tc.PaddingY, useAscii
		want := Draw(p)

		q := fromModel(m)
		q.paddingX, q.paddingY, q.useAscii = tc.PaddingX, tc.PaddingY, useAscii
		if got := Draw(q); got != want {
			t.Errorf("ascii=%v: Draw(fromModel(Model())) differs\nwant:\n%s\ngot:\n%s", useAscii, want, got)
		}

		placed, diags := Classic{}.Place(m, graphmodel.Options{
			PaddingX:      tc.PaddingX,
			PaddingY:      tc.PaddingY,
			BorderPadding: defaultBoxBorderPadding,
			ASCII:         useAscii,
			StyleType:     "cli",
		})
		if placed.Text != want {
			t.Errorf("ascii=%v: Classic.Place differs\nwant:\n%s\ngot:\n%s", useAscii, want, placed.Text)
		}
		if len(diags) != 0 {
			t.Errorf("ascii=%v: unexpected diagnostics %v", useAscii, diags)
		}
		checkClassicPlaced(t, m, placed)
	}
}

// checkClassicPlaced checks the geometry classic reports against its text.
func checkClassicPlaced(t *testing.T, m graphmodel.Model, placed graphmodel.Placed) {
	t.Helper()
	lines := strings.Split(placed.Text, "\n")
	if len(lines) != placed.Height {
		t.Errorf("Height = %d, text has %d lines", placed.Height, len(lines))
	}
	if len(placed.Nodes) != len(m.Nodes) || len(placed.Groups) != len(m.Groups) || placed.Edges != nil {
		t.Fatalf("Placed has %d nodes, %d groups, edges %v; model has %d nodes, %d groups",
			len(placed.Nodes), len(placed.Groups), placed.Edges != nil, len(m.Nodes), len(m.Groups))
	}
	for i, box := range placed.Nodes {
		r := box.Rect
		if r.W < 2 || r.H < 2 || r.X < 0 || r.Y < 0 || r.X+r.W > placed.Width || r.Y+r.H > placed.Height {
			t.Errorf("node %s: box %+v outside the %dx%d canvas", m.Nodes[i].ID, r, placed.Width, placed.Height)
		}
	}
	for i, box := range placed.Groups {
		r := box.Rect
		if r == (graphmodel.Rect{}) {
			continue
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > placed.Width || r.Y+r.H > placed.Height {
			t.Errorf("group %d: box %+v outside the %dx%d canvas", i, r, placed.Width, placed.Height)
		}
		for _, member := range m.Groups[i].Members {
			n := placed.Nodes[member].Rect
			if n.X < r.X || n.Y < r.Y || n.X+n.W > r.X+r.W || n.Y+n.H > r.Y+r.H {
				t.Errorf("group %d: member %s box %+v not inside %+v", i, m.Nodes[member].ID, n, r)
			}
		}
	}
}

func TestModelFromMermaid(t *testing.T) {
	src := strings.Join([]string{
		"%% a comment",                // 1
		"graph RL",                    // 2
		"A --> B",                     // 3
		"C -.-> D",                    // 4
		"",                            // 5
		"A <-->|both| E",              // 6
		"subgraph outer [Outer box]",  // 7
		"  F[\"two<br>lines\"] ==> B", // 8
		"  subgraph inner",            // 9
		"    G --o H",                 // 10
		"  end",                       // 11
		"end",                         // 12
		"style A fill:#f00",           // 13
		"I[alone]:::warm",             // 14
		"classDef warm fill:#fa0",     // 15
		"X --- Y\\nY --x Z",           // 16
	}, "\n")
	p, err := Parse(src, "cli")
	if err != nil {
		t.Fatal(err)
	}
	m := p.Model()

	if m.Direction != graphmodel.RL {
		t.Errorf("Direction = %v, want RL", m.Direction)
	}

	type nodeWant struct {
		id       string
		line     int
		label    []string
		class    string
		fallback bool
	}
	nodes := []nodeWant{
		{"A", 3, []string{"A"}, "", false},
		{"B", 3, []string{"B"}, "", false},
		{"C", 4, []string{"C"}, "", false},
		{"D", 4, []string{"D"}, "", false},
		{"E", 6, []string{"E"}, "", false},
		{"F", 8, []string{"two", "lines"}, "", false},
		{"G", 10, []string{"G"}, "", false},
		{"H", 10, []string{"H"}, "", false},
		{"style A fill:#f00", 13, []string{"style A fill:#f00"}, "", true},
		{"I", 14, []string{"alone"}, "warm", true},
		{"X", 16, []string{"X"}, "", false},
		{"Y", 16, []string{"Y"}, "", false},
		{"Z", 16, []string{"Z"}, "", false},
	}
	if len(m.Nodes) != len(nodes) {
		t.Fatalf("got %d nodes %+v, want %d", len(m.Nodes), m.Nodes, len(nodes))
	}
	for i, w := range nodes {
		n := m.Nodes[i]
		if n.ID != w.id || n.Line != w.line || !reflect.DeepEqual(n.Label, w.label) || n.Class != w.class || n.Fallback != w.fallback {
			t.Errorf("node %d = %+v, want %+v", i, n, w)
		}
	}

	type edgeWant struct {
		from, to   string
		label      string
		stroke     graphmodel.Stroke
		head, tail graphmodel.Head
		line       int
	}
	edges := []edgeWant{
		{"A", "B", "", graphmodel.Solid, graphmodel.HeadArrow, graphmodel.HeadNone, 3},
		{"C", "D", "", graphmodel.Dotted, graphmodel.HeadArrow, graphmodel.HeadNone, 4},
		{"A", "E", "both", graphmodel.Solid, graphmodel.HeadArrow, graphmodel.HeadArrow, 6},
		{"F", "B", "", graphmodel.Thick, graphmodel.HeadArrow, graphmodel.HeadNone, 8},
		{"G", "H", "", graphmodel.Solid, graphmodel.HeadCircle, graphmodel.HeadNone, 10},
		{"X", "Y", "", graphmodel.Solid, graphmodel.HeadNone, graphmodel.HeadNone, 16},
		{"Y", "Z", "", graphmodel.Solid, graphmodel.HeadCross, graphmodel.HeadNone, 16},
	}
	if len(m.Edges) != len(edges) {
		t.Fatalf("got %d edges %+v, want %d", len(m.Edges), m.Edges, len(edges))
	}
	for i, w := range edges {
		e := m.Edges[i]
		got := edgeWant{m.Nodes[e.From].ID, m.Nodes[e.To].ID, e.Label, e.Stroke, e.Head, e.Tail, e.Line}
		if got != w {
			t.Errorf("edge %d = %+v, want %+v", i, got, w)
		}
	}

	groups := []graphmodel.Group{
		{ID: "outer", Label: []string{"Outer box"}, Members: []int{5, 6, 7}, Parent: -1, Line: 7},
		{ID: "", Label: []string{"inner"}, Members: []int{6, 7}, Parent: 0, Line: 9},
	}
	if !reflect.DeepEqual(m.Groups, groups) {
		t.Errorf("groups = %+v, want %+v", m.Groups, groups)
	}

	if got := m.Classes["warm"]; !reflect.DeepEqual(got, map[string]string{"fill": "#fa0"}) {
		t.Errorf("class warm = %v", got)
	}
}

func TestModelNodeOrderFollowsEdgeExpansion(t *testing.T) {
	p, err := Parse("graph TD\nA & B --> C\nA-->D\nE-->A", "cli")
	if err != nil {
		t.Fatal(err)
	}
	m := p.Model()
	var ids []string
	for _, n := range m.Nodes {
		ids = append(ids, n.ID)
	}
	if want := []string{"A", "C", "B", "D", "E"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("node order = %v, want %v", ids, want)
	}
	var edges []string
	for _, e := range m.Edges {
		edges = append(edges, m.Nodes[e.From].ID+">"+m.Nodes[e.To].ID)
	}
	if want := []string{"A>C", "B>C", "A>D", "E>A"}; !reflect.DeepEqual(edges, want) {
		t.Errorf("edge order = %v, want %v", edges, want)
	}
}

func TestModelDirections(t *testing.T) {
	for _, tc := range []struct {
		header string
		want   graphmodel.Direction
	}{
		{"graph", graphmodel.TB},
		{"graph TD", graphmodel.TB},
		{"flowchart TB", graphmodel.TB},
		{"graph BT", graphmodel.BT},
		{"graph LR", graphmodel.LR},
		{"flowchart RL", graphmodel.RL},
	} {
		p, err := Parse(tc.header+"\nA --> B", "cli")
		if err != nil {
			t.Fatalf("%s: %v", tc.header, err)
		}
		if got := p.Model().Direction; got != tc.want {
			t.Errorf("%s: Direction = %v, want %v", tc.header, got, tc.want)
		}
	}
}

func TestGraphLineStarts(t *testing.T) {
	src := "graph LR\\nA --> B\nC[\"one\ntwo\"] --> D\n\nE --> F\\nG"
	lines := splitGraphLines(src)
	want := []int{1, 1, 2, 4, 5, 5}
	if got := graphLineStarts(src, lines); !reflect.DeepEqual(got, want) {
		t.Errorf("graphLineStarts = %v for %q, want %v", got, lines, want)
	}
}
