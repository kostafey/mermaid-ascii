// SPDX-License-Identifier: GPL-2.0-or-later

// TestChain ports Graph::Easy 0.76, t/chain.t; the rank and chain-finding
// cases are new.

package gridlayout

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// testModel builds a model from edges such as "A>B" (directed), "A<>B"
// (heads at both ends) or "A-B" (no head); nodes in first appearance.
// A lone name adds a node without edges.
func testModel(edges ...string) graphmodel.Model {
	var m graphmodel.Model
	index := map[string]int{}
	nodeOf := func(id string) int {
		if i, ok := index[id]; ok {
			return i
		}
		index[id] = len(m.Nodes)
		m.Nodes = append(m.Nodes, graphmodel.Node{ID: id, Label: []string{id}})
		return index[id]
	}
	for _, spec := range edges {
		var op string
		for _, o := range []string{"<>", ">", "-"} {
			if strings.Contains(spec, o) {
				op = o
				break
			}
		}
		if op == "" {
			nodeOf(spec)
			continue
		}
		ends := strings.SplitN(spec, op, 2)
		e := graphmodel.Edge{From: nodeOf(ends[0]), To: nodeOf(ends[1]), Head: graphmodel.HeadArrow}
		switch op {
		case "<>":
			e.Tail = graphmodel.HeadArrow
		case "-":
			e.Head = graphmodel.HeadNone
		}
		m.Edges = append(m.Edges, e)
	}
	return m
}

func (g *engine) names(ns []int) string {
	ids := make([]string, len(ns))
	for i, n := range ns {
		ids[i] = g.m.Nodes[n].ID
	}
	return strings.Join(ids, " ")
}

func TestChain(t *testing.T) {
	g := newEngine(testModel("A>B", "C>D", "E>F"))
	a, b, c, d, e, f := 0, 1, 2, 3, 4, 5
	check := func(what string, got, want any) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %v, want %v", what, got, want)
		}
	}

	first := g.newChain(a)
	check("start", g.chains[first].start, a)
	check("end", g.chains[first].end, a)
	check("A.chain", g.nodes[a].chain, first)
	check("len", g.chains[first].len, 1)
	check("lengthFrom(A)", g.lengthFrom(a), 1)

	g.addNode(first, b)
	check("B.chain", g.nodes[b].chain, first)
	check("len", g.chains[first].len, 2)
	check("end", g.chains[first].end, b)
	check("lengthFrom(A)", g.lengthFrom(a), 2)
	check("lengthFrom(B)", g.lengthFrom(b), 1)

	other := g.newChain(c)
	g.addNode(other, d)
	check("other len", g.chains[other].len, 2)
	g.merge(first, other, -1)
	check("emptied other", g.chains[other], chain{start: -1, end: -1})
	check("merged len", g.chains[first].len, 4)
	check("merged end", g.chains[first].end, d)
	check("merged nodes", g.chainNodes(first), []int{a, b, c, d})

	// Merging from the middle. t/chain.t expects the donor to keep its
	// length 4 and its link into the other chain; here it ends at B.
	third := g.newChain(e)
	g.addNode(third, f)
	g.merge(third, first, c)
	check("donor len", g.chains[first].len, 2)
	check("donor nodes", g.chainNodes(first), []int{a, b})
	check("receiver len", g.chains[third].len, 4)
	check("receiver nodes", g.chainNodes(third), []int{e, f, c, d})
	for _, n := range []int{e, f, c, d} {
		check(fmt.Sprintf("node %d chain", n), g.nodes[n].chain, third)
	}
}

func TestMergeStopsAtALoop(t *testing.T) {
	g := newEngine(testModel("A>B", "B>C", "C>A"))
	c1 := g.newChain(0)
	g.addNode(c1, 1)
	c2 := g.newChain(2)
	g.nodes[2].next = 0 // C → A, as a chain that ran into c1 would point
	g.merge(c1, c2, -1)
	if got := g.names(g.chainNodes(c1)); got != "A B C" {
		t.Errorf("chain = %s, want A B C", got)
	}
}

