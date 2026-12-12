// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout

import "github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"

// The glyphs are pkg/graph's (draw.go, arrow.go), so that both layouts look
// alike; DESIGN.md §4.

const (
	north = graphmodel.North
	east  = graphmodel.East
	south = graphmodel.South
	west  = graphmodel.West
)

// frameGlyph is the glyph of a box or group border position: corners by the
// two sides the border continues to.
func frameGlyph(sides graphmodel.Sides, ascii bool) string {
	if ascii {
		switch sides {
		case east | west:
			return "-"
		case north | south:
			return "|"
		default:
			return "+"
		}
	}
	switch sides {
	case east | west:
		return "─"
	case north | south:
		return "│"
	case south | east:
		return "┌"
	case south | west:
		return "┐"
	case north | east:
		return "└"
	default: // north | west
		return "┘"
	}
}

// lineGlyph is the glyph of a straight piece, a bend or a joint of one
// stroke. Dotted bends and joints use the light glyphs, as pkg/graph does.
func lineGlyph(sides graphmodel.Sides, stroke graphmodel.Stroke, ascii bool) string {
	if ascii {
		switch sides {
		case east | west:
			return [...]string{"-", ".", "="}[stroke]
		case north | south:
			return [...]string{"|", ":", "I"}[stroke]
		default:
			return "+"
		}
	}
	switch sides {
	case east | west:
		return [...]string{"─", "┄", "━"}[stroke]
	case north | south:
		return [...]string{"│", "┆", "┃"}[stroke]
	}
	thick := stroke == graphmodel.Thick
	pick := func(light, heavy string) string {
		if thick {
			return heavy
		}
		return light
	}
	switch sides {
	case south | east:
		return pick("┌", "┏")
	case south | west:
		return pick("┐", "┓")
	case north | east:
		return pick("└", "┗")
	case north | west:
		return pick("┘", "┛")
	case north | east | south:
		return pick("├", "┣")
	case north | west | south:
		return pick("┤", "┫")
	case east | south | west:
		return pick("┬", "┳")
	case east | north | west:
		return pick("┴", "┻")
	default: // all four
		return pick("┼", "╋")
	}
}

// portGlyph is the glyph where a line leaves a box border towards side.
// A light line turns the border into a junction; a thick line, and any
// line in ASCII, leaves the border as it is (pkg/graph drawBoxStart).
func portGlyph(side graphmodel.Sides, stroke graphmodel.Stroke, ascii bool) string {
	if ascii || stroke == graphmodel.Thick {
		if side == north || side == south {
			return frameGlyph(east|west, ascii)
		}
		return frameGlyph(north|south, ascii)
	}
	switch side {
	case north:
		return "┴"
	case south:
		return "┬"
	case east:
		return "├"
	default:
		return "┤"
	}
}

// crossingGlyph is the glyph where a horizontal and a vertical piece cross.
func crossingGlyph(horizontal, vertical graphmodel.Stroke, ascii bool) string {
	if ascii {
		return "+"
	}
	switch {
	case horizontal == graphmodel.Thick && vertical == graphmodel.Thick:
		return "╋"
	case horizontal == graphmodel.Thick:
		return "┿"
	case vertical == graphmodel.Thick:
		return "╂"
	default:
		return "┼"
	}
}

// headGlyph is the glyph of an arrowhead pointing to side.
func headGlyph(head graphmodel.Head, side graphmodel.Sides, ascii bool) string {
	switch head {
	case graphmodel.HeadCircle:
		if ascii {
			return "o"
		}
		return "●"
	case graphmodel.HeadCross:
		if ascii {
			return "x"
		}
		return "✕"
	}
	i := 0 // north
	switch side {
	case east:
		i = 1
	case south:
		i = 2
	case west:
		i = 3
	}
	if ascii {
		return [...]string{"^", ">", "v", "<"}[i]
	}
	return [...]string{"▲", "►", "▼", "◄"}[i]
}
