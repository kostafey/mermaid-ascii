// SPDX-License-Identifier: GPL-2.0-or-later

// Fitting --max-width (DESIGN.md §7). Graph::Easy has no width limit.

package gridlayout

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/cells"
)

// Fit is Place with o.MaxWidth held where it can be: it tries, in order,
// the natural layout; smaller spacing; node labels wrapped at spaces, one
// at a time, while that narrows the drawing; and for LR and RL the same
// laid out top to bottom. The first that fits is returned, with an info
// for each step taken; when none does, the narrowest, with a width
// warning. The model returned is the one drawn: its node labels may be
// wrapped.
func (l Easy) Fit(m graphmodel.Model, o graphmodel.Options) (graphmodel.Model, graphmodel.Placed, []graphmodel.Diagnostic) {
	run := l.run()
	g := layout(m, run.cancel)
	p := compact(m, g.size(o), o)
	if o.MaxWidth <= 0 || p.Width <= o.MaxWidth {
		return m, p, append(run.diagnostics(g), hintDiagnostics(m, p)...)
	}

	type try struct {
		m     graphmodel.Model
		p     graphmodel.Placed
		g     *engine
		steps []graphmodel.Diagnostic
	}
	best := try{m, p, g, nil}
	step := func(t try, format string, args ...any) try {
		t.steps = append(slices.Clone(t.steps), graphmodel.Diagnostic{
			Severity: graphmodel.Info, Code: "width-step",
			Message: fmt.Sprintf(format, args...) + fmt.Sprintf(": %d columns", t.p.Width),
		})
		if t.p.Width < best.p.Width {
			best = t
		}
		return t
	}
	done := func(t try) (graphmodel.Model, graphmodel.Placed, []graphmodel.Diagnostic) {
		return t.m, t.p, append(append(t.steps, run.diagnostics(t.g)...), hintDiagnostics(t.m, t.p)...)
	}

	tight := o
	tight.PaddingX, tight.PaddingY, tight.BorderPadding = min(o.PaddingX, 1), min(o.PaddingY, 1), 0
	// tryLayout runs steps (b) and (c) on a layout whose natural drawing
	// is t.
	tryLayout := func(t try) (try, bool) {
		if t.p.Width <= o.MaxWidth {
			return t, true
		}
		t.p = compact(t.m, t.g.size(tight), tight)
		t = step(t, "smaller spacing (-x %d -y %d -p 0)", tight.PaddingX, tight.PaddingY)
		if t.p.Width <= o.MaxWidth {
			return t, true
		}
		var wrapped []string
		for {
			n, lines := widestWrap(t.m, t.p, func(n int) bool { return slices.Contains(wrapped, t.m.Nodes[n].ID) })
			if n < 0 {
				break
			}
			wm := t.m
			wm.Nodes = slices.Clone(t.m.Nodes)
			wm.Nodes[n].Label = lines
			t.g.m = wm
			wp := compact(wm, t.g.size(tight), tight)
			wrapped = append(wrapped, t.m.Nodes[n].ID)
			if wp.Width >= t.p.Width {
				t.g.m = t.m
				continue
			}
			t.m, t.p = wm, wp
			t = step(t, "the label of %s wrapped", t.m.Nodes[n].ID)
			if t.p.Width <= o.MaxWidth {
				return t, true
			}
		}
		return t, false
	}

	if t, ok := tryLayout(try{m, p, g, nil}); ok {
		return done(t)
	}
	if m.Direction == graphmodel.LR || m.Direction == graphmodel.RL {
		tm := m
		tm.Direction = graphmodel.TB
		if m.Direction == graphmodel.RL {
			tm.Direction = graphmodel.BT
		}
		tg := layout(tm, run.cancel)
		t := try{m: tm, p: compact(tm, tg.size(o), o), g: tg}
		t = step(t, "laid out %s instead of %s", tm.Direction, m.Direction)
		if t, ok := tryLayout(t); ok {
			return done(t)
		}
	}
	m, p, diags := done(best)
	widest, ww := -1, 0
	for n, nd := range m.Nodes {
		for _, line := range nd.Label {
			if w := cells.Width(line); w > ww {
				widest, ww = n, w
			}
		}
	}
	d := graphmodel.Diagnostic{
		Severity: graphmodel.Warning, Code: "width",
		Message: fmt.Sprintf("the narrowest drawing is %d columns wide, more than --max-width %d", p.Width, o.MaxWidth),
	}
	// A label that takes a third of the width asked for is worth
	// shortening; otherwise it is the number of things side by side.
	if widest >= 0 && 3*ww > o.MaxWidth {
		d.Fixes = []string{"shorten-label:" + m.Nodes[widest].ID}
	} else {
		d.Fixes = []string{"split-diagram"}
	}
	return m, p, append(diags, d)
}

// widestWrap is the node whose label has the widest line with a space in
// it, among those not skipped, and the label with that line split in two
// at the space that balances them best; -1 when there is none.
func widestWrap(m graphmodel.Model, p graphmodel.Placed, skip func(int) bool) (int, []string) {
	best, bestLine, bestWidth := -1, 0, 0
	for n, nd := range m.Nodes {
		if skip(n) || p.Nodes[n].Rect.W == 0 {
			continue
		}
		for k, line := range nd.Label {
			if w := cells.Width(line); strings.Contains(strings.TrimSpace(line), " ") && w > bestWidth {
				best, bestLine, bestWidth = n, k, w
			}
		}
	}
	if best < 0 {
		return -1, nil
	}
	line := strings.TrimSpace(m.Nodes[best].Label[bestLine])
	cut, cutWidth := -1, 0
	for i := 0; i < len(line); i++ {
		if line[i] != ' ' {
			continue
		}
		w := max(cells.Width(strings.TrimSpace(line[:i])), cells.Width(strings.TrimSpace(line[i+1:])))
		if cut < 0 || w < cutWidth {
			cut, cutWidth = i, w
		}
	}
	label := slices.Clone(m.Nodes[best].Label[:bestLine])
	label = append(label, strings.TrimSpace(line[:cut]), strings.TrimSpace(line[cut+1:]))
	return best, append(label, m.Nodes[best].Label[bestLine+1:]...)
}

// runCtl is one run of the layout: its cancel function and whether the
// deadline was met.
type runCtl struct {
	cancel func() bool
	late   *bool
}

func (l Easy) run() runCtl {
	late := new(bool)
	return runCtl{late: late, cancel: func() bool {
		if !*late && !l.Deadline.IsZero() && !time.Now().Before(l.Deadline) {
			*late = true
		}
		return *late
	}}
}

// diagnostics are g's, with the timeout if the deadline passed.
func (r runCtl) diagnostics(g *engine) []graphmodel.Diagnostic {
	diags := g.diagnostics()
	if *r.late {
		diags = append(diags, graphmodel.Diagnostic{
			Severity: graphmodel.Error,
			Code:     "timeout",
			Message:  fmt.Sprintf("the layout did not finish in time; %d edges are not routed", g.cancelled()),
			Fixes:    []string{"split-diagram"},
		})
	}
	return diags
}
