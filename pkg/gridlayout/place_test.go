// SPDX-License-Identifier: GPL-2.0-or-later

// TestSideOrder and TestNearPlaces port Graph::Easy 0.76, t/layout.t
// (_shuffle_dir, _near_places); the rest is new.

package gridlayout

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

func TestSideOrder(t *testing.T) {
	for _, tc := range []struct {
		flow Sides
		want [4]Sides
	}{
		{north, [4]Sides{north, east, west, south}}, // shuffle 0: 3,0,2,1
		{east, [4]Sides{east, south, west, north}},  // shuffle 90: 0,1,2,3
		{west, [4]Sides{west, north, south, east}},  // shuffle 270: 2,3,1,0
		{south, [4]Sides{south, west, east, north}}, // shuffle 180: 1,2,0,3
	} {
		if got := sideOrder(tc.flow); got != tc.want {
			t.Errorf("sideOrder(%04b) = %v, want %v", tc.flow, got, tc.want)
		}
	}
}

func TestNearPlaces(t *testing.T) {
	g := newEngine(testModel("A>B"))
	got := g.nearPlaces(0, Coord{1, 1}, 3, east, true)
	want := []nearPlace{{Coord{4, 1}, east}, {Coord{1, 4}, south}, {Coord{-2, 1}, west}, {Coord{1, -2}, north}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("1x1 node: %v, want %v", got, want)
	}

	g.nodes[0].cx = 3
	got = g.nearPlaces(0, Coord{0, 0}, 1, south, true)
	want = []nearPlace{
		{Coord{0, 1}, south}, {Coord{1, 1}, south}, {Coord{2, 1}, south},
		{Coord{-1, 0}, west}, {Coord{3, 0}, east},
		{Coord{0, -1}, north}, {Coord{1, -1}, north}, {Coord{2, -1}, north},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("3x1 node: %v, want %v", got, want)
	}

	g.placeAt(1, Coord{1, 1})
	if got := g.nearPlaces(0, Coord{0, 0}, 1, south, false); len(got) != 7 {
		t.Errorf("an occupied cell is not left out: %v", got)
	}
}

func TestGrow(t *testing.T) {
	for _, tc := range []struct {
		name   string
		dir    graphmodel.Direction
		edges  []string
		cx, cy int // of node A
	}{
		{"three edges stay one cell", graphmodel.TB, []string{"A>B", "A>C", "A>D"}, 1, 1},
		{"four edges, a source", graphmodel.LR, []string{"A>B", "A>C", "A>D", "A>E"}, 1, 1},
		{"five edges grow across a left-right flow", graphmodel.LR, []string{"A>B", "A>C", "A>D", "A>E", "A>F"}, 1, 3},
		{"a sink does not count its front side", graphmodel.LR, []string{"B>A", "C>A", "D>A", "E>A"}, 1, 3},
		{"a self-loop counts once", graphmodel.TB, []string{"A>A", "A>B", "A>C"}, 1, 1},
		{"nine edges: 1x3, 3x3, 3x5", graphmodel.LR, []string{"A>B", "A>C", "A>D", "A>E", "A>F", "A>G", "A>H", "A>I", "A>J"}, 3, 5},
		// A fan top to bottom: a port for each edge out below (fan).
		{"a fan of four, top to bottom", graphmodel.TB, []string{"A>B", "A>C", "A>D", "A>E"}, 7, 1},
		{"a fan of five, top to bottom", graphmodel.TB, []string{"A>B", "A>C", "A>D", "A>E", "A>F"}, 9, 1},
		{"a fan of four, bottom to top", graphmodel.BT, []string{"A>B", "A>C", "A>D", "A>E"}, 7, 1},
		{"three edges out are no fan", graphmodel.TB, []string{"A>B", "A>C", "A>D", "E>A"}, 1, 1},
		{"edges in are no fan", graphmodel.TB, []string{"B>A", "C>A", "D>A", "E>A"}, 3, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := testModel(tc.edges...)
			m.Direction = tc.dir
			g := newEngine(m)
			g.grow()
			a := g.nodes[slices.IndexFunc(m.Nodes, func(n graphmodel.Node) bool { return n.ID == "A" })]
			if a.cx != tc.cx || a.cy != tc.cy {
				t.Errorf("A is %dx%d, want %dx%d", a.cx, a.cy, tc.cx, tc.cy)
			}
		})
	}
}

