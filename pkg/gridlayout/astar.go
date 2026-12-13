// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Layout/Scout.pm: _astar,
// _astar_distance, _astar_modifier, _astar_near_nodes, and the start and
// stop sets of _find_path_astar.

package gridlayout

import (
	"errors"
	"slices"
)

// cellUse is what A* may do with a grid cell.
type cellUse uint8

const (
	cellFree    cellUse = iota
	cellCrossH          // a plain horizontal piece of another edge: may be crossed going north or south
	cellCrossV          // a plain vertical piece of another edge: may be crossed going east or west
	cellBlocked         // a node, a corner, a crossing, a label, an arrowhead...
	cellBorderH         // a group's top or bottom frame: may be crossed going north or south
	cellBorderV         // a group's left or right frame: may be crossed going east or west
)

// The costs of _astar_modifier.
const (
	costStep     = 1
	costBend     = 6
	costCrossing = 30
)

// astarLimit is Graph::Easy's guard against endless searching, in steps.
const astarLimit = 2_000_000

// The ways a search fails (ALGORITHM.md §13 D11: an exhausted search is a
// failure, not an empty path).
var (
	errNoStart   = errors.New("no free cell beside the source")
	errNoStop    = errors.New("no free cell beside the target")
	errExhausted = errors.New("no path")
	errLimit     = errors.New("search limit reached")
	errCancelled = errors.New("search cancelled")
)

// astarStart is a cell beside the source node and the side the edge leaves
// the node through, which is also the direction it enters the cell in.
type astarStart struct {
	at  Coord
	out Sides
}

// astarStop is a cell beside the target node and the side of the cell
// that faces the node: the direction of the arrowhead.
type astarStop struct {
	at   Coord
	into Sides
}

// astar is one search: Graph::Easy's _astar, with these changes
// (ALGORITHM.md §13, DESIGN.md §3.7):
//
//   - D5: a state is a cell and the direction the path enters it in, and
//     a cheaper way to a state replaces a dearer one, closed or not. The
//     cost of a step depends on the direction, so only with the direction
//     in the state is the result the cheapest path; Graph::Easy keeps the
//     first path found.
//   - D6: a start state costs one step; the heuristic is counted once.
//   - D7: the crossing cost is charged for the cell entered.
//   - Turning into the target counts as a bend, so that of two paths the
//     one arriving straight wins.
//   - A crossing is entered and left straight, never at a start or stop
//     cell, where the edge's end is drawn.
//   - A path does not pass through its own cells.
//   - D11: failures are errors.
//
// Kept: step 1, bend +6, crossing +30; the heuristic, the Manhattan
// distance to the nearest stop plus 1 when a bend is unavoidable; the
// neighbour order right, down, left, up; ties in insertion order.
type astar struct {
	use      func(Coord) cellUse
	min, max Coord // the search box, inclusive
	starts   []astarStart
	stops    []astarStop
	limit    int         // steps; 0 means astarLimit
	cancel   func() bool // asked every 1024 steps, may be nil
	// loop is set for a self-loop, whose start and stop cells are the
	// same: a path must then leave its start cell before it may stop.
	loop bool
	// straight asks for a path with at least one straight piece in a
	// free cell, where an edge label can go (DESIGN.md §3.8). The state
	// then also holds whether the path has had one.
	straight bool
	// toll, when set, is an extra cost for entering a cell.
	toll func(Coord) int
}

// astarPath is a found path: its cells from the start to the stop cell,
// which start and stop they are (indexes), and its cost.
type astarPath struct {
	cells       []Coord
	start, stop int
	cost        int
}

// astarEntry is a heap entry: a state (a cell and the direction the path
// entered it in, as an index) to expand, or with done set, the path
// through the state's stop cell into the target.
type astarEntry struct {
	state int32
	g     int
	done  bool
}

// astarDistance is _astar_distance: the Manhattan distance, plus 1 when
// both coordinates differ, since a bend is then unavoidable.
func astarDistance(a, b Coord) int {
	dx, dy := abs(a.X-b.X), abs(a.Y-b.Y)
	if dx != 0 && dy != 0 {
		dx++
	}
	return dx + dy
}

// stepCost is _astar_modifier for entering a cell of use u going in
// direction dir, having entered the current cell going in direction from.
func stepCost(from, dir Sides, u cellUse) int {
	cost := costStep
	if u == cellCrossH || u == cellCrossV {
		cost += costCrossing
	}
	if from != dir {
		cost += costBend
	}
	return cost
}

func (a *astar) inBox(c Coord) bool {
	return c.X >= a.min.X && c.X <= a.max.X && c.Y >= a.min.Y && c.Y <= a.max.Y
}

