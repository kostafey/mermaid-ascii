// SPDX-License-Identifier: GPL-2.0-or-later

package grapheasy

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

// graphEasyRejected are the files of Graph::Easy's t/in that use what
// Parse rejects, and why.
var graphEasyRejected = map[string]string{
	"0_empty_groups.txt":      "edges between groups, which the model has no place for",
	"25_autosplit_empty.txt":  "a node of several cells, [ A | B ]",
	"2_autosplit_empty.txt":   "a node of several cells, [ A | B ]",
	"2_autosplit_escaped.txt": "a node of several cells, [ A | B ]",
	"2_split_bug.txt":         "a node of several cells, [ A | B ]",
	"3_autosplit_hang.txt":    "a node of several cells, [ A | B ]",
	"3_cluster.txt":           "a node of several cells, [ A | B ]",
	"3_split_attribute.txt":   "a node of several cells, [ A | B ]",
	"4_autosplit_class.txt":   "a node of several cells, [ A | B ]",
	"4_autosplit_empty.txt":   "a node of several cells, [ A | B ]",
	"4_autosplit_offset.txt":  "a node of several cells, [ A | B ]",
	"4_autosplit_shape.txt":   "a node of several cells, [ A | B ]",
	"4_bug_basename.txt":      "a node of several cells, [ A | B ]",
	"4_endless_loop.txt":      "a node of several cells, [ A | B ]",
	"6_autosplit_class.txt":   "a node of several cells, [ A | B ]",
	"6_empty_row.txt":         "a node of several cells, [ A | B ]",
	"7_cluster.txt":           "a node of several cells, [ A | B ]",
	"8_basename.txt":          "a node of several cells, [ A | B ]",
	"8_endless_loop.txt":      "a node of several cells, [ A | B ]",
	"9_cross.txt":             "a node of several cells, [ A | B ]",
}

// graphEasyDiffers are the files Parse reads otherwise than Graph::Easy,
// and why. Every other file must give the same lists.
var graphEasyDiffers = map[string]string{}

// field writes a value as graph-easy-txt-lists.pl does.
func field(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\t", `\t`, "\n", `\n`).Replace(s)
}

// lists is the parse of src in the form of graph-easy-txt-lists.pl. Labels
// are compared as lines, the way both draw them.
func lists(g Graph) []string {
	m := g.Model
	dir := map[graphmodel.Direction]string{graphmodel.TB: "TB", graphmodel.BT: "BT", graphmodel.LR: "LR", graphmodel.RL: "RL"}
	out := []string{"graph\tflow\t" + dir[m.Direction]}
	if len(g.Title) > 0 {
		out = append(out, "graph\tlabel\t"+field(strings.Join(g.Title, "\n")))
	}
	for _, n := range m.Nodes {
		out = append(out, "node\t"+field(n.ID)+"\t"+field(strings.Join(n.Label, "\n")))
	}
	for _, e := range m.Edges {
		stroke := [...]string{"solid", "dotted", "thick"}[e.Stroke]
		if e.Hidden {
			stroke = "hidden"
		}
		ends := "->"
		switch {
		case e.Head == graphmodel.HeadNone && e.Tail == graphmodel.HeadNone:
			ends = "--"
		case e.Tail != graphmodel.HeadNone:
			ends = "<->"
		}
		out = append(out, strings.Join([]string{"edge", field(m.Nodes[e.From].ID), field(m.Nodes[e.To].ID),
			field(e.Label), stroke, ends}, "\t"))
	}
	for gi, gr := range m.Groups {
		var direct []string
		for _, n := range gr.Members {
			inner := false
			for ci, c := range m.Groups {
				if c.Parent == gi && slices.Contains(c.Members, n) && ci != gi {
					inner = true
				}
			}
			if !inner {
				direct = append(direct, field(m.Nodes[n].ID))
			}
		}
		sort.Strings(direct)
		parent := ""
		if gr.Parent >= 0 {
			parent = m.Groups[gr.Parent].ID
		}
		out = append(out, strings.Join([]string{"group", field(gr.ID), field(strings.Join(gr.Label, "\n")),
			field(parent), strings.Join(direct, ",")}, "\t"))
	}
	sort.Strings(out)
	return out
}

