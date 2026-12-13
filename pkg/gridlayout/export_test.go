// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout

import "github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"

// Squeezes reports whether the placement of m before the squeeze has the
// shape the squeeze relies on, on both axes: when it has not, the squeeze
// leaves an axis as it was, which the checker cannot see.
func Squeezes(m graphmodel.Model, o graphmodel.Options) bool {
	p := layout(m, nil).size(o)
	q, ok := squeezeAxis(m, p, true, max(o.PaddingX, 1), max(o.PaddingY, 1))
	if !ok {
		return false
	}
	_, ok = squeezeAxis(m, q, false, max(o.PaddingY, 1), max(o.PaddingX, 1))
	return ok
}
