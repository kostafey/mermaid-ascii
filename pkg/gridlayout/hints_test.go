// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout_test

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graph"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
)

// hinted parses src and adds hints written as "same A B", "first A B",
// "last A B", "beside A B", "order A B", "hide A B" (the edge A -> B is
// hidden), "free A B" (it has no constraint).
func hinted(t *testing.T, src string, hints ...string) graphmodel.Model {
	t.Helper()
	p, err := graph.Parse(src, "cli")
	if err != nil {
		t.Fatal(err)
	}
	m := p.Model()
	index := map[string]int{}
	for i, n := range m.Nodes {
		index[n.ID] = i
	}
	for k, h := range hints {
		f := strings.Fields(h)
		var ns []int
		for _, id := range f[1:] {
			n, ok := index[id]
			if !ok {
				t.Fatalf("no node %s", id)
			}
			ns = append(ns, n)
		}
		line := 100 + k
		switch f[0] {
		case "same":
			m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: ns, Line: line})
		case "first":
			m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: ns, Place: graphmodel.RankFirst, Line: line})
		case "last":
			m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: ns, Place: graphmodel.RankLast, Line: line})
		case "beside":
			m.Hints.Beside = append(m.Hints.Beside, graphmodel.Pair{A: ns[0], B: ns[1], Line: line})
		case "order":
			m.Hints.Order = append(m.Hints.Order, graphmodel.NodeList{Nodes: ns, Line: line})
		case "hide", "free":
			found := false
			for i, e := range m.Edges {
				if e.From == ns[0] && e.To == ns[1] {
					m.Edges[i].Hidden = m.Edges[i].Hidden || f[0] == "hide"
					m.Edges[i].NoConstraint = m.Edges[i].NoConstraint || f[0] == "free"
					found = true
				}
			}
			if !found {
				t.Fatalf("no edge %s -> %s", f[1], f[2])
			}
		default:
			t.Fatalf("hint %q", h)
		}
	}
	return m
}

// ignored lays m out and returns the lines of the hints it reports as not
// kept, after running the checker on the drawing.
func ignored(t *testing.T, m graphmodel.Model) []int {
	t.Helper()
	text, unrouted, unlabelled := check(t, m)
	if unrouted+unlabelled > 0 {
		t.Errorf("%d edges unrouted, %d labels unplaced\n%s", unrouted, unlabelled, text)
	}
	_, diags := gridlayout.Easy{}.Place(m, options)
	var lines []int
	for _, d := range diags {
		if d.Code == "hint-ignored" {
			lines = append(lines, d.Subject.Line)
		}
	}
	return lines
}

func TestHints(t *testing.T) {
	const tree = "A --> B\nA --> C\nC --> D\nD --> E\n"
	const chains = "M --> P\nP --> X\nD --> Q\nQ --> X\nG --> R\nR --> X\n"
	for _, dir := range []string{"TD", "LR", "BT", "RL"} {
		for _, tc := range []struct {
			name    string
			src     string
			hints   []string
			ignored int // hints not kept
		}{
			{"same rank", tree, []string{"same B D"}, 0},
			{"same rank of three", tree, []string{"same B D E"}, 0},
			{"same rank and order", tree, []string{"same B E", "order E B"}, 0},
			{"first rank", tree, []string{"first E"}, 0},
			{"last rank", tree, []string{"last B"}, 0},
			{"beside", tree, []string{"same B D", "beside D B"}, 0},
			{"a hidden edge places but is not drawn", tree + "B --> E\n", []string{"hide B E"}, 0},
			{"hidden edges beside", "A --> B\nB --> C\nX --> Y\nY --> Z\nB --> Y\n", []string{"same B Y", "hide B Y", "beside B Y"}, 0},
			{"no constraint", "A --> B\nB --> C\nC --> D\nA --> D\n", []string{"free A D", "same B D"}, 0},
			{"orders that contradict each other", tree, []string{"same B D", "order B D", "order D B"}, 1},
			{"a cycle on one rank", "A --> B\nB --> C\nC --> A\n", []string{"same A B C"}, 0},
			// The middle one is placed last: the first two leave it room.
			{"three in order, the middle last", chains, []string{"same M D G", "order M D G"}, 0},
			{"three in order, the middle last, reversed", chains, []string{"same G D M", "order G D M"}, 0},
			{"three in another order", chains, []string{"same D M G", "order D M G"}, 0},
		} {
			t.Run(dir+"/"+tc.name, func(t *testing.T) {
				m := hinted(t, "graph "+dir+"\n"+tc.src, tc.hints...)
				if got := ignored(t, m); len(got) != tc.ignored {
					text, _, _ := check(t, m)
					t.Errorf("hints not kept on lines %v, want %d\n%s", got, tc.ignored, text)
				}
				for i, e := range m.Edges {
					if p, _ := (gridlayout.Easy{}).Place(m, options); e.Hidden && len(p.Edges[i].Cells) > 0 {
						t.Errorf("hidden edge %d is drawn", i)
					}
				}
			})
		}
	}
}

