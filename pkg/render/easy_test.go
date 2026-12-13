// SPDX-License-Identifier: GPL-2.0-or-later

package render

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

func TestDetectSyntax(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"graph LR\nA --> B", "mermaid"},
		{"graph TD;\nA --> B", "mermaid"},
		{"graph\nA --> B", "mermaid"},
		{"flowchart TB\nA --> B", "mermaid"},
		{"%% comment\n\nsequenceDiagram\nA->>B: hi", "mermaid"},
		{"erDiagram\nA ||--o{ B : has", "mermaid"},
		{"digraph { a -> b }", "dot"},
		{"DiGraph G {\na -> b\n}", "dot"},
		{"strict graph { a -- b }", "dot"},
		{"graph { a -- b }", "dot"},
		{"graph G {\na -- b\n}", "dot"},
		{"graph{a--b}", "dot"},
		{"// a comment\n# another\n/* and\n a block */\ndigraph { a }", "dot"},
		{"/* one line */ digraph { a }", "dot"},
		{"strict/*comment*/digraph/*comment*/{", "dot"},
		{"graph/* x */TD\nA --> B", "mermaid"},
		{"", "mermaid"},
		{"[ Bonn ] -> [ Berlin ]", "graph-easy"},
		{"# a comment\n( Group [ A ] )", "graph-easy"},
		{"graph { flow: south; }\n[ A ] -> [ B ]", "graph-easy"},
		{"graph {\n  flow: south;\n}\n[ A ]", "graph-easy"},
		{"graph\n  {\n  fill: red;\n  }\n[ A ]", "graph-easy"},
		{"graph\n{\n  a -- b\n}", "dot"},
		{"graph\nA --> B", "mermaid"},
		{"node { color: red; } [ A ]", "graph-easy"},
		{"edge.red, .big { color: red; }", "graph-easy"},
		{"graph {\n  a -- b\n}", "dot"},
		{"graph { node [shape=box]; a -- b }", "dot"},
		{"graph { a }", "dot"},
	} {
		if got := DetectSyntax(tc.src); got != tc.want {
			t.Errorf("DetectSyntax(%q) = %s, want %s", tc.src, got, tc.want)
		}
	}
}

func easyConfig() *diagram.Config {
	c := diagram.NewTestConfig(false, "cli")
	c.Layout = "easy"
	c.PaddingYDefault = true
	return c
}