func TestAssignRanks(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edges []string
		want  string
	}{
		{"chain and a short cut", []string{"S1>X", "X>Y", "Y>Z", "S2>Z"}, "S1:0 X:1 Y:2 Z:3 S2:0"},
		{"longest path wins", []string{"A>B", "B>C", "C>D", "A>D"}, "A:0 B:1 C:2 D:3"},
		{"diamond", []string{"A>B", "A>C", "B>D", "C>D"}, "A:0 B:1 C:1 D:2"},
		{"cycle without a source starts at the first node", []string{"A>B", "B>C", "C>A"}, "A:0 B:1 C:2"},
		{"back edge into a chain", []string{"A>B", "B>C", "C>B", "C>D"}, "A:0 B:1 C:2 D:3"},
		{"self-loop does not count", []string{"A>A", "A>B"}, "A:0 B:1"},
		{"isolated node", []string{"A>B", "C"}, "A:0 B:1 C:0"},
		{"bidirectional edge counts as written", []string{"B<>A", "A>C"}, "B:0 A:1 C:2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newEngine(testModel(tc.edges...))
			g.assignRanks()
			var got []string
			for i, n := range g.nodes {
				got = append(got, fmt.Sprintf("%s:%d", g.m.Nodes[i].ID, n.rank))
			}
			if s := strings.Join(got, " "); s != tc.want {
				t.Errorf("ranks %s, want %s", s, tc.want)
			}
		})
	}
}

func TestFindChains(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edges []string
		want  string // chains in creation order, "|" between them
		root  string
	}{
		{"straight", []string{"A>B", "B>C"}, "A B C", "A"},
		{"fork takes the longer branch", []string{"A>B", "A>C", "C>D"}, "A C D | B", "A"},
		{"fork tie goes to the first by index", []string{"A>B", "A>C"}, "A B | C", "A"},
		{"cycle", []string{"A>B", "B>C", "C>A"}, "A B C", "A"},
		{"a longer chain's tail is taken over", []string{"X>Y", "Y>Z", "A>Y"}, "X | A Y Z", "X"},
		{"bidirectional edge followed backwards", []string{"A>B", "C<>B"}, "A B C", "A"},
		{"one-way edge not followed backwards; C takes B over", []string{"A>B", "C>B"}, "A | C B", "A"},
		{"self-loop is not followed", []string{"A>A", "A>B"}, "A B", "A"},
		{"isolated nodes", []string{"A", "B>C"}, "A | B C", "A"},
		{"a later start takes the tail, as in Graph::Easy", []string{"B>A", "C>A", "A>D"}, "B | C A D", "B"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newEngine(testModel(tc.edges...))
			g.assignRanks()
			g.findChains()
			var got []string
			covered := 0
			for c, ch := range g.chains {
				if ch.start < 0 {
					continue
				}
				nodes := g.chainNodes(c)
				if len(nodes) != ch.len {
					t.Errorf("chain %d has %d nodes, len %d", c, len(nodes), ch.len)
				}
				for _, n := range nodes {
					if g.nodes[n].chain != c {
						t.Errorf("node %s is listed in chain %d but says %d", g.m.Nodes[n].ID, c, g.nodes[n].chain)
					}
				}
				covered += len(nodes)
				got = append(got, g.names(nodes))
			}
			if covered != len(g.nodes) {
				t.Errorf("chains cover %d of %d nodes", covered, len(g.nodes))
			}
			if s := strings.Join(got, " | "); s != tc.want {
				t.Errorf("chains %q, want %q", s, tc.want)
			}
			if root := g.m.Nodes[g.root].ID; root != tc.root {
				t.Errorf("root %s, want %s", root, tc.root)
			}
		})
	}
}