// TestHintsInGroups: hints between members of one group are kept; one
// between nodes of different groups cannot be, and is reported.
func TestHintsInGroups(t *testing.T) {
	src := `graph TD
subgraph g1
  A --> B
  A --> C
  C --> D
end
subgraph g2
  E --> F
end
D --> E
`
	m := hinted(t, src, "same B D")
	if got := ignored(t, m); len(got) != 0 {
		t.Errorf("hint in a group not kept: lines %v", got)
	}
	m = hinted(t, src, "same B F")
	if got := ignored(t, m); len(got) != 1 {
		text, _, _ := check(t, m)
		t.Errorf("a hint across groups: lines %v reported, want one\n%s", got, text)
	}
}

// TestRandomHints lays out random graphs with random hints: the checker
// passes on every drawing, and most hints are kept.
func TestRandomHints(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	hints, kept := 0, 0
	for i := 0; i < 200; i++ {
		n := 3 + rng.Intn(12)
		m := randomModel(rng, n, rng.Intn(2) == 0)
		m.Direction = graphmodel.Direction(rng.Intn(4))
		pick := func(k int) []int {
			return rng.Perm(n)[:k]
		}
		for k := 0; k < 1+rng.Intn(2); k++ {
			switch rng.Intn(3) {
			case 0:
				m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: pick(2 + rng.Intn(2)), Place: graphmodel.RankPlace(rng.Intn(3)), Line: 1})
			case 1:
				ns := pick(2)
				m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: ns, Line: 1})
				m.Hints.Beside = append(m.Hints.Beside, graphmodel.Pair{A: ns[0], B: ns[1], Line: 1})
			default:
				ns := pick(2 + rng.Intn(2))
				m.Hints.SameRank = append(m.Hints.SameRank, graphmodel.RankSet{Nodes: ns, Line: 1})
				m.Hints.Order = append(m.Hints.Order, graphmodel.NodeList{Nodes: ns, Line: 1})
			}
		}
		if rng.Intn(3) == 0 && len(m.Edges) > 0 {
			m.Edges[rng.Intn(len(m.Edges))].Hidden = true
		}
		if rng.Intn(3) == 0 && len(m.Edges) > 0 {
			m.Edges[rng.Intn(len(m.Edges))].NoConstraint = true
		}
		check(t, m)
		if t.Failed() {
			t.Fatalf("graph %d: %+v\n%+v", i, m.Edges, m.Hints)
		}
		_, diags := gridlayout.Easy{}.Place(m, options)
		total := len(m.Hints.SameRank) + len(m.Hints.Beside) + len(m.Hints.Order)
		hints += total
		kept += total
		for _, d := range diags {
			if d.Code == "hint-ignored" {
				kept--
			}
		}
	}
	t.Logf("%d of %d hints kept", kept, hints)
	if kept*10 < hints*8 {
		t.Errorf("only %d of %d hints kept", kept, hints)
	}
}