// codes are the diagnostics of r as "severity code line" strings.
func codes(r Report) []string {
	var out []string
	for _, d := range r.Diagnostics {
		s := d.Severity.String() + " " + d.Code
		if d.Subject.Line > 0 {
			s += " " + itoa(d.Subject.Line)
		}
		out = append(out, s)
	}
	return out
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestRunEasy(t *testing.T) {
	dense, err := os.ReadFile(filepath.Join("..", "gridlayout", "testdata", "cases", "dense-self-loops.mmd"))
	if err != nil {
		t.Fatal(err)
	}
	var many strings.Builder
	many.WriteString("graph LR\n")
	for i := 0; i < 41; i++ {
		many.WriteString("N" + itoa(i) + "\n")
	}
	for _, tc := range []struct {
		name   string
		src    string
		config func(*diagram.Config)
		exit   int
		codes  []string
		drawn  string // a line the output must hold; "-" for no output
	}{
		{name: "drawn", src: "graph LR\nA --> B", exit: ExitOK, drawn: "│ A ├────►│ B │"},
		{name: "statements not drawn are info",
			src:  "graph LR\nA --> B\nstyle A fill:#f00\nclass B foo\nlinkStyle 0 stroke:red\nC",
			exit: ExitOK, codes: []string{"info ignored-statement 3", "info ignored-statement 4", "info ignored-statement 5"}},
		{name: "a line that is neither edge nor node", src: "graph LR\nA --> B\nA B C",
			exit: ExitSyntax, codes: []string{"error syntax 3"}, drawn: "-"},
		{name: "lines count from the top of the file, frontmatter included",
			src:  "---\ntitle: T\n---\ngraph LR\nA --> B\nA B C",
			exit: ExitSyntax, codes: []string{"error syntax 6"}},
		{name: "a frontmatter title above the drawing", src: "---\ntitle: The title\n---\ngraph LR\nA --> B",
			exit: ExitOK, drawn: "The title"},
		{name: "DOT", src: "digraph {\n label=\"A graph\"\n a -> b [color=red]\n}",
			exit: ExitOK, codes: []string{"info ignored-attribute 3"}, drawn: "A graph"},
		{name: "DOT syntax error", src: "digraph {\n a -> b [label=<x>]\n}",
			exit: ExitSyntax, codes: []string{"error syntax 2"}},
		{name: "DOT with the classic layout", src: "digraph { a -> b }",
			config: func(c *diagram.Config) { c.Layout = "classic" },
			exit:   ExitRejected, codes: []string{"error rejected"}},
		{name: "DOT without a layout given is easy", src: "digraph { a -> b }",
			config: func(c *diagram.Config) { c.Layout = "" },
			exit:   ExitOK, drawn: "│ a │"},
		{name: "--from mermaid reads DOT as Mermaid", src: "digraph { a -> b }",
			config: func(c *diagram.Config) { c.From = "mermaid" },
			exit:   ExitSyntax},
		{name: "an empty graph", src: "digraph {}", exit: ExitRejected, codes: []string{"error rejected"}},
		{name: "Graph::Easy's notation", src: "graph { label: Trip; color: red; }\n[ Bonn ] -- train --> [ Berlin ]",
			exit: ExitOK, codes: []string{"info ignored-attribute"}, drawn: "train"},
		{name: "Graph::Easy's notation, an error", src: "[ A ]\n[ B | C ]",
			exit: ExitSyntax, codes: []string{"error syntax 2"}},
		{name: "Graph::Easy's notation with the classic layout", src: "[ A ] -> [ B ]",
			config: func(c *diagram.Config) { c.Layout = "classic" },
			exit:   ExitRejected, codes: []string{"error rejected"}},
		{name: "--from graph-easy", src: "graph {\n flow: south;\n}\n[ A ] -> [ B ]",
			config: func(c *diagram.Config) { c.From = "graph-easy" },
			exit:   ExitOK, drawn: "▼"},
		{name: "too many nodes", src: many.String(), exit: ExitOK, codes: []string{"warning too-many-nodes"}},
		{name: "an edge left out", src: string(dense), exit: ExitIncomplete,
			codes: []string{"error edge-unroutable 13"}, drawn: "┌────────────────────┐"},
		{name: "checked", src: string(dense), config: func(c *diagram.Config) { c.Verify = true },
			exit: ExitIncomplete, codes: []string{"error edge-unroutable 13"}},
		{name: "out of time", src: string(dense), config: func(c *diagram.Config) { c.Timeout = time.Nanosecond },
			exit: ExitIncomplete, codes: []string{"error timeout"}},
		{name: "fitted to --max-width", src: "graph LR\nIngest[Ingest raw events] --> Normalize[Normalize schema]\n" +
			"Normalize --> Enrich[Join user profiles]\nEnrich --> Warehouse[Data warehouse]",
			config: func(c *diagram.Config) { c.MaxWidth = 40 },
			exit:   ExitOK, codes: []string{"info width-step"}, drawn: "│ Ingest raw events  │"},
		{name: "not fitted to --max-width", src: "graph LR\nA[an_unbreakable_label]",
			config: func(c *diagram.Config) { c.MaxWidth = 10 },
			exit:   ExitOK, codes: []string{"info width-step", "warning width"}},
		{name: "hints kept", src: "graph TD\n%% @same-rank B D\n%% @order D B\nA --> B\nA --> C\nC --> D",
			exit: ExitOK, codes: []string{}},
		{name: "hints written wrong", src: "%% @same-rank A Z\n%% @rank A B\n%% @beside A B C\n%%@order A\ngraph LR\nA --> B\nB --> C",
			exit: ExitOK, codes: []string{"warning hint-ignored 1", "warning hint-ignored 2", "warning hint-ignored 3", "warning hint-ignored 4"}},
		{name: "hints at odds", src: "---\ntitle: T\n---\ngraph TD\n%% @same-rank B D\n%% @order B D\n%% @order D B\nA --> B\nA --> C\nC --> D",
			exit: ExitOK, codes: []string{"warning hint-ignored 6"}},
		{name: "sequence diagrams are upstream's", src: "sequenceDiagram\nA->>B: hi", exit: ExitOK, drawn: "hi"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := easyConfig()
			if tc.config != nil {
				tc.config(c)
			}
			r := Run(tc.src, c)
			if r.Exit != tc.exit {
				t.Errorf("exit %d, want %d\n%s", r.Exit, tc.exit, r.Text())
			}
			if tc.codes != nil && strings.Join(codes(r), "; ") != strings.Join(tc.codes, "; ") {
				t.Errorf("diagnostics %q, want %q", codes(r), tc.codes)
			}
			switch {
			case tc.drawn == "-" && r.Output != "":
				t.Errorf("output %q, want none", r.Output)
			case tc.drawn != "" && tc.drawn != "-" && !strings.Contains(r.Output, tc.drawn):
				t.Errorf("output lacks %q:\n%s", tc.drawn, r.Output)
			}
			if r.Output != "" && !strings.HasSuffix(r.Output, "\n") {
				t.Errorf("output does not end in a newline")
			}
		})
	}
}

