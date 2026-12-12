// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Layout/Scout.pm: _astar,
// _astar_distance, _astar_modifier, _astar_near_nodes, and the start and
// stop sets of _find_path_astar.

package gridlayout

import "errors"

// cellUse is what A* may do with a grid cell.
type cellUse uint8

const (
	cellFree    cellUse = iota
	cellCrossH          // a plain horizontal piece of another edge: may be crossed going north or south
	cellCrossV          // a plain vertical piece of another edge: may be crossed going east or west
	cellBlocked         // a node, a corner, a crossing, a label, an arrowhead...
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
}

// astarPath is a found path: its cells from the start to the stop cell,
// which start and stop they are (indexes), and its cost.
type astarPath struct {
	cells       []Coord
	start, stop int
	cost        int
}

type astarState struct {
	at  Coord
	dir Sides // the direction the path entered at in
}

// astarEntry is a heap entry: a state to expand, or with done set, the
// path through the state's stop cell into the target.
type astarEntry struct {
	state astarState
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
	stopAt := map[Coord]int{} // lookup only: stop index by cell
	for i, s := range a.stops {
		if _, dup := stopAt[s.at]; !dup && a.inBox(s.at) && a.use(s.at) == cellFree {
			stopAt[s.at] = i
		}
	}
	if len(stopAt) == 0 {
		return astarPath{}, errNoStop
	}
	h := func(c Coord) int {
		best := -1
		for _, s := range a.stops {
			if _, ok := stopAt[s.at]; ok {
				if d := astarDistance(c, s.at); best < 0 || d < best {
					best = d
				}
			}
		}
		return best
	}

	g := map[astarState]int{}             // lookup only: cheapest known cost
	parent := map[astarState]astarState{} // lookup only
	startOf := map[Coord]int{}            // lookup only: start index by cell
	var open heap[astarEntry]
	for i, s := range a.starts {
		if _, dup := startOf[s.at]; dup || !a.inBox(s.at) || a.use(s.at) != cellFree {
			continue
		}
		startOf[s.at] = i
		st := astarState{s.at, s.out}
		g[st] = costStep
		open.add(costStep+h(s.at), astarEntry{state: st, g: costStep})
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
		if e.done {
			return a.path(cur, e.g, parent, startOf, stopAt), nil
		}
		if e.g > g[cur] {
			continue // a cheaper way to this state was found after this entry was added
		}
		_, started := parent[cur]
		if i, ok := stopAt[cur.at]; ok && (!a.loop || started) {
			total := e.g
			if cur.dir != a.stops[i].into {
				total += costBend
			}
			open.add(total, astarEntry{state: cur, g: total, done: true})
		}
		dirs := directions[:]
		switch a.use(cur.at) {
		case cellCrossH, cellCrossV:
			dirs = []Sides{cur.dir} // straight through a crossing
		}
		for _, d := range dirs {
			if d == opposite(cur.dir) {
				continue // back where it came from
			}
			next := cur.at.step(d)
			if !a.inBox(next) {
				continue
			}
			u := a.use(next)
			switch {
			case u == cellBlocked:
				continue
			case u == cellCrossH && d != north && d != south, u == cellCrossV && d != east && d != west:
				continue
			}
			if onPath(cur, next, parent) {
				continue // a path does not cross itself
			}
			ns := astarState{next, d}
			ng := e.g + stepCost(cur.dir, d, u)
			if old, seen := g[ns]; seen && old <= ng {
				continue
			}
			g[ns] = ng
			parent[ns] = cur
			open.add(ng+h(next), astarEntry{state: ns, g: ng})
		}
	}
}

// onPath reports whether cell c is on the path that ends in state st.
// With the direction in the state, a path could otherwise come back
// through one of its own cells; that is never cheaper except for a
// self-loop returning into its own start cell.
func onPath(st astarState, c Coord, parent map[astarState]astarState) bool {
	for ok := true; ok; st, ok = parent[st] {
		if st.at == c {
			return true
		}
	}
	return false
}

// path follows the parent links back from the state at the stop cell to a
// start state, the only states without a parent: nothing is cheaper than
// a start, so no other way to one ever replaces it.
func (a *astar) path(end astarState, cost int, parent map[astarState]astarState, startOf, stopAt map[Coord]int) astarPath {
	var cells []Coord
	for st, ok := end, true; ok; st, ok = parent[st] {
		cells = append(cells, st.at)
	}
	for i, j := 0, len(cells)-1; i < j; i, j = i+1, j-1 {
		cells[i], cells[j] = cells[j], cells[i]
	}
	return astarPath{cells: cells, start: startOf[cells[0]], stop: stopAt[end.at], cost: cost}
}
