// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout

import "github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"

// Coord is a grid cell. Coordinates may be negative while laying out.
type Coord struct{ X, Y int }

// Sides is a set of directions: North, East, South, West.
type Sides = graphmodel.Sides

// directions in Graph::Easy's neighbour order: right, down, left, up.
var directions = [4]Sides{east, south, west, north}

// step returns the neighbour of c on side s.
func (c Coord) step(s Sides) Coord {
	switch s {
	case north:
		return Coord{c.X, c.Y - 1}
	case east:
		return Coord{c.X + 1, c.Y}
	case south:
		return Coord{c.X, c.Y + 1}
	case west:
		return Coord{c.X - 1, c.Y}
	}
	return c
}

// toward is the side of a that b lies on, 0 unless they are 4-neighbours.
func toward(a, b Coord) Sides {
	switch {
	case b.X == a.X && b.Y == a.Y-1:
		return north
	case b.X == a.X+1 && b.Y == a.Y:
		return east
	case b.X == a.X && b.Y == a.Y+1:
		return south
	case b.X == a.X-1 && b.Y == a.Y:
		return west
	}
	return 0
}

func opposite(s Sides) Sides {
	return (s<<2 | s>>2) & (north | east | south | west)
}

// pieceSides is the shape of the piece at cur on a path from prev to next:
// the sides it connects. Graph::Easy's _astar_edge_type, with sides instead
// of numbered cell types (DESIGN.md §2.3).
func pieceSides(prev, cur, next Coord) Sides {
	return toward(cur, prev) | toward(cur, next)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
