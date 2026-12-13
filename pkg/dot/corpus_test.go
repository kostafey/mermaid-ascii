// SPDX-License-Identifier: GPL-2.0-or-later

package dot

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graph"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/verify"
)

// graphEasyRejected are the files of Graph::Easy's t/in/dot that use what
// DESIGN.md §9.2 rejects: Parse must stop on them with a syntax error.
var graphEasyRejected = map[string]string{
	"16_split.dot":                 "ports and record fields",
	"2_square_bracket_in_attr.dot": "an HTML label",
	"3_empty_record.dot":           "record fields",
	"3_empty_record_LR.dot":        "record fields",
	"3_output_lone.dot":            "a port",
	"4_compass.dot":                "ports and record fields",
	"4_html_like.dot":              "HTML labels",
	"4_record.dot":                 "ports and record fields",
	"5_scopes_uni.dot":             "-- in a digraph, which Graphviz rejects too",
	"6_group_align.dot":            "not DOT but Graph::Easy's own syntax; Graph::Easy rejects it too",
	"7_record.dot":                 "record fields",
	"9_tree.dot":                   "ports and record fields",
}

// graphEasyDiffers are the files Parse reads otherwise than Graph::Easy,
// and why. Every other file must give the same lists.
var graphEasyDiffers = map[string]string{
	"3_node_label.dot":  `Graph::Easy keeps \E, \T and \H in an edge label until it draws it`,
	"5_scope_atr.dot":   "Graph::Easy drops the edges a -> {b c d} when the subgraph has node [...]",
	"9_back.dot":        "Graph::Easy turns 8 -> 5 [dir=back] into 5 -> 8; here it stays 8 -> 5 with the arrowhead at 8",
	"9_edge_styles.dot": "Graph::Easy keeps the edge with style=invis; here it is left out, as Graphviz does not draw it",
}