func (g *engine) queueString() string {
	var out []string
	for _, a := range g.queue {
		switch a.kind {
		case actPlace:
			out = append(out, "place "+g.m.Nodes[a.node].ID)
		case actChain:
			out = append(out, "chain "+g.m.Nodes[a.node].ID+" after "+g.m.Nodes[a.parent].ID)
		default:
			e := g.edges[a.edge]
			out = append(out, "trace "+g.m.Nodes[e.from].ID+">"+g.m.Nodes[e.to].ID)
		}
	}
	return strings.Join(out, ", ")
}

func TestBuildQueue(t *testing.T) {
	g := newEngine(testModel("A>B", "A>C", "C>D", "B>B", "D>A", "B>D"))
	g.grow()
	g.assignRanks()
	g.findChains()
	g.queue = g.buildQueue()
	// Chains A B and C D: C takes D from B's chain only after B's length
	// was compared, as in Graph::Easy.
	want := "place A, chain B after A, trace A>B, trace B>B, " +
		"place C, chain D after C, trace C>D, trace A>C, " +
		"place A, trace D>A, place B, trace B>D, place C, place D"
	if got := g.queueString(); got != want {
		t.Errorf("queue\n got %s\nwant %s", got, want)
	}
}

func TestLayoutGrid(t *testing.T) {
	for _, tc := range []struct {
		name  string
		dir   graphmodel.Direction
		edges []string
		want  string
	}{
		{"chain", graphmodel.TB, []string{"A>B", "B>C"}, `
A
│
B
│
C`},
		{"fork, the shorter branch beside", graphmodel.LR, []string{"A>B", "A>C", "C>D"}, `
A─C─D
│....
B....`},
		{"diamond: the second chain goes left, the next side in a top-down flow", graphmodel.TB,
			[]string{"A>B", "A>C", "B>D", "C>D"}, `
C─A
│.│
D─B`},
		{"back edge round the side", graphmodel.TB, []string{"A>B", "B>C", "C>A"}, `
A┐
││
B│
││
C┘`},
		{"self-loop above, the first side in a left-right flow", graphmodel.LR, []string{"A>A", "A>B"}, `
@..
A─B`},
		{"bottom to top", graphmodel.BT, []string{"A>B", "B>C", "A>C"}, `
┌C
││
│B
││
└A`},
		{"a grown node takes five edges", graphmodel.LR, []string{"A>B", "A>C", "A>D", "A>E", "A>F"}, `
E─A─B
..A..
F─A─C
..│..
..D..`},
		{"a fan of five top to bottom: the children in a row below", graphmodel.TB, []string{"A>B", "A>C", "A>D", "A>E", "A>F"}, `
AAAAAAAAA
│.│.│.│.│
B.C.D.E.F`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := testModel(tc.edges...)
			m.Direction = tc.dir
			g := newEngine(m)
			g.layoutGrid()
			if got, want := g.picture(), strings.TrimSpace(tc.want); got != want {
				t.Errorf("got\n%s\nwant\n%s", got, want)
			}
			for _, d := range g.diagnostics() {
				t.Error(d.Message)
			}
		})
	}
}

// TestBacktrack walls in the cell where B goes first: the edge cannot
// end there, so B moves to its next candidate.
func TestBacktrack(t *testing.T) {
	setup := func() *engine {
		m := testModel("A>B")
		m.Direction = graphmodel.LR
		g := newEngine(m)
		for _, c := range []Coord{{1, 0}, {3, 0}, {2, -1}, {2, 1}} {
			g.reserve(c)
		}
		return g
	}
	g := setup()
	g.layoutGrid()
	if d := g.diagnostics(); len(d) != 0 {
		t.Fatalf("diagnostics: %v", d)
	}
	if b := g.nodes[1]; b.pos != (Coord{0, 2}) || b.try != 1 {
		t.Errorf("B at %v with try %d, want (0,2) with try 1:\n%s", b.pos, b.try, g.picture())
	}

	// Without a budget nothing moves, and the edge is reported.
	g = setup()
	g.grow()
	g.assignRanks()
	g.findChains()
	g.queue = g.buildQueue()
	g.runQueueBudget(0)
	d := g.diagnostics()
	if len(d) != 1 || d[0].Code != "edge-unroutable" || d[0].Subject.Edge != "A->B" {
		t.Errorf("diagnostics %v, want one edge-unroutable for A->B", d)
	}
	if b := g.nodes[1]; b.pos != (Coord{2, 0}) || b.try != 0 {
		t.Errorf("B at %v with try %d, want (2,0) with try 0", b.pos, b.try)
	}
}

