// SPDX-License-Identifier: GPL-2.0-or-later

// Command compare-graph-easy writes docs/gridlayout/comparison.md, the
// reference comparison: every graph of the corpora drawn by
// Graph::Easy 0.76 and by the easy layout, side by side, with the width,
// height, bends, crossings and lost edges of both, and the graphs where
// the easy drawing is more than 30% larger or has more crossings listed
// first. It is a report to look at, not a test. Run it through
// scripts/compare-graph-easy.sh.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/render"
	"github.com/mattn/go-runewidth"
)

// pair is one graph: the file Graph::Easy reads and the one the easy
// layout reads, which is the same file or its translation.
type pair struct {
	name, corpus string
	ge, ours     string
}

// counts are the figures of one drawing.
type counts struct {
	width, height                 int
	edges, lost, bends, crossings int
	ok                            bool
	problem                       string // why there is no drawing
	drawing                       string // trailing blanks trimmed
}

func (c counts) area() int { return c.width * c.height }

type result struct {
	pair
	ge, ours counts
}

func main() {
	geRoot := flag.String("graph-easy", os.Getenv("GRAPH_EASY"), "Graph::Easy 0.76 source tree")
	out := flag.String("o", "docs/gridlayout/comparison.md", "report to write")
	flag.Parse()
	if *geRoot == "" {
		fmt.Fprintln(os.Stderr, "set GRAPH_EASY or -graph-easy to a Graph::Easy 0.76 source tree")
		os.Exit(2)
	}

	var pairs []pair
	glob := func(pattern string) []string {
		files, err := filepath.Glob(pattern)
		if err != nil {
			panic(err)
		}
		return files
	}
	for _, f := range glob("pkg/grapheasy/testdata/graph-easy/*.txt") {
		pairs = append(pairs, pair{strings.TrimSuffix(filepath.Base(f), ".txt"), "t/in", f, f})
	}
	for _, f := range glob("pkg/dot/testdata/graph-easy/*.dot") {
		pairs = append(pairs, pair{strings.TrimSuffix(filepath.Base(f), ".dot"), "t/in/dot", f, f})
	}
	for _, f := range glob("pkg/gridlayout/testdata/cases/*.mmd") {
		name := strings.TrimSuffix(filepath.Base(f), ".mmd")
		pairs = append(pairs, pair{name, "cases", filepath.Join("pkg", "dot", "testdata", "cases", name+".dot"), f})
	}
	for _, f := range glob("pkg/dot/testdata/skill/*.dot") {
		pairs = append(pairs, pair{strings.TrimSuffix(filepath.Base(f), ".dot"), "skill", f, f})
	}

	results := make([]result, len(pairs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, p := range pairs {
		wg.Add(1)
		go func(i int, p pair) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = result{pair: p, ge: graphEasy(*geRoot, p.ge), ours: easy(p.ours)}
		}(i, p)
	}
	wg.Wait()

	if err := os.WriteFile(*out, []byte(report(results)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var countsLine = regexp.MustCompile(`^edges=(\d+) lost=(\d+) bends=(\d+) crossings=(\d+)$`)

// graphEasy draws file with Graph::Easy, through graph-easy-boxart.pl.
func graphEasy(root, file string) counts {
	cmd := exec.Command("perl", filepath.Join("scripts", "graph-easy-boxart.pl"), file)
	cmd.Env = append(os.Environ(), "GRAPH_EASY="+root, "PERL_HASH_SEED=0", "PERL_PERTURB_KEYS=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return counts{problem: "Graph::Easy fails: " + firstLine(stderr.String())}
	}
	head, art, _ := strings.Cut(stdout.String(), "\n")
	m := countsLine.FindStringSubmatch(head)
	if m == nil {
		return counts{problem: "no counts from graph-easy-boxart.pl"}
	}
	c := counts{ok: true}
	c.edges, _ = strconv.Atoi(m[1])
	c.lost, _ = strconv.Atoi(m[2])
	c.bends, _ = strconv.Atoi(m[3])
	c.crossings, _ = strconv.Atoi(m[4])
	c.drawing, c.width, c.height = measure(art)
	return c
}

var maxWidth = regexp.MustCompile(`(?m)^%% max-width: (\d+)$`)

// easy draws file with the easy layout, as the CLI does with --layout
// easy, and at the width a corpus file asks for.
func easy(file string) counts {
	src, err := os.ReadFile(file)
	if err != nil {
		return counts{problem: err.Error()}
	}
	config := diagram.DefaultConfig()
	config.Layout, config.PaddingYDefault = "easy", true
	config.From = map[string]string{".txt": "graph-easy", ".dot": "dot", ".mmd": "mermaid"}[filepath.Ext(file)]
	if m := maxWidth.FindSubmatch(src); m != nil {
		config.MaxWidth, _ = strconv.Atoi(string(m[1]))
	}
	r := render.Run(string(src), config)
	if r.Output == "" {
		return counts{problem: strings.TrimSpace(r.Text())}
	}
	c := counts{ok: true}
	for i, e := range r.Model.Edges {
		if e.Hidden {
			continue
		}
		c.edges++
		if len(r.Placed.Edges[i].Cells) == 0 {
			c.lost++
		}
	}
	crossings := map[[2]int]bool{} // lookup only
	for _, ec := range r.Placed.Edges {
		for _, cell := range ec.Cells {
			switch cell.Kind {
			case graphmodel.Corner:
				c.bends++
			case graphmodel.Crossing:
				crossings[[2]int{cell.X, cell.Y}] = true
			}
		}
	}
	c.crossings = len(crossings)
	c.drawing, c.width, c.height = measure(r.Output)
	return c
}

// measure trims trailing blanks and blank lines and measures what is
// left in terminal columns and lines.
func measure(text string) (string, int, int) {
	lines := strings.Split(strings.TrimRight(text, " \n"), "\n")
	w := 0
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
		w = max(w, runewidth.StringWidth(lines[i]))
	}
	return strings.Join(lines, "\n"), w, len(lines)
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return l
}

// sideBySide puts two drawings next to each other when both fit in 160
// columns, else one above the other.
func sideBySide(left, right string, lw, rw int) string {
	const gap = 6
	if lw+gap+rw > 160 {
		return left + "\n\n" + right
	}
	ls, rs := strings.Split(left, "\n"), strings.Split(right, "\n")
	var b strings.Builder
	for i := 0; i < max(len(ls), len(rs)); i++ {
		l, r := "", ""
		if i < len(ls) {
			l = ls[i]
		}
		if i < len(rs) {
			r = rs[i]
		}
		line := l
		if r != "" {
			line += strings.Repeat(" ", lw+gap-runewidth.StringWidth(l)) + r
		}
		b.WriteString(strings.TrimRight(line, " ") + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// flags are why a graph is listed to look at.
func flags(r result) []string {
	var out []string
	if !r.ge.ok || !r.ours.ok {
		return nil
	}
	if r.ours.area()*10 > r.ge.area()*13 {
		out = append(out, fmt.Sprintf("%d%% of the area", 100*r.ours.area()/max(r.ge.area(), 1)))
	}
	if r.ours.crossings > r.ge.crossings {
		out = append(out, fmt.Sprintf("crossings %d > %d", r.ours.crossings, r.ge.crossings))
	}
	return out
}

func size(c counts) string {
	if !c.ok {
		return "—"
	}
	return fmt.Sprintf("%d×%d", c.width, c.height)
}

func figure(c counts, f func(counts) int) string {
	if !c.ok {
		return "—"
	}
	return strconv.Itoa(f(c))
}

func anchor(r result) string {
	return strings.NewReplacer("/", "", " ", "-", "_", "_").Replace(strings.ToLower(r.corpus + "-" + r.name))
}

func report(results []result) string {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	var both []result
	var geArea, ourArea, geCross, ourCross, geBends, ourBends, geLost, ourLost, edges int
	for _, r := range results {
		if r.ge.ok && r.ours.ok {
			both = append(both, r)
			geArea += r.ge.area()
			ourArea += r.ours.area()
			geCross += r.ge.crossings
			ourCross += r.ours.crossings
			geBends += r.ge.bends
			ourBends += r.ours.bends
			geLost += r.ge.lost
			ourLost += r.ours.lost
			edges += r.ours.edges
		}
	}

	p("# The easy layout beside Graph::Easy\n\n")
	p("Written by `scripts/compare-graph-easy.sh`; do not edit. Every graph of the\n")
	p("corpora (DESIGN.md §12) drawn by Graph::Easy 0.76 (`as_boxart`,\n")
	p("`PERL_HASH_SEED=0`) and by `mermaid-ascii --layout easy`, both in Unicode.\n\n")
	p("- **t/in**: both read the same file in Graph::Easy's own notation. The\n")
	p("  easy layout ignores what places nodes by hand (`origin`, `offset`), the\n")
	p("  sides edges leave from (`start`, `end`), a flow per edge, shapes and\n")
	p("  colours, and rejects nodes of several cells (`[ A | B ]`).\n")
	p("- **t/in/dot**, **skill**: both read the same DOT file.\n")
	p("- **cases**: Graph::Easy reads the DOT twin, the easy layout the Mermaid\n")
	p("  file, at the width it asks for (`wide-lr`: 80 columns).\n\n")
	p("Width and height are those of the drawing without trailing blanks. Bends\n")
	p("are corners of edge lines, two for a self-loop. Crossings are crossing\n")
	p("cells. Lost edges are edges without a line: Graph::Easy drops them\n")
	p("without a word, the easy layout reports each one (exit 4).\n\n")

	p("## Totals\n\n")
	p("Over the %d graphs both draw (%d edges):\n\n", len(both), edges)
	p("| | Graph::Easy | easy |\n|---|---|---|\n")
	p("| area, characters | %d | %d (%d%%) |\n", geArea, ourArea, 100*ourArea/max(geArea, 1))
	p("| bends | %d | %d |\n", geBends, ourBends)
	p("| crossings | %d | %d |\n", geCross, ourCross)
	p("| lost edges | %d | %d |\n\n", geLost, ourLost)

	var notBoth []result
	for _, r := range results {
		if !r.ge.ok || !r.ours.ok {
			notBoth = append(notBoth, r)
		}
	}
	if len(notBoth) > 0 {
		p("Not drawn by one of them:\n\n| graph | Graph::Easy | easy |\n|---|---|---|\n")
		for _, r := range notBoth {
			why := func(c counts) string {
				if c.ok {
					return "drawn"
				}
				return strings.ReplaceAll(firstLine(c.problem), "|", "\\|")
			}
			p("| [%s %s](#%s) | %s | %s |\n", r.corpus, r.name, anchor(r), why(r.ge), why(r.ours))
		}
		p("\n")
	}

	p("## To look at\n\n")
	p("The graphs where the easy drawing is more than 30%% larger than\n")
	p("Graph::Easy's, or has more crossings.\n\n")
	p("| graph | Graph::Easy | easy | why |\n|---|---|---|---|\n")
	listed := 0
	for _, r := range both {
		if f := flags(r); len(f) > 0 {
			listed++
			p("| [%s %s](#%s) | %s | %s | %s |\n", r.corpus, r.name, anchor(r), size(r.ge), size(r.ours), strings.Join(f, ", "))
		}
	}
	p("\n%d of %d graphs.\n\n", listed, len(both))

	p("## All graphs\n\n")
	p("| graph | size | bends | crossings | lost | size | bends | crossings | lost |\n")
	p("|---|---|---|---|---|---|---|---|---|\n")
	p("| | **Graph::Easy** | | | | **easy** | | | |\n")
	bends := func(c counts) int { return c.bends }
	cross := func(c counts) int { return c.crossings }
	lost := func(c counts) int { return c.lost }
	for _, r := range results {
		p("| [%s %s](#%s) | %s | %s | %s | %s | %s | %s | %s | %s |\n", r.corpus, r.name, anchor(r),
			size(r.ge), figure(r.ge, bends), figure(r.ge, cross), figure(r.ge, lost),
			size(r.ours), figure(r.ours, bends), figure(r.ours, cross), figure(r.ours, lost))
	}
	p("\n## Drawings\n\nGraph::Easy on the left (or above), the easy layout on the right (or below).\n\n")
	for _, r := range results {
		p("<a id=\"%s\"></a>\n### %s %s\n\n", anchor(r), r.corpus, r.name)
		if f := flags(r); len(f) > 0 {
			p("To look at: %s.\n\n", strings.Join(f, ", "))
		}
		ge, ours := r.ge.drawing, r.ours.drawing
		gw, ow := r.ge.width, r.ours.width
		if !r.ge.ok {
			ge = "(Graph::Easy: " + r.ge.problem + ")"
			gw = runewidth.StringWidth(ge)
		}
		if !r.ours.ok {
			ours = "(easy: " + strings.ReplaceAll(r.ours.problem, "\n", "; ") + ")"
			ow = runewidth.StringWidth(ours)
		}
		p("```text\n%s\n```\n\n", sideBySide(ge, ours, gw, ow))
	}
	return b.String()
}