func TestReportFormats(t *testing.T) {
	r := Report{Exit: ExitIncomplete, Width: 96, Height: 31, Diagnostics: []graphmodel.Diagnostic{
		{Severity: graphmodel.Error, Code: "edge-unroutable", Subject: graphmodel.Subject{Edge: "B->E", Line: 7},
			Message: "no path between B and E", Fixes: []string{"remove-self-loop:B", "split-diagram"}},
		{Severity: graphmodel.Info, Code: "ignored-attribute", Message: "color is ignored"},
	}}
	wantJSON := `{"ok":false,"width":96,"height":31,"diagnostics":[` +
		`{"severity":"error","code":"edge-unroutable","subject":{"edge":"B->E","line":7},"message":"no path between B and E","fixes":["remove-self-loop:B","split-diagram"]},` +
		`{"severity":"info","code":"ignored-attribute","subject":{},"message":"color is ignored","fixes":[]}]}`
	if got := string(r.JSON()); got != wantJSON {
		t.Errorf("JSON\n%s\nwant\n%s", got, wantJSON)
	}
	wantText := "error: edge-unroutable: line 7: no path between B and E (fixes: remove-self-loop:B, split-diagram)\n" +
		"info: ignored-attribute: color is ignored\n"
	if got := r.Text(); got != wantText {
		t.Errorf("text\n%s\nwant\n%s", got, wantText)
	}
	if got := string((Report{}).JSON()); got != `{"ok":true,"width":0,"height":0,"diagnostics":[]}` {
		t.Errorf("empty report: %s", got)
	}
	if got := string((Report{Version: "1.6.2 (gridlayout fork)"}).JSON()); got != `{"ok":true,"width":0,"height":0,"version":"1.6.2 (gridlayout fork)","diagnostics":[]}` {
		t.Errorf("report with a version: %s", got)
	}
}

// TestRunClassicUnchanged: the classic layout prints what upstream
// prints.
func TestRunClassicUnchanged(t *testing.T) {
	const src = "graph LR\nA -->|x| B\nB --> C"
	config := diagram.NewTestConfig(false, "cli")
	want, err := RenderDiagram(src, config)
	if err != nil {
		t.Fatal(err)
	}
	if r := Run(src, config); r.Exit != ExitOK || r.Output != want || len(r.Diagnostics) > 0 {
		t.Errorf("exit %d, diagnostics %q, output\n%s\nwant\n%s", r.Exit, codes(r), r.Output, want)
	}
}