// TestLayoutInvariants lays out random graphs and checks what placement
// and routing promise: nodes do not touch, every routed path runs from a
// cell beside its source to a cell beside its target through free cells
// and plain crossings.
func TestLayoutInvariants(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	unrouted, total := 0, 0
	for i := 0; i < 200; i++ {
		n := 3 + rng.Intn(14)
		var edges []string
		for k := 0; k < n+rng.Intn(n); k++ {
			a, b := rng.Intn(n), rng.Intn(n)
			if i%2 == 0 && a > b { // half of them acyclic
				a, b = b, a
			}
			edges = append(edges, fmt.Sprintf("%c>%c", 'A'+a, 'A'+b))
		}
		m := testModel(edges...)
		m.Direction = graphmodel.Direction(i % 4)
		g := newEngine(m)
		g.layoutGrid()
		total += len(g.edges)
		unrouted += len(g.diagnostics())
		if msg := g.checkGrid(); msg != "" {
			t.Fatalf("graph %d %v: %s\n%s", i, edges, msg, g.picture())
		}
		again := newEngine(m)
		again.layoutGrid()
		if again.picture() != g.picture() {
			t.Fatalf("graph %d %v: two runs differ:\n%s\n\n%s", i, edges, g.picture(), again.picture())
		}
	}
	t.Logf("%d of %d edges unrouted", unrouted, total)
	if unrouted*100 > total {
		t.Errorf("%d of %d edges unrouted", unrouted, total)
	}
}

// checkGrid returns what is wrong with the grid, or "".
func (g *engine) checkGrid() string {
	for a := range g.nodes {
		na := g.nodes[a]
		if !na.placed {
			return fmt.Sprintf("node %d not placed", a)
		}
		for b := a + 1; b < len(g.nodes); b++ {
			nb := g.nodes[b]
			if na.pos.X-1 <= nb.pos.X+nb.cx-1 && nb.pos.X <= na.pos.X+na.cx &&
				na.pos.Y-1 <= nb.pos.Y+nb.cy-1 && nb.pos.Y <= na.pos.Y+na.cy {
				return fmt.Sprintf("nodes %d and %d touch", a, b)
			}
		}
	}
	beside := func(c Coord, side Sides, n int) bool {
		return g.nodeAt(c.step(side)) == n
	}
	for i, e := range g.edges {
		if e.path == nil {
			continue
		}
		first, last := e.path[0], e.path[len(e.path)-1]
		if !beside(first.at, first.start, e.from) || !beside(last.at, last.end, e.to) {
			return fmt.Sprintf("edge %d does not end at its nodes", i)
		}
		for k, p := range e.path {
			if k > 0 && toward(e.path[k-1].at, p.at) == 0 {
				return fmt.Sprintf("edge %d: gap at piece %d", i, k)
			}
			cl := g.cells[p.at]
			if cl.node >= 0 {
				return fmt.Sprintf("edge %d runs through node %d", i, cl.node)
			}
			if cl.pieces[1].edge >= 0 {
				a := g.edges[cl.pieces[0].edge].path[cl.pieces[0].piece]
				b := g.edges[cl.pieces[1].edge].path[cl.pieces[1].piece]
				if !a.plain() || !b.plain() || a.sides == b.sides {
					return fmt.Sprintf("edges %d and %d share %v other than crossing", cl.pieces[0].edge, cl.pieces[1].edge, p.at)
				}
			}
		}
	}
	return ""
}
