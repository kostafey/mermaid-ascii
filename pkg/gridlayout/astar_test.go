// SPDX-License-Identifier: GPL-2.0-or-later

// Cases from Graph::Easy 0.76, t/heap.t and t/astar.t, adjusted for
// ALGORITHM.md §13 D5–D7; the grid searches are new (t/astar.t has its
// path tests after an exit).

package gridlayout

import (
	"errors"
	"math/rand"
	"strings"
	"testing"
)

func TestHeap(t *testing.T) {
	extract := func(h *heap[int]) []int {
		var got []int
		for {
			_, v, ok := h.extractTop()
			if !ok {
				return got
			}
			got = append(got, v)
		}
	}
	check := func(name string, h *heap[int], n int) {
		t.Helper()
		if h.elements() != n {
			t.Errorf("%s: %d elements, want %d", name, h.elements(), n)
		}
		got := extract(h)
		for i, v := range got {
			if v != i {
				t.Errorf("%s: extracted %v, want 0..%d in order", name, got, n-1)
				break
			}
		}
		if len(got) != n || h.elements() != 0 {
			t.Errorf("%s: extracted %d of %d, %d left", name, len(got), n, h.elements())
		}
	}

	var h heap[int]
	for i, key := range []int{1, 1, 2, 2, 2, 2, 3} {
		h.add(key, i)
	}
	check("equal keys in insertion order", &h, 7)

	for i, key := range []int{1, 1, 2, 2, 2, 2} {
		h.add(key, i)
	}
	h.add(3, 7)
	h.add(2, 6) // "supposed to end at the end of the row of 2"
	check("late equal key after its row", &h, 8)

	for i := 0; i < 8; i++ {
		h.add(1, i)
	}
	for i := 0; i < 7; i++ {
		h.add(2, i+8)
	}
	for i := 0; i < 16; i++ {
		h.add(3, i+16)
	}
	h.add(2, 15)
	check("32 elements", &h, 32)
}

