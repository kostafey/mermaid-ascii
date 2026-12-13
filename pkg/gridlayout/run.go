// SPDX-License-Identifier: GPL-2.0-or-later

// Replaces Graph::Easy 0.76, Layout.pm: the run loop of _layout, which has
// no working backtracking and drops edges it cannot route (ALGORITHM.md
// §5, §13 D12).

package gridlayout

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// fallbackTries is how many positions of the column walk a node may try
// beyond its listed candidates when backtracking.
const fallbackTries = 2

// runState is the bookkeeping of the run loop.
type runState struct {
	mark      []int   // action → log length before it last ran
	routed    []bool  // action → its trace succeeded when it last ran
	placedBy  []int   // node → the action that placed it
	placedSeq []int   // node → placement count when placed: most recent first
	seq       int     // placements so far
	limit     []int   // node → tries allowed: its viable candidates + fallbackTries
	budget    int     // re-placements left: 4 × nodes unless a test says otherwise
	failed    []error // edge → why it is not routed
}

// runQueue runs the queue (DESIGN.md §3.5). Placing a node never fails. A
// trace that fails backtracks: it re-places the edge's ends at their next
// candidates, most recently placed first, replaying the actions since,
// until the edge routes without unrouting an edge that had a path. The
// budget is a count, so the result does not depend on time. An edge that
// stays unrouted is reported, and the queue goes on.
func (g *engine) runQueue() { g.runQueueBudget(4 * len(g.nodes)) }

func (g *engine) runQueueBudget(budget int) {
	r := &g.run
	*r = runState{
		mark:      make([]int, len(g.queue)),
		routed:    make([]bool, len(g.queue)),
		placedBy:  make([]int, len(g.nodes)),
		placedSeq: make([]int, len(g.nodes)),
		limit:     make([]int, len(g.nodes)),
		budget:    budget,
		failed:    make([]error, len(g.edges)),
	}
	for i := range g.queue {
		if !g.exec(i) && !g.stopped() {
			g.backtrack(i)
		}
	}
}

// stopped reports whether the layout was cancelled (Easy.Deadline).
func (g *engine) stopped() bool { return g.cancel != nil && g.cancel() }

// traceInTime is trace, unless the layout was cancelled.
func (g *engine) traceInTime(e int) error {
	if g.stopped() {
		return errCancelled
	}
	return g.trace(e)
}

// cancelled counts the edges left without a path because the layout was
// cancelled.
func (g *engine) cancelled() int {
	n := 0
	for i, e := range g.edges {
		if e.path == nil && g.run.failed[i] == errCancelled {
			n++
		}
	}
	return n
}

// exec runs action i and reports, for a trace, whether the edge routed.
func (g *engine) exec(i int) bool {
	g.run.mark[i] = len(g.log)
	a := g.queue[i]
	if a.kind != actTrace {
		if !g.nodes[a.node].placed {
			g.placeNode(i, a.node, a.parent)
		}
		return true
	}
	e := g.edges[a.edge]
	if !g.nodes[e.to].placed {
		g.placeNode(i, e.to, -1)
	}
	if !g.nodes[e.from].placed {
		g.placeNode(i, e.from, -1)
	}
	err := g.traceInTime(a.edge)
	g.run.failed[a.edge] = err
	g.run.routed[i] = err == nil
	return err == nil
}

func (g *engine) placeNode(action, n, parent int) {
	pos, viable := g.findNodePlace(n, parent)
	g.placeAt(n, pos)
	g.run.placedBy[n] = action
	g.run.seq++
	g.run.placedSeq[n] = g.run.seq
	g.run.limit[n] = viable + fallbackTries
}

// backtrack tries to make the trace at action i route by re-placing the
// ends of its edge; when nothing works it puts everything back.
func (g *engine) backtrack(i int) bool {
	e := g.edges[g.queue[i].edge]
	ends := []int{e.from}
	if e.to != e.from {
		ends = append(ends, e.to)
	}
	slices.SortFunc(ends, func(a, b int) int { return cmp.Compare(g.run.placedSeq[b], g.run.placedSeq[a]) })
	tries := make([]int, len(g.nodes))
	for n := range g.nodes {
		tries[n] = g.nodes[n].try
	}
	restore := func() {
		for n := range g.nodes {
			g.nodes[n].try = tries[n]
		}
	}
	for _, n := range ends {
		j := g.run.placedBy[n]
		for k := tries[n] + 1; k < g.run.limit[n] && g.run.budget > 0; k++ {
			g.run.budget--
			g.revert(g.run.mark[j])
			restore()
			g.nodes[n].try = k
			if g.replay(j, i, false) {
				return true
			}
		}
		g.revert(g.run.mark[j])
		restore()
		g.replay(j, i, true)
	}
	return false
}