// readGE reads a .ge file, with its labels split into lines as Parse
// splits them.
func readGE(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	unfield := strings.NewReplacer(`\\`, `\`, `\t`, "\t", `\n`, "\n")
	var out []string
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		f := strings.Split(line, "\t")
		label := func(k int) {
			f[k] = field(strings.Join(labelLines(unfield.Replace(f[k])), "\n"))
		}
		switch f[0] {
		case "node":
			label(2)
		case "edge":
			if f[3] != "" {
				label(3)
			}
		case "group":
			if f[2] != "" {
				label(2)
			}
		case "graph":
			if f[1] == "label" {
				label(2)
			}
		}
		out = append(out, strings.Join(f, "\t"))
	}
	sort.Strings(out)
	return out
}

// TestGraphEasyCorpus reads Graph::Easy's t/in files and compares what
// Parse finds with what Graph::Easy finds (testdata/graph-easy/README).
func TestGraphEasyCorpus(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "graph-easy", "*.txt"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus: %v", err)
	}
	same, rejected, differ := 0, 0, 0
	for _, path := range files {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			want := readGE(t, strings.TrimSuffix(path, ".txt")+".ge")
			g, _, err := Parse(string(src))
			if why, ok := graphEasyRejected[name]; ok {
				rejected++
				if err == nil {
					t.Errorf("listed as rejected (%s), but it parses", why)
				}
				return
			}
			if err != nil {
				if strings.HasPrefix(want[0], "error\t") {
					return // Graph::Easy rejects it too
				}
				t.Fatalf("%v", err)
			}
			got := lists(g)
			if why, ok := graphEasyDiffers[name]; ok {
				differ++
				if slices.Equal(got, want) {
					t.Errorf("listed as differing (%s), but the lists are the same", why)
				}
				return
			}
			if !slices.Equal(got, want) {
				t.Errorf("differs from Graph::Easy:\n%s", diff(got, want))
				return
			}
			same++
		})
	}
	t.Logf("%d files read alike, %d rejected, %d read otherwise", same, rejected, differ)
}

func diff(got, want []string) string {
	var b strings.Builder
	for _, l := range got {
		if !slices.Contains(want, l) {
			b.WriteString("  + " + l + "\n")
		}
	}
	for _, l := range want {
		if !slices.Contains(got, l) {
			b.WriteString("  - " + l + "\n")
		}
	}
	return b.String()
}

// parserRejected are the cases of t/parser.t that Parse rejects, and why.
var parserRejected = map[string]string{
	`[ A | B ]`:              "a node of several cells",
	`[ A | B | C ]`:          "a node of several cells",
	`[ A | B | C ] => [ A ]`: "a node of several cells",
	`[ A | B | C ] => [ A ] [ A | B | C ] => [ A ]`:                    "a node of several cells",
	`[ A | B | C | -1 ] => [ A ] [ A | B | C ] => [ A ]`:               "a node of several cells",
	`[ A | B | C | -1 ] => [ A ] [ A | B | C ] => [ A ] [ A | B | C ]`: "a node of several cells",
	`[ char\[\] || int ]`: "a node of several cells",
	`( )->[Bonn]`:         "an edge to or from a group",
	`( )->( )`:            "an edge to or from a group",
	`[Bonn]->( )`:         "an edge to or from a group",
	`()->()->()`:          "an edge to or from a group",
}

// parserDiffers are the cases of t/parser.t Parse reads otherwise, and why.
var parserDiffers = map[string]string{}

// summary is the parse in the form t/parser.t checks: the number of nodes,
// "+" the number of labelled edges, then for nodes and edges by name (an
// edge's name is its label) the label when it is not the name and the
// name, then the group names.
func summary(g Graph) string {
	m := g.Model
	type item struct{ name, label string }
	var items []item
	for _, n := range m.Nodes {
		items = append(items, item{n.ID, strings.Join(n.Label, `\n`)})
	}
	labelled := 0
	for _, e := range m.Edges {
		if e.Label != "" {
			labelled++
		}
		items = append(items, item{e.Label, e.Label})
	}
	sort.SliceStable(items, func(a, b int) bool { return items[a].name < items[b].name })
	out := strconv.Itoa(len(m.Nodes))
	if labelled > 0 {
		out += "+" + strconv.Itoa(labelled)
	}
	for _, it := range items {
		if blank := it.label == "" || len([]rune(it.label)) == 1 && strings.TrimSpace(it.label) == ""; !blank && it.label != it.name {
			out += "," + it.label
		}
		if it.name != "" {
			out += "," + it.name
		}
	}
	var groups []string
	for _, gr := range m.Groups {
		groups = append(groups, gr.ID)
	}
	sort.Strings(groups)
	for _, gr := range groups {
		out += "," + gr
	}
	return out
}

// TestGraphEasyParserCases runs the cases of Graph::Easy's t/parser.t
// (testdata/parser.txt): the same summary as Graph::Easy's, or an error
// where it has one.
func TestGraphEasyParserCases(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "parser.txt"))
	if err != nil {
		t.Fatal(err)
	}
	same, rejected, differ := 0, 0, 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cut := strings.LastIndex(line, "|")
		in, want := line[:cut], line[cut+1:]
		src := strings.ReplaceAll(in, `\n`, "\n")
		g, _, err := Parse(src)
		got := "ERROR"
		if err == nil {
			got = summary(g)
		}
		switch why, r := parserRejected[in]; {
		case r:
			rejected++
			if err == nil {
				t.Errorf("%q: listed as rejected (%s), but it parses", in, why)
			}
			continue
		}
		if why, d := parserDiffers[in]; d {
			differ++
			if got == want {
				t.Errorf("%q: listed as differing (%s), but it reads alike", in, why)
			}
			continue
		}
		if got != want && !(want == "ERROR" && err != nil) {
			t.Errorf("%q: got %q, Graph::Easy %q (%v)", in, got, want, err)
			continue
		}
		same++
	}
	t.Logf("%d cases alike, %d rejected, %d read otherwise", same, rejected, differ)
}
