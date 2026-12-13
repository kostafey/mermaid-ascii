// SPDX-License-Identifier: GPL-2.0-or-later

// TestFindPath ports the _find_path cases of Graph::Easy 0.76, t/layout.t;
// the rest is new.

package gridlayout

import (
	"reflect"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// routeOne places A and B at the given cells, blocks the given cells, and
// routes A -> B.
func routeOne(t *testing.T, a, b Coord, blocked ...Coord) []piece {
	t.Helper()
	g := newEngine(testModel("A>B"))
	g.placeAt(0, a)
	if b != a {
		g.placeAt(1, b)
	} else {
		g = newEngine(testModel("A>A"))
		g.placeAt(0, a)
	}
	for _, c := range blocked {
		g.reserve(c)
	}
	if err := g.trace(0); err != nil {
		t.Fatal(err)
	}
	return g.edges[0].path
}

func cellsOf(path []piece) []Coord {
	out := make([]Coord, len(path))
	for i, p := range path {
		out[i] = p.at
	}
	return out
}

func TestFindPath(t *testing.T) {
	for _, tc := range []struct {
		name    string
		a, b    Coord
		blocked []Coord
		want    []Coord
	}{
		{"same cell: a self-loop, east of it in a top-down flow", Coord{1, 1}, Coord{1, 1}, nil, []Coord{{2, 1}}},
		{"a bend", Coord{1, 1}, Coord{2, 2}, nil, []Coord{{2, 1}}},
		{"u-shaped round a blocked cell", Coord{1, 1}, Coord{1, 3}, []Coord{{1, 2}},
			[]Coord{{2, 1}, {2, 2}, {2, 3}}},
		{"blocked on three sides", Coord{1, 1}, Coord{1, 3}, []Coord{{1, 2}, {2, 1}, {0, 1}},
			[]Coord{{1, 0}, {2, 0}, {3, 0}, {3, 1}, {3, 2}, {3, 3}, {2, 3}}},
		{"short straight path", Coord{1, 1}, Coord{1, 3}, nil, []Coord{{1, 2}}},
		{"straight path down", Coord{1, 0}, Coord{1, 5}, nil, []Coord{{1, 1}, {1, 2}, {1, 3}, {1, 4}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cellsOf(routeOne(t, tc.a, tc.b, tc.blocked...)); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("path %v, want %v", got, tc.want)
			}
		})
	}

	// The ends: t/layout.t expects START_N on the first cell and END_S on
	// the last of the straight path down.
	path := routeOne(t, Coord{1, 0}, Coord{1, 5})
	if first, last := path[0], path[len(path)-1]; first.start != north || last.end != south ||
		first.sides != north|south || last.sides != north|south {
		t.Errorf("ends %+v %+v, want start north, end south", first, last)
	}
}

func TestLoopSides(t *testing.T) {
	for _, tc := range []struct {
		dir  graphmodel.Direction
		want Coord
	}{
		{graphmodel.LR, Coord{0, -1}}, // east flow: north first
		{graphmodel.RL, Coord{0, 1}},  // west flow: south first
		{graphmodel.BT, Coord{-1, 0}}, // north flow: west first
		{graphmodel.TB, Coord{1, 0}},  // south flow: east first
	} {
		m := testModel("A>A")
		m.Direction = tc.dir
		g := newEngine(m)
		g.placeAt(0, Coord{0, 0})
		if err := g.trace(0); err != nil {
			t.Fatal(err)
		}
		p := g.edges[0].path
		if len(p) != 1 || p[0].at != tc.want || p[0].start != toward(tc.want, Coord{0, 0}) || p[0].end != p[0].start {
			t.Errorf("%v: loop %+v, want one piece at %v facing the node", tc.dir, p, tc.want)
		}
	}

	// The first side taken, the loop goes to the next.
	m := testModel("A>A")
	m.Direction = graphmodel.LR
	g := newEngine(m)
	g.placeAt(0, Coord{0, 0})
	g.reserve(Coord{0, -1})
	if err := g.trace(0); err != nil || g.edges[0].path[0].at != (Coord{0, 1}) {
		t.Errorf("loop at %v (%v), want south of the node", g.edges[0].path, err)
	}
}

func TestStraighten(t *testing.T) {
	free := func(Coord) bool { return true }
	// Entering east, up, east, up: a step. The corner moves onto the line
	// the path came in on.
	//
	//	    ┌──c        ────┐
	//	────a       =>      │
	cells := []Coord{{0, 2}, {1, 2}, {1, 1}, {2, 1}, {3, 1}, {3, 0}}
	want := []Coord{{0, 2}, {1, 2}, {2, 2}, {3, 2}, {3, 1}, {3, 0}}
	if got := straighten(cells, east, north, free); !reflect.DeepEqual(got, want) {
		t.Errorf("straighten = %v, want %v", got, want)
	}
	// Not when a new cell is taken.
	taken := func(c Coord) bool { return c != (Coord{2, 2}) }
	if got := straighten(cells, east, north, taken); !reflect.DeepEqual(got, cells) {
		t.Errorf("straighten through a taken cell = %v", got)
	}
	// Two bends only: nothing to do.
	cells = []Coord{{0, 0}, {1, 0}, {1, 1}}
	if got := straighten(cells, east, east, free); !reflect.DeepEqual(got, cells) {
		t.Errorf("straighten a single bend = %v", got)
	}
}

// TestRemovePath: taking a path out frees its cells, leaves the other
// edge's piece where the two crossed, and the undo log puts it all back,
// which the repair of edges into groups relies on (DESIGN.md §5).
func TestRemovePath(t *testing.T) {
	g := newEngine(testModel("A>B", "C>D"))
	g.placeAt(0, Coord{1, 0})
	g.placeAt(1, Coord{1, 4})
	g.placeAt(2, Coord{-1, 2})
	g.placeAt(3, Coord{3, 2})
	line := func(sides Sides, cells ...Coord) []piece {
		out := make([]piece, len(cells))
		for i, c := range cells {
			out[i] = piece{at: c, sides: sides}
		}
		return out
	}
	g.addPath(0, line(north|south, Coord{1, 1}, Coord{1, 2}, Coord{1, 3}))
	g.addPath(1, line(east|west, Coord{0, 2}, Coord{1, 2}, Coord{2, 2}))
	cross := Coord{1, 2}
	before := map[Coord]cell{} // lookup only
	for _, c := range append(cellsOf(g.edges[0].path), cellsOf(g.edges[1].path)...) {
		before[c] = g.cells[c]
	}
	paths := [2][]piece{g.edges[0].path, g.edges[1].path}

	mark := len(g.log)
	g.removePath(0)
	if g.edges[0].path != nil {
		t.Errorf("A -> B keeps its path")
	}
	for _, c := range []Coord{{1, 1}, {1, 3}} {
		if g.occupied(c) {
			t.Errorf("%v is still taken", c)
		}
	}
	if cl := g.cells[cross]; cl.pieces[0].edge != 1 || cl.pieces[1].edge >= 0 {
		t.Errorf("at the crossing: %+v, want C -> D's piece alone", cl.pieces)
	}

	g.revert(mark)
	for c, want := range before {
		if got := g.cells[c]; got != want {
			t.Errorf("%v after revert: %+v, want %+v", c, got, want)
		}
	}
	if !reflect.DeepEqual([2][]piece{g.edges[0].path, g.edges[1].path}, paths) {
		t.Errorf("paths after revert differ")
	}
}
