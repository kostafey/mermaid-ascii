// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout_test

import (
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram/testutil"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graph"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/render"
)

// TestUpstreamFixtures lays out every graph fixture of pkg/graph with the
// easy layout and runs the checker on it (corpus 2, DESIGN.md §12).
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
	// Edges into and out of groups are routed last, then repaired
	// (DESIGN.md §5); on these dense random graphs a few find no way.
	t.Logf("%d of %d edges unrouted", unrouted, total)
	if unrouted*100 > total {
		t.Errorf("%d of %d edges unrouted", unrouted, total)
	}
}

// loss is how many edges of a corpus graph stay unrouted, and why.
type loss struct {
	edges int
	why   string
}

var graphEasyLoss = map[string]loss{
	"1_selfloop_2": {1, "four labelled self-loops on one node: the fourth finds no way"},
	"2_selfloop":   {1, "three labelled self-loops on one node: the third finds no way"},
}

// TestGraphEasyCorpus lays out Graph::Easy's own test graphs, t/in/*.txt,
// converted to Mermaid by scripts/graph-easy-to-mermaid.pl (corpus 1,
// DESIGN.md §12). Files the converter left out are listed in skipped.txt
// with the reason.
func TestGraphEasyCorpus(t *testing.T) {
	runCorpus(t, filepath.Join("testdata", "graph-easy"), graphEasyLoss)
}

// TestCases lays out corpus 3 (DESIGN.md §12): branching with labels,
// back edges, self-loops, fan-in, a diamond, a long chain, nested
// subgraphs, Cyrillic, crossing edges, a wide graph, a placement hint
// (testdata/cases).
func TestCases(t *testing.T) {
	runCorpus(t, filepath.Join("testdata", "cases"), map[string]loss{
		"dense-self-loops": {1, "D's labelled self-loop has neither its top nor its bottom free"},
	})
}

// maxWidth is the width a corpus file asks for in a "%% max-width: N"
// line, 0 for none.
func maxWidth(src string) int {
	for _, line := range strings.Split(src, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "%% max-width:"); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				return n
			}
		}
	}
	return 0
}

// runCorpus lays out every NAME.mmd in dir and runs the checker on it.
// The drawing is compared with NAME.golden, a regression guard only,
// which UPDATE_GOLDEN=1 rewrites. A skipped.txt in dir lists files left
// out, one "name<TAB>reason" a line. A file with a line "%% max-width: N"
// is laid out for that width and must fit it.
func runCorpus(t *testing.T, dir string, lost map[string]loss) {
	if skipped, err := os.ReadFile(filepath.Join(dir, "skipped.txt")); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(skipped)), "\n") {
			name, why, _ := strings.Cut(line, "\t")
			t.Run(name, func(t *testing.T) { t.Skip(why) })
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.mmd"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus files: %v", err)
	}
	update := os.Getenv("UPDATE_GOLDEN") != ""
	edges, unroutedEdges := 0, 0
	for _, path := range files {
		name := strings.TrimSuffix(filepath.Base(path), ".mmd")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			p, err := graph.Parse(string(src), "cli")
			if err != nil {
				t.Fatal(err)
			}
			m := p.Model()
			if ds := render.MermaidHints(string(src), &m); len(ds) > 0 {
				t.Fatalf("hints: %v", ds)
			}
			o := options
			o.MaxWidth = maxWidth(string(src))
			_, unrouted, unlabelled := checkWith(t, m, o)
			edges += len(m.Edges)
			unroutedEdges += unrouted
			if want := lost[name]; unrouted != want.edges {
				t.Errorf("%d edges unrouted, want %d", unrouted, want.edges)
			} else if unrouted > 0 {
				t.Logf("%d edges unrouted: %s", unrouted, want.why)
			}
			if unlabelled > 0 {
				t.Errorf("%d labels unplaced", unlabelled)
			}
			m, placed, diags := gridlayout.Easy{}.Fit(m, o)
			for _, d := range diags {
				if d.Code == "hint-ignored" {
					t.Errorf("%s", d.Message)
				}
			}
			if o.MaxWidth > 0 && placed.Width > o.MaxWidth {
				t.Errorf("%d columns, more than the %d asked for", placed.Width, o.MaxWidth)
			}
			text := gridlayout.Draw(m, placed, false) + "\n"
			golden := filepath.Join(dir, name+".golden")
			if update {
				if err := os.WriteFile(golden, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (UPDATE_GOLDEN=1 writes it)", err)
			}
			if string(want) != text {
				t.Errorf("drawing differs from %s (UPDATE_GOLDEN=1 rewrites it)\ngot:\n%s\nwant:\n%s", golden, text, want)
			}
		})
	}
	t.Logf("%d of %d edges unrouted", unroutedEdges, edges)
}