func (a *astar) run() (astarPath, error) {
	// The box as dense arrays: what each cell is, and per state (cell and
	// direction) the cheapest cost known and the state before it.
	w, h := a.max.X-a.min.X+1, a.max.Y-a.min.Y+1
	if w <= 0 || h <= 0 {
		return astarPath{}, errNoStart
	}
	cellIndex := func(c Coord) int { return (c.Y-a.min.Y)*w + (c.X - a.min.X) }
	uses := make([]cellUse, w*h)
	var tolls []int
	if a.toll != nil {
		tolls = make([]int, w*h)
	}
	for y := a.min.Y; y <= a.max.Y; y++ {
		for x := a.min.X; x <= a.max.X; x++ {
			uses[cellIndex(Coord{x, y})] = a.use(Coord{x, y})
			if tolls != nil {
				tolls[cellIndex(Coord{x, y})] = a.toll(Coord{x, y})
			}
		}
	}
	stopAt := make([]int32, w*h) // stop index + 1 by cell, 0 if none
	startOf := make([]int32, w*h)
	var stops []Coord
	for i, s := range a.stops {
		if a.inBox(s.at) && stopAt[cellIndex(s.at)] == 0 && uses[cellIndex(s.at)] == cellFree {
			stopAt[cellIndex(s.at)] = int32(i + 1)
			stops = append(stops, s.at)
		}
	}
	if len(stops) == 0 {
		return astarPath{}, errNoStop
	}
	hDist := func(c Coord) int {
		best := astarDistance(c, stops[0])
		for _, s := range stops[1:] {
			best = min(best, astarDistance(c, s))
		}
		return best
	}

	const none = -1
	stride := 1 // states per cell and direction: 2 with the straight bit
	if a.straight {
		stride = 2
	}
	g := make([]int32, w*h*4*stride)
	parent := make([]int32, w*h*4*stride)
	for i := range g {
		g[i], parent[i] = none, none
	}
	state := func(c Coord, d Sides, bit int) int32 {
		return int32((cellIndex(c)*4+dirIndex(d))*stride + bit)
	}
	coordOf := func(st int32) Coord {
		ci := int(st) / (4 * stride)
		return Coord{a.min.X + ci%w, a.min.Y + ci/w}
	}
	dirOf := func(st int32) Sides { return directions[(int(st)/stride)%4] }
	bitOf := func(st int32) int { return int(st) % stride }
	// onPath reports whether cell c is on the path ending in state st.
	onPath := func(st int32, c Coord) bool {
		for ; st != none; st = parent[st] {
			if coordOf(st) == c {
				return true
			}
		}
		return false
	}

	var open heap[astarEntry]
	for i, s := range a.starts {
		if !a.inBox(s.at) || startOf[cellIndex(s.at)] != 0 || uses[cellIndex(s.at)] != cellFree {
			continue
		}
		startOf[cellIndex(s.at)] = int32(i + 1)
		st := state(s.at, s.out, 0)
		g[st] = costStep
		open.add(costStep+hDist(s.at), astarEntry{state: st, g: costStep})
	}
	if open.elements() == 0 {
		return astarPath{}, errNoStart
	}

	limit := a.limit
	if limit == 0 {
		limit = astarLimit
	}
	for steps := 1; ; steps++ {
		_, e, ok := open.extractTop()
		if !ok {
			return astarPath{}, errExhausted
		}
		if steps > limit {
			return astarPath{}, errLimit
		}
		if steps%1024 == 0 && a.cancel != nil && a.cancel() {
			return astarPath{}, errCancelled
		}
		cur := e.state
		at, dir, bit := coordOf(cur), dirOf(cur), bitOf(cur)
		if e.done {
			return a.path(cur, e.g, parent, coordOf, startOf, stopAt, cellIndex), nil
		}
		if e.g > int(g[cur]) {
			continue // a cheaper way to this state was found after this entry was added
		}
		if i := stopAt[cellIndex(at)]; i != 0 && (!a.loop || parent[cur] != none) &&
			(!a.straight || bit == 1 || dir == a.stops[i-1].into) {
			total := e.g
			if dir != a.stops[i-1].into {
				total += costBend
			}
			open.add(total, astarEntry{state: cur, g: total, done: true})
		}
		dirs := directions[:]
		if u := uses[cellIndex(at)]; u != cellFree {
			dirs = []Sides{dir} // straight through a crossing or a frame
		}
		for _, d := range dirs {
			if d == opposite(dir) {
				continue // back where it came from
			}
			next := at.step(d)
			if !a.inBox(next) {
				continue
			}
			u := uses[cellIndex(next)]
			switch {
			case u == cellBlocked:
				continue
			case (u == cellCrossH || u == cellBorderH) && d != north && d != south,
				(u == cellCrossV || u == cellBorderV) && d != east && d != west:
				continue
			}
			// A path does not cross itself. Coming back to a free cell is
			// never cheaper for an edge between two nodes, so only a
			// self-loop, which may return into its own start cell, a
			// crossing, which takes one more piece only, and a search for a
			// straight piece, whose path may come back to find one, need
			// the test.
			if (a.loop || a.straight || u != cellFree) && onPath(cur, next) {
				continue
			}
			nb := bit
			if a.straight && d == dir && uses[cellIndex(at)] == cellFree {
				nb = 1 // the piece at `at` is straight
			}
			ns := state(next, d, nb)
			ng := e.g + stepCost(dir, d, u)
			if tolls != nil {
				ng += tolls[cellIndex(next)]
			}
			if old := g[ns]; old != none && int(old) <= ng {
				continue
			}
			g[ns] = int32(ng)
			parent[ns] = cur
			open.add(ng+hDist(next), astarEntry{state: ns, g: ng})
		}
	}
}

// dirIndex is the index of d in directions.
func dirIndex(d Sides) int {
	switch d {
	case east:
		return 0
	case south:
		return 1
	case west:
		return 2
	}
	return 3
}

// path follows the parent links back from the state at the stop cell to a
// start state, the only states without a parent: nothing is cheaper than
// a start, so no other way to one ever replaces it.
func (a *astar) path(end int32, cost int, parent []int32, coordOf func(int32) Coord, startOf, stopAt []int32, cellIndex func(Coord) int) astarPath {
	var cells []Coord
	for st := end; st != -1; st = parent[st] {
		cells = append(cells, coordOf(st))
	}
	slices.Reverse(cells)
	return astarPath{
		cells: cells,
		start: int(startOf[cellIndex(cells[0])]) - 1,
		stop:  int(stopAt[cellIndex(cells[len(cells)-1])]) - 1,
		cost:  cost,
	}
}