// replay runs actions j to i again. It reports false, and unless all is
// set stops, as soon as a trace fails that routed before, or the last one
// fails.
func (g *engine) replay(j, i int, all bool) bool {
	ok := true
	for k := j; k <= i; k++ {
		before := g.run.routed[k]
		if !g.exec(k) && (before || k == i) {
			ok = false
			if !all {
				return false
			}
		}
	}
	return ok
}

// diagnostics reports every edge left without a path, and every label
// left without a piece to go on.
func (g *engine) diagnostics() []graphmodel.Diagnostic {
	var out []graphmodel.Diagnostic
	for i, e := range g.edges {
		me := g.m.Edges[i]
		if e.hidden {
			continue
		}
		if e.path != nil {
			if me.Label != "" && !slices.ContainsFunc(e.path, func(p piece) bool { return p.label }) {
				name := g.m.Nodes[me.From].ID + "->" + g.m.Nodes[me.To].ID
				out = append(out, graphmodel.Diagnostic{
					Severity: graphmodel.Error,
					Code:     "label-unplaced",
					Subject:  graphmodel.Subject{Edge: name, Line: me.Line},
					Message:  fmt.Sprintf("the label %q of edge %s has no straight piece of its line to go on", me.Label, name),
					Fixes:    []string{"drop-edge-label:" + name},
				})
			}
			continue
		}
		why := g.run.failed[i]
		if why == errCancelled {
			continue // counted in the timeout diagnostic
		}
		if why == nil {
			why = errExhausted
		}
		out = append(out, graphmodel.Diagnostic{
			Severity: graphmodel.Error,
			Code:     "edge-unroutable",
			Subject: graphmodel.Subject{
				Edge: g.m.Nodes[me.From].ID + "->" + g.m.Nodes[me.To].ID,
				Line: me.Line,
			},
			Message: fmt.Sprintf("edge %s -> %s cannot be routed: %v", g.m.Nodes[me.From].ID, g.m.Nodes[me.To].ID, why),
			Fixes:   g.routeFixes(i),
		})
	}
	return out
}

// denseNode is the number of edge ends at a node from which splitting the
// diagram is suggested for an edge at it that cannot be routed.
const denseNode = 5

// routeFixes are the changes to the source suggested for edge e, which
// cannot be routed: dropping the label of a self-loop, which may then go
// only above or below its node; removing another self-loop at an end,
// which takes two of its sides; splitting the diagram when an end has many
// edges.
func (g *engine) routeFixes(e int) []string {
	ed := g.edges[e]
	var fixes []string
	ends := []int{ed.from}
	if ed.to != ed.from {
		ends = append(ends, ed.to)
	} else if g.m.Edges[e].Label != "" {
		fixes = append(fixes, "drop-edge-label:"+g.m.Nodes[ed.from].ID+"->"+g.m.Nodes[ed.to].ID)
	}
	dense := false
	for _, n := range ends {
		loop := false
		for _, i := range g.incident[n] {
			if i != e && g.edges[i].from == n && g.edges[i].to == n {
				loop = true
			}
		}
		if loop {
			fixes = append(fixes, "remove-self-loop:"+g.m.Nodes[n].ID)
		}
		dense = dense || len(g.incident[n]) >= denseNode
	}
	if dense {
		fixes = append(fixes, "split-diagram")
	}
	return fixes
}

// layoutGrid runs the phases up to routing: sizes, ranks, chains, the
// queue and its run.
func (g *engine) layoutGrid() {
	g.grow()
	g.assignRanks()
	g.applyRankHints()
	g.findChains()
	g.queue = g.hintQueue(g.buildQueue())
	g.runQueue()
}
