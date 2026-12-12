// SPDX-License-Identifier: GPL-2.0-or-later

// Package gridlayout is the "easy" graph layout: a translation into Go of
// the layout of Graph::Easy 0.76 (see NOTICE), placing a graphmodel.Model
// on a grid of cells and returning a graphmodel.Placed in character cells.
//
// docs/gridlayout/ALGORITHM.md describes what Graph::Easy does and
// docs/gridlayout/DESIGN.md what this package does. Every decision is in
// Model order or an explicit total order; no iteration over a map decides
// anything, which a test checks.
package gridlayout