// lists writes a parsed graph as scripts/graph-easy-dot-lists.pl writes
// Graph::Easy's: sorted lines of nodes, edges and groups, with runs of
// blanks in names and labels made one space, as Graph::Easy reads them.
func lists(m graphmodel.Model) []string {
	field := func(s string) string {
		s = strings.Join(strings.Fields(s), " ")
		return strings.NewReplacer(`\`, `\\`, "\t", `\t`, "\n", `\n`).Replace(s)
	}
	var out []string
	for _, n := range m.Nodes {
		out = append(out, "node\t"+field(n.ID)+"\t"+field(strings.Join(n.Label, "\n")))
	}
	for _, e := range m.Edges {
		out = append(out, "edge\t"+field(m.Nodes[e.From].ID)+"\t"+field(m.Nodes[e.To].ID)+"\t"+field(e.Label))
	}
	for _, g := range m.Groups {
		var names []string
		for _, n := range g.Members {
			names = append(names, field(m.Nodes[n].ID))
		}
		slices.Sort(names)
		out = append(out, "group\t"+field(g.ID)+"\t"+strings.Join(names, ","))
	}
	slices.Sort(out)
	return out
}

// readGE reads a .ge file, normalising blanks as lists does.
func readGE(t *testing.T, path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		for i := 1; i < len(parts); i++ {
			parts[i] = strings.Join(strings.Fields(parts[i]), " ")
		}
		out = append(out, strings.Join(parts, "\t"))
	}
	slices.Sort(out)
	return out
}

func TestGraphEasyCorpus(t *testing.T) {
	files, err := filepath.Glob("testdata/graph-easy/*.dot")
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus files: %v", err)
	}
	for _, path := range files {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			g, _, err := Parse(string(src))
			if why, ok := graphEasyRejected[name]; ok {
				var se *Error
				if !errors.As(err, &se) || se.Diagnostic.Code != "syntax" {
					t.Fatalf("want a syntax error (%s), got %v", why, err)
				}
				t.Logf("rejected, %s: %v", why, err)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := lists(g.Model)
			want := readGE(t, strings.TrimSuffix(path, ".dot")+".ge")
			if why, ok := graphEasyDiffers[name]; ok {
				if slices.Equal(got, want) {
					t.Errorf("listed as differing (%s), but the lists are the same", why)
				}
				t.Logf("differs from Graph::Easy: %s", why)
				return
			}
			if !slices.Equal(got, want) {
				t.Errorf("lists differ from Graph::Easy's\n got:\n  %s\nwant:\n  %s",
					strings.Join(got, "\n  "), strings.Join(want, "\n  "))
			}
		})
	}
}

var drawOptions = graphmodel.Options{PaddingX: 5, PaddingY: 3, BorderPadding: 1}

// TestDraw lays out every corpus file that parses, and the DOT examples of
// the graph-easy skill, draws each in both charsets and runs the checker:
// nothing may be lost, and two runs give the same text.
func TestDraw(t *testing.T) {
	var files []string
	for _, pattern := range []string{"testdata/graph-easy/*.dot", "testdata/skill/*.dot"} {
		more, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, more...)
	}
	for _, path := range files {
		name := filepath.Base(path)
		if _, ok := graphEasyRejected[name]; ok && strings.Contains(path, "graph-easy") {
			continue
		}
		t.Run(filepath.Base(filepath.Dir(path))+"/"+name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			g, _, err := Parse(string(src))
			if err != nil {
				t.Fatal(err)
			}
			p, diags := gridlayout.Easy{}.Place(g.Model, drawOptions)
			for _, d := range diags {
				t.Errorf("%s: %s", d.Code, d.Message)
			}
			text := ""
			for _, ascii := range []bool{false, true} {
				text = gridlayout.Draw(g.Model, p, ascii)
				for _, pr := range verify.Check(g.Model, p, text) {
					t.Errorf("ascii=%v: %s", ascii, pr)
				}
			}
			again, _ := gridlayout.Easy{}.Place(g.Model, drawOptions)
			if gridlayout.Draw(g.Model, again, true) != text {
				t.Errorf("two runs differ")
			}
			t.Logf("\n%s", gridlayout.Draw(g.Model, p, false))
		})
	}
}

// parserDotDiffers are the cases of Graph::Easy's t/parser_dot.t that
// Parse reads otherwise, and why.
var parserDotDiffers = map[string]string{
	`""`:             `Graph::Easy makes every "" a new anonymous node; in DOT "" is one node with an empty id`,
	`""->""`:         `as above`,
	`"Bonn"->""`:     `as above`,
	`""->"Bonn"`:     `as above`,
	`""->"Bonn"->""`: `as above`,
	`" Bonn \( \#1 \) " -> " Berlin "\n"Berlin" -> "Frankfurt"`:     `Graph::Easy drops the backslashes from the id; DOT keeps them in the id and drops them in the label`,
	`" Bonn " -> " Berlin "\n"Berlin" -> "Frankfurt"`:               `Graph::Easy trims blanks from ids, so " Berlin " and "Berlin" are one node; in DOT they are two`,
	`_exit -- run [ color = "0.001 0.002 0.4" ]`:                    `-- in a digraph, which Graphviz rejects too`,
	`"&gt; &uuml; &euro; &nbsp; &lt; &amp; &;; &$;"`:                `Graph::Easy decodes entities in ids and drops unknown ones; DOT decodes them in labels and keeps unknown ones`,
	`"HTML" [label="&gt; &uuml; &euro; &nbsp; &lt; &amp; &;; &$;"]`: `Graph::Easy drops unknown entities such as &;; and &$;, DOT keeps them`,
}

// graphEasySummary writes a graph as t/parser_dot.t does: the node count,
// + the count of labelled edges, then nodes and edges by name (then label,
// descending) with each label that is not the name and each name, then
// the groups. Blanks are made one, as Graph::Easy reads ids.
func graphEasySummary(m graphmodel.Model) string {
	norm := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	type item struct{ name, label string }
	var items []item
	labelled := 0
	for _, n := range m.Nodes {
		items = append(items, item{norm(n.ID), norm(strings.Join(n.Label, "\n"))})
	}
	for _, e := range m.Edges {
		if e.Label != "" {
			labelled++
		}
		items = append(items, item{"", norm(e.Label)})
	}
	slices.SortStableFunc(items, func(a, b item) int {
		if c := strings.Compare(a.name, b.name); c != 0 {
			return c
		}
		return strings.Compare(b.label, a.label)
	})
	out := fmt.Sprint(len(m.Nodes))
	if labelled > 0 {
		out += fmt.Sprintf("+%d", labelled)
	}
	for _, it := range items {
		if strings.TrimSpace(it.label) != "" && it.label != it.name {
			out += "," + it.label
		}
		if it.name != "" {
			out += "," + it.name
		}
	}
	for _, g := range m.Groups {
		out += "," + g.ID
	}
	return out
}

func TestGraphEasyParserCases(t *testing.T) {
	data, err := os.ReadFile("testdata/parser_dot.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k := strings.LastIndexByte(line, '|')
		in, want := line[:k], line[k+1:]
		t.Run(in, func(t *testing.T) {
			src := "digraph G {\n" + strings.ReplaceAll(in, `\n`, "\n") + "\n}"
			g, _, err := Parse(src)
			why, differs := parserDotDiffers[in]
			switch {
			case err != nil && !differs:
				t.Fatal(err)
			case err != nil:
				t.Logf("rejected, %s: %v", why, err)
			case differs:
				if got := graphEasySummary(g.Model); got == want {
					t.Errorf("listed as differing (%s), but gives %q as Graph::Easy does", why, got)
				}
				t.Logf("differs from Graph::Easy: %s", why)
			default:
				if got := graphEasySummary(g.Model); got != want {
					t.Errorf("got %q, Graph::Easy %q", got, want)
				}
			}
		})
	}
}

// TestSameAsMermaid draws each graph of task §6's set 3 from DOT
// (testdata/cases) and from Mermaid (../gridlayout/testdata/cases): the
// two drawings must be byte-identical (task §8).
func TestSameAsMermaid(t *testing.T) {
	files, err := filepath.Glob("testdata/cases/*.dot")
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases: %v", err)
	}
	for _, path := range files {
		name := strings.TrimSuffix(filepath.Base(path), ".dot")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			g, _, err := Parse(string(src))
			if err != nil {
				t.Fatal(err)
			}
			mmd, err := os.ReadFile(filepath.Join("..", "gridlayout", "testdata", "cases", name+".mmd"))
			if err != nil {
				t.Fatal(err)
			}
			p, err := graph.Parse(string(mmd), "cli")
			if err != nil {
				t.Fatal(err)
			}
			narrow := drawOptions
			narrow.MaxWidth = 80 // what set 3 asks of wide-lr
			for _, o := range []graphmodel.Options{drawOptions, narrow} {
				dm, fromDOT, _ := gridlayout.Easy{}.Fit(g.Model, o)
				mm, fromMermaid, _ := gridlayout.Easy{}.Fit(p.Model(), o)
				for _, ascii := range []bool{false, true} {
					a, b := gridlayout.Draw(dm, fromDOT, ascii), gridlayout.Draw(mm, fromMermaid, ascii)
					if a != b {
						t.Fatalf("max-width %d, ascii=%v: DOT and Mermaid draw differently\nDOT:\n%s\nMermaid:\n%s", o.MaxWidth, ascii, a, b)
					}
				}
			}
		})
	}
}