func TestAstarDistance(t *testing.T) {
	for _, tc := range []struct {
		a, b Coord
		want int
	}{
		{Coord{0, 0}, Coord{3, 0}, 3},
		{Coord{3, 0}, Coord{3, 5}, 5},
		{Coord{0, 0}, Coord{3, 5}, 3 + 5 + 1},
	} {
		if got := astarDistance(tc.a, tc.b); got != tc.want {
			t.Errorf("astarDistance(%v, %v) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

// TestStepCost ports the _astar_modifier cases. D7: the crossing cost is
// for the cell entered, so it is a property of the step here.
func TestStepCost(t *testing.T) {
	for _, tc := range []struct {
		name      string
		from, dir Sides
		use       cellUse
		want      int
	}{
		{"straight", east, east, cellFree, 1},
		{"round a bend", east, south, cellFree, 7},
		{"straight across a vertical line", east, east, cellCrossV, 31},
		{"bend onto a crossing", south, east, cellCrossV, 37},
	} {
		if got := stepCost(tc.from, tc.dir, tc.use); got != tc.want {
			t.Errorf("%s: stepCost = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestPieceSides(t *testing.T) {
	hor, ver := east|west, north|south
	for _, tc := range []struct {
		prev, cur, next Coord
		want            Sides
	}{
		{Coord{0, 0}, Coord{1, 0}, Coord{2, 0}, hor},
		{Coord{2, 0}, Coord{3, 0}, Coord{4, 0}, hor},
		{Coord{4, 0}, Coord{3, 0}, Coord{2, 0}, hor},
		{Coord{2, 0}, Coord{2, 1}, Coord{2, 2}, ver},
		{Coord{2, 2}, Coord{2, 3}, Coord{2, 4}, ver},
		{Coord{2, 2}, Coord{2, 1}, Coord{2, 0}, ver},
		{Coord{0, 0}, Coord{1, 0}, Coord{1, 1}, south | west},
		{Coord{1, 1}, Coord{1, 0}, Coord{0, 0}, south | west},
		{Coord{1, 1}, Coord{1, 0}, Coord{2, 0}, south | east},
		{Coord{2, 0}, Coord{1, 0}, Coord{1, 1}, south | east},
		{Coord{0, 0}, Coord{1, 0}, Coord{1, -1}, north | west},
		{Coord{1, -1}, Coord{1, 0}, Coord{0, 0}, north | west},
	} {
		if got := pieceSides(tc.prev, tc.cur, tc.next); got != tc.want {
			t.Errorf("pieceSides(%v, %v, %v) = %04b, want %04b", tc.prev, tc.cur, tc.next, got, tc.want)
		}
	}
}

// grid is a search set up from a picture: '.' free, '#' blocked, '-' and
// '|' plain pieces of other edges, 'A' the source and 'B' the target (one
// cell each). The box is the picture. Starts and stops are the free
// neighbours of A and B, in the order right, down, left, up.
type grid struct {
	rows []string
	a, b Coord
}

func newGrid(picture string) *grid {
	g := &grid{rows: strings.Split(strings.TrimSpace(picture), "\n")}
	for y, row := range g.rows {
		for x, r := range row {
			switch r {
			case 'A':
				g.a = Coord{x, y}
			case 'B':
				g.b = Coord{x, y}
			}
		}
	}
	return g
}

func (g *grid) use(c Coord) cellUse {
	if c.Y < 0 || c.Y >= len(g.rows) || c.X < 0 || c.X >= len(g.rows[c.Y]) {
		return cellBlocked
	}
	switch g.rows[c.Y][c.X] {
	case '.':
		return cellFree
	case '-':
		return cellCrossH
	case '|':
		return cellCrossV
	}
	return cellBlocked
}

func (g *grid) search() *astar {
	a := &astar{use: g.use, max: Coord{len(g.rows[0]) - 1, len(g.rows) - 1}}
	for _, d := range directions {
		a.starts = append(a.starts, astarStart{at: g.a.step(d), out: d})
		a.stops = append(a.stops, astarStop{at: g.b.step(d), into: opposite(d)})
	}
	return a
}

// draw returns the picture with the path's cells as '*', crossings as '+'.
func (g *grid) draw(p astarPath) string {
	rows := make([][]byte, len(g.rows))
	for y := range g.rows {
		rows[y] = []byte(g.rows[y])
	}
	for _, c := range p.cells {
		if rows[c.Y][c.X] == '.' {
			rows[c.Y][c.X] = '*'
		} else {
			rows[c.Y][c.X] = '+'
		}
	}
	out := make([]string, len(rows))
	for y := range rows {
		out[y] = string(rows[y])
	}
	return strings.Join(out, "\n")
}

func TestAstarSearches(t *testing.T) {
	for _, tc := range []struct {
		name, picture, want string
		cost                int
	}{
		{"straight", `
.......
.A...B.
.......`, `
.......
.A***B.
.......`, 3},
		{"one bend, along the flow first", `
......
.A....
......
....B.
......`, `
......
.A***.
....*.
....B.
......`, 10},
		{"through the gap in a wall", `
.......
.A.#...
...#...
.....B.
...#...`, `
.......
.A.#...
.*.#...
.****B.
...#...`, 11},
		{"across a vertical line", `
...|...
.A.|.B.
...|...`, `
...|...
.A*+*B.
...|...`, 33},
		{"round a horizontal line, not along it; down before up on a tie", `
.......
.A.-.B.
.......`, `
.......
.A.-.B.
.*****.`, 17},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newGrid(tc.picture)
			p, err := g.search().run()
			if err != nil {
				t.Fatal(err)
			}
			if got, want := g.draw(p), strings.TrimSpace(tc.want); got != want || p.cost != tc.cost {
				t.Errorf("got cost %d:\n%s\nwant cost %d:\n%s", p.cost, got, tc.cost, want)
			}
			if c := pathCost(g, p); c != p.cost {
				t.Errorf("reported cost %d, the path costs %d", p.cost, c)
			}
		})
	}
}

func TestAstarFailures(t *testing.T) {
	for _, tc := range []struct {
		name, picture string
		limit         int
		want          error
	}{
		{"target walled in", `
..........
.A..#####.
....#.B.#.
....#####.
..........`, 0, errExhausted},
		{"no free cell beside the target", `
.....#.
.A..#B#
.....#.`, 0, errNoStop},
		{"no free cell beside the source", `
.#.....
#A#..B.
.#.....`, 0, errNoStart},
		{"step limit", `
.......
.A...B.
.......`, 2, errLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newGrid(tc.picture).search()
			s.limit = tc.limit
			if _, err := s.run(); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// pathCost recomputes the cost of a path from its cells.
func pathCost(g *grid, p astarPath) int {
	s := g.search()
	cost := costStep
	dir := s.starts[p.start].out
	for i := 1; i < len(p.cells); i++ {
		d := toward(p.cells[i-1], p.cells[i])
		cost += stepCost(dir, d, g.use(p.cells[i]))
		dir = d
	}
	if dir != s.stops[p.stop].into {
		cost += costBend
	}
	return cost
}

// cheapest is a plain Dijkstra over the same states and moves as astar,
// without a heuristic: the cost A* must reach.
func cheapest(s *astar) (int, bool) {
	type state struct {
		at  Coord
		dir Sides
	}
	stops := map[Coord]Sides{}
	for _, st := range s.stops {
		if _, dup := stops[st.at]; !dup && s.inBox(st.at) && s.use(st.at) == cellFree {
			stops[st.at] = st.into
		}
	}
	dist := map[state]int{}
	var todo heap[state]
	seen := map[Coord]bool{}
	for _, st := range s.starts {
		if !seen[st.at] && s.inBox(st.at) && s.use(st.at) == cellFree {
			seen[st.at] = true
			dist[state{st.at, st.out}] = costStep
			todo.add(costStep, state{st.at, st.out})
		}
	}
	best := -1
	for {
		d, cur, ok := todo.extractTop()
		if !ok {
			break
		}
		if d > dist[cur] {
			continue
		}
		if into, ok := stops[cur.at]; ok {
			total := d
			if cur.dir != into {
				total += costBend
			}
			if best < 0 || total < best {
				best = total
			}
		}
		dirs := directions[:]
		if u := s.use(cur.at); u == cellCrossH || u == cellCrossV {
			dirs = []Sides{cur.dir}
		}
		for _, dir := range dirs {
			next := cur.at.step(dir)
			if dir == opposite(cur.dir) || !s.inBox(next) {
				continue
			}
			u := s.use(next)
			if u == cellBlocked || u == cellCrossH && dir != north && dir != south || u == cellCrossV && dir != east && dir != west {
				continue
			}
			ns := state{next, dir}
			nd := d + stepCost(cur.dir, dir, u)
			if old, ok := dist[ns]; !ok || nd < old {
				dist[ns] = nd
				todo.add(nd, ns)
			}
		}
	}
	return best, best >= 0
}

// TestAstarFindsTheCheapestPath compares A* with Dijkstra on random grids
// (D5: Graph::Easy returns the first path found, not the cheapest).
func TestAstarFindsTheCheapestPath(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	paths := 0
	defer func() {
		if paths < 100 {
			t.Errorf("only %d of the random grids have a path", paths)
		}
	}()
	for i := 0; i < 300; i++ {
		w, h := 4+rng.Intn(12), 3+rng.Intn(9)
		rows := make([][]byte, h)
		for y := range rows {
			rows[y] = make([]byte, w)
			for x := range rows[y] {
				rows[y][x] = ".......#-|"[rng.Intn(10)]
			}
		}
		a := Coord{rng.Intn(w), rng.Intn(h)}
		b := Coord{rng.Intn(w), rng.Intn(h)}
		if a == b {
			continue
		}
		rows[a.Y][a.X], rows[b.Y][b.X] = 'A', 'B'
		lines := make([]string, h)
		for y := range rows {
			lines[y] = string(rows[y])
		}
		g := newGrid(strings.Join(lines, "\n"))
		p, err := g.search().run()
		want, found := cheapest(g.search())
		if found {
			paths++
		}
		switch {
		case !found && err == nil:
			t.Fatalf("grid %d: A* found cost %d where there is no path:\n%s", i, p.cost, g.draw(p))
		case found && err != nil:
			t.Fatalf("grid %d: A* failed (%v) where a path costs %d:\n%s", i, err, want, strings.Join(lines, "\n"))
		case found && p.cost != want:
			t.Fatalf("grid %d: A* cost %d, cheapest %d:\n%s", i, p.cost, want, g.draw(p))
		case found && pathCost(g, p) != p.cost:
			t.Fatalf("grid %d: reported cost %d, the path costs %d", i, p.cost, pathCost(g, p))
		}
	}
}
