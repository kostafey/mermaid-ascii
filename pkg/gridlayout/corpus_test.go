// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout_test

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram/testutil"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graph"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// TestUpstreamFixtures lays out every graph fixture of pkg/graph with the
// easy layout and runs the checker on it (task §6, corpus 2).
func TestUpstreamFixtures(t *testing.T) {
	for _, dir := range []string{"ascii", "extended-chars", "multibyte"} {
		files, err := os.ReadDir(filepath.Join("..", "graph", "testdata", dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".txt") {
				continue
			}
			t.Run(dir+"/"+f.Name(), func(t *testing.T) {
				tc, err := testutil.ReadTestCase(filepath.Join("..", "graph", "testdata", dir, f.Name()))
				if err != nil {
					t.Fatal(err)
				}
				p, err := graph.Parse(tc.Mermaid, "cli")
				if err != nil {
					t.Fatal(err)
				}
				if _, unrouted, unlabelled := check(t, p.Model()); unrouted+unlabelled > 0 {
					t.Errorf("%d edges unrouted, %d labels unplaced", unrouted, unlabelled)
				}
			})
		}
	}
}

// groupedModel adds random, possibly nested groups to a random model.
func groupedModel(rng *rand.Rand, n int) graphmodel.Model {
	m := randomModel(rng, n, rng.Intn(2) == 0)
	in := make([]int, n) // innermost group so far, -1
	for i := range in {
		in[i] = -1
	}
	for k := 0; k < 1+rng.Intn(3); k++ {
		parent := -1
		if len(m.Groups) > 0 && rng.Intn(2) == 0 {
			parent = rng.Intn(len(m.Groups))
		}
		var members []int
		for v := 0; v < n; v++ {
			if in[v] == parent && rng.Intn(3) == 0 {
				members = append(members, v)
			}
		}
		if len(members) == 0 {
			continue
		}
		gi := len(m.Groups)
		m.Groups = append(m.Groups, graphmodel.Group{ID: string(rune('a' + gi)), Label: []string{"group " + string(rune('a'+gi))}, Parent: parent})
		for _, v := range members {
			in[v] = gi
		}
	}
	// Members include those of nested groups, in node order.
	for v, gi := range in {
		for x := gi; x >= 0; x = m.Groups[x].Parent {
			m.Groups[x].Members = append(m.Groups[x].Members, v)
		}
	}
	return m
}

func TestRandomGroups(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	total, unrouted := 0, 0
	for i := 0; i < 300; i++ {
		m := groupedModel(rng, 3+rng.Intn(15))
		m.Direction = graphmodel.Direction(rng.Intn(4))
		_, u, _ := check(t, m)
		if t.Failed() {
			t.Fatalf("graph %d: %+v\n%+v", i, m.Groups, m.Edges)
		}
		total += len(m.Edges)
		unrouted += u
	}
	// Edges into and out of groups are routed last, without backtracking
	// (DESIGN.md §5); on these dense random graphs some find no way.
	t.Logf("%d of %d edges unrouted", unrouted, total)
	if unrouted*100 > 6*total {
		t.Errorf("%d of %d edges unrouted", unrouted, total)
	}
}
